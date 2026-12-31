package p94

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p84"
	"math"
	"unsafe"
)

func Fn514(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b4, b5, b6, b7, b8, w, b9, ca, cb, cc, cd, ce, cf, i, br int32
	var T, U, B, V, bs, cg, ch, ci, cj, ck, cl, cm, g, cn, co, bt int32
	var L, e, cp, cq, bu, bv, ax, aV, ay, cr, W, bw, aW, aX, aY, cs int32
	var bx, ct, cu, aZ, a0, cv, by, cw, a1, cx, bz, X, az, cy, bA, a2 int32
	var cz, bB, bC, aA, aB, d, cA, a3, cB, cC, cD, cE, cF, Y, cG, cH int32
	var cI, cJ, cK, a4, a5, aC, bD, bE, cL, cM, cN, cO, cP, cQ, cR, bF int32
	var cS, cT, a6, bG, cU, cV, cW, a7, a8, cX, bH, cY, cZ, bI, c0, c1 int32
	var c2, c3, c4, c5, c6, Z, c7, c8, c9, bJ, bK, da, c, db, bL, h int32
	var aD, C, N, dc, dd, D, de, bM, bN, a9, E, F, df, aE, ba, bb int32
	var dg, dh, di, bO, dj, dk, aF, G, dl, bP, bQ, O, aa, dm, dn, v int32
	var do, bR, bS, bc, H, I, dp, aG, bd, be, dq, dr, ds, bT, dt, du int32
	var J, dv, bU, aH, aI, K, dw, bf, bg, dx, dy, bh, dz, P, dA, bi int32
	var bV, bW, aJ, bj, bk, bl, bm, dB, dC, ab, x, y, t, u, dD, dE int32
	var bX, bY, aK, ac, bn, ad, dF, aL, bo, bp, dG, dH, dI, bq, dJ, bZ int32
	var dK, b0, aM, dL, dM, dN, dO, Q, ae, af, ag, ah, ai, dP, dQ, dR int32
	var aj, ak, R, al, am, an, dS, dT, dU, ao, ap, S, aq, ar, as, at int32
	var au, dV, dW, dX, av, aN, aO, aP, aQ, aR, aS, aT, dY, dZ, d0, j int32
	var k, l, n, o, p, q, r, d1, d2, d3, d4, d5, d6, z, d7, d8 int32
	var d9 int32
	var ea, f, aw, aU, s float64
	var eb, b1, ec, b2, ed, ee, b3, ef int64
	A = 0
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	i = l0
	f = l1
	br = A
	T = A
	U = A
	B = A
	V = A
	bs = A
l:
	cg = m.G1
	if cg == 2 {
		goto m
	}
	g = A
n:
	cn = m.G1
	if cn == 0 {
		goto o
	}
	L = br
	e = bs
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	ax = L
	aV = T
	ay = U
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	aX = aV
	aY = V
t:
	cs = m.G1
	bx = 0
	if base.B2i32(cs == bx)|base.B2i32(g == bx) != 0 {
		goto u
	}
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	aZ = aX
	a0 = aY
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	aA = i
	aB = ax
	d = ay
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	c = aZ
B:
	db = m.G1
	if db == 0 {
		goto C
	}
	h = aA
	aD = aB
	C = B
	N = a0
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	a9 = aD
	E = C
	F = N
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	bb = a9
H:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	di = m.G1
	if di == 0 {
		goto K
	}
	bO = bb
L:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	bQ = bO
	O = E
	aa = F
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	bc = bQ
	H = O
	I = aa
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	be = bc
R:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	bT = be
V:
	dt = m.G1
	if dt == 0 {
		goto W
	}
	aH = h
	aI = bT
	K = d
X:
	dw = m.G1
	if dw == 0 {
		goto Y
	}
	bg = aI
Z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	bh = bg
h:
	dz = m.G1
	if dz == 0 {
		goto ac
	}
	bV = aH
	bW = bh
ad:
	aJ = bV
	bj = bW
	bk = K
	bl = H
	bm = I
ae:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	ab = aJ
	x = bj
	y = bk
	t = bl
	u = bm
b:
	dD = m.G1
	if dD == 0 {
		goto ah
	}
	aK = ab
	ac = x
	bn = c
	ad = y
ai:
	dF = m.G1
	if dF == 0 {
		goto aj
	}
	bp = bn
ak:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
am:
	dI = m.G1
	if dI == 0 {
		goto an
	}
	bq = bp
ao:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
	aM = aK
aq:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	dN = m.G1
	if dN == 0 {
		goto at
	}
	Q = aM
	ae = ac
	af = bq
	ag = ad
	ah = t
	ai = u
d:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
av:
	dR = m.G1
	if dR == 0 {
		goto aw
	}
	aj = Q
	ak = ae
	R = af
	al = ag
	am = ah
	an = ai
e:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 9) != 0 {
		goto ax
	}
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	ao = aj
	aw = f
	ap = ak
	S = R
	aq = al
	ar = g
	as = am
	at = an
	au = e
f:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ar == 10) != 0 {
		goto aA
	}
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	av = ao
	aU = aw
	aN = ap
	aO = S
	aP = aq
	aQ = ar
	aR = as
	aS = at
	aT = au
g:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aQ == 11) != 0 {
		goto aD
	}
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 36
	b8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ea = *(*float64)(unsafe.Add(a, uint32(w)+4))
	i = b9
	f = ea
	br = ca
	T = cb
	U = cc
	B = cd
	V = ce
	bs = cf
	goto l
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = r
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*float64)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 36
	m.StepsLeft = b
	return 0
m:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	g = cm
	goto n
o:
	co = m.G0
	bt = co - 16
	m.G0 = bt
	L = base.B2i32(i == 0)
	e = bt
	goto p
q:
	if L != 0 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	if i&3 != 0 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq&31 != 12 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = bu & -2
	ax = bu
	aV = bv
	ay = bv
	goto r
s:
	W = aV
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = base.B2i32(W == 25603396)
	if W == 25603396 {
		aZ = W
		a0 = bw
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if aW != 0 {
		W = aW
		goto aG
	}
	aX = aW
	aY = bw
	goto t
u:
	m.StepsLeft = b - 1
	Fn5123(m, ay, 25603396)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = i
		s = f
		k = ax
		l = aX
		n = ay
		o = B
		p = aY
		q = e
		r = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	by = i + 20
	if ax&1 == 0 {
		goto aH
	}
	a1 = by
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if i == 0 {
		goto i
	}
	if i&3 != 0 {
		goto i
	}
	X = i + 4
c:
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if az == 0 {
		goto aJ
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if cy&8220 != 0 {
		goto aK
	}
	bB = az
aL:
	bC = bB
aM:
	aA = bC
	aB = cx
	d = a1
	goto z
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	a1 = cw
	goto aI
i:
	switch i {
	case 0:
		X = 28510708
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if i&1 != 0 {
		goto aP
	}
	bz = 28512220
aQ:
	X = bz
	goto c
aO:
	X = 28510704
	goto c
aN:
	X = 28510700
	goto c
aP:
	bz = 28510636
	goto aQ
aJ:
	bC = 0
	goto aM
aK:
	bA = az
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if cz&8220 != 0 {
		bA = a2
		goto aR
	}
	bB = a2
	goto aL
A:
	a3 = 0
	cB = m.G1
	if cB == 2 {
		goto aS
	}
	a4 = aA
	a5 = 36
	aC = 25603396
	bD = a3
	bE = a3
aT:
	cL = m.G1
	if cL == 2 {
		goto aU
	}
	bF = a3
aV:
	cS = m.G1
	if cS == 0 {
		goto aW
	}
	a7 = bD
	a8 = bE
aX:
	cX = m.G1
	bH = 0
	if base.B2i32(cX == bH)|base.B2i32(bF == bH) != 0 {
		goto aY
	}
	bI = aC
aZ:
	c0 = m.G1
	if c0 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bK = 1
	da = m.G1
	if da == bK {
		j = aA
		s = f
		k = aB
		l = aZ
		n = d
		o = B
		p = a0
		q = e
		r = bK
		goto a
	}
	c = bJ
	goto B
aS:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	a4 = cG
	a5 = cH
	aC = cI
	bD = cK
	bE = cJ
	goto aT
a1:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = a7
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	bJ = 0
	goto j
aU:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bF = cR
	goto aV
aW:
	cT = m.G0
	a6 = cT - 16
	m.G0 = a6
	m.StepsLeft = b - 1
	bG = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bG
	cU = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+328)))
	a7 = cW
	a8 = a6
	goto aX
aY:
	m.StepsLeft = b - 1
	cY = Fn5660(m, a7, a4, a5, aC)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto a1
	}
	bI = cY
	goto aZ
a0:
	m.G0 = a8 + 16
	bJ = bI
	goto j
C:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = c + 20
	aD = aB & 128
	C = bL & 1
	N = bL
	goto D
E:
	if aD != 0 {
		bQ = aD
		O = C
		aa = N
		goto N
	}
	if C == 0 {
		goto a2
	}
	D = h
a3:
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(D))) = 1
	if c == 0 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	if c&3 != 0 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de&31 != 12 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = bM & -2
	a9 = bN
	E = bM
	F = bN
	goto F
a2:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	D = dd
	goto a3
G:
	aE = a9
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 25603396 {
		bO = aE
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if ba != 0 {
		aE = ba
		goto a4
	}
	bb = ba
	goto H
I:
	m.StepsLeft = b - 1
	Fn5123(m, F, 25603396)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = h
		s = f
		k = bb
		l = c
		n = d
		o = E
		p = F
		q = e
		r = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if E&1 == 0 {
		goto a5
	}
	aF = h
a6:
	eb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = eb
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = b1
	ec = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = ec
	G = base.I32_wrap_i64(b1)
	dl = base.B2i32(G == 0)
	if G == 0 {
		ab = G
		x = dl
		y = d
		t = E
		u = F
		goto b
	}
	bP = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		aJ = G
		bj = bP
		bk = d
		bl = E
		bm = F
		goto ae
	}
	ab = G
	x = bP
	y = d
	t = E
	u = F
	goto b
a5:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = dk
	goto a6
O:
	if O == 0 {
		goto a7
	}
	v = h
a8:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 5335732447000657921
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(v))) = 131
	if c == 0 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	if c&3 != 0 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if do&31 != 12 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = bR & -2
	bc = bS
	H = bR
	I = bS
	goto P
a7:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	v = dn
	goto a8
Q:
	aG = bc
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 25603396 {
		bT = aG
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if bd != 0 {
		aG = bd
		goto a9
	}
	be = bd
	goto R
S:
	m.StepsLeft = b - 1
	Fn5123(m, I, 25603396)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = h
		s = f
		k = be
		l = c
		n = d
		o = H
		p = I
		q = e
		r = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if H&1 == 0 {
		goto ba
	}
	J = h
bb:
	dv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = dv
	ed = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ee
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = b3
	ef = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ef
	bU = base.I32_wrap_i64(b3)
	aH = J
	aI = base.B2i32(bU == 0)
	K = bU
	goto X
ba:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	J = du
	goto bb
Y:
	if aI != 0 {
		bh = aI
		goto h
	}
	bf = K & 3
	if bf != 0 {
		bh = bf
		goto h
	}
	bg = bf
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5653(m, c, K)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = aH
		s = f
		k = bg
		l = c
		n = K
		o = H
		p = I
		q = e
		r = 4
		goto a
	}
	goto ab
ac:
	P = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	dA = base.B2i32(P == 0)
	if P == 0 {
		ab = P
		x = dA
		y = K
		t = H
		u = I
		goto b
	}
	bi = P & 3
	if bi != 0 {
		ab = P
		x = bi
		y = K
		t = H
		u = I
		goto b
	}
	bV = P
	bW = bi
	goto ad
af:
	m.StepsLeft = b - 1
	Fn5653(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = aJ
		s = f
		k = bj
		l = c
		n = bk
		o = bl
		p = bm
		q = e
		r = 5
		goto a
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if c == 0 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	if c&3 != 0 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if dE&31 != 12 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = bX & -2
	aK = c
	ac = bY
	bn = bY
	ad = bX
	goto ai
aj:
	aL = bn
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 25603396 {
		bq = aL
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	if bo != 0 {
		aL = bo
		goto bc
	}
	bp = bo
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5123(m, ac, 25603396)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		j = aK
		s = f
		k = ac
		l = bp
		n = ad
		o = t
		p = u
		q = e
		r = 6
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bZ = aK + 20
	if ad&1 != 0 {
		goto bd
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = dK
be:
	aM = b0
	goto aq
bd:
	b0 = bZ
	goto be
ar:
	m.StepsLeft = b - 1
	Fn496(m, aM, f)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		j = aM
		s = f
		k = ac
		l = bq
		n = ad
		o = t
		p = u
		q = e
		r = 7
		goto a
	}
	goto as
at:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	m.StepsLeft = b
	return dO
au:
	m.StepsLeft = b - 1
	Fn5124(m, Q, 25261644)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = Q
		s = f
		k = ae
		l = af
		n = ag
		o = ah
		p = ai
		q = e
		r = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5124(m, R, 25261644)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = aj
		s = f
		k = ak
		l = R
		n = al
		o = am
		p = an
		q = e
		r = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn5124(m, S, 25261644)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		j = ao
		s = aw
		k = ap
		l = S
		n = aq
		o = as
		p = at
		q = au
		r = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5124(m, av, 25261644)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = av
		s = aU
		k = aN
		l = aO
		n = aP
		o = aR
		p = aS
		q = aT
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn629(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, b4, b5, b6, b7, b8, t, b9, ca, cb, cc, cd, ce, B, a5, o int32
	var a6, p, q, cf, cg, ch, ci, cj, ck, cl, f, cm, cn, at, a7, co int32
	var au, a8, cp, cq, S, n, cr, cs, av, a9, ct, ba, cu, cv, bb, cw int32
	var C, cx, bc, D, cy, cz, cA, cB, cC, u, cD, cE, cF, cG, cH, cI int32
	var T, aw, ax, ay, az, bd, cJ, cK, cL, cM, cN, cO, cP, be, cQ, cR int32
	var aA, cS, bf, cT, cU, bg, cV, cW, cX, cY, cZ, c0, c1, v, c2, c3 int32
	var c4, bh, c5, aB, c6, c, E, c7, c8, bi, bj, aC, r, U, c9, F int32
	var bk, aD, aE, aF, da, bl, db, dc, bm, aG, dd, V, de, bn, aH, W int32
	var X, d, df, aI, dg, dh, di, dj, dk, G, dl, dm, dn, do, H, e int32
	var bo, bp, dp, dq, dr, ds, dt, du, dv, Y, dw, dx, bq, dy, Z, w int32
	var dz, br, bs, dA, dB, aa, dC, dD, I, dE, dF, bt, dG, ab, dH, bu int32
	var bv, bw, dI, dJ, bx, by, dK, aJ, dL, dM, aK, aL, aM, dN, dO, dP int32
	var dQ, dR, dS, J, dT, dU, dV, dW, dX, ac, bz, dY, bA, bB, bC, ad int32
	var K, x, dZ, aN, d0, d1, d2, d3, d4, ae, d5, d6, d7, d8, af, aO int32
	var bD, bE, d9, ea, eb, ec, ed, ee, ef, bF, eg, eh, ei, aP, aQ, ej int32
	var bG, ek, el, bH, em, en, eo, ep, eq, er, es, ag, et, eu, ev, bI int32
	var ew, ah, ex, ey, ez, aR, eA, eB, bJ, bK, aS, L, y, eC, ai, aT int32
	var aU, eD, eE, eF, bL, eG, eH, bM, aV, aj, N, eI, eJ, eK, eL, eM int32
	var eN, bN, eO, eP, ak, al, eQ, eR, eS, eT, eU, eV, eW, bO, eX, eY int32
	var eZ, bP, e0, e1, e2, e3, e4, e5, e6, bQ, e7, e8, e9, fa, fb, bR int32
	var aW, bS, bT, am, aX, aY, aZ, a0, fc, z, O, P, Q, R, fd, fe int32
	var ff, an, ao, ap, aq, ar, fg, bU, fh, fi, fj, fk, fl, fm, fn, bV int32
	var fo, fp, fq, fr, fs, ft, fu, bW, fv, fw, a1, fx, bX, bY, fy, fz int32
	var fA, fB, fC, fD, fE, bZ, fF, fG, fH, fI, fJ, fK, fL, a2, b0, b1 int32
	var b2, b3, fM, fN, fO, g, h, i, j, k, l, fP, fQ, fR, fS, fT int32
	var fU, A, fV, fW, fX int32
	var fY, a3, fZ, f0, as, f1, a4, f2 int64
	s = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	B = l0
	a5 = s
	o = s
	a6 = s
	p = s
	q = s
k:
	cf = m.G1
	if cf == 2 {
		goto l
	}
	f = s
m:
	cm = m.G1
	if cm == 0 {
		goto n
	}
	S = a5
	n = a6
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	C = S
q:
	cx = m.G1
	bc = 0
	if base.B2i32(cx == bc)|base.B2i32(f == bc) != 0 {
		goto r
	}
	aB = B
s:
	c6 = m.G1
	if c6 == 0 {
		am = aB
		aX = C
		aY = o
		aZ = p
		a0 = q
		goto f
	}
	c = aB
	E = C
t:
	c7 = m.G1
	if c7 == 0 {
		goto u
	}
	aC = E
	r = p
	U = q
v:
	c9 = m.G1
	if c9 == 0 {
		goto w
	}
	aE = aC
	aF = o
x:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	bm = aE
	aG = aF
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	W = bm
	X = aG
	d = U
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	bA = W
	bB = X
	bC = r
H:
	ad = bA
	K = bB
	x = bC
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ah = ad
K:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	aR = ah
M:
	eA = m.G1
	if eA == 0 {
		goto N
	}
	aS = aR
	L = K
	y = x
O:
	eC = m.G1
	if eC == 0 {
		goto P
	}
	aU = aS
Q:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	bL = aU
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	aj = bL
	N = L
W:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	fb = m.G1
	if fb == 0 {
		goto Z
	}
	bS = aj
	bT = y
aa:
	am = c
	aX = bS
	aY = N
	aZ = bT
	a0 = d
f:
	fc = m.G1
	if fc == 0 {
		goto ab
	}
	z = am
	O = aX
	P = aY
	Q = aZ
	R = a0
c:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	ff = m.G1
	if ff == 0 {
		goto ae
	}
	an = z
	ao = O
	ap = P
	aq = Q
	ar = R
g:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	fL = m.G1
	if fL == 0 {
		goto ah
	}
	a2 = an
	b0 = ao
	b1 = ap
	b2 = aq
	b3 = ar
ai:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	fO = m.G1
	if fO == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = b9
	a5 = ce
	o = ca
	a6 = cb
	p = cc
	q = cd
	goto k
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = l
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	m.StepsLeft = b
	return 0
l:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	f = cl
	goto m
n:
	cn = m.G0
	at = 16
	a7 = cn - at
	m.G0 = a7
	co = m.G0
	au = co - at
	m.G0 = au
	m.StepsLeft = b - 1
	a8 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a8
	cp = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	cq = Fn10832(m, cp)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + at
	S = base.B2i32(cq != 0)
	n = a7
	goto o
p:
	if S != 0 {
		c = B
		E = S
		goto t
	}
	cs = m.G0
	av = cs - 16
	m.G0 = av
	m.StepsLeft = b - 1
	a9 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a9
	ct = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	ba = Fn10856(m, ct)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto am
	}
	bb = 0
an:
	m.G0 = av + 16
	m.StepsLeft = b - 1
	cw = Fn10005(m, bb)
	a = m.M
	b = m.StepsLeft
	C = cw
	goto q
am:
	cu = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+32)))
	bb = cv
	goto an
r:
	D = 0
	cy = m.G1
	if cy == 2 {
		goto ao
	}
	T = B
	aw = C
	ax = D
	ay = D
	az = D
	bd = D
ap:
	cJ = m.G1
	if cJ == 2 {
		goto aq
	}
	be = D
ar:
	cQ = m.G1
	if cQ == 0 {
		goto as
	}
	aA = bd
at:
	cS = m.G1
	bf = 0
	if base.B2i32(cS == bf)|base.B2i32(be == bf) != 0 {
		goto au
	}
	bg = T
av:
	cV = m.G1
	if cV == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c5 = m.G1
	if c5 == 1 {
		g = B
		h = C
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aB = bh
	goto s
ao:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	T = cD
	aw = cE
	ax = cF
	ay = cG
	az = cH
	bd = cI
	goto ap
ax:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aA
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	bh = 0
	goto h
aq:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	be = cP
	goto ar
as:
	m.StepsLeft = b - 1
	cR = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	aA = cR
	goto at
au:
	m.StepsLeft = b - 1
	cT = Fn4917(m, T, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto ax
	}
	bg = cT
	goto av
aw:
	bh = bg
	goto h
u:
	if c == 0 {
		z = c
		O = E
		P = o
		Q = p
		R = q
		goto c
	}
	if c&3 != 0 {
		z = c
		O = E
		P = o
		Q = p
		R = q
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c8&31 != 12 {
		z = c
		O = E
		P = o
		Q = p
		R = q
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = bi & -2
	aC = bj
	r = bi
	U = bj
	goto v
w:
	F = aC
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(F == 25615092)
	if F == 25615092 {
		bm = F
		aG = bk
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if aD != 0 {
		F = aD
		goto ay
	}
	aE = aD
	aF = bk
	goto x
y:
	m.StepsLeft = b - 1
	Fn5123(m, U, 25615092)
	a = m.M
	b = m.StepsLeft
	bl = 1
	db = m.G1
	if db == bl {
		g = c
		h = aE
		i = aF
		j = r
		k = U
		l = bl
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	V = c + 20
	if r&1 != 0 {
		goto az
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	bn = de
aA:
	aH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if aH == 0 {
		an = c
		ao = aH
		ap = aG
		aq = r
		ar = V
		goto g
	}
	W = aH
	X = n + 8
	d = V
	goto D
az:
	bn = V
	goto aA
E:
	aI = 0
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	H = X
	e = W
	bo = aI
	bp = aI
	a3 = 0
aC:
	dp = m.G1
	if dp == 2 {
		goto aD
	}
	Y = aI
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	Z = bo
	w = bp
aG:
	dz = m.G1
	br = 0
	if base.B2i32(dz == br)|base.B2i32(Y == br) != 0 {
		goto aH
	}
	as = a3
aI:
	dB = m.G1
	if dB != 0 {
		goto aJ
	}
	aa = base.B2i32(as < 0)
aK:
	dC = m.G1
	if dC == 0 {
		goto aL
	}
	I = aa
aM:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(Y == 1) != 0 {
		goto aN
	}
	ab = w
aO:
	dH = m.G1
	bu = 0
	if base.B2i32(dH == bu)&base.B2i32(bu <= ab) != 0 {
		bx = I
		by = ab
		goto aP
	}
	bv = I
	bw = ab
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
	bx = bv
	by = bw
aP:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
aT:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(Y == 2) != 0 {
		goto aU
	}
b:
	dW = m.G1
	if dW == 1 {
		g = c
		h = W
		i = X
		j = r
		k = d
		l = 2
		goto a
	}
	goto F
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	dm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fY = *(*int64)(unsafe.Add(a, uint32(G)+16))
	do = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = dl
	e = do
	bo = dm
	bp = dn
	a3 = fY
	goto aC
d:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aM
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = a4
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 24
	goto b
aD:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	Y = dv
	goto aE
aF:
	if e != 0 {
		bq = e + 44
		base.MemoryFill(m, bq, int32(0), int32(1024))
		dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
		Z = dy
		w = bq
		goto aG
	}
	m.StepsLeft = b - 1
	dx = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dx))) = 28
	fZ = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(H))) = fZ
	goto b
aH:
	bs = 0
	m.StepsLeft = b - 1
	f0 = Fn12487(m, Z, 0, bs)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		aK = Z
		aL = w
		a4 = a3
		aM = bs
		goto d
	}
	as = f0
	goto aI
aJ:
	aa = Z
	goto aK
aL:
	if aa != 0 {
		bv = aa
		bw = w
		goto aQ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = dD
	goto aM
aN:
	m.StepsLeft = b - 1
	dF = Fn12490(m, I, w, 1024)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dG = m.G1
	if dG == bt {
		aK = I
		aL = w
		a4 = as
		aM = bt
		goto d
	}
	ab = dF
	goto aO
aR:
	f1 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(H))) = f1
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dJ | 2
	goto b
aS:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn261(m, H, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		aK = bx
		aL = by
		a4 = as
		aM = 2
		goto d
	}
	goto b
G:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bz = base.B2i32(ac == 0)
	if ac == 0 {
		am = c
		aX = ac
		aY = bz
		aZ = r
		a0 = d
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bA = ac
	bB = bz
	bC = dY
	goto H
J:
	aN = 0
	d0 = m.G1
	if d0 == 2 {
		goto aV
	}
	af = ad
	aO = x
	bD = aN
	bE = aN
aW:
	d9 = m.G1
	if d9 == 2 {
		goto aX
	}
	bF = aN
aY:
	eg = m.G1
	if eg == 0 {
		goto aZ
	}
	aP = bD
	aQ = bE
a0:
	ej = m.G1
	bG = 0
	if base.B2i32(ej == bG)|base.B2i32(bF == bG) != 0 {
		goto a1
	}
	bH = af
a2:
	em = m.G1
	if em == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		g = c
		h = ad
		i = K
		j = x
		k = d
		l = 3
		goto a
	}
	ah = bI
	goto K
aV:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 16
	d4 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = d5
	aO = d6
	bD = d8
	bE = d7
	goto aW
a4:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	bI = 0
	goto i
aX:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bF = ef
	goto aY
aZ:
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	ei = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aP = eh
	aQ = ei
	goto a0
a1:
	m.StepsLeft = b - 1
	ek = Fn9524(m, aP, af, aO, aQ)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a4
	}
	bH = ek
	goto a2
a3:
	bI = bH
	goto i
L:
	m.StepsLeft = b - 1
	ey = Fn11084(m, ah)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		g = c
		h = ah
		i = K
		j = x
		k = d
		l = 4
		goto a
	}
	aR = ey
	goto M
N:
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if eB&31 != 12 {
		a2 = c
		b0 = aR
		b1 = K
		b2 = x
		b3 = d
		goto ai
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bK = bJ & -2
	aS = bK
	L = bK
	y = bJ
	goto O
P:
	ai = aS
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 25615092 {
		bL = ai
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aT != 0 {
		ai = aT
		goto a5
	}
	aU = aT
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5123(m, L, 25615092)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = c
		h = aU
		i = L
		j = y
		k = d
		l = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if y&1 != 0 {
		goto a6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = eH
a7:
	aV = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if aV == 0 {
		an = c
		ao = aV
		ap = L
		aq = y
		ar = d
		goto g
	}
	aj = aV
	N = n + 8
	goto W
a6:
	bM = d
	goto a7
X:
	eJ = m.G1
	if eJ == 2 {
		goto a8
	}
	ak = N
	al = aj
a9:
	eQ = m.G1
	if eQ == 2 {
		goto ba
	}
	bO = 0
bb:
	eX = m.G1
	if eX|al == 0 {
		goto bc
	}
	eZ = m.G1
	bP = 0
	if base.B2i32(eZ == bP)|base.B2i32(bO == bP) != 0 {
		goto bd
	}
e:
	fa = m.G1
	if fa == 1 {
		g = c
		h = aj
		i = N
		j = y
		k = d
		l = 6
		goto a
	}
	goto Y
a8:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 8
	eN = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bN)))
	eP = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ak = eO
	al = eP
	goto a9
be:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ak
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = al
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	goto e
ba:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bO = eW
	goto bb
bc:
	m.StepsLeft = b - 1
	eY = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eY))) = 28
	f2 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ak))) = f2
	goto e
bd:
	m.StepsLeft = b - 1
	Fn261(m, ak, al)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto be
	}
	goto e
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aW != 0 {
		ad = aW
		K = N
		x = bR
		goto I
	}
	bS = aW
	bT = bR
	goto aa
ab:
	m.G0 = n + 16
	m.StepsLeft = b
	return am
ac:
	m.StepsLeft = b - 1
	Fn5124(m, z, 25238146)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = z
		h = O
		i = P
		j = Q
		k = R
		l = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bU = 0
	fh = m.G1
	if fh == 2 {
		goto bf
	}
	bV = bU
bg:
	fo = m.G1
	if fo == 2 {
		goto bh
	}
	bW = bU
bi:
	fv = m.G1
	if fv == 0 {
		goto bj
	}
	a1 = bV
bk:
	fx = m.G1
	bX = 0
	if base.B2i32(fx == bX)|base.B2i32(bW == bX) != 0 {
		goto bl
	}
bm:
	fz = m.G1
	if fz == 0 {
		goto bn
	}
bo:
	fK = m.G1
	if fK == 1 {
		g = an
		h = ao
		i = ap
		j = aq
		k = ar
		l = 8
		goto a
	}
	goto ag
bf:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bV = fn
	goto bg
bp:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bY
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + bZ
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = a1
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + bZ
	goto bo
bh:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bW = fu
	goto bi
bj:
	fw = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = fw
	goto bk
bl:
	bY = 0
	m.StepsLeft = b - 1
	Fn5083(m, a1, 25270122, bY)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bp
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn5124(m, a2, 25238146)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		g = a2
		h = b0
		i = b1
		j = b2
		k = b3
		l = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b4, b5, b6, b7, b8, x, b9, ca, cb, cc, cd, b, s, f, a1 int32
	var F, ce, cf, cg, ch, ci, cj, ck, g, cl, G, cm, H, cn, a2, ac int32
	var a3, co, cp, ad, cq, a4, cr, I, ae, af, a5, cs, ag, a6, ah, a7 int32
	var ai, ct, cu, y, cv, cw, a8, cx, cy, aj, cz, ak, al, am, cA, a9 int32
	var ba, an, cB, bb, ao, cC, bc, cD, bd, cE, be, bf, bg, bh, ap, v int32
	var cF, aq, bi, ar, J, cG, bj, bk, as, w, cH, at, cI, bl, cJ, K int32
	var cK, cL, au, cM, cN, cO, L, cP, cQ, bm, N, av, cR, O, cS, aw int32
	var cT, cU, ax, cV, cW, bn, cX, ay, bo, az, cY, P, cZ, aA, c0, c1 int32
	var Q, c2, c3, bp, t, bq, br, e, c4, c5, aB, c6, R, bs, bt, aC int32
	var S, c7, c8, c9, aD, da, aE, bu, bv, bw, db, h, dc, T, dd, bx int32
	var by, de, df, dg, bz, bA, bB, dh, bC, di, dj, bD, bE, bF, dk, bG int32
	var dl, dm, U, z, dn, bH, do, aF, V, dp, W, X, A, bI, dq, aG int32
	var bJ, aH, bK, aI, dr, ds, B, dt, du, bL, dv, dw, Y, bM, dx, aJ int32
	var bN, bO, bP, aK, aL, aM, dy, bQ, aN, dz, dA, aO, dB, aP, bR, bS int32
	var bT, dC, d, i, k, j, dD, C, dE, bU, bV, dF, dG, aQ, dH, bW int32
	var dI, aR, aS, dJ, Z, aT, aU, bX, dK, aV, bY, aW, bZ, aX, dL, dM int32
	var D, dN, dO, b0, dP, dQ, aY, dR, aa, b1, dS, aZ, b2, dT, dU, a0 int32
	var dV, b3, dW, u, dX, l, n, o, p, q, r, dY, dZ, d0, d1, d2 int32
	var d3, E, d4, d5, d6 int32
	ab = 0
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	b = l0
	s = l1
	f = l2
	a1 = ab
	F = ab
j:
	ce = m.G1
	if ce == 2 {
		goto k
	}
	g = ab
l:
	cl = m.G1
	if cl != 0 {
		goto m
	}
	G = base.B2i32(f == 0)
n:
	cm = m.G1
	if cm == 0 {
		goto o
	}
	H = G
p:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(g == a2) != 0 {
		goto q
	}
	ad = F
r:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	bb = H
	ao = ad
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	be = s
	bf = bb
	bg = ao
v:
	bh = be
	ap = bf
	v = bg
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	ar = bh
	J = ap
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	as = ar
	w = J
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	K = as
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	au = K
E:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	L = au
G:
	cP = m.G1
	if cP == 0 {
		goto H
	}
	bm = L
I:
	N = bm
	av = w
e:
	cR = m.G1
	if cR != 0 {
		goto J
	}
	O = 0
K:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	ax = N
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	ay = ax
	bo = O
	az = v
O:
	cY = m.G1
	if cY != 0 {
		goto P
	}
	P = 0
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	Q = f
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	bp = Q
U:
	t = ay
	bq = bp
	br = P
	e = az
V:
	c4 = m.G1
	if c4 == 0 {
		goto W
	}
	aB = bq
X:
	c6 = m.G1
	if c6|aB == 0 {
		goto Y
	}
	aC = aB
	S = br
Z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	aD = aC
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
	bu = aD
ad:
	bv = bu
	bw = S
ae:
	db = m.G1
	if db == 0 {
		goto af
	}
	aF = bv
	V = bw
ag:
	dp = m.G1
	if dp == 0 {
		goto ah
	}
	aK = aF
	aL = V
	aM = e
ai:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	aO = b
ak:
	dB = m.G1
	if dB == 0 {
		goto al
	}
	aP = aO
	bR = aK
	bS = aL
	bT = aM
am:
	dC = m.G1
	if dC == 0 {
		goto an
	}
	d = aP
	i = bR
	k = bS
	j = bT
b:
	dD = m.G1
	if dD != 0 {
		goto ao
	}
	C = 0
ap:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	aQ = i
ar:
	dH = m.G1
	if dH == 0 {
		goto as
	}
	aR = aQ
	aS = j
at:
	dJ = m.G1
	if dJ == 0 {
		goto au
	}
	b1 = aR
av:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 8) != 0 {
		goto aw
	}
	a0 = d
ax:
	dV = m.G1
	if dV == 0 {
		goto ay
	}
	b3 = a0
az:
	dW = m.G1
	if dW == 0 {
		goto aA
	}
aB:
	u = C
c:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = b9
	s = cd
	f = ca
	a1 = cb
	F = cc
	goto j
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = q
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	m.StepsLeft = c
	return 0
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto l
m:
	G = a1
	goto n
o:
	if G != 0 {
		bb = G
		ao = F
		goto t
	}
	H = 0
	goto p
q:
	ac = 1
	a3 = 0
	m.StepsLeft = c - 1
	co = Fn824(m, b, 25165998, ac, ac, a3)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == ac {
		l = b
		n = s
		o = f
		p = H
		q = F
		r = a3
		goto a
	}
	ad = co
	goto r
s:
	if ad == 0 {
		u = H
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == cr {
		goto aD
	}
	ak = a4
aE:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = ak + 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	cA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = 0
	if a9 < al {
		goto aF
	}
	ba = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA + ba
	an = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an + 1
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if cB == 10 {
		bh = s
		ap = am
		v = an
		goto w
	}
	t = s
	bq = f
	br = am
	e = an
	goto V
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c
	return 0
aD:
	I = b + 116
	ae = b + 124
	af = b + 120
	a5 = 0
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = cs - ag
	if 1073741822 < a6 {
		aj = a5
		goto f
	}
	ah = 1
	a7 = a6 << (uint(ah) % 32)
	if uint32(a7) <= uint32(ah) {
		goto aI
	}
	ai = a7
aJ:
	if ag != 0 {
		goto aK
	}
	m.StepsLeft = c - 1
	cu = Fn12741(m, ai)
	a = m.M
	c = m.StepsLeft
	y = cu
aL:
	if y == 0 {
		aj = a5
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y + (cv - cw)
	a8 = 1
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y + (cx-cy)<<(uint(a8)%32)
	*(*int32)(unsafe.Add(a, uint32(I))) = y
	aj = a8
f:
	if aj == 0 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	ak = cz
	goto aE
aI:
	ai = ah
	goto aJ
aK:
	m.StepsLeft = c - 1
	ct = Fn12747(m, ag, ai)
	a = m.M
	c = m.StepsLeft
	y = ct
	goto aL
aF:
	ba = al
	goto aG
u:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	cD = base.B2i32(bc != 10)
	if bc != 10 {
		ay = s
		bo = cD
		az = ao
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	be = bd
	bf = cE
	bg = bd - 1
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	aq = ap - 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	ar = bi
	J = aq
	goto y
z:
	if f != 0 {
		N = ar
		av = J
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = base.B2i32(bj == 0)
	if bj == 0 {
		N = bk
		av = J
		goto e
	}
	as = bk
	w = 0
	goto A
B:
	at = 0
	m.StepsLeft = c - 1
	cI = Fn824(m, b, 25349483, at, at, at)
	a = m.M
	c = m.StepsLeft
	bl = 1
	cJ = m.G1
	if cJ == bl {
		l = b
		n = as
		o = f
		p = w
		q = v
		r = bl
		goto a
	}
	K = cI
	goto C
D:
	cL = base.B2i32(K == 0)
	if K == 0 {
		u = w
		goto c
	}
	au = cL
	goto E
F:
	m.StepsLeft = c - 1
	cN = Fn823(m, b)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		l = b
		n = au
		o = f
		p = w
		q = v
		r = 2
		goto a
	}
	L = cN
	goto G
H:
	cQ = base.B2i32(L == 0)
	if L == 0 {
		u = w
		goto c
	}
	bm = cQ
	goto I
J:
	O = av
	goto K
L:
	aw = 0
	m.StepsLeft = c - 1
	cT = Fn824(m, b, 25165942, aw, aw, aw)
	a = m.M
	c = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = b
		n = N
		o = f
		p = O
		q = v
		r = 3
		goto a
	}
	ax = cT
	goto M
N:
	if ax == 0 {
		u = O
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = cW - 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	cX = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	m.StepsLeft = c
	return 1
P:
	P = bo
	goto Q
R:
	aA = 0
	m.StepsLeft = c - 1
	c0 = Fn824(m, b, 25349483, aA, aA, aA)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		l = b
		n = ay
		o = f
		p = P
		q = az
		r = 4
		goto a
	}
	Q = c0
	goto S
T:
	c3 = base.B2i32(Q == 0)
	if Q == 0 {
		u = P
		goto c
	}
	bp = c3
	goto U
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = c5
	goto X
Y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bt = base.B2i32(bs <= R)
	if bs <= R {
		bv = bt
		bw = R
		goto ae
	}
	aC = bt
	S = R
	goto Z
aa:
	m.StepsLeft = c - 1
	c8 = Fn823(m, b)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		l = b
		n = t
		o = aC
		p = S
		q = e
		r = 5
		goto a
	}
	aD = c8
	goto ab
ac:
	if aD == 0 {
		goto aM
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE != 0 {
		d = b
		i = aE
		k = S
		j = e
		goto b
	}
	bu = aE
	goto ad
aM:
	m.StepsLeft = c
	return 0
af:
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	T = dc - 5
	switch T {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	default:
		d = b
		i = h
		k = T
		j = e
		goto b
	case 4:
		goto aQ
	}
d:
	dn = base.B2i32(128 < uint32(z))
	if 128 < uint32(z) {
		d = b
		i = dn
		k = U
		j = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	do = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aF = bH
	V = base.B2i32(bH != do)
	goto ag
aQ:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bE = base.B2i32(bD-h < 112)
	if bD-h < 112 {
		d = b
		i = h
		k = bE
		j = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dk = base.B2i32(bF != 10)
	if bF != 10 {
		d = b
		i = dk
		k = bE
		j = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = bG
	z = bG + (dl + dm)
	goto d
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bA = base.B2i32(bz-h < 112)
	if bz-h < 112 {
		d = b
		i = h
		k = bA
		j = e
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dh = base.B2i32(bB != 8)
	if bB != 8 {
		d = b
		i = dh
		k = bA
		j = e
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	di = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = bC
	z = bC + (di + dj)
	goto d
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bx != 0 {
		d = b
		i = bx
		k = T
		j = e
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+216))
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	df = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = by
	z = by + (de + (df + dg))
	goto d
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = T
	z = dd
	goto d
ah:
	if V == 0 {
		goto aR
	}
	aJ = aF
	bN = V
	bO = e
aS:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 9
	bP = aJ + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	aK = bP
	aL = bN
	aM = bO
	goto ai
aR:
	W = b + 84
	X = b + 92
	A = b + 88
	bI = 0
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	bJ = dq - aG
	if 1073741822 < bJ {
		Y = bI
		goto g
	}
	aH = 1
	bK = bJ << (uint(aH) % 32)
	if uint32(bK) <= uint32(aH) {
		goto aT
	}
	aI = bK
aU:
	if aG != 0 {
		goto aV
	}
	m.StepsLeft = c - 1
	ds = Fn12741(m, aI)
	a = m.M
	c = m.StepsLeft
	B = ds
aW:
	if B == 0 {
		Y = bI
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	du = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B + (dt - du)
	bL = 1
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + (dv-dw)<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	Y = bL
g:
	bM = base.B2i32(Y == 0)
	if Y == 0 {
		aP = b
		bR = X
		bS = bM
		bT = A
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	aJ = dx
	bN = bM
	bO = A
	goto aS
aT:
	aI = aH
	goto aU
aV:
	m.StepsLeft = c - 1
	dr = Fn12747(m, aG, aI)
	a = m.M
	c = m.StepsLeft
	B = dr
	goto aW
aj:
	bQ = 0
	aN = 1
	m.StepsLeft = c - 1
	dz = Fn822(m, b, t, bQ, bQ, aN, aN)
	a = m.M
	c = m.StepsLeft
	dA = m.G1
	if dA == aN {
		l = b
		n = t
		o = aK
		p = aL
		q = aM
		r = 6
		goto a
	}
	aO = dz
	goto ak
al:
	m.StepsLeft = c
	return aO
an:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	m.StepsLeft = c
	return 0
ao:
	C = k
	goto ap
aq:
	bU = 1
	bV = 0
	m.StepsLeft = c - 1
	dF = Fn824(m, d, 25331571, bU, bV, bV)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == bU {
		l = d
		n = t
		o = i
		p = C
		q = j
		r = 7
		goto a
	}
	aQ = dF
	goto ar
as:
	if aQ == 0 {
		u = C
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aR = bW
	aS = base.B2i32(bW != dI)
	goto at
au:
	if aS == 0 {
		goto aX
	}
	aa = aR
aY:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aa + 4
	b1 = aa
	goto av
aX:
	Z = d + 84
	aT = d + 92
	aU = d + 88
	bX = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	bY = dK - aV
	if 1073741822 < bY {
		aY = bX
		goto h
	}
	aW = 1
	bZ = bY << (uint(aW) % 32)
	if uint32(bZ) <= uint32(aW) {
		goto aZ
	}
	aX = bZ
a0:
	if aV != 0 {
		goto a1
	}
	m.StepsLeft = c - 1
	dM = Fn12741(m, aX)
	a = m.M
	c = m.StepsLeft
	D = dM
a2:
	if D == 0 {
		aY = bX
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	dO = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D + (dN - dO)
	b0 = 1
	dP = *(*int32)(unsafe.Add(a, uint32(aU)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = D + (dP-dQ)<<(uint(b0)%32)
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	aY = b0
h:
	if aY == 0 {
		b3 = d
		goto az
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aT)))
	aa = dR
	goto aY
aZ:
	aX = aW
	goto a0
a1:
	m.StepsLeft = c - 1
	dL = Fn12747(m, aV, aX)
	a = m.M
	c = m.StepsLeft
	D = dL
	goto a2
aw:
	aZ = 0
	b2 = 1
	m.StepsLeft = c - 1
	dT = Fn822(m, d, t, aZ, aZ, b2, aZ)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == b2 {
		l = d
		n = t
		o = b1
		p = C
		q = aS
		r = 8
		goto a
	}
	a0 = dT
	goto ax
ay:
	m.StepsLeft = c
	return a0
aA:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1
	goto aB
aC:
	m.StepsLeft = c
	return u
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, cg, ch, ci, cj, ck, f, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var b, aq, a9, ba, bb, bc, bd, be, bf, cu, cv, cw, cx, cy, cz, cA int32
	var g, cB, cC, bg, bh, ar, e, j, cD, as, cE, at, bi, bj, cF, cG int32
	var v, bk, bl, c, bm, w, cH, cI, cJ, cK, x, s, y, cL, bn, bo int32
	var cM, bp, cN, cO, bq, au, av, aw, cP, k, P, z, ax, cQ, br, bs int32
	var cR, cS, cT, cU, cV, Q, cW, cX, cY, cZ, R, ay, az, bt, c0, c1 int32
	var c2, c3, c4, c5, c6, bu, c7, c8, aA, c9, bv, da, db, bw, dc, dd int32
	var de, df, dg, dh, di, S, dj, dk, dl, bx, dm, aB, dn, do, T, A int32
	var dp, aC, dq, dr, by, ds, dt, du, bz, bA, U, aD, aE, dv, bB, bC int32
	var dw, bD, dx, dy, bE, aF, aG, aH, dz, t, V, B, aI, dA, bF, dB int32
	var dC, dD, dE, dF, W, dG, dH, dI, dJ, X, aJ, aK, bG, dK, dL, dM int32
	var dN, dO, dP, dQ, bH, dR, dS, aL, dT, bI, dU, dV, bJ, dW, dX, dY int32
	var dZ, d0, d1, d2, Y, d3, d4, d5, bK, d6, aM, d7, d8, Z, C, d9 int32
	var bL, ea, eb, bM, ec, ed, aN, bN, aa, aO, aP, ee, bO, bP, ef, bQ int32
	var eg, eh, bR, aQ, aR, aS, ei, u, ab, E, aT, ej, bS, ek, el, em int32
	var en, eo, ac, ep, eq, er, es, ad, aU, aV, bT, et, eu, ev, ew, ex int32
	var ey, ez, bU, eA, eB, aW, eC, bV, eD, eE, bW, eF, eG, eH, eI, eJ int32
	var eK, eL, ae, eM, eN, eO, bX, eP, aX, eQ, eR, af, F, eS, bY, eT int32
	var eU, bZ, eV, eW, eX, b0, b1, G, ag, H, ah, eY, b2, ai, aY, aZ int32
	var eZ, b3, a0, e0, b4, e1, e2, b5, a1, a2, a3, a4, e3, D, aj, a5 int32
	var I, ak, e4, b6, e5, e6, e7, e8, e9, al, fa, fb, fc, fd, am, a6 int32
	var a7, b7, fe, ff, fg, fh, fi, fj, fk, b8, fl, fm, a8, fn, b9, fo int32
	var fp, ca, fq, fr, fs, ft, fu, fv, fw, an, fx, fy, fz, cb, fA, ao int32
	var fB, fC, ap, fD, cc, fE, fF, cd, fG, fH, fI, J, K, L, N, O int32
	var fJ, ce, fK, fL, fM, fN, cf, fO, fP, l, n, o, p, q, r, fQ int32
	var fR, fS, fT, fU, fV, h, fW, fX, fY int32
	i = 0
	cg = m.G1
	if cg == 2 {
		goto n
	}
	b = l0
	aq = l1
	a9 = i
	ba = i
	bb = i
	bc = i
	bd = i
	be = i
	bf = i
o:
	cu = m.G1
	if cu == 2 {
		goto p
	}
	g = i
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	ar = a9
	e = bd
	j = be
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	at = aq
	bi = ar
	bj = ba
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	v = bf
w:
	bk = at
	bl = bi
	c = bj
	bm = bb
	w = bc
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cH = m.G1
	if cH == 0 {
		goto y
	}
	x = bk
	s = bl
	y = bm
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	k = x
	P = s
	z = y
	ax = w
B:
	cQ = m.G1
	br = 0
	if base.B2i32(cQ == br)|base.B2i32(g == br) != 0 {
		goto C
	}
	aB = P
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	T = aB
	A = ax
F:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	by = T
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	bA = k
	U = by
	aD = z
	aE = A
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	t = bA
	V = U
	B = aD
	aI = aE
L:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	aM = V
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	Z = aM
	C = aI
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bM = Z
R:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	bN = t
	aa = bM
	aO = B
	aP = C
T:
	ee = m.G1
	if ee == 0 {
		goto U
	}
	u = bN
	ab = aa
	E = aO
	aT = aP
V:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	aX = ab
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	af = aX
	F = aT
Z:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	bZ = af
ab:
	eV = m.G1
	if eV == 0 {
		goto ac
	}
	b1 = bZ
ad:
	G = u
	ag = b1
	H = E
	ah = F
e:
	eY = m.G1
	if eY == 0 {
		goto ae
	}
	b2 = G
	ai = ag
	aY = H
	aZ = ah
af:
	eZ = m.G1
	if eZ == 0 {
		goto ag
	}
	D = b2
	aj = ai
	a5 = c
	I = aY
	ak = aZ
ah:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	ao = a5
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	ap = aj
al:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	cd = ap
an:
	fG = m.G1
	if fG == 0 {
		goto ao
	}
	J = D
	K = cd
	L = ao
	N = I
	O = ak
c:
	fJ = m.G1
	if fJ == 0 {
		goto ap
	}
aq:
	fK = m.G1
	if fK == 0 {
		goto d
	}
ar:
	fL = m.G1
	if fL == 0 {
		goto as
	}
d:
	fO = m.G1
	if fO == 0 {
		goto at
	}
b:
	fP = m.G1
	if fP == 0 {
		goto au
	}
av:
	m.StepsLeft = d
	return
n:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = cl
	aq = ct
	a9 = cm
	ba = cn
	bb = co
	bc = cp
	bd = cq
	be = cr
	bf = cs
	goto o
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = r
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 36
	m.StepsLeft = d
	return
p:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto q
r:
	cC = m.G0
	bg = cC + -64
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ar = base.B2i32(bh == 0)
	e = bg
	j = bh
	goto s
t:
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cE = base.B2i32(as == 0)
	if as == 0 {
		goto b
	}
	at = base.B2i32(aq == 0)
	bi = cE
	bj = as
	goto u
v:
	if at != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	v = cG
	goto w
y:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(uint32(cK)>>8)&127 - 14
	s = cJ
	y = cI
	goto z
A:
	switch x {
	case 0:
	case 1:
		bA = x
		U = s
		aD = y
		aE = w
		goto J
	case 2:
		bN = x
		aa = s
		aO = y
		aP = w
		goto T
	default:
		b2 = x
		ai = s
		aY = y
		aZ = w
		goto af
	}
	bn = 0
	if s != y {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo != s {
		au = bn
		av = 0
		aw = bo
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp + cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq + bp
	au = cO
	av = cM
	aw = bq
f:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	k = au
	P = cP
	z = av
	ax = aw
	goto B
aw:
	au = bn
	av = 0
	aw = w
	goto f
C:
	bs = 0
	cR = m.G1
	if cR == 2 {
		goto ax
	}
	R = 25245620
	ay = 13
	az = P
	bt = bs
ay:
	c0 = m.G1
	if c0 == 2 {
		goto az
	}
	bu = bs
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	aA = bt
aC:
	c9 = m.G1
	bv = 0
	if base.B2i32(c9 == bv)|base.B2i32(bu == bv) != 0 {
		goto aD
	}
	bw = R
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		l = k
		n = P
		o = c
		p = z
		q = ax
		r = 0
		goto a
	}
	aB = bx
	goto D
ax:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cW
	ay = cX
	az = cY
	bt = cZ
	goto ay
aG:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bx = 0
	goto g
az:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bu = c6
	goto aA
aB:
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = c8
	goto aC
aD:
	m.StepsLeft = d - 1
	da = Fn9524(m, aA, R, ay, az)
	a = m.M
	d = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aG
	}
	bw = da
	goto aE
aF:
	bx = bw
	goto g
E:
	do = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	T = e + 16
	A = do
	goto F
G:
	aC = 1
	m.StepsLeft = d - 1
	dq = Fn10885(m, A, v, aC, T)
	a = m.M
	d = m.StepsLeft
	dr = m.G1
	if dr == aC {
		l = k
		n = T
		o = c
		p = z
		q = A
		r = aC
		goto a
	}
	by = dq
	goto H
I:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	du = dt | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(du)
	bz = base.B2i32(k == 0)
	if k == 0 {
		J = k
		K = bz
		L = c
		N = z
		O = A
		goto c
	}
	G = k
	ag = bz
	H = z
	ah = A
	goto e
K:
	bB = 0
	if U != aD {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC != U {
		aF = bB
		aG = 0
		aH = bC
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD + dx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE + bD
	aF = dy
	aG = dw
	aH = bE
h:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t = aF
	V = dz
	B = aG
	aI = aH
	goto L
aH:
	aF = bB
	aG = 0
	aH = aE
	goto h
M:
	bF = 0
	dB = m.G1
	if dB == 2 {
		goto aI
	}
	X = 25174291
	aJ = 12
	aK = V
	bG = bF
aJ:
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	bH = bF
aL:
	dR = m.G1
	if dR == 0 {
		goto aM
	}
	aL = bG
aN:
	dT = m.G1
	bI = 0
	if base.B2i32(dT == bI)|base.B2i32(bH == bI) != 0 {
		goto aO
	}
	bJ = X
aP:
	dW = m.G1
	if dW == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d6 = m.G1
	if d6 == 1 {
		l = t
		n = V
		o = c
		p = B
		q = aI
		r = 2
		goto a
	}
	aM = bK
	goto N
aI:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dG
	aJ = dH
	aK = dI
	bG = dJ
	goto aJ
aR:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bK = 0
	goto i
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bH = dQ
	goto aL
aM:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = dS
	goto aN
aO:
	m.StepsLeft = d - 1
	dU = Fn9524(m, aL, X, aJ, aK)
	a = m.M
	d = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aR
	}
	bJ = dU
	goto aP
aQ:
	bK = bJ
	goto i
O:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aM
	Z = e + 32
	C = d8
	goto P
Q:
	bL = 1
	m.StepsLeft = d - 1
	ea = Fn10885(m, C, v, bL, Z)
	a = m.M
	d = m.StepsLeft
	eb = m.G1
	if eb == bL {
		l = t
		n = Z
		o = c
		p = B
		q = C
		r = 3
		goto a
	}
	bM = ea
	goto R
S:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	aN = ed | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(aN)
	if t != 0 {
		G = t
		ag = aN
		H = B
		ah = C
		goto e
	}
	J = t
	K = aN
	L = c
	N = B
	O = C
	goto c
U:
	bO = 0
	if aa != aO {
		goto aS
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bP != aa {
		aQ = bO
		aR = 0
		aS = bP
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ + eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR + bQ
	aQ = eh
	aR = ef
	aS = bR
j:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	u = aQ
	ab = ei
	E = aR
	aT = aS
	goto V
aS:
	aQ = bO
	aR = 0
	aS = aP
	goto j
W:
	bS = 0
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	ad = 25227041
	aU = 12
	aV = ab
	bT = bS
aU:
	et = m.G1
	if et == 2 {
		goto aV
	}
	bU = bS
aW:
	eA = m.G1
	if eA == 0 {
		goto aX
	}
	aW = bT
aY:
	eC = m.G1
	bV = 0
	if base.B2i32(eC == bV)|base.B2i32(bU == bV) != 0 {
		goto aZ
	}
	bW = ad
a0:
	eF = m.G1
	if eF == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		l = u
		n = ab
		o = c
		p = E
		q = aT
		r = 4
		goto a
	}
	aX = bX
	goto X
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)))
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ep
	aU = eq
	aV = er
	bT = es
	goto aU
a2:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aW
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	bX = 0
	goto k
aV:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bU = ez
	goto aW
aX:
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = eB
	goto aY
aZ:
	m.StepsLeft = d - 1
	eD = Fn9524(m, aW, ad, aU, aV)
	a = m.M
	d = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a2
	}
	bW = eD
	goto a0
a1:
	bX = bW
	goto k
Y:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aX
	af = e + 48
	F = eR
	goto Z
aa:
	bY = 1
	m.StepsLeft = d - 1
	eT = Fn10885(m, F, v, bY, af)
	a = m.M
	d = m.StepsLeft
	eU = m.G1
	if eU == bY {
		l = u
		n = af
		o = c
		p = E
		q = F
		r = 5
		goto a
	}
	bZ = eT
	goto ab
ac:
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	eX = eW | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(eX)
	b0 = base.B2i32(u == 0)
	if u == 0 {
		J = u
		K = b0
		L = c
		N = E
		O = F
		goto c
	}
	b1 = b0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	J = G
	K = ag
	L = c
	N = H
	O = ah
	goto c
ag:
	b3 = 0
	if ai != aY {
		goto a3
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a0 != ai {
		a1 = b3
		a2 = c
		a3 = 0
		a4 = a0
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4 + e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5 + b4
	a1 = e2
	a2 = b5
	a3 = e0
	a4 = a0
l:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	D = a1
	aj = e3
	a5 = a2
	I = a3
	ak = a4
	goto ah
a3:
	a1 = b3
	a2 = c
	a3 = 0
	a4 = aZ
	goto l
ai:
	b6 = 0
	e5 = m.G1
	if e5 == 2 {
		goto a4
	}
	am = 25275664
	a6 = 15
	a7 = aj
	b7 = b6
a5:
	fe = m.G1
	if fe == 2 {
		goto a6
	}
	b8 = b6
a7:
	fl = m.G1
	if fl == 0 {
		goto a8
	}
	a8 = b7
a9:
	fn = m.G1
	b9 = 0
	if base.B2i32(fn == b9)|base.B2i32(b8 == b9) != 0 {
		goto ba
	}
	ca = am
bb:
	fq = m.G1
	if fq == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fA = m.G1
	if fA == 1 {
		l = D
		n = aj
		o = a5
		p = I
		q = ak
		r = 6
		goto a
	}
	ao = cb
	goto aj
a4:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 16
	e9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	fb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = fa
	a6 = fb
	a7 = fc
	b7 = fd
	goto a5
bd:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	cb = 0
	goto m
a6:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b8 = fk
	goto a7
a8:
	fm = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = fm
	goto a9
ba:
	m.StepsLeft = d - 1
	fo = Fn9524(m, a8, am, a6, a7)
	a = m.M
	d = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bd
	}
	ca = fo
	goto bb
bc:
	cb = ca
	goto m
ak:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = fC
	goto al
am:
	cc = 1
	m.StepsLeft = d - 1
	fE = Fn10885(m, ap, v, cc, e)
	a = m.M
	d = m.StepsLeft
	fF = m.G1
	if fF == cc {
		l = D
		n = ap
		o = ao
		p = I
		q = ak
		r = 7
		goto a
	}
	cd = fE
	goto an
ao:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	fI = fH | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(fI)
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	goto d
ap:
	ce = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if ce != 0 {
		bk = J
		bl = K
		c = ce
		bm = N
		w = O
		goto x
	}
	goto aq
as:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+52))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM < fN {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cf == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = j
	goto b
au:
	m.G0 = e - -64
	goto av
}
func Fn1795(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var F, aS, u, G, w, g, H, s, f, aT, aU, aV, x, y, o, I int32
	var aW, J, aX, K, aY, L, aZ, N, a0, O, a1, P, a2, Q, a3, p int32
	var R, v, z, q, a4, S, a5, T, U, a6, V, W, a7, X, Y, a8 int32
	var a9, ba, Z, bb, bc, bd, be, aa, bf, bg, t, bh, ab, A, bi, ac int32
	var r, bj, ad, ae, bk, af, bl, ag, bm, bn, bo, bp, ah, bq, br, ai int32
	var aj, B, bs, ak, bt, k, b, al, am, an, bu, bv, ao, bw, bx, ap int32
	var aq, by, bz, bA, bB, ar, as, at, h, bC, bD, bE, bF, bG, bH, au int32
	var bI, bJ, bK, C, D, bL, av, bM, bN, l, c, aw, ax, ay, bO, bP int32
	var az, bQ, bR, aA, aB, bS, bT, bU, bV, aC, aD, aE, i, bW, bX, bY int32
	var bZ, b0, b1, aF, b2, b3, b4, aG, b5, E, b6, aH, b7, b8, n, d int32
	var aI, aJ, aK, b9, ca, aL, cb, cc, aM, aN, cd, ce, cf, cg, aO, aP int32
	var aQ, j, ch, ci, cj, ck, cl, cm, aR, cn, co, cp int32
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 259 <= uint32(F) {
		goto l
	}
	m.StepsLeft = e - 1
	Fn1788(m, l0)
	a = m.M
	e = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto d
	}
	if 259 <= uint32(u) {
		goto d
	}
	m.StepsLeft = e
	return 0
m:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = C
	if l1 == 4 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if b5 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= E {
		goto o
	}
	aH = C
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = e - 1
	Fn1817(m, l0, aH, b7-E, 0)
	a = m.M
	e = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b8
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if aI == 16 {
		goto q
	}
	if aI < 8 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + 1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aN+cd))) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	aO = cg - 8
s:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = aO
r:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(aP) < uint32(aQ) {
		goto t
	}
	j = aQ
u:
	if j == 0 {
		goto f
	}
	if j != 0 {
		goto v
	}
w:
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cj + j
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ck + j
	cl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cl + j
	cm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cm - j
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR - j
	if j != aR {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
f:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	if cp != 0 {
		goto e
	}
	m.StepsLeft = e
	return 0
x:
	m.StepsLeft = e
	return 0
g:
	aj = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aj <= B {
		goto y
	}
	ak = aj
z:
	m.StepsLeft = e - 1
	Fn1817(m, l0, ak, ai-B, 0)
	a = m.M
	e = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bt
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+28))
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if al == 16 {
		goto A
	}
	if al < 8 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aq+by))) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uint16(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	ar = bB - 8
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ar
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(as) < uint32(at) {
		goto D
	}
	h = at
E:
	if h == 0 {
		goto h
	}
	if h != 0 {
		goto F
	}
G:
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bE + h
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF + h
	bG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bG + h
	bH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bH - h
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au - h
	if h != au {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if bK != 0 {
		goto c
	}
	goto x
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bi+ab))))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = A + r
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+A))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = ae + r
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(ae+bk))) = uint8(ad)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = af + r
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(af+bl))) = uint8(ac)
	ag = l0 + 148 + ac<<2
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bn = bm + r
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bo - r
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ah = bp + r
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ah
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if bq != br {
		goto c
	}
	ai = ah
	goto g
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	ab = t
	A = bh
	goto i
j:
	if g == 0 {
		t = g
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = H + g
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if f != aT {
		t = g
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if f != aU {
		t = g
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if f != aV {
		t = g
		goto b
	}
	x = H
	y = 2
H:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = g + x
	I = o + 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if f != aW {
		p = I
		goto a
	}
	J = o + 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if f != aX {
		p = J
		goto a
	}
	K = o + 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if f != aY {
		p = K
		goto a
	}
	L = o + 6
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if f != aZ {
		p = L
		goto a
	}
	N = o + 7
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if f != a0 {
		p = N
		goto a
	}
	O = o + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if f != a1 {
		p = O
		goto a
	}
	P = o + 9
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if f != a2 {
		p = P
		goto a
	}
	Q = x + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	if a3 == f {
		goto I
	}
J:
	p = g + Q + 2
a:
	R = p - (s + 258) + 258
	if uint32(R) < uint32(w) {
		goto K
	}
	v = w
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = v
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if uint32(v) < 3 {
		ab = g
		A = z
		goto i
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = z + q
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(a4+z))) = uint8(q)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = S + q
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+a5))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = U + q
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	V = v - 3
	*(*uint8)(unsafe.Add(a, uint32(U+a6))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = T
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(V&255)+uint32(_consts[11]))))
	X = 2
	Y = l0 + 1176 + a7<<(uint(X)%32)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	a9 = a8 + q
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	Z = l0 + 2440 + ba<<(uint(X)%32)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bc = bb + q
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bd - W
	be = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aa = W + be
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aa
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if bf != bg {
		goto c
	}
	ai = aa
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = F
	g = aS
	goto j
d:
	if u == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(u) < 3 {
		t = G
		goto b
	}
	w = u
	g = G
	goto j
I:
	if uint32(y) < 250 {
		x = Q
		y = y + 8
		goto H
	}
	goto J
K:
	v = R
	goto L
y:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = bs + B
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + an
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bu))) = uint8(bv)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + an
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bw))) = uint8(bx)
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = uint16(ap)
	ar = ap
	goto C
D:
	h = as
	goto E
F:
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bC, bD, h)
	goto G
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= D {
		goto M
	}
	av = C
N:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = e - 1
	Fn1817(m, l0, av, bM-D, 1)
	a = m.M
	e = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bN
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if aw == 16 {
		goto O
	}
	if aw < 8 {
		goto P
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB + 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aB+bS))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint16(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	aC = bV - 8
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = aC
P:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(aD) < uint32(aE) {
		goto R
	}
	i = aE
S:
	if i == 0 {
		goto k
	}
	if i != 0 {
		goto T
	}
U:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bY + i
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ + i
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = b0 + i
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b1 - i
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF - i
	if i != aF {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b2
k:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if b4 != 0 {
		goto V
	}
	aG = 2
W:
	m.StepsLeft = e
	return aG
M:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	av = bL + D
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax + ay
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(ax+bO))) = uint8(bP)
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az + ay
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(az+bQ))) = uint8(bR)
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint16(aA)
	aC = aA
	goto Q
R:
	i = aD
	goto S
T:
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, bW, bX, i)
	goto U
V:
	aG = 3
	goto W
e:
	m.StepsLeft = e
	return 1
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = b6 + E
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ + aK
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+b9))) = uint8(ca)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + aK
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cb))) = uint8(cc)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = uint16(aM)
	aO = aM
	goto s
t:
	j = aP
	goto u
v:
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ch, ci, j)
	goto w
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var o, p, K, L, N, q, e, r, s, b, t, O, P, f, k, Q int32
	var a0, R, l, a1, S, T, u, U, V, a2, W, a3, a4, X, Y, a5 int32
	var v, Z, c, a6, aa, ab, ac, w, ad, ae, a7, af, a8, a9, ag, ah int32
	var ba, x, n, ai, bb, aj, y, z, ak, al, bc, am, bd, be, an, ao int32
	var g, A, B, ap, aq, ar, bf, as, bg, bh, at, bi, bj, au, av, C int32
	var D, aw, ax, bk, ay, bl, bm, az, aA, h, E, F, aB, aC, aD, bn int32
	var aE, bo, bp, aF, bq, br, aG, G, H, aH, aI, bs, aJ, bt, bu, aK int32
	var aL, i, I, J, aM, aN, aO, bv, aP, bw, bx, aQ, by, bz, j, aR int32
	var bA, aS, aT, aU, aV, aW, aX, aY, aZ int32
	_ = bA
	o = 0
	if o <= l2 {
		goto c
	}
d:
	m.StepsLeft = d
	return
c:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if p != 0 {
		goto e
	}
	K = 3
f:
	if p != 0 {
		goto g
	}
	L = 138
h:
	N = l0 + 2684
	q = L
	e = o
	r = K
	s = -1
	b = p
	t = o
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	O = 1
	P = t + O
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+P<<2)+2)))
	k = e + O
	if q <= k {
		goto b
	}
	if b != f {
		goto b
	}
	aW = q
	aX = k
	aY = r
	aZ = s
j:
	if l2 != t {
		q = aW
		e = aX
		r = aY
		s = aZ
		b = f
		t = P
		goto i
	}
	goto d
e:
	K = 4
	goto f
g:
	L = 7
	goto h
b:
	if k < r {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if b != 0 {
		goto l
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))))
	if e <= 9 {
		goto m
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	G = int32(int64(au) | int64(aG<<(uint(c)%32)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-H < c {
		goto n
	}
	i = H + c
	I = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = i
	J = e + 65526
	if 10 <= i {
		goto p
	}
	bz = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(bz)
	j = i + 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = j
q:
	aR = 0
	if f == aR {
		goto r
	}
	bA = base.B2i32(b == f)
	if b == f {
		goto s
	}
	aS = 7
t:
	if b == f {
		goto u
	}
	aT = 4
v:
	aU = aS
	aV = aT
w:
	aW = aU
	aX = aR
	aY = aV
	aZ = b
	goto j
k:
	Q = N + b<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	R = k
	l = a0
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	T = int32(int64(a1) | int64(S<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(T)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if 16-u < l {
		goto y
	}
	v = l + u
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = v
	Z = R - 1
	if Z != 0 {
		R = Z
		l = v
		goto x
	}
	goto q
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + V
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(U+a2))) = uint8(T)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + V
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(a4)
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	a5 = int32(uint32(S) >> (uint(X-Y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(a5)
	v = Y + u - X
	goto z
l:
	if s == b {
		goto A
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))))
	aa = N + b<<2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ac = int32(int64(a6) | int64(ab<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(ac)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if 16-w < c {
		goto B
	}
	x = w + c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = x
	n = x
	ai = e
D:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	y = int32(int64(bb) | int64(aj<<(uint(n)%32)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-z < n {
		goto E
	}
	g = z + n
	A = y
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = g
	B = ai + 65533
	if 15 <= g {
		goto G
	}
	bj = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(bj)
	j = g + 2
	goto a
A:
	n = c
	ai = k
	goto D
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ae
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ad+a7))) = uint8(ac)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + ae
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(af+a8))) = uint8(a9)
	ag = 16
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	ba = int32(uint32(ab) >> (uint(ag-ah) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(ba)
	x = w + ah - ag
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(y)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ak+bc))) = uint8(y)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	ao = 16
	g = z + an - ao
	A = int32(uint32(aj) >> (uint(ao-an) % 32))
	goto F
G:
	ap = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aq+bf))) = uint8(ap)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(as+bg))) = uint8(bh)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	bi = int32(uint32(B&65535) >> (uint(16-at) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(bi)
	j = at - 14
	goto a
m:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	C = int32(int64(au) | int64(av<<(uint(c)%32)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-D < c {
		goto H
	}
	h = D + c
	E = C
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = h
	F = e + 65534
	if 14 <= h {
		goto J
	}
	br = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(br)
	j = h + 3
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(C)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw+bk))) = uint8(C)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+bl))) = uint8(bm)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	aA = 16
	h = D + az - aA
	E = int32(uint32(av) >> (uint(aA-az) % 32))
	goto I
J:
	aB = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aC+bn))) = uint8(aB)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+bo))) = uint8(bp)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	bq = int32(uint32(F&65535) >> (uint(16-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(bq)
	j = aF - 13
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(G)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bs))) = uint8(G)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+bt))) = uint8(bu)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	aL = 16
	i = H + aK - aL
	I = int32(uint32(aG) >> (uint(aL-aK) % 32))
	goto o
p:
	aM = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + aO
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aN+bv))) = uint8(aM)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aO
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(aP+bw))) = uint8(bx)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	by = int32(uint32(J&65535) >> (uint(16-aQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = uint16(by)
	j = aQ - 9
	goto a
r:
	aU = 138
	aV = 3
	goto w
s:
	aS = 6
	goto t
u:
	aT = 3
	goto v
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eG, eH, eI, eJ, eK, w, eL, eM, eN, eO, eP, eQ, eR, eS, c int32
	var o, ai, x, r, cJ, bs, p, eT, eU, eV, eW, eX, eY, eZ, e, e0 int32
	var e1, bt, B, e2, cK, aj, e3, e4, e5, e6, e7, bu, e8, e9, fa, y int32
	var L, cL, fb, fc, fd, fe, ff, fg, fh, bv, fi, F, fj, fk, cM, cN int32
	var cO, ak, al, fl, bw, cP, fm, cQ, fn, fo, fp, cR, fq, cS, am, an int32
	var fr, cT, fs, ft, cU, cV, cW, fu, fv, fw, fx, fy, fz, bx, fA, fB int32
	var fC, cX, fD, d, fE, fF, ao, fG, fH, N, fI, cY, fJ, fK, cZ, fL int32
	var by, fM, ap, fN, bz, fO, fP, fQ, fR, fS, aq, fT, fU, fV, fW, bA int32
	var ar, c0, c1, fX, fY, fZ, f0, f1, f2, f3, c2, f4, f5, bB, c3, bC int32
	var bD, f6, c4, c5, f7, f8, c6, f9, ga, gb, gc, gd, ge, gf, as, gg int32
	var gh, gi, c7, gj, at, gk, gl, O, gm, c8, gn, gp, gq, bE, gr, au int32
	var gs, c9, gt, gu, G, da, gv, av, gw, gx, gy, gz, db, P, gA, dc int32
	var dd, de, s, gB, gC, Q, gD, df, gE, gF, gG, bF, gH, aw, gI, bG int32
	var gJ, gK, gL, gM, gN, bH, gO, gP, gQ, z, bI, dg, gR, gS, gT, gU int32
	var gV, gW, gX, bJ, gY, dh, bK, H, gZ, g0, g1, di, dj, g2, dk, g3 int32
	var g4, bL, g5, bM, g6, g7, dl, g8, dm, ax, g9, dn, do, ha, hb, hc int32
	var hd, he, hf, bN, hg, hh, hi, dp, hj, R, hk, dq, hl, I, hm, hn int32
	var ho, hp, hq, S, hr, hs, ht, hu, hv, dr, ds, dt, bO, ay, hw, hx int32
	var hy, hz, hA, hB, hC, az, hD, hE, du, hF, hG, T, aA, aB, hH, dv int32
	var hI, dw, hJ, hK, bP, hL, aC, hM, dx, aD, hN, hO, dy, hP, U, hQ int32
	var dz, dA, bQ, bR, hR, hS, hT, dB, hU, dC, hV, bS, bT, bU, bV, hW int32
	var hX, hY, hZ, h0, h1, V, h2, h3, h4, dD, h5, aE, h6, h7, h8, h9 int32
	var ia, ib, bW, ic, id, ie, aF, aG, aH, ig, ih, ii, ij, ik, il, im int32
	var aI, in, dE, io, ip, aJ, iq, dF, ir, is, it, iu, iv, bX, bY, iw int32
	var ix, iy, iz, iA, iB, bZ, iC, iD, iE, dG, iF, dH, b0, iG, b1, iH int32
	var iI, iJ, iK, iL, aK, iM, iN, iO, iP, aL, W, dI, dJ, iQ, iR, iS int32
	var iT, iU, iV, iW, b2, iX, iY, iZ, b3, b4, i0, dK, i1, i2, aM, i3 int32
	var i4, i5, dL, i6, dM, i7, dN, dO, i8, i9, ja, jb, jc, jd, aN, je int32
	var jf, jg, b5, jh, q, ji, jj, aO, jk, b6, jl, jm, jn, jo, jp, b7 int32
	var jq, jr, js, aP, b8, b9, jt, ju, jv, jw, jx, jy, jz, jA, dP, dQ int32
	var jB, jC, dR, jD, jE, jF, jG, jH, jI, jJ, ca, jK, jL, jM, dS, jN int32
	var t, jO, jP, jQ, jR, jS, jT, cb, jU, jV, jW, aQ, aR, aS, jX, jY int32
	var jZ, j0, j1, j2, j3, aT, j4, dT, j5, j6, aU, j7, dU, j8, j9, ka int32
	var kb, kc, cc, cd, kd, ke, kf, kg, kh, ki, ce, kj, kk, kl, dV, km int32
	var cf, kn, J, ko, kp, kq, kr, ks, X, kt, ku, kv, kw, kx, dW, dX int32
	var dY, cg, aV, ky, kz, kA, kB, kC, kD, kE, aW, kF, kG, dZ, kH, kI int32
	var Y, aX, aY, kJ, d0, kK, d1, kL, kM, ch, kN, aZ, kO, d2, a0, kP int32
	var kQ, d3, kR, Z, kS, d4, d5, ci, cj, kT, kU, kV, d6, kW, d7, kX int32
	var ck, cl, cm, cn, kY, kZ, k0, k1, k2, k3, aa, k4, k5, k6, d8, k7 int32
	var a1, k8, k9, la, lb, lc, ld, co, le, lf, lg, a2, a3, a4, lh, li int32
	var lj, lk, ll, lm, ln, a5, lo, d9, lp, lq, a6, lr, ea, ls, lt, lu int32
	var lv, lw, cp, cq, lx, ly, lz, lA, lB, lC, cr, lD, lE, lF, eb, lG int32
	var ec, lH, lI, ab, a7, lJ, a8, lK, lL, lM, lN, lO, cs, lP, lQ, lR int32
	var ac, ed, ee, lS, lT, lU, lV, lW, lX, lY, ad, lZ, l3, ef, eg, C int32
	var eh, ae, l4, l5, l6, ei, l7, l8, ct, l9, a9, ma, af, mb, mc, ej int32
	var md, ba, me, ek, mf, bb, mg, mh, mi, cu, mj, cv, mk, ml, mm, bc int32
	var bd, be, mn, mo, mp, mq, mr, ms, cw, mt, mu, mv, el, mw, D, mx int32
	var cx, my, mz, mA, mB, mC, u, mD, mE, mF, mG, mH, mI, mJ, mK, mL int32
	var ag, cy, cz, cA, cB, cC, cD, bf, em, mM, bg, mN, mO, mP, mQ, mR int32
	var mS, mT, cE, mU, en, bh, mV, mW, bi, mX, mY, mZ, m0, eo, m1, ep int32
	var eq, m2, er, es, m3, m4, m5, m6, m7, m8, v, m9, na, nb, et, nc int32
	var ah, nd, ne, K, nf, ng, nh, ni, nj, eu, nk, bj, nl, nm, nn, no int32
	var bk, bl, bm, bn, bo, np, nq, nr, ns, nt, nu, nv, nw, bp, nx, ny int32
	var nz, nA, nB, nC, nD, cF, nE, ev, nF, nG, bq, nH, nI, ew, nJ, ex int32
	var nK, ey, ez, nL, nM, nN, nO, nP, eA, nQ, nR, nS, nT, nU, eB, nV int32
	var br, nW, nX, nY, cG, eC, eD, cH, eE, eF, nZ, n0, cI, n1, n2, n3 int32
	var f, g, h, i, j, k, l, n, n4, n5, n6, n7, n8, n9, A, oa int32
	var ob, oc int32
	_, _, _ = it, ka, lu
	E = 0
	eG = m.G1
	if eG == 2 {
		goto D
	}
	c = l0
	o = l1
	ai = l2
	x = E
	r = E
	cJ = E
	bs = E
	p = E
E:
	eT = m.G1
	if eT == 2 {
		goto F
	}
	e = E
G:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
	B = cJ
I:
	e2 = m.G1
	cK = 0
	if base.B2i32(e2 == cK)|base.B2i32(e == cK) != 0 {
		goto J
	}
	d = bs
K:
	fE = m.G1
	if fE == 0 {
		goto L
	}
	ao = ai
M:
	fG = m.G1
	if fG == 0 {
		goto N
	}
	N = ao
O:
	fI = m.G1
	if N != 0 {
		goto P
	}
	cY = 1
Q:
	if cY != 0 {
		goto R
	}
	ap = N
S:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	at = ap
U:
	gk = m.G1
	if gk == 0 {
		goto V
	}
	O = at
W:
	gm = m.G1
	if O != 0 {
		goto X
	}
	c8 = 1
Y:
	if c8 != 0 {
		goto Z
	}
	au = O
aa:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
	G = au
ac:
	da = 1
	gv = m.G1
	if gv != 0 {
		goto ad
	}
	av = base.B2i32(G&da == 0)
ae:
	gw = m.G1
	if av|gw == 0 {
		P = G >> (uint(da) % 32)
		goto af
	}
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	db = av
ah:
	P = db
af:
	gA = m.G1
	if gA == 0 {
		goto ai
	}
	dd = G
aj:
	de = dd
	s = P
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	Q = de
am:
	gD = m.G1
	if Q != 0 {
		goto an
	}
	df = 1
ao:
	if df != 0 {
		goto ap
	}
	aw = Q
aq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
	R = aw
as:
	hk = m.G1
	if R != 0 {
		goto at
	}
	dq = 1
au:
	if dq != 0 {
		goto av
	}
	b0 = R
aw:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	q = b0
ay:
	ji = m.G1
	if ji == 0 {
		goto az
	}
	aO = r
aA:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	t = aO
aC:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 12) != 0 {
		goto aD
	}
	cf = o
aE:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(e == 13) != 0 {
		goto aF
	}
	a1 = cf
aG:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(e == 14) != 0 {
		goto aH
	}
	ec = a1
aI:
	lH = m.G1
	if lH == 0 {
		goto aJ
	}
	ab = ec
	a7 = p
aK:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(e == 15) != 0 {
		goto aL
	}
	D = a7
aM:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 16) != 0 {
		goto aN
	}
	ah = ab
aO:
	nd = m.G1
	if nd == 0 {
		goto aP
	}
	K = s
aQ:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(e == 17) != 0 {
		goto aR
	}
aS:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(e == 18) != 0 {
		goto aT
	}
	eu = ah
aU:
	nk = m.G1
	if nk == 0 {
		goto aV
	}
	bj = eu
aW:
	nl = m.G1
	if nl == 0 {
		goto aX
	}
aY:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(e == 19) != 0 {
		goto aZ
	}
c:
	no = m.G1
	if no == 0 {
		goto a0
	}
	bk = bj
	bl = q
	bm = K
	bn = t
	bo = D
a1:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 20) != 0 {
		goto a2
	}
	br = c
a3:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(e == 21) != 0 {
		goto a4
	}
a5:
	nY = m.G1
	if nY == 0 {
		goto a6
	}
	cG = br
	eC = bk
	eD = bl
	cH = bm
	eE = bn
	eF = bo
a7:
	nZ = m.G1
	if nZ == 0 {
		goto a8
	}
	cI = cG
a9:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(e == 22) != 0 {
		goto ba
	}
bb:
	n3 = m.G1
	if n3 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 32
	eK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = eL
	o = eS
	ai = eM
	x = eN
	r = eO
	cJ = eP
	bs = eQ
	p = eR
	goto E
a:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 32
	m.StepsLeft = b
	return 0
F:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e = eZ
	goto G
H:
	e1 = m.G0
	bt = e1 - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ai
	B = bt
	goto I
J:
	aj = 0
	e3 = m.G1
	if e3 == 2 {
		goto bd
	}
	y = c
	L = aj
	cL = aj
be:
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	bv = aj
bg:
	fi = m.G1
	if fi != 0 {
		goto bh
	}
	F = base.B2i32(y == 0)
bi:
	fj = m.G1
	if fj == 0 {
		goto bj
	}
	cO = aj
	ak = L
	al = F
bk:
	fl = m.G1
	if fl == 0 {
		goto bl
	}
bm:
	fm = m.G1
	cQ = 0
	if base.B2i32(fm == cQ)|base.B2i32(bv == cQ) != 0 {
		goto bn
	}
bo:
	fo = m.G1
	if fo == 0 {
		goto bp
	}
bq:
	fp = m.G1
	if fp == 0 {
		goto br
	}
	am = ak
	an = al
d:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bv == 1) != 0 {
		goto bs
	}
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fD = m.G1
	if fD == 1 {
		f = c
		g = o
		h = ai
		i = x
		j = r
		k = bs
		l = p
		n = 0
		goto a
	}
	d = cX
	goto K
bd:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	y = e8
	L = fa
	cL = e9
	goto be
m:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cW
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = y
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cU
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	cX = 0
	goto l
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bv = fh
	goto bg
bh:
	F = cL
	goto bi
bj:
	if F != 0 {
		am = L
		an = F
		goto d
	}
	if y&3 != 0 {
		am = L
		an = F
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(y)))
	if fk&31 != 12 {
		am = L
		an = F
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cN = cM & -2
	cO = cN
	ak = cM
	al = cN
	goto bk
bl:
	bw = cO
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 27710548 {
		goto bq
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	if cP != 0 {
		bw = cP
		goto bv
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5123(m, al, 27710548)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		cU = ak
		cV = al
		cW = 0
		goto m
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	cR = y + 20
	if ak&1 != 0 {
		goto bw
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fq
bx:
	cX = cS
	goto l
bw:
	cS = cR
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn5124(m, y, 25263961)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fs = m.G1
	if fs == cT {
		cU = am
		cV = an
		cW = cT
		goto m
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = base.B2i32(fF == 0)
	goto M
N:
	if ao != 0 {
		bk = o
		bl = ao
		bm = x
		bn = r
		bo = p
		goto a1
	}
	fH = *(*int32)(unsafe.Add(a, _consts[13]))
	N = fH
	goto O
P:
	cY = fI
	goto Q
R:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 1) != 0 {
		goto by
	}
	by = N
bz:
	fM = m.G1
	if fM == 0 {
		goto bA
	}
bB:
	ap = by
	goto S
by:
	m.StepsLeft = b - 1
	fK = Fn9997(m, 25166488, 5)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	fL = m.G1
	if fL == cZ {
		f = c
		g = o
		h = N
		i = x
		j = r
		k = d
		l = p
		n = cZ
		goto a
	}
	by = fK
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[13])) = by
	goto bB
T:
	bz = 0
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	bA = o
	ar = ap
	c0 = bz
	c1 = bz
bD:
	fX = m.G1
	if fX == 2 {
		goto bE
	}
	c2 = bz
bF:
	f4 = m.G1
	if f4 == 0 {
		goto bG
	}
	bC = c0
	bD = c1
bH:
	f6 = m.G1
	c4 = 0
	if base.B2i32(f6 == c4)|base.B2i32(c2 == c4) != 0 {
		goto bI
	}
	c6 = ar
bJ:
	f9 = m.G1
	if f9 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gj = m.G1
	if gj == 1 {
		f = c
		g = o
		h = ap
		i = x
		j = r
		k = d
		l = p
		n = 2
		goto a
	}
	at = c7
	goto U
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 16
	fS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aq)))
	fU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bA = fT
	ar = fU
	c0 = fW
	c1 = fV
	goto bD
bL:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = c5
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bC
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	c7 = 0
	goto n
bE:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	c2 = f3
	goto bF
bG:
	f5 = m.G0
	bB = f5 - 16
	m.G0 = bB
	c3 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c3
	bC = c3
	bD = bB
	goto bH
bI:
	c5 = 0
	m.StepsLeft = b - 1
	f7 = Fn10898(m, bC, bA, ar, c5)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bL
	}
	c6 = f7
	goto bJ
bK:
	m.G0 = bD + 16
	c7 = c6
	goto n
V:
	if at != 0 {
		gl = *(*int32)(unsafe.Add(a, _consts[15]))
		O = gl
		goto W
	}
	de = at
	s = -1
	goto ak
X:
	c8 = gm
	goto Y
Z:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 3) != 0 {
		goto bM
	}
	bE = O
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
bP:
	au = bE
	goto aa
bM:
	m.StepsLeft = b - 1
	gp = Fn9997(m, 25166488, 5)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		f = c
		g = o
		h = O
		i = x
		j = r
		k = d
		l = p
		n = 3
		goto a
	}
	bE = gp
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[15])) = bE
	goto bP
ab:
	c9 = 0
	m.StepsLeft = b - 1
	gt = Fn10885(m, o, au, c9, c9)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = c
		g = o
		h = au
		i = x
		j = r
		k = d
		l = p
		n = 4
		goto a
	}
	G = gt
	goto ac
ad:
	av = x
	goto ae
ag:
	m.StepsLeft = b - 1
	gy = Fn7454(m, G)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = c
		g = o
		h = G
		i = av
		j = r
		k = d
		l = p
		n = 5
		goto a
	}
	db = gy
	goto ah
ai:
	dc = base.B2i32(uint32(P-128) <= 4294967166)
	if uint32(P-128) <= 4294967166 {
		cG = c
		eC = o
		eD = dc
		cH = P
		eE = r
		eF = p
		goto a7
	}
	dd = dc
	goto aj
al:
	gC = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = gC
	goto am
an:
	df = gD
	goto ao
ap:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 6) != 0 {
		goto bQ
	}
	bF = Q
bR:
	gH = m.G1
	if gH == 0 {
		goto bS
	}
bT:
	aw = bF
	goto aq
bQ:
	m.StepsLeft = b - 1
	gF = Fn9997(m, 25193357, 12)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = c
		g = o
		h = Q
		i = s
		j = r
		k = d
		l = p
		n = 6
		goto a
	}
	bF = gF
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[16])) = bF
	goto bT
ar:
	bG = 0
	gJ = m.G1
	if gJ == 2 {
		goto bU
	}
	z = c
	bI = aw
	dg = bG
bV:
	gR = m.G1
	if gR == 2 {
		goto bW
	}
	bJ = bG
bX:
	gY = m.G1
	if gY == 0 {
		goto bY
	}
	bK = bG
	H = dg
bZ:
	gZ = m.G1
	g0 = m.G1
	if g0 != 0 {
		goto b0
	}
	if bK != 0 {
		ax = H
		goto e
	}
	if z&3 != 0 {
		ax = H
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(z)))
	di = base.B2i32(g1&30 != 2)
b1:
	if di != 0 {
		goto b2
	}
	dj = 1
b3:
	if dj != 0 {
		goto b4
	}
	bM = z
b5:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b6
	}
	dm = H
b7:
	ax = dm
e:
	g9 = m.G1
	if g9 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hj = m.G1
	if hj == 1 {
		f = c
		g = o
		h = aw
		i = s
		j = r
		k = d
		l = p
		n = 7
		goto a
	}
	R = dp
	goto as
bU:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bH)))
	gP = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	z = gO
	bI = gP
	dg = gQ
	goto bV
p:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = do
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dn
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = H
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	dp = 0
	goto o
bW:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bJ = gX
	goto bX
bY:
	dh = 0
	bK = base.B2i32(z == dh)
	H = dh
	goto bZ
b0:
	di = bK
	goto b1
b2:
	dj = gZ
	goto b3
b4:
	g2 = m.G1
	dk = 0
	if base.B2i32(g2 == dk)|base.B2i32(bJ == dk) != 0 {
		goto b9
	}
	bL = z
ca:
	g5 = m.G1
	if g5|bL == 0 {
		ax = H
		goto e
	}
	bM = bL
	goto b5
b9:
	m.StepsLeft = b - 1
	g3 = Fn10680(m, z)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		dn = z
		do = 0
		goto p
	}
	bL = g3
	goto ca
b6:
	m.StepsLeft = b - 1
	g7 = Fn10725(m, bM, bI)
	a = m.M
	b = m.StepsLeft
	dl = 1
	g8 = m.G1
	if g8 == dl {
		dn = bM
		do = dl
		goto p
	}
	dm = g7
	goto b7
b8:
	dp = ax
	goto o
at:
	dq = hk
	goto au
av:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 8) != 0 {
		goto cb
	}
	aE = R
cc:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(e == 9) != 0 {
		goto cd
	}
	dH = aE
ce:
	b0 = dH
	goto aw
cb:
	I = 0
	hm = m.G1
	if hm == 2 {
		goto cf
	}
	dr = I
	ds = I
	dt = I
	bO = I
	ay = I
cg:
	hw = m.G1
	if hw == 2 {
		goto ch
	}
	az = I
ci:
	hD = m.G1
	if hD == 0 {
		goto cj
	}
	T = dr
	aA = ds
	aB = dt
ck:
	hH = m.G1
	if aA != 0 {
		goto cl
	}
	dv = 1
cm:
	if dv != 0 {
		goto cn
	}
	aC = T
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	aD = aA
cq:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(az == 1) != 0 {
		goto cr
	}
	U = aC
cs:
	hQ = m.G1
	if hQ == 0 {
		goto ct
	}
	bQ = aD
	bR = ay
cu:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(az == 2) != 0 {
		goto cv
	}
	dB = bO
cw:
	hU = m.G1
	if hU == 0 {
		goto cx
	}
cy:
	dC = U
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h5 = m.G1
	if h5 == 1 {
		f = c
		g = o
		h = R
		i = s
		j = r
		k = d
		l = p
		n = 8
		goto a
	}
	aE = dD
	goto cc
cf:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 20
	hq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(S)))
	hs = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dr = hr
	ds = hv
	dt = hs
	bO = hu
	ay = ht
	goto cg
f:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = bV
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bS
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bO
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 20
	dD = 0
	goto q
ch:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	az = hC
	goto ci
cj:
	hE = m.G0
	du = hE - 16
	m.G0 = du
	hF = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hG = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	T = hF
	aA = base.B2i32(hG == 0)
	aB = du
	goto ck
cl:
	dv = hH
	goto cm
cn:
	hI = m.G1
	dw = 0
	if base.B2i32(hI == dw)|base.B2i32(az == dw) != 0 {
		goto cB
	}
	bP = T
cC:
	hL = m.G1
	if hL == 0 {
		dC = bP
		goto cz
	}
	aC = bP
	goto co
cB:
	m.StepsLeft = b - 1
	hJ = Fn5649(m, T, 8199, 24)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		bS = T
		bT = aA
		bU = ay
		bV = 0
		goto f
	}
	bP = hJ
	goto cC
cp:
	m.StepsLeft = b - 1
	dx = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dx
	aD = dx
	goto cq
cr:
	m.StepsLeft = b - 1
	hO = Fn5648(m, aD, aC, 7, 24)
	a = m.M
	b = m.StepsLeft
	dy = 1
	hP = m.G1
	if hP == dy {
		bS = aC
		bT = aD
		bU = ay
		bV = dy
		goto f
	}
	U = hO
	goto cs
ct:
	dz = U + 20
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = U + 12
	*(*int64)(unsafe.Add(a, uint32(dA))) = 0
	bQ = dz
	bR = dA
	goto cu
cv:
	m.StepsLeft = b - 1
	hS = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		bS = U
		bT = bQ
		bU = bR
		bV = 2
		goto f
	}
	dB = hS
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dB
	goto cy
cA:
	m.G0 = aB + 16
	dD = dC
	goto q
cd:
	h7 = m.G1
	if h7 == 2 {
		goto cD
	}
	aF = c
	aG = 25193357
	aH = aE
cE:
	ig = m.G1
	if ig == 2 {
		goto cF
	}
	aI = 0
cG:
	in = m.G1
	dE = 0
	if base.B2i32(in == dE)|base.B2i32(aI == dE) != 0 {
		goto cH
	}
	aJ = aG
cI:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aI == 1) != 0 {
		goto cJ
	}
cK:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(aI == 2) != 0 {
		goto cL
	}
cM:
	iv = m.G1
	if iv == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iF = m.G1
	if iF == 1 {
		f = c
		g = o
		h = aE
		i = s
		j = r
		k = d
		l = p
		n = 9
		goto a
	}
	dH = dG
	goto ce
cD:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 12
	ib = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bW)))
	id = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aF = ic
	aG = id
	aH = ie
	goto cE
g:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = bY
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aF
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aH
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	dG = 0
	goto r
cF:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	aI = im
	goto cG
cH:
	m.StepsLeft = b - 1
	io = Fn9998(m, aG)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		bX = aG
		bY = 0
		goto g
	}
	aJ = io
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn10709(m, aF)
	a = m.M
	b = m.StepsLeft
	dF = 1
	ir = m.G1
	if ir == dF {
		bX = aJ
		bY = dF
		goto g
	}
	goto cK
cL:
	m.StepsLeft = b - 1
	it = Fn10713(m, aF, aJ, aH)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		bX = aJ
		bY = 2
		goto g
	}
	goto cM
cN:
	dG = aH
	goto r
ax:
	b1 = 0
	iH = m.G1
	if iH == 2 {
		goto cO
	}
	aL = c
	W = 25193357
	dI = b1
	dJ = b1
cP:
	iQ = m.G1
	if iQ == 2 {
		goto cQ
	}
	b2 = b1
cR:
	iX = m.G1
	if iX == 0 {
		goto cS
	}
	b3 = dI
	b4 = dJ
cT:
	i0 = m.G1
	dK = 0
	if base.B2i32(i0 == dK)|base.B2i32(b2 == dK) != 0 {
		goto cU
	}
	aM = W
cV:
	i3 = m.G1
	if i3|aM == 0 {
		goto cW
	}
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(b2 == 1) != 0 {
		goto cX
	}
	dM = aL
cY:
	i7 = m.G1
	if i7 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jh = m.G1
	if jh == 1 {
		f = c
		g = o
		h = b0
		i = s
		j = r
		k = d
		l = p
		n = 10
		goto a
	}
	q = b5
	goto ay
cO:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 16
	iL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(aK)))
	iN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = iM
	W = iP
	dI = iN
	dJ = iO
	goto cP
s:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = dO
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b4
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 16
	b5 = 0
	goto h
cQ:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	b2 = iW
	goto cR
cS:
	m.StepsLeft = b - 1
	iY = Fn12728(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iZ = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	b3 = iZ
	b4 = iY
	goto cT
cU:
	m.StepsLeft = b - 1
	i1 = Fn10023(m, W, b4, b3)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		dN = W
		dO = 0
		goto s
	}
	aM = i1
	goto cV
cW:
	b5 = 2
	goto h
cX:
	m.StepsLeft = b - 1
	i5 = Fn10693(m, aL, aM, 2)
	a = m.M
	b = m.StepsLeft
	dL = 1
	i6 = m.G1
	if i6 == dL {
		dN = aM
		dO = dL
		goto s
	}
	dM = i5
	goto cY
cZ:
	b5 = dM
	goto h
az:
	jj = *(*int32)(unsafe.Add(a, _consts[18]))
	aO = jj
	goto aA
aB:
	b6 = 0
	jl = m.G1
	if jl == 2 {
		goto c0
	}
	aP = b6
	b8 = b6
	b9 = aO
c1:
	jt = m.G1
	ju = m.G1
	if ju == 2 {
		goto c2
	}
	dP = b6
c3:
	if base.B2i32(jt == 0)|base.B2i32(dP == 0) != 0 {
		goto c4
	}
	dR = aP
c5:
	jD = m.G1
	if jD == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jN = m.G1
	if jN == 1 {
		f = c
		g = o
		h = q
		i = s
		j = aO
		k = d
		l = p
		n = 11
		goto a
	}
	t = dS
	goto aC
c0:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 12
	jp = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(b7)))
	jr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	js = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	aP = jq
	b8 = jr
	b9 = js
	goto c1
c7:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = dQ
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aP
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 12
	dS = 0
	goto t
c2:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	dP = jA
	goto c3
c4:
	dQ = 0
	m.StepsLeft = b - 1
	jB = Fn7659(m, aP, b8, b9, dQ)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto c7
	}
	dR = jB
	goto c5
c6:
	dS = dR
	goto t
aD:
	jP = m.G1
	if jP == 2 {
		goto c8
	}
	aQ = t
	aR = 25192174
	aS = o
c9:
	jX = m.G1
	if jX == 2 {
		goto da
	}
	aT = 0
db:
	j4 = m.G1
	dT = 0
	if base.B2i32(j4 == dT)|base.B2i32(aT == dT) != 0 {
		goto dc
	}
	aU = aR
dd:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aT == 1) != 0 {
		goto de
	}
df:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(aT == 2) != 0 {
		goto dg
	}
dh:
	kc = m.G1
	if kc == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	km = m.G1
	if km == 1 {
		f = c
		g = o
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 12
		goto a
	}
	cf = dV
	goto aE
c8:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 12
	jT = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(cb)))
	jV = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aQ = jU
	aR = jV
	aS = jW
	goto c9
i:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = cd
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aS
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 12
	dV = 0
	goto u
da:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	aT = j3
	goto db
dc:
	m.StepsLeft = b - 1
	j5 = Fn9998(m, aR)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		cc = aR
		cd = 0
		goto i
	}
	aU = j5
	goto dd
de:
	m.StepsLeft = b - 1
	Fn10709(m, aQ)
	a = m.M
	b = m.StepsLeft
	dU = 1
	j8 = m.G1
	if j8 == dU {
		cc = aU
		cd = dU
		goto i
	}
	goto df
dg:
	m.StepsLeft = b - 1
	ka = Fn10713(m, aQ, aU, aS)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cc = aU
		cd = 2
		goto i
	}
	goto dh
di:
	dV = aS
	goto u
aF:
	J = 0
	ko = m.G1
	if ko == 2 {
		goto dj
	}
	dW = J
	dX = J
	dY = J
	cg = J
	aV = J
dk:
	ky = m.G1
	if ky == 2 {
		goto dl
	}
	aW = J
dm:
	kF = m.G1
	if kF == 0 {
		goto dn
	}
	Y = dW
	aX = dX
	aY = dY
do:
	kJ = m.G1
	if aX != 0 {
		goto dp
	}
	d0 = 1
dq:
	if d0 != 0 {
		goto dr
	}
	aZ = Y
ds:
	kO = m.G1
	if kO == 0 {
		goto dt
	}
	a0 = aX
du:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(aW == 1) != 0 {
		goto dv
	}
	Z = aZ
dw:
	kS = m.G1
	if kS == 0 {
		goto dx
	}
	ci = a0
	cj = aV
dy:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(aW == 2) != 0 {
		goto dz
	}
	d6 = cg
dA:
	kW = m.G1
	if kW == 0 {
		goto dB
	}
dC:
	d7 = Z
dD:
	kX = m.G1
	if kX == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k7 = m.G1
	if k7 == 1 {
		f = c
		g = cf
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 13
		goto a
	}
	a1 = d8
	goto aG
dj:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 20
	ks = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(X)))
	ku = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(X)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dW = kt
	dX = kx
	dY = ku
	cg = kw
	aV = kv
	goto dk
j:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = cn
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cg
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 20
	d8 = 0
	goto v
dl:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	aW = kE
	goto dm
dn:
	kG = m.G0
	dZ = kG - 16
	m.G0 = dZ
	kH = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	kI = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = kH
	aX = base.B2i32(kI == 0)
	aY = dZ
	goto do
dp:
	d0 = kJ
	goto dq
dr:
	kK = m.G1
	d1 = 0
	if base.B2i32(kK == d1)|base.B2i32(aW == d1) != 0 {
		goto dF
	}
	ch = Y
dG:
	kN = m.G1
	if kN == 0 {
		d7 = ch
		goto dD
	}
	aZ = ch
	goto ds
dF:
	m.StepsLeft = b - 1
	kL = Fn5649(m, Y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		ck = Y
		cl = aX
		cm = aV
		cn = 0
		goto j
	}
	ch = kL
	goto dG
dt:
	m.StepsLeft = b - 1
	d2 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = d2
	a0 = d2
	goto du
dv:
	m.StepsLeft = b - 1
	kQ = Fn5648(m, a0, aZ, 7, 24)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	kR = m.G1
	if kR == d3 {
		ck = aZ
		cl = a0
		cm = aV
		cn = d3
		goto j
	}
	Z = kQ
	goto dw
dx:
	d4 = Z + 20
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = Z + 12
	*(*int64)(unsafe.Add(a, uint32(d5))) = 0
	ci = d4
	cj = d5
	goto dy
dz:
	m.StepsLeft = b - 1
	kU = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		ck = Z
		cl = ci
		cm = cj
		cn = 2
		goto j
	}
	d6 = kU
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ci))) = d6
	goto dC
dE:
	m.G0 = aY + 16
	d8 = d7
	goto v
aH:
	k9 = m.G1
	if k9 == 2 {
		goto dH
	}
	a2 = t
	a3 = 25199533
	a4 = a1
dI:
	lh = m.G1
	if lh == 2 {
		goto dJ
	}
	a5 = 0
dK:
	lo = m.G1
	d9 = 0
	if base.B2i32(lo == d9)|base.B2i32(a5 == d9) != 0 {
		goto dL
	}
	a6 = a3
dM:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(a5 == 1) != 0 {
		goto dN
	}
dO:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(a5 == 2) != 0 {
		goto dP
	}
dQ:
	lw = m.G1
	if lw == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lG = m.G1
	if lG == 1 {
		f = c
		g = a1
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 14
		goto a
	}
	ec = eb
	goto aI
dH:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 12
	ld = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(co)))
	lf = *(*int32)(unsafe.Add(a, uint32(co)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(co)+8))
	a2 = le
	a3 = lf
	a4 = lg
	goto dI
k:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = cq
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a2
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = a4
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 12
	eb = 0
	goto w
dJ:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	a5 = ln
	goto dK
dL:
	m.StepsLeft = b - 1
	lp = Fn9998(m, a3)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		cp = a3
		cq = 0
		goto k
	}
	a6 = lp
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn10709(m, a2)
	a = m.M
	b = m.StepsLeft
	ea = 1
	ls = m.G1
	if ls == ea {
		cp = a6
		cq = ea
		goto k
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	lu = Fn10713(m, a2, a6, a4)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		cp = a6
		cq = 2
		goto k
	}
	goto dQ
dR:
	eb = a4
	goto w
aJ:
	lI = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = lI
	a7 = B + 12
	goto aK
aL:
	a8 = 0
	lK = m.G1
	if lK == 2 {
		goto dS
	}
	ac = a7
	ed = a8
	ee = a8
dT:
	lS = m.G1
	if lS == 2 {
		goto dU
	}
	ad = a8
dV:
	lZ = m.G1
	if lZ == 0 {
		goto dW
	}
	C = ed
	eh = a8
	ae = ee
dX:
	l4 = m.G1
	if l4 == 0 {
		goto dY
	}
dZ:
	l6 = m.G1
	ei = 0
	if base.B2i32(l6 == ei)|base.B2i32(ad == ei) != 0 {
		goto d0
	}
	ct = C
d1:
	l9 = m.G1
	if l9 == 0 {
		goto d2
	}
d3:
	a9 = ct
d4:
	ma = m.G1
	if ma != 0 {
		goto d5
	}
	af = ae + 12
d6:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(ad == 1) != 0 {
		goto d7
	}
	ba = a9
d8:
	me = m.G1
	if me == 0 {
		goto d9
	}
	bb = ba
ea:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(ad == 2) != 0 {
		goto eb
	}
ec:
	mi = m.G1
	if mi == 0 {
		goto ed
	}
	cu = bb
ee:
	mj = m.G1
	if mj == 0 {
		goto ef
	}
	cv = cu
eg:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ad == 3) != 0 {
		goto eh
	}
ei:
	mm = m.G1
	if mm == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mw = m.G1
	if mw == 1 {
		f = c
		g = ab
		h = q
		i = s
		j = t
		k = d
		l = a7
		n = 15
		goto a
	}
	D = el
	goto aM
dS:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 12
	lO = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(cs)))
	lQ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ac = lP
	ed = lQ
	ee = lR
	goto dT
b:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = be
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bc
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ae
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	el = 0
	goto x
dU:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	ad = lY
	goto dV
dW:
	l3 = m.G0
	ef = l3 - 16
	m.G0 = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = eg
	eh = base.B2i32(eg == 0)
	ae = ef
	goto dX
dY:
	if eh != 0 {
		goto y
	}
	if C&3 != 0 {
		goto y
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if l5&31 == 5 {
		a9 = C
		goto d4
	}
y:
	goto dZ
d0:
	m.StepsLeft = b - 1
	l7 = Fn7669(m, C, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		bc = ac
		bd = C
		be = 0
		goto b
	}
	ct = l7
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	goto d3
d5:
	af = ac
	goto d6
d7:
	m.StepsLeft = b - 1
	mc = Fn9629(m, a9, af)
	a = m.M
	b = m.StepsLeft
	ej = 1
	md = m.G1
	if md == ej {
		bc = af
		bd = a9
		be = ej
		goto b
	}
	ba = mc
	goto d8
d9:
	if ba != 0 {
		cu = ba
		goto ee
	}
	ek = *(*int32)(unsafe.Add(a, _consts[19]))
	mf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if mf != 0 {
		cv = ek
		goto eg
	}
	bb = ek
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn5083(m, bb, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		bc = af
		bd = bb
		be = 2
		goto b
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	m.G0 = ae + 16
	el = cu
	goto x
eh:
	m.StepsLeft = b - 1
	Fn5083(m, cv, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		bc = af
		bd = cv
		be = 3
		goto b
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cx = 0
	my = m.G1
	if my == 2 {
		goto ek
	}
	ag = ab
	cy = D
	cz = s
	cA = 1
	cB = t
	cC = cx
	cD = 1354
	bf = 1355
	em = cx
el:
	mM = m.G1
	if mM != 0 {
		goto em
	}
	bg = 0
en:
	mN = m.G1
	if mN == 2 {
		goto eo
	}
	cE = cx
ep:
	mU = m.G1
	en = 0
	if base.B2i32(mU == en)|base.B2i32(cE == en) != 0 {
		goto eq
	}
	bi = bf
er:
	mX = m.G1
	if mX|bi == 0 {
		goto es
	}
et:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(cE == 1) != 0 {
		goto eu
	}
	ep = bg
ev:
	eq = ep
ew:
	m2 = m.G1
	if m2 == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nc = m.G1
	if nc == 1 {
		f = c
		g = ab
		h = q
		i = s
		j = t
		k = d
		l = D
		n = 16
		goto a
	}
	ah = et
	goto aO
ek:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 36
	mC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(u)))
	mE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	mK = *(*int32)(unsafe.Add(a, uint32(u)+32))
	mL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = mD
	cy = mL
	cz = mE
	cA = mF
	cB = mG
	cC = mH
	cD = mI
	bf = mJ
	em = mK
	goto el
A:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = es
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = cD
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = er
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bg
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 36
	et = 0
	goto z
em:
	bg = em
	goto en
eo:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	cE = mT
	goto ep
eq:
	bh = 0
	m.StepsLeft = b - 1
	mV = Fn2576(m, ag, cy, cz, cA, cB, cC, cD, bf, bh, bh, bh)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		er = bf
		es = bh
		goto A
	}
	bi = mV
	goto er
es:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+83)))
	if mY == 0 {
		eq = bg
		goto ew
	}
	goto et
eu:
	m.StepsLeft = b - 1
	m0 = Fn2346(m, ag, bi)
	a = m.M
	b = m.StepsLeft
	eo = 1
	m1 = m.G1
	if m1 == eo {
		er = bi
		es = eo
		goto A
	}
	ep = m0
	goto ev
ex:
	et = eq
	goto z
aP:
	ne = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ne
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2151(m, K, ah)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		f = c
		g = ah
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 17
		goto a
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	ni = Fn4031(m, q, t)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		f = c
		g = ah
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 18
		goto a
	}
	eu = ni
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	bj = base.B2i32(q == 0)
	goto aW
aX:
	if bj != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5653(m, c, q)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		f = c
		g = bj
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 19
		goto a
	}
	goto c
a0:
	m.G0 = B + 16
	m.StepsLeft = b
	return c
a2:
	nq = m.G1
	if nq == 2 {
		goto ey
	}
	bp = 25229267
ez:
	nx = m.G1
	if nx == 2 {
		goto eA
	}
	cF = 0
eB:
	nE = m.G1
	ev = 0
	if base.B2i32(nE == ev)|base.B2i32(cF == ev) != 0 {
		goto eC
	}
	bq = bp
eD:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(cF == 1) != 0 {
		goto eE
	}
	ex = bq
eF:
	nK = m.G1
	if nK == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nV = m.G1
	if nV == 1 {
		f = c
		g = bk
		h = bl
		i = bm
		j = bn
		k = d
		l = bo
		n = 20
		goto a
	}
	br = eB
	goto a3
ey:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	bp = nw
	goto ez
C:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = ez
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	eA = 4
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + eA
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = ey
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + eA
	eB = 0
	goto B
eA:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	cF = nD
	goto eB
eC:
	m.StepsLeft = b - 1
	nF = Fn9550(m, bp)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		ey = bp
		ez = 0
		goto C
	}
	bq = nF
	goto eD
eE:
	m.StepsLeft = b - 1
	nI = Fn10617(m, bq)
	a = m.M
	b = m.StepsLeft
	ew = 1
	nJ = m.G1
	if nJ == ew {
		ey = bq
		ez = ew
		goto C
	}
	ex = nI
	goto eF
eG:
	eB = ex
	goto B
a4:
	m.StepsLeft = b - 1
	Fn5083(m, br, 25263849, 0)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		f = br
		g = bk
		h = bl
		i = bm
		j = bn
		k = d
		l = bo
		n = 21
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cH
	n0 = *(*int32)(unsafe.Add(a, _consts[19]))
	cI = n0
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5083(m, cI, 25337586, B)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		f = cI
		g = eC
		h = eD
		i = cH
		j = eE
		k = d
		l = eF
		n = 22
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2323(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, i, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, d, B, al, am, an, ao, ap, aq, ar, as, be, bf, bg, bh, bi int32
	var bj, bk, l, bl, bm, C, at, au, c, T, av, v, aw, D, ax, ay int32
	var bn, az, w, aA, U, h, V, n, E, F, bo, bp, bq, G, aB, aC int32
	var br, H, aD, bs, x, bt, aE, aF, bu, aG, bv, aH, W, bw, bx, by int32
	var bz, bA, I, e, t, bB, aI, bC, bD, X, bE, y, bF, bG, J, bH int32
	var aJ, bI, bJ, Y, aK, aL, aM, aN, bK, bL, aO, Z, K, aa, L, bM int32
	var bN, bO, z, aP, ab, bP, bQ, aQ, aR, N, O, bR, bS, bT, bU, bV int32
	var bW, P, Q, bX, bY, bZ, A, b0, u, b1, R, b2, b3, b4, ac, aS int32
	var aT, aU, aV, b5, b6, b7, ad, S, ae, b8, b9, ca, af, ag, cb, aW int32
	var aX, cc, cd, ah, ai, aj, ak, ce, cf, f, g, cg, aY, ch, o, p int32
	var q, r, s, ci, cj, ck, cl, cm, cn, j, co, cp, cq int32
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	d = l0
	B = l1
	al = k
	am = k
	an = k
	ao = k
	ap = k
	aq = k
	ar = k
	as = k
f:
	be = m.G1
	if be == 2 {
		goto g
	}
	l = k
h:
	bl = m.G1
	if bl == 0 {
		goto i
	}
	at = al
	au = am
	c = an
	T = ar
j:
	av = at
	v = au
	aw = ao
	D = ap
	ax = aq
	ay = as
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto l
	}
	h = av
	V = v
	n = aw
	E = ax
	F = ay
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	I = V
	e = n
	t = D
o:
	bB = m.G1
	aI = 0
	if base.B2i32(bB == aI)|base.B2i32(l == aI) != 0 {
		goto p
	}
	X = I
q:
	bE = m.G1
	if bE != 0 {
		goto r
	}
	y = base.B2i32(X == 0)
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	J = h
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	K = J
	aa = y
	L = t
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	z = K
	aP = aa
	ab = L
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	N = aP
	O = ab
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	P = N
	Q = O
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	A = P
O:
	b0 = m.G1
	if b0 != 0 {
		goto P
	}
	u = base.B2i32(4294963200 < uint32(A-4096))
Q:
	b1 = m.G1
	if b1 == 0 {
		goto R
	}
	R = z
S:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	b4 = m.G1
	if b4 == 0 {
		goto V
	}
	S = R
	ae = A
W:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	af = S
	ag = ae
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	ai = af
	aj = e
	ak = u
ac:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 7) != 0 {
		goto ad
	}
ae:
	f = aj
	g = ak
a:
	cg = m.G1
	if cg == 0 {
		goto af
	}
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 40
	a3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = a4
	B = bd
	al = a5
	am = a6
	an = a7
	ao = a8
	ap = a9
	aq = ba
	ar = bb
	as = bc
	goto f
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = s
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = F
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 40
	m.StepsLeft = b
	return
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = bk
	goto h
i:
	bm = m.G0
	C = bm - 4368
	m.G0 = C
	at = C + 16
	au = 0
	c = C
	T = C + 32
	goto j
l:
	az = B + v
	w = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+az))))
	if aA == 0 {
		goto d
	}
	if aA == 47 {
		goto d
	}
	w = w + 1
	goto aj
ak:
	U = w + v
	h = w
	V = base.B2i32(U <= v)
	n = az
	E = U
	F = U + B
	goto m
d:
	goto ak
n:
	if V != 0 {
		f = n
		g = D
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bp != 46 {
		goto al
	}
	if h == 1 {
		f = n
		g = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h != 2 {
		x = G
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	aC = base.B2i32(aB != 46)
	if aB != 46 {
		x = G
		goto c
	}
	if G < 2 {
		f = n
		g = aC
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = G - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H+br))))
	bs = base.B2i32(aD != 47)
	if aD != 47 {
		H = H - 1
		goto am
	}
	f = bs
	g = aC
	goto a
c:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(h+x+2 < bt)
	if aE == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = 47
	*(*uint8)(unsafe.Add(a, uint32(aF+x))) = uint8(bu)
	if h != 0 {
		goto ao
	}
	aH = aF
ap:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W + h
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw != 0 {
		f = W
		g = aH
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(h+(W+bx)))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	I = c + 4224
	e = bz
	t = bA
	goto o
al:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = bq
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	f = n
	g = aE
	goto a
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, aG+bv, n, h)
	aH = aG
	goto ap
p:
	m.StepsLeft = b - 1
	bC = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		o = h
		p = I
		q = e
		r = t
		s = 0
		goto b
	}
	X = bC
	goto q
r:
	y = X
	goto s
t:
	if y != 0 {
		z = h
		aP = y
		ab = t
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, _consts[21]))
	if bG == 44 {
		f = e
		g = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 48890
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25269632
	J = c + 96
	goto u
v:
	m.StepsLeft = b - 1
	Fn2269(m, 14, 25303602, J)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bI = m.G1
	if bI == aJ {
		o = J
		p = y
		q = e
		r = t
		s = aJ
		goto b
	}
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[21]))
	aK = *(*int32)(unsafe.Add(a, _consts[22]))
	if aK == 0 {
		goto aq
	}
	aM = aK
ar:
	if uint32(Y) <= 76 {
		goto as
	}
	aN = 0
at:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[23]))))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	aO = Fn12609(m, bK+28450256, bL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aO
	if e != 0 {
		goto au
	}
	Z = 25404709
av:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25187623
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48890
	K = c - -64
	aa = Z
	L = aO
	goto y
aq:
	aL = 28749892
	*(*int32)(unsafe.Add(a, _consts[22])) = aL
	aM = aL
	goto ar
as:
	aN = Y
	goto at
au:
	Z = e
	goto av
z:
	m.StepsLeft = b - 1
	Fn2269(m, 14, 25208657, K)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = K
		p = aa
		q = e
		r = L
		s = 2
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = L
	goto a
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if bQ&61440 != 40960 {
		f = e
		g = ab
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	N = base.B2i32(aQ < 201)
	O = aR
	goto E
F:
	if N != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 48896
	*(*int32)(unsafe.Add(a, uint32(c))) = 25269632
	goto G
H:
	m.StepsLeft = b - 1
	Fn2269(m, 14, 25303602, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = z
		p = N
		q = e
		r = O
		s = 3
		goto b
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = O
	goto a
L:
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	P = c + 112
	Q = bW
	goto M
N:
	m.StepsLeft = b - 1
	bY = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, e, P, 4096)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		o = z
		p = P
		q = e
		r = Q
		s = 4
		goto b
	}
	A = bY
	goto O
P:
	u = Q
	goto Q
R:
	if u != 0 {
		af = z
		ag = A
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 48901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25269632
	R = c + 48
	goto S
T:
	m.StepsLeft = b - 1
	Fn2269(m, 14, 25303602, R)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		o = R
		p = A
		q = e
		r = u
		s = 5
		goto b
	}
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	if aS == 0 {
		goto aw
	}
	aU = aS
ax:
	if uint32(ac) <= 76 {
		goto ay
	}
	aV = 0
az:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[23]))))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	m.StepsLeft = b - 1
	b7 = Fn12609(m, b5+28450256, b6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if e != 0 {
		goto aA
	}
	ad = 25404709
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25242789
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48901
	S = c + 16
	ae = ad
	goto W
aw:
	aT = 28749892
	*(*int32)(unsafe.Add(a, _consts[22])) = aT
	aU = aT
	goto ax
ay:
	aV = ac
	goto az
aA:
	ad = e
	goto aB
X:
	m.StepsLeft = b - 1
	Fn2269(m, 14, 25208657, S)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		o = S
		p = ae
		q = e
		r = u
		s = 6
		goto b
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = u
	goto a
ab:
	aW = 0
	aX = c + 112
	*(*uint8)(unsafe.Add(a, uint32(aX+ag))) = uint8(aW)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if cc != 47 {
		goto aC
	}
	ah = aW
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = c + 112
	aj = ah
	ak = aX
	goto ac
aC:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = cd + (af ^ -1)
	goto aD
ad:
	m.StepsLeft = b - 1
	Fn2323(m, d, ai)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		o = ai
		p = ag
		q = aj
		r = ak
		s = 7
		goto b
	}
	goto ae
af:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aY != 0 {
		av = aY
		v = E + 1
		aw = f
		D = g
		ax = E
		ay = F
		goto k
	}
	goto ag
ah:
	m.G0 = c + 4368
	goto ai
}
func Fn2593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, aW, aX, aY, aZ, a0, H, a1, a2, a3, a4, g, v, az, s, a5 int32
	var a6, a7, a8, a9, ba, bb, e, bc, I, bd, A, be, aA, aB, bf, bg int32
	var J, h, bh, aC, bi, bj, w, bk, bl, bm, p, bn, bo, aD, bp, q int32
	var bq, br, K, bs, bt, bu, ak, bv, bw, bx, al, by, bz, bA, B, bB int32
	var t, aE, L, f, bC, bD, N, bE, bF, O, bG, bH, bI, x, bJ, bK int32
	var bL, bM, P, bN, bO, bP, i, bQ, aF, bR, Q, am, bS, bT, bU, an int32
	var bV, bW, bX, ao, bY, bZ, b0, y, aG, aH, R, aI, ap, b1, b2, S int32
	var b3, b4, b5, C, b6, aJ, aK, T, D, U, b7, V, aL, W, X, b8 int32
	var b9, Y, ca, cb, cc, Z, cd, aq, E, F, ar, ce, as, c, at, au int32
	var cf, cg, ch, aa, ab, z, ac, ci, d, ad, ae, af, cj, ag, ck, cl int32
	var cm, cn, aM, co, aN, ah, av, cp, cq, cr, aO, aP, G, cs, aQ, u int32
	var ct, j, k, l, n, o, cu, cv, cw, cx, cy, cz, ai, cA, cB, cC int32
	var aR, aS, aT, aU, aV, aw, ax, ay, r int64
	_, _, _, _ = bw, bz, bW, bZ
	aj = 0
	aW = m.G1
	if aW == 2 {
		goto j
	}
	g = l0
	v = l1
	az = aj
	s = aj
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	e = aj
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	I = base.B2i32(v == 0)
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	J = v
	h = I
q:
	bh = m.G1
	aC = 0
	if base.B2i32(bh == aC)|base.B2i32(e == aC) != 0 {
		goto r
	}
	w = J
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	p = s
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	q = w
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	K = g
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	ak = K
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	t = ak
	aE = q
	L = h
	f = p
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	N = aE
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	O = N
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	x = O
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	P = L
K:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	i = x
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	Q = t
	am = P
O:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	an = Q
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	R = an
	aI = i
	ap = am
S:
	b1 = m.G1
	if b1 == 0 {
		goto T
	}
	S = aI
U:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
	C = S
W:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	aK = ap
Y:
	T = R
	D = C
	U = aK
g:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	V = T
	aL = D
	W = U
	X = f
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	Y = aL
ac:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	Z = Y
ae:
	cd = m.G1
	if cd|Z == 0 {
		aa = V
		ab = Z
		z = W
		ac = X
		goto c
	}
	aq = V
	E = Z
	F = W
	ar = X
h:
	ce = m.G1
	if ce == 0 {
		goto af
	}
ag:
	as = aq
	c = E
	at = F
	au = ar
i:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	aa = as
	ab = c
	z = at
	ac = au
c:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
aj:
	d = aa
	ad = ab
	ae = z
	af = ac
d:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	ah = ad
	av = ae
al:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
ap:
	u = ah
b:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g = a1
	v = a4
	az = a2
	s = a3
	goto k
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = j
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	m.StepsLeft = b
	return 0
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	e = bb
	goto m
n:
	I = az
	goto o
p:
	if I != 0 {
		t = g
		aE = v
		L = I
		f = s
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(v)+4))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = be
	aA = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if aA != 0 {
		as = g
		c = aA
		at = A
		au = s
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, _consts[26]))
	bf = base.B2i32(aB == 0)
	if aB == 0 {
		V = g
		aL = bf
		W = A
		X = s
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bg
	h = A
	goto q
r:
	m.StepsLeft = b - 1
	bi = m.T0[J].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		j = g
		k = J
		l = h
		n = s
		o = 0
		goto a
	}
	w = bi
	goto s
t:
	bl = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(bl) <= 83 {
		goto ar
	}
as:
	aR = *(*int64)(unsafe.Add(a, _consts[30]))
	if aR <= 0 {
		goto e
	}
	aS = base.I64_extend_i32_s(w)
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if aR-aS <= aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
e:
	bm = *(*int32)(unsafe.Add(a, _consts[27]))
	p = bm
	goto u
ar:
	*(*int32)(unsafe.Add(a, _consts[29])) = 84
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	aU = *(*int64)(unsafe.Add(a, _consts[33]))
	if aU == 0 {
		goto e
	}
	if aT < aU-aS {
		goto e
	}
	aa = g
	ab = w
	z = h
	ac = s
	goto c
v:
	m.StepsLeft = b - 1
	bo = m.T0[p].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bp = m.G1
	if bp == aD {
		j = g
		k = w
		l = h
		n = p
		o = aD
		goto a
	}
	q = bo
	goto w
x:
	if q == 0 {
		aa = g
		ab = q
		z = h
		ac = p
		goto c
	}
	br = *(*int32)(unsafe.Add(a, _consts[34]))
	K = br
	goto y
z:
	m.StepsLeft = b - 1
	bt = m.T0[K].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		j = K
		k = q
		l = h
		n = p
		o = 2
		goto a
	}
	ak = bt
	goto A
B:
	bw = 28484856
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	al = bx + ak
	*(*int32)(unsafe.Add(a, _consts[31])) = al
	by = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(by) < uint32(al) {
		goto au
	}
av:
	bz = 28484892
	bA = *(*int32)(unsafe.Add(a, _consts[36]))
	B = bA + 1
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	bB = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(B) <= uint32(bB) {
		aq = B
		E = q
		F = h
		ar = p
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = B
	aq = B
	E = q
	F = h
	ar = p
	goto h
au:
	*(*int32)(unsafe.Add(a, _consts[35])) = al
	goto av
D:
	bD = *(*int32)(unsafe.Add(a, _consts[26]))
	N = base.B2i32(bD == 0)
	goto E
F:
	if N != 0 {
		R = t
		aI = N
		ap = L
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, _consts[28]))
	O = bF
	goto G
H:
	m.StepsLeft = b - 1
	bH = m.T0[O].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = t
		k = O
		l = L
		n = f
		o = 3
		goto a
	}
	x = bH
	goto I
J:
	bK = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(bK) <= 83 {
		goto aw
	}
ax:
	aV = *(*int64)(unsafe.Add(a, _consts[30]))
	if aV <= 0 {
		goto f
	}
	aw = base.I64_extend_i32_s(x)
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if aV-aw <= ax {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
f:
	bM = *(*int32)(unsafe.Add(a, _consts[27]))
	P = bM
	goto K
aw:
	*(*int32)(unsafe.Add(a, _consts[29])) = 84
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	ay = *(*int64)(unsafe.Add(a, _consts[33]))
	if ay == 0 {
		goto f
	}
	bL = base.B2i32(ay-aw <= ax)
	if ay-aw <= ax {
		d = t
		ad = x
		ae = bL
		af = f
		goto d
	}
	goto f
L:
	m.StepsLeft = b - 1
	bO = m.T0[P].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = t
		k = x
		l = P
		n = f
		o = 4
		goto a
	}
	i = bO
	goto M
N:
	aF = base.B2i32(i == 0)
	if i == 0 {
		d = t
		ad = i
		ae = aF
		af = f
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, _consts[34]))
	Q = bR
	am = aF
	goto O
P:
	m.StepsLeft = b - 1
	bT = m.T0[Q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = Q
		k = i
		l = am
		n = f
		o = 5
		goto a
	}
	an = bT
	goto Q
R:
	bW = 28484856
	bX = *(*int32)(unsafe.Add(a, _consts[31]))
	ao = bX + an
	*(*int32)(unsafe.Add(a, _consts[31])) = ao
	bY = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(bY) < uint32(ao) {
		goto az
	}
aA:
	bZ = 28484892
	b0 = *(*int32)(unsafe.Add(a, _consts[36]))
	y = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[36])) = y
	aG = *(*int32)(unsafe.Add(a, _consts[37]))
	aH = base.B2i32(uint32(y) <= uint32(aG))
	if uint32(y) <= uint32(aG) {
		T = aH
		D = i
		U = y
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = y
	T = aH
	D = i
	U = y
	goto g
az:
	*(*int32)(unsafe.Add(a, _consts[35])) = ao
	goto aA
T:
	b2 = *(*int32)(unsafe.Add(a, _consts[27]))
	S = b2
	goto U
V:
	m.StepsLeft = b - 1
	b4 = m.T0[S].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = R
		k = S
		l = ap
		n = f
		o = 6
		goto a
	}
	C = b4
	goto W
X:
	aJ = base.B2i32(C == 0)
	if C == 0 {
		d = R
		ad = C
		ae = aJ
		af = f
		goto d
	}
	aK = aJ
	goto Y
Z:
	base.MemoryFill(m, D, int32(0), int32(84))
	as = T
	c = D
	at = U
	au = f
	goto i
ab:
	b9 = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = b9
	goto ac
ad:
	m.StepsLeft = b - 1
	cb = m.T0[Y].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = V
		k = Y
		l = W
		n = X
		o = 7
		goto a
	}
	Z = cb
	goto ae
af:
	base.MemoryFill(m, E, int32(0), int32(84))
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = 1465
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = E
	goto ag
ah:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if cg != 0 {
		u = c
		goto b
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(ch)
	u = c
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = 1465
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = 0
	goto aj
ak:
	ag = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if ck != 0 {
		u = ag
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if cl != 0 {
		u = ag
		goto b
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cn {
		goto aB
	}
aC:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aM)
	co = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = co + 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if aN == aM {
		u = ag
		goto b
	}
	ah = ag
	av = aN
	goto al
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aC
am:
	m.StepsLeft = b - 1
	Fn2347(m, av, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		j = d
		k = ah
		l = av
		n = af
		o = 8
		goto a
	}
	goto an
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 7
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+164))
	if aP == 0 {
		u = ah
		goto b
	}
	G = aP
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 7
	cs = *(*int32)(unsafe.Add(a, uint32(G)+40))
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = cs + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+164))
	if aQ != 0 {
		G = aQ
		goto aD
	}
	goto ap
aq:
	m.StepsLeft = b
	return u
}
func Fn2610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bM, bN, bO, bP, bQ, r, bR, bS, bT, bU, bV, bW, s, T, aJ int32
	var U, V, W, bX, bY, bZ, b0, b1, b2, b3, e, b4, X, b5, b6, aq int32
	var Y, b7, aK, A, t, aL, aM, ar, b8, B, b9, aN, aO, ca, C, D int32
	var Z, E, cb, F, cc, aP, cd, ce, G, cf, H, aa, cg, aQ, aR, aS int32
	var aT, aU, as, ab, aV, aW, aX, ch, aY, ci, cj, p, ac, aZ, a0, a1 int32
	var ck, I, u, ad, a2, a3, a4, a5, J, a6, ae, a7, af, a8, at, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, cl int32
	var c, au, K, f, g, v, cm, cn, ag, co, cp, ah, cq, cr, bp, cs int32
	var L, ct, cu, cv, N, cw, cx, cy, q, cz, cA, ai, cB, cC, cD, av int32
	var cE, cF, cG, aw, cH, cI, cJ, w, bq, br, bs, aj, ax, cK, cL, O int32
	var cM, cN, cO, ak, cP, al, am, d, cQ, bt, bu, bv, bw, ay, az, cR int32
	var aA, aB, aC, aD, cS, cT, cU, bx, P, by, bz, Q, cV, bA, R, x int32
	var cW, bB, cX, cY, cZ, aE, c0, bC, bD, S, c1, an, bE, aF, aG, c2 int32
	var c3, ao, c4, c5, ap, c6, c7, c8, aH, c9, da, db, dc, dd, bF, bG int32
	var bH, de, df, aI, dg, dh, di, h, i, j, k, l, n, o, dj, dk int32
	var dl, dm, dn, do, y, dp, dq, dr int32
	var bI, bJ, bK, bL int64
	_, _, _, _ = cF, cI, da, dc
	z = 0
	bM = m.G1
	if bM == 2 {
		goto f
	}
	s = l0
	T = l1
	aJ = z
	U = z
	V = z
	W = z
g:
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = z
i:
	b4 = m.G1
	if b4 != 0 {
		goto j
	}
	X = base.B2i32(s == 0)
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	aq = T
	Y = X
m:
	b7 = m.G1
	if Y != 0 {
		goto n
	}
	aK = 1
o:
	if aK != 0 {
		goto p
	}
	as = s
	ab = aq
	aV = Y
	aW = U
	aX = V
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
	p = as
	ac = ab
	aZ = aV
	a0 = aW
	a1 = aX
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	bd = p
	be = ac
	bf = aZ
	bg = a0
	bh = a1
	bi = W
u:
	bj = bd
	bk = be
	bl = bf
	bm = bg
	bn = bh
	bo = bi
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	c = bj
	au = bk
	K = bl
	f = bm
	g = bn
	v = bo
d:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	ag = au
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	ah = ag
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	L = ah
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	N = K
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	q = v
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	ai = L
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	av = ai
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	bs = av
	aj = N
	ax = q
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	O = bs
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	ak = ax
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	al = O
	am = aj
	d = ak
b:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	aB = al
	aC = am
	aD = f
T:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	bx = g
V:
	P = aB
	by = aC
	bz = aD
	Q = bx
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto X
	}
	R = by
	x = bz
Y:
	cW = m.G1
	if x != 0 {
		goto Z
	}
	bB = 1
aa:
	if bB != 0 {
		goto ab
	}
	bD = R
	S = Q
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	aF = P
	aG = bD
ae:
	c2 = m.G1
	if c2 == 0 {
		goto af
	}
	ao = c
ag:
	c4 = m.G1
	if c4 == 0 {
		goto ah
	}
	ap = ao
ai:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	aH = ap
ak:
	c9 = m.G1
	if c9 == 0 {
		goto al
	}
	bG = aH
am:
	bH = bG
an:
	de = m.G1
	if de == 0 {
		goto ao
	}
	aI = bH
ap:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	di = m.G1
	if di == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bR
	T = bW
	aJ = bS
	U = bT
	V = bU
	W = bV
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = o
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	m.StepsLeft = b
	return 0
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	e = b3
	goto i
j:
	X = aJ
	goto k
l:
	if X != 0 {
		bj = s
		bk = T
		bl = X
		bm = U
		bn = V
		bo = W
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = T - 1
	Y = base.B2i32(uint32(b6) < 4001)
	goto m
n:
	aK = b7
	goto o
p:
	A = s
	t = aq
	aL = Y
	aM = U
	ar = V
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto au
	}
	C = A
	D = aL
	Z = aM
	E = ar
av:
	cb = m.G1
	if cb == 0 {
		goto aw
	}
	F = Z
ax:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(e == aP) != 0 {
		goto ay
	}
	G = C
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	H = G
	aa = F
e:
	cg = m.G1
	if cg == 0 {
		goto aB
	}
	aT = t
	aU = D
aC:
	as = H
	ab = aT
	aV = aU
	aW = aa
	aX = E
	goto q
au:
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b9 = base.B2i32(B == 0)
	if B == 0 {
		p = A
		ac = t
		aZ = B
		a0 = b9
		a1 = ar
		goto s
	}
	aN = base.I32_div_u_s(t, B)
	aO = aN<<2 + A
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	C = ca
	D = B
	Z = aO
	E = aN
	goto av
aw:
	if C != 0 {
		H = C
		aa = Z
		goto e
	}
	F = Z + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	cd = Fn2609(m, D)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = C
		i = t
		j = D
		k = F
		l = E
		n = W
		o = 0
		goto a
	}
	G = cd
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		H = G
		aa = F
		goto e
	}
	m.StepsLeft = b
	return 7
aB:
	aQ = t - D*E
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = base.B2i32(4000 < uint32(aR))
	if 4000 < uint32(aR) {
		A = H
		t = aQ
		aL = aS
		aM = aa
		ar = E
		goto at
	}
	aT = aQ
	aU = aS
	goto aC
r:
	aY = int32(uint32(ab)>>3) + as
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+12)))
	cj = int32(int64(ci) | int64(int32(1)<<(uint(ab&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+12)) = uint8(cj)
	m.StepsLeft = b
	return 0
t:
	I = ac + 1
	u = p + 12
	ad = base.I32_rem_u_s(ac, int32(125))
	a2 = *(*int32)(unsafe.Add(a, uint32(u+ad<<2)))
	if a2 != 0 {
		goto aD
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = base.B2i32(124 <= uint32(af))
	if 124 <= uint32(af) {
		c = p
		au = ad
		K = af
		f = u
		g = I
		v = a8
		goto d
	}
	at = ad
	a9 = af
	ba = a8
aE:
	bb = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bb
	bc = u + at<<2
	*(*int32)(unsafe.Add(a, uint32(bc))) = I
	bd = bc
	be = at
	bf = bb
	bg = u
	bh = I
	bi = ba
	goto u
aD:
	a3 = ad
	a4 = a2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == I {
		goto aG
	}
	a5 = a3 + 1
	if 124 < uint32(a5) {
		goto aH
	}
	J = a5
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(u+J<<2)))
	if a6 != 0 {
		a3 = J
		a4 = a6
		goto aF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = base.B2i32(uint32(ae) < 62)
	if uint32(ae) < 62 {
		at = J
		a9 = ae
		ba = a7
		goto aE
	}
	c = p
	au = J
	K = ae
	f = u
	g = I
	v = a7
	goto d
aG:
	m.StepsLeft = b
	return 0
aH:
	J = 0
	goto aI
w:
	m.StepsLeft = b
	return 0
x:
	cn = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = base.B2i32(cn == 0)
	goto y
z:
	if ag != 0 {
		bs = ag
		aj = K
		ax = v
		goto M
	}
	cp = *(*int32)(unsafe.Add(a, _consts[28]))
	ah = cp
	goto A
B:
	m.StepsLeft = b - 1
	cr = m.T0[ah].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cs = m.G1
	if cs == bp {
		h = c
		i = ah
		j = K
		k = f
		l = g
		n = v
		o = bp
		goto a
	}
	L = cr
	goto C
D:
	cu = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(cu) <= 499 {
		goto aJ
	}
aK:
	bI = *(*int64)(unsafe.Add(a, _consts[30]))
	if bI <= 0 {
		goto c
	}
	bJ = base.I64_extend_i32_s(L)
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if bI-bJ <= bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
c:
	cv = *(*int32)(unsafe.Add(a, _consts[27]))
	N = cv
	goto E
aJ:
	*(*int32)(unsafe.Add(a, _consts[29])) = 500
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	bL = *(*int64)(unsafe.Add(a, _consts[33]))
	if bL == 0 {
		goto c
	}
	if bK < bL-bJ {
		goto c
	}
	m.StepsLeft = b
	return 7
F:
	m.StepsLeft = b - 1
	cx = m.T0[N].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = c
		i = L
		j = N
		k = f
		l = g
		n = v
		o = 2
		goto a
	}
	q = cx
	goto G
H:
	if q != 0 {
		cA = *(*int32)(unsafe.Add(a, _consts[34]))
		ai = cA
		goto I
	}
	m.StepsLeft = b
	return 7
J:
	m.StepsLeft = b - 1
	cC = m.T0[ai].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = c
		i = ai
		j = N
		k = f
		l = g
		n = q
		o = 3
		goto a
	}
	av = cC
	goto K
L:
	cF = 28484856
	cG = *(*int32)(unsafe.Add(a, _consts[31]))
	aw = cG + av
	*(*int32)(unsafe.Add(a, _consts[31])) = aw
	cH = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(cH) < uint32(aw) {
		goto aM
	}
aN:
	cI = 28484892
	cJ = *(*int32)(unsafe.Add(a, _consts[36]))
	w = cJ + 1
	*(*int32)(unsafe.Add(a, _consts[36])) = w
	bq = *(*int32)(unsafe.Add(a, _consts[37]))
	br = base.B2i32(uint32(w) <= uint32(bq))
	if uint32(w) <= uint32(bq) {
		al = w
		am = br
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = w
	al = w
	am = br
	d = q
	goto b
aM:
	*(*int32)(unsafe.Add(a, _consts[35])) = aw
	goto aN
N:
	cL = *(*int32)(unsafe.Add(a, _consts[27]))
	O = cL
	goto O
P:
	m.StepsLeft = b - 1
	cN = m.T0[O].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = c
		i = O
		j = aj
		k = f
		l = g
		n = ax
		o = 4
		goto a
	}
	ak = cN
	goto Q
R:
	if ak != 0 {
		al = O
		am = aj
		d = ak
		goto b
	}
	m.StepsLeft = b
	return 7
S:
	bt = 500
	base.MemoryCopy(m, d, f, bt)
	base.MemoryFill(m, f, int32(0), bt)
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = 125
	bw = base.I32_div_u_s(bu, bv)
	ay = bw + base.B2i32(bw*bv != bu)
	az = 4000
	cR = base.B2i32(uint32(az) < uint32(ay))
	if uint32(az) < uint32(ay) {
		goto aO
	}
	aA = az
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = 0
	aC = aA
	aD = cR
	goto T
aO:
	aA = ay
	goto aP
U:
	m.StepsLeft = b - 1
	cT = Fn2610(m, c, g)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		h = c
		i = aB
		j = aC
		k = aD
		l = g
		n = d
		o = 5
		goto a
	}
	bx = cT
	goto V
X:
	bA = *(*int32)(unsafe.Add(a, uint32(P+d)))
	R = bA
	x = base.B2i32(bA == 0)
	goto Y
Z:
	bB = cW
	goto aa
ab:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 6) != 0 {
		goto aQ
	}
	aE = R
aR:
	c0 = m.G1
	if c0 != 0 {
		goto aS
	}
	bC = aE | Q
aT:
	bD = aE
	S = bC
	goto ac
aQ:
	m.StepsLeft = b - 1
	cY = Fn2610(m, c, R)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = c
		i = P
		j = R
		k = x
		l = Q
		n = d
		o = 6
		goto a
	}
	aE = cY
	goto aR
aS:
	bC = Q
	goto aT
ad:
	an = P + 4
	bE = base.B2i32(an != 500)
	if an != 500 {
		P = an
		by = bE
		bz = x
		Q = S
		goto W
	}
	aF = an
	aG = bE
	goto ae
af:
	c3 = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = base.B2i32(c3 == 0)
	goto ag
ah:
	if ao != 0 {
		bH = ao
		goto an
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[34]))
	ap = c5
	goto ai
aj:
	m.StepsLeft = b - 1
	c7 = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = ap
		i = aF
		j = aG
		k = x
		l = S
		n = d
		o = 7
		goto a
	}
	aH = c7
	goto ak
al:
	da = 28484856
	db = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = db - aH
	dc = 28484892
	dd = *(*int32)(unsafe.Add(a, _consts[36]))
	bF = dd - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = bF
	bG = bF
	goto am
ao:
	df = *(*int32)(unsafe.Add(a, _consts[38]))
	aI = df
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = aI
		i = aF
		j = aG
		k = x
		l = S
		n = d
		o = 8
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return S
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, Q, i, g, R, a8, a9, L, S, aB, N, T, U int32
	var O, ce, cf, cg, ch, ci, cj, ck, n, cl, cm, ba, b, V, cn, bb int32
	var bc, bd, be, W, aC, X, co, Y, cp, bf, cq, cr, aD, cs, bg, o int32
	var j, Z, aa, ct, cu, ab, cv, bh, cw, cx, bi, cy, ac, cz, bj, bk int32
	var cA, aE, bl, ad, aF, aG, k, cB, bm, bn, l, e, bo, bp, u, p int32
	var bq, q, cC, cD, cE, br, cF, cG, bs, bt, r, aH, aI, cH, cI, ae int32
	var af, cJ, cK, cL, aJ, bu, cM, cN, bv, cO, bw, cP, v, ag, aK, cQ int32
	var ah, ai, cR, cS, cT, aj, ak, cU, aL, al, am, bx, an, s, aM, aN int32
	var by, cV, cW, bz, ao, aO, cX, ap, aq, cY, cZ, c0, ar, as, c1, aP int32
	var aQ, at, bA, bB, bC, bD, P, bE, aR, aS, c2, c3, c4, c5, w, au int32
	var x, y, z, c6, bF, av, bG, aT, aU, aV, c7, aW, aX, aY, aw, aZ int32
	var a0, ax, a1, c8, ay, bH, bI, a2, a3, bJ, bK, bL, c9, az, da, db int32
	var dc, a4, bM, bN, bO, bP, bQ, a5, bR, aA, a6, dd, de, df, bS, bT int32
	var dg, bU, a7, dh, bV, t, di, A, B, C, D, E, F, G, H, I int32
	var J, K, dj, dk, dl, dm, dn, do, f, dp, dq, dr int32
	h = 0
	bW = m.G1
	if bW == 2 {
		goto f
	}
	Q = l0
	i = l1
	g = l2
	R = l3
	a8 = h
	a9 = h
	L = h
	S = h
	aB = h
	N = h
	T = h
	U = h
	O = h
g:
	ce = m.G1
	if ce == 2 {
		goto h
	}
	n = h
i:
	cl = m.G1
	if cl == 0 {
		goto j
	}
	b = a8
	V = a9
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	W = Q
	aC = R
	X = aB
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	Y = S
o:
	cp = m.G1
	bf = 0
	if base.B2i32(cp == bf)|base.B2i32(n == bf) != 0 {
		goto p
	}
q:
	cr = m.G1
	if cr == 0 {
		t = Y
		goto a
	}
	aD = Y
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	o = W
	j = aC
	Z = aD
	aa = X
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	ab = V
v:
	cv = m.G1
	if ab != 0 {
		goto w
	}
	bh = 1
x:
	if bh != 0 {
		goto y
	}
	bk = Z
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	ad = ab
	aF = bk
	aG = T
	k = U
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	bm = aa
	bn = aG
	l = O
D:
	e = o
	bo = ad
	bp = L
	u = aF
	p = bm
	bq = N
	q = bn
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = m.G1
	if cC == 0 {
		goto F
	}
	r = bo
	aH = bp
	aI = bq
G:
	cH = m.G1
	if cH == 0 {
		goto H
	}
	ae = aH
	af = aI
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	v = r
	ag = ae
	aK = af
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	ah = e
	ai = u
O:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	cT = m.G1
	if cT == 0 {
		t = ai
		goto a
	}
	aj = ah
	ak = ai
R:
	cU = m.G1
	if cU == 0 {
		goto S
	}
	an = aj
	s = v
	aM = ag
	aN = ak
	by = aK
T:
	cV = m.G1
	if cV == 0 {
		goto U
	}
	ao = aM
	aO = by
V:
	cX = m.G1
	if cX == 0 {
		goto W
	}
	ap = an
	aq = aN
X:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
Z:
	c0 = m.G1
	if c0 == 0 {
		t = aq
		goto a
	}
	ar = ap
	as = aq
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	bD = ar
	P = s
	bE = ao
	aR = as
	aS = aO
ac:
	c2 = m.G1
	if c2 == 0 {
		goto ad
	}
	w = bD
	au = P
	x = bE
	y = aR
	z = aS
c:
	c6 = m.G1
	if c6 == 0 {
		goto ae
	}
	aT = au
	aU = p
	aV = q
af:
	c7 = m.G1
	if c7 == 0 {
		ay = w
		bH = aT
		bI = x
		a2 = y
		a3 = aU
		bJ = z
		bK = aV
		bL = l
		goto ag
	}
	aW = w
	aX = aT
	aY = x
	aw = y
	aZ = aU
	a0 = z
	ax = aV
	a1 = l
d:
	c8 = m.G1
	if base.B2i32(c8 == 0)&base.B2i32(ax != k) != 0 {
		t = aw
		goto a
	}
	ay = aW
	bH = aX
	bI = aY
	a2 = aw
	a3 = aZ
	bJ = a0
	bK = ax
	bL = a1
ag:
	c9 = m.G1
	if c9 != 0 {
		goto ah
	}
	az = base.B2i32(j != 5)
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
	a5 = ay
	bR = az
	aA = a2
	a6 = a3
ak:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(n == 5) != 0 {
		goto al
	}
am:
	df = m.G1
	if df == 0 {
		t = aA
		goto a
	}
	bS = aA
	bT = a6
an:
	dg = m.G1
	if dg == 0 {
		goto ao
	}
ap:
	a7 = bS
e:
	dh = m.G1
	if dh != 0 {
		goto aq
	}
	bV = 0
ar:
	t = bV
a:
	di = m.G1
	if di == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 52
	b0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = b1
	i = cd
	g = b2
	R = b3
	a8 = b4
	a9 = b5
	L = b6
	S = b7
	aB = b8
	N = b9
	T = ca
	U = cb
	O = cc
	goto g
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = J
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 52
	m.StepsLeft = c
	return 0
h:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	n = ck
	goto i
j:
	cm = m.G0
	ba = cm - 96
	m.G0 = ba
	b = ba
	V = base.B2i32(R != 4)
	goto k
l:
	if V != 0 {
		o = Q
		j = R
		Z = S
		aa = aB
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 16711935
	be = base.I32_rotr(bc&bd, int32(8))
	W = base.B2i32(i == be|base.I32_rotr(bc, int32(24))&bd)
	aC = be
	X = bb
	goto m
n:
	if W != 0 {
		aD = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78049
	*(*int32)(unsafe.Add(a, uint32(b))) = 25228170
	Y = 11
	goto o
p:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, b)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		A = W
		B = aC
		C = V
		D = L
		E = Y
		F = X
		G = N
		H = T
		I = U
		J = O
		K = 0
		goto b
	}
	goto q
s:
	bg = 16711935
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_rotr(g, int32(24))&bg | base.I32_rotr(g&bg, int32(8))
	a7 = aD
	goto e
u:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ab = cu
	goto v
w:
	bh = cv
	goto x
y:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 1) != 0 {
		goto at
	}
	ac = Z
au:
	cz = m.G1
	if ac != 0 {
		goto av
	}
	bj = 1
aw:
	if bj == 0 {
		t = ac
		goto a
	}
	bk = ac
	goto z
at:
	m.StepsLeft = c - 1
	cx = Fn2733(m, o)
	a = m.M
	c = m.StepsLeft
	bi = 1
	cy = m.G1
	if cy == bi {
		A = o
		B = j
		C = ab
		D = L
		E = Z
		F = aa
		G = N
		H = T
		I = U
		J = O
		K = bi
		goto b
	}
	ac = cx
	goto au
av:
	bj = cz
	goto aw
A:
	aE = 0
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(o)+24)))
	ad = base.B2i32(bl == aE)
	aF = aE
	aG = aE
	k = bl
	goto B
C:
	if ad != 0 {
		aW = o
		aX = ad
		aY = L
		aw = aF
		aZ = aa
		a0 = N
		ax = aG
		a1 = O
		goto d
	}
	bm = 1
	bn = 0
	l = base.B2i32(j != 3)
	goto D
F:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	br = p + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(br-1))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = cD & (cF<<8 | cG)
	bt = *(*int32)(unsafe.Add(a, uint32(e)+56))
	r = bs + bt
	aH = bs
	aI = bt
	goto G
H:
	if l != 0 {
		an = e
		s = r
		aM = aH
		aN = u
		by = aI
		goto T
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ae = b + 72
	af = cI
	goto I
J:
	m.StepsLeft = c - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, e, r, ae)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		A = e
		B = j
		C = r
		D = ae
		E = u
		F = p
		G = af
		H = q
		I = k
		J = l
		K = 2
		goto b
	}
	goto K
L:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = base.B2i32(uint32(bu) <= uint32(aJ))
	if uint32(bu) <= uint32(aJ) {
		w = e
		au = r
		x = cM
		y = u
		z = aJ
		goto c
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+90)))
	bv = r + cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+56))
	v = bv
	ag = base.B2i32(uint32(bv) <= uint32(bw+cP))
	aK = bw
	goto M
N:
	if ag != 0 {
		aj = e
		ak = u
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 78068
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25228170
	ah = b + 32
	ai = 11
	goto O
P:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, ah)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		A = ah
		B = j
		C = v
		D = ag
		E = ai
		F = p
		G = aK
		H = q
		I = k
		J = l
		K = 3
		goto b
	}
	goto Q
S:
	aL = v - 4
	al = *(*int32)(unsafe.Add(a, uint32(aL)))
	am = 16711935
	bx = base.B2i32(base.I32_rotr(al&am, int32(8))|base.I32_rotr(al, int32(24))&am == i)
	if base.I32_rotr(al&am, int32(8))|base.I32_rotr(al, int32(24))&am == i {
		bD = aj
		P = v
		bE = bx
		aR = ak
		aS = aL
		goto ac
	}
	w = aj
	au = v
	x = bx
	y = ak
	z = aL
	goto c
U:
	cW = *(*int32)(unsafe.Add(a, uint32(an)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+40))
	ao = base.B2i32(uint32(aM+4) <= uint32(bz))
	aO = bz
	goto V
W:
	if ao != 0 {
		ar = an
		as = aN
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 78077
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25228170
	ap = b + 48
	aq = 11
	goto X
Y:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, ap)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		A = ap
		B = j
		C = s
		D = ao
		E = aq
		F = p
		G = aO
		H = q
		I = k
		J = l
		K = 4
		goto b
	}
	goto Z
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = 16711935
	at = base.I32_rotr(aP&aQ, int32(8))
	bA = base.B2i32(at|base.I32_rotr(aP, int32(24))&aQ != i)
	if at|base.I32_rotr(aP, int32(24))&aQ != i {
		w = ar
		au = s
		x = bA
		y = as
		z = at
		goto c
	}
	bB = 16711935
	bC = base.I32_rotr(g, int32(24))&bB | base.I32_rotr(g&bB, int32(8))
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	aW = ar
	aX = s
	aY = bA
	aw = as
	aZ = bC
	a0 = at
	ax = q
	a1 = l
	goto d
ad:
	*(*uint8)(unsafe.Add(a, uint32(P-1))) = uint8(g)
	c3 = int32(uint32(g) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(P-3))) = uint8(c3)
	c4 = int32(uint32(g) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(c4)
	c5 = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(P-2))) = uint8(c5)
	a7 = aR
	goto e
ae:
	bF = p + 2
	av = q + 1
	bG = base.B2i32(k != av)
	if k != av {
		e = w
		bo = bG
		bp = x
		u = y
		p = bF
		bq = z
		q = av
		goto E
	}
	aT = bG
	aU = bF
	aV = av
	goto af
ah:
	az = j
	goto ai
aj:
	if az == 0 {
		goto ax
	}
	bP = az
	bQ = a3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78089
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25228170
	a5 = b + 16
	bR = bP
	aA = 11
	a6 = bQ
	goto ak
ax:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	a4 = db + dc
	bM = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	bN = 16711935
	bO = base.I32_rotr(bM&bN, int32(8))
	if i == bO|base.I32_rotr(bM, int32(24))&bN {
		bS = a2
		bT = a4
		goto an
	}
	bP = bO
	bQ = a4
	goto ay
al:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, a5)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		A = a5
		B = bR
		C = bH
		D = bI
		E = aA
		F = a6
		G = bJ
		H = bK
		I = k
		J = bL
		K = 5
		goto b
	}
	goto am
ao:
	bU = 16711935
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = base.I32_rotr(g, int32(24))&bU | base.I32_rotr(g&bU, int32(8))
	goto ap
aq:
	bV = a7
	goto ar
as:
	m.G0 = b + 96
	m.StepsLeft = c
	return t
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bh, bi, bj, bk, bl, g, bm, bn, bo, bp, bq, br, bs, aE, d int32
	var v, aj, G, H, ak, bt, bu, bv, bw, bx, by, bz, f, bA, aF, I int32
	var bB, bC, J, bD, K, bE, aG, L, bF, al, w, aH, aI, aJ, aK, am int32
	var aL, aM, aN, an, aO, aP, bG, D, aQ, x, bH, ao, aR, bI, aS, bJ int32
	var aT, ap, N, aU, aq, O, aV, ar, as, at, P, aW, Q, R, aX, bK int32
	var aY, au, S, r, bL, aZ, bM, bN, c, bO, bP, T, bQ, bR, a0, bS int32
	var y, bT, bU, U, bV, bW, V, bX, bY, bZ, av, b0, b1, b2, b3, b4 int32
	var a1, a2, a3, aw, b5, b6, W, b7, b8, b9, ax, X, ca, cb, a4, a5 int32
	var a6, a7, Y, z, h, s, cc, cd, Z, ce, cf, aa, cg, ch, ci, A int32
	var cj, ck, cl, ab, cm, cn, co, i, cp, cq, ac, cr, cs, ct, ay, cu int32
	var cv, cw, az, cx, cy, cz, aA, cA, a8, a9, cB, cC, ad, cD, cE, cF int32
	var ae, cG, ba, aB, cH, bb, bc, bd, cI, e, cJ, aC, cK, j, k, l int32
	var n, o, cL, cM, cN, cO, cP, cQ, p, cR, cS, cT int32
	var cU, E, af, cV, B, t, cW, C, aD, be, F, bf, ag, ah, bg, u int64
	var cX, q int64
	_, _, _, _, _ = b1, b3, cb, cv, cy
	ai = 0
	bh = m.G1
	if bh == 2 {
		goto k
	}
	aE = l0
	d = l1
	v = l2
	aj = l3
	G = l4
	H = ai
	E = 0
	ak = ai
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	f = ai
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	I = aE
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	au = I
	S = H
	af = E
	r = ak
r:
	bL = m.G1
	aZ = 0
	if base.B2i32(bL == aZ)|base.B2i32(f == aZ) != 0 {
		goto s
	}
	c = au
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	T = S
	B = af
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	y = T
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	U = d
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	V = U
B:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	av = y
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	a2 = V
F:
	a3 = a2
	aw = av
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
	W = a3
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	ax = W
	X = aw
M:
	ca = m.G1
	if ca == 0 {
		goto N
	}
	Y = c
	z = ax
	h = X
	C = B
	s = r
d:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	Z = Y
P:
	ce = m.G1
	if ce == 0 {
		goto Q
	}
	aa = Z
R:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	A = aa
T:
	cj = m.G1
	if cj == 0 {
		goto U
	}
	ab = z
	ah = C
V:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	i = A
X:
	cp = m.G1
	if cp == 0 {
		goto Y
	}
	ac = ab
Z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	ay = ac
ab:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
	a8 = i
	a9 = ay
	bg = ah
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	ad = a8
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	ae = ad
ah:
	cG = m.G1
	if ae != 0 {
		goto ai
	}
	ba = 1
aj:
	if ba == 0 {
		e = ae
		goto e
	}
	aB = ae
h:
	cH = m.G1
	if cH != 0 {
		goto ak
	}
	bb = 7
al:
	bc = aB
	bd = bb
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	e = bc
e:
	cJ = m.G1
	if cJ == 0 {
		goto ao
	}
ap:
	aC = e
i:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 36
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cU = *(*int64)(unsafe.Add(a, uint32(g)+24))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = bm
	d = bs
	v = bn
	aj = bo
	G = bp
	H = bq
	E = cU
	ak = br
	goto l
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = o
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = n
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 36
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto n
o:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	I = base.B2i32(d == aF)
	goto p
q:
	if I != 0 {
		Y = I
		z = d
		h = H
		C = E
		s = ak
		goto d
	}
	if d&3 == 0 {
		w = d
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bC == 0 {
		goto ar
	}
	J = d + 1
	if J&3 == 0 {
		w = J
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bD == 0 {
		D = J
		goto c
	}
	K = d + 2
	if K&3 == 0 {
		w = K
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bE == 0 {
		D = K
		goto c
	}
	aG = 3
	L = d + aG
	if L&aG == 0 {
		w = L
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bF == 0 {
		D = L
		goto c
	}
	al = d + 4
	if al&3 != 0 {
		D = al
		goto c
	}
	w = al
b:
	aH = w - 5
	aI = w - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 4
	aK = aH + aJ
	am = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = am
		goto as
	}
	aN = aK
	an = am
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	aP = aN + aO
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bG != 0 {
		aN = aP
		an = an + aO
		goto at
	}
	D = aP
c:
	aQ = D - d
au:
	x = aQ & 1073741823
	bH = base.B2i32(uint32(x) < 2)
	if uint32(x) < 2 {
		Y = bH
		z = d
		h = H
		C = E
		s = x
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aR = base.B2i32(ao == 92)
	if aR == 0 {
		goto av
	}
aw:
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	if aS <= 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[40]))
	aT = aS
	ap = bJ
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	aU = *(*int32)(unsafe.Add(a, uint32(N)+52))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if O == 0 {
		Q = aq
		R = O
		goto f
	}
	if aq != O {
		Q = aq
		R = O
		goto f
	}
	aV = 1
	ar = aU + aV
	as = d + aV
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if P == 0 {
		Q = at
		R = P
		goto f
	}
	aW = 1
	if at == P {
		ar = ar + aW
		as = as + aW
		goto ay
	}
	Q = at
	R = P
f:
	if R-Q != 0 {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)+48))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = bK + 1
	aC = N
	goto i
ar:
	aQ = 0
	goto au
av:
	bI = base.B2i32(ao != 47)
	if ao != 47 {
		Y = bI
		z = d
		h = aR
		C = E
		s = x
		goto d
	}
	goto aw
j:
	aY = x + 59
	au = aY
	S = 7
	af = base.I64_extend_i32_u(aY)
	r = x
	goto r
az:
	aX = aT - 1
	if aX != 0 {
		aT = aX
		ap = ap + 4
		goto ax
	}
	goto j
s:
	m.StepsLeft = b - 1
	bM = Fn2287(m, af)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = au
		k = d
		l = S
		q = af
		n = r
		o = 0
		goto a
	}
	c = bM
	goto t
u:
	if c == 0 {
		bc = c
		bd = S
		goto am
	}
	cV = int64(*(*int32)(unsafe.Add(a, _consts[39])))
	bP = *(*int32)(unsafe.Add(a, _consts[40]))
	T = bP
	B = cV<<2 + 4
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn2290(m, T, B)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bS = m.G1
	if bS == a0 {
		j = c
		k = d
		l = T
		q = B
		n = r
		o = a0
		goto a
	}
	y = bR
	goto x
y:
	if y != 0 {
		ax = d
		X = y
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, _consts[26]))
	U = base.B2i32(bU == 0)
	goto z
A:
	if U != 0 {
		a3 = U
		aw = y
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, _consts[34]))
	V = bW
	goto B
C:
	m.StepsLeft = b - 1
	bY = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = c
		k = V
		l = y
		q = B
		n = r
		o = 2
		goto a
	}
	av = bY
	goto D
E:
	b1 = 28484856
	b2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = b2 - av
	b3 = 28484892
	b4 = *(*int32)(unsafe.Add(a, _consts[36]))
	a1 = b4 - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = a1
	a2 = a1
	goto F
H:
	b6 = *(*int32)(unsafe.Add(a, _consts[38]))
	W = b6
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = c
		k = W
		l = aw
		q = B
		n = r
		o = 3
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return 7
N:
	cb = 28485128
	a4 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(a4<<2+X))) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, _consts[40])) = X
	a5 = 1
	*(*int32)(unsafe.Add(a, _consts[39])) = a4 + a5
	a6 = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	cW = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cW
	a7 = r + a5
	if a7 != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	aC = c
	goto i
aA:
	base.MemoryCopy(m, a6, ax, a7)
	goto aB
O:
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = base.B2i32(cd == 0)
	goto P
Q:
	if Z != 0 {
		a8 = Z
		a9 = z
		bg = C
		goto ad
	}
	cf = *(*int32)(unsafe.Add(a, _consts[28]))
	aa = cf
	goto R
S:
	m.StepsLeft = b - 1
	ch = m.T0[aa].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = aa
		k = z
		l = h
		q = C
		n = s
		o = 4
		goto a
	}
	A = ch
	goto T
U:
	ck = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(ck) <= 55 {
		goto aC
	}
aD:
	aD = *(*int64)(unsafe.Add(a, _consts[30]))
	if aD <= 0 {
		ag = aD
		goto g
	}
	be = base.I64_extend_i32_s(A)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if aD-be <= F {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	ag = F
g:
	cl = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = cl
	ah = ag
	goto V
aC:
	*(*int32)(unsafe.Add(a, _consts[29])) = 56
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	bf = *(*int64)(unsafe.Add(a, _consts[33]))
	if bf == 0 {
		ag = F
		goto g
	}
	if F < bf-be {
		ag = F
		goto g
	}
	aB = A
	goto h
W:
	m.StepsLeft = b - 1
	cn = m.T0[ab].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = A
		k = ab
		l = h
		q = ah
		n = s
		o = 5
		goto a
	}
	i = cn
	goto X
Y:
	if i == 0 {
		aB = i
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = cq
	goto Z
aa:
	m.StepsLeft = b - 1
	cs = m.T0[ac].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = i
		k = ac
		l = h
		q = ah
		n = s
		o = 6
		goto a
	}
	ay = cs
	goto ab
ac:
	cv = 28484856
	cw = *(*int32)(unsafe.Add(a, _consts[31]))
	az = cw + ay
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	cx = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(cx) < uint32(az) {
		goto aF
	}
aG:
	cy = 28484892
	cz = *(*int32)(unsafe.Add(a, _consts[36]))
	aA = cz + 1
	*(*int32)(unsafe.Add(a, _consts[36])) = aA
	cA = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(aA) <= uint32(cA) {
		e = i
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = aA
	e = i
	goto e
aF:
	*(*int32)(unsafe.Add(a, _consts[35])) = az
	goto aG
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[27]))
	ad = cC
	goto af
ag:
	m.StepsLeft = b - 1
	cE = m.T0[ad].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = ad
		k = a9
		l = h
		q = bg
		n = s
		o = 7
		goto a
	}
	ae = cE
	goto ah
ai:
	ba = cG
	goto aj
ak:
	bb = h
	goto al
an:
	m.StepsLeft = b
	return bd
ao:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 3
	cX = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cX
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aC
	if G != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(v))) = 27714184
	m.StepsLeft = b
	return 0
aH:
	*(*int32)(unsafe.Add(a, uint32(G))) = aj | 128
	goto aI
}
func Fn3050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var G, bj, bk, bl, bm, bn, v, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var c, f, g, ax, ay, i, Q, az, h, bx, by, bz, bA, bB, bC, bD int32
	var j, bE, aA, aB, bF, b, al, R, bG, aC, bH, aD, aE, am, bI, aF int32
	var bJ, bK, S, bL, aG, aH, aI, d, bM, an, aJ, bN, x, bO, bP, Z int32
	var y, bQ, bR, L, bS, aK, bT, aL, bU, bV, bW, bX, bY, H, bZ, aM int32
	var T, aa, b0, b1, b2, aN, aO, ao, b3, b4, aP, aQ, ab, z, b5, U int32
	var b6, aR, b7, b8, b9, ac, ca, aS, aT, cb, ap, cc, aU, aV, aW, aX int32
	var N, I, cd, aY, ce, cf, aZ, cg, a0, a1, V, W, X, ch, ci, cj int32
	var ck, cl, ad, cm, cn, co, a2, cp, ae, cq, cr, cs, aq, ct, cu, a3 int32
	var cv, a4, a5, a6, ar, af, as, cw, cx, at, ag, ah, cy, a7, a8, a9 int32
	var ba, bb, cz, bc, J, au, O, k, K, cA, cB, bd, cC, ai, be, bf int32
	var cD, cE, cF, av, cG, aj, cH, cI, P, bg, bh, ak, cJ, Y, cK, cL int32
	var cM, cN, cO, cP, bi, A, B, C, D, E, F, cQ, cR, aw, cS, cT int32
	var cU, l, n, o, p, q, r, s, t, cV, cW, cX, cY, cZ, c0, w int32
	var c1, c2, c3 int32
	var u int64
	G = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	c = l0
	f = l1
	g = l2
	ax = G
	ay = G
	i = G
	Q = G
	az = G
	h = G
g:
	bx = m.G1
	if bx == 2 {
		goto h
	}
	j = G
i:
	bE = m.G1
	if bE == 0 {
		goto j
	}
	b = ax
	al = ay
	R = az
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	am = al
m:
	bI = m.G1
	aF = 0
	if base.B2i32(bI == aF)|base.B2i32(j == aF) != 0 {
		goto n
	}
	S = R
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	aH = am
q:
	aI = aH
	d = S
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	aJ = aI
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	Z = aJ
	y = Q
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	L = Z
x:
	bS = m.G1
	if L != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	H = y
D:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
	T = f
	aa = L
F:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
H:
	b2 = m.G1
	if b2 == 0 {
		A = T
		B = aa
		C = i
		D = H
		E = d
		F = h
		goto b
	}
	aN = T
	aO = aa
	ao = H
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	aP = ao
K:
	aQ = aN
	ab = aO
	z = aP
L:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	U = aQ
N:
	b6 = m.G1
	if U != 0 {
		goto O
	}
	aR = 1
P:
	if aR != 0 {
		goto Q
	}
	aT = U
R:
	cb = m.G1
	if cb != 0 {
		goto S
	}
	ap = base.B2i32(z == 1)
	cc = base.B2i32(g == 0)
	if g == 0 {
		a7 = ap
		a8 = cc
		a9 = i
		ba = z
		bb = h
		goto T
	}
	aU = ap
	aV = ap
U:
	aW = aU
	aX = i
	N = z
	I = aV
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	V = aW
	W = aX
	X = h
X:
	ch = m.G1
	if ch == 0 {
		goto Y
	}
Z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
ad:
	cl = m.G1
	if cl != 0 {
		goto ae
	}
	ad = b + 116
af:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 6) != 0 {
		goto ag
	}
	a2 = ad
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	ar = a2
	af = W
	as = X
aj:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
al:
	at = ar
	ag = af
	ah = as
d:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	a7 = at
	a8 = I
	a9 = ag
	ba = N
	bb = ah
T:
	cz = m.G1
	if cz != 0 {
		goto an
	}
	bc = 0
ao:
	J = a7
	au = a8
	O = bc
	k = ba
	K = bb
e:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto ap
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ai = bd
	be = base.B2i32(bd < cC)
aq:
	if be != 0 {
		goto ar
	}
	bf = 1
as:
	if bf != 0 {
		goto at
	}
	aj = ai
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	bh = aj
aw:
	ak = bh
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	bi = O
az:
	A = J
	B = ak
	C = bi
	D = k
	E = d
	F = K
b:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
	aw = c
aB:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 9) != 0 {
		goto aC
	}
c:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
aE:
	m.StepsLeft = e
	return
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	br = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bo
	f = bw
	g = bp
	ax = bq
	ay = br
	i = bs
	Q = bt
	az = bu
	h = bv
	goto g
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = t
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = e
	return
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = bD
	goto i
j:
	aA = m.G0
	aB = aA - 144
	m.G0 = aB
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = aB
	al = aA
	R = bF
	goto k
l:
	if R != 0 {
		aI = al
		d = R
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aC == 0 {
		goto aF
	}
	aE = aC
aG:
	am = aE
	goto m
aF:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	aD = bH | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(aD)
	aE = aD
	goto aG
n:
	m.StepsLeft = e - 1
	bJ = Fn2503(m, c)
	a = m.M
	e = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		l = c
		n = f
		o = am
		p = i
		q = Q
		r = R
		s = h
		t = 0
		goto a
	}
	S = bJ
	goto o
p:
	aG = base.B2i32(S == 0)
	if S == 0 {
		A = f
		B = aG
		C = i
		D = Q
		E = S
		F = h
		goto b
	}
	aH = aG
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if an != 0 {
		A = f
		B = an
		C = i
		D = Q
		E = d
		F = h
		goto b
	}
	aJ = an
	goto t
u:
	if f != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(c)))
		bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
		Z = base.B2i32(bP == 0)
		y = bO
		goto v
	}
	x = 0
	if g != 0 {
		aW = x
		aX = x
		N = x
		I = x
		goto V
	}
	J = x
	au = x
	O = x
	k = x
	K = h
	goto e
w:
	if Z != 0 {
		aN = f
		aO = Z
		ao = y
		goto I
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+201)))
	L = base.B2i32(bR == 0)
	goto x
y:
	aK = bS
	goto z
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 1) != 0 {
		goto aH
	}
aI:
	bV = m.G1
	if bV == 0 {
		A = f
		B = L
		C = i
		D = y
		E = d
		F = h
		goto b
	}
	goto B
aH:
	m.StepsLeft = e - 1
	Fn2347(m, c, 25263692, 0)
	a = m.M
	e = m.StepsLeft
	aL = 1
	bU = m.G1
	if bU == aL {
		l = c
		n = f
		o = L
		p = i
		q = y
		r = d
		s = h
		t = aL
		goto a
	}
	goto aI
C:
	m.StepsLeft = e - 1
	bX = Fn3085(m, y, f)
	a = m.M
	e = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = c
		n = f
		o = L
		p = i
		q = y
		r = d
		s = h
		t = 2
		goto a
	}
	H = bX
	goto D
E:
	aM = base.B2i32(0 <= H)
	if 0 <= H {
		aQ = f
		ab = aM
		z = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	T = b + 16
	aa = aM
	goto F
G:
	m.StepsLeft = e - 1
	Fn2347(m, c, 25308377, T)
	a = m.M
	e = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = T
		o = aa
		p = i
		q = H
		r = d
		s = h
		t = 3
		goto a
	}
	goto H
J:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+200)))
	aP = b4
	goto K
M:
	if base.B2i32(g == 0)&base.B2i32(z == 1) != 0 {
		goto c
	}
	U = base.B2i32(z != 1)
	goto N
O:
	aR = b6
	goto P
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 4) != 0 {
		goto aJ
	}
	ac = U
aK:
	ca = m.G1
	if ac != 0 {
		goto aL
	}
	aS = 1
aM:
	if aS == 0 {
		A = ac
		B = ab
		C = i
		D = z
		E = d
		F = h
		goto b
	}
	aT = ac
	goto R
aJ:
	m.StepsLeft = e - 1
	b8 = Fn2367(m, c)
	a = m.M
	e = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		l = c
		n = U
		o = ab
		p = i
		q = z
		r = d
		s = h
		t = 4
		goto a
	}
	ac = b8
	goto aK
aL:
	aS = ca
	goto aM
S:
	aU = aT
	aV = ab
	goto U
W:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 24
	ce = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aZ = ce + cf
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1509
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1510
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cg)+140))
	a1 = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	V = a0
	W = base.B2i32(aZ <= a0)
	X = a1
	goto X
Y:
	if W != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto Z
aa:
	m.StepsLeft = e - 1
	Fn2347(m, c, 25360842, b)
	a = m.M
	e = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		l = c
		n = V
		o = I
		p = W
		q = N
		r = d
		s = X
		t = 5
		goto a
	}
	goto ab
ac:
	at = V
	ag = 0
	ah = X
	goto d
ae:
	ad = V
	goto af
ag:
	m.StepsLeft = e - 1
	cn = Fn2502(m, ad, g)
	a = m.M
	e = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = c
		n = ad
		o = I
		p = W
		q = N
		r = d
		s = X
		t = 6
		goto a
	}
	a2 = cn
	goto ah
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+248))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(ae)+248)) = cq - cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = cs & 32784
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq | ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cu <= 0 {
		goto aN
	}
	a4 = ae
aO:
	at = a4
	ag = 0
	ah = aq
	goto d
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	ar = a5
	af = a6
	as = aq
	goto aj
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	cv = base.B2i32(a3 <= 0)
	if a3 <= 0 {
		goto aP
	}
	a4 = cv
	goto aO
ak:
	m.StepsLeft = e - 1
	Fn3083(m, c, g, af)
	a = m.M
	e = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		l = c
		n = ar
		o = I
		p = af
		q = N
		r = d
		s = as
		t = 7
		goto a
	}
	goto al
am:
	J = I
	au = I
	O = ag
	k = N
	K = ah
	goto e
an:
	bc = a9
	goto ao
ap:
	ai = au
	be = K
	goto aq
ar:
	bf = cA
	goto as
at:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 8) != 0 {
		goto aQ
	}
	av = ai
aR:
	cG = m.G1
	if cG == 0 {
		ak = av
		goto ax
	}
	aj = av
	goto au
aQ:
	m.StepsLeft = e - 1
	cE = Fn2518(m, d, 5, k, O, 0)
	a = m.M
	e = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = c
		n = J
		o = ai
		p = O
		q = k
		r = d
		s = K
		t = 8
		goto a
	}
	av = cE
	goto aR
av:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aj + 1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	P = cI + aj*20
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(P))) = 5
	bh = P
	goto aw
ay:
	Y = int32(1) << (uint(k) % 32)
	cK = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = int32(int64(Y) | int64(cK))
	if J != 0 {
		A = J
		B = ak
		C = Y
		D = k
		E = d
		F = K
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+k<<4)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+9)))
	if cO == 0 {
		A = J
		B = ak
		C = Y
		D = k
		E = d
		F = K
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = int32(int64(Y) | int64(cP))
	bi = Y
	goto az
aA:
	if g == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = cR
	goto aB
aC:
	m.StepsLeft = e - 1
	Fn2276(m, aw, g)
	a = m.M
	e = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = aw
		n = A
		o = B
		p = C
		q = D
		r = E
		s = F
		t = 9
		goto a
	}
	goto c
aD:
	m.G0 = b + 144
	goto aE
}
func Fn3064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, co, cp, cq, cr, cs, i, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, e, S, bf, aF, X, ai, Y, bg, aj, bh, f, cE, cF, cG int32
	var cH, cI, cJ, cK, k, cL, cM, bi, bj, cN, ak, l, Z, cO, bk, cP int32
	var aG, al, aH, bl, bm, aI, cQ, bn, bo, bp, bq, br, bs, bt, bu, cR int32
	var cS, aa, n, o, aJ, r, s, cT, bv, bw, cU, cV, c, cW, cX, O int32
	var cY, cZ, bx, c0, c1, c2, c3, c4, c5, c6, c7, am, c8, by, an, c9 int32
	var bz, ao, da, aK, bA, bB, bC, bD, db, bE, bF, bG, ap, aq, D, p int32
	var dc, dd, de, d, df, bH, aL, dg, bI, bJ, bK, aM, aN, T, dh, di int32
	var dj, U, dk, bL, ab, dl, bM, dm, dn, do, dp, dq, ar, dr, ds, dt int32
	var du, aO, aP, ac, bN, dv, dw, dx, dy, dz, dA, dB, bO, dC, dD, aQ int32
	var aR, dE, bP, dF, dG, bQ, dH, dI, dJ, dK, dL, dM, dN, as, dO, dP int32
	var dQ, bR, dR, V, dS, ad, dT, aS, dU, dV, at, aT, aU, dW, bS, ae int32
	var bT, bU, aV, bV, dX, dY, bW, bX, g, au, Q, dZ, d0, av, d1, aw int32
	var d2, bY, ax, d3, aW, W, bZ, b0, b1, b2, aX, b3, b4, b5, aY, b6 int32
	var b7, d4, af, aZ, b8, a0, ay, d5, d6, d7, az, d8, b9, a1, ca, d9 int32
	var cb, R, aA, ea, a2, cc, a3, cd, eb, ce, a4, cf, cg, ch, ci, a5 int32
	var aB, ag, ec, aC, cj, ck, cl, cm, cn, a6, a7, a8, a9, ed, ee, aD int32
	var ef, eg, eh, ba, ei, ej, ek, el, E, F, G, H, I, J, K, L int32
	var em, en, eo, t, u, v, w, x, y, z, A, B, ep, eq, er, es int32
	var et, eu, j, ev, ew, ex int32
	var ey, h, P, bb, ah, bc, bd, aE, be, N, C int64
	q = 0
	co = m.G1
	if co == 2 {
		goto h
	}
	e = l0
	S = l1
	bf = q
	aF = q
	X = q
	ai = q
	Y = q
	bg = q
	aj = q
	h = 0
	bh = q
	f = q
i:
	cE = m.G1
	if cE == 2 {
		goto j
	}
	k = q
k:
	cL = m.G1
	if cL == 0 {
		goto l
	}
	ak = bf
	l = bg
	Z = bh
m:
	cO = m.G1
	if cO == 0 {
		goto n
	}
	aa = ak
	n = aF
	o = X
	aJ = ai
	r = Y
	s = aj
o:
	cT = m.G1
	bv = 0
	if base.B2i32(cT == bv)|base.B2i32(k == bv) != 0 {
		goto p
	}
	c = aJ
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	O = aa
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
u:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
w:
	c1 = m.G1
	if c1 == 0 {
		E = e
		F = O
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	c4 = m.G1
	if c4 == 0 {
		E = e
		F = O
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
A:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	am = O
C:
	c8 = m.G1
	if c8 == 0 {
		goto D
	}
	ap = am
	aq = n
	D = r
	p = s
E:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(k == 4) != 0 {
		goto F
	}
	d = o
G:
	df = m.G1
	if df == 0 {
		goto H
	}
	aM = e
	aN = ap
	T = aq
	P = h
I:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 5) != 0 {
		goto J
	}
	U = aN
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	ab = aM
M:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(k == 6) != 0 {
		goto N
	}
	V = U
O:
	dS = m.G1
	if dS == 0 {
		goto P
	}
	at = ab
	aT = V
	aU = T
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bS = at
S:
	ae = bS
	bT = aT
	bU = aU
	aV = D
	bb = P
	bV = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto U
	}
	g = bT
	au = bU
	Q = bV
V:
	dZ = m.G1
	if dZ == 0 {
		goto W
	}
	a0 = au
	ay = aV
	ah = bb
X:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(k == 7) != 0 {
		goto Y
	}
	az = a0
Z:
	d8 = m.G1
	if az != 0 {
		goto aa
	}
	b9 = 1
ab:
	if b9 == 0 {
		R = az
		aA = ay
		bd = ah
		goto ac
	}
	a1 = az
	ca = ay
	bc = ah
ad:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	R = a1
	aA = ca
	bd = bc
ac:
	ea = m.G1
	if ea == 0 {
		goto af
	}
	cg = g
	ch = R
	ci = aA
ag:
	a5 = cg
	aB = ch
	ag = ci
	aE = bd
e:
	ec = m.G1
	if ec == 0 {
		goto ah
	}
	cl = ae
	cm = a5
ai:
	cn = cl
	a6 = cm
	a7 = aB
	a8 = ag
	be = aE
	a9 = Q
aj:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	aD = cn
al:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(k == 8) != 0 {
		goto am
	}
	ba = aD
an:
	ei = m.G1
	if ei == 0 {
		goto ao
	}
ap:
	E = ba
	F = a6
	G = a7
	H = d
	I = c
	J = a8
	K = p
	N = be
	L = a9
b:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(k == 9) != 0 {
		goto aq
	}
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
h:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 52
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ey = *(*int64)(unsafe.Add(a, uint32(i)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = ct
	S = cD
	bf = cu
	aF = cv
	X = cw
	ai = cx
	Y = cy
	bg = cz
	aj = cA
	h = ey
	bh = cB
	f = cC
	goto i
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = B
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = A
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 52
	m.StepsLeft = b
	return
j:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	k = cK
	goto k
l:
	cM = m.G0
	bi = cM - 16
	m.G0 = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+83)))
	ak = cN
	l = bj
	Z = bi
	goto m
n:
	if ak != 0 {
		E = e
		F = ak
		G = aF
		H = X
		I = ai
		J = Y
		K = aj
		N = h
		L = f
		goto b
	}
	bk = S + 52
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+23)))
	if cP&1 != 0 {
		goto au
	}
	bq = bk
	br = X
	bs = ai
	bt = Y
	bu = aj
av:
	cR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bq)))
	aa = cS
	n = cR
	o = br
	aJ = bs
	r = bt
	s = bu
	goto o
au:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	if al == 0 {
		goto aw
	}
	aH = aG + 12
	bl = -1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = bl + 1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	cQ = base.B2i32(aI != al)
	if aI != al {
		aH = aH + 16
		bl = bm
		goto ax
	}
	bn = bm
	bo = cQ
	bp = aI
ay:
	bq = aG + bn<<4
	br = bo
	bs = aG
	bt = bp
	bu = al
	goto av
aw:
	bn = -32768
	bo = X
	bp = Y
	goto ay
p:
	bw = 0
	m.StepsLeft = b - 1
	cU = Fn2498(m, e, bw, n, aa)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		t = e
		u = aa
		v = n
		w = o
		x = aJ
		y = r
		z = s
		C = h
		A = f
		B = bw
		goto a
	}
	c = cU
	goto q
r:
	if c == 0 {
		E = e
		F = aa
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	O = cX - 1
	goto s
t:
	switch O {
	case 0:
	case 1:
		goto x
	default:
		goto A
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn2347(m, e, 25290328, 0)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c0 = m.G1
	if c0 == bx {
		t = e
		u = O
		v = n
		w = o
		x = c
		y = r
		z = s
		C = h
		A = f
		B = bx
		goto a
	}
	goto w
y:
	m.StepsLeft = b - 1
	Fn2347(m, e, 25172543, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		t = e
		u = O
		v = n
		w = o
		x = c
		y = r
		z = s
		C = h
		A = f
		B = 2
		goto a
	}
	goto z
B:
	m.StepsLeft = b - 1
	c6 = Fn3285(m, e, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		t = e
		u = O
		v = n
		w = o
		x = c
		y = r
		z = s
		C = h
		A = f
		B = 3
		goto a
	}
	am = c6
	goto C
D:
	if am != 0 {
		E = e
		F = am
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if by != 0 {
		goto az
	}
	an = e
aA:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+27)))
	bz = c9 | 2
	*(*uint16)(unsafe.Add(a, uint32(an)+27)) = uint16(bz)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ao == 0 {
		goto aB
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aK = da + 12
	bA = -1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = bA + 1
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	bD = aK + 16
	db = base.B2i32(bC != ao)
	if bC != ao {
		aK = bD
		bA = bB
		goto aC
	}
	bE = bD
	bF = db
	bG = bB
aD:
	ap = bE
	aq = bF
	D = ao
	p = bG
	goto E
az:
	an = by
	goto aA
aB:
	bE = an
	bF = bz
	bG = -32768
	goto aD
F:
	m.StepsLeft = b - 1
	dd = Fn2303(m, l, 80)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		t = e
		u = ap
		v = aq
		w = o
		x = c
		y = D
		z = p
		C = h
		A = f
		B = 4
		goto a
	}
	d = dd
	goto G
H:
	if d == 0 {
		E = e
		F = ap
		G = aq
		H = d
		I = c
		J = D
		K = p
		N = h
		L = f
		goto b
	}
	base.MemoryFill(m, d, int32(0), int32(80))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = d
	aL = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(aL)
	dg = base.I32_div_s(aL-bH, int32(8))
	bI = 96
	bJ = dg * bI
	bK = bJ + bI
	aM = bJ
	aN = aL
	T = bK
	P = base.I64_extend_i32_u(bK)
	goto I
J:
	m.StepsLeft = b - 1
	di = Fn2303(m, l, P)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		t = aM
		u = aN
		v = T
		w = d
		x = c
		y = D
		z = p
		C = P
		A = f
		B = 5
		goto a
	}
	U = di
	goto K
L:
	if U == 0 {
		goto f
	}
	if T == 0 {
		goto f
	}
	base.MemoryFill(m, U, int32(0), T)
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	ab = bL
	goto M
N:
	bM = 0
	dm = m.G1
	if dm == 2 {
		goto aE
	}
	aO = l
	aP = 25200939
	ac = Z
	bN = bM
aF:
	dv = m.G1
	if dv == 2 {
		goto aG
	}
	bO = bM
aH:
	dC = m.G1
	if dC == 0 {
		goto aI
	}
	aR = bN
aJ:
	dE = m.G1
	bP = 0
	if base.B2i32(dE == bP)|base.B2i32(bO == bP) != 0 {
		goto aK
	}
	bQ = ac
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		t = ab
		u = U
		v = T
		w = d
		x = c
		y = D
		z = p
		C = P
		A = f
		B = 6
		goto a
	}
	V = bR
	goto O
aE:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	du = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aO = dr
	aP = ds
	ac = dt
	bN = du
	goto aF
aN:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aO
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aR
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bR = 0
	goto g
aG:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bO = dB
	goto aH
aI:
	dD = m.G0
	aQ = dD - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ac
	aR = aQ
	goto aJ
aK:
	m.StepsLeft = b - 1
	dF = Fn2365(m, aO, aP, ac)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aN
	}
	bQ = dF
	goto aL
aM:
	m.G0 = aR + 16
	bR = bQ
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == 0 {
		E = ab
		F = V
		G = ad
		H = d
		I = c
		J = D
		K = p
		N = P
		L = f
		goto b
	}
	if V == 0 {
		E = ab
		F = V
		G = ad
		H = d
		I = c
		J = D
		K = p
		N = P
		L = f
		goto b
	}
	dT = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	aS = dT * 12
	if aS != 0 {
		goto aO
	}
aP:
	dV = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	at = base.B2i32(dV <= 0)
	aT = aS
	aU = ad
	goto Q
aO:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, ad, dU, aS)
	goto aP
R:
	if at != 0 {
		cn = at
		a6 = aT
		a7 = aU
		a8 = D
		be = P
		a9 = f
		goto aj
	}
	bS = 0
	goto S
U:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = dY + ae*12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	g = bX
	au = base.B2i32(bX == 0)
	Q = bW
	goto V
W:
	if au != 0 {
		a1 = au
		ca = aV
		bc = bb
		goto ad
	}
	if g&3 == 0 {
		W = g
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d0 == 0 {
		goto aQ
	}
	av = g + 1
	if av&3 == 0 {
		W = av
		goto c
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if d1 == 0 {
		af = av
		goto d
	}
	aw = g + 2
	if aw&3 == 0 {
		W = aw
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if d2 == 0 {
		af = aw
		goto d
	}
	bY = 3
	ax = g + bY
	if ax&bY == 0 {
		W = ax
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if d3 == 0 {
		af = ax
		goto d
	}
	aW = g + 4
	if aW&3 != 0 {
		af = aW
		goto d
	}
	W = aW
c:
	bZ = W - 5
	b0 = W - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 4
	b2 = bZ + b1
	aX = b0 + b1
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	b4 = -2139062144
	if (16843008-b3|b3)&b4 == b4 {
		bZ = b2
		b0 = aX
		goto aR
	}
	b5 = b2
	aY = aX
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = 1
	b7 = b5 + b6
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if d4 != 0 {
		b5 = b7
		aY = aY + b6
		goto aS
	}
	af = b7
d:
	aZ = af - g
aT:
	b8 = aZ + 1
	a0 = aZ
	ay = b8
	ah = base.I64_extend_i32_u(b8)
	goto X
aQ:
	aZ = 0
	goto aT
Y:
	m.StepsLeft = b - 1
	d6 = Fn2303(m, l, ah)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		t = ae
		u = g
		v = a0
		w = d
		x = c
		y = ay
		z = p
		C = ah
		A = Q
		B = 7
		goto a
	}
	az = d6
	goto Z
aa:
	b9 = d8
	goto ab
ae:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	a5 = g
	aB = a1
	ag = cb
	aE = bc
	goto e
af:
	if aA != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a2 == 0 {
		goto aW
	}
	cc = a2
	a3 = R + 1
	cd = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cc&255)+uint32(_consts[42]))))
	ce = cd + eb
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cf = a3 + 1
	if a4 != 0 {
		cc = a4
		a3 = cf
		cd = ce
		goto aX
	}
	cg = a4
	ch = cf
	ci = ce
	goto ag
aU:
	base.MemoryCopy(m, R, g, aA)
	goto aV
aW:
	a5 = a2
	aB = R
	ag = 0
	aE = bd
	goto e
ah:
	*(*uint8)(unsafe.Add(a, uint32(Q)+7)) = uint8(ag)
	aC = ae + 1
	cj = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	ck = base.B2i32(aC < cj)
	if aC < cj {
		ae = aC
		bT = ck
		bU = aB
		aV = ag
		bb = aE
		bV = Q
		goto T
	}
	cl = aC
	cm = ck
	goto ai
ak:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aD = ee
	goto al
am:
	m.StepsLeft = b - 1
	eg = Fn3132(m, l, aD, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		t = aD
		u = a6
		v = a7
		w = d
		x = c
		y = a8
		z = p
		C = be
		A = a9
		B = 8
		goto a
	}
	ba = eg
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ba
	ej = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+p<<4)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = el
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2867(m, l, S)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		C = N
		A = L
		B = 9
		goto a
	}
	goto ar
as:
	m.G0 = Z + 16
	goto at
}
func Fn3129(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bM, bN, bO, bP, bQ, f, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, c, k, aI, aJ, aK, aL, R, aM, aN, aO, aP, b2, b3, b4 int32
	var b5, b6, b7, b8, l, b9, ca, aQ, aR, aS, cb, aj, aT, aU, cc, aV int32
	var B, S, aW, ak, aX, aY, aZ, a0, al, a1, cd, ce, a2, a3, am, a4 int32
	var a5, a6, a7, a8, a9, C, cf, cg, an, ao, T, ap, aq, ba, ch, bb int32
	var ar, as, bc, at, au, av, aw, bd, U, H, V, h, W, X, p, D int32
	var I, ci, be, cj, ck, cl, cm, ax, n, o, Y, cn, co, cp, bf, Z int32
	var J, K, cq, bg, cr, cs, ay, ct, az, cu, bh, aA, aa, ab, cv, bi int32
	var bj, ac, cw, cx, bk, cy, aB, cz, bl, E, F, q, i, j, cA, cB int32
	var L, cC, bm, cD, bn, bo, aC, cE, cF, cG, ad, cH, cI, bp, bq, d int32
	var cJ, br, cK, bs, cL, ae, aD, cM, cN, cO, cP, cQ, cR, cS, aE, cT int32
	var bt, N, r, s, O, cU, bu, cV, bv, cW, cX, aF, cY, bw, cZ, bx int32
	var by, G, bz, bA, bB, bC, c0, c1, bD, c2, P, af, ag, c3, bE, c4 int32
	var bF, c5, c6, aG, c7, ah, c8, bG, Q, bH, bI, bJ, ai, bK, c9, da int32
	var db, dc, dd, bL, aH, de, df, dg, t, u, v, w, x, y, z, A int32
	var dh, di, dj, dk, dl, dm, g, dn, do, dp int32
	e = 0
	bM = m.G1
	if bM == 2 {
		goto f
	}
	c = l0
	k = l1
	aI = e
	aJ = e
	aK = e
	aL = e
	R = e
	aM = e
	aN = e
	aO = e
	aP = e
g:
	b2 = m.G1
	if b2 == 2 {
		goto h
	}
	l = e
i:
	b9 = m.G1
	if b9 == 0 {
		goto j
	}
	U = aI
	H = aJ
	V = aK
	h = aL
	W = R
	X = aM
	p = aN
	D = aO
	I = aP
k:
	ci = m.G1
	if ci == 0 {
		goto l
	}
	ax = U
	n = V
	o = W
	Y = X
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	Z = ax
	J = Y
	K = I
o:
	cq = m.G1
	bg = 0
	if base.B2i32(cq == bg)|base.B2i32(l == bg) != 0 {
		goto p
	}
	ay = Z
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	bh = ay
s:
	aA = bh
	aa = J
	ab = K
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	ac = aA
v:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	aB = ac
x:
	cz = m.G1
	if aB != 0 {
		goto y
	}
	bl = 1
z:
	if bl == 0 {
		goto b
	}
	E = aB
	F = n
	q = o
	i = aa
	j = ab
c:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	L = H
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	aC = E
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	ad = L
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	bp = aC
H:
	bq = bp
	d = ad
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	ae = bq
	aD = F
K:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
M:
	cO = m.G1
	if cO == 0 {
		goto N
	}
	N = c
	r = ae
	s = aD
	O = q
O:
	cU = m.G1
	if N != 0 {
		goto P
	}
	bu = 1
Q:
	if bu != 0 {
		goto R
	}
	bw = N
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bz = bw
	bA = r
U:
	bB = bz
	bC = bA
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	P = bB
	af = bC
	ag = O
X:
	c3 = m.G1
	if P != 0 {
		goto Y
	}
	bE = 1
Z:
	if bE != 0 {
		goto aa
	}
	ah = af
ab:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	bH = P
	bI = s
ad:
	bJ = bH
	ai = ah
	bK = bI
ae:
	c9 = m.G1
	if c9 == 0 {
		goto af
	}
	aH = bJ
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
b:
	dg = m.G1
	if dg == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 44
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bR
	k = b1
	aI = bS
	aJ = bT
	aK = bU
	aL = bV
	R = bW
	aM = bX
	aN = bY
	aO = bZ
	aP = b0
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = A
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = z
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 44
	m.StepsLeft = b
	return
h:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l = b8
	goto i
j:
	ca = m.G0
	aQ = ca - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aS == 0 {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aj = cb + 12
	aT = -1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT + 1
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cc != aS {
		aj = aj + 16
		aT = aU
		goto al
	}
	aV = aU
am:
	B = *(*int32)(unsafe.Add(a, uint32(k)+28))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aW == 0 {
		goto an
	}
	ak = S + 1
	aX = aW
	aY = e
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = (aY + aX&223) * -1640531535
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a0 != 0 {
		ak = ak + 1
		aX = a0
		aY = aZ
		goto ao
	}
	al = aZ
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a1 != 0 {
		goto aq
	}
	a3 = B + 12
	am = B + 16
ar:
	a4 = 28485252
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a5 == 0 {
		at = a4
		au = B
		av = R
		aw = am
		goto d
	}
	a6 = B
	a7 = R
	a8 = am
	a9 = a5
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if al != cf {
		ar = a6
		as = a7
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	an = S
	ao = cg
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if T == ap {
		goto au
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[42]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[42]))))
	ch = base.B2i32(aq != ba)
	if aq != ba {
		ar = ch
		as = aq
		goto e
	}
av:
	bb = 1
	an = an + bb
	ao = ao + bb
	goto at
ak:
	aV = -32768
	goto am
an:
	al = e
	goto ap
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ce = base.I32_rem_u_s(al, cd)
	a2 = a1 + ce<<3
	a3 = a2
	am = a2 + 4
	goto ar
d:
	bd = *(*int32)(unsafe.Add(a, uint32(at)+8))
	U = base.B2i32(bd == 0)
	H = bd
	V = au
	h = aV
	W = av
	X = aw
	p = aR
	D = aQ
	I = S
	goto k
aw:
	at = a4
	au = ar
	av = as
	aw = C
	goto d
e:
	bc = a9 - 1
	if bc != 0 {
		a6 = ar
		a7 = as
		a8 = C
		a9 = bc
		goto as
	}
	goto aw
au:
	if T != 0 {
		goto av
	}
	at = C
	au = T
	av = ap
	aw = C
	goto d
l:
	if U != 0 {
		E = U
		F = V
		q = W
		i = X
		j = I
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)+388))
	cj = base.B2i32(be == 0)
	if be == 0 {
		E = cj
		F = V
		q = W
		i = X
		j = I
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+h<<4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+201)))
	ax = p
	n = base.B2i32(h == 1)
	o = cl
	Y = cm
	goto m
n:
	if Y != 0 {
		aA = ax
		aa = Y
		ab = I
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if n != 0 {
		goto ax
	}
	bf = 16
ay:
	Z = bf
	J = co
	K = cp
	goto o
ax:
	bf = 14
	goto ay
p:
	m.StepsLeft = b - 1
	cr = Fn3084(m, c, Z, J, K, o)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = c
		u = Z
		v = H
		w = n
		x = o
		y = J
		z = K
		A = 0
		goto a
	}
	ay = cr
	goto q
r:
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(az)+388))
	if cu == 0 {
		E = az
		F = n
		q = o
		i = J
		j = K
		goto c
	}
	bh = az
	goto s
u:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+201)))
	if bi != 0 {
		E = bi
		F = n
		q = o
		i = aa
		j = ab
		goto c
	}
	if n != 0 {
		goto az
	}
	bj = 25215385
aA:
	ac = bj
	goto v
az:
	bj = 25215366
	goto aA
w:
	m.StepsLeft = b - 1
	cx = Fn3084(m, c, 9, ac, 0, o)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cy = m.G1
	if cy == bk {
		t = c
		u = ac
		v = H
		w = n
		x = o
		y = aa
		z = ab
		A = bk
		goto a
	}
	aB = cx
	goto x
y:
	bl = cz
	goto z
A:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = cB
	goto B
C:
	if L != 0 {
		bq = E
		d = L
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bm == 0 {
		goto aB
	}
	bo = bm
aC:
	aC = bo
	goto D
aB:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bn = cD | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bn)
	bo = bn
	goto aC
E:
	m.StepsLeft = b - 1
	cF = Fn2503(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		t = c
		u = aC
		v = L
		w = F
		x = q
		y = i
		z = j
		A = 2
		goto a
	}
	ad = cF
	goto F
G:
	cI = base.B2i32(ad == 0)
	if ad == 0 {
		goto b
	}
	bp = cI
	goto H
J:
	br = h << 4
	cK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br+cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	ae = br
	aD = bs
	goto K
L:
	m.StepsLeft = b - 1
	Fn3103(m, c, 25368855, D)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		t = c
		u = ae
		v = d
		w = aD
		x = q
		y = i
		z = j
		A = 3
		goto a
	}
	goto M
N:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+ae)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	N = base.B2i32(bt < cT)
	r = aE
	s = cS + 1
	O = bt
	goto O
P:
	bu = cU
	goto Q
R:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 4) != 0 {
		goto aD
	}
	aF = N
aE:
	cY = m.G1
	if cY == 0 {
		bB = aF
		bC = r
		goto V
	}
	bw = aF
	goto S
aD:
	bv = 1
	m.StepsLeft = b - 1
	cW = Fn2518(m, r, 101, h, bv, s)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == bv {
		t = N
		u = r
		v = d
		w = s
		x = O
		y = i
		z = j
		A = 4
		goto a
	}
	aF = cW
	goto aE
T:
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = O + bx
	by = *(*int32)(unsafe.Add(a, uint32(r)+104))
	G = by + O*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G))) = 101
	bz = by
	bA = G
	goto U
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	P = base.B2i32(bD < c2)
	af = bD
	ag = c1
	goto X
Y:
	bE = c3
	goto Z
aa:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 5) != 0 {
		goto aF
	}
	aG = af
aG:
	c7 = m.G1
	if c7 == 0 {
		bJ = P
		ai = aG
		bK = s
		goto ae
	}
	ah = aG
	goto ab
aF:
	bF = 0
	m.StepsLeft = b - 1
	c5 = Fn2518(m, d, 158, h, bF, bF)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		t = P
		u = af
		v = d
		w = s
		x = ag
		y = i
		z = j
		A = 5
		goto a
	}
	aG = c5
	goto aG
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ah + 1
	bG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	Q = bG + ah*20
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q))) = 158
	bH = bG
	bI = Q
	goto ad
af:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+83)))
	if db != 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ai < 0 {
		goto aH
	}
	bL = ai
aI:
	aH = dc + bL*20
	goto ag
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bL = dd - 1
	goto aI
ah:
	m.StepsLeft = b - 1
	Fn2506(m, d, aH, ag, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		t = aH
		u = ai
		v = d
		w = bK
		x = ag
		y = i
		z = j
		A = 6
		goto a
	}
	goto b
ai:
	m.G0 = D + 16
	goto aj
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var c, e, D, ab, at, ac, ad, w, x, bA, bB, bC, bD, bE, bF, bG int32
	var i, bH, bI, E, bJ, au, bK, av, aw, ae, bL, ax, bM, bN, ay, az int32
	var b, bO, aA, bP, aB, aC, bQ, aD, aE, bR, L, F, f, bS, aF, bT int32
	var aG, bU, aH, bV, af, bW, N, bX, aI, G, aJ, aK, aL, aM, O, bY int32
	var P, bZ, aN, b0, aO, aP, b1, aQ, l, b2, aR, b3, b4, aS, b5, ag int32
	var b6, y, n, H, b7, aT, b8, b9, ca, ah, cb, ai, cc, aU, z, aV int32
	var aW, aX, aY, Q, cd, R, ce, aZ, a0, cf, a1, a2, a3, S, cg, aj int32
	var ch, T, A, I, ci, a4, cj, ck, cl, ak, cm, U, cn, a5, B, a6 int32
	var a7, a8, V, W, X, Y, co, al, a9, cp, cq, C, J, K, Z, cr int32
	var ba, cs, ct, cu, am, cv, an, cw, cx, j, ao, bb, ap, bc, cy, cz int32
	var bd, cA, cB, be, aq, cC, bf, bg, cD, bh, aa, bi, bj, cE, bk, cF int32
	var cG, cH, cI, cJ, ar, cK, cL, cM, cN, cO, bl, cP, cQ, as, cR, o int32
	var p, q, r, s, t, u, v, cS, cT, cU, cV, cW, cX, h, cY, cZ int32
	var c0 int32
	_ = cF
	k = 0
	bm = m.G1
	if bm == 2 {
		goto e
	}
	c = l0
	e = l1
	D = l2
	ab = k
	at = k
	ac = k
	ad = k
	w = k
	x = k
f:
	bA = m.G1
	if bA == 2 {
		goto g
	}
	i = k
h:
	bH = m.G1
	if bH == 0 {
		goto i
	}
	E = at
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	ae = ab
l:
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(i == ax) != 0 {
		goto m
	}
	ay = E
n:
	az = ae
	b = ay
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	L = az
	F = ac
	f = ad
q:
	bS = m.G1
	if F != 0 {
		goto r
	}
	aF = 1
s:
	if aF != 0 {
		goto t
	}
	N = L
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	aK = N
	aL = F
w:
	aM = aK
	O = aL
x:
	bY = m.G1
	if bY != 0 {
		goto y
	}
	P = base.B2i32(uint32(D) < 3)
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	l = P
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	aS = O
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	y = aS
	n = w
	H = x
F:
	b7 = m.G1
	if H != 0 {
		goto G
	}
	aT = 1
H:
	if aT != 0 {
		goto I
	}
	ai = l
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	aV = y
	aW = H
L:
	aX = ai
	aY = aV
	Q = aW
M:
	cd = m.G1
	if cd == 0 {
		goto N
	}
	a1 = aX
	a2 = aY
	a3 = n
	S = Q
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	T = a1
	A = a2
	I = a3
Q:
	ci = m.G1
	if I != 0 {
		goto R
	}
	a4 = 1
S:
	if a4 != 0 {
		goto T
	}
	U = T
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	a7 = U
	a8 = I
W:
	V = a7
	W = A
	X = a8
	Y = S
b:
	co = m.G1
	if co == 0 {
		goto X
	}
	C = V
	J = W
	K = X
	Z = Y
Y:
	cr = m.G1
	if Z != 0 {
		goto Z
	}
	ba = 1
aa:
	if ba != 0 {
		goto ab
	}
	an = e
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	bb = C
ae:
	ap = an
	bc = bb
af:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bd {
		goto ah
	}
ai:
	be = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if be != 0 {
		goto aj
	}
	aq = c
ak:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+27)))
	bf = cC | 2
	*(*uint16)(unsafe.Add(a, uint32(aq)+27)) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = bf
	aa = bg
	bi = base.B2i32(bg < cD)
al:
	if bi != 0 {
		goto am
	}
	bj = 1
an:
	if bj != 0 {
		goto ao
	}
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
c:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
as:
	m.StepsLeft = d
	return
e:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 36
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
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = br
	e = bz
	D = bs
	ab = bt
	at = bu
	ac = bv
	ad = bw
	w = bx
	x = by
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = v
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 36
	m.StepsLeft = d
	return
g:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	i = bG
	goto h
i:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = bI
	goto j
k:
	if E != 0 {
		az = ab
		b = E
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if au == 0 {
		goto at
	}
	aw = au
au:
	ae = aw
	goto l
at:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	av = bK | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(av)
	aw = av
	goto au
m:
	m.StepsLeft = d - 1
	bM = Fn2503(m, c)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = e
		p = ae
		q = E
		r = ac
		s = ad
		t = w
		u = x
		v = 0
		goto a
	}
	ay = bM
	goto n
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aA == 0 {
		goto av
	}
	aC = aA - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aC)
	bQ = *(*int32)(unsafe.Add(a, uint32(aC&255<<2+c)+132))
	aD = bQ
aw:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	L = aE
	F = base.B2i32(aE < bR)
	f = aD
	goto q
av:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = bP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	aD = aB
	goto aw
r:
	aF = bS
	goto s
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto ax
	}
	af = L
ay:
	bW = m.G1
	if bW == 0 {
		aM = af
		O = F
		goto x
	}
	N = af
	goto u
ax:
	aG = 0
	m.StepsLeft = d - 1
	bU = Fn2518(m, b, 72, aG, f, aG)
	a = m.M
	d = m.StepsLeft
	aH = 1
	bV = m.G1
	if bV == aH {
		o = e
		p = L
		q = b
		r = F
		s = f
		t = w
		u = x
		v = aH
		goto a
	}
	af = bU
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = aI + N*20
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(G))) = 72
	aK = G
	aL = aI
	goto w
y:
	P = aM
	goto z
A:
	if P != 0 {
		a1 = P
		a2 = O
		a3 = w
		S = x
		goto O
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aN == 0 {
		goto az
	}
	aP = aN - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aP)
	b1 = *(*int32)(unsafe.Add(a, uint32(aP&255<<2+c)+132))
	aQ = b1
aA:
	l = aQ
	goto B
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aO
	aQ = aO
	goto aA
C:
	aR = 0
	m.StepsLeft = d - 1
	b3 = Fn3081(m, b, 118, aR, l, aR, 25404709, -1)
	a = m.M
	d = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = e
		p = l
		q = b
		r = O
		s = f
		t = w
		u = x
		v = 2
		goto a
	}
	aS = b3
	goto D
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y = ag
	n = ag + 2
	H = base.B2i32(ag < b6)
	goto F
G:
	aT = b7
	goto H
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto aB
	}
	ah = l
aC:
	cb = m.G1
	if cb == 0 {
		aX = ah
		aY = y
		Q = H
		goto M
	}
	ai = ah
	goto J
aB:
	m.StepsLeft = d - 1
	b9 = Fn2518(m, b, 58, l, n, e)
	a = m.M
	d = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = e
		p = l
		q = b
		r = y
		s = f
		t = n
		u = H
		v = 3
		goto a
	}
	ah = b9
	goto aC
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = aU + y*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(z))) = 58
	aV = z
	aW = aU
	goto L
N:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ce = base.B2i32(R <= 0)
	if R <= 0 {
		V = R
		W = ce
		X = n
		Y = Q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = aZ + R*20 - 18
	cf = 83
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(cf)
	V = a0
	W = aZ
	X = n
	Y = Q
	goto b
P:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = aj
	A = aj + 2
	I = base.B2i32(aj < ch)
	goto Q
R:
	a4 = ci
	goto S
T:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto aD
	}
	ak = T
aE:
	cm = m.G1
	if cm == 0 {
		V = ak
		W = A
		X = I
		Y = S
		goto b
	}
	U = ak
	goto U
aD:
	m.StepsLeft = d - 1
	ck = Fn2518(m, b, 13, e, A, 0)
	a = m.M
	d = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = e
		p = T
		q = b
		r = A
		s = f
		t = I
		u = S
		v = 4
		goto a
	}
	ak = ck
	goto aE
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = a5 + U*20
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B))) = 13
	a7 = B
	a8 = a5
	goto W
X:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = 2
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cq = *(*int32)(unsafe.Add(a, uint32(D<<(uint(a9)%32))+uint32(_consts[43])))
	C = al
	J = al + a9
	K = cq
	Z = base.B2i32(al < cp)
	goto Y
Z:
	ba = cr
	goto aa
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 5) != 0 {
		goto aF
	}
	am = e
aG:
	cv = m.G1
	if cv == 0 {
		ap = am
		bc = C
		goto af
	}
	an = am
	goto ac
aF:
	m.StepsLeft = d - 1
	ct = Fn2518(m, b, K, f, J, e)
	a = m.M
	d = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		o = e
		p = C
		q = b
		r = J
		s = f
		t = K
		u = Z
		v = 5
		goto a
	}
	am = ct
	goto aG
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = cx + C*20
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ao)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ao)
	bb = j
	goto ae
ag:
	bh = ap
	aa = bc
	bi = ap
	goto al
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cB = 67
	*(*uint16)(unsafe.Add(a, uint32(cA+bd*20-18))) = uint16(cB)
	goto ai
aj:
	aq = be
	goto ak
am:
	bj = cy
	goto an
ao:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 6) != 0 {
		goto aH
	}
aI:
	cH = m.G1
	if cH == 0 {
		goto c
	}
	goto ap
aH:
	bk = 1
	m.StepsLeft = d - 1
	cF = Fn2518(m, b, 71, bk, 2, 0)
	a = m.M
	d = m.StepsLeft
	cG = m.G1
	if cG == bk {
		o = bh
		p = aa
		q = b
		r = J
		s = f
		t = K
		u = Z
		v = 6
		goto a
	}
	goto aI
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = cJ + aa*20
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967367
	goto c
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+83)))
	if cM == 0 {
		goto aJ
	}
aK:
	if f == 0 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(as) {
		goto d
	}
	cR = as + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(as<<2+c)+132)) = f
d:
	goto as
aJ:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = cN + cO*20
	cP = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = cP
	cQ = 255
	*(*uint8)(unsafe.Add(a, uint32(bl-19))) = uint8(cQ)
	goto aK
}
func Fn3444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var q, n, K, j, aK, aL, aM, aN, ak, bN, bO, bP, bQ, bR, bS, bT int32
	var o, bU, aO, al, bV, bW, aP, bX, L, D, k, i, bY, aQ, bZ, aR int32
	var aS, b0, b1, am, b2, an, b3, aT, E, aU, aV, aW, F, S, G, b4 int32
	var b5, ao, b6, b7, aX, aY, b8, aZ, a0, N, f, a1, a2, b9, ca, a3 int32
	var cb, ap, cc, aq, cd, ce, cf, a4, c, cg, a5, ch, a6, ci, T, U int32
	var ar, V, g, cj, as, W, a7, H, a8, a9, ck, X, Y, Z, cl, cm int32
	var cn, at, aa, au, ba, av, bb, bc, co, bd, be, aw, ab, I, ac, cp int32
	var cq, ad, ax, ay, az, bf, aA, bg, aB, aC, aD, bh, bi, bj, bk, bl int32
	var cr, d, ae, O, P, Q, R, cs, ct, cu, cv, cw, cx, cy, J, cz int32
	var bm, cA, cB, cC, cD, cE, af, cF, cG, ag, cH, cI, cJ, aE, cK, cL int32
	var bn, cM, cN, bo, bp, bq, br, aF, cO, cP, ah, cQ, cR, cS, bs, bt int32
	var cT, cU, cV, bu, bv, cW, ai, aG, aH, cX, aj, cY, cZ, c0, bw, c1 int32
	var c2, r, s, t, u, v, w, x, y, z, c3, c4, c5, c6, c7, c8 int32
	var h, c9, da, db int32
	var bx, dc, dd, aI, aJ, de, by, l, p, A, B int64
	_, _ = cL, cM
	C = 0
	bx = 0
	bz = m.G1
	if bz == 2 {
		goto f
	}
	q = l0
	n = l1
	K = l2
	j = l3
	aK = C
	aL = C
	aM = C
	aN = C
	ak = C
	aI = bx
	aJ = bx
g:
	bN = m.G1
	if bN == 2 {
		goto h
	}
	o = C
i:
	bU = m.G1
	if bU == 0 {
		goto j
	}
	L = aK
	D = aL
	k = aM
	i = aN
k:
	bY = m.G1
	if L != 0 {
		goto l
	}
	aQ = 1
m:
	if aQ != 0 {
		goto n
	}
	an = K
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	aV = L
	aW = D
q:
	F = an
	S = aV
	G = aW
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	ao = q
t:
	b6 = m.G1
	b7 = m.G1
	if b7 != 0 {
		goto u
	}
	if ao != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if aX != 0 {
		goto v
	}
	aY = i
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	if b8 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	de = int64(*(*int16)(unsafe.Add(a, uint32(aZ)+34)))
	by = de<<2 + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	N = a0
	f = aZ
	l = by & 4294967292
	p = by
	a1 = base.B2i32(a0 == 0)
x:
	if a1 != 0 {
		goto y
	}
	a2 = 1
z:
	if a2 != 0 {
		goto A
	}
	aq = S
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	a4 = aq
D:
	c = a4
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	d = N
	ae = n
	O = F
	P = j
	Q = G
	R = i
G:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	J = ae
I:
	cz = m.G1
	if J != 0 {
		goto J
	}
	bm = 1
K:
	if bm != 0 {
		goto L
	}
M:
	cD = m.G1
	if cD == 0 {
		goto N
	}
	af = d
O:
	cF = m.G1
	if cF == 0 {
		goto P
	}
	ag = af
Q:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
	aE = ag
S:
	cK = m.G1
	if cK == 0 {
		goto T
	}
	bp = aE
	bq = J
U:
	br = bp
	aF = bq
V:
	cO = m.G1
	if cO == 0 {
		goto W
	}
	ah = br
X:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(o == 5) != 0 {
		goto Y
	}
Z:
	cS = m.G1
	if cS == 0 {
		goto aa
	}
	bs = ah
	bt = aF
ab:
	cT = m.G1
	if cT == 0 {
		goto ac
	}
	ai = bs
	aG = bt
	aH = Q
ad:
	cX = m.G1
	if cX == 0 {
		goto ae
	}
	aj = ai
af:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 6) != 0 {
		goto ag
	}
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	bw = aj
aj:
	c1 = m.G1
	if c1 == 0 {
		goto ak
	}
b:
	m.StepsLeft = b
	return
f:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 52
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
	dc = *(*int64)(unsafe.Add(a, uint32(e)+36))
	dd = *(*int64)(unsafe.Add(a, uint32(e)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = bE
	n = bM
	K = bF
	j = bG
	aK = bH
	aL = bI
	aM = bJ
	aN = bK
	ak = bL
	aI = dc
	aJ = dd
	goto g
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = z
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = B
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 52
	m.StepsLeft = b
	return
h:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	o = bT
	goto i
j:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+48)))
	bW = bV | 1
	*(*uint8)(unsafe.Add(a, uint32(q)+48)) = uint8(bW)
	aP = *(*int32)(unsafe.Add(a, uint32(al)+108))
	bX = *(*int32)(unsafe.Add(a, uint32(al)+112))
	L = base.B2i32(aP < bX)
	D = aP
	k = al
	i = aO
	goto k
l:
	aQ = bY
	goto m
n:
	bZ = m.G1
	aR = 0
	if base.B2i32(bZ == aR)|base.B2i32(o == aR) != 0 {
		goto al
	}
	am = K
am:
	b2 = m.G1
	if b2 == 0 {
		F = am
		S = L
		G = D
		goto r
	}
	an = am
	goto o
al:
	aS = 0
	m.StepsLeft = b - 1
	b0 = Fn2518(m, k, 143, j, aS, K)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = q
		s = n
		t = K
		u = j
		v = L
		w = D
		x = i
		y = ak
		A = aI
		B = aJ
		z = aS
		goto a
	}
	am = b0
	goto am
p:
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = D + 1
	aT = *(*int32)(unsafe.Add(a, uint32(k)+104))
	E = aT + D*20
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E))) = 143
	aV = aT
	aW = E
	goto q
s:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+40)))
	ao = base.B2i32(b5&4128 == 0)
	goto t
u:
	N = ao
	f = ak
	l = aI
	p = aJ
	a1 = F
	goto x
v:
	aY = aX
	goto w
y:
	a2 = b6
	goto z
A:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 1) != 0 {
		goto an
	}
	ap = S
ao:
	cc = m.G1
	if cc == 0 {
		c = ap
		goto E
	}
	aq = ap
	goto B
an:
	m.StepsLeft = b - 1
	ca = Fn2303(m, N, l)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cb = m.G1
	if cb == a3 {
		r = N
		s = n
		t = F
		u = j
		v = S
		w = G
		x = i
		y = f
		A = l
		B = p
		z = a3
		goto a
	}
	ap = ca
	goto ao
C:
	m.StepsLeft = b - 1
	ce = Fn2287(m, l)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = N
		s = n
		t = F
		u = j
		v = aq
		w = G
		x = i
		y = f
		A = l
		B = p
		z = 2
		goto a
	}
	a4 = ce
	goto D
F:
	if c == 0 {
		goto b
	}
	a5 = base.I32_wrap_i64(p)
	if a5 != 0 {
		goto ap
	}
aq:
	ch = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+52)))
	if 2 <= uint32(a6) {
		goto ar
	}
	bh = F
	bi = j
	bj = G
	bk = i
as:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+83)))
	d = bl
	ae = base.B2i32(cr == 0)
	O = bh
	P = bi
	Q = bj
	R = bk
	goto G
ap:
	base.MemoryFill(m, c, int32(0), a5)
	goto aq
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = 0
	U = j
	ar = G
	V = i
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*int16)(unsafe.Add(a, uint32(ci+T<<1))))
	if g < 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cj&32 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto au
	}
	W = 0
	if 4 <= uint32(g) {
		goto av
	}
	au = W
	ba = W
aw:
	av = as + au*12 + 10
	bb = ba
	bc = g & 3
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	bd = 1
	be = bb + int32(uint32(co^-1)>>5)&bd
	aw = bc - bd
	if aw != 0 {
		av = av + 12
		bb = be
		bc = aw
		goto ax
	}
	ab = au
	I = be
	ac = aw
d:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(as+g*12)+10)))
	if cp&32 != 0 {
		goto ay
	}
	ad = I
	ax = ab
	ay = I
	az = ac
e:
	bf = T + 1
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_extend16_s(ad)<<2+4))) = bf
	aA = bf
	bg = ad
	aB = ax
	aC = ay
	aD = az
az:
	if aA != a6-1 {
		T = aA
		U = aB
		ar = aC
		V = aD
		goto at
	}
	bh = bg
	bi = aB
	bj = aC
	bk = aD
	goto as
ay:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+36)))
	ad = cq + (g - I)
	ax = ab
	ay = I
	az = ac
	goto e
c:
	if 0 <= g {
		ad = g
		ax = U
		ay = ar
		az = V
		goto e
	}
	aA = T + 1
	bg = g
	aB = U
	aC = ar
	aD = V
	goto az
au:
	ab = U
	I = 0
	ac = V
	goto d
av:
	a7 = g & 32764
	H = as + 46
	a8 = W
	a9 = W
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(H-36))))
	X = -1
	Y = 5
	Z = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(H-24))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(H-12))))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	at = int32(uint32(ck^X)>>(uint(Y)%32))&Z + a9 + int32(uint32(cl^X)>>(uint(Y)%32))&Z + int32(uint32(cm^X)>>(uint(Y)%32))&Z + int32(uint32(cn^X)>>(uint(Y)%32))&Z
	aa = a8 + 4
	if a7 != aa {
		H = H + 48
		a8 = aa
		a9 = at
		goto aA
	}
	if g&3 == 0 {
		ab = aa
		I = at
		ac = a7
		goto d
	}
	au = aa
	ba = at
	goto aw
H:
	if ae != 0 {
		bs = d
		bt = ae
		goto ab
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ct) <= uint32(c) {
		goto aB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(cu) <= uint32(c) {
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(cw)) {
		cx = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = cx
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
aB:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+552))
	J = base.B2i32(cy == 0)
	goto I
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
J:
	bm = cz
	goto K
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 3) != 0 {
		goto aD
	}
aE:
	cC = m.G1
	if cC == 0 {
		goto aF
	}
	goto M
aD:
	m.StepsLeft = b - 1
	Fn2275(m, d, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		r = d
		s = J
		t = O
		u = P
		v = c
		w = Q
		x = R
		y = f
		A = l
		B = p
		z = 3
		goto a
	}
	goto aE
aF:
	m.StepsLeft = b
	return
N:
	cE = *(*int32)(unsafe.Add(a, _consts[26]))
	af = base.B2i32(cE == 0)
	goto O
P:
	if af != 0 {
		br = af
		aF = J
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, _consts[34]))
	ag = cG
	goto Q
R:
	m.StepsLeft = b - 1
	cI = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		r = ag
		s = J
		t = O
		u = P
		v = c
		w = Q
		x = R
		y = f
		A = l
		B = p
		z = 4
		goto a
	}
	aE = cI
	goto S
T:
	cL = 28484856
	bn = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = bn - aE
	cM = 28484892
	cN = *(*int32)(unsafe.Add(a, _consts[36]))
	bo = cN - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = bo
	bp = bo
	bq = bn
	goto U
W:
	cP = *(*int32)(unsafe.Add(a, _consts[38]))
	ah = cP
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		r = ah
		s = aF
		t = O
		u = P
		v = c
		w = Q
		x = R
		y = f
		A = l
		B = p
		z = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(k)+104))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+108))
	bu = cU + cV*20
	bv = bu - 19
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	ai = bu
	aG = base.B2i32(cW == 0)
	aH = bv
	goto ad
ae:
	if aG != 0 {
		bw = ai
		goto aj
	}
	aj = ai - 20
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2506(m, k, aj, c, -13)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		r = aj
		s = aG
		t = O
		u = P
		v = c
		w = aH
		x = R
		y = f
		A = l
		B = p
		z = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b
	return
ak:
	c2 = 243
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(bw-4))) = c
	goto b
}
func Fn3497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cn, co, cp, cq, cr, d, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, n, U, e, a4, a5, a6, K, a7, a8, a9, cC, cD, cE, cF, cG int32
	var cH, cI, o, cJ, cK, ba, cL, cM, cN, cO, bb, bc, ax, f, q, g int32
	var r, k, cP, cQ, cR, bd, be, bf, bg, ay, az, aA, cS, bh, cT, cU int32
	var cV, cW, cX, bi, cY, cZ, ae, af, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var bj, c8, c9, bk, da, db, dc, dd, de, df, dg, dh, bl, di, dj, dk int32
	var aB, dl, bm, V, i, L, dm, bn, W, ag, dn, do, ah, dp, aC, dq int32
	var dr, bo, ds, s, dt, ai, du, aD, bp, bq, aE, t, N, dv, br, dw int32
	var dx, bs, aF, dy, bt, dz, dA, bu, bv, c, dB, aj, dC, O, dD, aG int32
	var bw, P, bx, dE, by, aH, bz, aI, X, bA, bB, bC, aJ, bD, aK, aL int32
	var aM, aN, aO, dF, ak, aP, aQ, aR, aS, aT, dG, bE, dH, dI, bF, dJ int32
	var Y, Z, bG, al, aU, aa, dK, bH, bI, bJ, aV, bK, bL, bM, bN, bO int32
	var ab, bP, bQ, bR, j, bS, am, dL, bT, dM, aW, an, dN, bU, bV, dO int32
	var bW, bX, bY, bZ, b0, b1, b2, dP, dQ, b3, u, v, ao, ap, aq, Q int32
	var w, R, dR, b4, b5, x, ac, ar, dS, aX, b6, dT, dU, aY, aZ, dV int32
	var b7, dW, dX, b8, y, as, dY, a0, b9, ca, at, S, au, dZ, d0, d1 int32
	var d2, cb, d3, d4, cc, av, d5, d6, cd, ce, d7, a1, ad, d8, cf, d9 int32
	var cg, ea, eb, ec, ed, ee, ch, ef, T, eg, eh, ei, ej, ek, el, em int32
	var ci, en, eo, ep, cj, ck, a2, eq, cl, er, es, et, eu, ev, ew, ex int32
	var ey, ez, cm, eA, eB, eC, eD, eE, eF, eG, eH, z, A, B, C, D int32
	var E, F, G, H, I, eI, eJ, eK, eL, eM, eN, h, eO, eP, eQ int32
	var eR, p, aw, eS, a3, J int64
	l = 0
	cn = m.G1
	if cn == 2 {
		goto i
	}
	n = l0
	U = l1
	e = l2
	a4 = l
	a5 = l
	a6 = l
	K = l
	a7 = l
	a8 = l
	a9 = l
	p = 0
j:
	cC = m.G1
	if cC == 2 {
		goto k
	}
	o = l
l:
	cJ = m.G1
	if cJ == 0 {
		goto m
	}
	ax = a4
	f = a5
	q = a6
	g = a7
	r = a8
	k = a9
n:
	cP = m.G1
	if cP == 0 {
		goto o
	}
	az = ax
	aA = q
p:
	cS = m.G1
	bh = 0
	if base.B2i32(cS == bh)|base.B2i32(o == bh) != 0 {
		goto q
	}
	bm = az
r:
	V = f
	i = aA
	L = bm
c:
	dm = m.G1
	if dm == 0 {
		goto s
	}
	W = L
	ag = V
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	ah = n
v:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	bo = ah
x:
	ds = m.G1
	if ds == 0 {
		goto a
	}
	s = bo
y:
	dt = m.G1
	if dt != 0 {
		goto z
	}
	ai = base.B2i32(U != 3)
A:
	du = m.G1
	if du == 0 {
		goto B
	}
	aE = ai
	t = W
	N = ag
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	aF = aE
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	bu = K
G:
	bv = aF
	c = bu
H:
	dB = m.G1
	if dB == 0 {
		goto I
	}
	aj = bv
J:
	dC = m.G1
	if dC == 0 {
		goto K
	}
	ak = s
	aP = aj
	aQ = t
	aR = N
	aS = i
	aT = k
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	bF = ak
N:
	dJ = m.G1
	if dJ == 0 {
		goto a
	}
	Y = bF
	Z = aP
	bG = aQ
	al = aR
	aU = aS
	aa = aT
O:
	dK = m.G1
	if dK == 0 {
		goto P
	}
	bW = Y
	bX = Z
	bY = bG
	bZ = al
	b0 = aU
	b1 = c
	b2 = aa
Q:
	dP = m.G1
	if dP == 0 {
		goto R
	}
	b3 = bX
S:
	u = bW
	v = b3
	ao = bY
	ap = bZ
	aq = b0
	Q = b1
	w = g
	R = b2
d:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	x = ao
	ac = ap
	ar = aq
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	aZ = ar
W:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 4) != 0 {
		goto X
	}
	b8 = ac
Y:
	y = b8
	as = aZ
e:
	dY = m.G1
	if dY == 0 {
		goto Z
	}
	at = e
	S = x
	au = as
aa:
	dZ = m.G1
	if dZ == 0 {
		goto ab
	}
ac:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(o == 5) != 0 {
		goto ad
	}
	cc = S
ae:
	av = cc
af:
	d5 = m.G1
	if d5 == 0 {
		goto ag
	}
	a1 = u
	ad = av
	aw = p
ah:
	d8 = m.G1
	if a1 != 0 {
		goto ai
	}
	cf = 1
aj:
	if cf != 0 {
		goto ak
	}
al:
	eF = m.G1
	if eF == 0 {
		goto am
	}
a:
	eH = m.G1
	if eH == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
i:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 48
	cr = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = cs
	U = cB
	e = ct
	a4 = cu
	a5 = cv
	a6 = cw
	K = cx
	a7 = cy
	a8 = cz
	a9 = cA
	p = eR
	goto j
b:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = I
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = J
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 48
	m.StepsLeft = b
	return
k:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	o = cI
	goto l
m:
	cK = m.G0
	ba = cK - 16
	m.G0 = ba
	cL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+16)))
	ax = base.B2i32(bc&2 == 0)
	f = bb
	q = bc
	g = cM
	r = ba
	k = cO
	goto n
o:
	if ax != 0 {
		goto ap
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if cQ == 1 {
		cR = *(*int32)(unsafe.Add(a, uint32(f)+12))
		V = f
		i = q
		L = cR
		goto c
	}
ap:
	if q&16 != 0 {
		goto aq
	}
	bg = 0
	ay = q & 1
	if ay != 0 {
		V = f
		i = ay
		L = bg
		goto c
	}
	az = bg
	aA = ay
	goto p
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = base.B2i32(q&1024 == 0)
	if q&1024 == 0 {
		V = f
		i = be
		L = bd
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	V = bf
	i = be
	L = bf + bd
	goto c
q:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	ae = f
	af = 1
as:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto at
	}
	bj = 0
au:
	if base.B2i32(c0 == 0)|base.B2i32(bj == 0) != 0 {
		goto av
	}
	bk = af
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		z = n
		A = U
		B = e
		C = az
		D = f
		E = aA
		F = K
		G = g
		H = k
		J = p
		I = 0
		goto b
	}
	bm = aB
	goto r
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(bi)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ae = cY
	af = cZ
	goto as
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = af
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aB = 0
	goto f
at:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bj = c7
	goto au
av:
	m.StepsLeft = b - 1
	c8 = Fn2296(m, ae, af)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ay
	}
	bk = c8
	goto aw
ax:
	if bk != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		aB = db
		goto f
	}
	aB = 0
	goto f
s:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+160))
	W = base.B2i32(L <= bn)
	ag = bn
	goto t
u:
	if W != 0 {
		s = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 1
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = do
	goto v
w:
	aC = 1
	m.StepsLeft = b - 1
	dq = Fn2351(m, ah, 25171236, -1, aC, -1)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == aC {
		z = ah
		A = U
		B = e
		C = W
		D = ag
		E = i
		F = K
		G = g
		H = k
		J = p
		I = aC
		goto b
	}
	bo = dq
	goto x
z:
	ai = U
	goto A
B:
	if ai != 0 {
		bW = s
		bX = ai
		bY = W
		bZ = ag
		b0 = i
		b1 = K
		b2 = k
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+16)))
	bq = 514
	aE = base.B2i32(bp&bq != bq)
	t = aD
	N = bp
	goto C
D:
	if aE != 0 {
		goto az
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	dw = base.B2i32(br != 1)
	if br == 1 {
		dx = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bv = dw
		c = dx
		goto H
	}
az:
	bs = N & 1
	if bs != 0 {
		goto a
	}
	aF = bs
	goto E
F:
	bt = 1
	m.StepsLeft = b - 1
	dz = Fn2296(m, t, bt)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bt {
		z = s
		A = aF
		B = e
		C = t
		D = N
		E = i
		F = K
		G = g
		H = k
		J = p
		I = 2
		goto b
	}
	bu = dz
	goto G
I:
	if c == 0 {
		goto a
	}
	aj = base.B2i32(c == -1)
	goto J
K:
	if aj != 0 {
		aK = aj
		aL = t
		aM = N
		aN = i
		aO = k
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dD = base.B2i32(O == 0)
	if O == 0 {
		aK = O
		aL = dD
		aM = N
		aN = i
		aO = k
		goto g
	}
	aG = c
	bw = O
	P = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bw&255) < 192 {
		goto aB
	}
	by = aG
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = by + 1
	bz = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if bz < -64 {
		by = aH
		goto aC
	}
	aI = aH
	X = bz
aD:
	bA = 0
	bB = base.B2i32(X&255 == bA)
	if bB == bA {
		goto aE
	}
	aJ = bB
aF:
	bD = base.B2i32(P == 0)
	if P == 0 {
		Y = s
		Z = O
		bG = bD
		al = X
		aU = aJ
		aa = P
		goto O
	}
	aK = O
	aL = bD
	aM = X
	aN = aJ
	aO = P
g:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = dF
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
	aT = aO
	goto L
aB:
	bx = aG + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	aI = bx
	X = dE
	goto aD
aE:
	bC = P + 1
	if aI != -1 {
		aG = aI
		bw = X
		P = bC
		goto aA
	}
	aJ = bC
	goto aF
M:
	bE = 1
	m.StepsLeft = b - 1
	dH = Fn2351(m, ak, 25217117, -1, bE, -1)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bE {
		z = ak
		A = aP
		B = e
		C = aQ
		D = aR
		E = aS
		F = c
		G = g
		H = aT
		J = p
		I = 3
		goto b
	}
	bF = dH
	goto N
P:
	if 192 <= uint32(Z) {
		goto aG
	}
	j = Z
	bS = al
	am = aU
aH:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != dL {
		goto aI
	}
aJ:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aW
	an = int32(uint32(aW) >> 8)
	if j == aW&255 {
		goto aK
	}
aL:
	bU = r + 12
	bV = base.B2i32(an&255 != j)
	if an&255 != j {
		u = Y
		v = j
		ao = bV
		ap = an
		aq = am
		Q = c
		w = bU
		R = aa
		goto d
	}
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(dO)
	u = Y
	v = j
	ao = bV
	ap = an
	aq = am
	Q = c
	w = bU
	R = aa
	goto d
aG:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[45]))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if bI <= -65 {
		goto aM
	}
	bO = al
	ab = bH
aN:
	bP = 65533
	if ab&-2048 == 55296 {
		goto aO
	}
	bQ = ab
aP:
	if uint32(ab) < 128 {
		goto aQ
	}
	bR = bQ
aR:
	j = bR
	bS = bO
	am = ab
	goto aH
aM:
	bJ = bI
	aV = c + 2
	bK = bH
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = bJ&63 | bK<<6
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bN = aV + 1
	if bM < -64 {
		bJ = bM
		aV = bN
		bK = bL
		goto aS
	}
	bO = bN
	ab = bL
	goto aN
aO:
	bQ = bP
	goto aP
aQ:
	bR = bP
	goto aR
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dM = base.B2i32(bT != j)
	if bT != j {
		u = Y
		v = j
		ao = dM
		ap = bS
		aq = am
		Q = c
		w = g
		R = aa
		goto d
	}
	goto aJ
aK:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(dN)
	goto aL
R:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b3 = dQ
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = 0
	x = b4
	ac = b5
	ar = base.B2i32(b4 == b5)
	goto U
V:
	if ar != 0 {
		y = ac
		as = ar
		goto e
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	b6 = 514
	if aX&b6 != b6 {
		goto aT
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if dT == 1 {
		dU = *(*int32)(unsafe.Add(a, uint32(x)+8))
		y = dU
		as = aX
		goto e
	}
aT:
	aY = aX & 1
	if aY != 0 {
		y = ac
		as = aY
		goto e
	}
	aZ = aY
	goto W
X:
	b7 = 1
	m.StepsLeft = b - 1
	dW = Fn2296(m, x, b7)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == b7 {
		z = u
		A = v
		B = e
		C = x
		D = ac
		E = aZ
		F = Q
		G = w
		H = R
		J = p
		I = 4
		goto b
	}
	b8 = dW
	goto Y
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 0 {
		goto a
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+16)))
	ca = 514
	at = b9
	S = a0
	au = base.B2i32(b9&ca != ca)
	goto aa
ab:
	if au != 0 {
		goto aU
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+18)))
	if d0 == 1 {
		d1 = *(*int32)(unsafe.Add(a, uint32(S)+8))
		av = d1
		goto af
	}
aU:
	if at&1 != 0 {
		goto a
	}
	goto ac
ad:
	cb = 1
	m.StepsLeft = b - 1
	d3 = Fn2296(m, S, cb)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == cb {
		z = u
		A = v
		B = at
		C = S
		D = y
		E = au
		F = Q
		G = w
		H = R
		J = p
		I = 5
		goto b
	}
	cc = d3
	goto ae
ag:
	if av == 0 {
		goto a
	}
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d6 = Fn2535(m, y, av, w, v)
	a = m.M
	b = m.StepsLeft
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+17)))
	a1 = base.B2i32(d7&144 == cd)
	ad = ce
	aw = base.I64_extend_i32_u(base.B2i32(d6 == cd))
	goto ah
ai:
	cf = d8
	goto aj
ak:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(o == 6) != 0 {
		goto aV
	}
aW:
	eE = m.G1
	if eE == 0 {
		goto a
	}
	goto al
aV:
	cg = 0
	ea = m.G1
	if ea == 2 {
		goto aX
	}
	T = ad
	a3 = aw
aY:
	eg = m.G1
	if eg == 2 {
		goto aZ
	}
	ci = cg
a0:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto a1
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	cj = base.B2i32(ep&144 == 0)
a2:
	if cj != 0 {
		goto a3
	}
	ck = 1
a4:
	a2 = 0
	eq = m.G1
	if base.B2i32(eq == a2)|base.B2i32(ci == a2) != 0 {
		goto a5
	}
	cl = a2
a6:
	if cl != 0 {
		goto a7
	}
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
h:
	eD = m.G1
	if eD == 1 {
		z = a1
		A = v
		B = at
		C = ad
		D = y
		E = au
		F = Q
		G = w
		H = R
		J = aw
		I = 6
		goto b
	}
	goto aW
aX:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ch)))
	eS = *(*int64)(unsafe.Add(a, uint32(ch)+4))
	T = ef
	a3 = eS
	goto aY
ba:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = T
	*(*int64)(unsafe.Add(a, uint32(cm)+4)) = a3
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	goto h
aZ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ci = em
	goto a0
a1:
	cj = cg
	goto a2
a3:
	ck = en
	goto a4
a5:
	cl = ck
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2352(m, T)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto ba
	}
	goto a8
a9:
	et = 4
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(T))) = a3
	goto h
am:
	eG = 4
	*(*uint16)(unsafe.Add(a, uint32(ad)+16)) = uint16(eG)
	*(*int64)(unsafe.Add(a, uint32(ad))) = aw
	goto a
an:
	m.G0 = r + 16
	goto ao
}
func Fn4942(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cq, cr, cs, ct, cu, A, cv, cw, cx, cy, cz, cA, cB, e, Q int32
	var R, S, bE, g, d, cC, cD, cE, cF, cG, cH, cI, c, cJ, K, cK int32
	var cL, bF, bG, bH, T, bc, s, bI, cM, U, cN, bJ, bd, be, bf, cO int32
	var bK, cP, cQ, bL, au, cR, bM, cS, B, bg, cT, f, r, C, cU, cV int32
	var bN, bO, cW, bP, bQ, bh, D, E, cX, V, bR, bi, bj, bk, cY, bS int32
	var cZ, c0, bT, av, c1, bU, c2, x, c3, bV, c4, c5, bl, bm, aw, c6 int32
	var bn, c7, c8, c9, da, db, ax, dc, dd, de, df, ay, bo, bp, bq, dg int32
	var dh, di, dj, dk, dl, dm, dn, bW, bX, do, dp, bY, dq, dr, ds, dt int32
	var du, dv, dw, az, dx, dy, dz, bZ, dA, b0, dB, t, h, b1, b2, u int32
	var F, G, dC, L, H, dD, dE, b3, y, dF, b4, b5, br, I, aA, N int32
	var dG, aB, bs, bt, dH, dI, dJ, b6, dK, b7, dL, b8, dM, b9, ca, aC int32
	var W, aD, dN, dO, dP, bu, dQ, X, aE, v, cb, cc, cd, Y, dR, ce int32
	var dS, w, aF, aG, dT, cf, dU, dV, dW, bv, dX, cg, dY, ch, ci, dZ int32
	var d0, bw, bx, d1, cj, d2, aH, Z, aI, aa, ab, d3, d4, d5, d6, d7 int32
	var d8, ac, d9, ea, eb, ec, ed, aJ, by, bz, bA, bB, ee, ef, eg, eh int32
	var ei, ej, ek, el, ck, em, en, cl, eo, ep, eq, er, es, et, eu, ad int32
	var ev, ew, ex, cm, ey, ae, ez, cn, eA, co, cp, aK, aL, aM, af, aN int32
	var aO, aP, eB, O, ag, ah, ai, aj, ak, al, eC, eD, eE, bC, aQ, aR int32
	var aS, aT, aU, aV, eF, eG, aW, eH, eI, eJ, am, P, an, ao, ap, aq int32
	var ar, as, eK, eL, eM, bD, aX, aY, aZ, a0, a1, a2, a3, eN, eO, a4 int32
	var eP, eQ, eR, a5, a6, at, a7, a8, a9, ba, bb, eS, eT, eU, i, j int32
	var k, l, n, o, p, q, eV, eW, eX, eY, eZ, e0, J, e1, e2, e3 int32
	z = 0
	cq = m.G1
	if cq == 2 {
		goto k
	}
	e = l0
	Q = z
	R = z
	S = z
	bE = z
	g = z
	d = z
l:
	cC = m.G1
	if cC == 2 {
		goto m
	}
	c = z
n:
	cJ = m.G1
	if cJ != 0 {
		goto o
	}
	K = base.B2i32(e == 0)
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	T = Q
	bc = R
	s = S
	bI = K
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	be = bc
	bf = bI
t:
	cO = m.G1
	bK = 0
	if base.B2i32(cO == bK)|base.B2i32(c == bK) != 0 {
		goto u
	}
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	bL = be
	au = bf
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	f = T
	r = bL
	C = au
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	bh = e
	D = s
	E = g
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	bj = bh
	bk = C
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 1) != 0 {
		goto E
	}
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	bT = bj
	av = bk
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	bl = bT
	bm = f
	aw = av
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(c == 2) != 0 {
		goto K
	}
	b0 = D
L:
	dB = m.G1
	if dB != 0 {
		goto M
	}
	t = r + 36
N:
	h = bl
	b1 = bm
	b2 = r
	u = b0
	F = aw
	G = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	if dC == 0 {
		goto P
	}
	br = b1
	I = b2
	aA = F
	N = G
Q:
	dG = m.G1
	if dG == 0 {
		goto R
	}
	bt = br
S:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(c == 3) != 0 {
		goto T
	}
U:
	dJ = m.G1
	if dJ == 0 {
		goto V
	}
	b6 = bt
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	aC = h
	W = b6
	aD = aA
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
	bu = u
aa:
	dQ = m.G1
	if dQ == 0 {
		h = aC
		b1 = W
		b2 = I
		u = bu
		F = aD
		G = N
		goto O
	}
	X = aC
	aE = W
	v = I
	cb = bu
	cc = aD
	cd = N
	Y = t
ab:
	dR = m.G1
	if dR == 0 {
		goto ac
	}
	w = cb
	aF = cc
	aG = cd
ad:
	dT = m.G1
	if aF != 0 {
		goto ae
	}
	cf = 1
af:
	if cf != 0 {
		goto ag
	}
	cg = X
ah:
	dY = m.G1
	if dY == 0 {
		goto ai
	}
	aH = cg
	Z = aE
	aI = w
	aa = aF
	ab = aG
aj:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(c == 6) != 0 {
		goto ak
	}
	ae = aI
al:
	ez = m.G1
	if ez == 0 {
		goto am
	}
	co = aH
	cp = ae
an:
	aK = co
	aL = Z
	aM = v
	af = cp
	aN = aa
	aO = ab
	aP = Y
b:
	eB = m.G1
	if eB == 0 {
		goto ao
	}
	O = aK
	ag = aL
	ah = aM
	ai = af
	aj = aN
	ak = aO
	al = aP
c:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
aq:
	eE = m.G1
	if eE == 0 {
		goto ar
	}
	bC = O
	aQ = ag
	aR = ah
	aS = ai
	aT = aj
	aU = ak
	aV = al
f:
	eF = m.G1
	if eF == 0 {
		goto as
	}
	aW = bC
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if eJ == 0 {
		goto aw
	}
	am = aW
	P = aQ
	an = aR
	ao = aS
	ap = aT
	aq = c
	ar = aU
	as = aV
d:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aq == 9) != 0 {
		goto ax
	}
ay:
	eM = m.G1
	if eM == 0 {
		goto az
	}
	bD = am
	aX = P
	aY = an
	aZ = ao
	a0 = ap
	a1 = aq
	a2 = ar
	a3 = as
g:
	eN = m.G1
	if eN == 0 {
		goto aA
	}
	a4 = bD
aB:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(a1 == 10) != 0 {
		goto aC
	}
aD:
	eR = m.G1
	if eR == 0 {
		goto aE
	}
	a5 = a4
	a6 = aX
	at = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
e:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(a9 == 11) != 0 {
		goto aF
	}
aG:
	eU = m.G1
	if eU == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 28
	cu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	cw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = cv
	Q = cB
	R = cw
	S = cA
	bE = cx
	g = cy
	d = cz
	goto l
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = q
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = p
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	m.StepsLeft = b
	return 0
m:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	c = cI
	goto n
o:
	K = bE
	goto p
q:
	if K != 0 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	if e&3 != 0 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if cL&31 != 12 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	bF = e + 16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = bG & -2
	T = bG
	bc = bH
	s = bH
	bI = bF
	goto r
s:
	U = bc
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = base.B2i32(U == 27751408)
	if U == 27751408 {
		bL = U
		au = cN
		goto x
	}
	bJ = U + 52
	bd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bd != 0 {
		U = bd
		goto aI
	}
	be = bd
	bf = bJ
	goto t
u:
	m.StepsLeft = b - 1
	Fn5123(m, s, 27751408)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = e
		j = T
		k = be
		l = s
		n = bf
		o = g
		p = d
		q = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bM = e + 20
	if T&1 == 0 {
		goto aJ
	}
	B = bM
aK:
	if B == 0 {
		bC = e
		aQ = T
		aR = B
		aS = s
		aT = au
		aU = g
		aV = d
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg == 10 {
		bC = e
		aQ = bg
		aR = B
		aS = s
		aT = au
		aU = g
		aV = d
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(B+36)))
	f = bg
	r = B
	C = base.B2i32(cT == 0)
	goto z
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	B = cS
	goto aK
A:
	if C != 0 {
		X = e
		aE = f
		v = r
		cb = s
		cc = C
		cd = g
		Y = d
		goto ab
	}
	cV = base.B2i32(f == 0)
	if f == 0 {
		am = cV
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bN = f & 3
	if bN != 0 {
		am = bN
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = base.B2i32(bO&31 != 12)
	if bO&31 != 12 {
		am = cW
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bQ = bP & -2
	bh = bQ
	D = bP
	E = bQ
	goto B
C:
	V = bh
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = base.B2i32(V == 27751640)
	if V == 27751640 {
		bT = V
		av = bR
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if bi != 0 {
		V = bi
		goto aL
	}
	bj = bi
	bk = bR
	goto D
E:
	m.StepsLeft = b - 1
	Fn5123(m, E, 27751640)
	a = m.M
	b = m.StepsLeft
	bS = 1
	cZ = m.G1
	if cZ == bS {
		i = bj
		j = f
		k = r
		l = D
		n = bk
		o = E
		p = d
		q = bS
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bU = f + 20
	if D&1 == 0 {
		goto aM
	}
	x = bU
aN:
	c3 = base.B2i32(x == 0)
	if x == 0 {
		bD = c3
		aX = x
		aY = r
		aZ = D
		a0 = av
		a1 = c
		a2 = E
		a3 = d
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	c4 = base.B2i32(bV == 10)
	if bV == 10 {
		bD = c4
		aX = x
		aY = r
		aZ = D
		a0 = av
		a1 = c
		a2 = E
		a3 = d
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bl = 0
	bm = x
	aw = c5
	goto J
aM:
	c2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	x = c2
	goto aN
K:
	bn = 0
	c7 = m.G1
	if c7 == 2 {
		goto aO
	}
	ay = aw
	bo = 3121
	bp = bn
	bq = bn
aP:
	dg = m.G1
	dh = m.G1
	if dh == 2 {
		goto aQ
	}
	bW = bn
aR:
	if base.B2i32(dg == 0)|base.B2i32(bW == 0) != 0 {
		goto aS
	}
	bY = ay
aT:
	dq = m.G1
	if dq == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dA = m.G1
	if dA == 1 {
		i = bl
		j = bm
		k = r
		l = D
		n = aw
		o = E
		p = d
		q = 2
		goto a
	}
	b0 = bZ
	goto L
aO:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	df = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = dc
	bo = dd
	bp = de
	bq = df
	goto aP
aV:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bX
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bq
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bZ = 0
	goto h
aQ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bW = dn
	goto aR
aS:
	bX = 0
	m.StepsLeft = b - 1
	do = Fn10900(m, ay, bo, bp, bq, 10, bX)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aV
	}
	bY = do
	goto aT
aU:
	bZ = bY
	goto h
M:
	t = d
	goto N
P:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(L)))
	if H&8192 == 0 {
		goto aW
	}
	if int32(uint32(H)>>15)&127 <= h {
		aK = h
		aL = H
		aM = L
		af = u
		aN = F
		aO = G
		aP = t
		goto b
	}
	b3 = L + 12
aX:
	y = *(*int32)(unsafe.Add(a, uint32(b3+h<<2)))
	if y == 0 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	if y&3 != 0 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if dF&31 != 12 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	b5 = b4 & -2
	br = b5
	I = y
	aA = b5
	N = b4
	goto Q
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dD <= h {
		aK = h
		aL = H
		aM = L
		af = u
		aN = F
		aO = G
		aP = t
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(L+20)))
	b3 = dE
	goto aX
R:
	aB = br
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 27751704 {
		b6 = aB
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if bs != 0 {
		aB = bs
		goto aY
	}
	bt = bs
	goto S
T:
	m.StepsLeft = b - 1
	Fn5123(m, aA, 27751704)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = h
		j = bt
		k = I
		l = u
		n = aA
		o = N
		p = t
		q = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b7 = I + 20
	if N&1 != 0 {
		goto aZ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = dL
a0:
	dM = *(*int32)(unsafe.Add(a, uint32(b8+16)))
	b9 = dM + 4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 0 {
		goto a1
	}
	aC = h + 1
	W = ca
	aD = b9
	goto Y
aZ:
	b8 = b7
	goto a0
a1:
	m.StepsLeft = b
	return 2
Z:
	m.StepsLeft = b - 1
	dO = m.T0[W].(func(*base.Module, int32, int32) int32)(m, I, u)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = aC
		j = W
		k = I
		l = u
		n = aD
		o = N
		p = t
		q = 4
		goto a
	}
	bu = dO
	goto aa
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(v+40)))
	dS = *(*int32)(unsafe.Add(a, uint32(v+8)))
	w = dS
	aF = base.B2i32(ce == 0)
	aG = ce
	goto ad
ae:
	cf = dT
	goto af
ag:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 5) != 0 {
		goto a2
	}
	bv = X
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	cg = bv
	goto ah
a2:
	m.StepsLeft = b - 1
	dV = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, w, X)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = X
		j = aE
		k = v
		l = w
		n = aF
		o = aG
		p = Y
		q = 5
		goto a
	}
	bv = dV
	goto a3
a4:
	m.StepsLeft = b
	return bv
ai:
	if w == 0 {
		goto a5
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if ci&8192 != 0 {
		goto a6
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w+12)))
	d0 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bw = dZ
	bx = d0
i:
	d1 = *(*int32)(unsafe.Add(a, uint32(v+44)))
	cj = v + 32
	d2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	aH = bx
	Z = bw
	aI = d2
	aa = d1
	ab = cj
	goto aj
a5:
	ch = 0
	bw = ch
	bx = ch
	goto i
a6:
	bw = int32(uint32(ci)>>15) & 127
	bx = w + 12
	goto i
ak:
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	aJ = aI
	by = 3569
	bz = Z
	bA = aH
	bB = aa
a8:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto a9
	}
	ck = 0
ba:
	if base.B2i32(ee == 0)|base.B2i32(ck == 0) != 0 {
		goto bb
	}
	cl = aJ
bc:
	eo = m.G1
	if eo == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		i = aH
		j = Z
		k = v
		l = aI
		n = aa
		o = ab
		p = Y
		q = 6
		goto a
	}
	ae = cm
	goto al
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aJ = d9
	by = ea
	bz = eb
	bA = ec
	bB = ed
	goto a8
be:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bB
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	cm = 0
	goto j
a9:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ck = el
	goto ba
bb:
	m.StepsLeft = b - 1
	em = Fn10900(m, aJ, by, bz, bA, 10, bB)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto be
	}
	cl = em
	goto bc
bd:
	cm = cl
	goto j
am:
	cn = base.B2i32(ae != 10)
	if ae != 10 {
		aK = cn
		aL = Z
		aM = v
		af = ae
		aN = aa
		aO = ab
		aP = Y
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ab)))
	co = cn
	cp = eA
	goto an
ao:
	m.StepsLeft = b
	return af
ap:
	m.StepsLeft = b - 1
	Fn5124(m, O, 25212792)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = O
		j = ag
		k = ah
		l = ai
		n = aj
		o = ak
		p = al
		q = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	eG = *(*int32)(unsafe.Add(a, _consts[19]))
	aW = eG
	goto at
au:
	m.StepsLeft = b - 1
	Fn5083(m, aW, 25212755, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		i = aW
		j = aQ
		k = aR
		l = aS
		n = aT
		o = aU
		p = aV
		q = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5124(m, P, 25212735)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		i = am
		j = P
		k = an
		l = ao
		n = ap
		o = ar
		p = as
		q = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	eO = *(*int32)(unsafe.Add(a, _consts[19]))
	a4 = eO
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5083(m, a4, 25212699, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = a4
		j = aX
		k = aY
		l = aZ
		n = a0
		o = a2
		p = a3
		q = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn5124(m, at, 25166915)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		i = a5
		j = a6
		k = at
		l = a7
		n = a8
		o = ba
		p = bb
		q = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dB, dC, dD, dE, dF, z, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, A, i, ca, cb, cc, ab, ac, ad, dP, dQ, dR, dS, dT, dU, dV int32
	var f, dW, dX, cd, ce, P, ae, dY, cf, bf, dZ, cg, bg, d0, bh, F int32
	var g, d1, ch, d2, G, ci, d3, K, Q, cj, d4, af, H, R, ag, d5 int32
	var ck, cl, d6, d7, L, ah, cm, d8, bi, bj, S, cn, d9, T, ai, aj int32
	var ak, al, am, ea, co, eb, ec, ed, ee, ef, cp, eg, eh, an, bk, ei int32
	var ej, ek, el, em, en, eo, ep, cq, bl, cr, eq, er, cs, es, et, eu int32
	var ev, ew, ex, ey, ct, ez, eA, eB, cu, eC, bm, eD, U, ao, ap, aq int32
	var ar, as, at, eE, eF, eG, eH, eI, eJ, bn, eK, eL, eM, au, bo, bp int32
	var eN, eO, eP, eQ, eR, eS, eT, bq, eU, cv, eV, eW, br, eX, cw, eY int32
	var eZ, cx, cy, e0, e1, e2, e3, e4, e5, bs, e6, e7, e8, cz, e9, fa int32
	var V, av, aw, ax, ay, az, aA, fb, cA, cB, fc, fd, fe, ff, fg, bt int32
	var fh, fi, fj, aB, bu, bv, fk, fl, fm, fn, fo, fp, fq, bw, fr, cC int32
	var fs, ft, bx, fu, cD, fv, fw, cE, cF, fx, fy, fz, fA, fB, fC, by int32
	var fD, fE, fF, fG, fH, bz, bA, bB, aC, bC, bD, aD, fI, cG, cH, cI int32
	var bE, u, e, aE, v, w, fJ, fK, fL, W, aF, fM, fN, fO, fP, cJ int32
	var C, fQ, y, fR, fS, fT, aG, fU, fV, fW, cK, cL, fX, I, fY, bF int32
	var aH, bG, fZ, f0, N, O, x, d, s, h, t, f1, bH, X, f2, aI int32
	var f3, f4, f5, f6, cM, aJ, f7, cN, cO, cP, cQ, f8, f9, ga, cR, Y int32
	var gb, bI, gc, gd, ge, gf, gg, cS, gh, gi, bJ, cT, gj, bK, gk, gl int32
	var gm, gn, gp, gq, gr, gs, cU, gt, gu, bL, gv, cV, gw, gx, bM, gy int32
	var gz, gA, gB, gC, gD, cW, gE, gF, gG, cX, gH, aK, gI, bN, gJ, gK int32
	var gL, gM, gN, aL, gO, gP, gQ, gR, bO, aM, bP, cY, gS, gT, gU, gV int32
	var gW, gX, gY, bQ, gZ, g0, aN, g1, g2, aO, g3, cZ, c0, g4, g5, Z int32
	var g6, g7, g8, bR, bS, g9, ha, c1, hb, c2, hc, c3, c4, c5, c6, hd int32
	var he, hf, hg, hh, hi, aP, hj, hk, hl, c7, hm, D, hn, aQ, ho, aR int32
	var hp, bT, hq, hr, hs, ht, hu, c8, hv, hw, aS, c9, hx, hy, hz, hA int32
	var hB, hC, hD, da, hE, db, J, dc, hF, hG, hH, dd, hI, hJ, bU, hK int32
	var de, hL, hM, hN, hO, hP, hQ, hR, df, hS, hT, hU, dg, hV, aa, hW int32
	var aT, hX, aU, hY, dh, hZ, h0, h1, h2, h3, aV, h4, h5, h6, h7, bV int32
	var bW, aW, di, h8, h9, ia, ib, ic, id, ie, dj, ig, ih, bX, bY, ii int32
	var dk, ij, ik, il, im, in, io, ip, iq, ir, aX, is, it, iu, iv, bZ int32
	var iw, ix, dl, iy, iz, iA, iB, iC, aY, iD, iE, iF, iG, b0, b1, aZ int32
	var dm, iH, iI, iJ, iK, iL, iM, iN, dn, iO, iP, b2, b3, iQ, do, iR int32
	var iS, iT, iU, iV, iW, iX, iY, iZ, a0, i0, i1, i2, i3, a1, a2, i4 int32
	var a3, i5, i6, i7, i8, i9, ja, dp, jb, jc, a4, b4, jd, je, jf, jg int32
	var jh, ji, jj, jk, dq, dr, jl, jm, ds, jn, jo, jp, jq, jr, js, jt int32
	var dt, ju, jv, jw, du, jx, dv, jy, jz, a5, jA, jB, jC, jD, jE, jF int32
	var b5, jG, jH, jI, a6, b6, a7, jJ, jK, jL, jM, jN, jO, jP, b7, jQ int32
	var dw, jR, jS, jT, dx, jU, jV, dy, jW, jX, jY, jZ, j0, j1, b8, j2 int32
	var j3, j4, dz, j5, dA, j6, a8, a9, ba, bb, bc, bd, be, j7, j8, b9 int32
	var j9, ka, kb, j, k, l, n, o, p, q, r, kc, kd, ke, kf, kg int32
	var kh, B, ki, kj, kk int32
	_, _, _ = ij, iR, jT
	E = 0
	dB = m.G1
	if dB == 2 {
		goto w
	}
	c = l0
	A = l1
	i = l2
	ca = E
	cb = E
	cc = E
	ab = E
	ac = E
	ad = E
x:
	dP = m.G1
	if dP == 2 {
		goto y
	}
	f = E
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	bh = ca
	F = cb
	g = cc
B:
	d1 = m.G1
	if d1 == 0 {
		goto C
	}
	T = c
	ai = A
	aj = bh
	ak = ab
	al = ac
	am = ad
D:
	ea = m.G1
	co = 0
	if base.B2i32(ea == co)|base.B2i32(f == co) != 0 {
		goto E
	}
	bm = F
F:
	eD = m.G1
	if eD == 0 {
		N = T
		O = ai
		x = aj
		d = bm
		s = ak
		h = al
		t = am
		goto b
	}
	U = T
	ao = ai
	ap = aj
	aq = bm
	ar = ak
	as = al
	at = am
e:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
H:
	fa = m.G1
	if fa == 0 {
		goto I
	}
	V = U
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = at
f:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	fH = m.G1
	if fH == 0 {
		goto L
	}
	bz = V
	bA = av
	bB = aw
	aC = ax
	bC = ay
	bD = az
	aD = aA
g:
	fI = m.G1
	if fI == 0 {
		goto M
	}
	cG = bB
	cH = aC
N:
	cI = bz
	bE = bA
	u = cG
	e = cH
	aE = bC
	v = bD
	w = aD
O:
	fJ = m.G1
	if fJ == 0 {
		goto P
	}
	W = cI
	aF = bE
Q:
	fM = m.G1
	if fM|aF != 0 {
		goto R
	}
	C = e >> 1
S:
	fQ = m.G1
	if fQ != 0 {
		goto T
	}
	y = g + 24
U:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	aG = W
W:
	fU = m.G1
	if fU == 0 {
		goto X
	}
	aH = aG
	bG = C
Y:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
aa:
	N = aH
	O = bG
	x = u
	d = e
	s = y
	h = v
	t = w
b:
	f1 = m.G1
	if f1 == 0 {
		goto ab
	}
	bH = N
	X = O
ac:
	f2 = m.G1
	if f2 == 0 {
		goto ad
	}
	aI = bH
ae:
	f3 = m.G1
	if f3|aI != 0 {
		goto af
	}
	aJ = d >> 1
ag:
	f7 = m.G1
	if f7 == 0 {
		goto ah
	}
	cR = aJ
ai:
	Y = cR
aj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	aK = X
al:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
	D = Y
an:
	hn = m.G1
	if hn != 0 {
		goto ao
	}
	aQ = base.B2i32(x == 2)
ap:
	ho = m.G1
	if ho == 0 {
		goto aq
	}
	aR = aQ
ar:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
	aa = aR
at:
	hW = m.G1
	if hW != 0 {
		goto au
	}
	aT = base.B2i32(h == 2)
av:
	hX = m.G1
	if hX == 0 {
		goto aw
	}
	aU = aT
ax:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	bZ = aU
aA:
	iw = m.G1
	if iw == 0 {
		goto aB
	}
aC:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	a1 = aa
	a2 = bZ
aF:
	i4 = m.G1
	if i4 == 0 {
		goto aG
	}
	a3 = D
aH:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
	dv = a3
aJ:
	jy = m.G1
	if jy == 0 {
		goto aK
	}
	a5 = dv
aL:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 13) != 0 {
		goto aM
	}
	dA = a5
aN:
	j6 = m.G1
	if j6 == 0 {
		goto aO
	}
	a8 = dA
	a9 = a1
	ba = a2
	bb = d
	bc = s
	bd = h
	be = t
d:
	j7 = m.G1
	if j7 == 0 {
		goto aP
	}
	b9 = a8
aQ:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
aS:
	kb = m.G1
	if kb == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = dG
	A = dO
	i = dH
	ca = dI
	cb = dJ
	cc = dK
	ab = dL
	ac = dM
	ad = dN
	goto x
a:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = r
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 36
	m.StepsLeft = b
	return 0
y:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	f = dV
	goto z
A:
	dX = m.G0
	cd = dX - 32
	m.G0 = cd
	if i == 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	P = i + 4
c:
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if ae == 0 {
		goto aU
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if dY&8220 != 0 {
		goto aV
	}
	cg = ae
aW:
	bg = cg
aX:
	d0 = *(*int32)(unsafe.Add(a, _consts[46]))
	bh = base.B2i32(bg != d0)
	F = bg
	g = cd
	goto B
h:
	switch i {
	case 0:
		P = 28510708
		goto c
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if i&1 != 0 {
		goto a0
	}
	ce = 28512220
a1:
	P = ce
	goto c
aZ:
	P = 28510704
	goto c
aY:
	P = 28510700
	goto c
a0:
	ce = 28510636
	goto a1
aU:
	bg = 0
	goto aX
aV:
	cf = ae
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dZ&8220 != 0 {
		cf = bf
		goto a2
	}
	cg = bf
	goto aW
C:
	if bh == 0 {
		goto a3
	}
	d6 = base.B2i32(c < 0)
	if c < 0 {
		V = c
		av = A
		aw = d6
		ax = F
		ay = ab
		az = ac
		aA = ad
		goto f
	}
	if c == 0 {
		goto a4
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	L = 1
	ah = d7
a5:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ah
	if uint32(c) <= uint32(L) {
		goto a6
	}
	cm = L << 2
	d8 = *(*int32)(unsafe.Add(a, uint32(cm+A)))
	bi = cm
	bj = d8
	S = L + 1
a7:
	cn = base.B2i32(c != S)
	if c != S {
		V = c
		av = cn
		aw = ah
		ax = F
		ay = bi
		az = bj
		aA = S
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[47]))
	T = d9
	ai = cn
	aj = ah
	ak = bi
	al = bj
	am = S
	goto D
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	ch = 1
	d2 = base.B2i32(c <= 0)
	if c <= 0 {
		U = c
		ao = A
		ap = ch
		aq = d2
		ar = ab
		as = ac
		at = ad
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	ci = 2
	if c != 1 {
		goto a8
	}
	K = ch
	Q = ci
a9:
	if uint32(c) <= uint32(K) {
		goto ba
	}
	cj = K << 2
	d4 = *(*int32)(unsafe.Add(a, uint32(cj+A)))
	af = cj
	H = K + 1
	R = d4
bb:
	ag = base.B2i32(c != H)
	if c != H {
		U = c
		ao = ag
		ap = af
		aq = G
		ar = H
		as = R
		at = Q
		goto e
	}
	d5 = base.B2i32(c != 1)
	if c != 1 {
		bz = d5
		bA = ag
		bB = af
		aC = G
		bC = H
		bD = R
		aD = Q
		goto g
	}
	ck = base.B2i32(G&1 == 0)
	if G&1 == 0 {
		bz = ck
		bA = ag
		bB = af
		aC = G
		bC = H
		bD = R
		aD = Q
		goto g
	}
	cl = 2
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cl
	cI = ck
	bE = ag
	u = cl
	e = G
	aE = H
	v = R
	w = Q
	goto O
a8:
	d3 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	K = 2
	Q = d3
	goto a9
ba:
	af = K
	H = K
	R = ci
	goto bb
a4:
	L = 0
	ah = 2
	goto a5
a6:
	bi = L
	bj = 2
	S = L
	goto a7
E:
	eb = m.G1
	if eb == 2 {
		goto bc
	}
	an = F
	bk = T
bd:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto be
	}
	cq = 0
bf:
	if base.B2i32(ei == 0)|base.B2i32(cq == 0) != 0 {
		goto bg
	}
	cs = an
bh:
	es = m.G1
	if es == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		j = T
		k = ai
		l = aj
		n = F
		o = ak
		p = al
		q = am
		r = 0
		goto a
	}
	bm = cu
	goto F
bc:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(cp)))
	eh = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	an = eg
	bk = eh
	goto bd
bj:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bl
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = an
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bk
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	cu = 0
	goto i
be:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	cq = ep
	goto bf
bg:
	bl = 0
	cr = 1
	m.StepsLeft = b - 1
	eq = Fn10762(m, an, bk, bl, cr, bl)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cr {
		goto bj
	}
	cs = eq
	goto bh
bi:
	cu = cs
	goto i
G:
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	au = U
	bo = 1
	bp = 3
bl:
	eN = m.G1
	if eN == 2 {
		goto bm
	}
	bq = 0
bn:
	eU = m.G1
	cv = 0
	if base.B2i32(eU == cv)|base.B2i32(bq == cv) != 0 {
		goto bo
	}
	br = au
bp:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(bq == 1) != 0 {
		goto bq
	}
br:
	eZ = m.G1
	if eZ == 0 {
		goto bs
	}
bt:
	cz = 1
	e9 = m.G1
	if e9 == cz {
		j = U
		k = ao
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = cz
		goto a
	}
	goto H
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bn)))
	eL = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	au = eK
	bo = eL
	bp = eM
	goto bl
j:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = cy
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cx
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bp
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto bt
bm:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bq = eT
	goto bn
bo:
	m.StepsLeft = b - 1
	eV = Fn10851(m, au, bo, bp)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		cx = au
		cy = 0
		goto j
	}
	br = eV
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5257(m, br)
	a = m.M
	b = m.StepsLeft
	cw = 1
	eY = m.G1
	if eY == cw {
		cx = br
		cy = cw
		goto j
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cA = 0
	cB = 2
	fc = m.G1
	if fc == cB {
		goto bu
	}
	aB = V
	bu = cA
	bv = cB
bv:
	fk = m.G1
	if fk == 2 {
		goto bw
	}
	bw = cA
bx:
	fr = m.G1
	cC = 0
	if base.B2i32(fr == cC)|base.B2i32(bw == cC) != 0 {
		goto by
	}
	bx = aB
bz:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bw == 1) != 0 {
		goto bA
	}
bB:
	fw = m.G1
	if fw == 0 {
		goto bC
	}
bD:
	fG = m.G1
	if fG == 1 {
		j = V
		k = av
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = 2
		goto a
	}
	goto K
bu:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(bt)))
	fi = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	aB = fh
	bu = fi
	bv = fj
	goto bv
k:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cF
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cE
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bv
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	goto bD
bw:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bw = fq
	goto bx
by:
	m.StepsLeft = b - 1
	fs = Fn10851(m, aB, bu, bv)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cE = aB
		cF = 0
		goto k
	}
	bx = fs
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5257(m, bx)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fv = m.G1
	if fv == cD {
		cE = bx
		cF = cD
		goto k
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cG = aC
	cH = aD
	goto N
P:
	fK = base.B2i32(e == 2)
	if e == 2 {
		N = fK
		O = bE
		x = u
		d = e
		s = aE
		h = v
		t = w
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, _consts[48]))
	W = fL
	aF = base.B2i32(e&1 == 0)
	goto Q
R:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 3) != 0 {
		goto bE
	}
	cJ = aF
bF:
	C = cJ
	goto S
bE:
	m.StepsLeft = b - 1
	fO = Fn7454(m, e)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = W
		k = aF
		l = u
		n = e
		o = aE
		p = v
		q = w
		r = 3
		goto a
	}
	cJ = fO
	goto bF
T:
	y = aE
	goto U
V:
	m.StepsLeft = b - 1
	fS = Fn9434(m, W, C, y)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		j = W
		k = C
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 4
		goto a
	}
	aG = fS
	goto W
X:
	fV = base.B2i32(aG == 0)
	if aG == 0 {
		N = fV
		O = C
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	fW = base.B2i32(i == 0)
	if i == 0 {
		a8 = fW
		a9 = C
		ba = u
		bb = e
		bc = y
		bd = v
		be = w
		goto d
	}
	cK = i & 3
	if cK != 0 {
		a8 = cK
		a9 = C
		ba = u
		bb = e
		bc = y
		bd = v
		be = w
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	fX = base.B2i32(cL&31 != 1)
	if cL&31 != 1 {
		a8 = fX
		a9 = C
		ba = u
		bb = e
		bc = y
		bd = v
		be = w
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = I
	fY = base.B2i32(I == 0)
	if I == 0 {
		N = I
		O = fY
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	bF = I & 3
	if bF != 0 {
		N = I
		O = bF
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	aH = I
	bG = bF
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5653(m, i, aH)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		j = aH
		k = bG
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 5
		goto a
	}
	goto aa
ab:
	bH = 25213434
	X = base.B2i32(d == 2)
	goto ac
ad:
	if X != 0 {
		Y = bH
		goto aj
	}
	aI = base.B2i32(d&1 == 0)
	goto ae
af:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 6) != 0 {
		goto bG
	}
	cM = aI
bH:
	aJ = cM
	goto ag
bG:
	m.StepsLeft = b - 1
	f5 = Fn7454(m, d)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		j = aI
		k = X
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 6
		goto a
	}
	cM = f5
	goto bH
ah:
	cN = *(*int32)(unsafe.Add(a, _consts[22]))
	if cN == 0 {
		goto bI
	}
	cP = cN
bJ:
	if uint32(aJ) <= 76 {
		goto bK
	}
	cQ = 0
bL:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[23]))))
	f9 = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	m.StepsLeft = b - 1
	ga = Fn12609(m, f8+28450256, f9)
	a = m.M
	b = m.StepsLeft
	cR = ga
	goto ai
bI:
	cO = 28749892
	*(*int32)(unsafe.Add(a, _consts[22])) = cO
	cP = cO
	goto bJ
bK:
	cQ = aJ
	goto bL
ak:
	bI = 0
	gc = m.G1
	if gc == 2 {
		goto bM
	}
	bJ = bI
	cT = bI
bN:
	gj = m.G1
	if gj != 0 {
		goto bO
	}
	bK = 0
bP:
	gk = m.G1
	gl = m.G1
	if gl == 2 {
		goto bQ
	}
	cU = bI
bR:
	if base.B2i32(gk == 0)|base.B2i32(cU == 0) != 0 {
		goto bS
	}
	bL = bJ
bT:
	gv = m.G1
	if gv == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gH = m.G1
	if gH == 1 {
		j = Y
		k = X
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 7
		goto a
	}
	aK = cX
	goto al
bM:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(cS)))
	gi = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	bJ = gi
	cT = gh
	goto bN
bV:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bK
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bJ
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cX = 0
	goto l
bO:
	bK = cT
	goto bP
bQ:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cU = gs
	goto bR
bS:
	m.StepsLeft = b - 1
	gt = Fn4662(m)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bV
	}
	bL = gt
	goto bT
bU:
	if bL < 0 {
		bM = bK
		goto m
	}
	cV = bL & 16777215
	gw = *(*int32)(unsafe.Add(a, _consts[49]))
	if gw <= cV {
		bM = 0
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cV<<4)+uint32(_consts[50])))
	bM = gx
m:
	cX = bM
	goto l
am:
	bN = 0
	gJ = m.G1
	if gJ == 2 {
		goto bW
	}
	bO = Y
	aM = aK
	bP = bN
	cY = bN
bX:
	gS = m.G1
	if gS == 2 {
		goto bY
	}
	bQ = bN
bZ:
	gZ = m.G1
	if gZ == 0 {
		goto b0
	}
	aN = cY
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
	aO = bO
b3:
	g3 = m.G1
	cZ = 0
	if base.B2i32(g3 == cZ)|base.B2i32(bQ == cZ) != 0 {
		goto b4
	}
b5:
	g5 = m.G1
	if g5 == 0 {
		goto b6
	}
	Z = aO
b7:
	g6 = m.G1
	if g6 == 0 {
		goto b8
	}
	bR = bP
	bS = aN
b9:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(bQ == 1) != 0 {
		goto ca
	}
	c2 = Z
cb:
	hc = m.G1
	if hc == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hm = m.G1
	if hm == 1 {
		j = Y
		k = aK
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 8
		goto a
	}
	D = c7
	goto an
bW:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(aL)))
	gP = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bO = gO
	aM = gP
	bP = gR
	cY = gQ
	goto bX
o:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = c6
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = c3
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = c4
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	c7 = 0
	goto n
bY:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	bQ = gY
	goto bZ
b0:
	g0 = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aN = base.B2i32(g0 == 1)
	goto b1
b2:
	if aN != 0 {
		Z = bO
		goto b7
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = g2
	goto b3
b4:
	c0 = 0
	m.StepsLeft = b - 1
	Fn5083(m, aO, 25235602, c0)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		c3 = aO
		c4 = bP
		c5 = aN
		c6 = c0
		goto o
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	g7 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	g8 = Fn12728(m, Z)
	a = m.M
	b = m.StepsLeft
	bR = g8
	bS = g7
	goto b9
ca:
	m.StepsLeft = b - 1
	ha = Fn9524(m, bS, Z, bR, aM)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	hb = m.G1
	if hb == c1 {
		c3 = Z
		c4 = bR
		c5 = bS
		c6 = c1
		goto o
	}
	c2 = ha
	goto cb
cc:
	c7 = c2
	goto n
ao:
	aQ = aK
	goto ap
aq:
	if aQ != 0 {
		a1 = aQ
		a2 = x
		goto aF
	}
	aR = g + 28
	goto ar
as:
	bT = 0
	hq = m.G1
	if hq == 2 {
		goto cd
	}
	aS = aR
	c9 = bT
ce:
	hx = m.G1
	if hx == 2 {
		goto cf
	}
	da = bT
cg:
	hE = m.G1
	if hE == 0 {
		goto ch
	}
	J = c9
	dc = bT
ci:
	hF = m.G1
	if hF == 0 {
		goto cj
	}
ck:
	hH = m.G1
	dd = 0
	if base.B2i32(hH == dd)|base.B2i32(da == dd) != 0 {
		goto cl
	}
	bU = J
cm:
	hK = m.G1
	if hK == 0 {
		goto cn
	}
co:
	de = bU
cp:
	hL = m.G1
	if hL == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hV = m.G1
	if hV == 1 {
		j = D
		k = aR
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 9
		goto a
	}
	aa = dg
	goto at
cd:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(c8)))
	hw = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aS = hv
	c9 = hw
	goto ce
cr:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aS
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = J
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 8
	dg = 0
	goto p
cf:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	da = hD
	goto cg
ch:
	db = *(*int32)(unsafe.Add(a, uint32(aS)))
	J = db
	dc = base.B2i32(db == 0)
	goto ci
cj:
	if dc != 0 {
		goto q
	}
	if J&3 != 0 {
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)))
	if hG&31 == 5 {
		de = J
		goto cp
	}
q:
	goto ck
cl:
	m.StepsLeft = b - 1
	hI = Fn7669(m, J, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto cr
	}
	bU = hI
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bU
	goto co
cq:
	dg = de
	goto p
au:
	aT = x
	goto av
aw:
	if aT != 0 {
		bZ = aT
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	aU = g + 16
	goto ax
ay:
	dh = 0
	hZ = m.G1
	if hZ == 2 {
		goto cs
	}
	bV = D
	bW = 25387096
	aW = aU
	di = dh
ct:
	h8 = m.G1
	if h8 == 2 {
		goto cu
	}
	dj = dh
cv:
	ig = m.G1
	if ig == 0 {
		goto cw
	}
	bY = di
cx:
	ii = m.G1
	dk = 0
	if base.B2i32(ii == dk)|base.B2i32(dj == dk) != 0 {
		goto cy
	}
cz:
	il = m.G1
	if il == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iv = m.G1
	if iv == 1 {
		j = D
		k = aa
		l = aU
		n = d
		o = s
		p = h
		q = t
		r = 10
		goto a
	}
	goto az
cs:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 16
	h3 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bV = h4
	bW = h5
	aW = h6
	di = h7
	goto ct
cB:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bY
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	goto r
cu:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	dj = ie
	goto cv
cw:
	ih = m.G0
	bX = ih - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = aW
	bY = bX
	goto cx
cy:
	m.StepsLeft = b - 1
	ij = Fn9408(m, bV, bW, aW)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cB
	}
	goto cz
cA:
	m.G0 = bY + 16
	goto r
aB:
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	goto aC
aD:
	dl = 0
	iy = m.G1
	if iy == 2 {
		goto cC
	}
	b0 = D
	b1 = 25388433
	aZ = g
	dm = dl
cD:
	iH = m.G1
	if iH == 2 {
		goto cE
	}
	dn = dl
cF:
	iO = m.G1
	if iO == 0 {
		goto cG
	}
	b3 = dm
cH:
	iQ = m.G1
	do = 0
	if base.B2i32(iQ == do)|base.B2i32(dn == do) != 0 {
		goto cI
	}
cJ:
	iT = m.G1
	if iT == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i3 = m.G1
	if i3 == 1 {
		j = D
		k = aa
		l = bZ
		n = d
		o = s
		p = h
		q = t
		r = 11
		goto a
	}
	goto aE
cC:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 16
	iC = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(aY)))
	iE = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	b0 = iD
	b1 = iE
	aZ = iF
	dm = iG
	goto cD
cL:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = b0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b3
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	goto s
cE:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dn = iN
	goto cF
cG:
	iP = m.G0
	b2 = iP - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aZ
	b3 = b2
	goto cH
cI:
	m.StepsLeft = b - 1
	iR = Fn9408(m, b0, b1, aZ)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto cL
	}
	goto cJ
cK:
	m.G0 = b3 + 16
	goto s
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	a3 = g + 28
	goto aH
aI:
	i6 = m.G1
	if i6 == 2 {
		goto cM
	}
	a4 = 1
	b4 = a3
cN:
	jd = m.G1
	je = m.G1
	if je == 2 {
		goto cO
	}
	dq = 0
cP:
	if base.B2i32(jd == 0)|base.B2i32(dq == 0) != 0 {
		goto cQ
	}
	ds = a4
cR:
	jn = m.G1
	if jn == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jx = m.G1
	if jx == 1 {
		j = a3
		k = a1
		l = a2
		n = d
		o = s
		p = h
		q = t
		r = 12
		goto a
	}
	dv = du
	goto aJ
cM:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 8
	ja = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(dp)))
	jc = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	a4 = jb
	b4 = jc
	goto cN
cT:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dr
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = a4
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = b4
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 8
	du = 0
	goto t
cO:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	dq = jk
	goto cP
cQ:
	dr = 0
	m.StepsLeft = b - 1
	jl = Fn10987(m, a4, b4, dr)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cT
	}
	ds = jl
	goto cR
cS:
	du = ds
	goto t
aK:
	jz = *(*int32)(unsafe.Add(a, _consts[51]))
	a5 = jz
	goto aL
aM:
	jB = m.G1
	if jB == 2 {
		goto cU
	}
	a6 = i
	b6 = a5
	a7 = d
cV:
	jJ = m.G1
	if jJ == 2 {
		goto cW
	}
	b7 = 0
cX:
	jQ = m.G1
	dw = 0
	if base.B2i32(jQ == dw)|base.B2i32(b7 == dw) != 0 {
		goto cY
	}
cZ:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(b7 == 1) != 0 {
		goto c0
	}
c1:
	jV = m.G1
	if jV == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j5 = m.G1
	if j5 == 1 {
		j = a5
		k = a1
		l = a2
		n = d
		o = s
		p = h
		q = t
		r = 13
		goto a
	}
	dA = dz
	goto aN
cU:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 12
	jF = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(b5)))
	jH = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	a6 = jG
	b6 = jH
	a7 = jI
	goto cV
v:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dy
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = a6
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = a7
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 12
	dz = 0
	goto u
cW:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	b7 = jP
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn10709(m, a6)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		dy = 0
		goto v
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	jT = Fn10713(m, a6, b6, a7)
	a = m.M
	b = m.StepsLeft
	dx = 1
	jU = m.G1
	if jU == dx {
		dy = dx
		goto v
	}
	goto c1
c2:
	dz = a7
	goto u
aO:
	m.G0 = g + 32
	m.StepsLeft = b
	return i
aP:
	j8 = *(*int32)(unsafe.Add(a, _consts[52]))
	b9 = j8
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5083(m, b9, 25265527, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		j = b9
		k = a9
		l = ba
		n = bb
		o = bc
		p = bd
		q = be
		r = 14
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, eU, eV, eW, eX, eY, x, eZ, e0, e1, e2, e3, e4, d, O, c int32
	var b3, b4, o, e5, e6, e7, e8, e9, fa, fb, p, fc, fd, b5, e, ad int32
	var fe, b6, ff, ae, fg, b7, aZ, fh, fi, fj, fk, fl, b8, fm, fn, b9 int32
	var ca, fo, fp, fq, fr, fs, ft, fu, a0, fv, fw, a1, af, k, fx, cb int32
	var fy, fz, a2, fA, a3, fB, a4, fC, cc, fD, fE, cd, ce, fF, fG, fH int32
	var fI, fJ, fK, cf, fL, fM, fN, fO, fP, I, fQ, J, fR, cg, fS, a5 int32
	var P, fT, ag, fU, Q, fV, fW, fX, fY, fZ, ah, f0, f1, f2, f3, ai int32
	var ch, ci, cj, f4, f5, f6, f7, f8, f9, ga, ck, gb, gc, a6, cl, cm int32
	var cn, co, cp, gd, aj, ge, cq, ak, cr, al, gf, cs, gg, ct, cu, cv int32
	var cw, cx, gh, a7, a8, gi, cy, a9, gj, gk, gl, gm, gn, gp, gq, gr int32
	var am, gs, gt, gu, cz, gv, gw, gx, cA, an, gy, gz, ba, gA, cB, cC int32
	var cD, gB, bb, gC, bc, ao, gD, cE, gE, ap, gF, R, gG, gH, gI, gJ int32
	var gK, aq, gL, gM, gN, gO, ar, cF, cG, cH, gP, gQ, gR, gS, gT, gU int32
	var gV, cI, gW, gX, bd, cJ, cK, cL, cM, cN, gY, as, gZ, cO, at, cP int32
	var au, g0, cQ, g1, cR, cS, cT, cU, cV, g2, be, bf, g3, cW, bg, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, av, hc, hd, he, hf, hg, hh, aw, ax int32
	var bh, hi, cX, cY, cZ, q, r, s, hj, hk, hl, hm, bi, c0, c1, c2 int32
	var S, t, u, hn, ho, c3, c4, c5, hp, c6, hq, c7, bj, c8, c9, ay int32
	var K, L, hr, v, hs, da, ht, hu, bk, hv, db, hw, dc, az, aA, aB int32
	var hx, hy, bl, hz, dd, de, bm, bn, hA, bo, hB, hC, aC, aD, df, dg int32
	var dh, di, hD, bp, hE, dj, dk, dl, dm, hF, bq, dn, hG, do, hH, br int32
	var dp, dq, l, hI, bs, dr, hJ, aE, bt, hK, ds, hL, bu, T, hM, aF int32
	var hN, U, hO, hP, hQ, hR, hS, aG, hT, hU, hV, hW, aH, dt, du, dv int32
	var hX, hY, hZ, h0, h1, h2, h3, dw, h4, h5, bv, dx, dy, dz, dA, dB int32
	var h6, aI, h7, dC, aJ, dD, aK, h8, dE, h9, dF, dG, dH, dI, dJ, ia int32
	var bw, bx, ib, dK, by, ic, id, ie, ig, ih, ii, ij, ik, aL, il, im int32
	var in, io, ip, iq, dL, bz, ir, is, bA, it, dM, bB, iu, dN, dO, dP int32
	var iv, y, w, iw, ix, iy, iz, dQ, dR, bC, iA, aM, aN, dS, dT, dU int32
	var dV, iB, bD, iC, dW, dX, dY, dZ, iD, bE, d0, iE, d1, iF, bF, d2 int32
	var d3, i, j, g, h, iG, d4, aO, V, iH, aP, iI, bG, iJ, iK, iL int32
	var iM, iN, d5, iO, iP, d6, d7, iQ, iR, iS, iT, iU, iV, iW, bH, iX int32
	var iY, bI, aQ, n, iZ, d8, i0, i1, bJ, i2, bK, i3, bL, i4, d9, i5 int32
	var i6, ea, eb, i7, i8, i9, ja, jb, jc, ec, jd, je, jf, jg, jh, ji int32
	var ed, ee, ef, bM, eg, jj, W, X, jk, eh, jl, bN, bO, bP, jm, aR int32
	var jn, jo, jp, jq, jr, aS, js, jt, ju, jv, Y, ei, ej, ek, jw, jx int32
	var jy, jz, jA, jB, jC, el, jD, jE, Z, bQ, jF, jG, em, jH, f, bR int32
	var bS, jI, aT, bT, jJ, en, jK, jL, bU, bV, jM, eo, ep, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, aU, jW, jX, jY, jZ, bW, aV, bX, bY, bZ int32
	var j0, eq, er, es, et, eu, j1, ev, j2, j3, j4, j5, j6, ew, j7, j8 int32
	var b0, aW, j9, ka, kb, kc, kd, ke, kf, ex, kg, kh, ey, ki, ez, kj int32
	var kk, kl, km, kn, ko, kp, kq, eA, kr, ks, kt, ku, kv, z, A, B int32
	var C, D, E, kw, kx, ky, kz, kA, kB, F, kC, kD, kE int32
	var kF, aa, kG, eB, kH, eC, kI, eD, eE, eF, eG, eH, b1, G, eI, aX int64
	var kJ, eJ, kK, eK, kL, eL, eM, eN, eO, eP, N, kM, aY, eQ, eR, ab int64
	var eS, b2, eT, H int64
	ac = 0
	eU = m.G1
	if eU == 2 {
		goto K
	}
	d = l0
	O = l1
	c = l2
	b3 = ac
	b4 = ac
	o = ac
	aa = 0
L:
	e5 = m.G1
	if e5 == 2 {
		goto M
	}
	p = ac
N:
	fc = m.G1
	if fc == 0 {
		goto O
	}
	e = b3
	ad = b4
P:
	fe = m.G1
	if fe == 0 {
		goto Q
	}
	ae = ad
R:
	fg = m.G1
	b7 = 0
	if base.B2i32(fg == b7)|base.B2i32(p == b7) != 0 {
		goto S
	}
	b1 = aa
T:
	fP = m.G1
	if fP == 0 {
		goto U
	}
V:
	I = ae
	G = b1
f:
	fQ = m.G1
	if fQ != 0 {
		goto W
	}
	J = O - 3
X:
	fR = m.G1
	if fR == 0 {
		goto Y
	}
	a5 = J
	P = I
Z:
	fT = m.G1
	if fT == 0 {
		goto aa
	}
	ag = a5
ab:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(p == 1) != 0 {
		goto ac
	}
ad:
	gw = m.G1
	if gw == 0 {
		goto ae
	}
	cA = ag
af:
	an = cA
ag:
	gy = m.G1
	if gy == 0 {
		goto ah
	}
	cC = an
	cD = P
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	bc = cC
	ao = cD
ak:
	gD = m.G1
	if gD == 0 {
		goto al
	}
	ap = bc
am:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(p == 2) != 0 {
		goto an
	}
ao:
	hg = m.G1
	if hg == 0 {
		goto ap
	}
	cX = ap
	cY = ao
	cZ = o
aq:
	q = cX
	r = cY
	s = cZ
g:
	hj = m.G1
	if hj == 0 {
		goto ar
	}
	c2 = q
as:
	S = c2
	t = r
	u = s
c:
	hn = m.G1
	if hn == 0 {
		goto at
	}
	c9 = S
au:
	ay = c9
	K = t
	L = u
e:
	hr = m.G1
	if hr == 0 {
		goto av
	}
	az = ay
	aA = K
	aB = L
h:
	hx = m.G1
	if hx == 0 {
		goto aw
	}
	de = az
	bm = aA
	bn = aB
ax:
	hA = m.G1
	if hA == 0 {
		goto ay
	}
	dp = de
	dq = bm
	l = bn
az:
	hI = m.G1
	if hI == 0 {
		goto aA
	}
	aE = dp
	bt = dq
aB:
	hK = m.G1
	if hK == 0 {
		goto aC
	}
	bu = aE
	T = bt
aD:
	hM = m.G1
	if hM == 0 {
		goto aE
	}
	aF = bu
aF:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(p == 3) != 0 {
		goto aG
	}
aH:
	ip = m.G1
	if ip == 0 {
		goto aI
	}
	dL = aF
aJ:
	bz = dL
aK:
	ir = m.G1
	if ir == 0 {
		goto aL
	}
	dO = bz
	dP = T
aM:
	iv = m.G1
	if iv == 0 {
		goto aN
	}
	d2 = dO
	d3 = dP
aO:
	i = d2
	j = c
	g = d3
	h = l
a:
	iG = m.G1
	if iG == 0 {
		goto aP
	}
	aO = i
	V = j
	aX = G
aQ:
	iH = m.G1
	if iH == 0 {
		goto aR
	}
	aP = aO
aS:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(p == 4) != 0 {
		goto aT
	}
	N = aX
aU:
	jh = m.G1
	if jh == 0 {
		goto aV
	}
	ee = aP
	ef = V
	eR = N
aW:
	bM = ee
	eg = ef
	ab = eR
aX:
	jj = m.G1
	if jj == 0 {
		goto aY
	}
	bN = d
	bO = bM
	bP = eg
aZ:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(p == 5) != 0 {
		goto a0
	}
a1:
	bW = bN
	aV = bO
	bX = bP
	bY = g
	bZ = h
	b2 = ab
i:
	j0 = m.G1
	if j0 == 0 {
		goto a2
	}
	eq = bW
	er = aV
	es = bX
	et = bY
	eu = bZ
	eT = b2
a3:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(p == 6) != 0 {
		goto a4
	}
a5:
	kv = m.G1
	if kv == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 32
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	kF = *(*int64)(unsafe.Add(a, uint32(x)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d = eZ
	O = e0
	c = e1
	b3 = e2
	b4 = e3
	o = e4
	aa = kF
	goto L
b:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = E
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(F))) = z
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = D
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 32
	m.StepsLeft = b
	return 0
M:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	p = fb
	goto N
O:
	fd = m.G0
	b5 = fd - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = b5
	ad = base.B2i32(O == 3)
	goto P
Q:
	if ad != 0 {
		I = ad
		G = aa
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d+560)))
	ff = base.B2i32(b6 == 0)
	if b6 == 0 {
		I = ff
		G = aa
		goto f
	}
	ae = d + 672
	goto R
S:
	aZ = 0
	fh = m.G1
	if fh == 2 {
		goto a7
	}
	b9 = aZ
	ca = aZ
a8:
	fo = m.G1
	if fo == 2 {
		goto a9
	}
	a0 = aZ
ba:
	fv = m.G1
	if fv == 0 {
		goto bb
	}
	af = b9
	k = ca
bc:
	fx = m.G1
	cb = 0
	if base.B2i32(fx == cb)|base.B2i32(a0 == cb) != 0 {
		goto bd
	}
	a2 = af
be:
	fA = m.G1
	if fA != 0 {
		goto bf
	}
	a3 = base.B2i32(a2 == 0)
bg:
	fB = m.G1
	if fB == 0 {
		goto bh
	}
	a4 = a3
bi:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(a0 == 1) != 0 {
		goto bj
	}
j:
	fE = m.G1
	if fE == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fO = m.G1
	if fO == 1 {
		z = d
		A = O
		B = c
		C = ae
		D = o
		H = aa
		E = 0
		goto b
	}
	b1 = eH
	goto T
a7:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 8
	fl = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	fn = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = fn
	ca = fm
	goto a8
l:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ce
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = k
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	eH = 0
	goto k
a9:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	a0 = fu
	goto ba
bb:
	fw = m.G0
	a1 = fw - 32
	m.G0 = a1
	af = a1 + 16
	k = a1
	goto bc
bd:
	m.StepsLeft = b - 1
	fy = Fn12480(m, 28450176, af)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		cd = af
		ce = 0
		goto l
	}
	a2 = fy
	goto be
bf:
	a3 = a2
	goto bg
bh:
	if a3 != 0 {
		goto j
	}
	a4 = k + 16
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn10367(m, a4)
	a = m.M
	b = m.StepsLeft
	cc = 1
	fD = m.G1
	if fD == cc {
		cd = a4
		ce = cc
		goto l
	}
	goto j
bk:
	kG = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eB = 0
	m.StepsLeft = b - 1
	Fn12766(m, k, kG, eB, 1000000000, eB)
	a = m.M
	b = m.StepsLeft
	kH = int64(*(*int32)(unsafe.Add(a, uint32(k)+24)))
	eC = *(*int64)(unsafe.Add(a, uint32(k)))
	kI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + 32
	eD = kH + eC
	eE = -1
	if uint64(eD) < uint64(eC) {
		goto bl
	}
	eF = eD
bm:
	if kI != 0 {
		goto bn
	}
	eG = eF
bo:
	eH = eG
	goto k
bl:
	eF = eE
	goto bm
bn:
	eG = eE
	goto bo
U:
	*(*int64)(unsafe.Add(a, uint32(ae))) = b1
	goto V
W:
	J = O
	goto X
Y:
	switch J {
	case 0:
		de = J
		bm = I
		bn = o
		goto ax
	case 1:
	case 2:
		cC = J
		cD = I
		goto ai
	default:
		dp = J
		dq = I
		l = o
		goto az
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	fS = *(*int32)(unsafe.Add(a, _consts[53]))
	a5 = cg
	P = fS
	goto Z
aa:
	if P != 0 {
		an = a5
		goto ag
	}
	ag = e + 12
	goto ab
ac:
	Q = 0
	fV = m.G1
	if fV == 2 {
		goto bp
	}
	ai = ag
	ch = Q
	ci = Q
	cj = Q
bq:
	f4 = m.G1
	if f4 == 2 {
		goto br
	}
	ck = Q
bs:
	gb = m.G1
	if gb == 0 {
		goto bt
	}
	cq = Q
	ak = ch
	cr = ci
	al = cj
bu:
	gf = m.G1
	if gf == 0 {
		goto bv
	}
	a8 = cr
bw:
	gi = m.G1
	cy = 0
	if base.B2i32(gi == cy)|base.B2i32(ck == cy) != 0 {
		goto bx
	}
m:
	gk = m.G1
	if gk == 0 {
		goto by
	}
n:
	cz = 1
	gv = m.G1
	if gv == cz {
		z = d
		A = ag
		B = c
		C = P
		D = o
		H = G
		E = cz
		goto b
	}
	goto ad
bp:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	f1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = f0
	ch = f3
	ci = f1
	cj = f2
	goto bq
bz:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = a9
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	goto n
br:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	ck = ga
	goto bs
bt:
	gc = m.G0
	a6 = gc - 16
	m.G0 = a6
	cl = *(*int32)(unsafe.Add(a, _consts[54]))
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	if cm != 0 {
		aj = cm
		goto o
	}
	m.StepsLeft = b - 1
	cn = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cn
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(cn+28)))
	if cp == co {
		aj = co
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	aj = gd
o:
	ge = *(*int32)(unsafe.Add(a, uint32(cl+44)))
	cq = base.B2i32(aj != ge)
	ak = a6
	cr = aj
	al = cl
	goto bu
bv:
	if cq == 0 {
		goto bA
	}
	cu = *(*int32)(unsafe.Add(a, _consts[53]))
	if cu != 0 {
		a7 = cu
		goto p
	}
	m.StepsLeft = b - 1
	cv = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cv
	cw = 0
	cx = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	if cx == cw {
		a7 = cw
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	a7 = gh
p:
	a8 = a7
	goto bw
bA:
	cs = al + 48
	gg = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = gg + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	goto m
bx:
	a9 = 0
	m.StepsLeft = b - 1
	Fn11488(m, a8, al, a9, a9, ai)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto bz
	}
	goto m
by:
	m.G0 = ak + 16
	goto n
ae:
	gx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cA = gx
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	gz = *(*int32)(unsafe.Add(a, _consts[53]))
	if gz != 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, _consts[54]))
	gA = *(*int32)(unsafe.Add(a, uint32(ba+184)))
	cB = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	if gA == cB {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10101(m, ba, cB)
	a = m.M
	b = m.StepsLeft
q:
	i = an
	j = c
	g = P
	h = o
	goto a
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	gC = *(*int32)(unsafe.Add(a, _consts[53]))
	bc = base.B2i32(gC == bb)
	ao = bb
	goto ak
al:
	if bc != 0 {
		ap = e + 12
		goto am
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	gE = *(*int32)(unsafe.Add(a, _consts[54]))
	q = gE
	r = ao
	s = cE
	goto g
an:
	R = 0
	gG = m.G1
	if gG == 2 {
		goto bB
	}
	ar = ap
	cF = R
	cG = R
	cH = R
bC:
	gP = m.G1
	if gP == 2 {
		goto bD
	}
	cI = R
bE:
	gW = m.G1
	if gW == 0 {
		goto bF
	}
	cO = R
	at = cF
	cP = cG
	au = cH
bG:
	g0 = m.G1
	if g0 == 0 {
		goto bH
	}
	bf = cP
bI:
	g3 = m.G1
	cW = 0
	if base.B2i32(g3 == cW)|base.B2i32(cI == cW) != 0 {
		goto bJ
	}
r:
	g5 = m.G1
	if g5 == 0 {
		goto bK
	}
s:
	hf = m.G1
	if hf == 1 {
		z = d
		A = ap
		B = c
		C = ao
		D = o
		H = G
		E = 2
		goto b
	}
	goto ao
bB:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 16
	gK = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(aq)))
	gM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = gL
	cF = gO
	cG = gM
	cH = gN
	goto bC
bL:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bg
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 16
	goto s
bD:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cI = gV
	goto bE
bF:
	gX = m.G0
	bd = gX - 16
	m.G0 = bd
	cJ = *(*int32)(unsafe.Add(a, _consts[54]))
	cK = *(*int32)(unsafe.Add(a, _consts[53]))
	if cK != 0 {
		as = cK
		goto t
	}
	m.StepsLeft = b - 1
	cL = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = cL
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(cL+28)))
	if cN == cM {
		as = cM
		goto t
	}
	gY = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	as = gY
t:
	gZ = *(*int32)(unsafe.Add(a, uint32(cJ+44)))
	cO = base.B2i32(as != gZ)
	at = bd
	cP = as
	au = cJ
	goto bG
bH:
	if cO == 0 {
		goto bM
	}
	cS = *(*int32)(unsafe.Add(a, _consts[53]))
	if cS != 0 {
		be = cS
		goto u
	}
	m.StepsLeft = b - 1
	cT = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cT
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	if cV == cU {
		be = cU
		goto u
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	be = g2
u:
	bf = be
	goto bI
bM:
	cQ = au + 48
	g1 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	*(*int32)(unsafe.Add(a, uint32(ar))) = cR
	goto r
bJ:
	bg = 0
	m.StepsLeft = b - 1
	Fn11488(m, bf, au, bg, bg, ar)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bL
	}
	goto r
bK:
	m.G0 = at + 16
	goto s
ap:
	hh = *(*int32)(unsafe.Add(a, _consts[53]))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[54]))
	if hh != 0 {
		q = ax
		r = 0
		s = aw
		goto g
	}
	bh = 1
	hi = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	if hi != bh {
		S = ax
		t = bh
		u = aw
		goto c
	}
	cX = ax
	cY = bh
	cZ = aw
	goto aq
ar:
	hk = *(*int32)(unsafe.Add(a, uint32(q+584)))
	if hk != 0 {
		S = q
		t = r
		u = s
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, _consts[55]))
	if hl != 0 {
		S = q
		t = r
		u = s
		goto c
	}
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if hm&1 != 0 {
		S = q
		t = r
		u = s
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if bi == 0 {
		ay = bi
		K = r
		L = s
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bi+332)))
	c1 = base.B2i32(c0 == 0)
	if c0 == 0 {
		ay = c1
		K = r
		L = s
		goto e
	}
	c2 = c1
	goto as
at:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	c3 = ho & 16
	if c3 != 0 {
		ay = c3
		K = t
		L = u
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d+512)))
	c5 = *(*int32)(unsafe.Add(a, uint32(d+516)))
	hp = base.B2i32(uint32(c5) < uint32(c4))
	if uint32(c5) < uint32(c4) {
		az = hp
		aA = t
		aB = u
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[57]))
	hq = *(*int32)(unsafe.Add(a, _consts[58]))
	c7 = c6 - hq
	if uint32(c7) <= uint32(c6) {
		goto bN
	}
	bj = 0
bO:
	c8 = base.B2i32(255 < uint32(bj))
	if 255 < uint32(bj) {
		az = c8
		aA = t
		aB = u
		goto h
	}
	c9 = c8
	goto au
bN:
	bj = c7
	goto bO
av:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	if K != 0 {
		goto bP
	}
bQ:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	*(*int64)(unsafe.Add(a, uint32(d+672))) = 0
	bW = d
	aV = dc
	bX = c
	bY = K
	bZ = L
	b2 = G
	goto i
bP:
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	hs = *(*int32)(unsafe.Add(a, uint32(v+184)))
	da = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if hs != da {
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(v+188)))
	hu = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if ht != hu {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10103(m, v, da)
	a = m.M
	b = m.StepsLeft
v:
	bk = v + 48
	hv = *(*int32)(unsafe.Add(a, uint32(bk)))
	db = hv - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = db
	*(*int32)(unsafe.Add(a, uint32(e+12))) = db
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if hw == 0 {
		goto bR
	}
bS:
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, v+40)
	a = m.M
	b = m.StepsLeft
	goto bS
aw:
	hy = *(*int32)(unsafe.Add(a, _consts[53]))
	if hy != 0 {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, _consts[54]))
	hz = *(*int32)(unsafe.Add(a, uint32(bl+184)))
	dd = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	if hz == dd {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10101(m, bl, dd)
	a = m.M
	b = m.StepsLeft
w:
	i = az
	j = c
	g = aA
	h = aB
	goto a
ay:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	hB = *(*int32)(unsafe.Add(a, _consts[53]))
	if hB == bo {
		goto bT
	}
	br = bo
bU:
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	i = br
	j = c
	g = bm
	h = bn
	goto a
bT:
	hC = m.G0
	aC = hC - 16
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, _consts[54]))
	df = *(*int32)(unsafe.Add(a, _consts[53]))
	if df != 0 {
		bp = df
		goto x
	}
	m.StepsLeft = b - 1
	dg = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dg
	dh = 0
	di = *(*int32)(unsafe.Add(a, uint32(dg+28)))
	if di == dh {
		bp = dh
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(di+12)))
	bp = hD
x:
	hE = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	if bp != hE {
		goto bV
	}
bW:
	dn = aD + 48
	hG = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = hG + 1
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	*(*int32)(unsafe.Add(a, uint32(e+12))) = do
	m.G0 = aC + 16
	hH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = hH
	goto bU
bV:
	dj = *(*int32)(unsafe.Add(a, _consts[53]))
	if dj != 0 {
		bq = dj
		goto y
	}
	m.StepsLeft = b - 1
	dk = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dk
	dl = 0
	dm = *(*int32)(unsafe.Add(a, uint32(dk+28)))
	if dm == dl {
		bq = dl
		goto y
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	bq = hF
y:
	m.StepsLeft = b - 1
	Fn10084(m, aD+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD+44))) = bq
	goto bW
aA:
	bs = d + 16
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	hJ = dr & 65023
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(hJ)
	aE = base.B2i32(dr&256 == 0)
	bt = bs
	goto aB
aC:
	if aE != 0 {
		dO = aE
		dP = bt
		goto aM
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ds
	hL = *(*int32)(unsafe.Add(a, _consts[53]))
	bu = ds
	T = hL
	goto aD
aE:
	if T != 0 {
		bz = bu
		goto aK
	}
	aF = e + 12
	goto aF
aG:
	U = 0
	hO = m.G1
	if hO == 2 {
		goto bX
	}
	aH = aF
	dt = U
	du = U
	dv = U
bY:
	hX = m.G1
	if hX == 2 {
		goto bZ
	}
	dw = U
b0:
	h4 = m.G1
	if h4 == 0 {
		goto b1
	}
	dC = U
	aJ = dt
	dD = du
	aK = dv
b2:
	h8 = m.G1
	if h8 == 0 {
		goto b3
	}
	bx = dD
b4:
	ib = m.G1
	dK = 0
	if base.B2i32(ib == dK)|base.B2i32(dw == dK) != 0 {
		goto b5
	}
z:
	id = m.G1
	if id == 0 {
		goto b6
	}
A:
	io = m.G1
	if io == 1 {
		z = d
		A = aF
		B = c
		C = T
		D = l
		H = G
		E = 3
		goto b
	}
	goto aH
bX:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 16
	hS = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(aG)))
	hU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = hT
	dt = hW
	du = hU
	dv = hV
	goto bY
b7:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = by
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aJ
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 16
	goto A
bZ:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	dw = h3
	goto b0
b1:
	h5 = m.G0
	bv = h5 - 16
	m.G0 = bv
	dx = *(*int32)(unsafe.Add(a, _consts[54]))
	dy = *(*int32)(unsafe.Add(a, _consts[53]))
	if dy != 0 {
		aI = dy
		goto B
	}
	m.StepsLeft = b - 1
	dz = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = dz
	dA = 0
	dB = *(*int32)(unsafe.Add(a, uint32(dz+28)))
	if dB == dA {
		aI = dA
		goto B
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	aI = h6
B:
	h7 = *(*int32)(unsafe.Add(a, uint32(dx+44)))
	dC = base.B2i32(aI != h7)
	aJ = bv
	dD = aI
	aK = dx
	goto b2
b3:
	if dC == 0 {
		goto b8
	}
	dG = *(*int32)(unsafe.Add(a, _consts[53]))
	if dG != 0 {
		bw = dG
		goto C
	}
	m.StepsLeft = b - 1
	dH = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dH
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(dH+28)))
	if dJ == dI {
		bw = dI
		goto C
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	bw = ia
C:
	bx = bw
	goto b4
b8:
	dE = aK + 48
	h9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = h9 + 1
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF
	goto z
b5:
	by = 0
	m.StepsLeft = b - 1
	Fn11488(m, bx, aK, by, by, aH)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		goto b7
	}
	goto z
b6:
	m.G0 = aJ + 16
	goto A
aI:
	iq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = iq
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	is = *(*int32)(unsafe.Add(a, _consts[53]))
	if is != 0 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, _consts[54]))
	it = *(*int32)(unsafe.Add(a, uint32(bA+184)))
	dM = *(*int32)(unsafe.Add(a, uint32(bA+44)))
	if it == dM {
		goto D
	}
	m.StepsLeft = b - 1
	Fn10101(m, bA, dM)
	a = m.M
	b = m.StepsLeft
D:
	bB = d + 16
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	dN = iu | 512
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(dN)
	i = dN
	j = bB
	g = T
	h = l
	goto a
aN:
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	if w == 0 {
		goto b9
	}
ca:
	ix = *(*int32)(unsafe.Add(a, uint32(y+584)))
	if ix != 0 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, _consts[55]))
	if iy != 0 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if iz&1 != 0 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if dQ != 0 {
		goto cb
	}
cc:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC
	if w == bC {
		goto cd
	}
	bF = bC
ce:
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	d2 = bF
	d3 = w
	goto aO
b9:
	iw = *(*int32)(unsafe.Add(a, uint32(y+24)))
	if iw != 1 {
		i = y
		j = c
		g = w
		h = l
		goto a
	}
	goto ca
cb:
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+332)))
	if dR != 0 {
		i = dR
		j = c
		g = w
		h = l
		goto a
	}
	goto cc
cd:
	iA = m.G0
	aM = iA - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, _consts[54]))
	dS = *(*int32)(unsafe.Add(a, _consts[53]))
	if dS != 0 {
		bD = dS
		goto E
	}
	m.StepsLeft = b - 1
	dT = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dT
	dU = 0
	dV = *(*int32)(unsafe.Add(a, uint32(dT+28)))
	if dV == dU {
		bD = dU
		goto E
	}
	iB = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	bD = iB
E:
	iC = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	if bD != iC {
		goto cf
	}
cg:
	d0 = aN + 48
	iE = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = iE + 1
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d1
	m.G0 = aM + 16
	iF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = iF
	goto ce
cf:
	dW = *(*int32)(unsafe.Add(a, _consts[53]))
	if dW != 0 {
		bE = dW
		goto F
	}
	m.StepsLeft = b - 1
	dX = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dX
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	if dZ == dY {
		bE = dY
		goto F
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dZ+12)))
	bE = iD
F:
	m.StepsLeft = b - 1
	Fn10084(m, aN+40)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN+44))) = bE
	goto cg
aP:
	d4 = d + 672
	eI = *(*int64)(unsafe.Add(a, uint32(d4)))
	aO = base.B2i32(eI == 0)
	V = d4
	aX = eI
	goto aQ
aR:
	if aO != 0 {
		bM = aO
		eg = V
		ab = aX
		goto aX
	}
	aP = d + 680
	goto aS
aT:
	bG = 0
	iJ = m.G1
	if iJ == 2 {
		goto ch
	}
	d6 = bG
	d7 = bG
ci:
	iQ = m.G1
	if iQ == 2 {
		goto cj
	}
	bH = bG
ck:
	iX = m.G1
	if iX == 0 {
		goto cl
	}
	aQ = d6
	n = d7
cm:
	iZ = m.G1
	d8 = 0
	if base.B2i32(iZ == d8)|base.B2i32(bH == d8) != 0 {
		goto cn
	}
	bJ = aQ
co:
	i2 = m.G1
	if i2 != 0 {
		goto cp
	}
	bK = base.B2i32(bJ == 0)
cq:
	i3 = m.G1
	if i3 == 0 {
		goto cr
	}
	bL = bK
cs:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(bH == 1) != 0 {
		goto ct
	}
G:
	i6 = m.G1
	if i6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	jg = m.G1
	if jg == 1 {
		z = d
		A = aP
		B = V
		C = g
		D = h
		H = aX
		E = 4
		goto b
	}
	N = eP
	goto aU
ch:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 8
	iN = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(d5)))
	iP = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = iP
	d7 = iO
	goto ci
I:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = eb
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = n
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ea
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 8
	eP = 0
	goto H
cj:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	bH = iW
	goto ck
cl:
	iY = m.G0
	bI = iY - 32
	m.G0 = bI
	aQ = bI + 16
	n = bI
	goto cm
cn:
	m.StepsLeft = b - 1
	i0 = Fn12480(m, 28450176, aQ)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		ea = aQ
		eb = 0
		goto I
	}
	bJ = i0
	goto co
cp:
	bK = bJ
	goto cq
cr:
	if bK != 0 {
		goto G
	}
	bL = n + 16
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn10367(m, bL)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	i5 = m.G1
	if i5 == d9 {
		ea = bL
		eb = d9
		goto I
	}
	goto G
cu:
	kJ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	eJ = 0
	m.StepsLeft = b - 1
	Fn12766(m, n, kJ, eJ, 1000000000, eJ)
	a = m.M
	b = m.StepsLeft
	kK = int64(*(*int32)(unsafe.Add(a, uint32(n)+24)))
	eK = *(*int64)(unsafe.Add(a, uint32(n)))
	kL = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + 32
	eL = kK + eK
	eM = -1
	if uint64(eL) < uint64(eK) {
		goto cv
	}
	eN = eL
cw:
	if kL != 0 {
		goto cx
	}
	eO = eN
cy:
	eP = eO
	goto H
cv:
	eN = eM
	goto cw
cx:
	eO = eM
	goto cy
aV:
	*(*int64)(unsafe.Add(a, uint32(aP))) = N
	kM = *(*int64)(unsafe.Add(a, uint32(V)))
	aY = N - kM
	ji = base.B2i32(uint64(N) < uint64(aY))
	ed = d + 688
	if uint64(N) < uint64(aY) {
		goto cz
	}
	eQ = aY
cA:
	*(*int64)(unsafe.Add(a, uint32(ed))) = eQ
	ee = ed
	ef = ji
	eR = aY
	goto aW
cz:
	eQ = 0
	goto cA
aY:
	W = d + 16
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if X&64 != 0 {
		eq = W
		er = bM
		es = X
		et = g
		eu = h
		eT = ab
		goto a3
	}
	jk = X | 64
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(jk)
	eh = 1
	jl = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if jl&8 == 0 {
		bW = W
		aV = eh
		bX = X
		bY = g
		bZ = h
		b2 = ab
		goto i
	}
	bN = W
	bO = eh
	bP = X
	goto aZ
a0:
	aR = 0
	jn = m.G1
	if jn == 2 {
		goto cB
	}
	Y = 134217728
	ei = aR
	ej = aR
	ek = aR
cC:
	jw = m.G1
	if jw == 2 {
		goto cD
	}
	el = aR
cE:
	jD = m.G1
	if jD == 0 {
		goto cF
	}
	f = ei
	bR = ej
	bS = ek
cG:
	jI = m.G1
	if jI == 0 {
		goto cH
	}
	bU = Y
	bV = bS
cI:
	jM = m.G1
	eo = 0
	if base.B2i32(jM == eo)|base.B2i32(el == eo) != 0 {
		goto cJ
	}
d:
	jO = m.G1
	if jO == 0 {
		goto cK
	}
J:
	jZ = m.G1
	if jZ == 1 {
		z = bN
		A = bO
		B = bP
		C = g
		D = h
		H = ab
		E = 5
		goto b
	}
	goto a1
cB:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 16
	jr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(aS)))
	jt = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = js
	ei = jt
	ej = jv
	ek = ju
	goto cC
cL:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = ep
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bR
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 16
	goto J
cD:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	el = jC
	goto cE
cF:
	jE = m.G0
	Z = jE - 48
	m.G0 = Z
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bQ
	jF = *(*int32)(unsafe.Add(a, _consts[53]))
	if jF == bQ {
		goto cM
	}
	em = bQ
cN:
	jH = *(*int32)(unsafe.Add(a, _consts[60]))
	f = Z
	bR = em
	bS = base.B2i32(jH&Y == 0)
	goto cG
cM:
	m.StepsLeft = b - 1
	Fn11489(m, Z+4)
	a = m.M
	b = m.StepsLeft
	jG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	em = jG
	goto cN
cH:
	if bS != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aT = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aT
	bT = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if bT == 0 {
		goto d
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	en = *(*int32)(unsafe.Add(a, uint32(jJ+16)))
	jK = *(*int32)(unsafe.Add(a, uint32(en+524)))
	if jK&Y == 0 {
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = eS
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = jL
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = eS
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	bU = f + 4
	bV = en + 520
	goto cI
cJ:
	ep = 0
	m.StepsLeft = b - 1
	Fn11509(m, bU, bV, ep)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		goto cL
	}
	goto d
cK:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bR
	jP = *(*int32)(unsafe.Add(a, _consts[53]))
	if jP == 0 {
		goto cO
	}
cP:
	m.G0 = f + 48
	goto J
cO:
	m.StepsLeft = b - 1
	Fn11490(m, f+4)
	a = m.M
	b = m.StepsLeft
	goto cP
a2:
	m.G0 = e + 16
	m.StepsLeft = b
	return aV
a4:
	ev = 0
	j2 = m.G1
	if j2 == 2 {
		goto cQ
	}
	b0 = 25343354
	aW = ev
cR:
	j9 = m.G1
	if j9 == 2 {
		goto cS
	}
	ex = ev
cT:
	kg = m.G1
	if kg == 0 {
		goto cU
	}
cV:
	ki = m.G1
	ez = 0
	if base.B2i32(ki == ez)|base.B2i32(ex == ez) != 0 {
		goto cW
	}
cX:
	kk = m.G1
	if kk == 0 {
		goto cY
	}
cZ:
	ku = m.G1
	if ku == 1 {
		z = eq
		A = er
		B = es
		C = et
		D = eu
		H = eT
		E = 6
		goto b
	}
	goto a5
cQ:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 8
	j6 = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(ew)))
	j8 = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	b0 = j7
	aW = j8
	goto cR
c0:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = b0
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = aW
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 8
	goto cZ
cS:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	ex = kf
	goto cT
cU:
	kh = m.G0
	ey = kh - 16
	m.G0 = ey
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = aW
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5111(m, b0, aW)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		goto c0
	}
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6328(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, cH, cI, cJ, cK, cL, d, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, b, az, bN, bO, aW int32
	var bP, bQ, aX, bR, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, c6 int32
	var c7, c8, c9, da, db, dc, y, dd, de, bS, bT, bU, aA, aB, z, u int32
	var df, a9, ba, bV, bW, dg, aC, bb, h, bX, i, g, bY, o, j, k int32
	var p, q, r, s, t, bc, bZ, b0, bd, b1, b2, b3, dh, di, b4, dj int32
	var dk, be, dl, b5, dm, aD, ar, aE, aF, aG, l, n, dn, b6, do, dp int32
	var v, dq, b7, b8, dr, ds, dt, b9, du, dv, dw, dx, bf, aH, x, ca int32
	var dy, cb, dz, dA, aI, cc, cd, dB, dC, dD, ce, bg, dE, dF, dG, dH int32
	var dI, cf, dJ, Y, bh, as, w, dK, dL, dM, dN, dO, dP, dQ, dR, aJ int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, cg, d0, d1, ch, d2, d3, d4, d5 int32
	var d6, d7, ci, d8, d9, ea, eb, ec, cj, ck, ed, aK, ee, ef, aL, A int32
	var at, eg, aM, cl, cm, bi, aN, eh, ei, ej, aO, ek, el, em, cn, aP int32
	var aQ, en, eo, bj, au, ep, bk, bl, co, eq, bm, er, cp, es, aR, B int32
	var av, aS, aw, ax, ay, et, bn, eu, ev, cq, ew, ex, ey, ez, aT, eA int32
	var eB, eC, eD, eE, eF, eG, eH, aU, eI, eJ, eK, eL, eM, eN, eO, bo int32
	var eP, cr, eQ, eR, aV, eS, eT, cs, eU, eV, ct, cu, eW, eX, eY, eZ int32
	var e0, cv, e1, e2, e3, e4, e5, e6, e7, cw, e8, cx, cy, cz, Z, aa int32
	var ab, C, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, e9, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, fa, bI, fb, fc, fd, fe, ff, cA, fg, fh, cB int32
	var cC, fi, fj, fk, fl, fm, fn, fo, cD, fp, fq, bJ, cE, bK, bL, fr int32
	var cF, fs, ft, fu, fv, fw, fx, fy, fz, cG, fA, fB, fC, fD, fE, fF int32
	var bM, fG, fH, fI, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, fJ, fK, fL, fM, fN, fO, e, fP int32
	var fQ, fR int32
	f = 0
	cH = m.G1
	if cH == 2 {
		goto j
	}
	b = l0
	az = l1
	bN = f
	bO = f
	aW = f
	bP = f
	bQ = f
	aX = f
	bR = f
	aY = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	a3 = f
	a4 = f
	a5 = f
	a6 = f
	a7 = f
	a8 = f
k:
	c6 = m.G1
	if c6 == 2 {
		goto l
	}
	y = f
m:
	dd = m.G1
	if dd == 0 {
		goto n
	}
	aA = bN
	aB = bP
	z = bQ
	u = bR
o:
	df = m.G1
	if df == 0 {
		goto p
	}
	h = az
	bX = aA
	i = aB
	g = z
	bY = aX
	o = aY
	j = aZ
	k = a2
	p = a3
	q = a4
	r = a5
	s = a6
	t = a7
q:
	bc = bX
	bZ = bO
	b0 = aW
	bd = bY
	b1 = a0
	b2 = a1
	b3 = a8
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dh = m.G1
	if dh == 0 {
		goto s
	}
	aD = bc
	ar = bZ
	aE = b0
	aF = bd
	aG = b1
	l = b2
	n = b3
t:
	dn = m.G1
	b6 = 0
	if base.B2i32(dn == b6)|base.B2i32(y == b6) != 0 {
		goto u
	}
	v = aF
v:
	dq = m.G1
	if dq == 0 {
		goto w
	}
	Y = aD
	bh = ar
	as = aE
	w = aG
x:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(y == 1) != 0 {
		goto y
	}
	aK = bh
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	aL = Y
	A = aK
	at = as
B:
	eg = m.G1
	if eg == 0 {
		goto C
	}
	bi = aL
	aN = at
D:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(y == 2) != 0 {
		goto E
	}
	aO = bi
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	cn = aO
H:
	aP = cn
	aQ = aN
c:
	en = m.G1
	if en == 0 {
		goto I
	}
	bj = aP
	au = aQ
J:
	ep = m.G1
	if ep == 0 {
		goto K
	}
	aR = b
	B = h
	av = bj
	aS = A
	aw = i
	ax = o
	ay = j
L:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(y == 3) != 0 {
		goto M
	}
	cq = aR
N:
	ew = m.G1
	if ew == 0 {
		goto O
	}
	aT = cq
P:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(y == 4) != 0 {
		goto Q
	}
R:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	cy = aT
	cz = aS
T:
	Z = cy
	aa = B
	ab = av
	C = cz
	ac = au
	ad = aw
	ae = g
	af = v
	ag = ax
	ah = ay
	ai = w
	aj = l
	ak = k
	al = p
	am = q
	an = r
	ao = s
	ap = t
	aq = n
b:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
	bp = Z
	bq = aa
	br = ab
	bs = C
	bt = ac
	bu = ad
	bv = ae
	bw = af
	bx = ag
	by = ah
	bz = ai
	bA = aj
	bB = ak
	bC = al
	bD = am
	bE = an
	bF = ao
	bG = ap
	bH = aq
V:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(y == 5) != 0 {
		goto W
	}
X:
	fE = m.G1
	if fE == 0 {
		goto Y
	}
	bM = bp
Z:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(y == 6) != 0 {
		goto aa
	}
ab:
	fI = m.G1
	if fI == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 80
	cL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = cM
	az = c5
	bN = cN
	bO = cO
	aW = cP
	bP = cQ
	bQ = cR
	aX = cT
	bR = cS
	aY = cU
	aZ = cV
	a0 = cX
	a1 = cW
	a2 = cY
	a3 = cZ
	a4 = c0
	a5 = c1
	a6 = c2
	a7 = c3
	a8 = c4
	goto k
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = X
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = W
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 80
	m.StepsLeft = c
	return 0
l:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	y = dc
	goto m
n:
	de = m.G0
	bS = de - 16
	m.G0 = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bU = *(*int32)(unsafe.Add(a, uint32(b+100)))
	aA = base.B2i32(bT != bU)
	aB = bU
	z = bT
	u = bS
	goto o
p:
	if aA == 0 {
		goto ad
	}
	if z == 0 {
		goto ae
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if aB != ba+z {
		aC = z
		bb = ba
		goto d
	}
	if z != 0 {
		goto af
	}
ag:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bW
	dg = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aC = dg
	bb = bW
d:
	h = b + 52
	bX = aC
	i = b + 56
	g = aC
	bY = bb
	o = b + 84
	j = b + 96
	k = b + 48
	p = az | 131072
	q = b + 100
	r = b + 88
	s = b + 92
	t = b + 8
	goto q
ad:
	Z = b
	aa = az
	ab = aA
	C = 6
	ac = aW
	ad = aB
	ae = z
	af = aX
	ag = aY
	ah = aZ
	ai = a0
	aj = a1
	ak = a2
	al = a3
	am = a4
	an = a5
	ao = a6
	ap = a7
	aq = a8
	goto b
ae:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b+92))) = a9
	aC = a9
	bb = a9
	goto d
af:
	bV = *(*int32)(unsafe.Add(a, uint32(b+88)))
	base.MemoryCopy(m, bV, ba+bV, z)
	goto ag
s:
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	be = dj + dk
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = be
	dl = *(*int32)(unsafe.Add(a, uint32(i)))
	b5 = b4 + bd + bc
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b5
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = b5
	ar = be
	aE = b4 + di
	aF = dm
	aG = be + dl
	l = u + 8
	n = u + 12
	goto t
u:
	m.StepsLeft = c - 1
	do = Fn10510(m, aF, n, aG, l, aE, p)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		D = b
		E = h
		F = aD
		G = ar
		H = aE
		I = i
		J = g
		K = aF
		L = o
		N = j
		O = aG
		P = l
		Q = k
		R = p
		S = q
		T = r
		U = s
		V = t
		W = n
		X = 0
		goto a
	}
	v = do
	goto v
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = b7 + (b8 - ar)
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dr + (ar - b8)
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	dt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = ds + (dt - aD)
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	du = *(*int32)(unsafe.Add(a, uint32(b9+60)))
	if du == 0 {
		goto ah
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b9+48)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+32)))
	bf = dx
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if bf < aH {
		goto aj
	}
	x = aH
ak:
	if x != 0 {
		goto al
	}
	cf = aH
am:
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = dJ
	bh = x
	as = cf
	w = b7
	goto x
ah:
	bf = 0
	goto ai
aj:
	x = bf
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = dy + aH - x
	if x == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ca+60)))
	if dz == 0 {
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ca+48)))
	aI = *(*int32)(unsafe.Add(a, uint32(dA)))
	cc = 36
	cd = aI + cc
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+cc)))
	if 9 <= dC {
		goto an
	}
	ce = cd
ao:
	bg = aI + 32
	if x != 0 {
		goto ap
	}
aq:
	dG = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = dG - x
e:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dH - x
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x + dI
	cf = cb
	goto am
an:
	dD = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = dD
	goto ao
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(bg)))
	dF = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	base.MemoryCopy(m, cb, dE+(ce+dF)-x, x)
	goto aq
y:
	dL = m.G1
	if dL == 2 {
		goto ar
	}
	aJ = Y
as:
	dS = m.G1
	dT = m.G1
	if dT == 2 {
		goto at
	}
	cg = 0
au:
	if base.B2i32(dS == 0)|base.B2i32(cg == 0) != 0 {
		goto av
	}
	ch = aJ
aw:
	d2 = m.G1
	if d2 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = 1
	ed = m.G1
	if ed == ck {
		D = b
		E = h
		F = Y
		G = bh
		H = as
		I = i
		J = g
		K = v
		L = o
		N = j
		O = w
		P = l
		Q = k
		R = p
		S = q
		T = r
		U = s
		V = t
		W = n
		X = ck
		goto a
	}
	aK = cj
	goto z
ar:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aJ = dR
	goto as
ay:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + ci
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aJ
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + ci
	cj = 0
	goto f
at:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	cg = dZ
	goto au
av:
	m.StepsLeft = c - 1
	d0 = Fn10522(m, aJ)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto ay
	}
	ch = d0
	goto aw
ax:
	cj = ch
	goto f
A:
	if aK != 2 {
		Z = b
		aa = h
		ab = Y
		C = aK
		ac = as
		ad = i
		ae = g
		af = v
		ag = o
		ah = j
		ai = w
		aj = l
		ak = k
		al = p
		am = q
		an = r
		ao = s
		ap = t
		aq = n
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if ef == g {
		aL = g
		A = 2
		at = v - 3
		goto B
	}
	Z = b
	aa = h
	ab = Y
	C = 6
	ac = as
	ad = i
	ae = g
	af = v
	ag = o
	ah = j
	ai = w
	aj = l
	ak = k
	al = p
	am = q
	an = r
	ao = s
	ap = t
	aq = n
	goto b
C:
	switch at {
	case 0:
	case 1:
		Z = b
		aa = h
		ab = aL
		C = A
		ac = at
		ad = i
		ae = g
		af = v
		ag = o
		ah = j
		ai = w
		aj = l
		ak = k
		al = p
		am = q
		an = r
		ao = s
		ap = t
		aq = n
		goto b
	default:
		aP = aL
		aQ = at
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM != 0 {
		aP = g
		aQ = aM
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	cm = base.B2i32(cl < 0)
	if cl < 0 {
		bp = b
		bq = h
		br = cm
		bs = A
		bt = aM
		bu = i
		bv = g
		bw = v
		bx = o
		by = j
		bz = w
		bA = l
		bB = k
		bC = p
		bD = q
		bE = r
		bF = s
		bG = t
		bH = n
		goto V
	}
	bi = cm
	aN = aM
	goto D
E:
	m.StepsLeft = c - 1
	ei = Fn6327(m, b)
	a = m.M
	c = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		D = b
		E = h
		F = bi
		G = A
		H = aN
		I = i
		J = g
		K = v
		L = o
		N = j
		O = w
		P = l
		Q = k
		R = p
		S = q
		T = r
		U = s
		V = t
		W = n
		X = 2
		goto a
	}
	aO = ei
	goto F
G:
	el = base.B2i32(aO < 0)
	if aO < 0 {
		bj = el
		au = aN
		goto J
	}
	em = *(*int32)(unsafe.Add(a, uint32(j)))
	cn = em
	goto H
I:
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = aP
	bZ = A
	b0 = aQ
	bd = eo
	b1 = w
	b2 = l
	b3 = n
	goto r
K:
	bk = b + 84
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		Z = b
		aa = h
		ab = bj
		C = A
		ac = au
		ad = bk
		ae = g
		af = v
		ag = bl
		ah = j
		ai = w
		aj = l
		ak = k
		al = p
		am = q
		an = r
		ao = s
		ap = t
		aq = n
		goto b
	}
	co = b + 96
	eq = *(*int32)(unsafe.Add(a, uint32(co)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+88)))
	er = *(*int32)(unsafe.Add(a, uint32(b+92)))
	cp = eq + (bm + er)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cp
	es = *(*int32)(unsafe.Add(a, uint32(b+100)))
	aR = bm + es
	B = co
	av = u + 8
	aS = bm
	aw = bk
	ax = bl
	ay = cp
	goto L
M:
	bn = 0
	m.StepsLeft = c - 1
	eu = Fn10510(m, ax, bn, bn, av, aR, bn)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		D = aR
		E = B
		F = av
		G = aS
		H = au
		I = aw
		J = g
		K = v
		L = ax
		N = ay
		O = w
		P = l
		Q = k
		R = p
		S = q
		T = r
		U = s
		V = t
		W = n
		X = 3
		goto a
	}
	cq = eu
	goto N
O:
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ex + (ey - ay)
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	aT = ez
	goto P
Q:
	eB = m.G1
	if eB == 2 {
		goto az
	}
	aU = aT
aA:
	eI = m.G1
	if eI == 2 {
		goto aB
	}
	bo = 0
aC:
	eP = m.G1
	cr = 0
	if base.B2i32(eP == cr)|base.B2i32(bo == cr) != 0 {
		goto aD
	}
	aV = aU
aE:
	eS = m.G1
	if base.B2i32(eS == 0)&base.B2i32(aV == 2) != 0 {
		goto g
	}
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(bo == 1) != 0 {
		goto aF
	}
aG:
	eV = m.G1
	if eV == 0 {
		goto aH
	}
g:
	e6 = m.G1
	if e6 == 1 {
		D = aT
		E = B
		F = av
		G = aS
		H = au
		I = aw
		J = g
		K = v
		L = ax
		N = ay
		O = w
		P = l
		Q = k
		R = p
		S = q
		T = r
		U = s
		V = t
		W = n
		X = 4
		goto a
	}
	goto R
az:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aU = eH
	goto aA
h:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cu
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cv = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cv
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = ct
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + cv
	goto g
aB:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bo = eO
	goto aC
aD:
	m.StepsLeft = c - 1
	eQ = Fn10522(m, aU)
	a = m.M
	c = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ct = aU
		cu = 0
		goto h
	}
	aV = eQ
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn5257(m, aV)
	a = m.M
	c = m.StepsLeft
	cs = 1
	eU = m.G1
	if eU == cs {
		ct = aV
		cu = cs
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	e8 = base.B2i32(g == cw)
	if g == cw {
		goto aI
	}
	cx = 6
aJ:
	cy = e8
	cz = cx
	goto T
aI:
	cx = 2
	goto aJ
U:
	m.G0 = u + 16
	m.StepsLeft = c
	return C
W:
	bI = 0
	fb = m.G1
	if fb == 2 {
		goto aK
	}
	cB = bI
	cC = bI
aL:
	fi = m.G1
	if fi == 2 {
		goto aM
	}
	cD = bI
aN:
	fp = m.G1
	if fp == 0 {
		goto aO
	}
	bK = cB
	bL = cC
aP:
	fr = m.G1
	cF = 0
	if base.B2i32(fr == cF)|base.B2i32(cD == cF) != 0 {
		goto aQ
	}
aR:
	ft = m.G1
	if ft == 0 {
		goto aS
	}
i:
	fD = m.G1
	if fD == 1 {
		D = bp
		E = bq
		F = br
		G = bs
		H = bt
		I = bu
		J = bv
		K = bw
		L = bx
		N = by
		O = bz
		P = bA
		Q = bB
		R = bC
		S = bD
		T = bE
		U = bF
		V = bG
		W = bH
		X = 5
		goto a
	}
	goto X
aK:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(cA)))
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cB = fh
	cC = fg
	goto aL
aT:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bL
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bK
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	goto i
aM:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	cD = fo
	goto aN
aO:
	fq = m.G0
	bJ = fq - 16
	m.G0 = bJ
	m.StepsLeft = c - 1
	cE = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = cE
	bK = cE
	bL = bJ
	goto aP
aQ:
	m.StepsLeft = c - 1
	Fn10196(m, bK)
	a = m.M
	c = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto aT
	}
	goto aR
aS:
	m.G0 = bL + 16
	goto i
Y:
	fF = *(*int32)(unsafe.Add(a, _consts[61]))
	bM = fF
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn5083(m, bM, 27754704, 0)
	a = m.M
	c = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		D = bM
		E = bq
		F = br
		G = bs
		H = bt
		I = bu
		J = bv
		K = bw
		L = bx
		N = by
		O = bz
		P = bA
		Q = bB
		R = bC
		S = bD
		T = bE
		U = bF
		V = bG
		W = bH
		X = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dq, dr, ds, dt, du, A, dv, dw, dx, dy, dz, dA, dB, C, v int32
	var D, bP, bQ, p, r, dC, dD, dE, dF, dG, dH, dI, d, dJ, dK, aI int32
	var ae, e, dL, bR, bS, bT, aJ, aK, dM, bU, aL, dN, dO, dP, dQ, dR int32
	var aM, dS, dT, dU, w, bV, aN, dV, dW, dX, dY, dZ, d0, d1, aO, d2 int32
	var d3, bW, bX, d4, aP, aQ, d5, bY, aR, d6, d7, E, d8, aS, d9, ea int32
	var eb, ec, bZ, ed, b0, b1, ee, b2, b3, b4, ef, eg, eh, ei, ej, ek int32
	var aT, el, em, en, aU, eo, aV, ep, c, b5, eq, af, er, b6, es, b7 int32
	var et, b8, eu, b9, ag, H, ev, ca, x, ew, cb, aW, aX, ah, Q, ai int32
	var ex, cc, ey, ez, eA, I, eB, aY, cd, ce, aj, q, aZ, eC, cf, eD int32
	var eE, eF, eG, eH, eI, eJ, u, eK, eL, eM, eN, eO, eP, eQ, J, eR int32
	var a0, eS, eT, eU, eV, eW, cg, ch, a1, eX, ci, cj, eY, eZ, e0, e1 int32
	var ak, e2, ck, e3, e4, a2, e5, e6, e7, e8, al, e9, fa, fb, cl, fc int32
	var fd, a3, fe, ff, fg, R, S, fh, fi, fj, fk, fl, cm, fm, fn, fo int32
	var fp, fq, fr, fs, ft, am, an, ao, fu, fv, fw, K, fx, cn, fy, a4 int32
	var co, cp, fz, fA, a5, T, ap, y, fB, fC, z, fD, cq, fE, fF, fG int32
	var fH, fI, L, fJ, fK, fL, fM, fN, a6, a7, aq, U, cr, fO, fP, fQ int32
	var fR, fS, fT, fU, a8, fV, fW, cs, t, fX, ct, fY, fZ, ar, f0, cu int32
	var f1, f2, cv, f3, cw, f4, cx, cy, f5, f6, f7, f8, f9, ga, N, gb int32
	var gc, gd, cz, ge, s, gf, gg, cA, cB, cC, gh, cD, as, gi, gj, gk int32
	var gl, gm, gn, gp, gq, at, gr, gs, gt, gu, gv, gw, gx, gy, cE, cF int32
	var gz, gA, cG, gB, gC, gD, gE, gF, gG, cH, gH, gI, gJ, gK, gL, cI int32
	var gM, a9, gN, ba, au, av, gO, aw, gP, gQ, gR, cJ, V, cK, bb, gS int32
	var cL, cM, cN, cO, bc, bd, gT, gU, gV, ax, ay, gW, gX, gY, gZ, g0 int32
	var g1, be, g2, g3, g4, az, bf, bg, g5, g6, g7, g8, g9, ha, hb, bh int32
	var hc, cP, hd, he, bi, hf, cQ, hg, hh, cR, cS, hi, hj, hk, hl, hm int32
	var hn, bj, ho, hp, hq, hr, hs, bk, cT, cU, cV, ht, cW, F, aA, W int32
	var aB, hu, hv, cX, X, cY, cZ, hw, hx, hy, hz, hA, hB, c0, hC, hD int32
	var bl, bm, hE, hF, hG, hH, hI, hJ, hK, hL, c1, hM, hN, hO, hP, hQ int32
	var hR, hS, c2, hT, hU, hV, hW, hX, aC, hY, c3, c4, hZ, bn, h0, h1 int32
	var h2, h3, h4, bo, h5, h6, h7, Y, c5, c6, h8, h9, ia, ib, ic, id int32
	var ie, c7, ig, c8, ih, aD, aE, ii, c9, bp, ij, ik, G, il, bq, da int32
	var im, db, dc, in, io, ip, iq, ir, is, br, it, iu, iv, dd, iw, de int32
	var df, bs, ix, dg, bt, bu, bv, bw, bx, iy, iz, aF, iA, iB, iC, Z int32
	var aa, O, ab, ac, ad, iD, iE, iF, dh, by, bz, bA, bB, bC, iG, iH int32
	var aG, iI, iJ, iK, bD, bE, bF, bG, bH, bI, iL, bJ, iM, iN, iO, iP int32
	var iQ, di, iR, iS, dj, dk, iT, iU, iV, iW, iX, iY, iZ, dl, i0, i1 int32
	var bK, dm, bL, bM, i2, dn, i3, i4, i5, i6, i7, i8, i9, ja, do, jb int32
	var jc, jd, je, jf, jg, bN, jh, ji, jj, g, h, i, j, k, l, n int32
	var jk, jl, jm, jn, jo, jp, B, jq, jr, js int32
	var jt, aH, ju, dp, f, jv, bO, o int64
	P = 0
	dq = m.G1
	if dq == 2 {
		goto r
	}
	C = l0
	v = l1
	D = l2
	bP = P
	bQ = P
	p = P
	aH = 0
	r = P
s:
	dC = m.G1
	if dC == 2 {
		goto t
	}
	d = P
u:
	dJ = m.G1
	if dJ == 0 {
		goto v
	}
	ae = bP
	e = bQ
w:
	dL = m.G1
	if dL == 0 {
		goto x
	}
	aK = ae
y:
	dM = m.G1
	bU = 0
	if base.B2i32(dM == bU)|base.B2i32(d == bU) != 0 {
		goto z
	}
	aV = v
A:
	ep = m.G1
	if ep == 0 {
		goto B
	}
C:
	c = aV
	b5 = aK
D:
	eq = m.G1
	if eq != 0 {
		goto E
	}
	af = base.B2i32(D&1 == 0)
F:
	er = m.G1
	if af|er == 0 {
		goto G
	}
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	dp = aH
I:
	b8 = D
	f = dp
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	ag = b8
	H = af
L:
	ev = m.G1
	if ev == 0 {
		goto M
	}
	ah = C
	Q = ag
	ai = H
N:
	ex = m.G1
	if ah != 0 {
		goto O
	}
	cc = 1
P:
	if cc != 0 {
		goto Q
	}
R:
	eA = m.G1
	if eA == 0 {
		goto S
	}
	aj = ah
	q = Q
	aZ = ai
T:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
V:
	fs = m.G1
	if fs == 0 {
		goto W
	}
	am = aj
	an = aZ
	ao = r
X:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
	K = am
Z:
	fx = m.G1
	if fx == 0 {
		goto aa
	}
	T = an
	ap = p
	y = ao
ab:
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	z = ap
ad:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
	s = K
af:
	gf = m.G1
	if gf == 0 {
		goto ag
	}
	as = T
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
	a9 = s
aj:
	gN = m.G1
	if gN == 0 {
		V = a9
		cK = as
		bb = z
		goto ak
	}
	ba = a9
	au = as
	av = z
f:
	gO = m.G1
	if gO != 0 {
		goto al
	}
	aw = e + 288
am:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
	cJ = aw
ao:
	V = cJ
	cK = au
	bb = av
ak:
	gS = m.G1
	if gS == 0 {
		goto ap
	}
	cM = cK
aq:
	cN = V
	cO = c
	bc = cM
	bd = bb
ar:
	gT = m.G1
	if gT == 0 {
		goto as
	}
	ax = cN
	ay = cO
at:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	hs = m.G1
	if hs == 0 {
		goto aw
	}
	bk = ax
	cT = ay
	cU = bc
	cV = bd
ax:
	ht = m.G1
	if ht != 0 {
		goto ay
	}
	cW = int32(uint32(bk) >> 1)
az:
	F = cW
	aA = cT
	W = cU
	aB = cV
aA:
	hu = m.G1
	hv = m.G1
	if hv != 0 {
		goto aB
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+284))
	X = cX
	cY = base.B2i32(cX == 0)
aC:
	if cY != 0 {
		goto aD
	}
	cZ = 1
aE:
	if cZ != 0 {
		goto aF
	}
aG:
	hX = m.G1
	if hX == 0 {
		goto aH
	}
	aC = aA
aI:
	hY = m.G1
	if hY|aC == 0 {
		goto aJ
	}
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
	de = aC
aL:
	df = F
	bs = de
aM:
	ix = m.G1
	if ix == 0 {
		goto aN
	}
	dg = df
	bt = bs
	bu = X
	bv = W
	bw = aB
	bx = y
aO:
	iy = m.G1
	if iy == 0 {
		goto aP
	}
	aF = dg
aQ:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
aS:
	iC = m.G1
	if iC == 0 {
		goto aT
	}
	Z = aF
	aa = bt
	O = bu
	ab = bv
	ac = bw
	ad = bx
c:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
aV:
	iF = m.G1
	if iF == 0 {
		goto aW
	}
	dh = Z
	by = aa
	bz = O
	bA = ab
	bB = ac
	bC = ad
aX:
	iG = m.G1
	if iG == 0 {
		goto aY
	}
	aG = dh
aZ:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 13) != 0 {
		goto a0
	}
a1:
	iK = m.G1
	if iK == 0 {
		goto a2
	}
	bD = aG
	bE = by
	bF = bz
	bG = bA
	bH = bB
	bI = bC
a3:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 14) != 0 {
		goto a4
	}
a5:
	jf = m.G1
	if jf == 0 {
		goto a6
	}
	bN = bD
a7:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 15) != 0 {
		goto a8
	}
a9:
	jj = m.G1
	if jj == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 36
	du = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+20))
	jt = *(*int64)(unsafe.Add(a, uint32(A)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = dv
	v = dB
	D = dw
	bP = dx
	bQ = dy
	p = dz
	aH = jt
	r = dA
	goto s
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = n
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = l
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 36
	m.StepsLeft = b
	return 0
t:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	d = dI
	goto u
v:
	dK = m.G0
	aI = dK - 320
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+316)) = v
	ae = base.B2i32(v == 0)
	e = aI
	goto w
x:
	if ae != 0 {
		aJ = ae
		goto g
	}
	bR = v & 3
	if bR != 0 {
		aJ = bR
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = base.B2i32(bS&31 == 5)
	if bS&31 == 5 {
		c = v
		b5 = bT
		goto D
	}
	aJ = bT
g:
	aK = aJ
	goto y
z:
	aL = 0
	dN = m.G1
	if dN == 2 {
		goto bb
	}
	w = v
	bV = aL
	aN = aL
bc:
	dV = m.G1
	if dV == 2 {
		goto bd
	}
	aO = aL
be:
	d2 = m.G1
	if d2 == 0 {
		goto bf
	}
	aQ = bV
bg:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aO == bY) != 0 {
		goto bh
	}
	E = aQ
bi:
	d8 = m.G1
	if d8 != 0 {
		goto bj
	}
	aS = base.B2i32(E == 0)
bk:
	d9 = m.G1
	if d9 == 0 {
		goto bl
	}
bm:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aO == 1) != 0 {
		goto bn
	}
	b0 = E
bo:
	b1 = b0
bp:
	ee = m.G1
	if ee == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eo = m.G1
	if eo == 1 {
		g = C
		h = v
		i = D
		j = aK
		k = p
		o = aH
		l = r
		n = 0
		goto a
	}
	aV = aU
	goto A
bb:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aM)))
	dT = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	w = dS
	bV = dU
	aN = dT
	goto bc
h:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = b4
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = b3
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	aU = 0
	goto d
bd:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aO = d1
	goto be
bf:
	d3 = base.B2i32(w == 0)
	if w == 0 {
		aP = d3
		goto e
	}
	bW = w & 3
	if bW != 0 {
		aP = bW
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	d4 = base.B2i32(bX&31 != 5)
	if bX&31 != 5 {
		aP = d4
		goto e
	}
	aU = w
	goto d
e:
	aQ = aP
	goto bg
bh:
	aR = 0
	m.StepsLeft = b - 1
	d6 = Fn10885(m, w, 3473, aR, aR)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		b2 = aQ
		b3 = aN
		b4 = aR
		goto h
	}
	E = d6
	goto bi
bj:
	aS = aN
	goto bk
bl:
	if aS != 0 {
		goto i
	}
	if E&3 != 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if ea&31 == 5 {
		b1 = E
		goto bp
	}
i:
	goto bm
bn:
	m.StepsLeft = b - 1
	ec = Fn7642(m, w)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	ed = m.G1
	if ed == bZ {
		b2 = E
		b3 = aS
		b4 = bZ
		goto h
	}
	b0 = ec
	goto bo
bq:
	aU = b1
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(e)+316)) = aV
	goto C
E:
	af = b5
	goto F
G:
	b6 = D >> 1
	b8 = b6
	f = base.I64_extend_i32_s(b6)
	goto J
H:
	m.StepsLeft = b - 1
	ju = Fn7482(m, D)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	et = m.G1
	if et == b7 {
		g = C
		h = c
		i = D
		j = af
		k = p
		o = aH
		l = r
		n = b7
		goto a
	}
	dp = ju
	goto I
K:
	*(*int64)(unsafe.Add(a, uint32(e)+304)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ag = b9
	H = base.B2i32(b9 == 0)
	goto L
M:
	if H != 0 {
		dg = C
		bt = c
		bu = ag
		bv = H
		bw = p
		bx = r
		goto aO
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag - -64)))
	if ca != 0 {
		goto br
	}
	x = C
bs:
	ew = base.B2i32(x == 0)
	if x == 0 {
		Z = ew
		aa = c
		O = x
		ab = H
		ac = p
		ad = r
		goto c
	}
	cb = x & 3
	if cb != 0 {
		Z = cb
		aa = c
		O = x
		ab = H
		ac = p
		ad = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = aW & 2048
	if aX != 0 {
		Z = aW
		aa = c
		O = x
		ab = aX
		ac = p
		ad = r
		goto c
	}
	ah = base.B2i32(aW&16415 != 16389)
	Q = x
	ai = aX
	goto N
br:
	x = ca
	goto bs
O:
	cc = ex
	goto P
Q:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 2) != 0 {
		goto bt
	}
bu:
	goto R
bt:
	m.StepsLeft = b - 1
	Fn9568(m, Q)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		g = ah
		h = c
		i = Q
		j = ai
		k = p
		o = f
		l = r
		n = 2
		goto a
	}
	goto bu
S:
	I = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	eB = base.B2i32(I == 0)
	if I == 0 {
		dh = eB
		by = c
		bz = I
		bA = ai
		bB = p
		bC = r
		goto aX
	}
	aY = I + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	ce = base.B2i32(cd < 0)
	if cd < 0 {
		bD = aY
		bE = c
		bF = I
		bG = ce
		bH = p
		bI = r
		goto a3
	}
	aj = aY
	q = I
	aZ = ce
	goto T
U:
	cf = 0
	eD = m.G1
	if eD == 2 {
		goto bv
	}
	u = q
bw:
	eK = m.G1
	if eK == 2 {
		goto bx
	}
	J = cf
by:
	eR = m.G1
	if eR != 0 {
		goto bz
	}
	a0 = base.B2i32(u == 0)
bA:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto bB
	}
	if a0 != 0 {
		goto bC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if eU < 0 {
		a2 = u
		goto bD
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	if eV&2 == 0 {
		cl = u
		goto bE
	}
	eW = *(*int32)(unsafe.Add(a, uint32(u+56)))
	cg = base.B2i32(eW == 0)
bF:
	if cg != 0 {
		goto bG
	}
	ch = 1
bH:
	a1 = 0
	eX = m.G1
	if base.B2i32(eX == a1)|base.B2i32(J == a1) != 0 {
		goto bI
	}
	ci = a1
bJ:
	if ci != 0 {
		goto bK
	}
bL:
	eZ = m.G1
	if eZ == 0 {
		goto j
	}
bC:
	e0 = m.G1
	if e0 == 0 {
		goto bM
	}
	ak = u
bN:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(J == 1) != 0 {
		goto bO
	}
bP:
	e4 = m.G1
	if e4 == 0 {
		goto bQ
	}
	a2 = ak
bD:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(J == 2) != 0 {
		goto bR
	}
bS:
	e7 = m.G1
	if e7 == 0 {
		goto bT
	}
	al = a2
bU:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(J == 3) != 0 {
		goto bV
	}
bW:
	fb = m.G1
	if fb == 0 {
		goto bX
	}
	cl = al
bE:
	fc = m.G1
	if fc == 0 {
		goto bY
	}
	a3 = cl
bZ:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(J == 4) != 0 {
		goto b0
	}
b1:
	fg = m.G1
	if fg == 0 {
		goto b2
	}
j:
	fr = m.G1
	if fr == 1 {
		g = aj
		h = c
		i = q
		j = aZ
		k = p
		o = f
		l = r
		n = 3
		goto a
	}
	goto V
bv:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	u = eJ
	goto bw
b:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = S
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + cm
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = R
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + cm
	goto j
bx:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	J = eQ
	goto by
bz:
	a0 = cf
	goto bA
bB:
	cg = a0
	goto bF
bG:
	ch = eS
	goto bH
bI:
	ci = ch
	goto bJ
bK:
	cj = 1
	m.StepsLeft = b - 1
	Fn6314(m, u, cj)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == cj {
		R = u
		S = 0
		goto b
	}
	goto bL
bM:
	e1 = *(*int32)(unsafe.Add(a, _consts[61]))
	ak = e1
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5083(m, ak, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e3 = m.G1
	if e3 == ck {
		R = ak
		S = ck
		goto b
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	Fn10197(m)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		R = a2
		S = 2
		goto b
	}
	goto bS
bT:
	e8 = *(*int32)(unsafe.Add(a, _consts[61]))
	al = e8
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5083(m, al, 27754704, 0)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		R = al
		S = 3
		goto b
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	fd = *(*int32)(unsafe.Add(a, _consts[61]))
	a3 = fd
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5083(m, a3, 25249255, 0)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		R = a3
		S = 4
		goto b
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = q
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = ft
	am = e + 16
	an = e + 280
	ao = e + 284
	goto X
Y:
	m.StepsLeft = b - 1
	fv = Fn9585(m, c, am, 256, an, ao)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		g = am
		h = c
		i = q
		j = an
		k = p
		o = f
		l = ao
		n = 4
		goto a
	}
	K = fv
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = K
	cn = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = cn
	fy = m.G0
	a4 = fy - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	co = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(co+28)))
	fz = *(*int32)(unsafe.Add(a, uint32(cp+248)))
	if fz == 0 {
		goto b3
	}
	a5 = 2
b4:
	m.G0 = a4 + 16
	T = cn
	ap = base.B2i32(a5 == 2)
	y = a5
	goto ab
b3:
	fA = *(*int32)(unsafe.Add(a, uint32(cp+244)))
	a5 = fA
	goto b4
ac:
	if ap != 0 {
		ba = K
		au = T
		av = ap
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(q)))
	z = fC
	goto ad
ae:
	cq = 0
	fE = m.G1
	if fE == 2 {
		goto b5
	}
	a6 = y
	a7 = z
	bO = f
	aq = K
	U = T
	cr = cq
b6:
	fO = m.G1
	if fO == 2 {
		goto b7
	}
	a8 = cq
b8:
	fV = m.G1
	if fV == 0 {
		goto b9
	}
	t = cr
ca:
	fX = m.G1
	ct = 0
	if base.B2i32(fX == ct)|base.B2i32(a8 == ct) != 0 {
		goto cb
	}
	ar = aq
cc:
	f0 = m.G1
	if f0 == 0 {
		goto cd
	}
ce:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(a8 == 1) != 0 {
		goto cf
	}
	cw = U
cg:
	f4 = m.G1
	if f4 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ge = m.G1
	if ge == 1 {
		g = K
		h = c
		i = q
		j = T
		k = z
		o = f
		l = y
		n = 5
		goto a
	}
	s = cz
	goto af
b5:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 28
	fI = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	jv = *(*int64)(unsafe.Add(a, uint32(L)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(L)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a6 = fJ
	a7 = fN
	bO = jv
	aq = fK
	U = fL
	cr = fM
	goto b6
l:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = cy
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a6
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a7
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = t
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 28
	cz = 0
	goto k
b7:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	a8 = fU
	goto b8
b9:
	fW = m.G0
	cs = fW - 32
	m.G0 = cs
	t = cs
	goto ca
cb:
	m.StepsLeft = b - 1
	fY = Fn6639(m, aq, U, 128)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cx = aq
		cy = 0
		goto l
	}
	ar = fY
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = U
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	goto ce
cf:
	m.StepsLeft = b - 1
	f2 = Fn5301(m, 4356, t, 4353, ar)
	a = m.M
	b = m.StepsLeft
	cv = 1
	f3 = m.G1
	if f3 == cv {
		cx = ar
		cy = cv
		goto l
	}
	cw = f2
	goto cg
ch:
	m.G0 = t + 32
	cz = cw
	goto k
ag:
	gg = base.B2i32(s == 10)
	if s == 10 {
		ba = s
		au = gg
		av = z
		goto f
	}
	cA = 0
	cB = base.B2i32(s&1 == cA)
	if cB != cA {
		as = cB
		goto ah
	}
	cC = base.B2i32(0 <= s)
	if 0 <= s {
		bk = s
		cT = c
		cU = cC
		cV = z
		goto ax
	}
	gh = 28749812
	cD = 0 - s>>1
	*(*int32)(unsafe.Add(a, _consts[21])) = cD
	cN = cD
	cO = gh
	bc = cC
	bd = z
	goto ar
ai:
	gj = m.G1
	if gj == 2 {
		goto ci
	}
	at = s
cj:
	gr = m.G1
	gs = m.G1
	if gs == 2 {
		goto ck
	}
	cE = 0
cl:
	if base.B2i32(gr == 0)|base.B2i32(cE == 0) != 0 {
		goto cm
	}
	cG = at
cn:
	gB = m.G1
	if gB == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gM = m.G1
	if gM == 1 {
		g = s
		h = c
		i = q
		j = as
		k = z
		o = f
		l = y
		n = 6
		goto a
	}
	a9 = cI
	goto aj
ci:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	at = gq
	goto cj
cp:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = cF
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + cH
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = at
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cH
	cI = 0
	goto m
ck:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cE = gy
	goto cl
cm:
	cF = 0
	m.StepsLeft = b - 1
	gz = Fn7480(m, at, cF)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto cp
	}
	cG = gz
	goto cn
co:
	cI = cG
	goto m
al:
	aw = ba
	goto am
an:
	m.StepsLeft = b - 1
	gQ = Fn10212(m, q, 3311, aw, 2)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		g = aw
		h = c
		i = q
		j = au
		k = av
		o = f
		l = y
		n = 7
		goto a
	}
	cJ = gQ
	goto ao
ap:
	cL = base.B2i32(0 <= V)
	if 0 <= V {
		F = V
		aA = c
		W = cL
		aB = bb
		goto aA
	}
	cM = cL
	goto aq
as:
	gU = *(*int32)(unsafe.Add(a, _consts[21]))
	gV = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ax = gU
	ay = gV
	goto at
au:
	gX = m.G1
	if gX == 2 {
		goto cq
	}
	az = 25258386
	bf = ax
	bg = ay
cr:
	g5 = m.G1
	if g5 == 2 {
		goto cs
	}
	bh = 0
ct:
	hc = m.G1
	cP = 0
	if base.B2i32(hc == cP)|base.B2i32(bh == cP) != 0 {
		goto cu
	}
	bi = az
cv:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(bh == 1) != 0 {
		goto cw
	}
cx:
	hh = m.G1
	if hh == 0 {
		goto cy
	}
cz:
	hr = m.G1
	if hr == 1 {
		g = ax
		h = ay
		i = q
		j = bc
		k = bd
		o = f
		l = y
		n = 8
		goto a
	}
	goto av
cq:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 12
	g1 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(be)))
	g3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	az = g2
	bf = g3
	bg = g4
	goto cr
n:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cS
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cR
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bg
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 12
	goto cz
cs:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bh = hb
	goto ct
cu:
	m.StepsLeft = b - 1
	hd = Fn5219(m, az, bf, bg)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		cR = az
		cS = 0
		goto n
	}
	bi = hd
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5257(m, bi)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hg = m.G1
	if hg == cQ {
		cR = bi
		cS = cQ
		goto n
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cW = bk
	goto az
aB:
	X = q
	cY = W
	goto aC
aD:
	cZ = hu
	goto aE
aF:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 9) != 0 {
		goto cA
	}
cB:
	goto aG
cA:
	hx = m.G1
	if hx == 2 {
		goto cC
	}
	bl = aA
	bm = X
cD:
	hE = m.G1
	hF = m.G1
	if hF == 2 {
		goto cE
	}
	c1 = 0
cF:
	if base.B2i32(hE == 0)|base.B2i32(c1 == 0) != 0 {
		goto cG
	}
o:
	hW = m.G1
	if hW == 1 {
		g = F
		h = aA
		i = X
		j = W
		k = aB
		o = f
		l = y
		n = 9
		goto a
	}
	goto cB
cC:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 8
	hB = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(c0)))
	hD = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	bl = hC
	bm = hD
	goto cD
cH:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bl
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = bm
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 8
	goto o
cE:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	c1 = hL
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn9584(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto cH
	}
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 316
	aC = base.B2i32(1073741823 < uint32(F))
	goto aI
aJ:
	c3 = 1
	c4 = F << (uint(c3) % 32)
	df = c4
	bs = c4 | c3
	goto aM
aK:
	bn = 0
	h0 = m.G1
	if h0 == 2 {
		goto cI
	}
	Y = F
	c5 = bn
	c6 = bn
cJ:
	h8 = m.G1
	if h8 == 2 {
		goto cK
	}
	c7 = bn
cL:
	ig = m.G1
	if ig == 0 {
		goto cM
	}
	aD = c5
	aE = c6
cN:
	ii = m.G1
	c9 = 0
	if base.B2i32(ii == c9)|base.B2i32(c7 == c9) != 0 {
		goto cO
	}
	G = aD
cP:
	il = m.G1
	if il == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iw = m.G1
	if iw == 1 {
		g = F
		h = aC
		i = X
		j = W
		k = aB
		o = f
		l = y
		n = 10
		goto a
	}
	de = dd
	goto aL
cI:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	Y = h5
	c5 = h6
	c6 = h7
	goto cJ
cR:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Y
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aE
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 12
	dd = 0
	goto p
cK:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	c7 = ie
	goto cL
cM:
	c8 = Y >> 31
	ih = *(*int32)(unsafe.Add(a, _consts[62]))
	aD = ih
	aE = c8 ^ Y - c8
	goto cN
cO:
	bp = 1
	m.StepsLeft = b - 1
	ij = Fn4221(m, aD, bp, bp)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == bp {
		goto cR
	}
	G = ij
	goto cP
cQ:
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if bq&16384 != 0 {
		goto cS
	}
	im = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(im))) = aE
	db = bq
	dc = 1
cT:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = dc
	if Y < 0 {
		goto cU
	}
cV:
	dd = G
	goto p
cS:
	da = bq&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	db = da
	dc = aE
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(G))) = db & -8193
	goto cV
aN:
	m.G0 = e + 320
	m.StepsLeft = b
	return bs
aP:
	iz = *(*int32)(unsafe.Add(a, _consts[61]))
	aF = iz
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5083(m, aF, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		g = aF
		h = bt
		i = bu
		j = bv
		k = bw
		o = f
		l = bx
		n = 11
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn5227(m, O)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = Z
		h = aa
		i = O
		j = ab
		k = ac
		o = f
		l = ad
		n = 12
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	iH = *(*int32)(unsafe.Add(a, _consts[61]))
	aG = iH
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5083(m, aG, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = aG
		h = by
		i = bz
		j = bA
		k = bB
		o = f
		l = bC
		n = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bJ = 0
	iM = m.G1
	if iM == 2 {
		goto cW
	}
	dj = bJ
	dk = bJ
cX:
	iT = m.G1
	if iT == 2 {
		goto cY
	}
	dl = bJ
cZ:
	i0 = m.G1
	if i0 == 0 {
		goto c0
	}
	bL = dj
	bM = dk
c1:
	i2 = m.G1
	dn = 0
	if base.B2i32(i2 == dn)|base.B2i32(dl == dn) != 0 {
		goto c2
	}
c3:
	i4 = m.G1
	if i4 == 0 {
		goto c4
	}
q:
	je = m.G1
	if je == 1 {
		g = bD
		h = bE
		i = bF
		j = bG
		k = bH
		o = f
		l = bI
		n = 14
		goto a
	}
	goto a5
cW:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 8
	iQ = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(di)))
	iS = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dj = iS
	dk = iR
	goto cX
c5:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bM
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bL
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 8
	goto q
cY:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	dl = iZ
	goto cZ
c0:
	i1 = m.G0
	bK = i1 - 16
	m.G0 = bK
	m.StepsLeft = b - 1
	dm = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dm
	bL = dm
	bM = bK
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn10196(m, bL)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = bM + 16
	goto q
a6:
	jg = *(*int32)(unsafe.Add(a, _consts[61]))
	bN = jg
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5083(m, bN, 27754704, 0)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		g = bN
		h = bE
		i = bF
		j = bG
		k = bH
		o = f
		l = bI
		n = 15
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6477(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c6, c7, c8, c9, da, E, db, dc, dd, de, df, dg, n, bT, bU int32
	var R, t, bV, dh, di, dj, dk, dl, dm, dn, d, do, dp, bW, bX, aj int32
	var ak, z, dq, bY, s, dr, bZ, aY, aZ, al, l, am, ds, b0, a0, dt int32
	var b1, du, dv, an, b2, p, S, ao, dw, dx, ap, dy, dz, b3, dA, aq int32
	var dB, dC, dD, A, c, dE, T, dF, b4, dG, dH, dI, ar, dJ, dK, b5 int32
	var dL, b6, b7, b8, r, dM, a1, a2, a3, B, dN, dO, dP, F, dQ, dR int32
	var as, b9, dS, dT, ca, a4, cb, dU, dV, at, U, dW, V, dX, dY, dZ int32
	var d0, d1, G, d2, d3, d4, d5, d6, d7, au, av, aw, cc, a5, cd, d8 int32
	var d9, ea, eb, ec, ed, ee, a6, ef, eg, ce, ax, ay, eh, cf, ei, ej int32
	var W, ek, el, cg, ch, em, en, ci, eo, az, ep, cj, eq, ck, er, es int32
	var cl, et, cm, a7, eu, cn, co, ev, ew, ex, ey, ez, eA, H, eB, eC int32
	var eD, cp, eE, a8, eF, e, a9, q, o, eG, I, eH, ba, aA, eI, cq int32
	var eJ, eK, eL, bb, eM, aB, eN, cr, eO, eP, eQ, eR, eS, bc, eT, eU int32
	var eV, aC, bd, aD, eW, eX, eY, eZ, e0, e1, e2, be, e3, cs, e4, e5 int32
	var e6, ct, e7, e8, cu, e9, fa, fb, fc, fd, fe, bf, ff, fg, fh, cv int32
	var fi, cw, bg, J, fj, fk, fl, K, fm, fn, aE, cx, fo, fp, cy, bh int32
	var cz, fq, fr, aF, aG, fs, X, ft, fu, fv, fw, fx, L, fy, fz, fA int32
	var fB, fC, fD, aH, aI, aJ, cA, bi, cB, fE, fF, fG, fH, fI, fJ, fK int32
	var bj, fL, fM, cC, aK, aL, fN, cD, fO, fP, Y, fQ, fR, cE, cF, fS int32
	var fT, cG, fU, aM, fV, cH, fW, cI, fX, fY, cJ, fZ, cK, bk, f0, cL int32
	var cM, f1, f2, f3, f4, f5, f6, N, f7, f8, f9, cN, ga, cO, gb, u int32
	var v, w, x, y, gc, cP, bl, bm, bn, bo, gd, ge, aN, gf, gg, gh int32
	var Z, aa, O, ab, ac, gi, gj, gk, cQ, bp, bq, br, bs, gl, gm, aO int32
	var gn, gp, gq, cR, bt, bu, bv, aP, gr, gs, aQ, gt, gu, gv, gw, gx int32
	var gy, bw, gz, gA, gB, aR, bx, by, gC, gD, gE, gF, gG, gH, gI, bz int32
	var gJ, cS, gK, gL, bA, gM, cT, gN, gO, cU, cV, gP, gQ, gR, gS, gT int32
	var gU, bB, gV, gW, gX, gY, gZ, bC, aS, bD, bE, bF, g0, bG, g1, g2 int32
	var g3, g4, g5, bH, g6, g7, g8, C, cW, cX, g9, ha, hb, hc, hd, he int32
	var hf, aT, hg, hh, hi, hj, aU, ad, hk, cY, hl, hm, ae, hn, aV, ho int32
	var hp, hq, aW, hr, hs, cZ, ht, bI, hu, hv, hw, bJ, bK, bL, bM, hx int32
	var hy, hz, hA, hB, hC, bN, hD, hE, hF, hG, hH, c0, bO, bP, bQ, bR int32
	var hI, hJ, aX, hK, hL, hM, P, af, ag, ah, ai, hN, hO, hP, c1, c2 int32
	var c3, c4, c5, hQ, hR, bS, hS, hT, hU, f, g, h, i, j, k, hV int32
	var hW, hX, hY, hZ, h0, Q, h1, h2, h3 int32
	_, _ = e6, hs
	D = 0
	c6 = m.G1
	if c6 == 2 {
		goto p
	}
	n = l0
	bT = D
	bU = D
	R = D
	t = D
	bV = D
q:
	dh = m.G1
	if dh == 2 {
		goto r
	}
	d = D
s:
	do = m.G1
	if do == 0 {
		goto t
	}
	aj = bT
	ak = bU
	z = bV
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	al = aj
	l = ak
	am = R
w:
	ds = m.G1
	if al != 0 {
		goto x
	}
	b0 = 1
y:
	a0 = 0
	dt = m.G1
	if base.B2i32(dt == a0)|base.B2i32(d == a0) != 0 {
		goto z
	}
	b1 = a0
A:
	if b1 != 0 {
		goto B
	}
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	p = al
	S = am
	ao = t
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	ap = ao
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	aq = S
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	A = aq
	c = ap
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	T = n
M:
	dF = m.G1
	if T != 0 {
		goto N
	}
	b4 = 1
O:
	if b4 != 0 {
		goto P
	}
	b8 = T
	r = A
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	a3 = b8
	B = p
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	F = l
U:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	at = a3
	U = F
W:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	a8 = at
Y:
	eF = m.G1
	if eF == 0 {
		goto Z
	}
	e = a8
	a9 = B
	q = U
	o = r
aa:
	eG = m.G1
	if eG == 0 {
		goto ab
	}
	I = a9
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	aA = I
ae:
	eI = m.G1
	if aA != 0 {
		goto af
	}
	cq = 1
ag:
	if cq != 0 {
		goto ah
	}
ai:
	eL = m.G1
	if eL == 0 {
		goto aj
	}
	aB = aA
ak:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	cw = e
am:
	bg = cw
	J = aB
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
	K = q
ap:
	fm = m.G1
	if fm == 0 {
		goto aq
	}
	aF = bg
	aG = K
ar:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	cO = aF
at:
	gb = m.G1
	if gb == 0 {
		goto au
	}
av:
	u = cO
	v = J
	w = aG
	x = o
	y = c
b:
	gc = m.G1
	if gc == 0 {
		goto aw
	}
	cP = u
	bl = v
	bm = w
	bn = x
	bo = y
ax:
	gd = m.G1
	if gd == 0 {
		goto ay
	}
	aN = cP
az:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
aB:
	gh = m.G1
	if gh == 0 {
		goto aC
	}
	Z = aN
	aa = bl
	O = bm
	ab = bn
	ac = bo
c:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
aE:
	gk = m.G1
	if gk == 0 {
		goto aF
	}
	cQ = Z
	bp = aa
	bq = O
	br = ab
	bs = ac
aG:
	gl = m.G1
	if gl == 0 {
		goto aH
	}
	aO = cQ
aI:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	gq = m.G1
	if gq == 0 {
		goto aL
	}
	cR = aO
	bt = bp
	bu = bq
	bv = br
	aP = bs
aM:
	gr = m.G1
	if gr == 0 {
		goto aN
	}
	aQ = cR
aO:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 12) != 0 {
		goto aP
	}
aQ:
	gZ = m.G1
	if gZ == 0 {
		goto aR
	}
	bC = aQ
	aS = bt
	bD = bu
	bE = bv
	bF = aP
aS:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
aU:
	hH = m.G1
	if hH == 0 {
		goto aV
	}
	c0 = bC
	bO = aS
	bP = bD
	bQ = bE
	bR = bF
aW:
	hI = m.G1
	if hI == 0 {
		goto aX
	}
	aX = c0
aY:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 14) != 0 {
		goto aZ
	}
a0:
	hM = m.G1
	if hM == 0 {
		goto a1
	}
	P = aX
	af = bO
	ag = bP
	ah = bQ
	ai = bR
d:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
a3:
	hP = m.G1
	if hP == 0 {
		goto a4
	}
	c1 = P
	c2 = af
	c3 = ag
	c4 = ah
	c5 = ai
a5:
	hQ = m.G1
	if hQ == 0 {
		goto a6
	}
	bS = c1
a7:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 16) != 0 {
		goto a8
	}
a9:
	hU = m.G1
	if hU == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 24
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+16))
	de = *(*int32)(unsafe.Add(a, uint32(E)+20))
	df = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = db
	bT = dg
	bU = df
	R = dc
	t = dd
	bV = de
	goto q
a:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = k
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = z
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 24
	m.StepsLeft = b
	return 0
r:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	d = dn
	goto s
t:
	dp = m.G0
	bW = dp - 144
	m.G0 = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aj = base.B2i32(bX == 0)
	ak = bX
	z = bW
	goto u
v:
	if aj != 0 {
		cP = n
		bl = aj
		bm = ak
		bn = R
		bo = t
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ak - -64)))
	if bY != 0 {
		goto bb
	}
	s = n
bc:
	dr = base.B2i32(s == 0)
	if s == 0 {
		Z = n
		aa = dr
		O = s
		ab = R
		ac = t
		goto c
	}
	bZ = s & 3
	if bZ != 0 {
		Z = n
		aa = bZ
		O = s
		ab = R
		ac = t
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = aY & 2048
	if aZ != 0 {
		Z = n
		aa = aY
		O = s
		ab = aZ
		ac = t
		goto c
	}
	al = base.B2i32(aY&16415 != 16389)
	l = s
	am = aZ
	goto w
bb:
	s = bY
	goto bc
x:
	b0 = ds
	goto y
z:
	b1 = b0
	goto A
B:
	m.StepsLeft = b - 1
	Fn9568(m, l)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = n
		g = al
		h = l
		i = am
		j = t
		k = 0
		goto a
	}
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if an == 0 {
		cQ = n
		bp = an
		bq = l
		br = am
		bs = t
		goto aG
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	p = an
	S = b2
	ao = base.B2i32(b2 < 0)
	goto E
F:
	if ao != 0 {
		u = n
		v = p
		w = l
		x = S
		y = ao
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ap = dx
	goto G
H:
	m.StepsLeft = b - 1
	dz = Fn12476(m, S, z)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dA = m.G1
	if dA == b3 {
		f = n
		g = p
		h = l
		i = S
		j = ap
		k = b3
		goto a
	}
	aq = dz
	goto I
J:
	if aq < 0 {
		cR = n
		bt = p
		bu = l
		bv = aq
		aP = ap
		goto aM
	}
	dC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(p+12)))
	A = dD
	c = base.B2i32(dC&61440 != 49152)
	goto K
L:
	if c != 0 {
		e = n
		a9 = p
		q = l
		o = A
		goto aa
	}
	T = base.B2i32(A&2 == 0)
	goto M
N:
	b4 = dF
	goto O
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 2) != 0 {
		goto bd
	}
	ar = T
be:
	dJ = m.G1
	if dJ != 0 {
		goto bf
	}
	dK = base.B2i32(ar < 0)
	if ar < 0 {
		bC = dK
		aS = p
		bD = l
		bE = A
		bF = c
		goto aS
	}
	b5 = p + 12
	dL = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = b5
	b7 = dL
bg:
	b8 = b6
	r = b7
	goto Q
bd:
	m.StepsLeft = b - 1
	dH = Fn6309(m, p)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		f = T
		g = p
		h = l
		i = A
		j = c
		k = 2
		goto a
	}
	ar = dH
	goto be
bf:
	b6 = ar
	b7 = A
	goto bg
R:
	a1 = r & -3
	*(*int32)(unsafe.Add(a, uint32(p+12))) = a1
	a2 = r & 1
	if a2 != 0 {
		u = a2
		v = a1
		w = l
		x = r
		y = c
		goto b
	}
	a3 = a2
	B = a1
	goto S
T:
	m.StepsLeft = b - 1
	dO = Fn6355(m, l)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = a3
		g = B
		h = l
		i = r
		j = c
		k = 3
		goto a
	}
	F = dO
	goto U
V:
	dR = base.B2i32(F == 0)
	if F == 0 {
		u = dR
		v = B
		w = F
		x = r
		y = c
		goto b
	}
	as = F + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = base.B2i32(b9 == 0)
	if b9 == 0 {
		u = dS
		v = B
		w = as
		x = r
		y = c
		goto b
	}
	dT = m.G0
	ca = 16
	a4 = dT - ca
	m.G0 = a4
	m.StepsLeft = b - 1
	cb = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cb
	dU = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	*(*int32)(unsafe.Add(a, uint32(dU+144))) = 2
	m.G0 = a4 + ca
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	at = dV
	U = as
	goto W
X:
	V = 0
	dX = m.G1
	if dX == 2 {
		goto bh
	}
	au = at
	av = z
	aw = V
	cc = V
	a5 = V
	cd = V
bi:
	d8 = m.G1
	if d8 == 2 {
		goto bj
	}
	a6 = V
bk:
	ef = m.G1
	if ef == 0 {
		goto bl
	}
	ax = cc
	ay = cd
bm:
	eh = m.G1
	cf = 0
	if base.B2i32(eh == cf)|base.B2i32(a6 == cf) != 0 {
		goto bn
	}
	W = aw
bo:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto bp
	}
	cg = base.B2i32(W == 2)
bq:
	if cg != 0 {
		goto br
	}
	ch = 1
bs:
	if ch == 0 {
		a7 = ax
		goto f
	}
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(a6 == 1) != 0 {
		goto bt
	}
	az = a5
bu:
	ep = m.G1
	if ep == 0 {
		goto bv
	}
	cm = ax
bw:
	a7 = cm
f:
	eu = m.G1
	if eu == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eE = m.G1
	if eE == 1 {
		f = at
		g = B
		h = U
		i = r
		j = c
		k = 4
		goto a
	}
	a8 = cp
	goto Y
bh:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	au = d2
	av = d7
	aw = d3
	cc = d4
	a5 = d6
	cd = d5
	goto bi
h:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = co
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a5
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 24
	cp = 0
	goto g
bj:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a6 = ee
	goto bk
bl:
	eg = m.G0
	ce = eg - 16
	m.G0 = ce
	ax = 0
	ay = ce
	goto bm
bn:
	m.StepsLeft = b - 1
	ei = Fn8238(m, au, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		cn = aw
		co = 0
		goto h
	}
	W = ei
	goto bo
bp:
	cg = au
	goto bq
br:
	ch = ek
	goto bs
bt:
	m.StepsLeft = b - 1
	en = Fn5128(m, W, 27860204)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eo = m.G1
	if eo == ci {
		cn = W
		co = ci
		goto h
	}
	az = en
	goto bu
bv:
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	if av != 0 {
		goto by
	}
bz:
	ck = -1
	if cj == ck {
		goto bA
	}
	m.StepsLeft = b - 1
	cl = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cl
	et = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	*(*int32)(unsafe.Add(a, uint32(et+144))) = W
	cm = cj
	goto bw
by:
	eq = *(*int32)(unsafe.Add(a, uint32(az+4)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eq
	goto bz
bA:
	er = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	es = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(es))) = er
	a7 = ck
	goto f
bx:
	m.G0 = ay + 16
	cp = a7
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	u = a8
	v = B
	w = U
	x = r
	y = c
	goto b
ab:
	if o&33 == 1 {
		c0 = e
		bO = a9
		bP = q
		bQ = o
		bR = c
		goto aW
	}
	I = base.B2i32(e == q)
	goto ac
ad:
	if I != 0 {
		bg = e
		J = I
		goto an
	}
	if e == 0 {
		P = e
		af = I
		ag = q
		ah = o
		ai = c
		goto d
	}
	if e&3 != 0 {
		P = e
		af = I
		ag = q
		ah = o
		ai = c
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba&2048 != 0 {
		P = e
		af = ba
		ag = q
		ah = o
		ai = c
		goto d
	}
	aA = base.B2i32(ba&16415 != 16389)
	goto ae
af:
	cq = eI
	goto ag
ah:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 5) != 0 {
		goto bB
	}
bC:
	goto ai
bB:
	m.StepsLeft = b - 1
	Fn9568(m, e)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		f = e
		g = aA
		h = q
		i = o
		j = c
		k = 5
		goto a
	}
	goto bC
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bb == 0 {
		c1 = e
		c2 = bb
		c3 = q
		c4 = o
		c5 = c
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bb - -64))) = 0
	eM = *(*int32)(unsafe.Add(a, _consts[63]))
	aB = eM
	goto ak
al:
	cr = 2
	eO = m.G1
	if eO == cr {
		goto bD
	}
	aC = e
	bd = aB
	aD = cr
bE:
	eW = m.G1
	if eW == 2 {
		goto bF
	}
	be = 0
bG:
	e3 = m.G1
	cs = 0
	if base.B2i32(e3 == cs)|base.B2i32(be == cs) != 0 {
		goto bH
	}
bI:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(be == 1) != 0 {
		goto bJ
	}
bK:
	e8 = m.G1
	if e8 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fi = m.G1
	if fi == 1 {
		f = e
		g = aB
		h = q
		i = o
		j = c
		k = 6
		goto a
	}
	cw = cv
	goto am
bD:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bc)))
	eU = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aC = eT
	bd = eU
	aD = eV
	goto bE
j:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cu
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aC
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = aD
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	cv = 0
	goto i
bF:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	be = e2
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn10709(m, aC)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		cu = 0
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	e6 = Fn10713(m, aC, bd, aD)
	a = m.M
	b = m.StepsLeft
	ct = 1
	e7 = m.G1
	if e7 == ct {
		cu = ct
		goto j
	}
	goto bK
bL:
	cv = aD
	goto i
ao:
	m.StepsLeft = b - 1
	fk = Fn6355(m, q)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = bg
		g = J
		h = q
		i = o
		j = c
		k = 7
		goto a
	}
	K = fk
	goto ap
aq:
	fn = base.B2i32(K == 0)
	if K == 0 {
		u = fn
		v = J
		w = K
		x = o
		y = c
		goto b
	}
	aE = K + 16
	cx = *(*int32)(unsafe.Add(a, uint32(aE)))
	fo = base.B2i32(cx == 0)
	if cx == 0 {
		u = fo
		v = J
		w = aE
		x = o
		y = c
		goto b
	}
	fp = m.G0
	cy = 16
	bh = fp - cy
	m.G0 = bh
	m.StepsLeft = b - 1
	cz = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cz
	fq = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	*(*int32)(unsafe.Add(a, uint32(fq+144))) = 2
	m.G0 = bh + cy
	fr = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = fr
	aG = aE
	goto ar
as:
	X = 0
	ft = m.G1
	if ft == 2 {
		goto bM
	}
	aH = aF
	aI = z
	aJ = X
	cA = X
	bi = X
	cB = X
bN:
	fE = m.G1
	if fE == 2 {
		goto bO
	}
	bj = X
bP:
	fL = m.G1
	if fL == 0 {
		goto bQ
	}
	aK = cA
	aL = cB
bR:
	fN = m.G1
	cD = 0
	if base.B2i32(fN == cD)|base.B2i32(bj == cD) != 0 {
		goto bS
	}
	Y = aJ
bT:
	fQ = m.G1
	fR = m.G1
	if fR != 0 {
		goto bU
	}
	cE = base.B2i32(Y == 2)
bV:
	if cE != 0 {
		goto bW
	}
	cF = 1
bX:
	if cF == 0 {
		bk = aK
		goto k
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(bj == 1) != 0 {
		goto bY
	}
	aM = bi
bZ:
	fV = m.G1
	if fV == 0 {
		goto b0
	}
	cK = aK
b1:
	bk = cK
k:
	f0 = m.G1
	if f0 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ga = m.G1
	if ga == 1 {
		f = aF
		g = J
		h = aG
		i = o
		j = c
		k = 8
		goto a
	}
	cO = cN
	goto at
bM:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 24
	fx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	fz = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(L)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = fy
	aI = fD
	aJ = fz
	cA = fA
	bi = fC
	cB = fB
	goto bN
m:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cM
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bi
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 24
	cN = 0
	goto l
bO:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bj = fK
	goto bP
bQ:
	fM = m.G0
	cC = fM - 16
	m.G0 = cC
	aK = 0
	aL = cC
	goto bR
bS:
	m.StepsLeft = b - 1
	fO = Fn8238(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		cL = aJ
		cM = 0
		goto m
	}
	Y = fO
	goto bT
bU:
	cE = aH
	goto bV
bW:
	cF = fQ
	goto bX
bY:
	m.StepsLeft = b - 1
	fT = Fn5128(m, Y, 27860204)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fU = m.G1
	if fU == cG {
		cL = Y
		cM = cG
		goto m
	}
	aM = fT
	goto bZ
b0:
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aI != 0 {
		goto b3
	}
b4:
	cI = -1
	if cH == cI {
		goto b5
	}
	m.StepsLeft = b - 1
	cJ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cJ
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	*(*int32)(unsafe.Add(a, uint32(fZ+144))) = Y
	cK = cH
	goto b1
b3:
	fW = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fW
	goto b4
b5:
	fX = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	fY = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fY))) = fX
	bk = cI
	goto k
b2:
	m.G0 = aL + 16
	cN = bk
	goto l
au:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	goto av
aw:
	m.G0 = z + 144
	m.StepsLeft = b
	return 2
ay:
	ge = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = ge
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5083(m, aN, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		f = aN
		g = bl
		h = bm
		i = bn
		j = bo
		k = 9
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5227(m, O)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		f = Z
		g = aa
		h = O
		i = ab
		j = ac
		k = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gm = *(*int32)(unsafe.Add(a, _consts[61]))
	aO = gm
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5083(m, aO, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		f = aO
		g = bp
		h = bq
		i = br
		j = bs
		k = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gs = *(*int32)(unsafe.Add(a, _consts[21]))
	aQ = gs
	goto aO
aP:
	gu = m.G1
	if gu == 2 {
		goto b6
	}
	aR = 25185349
	bx = aQ
	by = aP
b7:
	gC = m.G1
	if gC == 2 {
		goto b8
	}
	bz = 0
b9:
	gJ = m.G1
	cS = 0
	if base.B2i32(gJ == cS)|base.B2i32(bz == cS) != 0 {
		goto ca
	}
	bA = aR
cb:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(bz == 1) != 0 {
		goto cc
	}
cd:
	gO = m.G1
	if gO == 0 {
		goto ce
	}
cf:
	gY = m.G1
	if gY == 1 {
		f = aQ
		g = bt
		h = bu
		i = bv
		j = aP
		k = 12
		goto a
	}
	goto aQ
b6:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bw)))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aR = gz
	bx = gA
	by = gB
	goto b7
n:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cV
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cU
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = by
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 12
	goto cf
b8:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bz = gI
	goto b9
ca:
	m.StepsLeft = b - 1
	gK = Fn5219(m, aR, bx, by)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cU = aR
		cV = 0
		goto n
	}
	bA = gK
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5257(m, bA)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gN = m.G1
	if gN == cT {
		cU = bA
		cV = cT
		goto n
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bG = 0
	g1 = m.G1
	if g1 == 2 {
		goto cg
	}
	C = aS
	cW = bG
	cX = bG
ch:
	g9 = m.G1
	if g9 == 2 {
		goto ci
	}
	aT = bG
cj:
	hg = m.G1
	if hg == 0 {
		goto ck
	}
	aU = cW
	ad = cX
cl:
	hk = m.G1
	cY = 0
	if base.B2i32(hk == cY)|base.B2i32(aT == cY) != 0 {
		goto cm
	}
	ae = aU
cn:
	hn = m.G1
	if hn != 0 {
		goto co
	}
	aV = base.B2i32(ad != 64)
cp:
	ho = m.G1
	if ho == 0 {
		goto cq
	}
	aW = C
cr:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aT == 1) != 0 {
		goto cs
	}
ct:
	bI = aW
o:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aT == 2) != 0 {
		goto cu
	}
cv:
	hw = m.G1
	if hw == 0 {
		goto cw
	}
cx:
	hG = m.G1
	if hG == 1 {
		f = bC
		g = aS
		h = bD
		i = bE
		j = bF
		k = 13
		goto a
	}
	goto aU
cg:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 12
	g5 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	C = g6
	cW = g8
	cX = g7
	goto ch
e:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = bM
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bK
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 12
	goto cx
ci:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aT = hf
	goto cj
ck:
	m.StepsLeft = b - 1
	hh = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aU = hj
	ad = hi
	goto cl
cm:
	m.StepsLeft = b - 1
	hl = Fn5219(m, 25258433, ad, aU)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bJ = C
		bK = aU
		bL = ad
		bM = 0
		goto e
	}
	ae = hl
	goto cn
co:
	aV = ad
	goto cp
cq:
	if aV != 0 {
		bI = C
		goto o
	}
	hp = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if hp&131072 == 0 {
		bI = C
		goto o
	}
	hq = *(*int32)(unsafe.Add(a, _consts[64]))
	aW = hq
	goto cr
cs:
	m.StepsLeft = b - 1
	hs = Fn10712(m, ae, aW, 27)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	ht = m.G1
	if ht == cZ {
		bJ = aW
		bK = ae
		bL = aV
		bM = cZ
		goto e
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn5257(m, ae)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		bJ = bI
		bK = ae
		bL = aV
		bM = 2
		goto e
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	hJ = *(*int32)(unsafe.Add(a, _consts[61]))
	aX = hJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5083(m, aX, 25249278, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		f = aX
		g = bO
		h = bP
		i = bQ
		j = bR
		k = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn5227(m, P)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		f = P
		g = af
		h = ag
		i = ah
		j = ai
		k = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	hR = *(*int32)(unsafe.Add(a, _consts[61]))
	bS = hR
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5083(m, bS, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		f = bS
		g = c2
		h = c3
		i = c4
		j = c5
		k = 16
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dk, dl, dm, dn, do, d, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, c, X, L, bM, bd, av, aw int32
	var ax, C, bN, G, H, I, J, V, z, A, B, dH, dI, dJ, dK, dL int32
	var dM, dN, g, dO, bO, bP, be, ay, dP, bQ, bR, dQ, dR, dS, dT, dU int32
	var bS, dV, dW, az, bT, dX, bf, dY, dZ, d0, d1, d2, d3, d4, d5, bU int32
	var d6, d7, bg, d8, bV, d9, ea, bh, eb, ec, ed, ee, ef, eg, bW, eh int32
	var ei, ej, bX, ek, aA, el, aB, em, bY, en, eo, ep, eq, er, es, et int32
	var ag, eu, ev, ew, ex, ey, ez, eA, bZ, eB, eC, eD, b0, b1, bi, eE int32
	var b2, bj, eF, eG, b3, eH, eI, eJ, eK, eL, eM, b4, eN, eO, eP, eQ int32
	var eR, b5, b6, eS, Y, eT, b7, aC, eU, eV, eW, b8, eX, eY, eZ, e0 int32
	var ah, e1, b9, Z, aa, e2, ca, cb, bk, cc, cd, aD, e3, ce, e4, e5 int32
	var e6, e7, e8, aE, N, D, O, P, e9, cf, fa, fb, fc, fd, fe, ai int32
	var ff, fg, fh, fi, fj, bl, bm, bn, bo, bp, fk, fl, fm, fn, fo, fp int32
	var fq, bq, fr, cg, fs, ft, aF, fu, ch, fv, fw, ci, cj, fx, fy, fz int32
	var fA, fB, fC, aj, fD, fE, fF, ck, fG, ak, fH, fI, fJ, fK, aG, fL int32
	var fM, fN, E, fO, fP, al, fQ, cl, fR, fS, fT, br, fU, ab, fV, fW int32
	var aH, fX, aI, fY, fZ, f0, f1, f2, am, f3, f4, f5, f6, f7, W, an int32
	var cm, cn, co, f8, f9, ga, gb, gc, gd, ge, aJ, gf, gg, cp, cq, ao int32
	var aK, ap, gh, cr, gi, cs, gj, gk, aL, gl, gm, gn, aM, bs, gp, ac int32
	var gq, gr, ct, gs, bt, gt, cu, gu, gv, gw, cv, gx, bu, gy, cw, aN int32
	var gz, bv, bw, bx, gA, gB, gC, gD, gE, gF, aq, gG, gH, gI, cx, gJ int32
	var by, gK, bz, gL, gM, aO, gN, gO, gP, gQ, gR, gS, cy, gT, gU, aP int32
	var bA, gV, gW, gX, gY, gZ, g0, g1, g2, cz, cA, bB, g3, g4, cB, g5 int32
	var g6, g7, g8, g9, ha, hb, cC, hc, hd, he, cD, hf, F, hg, hh, aQ int32
	var cE, cF, cG, bC, cH, hi, hj, cI, cJ, aR, aS, aT, K, S, T, Q int32
	var U, hk, cK, hl, hm, hn, ho, hp, cL, hq, hr, aU, cM, hs, ht, hu int32
	var hv, hw, hx, hy, cN, hz, hA, bD, hB, cO, hC, hD, cP, hE, hF, hG int32
	var hH, hI, hJ, hK, cQ, hL, hM, hN, cR, hO, R, hP, hQ, aV, hR, cS int32
	var cT, ar, as, cU, ad, at, cV, cW, hS, hT, cX, cY, hU, hV, aW, ae int32
	var af, hW, cZ, hX, hY, hZ, h0, h1, aX, h2, h3, h4, h5, aY, bE, bF int32
	var c0, h6, h7, h8, h9, ia, ib, ic, c1, id, ie, bG, ig, c2, ih, ii int32
	var c3, ij, ik, il, im, in, io, ip, aZ, iq, ir, is, c4, it, a0, iu int32
	var iv, iw, c5, ix, c6, bH, a1, c7, c8, c9, da, db, bI, a2, a3, a4 int32
	var a5, a6, a7, iy, iz, a8, au, iA, dc, iB, iC, iD, iE, iF, a9, iG int32
	var iH, iI, iJ, ba, bJ, bK, dd, iK, iL, iM, iN, iO, iP, iQ, de, iR int32
	var iS, bL, iT, df, iU, iV, dg, iW, iX, iY, iZ, i0, i1, i2, bb, i3 int32
	var i4, i5, dh, i6, bc, i7, i8, i9, di, dj, ja, jb, jc, jd, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x, y, je int32
	var jf, jg, jh, ji, jj, e, jk, jl, jm int32
	_, _, _ = eZ, i8, jb
	f = 0
	dk = m.G1
	if dk == 2 {
		goto q
	}
	c = l0
	X = l1
	L = l2
	bM = f
	bd = f
	av = f
	aw = f
	ax = f
	C = f
	bN = f
	G = f
	H = f
	I = f
	J = f
	V = f
	z = f
	A = f
	B = f
r:
	dH = m.G1
	if dH == 2 {
		goto s
	}
	g = f
t:
	dO = m.G1
	if dO == 0 {
		goto u
	}
	be = bM
	ay = bN
v:
	dP = m.G1
	bQ = 0
	if base.B2i32(dP == bQ)|base.B2i32(g == bQ) != 0 {
		goto w
	}
	aA = be
x:
	el = m.G1
	if el == 0 {
		goto y
	}
	aB = bd
z:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	Y = aA
B:
	eT = m.G1
	if eT == 0 {
		goto C
	}
	aE = Y
	N = aB
	D = av
	O = aw
	P = ax
D:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ak = aE
F:
	fH = m.G1
	if fH == 0 {
		goto G
	}
H:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aG = ak
J:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	E = V
L:
	fO = m.G1
	if fO == 0 {
		goto M
	}
	al = aG
N:
	fQ = m.G1
	if al != 0 {
		goto O
	}
	cl = 1
P:
	if cl != 0 {
		goto Q
	}
	ab = al
R:
	fV = m.G1
	if fV == 0 {
		goto S
	}
	aH = L
T:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
	by = aH
V:
	gK = m.G1
	if gK != 0 {
		goto W
	}
	bz = base.B2i32(by == 0)
X:
	gL = m.G1
	if gL == 0 {
		goto Y
	}
	aO = bz
Z:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	F = P
ab:
	hg = m.G1
	if hg == 0 {
		goto ac
	}
	aR = aO
	aS = ab
	aT = N
	K = O
	S = G
	T = H
	Q = I
	U = J
ad:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
	R = C
af:
	hP = m.G1
	if hP == 0 {
		goto ag
	}
	aV = aR
ah:
	hR = m.G1
	if hR == 0 {
		goto ai
	}
	cS = aS
	cT = aT
	ar = z
	as = A
aj:
	cU = aV
	ad = cS
	at = cT
	cV = D
	cW = B
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = m.G1
	if hS == 0 {
		goto al
	}
	aW = cU
	ae = cV
	af = cW
am:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	a0 = aW
ao:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
	c5 = a0
aq:
	ix = m.G1
	if ix == 0 {
		goto ar
	}
	c9 = c5
	da = ad
	db = at
as:
	bI = c9
	a2 = da
	a3 = db
	a4 = ae
	a5 = ar
	a6 = as
	a7 = af
at:
	iy = m.G1
	if iy == 0 {
		goto au
	}
	a8 = c
	au = bI
av:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(g == 11) != 0 {
		goto aw
	}
	bc = a8
ax:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(g == 12) != 0 {
		goto ay
	}
az:
	di = bc
	dj = au
aA:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
b:
	jd = m.G1
	if jd == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 72
	do = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	du = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = dp
	X = dG
	L = dq
	bM = dr
	bd = ds
	av = dt
	aw = du
	ax = dv
	C = dx
	bN = dw
	G = dy
	H = dz
	I = dA
	J = dB
	V = dC
	z = dD
	A = dE
	B = dF
	goto r
a:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = y
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = x
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 72
	m.StepsLeft = b
	return 0
s:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	g = dN
	goto t
u:
	bO = m.G0
	bP = bO - 16
	m.G0 = bP
	be = bO
	ay = bP
	goto v
w:
	bR = 0
	dQ = m.G1
	if dQ == 2 {
		goto aD
	}
	az = X
	bT = bR
aE:
	dX = m.G1
	if dX != 0 {
		goto aF
	}
	bf = 0
aG:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aH
	}
	bU = bR
aI:
	if base.B2i32(dY == 0)|base.B2i32(bU == 0) != 0 {
		goto aJ
	}
	bg = az
aK:
	d8 = m.G1
	if d8 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ek = m.G1
	if ek == 1 {
		h = c
		i = L
		j = be
		k = bd
		l = av
		n = aw
		o = ax
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 0
		goto a
	}
	aA = bX
	goto x
aM:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = az
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bf
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bX = 0
	goto f
aD:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bS)))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	az = dV
	bT = dW
	goto aE
aF:
	bf = bT
	goto aG
aH:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bU = d5
	goto aI
aJ:
	m.StepsLeft = b - 1
	d6 = Fn4608(m, az)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aM
	}
	bg = d6
	goto aK
aL:
	if bg < 0 {
		bh = bf
		goto g
	}
	bV = bg & 16777215
	d9 = *(*int32)(unsafe.Add(a, _consts[49]))
	if d9 <= bV {
		bh = 0
		goto g
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[50])))
	bh = ea
g:
	bX = bh
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = X
	*(*int32)(unsafe.Add(a, uint32(c+108))) = aA
	aB = c + 28
	goto z
A:
	bY = 0
	en = m.G1
	if en == 2 {
		goto aN
	}
	ag = X
aO:
	eu = m.G1
	if eu == 2 {
		goto aP
	}
	bZ = bY
aQ:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto aR
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	b0 = eD & 8
aS:
	if b0 != 0 {
		goto aT
	}
	b1 = 1
aU:
	bi = 0
	eE = m.G1
	if base.B2i32(eE == bi)|base.B2i32(bZ == bi) != 0 {
		goto aV
	}
	b2 = bi
aW:
	if b2 != 0 {
		goto aX
	}
	b3 = ag
aY:
	eH = m.G1
	if eH == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b6 = 1
	eS = m.G1
	if eS == b6 {
		h = c
		i = L
		j = aA
		k = aB
		l = av
		n = aw
		o = ax
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = b6
		goto a
	}
	Y = b5
	goto B
aN:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ag = et
	goto aO
a0:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bj
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + b4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = ag
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + b4
	b5 = 0
	goto h
aP:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bZ = eA
	goto aQ
aR:
	b0 = bY
	goto aS
aT:
	b1 = eB
	goto aU
aV:
	b2 = b1
	goto aW
aX:
	bj = 0
	m.StepsLeft = b - 1
	eF = Fn9531(m, bj, ag, bj)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a0
	}
	b3 = eF
	goto aY
aZ:
	b5 = b3
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(aB))) = Y
	b7 = Y + 16
	aC = c + 8
	eU = *(*int32)(unsafe.Add(a, uint32(aC)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if eV&32 != 0 {
		goto a1
	}
	b8 = b7
a2:
	eX = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	m.StepsLeft = b - 1
	Fn12289(m, eU+8, b8, eX)
	a = m.M
	b = m.StepsLeft
	eY = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	eZ = Fn11884(m, 25340668, 3, eY+40)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ah
	e1 = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	if uint32(e1) < 4 {
		aD = -1
		goto c
	}
	b9 = ah + 104
	m.StepsLeft = b - 1
	Fn10201(m, b9)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	aa = *(*int32)(unsafe.Add(a, uint32(ah+100)))
	e2 = base.B2i32(uint32(aa) <= uint32(Z))
	if e2 == 0 {
		goto a3
	}
	ca = (Z-aa)>>2 + 1
a4:
	cb = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	bk = int32(uint32(cb) >> 2)
	if bk != 0 {
		goto a5
	}
a6:
	if uint32(aa) <= uint32(Z) {
		goto a7
	}
	cd = (aa - Z) >> 2
a8:
	aD = (bk + 1073739776 - cd) << 2
c:
	*(*int32)(unsafe.Add(a, uint32(e0+28))) = aD
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = c + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = e7
	N = e8
	D = e3
	O = c + 4
	P = e5
	goto D
a1:
	eW = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = eW
	goto a2
a3:
	ca = (aa - Z) >> 2
	goto a4
a5:
	cc = 0
	if uint32(cb) < 8196 {
		aD = cc
		goto c
	}
	if uint32(bk-2048) < uint32(ca) {
		aD = cc
		goto c
	}
	goto a6
a7:
	cd = (Z-aa)>>2 + 1
	goto a8
E:
	cf = 0
	fa = m.G1
	if fa == 2 {
		goto a9
	}
	bl = D
	bm = P
	bn = aE
	bo = N
	bp = cf
ba:
	fk = m.G1
	if fk == 2 {
		goto bb
	}
	bq = cf
bc:
	fr = m.G1
	cg = 0
	if base.B2i32(fr == cg)|base.B2i32(bq == cg) != 0 {
		goto bd
	}
	aF = bp
be:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bq == 1) != 0 {
		goto bf
	}
bg:
	fw = m.G1
	if fw == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fG = m.G1
	if fG == 1 {
		h = c
		i = L
		j = aE
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 2
		goto a
	}
	ak = ck
	goto F
a9:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 20
	fe = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(ai)))
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bl = ff
	bm = fg
	bn = fh
	bo = fi
	bp = fj
	goto ba
j:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cj
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ci
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 20
	ck = 0
	goto i
bb:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bq = fq
	goto bc
bd:
	m.StepsLeft = b - 1
	fs = Fn5822(m, 576)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		ci = bp
		cj = 0
		goto j
	}
	aF = fs
	goto be
bf:
	m.StepsLeft = b - 1
	Fn11978(m, bl, aF, bm, bn, bo)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fv = m.G1
	if fv == ch {
		ci = aF
		cj = ch
		goto j
	}
	goto bg
bh:
	ck = aF
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(O))) = ak
	goto H
I:
	m.StepsLeft = b - 1
	fJ = Fn11986(m, ak)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = c
		i = L
		j = ak
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 3
		goto a
	}
	aG = fJ
	goto J
K:
	m.StepsLeft = b - 1
	fM = Fn6900(m, c, aG, L)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		h = c
		i = L
		j = aG
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 4
		goto a
	}
	E = fM
	goto L
M:
	fP = *(*int32)(unsafe.Add(a, _consts[65]))
	al = fP
	goto N
O:
	cl = fQ
	goto P
Q:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 5) != 0 {
		goto bi
	}
	br = al
bj:
	fU = m.G1
	if fU == 0 {
		goto bk
	}
bl:
	ab = br
	goto R
bi:
	m.StepsLeft = b - 1
	fS = Fn9997(m, 25303246, 14)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = c
		i = L
		j = al
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 5
		goto a
	}
	br = fS
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[65])) = br
	goto bl
S:
	fW = *(*int32)(unsafe.Add(a, _consts[66]))
	aH = fW
	goto T
U:
	aI = 0
	fY = m.G1
	if fY == 2 {
		goto bm
	}
	W = aH
	an = ab
	cm = aI
	cn = aI
	co = aI
bn:
	f8 = m.G1
	if f8 == 2 {
		goto bo
	}
	aJ = aI
bp:
	gf = m.G1
	if gf == 0 {
		goto bq
	}
	ao = cm
	aK = cn
	ap = co
br:
	gh = m.G1
	if aK != 0 {
		goto bs
	}
	cr = 1
bt:
	if cr == 0 {
		aN = ao
		goto d
	}
	gi = m.G1
	cs = 0
	if base.B2i32(gi == cs)|base.B2i32(aJ == cs) != 0 {
		goto bu
	}
	aL = aK
bv:
	gl = m.G1
	if gl == 0 {
		goto bw
	}
	aM = ao
	bs = aL
bx:
	gp = m.G1
	if gp == 0 {
		goto by
	}
	ac = aM
bz:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aJ == 1) != 0 {
		goto bA
	}
	bt = bs
bB:
	gt = m.G1
	if bt != 0 {
		goto bC
	}
	cu = 1
bD:
	if cu == 0 {
		bu = ac
		goto k
	}
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aJ == 2) != 0 {
		goto bE
	}
	cv = W
bF:
	gx = m.G1
	if cv|gx == 0 {
		aN = ac
		goto d
	}
	bu = ac
k:
	gy = m.G1
	if gy != 0 {
		goto bG
	}
	cw = 6
bH:
	aN = cw
d:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gJ = m.G1
	if gJ == 1 {
		h = c
		i = aH
		j = ab
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 6
		goto a
	}
	by = cx
	goto V
bm:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 20
	f2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(am)))
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	W = f3
	an = f7
	cm = f4
	cn = f5
	co = f6
	goto bn
e:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bx
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = ap
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	cx = 0
	goto l
bo:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	aJ = ge
	goto bp
bq:
	gg = m.G0
	cp = gg - 16
	m.G0 = cp
	cq = 0
	ao = cq
	aK = base.B2i32(W == cq)
	ap = cp
	goto br
bs:
	cr = gh
	goto bt
bu:
	m.StepsLeft = b - 1
	gj = Fn10773(m, W, an, ap)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		bv = ao
		bw = aK
		bx = 0
		goto e
	}
	aL = gj
	goto bv
bw:
	gm = base.B2i32(aL == 0)
	if aL == 0 {
		aN = ao
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aM = base.B2i32(gn != 10)
	bs = gm
	goto bx
by:
	if aM != 0 {
		bu = aM
		goto k
	}
	ac = 0
	goto bz
bA:
	m.StepsLeft = b - 1
	gr = Fn10753(m, W, an, 0)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gs = m.G1
	if gs == ct {
		bv = ac
		bw = bs
		bx = ct
		goto e
	}
	bt = gr
	goto bB
bC:
	cu = gt
	goto bD
bE:
	m.StepsLeft = b - 1
	gv = Fn10751(m, W, an)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		bv = ac
		bw = bt
		bx = 2
		goto e
	}
	cv = gv
	goto bF
bG:
	cw = bu
	goto bH
bI:
	m.G0 = ap + 16
	cx = aN
	goto l
W:
	bz = by
	goto X
Y:
	if bz != 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, _consts[66]))
	aO = gM
	goto Z
aa:
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	aP = aO
	bA = ab
bK:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto bL
	}
	cz = 0
bM:
	if base.B2i32(gV == 0)|base.B2i32(cz == 0) != 0 {
		goto bN
	}
	cB = aP
bO:
	g5 = m.G1
	if g5 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hf = m.G1
	if hf == 1 {
		h = c
		i = aO
		j = ab
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 7
		goto a
	}
	F = cD
	goto ab
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 8
	gS = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(cy)))
	gU = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aP = gT
	bA = gU
	goto bK
bQ:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bB
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aP
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = bA
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	cD = 0
	goto m
bL:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cz = g2
	goto bM
bN:
	cA = 1
	bB = 0
	m.StepsLeft = b - 1
	g3 = Fn10762(m, aP, bA, cA, bB, bB)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == cA {
		goto bQ
	}
	cB = g3
	goto bO
bP:
	cD = cB
	goto m
ac:
	if F == 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if hh&31 != 8 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cE = aQ + 380
	cF = *(*int32)(unsafe.Add(a, uint32(aQ+172)))
	cG = *(*int32)(unsafe.Add(a, uint32(aQ+176)))
	bC = *(*int32)(unsafe.Add(a, uint32(cE)))
	cH = bC << 2
	hi = *(*int32)(unsafe.Add(a, uint32(aQ+388)))
	hj = *(*int32)(unsafe.Add(a, uint32(cH+hi-4)))
	cI = cF + hj
	cJ = base.B2i32(cG == cI)
	aR = bC - cJ
	aS = bC
	aT = cH
	K = cE
	S = cF
	T = cG
	Q = cI
	U = cJ
	goto ad
ae:
	cK = 0
	hl = m.G1
	if hl == 2 {
		goto bR
	}
	aU = aR
	cM = cK
bS:
	hs = m.G1
	if hs == 2 {
		goto bT
	}
	cN = cK
bU:
	hz = m.G1
	if hz == 0 {
		goto bV
	}
	bD = cM
bW:
	hB = m.G1
	cO = 0
	if base.B2i32(hB == cO)|base.B2i32(cN == cO) != 0 {
		goto bX
	}
	cP = aU
bY:
	hE = m.G1
	if hE == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hO = m.G1
	if hO == 1 {
		h = c
		i = aR
		j = aS
		k = aT
		l = D
		n = K
		o = F
		p = C
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = z
		w = A
		x = B
		y = 8
		goto a
	}
	R = cR
	goto af
bR:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 8
	hp = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(cL)))
	hr = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aU = hq
	cM = hr
	goto bS
b0:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = 0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aU
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = bD
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 8
	cR = 0
	goto n
bT:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	cN = hy
	goto bU
bV:
	hA = *(*int32)(unsafe.Add(a, _consts[17]))
	bD = hA
	goto bW
bX:
	m.StepsLeft = b - 1
	hC = Fn4011(m, bD, aU)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto b0
	}
	cP = hC
	goto bY
bZ:
	cR = cP
	goto n
ag:
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = base.B2i32(hQ == 1)
	goto ah
ai:
	if aV != 0 {
		bI = aV
		a2 = aS
		a3 = aT
		a4 = D
		a5 = z
		a6 = A
		a7 = B
		goto at
	}
	cS = 4
	cT = 0
	ar = K + 8
	as = c + 100
	goto aj
al:
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	cX = ad + hT
	cY = *(*int32)(unsafe.Add(a, uint32(cX-4)))
	hU = *(*int32)(unsafe.Add(a, uint32(cX)))
	hV = *(*int32)(unsafe.Add(a, uint32(as)))
	aW = hU - cY
	ae = hV
	af = S + cY
	goto am
an:
	cZ = 0
	hX = m.G1
	if hX == 2 {
		goto b1
	}
	aY = af
	bE = aW
	bF = ae
	c0 = cZ
b2:
	h6 = m.G1
	if h6 == 2 {
		goto b3
	}
	c1 = cZ
b4:
	id = m.G1
	if id == 0 {
		goto b5
	}
	bG = c0
b6:
	ig = m.G1
	c2 = 0
	if base.B2i32(ig == c2)|base.B2i32(c1 == c2) != 0 {
		goto b7
	}
	c3 = aY
b8:
	ij = m.G1
	if ij == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	it = m.G1
	if it == 1 {
		h = c
		i = aW
		j = ad
		k = at
		l = ae
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = ar
		w = as
		x = af
		y = 9
		goto a
	}
	a0 = c4
	goto ao
b1:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 16
	h1 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = h2
	bE = h3
	bF = h4
	c0 = h5
	goto b2
ca:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bG
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 16
	c4 = 0
	goto o
b3:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	c1 = ic
	goto b4
b5:
	ie = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = ie
	goto b6
b7:
	m.StepsLeft = b - 1
	ih = Fn9524(m, bG, aY, bE, bF)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto ca
	}
	c3 = ih
	goto b8
b9:
	c4 = c3
	goto o
ap:
	m.StepsLeft = b - 1
	iv = Fn4031(m, R, a0)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		h = c
		i = a0
		j = ad
		k = at
		l = ae
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = ar
		w = as
		x = af
		y = 10
		goto a
	}
	c5 = iv
	goto aq
ar:
	c6 = ad + 4
	bH = 1
	a1 = at + bH
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	c8 = base.B2i32(uint32(a1) < uint32(c7-bH))
	if uint32(a1) < uint32(c7-bH) {
		cU = c8
		ad = c6
		at = a1
		cV = ae
		cW = af
		goto ak
	}
	c9 = c8
	da = c6
	db = a1
	goto as
au:
	if U != 0 {
		di = c
		dj = bI
		goto aA
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c+100)))
	a8 = iz
	au = T - Q
	goto av
aw:
	dc = 0
	iB = m.G1
	if iB == 2 {
		goto cb
	}
	ba = Q
	bJ = au
	bK = a8
	dd = dc
cc:
	iK = m.G1
	if iK == 2 {
		goto cd
	}
	de = dc
ce:
	iR = m.G1
	if iR == 0 {
		goto cf
	}
	bL = dd
cg:
	iT = m.G1
	df = 0
	if base.B2i32(iT == df)|base.B2i32(de == df) != 0 {
		goto ch
	}
	dg = ba
ci:
	iW = m.G1
	if iW == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i6 = m.G1
	if i6 == 1 {
		h = a8
		i = au
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 11
		goto a
	}
	bc = dh
	goto ax
cb:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 16
	iF = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(a9)))
	iH = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = iG
	bJ = iH
	bK = iI
	dd = iJ
	goto cc
ck:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = 0
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bL
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	dh = 0
	goto p
cd:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	de = iQ
	goto ce
cf:
	iS = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = iS
	goto cg
ch:
	m.StepsLeft = b - 1
	iU = Fn9524(m, bL, ba, bJ, bK)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto ck
	}
	dg = iU
	goto ci
cj:
	dh = dg
	goto p
ay:
	m.StepsLeft = b - 1
	i8 = Fn4031(m, R, bc)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		h = bc
		i = au
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 12
		goto a
	}
	goto az
aB:
	m.StepsLeft = b - 1
	jb = Fn6037(m, F, X, R)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		h = di
		i = dj
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 13
		goto a
	}
	goto b
aC:
	m.G0 = ay + 16
	m.StepsLeft = b
	return E
}
func Fn7190(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bF, bG, bH, bI, bJ, c, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, h, i, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, b5, b6, b7, b8, b9, ca, cb, j, cc, cd, aR, aS, aT, ce, cf int32
	var aU, cg, aV, I, ch, aW, aX, g, aY, B, W, J, K, X, Y, Z int32
	var aa, ab, ac, ad, aZ, f, ae, af, ag, ah, C, ci, cj, ck, cl, cm int32
	var a0, L, cn, co, D, a1, cp, a2, a3, a4, ai, a5, a6, aj, a7, a8 int32
	var cq, a9, ak, cr, ba, cs, ct, N, E, F, y, G, cu, bb, cv, cw int32
	var O, cx, bc, P, bd, al, be, am, cy, bf, bg, bh, bi, an, k, l int32
	var n, o, cz, Q, cA, z, R, cB, cC, bj, cD, ao, cE, S, cF, cG int32
	var cH, bk, cI, cJ, H, cK, T, cL, cM, cN, ap, U, cO, cP, cQ, aq int32
	var cR, bl, bm, bn, bo, bp, cS, ar, cT, bq, as, at, cU, cV, cW, br int32
	var bs, au, bt, bu, bv, cX, cY, cZ, c0, c1, c2, c3, c4, bw, c5, c6 int32
	var av, V, c7, c8, c9, da, db, dc, dd, bx, de, df, by, dg, bz, dh int32
	var di, dj, dk, dl, dm, dn, do, bA, dp, dq, dr, ds, dt, p, q, r int32
	var s, t, u, v, du, dv, dw, dx, dy, dz, d, dA, dB, dC int32
	var dD, bB, aw, bC, dE, dF, dG, dH, ax, A, bD, w, bE, x int64
	_ = cM
	e = 0
	bF = m.G1
	if bF == 2 {
		goto c
	}
	h = l0
	i = l1
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	bB = 0
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	aN = e
	aO = e
	aP = e
	aQ = e
d:
	b5 = m.G1
	if b5 == 2 {
		goto e
	}
	j = e
f:
	cc = m.G1
	if cc == 0 {
		goto g
	}
	aX = az
	g = aD
	aY = aF
	B = aG
	W = aH
	J = aI
	K = aJ
	X = aK
	Y = aL
	Z = aM
	aa = aN
	ab = aO
	ac = aP
	ad = aQ
h:
	aZ = ay
	f = aX
	ae = aA
	af = aB
	ag = aC
	ah = aE
	C = aY
	aw = bB
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto j
	}
	L = aZ
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	N = L
	E = ae
	F = af
	y = ag
	G = ah
	A = aw
m:
	cu = m.G1
	bb = 0
	if base.B2i32(cu == bb)|base.B2i32(j == bb) != 0 {
		goto n
	}
	O = N
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	an = O
	k = E
	l = F
	n = y
	o = G
	w = A
q:
	cz = m.G1
	if cz != 0 {
		goto r
	}
	Q = base.B2i32(C <= 0)
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	z = an
	R = Q
u:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	ao = R
w:
	cE = m.G1
	if cE != 0 {
		goto x
	}
	S = base.B2i32(ao == 0)
y:
	cF = m.G1
	if S|cF == 0 {
		goto z
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	H = S
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	T = z
D:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ap = T
	U = H
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	bm = ap
	bn = U
K:
	bo = bm
	bp = bn
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
	as = bo
	at = bp
N:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	br = as
	bs = at
	au = k
	bt = l
	bu = n
	bv = o
	bE = w
R:
	cX = m.G1
	if cX == 0 {
		goto S
	}
T:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	dt = m.G1
	if dt == 0 {
		goto W
	}
	m.StepsLeft = b
	return
c:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 92
	bJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bK
	i = b4
	ay = bL
	az = bM
	aA = bN
	aB = bO
	aC = bP
	aD = bQ
	aE = bR
	aF = bS
	bB = dD
	aG = bT
	aH = bU
	aI = bV
	aJ = bW
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	aO = b1
	aP = b2
	aQ = b3
	goto d
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = v
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ad
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 92
	m.StepsLeft = b
	return
e:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	j = cb
	goto f
g:
	cd = m.G0
	aR = 16
	aS = cd - aR
	m.G0 = aS
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ce = *(*int32)(unsafe.Add(a, uint32(i+aR)))
	cf = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aU = 4
	cg = *(*int32)(unsafe.Add(a, uint32(i+aU)))
	aV = h + aU
	I = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	aW = 0
	aX = aW
	g = aS
	aY = aW
	B = cf
	W = I
	J = aT
	K = ce
	X = aT & -2
	Y = cg
	Z = aV
	aa = ch
	ab = I + 86
	ac = I + 88
	ad = h + 12
	goto h
j:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cj&128 == 0 {
		goto X
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W+80)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+24)))
	a0 = cm
Y:
	L = base.B2i32(uint32(a0) <= uint32(f))
	goto k
X:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = ck & 8191
	goto Y
l:
	if L != 0 {
		an = L
		k = ae
		l = af
		n = ag
		o = ah
		w = aw
		goto q
	}
	bC = 0
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = *(*int32)(unsafe.Add(a, uint32(co+60)))
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	switch a1 {
	case 0:
		ax = bC
		goto b
	case 1:
		goto Z
	default:
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D+4)))
	a2 = (cp+a1<<3+15)&-8 + D
	if f <= 53 {
		goto aa
	}
	ai = f - 54
	a5 = int32(uint32(ai)>>9)*80 + a2
	a6 = a5 + 48
	aj = int32(uint32(ai)>>6) & 7
	if aj != 0 {
		goto ab
	}
	a8 = 0
ac:
	dG = *(*int64)(unsafe.Add(a, uint32(aj<<3+a6+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	a9 = base.I32_wrap_i64(base.I64_popcnt(dG<<(uint(base.I64_extend_i32_u(ai^-1))%64))) + (cq + a8)
ad:
	ak = a9<<3 + D
ae:
	if ak == 0 {
		ax = bC
		goto b
	}
	dH = *(*int64)(unsafe.Add(a, uint32(ak)))
	ax = dH
b:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	ba = aa + f<<2
	cs = *(*int32)(unsafe.Add(a, uint32(ba)))
	ct = *(*int32)(unsafe.Add(a, _consts[67]))
	N = ct
	E = ba
	F = cr
	y = cs
	G = g + 8
	A = ax
	goto m
Z:
	ak = D + 8
	goto ae
aa:
	a3 = 9
	a4 = base.I32_div_s(f, a3)
	dE = *(*int64)(unsafe.Add(a, uint32(a4<<3+a2)))
	a9 = base.I32_wrap_i64(int64(uint64(dE)>>(uint(base.I64_extend_i32_u((f-a4*a3)*7))%64))) & 127
	goto ad
ab:
	dF = *(*int64)(unsafe.Add(a, uint32(a5+56)))
	a7 = 9
	a8 = base.I32_wrap_i64(int64(uint64(dF)>>(uint(base.I64_extend_i32_u(aj*a7-a7))%64))) & 511
	goto ac
n:
	m.StepsLeft = b - 1
	cv = Fn9434(m, N, y, G)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		p = N
		q = f
		r = E
		s = F
		t = y
		u = G
		x = A
		v = 0
		goto a
	}
	O = cv
	goto o
p:
	if O == 0 {
		br = O
		bs = f
		au = E
		bt = F
		bu = y
		bv = G
		bE = A
		goto R
	}
	if B == base.I32_wrap_i64(A) {
		goto af
	}
	bc = X
ag:
	if B != 0 {
		goto ah
	}
	P = J
ai:
	bd = 12
	bD = int64(uint64(A) >> 32)
	al = base.I32_wrap_i64(bD)
	if (F|P)&al&65535 != 0 {
		goto aj
	}
	be = 8
ak:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if cy == y {
		goto al
	}
	bf = be
am:
	bg = *(*int32)(unsafe.Add(a, uint32(am+bf)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	bh = base.B2i32(al&P&65535 != 0)
	bi = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aZ = bi
	f = f + bi
	ae = bh
	af = al
	ag = bg
	ah = P
	C = C + bh
	aw = bD
	goto i
af:
	bc = J
	goto ag
ah:
	P = bc
	goto ai
aj:
	be = bd
	goto ak
al:
	bf = bd
	goto am
r:
	Q = f
	goto s
t:
	if Q != 0 {
		bo = an
		bp = Q
		goto L
	}
	z = g + 12
	R = K + 36
	goto u
v:
	m.StepsLeft = b - 1
	cC = Fn9434(m, R, h, z)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cD = m.G1
	if cD == bj {
		p = z
		q = R
		r = k
		s = l
		t = n
		u = o
		x = w
		v = bj
		goto a
	}
	ao = cC
	goto w
x:
	S = ao
	goto y
z:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = z
	U = cG
	goto G
A:
	bk = 1
	m.StepsLeft = b - 1
	cI = Fn5661(m, bk, 20)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == bk {
		p = z
		q = S
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 2
		goto a
	}
	H = cI
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1
	T = K + 36
	goto D
E:
	m.StepsLeft = b - 1
	cM = Fn9437(m, T, h, H)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		p = T
		q = H
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 3
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	Fn11528(m, U, Y, B)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = ap
		q = U
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 4
		goto a
	}
	goto I
J:
	aq = h + 8
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	bl = cR + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bl
	bm = bl
	bn = aq
	goto K
M:
	ar = i + 12
	cT = *(*int32)(unsafe.Add(a, uint32(ar)))
	bq = C + cT
	*(*int32)(unsafe.Add(a, uint32(ar))) = bq
	as = bq
	at = ar
	goto N
O:
	m.StepsLeft = b - 1
	Fn7191(m, h, 3474, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = as
		q = at
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 5
		goto a
	}
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return
S:
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	goto T
U:
	c0 = m.G1
	if c0 == 2 {
		goto an
	}
	av = 25224437
	V = g
ao:
	c7 = m.G1
	if c7 == 2 {
		goto ap
	}
	bx = 0
aq:
	de = m.G1
	if de == 0 {
		goto ar
	}
as:
	dg = m.G1
	bz = 0
	if base.B2i32(dg == bz)|base.B2i32(bx == bz) != 0 {
		goto at
	}
au:
	di = m.G1
	if di == 0 {
		goto av
	}
aw:
	ds = m.G1
	if ds == 1 {
		p = br
		q = bs
		r = au
		s = bt
		t = bu
		u = bv
		x = bE
		v = 6
		goto a
	}
	goto V
an:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	av = c5
	V = c6
	goto ao
ax:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = av
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = V
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	goto aw
ap:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bx = dd
	goto aq
ar:
	df = m.G0
	by = df - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = V
	goto as
at:
	m.StepsLeft = b - 1
	Fn5111(m, av, V)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, gI, gJ, gK, gL, gM, D, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, d, I, d4, aP, T, ap, E, x, bZ, A, y, t, gZ int32
	var g0, g1, g2, g3, g4, g5, f, g6, g7, d5, c, g8, d6, b0, g9, ha int32
	var hb, hc, hd, d7, he, hf, d8, d9, hg, hh, hi, hj, hk, hl, hm, ea int32
	var hn, ho, eb, hp, aQ, aR, hq, hr, ec, aS, hs, ed, ht, hu, ee, b1 int32
	var hv, hw, hx, hy, hz, hA, hB, ef, hC, hD, hE, eg, hF, e, hG, aq int32
	var hH, hI, hJ, hK, hL, ar, hM, hN, hO, hP, hQ, b2, eh, ei, ej, b3 int32
	var hR, hS, hT, hU, hV, hW, hX, aT, hY, hZ, b4, h0, h1, U, as, at int32
	var aU, h2, ek, h3, el, h4, h5, b5, h6, aV, h7, aW, h8, b6, h9, ia int32
	var V, ib, b7, ic, em, id, ie, b8, ig, ih, ii, en, aX, ij, b9, ca int32
	var cb, cc, cd, ik, il, im, in, io, ip, au, iq, ir, is, eo, ep, it int32
	var aY, iu, ce, cf, u, iv, av, iw, ix, iy, iz, iA, W, iB, iC, iD int32
	var iE, iF, iG, aZ, a0, cg, ch, ci, cj, iH, iI, iJ, iK, iL, iM, iN int32
	var ck, iO, eq, iP, iQ, a1, iR, iS, er, cl, es, et, eu, O, aw, a2 int32
	var cm, ev, ew, iT, ex, iU, iV, iW, ey, cn, iX, ez, eA, eB, eC, eD int32
	var eE, eF, iY, iZ, i0, i1, i2, i3, X, i4, i5, i6, eG, i7, co, i8 int32
	var i9, ja, ax, a3, jb, cp, a4, Y, jc, Z, jd, je, jf, jg, jh, aa int32
	var ji, jj, jk, jl, jm, jn, ab, cq, eH, eI, a5, a6, jo, jp, jq, jr int32
	var js, jt, ju, a7, jv, jw, eJ, eK, a8, ay, jx, eL, jy, jz, a9, jA int32
	var az, jB, jC, eM, jD, ba, jE, eN, cr, cs, jF, jG, jH, jI, jJ, eO int32
	var eP, jK, jL, jM, ct, cu, cv, cw, cx, jN, jO, jP, jQ, jR, jS, ac int32
	var jT, jU, jV, jW, jX, eQ, bb, aA, jY, cy, jZ, j0, j1, j2, j3, ad int32
	var j4, j5, j6, j7, j8, j9, cz, cA, cB, bc, eR, eS, ka, kb, kc, kd int32
	var ke, kf, kg, eT, kh, ki, cC, eU, cD, cE, kj, eV, kk, kl, eW, km int32
	var kn, ko, kp, kq, kr, ks, ae, kt, ku, kv, eX, kw, eY, kx, eZ, e0 int32
	var ky, v, z, cF, kz, cG, kA, kB, kC, kD, kE, e1, kF, kG, cH, cI int32
	var kH, kI, kJ, kK, kL, kM, kN, cJ, kO, e2, kP, kQ, cK, kR, kS, e3 int32
	var kT, bd, kU, e4, kV, kW, e5, e6, e7, kX, kY, kZ, k0, k1, k2, e8 int32
	var k3, k4, k5, e9, k6, K, k7, af, k8, k9, la, lb, lc, aB, ld, le int32
	var lf, lg, lh, L, cL, cM, aC, fa, li, lj, lk, ll, lm, ln, lo, cN int32
	var lp, ag, lq, lr, fb, fc, fd, be, bf, ls, cO, fe, lt, ff, lu, lv int32
	var lw, fg, lx, fh, ly, lz, bg, bh, lA, fi, lB, lC, fj, fk, fl, lD int32
	var lE, lF, lG, lH, lI, aD, lJ, lK, lL, fm, lM, cP, lN, cQ, lO, lP int32
	var lQ, lR, lS, bi, lT, lU, lV, lW, bj, aE, fn, cR, lX, lY, lZ, l2 int32
	var l3, l4, l5, cS, l6, l7, fo, w, l8, fp, l9, ma, cT, mb, fq, mc int32
	var md, me, mf, fr, mg, mh, cU, fs, ft, cV, bk, mi, mj, fu, mk, fv int32
	var ml, fw, fx, fy, fz, mm, mn, mo, mp, mq, mr, bl, ms, mt, mu, fA int32
	var mv, F, mw, bm, mx, my, mz, mA, mB, bn, mC, mD, mE, mF, B, fB int32
	var ah, fC, mG, mH, mI, mJ, mK, mL, mM, cW, mN, ai, R, mO, mP, fD int32
	var fE, cX, aF, aG, mQ, bo, cY, cZ, mR, fF, mS, mT, fG, mU, fH, c0 int32
	var mV, fI, fJ, c1, bp, c2, c3, mW, aH, bq, br, bs, mX, fK, mY, mZ int32
	var fL, fM, fN, fO, fP, m0, m1, m2, m3, m4, m5, bt, m6, m7, m8, fQ int32
	var m9, J, na, fR, nb, nc, nd, ne, nf, c4, ng, nh, ni, bu, S, fS int32
	var nj, nk, nl, nm, nn, no, np, bv, nq, nr, c5, C, ns, fT, c6, nt int32
	var fU, nu, nv, bw, nw, nx, ny, bx, nz, nA, fV, nB, c7, nC, by, c8 int32
	var nD, nE, nF, fW, nG, c9, da, db, nH, nI, nJ, nK, nL, nM, dc, nN int32
	var nO, nP, fX, nQ, N, nR, nS, nT, aI, nU, nV, aj, fY, nW, fZ, f0 int32
	var nX, nY, nZ, n0, n1, bz, n2, n3, n4, n5, bA, bB, bC, dd, n6, n7 int32
	var n8, n9, oa, ob, oc, de, od, f1, oe, of, df, f2, og, dg, oh, oi int32
	var f3, oj, f4, ok, f5, f6, f7, ol, om, on, oo, op, oq, bD, or, os int32
	var ot, f8, ou, ak, ov, ow, ox, aJ, oy, oz, oA, bE, oB, oC, oD, f9 int32
	var dh, bF, di, dj, oE, aK, oF, oG, oH, oI, oJ, P, oK, oL, oM, oN int32
	var oO, oP, oQ, oR, aL, dk, bG, dl, dm, dn, do, dp, oS, oT, oU, oV int32
	var oW, oX, oY, aM, oZ, ga, o0, o1, dq, o2, gb, o3, aN, al, aO, o4 int32
	var o5, gc, bH, o6, o7, gd, o8, bI, o9, pa, pb, dr, pc, ds, pd, pe int32
	var ge, pf, bJ, bK, bL, bM, pg, ph, pi, pj, pk, pl, Q, pm, pn, po int32
	var gf, pp, gg, pq, dt, du, dv, dw, dx, dy, dz, dA, pr, bN, ps, pt int32
	var pu, pv, pw, dB, px, py, pz, am, gh, gi, pA, pB, pC, pD, pE, pF int32
	var pG, gj, pH, pI, pJ, gk, pK, dC, dD, gl, pL, pM, dE, pN, gm, gn int32
	var pO, pP, pQ, pR, pS, pT, pU, pV, pW, dF, pX, pY, pZ, p0, p1, gp int32
	var p2, gq, gr, an, gs, dG, bO, bP, bQ, bR, bS, p3, p4, gt, p5, bT int32
	var bU, p6, gu, dH, gv, gw, bV, bW, dI, dJ, p7, p8, dK, dL, dM, dN int32
	var p9, qa, qb, gx, qc, dO, dP, dQ, dR, bX, dS, dT, dU, dV, dW, qd int32
	var bY, qe, qf, qg, qh, qi, dX, qj, qk, ql, ao, gy, gz, qm, qn, qo int32
	var qp, qq, qr, qs, gA, qt, qu, qv, gB, qw, dY, dZ, gC, qx, qy, d0 int32
	var qz, gD, gE, qA, qB, qC, qD, qE, qF, qG, qH, qI, d1, qJ, qK, qL int32
	var qM, qN, qO, d2, qP, qQ, qR, qS, qT, qU, qV, qW, d3, qX, qY, qZ int32
	var q0, q1, q2, q3, q4, gF, q5, q6, q7, q8, q9, ra, rb, gG, rc, rd int32
	var re, rf, rg, rh, ri, g, h, i, j, k, l, n, o, p, q, r int32
	var s, rj, rk, rl, rm, rn, ro, G, rp, rq, rr int32
	var gH int64
	_, _, _, _ = lz, pa, pO, qA
	H = 0
	gI = m.G1
	if gI == 2 {
		goto J
	}
	d = l0
	I = l1
	d4 = H
	aP = H
	T = H
	ap = H
	E = H
	x = H
	bZ = H
	A = H
	y = H
	t = H
K:
	gZ = m.G1
	if gZ == 2 {
		goto L
	}
	f = H
M:
	g6 = m.G1
	if g6 == 0 {
		goto N
	}
	c = d4
O:
	g8 = m.G1
	d6 = 0
	if base.B2i32(g8 == d6)|base.B2i32(f == d6) != 0 {
		goto P
	}
	e = bZ
Q:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 1) != 0 {
		goto R
	}
	aY = aP
S:
	iu = m.G1
	if iu == 0 {
		goto T
	}
	cf = aY
	u = ap
U:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 2) != 0 {
		goto V
	}
	co = cf
W:
	i8 = m.G1
	if i8 == 0 {
		goto X
	}
	ax = co
	a3 = T
Y:
	jb = m.G1
	if jb == 0 {
		goto Z
	}
	a4 = I
	Y = a3
aa:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	jX = m.G1
	if jX == 0 {
		goto ad
	}
	bb = a4
	aA = ax
ae:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	eY = bb
ag:
	kx = m.G1
	if kx == 0 {
		goto ah
	}
	v = eY
	z = aA
	cF = Y
ai:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	K = cF
ak:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
	cP = E
am:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	F = cP
ao:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
	J = A
aq:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
	N = y
as:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(f == 10) != 0 {
		goto at
	}
	aI = K
au:
	nU = m.G1
	nV = m.G1
	if nV != 0 {
		goto av
	}
	aj = aI & -3
aw:
	if aj != 0 {
		goto ax
	}
	fY = 1
ay:
	if fY != 0 {
		goto az
	}
	dh = z
	bF = aI
	di = aj
	dj = t
aA:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(f == 15) != 0 {
		goto aB
	}
	gg = dh
aC:
	pq = m.G1
	if pq == 0 {
		goto aD
	}
aE:
	dt = v
	du = gg
	dv = bF
	dw = F
	dx = di
	dy = J
	dz = N
	dA = dj
aF:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(f == 16) != 0 {
		goto aG
	}
aH:
	p1 = m.G1
	if p1 == 0 {
		goto aI
	}
	gq = dt
aJ:
	gr = gq
	an = du
	gs = dv
	dG = u
	bO = dw
	bP = dx
	bQ = dy
	bR = dz
	bS = dA
aK:
	p3 = m.G1
	if p3 == 0 {
		goto aL
	}
	bT = gr
	bU = gs
aM:
	p6 = m.G1
	if p6 == 0 {
		goto aN
	}
	bV = d
	bW = bT
	dI = bU
	dJ = dG
aO:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(f == 17) != 0 {
		goto aP
	}
aQ:
	dK = bV
	dL = bW
	dM = dI
	dN = dJ
aR:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(f == 18) != 0 {
		goto aS
	}
	gx = dK
aT:
	qc = m.G1
	if qc == 0 {
		goto aU
	}
	dO = gx
	dP = dL
	dQ = an
	dR = dM
	bX = dN
	dS = bO
	dT = bP
	dU = bQ
	dV = bR
	dW = bS
aV:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(f == 19) != 0 {
		goto aW
	}
aX:
	qN = m.G1
	if qN == 0 {
		goto aY
	}
	d2 = dO
aZ:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(f == 20) != 0 {
		goto a0
	}
a1:
	ri = m.G1
	if ri == 0 {
		goto a2
	}
	m.StepsLeft = b
	return
J:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 48
	gM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(D)))
	gO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gU = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	gW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gX = *(*int32)(unsafe.Add(a, uint32(D)+44))
	gY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = gN
	I = gY
	d4 = gO
	aP = gQ
	T = gP
	ap = gR
	E = gS
	x = gT
	bZ = gU
	A = gV
	y = gW
	t = gX
	goto K
a:
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = s
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 4
	ro = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = r
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 48
	m.StepsLeft = b
	return
L:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	f = g5
	goto M
N:
	g7 = m.G0
	d5 = g7 - 192
	m.G0 = d5
	c = d5
	goto O
P:
	b0 = 0
	g9 = m.G1
	if g9 == 2 {
		goto a3
	}
	d8 = b0
	d9 = b0
a4:
	hg = m.G1
	if hg == 2 {
		goto a5
	}
	ea = b0
a6:
	hn = m.G1
	if hn == 0 {
		goto a7
	}
	aQ = d8
	aR = d9
a8:
	hq = m.G1
	if hq == 0 {
		goto a9
	}
	aS = aQ
ba:
	hs = m.G1
	ed = 0
	if base.B2i32(hs == ed)|base.B2i32(ea == ed) != 0 {
		goto bb
	}
	ee = aS
bc:
	b1 = ee
i:
	hv = m.G1
	if hv == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hF = m.G1
	if hF == 1 {
		g = d
		h = I
		i = aP
		j = T
		k = ap
		l = E
		n = x
		o = bZ
		p = A
		q = y
		r = t
		s = 0
		goto a
	}
	e = eg
	goto Q
a3:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(d7)))
	hf = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = he
	d9 = hf
	goto a4
be:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aS
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = aR
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	eg = 0
	goto j
a5:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	ea = hm
	goto a6
a7:
	ho = m.G0
	eb = ho - 16
	m.G0 = eb
	hp = *(*int32)(unsafe.Add(a, _consts[68]))
	aQ = hp
	aR = eb
	goto a8
a9:
	if aQ == 0 {
		goto bf
	}
	hr = *(*int32)(unsafe.Add(a, _consts[69]))
	if hr == 0 {
		b1 = aQ
		goto i
	}
	m.StepsLeft = b - 1
	ec = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ec
	aS = ec
	goto ba
bf:
	b1 = 28494832
	goto i
bb:
	m.StepsLeft = b - 1
	ht = Fn11200(m, aS)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto be
	}
	ee = ht
	goto bc
bd:
	m.G0 = aR + 16
	eg = b1
	goto j
R:
	aq = 0
	hH = m.G1
	if hH == 2 {
		goto bg
	}
	b2 = I
	eh = aq
	ei = aq
	ej = aq
	b3 = aq
bh:
	hR = m.G1
	if hR == 2 {
		goto bi
	}
	aT = aq
bj:
	hY = m.G1
	if hY == 0 {
		goto bk
	}
	U = b2
	as = eh
	at = ei
	aU = ej
bl:
	h2 = m.G1
	if as != 0 {
		goto bm
	}
	ek = 1
bn:
	if ek != 0 {
		goto bo
	}
	aV = as
bp:
	h7 = m.G1
	if h7 != 0 {
		goto bq
	}
	aW = aU + 12
br:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(aT == 1) != 0 {
		goto bs
	}
	V = aV
bt:
	ib = m.G1
	if ib != 0 {
		goto bu
	}
	b7 = base.B2i32(V == 0)
bv:
	ic = m.G1
	if ic == 0 {
		goto bw
	}
	b8 = U
bx:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(aT == 2) != 0 {
		goto by
	}
	en = b8
bz:
	aX = en
c:
	ij = m.G1
	if ij == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ep = 1
	it = m.G1
	if it == ep {
		g = d
		h = I
		i = aP
		j = T
		k = ap
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = ep
		goto a
	}
	aY = eo
	goto S
bg:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 20
	hL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(ar)))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b2 = hM
	eh = hQ
	ei = hN
	ej = hO
	b3 = hP
	goto bh
d:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = cd
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b9
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cc
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 20
	eo = 0
	goto k
bi:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	aT = hX
	goto bj
bk:
	hZ = m.G0
	b4 = hZ - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b2
	h0 = *(*int32)(unsafe.Add(a, _consts[70]))
	h1 = *(*int32)(unsafe.Add(a, _consts[71]))
	U = 0
	as = h1
	at = h0
	aU = b4
	goto bl
bm:
	ek = h2
	goto bn
bo:
	h3 = m.G1
	el = 0
	if base.B2i32(h3 == el)|base.B2i32(aT == el) != 0 {
		goto bB
	}
	b5 = as
bC:
	h6 = m.G1
	if h6 == 0 {
		goto bD
	}
bE:
	aV = b5
	goto bp
bB:
	m.StepsLeft = b - 1
	h4 = Fn9997(m, 25221326, 9)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		b9 = U
		ca = as
		cb = at
		cc = b3
		cd = 0
		goto d
	}
	b5 = h4
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[71])) = b5
	goto bE
bq:
	aW = b3
	goto br
bs:
	b6 = 1
	m.StepsLeft = b - 1
	h9 = Fn11065(m, at, aV, b6, aW)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == b6 {
		b9 = U
		ca = aV
		cb = at
		cc = aW
		cd = b6
		goto d
	}
	V = h9
	goto bt
bu:
	b7 = at
	goto bv
bw:
	if b7 != 0 {
		aX = U
		goto c
	}
	if V&3 != 0 {
		aX = U
		goto c
	}
	em = 0
	id = *(*int32)(unsafe.Add(a, uint32(V+4)))
	ie = *(*int32)(unsafe.Add(a, _consts[70]))
	if id != ie {
		aX = em
		goto c
	}
	b8 = em
	goto bx
by:
	m.StepsLeft = b - 1
	ih = Fn7150(m, V)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		b9 = b8
		ca = V
		cb = b7
		cc = aW
		cd = 2
		goto d
	}
	en = ih
	goto bz
bA:
	m.G0 = aU + 16
	eo = aX
	goto k
T:
	if aY != 0 {
		gr = I
		an = aY
		gs = T
		dG = ap
		bO = E
		bP = x
		bQ = A
		bR = y
		bS = t
		goto aK
	}
	ce = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce
	cf = ce
	u = ce
	goto U
V:
	av = 0
	iw = m.G1
	if iw == 2 {
		goto bF
	}
	aZ = u
	a0 = I
	cg = av
	ch = av
	ci = av
	cj = av
bG:
	iH = m.G1
	if iH == 2 {
		goto bH
	}
	ck = av
bI:
	iO = m.G1
	eq = 0
	if base.B2i32(iO == eq)|base.B2i32(ck == eq) != 0 {
		goto bJ
	}
	a1 = ch
bK:
	iR = m.G1
	iS = m.G1
	if iS != 0 {
		goto bL
	}
	er = aZ + 8
	cl = *(*int32)(unsafe.Add(a, uint32(er)))
	es = 28
	et = cl - es
	eu = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	O = cl
	aw = eu
	a2 = et
	cm = er
	ev = base.B2i32(uint32(eu+es) < uint32(et))
bM:
	if ev != 0 {
		goto bN
	}
	ew = 1
bO:
	if ew != 0 {
		goto bP
	}
bQ:
	iW = m.G1
	if iW == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i7 = m.G1
	if i7 == 1 {
		g = d
		h = I
		i = cf
		j = T
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 2
		goto a
	}
	co = eG
	goto W
bF:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 24
	iA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(W)))
	iC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(W)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(W)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aZ = iB
	a0 = iG
	cg = iC
	ch = iD
	ci = iE
	cj = iF
	goto bG
m:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = eF
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = eE
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 24
	eG = 0
	goto l
bH:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	ck = iN
	goto bI
bJ:
	m.StepsLeft = b - 1
	iP = Fn7129(m, a0)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		eA = aZ
		eB = a0
		eC = cg
		eD = ch
		eE = cj
		eF = 0
		goto m
	}
	a1 = iP
	goto bK
bL:
	O = aZ
	aw = a0
	a2 = cg
	cm = cj
	ev = ci
	goto bM
bN:
	ew = iR
	goto bO
bP:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(ck == 1) != 0 {
		goto bS
	}
bT:
	iV = m.G1
	if iV == 0 {
		goto bU
	}
	goto bQ
bS:
	m.StepsLeft = b - 1
	Fn10848(m)
	a = m.M
	b = m.StepsLeft
	ex = 1
	iU = m.G1
	if iU == ex {
		eA = O
		eB = aw
		eC = a2
		eD = a1
		eE = cm
		eF = ex
		goto m
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	ey = 8
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(O-ey))) = gH
	cn = 12
	iX = *(*int32)(unsafe.Add(a, uint32(O+cn)))
	ez = aw + ey
	*(*int32)(unsafe.Add(a, uint32(ez))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(aw))) = gH
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	*(*int32)(unsafe.Add(a, uint32(O-cn))) = ez
	*(*int32)(unsafe.Add(a, uint32(O-20))) = a1
	*(*int32)(unsafe.Add(a, uint32(O-24))) = aw + cn
	*(*int32)(unsafe.Add(a, uint32(cm))) = a2
	*(*int32)(unsafe.Add(a, uint32(O-16))) = iX
	eG = a1
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = co
	i9 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	ja = *(*int32)(unsafe.Add(a, _consts[72]))
	ax = i9
	a3 = base.B2i32(ja != 1)
	goto Y
Z:
	if a3 != 0 {
		v = I
		z = ax
		cF = a3
		goto ai
	}
	cp = c + 8
	base.MemoryFill(m, cp, int32(0), int32(176))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 2
	a4 = cp
	Y = cp
	goto aa
ab:
	Z = 0
	jd = m.G1
	if jd == 2 {
		goto bV
	}
	ab = a4
	cq = Z
	eH = Z
	eI = Z
	a5 = Z
	a6 = Z
bW:
	jo = m.G1
	if jo == 2 {
		goto bX
	}
	a7 = Z
bY:
	jv = m.G1
	if jv == 0 {
		goto bZ
	}
	a8 = eH
	ay = eI
b0:
	jx = m.G1
	eL = 0
	if base.B2i32(jx == eL)|base.B2i32(a7 == eL) != 0 {
		goto b1
	}
	a9 = cq
b2:
	jA = m.G1
	if jA == 0 {
		goto b3
	}
	az = ab
b4:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(a7 == 1) != 0 {
		goto b5
	}
	ba = a9
b6:
	jE = m.G1
	if jE == 0 {
		goto b7
	}
	cr = a5
	cs = a6
b8:
	jF = m.G1
	if jF == 0 {
		goto b9
	}
ca:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(a7 == 2) != 0 {
		goto cb
	}
cc:
	jI = m.G1
	if jI == 0 {
		goto cd
	}
ce:
	jJ = m.G1
	if jJ != 0 {
		goto cf
	}
	eO = 1
cg:
	eP = eO
ch:
	jK = m.G1
	if jK == 0 {
		goto ci
	}
n:
	jL = m.G1
	if jL == 0 {
		goto cj
	}
o:
	jW = m.G1
	if jW == 1 {
		g = d
		h = a4
		i = ax
		j = Y
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 3
		goto a
	}
	goto ac
bV:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 24
	jh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(aa)))
	jj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	jn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = ji
	cq = jn
	eH = jj
	eI = jk
	a5 = jl
	a6 = jm
	goto bW
e:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cx
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cw
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 24
	goto o
bX:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	a7 = ju
	goto bY
bZ:
	jw = m.G0
	eJ = jw - 16
	m.G0 = eJ
	eK = 0
	base.MemoryFill(m, ab, eK, int32(160))
	a8 = eK
	ay = eJ
	goto b0
b1:
	m.StepsLeft = b - 1
	jy = Fn11617(m)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		ct = ab
		cu = cq
		cv = a5
		cw = a6
		cx = 0
		goto e
	}
	a9 = jy
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	az = ab + 8
	goto b4
b5:
	m.StepsLeft = b - 1
	jC = Fn11874(m)
	a = m.M
	b = m.StepsLeft
	eM = 1
	jD = m.G1
	if jD == eM {
		ct = az
		cu = a9
		cv = a5
		cw = a6
		cx = eM
		goto e
	}
	ba = jC
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(az))) = ba
	m.StepsLeft = b - 1
	eN = Fn7134(m)
	a = m.M
	b = m.StepsLeft
	cr = eN + 1
	cs = eN
	goto b8
b9:
	switch cr {
	case 0:
		goto n
	case 1:
		eP = a8
		goto ch
	case 2:
		goto ce
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cs
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5113(m, 25294842, ay)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		ct = az
		cu = ba
		cv = cr
		cw = cs
		cx = 2
		goto e
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	eO = a8
	goto cg
ci:
	m.StepsLeft = b - 1
	Fn11882(m, ba, eP)
	a = m.M
	b = m.StepsLeft
	goto n
cj:
	jM = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn11881(m, jM, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + 16
	goto o
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 1
	eQ = c + 8
	bb = eQ
	aA = eQ
	goto ae
af:
	cy = 0
	jZ = m.G1
	if jZ == 2 {
		goto ck
	}
	cz = 3521
	cA = bb
	cB = 3522
	bc = aA
	eR = cy
	eS = cy
cl:
	ka = m.G1
	if ka == 2 {
		goto cm
	}
	eT = cy
cn:
	kh = m.G1
	if kh == 0 {
		goto co
	}
	cD = eR
	cE = eS
cp:
	kj = m.G1
	eV = 0
	if base.B2i32(kj == eV)|base.B2i32(eT == eV) != 0 {
		goto cq
	}
	eW = bc
cr:
	km = m.G1
	if km == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kw = m.G1
	if kw == 1 {
		g = d
		h = bb
		i = aA
		j = Y
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 4
		goto a
	}
	eY = eX
	goto ag
ck:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 24
	j3 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	j5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	j9 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	cz = j4
	cA = j5
	cB = j6
	bc = j7
	eR = j9
	eS = j8
	goto cl
ct:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = 0
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cD
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 24
	eX = 0
	goto p
cm:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	eT = kg
	goto cn
co:
	ki = m.G0
	cC = ki - 16
	m.G0 = cC
	m.StepsLeft = b - 1
	eU = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = eU
	cD = eU
	cE = cC
	goto cp
cq:
	m.StepsLeft = b - 1
	kk = Fn5300(m, cD, cz, cA, cB, bc)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto ct
	}
	eW = kk
	goto cr
cs:
	m.G0 = cE + 16
	eX = eW
	goto p
ah:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	e0 = base.B2i32(eZ != 2)
	if eZ != 2 {
		dO = d
		dP = e0
		dQ = aA
		dR = Y
		bX = u
		dS = E
		dT = x
		dU = A
		dV = y
		dW = t
		goto aV
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c)+176))
	dt = e0
	du = ky
	dv = Y
	dw = E
	dx = x
	dy = A
	dz = y
	dA = t
	goto aF
aj:
	cG = 0
	kA = m.G1
	if kA == 2 {
		goto cu
	}
	cH = cG
	cI = cG
cv:
	kH = m.G1
	if kH == 2 {
		goto cw
	}
	cJ = cG
cx:
	kO = m.G1
	e2 = 0
	if base.B2i32(kO == e2)|base.B2i32(cJ == e2) != 0 {
		goto cy
	}
	cK = cI
cz:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(cJ == 1) != 0 {
		goto cA
	}
	bd = cH
cB:
	kU = m.G1
	if kU == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k6 = m.G1
	if k6 == 1 {
		g = d
		h = v
		i = z
		j = cF
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 5
		goto a
	}
	K = e9
	goto ak
cu:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 8
	kE = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(e1)))
	kG = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	cH = kF
	cI = kG
	goto cv
r:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = e7
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = cH
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = e6
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 8
	e9 = 0
	goto q
cw:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	cJ = kN
	goto cx
cy:
	m.StepsLeft = b - 1
	kP = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		e6 = cI
		e7 = 0
		goto r
	}
	cK = kP
	goto cz
cA:
	m.StepsLeft = b - 1
	kS = Fn5659(m, 0, 16, 27866300)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	kT = m.G1
	if kT == e3 {
		e6 = cK
		e7 = e3
		goto r
	}
	bd = kS
	goto cB
cC:
	e4 = bd + 20
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(bd+16))))
	if kV&1 != 0 {
		goto cD
	}
	kW = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = kW
cE:
	*(*int32)(unsafe.Add(a, uint32(e5))) = cK
	e9 = bd
	goto q
cD:
	e5 = e4
	goto cE
al:
	af = 0
	k8 = m.G1
	if k8 == 2 {
		goto cF
	}
	L = K
	cL = af
	cM = af
	aC = af
	fa = af
cG:
	li = m.G1
	if li == 2 {
		goto cH
	}
	cN = af
cI:
	lp = m.G1
	if lp != 0 {
		goto cJ
	}
	ag = base.B2i32(L == 0)
cK:
	lq = m.G1
	if lq == 0 {
		goto cL
	}
	fd = af
	be = aC
	bf = ag
cM:
	ls = m.G1
	if ls == 0 {
		goto cN
	}
cO:
	lt = m.G1
	ff = 0
	if base.B2i32(lt == ff)|base.B2i32(cN == ff) != 0 {
		goto cP
	}
cQ:
	lv = m.G1
	if lv == 0 {
		goto cR
	}
cS:
	lw = m.G1
	if lw == 0 {
		goto cT
	}
	bg = be
	bh = bf
f:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(cN == 1) != 0 {
		goto cU
	}
cV:
	lC = m.G1
	if lC == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lM = m.G1
	if lM == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 6
		goto a
	}
	cP = fm
	goto am
cF:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 20
	lc = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(aB)))
	le = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	L = ld
	cL = le
	cM = lf
	aC = lh
	fa = lg
	goto cG
t:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = fl
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = fj
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 20
	fm = 0
	goto s
cH:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 4
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	cN = lo
	goto cI
cJ:
	ag = fa
	goto cK
cL:
	if ag != 0 {
		bg = aC
		bh = ag
		goto f
	}
	if L&3 != 0 {
		bg = aC
		bh = ag
		goto f
	}
	lr = *(*int32)(unsafe.Add(a, uint32(L)))
	if lr&31 != 12 {
		bg = aC
		bh = ag
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(L+16)))
	fc = fb & -2
	fd = fc
	be = fb
	bf = fc
	goto cM
cN:
	cO = fd
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 27866300 {
		goto cS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cO+52)))
	if fe != 0 {
		cO = fe
		goto cX
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn5123(m, bf, 27866300)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		fj = be
		fk = bf
		fl = 0
		goto t
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	fg = L + 20
	if be&1 != 0 {
		goto cY
	}
	lx = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = lx
cZ:
	ly = *(*int32)(unsafe.Add(a, uint32(fh)))
	m.StepsLeft = b - 1
	lz = Fn8023(m, ly, cL, cM)
	a = m.M
	b = m.StepsLeft
	fm = L
	goto s
cY:
	fh = fg
	goto cZ
cU:
	m.StepsLeft = b - 1
	Fn5124(m, L, 25217438)
	a = m.M
	b = m.StepsLeft
	fi = 1
	lB = m.G1
	if lB == fi {
		fj = bg
		fk = bh
		fl = fi
		goto t
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cQ = 0
	lO = m.G1
	if lO == 2 {
		goto c0
	}
	bj = K
	aE = v
	fn = cQ
	cR = cQ
c1:
	lX = m.G1
	if lX == 2 {
		goto c2
	}
	cS = cQ
c3:
	l6 = m.G1
	if l6 == 0 {
		goto c4
	}
	w = fn
c5:
	l8 = m.G1
	fp = 0
	if base.B2i32(l8 == fp)|base.B2i32(cS == fp) != 0 {
		goto c6
	}
	cT = cR
c7:
	mb = m.G1
	if mb == 0 {
		goto c8
	}
	cV = bj
	bk = aE
c9:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(cS == 1) != 0 {
		goto da
	}
	fv = bk
db:
	ml = m.G1
	if ml == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mv = m.G1
	if mv == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = cP
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 7
		goto a
	}
	F = fA
	goto ao
c0:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 16
	lS = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(bi)))
	lU = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = lT
	aE = lW
	fn = lU
	cR = lV
	goto c1
v:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = fz
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = fw
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = fy
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 16
	fA = 0
	goto u
c2:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cS = l5
	goto c3
c4:
	l7 = m.G0
	fo = l7 - 96
	m.G0 = fo
	w = fo
	goto c5
c6:
	m.StepsLeft = b - 1
	l9 = Fn9094(m, aE)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		fw = bj
		fx = aE
		fy = cR
		fz = 0
		goto v
	}
	cT = l9
	goto c7
c8:
	fq = 0
	base.MemoryFill(m, w+4, fq, int32(72))
	m.StepsLeft = b - 1
	mc = Fn12388(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	md = Fn12387(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	me = Fn12391(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mf = Fn12390(m)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(w)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 30
	fr = -1
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = fr
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = fr
	mg = *(*int32)(unsafe.Add(a, _consts[54]))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+540)))
	if mc != md {
		goto dd
	}
	cU = fq
de:
	if me == mf {
		goto df
	}
	fs = cU | 2048
dg:
	*(*uint16)(unsafe.Add(a, uint32(w)+72)) = uint16(fs)
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = mh
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = cT
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = w + 4
	ft = w + 76
	cV = ft
	bk = ft
	goto c9
dd:
	cU = 1024
	goto de
df:
	fs = cU
	goto dg
da:
	m.StepsLeft = b - 1
	mj = Fn5301(m, 4312, cV, 4313, bk)
	a = m.M
	b = m.StepsLeft
	fu = 1
	mk = m.G1
	if mk == fu {
		fw = cV
		fx = bk
		fy = cT
		fz = fu
		goto v
	}
	fv = mj
	goto db
dc:
	m.G0 = w + 96
	fA = fv
	goto u
ap:
	bm = 0
	mx = m.G1
	if mx == 2 {
		goto dh
	}
	B = F
	fB = bm
	ah = bm
	fC = bm
di:
	mG = m.G1
	if mG == 2 {
		goto dj
	}
	cW = bm
dk:
	mN = m.G1
	if mN == 0 {
		goto dl
	}
	ai = fB
	R = fC
dm:
	mO = m.G1
	if mO == 0 {
		goto dn
	}
	cX = ai
	aF = ah
	aG = R
do:
	mQ = m.G1
	if mQ == 0 {
		goto dp
	}
	cZ = cX
dq:
	mR = m.G1
	fF = 0
	if base.B2i32(mR == fF)|base.B2i32(cW == fF) != 0 {
		goto dr
	}
ds:
	mT = m.G1
	if mT == 0 {
		goto dt
	}
	fG = cZ
du:
	mU = m.G1
	if mU == 0 {
		goto dv
	}
	fI = B
	fJ = fG
dw:
	c1 = fI
	bp = fJ
	c2 = aF
	c3 = aG
w:
	mW = m.G1
	if mW == 0 {
		goto dx
	}
	aH = c1
	bq = bp
	br = c2
	bs = c3
g:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(cW == 1) != 0 {
		goto dy
	}
dz:
	mZ = m.G1
	if mZ == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m9 = m.G1
	if m9 == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = F
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 8
		goto a
	}
	J = fQ
	goto aq
dh:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 16
	mB = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(bn)))
	mD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	B = mC
	fB = mD
	ah = mF
	fC = mE
	goto di
y:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = fP
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = fL
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = fN
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 16
	fQ = 0
	goto x
dj:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	cW = mM
	goto dk
dl:
	ai = 0
	R = base.B2i32(B == 2)
	goto dm
dn:
	if R != 0 {
		c1 = B
		bp = ai
		c2 = ah
		c3 = R
		goto w
	}
	if B == 0 {
		aH = B
		bq = ai
		br = ah
		bs = R
		goto g
	}
	if B&3 != 0 {
		aH = B
		bq = ai
		br = ah
		bs = R
		goto g
	}
	mP = *(*int32)(unsafe.Add(a, uint32(B)))
	if mP&31 != 12 {
		aH = B
		bq = ai
		br = ah
		bs = R
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B+16)))
	fE = fD & -2
	cX = fE
	aF = fD
	aG = fE
	goto do
dp:
	bo = cX
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 27866364 {
		fG = bo
		goto du
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bo+52)))
	if cY != 0 {
		bo = cY
		goto dB
	}
	cZ = cY
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn5123(m, aG, 27866364)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		fL = B
		fM = cZ
		fN = aF
		fO = aG
		fP = 0
		goto y
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	fH = B + 20
	c0 = aF & 1
	if c0 != 0 {
		c1 = c0
		bp = fH
		c2 = aF
		c3 = aG
		goto w
	}
	mV = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = c0
	fJ = mV
	goto dw
dx:
	fQ = bp
	goto x
dy:
	m.StepsLeft = b - 1
	Fn5124(m, aH, 25306841)
	a = m.M
	b = m.StepsLeft
	fK = 1
	mY = m.G1
	if mY == fK {
		fL = aH
		fM = bq
		fN = br
		fO = bs
		fP = fK
		goto y
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fR = 0
	nb = m.G1
	if nb == 2 {
		goto dC
	}
	bu = 25332419
	S = 16
	fS = fR
dD:
	nj = m.G1
	if nj == 2 {
		goto dE
	}
	bv = fR
dF:
	nq = m.G1
	if nq == 0 {
		goto dG
	}
	C = fS
dH:
	ns = m.G1
	if ns == 0 {
		goto dI
	}
	c6 = bu
dJ:
	nt = m.G1
	fU = 0
	if base.B2i32(nt == fU)|base.B2i32(bv == fU) != 0 {
		goto dK
	}
dL:
	nv = m.G1
	if nv == 0 {
		goto dM
	}
	bw = c6
z:
	nw = m.G1
	if nw == 0 {
		goto dN
	}
	bx = bw
dO:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(bv == 1) != 0 {
		goto dP
	}
	c7 = bx
dQ:
	nC = m.G1
	if nC == 0 {
		goto dR
	}
	by = c7
	c8 = S
dS:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(bv == 2) != 0 {
		goto dT
	}
	fW = by
dU:
	nG = m.G1
	if nG == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nQ = m.G1
	if nQ == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = F
		n = x
		o = e
		p = J
		q = y
		r = t
		s = 9
		goto a
	}
	N = fX
	goto as
dC:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 12
	nf = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(c4)))
	nh = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	bu = ng
	S = ni
	fS = nh
	goto dD
h:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = db
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = c9
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = C
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 12
	fX = 0
	goto A
dE:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	bv = np
	goto dF
dG:
	nr = m.G0
	c5 = nr - 32
	m.G0 = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = 1610612736
	C = c5
	goto dH
dI:
	if bu != 0 {
		bw = bu
		goto z
	}
	fT = 25404709
	if S == 0 {
		bw = fT
		goto z
	}
	c6 = fT
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		c9 = c6
		da = S
		db = 0
		goto h
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = S
	nx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = nx
	ny = 0
	*(*uint16)(unsafe.Add(a, uint32(C)+30)) = uint16(ny)
	bx = C + 4
	goto dO
dP:
	m.StepsLeft = b - 1
	nA = Fn9528(m, bx)
	a = m.M
	b = m.StepsLeft
	fV = 1
	nB = m.G1
	if nB == fV {
		c9 = bx
		da = S
		db = fV
		goto h
	}
	c7 = nA
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = c7
	by = C + 4
	c8 = C + 30
	goto dS
dT:
	m.StepsLeft = b - 1
	nE = Fn9502(m, 28512176, by, c8)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		c9 = by
		da = c8
		db = 2
		goto h
	}
	fW = nE
	goto dU
dV:
	m.G0 = C + 32
	fX = fW
	goto A
at:
	m.StepsLeft = b - 1
	nS = Fn6021(m, z, v)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = F
		n = x
		o = e
		p = J
		q = N
		r = t
		s = 10
		goto a
	}
	aI = nS
	goto au
av:
	aj = x
	goto aw
ax:
	fY = nU
	goto ay
az:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(f == 11) != 0 {
		goto dW
	}
	ak = aI
dX:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(f == 12) != 0 {
		goto dY
	}
	aJ = aj
dZ:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(f == 13) != 0 {
		goto d0
	}
	bE = t
d1:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(f == 14) != 0 {
		goto d2
	}
	f9 = z
d3:
	dh = f9
	bF = ak
	di = aJ
	dj = bE
	goto aA
dW:
	fZ = 2
	f0 = 0
	nX = m.G1
	if nX == fZ {
		goto d4
	}
	bA = fZ
	bB = v
	bC = 1
	dd = f0
d5:
	n6 = m.G1
	if n6 == 2 {
		goto d6
	}
	de = f0
d7:
	od = m.G1
	f1 = 0
	if base.B2i32(od == f1)|base.B2i32(de == f1) != 0 {
		goto d8
	}
	df = dd
d9:
	if bC != 0 {
		goto ea
	}
	f2 = 1
eb:
	og = m.G1
	if og != 0 {
		goto ec
	}
	dg = f2
ed:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(de == 1) != 0 {
		goto ee
	}
	f4 = bA
ef:
	ok = m.G1
	if ok == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ou = m.G1
	if ou == 1 {
		g = d
		h = v
		i = z
		j = aI
		k = u
		l = F
		n = aj
		o = e
		p = J
		q = N
		r = t
		s = 11
		goto a
	}
	ak = f8
	goto dX
d4:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 16
	n1 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(n1)))
	n2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	n3 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = n2
	bB = n5
	bC = n3
	dd = n4
	goto d5
C:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = f7
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = f6
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 16
	f8 = 0
	goto B
d6:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 4
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	de = oc
	goto d7
d8:
	m.StepsLeft = b - 1
	oe = Fn4610(m, bB)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		f5 = bC
		f6 = dd
		f7 = 0
		goto C
	}
	df = oe
	goto d9
ea:
	f2 = 2
	goto eb
ec:
	dg = bC
	goto ed
ee:
	m.StepsLeft = b - 1
	oi = Fn5472(m, bA, bB, df, dg)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	oj = m.G1
	if oj == f3 {
		f5 = dg
		f6 = df
		f7 = f3
		goto C
	}
	f4 = oi
	goto ef
eg:
	f8 = f4
	goto B
dY:
	m.StepsLeft = b - 1
	ow = Fn9523(m, v)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		g = d
		h = v
		i = z
		j = ak
		k = u
		l = F
		n = aj
		o = e
		p = J
		q = N
		r = t
		s = 12
		goto a
	}
	aJ = ow
	goto dZ
d0:
	m.StepsLeft = b - 1
	oz = Fn9523(m, ak)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		g = d
		h = v
		i = z
		j = ak
		k = u
		l = F
		n = aJ
		o = e
		p = J
		q = N
		r = t
		s = 13
		goto a
	}
	bE = oz
	goto d1
d2:
	m.StepsLeft = b - 1
	oC = Fn6037(m, z, aJ, bE)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		g = d
		h = v
		i = z
		j = ak
		k = u
		l = F
		n = aJ
		o = e
		p = J
		q = N
		r = bE
		s = 14
		goto a
	}
	f9 = oC
	goto d3
aB:
	aK = 0
	oF = m.G1
	if oF == 2 {
		goto eh
	}
	aL = F
	dk = N
	bG = v
	dl = bF
	dm = aK
	dn = aK
	do = aK
	dp = aK
ei:
	oS = m.G1
	if oS == 2 {
		goto ej
	}
	aM = aK
ek:
	oZ = m.G1
	ga = 0
	if base.B2i32(oZ == ga)|base.B2i32(aM == ga) != 0 {
		goto el
	}
	dq = dn
em:
	o2 = m.G1
	if o2 == 0 {
		goto en
	}
	aN = dq
	al = do
	aO = dp
eo:
	o4 = m.G1
	if o4 == 0 {
		goto ep
	}
	bH = aN
eq:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(aM == 1) != 0 {
		goto er
	}
	bI = bH
es:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(aM == 2) != 0 {
		goto et
	}
eu:
	dr = bI
D:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(aM == 3) != 0 {
		goto ev
	}
	ge = aL
ew:
	pf = m.G1
	if pf == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pp = m.G1
	if pp == 1 {
		g = d
		h = v
		i = dh
		j = bF
		k = u
		l = F
		n = di
		o = e
		p = J
		q = N
		r = dj
		s = 15
		goto a
	}
	gg = gf
	goto aC
eh:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 32
	oJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(P)))
	oL = *(*int32)(unsafe.Add(a, uint32(P)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(P)+16))
	oO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	oP = *(*int32)(unsafe.Add(a, uint32(P)+24))
	oQ = *(*int32)(unsafe.Add(a, uint32(P)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aL = oK
	dk = oR
	bG = oL
	dl = oM
	dm = oN
	dn = oO
	do = oP
	dp = oQ
	goto ei
b:
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = bM
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 4
	pl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = bL
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 32
	gf = 0
	goto E
ej:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	aM = oY
	goto ek
el:
	m.StepsLeft = b - 1
	o0 = Fn9178(m, aL)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		bJ = dn
		bK = do
		bL = dp
		bM = 0
		goto b
	}
	dq = o0
	goto em
en:
	gb = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	m.StepsLeft = b - 1
	o3 = Fn10250(m)
	a = m.M
	b = m.StepsLeft
	aN = gb
	al = o3
	aO = base.B2i32(gb < 0)
	goto eo
ep:
	if aO != 0 {
		dr = aN
		goto D
	}
	if al&-3 == 0 {
		dr = aN
		goto D
	}
	m.StepsLeft = b - 1
	o5 = Fn10329(m)
	a = m.M
	b = m.StepsLeft
	if o5&8 != 0 {
		goto ey
	}
	gc = aN
ez:
	bH = gc
	goto eq
ey:
	gc = 0
	goto ez
er:
	m.StepsLeft = b - 1
	o7 = Fn10338(m, bH)
	a = m.M
	b = m.StepsLeft
	gd = 1
	o8 = m.G1
	if o8 == gd {
		bJ = bH
		bK = al
		bL = aO
		bM = gd
		goto b
	}
	bI = o7
	goto es
et:
	m.StepsLeft = b - 1
	pa = Fn6037(m, al, bG, bI)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		bJ = bI
		bK = al
		bL = aO
		bM = 2
		goto b
	}
	goto eu
ev:
	ds = 0
	m.StepsLeft = b - 1
	pd = Fn7136(m, aL, dk, bG, dl, ds, dm, ds, ds, 28476688, 2)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		bJ = dr
		bK = al
		bL = aO
		bM = 3
		goto b
	}
	ge = pd
	goto ew
ex:
	gf = ge
	goto E
aD:
	m.StepsLeft = b - 1
	Fn7419(m, J)
	a = m.M
	b = m.StepsLeft
	goto aE
aG:
	bN = 0
	ps = m.G1
	if ps == 2 {
		goto eA
	}
	am = u
	gh = bN
	gi = bN
eB:
	pA = m.G1
	if pA == 2 {
		goto eC
	}
	gj = bN
eD:
	pH = m.G1
	if pH == 0 {
		goto eE
	}
	dC = gh
	dD = gi
	gl = bN
eF:
	pL = m.G1
	if pL == 0 {
		goto eG
	}
	dE = am
eH:
	pN = m.G1
	gm = 0
	if base.B2i32(pN == gm)|base.B2i32(gj == gm) != 0 {
		goto eI
	}
F:
	pQ = m.G1
	if pQ == 0 {
		goto eJ
	}
G:
	p0 = m.G1
	if p0 == 1 {
		g = d
		h = dt
		i = du
		j = dv
		k = u
		l = dw
		n = dx
		o = e
		p = dy
		q = dz
		r = dA
		s = 16
		goto a
	}
	goto aH
eA:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 12
	pw = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(dB)))
	py = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	am = px
	gh = pz
	gi = py
	goto eB
eK:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = gn
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dC
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 12
	goto G
eC:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	gj = pG
	goto eD
eE:
	pI = *(*int32)(unsafe.Add(a, uint32(am+16)))
	pJ = *(*int32)(unsafe.Add(a, uint32(am+20)))
	gk = am + 8
	pK = *(*int32)(unsafe.Add(a, uint32(gk)))
	dC = pK
	dD = gk
	gl = base.B2i32(pI&(pJ^-1) == 0)
	goto eF
eG:
	if gl != 0 {
		goto F
	}
	pM = *(*int32)(unsafe.Add(a, uint32(am+28)))
	dE = pM
	goto eH
eI:
	gn = 0
	m.StepsLeft = b - 1
	pO = Fn10081(m, dE, gn)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto eK
	}
	goto F
eJ:
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 28
	goto G
aI:
	gp = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gp
	p2 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = p2
	goto aJ
aL:
	p4 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	gt = *(*int32)(unsafe.Add(a, uint32(p4+12)))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(gt+22))))
	bT = gt
	bU = base.B2i32(p5&16 == 0)
	goto aM
aN:
	if bU != 0 {
		dK = d
		dL = bT
		dM = bU
		dN = dG
		goto aR
	}
	gu = 8
	dH = *(*int32)(unsafe.Add(a, uint32(d+gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gw
	bV = c + gu
	bW = bT + 16
	dI = gv
	dJ = dH
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn11509(m, bV, bW, 0)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		g = bV
		h = bW
		i = an
		j = dI
		k = dJ
		l = bO
		n = bP
		o = e
		p = bQ
		q = bR
		r = bS
		s = 17
		goto a
	}
	goto aQ
aS:
	m.StepsLeft = b - 1
	qa = Fn11193(m, an, e)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		g = dK
		h = dL
		i = an
		j = dM
		k = dN
		l = bO
		n = bP
		o = e
		p = bQ
		q = bR
		r = bS
		s = 18
		goto a
	}
	gx = qa
	goto aT
aU:
	m.G0 = c + 192
	m.StepsLeft = b
	return
aW:
	bY = 0
	qe = m.G1
	if qe == 2 {
		goto eL
	}
	ao = bX
	gy = bY
	gz = bY
eM:
	qm = m.G1
	if qm == 2 {
		goto eN
	}
	gA = bY
eO:
	qt = m.G1
	if qt == 0 {
		goto eP
	}
	dY = gy
	dZ = gz
	gC = bY
eQ:
	qx = m.G1
	if qx == 0 {
		goto eR
	}
	d0 = ao
eS:
	qz = m.G1
	gD = 0
	if base.B2i32(qz == gD)|base.B2i32(gA == gD) != 0 {
		goto eT
	}
H:
	qC = m.G1
	if qC == 0 {
		goto eU
	}
I:
	qM = m.G1
	if qM == 1 {
		g = dO
		h = dP
		i = dQ
		j = dR
		k = bX
		l = dS
		n = dT
		o = e
		p = dU
		q = dV
		r = dW
		s = 19
		goto a
	}
	goto aX
eL:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 12
	qi = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(dX)))
	qk = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	ql = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	ao = qj
	gy = ql
	gz = qk
	goto eM
eV:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = gE
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = dY
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 12
	goto I
eN:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 4
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	gA = qs
	goto eO
eP:
	qu = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	qv = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	gB = ao + 8
	qw = *(*int32)(unsafe.Add(a, uint32(gB)))
	dY = qw
	dZ = gB
	gC = base.B2i32(qu&(qv^-1) == 0)
	goto eQ
eR:
	if gC != 0 {
		goto H
	}
	qy = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	d0 = qy
	goto eS
eT:
	gE = 0
	m.StepsLeft = b - 1
	qA = Fn10081(m, d0, gE)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		goto eV
	}
	goto H
eU:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY + 28
	goto I
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 188
	qO = *(*int32)(unsafe.Add(a, uint32(c)+180))
	d2 = qO
	goto aZ
a0:
	qQ = m.G1
	if qQ == 2 {
		goto eW
	}
	d3 = d2
eX:
	qX = m.G1
	qY = m.G1
	if qY == 2 {
		goto eY
	}
	gF = 0
eZ:
	if base.B2i32(qX == 0)|base.B2i32(gF == 0) != 0 {
		goto e0
	}
e1:
	q6 = m.G1
	if q6 == 0 {
		goto e2
	}
e3:
	rh = m.G1
	if rh == 1 {
		g = d2
		h = dP
		i = dQ
		j = dR
		k = bX
		l = dS
		n = dT
		o = e
		p = dU
		q = dV
		r = dW
		s = 20
		goto a
	}
	goto a1
eW:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 4
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	d3 = qW
	goto eX
e4:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = 0
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	gG = 4
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + gG
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = d3
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + gG
	goto e3
eY:
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 - 4
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	gF = q4
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn5281(m, d3, 6, 10)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		goto e4
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7300(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, c1, c2, c3, c4, c5, z, c6, c7, c8, c9, da, db, dc, dd, de int32
	var b, bv, bw, bx, by, bz, f, d, e, df, dg, dh, di, dj, dk, dl int32
	var l, dm, dn, bA, bB, n, aO, g, do, an, P, bC, dp, bD, dq, aP int32
	var bE, dr, ds, bF, ao, h, i, dt, du, dv, C, dw, bG, aQ, dx, dy int32
	var dz, dA, dB, ap, dC, dD, dE, dF, aq, aR, aS, aT, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, bH, bI, dO, dP, bJ, dQ, dR, dS, dT, dU, dV, dW int32
	var ar, dX, dY, dZ, bK, d0, j, d1, bL, bM, d2, bN, R, d3, bO, bP int32
	var aU, d4, bQ, d5, S, aV, d6, bR, aW, as, k, d7, bS, bT, d8, aX int32
	var d9, ea, eb, ec, ed, aY, ee, ef, eg, T, bU, bV, eh, ei, ej, ek int32
	var el, em, en, bW, eo, bX, ep, at, au, eq, bY, aZ, er, es, F, et int32
	var a0, bZ, eu, b0, b1, ev, ew, ex, ey, ez, eA, a1, eB, eC, eD, b2 int32
	var b3, eE, b4, eF, eG, b5, av, b6, G, eH, eI, aw, D, eJ, eK, eL int32
	var eM, eN, eO, ax, eP, eQ, eR, eS, ay, a2, a3, a4, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, b7, b8, e1, e2, b9, e3, e4, e5, e6, e7, e8, e9 int32
	var az, fa, fb, fc, ca, fd, E, fe, cb, ff, fg, aA, fh, a5, fi, fj int32
	var fk, fl, fm, cc, fn, fo, aB, cd, fp, fq, fr, fs, ft, fu, fv, ce int32
	var fw, cf, H, cg, fx, fy, fz, ch, fA, fB, a6, fC, ci, fD, fE, fF int32
	var fG, fH, fI, fJ, cj, fK, fL, fM, ck, fN, cl, fO, a7, U, fP, cm int32
	var fQ, cn, co, A, aC, aD, aE, aF, V, aG, fR, cp, fS, cq, fT, fU int32
	var a8, fV, fW, cr, aH, a9, fX, cs, fY, fZ, ct, cu, cv, f0, f1, cw int32
	var cx, ba, bb, W, aI, bc, aJ, aK, f2, cy, bd, be, cz, f3, f4, X int32
	var o, I, J, K, L, N, O, f5, cA, cB, cC, bf, f6, f7, f8, cD int32
	var Y, Z, aa, ab, ac, ad, ae, Q, f9, cE, bg, bh, bi, bj, bk, bl int32
	var bm, ga, gb, aL, gc, gd, ge, af, ag, ah, ai, aj, ak, al, am, gf int32
	var cF, gg, gh, gi, gj, gk, gl, gm, cG, gn, gp, gq, gr, gs, gt, gu int32
	var cH, gv, gw, bn, gx, cI, cJ, gy, gz, gA, gB, gC, gD, gE, cK, gF int32
	var gG, gH, gI, gJ, gK, gL, cL, bo, cM, bp, bq, br, bs, bt, gM, gN int32
	var aM, aN, gO, gP, gQ, cN, cO, cP, cQ, cR, cS, cT, cU, gR, cV, gS int32
	var gT, gU, gV, gW, gX, gY, cW, gZ, g0, g1, g2, g3, g4, g5, cX, g6 int32
	var g7, bu, g8, cY, cZ, g9, ha, hb, hc, hd, he, hf, c0, hg, hh, hi int32
	var hj, hk, hl, hm, p, q, r, s, t, u, v, w, x, hn, ho, hp int32
	var hq, hr, hs, B, ht, hu, hv int32
	y = 0
	c1 = m.G1
	if c1 == 2 {
		goto m
	}
	b = l0
	bv = y
	bw = y
	bx = y
	by = y
	bz = y
	f = y
	d = y
	e = y
n:
	df = m.G1
	if df == 2 {
		goto o
	}
	l = y
p:
	dm = m.G1
	if dm == 0 {
		goto q
	}
	n = bv
	aO = bw
	g = bz
r:
	do = m.G1
	if do == 0 {
		goto s
	}
	ao = aO
	h = bx
	i = by
t:
	dt = m.G1
	if dt == 0 {
		goto u
	}
	C = ao
v:
	dw = m.G1
	bG = 0
	if base.B2i32(dw == bG)|base.B2i32(l == bG) != 0 {
		goto w
	}
	j = n
x:
	d1 = m.G1
	if d1 == 0 {
		goto y
	}
	S = j
	aV = C
z:
	d6 = m.G1
	if d6 == 0 {
		goto A
	}
	as = aV
	k = h
B:
	d7 = m.G1
	if d7|as == 0 {
		goto C
	}
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	b4 = i
E:
	eF = m.G1
	if eF == 0 {
		goto F
	}
	b5 = S
G:
	av = b5
	b6 = as
	G = b4
H:
	eH = m.G1
	if eH == 0 {
		goto I
	}
	aw = b6
	D = f
J:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	E = av
L:
	fe = m.G1
	if fe == 0 {
		goto M
	}
	aA = aw
N:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(l == 3) != 0 {
		goto O
	}
	cl = aA
P:
	fO = m.G1
	if fO == 0 {
		goto Q
	}
	A = E
	aC = cl
	aD = k
	aE = G
	aF = D
	V = d
	aG = e
R:
	fR = m.G1
	if aC != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	aH = aE
	a9 = V
V:
	fX = m.G1
	if fX == 0 {
		goto W
	}
	cw = aC
	cx = aD
X:
	ba = A
	bb = cw
	W = cx
	aI = aH
	bc = aF
	aJ = a9
	aK = aG
f:
	f2 = m.G1
	if f2 == 0 {
		goto Y
	}
	X = b
	o = ba
	I = bb
	J = W
	K = aI
	L = bc
	N = aJ
	O = aK
b:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	bf = X
aa:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(l == 5) != 0 {
		goto ab
	}
	cD = bf
ac:
	Y = o
	Z = I
	aa = J
	ab = K
	ac = L
	ad = N
	ae = O
	Q = cD
c:
	f9 = m.G1
	if f9 == 0 {
		goto ad
	}
	cE = Q
	bg = Y
	bh = Z
	bi = aa
	bj = ab
	bk = ac
	bl = ad
	bm = ae
ae:
	ga = m.G1
	if ga == 0 {
		goto af
	}
	aL = cE
ag:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
ai:
	ge = m.G1
	if ge == 0 {
		goto aj
	}
	af = aL
	ag = bg
	ah = bh
	ai = bi
	aj = bj
	ak = bk
	al = bl
	am = bm
d:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(l == 7) != 0 {
		goto ak
	}
al:
	gL = m.G1
	if gL == 0 {
		goto am
	}
	cL = af
	bo = ag
	cM = ah
	bp = ai
	bq = aj
	br = ak
	bs = al
	bt = am
an:
	gM = m.G1
	if gM == 0 {
		goto ao
	}
	aM = cL
	aN = cM
ap:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(l == 8) != 0 {
		goto aq
	}
ar:
	gQ = m.G1
	if gQ == 0 {
		goto as
	}
	cN = aM
	cO = bo
	cP = aN
	cQ = bp
	cR = bq
	cS = br
	cT = bs
	cU = bt
at:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(l == 9) != 0 {
		goto au
	}
av:
	hm = m.G1
	if hm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 36
	c5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	da = *(*int32)(unsafe.Add(a, uint32(z)+20))
	db = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+32))
	de = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b = c6
	bv = de
	bw = c7
	bx = c8
	by = da
	bz = c9
	f = db
	d = dc
	e = dd
	goto n
a:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = x
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = w
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 36
	m.StepsLeft = c
	return 0
o:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	l = dl
	goto p
q:
	dn = m.G0
	bA = dn - 32
	m.G0 = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	n = bB
	aO = base.B2i32(bB == 0)
	g = bA
	goto r
s:
	if aO != 0 {
		goto e
	}
	if n&3 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an&31 != 5 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dp = base.B2i32(bC <= P)
	if bC <= P {
		af = b
		ag = n
		ah = dp
		ai = an
		aj = P
		ak = f
		al = d
		am = e
		goto d
	}
	bD = n + 16
	if an&8192 != 0 {
		goto ax
	}
	aP = bD
ay:
	bE = b + 20
	*(*int32)(unsafe.Add(a, uint32(bE))) = P + 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aP+P))))
	Y = aP
	Z = bE
	aa = an
	ab = P
	ac = f
	ad = d
	ae = e
	Q = dr
	goto c
e:
	ds = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = base.B2i32(0 < bF)
	h = ds
	i = bF
	goto t
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	aP = dq
	goto ay
u:
	if ao != 0 {
		S = n
		aV = ao
		goto z
	}
	du = base.B2i32(0 < h)
	if 0 < h {
		ba = n
		bb = du
		W = h
		aI = i
		bc = f
		aJ = d
		aK = e
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, _consts[74]))
	C = dv
	goto v
w:
	aQ = 0
	dx = m.G1
	if dx == 2 {
		goto az
	}
	aq = n
	aR = C
	aS = aQ
	aT = aQ
aA:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aB
	}
	bH = aQ
aC:
	if base.B2i32(dG == 0)|base.B2i32(bH == 0) != 0 {
		goto aD
	}
	bJ = aq
aE:
	dQ = m.G1
	if dQ == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d0 = m.G1
	if d0 == 1 {
		p = b
		q = n
		r = C
		s = h
		t = i
		u = f
		v = d
		w = e
		x = 0
		goto a
	}
	j = bK
	goto x
az:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = dC
	aR = dD
	aS = dE
	aT = dF
	goto aA
aG:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aT
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bK = 0
	goto g
aB:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bH = dN
	goto aC
aD:
	bI = 1
	m.StepsLeft = c - 1
	dO = Fn10918(m, aq, aR, aS, aT, bI)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == bI {
		goto aG
	}
	bJ = dO
	goto aE
aF:
	bK = bJ
	goto g
y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	bM = base.B2i32(bL == 0)
	if bL == 0 {
		cL = bM
		bo = j
		cM = C
		bp = h
		bq = i
		br = f
		bs = d
		bt = e
		goto an
	}
	if j == 2 {
		cN = bM
		cO = j
		cP = C
		cQ = h
		cR = i
		cS = f
		cT = d
		cU = e
		goto at
	}
	d2 = base.B2i32(j == 0)
	if j == 0 {
		X = d2
		o = j
		I = C
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	bN = j & 3
	if bN != 0 {
		X = bN
		o = j
		I = C
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	d3 = base.B2i32(R&31 != 5)
	if R&31 != 5 {
		X = R
		o = j
		I = d3
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bP = base.B2i32(bO <= 0)
	if bO <= 0 {
		X = R
		o = j
		I = bP
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	aU = j + 16
	if R&8192 != 0 {
		goto aH
	}
	bQ = aU
aI:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	Y = aU
	Z = bP
	aa = h
	ab = i
	ac = f
	ad = d
	ae = e
	Q = d5
	goto c
aH:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	bQ = d4
	goto aI
A:
	if h != 0 {
		ba = S
		bb = aV
		W = h
		aI = i
		bc = f
		aJ = d
		aK = e
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i < bR {
		goto aJ
	}
	aW = bR
aK:
	as = base.B2i32(aW+1073741824 < 0)
	k = aW
	goto B
aJ:
	aW = i
	goto aK
C:
	bS = 1
	bT = k << (uint(bS) % 32)
	av = S
	b6 = bT
	G = bT | bS
	goto H
D:
	aX = 0
	d9 = m.G1
	if d9 == 2 {
		goto aL
	}
	T = k
	bU = aX
	bV = aX
aM:
	eh = m.G1
	if eh == 2 {
		goto aN
	}
	bW = aX
aO:
	eo = m.G1
	if eo == 0 {
		goto aP
	}
	at = bU
	au = bV
aQ:
	eq = m.G1
	bY = 0
	if base.B2i32(eq == bY)|base.B2i32(bW == bY) != 0 {
		goto aR
	}
	F = at
aS:
	et = m.G1
	if et == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = 1
	eE = m.G1
	if eE == b3 {
		p = b
		q = S
		r = as
		s = k
		t = i
		u = f
		v = d
		w = e
		x = b3
		goto a
	}
	b4 = b2
	goto E
aL:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aY)))
	ef = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	T = ee
	bU = ef
	bV = eg
	goto aM
aU:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = au
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	b2 = 0
	goto h
aN:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bW = en
	goto aO
aP:
	bX = T >> 31
	ep = *(*int32)(unsafe.Add(a, _consts[62]))
	at = ep
	au = bX ^ T - bX
	goto aQ
aR:
	aZ = 1
	m.StepsLeft = c - 1
	er = Fn4221(m, at, aZ, aZ)
	a = m.M
	c = m.StepsLeft
	es = m.G1
	if es == aZ {
		goto aU
	}
	F = er
	goto aS
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0&16384 != 0 {
		goto aV
	}
	eu = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = au
	b0 = a0
	b1 = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = b1
	if T < 0 {
		goto aX
	}
aY:
	b2 = F
	goto h
aV:
	bZ = a0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	b0 = bZ
	b1 = au
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(F))) = b0 & -8193
	goto aY
F:
	eG = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = eG
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	eI = *(*int32)(unsafe.Add(a, _consts[75]))
	aw = g + 24
	D = eI
	goto J
K:
	eK = m.G1
	if eK == 2 {
		goto aZ
	}
	ay = av
	a2 = D
	a3 = 1
	a4 = aw
a0:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto a1
	}
	b7 = 0
a2:
	if base.B2i32(eT == 0)|base.B2i32(b7 == 0) != 0 {
		goto a3
	}
	b9 = ay
a4:
	e3 = m.G1
	if e3 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fd = m.G1
	if fd == 1 {
		p = b
		q = av
		r = aw
		s = k
		t = G
		u = D
		v = d
		w = e
		x = 2
		goto a
	}
	E = ca
	goto L
aZ:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = eP
	a2 = eQ
	a3 = eR
	a4 = eS
	goto a0
a6:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a4
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	ca = 0
	goto i
a1:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	b7 = e0
	goto a2
a3:
	b8 = 1
	m.StepsLeft = c - 1
	e1 = Fn10918(m, ay, a2, a3, a4, b8)
	a = m.M
	c = m.StepsLeft
	e2 = m.G1
	if e2 == b8 {
		goto a6
	}
	b9 = e1
	goto a4
a5:
	ca = b9
	goto i
M:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	ff = base.B2i32(cb == 0)
	if cb == 0 {
		cE = b
		bg = E
		bh = ff
		bi = k
		bj = G
		bk = D
		bl = d
		bm = e
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	fg = base.B2i32(E == 2)
	if E == 2 {
		af = b
		ag = E
		ah = fg
		ai = k
		aj = G
		ak = D
		al = d
		am = e
		goto d
	}
	aA = g + 28
	goto N
O:
	a5 = 0
	fi = m.G1
	if fi == 2 {
		goto a7
	}
	aB = aA
	cd = a5
a8:
	fp = m.G1
	if fp == 2 {
		goto a9
	}
	ce = a5
ba:
	fw = m.G1
	if fw == 0 {
		goto bb
	}
	H = cd
	cg = a5
bc:
	fx = m.G1
	if fx == 0 {
		goto bd
	}
be:
	fz = m.G1
	ch = 0
	if base.B2i32(fz == ch)|base.B2i32(ce == ch) != 0 {
		goto bf
	}
	a6 = H
bg:
	fC = m.G1
	if fC == 0 {
		goto bh
	}
bi:
	ci = a6
bj:
	fD = m.G1
	if fD == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fN = m.G1
	if fN == 1 {
		p = b
		q = E
		r = aA
		s = k
		t = G
		u = D
		v = d
		w = e
		x = 3
		goto a
	}
	cl = ck
	goto P
a7:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cc)))
	fo = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aB = fn
	cd = fo
	goto a8
bl:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = H
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 8
	ck = 0
	goto j
a9:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	ce = fv
	goto ba
bb:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	H = cf
	cg = base.B2i32(cf == 0)
	goto bc
bd:
	if cg != 0 {
		goto k
	}
	if H&3 != 0 {
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if fy&31 == 5 {
		ci = H
		goto bj
	}
k:
	goto be
bf:
	m.StepsLeft = c - 1
	fA = Fn7669(m, H, 5, 25250815, 3377)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bl
	}
	a6 = fA
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6
	goto bi
bk:
	ck = ci
	goto j
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	U = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	fP = base.B2i32(U < k)
	if U < k {
		af = b
		ag = U
		ah = fP
		ai = k
		aj = a7
		ak = D
		al = d
		am = e
		goto d
	}
	cm = b + 4
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = b + 8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	A = U
	aC = base.B2i32(U <= co)
	aD = cm
	aE = a7
	aF = co
	V = fQ
	aG = cn
	goto R
S:
	cp = fR
	goto T
U:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(l == 4) != 0 {
		goto bm
	}
	a8 = V
bn:
	fV = m.G1
	if fV != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = A
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8
	fW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cr = fW
bp:
	aH = cr
	a9 = a8
	goto V
bm:
	cq = 1
	m.StepsLeft = c - 1
	fT = Fn5845(m, V, A, cq, aF)
	a = m.M
	c = m.StepsLeft
	fU = m.G1
	if fU == cq {
		p = b
		q = A
		r = aC
		s = aD
		t = aE
		u = aF
		v = V
		w = aG
		x = 4
		goto a
	}
	a8 = fT
	goto bn
bo:
	cr = aE
	goto bp
W:
	cs = aH + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if fY&32 != 0 {
		goto bq
	}
	ct = cs
br:
	if A == 0 {
		goto l
	}
	if A == 0 {
		goto l
	}
	base.MemoryCopy(m, a9, ct, A)
l:
	cu = b + 12
	*(*int32)(unsafe.Add(a, uint32(cu))) = A
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	cv = g + 28
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cv
	f0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = f1
	cx = f0
	goto X
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = fZ
	goto br
Y:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = W - cy
	bd = b + 20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	cz = be + cy
	*(*int32)(unsafe.Add(a, uint32(bd))) = cz
	f3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(be+f3))))
	Y = be
	Z = bd
	aa = W
	ab = aI
	ac = cz
	ad = aJ
	ae = aK
	Q = f4
	goto c
Z:
	cA = 1
	cB = 0
	cC = base.B2i32(o&cA == cB)
	if cC == cB {
		Y = o
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		Q = o >> (uint(cA) % 32)
		goto c
	}
	bf = cC
	goto aa
ab:
	m.StepsLeft = c - 1
	f7 = Fn7454(m, o)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		p = bf
		q = o
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 5
		goto a
	}
	cD = f7
	goto ac
ad:
	m.G0 = g + 32
	m.StepsLeft = c
	return Q & 255
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25294435
	gb = *(*int32)(unsafe.Add(a, _consts[73]))
	aL = gb
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn5083(m, aL, 25202065, g)
	a = m.M
	c = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		p = aL
		q = bg
		r = bh
		s = bi
		t = bj
		u = bk
		v = bl
		w = bm
		x = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cF = 0
	gg = m.G1
	if gg == 2 {
		goto bs
	}
	cG = cF
bt:
	gn = m.G1
	if gn == 2 {
		goto bu
	}
	cH = cF
bv:
	gv = m.G1
	if gv == 0 {
		goto bw
	}
	bn = cG
bx:
	gx = m.G1
	cI = 0
	if base.B2i32(gx == cI)|base.B2i32(cH == cI) != 0 {
		goto by
	}
bz:
	gz = m.G1
	if gz == 0 {
		goto bA
	}
bB:
	gK = m.G1
	if gK == 1 {
		p = af
		q = ag
		r = ah
		s = ai
		t = aj
		u = ak
		v = al
		w = am
		x = 7
		goto a
	}
	goto al
bs:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cG = gm
	goto bt
bC:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = cJ
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + cK
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bn
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + cK
	goto bB
bu:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cH = gu
	goto bv
bw:
	gw = *(*int32)(unsafe.Add(a, _consts[19]))
	bn = gw
	goto bx
by:
	cJ = 0
	m.StepsLeft = c - 1
	Fn5083(m, bn, 25176397, cJ)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25258078
	gN = *(*int32)(unsafe.Add(a, _consts[73]))
	aM = g + 16
	aN = gN
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn5083(m, aN, 25202065, aM)
	a = m.M
	c = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		p = aM
		q = bo
		r = aN
		s = bp
		t = bq
		u = br
		v = bs
		w = bt
		x = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cV = 0
	gS = m.G1
	if gS == 2 {
		goto bD
	}
	cW = cV
bE:
	gZ = m.G1
	if gZ == 2 {
		goto bF
	}
	cX = cV
bG:
	g6 = m.G1
	if g6 == 0 {
		goto bH
	}
	bu = cW
bI:
	g8 = m.G1
	cY = 0
	if base.B2i32(g8 == cY)|base.B2i32(cX == cY) != 0 {
		goto bJ
	}
bK:
	ha = m.G1
	if ha == 0 {
		goto bL
	}
bM:
	hl = m.G1
	if hl == 1 {
		p = cN
		q = cO
		r = cP
		s = cQ
		t = cR
		u = cS
		v = cT
		w = cU
		x = 9
		goto a
	}
	goto av
bD:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cW = gY
	goto bE
bN:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c0 = 4
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + c0
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bu
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + c0
	goto bM
bF:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cX = g5
	goto bG
bH:
	g7 = *(*int32)(unsafe.Add(a, _consts[76]))
	bu = g7
	goto bI
bJ:
	cZ = 0
	m.StepsLeft = c - 1
	Fn5083(m, bu, 25292998, cZ)
	a = m.M
	c = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bN
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, dY, dZ, d0, d1, d2, y, d3, d4, d5, d6, d7, d8, af, z, be int32
	var b9, ca, U, d9, ea, eb, ec, ed, ee, ef, d, eg, eh, cb, e, ag int32
	var ei, ej, cc, cd, aw, A, ah, ek, ce, bf, el, cf, bg, em, en, eo int32
	var ep, eq, bh, er, es, et, ai, cg, ch, eu, ev, ew, ex, ey, ez, eA int32
	var ci, eB, cj, eC, ax, ay, eD, ck, bi, eE, eF, J, eG, bj, cl, eH int32
	var cm, cn, eI, eJ, eK, eL, eM, eN, bk, eO, eP, eQ, co, eR, bl, eS int32
	var bm, aj, eT, az, cp, bn, cq, u, f, K, eU, ak, eV, eW, cr, al int32
	var c, eX, aA, eY, cs, eZ, aB, aC, e0, bo, e1, e2, e3, e4, e5, V int32
	var e6, e7, e8, e9, fa, fb, bp, aD, aE, aF, ct, cu, fc, fd, fe, ff int32
	var fg, fh, fi, bq, fj, fk, br, cv, fl, fm, fn, aG, aH, bs, fo, cw int32
	var cx, fp, fq, B, fr, fs, cy, aI, aJ, bt, ft, cz, cA, cB, fu, cC int32
	var cD, cE, cF, fv, cG, fw, fx, cH, cI, cJ, cK, fy, fz, fA, fB, fC int32
	var fD, W, fE, fF, fG, cL, cM, fH, s, fI, cN, aK, am, fJ, cO, fK int32
	var bu, bv, fL, fM, fN, cP, cQ, aL, fO, cR, fP, aM, an, fQ, bw, fR int32
	var fS, fT, fU, fV, X, fW, fX, fY, fZ, f0, f1, bx, aN, aO, aP, cS int32
	var cT, f2, f3, f4, f5, f6, f7, f8, by, f9, ga, bz, cU, gb, gc, gd int32
	var aQ, aR, bA, ge, cV, cW, gf, gg, C, gh, gi, cX, aS, aT, bB, gj int32
	var cY, cZ, c0, gk, c1, c2, c3, c4, gl, c5, gm, gn, c6, c7, c8, c9 int32
	var gp, gq, gr, gs, gt, gu, Y, gv, gw, gx, da, gy, q, gz, gA, db int32
	var bC, gB, gC, gD, ao, D, dc, Z, gE, dd, aa, gF, gG, gH, bD, gI int32
	var gJ, gK, de, bE, ap, aU, aV, gL, aW, gM, bF, gN, gO, gP, gQ, gR int32
	var bG, gS, gT, gU, aq, df, dg, gV, gW, gX, gY, gZ, g0, g1, dh, g2 int32
	var di, g3, aX, aY, g4, dj, bH, g5, g6, L, g7, bI, dk, g8, dl, dm int32
	var g9, ha, hb, hc, hd, he, bJ, hf, hg, hh, dn, hi, aZ, hj, hk, hl int32
	var hm, hn, ho, do, hp, hq, a0, bK, hr, hs, ht, hu, hv, hw, hx, hy int32
	var dp, hz, hA, dq, hB, hC, hD, hE, hF, hG, hH, dr, hI, hJ, hK, ds int32
	var hL, bL, hM, a1, a2, a3, a4, hN, dt, hO, hP, hQ, hR, hS, du, hT int32
	var bM, hU, hV, hW, hX, hY, hZ, h0, bN, h1, dv, h2, h3, a5, h4, h5 int32
	var dw, h6, dx, h7, dy, dz, h8, h9, ia, ib, ic, id, dA, ie, ig, ih int32
	var dB, ii, bO, ij, N, O, P, Q, ik, il, bP, im, in, io, ip, iq int32
	var bQ, ir, is, it, v, dC, dD, iu, iv, iw, ix, iy, iz, iA, dE, iB int32
	var dF, ar, iC, iD, iE, a6, bR, bS, iF, dG, dH, iG, iH, dI, iI, iJ int32
	var iK, iL, iM, iN, iO, bT, iP, iQ, iR, dJ, iS, bU, iT, R, S, w int32
	var E, F, iU, a7, as, iV, dK, iW, iX, iY, iZ, a8, i0, dL, i1, i2 int32
	var bV, i3, bW, bX, a9, bY, bZ, i4, dM, i5, i6, i7, i8, i9, ja, jb int32
	var dN, jc, jd, je, jf, jg, jh, ji, dO, jj, jk, b0, jl, dP, dQ, jm int32
	var jn, jo, jp, jq, jr, js, dR, jt, ju, jv, jw, jx, jy, jz, g, jA int32
	var h, i, j, k, l, n, jB, jC, jD, jE, jF, jG, G, jH, jI, jJ int32
	var dS, jK, jL, t, r, dT, ab, jM, dU, x, b1, dV, b2, b3, ba, at float64
	var dW, ac, b4, b5, dX, T, bb, bc, au, bd, jN, b6, ad, ae, H, I float64
	var b7, b8, o, p float64
	av = 0
	dS = float64(0)
	dY = m.G1
	if dY == 2 {
		goto x
	}
	af = l0
	z = l1
	be = l2
	b9 = av
	t = dS
	ca = av
	r = dS
	U = av
y:
	d9 = m.G1
	if d9 == 2 {
		goto z
	}
	d = av
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	e = b9
	ag = ca
C:
	ei = m.G1
	if ei == 0 {
		goto D
	}
	aw = af
	A = z
	ah = be
E:
	ek = m.G1
	if ek == 0 {
		goto F
	}
	bf = aw
G:
	el = m.G1
	cf = 0
	if base.B2i32(el == cf)|base.B2i32(d == cf) != 0 {
		goto H
	}
	bl = ah
I:
	eS = m.G1
	if eS == 0 {
		g = bl
		goto b
	}
	bm = bf
	aj = bl
h:
	eT = m.G1
	if eT == 0 {
		goto J
	}
	u = bm
	f = A
	K = aj
K:
	eU = m.G1
	if eU != 0 {
		goto L
	}
	ak = base.B2i32(f == 0)
M:
	eV = m.G1
	if eV == 0 {
		goto N
	}
	al = ak
	c = U
O:
	eX = m.G1
	if eX == 0 {
		goto P
	}
	aA = K
Q:
	eY = m.G1
	if eY == 0 {
		goto R
	}
	aB = aA
	aC = al
S:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 1) != 0 {
		goto T
	}
	s = aB
U:
	fI = m.G1
	if fI == 0 {
		goto V
	}
	aK = u
	ab = t
	am = aC
W:
	fJ = m.G1
	if fJ == 0 {
		goto X
	}
	bv = aK
Y:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 2) != 0 {
		goto Z
	}
aa:
	fN = m.G1
	if fN == 0 {
		goto ab
	}
	cQ = bv
	dU = ab
ac:
	aL = cQ
	x = dU
e:
	fO = m.G1
	if fO == 0 {
		goto ad
	}
	aM = aL
	an = f
	ba = x
	at = r
ae:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
	q = s
ag:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	bC = aM
ai:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 4) != 0 {
		goto aj
	}
ak:
	gD = m.G1
	if gD == 0 {
		g = q
		goto b
	}
	ao = bC
	D = an
	dc = q
	dW = ba
	Z = am
	ac = at
al:
	gE = m.G1
	if gE == 0 {
		goto am
	}
	aa = dc
	b5 = dW
an:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 5) != 0 {
		goto ao
	}
	bD = ao
ap:
	gI = m.G1
	if gI == 0 {
		goto aq
	}
	bE = bD
	ap = D
	aU = aa
	bb = b5
	aV = Z
	bc = ac
ar:
	gL = m.G1
	if gL != 0 {
		goto as
	}
	aW = bE >> 1
at:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	aZ = aW
av:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	bL = aU
ax:
	hM = m.G1
	if hM == 0 {
		g = bL
		goto b
	}
	a1 = aZ
	a2 = ap
	a3 = bL
	au = bb
	a4 = aV
	bd = bc
i:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	bO = a3
az:
	ij = m.G1
	if ij == 0 {
		g = bO
		goto b
	}
	N = a1
	O = a2
	P = bO
	ad = au
	Q = a4
	ae = bd
aA:
	ik = m.G1
	if ik == 0 {
		goto aB
	}
aC:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	bU = P
aE:
	iT = m.G1
	if iT == 0 {
		g = bU
		goto b
	}
	R = N
	S = O
	w = bU
	H = ad
	E = Q
	I = ae
	F = c
c:
	iU = m.G1
	if iU == 0 {
		goto aF
	}
	a7 = R
	as = S
aG:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	iX = m.G1
	if iX == 0 {
		goto aJ
	}
	a8 = a7
aK:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	bV = w
aM:
	i3 = m.G1
	if i3 == 0 {
		g = bV
		goto b
	}
	bW = a8
	bX = as
	a9 = bV
	b7 = H
	bY = E
	b8 = I
	bZ = F
j:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 12) != 0 {
		goto aN
	}
aO:
	jz = m.G1
	if jz == 0 {
		goto aP
	}
	g = a9
b:
	jA = m.G1
	if jA == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 40
	d2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jK = *(*float64)(unsafe.Add(a, uint32(y)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	jL = *(*float64)(unsafe.Add(a, uint32(y)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	af = d3
	z = d8
	be = d4
	b9 = d5
	t = jK
	ca = d6
	r = jL
	U = d7
	goto y
a:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = n
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(G)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = l
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 40
	m.StepsLeft = b
	return 0
z:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	d = ef
	goto A
B:
	eh = m.G0
	cb = eh - 16
	m.G0 = cb
	e = cb
	ag = base.B2i32(z&1 == 0)
	goto C
D:
	if ag != 0 {
		u = af
		f = z
		K = be
		goto K
	}
	ej = base.B2i32(z == 1)
	if z == 1 {
		bW = af
		bX = z
		a9 = ej
		b7 = t
		bY = ag
		b8 = r
		bZ = U
		goto j
	}
	cc = 1
	cd = af >> (uint(cc) % 32)
	aw = base.B2i32(cd != -1073741824)
	A = z >> (uint(cc) % 32)
	ah = cd
	goto E
F:
	if aw != 0 {
		bm = aw
		aj = ah
		goto h
	}
	ce = base.B2i32(A != -1)
	if A != -1 {
		bm = ce
		aj = ah
		goto h
	}
	bf = ce
	goto G
H:
	bg = 0
	em = m.G1
	if em == 2 {
		goto aR
	}
	ai = 1073741824
	cg = bg
	ch = bg
aS:
	eu = m.G1
	if eu == 2 {
		goto aT
	}
	ci = bg
aU:
	eB = m.G1
	if eB == 0 {
		goto aV
	}
	ax = cg
	ay = ch
aW:
	eD = m.G1
	ck = 0
	if base.B2i32(eD == ck)|base.B2i32(ci == ck) != 0 {
		goto aX
	}
	J = ax
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eR = m.G1
	if eR == 1 {
		h = bf
		i = A
		j = ah
		o = t
		k = ag
		p = r
		l = U
		n = 0
		goto a
	}
	bl = co
	goto I
aR:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bh)))
	es = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ai = er
	cg = es
	ch = et
	goto aS
a0:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ai
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = ay
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	co = 0
	goto k
aT:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	ci = eA
	goto aU
aV:
	cj = ai >> 31
	eC = *(*int32)(unsafe.Add(a, _consts[62]))
	ax = eC
	ay = cj ^ ai - cj
	goto aW
aX:
	bi = 1
	m.StepsLeft = b - 1
	eE = Fn4221(m, ax, bi, bi)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == bi {
		goto a0
	}
	J = eE
	goto aY
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if bj&16384 != 0 {
		goto a1
	}
	eH = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ay
	cm = bj
	cn = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = cn
	if ai < 0 {
		goto a3
	}
a4:
	co = J
	goto k
a1:
	cl = bj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	cm = cl
	cn = ay
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(J))) = cm & -8193
	goto a4
J:
	az = base.I32_div_s(aj, A)
	cp = aj - A*az
	if 0 < A {
		goto a5
	}
	if cp <= 0 {
		bn = az
		goto l
	}
a6:
	bn = az - 1
l:
	cq = 1
	g = bn<<(uint(cq)%32) | cq
	goto b
a5:
	if cp < 0 {
		goto a6
	}
	bn = az
	goto l
L:
	ak = ag
	goto M
N:
	if ak != 0 {
		R = u
		S = f
		w = K
		H = t
		E = ak
		I = r
		F = U
		goto c
	}
	if f&2 != 0 {
		R = u
		S = f
		w = K
		H = t
		E = ak
		I = r
		F = U
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	cr = eW & 31
	al = cr
	c = cr - 4
	goto O
P:
	switch c {
	case 0:
	default:
		N = u
		O = f
		P = K
		ad = t
		Q = al
		ae = r
		goto aA
	case 6:
		bE = u
		ap = f
		aU = K
		bb = t
		aV = al
		bc = r
		goto ar
	}
	aA = base.B2i32(K != 47)
	goto Q
R:
	if aA != 0 {
		ao = u
		D = f
		dc = aA
		dW = t
		Z = al
		ac = r
		goto al
	}
	cs = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cs
	eZ = *(*int32)(unsafe.Add(a, _consts[77]))
	aB = cs
	aC = eZ
	goto S
T:
	bo = 0
	e1 = m.G1
	if e1 == 2 {
		goto a7
	}
	bp = aB
	aD = aC
	aE = 4
	aF = 20
	ct = bo
	cu = bo
a8:
	fc = m.G1
	if fc == 2 {
		goto a9
	}
	bq = bo
ba:
	fj = m.G1
	if fj == 0 {
		goto bb
	}
	aG = bp
	aH = ct
	bs = cu
bc:
	fo = m.G1
	cw = 0
	if base.B2i32(fo == cw)|base.B2i32(bq == cw) != 0 {
		goto bd
	}
	B = aG
be:
	fr = m.G1
	fs = m.G1
	if fs != 0 {
		goto bf
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if B&3 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI&31 != 26 {
		goto f
	}
	if aI&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aI & -131078
	cA = aI
	cB = cy
bg:
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	cC = cA
	cD = cB
	cE = base.B2i32(fu&64 == 0)
bh:
	if cE != 0 {
		goto bi
	}
	cF = 1
bj:
	if cF != 0 {
		goto bk
	}
bl:
	fx = m.G1
	if fx == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cM = 1
	fH = m.G1
	if fH == cM {
		h = u
		i = f
		j = aB
		o = t
		k = aC
		p = r
		l = c
		n = cM
		goto a
	}
	s = cL
	goto U
a7:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)))
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bp = e6
	aD = fb
	aE = e7
	aF = e8
	ct = e9
	cu = fa
	goto a8
n:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cK
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bs
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	cL = 0
	goto m
a9:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bq = fi
	goto ba
bb:
	fk = m.G0
	br = fk - 16
	m.G0 = br
	cv = 12
	fl = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+cv)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+328)))
	aG = fn
	aH = br
	bs = br + cv
	goto bc
bd:
	cx = 1
	m.StepsLeft = b - 1
	fp = Fn5646(m, aG, aD, aE, cx, aF, bs)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == cx {
		cH = aG
		cI = aE
		cJ = aF
		cK = 0
		goto n
	}
	B = fp
	goto be
bf:
	cC = aE
	cD = aF
	cE = aD
	goto bh
f:
	aJ = int32(uint32(cy-12) >> 2)
	bt = 127
	ft = base.B2i32(uint32(aJ) < uint32(bt))
	if uint32(aJ) < uint32(bt) {
		goto bn
	}
	cz = bt
bo:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cz<<19 | 1610612736
	cA = ft
	cB = aJ
	goto bg
bn:
	cz = aJ
	goto bo
bi:
	cF = fr
	goto bj
bk:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(bq == 1) != 0 {
		goto bp
	}
bq:
	goto bl
bp:
	m.StepsLeft = b - 1
	Fn5647(m, B)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fw = m.G1
	if fw == cG {
		cH = B
		cI = cC
		cJ = cD
		cK = cG
		goto n
	}
	goto bq
bm:
	m.G0 = aH + 16
	cL = B
	goto m
V:
	cN = s + 12
	dT = base.F64_convert_i32_s(u >> 1)
	*(*float64)(unsafe.Add(a, uint32(cN))) = dT
	aK = base.B2i32(s == 0)
	ab = dT
	am = cN
	goto W
X:
	if aK != 0 {
		aL = aK
		x = ab
		goto e
	}
	cO = s & 3
	if cO != 0 {
		aL = cO
		x = ab
		goto e
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bu = fK & 8
	if bu != 0 {
		aL = bu
		x = ab
		goto e
	}
	bv = bu
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10611(m, s)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = bv
		i = f
		j = s
		o = ab
		k = am
		p = r
		l = c
		n = 2
		goto a
	}
	goto aa
ab:
	cP = s + 12
	jM = *(*float64)(unsafe.Add(a, uint32(cP)))
	cQ = cP
	dU = jM
	goto ac
ad:
	b1 = *(*float64)(unsafe.Add(a, uint32(f+12)))
	if base.F64_ne(b1, float64(0)) != 0 {
		goto br
	}
	if base.F64_eq(x, float64(0)) != 0 {
		b2 = x
		b3 = math.Float64frombits(uint64(0x7ff8000000000000))
		goto o
	}
	dV = base.F64_mul(x, base.F64_copysign(float64(1), b1))
	b2 = dV
	b3 = base.F64_mul(dV, math.Float64frombits(uint64(0x7ff0000000000000)))
o:
	cR = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR
	fP = *(*int32)(unsafe.Add(a, _consts[77]))
	aM = cR
	an = fP
	ba = b2
	at = b3
	goto ae
br:
	b2 = x
	b3 = base.F64_div(x, b1)
	goto o
af:
	bw = 0
	fR = m.G1
	if fR == 2 {
		goto bs
	}
	bx = aM
	aN = an
	aO = 4
	aP = 20
	cS = bw
	cT = bw
bt:
	f2 = m.G1
	if f2 == 2 {
		goto bu
	}
	by = bw
bv:
	f9 = m.G1
	if f9 == 0 {
		goto bw
	}
	aQ = bx
	aR = cS
	bA = cT
bx:
	ge = m.G1
	cV = 0
	if base.B2i32(ge == cV)|base.B2i32(by == cV) != 0 {
		goto by
	}
	C = aQ
bz:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto bA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if C&3 != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if aS&31 != 26 {
		goto g
	}
	if aS&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS & -131078
	cZ = aS
	c0 = cX
bB:
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	c1 = cZ
	c2 = c0
	c3 = base.B2i32(gk&64 == 0)
bC:
	if c3 != 0 {
		goto bD
	}
	c4 = 1
bE:
	if c4 != 0 {
		goto bF
	}
bG:
	gn = m.G1
	if gn == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		h = aM
		i = an
		j = s
		o = ba
		k = am
		p = at
		l = c
		n = 3
		goto a
	}
	q = da
	goto ag
bs:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 24
	fV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	fX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bx = fW
	aN = f1
	aO = fX
	aP = fY
	cS = fZ
	cT = f0
	goto bt
q:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = c9
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c6
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bA
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 24
	da = 0
	goto p
bu:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	by = f8
	goto bv
bw:
	ga = m.G0
	bz = ga - 16
	m.G0 = bz
	cU = 12
	gb = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb+cU)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+328)))
	aQ = gd
	aR = bz
	bA = bz + cU
	goto bx
by:
	cW = 1
	m.StepsLeft = b - 1
	gf = Fn5646(m, aQ, aN, aO, cW, aP, bA)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == cW {
		c6 = aQ
		c7 = aO
		c8 = aP
		c9 = 0
		goto q
	}
	C = gf
	goto bz
bA:
	c1 = aO
	c2 = aP
	c3 = aN
	goto bC
g:
	aT = int32(uint32(cX-12) >> 2)
	bB = 127
	gj = base.B2i32(uint32(aT) < uint32(bB))
	if uint32(aT) < uint32(bB) {
		goto bI
	}
	cY = bB
bJ:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = cY<<19 | 1610612736
	cZ = gj
	c0 = aT
	goto bB
bI:
	cY = aT
	goto bJ
bD:
	c4 = gh
	goto bE
bF:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(by == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn5647(m, C)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	gm = m.G1
	if gm == c5 {
		c6 = C
		c7 = c1
		c8 = c2
		c9 = c5
		goto q
	}
	goto bL
bH:
	m.G0 = aR + 16
	da = C
	goto p
ah:
	*(*float64)(unsafe.Add(a, uint32(q+12))) = at
	if q == 0 {
		g = q
		goto b
	}
	if q&3 != 0 {
		g = q
		goto b
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	db = gA & 8
	if db != 0 {
		g = q
		goto b
	}
	bC = db
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10611(m, q)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = bC
		i = an
		j = q
		o = ba
		k = am
		p = at
		l = c
		n = 4
		goto a
	}
	goto ak
am:
	b4 = *(*float64)(unsafe.Add(a, uint32(D+12)))
	dd = base.F64_eq(b4, float64(0))
	if dd != 0 {
		bW = ao
		bX = D
		a9 = dd
		b7 = b4
		bY = Z
		b8 = ac
		bZ = c
		goto j
	}
	aa = 1
	b5 = b4
	goto an
ao:
	m.StepsLeft = b - 1
	gG = Fn7465(m, ao, D, 47)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		h = ao
		i = D
		j = aa
		o = b5
		k = Z
		p = ac
		l = c
		n = 5
		goto a
	}
	bD = gG
	goto ap
aq:
	dX = *(*float64)(unsafe.Add(a, uint32(bD+12)))
	if base.F64_eq(dX, float64(0)) != 0 {
		g = aa
		goto b
	}
	T = base.F64_floor(dX)
	gJ = base.B2i32(base.F64_lt(T, float64(1.073741824e+09)) == 0)
	if base.F64_lt(T, float64(1.073741824e+09)) == 0 {
		a1 = gJ
		a2 = D
		a3 = aa
		au = T
		a4 = Z
		bd = ac
		goto i
	}
	gK = base.B2i32(base.F64_ge(T, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(T, float64(-1.073741824e+09)) == 0 {
		a1 = gK
		a2 = D
		a3 = aa
		au = T
		a4 = Z
		bd = ac
		goto i
	}
	de = 1
	g = base.I32_trunc_sat_f64_s(T)<<(uint(de)%32) | de
	goto b
as:
	aW = bE
	goto at
au:
	bF = 0
	gN = m.G1
	if gN == 2 {
		goto bM
	}
	aq = aW
	df = bF
	dg = bF
bN:
	gV = m.G1
	if gV == 2 {
		goto bO
	}
	dh = bF
bP:
	g2 = m.G1
	if g2 == 0 {
		goto bQ
	}
	aX = df
	aY = dg
bR:
	g4 = m.G1
	dj = 0
	if base.B2i32(g4 == dj)|base.B2i32(dh == dj) != 0 {
		goto bS
	}
	L = aX
bT:
	g7 = m.G1
	if g7 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hi = m.G1
	if hi == 1 {
		h = aW
		i = ap
		j = aU
		o = bb
		k = aV
		p = bc
		l = c
		n = 6
		goto a
	}
	aZ = dn
	goto av
bM:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bG)))
	gT = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aq = gS
	df = gT
	dg = gU
	goto bN
bV:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aY
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	dn = 0
	goto r
bO:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dh = g1
	goto bP
bQ:
	di = aq >> 31
	g3 = *(*int32)(unsafe.Add(a, _consts[62]))
	aX = g3
	aY = di ^ aq - di
	goto bR
bS:
	bH = 1
	m.StepsLeft = b - 1
	g5 = Fn4221(m, aX, bH, bH)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == bH {
		goto bV
	}
	L = g5
	goto bT
bU:
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if bI&16384 != 0 {
		goto bW
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = aY
	dl = bI
	dm = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = dm
	if aq < 0 {
		goto bY
	}
bZ:
	dn = L
	goto r
bW:
	dk = bI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	dl = dk
	dm = aY
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(L))) = dl & -8193
	goto bZ
aw:
	hk = m.G1
	if hk == 2 {
		goto b0
	}
	a0 = aZ
	bK = ap
b1:
	hr = m.G1
	hs = m.G1
	if hs == 2 {
		goto b2
	}
	dp = 0
b3:
	if base.B2i32(hr == 0)|base.B2i32(dp == 0) != 0 {
		goto b4
	}
	dq = a0
b5:
	hB = m.G1
	if hB == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hL = m.G1
	if hL == 1 {
		h = aZ
		i = ap
		j = aU
		o = bb
		k = aV
		p = bc
		l = c
		n = 7
		goto a
	}
	bL = ds
	goto ax
b0:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(do)))
	hq = *(*int32)(unsafe.Add(a, uint32(do)+4))
	a0 = hp
	bK = hq
	goto b1
b7:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = a0
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = bK
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	ds = 0
	goto s
b2:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dp = hy
	goto b3
b4:
	m.StepsLeft = b - 1
	hz = Fn4305(m, a0, bK, 47)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto b7
	}
	dq = hz
	goto b5
b6:
	ds = dq
	goto s
ay:
	dt = 0
	hO = m.G1
	if hO == 2 {
		goto b8
	}
	b6 = au
	bM = dt
b9:
	hU = m.G1
	if hU == 2 {
		goto ca
	}
	bN = dt
cb:
	h1 = m.G1
	dv = 0
	if base.B2i32(h1 == dv)|base.B2i32(bN == dv) != 0 {
		goto cc
	}
	a5 = bM
cd:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(bN == 1) != 0 {
		goto ce
	}
	dx = a5
cf:
	h7 = m.G1
	if h7 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ii = m.G1
	if ii == 1 {
		h = a1
		i = a2
		j = a3
		o = au
		k = a4
		p = bd
		l = c
		n = 8
		goto a
	}
	bO = dB
	goto az
b8:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 12
	hS = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(hS)))
	jN = *(*float64)(unsafe.Add(a, uint32(du)))
	hT = *(*int32)(unsafe.Add(a, uint32(du)+8))
	b6 = jN
	bM = hT
	goto b9
u:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = dz
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*float64)(unsafe.Add(a, uint32(dA))) = b6
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = dy
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 12
	dB = 0
	goto t
ca:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bN = h0
	goto cb
cc:
	m.StepsLeft = b - 1
	h2 = Fn4279(m, b6)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		dy = bM
		dz = 0
		goto u
	}
	a5 = h2
	goto cd
ce:
	m.StepsLeft = b - 1
	h5 = Fn4240(m, a5)
	a = m.M
	b = m.StepsLeft
	dw = 1
	h6 = m.G1
	if h6 == dw {
		dy = a5
		dz = dw
		goto u
	}
	dx = h5
	goto cf
cg:
	dB = dx
	goto t
aB:
	if N&-2 != 2 {
		R = N
		S = O
		w = P
		H = ad
		E = Q
		I = ae
		F = c
		goto c
	}
	if P != 47 {
		R = N
		S = O
		w = P
		H = ad
		E = Q
		I = ae
		F = c
		goto c
	}
	if Q != 15 {
		R = N
		S = O
		w = P
		H = ad
		E = Q
		I = ae
		F = c
		goto c
	}
	goto aC
aD:
	bP = 0
	im = m.G1
	if im == 2 {
		goto ch
	}
	v = O
	dC = bP
	dD = bP
ci:
	iu = m.G1
	if iu == 2 {
		goto cj
	}
	dE = bP
ck:
	iB = m.G1
	if iB == 0 {
		goto cl
	}
	a6 = v
	bR = dC
	bS = dD
cm:
	iF = m.G1
	dG = 0
	if base.B2i32(iF == dG)|base.B2i32(dE == dG) != 0 {
		goto cn
	}
	dI = a6
co:
	iI = m.G1
	if iI == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iS = m.G1
	if iS == 1 {
		h = N
		i = O
		j = P
		o = ad
		k = Q
		p = ae
		l = c
		n = 9
		goto a
	}
	bU = dJ
	goto aE
ch:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	is = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	v = ir
	dC = is
	dD = it
	goto ci
cq:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = dH
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = a6
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = bS
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 12
	dJ = 0
	goto v
cj:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dE = iA
	goto ck
cl:
	if v == 0 {
		goto w
	}
	if v&3 != 0 {
		goto w
	}
	ar = v + 4
d:
	iC = *(*int32)(unsafe.Add(a, uint32(ar)))
	iD = *(*int32)(unsafe.Add(a, uint32(v+16)))
	iE = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a6 = iE
	bR = iC
	bS = iD
	goto cm
w:
	switch v {
	case 0:
		ar = 28510708
		goto d
	default:
	case 2:
		goto cr
	case 6:
		goto cs
	}
	if v&1 != 0 {
		goto ct
	}
	dF = 28512220
cu:
	ar = dF
	goto d
cs:
	ar = 28510704
	goto d
cr:
	ar = 28510700
	goto d
ct:
	dF = 28510636
	goto cu
cn:
	dH = 0
	m.StepsLeft = b - 1
	iG = Fn8698(m, bR, bS, a6, dH)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		goto cq
	}
	dI = iG
	goto co
cp:
	dJ = dI
	goto v
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	a7 = e + 12
	as = e + 8
	goto aG
aH:
	dK = 1
	m.StepsLeft = b - 1
	Fn7433(m, a7, as, dK)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == dK {
		h = a7
		i = as
		j = w
		o = H
		k = E
		p = I
		l = F
		n = 10
		goto a
	}
	goto aI
aJ:
	iY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = iZ
	goto aK
aL:
	dL = 1
	m.StepsLeft = b - 1
	i1 = Fn10885(m, a8, w, dL, e)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == dL {
		h = a8
		i = as
		j = w
		o = H
		k = E
		p = I
		l = F
		n = 11
		goto a
	}
	bV = i1
	goto aM
aN:
	dM = 0
	i5 = m.G1
	if i5 == 2 {
		goto cv
	}
	dN = dM
cw:
	jc = m.G1
	if jc == 2 {
		goto cx
	}
	dO = dM
cy:
	jj = m.G1
	if jj == 0 {
		goto cz
	}
	b0 = dN
cA:
	jl = m.G1
	dP = 0
	if base.B2i32(jl == dP)|base.B2i32(dO == dP) != 0 {
		goto cB
	}
cC:
	jn = m.G1
	if jn == 0 {
		goto cD
	}
cE:
	jy = m.G1
	if jy == 1 {
		h = bW
		i = bX
		j = a9
		o = b7
		k = bY
		p = b8
		l = bZ
		n = 12
		goto a
	}
	goto aO
cv:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dN = jb
	goto cw
cF:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dQ
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	dR = 4
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dR
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = b0
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + dR
	goto cE
cx:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dO = ji
	goto cy
cz:
	jk = *(*int32)(unsafe.Add(a, _consts[79]))
	b0 = jk
	goto cA
cB:
	dQ = 0
	m.StepsLeft = b - 1
	Fn5083(m, b0, 25342413, dQ)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn8405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, gC, gD, gE, gF, gG, aa, gH, gI, gJ, gK, gL, j, l, dr, ds int32
	var D, gM, gN, gO, gP, gQ, gR, gS, d, gT, gU, dt, aD, r, gV, gW int32
	var du, dv, dw, dx, ab, gX, bC, gY, gZ, dy, aE, g0, bD, dz, g1, g2 int32
	var bE, dA, g3, g4, bF, dB, g5, g6, dC, aF, g7, bG, bH, G, bI, g8 int32
	var dD, g9, ha, ac, hb, dE, hc, hd, dF, he, aG, hf, hg, aH, hh, hi int32
	var hj, hk, hl, ad, hm, hn, ho, hp, hq, bJ, aI, dG, bK, dH, hr, hs int32
	var ht, hu, hv, hw, hx, bL, hy, dI, bM, bN, bO, hz, dJ, hA, hB, P int32
	var hC, dK, hD, hE, dL, bP, hF, dM, hG, hH, dN, dO, dP, hI, hJ, hK int32
	var hL, hM, hN, ae, hO, hP, hQ, dQ, hR, bQ, hS, s, hT, dR, hU, hV int32
	var B, dS, C, hW, dT, af, dU, dV, ag, hX, dW, ah, dX, dY, ai, hY int32
	var bR, aj, dZ, d0, ak, hZ, d1, d2, u, v, E, h0, aJ, bS, h1, d3 int32
	var d4, d5, d6, bT, bU, aK, Q, R, aL, d7, h2, d8, d9, ea, aM, al int32
	var h3, h4, bV, h5, eb, ec, ed, ee, h6, bW, h7, ef, bX, eg, eh, ei int32
	var ej, bY, aN, h8, h9, ia, aO, ib, ek, bZ, b0, ic, id, ie, el, am int32
	var an, ao, ig, aP, ih, aQ, ii, ij, ik, il, im, ap, in, io, ip, iq int32
	var ir, b1, aR, em, b2, en, is, it, iu, iv, iw, ix, iy, b3, iz, eo int32
	var b4, b5, b6, iA, ep, iB, iC, S, iD, eq, iE, iF, er, b7, iG, es int32
	var iH, iI, et, eu, ev, iJ, iK, iL, iM, iN, iO, aq, iP, iQ, iR, ew int32
	var iS, b8, iT, F, c, aS, k, iU, ex, iV, H, ey, iW, iX, iY, b9 int32
	var iZ, I, i0, i1, ez, i2, i3, i4, i5, i6, ca, i7, i8, i9, aT, J int32
	var eA, ja, jb, jc, jd, je, jf, jg, aU, jh, ji, cb, n, jj, eB, cc int32
	var jk, eC, jl, jm, aV, jn, jo, jp, aW, jq, jr, eD, js, cd, jt, aX int32
	var ce, ju, jv, jw, eE, jx, cf, cg, ch, jy, jz, jA, jB, jC, jD, ci int32
	var jE, jF, jG, eF, jH, cj, jI, ck, jJ, eG, jK, jL, jM, jN, jO, cl int32
	var jP, jQ, jR, aY, K, eH, jS, jT, jU, jV, jW, jX, jY, aZ, jZ, j0 int32
	var cm, o, j1, eI, cn, j2, eJ, j3, j4, a0, j5, j6, j7, a1, j8, j9 int32
	var eK, ka, co, kb, a2, cp, kc, kd, ke, eL, kf, cq, cr, cs, kg, kh int32
	var ki, kj, kk, kl, ct, km, kn, ko, eM, kp, cu, kq, cv, kr, eN, ks int32
	var kt, ku, kv, kw, cw, kx, ky, kz, a3, L, eO, kA, kB, kC, kD, kE int32
	var kF, kG, a4, kH, kI, cx, p, kJ, eP, cy, kK, eQ, kL, kM, a5, kN int32
	var kO, kP, a6, kQ, kR, eR, kS, cz, kT, a7, cA, kU, kV, kW, eS, kX int32
	var cB, cC, cD, kY, kZ, k0, k1, k2, k3, cE, k4, k5, k6, eT, k7, cF int32
	var k8, w, k9, a8, la, lb, ar, lc, ld, cG, le, eU, eV, eW, eX, lf int32
	var cH, lg, cI, lh, li, eY, eZ, a9, lj, lk, ll, cJ, lm, ba, ln, bb int32
	var lo, lp, lq, lr, ls, as, lt, lu, lv, lw, lx, cK, bc, e0, cL, e1 int32
	var ly, lz, lA, lB, lC, lD, lE, cM, lF, e2, cN, cO, cP, lG, e3, lH int32
	var lI, T, lJ, e4, lK, lL, e5, cQ, lM, e6, lN, lO, e7, e8, e9, lP int32
	var lQ, lR, lS, lT, lU, at, lV, lW, lX, fa, lY, cR, lZ, au, av, l2 int32
	var l3, l4, bd, l5, fb, l6, l7, l8, l9, ma, fc, mb, mc, x, U, md int32
	var me, mf, mg, mh, mi, mj, cS, mk, fd, ml, mm, fe, mn, mo, ff, mp int32
	var mq, fg, mr, fh, cT, ms, fi, mt, mu, cU, mv, fj, fk, mw, mx, fl int32
	var my, fm, be, mz, fn, fo, mA, mB, mC, mD, mE, mF, fp, mG, mH, mI int32
	var fq, mJ, cV, mK, bf, bg, mL, bh, mM, mN, mO, mP, mQ, bi, mR, mS int32
	var mT, mU, cW, fr, fs, ft, mV, mW, mX, mY, mZ, m0, m1, cX, m2, m3 int32
	var cY, m4, bj, bk, cZ, bl, m5, fu, m6, m7, bm, m8, m9, fv, fw, na int32
	var nb, fx, nc, fy, fz, nd, fA, fB, ne, nf, ng, nh, ni, nj, bn, nk int32
	var nl, nm, fC, nn, bo, no, fD, np, nq, nr, ns, nt, fE, nu, nv, y int32
	var V, nw, nx, ny, nz, nA, nB, nC, c0, nD, fF, nE, nF, fG, nG, nH int32
	var fH, nI, nJ, fI, nK, fJ, c1, nL, fK, nM, nN, c2, nO, fL, fM, nP int32
	var nQ, fN, nR, fO, bp, nS, fP, fQ, nT, nU, nV, nW, nX, nY, fR, nZ int32
	var n0, n1, fS, n2, c3, n3, q, c4, n4, n5, n6, c5, fT, fU, bq, n7 int32
	var fV, n8, n9, aw, oa, ob, ax, ay, oc, od, oe, br, of, fW, og, oh int32
	var oi, oj, ok, fX, ol, om, z, W, on, oo, op, oq, or, os, ot, c6 int32
	var ou, fY, ov, ow, fZ, ox, oy, f0, oz, oA, f1, oB, f2, c7, oC, f3 int32
	var oD, oE, c8, oF, f4, f5, oG, oH, f6, oI, f7, bs, oJ, f8, f9, oK int32
	var oL, oM, oN, oO, oP, ga, oQ, oR, oS, gb, oT, c9, oU, X, bt, bu int32
	var oV, gc, oW, oX, oY, oZ, o0, da, o1, o2, o3, N, O, gd, o4, o5 int32
	var o6, o7, o8, o9, pa, bv, pb, ge, Y, pc, bw, db, pd, gf, pe, pf int32
	var t, pg, gg, ph, pi, gh, pj, pk, bx, pl, pm, gi, pn, gj, dc, po int32
	var pp, gk, pq, dd, pr, gl, gm, ps, pt, pu, gn, by, pv, de, df, dg int32
	var dh, pw, px, py, pz, pA, pB, di, pC, pD, pE, gp, pF, dj, pG, bz int32
	var pH, bA, pI, pJ, pK, pL, pM, az, pN, pO, pP, pQ, pR, dk, bB, gq int32
	var dl, gr, pS, pT, pU, pV, pW, pX, pY, dm, pZ, gs, dn, do, dp, p0 int32
	var gt, p1, p2, Z, p3, gu, p4, p5, gv, dq, p6, gw, p7, p8, gx, gy int32
	var gz, p9, qa, qb, qc, qd, qe, aA, qf, qg, qh, gA, qi, gB, A, qj int32
	var e, f, g, h, i, qk, ql, qm, qn, qo, qp, aB, qq, qr, qs int32
	aC = 0
	gC = m.G1
	if gC == 2 {
		goto aa
	}
	j = l0
	l = l1
	dr = aC
	ds = aC
	D = aC
ab:
	gM = m.G1
	if gM == 2 {
		goto ac
	}
	d = aC
ad:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	aD = dr
	r = ds
af:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
	G = j
	bI = aD
ah:
	g8 = m.G1
	dD = 0
	if base.B2i32(g8 == dD)|base.B2i32(d == dD) != 0 {
		goto ai
	}
	ac = bI
aj:
	hb = m.G1
	if ac != 0 {
		goto ak
	}
	dE = 1
al:
	if dE != 0 {
		goto am
	}
	s = G
an:
	hT = m.G1
	if hT == 0 {
		goto ao
	}
	aM = ac
	al = D
ap:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	bY = l
	aN = aM
ar:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 3) != 0 {
		goto as
	}
	aO = bY
at:
	ib = m.G1
	if aO != 0 {
		goto au
	}
	ek = 1
av:
	if ek == 0 {
		am = s
		an = aO
		ao = aN
		goto f
	}
	bZ = aO
	b0 = aN
aw:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 4) != 0 {
		goto ax
	}
	el = s
ay:
	am = el
	an = bZ
	ao = b0
f:
	ig = m.G1
	if ig == 0 {
		goto az
	}
	aP = am
aA:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 5) != 0 {
		goto aB
	}
	b8 = aP
aC:
	iT = m.G1
	if iT == 0 {
		A = b8
		goto b
	}
	F = b8
	c = an
	aS = ao
	k = al
g:
	iU = m.G1
	ex = 1
	iV = m.G1
	if iV != 0 {
		goto aD
	}
	H = base.B2i32(F&ex == 0)
aE:
	if H != 0 {
		goto aF
	}
	ey = ex
aG:
	if ey != 0 {
		goto aH
	}
	I = F
aI:
	i0 = m.G1
	if i0 == 0 {
		goto aJ
	}
aK:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	cj = I
aM:
	jI = m.G1
	if jI == 0 {
		A = cj
		goto b
	}
	ck = cj
aN:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	cu = ck
aP:
	kq = m.G1
	if kq == 0 {
		A = cu
		goto b
	}
	cv = cu
aQ:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 9) != 0 {
		goto aR
	}
	cF = cv
aS:
	k8 = m.G1
	if k8 == 0 {
		A = cF
		goto b
	}
	w = cF
aT:
	k9 = m.G1
	if k9 != 0 {
		goto aU
	}
	a8 = w & 2
aV:
	la = m.G1
	if la == 0 {
		goto aW
	}
	ar = a8
aX:
	lc = m.G1
	if lc == 0 {
		goto aY
	}
	cI = ar
aZ:
	lh = m.G1
	if lh|cI == 0 {
		goto a0
	}
	a9 = cI
a1:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 10) != 0 {
		goto a2
	}
	cJ = w
a3:
	lm = m.G1
	if lm == 0 {
		goto a4
	}
	ba = cJ
a5:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(d == 11) != 0 {
		goto a6
	}
	cR = ba
a7:
	lZ = m.G1
	if lZ == 0 {
		A = cR
		goto b
	}
	au = cR
	av = a9
r:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(d == 12) != 0 {
		goto a8
	}
	bd = au
a9:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(d == 13) != 0 {
		goto ba
	}
	cV = bd
bb:
	mK = m.G1
	if mK == 0 {
		A = cV
		goto b
	}
	bf = cV
	bg = av
bc:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(d == 14) != 0 {
		goto bd
	}
	bo = bf
be:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 15) != 0 {
		goto bf
	}
	c3 = bo
bg:
	n3 = m.G1
	if n3 == 0 {
		A = c3
		goto b
	}
	q = c3
	c4 = bg
s:
	n4 = m.G1
	if n4 == 0 {
		goto bh
	}
	bq = c4
bi:
	n7 = m.G1
	if n7 == 0 {
		goto bj
	}
	ax = bq
	ay = k
bk:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 16) != 0 {
		goto bl
	}
	br = q
bm:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(d == 17) != 0 {
		goto bn
	}
	c9 = br
bo:
	oU = m.G1
	if oU == 0 {
		A = c9
		goto b
	}
	X = c9
	bt = ax
	bu = ay
t:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(d == 18) != 0 {
		goto bp
	}
	dj = bt
bq:
	pG = m.G1
	if pG == 0 {
		goto br
	}
	bz = X
bs:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(d == 19) != 0 {
		goto bt
	}
	gB = bz
bu:
	A = gB
b:
	qj = m.G1
	if qj == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 20
	gG = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aa)))
	gI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	j = gH
	l = gL
	dr = gI
	ds = gJ
	D = gK
	goto ab
a:
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = i
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 4
	qp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = h
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 20
	m.StepsLeft = b
	return 0
ac:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	d = gS
	goto ad
ae:
	gU = m.G0
	dt = gU + -64
	m.G0 = dt
	aD = base.B2i32(j&255 == 14)
	r = dt
	goto af
ag:
	if aD == 0 {
		goto bw
	}
	dx = aD
bx:
	ab = 0
	gX = m.G0
	bC = gX - 16
	if j == ab {
		goto h
	}
	if j&3 != 0 {
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(j)))
	if gY&31 != 20 {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bH = gZ
u:
	G = bH
	bI = dx
	goto ah
bw:
	gW = base.B2i32(j == 0)
	if j == 0 {
		F = j
		c = l
		aS = gW
		k = D
		goto g
	}
	du = j & 3
	if du != 0 {
		F = j
		c = l
		aS = du
		k = D
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	dw = base.B2i32(dv&31 != 20)
	if dv&31 != 20 {
		F = j
		c = l
		aS = dw
		k = D
		goto g
	}
	dx = dw
	goto bx
h:
	if 44799 < uint32(j) {
		goto by
	}
	dy = 8
bz:
	aE = int32(uint32(j) >> (uint(dy) % 32))
	if aE == 0 {
		bG = ab
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(g0) <= uint32(aE) {
		bG = ab
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = bD
	dz = bD + 20
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bD+16))))
	if g1&1 == 0 {
		goto bA
	}
	bE = dz
bB:
	dA = int32(uint32(aE) >> 9)
	g3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(g3) <= uint32(dA) {
		aF = ab
		goto w
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(g4+dA<<2)))
	if bF == 0 {
		aF = ab
		goto w
	}
	dB = bF + 20
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+16))))
	if g5&1 == 0 {
		goto bC
	}
	dC = dB
bD:
	aF = dC + aE&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bC + 12
	if aF == 0 {
		goto bE
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bG = g7
v:
	bH = bG
	goto u
by:
	dy = 12
	goto bz
bA:
	g2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	bE = g2
	goto bB
bC:
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = g6
	goto bD
bE:
	bH = 0
	goto u
ai:
	m.StepsLeft = b - 1
	g9 = Fn9706(m, G)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		e = G
		f = l
		g = bI
		h = D
		i = 0
		goto a
	}
	ac = g9
	goto aj
ak:
	dE = hb
	goto al
am:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 1) != 0 {
		goto bF
	}
	aG = G
bG:
	hf = m.G1
	if hf == 0 {
		goto bH
	}
bI:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(d == 2) != 0 {
		goto bJ
	}
	bQ = aG
bK:
	hS = m.G1
	if hS == 0 {
		A = bQ
		goto b
	}
	s = bQ
	goto an
bF:
	m.StepsLeft = b - 1
	hd = Fn9691(m, G)
	a = m.M
	b = m.StepsLeft
	dF = 1
	he = m.G1
	if he == dF {
		e = G
		f = l
		g = ac
		h = D
		i = dF
		goto a
	}
	aG = hd
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	goto bI
bJ:
	aH = 0
	hh = m.G1
	if hh == 2 {
		goto bL
	}
	bJ = 25374989
	aI = r
	dG = aH
	bK = aH
	dH = aH
bM:
	hr = m.G1
	if hr == 2 {
		goto bN
	}
	bL = aH
bO:
	hy = m.G1
	if hy == 0 {
		goto bP
	}
	bN = dG
	bO = dH
bQ:
	hz = m.G1
	dJ = 0
	if base.B2i32(hz == dJ)|base.B2i32(bL == dJ) != 0 {
		goto bR
	}
	P = bN
bS:
	hC = m.G1
	if hC == 0 {
		goto bT
	}
	bP = bK
bU:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(bL == 1) != 0 {
		goto bV
	}
bW:
	hH = m.G1
	if hH == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hR = m.G1
	if hR == 1 {
		e = aG
		f = l
		g = ac
		h = D
		i = 2
		goto a
	}
	bQ = dQ
	goto bK
bL:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 20
	hl = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bJ = hm
	aI = hq
	dG = hn
	bK = ho
	dH = hp
	goto bM
y:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dP
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bO
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 20
	dQ = 0
	goto x
bN:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bL = hx
	goto bO
bP:
	dI = m.G0
	bM = dI - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aI
	bN = dI
	bO = bM
	goto bQ
bR:
	m.StepsLeft = b - 1
	hA = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		dN = bN
		dO = bK
		dP = 0
		goto y
	}
	P = hA
	goto bS
bT:
	dK = P + 16
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if hD&32 != 0 {
		goto bY
	}
	dL = dK
bZ:
	bP = dL
	goto bU
bY:
	hE = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = hE
	goto bZ
bV:
	m.StepsLeft = b - 1
	Fn9413(m, P, bP, bJ, aI)
	a = m.M
	b = m.StepsLeft
	dM = 1
	hG = m.G1
	if hG == dM {
		dN = P
		dO = bP
		dP = dM
		goto y
	}
	goto bW
bX:
	m.G0 = bO + 16
	dQ = P
	goto x
ao:
	dR = s + 16
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hU&32 != 0 {
		goto b0
	}
	B = dR
b1:
	dS = 0
	C = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if B&3 == dS {
		goto z
	}
	if C == 0 {
		goto z
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hW == 0 {
		goto b2
	}
	dT = 1
	af = C - dT
	dU = 0
	dV = base.B2i32(af != dU)
	ag = B + dT
	if ag&3 == dU {
		u = ag
		v = af
		E = dV
		goto c
	}
	if af == 0 {
		u = ag
		v = af
		E = dV
		goto c
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hX == 0 {
		Q = ag
		R = af
		goto d
	}
	dW = 2
	ah = C - dW
	dX = 0
	dY = base.B2i32(ah != dX)
	ai = B + dW
	if ai&3 == dX {
		u = ai
		v = ah
		E = dY
		goto c
	}
	if ah == 0 {
		u = ai
		v = ah
		E = dY
		goto c
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if hY == 0 {
		Q = ai
		R = ah
		goto d
	}
	bR = 3
	aj = C - bR
	dZ = 0
	d0 = base.B2i32(aj != dZ)
	ak = B + bR
	if ak&bR == dZ {
		u = ak
		v = aj
		E = d0
		goto c
	}
	if aj == 0 {
		u = ak
		v = aj
		E = d0
		goto c
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if hZ == 0 {
		Q = ak
		R = aj
		goto d
	}
	d1 = 4
	d2 = C - d1
	u = B + d1
	v = d2
	E = base.B2i32(d2 != 0)
c:
	if E == 0 {
		goto A
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h0 == 0 {
		bU = u
		aK = v
		goto B
	}
	if uint32(v) < 4 {
		bU = u
		aK = v
		goto B
	}
	aJ = u
	bS = v
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d3 = h1 ^ 0
	d4 = -2139062144
	if (16843008-d3|d3)&d4 != d4 {
		Q = aJ
		R = bS
		goto d
	}
	d5 = 4
	d6 = aJ + d5
	bT = bS - d5
	if 3 < uint32(bT) {
		aJ = d6
		bS = bT
		goto b3
	}
	bU = d6
	aK = bT
B:
	if aK == 0 {
		goto A
	}
	Q = bU
	R = aK
d:
	aL = Q
	d7 = R
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if 0 == h2 {
		goto b5
	}
	d8 = 1
	d9 = d7 - d8
	if d9 != 0 {
		aL = aL + d8
		d7 = d9
		goto b4
	}
A:
	ea = 0
b6:
	aM = ea
	al = C
	goto ap
b0:
	hV = *(*int32)(unsafe.Add(a, uint32(dR)))
	B = hV
	goto b1
z:
	u = B
	v = C
	E = base.B2i32(C != dS)
	goto c
b2:
	Q = B
	R = C
	goto d
b5:
	ea = aL
	goto b6
aq:
	if aM != 0 {
		bZ = l
		b0 = aM
		goto aw
	}
	h4 = m.G0
	bV = h4 - 16
	m.G0 = bV
	h5 = *(*int32)(unsafe.Add(a, _consts[54]))
	eb = *(*int32)(unsafe.Add(a, _consts[53]))
	if eb != 0 {
		bW = eb
		goto C
	}
	m.StepsLeft = b - 1
	ec = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = ec
	ed = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ec+28)))
	if ee == ed {
		bW = ed
		goto C
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ee+12)))
	bW = h6
C:
	h7 = *(*int32)(unsafe.Add(a, uint32(h5+44)))
	m.G0 = bV + 16
	ef = base.B2i32(h7 == bW)
	if ef == 0 {
		goto b7
	}
	ei = l
	ej = ef
b8:
	bY = ei
	aN = ej
	goto ar
b7:
	bX = base.B2i32(l == 0)
	if l == 0 {
		am = s
		an = l
		ao = bX
		goto f
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l+17))))
	eh = base.B2i32(eg != 1)
	if eg != 1 {
		am = s
		an = eh
		ao = bX
		goto f
	}
	ei = eh
	ej = bX
	goto b8
as:
	m.StepsLeft = b - 1
	h9 = Fn9545(m, s)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = s
		f = bY
		g = aN
		h = al
		i = 3
		goto a
	}
	aO = h9
	goto at
au:
	ek = ib
	goto av
ax:
	m.StepsLeft = b - 1
	id = Fn9691(m, s)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		e = s
		f = bZ
		g = b0
		h = al
		i = 4
		goto a
	}
	el = id
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = am
	aP = r + 16
	goto aA
aB:
	aQ = 0
	ii = m.G1
	if ii == 2 {
		goto b9
	}
	b1 = 25385661
	aR = aP
	em = aQ
	b2 = aQ
	en = aQ
ca:
	is = m.G1
	if is == 2 {
		goto cb
	}
	b3 = aQ
cc:
	iz = m.G1
	if iz == 0 {
		goto cd
	}
	b5 = em
	b6 = en
ce:
	iA = m.G1
	ep = 0
	if base.B2i32(iA == ep)|base.B2i32(b3 == ep) != 0 {
		goto cf
	}
	S = b5
cg:
	iD = m.G1
	if iD == 0 {
		goto ch
	}
	b7 = b2
ci:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(b3 == 1) != 0 {
		goto cj
	}
ck:
	iI = m.G1
	if iI == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iS = m.G1
	if iS == 1 {
		e = aP
		f = an
		g = ao
		h = al
		i = 5
		goto a
	}
	b8 = ew
	goto aC
b9:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 20
	im = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(ap)))
	io = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	b1 = in
	aR = ir
	em = io
	b2 = ip
	en = iq
	goto ca
E:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = ev
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = b1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = b6
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	ew = 0
	goto D
cb:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	b3 = iy
	goto cc
cd:
	eo = m.G0
	b4 = eo - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aR
	b5 = eo
	b6 = b4
	goto ce
cf:
	m.StepsLeft = b - 1
	iB = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		et = b5
		eu = b2
		ev = 0
		goto E
	}
	S = iB
	goto cg
ch:
	eq = S + 16
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if iE&32 != 0 {
		goto cm
	}
	er = eq
cn:
	b7 = er
	goto ci
cm:
	iF = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = iF
	goto cn
cj:
	m.StepsLeft = b - 1
	Fn9413(m, S, b7, b1, aR)
	a = m.M
	b = m.StepsLeft
	es = 1
	iH = m.G1
	if iH == es {
		et = S
		eu = b7
		ev = es
		goto E
	}
	goto ck
cl:
	m.G0 = b6 + 16
	ew = S
	goto D
aD:
	H = aS
	goto aE
aF:
	ey = iU
	goto aG
aH:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 6) != 0 {
		goto co
	}
	b9 = F
cp:
	iZ = m.G1
	if iZ == 0 {
		A = b9
		goto b
	}
	I = b9
	goto aI
co:
	m.StepsLeft = b - 1
	iX = Fn7492(m, F, 10)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e = F
		f = c
		g = H
		h = k
		i = 6
		goto a
	}
	b9 = iX
	goto cp
aJ:
	switch I {
	case 0:
		cv = I
		goto aQ
	default:
		w = I
		goto aT
	case 2:
	case 6:
		ck = I
		goto aN
	}
	goto aK
aL:
	ez = 0
	i2 = m.G1
	if i2 == 2 {
		goto cq
	}
	aT = 25240286
	J = 3
	eA = ez
cr:
	ja = m.G1
	if ja == 2 {
		goto cs
	}
	aU = ez
ct:
	jh = m.G1
	if jh == 0 {
		goto cu
	}
	n = eA
cv:
	jj = m.G1
	if jj == 0 {
		goto cw
	}
	cc = aT
cx:
	jk = m.G1
	eC = 0
	if base.B2i32(jk == eC)|base.B2i32(aU == eC) != 0 {
		goto cy
	}
cz:
	jm = m.G1
	if jm == 0 {
		goto cA
	}
	aV = cc
F:
	jn = m.G1
	if jn == 0 {
		goto cB
	}
	aW = aV
cC:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(aU == 1) != 0 {
		goto cD
	}
	cd = aW
cE:
	jt = m.G1
	if jt == 0 {
		goto cF
	}
	aX = cd
	ce = J
cG:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(aU == 2) != 0 {
		goto cH
	}
	eE = aX
cI:
	jx = m.G1
	if jx == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	jH = m.G1
	if jH == 1 {
		e = I
		f = c
		g = H
		h = k
		i = 7
		goto a
	}
	cj = eF
	goto aM
cq:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aT = i7
	J = i9
	eA = i8
	goto cr
i:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = ch
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cf
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = n
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 12
	eF = 0
	goto G
cs:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	aU = jg
	goto ct
cu:
	ji = m.G0
	cb = ji - 32
	m.G0 = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = 1610612736
	n = cb
	goto cv
cw:
	if aT != 0 {
		aV = aT
		goto F
	}
	eB = 25404709
	if J == 0 {
		aV = eB
		goto F
	}
	cc = eB
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		cf = cc
		cg = J
		ch = 0
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jo
	jp = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+30)) = uint16(jp)
	aW = n + 4
	goto cC
cD:
	m.StepsLeft = b - 1
	jr = Fn9528(m, aW)
	a = m.M
	b = m.StepsLeft
	eD = 1
	js = m.G1
	if js == eD {
		cf = aW
		cg = J
		ch = eD
		goto i
	}
	cd = jr
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cd
	aX = n + 4
	ce = n + 30
	goto cG
cH:
	m.StepsLeft = b - 1
	jv = Fn9502(m, 28512176, aX, ce)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		cf = aX
		cg = ce
		ch = 2
		goto i
	}
	eE = jv
	goto cI
cJ:
	m.G0 = n + 32
	eF = eE
	goto G
aO:
	eG = 0
	jK = m.G1
	if jK == 2 {
		goto cK
	}
	aY = 25256831
	K = 4
	eH = eG
cL:
	jS = m.G1
	if jS == 2 {
		goto cM
	}
	aZ = eG
cN:
	jZ = m.G1
	if jZ == 0 {
		goto cO
	}
	o = eH
cP:
	j1 = m.G1
	if j1 == 0 {
		goto cQ
	}
	cn = aY
cR:
	j2 = m.G1
	eJ = 0
	if base.B2i32(j2 == eJ)|base.B2i32(aZ == eJ) != 0 {
		goto cS
	}
cT:
	j4 = m.G1
	if j4 == 0 {
		goto cU
	}
	a0 = cn
H:
	j5 = m.G1
	if j5 == 0 {
		goto cV
	}
	a1 = a0
cW:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(aZ == 1) != 0 {
		goto cX
	}
	co = a1
cY:
	kb = m.G1
	if kb == 0 {
		goto cZ
	}
	a2 = co
	cp = K
c0:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aZ == 2) != 0 {
		goto c1
	}
	eL = a2
c2:
	kf = m.G1
	if kf == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kp = m.G1
	if kp == 1 {
		e = ck
		f = c
		g = H
		h = k
		i = 8
		goto a
	}
	cu = eM
	goto aP
cK:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 12
	jO = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(cl)))
	jQ = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aY = jP
	K = jR
	eH = jQ
	goto cL
j:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = cs
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cq
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = o
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 12
	eM = 0
	goto I
cM:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	aZ = jY
	goto cN
cO:
	j0 = m.G0
	cm = j0 - 32
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = 1610612736
	o = cm
	goto cP
cQ:
	if aY != 0 {
		a0 = aY
		goto H
	}
	eI = 25404709
	if K == 0 {
		a0 = eI
		goto H
	}
	cn = eI
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		cq = cn
		cr = K
		cs = 0
		goto j
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	j6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j6
	j7 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+30)) = uint16(j7)
	a1 = o + 4
	goto cW
cX:
	m.StepsLeft = b - 1
	j9 = Fn9528(m, a1)
	a = m.M
	b = m.StepsLeft
	eK = 1
	ka = m.G1
	if ka == eK {
		cq = a1
		cr = K
		cs = eK
		goto j
	}
	co = j9
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = co
	a2 = o + 4
	cp = o + 30
	goto c0
c1:
	m.StepsLeft = b - 1
	kd = Fn9502(m, 28512176, a2, cp)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		cq = a2
		cr = cp
		cs = 2
		goto j
	}
	eL = kd
	goto c2
c3:
	m.G0 = o + 32
	eM = eL
	goto I
aR:
	eN = 0
	ks = m.G1
	if ks == 2 {
		goto c4
	}
	a3 = 25263023
	L = 5
	eO = eN
c5:
	kA = m.G1
	if kA == 2 {
		goto c6
	}
	a4 = eN
c7:
	kH = m.G1
	if kH == 0 {
		goto c8
	}
	p = eO
c9:
	kJ = m.G1
	if kJ == 0 {
		goto da
	}
	cy = a3
db:
	kK = m.G1
	eQ = 0
	if base.B2i32(kK == eQ)|base.B2i32(a4 == eQ) != 0 {
		goto dc
	}
dd:
	kM = m.G1
	if kM == 0 {
		goto de
	}
	a5 = cy
J:
	kN = m.G1
	if kN == 0 {
		goto df
	}
	a6 = a5
dg:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(a4 == 1) != 0 {
		goto dh
	}
	cz = a6
di:
	kT = m.G1
	if kT == 0 {
		goto dj
	}
	a7 = cz
	cA = L
dk:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(a4 == 2) != 0 {
		goto dl
	}
	eS = a7
dm:
	kX = m.G1
	if kX == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	k7 = m.G1
	if k7 == 1 {
		e = cv
		f = c
		g = H
		h = k
		i = 9
		goto a
	}
	cF = eT
	goto aS
c4:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 12
	kw = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ky = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	a3 = kx
	L = kz
	eO = ky
	goto c5
k:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = cD
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = p
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 12
	eT = 0
	goto K
c6:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	a4 = kG
	goto c7
c8:
	kI = m.G0
	cx = kI - 32
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = 1610612736
	p = cx
	goto c9
da:
	if a3 != 0 {
		a5 = a3
		goto J
	}
	eP = 25404709
	if L == 0 {
		a5 = eP
		goto J
	}
	cy = eP
	goto db
dc:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		cB = cy
		cC = L
		cD = 0
		goto k
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	kO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = kO
	kP = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+30)) = uint16(kP)
	a6 = p + 4
	goto dg
dh:
	m.StepsLeft = b - 1
	kR = Fn9528(m, a6)
	a = m.M
	b = m.StepsLeft
	eR = 1
	kS = m.G1
	if kS == eR {
		cB = a6
		cC = L
		cD = eR
		goto k
	}
	cz = kR
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cz
	a7 = p + 4
	cA = p + 30
	goto dk
dl:
	m.StepsLeft = b - 1
	kV = Fn9502(m, 28512176, a7, cA)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		cB = a7
		cC = cA
		cD = 2
		goto k
	}
	eS = kV
	goto dm
dn:
	m.G0 = p + 32
	eT = eS
	goto K
aU:
	a8 = H
	goto aV
aW:
	if a8 != 0 {
		q = w
		c4 = a8
		goto s
	}
	lb = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = lb&31 - 2
	goto aX
aY:
	switch ar {
	case 0, 1:
		bf = w
		bg = ar
		goto bc
	default:
		q = w
		c4 = ar
		goto s
	case 3:
	}
	ld = m.G0
	cG = ld - 16
	m.G0 = cG
	le = *(*int32)(unsafe.Add(a, _consts[54]))
	eU = *(*int32)(unsafe.Add(a, _consts[53]))
	if eU != 0 {
		cH = eU
		goto L
	}
	m.StepsLeft = b - 1
	eV = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eV
	eW = 0
	eX = *(*int32)(unsafe.Add(a, uint32(eV+28)))
	if eX == eW {
		cH = eW
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(eX+12)))
	cH = lf
L:
	lg = *(*int32)(unsafe.Add(a, uint32(le+44)))
	m.G0 = cG + 16
	cI = base.B2i32(lg == cH)
	goto aZ
a0:
	li = base.B2i32(c == 0)
	if c == 0 {
		au = w
		av = li
		goto r
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	eZ = base.B2i32(eY != 1)
	if eY != 1 {
		au = w
		av = eZ
		goto r
	}
	a9 = eZ
	goto a1
a2:
	m.StepsLeft = b - 1
	lk = Fn9691(m, w)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		e = w
		f = c
		g = a9
		h = k
		i = 10
		goto a
	}
	cJ = lk
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = cJ
	ba = r + 48
	goto a5
a6:
	bb = 0
	lo = m.G1
	if lo == 2 {
		goto do
	}
	cK = 25375051
	bc = ba
	e0 = bb
	cL = bb
	e1 = bb
dp:
	ly = m.G1
	if ly == 2 {
		goto dq
	}
	cM = bb
dr:
	lF = m.G1
	if lF == 0 {
		goto ds
	}
	cO = e0
	cP = e1
dt:
	lG = m.G1
	e3 = 0
	if base.B2i32(lG == e3)|base.B2i32(cM == e3) != 0 {
		goto du
	}
	T = cO
dv:
	lJ = m.G1
	if lJ == 0 {
		goto dw
	}
	cQ = cL
dx:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(cM == 1) != 0 {
		goto dy
	}
dz:
	lO = m.G1
	if lO == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	lY = m.G1
	if lY == 1 {
		e = ba
		f = c
		g = a9
		h = k
		i = 11
		goto a
	}
	cR = fa
	goto a7
do:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 20
	ls = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(as)))
	lu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(as)+16))
	lx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cK = lt
	bc = lx
	e0 = lu
	cL = lv
	e1 = lw
	goto dp
N:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = e9
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = e8
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cP
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 20
	fa = 0
	goto M
dq:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	cM = lE
	goto dr
ds:
	e2 = m.G0
	cN = e2 - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = bc
	cO = e2
	cP = cN
	goto dt
du:
	m.StepsLeft = b - 1
	lH = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		e7 = cO
		e8 = cL
		e9 = 0
		goto N
	}
	T = lH
	goto dv
dw:
	e4 = T + 16
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if lK&32 != 0 {
		goto dB
	}
	e5 = e4
dC:
	cQ = e5
	goto dx
dB:
	lL = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = lL
	goto dC
dy:
	m.StepsLeft = b - 1
	Fn9413(m, T, cQ, cK, bc)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	lN = m.G1
	if lN == e6 {
		e7 = T
		e8 = cQ
		e9 = e6
		goto N
	}
	goto dz
dA:
	m.G0 = cP + 16
	fa = T
	goto M
a8:
	m.StepsLeft = b - 1
	l3 = Fn9692(m, au)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		e = au
		f = c
		g = av
		h = k
		i = 12
		goto a
	}
	bd = l3
	goto a9
ba:
	fb = 0
	l6 = m.G1
	if l6 == 2 {
		goto dD
	}
	x = bd
	U = c
dE:
	md = m.G1
	if md == 2 {
		goto dF
	}
	cS = fb
dG:
	mk = m.G1
	if mk == 0 {
		goto dH
	}
	ff = fb
dI:
	mp = m.G1
	if mp == 0 {
		goto dJ
	}
	cT = U
dK:
	ms = m.G1
	fi = 0
	if base.B2i32(ms == fi)|base.B2i32(cS == fi) != 0 {
		goto dL
	}
	cU = cT
dM:
	mv = m.G1
	if cU != 0 {
		goto dN
	}
	fj = 1
dO:
	if fj == 0 {
		be = x
		goto l
	}
	fk = cU
dP:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(cS == 1) != 0 {
		goto dQ
	}
	fm = x
dR:
	be = fm
l:
	mz = m.G1
	if mz == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	mJ = m.G1
	if mJ == 1 {
		e = bd
		f = c
		g = av
		h = k
		i = 13
		goto a
	}
	cV = fq
	goto bb
dD:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fc)))
	mc = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	x = mb
	U = mc
	goto dE
P:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = fo
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = x
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 8
	fq = 0
	goto O
dF:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	cS = mj
	goto dG
dH:
	fd = x + 16
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ml&32 != 0 {
		goto dT
	}
	fe = fd
dU:
	mn = *(*int32)(unsafe.Add(a, uint32(x+12)))
	m.StepsLeft = b - 1
	mo = Fn12710(m, fe, 0, mn)
	a = m.M
	b = m.StepsLeft
	ff = mo
	goto dI
dT:
	mm = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = mm
	goto dU
dJ:
	if ff != 0 {
		fk = U
		goto dP
	}
	m.StepsLeft = b - 1
	mq = Fn11486(m)
	a = m.M
	b = m.StepsLeft
	if mq == 0 {
		goto dV
	}
	fh = U
dW:
	cT = fh
	goto dK
dV:
	if U == 0 {
		be = x
		goto l
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(U+17))))
	mr = base.B2i32(fg != 1)
	if fg != 1 {
		be = x
		goto l
	}
	fh = mr
	goto dW
dL:
	m.StepsLeft = b - 1
	mt = Fn9545(m, x)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		fn = cT
		fo = 0
		goto P
	}
	cU = mt
	goto dM
dN:
	fj = mv
	goto dO
dQ:
	m.StepsLeft = b - 1
	mx = Fn9691(m, x)
	a = m.M
	b = m.StepsLeft
	fl = 1
	my = m.G1
	if my == fl {
		fn = fk
		fo = fl
		goto P
	}
	fm = mx
	goto dR
dS:
	fq = be
	goto O
bd:
	bh = 0
	mM = m.G1
	if mM == 2 {
		goto dX
	}
	cW = bf
	fr = bh
	fs = bh
	ft = bh
dY:
	mV = m.G1
	if mV == 2 {
		goto dZ
	}
	cX = bh
d0:
	m2 = m.G1
	if m2 == 0 {
		goto d1
	}
	bj = cW
	bk = fr
	cZ = fs
	bl = ft
d2:
	m5 = m.G1
	fu = 0
	if base.B2i32(m5 == fu)|base.B2i32(cX == fu) != 0 {
		goto d3
	}
	bm = bj
d4:
	m8 = m.G1
	m9 = m.G1
	if m9 != 0 {
		goto d5
	}
	fv = base.B2i32(bm == 2)
d6:
	if fv != 0 {
		goto d7
	}
	fw = 1
d8:
	if fw != 0 {
		goto d9
	}
	fz = bk
ea:
	nd = m.G1
	if nd == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	nn = m.G1
	if nn == 1 {
		e = bf
		f = c
		g = bg
		h = k
		i = 14
		goto a
	}
	bo = fC
	goto be
dX:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 16
	mQ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(bi)))
	mS = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cW = mR
	fr = mT
	fs = mU
	ft = mS
	goto dY
R:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = fB
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 4
	nj = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bl
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 16
	fC = 0
	goto Q
dZ:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	cX = m1
	goto d0
d1:
	m3 = m.G0
	cY = m3 - 16
	m.G0 = cY
	m.StepsLeft = b - 1
	m4 = Fn7625(m, cW)
	a = m.M
	b = m.StepsLeft
	bj = m4
	bk = 2
	cZ = cY
	bl = cY + 15
	goto d2
d3:
	m.StepsLeft = b - 1
	m6 = Fn10610(m, bj, bl, 4957)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		fA = bj
		fB = 0
		goto R
	}
	bm = m6
	goto d4
d5:
	fv = bl
	goto d6
d7:
	fw = m8
	goto d8
d9:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(cX == 1) != 0 {
		goto ec
	}
	fy = bk
ed:
	fz = fy
	goto ea
ec:
	m.StepsLeft = b - 1
	nb = Fn9564(m, bm)
	a = m.M
	b = m.StepsLeft
	fx = 1
	nc = m.G1
	if nc == fx {
		fA = bm
		fB = fx
		goto R
	}
	fy = nb
	goto ed
eb:
	m.G0 = cZ + 16
	fC = fz
	goto Q
bf:
	fD = 0
	np = m.G1
	if np == 2 {
		goto ee
	}
	y = bo
	V = c
ef:
	nw = m.G1
	if nw == 2 {
		goto eg
	}
	c0 = fD
eh:
	nD = m.G1
	if nD == 0 {
		goto ei
	}
	fH = fD
ej:
	nI = m.G1
	if nI == 0 {
		goto ek
	}
	c1 = V
el:
	nL = m.G1
	fK = 0
	if base.B2i32(nL == fK)|base.B2i32(c0 == fK) != 0 {
		goto em
	}
	c2 = c1
en:
	nO = m.G1
	if c2 != 0 {
		goto eo
	}
	fL = 1
ep:
	if fL == 0 {
		bp = y
		goto m
	}
	fM = c2
eq:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(c0 == 1) != 0 {
		goto er
	}
	fO = y
es:
	bp = fO
m:
	nS = m.G1
	if nS == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	n2 = m.G1
	if n2 == 1 {
		e = bo
		f = c
		g = bg
		h = k
		i = 15
		goto a
	}
	c3 = fS
	goto bg
ee:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 8
	nt = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = *(*int32)(unsafe.Add(a, uint32(fE)))
	nv = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	y = nu
	V = nv
	goto ef
T:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = fQ
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = y
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = fP
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	fS = 0
	goto S
eg:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	c0 = nC
	goto eh
ei:
	fF = y + 16
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if nE&32 != 0 {
		goto eu
	}
	fG = fF
ev:
	nG = *(*int32)(unsafe.Add(a, uint32(y+12)))
	m.StepsLeft = b - 1
	nH = Fn12710(m, fG, 0, nG)
	a = m.M
	b = m.StepsLeft
	fH = nH
	goto ej
eu:
	nF = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = nF
	goto ev
ek:
	if fH != 0 {
		fM = V
		goto eq
	}
	m.StepsLeft = b - 1
	nJ = Fn11486(m)
	a = m.M
	b = m.StepsLeft
	if nJ == 0 {
		goto ew
	}
	fJ = V
ex:
	c1 = fJ
	goto el
ew:
	if V == 0 {
		bp = y
		goto m
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(V+17))))
	nK = base.B2i32(fI != 1)
	if fI != 1 {
		bp = y
		goto m
	}
	fJ = nK
	goto ex
em:
	m.StepsLeft = b - 1
	nM = Fn9545(m, y)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		fP = c1
		fQ = 0
		goto T
	}
	c2 = nM
	goto en
eo:
	fL = nO
	goto ep
er:
	m.StepsLeft = b - 1
	nQ = Fn9691(m, y)
	a = m.M
	b = m.StepsLeft
	fN = 1
	nR = m.G1
	if nR == fN {
		fP = fM
		fQ = fN
		goto T
	}
	fO = nQ
	goto es
et:
	fS = bp
	goto S
bh:
	if q == 0 {
		goto n
	}
	if q&3 != 0 {
		goto n
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if n5&31 != 12 {
		goto n
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	c5 = n6 & -2
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5 == 27859872 {
		fU = 6
		goto ez
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c5+52)))
	if fT != 0 {
		c5 = fT
		goto ey
	}
n:
	fU = 0
ez:
	bq = base.B2i32(fU == 0)
	goto bi
bj:
	if bq != 0 {
		X = q
		bt = bq
		bu = k
		goto t
	}
	fV = q + 20
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if n8&1 == 0 {
		goto eA
	}
	aw = fV
eB:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if oa == 2 {
		X = q
		bt = aw
		bu = k
		goto t
	}
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ax = aw
	ay = ob << 22 >> 31 & 25361267
	goto bk
eA:
	n9 = *(*int32)(unsafe.Add(a, uint32(fV)))
	aw = n9
	goto eB
bl:
	m.StepsLeft = b - 1
	od = Fn8123(m, q, ax, ay)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		e = q
		f = c
		g = ax
		h = ay
		i = 16
		goto a
	}
	br = od
	goto bm
bn:
	fW = 0
	og = m.G1
	if og == 2 {
		goto eC
	}
	z = br
	W = c
eD:
	on = m.G1
	if on == 2 {
		goto eE
	}
	c6 = fW
eF:
	ou = m.G1
	if ou == 0 {
		goto eG
	}
	f0 = fW
eH:
	oz = m.G1
	if oz == 0 {
		goto eI
	}
	c7 = W
eJ:
	oC = m.G1
	f3 = 0
	if base.B2i32(oC == f3)|base.B2i32(c6 == f3) != 0 {
		goto eK
	}
	c8 = c7
eL:
	oF = m.G1
	if c8 != 0 {
		goto eM
	}
	f4 = 1
eN:
	if f4 == 0 {
		bs = z
		goto o
	}
	f5 = c8
eO:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(c6 == 1) != 0 {
		goto eP
	}
	f7 = z
eQ:
	bs = f7
o:
	oJ = m.G1
	if oJ == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	oT = m.G1
	if oT == 1 {
		e = br
		f = c
		g = ax
		h = ay
		i = 17
		goto a
	}
	c9 = gb
	goto bo
eC:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 8
	ok = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(fX)))
	om = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	z = ol
	W = om
	goto eD
V:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = f9
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = z
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = f8
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 8
	gb = 0
	goto U
eE:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	c6 = ot
	goto eF
eG:
	fY = z + 16
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if ov&32 != 0 {
		goto eS
	}
	fZ = fY
eT:
	ox = *(*int32)(unsafe.Add(a, uint32(z+12)))
	m.StepsLeft = b - 1
	oy = Fn12710(m, fZ, 0, ox)
	a = m.M
	b = m.StepsLeft
	f0 = oy
	goto eH
eS:
	ow = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = ow
	goto eT
eI:
	if f0 != 0 {
		f5 = W
		goto eO
	}
	m.StepsLeft = b - 1
	oA = Fn11486(m)
	a = m.M
	b = m.StepsLeft
	if oA == 0 {
		goto eU
	}
	f2 = W
eV:
	c7 = f2
	goto eJ
eU:
	if W == 0 {
		bs = z
		goto o
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(W+17))))
	oB = base.B2i32(f1 != 1)
	if f1 != 1 {
		bs = z
		goto o
	}
	f2 = oB
	goto eV
eK:
	m.StepsLeft = b - 1
	oD = Fn9545(m, z)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		f8 = c7
		f9 = 0
		goto V
	}
	c8 = oD
	goto eL
eM:
	f4 = oF
	goto eN
eP:
	m.StepsLeft = b - 1
	oH = Fn9691(m, z)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	oI = m.G1
	if oI == f6 {
		f8 = f5
		f9 = f6
		goto V
	}
	f7 = oH
	goto eQ
eR:
	gb = bs
	goto U
bp:
	gc = 0
	oW = m.G1
	if oW == 2 {
		goto eW
	}
	N = X
	O = c
	gd = gc
eX:
	o4 = m.G1
	if o4 == 2 {
		goto eY
	}
	bv = gc
eZ:
	pb = m.G1
	if pb == 0 {
		goto e0
	}
	bw = N
	db = gd
e1:
	pd = m.G1
	gf = 0
	if base.B2i32(pd == gf)|base.B2i32(bv == gf) != 0 {
		goto e2
	}
	t = bw
e3:
	pg = m.G1
	if pg == 0 {
		goto e4
	}
	bx = db
e5:
	pl = m.G1
	if pl == 0 {
		goto e6
	}
	dc = O
e7:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(bv == 1) != 0 {
		goto e8
	}
	dd = dc
e9:
	pr = m.G1
	if dd != 0 {
		goto fa
	}
	gl = 1
fb:
	if gl == 0 {
		by = t
		goto p
	}
	gm = dd
fc:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(bv == 2) != 0 {
		goto fd
	}
	gn = t
fe:
	by = gn
p:
	pv = m.G1
	if pv == 0 {
		goto ff
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	pF = m.G1
	if pF == 1 {
		e = X
		f = c
		g = bt
		h = bu
		i = 18
		goto a
	}
	dj = gp
	goto bq
eW:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 12
	o0 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(da)))
	o2 = *(*int32)(unsafe.Add(a, uint32(da)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	N = o1
	O = o3
	gd = o2
	goto eX
q:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = dh
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(di))) = de
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = dg
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 12
	gp = 0
	goto W
eY:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	bv = pa
	goto eZ
e0:
	if N == 0 {
		goto X
	}
	if N&3 != 0 {
		goto X
	}
	Y = N + 4
e:
	pc = *(*int32)(unsafe.Add(a, uint32(Y)))
	bw = pc
	db = Y
	goto e1
X:
	switch N {
	case 0:
		Y = 28510708
		goto e
	default:
	case 2:
		goto fg
	case 6:
		goto fh
	}
	if N&1 != 0 {
		goto fi
	}
	ge = 28512220
fj:
	Y = ge
	goto e
fh:
	Y = 28510704
	goto e
fg:
	Y = 28510700
	goto e
fi:
	ge = 28510636
	goto fj
e2:
	m.StepsLeft = b - 1
	pe = Fn10621(m, bw)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		de = bw
		df = O
		dg = db
		dh = 0
		goto q
	}
	t = pe
	goto e3
e4:
	gg = t + 16
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ph&32 != 0 {
		goto fk
	}
	gh = gg
fl:
	pj = *(*int32)(unsafe.Add(a, uint32(t+12)))
	m.StepsLeft = b - 1
	pk = Fn12710(m, gh, 0, pj)
	a = m.M
	b = m.StepsLeft
	bx = pk
	goto e5
fk:
	pi = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = pi
	goto fl
e6:
	if bx != 0 {
		gm = O
		goto fc
	}
	m.StepsLeft = b - 1
	pm = Fn11486(m)
	a = m.M
	b = m.StepsLeft
	if pm == 0 {
		goto fm
	}
	gj = O
fn:
	dc = gj
	goto e7
fm:
	if O == 0 {
		by = t
		goto p
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	pn = base.B2i32(gi != 1)
	if gi != 1 {
		by = t
		goto p
	}
	gj = pn
	goto fn
e8:
	m.StepsLeft = b - 1
	pp = Fn9545(m, t)
	a = m.M
	b = m.StepsLeft
	gk = 1
	pq = m.G1
	if pq == gk {
		de = t
		df = dc
		dg = bx
		dh = gk
		goto q
	}
	dd = pp
	goto e9
fa:
	gl = pr
	goto fb
fd:
	m.StepsLeft = b - 1
	pt = Fn9691(m, t)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		de = t
		df = gm
		dg = bx
		dh = 2
		goto q
	}
	gn = pt
	goto fe
ff:
	gp = by
	goto W
br:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = dj
	bz = r + 32
	goto bs
bt:
	bA = 0
	pI = m.G1
	if pI == 2 {
		goto fo
	}
	dk = 25331822
	bB = bz
	gq = bA
	dl = bA
	gr = bA
fp:
	pS = m.G1
	if pS == 2 {
		goto fq
	}
	dm = bA
fr:
	pZ = m.G1
	if pZ == 0 {
		goto fs
	}
	do = gq
	dp = gr
ft:
	p0 = m.G1
	gt = 0
	if base.B2i32(p0 == gt)|base.B2i32(dm == gt) != 0 {
		goto fu
	}
	Z = do
fv:
	p3 = m.G1
	if p3 == 0 {
		goto fw
	}
	dq = dl
fx:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(dm == 1) != 0 {
		goto fy
	}
fz:
	p8 = m.G1
	if p8 == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	qi = m.G1
	if qi == 1 {
		e = bz
		f = c
		g = dj
		h = bu
		i = 19
		goto a
	}
	gB = gA
	goto bu
fo:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 20
	pM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(az)))
	pO = *(*int32)(unsafe.Add(a, uint32(az)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dk = pN
	bB = pR
	gq = pO
	dl = pP
	gr = pQ
	goto fp
Z:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = gz
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 4
	qe = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = dp
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 20
	gA = 0
	goto Y
fq:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	dm = pY
	goto fr
fs:
	gs = m.G0
	dn = gs - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = bB
	do = gs
	dp = dn
	goto ft
fu:
	m.StepsLeft = b - 1
	p1 = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		gx = do
		gy = dl
		gz = 0
		goto Z
	}
	Z = p1
	goto fv
fw:
	gu = Z + 16
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if p4&32 != 0 {
		goto fB
	}
	gv = gu
fC:
	dq = gv
	goto fx
fB:
	p5 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = p5
	goto fC
fy:
	m.StepsLeft = b - 1
	Fn9413(m, Z, dq, dk, bB)
	a = m.M
	b = m.StepsLeft
	gw = 1
	p7 = m.G1
	if p7 == gw {
		gx = Z
		gy = dq
		gz = gw
		goto Z
	}
	goto fz
fA:
	m.G0 = dp + 16
	gA = Z
	goto Y
bv:
	m.G0 = r - -64
	m.StepsLeft = b
	return A
}
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, dD, dE, dF, dG, dH, t, dI, dJ, dK, dL, dM, dN, dO, E, Q int32
	var K, v, k, bR, bS, dP, dQ, dR, dS, dT, dU, dV, c, dW, dX, bT int32
	var q, l, dY, bU, dZ, bV, d0, Z, d1, bW, d2, d3, bX, d4, d5, d6 int32
	var bY, d7, bZ, L, N, d8, b0, d9, aT, ea, eb, aa, ec, ed, ee, ef int32
	var eg, ab, eh, ei, ej, b1, b2, b3, ek, el, em, en, eo, ep, eq, aU int32
	var er, es, aV, b4, et, ac, ad, aW, eu, b5, ev, ew, w, ex, aX, ey int32
	var ez, eA, b6, eB, eC, b7, b8, b9, eD, eE, eF, eG, eH, eI, ae, eJ int32
	var eK, eL, ca, eM, aY, eN, cb, eO, cc, eP, af, ag, eQ, eR, eS, aZ int32
	var eT, eU, ah, eV, eW, eX, cd, a0, a1, eY, ce, cf, a2, ai, eZ, aj int32
	var e0, e1, e2, e3, e4, ak, e5, e6, e7, cg, ch, ci, e8, e9, fa, fb int32
	var fc, fd, fe, a3, ff, fg, a4, cj, fh, al, am, a5, fi, ck, fj, fk int32
	var x, fl, a6, fm, fn, fo, cl, fp, fq, cm, cn, co, fr, fs, ft, fu int32
	var fv, fw, an, fx, fy, fz, cp, fA, a7, fB, cq, a8, fC, a9, R, cr int32
	var ao, n, ap, fD, cs, ct, cu, ba, bb, fE, cv, fF, fG, fH, fI, fJ int32
	var cw, fK, fL, r, cx, fM, fN, fO, fP, fQ, fR, fS, cy, fT, fU, bc int32
	var fV, cz, bd, fW, fX, y, fY, cA, fZ, cB, aq, f0, f1, f2, f3, f4 int32
	var f5, cC, f6, f7, f8, S, f9, F, ga, cD, ar, gb, cE, gc, gd, be int32
	var ge, as, at, gf, cF, gg, gh, gi, gj, gk, cG, gl, gm, o, cH, gn int32
	var gp, gq, gr, gs, gt, gu, au, gv, av, gw, cI, gx, gy, aw, gz, cJ int32
	var gA, gB, ax, gC, bf, gD, gE, ay, gF, gG, cK, gH, az, gI, cL, gJ int32
	var gK, cM, gL, gM, gN, cN, bg, gO, bh, bi, gP, gQ, gR, gS, gT, gU int32
	var cO, gV, gW, gX, aA, gY, O, gZ, p, g0, cP, bj, bk, bl, g1, aB int32
	var g2, g3, g4, cQ, g5, g6, g7, cR, g8, cS, T, U, g9, cT, ha, cU int32
	var hb, hc, hd, cV, he, aC, aD, hf, hg, hh, bm, hi, hj, aE, hk, hl int32
	var hm, cW, bn, bo, hn, cX, cY, cZ, c0, c1, aF, ho, c2, bp, hp, aG int32
	var hq, hr, hs, ht, hu, aH, hv, hw, hx, c3, c4, c5, hy, hz, hA, hB int32
	var hC, hD, hE, bq, hF, hG, br, c6, hH, aI, aJ, bs, hI, c7, hJ, hK int32
	var z, hL, bt, hM, hN, hO, c8, hP, hQ, c9, da, db, hR, hS, hT, hU int32
	var hV, hW, aK, hX, hY, hZ, dc, h0, bu, h1, bv, aL, h2, h3, h4, dd int32
	var A, G, H, h5, aM, bw, bx, h6, de, h7, h8, h9, ia, ib, by, ic int32
	var id, ie, aN, bz, bA, ig, ih, ii, ij, ik, il, im, bB, in, df, io int32
	var ip, bC, iq, dg, ir, is, dh, di, it, iu, iv, iw, ix, iy, bD, iz int32
	var iA, iB, iC, iD, dj, dk, dl, iE, bE, iF, iG, iH, iI, iJ, dm, iK int32
	var iL, dn, do, iM, iN, iO, iP, iQ, iR, iS, bF, iT, iU, bG, iV, aO int32
	var bH, iW, dp, dq, iX, iY, bI, iZ, dr, i0, i1, ds, dt, i2, i3, i4 int32
	var i5, i6, i7, du, i8, i9, ja, jb, jc, d, e, f, g, jd, je, jf int32
	var jg, jh, ji, u, jj, jk, jl int32
	var dv, jm, jn, B, s, jo, V, jp, bJ, aP, dw, dx, W, aQ, jq, bK float64
	var C, j, X, D, jr, bL, aR, dy, dz, P, dA, Y, js, bM, bN, bO float64
	var I, J, bP, bQ, dB, dC, h, i float64
	aS = 0
	dv = float64(0)
	dD = m.G1
	if dD == 2 {
		goto w
	}
	E = l0
	Q = l1
	K = l2
	v = l3
	k = l4
	B = dv
	bR = aS
	bS = aS
	s = dv
x:
	dP = m.G1
	if dP == 2 {
		goto y
	}
	c = aS
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	q = bR
	l = bS
B:
	dY = m.G1
	if l != 0 {
		goto C
	}
	bU = 1
D:
	if bU != 0 {
		goto E
	}
	aM = E
	bw = Q
	bP = B
	bx = l
	bQ = s
F:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(c == 15) != 0 {
		goto G
	}
H:
	iD = m.G1
	if iD == 0 {
		goto I
	}
	dj = aM
	dk = bw
	dB = bP
	dl = bx
	dC = bQ
J:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 16) != 0 {
		goto K
	}
L:
	jc = m.G1
	if jc == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 44
	dH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jm = *(*float64)(unsafe.Add(a, uint32(t)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(t)+32))
	jn = *(*float64)(unsafe.Add(a, uint32(t)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = dI
	Q = dO
	K = dJ
	v = dK
	k = dL
	B = jm
	bR = dM
	bS = dN
	s = jn
	goto x
a:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = g
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(u)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(u)+36)) = i
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 44
	m.StepsLeft = b
	return 0
y:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	c = dV
	goto z
A:
	dX = m.G0
	bT = dX - 16
	m.G0 = bT
	q = bT
	l = base.B2i32(2 <= uint32(E))
	goto B
C:
	bU = dY
	goto D
E:
	dZ = m.G1
	if E != 0 {
		goto N
	}
	bV = 1
O:
	if bV != 0 {
		goto P
	}
	cq = E
	a8 = Q
	C = B
	j = s
Q:
	fC = m.G1
	if fC == 0 {
		goto R
	}
	ao = cq
	n = a8
	ap = l
S:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	bb = ao
U:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(c == 6) != 0 {
		goto V
	}
	F = bb
W:
	ga = m.G1
	if ga == 0 {
		goto X
	}
	ar = ap
Y:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 7) != 0 {
		goto Z
	}
	be = F
aa:
	ge = m.G1
	if ge == 0 {
		A = be
		G = n
		I = C
		H = ar
		J = j
		goto b
	}
	as = be
	at = ar
k:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(c == 8) != 0 {
		goto ab
	}
	O = as
ac:
	gZ = m.G1
	if gZ != 0 {
		goto ad
	}
	p = base.B2i32(O == 2)
ae:
	g0 = m.G1
	if g0 == 0 {
		goto af
	}
	bk = O
	bl = n
	D = C
ag:
	g1 = m.G1
	if g1 == 0 {
		goto ah
	}
	aB = bk
ai:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 9) != 0 {
		goto aj
	}
	cQ = aB
ak:
	g5 = m.G1
	if g5 == 0 {
		goto al
	}
	cR = cQ
am:
	g8 = m.G1
	if g8 == 0 {
		goto an
	}
	T = cR
	U = bl
ao:
	g9 = m.G1
	if U != 0 {
		goto ap
	}
	cT = 1
aq:
	if cT != 0 {
		goto ar
	}
	aR = j
as:
	hd = m.G1
	if hd == 0 {
		goto at
	}
	aC = T
	aD = U
au:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
	bm = aD
aw:
	hi = m.G1
	if hi == 0 {
		goto ax
	}
	aE = aC
ay:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(c == 12) != 0 {
		goto az
	}
	cW = aE
aA:
	bn = bm
	dy = aR
	bo = cW
aB:
	hn = m.G1
	if hn == 0 {
		goto aC
	}
	cZ = bo
	c0 = bn
	dz = dy
aD:
	c1 = cZ
	aF = c0
	P = dz
aE:
	ho = m.G1
	if ho == 0 {
		goto aF
	}
	bp = c1
	Y = D
aG:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(c == 13) != 0 {
		goto aH
	}
	bu = bp
aI:
	h1 = m.G1
	if h1 == 0 {
		A = bu
		G = aF
		I = Y
		H = p
		J = P
		goto b
	}
	bv = bu
	aL = aF
	bN = Y
	bO = P
aJ:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	dd = bv
aL:
	A = dd
	G = aL
	I = bN
	H = p
	J = bO
b:
	h5 = m.G1
	if h5 == 0 {
		goto aM
	}
	aM = A
	bw = G
	bP = I
	bx = H
	bQ = J
	goto F
N:
	bV = dZ
	goto O
P:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	Z = E
aO:
	d1 = m.G1
	bW = 0
	if base.B2i32(d1 == bW)|base.B2i32(c == bW) != 0 {
		goto aP
	}
	bX = Z
aQ:
	d4 = m.G1
	if d4 == 0 {
		goto aR
	}
	bY = bX
aS:
	d7 = m.G1
	if d7 == 0 {
		goto aT
	}
	L = bY
	N = Q
aU:
	d8 = m.G1
	if N != 0 {
		goto aV
	}
	b0 = 1
aW:
	if b0 != 0 {
		goto aX
	}
	cb = L
	aP = B
aY:
	eO = m.G1
	if eO == 0 {
		goto aZ
	}
	af = cb
	ag = N
a0:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(c == 3) != 0 {
		goto a1
	}
	aZ = ag
a2:
	eT = m.G1
	if eT == 0 {
		goto a3
	}
	ah = af
a4:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 4) != 0 {
		goto a5
	}
	cd = ah
a6:
	a0 = aZ
	dw = aP
	a1 = cd
a7:
	eY = m.G1
	if eY == 0 {
		goto a8
	}
	a2 = a1
	ai = a0
	W = dw
	aQ = s
a9:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 5) != 0 {
		goto ba
	}
	a7 = a2
bb:
	fB = m.G1
	if fB == 0 {
		A = a7
		G = ai
		I = W
		H = l
		J = aQ
		goto b
	}
	cq = a7
	a8 = ai
	C = W
	j = aQ
	goto Q
aN:
	if k != 0 {
		bY = E
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	Z = q + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	d2 = Fn8558(m, K, Z, 8)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		d = Z
		e = Q
		h = B
		f = l
		i = s
		g = 0
		goto a
	}
	bX = d2
	goto aQ
aR:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = d5
	dw = B
	a1 = d6
	goto a7
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(v+24)))
	L = bZ
	N = base.B2i32(bZ == 0)
	goto aU
aV:
	b0 = d8
	goto aW
aX:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(c == 1) != 0 {
		goto bc
	}
	V = B
bd:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(c == 2) != 0 {
		goto be
	}
	aY = L
bf:
	eN = m.G1
	if eN == 0 {
		A = aY
		G = N
		I = V
		H = l
		J = s
		goto b
	}
	cb = aY
	aP = V
	goto aY
bc:
	aT = 1
	m.StepsLeft = b - 1
	jo = m.T0[L].(func(*base.Module, int32, int32) float64)(m, k, aT)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == aT {
		d = L
		e = N
		h = B
		f = l
		i = s
		g = aT
		goto a
	}
	V = jo
	goto bd
be:
	aa = 0
	ec = m.G1
	if ec == 2 {
		goto bg
	}
	bJ = V
	b1 = aa
	b2 = aa
	b3 = aa
bh:
	ek = m.G1
	if ek == 2 {
		goto bi
	}
	aU = aa
bj:
	er = m.G1
	if er == 0 {
		goto bk
	}
	ac = b1
	ad = b2
	aW = b3
bl:
	eu = m.G1
	b5 = 0
	if base.B2i32(eu == b5)|base.B2i32(aU == b5) != 0 {
		goto bm
	}
	w = ac
bn:
	ex = m.G1
	if ex == 0 {
		goto bo
	}
	aX = ad
bp:
	ey = m.G1
	if ey == 0 {
		goto bq
	}
br:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aU == 1) != 0 {
		goto bs
	}
d:
	eC = m.G1
	if eC == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eM = m.G1
	if eM == 1 {
		d = L
		e = N
		h = V
		f = l
		i = s
		g = 2
		goto a
	}
	aY = ca
	goto bf
bg:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 20
	eg = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eg)))
	jp = *(*float64)(unsafe.Add(a, uint32(ab)))
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bJ = jp
	b1 = ej
	b2 = eh
	b3 = ei
	goto bh
m:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b9
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aW
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	ca = 0
	goto l
bi:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aU = eq
	goto bj
bk:
	es = m.G0
	aV = es - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	b4 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = b4
	et = *(*int32)(unsafe.Add(a, _consts[77]))
	ac = b4
	ad = et
	aW = aV
	goto bl
bm:
	m.StepsLeft = b - 1
	ev = Fn5648(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		b7 = ac
		b8 = ad
		b9 = 0
		goto m
	}
	w = ev
	goto bn
bo:
	*(*float64)(unsafe.Add(a, uint32(w+12))) = bJ
	aX = base.B2i32(w == 0)
	goto bp
bq:
	if aX != 0 {
		goto d
	}
	if w&3 != 0 {
		goto d
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ez&8 != 0 {
		goto d
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10611(m, w)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eB = m.G1
	if eB == b6 {
		b7 = w
		b8 = aX
		b9 = b6
		goto m
	}
	goto d
bt:
	m.G0 = aW + 16
	ca = w
	goto l
aZ:
	cc = v + 16
	eP = *(*int32)(unsafe.Add(a, uint32(cc)))
	af = cc
	ag = eP
	goto a0
a1:
	m.StepsLeft = b - 1
	eR = m.T0[ag].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		d = af
		e = ag
		h = aP
		f = l
		i = s
		g = 3
		goto a
	}
	aZ = eR
	goto a2
a3:
	eU = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = eU
	goto a4
a5:
	m.StepsLeft = b - 1
	eW = m.T0[ah].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		d = ah
		e = aZ
		h = aP
		f = l
		i = s
		g = 4
		goto a
	}
	cd = eW
	goto a6
a8:
	ce = int32(uint32(a0) >> 5)
	cf = int32(uint32(a1) >> 6)
	dx = base.F64_convert_i32_u(cf)
	a2 = cf
	ai = ce
	W = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(ce), float64(6.7108864e+07)), dx), float64(1.1102230246251565e-16))
	aQ = dx
	goto a9
ba:
	aj = 0
	e0 = m.G1
	if e0 == 2 {
		goto bu
	}
	bK = W
	cg = aj
	ch = aj
	ci = aj
bv:
	e8 = m.G1
	if e8 == 2 {
		goto bw
	}
	a3 = aj
bx:
	ff = m.G1
	if ff == 0 {
		goto by
	}
	al = cg
	am = ch
	a5 = ci
bz:
	fi = m.G1
	ck = 0
	if base.B2i32(fi == ck)|base.B2i32(a3 == ck) != 0 {
		goto bA
	}
	x = al
bB:
	fl = m.G1
	if fl == 0 {
		goto bC
	}
	a6 = am
bD:
	fm = m.G1
	if fm == 0 {
		goto bE
	}
bF:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(a3 == 1) != 0 {
		goto bG
	}
e:
	fq = m.G1
	if fq == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fA = m.G1
	if fA == 1 {
		d = a2
		e = ai
		h = W
		f = l
		i = aQ
		g = 5
		goto a
	}
	a7 = cp
	goto bb
bu:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 20
	e4 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e4)))
	jq = *(*float64)(unsafe.Add(a, uint32(ak)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bK = jq
	cg = e7
	ch = e5
	ci = e6
	goto bv
o:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = co
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*float64)(unsafe.Add(a, uint32(an))) = bK
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = a5
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 20
	cp = 0
	goto n
bw:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	a3 = fe
	goto bx
by:
	fg = m.G0
	a4 = fg - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	cj = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cj
	fh = *(*int32)(unsafe.Add(a, _consts[77]))
	al = cj
	am = fh
	a5 = a4
	goto bz
bA:
	m.StepsLeft = b - 1
	fj = Fn5648(m, al, am, 4, 20)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		cm = al
		cn = am
		co = 0
		goto o
	}
	x = fj
	goto bB
bC:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = bK
	a6 = base.B2i32(x == 0)
	goto bD
bE:
	if a6 != 0 {
		goto e
	}
	if x&3 != 0 {
		goto e
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fn&8 != 0 {
		goto e
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn10611(m, x)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fp = m.G1
	if fp == cl {
		cm = x
		cn = a6
		co = cl
		goto o
	}
	goto e
bH:
	m.G0 = a5 + 16
	cp = x
	goto n
R:
	a9 = 2
	R = *(*int32)(unsafe.Add(a, uint32(a8)))
	cr = base.B2i32(R == a9)
	if R == a9 {
		A = a9
		G = R
		I = C
		H = cr
		J = j
		goto b
	}
	ao = base.B2i32(R == 0)
	n = R
	ap = cr
	goto S
T:
	if ao != 0 {
		ba = ao
		goto p
	}
	cs = n & 3
	if cs != 0 {
		ba = cs
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	cu = base.B2i32(ct&31 == 4)
	if ct&31 == 4 {
		as = cu
		at = ap
		goto k
	}
	ba = cu
p:
	bb = ba
	goto U
V:
	cv = 0
	fF = m.G1
	if fF == 2 {
		goto bI
	}
	r = n
	cx = cv
bJ:
	fM = m.G1
	if fM == 2 {
		goto bK
	}
	cy = cv
bL:
	fT = m.G1
	if fT == 0 {
		goto bM
	}
	bc = cx
bN:
	fV = m.G1
	cz = 0
	if base.B2i32(fV == cz)|base.B2i32(cy == cz) != 0 {
		goto bO
	}
	y = r
bP:
	fY = m.G1
	if fY == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f9 = m.G1
	if f9 == 1 {
		d = bb
		e = n
		h = C
		f = ap
		i = j
		g = 6
		goto a
	}
	F = S
	goto W
bI:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cw)))
	fL = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	r = fK
	cx = fL
	goto bJ
bR:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = bd
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = r
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = bc
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	S = 0
	goto c
bK:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cy = fS
	goto bL
bM:
	if r&1 != 0 {
		goto bS
	}
	if r == 0 {
		goto h
	}
	if r&2 != 0 {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(r)))
	if fU&31 != 10 {
		goto h
	}
	S = r
	goto c
bS:
	S = r
	goto c
h:
	bc = 2
	goto bN
bO:
	bd = 0
	m.StepsLeft = b - 1
	fW = Fn11065(m, r, 3345, bd, bd)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto bR
	}
	y = fW
	goto bP
bQ:
	if y == 10 {
		aq = bc
		goto i
	}
	if y&1 != 0 {
		goto bT
	}
	cA = 2
	if y == 0 {
		aq = cA
		goto i
	}
	if y&2 != 0 {
		aq = cA
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if fZ&31 != 10 {
		goto bU
	}
	cB = y
bV:
	aq = cB
i:
	S = aq
	goto c
bT:
	S = y
	goto c
bU:
	cB = 2
	goto bV
X:
	cD = base.B2i32(F == 2)
	if F == 2 {
		as = F
		at = cD
		goto k
	}
	ar = cD
	goto Y
Z:
	cE = 1
	m.StepsLeft = b - 1
	gc = Fn8589(m, K, v, k, F, cE)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == cE {
		d = F
		e = n
		h = C
		f = ar
		i = j
		g = 7
		goto a
	}
	be = gc
	goto aa
ab:
	cF = 0
	gg = m.G1
	if gg == 2 {
		goto bW
	}
	o = n
	cH = cF
bX:
	gn = m.G1
	if gn == 2 {
		goto bY
	}
	au = cF
bZ:
	gv = m.G1
	if gv != 0 {
		goto b0
	}
	av = base.B2i32(o == 0)
b1:
	gw = m.G1
	if gw == 0 {
		goto b2
	}
	aw = av
b3:
	gz = m.G1
	cJ = 0
	if base.B2i32(gz == cJ)|base.B2i32(au == cJ) != 0 {
		goto b4
	}
	ax = aw
b5:
	gC = m.G1
	if gC == 0 {
		goto b6
	}
	bf = ax
q:
	gD = m.G1
	if gD == 0 {
		goto b7
	}
	ay = bf
b8:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(au == 1) != 0 {
		goto b9
	}
	az = ay
ca:
	gI = m.G1
	if gI == 0 {
		goto cb
	}
	cL = az
cc:
	gJ = m.G1
	if gJ == 0 {
		goto cd
	}
ce:
	cM = cL
cf:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(au == 2) != 0 {
		goto cg
	}
	cN = o
ch:
	bg = cN
r:
	gO = m.G1
	if gO == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gY = m.G1
	if gY == 1 {
		d = as
		e = n
		h = C
		f = at
		i = j
		g = 8
		goto a
	}
	O = aA
	goto ac
bW:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 8
	gk = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(cG)))
	gm = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	o = gl
	cH = gm
	goto bX
j:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bi
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = o
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bh
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 8
	aA = 0
	goto f
bY:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	au = gu
	goto bZ
b0:
	av = cH
	goto b1
b2:
	if av != 0 {
		bf = av
		goto q
	}
	cI = o & 3
	if cI != 0 {
		bf = cI
		goto q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if gx&31 == 4 {
		bg = o
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, _consts[82]))
	aw = gy
	goto b3
b4:
	m.StepsLeft = b - 1
	gA = Fn7645(m, o, aw)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		bh = aw
		bi = 0
		goto j
	}
	ax = gA
	goto b5
b6:
	if ax != 0 {
		cL = ax
		goto cc
	}
	aA = 2
	goto f
b7:
	gE = *(*int32)(unsafe.Add(a, _consts[82]))
	ay = gE
	goto b8
b9:
	m.StepsLeft = b - 1
	gG = Fn7645(m, o, ay)
	a = m.M
	b = m.StepsLeft
	cK = 1
	gH = m.G1
	if gH == cK {
		bh = ay
		bi = cK
		goto j
	}
	az = gG
	goto ca
cb:
	if az != 0 {
		cM = az
		goto cf
	}
	aA = 2
	goto f
cd:
	gK = *(*int32)(unsafe.Add(a, uint32(o)))
	if gK&31 == 4 {
		bg = o
		goto r
	}
	goto ce
cg:
	m.StepsLeft = b - 1
	gM = Fn7672(m, o, 4, 25187828, 3505)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		bh = cM
		bi = 2
		goto j
	}
	cN = gM
	goto ch
ci:
	aA = bg
	goto f
ad:
	p = at
	goto ae
af:
	if p != 0 {
		bv = O
		aL = n
		bN = C
		bO = j
		goto aJ
	}
	X = *(*float64)(unsafe.Add(a, uint32(O+12)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(X)&9223372036854775807) {
		dj = O
		dk = n
		dB = X
		dl = p
		dC = j
		goto J
	}
	cP = 2
	bj = base.F64_lt(X, float64(0))
	if bj != 0 {
		A = cP
		G = bj
		I = X
		H = p
		J = j
		goto b
	}
	bk = cP
	bl = bj
	D = X
	goto ag
ah:
	if k != 0 {
		cR = bk
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	aB = q + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	g3 = Fn8558(m, K, aB, 8)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		d = aB
		e = bl
		h = D
		f = p
		i = j
		g = 9
		goto a
	}
	cQ = g3
	goto ak
al:
	g6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = g6
	dy = j
	bo = g7
	goto aB
an:
	cS = *(*int32)(unsafe.Add(a, uint32(v+24)))
	T = cS
	U = base.B2i32(cS == 0)
	goto ao
ap:
	cT = g9
	goto aq
ar:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(c == 10) != 0 {
		goto cj
	}
	bL = j
ck:
	hc = m.G1
	if hc == 0 {
		c1 = T
		aF = U
		P = bL
		goto aE
	}
	aR = bL
	goto as
cj:
	cU = 1
	m.StepsLeft = b - 1
	jr = m.T0[T].(func(*base.Module, int32, int32) float64)(m, k, cU)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == cU {
		d = T
		e = U
		h = D
		f = p
		i = j
		g = 10
		goto a
	}
	bL = jr
	goto ck
at:
	cV = v + 16
	he = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cV
	aD = he
	goto au
av:
	m.StepsLeft = b - 1
	hg = m.T0[aD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		d = aC
		e = aD
		h = D
		f = p
		i = aR
		g = 11
		goto a
	}
	bm = hg
	goto aw
ax:
	hj = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = hj
	goto ay
az:
	m.StepsLeft = b - 1
	hl = m.T0[aE].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		d = aE
		e = bm
		h = D
		f = p
		i = aR
		g = 12
		goto a
	}
	cW = hl
	goto aA
aC:
	cX = int32(uint32(bn) >> 5)
	cY = int32(uint32(bo) >> 6)
	cZ = cY
	c0 = cX
	dz = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(cX), float64(6.7108864e+07)), base.F64_convert_i32_u(cY)), float64(1.1102230246251565e-16))
	goto aD
aF:
	c2 = base.F64_gt(D, float64(0))
	if c2 != 0 {
		goto cl
	}
	dA = P
cm:
	bp = c2
	Y = dA
	goto aG
cl:
	dA = base.F64_mul(D, P)
	goto cm
aH:
	aG = 0
	hq = m.G1
	if hq == 2 {
		goto cn
	}
	bM = Y
	c3 = aG
	c4 = aG
	c5 = aG
co:
	hy = m.G1
	if hy == 2 {
		goto cp
	}
	bq = aG
cq:
	hF = m.G1
	if hF == 0 {
		goto cr
	}
	aI = c3
	aJ = c4
	bs = c5
cs:
	hI = m.G1
	c7 = 0
	if base.B2i32(hI == c7)|base.B2i32(bq == c7) != 0 {
		goto ct
	}
	z = aI
cu:
	hL = m.G1
	if hL == 0 {
		goto cv
	}
	bt = aJ
cw:
	hM = m.G1
	if hM == 0 {
		goto cx
	}
cy:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(bq == 1) != 0 {
		goto cz
	}
g:
	hQ = m.G1
	if hQ == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h0 = m.G1
	if h0 == 1 {
		d = bp
		e = aF
		h = Y
		f = p
		i = P
		g = 13
		goto a
	}
	bu = dc
	goto aI
cn:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 20
	hu = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hu)))
	js = *(*float64)(unsafe.Add(a, uint32(aH)))
	hv = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	bM = js
	c3 = hx
	c4 = hv
	c5 = hw
	goto co
t:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = db
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*float64)(unsafe.Add(a, uint32(aK))) = bM
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = bs
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 20
	dc = 0
	goto s
cp:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bq = hE
	goto cq
cr:
	hG = m.G0
	br = hG - 16
	m.G0 = br
	m.StepsLeft = b - 1
	c6 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = c6
	hH = *(*int32)(unsafe.Add(a, _consts[77]))
	aI = c6
	aJ = hH
	bs = br
	goto cs
ct:
	m.StepsLeft = b - 1
	hJ = Fn5648(m, aI, aJ, 4, 20)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		c9 = aI
		da = aJ
		db = 0
		goto t
	}
	z = hJ
	goto cu
cv:
	*(*float64)(unsafe.Add(a, uint32(z+12))) = bM
	bt = base.B2i32(z == 0)
	goto cw
cx:
	if bt != 0 {
		goto g
	}
	if z&3 != 0 {
		goto g
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if hN&8 != 0 {
		goto g
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn10611(m, z)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	hP = m.G1
	if hP == c8 {
		c9 = z
		da = bt
		db = c8
		goto t
	}
	goto g
cA:
	m.G0 = bs + 16
	dc = z
	goto s
aK:
	m.StepsLeft = b - 1
	h3 = Fn8588(m, K, v, k, aL)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		d = bv
		e = aL
		h = bN
		f = p
		i = bO
		g = 14
		goto a
	}
	dd = h3
	goto aL
aM:
	m.G0 = q + 16
	m.StepsLeft = b
	return A
G:
	de = 0
	h7 = m.G1
	if h7 == 2 {
		goto cB
	}
	aN = aM
	bz = de
	bA = 1
cC:
	ig = m.G1
	if ig == 2 {
		goto cD
	}
	bB = de
cE:
	in = m.G1
	df = 0
	if base.B2i32(in == df)|base.B2i32(bB == df) != 0 {
		goto cF
	}
	bC = aN
cG:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bB == 1) != 0 {
		goto cH
	}
cI:
	is = m.G1
	if is == 0 {
		goto cJ
	}
cK:
	iC = m.G1
	if iC == 1 {
		d = aM
		e = bw
		h = bP
		f = bx
		i = bQ
		g = 15
		goto a
	}
	goto H
cB:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 12
	ib = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(by)))
	id = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aN = ic
	bz = id
	bA = ie
	goto cC
u:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = di
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dh
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bA
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	goto cK
cD:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	bB = im
	goto cE
cF:
	m.StepsLeft = b - 1
	io = Fn10851(m, aN, bz, bA)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		dh = aN
		di = 0
		goto u
	}
	bC = io
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5257(m, bC)
	a = m.M
	b = m.StepsLeft
	dg = 1
	ir = m.G1
	if ir == dg {
		dh = bC
		di = dg
		goto u
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bE = 0
	iF = m.G1
	if iF == 2 {
		goto cL
	}
	dn = bE
	do = bE
cM:
	iM = m.G1
	if iM == 2 {
		goto cN
	}
	bF = bE
cO:
	iT = m.G1
	if iT == 0 {
		goto cP
	}
	aO = dn
	bH = do
cQ:
	iW = m.G1
	dp = 0
	if base.B2i32(iW == dp)|base.B2i32(bF == dp) != 0 {
		goto cR
	}
	bI = aO
cS:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(bF == 1) != 0 {
		goto cT
	}
cU:
	i1 = m.G1
	if i1 == 0 {
		goto cV
	}
cW:
	jb = m.G1
	if jb == 1 {
		d = dj
		e = dk
		h = dB
		f = dl
		i = dC
		g = 16
		goto a
	}
	goto L
cL:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 8
	iJ = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(dm)))
	iL = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	dn = iK
	do = iL
	goto cM
v:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = dt
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ds
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = bH
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 8
	goto cW
cN:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	bF = iS
	goto cO
cP:
	iU = m.G0
	bG = iU - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 37
	iV = *(*int32)(unsafe.Add(a, _consts[46]))
	aO = bG + 12
	bH = iV
	goto cQ
cR:
	dq = 1
	m.StepsLeft = b - 1
	iX = Fn7660(m, dq, aO, bH)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == dq {
		ds = aO
		dt = 0
		goto v
	}
	bI = iX
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn5257(m, bI)
	a = m.M
	b = m.StepsLeft
	dr = 1
	i0 = m.G1
	if i0 == dr {
		ds = bI
		dt = dr
		goto v
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bz, bA, bB, bC, bD, t, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var d, c, aT, aU, aV, U, V, aW, z, bN, bO, bP, bQ, bR, bS, bT int32
	var i, bU, bV, aX, bW, bX, an, bY, bZ, b0, W, j, f, w, b1, aY int32
	var b2, b3, ao, b4, X, b5, b6, b7, ap, aZ, b8, aq, g, e, b9, ca int32
	var Y, cb, Z, cc, cd, a0, ce, ar, cf, a1, cg, as, a2, J, ch, aa int32
	var ci, ab, cj, ck, cl, ac, cm, cn, a3, a4, at, co, cp, au, cq, av int32
	var ad, K, cr, cs, ct, ae, cu, cv, a5, a6, L, A, B, cw, cx, cy int32
	var af, cz, a7, cA, cB, D, cC, a8, aw, cD, cE, cF, ax, cG, N, O int32
	var P, Q, cH, cI, cJ, a9, ba, x, ag, ah, cK, cL, bb, ai, bc, bd int32
	var cM, be, bf, cN, bg, bh, ay, bi, bj, bk, az, C, cO, aA, bl, cP int32
	var cQ, cR, cS, cT, E, cU, cV, cW, cX, cY, cZ, aB, aC, aD, aE, R int32
	var bm, c0, c1, c2, c3, c4, c5, c6, bn, c7, c8, aF, aG, c9, bo, da int32
	var db, bp, dc, dd, de, df, dg, dh, di, F, dj, dk, dl, bq, dm, G int32
	var dn, do, aH, dp, dq, dr, aI, ds, y, S, br, H, aJ, aK, aL, dt int32
	var aj, du, ak, dv, dw, dx, al, dy, dz, bs, bt, bu, dA, dB, aM, bv int32
	var aN, aO, aP, T, am, dC, dD, dE, bw, dF, aQ, aR, dG, aS, bx, I int32
	var dH, by, h, dI, k, l, n, o, p, q, r, s, dJ, dK, dL, dM int32
	var dN, dO, u, dP, dQ, dR int32
	v = 0
	bz = m.G1
	if bz == 2 {
		goto n
	}
	d = l0
	c = l1
	aT = v
	aU = v
	aV = v
	U = v
	V = v
	aW = v
	z = v
o:
	bN = m.G1
	if bN == 2 {
		goto p
	}
	i = v
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	W = aT
	j = aU
	f = aV
	w = aW
s:
	b1 = m.G1
	aY = 0
	if base.B2i32(b1 == aY)|base.B2i32(i == aY) != 0 {
		goto t
	}
	ao = W
u:
	b4 = m.G1
	if b4 != 0 {
		goto v
	}
	X = base.B2i32(ao == 0)
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aq = X
	g = U
	e = V
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	Y = aq
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	Z = Y
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	ar = z
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
G:
	a2 = Z
	J = ar
H:
	ch = m.G1
	if ch != 0 {
		goto I
	}
	aa = base.B2i32(j == 2)
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	ab = aa
L:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	ac = j
N:
	cm = m.G1
	if cm == 0 {
		goto O
	}
	a3 = ac
P:
	a4 = ab
	at = a3
Q:
	co = m.G1
	if co == 0 {
		goto R
	}
	ad = a4
	K = at
S:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
	ae = g
U:
	cu = m.G1
	if cu == 0 {
		goto V
	}
	a5 = K
W:
	a6 = ad
	L = a5
	A = ae
	B = J
X:
	cw = m.G1
	if cw == 0 {
		goto Y
	}
	af = a6
Z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	D = af
ab:
	cC = m.G1
	if cC == 0 {
		goto ac
	}
	aw = L
ad:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	ax = aw
af:
	cG = m.G1
	if cG == 0 {
		ba = D
		x = ax
		ag = A
		ah = B
		goto ag
	}
	N = D
	O = ax
	P = A
	Q = B
e:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
	a9 = O
ai:
	ba = N
	x = a9
	ag = P
	ah = Q
ag:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
	az = d
	C = ba
ak:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 7) != 0 {
		goto al
	}
	G = c
am:
	dn = m.G1
	if dn == 0 {
		goto an
	}
	aH = az
ao:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 8) != 0 {
		goto ap
	}
	aI = aH
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
	y = aI
	S = G
	br = C
	H = x
	aJ = ag
	aK = e
	aL = ah
as:
	dt = m.G1
	if dt != 0 {
		goto at
	}
	aj = base.B2i32(H == 2)
au:
	du = m.G1
	if du == 0 {
		goto av
	}
	ak = aj
aw:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 9) != 0 {
		goto ax
	}
	al = H
ay:
	dy = m.G1
	if dy == 0 {
		goto az
	}
	bs = al
aA:
	bt = ak
	bu = bs
aB:
	dA = m.G1
	if dA == 0 {
		goto aC
	}
	aP = y
	T = bt
	am = bu
aD:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 10) != 0 {
		goto aE
	}
	bw = aP
aF:
	dF = m.G1
	if dF == 0 {
		goto aG
	}
	aQ = T
	aR = am
f:
	dG = m.G1
	if dG == 0 {
		goto aH
	}
	bx = aQ
aI:
	I = bx
c:
	dH = m.G1
	if dH != 0 {
		goto aJ
	}
	by = 6
aK:
	h = by
a:
	dI = m.G1
	if dI == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 36
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bE
	c = bM
	aT = bF
	aU = bG
	aV = bH
	U = bJ
	V = bI
	aW = bK
	z = bL
	goto o
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = r
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 36
	m.StepsLeft = b
	return 0
p:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	i = bT
	goto q
r:
	bV = m.G0
	aX = bV - 32
	m.G0 = aX
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	if bW&4064 != 0 {
		goto aM
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+20)))
	an = bX
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(an+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	b0 = *(*int32)(unsafe.Add(a, _consts[83]))
	W = b0
	j = bZ
	f = bY
	w = aX
	goto s
aM:
	an = d + 16
	goto aN
t:
	m.StepsLeft = b - 1
	b2 = Fn7645(m, c, W)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = d
		l = c
		n = W
		o = j
		p = U
		q = V
		r = z
		s = 0
		goto b
	}
	ao = b2
	goto u
v:
	X = ao
	goto w
x:
	if X != 0 {
		y = d
		S = c
		br = X
		H = j
		aJ = U
		aK = V
		aL = z
		goto as
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if b6&4064 != 0 {
		goto aO
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ap = b7
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if f == 2 {
		goto g
	}
	if aZ != 2 {
		goto g
	}
	h = 0
	goto a
aO:
	ap = c + 16
	goto aP
g:
	aq = base.B2i32(j == 2)
	g = b8
	e = aZ
	goto y
z:
	if aq == 0 {
		goto aQ
	}
	ca = base.B2i32(g == 2)
	if g == 2 {
		a6 = ca
		L = j
		A = g
		B = z
		goto X
	}
aR:
	Y = base.B2i32(e == 2)
	goto A
aQ:
	if g != 2 {
		goto aR
	}
	h = 0
	goto a
B:
	if Y != 0 {
		a2 = Y
		J = z
		goto H
	}
	Z = 0
	goto C
D:
	m.StepsLeft = b - 1
	cd = Fn8641(m, g, e)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ce = m.G1
	if ce == a0 {
		k = d
		l = c
		n = Z
		o = j
		p = g
		q = e
		r = z
		s = a0
		goto b
	}
	ar = cd
	goto E
F:
	a1 = 0
	if c == a1 {
		as = a1
		goto h
	}
	if c&3 != 0 {
		as = 0
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	as = cg >> 31
h:
	if as < ar {
		h = Z
		goto a
	}
	goto G
I:
	aa = a2
	goto J
K:
	if aa != 0 {
		a4 = aa
		at = j
		goto Q
	}
	ab = 0
	goto L
M:
	m.StepsLeft = b - 1
	ck = Fn8641(m, j, g)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = d
		l = c
		n = ab
		o = j
		p = g
		q = e
		r = J
		s = 2
		goto b
	}
	ac = ck
	goto N
O:
	cn = base.B2i32(0 < ac)
	if 0 < ac {
		h = ab
		goto a
	}
	a3 = cn
	goto P
R:
	cp = base.B2i32(f == 2)
	if f == 2 {
		N = cp
		O = at
		P = g
		Q = J
		goto e
	}
	au = 0
	if d == au {
		av = au
		goto i
	}
	if d&3 != 0 {
		av = 0
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	av = cq >> 31
i:
	ad = au
	K = av
	goto S
T:
	m.StepsLeft = b - 1
	cs = Fn8641(m, g, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = d
		l = c
		n = ad
		o = K
		p = g
		q = e
		r = J
		s = 3
		goto b
	}
	ae = cs
	goto U
V:
	cv = base.B2i32(K < ae)
	if K < ae {
		h = ad
		goto a
	}
	a5 = cv
	goto W
Y:
	cx = base.B2i32(f == 2)
	if f == 2 {
		N = cx
		O = L
		P = A
		Q = B
		goto e
	}
	cy = base.B2i32(e == 2)
	if e == 2 {
		N = cy
		O = L
		P = A
		Q = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e
	af = w + 16
	goto Z
aa:
	a7 = 1
	m.StepsLeft = b - 1
	cA = Fn10885(m, f, 135, a7, af)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == a7 {
		k = d
		l = c
		n = af
		o = L
		p = A
		q = e
		r = B
		s = 4
		goto b
	}
	D = cA
	goto ab
ac:
	a8 = base.B2i32(D != 2)
	if a8 != 0 {
		aw = a8
		goto ad
	}
	h = 0
	goto a
ae:
	m.StepsLeft = b - 1
	cE = Fn4236(m, D, f, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = d
		l = c
		n = D
		o = aw
		p = A
		q = e
		r = B
		s = 5
		goto b
	}
	ax = cE
	goto af
ah:
	m.StepsLeft = b - 1
	cI = Fn8641(m, f, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = d
		l = c
		n = N
		o = O
		p = P
		q = e
		r = Q
		s = 6
		goto b
	}
	a9 = cI
	goto ai
aj:
	cL = base.B2i32(d == 0)
	if d == 0 {
		bf = cL
		goto j
	}
	bb = d & 3
	if bb != 0 {
		bf = bb
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = 0
	bd = base.B2i32(c == bc)
	if bd == bc {
		goto aS
	}
	be = bd
aT:
	if 0 <= ai {
		goto d
	}
	aQ = be
	aR = x
	goto f
k:
	if 0 <= x {
		I = bi
		goto c
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	az = bk
	C = bj
	goto ak
aU:
	if ai < 0 {
		aQ = bh
		aR = x
		goto f
	}
	bi = bh
	goto k
d:
	ay = 0
	if ay <= x {
		I = ay
		goto c
	}
	h = ay
	goto a
aV:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = base.B2i32(bg^ai < 0)
	if bg^ai < 0 {
		goto aU
	}
	goto d
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= cN {
		goto d
	}
	bi = bf
	goto k
aS:
	cM = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		goto aV
	}
	be = cM
	goto aT
al:
	aA = 0
	bl = 2
	cP = m.G1
	if cP == bl {
		goto aW
	}
	aB = 4175
	aC = c
	aD = aA
	aE = bl
	R = w
	bm = aA
aX:
	c0 = m.G1
	if c0 == 2 {
		goto aY
	}
	bn = aA
aZ:
	c7 = m.G1
	if c7 == 0 {
		goto a0
	}
	aG = bm
a1:
	c9 = m.G1
	bo = 0
	if base.B2i32(c9 == bo)|base.B2i32(bn == bo) != 0 {
		goto a2
	}
	bp = R
a3:
	dc = m.G1
	if dc == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dm = m.G1
	if dm == 1 {
		k = az
		l = c
		n = C
		o = x
		p = ag
		q = e
		r = ah
		s = 7
		goto b
	}
	G = bq
	goto am
aW:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	cV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aB = cU
	aC = cV
	aD = cW
	aE = cX
	R = cY
	bm = cZ
	goto aX
a5:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bq = 0
	goto l
aY:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bn = c6
	goto aZ
a0:
	c8 = m.G0
	aF = c8 - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = R
	aG = aF
	goto a1
a2:
	m.StepsLeft = b - 1
	da = Fn5297(m, aB, aC, aD, aE, R)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto a5
	}
	bp = da
	goto a3
a4:
	m.G0 = aG + 16
	bq = bp
	goto l
an:
	do = base.B2i32(G == 2)
	if G == 2 {
		h = C
		goto a
	}
	aH = do
	goto ao
ap:
	m.StepsLeft = b - 1
	dq = Fn8641(m, f, G)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = aH
		l = G
		n = C
		o = x
		p = ag
		q = e
		r = ah
		s = 8
		goto b
	}
	aI = dq
	goto aq
ar:
	if 0 <= aI {
		I = C
		goto c
	}
	h = C
	goto a
at:
	aj = br
	goto au
av:
	if aj != 0 {
		bt = aj
		bu = H
		goto aB
	}
	ak = 0
	goto aw
ax:
	m.StepsLeft = b - 1
	dw = Fn8641(m, H, S)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		k = y
		l = S
		n = ak
		o = H
		p = aJ
		q = aK
		r = aL
		s = 9
		goto b
	}
	al = dw
	goto ay
az:
	dz = base.B2i32(0 < al)
	if 0 < al {
		h = ak
		goto a
	}
	bs = dz
	goto aA
aC:
	dB = base.B2i32(f == 2)
	if f == 2 {
		I = dB
		goto c
	}
	aM = 0
	if y == aM {
		aN = y
		aO = aM
		goto m
	}
	if y&3 != 0 {
		aN = y
		aO = 0
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = bv
	aO = bv >> 31
m:
	aP = aN
	T = aM
	am = aO
	goto aD
aE:
	m.StepsLeft = b - 1
	dD = Fn8641(m, S, f)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = aP
		l = S
		n = T
		o = am
		p = aJ
		q = aK
		r = aL
		s = 10
		goto b
	}
	bw = dD
	goto aF
aG:
	if am < bw {
		h = T
		goto a
	}
	I = T
	goto c
aH:
	aS = 0
	if aR <= aS {
		h = aS
		goto a
	}
	bx = aS
	goto aI
aJ:
	by = I
	goto aK
aL:
	m.G0 = w + 32
	m.StepsLeft = b
	return h
}
func Fn8638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, dc, dd, de, df, dg, v, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, B, P, y, bZ, b0, b1, b2, b3, ba, C, D, ds, dt, du int32
	var dv, dw, dx, dy, g, dz, dA, bb, b4, dB, bc, dC, dD, b5, at, i int32
	var h, e, z, dE, au, dF, b6, b7, b8, bd, be, dG, b9, ca, dH, dI int32
	var dJ, dK, dL, bf, dM, dN, dO, av, bg, bh, dP, dQ, dR, dS, dT, dU int32
	var dV, bi, dW, cb, dX, dY, bj, dZ, cc, d0, d1, cd, ce, d2, d3, d4 int32
	var d5, d6, d7, bk, d8, d9, ea, eb, ec, W, cf, ed, aw, X, Y, ee int32
	var ef, cg, eg, ax, eh, ei, ej, ch, ci, cj, d, ck, bl, ek, bm, cl int32
	var el, ay, Q, c, f, em, Z, en, cm, eo, ep, eq, az, er, cn, co int32
	var cp, es, et, aa, cq, eu, ev, ew, aA, ex, ey, bn, ez, cr, cs, ct int32
	var H, F, aB, eA, ab, ac, ad, eB, eC, eD, eE, aC, eF, cu, cv, cw int32
	var cx, cy, bo, R, S, T, eG, cz, cA, cB, cC, I, ae, bp, bq, aD int32
	var eH, cD, aE, cE, cF, cG, cH, cI, cJ, cK, br, bs, af, J, ag, ah int32
	var U, ai, eI, eJ, eK, aF, eL, cL, bt, cM, bu, bv, cN, bw, bx, aj int32
	var by, eM, cO, cP, cQ, cR, K, L, ak, G, E, aG, N, O, eN, eO int32
	var cS, cT, eP, eQ, eR, aH, eS, cU, bz, eT, eU, al, eV, cV, cW, bA int32
	var aI, cX, am, aJ, aK, aL, aM, aN, aO, eW, eX, an, eY, bB, eZ, e0 int32
	var e1, e2, e3, cY, e4, e5, w, cZ, e6, e7, e8, e9, fa, fb, fc, c0 int32
	var fd, aP, c1, fe, ff, bC, bD, fg, c2, fh, fi, c3, aQ, fj, fk, fl int32
	var fm, fn, fo, fp, c4, fq, fr, fs, aR, ft, aS, fu, fv, fw, fx, c5 int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, fy, fz, aT, fA, fB, fC, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, fD, c6, aU, aV, aW, aX, aY int32
	var ao, aZ, a0, a1, a2, fE, c7, V, ap, aq, a3, a4, bX, ar, as, a5 int32
	var a6, fF, fG, a7, fH, fI, fJ, a8, fK, c8, a9, c9, da, bY, db, fL int32
	var fM, fN, j, k, l, n, o, p, q, r, s, t, u, fO, fP, fQ int32
	var fR, fS, fT, x, fU, fV, fW int32
	A = 0
	dc = m.G1
	if dc == 2 {
		goto m
	}
	B = l0
	P = l1
	y = l2
	bZ = A
	b0 = A
	b1 = A
	b2 = A
	b3 = A
	ba = A
	C = A
	D = A
n:
	ds = m.G1
	if ds == 2 {
		goto o
	}
	g = A
p:
	dz = m.G1
	if dz == 0 {
		goto q
	}
	at = bZ
	i = b0
	h = b1
	e = b2
	z = b3
r:
	dE = m.G1
	if dE == 0 {
		goto s
	}
	bd = at
	be = ba
t:
	dG = m.G1
	b9 = 0
	if base.B2i32(dG == b9)|base.B2i32(g == b9) != 0 {
		goto u
	}
v:
	ec = m.G1
	if ec == 0 {
		goto w
	}
	W = bd
	cf = be
x:
	ed = m.G1
	if ed == 0 {
		goto y
	}
	aw = B
	X = P
	Y = cf
z:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ax = aw
B:
	eh = m.G1
	if eh != 0 {
		goto C
	}
	ei = base.B2i32(ax == 0)
	if ax == 0 {
		bA = ei
		aI = X
		cX = y
		am = W
		aJ = i
		aK = h
		aL = z
		aM = Y
		aN = C
		aO = D
		goto D
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = ej
	ci = e + 8
E:
	cj = X
	d = ch
	ck = Y
	bl = ci
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	ay = bl
	Q = cj
	c = y
	f = ck
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	Z = ay
J:
	en = m.G1
	if Z != 0 {
		goto K
	}
	cm = 1
L:
	if cm != 0 {
		goto M
	}
	cp = Z
N:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto O
	}
	aa = base.B2i32(i == 2)
P:
	if aa != 0 {
		goto Q
	}
	cq = 1
R:
	if cq == 0 {
		bn = aa
		goto e
	}
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aA = aa
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	bn = aA
e:
	ez = m.G1
	if ez != 0 {
		goto V
	}
	cr = d
	cs = 0
	ct = -1
W:
	H = cr
	F = cs
	aB = ct
X:
	eA = m.G1
	if eA == 0 {
		goto Y
	}
	ab = i
	ac = z
	ad = C
Z:
	eB = m.G1
	if eB|ab == 0 {
		goto aa
	}
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	aC = ab
ac:
	eF = m.G1
	if eF == 0 {
		goto ad
	}
	cv = aC
	cw = h
	cx = ac
	cy = ad
ae:
	bo = cv
	R = cw
	S = cx
	T = cy
f:
	eG = m.G1
	if eG == 0 {
		goto af
	}
	cB = aB
	cC = H
	I = bo
	ae = R
	bp = S
	bq = T
	aD = F
ag:
	eH = m.G1
	if eH == 0 {
		goto ah
	}
	cH = cB
	cI = cC
	cJ = d
	cK = bq
ai:
	br = cH
	bs = cI
	af = cJ
	J = I
	ag = ae
	ah = bp
	U = cK
	ai = aD
aj:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ak
	}
	aF = br
al:
	eL = m.G1
	if eL == 0 {
		goto am
	}
	cM = aF
	bu = bs
	bv = af
	cN = J
	bw = ag
	bx = ah
	aj = U
	by = ai
an:
	eM = m.G1
	if eM == 0 {
		goto ao
	}
	cQ = cM
	cR = cN
ap:
	K = cQ
	L = bu
	ak = bv
	G = cR
	E = bw
	aG = bx
	N = aj
	O = by
g:
	eN = m.G1
	eO = m.G1
	if eO != 0 {
		goto aq
	}
	cS = base.B2i32(E == 2)
ar:
	if cS != 0 {
		goto as
	}
	cT = 1
at:
	if cT != 0 {
		goto au
	}
	bz = ak
av:
	eT = m.G1
	if eT == 0 {
		goto aw
	}
	al = bz
ax:
	eV = m.G1
	if eV == 0 {
		goto ay
	}
	bA = K
	aI = L
	cX = c
	am = al
	aJ = G
	aK = E
	aL = aG
	aM = f
	aN = N
	aO = O
D:
	eW = m.G1
	if eW == 0 {
		goto az
	}
	an = cX
aA:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(g == 7) != 0 {
		goto aB
	}
	aS = bA
aC:
	fu = m.G1
	if fu == 0 {
		goto aD
	}
aE:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 8) != 0 {
		goto aF
	}
aG:
	fx = m.G1
	if fx == 0 {
		goto aH
	}
	c5 = aS
	bE = aI
	bF = an
	bG = am
	bH = aJ
	bI = aK
	bJ = aL
	bK = aM
	bL = aN
	bM = aO
aI:
	fy = m.G1
	if fy == 0 {
		goto aJ
	}
	aT = c5
aK:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 9) != 0 {
		goto aL
	}
aM:
	fC = m.G1
	if fC == 0 {
		goto aN
	}
	bN = aT
	bO = bE
	bP = bF
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	bW = bM
h:
	fD = m.G1
	if fD != 0 {
		goto aO
	}
	c6 = -1
aP:
	aU = bN
	aV = bO
	aW = bP
	aX = bQ
	aY = bR
	ao = bS
	aZ = c6
	a0 = bU
	a1 = bV
	a2 = bW
c:
	fE = m.G1
	if fE != 0 {
		goto aQ
	}
	c7 = ao
aR:
	V = aU
	ap = aV
	aq = c7
	a3 = aX
	a4 = aY
	bX = ao
	ar = aZ
	as = a0
	a5 = a1
	a6 = a2
i:
	fF = m.G1
	if fF == 0 {
		goto aS
	}
	a7 = bX
aT:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 10) != 0 {
		goto aU
	}
	a8 = a3
aV:
	fK = m.G1
	if fK == 0 {
		goto aW
	}
	bY = V
	db = a7
aX:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 11) != 0 {
		goto aY
	}
aZ:
	fN = m.G1
	if fN == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 44
	dg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	di = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+28))
	do = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	B = dh
	P = dr
	y = di
	bZ = dj
	b0 = dk
	b1 = dl
	b2 = dm
	b3 = dn
	ba = do
	C = dp
	D = dq
	goto n
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = u
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = t
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 44
	m.StepsLeft = b
	return 0
o:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	g = dy
	goto p
q:
	dA = m.G0
	bb = dA - 16
	m.G0 = bb
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b4&1040384 != 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(y+20)))
	bc = dB
a2:
	dC = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(bc)))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b5
	at = base.B2i32(B <= b5)
	i = dD
	h = dC
	e = bb
	z = b4
	goto r
a1:
	bc = y + 16
	goto a2
s:
	if at != 0 {
		b7 = at
		b8 = ba
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	dF = base.B2i32(B == 1)
	if B == 1 {
		W = au
		cf = dF
		goto x
	}
	b6 = base.B2i32(B != 2)
	if B != 2 {
		b7 = au
		b8 = b6
		goto j
	}
	cj = P
	d = au
	ck = b6
	bl = P + 4
	goto F
j:
	bd = b7
	be = b8
	goto t
u:
	ca = 2
	dH = m.G1
	if dH == ca {
		goto a3
	}
	av = B
	bg = 1
	bh = ca
a4:
	dP = m.G1
	if dP == 2 {
		goto a5
	}
	bi = 0
a6:
	dW = m.G1
	cb = 0
	if base.B2i32(dW == cb)|base.B2i32(bi == cb) != 0 {
		goto a7
	}
	bj = av
a8:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(bi == 1) != 0 {
		goto a9
	}
ba:
	d1 = m.G1
	if d1 == 0 {
		goto bb
	}
bc:
	eb = m.G1
	if eb == 1 {
		j = B
		k = P
		l = y
		n = bd
		o = i
		p = h
		q = z
		r = be
		s = C
		t = D
		u = 0
		goto a
	}
	goto v
a3:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	av = dM
	bg = dN
	bh = dO
	goto a4
k:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ce
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cd
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	goto bc
a5:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bi = dV
	goto a6
a7:
	m.StepsLeft = b - 1
	dX = Fn10851(m, av, bg, bh)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		cd = av
		ce = 0
		goto k
	}
	bj = dX
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5257(m, bj)
	a = m.M
	b = m.StepsLeft
	cc = 1
	d0 = m.G1
	if d0 == cc {
		cd = bj
		ce = cc
		goto k
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	aw = e + 12
	X = e + 8
	Y = e + 4
	goto z
A:
	m.StepsLeft = b - 1
	ef = Fn8605(m, W, aw, X, Y)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eg = m.G1
	if eg == cg {
		j = aw
		k = X
		l = y
		n = W
		o = i
		p = h
		q = z
		r = Y
		s = C
		t = D
		u = cg
		goto a
	}
	ax = ef
	goto B
C:
	ch = W
	ci = ax
	goto E
G:
	bm = 0
	cl = base.B2i32(y&3 == bm) & base.B2i32(y != bm)
	el = *(*int32)(unsafe.Add(a, uint32(bl)))
	ay = base.B2i32(d == 2)
	Q = cl
	c = el
	f = cl & base.B2i32(z < bm)
	goto H
I:
	if ay != 0 {
		cB = ay
		cC = Q
		I = i
		ae = h
		bp = z
		bq = C
		aD = D
		goto ag
	}
	Z = base.B2i32(c == 2)
	goto J
K:
	cm = en
	goto L
M:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 2) != 0 {
		goto bd
	}
	az = Z
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	co = az
bg:
	cp = co
	goto N
bd:
	m.StepsLeft = b - 1
	ep = Fn8661(m, d, c)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = Z
		k = Q
		l = c
		n = d
		o = i
		p = h
		q = z
		r = f
		s = C
		t = D
		u = 2
		goto a
	}
	az = ep
	goto be
bf:
	cn = base.B2i32(0 < az)
	if 0 < az {
		c5 = cn
		bE = Q
		bF = c
		bG = d
		bH = i
		bI = h
		bJ = z
		bK = f
		bL = C
		bM = D
		goto aI
	}
	co = cn
	goto bg
O:
	aa = cp
	goto P
Q:
	cq = es
	goto R
S:
	m.StepsLeft = b - 1
	ev = Fn8661(m, i, d)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = aa
		k = Q
		l = c
		n = d
		o = i
		p = h
		q = z
		r = f
		s = C
		t = D
		u = 3
		goto a
	}
	aA = ev
	goto T
U:
	ey = base.B2i32(aA < 0)
	if aA < 0 {
		bn = ey
		goto e
	}
	H = i
	F = 1
	aB = 0
	goto X
V:
	cr = Q
	cs = D
	ct = bn
	goto W
Y:
	ab = base.B2i32(h != 2)
	ac = 0
	ad = 1
	goto Z
aa:
	bo = ab
	R = 2
	S = ac
	T = ad
	goto f
ab:
	m.StepsLeft = b - 1
	eD = Fn8661(m, h, d)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		j = aB
		k = H
		l = c
		n = d
		o = ab
		p = h
		q = ac
		r = f
		s = ad
		t = F
		u = 4
		goto a
	}
	aC = eD
	goto ac
ad:
	cu = base.B2i32(0 <= aC)
	if 0 <= aC {
		bo = cu
		R = h
		S = ac
		T = ad
		goto f
	}
	cv = cu
	cw = d
	cx = -1
	cy = 0
	goto ae
af:
	cz = base.B2i32(c == 2)
	if c == 2 {
		aU = aB
		aV = H
		aW = c
		aX = d
		aY = cz
		ao = R
		aZ = S
		a0 = f
		a1 = T
		a2 = F
		goto c
	}
	cA = base.B2i32(F == 0)
	if F == 0 {
		cM = cA
		bu = H
		bv = d
		cN = cz
		bw = R
		bx = S
		aj = T
		by = F
		goto an
	}
	br = cA
	bs = H
	af = d
	J = H
	ag = R
	ah = S
	U = T
	ai = F
	goto aj
ah:
	if c == 2 {
		goto bh
	}
	aE = 2
	cE = 1
	cF = 0
	cG = base.B2i32(I == aE)
	if I == aE {
		K = cF
		L = aE
		ak = cG
		G = I
		E = ae
		aG = bp
		N = cE
		O = aD
		goto g
	}
	cH = cF
	cI = aE
	cJ = cG
	cK = cE
	goto ai
bh:
	cD = 0
	V = cD
	ap = I
	aq = ae
	a3 = d
	a4 = I
	bX = ae
	ar = cD
	as = f
	a5 = bq
	a6 = aD
	goto i
ak:
	m.StepsLeft = b - 1
	eJ = Fn8661(m, J, c)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = br
		k = bs
		l = c
		n = af
		o = J
		p = ag
		q = ah
		r = f
		s = U
		t = ai
		u = 5
		goto a
	}
	aF = eJ
	goto al
am:
	cL = base.B2i32(0 < aF)
	if 0 < aF {
		goto bi
	}
	bt = J
bj:
	if U != 0 {
		K = cL
		L = bt
		ak = af
		G = J
		E = ag
		aG = ah
		N = U
		O = ai
		goto g
	}
	bN = cL
	bO = bt
	bP = c
	bQ = af
	bR = J
	bS = ag
	bT = ah
	bU = f
	bV = U
	bW = ai
	goto h
bi:
	bt = c
	goto bj
ao:
	cO = -1
	cP = base.B2i32(aj == 0)
	if aj == 0 {
		bN = cO
		bO = bu
		bP = c
		bQ = bv
		bR = cP
		bS = bw
		bT = bx
		bU = f
		bV = aj
		bW = by
		goto h
	}
	cQ = cO
	cR = cP
	goto ap
aq:
	cS = G
	goto ar
as:
	cT = eN
	goto at
au:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 6) != 0 {
		goto bk
	}
	aH = ak
bl:
	eS = m.G1
	cU = 0
	if base.B2i32(eS == cU)&base.B2i32(aH <= cU) != 0 {
		al = aH
		goto ax
	}
	bz = aH
	goto av
bk:
	m.StepsLeft = b - 1
	eQ = Fn8661(m, E, c)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = K
		k = L
		l = c
		n = ak
		o = G
		p = E
		q = aG
		r = f
		s = N
		t = O
		u = 6
		goto a
	}
	aH = eQ
	goto bl
aw:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = K
	ap = L
	aq = c
	a3 = bz
	a4 = G
	bX = E
	ar = 1
	as = eU
	a5 = N
	a6 = O
	goto i
ay:
	cV = 0
	if al != 0 {
		aU = K
		aV = L
		aW = c
		aX = al
		aY = G
		ao = E
		aZ = cV
		a0 = f
		a1 = N
		a2 = O
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = K
	aV = L
	aW = cW
	aX = al
	aY = G
	ao = E
	aZ = cV
	a0 = f | cW
	a1 = N
	a2 = O
	goto c
az:
	eX = *(*int32)(unsafe.Add(a, _consts[52]))
	an = eX
	goto aA
aB:
	bB = 0
	eZ = m.G1
	if eZ == 2 {
		goto bm
	}
	w = am
	cZ = bB
bn:
	e6 = m.G1
	if e6 == 2 {
		goto bo
	}
	c0 = bB
bp:
	fd = m.G1
	if fd == 0 {
		goto bq
	}
	aP = cZ
	c1 = bB
br:
	fe = m.G1
	if fe == 0 {
		goto bs
	}
	bD = aP
bt:
	fg = m.G1
	c2 = 0
	if base.B2i32(fg == c2)|base.B2i32(c0 == c2) != 0 {
		goto bu
	}
	c3 = bD
bv:
	aQ = c3
d:
	fj = m.G1
	if fj == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ft = m.G1
	if ft == 1 {
		j = bA
		k = aI
		l = an
		n = am
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = aO
		u = 7
		goto a
	}
	aS = aR
	goto aC
bm:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 8
	e3 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cY)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	w = e4
	cZ = e5
	goto bn
bx:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = w
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bD
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	aR = 0
	goto b
bo:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	c0 = fc
	goto bp
bq:
	if w == 2 {
		goto by
	}
	if w&1 != 0 {
		goto bz
	}
	aP = 25239215
	c1 = base.B2i32(w&254 == 14)
	goto br
by:
	aR = 25240286
	goto b
bz:
	aR = 25218918
	goto b
bs:
	if c1 != 0 {
		aQ = aP
		goto d
	}
	if w == 0 {
		goto l
	}
	if w&2 != 0 {
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(w)))
	if ff&31 == 20 {
		aQ = aP
		goto d
	}
l:
	if w == 6 {
		goto bA
	}
	bC = 25263023
bB:
	switch w {
	case 0, 6:
		aQ = bC
		goto d
	default:
	}
	bD = bC
	goto bt
bA:
	bC = 25256831
	goto bB
bu:
	m.StepsLeft = b - 1
	fh = Fn10623(m, w)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bx
	}
	c3 = fh
	goto bv
bw:
	aR = aQ
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5083(m, an, 25358802, e)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		j = aS
		k = aI
		l = an
		n = am
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = aO
		u = 8
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	fz = *(*int32)(unsafe.Add(a, _consts[19]))
	aT = fz
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5083(m, aT, 25178989, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		j = aT
		k = bE
		l = bF
		n = bG
		o = bH
		p = bI
		q = bJ
		r = bK
		s = bL
		t = bM
		u = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	c6 = bT
	goto aP
aQ:
	c7 = aW
	goto aR
aS:
	fG = *(*int32)(unsafe.Add(a, _consts[83]))
	a7 = fG
	goto aT
aU:
	m.StepsLeft = b - 1
	fI = Fn7638(m, a7)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		j = V
		k = ap
		l = aq
		n = a3
		o = a4
		p = a7
		q = ar
		r = as
		s = a5
		t = a6
		u = 10
		goto a
	}
	a8 = fI
	goto aV
aW:
	c8 = 6
	if as != 0 {
		goto bC
	}
	a9 = 0
bD:
	if V == ar {
		goto bE
	}
	c9 = a9
bF:
	if V != 0 {
		goto bG
	}
	da = a9
bH:
	bY = da
	db = a9
	goto aX
bC:
	a9 = c8
	goto bD
bE:
	c9 = c8
	goto bF
bG:
	da = c9
	goto bH
aY:
	m.StepsLeft = b - 1
	Fn8604(m, a8, ap, aq, bY)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		j = bY
		k = ap
		l = aq
		n = a8
		o = a4
		p = db
		q = ar
		r = as
		s = a5
		t = a6
		u = 11
		goto a
	}
	goto aZ
a0:
	m.G0 = e + 16
	m.StepsLeft = b
	return a8
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dt, du, dv, dw, dx, y, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, c, d, F, bJ, ae, bK, af, ag, ah, aY, dI, dJ, dK, dL, dM int32
	var dN, dO, f, dP, bL, bM, ai, W, dQ, bN, dR, dS, e, dT, dU, bO int32
	var dV, z, dW, bP, bQ, bR, aZ, a0, g, dX, dY, bS, dZ, bT, bU, bV int32
	var bW, X, d0, bX, aj, L, Y, d1, a1, d2, d3, d4, d5, d6, N, d7 int32
	var d8, d9, ea, eb, ec, a2, ak, al, am, bY, bZ, ed, ee, ef, eg, eh int32
	var ei, ej, a3, ek, el, a4, b0, em, en, eo, an, ao, a5, ep, b1, b2 int32
	var eq, er, I, es, et, b3, ap, aq, a6, eu, b4, b5, b6, ev, b7, b8 int32
	var b9, ca, ew, cb, ex, ey, cc, cd, ce, cf, ez, eA, eB, eC, eD, eE int32
	var O, eF, eG, eH, cg, eI, u, eJ, eK, ch, eL, eM, eN, ar, eO, ci int32
	var eP, a7, a8, eQ, eR, as, eS, cj, at, a9, w, v, eT, eU, eV, x int32
	var eW, ck, P, eX, cl, au, av, A, eY, ba, eZ, e0, e1, e2, e3, Q int32
	var e4, e5, e6, e7, e8, e9, bb, aw, ax, ay, cm, cn, fa, fb, fc, fd int32
	var fe, ff, fg, bc, fh, fi, bd, co, fj, fk, fl, az, aA, be, fm, cp int32
	var cq, fn, fo, J, fp, fq, cr, aB, aC, bf, fr, cs, ct, cu, fs, cv int32
	var cw, cx, cy, ft, cz, fu, fv, cA, cB, cC, cD, fw, fx, fy, fz, fA int32
	var fB, R, fC, fD, fE, cE, fF, t, fG, aD, fH, bg, bh, fI, fJ, bi int32
	var fK, G, fL, fM, fN, fO, fP, fQ, fR, h, fS, fT, fU, fV, fW, bj int32
	var fX, cF, bk, B, fY, cG, fZ, bl, cH, bm, f0, cI, f1, f2, f3, f4 int32
	var f5, cJ, f6, f7, Z, cK, f8, f9, ga, gb, gc, gd, ge, bn, gf, aE int32
	var gg, cL, cM, cN, cO, cP, bo, aF, gh, cQ, gi, gj, bp, gk, aG, cR int32
	var gl, gm, cS, gn, cT, gp, cU, cV, cW, gq, gr, gs, gt, gu, gv, cX int32
	var gw, gx, gy, aH, gz, aa, gA, gB, aI, gC, cY, gD, gE, gF, gG, gH int32
	var bq, gI, gJ, gK, S, ab, cZ, gL, gM, gN, gO, gP, gQ, gR, aJ, gS int32
	var c0, gT, aK, c1, gU, c2, gV, gW, br, gX, C, gY, aL, gZ, g0, g1 int32
	var g2, c3, g3, bs, g4, T, g5, g6, g7, c4, g8, bt, bu, bv, g9, ha int32
	var hb, hc, hd, he, bw, hf, hg, hh, aM, hi, aN, hj, c5, hk, hl, hm int32
	var hn, ho, c6, hp, hq, ac, c7, hr, hs, ht, hu, hv, hw, hx, bx, hy int32
	var aO, hz, c8, c9, da, db, dc, by, aP, hA, dd, hB, hC, bz, hD, aQ int32
	var de, hE, hF, df, hG, dg, hH, dh, di, dj, hI, hJ, hK, hL, hM, hN int32
	var dk, hO, hP, hQ, aR, hR, bA, hS, aS, bB, hT, hU, aT, hV, dl, hW int32
	var hX, hY, hZ, h0, bC, h1, h2, h3, U, ad, dm, h4, h5, h6, h7, h8 int32
	var h9, ia, aU, ib, dn, ic, aV, do, id, dp, ie, ig, bD, ih, D, ii int32
	var aW, ij, ik, il, im, dq, in, bE, io, V, ip, iq, ir, dr, is, bF int32
	var bG, bH, it, iu, iv, iw, ix, iy, bI, iz, iA, iB, aX, iC, ds, K int32
	var iD, i, j, k, l, n, o, p, q, r, s, iE, iF, iG, iH, iI int32
	var iJ, E, iK, iL, iM int32
	H = 0
	dt = m.G1
	if dt == 2 {
		goto A
	}
	c = l0
	d = l1
	F = l2
	bJ = H
	ae = H
	bK = H
	af = H
	ag = H
	ah = H
	aY = H
B:
	dI = m.G1
	if dI == 2 {
		goto C
	}
	f = H
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ai = bJ
	W = bK
F:
	dQ = m.G1
	bN = 0
	if base.B2i32(dQ == bN)|base.B2i32(f == bN) != 0 {
		goto G
	}
	e = aY
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	z = ai
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	aZ = ae
	a0 = af
	g = ag
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	aj = aZ
	L = a0
	Y = ah
N:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	u = aj
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
R:
	eK = m.G1
	ch = 0
	if g&base.B2i32(eK == ch) == ch {
		goto S
	}
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	ar = z
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	a8 = ar
X:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	as = a8
j:
	eS = m.G1
	if eS != 0 {
		goto aa
	}
	cj = u
ab:
	at = cj
	a9 = u
	w = L
	v = Y
ac:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	x = at
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	au = c
	av = F
	A = a9
ag:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	t = au
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aD = av
ak:
	fH = m.G1
	if fH == 0 {
		goto al
	}
	bh = aD
am:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	bi = bh
q:
	fK = m.G1
	if fK == 0 {
		goto ap
	}
	G = bi
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
as:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
c:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
	h = t
av:
	fS = m.G1
	if fS == 0 {
		goto aw
	}
ax:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	bj = d
az:
	fX = m.G1
	if fX == 0 {
		goto aA
	}
	bk = bj
	B = x
aB:
	fY = m.G1
	if fY == 0 {
		goto aC
	}
	bm = bk
aD:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
	aa = bm
aF:
	gA = m.G1
	if gA == 0 {
		goto aG
	}
	aI = h
aH:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
	aN = aI
aJ:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	bA = aN
aL:
	hS = m.G1
	if hS == 0 {
		K = bA
		goto b
	}
	aS = bA
	bB = aa
r:
	hT = m.G1
	if hT == 0 {
		goto aM
	}
	aT = aS
aN:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 14) != 0 {
		goto aO
	}
	ds = aT
aP:
	K = ds
b:
	iD = m.G1
	if iD == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 40
	dx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dy
	d = dH
	F = dz
	bJ = dA
	ae = dB
	bK = dC
	af = dD
	ag = dE
	ah = dF
	aY = dG
	goto B
a:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = s
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 40
	m.StepsLeft = b
	return 0
C:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	f = dO
	goto D
E:
	bL = m.G0
	bM = bL - 16
	m.G0 = bM
	ai = bL
	W = bM
	goto F
G:
	m.StepsLeft = b - 1
	dR = Fn7505(m, 21, d)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = aY
		s = 0
		goto a
	}
	e = dR
	goto H
I:
	m.StepsLeft = b - 1
	dU = Fn8674(m, c, e)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dV = m.G1
	if dV == bO {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = e
		s = bO
		goto a
	}
	z = dU
	goto J
K:
	bP = 0
	bQ = base.B2i32(z&3 != bP)
	bR = base.B2i32(z == bP)
	aZ = bQ
	a0 = bR
	g = bQ | bR
	goto L
M:
	if g != 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	switch dY&31 - 4 {
	case 0:
		goto aS
	default:
	case 11:
		goto aT
	}
aR:
	bV = c & 3
	if c == 0 {
		goto s
	}
	if bV != 0 {
		goto s
	}
	X = c + 4
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(X)))
	bX = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bX
	aj = d0
	L = bX
	Y = bV
	goto N
aT:
	at = z
	a9 = aZ
	w = a0
	v = c & 3
	goto ac
aS:
	bS = 1
	if d&bS != 0 {
		goto aU
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bT = base.B2i32(dZ&32 == 0)
aV:
	if bT != 0 {
		goto aW
	}
	bU = c
aX:
	K = bU
	goto b
aU:
	bT = int32(uint32(d) >> 31)
	goto aV
aW:
	bU = bS
	goto aX
s:
	switch c {
	case 0:
		X = 28510708
		goto d
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if c&1 != 0 {
		goto a0
	}
	bW = 28512220
a1:
	X = bW
	goto d
aZ:
	X = 28510704
	goto d
aY:
	X = 28510700
	goto d
a0:
	bW = 28510636
	goto a1
O:
	a1 = 0
	d2 = m.G1
	if d2 == 2 {
		goto a2
	}
	a2 = L
	ak = aj
	al = 15
	am = 20
	bY = a1
	bZ = a1
a3:
	ed = m.G1
	if ed == 2 {
		goto a4
	}
	a3 = a1
a5:
	ek = m.G1
	if ek == 0 {
		goto a6
	}
	an = a2
	ao = bY
	a5 = bZ
a7:
	ep = m.G1
	b1 = 0
	if base.B2i32(ep == b1)|base.B2i32(a3 == b1) != 0 {
		goto a8
	}
	I = an
a9:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto ba
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if I&3 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap&31 != 26 {
		goto k
	}
	if ap&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap & -131078
	b5 = ap
	b6 = b3
bb:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	b7 = b5
	b8 = b6
	b9 = base.B2i32(ev&64 == 0)
bc:
	if b9 != 0 {
		goto bd
	}
	ca = 1
be:
	if ca != 0 {
		goto bf
	}
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eI = m.G1
	if eI == 1 {
		i = c
		j = d
		k = F
		l = z
		n = aj
		o = L
		p = g
		q = Y
		r = e
		s = 2
		goto a
	}
	u = cg
	goto P
a2:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a2 = d7
	ak = ec
	al = d8
	am = d9
	bY = ea
	bZ = eb
	goto a3
u:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = cf
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = a5
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	cg = 0
	goto t
a4:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	a3 = ej
	goto a5
a6:
	el = m.G0
	a4 = el - 16
	m.G0 = a4
	b0 = 12
	em = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	en = *(*int32)(unsafe.Add(a, uint32(em+b0)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+328)))
	an = eo
	ao = a4
	a5 = a4 + b0
	goto a7
a8:
	b2 = 1
	m.StepsLeft = b - 1
	eq = Fn5646(m, an, ak, al, b2, am, a5)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == b2 {
		cc = an
		cd = al
		ce = am
		cf = 0
		goto u
	}
	I = eq
	goto a9
ba:
	b7 = al
	b8 = am
	b9 = ak
	goto bc
k:
	aq = int32(uint32(b3-12) >> 2)
	a6 = 127
	eu = base.B2i32(uint32(aq) < uint32(a6))
	if uint32(aq) < uint32(a6) {
		goto bi
	}
	b4 = a6
bj:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b4<<19 | 1610612736
	b5 = eu
	b6 = aq
	goto bb
bi:
	b4 = aq
	goto bj
bd:
	ca = es
	goto be
bf:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(a3 == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = b - 1
	Fn5647(m, I)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ex = m.G1
	if ex == cb {
		cc = I
		cd = b7
		ce = b8
		cf = cb
		goto u
	}
	goto bl
bh:
	m.G0 = ao + 16
	cg = I
	goto t
Q:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = z
	goto R
S:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 3) != 0 {
		goto bm
	}
bn:
	goto T
bm:
	m.StepsLeft = b - 1
	Fn5653(m, u, z)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		i = c
		j = d
		k = F
		l = z
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 3
		goto a
	}
	goto bn
U:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = 3
	ar = base.B2i32(u == 0)
	goto V
W:
	if ar != 0 {
		as = ar
		goto j
	}
	ci = u & 3
	if ci != 0 {
		as = ci
		goto j
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	a7 = eP & 8
	if a7 != 0 {
		as = a7
		goto j
	}
	a8 = a7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10611(m, u)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = c
		j = d
		k = F
		l = a8
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 4
		goto a
	}
	goto Z
aa:
	cj = as
	goto ab
ad:
	m.StepsLeft = b - 1
	eU = m.T0[F].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = c
		j = d
		k = F
		l = at
		n = a9
		o = w
		p = g
		q = v
		r = e
		s = 5
		goto a
	}
	x = eU
	goto ae
af:
	if c == 0 {
		goto v
	}
	if v != 0 {
		goto v
	}
	P = c + 4
e:
	eX = *(*int32)(unsafe.Add(a, uint32(P)))
	cl = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cl
	au = eX
	av = cl
	A = P
	goto ag
v:
	switch c {
	case 0:
		P = 28510708
		goto e
	default:
	case 2:
		goto bo
	case 6:
		goto bp
	}
	if c&1 != 0 {
		goto bq
	}
	ck = 28512220
br:
	P = ck
	goto e
bp:
	P = 28510704
	goto e
bo:
	P = 28510700
	goto e
bq:
	ck = 28510636
	goto br
ah:
	ba = 0
	eZ = m.G1
	if eZ == 2 {
		goto bs
	}
	bb = av
	aw = au
	ax = 15
	ay = 20
	cm = ba
	cn = ba
bt:
	fa = m.G1
	if fa == 2 {
		goto bu
	}
	bc = ba
bv:
	fh = m.G1
	if fh == 0 {
		goto bw
	}
	az = bb
	aA = cm
	be = cn
bx:
	fm = m.G1
	cp = 0
	if base.B2i32(fm == cp)|base.B2i32(bc == cp) != 0 {
		goto by
	}
	J = az
bz:
	fp = m.G1
	fq = m.G1
	if fq != 0 {
		goto bA
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if J&3 != 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if aB&31 != 26 {
		goto l
	}
	if aB&127002 == 53274 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB & -131078
	ct = aB
	cu = cr
bB:
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	cv = ct
	cw = cu
	cx = base.B2i32(fs&64 == 0)
bC:
	if cx != 0 {
		goto bD
	}
	cy = 1
bE:
	if cy != 0 {
		goto bF
	}
bG:
	fv = m.G1
	if fv == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fF = m.G1
	if fF == 1 {
		i = au
		j = d
		k = av
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 6
		goto a
	}
	t = cE
	goto ai
bs:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bb = e4
	aw = e9
	ax = e5
	ay = e6
	cm = e7
	cn = e8
	goto bt
x:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cD
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cA
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = be
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	cE = 0
	goto w
bu:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bc = fg
	goto bv
bw:
	fi = m.G0
	bd = fi - 16
	m.G0 = bd
	co = 12
	fj = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+co)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+328)))
	az = fl
	aA = bd
	be = bd + co
	goto bx
by:
	cq = 1
	m.StepsLeft = b - 1
	fn = Fn5646(m, az, aw, ax, cq, ay, be)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cq {
		cA = az
		cB = ax
		cC = ay
		cD = 0
		goto x
	}
	J = fn
	goto bz
bA:
	cv = ax
	cw = ay
	cx = aw
	goto bC
l:
	aC = int32(uint32(cr-12) >> 2)
	bf = 127
	fr = base.B2i32(uint32(aC) < uint32(bf))
	if uint32(aC) < uint32(bf) {
		goto bI
	}
	cs = bf
bJ:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cs<<19 | 1610612736
	ct = fr
	cu = aC
	goto bB
bI:
	cs = aC
	goto bJ
bD:
	cy = fp
	goto bE
bF:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bc == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn5647(m, J)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fu = m.G1
	if fu == cz {
		cA = J
		cB = cv
		cC = cw
		cD = cz
		goto x
	}
	goto bL
bH:
	m.G0 = aA + 16
	cE = J
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = x
	aD = base.B2i32(x == 0)
	goto ak
al:
	if aD != 0 {
		bi = aD
		goto q
	}
	bg = x & 3
	if bg != 0 {
		bi = bg
		goto q
	}
	bh = bg
	goto am
an:
	m.StepsLeft = b - 1
	Fn5653(m, t, x)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = t
		j = d
		k = bh
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 7
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 3
	G = base.B2i32(t == 0)
	goto aq
ar:
	if G != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if fM&8 != 0 {
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn10611(m, t)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 8
		goto a
	}
	goto c
au:
	m.StepsLeft = b - 1
	fQ = Fn8678(m, t, e)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 9
		goto a
	}
	h = fQ
	goto av
aw:
	if h == 0 {
		K = h
		goto b
	}
	if h&3 != 0 {
		K = h
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if fT&31 != 15 {
		K = h
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	fV = Fn7509(m, d, 3)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		i = h
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 10
		goto a
	}
	bj = fV
	goto az
aA:
	if 0 <= bj {
		K = h
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = base.B2i32(cF&1 == 0)
	B = cF
	goto aB
aC:
	if bk == 0 {
		goto bM
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	bl = fZ & 32
	if bl != 0 {
		aS = h
		bB = bl
		goto r
	}
	cH = bl
bN:
	bm = cH
	goto aD
bM:
	cG = base.B2i32(B < 0)
	if B < 0 {
		cH = cG
		goto bN
	}
	aS = h
	bB = cG
	goto r
aE:
	cI = 0
	f1 = m.G1
	if f1 == 2 {
		goto bO
	}
	Z = B
	cK = cI
bP:
	f8 = m.G1
	if f8 == 2 {
		goto bQ
	}
	bn = cI
bR:
	gf = m.G1
	if gf != 0 {
		goto bS
	}
	aE = base.B2i32(Z&1 == 0)
bT:
	gg = m.G1
	if gg == 0 {
		goto bU
	}
	bo = Z
	aF = aE
bV:
	gh = m.G1
	cQ = 0
	if base.B2i32(gh == cQ)|base.B2i32(bn == cQ) != 0 {
		goto bW
	}
	bp = bo
bX:
	gk = m.G1
	if gk == 0 {
		goto bY
	}
	aG = bp
	cR = aF
bZ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bn == 1) != 0 {
		goto b0
	}
	cT = aG
b1:
	gp = m.G1
	if gp == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gz = m.G1
	if gz == 1 {
		i = h
		j = bm
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 11
		goto a
	}
	aa = aH
	goto aF
bO:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Z = f6
	cK = f7
	goto bP
y:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cW
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cU
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 8
	aH = 0
	goto f
bQ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bn = ge
	goto bR
bS:
	aE = cK
	goto bT
bU:
	if aE != 0 {
		aG = Z
		cR = aE
		goto bZ
	}
	cL = 0
	cM = Z >> 1
	cN = cL - cM
	cO = base.B2i32(cM == -1073741824)
	if cO != cL {
		bo = cO
		aF = cN
		goto bV
	}
	cP = 1
	aH = cN<<(uint(cP)%32) | cP
	goto f
bW:
	m.StepsLeft = b - 1
	gi = Fn4242(m, aF)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cU = bo
		cV = aF
		cW = 0
		goto y
	}
	bp = gi
	goto bX
bY:
	aH = bp
	goto f
b0:
	m.StepsLeft = b - 1
	gm = Fn4293(m, aG)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gn = m.G1
	if gn == cS {
		cU = aG
		cV = cR
		cW = cS
		goto y
	}
	cT = gm
	goto b1
b2:
	aH = cT
	goto f
aG:
	gB = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aI = gB
	goto aH
aI:
	cY = 0
	gD = m.G1
	if gD == 2 {
		goto b3
	}
	S = aa
	ab = aI
	cZ = cY
b4:
	gL = m.G1
	if gL == 2 {
		goto b5
	}
	aJ = cY
b6:
	gS = m.G1
	c0 = 1
	gT = m.G1
	if gT != 0 {
		goto b7
	}
	aK = base.B2i32(S&c0 == 0)
b8:
	if aK != 0 {
		goto b9
	}
	c1 = c0
ca:
	if c1 != 0 {
		goto cb
	}
	C = S
cc:
	gY = m.G1
	if gY != 0 {
		goto cd
	}
	aL = base.B2i32(C == 0)
ce:
	gZ = m.G1
	if gZ == 0 {
		goto cf
	}
cg:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aJ == 1) != 0 {
		goto ch
	}
	bs = C
ci:
	g4 = m.G1
	if g4 == 0 {
		goto cj
	}
	T = bs
m:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aJ == 2) != 0 {
		goto ck
	}
	c4 = T
cl:
	g8 = m.G1
	if g8 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hi = m.G1
	if hi == 1 {
		i = aI
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 12
		goto a
	}
	aN = aM
	goto aJ
b3:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bq)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	S = gI
	ab = gK
	cZ = gJ
	goto b4
n:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bv
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bu
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	aM = 0
	goto g
b5:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aJ = gR
	goto b6
b7:
	aK = cZ
	goto b8
b9:
	c1 = gS
	goto ca
cb:
	gU = m.G1
	c2 = 0
	if base.B2i32(gU == c2)|base.B2i32(aJ == c2) != 0 {
		goto cn
	}
	br = S
co:
	gX = m.G1
	if gX == 0 {
		goto cp
	}
	C = br
	goto cc
cn:
	m.StepsLeft = b - 1
	gV = Fn7465(m, S, ab, 3697)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bt = S
		bu = aK
		bv = 0
		goto n
	}
	br = gV
	goto co
cp:
	aM = br
	goto g
cd:
	aL = aK
	goto ce
cf:
	if aL != 0 {
		T = C
		goto m
	}
	if C&2 != 0 {
		T = C
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if g0&31 != 10 {
		T = C
		goto m
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	g2 = Fn4307(m, C, ab)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	g3 = m.G1
	if g3 == c3 {
		bt = C
		bu = aL
		bv = c3
		goto n
	}
	bs = g2
	goto ci
cj:
	aM = bs
	goto g
ck:
	m.StepsLeft = b - 1
	g6 = Fn7498(m, T, ab)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		bt = T
		bu = aL
		bv = 2
		goto n
	}
	c4 = g6
	goto cl
cm:
	aM = c4
	goto g
aK:
	c5 = 0
	hk = m.G1
	if hk == 2 {
		goto cq
	}
	ac = aN
	c7 = c5
cr:
	hr = m.G1
	if hr == 2 {
		goto cs
	}
	bx = c5
ct:
	hy = m.G1
	if hy != 0 {
		goto cu
	}
	aO = base.B2i32(ac&1 == 0)
cv:
	hz = m.G1
	if hz == 0 {
		goto cw
	}
	by = ac
	aP = aO
cx:
	hA = m.G1
	dd = 0
	if base.B2i32(hA == dd)|base.B2i32(bx == dd) != 0 {
		goto cy
	}
	bz = by
cz:
	hD = m.G1
	if hD == 0 {
		goto cA
	}
	aQ = bz
	de = aP
cB:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(bx == 1) != 0 {
		goto cC
	}
	dg = aQ
cD:
	hH = m.G1
	if hH == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hR = m.G1
	if hR == 1 {
		i = aN
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 13
		goto a
	}
	bA = aR
	goto aL
cq:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(c6)))
	hq = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	ac = hp
	c7 = hq
	goto cr
z:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dj
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dh
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = di
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 8
	aR = 0
	goto h
cs:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bx = hx
	goto ct
cu:
	aO = c7
	goto cv
cw:
	if aO != 0 {
		aQ = ac
		de = aO
		goto cB
	}
	c8 = 0
	c9 = ac >> 1
	da = c8 - c9
	db = base.B2i32(c9 == -1073741824)
	if db != c8 {
		by = db
		aP = da
		goto cx
	}
	dc = 1
	aR = da<<(uint(dc)%32) | dc
	goto h
cy:
	m.StepsLeft = b - 1
	hB = Fn4242(m, aP)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		dh = by
		di = aP
		dj = 0
		goto z
	}
	bz = hB
	goto cz
cA:
	aR = bz
	goto h
cC:
	m.StepsLeft = b - 1
	hF = Fn4293(m, aQ)
	a = m.M
	b = m.StepsLeft
	df = 1
	hG = m.G1
	if hG == df {
		dh = aQ
		di = de
		dj = df
		goto z
	}
	dg = hF
	goto cD
cE:
	aR = dg
	goto h
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	aT = hU
	goto aN
aO:
	dl = 0
	hW = m.G1
	if hW == 2 {
		goto cF
	}
	U = B
	ad = aT
	dm = dl
cG:
	h4 = m.G1
	if h4 == 2 {
		goto cH
	}
	aU = dl
cI:
	ib = m.G1
	dn = 1
	ic = m.G1
	if ic != 0 {
		goto cJ
	}
	aV = base.B2i32(U&dn == 0)
cK:
	if aV != 0 {
		goto cL
	}
	do = dn
cM:
	if do != 0 {
		goto cN
	}
	D = U
cO:
	ii = m.G1
	if ii != 0 {
		goto cP
	}
	aW = base.B2i32(D == 0)
cQ:
	ij = m.G1
	if ij == 0 {
		goto cR
	}
cS:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aU == 1) != 0 {
		goto cT
	}
	bE = D
cU:
	io = m.G1
	if io == 0 {
		goto cV
	}
	V = bE
o:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aU == 2) != 0 {
		goto cW
	}
	dr = V
cX:
	is = m.G1
	if is == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iC = m.G1
	if iC == 1 {
		i = aT
		j = bB
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 14
		goto a
	}
	ds = aX
	goto aP
cF:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 12
	h0 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	U = h1
	ad = h3
	dm = h2
	goto cG
p:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bH
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	aX = 0
	goto i
cH:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	aU = ia
	goto cI
cJ:
	aV = dm
	goto cK
cL:
	do = ib
	goto cM
cN:
	id = m.G1
	dp = 0
	if base.B2i32(id == dp)|base.B2i32(aU == dp) != 0 {
		goto cZ
	}
	bD = U
c0:
	ih = m.G1
	if ih == 0 {
		goto c1
	}
	D = bD
	goto cO
cZ:
	m.StepsLeft = b - 1
	ie = Fn7465(m, U, ad, 3697)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bF = U
		bG = aV
		bH = 0
		goto p
	}
	bD = ie
	goto c0
c1:
	aX = bD
	goto i
cP:
	aW = aV
	goto cQ
cR:
	if aW != 0 {
		V = D
		goto o
	}
	if D&2 != 0 {
		V = D
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(D)))
	if ik&31 != 10 {
		V = D
		goto o
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	im = Fn4307(m, D, ad)
	a = m.M
	b = m.StepsLeft
	dq = 1
	in = m.G1
	if in == dq {
		bF = D
		bG = aW
		bH = dq
		goto p
	}
	bE = im
	goto cU
cV:
	aX = bE
	goto i
cW:
	m.StepsLeft = b - 1
	iq = Fn7498(m, V, ad)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bF = V
		bG = aW
		bH = 2
		goto p
	}
	dr = iq
	goto cX
cY:
	aX = dr
	goto i
aQ:
	m.G0 = W + 16
	m.StepsLeft = b
	return K
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cp, cq, cr, cs, ct, h, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, l, e, d, n, a6, a7, a8, a9, q, r, cE, cF, cG, cH, cI int32
	var cJ, cK, o, cL, cM, ba, bb, cN, i, p, f, g, cO, G, bc, bd int32
	var aB, aC, aD, cP, cQ, S, T, cR, be, cS, cT, U, cU, C, aE, V int32
	var bf, bg, W, E, bh, aF, bi, bj, bk, bl, bm, bn, cV, X, H, bo int32
	var bp, aG, aH, cW, cX, Y, Z, cY, cZ, bq, c0, aa, c1, br, aI, bs int32
	var I, aJ, ab, c2, J, c3, c4, ac, ad, ae, c5, c6, c7, F, c8, aK int32
	var c9, aL, bt, bu, bv, bw, da, bx, by, aM, bz, bA, db, bB, dc, af int32
	var bC, bD, bE, bF, bG, dd, bH, bI, bJ, bK, bL, ag, bM, bN, bO, ah int32
	var ai, K, bP, bQ, L, bR, de, aN, bS, df, aj, ak, N, dg, bT, dh int32
	var di, dj, bU, dk, dl, dm, bV, bW, aO, al, O, dn, aP, am, bX, bY int32
	var bZ, b0, do, D, an, b1, b2, aQ, ao, aR, aS, dp, b3, dq, dr, ap int32
	var aq, ds, dt, du, ar, dv, aT, aU, b4, dw, b5, b6, as, at, b7, au int32
	var aV, av, aW, aX, dx, dy, b8, dz, aw, aY, dA, dB, dC, aZ, dD, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, dE, j, P, ch, ci, a0, Q, a1, a2 int32
	var dF, cj, ax, R, dG, ck, dH, dI, dJ, ay, dK, dL, dM, az, dN, dO int32
	var cl, cm, dP, cn, a3, dQ, dR, a4, dS, dT, dU, a5, dV, aA, dW, co int32
	var c, dX, s, t, u, v, w, x, y, z, A, dY, dZ, d0, d1, d2 int32
	var d3, k, d4, d5, d6 int32
	B = 0
	cp = m.G1
	if cp == 2 {
		goto d
	}
	l = l0
	e = l1
	d = l2
	n = l3
	a6 = B
	a7 = B
	a8 = B
	a9 = B
	q = B
	r = B
e:
	cE = m.G1
	if cE == 2 {
		goto f
	}
	o = B
g:
	cL = m.G1
	if cL == 0 {
		goto h
	}
	i = a6
	p = a7
	f = a8
	g = a9
i:
	cO = m.G1
	if cO == 0 {
		goto j
	}
k:
	G = l
	bc = n
	bd = i
	aB = p
	aC = q
	aD = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto m
	}
	S = bc
	T = bd
n:
	cR = m.G1
	be = 0
	if base.B2i32(cR == be)|base.B2i32(o == be) != 0 {
		goto o
	}
	U = T
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	bi = G
	bj = S
	bk = U
	bl = aB
	bm = aC
	bn = aD
r:
	cV = m.G1
	if cV == 0 {
		goto s
	}
	X = bi
	H = bj
	bo = bk
	bp = bl
	aG = bm
	aH = bn
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	Y = bo
	Z = bp
v:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	aa = Y
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	br = Z
z:
	aI = X
	bs = aa
	I = br
	aJ = aG
	ab = aH
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	ac = aI
	ad = bs
	ae = aJ
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	F = ad
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	bu = I
	bv = ae
	bw = ab
G:
	da = m.G1
	if da == 0 {
		c = F
		goto a
	}
	bx = ac
	by = F
	aM = bu
	bz = bv
	bA = bw
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	af = bx
	bC = H
	bD = by
	bE = aM
	bF = bz
	bG = bA
J:
	dd = m.G1
	if dd == 0 {
		goto K
	}
	bL = af
	ag = e
	bM = bC
	bN = bD
	bO = f
	ah = bF
L:
	ai = bL
	K = bM
	bP = bN
	bQ = bE
	L = bO
	bR = bG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto N
	}
	aj = bP
	ak = bQ
	N = bR
O:
	dg = m.G1
	if N != 0 {
		goto P
	}
	bT = 1
Q:
	if bT != 0 {
		goto R
	}
	aO = ai
	al = ak
	O = L
S:
	dn = m.G1
	if dn == 0 {
		goto T
	}
	bY = aO
	bZ = K
	b0 = aj
U:
	do = m.G1
	if do == 0 {
		goto V
	}
	D = bY
	an = ag
	b1 = bZ
	b2 = b0
	aQ = al
	ao = O
	aR = ah
	aS = N
W:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	ap = b1
	aq = b2
Y:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ar = aq
aa:
	dv = m.G1
	if dv == 0 {
		goto ab
	}
	as = D
	at = an
	b7 = ap
	au = ar
	aV = aQ
	av = ao
	aW = aR
	aX = aS
ac:
	dx = m.G1
	if dx == 0 {
		goto ad
	}
	aw = as
	aY = b7
ae:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	aZ = au
ag:
	dD = m.G1
	if dD == 0 {
		c = aZ
		goto a
	}
	b9 = aw
	ca = at
	cb = aY
	cc = aZ
	cd = aV
	ce = av
	cf = aW
	cg = aX
ah:
	dE = m.G1
	if dE == 0 {
		goto ai
	}
	j = b9
	P = ca
	ch = cb
	ci = cc
	a0 = cd
	Q = ce
	a1 = cf
	a2 = cg
aj:
	dF = m.G1
	if dF == 0 {
		goto ak
	}
	ax = ch
	R = ci
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	ay = ax
an:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 6) != 0 {
		goto ao
	}
	az = R
ap:
	dN = m.G1
	if dN == 0 {
		goto aq
	}
	cn = ay
	a3 = az
ar:
	dQ = m.G1
	if dQ == 0 {
		goto as
	}
	a4 = j
at:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(o == 7) != 0 {
		goto au
	}
	a5 = a3
av:
	dV = m.G1
	if dV == 0 {
		c = a5
		goto a
	}
	aA = a5
c:
	dW = m.G1
	if dW != 0 {
		goto aw
	}
	co = -1
ax:
	c = co
a:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 40
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cu
	e = cD
	d = cv
	n = cw
	a6 = cx
	a7 = cy
	a8 = cz
	a9 = cA
	q = cB
	r = cC
	goto e
b:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = A
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = z
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 40
	m.StepsLeft = b
	return 0
f:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	o = cK
	goto g
h:
	cM = m.G0
	ba = cM - 16
	m.G0 = ba
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	i = bb
	p = cN
	f = n + 1
	g = ba
	goto i
j:
	switch p {
	case 0:
		af = l
		bC = n
		bD = i
		bE = p
		bF = q
		bG = r
		goto J
	case 1, 2, 3:
		b9 = l
		ca = e
		cb = n
		cc = i
		cd = p
		ce = f
		cf = q
		cg = r
		goto ah
	default:
		aA = i
		goto c
	case 5:
		D = l
		an = e
		b1 = n
		b2 = i
		aQ = p
		ao = f
		aR = q
		aS = r
		goto W
	case 6:
		j = l
		P = e
		ch = n
		ci = i
		a0 = p
		Q = f
		a1 = q
		a2 = r
		goto aj
	case 7:
		c = i
		goto a
	case 8:
	case 9:
		X = l
		H = n
		bo = i
		bp = p
		aG = q
		aH = r
		goto t
	case 10:
		as = l
		at = e
		b7 = n
		au = i
		aV = p
		av = f
		aW = q
		aX = r
		goto ac
	}
	goto k
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	S = cQ
	T = g + 12
	goto n
o:
	m.StepsLeft = b - 1
	cS = Fn8947(m, S, e, T, f)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		s = G
		t = e
		u = S
		v = T
		w = aB
		x = f
		y = aC
		z = aD
		A = 0
		goto b
	}
	U = cS
	goto p
q:
	if U != 0 {
		c = U
		goto a
	}
	C = -1
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == C {
		goto az
	}
	bf = aE + V
aA:
	bg = base.B2i32(V == -1)
	if V == -1 {
		goto aB
	}
	W = bf
aC:
	if uint32(aE^-1) < uint32(V) {
		goto aD
	}
	E = W
aE:
	bh = base.B2i32(E < 0)
	if E < 0 {
		c = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aF != 0 {
		G = aF
		bc = E
		bd = C
		aB = bh
		aC = W
		aD = bg
		goto l
	}
	bi = aF
	bj = E
	bk = C
	bl = bh
	bm = W
	bn = bg
	goto r
az:
	bf = C
	goto aA
aB:
	W = C
	goto aC
aD:
	E = C
	goto aE
s:
	c = 0
	goto a
u:
	cX = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = cX
	Z = g + 12
	goto v
w:
	m.StepsLeft = b - 1
	cZ = Fn8947(m, Y, e, Z, f)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c0 = m.G1
	if c0 == bq {
		s = X
		t = e
		u = H
		v = Y
		w = Z
		x = f
		y = aG
		z = aH
		A = bq
		goto b
	}
	aa = cZ
	goto x
y:
	if aa != 0 {
		c = aa
		goto a
	}
	br = 0
	goto z
B:
	J = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	c3 = base.B2i32(J == 0)
	if J == 0 {
		bx = J
		by = c3
		aM = I
		bz = aJ
		bA = ab
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ac = J
	ad = c4
	ae = g + 8
	goto C
D:
	m.StepsLeft = b - 1
	c6 = Fn8947(m, ad, e, ae, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		s = ac
		t = e
		u = H
		v = ad
		w = I
		x = f
		y = ae
		z = ab
		A = 2
		goto b
	}
	F = c6
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aK != c9 {
		goto aF
	}
	aL = I
aG:
	bt = base.B2i32(F == 0)
	if F == 0 {
		aI = ac
		bs = F
		I = aL
		aJ = bt
		ab = aK
		goto A
	}
	bu = aL
	bv = bt
	bw = aK
	goto G
aF:
	aL = 1
	goto aG
I:
	if aM == 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(d))) = dc
		c = 0
		goto a
	}
	if H != 0 {
		goto aH
	}
	bB = -2
aI:
	c = bB
	goto a
aH:
	bB = -1
	goto aI
K:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(af+4)))
	bJ = af + 8
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(bK) <= uint32(bI) {
		c = bH
		goto a
	}
	bL = 0
	ag = e + 60
	bM = bI
	bN = bH
	bO = bK
	ah = bJ
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	df = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aj = aN
	ak = bS
	N = base.B2i32(bS == df)
	goto O
P:
	bT = dg
	goto Q
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(o == 3) != 0 {
		goto aJ
	}
	bU = ak
aK:
	dk = m.G1
	if dk != 0 {
		goto aL
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = dl
	bW = dm
aM:
	aO = bW
	al = bU
	O = bV
	goto S
aJ:
	m.StepsLeft = b - 1
	di = Fn8958(m, K, L, aj)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		s = ai
		t = ag
		u = K
		v = aj
		w = ak
		x = L
		y = ah
		z = N
		A = 3
		goto b
	}
	bU = di
	goto aK
aL:
	bV = L
	bW = ai
	goto aM
T:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	am = K + al
	bX = base.B2i32(uint32(am) < uint32(O))
	if uint32(am) < uint32(O) {
		ai = aP
		K = am
		bP = bX
		bQ = al
		L = O
		bR = N
		goto M
	}
	bY = aP
	bZ = am
	b0 = bX
	goto U
V:
	c = 0
	goto a
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b3 != dq {
		aA = b3
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ap = dr
	aq = g + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	dt = Fn8947(m, ap, an, aq, ao)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		s = D
		t = an
		u = ap
		v = aq
		w = aQ
		x = ao
		y = aR
		z = aS
		A = 4
		goto b
	}
	ar = dt
	goto aa
ab:
	if ar != 0 {
		c = ar
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if aT != 0 {
		goto aN
	}
	b6 = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	c = 0
	goto a
aN:
	aU = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dw = base.I32_div_u_s(aU, aT)
	if uint32(dw) <= uint32(b4) {
		c = aU
		goto a
	}
	b5 = aT * b4
	if b5 < 0 {
		c = aU
		goto a
	}
	b6 = b5
	goto aO
ad:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(as+4))))
	b8 = dy & 128
	if b8 != 0 {
		aA = au
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as+20)))
	aw = dz
	aY = b8
	goto ae
af:
	m.StepsLeft = b - 1
	dB = Fn8947(m, aw, at, d, av)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		s = aw
		t = at
		u = aY
		v = au
		w = aV
		x = av
		y = aW
		z = aX
		A = 5
		goto b
	}
	aZ = dB
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = 0
	goto a
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if base.I32_popcnt(cj) == 1 {
		ax = base.I32_ctz(cj)
		R = 0
		goto al
	}
	c = 0
	goto a
am:
	switch ax {
	case 0:
	case 1, 2, 3:
		cn = ax
		a3 = R
		goto ar
	default:
		c = R
		goto a
	}
	ck = 4
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j+ck))))
	if dH&ck == 0 {
		dJ = *(*int32)(unsafe.Add(a, uint32(j+24)))
		ay = dJ
		goto an
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	c = 0
	goto a
ao:
	m.StepsLeft = b - 1
	dL = Fn8947(m, ay, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = j
		t = P
		u = ay
		v = R
		w = a0
		x = Q
		y = a1
		z = a2
		A = 6
		goto b
	}
	az = dL
	goto ap
aq:
	if az != 0 {
		c = az
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j+36))) = dO
	cl = 4
	cm = j + cl
	dP = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dP | cl
	c = 0
	goto a
as:
	dR = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a4 = dR
	goto at
au:
	m.StepsLeft = b - 1
	dT = Fn8947(m, a4, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		s = a4
		t = P
		u = cn
		v = a3
		w = a0
		x = Q
		y = a1
		z = a2
		A = 7
		goto b
	}
	a5 = dT
	goto av
aw:
	co = aA
	goto ax
ay:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
}
func Fn9259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d0, d1, d2, d3, d4, B, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, C, g, c, cr, h, O, af, i, z, j, k, eg, eh, ei int32
	var ej, ek, el, em, d, en, aL, eo, cs, aM, aN, aO, ep, ct, eq, cu int32
	var er, es, et, cv, ag, eu, D, ev, K, ew, ex, E, ey, ez, cw, cx int32
	var eA, eB, cy, bg, cz, eC, eD, eE, aP, A, F, eF, cA, cB, aQ, aR int32
	var bh, eG, ah, cC, bi, bj, bk, eH, cD, eI, eJ, cE, cF, eK, cG, cH int32
	var eL, bl, cI, cJ, cK, G, P, Q, R, H, L, bm, cL, eM, aS, eN int32
	var eO, cM, eP, ai, aT, eQ, cN, eR, eS, eT, cO, e, eU, eV, aU, eW int32
	var cP, aj, aV, eX, cQ, bn, eY, cR, bo, cS, eZ, e0, cT, e1, bp, bq int32
	var e2, cU, e3, e4, e5, e6, e7, e8, e9, f, fa, fb, fc, fd, fe, ff int32
	var fg, br, fh, cV, aW, fi, fj, cW, cX, bs, ak, cY, fk, cZ, bt, c0 int32
	var fl, c1, fm, fn, fo, c2, fp, fq, bu, fr, Z, fs, ft, c3, fu, c4 int32
	var fv, c5, c6, fw, fx, fy, fz, fA, c7, fB, fC, fD, fE, fF, bv, fG int32
	var c8, l, aa, fH, fI, fJ, aX, fK, fL, bw, bx, fM, fN, al, fO, by int32
	var bz, bA, bB, bC, bD, bE, bF, fP, fQ, fR, aY, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, fS, c9, fT, fU, fV, fW, fX, bP, fY, fZ, f0, aZ int32
	var bQ, bR, f1, f2, f3, f4, f5, f6, f7, bS, f8, da, f9, ga, bT, gb int32
	var db, gc, gd, dc, dd, ge, gf, gg, gh, gi, gj, bU, gk, gl, gm, gn int32
	var gp, de, bV, bW, bX, bY, bZ, b0, b1, b2, b3, gq, gr, a0, gs, gt int32
	var gu, am, an, ao, ap, aq, ar, as, at, au, av, gv, gw, gx, a1, S int32
	var aw, T, I, U, V, W, X, Y, gy, gz, a2, gA, b4, gB, gC, gD int32
	var gE, gF, a3, gG, gH, gI, gJ, b5, a4, df, dg, gK, gL, gM, gN, gO int32
	var gP, gQ, dh, gR, gS, b6, di, b7, b8, gT, dj, dk, gU, gV, dl, gW int32
	var gX, gY, gZ, g0, g1, g2, a5, g3, g4, g5, dm, g6, b9, g7, ax, g8 int32
	var g9, a6, ha, ca, hb, hc, hd, he, hf, a7, hg, hh, hi, hj, cb, a8 int32
	var dn, do, hk, hl, hm, hn, ho, hp, hq, dp, hr, hs, cc, dq, cd, ce int32
	var ht, dr, ds, hu, hv, dt, hw, hx, hy, hz, hA, hB, hC, a9, hD, hE int32
	var hF, du, hG, ba, hH, dv, dw, dx, bb, hI, hJ, dy, cf, dz, hK, hL int32
	var dA, bc, hM, bd, hN, hO, hP, hQ, hR, ac, hS, hT, hU, hV, hW, hX int32
	var cg, be, ch, ay, ci, dB, hY, hZ, h0, h1, h2, h3, h4, cj, h5, h6 int32
	var ab, ck, bf, cl, az, h7, dC, cm, h8, dD, dE, h9, ia, cn, ib, dF int32
	var co, cp, ic, id, dG, ie, dH, ig, dI, dJ, dK, dL, ih, ii, ij, ik int32
	var il, im, ad, in, io, ip, dM, iq, dN, aA, aB, ae, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, ir, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, is, it, cq, iu, iv, iw, n, o, p, q, r, s, t, u int32
	var v, w, x, y, ix, iy, iz, iA, iB, iC, J, iD, iE, iF int32
	N = 0
	d0 = m.G1
	if d0 == 2 {
		goto t
	}
	C = l0
	g = l1
	c = l2
	cr = N
	h = N
	O = N
	af = N
	i = N
	z = N
	j = N
	k = N
u:
	eg = m.G1
	if eg == 2 {
		goto v
	}
	d = N
w:
	en = m.G1
	if en != 0 {
		goto x
	}
	aL = base.B2i32(c == 0)
y:
	eo = m.G1
	if eo == 0 {
		goto z
	}
	aN = aL
	aO = af
A:
	ep = m.G1
	if aO != 0 {
		goto B
	}
	ct = 1
C:
	if ct != 0 {
		goto D
	}
	ag = aN
E:
	eu = m.G1
	if eu != 0 {
		goto F
	}
	D = ag & 8192
G:
	ev = m.G1
	if ev == 0 {
		goto H
	}
	K = ag
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	aP = C
	A = O
	F = z
K:
	eF = m.G1
	if eF == 0 {
		goto L
	}
	aQ = aP
	aR = g
	bh = K
M:
	eG = m.G1
	if eG == 0 {
		goto N
	}
	bj = bh
	bk = D
O:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
Q:
	eJ = m.G1
	if eJ == 0 {
		goto R
	}
	cE = bj
	cF = bk
S:
	eK = m.G1
	if eK == 0 {
		goto T
	}
	cJ = aQ
	cK = aR
	G = cF
	P = i
	Q = j
	R = k
U:
	H = cJ
	L = cK
	bm = cE
	cL = h
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = m.G1
	if eM == 0 {
		goto W
	}
	ai = bm
	aT = cL
X:
	eQ = m.G1
	if aT != 0 {
		goto Y
	}
	cN = 1
Z:
	if cN != 0 {
		goto aa
	}
	e = ai
ab:
	eU = m.G1
	if eU == 0 {
		goto ac
	}
	aU = aT
ad:
	eW = m.G1
	if eW == 0 {
		goto ae
	}
	bq = aU
af:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 3) != 0 {
		goto ag
	}
	c8 = e
ah:
	l = c8
	aa = bq
b:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 4) != 0 {
		goto ai
	}
	aX = aa
aj:
	fK = m.G1
	if fK == 0 {
		goto ak
	}
	bx = aX
al:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 5) != 0 {
		goto am
	}
an:
	al = bx
g:
	fO = m.G1
	if fO == 0 {
		goto ao
	}
	by = H
	bz = L
	bA = l
	bB = al
	bC = G
	bD = P
	bE = Q
	bF = R
ap:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 6) != 0 {
		goto aq
	}
ar:
	fR = m.G1
	if fR == 0 {
		goto as
	}
	aY = by
	bG = bz
	bH = bA
	bI = bB
	bJ = A
	bK = bC
	bL = bD
	bM = F
	bN = bE
	bO = bF
at:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	gp = m.G1
	if gp == 0 {
		goto aw
	}
	de = aY
	bV = bG
	bW = bH
	bX = bI
	bY = bJ
	bZ = bK
	b0 = bL
	b1 = bM
	b2 = bN
	b3 = bO
ax:
	gq = m.G1
	if gq == 0 {
		goto ay
	}
	a0 = de
az:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
aB:
	gu = m.G1
	if gu == 0 {
		goto aC
	}
	am = a0
	an = bV
	ao = bW
	ap = bX
	aq = bY
	ar = bZ
	as = b0
	at = b1
	au = b2
	av = b3
h:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
aE:
	gx = m.G1
	if gx == 0 {
		goto aF
	}
	a1 = am
	S = an
	aw = ao
	T = ap
	I = aq
	U = ar
	V = as
	W = at
	X = au
	Y = av
i:
	gy = m.G1
	if gy == 0 {
		goto aG
	}
	a2 = a1
aH:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	b9 = a2
aJ:
	g7 = m.G1
	if g7 != 0 {
		goto aK
	}
	ax = base.B2i32(b9 == 0)
aL:
	g8 = m.G1
	if g8 == 0 {
		goto aM
	}
	a6 = aw
aN:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 11) != 0 {
		goto aO
	}
	ba = ax
aP:
	hH = m.G1
	if hH == 0 {
		goto aQ
	}
	dw = ba
aR:
	dx = dw
	bb = a6
aS:
	hI = m.G1
	if hI == 0 {
		goto aT
	}
	bc = dx
aU:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 12) != 0 {
		goto aV
	}
	dN = bc
aW:
	aA = dN
	aB = S
	ae = c
	aC = bb
	aD = T
	aE = d
	aF = I
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = Y
c:
	ir = m.G1
	if ir == 0 {
		goto aX
	}
	dO = aA
	dP = aB
	dQ = ae
	dR = aC
	dS = aD
	dT = aE
	dU = aF
	dV = aG
	dW = aH
	dX = aI
	dY = aJ
	dZ = aK
aY:
	is = m.G1
	if is == 0 {
		goto aZ
	}
	cq = dO
a0:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(dT == 13) != 0 {
		goto a1
	}
a2:
	iw = m.G1
	if iw == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 44
	d4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	d6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(B)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = d5
	g = ef
	c = d6
	cr = d7
	h = d8
	O = d9
	af = ea
	i = eb
	z = ec
	j = ed
	k = ee
	goto u
a:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = y
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = x
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 44
	m.StepsLeft = b
	return 0
v:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	d = em
	goto w
x:
	aL = cr
	goto y
z:
	if aL != 0 {
		am = C
		an = g
		ao = aL
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	cs = c & 3
	if cs != 0 {
		am = C
		an = g
		ao = cs
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&2048 != 0 {
		am = C
		an = g
		ao = aM
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	aN = aM
	aO = base.B2i32(aM&16415 != 16389)
	goto A
B:
	ct = ep
	goto C
D:
	eq = m.G1
	cu = 0
	if base.B2i32(eq == cu)|base.B2i32(d == cu) != 0 {
		goto a4
	}
a5:
	es = m.G1
	if es != 0 {
		goto a6
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = et
a7:
	ag = cv
	goto E
a4:
	m.StepsLeft = b - 1
	Fn9568(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		n = C
		o = g
		p = c
		q = aN
		r = h
		s = O
		t = aO
		u = i
		v = z
		w = j
		x = k
		y = 0
		goto a
	}
	goto a5
a6:
	cv = aN
	goto a7
F:
	D = aO
	goto G
H:
	if D != 0 {
		de = C
		bV = g
		bW = ag
		bX = h
		bY = O
		bZ = D
		b0 = i
		b1 = z
		b2 = j
		b3 = k
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag | 8192
	K = base.B2i32(2 <= uint32(C))
	goto I
J:
	if K != 0 {
		aY = C
		bG = g
		bH = K
		bI = h
		bJ = O
		bK = D
		bL = i
		bM = z
		bN = j
		bO = k
		goto at
	}
	ex = base.B2i32(C != 1)
	if C != 1 {
		aA = ex
		aB = g
		ae = c
		aC = K
		aD = h
		aE = d
		aF = O
		aG = D
		aH = i
		aI = z
		aJ = j
		aK = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	ey = base.B2i32(E == 2)
	if E == 2 {
		aA = ey
		aB = g
		ae = c
		aC = K
		aD = h
		aE = d
		aF = E
		aG = D
		aH = i
		aI = z
		aJ = j
		aK = k
		goto c
	}
	ez = base.B2i32(E == 0)
	if E == 0 {
		a1 = ez
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	cw = E & 3
	if cw != 0 {
		a1 = cw
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	eA = base.B2i32(cx&31 != 7)
	if cx&31 != 7 {
		a1 = eA
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	eB = m.G0
	cy = 16
	bg = eB - cy
	m.G0 = bg
	m.StepsLeft = b - 1
	cz = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cz
	eC = *(*int32)(unsafe.Add(a, uint32(cz+8)))
	m.StepsLeft = b - 1
	eD = Fn10832(m, eC)
	a = m.M
	b = m.StepsLeft
	m.G0 = bg + cy
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = base.B2i32(eE&31 != 12)
	A = E
	F = base.B2i32(eD != 0)
	goto K
L:
	if aP != 0 {
		by = aP
		bz = g
		bA = K
		bB = h
		bC = D
		bD = i
		bE = j
		bF = k
		goto ap
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cB = cA & -2
	aQ = cA
	aR = cB
	bh = cB
	goto M
N:
	ah = bh
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = base.B2i32(ah == 27866556)
	if ah == 27866556 {
		cE = ah
		cF = cC
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if bi != 0 {
		ah = bi
		goto a8
	}
	bj = bi
	bk = cC
	goto O
P:
	m.StepsLeft = b - 1
	Fn5123(m, aR, 27866556)
	a = m.M
	b = m.StepsLeft
	cD = 1
	eI = m.G1
	if eI == cD {
		n = aQ
		o = aR
		p = c
		q = bj
		r = h
		s = A
		t = bk
		u = i
		v = F
		w = j
		x = k
		y = cD
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cG = 20
	cH = c + cG
	if aQ&1 == 0 {
		goto a9
	}
	bl = cH
ba:
	cI = 0
	cJ = cI
	cK = cI
	G = A + 12
	P = bl
	Q = A + cG
	R = bl + 8
	goto U
a9:
	eL = *(*int32)(unsafe.Add(a, uint32(cH)))
	bl = eL
	goto ba
W:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if aS&8192 == 0 {
		goto bb
	}
	if uint32(int32(uint32(aS)>>15)&127) <= uint32(H) {
		aA = H
		aB = L
		ae = c
		aC = G
		aD = aS
		aE = d
		aF = A
		aG = G
		aH = P
		aI = F
		aJ = Q
		aK = R
		goto c
	}
	cM = G
bc:
	eP = *(*int32)(unsafe.Add(a, uint32(L+cM)))
	ai = eP
	aT = base.B2i32(F == 0)
	goto X
bb:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if eN <= H {
		aA = H
		aB = L
		ae = c
		aC = bm
		aD = aS
		aE = d
		aF = A
		aG = G
		aH = P
		aI = F
		aJ = Q
		aK = R
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	cM = eO
	goto bc
Y:
	cN = eQ
	goto Z
aa:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 2) != 0 {
		goto bd
	}
	cO = ai
be:
	e = cO
	goto ab
bd:
	m.StepsLeft = b - 1
	eS = Fn11084(m, ai)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		n = H
		o = L
		p = c
		q = ai
		r = aT
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 2
		goto a
	}
	cO = eS
	goto be
ac:
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	aU = base.B2i32(eV == 27866620)
	goto ad
ae:
	if aU != 0 {
		l = e
		aa = aU
		goto b
	}
	if e == 0 {
		goto m
	}
	if e&3 != 0 {
		goto m
	}
	aj = e + 4
d:
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aV == 0 {
		goto bf
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if eX&8220 != 0 {
		goto bg
	}
	cR = aV
bh:
	bo = cR
bi:
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	eZ = base.B2i32(bo != cS)
	if bo != cS {
		l = e
		aa = eZ
		goto b
	}
	e0 = base.B2i32(e == 0)
	if e == 0 {
		l = e
		aa = e0
		goto b
	}
	cT = e & 3
	if cT != 0 {
		l = e
		aa = cT
		goto b
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bp = e1 & 8
	if bp != 0 {
		l = e
		aa = bp
		goto b
	}
	bq = bp
	goto af
m:
	switch e {
	case 0:
		aj = 28510708
		goto d
	default:
	case 2:
		goto bj
	case 6:
		goto bk
	}
	if e&1 != 0 {
		goto bl
	}
	cP = 28512220
bm:
	aj = cP
	goto d
bk:
	aj = 28510704
	goto d
bj:
	aj = 28510700
	goto d
bl:
	cP = 28510636
	goto bm
bf:
	bo = 0
	goto bi
bg:
	cQ = aV
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(cQ+20)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if eY&8220 != 0 {
		cQ = bn
		goto bn
	}
	cR = bn
	goto bh
ag:
	cU = 0
	e3 = m.G1
	if e3 == 2 {
		goto bo
	}
	f = e
bp:
	fa = m.G1
	if fa == 2 {
		goto bq
	}
	br = cU
br:
	fh = m.G1
	if fh == 0 {
		goto bs
	}
	aW = cU
bt:
	fi = m.G1
	if fi == 0 {
		goto bu
	}
bv:
	fo = m.G1
	c2 = 0
	if base.B2i32(fo == c2)|base.B2i32(br == c2) != 0 {
		goto bw
	}
	bu = f
bx:
	fr = m.G1
	if fr == 0 {
		goto by
	}
	Z = bu
e:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(br == 1) != 0 {
		goto bz
	}
	c4 = Z
bA:
	fv = m.G1
	if fv == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fG = m.G1
	if fG == 1 {
		n = H
		o = L
		p = c
		q = e
		r = bq
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 3
		goto a
	}
	c8 = bv
	goto ah
bo:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	f = e9
	goto bp
n:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = c6
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	c7 = 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + c7
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = c5
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + c7
	bv = 0
	goto j
bq:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	br = fg
	goto br
bs:
	cV = 0
	aW = base.B2i32(f == cV) | base.B2i32(f&3 != cV)
	goto bt
bu:
	if aW == 0 {
		goto bC
	}
	cW = base.I32_rotl(f, int32(31))
	if int32(1)<<(uint(cW)%32)&43 != 0 {
		goto bD
	}
	cX = 0
bE:
	if cX != 0 {
		goto f
	}
	bs = f&1 | 20
bF:
	if uint32(bs) < 4 {
		goto k
	}
	if bs == 26 {
		goto bG
	}
	if aW != 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if bt&31 != 26 {
		goto f
	}
	if bt&127002 == 53274 {
		goto f
	}
	if bt&131072 != 0 {
		goto bH
	}
	c0 = 1610612736
bI:
	c1 = c0
bJ:
	if c1&67633151 != 0 {
		Z = f
		goto e
	}
k:
	fm = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	if fm != fn {
		Z = f
		goto e
	}
	goto bv
bK:
	if ak&131072 != 0 {
		Z = f
		goto e
	}
	goto k
f:
	fl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c1 = fl
	goto bJ
bC:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = fj & 31
	goto bF
bD:
	cX = base.B2i32(uint32(cW) <= 5)
	goto bE
bG:
	if aW != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak&127007 == 53274 {
		goto bK
	}
	if ak&31 != 26 {
		goto l
	}
	if ak&127002 == 53274 {
		goto l
	}
	if ak&131072 != 0 {
		goto bL
	}
	cY = 1610612736
bM:
	cZ = cY
bN:
	if cZ&67633151 == 0 {
		goto k
	}
	Z = f
	goto e
l:
	fk = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cZ = fk
	goto bN
bL:
	cY = 1879048193
	goto bM
bH:
	c0 = 1879048193
	goto bI
bw:
	m.StepsLeft = b - 1
	fp = Fn9523(m, f)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		c5 = f
		c6 = 0
		goto n
	}
	bu = fp
	goto bx
by:
	bv = bu
	goto j
bz:
	m.StepsLeft = b - 1
	ft = Fn9578(m, Z)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fu = m.G1
	if fu == c3 {
		c5 = Z
		c6 = c3
		goto n
	}
	c4 = ft
	goto bA
bB:
	bv = c4
	goto j
ai:
	m.StepsLeft = b - 1
	fI = Fn9483(m, P, l)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		n = H
		o = L
		p = c
		q = l
		r = aa
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 4
		goto a
	}
	aX = fI
	goto aj
ak:
	if aX != 0 {
		al = aX
		goto g
	}
	fL = base.B2i32(l == 0)
	if l == 0 {
		al = fL
		goto g
	}
	bw = l & 3
	if bw != 0 {
		al = bw
		goto g
	}
	bx = bw
	goto al
am:
	m.StepsLeft = b - 1
	Fn5653(m, c, l)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		n = H
		o = L
		p = c
		q = l
		r = bx
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 5
		goto a
	}
	goto an
ao:
	H = H + 1
	L = L + 4
	bm = l
	cL = al
	goto V
aq:
	m.StepsLeft = b - 1
	Fn5124(m, c, 25185337)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		n = by
		o = bz
		p = c
		q = bA
		r = bB
		s = A
		t = bC
		u = bD
		v = F
		w = bE
		x = bF
		y = 6
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	c9 = 0
	fT = m.G1
	if fT == 2 {
		goto bO
	}
	aZ = aY
	bQ = c9
	bR = 1
bP:
	f1 = m.G1
	if f1 == 2 {
		goto bQ
	}
	bS = c9
bR:
	f8 = m.G1
	da = 0
	if base.B2i32(f8 == da)|base.B2i32(bS == da) != 0 {
		goto bS
	}
	bT = aZ
bT:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bS == 1) != 0 {
		goto bU
	}
bV:
	gd = m.G1
	if gd == 0 {
		goto bW
	}
bX:
	gn = m.G1
	if gn == 1 {
		n = aY
		o = bG
		p = c
		q = bH
		r = bI
		s = bJ
		t = bK
		u = bL
		v = bM
		w = bN
		x = bO
		y = 7
		goto a
	}
	goto av
bO:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bP)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	aZ = fY
	bQ = fZ
	bR = f0
	goto bP
o:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = dd
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dc
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bR
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	goto bX
bQ:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bS = f7
	goto bR
bS:
	m.StepsLeft = b - 1
	f9 = Fn10851(m, aZ, bQ, bR)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		dc = aZ
		dd = 0
		goto o
	}
	bT = f9
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn5257(m, bT)
	a = m.M
	b = m.StepsLeft
	db = 1
	gc = m.G1
	if gc == db {
		dc = bT
		dd = db
		goto o
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	gr = *(*int32)(unsafe.Add(a, _consts[73]))
	a0 = gr
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5083(m, a0, 25185231, 0)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = a0
		o = bV
		p = c
		q = bW
		r = bX
		s = bY
		t = bZ
		u = b0
		v = b1
		w = b2
		x = b3
		y = 8
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5227(m, c)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		n = am
		o = an
		p = c
		q = ao
		r = ap
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = av
		y = 9
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gz = *(*int32)(unsafe.Add(a, _consts[84]))
	a2 = gz
	goto aH
aI:
	b4 = 0
	gB = m.G1
	if gB == 2 {
		goto bY
	}
	b5 = I
	a4 = a2
	df = b4
	dg = b4
bZ:
	gK = m.G1
	if gK == 2 {
		goto b0
	}
	dh = b4
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	b7 = df
	b8 = dg
b3:
	gT = m.G1
	dj = 0
	if base.B2i32(gT == dj)|base.B2i32(dh == dj) != 0 {
		goto b4
	}
	dl = a4
b5:
	gW = m.G1
	if gW == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g6 = m.G1
	if g6 == 1 {
		n = a2
		o = S
		p = c
		q = aw
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 10
		goto a
	}
	b9 = dm
	goto aJ
bY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(a3)))
	gH = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	b5 = gG
	a4 = gH
	df = gJ
	dg = gI
	goto bZ
b7:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = dk
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b5
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = b7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 16
	dm = 0
	goto p
b0:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dh = gQ
	goto b1
b2:
	gS = m.G0
	b6 = gS - 16
	m.G0 = b6
	di = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = di
	b7 = di
	b8 = b6
	goto b3
b4:
	dk = 0
	m.StepsLeft = b - 1
	gU = Fn10898(m, b7, b5, a4, dk)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b7
	}
	dl = gU
	goto b5
b6:
	m.G0 = b8 + 16
	dm = dl
	goto p
aK:
	ax = b9
	goto aL
aM:
	if ax != 0 {
		a6 = 3169
		goto aN
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[84]))
	dx = ax
	bb = g9
	goto aS
aO:
	ca = 0
	hb = m.G1
	if hb == 2 {
		goto b8
	}
	cb = I
	a8 = 3169
	dn = ca
	do = ca
b9:
	hk = m.G1
	if hk == 2 {
		goto ca
	}
	dp = ca
cb:
	hr = m.G1
	if hr == 0 {
		goto cc
	}
	cd = dn
	ce = do
cd:
	ht = m.G1
	dr = 0
	if base.B2i32(ht == dr)|base.B2i32(dp == dr) != 0 {
		goto ce
	}
	dt = a8
cf:
	hw = m.G1
	if hw == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hG = m.G1
	if hG == 1 {
		n = ax
		o = S
		p = c
		q = a6
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 11
		goto a
	}
	ba = du
	goto aP
b8:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(a7)))
	hh = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	cb = hg
	a8 = hh
	dn = hj
	do = hi
	goto b9
ch:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = ds
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cb
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cd
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	du = 0
	goto q
ca:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	dp = hq
	goto cb
cc:
	hs = m.G0
	cc = hs - 16
	m.G0 = cc
	dq = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = dq
	cd = dq
	ce = cc
	goto cd
ce:
	ds = 0
	m.StepsLeft = b - 1
	hu = Fn10898(m, cd, cb, a8, ds)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto ch
	}
	dt = hu
	goto cf
cg:
	m.G0 = ce + 16
	du = dt
	goto q
aQ:
	dv = base.B2i32(ba == 0)
	if ba == 0 {
		dO = dv
		dP = S
		dQ = c
		dR = a6
		dS = T
		dT = d
		dU = I
		dV = U
		dW = V
		dX = W
		dY = X
		dZ = Y
		goto aY
	}
	dw = dv
	goto aR
aT:
	hJ = m.G0
	dy = 16
	cf = hJ - dy
	m.G0 = cf
	m.StepsLeft = b - 1
	dz = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dz
	hK = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	m.StepsLeft = b - 1
	hL = Fn10832(m, hK)
	a = m.M
	b = m.StepsLeft
	m.G0 = cf + dy
	if hL != 0 {
		goto ci
	}
	dA = 4414
cj:
	bc = dA
	goto aU
ci:
	dA = 4413
	goto cj
aV:
	bd = 0
	hN = m.G1
	if hN == 2 {
		goto ck
	}
	cg = I
	be = bb
	ch = bd
	ay = bc
	ci = c
	dB = bd
cl:
	hY = m.G1
	if hY == 2 {
		goto cm
	}
	cj = bd
cn:
	h5 = m.G1
	if h5 == 0 {
		goto co
	}
	bf = cg
	cl = ch
	az = dB
cp:
	h7 = m.G1
	if bf != 0 {
		goto cq
	}
	dC = 1
cr:
	cm = 0
	h8 = m.G1
	if base.B2i32(h8 == cm)|base.B2i32(cj == cm) != 0 {
		goto cs
	}
	dD = cm
ct:
	if dD != 0 {
		goto cu
	}
	cn = cl
cv:
	ib = m.G1
	if ib == 0 {
		goto cw
	}
	co = bf
	cp = be
cx:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(cj == 1) != 0 {
		goto cy
	}
	dH = ay
cz:
	ig = m.G1
	if ig == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iq = m.G1
	if iq == 1 {
		n = bc
		o = S
		p = c
		q = bb
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 12
		goto a
	}
	dN = dM
	goto aW
ck:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 24
	hR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(ac)))
	hT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	cg = hS
	be = hT
	ch = hU
	ay = hV
	ci = hW
	dB = hX
	goto cl
s:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = dL
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dI
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = az
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 24
	dM = 0
	goto r
cm:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	cj = h4
	goto cn
co:
	h6 = m.G0
	ab = h6 - 32
	m.G0 = ab
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cg
	bf = base.B2i32(ay == ck)
	cl = ck
	az = ab
	goto cp
cq:
	dC = h7
	goto cr
cs:
	dD = dC
	goto ct
cu:
	dE = 0
	m.StepsLeft = b - 1
	h9 = Fn8097(m, ay, ci, dE, -1)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		dI = bf
		dJ = be
		dK = cl
		dL = dE
		goto s
	}
	cn = h9
	goto cv
cw:
	dF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = dF
	co = az + 8
	cp = dF
	goto cx
cy:
	m.StepsLeft = b - 1
	id = Fn11092(m, 5056, co, cn, cp)
	a = m.M
	b = m.StepsLeft
	dG = 1
	ie = m.G1
	if ie == dG {
		dI = co
		dJ = cp
		dK = cn
		dL = dG
		goto s
	}
	dH = id
	goto cz
cA:
	m.G0 = az + 32
	dM = dH
	goto r
aX:
	m.StepsLeft = b
	return ae
aZ:
	it = *(*int32)(unsafe.Add(a, _consts[19]))
	cq = it
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5083(m, cq, 25271505, 0)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		n = cq
		o = dP
		p = dQ
		q = dR
		r = dS
		s = dU
		t = dV
		u = dW
		v = dX
		w = dY
		x = dZ
		y = 13
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ds, dt, du, dv, dw, y, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, i, j, b0, P, Q, b1, R, f, k, g, h, dI, dJ, dK int32
	var dL, dM, dN, dO, l, dP, dQ, a6, dR, aF, E, dS, b2, dT, dU, a7 int32
	var dV, aG, dW, dX, b3, b4, dY, b5, b6, b7, b8, a8, Y, Z, dZ, ae int32
	var d0, b9, a9, ba, bb, d1, ca, d2, d3, aH, cb, d4, cc, d5, bc, af int32
	var aI, d6, d7, d8, e, cd, aJ, F, G, d9, ea, ce, aK, eb, aL, aa int32
	var ec, cf, cg, ed, ch, ci, aM, bd, aN, ee, ag, cj, be, bf, bg, ef int32
	var eg, eh, ck, cl, ei, cm, cn, co, ej, bh, cp, cq, cr, cs, S, B int32
	var T, U, bi, ah, C, H, ek, el, em, ct, cu, en, cv, eo, ep, aO int32
	var c, eq, cw, ai, aP, er, cx, bj, es, cy, bk, cz, et, eu, cA, ev int32
	var bl, bm, ew, cB, ex, ey, ez, eA, eB, eC, eD, d, eE, eF, eG, eH int32
	var eI, eJ, eK, bn, eL, cC, aQ, eM, eN, cD, cE, bo, aj, cF, eO, cG int32
	var bp, cH, eP, cI, eQ, eR, eS, cJ, eT, eU, bq, eV, V, eW, eX, cK int32
	var eY, cL, eZ, cM, cN, e0, e1, e2, e3, e4, cO, e5, e6, e7, e8, e9 int32
	var br, fa, cP, W, n, fb, fc, fd, aR, fe, ff, bs, bt, fg, fh, ak int32
	var fi, fj, al, am, an, ao, ap, aq, ar, as, fk, fl, fm, ab, at, au int32
	var av, aw, ax, ay, az, aA, fn, fo, fp, D, aS, aB, I, J, K, L int32
	var N, O, fq, fr, aT, fs, bu, ft, fu, fv, fw, fx, aU, fy, fz, fA int32
	var fB, bv, aV, cQ, cR, fC, fD, fE, fF, fG, fH, fI, cS, fJ, fK, bw int32
	var cT, bx, by, fL, cU, cV, fM, fN, cW, fO, fP, fQ, fR, fS, fT, fU int32
	var aW, fV, fW, fX, cX, fY, bz, fZ, aC, f0, f1, aX, f2, bA, f3, f4 int32
	var f5, f6, f7, aY, f8, f9, ga, gb, bB, aZ, cY, cZ, gc, gd, ge, gf int32
	var gg, gh, gi, c0, gj, gk, bC, c1, bD, bE, gl, c2, c3, gm, gn, c4 int32
	var gp, gq, gr, gs, gt, gu, gv, a0, gw, gx, gy, c5, gz, a1, gA, bF int32
	var a2, gB, a3, gC, gD, gE, gF, gG, ac, gH, gI, gJ, gK, gL, gM, bG int32
	var a4, bH, aD, bI, c6, gN, gO, gP, gQ, gR, gS, gT, bJ, gU, gV, X int32
	var bK, a5, bL, aE, gW, c7, bM, gX, c8, c9, gY, gZ, bN, g0, da, bO int32
	var bP, g1, g2, db, g3, dc, g4, dd, de, df, dg, g5, g6, g7, g8, g9 int32
	var ha, ad, hb, hc, hd, dh, he, di, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, hf, dj, dk, dl, dm, dn, do, dp, dq, dr, hg, hh, bZ, hi, hj int32
	var hk, o, p, q, r, s, t, u, v, w, x, hl, hm, hn, ho, hp int32
	var hq, z, hr, hs, ht int32
	A = 0
	ds = m.G1
	if ds == 2 {
		goto u
	}
	i = l0
	j = l1
	b0 = A
	P = A
	Q = A
	b1 = A
	R = A
	f = A
	k = A
	g = A
	h = A
v:
	dI = m.G1
	if dI == 2 {
		goto w
	}
	l = A
x:
	dP = m.G1
	if dP == 0 {
		goto y
	}
	aF = b0
	E = b1
z:
	dS = m.G1
	b2 = 0
	if base.B2i32(dS == b2)|base.B2i32(l == b2) != 0 {
		goto A
	}
	a7 = aF
B:
	dV = m.G1
	if dV != 0 {
		goto C
	}
	aG = base.B2i32(a7 == 0)
D:
	dW = m.G1
	if dW == 0 {
		goto E
	}
	b8 = aG
	a8 = P
	Y = Q
	Z = R
F:
	dZ = m.G1
	if dZ == 0 {
		goto G
	}
	ba = b8
	bb = a8
H:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
J:
	d3 = m.G1
	if d3 == 0 {
		goto K
	}
	aH = ba
	cb = bb
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	af = i
	aI = cb
N:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
P:
	d8 = m.G1
	if d8 == 0 {
		bQ = af
		bR = aH
		bS = aI
		bT = Y
		bU = Z
		bV = f
		bW = k
		bX = g
		bY = h
		goto m
	}
	e = af
	cd = aH
	aJ = aI
	F = Y
	G = Z
Q:
	d9 = m.G1
	if d9 == 0 {
		goto R
	}
	aL = cd
	aa = aJ
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	aM = aL
	bd = F
	aN = G
U:
	ee = m.G1
	if ee == 0 {
		goto V
	}
	bf = bd
	bg = k
W:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 3) != 0 {
		goto X
	}
Y:
	eh = m.G1
	if eh == 0 {
		goto Z
	}
	ck = bf
	cl = bg
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
	cq = aM
	cr = ck
	cs = aN
	S = f
	B = cl
	T = g
	U = h
ac:
	bi = cq
	ah = aa
	C = cr
	H = cs
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	aO = bi
	c = ah
af:
	eq = m.G1
	if eq == 0 {
		goto ag
	}
	bm = aO
ah:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(l == 4) != 0 {
		goto ai
	}
	cP = c
aj:
	W = bm
	n = cP
b:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
	aR = W
al:
	fe = m.G1
	if fe == 0 {
		goto am
	}
	bt = aR
an:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
ap:
	ak = bt
f:
	fi = m.G1
	if fi == 0 {
		goto aq
	}
	al = ak
	am = n
	an = C
	ao = H
	ap = S
	aq = B
	ar = T
	as = U
g:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(l == 7) != 0 {
		goto ar
	}
as:
	fm = m.G1
	if fm == 0 {
		goto at
	}
	ab = e
	at = al
	au = am
	av = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	aA = as
h:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(l == 8) != 0 {
		goto au
	}
av:
	fp = m.G1
	if fp == 0 {
		goto aw
	}
	D = ab
	aS = at
	aB = au
	I = av
	J = aw
	K = ax
	L = ay
	N = az
	O = aA
i:
	fq = m.G1
	if fq == 0 {
		goto ax
	}
	aT = aS
ay:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(l == 9) != 0 {
		goto az
	}
	bz = aT
aA:
	fZ = m.G1
	if fZ != 0 {
		goto aB
	}
	aC = base.B2i32(bz == 0)
aC:
	f0 = m.G1
	if f0 == 0 {
		goto aD
	}
	aX = aB
aE:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(l == 10) != 0 {
		goto aF
	}
	a1 = aC
aG:
	gA = m.G1
	if gA|a1 == 0 {
		dj = D
		dk = a1
		dl = aX
		dm = I
		dn = J
		do = K
		dp = L
		dq = N
		dr = O
		goto aH
	}
	bF = a1
	a2 = aX
aI:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(l == 11) != 0 {
		goto aJ
	}
	di = D
aK:
	bQ = di
	bR = bF
	bS = a2
	bT = I
	bU = J
	bV = K
	bW = L
	bX = N
	bY = O
m:
	hf = m.G1
	if hf == 0 {
		goto aL
	}
	dj = bQ
	dk = bR
	dl = bS
	dm = bT
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
aH:
	hg = m.G1
	if hg == 0 {
		goto aM
	}
	bZ = dj
aN:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(l == 12) != 0 {
		goto aO
	}
aP:
	hk = m.G1
	if hk == 0 {
		goto aQ
	}
	m.StepsLeft = b
	return
u:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 44
	dw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = dx
	j = dH
	b0 = dy
	P = dz
	Q = dA
	b1 = dB
	R = dC
	f = dE
	k = dD
	g = dF
	h = dG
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
	z = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = w
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 44
	m.StepsLeft = b
	return
w:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	l = dO
	goto x
y:
	dQ = m.G0
	a6 = dQ - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = j
	dR = *(*int32)(unsafe.Add(a, _consts[85]))
	aF = dR
	E = a6
	goto z
A:
	m.StepsLeft = b - 1
	dT = Fn7645(m, j, aF)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = i
		p = aF
		q = P
		r = Q
		s = R
		t = f
		u = k
		v = g
		w = h
		x = 0
		goto a
	}
	a7 = dT
	goto B
C:
	aG = a7
	goto D
E:
	if aG != 0 {
		e = i
		cd = aG
		aJ = P
		F = Q
		G = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	dX = base.B2i32(i == 0)
	if i == 0 {
		ab = i
		at = dX
		au = P
		av = Q
		aw = R
		ax = f
		ay = k
		az = g
		aA = h
		goto h
	}
	b3 = i & 3
	if b3 != 0 {
		ab = i
		at = b3
		au = P
		av = Q
		aw = R
		ax = f
		ay = k
		az = g
		aA = h
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	dY = base.B2i32(b4&31 != 12)
	if b4&31 != 12 {
		ab = i
		at = dY
		au = P
		av = Q
		aw = R
		ax = f
		ay = k
		az = g
		aA = h
		goto h
	}
	b5 = i + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = b6 & -2
	b8 = b5
	a8 = b7
	Y = b6
	Z = b7
	goto F
G:
	ae = a8
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = base.B2i32(ae == 27866556)
	if ae == 27866556 {
		aH = d0
		cb = ae
		goto L
	}
	b9 = ae + 52
	a9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a9 != 0 {
		ae = a9
		goto aR
	}
	ba = b9
	bb = a9
	goto H
I:
	m.StepsLeft = b - 1
	Fn5123(m, Z, 27866556)
	a = m.M
	b = m.StepsLeft
	ca = 1
	d2 = m.G1
	if d2 == ca {
		o = i
		p = ba
		q = bb
		r = Y
		s = Z
		t = f
		u = k
		v = g
		w = h
		x = ca
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cc = i + 20
	if Y&1 == 0 {
		goto aS
	}
	bc = cc
aT:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bc
	af = E + 4
	aI = bc
	goto N
aS:
	d5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	bc = d5
	goto aT
O:
	m.StepsLeft = b - 1
	Fn9240(m, j, 4435, af)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = af
		p = aH
		q = aI
		r = Y
		s = Z
		t = f
		u = k
		v = g
		w = h
		x = 2
		goto a
	}
	goto P
R:
	ea = base.B2i32(j == 0)
	if j == 0 {
		D = e
		aS = ea
		aB = aJ
		I = F
		J = G
		K = f
		L = k
		N = g
		O = h
		goto i
	}
	ce = j & 3
	if ce != 0 {
		D = e
		aS = ce
		aB = aJ
		I = F
		J = G
		K = f
		L = k
		N = g
		O = h
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	eb = base.B2i32(aK&31 != 7)
	if aK&31 != 7 {
		D = e
		aS = eb
		aB = aK
		I = F
		J = G
		K = f
		L = k
		N = g
		O = h
		goto i
	}
	aL = base.B2i32(e == 0)
	aa = aK
	goto S
T:
	if aL != 0 {
		al = aL
		am = aa
		an = F
		ao = G
		ap = f
		aq = k
		ar = g
		as = h
		goto g
	}
	cf = e & 3
	if cf != 0 {
		al = cf
		am = aa
		an = F
		ao = G
		ap = f
		aq = k
		ar = g
		as = h
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = base.B2i32(cg&31 != 12)
	if cg&31 != 12 {
		al = ed
		am = aa
		an = F
		ao = G
		ap = f
		aq = k
		ar = g
		as = h
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ci = ch & -2
	aM = ci
	bd = ci
	aN = ch
	goto U
V:
	ag = bd
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = base.B2i32(ag == 27866556)
	if ag == 27866556 {
		ck = ag
		cl = cj
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if be != 0 {
		ag = be
		goto aU
	}
	bf = be
	bg = cj
	goto W
X:
	m.StepsLeft = b - 1
	Fn5123(m, aM, 27866556)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = e
		p = aM
		q = aa
		r = bf
		s = aN
		t = f
		u = bg
		v = g
		w = h
		x = 3
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cm = 20
	cn = e + cm
	co = aN & 1
	if co == 0 {
		goto aV
	}
	bh = cn
aW:
	cp = 0
	cq = co
	cr = cp
	cs = cp
	S = bh
	B = j + 12
	T = j + cm
	U = bh + 8
	goto ac
aV:
	ej = *(*int32)(unsafe.Add(a, uint32(cn)))
	bh = ej
	goto aW
ae:
	if ah&8192 == 0 {
		goto aX
	}
	if uint32(C) < uint32(int32(uint32(ah)>>15)&127) {
		cv = B
		goto n
	}
	ct = B
aY:
	cu = E + 12
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cu
	en = *(*int32)(unsafe.Add(a, uint32(cu)))
	bQ = en
	bR = ct
	bS = ah
	bT = C
	bU = H
	bV = S
	bW = B
	bX = T
	bY = U
	goto m
n:
	eo = *(*int32)(unsafe.Add(a, uint32(cv+H)))
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = base.B2i32(ep == 27866620)
	c = eo
	goto af
aX:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if el <= C {
		ct = bi
		goto aY
	}
	em = *(*int32)(unsafe.Add(a, uint32(T)))
	cv = em
	goto n
ag:
	if aO != 0 {
		W = aO
		n = c
		goto b
	}
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	ai = c + 4
c:
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aP == 0 {
		goto aZ
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if er&8220 != 0 {
		goto a0
	}
	cy = aP
a1:
	bk = cy
a2:
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	et = base.B2i32(bk != cz)
	if bk != cz {
		W = et
		n = c
		goto b
	}
	eu = base.B2i32(c == 0)
	if c == 0 {
		W = eu
		n = c
		goto b
	}
	cA = c & 3
	if cA != 0 {
		W = cA
		n = c
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bl = ev & 8
	if bl != 0 {
		W = bl
		n = c
		goto b
	}
	bm = bl
	goto ah
o:
	switch c {
	case 0:
		ai = 28510708
		goto c
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if c&1 != 0 {
		goto a5
	}
	cw = 28512220
a6:
	ai = cw
	goto c
a4:
	ai = 28510704
	goto c
a3:
	ai = 28510700
	goto c
a5:
	cw = 28510636
	goto a6
aZ:
	bk = 0
	goto a2
a0:
	cx = aP
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cx+20)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if es&8220 != 0 {
		cx = bj
		goto a7
	}
	cy = bj
	goto a1
ai:
	cB = 0
	ex = m.G1
	if ex == 2 {
		goto a8
	}
	d = c
a9:
	eE = m.G1
	if eE == 2 {
		goto ba
	}
	bn = cB
bb:
	eL = m.G1
	if eL == 0 {
		goto bc
	}
	aQ = cB
bd:
	eM = m.G1
	if eM == 0 {
		goto be
	}
bf:
	eS = m.G1
	cJ = 0
	if base.B2i32(eS == cJ)|base.B2i32(bn == cJ) != 0 {
		goto bg
	}
	bq = d
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	V = bq
d:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(bn == 1) != 0 {
		goto bj
	}
	cL = V
bk:
	eZ = m.G1
	if eZ == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		o = e
		p = bm
		q = c
		r = C
		s = H
		t = S
		u = B
		v = T
		w = U
		x = 4
		goto a
	}
	cP = br
	goto aj
a8:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	d = eD
	goto a9
p:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = cN
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + cO
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cM
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + cO
	br = 0
	goto j
ba:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bn = eK
	goto bb
bc:
	cC = 0
	aQ = base.B2i32(d == cC) | base.B2i32(d&3 != cC)
	goto bd
be:
	if aQ == 0 {
		goto bm
	}
	cD = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(cD)%32)&43 != 0 {
		goto bn
	}
	cE = 0
bo:
	if cE != 0 {
		goto e
	}
	bo = d&1 | 20
bp:
	if uint32(bo) < 4 {
		goto k
	}
	if bo == 26 {
		goto bq
	}
	if aQ != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if bp&31 != 26 {
		goto e
	}
	if bp&127002 == 53274 {
		goto e
	}
	if bp&131072 != 0 {
		goto br
	}
	cH = 1610612736
bs:
	cI = cH
bt:
	if cI&67633151 != 0 {
		V = d
		goto d
	}
k:
	eQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	if eQ != eR {
		V = d
		goto d
	}
	goto bf
bu:
	if aj&131072 != 0 {
		V = d
		goto d
	}
	goto k
e:
	eP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cI = eP
	goto bt
bm:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = eN & 31
	goto bp
bn:
	cE = base.B2i32(uint32(cD) <= 5)
	goto bo
bq:
	if aQ != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&127007 == 53274 {
		goto bu
	}
	if aj&31 != 26 {
		goto l
	}
	if aj&127002 == 53274 {
		goto l
	}
	if aj&131072 != 0 {
		goto bv
	}
	cF = 1610612736
bw:
	cG = cF
bx:
	if cG&67633151 == 0 {
		goto k
	}
	V = d
	goto d
l:
	eO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cG = eO
	goto bx
bv:
	cF = 1879048193
	goto bw
br:
	cH = 1879048193
	goto bs
bg:
	m.StepsLeft = b - 1
	eT = Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		cM = d
		cN = 0
		goto p
	}
	bq = eT
	goto bh
bi:
	br = bq
	goto j
bj:
	m.StepsLeft = b - 1
	eX = Fn9578(m, V)
	a = m.M
	b = m.StepsLeft
	cK = 1
	eY = m.G1
	if eY == cK {
		cM = V
		cN = cK
		goto p
	}
	cL = eX
	goto bk
bl:
	br = cL
	goto j
ak:
	m.StepsLeft = b - 1
	fc = Fn9483(m, S, n)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = e
		p = W
		q = n
		r = C
		s = H
		t = S
		u = B
		v = T
		w = U
		x = 5
		goto a
	}
	aR = fc
	goto al
am:
	if aR != 0 {
		ak = aR
		goto f
	}
	ff = base.B2i32(n == 0)
	if n == 0 {
		ak = ff
		goto f
	}
	bs = n & 3
	if bs != 0 {
		ak = bs
		goto f
	}
	bt = bs
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5653(m, e, n)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		o = e
		p = bt
		q = n
		r = C
		s = H
		t = S
		u = B
		v = T
		w = U
		x = 6
		goto a
	}
	goto ap
aq:
	fj = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = ak
	ah = fj
	C = C + 1
	H = H + 4
	goto ad
ar:
	m.StepsLeft = b - 1
	Fn5124(m, e, 25185337)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		o = e
		p = al
		q = am
		r = an
		s = ao
		t = ap
		u = aq
		v = ar
		w = as
		x = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5124(m, ab, 25185337)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		o = ab
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = az
		w = aA
		x = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fr = *(*int32)(unsafe.Add(a, _consts[84]))
	aT = fr
	goto ay
az:
	bu = 0
	ft = m.G1
	if ft == 2 {
		goto by
	}
	bv = j
	aV = aT
	cQ = bu
	cR = bu
bz:
	fC = m.G1
	if fC == 2 {
		goto bA
	}
	cS = bu
bB:
	fJ = m.G1
	if fJ == 0 {
		goto bC
	}
	bx = cQ
	by = cR
bD:
	fL = m.G1
	cU = 0
	if base.B2i32(fL == cU)|base.B2i32(cS == cU) != 0 {
		goto bE
	}
	cW = aV
bF:
	fO = m.G1
	if fO == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fY = m.G1
	if fY == 1 {
		o = D
		p = aT
		q = aB
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 9
		goto a
	}
	bz = cX
	goto aA
by:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bv = fy
	aV = fz
	cQ = fB
	cR = fA
	goto bz
bH:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cV
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bv
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bx
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	cX = 0
	goto q
bA:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cS = fI
	goto bB
bC:
	fK = m.G0
	bw = fK - 16
	m.G0 = bw
	cT = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	bx = cT
	by = bw
	goto bD
bE:
	cV = 0
	m.StepsLeft = b - 1
	fM = Fn10898(m, bx, bv, aV, cV)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bH
	}
	cW = fM
	goto bF
bG:
	m.G0 = by + 16
	cX = cW
	goto q
aB:
	aC = bz
	goto aC
aD:
	if aC != 0 {
		aX = 3169
		goto aE
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[84]))
	bF = aC
	a2 = f1
	goto aI
aF:
	bA = 0
	f3 = m.G1
	if f3 == 2 {
		goto bI
	}
	bB = j
	aZ = 3169
	cY = bA
	cZ = bA
bJ:
	gc = m.G1
	if gc == 2 {
		goto bK
	}
	c0 = bA
bL:
	gj = m.G1
	if gj == 0 {
		goto bM
	}
	bD = cY
	bE = cZ
bN:
	gl = m.G1
	c2 = 0
	if base.B2i32(gl == c2)|base.B2i32(c0 == c2) != 0 {
		goto bO
	}
	c4 = aZ
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gz = m.G1
	if gz == 1 {
		o = D
		p = aC
		q = aX
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 10
		goto a
	}
	a1 = c5
	goto aG
bI:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 16
	f7 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bB = f8
	aZ = f9
	cY = gb
	cZ = ga
	goto bJ
bR:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = c3
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bD
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 16
	c5 = 0
	goto r
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	c0 = gi
	goto bL
bM:
	gk = m.G0
	bC = gk - 16
	m.G0 = bC
	c1 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c1
	bD = c1
	bE = bC
	goto bN
bO:
	c3 = 0
	m.StepsLeft = b - 1
	gm = Fn10898(m, bD, bB, aZ, c3)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto bR
	}
	c4 = gm
	goto bP
bQ:
	m.G0 = bE + 16
	c5 = c4
	goto r
aJ:
	a3 = 0
	gC = m.G1
	if gC == 2 {
		goto bS
	}
	bG = j
	a4 = a2
	bH = a3
	aD = 4436
	bI = D
	c6 = a3
bT:
	gN = m.G1
	if gN == 2 {
		goto bU
	}
	bJ = a3
bV:
	gU = m.G1
	if gU == 0 {
		goto bW
	}
	a5 = bG
	bL = bH
	aE = c6
bX:
	gW = m.G1
	if a5 != 0 {
		goto bY
	}
	c7 = 1
bZ:
	bM = 0
	gX = m.G1
	if base.B2i32(gX == bM)|base.B2i32(bJ == bM) != 0 {
		goto b0
	}
	c8 = bM
b1:
	if c8 != 0 {
		goto b2
	}
	bN = bL
b3:
	g0 = m.G1
	if g0 == 0 {
		goto b4
	}
	bO = a5
	bP = a4
b5:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b6
	}
	dc = aD
b7:
	g4 = m.G1
	if g4 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
		o = D
		p = bF
		q = a2
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 11
		goto a
	}
	di = dh
	goto aK
bS:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 24
	gG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ac)))
	gI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bG = gH
	a4 = gI
	bH = gJ
	aD = gK
	bI = gL
	c6 = gM
	goto bT
t:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = dg
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = aE
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 24
	dh = 0
	goto s
bU:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bJ = gT
	goto bV
bW:
	gV = m.G0
	X = gV - 32
	m.G0 = X
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bG
	a5 = base.B2i32(aD == bK)
	bL = bK
	aE = X
	goto bX
bY:
	c7 = gW
	goto bZ
b0:
	c8 = c7
	goto b1
b2:
	c9 = 0
	m.StepsLeft = b - 1
	gY = Fn8097(m, aD, bI, c9, -1)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		dd = a5
		de = a4
		df = bL
		dg = c9
		goto t
	}
	bN = gY
	goto b3
b4:
	da = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = da
	bO = aE + 8
	bP = da
	goto b5
b6:
	m.StepsLeft = b - 1
	g2 = Fn11092(m, 5056, bO, bN, bP)
	a = m.M
	b = m.StepsLeft
	db = 1
	g3 = m.G1
	if g3 == db {
		dd = bO
		de = bP
		df = bN
		dg = db
		goto t
	}
	dc = g2
	goto b7
b8:
	m.G0 = aE + 32
	dh = dc
	goto s
aL:
	m.G0 = E + 16
	m.StepsLeft = b
	return
aM:
	hh = *(*int32)(unsafe.Add(a, _consts[19]))
	bZ = hh
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5083(m, bZ, 25271505, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		o = bZ
		p = dk
		q = dl
		r = dm
		s = dn
		t = do
		u = dp
		v = dq
		w = dr
		x = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, bM, I int32
	var p, q, aR, y, n, aS, o, bN, bO, bP, bQ, bR, bS, bT, e, bU int32
	var bV, aT, J, z, bW, aU, r, ah, bX, aV, aW, bY, bZ, b0, K, L int32
	var b1, aX, b2, b3, ai, N, b4, aj, b5, b6, b7, aY, b8, aZ, O, b9 int32
	var a0, P, ak, ca, cb, cc, cd, a1, al, ce, cf, am, cg, ch, a2, ay int32
	var az, ci, cj, an, aA, aB, ck, a3, cl, cm, cn, co, cp, aC, cq, cr int32
	var cs, ao, aD, aE, ct, cu, cv, cw, cx, cy, cz, aF, cA, a4, cB, cC int32
	var aG, cD, a5, cE, cF, a6, a7, cG, cH, cI, cJ, cK, cL, aH, cM, cN int32
	var cO, cP, cQ, a8, a9, aI, cR, cS, ba, c, d, aJ, cT, cU, bb, aK int32
	var bc, bd, be, t, A, cV, cW, bf, cX, cY, cZ, bg, c0, c1, u, c2 int32
	var bh, aL, c3, c4, c5, ap, c6, bi, bj, c7, aM, bk, bl, aq, Q, ar int32
	var R, c8, bm, c9, da, db, bn, as, dc, bo, bp, dd, de, aN, df, at int32
	var au, dg, dh, di, bq, F, S, T, U, dj, dk, dl, V, dm, dn, do int32
	var B, aO, aP, av, v, dp, W, w, dq, dr, ds, C, dt, du, dv, aw int32
	var dw, dx, dy, dz, X, Y, dA, dB, dC, D, G, Z, aa, ab, dD, dE int32
	var br, dF, dG, dH, bs, ax, dI, bt, dJ, H, ac, ad, ae, af, ag, dK int32
	var bu, bv, bw, bx, by, bz, dL, dM, aQ, dN, dO, dP, f, g, h, i int32
	var j, k, l, dQ, dR, dS, dT, dU, dV, x, dW, dX, dY int32
	E = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	I = l0
	p = l1
	q = l2
	aR = E
	y = E
	n = E
	aS = E
	o = E
j:
	bN = m.G1
	if bN == 2 {
		goto k
	}
	e = E
l:
	bU = m.G1
	if bU == 0 {
		goto m
	}
	J = aR
	z = aS
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	r = I
	ah = J
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	K = ah
	L = y
r:
	b1 = m.G1
	aX = 0
	if base.B2i32(b1 == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
t:
	b3 = m.G1
	if b3 == 0 {
		a2 = r
		ay = K
		az = L
		goto u
	}
	ai = K
	N = L
c:
	b4 = m.G1
	if b4 != 0 {
		goto v
	}
	aj = base.B2i32(r&1 == 0)
w:
	b5 = m.G1
	if aj|b5 != 0 {
		goto x
	}
	O = r >> 1
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	P = aj
	ak = N
A:
	ca = m.G1
	if ca|ak == 0 {
		al = P >> 1
		goto B
	}
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	a1 = P
D:
	al = a1
B:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	am = ak
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
H:
	a2 = O
	ay = al
	az = am
u:
	ci = m.G1
	if ci == 0 {
		goto I
	}
	an = a2
	aA = ay
	aB = az
J:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	cQ = m.G1
	if cQ == 0 {
		goto M
	}
	a8 = an
	a9 = aA
	aI = aB
N:
	cR = m.G1
	if cR == 0 {
		goto O
	}
	c = a8
	d = p
	aJ = a9
P:
	cT = m.G1
	if cT == 0 {
		goto Q
	}
	t = aJ
	A = aI
R:
	cV = m.G1
	if cV == 0 {
		goto S
	}
T:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	cY = m.G1
	if cY == 0 {
		H = c
		ac = d
		ad = t
		ae = A
		af = n
		ag = o
		goto b
	}
W:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	u = t
Y:
	c2 = m.G1
	if c2 == 0 {
		goto Z
	}
	aL = A
aa:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	ap = aL
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	aq = u
	Q = ap
	ar = n
	R = o
ae:
	c8 = m.G1
	if ar != 0 {
		goto af
	}
	bm = 1
ag:
	if bm != 0 {
		goto ah
	}
	as = aq
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	at = as
	au = ar
ak:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	bq = at
am:
	F = bq
	S = Q
	T = au
	U = R
an:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 10) != 0 {
		goto ao
	}
	V = d
ap:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 11) != 0 {
		goto aq
	}
ar:
	do = m.G1
	if do == 0 {
		H = c
		ac = V
		ad = F
		ae = S
		af = T
		ag = U
		goto b
	}
	B = V
	aO = F
	aP = S
	av = T
	v = U
d:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	W = aO
	w = aP
at:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 12) != 0 {
		goto au
	}
	C = av
av:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 13) != 0 {
		goto aw
	}
	aw = W
ax:
	dw = m.G1
	if dw == 0 {
		goto ay
	}
	X = B
	Y = aw
az:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 14) != 0 {
		goto aA
	}
aB:
	dC = m.G1
	if dC == 0 {
		H = c
		ac = X
		ad = Y
		ae = w
		af = C
		ag = v
		goto b
	}
	D = X
	G = Y
	Z = w
	aa = C
	ab = v
e:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto aC
	}
	br = base.B2i32(D&1 == 0)
aD:
	if dD|br != 0 {
		goto aE
	}
	ax = D >> 1
aF:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 16) != 0 {
		goto aG
	}
aH:
	H = c
	ac = ax
	ad = G
	ae = Z
	af = aa
	ag = ab
b:
	dK = m.G1
	if dK == 0 {
		goto aI
	}
	bu = H
	bv = ac
	bw = ad
	bx = ae
	by = af
	bz = ag
aJ:
	dL = m.G1
	if dL == 0 {
		goto aK
	}
	aQ = bu
aL:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 17) != 0 {
		goto aM
	}
aN:
	dP = m.G1
	if dP == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 32
	bE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	I = bF
	p = bM
	q = bG
	aR = bH
	y = bI
	n = bJ
	aS = bK
	o = bL
	goto j
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = l
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 32
	m.StepsLeft = b
	return 0
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	e = bT
	goto l
m:
	bV = m.G0
	aT = bV - 16
	m.G0 = aT
	J = I - 2
	z = aT
	goto n
o:
	switch J {
	case 0:
		a8 = I
		a9 = J
		aI = y
		goto N
	case 1:
	default:
		an = I
		aA = J
		aB = y
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	r = aU
	ah = base.B2i32(aU == 0)
	goto p
q:
	if ah != 0 {
		ai = ah
		N = y
		goto c
	}
	aV = r & 3
	if aV != 0 {
		ai = aV
		N = y
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	bY = base.B2i32(aW&31 != 6)
	if aW&31 != 6 {
		ai = bY
		N = y
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	K = b0
	L = bZ
	goto r
s:
	m.StepsLeft = b - 1
	Fn9856(m, q, r, K, L)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = r
		g = p
		h = K
		i = L
		j = n
		k = o
		l = 0
		goto a
	}
	goto t
v:
	aj = ai
	goto w
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 1) != 0 {
		goto aP
	}
	aZ = r
aQ:
	O = aZ
	goto y
aP:
	m.StepsLeft = b - 1
	b7 = Fn7454(m, r)
	a = m.M
	b = m.StepsLeft
	aY = 1
	b8 = m.G1
	if b8 == aY {
		f = r
		g = p
		h = aj
		i = N
		j = n
		k = o
		l = aY
		goto a
	}
	aZ = b7
	goto aQ
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	P = a0
	ak = base.B2i32(a0&1 == 0)
	goto A
C:
	m.StepsLeft = b - 1
	cc = Fn7454(m, P)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		f = O
		g = p
		h = P
		i = ak
		j = n
		k = o
		l = 2
		goto a
	}
	a1 = cc
	goto D
E:
	cf = *(*int32)(unsafe.Add(a, uint32(p+8)))
	am = cf
	goto F
G:
	m.StepsLeft = b - 1
	Fn9682(m, q, O, al, am)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = O
		g = p
		h = al
		i = am
		j = n
		k = o
		l = 3
		goto a
	}
	goto H
I:
	cj = *(*int32)(unsafe.Add(a, uint32(p+8)))
	H = cj
	ac = p
	ad = ay
	ae = az
	af = n
	ag = o
	goto b
K:
	a3 = 2
	cl = m.G1
	if cl == a3 {
		goto aR
	}
	ao = an
	aD = a3
	aE = 3
aS:
	ct = m.G1
	if ct == 2 {
		goto aT
	}
	aF = 0
aU:
	cA = m.G1
	a4 = 0
	if base.B2i32(cA == a4)|base.B2i32(aF == a4) != 0 {
		goto aV
	}
	aG = ao
aW:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(aF == 1) != 0 {
		goto aX
	}
aY:
	cF = m.G1
	if cF == 0 {
		goto aZ
	}
a0:
	cP = m.G1
	if cP == 1 {
		f = an
		g = p
		h = aA
		i = aB
		j = n
		k = o
		l = 4
		goto a
	}
	goto L
aR:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aC)))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ao = cq
	aD = cr
	aE = cs
	goto aS
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a7
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	goto a0
aT:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aF = cz
	goto aU
aV:
	m.StepsLeft = b - 1
	cB = Fn10851(m, ao, aD, aE)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		a6 = ao
		a7 = 0
		goto f
	}
	aG = cB
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5257(m, aG)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cE = m.G1
	if cE == a5 {
		a6 = aG
		a7 = a5
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cS = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	c = cS
	d = ba
	aJ = base.B2i32(ba == 0)
	goto P
Q:
	if aJ != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = aI
	be = cU & 31
a1:
	t = be - 5
	A = bd
	goto R
g:
	bb = base.I32_rotl(d, int32(31))
	aK = base.B2i32(5 < uint32(bb))
	if aK == 0 {
		goto a2
	}
a3:
	bd = aK
	be = d&1 | 20
	goto a1
a2:
	bc = int32(1) << (uint(bb) % 32) & 43
	if bc != 0 {
		B = d
		aO = bc
		aP = aK
		av = n
		v = o
		goto d
	}
	goto a3
S:
	switch t {
	case 0:
		goto W
	case 1:
	default:
		B = d
		aO = t
		aP = A
		av = n
		v = o
		goto d
	case 16:
		D = d
		G = t
		Z = A
		aa = n
		ab = o
		goto e
	}
	goto T
U:
	bf = 1
	m.StepsLeft = b - 1
	Fn9856(m, q, d, bf, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == bf {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 5
		goto a
	}
	goto V
X:
	bg = 0
	m.StepsLeft = b - 1
	c0 = Fn9688(m, q, d, bg, bg)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 6
		goto a
	}
	u = c0
	goto Y
Z:
	bh = base.B2i32(u < 0)
	if u < 0 {
		bu = c
		bv = d
		bw = u
		bx = bh
		by = n
		bz = o
		goto aJ
	}
	aL = bh
	goto aa
ab:
	m.StepsLeft = b - 1
	c4 = Fn9615(m, q)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = c
		g = d
		h = u
		i = aL
		j = n
		k = o
		l = 7
		goto a
	}
	ap = c4
	goto ac
ad:
	if ap != 0 {
		F = u
		S = ap
		T = n
		U = o
		goto an
	}
	bi = q + 16
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if bj&8192 != 0 {
		goto a4
	}
	aM = bi
a5:
	bk = 127
	bl = int32(uint32(bj)>>22) & bk
	aq = bl
	Q = aM
	ar = base.B2i32(bl != bk)
	R = u + aM
	goto ae
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	aM = c7
	goto a5
af:
	bm = c8
	goto ag
ah:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 8) != 0 {
		goto a6
	}
	bn = aq
a7:
	as = bn
	goto ai
a6:
	m.StepsLeft = b - 1
	da = Fn4608(m, q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = c
		g = d
		h = aq
		i = Q
		j = ar
		k = R
		l = 8
		goto a
	}
	bn = da
	goto a7
aj:
	bo = 0
	if as < bo {
		aN = bo
		goto h
	}
	bp = as & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[49]))
	if dd <= bp {
		aN = 0
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(bp<<4)+uint32(_consts[50])))
	aN = de
h:
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	at = aN
	au = df & 3145728
	goto ak
al:
	m.StepsLeft = b - 1
	dh = Fn9612(m, Q, R, at, au)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = c
		g = d
		h = at
		i = Q
		j = au
		k = R
		l = 9
		goto a
	}
	bq = dh
	goto am
ao:
	m.StepsLeft = b - 1
	dk = Fn9614(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		f = c
		g = d
		h = F
		i = S
		j = T
		k = U
		l = 10
		goto a
	}
	V = dk
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn9682(m, q, F, V, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		f = c
		g = V
		h = F
		i = S
		j = T
		k = U
		l = 11
		goto a
	}
	goto ar
as:
	W = z + 12
	w = z + 8
	goto at
au:
	m.StepsLeft = b - 1
	dr = Fn9614(m, q, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = c
		g = B
		h = W
		i = w
		j = av
		k = v
		l = 12
		goto a
	}
	C = dr
	goto av
aw:
	m.StepsLeft = b - 1
	du = Fn8607(m, B, W, w, C, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = c
		g = B
		h = W
		i = w
		j = C
		k = v
		l = 13
		goto a
	}
	aw = du
	goto ax
ay:
	dx = base.B2i32(aw == 0)
	if aw == 0 {
		D = B
		G = dx
		Z = w
		aa = C
		ab = v
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	X = dz
	Y = dy
	goto az
aA:
	m.StepsLeft = b - 1
	Fn9682(m, q, X, Y, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = c
		g = X
		h = Y
		i = w
		j = C
		k = v
		l = 14
		goto a
	}
	goto aB
aC:
	br = G
	goto aD
aE:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 15) != 0 {
		goto a8
	}
	bs = D
a9:
	ax = bs
	goto aF
a8:
	m.StepsLeft = b - 1
	dG = Fn7454(m, D)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = c
		g = D
		h = G
		i = Z
		j = aa
		k = ab
		l = 15
		goto a
	}
	bs = dG
	goto a9
aG:
	bt = 1
	m.StepsLeft = b - 1
	Fn9682(m, q, ax, bt, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bt {
		f = c
		g = ax
		h = G
		i = Z
		j = aa
		k = ab
		l = 16
		goto a
	}
	goto aH
aI:
	m.G0 = z + 16
	m.StepsLeft = b
	return H
aK:
	dM = *(*int32)(unsafe.Add(a, _consts[86]))
	aQ = dM
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5083(m, aQ, 25292878, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = aQ
		g = bv
		h = bw
		i = bx
		j = by
		k = bz
		l = 17
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, c, X, bc, U, Y, A, bd, B, aH, C, D, E, cB int32
	var cC, cD, cE, cF, cG, cH, e, cI, be, aI, aJ, G, cJ, bf, bg, cK int32
	var cL, cM, cN, cO, bh, cP, cQ, Z, bi, cR, aK, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, bj, c0, c1, aL, c2, bk, c3, c4, aM, c5, c6, c7, c8 int32
	var c9, da, bl, db, dc, dd, bm, de, x, df, bn, H, aa, dg, bo, ab int32
	var bp, aN, aO, aP, aQ, dh, di, bq, dj, ac, dk, dl, br, y, aR, K int32
	var dm, ad, dn, bs, bt, ae, af, do, bu, dp, dq, dr, bv, ag, ds, bw int32
	var bx, by, dt, du, aS, dv, dw, dx, bz, ah, ai, aj, dy, dz, dA, aT int32
	var dB, dC, bA, bB, L, N, V, dD, ak, dE, bC, dF, dG, bD, dH, O int32
	var dI, bE, dJ, dK, dL, dM, dN, bF, dO, dP, al, bG, dQ, aU, dR, dS int32
	var dT, dU, dV, dW, dX, dY, bH, dZ, d0, aV, d1, bI, d2, d3, aW, d4 int32
	var d5, d6, d7, d8, d9, bJ, ea, eb, ec, bK, ed, P, ee, bL, ef, bM int32
	var bN, bO, W, Q, R, eg, eh, am, ei, ej, ek, bP, f, bQ, bR, I int32
	var el, bS, bT, aX, g, j, em, bU, bV, aY, aZ, en, eo, a0, a1, ep int32
	var bW, a2, a3, bX, eq, er, bY, a4, bZ, b0, an, ao, z, F, S, J int32
	var es, b1, b2, ap, aq, et, b3, eu, ev, ew, b4, ar, ex, b5, b6, ey int32
	var ez, a5, eA, eB, b7, eC, as, at, au, eD, eE, eF, a6, eG, eH, a7 int32
	var av, aw, eI, a8, eJ, b8, ax, ay, eK, b9, ca, az, aA, eL, cb, eM int32
	var eN, eO, cc, aB, eP, cd, ce, eQ, eR, a9, eS, eT, cf, eU, aC, aD int32
	var aE, eV, eW, eX, ba, eY, eZ, bb, cg, ch, e0, aF, aG, e1, e2, e3 int32
	var ci, e4, e5, cj, T, e6, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e7, e8, e9, fa, fb, fc, h, fd, fe, ff int32
	i = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	c = l0
	X = l1
	bc = i
	U = i
	Y = i
	A = i
	bd = i
	B = i
	aH = i
	C = i
	D = i
	E = i
m:
	cB = m.G1
	if cB == 2 {
		goto n
	}
	e = i
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	aJ = bc
	G = bd
q:
	cJ = m.G1
	bf = 0
	if base.B2i32(cJ == bf)|base.B2i32(e == bf) != 0 {
		goto r
	}
	x = aH
s:
	df = m.G1
	if df == 0 {
		goto t
	}
	H = X
	aa = aJ
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aP = aa
	aQ = U
w:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	ac = H
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	br = aQ
A:
	y = ac
	aR = aP
	K = br
B:
	dm = m.G1
	if dm != 0 {
		goto C
	}
	ad = K & 3145728
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	ae = aR
	af = ad
F:
	do = m.G1
	if ae != 0 {
		goto G
	}
	bu = 1
H:
	if bu != 0 {
		goto I
	}
	ag = af
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	ah = ae
	ai = K
	aj = ag
L:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	aT = aj
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	bB = ah
P:
	L = bB
	N = ai
	V = aT
Q:
	dD = m.G1
	if dD != 0 {
		goto R
	}
	ak = base.B2i32(V != 3145728)
S:
	dE = m.G1
	if dE == 0 {
		goto T
	}
	O = ak
U:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	P = N
W:
	ee = m.G1
	if ee == 0 {
		goto X
	}
	bO = L
Y:
	W = O
	Q = bO
	R = P
c:
	eg = m.G1
	if eg == 0 {
		goto Z
	}
	am = W
aa:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bP = x
ac:
	f = am
	bQ = Q
	bR = R
	I = bP
ad:
	el = m.G1
	if el == 0 {
		goto ae
	}
	aX = bQ
	g = bR
	j = V
af:
	em = m.G1
	if em == 0 {
		goto ag
	}
	an = aX
	ao = A
	z = B
	F = C
	S = D
	J = E
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	ap = an
	aq = ao
aj:
	et = m.G1
	if aq != 0 {
		goto ak
	}
	b3 = 1
al:
	if b3 != 0 {
		goto am
	}
	ar = ap
an:
	ex = m.G1
	if ex == 0 {
		goto ao
	}
	as = ar
	at = aq
	au = S
ap:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	a6 = as
ar:
	eG = m.G1
	if eG == 0 {
		goto as
	}
at:
	a7 = a6
	av = at
	aw = au
au:
	eI = m.G1
	if eI != 0 {
		goto av
	}
	a8 = base.B2i32(a7 != 3145728)
aw:
	eJ = m.G1
	if eJ == 0 {
		goto ax
	}
	ax = a8
	ay = a7
ay:
	eK = m.G1
	if eK == 0 {
		goto az
	}
	az = ax
	aA = ay
aA:
	eL = m.G1
	if aA != 0 {
		goto aB
	}
	cb = 1
aC:
	if cb != 0 {
		goto aD
	}
	aB = az
aE:
	eP = m.G1
	if eP == 0 {
		goto aF
	}
	aC = aB
	aD = aA
	aE = F
aG:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	ba = aC
aI:
	eY = m.G1
	if eY == 0 {
		goto aJ
	}
aK:
	bb = ba
	cg = aD
	ch = aE
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	aF = c
	aG = bb
aN:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	ci = aF
aP:
	e4 = m.G1
	if base.B2i32(e4 == 0)&base.B2i32(ci != aG) != 0 {
		T = g
		goto b
	}
aQ:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	cj = j
aS:
	T = cj
b:
	e6 = m.G1
	if e6 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 48
	co = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cp
	X = cA
	bc = cq
	U = cr
	Y = cs
	A = ct
	bd = cu
	B = cv
	aH = cw
	C = cx
	D = cy
	E = cz
	goto m
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = w
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = v
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 48
	m.StepsLeft = b
	return 0
n:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto o
p:
	be = m.G0
	aI = be - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = X
	aJ = be
	G = aI
	goto q
r:
	bg = 0
	cK = m.G1
	if cK == 2 {
		goto aU
	}
	Z = c
	bi = bg
aV:
	cR = m.G1
	if cR != 0 {
		goto aW
	}
	aK = 0
aX:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aY
	}
	bj = bg
aZ:
	if base.B2i32(cS == 0)|base.B2i32(bj == 0) != 0 {
		goto a0
	}
	aL = Z
a1:
	c2 = m.G1
	if c2 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	de = m.G1
	if de == 1 {
		k = c
		l = X
		n = aJ
		o = U
		p = Y
		q = A
		r = B
		s = aH
		t = C
		u = D
		v = E
		w = 0
		goto a
	}
	x = bm
	goto s
a3:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aK
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bm = 0
	goto d
aU:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Z = cP
	bi = cQ
	goto aV
aW:
	aK = bi
	goto aX
aY:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bj = cZ
	goto aZ
a0:
	m.StepsLeft = b - 1
	c0 = Fn4608(m, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a3
	}
	aL = c0
	goto a1
a2:
	if aL < 0 {
		aM = aK
		goto e
	}
	bk = aL & 16777215
	c3 = *(*int32)(unsafe.Add(a, _consts[49]))
	if c3 <= bk {
		aM = 0
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[50])))
	aM = c4
e:
	bm = aM
	goto d
t:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bn
	aa = base.B2i32(bn == 0)
	goto u
v:
	if aa != 0 {
		aN = aa
		aO = U
		goto f
	}
	bo = H & 3
	if bo != 0 {
		aN = bo
		aO = U
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	bp = base.B2i32(ab&31 == 5)
	if ab&31 == 5 {
		y = H
		aR = bp
		K = ab
		goto B
	}
	aN = bp
	aO = ab
f:
	aP = aN
	aQ = aO
	goto w
x:
	m.StepsLeft = b - 1
	di = Fn7669(m, H, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dj = m.G1
	if dj == bq {
		k = c
		l = H
		n = aP
		o = aQ
		p = Y
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = bq
		goto a
	}
	ac = di
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	br = dl
	goto A
C:
	ad = Y
	goto D
E:
	if ad != 0 {
		L = aR
		N = K
		V = ad
		goto Q
	}
	bs = 127
	bt = int32(uint32(K)>>22) & bs
	ae = base.B2i32(bt != bs)
	af = bt
	goto F
G:
	bu = do
	goto H
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 2) != 0 {
		goto a4
	}
	bv = af
a5:
	ag = bv
	goto J
a4:
	m.StepsLeft = b - 1
	dq = Fn4608(m, y)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = c
		l = y
		n = ae
		o = K
		p = af
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 2
		goto a
	}
	bv = dq
	goto a5
K:
	bw = y + 16
	bx = 0
	if ag < bx {
		aS = bx
		goto g
	}
	by = ag & 16777215
	dt = *(*int32)(unsafe.Add(a, _consts[49]))
	if dt <= by {
		aS = 0
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[50])))
	aS = du
g:
	dv = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dw&32 != 0 {
		goto a6
	}
	bz = bw
a7:
	ah = dv
	ai = bz
	aj = aS
	goto L
a6:
	dx = *(*int32)(unsafe.Add(a, uint32(bw)))
	bz = dx
	goto a7
M:
	m.StepsLeft = b - 1
	dz = Fn9543(m, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = c
		l = y
		n = ah
		o = ai
		p = aj
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 3
		goto a
	}
	aT = dz
	goto N
O:
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	bA = aT | dC&-3145729
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	bB = bA
	goto P
R:
	ak = y
	goto S
T:
	if ak != 0 {
		W = ak
		Q = L
		R = N
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x+12)))
	dF = base.B2i32(bC != 1)
	if bC != 1 {
		W = dF
		Q = L
		R = N
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(x+71))))
	bD = dG & 1
	if bD != 0 {
		W = bD
		Q = L
		R = N
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	O = dH
	goto U
V:
	bE = 0
	dJ = m.G1
	if dJ == 2 {
		goto a8
	}
	al = O
	bG = bE
a9:
	dQ = m.G1
	if dQ != 0 {
		goto ba
	}
	aU = 0
bb:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto bc
	}
	bH = bE
bd:
	if base.B2i32(dR == 0)|base.B2i32(bH == 0) != 0 {
		goto be
	}
	aV = al
bf:
	d1 = m.G1
	if d1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ed = m.G1
	if ed == 1 {
		k = c
		l = O
		n = L
		o = N
		p = V
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 4
		goto a
	}
	P = bK
	goto W
bh:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = al
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aU
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	bK = 0
	goto h
a8:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bF)))
	dP = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	al = dO
	bG = dP
	goto a9
ba:
	aU = bG
	goto bb
bc:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bH = dY
	goto bd
be:
	m.StepsLeft = b - 1
	dZ = Fn4608(m, al)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto bh
	}
	aV = dZ
	goto bf
bg:
	if aV < 0 {
		aW = aU
		goto i
	}
	bI = aV & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if d2 <= bI {
		aW = 0
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[50])))
	aW = d3
i:
	bK = aW
	goto h
X:
	bL = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ef = base.B2i32(bL != 1)
	if bL != 1 {
		W = O
		Q = ef
		R = P
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	bN = base.B2i32(bM&1 == 0)
	if bM&1 == 0 {
		f = O
		bQ = bN
		bR = P
		I = x
		goto ad
	}
	bO = bN
	goto Y
Z:
	eh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	am = eh
	goto aa
ab:
	m.StepsLeft = b - 1
	ej = Fn4645(m, c, am)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = c
		l = am
		n = Q
		o = R
		p = V
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 5
		goto a
	}
	bP = ej
	goto ac
ae:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aX = base.B2i32(bT <= bS)
	g = bS
	j = bT
	goto af
ag:
	if aX != 0 {
		T = g
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bU < j {
		T = g
		goto b
	}
	bV = 16
	aY = c + bV
	aZ = f + bV
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if en&32 != 0 {
		goto bi
	}
	a0 = aY
bj:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1&8192 != 0 {
		goto bk
	}
	bW = aZ
bl:
	if j != 0 {
		goto bm
	}
bn:
	b0 = 0
bo:
	if b0 != 0 {
		T = g
		goto b
	}
	an = a1 & 3145728
	ao = a1
	z = a0
	F = aY
	S = aZ
	J = bU
	goto ah
bi:
	eo = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = eo
	goto bj
bk:
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bW = ep
	goto bl
bm:
	a2 = a0
	a3 = bW
	bX = j
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	bY = eq - er
	if bY != 0 {
		b0 = bY
		goto bo
	}
	a4 = 1
	bZ = bX - a4
	if bZ != 0 {
		a2 = a2 + a4
		a3 = a3 + a4
		bX = bZ
		goto bp
	}
	goto bn
ai:
	if an != 0 {
		a7 = an
		av = ao
		aw = S
		goto au
	}
	b1 = 127
	b2 = int32(uint32(ao)>>22) & b1
	ap = b2
	aq = base.B2i32(b2 != b1)
	goto aj
ak:
	b3 = et
	goto al
am:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 6) != 0 {
		goto bq
	}
	b4 = ap
br:
	ar = b4
	goto an
bq:
	m.StepsLeft = b - 1
	ev = Fn4608(m, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		k = c
		l = f
		n = ap
		o = g
		p = j
		q = aq
		r = z
		s = I
		t = F
		u = S
		v = J
		w = 6
		goto a
	}
	b4 = ev
	goto br
ao:
	b5 = 0
	if ar < b5 {
		a5 = b5
		goto j
	}
	b6 = ar & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[49]))
	if ey <= b6 {
		a5 = 0
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[50])))
	a5 = ez
j:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eA&32 != 0 {
		goto bs
	}
	b7 = S
bt:
	eC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	as = a5
	at = eC
	au = b7
	goto ap
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(S)))
	b7 = eB
	goto bt
aq:
	m.StepsLeft = b - 1
	eE = Fn9543(m, au, at, as)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		k = c
		l = f
		n = as
		o = g
		p = j
		q = at
		r = z
		s = I
		t = F
		u = au
		v = J
		w = 7
		goto a
	}
	a6 = eE
	goto ar
as:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eH&-3145729 | a6
	goto at
av:
	a8 = f
	goto aw
ax:
	if a8 != 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = b8 & 3145728
	ay = b8
	goto ay
az:
	if ax != 0 {
		bb = ax
		cg = ay
		ch = F
		goto aL
	}
	b9 = 127
	ca = int32(uint32(ay)>>22) & b9
	az = ca
	aA = base.B2i32(ca != b9)
	goto aA
aB:
	cb = eL
	goto aC
aD:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 8) != 0 {
		goto bu
	}
	cc = az
bv:
	aB = cc
	goto aE
bu:
	m.StepsLeft = b - 1
	eN = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = c
		l = az
		n = aA
		o = g
		p = j
		q = av
		r = z
		s = I
		t = F
		u = aw
		v = J
		w = 8
		goto a
	}
	cc = eN
	goto bv
aF:
	cd = 0
	if aB < cd {
		a9 = cd
		goto k
	}
	ce = aB & 16777215
	eQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if eQ <= ce {
		a9 = 0
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[50])))
	a9 = eR
k:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eS&32 != 0 {
		goto bw
	}
	cf = F
bx:
	eU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = a9
	aD = eU
	aE = cf
	goto aG
bw:
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	cf = eT
	goto bx
aH:
	m.StepsLeft = b - 1
	eW = Fn9543(m, aE, aD, aC)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		k = c
		l = aC
		n = aD
		o = g
		p = j
		q = av
		r = z
		s = I
		t = aE
		u = aw
		v = J
		w = 9
		goto a
	}
	ba = eW
	goto aI
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ&-3145729 | ba
	goto aK
aM:
	if bb != 3145728 {
		T = g
		goto b
	}
	aF = z + J
	aG = j + z
	goto aN
aO:
	m.StepsLeft = b - 1
	e2 = Fn8960(m, I, z, aG, aF)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		k = aF
		l = aG
		n = cg
		o = g
		p = j
		q = av
		r = z
		s = I
		t = ch
		u = aw
		v = J
		w = 10
		goto a
	}
	ci = e2
	goto aP
aR:
	cj = g
	goto aS
aT:
	m.G0 = G + 16
	m.StepsLeft = b
	return T
}
func Fn10382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ck, cl, cm, cn, co, v, cp, cq, cr, cs, ct, E, F, aE, bm int32
	var ad, cu, cv, cw, cx, cy, cz, cA, f, cB, cC, bn, c, cD, bo, G int32
	var cE, cF, cG, cH, cI, H, cJ, cK, cL, cM, cN, q, I, J, bp, bq int32
	var cO, cP, cQ, cR, cS, cT, cU, ae, cV, cW, br, w, K, cX, cY, bs int32
	var bt, aF, L, N, cZ, af, aG, aH, c0, bu, c1, c2, bv, c3, bw, c4 int32
	var ag, c5, O, P, Q, c6, bx, c7, c8, by, bz, bA, c9, da, db, aI int32
	var dc, dd, de, aJ, aK, aL, aM, df, dg, dh, di, dj, dk, R, dl, dm int32
	var dn, bB, do, ah, dp, aN, dq, dr, ds, dt, du, S, dv, dw, dx, dy int32
	var dz, aO, aP, ai, bC, bD, dA, dB, dC, dD, dE, dF, dG, bE, dH, dI int32
	var aQ, bF, dJ, dK, dL, aR, aS, dM, bG, dN, dO, bH, dP, dQ, dR, dS int32
	var dT, dU, dV, T, dW, dX, dY, bI, bJ, dZ, d, d0, aj, bK, d1, d2 int32
	var ak, bL, d3, d4, d5, d6, bM, e, al, U, d7, d8, d9, aT, ea, am int32
	var eb, bN, o, aU, ec, ed, ee, bO, ef, r, bP, bQ, g, an, eg, bR int32
	var bS, bT, aV, eh, aW, ei, ej, ek, el, em, aX, en, eo, ep, ao, x int32
	var bU, eq, er, es, et, eu, ev, ew, bV, ex, ey, bW, y, ez, bX, eA int32
	var eB, s, eC, bY, bZ, eD, eE, aY, b0, ap, aZ, V, a0, b1, b2, eF int32
	var a1, eG, b3, a2, eH, eI, eJ, eK, eL, eM, a3, eN, eO, eP, b4, eQ int32
	var aq, eR, eS, ar, eT, b5, eU, eV, z, eW, b6, eX, b7, a4, b8, W int32
	var eY, A, B, eZ, as, at, e0, e1, e2, b9, t, au, e3, e4, a5, a6 int32
	var e5, e6, av, e7, ca, X, aw, e8, a7, a8, e9, fa, a9, fb, cb, Y int32
	var ax, fc, ba, bb, fd, fe, bc, ff, cc, Z, ay, fg, bd, be, fh, fi int32
	var bf, fj, cd, aa, az, fk, fl, fm, fn, ce, fo, fp, cf, cg, fq, fr int32
	var bg, fs, ft, fu, h, i, j, k, l, fv, fw, fx, fy, fz, fA, C int32
	var fB, fC, fD int32
	var fE, aA, bh, p, aB, aC, ch, aD, ci, bi, ab, u, fF, fG, bj, bk int64
	var fH, bl, fI, D, cj, n int64
	ac = 0
	ck = m.G1
	if ck == 2 {
		goto r
	}
	E = l0
	F = l1
	aE = ac
	bm = ac
	aA = 0
	ad = ac
s:
	cu = m.G1
	if cu == 2 {
		goto t
	}
	f = ac
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	c = bm
w:
	cD = m.G1
	bo = 0
	if base.B2i32(cD == bo)|base.B2i32(f == bo) != 0 {
		goto x
	}
	ah = aE
y:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	d = ad
A:
	d0 = m.G1
	if d0 == 0 {
		goto B
	}
	e = E
	al = F
	U = ah
	p = aA
C:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	aT = al
E:
	ea = m.G1
	if ea != 0 {
		goto F
	}
	am = base.B2i32(aT == 0)
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	o = am
	aU = U
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	g = o
	an = aU
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	aV = an
M:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	aq = aV
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	ar = aq
	aB = p
Q:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	z = ar
S:
	eW = m.G1
	if eW == 0 {
		goto T
	}
	W = z
	ab = aB
c:
	eY = m.G1
	if eY == 0 {
		goto U
	}
V:
	A = g
	B = W
	u = ab
b:
	eZ = m.G1
	if eZ == 0 {
		goto W
	}
	as = A
	at = B
X:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	e2 = m.G1
	if e2 == 0 {
		goto aa
	}
	t = as
	au = at
	bk = u
ab:
	e3 = m.G1
	if e3 == 0 {
		goto ac
	}
	a6 = au
ad:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	av = a6
d:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	X = t
	aw = av
	D = bk
ah:
	e8 = m.G1
	if e8 == 0 {
		goto ai
	}
	a8 = aw
aj:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	a9 = a8
j:
	fb = m.G1
	if fb == 0 {
		goto am
	}
	Y = X
	ax = a9
an:
	fc = m.G1
	if fc == 0 {
		goto ao
	}
	bb = ax
ap:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	bc = bb
k:
	ff = m.G1
	if ff == 0 {
		goto as
	}
	Z = Y
	ay = bc
at:
	fg = m.G1
	if fg == 0 {
		goto au
	}
	be = ay
av:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
ax:
	bf = be
l:
	fj = m.G1
	if fj == 0 {
		goto ay
	}
	aa = Z
	az = bf
az:
	fk = m.G1
	if fk == 0 {
		goto aA
	}
aB:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
e:
	fn = m.G1
	if fn == 0 {
		goto aD
	}
	cf = aa
	cg = az
	cj = D
aE:
	fq = m.G1
	if fq == 0 {
		goto aF
	}
	bg = e
aG:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 11) != 0 {
		goto aH
	}
aI:
	fu = m.G1
	if fu == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 28
	co = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fE = *(*int64)(unsafe.Add(a, uint32(v)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+4))
	E = cp
	F = ct
	aE = cq
	bm = cr
	aA = fE
	ad = cs
	goto s
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = l
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 28
	m.StepsLeft = b
	return 0
t:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	f = cA
	goto u
v:
	cC = m.G0
	bn = cC - 80
	m.G0 = bn
	c = bn
	goto w
x:
	G = 0
	cE = m.G1
	if cE == 2 {
		goto aK
	}
	q = F
	I = G
	J = G
	bp = G
	bq = G
aL:
	cO = m.G1
	if cO == 2 {
		goto aM
	}
	ae = G
aN:
	cV = m.G1
	if cV == 0 {
		goto aO
	}
	w = bp
	K = bq
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aF = I
	L = J
	N = w
aR:
	cZ = m.G1
	if cZ == 0 {
		goto aS
	}
	aH = aF
aT:
	c0 = m.G1
	bu = 0
	if base.B2i32(c0 == bu)|base.B2i32(ae == bu) != 0 {
		goto aU
	}
aV:
	c2 = m.G1
	if c2 == 0 {
		goto aW
	}
	bv = aH
aX:
	c3 = m.G1
	if c3 == 0 {
		goto aY
	}
	O = bv
	P = L
	Q = N
f:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(ae == 1) != 0 {
		goto aZ
	}
a0:
	c8 = m.G1
	if c8 == 0 {
		goto a1
	}
	by = O
	bz = P
	bA = Q
a2:
	c9 = m.G1
	if c9 == 0 {
		goto a3
	}
	aI = by
a4:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(ae == 2) != 0 {
		goto a5
	}
a6:
	de = m.G1
	if de == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	do = m.G1
	if do == 1 {
		h = E
		i = F
		j = aE
		n = aA
		k = ad
		l = 0
		goto a
	}
	ah = bB
	goto y
aK:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	q = cJ
	I = cK
	J = cN
	bp = cL
	bq = cM
	goto aL
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aM
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aK
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bB = 0
	goto m
aM:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ae = cU
	goto aN
aO:
	cW = m.G0
	br = cW - 16
	m.G0 = br
	w = base.B2i32(q == 0)
	K = br
	goto aP
aQ:
	if w != 0 {
		O = I
		P = J
		Q = w
		goto f
	}
	if q&3 != 0 {
		O = I
		P = J
		Q = w
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if cY&31 != 12 {
		O = I
		P = J
		Q = w
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bt = bs & -2
	aF = bt
	L = bs
	N = bt
	goto aR
aS:
	af = aF
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 27871152 {
		bv = af
		goto aX
	}
	aG = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aG != 0 {
		af = aG
		goto a8
	}
	aH = aG
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5123(m, N, 27871152)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aJ = aH
		aK = L
		aL = N
		aM = 0
		goto g
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bw = q + 20
	if L&1 == 0 {
		goto a9
	}
	ag = bw
ba:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+28))))
	if c5&14336 == 6144 {
		by = ag
		bz = L
		bA = N
		goto a2
	}
	m.G0 = K + 16
	bB = ag
	goto m
a9:
	c4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	ag = c4
	goto ba
aZ:
	m.StepsLeft = b - 1
	Fn5124(m, q, 25267468)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c7 = m.G1
	if c7 == bx {
		aJ = O
		aK = P
		aL = Q
		aM = bx
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	da = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	db = Fn7626(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	aI = da
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5083(m, aI, 25386964, K)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aJ = aI
		aK = bz
		aL = bA
		aM = 2
		goto g
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aN = 0
	dq = m.G1
	if dq == 2 {
		goto bb
	}
	aO = E
	aP = 32
	ai = 27871152
	bC = aN
	bD = aN
bc:
	dA = m.G1
	if dA == 2 {
		goto bd
	}
	bE = aN
be:
	dH = m.G1
	if dH == 0 {
		goto bf
	}
	aR = bC
	aS = bD
bg:
	dM = m.G1
	bG = 0
	if base.B2i32(dM == bG)|base.B2i32(bE == bG) != 0 {
		goto bh
	}
	bH = ai
bi:
	dP = m.G1
	if dP == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bJ = 1
	dZ = m.G1
	if dZ == bJ {
		h = E
		i = F
		j = ah
		n = aA
		k = ad
		l = bJ
		goto a
	}
	d = bI
	goto A
bb:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aO = dv
	aP = dw
	ai = dx
	bC = dz
	bD = dy
	goto bc
bk:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aR
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	bI = 0
	goto n
bd:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bE = dG
	goto be
bf:
	dI = m.G0
	aQ = dI - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	bF = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bF
	dJ = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+328)))
	aR = dL
	aS = aQ
	goto bg
bh:
	m.StepsLeft = b - 1
	dN = Fn5660(m, aR, aO, aP, ai)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto bk
	}
	bH = dN
	goto bi
bj:
	m.G0 = aS + 16
	bI = bH
	goto n
B:
	aj = d + 20
	bK = d + 16
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if d1&1 == 0 {
		goto bl
	}
	ak = aj
bm:
	*(*int64)(unsafe.Add(a, uint32(ak))) = 1
	*(*int32)(unsafe.Add(a, uint32(ak+20))) = 2
	bL = ak + 28
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	d4 = d3&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bL))) = uint16(d4)
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if d5&1 == 0 {
		goto bn
	}
	bM = aj
bo:
	bh = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	e = bM
	al = c + 16
	U = c + 48
	p = bh
	goto C
bl:
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = d2
	goto bm
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bM = d6
	goto bo
D:
	m.StepsLeft = b - 1
	d8 = Fn10380(m, al, U)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		h = e
		i = al
		j = U
		n = p
		k = d
		l = 2
		goto a
	}
	aT = d8
	goto E
F:
	am = aT
	goto G
H:
	if am != 0 {
		cf = am
		cg = U
		cj = p
		goto aE
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = bN
	aU = base.B2i32(bN == 0)
	goto I
J:
	if aU != 0 {
		r = o
		goto h
	}
	if o&3 != 0 {
		r = o
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(o)))
	if ed&31 != 15 {
		r = o
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bO = base.B2i32(ee == 3)
	if bO == 0 {
		goto bp
	}
	ef = *(*int32)(unsafe.Add(a, uint32(o+12)))
	r = ef
h:
	bP = 0
	bQ = base.B2i32(r&1 == bP)
	if bQ == bP {
		goto bq
	}
	g = r
	an = base.B2i32(r == 0)
	goto K
bp:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o)
	A = o
	B = bO
	u = p
	goto b
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(r)
	A = r
	B = bQ
	u = p
	goto b
L:
	if an != 0 {
		W = an
		ab = p
		goto c
	}
	bR = g & 2
	if bR != 0 {
		W = bR
		ab = p
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = base.B2i32(bS&31 != 10)
	if bS&31 != 10 {
		W = bT
		ab = p
		goto c
	}
	aV = bT
	goto M
N:
	aW = 0
	ei = m.G1
	if ei == 2 {
		goto br
	}
	ao = g
	x = aW
	bU = aW
bs:
	eq = m.G1
	if eq == 2 {
		goto bt
	}
	bV = aW
bu:
	ex = m.G1
	if ex == 0 {
		goto bv
	}
	y = bU
bw:
	ez = m.G1
	bX = 0
	if base.B2i32(ez == bX)|base.B2i32(bV == bX) != 0 {
		goto bx
	}
	s = ao
by:
	eC = m.G1
	if eC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eQ = m.G1
	if eQ == 1 {
		h = e
		i = g
		j = aV
		n = p
		k = d
		l = 3
		goto a
	}
	aq = b4
	goto O
br:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aX)))
	eo = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ao = en
	x = ep
	bU = eo
	goto bs
bA:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ao
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = y
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	b4 = 0
	goto o
bt:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bV = ew
	goto bu
bv:
	ey = m.G0
	bW = ey - 16
	m.G0 = bW
	y = bW
	goto bw
bx:
	m.StepsLeft = b - 1
	eA = Fn7674(m, ao)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto bA
	}
	s = eA
	goto by
bz:
	if s&1 != 0 {
		goto bB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if bZ&16384 == 0 {
		goto bC
	}
	aY = s + 12
	b0 = int32(uint32(bZ)>>15) & 511
bD:
	ap = aY
	aZ = b0<<2 + aY
bE:
	V = aZ
	a0 = ap - aZ
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(ap) {
		goto bG
	}
	b1 = 4
	b2 = V - b1
	eF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if eF == 0 {
		V = b2
		a0 = a0 + b1
		goto bF
	}
bG:
	if V == ap {
		goto bH
	}
	eG = *(*int32)(unsafe.Add(a, uint32(V-4)))
	b3 = base.I32_clz(eG)
	if x != 0 {
		goto bI
	}
bJ:
	a2 = 0 - (a0 + int32(uint32(b3)>>3))
p:
	m.G0 = y + 16
	b4 = a2
	goto o
bB:
	bY = s >> 31
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = s>>1 ^ bY - bY
	ap = y + 12
	aZ = y + 16
	goto bE
bC:
	eD = *(*int32)(unsafe.Add(a, uint32(s+16)))
	eE = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aY = eD
	b0 = eE
	goto bD
bH:
	a1 = 0
	if x == a1 {
		a2 = a1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	a2 = a1
	goto p
bI:
	*(*int32)(unsafe.Add(a, uint32(x))) = b3 & 7
	goto bJ
P:
	eS = base.B2i32(8 < uint32(aq))
	if 8 < uint32(aq) {
		W = eS
		ab = p
		goto c
	}
	ar = c + 72
	aB = 1
	goto Q
R:
	b5 = 1
	m.StepsLeft = b - 1
	eU = Fn4246(m, g, ar, b5, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == b5 {
		h = e
		i = g
		j = ar
		n = aB
		k = d
		l = 4
		goto a
	}
	z = eU
	goto S
T:
	switch z + 1 {
	case 0:
		goto bK
	case 1:
		b8 = z
		bi = aB
		goto q
	default:
	}
	eX = base.B2i32(z != 1)
	if z != 1 {
		a4 = eX
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+72))
	b7 = base.B2i32(4611686018427387903 < uint64(aD))
	if 4611686018427387903 < uint64(aD) {
		a4 = b7
		goto i
	}
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD<<(uint(ci)%64) | ci
	A = g
	B = b7
	u = aD
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bi
	A = g
	B = b8
	u = bi
	goto b
i:
	b8 = a4
	bi = base.I64_extend_i32_u(g)
	goto q
bK:
	aC = *(*int64)(unsafe.Add(a, uint32(c)+72))
	b6 = base.B2i32(4611686018427387904 < uint64(aC))
	if 4611686018427387904 < uint64(aC) {
		a4 = b6
		goto i
	}
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ch - aC<<(uint(ch)%64)
	A = g
	B = b6
	u = aC
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g)
	goto V
W:
	fF = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = fG
	as = c + 32
	at = c + 8
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10394(m, as, at, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		h = e
		i = as
		j = at
		n = u
		k = d
		l = 5
		goto a
	}
	goto Z
aa:
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	b9 = base.I32_wrap_i64(bj)
	t = b9
	au = b9 & 1
	bk = bj
	goto ab
ac:
	if au != 0 {
		av = au
		goto d
	}
	e4 = base.B2i32(t == 0)
	if t == 0 {
		av = e4
		goto d
	}
	a5 = t & 2
	if a5 != 0 {
		av = a5
		goto d
	}
	a6 = a5
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5653(m, d, t)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = e
		i = t
		j = a6
		n = bk
		k = d
		l = 6
		goto a
	}
	goto af
ag:
	fH = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	bl = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 2
	fI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = fI
	ca = base.I32_wrap_i64(bl)
	X = ca
	aw = base.B2i32(ca == 0)
	D = bl
	goto ah
ai:
	if aw != 0 {
		a9 = aw
		goto j
	}
	a7 = X & 3
	if a7 != 0 {
		a9 = a7
		goto j
	}
	a8 = a7
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5653(m, d, X)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		h = e
		i = X
		j = a8
		n = D
		k = d
		l = 7
		goto a
	}
	goto al
am:
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Y = cb
	ax = base.B2i32(cb == 0)
	goto an
ao:
	if ax != 0 {
		bc = ax
		goto k
	}
	ba = Y & 3
	if ba != 0 {
		bc = ba
		goto k
	}
	bb = ba
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5653(m, d, Y)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		h = e
		i = Y
		j = bb
		n = D
		k = d
		l = 8
		goto a
	}
	goto ar
as:
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Z = cc
	ay = base.B2i32(cc == 0)
	goto at
au:
	if ay != 0 {
		bf = ay
		goto l
	}
	bd = Z & 3
	if bd != 0 {
		bf = bd
		goto l
	}
	be = bd
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5653(m, d, Z)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = e
		i = Z
		j = be
		n = D
		k = d
		l = 9
		goto a
	}
	goto ax
ay:
	cd = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aa = cd
	az = base.B2i32(cd == 0)
	goto az
aA:
	if az != 0 {
		goto e
	}
	if aa&3 != 0 {
		goto e
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5653(m, d, aa)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		h = e
		i = aa
		j = az
		n = D
		k = d
		l = 10
		goto a
	}
	goto e
aD:
	ce = e + 28
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	fp = fo&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(fp)
	m.G0 = c + 80
	m.StepsLeft = b
	return d
aF:
	fr = *(*int32)(unsafe.Add(a, _consts[19]))
	bg = fr
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5083(m, bg, 25213526, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = bg
		i = cf
		j = cg
		n = cj
		k = d
		l = 11
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cm, dI, dJ, dK, dL, dM, s, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, cn, bN, t, y, f, e, d, al, bO, co, dX, dY, dZ, d0, d1 int32
	var d2, d3, g, d4, d5, U, d6, cp, d7, c, am, d8, cq, cr, cs, an int32
	var d9, ct, ao, ea, eb, ec, ed, ee, F, ef, eg, eh, ei, ej, ek, bP int32
	var G, ap, cu, aq, ar, el, em, en, eo, ep, eq, er, V, es, et, as int32
	var at, z, eu, cv, ev, ew, cw, ex, ey, au, ez, cx, eA, eB, bQ, cy int32
	var eC, eD, cz, cA, eE, av, aw, ax, eF, eG, eH, W, eI, bR, eJ, eK int32
	var ay, eL, eM, eN, az, eO, cB, aA, aB, aC, aD, aE, eP, eQ, eR, eS int32
	var eT, eU, H, eV, eW, eX, cC, eY, bS, eZ, I, X, e0, e1, cD, e2 int32
	var cE, bT, cF, e3, aF, aG, e4, cG, e5, e6, e7, bU, e8, cH, J, e9 int32
	var bV, q, fa, aH, fb, cI, cJ, cK, bW, fc, aI, fd, fe, ff, fg, fh int32
	var K, fi, fj, fk, fl, fm, fn, bX, L, aJ, cL, aK, aL, fo, fp, fq int32
	var fr, fs, ft, fu, Y, fv, fw, aM, aN, A, fx, cM, fy, fz, cN, fA int32
	var fB, aO, fC, cO, fD, fE, bY, cP, fF, fG, cQ, cR, fH, aP, aQ, aR int32
	var fI, fJ, fK, Z, fL, bZ, fM, fN, aS, fO, fP, fQ, aT, fR, cS, aU int32
	var aV, aW, aX, aY, fS, fT, fU, fV, fW, fX, N, fY, fZ, f0, cT, f1 int32
	var cU, aZ, w, f2, aa, f3, f4, f5, f6, cV, ab, f7, cW, r, cX, f8 int32
	var a0, B, f9, a1, ga, cY, cZ, c0, b0, gb, a2, gc, gd, ge, gf, gg int32
	var O, gh, gi, gj, gk, gl, gm, b1, P, a3, c1, a4, a5, gn, gp, gq int32
	var gr, gs, gt, gu, ac, gv, gw, a6, a7, C, gx, c2, gy, gz, c3, gA int32
	var gB, a8, gC, c4, gD, gE, b2, c5, gF, gG, c6, c7, gH, a9, ba, bb int32
	var gI, gJ, gK, ad, gL, b3, gM, gN, bc, gO, gP, gQ, bd, gR, c8, be int32
	var bf, bg, bh, bi, gS, gT, gU, gV, gW, gX, Q, gY, gZ, g0, c9, g1 int32
	var da, bj, x, g2, ae, g3, g4, g5, g6, db, af, g7, dc, dd, de, df int32
	var D, ag, g8, bk, g9, bl, ha, dg, dh, di, b4, hb, bm, hc, hd, he int32
	var hf, hg, R, hh, hi, hj, hk, hl, hm, b5, S, bn, dj, bo, bp, hn int32
	var ho, hp, hq, hr, hs, ht, ah, hu, hv, bq, br, E, hw, dk, hx, hy int32
	var dl, hz, hA, bs, hB, dm, hC, hD, b6, dn, hE, hF, do, dp, hG, bt int32
	var bu, bv, hH, hI, hJ, ai, hK, b7, hL, hM, bw, hN, hO, hP, bx, hQ int32
	var dq, by, bz, bA, bB, bC, hR, hS, hT, hU, hV, hW, T, hX, hY, hZ int32
	var dr, h0, ds, bD, v, h1, aj, h2, h3, h4, h5, dt, ak, h6, du, dv int32
	var dw, dx, bE, b8, bF, h7, bG, h8, bH, h9, ia, ib, b9, ic, id, dy int32
	var dz, dA, bI, bJ, ie, bK, ig, ih, ii, ca, ij, cb, cc, cd, ce, cf int32
	var ik, il, bL, im, in, io, dB, cg, ch, ci, cj, ck, ip, iq, bM, ir int32
	var is, it, dC, dD, dE, dF, dG, dH, iu, iv, cl, iw, ix, iy, h, i int32
	var j, k, l, n, o, p, iz, iA, iB, iC, iD, iE, u, iF, iG, iH int32
	var iI, iJ, iK int64
	cm = 0
	dI = m.G1
	if dI == 2 {
		goto r
	}
	cn = l0
	bN = l1
	t = l2
	y = l3
	f = l4
	e = l5
	d = l6
	al = l7
	bO = l8
	co = cm
s:
	dX = m.G1
	if dX == 2 {
		goto t
	}
	g = cm
u:
	d4 = m.G1
	if d4 == 0 {
		goto v
	}
	c = cn
	am = co
w:
	d8 = m.G1
	if d8 == 0 {
		goto x
	}
	an = am
y:
	d9 = m.G1
	ct = 0
	if base.B2i32(d9 == ct)|base.B2i32(g == ct) != 0 {
		goto z
	}
	bS = t
A:
	eZ = m.G1
	if eZ == 0 {
		bT = bS
		cF = an
		goto B
	}
	I = bS
	X = an
f:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	cE = I
D:
	bT = cE
	cF = X
B:
	e3 = m.G1
	if e3 == 0 {
		goto E
	}
	aF = bT
	aG = cF
F:
	e4 = m.G1
	if aG != 0 {
		goto G
	}
	cG = 1
H:
	if cG != 0 {
		goto I
	}
	J = aF
J:
	e9 = m.G1
	if e9 == 0 {
		goto K
	}
	bV = y
	q = aG
L:
	fa = m.G1
	if fa == 0 {
		goto M
	}
	aH = bV
N:
	fb = m.G1
	if fb == 0 {
		goto O
	}
	bW = aH
P:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	cU = f
R:
	aZ = bW
	w = cU
g:
	f2 = m.G1
	if f2 != 0 {
		goto S
	}
	aa = base.B2i32(w&1 == 0)
T:
	f3 = m.G1
	if aa|f3 != 0 {
		goto U
	}
	ab = w >> 1
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	cW = aa
X:
	r = cW
	cX = ab
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	a0 = J
	B = cX
aa:
	f9 = m.G1
	if f9 == 0 {
		goto ab
	}
	a1 = a0
ac:
	ga = m.G1
	if ga == 0 {
		goto ad
	}
	b0 = a1
ae:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
	da = e
ag:
	bj = b0
	x = da
h:
	g2 = m.G1
	if g2 != 0 {
		goto ah
	}
	ae = base.B2i32(x&1 == 0)
ai:
	g3 = m.G1
	if ae|g3 != 0 {
		goto aj
	}
	af = x >> 1
ak:
	g7 = m.G1
	if g7 == 0 {
		goto al
	}
	dd = ae
	de = B
am:
	df = dd
	D = de
	ag = af
an:
	g8 = m.G1
	if g8 != 0 {
		goto ao
	}
	bk = base.B2i32(d == 2)
ap:
	g9 = m.G1
	if g9 == 0 {
		goto aq
	}
	bl = bk
ar:
	ha = m.G1
	if ha == 0 {
		goto as
	}
	b4 = bl
at:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
	ds = d
av:
	bD = b4
	v = ds
i:
	h1 = m.G1
	if h1 != 0 {
		goto aw
	}
	aj = base.B2i32(v&1 == 0)
ax:
	h2 = m.G1
	if aj|h2 != 0 {
		goto ay
	}
	ak = v >> 1
az:
	h6 = m.G1
	if h6 == 0 {
		goto aA
	}
	dv = aj
	dw = D
aB:
	dx = dv
	bE = dw
	b8 = ak
	bF = v
aC:
	h7 = m.G1
	if h7 == 0 {
		goto aD
	}
	bG = dx
aE:
	h8 = m.G1
	if h8 == 0 {
		goto aF
	}
	bH = bG
aG:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(g == 9) != 0 {
		goto aH
	}
	b9 = bH
aI:
	ic = m.G1
	if ic != 0 {
		goto aJ
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dy = b9 | 448
	dz = id
aK:
	dA = b9
	bI = dy
	bJ = dz
aL:
	ie = m.G1
	if ie == 0 {
		goto aM
	}
	bK = dA
aN:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 10) != 0 {
		goto aO
	}
	ca = bJ
aP:
	ij = m.G1
	if ij == 0 {
		goto aQ
	}
	cb = bK
	cc = r
	cd = ca
	ce = bI
	cf = bF
aR:
	ik = m.G1
	if ik == 0 {
		goto aS
	}
	bL = c
aT:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(g == 11) != 0 {
		goto aU
	}
aV:
	io = m.G1
	if io == 0 {
		goto aW
	}
	dB = bL
	cg = cb
	ch = cc
	ci = cd
	cj = ce
	ck = cf
aX:
	ip = m.G1
	if ip == 0 {
		goto aY
	}
	bM = dB
aZ:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(g == 12) != 0 {
		goto a0
	}
a1:
	it = m.G1
	if it == 0 {
		goto a2
	}
	dC = bM
	dD = cg
	dE = ch
	dF = ci
	dG = cj
	dH = ck
a3:
	iu = m.G1
	if iu == 0 {
		goto a4
	}
	cl = dC
a5:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(g == 13) != 0 {
		goto a6
	}
a7:
	iy = m.G1
	if iy == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 40
	dM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cn = dN
	bN = dW
	t = dO
	y = dP
	f = dQ
	e = dR
	d = dS
	al = dT
	bO = dU
	co = dV
	goto s
a:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = p
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = o
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 40
	m.StepsLeft = b
	return 0
t:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	g = d3
	goto u
v:
	d5 = m.G0
	U = d5 + -64
	m.G0 = U
	d6 = 448
	*(*uint16)(unsafe.Add(a, uint32(U)+60)) = uint16(d6)
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = cp
	d7 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(U)+52)) = d7
	c = U
	am = base.B2i32(t == cp)
	goto w
x:
	if am != 0 {
		I = t
		X = am
		goto f
	}
	cq = t & 3
	if cq != 0 {
		I = t
		X = cq
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	cs = base.B2i32(cr&31 != 5)
	if cr&31 != 5 {
		I = t
		X = cs
		goto f
	}
	an = cs
	goto y
z:
	ao = 0
	ea = m.G1
	if ea == 2 {
		goto a9
	}
	bP = t
	G = 10
	ap = 1
	cu = ao
	aq = ao
	ar = ao
ba:
	el = m.G1
	if el == 2 {
		goto bb
	}
	V = ao
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	at = bP
	z = cu
be:
	eu = m.G1
	cv = 0
	if base.B2i32(eu == cv)|base.B2i32(V == cv) != 0 {
		goto bf
	}
	cw = at
bg:
	ex = m.G1
	if ex == 0 {
		goto bh
	}
	au = cw
bi:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(V == 1) != 0 {
		goto bj
	}
bk:
	eB = m.G1
	if eB == 0 {
		goto bl
	}
	av = au
	aw = aq
	ax = ar
bm:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(V == 2) != 0 {
		goto bn
	}
	W = av
bo:
	eI = m.G1
	if eI != 0 {
		goto bp
	}
	bR = base.B2i32(ap == 0)
bq:
	eJ = m.G1
	if eJ == 0 {
		goto br
	}
	ay = W
bs:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(V == 3) != 0 {
		goto bt
	}
bu:
	eN = m.G1
	if eN == 0 {
		goto bv
	}
	az = ay
j:
	eO = m.G1
	if eO == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eY = m.G1
	if eY == 1 {
		h = c
		i = t
		j = y
		k = f
		l = e
		n = d
		o = an
		p = 0
		goto a
	}
	bS = cC
	goto A
a9:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 24
	ee = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(F)))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bP = ef
	G = ek
	ap = eg
	cu = eh
	aq = ei
	ar = ej
	goto ba
b:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aE
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aD
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	cC = 0
	goto k
bb:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	V = er
	goto bc
bd:
	et = m.G0
	as = et - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bP
	at = as + 12
	z = as
	goto be
bf:
	m.StepsLeft = b - 1
	ev = Fn9619(m, at)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		aA = at
		aB = G
		aC = aq
		aD = ar
		aE = 0
		goto b
	}
	cw = ev
	goto bg
bh:
	ey = *(*int32)(unsafe.Add(a, uint32(z)+12))
	au = ey
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn9624(m, au)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eA = m.G1
	if eA == cx {
		aA = au
		aB = G
		aC = aq
		aD = ar
		aE = cx
		goto b
	}
	goto bk
bl:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = bQ + 16
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if eC&32 != 0 {
		goto bx
	}
	cz = cy
by:
	if ap != 0 {
		goto bz
	}
	cA = z + 8
bA:
	eE = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	av = eE
	aw = cz
	ax = cA
	goto bm
bx:
	eD = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = eD
	goto by
bz:
	cA = 0
	goto bA
bn:
	m.StepsLeft = b - 1
	eG = Fn4255(m, aw, av, ax, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aA = av
		aB = G
		aC = aw
		aD = ax
		aE = 2
		goto b
	}
	W = eG
	goto bo
bp:
	bR = G
	goto bq
br:
	if bR != 0 {
		az = W
		goto j
	}
	if W != 2 {
		az = W
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ay = eK
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4262(m, ay)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aA = ay
		aB = bR
		aC = aw
		aD = ax
		aE = 3
		goto b
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.G0 = z + 16
	if az == 2 {
		goto bB
	}
	cB = az
bC:
	cC = cB
	goto k
bB:
	cB = 1
	goto bC
C:
	m.StepsLeft = b - 1
	e1 = Fn7674(m, I)
	a = m.M
	b = m.StepsLeft
	cD = 1
	e2 = m.G1
	if e2 == cD {
		h = c
		i = I
		j = y
		k = f
		l = e
		n = d
		o = X
		p = cD
		goto a
	}
	cE = e1
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bT
	aF = 512
	aG = base.B2i32(y == 2)
	goto F
G:
	cG = e4
	goto H
I:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 2) != 0 {
		goto bD
	}
	bU = aF
bE:
	e8 = m.G1
	if e8 != 0 {
		goto bF
	}
	cH = bU << 9 & 7680
bG:
	J = cH
	goto J
bD:
	m.StepsLeft = b - 1
	e6 = Fn10475(m, y)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = c
		i = aF
		j = y
		k = f
		l = e
		n = d
		o = aG
		p = 2
		goto a
	}
	bU = e6
	goto bE
bF:
	cH = bU
	goto bG
K:
	bV = 8192
	q = base.B2i32(f == 2)
	goto L
M:
	if q != 0 {
		r = bV
		cX = f
		goto Y
	}
	aH = base.B2i32(f == 0)
	goto N
O:
	if aH != 0 {
		aZ = aH
		w = f
		goto g
	}
	cI = f & 3
	if cI != 0 {
		aZ = cI
		w = f
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	cK = base.B2i32(cJ&31 != 5)
	if cJ&31 != 5 {
		aZ = cK
		w = f
		goto g
	}
	bW = cK
	goto P
Q:
	aI = 0
	fd = m.G1
	if fd == 2 {
		goto bH
	}
	bX = f
	L = 10
	aJ = 1
	cL = aI
	aK = aI
	aL = aI
bI:
	fo = m.G1
	if fo == 2 {
		goto bJ
	}
	Y = aI
bK:
	fv = m.G1
	if fv == 0 {
		goto bL
	}
	aN = bX
	A = cL
bM:
	fx = m.G1
	cM = 0
	if base.B2i32(fx == cM)|base.B2i32(Y == cM) != 0 {
		goto bN
	}
	cN = aN
bO:
	fA = m.G1
	if fA == 0 {
		goto bP
	}
	aO = cN
bQ:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(Y == 1) != 0 {
		goto bR
	}
bS:
	fE = m.G1
	if fE == 0 {
		goto bT
	}
	aP = aO
	aQ = aK
	aR = aL
bU:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(Y == 2) != 0 {
		goto bV
	}
	Z = aP
bW:
	fL = m.G1
	if fL != 0 {
		goto bX
	}
	bZ = base.B2i32(aJ == 0)
bY:
	fM = m.G1
	if fM == 0 {
		goto bZ
	}
	aS = Z
b0:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(Y == 3) != 0 {
		goto b1
	}
b2:
	fQ = m.G1
	if fQ == 0 {
		goto b3
	}
	aT = aS
l:
	fR = m.G1
	if fR == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f1 = m.G1
	if f1 == 1 {
		h = c
		i = J
		j = bW
		k = f
		l = e
		n = d
		o = q
		p = 3
		goto a
	}
	cU = cT
	goto R
bH:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(K)))
	fj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bX = fi
	L = fn
	aJ = fj
	cL = fk
	aK = fl
	aL = fm
	goto bI
c:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = aY
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aX
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	cT = 0
	goto m
bJ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	Y = fu
	goto bK
bL:
	fw = m.G0
	aM = fw - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bX
	aN = aM + 12
	A = aM
	goto bM
bN:
	m.StepsLeft = b - 1
	fy = Fn9619(m, aN)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		aU = aN
		aV = L
		aW = aK
		aX = aL
		aY = 0
		goto c
	}
	cN = fy
	goto bO
bP:
	fB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aO = fB
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn9624(m, aO)
	a = m.M
	b = m.StepsLeft
	cO = 1
	fD = m.G1
	if fD == cO {
		aU = aO
		aV = L
		aW = aK
		aX = aL
		aY = cO
		goto c
	}
	goto bS
bT:
	bY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cP = bY + 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+1)))
	if fF&32 != 0 {
		goto b5
	}
	cQ = cP
b6:
	if aJ != 0 {
		goto b7
	}
	cR = A + 8
b8:
	fH = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	aP = fH
	aQ = cQ
	aR = cR
	goto bU
b5:
	fG = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fG
	goto b6
b7:
	cR = 0
	goto b8
bV:
	m.StepsLeft = b - 1
	fJ = Fn4255(m, aQ, aP, aR, 0, L, 7)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		aU = aP
		aV = L
		aW = aQ
		aX = aR
		aY = 2
		goto c
	}
	Z = fJ
	goto bW
bX:
	bZ = L
	goto bY
bZ:
	if bZ != 0 {
		aT = Z
		goto l
	}
	if Z != 2 {
		aT = Z
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aS = fN
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4262(m, aS)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aU = aS
		aV = bZ
		aW = aQ
		aX = aR
		aY = 3
		goto c
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.G0 = A + 16
	if aT == 2 {
		goto b9
	}
	cS = aT
ca:
	cT = cS
	goto m
b9:
	cS = 1
	goto ca
S:
	aa = aZ
	goto T
U:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(g == 4) != 0 {
		goto cb
	}
	cV = w
cc:
	ab = cV
	goto V
cb:
	m.StepsLeft = b - 1
	f5 = Fn7454(m, w)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		h = c
		i = J
		j = aa
		k = w
		l = e
		n = d
		o = q
		p = 4
		goto a
	}
	cV = f5
	goto cc
W:
	if 32 <= uint32(ab) {
		cb = J
		cc = aa
		cd = ab
		ce = e
		cf = d
		goto aR
	}
	cW = ab << 13
	goto X
Z:
	a0 = base.B2i32(e == 2)
	B = J | r
	goto aa
ab:
	if a0 != 0 {
		df = a0
		D = B
		ag = e
		goto an
	}
	a1 = base.B2i32(e == 0)
	goto ac
ad:
	if a1 != 0 {
		bj = a1
		x = e
		goto h
	}
	cY = e & 3
	if cY != 0 {
		bj = cY
		x = e
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = base.B2i32(cZ&31 != 5)
	if cZ&31 != 5 {
		bj = c0
		x = e
		goto h
	}
	b0 = c0
	goto ae
af:
	a2 = 0
	gc = m.G1
	if gc == 2 {
		goto cd
	}
	b1 = e
	P = 10
	a3 = 1
	c1 = a2
	a4 = a2
	a5 = a2
ce:
	gn = m.G1
	if gn == 2 {
		goto cf
	}
	ac = a2
cg:
	gv = m.G1
	if gv == 0 {
		goto ch
	}
	a7 = b1
	C = c1
ci:
	gx = m.G1
	c2 = 0
	if base.B2i32(gx == c2)|base.B2i32(ac == c2) != 0 {
		goto cj
	}
	c3 = a7
ck:
	gA = m.G1
	if gA == 0 {
		goto cl
	}
	a8 = c3
cm:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(ac == 1) != 0 {
		goto cn
	}
co:
	gE = m.G1
	if gE == 0 {
		goto cp
	}
	a9 = a8
	ba = a4
	bb = a5
cq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(ac == 2) != 0 {
		goto cr
	}
	ad = a9
cs:
	gL = m.G1
	if gL != 0 {
		goto ct
	}
	b3 = base.B2i32(a3 == 0)
cu:
	gM = m.G1
	if gM == 0 {
		goto cv
	}
	bc = ad
cw:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(ac == 3) != 0 {
		goto cx
	}
cy:
	gQ = m.G1
	if gQ == 0 {
		goto cz
	}
	bd = bc
n:
	gR = m.G1
	if gR == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = m.G1
	if g1 == 1 {
		h = c
		i = b0
		j = r
		k = B
		l = e
		n = d
		o = q
		p = 5
		goto a
	}
	da = c9
	goto ag
cd:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 24
	gg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(O)))
	gi = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b1 = gh
	P = gm
	a3 = gi
	c1 = gj
	a4 = gk
	a5 = gl
	goto ce
d:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = bi
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bh
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 24
	c9 = 0
	goto o
cf:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	ac = gu
	goto cg
ch:
	gw = m.G0
	a6 = gw - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = b1
	a7 = a6 + 12
	C = a6
	goto ci
cj:
	m.StepsLeft = b - 1
	gy = Fn9619(m, a7)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		be = a7
		bf = P
		bg = a4
		bh = a5
		bi = 0
		goto d
	}
	c3 = gy
	goto ck
cl:
	gB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a8 = gB
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn9624(m, a8)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	gD = m.G1
	if gD == c4 {
		be = a8
		bf = P
		bg = a4
		bh = a5
		bi = c4
		goto d
	}
	goto co
cp:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c5 = b2 + 16
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	if gF&32 != 0 {
		goto cB
	}
	c6 = c5
cC:
	if a3 != 0 {
		goto cD
	}
	c7 = C + 8
cE:
	gH = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	a9 = gH
	ba = c6
	bb = c7
	goto cq
cB:
	gG = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gG
	goto cC
cD:
	c7 = 0
	goto cE
cr:
	m.StepsLeft = b - 1
	gJ = Fn4255(m, ba, a9, bb, 0, P, 7)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		be = a9
		bf = P
		bg = ba
		bh = bb
		bi = 2
		goto d
	}
	ad = gJ
	goto cs
ct:
	b3 = P
	goto cu
cv:
	if b3 != 0 {
		bd = ad
		goto n
	}
	if ad != 2 {
		bd = ad
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bc = gN
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn4262(m, bc)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		be = bc
		bf = b3
		bg = ba
		bh = bb
		bi = 3
		goto d
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.G0 = C + 16
	if bd == 2 {
		goto cF
	}
	c8 = bd
cG:
	c9 = c8
	goto o
cF:
	c8 = 1
	goto cG
ah:
	ae = bj
	goto ai
aj:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(g == 6) != 0 {
		goto cH
	}
	db = x
cI:
	af = db
	goto ak
cH:
	m.StepsLeft = b - 1
	g5 = Fn7454(m, x)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		h = c
		i = ae
		j = r
		k = B
		l = x
		n = d
		o = q
		p = 6
		goto a
	}
	db = g5
	goto cI
al:
	if 32 <= uint32(af) {
		dB = c
		cg = ae
		ch = r
		ci = B
		cj = af
		ck = d
		goto aX
	}
	dc = af << 18
	dd = dc
	de = B | dc
	goto am
ao:
	bk = df
	goto ap
aq:
	if bk != 0 {
		dx = bk
		bE = D
		b8 = ag
		bF = d
		goto aC
	}
	bl = base.B2i32(d == 0)
	goto ar
as:
	if bl != 0 {
		bD = bl
		v = d
		goto i
	}
	dg = d & 3
	if dg != 0 {
		bD = dg
		v = d
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	di = base.B2i32(dh&31 != 5)
	if dh&31 != 5 {
		bD = di
		v = d
		goto i
	}
	b4 = di
	goto at
au:
	bm = 0
	hc = m.G1
	if hc == 2 {
		goto cJ
	}
	b5 = d
	S = 10
	bn = 1
	dj = bm
	bo = bm
	bp = bm
cK:
	hn = m.G1
	if hn == 2 {
		goto cL
	}
	ah = bm
cM:
	hu = m.G1
	if hu == 0 {
		goto cN
	}
	br = b5
	E = dj
cO:
	hw = m.G1
	dk = 0
	if base.B2i32(hw == dk)|base.B2i32(ah == dk) != 0 {
		goto cP
	}
	dl = br
cQ:
	hz = m.G1
	if hz == 0 {
		goto cR
	}
	bs = dl
cS:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(ah == 1) != 0 {
		goto cT
	}
cU:
	hD = m.G1
	if hD == 0 {
		goto cV
	}
	bt = bs
	bu = bo
	bv = bp
cW:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(ah == 2) != 0 {
		goto cX
	}
	ai = bt
cY:
	hK = m.G1
	if hK != 0 {
		goto cZ
	}
	b7 = base.B2i32(bn == 0)
c0:
	hL = m.G1
	if hL == 0 {
		goto c1
	}
	bw = ai
c2:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(ah == 3) != 0 {
		goto c3
	}
c4:
	hP = m.G1
	if hP == 0 {
		goto c5
	}
	bx = bw
p:
	hQ = m.G1
	if hQ == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h0 = m.G1
	if h0 == 1 {
		h = c
		i = b4
		j = r
		k = D
		l = ag
		n = d
		o = q
		p = 7
		goto a
	}
	ds = dr
	goto av
cJ:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 24
	hg = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	hi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b5 = hh
	S = hm
	bn = hi
	dj = hj
	bo = hk
	bp = hl
	goto cK
e:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = bC
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = bB
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 24
	dr = 0
	goto q
cL:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	ah = ht
	goto cM
cN:
	hv = m.G0
	bq = hv - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = b5
	br = bq + 12
	E = bq
	goto cO
cP:
	m.StepsLeft = b - 1
	hx = Fn9619(m, br)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		by = br
		bz = S
		bA = bo
		bB = bp
		bC = 0
		goto e
	}
	dl = hx
	goto cQ
cR:
	hA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bs = hA
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn9624(m, bs)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hC = m.G1
	if hC == dm {
		by = bs
		bz = S
		bA = bo
		bB = bp
		bC = dm
		goto e
	}
	goto cU
cV:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dn = b6 + 16
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+1)))
	if hE&32 != 0 {
		goto c7
	}
	do = dn
c8:
	if bn != 0 {
		goto c9
	}
	dp = E + 8
da:
	hG = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	bt = hG
	bu = do
	bv = dp
	goto cW
c7:
	hF = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = hF
	goto c8
c9:
	dp = 0
	goto da
cX:
	m.StepsLeft = b - 1
	hI = Fn4255(m, bu, bt, bv, 0, S, 7)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		by = bt
		bz = S
		bA = bu
		bB = bv
		bC = 2
		goto e
	}
	ai = hI
	goto cY
cZ:
	b7 = S
	goto c0
c1:
	if b7 != 0 {
		bx = ai
		goto p
	}
	if ai != 2 {
		bx = ai
		goto p
	}
	hM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bw = hM
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn4262(m, bw)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		by = bw
		bz = b7
		bA = bu
		bB = bv
		bC = 3
		goto e
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.G0 = E + 16
	if bx == 2 {
		goto db
	}
	dq = bx
dc:
	dr = dq
	goto q
db:
	dq = 1
	goto dc
aw:
	aj = bD
	goto ax
ay:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 8) != 0 {
		goto dd
	}
	dt = ag
de:
	ak = dt
	goto az
dd:
	m.StepsLeft = b - 1
	h4 = Fn7454(m, v)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		h = c
		i = aj
		j = r
		k = D
		l = ag
		n = v
		o = q
		p = 8
		goto a
	}
	dt = h4
	goto de
aA:
	if 64 <= uint32(ak) {
		dC = c
		dD = aj
		dE = r
		dF = D
		dG = ak
		dH = v
		goto a3
	}
	du = ak << 23
	dv = du
	dw = D | du
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bE
	bG = base.B2i32(al != 2)
	goto aE
aF:
	if bG != 0 {
		bH = c + 36
		goto aG
	}
	dA = bG
	bI = 448
	bJ = 1
	goto aL
aH:
	m.StepsLeft = b - 1
	ia = Fn10476(m, al, bH)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = c
		i = bH
		j = r
		k = bE
		l = b8
		n = bF
		o = q
		p = 9
		goto a
	}
	b9 = ia
	goto aI
aJ:
	dy = b8
	dz = bE
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bJ
	*(*uint16)(unsafe.Add(a, uint32(c)+60)) = uint16(bI)
	iI = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = iK
	bK = c + 8
	goto aN
aO:
	m.StepsLeft = b - 1
	ih = Fn10473(m, bN, bK, bO)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		h = c
		i = bK
		j = r
		k = bJ
		l = bI
		n = bF
		o = q
		p = 10
		goto a
	}
	ca = ih
	goto aP
aQ:
	m.G0 = c - -64
	m.StepsLeft = b
	return ca
aS:
	il = *(*int32)(unsafe.Add(a, _consts[19]))
	bL = il
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5083(m, bL, 25274295, 0)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		h = bL
		i = cb
		j = cc
		k = cd
		l = ce
		n = cf
		o = q
		p = 11
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	iq = *(*int32)(unsafe.Add(a, _consts[19]))
	bM = iq
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5083(m, bM, 25274295, 0)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		h = bM
		i = cg
		j = ch
		k = ci
		l = cj
		n = ck
		o = q
		p = 12
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	iv = *(*int32)(unsafe.Add(a, _consts[19]))
	cl = iv
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5083(m, cl, 25274295, 0)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		h = cl
		i = dD
		j = dE
		k = dF
		l = dG
		n = dH
		o = q
		p = 13
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, db, dc, dd, de, df, P, dg, dh, di, dj, dk, i, Q, aT, ao int32
	var bH, dl, dm, dn, do, dp, dq, dr, j, ds, dt, bI, du, bJ, ap, aq int32
	var dv, bK, bL, dw, bM, R, S, dx, bN, T, A, U, bO, dy, aU, bP int32
	var V, W, bQ, dz, aV, c, X, dA, dB, bR, bS, dC, bT, Y, Z, dD int32
	var bU, dE, bV, bW, dF, dG, v, dH, dI, aW, bX, aX, bY, bZ, b0, b1 int32
	var b2, I, dJ, aY, dK, aZ, ar, dL, b3, dM, b4, dN, a0, dO, b5, B int32
	var aa, dP, b6, dQ, dR, as, dS, b7, dT, dU, w, ab, at, a1, dV, a2 int32
	var b8, a3, b9, dW, au, dX, a4, dY, dZ, ca, d0, d1, d2, cb, h, ac int32
	var d3, cc, d4, a5, d5, d6, d7, d8, d9, av, ea, eb, ec, ed, a6, aw int32
	var cd, ce, ee, ef, eg, eh, ei, ej, ek, cf, el, em, a7, a8, ax, en int32
	var cg, eo, ep, ch, eq, er, ci, es, et, eu, ev, ew, ex, ay, ey, ez int32
	var eA, cj, ck, eB, ad, eC, cl, cm, a9, az, eD, cn, eE, eF, eG, eH int32
	var eI, eJ, eK, aA, eL, eM, eN, eO, eP, eQ, eR, eS, co, cp, eT, eU int32
	var cq, eV, eW, eX, eY, eZ, e0, cr, e1, e2, e3, e4, e5, cs, e6, r int32
	var e7, e8, e9, ba, fa, fb, fc, C, fd, fe, ff, fg, fh, fi, fj, fk int32
	var J, fl, fm, fn, fo, fp, fq, fr, ct, fs, ft, fu, cu, fv, fw, fx int32
	var fy, fz, fA, cv, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var aB, fN, fO, fP, fQ, aC, ae, aD, af, fR, fS, fT, fU, fV, fW, fX int32
	var aE, fY, cw, fZ, f0, D, f1, f2, aF, f3, f4, cx, f5, K, f6, cy int32
	var f7, f8, E, f9, cz, bb, aG, ga, gb, gc, gd, ge, gf, bc, bd, be int32
	var bf, bg, gg, gh, gi, gj, gk, gl, aH, gm, gn, gp, cA, gq, x, gr int32
	var gs, bh, gt, bi, cB, bj, cC, gu, aI, gv, bk, gw, gx, cD, gy, gz int32
	var gA, aJ, aK, gB, gC, gD, bl, gE, y, z, q, gF, gG, gH, bm, cE int32
	var cF, gI, gJ, gK, cG, cH, gL, aL, aM, gM, cI, gN, gO, s, gP, aN int32
	var gQ, cJ, aO, gR, bn, gS, gT, bo, gU, bp, gV, bq, gW, gX, gY, gZ int32
	var g0, L, g1, g2, g3, g4, g5, g6, aP, aQ, br, aR, bs, cK, g7, ag int32
	var g8, g9, ha, hb, hc, hd, he, bt, hf, cL, bu, hg, hh, t, hi, hj int32
	var cM, ah, hk, bv, bw, cN, hl, bx, cO, hm, cP, hn, ho, cQ, cR, cS int32
	var cT, hp, hq, hr, hs, ht, hu, N, hv, hw, hx, cU, hy, cV, u, hz int32
	var cW, hA, hB, by, cX, aS, bz, bA, hC, hD, hE, hF, hG, hH, cY, hI int32
	var hJ, bB, bC, hK, hL, hM, hN, hO, hP, hQ, hR, cZ, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, c0, h0, h1, h2, h3, h4, F, c1, ai, O, h5, G int32
	var h6, aj, H, ak, c2, h7, bD, c3, al, am, c4, h8, c5, c6, c7, c8 int32
	var e, d, f, g, h9, c9, bE, bF, da, ia, ib, ic, k, l, n, o int32
	var p, id, ie, ig, ih, ii, ij, an, ik, il, im int32
	bG = 0
	db = m.G1
	if db == 2 {
		goto w
	}
	i = l0
	Q = l1
	aT = l2
	ao = l3
	bH = bG
x:
	dl = m.G1
	if dl == 2 {
		goto y
	}
	j = bG
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	ap = Q
	aq = bH
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	aV = ap
	c = aT
	X = ao
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	Y = aV
	Z = X
F:
	dD = m.G1
	if Z != 0 {
		goto G
	}
	bU = 1
H:
	if bU != 0 {
		goto I
	}
	b2 = Y
	I = Z
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	h = i
	ac = b2
L:
	d3 = m.G1
	if ac != 0 {
		goto M
	}
	cc = 1
N:
	if cc != 0 {
		goto O
	}
	a9 = ac
	az = I
P:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 2) != 0 {
		goto Q
	}
	r = a9
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
	ba = az
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(j == 4) != 0 {
		goto U
	}
	C = ba
V:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
	x = r
Z:
	gr = m.G1
	if gr == 0 {
		goto aa
	}
	aK = C
ab:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	bl = h
ad:
	gE = m.G1
	if gE == 0 {
		e = bl
		d = x
		f = c
		g = aK
		goto a
	}
	y = bl
	z = x
	q = aK
d:
	gF = m.G1
	if gF == 0 {
		goto ae
	}
	aM = y
af:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	s = aM
ah:
	gP = m.G1
	if gP != 0 {
		goto ai
	}
	aN = base.B2i32(s == 0)
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	aO = aN
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 9) != 0 {
		goto am
	}
	bo = aO
an:
	gU = m.G1
	if gU == 0 {
		u = bo
		goto ao
	}
	bp = bo
ap:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(j == 10) != 0 {
		goto aq
	}
	cV = bp
ar:
	u = cV
ao:
	hz = m.G1
	if hz == 0 {
		goto as
	}
	bA = q
at:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 11) != 0 {
		goto au
	}
av:
	h4 = m.G1
	if h4 == 0 {
		goto aw
	}
	F = s
	c1 = u
	ai = c
	O = bA
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	c5 = F
	c6 = c1
	c7 = ai
	c8 = O
az:
	e = c5
	d = c6
	f = c7
	g = c8
a:
	h9 = m.G1
	if h9 == 0 {
		goto aA
	}
	c9 = e
	bE = d
	bF = f
	da = g
aB:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(j == 12) != 0 {
		goto aC
	}
aD:
	ic = m.G1
	if ic == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	di = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = dg
	Q = dk
	aT = dh
	ao = di
	bH = dj
	goto x
b:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = p
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aq
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 20
	m.StepsLeft = b
	return 0
y:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	j = dr
	goto z
A:
	dt = m.G0
	bI = dt - 16
	m.G0 = bI
	if Q&1 != 0 {
		goto aF
	}
	du = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bJ = du
aG:
	ap = base.B2i32(bJ&2 == 0)
	aq = bI
	goto B
aF:
	bJ = int32(uint32(Q) >> 4)
	goto aG
C:
	if ap != 0 {
		F = i
		c1 = ap
		ai = aT
		O = ao
		goto ax
	}
	bK = 4
	bL = i + bK
	dw = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dw - bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(bM)))
	if S == 2 {
		e = i
		d = R
		f = S
		g = ao
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[88]))
	bN = base.B2i32(dx != S)
	if bN != 0 {
		aV = base.B2i32(S&255 == 14)
		c = S
		X = bN
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+16)))
	A = *(*int32)(unsafe.Add(a, uint32(T)))
	U = A & 2147418113
	if U == 858980353 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if U == 1145307137 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if A&2 == 0 {
		goto aH
	}
	V = T
	W = U
aI:
	if W == 858980353 {
		e = V
		d = R
		f = W
		g = A
		goto a
	}
	bQ = base.B2i32(W == 1145307137)
	if W == 1145307137 {
		e = V
		d = R
		f = bQ
		g = A
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V-4)))
	e = V
	d = dz
	f = bQ
	g = A
	goto a
aH:
	bO = T
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bO-4)))
	aU = dy & -4
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bP&2 == 0 {
		bO = aU
		goto aJ
	}
	V = aU
	W = bP & 2147418113
	goto aI
E:
	if aV == 0 {
		goto aK
	}
aL:
	bT = *(*int32)(unsafe.Add(a, _consts[89]))
	Y = bT
	Z = base.B2i32(bT == 0)
	goto F
aK:
	dB = base.B2i32(c == 0)
	if c == 0 {
		y = i
		z = dB
		q = X
		goto d
	}
	bR = c & 3
	if bR != 0 {
		y = i
		z = bR
		q = X
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = base.B2i32(bS&31 != 20)
	if bS&31 != 20 {
		y = i
		z = dC
		q = X
		goto d
	}
	goto aL
G:
	bU = dD
	goto H
I:
	dE = m.G1
	bV = 0
	if base.B2i32(dE == bV)|base.B2i32(j == bV) != 0 {
		goto aM
	}
	v = Y
aN:
	dH = m.G1
	if dH == 0 {
		goto aO
	}
	b0 = v
	b1 = Z
aP:
	b2 = b0
	I = b1
	goto J
aM:
	bW = 0
	m.StepsLeft = b - 1
	dF = Fn10876(m, Y, 3425, bW)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		k = i
		l = Y
		n = c
		o = Z
		p = bW
		goto b
	}
	v = dF
	goto aN
aO:
	dI = base.B2i32(v == 0)
	if v == 0 {
		y = i
		z = v
		q = dI
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aW == 0 {
		y = i
		z = v
		q = aW
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = base.B2i32(bX&15 == 7)
	if bX&15 == 7 {
		y = i
		z = v
		q = aX
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bZ = base.B2i32(bY&16 == 0)
	if bY&16 == 0 {
		y = i
		z = bZ
		q = aX
		goto d
	}
	b0 = bZ
	b1 = aX
	goto aP
K:
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dK&2 == 0 {
		goto aQ
	}
	b5 = aY
aR:
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b5-8)))
	if aa == B {
		w = B
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch int32(uint32(dP)>>12)&31 - 1 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
		w = B
	case 5:
		goto aU
	}
c:
	ab = w
f:
	if ab == 0 {
		goto aV
	}
	at = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if at == 2 {
		goto aW
	}
	a1 = 0
	dV = m.G0
	a2 = dV - 16
	m.G0 = a2
	b8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b8 == a1 {
		goto aX
	}
	au = b8
aY:
	if au != 0 {
		goto aZ
	}
a0:
	a4 = au
m:
	m.StepsLeft = b - 1
	dY = Fn5629(m, a4)
	a = m.M
	b = m.StepsLeft
	ca = dY
a1:
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if d0 != 0 {
		goto a2
	}
	cb = 0
a3:
	m.G0 = a2 + 16
	h = at
	ac = cb
	goto L
aQ:
	aZ = aY
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aZ-8)))
	if ar == 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch int32(uint32(dL)>>12)&31 - 1 {
	case 0:
		w = ar
		goto c
	default:
	case 5:
		goto a5
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	a0 = dN & -4
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if dO&2 == 0 {
		aZ = a0
		goto a4
	}
	b5 = a0
	goto aR
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dM&15 != 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	if b4 != 0 {
		w = b4
		goto c
	}
	goto g
aT:
	as = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if as == 0 {
		w = B
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	switch int32(uint32(dS)>>12)&31 - 1 {
	case 0:
		goto a6
	default:
		w = B
		goto c
	case 5:
		goto a7
	}
aS:
	ab = aa
	goto f
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if dQ&15 != 0 {
		w = B
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	ab = dR
	goto f
a6:
	w = as
	goto c
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if dT&15 != 0 {
		w = B
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	ab = dU
	goto f
aV:
	e = i
	d = c
	f = c
	g = I
	goto a
aW:
	e = at
	d = c
	f = c
	g = I
	goto a
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(au+328)))
	ca = dZ
	goto a1
aX:
	m.StepsLeft = b - 1
	a3 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	if a3 == 0 {
		a4 = a1
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if b9 == 0 {
		a4 = a1
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	au = dW
	goto aY
aZ:
	dX = *(*int32)(unsafe.Add(a, _consts[91]))
	if dX == 0 {
		goto a8
	}
	goto a0
a2:
	d1 = *(*int32)(unsafe.Add(a, uint32(at&-65536)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+36)))
	cb = base.B2i32(ca != d2)
	goto a3
M:
	cc = d3
	goto N
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 1) != 0 {
		goto a9
	}
	ad = ac
ba:
	eC = m.G1
	if eC == 0 {
		goto bb
	}
	cm = I
bc:
	a9 = ad
	az = cm
	goto P
a9:
	a5 = 0
	d5 = m.G1
	if d5 == 2 {
		goto bd
	}
	a6 = h
	aw = c
	cd = a5
	ce = a5
be:
	ee = m.G1
	if ee == 2 {
		goto bf
	}
	cf = a5
bg:
	el = m.G1
	if el == 0 {
		goto bh
	}
	a8 = cd
	ax = ce
bi:
	en = m.G1
	cg = 0
	if base.B2i32(en == cg)|base.B2i32(cf == cg) != 0 {
		goto bj
	}
	ch = aw
bk:
	eq = m.G1
	if eq == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ck = 1
	eB = m.G1
	if eB == ck {
		k = h
		l = ac
		n = c
		o = I
		p = ck
		goto b
	}
	ad = cj
	goto ba
bd:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	eb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+12))
	a6 = ea
	aw = eb
	cd = ed
	ce = ec
	goto be
bm:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a8
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	cj = 0
	goto n
bf:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cf = ek
	goto bg
bh:
	em = m.G0
	a7 = em - 16
	m.G0 = a7
	a8 = a7 + 12
	ax = a7
	goto bi
bj:
	m.StepsLeft = b - 1
	eo = Fn6020(m, a6, aw, a8)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bm
	}
	ch = eo
	goto bk
bl:
	er = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.G0 = ax + 16
	if ch != 0 {
		goto bn
	}
	ci = 2
bo:
	cj = ci
	goto n
bn:
	ci = er
	goto bo
bb:
	cl = base.B2i32(ad != 2)
	if ad != 2 {
		e = h
		d = ad
		f = c
		g = cl
		goto a
	}
	cm = cl
	goto bc
Q:
	cn = 2
	eE = m.G1
	if eE == cn {
		goto bp
	}
	aA = cn
bq:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto br
	}
	co = 0
bs:
	if base.B2i32(eL == 0)|base.B2i32(co == 0) != 0 {
		goto bt
	}
	cq = aA
bu:
	eV = m.G1
	if eV == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e6 = m.G1
	if e6 == 1 {
		k = h
		l = a9
		n = c
		o = az
		p = 2
		goto b
	}
	r = cs
	goto R
bp:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aA = eK
	goto bq
bw:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cp
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cr
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aA
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + cr
	cs = 0
	goto o
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	co = eS
	goto bs
bt:
	cp = 0
	m.StepsLeft = b - 1
	eT = Fn4011(m, cp, aA)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bw
	}
	cq = eT
	goto bu
bv:
	cs = cq
	goto o
S:
	m.StepsLeft = b - 1
	e8 = Fn4031(m, r, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		k = h
		l = r
		n = c
		o = az
		p = 3
		goto b
	}
	ba = e8
	goto T
U:
	m.StepsLeft = b - 1
	fb = Fn4031(m, r, h)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = h
		l = r
		n = c
		o = ba
		p = 4
		goto b
	}
	C = fb
	goto V
W:
	fe = m.G1
	if fe == 2 {
		goto bx
	}
	J = r
by:
	fl = m.G1
	if fl == 2 {
		goto bz
	}
	ct = 0
bA:
	fs = m.G1
	if fs == 0 {
		goto bB
	}
bC:
	fu = m.G1
	cu = 0
	if base.B2i32(fu == cu)|base.B2i32(ct == cu) != 0 {
		goto bD
	}
e:
	fG = m.G1
	if fG == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 5
		goto b
	}
	goto X
bx:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	J = fk
	goto by
bE:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cv = 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + cv
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = J
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cv
	goto e
bz:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	ct = fr
	goto bA
bB:
	if J == 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ft&8 != 0 {
		goto e
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn10611(m, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bE
	}
	goto e
Y:
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	aC = 5014
	ae = r
	aD = 1
	af = -1
bG:
	fR = m.G1
	if fR == 2 {
		goto bH
	}
	aE = 0
bI:
	fY = m.G1
	cw = 0
	if base.B2i32(fY == cw)|base.B2i32(aE == cw) != 0 {
		goto bJ
	}
	D = aD
bK:
	f1 = m.G1
	if f1 == 0 {
		goto bL
	}
	aF = aC
bM:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aE == 1) != 0 {
		goto bN
	}
	K = ae
bO:
	f6 = m.G1
	if f6 == 0 {
		goto bP
	}
	bb = aF
	aG = af
bQ:
	ga = m.G1
	if ga == 0 {
		goto bR
	}
bS:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aE == 2) != 0 {
		goto bT
	}
h:
	gd = m.G1
	if gd == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gq = m.G1
	if gq == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 6
		goto b
	}
	x = cA
	goto Z
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aB)))
	fO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = fN
	ae = fO
	aD = fP
	af = fQ
	goto bG
i:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bg
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bf
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	cA = 0
	goto p
bH:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aE = fX
	goto bI
bJ:
	m.StepsLeft = b - 1
	fZ = Fn8097(m, aC, ae, aD, af)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bc = aC
		bd = ae
		be = aD
		bf = af
		bg = 0
		goto i
	}
	D = fZ
	goto bK
bL:
	f2 = *(*int32)(unsafe.Add(a, _consts[92]))
	aF = f2
	goto bM
bN:
	m.StepsLeft = b - 1
	f4 = Fn5659(m, aF, 32, 27859872)
	a = m.M
	b = m.StepsLeft
	cx = 1
	f5 = m.G1
	if f5 == cx {
		bc = aF
		bd = ae
		be = D
		bf = af
		bg = cx
		goto i
	}
	K = f4
	goto bO
bP:
	cy = K + 20
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if f7&1 == 0 {
		goto bV
	}
	E = cy
bW:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(f9)
	cz = E + 24
	*(*int32)(unsafe.Add(a, uint32(E+8))) = cz
	*(*int64)(unsafe.Add(a, uint32(cz))) = 44667633799
	*(*int64)(unsafe.Add(a, uint32(E+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(E+12))) = D
	bb = base.B2i32(D == 0)
	aG = E
	goto bQ
bV:
	f8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	E = f8
	goto bW
bR:
	if bb != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5653(m, K, D)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bc = bb
		bd = K
		be = D
		bf = aG
		bg = 2
		goto i
	}
	goto h
bU:
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	gf = ge | 512
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(gf)
	cA = K
	goto p
aa:
	if h == 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	if h&3 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gs&8 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	bh = 0
	gt = m.G0
	bi = gt - 16
	m.G0 = bi
	cB = *(*int32)(unsafe.Add(a, _consts[53]))
	if cB == bh {
		goto bX
	}
	aI = cB
bY:
	if aI != 0 {
		goto bZ
	}
b0:
	bk = aI
q:
	m.StepsLeft = b - 1
	gw = Fn5629(m, bk)
	a = m.M
	b = m.StepsLeft
	cD = gw
b1:
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if gy != 0 {
		goto b2
	}
	aJ = 0
b3:
	m.G0 = bi + 16
	if aJ != 0 {
		e = h
		d = x
		f = c
		g = aJ
		goto a
	}
	aK = aJ
	goto ab
b4:
	gx = *(*int32)(unsafe.Add(a, uint32(aI+328)))
	cD = gx
	goto b1
bX:
	m.StepsLeft = b - 1
	bj = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bj
	if bj == 0 {
		bk = bh
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if cC == 0 {
		bk = bh
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	aI = gu
	goto bY
bZ:
	gv = *(*int32)(unsafe.Add(a, _consts[91]))
	if gv == 0 {
		goto b4
	}
	goto b0
b2:
	gz = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+36)))
	aJ = base.B2i32(cD != gA)
	goto b3
ac:
	m.StepsLeft = b - 1
	gC = Fn6037(m, h, c, x)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = h
		l = x
		n = c
		o = aK
		p = 7
		goto b
	}
	bl = gC
	goto ad
ae:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	if gG&31 != 12 {
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bm = gH & -2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 27859872 {
		cF = 6
		goto b6
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bm+52)))
	if cE != 0 {
		bm = cE
		goto b5
	}
j:
	cF = 0
b6:
	if cF != 0 {
		goto b7
	}
	if c == 0 {
		goto r
	}
	if c&3 != 0 {
		goto r
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aL = gI
k:
	aM = aL
	goto af
b7:
	e = y
	d = c
	f = c
	g = q
	goto a
r:
	switch c {
	case 0:
		cH = 28510708
		goto b8
	default:
	case 2:
		goto b9
	case 6:
		goto ca
	}
	if c&1 != 0 {
		goto cb
	}
	cG = 28512220
cc:
	cH = cG
b8:
	gL = *(*int32)(unsafe.Add(a, uint32(cH)))
	aL = gL
	goto k
ca:
	gK = *(*int32)(unsafe.Add(a, _consts[93]))
	aL = gK
	goto k
b9:
	gJ = *(*int32)(unsafe.Add(a, _consts[94]))
	aL = gJ
	goto k
cb:
	cG = 28510636
	goto cc
ag:
	cI = 1
	m.StepsLeft = b - 1
	gN = Fn10899(m, aM, 3425, 0, cI)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == cI {
		k = aM
		l = z
		n = c
		o = q
		p = 8
		goto b
	}
	s = gN
	goto ah
ai:
	aN = z
	goto aj
ak:
	if aN != 0 {
		bp = aN
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cJ
	aO = cJ
	goto al
am:
	bn = 0
	m.StepsLeft = b - 1
	gS = Fn10909(m, aO, c, 3425, bn, bn, s, bn)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		k = s
		l = aO
		n = c
		o = q
		p = 9
		goto b
	}
	bo = gS
	goto an
aq:
	bq = 0
	gW = m.G1
	if gW == 2 {
		goto cd
	}
	aP = c
	aQ = 12
	br = 25298213
	aR = 3425
	bs = bq
	cK = bq
ce:
	g7 = m.G1
	if g7 != 0 {
		goto cf
	}
	ag = 2
cg:
	g8 = m.G1
	if g8 == 2 {
		goto ch
	}
	bt = bq
ci:
	hf = m.G1
	cL = 0
	if base.B2i32(hf == cL)|base.B2i32(bt == cL) != 0 {
		goto cj
	}
	t = bs
ck:
	hi = m.G1
	if hi == 0 {
		goto cl
	}
	bx = aQ
	cO = ag
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bt == 1) != 0 {
		goto cn
	}
co:
	ho = m.G1
	if ho == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hy = m.G1
	if hy == 1 {
		k = s
		l = bp
		n = c
		o = q
		p = 10
		goto b
	}
	cV = cU
	goto ar
t:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cR
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	cU = 0
	goto s
cd:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 24
	g0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(L)))
	g2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aP = g1
	aQ = g2
	br = g3
	aR = g4
	bs = g5
	cK = g6
	goto ce
cf:
	ag = cK
	goto cg
ch:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	bt = he
	goto ci
cj:
	bu = 0
	m.StepsLeft = b - 1
	hg = Fn11065(m, aP, aR, bu, bu)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		cQ = aQ
		cR = ag
		cS = bs
		cT = bu
		goto t
	}
	t = hg
	goto ck
cl:
	switch t - 2 {
	case 0, 8:
		cN = ag
		goto cq
	default:
	}
	if t == 0 {
		goto u
	}
	if t&3 != 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = ag
	bw = hj & 31
v:
	if bw != aQ {
		goto cr
	}
	cN = t
cq:
	cU = cN
	goto s
cr:
	m.StepsLeft = b - 1
	hl = Fn10007(m, aR)
	a = m.M
	b = m.StepsLeft
	bx = hl
	cO = bv
	goto cm
u:
	cM = 1
	ah = base.I32_rotl(t, int32(31))
	if base.B2i32(uint32(ah) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ah)%32))&cM) == 0 {
		bv = ah
		bw = t&cM | 20
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[95])))
	bv = ah
	bw = hk
	goto v
cn:
	m.StepsLeft = b - 1
	Fn5149(m, aP, br, bx, t)
	a = m.M
	b = m.StepsLeft
	cP = 1
	hn = m.G1
	if hn == cP {
		cQ = bx
		cR = cO
		cS = t
		cT = cP
		goto t
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cW = base.B2i32(u == 2)
	if cW == 0 {
		goto cs
	}
	bz = cW
ct:
	if s != 0 {
		c9 = s
		bE = u
		bF = c
		da = bz
		goto aB
	}
	bA = bz
	goto at
cs:
	if u == 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if hA&31 != 12 {
		goto l
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u+16)))
	by = hB & -2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 27859872 {
		aS = 6
		goto cv
	}
	cX = *(*int32)(unsafe.Add(a, uint32(by+52)))
	if cX != 0 {
		by = cX
		goto cu
	}
l:
	aS = 0
cv:
	if aS != 0 {
		e = s
		d = u
		f = c
		g = aS
		goto a
	}
	bz = aS
	goto ct
au:
	hD = m.G1
	if hD == 2 {
		goto cw
	}
	bB = c
	bC = 25298213
cx:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto cy
	}
	cZ = 0
cz:
	if base.B2i32(hK == 0)|base.B2i32(cZ == 0) != 0 {
		goto cA
	}
cB:
	hT = m.G1
	if hT == 0 {
		goto cC
	}
cD:
	h3 = m.G1
	if h3 == 1 {
		k = s
		l = u
		n = c
		o = bA
		p = 11
		goto b
	}
	goto av
cw:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 8
	hH = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(cY)))
	hJ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	bB = hI
	bC = hJ
	goto cx
cE:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bB
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bC
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 8
	goto cD
cy:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cZ = hR
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5146(m, bB, bC, 25253399)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if ai != 0 {
		goto cF
	}
	G = 0
	h6 = base.B2i32(O == G)
	if O == G {
		e = F
		d = G
		f = h6
		g = O
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = H & 2147418113
	if ak == 858980353 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if ak == 1145307137 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if H&2 == 0 {
		goto cG
	}
	al = aj
	am = ak
cH:
	if am == 858980353 {
		e = al
		d = G
		f = am
		g = H
		goto a
	}
	c4 = base.B2i32(am == 1145307137)
	if am == 1145307137 {
		e = al
		d = G
		f = c4
		g = H
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(al-4)))
	c5 = al
	c6 = h8
	c7 = c4
	c8 = H
	goto az
cF:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = ai
	e = F
	d = F + 12 | 1
	f = ai
	g = O
	goto a
cG:
	c2 = aj
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c2-4)))
	bD = h7 & -4
	c3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c3&2 == 0 {
		c2 = bD
		goto cI
	}
	al = bD
	am = c3 & 2147418113
	goto cH
aA:
	m.G0 = aq + 16
	m.StepsLeft = b
	return d
aC:
	m.StepsLeft = b - 1
	Fn5149(m, bF, 25298213, 25297716, bE)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		k = c9
		l = bE
		n = bF
		o = da
		p = 12
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cN, cO, cP, cQ, cR, h, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, d, c, o, f, bA, P, bB, ai, bC, bD, c2, c3, c4, c5, c6 int32
	var c7, c8, i, c9, da, Q, bE, bF, aj, e, j, p, db, dc, R, dd int32
	var bG, de, df, y, dg, bH, S, ak, bI, aP, al, dh, di, bJ, dj, G int32
	var dk, H, dl, dm, bK, am, bL, aQ, z, an, dn, do, dp, dq, aR, dr int32
	var bM, bN, bO, ds, ao, k, aS, dt, aT, du, dv, dw, dx, dy, aU, dz int32
	var dA, dB, aV, bP, aW, dC, dD, dE, dF, dG, dH, dI, ap, dJ, dK, T int32
	var aq, aX, dL, bQ, bR, dM, dN, U, dO, ar, dP, aY, aZ, dQ, bS, dR int32
	var dS, A, dT, dU, dV, dW, dX, a0, dY, a1, a2, a3, dZ, d0, d1, d2 int32
	var d3, d4, a4, d5, d6, d7, bT, d8, l, d9, a5, ea, a6, as, eb, bU int32
	var ec, ed, ee, ef, eg, bV, eh, ei, at, I, ej, ek, el, em, en, eo int32
	var ep, a7, eq, er, bW, bX, es, bY, et, eu, ev, a8, ew, a9, ex, ey int32
	var bZ, ez, b0, b1, eA, eB, eC, eD, eE, eF, b2, eG, eH, eI, b3, eJ int32
	var au, eK, eL, b4, b5, av, ba, eM, aw, b6, b7, b8, b9, J, B, C int32
	var D, K, eN, ca, eO, bb, cb, cc, cd, ce, eP, cf, cg, ax, ch, ay int32
	var ci, cj, az, eQ, eR, L, ck, V, cl, eS, bc, cm, cn, W, co, eT int32
	var X, Y, eU, cp, bd, be, bf, eV, eW, eX, bg, eY, bh, eZ, bi, cq int32
	var e0, cr, e1, cs, bj, bk, bl, bm, bn, e2, e3, aA, e4, e5, e6, Z int32
	var N, bo, aa, ab, ac, e7, e8, ad, ae, e9, bp, fa, fb, fc, fd, fe int32
	var E, ff, fg, fh, fi, fj, fk, fl, aB, aC, aD, af, aE, bq, ct, fm int32
	var fn, fo, fp, fq, fr, fs, ag, ft, fu, aF, fv, cu, br, fw, cv, fx int32
	var fy, O, fz, fA, aG, fB, aH, ah, fC, fD, cw, fE, aI, fF, fG, fH int32
	var bs, fI, bt, cx, fJ, fK, fL, cy, fM, aJ, aK, aL, aM, fN, fO, fP int32
	var fQ, fR, fS, F, fT, fU, fV, bu, fW, aN, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, bv, f5, f6, f7, f8, f9, ga, gb, gc, cz, gd, ge, gf, gg int32
	var gh, gi, gj, cA, gk, gl, gm, gn, gp, gq, gr, cB, cC, cD, cE, cF int32
	var bw, cG, gs, cH, gt, gu, gv, gw, gx, cI, gy, gz, bx, cJ, gA, gB int32
	var gC, gD, gE, gF, gG, cK, gH, gI, aO, gJ, by, bz, gK, cL, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, cM, gT, gU, gV, gW, gX, q, r, s, t int32
	var u, v, w, x, gY, gZ, g0, g1, g2, g3, n, g4, g5, g6 int32
	g = 0
	cN = m.G1
	if cN == 2 {
		goto r
	}
	d = l0
	c = l1
	o = l2
	f = l3
	bA = g
	P = g
	bB = g
	ai = g
	bC = g
	bD = g
s:
	c2 = m.G1
	if c2 == 2 {
		goto t
	}
	i = g
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	aj = bA
	e = bB
	j = bC
	p = bD
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	R = aj
y:
	dd = m.G1
	bG = 0
	if base.B2i32(dd == bG)|base.B2i32(i == bG) != 0 {
		goto z
	}
	y = ai
A:
	dg = m.G1
	if dg == 0 {
		goto B
	}
	aP = R
	al = P
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	G = al
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	aQ = aP
	z = G
	an = y
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	ao = aQ
	k = z
	aS = an
I:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	l = aS
K:
	d9 = m.G1
	if d9 == 0 {
		goto L
	}
	a5 = ao
M:
	ea = m.G1
	if ea == 0 {
		goto N
	}
	as = a5
O:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	au = as
Q:
	eK = m.G1
	if eK == 0 {
		goto R
	}
	b5 = e
S:
	av = au
	ba = b5
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	b8 = c
	b9 = ba
V:
	J = b8
	B = av
	C = k
	D = b9
	K = l
b:
	eN = m.G1
	if eN == 0 {
		goto W
	}
	bb = J
	cb = B
	cc = C
	cd = D
	ce = K
X:
	eP = m.G1
	if eP == 0 {
		goto Y
	}
	cf = d
	cg = cb
Z:
	ax = cf
	ch = bb
	ay = cg
	ci = cc
	cj = cd
	az = ce
aa:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
	bd = ch
	be = ci
	bf = cj
ac:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(i == 4) != 0 {
		goto ad
	}
	bg = bd
ae:
	eY = m.G1
	if eY == 0 {
		goto af
	}
	cs = ax
	bj = bg
	bk = ay
	bl = be
	bm = bf
	bn = az
ag:
	e2 = m.G1
	if e2 == 0 {
		goto ah
	}
	aA = cs
ai:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
ak:
	e6 = m.G1
	if e6 == 0 {
		goto al
	}
	Z = aA
	N = bj
	bo = bk
	aa = bl
	ab = bm
	ac = bn
j:
	e7 = m.G1
	if e7 == 0 {
		goto am
	}
	ad = f
	ae = bo
an:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 6) != 0 {
		goto ao
	}
	aN = Z
ap:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(i == 7) != 0 {
		goto aq
	}
ar:
	gr = m.G1
	if gr == 0 {
		goto as
	}
	cB = aN
	cC = N
	cD = ad
	cE = ae
	cF = aa
	bw = ab
	cG = ac
at:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(i == 8) != 0 {
		goto au
	}
av:
	gX = m.G1
	if gX == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 40
	cR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = cS
	c = c1
	o = cT
	f = cU
	bA = cV
	P = cW
	bB = cX
	ai = cY
	bC = cZ
	bD = c0
	goto s
a:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = x
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = p
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 40
	m.StepsLeft = b
	return 0
t:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	i = c8
	goto u
v:
	da = m.G0
	Q = da - 16
	m.G0 = Q
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bE
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bF
	aj = base.B2i32(d == bE)
	e = Q
	j = Q
	p = bF
	goto w
x:
	if aj != 0 {
		cs = d
		bj = c
		bk = aj
		bl = P
		bm = e
		bn = ai
		goto ag
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dc
	R = e + 8
	goto y
z:
	m.StepsLeft = b - 1
	de = Fn10020(m, R)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		q = d
		r = c
		s = f
		t = R
		u = P
		v = e
		w = ai
		x = 0
		goto a
	}
	y = de
	goto A
B:
	if y != 0 {
		bb = c
		cb = R
		cc = P
		cd = e
		ce = y
		goto X
	}
	if o == 0 {
		goto k
	}
	if o&3 != 0 {
		goto k
	}
	S = o + 4
c:
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	bI = base.B2i32(ak == 0)
	if ak == 0 {
		Z = d
		N = c
		bo = bI
		aa = ak
		ab = e
		ac = y
		goto j
	}
	aP = bI
	al = ak
	goto C
k:
	switch o {
	case 0:
		S = 28510708
		goto c
	default:
	case 2:
		goto ax
	case 6:
		goto ay
	}
	if o&1 != 0 {
		goto az
	}
	bH = 28512220
aA:
	S = bH
	goto c
ay:
	S = 28510704
	goto c
ax:
	S = 28510700
	goto c
az:
	bH = 28510636
	goto aA
D:
	m.StepsLeft = b - 1
	di = Fn10876(m, al, 2961, 0)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dj = m.G1
	if dj == bJ {
		q = d
		r = c
		s = f
		t = aP
		u = al
		v = e
		w = y
		x = bJ
		goto a
	}
	G = di
	goto E
F:
	if G == 0 {
		am = y
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if H == 0 {
		am = H
		goto f
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dl&15 == 7 {
		am = H
		goto f
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	bK = dm & 16
	if bK != 0 {
		Z = d
		N = c
		bo = bK
		aa = G
		ab = e
		ac = H
		goto j
	}
	am = H
f:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(bL&255 != 14)
	z = bL
	an = am
	goto G
H:
	if aQ == 0 {
		goto aB
	}
	if z == 0 {
		goto g
	}
	if z&3 != 0 {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if do&31 != 20 {
		goto g
	}
	J = c
	B = c
	C = z
	D = e
	K = an
	goto b
aB:
	J = c
	B = c
	C = z
	D = e
	K = an
	goto b
g:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	dq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if uint32(aR+28) < uint32(dp+dq<<2) {
		goto aC
	}
	bO = 0
aD:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = ds
	k = bO
	aS = aR
	goto I
aC:
	dr = *(*int32)(unsafe.Add(a, uint32(aR+32)))
	bM = dr + 4
	if bM == c {
		goto aE
	}
	bN = 0
aF:
	bO = bN
	goto aD
aE:
	bN = bM
	goto aF
J:
	aT = 0
	du = m.G1
	if du == 2 {
		goto aG
	}
	aV = ao
	bP = aT
	aW = aT
aH:
	dC = m.G1
	if dC == 2 {
		goto aI
	}
	ap = aT
aJ:
	dJ = m.G1
	if dJ == 0 {
		goto aK
	}
	aq = aV
	aX = bP
aL:
	dL = m.G1
	bQ = 0
	if base.B2i32(dL == bQ)|base.B2i32(ap == bQ) != 0 {
		goto aM
	}
	U = aq
aN:
	dO = m.G1
	if dO != 0 {
		goto aO
	}
	ar = base.B2i32(U&1 == 0)
aP:
	dP = m.G1
	if dP == 0 {
		goto aQ
	}
	aZ = U
aR:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ap == 1) != 0 {
		goto aS
	}
aT:
	dS = m.G1
	if dS == 0 {
		goto aU
	}
	A = aZ
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
aX:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ap == 2) != 0 {
		goto aY
	}
aZ:
	dX = m.G1
	if dX == 0 {
		goto a0
	}
	a0 = A
l:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d8 = m.G1
	if d8 == 1 {
		q = d
		r = c
		s = f
		t = ao
		u = k
		v = e
		w = aS
		x = 2
		goto a
	}
	l = bT
	goto K
aG:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 12
	dy = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aU)))
	dA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = dz
	bP = dB
	aW = dA
	goto aH
h:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = a3
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	bT = 0
	goto m
aI:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	ap = dI
	goto aJ
aK:
	dK = m.G0
	T = dK - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	aq = T + 8 | 1
	aX = T
	goto aL
aM:
	bR = 1
	m.StepsLeft = b - 1
	dM = Fn9502(m, 28477080, aq, bR)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bR {
		a1 = aq
		a2 = aW
		a3 = 0
		goto h
	}
	U = dM
	goto aN
aO:
	ar = aW
	goto aP
aQ:
	if ar != 0 {
		A = U
		goto aV
	}
	aY = *(*int32)(unsafe.Add(a, uint32(U&-2)))
	if aY&255 == 14 {
		a0 = aY
		goto l
	}
	aZ = aY
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dR = m.G1
	if dR == bS {
		a1 = aZ
		a2 = ar
		a3 = bS
		goto h
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if A == 0 {
		goto n
	}
	if A&2 != 0 {
		goto n
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if dU&31 == 20 {
		a0 = A
		goto l
	}
n:
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		a1 = A
		a2 = ar
		a3 = 2
		goto h
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = aX + 16
	bT = a0
	goto m
L:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	if k != 0 {
		goto a2
	}
	if d < 2 {
		J = c
		B = j + 8
		C = k
		D = e
		K = l
		goto b
	}
	a5 = base.B2i32(255 < uint32(d))
	goto M
a2:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	J = c
	B = c
	C = k
	D = e
	K = l
	goto b
N:
	if a5 != 0 {
		as = j + 4
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	a6 = e - (d<<2+15)&-16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = l
	av = a6
	ba = d - 1
	goto T
P:
	bU = 0
	ec = m.G1
	if ec == 2 {
		goto a3
	}
	at = as
	I = d
a4:
	ej = m.G1
	if ej == 2 {
		goto a5
	}
	a7 = bU
a6:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto a7
	}
	bW = base.B2i32(uint32(I) < 1073741824)
a8:
	if bW != 0 {
		goto a9
	}
	bX = 1
ba:
	if bX != 0 {
		goto bb
	}
bc:
	ev = m.G1
	if ev != 0 {
		goto bd
	}
	a8 = I << 2
be:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(a7 == 1) != 0 {
		goto bf
	}
	bZ = at
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eJ = m.G1
	if eJ == 1 {
		q = d
		r = c
		s = f
		t = as
		u = k
		v = e
		w = l
		x = 3
		goto a
	}
	au = b3
	goto Q
a3:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bV)))
	ei = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	at = eh
	I = ei
	goto a4
p:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = b1
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	b3 = 0
	goto o
a5:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	a7 = ep
	goto a6
a7:
	bW = bU
	goto a8
a9:
	bX = eq
	goto ba
bb:
	es = m.G1
	bY = 0
	if base.B2i32(es == bY)|base.B2i32(a7 == bY) != 0 {
		goto bi
	}
bj:
	eu = m.G1
	if eu == 0 {
		goto bk
	}
	goto bc
bi:
	m.StepsLeft = b - 1
	Fn5757(m, I, 4)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		b0 = I
		b1 = 0
		goto p
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	a8 = I
	goto be
bf:
	a9 = 1
	m.StepsLeft = b - 1
	ex = Fn6226(m, at, a8, a9)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == a9 {
		b0 = a8
		b1 = a9
		goto p
	}
	bZ = ex
	goto bg
bh:
	b3 = bZ
	goto o
R:
	eL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = eL
	b4 = d - 1
	if 1073741825 <= d {
		cB = d
		cC = c
		cD = f
		cE = au
		cF = k
		bw = b4
		cG = l
		goto at
	}
	b5 = b4
	goto S
U:
	aw = ba << 2
	if aw == 0 {
		J = c
		B = av
		C = k
		D = aw
		K = l
		goto b
	}
	b6 = 4
	b7 = c + b6
	base.MemoryCopy(m, av+b6, b7, aw)
	b8 = b7
	b9 = aw
	goto V
W:
	ca = p + 85
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(eO)
	ax = d
	ch = ca
	ay = B
	ci = C
	cj = D
	az = 2961
	goto aa
Y:
	cf = d - 1
	cg = bb + 4
	goto Z
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(p+8)))
	L = *(*int32)(unsafe.Add(a, uint32(eR+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	V = ck & 2147418113
	if V == 858980353 {
		X = V
		Y = g
		goto d
	}
	if V == 1145307137 {
		X = V
		Y = g
		goto d
	}
	if ck&2 == 0 {
		goto bl
	}
	cn = L
	W = V
bm:
	if W == 858980353 {
		X = W
		Y = g
		goto d
	}
	co = base.B2i32(W == 1145307137)
	if W == 1145307137 {
		X = co
		Y = g
		goto d
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cn-4)))
	X = co
	Y = eT
d:
	*(*int32)(unsafe.Add(a, uint32(p+80))) = Y
	eU = *(*int32)(unsafe.Add(a, uint32(L)))
	cp = eU | 2048
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	bd = cp
	be = L
	bf = X
	goto ac
bl:
	cl = L
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cl-4)))
	bc = eS & -4
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cm&2 == 0 {
		cl = bc
		goto bn
	}
	cn = bc
	W = cm & 2147418113
	goto bm
ad:
	m.StepsLeft = b - 1
	eW = Fn11072(m, p, o, az, ax, ay, f, 10)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		q = ax
		r = bd
		s = f
		t = ay
		u = be
		v = bf
		w = az
		x = 4
		goto a
	}
	bg = eW
	goto ae
af:
	bh = j + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if eZ == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = cq
	if bi == cq {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	cr = bi + 4
	e1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(cr))) = 0
	m.StepsLeft = b - 1
	Fn5847(m, e1, e0)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = j + 16
	m.StepsLeft = b
	return bg
ah:
	e3 = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = e3
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5083(m, aA, 25235656, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		q = aA
		r = bj
		s = f
		t = bk
		u = bl
		v = bm
		w = bn
		x = 5
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	e8 = *(*int32)(unsafe.Add(a, _consts[96]))
	ad = base.B2i32(f != 3) & base.B2i32(f != 0)
	ae = e8
	goto an
ao:
	bp = 0
	fa = m.G1
	if fa == 2 {
		goto bo
	}
	aB = ae
	aC = bp
	aD = o
	af = Z
	aE = N
	bq = ad
	ct = bp
bp:
	fm = m.G1
	if fm == 2 {
		goto bq
	}
	ag = bp
br:
	ft = m.G1
	if ft == 0 {
		goto bs
	}
	aF = ct
bt:
	fv = m.G1
	if aC != 0 {
		goto bu
	}
	cu = 1
bv:
	br = 0
	fw = m.G1
	if base.B2i32(fw == br)|base.B2i32(ag == br) != 0 {
		goto bw
	}
	cv = br
bx:
	if cv != 0 {
		goto by
	}
	O = aC
bz:
	fz = m.G1
	if fz == 0 {
		goto bA
	}
	aG = aB
bB:
	fB = m.G1
	if fB == 0 {
		goto bC
	}
	aH = aG
	ah = af
bD:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(ag == 1) != 0 {
		goto bE
	}
	aI = aH
bF:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(ag == 2) != 0 {
		goto bG
	}
	bs = aI
bH:
	fI = m.G1
	if fI == 0 {
		goto bI
	}
	bt = bs
	cx = ah
bJ:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(ag == 3) != 0 {
		goto bK
	}
	cy = bt
bL:
	fM = m.G1
	if fM == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fW = m.G1
	if fW == 1 {
		q = Z
		r = N
		s = ad
		t = ae
		u = aa
		v = ab
		w = ac
		x = 6
		goto a
	}
	aN = bu
	goto ap
bo:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 28
	fe = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	fg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aB = ff
	aC = fl
	aD = fg
	af = fh
	aE = fi
	bq = fj
	ct = fk
	goto bp
e:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = aM
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = aF
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 28
	bu = 0
	goto i
bq:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ag = fs
	goto br
bs:
	fu = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = fu
	goto bt
bu:
	cu = fv
	goto bv
bw:
	cv = cu
	goto bx
by:
	m.StepsLeft = b - 1
	fx = Fn9538(m, 25209045, 36)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		aJ = aB
		aK = aC
		aL = af
		aM = 0
		goto e
	}
	O = fx
	goto bz
bA:
	fA = *(*int32)(unsafe.Add(a, _consts[96]))
	aG = base.B2i32(fA != aB)
	goto bB
bC:
	if aG != 0 {
		bt = aG
		cx = af
		goto bJ
	}
	aH = af - 1
	ah = aE + 4
	goto bD
bE:
	m.StepsLeft = b - 1
	fD = Fn4016(m, aH, ah)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fE = m.G1
	if fE == cw {
		aJ = aH
		aK = O
		aL = ah
		aM = cw
		goto e
	}
	aI = fD
	goto bF
bG:
	m.StepsLeft = b - 1
	fG = Fn5144(m, O, aD, aF, aI, bq)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		aJ = aI
		aK = O
		aL = ah
		aM = 2
		goto e
	}
	bs = fG
	goto bH
bI:
	bu = bs
	goto i
bK:
	m.StepsLeft = b - 1
	fK = Fn5141(m, O, aD, aF)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aJ = bt
		aK = O
		aL = cx
		aM = 3
		goto e
	}
	cy = fK
	goto bL
bM:
	bu = cy
	goto i
aq:
	fY = m.G1
	if fY == 2 {
		goto bN
	}
	bv = aN
bO:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto bP
	}
	cz = 0
bQ:
	if base.B2i32(f5 == 0)|base.B2i32(cz == 0) != 0 {
		goto bR
	}
bS:
	ge = m.G1
	if ge == 0 {
		goto bT
	}
bU:
	gq = m.G1
	if gq == 1 {
		q = aN
		r = N
		s = ad
		t = ae
		u = aa
		v = ab
		w = ac
		x = 7
		goto a
	}
	goto ar
bN:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	bv = f4
	goto bO
bV:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + cA
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bv
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cA
	goto bU
bP:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cz = gc
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5281(m, bv, 6, 10)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bV
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cH = 0
	gt = m.G1
	if gt == 2 {
		goto bW
	}
	bx = 4
	cJ = cH
bX:
	gA = m.G1
	if gA == 2 {
		goto bY
	}
	cK = cH
bZ:
	gH = m.G1
	if gH == 0 {
		goto b0
	}
	by = bx
	bz = cJ
b1:
	gK = m.G1
	cL = 0
	if base.B2i32(gK == cL)|base.B2i32(cK == cL) != 0 {
		goto b2
	}
b3:
	gM = m.G1
	if gM == 0 {
		goto b4
	}
b5:
	gW = m.G1
	if gW == 1 {
		q = cB
		r = cC
		s = cD
		t = cE
		u = cF
		v = bw
		w = cG
		x = 8
		goto a
	}
	goto av
bW:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 8
	gx = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(cI)))
	gz = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bx = gy
	cJ = gz
	goto bX
b6:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = by
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = bz
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 8
	goto b5
bY:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cK = gG
	goto bZ
b0:
	gI = m.G0
	aO = gI - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bw
	gJ = *(*int32)(unsafe.Add(a, _consts[19]))
	by = gJ
	bz = aO
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5083(m, by, 25350481, bz)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto b6
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, aa, ab, z, ac, e int32
	var o, p, bo, ad, bp, ae, bq, br, af, u, bs, bt, A, B, bu, C int32
	var ag, ah, ai, aj, ak, al, am, bv, an, c, d, q, D, ao, E, ap int32
	var F, aq, g, bw, ar, as, at, au, h, i, av, bx, G, by, aw, bz int32
	var ax, bA, ay, H, az, I, aA, J, K, aB, bB, aC, aD, L, aE, r int32
	var bC, bD, bE, N, O, aF, P, aG, aH, j, aI, aJ, Q, aK, aL, R int32
	var aM, aN, aO, bF, aP, aQ, bG, bH, S, aR, bI, s, aS, bJ, aT, aU int32
	var k, aV, T, bK, bL, bM, bN, U, aW, aX, l, aY, aZ, V, a0, a1 int32
	var W, a2, a3, X, a4, a5, bO, a6, a7, bP, bQ, bR, bS, bT, bU, bV int32
	var a8, bW, bX, bY, bZ, b0, b1, b2, a9, b3, b4, ba, bb, Y, b5, bc int32
	var bd, b6, b7, b8, b9, ca, cb, cc, be, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co int32
	var f, n, v, cp, w, x, y int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto f
	}
	Z = t
g:
	bm = m.G1
	if bm == 0 {
		goto h
	}
i:
	bO = m.G1
	a6 = 0
	if base.B2i32(bO == a6)|base.B2i32(Z == a6) != 0 {
		goto j
	}
k:
	cj = m.G1
	if cj == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	m.StepsLeft = b
	return 0
f:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Z = bl
	goto g
h:
	bn = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aa = 8
	ab = *(*int32)(unsafe.Add(a, uint32(bn+aa)))
	z = *(*int32)(unsafe.Add(a, uint32(ab+aa)))
	ac = 16
	e = *(*int32)(unsafe.Add(a, uint32(z+ac)))
	f = *(*int64)(unsafe.Add(a, uint32(e+ac)))
	o = base.I32_wrap_i64(f)
	if o&1 == 0 {
		goto n
	}
	af = int32(uint32(o)>>1) & 127
	u = base.I32_wrap_i64(int64(uint64(f)>>48)) & 255
o:
	if u != af {
		goto p
	}
	A = t
q:
	B = l1 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ag = bu - C<<2
	if base.I32_wrap_i64(f&1) != 0 {
		goto r
	}
	ah = o
	ai = u
	aj = ag
	ak = C
	al = A
	am = B
s:
	bv = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	c = ai
	d = aj
	q = ak
	D = al
	ao = am
	E = bv
t:
	ap = 28
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = 2
	g = d + F<<(uint(aq)%32)
	bw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(l1-ap) <= uint32(g+bw<<(uint(aq)%32)+ap) {
		goto a
	}
	ar = 2
	as = d + E<<(uint(ar)%32) - c<<(uint(ar)%32)
	if c <= 0 {
		goto u
	}
	at = c & 3
	if 4 <= uint32(c) {
		goto v
	}
	az = 0
w:
	I = 2
	aA = az << (uint(I) % 32)
	J = d + (aA + E<<(uint(I)%32) - c<<(uint(I)%32))
	K = aA + D
	aB = at
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	aC = 4
	aD = aB - 1
	if aD != 0 {
		J = J + aC
		K = K + aC
		aB = aD
		goto x
	}
	L = c
b:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(as+L<<2))) = aE
	n = *(*int64)(unsafe.Add(a, uint32(e+16)))
	r = base.I32_wrap_i64(n)
	if r&aE == 0 {
		goto y
	}
	if n&512 != 0 {
		goto z
	}
	x = n
	S = 0
c:
	aR = base.I32_wrap_i64(x)
	if aR&1 == 0 {
		goto A
	}
	s = base.I32_wrap_i64(int64(uint64(x)>>40)) & 255
B:
	aS = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(z+aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = d - aU
	k = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	aV = 28
	T = k - aV
	bK = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	if uint32(T) <= uint32(g+bK<<2+aV) {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	U = F - s
	if U <= 0 {
		goto d
	}
	aW = U & 7
	aX = 0
	if uint32(s-F) <= 4294967288 {
		goto C
	}
	a0 = aX
D:
	a1 = 2
	W = d + (s<<(uint(a1)%32) + a0<<(uint(a1)%32))
	a2 = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	a3 = a2 - 1
	if a3 != 0 {
		W = W + 4
		a2 = a3
		goto E
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	X = 8
	a4 = g + X
	*(*int32)(unsafe.Add(a, uint32(a4))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(g+4))) = bL
	*(*int64)(unsafe.Add(a, uint32(k-X))) = 0
	a5 = 12
	*(*int32)(unsafe.Add(a, uint32(k-a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(k-20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(k-24))) = g + a5
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + S<<2
	*(*int32)(unsafe.Add(a, uint32(k-16))) = bM
	*(*int32)(unsafe.Add(a, uint32(l0+X))) = T
	m.StepsLeft = b
	return 10
r:
	an = 255
	c = u
	d = ag
	q = C
	D = A
	ao = B
	E = base.I32_wrap_i64(int64(uint64(f)>>56)) + int32(uint32(o)>>24) + base.I32_wrap_i64(int64(uint64(f)>>32))&an + int32(uint32(o)>>10)&1 + base.I32_wrap_i64(int64(uint64(f)>>48))&an
	goto t
F:
	bq = *(*int32)(unsafe.Add(a, uint32(p+28)))
	br = *(*int32)(unsafe.Add(a, uint32(p+24)))
	af = bq
	u = br
	goto o
n:
	p = base.I32_wrap_i64(f)
	if p != -24 {
		goto G
	}
H:
	ad = l1 + 4
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ah = p
	ai = t
	aj = bp - ae<<2
	ak = ae
	al = t
	am = ad
	goto s
G:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bo&48 != 0 {
		goto F
	}
	goto H
p:
	bs = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = bs + bt<<2
	goto q
a:
	goto i
u:
	L = 0
	goto b
v:
	au = 0
	h = as
	i = D
	av = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	G = 4
	by = *(*int32)(unsafe.Add(a, uint32(i+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = by
	aw = 8
	bz = *(*int32)(unsafe.Add(a, uint32(i+aw)))
	*(*int32)(unsafe.Add(a, uint32(h+aw))) = bz
	ax = 12
	bA = *(*int32)(unsafe.Add(a, uint32(i+ax)))
	*(*int32)(unsafe.Add(a, uint32(h+ax))) = bA
	ay = 16
	H = av - G
	if au-c&2147483644 != H {
		h = h + ay
		i = i + ay
		av = H
		goto I
	}
	if at == 0 {
		L = c
		goto b
	}
	az = 0 - H
	goto w
e:
	aF = q - O
	P = N - aF
	if 0 < P {
		goto J
	}
	w = n
K:
	aO = base.I32_wrap_i64(w)
	if aO&1 == 0 {
		goto L
	}
	aP = base.I32_wrap_i64(int64(uint64(w) >> 56))
M:
	aQ = 2
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32((aP^-1)<<(uint(aQ)%32)+bG+aF<<(uint(aQ)%32))))
	x = w
	S = bH
	goto c
z:
	N = base.I32_wrap_i64(int64(uint64(n) >> 56))
	O = int32(uint32(r) >> 24)
	goto e
N:
	bD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(r+8)))
	N = bD
	O = bE
	goto e
y:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bC&2 != 0 {
		goto N
	}
	x = n
	S = 0
	goto c
J:
	aG = P & 7
	aH = 0
	if uint32(q-(O+N)) <= 4294967288 {
		goto O
	}
	aK = aH
P:
	aL = 2
	R = d + (q<<(uint(aL)%32) + aK<<(uint(aL)%32))
	aM = aG
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
	aN = aM - 1
	if aN != 0 {
		R = R + 4
		aM = aN
		goto Q
	}
R:
	cp = *(*int64)(unsafe.Add(a, uint32(e+16)))
	w = cp
	goto K
O:
	j = d + q<<2
	aI = aH
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	*(*int64)(unsafe.Add(a, uint32(j+24))) = v
	*(*int64)(unsafe.Add(a, uint32(j+16))) = v
	aJ = 8
	*(*int64)(unsafe.Add(a, uint32(j+aJ))) = v
	Q = aI + aJ
	if P&2147483640 != Q {
		j = j + 32
		aI = Q
		goto S
	}
	if aG == 0 {
		goto R
	}
	aK = Q
	goto P
L:
	bF = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aP = bF
	goto M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	s = bI
	goto B
C:
	l = d + s<<2
	aY = aX
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = y
	*(*int64)(unsafe.Add(a, uint32(l+24))) = y
	*(*int64)(unsafe.Add(a, uint32(l+16))) = y
	aZ = 8
	*(*int64)(unsafe.Add(a, uint32(l+aZ))) = y
	V = aY + aZ
	if U&2147483640 != V {
		l = l + 32
		aY = V
		goto T
	}
	if aW == 0 {
		goto d
	}
	a0 = V
	goto D
j:
	a7 = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	a8 = a7
V:
	bW = m.G1
	if bW == 2 {
		goto W
	}
	a9 = a7
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	Y = a8
Z:
	b5 = m.G1
	bc = 0
	if base.B2i32(b5 == bc)|base.B2i32(a9 == bc) != 0 {
		goto aa
	}
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
ad:
	ci = m.G1
	if ci == 1 {
		goto m
	}
	goto k
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	a8 = bV
	goto V
ae:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + be
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + be
	goto ad
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	a9 = b2
	goto X
Y:
	b4 = m.G0
	ba = b4 - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	Y = bb
	goto Z
aa:
	bd = 1
	m.StepsLeft = b - 1
	Fn10843(m, Y, bd)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == bd {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, aq, c, f, ae, bu, bv, aU, aV, aW, aX int32
	var ar, U, D, as, E, cZ, c0, c1, c2, c3, c4, c5, h, c6, c7, bw int32
	var d, at, c8, bx, c9, by, au, av, aw, aY, ax, da, bz, db, aZ, ay int32
	var N, a0, V, dc, bA, dd, de, df, dg, dh, bB, az, O, i, j, l int32
	var di, dj, dk, W, dl, dm, aA, dn, af, B, do, dp, dq, a1, bC, bD int32
	var bE, F, G, H, aB, aC, ag, X, dr, ds, dt, du, dv, dw, C, dx int32
	var bF, bG, a2, bH, aD, ah, ai, dy, bI, aE, dz, dA, bJ, dB, bK, bL int32
	var bM, aj, ak, al, Y, Z, I, J, K, dC, dD, aF, aG, aH, dE, dF int32
	var dG, bN, dH, bO, dI, a3, dJ, bP, bQ, dK, bR, dL, dM, bS, bT, aI int32
	var aJ, am, an, ao, ap, dN, aK, dO, dP, dQ, dR, dS, P, dT, dU, dV int32
	var dW, dX, dY, dZ, aL, a4, a5, a6, a7, a8, bU, d0, d1, d2, d3, d4 int32
	var d5, d6, bV, d7, bW, Q, bX, d8, d9, a9, bY, bZ, aM, ea, b0, eb int32
	var ec, b1, L, ed, ee, ef, eg, eh, ei, ej, ek, R, el, em, en, b2 int32
	var eo, aa, ep, aN, eq, b3, er, b4, es, b5, aO, aP, aQ, et, aR, eu int32
	var ev, ew, ex, ey, ab, ez, eA, eB, eC, eD, eE, aS, ba, bb, bc, bd int32
	var b6, eF, eG, eH, eI, eJ, eK, eL, b7, eM, b8, S, b9, eN, eO, be int32
	var ca, cb, aT, eP, cc, eQ, eR, cd, T, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, ac, e0, e1, e2, ce, e3, cf, cg, ch, bf, bg, ci, e4, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, e5, cj, e6, e7, e8, e9, fa int32
	var fb, fc, ck, fd, fe, ff, fg, fh, fi, fj, cl, fk, fl, bs, fm, cm int32
	var cn, fn, fo, fp, fq, fr, fs, ft, fu, co, fv, fw, fx, fy, fz, fA int32
	var fB, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, fC, cA, fD, fE int32
	var fF, fG, fH, fI, fJ, cB, fK, fL, fM, fN, fO, fP, fQ, cC, fR, fS int32
	var ad, bt, fT, cD, fU, fV, fW, fX, fY, fZ, f0, f1, cE, f2, f3, f4 int32
	var f5, f6, f7, f8, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, f9, ga, gb, gc, gd, ge, g, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq int64
	_, _ = fn, fU
	k = 0
	cF = m.G1
	if cF == 2 {
		goto g
	}
	aq = l0
	c = l1
	f = l2
	ae = l3
	bu = k
	bv = k
	aU = k
	aV = k
	aW = k
	aX = k
	ar = k
	U = k
	D = k
	as = k
	E = k
h:
	cZ = m.G1
	if cZ == 2 {
		goto i
	}
	h = k
j:
	c6 = m.G1
	if c6 == 0 {
		goto k
	}
	d = bu
	at = bv
l:
	c8 = m.G1
	if c8 == 0 {
		goto m
	}
	au = at
	av = aU
	aw = aV
	aY = aW
	ax = aX
n:
	da = m.G1
	bz = 0
	if base.B2i32(da == bz)|base.B2i32(h == bz) != 0 {
		goto o
	}
p:
	aZ = au
	ay = av
	N = aw
	a0 = aY
	V = ax
q:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	de = m.G1
	if de == 0 {
		goto t
	}
	az = ae
	O = aZ
	i = a0
	j = ar
	l = as
u:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	W = az
w:
	dl = m.G1
	if dl == 0 {
		goto x
	}
	aA = ay
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
	af = aA
	B = U
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	bE = W
	F = N
	G = V
	H = E
E:
	aB = bE
	aC = O
	ag = af
	X = D
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if dr == 0 {
		goto G
	}
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	C = aC
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	aD = aB
	ah = ag
	ai = X
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	aE = aD
P:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	bJ = aE
S:
	dB = m.G1
	if dB == 0 {
		goto T
	}
	bM = bJ
U:
	aj = bM
	ak = C
	al = ah
	Y = F
	Z = G
	I = B
	J = ai
	K = H
b:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	aF = aj
	aG = ak
	aH = al
W:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
Y:
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	aI = aF
	aJ = aG
	am = aH
	an = Y
	ao = i
	ap = Z
aa:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 8) != 0 {
		goto ab
	}
	aa = aI
ac:
	ep = m.G1
	if ep != 0 {
		goto ad
	}
	aN = base.B2i32(f != 2)
ae:
	eq = m.G1
	if eq == 0 {
		goto af
	}
	aO = c
	aP = aN
	aQ = am
ag:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(h == 9) != 0 {
		goto ah
	}
	cf = aa
ai:
	cg = aO
	ch = aP
	bf = cf
	bg = aJ
	ci = aQ
aj:
	e4 = m.G1
	if e4 == 0 {
		goto ak
	}
	bh = cg
	bi = ch
	bj = bf
	bk = bg
	bl = ci
	bm = an
	bn = ao
	bo = ap
	bp = I
	bq = J
	br = K
al:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 10) != 0 {
		goto am
	}
an:
	fB = m.G1
	if fB == 0 {
		goto ao
	}
	cp = bh
	cq = bi
	cr = bj
	cs = bk
	ct = bl
	cu = bm
	cv = bn
	cw = bo
	cx = bp
	cy = bq
	cz = br
ap:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(h == 11) != 0 {
		goto aq
	}
ar:
	f8 = m.G1
	if f8 == 0 {
		goto as
	}
	m.StepsLeft = b
	return
g:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 60
	cJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = cK
	c = cY
	f = cL
	ae = cM
	bu = cN
	bv = cO
	aU = cP
	aV = cQ
	aW = cR
	aX = cS
	ar = cT
	U = cU
	D = cV
	as = cW
	E = cX
	goto h
a:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = A
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = z
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 60
	m.StepsLeft = b
	return
i:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	h = c5
	goto j
k:
	c7 = m.G0
	bw = c7 + -64
	m.G0 = bw
	d = bw
	at = base.B2i32(f == 2)
	goto l
m:
	if at != 0 {
		aZ = at
		ay = aU
		N = aV
		a0 = aW
		V = aX
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+200)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	by = *(*int32)(unsafe.Add(a, uint32(c+204)))
	au = by - bx
	av = c + 4
	aw = c + 276
	aY = by
	ax = bx - c9
	goto n
o:
	m.StepsLeft = b - 1
	Fn11682(m, av, aw, ax, au, 269)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		n = c
		o = f
		p = ae
		q = au
		r = av
		s = aw
		t = aY
		u = ax
		v = ar
		w = U
		x = D
		y = as
		z = E
		A = 0
		goto a
	}
	goto p
r:
	m.StepsLeft = b - 1
	Fn11987(m, c)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dd = m.G1
	if dd == bA {
		n = c
		o = f
		p = ae
		q = aZ
		r = ay
		s = N
		t = a0
		u = V
		v = ar
		w = U
		x = D
		y = as
		z = E
		A = bA
		goto a
	}
	goto s
t:
	df = *(*int32)(unsafe.Add(a, uint32(c+192)))
	dg = *(*int32)(unsafe.Add(a, uint32(c+188)))
	dh = *(*int32)(unsafe.Add(a, uint32(c+184)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	bB = ae + 1
	az = bB & 65535
	O = bB
	i = dg
	j = df
	l = dh
	goto u
v:
	m.StepsLeft = b - 1
	dj = Fn12176(m, c, az)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		n = c
		o = f
		p = az
		q = O
		r = ay
		s = N
		t = i
		u = V
		v = j
		w = U
		x = D
		y = l
		z = E
		A = 2
		goto a
	}
	W = dj
	goto w
x:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aA = base.B2i32(dm == 51)
	goto y
z:
	if aA != 0 {
		aj = W
		ak = O
		al = aA
		Y = N
		Z = V
		I = U
		J = D
		K = E
		goto b
	}
	af = d + 40
	B = c + 156
	goto A
B:
	m.StepsLeft = b - 1
	Fn11724(m, B, af, W)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		n = c
		o = f
		p = W
		q = O
		r = af
		s = N
		t = i
		u = V
		v = j
		w = B
		x = D
		y = l
		z = E
		A = 3
		goto a
	}
	goto C
D:
	a1 = c + 196
	bC = *(*int32)(unsafe.Add(a, uint32(a1)))
	bD = base.B2i32(bC != 3)
	if bC != 3 {
		aj = bD
		ak = O
		al = af
		Y = N
		Z = a1
		I = B
		J = D
		K = E
		goto b
	}
	bE = bD
	F = c + 44
	G = a1
	H = O & 65535
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(F))) = 4224
	goto H
I:
	m.StepsLeft = b - 1
	Fn11987(m, c)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		n = c
		o = f
		p = aB
		q = aC
		r = ag
		s = F
		t = i
		u = G
		v = j
		w = B
		x = X
		y = l
		z = H
		A = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	dv = Fn12176(m, c, H)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		n = c
		o = f
		p = aB
		q = aC
		r = ag
		s = F
		t = i
		u = G
		v = j
		w = B
		x = X
		y = l
		z = H
		A = 5
		goto a
	}
	C = dv
	goto L
M:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	bG = base.B2i32(bF == 51)
	if bF == 51 {
		aj = bG
		ak = C
		al = ag
		Y = F
		Z = G
		I = B
		J = X
		K = H
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a2 == -1 {
		bh = c
		bi = f
		bj = bG
		bk = C
		bl = a2
		bm = F
		bn = i
		bo = G
		bp = B
		bq = X
		br = H
		goto al
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aD = bH
	ah = a2
	ai = base.B2i32(bH&31 == 0)
	goto N
O:
	if ai != 0 {
		aE = d + 40
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD + 4
	bI = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bI
	bJ = bI
	goto S
Q:
	m.StepsLeft = b - 1
	Fn11724(m, B, aE, C)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		n = c
		o = f
		p = aE
		q = C
		r = ah
		s = F
		t = i
		u = G
		v = j
		w = B
		x = ai
		y = l
		z = H
		A = 6
		goto a
	}
	goto R
T:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	bL = base.B2i32(bK == 3)
	if bK == 3 {
		aB = bL
		aC = C
		ag = ah
		X = ai
		goto F
	}
	bM = bL
	goto U
V:
	if l != 105 {
		cp = c
		cq = f
		cr = aj
		cs = ak
		ct = al
		cu = Y
		cv = i
		cw = Z
		cx = I
		cy = J
		cz = K
		goto ap
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = c + 156
	aG = dD
	aH = d + 40
	goto W
X:
	m.StepsLeft = b - 1
	Fn11725(m, aF, aG, aH)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		n = c
		o = f
		p = aF
		q = aG
		r = aH
		s = Y
		t = i
		u = Z
		v = j
		w = I
		x = J
		y = l
		z = K
		A = 7
		goto a
	}
	goto Y
Z:
	bN = c + 28
	dH = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dH + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	dI = *(*int32)(unsafe.Add(a, uint32(c+172)))
	a3 = i - dI
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bP == 0 {
		goto at
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(dK+bP<<2-4)))
	dL = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bS = j - i
	bT = dL - a3 + dM
au:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a3
	gi = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gk
	aI = d + 32
	aJ = 0
	am = bO
	an = d + 24
	ao = d + 16
	ap = dJ
	goto aa
at:
	bQ = j - i
	bS = bQ
	bT = bQ
	goto au
ab:
	aK = 0
	dO = m.G1
	if dO == 2 {
		goto av
	}
	aL = ap
	a4 = am
	a5 = aK
	a6 = aI
	a7 = an
	a8 = ao
	bU = aK
aw:
	d0 = m.G1
	if d0 == 2 {
		goto ax
	}
	bV = aK
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	Q = bU
	bX = aK
aA:
	d8 = m.G1
	if d8 == 0 {
		goto aB
	}
aC:
	ea = m.G1
	b0 = 0
	if base.B2i32(ea == b0)|base.B2i32(bV == b0) != 0 {
		goto aD
	}
	b1 = Q
aE:
	L = b1
aF:
	ed = m.G1
	if ed == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eo = m.G1
	if eo == 1 {
		n = c
		o = f
		p = aI
		q = aJ
		r = am
		s = an
		t = ao
		u = ap
		v = j
		w = I
		x = J
		y = l
		z = K
		A = 8
		goto a
	}
	aa = b2
	goto ac
av:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 28
	dS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	dU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(P)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aL = dT
	a4 = dZ
	a5 = dU
	a6 = dV
	a7 = dW
	a8 = dX
	bU = dY
	goto aw
aH:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = Q
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	b2 = 0
	goto c
ax:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bV = d6
	goto ay
az:
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = bW
	bX = base.B2i32(bW == 0)
	goto aA
aB:
	if bX != 0 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bY = d9 - a9
	bZ = Q + a9
	aM = (-12 - bZ) & 3
	if uint32(bY) < uint32(aM) {
		goto d
	}
	if !(uint32(bY-aM) < 32) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = aM + a9 + 32
		L = aM + (bZ + 12)
		goto aF
	}
d:
	goto aC
aD:
	m.StepsLeft = b - 1
	eb = Fn11616(m, aL, 32, 4)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aH
	}
	b1 = eb
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a4
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(a5)
	ee = 146
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ee)
	gl = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = gn
	b2 = L
	goto c
ad:
	aN = f
	goto ae
af:
	if aN != 0 {
		b3 = c + 28
		er = *(*int32)(unsafe.Add(a, uint32(b3)))
		b4 = er + 1
		*(*int32)(unsafe.Add(a, uint32(b3))) = b4
		es = *(*int32)(unsafe.Add(a, uint32(c)))
		b5 = 8
		gp = *(*int64)(unsafe.Add(a, uint32(aa+b5)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = gp
		aO = es
		aP = d + b5
		aQ = b4
		goto ag
	}
	cg = c
	ch = aN
	bf = aa
	bg = 9
	ci = am
	goto aj
ah:
	aR = 0
	eu = m.G1
	if eu == 2 {
		goto aI
	}
	aS = aO
	ba = aQ
	bb = aR
	bc = aP
	bd = aa
	b6 = aR
aJ:
	eF = m.G1
	if eF == 2 {
		goto aK
	}
	b7 = aR
aL:
	eM = m.G1
	if eM == 0 {
		goto aM
	}
	S = b6
	b9 = aR
aN:
	eN = m.G1
	if eN == 0 {
		goto aO
	}
aP:
	eP = m.G1
	cc = 0
	if base.B2i32(eP == cc)|base.B2i32(b7 == cc) != 0 {
		goto aQ
	}
	cd = S
aR:
	T = cd
aS:
	eS = m.G1
	if eS == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e3 = m.G1
	if e3 == 1 {
		n = aO
		o = aP
		p = aa
		q = aJ
		r = aQ
		s = an
		t = ao
		u = ap
		v = j
		w = I
		x = J
		y = l
		z = K
		A = 9
		goto a
	}
	cf = ce
	goto ai
aI:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 24
	ey = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ab)))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aS = ez
	ba = eE
	bb = eA
	bc = eB
	bd = eC
	b6 = eD
	goto aJ
aU:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = S
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 24
	ce = 0
	goto e
aK:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	b7 = eL
	goto aL
aM:
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	S = b8
	b9 = base.B2i32(b8 == 0)
	goto aN
aO:
	if b9 != 0 {
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(S+4)))
	be = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ca = eO - be
	cb = S + be
	aT = (-12 - cb) & 3
	if uint32(ca) < uint32(aT) {
		goto f
	}
	if !(uint32(ca-aT) < 20) {
		*(*int32)(unsafe.Add(a, uint32(S+8))) = aT + be + 20
		T = aT + (cb + 12)
		goto aS
	}
f:
	goto aP
aQ:
	m.StepsLeft = b - 1
	eQ = Fn11616(m, aS, 20, 4)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto aU
	}
	cd = eQ
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ba
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(bb)
	eT = 51
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(eT)
	gq = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = gq
	ce = T
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aq))) = bf
	m.G0 = d - -64
	m.StepsLeft = b
	return
am:
	cj = 0
	e6 = m.G1
	if e6 == 2 {
		goto aV
	}
	ck = cj
aW:
	fd = m.G1
	if fd == 2 {
		goto aX
	}
	cl = cj
aY:
	fk = m.G1
	if fk == 0 {
		goto aZ
	}
	bs = ck
a0:
	fm = m.G1
	cm = 0
	if base.B2i32(fm == cm)|base.B2i32(cl == cm) != 0 {
		goto a1
	}
a2:
	fp = m.G1
	if fp == 0 {
		goto a3
	}
a4:
	fA = m.G1
	if fA == 1 {
		n = bh
		o = bi
		p = bj
		q = bk
		r = bl
		s = bm
		t = bn
		u = bo
		v = j
		w = bp
		x = bq
		y = l
		z = br
		A = 10
		goto a
	}
	goto an
aV:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	ck = fc
	goto aW
a5:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + co
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bs
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + co
	goto a4
aX:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cl = fj
	goto aY
aZ:
	fl = *(*int32)(unsafe.Add(a, _consts[97]))
	bs = fl
	goto a0
a1:
	cn = 1
	m.StepsLeft = b - 1
	fn = Fn12686(m, 25393853, 33, cn, bs)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cn {
		goto a5
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cA = 0
	fD = m.G1
	if fD == 2 {
		goto a6
	}
	cB = cA
a7:
	fK = m.G1
	if fK == 2 {
		goto a8
	}
	cC = cA
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	bt = cB
bb:
	fT = m.G1
	cD = 0
	if base.B2i32(fT == cD)|base.B2i32(cC == cD) != 0 {
		goto bc
	}
bd:
	fW = m.G1
	if fW == 0 {
		goto be
	}
bf:
	f7 = m.G1
	if f7 == 1 {
		n = cp
		o = cq
		p = cr
		q = cs
		r = ct
		s = cu
		t = cv
		u = cw
		v = j
		w = cx
		x = cy
		y = l
		z = cz
		A = 11
		goto a
	}
	goto ar
a6:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cB = fJ
	goto a7
bg:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cE = 4
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + cE
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = bt
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cE
	goto bf
a8:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cC = fQ
	goto a9
ba:
	fS = m.G0
	ad = fS - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 7020
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 25260105
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(ad))) = 25319437
	bt = ad
	goto bb
bc:
	m.StepsLeft = b - 1
	fU = Fn12680(m, 28479440, 25402732, bt)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bg
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
