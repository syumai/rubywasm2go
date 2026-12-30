package p101

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p91"
	"math"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bX, bY, bZ, b0, b1, z, b2, b3, b4, b5, b6, b7, b8, c, A int32
	var w, aV, x, y, aW, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aX int32
	var ci, Y, J, cj, aY, ck, cl, B, cm, aZ, cn, co, a0, cp, av, cq int32
	var d, cr, a1, a2, a3, a4, C, a5, aw, D, cs, K, a6, ax, ay, az int32
	var ct, cu, cv, L, a7, cw, a8, cx, N, cy, a9, ba, aA, Z, e, O int32
	var cz, aa, aB, aC, cA, cB, cC, bb, cD, bc, bd, cE, be, f, ab, cF int32
	var cG, cH, r, cI, cJ, cK, aD, cL, cM, s, bf, cN, cO, cP, aE, cQ int32
	var H, cR, cS, cT, cU, cV, cW, ac, cX, bg, cY, ad, cZ, c0, c1, c2 int32
	var c3, ae, c4, c5, c6, h, bh, bi, c7, c8, c9, da, db, dc, dd, bj int32
	var de, df, bk, bl, af, bm, t, dg, dh, di, aF, bn, bo, P, bp, bq int32
	var aG, br, bs, dj, bt, bu, aH, dk, bv, dl, dm, bw, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, ag, dz, dA, dB, dC, dD, dE, dF int32
	var ah, u, dG, bx, dH, ai, dI, dJ, dK, dL, dM, aj, dN, dO, dP, i int32
	var by, bz, dQ, dR, dS, dT, dU, dV, dW, bA, dX, dY, bB, bC, ak, bD int32
	var v, dZ, d0, d1, aI, bE, bF, Q, bG, bH, aJ, bI, bJ, d2, bK, bL int32
	var aK, d3, bM, d4, d5, bN, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, al, ei, ej, ek, el, em, en, E, eo, ep, eq, R, er, es int32
	var et, am, eu, an, ev, bO, ew, ao, ex, bP, ey, ez, aL, eA, bQ, bR int32
	var aM, eB, aN, bS, bT, bU, aO, ap, aP, aQ, aR, aS, eC, I, S, T int32
	var U, V, W, eD, eE, eF, aq, X, ar, as, at, au, eG, eH, eI, j int32
	var k, l, n, o, p, q, eJ, eK, eL, eM, eN, eO, F, eP, eQ, eR int32
	var eS, aT, eT, bV, eU, aU, eV, bW float64
	G = 0
	bX = m.G1
	if bX == 2 {
		goto i
	}
	c = l0
	A = l1
	w = G
	aV = G
	x = G
	y = G
	aW = G
j:
	b9 = m.G1
	if b9 == 2 {
		goto k
	}
	g = G
l:
	cg = m.G1
	if cg == 0 {
		goto m
	}
	Y = aV
	J = aW
n:
	cj = m.G1
	aY = 0
	if base.B2i32(cj == aY)|base.B2i32(g == aY) != 0 {
		goto o
	}
	B = Y
p:
	cm = m.G1
	if B != 0 {
		goto q
	}
	aZ = 1
r:
	if aZ != 0 {
		goto s
	}
	d = A
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	C = w
	a5 = B
	aw = x
	D = y
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	ay = a5
	az = aw
x:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	L = ay
	a7 = az
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	aA = C
	Z = L
	e = a7
	O = D
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	aC = aA
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	bb = aC
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	f = bb
	ab = Z
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	r = O
N:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	aD = ab
P:
	cL = m.G1
	cM = m.G1
	if cM != 0 {
		goto Q
	}
	s = base.B2i32(aD == r)
R:
	if s != 0 {
		goto S
	}
	bf = 1
T:
	if bf != 0 {
		goto U
	}
	H = d
V:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 8) != 0 {
		goto Y
	}
Z:
	cV = m.G1
	if cV == 0 {
		goto aa
	}
	ac = c
ab:
	cX = m.G1
	if ac != 0 {
		goto ac
	}
	bg = 1
ad:
	if bg != 0 {
		goto ae
	}
af:
	dD = m.G1
	if dD == 0 {
		goto ag
	}
	ah = ac
	u = H
ah:
	dG = m.G1
	if ah != 0 {
		goto ai
	}
	bx = 1
aj:
	if bx != 0 {
		goto ak
	}
al:
	em = m.G1
	if em == 0 {
		goto am
	}
	E = ah
an:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 11) != 0 {
		goto ao
	}
	R = e
ap:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
	am = f
ar:
	eu = m.G1
	if eu != 0 {
		goto as
	}
	an = base.B2i32(E&u&1 == 0)
at:
	ev = m.G1
	if ev == 0 {
		goto au
	}
	ao = E
av:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 13) != 0 {
		goto aw
	}
	aL = ao
ax:
	eA = m.G1
	if eA != 0 {
		goto ay
	}
	bQ = base.B2i32(aL != 0)
az:
	bR = aL
	aM = bQ
aA:
	eB = m.G1
	if eB == 0 {
		goto aB
	}
	bT = bR
	bU = aM
aC:
	aO = bT
	ap = bU
	aP = am
	aQ = an
	aR = R
	aS = r
d:
	eC = m.G1
	if eC == 0 {
		goto aD
	}
	I = aO
	S = ap
	T = aP
	U = aQ
	V = aR
	W = aS
b:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 14) != 0 {
		goto aE
	}
aF:
	eF = m.G1
	if eF == 0 {
		goto aG
	}
	aq = I
	X = S
	ar = T
	as = U
	at = V
	au = W
c:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 15) != 0 {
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
i:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = b2
	A = b8
	w = b3
	aV = b4
	x = b5
	y = b6
	aW = b7
	goto j
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = q
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = J
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 28
	m.StepsLeft = b
	return 0
k:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto l
m:
	ch = m.G0
	aX = ch - 16
	m.G0 = aX
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = ci
	J = aX
	goto n
o:
	m.StepsLeft = b - 1
	ck = Fn6075(m, A, Y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		j = c
		k = A
		l = w
		n = Y
		o = x
		p = y
		q = 0
		goto a
	}
	B = ck
	goto p
q:
	aZ = cm
	goto r
s:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 1) != 0 {
		goto aK
	}
	av = A
aL:
	cq = m.G1
	if cq == 0 {
		aO = c
		ap = av
		aP = w
		aQ = B
		aR = x
		aS = y
		goto d
	}
	d = av
	goto t
aK:
	m.StepsLeft = b - 1
	co = Fn376(m, c, A)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cp = m.G1
	if cp == a0 {
		j = c
		k = A
		l = w
		n = B
		o = x
		p = y
		q = a0
		goto a
	}
	av = co
	goto aL
u:
	if c == 0 {
		I = c
		S = d
		T = w
		U = B
		V = x
		W = y
		goto b
	}
	if c&3 != 0 {
		I = c
		S = d
		T = w
		U = B
		V = x
		W = y
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(a1&31 != 12)
	if a1&31 != 12 {
		I = c
		S = d
		T = w
		U = a2
		V = x
		W = y
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = a3 & -2
	C = a3
	a5 = a2
	aw = a4
	D = a4
	goto v
w:
	K = aw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = base.B2i32(K == 17201076)
	if K == 17201076 {
		L = a6
		a7 = K
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if ax != 0 {
		K = ax
		goto aM
	}
	ay = a6
	az = ax
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, D, 17201076)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = c
		k = d
		l = C
		n = ay
		o = az
		p = D
		q = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a8 = c + 20
	if C&1 == 0 {
		goto aN
	}
	N = a8
aO:
	if d == 0 {
		aq = c
		X = d
		ar = C
		as = L
		at = N
		au = D
		goto c
	}
	if d&3 != 0 {
		aq = c
		X = d
		ar = C
		as = L
		at = N
		au = D
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy&31 != 12 {
		aq = c
		X = d
		ar = C
		as = L
		at = N
		au = D
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = a9 & -2
	aA = ba
	Z = ba
	e = N
	O = a9
	goto D
aN:
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	N = cx
	goto aO
E:
	aa = aA
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 17201076 {
		bb = aa
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aB != 0 {
		aa = aB
		goto aP
	}
	aC = aB
	goto F
G:
	m.StepsLeft = b - 1
	Fn4019(m, Z, 17201076)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = c
		k = d
		l = aC
		n = Z
		o = e
		p = O
		q = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bc = d + 20
	bd = O & 1
	if bd != 0 {
		goto aQ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = cE
aR:
	f = be
	ab = bd
	goto L
aQ:
	be = bc
	goto aR
M:
	m.StepsLeft = b - 1
	cG = Fn370(m, e)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = c
		k = d
		l = f
		n = ab
		o = e
		p = O
		q = 4
		goto a
	}
	r = cG
	goto N
O:
	m.StepsLeft = b - 1
	cJ = Fn370(m, f)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = c
		k = d
		l = f
		n = ab
		o = e
		p = r
		q = 5
		goto a
	}
	aD = cJ
	goto P
Q:
	s = aD
	goto R
S:
	bf = cL
	goto T
U:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 6) != 0 {
		goto aS
	}
	aE = d
aT:
	cQ = m.G1
	if cQ == 0 {
		aO = c
		ap = aE
		aP = f
		aQ = s
		aR = e
		aS = r
		goto d
	}
	H = aE
	goto V
aS:
	m.StepsLeft = b - 1
	cO = Fn376(m, c, d)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = c
		k = d
		l = f
		n = s
		o = e
		p = r
		q = 6
		goto a
	}
	aE = cO
	goto aT
W:
	m.StepsLeft = b - 1
	Fn375(m, c, e)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = c
		k = H
		l = f
		n = s
		o = e
		p = r
		q = 7
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn375(m, H, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = c
		k = H
		l = f
		n = s
		o = e
		p = r
		q = 8
		goto a
	}
	goto Z
aa:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = base.B2i32(cW&128 == 0)
	goto ab
ac:
	bg = cX
	goto ad
ae:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 9) != 0 {
		goto aU
	}
aV:
	goto af
aU:
	ad = 0
	cZ = m.G1
	if cZ == 2 {
		goto aW
	}
	h = e
	bh = ad
	bi = ad
	aT = float64(0)
aX:
	c7 = m.G1
	if c7 == 2 {
		goto aY
	}
	bj = ad
aZ:
	de = m.G1
	if de == 0 {
		goto a0
	}
	af = bh
	bm = ad
	t = bi
a1:
	dg = m.G1
	if dg == 0 {
		goto a2
	}
	aH = af
a3:
	dk = m.G1
	bv = 0
	if base.B2i32(dk == bv)|base.B2i32(bj == bv) != 0 {
		goto a4
	}
	bV = aT
a5:
	dm = m.G1
	if dm == 0 {
		goto a6
	}
e:
	ds = m.G1
	if ds == 0 {
		goto a7
	}
f:
	dC = m.G1
	if dC == 1 {
		j = ac
		k = H
		l = f
		n = s
		o = e
		p = r
		q = 9
		goto a
	}
	goto aV
aW:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(ae)+12))
	h = c4
	bh = c5
	bi = c6
	aT = eS
	goto aX
a8:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(ag)+12)) = aT
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	goto f
aY:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bj = dd
	goto aZ
a0:
	df = m.G0
	bk = df - 16
	m.G0 = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bl
	bm = bl & 4
	t = bk
	goto a1
a2:
	if bm != 0 {
		goto e
	}
	if af&2 != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af | 2
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bn = 63
	bo = *(*int32)(unsafe.Add(a, uint32(h)+28))
	P = aF&bn - bo + int32(uint32(aF)>>12)&31*3600 + int32(uint32(aF)>>6)&bn*60
	bp = 86400
	if 86399 < uint32(P) {
		goto ba
	}
	bq = P
bb:
	if P < 0 {
		goto bc
	}
	aG = bq
bd:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aG
	br = aG
	bs = bo
be:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = br + bs
	if bt < 0 {
		goto bf
	}
	bu = base.B2i32(86399 < uint32(bt))
bg:
	aH = dj + bu
	goto a3
a9:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	di = *(*int32)(unsafe.Add(a, uint32(h)+24))
	br = di
	bs = dh
	goto be
ba:
	bq = P - bp
	goto bb
bc:
	aG = P + bp
	goto bd
bf:
	bu = -1
	goto bg
a4:
	m.StepsLeft = b - 1
	eT = Fn366(m, h)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto a8
	}
	bV = eT
	goto a5
a6:
	bw = 4
	m.StepsLeft = b - 1
	Fn367(m, aH, bV, t+12, t+8, t+bw)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = do | bw
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dp&131071 | dq<<22 | dr<<17
	goto e
a7:
	m.G0 = t + 16
	goto f
ag:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ah = base.B2i32(dF&128 == 0)
	u = dE
	goto ah
ai:
	bx = dG
	goto aj
ak:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 10) != 0 {
		goto bh
	}
bi:
	goto al
bh:
	ai = 0
	dI = m.G1
	if dI == 2 {
		goto bj
	}
	i = f
	by = ai
	bz = ai
	aU = float64(0)
bk:
	dQ = m.G1
	if dQ == 2 {
		goto bl
	}
	bA = ai
bm:
	dX = m.G1
	if dX == 0 {
		goto bn
	}
	ak = by
	bD = ai
	v = bz
bo:
	dZ = m.G1
	if dZ == 0 {
		goto bp
	}
	aK = ak
bq:
	d3 = m.G1
	bM = 0
	if base.B2i32(d3 == bM)|base.B2i32(bA == bM) != 0 {
		goto br
	}
	bW = aU
bs:
	d5 = m.G1
	if d5 == 0 {
		goto bt
	}
g:
	eb = m.G1
	if eb == 0 {
		goto bu
	}
h:
	el = m.G1
	if el == 1 {
		j = ah
		k = u
		l = f
		n = s
		o = e
		p = r
		q = 10
		goto a
	}
	goto bi
bj:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aj)))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eU = *(*float64)(unsafe.Add(a, uint32(aj)+12))
	i = dN
	by = dO
	bz = dP
	aU = eU
	goto bk
bv:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(al))) = i
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(al)+12)) = aU
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	goto h
bl:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bA = dW
	goto bm
bn:
	dY = m.G0
	bB = dY - 16
	m.G0 = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = bC
	bD = bC & 4
	v = bB
	goto bo
bp:
	if bD != 0 {
		goto g
	}
	if ak&2 != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak | 2
	aI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bE = 63
	bF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Q = aI&bE - bF + int32(uint32(aI)>>12)&31*3600 + int32(uint32(aI)>>6)&bE*60
	bG = 86400
	if 86399 < uint32(Q) {
		goto bx
	}
	bH = Q
by:
	if Q < 0 {
		goto bz
	}
	aJ = bH
bA:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aJ
	bI = aJ
	bJ = bF
bB:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = bI + bJ
	if bK < 0 {
		goto bC
	}
	bL = base.B2i32(86399 < uint32(bK))
bD:
	aK = d2 + bL
	goto bq
bw:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bI = d1
	bJ = d0
	goto bB
bx:
	bH = Q - bG
	goto by
bz:
	aJ = Q + bG
	goto bA
bC:
	bL = -1
	goto bD
br:
	m.StepsLeft = b - 1
	eV = Fn366(m, i)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto bv
	}
	bW = eV
	goto bs
bt:
	bN = 4
	m.StepsLeft = b - 1
	Fn367(m, aK, bW, v+12, v+8, v+bN)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d7 | bN
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d8&131071 | d9<<22 | ea<<17
	goto g
bu:
	m.G0 = v + 16
	goto h
am:
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = en
	goto an
ao:
	m.StepsLeft = b - 1
	ep = Fn362(m, e)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = E
		k = u
		l = f
		n = s
		o = e
		p = r
		q = 11
		goto a
	}
	R = ep
	goto ap
aq:
	m.StepsLeft = b - 1
	es = Fn362(m, f)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = E
		k = u
		l = f
		n = s
		o = R
		p = r
		q = 12
		goto a
	}
	am = es
	goto ar
as:
	an = s
	goto at
au:
	if an != 0 {
		*(*int32)(unsafe.Add(a, uint32(J))) = E
		ew = *(*int32)(unsafe.Add(a, _consts[1]))
		ao = ew
		goto av
	}
	bO = E ^ u
	bR = bO
	aM = base.B2i32(uint32(bO) < 2)
	goto aA
aw:
	bP = 1
	m.StepsLeft = b - 1
	ey = Fn8625(m, u, ao, bP, J)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bP {
		j = ao
		k = u
		l = am
		n = an
		o = R
		p = r
		q = 13
		goto a
	}
	aL = ey
	goto ax
ay:
	bQ = u
	goto az
aB:
	if am == R {
		goto bE
	}
	aN = 0
bF:
	if aM != 0 {
		goto bG
	}
	bS = 0
bH:
	bT = aN
	bU = bS
	goto aC
bE:
	aN = 6
	goto bF
bG:
	bS = aN
	goto bH
aD:
	m.G0 = J + 16
	m.StepsLeft = b
	return ap
aE:
	m.StepsLeft = b - 1
	Fn4020(m, I, 16871513)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		j = I
		k = S
		l = T
		n = U
		o = V
		p = W
		q = 14
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn4020(m, X, 16871513)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = aq
		k = X
		l = ar
		n = as
		o = at
		p = au
		q = 15
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn312(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cw, cx, cy, cz, cA, g, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, y, U, V, bm, bn, W, z, A, B, G, cL, cM, cN, cO, cP int32
	var cQ, cR, h, cS, cT, bo, L, e, cU, cV, bp, bq, aF, ag, ah, cW int32
	var X, br, aG, aH, aI, cX, bs, cY, cZ, bt, N, c0, bu, c1, aJ, bv int32
	var c, ai, aj, c2, bw, c3, ak, c4, c5, c6, c7, c8, al, c9, da, db int32
	var d, bx, by, dc, dd, de, df, dg, dh, di, bz, dj, dk, bA, bB, am int32
	var bC, C, dl, dm, dn, aK, bD, bE, Y, bF, bG, aL, bH, bI, do, bJ int32
	var bK, aM, dp, bL, dq, dr, bM, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, an, dE, dF, dG, bN, dH, dI, dJ, bO, O, dK, dL, ao int32
	var k, dM, bP, aN, bQ, dN, aO, aP, H, P, f, dO, dP, dQ, aQ, bR int32
	var dR, l, bS, dS, bT, bU, bV, bW, dT, dU, aR, aS, dV, bX, bY, bZ int32
	var b0, dW, dX, aT, b1, b2, b3, b4, b5, dY, b6, b7, aU, aV, aW, aX int32
	var aY, dZ, d0, d1, d2, b8, D, aZ, a0, a1, a2, a3, d3, b9, ca, d4 int32
	var a4, Z, a5, ap, E, d5, d6, a6, cb, d7, Q, cc, a7, a8, cd, ce int32
	var cf, d8, aa, ab, a9, ac, d9, ea, eb, ec, cg, ch, ci, cj, ba, bb int32
	var ed, ee, R, I, bc, J, K, ef, S, eg, aq, eh, ei, ej, ek, el int32
	var ar, em, en, eo, ck, cl, cm, ep, eq, er, es, et, eu, ev, bd, ew int32
	var ex, be, cn, ey, as, at, bf, ez, co, eA, eB, F, eC, bg, eD, eE int32
	var eF, cp, eG, eH, cq, cr, cs, eI, eJ, eK, eL, eM, eN, au, eO, eP int32
	var eQ, ct, eR, bh, eS, cu, av, bi, eT, eU, eV, ad, eW, eX, eY, aw int32
	var ax, ay, az, aA, aB, aC, aD, eZ, e0, e1, n, o, p, q, r, s int32
	var t, u, v, e2, e3, e4, e5, e6, e7, i, e8, e9, fa int32
	var fb, w, fc, bj, fd, cv, fe, ae, bk, af, T, ff, bl, aE, x float64
	var fg float32
	j = 0
	cw = m.G1
	if cw == 2 {
		goto j
	}
	y = l0
	U = j
	V = j
	bm = j
	bn = j
	W = j
	z = j
	A = j
	B = j
	G = j
	w = float64(0)
k:
	cL = m.G1
	if cL == 2 {
		goto l
	}
	h = j
m:
	cS = m.G1
	if cS == 0 {
		goto n
	}
	L = bm
	e = bn
o:
	cU = m.G1
	if cU == 0 {
		goto p
	}
	aF = U
	ag = V
	ah = L
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	aH = aF
	aI = W
s:
	cX = m.G1
	bs = 0
	if base.B2i32(cX == bs)|base.B2i32(h == bs) != 0 {
		goto t
	}
u:
	cZ = m.G1
	if cZ == 0 {
		goto v
	}
	bt = aH
	N = aI
w:
	c0 = m.G1
	if c0 == 0 {
		goto x
	}
	c = bt
	ai = ag
	aj = ah
y:
	c2 = m.G1
	if aj != 0 {
		goto z
	}
	bw = 1
A:
	if bw != 0 {
		goto B
	}
	O = ai
C:
	dK = m.G1
	if dK == 0 {
		goto D
	}
	ao = aj
	k = G
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	aO = O
	aP = ao
	H = z
	P = A
	f = B
G:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	ae = w
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aU = aO
	aV = aP
	aW = H
	aX = P
	aY = f
	bk = ae
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	b8 = aU
O:
	D = b8
	aZ = aV
	a0 = N
	a1 = aW
	a2 = aX
	a3 = aY
	af = bk
d:
	d3 = m.G1
	if d3 == 0 {
		goto P
	}
	a4 = aZ
	Z = a0
	a5 = a1
	ap = a2
	E = a3
Q:
	d5 = m.G1
	if d5 == 0 {
		goto R
	}
	aa = D
	ab = a4
	a9 = Z
	ac = a5
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	eb = m.G1
	if eb == 0 {
		goto V
	}
	ba = a9
	bb = ap
W:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	R = aa
	I = ab
	bc = ba
	J = ac
	K = bb
e:
	ef = m.G1
	if ef == 0 {
		goto Z
	}
	S = bc
	T = af
aa:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
	bh = c
ac:
	eS = m.G1
	if eS == 0 {
		goto ad
	}
	bi = bh
ae:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	ad = bi
ag:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	eY = m.G1
	if eY == 0 {
		goto aj
	}
	aw = ad
	ax = R
	ay = I
	az = S
	aA = J
	aB = K
	aC = E
	aD = k
	aE = T
c:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 48
	cA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fb = *(*float64)(unsafe.Add(a, uint32(g)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = cB
	U = cK
	V = cC
	bm = cD
	bn = cE
	W = cF
	z = cG
	A = cH
	B = cI
	G = cJ
	w = fb
	goto k
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = v
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(i)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 48
	m.StepsLeft = b
	return 0
l:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h = cR
	goto m
n:
	cT = m.G0
	bo = cT - 32
	m.G0 = bo
	L = base.B2i32(y == 0)
	e = bo
	goto o
p:
	if L != 0 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aC = B
		aD = G
		aE = w
		goto c
	}
	if y&3 != 0 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aC = B
		aD = G
		aE = w
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if cV&31 != 12 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aC = B
		aD = G
		aE = w
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bq = bp & -2
	aF = bq
	ag = bp
	ah = bq
	goto q
r:
	X = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = base.B2i32(X == 17201076)
	if X == 17201076 {
		bt = X
		N = br
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if aG != 0 {
		X = aG
		goto an
	}
	aH = aG
	aI = br
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, ah, 17201076)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		n = aH
		o = ag
		p = ah
		q = aI
		r = z
		s = A
		t = B
		u = G
		x = w
		v = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bu = y + 20
	if ag&1 == 0 {
		goto ao
	}
	aJ = bu
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c = aJ
	ai = bv
	aj = base.B2i32(bv&128 == 0)
	goto y
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aJ = c1
	goto ap
z:
	bw = c2
	goto A
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 1) != 0 {
		goto aq
	}
ar:
	dI = m.G1
	if dI != 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = dJ
at:
	O = bO
	goto C
aq:
	ak = 0
	c4 = m.G1
	if c4 == 2 {
		goto au
	}
	d = c
	bx = ak
	by = ak
	bj = float64(0)
av:
	dc = m.G1
	if dc == 2 {
		goto aw
	}
	bz = ak
ax:
	dj = m.G1
	if dj == 0 {
		goto ay
	}
	am = bx
	bC = ak
	C = by
az:
	dl = m.G1
	if dl == 0 {
		goto aA
	}
	aM = am
aB:
	dp = m.G1
	bL = 0
	if base.B2i32(dp == bL)|base.B2i32(bz == bL) != 0 {
		goto aC
	}
	cv = bj
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
f:
	dx = m.G1
	if dx == 0 {
		goto aF
	}
g:
	bN = 1
	dH = m.G1
	if dH == bN {
		n = c
		o = ai
		p = aj
		q = N
		r = z
		s = A
		t = B
		u = G
		x = w
		v = bN
		goto a
	}
	goto ar
au:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)))
	da = *(*int32)(unsafe.Add(a, uint32(al)+4))
	db = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(al)+12))
	d = c9
	bx = da
	by = db
	bj = fc
	goto av
aG:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(an)+12)) = bj
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	goto g
aw:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bz = di
	goto ax
ay:
	dk = m.G0
	bA = dk - 16
	m.G0 = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bB
	bC = bB & 4
	C = bA
	goto az
aA:
	if bC != 0 {
		goto f
	}
	if am&2 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am | 2
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = 63
	bE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Y = aK&bD - bE + int32(uint32(aK)>>12)&31*3600 + int32(uint32(aK)>>6)&bD*60
	bF = 86400
	if 86399 < uint32(Y) {
		goto aI
	}
	bG = Y
aJ:
	if Y < 0 {
		goto aK
	}
	aL = bG
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	bH = aL
	bI = bE
aM:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = bH + bI
	if bJ < 0 {
		goto aN
	}
	bK = base.B2i32(86399 < uint32(bJ))
aO:
	aM = do + bK
	goto aB
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bH = dn
	bI = dm
	goto aM
aI:
	bG = Y - bF
	goto aJ
aK:
	aL = Y + bF
	goto aL
aN:
	bK = -1
	goto aO
aC:
	m.StepsLeft = b - 1
	fd = Fn366(m, d)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aG
	}
	cv = fd
	goto aD
aE:
	bM = 4
	m.StepsLeft = b - 1
	Fn367(m, aM, cv, C+12, C+8, C+bM)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dt | bM
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = du&131071 | dv<<22 | dw<<17
	goto f
aF:
	m.G0 = C + 16
	goto g
as:
	bO = ai
	goto at
D:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = O & 128
	k = dL
	goto E
F:
	if ao != 0 {
		aU = O
		aV = ao
		aW = z
		aX = A
		aY = B
		bk = w
		goto K
	}
	bP = O & 1
	if bP != 0 {
		D = O
		aZ = bP
		a0 = N
		a1 = z
		a2 = A
		a3 = B
		af = w
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = int32(uint32(aN) >> 17)
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = aN
	aP = bQ
	H = bQ & 31
	P = dN
	f = int32(uint32(aN)>>22) & 15
	goto G
H:
	m.StepsLeft = b - 1
	fe = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		n = c
		o = aO
		p = aP
		q = N
		r = H
		s = P
		t = f
		u = k
		x = w
		v = 2
		goto a
	}
	ae = fe
	goto I
J:
	aQ = e + 28
	bR = e + 24
	dR = base.B2i32(f < 3)
	l = P - dR
	if base.F64_eq(ae, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aP
	}
	if f < 3 {
		goto aQ
	}
	aS = f
aR:
	dV = base.I32_div_s(aS*979-2919, int32(32))
	bX = l * 1461
	bY = 2
	if l < 0 {
		goto aS
	}
	bZ = int32(uint32(bX) >> (uint(bY) % 32))
aT:
	if l < 0 {
		goto aU
	}
	dX = base.I32_div_u_s(l, int32(100))
	aT = dX
aV:
	b1 = H + dV + bZ - aT + aT>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(b1), ae) != 0 {
		goto aW
	}
	b4 = b1
	b5 = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(bR))) = b5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b4
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dY
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6 | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	D = b7
	aZ = b6
	a0 = aQ
	a1 = H
	a2 = P
	a3 = f
	af = ae
	goto d
aP:
	if f < 3 {
		goto aZ
	}
	bS = f
a0:
	dS = base.I32_div_s(bS*979-2919, int32(32))
	bT = l * 1461
	bU = 2
	if l < 0 {
		goto a1
	}
	bV = int32(uint32(bT) >> (uint(bU) % 32))
a2:
	if l < 0 {
		goto a3
	}
	dU = base.I32_div_u_s(l, int32(100))
	aR = dU
a4:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H + dS + bV - aR + aR>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	goto aY
aZ:
	bS = f + 12
	goto a0
a1:
	bV = bT >> (uint(bU) % 32)
	goto a2
a3:
	bW = -1
	dT = base.I32_div_u_s(l^bW, int32(100))
	aR = dT ^ bW
	goto a4
aQ:
	aS = f + 12
	goto aR
aS:
	bZ = bX >> (uint(bY) % 32)
	goto aT
aU:
	b0 = -1
	dW = base.I32_div_u_s(l^b0, int32(100))
	aT = dW ^ b0
	goto aV
aW:
	b2 = 0
	if f < 3 {
		goto a5
	}
	b3 = b2
a6:
	b4 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(P+b3+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aS+1), float64(30.6001)))), base.F64_convert_i32_s(H)), float64(-1524)))
	b5 = b2
	goto aX
a5:
	b3 = -1
	goto a6
L:
	m.StepsLeft = b - 1
	Fn371(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		n = c
		o = aU
		p = aV
		q = N
		r = aW
		s = aX
		t = aY
		u = k
		x = bk
		v = 3
		goto a
	}
	goto M
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = d2
	goto O
P:
	b9 = 1
	ca = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = ca
	Z = base.B2i32(D&128 == ca)
	a5 = b9
	ap = b9
	E = d4
	goto Q
R:
	if Z != 0 {
		R = D
		I = a4
		bc = Z
		J = a5
		K = ap
		goto e
	}
	if D&2 != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D | 2
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cb = 63
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = a6&cb - d7 + int32(uint32(a6)>>12)&31*3600 + int32(uint32(a6)>>6)&cb*60
	cc = 86400
	if 86399 < uint32(Q) {
		goto a8
	}
	a7 = Q
a9:
	if Q < 0 {
		goto ba
	}
	a8 = a7
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	cd = Q
	ce = a8
	cf = a7
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aa = cd
	ab = ce
	a9 = cf
	ac = d8
	goto S
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cd = D
	ce = d6
	cf = Z
	goto bc
a8:
	a7 = Q - cc
	goto a9
ba:
	a8 = Q + cc
	goto bb
T:
	m.StepsLeft = b - 1
	Fn371(m, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = c
		o = aa
		p = ab
		q = a9
		r = ac
		s = ap
		t = E
		u = k
		x = af
		v = 4
		goto a
	}
	goto U
V:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = 1
	ch = ec<<(uint(cg)%32) | cg
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cj = base.B2i32(ci&128 == 0)
	if ci&128 == 0 {
		R = aa
		I = ab
		bc = cj
		J = ac
		K = ch
		goto e
	}
	ba = cj
	bb = ch
	goto W
X:
	m.StepsLeft = b - 1
	Fn371(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		n = c
		o = aa
		p = ab
		q = ba
		r = ac
		s = bb
		t = E
		u = k
		x = af
		v = 5
		goto a
	}
	goto Y
Z:
	fg = *(*float32)(unsafe.Add(a, uint32(c)+12))
	S = e + 20
	T = base.F64_promote_f32(fg)
	goto aa
ab:
	aq = 0
	eh = m.G1
	if eh == 2 {
		goto bd
	}
	bl = T
	ck = aq
	cl = aq
	cm = aq
be:
	ep = m.G1
	if ep == 2 {
		goto bf
	}
	bd = aq
bg:
	ew = m.G1
	if ew == 0 {
		goto bh
	}
	as = ck
	at = cl
	bf = cm
bi:
	ez = m.G1
	co = 0
	if base.B2i32(ez == co)|base.B2i32(bd == co) != 0 {
		goto bj
	}
	F = as
bk:
	eC = m.G1
	if eC == 0 {
		goto bl
	}
	bg = at
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
bo:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(bd == 1) != 0 {
		goto bp
	}
b:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eR = m.G1
	if eR == 1 {
		n = c
		o = R
		p = I
		q = S
		r = J
		s = K
		t = E
		u = k
		x = T
		v = 6
		goto a
	}
	bh = ct
	goto ac
bd:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 20
	el = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(el)))
	ff = *(*float64)(unsafe.Add(a, uint32(ar)))
	em = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bl = ff
	ck = eo
	cl = em
	cm = en
	goto be
i:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cs
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*float64)(unsafe.Add(a, uint32(au))) = bl
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bf
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	ct = 0
	goto h
bf:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bd = ev
	goto bg
bh:
	ex = m.G0
	be = ex - 16
	m.G0 = be
	cn = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cn
	ey = *(*int32)(unsafe.Add(a, _consts[3]))
	as = cn
	at = ey
	bf = be
	goto bi
bj:
	m.StepsLeft = b - 1
	eA = Fn4462(m, as, at, 4, 20)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		cq = as
		cr = at
		cs = 0
		goto i
	}
	F = eA
	goto bk
bl:
	*(*float64)(unsafe.Add(a, uint32(F+12))) = bl
	bg = base.B2i32(F == 0)
	goto bm
bn:
	if bg != 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if eE&8 != 0 {
		goto b
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn8431(m, F)
	a = m.M
	b = m.StepsLeft
	cp = 1
	eG = m.G1
	if eG == cp {
		cq = F
		cr = bg
		cs = cp
		goto i
	}
	goto b
bq:
	m.G0 = bf + 16
	ct = F
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	cu = e + 16
	*(*int32)(unsafe.Add(a, uint32(cu))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	av = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I<<(uint(av)%32) | av
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E<<(uint(av)%32) | av
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bi = cu
	goto ae
af:
	m.StepsLeft = b - 1
	eU = Fn3065(m, 6, e)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		n = bi
		o = R
		p = I
		q = S
		r = J
		s = K
		t = E
		u = k
		x = T
		v = 7
		goto a
	}
	ad = eU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8509(m, ad, y)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		n = ad
		o = R
		p = I
		q = S
		r = J
		s = K
		t = E
		u = k
		x = T
		v = 8
		goto a
	}
	goto ai
aj:
	m.G0 = e + 32
	m.StepsLeft = b
	return ad
ak:
	m.StepsLeft = b - 1
	Fn4020(m, y, 16871513)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		t = aC
		u = aD
		x = aE
		v = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn348(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, bo, f, aP, E int32
	var F, G, r, bp, bq, br, bs, bt, bu, bv, g, bw, x, bx, by, aQ int32
	var aR, ad, ar, H, bz, I, aS, as, at, au, bA, aT, bB, bC, aU, av int32
	var bD, aV, bE, aw, bF, bG, ae, af, d, bH, ax, bI, bJ, bK, bL, bM int32
	var J, bN, bO, bP, bQ, bR, ay, az, ag, aW, aX, bS, bT, bU, bV, bW int32
	var bX, bY, aY, bZ, b0, aA, aZ, b1, b2, b3, aB, aC, b4, a0, b5, b6 int32
	var a1, b7, b8, b9, ca, cb, cc, cd, K, ce, cf, cg, a2, a3, ch, c int32
	var ci, a4, h, ah, y, s, cj, ck, t, cl, a5, a6, aD, L, N, cm int32
	var ai, aE, aF, cn, co, cp, a7, cq, a8, cr, O, aj, aG, cs, ct, cu int32
	var aH, cv, i, a9, P, z, cw, cx, u, cy, ba, bb, aI, ak, A, cz int32
	var al, aJ, aK, cA, cB, cC, bc, cD, cE, aL, aM, e, Q, R, cF, cG int32
	var cH, cI, cJ, cK, cL, bd, aN, cM, cN, cO, aO, cP, cQ, B, S, T int32
	var U, V, W, cR, cS, cT, X, Y, Z, C, aa, ab, cU, cV, cW, am int32
	var an, ao, ac, ap, aq, cX, cY, cZ, j, k, l, n, o, p, q, c0 int32
	var c1, c2, c3, c4, c5, D, c6, c7, c8 int32
	var c9, da, db int64
	var dc float32
	v = 0
	be = m.G1
	if be == 2 {
		goto g
	}
	f = l0
	aP = v
	E = v
	F = v
	G = v
	r = v
h:
	bp = m.G1
	if bp == 2 {
		goto i
	}
	g = v
j:
	bw = m.G1
	if bw != 0 {
		goto k
	}
	x = base.B2i32(f == 0)
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	ad = x
	ar = E
	H = F
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	at = ar
	au = G
p:
	bA = m.G1
	aT = 0
	if base.B2i32(bA == aT)|base.B2i32(g == aT) != 0 {
		goto q
	}
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	aU = at
	av = au
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	ae = f
	af = ad
	d = aU
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	c = H
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	h = ae
	ah = af
	y = av
	s = r
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	aD = ah
	L = y
	N = s
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	aF = aD
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	a7 = aF
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	aj = h
	aG = a7
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aH = aG
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	i = aj
	a9 = aH
	P = L
	z = N
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	aI = a9
	ak = P
	A = z
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	aK = aI
R:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	bc = aK
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	e = i
	Q = bc
	R = ak
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
Z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
b:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	aN = Q
ac:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	aO = aN
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	B = e
	S = aO
	T = d
	U = c
	V = R
	W = A
c:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	X = B
	Y = S
	Z = T
	C = U
	aa = V
	ab = W
d:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	am = X
	an = Y
	ao = Z
	ac = C
	ap = aa
	aq = ab
e:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
an:
	cZ = m.G1
	if cZ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bj
	aP = bo
	E = bk
	F = bl
	G = bm
	r = bn
	goto h
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = q
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	m.StepsLeft = b
	return 0
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	g = bv
	goto j
k:
	x = aP
	goto l
m:
	if x != 0 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	if f&3 != 0 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if by&31 != 12 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = aQ & -2
	ad = aR
	ar = aR
	H = aQ
	goto n
o:
	I = ar
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = base.B2i32(I == 17201076)
	if I == 17201076 {
		aU = I
		av = aS
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if as != 0 {
		I = as
		goto ap
	}
	at = as
	au = aS
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, ad, 17201076)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = f
		k = ad
		l = at
		n = H
		o = au
		p = r
		q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aV = f + 20
	if H&1 == 0 {
		goto aq
	}
	aw = aV
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = bG
	af = bF
	d = aw
	goto v
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aV)))
	aw = bE
	goto ar
w:
	ax = 0
	bI = m.G1
	if bI == 2 {
		goto as
	}
	ay = ae
	az = 36
	ag = 17201076
	aW = ax
	aX = ax
at:
	bS = m.G1
	if bS == 2 {
		goto au
	}
	aY = ax
av:
	bZ = m.G1
	if bZ == 0 {
		goto aw
	}
	aB = aW
	aC = aX
ax:
	b4 = m.G1
	a0 = 0
	if base.B2i32(b4 == a0)|base.B2i32(aY == a0) != 0 {
		goto ay
	}
	a1 = ag
az:
	b7 = m.G1
	if b7 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	ch = m.G1
	if ch == a3 {
		j = ae
		k = af
		l = d
		n = H
		o = av
		p = r
		q = a3
		goto a
	}
	c = a2
	goto x
as:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	bO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ay = bN
	az = bO
	ag = bP
	aW = bR
	aX = bQ
	goto at
aB:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aB
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	a2 = 0
	goto f
au:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aY = bY
	goto av
aw:
	b0 = m.G0
	aA = b0 - 16
	m.G0 = aA
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aZ
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+328)))
	aB = b3
	aC = aA
	goto ax
ay:
	m.StepsLeft = b - 1
	b5 = Fn4474(m, aB, ay, az, ag)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aB
	}
	a1 = b5
	goto az
aA:
	m.G0 = aC + 16
	a2 = a1
	goto f
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = c + 20
	ah = af & 128
	y = a4
	s = a4 & 1
	goto z
A:
	if ah != 0 {
		i = h
		a9 = ah
		P = y
		z = s
		goto N
	}
	if s == 0 {
		goto aC
	}
	t = h
aD:
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	if c == 0 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	if c&3 != 0 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&31 != 12 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = a5 & -2
	aD = a6
	L = a6
	N = a5
	goto B
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	t = ck
	goto aD
C:
	ai = aD
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 17201076 {
		a7 = ai
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aE != 0 {
		ai = aE
		goto aE
	}
	aF = aE
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, L, 17201076)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = h
		k = aF
		l = d
		n = c
		o = L
		p = N
		q = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a8 = N & 1
	if a8 == 0 {
		goto aF
	}
	O = h
aG:
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(O))) = db
	aj = O
	aG = a8
	goto J
aF:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	O = cr
	goto aG
K:
	m.StepsLeft = b - 1
	ct = Fn362(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = aj
		k = aG
		l = d
		n = c
		o = L
		p = N
		q = 3
		goto a
	}
	aH = ct
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aH
	m.StepsLeft = b
	return c
O:
	if z == 0 {
		goto aH
	}
	u = i
aI:
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(u))) = 1
	if c == 0 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	if c&3 != 0 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy&31 != 12 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = ba & -2
	aI = bb
	ak = bb
	A = ba
	goto P
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	u = cx
	goto aI
Q:
	al = aI
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 17201076 {
		bc = al
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if aJ != 0 {
		al = aJ
		goto aJ
	}
	aK = aJ
	goto R
S:
	m.StepsLeft = b - 1
	Fn4019(m, ak, 17201076)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = i
		k = aK
		l = d
		n = c
		o = ak
		p = A
		q = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if A&1 == 0 {
		goto aK
	}
	aL = i
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aM
	e = aL
	Q = aM
	R = base.B2i32(aM == 0)
	goto X
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = cE
	goto aL
Y:
	if R != 0 {
		goto b
	}
	if Q&3 != 0 {
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4467(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = e
		k = Q
		l = d
		n = c
		o = R
		p = A
		q = 5
		goto a
	}
	goto b
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cJ
	dc = *(*float32)(unsafe.Add(a, uint32(d)+12))
	*(*float32)(unsafe.Add(a, uint32(e)+12)) = dc
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cL & 66977792
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	aN = bd
	goto ac
ad:
	m.StepsLeft = b - 1
	cN = Fn362(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = e
		k = aN
		l = d
		n = c
		o = R
		p = A
		q = 6
		goto a
	}
	aO = cN
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aO
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ & -139
	m.StepsLeft = b
	return c
ag:
	m.StepsLeft = b - 1
	Fn4020(m, B, 16871513)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = B
		k = S
		l = T
		n = U
		o = V
		p = W
		q = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4020(m, C, 16871513)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = X
		k = Y
		l = Z
		n = C
		o = aa
		p = ab
		q = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn4020(m, ac, 16871513)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		j = am
		k = an
		l = ao
		n = ac
		o = ap
		p = aq
		q = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bO, bP, bQ, bR, bS, A, bT, bU, bV, bW, bX, bY, bZ, q, e int32
	var aU, H, aV, I, J, b0, b1, b2, b3, b4, b5, b6, f, b7, b8, aW int32
	var D, s, b9, ca, aX, aY, ac, aA, d, cb, K, aZ, aB, aC, aD, cc int32
	var a0, cd, ce, a1, L, cf, a2, cg, a3, ch, ad, c, ci, cj, a4, ck int32
	var aE, cl, E, cm, cn, N, co, a5, cp, ae, cq, cr, cs, ct, cu, af int32
	var cv, cw, cx, g, a6, a7, cy, cz, cA, cB, cC, cD, cE, a8, cF, cG int32
	var a9, ba, ag, bb, u, cH, cI, cJ, aF, bc, bd, O, be, bf, aG, bg int32
	var bh, cK, bi, bj, aH, cL, bk, cM, cN, bl, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, ah, c0, c1, c2, c3, c4, c5, x, c6, c7 int32
	var c8, P, c9, ai, da, db, dc, aI, bm, dd, aj, Q, R, de, bn, df int32
	var dg, aJ, dh, ak, r, bo, S, di, dj, al, dk, dl, dm, aK, dn, F int32
	var do, dp, T, dq, bp, dr, am, ds, dt, du, dv, dw, an, dx, dy, dz int32
	var h, bq, br, dA, dB, dC, dD, dE, dF, dG, bs, dH, dI, bt, bu, ao int32
	var bv, v, dJ, dK, dL, aL, bw, bx, U, by, bz, aM, bA, bB, dM, bC int32
	var bD, aN, dN, bE, dO, dP, bF, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, ap, d2, d3, d4, d5, d6, d7, t, d8, d9, ea, w, eb int32
	var aq, ec, ed, ee, ef, eg, y, V, eh, bG, ei, ej, ek, aO, el, ar int32
	var em, bH, en, eo, z, ep, bI, eq, W, er, bJ, es, et, aP, eu, as int32
	var at, bK, aQ, aR, ev, ew, au, ex, ey, ez, bL, G, X, Y, Z, aa int32
	var eA, ab, av, aw, ax, ay, az, eB, eC, eD, i, j, k, l, n, o int32
	var p, eE, eF, eG, eH, eI, eJ, B, eK, eL, eM int32
	var eN, aS, eO, bM, eP, aT, eQ, bN float64
	C = 0
	bO = m.G1
	if bO == 2 {
		goto h
	}
	q = l0
	e = l1
	aU = C
	H = C
	aV = C
	I = C
	J = C
i:
	b0 = m.G1
	if b0 == 2 {
		goto j
	}
	f = C
k:
	b7 = m.G1
	if b7 == 0 {
		goto l
	}
	D = aU
	s = aV
m:
	b9 = m.G1
	if b9 == 0 {
		goto n
	}
	ac = D
	aA = H
	d = J
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	aC = aA
	aD = I
q:
	cc = m.G1
	a0 = 0
	if base.B2i32(cc == a0)|base.B2i32(f == a0) != 0 {
		goto r
	}
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	a1 = aC
	L = aD
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	ad = ac
	c = a1
w:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	aE = ad
y:
	cl = m.G1
	if cl != 0 {
		goto z
	}
	E = base.B2i32(aE == 0)
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	N = q
C:
	co = m.G1
	if N != 0 {
		goto D
	}
	a5 = 1
E:
	if a5 != 0 {
		goto F
	}
G:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	x = L
I:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	P = E
K:
	c9 = m.G1
	if c9 != 0 {
		goto L
	}
	ai = s + 28
M:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	aj = ai
	Q = e
	R = P
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	aJ = aj
S:
	dh = m.G1
	if dh == 0 {
		G = aJ
		X = Q
		Y = R
		Z = c
		aa = x
		goto b
	}
	ak = aJ
	r = Q
	bo = R
	S = x
T:
	di = m.G1
	if di == 0 {
		goto U
	}
	al = bo
V:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	aK = al
X:
	dn = m.G1
	if dn != 0 {
		goto Y
	}
	F = base.B2i32(aK == 0)
Z:
	do = m.G1
	if do == 0 {
		goto aa
	}
	T = ak
ab:
	dq = m.G1
	if T != 0 {
		goto ac
	}
	bp = 1
ad:
	if bp != 0 {
		goto ae
	}
af:
	d6 = m.G1
	if d6 == 0 {
		goto ag
	}
	t = S
ah:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
	w = F
aj:
	eb = m.G1
	if eb != 0 {
		goto ak
	}
	aq = s + 28
al:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
an:
	ee = m.G1
	if ee == 0 {
		goto ao
	}
	y = aq
	V = c
ap:
	eh = m.G1
	if V != 0 {
		goto aq
	}
	bG = 1
ar:
	if bG != 0 {
		goto as
	}
	ar = V
at:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
	z = ar
av:
	ep = m.G1
	if ep == 0 {
		goto aw
	}
	W = r
ax:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
	aP = y
az:
	eu = m.G1
	if eu == 0 {
		G = aP
		X = W
		Y = w
		Z = z
		aa = t
		goto b
	}
	as = aP
	at = W
	bK = w
	aQ = z
	aR = t
aA:
	ev = m.G1
	if ev == 0 {
		goto aB
	}
	au = bK
aC:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 13) != 0 {
		goto aD
	}
	bL = as
aE:
	G = bL
	X = at
	Y = au
	Z = aQ
	aa = aR
b:
	eA = m.G1
	if eA == 0 {
		goto aF
	}
	ab = G
	av = X
	aw = Y
	ax = Z
	ay = aa
	az = d
c:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 14) != 0 {
		goto aG
	}
aH:
	eD = m.G1
	if eD == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 28
	bS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q = bT
	e = bZ
	aU = bU
	H = bV
	aV = bW
	I = bX
	J = bY
	goto i
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = p
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 28
	m.StepsLeft = b
	return 0
j:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	f = b6
	goto k
l:
	b8 = m.G0
	aW = b8 - 32
	m.G0 = aW
	D = base.B2i32(q == 0)
	s = aW
	goto m
n:
	if D != 0 {
		ab = q
		av = e
		aw = D
		ax = H
		ay = I
		az = J
		goto c
	}
	if q&3 != 0 {
		ab = q
		av = e
		aw = D
		ax = H
		ay = I
		az = J
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if ca&31 != 12 {
		ab = q
		av = e
		aw = D
		ax = H
		ay = I
		az = J
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = aX & -2
	ac = aY
	aA = aY
	d = aX
	goto o
p:
	K = aA
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = base.B2i32(K == 17201076)
	if K == 17201076 {
		a1 = K
		L = aZ
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if aB != 0 {
		K = aB
		goto aJ
	}
	aC = aB
	aD = aZ
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, ac, 17201076)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = q
		j = e
		k = ac
		l = aC
		n = aD
		o = d
		p = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a2 = q + 20
	if d&1 == 0 {
		goto aK
	}
	a3 = a2
aL:
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = ch
	c = a3
	goto w
aK:
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cg
	goto aL
x:
	m.StepsLeft = b - 1
	cj = Fn6075(m, e, ad)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ck = m.G1
	if ck == a4 {
		i = q
		j = e
		k = ad
		l = c
		n = L
		o = d
		p = a4
		goto a
	}
	aE = cj
	goto y
z:
	E = aE
	goto A
B:
	if E != 0 {
		ak = q
		r = e
		bo = E
		S = L
		goto T
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = base.B2i32(cn&128 == 0)
	goto C
D:
	a5 = co
	goto E
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto aM
	}
aN:
	goto G
aM:
	ae = 0
	cq = m.G1
	if cq == 2 {
		goto aO
	}
	g = c
	a6 = ae
	a7 = ae
	aS = float64(0)
aP:
	cy = m.G1
	if cy == 2 {
		goto aQ
	}
	a8 = ae
aR:
	cF = m.G1
	if cF == 0 {
		goto aS
	}
	ag = a6
	bb = ae
	u = a7
aT:
	cH = m.G1
	if cH == 0 {
		goto aU
	}
	aH = ag
aV:
	cL = m.G1
	bk = 0
	if base.B2i32(cL == bk)|base.B2i32(a8 == bk) != 0 {
		goto aW
	}
	bM = aS
aX:
	cN = m.G1
	if cN == 0 {
		goto aY
	}
d:
	cT = m.G1
	if cT == 0 {
		goto aZ
	}
e:
	c3 = m.G1
	if c3 == 1 {
		i = N
		j = e
		k = E
		l = c
		n = L
		o = d
		p = 2
		goto a
	}
	goto aN
aO:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	cw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eN = *(*float64)(unsafe.Add(a, uint32(af)+12))
	g = cv
	a6 = cw
	a7 = cx
	aS = eN
	goto aP
a0:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(ah)+12)) = aS
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	goto e
aQ:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	a8 = cE
	goto aR
aS:
	cG = m.G0
	a9 = cG - 16
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = ba
	bb = ba & 4
	u = a9
	goto aT
aU:
	if bb != 0 {
		goto d
	}
	if ag&2 != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag | 2
	aF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = 63
	bd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	O = aF&bc - bd + int32(uint32(aF)>>12)&31*3600 + int32(uint32(aF)>>6)&bc*60
	be = 86400
	if 86399 < uint32(O) {
		goto a2
	}
	bf = O
a3:
	if O < 0 {
		goto a4
	}
	aG = bf
a5:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aG
	bg = aG
	bh = bd
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = bg + bh
	if bi < 0 {
		goto a7
	}
	bj = base.B2i32(86399 < uint32(bi))
a8:
	aH = cK + bj
	goto aV
a1:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bg = cJ
	bh = cI
	goto a6
a2:
	bf = O - be
	goto a3
a4:
	aG = O + be
	goto a5
a7:
	bj = -1
	goto a8
aW:
	m.StepsLeft = b - 1
	eO = Fn366(m, g)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto a0
	}
	bM = eO
	goto aX
aY:
	bl = 4
	m.StepsLeft = b - 1
	Fn367(m, aH, bM, u+12, u+8, u+bl)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cP | bl
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cQ&131071 | cR<<22 | cS<<17
	goto d
aZ:
	m.G0 = u + 16
	goto e
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = c5
	goto I
J:
	m.StepsLeft = b - 1
	c7 = Fn362(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = N
		j = e
		k = E
		l = c
		n = x
		o = d
		p = 3
		goto a
	}
	P = c7
	goto K
L:
	ai = N
	goto M
N:
	m.StepsLeft = b - 1
	Fn363(m, x, P, ai)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = ai
		j = e
		k = P
		l = c
		n = x
		o = d
		p = 4
		goto a
	}
	goto O
P:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if e&aI&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
		dd = *(*int32)(unsafe.Add(a, _consts[1]))
		aj = aI
		Q = s + 16
		R = dd
		goto Q
	}
	if uint32(aI^e) < 2 {
		goto a9
	}
	bm = 0
ba:
	G = bm
	X = e
	Y = P
	Z = c
	aa = x
	goto b
a9:
	bm = 6
	goto ba
R:
	bn = 1
	m.StepsLeft = b - 1
	df = Fn8625(m, aj, R, bn, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bn {
		i = aj
		j = Q
		k = R
		l = c
		n = x
		o = d
		p = 5
		goto a
	}
	aJ = df
	goto S
U:
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	al = dj
	goto V
W:
	m.StepsLeft = b - 1
	dl = Fn6075(m, r, al)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = ak
		j = r
		k = al
		l = c
		n = S
		o = d
		p = 6
		goto a
	}
	aK = dl
	goto X
Y:
	F = aK
	goto Z
aa:
	if F != 0 {
		as = ak
		at = r
		bK = F
		aQ = c
		aR = S
		goto aA
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = base.B2i32(dp&128 == 0)
	goto ab
ac:
	bp = dq
	goto ad
ae:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 7) != 0 {
		goto bb
	}
bc:
	goto af
bb:
	am = 0
	ds = m.G1
	if ds == 2 {
		goto bd
	}
	h = c
	bq = am
	br = am
	aT = float64(0)
be:
	dA = m.G1
	if dA == 2 {
		goto bf
	}
	bs = am
bg:
	dH = m.G1
	if dH == 0 {
		goto bh
	}
	ao = bq
	bv = am
	v = br
bi:
	dJ = m.G1
	if dJ == 0 {
		goto bj
	}
	aN = ao
bk:
	dN = m.G1
	bE = 0
	if base.B2i32(dN == bE)|base.B2i32(bs == bE) != 0 {
		goto bl
	}
	bN = aT
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
f:
	dV = m.G1
	if dV == 0 {
		goto bo
	}
g:
	d5 = m.G1
	if d5 == 1 {
		i = T
		j = r
		k = F
		l = c
		n = S
		o = d
		p = 7
		goto a
	}
	goto bc
bd:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(an)))
	dy = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eP = *(*float64)(unsafe.Add(a, uint32(an)+12))
	h = dx
	bq = dy
	br = dz
	aT = eP
	goto be
bp:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = h
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(ap)+12)) = aT
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	goto g
bf:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bs = dG
	goto bg
bh:
	dI = m.G0
	bt = dI - 16
	m.G0 = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bu
	bv = bu & 4
	v = bt
	goto bi
bj:
	if bv != 0 {
		goto f
	}
	if ao&2 != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ao | 2
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bw = 63
	bx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	U = aL&bw - bx + int32(uint32(aL)>>12)&31*3600 + int32(uint32(aL)>>6)&bw*60
	by = 86400
	if 86399 < uint32(U) {
		goto br
	}
	bz = U
bs:
	if U < 0 {
		goto bt
	}
	aM = bz
bu:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aM
	bA = aM
	bB = bx
bv:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = bA + bB
	if bC < 0 {
		goto bw
	}
	bD = base.B2i32(86399 < uint32(bC))
bx:
	aN = dM + bD
	goto bk
bq:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bA = dL
	bB = dK
	goto bv
br:
	bz = U - by
	goto bs
bt:
	aM = U + by
	goto bu
bw:
	bD = -1
	goto bx
bl:
	m.StepsLeft = b - 1
	eQ = Fn366(m, h)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto bp
	}
	bN = eQ
	goto bm
bn:
	bF = 4
	m.StepsLeft = b - 1
	Fn367(m, aN, bN, v+12, v+8, v+bF)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dR | bF
	dS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dS&131071 | dT<<22 | dU<<17
	goto f
bo:
	m.G0 = v + 16
	goto g
ag:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = d7
	goto ah
ai:
	m.StepsLeft = b - 1
	d9 = Fn362(m, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		i = T
		j = r
		k = F
		l = c
		n = t
		o = d
		p = 8
		goto a
	}
	w = d9
	goto aj
ak:
	aq = T
	goto al
am:
	m.StepsLeft = b - 1
	Fn363(m, t, w, aq)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = aq
		j = r
		k = w
		l = c
		n = t
		o = d
		p = 9
		goto a
	}
	goto an
ao:
	ef = *(*int32)(unsafe.Add(a, _consts[5]))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+28))
	y = eg
	V = ef
	goto ap
aq:
	bG = eh
	goto ar
as:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 10) != 0 {
		goto by
	}
	aO = V
bz:
	el = m.G1
	if el == 0 {
		goto bA
	}
bB:
	ar = aO
	goto at
by:
	m.StepsLeft = b - 1
	ej = Fn7939(m, 16894761, 2)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = y
		j = r
		k = w
		l = V
		n = t
		o = d
		p = 10
		goto a
	}
	aO = ej
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[5])) = aO
	goto bB
au:
	bH = 0
	m.StepsLeft = b - 1
	en = Fn8625(m, r, ar, bH, bH)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = y
		j = r
		k = w
		l = ar
		n = t
		o = d
		p = 11
		goto a
	}
	z = en
	goto av
aw:
	if y&z&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(s))) = z
		eq = *(*int32)(unsafe.Add(a, _consts[1]))
		W = eq
		goto ax
	}
	if uint32(y^z) < 2 {
		goto bC
	}
	bI = 0
bD:
	G = bI
	X = r
	Y = w
	Z = z
	aa = t
	goto b
bC:
	bI = 6
	goto bD
ay:
	bJ = 1
	m.StepsLeft = b - 1
	es = Fn8625(m, y, W, bJ, s)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bJ {
		i = y
		j = W
		k = w
		l = z
		n = t
		o = d
		p = 12
		goto a
	}
	aP = es
	goto az
aB:
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	au = ew
	goto aC
aD:
	m.StepsLeft = b - 1
	ey = Fn5885(m, as, at, au)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = as
		j = at
		k = au
		l = aQ
		n = aR
		o = d
		p = 13
		goto a
	}
	bL = ey
	goto aE
aF:
	m.G0 = s + 32
	m.StepsLeft = b
	return G
aG:
	m.StepsLeft = b - 1
	Fn4020(m, ab, 16871513)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = ab
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		p = 14
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bZ, b0, b1, b2, b3, q, b4, b5, b6, b7, b8, b9, W, X, aK int32
	var z, aL, A, ca, cb, cc, cd, ce, cf, cg, e, ch, aM, ao, ap, l int32
	var ci, aN, aO, cj, ck, cl, cm, cn, aP, co, cp, n, r, cq, cr, cs int32
	var ct, cu, cv, cw, B, cx, aq, cy, aQ, cz, C, cA, aR, aS, aT, ar int32
	var cB, Y, as, cC, aU, aV, cD, cE, at, au, cF, cG, aW, cH, av, cI int32
	var o, aw, cJ, cK, ax, cL, aX, ay, aY, aZ, cM, cN, cO, Z, az, cP int32
	var a0, cQ, cR, aa, ab, ac, cS, cT, cU, cV, cW, cX, a1, cY, cZ, c0 int32
	var aA, c1, c, c2, c3, d, ad, c4, a2, c5, c6, c7, D, c8, a3, c9 int32
	var da, db, aB, dc, E, dd, de, a4, a5, F, G, s, a6, df, dg, a7 int32
	var dh, di, dj, dk, dl, a8, dm, dn, ae, a9, do, dp, dq, dr, ds, dt int32
	var du, ba, dv, dw, af, dx, bb, aC, dy, dz, t, dA, bc, dB, bd, dC int32
	var dD, dE, dF, dG, dH, be, dI, dJ, dK, bf, dL, bg, H, dM, dN, dO int32
	var bh, dP, dQ, I, dR, bi, dS, dT, dU, aD, dV, J, dW, dX, bj, bk int32
	var K, L, u, bl, dY, dZ, bm, d0, d1, d2, d3, d4, bn, d5, d6, ag int32
	var bo, d7, d8, d9, ea, eb, ec, ed, bp, ee, ef, ah, eg, bq, aE, eh int32
	var ei, v, ej, br, ek, bs, el, em, en, eo, ep, eq, bt, er, es, et int32
	var bu, eu, bv, N, ev, ew, ex, bw, ey, ez, O, eA, bx, eB, eC, eD int32
	var aF, eE, P, eF, eG, by, eH, bz, Q, R, p, bA, eI, eJ, bB, eK int32
	var eL, eM, eN, eO, bC, eP, eQ, ai, bD, eR, eS, eT, eU, eV, eW, eX int32
	var bE, eY, eZ, aj, e0, bF, aG, e1, e2, w, e3, bG, e4, bH, e5, e6 int32
	var e7, e8, e9, fa, bI, fb, fc, fd, bJ, fe, bK, S, ff, fg, fh, bL int32
	var fi, fj, T, fk, bM, fl, fm, fn, aH, fo, U, fp, fq, bN, ak, al int32
	var fr, fs, bO, ft, fu, fv, fw, fx, bP, fy, fz, am, bQ, fA, fB, fC int32
	var fD, fE, fF, fG, bR, fH, fI, an, fJ, bS, aI, fK, fL, x, fM, bT int32
	var fN, bU, fO, fP, fQ, fR, fS, fT, bV, fU, fV, fW, bW, fX, bX, bY int32
	var aJ, fY, fZ, f0, f1, f, g, h, i, j, k, f2, f3, f4, f5, f6 int32
	var f7, y, f8, f9, ga int32
	_ = fZ
	V = 0
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	W = l0
	X = l1
	aK = l2
	z = V
	aL = V
	A = V
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	e = V
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	ap = aK
	l = aL
o:
	ci = m.G1
	aN = 0
	if base.B2i32(ci == aN)|base.B2i32(e == aN) != 0 {
		goto p
	}
	c = X
q:
	c2 = m.G1
	if c2 == 0 {
		goto r
	}
	d = W
	ad = ap
s:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	c6 = m.G1
	if c6 == 0 {
		goto v
	}
	D = ad
w:
	c8 = m.G1
	if D != 0 {
		goto x
	}
	a3 = 1
y:
	if a3 != 0 {
		goto z
	}
	E = D
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	F = E
	G = z
	s = A
C:
	a6 = 1
	df = m.G1
	if df|s == 0 {
		H = G<<(uint(a6)%32) | a6
		goto D
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	bg = G
F:
	H = bg
D:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	bh = F
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	I = bh
J:
	dR = m.G1
	if I != 0 {
		goto K
	}
	bi = 1
L:
	if bi != 0 {
		goto M
	}
	J = I
N:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	K = J
	L = H
	u = s
P:
	bl = 1
	dY = m.G1
	if dY|u == 0 {
		N = L<<(uint(bl)%32) | bl
		goto Q
	}
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	bv = L
S:
	N = bv
Q:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	bw = K
U:
	ey = m.G1
	if ey == 0 {
		goto V
	}
	O = bw
W:
	eA = m.G1
	if O != 0 {
		goto X
	}
	bx = 1
Y:
	if bx != 0 {
		goto Z
	}
	P = O
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	Q = P
	R = N
	p = u
ac:
	bA = 1
	eI = m.G1
	if eI|p == 0 {
		S = R<<(uint(bA)%32) | bA
		goto ad
	}
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
	bK = R
af:
	S = bK
ad:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 10) != 0 {
		goto ag
	}
	bL = Q
ah:
	fi = m.G1
	if fi == 0 {
		goto ai
	}
	T = bL
aj:
	fk = m.G1
	if T != 0 {
		goto ak
	}
	bM = 1
al:
	if bM != 0 {
		goto am
	}
	U = T
an:
	fp = m.G1
	if fp == 0 {
		goto ao
	}
	ak = U
	al = S
ap:
	fr = m.G1
	if fr|al != 0 {
		goto aq
	}
	bY = 1
	aJ = d<<(uint(bY)%32) | bY
ar:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 13) != 0 {
		goto as
	}
at:
	f1 = m.G1
	if f1 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = b4
	X = b9
	aK = b5
	z = b6
	aL = b7
	A = b8
	goto k
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = k
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 24
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	e = cg
	goto m
n:
	aM = m.G0
	ao = aM - 16
	m.G0 = ao
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	ap = aM
	l = ao
	goto o
p:
	aO = 0
	cj = m.G1
	if cj == 2 {
		goto av
	}
	n = W
	r = X
aw:
	cq = m.G1
	if cq == 2 {
		goto ax
	}
	B = aO
ay:
	cx = m.G1
	if cx != 0 {
		goto az
	}
	aq = base.B2i32(n < 0)
aA:
	cy = m.G1
	if cy == 0 {
		goto aB
	}
	aQ = aq
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	Y = n
	as = r
aE:
	cC = m.G1
	aU = 0
	if base.B2i32(cC == aU)|base.B2i32(B == aU) != 0 {
		goto aF
	}
aG:
	cE = m.G1
	if cE == 0 {
		goto aH
	}
	at = Y
	au = as
aI:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(B == 1) != 0 {
		goto aJ
	}
	av = at
aK:
	cI = m.G1
	if cI == 0 {
		goto aL
	}
	o = av
	aw = au
aM:
	cJ = m.G1
	cK = m.G1
	if cK != 0 {
		goto aN
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax&32768 == 0 {
		goto aO
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aX = cL
aP:
	ay = ax
	aY = base.B2i32(aX == 0)
aQ:
	if aY != 0 {
		goto aR
	}
	aZ = 1
aS:
	if aZ != 0 {
		goto aT
	}
aU:
	cO = m.G1
	if cO == 0 {
		goto aV
	}
	Z = o
	az = ay
d:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(B == 3) != 0 {
		goto aW
	}
aX:
	cR = m.G1
	if cR == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c1 = m.G1
	if c1 == 1 {
		f = W
		g = X
		h = ap
		i = z
		j = A
		k = 0
		goto a
	}
	c = aA
	goto q
av:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	n = co
	r = cp
	goto aw
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aa
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ab
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	aA = 0
	goto c
ax:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	B = cw
	goto ay
az:
	aq = aO
	goto aA
aB:
	if aq != 0 {
		Z = n
		az = r
		goto d
	}
	aQ = base.B2i32(n == 0)
	goto aC
aD:
	if aQ != 0 {
		at = n
		au = r
		goto aI
	}
	if n != 1 {
		Z = n
		az = r
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	cA = base.B2i32(C == 0)
	if C == 0 {
		ar = cA
		goto e
	}
	aR = C & 3
	if aR != 0 {
		ar = aR
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = base.B2i32(aS&31 == 8)
	if aS&31 == 8 {
		o = C
		aw = aT
		goto aM
	}
	ar = aT
e:
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = cB
	as = ar
	goto aE
aF:
	aV = 0
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16845570, aV)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aa = Y
		ab = as
		ac = aV
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	cG = Fn4742(m)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cH = m.G1
	if cH == aW {
		aa = at
		ab = au
		ac = aW
		goto b
	}
	av = cG
	goto aK
aL:
	aA = av
	goto c
aN:
	ay = aw
	aY = aw
	goto aQ
aO:
	aX = int32(uint32(ax)>>16) & 15
	goto aP
aR:
	aZ = cJ
	goto aS
aT:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(B == 2) != 0 {
		goto aZ
	}
a0:
	goto aU
aZ:
	m.StepsLeft = b - 1
	Fn4734(m, o, 503, o)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aa = o
		ab = ay
		ac = 2
		goto b
	}
	goto a0
aV:
	aA = o
	goto c
aW:
	a0 = 1
	m.StepsLeft = b - 1
	Fn8601(m, Z, 0, a0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a0 {
		aa = Z
		ab = az
		ac = 3
		goto b
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 497
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l
	d = c3 - 1
	ad = l + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn4557(m, 495, ad)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c5 = m.G1
	if c5 == a2 {
		f = d
		g = c
		h = ad
		i = z
		j = A
		k = a2
		goto a
	}
	goto u
v:
	c7 = *(*int32)(unsafe.Add(a, _consts[8]))
	D = c7
	goto w
x:
	a3 = c8
	goto y
z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 2) != 0 {
		goto a1
	}
	aB = D
a2:
	dc = m.G1
	if dc == 0 {
		goto a3
	}
a4:
	E = aB
	goto A
a1:
	m.StepsLeft = b - 1
	da = Fn7939(m, 16848967, 21)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = d
		g = c
		h = D
		i = z
		j = A
		k = 2
		goto a
	}
	aB = da
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[8])) = aB
	goto a4
B:
	if E&1 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	de = Fn7945(m, E)
	a = m.M
	b = m.StepsLeft
	a4 = de
a6:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	F = a4
	G = a5
	s = base.B2i32(1073741823 < uint32(a5))
	goto C
a5:
	a4 = E<<8 | 14
	goto a6
E:
	a7 = 0
	dh = m.G1
	if dh == 2 {
		goto a7
	}
	ae = G
	a9 = a7
a8:
	do = m.G1
	if do == 2 {
		goto a9
	}
	ba = a7
ba:
	dv = m.G1
	if dv == 0 {
		goto bb
	}
	af = a9
bc:
	dx = m.G1
	bb = 0
	if base.B2i32(dx == bb)|base.B2i32(ba == bb) != 0 {
		goto bd
	}
	t = af
be:
	dA = m.G1
	if dA == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		f = d
		g = c
		h = F
		i = G
		j = s
		k = 3
		goto a
	}
	bg = bf
	goto F
a7:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(a8)))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ae = dm
	a9 = dn
	goto a8
bg:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ae
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = af
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bf = 0
	goto f
a9:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = du
	goto ba
bb:
	dw = *(*int32)(unsafe.Add(a, _consts[9]))
	af = dw
	goto bc
bd:
	aC = 1
	m.StepsLeft = b - 1
	dy = Fn3252(m, af, aC, aC)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == aC {
		goto bg
	}
	t = dy
	goto be
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if bc&16384 != 0 {
		goto bh
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ae
	bd = 1
bi:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bd
	bf = t
	goto f
bh:
	*(*int32)(unsafe.Add(a, uint32(t))) = bc&-16744449 | 32768
	bd = ae
	goto bi
G:
	m.StepsLeft = b - 1
	dN = Fn4775(m, c, F, H)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = d
		g = c
		h = F
		i = H
		j = s
		k = 4
		goto a
	}
	bh = dN
	goto H
I:
	dQ = *(*int32)(unsafe.Add(a, _consts[10]))
	I = dQ
	goto J
K:
	bi = dR
	goto L
M:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 5) != 0 {
		goto bj
	}
	aD = I
bk:
	dV = m.G1
	if dV == 0 {
		goto bl
	}
bm:
	J = aD
	goto N
bj:
	m.StepsLeft = b - 1
	dT = Fn7939(m, 16848965, 23)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		f = d
		g = c
		h = I
		i = H
		j = s
		k = 5
		goto a
	}
	aD = dT
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[10])) = aD
	goto bm
O:
	if J&1 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	dX = Fn7945(m, J)
	a = m.M
	b = m.StepsLeft
	bj = dX
bo:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = bj
	L = bk
	u = base.B2i32(1073741823 < uint32(bk))
	goto P
bn:
	bj = J<<8 | 14
	goto bo
R:
	bm = 0
	d0 = m.G1
	if d0 == 2 {
		goto bp
	}
	ag = L
	bo = bm
bq:
	d7 = m.G1
	if d7 == 2 {
		goto br
	}
	bp = bm
bs:
	ee = m.G1
	if ee == 0 {
		goto bt
	}
	ah = bo
bu:
	eg = m.G1
	bq = 0
	if base.B2i32(eg == bq)|base.B2i32(bp == bq) != 0 {
		goto bv
	}
	v = ah
bw:
	ej = m.G1
	if ej == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eu = m.G1
	if eu == 1 {
		f = d
		g = c
		h = K
		i = L
		j = u
		k = 6
		goto a
	}
	bv = bu
	goto S
bp:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ag = d5
	bo = d6
	goto bq
by:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ag
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ah
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	bu = 0
	goto g
br:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bp = ed
	goto bs
bt:
	ef = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = ef
	goto bu
bv:
	aE = 1
	m.StepsLeft = b - 1
	eh = Fn3252(m, ah, aE, aE)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == aE {
		goto by
	}
	v = eh
	goto bw
bx:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br&16384 != 0 {
		goto bz
	}
	ek = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	bs = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bs
	bu = v
	goto g
bz:
	*(*int32)(unsafe.Add(a, uint32(v))) = br&-16744449 | 32768
	bs = ag
	goto bA
T:
	m.StepsLeft = b - 1
	ew = Fn4775(m, c, K, N)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		f = d
		g = c
		h = K
		i = N
		j = u
		k = 7
		goto a
	}
	bw = ew
	goto U
V:
	ez = *(*int32)(unsafe.Add(a, _consts[11]))
	O = ez
	goto W
X:
	bx = eA
	goto Y
Z:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 8) != 0 {
		goto bB
	}
	aF = O
bC:
	eE = m.G1
	if eE == 0 {
		goto bD
	}
bE:
	P = aF
	goto aa
bB:
	m.StepsLeft = b - 1
	eC = Fn7939(m, 16848942, 22)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		f = d
		g = c
		h = O
		i = N
		j = u
		k = 8
		goto a
	}
	aF = eC
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[11])) = aF
	goto bE
ab:
	if P&1 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	eG = Fn7945(m, P)
	a = m.M
	b = m.StepsLeft
	by = eG
bG:
	eH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = d - eH
	Q = by
	R = bz
	p = base.B2i32(1073741823 < uint32(bz))
	goto ac
bF:
	by = P<<8 | 14
	goto bG
ae:
	bB = 0
	eK = m.G1
	if eK == 2 {
		goto bH
	}
	ai = R
	bD = bB
bI:
	eR = m.G1
	if eR == 2 {
		goto bJ
	}
	bE = bB
bK:
	eY = m.G1
	if eY == 0 {
		goto bL
	}
	aj = bD
bM:
	e0 = m.G1
	bF = 0
	if base.B2i32(e0 == bF)|base.B2i32(bE == bF) != 0 {
		goto bN
	}
	w = aj
bO:
	e3 = m.G1
	if e3 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		f = d
		g = c
		h = Q
		i = R
		j = p
		k = 9
		goto a
	}
	bK = bJ
	goto af
bH:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bC)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ai = eP
	bD = eQ
	goto bI
bQ:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ai
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aj
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	bJ = 0
	goto h
bJ:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bE = eX
	goto bK
bL:
	eZ = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = eZ
	goto bM
bN:
	aG = 1
	m.StepsLeft = b - 1
	e1 = Fn3252(m, aj, aG, aG)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == aG {
		goto bQ
	}
	w = e1
	goto bO
bP:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if bG&16384 != 0 {
		goto bR
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = ai
	bH = 1
bS:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bH
	bJ = w
	goto h
bR:
	*(*int32)(unsafe.Add(a, uint32(w))) = bG&-16744449 | 32768
	bH = ai
	goto bS
ag:
	m.StepsLeft = b - 1
	fg = Fn4775(m, c, Q, S)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = d
		g = c
		h = Q
		i = S
		j = p
		k = 10
		goto a
	}
	bL = fg
	goto ah
ai:
	fj = *(*int32)(unsafe.Add(a, _consts[12]))
	T = fj
	goto aj
ak:
	bM = fk
	goto al
am:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 11) != 0 {
		goto bT
	}
	aH = T
bU:
	fo = m.G1
	if fo == 0 {
		goto bV
	}
bW:
	U = aH
	goto an
bT:
	m.StepsLeft = b - 1
	fm = Fn7939(m, 16848898, 15)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		f = d
		g = c
		h = T
		i = S
		j = p
		k = 11
		goto a
	}
	aH = fm
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[12])) = aH
	goto bW
ao:
	if U&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	fq = Fn7945(m, U)
	a = m.M
	b = m.StepsLeft
	bN = fq
bY:
	ak = bN
	al = base.B2i32(1073741823 < uint32(d))
	goto ap
bX:
	bN = U<<8 | 14
	goto bY
aq:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 12) != 0 {
		goto bZ
	}
	bX = d
b0:
	aJ = bX
	goto ar
bZ:
	bO = 0
	ft = m.G1
	if ft == 2 {
		goto b1
	}
	am = d
	bQ = bO
b2:
	fA = m.G1
	if fA == 2 {
		goto b3
	}
	bR = bO
b4:
	fH = m.G1
	if fH == 0 {
		goto b5
	}
	an = bQ
b6:
	fJ = m.G1
	bS = 0
	if base.B2i32(fJ == bS)|base.B2i32(bR == bS) != 0 {
		goto b7
	}
	x = an
b8:
	fM = m.G1
	if fM == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fX = m.G1
	if fX == 1 {
		f = d
		g = c
		h = ak
		i = al
		j = p
		k = 12
		goto a
	}
	bX = bW
	goto b0
b1:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 8
	fx = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bP)))
	fz = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	am = fy
	bQ = fz
	goto b2
ca:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = am
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = an
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 8
	bW = 0
	goto i
b3:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bR = fG
	goto b4
b5:
	fI = *(*int32)(unsafe.Add(a, _consts[9]))
	an = fI
	goto b6
b7:
	aI = 1
	m.StepsLeft = b - 1
	fK = Fn3252(m, an, aI, aI)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == aI {
		goto ca
	}
	x = fK
	goto b8
b9:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if bT&16384 != 0 {
		goto cb
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = am
	bU = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = bU
	bW = x
	goto i
cb:
	*(*int32)(unsafe.Add(a, uint32(x))) = bT&-16744449 | 32768
	bU = am
	goto cc
as:
	m.StepsLeft = b - 1
	fZ = Fn4775(m, c, ak, aJ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = aJ
		g = c
		h = ak
		i = al
		j = p
		k = 13
		goto a
	}
	goto at
au:
	m.G0 = l + 16
	m.StepsLeft = b
	return c
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, ay, az, aA, N, aB, aC, aD, p, q, ac, aE, aF, aG, aH int32
	var aI, aJ, aK, d, aL, aM, ad, j, aN, ae, af, aO, aP, aQ, aR, aS int32
	var ag, aT, aU, h, k, aV, aW, aX, aY, aZ, a0, a1, l, a2, O, a3 int32
	var ah, a4, n, a5, ai, aj, ak, P, a6, r, Q, a7, al, am, a8, a9 int32
	var R, S, ba, bb, an, bc, T, bd, i, U, be, bf, V, bg, ao, W int32
	var ap, aq, bh, bi, bj, s, X, bk, ar, bl, bm, t, u, v, bn, bo int32
	var bp, bq, br, bs, as, bt, bu, bv, Y, bw, c, bx, by, o, bz, at int32
	var bA, bB, au, bC, w, bD, bE, bF, bG, x, bH, bI, bJ, bK, y, bL int32
	var bM, bN, bO, z, bP, bQ, bR, bS, A, bT, bU, bV, bW, B, bX, bY int32
	var bZ, b0, C, b1, b2, b3, b4, D, b5, b6, b7, b8, E, b9, ca, cb int32
	var cc, F, cd, ce, cf, cg, G, ch, ci, cj, ck, H, cl, cm, cn, co int32
	var I, cp, cq, cr, cs, J, ct, cu, cv, cw, K, cx, cy, cz, cA, L int32
	var cB, cC, cD, cE, Z, cF, av, cG, aa, cH, cI, cJ, e, f, g, cK int32
	var cL, cM, cN, cO, cP, ab, cQ, cR, cS int32
	aw = m.G1
	if aw == 2 {
		goto f
	}
	p = l0
	q = l1
	ac = l2
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = 0
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	j = ac
k:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(d == ae) != 0 {
		goto l
	}
	c = q
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	o = p
o:
	bz = m.G1
	if o != 0 {
		goto p
	}
	at = 1
q:
	if at != 0 {
		goto r
	}
	av = o
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	aa = av
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 18) != 0 {
		goto v
	}
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	p = aB
	q = aC
	ac = aD
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = g
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = j
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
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
	d = aK
	goto i
j:
	aM = m.G0
	ad = aM - 16
	m.G0 = ad
	j = ad
	goto k
l:
	af = 0
	aO = m.G1
	if aO == 2 {
		goto y
	}
	h = p
	k = q
z:
	aV = m.G1
	if aV == 2 {
		goto A
	}
	l = af
B:
	a2 = m.G1
	if a2 != 0 {
		goto C
	}
	O = base.B2i32(h < 0)
D:
	a3 = m.G1
	if a3 == 0 {
		goto E
	}
	ah = O
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	r = h
	Q = k
H:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(l == al) != 0 {
		goto I
	}
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	R = r
	S = Q
L:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	T = R
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	i = T
	U = S
P:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V&32768 == 0 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+28)))
	ao = bg
S:
	W = V
	ap = base.B2i32(ao == 0)
T:
	if ap != 0 {
		goto U
	}
	aq = 1
V:
	if aq != 0 {
		goto W
	}
X:
	bj = m.G1
	if bj == 0 {
		goto Y
	}
	s = i
	X = W
d:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bw = m.G1
	if bw == 1 {
		e = p
		f = q
		g = 0
		goto a
	}
	c = Y
	goto m
y:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = aT
	k = aU
	goto z
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = v
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(as))) = t
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = u
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	Y = 0
	goto c
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto B
C:
	O = af
	goto D
E:
	if O != 0 {
		s = h
		X = k
		goto d
	}
	ah = base.B2i32(h == 0)
	goto F
G:
	if ah != 0 {
		R = h
		S = k
		goto L
	}
	if h != 1 {
		s = h
		X = k
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = base.B2i32(n == 0)
	if n == 0 {
		P = a5
		goto e
	}
	ai = n & 3
	if ai != 0 {
		P = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.B2i32(aj&31 == 8)
	if aj&31 == 8 {
		i = n
		U = ak
		goto P
	}
	P = ak
e:
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	r = a6
	Q = P
	goto H
I:
	am = 0
	m.StepsLeft = b - 1
	Fn3993(m, r, 16845570, am)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = r
		u = Q
		v = am
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	bb = Fn4742(m)
	a = m.M
	b = m.StepsLeft
	an = 1
	bc = m.G1
	if bc == an {
		t = R
		u = S
		v = an
		goto b
	}
	T = bb
	goto N
O:
	Y = T
	goto c
Q:
	W = U
	ap = U
	goto T
R:
	ao = int32(uint32(V)>>16) & 15
	goto S
U:
	aq = be
	goto V
W:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 2) != 0 {
		goto ac
	}
ad:
	goto X
ac:
	m.StepsLeft = b - 1
	Fn4734(m, i, 503, i)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = i
		u = W
		v = 2
		goto b
	}
	goto ad
Y:
	Y = i
	goto c
Z:
	ar = 1
	m.StepsLeft = b - 1
	Fn8601(m, s, 0, ar)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == ar {
		t = s
		u = X
		v = 3
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	o = by
	goto o
p:
	at = bz
	goto q
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto ae
	}
	w = o
af:
	bD = m.G1
	if bD == 0 {
		goto ag
	}
ah:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto ai
	}
	x = w
aj:
	bH = m.G1
	if bH == 0 {
		goto ak
	}
al:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto am
	}
	y = x
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
ap:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 4) != 0 {
		goto aq
	}
	z = y
ar:
	bP = m.G1
	if bP == 0 {
		goto as
	}
at:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 5) != 0 {
		goto au
	}
	A = z
av:
	bT = m.G1
	if bT == 0 {
		goto aw
	}
ax:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
	B = A
az:
	bX = m.G1
	if bX == 0 {
		goto aA
	}
aB:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
	C = B
aD:
	b1 = m.G1
	if b1 == 0 {
		goto aE
	}
aF:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 8) != 0 {
		goto aG
	}
	D = C
aH:
	b5 = m.G1
	if b5 == 0 {
		goto aI
	}
aJ:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(d == 9) != 0 {
		goto aK
	}
	E = D
aL:
	b9 = m.G1
	if b9 == 0 {
		goto aM
	}
aN:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 10) != 0 {
		goto aO
	}
	F = E
aP:
	cd = m.G1
	if cd == 0 {
		goto aQ
	}
aR:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(d == 11) != 0 {
		goto aS
	}
	G = F
aT:
	ch = m.G1
	if ch == 0 {
		goto aU
	}
aV:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	H = G
aX:
	cl = m.G1
	if cl == 0 {
		goto aY
	}
aZ:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 13) != 0 {
		goto a0
	}
	I = H
a1:
	cp = m.G1
	if cp == 0 {
		goto a2
	}
a3:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 14) != 0 {
		goto a4
	}
	J = I
a5:
	ct = m.G1
	if ct == 0 {
		goto a6
	}
a7:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 15) != 0 {
		goto a8
	}
	K = J
a9:
	cx = m.G1
	if cx == 0 {
		goto ba
	}
bb:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 16) != 0 {
		goto bc
	}
	L = K
bd:
	cB = m.G1
	if cB == 0 {
		goto be
	}
bf:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 17) != 0 {
		goto bg
	}
	Z = L
bh:
	cF = m.G1
	if cF == 0 {
		goto bi
	}
bj:
	av = Z
	goto s
ae:
	m.StepsLeft = b - 1
	bB = Fn7939(m, 16783915, 9)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		e = o
		f = c
		g = au
		goto a
	}
	w = bB
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[13])) = w
	goto ah
ai:
	m.StepsLeft = b - 1
	bF = Fn7939(m, 16863588, 10)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		e = w
		f = c
		g = 2
		goto a
	}
	x = bF
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[14])) = x
	goto al
am:
	m.StepsLeft = b - 1
	bJ = Fn7939(m, 16831316, 10)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		e = x
		f = c
		g = 3
		goto a
	}
	y = bJ
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[15])) = y
	goto ap
aq:
	m.StepsLeft = b - 1
	bN = Fn7939(m, 16909922, 16)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		e = y
		f = c
		g = 4
		goto a
	}
	z = bN
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[16])) = z
	goto at
au:
	m.StepsLeft = b - 1
	bR = Fn7939(m, 16907953, 11)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		e = z
		f = c
		g = 5
		goto a
	}
	A = bR
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[17])) = A
	goto ax
ay:
	m.StepsLeft = b - 1
	bV = Fn7939(m, 16836774, 10)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		e = A
		f = c
		g = 6
		goto a
	}
	B = bV
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[18])) = B
	goto aB
aC:
	m.StepsLeft = b - 1
	bZ = Fn7939(m, 16793299, 10)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		e = B
		f = c
		g = 7
		goto a
	}
	C = bZ
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[19])) = C
	goto aF
aG:
	m.StepsLeft = b - 1
	b3 = Fn7939(m, 16832123, 10)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = C
		f = c
		g = 8
		goto a
	}
	D = b3
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	goto aJ
aK:
	m.StepsLeft = b - 1
	b7 = Fn7939(m, 16863073, 12)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		e = D
		f = c
		g = 9
		goto a
	}
	E = b7
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[21])) = E
	goto aN
aO:
	m.StepsLeft = b - 1
	cb = Fn7939(m, 16778279, 16)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		e = E
		f = c
		g = 10
		goto a
	}
	F = cb
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[22])) = F
	goto aR
aS:
	m.StepsLeft = b - 1
	cf = Fn7939(m, 16836914, 14)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		e = F
		f = c
		g = 11
		goto a
	}
	G = cf
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[23])) = G
	goto aV
aW:
	m.StepsLeft = b - 1
	cj = Fn7939(m, 16883173, 15)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		e = G
		f = c
		g = 12
		goto a
	}
	H = cj
	goto aX
aY:
	*(*int32)(unsafe.Add(a, _consts[24])) = H
	goto aZ
a0:
	m.StepsLeft = b - 1
	cn = Fn7939(m, 16883156, 16)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = H
		f = c
		g = 13
		goto a
	}
	I = cn
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[25])) = I
	goto a3
a4:
	m.StepsLeft = b - 1
	cr = Fn7939(m, 16810959, 12)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		e = I
		f = c
		g = 14
		goto a
	}
	J = cr
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[26])) = J
	goto a7
a8:
	m.StepsLeft = b - 1
	cv = Fn7939(m, 16808837, 16)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		e = J
		f = c
		g = 15
		goto a
	}
	K = cv
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[27])) = K
	goto bb
bc:
	m.StepsLeft = b - 1
	cz = Fn7939(m, 16857106, 12)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		e = K
		f = c
		g = 16
		goto a
	}
	L = cz
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[28])) = L
	goto bf
bg:
	m.StepsLeft = b - 1
	cD = Fn7939(m, 16884741, 18)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		e = L
		f = c
		g = 17
		goto a
	}
	Z = cD
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[29])) = Z
	goto bj
t:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 499
	aa = j + 8
	goto u
v:
	m.StepsLeft = b - 1
	Fn4557(m, 495, aa)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		e = aa
		f = c
		g = 18
		goto a
	}
	goto w
x:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, by, bz, bA, bB, bC, u, bD, bE, bF, bG, bH, bI, bJ, l, p int32
	var n, aD, D, E, F, bK, bL, bM, bN, bO, bP, bQ, d, bR, y, bS int32
	var bT, aE, aF, L, ak, G, bU, H, aG, al, am, an, bV, aH, bW, bX int32
	var aI, z, bY, aJ, bZ, aK, N, c, b0, ao, O, aL, aM, ap, aq, b1 int32
	var ar, b2, b3, as, q, b4, b5, b6, s, P, b7, aN, b8, b9, t, ca int32
	var cb, Q, cc, aO, cd, ce, o, cf, cg, r, ch, aP, ci, cj, v, ck int32
	var cl, aQ, cm, cn, co, aR, R, cp, cq, cr, cs, ct, cu, aS, cv, cw int32
	var S, T, cx, cy, cz, cA, cB, cC, cD, aT, cE, aU, cF, aV, cG, cH int32
	var cI, aW, cJ, cK, cL, cM, cN, cO, aX, cP, cQ, cR, cS, cT, U, cU int32
	var cV, cW, cX, aY, I, cY, cZ, c0, c1, c2, c3, aZ, c4, c5, V, W int32
	var c6, c7, c8, c9, da, db, dc, a0, dd, a1, de, a2, df, dg, dh, a3 int32
	var a4, di, dj, dk, dl, dm, dn, a5, do, dp, dq, dr, ds, X, dt, du int32
	var dv, dw, dx, dy, a6, dz, dA, Y, at, dB, dC, dD, dE, dF, dG, dH int32
	var a7, dI, a8, dJ, a9, dK, dL, dM, dN, dO, dP, dQ, dR, dS, ba, dT int32
	var dU, dV, dW, bb, Z, aa, ab, J, dX, dY, K, dZ, d0, d1, d2, d3 int32
	var d4, au, d5, d6, d7, ac, av, aw, d8, d9, ea, eb, ec, ed, ee, ax int32
	var ef, bc, eg, eh, ei, bd, ej, ek, be, el, em, en, eo, ep, eq, ay int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ad, eD, eE, bf int32
	var bg, eF, eG, bh, bi, eH, eI, eJ, eK, eL, eM, eN, bj, eO, eP, eQ int32
	var eR, eS, eT, eU, bk, eV, eW, A, az, eX, bl, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, bm, e6, e7, e8, e9, fa, fb, fc, fd, bn, fe, ff, fg int32
	var fh, fi, fj, fk, bo, fl, fm, fn, fo, fp, fq, fr, bp, fs, ft, B int32
	var aA, fu, bq, fv, fw, fx, fy, fz, fA, fB, fC, br, fD, fE, fF, fG int32
	var fH, bs, fI, fJ, fK, bt, fL, fM, fN, fO, fP, fQ, fR, bu, fS, fT int32
	var fU, fV, fW, fX, fY, bv, fZ, f0, C, aB, f1, bw, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, bx, ga, gb, gc, gd, ge, gf, gg, aC, gh, gi, gj int32
	var gk, gl, gm, gn, ae, af, ag, ah, ai, aj, gp, gq, gr, e, f, g int32
	var h, i, j, k, gs, gt, gu, gv, gw, gx, w, gy, gz, gA int32
	_, _, _, _ = ei, eY, fv, f2
	x = 0
	by = m.G1
	if by == 2 {
		goto j
	}
	l = l0
	p = l1
	n = l2
	aD = x
	D = x
	E = x
	F = x
k:
	bK = m.G1
	if bK == 2 {
		goto l
	}
	d = x
m:
	bR = m.G1
	if bR != 0 {
		goto n
	}
	y = base.B2i32(n == 0)
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	L = y
	ak = D
	G = F
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	am = ak
	an = E
s:
	bV = m.G1
	aH = 0
	if base.B2i32(bV == aH)|base.B2i32(d == aH) != 0 {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	aI = am
	z = an
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	N = L
	c = aI
y:
	b0 = m.G1
	if b0 == 0 {
		goto z
	}
	ap = N
	aq = G
A:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	b3 = m.G1
	if b3 == 0 {
		goto D
	}
	as = ap
	q = aq
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	s = l
	P = p
G:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	t = P
I:
	ca = m.G1
	if ca == 0 {
		goto J
	}
	Q = as
K:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	o = Q
M:
	cf = m.G1
	if cf == 0 {
		goto N
	}
	r = z
O:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	v = s
Q:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto R
	}
	aQ = base.B2i32(t&1 == 0)
S:
	if ck|aQ != 0 {
		goto T
	}
	R = t >> 1
U:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	cT = m.G1
	if cT != 0 {
		goto X
	}
	U = base.B2i32(o&1 == 0)
Y:
	cU = m.G1
	if U|cU != 0 {
		goto Z
	}
	I = o >> 1
aa:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
ac:
	ds = m.G1
	if ds != 0 {
		goto ad
	}
	X = base.B2i32(v == 6)
ae:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 9) != 0 {
		goto af
	}
ag:
	bb = X
	Z = I
	aa = o
	ab = r
	J = q
ah:
	dX = m.G1
	if dX == 0 {
		goto ai
	}
	K = bb
aj:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 10) != 0 {
		goto ak
	}
al:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 11) != 0 {
		goto am
	}
an:
	gn = m.G1
	if gn == 0 {
		goto ao
	}
	ae = K
	af = Z
	ag = aa
	ah = c
	ai = ab
	aj = J
b:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 12) != 0 {
		goto ap
	}
aq:
	gr = m.G1
	if gr == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = bD
	p = bJ
	n = bE
	aD = bF
	D = bG
	E = bH
	F = bI
	goto k
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = k
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 28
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
	d = bQ
	goto m
n:
	y = aD
	goto o
p:
	if y != 0 {
		ae = l
		af = p
		ag = y
		ah = D
		ai = E
		aj = F
		goto b
	}
	if n&3 != 0 {
		ae = l
		af = p
		ag = y
		ah = D
		ai = E
		aj = F
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT&31 != 12 {
		ae = l
		af = p
		ag = y
		ah = D
		ai = E
		aj = F
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = aE & -2
	L = aF
	ak = aF
	G = aE
	goto q
r:
	H = ak
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(H == 17218296)
	if H == 17218296 {
		aI = H
		z = aG
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if al != 0 {
		H = al
		goto as
	}
	am = al
	an = aG
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, L, 17218296)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		e = l
		f = p
		g = L
		h = am
		i = an
		j = G
		k = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aJ = n + 20
	if G&1 == 0 {
		goto at
	}
	aK = aJ
au:
	N = base.B2i32(l <= 0)
	c = aK
	goto y
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bZ
	goto au
z:
	if N != 0 {
		aL = N
		aM = G
		goto av
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	O = l - 1
	switch O {
	case 0:
		bb = l
		Z = p
		aa = O
		ab = z
		J = ao
		goto ah
	case 1:
		as = O
		q = ao
		goto E
	default:
		aL = O
		aM = ao
	}
av:
	ap = aL
	aq = aM
	goto A
B:
	ar = 1
	m.StepsLeft = b - 1
	Fn8601(m, l, ar, 2)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == ar {
		e = l
		f = p
		g = ap
		h = c
		i = z
		j = aq
		k = ar
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = *(*int32)(unsafe.Add(a, _consts[30]))
	s = b5
	P = b6
	goto G
H:
	aN = 0
	m.StepsLeft = b - 1
	b8 = Fn8625(m, s, P, aN, aN)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		e = s
		f = P
		g = as
		h = c
		i = z
		j = q
		k = 2
		goto a
	}
	t = b8
	goto I
J:
	cb = *(*int32)(unsafe.Add(a, _consts[31]))
	Q = cb
	goto K
L:
	aO = 0
	m.StepsLeft = b - 1
	cd = Fn8625(m, s, Q, aO, aO)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		e = s
		f = t
		g = Q
		h = c
		i = z
		j = q
		k = 3
		goto a
	}
	o = cd
	goto M
N:
	cg = *(*int32)(unsafe.Add(a, _consts[32]))
	r = cg
	goto O
P:
	aP = 0
	m.StepsLeft = b - 1
	ci = Fn8625(m, s, r, aP, aP)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		e = s
		f = t
		g = o
		h = c
		i = r
		j = q
		k = 4
		goto a
	}
	v = ci
	goto Q
R:
	aQ = r
	goto S
T:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 5) != 0 {
		goto aw
	}
	aR = t
ax:
	R = aR
	goto U
aw:
	m.StepsLeft = b - 1
	cn = Fn5901(m, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = v
		f = t
		g = o
		h = c
		i = r
		j = q
		k = 5
		goto a
	}
	aR = cn
	goto ax
V:
	cq = m.G1
	if cq == 2 {
		goto ay
	}
	S = c
	T = R
az:
	cx = m.G1
	if cx == 2 {
		goto aA
	}
	aT = 0
aB:
	cE = m.G1
	if S != 0 {
		goto aC
	}
	aU = 1
aD:
	if aU != 0 {
		goto aE
	}
aF:
	cI = m.G1
	if cI == 0 {
		goto aG
	}
d:
	cS = m.G1
	if cS == 1 {
		e = v
		f = R
		g = o
		h = c
		i = r
		j = q
		k = 6
		goto a
	}
	goto W
ay:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aS)))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	S = cv
	T = cw
	goto az
aH:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = S
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = T
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	goto d
aA:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aT = cD
	goto aB
aC:
	aU = cE
	goto aD
aE:
	cF = m.G1
	aV = 0
	if base.B2i32(cF == aV)|base.B2i32(aT == aV) != 0 {
		goto aI
	}
aJ:
	cH = m.G1
	if cH == 0 {
		goto aK
	}
	goto aF
aI:
	m.StepsLeft = b - 1
	Fn9753(m, 16826122, 16908871, 550, 16856351)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aH
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if T < 0 {
		goto aL
	}
	aW = T
aM:
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = aW
	goto d
aL:
	aW = -1
	goto aM
X:
	U = R
	goto Y
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 7) != 0 {
		goto aN
	}
	aY = U
aO:
	I = aY
	goto aa
aN:
	m.StepsLeft = b - 1
	cW = Fn5901(m, o)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		e = v
		f = U
		g = o
		h = c
		i = r
		j = q
		k = 7
		goto a
	}
	aY = cW
	goto aO
ab:
	cZ = m.G1
	if cZ == 2 {
		goto aP
	}
	V = c
	W = I
aQ:
	c6 = m.G1
	if c6 == 2 {
		goto aR
	}
	a0 = 0
aS:
	dd = m.G1
	if V != 0 {
		goto aT
	}
	a1 = 1
aU:
	if a1 != 0 {
		goto aV
	}
aW:
	dh = m.G1
	if dh == 0 {
		goto aX
	}
e:
	dr = m.G1
	if dr == 1 {
		e = v
		f = I
		g = o
		h = c
		i = r
		j = q
		k = 8
		goto a
	}
	goto ac
aP:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	V = c4
	W = c5
	goto aQ
aY:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = W
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	goto e
aR:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a0 = dc
	goto aS
aT:
	a1 = dd
	goto aU
aV:
	de = m.G1
	a2 = 0
	if base.B2i32(de == a2)|base.B2i32(a0 == a2) != 0 {
		goto aZ
	}
a0:
	dg = m.G1
	if dg == 0 {
		goto a1
	}
	goto aW
aZ:
	m.StepsLeft = b - 1
	Fn9753(m, 16826122, 16908871, 538, 16793310)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aY
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	a3 = 2
	if 8 <= uint32(W-a3) {
		goto a2
	}
	a4 = W
a3:
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = a4
	goto e
a2:
	a4 = a3
	goto a3
ad:
	X = v
	goto ae
af:
	du = m.G1
	if du == 2 {
		goto a4
	}
	Y = c
	at = X
a5:
	dB = m.G1
	if dB == 2 {
		goto a6
	}
	a7 = 0
a7:
	dI = m.G1
	if Y != 0 {
		goto a8
	}
	a8 = 1
a9:
	if a8 != 0 {
		goto ba
	}
bb:
	dM = m.G1
	if dM == 0 {
		goto bc
	}
f:
	dW = m.G1
	if dW == 1 {
		e = X
		f = I
		g = o
		h = c
		i = r
		j = q
		k = 9
		goto a
	}
	goto ag
a4:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(a6)))
	dA = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	Y = dz
	at = dA
	goto a5
bd:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = at
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto f
a6:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a7 = dH
	goto a7
a8:
	a8 = dI
	goto a9
ba:
	dJ = m.G1
	a9 = 0
	if base.B2i32(dJ == a9)|base.B2i32(a7 == a9) != 0 {
		goto be
	}
bf:
	dL = m.G1
	if dL == 0 {
		goto bg
	}
	goto bb
be:
	m.StepsLeft = b - 1
	Fn9753(m, 16826122, 16908871, 526, 16852337)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto bd
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = base.B2i32(at != 0)
	goto f
ai:
	dY = *(*int32)(unsafe.Add(a, _consts[33]))
	K = dY
	goto aj
ak:
	d0 = m.G1
	if d0 == 2 {
		goto bh
	}
	ac = n
	av = K
	aw = J
bi:
	d8 = m.G1
	if d8 == 2 {
		goto bj
	}
	ax = 0
bk:
	ef = m.G1
	bc = 0
	if base.B2i32(ef == bc)|base.B2i32(ax == bc) != 0 {
		goto bl
	}
bm:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(ax == 1) != 0 {
		goto bn
	}
bo:
	ek = m.G1
	if ek == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eu = m.G1
	if eu == 1 {
		e = K
		f = Z
		g = aa
		h = c
		i = ab
		j = J
		k = 10
		goto a
	}
	goto al
bh:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(au)))
	d6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ac = d5
	av = d6
	aw = d7
	goto bi
h:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = be
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto g
bj:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ax = ee
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn8498(m, ac)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		be = 0
		goto h
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	ei = Fn8501(m, ac, av, aw)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ej = m.G1
	if ej == bd {
		be = bd
		goto h
	}
	goto bo
am:
	ew = m.G1
	if ew == 2 {
		goto bp
	}
	ad = x
bq:
	eD = m.G1
	eE = m.G1
	if eE != 0 {
		goto br
	}
	bf = c
bs:
	bg = 0
	if eD|base.B2i32(bf == bg) == bg {
		goto bt
	}
	eG = m.G1
	bh = 0
	if base.B2i32(eG == bh)|base.B2i32(ad == bh) != 0 {
		goto bu
	}
bv:
	fc = m.G1
	if fc == 0 {
		goto bw
	}
bx:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ad == 1) != 0 {
		goto by
	}
bz:
	fJ = m.G1
	if fJ == 0 {
		goto bA
	}
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(ad == 2) != 0 {
		goto bB
	}
bC:
	gg = m.G1
	if gg == 0 {
		goto bD
	}
i:
	gm = m.G1
	if gm == 1 {
		e = K
		f = Z
		g = aa
		h = c
		i = ab
		j = J
		k = 11
		goto a
	}
	goto an
c:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aC
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	goto i
bp:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	ad = eC
	goto bq
br:
	bf = 1
	goto bs
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eF != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 536
	goto i
bu:
	bi = 0
	eH = m.G1
	if eH == 2 {
		goto bE
	}
	bj = bi
bF:
	eO = m.G1
	if eO == 2 {
		goto bG
	}
	bk = bi
bH:
	eV = m.G1
	if eV == 0 {
		goto bI
	}
	az = bj
bJ:
	eX = m.G1
	bl = 0
	if base.B2i32(eX == bl)|base.B2i32(bk == bl) != 0 {
		goto bK
	}
bL:
	e0 = m.G1
	if e0 == 0 {
		goto bM
	}
bN:
	fb = m.G1
	if fb == 1 {
		aC = 0
		goto c
	}
	goto bv
bE:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bj = eN
	goto bF
bO:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + bm
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = az
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + bm
	goto bN
bG:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bk = eU
	goto bH
bI:
	eW = m.G0
	A = eW - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 498
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16785696
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(A))) = 16826122
	az = A
	goto bJ
bK:
	m.StepsLeft = b - 1
	eY = Fn9809(m, 18694048, 17011899, az)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bO
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bn = 0
	fe = m.G1
	if fe == 2 {
		goto bP
	}
	bo = bn
bQ:
	fl = m.G1
	if fl == 2 {
		goto bR
	}
	bp = bn
bS:
	fs = m.G1
	if fs == 0 {
		goto bT
	}
	aA = bo
bU:
	fu = m.G1
	bq = 0
	if base.B2i32(fu == bq)|base.B2i32(bp == bq) != 0 {
		goto bV
	}
bW:
	fx = m.G1
	if fx == 0 {
		goto bX
	}
bY:
	bs = 1
	fI = m.G1
	if fI == bs {
		aC = bs
		goto c
	}
	goto bz
bP:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	bo = fk
	goto bQ
bZ:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + br
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aA
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + br
	goto bY
bR:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bp = fr
	goto bS
bT:
	ft = m.G0
	B = ft - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 16785696
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(B))) = 16828684
	aA = B
	goto bU
bV:
	m.StepsLeft = b - 1
	fv = Fn9809(m, 18694048, 17011899, aA)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bZ
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bt = 0
	fL = m.G1
	if fL == 2 {
		goto b0
	}
	bu = bt
b1:
	fS = m.G1
	if fS == 2 {
		goto b2
	}
	bv = bt
b3:
	fZ = m.G1
	if fZ == 0 {
		goto b4
	}
	aB = bu
b5:
	f1 = m.G1
	bw = 0
	if base.B2i32(f1 == bw)|base.B2i32(bv == bw) != 0 {
		goto b6
	}
b7:
	f4 = m.G1
	if f4 == 0 {
		goto b8
	}
b9:
	gf = m.G1
	if gf == 1 {
		aC = 2
		goto c
	}
	goto bC
b0:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	bu = fR
	goto b1
ca:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + bx
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = aB
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + bx
	goto b9
b2:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bv = fY
	goto b3
b4:
	f0 = m.G0
	C = f0 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 500
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16785696
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(C))) = 16828734
	aB = C
	goto b5
b6:
	m.StepsLeft = b - 1
	f2 = Fn9809(m, 18694048, 17011899, aB)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto ca
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b
	return n
ap:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16826116)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		e = ae
		f = af
		g = ag
		h = ah
		i = ai
		j = aj
		k = 12
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, bu, B, n int32
	var r, aB, aC, aD, s, bv, bw, bx, by, bz, bA, bB, f, bC, bD, aE int32
	var aF, N, C, u, bE, D, o, ag, aG, ah, y, aH, aI, bF, bG, E int32
	var F, O, bH, aJ, P, bI, bJ, bK, bL, bM, Q, bN, bO, bP, bQ, v int32
	var aK, aL, aM, bR, bS, bT, bU, bV, bW, bX, aN, bY, bZ, ai, aO, G int32
	var b0, b1, aj, R, ak, al, b2, aP, b3, b4, S, b5, aQ, b6, b7, am int32
	var b8, b9, ca, cb, cc, cd, T, ce, cf, cg, aR, ch, an, ci, U, cj int32
	var aS, ck, cl, ao, ap, aq, ar, cm, cn, V, co, cp, cq, H, aT, aU int32
	var aV, cr, cs, W, ct, aW, aX, aY, aZ, a0, w, p, c, d, cu, X int32
	var cv, a1, a2, cw, a3, a4, as, Y, q, cx, Z, at, au, cy, cz, cA int32
	var a5, cB, a6, a7, aa, a8, av, a9, e, aw, cC, cD, cE, ab, cF, cG int32
	var ac, cH, cI, cJ, z, cK, cL, cM, cN, ad, cO, cP, cQ, ax, cR, cS int32
	var ba, cT, cU, ae, cV, cW, cX, ay, cY, cZ, bb, c0, c1, af, c2, c3 int32
	var c4, az, c5, c6, bc, c7, bd, be, c8, I, J, K, L, c9, da, db int32
	var bf, bg, bh, bi, dc, dd, aA, de, df, dg, g, h, i, j, k, l int32
	var dh, di, dj, dk, dl, dm, x, dn, do, dp int32
	_ = ct
	A = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	B = l0
	n = l1
	r = l2
	aB = A
	aC = A
	aD = A
	s = A
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	f = A
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	N = aB
	C = aC
	u = aD
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	E = B
	F = N
	O = C
p:
	bH = m.G1
	aJ = 0
	if base.B2i32(bH == aJ)|base.B2i32(f == aJ) != 0 {
		goto q
	}
	an = n
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	U = an
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	ao = E
	ap = U
	aq = F
	ar = O
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	V = ao
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	H = V
	aT = ap
	aU = aq
	aV = ar
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	aY = aT
	aZ = aU
	a0 = aV
F:
	w = H
	p = aY
	c = aZ
	d = a0
b:
	cu = m.G1
	if cu != 0 {
		goto G
	}
	X = base.B2i32(r == 0)
H:
	cv = m.G1
	if cv == 0 {
		goto I
	}
	as = X
	Y = p
	q = s
J:
	cx = m.G1
	if cx == 0 {
		goto K
	}
	au = as
L:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	a5 = au
P:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	e = a5
	aw = Y
R:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	cE = m.G1
	if cE != 0 {
		goto U
	}
	ab = base.B2i32(c == 2)
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	ac = ab
X:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	z = d
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
	ad = ac
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	ax = ad
ad:
	cR = m.G1
	if cR == 0 {
		goto ae
	}
	ae = ax
af:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	ay = ae
ah:
	cY = m.G1
	if cY == 0 {
		goto ai
	}
	af = ay
aj:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	az = af
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
an:
	bd = az
	be = z
ao:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	I = e
	J = bd
	K = be
	L = q
d:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
	bf = I
	bg = J
	bh = K
	bi = L
at:
	dc = m.G1
	if dc == 0 {
		goto au
	}
	aA = bf
av:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	B = bo
	n = bu
	r = bp
	aB = bq
	aC = br
	aD = bs
	s = bt
	goto j
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto l
m:
	bD = m.G0
	aE = bD - 32
	m.G0 = aE
	aF = 2
	N = aF
	C = aF
	u = aE
	goto n
o:
	switch B {
	case 0:
		w = B
		p = n
		c = N
		d = C
		goto b
	case 1:
		goto az
	case 2:
	default:
		ao = B
		ap = n
		aq = N
		ar = C
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = base.B2i32(y != 2)
	if aH == 0 {
		goto aA
	}
	if y == 0 {
		goto e
	}
	if y&3 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	bF = base.B2i32(aI&31 == 8)
	if aI&31 == 8 {
		w = bF
		p = n
		c = y
		d = ah
		goto b
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[34]))
	E = bG
	F = y
	O = ah
	goto p
az:
	D = 2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = base.B2i32(o != D)
	if ag == 0 {
		goto aB
	}
	if o == 0 {
		goto aC
	}
	aG = base.B2i32(o&3 == 0)
	if o&3 == 0 {
		H = o
		aT = aG
		aU = D
		aV = C
		goto D
	}
	w = o
	p = aG
	c = D
	d = o
	goto b
aB:
	w = o
	p = ag
	c = D
	d = 2
	goto b
aC:
	w = o
	p = ag
	c = D
	d = o
	goto b
aA:
	w = aH
	p = n
	c = 2
	d = ah
	goto b
q:
	P = 0
	bI = m.G1
	if bI == 2 {
		goto aD
	}
	v = F
	aK = P
	aL = P
	aM = P
aE:
	bR = m.G1
	if bR == 2 {
		goto aF
	}
	aN = P
aG:
	bY = m.G1
	if bY == 0 {
		goto aH
	}
	aj = v
	R = aK
	ak = aL
	al = aM
aI:
	b2 = m.G1
	aP = 0
	if base.B2i32(b2 == aP)|base.B2i32(aN == aP) != 0 {
		goto aJ
	}
	S = R
aK:
	b5 = m.G1
	if b5 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		g = E
		h = n
		i = F
		j = O
		k = s
		l = 0
		goto a
	}
	an = aR
	goto r
aD:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = bN
	aK = bO
	aL = bQ
	aM = bP
	goto aE
aM:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aj
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	aR = 0
	goto f
aF:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aN = bX
	goto aG
aH:
	bZ = m.G0
	ai = bZ - 16
	m.G0 = ai
	if v == 0 {
		goto g
	}
	if v&3 != 0 {
		goto g
	}
	G = v + 4
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	b1 = Fn6056(m, b0)
	a = m.M
	b = m.StepsLeft
	aj = 0
	R = b1
	ak = ai + 15
	al = ai
	goto aI
g:
	switch v {
	case 0:
		G = 18725124
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if v&1 != 0 {
		goto aP
	}
	aO = 18726620
aQ:
	G = aO
	goto c
aO:
	G = 18725120
	goto c
aN:
	G = 18725116
	goto c
aP:
	aO = 18725052
	goto aQ
aJ:
	m.StepsLeft = b - 1
	b3 = Fn8430(m, R, ak, 4644)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aM
	}
	S = b3
	goto aK
aL:
	if S == 2 {
		am = aj
		goto h
	}
	aQ = S + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if b6&32 == 0 {
		am = aQ
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	am = b7
h:
	m.G0 = al + 16
	aR = am
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = an
	U = u + 16
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16954441, U)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		g = E
		h = U
		i = F
		j = O
		k = s
		l = aS
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	cn = *(*int32)(unsafe.Add(a, _consts[34]))
	V = cn
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16971891, u)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		g = V
		h = ap
		i = aq
		j = ar
		k = s
		l = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	W = cs & 31
	ct = base.B2i32(W == 8)
	if W == 8 {
		goto aR
	}
	aW = H
aS:
	if W == 8 {
		goto aT
	}
	aX = 2
aU:
	aY = W
	aZ = aX
	a0 = aW
	goto F
aR:
	aW = 2
	goto aS
aT:
	aX = H
	goto aU
G:
	X = w
	goto H
I:
	if X != 0 {
		I = X
		J = p
		K = d
		L = s
		goto d
	}
	a1 = r & 3
	if a1 != 0 {
		I = a1
		J = p
		K = d
		L = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = base.B2i32(a2&31 != 12)
	if a2&31 != 12 {
		I = cw
		J = p
		K = d
		L = s
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = a3 & -2
	as = a4
	Y = a3
	q = a4
	goto J
K:
	Z = as
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 17924980 {
		a5 = Z
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if at != 0 {
		Z = at
		goto aV
	}
	au = at
	goto L
M:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17924980)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = au
		h = Y
		i = c
		j = d
		k = q
		l = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a6 = r + 20
	a7 = Y & 1
	if a7 == 0 {
		goto aW
	}
	av = a6
	a9 = a7
aX:
	*(*int32)(unsafe.Add(a, uint32(av)+368)) = 2
	e = av
	aw = a9
	goto R
aW:
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = base.B2i32(aa == 0)
	if aa == 0 {
		bf = aa
		bg = a8
		bh = d
		bi = q
		goto at
	}
	av = aa
	a9 = a8
	goto aX
S:
	m.StepsLeft = b - 1
	Fn1433(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = e
		h = aw
		i = c
		j = d
		k = q
		l = 4
		goto a
	}
	goto T
U:
	ab = aw
	goto V
W:
	if ab != 0 {
		bd = ab
		be = d
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = cG
	goto X
Y:
	m.StepsLeft = b - 1
	cI = Fn4760(m, c, ac)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = e
		h = ac
		i = c
		j = d
		k = q
		l = 5
		goto a
	}
	z = cI
	goto Z
aa:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	cM = cL&254 | base.B2i32(z&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = cN
	goto ab
ac:
	m.StepsLeft = b - 1
	cP = Fn4760(m, c, ad)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = e
		h = ad
		i = c
		j = z
		k = q
		l = 6
		goto a
	}
	ax = cP
	goto ad
ae:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if ax&-3 != 0 {
		goto aY
	}
	ba = 0
aZ:
	cT = cS&253 | ba
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, _consts[37]))
	ae = cU
	goto af
aY:
	ba = 2
	goto aZ
ag:
	m.StepsLeft = b - 1
	cW = Fn4760(m, c, ae)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = e
		h = ae
		i = c
		j = z
		k = q
		l = 7
		goto a
	}
	ay = cW
	goto ah
ai:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if ay&-3 != 0 {
		goto a0
	}
	bb = 0
a1:
	c0 = cZ&251 | bb
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, _consts[38]))
	af = c1
	goto aj
a0:
	bb = 4
	goto a1
ak:
	m.StepsLeft = b - 1
	c3 = Fn4760(m, c, af)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = e
		h = af
		i = c
		j = z
		k = q
		l = 8
		goto a
	}
	az = c3
	goto al
am:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if az&-3 != 0 {
		goto a2
	}
	bc = 0
a3:
	c7 = c6&247 | bc
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(c7)
	goto an
a2:
	bc = 8
	goto a3
ap:
	m.G0 = u + 32
	m.StepsLeft = b
	return r
aq:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16828775)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = I
		h = J
		i = c
		j = K
		k = L
		l = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dd = *(*int32)(unsafe.Add(a, _consts[34]))
	aA = dd
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3993(m, aA, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aA
		h = bg
		i = c
		j = bh
		k = bi
		l = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, c, d int32
	var A, al, Y, B, C, aT, aU, aV, aW, aX, aY, aZ, g, a0, a1, D int32
	var a2, am, a3, E, Z, a4, an, a5, a6, w, a7, aa, ab, ac, ao, ap int32
	var aq, ar, as, at, x, q, r, a8, a9, F, ba, bb, G, bc, bd, H int32
	var be, bf, au, bg, s, bh, bi, bj, I, bk, bl, bm, h, bn, bo, bp int32
	var J, bq, br, bs, ad, bt, bu, bv, ae, bw, bx, by, af, bz, av, bA int32
	var aw, ag, bB, bC, K, bD, bE, bF, t, bG, bH, ax, bI, ay, az, bJ int32
	var bK, aA, bL, bM, bN, L, N, O, P, bO, bP, bQ, Q, bR, R, aB int32
	var S, T, bS, bT, bU, aC, bV, u, bW, bX, bY, aD, U, bZ, b0, aE int32
	var e, b1, b2, b3, j, k, l, n, o, b4, b5, b6, b7, b8, b9, i int32
	var ca, cb, cc int32
	var cd, ah, V, y, ai, aF, z, aG, W, X, aj, ak, p int64
	_, _ = bu, bx
	v = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	c = l0
	d = l1
	A = l2
	al = v
	Y = v
	B = v
	C = v
	ah = 0
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	g = v
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	D = al
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	E = D
	Z = Y
	V = ah
l:
	a4 = m.G1
	an = 0
	if base.B2i32(a4 == an)|base.B2i32(g == an) != 0 {
		goto m
	}
	w = E
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	aq = Z
	ar = B
	as = C
p:
	at = w
	x = aq
	q = ar
	r = as
	y = V
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	F = at
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	G = F
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	H = G
w:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	s = H
y:
	bh = m.G1
	if bh == 0 {
		goto z
	}
	I = x
	X = y
A:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	h = I
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	J = s
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	ad = J
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	aw = ad
	ag = h
	aj = X
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	K = aw
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	t = ag
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	ay = K
	az = t
	ak = aj
O:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
	L = ay
	N = az
	O = q
	P = r
Q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	Q = L
S:
	bR = m.G1
	if bR == 0 {
		goto T
	}
	S = Q
	T = N
U:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	aC = T
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	u = S
Y:
	bW = m.G1
	if bW == 0 {
		goto Z
	}
	U = u
c:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	aE = U
ab:
	e = aE
a:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cd = *(*int64)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aM
	d = aS
	A = aN
	al = aO
	Y = aP
	B = aQ
	C = aR
	ah = cd
	goto f
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = o
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = n
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 36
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
	g = aZ
	goto h
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = base.B2i32(d < a1)
	goto j
k:
	if D != 0 {
		at = D
		x = Y
		q = B
		r = C
		y = ah
		goto q
	}
	am = d<<2 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	E = a3
	Z = am
	V = base.I64_extend_i32_u(am)
	goto l
m:
	m.StepsLeft = b - 1
	a5 = Fn1672(m, E, V)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = E
		k = Z
		l = B
		n = C
		p = V
		o = 0
		goto b
	}
	w = a5
	goto n
o:
	if w == 0 {
		goto ad
	}
	aa = d + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = (aa - ab) << 2
	if ac != 0 {
		goto ae
	}
	ap = ab
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	aq = aa
	ar = ap
	as = ac
	goto p
ad:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	m.StepsLeft = b
	return 7
ae:
	ao = ab<<2 + w
	base.MemoryFill(m, ao, int32(0), ac)
	ap = ao
	goto af
r:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	F = base.B2i32(a9 != 2)
	goto s
t:
	if F != 0 {
		ay = F
		az = x
		ak = y
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, _consts[39]))
	G = base.B2i32(bb == 0)
	goto u
v:
	if G != 0 {
		aw = G
		ag = x
		aj = y
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, _consts[40]))
	H = bd
	goto w
x:
	m.StepsLeft = b - 1
	bf = m.T0[H].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	b = m.StepsLeft
	au = 1
	bg = m.G1
	if bg == au {
		j = H
		k = x
		l = q
		n = r
		p = y
		o = au
		goto b
	}
	s = bf
	goto y
z:
	bi = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(bi) <= 32767 {
		goto ag
	}
ah:
	ai = *(*int64)(unsafe.Add(a, _consts[42]))
	if ai <= 0 {
		W = ai
		goto d
	}
	aF = base.I64_extend_i32_s(s)
	z = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if ai-aF <= z {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	W = z
d:
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	I = bj
	X = W
	goto A
ag:
	*(*int32)(unsafe.Add(a, _consts[41])) = 32768
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
	aG = *(*int64)(unsafe.Add(a, _consts[46]))
	if aG == 0 {
		W = z
		goto d
	}
	if z < aG-aF {
		W = z
		goto d
	}
	U = s
	goto c
B:
	m.StepsLeft = b - 1
	bl = m.T0[I].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		j = s
		k = I
		l = q
		n = r
		p = X
		o = 2
		goto b
	}
	h = bl
	goto C
D:
	bo = base.B2i32(h == 0)
	if h == 0 {
		U = bo
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[47]))
	J = bp
	goto E
F:
	m.StepsLeft = b - 1
	br = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = J
		k = h
		l = q
		n = r
		p = X
		o = 3
		goto b
	}
	ad = br
	goto G
H:
	bu = 18699368
	bv = *(*int32)(unsafe.Add(a, _consts[43]))
	ae = bv + ad
	*(*int32)(unsafe.Add(a, _consts[43])) = ae
	bw = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(bw) < uint32(ae) {
		goto aj
	}
ak:
	bx = 18699404
	by = *(*int32)(unsafe.Add(a, _consts[49]))
	af = by + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = af
	bz = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(bz) < uint32(af) {
		goto al
	}
am:
	av = 0
	base.MemoryFill(m, h, av, int32(32768))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bA+d<<2))) = h
	e = av
	goto a
aj:
	*(*int32)(unsafe.Add(a, _consts[48])) = ae
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[50])) = af
	goto am
J:
	bC = *(*int32)(unsafe.Add(a, _consts[45]))
	K = bC
	goto K
L:
	m.StepsLeft = b - 1
	bE = m.T0[K].(func(*base.Module, int32) int32)(m, 32768)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = K
		k = ag
		l = q
		n = r
		p = aj
		o = 4
		goto b
	}
	t = bE
	goto M
N:
	bH = base.B2i32(t == 0)
	if t == 0 {
		U = bH
		goto c
	}
	ax = 0
	base.MemoryFill(m, t, ax, int32(32768))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bI+d<<2))) = t
	e = ax
	goto a
P:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+52))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	L = aA
	N = bN
	O = bK + d<<2
	P = bM
	goto Q
R:
	m.StepsLeft = b - 1
	bP = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, d, 32768, N, O)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = L
		k = N
		l = O
		n = P
		p = ak
		o = 5
		goto b
	}
	Q = bP
	goto S
T:
	if Q != 0 {
		u = Q
		goto Y
	}
	R = 0
	if d == R {
		e = R
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[51]))
	if aB == 0 {
		e = R
		goto a
	}
	S = R
	T = aB
	goto U
V:
	m.StepsLeft = b - 1
	bT = m.T0[T].(func(*base.Module, int32) int32)(m, 600)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = S
		k = T
		l = O
		n = P
		p = ak
		o = 6
		goto b
	}
	aC = bT
	goto W
X:
	if aC == 0 {
		e = S
		goto a
	}
	e = 7
	goto a
Z:
	if u&255 != 8 {
		e = u
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	bY = bX | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(bY)
	if u != 8 {
		goto an
	}
	aD = 0
ao:
	e = aD
	goto a
an:
	aD = u
	goto ao
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b0+d<<2))) = 0
	aE = 7
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	m.StepsLeft = b
	return e
}
func Fn2045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var T, a3, a4, a5, a6, a7, o, a8, a9, ba, bb, b, U, g, ao, bc int32
	var bd, be, bf, bg, bh, bi, k, bj, ap, c, aq, bk, l, bl, H, bm int32
	var ar, bn, as, bo, bp, I, bq, br, bs, V, bt, W, bu, bv, bw, bx int32
	var by, X, bz, bA, bB, e, Y, at, bC, bD, bE, bF, bG, bH, bI, au int32
	var bJ, bK, bL, av, aw, J, y, ax, ay, bM, az, bN, bO, Z, bP, bQ int32
	var bR, bS, bT, aA, aa, bU, aB, aC, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var ab, b3, b4, b5, aD, b6, b7, aE, b8, b9, ca, aF, z, cb, cc, cd int32
	var ce, cf, h, cg, aG, ch, K, ci, aH, aI, ac, ad, cj, ck, cl, cm int32
	var aJ, L, p, cn, co, aK, A, cp, aL, ae, cq, cr, cs, aM, aN, ct int32
	var N, B, cu, aO, aP, af, cv, cw, cx, O, cy, cz, aQ, ag, i, cA int32
	var cB, ah, cC, aR, ai, aj, cD, cE, C, cF, cG, P, cH, cI, cJ, aS int32
	var cK, cL, ak, cM, cN, cO, aT, D, cP, aU, cQ, Q, cR, cS, cT, aV int32
	var al, cU, cV, cW, f, cX, aW, aX, cY, q, r, s, cZ, c0, c1, c2 int32
	var c3, c4, t, c5, c6, c7 int32
	var c8, j, c9, u, am, da, aY, db, n, aZ, R, E, a0, a1, v int64
	var dc, w, F, an, dd, de, a2, G, S, x float64
	_ = ce
	T = 0
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	b = l0
	U = l1
	g = l2
	ao = T
	j = 0
	w = float64(0)
m:
	bc = m.G1
	if bc == 2 {
		goto n
	}
	k = T
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	c = ao
	aq = T
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	l = U
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	H = l
u:
	bm = m.G1
	if H != 0 {
		goto v
	}
	ar = 1
w:
	if ar != 0 {
		goto x
	}
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	V = H
A:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
C:
	b7 = m.G1
	if b7 == 0 {
		f = c
		goto a
	}
	aE = V
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	aG = aE
F:
	ch = m.G1
	if ch != 0 {
		goto G
	}
	K = base.B2i32(c&8 == 0)
H:
	ci = m.G1
	if ci == 0 {
		goto I
	}
	ad = K
J:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
	a2 = w
L:
	cl = m.G1
	if cl == 0 {
		goto M
	}
	aJ = c
N:
	L = ad
	p = aJ
	R = j
	G = a2
d:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aK = L
	A = p
	E = R
	S = G
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
	ae = aK
R:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
	N = ae
	B = A
V:
	cu = m.G1
	if cu == 0 {
		goto W
	}
	af = N
X:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 4) != 0 {
		goto Y
	}
	O = B
Z:
	cy = m.G1
	if cy == 0 {
		goto aa
	}
	aQ = O
ab:
	ag = af
	i = aQ
e:
	cA = m.G1
	if cA == 0 {
		goto ac
	}
	ah = ag
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	ai = ah
	aj = i
af:
	cD = m.G1
	if cD == 0 {
		goto ag
	}
	C = aj
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	P = ai
aj:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 5) != 0 {
		goto ak
	}
	aS = P
al:
	cK = m.G1
	if cK != 0 {
		goto am
	}
	a0 = base.I64_extend_i32_s(aS)
an:
	a1 = a0
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	aT = C
aq:
	D = aT
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
	aU = D
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	aV = aU
av:
	al = aV
f:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
ax:
	f = al
a:
	cX = m.G1
	if cX != 0 {
		goto ay
	}
	aW = 0
az:
	aX = aW
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 32
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c8 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	dc = *(*float64)(unsafe.Add(a, uint32(o)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = a8
	U = bb
	g = a9
	ao = ba
	j = c8
	w = dc
	goto m
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = x
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 32
	m.StepsLeft = d
	return 0
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	k = bi
	goto o
p:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	c = ap
	aq = ap & 1
	goto q
r:
	if aq != 0 {
		f = c
		goto a
	}
	l = U - 65
	goto s
t:
	switch l {
	case 0:
	default:
		aK = l
		A = c
		E = j
		S = w
		goto P
	case 2:
		V = l
		goto A
	case 3:
		aE = l
		goto D
	case 4:
		aG = l
		goto F
	}
	H = c & 16
	goto u
v:
	ar = bm
	goto w
x:
	bn = m.G1
	as = 0
	if base.B2i32(bn == as)|base.B2i32(k == as) != 0 {
		goto aC
	}
aD:
	bp = m.G1
	if bp == 0 {
		goto aE
	}
	goto y
aC:
	m.StepsLeft = d - 1
	Fn2044(m, b, 66, g)
	a = m.M
	d = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = H
		r = c
		v = j
		x = w
		s = 0
		goto b
	}
	goto aD
aE:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if I&2 == 0 {
		f = I
		goto a
	}
	bq = I&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bq)
	f = I
	goto a
z:
	bs = c & 62032
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bs)
	f = c
	goto a
B:
	W = 0
	bu = m.G1
	if bu == 2 {
		goto aF
	}
	e = b
	Y = W
	at = W
aG:
	bC = m.G1
	if bC == 2 {
		goto aH
	}
	au = W
aI:
	bJ = m.G1
	bK = m.G1
	if bK != 0 {
		goto aJ
	}
	bL = m.G0
	av = bL - 16
	m.G0 = av
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	J = aw
	y = av
	ax = aw & 45
aK:
	if ax != 0 {
		goto aL
	}
	ay = 1
aM:
	if ay != 0 {
		goto aN
	}
	aC = J
aO:
	bV = m.G1
	if bV == 0 {
		goto aP
	}
g:
	aD = 1
	b6 = m.G1
	if b6 == aD {
		q = V
		r = c
		v = j
		x = w
		s = aD
		goto b
	}
	goto C
aF:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(X)))
	bA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e = bz
	Y = bA
	at = bB
	goto aG
aQ:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	goto g
aH:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = bI
	goto aI
aJ:
	J = Y
	y = at
	ax = Y
	goto aK
aL:
	ay = bJ
	goto aM
aN:
	bM = m.G1
	az = 0
	if base.B2i32(bM == az)|base.B2i32(au == az) != 0 {
		goto aR
	}
	Z = J
aS:
	bP = m.G1
	if bP != 0 {
		goto aT
	}
	if Z&2 != 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = d - 1
	bT = Fn1838(m, bQ, y+8, bR, bS)
	a = m.M
	d = m.StepsLeft
	if 1 < bT {
		goto h
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	am = c9
i:
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	aa = 4
j:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	aB = bU&-3520 | aa
aU:
	aC = aB
	goto aO
aR:
	m.StepsLeft = d - 1
	bN = Fn1837(m, e, e)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto aQ
	}
	Z = bN
	goto aS
aT:
	aB = Z
	goto aU
h:
	F = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(F, float64(-9.223372036854775e+18)) != 0 {
		u = int64(-9223372036854775807 - 1)
		goto k
	}
	if base.F64_gt(F, float64(9.223372036854775e+18)) != 0 {
		u = 9223372036854775807
		goto k
	}
	u = base.I64_trunc_sat_f64_s(F)
k:
	if base.F64_eq(F, float64(0)) != 0 {
		am = u
		goto i
	}
	aA = 8
	if uint64(u-2251799813685248) < 18442240474082181120 {
		aa = aA
		goto j
	}
	if base.I64_reinterpret_f64(F) != base.I64_reinterpret_f64(base.F64_convert_i64_s(u)) {
		aa = aA
		goto j
	}
	am = u
	goto i
aP:
	bW = aC & 64493
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bW)
	m.G0 = y + 16
	goto g
E:
	if c&36 != 0 {
		goto aV
	}
	if c&8 != 0 {
		goto aW
	}
	aY = 0
	if c&18 == 0 {
		h = c
		n = aY
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b9 == 0 {
		h = c
		n = aY
		goto c
	}
	ca = m.G0
	aF = 16
	z = ca - aF
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	m.StepsLeft = d - 1
	ce = Fn1838(m, cb, z+8, cc, cd)
	a = m.M
	d = m.StepsLeft
	db = *(*int64)(unsafe.Add(a, uint32(z)+8))
	m.G0 = z + aF
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	h = cf
	n = db
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	cg = h&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cg)
	f = h
	goto a
aV:
	da = *(*int64)(unsafe.Add(a, uint32(b)))
	h = c
	n = da
	goto c
aW:
	an = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(an, float64(-9.223372036854775e+18)) != 0 {
		goto aX
	}
	if base.F64_gt(an, float64(9.223372036854775e+18)) != 0 {
		goto aY
	}
	h = c
	n = base.I64_trunc_sat_f64_s(an)
	goto c
aX:
	h = c
	n = int64(-9223372036854775807 - 1)
	goto c
aY:
	h = c
	n = 9223372036854775807
	goto c
G:
	K = aG
	goto H
I:
	if K == 0 {
		goto aZ
	}
	aH = 0
	aI = base.B2i32(c&36 == aH)
	if aI == aH {
		goto a0
	}
	ac = c & 18
	if ac == 0 {
		goto a1
	}
	ad = ac
	goto J
aZ:
	dd = *(*float64)(unsafe.Add(a, uint32(b)))
	L = K
	p = c
	R = j
	G = dd
	goto d
a0:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	L = aI
	p = c
	R = aZ
	G = base.F64_convert_i64_s(aZ)
	goto d
a1:
	L = ac
	p = c
	R = j
	G = float64(0)
	goto d
K:
	m.StepsLeft = d - 1
	de = Fn1676(m, b)
	a = m.M
	d = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		q = ad
		r = c
		v = j
		x = w
		s = 2
		goto b
	}
	a2 = de
	goto L
M:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aJ = cm
	goto N
O:
	*(*float64)(unsafe.Add(a, uint32(b))) = G
	co = p&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(co)
	f = p
	goto a
Q:
	aL = A | int32(uint32(A)>>3)&2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aL)
	ae = aL
	goto R
S:
	m.StepsLeft = d - 1
	Fn2044(m, b, 66, g)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		q = ae
		r = A
		v = E
		x = S
		s = 3
		goto b
	}
	goto T
U:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aN = aM & -1085
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aN)
	if g != 1 {
		goto a2
	}
a3:
	N = aM & 2
	B = aN
	goto V
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct & -2
	goto a3
W:
	if N == 0 {
		goto a4
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aP = base.B2i32(g == aO)
	if g == aO {
		ag = aP
		i = B
		goto e
	}
	af = aP
	goto X
a4:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(g)
	ag = N
	i = B
	goto e
Y:
	m.StepsLeft = d - 1
	cw = Fn1803(m, b, g)
	a = m.M
	d = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		q = af
		r = B
		v = E
		x = S
		s = 4
		goto b
	}
	O = cw
	goto Z
aa:
	if O != 0 {
		aX = O
		goto aA
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aQ = cz
	goto ab
ac:
	if i&25090 != 2 {
		f = i
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if cB != 1 {
		f = i
		goto a
	}
	ah = base.B2i32(i&4096 == 0)
	goto ad
ae:
	if ah != 0 {
		aU = i
		goto at
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = base.B2i32(aR != 1147)
	aj = aR
	goto af
ag:
	if ai != 0 {
		D = aj
		goto ar
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = cE
	goto ah
ai:
	if C == 0 {
		a1 = 0
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, _consts[47]))
	P = cG
	goto aj
ak:
	m.StepsLeft = d - 1
	cI = m.T0[P].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	d = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = P
		r = C
		v = E
		x = S
		s = 5
		goto b
	}
	aS = cI
	goto al
am:
	a0 = E
	goto an
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint64(base.I64_extend_i32_s(ak+1)) <= uint64(a1)) {
		cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
		aT = cO
		goto aq
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+cM))) = uint8(cN)
	al = ak
	goto f
as:
	if D == 1148 {
		al = D
		goto f
	}
	f = D
	goto a
au:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cR <= Q {
		f = Q
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+cS))) = uint8(cT)
	aV = Q
	goto av
aw:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	cW = cV | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cW)
	goto ax
ay:
	aW = f
	goto az
aB:
	m.StepsLeft = d
	return aX
}
func Fn2070(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, c, ai int32
	var aj, ak, al, am, an, br, bs, bt, bu, bv, bw, bx, g, by, ao, ap int32
	var aq, h, l, i, ar, as, R, bz, at, G, n, bA, u, bB, au, bC int32
	var av, bD, bE, H, bF, bG, aw, ax, S, bH, ay, az, v, aA, bI, aB int32
	var aC, T, U, bJ, aD, bK, o, w, x, bL, aE, bM, bN, aF, bO, I int32
	var bP, aG, bQ, V, bR, W, aH, X, bS, J, bT, bU, bV, y, aI, bW int32
	var bX, bY, z, A, bZ, aJ, b0, aK, aL, aM, aN, b1, Y, b2, aO, aP int32
	var aQ, b3, b4, aR, b5, b6, aS, b7, j, K, L, b8, B, b9, ca, aT int32
	var cb, cc, cd, ce, aU, aV, C, Z, cf, aW, aX, aY, aa, aZ, cg, ch int32
	var N, a0, a1, ci, a2, cj, ck, a3, D, ab, ac, cl, cm, a4, cn, a5 int32
	var a6, co, cp, cq, a7, a8, a9, O, ad, ae, cr, cs, ct, P, cu, ba int32
	var bb, bc, cv, E, cw, cx, cy, af, cz, bd, Q, ag, cA, cB, cC, F int32
	var cD, cE, ah, cF, cG, cH, be, d, cI, p, q, r, s, t, cJ, cK int32
	var cL, cM, cN, cO, k, cP, cQ, cR int32
	e = 0
	bf = m.G1
	if bf == 2 {
		goto e
	}
	c = l0
	ai = e
	aj = e
	ak = e
	al = e
	am = e
	an = e
f:
	br = m.G1
	if br == 2 {
		goto g
	}
	g = e
h:
	by = m.G1
	if by == 0 {
		goto i
	}
	aq = ai
	h = al
	l = am
	i = an
j:
	ar = aq
	as = aj
	R = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto l
	}
	G = ar
	n = as
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	u = G
o:
	bB = m.G1
	if u != 0 {
		goto p
	}
	au = 1
q:
	if au != 0 {
		goto r
	}
	ax = u
	S = n
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	aB = ax
	aC = S
u:
	T = aB
	U = aC
c:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	o = T
	w = U
	x = R
w:
	bL = m.G1
	if x != 0 {
		goto x
	}
	aE = 1
y:
	if aE == 0 {
		V = w
		goto d
	}
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	I = w
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	V = I
d:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	aH = V
D:
	X = aH
E:
	bS = m.G1
	if bS == 0 {
		goto F
	}
	J = o
G:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
I:
	bV = m.G1
	if bV == 0 {
		d = J
		goto a
	}
	y = J
	aI = X
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
	z = aI
	A = x
L:
	bZ = m.G1
	if A != 0 {
		goto M
	}
	aJ = 1
N:
	if aJ != 0 {
		goto O
	}
	D = y
	ab = z
	ac = A
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	O = D
	ad = ab
	ae = i
R:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	P = O
T:
	cu = m.G1
	if P != 0 {
		goto U
	}
	ba = 1
V:
	if ba == 0 {
		d = P
		goto a
	}
	bb = P
	bc = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto X
	}
	Q = bb
	ag = bc
Y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	F = Q
aa:
	cD = m.G1
	if cD|F == 0 {
		bb = F
		bc = ag
		goto W
	}
	cE = m.G1
	if cE == 0 {
		d = F
		goto a
	}
	ah = F
ab:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	be = ah
ad:
	d = be
a:
	cI = m.G1
	if cI == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bk
	ai = bq
	aj = bl
	ak = bm
	al = bn
	am = bo
	an = bp
	goto f
b:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = t
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = s
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto h
i:
	ao = m.G0
	ap = ao - 16
	m.G0 = ap
	aq = ao
	h = ap
	l = c + 70
	i = c + 120
	goto j
l:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = base.B2i32(at == 0)
	n = at
	goto m
n:
	if G != 0 {
		T = G
		U = n
		goto c
	}
	u = base.B2i32(uint32(n) < 3)
	goto o
p:
	au = bB
	goto q
r:
	bC = m.G1
	av = 0
	if base.B2i32(bC == av)|base.B2i32(g == av) != 0 {
		goto af
	}
	H = u
ag:
	bF = m.G1
	if bF != 0 {
		goto ah
	}
	if H != 0 {
		d = H
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aw = bG
ai:
	ax = H
	S = aw
	goto s
af:
	m.StepsLeft = b - 1
	bD = Fn1870(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		p = u
		q = n
		r = R
		s = i
		t = 0
		goto b
	}
	H = bD
	goto ag
ah:
	aw = n
	goto ai
t:
	ay = 101
	az = S&255 - 1
	switch az {
	case 0:
		d = ay
		goto a
	case 1:
	default:
		T = ay
		U = az
		goto c
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = base.B2i32(aA < v)
	if aA < v {
		d = v
		goto a
	}
	aB = v
	aC = bI
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, _consts[51]))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	o = bK
	w = aD
	x = base.B2i32(aD == 0)
	goto w
x:
	aE = bL
	goto y
z:
	m.StepsLeft = b - 1
	bN = m.T0[w].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bO = m.G1
	if bO == aF {
		p = o
		q = w
		r = x
		s = i
		t = aF
		goto b
	}
	I = bN
	goto A
B:
	aG = base.B2i32(I == 0)
	if I == 0 {
		V = aG
		goto d
	}
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bQ)
	X = aG
	goto E
C:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W != 0 {
		y = o
		aI = W
		goto J
	}
	aH = W
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 80619
	*(*int32)(unsafe.Add(a, uint32(h))) = 16838181
	J = 11
	goto G
H:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, h)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		p = J
		q = X
		r = x
		s = i
		t = 2
		goto b
	}
	goto I
K:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	z = bY
	A = base.B2i32(bX == 0)
	goto L
M:
	aJ = bZ
	goto N
O:
	b0 = m.G1
	if z != 0 {
		goto aj
	}
	aK = 1
ak:
	if aK != 0 {
		goto al
	}
	aY = y
	aa = z
	aZ = A
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	D = aY
	ab = aa
	ac = aZ
	goto P
aj:
	aK = b0
	goto ak
al:
	aL = y
	aM = z
	aN = A
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto ap
	}
	j = aL
	K = aM
	L = aN
aq:
	b8 = m.G1
	if b8|L == 0 {
		goto ar
	}
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto as
	}
at:
	cd = m.G1
	if cd == 0 {
		goto au
	}
	aU = K
av:
	aV = j
	C = aU
	Z = L
aw:
	cf = m.G1
	if cf == 0 {
		goto ax
	}
	aX = aV
ay:
	aY = aX
	aa = C
	aZ = Z
	goto am
ap:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if Y != 0 {
		aO = 0
		*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(aO)
		aP = 1
		aQ = Y - aP
		*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aQ)
		b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		b4 = b3 & 249
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b4)
		aR = int32(*(*uint16)(unsafe.Add(a, uint32(l+base.I32_extend8_s(Y)<<(uint(aP)%32)))))
		*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(aR)
		b5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
		b6 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_extend8_s(aQ)<<2)))
		*(*int32)(unsafe.Add(a, uint32(c)+116)) = b6
		aS = *(*int32)(unsafe.Add(a, uint32(b5)+72))
		b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+28)))
		j = aS
		K = aR
		L = base.B2i32(b7&32 == aO)
		goto aq
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b2)
	d = 101
	goto a
ar:
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+144))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+128))
	aT = ca - 1
	*(*int32)(unsafe.Add(a, uint32(B)+128)) = aT
	aV = aT
	C = K
	Z = B
	goto aw
as:
	m.StepsLeft = b - 1
	Fn1719(m, j)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = j
		q = K
		r = L
		s = i
		t = 3
		goto b
	}
	goto at
au:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aU = ce
	goto av
ax:
	aW = base.B2i32(C&65535 == 0)
	if C&65535 == 0 {
		aL = aW
		aM = C
		aN = Z
		goto ao
	}
	aX = aW
	goto ay
an:
	ch = aa - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(ch)
	N = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	ci = base.B2i32(a1 == N)
	if a1 == N {
		d = N
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if a2 != 0 {
		d = N
		goto a
	}
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a3 = ck & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(a3)
	ar = a3
	as = a2
	R = ci
	goto k
Q:
	cm = *(*int32)(unsafe.Add(a, uint32(D)+64))
	a4 = cm + ab<<1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = 8
	a6 = cn << (uint(a5) % 32)
	co = *(*int32)(unsafe.Add(a, uint32(D)+56))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(D)+26)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(co+cp&(a6|cq))))
	a8 = 16711935
	a9 = base.I32_rotr(a7&a8, a5)
	O = a9 | base.I32_rotr(a7, int32(24))&a8
	ad = a9
	ae = a6
	goto R
S:
	m.StepsLeft = b - 1
	cs = Fn2088(m, c, O)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		p = O
		q = ad
		r = ac
		s = ae
		t = 4
		goto b
	}
	P = cs
	goto T
U:
	ba = cu
	goto V
X:
	E = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cw != 0 {
		ah = E
		goto ab
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)+56))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	af = *(*int32)(unsafe.Add(a, uint32(cx+cy)+8))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(E)+24)))
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(cz)
	bd = 16711935
	Q = base.I32_rotr(af, int32(24))&bd | base.I32_rotr(af&bd, int32(8))
	ag = af
	goto Y
Z:
	m.StepsLeft = b - 1
	cB = Fn2088(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = Q
		q = ag
		r = ac
		s = ae
		t = 5
		goto b
	}
	F = cB
	goto aa
ac:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+24)))
	cH = cG - 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cH)
	be = 0
	goto ad
ae:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
}
func Fn2293(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = Fn1684(m, d, aj)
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
	bc = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[52]))))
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
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[53]))))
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[54]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+c))))
	if aa == y {
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[53]))))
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
	Fn1663(m, d, c)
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
	bv = *(*int32)(unsafe.Add(a, _consts[39]))
	F = base.B2i32(bv == 0)
	goto A
B:
	if F != 0 {
		aK = F
		aL = t
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, _consts[47]))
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
	bC = 18699368
	bD = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bD - ah
	bE = 18699404
	bF = *(*int32)(unsafe.Add(a, _consts[49]))
	aI = bF - 1
	*(*int32)(unsafe.Add(a, _consts[49])) = aI
	aJ = aI
	goto G
I:
	bH = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bq, br, bs, bt, bu, e, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, E, f, aw, ax, s, aj, ay, ak, aQ, aR, aS, aT, bH int32
	var bI, bJ, bK, bL, bM, bN, F, bO, bP, aU, bQ, al, v, g, w, bR int32
	var c, bS, aV, i, az, bT, aW, x, bU, t, K, aX, bV, bW, aA, aY int32
	var bX, y, z, A, am, an, ao, bY, aZ, bZ, b0, aB, b1, l, G, H int32
	var B, b2, b3, a0, b4, I, b5, a1, b6, ap, X, b7, a2, b8, a3, b9 int32
	var ca, aC, cb, aq, cc, a4, cd, Y, a5, a6, Z, a7, aD, ce, cf, ar int32
	var cg, ch, ci, aE, cj, a8, L, aF, a9, ba, aG, ck, cl, cm, bb, aH int32
	var as, cn, bc, bd, aa, be, aI, n, co, bf, bg, ab, o, d, cp, cq int32
	var bh, J, cr, u, ac, C, N, cs, ct, ad, ae, af, bi, cu, at, au int32
	var O, av, ag, cv, bj, cw, bk, cx, cy, aJ, cz, ah, cA, bl, ai, aK int32
	var aL, aM, aN, aO, cB, j, k, p, q, r, cC, cD, aP, cE, cF, cG int32
	var bm, bn, bo, bp, cH, P, Q, R, S, T, U, V, W, cI, cJ, cK int32
	var cL, cM, cN, h, cO, cP, cQ int32
	D = 0
	bq = m.G1
	if bq == 2 {
		goto f
	}
	E = l0
	f = l1
	aw = l2
	ax = l3
	s = l4
	aj = l5
	ay = D
	ak = D
	aQ = D
	aR = D
	aS = D
	aT = D
g:
	bH = m.G1
	if bH == 2 {
		goto h
	}
	F = D
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	al = aQ
	v = aR
	g = aS
	w = aT
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	am = ay
	an = ak
	ao = al
m:
	bY = m.G1
	aZ = 0
	if base.B2i32(bY == aZ)|base.B2i32(F == aZ) != 0 {
		goto n
	}
	aB = s
o:
	b1 = m.G1
	if b1 == 0 {
		L = aB
		aF = am
		a9 = an
		ba = ao
		aG = w
		goto p
	}
	l = aB
	G = am
	H = an
	B = ao
d:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	I = G
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	ap = H
	X = B
t:
	b7 = m.G1
	if X != 0 {
		goto u
	}
	a2 = 1
v:
	if a2 != 0 {
		goto w
	}
	aq = ap
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	a5 = X
	a6 = w
z:
	Z = aq
	a7 = a5
	aD = a6
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	ar = a7
C:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(F == 3) != 0 {
		goto D
	}
	aE = l
E:
	cj = m.G1
	if Z != 0 {
		goto F
	}
	a8 = 1
G:
	if a8 == 0 {
		bn = aE
		bo = I
		bp = Z
		goto H
	}
	L = aE
	aF = I
	a9 = Z
	ba = ar
	aG = aD
p:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	aH = a9
	as = ba
J:
	cn = m.G1
	if as != 0 {
		goto K
	}
	bc = 1
L:
	if bc == 0 {
		j = aF
		k = aH
		p = as
		q = v
		r = aG
		goto a
	}
	bd = aF
	aa = aH
	be = as
	aI = v
	n = aG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto N
	}
	ab = bd
	o = be
	d = aI
O:
	cp = m.G1
	if cp == 0 {
		goto P
	}
	at = ab
	au = aa
	O = o
	av = d
	ag = n
Q:
	cv = m.G1
	if O != 0 {
		goto R
	}
	bj = 1
S:
	if bj != 0 {
		goto T
	}
	ah = au
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	aK = at
	aL = ah
	aM = O
	aN = av
	aO = ag
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	j = aK
	k = aL
	p = aM
	q = aN
	r = aO
a:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	aP = f
Z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(F == 5) != 0 {
		goto aa
	}
	bm = j
ab:
	bn = L
	bo = bm
	bp = k
H:
	cH = m.G1
	if cH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	E = bv
	f = bG
	aw = bw
	ax = bx
	s = by
	aj = bz
	ay = bA
	ak = bB
	aQ = bC
	aR = bD
	aS = bE
	aT = bF
	goto g
c:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = W
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = V
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 48
	m.StepsLeft = b
	return 0
h:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	F = bN
	goto i
j:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+6)))
	al = base.B2i32(bQ&64 == 0)
	v = f + 12
	g = bP
	w = aU
	goto k
l:
	if al != 0 {
		y = ay
		z = ak
		A = al
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aV = bS & 64
	if aV != 0 {
		y = aV
		z = ak
		A = c
		goto b
	}
	i = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 2 <= uint32(az-173) {
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i = bX
	goto ad
b:
	am = y
	an = z
	ao = A
	goto m
af:
	y = aY
	z = x
	A = c
	goto b
ae:
	if az == 176 {
		goto ag
	}
	aW = az
ah:
	x = aW & 255
	switch x - 154 {
	case 0, 1, 2:
		y = i
		z = x
		A = c
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		l = s
		G = i
		H = x
		B = c
		goto d
	case 14:
		goto ai
	default:
	}
	aY = base.B2i32(x != 118)
	if x != 118 {
		l = s
		G = aY
		H = x
		B = c
		goto d
	}
	goto af
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if bU&32 != 0 {
		l = s
		G = i
		H = x
		B = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if t == 0 {
		l = s
		G = i
		H = t
		B = c
		goto d
	}
	K = int32(*(*int16)(unsafe.Add(a, uint32(i)+32)))
	if K < 0 {
		y = K
		z = t
		A = c
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aX == 0 {
		y = K
		z = t
		A = c
		goto b
	}
	bV = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if bV <= K {
		y = K
		z = t
		A = c
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aX+K*12)+4)))
	aA = bW & 15
	if aA != 0 {
		y = aA
		z = t
		A = c
		goto b
	}
	l = s
	G = aA
	H = t
	B = c
	goto d
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aW = bT
	goto ah
n:
	m.StepsLeft = b - 1
	bZ = Fn2464(m, E, w, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		P = f
		Q = s
		R = am
		S = an
		T = ao
		U = v
		V = w
		W = 0
		goto c
	}
	aB = bZ
	goto o
q:
	m.StepsLeft = b - 1
	b3 = Fn2464(m, E, B, aj)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b4 = m.G1
	if b4 == a0 {
		P = f
		Q = l
		R = G
		S = H
		T = B
		U = v
		V = w
		W = a0
		goto c
	}
	I = b3
	goto r
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	ap = a1
	X = base.B2i32(a1 < b6)
	goto t
u:
	a2 = b7
	goto v
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 2) != 0 {
		goto aj
	}
	aC = ap
ak:
	cb = m.G1
	if cb == 0 {
		Z = aC
		a7 = X
		aD = w
		goto A
	}
	aq = aC
	goto x
aj:
	a3 = 0
	m.StepsLeft = b - 1
	b9 = Fn1858(m, g, 51, I, a3, a3)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		P = f
		Q = l
		R = I
		S = ap
		T = X
		U = v
		V = w
		W = 2
		goto c
	}
	aC = b9
	goto ak
y:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = aq + 1
	a4 = aq * 20
	cd = *(*int32)(unsafe.Add(a, uint32(g)+104))
	Y = a4 + cd
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(Y))) = 51
	a5 = a4
	a6 = Y
	goto z
B:
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = cf
	goto C
D:
	m.StepsLeft = b - 1
	ch = Fn2464(m, E, ar, l)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		P = f
		Q = l
		R = I
		S = Z
		T = ar
		U = v
		V = aD
		W = 3
		goto c
	}
	aE = ch
	goto E
F:
	a8 = cj
	goto G
I:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+6)))
	bb = 0
	aH = bb
	as = base.B2i32(cm&64 == bb)
	goto J
K:
	bc = cn
	goto L
N:
	bf = *(*int32)(unsafe.Add(a, uint32(aI)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ab = bg
	o = base.B2i32(uint32(bg-173) < 2)
	d = bf
	goto O
P:
	if o != 0 {
		aK = ab
		aL = aa
		aM = o
		aN = d
		aO = n
		goto W
	}
	if ab == 176 {
		goto al
	}
	bh = ab
am:
	J = bh & 255
	switch J - 154 {
	case 0, 1, 2:
		j = J
		k = aa
		p = o
		q = d
		r = n
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		ad = J
		ae = d
		af = n
		goto e
	case 14:
		goto an
	default:
	}
	if J != 118 {
		ad = J
		ae = d
		af = n
		goto e
	}
	j = J
	k = aa
	p = o
	q = d
	r = n
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+108))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+112))
	at = ad
	au = bi
	O = base.B2i32(bi < cu)
	av = ae
	ag = af
	goto Q
an:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if cr&32 != 0 {
		ad = J
		ae = d
		af = n
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if u == 0 {
		ad = u
		ae = d
		af = n
		goto e
	}
	ac = 0
	C = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if C < ac {
		j = u
		k = ac
		p = o
		q = C
		r = n
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	cs = int32(*(*int16)(unsafe.Add(a, uint32(u)+34)))
	if cs <= C {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(N+C*12)+4)))
	if ct&15 != 0 {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	ad = u
	ae = C
	af = N
	goto e
al:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bh = cq
	goto am
R:
	bj = cv
	goto S
T:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(F == 4) != 0 {
		goto ao
	}
	aJ = au
ap:
	cz = m.G1
	if cz == 0 {
		j = at
		k = aJ
		p = O
		q = av
		r = ag
		goto a
	}
	ah = aJ
	goto U
ao:
	bk = 0
	m.StepsLeft = b - 1
	cx = Fn1858(m, g, 51, L, bk, bk)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		P = f
		Q = L
		R = at
		S = au
		T = O
		U = av
		V = ag
		W = 4
		goto c
	}
	aJ = cx
	goto ap
V:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ah + 1
	bl = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ai = bl + ah*20
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ai))) = 51
	j = bl
	k = ah
	p = O
	q = ai
	r = ag
	goto a
X:
	bd = aK
	aa = aL
	be = aM
	aI = aN + 12
	n = aO
	goto M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = cD
	goto Z
aa:
	m.StepsLeft = b - 1
	cF = Fn2464(m, E, aP, aj)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		P = aP
		Q = L
		R = j
		S = k
		T = p
		U = q
		V = r
		W = 5
		goto c
	}
	bm = cF
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bn
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo
	m.StepsLeft = b
	return bp
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b2, b3, b4, b5, b6, p, b7, b8, b9, ca, cb, cc, cd, ce, c int32
	var j, d, aY, Y, aZ, I, k, cf, cg, ch, ci, cj, ck, cl, q, cm int32
	var cn, Z, g, co, cp, aa, cq, a0, a1, u, J, a2, cr, cs, ab, ct int32
	var cu, ac, cv, a3, a4, cw, cx, ad, cy, a5, a6, a7, cz, a8, ae, a9 int32
	var ba, bb, bc, af, K, i, cA, cB, ag, ah, cC, bd, cD, be, cE, e int32
	var cF, cG, cH, bf, av, cI, bg, L, h, ai, cJ, bh, cK, aw, cL, cM int32
	var ax, cN, aj, cO, bi, N, cP, bj, bk, bl, O, bm, cQ, cR, bn, bo int32
	var cS, ay, P, ak, cT, bp, bq, br, bs, bt, bu, az, al, cU, cV, cW int32
	var cX, cY, bv, bw, aA, am, an, cZ, bx, aB, c0, c1, c2, c3, c4, c5 int32
	var c6, by, bz, bA, aC, bB, bC, bD, bE, c7, c8, Q, l, r, G, v int32
	var R, S, c9, da, ao, db, bF, dc, dd, de, df, dg, aD, dh, di, dj int32
	var ap, T, aE, dk, dl, dm, dn, do, dp, dq, aF, dr, bG, ds, dt, n int32
	var du, dv, bH, dw, dx, dy, dz, bI, bJ, dA, dB, dC, dD, dE, dF, aG int32
	var dG, dH, dI, aH, dJ, aI, dK, bK, w, dL, aJ, dM, dN, aK, aL, dO int32
	var aM, dP, dQ, dR, dS, dT, U, dU, dV, dW, dX, o, f, V, bL, dY int32
	var dZ, d0, d1, d2, d3, d4, aq, d5, bM, d6, s, bN, d7, d8, d9, ea int32
	var eb, bO, ec, ed, H, ee, bP, ef, bQ, eg, eh, ei, ar, bR, ej, ek int32
	var el, aN, aO, em, bS, W, en, bT, aP, aQ, aR, aS, eo, ep, eq, er int32
	var es, et, X, eu, ev, ew, aT, ex, bU, bV, as, ey, aU, at, ez, aV int32
	var au, eA, eB, bW, bX, eC, bY, eD, eE, bZ, aW, x, y, z, A, B int32
	var C, D, E, eF, eG, eH, eI, eJ, eK, t, eL, eM, eN int32
	var b0, eO, b1, aX int64
	F = 0
	b2 = m.G1
	if b2 == 2 {
		goto k
	}
	c = l0
	j = l1
	d = l2
	aY = F
	Y = F
	aZ = F
	I = F
	k = F
l:
	cf = m.G1
	if cf == 2 {
		goto m
	}
	q = F
n:
	cm = m.G1
	if cm == 0 {
		goto o
	}
	Z = aY
	g = aZ
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	a0 = Z
	a1 = Y
r:
	u = a0
	J = a1
	a2 = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m.G1
	if cr == 0 {
		goto t
	}
	ab = a2
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	ac = ab
w:
	cv = m.G1
	a3 = 0
	if base.B2i32(cv == a3)|base.B2i32(q == a3) != 0 {
		goto x
	}
	ad = ac
y:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	a6 = ad
A:
	a7 = a6
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	ba = u
	bb = J
	bc = a7
D:
	af = ba
	K = bb
	i = bc
b:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	ag = af
	ah = K
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(q == 1) != 0 {
		goto G
	}
	e = ah
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	L = j
	h = ag
	ai = g
J:
	cJ = m.G1
	if L != 0 {
		goto K
	}
	bh = 1
L:
	if bh != 0 {
		goto M
	}
	aj = ai
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	bj = L
	bk = i
P:
	bl = bj
	O = aj
	bm = bk
Q:
	cQ = m.G1
	if cQ == 0 {
		goto R
	}
	ay = bl
	P = bm
	ak = k
S:
	cT = m.G1
	if cT == 0 {
		goto T
	}
	az = ay
	al = d
U:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(q == 3) != 0 {
		goto V
	}
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	bv = az
	bw = ak
Y:
	aA = bv
	am = al
	an = bw
Z:
	cZ = m.G1
	if cZ == 0 {
		goto aa
	}
	aB = aA
ab:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(q == 4) != 0 {
		goto ac
	}
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	bz = aB
	bA = am
	aC = h
	bB = e
	bC = O
	bD = P
	bE = an
af:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	Q = bz
	l = bA
	r = aC
	G = bB
	v = bC
	R = bD
	S = bE
c:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	ao = Q
ai:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 5) != 0 {
		goto aj
	}
	aI = v
ak:
	dK = m.G1
	if dK == 0 {
		bV = G
		as = aI
		goto al
	}
	bK = ao
	w = aI
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
	aK = bK
	aL = G
ao:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(q == 6) != 0 {
		goto ap
	}
	bU = w
aq:
	bV = aL
	as = bU
al:
	ey = m.G1
	if ey == 0 {
		goto ar
	}
	aU = bV
	at = as
as:
	ez = m.G1
	if ez == 0 {
		goto at
	}
au:
	au = at
av:
	eA = m.G1
	if eA == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 32
	b6 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = b7
	j = ce
	d = b8
	aY = b9
	Y = ca
	aZ = cb
	I = cc
	k = cd
	goto l
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = E
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = D
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
m:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	q = cl
	goto n
o:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Z = base.B2i32(0 <= d)
	g = cn
	goto p
q:
	if Z != 0 {
		af = Z
		K = Y
		i = I
		goto b
	}
	cp = base.B2i32(g == 0)
	if g == 0 {
		af = cp
		K = Y
		i = I
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = base.B2i32(aa <= 0)
	if aa <= 0 {
		af = cq
		K = aa
		i = I
		goto b
	}
	a0 = g + 20
	a1 = aa + 1
	goto r
t:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(u-3))))
	ab = base.B2i32(cs&8 == 0)
	goto u
v:
	if ab != 0 {
		a7 = ab
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u-12)))
	ac = cu
	goto w
x:
	a4 = 0
	m.StepsLeft = b - 1
	cw = Fn2472(m, a4, ac, j, -1)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		x = j
		y = d
		z = u
		A = J
		B = g
		C = ac
		D = k
		E = a4
		goto a
	}
	ad = cw
	goto y
z:
	a5 = base.B2i32(ad == 0)
	if ad == 0 {
		bz = j
		bA = d
		aC = u
		bB = J
		bC = g
		bD = a5
		bE = k
		goto af
	}
	a6 = a5
	goto A
C:
	a8 = u + 16
	ae = J - 1
	a9 = base.B2i32(2 <= ae)
	if 2 <= ae {
		u = a8
		J = ae
		a2 = a9
		goto s
	}
	ba = a8
	bb = ae
	bc = a9
	goto D
E:
	if j != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(c)))
		ag = 0
		ah = cB
		goto F
	}
	Q = j
	l = d
	r = 0
	G = K
	v = g
	R = i
	S = k
	goto c
G:
	bd = 0
	m.StepsLeft = b - 1
	cD = Fn2311(m, ah, j, bd, bd)
	a = m.M
	b = m.StepsLeft
	be = 1
	cE = m.G1
	if cE == be {
		x = j
		y = d
		z = ag
		A = ah
		B = g
		C = i
		D = k
		E = be
		goto a
	}
	e = cD
	goto H
I:
	cG = base.B2i32(e == 0)
	if e == 0 {
		Q = cG
		l = d
		r = ag
		G = e
		v = g
		R = i
		S = k
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bf = cH & 8
	if bf != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cI = *(*int32)(unsafe.Add(a, uint32(av)+112))
		bg = *(*int32)(unsafe.Add(a, uint32(av)+108))
		L = base.B2i32(bg < cI)
		h = av
		ai = bg
		goto J
	}
	Q = bf
	l = d
	r = e
	G = e
	v = g
	R = i
	S = k
	goto c
K:
	bh = cJ
	goto L
M:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 2) != 0 {
		goto ax
	}
	ax = ai
ay:
	cN = m.G1
	if cN == 0 {
		bl = L
		O = ax
		bm = i
		goto Q
	}
	aj = ax
	goto N
ax:
	aw = 0
	m.StepsLeft = b - 1
	cL = Fn1858(m, h, 15, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = L
		y = d
		z = h
		A = e
		B = ai
		C = i
		D = k
		E = 2
		goto a
	}
	ax = cL
	goto ay
O:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = aj + 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)+104))
	N = bi + aj*20
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+1)) = b0
	cP = 15
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cP)
	*(*int64)(unsafe.Add(a, uint32(N)+9)) = b0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	bj = N
	bk = bi
	goto P
R:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bn = cR & -129
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+83)))
	ay = bn
	P = cS
	ak = bo
	goto S
T:
	if P != 0 {
		aA = ay
		am = d
		an = ak
		goto Z
	}
	bp = 0
	bq = base.B2i32(bp <= d)
	if bq == bp {
		goto az
	}
	bt = bq
	bu = d
aA:
	az = bt
	al = bu
	goto U
az:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = br + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bs
	bt = br
	bu = bs
	goto aA
V:
	m.StepsLeft = b - 1
	Fn2291(m, c, e, al)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		x = az
		y = al
		z = h
		A = e
		B = O
		C = P
		D = ak
		E = 3
		goto a
	}
	goto W
X:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bv = cY
	bw = cX
	goto Y
aa:
	bx = aA | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bx)
	aB = bx
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1664(m, an, e)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		x = aB
		y = am
		z = h
		A = e
		B = O
		C = P
		D = an
		E = 4
		goto a
	}
	goto ad
ae:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+83)))
	if c5 != 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	by = c6 + O*20
aC:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c3
	m.StepsLeft = b
	return am
aB:
	by = 18699784
	goto aC
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b
	return c8
ah:
	if v != 0 {
		bK = Q
		w = v
		goto am
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = da
	goto ai
aj:
	bF = 0
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	ap = ao
	T = r
	aE = bF
aE:
	dk = m.G1
	if dk == 2 {
		goto aF
	}
	aF = bF
aG:
	dr = m.G1
	bG = 0
	if base.B2i32(dr == bG)|base.B2i32(aF == bG) != 0 {
		goto aH
	}
	n = aE
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
aK:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(aF == 1) != 0 {
		goto aL
	}
aM:
	dx = m.G1
	if dx == 0 {
		goto aN
	}
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
h:
	dz = m.G1
	if dz == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dJ = m.G1
	if dJ == 1 {
		x = ao
		y = l
		z = r
		A = G
		B = v
		C = R
		D = S
		E = 5
		goto a
	}
	aI = aH
	goto ak
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	di = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ap = dh
	T = dj
	aE = di
	goto aE
i:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bJ
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ap
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bI
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	aH = 0
	goto d
aF:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aF = dq
	goto aG
aH:
	m.StepsLeft = b - 1
	ds = Fn1684(m, ap, 72)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		bI = aE
		bJ = 0
		goto i
	}
	n = ds
	goto aI
aJ:
	if n != 0 {
		goto aO
	}
	if T == 0 {
		goto h
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1664(m, ap, T)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dw = m.G1
	if dw == bH {
		bI = n
		bJ = bH
		goto i
	}
	goto aM
aN:
	aH = n
	goto d
aP:
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	goto h
aQ:
	aH = n
	goto d
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	dM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aJ < dM {
		aU = aJ
		at = w
		goto as
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = dN
	aL = aJ
	goto ao
ap:
	aM = 0
	dP = m.G1
	if dP == 2 {
		goto aR
	}
	o = aK
	f = w
	V = r
	bL = aM
	b1 = 0
aS:
	dY = m.G1
	if dY == 2 {
		goto aT
	}
	aq = aM
aU:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	s = bL
	bN = aM
aW:
	d7 = m.G1
	if d7 == 0 {
		goto aX
	}
	aX = b1
aY:
	eb = m.G1
	bO = 0
	if base.B2i32(eb == bO)|base.B2i32(aq == bO) != 0 {
		goto aZ
	}
	H = s
a0:
	ee = m.G1
	if H != 0 {
		goto a1
	}
	bP = 1
a2:
	if bP == 0 {
		W = H
		goto a3
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aq == 1) != 0 {
		goto a4
	}
a5:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto a6
	}
	ar = base.B2i32(V == 0)
a7:
	if ar != 0 {
		goto a8
	}
	bR = 1
a9:
	if bR != 0 {
		goto ba
	}
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
	aN = ar
	aO = H
j:
	em = m.G1
	if em != 0 {
		goto bd
	}
	bS = aN
be:
	W = bS
a3:
	en = m.G1
	if en == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ex = m.G1
	if ex == 1 {
		x = aK
		y = l
		z = r
		A = aL
		B = w
		C = R
		D = S
		E = 6
		goto a
	}
	bU = aT
	goto aq
aR:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 24
	dT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eO = *(*int64)(unsafe.Add(a, uint32(U)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = dU
	f = dX
	V = dV
	bL = dW
	b1 = eO
	goto aS
f:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = aS
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aR
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = aX
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 24
	aT = 0
	goto e
aT:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aq = d4
	goto aU
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bM << 1
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+380))
	s = bM<<5 | 8
	bN = base.B2i32(uint32(d6) <= uint32(f))
	goto aW
aX:
	if bN != 0 {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(d8) <= uint32(f) {
		goto bg
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+376))
	if uint32(f) < uint32(d9) {
		goto g
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	if uint32(s) <= uint32(ea) {
		aN = f
		aO = s
		goto j
	}
g:
	aX = base.I64_extend_i32_u(s)
	goto aY
bg:
	if 129 <= uint32(s) {
		goto g
	}
	aN = f
	aO = s
	goto j
aZ:
	m.StepsLeft = b - 1
	ec = Fn1685(m, o, f, aX)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		aQ = f
		aR = s
		aS = 0
		goto f
	}
	H = ec
	goto a0
a1:
	bP = ee
	goto a2
a4:
	m.StepsLeft = b - 1
	Fn1864(m, o, f)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eg = m.G1
	if eg == bQ {
		aQ = f
		aR = H
		aS = bQ
		goto f
	}
	goto a5
a6:
	ar = f
	goto a7
a8:
	bR = eh
	goto a9
ba:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aq == 2) != 0 {
		goto bh
	}
bi:
	goto bb
bh:
	m.StepsLeft = b - 1
	Fn1664(m, o, V)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		aQ = ar
		aR = H
		aS = 2
		goto f
	}
	goto bi
bc:
	aT = 0
	goto e
bd:
	bS = aO
	goto be
bf:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bT + 1
	aP = W + bT<<4
	*(*int32)(unsafe.Add(a, uint32(aP+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aP+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = V
	aT = W
	goto e
ar:
	if as != 0 {
		au = as
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	m.StepsLeft = b
	return l
at:
	*(*int32)(unsafe.Add(a, uint32(at))) = aU + 1
	aV = at + aU<<4
	*(*int32)(unsafe.Add(a, uint32(aV+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aV+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = r
	goto au
aw:
	eB = *(*int32)(unsafe.Add(a, uint32(au)))
	bW = au + eB<<4
	bX = bW + 1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = 8
	eD = eC&65527 | int32(uint32(l)>>28)&bY
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(eD)
	if l < 0 {
		goto bj
	}
	aW = l
bk:
	*(*int32)(unsafe.Add(a, uint32(bW-bY)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = au
	m.StepsLeft = b
	return aW
bj:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bZ = eE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bZ
	aW = bZ
	goto bk
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, F int32
	var d, U, aV, aW, aX, aY, aZ, ca, cb, cc, cd, ce, cf, cg, n, ch int32
	var as, V, a0, a1, a2, at, a3, au, s, ci, cj, ck, h, i, G, H int32
	var I, o, cl, a4, cm, a5, cn, co, W, cp, a6, av, cq, cr, cs, a7 int32
	var ct, X, cu, a8, a9, cv, aw, cw, J, cx, ba, bb, ax, e, cy, bc int32
	var bd, be, bf, ay, az, cz, Y, Z, aa, aA, cA, bg, bh, bi, aB, t int32
	var aC, cB, c, bj, cC, aD, aE, bk, cD, bl, cE, cF, ab, ac, cG, cH int32
	var bm, bn, cI, ad, bo, bp, bq, K, br, bs, cJ, aF, cK, aG, aH, ae int32
	var bt, bu, cL, bv, aI, cM, af, bw, L, p, aJ, aK, bx, aL, aM, ag int32
	var cN, N, O, f, q, ah, cO, by, cP, cQ, cR, ai, cS, bz, aN, cT int32
	var cU, cV, cW, aj, cX, bA, bB, cY, ak, bC, cZ, u, c0, bD, aO, bE int32
	var bF, bG, bH, bI, c1, bJ, al, v, P, Q, k, c2, c3, am, c4, c5 int32
	var an, c6, c7, c8, aP, c9, da, bK, db, dc, bL, bM, bN, bO, aQ, dd int32
	var de, aR, df, dg, dh, bP, bQ, bR, di, bS, ao, ap, aq, dj, bT, bU int32
	var dk, w, x, y, z, A, B, C, D, dl, dm, dn, do, dp, dq, j int32
	var dr, ds, dt int32
	var du, ar, R, aS, aT, l, S, aU, bV, bW, T, E int64
	_, _ = da, db
	r = 0
	bX = m.G1
	if bX == 2 {
		goto o
	}
	F = l0
	d = l1
	U = l2
	aV = r
	aW = r
	aX = r
	aY = r
	aZ = r
	ar = 0
p:
	ca = m.G1
	if ca == 2 {
		goto q
	}
	n = r
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	h = F
	i = aV
	G = aW
	H = aX
	I = aY
	o = aZ
t:
	cl = m.G1
	if H != 0 {
		goto u
	}
	a4 = 1
v:
	if a4 != 0 {
		goto w
	}
	av = H
x:
	cq = m.G1
	if cq != 0 {
		goto y
	}
	R = base.I64_extend_i32_s(h)
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	X = av
B:
	cu = m.G1
	if X != 0 {
		goto C
	}
	a8 = 1
D:
	if a8 == 0 {
		J = X
		aT = R
		goto E
	}
	a9 = X
	aS = R
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	J = a9
	aT = aS
E:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	bb = h
I:
	ax = bb
	e = J
	l = aT
g:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	Y = ax
	Z = i
	aa = G
	aA = I
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	N = Y
	O = Z
	f = aa
	q = aA
	ah = o
M:
	cO = m.G1
	if O != 0 {
		goto N
	}
	by = 1
O:
	if by != 0 {
		goto P
	}
	aN = O
Q:
	cT = m.G1
	if cT != 0 {
		goto R
	}
	S = base.I64_extend_i32_s(f)
S:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(n == 3) != 0 {
		goto T
	}
	aj = aN
U:
	cX = m.G1
	if aj != 0 {
		goto V
	}
	bA = 1
W:
	if bA == 0 {
		u = aj
		bV = S
		goto X
	}
	bB = aj
	aU = S
Y:
	cY = m.G1
	if cY == 0 {
		goto Z
	}
	u = bB
	bV = aU
X:
	c0 = m.G1
	if c0 == 0 {
		goto aa
	}
	bE = N
	bF = u
	bG = f
	bH = q
	bI = ah
	bW = bV
ab:
	c1 = m.G1
	if c1 != 0 {
		goto ac
	}
	bJ = 1
ad:
	al = bE
	v = bF
	P = bG
	Q = bH
	k = bJ
	T = bW
c:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	am = al
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	an = am
ah:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(n == 4) != 0 {
		goto ai
	}
	aP = an
aj:
	c9 = m.G1
	if c9 == 0 {
		goto ak
	}
	bM = aP
	bN = d
al:
	bO = bM
	aQ = bN
am:
	dd = m.G1
	if dd == 0 {
		goto an
	}
	aR = bO
ao:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 5) != 0 {
		goto ap
	}
aq:
	dh = m.G1
	if dh == 0 {
		goto ar
	}
	bP = aQ
	bQ = v
	bR = k
as:
	di = m.G1
	if di != 0 {
		goto at
	}
	bS = 0
au:
	ao = bP
	ap = bS
	aq = bR
d:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	bT = aq
aw:
	bU = bT
ax:
	dk = m.G1
	if dk == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 40
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	du = *(*int64)(unsafe.Add(a, uint32(g)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = b2
	d = b9
	U = b3
	aV = b4
	aW = b5
	aX = b7
	aY = b6
	aZ = b8
	ar = du
	goto p
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = D
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = E
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 40
	m.StepsLeft = b
	return 0
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	n = cg
	goto r
s:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int32)(unsafe.Add(a, uint32(U))) = as
	if F == as {
		goto az
	}
	V = F - 2
	a0 = F - 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 1
	a2 = a0 + a1
	at = V + a1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	if a3 == 32 {
		V = at
		a0 = a2
		goto aA
	}
	au = a3
	s = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= base.I32_extend8_s(au) {
		goto aC
	}
aD:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(s+at+2))))
	au = cj
	s = s + 1
	goto aB
az:
	m.StepsLeft = b
	return 1
aE:
	if s == 0 {
		goto aF
	}
	ck = *(*int32)(unsafe.Add(a, _consts[56]))
	h = s + 1
	i = s
	G = a2
	H = ck
	I = at
	o = V + 2
	goto t
aC:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[57]))))
	if ci == 0 {
		goto aE
	}
	goto aD
aF:
	m.StepsLeft = b
	return 1
u:
	a4 = cl
	goto v
w:
	cm = m.G1
	a5 = 0
	if base.B2i32(cm == a5)|base.B2i32(n == a5) != 0 {
		goto aG
	}
	W = H
aH:
	cp = m.G1
	if W != 0 {
		goto aI
	}
	a6 = 1
aJ:
	if a6 == 0 {
		a9 = W
		aS = ar
		goto F
	}
	av = W
	goto x
aG:
	m.StepsLeft = b - 1
	cn = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		w = h
		x = d
		y = i
		z = G
		A = H
		B = I
		C = o
		E = ar
		D = 0
		goto a
	}
	W = cn
	goto aH
aI:
	a6 = cp
	goto aJ
y:
	R = ar
	goto z
A:
	m.StepsLeft = b - 1
	cs = Fn1669(m, R)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	ct = m.G1
	if ct == a7 {
		w = h
		x = d
		y = i
		z = G
		A = av
		B = I
		C = o
		E = R
		D = a7
		goto a
	}
	X = cs
	goto B
C:
	a8 = cu
	goto D
G:
	aw = 0
	cw = base.B2i32(h <= aw)
	if h <= aw {
		ax = cw
		e = aw
		l = aS
		goto g
	}
	m.StepsLeft = b
	return 7
H:
	if h != 0 {
		goto aK
	}
aL:
	ba = base.B2i32(i == 0)
	if i == 0 {
		ax = ba
		e = J
		l = aT
		goto g
	}
	base.MemoryCopy(m, J, o, i)
	bb = ba
	goto I
aK:
	base.MemoryFill(m, J, int32(0), h)
	goto aL
J:
	bc = i + I
	bd = i + G
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	bf = bd + be
	ay = bc + be
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cz = base.B2i32(az == 32)
	if az == 32 {
		bc = ay
		bd = bf
		goto aM
	}
	Y = ay
	Z = base.B2i32(az != 40)
	aa = bf
	aA = cz
	goto K
L:
	if Z != 0 {
		bE = Y
		bF = Z
		bG = aa
		bH = aA
		bI = o
		bW = l
		goto ab
	}
	bg = Y
	bh = aa
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	aB = bh + bi
	t = bg + bi
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC == 32 {
		bg = t
		bh = aB
		goto aN
	}
	cB = base.B2i32(aC == 41)
	if aC == 41 {
		bP = d
		bQ = cB
		bR = o
		goto as
	}
	c = t
	bj = aB
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cC == 32 {
		c = c + 1
		goto h
	}
	aD = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aE - 39 {
	case 0:
		goto aO
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		aG = c
		goto i
	case 4, 6:
		goto aP
	case 39:
		goto j
	case 49:
		goto k
	default:
	}
	switch aE - 110 {
	case 0:
		goto j
	default:
		aG = c
	case 10:
		goto k
	}
i:
	aH = aG
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = aH + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if 245 < uint32((bt-58)&255) {
		aH = ae
		goto aQ
	}
	bu = ae - 1
	if bt&255 != 46 {
		af = bu
		goto l
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if uint32((cL-58)&255) < 246 {
		af = bu
		goto l
	}
	bv = ae
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = bv + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if 245 < uint32((cM-58)&255) {
		bv = aI
		goto aR
	}
	af = aI
l:
	if c != af {
		goto aS
	}
	bw = 0
aT:
	L = bw
b:
	p = L
e:
	if p == 0 {
		al = t
		v = p
		P = bj
		Q = c
		k = aD
		T = l
		goto c
	}
	aJ = p
	aK = p + (0 - aB)
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	aL = aK + bx
	aM = aJ + bx
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ag == 32 {
		aJ = aM
		aK = aL
		goto aU
	}
	switch ag - 41 {
	case 0:
	default:
		al = t
		v = aM
		P = ag
		Q = aL
		k = aD
		T = l
		goto c
	case 3:
		c = aM
		bj = ag
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, _consts[56]))
	N = t
	O = cN
	f = aK + 2
	q = aL
	ah = aD
	goto M
m:
	p = 0
	goto e
aP:
	aG = c + 1
	goto i
aO:
	K = c + 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if br != 39 {
		goto aW
	}
	bs = K + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if cJ != 39 {
		L = bs
		goto b
	}
	aF = bs
aX:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if cK != 0 {
		K = aF + 1
		goto aV
	}
	L = 0
	goto b
k:
	bn = 0
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI != 39 {
		L = bn
		goto b
	}
	ad = bn
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = c + ad
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+2))))
	if uint32((bp-48)&255) < 10 {
		goto n
	}
	switch bp&255 - 39 {
	case 0:
		goto aZ
	default:
		goto m
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto n
	}
j:
	bk = c + 4
	if aE&223 != 78 {
		goto a0
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cD&223 != 85 {
		goto a1
	}
	bl = 108
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cE&223 != 76 {
		goto a2
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cF&223 == 76 {
		L = bk
		goto b
	}
	ab = c + 3
	ac = bl
f:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[53]))))
	if ac == cH {
		goto a3
	}
	bm = 0
a4:
	p = bm
	goto e
a0:
	ab = c
	ac = 110
	goto f
a1:
	ab = c + 1
	ac = 117
	goto f
a2:
	ab = c + 2
	ac = bl
	goto f
a3:
	bm = bk
	goto a4
aZ:
	if (ad+2)&1 != 0 {
		goto a5
	}
	bq = bo + 3
a6:
	p = bq
	goto e
n:
	ad = ad + 1
	goto aY
a5:
	bq = 0
	goto a6
aW:
	if br != 0 {
		aF = K
		goto aX
	}
	goto m
aS:
	bw = af
	goto aT
N:
	by = cO
	goto O
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 2) != 0 {
		goto a7
	}
	ai = O
a8:
	cS = m.G1
	if ai != 0 {
		goto a9
	}
	bz = 1
ba:
	if bz == 0 {
		bB = ai
		aU = l
		goto Y
	}
	aN = ai
	goto Q
a7:
	m.StepsLeft = b - 1
	cQ = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		w = N
		x = d
		y = O
		z = f
		A = e
		B = q
		C = ah
		E = l
		D = 2
		goto a
	}
	ai = cQ
	goto a8
a9:
	bz = cS
	goto ba
R:
	S = l
	goto S
T:
	m.StepsLeft = b - 1
	cV = Fn1669(m, S)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		w = N
		x = d
		y = aN
		z = f
		A = e
		B = q
		C = ah
		E = S
		D = 3
		goto a
	}
	aj = cV
	goto U
V:
	bA = cX
	goto W
Z:
	ak = 0
	bC = 7
	cZ = base.B2i32(ak < f)
	if ak < f {
		al = cZ
		v = ak
		P = f
		Q = q
		k = bC
		T = aU
		goto c
	}
	ao = d
	ap = ak
	aq = bC
	goto d
aa:
	bD = 0
	aO = base.B2i32(f == bD)
	if aO == bD {
		goto bb
	}
bc:
	if q == 0 {
		ao = d
		ap = u
		aq = aO
		goto d
	}
	base.MemoryCopy(m, u, N, q)
	ao = d
	ap = u
	aq = aO
	goto d
bb:
	base.MemoryFill(m, u, int32(0), f)
	goto bc
ac:
	bJ = bI
	goto ad
ae:
	if e == 0 {
		bU = k
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[39]))
	am = base.B2i32(c3 == 0)
	goto af
ag:
	if am != 0 {
		bO = am
		aQ = d
		goto am
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[47]))
	an = c5
	goto ah
ai:
	m.StepsLeft = b - 1
	c7 = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		w = an
		x = d
		y = v
		z = P
		A = e
		B = Q
		C = k
		E = T
		D = 4
		goto a
	}
	aP = c7
	goto aj
ak:
	da = 18699368
	bK = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bK - aP
	db = 18699404
	dc = *(*int32)(unsafe.Add(a, _consts[49]))
	bL = dc - 1
	*(*int32)(unsafe.Add(a, _consts[49])) = bL
	bM = bL
	bN = bK
	goto al
an:
	de = *(*int32)(unsafe.Add(a, _consts[55]))
	aR = de
	goto ao
ap:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		w = aR
		x = aQ
		y = v
		z = P
		A = e
		B = Q
		C = k
		E = T
		D = 5
		goto a
	}
	goto aq
ar:
	m.StepsLeft = b
	return k
at:
	bS = bQ
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(ao))) = e
	*(*int32)(unsafe.Add(a, uint32(U))) = ap
	bT = 0
	goto aw
ay:
	m.StepsLeft = b
	return bU
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dQ, dR, dS, dT, dU, j, dV, dW, dX, dY, dZ, d0, d1, d2, G int32
	var c, bK, H, bL, bM, ae, af, d3, d4, d5, d6, d7, d8, d9, Q, ea int32
	var eb, bN, ec, ed, bO, aM, I, f, ee, bP, ef, R, eg, bQ, eh, bR int32
	var ei, ej, aN, ek, bS, aO, el, em, bT, en, aP, eo, bU, aQ, K, ag int32
	var ep, eq, er, k, l, aR, bV, bW, bX, aS, bY, S, bZ, ah, b0, aT int32
	var b1, b2, aU, ai, b3, b4, b5, b6, b7, b8, es, b9, n, aj, et, o int32
	var p, aV, ca, cb, cc, aW, cd, T, ce, ak, cf, aX, cg, ch, aY, al int32
	var ci, cj, ck, cl, cm, cn, eu, co, q, cp, cq, r, am, J, U, d int32
	var cr, ev, ew, ex, V, W, aZ, an, ey, a0, a1, ez, eA, cs, ct, L int32
	var a2, ao, cu, eB, cv, cw, eC, eD, eE, cx, ap, cy, cz, a3, a4, cA int32
	var eF, a5, cB, a6, D, eG, eH, eI, eJ, eK, eL, eM, eN, cC, a7, eO int32
	var eP, s, t, a8, cD, cE, cF, a9, cG, X, cH, aq, cI, ba, cJ, cK int32
	var bb, ar, cL, cM, cN, cO, cP, cQ, eQ, cR, u, e, cS, eR, eS, eT int32
	var Y, Z, bc, as, eU, bd, be, eV, eW, cT, cU, N, bf, at, cV, eX int32
	var cW, cX, eY, eZ, e0, cY, au, cZ, c0, bg, bh, c1, e1, bi, c2, bj int32
	var E, e2, e3, e4, e5, e6, e7, e8, e9, c3, bk, fa, fb, v, w, bl int32
	var c4, c5, c6, bm, c7, aa, c8, av, c9, bn, da, db, bo, aw, dc, dd int32
	var de, df, dg, dh, fc, di, x, bp, fd, fe, y, z, bq, dj, dk, dl int32
	var br, dm, ab, dn, ax, do, bs, dp, dq, bt, ay, dr, ds, dt, du, dv int32
	var dw, ff, dx, A, dy, dz, ac, dA, ad, bu, bv, dB, dC, dD, dE, fg int32
	var O, az, bw, aA, fh, fi, aB, fj, fk, fl, bx, fm, fn, fo, fp, fq int32
	var dF, dG, dH, dI, fr, fs, by, ft, fu, fv, bz, fw, fx, aC, aD, aE int32
	var aF, aG, aH, aI, fy, fz, fA, fB, fC, fD, B, fE, fF, fG int32
	var bA, fH, bB, aJ, P, bC, fI, dJ, fJ, dK, C, i, aK, g, bD, dL int64
	var fK, h, bE, dM, fL, bF, fM, dN, dO, bG, bH, bI, dP, bJ, aL int64
	_, _ = fn, fp
	F = 0
	bA = 0
	dQ = m.G1
	if dQ == 2 {
		goto n
	}
	G = l0
	c = l1
	bK = l2
	H = l3
	bL = F
	bM = F
	ae = F
	af = F
	bB = bA
o:
	d3 = m.G1
	if d3 == 2 {
		goto p
	}
	Q = F
q:
	ea = m.G1
	if ea == 0 {
		goto r
	}
	aM = bK
	I = bL
	f = bM
s:
	ee = m.G1
	if ee == 0 {
		goto t
	}
	R = aM
	P = bB
u:
	eg = m.G1
	if R != 0 {
		goto v
	}
	bQ = 1
w:
	if bQ != 0 {
		goto x
	}
	aO = R
y:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(Q == 1) != 0 {
		goto z
	}
	aP = ae
A:
	eo = m.G1
	if eo != 0 {
		goto B
	}
	if aP == 0 {
		bz = G
		goto h
	}
	bU = base.I32_wrap_i64(P)
C:
	aQ = aO
	K = aP
	bC = P
	ag = bU
D:
	ep = m.G1
	if ep == 0 {
		goto E
	}
	O = G
	az = c
	bw = aQ
	aA = I
	bJ = bC
F:
	fh = m.G1
	if fh == 0 {
		goto G
	}
	aB = az
H:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(Q == 2) != 0 {
		goto I
	}
	bx = aA
J:
	fm = m.G1
	if fm == 0 {
		goto K
	}
	dG = aB
L:
	dH = dG
	dI = bx
M:
	fr = m.G1
	if fr == 0 {
		goto N
	}
	by = dH
O:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(Q == 3) != 0 {
		goto P
	}
Q:
	fv = m.G1
	if fv == 0 {
		goto f
	}
	bz = O
h:
	fw = m.G1
	if fw == 0 {
		goto R
	}
f:
	fx = m.G1
	if fx == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
n:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 40
	dU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fH = *(*int64)(unsafe.Add(a, uint32(j)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = dV
	c = d2
	bK = dW
	H = dX
	bL = dY
	bM = dZ
	ae = d0
	af = d1
	bB = fH
	goto o
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aI
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aH
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 40
	m.StepsLeft = b
	return
p:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	Q = d9
	goto q
r:
	eb = m.G0
	bN = eb - 16
	m.G0 = bN
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bO = ec + ed
	aM = bO
	I = bO + 9
	f = bN
	goto s
t:
	if I == 0 {
		goto U
	}
	aJ = 64
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aJ) < uint64(base.I64_extend_i32_u(I)) {
		aJ = aJ << 1
		goto V
	}
	ef = *(*int32)(unsafe.Add(a, _consts[56]))
	R = ef
	P = aJ
	goto u
U:
	bP = 0
	aQ = aM
	K = bP
	bC = bB
	ag = bP
	goto D
v:
	bQ = eg
	goto w
x:
	eh = m.G1
	bR = 0
	if base.B2i32(eh == bR)|base.B2i32(Q == bR) != 0 {
		goto W
	}
	aN = R
X:
	ek = m.G1
	if aN != 0 {
		goto Y
	}
	bS = 1
Z:
	if bS == 0 {
		bz = G
		goto h
	}
	aO = aN
	goto y
W:
	m.StepsLeft = b - 1
	ei = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		aC = G
		aD = c
		aE = R
		aF = I
		aG = ae
		aH = af
		aL = P
		aI = 0
		goto g
	}
	aN = ei
	goto X
Y:
	bS = ek
	goto Z
z:
	m.StepsLeft = b - 1
	em = Fn1672(m, 0, P)
	a = m.M
	b = m.StepsLeft
	bT = 1
	en = m.G1
	if en == bT {
		aC = G
		aD = c
		aE = aO
		aF = I
		aG = ae
		aH = af
		aL = P
		aI = bT
		goto g
	}
	aP = em
	goto A
B:
	bU = af
	goto C
E:
	eq = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if eq != 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if er <= 0 {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	aR = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= aR {
		goto ab
	}
	bV = 255
	bW = aR & bV
	bX = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	aS = bX & bV
	if 0 <= bX {
		goto ac
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	S = (bY&127 | bW<<14) & 2080895
	if 0 <= bY {
		goto ad
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	ah = (aS<<14 | bZ&127) & 2080895
	if 0 <= bZ {
		goto ae
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	aT = b0 | S<<14
	b1 = base.I32_extend8_s(b0)
	if 0 <= b1 {
		goto af
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	aU = b2&255 | ah<<14
	ai = ah | S<<7
	if 0 <= b2 {
		goto ag
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	b4 = b3&255 | aT<<14
	if 0 <= b3 {
		goto ah
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	b7 = b6&255 | aU<<14
	b8 = b4 & 2080895
	if 0 <= b6 {
		goto ai
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	b9 = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7<<8&532709120|(es|b8<<(uint(b9)%32))) | base.I64_extend_i32_u(int32(uint32(b1)>>3)&b9|ai<<4)<<32
	n = 9
a:
	fI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aj = n
	dJ = fI
aj:
	et = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if 0 < et {
		goto ak
	}
	if aj < 0 {
		dB = aQ
		dC = I
		dD = F
		dP = bC
		goto al
	}
	cp = -1
	dK = bA
	cq = 1
am:
	r = aj
	am = cq
	J = cp
	U = F
	C = dJ
	i = dK
	aK = bA
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am&1 == 0 {
		goto j
	}
	if base.B2i32(0 <= J)&base.B2i32(i <= C) != 0 {
		goto j
	}
	d = K + U
	g = C - aK
	if uint64(g) <= 127 {
		goto an
	}
	if uint64(g) <= 16383 {
		goto ao
	}
	if uint64(g) <= 72057594037927935 {
		goto ap
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g)
	a6 = base.I32_wrap_i64(g)
	D = 128
	eG = int32(uint32(a6)>>8) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(eG)
	eH = int32(uint32(a6)>>15) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(eH)
	eI = int32(uint32(a6)>>22) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(eI)
	eJ = base.I32_wrap_i64(int64(uint64(g)>>29)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(eJ)
	eK = base.I32_wrap_i64(int64(uint64(g)>>36)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(eK)
	eL = base.I32_wrap_i64(int64(uint64(g)>>43)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(eL)
	eM = base.I32_wrap_i64(int64(uint64(g)>>50)) | D
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(eM)
	eN = base.I32_wrap_i64(int64(uint64(g)>>57)) | D
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eN)
	cC = 9
aq:
	a7 = cC
k:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eO <= r {
		goto ar
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	s = eP + r
	t = f + 8
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= a8 {
		goto as
	}
	cD = 255
	cE = a8 & cD
	cF = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	a9 = cF & cD
	if 0 <= cF {
		goto at
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	X = (cG&127 | cE<<14) & 2080895
	if 0 <= cG {
		goto au
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	aq = (a9<<14 | cH&127) & 2080895
	if 0 <= cH {
		goto av
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	ba = cI | X<<14
	cJ = base.I32_extend8_s(cI)
	if 0 <= cJ {
		goto aw
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	bb = cK&255 | aq<<14
	ar = aq | X<<7
	if 0 <= cK {
		goto ax
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	cM = cL&255 | ba<<14
	if 0 <= cL {
		goto ay
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	cP = cO&255 | bb<<14
	cQ = cM & 2080895
	if 0 <= cO {
		goto az
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	cR = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cP<<8&532709120|(eQ|cQ<<(uint(cR)%32))) | base.I64_extend_i32_u(int32(uint32(cJ)>>3)&cR|ar<<4)<<32
	u = 9
b:
	fK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dz = u + r
	dO = C + fK
aA:
	ac = dz
	dA = a7
	ad = J
	bG = dO
	bH = i
	bI = C
aB:
	bu = dA + U
	bv = base.B2i32(0 <= ac)
	if 0 <= ac {
		r = ac
		am = bv
		J = ad
		U = bu
		C = bG
		i = bH
		aK = bI
		goto i
	}
	if 0 <= ad {
		r = ac
		am = bv
		J = ad
		U = bu
		C = bG
		i = bH
		aK = bI
		goto i
	}
	dB = bv
	dC = ad
	dD = bu
	dP = i
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if dE == 0 {
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, _consts[39]))
	O = dE
	az = base.B2i32(fg == 0)
	bw = dB
	aA = dC
	bJ = dP
	goto F
aa:
	aj = -1
	dJ = 0
	goto aj
ab:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aR) & 255
	n = 1
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bW<<7&16256 | aS)
	n = 2
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(S | aS<<7&16256)
	n = 3
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ah | S<<7)
	n = 4
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aT|ah<<7) | base.I64_extend_i32_u(int32(uint32(S)>>18))<<32
	n = 5
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aU|aT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
	n = 6
	goto a
ah:
	b5 = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b4&-266354561|aU<<(uint(b5)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>11))<<32
	n = b5
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7&-266354561|b8<<7) | base.I64_extend_i32_u(int32(uint32(ai)>>4))<<32
	n = 8
	goto a
ak:
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	p = f + 8
	aV = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= aV {
		goto aC
	}
	ca = 255
	cb = aV & ca
	cc = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	aW = cc & ca
	if 0 <= cc {
		goto aD
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	T = (cd&127 | cb<<14) & 2080895
	if 0 <= cd {
		goto aE
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	ak = (aW<<14 | ce&127) & 2080895
	if 0 <= ce {
		goto aF
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aX = cf | T<<14
	cg = base.I32_extend8_s(cf)
	if 0 <= cg {
		goto aG
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	aY = ch&255 | ak<<14
	al = ak | T<<7
	if 0 <= ch {
		goto aH
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	cj = ci&255 | aX<<14
	if 0 <= ci {
		goto aI
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cm = cl&255 | aY<<14
	cn = cj & 2080895
	if 0 <= cl {
		goto aJ
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	co = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm<<8&532709120|(eu|cn<<(uint(co)%32))) | base.I64_extend_i32_u(int32(uint32(cg)>>3)&co|al<<4)<<32
	q = 9
c:
	fJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cp = q
	dK = fJ
	cq = base.B2i32(0 <= aj)
	goto am
aC:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aV) & 255
	q = 1
	goto c
aD:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cb<<7&16256 | aW)
	q = 2
	goto c
aE:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(T | aW<<7&16256)
	q = 3
	goto c
aF:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ak | T<<7)
	q = 4
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aX|ak<<7) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	q = 5
	goto c
aH:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aY|aX<<7&266354560) | base.I64_extend_i32_u(int32(uint32(al)>>18))<<32
	q = 6
	goto c
aI:
	ck = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cj&-266354561|aY<<(uint(ck)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(al)>>11))<<32
	q = ck
	goto c
aJ:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm&-266354561|cn<<7) | base.I64_extend_i32_u(int32(uint32(al)>>4))<<32
	q = 8
	goto c
j:
	e = K + U
	h = i - aK
	if uint64(h) <= 127 {
		goto aK
	}
	if uint64(h) <= 16383 {
		goto aL
	}
	if uint64(h) <= 72057594037927935 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(h)
	bj = base.I32_wrap_i64(h)
	E = 128
	e2 = int32(uint32(bj)>>8) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(e2)
	e3 = int32(uint32(bj)>>15) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(e3)
	e4 = int32(uint32(bj)>>22) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(e4)
	e5 = base.I32_wrap_i64(int64(uint64(h)>>29)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(e5)
	e6 = base.I32_wrap_i64(int64(uint64(h)>>36)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(e6)
	e7 = base.I32_wrap_i64(int64(uint64(h)>>43)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(e7)
	e8 = base.I32_wrap_i64(int64(uint64(h)>>50)) | E
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(e8)
	e9 = base.I32_wrap_i64(int64(uint64(h)>>57)) | E
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(e9)
	c3 = 9
aN:
	bk = c3
l:
	if am&base.B2i32(i == C) == 0 {
		goto aO
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fa <= r {
		bp = -1
		bF = i
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	v = fb + r
	w = f + 8
	bl = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= bl {
		goto aP
	}
	c4 = 255
	c5 = bl & c4
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	bm = c6 & c4
	if 0 <= c6 {
		goto aQ
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	aa = (c7&127 | c5<<14) & 2080895
	if 0 <= c7 {
		goto aR
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	av = (bm<<14 | c8&127) & 2080895
	if 0 <= c8 {
		goto aS
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	bn = c9 | aa<<14
	da = base.I32_extend8_s(c9)
	if 0 <= da {
		goto aT
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(v)+5)))
	bo = db&255 | av<<14
	aw = av | aa<<7
	if 0 <= db {
		goto aU
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint32(v)+6)))
	dd = dc&255 | bn<<14
	if 0 <= dc {
		goto aV
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(v)+7)))
	dg = df&255 | bo<<14
	dh = dd & 2080895
	if 0 <= df {
		goto aW
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	di = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg<<8&532709120|(fc|dh<<(uint(di)%32))) | base.I64_extend_i32_u(int32(uint32(da)>>3)&di|aw<<4)<<32
	x = 9
d:
	fL = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bp = x + r
	bF = fL + i
m:
	fd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fd <= J {
		goto aX
	}
	fe = *(*int32)(unsafe.Add(a, uint32(H)))
	y = J + fe
	z = f + 8
	bq = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= bq {
		goto aY
	}
	dj = 255
	dk = bq & dj
	dl = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	br = dl & dj
	if 0 <= dl {
		goto aZ
	}
	dm = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	ab = (dm&127 | dk<<14) & 2080895
	if 0 <= dm {
		goto a0
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	ax = (br<<14 | dn&127) & 2080895
	if 0 <= dn {
		goto a1
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	bs = do | ab<<14
	dp = base.I32_extend8_s(do)
	if 0 <= dp {
		goto a2
	}
	dq = int32(*(*int8)(unsafe.Add(a, uint32(y)+5)))
	bt = dq&255 | ax<<14
	ay = ax | ab<<7
	if 0 <= dq {
		goto a3
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(y)+6)))
	ds = dr&255 | bs<<14
	if 0 <= dr {
		goto a4
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(y)+7)))
	dv = du&255 | bt<<14
	dw = ds & 2080895
	if 0 <= du {
		goto a5
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	dx = 15
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dv<<8&532709120|(ff|dw<<(uint(dx)%32))) | base.I64_extend_i32_u(int32(uint32(dp)>>3)&dx|ay<<4)<<32
	A = 9
e:
	fM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dy = A + J
	dN = i + fM
a6:
	ac = bp
	dA = bk
	ad = dy
	bG = bF
	bH = dN
	bI = i
	goto aB
an:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	a7 = 1
	goto k
ao:
	cr = base.I32_wrap_i64(g)
	ev = cr & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ev)
	ew = int32(uint32(cr)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ew)
	a7 = 2
	goto k
ap:
	ex = m.G0
	V = ex - 16
	bD = g
	W = 1
	aZ = V + 3
	an = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = base.I32_wrap_i64(bD) | 128
	*(*uint8)(unsafe.Add(a, uint32(an+(V+6)))) = uint8(ey)
	a0 = 1
	a1 = an + a0
	dL = int64(uint64(bD) >> 7)
	if dL != 0 {
		bD = dL
		W = W + a0
		aZ = aZ + a0
		an = a1
		goto a7
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	eA = ez & 127
	*(*uint8)(unsafe.Add(a, uint32(V)+6)) = uint8(eA)
	cs = W & 3
	ct = 0
	if 4 <= uint32(W) {
		goto a8
	}
	cy = an
	cz = ct
a9:
	a3 = d + cz
	a4 = V + 6 + cy
	cA = cs
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(eF)
	a5 = 1
	cB = cA - a5
	if cB != 0 {
		a3 = a3 + a5
		a4 = a4 - a5
		cA = cB
		goto ba
	}
bb:
	cC = a1
	goto aq
a8:
	L = aZ
	a2 = ct
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = d + a2
	cu = 3
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(L+cu))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(eB)
	cv = 1
	cw = 2
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(L+cw))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cv))) = uint8(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(L+cv))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cw))) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cu))) = uint8(eE)
	cx = 4
	ap = a2 + cx
	if W&-4 != ap {
		L = L - cx
		a2 = ap
		goto bc
	}
	if cs == 0 {
		goto bb
	}
	cy = ap ^ -1 + a1
	cz = ap
	goto a9
ar:
	dz = -1
	dO = C
	goto aA
as:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(a8) & 255
	u = 1
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cE<<7&16256 | a9)
	u = 2
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(X | a9<<7&16256)
	u = 3
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aq | X<<7)
	u = 4
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ba|aq<<7) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	u = 5
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bb|ba<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
	u = 6
	goto b
ay:
	cN = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cM&-266354561|bb<<(uint(cN)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>11))<<32
	u = cN
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cP&-266354561|cQ<<7) | base.I64_extend_i32_u(int32(uint32(ar)>>4))<<32
	u = 8
	goto b
aK:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	bk = 1
	goto l
aL:
	cS = base.I32_wrap_i64(h)
	eR = cS & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(eR)
	eS = int32(uint32(cS)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eS)
	bk = 2
	goto l
aM:
	eT = m.G0
	Y = eT - 16
	bE = h
	Z = 1
	bc = Y + 3
	as = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = base.I32_wrap_i64(bE) | 128
	*(*uint8)(unsafe.Add(a, uint32(as+(Y+6)))) = uint8(eU)
	bd = 1
	be = as + bd
	dM = int64(uint64(bE) >> 7)
	if dM != 0 {
		bE = dM
		Z = Z + bd
		bc = bc + bd
		as = be
		goto bd
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+6)))
	eW = eV & 127
	*(*uint8)(unsafe.Add(a, uint32(Y)+6)) = uint8(eW)
	cT = Z & 3
	cU = 0
	if 4 <= uint32(Z) {
		goto be
	}
	cZ = as
	c0 = cU
bf:
	bg = e + c0
	bh = Y + 6 + cZ
	c1 = cT
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(e1)
	bi = 1
	c2 = c1 - bi
	if c2 != 0 {
		bg = bg + bi
		bh = bh - bi
		c1 = c2
		goto bg
	}
bh:
	c3 = be
	goto aN
be:
	N = bc
	bf = cU
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = e + bf
	cV = 3
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(N+cV))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eX)
	cW = 1
	cX = 2
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(N+cX))))
	*(*uint8)(unsafe.Add(a, uint32(at+cW))) = uint8(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(N+cW))))
	*(*uint8)(unsafe.Add(a, uint32(at+cX))) = uint8(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(at+cV))) = uint8(e0)
	cY = 4
	au = bf + cY
	if Z&-4 != au {
		N = N - cY
		bf = au
		goto bi
	}
	if cT == 0 {
		goto bh
	}
	cZ = au ^ -1 + be
	c0 = au
	goto bf
aO:
	bp = r
	bF = C
	goto m
aP:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bl) & 255
	x = 1
	goto d
aQ:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(c5<<7&16256 | bm)
	x = 2
	goto d
aR:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aa | bm<<7&16256)
	x = 3
	goto d
aS:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(av | aa<<7)
	x = 4
	goto d
aT:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bn|av<<7) | base.I64_extend_i32_u(int32(uint32(aa)>>18))<<32
	x = 5
	goto d
aU:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bo|bn<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aw)>>18))<<32
	x = 6
	goto d
aV:
	de = 7
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dd&-266354561|bo<<(uint(de)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aw)>>11))<<32
	x = de
	goto d
aW:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg&-266354561|dh<<7) | base.I64_extend_i32_u(int32(uint32(aw)>>4))<<32
	x = 8
	goto d
aX:
	dy = -1
	dN = i
	goto a6
aY:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bq) & 255
	A = 1
	goto e
aZ:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dk<<7&16256 | br)
	A = 2
	goto e
a0:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ab | br<<7&16256)
	A = 3
	goto e
a1:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ax | ab<<7)
	A = 4
	goto e
a2:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bs|ax<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	A = 5
	goto e
a3:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bt|bs<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	A = 6
	goto e
a4:
	dt = 7
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ds&-266354561|bt<<(uint(dt)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>11))<<32
	A = dt
	goto e
a5:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dv&-266354561|dw<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>4))<<32
	A = 8
	goto e
G:
	if az != 0 {
		dH = az
		dI = aA
		goto M
	}
	fi = *(*int32)(unsafe.Add(a, _consts[47]))
	aB = fi
	goto H
I:
	m.StepsLeft = b - 1
	fk = m.T0[aB].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		aC = O
		aD = aB
		aE = bw
		aF = aA
		aG = K
		aH = ag
		aL = bJ
		aI = 2
		goto g
	}
	bx = fk
	goto J
K:
	fn = 18699368
	fo = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = fo - bx
	fp = 18699404
	fq = *(*int32)(unsafe.Add(a, _consts[49]))
	dF = fq - 1
	*(*int32)(unsafe.Add(a, _consts[49])) = dF
	dG = dF
	goto L
N:
	fs = *(*int32)(unsafe.Add(a, _consts[55]))
	by = fs
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		aC = O
		aD = by
		aE = bw
		aF = dI
		aG = K
		aH = ag
		aL = bJ
		aI = 3
		goto g
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(bz)+44)) = 7
	goto f
S:
	m.G0 = f + 16
	goto T
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bZ, b0, b1, b2, b3, g, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, aI, d, c, f, T, aJ, aK, aL, aM, aN, ce, cf, cg, ch, ci int32
	var cj, ck, aO, cl, cm, aP, U, j, cn, aQ, co, aR, V, aS, aT, aU int32
	var k, W, aV, aW, aX, X, aY, w, aZ, D, a0, Y, a1, a2, Z, E int32
	var a3, a4, a5, a6, a7, a8, cp, a9, l, cq, F, x, aa, ab, ac, ba int32
	var cr, bb, ad, ae, bc, cs, ct, af, cu, bd, be, bf, ag, ah, ai, bg int32
	var bh, bi, bj, n, G, bk, y, s, bl, cv, bm, z, bn, bo, A, B int32
	var cw, aj, ak, H, al, am, h, I, t, cx, cy, an, bp, cz, cA, bq int32
	var cB, br, ao, J, e, bs, ap, bt, bu, bv, o, aq, bw, bx, by, ar int32
	var bz, C, bA, K, bB, as, bC, bD, at, L, bE, bF, bG, bH, bI, bJ int32
	var cC, bK, p, cD, au, av, u, q, cE, aw, ax, cF, ay, bL, cG, bM int32
	var bN, bO, bP, N, bQ, cH, cI, bR, cJ, bS, bT, bU, bV, bW, az, O int32
	var aA, aB, aC, cK, bX, cL, cM, aD, aE, aF, aG, aH, cN, bY, P, Q int32
	var v, R, S, cO, cP, cQ, cR, cS, cT, cU, cV, cW, i, cX, cY, cZ int32
	r = 0
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	aI = l0
	d = l1
	c = l2
	f = l3
	T = r
	aJ = r
	aK = r
	aL = r
	aM = r
	aN = r
m:
	ce = m.G1
	if ce == 2 {
		goto n
	}
	aO = r
o:
	cl = m.G1
	if cl == 0 {
		goto p
	}
	U = aJ
	j = aN
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	bg = T
	bh = U
	bi = aK
	bj = aL
s:
	n = aI
	G = bg
	bk = bh
	y = bi
	s = bj
	bl = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto u
	}
	am = G
	h = bk
	I = y
	t = bl
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	az = n
	O = am
	aA = I
	aB = s
	aC = t
x:
	cK = m.G1
	bX = 0
	if base.B2i32(cK == bX)|base.B2i32(aO == bX) != 0 {
		goto y
	}
z:
	cM = m.G1
	if cM == 0 {
		goto c
	}
	aD = az
	aE = O
	aF = aA
	aG = aB
	aH = aC
f:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	bY = aG
B:
	P = aD
	Q = aE
	v = aF
	R = bY
	S = aH
d:
	cO = m.G1
	if cO == 0 {
		goto C
	}
c:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 40
	b3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = b4
	d = cd
	c = b5
	f = b6
	T = b7
	aJ = b8
	aK = b9
	aL = ca
	aM = cb
	aN = cc
	goto m
F:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = j
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 40
	m.StepsLeft = b
	return
n:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aO = ck
	goto o
p:
	cm = m.G0
	aP = cm - 16
	m.G0 = aP
	U = base.B2i32(f <= 0)
	j = aP
	goto q
r:
	if U != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	co = base.B2i32(aQ != 2)
	if aQ != 2 {
		ag = T
		ah = co
		ai = 0
		goto g
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	V = aR & 255
	if 0 <= aR {
		goto G
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aT = aS & 255
	if 0 <= aS {
		goto H
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aU {
		goto I
	}
	k = j + 8
	W = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= W {
		goto J
	}
	aV = 255
	aW = W & aV
	aX = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	X = aX & aV
	if 0 <= aX {
		goto K
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	w = (aY&127 | aW<<14) & 2080895
	if 0 <= aY {
		goto L
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	D = (X<<14 | aZ&127) & 2080895
	if 0 <= aZ {
		goto M
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Y = a0 | w<<14
	a1 = base.I32_extend8_s(a0)
	if 0 <= a1 {
		goto N
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	Z = a2&255 | D<<14
	E = D | w<<7
	if 0 <= a2 {
		goto O
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	a4 = a3&255 | Y<<14
	if 0 <= a3 {
		goto P
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	a7 = a6&255 | Z<<14
	a8 = a4 & 2080895
	if 0 <= a6 {
		goto Q
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a9 = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a7<<8&532709120|(cp|a8<<(uint(a9)%32))) | base.I64_extend_i32_u(int32(uint32(a1)>>3)&a9|E<<4)<<32
	l = 9
a:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = cq & 2147483647
	x = l
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab <= 0 {
		be = aa
		bf = ab
		goto h
	}
	ac = aa + 4
	ba = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cr != F {
		goto S
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	ct = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*uint8)(unsafe.Add(a, uint32(cs+ct))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bd = cu + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bd
	ag = af
	ah = bd
	ai = x
g:
	bg = ag
	bh = ah
	bi = ai
	bj = 0
	goto s
G:
	F = V
	x = 1
	goto e
H:
	F = aT | V<<7&16256
	x = 2
	goto e
I:
	F = V<<14&2080768 | aT<<7&16256 | aU
	x = 3
	goto e
J:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(W) & 255
	l = 1
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aW<<7&16256 | X)
	l = 2
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(w | X<<7&16256)
	l = 3
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(D | w<<7)
	l = 4
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Y|D<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	l = 5
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Z|Y<<7&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	l = 6
	goto a
P:
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a4&-266354561|Z<<(uint(a5)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>11))<<32
	l = a5
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(a7&-266354561|a8<<7) | base.I64_extend_i32_u(int32(uint32(E)>>4))<<32
	l = 8
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ag = be
	ah = bf
	ai = x
	goto g
S:
	bb = ac + 4
	ad = ba - 1
	if ad != 0 {
		ac = bb
		ba = ad
		goto R
	}
	be = bb
	bf = ad
	goto h
u:
	if f <= y {
		goto T
	}
	bm = G
	z = y
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+z))))
	bo = base.B2i32(bn == 1)
	if bn == 1 {
		ak = bm
		H = z
		al = bo
		goto i
	}
	A = z
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + 1
	cw = int32(*(*int8)(unsafe.Add(a, uint32(c+A))))
	if 0 <= cw {
		aj = A
		goto W
	}
	if A < z+8 {
		A = B
		goto V
	}
	aj = B
W:
	if B < f {
		bm = aj
		z = B
		goto U
	}
	ak = aj
	H = B
	al = bo
i:
	am = ak
	h = H
	I = base.B2i32(f < H)
	t = al
	goto v
T:
	ak = G
	H = y
	al = 0
	goto i
w:
	if I != 0 {
		bS = I
		bT = s
		bU = t
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cy != 0 {
		goto X
	}
	ao = am
Y:
	if t == 0 {
		goto Z
	}
	J = h + 1
	if f <= J {
		goto aa
	}
	e = c + J
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ap = bs & 255
	if 0 <= bs {
		goto ab
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bu = bt & 255
	if 0 <= bt {
		goto ac
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= bv {
		goto ad
	}
	o = j + 8
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aq {
		goto ae
	}
	bw = 255
	bx = aq & bw
	by = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ar = by & bw
	if 0 <= by {
		goto af
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	C = (bz&127 | bx<<14) & 2080895
	if 0 <= bz {
		goto ag
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	K = (ar<<14 | bA&127) & 2080895
	if 0 <= bA {
		goto ah
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	as = bB | C<<14
	bC = base.I32_extend8_s(bB)
	if 0 <= bC {
		goto ai
	}
	bD = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	at = bD&255 | K<<14
	L = K | C<<7
	if 0 <= bD {
		goto aj
	}
	bE = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bF = bE&255 | as<<14
	if 0 <= bE {
		goto ak
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bI = bH&255 | at<<14
	bJ = bF & 2080895
	if 0 <= bH {
		goto al
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bK = 15
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bI<<8&532709120|(cC|bJ<<(uint(bK)%32))) | base.I64_extend_i32_u(int32(uint32(bC)>>3)&bK|L<<4)<<32
	p = 9
b:
	cD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = p
	av = cD & 2147483647
k:
	u = av
	q = au + J
am:
	cE = base.B2i32(f < q)
	if f < q {
		bS = q
		bT = cE
		bU = u
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	cF = base.B2i32(ax <= 0)
	if ax <= 0 {
		aD = n
		aE = aw
		aF = q
		aG = cF
		aH = u
		goto f
	}
	ay = aw + 4
	bL = ax
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cG != u {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	N = q - h
	if N != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = cJ + N
	P = n
	Q = N
	v = q
	R = q
	S = u
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 267
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	az = bW
	O = bV
	aA = bS
	aB = bT
	aC = bU
	goto x
X:
	an = h - s
	if an != 0 {
		goto ar
	}
as:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = cB + an
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = br
	ao = br
	goto Y
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = *(*int32)(unsafe.Add(a, uint32(bp)))
	cA = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	base.MemoryCopy(m, cz+cA, c+s, an)
	goto as
Z:
	P = n
	Q = ao
	v = h
	R = s
	S = t
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	P = n
	Q = ao
	v = J
	R = h
	S = t
	goto d
ab:
	u = ap
	q = h + 2
	goto am
ac:
	au = 2
	av = bu | ap<<7&16256
	goto k
ad:
	au = 3
	av = bu<<7&16256 | ap<<14&2080768 | bv
	goto k
ae:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aq) & 255
	p = 1
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bx<<7&16256 | ar)
	p = 2
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(C | ar<<7&16256)
	p = 3
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(K | C<<7)
	p = 4
	goto b
ai:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(as|K<<7) | base.I64_extend_i32_u(int32(uint32(C)>>18))<<32
	p = 5
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(at|as<<7&266354560) | base.I64_extend_i32_u(int32(uint32(L)>>18))<<32
	p = 6
	goto b
ak:
	bG = 7
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bF&-266354561|at<<(uint(bG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(L)>>11))<<32
	p = bG
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bI&-266354561|bJ<<7) | base.I64_extend_i32_u(int32(uint32(L)>>4))<<32
	p = 8
	goto b
ao:
	bM = ay + 4
	bN = bL - 1
	bO = 0
	bP = base.B2i32(bN == bO)
	if bP == bO {
		ay = bM
		bL = bN
		goto an
	}
	aD = n
	aE = bM
	aF = q
	aG = bP
	aH = u
	goto f
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	cI = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	base.MemoryCopy(m, cH+cI, c+h, N)
	goto aq
y:
	m.StepsLeft = b - 1
	Fn2848(m, O, 16982033, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto F
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bY = h
	goto B
C:
	cP = base.B2i32(v < f)
	if v < f {
		n = P
		G = Q
		bk = cP
		y = v
		s = R
		bl = S
		goto t
	}
	goto c
D:
	m.G0 = j + 16
	goto E
}
func Fn3035(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cA, cB, cC, cD, cE, L, cF, cG, cH, cI, o, aX, aY, aZ, cJ int32
	var cK, cL, cM, cN, cO, cP, a0, cQ, cR, cS, cT, cU, N, aj, ak, al int32
	var cV, a1, cW, cX, cY, cZ, c0, y, c1, c2, c3, c4, c5, O, a2, am int32
	var an, ao, c6, c7, c8, c9, da, db, dc, ap, dd, de, a3, P, df, a4 int32
	var dg, dh, di, dj, dk, h, dl, dm, dn, do, dp, dq, dr, ds, dt, d int32
	var z, a5, a6, e, j, p, c, g, du, dv, dw, dx, dy, dz, dA, Q int32
	var dB, a7, a8, aq, q, ar, A, a9, as, ba, bb, R, S, bc, bd, dC int32
	var B, r, dD, be, bf, at, s, au, C, bg, av, bh, bi, T, U, bj int32
	var bk, dE, bl, bm, aw, t, ax, D, bn, ay, bo, bp, V, W, bq, br int32
	var dF, bs, bt, bu, bv, k, X, Y, dG, dH, Z, bw, bx, az, aA, dI int32
	var by, bz, dJ, dK, dL, bA, bB, dM, dN, aB, dO, bC, dP, bD, dQ, dR int32
	var bE, bF, dS, dT, aC, dU, bG, dV, dW, dX, bH, aD, bI, dY, aE, dZ int32
	var E, bJ, l, d0, d1, aF, d2, F, d3, d4, u, d5, bK, d6, bL, d7 int32
	var d8, bM, bN, d9, ea, eb, bO, ec, ed, ee, bP, bQ, bR, ef, aG, eg int32
	var G, n, aa, eh, H, bS, bT, ei, ab, aH, ej, bU, bV, bW, bX, aI int32
	var bY, aJ, bZ, b0, ac, b1, ek, b2, b3, b4, b5, b6, el, ad, aK, em int32
	var b7, b8, b9, ca, aL, cb, aM, cc, cd, ae, ce, en, cf, cg, ch, ci int32
	var cj, ck, cl, cm, eo, cn, v, af, I, ag, ep, eq, er, co, es, et int32
	var aN, aO, aP, aQ, aR, eu, ev, ew, ex, ey, ez, i, eA, eB, eC, w int32
	var eD, J, eE, eF, aS, eG, eH, eI, eJ, eK, aT, eL, eM, eN, ah, aU int32
	var cp, eO, eP, eQ, eR, eS, eT, eU, cq, eV, eW, x, eX, cr, eY, eZ int32
	var aV, e0, e1, e2, e3, e4, e5, e6, aW, e7, e8, e9, cs, ct, fa, cu int32
	var cv, fb, cw, cx, fc, fd, fe, ff, fg, fh, K, fi, fj, fk, cy, fl int32
	var cz, fm, fn, fo, fp, fq, fr, fs, ai, ft, fu, fv int32
	f = 0
	cA = m.G1
	if cA == 2 {
		goto t
	}
	o = l0
	aX = f
	aY = f
	aZ = f
u:
	cJ = m.G1
	if cJ == 2 {
		goto v
	}
	a0 = f
w:
	cQ = m.G1
	if cQ == 0 {
		goto x
	}
	N = o
	aj = aX
	ak = aY
	al = aZ
y:
	cV = m.G1
	a1 = 0
	if base.B2i32(cV == a1)|base.B2i32(a0 == a1) != 0 {
		goto z
	}
	cz = N
A:
	fm = m.G1
	if fm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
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
	o = cF
	aX = cI
	aY = cG
	aZ = cH
	goto u
C:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	m.StepsLeft = b
	return 0
v:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a0 = cP
	goto w
x:
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	N = cU
	aj = cT
	ak = cR
	al = cS
	goto y
z:
	cW = m.G1
	if cW == 2 {
		goto D
	}
	O = N
	a2 = f
	am = ak
	an = al
	ao = aj
E:
	c6 = m.G1
	if c6 == 2 {
		goto F
	}
	ap = f
G:
	dd = m.G1
	if dd == 0 {
		goto H
	}
	P = a2
I:
	df = m.G1
	a4 = 0
	if base.B2i32(df == a4)|base.B2i32(ap == a4) != 0 {
		goto J
	}
	J = O
K:
	eE = m.G1
	if eE|J != 0 {
		goto L
	}
	cv = 0
M:
	fb = m.G1
	if fb == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fl = m.G1
	if fl == 1 {
		goto C
	}
	cz = cy
	goto A
D:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 20
	c0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	O = c5
	a2 = c3
	am = c1
	an = c4
	ao = c2
	goto E
k:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = cx
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = P
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 20
	cy = 0
	goto j
F:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ap = dc
	goto G
H:
	de = m.G0
	a3 = de - 32
	m.G0 = a3
	P = a3
	goto I
J:
	dg = m.G1
	if dg == 2 {
		goto O
	}
	d = am
	z = f
	a5 = f
	a6 = f
	e = ao
	j = an
	p = O
	c = P
	g = 30
P:
	du = m.G1
	if du == 2 {
		goto Q
	}
	Q = f
R:
	dB = m.G1
	if dB == 0 {
		goto S
	}
	B = a5
	r = a6
T:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	bv = f
	k = z
	X = B
	Y = r
V:
	dG = m.G1
	if dG == 0 {
		goto W
	}
	az = X
	aA = Y
X:
	dI = m.G1
	by = 0
	if base.B2i32(dI == by)|base.B2i32(Q == by) != 0 {
		goto Y
	}
	aE = d
Z:
	dZ = m.G1
	if dZ == 0 {
		w = aE
		goto a
	}
	E = aE
	bJ = az
	l = aA
aa:
	d0 = m.G1
	if d0 == 0 {
		goto ab
	}
	aF = bJ
ac:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(Q == 1) != 0 {
		goto ad
	}
	aG = E
ae:
	eg = m.G1
	if eg == 0 {
		w = aG
		goto a
	}
	G = aG
	n = aF
	aa = l
b:
	eh = m.G1
	if eh == 0 {
		goto af
	}
	ci = k
ag:
	cj = G
	ck = ci
	cl = n
	cm = aa
ah:
	eo = m.G1
	if eo != 0 {
		goto ai
	}
	cn = 1630
aj:
	v = cj
	af = ck
	I = cn
	ag = cm
c:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(Q == 2) != 0 {
		goto ak
	}
	co = v
al:
	es = m.G1
	if es == 0 {
		w = co
		goto a
	}
d:
	et = m.G1
	if et == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	eD = m.G1
	if eD == 1 {
		cw = O
		cx = 0
		goto k
	}
	J = w
	goto K
O:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 36
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	do = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+32))
	d = dl
	z = dt
	a5 = dr
	a6 = ds
	e = dn
	j = dm
	p = do
	c = dp
	g = dq
	goto P
e:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aO
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 36
	w = 0
	goto a
Q:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	Q = dA
	goto R
S:
	if e == 0 {
		goto an
	}
	a7 = 16980940
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 == 0 {
		goto ao
	}
	aq = d + 1
	q = a7
	ar = 3
	A = a8
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if A != a9 {
		R = q
		S = A
		goto f
	}
	if a9 == 0 {
		R = q
		S = A
		goto f
	}
	if ar == 0 {
		R = q
		S = A
		goto f
	}
	as = 1
	ba = q + as
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bb != 0 {
		aq = aq + as
		q = ba
		ar = ar - as
		A = bb
		goto ap
	}
	R = ba
	S = 0
f:
	bc = R
	bd = S
aq:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	B = 1627
	r = base.B2i32(bd-dC == 0)
	goto T
an:
	*(*int32)(unsafe.Add(a, _consts[58])) = 28
	w = 0
	goto a
ao:
	bc = a7
	bd = 0
	goto aq
U:
	if r != 0 {
		v = d
		af = z
		I = B
		ag = r
		goto c
	}
	be = 16980935
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bf == 0 {
		goto ar
	}
	at = d + 1
	s = be
	au = 3
	C = bf
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if C != bg {
		T = s
		U = C
		goto g
	}
	if bg == 0 {
		T = s
		U = C
		goto g
	}
	if au == 0 {
		T = s
		U = C
		goto g
	}
	av = 1
	bh = s + av
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bi != 0 {
		at = at + av
		s = bh
		au = au - av
		C = bi
		goto as
	}
	T = bh
	U = 0
g:
	bj = T
	bk = U
at:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk-dE == 0 {
		v = d
		af = z
		I = B
		ag = r
		goto c
	}
	bl = 16980886
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bm == 0 {
		goto au
	}
	aw = d + 1
	t = bl
	ax = 3
	D = bm
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if D != bn {
		V = t
		W = D
		goto h
	}
	if bn == 0 {
		V = t
		W = D
		goto h
	}
	if ax == 0 {
		V = t
		W = D
		goto h
	}
	ay = 1
	bo = t + ay
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bp != 0 {
		aw = aw + ay
		t = bo
		ax = ax - ay
		D = bp
		goto av
	}
	V = bo
	W = 0
h:
	bq = V
	br = W
aw:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if br-dF == 0 {
		v = d
		af = z
		I = B
		ag = r
		goto c
	}
	bs = 36
	bt = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	bu = bt & 255
	bv = base.B2i32(bu != bs)
	k = bu
	X = bs
	Y = bt
	goto V
ar:
	bj = be
	bk = 0
	goto at
au:
	bq = bl
	br = 0
	goto aw
W:
	if bv != 0 {
		E = d
		bJ = X
		l = Y
		goto aa
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dH != 49 {
		G = d
		n = X
		aa = Y
		goto b
	}
	Z = 36
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bx = base.B2i32(bw != Z)
	if bw != Z {
		G = d
		n = Z
		aa = bx
		goto b
	}
	az = Z
	aA = bx
	goto X
Y:
	if p < 3 {
		goto l
	}
	if g < 8 {
		goto l
	}
	if j != 1000 {
		goto ax
	}
	bz = 0
ay:
	if bz != 0 {
		goto m
	}
	dJ = 36
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(dJ)
	dK = 12580
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dK)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(dM)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>2))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(dN)
	aB = 63
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bA&aB)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(dO)
	bC = dL << 8
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB<<16|bC)>>12)&aB)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(dP)
	bD = 6
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC|bA)>>(uint(bD)%32))&aB)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dQ)
	if uint32(p) < uint32(bD) {
		aD = c
		goto i
	}
	if uint32(g) < 12 {
		aD = c
		goto i
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(dS)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF)>>2))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(dT)
	aC = 63
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bE&aC)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(dU)
	bG = dR << 8
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF<<16|bG)>>12)&aC)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG|bE)>>6)&aC)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(dW)
	bI = c
az:
	dY = m.G1
	if dY == 1 {
		aN = d
		aO = k
		aP = az
		aQ = aA
		aR = 0
		goto e
	}
	aE = bI
	goto Z
i:
	bI = aD
	goto az
n:
	if g < 8 {
		goto aA
	}
	bH = 28
aB:
	*(*int32)(unsafe.Add(a, _consts[58])) = bH
	aD = 0
	goto i
m:
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dX)
	goto n
l:
	if g <= 0 {
		goto n
	}
	goto m
ax:
	bz = j
	goto ay
aA:
	bH = 68
	goto aB
ab:
	d1 = base.B2i32(k == 0)
	if k == 0 {
		cj = E
		ck = k
		cl = d1
		cm = l
		goto ah
	}
	if k != 95 {
		G = E
		n = l
		aa = l
		goto b
	}
	aF = l
	goto ac
ad:
	if p < 3 {
		goto o
	}
	if g < 10 {
		goto o
	}
	if j != 0 {
		goto aC
	}
	F = 725
aD:
	d3 = 95
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d3)
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>18))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(d4)
	u = 63
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(F&u)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(d5)
	bK = 12
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(bK)%32))&u)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(d6)
	bL = 6
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(bL)%32))&u)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(d7)
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(d9)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bN)>>2))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ea)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bM&u)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(eb)
	bO = d8 << 8
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bN<<16|bO)>>(uint(bK)%32))&u)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bM|bO)>>(uint(bL)%32))&u)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(ed)
	bQ = c
aE:
	bR = 1
	ef = m.G1
	if ef == bR {
		aN = E
		aO = k
		aP = aF
		aQ = l
		aR = bR
		goto e
	}
	aG = bQ
	goto ae
p:
	if g < 10 {
		goto aF
	}
	bP = 28
aG:
	*(*int32)(unsafe.Add(a, _consts[58])) = bP
	bQ = 0
	goto aE
q:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ee)
	goto p
aC:
	if j&-16777215 != 1 {
		goto q
	}
	F = j
	goto aD
o:
	if g <= 0 {
		goto p
	}
	goto q
aF:
	bP = 68
	goto aG
af:
	H = int32(*(*int8)(unsafe.Add(a, uint32(G)+1)))
	if H == 0 {
		goto d
	}
	bS = 17964272
	bT = 64
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if ei == n&255 {
		bY = bS
		aJ = bT
		goto aH
	}
	ab = bS
	aH = bT
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	bU = ej ^ n&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		bZ = ab
		b0 = aH
		goto aJ
	}
	bW = 4
	bX = ab + bW
	aI = aH - bW
	if 3 < uint32(aI) {
		ab = bX
		aH = aI
		goto aI
	}
	bY = bX
	aJ = aI
aH:
	if aJ == 0 {
		goto aK
	}
	bZ = bY
	b0 = aJ
aJ:
	ac = bZ
	b1 = b0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if n&255 == ek {
		goto aM
	}
	b2 = 1
	b3 = b1 - b2
	if b3 != 0 {
		ac = ac + b2
		b1 = b3
		goto aL
	}
aK:
	b4 = 0
aN:
	if b4 == 0 {
		goto d
	}
	b5 = 17964272
	b6 = 64
	el = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if el == H&255 {
		cb = b5
		aM = b6
		goto aO
	}
	ad = b5
	aK = b6
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(ad)))
	b7 = em ^ H&255*16843009
	b8 = -2139062144
	if (16843008-b7|b7)&b8 != b8 {
		cc = ad
		cd = aK
		goto aQ
	}
	b9 = 4
	ca = ad + b9
	aL = aK - b9
	if 3 < uint32(aL) {
		ad = ca
		aK = aL
		goto aP
	}
	cb = ca
	aM = aL
aO:
	if aM == 0 {
		goto aR
	}
	cc = cb
	cd = aM
aQ:
	ae = cc
	ce = cd
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if H&255 == en {
		goto aT
	}
	cf = 1
	cg = ce - cf
	if cg != 0 {
		ae = ae + cf
		ce = cg
		goto aS
	}
aR:
	ch = 0
aU:
	if ch == 0 {
		goto d
	}
	ci = H
	goto ag
aM:
	b4 = ac
	goto aN
aT:
	ch = ae
	goto aU
ai:
	cn = cl
	goto aj
ak:
	m.StepsLeft = b - 1
	eq = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v, j, e, p, c, g)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		aN = v
		aO = af
		aP = I
		aQ = ag
		aR = 2
		goto e
	}
	co = eq
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[58])) = 28
	w = 0
	goto a
L:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(ap == 1) != 0 {
		goto aV
	}
	cu = J
aW:
	cv = cu
	goto M
aV:
	aS = 0
	eG = m.G1
	if eG == 2 {
		goto aX
	}
	ah = J
	aU = aS
	cp = aS
aY:
	eO = m.G1
	if eO == 2 {
		goto aZ
	}
	cq = aS
a0:
	eV = m.G1
	if eV == 0 {
		goto a1
	}
	x = cp
a2:
	eX = m.G1
	cr = 0
	if base.B2i32(eX == cr)|base.B2i32(cq == cr) != 0 {
		goto a3
	}
	aV = aU
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ct = 1
	fa = m.G1
	if fa == ct {
		cw = J
		cx = ct
		goto k
	}
	cu = cs
	goto aW
aX:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	eM = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ah = eL
	aU = eN
	cp = eM
	goto aY
a6:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ah
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aU
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	cs = 0
	goto r
aZ:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cq = eU
	goto a0
a1:
	m.StepsLeft = b - 1
	eW = Fn9840(m, ah)
	a = m.M
	b = m.StepsLeft
	x = eW + 1
	goto a2
a3:
	m.StepsLeft = b - 1
	eY = Fn4592(m, x)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto a6
	}
	aV = eY
	goto a4
a5:
	if x == 0 {
		goto s
	}
	if x == 0 {
		goto s
	}
	base.MemoryCopy(m, aV, ah, x)
s:
	cs = aV
	goto r
N:
	m.G0 = P + 32
	cy = cv
	goto j
B:
	m.StepsLeft = b
	return cz
}
func Fn3082(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bt, bu, bv, bw, bx, k, by, bz, bA, bB, bC, bD, b, d, z int32
	var aw, ax, g, bE, bF, bG, bH, bI, bJ, bK, f, bL, bM, ay, e, I int32
	var bN, l, bO, J, K, L, bP, az, bQ, aA, bR, bS, bT, aB, n, bU int32
	var o, bV, aC, bW, bX, bY, aD, aE, ad, aF, aG, aH, ae, af, aI, p int32
	var aJ, aK, aL, aM, ag, aN, aO, aP, N, O, P, bZ, b0, aQ, b1, b2 int32
	var j, q, aR, b3, h, b4, b5, b6, ah, aS, ai, aT, aU, aV, aj, ak int32
	var aW, r, aX, aY, aZ, a0, al, a1, a2, a3, a4, a5, a6, s, t, i int32
	var b7, a7, b8, am, Q, an, b9, a8, A, B, C, ca, cb, cc, ao, a9 int32
	var ba, cd, bb, bc, R, u, ap, ce, aq, bd, S, ar, cf, be, bf, bg int32
	var v, D, E, w, F, G, H, cg, bh, bi, as, bj, bk, bl, bm, ch int32
	var bn, ci, cj, ck, cl, cm, bo, cn, co, at, bp, cp, cq, cr, cs, ct int32
	var cu, cv, bq, cw, cx, T, cy, au, av, cz, br, cA, cB, cC, cD, cE int32
	var cF, cG, cH, bs, cI, cJ, cK, cL, cM, U, V, W, X, Y, Z, aa int32
	var cN, cO, cP, cQ, cR, cS, x, cT, cU, cV int32
	var ab, ac int64
	_ = b0
	y = 0
	bt = m.G1
	if bt == 2 {
		goto e
	}
	b = l0
	d = l1
	z = y
	aw = y
	ax = y
	g = y
f:
	bE = m.G1
	if bE == 2 {
		goto g
	}
	f = y
h:
	bL = m.G1
	if bL == 0 {
		goto i
	}
	e = aw
	I = ax
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	l = I
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	K = z
	L = l
n:
	bP = m.G1
	if L != 0 {
		goto o
	}
	az = 1
p:
	if az != 0 {
		goto q
	}
	n = K
r:
	bU = m.G1
	if bU != 0 {
		goto s
	}
	o = n & 4096
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	N = n
	O = o
	P = g
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	b2 = m.G1
	if b2 == 0 {
		s = N
		t = O
		i = P
		goto a
	}
	j = N
	q = O
	aR = P
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	a4 = j
	a5 = q
	a6 = aR
A:
	s = a4
	t = a5
	i = a6
a:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	A = s
	B = t
	C = i
d:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ao = A
	a9 = B
	ba = C
F:
	cd = m.G1
	if cd != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	bb = b + 12
	bc = int32(uint32(ao)>>15) & 127
H:
	R = a9
	u = bb
	ap = bc
I:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	bf = d
	bg = ap
K:
	v = b
	D = bf
	E = bg
	w = e
	F = R
	G = u
	H = f
b:
	cg = m.G1
	if cg == 0 {
		goto L
	}
	bh = v
	bi = D
	as = E
	bj = w
	bk = F
	bl = G
	bm = H
M:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(bm == 3) != 0 {
		goto N
	}
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b = by
	d = bz
	z = bA
	aw = bD
	ax = bB
	g = bC
	goto f
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aa
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = X
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = c
	return 0
g:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto h
i:
	bM = m.G0
	ay = bM - 16
	m.G0 = ay
	e = ay
	I = base.B2i32(d <= 0)
	goto j
k:
	if I != 0 {
		v = b
		D = d
		E = z
		w = e
		F = I
		G = g
		H = f
		goto b
	}
	l = base.B2i32(b == 0)
	goto l
m:
	if l != 0 {
		A = z
		B = l
		C = g
		goto d
	}
	if b&3 != 0 {
		A = z
		B = l
		C = g
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&2048 != 0 {
		A = J
		B = l
		C = g
		goto d
	}
	K = J
	L = base.B2i32(J&16415 != 16389)
	goto n
o:
	az = bP
	goto p
q:
	bQ = m.G1
	aA = 0
	if base.B2i32(bQ == aA)|base.B2i32(f == aA) != 0 {
		goto Q
	}
R:
	bS = m.G1
	if bS != 0 {
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = bT
T:
	n = aB
	goto r
Q:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		U = b
		V = d
		W = K
		X = e
		Y = L
		Z = g
		aa = 0
		goto c
	}
	goto R
S:
	aB = K
	goto T
s:
	o = L
	goto t
u:
	if o != 0 {
		j = n
		q = o
		aR = g
		goto y
	}
	if n&8192 != 0 {
		ao = n
		a9 = o
		ba = g
		goto F
	}
	aC = b + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bW < 16 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aE = d & 7
	if aE == 0 {
		goto V
	}
	ad = aD
	aF = aE
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	aG = ad + 4
	aH = aF - 1
	if aH != 0 {
		ad = aG
		aF = aH
		goto W
	}
	ae = aG
	af = d & -8
X:
	aI = base.B2i32(uint32(d) < 8)
	if aI == 0 {
		goto Y
	}
	aN = ae
	aO = af
	aP = aI
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	N = aN
	O = aO
	P = aP
	goto v
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	bX = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	R = o
	u = bX
	ap = bY
	goto I
V:
	ae = aD
	af = d
	goto X
Y:
	p = ae
	aJ = af
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = ab
	*(*int64)(unsafe.Add(a, uint32(p+24))) = ab
	*(*int64)(unsafe.Add(a, uint32(p+16))) = ab
	aK = 8
	aL = p + aK
	*(*int64)(unsafe.Add(a, uint32(aL))) = ab
	aM = p + 32
	ag = aJ - aK
	if ag != 0 {
		p = aM
		aJ = ag
		goto aa
	}
	aN = aM
	aO = ag
	aP = aL
	goto Z
w:
	m.StepsLeft = c - 1
	b0 = Fn3083(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = 1
	b1 = m.G1
	if b1 == aQ {
		U = b
		V = d
		W = N
		X = e
		Y = O
		Z = P
		aa = aQ
		goto c
	}
	goto x
z:
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h == 0 {
		s = j
		t = q
		i = h
		goto a
	}
	if h&3 != 0 {
		s = j
		t = q
		i = h
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b4&8 != 0 {
		s = j
		t = q
		i = h
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if b5 != 1 {
		s = j
		t = q
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if j&8192 != 0 {
		goto ab
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ah = b6
ac:
	aS = d & 7
	if aS == 0 {
		goto ad
	}
	ai = ah
	aT = aS
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 2
	aU = ai + 4
	aV = aT - 1
	if aV != 0 {
		ai = aU
		aT = aV
		goto ae
	}
	aj = aU
	ak = d & -8
af:
	aW = base.B2i32(uint32(d) < 8)
	if aW == 0 {
		goto ag
	}
	a1 = aj
	a2 = ak
	a3 = aW
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	a4 = a1
	a5 = a2
	a6 = a3
	goto A
ab:
	ah = b + 12
	goto ac
ad:
	aj = ah
	ak = d
	goto af
ag:
	r = aj
	aX = ak
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = 8589934594
	*(*int64)(unsafe.Add(a, uint32(r))) = ac
	*(*int64)(unsafe.Add(a, uint32(r+24))) = ac
	*(*int64)(unsafe.Add(a, uint32(r+16))) = ac
	aY = 8
	aZ = r + aY
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ac
	a0 = r + 32
	al = aX - aY
	if al != 0 {
		r = a0
		aX = al
		goto ai
	}
	a1 = a0
	a2 = al
	a3 = aZ
	goto ah
B:
	a7 = b + 20
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	am = b8 + d<<2
	*(*int32)(unsafe.Add(a, uint32(a7))) = am
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q&8192 == 0 {
		an = b + 12
		b9 = *(*int32)(unsafe.Add(a, uint32(an)))
		a8 = b9 - d
		*(*int32)(unsafe.Add(a, uint32(an))) = a8
		v = b
		D = a8
		E = an
		w = e
		F = am
		G = i
		H = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&4161536 - d<<15 | Q&-4161537
	v = b
	D = d
	E = Q
	w = e
	F = am
	G = i
	H = f
	goto b
C:
	m.StepsLeft = c - 1
	Fn4103(m, b)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		U = b
		V = d
		W = A
		X = e
		Y = B
		Z = C
		aa = 2
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bb = ba
	bc = ao
	goto H
J:
	aq = ap - d
	if 1073741824 <= uint32(aq) {
		bh = b
		bi = d
		as = aq
		bj = e
		bk = R
		bl = u
		bm = f
		goto M
	}
	bd = aq << 2
	if bd != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S&8192 != 0 {
		goto al
	}
	ar = b + 12
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	be = cf - d
	*(*int32)(unsafe.Add(a, uint32(ar))) = be
	bf = be
	bg = ar
	goto K
aj:
	base.MemoryCopy(m, u, u+d<<2, bd)
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = S&4161536 - d<<15 | S&-4161537
	v = b
	D = d
	E = S
	w = e
	F = R
	G = u
	H = f
	goto b
L:
	m.G0 = w + 16
	m.StepsLeft = c
	return v
N:
	bn = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	at = 4
	bp = bn
an:
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	bq = bn
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	au = at
	av = bp
ar:
	cz = m.G1
	br = 0
	if base.B2i32(cz == br)|base.B2i32(bq == br) != 0 {
		goto as
	}
at:
	cB = m.G1
	if cB == 0 {
		goto au
	}
av:
	cL = m.G1
	if cL == 1 {
		U = bh
		V = bi
		W = as
		X = bj
		Y = bk
		Z = bl
		aa = 3
		goto c
	}
	goto O
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(bo)))
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	at = cn
	bp = co
	goto an
aw:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = au
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = av
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto av
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	bq = cv
	goto ap
aq:
	cx = m.G0
	T = cx - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T))) = at
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = as
	cy = *(*int32)(unsafe.Add(a, _consts[34]))
	au = cy
	av = T
	goto ar
as:
	m.StepsLeft = c - 1
	Fn3993(m, au, 16959708, av)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3083(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, b, ax, ay, az, W, aA, aB, aC, X, Y, bK, bL, bM, bN, bO int32
	var bP, bQ, t, bR, bS, aD, aE, Z, h, l, bT, bU, aF, aG, bV, aa int32
	var aH, aI, bW, bX, bY, aJ, aK, bZ, y, aL, aM, b0, aN, aO, z, ab int32
	var ac, i, j, b1, aP, A, b2, b3, b4, b5, b6, o, b7, b8, b9, ca int32
	var cb, cc, ad, B, C, D, aQ, aR, cd, ce, cf, cg, ch, ci, cj, ae int32
	var ck, cl, af, aS, cm, cn, co, E, F, ag, cp, aT, aU, cq, cr, k int32
	var cs, ct, aV, G, H, ah, cu, aW, aX, aY, cv, aZ, a0, a1, a2, cw int32
	var a3, cx, cy, a4, a5, a6, a7, cz, cA, cB, cC, cD, cE, p, cF, cG int32
	var cH, a8, cI, c, cJ, ai, a9, ba, bb, bc, cK, cL, u, q, aj, v int32
	var w, cM, I, cN, cO, bd, cP, r, cQ, cR, cS, be, x, cT, cU, cV int32
	var cW, bf, bg, cX, bh, cY, bi, bj, cZ, ak, bk, al, J, c0, am, bl int32
	var K, an, bm, bn, ao, ap, aq, ar, s, bo, bp, bq, as, L, N, at int32
	var c1, au, c2, br, av, aw, c3, bs, bt, bu, c4, c5, n, c6, O, P int32
	var Q, R, S, T, U, c7, c8, c9, da, db, dc, g, dd, de, df int32
	var V int64
	e = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	b = l0
	ax = e
	ay = e
	az = e
	W = e
	aA = e
	aB = e
	aC = e
	X = e
	Y = e
i:
	bK = m.G1
	if bK == 2 {
		goto j
	}
	t = e
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	Z = ax
	h = ay
	l = aA
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	z = Z
	ab = h
	ac = az
	i = aB
	j = aC
o:
	b1 = m.G1
	aP = 0
	if base.B2i32(b1 == aP)|base.B2i32(t == aP) != 0 {
		goto p
	}
	c = z
q:
	cJ = m.G1
	if cJ == 0 {
		goto r
	}
	u = ab
	q = ac
	aj = W
	v = X
	w = Y
s:
	cM = m.G1
	if cM == 0 {
		goto t
	}
	I = aj
u:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	r = u
w:
	cQ = m.G1
	if cQ == 0 {
		goto x
	}
	x = I
y:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	bf = r
	bg = x
C:
	cX = m.G1
	if cX == 0 {
		goto D
	}
E:
	bi = bf
	bj = bg
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	bs = bi
	bt = q
	bu = bj
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(t == 3) != 0 {
		goto I
	}
J:
	n = c
a:
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 40
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bA
	ax = bJ
	ay = bB
	az = bC
	W = bD
	aA = bE
	aB = bF
	aC = bG
	X = bH
	Y = bI
	goto i
b:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = U
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 40
	m.StepsLeft = d
	return 0
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	t = bQ
	goto k
l:
	bS = m.G0
	aD = bS - 16
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = base.B2i32(aE&4096 == 0)
	h = aE
	l = aD
	goto m
n:
	if Z == 0 {
		goto L
	}
	if h&16777216 != 0 {
		goto M
	}
	if b == 0 {
		goto N
	}
	aF = b & 3
	if aF|h&2048 != 0 {
		goto O
	}
	if h&8192 != 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = h
	aL = aF
	aM = bZ
Q:
	if y&8192 != 0 {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aN = b0
S:
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aO
	z = aO
	ab = y
	ac = aL
	i = aM
	j = aN
	goto o
L:
	bU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	n = bU
	goto a
M:
	n = b
	goto a
N:
	n = b
	goto a
O:
	n = b
	goto a
P:
	if h&31 == 26 {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aa = bV
U:
	aH = 66584576
	aI = base.B2i32(aa&aH == aH)
	if aI == 0 {
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW+16))))
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = bX - 12
	aK = bY
W:
	y = aK
	aL = aI
	aM = int32(uint32(aJ) >> 2)
	goto Q
T:
	if h&131072 != 0 {
		goto X
	}
	aG = 1610612736
Y:
	aa = aG
	goto U
X:
	aG = 1879048193
	goto Y
V:
	aJ = int32(uint32(aa)>>17) & 508
	aK = h
	goto W
R:
	aN = int32(uint32(y)>>15) & 127
	goto S
p:
	A = 0
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	ad = z
	B = A
	C = 7
	D = 24
	aQ = A
	aR = A
aa:
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	ae = A
ac:
	ck = m.G1
	if ck == 0 {
		goto ad
	}
	E = ad
	F = aQ
	ag = aR
ae:
	cp = m.G1
	aT = 0
	if base.B2i32(cp == aT)|base.B2i32(ae == aT) != 0 {
		goto af
	}
	k = E
ag:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if k&3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G&31 != 26 {
		goto c
	}
	if G&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G & -131078
	aX = G
	aY = aV
ai:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	aZ = aX
	a0 = aY
	a1 = base.B2i32(cv&64 == 0)
aj:
	if a1 != 0 {
		goto ak
	}
	a2 = 1
al:
	if a2 != 0 {
		goto am
	}
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	if cI == 1 {
		O = z
		P = ab
		Q = ac
		R = W
		S = X
		T = Y
		U = 0
		goto b
	}
	c = a8
	goto q
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = b7
	B = cc
	C = b8
	D = b9
	aQ = ca
	aR = cb
	goto aa
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a7
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ag
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	a8 = 0
	goto d
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ae = cj
	goto ac
ad:
	cl = m.G0
	af = cl - 16
	m.G0 = af
	aS = 12
	cm = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+aS)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+328)))
	E = co
	F = af
	ag = af + aS
	goto ae
af:
	aU = 1
	m.StepsLeft = d - 1
	cq = Fn4460(m, E, B, C, aU, D, ag)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == aU {
		a4 = E
		a5 = C
		a6 = D
		a7 = 0
		goto e
	}
	k = cq
	goto ag
ah:
	aZ = C
	a0 = D
	a1 = B
	goto aj
c:
	H = int32(uint32(aV-12) >> 2)
	ah = 127
	cu = base.B2i32(uint32(H) < uint32(ah))
	if uint32(H) < uint32(ah) {
		goto ap
	}
	aW = ah
aq:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aW<<19 | 1610612736
	aX = cu
	aY = H
	goto ai
ap:
	aW = H
	goto aq
ak:
	a2 = cs
	goto al
am:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ae == 1) != 0 {
		goto ar
	}
as:
	goto an
ar:
	m.StepsLeft = d - 1
	Fn4461(m, k)
	a = m.M
	d = m.StepsLeft
	a3 = 1
	cx = m.G1
	if cx == a3 {
		a4 = k
		a5 = aZ
		a6 = a0
		a7 = a3
		goto e
	}
	goto as
ao:
	m.G0 = F + 16
	a8 = k
	goto d
r:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ai
	a9 = c + 12
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	ba = c & 3
	bb = base.B2i32(ba == ai)
	bc = bb & base.B2i32(c != ai)
	if bc != 0 {
		goto at
	}
au:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = base.B2i32(cL&32 == 0)
	q = a9
	aj = bb
	v = ba
	w = bc
	goto s
at:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cK | 16777216
	goto au
t:
	if u != 0 {
		bf = u
		bg = aj
		goto C
	}
	I = c + 20
	goto u
v:
	m.StepsLeft = d - 1
	cO = Fn4537(m, i, 4)
	a = m.M
	d = m.StepsLeft
	bd = 1
	cP = m.G1
	if cP == bd {
		O = c
		P = u
		Q = q
		R = I
		S = v
		T = w
		U = bd
		goto b
	}
	r = cO
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cR&32 != 0 {
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	be = cS
aw:
	x = be
	goto y
av:
	be = b + 12
	goto aw
z:
	m.StepsLeft = d - 1
	Fn3067(m, c, 0, j, x, c)
	a = m.M
	d = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		O = c
		P = r
		Q = q
		R = x
		S = v
		T = w
		U = 2
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW & -4169729
	bi = r
	bj = x
	goto F
D:
	bh = 20
	cY = *(*int32)(unsafe.Add(a, uint32(b+bh)))
	*(*int32)(unsafe.Add(a, uint32(c+bh))) = cY
	goto E
G:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&8192 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	al = ak
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	J = i - j
	if al&8192 == 0 {
		goto az
	}
	am = q
aA:
	if J == 0 {
		L = al
		N = am
		at = J
		goto f
	}
	bl = am + j<<2
	K = J & 7
	if K != 0 {
		goto aB
	}
	ap = bl
	aq = K
	ar = J
aC:
	if 4294967288 < uint32(j-i) {
		L = ap
		N = aq
		at = ar
		goto f
	}
	s = ap
	bo = ar
aD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(s))) = V
	*(*int64)(unsafe.Add(a, uint32(s+24))) = V
	*(*int64)(unsafe.Add(a, uint32(s+16))) = V
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(s+bp))) = V
	bq = s + 32
	as = bo - bp
	if as != 0 {
		s = bq
		bo = as
		goto aD
	}
	L = bq
	N = aq
	at = as
f:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	if w == 0 {
		av = L
		aw = N
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c1&8 != 0 {
		av = L
		aw = N
		goto g
	}
	au = c + 16
	c2 = *(*int32)(unsafe.Add(a, uint32(au)))
	br = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	av = au
	aw = br
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3 | 4096
	if c == 0 {
		n = c
		goto a
	}
	if v != 0 {
		n = c
		goto a
	}
	bs = av
	bt = aw
	bu = at
	goto H
ax:
	bk = ak&-4161537 | i<<15
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	al = bk
	goto ay
az:
	c0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	am = c0
	goto aA
aB:
	an = bl
	bm = K
aE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	bn = an + 4
	ao = bm - 1
	if ao != 0 {
		an = bn
		bm = ao
		goto aE
	}
	ap = bn
	aq = ao
	ar = i - j - K
	goto aC
I:
	m.StepsLeft = d - 1
	Fn4467(m, b, c)
	a = m.M
	d = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		O = c
		P = bs
		Q = bt
		R = bu
		S = v
		T = w
		U = 3
		goto b
	}
	goto J
K:
	m.G0 = l + 16
	m.StepsLeft = d
	return n
}
func Fn3853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bg, bh, bi, bj, bk, y, bl, bm, bn, bo, bp, bq, c, d, aH int32
	var u, v, w, br, bs, bt, bu, bv, bw, bx, e, by, bz, D, aI, bA int32
	var aJ, bB, bC, E, bD, bE, aK, aL, aM, aN, F, ai, q, bF, G, bG int32
	var aO, aj, ak, al, bH, aP, bI, bJ, t, aQ, bK, aR, bL, p, x, bM int32
	var bN, aS, aT, am, H, r, f, s, bO, W, an, ao, bP, bQ, bR, aU int32
	var bS, aV, bT, I, g, X, bU, ap, aq, bV, bW, ar, bX, aW, bY, aX int32
	var as, Y, J, bZ, at, au, b0, b1, av, b2, aY, aZ, aw, Z, K, b3 int32
	var ax, ay, b4, b5, az, b6, a0, aA, aa, L, b7, b8, b9, ca, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, cb, z, N, O, P, Q, cc, cd, ce, ab int32
	var ac, ad, ae, af, cf, cg, ag, ch, ci, cj, a9, aB, aC, aD, aE, aF int32
	var ck, cl, ah, cm, cn, co, A, R, S, T, U, V, cp, cq, cr, ba int32
	var bb, bc, bd, be, bf, cs, ct, aG, cu, cv, cw, h, i, j, k, l int32
	var n, o, cx, cy, cz, cA, cB, cC, B, cD, cE, cF int32
	var cG int64
	C = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	c = l0
	d = l1
	aH = C
	u = C
	v = C
	w = C
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	e = C
l:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto m
	}
	D = base.B2i32(c == d)
n:
	if D != 0 {
		goto o
	}
	aI = 1
p:
	if aI != 0 {
		goto q
	}
	a4 = d
	a5 = D
	a6 = u
	a7 = v
	a8 = w
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	z = a4
	N = a5
	O = a6
	P = a7
	Q = a8
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 7) != 0 {
		goto t
	}
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	ab = z
	ac = N
	ad = O
	ae = P
	af = Q
e:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	ag = c
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 8) != 0 {
		goto y
	}
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	a9 = ag
	aB = ab
	aC = ac
	aD = ad
	aE = ae
	aF = af
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	ah = a9
D:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 9) != 0 {
		goto E
	}
F:
	co = m.G1
	if co == 0 {
		goto G
	}
	A = ah
	R = aB
	S = aC
	T = aD
	U = aE
	V = aF
c:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 10) != 0 {
		goto H
	}
I:
	cr = m.G1
	if cr == 0 {
		goto J
	}
	ba = A
	bb = R
	bc = S
	bd = T
	be = U
	bf = V
K:
	cs = m.G1
	if cs == 0 {
		goto L
	}
	aG = ba
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 11) != 0 {
		goto N
	}
O:
	cw = m.G1
	if cw == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bl
	d = bq
	aH = bm
	u = bn
	v = bo
	w = bp
	goto j
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = o
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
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
	e = bx
	goto l
m:
	D = aH
	goto n
o:
	aI = by
	goto p
q:
	bA = m.G1
	aJ = 0
	if base.B2i32(bA == aJ)|base.B2i32(e == aJ) != 0 {
		goto Q
	}
	E = D
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	aN = E
	F = u
	ai = v
	q = w
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	ak = aN
	al = ai
V:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
X:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	t = ak
	aQ = al
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	am = d
	H = t
	r = F
	f = aQ
	s = q
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	ao = am
ad:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto ae
	}
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	aU = ao
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	g = aU
	X = H
aj:
	bU = m.G1
	if bU == 0 {
		goto ak
	}
	aq = X
al:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
an:
	ar = aq
f:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
	Y = ar
	J = r
ap:
	bZ = m.G1
	if bZ == 0 {
		goto aq
	}
	au = Y
ar:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	av = au
g:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	Z = av
	K = J
av:
	b3 = m.G1
	if b3 == 0 {
		goto aw
	}
	ay = Z
ax:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 5) != 0 {
		goto ay
	}
az:
	az = ay
h:
	b6 = m.G1
	if b6 == 0 {
		goto aA
	}
	aa = az
	L = K
aB:
	b7 = m.G1
	if b7 == 0 {
		goto aC
	}
aD:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 6) != 0 {
		goto aE
	}
d:
	ca = m.G1
	if ca == 0 {
		goto aF
	}
	a3 = g
aG:
	a4 = a3
	a5 = aa
	a6 = L
	a7 = f
	a8 = s
	goto r
Q:
	m.StepsLeft = b - 1
	bB = Fn6070(m, c, d)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = c
		i = d
		j = D
		k = u
		l = v
		n = w
		o = 0
		goto a
	}
	E = bB
	goto R
S:
	if d == 0 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	if d&3 != 0 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 12 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	aK = d + 16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = aL & -2
	aN = aK
	F = aL
	ai = aM
	q = aM
	goto T
U:
	G = ai
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = base.B2i32(G == 17966032)
	if G == 17966032 {
		t = bG
		aQ = G
		goto Z
	}
	aO = G + 52
	aj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aj != 0 {
		G = aj
		goto aH
	}
	ak = aO
	al = aj
	goto V
W:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17966032)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bI = m.G1
	if bI == aP {
		h = c
		i = d
		j = ak
		k = F
		l = al
		n = q
		o = aP
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aR = d + 20
	if F&1 == 0 {
		goto aI
	}
	p = aR
aJ:
	if p == 0 {
		ab = d
		ac = t
		ad = F
		ae = p
		af = q
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x == 10 {
		ab = d
		ac = t
		ad = x
		ae = p
		af = q
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bM != 0 {
		a9 = c
		aB = d
		aC = t
		aD = x
		aE = p
		aF = q
		goto B
	}
	if c == 0 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	if c&3 != 0 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&31 != 12 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aT = aS & -2
	am = aT
	H = aT
	r = x
	f = p
	s = aS
	goto ab
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	p = bL
	goto aJ
ac:
	W = am
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17966032 {
		aU = W
		goto ah
	}
	an = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if an != 0 {
		W = an
		goto aK
	}
	ao = an
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4019(m, H, 17966032)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = c
		i = ao
		j = H
		k = r
		l = f
		n = s
		o = 2
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aV = c + 20
	if s&1 == 0 {
		goto aL
	}
	I = aV
aM:
	if I == 0 {
		ba = c
		bb = I
		bc = H
		bd = r
		be = f
		bf = s
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	g = I
	X = base.B2i32(r == 0)
	goto aj
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	I = bT
	goto aM
ak:
	if X != 0 {
		ar = X
		goto f
	}
	ap = r & 3
	if ap != 0 {
		ar = ap
		goto f
	}
	aq = ap
	goto al
am:
	m.StepsLeft = b - 1
	Fn4467(m, c, r)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = c
		i = g
		j = aq
		k = r
		l = f
		n = s
		o = 3
		goto a
	}
	goto an
ao:
	aW = 4
	bY = *(*int32)(unsafe.Add(a, uint32(f+aW)))
	*(*int32)(unsafe.Add(a, uint32(g+aW))) = bY
	aX = 8
	as = *(*int32)(unsafe.Add(a, uint32(f+aX)))
	*(*int32)(unsafe.Add(a, uint32(g+aX))) = as
	Y = base.B2i32(as == 0)
	J = as
	goto ap
aq:
	if Y != 0 {
		av = Y
		goto g
	}
	at = J & 3
	if at != 0 {
		av = at
		goto g
	}
	au = at
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4467(m, c, J)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = g
		j = au
		k = J
		l = f
		n = s
		o = 4
		goto a
	}
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 42949672970
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aY
	aZ = 32
	aw = *(*int32)(unsafe.Add(a, uint32(f+aZ)))
	*(*int32)(unsafe.Add(a, uint32(g+aZ))) = aw
	Z = base.B2i32(aw == aY)
	K = aw
	goto av
aw:
	if Z != 0 {
		az = Z
		goto h
	}
	ax = K & 3
	if ax != 0 {
		az = ax
		goto h
	}
	ay = ax
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4467(m, c, K)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = g
		j = ay
		k = K
		l = f
		n = s
		o = 5
		goto a
	}
	goto az
aA:
	a0 = 36
	aA = *(*int32)(unsafe.Add(a, uint32(f+a0)))
	*(*int32)(unsafe.Add(a, uint32(g+a0))) = aA
	aa = base.B2i32(aA == 0)
	L = aA
	goto aB
aC:
	if aa != 0 {
		goto d
	}
	if L&3 != 0 {
		goto d
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4467(m, c, L)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = c
		i = g
		j = aa
		k = L
		l = f
		n = s
		o = 6
		goto a
	}
	goto d
aF:
	a1 = 40
	a2 = f + a1
	cG = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(g+a1))) = cG
	a3 = a2
	goto aG
s:
	m.StepsLeft = b
	return c
t:
	m.StepsLeft = b - 1
	Fn4020(m, z, 16823649)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = c
		i = z
		j = N
		k = O
		l = P
		n = Q
		o = 7
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cg = *(*int32)(unsafe.Add(a, _consts[34]))
	ag = cg
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16823612, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = ag
		i = ab
		j = ac
		k = ad
		l = ae
		n = af
		o = 8
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = cl
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16785348, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = ah
		i = aB
		j = aC
		k = aD
		l = aE
		n = aF
		o = 9
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16823649)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		h = A
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 10
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ct = *(*int32)(unsafe.Add(a, _consts[34]))
	aG = ct
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, aG, 16823637, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		h = aG
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = 11
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bq, br, bs, bt, bu, d, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, f, Z, H, am, aO, an, o, k, g, h, i, bG, bH, bI int32
	var bJ, bK, bL, bM, n, bN, bO, aP, ao, aQ, bP, bQ, aa, bR, bS, ap int32
	var aR, bT, aS, bU, bV, ab, bW, aT, bX, aU, aq, aV, bY, bZ, aW, ac int32
	var ad, ae, b0, aX, b1, b2, ar, b3, c, I, aY, J, b4, p, b5, b6 int32
	var aZ, a0, as, K, q, b7, L, a1, at, au, av, b8, a2, b9, ca, a3 int32
	var af, cb, a4, cc, r, N, a5, ag, aw, s, ax, t, cd, a6, ce, cf int32
	var cg, ch, ci, cj, ck, a7, cl, cm, cn, co, cp, cq, cr, a8, cs, ct int32
	var ah, cu, a9, ba, cv, cw, bb, cx, cy, cz, cA, cB, cC, bc, cD, cE int32
	var cF, cG, cH, bd, cI, ai, cJ, be, O, aj, l, bf, P, cK, bg, cL int32
	var cM, bh, cN, ak, cO, bi, cP, cQ, cR, cS, cT, u, cU, cV, cW, cX int32
	var cY, cZ, Q, bj, ay, az, aA, aB, c0, c1, c2, c3, c4, c5, c6, bk int32
	var c7, c8, aC, bl, aD, c9, bm, bn, da, db, bo, dc, dd, de, df, dg int32
	var dh, di, v, dj, dk, dl, bp, dm, aE, dn, R, S, T, U, V, W int32
	var X, Y, do, dp, dq, aF, aG, aH, aI, aJ, aK, aL, aM, dr, ds, aN int32
	var dt, du, dv, al, dw, w, x, y, z, A, B, C, D, E, F, G int32
	var dx, dy, dz, dA, dB, dC, e, dD, dE, dF int32
	j = 0
	bq = m.G1
	if bq == 2 {
		goto g
	}
	f = l0
	Z = l1
	H = l2
	am = j
	aO = j
	an = j
	o = j
	k = j
	g = j
	h = j
	i = j
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	n = j
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	aa = aO
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	ac = am
	ad = aa
	ae = an
n:
	b0 = m.G1
	aX = 0
	if base.B2i32(b0 == aX)|base.B2i32(n == aX) != 0 {
		goto o
	}
	ar = H
p:
	b3 = m.G1
	if b3 == 0 {
		al = ar
		goto b
	}
	c = ar
	I = ac
	aY = ad
	J = ae
q:
	b4 = m.G1
	if b4 != 0 {
		goto r
	}
	p = base.B2i32(c == 0)
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	as = I
	K = p
	q = o
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	au = as
	av = J
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	a3 = au
	af = av
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	ag = a3
	aw = K
	s = af
	ax = q
	t = k
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ai = h
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	be = ag
	O = g
	aj = i
G:
	l = be
	bf = aw
	P = ax
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = m.G1
	if cK == 0 {
		goto I
	}
	ak = bf
J:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
	aE = ak
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	R = l
	S = aE
	T = s
	U = P
	V = t
	W = O
	X = ai
	Y = aj
c:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
O:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	aF = R
	aG = S
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
d:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	aN = f
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(n == 5) != 0 {
		goto S
	}
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	al = c
b:
	dw = m.G1
	if dw == 0 {
		goto V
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
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bv
	Z = bF
	H = bw
	am = bx
	aO = by
	an = bz
	o = bA
	k = bB
	g = bC
	h = bE
	i = bD
	goto h
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = G
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 44
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto j
k:
	bO = m.G0
	aP = 16
	ao = bO - aP
	m.G0 = ao
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn8588(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + aP
	aa = base.B2i32(bQ != 0)
	goto l
m:
	if aa != 0 {
		c = H
		I = am
		aY = aa
		J = an
		goto q
	}
	bS = m.G0
	ap = bS - 16
	m.G0 = ap
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aR
	bT = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	aS = Fn8605(m, bT)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto W
	}
	ab = 0
X:
	m.G0 = ap + 16
	if ab&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bW = Fn7945(m, ab)
	a = m.M
	b = m.StepsLeft
	aT = bW
Z:
	bX = m.G0
	aU = 16
	aq = bX - aU
	m.G0 = aq
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aV
	bY = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	bZ = Fn8587(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + aU
	if 0 < f {
		goto aa
	}
	aW = 2179
ab:
	ac = aT
	ad = aW
	ae = bZ
	goto n
W:
	bU = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+32)))
	ab = bV
	goto X
Y:
	aT = ab<<8 | 14
	goto Z
aa:
	aW = 2178
	goto ab
o:
	m.StepsLeft = b - 1
	b1 = Fn3843(m, H, ac, f, Z, ad, ae)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		w = f
		x = H
		y = ac
		z = ad
		A = ae
		B = o
		C = k
		D = g
		E = h
		F = i
		G = 0
		goto a
	}
	ar = b1
	goto p
r:
	p = aY
	goto s
t:
	if p != 0 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	if c&3 != 0 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&31 != 12 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	as = a0
	K = a0
	q = aZ
	goto u
v:
	L = as
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = base.B2i32(L == 17966772)
	if L == 17966772 {
		a3 = L
		af = a1
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if at != 0 {
		L = at
		goto ac
	}
	au = at
	av = a1
	goto w
x:
	m.StepsLeft = b - 1
	Fn4019(m, K, 17966772)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	b9 = m.G1
	if b9 == a2 {
		w = f
		x = c
		y = au
		z = K
		A = av
		B = q
		C = k
		D = g
		E = h
		F = i
		G = a2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a4 = c + 20
	if q&1 == 0 {
		goto ad
	}
	r = a4
ae:
	if r == 0 {
		aF = r
		aG = K
		aH = af
		aI = q
		aJ = k
		aK = g
		aL = h
		aM = i
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = base.B2i32(N == 10)
	if N == 10 {
		aF = r
		aG = a5
		aH = af
		aI = q
		aJ = N
		aK = g
		aL = h
		aM = i
		goto d
	}
	ag = r
	aw = a5
	s = N + 12
	ax = 0
	t = N
	goto C
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(a4)))
	r = cc
	goto ae
D:
	a6 = 0
	ce = m.G1
	if ce == 2 {
		goto af
	}
	a7 = a6
ag:
	cl = m.G1
	if cl == 2 {
		goto ah
	}
	a8 = a6
ai:
	cs = m.G1
	if cs == 0 {
		goto aj
	}
	ah = a7
ak:
	cu = m.G1
	a9 = 0
	if base.B2i32(cu == a9)|base.B2i32(a8 == a9) != 0 {
		goto al
	}
	bb = ah
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		w = f
		x = c
		y = ag
		z = aw
		A = s
		B = ax
		C = t
		D = g
		E = h
		F = i
		G = 2
		goto a
	}
	ai = bd
	goto E
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a7 = ck
	goto ag
ao:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ba
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + bc
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ah
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + bc
	bd = 0
	goto e
ah:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a8 = cr
	goto ai
aj:
	ct = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = ct
	goto ak
al:
	ba = 0
	m.StepsLeft = b - 1
	cv = Fn6416(m, ah, ba)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ao
	}
	bb = cv
	goto am
an:
	bd = bb
	goto e
F:
	be = 0
	O = ag + 4
	aj = t + 20
	goto G
I:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if bg&8192 == 0 {
		goto ap
	}
	if uint32(int32(uint32(bg)>>15)&127) <= uint32(l) {
		al = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	bh = s
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(bh+P)))
	ak = cN
	goto J
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if cL <= l {
		al = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	bh = cM
	goto aq
K:
	bi = 0
	cP = m.G1
	if cP == 2 {
		goto ar
	}
	Q = ai
	bj = bi
	ay = ak
	az = f
	aA = Z
	aB = 3169
as:
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	bk = bi
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	aD = bj
aw:
	c9 = m.G1
	bm = 0
	if base.B2i32(c9 == bm)|base.B2i32(bk == bm) != 0 {
		goto ax
	}
	bo = Q
ay:
	dc = m.G1
	if dc == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dm = m.G1
	if dm == 1 {
		w = f
		x = c
		y = l
		z = ak
		A = s
		B = P
		C = t
		D = O
		E = ai
		F = aj
		G = 3
		goto a
	}
	aE = bp
	goto L
ar:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Q = cY
	bj = cZ
	ay = cU
	az = cW
	aA = cX
	aB = cV
	goto as
aA:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aD
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bp = 0
	goto f
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bk = c6
	goto au
av:
	c8 = m.G0
	aC = c8 - 16
	m.G0 = aC
	if Q != 2 {
		goto aB
	}
aC:
	aD = aC
	goto aw
aB:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl+80))) = Q
	goto aC
ax:
	bn = 0
	m.StepsLeft = b - 1
	da = Fn8649(m, ay, aB, az, aA, bn)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aA
	}
	bo = da
	goto ay
az:
	m.G0 = aD + 16
	bp = bo
	goto f
M:
	l = l + 1
	bf = aE
	P = P + 4
	goto H
N:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16844986)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		w = f
		x = c
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		G = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ds = *(*int32)(unsafe.Add(a, _consts[34]))
	aN = ds
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, aN, 16844954, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		w = aN
		x = c
		y = aF
		z = aG
		A = aH
		B = aI
		C = aJ
		D = aK
		E = aL
		F = aM
		G = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b
	return al
}
func Fn4136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, D, p, aA, aB int32
	var aC, bF, bG, bH, bI, bJ, bK, bL, f, bM, bN, v, aD, s, c, d int32
	var bO, aE, bP, bQ, E, bR, aF, bS, bT, F, bU, G, bV, bW, bX, bY int32
	var bZ, H, b0, b1, b2, b3, ab, I, J, aG, b4, b5, b6, b7, b8, b9 int32
	var ca, ac, cb, cc, aH, w, cd, aI, ce, cf, ad, cg, ae, ch, af, ci int32
	var cj, aJ, ck, aK, aL, cl, cm, cn, co, cp, cq, K, cr, cs, ct, aM int32
	var aN, cu, ag, cv, L, cw, cx, cy, aO, e, cz, aP, N, t, cA, aQ int32
	var cB, cC, aR, O, ah, cD, cE, aS, cF, cG, ai, P, cH, aT, x, aU int32
	var aV, o, cI, aW, aX, cJ, cK, Q, cL, cM, cN, R, cO, aj, y, aY int32
	var aZ, g, ak, cP, al, cQ, a0, cR, cS, S, cT, cU, cV, cW, cX, cY int32
	var a1, cZ, c0, T, am, c1, c2, c3, c4, c5, c6, c7, c8, a2, c9, da int32
	var a3, db, dc, dd, de, df, dg, dh, a4, di, dj, dk, a5, dl, z, dm int32
	var a6, a7, a8, a9, dn, do, ba, q, U, dp, bb, bc, bd, A, r, dq int32
	var V, dr, be, bf, bg, an, ao, ds, dt, du, bh, W, bi, dv, dw, X int32
	var dx, dy, dz, dA, dB, dC, ap, dD, dE, dF, Y, aq, ar, dG, dH, dI int32
	var dJ, dK, dL, dM, as, dN, bj, dO, dP, dQ, bk, dR, dS, bl, dT, dU int32
	var dV, dW, dX, dY, at, dZ, d0, d1, d2, au, bm, bn, d3, bo, av, aw int32
	var d4, d5, Z, d6, d7, d8, bp, ax, ay, d9, ea, aa, eb, ec, ed, bq int32
	var br, bs, bt, bu, ee, ef, az, eg, eh, ei, h, i, j, k, l, n int32
	var ej, ek, el, em, en, eo, B, ep, eq, er int32
	_ = dQ
	C = 0
	bv = m.G1
	if bv == 2 {
		goto n
	}
	D = l0
	p = l1
	aA = C
	aB = C
	aC = C
o:
	bF = m.G1
	if bF == 2 {
		goto p
	}
	f = C
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	s = aA
	c = aB
	d = aC
s:
	bO = m.G1
	aE = 0
	if base.B2i32(bO == aE)|base.B2i32(f == aE) != 0 {
		goto t
	}
	E = D
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	F = E
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	ag = F
y:
	cv = m.G1
	if cv == 0 {
		e = ag
		goto z
	}
	L = ag
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aO = L
C:
	e = aO
z:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	N = p
	t = s
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	Q = N
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	R = Q
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	aY = R
	aZ = t
K:
	g = aY
	ak = aZ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto M
	}
	al = ak
N:
	cQ = m.G1
	if cQ == 0 {
		goto O
	}
	S = al
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	z = g
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	a7 = S
T:
	a8 = z
	a9 = a7
U:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	ba = a8
W:
	q = ba
	U = a9
c:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	bc = q
	bd = U
Y:
	A = bc
	r = bd
b:
	dq = m.G1
	if dq != 0 {
		goto Z
	}
	V = base.B2i32(e == 0)
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
	ao = V
ac:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	bh = e
ae:
	W = bh
	bi = ao
af:
	dv = m.G1
	if dv == 0 {
		goto ag
	}
	X = bi
ah:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	au = W
	bm = X
	bn = r
ak:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	bo = au
	av = bm
	aw = bn
am:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	Z = bo
ao:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	bp = Z
	ax = av
	ay = aw
as:
	d9 = m.G1
	if d9 == 0 {
		goto at
	}
	aa = bp
au:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	bq = aa
	br = ax
	bs = ay
	bt = c
	bu = d
ay:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	az = bq
aA:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
aC:
	ei = m.G1
	if ei == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	D = bA
	p = bE
	aA = bB
	aB = bC
	aC = bD
	goto o
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = n
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	m.StepsLeft = b
	return 0
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto q
r:
	bN = m.G0
	v = bN - 16
	m.G0 = v
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 10
	s = v + 8
	c = v
	d = aD
	goto s
t:
	m.StepsLeft = b - 1
	bP = Fn4137(m, D, p, s)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = D
		i = p
		j = s
		k = c
		l = d
		n = 0
		goto a
	}
	E = bP
	goto u
v:
	if E != 0 {
		L = E
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = base.B2i32(aF != 10)
	if aF != 10 {
		bo = bS
		av = p
		aw = s
		goto am
	}
	bT = *(*int32)(unsafe.Add(a, _consts[62]))
	F = bT
	goto w
x:
	G = 0
	bV = m.G1
	if bV == 2 {
		goto aE
	}
	ab = F
	I = G
	J = G
	aG = G
aF:
	b4 = m.G1
	if b4 == 2 {
		goto aG
	}
	ac = G
aH:
	cb = m.G1
	if cb == 0 {
		goto aI
	}
	w = aG
aJ:
	cd = m.G1
	aI = 0
	if base.B2i32(cd == aI)|base.B2i32(ac == aI) != 0 {
		goto aK
	}
	ad = I
aL:
	cg = m.G1
	if cg == 0 {
		goto aM
	}
	ae = ad
aN:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ac == 1) != 0 {
		goto aO
	}
	aJ = J
aP:
	ck = m.G1
	if ck == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cu = m.G1
	if cu == aN {
		h = F
		i = p
		j = s
		k = c
		l = d
		n = aN
		goto a
	}
	ag = aM
	goto y
aE:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ab = b0
	I = b3
	J = b1
	aG = b2
	goto aF
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = w
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aM = 0
	goto f
aG:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ac = ca
	goto aH
aI:
	cc = m.G0
	aH = cc - 16
	m.G0 = aH
	w = aH
	goto aJ
aK:
	m.StepsLeft = b - 1
	ce = Fn7543(m, I, J)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aK = I
		aL = 0
		goto g
	}
	ad = ce
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ad
	ae = w + 12
	goto aN
aO:
	af = 1
	m.StepsLeft = b - 1
	ci = Fn6087(m, af, ae, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == af {
		aK = ae
		aL = af
		goto g
	}
	aJ = ci
	goto aP
aQ:
	m.G0 = w + 16
	aM = aJ
	goto f
B:
	m.StepsLeft = b - 1
	cx = Fn4138(m, L, p)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = L
		i = p
		j = s
		k = c
		l = d
		n = 2
		goto a
	}
	aO = cx
	goto C
D:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = aP - 2
	t = aP
	goto E
F:
	switch N {
	case 0:
		A = N
		r = t
		goto b
	default:
	case 8:
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, _consts[63]))
	Q = cK
	goto G
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aR = cB + cC<<2
	if uint32(aQ) < uint32(aR) {
		goto aS
	}
aT:
	x = 0
d:
	if x != 0 {
		goto aU
	}
	aU = d + 76
aV:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == e {
		goto aW
	}
	o = aV
aX:
	cI = base.B2i32(o == 0)
	if o == 0 {
		q = o
		U = cI
		goto c
	}
	aW = o & 3
	if aW != 0 {
		q = o
		U = aW
		goto c
	}
	aX = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cJ&31 != 26 {
		q = o
		U = aX
		goto c
	}
	A = o
	r = aX
	goto b
aS:
	O = aQ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cD&128 != 0 {
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O+8)))
	aS = 4
	cF = *(*int32)(unsafe.Add(a, uint32(cE+aS)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+84))))
	switch cG&31 - aS {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
e:
	aT = O + 28
	if uint32(aT) < uint32(aR) {
		O = aT
		goto aY
	}
	goto aT
a0:
	ai = ah - 12
	P = *(*int32)(unsafe.Add(a, uint32(ai)))
	if P == 0 {
		goto h
	}
	if P&3 != 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if cH&31 == 26 {
		goto e
	}
	x = ai
	goto d
aZ:
	x = ah - 12
	goto d
h:
	if P&1 == 0 {
		x = ai
		goto d
	}
	goto e
aU:
	aU = x
	goto aV
aW:
	o = 2
	goto aX
H:
	m.StepsLeft = b - 1
	cM = Fn6075(m, t, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = e
		i = Q
		j = t
		k = c
		l = d
		n = 3
		goto a
	}
	R = cM
	goto I
J:
	if R == 0 {
		bp = e
		ax = R
		ay = t
		goto as
	}
	aj = 2
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == e {
		A = y
		r = aj
		goto b
	}
	if y == 2 {
		A = y
		r = aj
		goto b
	}
	aY = y
	aZ = aj
	goto K
M:
	if e == g {
		bq = e
		br = g
		bs = ak
		bt = c
		bu = d
		goto ay
	}
	al = base.B2i32(g == 0)
	goto N
O:
	if al != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	cR = base.B2i32(a0&31 == 26)
	if a0&31 == 26 {
		a8 = g
		a9 = cR
		goto U
	}
i:
	cS = *(*int32)(unsafe.Add(a, _consts[64]))
	S = cS
	goto P
Q:
	cU = m.G1
	if cU == 2 {
		goto a1
	}
	T = g
	am = S
a2:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto a3
	}
	a2 = 0
a4:
	if base.B2i32(c1 == 0)|base.B2i32(a2 == 0) != 0 {
		goto a5
	}
	a3 = T
a6:
	db = m.G1
	if db == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		h = e
		i = g
		j = S
		k = c
		l = d
		n = 4
		goto a
	}
	z = a5
	goto R
a1:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	T = cZ
	am = c0
	goto a2
a8:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	a5 = 0
	goto j
a3:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a2 = c8
	goto a4
a5:
	m.StepsLeft = b - 1
	c9 = Fn8485(m, T, am, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto a8
	}
	a3 = c9
	goto a6
a7:
	a5 = a3
	goto j
S:
	a6 = base.B2i32(z != 2)
	if z != 2 {
		g = z
		ak = a6
		goto L
	}
	a7 = a6
	goto T
V:
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = do
	goto W
X:
	bb = base.B2i32(q == 10)
	if q == 10 {
		au = e
		bm = bb
		bn = q
		goto ak
	}
	bc = bb
	bd = q
	goto Y
Z:
	V = A
	goto aa
ab:
	if V != 0 {
		an = V
		goto k
	}
	be = e & 3
	if be != 0 {
		an = be
		goto k
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bg = base.B2i32(bf&8 == 0)
	if bf&8 == 0 {
		W = e
		bi = bg
		goto af
	}
	an = bg
k:
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	dt = Fn6067(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = e
		i = ao
		j = r
		k = c
		l = d
		n = 5
		goto a
	}
	bh = dt
	goto ae
ag:
	dw = *(*int32)(unsafe.Add(a, _consts[64]))
	X = dw
	goto ah
ai:
	dy = m.G1
	if dy == 2 {
		goto a9
	}
	Y = W
	aq = X
	ar = r
ba:
	dG = m.G1
	if dG == 2 {
		goto bb
	}
	as = 0
bc:
	dN = m.G1
	bj = 0
	if base.B2i32(dN == bj)|base.B2i32(as == bj) != 0 {
		goto bd
	}
be:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(as == 1) != 0 {
		goto bf
	}
bg:
	dS = m.G1
	if dS == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d2 = m.G1
	if d2 == 1 {
		h = W
		i = X
		j = r
		k = c
		l = d
		n = 6
		goto a
	}
	goto aj
a9:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Y = dD
	aq = dE
	ar = dF
	goto ba
m:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bl
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(at))) = Y
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ar
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	goto l
bb:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	as = dM
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn8498(m, Y)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bl = 0
		goto m
	}
	goto be
bf:
	m.StepsLeft = b - 1
	dQ = Fn8501(m, Y, aq, ar)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dR = m.G1
	if dR == bk {
		bl = bk
		goto m
	}
	goto bg
al:
	m.G0 = c + 16
	m.StepsLeft = b
	return au
an:
	d5 = *(*int32)(unsafe.Add(a, _consts[34]))
	Z = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16800670, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = Z
		i = av
		j = aw
		k = c
		l = d
		n = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ea = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = ea
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16897787, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		h = aa
		i = ax
		j = ay
		k = c
		l = d
		n = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ef = *(*int32)(unsafe.Add(a, _consts[34]))
	az = ef
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16808785, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		h = az
		i = br
		j = bs
		k = bt
		l = bu
		n = 9
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dJ, dK, dL, dM, dN, h, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, e, c, ck, aF, cl, E, F, G, H, y, dY, dZ, d0, d1, d2 int32
	var d3, d4, i, d5, d6, bs, aG, f, d7, aH, d8, cm, cn, co, bt, d9 int32
	var ab, ac, ea, cp, eb, cq, ec, ed, bu, ee, ad, ef, bv, eg, eh, ei int32
	var ej, ek, ae, el, em, en, eo, ep, aI, bw, bx, by, bz, eq, er, es int32
	var et, eu, ev, ew, ex, cr, cs, ey, ez, ct, eA, eB, eC, eD, eE, eF int32
	var eG, af, eH, eI, eJ, cu, cv, eK, bA, eL, aJ, eM, bB, eN, eO, eP int32
	var eQ, eR, cw, eS, eT, aK, cx, eU, eV, eW, eX, eY, eZ, e0, cy, e1 int32
	var cz, I, cA, e2, e3, e4, cB, e5, e6, bC, e7, cC, e8, e9, fa, fb int32
	var fc, fd, fe, cD, ff, fg, fh, cE, fi, cF, fj, fk, cG, aL, bD, bE int32
	var fl, aM, fm, fn, fo, fp, fq, aN, fr, fs, ft, fu, d, cH, cI, ag int32
	var fv, fw, fx, fy, fz, fA, fB, R, fC, fD, cJ, cK, aO, bF, fE, cL int32
	var bG, fF, cM, fG, fH, j, fI, aP, fJ, aQ, cN, cO, ah, bH, fK, fL int32
	var cP, fM, ai, fN, fO, fP, aR, aS, fQ, fR, fS, cQ, J, S, T, U int32
	var fT, fU, fV, aT, fW, fX, fY, cR, fZ, aj, ak, al, am, an, f0, f1 int32
	var f2, f3, f4, f5, aU, f6, f7, f8, cS, f9, ao, ga, cT, gb, gc, bI int32
	var cU, bJ, cV, cW, cX, cY, aV, z, ap, k, aW, aX, V, gd, cZ, ge int32
	var gf, gg, c0, W, gh, c1, c2, gi, gj, aq, aY, bK, gk, c3, bL, A int32
	var ar, c4, aZ, gl, g, c5, B, C, K, L, X, bM, bN, a0, gm, as int32
	var at, c6, c7, a1, au, c8, av, c9, a2, da, a3, bO, gn, gp, a4, gq int32
	var gr, gs, gt, gu, N, gv, gw, gx, gy, gz, gA, gB, bP, O, bQ, db int32
	var dc, dd, bR, gC, gD, gE, gF, gG, gH, gI, de, gJ, bS, bT, gK, df int32
	var D, dg, a5, dh, gL, gM, bU, gN, a6, di, dj, gO, bV, a7, gP, dk int32
	var bW, gQ, dl, gR, gS, dm, gT, dn, bX, do, a8, gU, gV, bY, gW, gX int32
	var gY, gZ, g0, g1, g2, P, g3, g4, g5, dp, g6, dq, a9, bZ, b0, b1 int32
	var g7, ba, bb, bc, bd, g8, b2, b3, g9, dr, be, b4, b5, b6, b7, b8 int32
	var b9, ca, ha, hb, bf, hc, hd, he, Y, aw, ax, ay, az, aA, aB, aC int32
	var aD, hf, ds, cb, bg, Z, bh, bi, bj, aa, bk, Q, hg, hh, aE, dt int32
	var hi, du, hj, hk, hl, hm, hn, bl, ho, hp, hq, hr, bm, cc, cd, dv int32
	var hs, ht, hu, hv, hw, hx, hy, dw, hz, hA, hB, ce, cf, hC, dx, hD int32
	var hE, dy, hF, hG, hH, hI, hJ, hK, hL, bn, hM, hN, hO, dz, hP, cg int32
	var hQ, dA, hR, bo, hS, dB, hT, hU, hV, hW, hX, bp, hY, hZ, h0, h1 int32
	var bq, ch, ci, dC, h2, h3, h4, h5, h6, h7, h8, dD, h9, ia, cj, ib int32
	var dE, ic, id, dF, ie, ig, ih, ii, ij, ik, il, br, im, in, io, dG int32
	var ip, dH, dI, iq, o, p, q, r, s, t, u, v, w, x, ir, is int32
	var it, iu, iv, iw, l, ix, iy, iz int32
	n = 0
	dJ = m.G1
	if dJ == 2 {
		goto q
	}
	e = l0
	c = l1
	ck = n
	aF = n
	cl = n
	E = n
	F = n
	G = n
	H = n
	y = n
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	i = n
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	aG = ck
	f = cl
v:
	d7 = m.G1
	if d7 == 0 {
		goto w
	}
	aH = aG
x:
	d8 = m.G1
	if d8 == 0 {
		goto y
	}
	ab = aH
	ac = aF
z:
	ea = m.G1
	if ac != 0 {
		goto A
	}
	cp = 1
B:
	if cp != 0 {
		goto C
	}
	ad = ac
D:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	bA = e
F:
	eL = m.G1
	if eL == 0 {
		goto G
	}
	aJ = bA
H:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	cF = aJ
J:
	fj = m.G1
	if fj == 0 {
		goto K
	}
	cG = cF
L:
	aL = cG
	bD = ab
	bE = ad
M:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ao = aL
O:
	ga = m.G1
	if ga == 0 {
		goto P
	}
	aV = ao
	z = bD
	ap = bE
	k = E
	aW = F
	aX = G
	V = H
Q:
	gd = m.G1
	if aX != 0 {
		goto R
	}
	cZ = 1
S:
	if cZ != 0 {
		goto T
	}
	W = aW
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	g = aV
	c5 = ap
	B = aX
	C = V
	K = y
W:
	L = c
	X = z
	bM = c5
	bN = k
	a0 = W
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm|C == 0 {
		goto Y
	}
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 5) != 0 {
		goto Z
	}
	dq = X
aa:
	a9 = dq
	bZ = bM
	b0 = bN
	b1 = a0
ab:
	g7 = m.G1
	if g7|a9 == 0 {
		Y = g
		aw = L
		ax = a9
		ay = bZ
		az = b0
		aA = b1
		aB = B
		aC = C
		aD = K
		goto c
	}
	ba = a9
	bb = bZ
	bc = b0
	bd = b1
ac:
	g8 = m.G1
	if g8 == 0 {
		goto ad
	}
	b3 = L
ae:
	g9 = m.G1
	if g9 == 0 {
		cb = g
		bg = b3
		Z = ba
		bh = bb
		bi = bc
		bj = bd
		aa = B
		bk = C
		Q = K
		goto e
	}
	dr = g
	be = b3
	b4 = ba
	b5 = bb
	b6 = bc
	b7 = bd
	b8 = B
	b9 = C
	ca = K
af:
	ha = m.G1
	if ha == 0 {
		goto ag
	}
	bf = dr
ah:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 6) != 0 {
		goto ai
	}
aj:
	he = m.G1
	if he == 0 {
		goto ak
	}
	Y = bf
	aw = be
	ax = b4
	ay = b5
	az = b6
	aA = b7
	aB = b8
	aC = b9
	aD = ca
c:
	hf = m.G1
	if hf != 0 {
		goto al
	}
	ds = Y
am:
	cb = Y
	bg = aw
	Z = ds
	bh = ay
	bi = az
	bj = aA
	aa = aB
	bk = aC
	Q = aD
e:
	hg = m.G1
	hh = m.G1
	if hh != 0 {
		goto an
	}
	aE = base.B2i32(Z != Q)
ao:
	if aE != 0 {
		goto ap
	}
	dt = 1
aq:
	if dt != 0 {
		goto ar
	}
	dA = aE
as:
	hR = m.G1
	if hR != 0 {
		goto at
	}
	bo = Z - Q
au:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 8) != 0 {
		goto av
	}
	dH = bo
aw:
	dI = dH
ax:
	iq = m.G1
	if iq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 40
	dN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	dP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dO
	c = dX
	ck = dP
	aF = dQ
	cl = dR
	E = dS
	F = dV
	G = dT
	H = dU
	y = dW
	goto r
a:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = x
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = w
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 40
	m.StepsLeft = b
	return 0
s:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	i = d4
	goto t
u:
	d6 = m.G0
	bs = d6 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = e
	aG = base.B2i32(c < 0)
	f = bs
	goto v
w:
	if aG != 0 {
		dr = e
		be = c
		b4 = aG
		b5 = aF
		b6 = E
		b7 = F
		b8 = G
		b9 = H
		ca = y
		goto af
	}
	aH = base.B2i32(e == 0)
	goto x
y:
	if aH != 0 {
		bt = aH
		goto f
	}
	cm = e & 3
	if cm != 0 {
		bt = cm
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	co = base.B2i32(cn&31 == 5)
	if cn&31 == 5 {
		aL = e
		bD = co
		bE = aF
		goto M
	}
	bt = co
f:
	d9 = *(*int32)(unsafe.Add(a, _consts[65]))
	ab = bt
	ac = d9
	goto z
A:
	cp = ea
	goto B
C:
	eb = m.G1
	cq = 0
	if base.B2i32(eb == cq)|base.B2i32(i == cq) != 0 {
		goto az
	}
	bu = ac
aA:
	ee = m.G1
	if ee == 0 {
		goto aB
	}
aC:
	ad = bu
	goto D
az:
	m.StepsLeft = b - 1
	ec = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = e
		p = c
		q = ab
		r = ac
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 0
		goto a
	}
	bu = ec
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[65])) = bu
	goto aC
E:
	bv = 0
	eg = m.G1
	if eg == 2 {
		goto aD
	}
	aI = e
	bw = ad
	bx = bv
	by = bv
	bz = e
aE:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto aF
	}
	cr = bv
aG:
	if base.B2i32(eq == 0)|base.B2i32(cr == 0) != 0 {
		goto aH
	}
	ct = aI
aI:
	eA = m.G1
	if eA == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cv = 1
	eK = m.G1
	if eK == cv {
		o = e
		p = c
		q = ab
		r = ad
		s = E
		t = F
		u = G
		v = H
		w = y
		x = cv
		goto a
	}
	bA = cu
	goto F
aD:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 20
	ek = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ae)))
	em = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aI = el
	bw = em
	bx = en
	by = eo
	bz = ep
	goto aE
aK:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cs
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bz
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 20
	cu = 0
	goto g
aF:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cr = ex
	goto aG
aH:
	cs = 0
	m.StepsLeft = b - 1
	ey = Fn8637(m, aI, bw, bx, by, bz, cs)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aK
	}
	ct = ey
	goto aI
aJ:
	cu = ct
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	aJ = f + 12
	goto H
I:
	bB = 0
	eN = m.G1
	if eN == 2 {
		goto aL
	}
	aK = aJ
	cx = bB
aM:
	eU = m.G1
	if eU == 2 {
		goto aN
	}
	cy = bB
aO:
	e1 = m.G1
	if e1 == 0 {
		goto aP
	}
	I = cx
	cA = bB
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
aS:
	e4 = m.G1
	cB = 0
	if base.B2i32(e4 == cB)|base.B2i32(cy == cB) != 0 {
		goto aT
	}
	bC = I
aU:
	e7 = m.G1
	if e7 == 0 {
		goto aV
	}
aW:
	cC = bC
aX:
	e8 = m.G1
	if e8 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fi = m.G1
	if fi == 1 {
		o = aJ
		p = c
		q = ab
		r = ad
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 2
		goto a
	}
	cF = cE
	goto J
aL:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cw)))
	eT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aK = eS
	cx = eT
	goto aM
aZ:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aK
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = I
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	cE = 0
	goto h
aN:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cy = e0
	goto aO
aP:
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	I = cz
	cA = base.B2i32(cz == 0)
	goto aQ
aR:
	if cA != 0 {
		goto i
	}
	if I&3 != 0 {
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e3&31 == 5 {
		cC = I
		goto aX
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	e5 = Fn6094(m, I, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto aZ
	}
	bC = e5
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bC
	goto aW
aY:
	cE = cC
	goto h
K:
	fk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = fk
	goto L
N:
	aM = 0
	fm = m.G1
	if fm == 2 {
		goto a0
	}
	d = aL
	cH = aM
	cI = aM
	ag = aM
a1:
	fv = m.G1
	if fv == 2 {
		goto a2
	}
	R = aM
a3:
	fC = m.G1
	if fC == 0 {
		goto a4
	}
	aO = cH
	bF = cI
a5:
	fE = m.G1
	if aO != 0 {
		goto a6
	}
	cL = 1
a7:
	bG = 0
	fF = m.G1
	if base.B2i32(fF == bG)|base.B2i32(R == bG) != 0 {
		goto a8
	}
	cM = bG
a9:
	if cM != 0 {
		goto ba
	}
	j = bF
bb:
	fI = m.G1
	if fI != 0 {
		goto bc
	}
	aP = base.B2i32(j&-3 == 0)
bd:
	fJ = m.G1
	if fJ == 0 {
		goto be
	}
	ah = aP
	bH = ag
bf:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(R == 1) != 0 {
		goto bg
	}
	ai = bH
bh:
	fN = m.G1
	if fN == 0 {
		goto bi
	}
	aR = ah
	aS = j
bj:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(R == 2) != 0 {
		goto bk
	}
	cQ = d
bl:
	J = cQ
	S = aR
	T = aS
	U = ai
d:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(R == 3) != 0 {
		goto bm
	}
	aT = J
bn:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(R == 4) != 0 {
		goto bo
	}
	cR = aT
bp:
	fZ = m.G1
	if fZ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f9 = m.G1
	if f9 == 1 {
		o = aL
		p = c
		q = bD
		r = bE
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 3
		goto a
	}
	ao = cS
	goto O
a0:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aN)))
	fs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	d = fr
	cH = fs
	cI = fu
	ag = ft
	goto a1
b:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = an
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = am
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	cS = 0
	goto j
a2:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	R = fB
	goto a3
a4:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = 127
	cK = int32(uint32(fD)>>22) & cJ
	aO = base.B2i32(cK != cJ)
	bF = cK
	goto a5
a6:
	cL = fE
	goto a7
a8:
	cM = cL
	goto a9
ba:
	m.StepsLeft = b - 1
	fG = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		aj = d
		ak = aO
		al = bF
		am = ag
		an = 0
		goto b
	}
	j = fG
	goto bb
bc:
	aP = aO
	goto bd
be:
	if aP != 0 {
		J = d
		S = aP
		T = j
		U = ag
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[66]))
	if aQ == j {
		J = d
		S = aQ
		T = j
		U = ag
		goto d
	}
	m.StepsLeft = b - 1
	cN = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	cO = base.B2i32(cN == 0)
	if cN == 0 {
		J = d
		S = aQ
		T = j
		U = cO
		goto d
	}
	ah = aQ
	bH = cO
	goto bf
bg:
	m.StepsLeft = b - 1
	fL = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fM = m.G1
	if fM == cP {
		aj = d
		ak = ah
		al = j
		am = bH
		an = cP
		goto b
	}
	ai = fL
	goto bh
bi:
	if ai != 0 {
		J = d
		S = ah
		T = j
		U = ai
		goto d
	}
	m.StepsLeft = b - 1
	fO = Fn3575(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn3575(m, ah)
	a = m.M
	b = m.StepsLeft
	aR = fP
	aS = fO
	goto bj
bk:
	m.StepsLeft = b - 1
	fR = Fn7566(m, d, aS, aR)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		aj = d
		ak = aR
		al = aS
		am = ai
		an = 2
		goto b
	}
	cQ = fR
	goto bl
bm:
	m.StepsLeft = b - 1
	fU = Fn4284(m, J)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		aj = J
		ak = S
		al = T
		am = U
		an = 3
		goto b
	}
	aT = fU
	goto bn
bo:
	m.StepsLeft = b - 1
	fX = Fn7572(m, aT)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aj = aT
		ak = S
		al = T
		am = U
		an = 4
		goto b
	}
	cR = fX
	goto bp
bq:
	cS = cR
	goto j
P:
	cT = ao + 16
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if gb&32 != 0 {
		goto br
	}
	bI = cT
bs:
	cU = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(cU))) = ao
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cX = 127
	cY = int32(uint32(cW)>>22) & cX
	aV = bJ
	z = cV + bI
	ap = cV
	k = bI
	aW = cY
	aX = base.B2i32(cY != cX)
	V = cW
	goto Q
br:
	gc = *(*int32)(unsafe.Add(a, uint32(cT)))
	bI = gc
	goto bs
R:
	cZ = gd
	goto S
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(i == 4) != 0 {
		goto bt
	}
	c0 = aW
bu:
	W = c0
	goto U
bt:
	m.StepsLeft = b - 1
	gf = Fn3568(m, aV)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = aV
		p = c
		q = z
		r = ap
		s = k
		t = aW
		u = aX
		v = V
		w = y
		x = 4
		goto a
	}
	c0 = gf
	goto bu
V:
	c1 = 0
	if W < c1 {
		aq = c1
		goto k
	}
	c2 = W & 16777215
	gi = *(*int32)(unsafe.Add(a, _consts[67]))
	if gi <= c2 {
		aq = 0
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[68])))
	aq = gj
k:
	if uint32(z) <= uint32(k) {
		A = k
		ar = ap
		goto l
	}
	aY = k
	bK = ap
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gk != 47 {
		A = aY
		ar = bK
		goto l
	}
	c3 = 1
	bL = bK - c3
	if bL != 0 {
		aY = aY + c3
		bK = bL
		goto bv
	}
	A = z
	ar = bL
l:
	c4 = 1
	if uint32(k+c4) < uint32(A) {
		goto bw
	}
	aZ = k
bx:
	gl = base.I32_div_s(z-A+1, int32(2))
	if gl < c {
		Y = A
		aw = c
		ax = z
		ay = ar
		az = k
		aA = W
		aB = aq
		aC = V
		aD = aZ
		goto c
	}
	if c == 0 {
		cb = A
		bg = c
		Z = z
		bh = ar
		bi = k
		bj = W
		aa = aq
		bk = V
		Q = aZ
		goto e
	}
	g = A
	c5 = ar
	B = aq
	C = base.B2i32(12582911 < uint32(V&532676608))
	K = aZ
	goto W
bw:
	aZ = A - c4
	goto bx
Y:
	as = X - 1
	at = X - 2
	c6 = a0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) < uint32(g) {
		Y = g
		aw = L
		ax = at
		ay = as
		az = at
		aA = c6
		aB = B
		aC = C
		aD = K
		goto c
	}
	c7 = 1
	a1 = at - c7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	c8 = as - c7
	if au == 47 {
		as = c8
		at = a1
		c6 = au
		goto by
	}
	av = at
	c9 = c8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) < uint32(g) {
		Y = g
		aw = L
		ax = av
		ay = c9
		az = a1
		aA = au
		aB = B
		aC = C
		aD = K
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	da = av - 1
	if a2 != 47 {
		av = da
		c9 = a2
		goto bz
	}
	a3 = da + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a3) <= uint32(g) {
		a9 = a3
		bZ = a2
		b0 = a1
		b1 = au
		goto ab
	}
	bO = a3 - 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if gn == 47 {
		a3 = bO
		goto bA
	}
	ba = bO + 1
	bb = a2
	bc = a1
	bd = au
	goto ac
Z:
	a4 = 0
	gq = m.G1
	if gq == 2 {
		goto bB
	}
	bP = g
	O = X
	bQ = B
	db = a4
	dc = a4
	dd = a4
	bR = 1
bC:
	gC = m.G1
	if gC == 2 {
		goto bD
	}
	de = a4
bE:
	gJ = m.G1
	if gJ == 0 {
		goto bF
	}
	bS = db
	bT = dc
bG:
	gK = m.G1
	if gK == 0 {
		goto bH
	}
	df = bT
bI:
	D = bP
	dg = bS
	a5 = df
	dh = dd
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	if gL == 0 {
		goto bK
	}
	bU = dg
bL:
	gN = m.G1
	if gN == 0 {
		goto bM
	}
	bV = bU
	a7 = dh
bN:
	gP = m.G1
	if a7 != 0 {
		goto bO
	}
	dk = 1
bP:
	bW = 0
	gQ = m.G1
	if base.B2i32(gQ == bW)|base.B2i32(de == bW) != 0 {
		goto bQ
	}
	dl = bW
bR:
	if dl != 0 {
		goto bS
	}
	dm = bV
bT:
	gT = m.G1
	if gT != 0 {
		goto bU
	}
	dn = dm + D
bV:
	bX = a5
	do = a7
	a8 = dn
bW:
	gU = m.G1
	if gU == 0 {
		goto bX
	}
bY:
	bY = bX
m:
	gW = m.G1
	if gW == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g6 = m.G1
	if g6 == 1 {
		o = g
		p = L
		q = X
		r = bM
		s = bN
		t = a0
		u = B
		v = C
		w = K
		x = 5
		goto a
	}
	dq = dp
	goto aa
bB:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 28
	gu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(N)+24))
	gB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bP = gv
	O = gB
	bQ = gx
	db = gy
	dc = gz
	dd = gA
	bR = gw
	goto bC
b0:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = a7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 28
	dp = 0
	goto n
bD:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	de = gI
	goto bE
bF:
	bS = base.B2i32(uint32(O) <= uint32(bP))
	bT = 0
	goto bG
bH:
	if bS != 0 {
		bY = bT
		goto m
	}
	df = 0
	goto bI
bK:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bU = base.B2i32(gM != 47)
	goto bL
bM:
	if bU != 0 {
		bV = 1
		a7 = base.B2i32(bR == 0)
		goto bN
	}
	a6 = D + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O) <= uint32(a6) {
		bY = a5
		goto m
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dj = a6 + 1
	gO = base.B2i32(di == 47)
	if di == 47 {
		a6 = dj
		goto b1
	}
	bX = D
	do = gO
	a8 = dj - 1
	goto bW
bO:
	dk = gP
	goto bP
bQ:
	dl = dk
	goto bR
bS:
	m.StepsLeft = b - 1
	gR = Fn3608(m, D, O, bQ)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto b0
	}
	dm = gR
	goto bT
bU:
	dn = D
	goto bV
bX:
	gV = base.B2i32(uint32(a8) < uint32(O))
	if uint32(a8) < uint32(O) {
		D = a8
		dg = gV
		a5 = bX
		dh = do
		goto bJ
	}
	goto bY
bZ:
	dp = bY
	goto n
ad:
	b2 = L - 1
	if b2 != 0 {
		L = b2
		X = ba
		bM = bb
		bN = bc
		a0 = bd
		goto X
	}
	b3 = b2
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	hb = *(*int32)(unsafe.Add(a, _consts[34]))
	bf = hb
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, bf, 16906485, f)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		o = bf
		p = be
		q = b4
		r = b5
		s = b6
		t = b7
		u = b8
		v = b9
		w = ca
		x = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ds = ax
	goto am
an:
	aE = cb
	goto ao
ap:
	dt = hg
	goto aq
ar:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(i == 7) != 0 {
		goto b2
	}
	cg = aE
b3:
	hQ = m.G1
	if hQ == 0 {
		dI = cg
		goto ax
	}
	dA = cg
	goto as
b2:
	du = 0
	hj = m.G1
	if hj == 2 {
		goto b4
	}
	bm = 16958561
	cc = 1
	cd = aa
	dv = du
b5:
	hs = m.G1
	if hs == 2 {
		goto b6
	}
	dw = du
b7:
	hz = m.G1
	if hz == 0 {
		goto b8
	}
	ce = cd
	cf = dv
b9:
	hC = m.G1
	dx = 0
	if base.B2i32(hC == dx)|base.B2i32(dw == dx) != 0 {
		goto ca
	}
	dy = bm
cb:
	hF = m.G1
	if hF == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hP = m.G1
	if hP == 1 {
		o = aE
		p = bg
		q = Z
		r = bh
		s = bi
		t = bj
		u = aa
		v = bk
		w = Q
		x = 7
		goto a
	}
	cg = dz
	goto b3
b4:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 16
	hn = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(bl)))
	hp = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ho
	cc = hp
	cd = hq
	dv = hr
	goto b5
cd:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cf
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	dz = 0
	goto o
b6:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dw = hy
	goto b7
b8:
	hA = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	hB = Fn3564(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = hB
	cf = hA
	goto b9
ca:
	m.StepsLeft = b - 1
	hD = Fn7552(m, cf, bm, cc, ce)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto cd
	}
	dy = hD
	goto cb
cc:
	dz = dy
	goto o
at:
	bo = dA
	goto au
av:
	dB = 0
	hT = m.G1
	if hT == 2 {
		goto ce
	}
	bq = Q
	ch = bo
	ci = aa
	dC = dB
cf:
	h2 = m.G1
	if h2 == 2 {
		goto cg
	}
	dD = dB
ch:
	h9 = m.G1
	if h9 == 0 {
		goto ci
	}
	cj = dC
cj:
	ib = m.G1
	dE = 0
	if base.B2i32(ib == dE)|base.B2i32(dD == dE) != 0 {
		goto ck
	}
	dF = bq
cl:
	ie = m.G1
	if ie == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ip = m.G1
	if ip == 1 {
		o = bo
		p = bg
		q = Z
		r = bh
		s = bi
		t = bj
		u = aa
		v = bk
		w = Q
		x = 8
		goto a
	}
	dH = dG
	goto aw
ce:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bp)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = hY
	ch = hZ
	ci = h0
	dC = h1
	goto cf
cn:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cj
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	dG = 0
	goto p
cg:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dD = h8
	goto ch
ci:
	ia = *(*int32)(unsafe.Add(a, _consts[69]))
	cj = ia
	goto cj
ck:
	m.StepsLeft = b - 1
	ic = Fn7527(m, cj, bq, ch, ci)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cn
	}
	dF = ic
	goto cl
cm:
	dG = dF
	goto p
ay:
	m.G0 = f + 16
	m.StepsLeft = b
	return dI
}
func Fn4545(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, w, aJ, aK, aL, aM, l, j, U, V, aN int32
	var aO, aP, aQ, aR, aS, aT, k, aU, aV, W, aW, X, Y, d, i, aX int32
	var Z, aa, ab, D, aY, ac, ad, aZ, a0, c, a1, ae, a2, a3, E, af int32
	var F, ag, G, a4, ah, a5, ai, n, a6, aj, H, I, a7, ak, a8, a9 int32
	var J, ba, K, bb, L, al, N, am, bc, x, bd, y, be, bf, an, bg int32
	var bh, bi, bj, ao, bk, ap, bl, aq, z, bm, bn, bo, bp, bq, br, o int32
	var bs, bt, bu, bv, bw, p, e, ar, as, at, bx, by, bz, bA, bB, bC int32
	var bD, au, bE, bF, q, O, bG, bH, A, bI, av, P, h, Q, R, bJ int32
	var aw, bK, bL, S, bM, r, ax, T, bN, ay, f, bO, bP, bQ, bR, bS int32
	var bT, bU, s, bV, bW, bX, az, bY, B, bZ, aA, b0, b1, b2, aB, aC int32
	var b3, b4, b5, t, u, v, b6, b7, b8, b9, ca, cb, C, cc, cd, ce int32
	var aD int64
	g = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	l = l0
	j = l1
	U = g
	V = g
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	k = g
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	Y = g
	d = U
	i = V
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	D = l
o:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(k == ac) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	c = D
c:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	I = c
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	J = I
d:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	z = J
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	B = z
A:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	aB = B
	aC = d
G:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = aJ
	j = aK
	U = aL
	V = aM
	goto i
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = v
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	m.StepsLeft = b
	return
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	k = aT
	goto k
l:
	aV = m.G0
	W = aV - 16
	m.G0 = W
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	X = aW & 31
	Y = base.B2i32(uint32(X-1) < 15)
	d = X
	i = W
	goto m
n:
	if Y != 0 {
		c = l
		goto c
	}
	if 31 < uint32(d) {
		J = l
		goto d
	}
	Z = int32(1) << (uint(d) % 32)
	if Z&337379328 != 0 {
		c = l
		goto c
	}
	aa = Z & -530448383
	if aa != 0 {
		I = aa
		goto t
	}
	ab = base.B2i32(d != 27)
	if d != 27 {
		J = ab
		goto d
	}
	D = ab
	goto o
p:
	ad = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16798350, ad)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		t = D
		u = d
		v = ad
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ae != a2 {
		goto K
	}
	E = c + 16
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	ai = Fn9848(m, 2004)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		aB = c
		aC = E
		goto G
	}
	n = ai
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n+2000))) = a6
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	aj = n
	H = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(aj+H<<2))) = j
	m.G0 = i + 16
	m.StepsLeft = b
	return
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = a3
	H = ae
	goto M
L:
	F = af - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	ag = c + 4
	G = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(G+2000)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a4
	ah = c + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(a5) <= uint32(F) {
		n = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	n = G
	goto e
u:
	m.StepsLeft = b - 1
	Fn4013(m, 16797936, 0)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a8 = m.G1
	if a8 == ak {
		t = I
		u = d
		v = ak
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	K = 0
	bb = m.G0
	L = bb - 16
	m.G0 = L
	al = *(*int32)(unsafe.Add(a, _consts[70]))
	if al == K {
		goto N
	}
	x = al
O:
	if x != 0 {
		goto P
	}
Q:
	y = x
f:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if be == 1 {
		goto R
	}
S:
	if y == 0 {
		goto T
	}
	ao = y + 328
U:
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bk
V:
	aq = ap
W:
	m.G0 = L + 16
	z = aq
	goto y
X:
	bl = *(*int32)(unsafe.Add(a, uint32(x+328)))
	aq = bl
	goto W
N:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	if N == 0 {
		y = K
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if am == 0 {
		y = K
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(am+12)))
	x = bc
	goto O
P:
	bd = *(*int32)(unsafe.Add(a, _consts[72]))
	if bd == 0 {
		goto X
	}
	goto Q
R:
	bf = *(*int32)(unsafe.Add(a, _consts[73]))
	an = bf + 616
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	if bg != 0 {
		ao = an
		goto U
	}
	goto S
T:
	bh = *(*int32)(unsafe.Add(a, _consts[73]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+32)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+328)))
	ap = bj
	goto V
z:
	bn = m.G1
	if bn == 2 {
		goto Y
	}
	p = z
	e = j
	ar = g
	as = g
	at = g
Z:
	bx = m.G1
	if bx == 2 {
		goto aa
	}
	au = g
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	q = ar
	O = as
ad:
	bG = m.G1
	if bG == 0 {
		goto ae
	}
	P = p
	h = q
	Q = O
	R = at
af:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(au == aw) != 0 {
		goto ag
	}
	S = P
ah:
	bM = m.G1
	if bM == 0 {
		goto ai
	}
	ay = h
aj:
	f = ay
a:
	bO = m.G1
	if bO == 0 {
		az = f
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bY = m.G1
	if bY == 1 {
		t = z
		u = d
		v = 2
		goto b
	}
	B = az
	goto A
Y:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = bs
	e = bt
	ar = bw
	as = bu
	at = bv
	goto Z
ak:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = h
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	az = 0
	goto g
aa:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	au = bD
	goto ab
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(p+536)))
	q = 0
	O = base.B2i32(uint32(e) < uint32(bF))
	goto ad
ae:
	if O != 0 {
		f = q
		goto a
	}
	if e&3 != 0 {
		f = q
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p+540)))
	if uint32(bH) < uint32(e) {
		f = q
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+524)))
	if A != 0 {
		goto al
	}
	av = 0
am:
	P = A
	h = 0
	Q = A + 8
	R = av
	goto af
al:
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	av = bI
	goto am
ag:
	m.StepsLeft = b - 1
	bK = Fn9821(m, e, Q, R, 4, 2528)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ak
	}
	S = bK
	goto ah
ai:
	if S == 0 {
		f = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if r == 0 {
		f = h
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(r+18))))
	if ax == 0 {
		f = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if uint32(e) < uint32(T) {
		f = h
		goto a
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(r+16))))
	if uint32(bN*ax+T) <= uint32(e) {
		f = h
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(r+8)))
	ay = base.B2i32(uint64(aD*base.I64_extend_i32_u(e-T)&281474976710655) < uint64(aD))
	goto aj
B:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	if B != 0 {
		goto an
	}
	aA = 16797887
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	goto C
an:
	aA = 16798271
	goto ao
D:
	m.StepsLeft = b - 1
	Fn4013(m, 16819624, i)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		t = B
		u = d
		v = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		t = aB
		u = aC
		v = 4
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, d, h, c, F, v, aa, ao, ap, aq, ar, as, bk, bl, bm int32
	var bn, bo, bp, bq, i, br, bs, at, au, bt, ab, w, f, bu, bv, bw int32
	var G, H, I, bx, av, ac, by, bz, y, bA, ad, aw, bB, J, j, bC int32
	var bD, ax, ay, bE, az, bF, aA, aB, ae, K, bG, aC, bH, aD, bI, x int32
	var bJ, aE, af, aF, L, N, bK, bL, bM, O, bN, bO, aG, aH, aI, aJ int32
	var bP, bQ, aK, bR, P, z, A, B, bS, Q, bT, aL, bU, bV, C, bW int32
	var ag, aM, bX, bY, R, S, s, T, bZ, aN, b0, b1, t, b2, ah, D int32
	var U, b3, b4, b5, aO, V, W, ai, b6, X, b7, aP, b8, b9, E, ca int32
	var aj, ak, aQ, aR, aS, aT, aU, aV, aW, aX, cb, aY, cc, Y, al, aZ int32
	var am, cd, a0, ce, cf, Z, cg, a1, a2, a3, ch, an, ci, k, l, n int32
	var o, p, q, r, cj, ck, cl, cm, cn, co, g, cp, cq, cr int32
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto c
	}
	d = l0
	h = l1
	c = l2
	F = l3
	v = l4
	aa = l5
	ao = u
	ap = u
	aq = u
	ar = u
	as = u
d:
	bk = m.G1
	if bk == 2 {
		goto e
	}
	i = u
f:
	br = m.G1
	if br == 0 {
		goto g
	}
	ab = ao
	w = aq
	f = ar
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	G = ab
	H = ap
	I = as
j:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(i == av) != 0 {
		goto k
	}
	y = G
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	J = y
	j = I
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	ae = J
	K = H
p:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	x = K
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	L = ae
	N = x
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	O = L
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	aG = O
x:
	aH = aG
	aI = N
	aJ = w
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	P = v
	z = aH
	A = aI
	B = aJ
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	Q = P
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	C = z
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	R = Q
	S = C
	s = A
	T = B
G:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	t = S
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	D = R
	U = T
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	b5 = m.G1
	if b5 == 0 {
		aU = D
		aV = t
		aW = s
		aX = U
		goto N
	}
	aO = D
	V = t
	W = s
	ai = U
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	X = aO
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 6) != 0 {
		goto R
	}
	E = W
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	aR = X
	aS = V
	aT = ai
U:
	aU = aR
	aV = aS
	aW = E
	aX = aT
N:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	Y = c
	al = aU
	aZ = aV
	am = aW
W:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 7) != 0 {
		goto X
	}
	Z = Y
Y:
	cg = m.G1
	if cg == 0 {
		goto Z
	}
aa:
	an = am
b:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a9
	h = bj
	c = ba
	F = bb
	v = bc
	aa = bd
	ao = be
	ap = bf
	aq = bg
	ar = bh
	as = bi
	goto d
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = r
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 44
	m.StepsLeft = b
	return 0
e:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
	goto f
g:
	bs = m.G0
	at = bs + -64
	m.G0 = at
	au = c + 24
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	ab = bt
	w = au
	f = at
	goto h
i:
	if ab != 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(c+20)))
		bw = *(*int32)(unsafe.Add(a, uint32(c)))
		G = bw >> 15
		H = 0
		I = bv
		goto j
	}
	an = 1
	goto b
k:
	ac = 0
	m.StepsLeft = b - 1
	by = Fn5414(m, d, G, I, 18, ac, ac)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = c
		l = v
		n = G
		o = H
		p = w
		q = I
		r = ac
		goto a
	}
	y = by
	goto l
m:
	ad = h + 12
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = y
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bB
	j = ad
	goto n
o:
	if J != 0 {
		L = J
		N = H
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ax = bD - -64
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		goto ac
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = bE + 36
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az
	aB = bF
ad:
	ae = aA
	K = aB
	goto p
ac:
	aA = ax
	aB = ay
	goto ad
q:
	aC = 0
	m.StepsLeft = b - 1
	bH = Fn5414(m, d, K, -1, 14, aC, aC)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bI = m.G1
	if bI == aD {
		k = c
		l = v
		n = ae
		o = K
		p = w
		q = j
		r = aD
		goto a
	}
	x = bH
	goto r
s:
	aE = h + 12
	af = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = af
	*(*int32)(unsafe.Add(a, uint32(aE))) = x
	aF = af + 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	aH = aF
	aI = x
	aJ = af
	goto y
u:
	m.StepsLeft = b - 1
	bL = Fn5421(m, d, h, L, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = c
		l = v
		n = L
		o = N
		p = w
		q = j
		r = 2
		goto a
	}
	O = bL
	goto v
w:
	bO = base.B2i32(O == 0)
	if O == 0 {
		an = N
		goto b
	}
	aG = bO
	goto x
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = c + 20
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = base.B2i32(v == 0)
	z = bR
	A = bQ >> 15
	B = aK
	goto A
B:
	if P != 0 {
		aO = P
		V = z
		W = A
		ai = B
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 5
	Q = f + 32
	goto C
D:
	aL = 1
	m.StepsLeft = b - 1
	bU = Fn5417(m, d, A, z, 56, aL, Q)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aL {
		k = c
		l = Q
		n = z
		o = A
		p = B
		q = j
		r = 3
		goto a
	}
	C = bU
	goto E
F:
	ag = h + 12
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = C
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 5
	R = bY >> 15
	S = bX
	s = ag
	T = f + 16
	goto G
H:
	aN = 1
	m.StepsLeft = b - 1
	b0 = Fn5417(m, d, R, S, 64, aN, T)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aN {
		k = c
		l = R
		n = S
		o = s
		p = T
		q = j
		r = 4
		goto a
	}
	t = b0
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = t
	D = aa + 3
	U = ah
	goto K
L:
	m.StepsLeft = b - 1
	Fn5553(m, d, h, c, D)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = c
		l = D
		n = t
		o = s
		p = U
		q = j
		r = 5
		goto a
	}
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 5
	X = f + 48
	goto Q
R:
	aP = 1
	m.StepsLeft = b - 1
	b8 = Fn5417(m, d, W, V, 64, aP, X)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aP {
		k = c
		l = X
		n = V
		o = W
		p = ai
		q = j
		r = 6
		goto a
	}
	E = b8
	goto S
T:
	aj = h + 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	aQ = ak + 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = E
	aR = aQ
	aS = aj
	aT = ak
	goto U
V:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	Y = cc
	al = aY >> 15
	aZ = aY
	am = 1
	goto W
X:
	a0 = 1
	m.StepsLeft = b - 1
	ce = Fn5417(m, d, al, Y, 15, a0, f)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == a0 {
		k = Y
		l = al
		n = aZ
		o = am
		p = aX
		q = j
		r = 7
		goto a
	}
	Z = ce
	goto Y
Z:
	a1 = h + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = Z
	a3 = F + 28
	ch = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ch + 1
	goto aa
ab:
	m.G0 = f - -64
	m.StepsLeft = b
	return an
}
func Fn5587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cy, cz, cA, cB, cC, i, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var d, e, l, be, bf, bg, H, C, x, cM, cN, cO, cP, cQ, cR, cS int32
	var j, cT, bh, bi, bj, bk, I, y, J, ay, bl, cU, K, W, cV, az int32
	var cW, bm, bn, X, aA, aB, bo, bp, bq, cX, br, bs, aC, bt, bu, bv int32
	var bw, bx, aD, aE, aF, aG, aH, cY, L, N, c, O, P, cZ, by, c0 int32
	var bz, c1, c2, c3, c4, c5, c6, c7, Y, c8, c9, da, db, dc, dd, de int32
	var df, bA, bB, dg, dh, bC, di, dj, dk, dl, dm, dn, bD, do, dp, dq int32
	var dr, ds, bE, dt, aI, du, aJ, dv, bF, dw, dx, dy, dz, dA, bG, dB int32
	var dC, Z, bH, dD, dE, dF, dG, dH, dI, dJ, bI, dK, dL, aK, dM, bJ int32
	var dN, dO, bK, dP, dQ, dR, dS, dT, dU, dV, bL, dW, dX, dY, bM, bN int32
	var dZ, bO, g, d0, aa, d1, bP, z, A, bQ, B, bR, d2, Q, bS, bT int32
	var R, S, ab, d3, ac, bU, bV, bW, bX, bY, aL, aM, bZ, b0, b1, b2 int32
	var b3, aN, b4, b5, d4, b6, b7, b8, b9, ca, cb, cc, D, T, aO, d5 int32
	var d6, d7, ad, d8, d9, ea, eb, ae, cd, ce, cf, af, ag, ah, ai, aj int32
	var ec, ed, U, ee, cg, ef, E, eg, eh, ei, ej, ek, F, el, em, en int32
	var eo, ep, eq, f, ch, ci, ak, aP, al, er, es, et, eu, ev, ew, ex int32
	var aQ, ey, aR, ez, cj, ck, am, aS, eA, aT, aU, aV, cl, eB, V, an int32
	var ao, ap, aq, eC, cm, eD, eE, aW, eF, aX, aY, aZ, a0, a1, eG, eH int32
	var cn, eI, co, ar, eJ, cp, cq, cr, cs, ct, cu, eK, eL, eM, eN, eO int32
	var eP, G, eQ, eR, eS, cv, eT, a2, eU, eV, eW, cw, cx, eX, a3, as int32
	var at, au, av, aw, eY, eZ, ax, e0, e1, e2, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, e3, e4, bd, e5, e6, e7, n, o, p, q, r, s, t int32
	var u, v, w, e8, e9, fa, fb, fc, fd, k, fe, ff, fg int32
	_ = d9
	h = 0
	cy = m.G1
	if cy == 2 {
		goto k
	}
	d = l0
	e = l1
	l = l2
	be = h
	bf = h
	bg = h
	H = h
	C = h
	x = h
l:
	cM = m.G1
	if cM == 2 {
		goto m
	}
	j = h
n:
	cT = m.G1
	if cT == 0 {
		goto o
	}
	I = h
	y = be
	J = bf
	ay = bg
	bl = h
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	L = l
	N = y
	c = J
	O = ay
	P = H
r:
	cZ = m.G1
	if L != 0 {
		goto s
	}
	by = 1
t:
	if by != 0 {
		goto u
	}
	aJ = C
v:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	bO = aJ
x:
	g = bO
y:
	d0 = m.G1
	if d0 != 0 {
		goto z
	}
	aa = base.B2i32(c <= 0)
A:
	d1 = m.G1
	if d1 == 0 {
		goto B
	}
	bP = aa
	z = x
C:
	A = bP
	bQ = N
	B = O
	bR = P
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	D = bQ
	T = B
	aO = bR
F:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	ad = aO
H:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	ce = A
	cf = ad
L:
	af = ce
	ag = D
	ah = T
	ai = cf
	aj = z
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	U = d
O:
	ee = m.G1
	if U != 0 {
		goto P
	}
	cg = 1
Q:
	if cg != 0 {
		goto R
	}
	cx = U
S:
	eX = m.G1
	if eX == 0 {
		goto T
	}
	a3 = cx
	as = af
	at = ag
	au = ah
	av = ai
	aw = aj
c:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	ax = a3
V:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	e2 = m.G1
	if e2 == 0 {
		goto Y
	}
	a4 = ax
	a5 = e
	a6 = as
	a7 = at
	a8 = c
	a9 = au
	ba = av
	bb = g
	bc = aw
d:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	bd = a4
aa:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(j == 7) != 0 {
		goto ab
	}
ac:
	e7 = m.G1
	if e7 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 36
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = cD
	e = cL
	l = cE
	be = cF
	bf = cG
	bg = cH
	H = cI
	C = cJ
	x = cK
	goto l
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = w
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = v
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 36
	m.StepsLeft = b
	return 0
m:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	j = cS
	goto n
o:
	bh = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = bi + l
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	I = bk
	y = bh
	J = bj
	ay = bk & 1
	bl = bi
	goto p
q:
	if ay == 0 {
		goto ae
	}
	az = l + 1
	cW = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(cW) < uint32(az) {
		a4 = d
		a5 = e
		a6 = l
		a7 = y
		a8 = J
		a9 = az
		ba = H
		bb = C
		bc = x
		goto d
	}
	aE = y
	aF = int32(uint32(I) >> 1)
	aG = az
	aH = H
e:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	L = base.B2i32(0 <= cY)
	N = aE
	c = aF
	O = aG
	P = aH
	goto r
af:
	bm = K - 1
	bn = 3
	X = bm & bn
	if uint32(K-2) < uint32(bn) {
		goto ag
	}
	aA = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA + 4
	if bm&-4 != aB {
		aA = aB
		goto ah
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aB+J-3)))
	bp = 16711935
	bq = base.I32_rotr(bo&bp, int32(8)) | base.I32_rotr(bo, int32(24))&bp
	cX = base.B2i32(X == 0)
	if X == 0 {
		aE = X
		aF = bq
		aG = W
		aH = cX
		goto e
	}
	br = bq
	bs = aA + 5
ai:
	aC = bl + (bs + l)
	bt = X
	bu = br
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bw = bv | bu<<8
	bx = 1
	aD = bt - bx
	if aD != 0 {
		aC = aC + bx
		bt = aD
		bu = bw
		goto aj
	}
	aE = aD
	aF = bw
	aG = W
	aH = bv
	goto e
ae:
	if I != 0 {
		goto ak
	}
	K = 9
al:
	W = K + l
	cV = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(W) <= uint32(cV) {
		goto af
	}
	a4 = d
	a5 = e
	a6 = l
	a7 = y
	a8 = J
	a9 = W
	ba = H
	bb = C
	bc = x
	goto d
ak:
	K = base.I32_ctz(I) + 1
	goto al
ag:
	br = int32(uint32(I) >> (uint(K) % 32))
	bs = 1
	goto ai
s:
	by = cZ
	goto t
u:
	c0 = m.G1
	bz = 0
	if base.B2i32(c0 == bz)|base.B2i32(j == bz) != 0 {
		goto am
	}
	aI = C
an:
	du = m.G1
	if du == 0 {
		g = aI
		goto y
	}
	aJ = aI
	goto v
am:
	c1 = m.G1
	if c1 == 2 {
		goto ao
	}
	Y = c
ap:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aq
	}
	bA = 0
ar:
	if base.B2i32(c8 == 0)|base.B2i32(bA == 0) != 0 {
		goto as
	}
	bC = Y
at:
	di = m.G1
	if di == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		n = d
		o = e
		p = L
		q = N
		r = c
		s = O
		t = P
		u = C
		v = x
		w = 0
		goto a
	}
	aI = bE
	goto an
ao:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	Y = c7
	goto ap
av:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bB
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bD
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = Y
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bD
	bE = 0
	goto f
aq:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bA = df
	goto ar
as:
	bB = 0
	m.StepsLeft = b - 1
	dg = Fn3063(m, bB, Y)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto av
	}
	bC = dg
	goto at
au:
	bE = bC
	goto f
w:
	bF = 0
	dw = m.G1
	if dw == 2 {
		goto aw
	}
	Z = c
	bH = bF
ax:
	dD = m.G1
	if dD == 2 {
		goto ay
	}
	bI = bF
az:
	dK = m.G1
	if dK == 0 {
		goto aA
	}
	aK = bH
aB:
	dM = m.G1
	bJ = 0
	if base.B2i32(dM == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aC
	}
	bK = Z
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bN = 1
	dZ = m.G1
	if dZ == bN {
		n = d
		o = e
		p = L
		q = N
		r = c
		s = O
		t = P
		u = aJ
		v = x
		w = bN
		goto a
	}
	bO = bM
	goto x
aw:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	Z = dB
	bH = dC
	goto ax
aF:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Z
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aK
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bM = 0
	goto g
ay:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bI = dJ
	goto az
aA:
	dL = *(*int32)(unsafe.Add(a, _consts[74]))
	aK = dL
	goto aB
aC:
	m.StepsLeft = b - 1
	dN = Fn3063(m, aK, Z)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aF
	}
	bK = dN
	goto aD
aE:
	bM = bK
	goto g
z:
	aa = L
	goto A
B:
	if aa != 0 {
		af = aa
		ag = N
		ah = O
		ai = P
		aj = x
		goto M
	}
	bP = 0
	z = d - -64
	goto C
E:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = bS + B
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if R&1 == 0 {
		goto aG
	}
	ac = B + 1
	bU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bV = base.B2i32(uint32(bU) < uint32(ac))
	if uint32(bU) < uint32(ac) {
		a3 = d
		as = A
		at = Q
		au = ac
		av = bV
		aw = z
		goto c
	}
	ca = int32(uint32(R) >> 1)
	cb = ac
	cc = bV
aH:
	D = ca
	T = cb
	aO = cc
	goto F
aI:
	bW = S - 1
	bX = 3
	bY = bW & bX
	if uint32(S-2) < uint32(bX) {
		goto aJ
	}
	aL = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aL + 4
	if aM != bW&-4 {
		aL = aM
		goto aK
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM+bT-3)))
	b0 = 16711935
	b1 = base.I32_rotr(bZ&b0, int32(8)) | base.I32_rotr(bZ, int32(24))&b0
	if bY == 0 {
		b9 = b1
		goto aL
	}
	b2 = b1
	b3 = aL + 5
aM:
	aN = bS + (b3 + B)
	b4 = b2
	b5 = bY
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	b6 = d4 | b4<<8
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		aN = aN + b7
		b4 = b6
		b5 = b8
		goto aN
	}
	b9 = b6
aL:
	ca = b9
	cb = ab
	cc = ab
	goto aH
aG:
	if R != 0 {
		goto aO
	}
	S = 9
aP:
	ab = S + B
	d3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(ab) <= uint32(d3) {
		goto aI
	}
	a3 = d
	as = A
	at = Q
	au = B
	av = ab
	aw = z
	goto c
aO:
	S = base.I32_ctz(R) + 1
	goto aP
aJ:
	b2 = int32(uint32(R) >> (uint(S) % 32))
	b3 = 1
	goto aM
G:
	m.StepsLeft = b - 1
	d6 = Fn5435(m, d, D)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		n = d
		o = e
		p = A
		q = D
		r = c
		s = T
		t = aO
		u = g
		v = z
		w = 2
		goto a
	}
	ad = d6
	goto H
I:
	m.StepsLeft = b - 1
	d9 = Fn3077(m, g, ad)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = d
		o = e
		p = A
		q = D
		r = c
		s = T
		t = ad
		u = g
		v = z
		w = 3
		goto a
	}
	goto J
K:
	ae = A + 1
	cd = base.B2i32(c != ae)
	if c != ae {
		A = ae
		bQ = D
		B = T
		bR = cd
		goto D
	}
	ce = ae
	cf = cd
	goto L
N:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = base.B2i32(ed&64 == 0)
	goto O
P:
	cg = ee
	goto Q
R:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 4) != 0 {
		goto aQ
	}
	a2 = U
aR:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 5) != 0 {
		goto aS
	}
	cw = a2
aT:
	cx = cw
	goto S
aQ:
	E = 0
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	f = g
	ch = E
	ci = E
	ak = E
	aP = E
	al = E
aV:
	er = m.G1
	if er == 2 {
		goto aW
	}
	aQ = E
aX:
	ey = m.G1
	if ey != 0 {
		goto aY
	}
	aR = base.B2i32(f == 0)
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	am = aR
	aS = ci
a1:
	eA = m.G1
	if eA == 0 {
		goto a2
	}
	V = am
	an = aS
	ao = ak
	ap = aP
	aq = al
a3:
	eC = m.G1
	cm = 0
	if base.B2i32(eC == cm)|base.B2i32(aQ == cm) != 0 {
		goto a4
	}
	aW = an
a5:
	eF = m.G1
	if eF == 0 {
		goto a6
	}
a7:
	aX = V
	aY = aW
	aZ = ao
	a0 = ap
	a1 = aq
h:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aQ == 1) != 0 {
		goto a8
	}
	co = f
a9:
	ar = co
b:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = m.G1
	if eT == 1 {
		n = U
		o = e
		p = af
		q = ag
		r = c
		s = ah
		t = ai
		u = g
		v = aj
		w = 4
		goto a
	}
	a2 = cv
	goto aR
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 24
	ek = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	em = *(*int32)(unsafe.Add(a, uint32(F)+4))
	en = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f = el
	ch = em
	ci = eq
	ak = en
	aP = eo
	al = ep
	goto aV
j:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = cu
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ct
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	cv = 0
	goto i
aW:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aQ = ex
	goto aX
aY:
	aR = ch
	goto aZ
a0:
	if aR != 0 {
		ar = f
		goto b
	}
	if f&3 != 0 {
		ar = f
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = cj & 2048
	if ck != 0 {
		ar = f
		goto b
	}
	am = cj & 16789504
	aS = ck
	goto a1
a2:
	if am != 0 {
		aX = am
		aY = aS
		aZ = ak
		a0 = aP
		a1 = al
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aU = f + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= aT {
		aX = aT
		aY = aV
		aZ = ak
		a0 = aU
		a1 = al
		goto h
	}
	cl = f + 20
	eB = *(*int32)(unsafe.Add(a, uint32(cl)))
	V = aT
	an = aV
	ao = eB
	ap = aU
	aq = cl
	goto a3
a4:
	m.StepsLeft = b - 1
	eD = Fn4613(m, ao, V, 4, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		cp = V
		cq = an
		cr = ao
		cs = ap
		ct = aq
		cu = 0
		goto j
	}
	aW = eD
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ap))) = V
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
	goto a7
a8:
	m.StepsLeft = b - 1
	eH = Fn6077(m, f)
	a = m.M
	b = m.StepsLeft
	cn = 1
	eI = m.G1
	if eI == cn {
		cp = aX
		cq = aY
		cr = aZ
		cs = a0
		ct = a1
		cu = cn
		goto j
	}
	co = eH
	goto a9
ba:
	cv = ar
	goto i
aS:
	m.StepsLeft = b - 1
	eV = Fn6658(m, g)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		n = a2
		o = e
		p = af
		q = ag
		r = c
		s = ah
		t = ai
		u = g
		v = aj
		w = 5
		goto a
	}
	cw = eV
	goto aT
T:
	m.StepsLeft = b
	return g
U:
	eZ = *(*int32)(unsafe.Add(a, _consts[62]))
	ax = eZ
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16889301, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		n = ax
		o = e
		p = as
		q = at
		r = c
		s = au
		t = av
		u = g
		v = aw
		w = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	e4 = *(*int32)(unsafe.Add(a, _consts[62]))
	bd = e4
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, bd, 16889301, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		n = bd
		o = a5
		p = a6
		q = a7
		r = a8
		s = a9
		t = ba
		u = bb
		v = bc
		w = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cJ, cK, cL, cM, cN, f, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, d, v, N, ay, bf, az, aA, aB, aC, bg, aD, cZ, c0, c1 int32
	var c2, c3, c4, c5, e, c6, c7, bh, aE, w, c8, bi, bj, c9, da, db int32
	var dc, dd, aF, de, df, dg, O, aG, bk, dh, di, dj, dk, dl, dm, dn int32
	var bl, do, dp, aH, dq, bm, bn, dr, ds, bo, dt, du, dv, dw, dx, dy int32
	var dz, aI, dA, dB, dC, bp, dD, c, dE, bq, br, bs, P, bt, bu, bv int32
	var bw, dF, bx, by, r, x, Q, C, bz, dG, y, dH, E, dI, bA, dJ int32
	var aJ, dK, dL, bB, aK, dM, bC, dN, dO, dP, dQ, dR, aL, dS, dT, dU int32
	var aM, F, aN, dV, dW, dX, dY, dZ, d0, d1, aO, d2, d3, R, d4, bD int32
	var bE, d5, d6, S, d7, d8, aP, d9, ea, bF, eb, bG, ec, bH, bI, bJ int32
	var ed, ee, ef, eg, eh, ei, aQ, ej, ek, el, bK, em, bL, en, bM, bN int32
	var bO, z, aR, eo, bP, bQ, bR, T, bS, U, V, W, X, ep, bT, aS int32
	var eq, er, es, bU, Y, Z, aa, ab, ac, s, et, bV, eu, ev, bW, ew int32
	var bX, bY, bZ, b0, b1, ad, b2, b3, b4, ex, b5, b6, ae, t, A, b7 int32
	var D, ey, B, ez, G, eA, b8, eB, b9, eC, eD, ca, aT, eE, cb, eF int32
	var eG, eH, eI, eJ, aU, eK, eL, eM, aV, H, aW, eN, eO, eP, eQ, eR int32
	var eS, eT, aX, eU, eV, af, eW, cc, cd, eX, eY, ag, eZ, e0, aY, e1 int32
	var e2, ce, e3, cf, e4, cg, ch, ci, e5, e6, e7, e8, e9, fa, aZ, fb int32
	var fc, fd, cj, fe, ck, ff, cl, cm, cn, I, fg, co, cp, cq, ah, cr int32
	var ai, aj, ak, al, fh, cs, a0, fi, fj, fk, ct, am, an, ao, J, K int32
	var fl, fm, cu, fn, fo, fp, fq, fr, ap, fs, ft, fu, fv, a1, a2, L int32
	var cv, fw, fx, fy, fz, fA, fB, fC, cw, fD, fE, a3, a4, fF, cx, fG int32
	var fH, cy, fI, fJ, fK, fL, fM, fN, fO, aq, fP, fQ, fR, cz, fS, cA int32
	var fT, fU, a5, ar, as, at, fV, cB, fW, au, fX, cC, fY, fZ, cD, a6 int32
	var f0, a7, f1, f2, f3, a8, f4, a9, f5, f6, f7, f8, f9, av, ga, gb int32
	var gc, gd, ba, bb, cE, cF, ge, gf, gg, gh, gi, gj, gk, cG, gl, gm int32
	var aw, gn, bc, bd, be, gp, cH, cI, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, ax, gz, gA, gB, gC, gD, g, h, i, j, k, l, n, o, p int32
	var gE, gF, gG, gH, gI, gJ, q, gK, gL, gM int32
	_ = gq
	u = 0
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	d = l0
	v = l1
	N = l2
	ay = l3
	bf = u
	az = u
	aA = u
	aB = u
	aC = u
	bg = u
	aD = u
n:
	cZ = m.G1
	if cZ == 2 {
		goto o
	}
	e = u
p:
	c6 = m.G1
	if c6 == 0 {
		goto q
	}
	aE = bf
	w = bg
r:
	c8 = m.G1
	bi = 0
	if base.B2i32(c8 == bi)|base.B2i32(e == bi) != 0 {
		goto s
	}
	c = aB
t:
	dE = m.G1
	if dE == 0 {
		goto u
	}
	br = az
	bs = aA
v:
	P = aE
	bt = br
	bu = bs
	bv = aC
	bw = aD
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto x
	}
	bx = P
	by = bv
y:
	r = bx
	x = bt
	Q = bu
	C = by
	bz = bw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG != 0 {
		goto A
	}
	y = base.B2i32(v&x == 0)
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
	E = Q
D:
	dI = m.G1
	if E != 0 {
		goto E
	}
	bA = 1
F:
	if bA != 0 {
		goto G
	}
	aK = E
H:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bL = C
J:
	en = m.G1
	if en == 0 {
		goto K
	}
	z = aK
	aR = bL
L:
	eo = m.G1
	if eo == 0 {
		goto M
	}
	U = r
	V = x
	W = aR
	X = y
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	aS = v
P:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	bU = aS
R:
	Y = bU
	Z = U
	aa = V
	ab = z
	ac = W
	s = X
c:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	bW = Y
T:
	ew = m.G1
	if ew == 0 {
		goto U
	}
	bY = bW
	bZ = Z
	b0 = aa
V:
	b1 = bY
	ad = bZ
	b2 = b0
	b3 = ab
	b4 = ac
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto X
	}
	b5 = ad
	b6 = b4
Y:
	ae = b1
	t = b5
	A = b2
	b7 = b3
	D = b6
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey != 0 {
		goto aa
	}
	B = base.B2i32(N&A == 0)
ab:
	ez = m.G1
	if ez == 0 {
		goto ac
	}
	G = ae
ad:
	eA = m.G1
	if G != 0 {
		goto ae
	}
	b8 = 1
af:
	if b8 != 0 {
		goto ag
	}
	aT = G
ah:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	ck = aT
aj:
	ff = m.G1
	if ff == 0 {
		goto ak
	}
	I = ck
al:
	fg = m.G1
	if fg == 0 {
		goto am
	}
	ai = t
	aj = A
	ak = B
	al = D
an:
	fh = m.G1
	if fh == 0 {
		goto ao
	}
	a0 = I
ap:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	ct = a0
ar:
	am = ct
	an = ai
	ao = aj
	J = ak
	K = al
d:
	fl = m.G1
	if fl == 0 {
		goto as
	}
at:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	cA = am
av:
	fT = m.G1
	if fT == 0 {
		goto aw
	}
	ar = cA
	as = an
	at = ao
ax:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	au = ar
az:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
	cD = au
aB:
	a6 = cD
e:
	f0 = m.G1
	if f0 != 0 {
		goto aC
	}
	a7 = base.B2i32(c == 2)
aD:
	f1 = m.G1
	if f1 == 0 {
		goto aE
	}
	a8 = d
aF:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
b:
	gD = m.G1
	if gD == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 44
	cN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = cO
	v = cY
	N = cP
	ay = cQ
	bf = cR
	az = cS
	aA = cU
	aB = cT
	aC = cV
	bg = cW
	aD = cX
	goto n
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = p
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = o
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 44
	m.StepsLeft = b
	return 0
o:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	e = c5
	goto p
q:
	c7 = m.G0
	bh = c7 - 16
	m.G0 = bh
	aE = 0
	w = bh
	goto r
s:
	bj = 0
	c9 = m.G1
	if c9 == 2 {
		goto aI
	}
	O = 16993776
	aG = 11
	bk = bj
aJ:
	dh = m.G1
	if dh == 2 {
		goto aK
	}
	bl = bj
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	aH = bk
aN:
	dq = m.G1
	bm = 0
	if base.B2i32(dq == bm)|base.B2i32(bl == bm) != 0 {
		goto aO
	}
	bo = O
aP:
	dt = m.G1
	if dt == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		g = d
		h = v
		i = aE
		j = az
		k = aA
		l = aB
		n = aC
		o = aD
		p = 0
		goto a
	}
	c = bp
	goto t
aI:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	df = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	O = de
	aG = df
	bk = dg
	goto aJ
aR:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bn
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = O
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	bp = 0
	goto f
aK:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bl = dn
	goto aL
aM:
	dp = *(*int32)(unsafe.Add(a, _consts[69]))
	aH = dp
	goto aN
aO:
	bn = 0
	m.StepsLeft = b - 1
	dr = Fn7552(m, aH, O, aG, bn)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aR
	}
	bo = dr
	goto aP
aQ:
	bp = bo
	goto f
u:
	bq = 1
	br = bq
	bs = bq
	goto v
x:
	bx = P + 1
	by = P<<3 + 18073376
	goto y
A:
	y = bz
	goto B
C:
	if y != 0 {
		z = Q
		aR = C
		goto L
	}
	E = Q & 1
	goto D
E:
	bA = dI
	goto F
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 1) != 0 {
		goto aS
	}
	bB = E
aT:
	aK = bB
	goto H
aS:
	aJ = 1
	m.StepsLeft = b - 1
	dK = Fn7565(m, c, 16777336, aJ)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aJ {
		g = d
		h = v
		i = r
		j = x
		k = E
		l = c
		n = C
		o = y
		p = aJ
		goto a
	}
	bB = dK
	goto aT
I:
	bC = 0
	dN = m.G1
	if dN == 2 {
		goto aU
	}
	aM = c
	F = C
	aN = bC
aV:
	dV = m.G1
	if dV == 2 {
		goto aW
	}
	aO = bC
aX:
	d2 = m.G1
	if d2 == 0 {
		goto aY
	}
	R = aM
aZ:
	d4 = m.G1
	bD = 0
	if base.B2i32(d4 == bD)|base.B2i32(aO == bD) != 0 {
		goto a0
	}
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	S = R
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
	aP = aN
a5:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aO == 1) != 0 {
		goto a6
	}
	bG = S
a7:
	ec = m.G1
	if ec == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		g = d
		h = v
		i = r
		j = x
		k = aK
		l = c
		n = C
		o = y
		p = 2
		goto a
	}
	bL = bK
	goto J
aU:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = dS
	F = dT
	aN = dU
	goto aV
h:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bJ
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bI
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bK = 0
	goto g
aW:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aO = d1
	goto aX
aY:
	if F != 0 {
		S = aM
		goto a3
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[34]))
	R = d3
	goto aZ
a0:
	bE = 0
	m.StepsLeft = b - 1
	Fn3993(m, R, 16845420, bE)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bH = R
		bI = aN
		bJ = bE
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	d8 = Fn9840(m, F)
	a = m.M
	b = m.StepsLeft
	aP = d8
	goto a5
a6:
	m.StepsLeft = b - 1
	ea = Fn7565(m, S, F, aP)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eb = m.G1
	if eb == bF {
		bH = S
		bI = aP
		bJ = bF
		goto h
	}
	bG = ea
	goto a7
a8:
	bK = bG
	goto g
K:
	bM = x << 1
	bN = 0
	bO = base.B2i32(r != 13)
	if r != 13 {
		P = r
		bt = bM
		bu = bN
		bv = bO
		bw = y
		goto w
	}
	Y = v
	Z = r
	aa = bM
	ab = bN
	ac = bO
	s = y
	goto c
M:
	bP = aR + 8
	bQ = 1
	bR = x << (uint(bQ) % 32)
	T = r + bQ
	bS = base.B2i32(T != 14)
	if T != 14 {
		r = T
		x = bR
		Q = z
		C = bP
		bz = bS
		goto z
	}
	U = T
	V = bR
	W = bP
	X = bS
	goto N
O:
	bT = base.B2i32(z&1 == 0)
	if z&1 == 0 {
		Y = bT
		Z = U
		aa = V
		ab = z
		ac = W
		s = X
		goto c
	}
	aS = bT
	goto P
Q:
	m.StepsLeft = b - 1
	er = Fn7565(m, c, 18073364, 4)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = d
		h = aS
		i = U
		j = V
		k = z
		l = c
		n = W
		o = X
		p = 3
		goto a
	}
	bU = er
	goto R
S:
	bV = 4
	m.StepsLeft = b - 1
	eu = Fn7565(m, c, 16988721, bV)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = d
		h = Y
		i = Z
		j = aa
		k = ab
		l = c
		n = ac
		o = s
		p = bV
		goto a
	}
	bW = eu
	goto T
U:
	bX = 1
	bY = bX
	bZ = 0
	b0 = bX
	goto V
X:
	b5 = ad + 1
	b6 = ad<<3 + 18073376
	goto Y
aa:
	B = b7
	goto ab
ac:
	if B != 0 {
		I = ae
		goto al
	}
	G = ae & 1
	goto ad
ae:
	b8 = eA
	goto af
ag:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 5) != 0 {
		goto a9
	}
	ca = G
ba:
	aT = ca
	goto ah
a9:
	b9 = 1
	m.StepsLeft = b - 1
	eC = Fn7565(m, c, 16777336, b9)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == b9 {
		g = d
		h = G
		i = t
		j = A
		k = B
		l = c
		n = D
		o = s
		p = 5
		goto a
	}
	ca = eC
	goto ba
ai:
	cb = 0
	eF = m.G1
	if eF == 2 {
		goto bb
	}
	aV = c
	H = D
	aW = cb
bc:
	eN = m.G1
	if eN == 2 {
		goto bd
	}
	aX = cb
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
	af = aV
bg:
	eW = m.G1
	cc = 0
	if base.B2i32(eW == cc)|base.B2i32(aX == cc) != 0 {
		goto bh
	}
bi:
	eY = m.G1
	if eY == 0 {
		goto bj
	}
	ag = af
bk:
	eZ = m.G1
	if eZ == 0 {
		goto bl
	}
	aY = aW
bm:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
	cf = ag
bo:
	e4 = m.G1
	if e4 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fe = m.G1
	if fe == 1 {
		g = d
		h = aT
		i = t
		j = A
		k = B
		l = c
		n = D
		o = s
		p = 6
		goto a
	}
	ck = cj
	goto aj
bb:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aU)))
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = eK
	H = eL
	aW = eM
	goto bc
j:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ci
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cg
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ch
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	cj = 0
	goto i
bd:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aX = eT
	goto be
bf:
	if H != 0 {
		ag = aV
		goto bk
	}
	eV = *(*int32)(unsafe.Add(a, _consts[34]))
	af = eV
	goto bg
bh:
	cd = 0
	m.StepsLeft = b - 1
	Fn3993(m, af, 16845420, cd)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		cg = af
		ch = aW
		ci = cd
		goto j
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	e0 = Fn9840(m, H)
	a = m.M
	b = m.StepsLeft
	aY = e0
	goto bm
bn:
	m.StepsLeft = b - 1
	e2 = Fn7565(m, ag, H, aY)
	a = m.M
	b = m.StepsLeft
	ce = 1
	e3 = m.G1
	if e3 == ce {
		cg = ag
		ch = aY
		ci = ce
		goto j
	}
	cf = e2
	goto bo
bp:
	cj = cf
	goto i
ak:
	cl = A << 1
	cm = 0
	cn = base.B2i32(t != 13)
	if t != 13 {
		b1 = cm
		ad = t
		b2 = cl
		b3 = B
		b4 = cn
		goto W
	}
	am = cm
	an = t
	ao = cl
	J = B
	K = cn
	goto d
am:
	co = D + 8
	cp = 1
	cq = A << (uint(cp) % 32)
	ah = t + cp
	cr = base.B2i32(ah != 14)
	if ah != 14 {
		ae = I
		t = ah
		A = cq
		b7 = cr
		D = co
		goto Z
	}
	ai = ah
	aj = cq
	ak = cr
	al = co
	goto an
ao:
	cs = base.B2i32(I&1 == 0)
	if I&1 == 0 {
		am = cs
		an = ai
		ao = aj
		J = ak
		K = al
		goto d
	}
	a0 = cs
	goto ap
aq:
	m.StepsLeft = b - 1
	fj = Fn7565(m, c, 18073364, 4)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		g = d
		h = a0
		i = ai
		j = aj
		k = ak
		l = c
		n = al
		o = s
		p = 7
		goto a
	}
	ct = fj
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	goto at
au:
	cu = 0
	fn = m.G1
	if fn == 2 {
		goto bq
	}
	a1 = c
	a2 = 17006302
	L = w
	cv = cu
br:
	fw = m.G1
	if fw == 2 {
		goto bs
	}
	cw = cu
bt:
	fD = m.G1
	if fD == 0 {
		goto bu
	}
	a4 = cv
bv:
	fF = m.G1
	cx = 0
	if base.B2i32(fF == cx)|base.B2i32(cw == cx) != 0 {
		goto bw
	}
	cy = L
bx:
	fI = m.G1
	if fI == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fS = m.G1
	if fS == 1 {
		g = d
		h = am
		i = an
		j = ao
		k = J
		l = c
		n = K
		o = s
		p = 8
		goto a
	}
	cA = cz
	goto av
bq:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	a1 = fs
	a2 = ft
	L = fu
	cv = fv
	goto br
bz:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	cz = 0
	goto k
bs:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cw = fC
	goto bt
bu:
	fE = m.G0
	a3 = fE - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = L
	a4 = a3
	goto bv
bw:
	m.StepsLeft = b - 1
	fG = Fn7440(m, a1, a2, L)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bz
	}
	cy = fG
	goto bx
by:
	m.G0 = a4 + 16
	cz = cy
	goto k
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(d+180)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+176)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a5
	ar = base.B2i32(a5 == 2)
	as = fU
	at = a5
	goto ax
ay:
	if ar != 0 {
		a6 = ar
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at+12)))
	fW = base.B2i32(cB == 0)
	if cB == 0 {
		a6 = fW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+176))) = 2
	au = w + 12
	goto az
aA:
	cC = 1
	m.StepsLeft = b - 1
	fY = Fn5078(m, cC, au, as)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cC {
		g = d
		h = au
		i = as
		j = at
		k = J
		l = c
		n = K
		o = s
		p = 9
		goto a
	}
	cD = fY
	goto aB
aC:
	a7 = a6
	goto aD
aE:
	if a7 != 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f2 == 0 {
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d+180)))
	a8 = f3
	goto aF
aG:
	a9 = 0
	f5 = m.G1
	if f5 == 2 {
		goto bA
	}
	ba = a8
	bb = c
	cE = a9
	cF = a9
bB:
	ge = m.G1
	if ge == 2 {
		goto bC
	}
	cG = a9
bD:
	gl = m.G1
	if gl == 0 {
		goto bE
	}
	bc = bb
	bd = cE
	be = cF
bF:
	gp = m.G1
	cH = 0
	if base.B2i32(gp == cH)|base.B2i32(cG == cH) != 0 {
		goto bG
	}
bH:
	gs = m.G1
	if gs == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gC = m.G1
	if gC == 1 {
		g = a8
		h = a7
		i = as
		j = at
		k = J
		l = c
		n = K
		o = s
		p = 10
		goto a
	}
	goto b
bA:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(av)))
	gb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ba = ga
	bb = gb
	cE = gd
	cF = gc
	goto bB
bJ:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ba
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bd
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	goto l
bC:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cG = gk
	goto bD
bE:
	gm = m.G0
	aw = gm - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bb
	gn = *(*int32)(unsafe.Add(a, _consts[75]))
	bc = gn
	bd = aw + 12
	be = aw
	goto bF
bG:
	cI = 1
	m.StepsLeft = b - 1
	gq = Fn8712(m, ba, bc, cI, bd)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == cI {
		goto bJ
	}
	goto bH
bI:
	m.G0 = be + 16
	goto l
aH:
	m.G0 = w + 16
	m.StepsLeft = b
	return N
}
func Fn6342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, aQ, aR, aS, aT, aU, q, aV, aW, aX, aY, aZ, a0, g, b, h int32
	var i, V, o, a1, a2, a3, a4, a5, a6, a7, w, a8, a9, r, ba, bb int32
	var W, x, X, Y, bc, Z, bd, be, P, bf, aa, bg, bh, B, bi, bj int32
	var ab, bk, e, bl, ac, ad, ae, bm, af, bn, ag, ah, ai, aj, ak, Q int32
	var bo, s, j, al, bp, am, bq, br, an, bs, t, C, D, bt, bu, bv int32
	var d, bw, ao, ap, aq, ar, as, at, R, au, av, bx, by, aw, ax, ay int32
	var bz, az, bA, aA, aB, aC, bB, E, k, F, aD, G, bC, aE, bD, l int32
	var bE, aF, bF, aG, S, aH, bG, bH, T, bI, aI, bJ, aJ, U, aK, p int32
	var u, n, y, z, bK, bL, H, bM, bN, bO, f, bP, aL, aM, bQ, bR int32
	var I, J, K, L, N, O, bS, bT, bU, bV, bW, bX, v, bY, bZ, b0 int32
	var aN, b1, b2, aO, b3, b4, b5, b6, b7, b8, aP, b9, ca int64
	A = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	g = l0
	b = l1
	h = l2
	i = l3
	V = A
	o = A
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	w = A
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	r = V
k:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto l
	}
	switch r {
	case 0:
		E = g
		k = h
		F = i
		aD = r
		G = o
		goto c
	case 1:
		s = g
		j = h
		al = r
		goto d
	default:
		p = g
		u = h
		n = i
		y = r
		z = o
	case 3:
		goto m
	}
a:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	H = y
o:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(w == 3) != 0 {
		goto p
	}
	f = H
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = aV
	b = a0
	h = aW
	i = aX
	V = aY
	o = aZ
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = c
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	w = a7
	goto i
j:
	if h != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(b)))
		r = int32(uint32(a9)>>8)&127 - 76
		goto k
	}
	m.StepsLeft = c
	return b
c:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	p = E
	u = k
	n = F
	y = aD
	z = G
	goto a
d:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	t = i
	C = al
	D = o
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 2) != 0 {
		goto v
	}
	d = C
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	E = s
	k = j
	F = t
	aD = d
	G = D
	goto c
e:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	s = aj
	j = ak
	al = Q
	goto d
l:
	x = r
	X = A
z:
	if X != 0 {
		goto A
	}
	Y = 1
B:
	if Y != 0 {
		goto C
	}
	aa = x
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	B = aa
F:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(w == 1) != 0 {
		goto G
	}
	e = B
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	ah = g
	ai = h
J:
	aj = ah
	ak = ai
	Q = e
	goto e
m:
	W = *(*int32)(unsafe.Add(a, uint32(b+24)))
	x = W
	X = base.B2i32(W == 0)
	goto z
A:
	Y = ba
	goto B
C:
	bc = m.G1
	Z = 0
	if base.B2i32(bc == Z)|base.B2i32(w == Z) != 0 {
		goto K
	}
	P = x
L:
	bf = m.G1
	if bf == 0 {
		aj = g
		ak = h
		Q = P
		goto e
	}
	aa = P
	goto D
K:
	m.StepsLeft = c - 1
	bd = Fn6342(m, g, x, h, i)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		I = g
		J = h
		K = i
		L = x
		N = o
		O = 0
		goto b
	}
	P = bd
	goto L
E:
	bh = *(*int32)(unsafe.Add(a, uint32(g+204)))
	B = bh
	goto F
G:
	m.StepsLeft = c - 1
	bj = Fn5868(m, B, 43, 36)
	a = m.M
	c = m.StepsLeft
	ab = 1
	bk = m.G1
	if bk == ab {
		I = g
		J = h
		K = i
		L = B
		N = o
		O = ab
		goto b
	}
	e = bj
	goto H
I:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aN
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b2
	ac = g + 208
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = h
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ad
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bm << 15
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | bn&32767
	ag = e + 28
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	ah = ag
	ai = af
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Q
	m.StepsLeft = c
	return b
t:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = base.B2i32(am&32512 != 11008)
	if am&32512 != 11008 {
		p = s
		u = j
		n = i
		y = bq
		z = o
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(s+204)))
	an = b + 28
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	t = bs
	C = br
	D = an
	goto u
v:
	m.StepsLeft = c - 1
	bu = Fn5868(m, C, 43, 36)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		I = s
		J = j
		K = t
		L = C
		N = D
		O = 2
		goto b
	}
	d = bu
	goto w
x:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aO
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	ao = 12
	ap = d + ao
	b3 = *(*int64)(unsafe.Add(a, uint32(t+ao)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b3
	aq = 4
	ar = t + aq
	b4 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = b4
	as = s + 208
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at + R
	au = 32
	av = d + au
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = t
	*(*int32)(unsafe.Add(a, uint32(d+20))) = at
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx&32767 | by<<15
	aw = 28
	ax = d + aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	ay = j + aw
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz + R
	az = *(*int32)(unsafe.Add(a, uint32(j+au)))
	if az != 0 {
		goto M
	}
	aA = j
N:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
	aB = 12
	aC = j + aB
	b5 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b5
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	b6 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b+aB))) = b6
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB&-32513 | 19456
	m.StepsLeft = c
	return b
M:
	bA = *(*int32)(unsafe.Add(a, uint32(az+28)))
	aA = bA
	goto N
s:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = base.B2i32(aE&32512 != 11008)
	if aE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = bD
		z = G
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if bE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = l
		z = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if aF != 0 {
		goto O
	}
	aG = l
P:
	S = 28
	aH = l + S
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	bH = *(*int32)(unsafe.Add(a, uint32(k+S)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + bH
	T = 32
	*(*int32)(unsafe.Add(a, uint32(aG+T))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(l+T)))
	aI = *(*int32)(unsafe.Add(a, uint32(k+T)))
	if aI != 0 {
		goto Q
	}
	aJ = k
R:
	*(*int32)(unsafe.Add(a, uint32(bI+S))) = aJ
	U = 12
	aK = k + U
	b7 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l+U))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	b8 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(b+U))) = b8
	m.StepsLeft = c
	return b
O:
	bF = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = bF
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	aJ = bJ
	goto R
n:
	bL = *(*int32)(unsafe.Add(a, uint32(p+204)))
	H = bL
	goto o
p:
	m.StepsLeft = c - 1
	bN = Fn5868(m, H, 76, 32)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		I = p
		J = u
		K = n
		L = H
		N = z
		O = 3
		goto b
	}
	f = bN
	goto q
r:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = aP
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aP
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 19456
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ca
	*(*int32)(unsafe.Add(a, uint32(f+28))) = u
	*(*int32)(unsafe.Add(a, uint32(f+24))) = b
	aL = p + 208
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ&32767 | bR<<15
	m.StepsLeft = c
	return f
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bW, bX, bY, bZ, b0, i, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, f, c, e, x, V, l, A, a4, av, a5, aw, cc, cd, ce int32
	var cf, cg, ch, ci, n, cj, ck, a6, ax, E, cl, cm, W, cn, co, X int32
	var Y, Z, cp, a7, cq, cr, a8, cs, a9, ct, ba, ay, R, o, cu, az int32
	var cv, cw, aa, cx, bb, cy, cz, cA, cB, cC, cD, aA, cE, cF, cG, ab int32
	var aB, aC, cH, cI, cJ, cK, cL, cM, cN, cO, bc, bd, cP, cQ, be, cR int32
	var cS, cT, cU, cV, cW, cX, aD, cY, cZ, c0, bf, c1, h, c2, c3, c4 int32
	var c5, c6, c7, bg, y, c8, B, c9, da, S, bh, aE, bi, aF, ac, aG int32
	var aH, aI, ad, bj, ae, af, bk, aJ, ag, db, dc, dd, bl, de, bm, aK int32
	var bn, bo, bp, aL, aM, ah, bq, br, df, dg, ai, aj, bs, dh, bt, aN int32
	var di, bu, bv, dj, aO, bw, dk, bx, F, dl, G, H, I, J, aP, aQ int32
	var ak, aR, dm, dn, do, K, dp, al, dq, aS, T, dr, aT, by, ds, dt int32
	var aU, bz, du, dv, aV, bA, dw, dx, bB, am, dy, aW, bC, bD, dz, an int32
	var U, C, dA, dB, dC, d, dD, aX, bE, dE, dF, D, L, dG, dH, dI int32
	var N, dJ, dK, ao, dL, dM, dN, dO, dP, O, dQ, dR, dS, dT, dU, dV int32
	var ap, g, aq, z, bF, bG, dW, dX, dY, dZ, d0, d1, d2, bH, d3, aY int32
	var d4, bI, bJ, aZ, bK, a0, d5, bL, d6, a1, ar, d7, bM, d8, d9, bN int32
	var ea, eb, bO, ec, bP, ed, ee, ef, eg, eh, ei, ej, ek, el, P, em int32
	var en, eo, bQ, ep, as, eq, er, at, es, et, au, eu, ev, ew, j, ex int32
	var a2, ey, ez, bR, a3, bS, eA, eB, eC, bT, eD, eE, p, q, r, s int32
	var t, u, v, w, eF, eG, eH, eI, eJ, eK, k, eL, eM, eN int32
	var bU, eO, eP, eQ, eR, eS, eT, bV, eU, eV int64
	Q = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	f = l0
	c = l1
	e = l2
	x = l3
	V = l4
	l = l5
	A = l6
	a4 = Q
	av = Q
	a5 = Q
	aw = Q
n:
	cc = m.G1
	if cc == 2 {
		goto o
	}
	n = Q
p:
	cj = m.G1
	if cj == 0 {
		goto q
	}
	ax = a4
	E = a5
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
	W = ax
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	X = W
	Y = av
	Z = aw
v:
	cp = m.G1
	a7 = 0
	if base.B2i32(cp == a7)|base.B2i32(n == a7) != 0 {
		goto w
	}
	a8 = X
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	ba = a8
z:
	ay = ba
	R = Y
	o = Z
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	aa = ay
C:
	cx = m.G1
	if aa != 0 {
		goto D
	}
	bb = 1
E:
	if bb == 0 {
		goto b
	}
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	h = x
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	aP = c
	aQ = e
	ak = aa
	aR = R
I:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	K = aP
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	an = aQ
	U = A
	C = aR
M:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	d = an
O:
	dD = m.G1
	if dD == 0 {
		goto P
	}
	D = h
	L = ak
Q:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(n == 5) != 0 {
		goto R
	}
	N = U
S:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
U:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(n == 6) != 0 {
		goto V
	}
	as = K
W:
	eq = m.G1
	if eq == 0 {
		goto X
	}
	at = d
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	au = at
aa:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(n == 7) != 0 {
		goto ab
	}
	j = au
ac:
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	bR = N
ae:
	a3 = j
	bS = bR
af:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(n == 8) != 0 {
		goto ag
	}
	bT = f
ah:
	eD = m.G1
	if eD == 0 {
		goto ai
	}
b:
	eE = m.G1
	if eE == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 44
	b0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = b1
	c = cb
	e = b2
	x = b3
	V = b4
	l = b5
	A = b6
	a4 = b7
	av = b8
	a5 = b9
	aw = ca
	goto n
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = w
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = v
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 44
	m.StepsLeft = b
	return 0
o:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	n = ci
	goto p
q:
	ck = m.G0
	a6 = ck - 16
	m.G0 = a6
	ax = base.B2i32(e == 0)
	E = a6
	goto r
s:
	if ax != 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f+156)))
	W = base.B2i32(cm == x)
	goto t
u:
	if W != 0 {
		ay = W
		R = av
		o = aw
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1048576
	co = *(*int32)(unsafe.Add(a, _consts[76]))
	X = c + e
	Y = co
	Z = E + 12
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn7539(m, c, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		p = c
		q = e
		r = x
		s = A
		t = X
		u = Y
		v = Z
		w = 0
		goto a
	}
	a8 = cq
	goto x
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ct = base.B2i32(a9 != 1048576)
	if a9 != 1048576 {
		goto b
	}
	ba = ct
	goto z
B:
	az = 1
	m.StepsLeft = b - 1
	cv = Fn7935(m, c, e, x, az)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == az {
		p = c
		q = e
		r = x
		s = A
		t = ay
		u = R
		v = o
		w = az
		goto a
	}
	aa = cv
	goto C
D:
	bb = cx
	goto E
F:
	cz = m.G1
	if cz == 2 {
		goto ak
	}
	ab = c
	aB = e
	aC = x
al:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto am
	}
	bc = 0
an:
	if base.B2i32(cH == 0)|base.B2i32(bc == 0) != 0 {
		goto ao
	}
	be = ab
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c1 = m.G1
	if c1 == 1 {
		p = c
		q = e
		r = x
		s = A
		t = aa
		u = R
		v = o
		w = 2
		goto a
	}
	h = bf
	goto G
ak:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aA)))
	cF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ab = cE
	aB = cF
	aC = cG
	goto al
ar:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = bd
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ab
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bf = 0
	goto g
am:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bc = cO
	goto an
ao:
	bd = 0
	m.StepsLeft = b - 1
	cP = Fn7938(m, ab, aB, aC, bd)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ar
	}
	be = cP
	goto ap
aq:
	bf = be
	goto g
H:
	c3 = base.B2i32(10 < uint32(e-2))
	if 10 < uint32(e-2) {
		G = c
		H = e
		I = c3
		J = R
		goto c
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+e-1))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[77]))))
	if 3 <= uint32(e) {
		goto as
	}
	bg = 2
at:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[77]))))
	B = c5 + (bg + c8)
	c9 = base.B2i32(50 < uint32(B))
	if 50 < uint32(B) {
		G = c
		H = B
		I = c9
		J = y
		goto c
	}
	da = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(B))%64)&1407374883553024 == 0)
	if int64(1)<<(uint(base.I64_extend_i32_u(B))%64)&1407374883553024 == 0 {
		G = c
		H = B
		I = da
		J = y
		goto c
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[78]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[79]))))
	aE = base.B2i32(y != bh)
	if y != bh {
		G = c
		H = S + 18073896
		I = aE
		J = y
		goto c
	}
	bi = S + 18073897
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[80]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if ac == 0 {
		ae = aF
		af = ac
		goto e
	}
	if aF != ac {
		ae = aF
		af = ac
		goto e
	}
	aG = c + 2
	aH = S + 18073898
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if ad == 0 {
		ae = aI
		af = ad
		goto e
	}
	bj = 1
	if aI == ad {
		aG = aG + bj
		aH = aH + bj
		goto au
	}
	ae = aI
	af = ad
e:
	bk = af - ae
	if bk != 0 {
		G = bk
		H = bi
		I = aE
		J = y
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+128)))
	ag = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if 2 <= uint32(ag) {
		goto av
	}
	bm = aJ
	aK = ag
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if aK == 0 {
		br = bn
		goto ax
	}
	bo = aK
	bp = bn
ay:
	aL = bo
	aM = bp
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if uint32(ah) < 2 {
		goto aA
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	if ah != 0 {
		aL = ah
		aM = bq
		goto az
	}
	br = bq
ax:
	ai = 0
	aj = br
aB:
	if uint32(aj) < 2 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bs <= 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	bt = bs
	aN = dh
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(aN)))
	if h == di {
		goto aD
	}
	bu = bt - 1
	if bu != 0 {
		bt = bu
		aN = aN + 4
		goto aC
	}
h:
	if uint32(ai) < 2 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bv <= 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	aO = dj
	bw = bv
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if h == dk {
		goto aF
	}
	bx = bw - 1
	if bx != 0 {
		aO = aO + 4
		bw = bx
		goto aE
	}
i:
	F = 0
d:
	dl = base.B2i32(F == 0)
	if F == 0 {
		goto b
	}
	G = dl
	H = bi
	I = aE
	J = y
c:
	aP = G
	aQ = H
	ak = I
	aR = J
	goto I
as:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[77]))))
	bg = c7 + e
	goto at
aA:
	if ah != 1 {
		ai = aL
		aj = aM
		goto aB
	}
	df = *(*int32)(unsafe.Add(a, uint32(f+236)))
	m.StepsLeft = b - 1
	dg = Fn5431(m, h, df)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(dg != 0)
	goto d
av:
	db = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if db == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	dd = Fn6338(m, f, h, 0)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+128)))
	de = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = bl
	aK = de
	goto aw
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bo = ag
	bp = dc
	goto ay
aH:
	F = 1
	goto d
aD:
	F = 1
	goto d
aF:
	F = 1
	goto d
J:
	m.StepsLeft = b - 1
	dn = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 0, l)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		p = aP
		q = aQ
		r = h
		s = A
		t = ak
		u = aR
		v = o
		w = 3
		goto a
	}
	K = dn
	goto K
L:
	al = 0
	dq = m.G0
	aS = dq - 16
	if 174 < uint32(h) {
		goto aI
	}
	T = h
aJ:
	if T == 0 {
		aW = al
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(dr) <= uint32(T) {
		aW = al
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aT
	by = aT + 20
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if ds&1 == 0 {
		goto aK
	}
	aU = by
aL:
	bz = int32(uint32(T) >> 9)
	du = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(du) <= uint32(bz) {
		am = al
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(dv+bz<<2)))
	if aV == 0 {
		am = al
		goto k
	}
	bA = aV + 20
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+16))))
	if dw&1 != 0 {
		goto aM
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dx
aN:
	am = bB + T&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aS + 12
	if am == 0 {
		goto aO
	}
	dy = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aW = dy
j:
	bC = aW
aP:
	bD = f + 204
	dz = *(*int32)(unsafe.Add(a, uint32(bD)))
	an = dz
	U = bC
	C = bD
	goto M
aI:
	T = int32(uint32(h) >> 4)
	goto aJ
aK:
	dt = *(*int32)(unsafe.Add(a, uint32(by)))
	aU = dt
	goto aL
aM:
	bB = bA
	goto aN
aO:
	bC = 0
	goto aP
N:
	m.StepsLeft = b - 1
	dB = Fn5868(m, an, 101, 28)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = K
		q = an
		r = h
		s = U
		t = ak
		u = C
		v = o
		w = 4
		goto a
	}
	d = dB
	goto O
P:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bU
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bU
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25856
	eO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = eP
	aX = f + 208
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bE
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dE&32767 | dF<<15
	D = aX
	L = d + 24
	goto Q
R:
	m.StepsLeft = b - 1
	dH = Fn6202(m, d, U)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		p = K
		q = d
		r = D
		s = U
		t = L
		u = C
		v = o
		w = 5
		goto a
	}
	N = dH
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto U
V:
	ao = 0
	dL = m.G1
	if dL == 2 {
		goto aQ
	}
	ap = f
	g = K
	aq = d
	z = l
	bF = ao
	bG = ao
aR:
	dW = m.G1
	if dW == 2 {
		goto aS
	}
	bH = ao
aT:
	d3 = m.G1
	if d3 != 0 {
		goto aU
	}
	aY = base.B2i32(g == 0)
aV:
	d4 = m.G1
	if d4 == 0 {
		goto aW
	}
	aZ = bF
	bK = ao
	a0 = aY
aX:
	d5 = m.G1
	if d5 == 0 {
		goto aY
	}
	a1 = aZ
	ar = a0
aZ:
	d7 = m.G1
	bM = 0
	if base.B2i32(d7 == bM)|base.B2i32(bH == bM) != 0 {
		goto a0
	}
	bN = ap
a1:
	ea = m.G1
	if ea == 0 {
		goto a2
	}
	bO = ar
a3:
	ec = m.G1
	if ec == 0 {
		goto a4
	}
a5:
	bP = bO
a6:
	ed = m.G1
	if ed == 0 {
		goto a7
	}
f:
	ef = m.G1
	if ef == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ep = m.G1
	if ep == 1 {
		p = K
		q = d
		r = D
		s = N
		t = L
		u = C
		v = o
		w = 6
		goto a
	}
	as = bQ
	goto W
aQ:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 24
	dP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(O)))
	dR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ap = dQ
	g = dR
	aq = dS
	z = dT
	bF = dV
	bG = dU
	goto aR
a9:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = a1
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bQ = 0
	goto l
aS:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bH = d2
	goto aT
aU:
	aY = bG
	goto aV
aW:
	if aY != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = int32(uint32(bI)>>8) & 127
	aZ = bJ
	bK = base.B2i32(uint32(bJ-24) < 7)
	a0 = bI
	goto aX
aY:
	if bK != 0 {
		bO = a0
		goto a3
	}
	if aZ != 103 {
		goto f
	}
	bL = g + 32
	d6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	a1 = d6
	ar = bL
	goto aZ
a0:
	m.StepsLeft = b - 1
	d8 = Fn6276(m, ap, a1, aq, z)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto a9
	}
	bN = d8
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bN
	eQ = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = eR
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = eb
	goto a6
a4:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aq
	eS = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = eT
	goto a5
a7:
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bP&32767 | ee<<15
	goto f
a8:
	bQ = g
	goto l
X:
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	at = er
	goto Y
Z:
	if at != 0 {
		a3 = at
		bS = N
		goto af
	}
	et = *(*int32)(unsafe.Add(a, uint32(C)))
	au = et
	goto aa
ab:
	m.StepsLeft = b - 1
	ev = Fn5868(m, au, 108, 24)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = as
		q = au
		r = D
		s = N
		t = L
		u = C
		v = o
		w = 7
		goto a
	}
	j = ev
	goto ac
ad:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bV
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bV
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 27648
	eU = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = eV
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = a2
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ey&32767 | ez<<15
	bR = a2
	goto ae
ag:
	m.StepsLeft = b - 1
	eB = Fn6214(m, f, a3, as)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		p = as
		q = a3
		r = D
		s = bS
		t = L
		u = C
		v = o
		w = 8
		goto a
	}
	bT = eB
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	goto b
aj:
	m.G0 = E + 16
	m.StepsLeft = b
	return 0
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, b, e, s, O, aS, ag, ah, ai, aT, aj, ak, cg, ch, ci int32
	var cj, ck, cl, cm, o, cn, co, aU, cp, P, i, cq, aV, al, aW, aX int32
	var cr, am, aY, aZ, an, ao, ap, aq, ar, as, at, cs, a0, ct, a1, a2 int32
	var au, a3, t, av, Q, cu, aw, cv, a4, a5, p, R, q, cw, a6, a7 int32
	var cx, cy, a8, cz, ax, a9, ba, bb, cA, bc, bd, be, bf, ay, u, G int32
	var H, cB, bg, bh, az, cC, bi, cD, cE, S, bj, bk, bl, T, bm, cF int32
	var bn, cG, U, I, aA, J, K, cH, V, cI, bo, cJ, cK, h, cL, aB int32
	var cM, cN, W, cO, bp, bq, cP, cQ, cR, br, cS, bs, bt, bu, v, bv int32
	var r, bw, aC, aD, cT, bx, w, X, cU, by, cV, n, cW, cX, cY, cZ int32
	var c0, j, c1, c2, c3, c4, c5, c6, c7, c8, c9, f, L, aE, Y, aF int32
	var bz, bA, bB, aG, da, db, dc, dd, de, df, dg, aH, dh, di, bC, dj int32
	var dk, dl, bD, bE, dm, dn, Z, aa, aI, aJ, do, bF, dp, dq, bG, dr int32
	var bH, ds, dt, bI, du, dv, dw, ab, aK, aL, aM, dx, dy, bJ, dz, bK int32
	var dA, bL, bM, bN, bO, bP, dB, dC, dD, dE, dF, dG, k, dH, dI, dJ int32
	var dK, dL, dM, bQ, dN, bR, N, ac, ad, x, dO, dP, dQ, dR, dS, dT int32
	var aN, dU, dV, dW, ae, aO, aP, dX, dY, dZ, d0, d1, d2, d3, d4, bS int32
	var bT, d5, d6, bU, d7, d8, d9, ea, eb, ec, ed, aQ, ee, ef, eg, bV int32
	var eh, af, ei, bW, bX, bY, aR, bZ, ej, ek, el, em, en, eo, y, z int32
	var A, B, C, D, E, F, ep, eq, er, es, et, eu, g, ev, ew, ex int32
	l = 0
	b0 = m.G1
	if b0 == 2 {
		goto h
	}
	b = l0
	e = l1
	s = l2
	O = l3
	aS = l
	ag = l
	ah = l
	ai = l
	aT = l
	aj = l
	ak = l
i:
	cg = m.G1
	if cg == 2 {
		goto j
	}
	o = l
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	P = aS
	i = aT
m:
	cq = m.G1
	if cq == 0 {
		goto n
	}
	an = O
	ao = P
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
o:
	cs = m.G1
	a0 = 0
	if base.B2i32(cs == a0)|base.B2i32(o == a0) != 0 {
		goto p
	}
q:
	a1 = an
	a2 = ao
	au = ap
	a3 = aq
	t = ar
	av = as
	Q = at
r:
	cu = m.G1
	if cu != 0 {
		goto s
	}
	aw = base.B2i32(uint32(s) <= uint32(e))
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	p = aw
	R = a2
	q = a3
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	ay = R
	u = au
	G = av
	H = Q
x:
	cB = m.G1
	if cB|ay == 0 {
		goto y
	}
	az = ay
z:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	bk = p
	bl = az
D:
	T = bk
	bm = bl
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	U = T
	I = bm
	aA = u
	J = G
	K = H
b:
	cH = m.G1
	if cH != 0 {
		goto G
	}
	V = 0
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	h = U
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
	W = I
L:
	cO = m.G1
	if cO == 0 {
		goto M
	}
	bt = W
	bu = q
N:
	v = h
	bv = bt
	r = V
	bw = bu
	aC = J
	aD = K
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	w = bv
	X = bw
Q:
	cU = m.G1
	if X != 0 {
		goto R
	}
	by = 1
S:
	if by != 0 {
		goto T
	}
U:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	N = X
	ac = t
	ad = aC
	x = aD
W:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto X
	}
	af = ac
Y:
	ei = m.G1
	if ei == 0 {
		goto Z
	}
c:
	el = m.G1
	if el == 0 {
		goto aa
	}
d:
	eo = m.G1
	if eo == 0 {
		goto ab
	}
ac:
	m.StepsLeft = c
	return
h:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = b5
	e = cf
	s = b6
	O = b7
	aS = b8
	ag = b9
	ah = ca
	ai = ce
	aT = cb
	aj = cd
	ak = cc
	goto i
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = F
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 44
	m.StepsLeft = c
	return
j:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	o = cm
	goto k
l:
	co = m.G0
	aU = co - 32
	m.G0 = aU
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	P = base.B2i32(cp&1 == 0)
	i = aU
	goto m
n:
	if P != 0 {
		a1 = O
		a2 = P
		au = ag
		a3 = ah
		t = ai
		av = aj
		Q = ak
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	al = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+144)))
	aX = i + 16
	cr = *(*int32)(unsafe.Add(a, uint32(b+44)))
	am = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aY = cr - am
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am - al
	aZ = al - aV
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	an = aZ
	ao = aV
	ap = al
	aq = aW
	ar = aY
	as = am
	at = aX
	goto o
p:
	m.StepsLeft = c - 1
	Fn6204(m, b, 17011762, i)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		D = as
		E = at
		F = 0
		goto a
	}
	goto q
s:
	aw = a1
	goto t
u:
	if aw != 0 {
		goto d
	}
	a4 = b + 184
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	p = a5
	R = base.B2i32(a5 == 0)
	q = a4
	goto v
w:
	if R != 0 {
		U = p
		I = R
		aA = au
		J = av
		K = Q
		goto b
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a7 <= a6 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+a7-1))))
	cz = base.B2i32(a8 == 10)
	ax = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a9 = cz + ax
	if a8 == 10 {
		bc = a9
		bd = a6
		be = ax
		goto ae
	}
	ba = a9
	bb = ax
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bc = ba
	bd = cA
	be = bb
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(b+144)))
	ay = base.B2i32(bf != bc)
	u = bd
	G = bf
	H = be
	goto x
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ba = cx
	bb = Q
	goto af
y:
	bg = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bh = base.B2i32(u == e-bg)
	if u == e-bg {
		T = p
		bm = bh
		goto E
	}
	az = bh
	goto z
A:
	m.StepsLeft = c - 1
	Fn6206(m, b, 321, 7944)
	a = m.M
	c = m.StepsLeft
	bi = 1
	cD = m.G1
	if cD == bi {
		y = p
		z = az
		A = u
		B = q
		C = t
		D = G
		E = H
		F = bi
		goto a
	}
	goto B
C:
	S = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bj = base.B2i32(S == 0)
	if S == 0 {
		U = S
		I = bj
		aA = u
		J = G
		K = H
		goto b
	}
	bk = S
	bl = bj
	goto D
F:
	bn = T + 8
	cG = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = T
	bv = bn
	r = cG
	bw = q
	aC = G
	aD = H
	goto O
G:
	V = aA
	goto H
I:
	bo = 1
	m.StepsLeft = c - 1
	cJ = Fn4475(m, bo, 16)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == bo {
		y = U
		z = I
		A = V
		B = q
		C = t
		D = J
		E = K
		F = 2
		goto a
	}
	h = cJ
	goto J
K:
	aB = 1
	m.StepsLeft = c - 1
	cM = Fn4475(m, aB, aB)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == aB {
		y = h
		z = I
		A = V
		B = q
		C = t
		D = J
		E = K
		F = 3
		goto a
	}
	W = cM
	goto L
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	bq = *(*int32)(unsafe.Add(a, uint32(b+156)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bq != cP {
		goto ag
	}
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = cR
	br = b + 192
	cS = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bs = e - cS
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = br
	bu = bs
	goto N
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ != 1 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto aj
P:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	bx = s - e
	w = bx
	X = base.B2i32(r <= bx^2147483647)
	goto Q
R:
	by = cU
	goto S
T:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(o == 4) != 0 {
		goto ak
	}
al:
	dL = m.G1
	if dL == 0 {
		goto c
	}
	goto U
ak:
	n = 0
	cW = m.G1
	if cW == 2 {
		goto am
	}
	f = b
	L = n
	aE = 16862524
	Y = n
	aF = n
	bz = n
	bA = n
	bB = n
	aG = n
an:
	da = m.G1
	if da == 2 {
		goto ao
	}
	aH = n
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	Z = L
	aa = bz
	aI = bA
	aJ = bB
ar:
	do = m.G1
	bF = 0
	if base.B2i32(do == bF)|base.B2i32(aH == bF) != 0 {
		goto as
	}
	bG = Z
at:
	dr = m.G1
	if dr == 0 {
		goto au
	}
	ab = f
	aK = bG
	aL = aF
	aM = aG
av:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aH == 1) != 0 {
		goto aw
	}
	bK = ab
ax:
	dA = m.G1
	if dA == 0 {
		goto ay
	}
e:
	dK = m.G1
	if dK == 1 {
		y = v
		z = w
		A = r
		B = X
		C = t
		D = aC
		E = aD
		F = 4
		goto a
	}
	goto al
am:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 36
	c0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = c1
	L = c9
	aE = c2
	Y = c3
	aF = c4
	bz = c5
	bA = c6
	bB = c7
	aG = c8
	goto an
f:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bP
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bO
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 36
	goto e
ao:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aH = dg
	goto ap
aq:
	di = m.G0
	bC = di - 16
	m.G0 = bC
	if L != 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f+40)))
	dl = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bD = dk - dl
	bE = f + 144
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	dn = *(*int32)(unsafe.Add(a, uint32(f+180)))
	Z = dn
	aa = bC
	aI = bD
	aJ = dm
	goto ar
az:
	dj = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bD = dj
	bE = L + 8
	goto aA
as:
	m.StepsLeft = c - 1
	dp = Fn5032(m, Z)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bL = f
		bM = Z
		bN = aF
		bO = aG
		bP = 0
		goto f
	}
	bG = dp
	goto at
au:
	bH = f + 240
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	dt = ds | 4096
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	bI = f + 260
	du = *(*int32)(unsafe.Add(a, uint32(bI)))
	dv = *(*int32)(unsafe.Add(a, uint32(f+152)))
	dw = *(*int32)(unsafe.Add(a, uint32(f+156)))
	ab = dw
	aK = bI
	aL = du
	aM = dv
	goto av
aw:
	m.StepsLeft = c - 1
	dy = Fn3992(m, aL, aM, aJ, aI, ab, aE, Y)
	a = m.M
	c = m.StepsLeft
	bJ = 1
	dz = m.G1
	if dz == bJ {
		bL = ab
		bM = aK
		bN = aL
		bO = aM
		bP = bJ
		goto f
	}
	bK = dy
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bK
	m.G0 = aa + 16
	goto e
V:
	bQ = v + 12
	dN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = w + r
	N = bR
	ac = bR + 1
	ad = bQ
	x = dN
	goto W
X:
	dP = m.G1
	if dP == 2 {
		goto aB
	}
	ae = x
	aO = ac
	aP = 1
aC:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto aD
	}
	bS = 0
aE:
	if base.B2i32(dX == 0)|base.B2i32(bS == 0) != 0 {
		goto aF
	}
	bU = ae
aG:
	d7 = m.G1
	if d7 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eh = m.G1
	if eh == 1 {
		y = v
		z = w
		A = r
		B = N
		C = ac
		D = ad
		E = x
		F = 5
		goto a
	}
	af = bV
	goto Y
aB:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	dV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ae = dU
	aO = dV
	aP = dW
	goto aC
aI:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bT
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bV = 0
	goto g
aD:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bS = d4
	goto aE
aF:
	bT = 0
	m.StepsLeft = c - 1
	d5 = Fn4613(m, ae, aO, aP, bT)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aI
	}
	bU = d5
	goto aG
aH:
	bV = bU
	goto g
Z:
	bW = v + 8
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	if w != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(N+ej))) = uint8(ek)
	goto c
aJ:
	bX = -1
	if uint32(r+x) < uint32(e) {
		goto aL
	}
	bY = e - x
aM:
	if uint32(e) < uint32(x) {
		goto aN
	}
	aR = bY
aO:
	if aR == -1 {
		goto aP
	}
	bZ = af + aR
aQ:
	base.MemoryCopy(m, r+af, bZ, w)
	goto aK
aL:
	bY = bX
	goto aM
aN:
	aR = bX
	goto aO
aP:
	bZ = e
	goto aQ
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	em = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+196))) = em
	en = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(b+200))) = s - en
	goto d
ab:
	m.G0 = i + 32
	goto ac
}
func Fn6377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, dr, ds, dt, du, dv, w, dw, dx, dy, dz, dA, dB, dC, h, c int32
	var d, bC, bD, bE, al, dD, dE, dF, dG, dH, dI, dJ, n, dK, dL, bF int32
	var dM, O, e, B, dN, x, aM, bG, dO, bH, P, bI, bJ, Q, dP, bK int32
	var R, bL, bM, S, dQ, aN, T, bN, bO, U, dR, bP, bQ, i, j, o int32
	var dS, am, aO, dT, bR, bS, bT, bU, aP, aQ, an, C, D, ao, bV, dU int32
	var bW, bX, aR, aS, aT, V, W, bY, bZ, b0, b1, aU, aV, b2, ap, b3 int32
	var dV, b4, X, b5, b6, Y, dW, b7, Z, b8, b9, aa, dX, aW, ab, ca int32
	var cb, ac, dY, cc, cd, k, l, p, dZ, aq, aX, d0, ce, cf, cg, ch int32
	var aY, aZ, ar, E, F, as, ci, d1, cj, ck, at, cl, cm, cn, a0, a1 int32
	var au, d2, co, d3, d4, ad, d5, cp, cq, a2, a3, cr, d6, a4, av, cs int32
	var d7, ct, cu, d8, d9, f, ea, eb, ec, a5, aw, cv, cw, cx, ax, a6 int32
	var cy, ed, ee, cz, a7, cA, ef, eg, a8, cB, ay, eh, ei, G, y, z int32
	var g, ej, az, ek, aA, el, em, en, eo, ep, ae, eq, er, es, et, eu int32
	var a9, aB, cC, ba, cD, ev, ew, ex, ey, ez, eA, eB, bb, eC, cE, bc int32
	var bd, be, eD, cF, eE, eF, H, eG, cG, eH, eI, cH, bf, eJ, cI, eK int32
	var eL, cJ, cK, cL, eM, eN, eO, eP, eQ, eR, af, eS, eT, eU, cM, cN int32
	var eV, bg, eW, cO, bh, eX, bi, eY, eZ, e0, e1, e2, cP, e3, e4, cQ int32
	var cR, e5, e6, e7, e8, e9, fa, fb, bj, fc, fd, bk, cS, aC, bl, fe int32
	var cT, ag, ff, fg, aD, fh, fi, cU, fj, cV, fk, cW, cX, fl, fm, fn int32
	var fo, fp, fq, cY, fr, fs, ft, cZ, fu, I, fv, c0, c1, c2, bm, J int32
	var ah, fw, aE, fx, fy, fz, fA, fB, ai, fC, fD, fE, fF, fG, bn, aF int32
	var c3, bo, c4, fH, fI, fJ, fK, fL, fM, fN, bp, fO, c5, bq, br, bs int32
	var fP, c6, fQ, fR, K, fS, c7, fT, fU, c8, bt, fV, c9, fW, fX, da int32
	var db, dc, fY, fZ, f0, f1, f2, f3, aj, f4, f5, f6, dd, f7, ak, f8 int32
	var de, f9, ga, gb, gc, gd, bu, ge, gf, gg, bv, bw, df, gh, gi, gj int32
	var gk, gl, gm, gn, dg, gp, gq, aG, aH, bx, gr, dh, di, gs, gt, dj int32
	var gu, gv, gw, gx, gy, gz, gA, by, gB, gC, gD, dk, gE, dl, gF, aI int32
	var gG, gH, gI, L, gJ, bz, gK, dm, gL, gM, aJ, aK, aL, gN, gO, gP int32
	var bA, dn, do, gQ, gR, gS, gT, gU, gV, gW, gX, bB, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, dp, g6, g7, g8, g9, ha, hb, hc, dq, hd, he, hf int32
	var hg, hh, hi, hj, q, r, s, t, u, v, hk, hl, hm, hn, ho, hp int32
	var A, hq, hr, hs int32
	N = 0
	dr = m.G1
	if dr == 2 {
		goto w
	}
	h = l0
	c = l1
	d = l2
	bC = N
	bD = N
	bE = N
	al = N
x:
	dD = m.G1
	if dD == 2 {
		goto y
	}
	n = N
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	O = bC
	e = bD
	B = bE
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	a0 = d
	a1 = O
	au = al
D:
	d2 = m.G1
	co = 0
	if base.B2i32(d2 == co)|base.B2i32(n == co) != 0 {
		goto E
	}
	ad = a1
F:
	d5 = m.G1
	if d5 == 0 {
		goto G
	}
	cq = a0
H:
	a2 = cq
	a3 = ad
	cr = au
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	a4 = a2
	av = a3
	cs = cr
K:
	d7 = m.G1
	if d7 == 0 {
		goto L
	}
	G = c
	y = a4
	z = av
	g = cs
f:
	ej = m.G1
	if ej == 0 {
		goto M
	}
	az = G
N:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
	bg = az
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	bh = bg
R:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	I = bh
T:
	fv = m.G1
	if fv == 0 {
		goto U
	}
	bm = y
	J = z
	ah = B
V:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
	ak = bm
X:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
	dl = I
Z:
	gF = m.G1
	if gF != 0 {
		goto aa
	}
	aI = e + 36
ab:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(n == 5) != 0 {
		goto ac
	}
	L = aI
ad:
	gJ = m.G1
	if gJ == 0 {
		goto ae
	}
	aJ = ak
	aK = J
	aL = ah
af:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
ah:
	gP = m.G1
	if gP == 0 {
		goto ai
	}
	do = aK
aj:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(n == 7) != 0 {
		goto ak
	}
al:
	hj = m.G1
	if hj == 0 {
		goto am
	}
	m.StepsLeft = b
	return
w:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 28
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = dw
	c = dC
	d = dx
	bC = dy
	bD = dz
	bE = dA
	al = dB
	goto x
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = v
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 28
	m.StepsLeft = b
	return
y:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	n = dJ
	goto z
A:
	dL = m.G0
	bF = dL - 48
	m.G0 = bF
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = 16851590
	e = bF
	B = dM - 69
	goto B
C:
	switch B {
	case 0, 32:
		x = O
		goto g
	case 1, 33:
		goto an
	default:
	case 4, 36:
		goto ao
	case 7, 39:
		goto ap
	}
	b3 = 0
	if c&3 == b3 {
		goto i
	}
	if d == 0 {
		goto i
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dV == 0 {
		goto aq
	}
	b4 = 1
	X = d - b4
	b5 = 0
	b6 = base.B2i32(X != b5)
	Y = c + b4
	if Y&3 == b5 {
		k = Y
		l = X
		p = b6
		goto b
	}
	if X == 0 {
		k = Y
		l = X
		p = b6
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dW == 0 {
		E = Y
		F = X
		goto d
	}
	b7 = 2
	Z = d - b7
	b8 = 0
	b9 = base.B2i32(Z != b8)
	aa = c + b7
	if aa&3 == b8 {
		k = aa
		l = Z
		p = b9
		goto b
	}
	if Z == 0 {
		k = aa
		l = Z
		p = b9
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dX == 0 {
		E = aa
		F = Z
		goto d
	}
	aW = 3
	ab = d - aW
	ca = 0
	cb = base.B2i32(ab != ca)
	ac = c + aW
	if ac&aW == ca {
		k = ac
		l = ab
		p = cb
		goto b
	}
	if ab == 0 {
		k = ac
		l = ab
		p = cb
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dY == 0 {
		E = ac
		F = ab
		goto d
	}
	cc = 4
	cd = d - cc
	k = c + cc
	l = cd
	p = base.B2i32(cd != 0)
b:
	if p == 0 {
		goto j
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dZ == 0 {
		aZ = k
		ar = l
		goto k
	}
	if uint32(l) < 4 {
		aZ = k
		ar = l
		goto k
	}
	aq = k
	aX = l
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ce = d0 ^ 0
	cf = -2139062144
	if (16843008-ce|ce)&cf != cf {
		E = aq
		F = aX
		goto d
	}
	cg = 4
	ch = aq + cg
	aY = aX - cg
	if 3 < uint32(aY) {
		aq = ch
		aX = aY
		goto ar
	}
	aZ = ch
	ar = aY
k:
	if ar == 0 {
		goto j
	}
	E = aZ
	F = ar
d:
	as = E
	ci = F
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 0 == d1 {
		goto at
	}
	cj = 1
	ck = ci - cj
	if ck != 0 {
		as = as + cj
		ci = ck
		goto as
	}
j:
	at = 0
au:
	if at != 0 {
		a2 = at
		a3 = O
		cr = al
		goto I
	}
	cl = at
	cm = O
	cn = al
av:
	a0 = cl
	a1 = cm
	au = cn
	goto D
g:
	aM = 16817496
	bG = 0
	if c&3 == bG {
		goto l
	}
	if d == 0 {
		goto l
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dO == 0 {
		goto aw
	}
	bH = 1
	P = d - bH
	bI = 0
	bJ = base.B2i32(P != bI)
	Q = c + bH
	if Q&3 == bI {
		i = Q
		j = P
		o = bJ
		goto c
	}
	if P == 0 {
		i = Q
		j = P
		o = bJ
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dP == 0 {
		C = Q
		D = P
		goto e
	}
	bK = 2
	R = d - bK
	bL = 0
	bM = base.B2i32(R != bL)
	S = c + bK
	if S&3 == bL {
		i = S
		j = R
		o = bM
		goto c
	}
	if R == 0 {
		i = S
		j = R
		o = bM
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dQ == 0 {
		C = S
		D = R
		goto e
	}
	aN = 3
	T = d - aN
	bN = 0
	bO = base.B2i32(T != bN)
	U = c + aN
	if U&aN == bN {
		i = U
		j = T
		o = bO
		goto c
	}
	if T == 0 {
		i = U
		j = T
		o = bO
		goto c
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dR == 0 {
		C = U
		D = T
		goto e
	}
	bP = 4
	bQ = d - bP
	i = c + bP
	j = bQ
	o = base.B2i32(bQ != 0)
c:
	if o == 0 {
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dS == 0 {
		aQ = i
		an = j
		goto n
	}
	if uint32(j) < 4 {
		aQ = i
		an = j
		goto n
	}
	am = i
	aO = j
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	bR = dT ^ 0
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		C = am
		D = aO
		goto e
	}
	bT = 4
	bU = am + bT
	aP = aO - bT
	if 3 < uint32(aP) {
		am = bU
		aO = aP
		goto ax
	}
	aQ = bU
	an = aP
n:
	if an == 0 {
		goto m
	}
	C = aQ
	D = an
e:
	ao = C
	bV = D
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 == dU {
		goto az
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		ao = ao + bW
		bV = bX
		goto ay
	}
m:
	aR = 0
aA:
	if aR != 0 {
		G = c
		y = aR
		z = x
		g = aM
		goto f
	}
	aS = c
	aT = x
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if W != 0 {
		goto aC
	}
	bY = 0
aD:
	if bY == 0 {
		goto aE
	}
	b1 = 1
	if uint32((V-65)&255) < 26 {
		goto aF
	}
	aU = V
aG:
	if uint32((W-65)&255) < 26 {
		goto aH
	}
	aV = W
aI:
	if aU == aV&255 {
		aS = aS + b1
		aT = aT + b1
		goto aB
	}
	if base.I32_extend8_s(aV) < base.I32_extend8_s(aU) {
		goto aJ
	}
	b2 = -1
aK:
	ap = b2
aL:
	if ap != 0 {
		cl = ap
		cm = x
		cn = aM
		goto av
	}
	G = c
	y = ap
	z = x
	g = aM
	goto f
ap:
	x = 16883043
	goto g
an:
	x = 16848064
	goto g
ao:
	x = 16851766
	goto g
l:
	i = c
	j = d
	o = base.B2i32(d != bG)
	goto c
aw:
	C = c
	D = d
	goto e
az:
	aR = ao
	goto aA
aC:
	bY = V
	goto aD
aE:
	if W&255 != 0 {
		goto aM
	}
	bZ = 0
aN:
	if V != 0 {
		goto aO
	}
	b0 = bZ
aP:
	ap = b0
	goto aL
aM:
	bZ = -1
	goto aN
aO:
	b0 = 1
	goto aP
aF:
	aU = V | 32
	goto aG
aH:
	aV = W | 32
	goto aI
aJ:
	b2 = 1
	goto aK
i:
	k = c
	l = d
	p = base.B2i32(d != b3)
	goto b
aq:
	E = c
	F = d
	goto d
at:
	at = as
	goto au
E:
	m.StepsLeft = b - 1
	d3 = Fn3569(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		q = c
		r = a0
		s = a1
		t = B
		u = au
		v = 0
		goto a
	}
	ad = d3
	goto F
G:
	cp = base.B2i32(0 <= ad)
	if 0 <= ad {
		a4 = cp
		av = ad
		cs = au
		goto K
	}
	cq = cp
	goto H
J:
	G = c
	y = a2
	z = a3
	g = 16817496
	goto f
L:
	ct = 0
	if av < ct {
		f = ct
		goto o
	}
	cu = av & 16777215
	d8 = *(*int32)(unsafe.Add(a, _consts[67]))
	if d8 <= cu {
		f = 0
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(cu<<4)+uint32(_consts[68])))
	f = d9
o:
	ea = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ea == 1 {
		goto aQ
	}
aR:
	ec = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = ec
	y = a4
	z = f
	g = 16880126
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(h+156))) = f
	a5 = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if a5 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if aw <= 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	cw = 0
	if aw != 1 {
		goto aT
	}
	cB = cw
aU:
	ay = *(*int32)(unsafe.Add(a, uint32(cv+cB<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if f == eh {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ei != 1 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = f
h:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aQ:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if eb&1 == 0 {
		goto aS
	}
	goto aR
aT:
	cx = cw
	ax = cv
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	cy = a6 + 4
	ed = *(*int32)(unsafe.Add(a, uint32(cy)))
	if f != ed {
		goto aY
	}
aZ:
	cz = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ax+cz)))
	cA = a7 + cz
	ef = *(*int32)(unsafe.Add(a, uint32(cA)))
	if f != ef {
		goto a0
	}
a1:
	a8 = cx + 2
	if aw&2147483646 != a8 {
		cx = a8
		ax = ax + 8
		goto aX
	}
	if aw&1 == 0 {
		goto h
	}
	cB = a8
	goto aU
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ee != 1 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(cy))) = f
	goto aZ
a2:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	goto a3
a0:
	eg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eg != 1 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(cA))) = f
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	goto a5
aV:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	goto aW
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	az = e + 16
	goto N
O:
	aA = 0
	el = m.G1
	if el == 2 {
		goto a6
	}
	a9 = g
	aB = az
	cC = aA
	ba = aA
	cD = aA
a7:
	ev = m.G1
	if ev == 2 {
		goto a8
	}
	bb = aA
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	bd = cC
	be = cD
bb:
	eD = m.G1
	cF = 0
	if base.B2i32(eD == cF)|base.B2i32(bb == cF) != 0 {
		goto bc
	}
	H = bd
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	bf = ba
bf:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bb == 1) != 0 {
		goto bg
	}
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = 1
	eV = m.G1
	if eV == cN {
		q = az
		r = y
		s = z
		t = B
		u = g
		v = cN
		goto a
	}
	bg = cM
	goto P
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ae)))
	er = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a9 = eq
	aB = eu
	cC = er
	ba = es
	cD = et
	goto a7
q:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = cL
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a9
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = be
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 20
	cM = 0
	goto p
a8:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bb = eB
	goto a9
ba:
	cE = m.G0
	bc = cE - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = aB
	bd = cE
	be = bc
	goto bb
bc:
	m.StepsLeft = b - 1
	eE = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		cJ = bd
		cK = ba
		cL = 0
		goto q
	}
	H = eE
	goto bd
be:
	cG = H + 16
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if eH&32 != 0 {
		goto bj
	}
	cH = cG
bk:
	bf = cH
	goto bf
bj:
	eI = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = eI
	goto bk
bg:
	m.StepsLeft = b - 1
	Fn7445(m, H, bf, a9, aB)
	a = m.M
	b = m.StepsLeft
	cI = 1
	eK = m.G1
	if eK == cI {
		cJ = H
		cK = bf
		cL = cI
		goto q
	}
	goto bh
bi:
	m.G0 = be + 16
	cM = H
	goto p
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bg
	cO = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cO
	bh = cO
	goto R
S:
	bi = 0
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	cQ = bi
	cR = bi
bm:
	e5 = m.G1
	if e5 == 2 {
		goto bn
	}
	bj = bi
bo:
	fc = m.G1
	if fc == 0 {
		goto bp
	}
	aC = cQ
	bl = cR
bq:
	fe = m.G1
	cT = 0
	if base.B2i32(fe == cT)|base.B2i32(bj == cT) != 0 {
		goto br
	}
	aD = aC
bs:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bj == 1) != 0 {
		goto bt
	}
	cV = aD
bu:
	fk = m.G1
	if fk == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fu = m.G1
	if fu == 1 {
		q = bh
		r = y
		s = z
		t = B
		u = g
		v = 2
		goto a
	}
	I = cZ
	goto T
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = e3
	cR = e4
	goto bm
s:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cX
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cW
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bl
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	cZ = 0
	goto r
bn:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bj = fb
	goto bo
bp:
	fd = m.G0
	bk = fd - 16
	m.G0 = bk
	cS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cS
	aC = cS
	bl = bk
	goto bq
br:
	ag = 0
	m.StepsLeft = b - 1
	ff = Fn9052(m, aC, ag, -1, ag, ag, ag)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		cW = aC
		cX = ag
		goto s
	}
	aD = ff
	goto bs
bt:
	m.StepsLeft = b - 1
	fi = Fn9053(m, aD)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fj = m.G1
	if fj == cU {
		cW = aD
		cX = cU
		goto s
	}
	cV = fi
	goto bu
bv:
	m.G0 = bl + 16
	cZ = cV
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = I
	c0 = h + 144
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h+152)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c1
	bm = c1
	J = c0
	ah = c2
	goto V
W:
	aE = 0
	fx = m.G1
	if fx == 2 {
		goto bw
	}
	bn = 16904762
	aF = e
	c3 = aE
	bo = aE
	c4 = aE
bx:
	fH = m.G1
	if fH == 2 {
		goto by
	}
	bp = aE
bz:
	fO = m.G1
	if fO == 0 {
		goto bA
	}
	br = c3
	bs = c4
bB:
	fP = m.G1
	c6 = 0
	if base.B2i32(fP == c6)|base.B2i32(bp == c6) != 0 {
		goto bC
	}
	K = br
bD:
	fS = m.G1
	if fS == 0 {
		goto bE
	}
	bt = bo
bF:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(bp == 1) != 0 {
		goto bG
	}
bH:
	fX = m.G1
	if fX == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G1
	if f7 == 1 {
		q = I
		r = bm
		s = J
		t = ah
		u = g
		v = 3
		goto a
	}
	ak = dd
	goto X
bw:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 20
	fB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(ai)))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bn = fC
	aF = fG
	c3 = fD
	bo = fE
	c4 = fF
	goto bx
u:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = dc
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bs
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 20
	dd = 0
	goto t
by:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bp = fN
	goto bz
bA:
	c5 = m.G0
	bq = c5 - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aF
	br = c5
	bs = bq
	goto bB
bC:
	m.StepsLeft = b - 1
	fQ = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		da = br
		db = bo
		dc = 0
		goto u
	}
	K = fQ
	goto bD
bE:
	c7 = K + 16
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fT&32 != 0 {
		goto bJ
	}
	c8 = c7
bK:
	bt = c8
	goto bF
bJ:
	fU = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = fU
	goto bK
bG:
	m.StepsLeft = b - 1
	Fn7445(m, K, bt, bn, aF)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fW = m.G1
	if fW == c9 {
		da = K
		db = bt
		dc = c9
		goto u
	}
	goto bH
bI:
	m.G0 = bs + 16
	dd = K
	goto t
Y:
	de = 0
	f9 = m.G1
	if f9 == 2 {
		goto bL
	}
	bv = I
	bw = ak
	df = de
bM:
	gh = m.G1
	if gh == 2 {
		goto bN
	}
	dg = de
bO:
	gp = m.G1
	if gp == 0 {
		goto bP
	}
	aH = bw
	bx = df
bQ:
	gr = m.G1
	dh = 0
	if base.B2i32(gr == dh)|base.B2i32(dg == dh) != 0 {
		goto bR
	}
	dj = aH
bS:
	gu = m.G1
	if gu == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gE = m.G1
	if gE == 1 {
		q = I
		r = ak
		s = J
		t = ah
		u = g
		v = 4
		goto a
	}
	dl = dk
	goto Z
bL:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 12
	gd = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bu)))
	gf = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = ge
	bw = gf
	df = gg
	goto bM
bU:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bv
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bx
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	dk = 0
	goto v
bN:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	dg = gn
	goto bO
bP:
	gq = m.G0
	aG = gq - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bw
	aH = aG + 12
	bx = aG
	goto bQ
bR:
	di = 1
	m.StepsLeft = b - 1
	gs = Fn3084(m, di, aH, bv)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == di {
		goto bU
	}
	dj = gs
	goto bS
bT:
	m.G0 = bx + 16
	dk = dj
	goto v
aa:
	aI = dl
	goto ab
ac:
	m.StepsLeft = b - 1
	gH = Fn4138(m, 3, aI)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		q = aI
		r = ak
		s = J
		t = ah
		u = g
		v = 5
		goto a
	}
	L = gH
	goto ad
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bz
	gK = *(*int32)(unsafe.Add(a, uint32(h+48)))
	dm = *(*int32)(unsafe.Add(a, uint32(h+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gK - dm
	gL = *(*int32)(unsafe.Add(a, uint32(h+40)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = gL - dm
	gM = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aJ = e + 20
	aK = bz
	aL = gM
	goto af
ag:
	m.StepsLeft = b - 1
	Fn6334(m, L, L, aJ, aK, aL)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		q = L
		r = aJ
		s = aK
		t = aL
		u = g
		v = 6
		goto a
	}
	goto ah
ai:
	bA = h + 204
	dn = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	Fn5873(m, dn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4541(m, dn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	do = bA
	goto aj
ak:
	gR = m.G1
	if gR == 2 {
		goto bV
	}
	bB = L
bW:
	gY = m.G1
	gZ = m.G1
	if gZ == 2 {
		goto bX
	}
	dp = 0
bY:
	if base.B2i32(gY == 0)|base.B2i32(dp == 0) != 0 {
		goto bZ
	}
b0:
	g7 = m.G1
	if g7 == 0 {
		goto b1
	}
b2:
	hi = m.G1
	if hi == 1 {
		q = L
		r = aJ
		s = do
		t = aL
		u = g
		v = 7
		goto a
	}
	goto al
bV:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bB = gX
	goto bW
b3:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	dq = 4
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + dq
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = bB
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + dq
	goto b2
bX:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dp = g5
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4134(m, bB, 6, 10)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto b3
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ck, cl, cm, cn, co, y, cp, cq, cr, cs, c, a1, a2, a3, ct int32
	var cu, cv, cw, cx, cy, cz, i, cA, a4, v, h, R, cB, a5, z, cC int32
	var S, a6, a7, d, l, cD, a8, cE, a9, cF, cG, ba, cH, cI, cJ, T int32
	var cK, cL, cM, cN, cO, U, cP, cQ, cR, e, V, bb, cS, cT, cU, cV int32
	var cW, cX, cY, W, cZ, c0, c1, c2, A, c3, X, bc, c4, B, Y, Z int32
	var n, c5, bd, c6, c7, aa, c8, c9, be, da, ab, ac, bf, bg, bh, ad int32
	var ae, db, dc, bi, dd, bj, bk, bl, de, df, dg, dh, di, dj, af, dk int32
	var dl, dm, dn, do, dp, dq, ag, ah, dr, w, ds, ai, bm, aj, bn, dt int32
	var C, du, ak, dv, dw, bo, bp, dx, dy, dz, D, bq, dA, al, dB, br int32
	var bs, bt, bu, dC, am, dD, an, bv, bw, dE, bx, ao, by, dF, dG, dH int32
	var dI, dJ, bz, dK, ap, E, bA, bB, dL, dM, dN, F, aq, bC, dO, bD int32
	var dP, x, ar, dQ, dR, dS, dT, dU, dV, as, dW, dX, dY, G, bE, bF int32
	var dZ, d0, d1, d2, d3, d4, d5, at, d6, d7, bG, au, d8, av, d9, bH int32
	var bI, bJ, bK, ea, aw, eb, o, H, ec, I, ed, bL, ee, ef, eg, eh int32
	var ei, ax, ej, ek, el, ay, az, aA, em, en, eo, ep, eq, er, es, et int32
	var bM, bN, eu, ev, ew, ex, ey, ez, eA, aB, eB, eC, eD, eE, eF, bO int32
	var eG, aC, eH, aD, eI, eJ, eK, eL, eM, J, eN, eO, eP, eQ, j, aE int32
	var aF, bP, eR, eS, eT, eU, eV, eW, eX, aG, eY, eZ, bQ, bR, p, e0 int32
	var aH, bS, aI, bT, e1, K, e2, aJ, e3, e4, bU, e5, e6, e7, e8, bV int32
	var bW, e9, fa, fb, fc, fd, bX, fe, ff, bY, fg, fh, fi, fj, fk, fl int32
	var L, fm, fn, fo, bZ, fp, fq, fr, b0, b1, fs, ft, fu, fv, fw, fx int32
	var aK, fy, fz, fA, b2, fB, aL, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var q, fL, fM, fN, fO, fP, fQ, fR, N, fS, fT, fU, b3, b4, fV, b5 int32
	var fW, fX, fY, aM, fZ, f0, f1, f2, f3, aN, f4, f5, f6, f, aO, b6 int32
	var f7, f8, f9, ga, gb, gc, gd, aP, ge, gf, gg, gh, O, gi, aQ, b7 int32
	var gj, P, aR, aS, r, gk, b8, gl, gm, aT, gn, gp, b9, gq, aU, aV int32
	var ca, cb, cc, aW, aX, gr, gs, cd, gt, ce, cf, cg, gu, gv, gw, gx int32
	var gy, gz, aY, gA, gB, gC, ch, gD, gE, gF, gG, aZ, gH, gI, gJ, gK int32
	var gL, ci, gM, gN, gO, gP, gQ, gR, a0, gS, cj, g, gT, s, t, u int32
	var gU, gV, gW, gX, gY, gZ, Q, g0, g1, g2 int32
	_, _ = dc, gs
	k = 0
	ck = m.G1
	if ck == 2 {
		goto E
	}
	c = l0
	a1 = l1
	a2 = k
	a3 = k
F:
	ct = m.G1
	if ct == 2 {
		goto G
	}
	i = k
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	v = a1
	h = a2
	R = a3
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	z = R
L:
	cC = m.G1
	if cC == 0 {
		goto M
	}
	d = v
	l = h
N:
	cD = m.G1
	if d != 0 {
		goto O
	}
	a8 = 1
P:
	if a8 != 0 {
		goto Q
	}
R:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
V:
	dq = m.G1
	if dq == 0 {
		a0 = d
		goto k
	}
	ag = d
	ah = l
l:
	dr = m.G1
	if dr == 0 {
		goto W
	}
	x = ag
	ar = ah
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
	aL = ar
Z:
	fC = m.G1
	if fC|aL == 0 {
		g = x
		goto a
	}
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
ab:
	a0 = x
k:
	gS = m.G1
	if gS != 0 {
		goto ac
	}
	cj = 1
ad:
	g = cj
a:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = cp
	a1 = cs
	a2 = cq
	a3 = cr
	goto F
b:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = u
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	m.StepsLeft = b
	return 0
G:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	i = cz
	goto H
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 1
	h = a4
	R = a4 & 256
	goto J
K:
	if R != 0 {
		g = v
		goto a
	}
	a5 = 0
	z = base.B2i32(c == a5) | base.B2i32(c&3 != a5)
	goto L
M:
	if z != 0 {
		ag = v
		ah = h
		goto l
	}
	if h&127007 == 53274 {
		g = v
		goto a
	}
	S = h & 31
	if S != 28 {
		goto af
	}
	a7 = h
ag:
	d = base.B2i32(S != 7)
	l = a7
	goto N
af:
	a6 = base.B2i32(h&30 != 2)
	if h&30 != 2 {
		ag = S
		ah = a6
		goto l
	}
	a7 = a6
	goto ag
O:
	a8 = cD
	goto P
Q:
	cE = m.G1
	a9 = 0
	if base.B2i32(cE == a9)|base.B2i32(i == a9) != 0 {
		goto ah
	}
ai:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 1) != 0 {
		goto aj
	}
ak:
	cI = m.G1
	if cI == 0 {
		a0 = d
		goto k
	}
	goto R
ah:
	m.StepsLeft = b - 1
	Fn3058(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		s = d
		t = l
		u = 0
		goto b
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn6630(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cH = m.G1
	if cH == ba {
		s = d
		t = l
		u = ba
		goto b
	}
	goto ak
S:
	T = 0
	cK = m.G1
	if cK == 2 {
		goto al
	}
	e = c
	V = T
	bb = T
am:
	cS = m.G1
	if cS == 2 {
		goto an
	}
	W = T
ao:
	cZ = m.G1
	if cZ == 0 {
		goto ap
	}
	A = bb
aq:
	c3 = m.G1
	if c3 == 0 {
		goto ar
	}
	Z = V
	n = A
as:
	c5 = m.G1
	bd = 0
	if base.B2i32(c5 == bd)|base.B2i32(W == bd) != 0 {
		goto at
	}
	aa = Z
au:
	c8 = m.G1
	if c8 == 0 {
		goto av
	}
	bg = aa
	bh = n
aw:
	ad = bg
	ae = bh
m:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
c:
	dn = m.G1
	if dn == 1 {
		s = d
		t = l
		u = 2
		goto b
	}
	goto T
al:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	e = cP
	V = cR
	bb = cQ
	goto am
n:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bl
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bj
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	goto c
an:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	W = cY
	goto ao
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c0&31 != 1 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[70]))
	if c1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c2 = Fn4491(m, e)
	a = m.M
	b = m.StepsLeft
	A = base.B2i32(c2 == 0)
	goto aq
ar:
	if A != 0 {
		ad = V
		ae = A
		goto m
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X&31 != 26 {
		goto e
	}
	if X&127002 == 53274 {
		goto e
	}
	if X&131072 != 0 {
		goto ay
	}
	bc = 1610612736
az:
	B = bc
aA:
	Y = B & 335544320
	if Y != 0 {
		ad = Y
		ae = B
		goto m
	}
	Z = Y
	n = B
	goto as
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	B = c4
	goto aA
ay:
	bc = 1879048193
	goto az
at:
	m.StepsLeft = b - 1
	c6 = Fn7400(m, n)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bj = Z
		bk = n
		bl = 0
		goto n
	}
	aa = c6
	goto au
av:
	if aa&67108864 != 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[82]))
	be = c9 + n&524287*20
	da = int32(*(*uint8)(unsafe.Add(a, uint32(be+16))))
	ab = int32(uint32(n)>>19) & 255
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(be+17))))
	if uint32(ac) < uint32(ab) {
		goto aB
	}
	bf = ac
aC:
	if uint32(bf) <= uint32(da) {
		goto c
	}
	bg = ac
	bh = ab
	goto aw
aB:
	bf = ab
	goto aC
ax:
	m.StepsLeft = b - 1
	dc = Fn4481(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dd = m.G1
	if dd == bi {
		bj = ad
		bk = ae
		bl = bi
		goto n
	}
	goto c
U:
	m.StepsLeft = b - 1
	Fn6630(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		s = d
		t = l
		u = 3
		goto b
	}
	goto V
W:
	w = 0
	ds = m.G0
	ai = ds - 16
	m.G0 = ai
	if c == w {
		D = w
		goto g
	}
	if c&3 != 0 {
		D = w
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, _consts[70]))
	if bm == 0 {
		goto aD
	}
	C = bm
aE:
	if C != 0 {
		goto aF
	}
aG:
	ak = C
o:
	m.StepsLeft = b - 1
	dv = Fn4448(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = dv
aH:
	bp = 0
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if dx == bp {
		D = bp
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+36)))
	D = base.B2i32(bo != dz)
g:
	m.G0 = ai + 16
	if D != 0 {
		goto aI
	}
aJ:
	E = 2
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA&2048 == 0 {
		g = E
		goto a
	}
	bB = 1
	if c == 0 {
		F = bB
		goto h
	}
	if c&3 != 0 {
		F = bB
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dL&31 - 11 {
	case 0:
		F = 0
		goto h
	case 1:
		goto aK
	default:
	}
	F = 1
h:
	aq = F
aL:
	if z|aq != 0 {
		goto aM
	}
	if bA&31 != 12 {
		g = E
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(dO&-2+60))))
	dP = base.B2i32(bD&128 == 0)
	if bD&128 == 0 {
		g = E
		goto a
	}
	x = E
	ar = dP
	goto X
aN:
	dw = *(*int32)(unsafe.Add(a, uint32(C+328)))
	bo = dw
	goto aH
aD:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	if aj == 0 {
		ak = w
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if bn == 0 {
		ak = w
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	C = dt
	goto aE
aF:
	du = *(*int32)(unsafe.Add(a, _consts[72]))
	if du == 0 {
		goto aN
	}
	goto aG
aI:
	bq = 2
	dA = m.G0
	al = dA - 16
	m.G0 = al
	dB = *(*int32)(unsafe.Add(a, _consts[73]))
	br = *(*int32)(unsafe.Add(a, _consts[70]))
	if br != 0 {
		am = br
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	if bu == bt {
		am = bt
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	am = dC
p:
	dD = *(*int32)(unsafe.Add(a, uint32(dB+44)))
	m.G0 = al + 16
	if base.B2i32(dD == am) == 0 {
		g = bq
		goto a
	}
	an = 0
	bv = *(*int32)(unsafe.Add(a, _consts[73]))
	bw = bv + 584
	dE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dE == an {
		ap = an
		goto q
	}
	bx = 0
	ao = bx
	by = bx
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if dF == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bv+580)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+ao)))
	dI = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+36)))
	if dH == dJ {
		goto r
	}
	bz = by + 1
	dK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(bz) < uint32(dK) {
		ao = ao + 12
		by = bz
		goto aO
	}
	ap = an
q:
	if ap == 0 {
		g = bq
		goto a
	}
	goto aJ
aP:
	ap = 1
	goto q
r:
	goto aP
aK:
	dM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM&-2+60)))
	aq = int32(uint32(dN)>>8) & 1
	goto aL
aM:
	if aq != 0 {
		goto aQ
	}
	bC = 2
aR:
	m.StepsLeft = b
	return bC
aQ:
	bC = 0
	goto aR
Y:
	dR = m.G1
	if dR == 2 {
		goto aS
	}
	G = c
	bE = k
	bF = k
aT:
	dZ = m.G1
	if dZ == 2 {
		goto aU
	}
	at = k
aV:
	d6 = m.G1
	if d6 == 0 {
		goto aW
	}
	o = bE
	H = bF
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
	I = H
aZ:
	ed = m.G1
	bL = 0
	if base.B2i32(ed == bL)|base.B2i32(at == bL) != 0 {
		goto a0
	}
a1:
	eF = m.G1
	if eF == 0 {
		goto s
	}
	bO = I
a2:
	eG = m.G1
	if eG != 0 {
		goto a3
	}
	aC = o + 12
a4:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(at == 1) != 0 {
		goto a5
	}
s:
	fq = m.G1
	if fq == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fB = m.G1
	if fB == 1 {
		s = x
		t = ar
		u = 4
		goto b
	}
	aL = b2
	goto Z
aS:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(as)+8))
	G = dW
	bE = dY
	bF = dX
	goto aT
u:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = b1
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = o
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	b2 = 0
	goto t
aU:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	at = d5
	goto aV
aW:
	d7 = m.G0
	bG = 16
	au = d7 - bG
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	d8 = m.G0
	av = d8 - bG
	m.G0 = av
	d9 = *(*int32)(unsafe.Add(a, _consts[73]))
	bH = *(*int32)(unsafe.Add(a, _consts[70]))
	if bH != 0 {
		aw = bH
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if bK == bJ {
		aw = bJ
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	aw = ea
v:
	eb = *(*int32)(unsafe.Add(a, uint32(d9+44)))
	m.G0 = av + 16
	o = au
	H = base.B2i32(base.B2i32(eb == aw) == 0)
	goto aX
aY:
	if H != 0 {
		bO = H
		goto a2
	}
	I = o + 12
	goto aZ
a0:
	ee = m.G1
	if ee == 2 {
		goto a7
	}
	ay = G
	az = 3720
	aA = I
a8:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto a9
	}
	bM = 0
ba:
	if base.B2i32(em == 0)|base.B2i32(bM == 0) != 0 {
		goto bb
	}
w:
	eE = m.G1
	if eE == 1 {
		b0 = I
		b1 = 0
		goto u
	}
	goto a1
a7:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ax)))
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = ej
	az = ek
	aA = el
	goto a8
bc:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	goto w
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bM = et
	goto ba
bb:
	bN = 1
	m.StepsLeft = b - 1
	Fn4591(m, ay, az, aA, bN)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bN {
		goto bc
	}
	goto w
a3:
	aC = bO
	goto a4
a5:
	aD = 0
	eI = m.G1
	if eI == 2 {
		goto bd
	}
	j = G
	aE = 3720
	aF = aC
	bP = aD
be:
	eR = m.G1
	if eR == 2 {
		goto bf
	}
	aG = aD
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	bR = aD
	p = bP
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
bk:
	e8 = m.G1
	bV = 0
	if base.B2i32(e8 == bV)|base.B2i32(aG == bV) != 0 {
		goto bl
	}
bm:
	fa = m.G1
	if fa == 0 {
		goto bn
	}
bo:
	fb = m.G1
	if fb == 0 {
		goto bp
	}
bq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(aG == 1) != 0 {
		goto br
	}
bs:
	ff = m.G1
	if ff == 0 {
		goto bt
	}
x:
	bZ = 1
	fp = m.G1
	if fp == bZ {
		b0 = aC
		b1 = bZ
		goto u
	}
	goto s
bd:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(J)))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = eN
	aE = eQ
	aF = eO
	bP = eP
	goto be
y:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = p
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto x
bf:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aG = eX
	goto bg
bh:
	eZ = m.G0
	bQ = eZ - 16
	m.G0 = bQ
	bR = base.B2i32(j == 0)
	p = bQ
	goto bi
bj:
	if bR != 0 {
		goto i
	}
	if j&3 != 0 {
		goto i
	}
	aH = 0
	bS = *(*int32)(unsafe.Add(a, _consts[70]))
	if bS == aH {
		goto bu
	}
	K = bS
bv:
	if K != 0 {
		goto bw
	}
bx:
	aJ = K
z:
	m.StepsLeft = b - 1
	e3 = Fn4448(m, aJ)
	a = m.M
	b = m.StepsLeft
	bU = e3
by:
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if e5 == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+36)))
	if bU != e7 {
		goto bo
	}
i:
	goto bk
bz:
	e4 = *(*int32)(unsafe.Add(a, uint32(K+328)))
	bU = e4
	goto by
bu:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aI
	if aI == 0 {
		aJ = aH
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if bT == 0 {
		aJ = aH
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	K = e1
	goto bv
bw:
	e2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if e2 == 0 {
		goto bz
	}
	goto bx
bl:
	bW = 1
	m.StepsLeft = b - 1
	Fn4591(m, j, aE, aF, bW)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bW {
		bY = 0
		goto y
	}
	goto bm
bn:
	m.G0 = p + 16
	goto x
bp:
	m.StepsLeft = b - 1
	fc = Fn4595(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = fc
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4013(m, 16821391, p)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fe = m.G1
	if fe == bX {
		bY = bX
		goto y
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	fr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.G0 = o + 16
	b2 = base.B2i32(fr == 0)
	goto t
aa:
	fE = m.G1
	if fE == 2 {
		goto bA
	}
	q = c
bB:
	fL = m.G1
	if fL == 2 {
		goto bC
	}
	N = 0
bD:
	fS = m.G1
	fT = m.G1
	if fT != 0 {
		goto bE
	}
	fU = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = base.B2i32(fU&31 != 7)
bF:
	if b3 != 0 {
		goto bG
	}
	b4 = 1
bH:
	if b4 != 0 {
		goto bI
	}
bJ:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(N == 1) != 0 {
		goto bK
	}
A:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(N == 2) != 0 {
		goto bL
	}
bM:
	gG = m.G1
	if gG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	q = fK
	goto bB
B:
	gR = m.G1
	if gR == 1 {
		s = x
		t = aL
		u = 5
		goto b
	}
	goto ab
j:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = aZ
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + ci
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = q
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + ci
	goto B
bC:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	N = fR
	goto bD
bE:
	b3 = 0
	goto bF
bG:
	b4 = fS
	goto bH
bI:
	fV = m.G1
	b5 = 0
	if base.B2i32(fV == b5)|base.B2i32(N == b5) != 0 {
		goto bN
	}
bO:
	fX = m.G1
	if fX == 0 {
		goto A
	}
	goto bJ
bN:
	m.StepsLeft = b - 1
	Fn3058(m, q)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aZ = 0
		goto j
	}
	goto bO
bK:
	aM = 0
	fZ = m.G1
	if fZ == 2 {
		goto bP
	}
	f = q
	aO = aM
	b6 = aM
bQ:
	f7 = m.G1
	if f7 == 2 {
		goto bR
	}
	aP = aM
bS:
	ge = m.G1
	if ge == 0 {
		goto bT
	}
	O = b6
bU:
	gi = m.G1
	if gi == 0 {
		goto bV
	}
	aS = aO
	r = O
bW:
	gk = m.G1
	b8 = 0
	if base.B2i32(gk == b8)|base.B2i32(aP == b8) != 0 {
		goto bX
	}
	aT = aS
bY:
	gn = m.G1
	if gn == 0 {
		goto bZ
	}
	cb = aT
	cc = r
b0:
	aW = cb
	aX = cc
C:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aP == 1) != 0 {
		goto b1
	}
d:
	ch = 1
	gD = m.G1
	if gD == ch {
		aZ = ch
		goto j
	}
	goto A
bP:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 12
	f3 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f = f4
	aO = f6
	b6 = f5
	goto bQ
D:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = cg
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = f
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ce
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	goto d
bR:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	aP = gd
	goto bS
bT:
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if gf&31 != 1 {
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, _consts[70]))
	if gg != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	gh = Fn4491(m, f)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(gh == 0)
	goto bU
bV:
	if O != 0 {
		aW = aO
		aX = O
		goto C
	}
	if f == 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&31 != 26 {
		goto f
	}
	if aQ&127002 == 53274 {
		goto f
	}
	if aQ&131072 != 0 {
		goto b2
	}
	b7 = 1610612736
b3:
	P = b7
b4:
	aR = P & 335544320
	if aR != 0 {
		aW = aR
		aX = P
		goto C
	}
	aS = aR
	r = P
	goto bW
f:
	gj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	P = gj
	goto b4
b2:
	b7 = 1879048193
	goto b3
bX:
	m.StepsLeft = b - 1
	gl = Fn7400(m, r)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		ce = aS
		cf = r
		cg = 0
		goto D
	}
	aT = gl
	goto bY
bZ:
	if aT&67108864 != 0 {
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, _consts[82]))
	b9 = gp + r&524287*20
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b9+16))))
	aU = int32(uint32(r)>>19) & 255
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b9+17))))
	if uint32(aV) < uint32(aU) {
		goto b5
	}
	ca = aV
b6:
	if uint32(ca) <= uint32(gq) {
		goto d
	}
	cb = aV
	cc = aU
	goto b0
b5:
	ca = aU
	goto b6
b1:
	m.StepsLeft = b - 1
	gs = Fn4481(m, f)
	a = m.M
	b = m.StepsLeft
	cd = 1
	gt = m.G1
	if gt == cd {
		ce = aW
		cf = aX
		cg = cd
		goto D
	}
	goto d
bL:
	m.StepsLeft = b - 1
	Fn6630(m, q)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		aZ = 2
		goto j
	}
	goto bM
ac:
	cj = a0
	goto ad
ae:
	m.StepsLeft = b
	return g
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bG, bH, bI, bJ, bK, H, bL, bM, bN, bO, bP, u, w, c, a6 int32
	var Q, bQ, bR, bS, bT, bU, bV, bW, k, bX, bY, I, bZ, b0, x, R int32
	var b1, au, av, a7, a8, a9, S, T, D, b2, E, y, J, aw, z, b3 int32
	var ba, ax, b4, ay, b5, az, bb, b6, bc, b7, U, V, aA, aB, W, b8 int32
	var bd, b9, ca, cb, cc, cd, aC, ce, cf, cg, X, aD, Y, ch, ci, cj int32
	var ck, cl, cm, cn, aE, co, be, cp, cq, Z, cr, bf, cs, ct, bg, bh int32
	var cu, cv, cw, cx, cy, cz, aF, cA, cB, cC, bi, cD, aG, cE, aH, aI int32
	var d, A, B, cF, cG, bj, cH, f, cI, aa, cJ, F, cK, K, cL, bk int32
	var aJ, cM, ab, bl, cN, bm, aK, bn, cO, bo, cP, ac, aL, ad, aM, ae int32
	var cQ, cR, cS, cT, cU, cV, aN, cW, cX, cY, af, aO, ag, cZ, c0, c1 int32
	var c2, c3, c4, c5, aP, c6, bp, c7, c8, ah, c9, bq, da, db, br, bs int32
	var dc, dd, de, df, dg, dh, aQ, di, dj, dk, bt, dl, aR, dm, aS, aT int32
	var ai, aj, aU, dn, do, dp, aV, dq, C, bu, l, G, L, dr, ak, ds int32
	var dt, du, dv, bv, v, dw, al, dx, dy, dz, dA, bw, n, dB, aW, N int32
	var aX, aY, aZ, dC, bx, am, an, a0, dD, dE, dF, by, e, g, h, i int32
	var j, dG, bz, a1, a2, a3, a4, dH, dI, ao, dJ, dK, dL, O, ap, aq int32
	var ar, as, dM, bA, dN, dO, bB, bC, bD, bE, bF, dP, dQ, a5, dR, dS int32
	var dT, o, p, q, r, s, t, dU, dV, dW, dX, dY, dZ, P, d0, d1 int32
	var d2 int32
	at = 0
	bG = m.G1
	if bG == 2 {
		goto h
	}
	u = l0
	w = l1
	c = l2
	a6 = at
	Q = at
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	k = at
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	I = a6
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	x = I
	R = Q
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	S = u
	T = w
	D = R
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	U = S
	V = T
	aA = c
	aB = x
	W = D
s:
	b8 = m.G1
	bd = 0
	if base.B2i32(b8 == bd)|base.B2i32(k == bd) != 0 {
		goto t
	}
	aG = U
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	aH = aG
	aI = V
	d = aA
	A = aB
	B = W
w:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	f = aI
y:
	cI = m.G1
	if cI != 0 {
		goto z
	}
	aa = base.B2i32(f < 0)
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	ac = aa
	aL = f
	ad = d
	aM = A
	ae = B
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aR = ac
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	aS = aR
	aT = aL
	ai = ad
	aj = aM
	aU = ae
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	aV = aS
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	C = aV
	bu = aT
	l = ai
	G = aj
	L = aU
K:
	dr = m.G1
	if dr != 0 {
		goto L
	}
	ak = base.B2i32(G&1 == 0)
M:
	ds = m.G1
	if ak|ds != 0 {
		goto N
	}
	v = G >> 1
O:
	dw = m.G1
	if dw != 0 {
		goto P
	}
	al = base.B2i32(C&1 == 0)
Q:
	dx = m.G1
	if al|dx != 0 {
		goto R
	}
	n = C >> 1
S:
	dB = m.G1
	if dB == 0 {
		goto T
	}
	am = C
	an = v
	a0 = L
U:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 6) != 0 {
		goto V
	}
	by = am
W:
	e = by
	g = n
	h = l
	i = an
	j = a0
a:
	dG = m.G1
	if dG == 0 {
		goto X
	}
	bz = e
	a1 = g
	a2 = h
	a3 = i
	a4 = j
Y:
	dH = m.G1
	if dH == 0 {
		goto Z
	}
	ao = bz
aa:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 7) != 0 {
		goto ab
	}
ac:
	dL = m.G1
	if dL == 0 {
		goto ad
	}
	O = ao
	ap = a1
	aq = a2
	ar = a3
	as = a4
c:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 8) != 0 {
		goto ae
	}
af:
	dO = m.G1
	if dO == 0 {
		goto ag
	}
	bB = O
	bC = ap
	bD = aq
	bE = ar
	bF = as
ah:
	dP = m.G1
	if dP == 0 {
		goto ai
	}
	a5 = bB
aj:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 9) != 0 {
		goto ak
	}
al:
	dT = m.G1
	if dT == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	u = bL
	w = bP
	c = bM
	a6 = bN
	Q = bO
	goto i
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = s
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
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
	k = bW
	goto k
l:
	bY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = base.B2i32(bY == 0)
	goto m
n:
	if I != 0 {
		bz = u
		a1 = w
		a2 = c
		a3 = I
		a4 = Q
		goto Y
	}
	if u <= 0 {
		O = u
		ap = w
		aq = c
		ar = I
		as = Q
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	x = b0
	R = base.B2i32(u == 1)
	goto o
p:
	if R == 0 {
		goto an
	}
	a8 = w
	a9 = R
ao:
	S = base.B2i32(x&1 == 0)
	T = a8
	D = a9
	goto q
an:
	au = base.B2i32(u != 2)
	if u != 2 {
		O = u
		ap = w
		aq = c
		ar = x
		as = au
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a7 = base.B2i32(av != 2)
	if av != 2 {
		C = av
		bu = a7
		l = c
		G = x
		L = au
		goto K
	}
	a8 = a7
	a9 = au
	goto ao
r:
	if S != 0 {
		aH = S
		aI = T
		d = c
		A = x
		B = D
		goto w
	}
	E = 2
	if c == E {
		e = E
		g = T
		h = c
		i = x
		j = D
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	J = x >> 1
	if y <= J {
		e = E
		g = y
		h = c
		i = J
		j = D
		goto a
	}
	if J < 0 {
		goto ap
	}
	z = J
aq:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b3&32 == 0 {
		goto ar
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ay = *(*int32)(unsafe.Add(a, uint32(b4+z<<2)))
	if ay == -1 {
		e = E
		g = y
		h = c
		i = z
		j = ay
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	az = ay
	bb = b5
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = z << 2
	b7 = *(*int32)(unsafe.Add(a, uint32(bc+bb)))
	U = b7 - az
	V = b6
	aA = bc
	aB = z
	W = az
	goto s
ap:
	aw = y + J
	if aw <= 0 {
		e = E
		g = y
		h = c
		i = aw
		j = D
		goto a
	}
	z = aw
	goto aq
ar:
	ba = c + 36
	ax = *(*int32)(unsafe.Add(a, uint32(ba+z<<2)))
	if ax == -1 {
		e = E
		g = y
		h = c
		i = z
		j = ax
		goto a
	}
	az = ax
	bb = ba + y<<2
	goto as
t:
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	X = V
	aD = W
	Y = U
au:
	ch = m.G1
	if ch == 2 {
		goto av
	}
	aE = 0
aw:
	co = m.G1
	be = 0
	if base.B2i32(co == be)|base.B2i32(aE == be) != 0 {
		goto ax
	}
	Z = Y
ay:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aE == 1) != 0 {
		goto az
	}
aA:
	ct = m.G1
	if ct == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		o = U
		p = V
		q = aA
		r = aB
		s = W
		t = 0
		goto b
	}
	aG = bi
	goto u
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	X = ce
	aD = cf
	Y = cg
	goto au
e:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = bh
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = X
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bg
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	bi = 0
	goto d
av:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aE = cn
	goto aw
ax:
	m.StepsLeft = b - 1
	cp = Fn7622(m, X, aD, Y)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		bg = Y
		bh = 0
		goto e
	}
	Z = cp
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7608(m, Z, X)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cs = m.G1
	if cs == bf {
		bg = Z
		bh = bf
		goto e
	}
	goto aA
aB:
	bi = Z
	goto d
v:
	m.StepsLeft = b
	return aG
x:
	m.StepsLeft = b - 1
	cG = Fn7049(m, d, A)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cH = m.G1
	if cH == bj {
		o = aH
		p = aI
		q = d
		r = A
		s = B
		t = bj
		goto b
	}
	f = cG
	goto y
z:
	aa = aH
	goto A
B:
	if aa != 0 {
		aS = aa
		aT = f
		ai = d
		aj = A
		aU = B
		goto G
	}
	F = 2
	if d == F {
		e = F
		g = f
		h = d
		i = A
		j = B
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cK == 0 {
		bB = F
		bC = f
		bD = d
		bE = A
		bF = B
		goto ah
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if K <= f {
		e = F
		g = f
		h = d
		i = K
		j = B
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cL&32 == 0 {
		goto aC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ab = *(*int32)(unsafe.Add(a, uint32(cM+f<<2)))
	bl = base.B2i32(ab == -1)
	if ab == -1 {
		e = F
		g = f
		h = d
		i = bl
		j = ab
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bm = bl
	aK = ab
	bn = cN
aD:
	cO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bo = f << 2
	cP = *(*int32)(unsafe.Add(a, uint32(bo+bn)))
	ac = cP - aK
	aL = bo
	ad = cO
	aM = bm
	ae = aK
	goto C
aC:
	bk = d + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(bk+f<<2)))
	if aJ == -1 {
		e = F
		g = f
		h = d
		i = K
		j = aJ
		goto a
	}
	bm = K
	aK = aJ
	bn = bk + K<<2
	goto aD
D:
	cR = m.G1
	if cR == 2 {
		goto aE
	}
	af = ad
	aO = ae
	ag = ac
aF:
	cZ = m.G1
	if cZ == 2 {
		goto aG
	}
	aP = 0
aH:
	c6 = m.G1
	bp = 0
	if base.B2i32(c6 == bp)|base.B2i32(aP == bp) != 0 {
		goto aI
	}
	ah = ag
aJ:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aP == 1) != 0 {
		goto aK
	}
aL:
	db = m.G1
	if db == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		o = ac
		p = aL
		q = ad
		r = aM
		s = ae
		t = 2
		goto b
	}
	aR = bt
	goto E
aE:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aN)))
	cX = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	af = cW
	aO = cX
	ag = cY
	goto aF
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bs
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = af
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = br
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	bt = 0
	goto f
aG:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aP = c5
	goto aH
aI:
	m.StepsLeft = b - 1
	c7 = Fn7622(m, af, aO, ag)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		br = ag
		bs = 0
		goto g
	}
	ah = c7
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn7608(m, ah, af)
	a = m.M
	b = m.StepsLeft
	bq = 1
	da = m.G1
	if da == bq {
		br = ah
		bs = bq
		goto g
	}
	goto aL
aM:
	bt = ah
	goto f
F:
	m.StepsLeft = b
	return aR
H:
	m.StepsLeft = b - 1
	do = Fn7050(m, ai, aj, 2)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = aS
		p = aT
		q = ai
		r = aj
		s = aU
		t = 3
		goto b
	}
	aV = do
	goto I
J:
	m.StepsLeft = b
	return aV
L:
	ak = bu
	goto M
N:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aN
	}
	bv = G
aO:
	v = bv
	goto O
aN:
	m.StepsLeft = b - 1
	du = Fn5901(m, G)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		o = C
		p = ak
		q = l
		r = G
		s = L
		t = 4
		goto b
	}
	bv = du
	goto aO
P:
	al = ak
	goto Q
R:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 5) != 0 {
		goto aP
	}
	bw = al
aQ:
	n = bw
	goto S
aP:
	m.StepsLeft = b - 1
	dz = Fn5901(m, C)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = C
		p = al
		q = l
		r = v
		s = L
		t = 5
		goto b
	}
	bw = dz
	goto aQ
T:
	aW = 2
	if n < 0 {
		e = aW
		g = n
		h = l
		i = v
		j = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if v < 0 {
		goto aR
	}
	if N < v {
		e = aW
		g = n
		h = l
		i = v
		j = N
		goto a
	}
	aY = v
aS:
	aZ = N - aY
	dC = base.B2i32(n < aZ)
	if n < aZ {
		goto aT
	}
	bx = aZ
aU:
	am = bx
	an = aY
	a0 = dC
	goto U
aR:
	aX = v + N
	if 0 <= aX {
		aY = aX
		goto aS
	}
	e = aW
	g = n
	h = l
	i = aX
	j = N
	goto a
aT:
	bx = n
	goto aU
V:
	m.StepsLeft = b - 1
	dE = Fn7051(m, l, an, am, 2)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		o = am
		p = n
		q = l
		r = an
		s = a0
		t = 6
		goto b
	}
	by = dE
	goto W
X:
	m.StepsLeft = b
	return e
Z:
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = dI
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		o = ao
		p = a1
		q = a2
		r = a3
		s = a4
		t = 7
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bA = 1
	m.StepsLeft = b - 1
	Fn8601(m, O, bA, 2)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bA {
		o = O
		p = ap
		q = aq
		r = ar
		s = as
		t = 8
		goto b
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dQ = *(*int32)(unsafe.Add(a, _consts[7]))
	a5 = dQ
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, a5, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		o = a5
		p = bC
		q = bD
		r = bE
		s = bF
		t = 9
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bD, bE, bF, bG, bH, x, bI, bJ, bK, bL, bM, c, n, aP, G int32
	var d, bN, bO, bP, bQ, bR, bS, bT, e, bU, q, bV, H, I, o, bW int32
	var aQ, af, bX, aR, bY, bZ, b0, J, b1, b2, aS, b3, ag, b4, b5, r int32
	var aT, b6, b7, b8, ah, b9, l, ca, cb, cc, K, cd, ai, ce, cf, cg int32
	var ch, ci, L, cj, ck, cl, cm, aj, N, aU, aV, cn, co, cp, cq, cr int32
	var cs, ct, aW, cu, cv, ak, aX, al, am, cw, aY, aZ, cx, cy, a0, cz int32
	var cA, cB, cC, cD, cE, cF, O, cG, cH, cI, a1, cJ, y, cK, a2, cL int32
	var an, cM, cN, cO, cP, cQ, P, cR, cS, cT, cU, ao, Q, a3, a4, cV int32
	var cW, cX, cY, cZ, c0, c1, a5, c2, c3, ap, a6, aq, ar, c4, a7, a8 int32
	var c5, c6, a9, c7, c8, c9, da, db, dc, dd, R, de, df, dg, ba, dh int32
	var S, di, bb, bc, as, dj, T, z, U, dk, bd, dl, dm, dn, do, be int32
	var V, dp, bf, bg, W, at, A, dq, X, au, av, dr, ds, dt, bh, du int32
	var bi, bj, dv, p, aw, dw, bk, dx, bl, bm, dy, dz, ax, ay, dA, dB int32
	var bn, bo, Y, Z, dC, bp, B, s, dD, bq, br, az, C, D, dE, aa int32
	var aA, aB, dF, dG, dH, bs, dI, bt, dJ, bu, ab, dK, dL, bv, bw, bx int32
	var dM, t, u, v, w, dN, dO, dP, aC, aD, aE, aF, dQ, dR, ac, dS int32
	var dT, dU, by, aG, aH, aI, aJ, dV, dW, ad, dX, dY, dZ, ae, aK, aL int32
	var aM, aN, d0, d1, d2, aO, bz, bA, bB, bC, d3, d4, d5, f, g, h int32
	var i, j, k, d6, d7, d8, d9, ea, eb, E, ec, ed, ee int32
	F = 0
	bD = m.G1
	if bD == 2 {
		goto f
	}
	c = l0
	n = l1
	aP = F
	G = F
	d = F
g:
	bN = m.G1
	if bN == 2 {
		goto h
	}
	e = F
i:
	bU = m.G1
	if bU != 0 {
		goto j
	}
	q = base.B2i32(c == 0)
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	I = q
	o = G
m:
	bW = m.G1
	if I != 0 {
		goto n
	}
	aQ = 1
o:
	af = 0
	bX = m.G1
	if base.B2i32(bX == af)|base.B2i32(e == af) != 0 {
		goto p
	}
	aR = af
q:
	if aR != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	J = I
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	ag = J
w:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto x
	}
	r = base.B2i32(ag == 0)
y:
	if r != 0 {
		goto z
	}
	aT = 1
A:
	if aT != 0 {
		goto B
	}
	l = n
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	K = r
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	y = K
G:
	cK = m.G1
	if y != 0 {
		goto H
	}
	a2 = 1
I:
	if a2 != 0 {
		goto J
	}
	as = y
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
	z = as
	U = o
M:
	dk = m.G1
	if z != 0 {
		goto N
	}
	bd = 1
O:
	if bd != 0 {
		goto P
	}
	V = U
Q:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	W = z
	at = V
	A = d
S:
	dq = m.G1
	if dq == 0 {
		goto T
	}
	av = at
U:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	dt = m.G1
	if dt == 0 {
		goto X
	}
	bh = av
Y:
	du = m.G1
	if du == 0 {
		goto Z
	}
	ax = W
	ay = bh
aa:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	bn = l
	bo = ax
	Y = ay
	Z = A
ad:
	dC = m.G1
	if dC == 0 {
		goto ae
	}
	B = bn
	s = bo
af:
	dD = m.G1
	if dD == 0 {
		goto ag
	}
	az = B
	C = Y
	D = Z
ah:
	dE = m.G1
	if dE == 0 {
		goto ai
	}
	aB = az
aj:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	dH = m.G1
	if dH == 0 {
		goto am
	}
	bs = aB
an:
	dI = m.G1
	if dI == 0 {
		goto ao
	}
	ab = bs
ap:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
ar:
	bv = ab
	bw = C
	bx = D
as:
	dM = m.G1
	if dM == 0 {
		goto at
	}
	t = bv
	u = s
	v = bw
	w = bx
b:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 10) != 0 {
		goto au
	}
av:
	dP = m.G1
	if dP == 0 {
		goto aw
	}
	aC = t
	aD = u
	aE = v
	aF = w
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	ac = c
az:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	by = ac
	aG = aC
	aH = aD
	aI = aE
	aJ = aF
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	ad = by
aF:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 12) != 0 {
		goto aG
	}
aH:
	dZ = m.G1
	if dZ == 0 {
		goto aI
	}
	ae = ad
	aK = aG
	aL = aH
	aM = aI
	aN = aJ
aJ:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 13) != 0 {
		goto aK
	}
aL:
	d2 = m.G1
	if d2 == 0 {
		goto aM
	}
	aO = ae
	bz = aK
	bA = aL
	bB = aM
	bC = aN
aN:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 14) != 0 {
		goto aO
	}
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bI
	n = bM
	aP = bJ
	G = bK
	d = bL
	goto g
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = k
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
h:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	e = bT
	goto i
j:
	q = aP
	goto k
l:
	if q != 0 {
		t = n
		u = q
		v = G
		w = d
		goto b
	}
	if c&3 != 0 {
		t = n
		u = q
		v = G
		w = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&2048 != 0 {
		t = n
		u = q
		v = H
		w = d
		goto b
	}
	I = base.B2i32(H&16415 != 16389)
	o = H
	goto m
n:
	aQ = bW
	goto o
p:
	aR = aQ
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = c
		g = n
		h = I
		i = o
		j = d
		k = 0
		goto a
	}
	goto s
t:
	b0 = *(*int32)(unsafe.Add(a, _consts[84]))
	J = b0
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn6075(m, n, J)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b3 = m.G1
	if b3 == aS {
		f = c
		g = n
		h = J
		i = o
		j = d
		k = aS
		goto a
	}
	ag = b2
	goto w
x:
	r = ag
	goto y
z:
	aT = b4
	goto A
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 2) != 0 {
		goto aR
	}
	ah = n
aS:
	b9 = m.G1
	if b9 == 0 {
		bn = ah
		bo = r
		Y = o
		Z = d
		goto ad
	}
	l = ah
	goto C
aR:
	m.StepsLeft = b - 1
	b7 = Fn7320(m, c, n)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		f = c
		g = n
		h = r
		i = o
		j = d
		k = 2
		goto a
	}
	ah = b7
	goto aS
D:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554432 <= uint32(cb) {
		aC = l
		aD = r
		aE = o
		aF = d
		goto ax
	}
	cc = *(*int32)(unsafe.Add(a, _consts[85]))
	K = cc
	goto E
F:
	ai = 0
	ce = m.G1
	if ce == 2 {
		goto aT
	}
	aj = l
	N = K
	aU = ai
	aV = ai
aU:
	cn = m.G1
	if cn == 2 {
		goto aV
	}
	aW = ai
aW:
	cu = m.G1
	if cu == 0 {
		goto aX
	}
	al = aU
	am = aV
aY:
	cw = m.G1
	aY = 0
	if base.B2i32(cw == aY)|base.B2i32(aW == aY) != 0 {
		goto aZ
	}
	a0 = N
a0:
	cz = m.G1
	if cz == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = l
		h = K
		i = o
		j = d
		k = 3
		goto a
	}
	y = a1
	goto G
aT:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	ck = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aj = cj
	N = ck
	aU = cm
	aV = cl
	goto aU
a2:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a1 = 0
	goto d
aV:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aW = ct
	goto aW
aX:
	cv = m.G0
	ak = cv - 16
	m.G0 = ak
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aX
	al = aX
	am = ak
	goto aY
aZ:
	aZ = 0
	m.StepsLeft = b - 1
	cx = Fn8635(m, al, aj, N, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto a2
	}
	a0 = cx
	goto a0
a1:
	m.G0 = am + 16
	a1 = a0
	goto d
H:
	a2 = cK
	goto I
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 4) != 0 {
		goto a3
	}
	S = y
a4:
	di = m.G1
	if di == 0 {
		goto a5
	}
	bc = S
a6:
	as = bc
	goto K
a3:
	an = 0
	cM = m.G1
	if cM == 2 {
		goto a7
	}
	ao = l
	Q = 3169
	a3 = an
	a4 = an
a8:
	cV = m.G1
	if cV == 2 {
		goto a9
	}
	a5 = an
ba:
	c2 = m.G1
	if c2 == 0 {
		goto bb
	}
	aq = a3
	ar = a4
bc:
	c4 = m.G1
	a7 = 0
	if base.B2i32(c4 == a7)|base.B2i32(a5 == a7) != 0 {
		goto bd
	}
	a9 = Q
be:
	c7 = m.G1
	if c7 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		f = c
		g = l
		h = y
		i = o
		j = d
		k = 4
		goto a
	}
	S = ba
	goto a4
a7:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ao = cR
	Q = cS
	a3 = cU
	a4 = cT
	goto a8
bg:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a8
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	ba = 0
	goto e
a9:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a5 = c1
	goto ba
bb:
	c3 = m.G0
	ap = c3 - 16
	m.G0 = ap
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a6
	aq = a6
	ar = ap
	goto bc
bd:
	a8 = 0
	m.StepsLeft = b - 1
	c5 = Fn8635(m, aq, ao, Q, a8)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto bg
	}
	a9 = c5
	goto be
bf:
	m.G0 = ar + 16
	ba = a9
	goto e
a5:
	bb = base.B2i32(S == 0)
	if S == 0 {
		by = c
		aG = l
		aH = bb
		aI = o
		aJ = d
		goto aD
	}
	bc = bb
	goto a6
L:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		t = l
		u = as
		v = T
		w = d
		goto b
	}
	z = base.B2i32(T&16415 != 16389)
	U = T
	goto M
N:
	bd = dk
	goto O
P:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto bh
	}
bi:
	dn = m.G1
	if dn != 0 {
		goto bj
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	be = do
bk:
	V = be
	goto Q
bh:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		f = c
		g = l
		h = z
		i = U
		j = d
		k = 5
		goto a
	}
	goto bi
bj:
	be = U
	goto bk
R:
	if V&31 != 12 {
		ae = c
		aK = l
		aL = z
		aM = V
		aN = d
		goto aJ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	W = bg
	at = bg
	A = bf
	goto S
T:
	X = at
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18081180 {
		bh = X
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if au != 0 {
		X = au
		goto bl
	}
	av = au
	goto U
V:
	m.StepsLeft = b - 1
	Fn4019(m, W, 18081180)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = c
		g = l
		h = W
		i = av
		j = A
		k = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bi = c + 20
	bj = A & 1
	if bj == 0 {
		goto bm
	}
	p = bi
bn:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(aw) < 5 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p+20)))
	bk = int32(int64(dw) + int64(int32(8)<<(uint(aw)%32)))
	if bk == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw<<3)+uint32(_consts[86])))
	bl = dx << 2
	if bl == 0 {
		goto c
	}
	base.MemoryFill(m, bk, int32(0), bl)
c:
	bm = p + 3
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dz = dy + 1
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dz)
	ax = bj
	ay = p
	goto aa
bm:
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = dv
	goto bn
ab:
	m.StepsLeft = b - 1
	Fn7367(m, c, l)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = c
		g = l
		h = ax
		i = ay
		j = A
		k = 7
		goto a
	}
	goto ac
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bp
	s = base.B2i32(33554431 < uint32(bp))
	goto af
ag:
	if s != 0 {
		bv = B
		bw = Y
		bx = Z
		goto as
	}
	if B&31 != 12 {
		aO = c
		bz = B
		bA = s
		bB = Y
		bC = Z
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = bq & -2
	az = br
	C = bq
	D = br
	goto ah
ai:
	aa = az
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 18081180 {
		bs = aa
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aA != 0 {
		aa = aA
		goto bo
	}
	aB = aA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4019(m, D, 18081180)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		f = c
		g = aB
		h = s
		i = C
		j = D
		k = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bt = c + 20
	if C&1 != 0 {
		goto bp
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dJ
bq:
	ab = bu
	goto ap
bp:
	bu = bt
	goto bq
aq:
	m.StepsLeft = b - 1
	Fn7507(m, ab)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		f = c
		g = ab
		h = s
		i = C
		j = D
		k = 9
		goto a
	}
	goto ar
at:
	m.StepsLeft = b
	return c
au:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = c
		g = t
		h = u
		i = v
		j = w
		k = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dR = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = dR
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16841623, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = ac
		g = aC
		h = aD
		i = aE
		j = aF
		k = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dW = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = dW
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16881286, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = ad
		g = aG
		h = aH
		i = aI
		j = aJ
		k = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn4020(m, ae, 16796388)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		f = ae
		g = aK
		h = aL
		i = aM
		j = aN
		k = 13
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn4020(m, aO, 16796388)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		f = aO
		g = bz
		h = bA
		i = bB
		j = bC
		k = 14
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bt, bu, bv, bw, bx, x, by, bz, bA, bB, bC, bD, bE, bF, c int32
	var i, ab, aG, B, aH, C, y, bG, bH, bI, bJ, bK, bL, bM, g, bN int32
	var bO, aI, E, d, bP, ac, ad, I, bQ, aJ, bR, aK, bS, bT, bU, aL int32
	var ae, bV, aM, aN, aO, aj, aP, F, G, bW, J, bX, aQ, ak, al, am int32
	var bY, aR, bZ, b0, aS, aT, b1, aU, b2, an, aV, f, K, t, b3, aW int32
	var b4, af, b5, b6, b7, b8, b9, L, ca, cb, cc, cd, ce, ao, ap, ag int32
	var aX, aY, cf, cg, ch, ci, cj, ck, cl, aZ, cm, cn, aq, a0, co, cp int32
	var cq, ar, as, cr, a1, cs, ct, a2, cu, cv, cw, cx, cy, cz, cA, N int32
	var cB, cC, cD, a3, cE, e, cF, at, cG, cH, a4, D, u, cI, cJ, cK int32
	var O, cL, cM, a5, a6, au, v, w, cN, ah, av, aw, cO, cP, cQ, a7 int32
	var cR, cS, ax, ai, h, cT, cU, cV, a8, a9, P, cW, cX, cY, cZ, c0 int32
	var ay, ba, bb, bc, bd, c1, be, bf, bg, bh, bi, c2, Q, R, S, T int32
	var U, V, c3, c4, c5, az, aA, aB, aC, aD, aE, c6, c7, c8, W, X int32
	var Y, H, Z, aa, c9, da, db, bj, bk, bl, bm, bn, bo, bp, dc, dd int32
	var aF, de, df, dg, j, k, l, n, o, p, q, r, s, dh, di, dj int32
	var dk, dl, dm, z, dn, do, dp int32
	var bq, dq, br, dr, bs, ds int64
	A = 0
	bt = m.G1
	if bt == 2 {
		goto e
	}
	c = l0
	i = l1
	ab = A
	aG = A
	B = A
	aH = A
	C = A
	y = A
f:
	bG = m.G1
	if bG == 2 {
		goto g
	}
	g = A
h:
	bN = m.G1
	if bN == 0 {
		goto i
	}
	E = aG
	d = aH
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	ad = ab
	I = E
l:
	bQ = m.G1
	if I != 0 {
		goto m
	}
	aJ = 1
n:
	if aJ != 0 {
		goto o
	}
	ae = ad
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	aj = ae
	aP = I
	F = B
	G = C
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	al = aj
	am = aP
t:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	aS = al
	aT = am
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	f = aS
	K = aT
	t = y
z:
	b3 = m.G1
	if K != 0 {
		goto A
	}
	aW = 1
B:
	if aW != 0 {
		goto C
	}
	ay = i
	ba = K
	bb = F
	bc = G
	bd = t
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
F:
	be = ay
	bf = ba
	bg = bb
	bh = bc
	bi = bd
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	Q = be
	R = f
	S = bf
	T = bg
	U = bh
	V = bi
b:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 8) != 0 {
		goto I
	}
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	az = Q
	aA = R
	aB = S
	aC = T
	aD = U
	aE = V
L:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 9) != 0 {
		goto M
	}
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	W = az
	X = aA
	Y = aB
	H = aC
	Z = aD
	aa = aE
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 10) != 0 {
		goto P
	}
Q:
	db = m.G1
	if db == 0 {
		goto R
	}
	bj = W
	bk = X
	bl = Y
	bm = H
	bn = d
	bo = Z
	bp = aa
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	aF = c
U:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 11) != 0 {
		goto V
	}
W:
	dg = m.G1
	if dg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = by
	i = bF
	ab = bz
	aG = bA
	B = bB
	aH = bC
	C = bD
	y = bE
	goto f
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = s
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 32
	m.StepsLeft = b
	return 0
g:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	g = bM
	goto h
i:
	bO = m.G0
	aI = bO - 48
	m.G0 = aI
	E = base.B2i32(c == 0)
	d = aI
	goto j
k:
	if E != 0 {
		Q = i
		R = ab
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	if c&3 != 0 {
		Q = i
		R = ab
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&2048 != 0 {
		Q = i
		R = ac
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	ad = ac
	I = base.B2i32(ac&16415 != 16389)
	goto l
m:
	aJ = bQ
	goto n
o:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(g == aK) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT != 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = bU
ab:
	ae = aL
	goto p
Y:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = c
		k = i
		l = ad
		n = I
		o = B
		p = d
		q = C
		r = y
		s = 0
		goto a
	}
	goto Z
aa:
	aL = ad
	goto ab
q:
	if ae&31 != 12 {
		az = i
		aA = ae
		aB = I
		aC = B
		aD = C
		aE = y
		goto L
	}
	aM = c + 16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = aN & -2
	aj = aO
	aP = aM
	F = aO
	G = aN
	goto r
s:
	J = aj
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = base.B2i32(J == 18081180)
	if J == 18081180 {
		aS = J
		aT = bX
		goto x
	}
	aQ = J + 52
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ak != 0 {
		J = ak
		goto ac
	}
	al = ak
	am = aQ
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, F, 18081180)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bZ = m.G1
	if bZ == aR {
		j = c
		k = i
		l = al
		n = am
		o = F
		p = d
		q = G
		r = y
		s = aR
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aU = c + 20
	if G&1 == 0 {
		goto ad
	}
	an = aU
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(an+12)))
	f = an
	K = base.B2i32(aV == 0)
	t = aV
	goto z
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	an = b2
	goto ae
A:
	aW = b3
	goto B
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	e = F
ag:
	cF = m.G1
	if cF == 0 {
		goto ah
	}
	D = K
	u = G
ai:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto aj
	}
	O = i
ak:
	cL = m.G1
	if cL == 0 {
		goto al
	}
	au = O
	v = D
	w = t
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	aw = au
ao:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 4) != 0 {
		goto ap
	}
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	a7 = aw
as:
	cR = m.G1
	if cR == 0 {
		goto at
	}
	ai = a7
	h = u
au:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 5) != 0 {
		goto av
	}
aw:
	cV = m.G1
	if cV == 0 {
		goto ax
	}
	P = ai
ay:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 6) != 0 {
		goto az
	}
aA:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 7) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	ay = P
	ba = v
	bb = e
	bc = h
	bd = w
	goto D
af:
	af = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	ao = af
	ap = 24
	ag = 18081180
	aX = af
	aY = af
aF:
	cf = m.G1
	if cf == 2 {
		goto aG
	}
	aZ = af
aH:
	cm = m.G1
	if cm == 0 {
		goto aI
	}
	ar = aX
	as = aY
aJ:
	cr = m.G1
	a1 = 0
	if base.B2i32(cr == a1)|base.B2i32(aZ == a1) != 0 {
		goto aK
	}
	a2 = ag
aL:
	cu = m.G1
	if cu == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		j = c
		k = i
		l = f
		n = K
		o = F
		p = d
		q = G
		r = t
		s = 2
		goto a
	}
	e = a3
	goto ag
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ao = ca
	ap = cb
	ag = cc
	aX = ce
	aY = cd
	goto aF
aN:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ar
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	a3 = 0
	goto d
aG:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aZ = cl
	goto aH
aI:
	cn = m.G0
	aq = cn - 16
	m.G0 = aq
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	ar = cq
	as = aq
	goto aJ
aK:
	m.StepsLeft = b - 1
	cs = Fn4474(m, ar, ao, ap, ag)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aN
	}
	a2 = cs
	goto aL
aM:
	m.G0 = as + 16
	a3 = a2
	goto d
ah:
	at = e + 20
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cG&1 != 0 {
		goto aO
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	a4 = cH
aP:
	D = a4
	u = at
	goto ai
aO:
	a4 = at
	goto aP
aj:
	m.StepsLeft = b - 1
	cJ = Fn7492(m, D, i, t)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = c
		k = i
		l = f
		n = D
		o = e
		p = d
		q = u
		r = t
		s = 3
		goto a
	}
	O = cJ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	if e == 0 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	if e&3 != 0 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if cM&31 != 12 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a6 = a5 & -2
	au = a6
	v = a6
	w = a5
	goto am
an:
	ah = au
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 18081180 {
		a7 = ah
		goto as
	}
	av = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if av != 0 {
		ah = av
		goto aQ
	}
	aw = av
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4019(m, v, 18081180)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = c
		k = aw
		l = f
		n = v
		o = e
		p = d
		q = u
		r = w
		s = 4
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if w&1 == 0 {
		goto aR
	}
	ax = u
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ai = d + 36
	h = ax
	goto au
aR:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = cS
	goto aS
av:
	m.StepsLeft = b - 1
	Fn7304(m, c, 4126, ai)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = c
		k = ai
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 5
		goto a
	}
	goto aw
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(33554432 <= uint32(a8))
	if 33554432 <= uint32(a8) {
		bj = a9
		bk = f
		bl = v
		bm = e
		bn = d
		bo = h
		bp = w
		goto S
	}
	bq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dq
	br = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dr
	bs = *(*int64)(unsafe.Add(a, uint32(f)))
	ds = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ds
	*(*int64)(unsafe.Add(a, uint32(h))) = bs
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	P = a9
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4544(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = c
		k = P
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 6
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4544(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		j = c
		k = P
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 7
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 44
	be = P
	bf = v
	bg = e
	bh = h
	bi = w
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ay
	goto F
H:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = c
		k = Q
		l = R
		n = S
		o = T
		p = d
		q = U
		r = V
		s = 8
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = c
		k = az
		l = aA
		n = aB
		o = aC
		p = d
		q = aD
		r = aE
		s = 9
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn4020(m, H, 16796388)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = c
		k = W
		l = X
		n = Y
		o = H
		p = d
		q = Z
		r = aa
		s = 10
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dd = *(*int32)(unsafe.Add(a, _consts[62]))
	aF = dd
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, aF, 16841518, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = aF
		k = bj
		l = bk
		n = bl
		o = bm
		p = bn
		q = bo
		r = bp
		s = 11
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, c, j, ay, Q, az, ak, F, R, S, I, J, bN, bO, bP int32
	var bQ, bR, bS, bT, o, bU, bV, T, U, k, bW, aA, aB, aC, al, am int32
	var bX, aD, bY, bZ, an, b0, r, ao, b1, K, b2, b3, aE, b4, d, b5 int32
	var b6, b7, aF, aG, aH, b8, b9, aI, aJ, V, i, l, L, s, ca, cb int32
	var cc, W, n, p, cd, ce, cf, f, cg, aK, ch, ci, X, cj, aL, ap int32
	var aq, ck, cl, aM, cm, Y, ar, Z, G, cn, co, aN, aO, aa, ab, cp int32
	var aP, cq, cr, cs, aQ, ac, ct, aR, aS, aT, cu, cv, ad, aU, aV, aW int32
	var aX, aY, cw, aZ, a0, a1, a2, a3, H, cx, a4, cy, ae, t, cz, cA int32
	var a5, a6, af, ag, cB, a7, cC, cD, cE, a8, N, cF, a9, ba, bb, cG int32
	var cH, as, bc, bd, be, cI, cJ, bf, at, O, cK, bg, au, ah, cL, bh int32
	var cM, cN, cO, cP, cQ, bi, cR, cS, q, ai, cT, cU, cV, cW, cX, cY int32
	var cZ, P, c0, av, c1, c2, bj, bk, bl, aw, c3, bm, c4, c5, c6, bn int32
	var c7, c8, c9, da, db, dc, dd, aj, de, df, dg, dh, di, dj, bo, dk int32
	var dl, dm, dn, do, dp, bp, bq, br, bs, bt, bu, bv, bw, dq, dr, ax int32
	var ds, dt, du, u, v, w, x, y, z, A, B, C, D, E, dv, dw int32
	var dx, dy, dz, dA, g, dB, dC, dD int32
	_ = c6
	h = 0
	bx = m.G1
	if bx == 2 {
		goto l
	}
	c = l0
	j = l1
	ay = h
	Q = h
	az = h
	ak = h
	F = h
	R = h
	S = h
	I = h
	J = h
m:
	bN = m.G1
	if bN == 2 {
		goto n
	}
	o = h
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	U = ay
	k = az
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	am = U
s:
	bX = m.G1
	aD = 0
	if base.B2i32(bX == aD)|base.B2i32(o == aD) != 0 {
		goto t
	}
	an = j
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
w:
	r = an
	ao = am
x:
	b1 = m.G1
	if b1 != 0 {
		goto y
	}
	K = c + 16
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
	d = R
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	V = r
	i = ao
	l = Q
	L = K
	s = S
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	W = V
	n = I
	p = J
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	f = W
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	Y = i
	ar = l
	Z = L
	G = F
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	aa = Y
	ab = ar
L:
	cp = m.G1
	if ab != 0 {
		goto M
	}
	aP = 1
N:
	if aP != 0 {
		goto O
	}
	ac = aa
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	aV = ac
	aW = ab
R:
	aX = aV
	aY = aW
S:
	cw = m.G1
	if cw != 0 {
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = aZ
	a1 = aZ & 3145728
U:
	a2 = a0
	a3 = aX
	H = a1
V:
	cx = m.G1
	if cx == 0 {
		goto W
	}
	ae = a2
	t = a3
X:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
	af = ae
	ag = Z
Z:
	cB = m.G1
	if af != 0 {
		goto aa
	}
	a7 = 1
ab:
	if a7 != 0 {
		goto ac
	}
	N = ag
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	bc = af
af:
	bd = bc
	be = N
ag:
	cI = m.G1
	if cI != 0 {
		goto ah
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = cJ & 3145728
ai:
	at = be
	O = bf
aj:
	cK = m.G1
	if cK == 0 {
		goto ak
	}
	ah = O
al:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 5) != 0 {
		goto am
	}
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	bp = ah
	bq = f
	br = t
	bs = H
	bt = at
	bu = G
	bv = n
	bw = p
ap:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	ax = bp
ar:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 6) != 0 {
		goto as
	}
at:
	du = m.G1
	if du == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 44
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bC
	j = bM
	ay = bD
	Q = bE
	az = bF
	ak = bG
	F = bH
	R = bI
	S = bJ
	I = bK
	J = bL
	goto m
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = E
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = D
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 44
	m.StepsLeft = b
	return 0
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	o = bT
	goto o
p:
	bV = m.G0
	T = bV - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	U = base.B2i32(j == 0)
	k = T
	goto q
r:
	if U != 0 {
		al = U
		goto d
	}
	aA = j & 3
	if aA != 0 {
		al = aA
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = base.B2i32(aB&31 == 5)
	if aB&31 == 5 {
		r = j
		ao = aC
		goto x
	}
	al = aC
d:
	am = al
	goto s
t:
	m.StepsLeft = b - 1
	bY = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = c
		v = j
		w = am
		x = Q
		y = ak
		z = F
		A = R
		B = S
		C = I
		D = J
		E = 0
		goto a
	}
	an = bY
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	goto w
y:
	K = ak
	goto z
A:
	m.StepsLeft = b - 1
	b3 = Fn3600(m, c, r)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b4 = m.G1
	if b4 == aE {
		u = c
		v = r
		w = ao
		x = Q
		y = K
		z = F
		A = R
		B = S
		C = I
		D = J
		E = aE
		goto a
	}
	d = b3
	goto B
C:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6&32 != 0 {
		goto av
	}
	aF = K
aw:
	aG = r + 16
	aH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aI = aG
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	V = base.B2i32(aJ^2147483647 < aH)
	i = aJ
	l = aH
	L = aF
	s = aI
	goto D
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	aF = b7
	goto aw
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = b9
	goto ay
E:
	if V != 0 {
		bp = c
		bq = V
		br = i
		bs = l
		bt = L
		bu = F
		bv = I
		bw = J
		goto ap
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = *(*int32)(unsafe.Add(a, _consts[69]))
	W = cc
	n = cb
	p = i + l
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn7527(m, W, 0, p, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		u = c
		v = W
		w = i
		x = l
		y = L
		z = F
		A = d
		B = s
		C = n
		D = p
		E = 2
		goto a
	}
	f = ce
	goto H
I:
	aK = f + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ch&32 != 0 {
		goto az
	}
	X = aK
aA:
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, X, L, l)
e:
	cj = base.B2i32(i == 0)
	if i == 0 {
		ap = cj
		goto f
	}
	aL = base.B2i32(i == 0)
	if i == 0 {
		ap = aL
		goto f
	}
	base.MemoryCopy(m, l+X, s, i)
	ap = aL
f:
	aq = X + p
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ck)
	if n < 2 {
		goto g
	}
	if n == 0 {
		goto g
	}
	base.MemoryFill(m, aq, int32(0), n)
g:
	if d == 0 {
		goto aB
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+68)))
	aM = cl & 16777215
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Y = cm
	ar = aq
	Z = ap
	G = aM
	goto J
az:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	X = ci
	goto aA
aB:
	aM = 0
	goto aC
K:
	if Y != 0 {
		aX = Y
		aY = ar
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 127
	aO = int32(uint32(co)>>22) & aN
	aa = aO
	ab = base.B2i32(aO != aN)
	goto L
M:
	aP = cp
	goto N
O:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(o == 3) != 0 {
		goto aD
	}
	aQ = aa
aE:
	ac = aQ
	goto P
aD:
	m.StepsLeft = b - 1
	cr = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		u = c
		v = f
		w = aa
		x = ab
		y = Z
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 3
		goto a
	}
	aQ = cr
	goto aE
Q:
	aR = 1048576
	aS = 0
	if ac < aS {
		ad = aS
		goto h
	}
	aT = ac & 16777215
	cu = *(*int32)(unsafe.Add(a, _consts[67]))
	if cu <= aT {
		ad = 0
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[68])))
	ad = cv
h:
	aU = base.B2i32(ad != d)
	if ad != d {
		a2 = c
		a3 = aU
		H = aR
		goto V
	}
	aV = aU
	aW = aR
	goto R
T:
	a0 = c
	a1 = aY
	goto U
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	ae = cy
	t = a4
	goto X
Y:
	if ae != 0 {
		bd = ae
		be = Z
		goto ag
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = 127
	a6 = int32(uint32(cA)>>22) & a5
	af = base.B2i32(a6 != a5)
	ag = a6
	goto Z
aa:
	a7 = cB
	goto ab
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 4) != 0 {
		goto aF
	}
	a8 = ag
aG:
	N = a8
	goto ad
aF:
	m.StepsLeft = b - 1
	cD = Fn3568(m, t)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = af
		v = f
		w = t
		x = H
		y = ag
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 4
		goto a
	}
	a8 = cD
	goto aG
ae:
	a9 = 1048576
	ba = 0
	if N < ba {
		as = ba
		goto i
	}
	bb = N & 16777215
	cG = *(*int32)(unsafe.Add(a, _consts[67]))
	if cG <= bb {
		as = 0
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[68])))
	as = cH
i:
	if as != d {
		at = N
		O = a9
		goto aj
	}
	bc = a9
	goto af
ah:
	bf = bd
	goto ai
ak:
	if H == 1048576 {
		au = O
		goto j
	}
	if H != 2097152 {
		goto aH
	}
	if O == 1048576 {
		goto aI
	}
	bg = O
aJ:
	au = bg
j:
	ah = au
	goto al
aH:
	au = 0
	goto j
aI:
	bg = 2097152
	goto aJ
am:
	bh = 0
	cM = m.G1
	if cM == 2 {
		goto aK
	}
	q = f
	ai = G
aL:
	cT = m.G1
	if cT == 2 {
		goto aM
	}
	P = bh
aN:
	c0 = m.G1
	if c0 != 0 {
		goto aO
	}
	av = base.B2i32(q == 0)
aP:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto aQ
	}
	if av != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if bj&2048 != 0 {
		goto c
	}
	bk = base.B2i32(bj&16415 != 16389)
aR:
	if bk != 0 {
		goto aS
	}
	bl = 1
aT:
	aw = 0
	c3 = m.G1
	if base.B2i32(c3 == aw)|base.B2i32(P == aw) != 0 {
		goto aU
	}
	bm = aw
aV:
	if bm != 0 {
		goto aW
	}
aX:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto aY
	}
aZ:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(P == 2) != 0 {
		goto a0
	}
a1:
	da = m.G1
	if da == 0 {
		goto k
	}
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(P == 3) != 0 {
		goto a2
	}
a3:
	dd = m.G1
	if dd == 0 {
		goto a4
	}
k:
	dn = m.G1
	if dn == 1 {
		u = ah
		v = f
		w = t
		x = H
		y = at
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 5
		goto a
	}
	goto an
aK:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bi)))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	q = cR
	ai = cS
	goto aL
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aj
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = q
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ai
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	goto k
aM:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	P = cZ
	goto aN
aO:
	av = bh
	goto aP
aQ:
	bk = av
	goto aR
aS:
	bl = c1
	goto aT
aU:
	bm = bl
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn7564(m, q)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aj = 0
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	c6 = Fn3590(m, ai)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c7 = m.G1
	if c7 == bn {
		aj = bn
		goto b
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3596(m, q, ai)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aj = 2
		goto b
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4103(m, q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aj = 3
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dp&-3145729 | ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 8
	m.G0 = k + 16
	m.StepsLeft = b
	return f
aq:
	dr = *(*int32)(unsafe.Add(a, _consts[34]))
	ax = dr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16862664, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		u = ax
		v = bq
		w = br
		x = bs
		y = bt
		z = bu
		A = d
		B = s
		C = bv
		D = bw
		E = 6
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bJ, bK, bL, bM, bN, u, bO, bP, bQ, bR, bS, bT, G, x, d int32
	var aK, y, aL, bU, bV, bW, bX, bY, bZ, b0, i, b1, aM, aN, H, f int32
	var b2, aO, b3, b4, g, b5, b6, z, b7, b8, b9, ca, cb, A, cc, cd int32
	var ce, cf, cg, e, aP, aQ, am, an, ch, ci, cj, ck, cl, cm, cn, I int32
	var co, aR, J, K, cp, aS, cq, aT, cr, cs, j, ct, L, ao, N, O int32
	var cu, aU, aV, P, Q, cv, aW, cw, cx, aX, cy, aY, ap, cz, cA, aZ int32
	var cB, a0, a1, aq, ar, cC, cD, cE, cF, a2, n, cG, a3, as, at, au int32
	var av, aw, cH, cI, cJ, cK, cL, cM, B, cN, cO, cP, a4, cQ, cR, cS int32
	var a5, a6, R, C, cT, a7, cU, cV, cW, a8, S, cX, a9, ba, cY, cZ int32
	var T, c0, U, c, c1, c2, V, W, c3, X, c4, c5, bb, ax, k, c6 int32
	var c7, c8, bc, c9, bd, da, db, dc, o, dd, D, be, bf, de, h, Y int32
	var df, bg, bh, bi, Z, bj, ay, dg, az, bk, bl, bm, aA, aB, bn, bo int32
	var bp, l, bq, dh, br, bs, bt, di, bu, bv, bw, dj, bx, by, aC, dk int32
	var aD, aE, aa, ab, ac, ad, dl, dm, bz, bA, ae, v, dn, E, do, dp int32
	var dq, bB, dr, af, ds, dt, du, ag, dv, dw, ah, ai, aj, ak, dx, dy int32
	var bC, bD, bE, bF, aF, al, aG, aH, dz, bG, bH, bI, aI, dA, dB, dC int32
	var aJ, dD, dE, dF, p, q, r, s, t, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	F = 0
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	G = l0
	x = l1
	d = l2
	aK = F
	y = F
	aL = F
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	i = F
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	H = aK
	f = aL
p:
	b2 = m.G1
	aO = 0
	if base.B2i32(b2 == aO)|base.B2i32(i == aO) != 0 {
		goto q
	}
	g = G
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
t:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	R = x
	C = H
x:
	cT = m.G1
	if C != 0 {
		goto y
	}
	a7 = 1
z:
	if a7 != 0 {
		goto A
	}
	S = R
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	U = S
	c = y
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	V = U
	W = C
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	ax = V
	k = W
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	ae = g
	v = ax
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	E = ae
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto M
	}
N:
	dq = m.G1
	if dq == 0 {
		ah = E
		ai = v
		aj = k
		ak = c
		goto c
	}
	bB = E
O:
	dr = m.G1
	if dr != 0 {
		goto P
	}
	af = f + 12
Q:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	ag = af
S:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	ah = ag
	ai = v
	aj = k
	ak = c
c:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	bE = ah
	bF = ai
W:
	aF = bE
	al = bF
	aG = aj
	aH = ak
f:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	bG = aF
	bH = al
	bI = aG
	aI = aH
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aJ = bG
aa:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 6) != 0 {
		goto ab
	}
ac:
	dF = m.G1
	if dF == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = bO
	x = bT
	d = bP
	aK = bQ
	y = bR
	aL = bS
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = t
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = f
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	m.StepsLeft = b
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	i = b0
	goto n
o:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	H = aM
	f = aN
	goto p
q:
	m.StepsLeft = b - 1
	b3 = Fn7830(m, G, x, 40960)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		p = G
		q = x
		r = H
		s = y
		t = 0
		goto a
	}
	g = b3
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	goto t
u:
	z = 0
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	e = d
	aP = z
	aQ = z
	am = z
	an = z
af:
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	I = z
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	J = aP
	K = aQ
aj:
	cp = m.G1
	if K != 0 {
		goto ak
	}
	aS = 1
al:
	if aS == 0 {
		n = J
		goto b
	}
	cq = m.G1
	aT = 0
	if base.B2i32(cq == aT)|base.B2i32(I == aT) != 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
	L = J
	ao = K
	N = am
	O = an
ap:
	cu = m.G1
	if cu == 0 {
		goto aq
	}
	P = L
	Q = ao
ar:
	cv = m.G1
	if Q != 0 {
		goto as
	}
	aW = 1
at:
	if aW != 0 {
		goto au
	}
	ap = P
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	a0 = ap
	a1 = Q
ax:
	aq = a0
	ar = a1
ay:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(I == 2) != 0 {
		goto az
	}
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	a2 = aq
aC:
	n = a2
b:
	cG = m.G1
	a3 = 3145728
	if base.B2i32(cG == 0)&base.B2i32(n&a3 == a3) != 0 {
		goto aD
	}
g:
	a4 = 1
	cQ = m.G1
	if cQ == a4 {
		p = g
		q = x
		r = H
		s = y
		t = a4
		goto a
	}
	goto v
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = cc
	aP = cg
	aQ = cd
	am = cf
	an = ce
	goto af
d:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aw
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = au
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	goto g
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	I = cn
	goto ah
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aR
	K = base.B2i32(aR&1074288640 == 0)
	goto aj
ak:
	aS = cp
	goto al
am:
	m.StepsLeft = b - 1
	Fn7531(m, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		as = J
		at = K
		au = am
		av = an
		aw = 0
		goto d
	}
	goto an
ao:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j&8192 == 0 {
		n = j
		goto b
	}
	if e == 0 {
		n = j
		goto b
	}
	if e&3 != 0 {
		n = j
		goto b
	}
	if j&1073745920 == 0 {
		n = j
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = j
	ao = 1
	N = base.B2i32(uint32(j&532676608) < 12582912)
	O = ct
	goto ap
aq:
	if N != 0 {
		aq = L
		ar = ao
		goto ay
	}
	aU = 127
	aV = int32(uint32(L)>>22) & aU
	P = aV
	Q = base.B2i32(aV != aU)
	goto ar
as:
	aW = cv
	goto at
au:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(I == 1) != 0 {
		goto aE
	}
	aY = P
aF:
	ap = aY
	goto av
aE:
	m.StepsLeft = b - 1
	cx = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cy = m.G1
	if cy == aX {
		as = P
		at = Q
		au = N
		av = O
		aw = aX
		goto d
	}
	aY = cx
	goto aF
aw:
	m.StepsLeft = b - 1
	cA = Fn3575(m, ap)
	a = m.M
	b = m.StepsLeft
	aZ = cA + 12
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cB
	goto ax
az:
	m.StepsLeft = b - 1
	Fn7521(m, e, O, 0, ar)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		as = aq
		at = ar
		au = N
		av = O
		aw = 2
		goto d
	}
	goto aA
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cF
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -3145729
	goto g
w:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = 127
	a6 = int32(uint32(cS)>>22) & a5
	R = a6
	C = base.B2i32(a6 != a5)
	goto x
y:
	a7 = cT
	goto z
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto aG
	}
	a8 = R
aH:
	S = a8
	goto B
aG:
	m.StepsLeft = b - 1
	cV = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = g
		q = R
		r = C
		s = y
		t = 2
		goto a
	}
	a8 = cV
	goto aH
C:
	a9 = 0
	if S < a9 {
		T = a9
		goto h
	}
	ba = S & 16777215
	cY = *(*int32)(unsafe.Add(a, _consts[67]))
	if cY <= ba {
		T = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[68])))
	T = cZ
h:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+71))))
	U = c0 & 1
	c = T
	goto D
E:
	if U != 0 {
		bG = g
		bH = U
		bI = C
		aI = c
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	V = 2
	W = base.B2i32(c2 == 0)
	goto F
G:
	if W != 0 {
		aF = g
		al = V
		aG = W
		aH = c
		goto f
	}
	X = d + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c4&32 != 0 {
		goto aI
	}
	bb = X
aJ:
	if bb == 0 {
		aF = g
		al = V
		aG = X
		aH = c
		goto f
	}
	ax = base.B2i32(uint32(g) < 4194304)
	k = X
	goto H
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(X)))
	bb = c5
	goto aJ
I:
	if ax == 0 {
		goto aK
	}
aL:
	bc = g & 1048576
	if bc != 0 {
		bA = bc
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c9&3145728 == 1048576 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[76]))
	da = base.B2i32(c != bd)
	if c != bd {
		bA = da
		goto i
	}
e:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if db&32 != 0 {
		goto aM
	}
	o = k
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = o + dd
	if uint32(D) <= uint32(o) {
		goto aO
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bf = (be - 97) & 255
	if uint32(bf) <= 25 {
		goto aP
	}
aQ:
	h = o + 1
	Y = base.B2i32(uint32(bf) < 26)
aR:
	df = base.B2i32(uint32(D) <= uint32(h))
	if uint32(D) <= uint32(h) {
		aa = Y
		ab = df
		ac = h
		ad = c
		goto j
	}
	bg = D - h
	bh = bg & 3
	if bh == 0 {
		goto aS
	}
	bi = Y
	Z = h
	bj = bh
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((ay-65)&255) <= 25 {
		goto aU
	}
	az = bi
aV:
	bk = 1
	bl = Z + bk
	bm = bj - bk
	if bm != 0 {
		bi = az
		Z = bl
		bj = bm
		goto aT
	}
	aA = az
	aB = bl
	bn = ay
aW:
	if 4294967292 < uint32(h-D) {
		aa = aA
		ab = aB
		ac = h
		ad = bn
		goto j
	}
	bo = h + bg
	bp = aA
	l = aB
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((bq-65)&255) <= 25 {
		goto aY
	}
	br = bp
aZ:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if uint32((bs-65)&255) <= 25 {
		goto a0
	}
	bu = br
a1:
	bv = l + 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if uint32((bw-65)&255) <= 25 {
		goto a2
	}
	bx = bu
a3:
	by = l + 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((aC-65)&255) <= 25 {
		goto a4
	}
	aD = bx
a5:
	aE = l + 4
	if bo != aE {
		bp = aD
		l = aE
		goto aX
	}
	aa = aD
	ab = aE
	ac = bo
	ad = aC
j:
	dl = base.B2i32(aa&1 == 0)
	if aa&1 == 0 {
		ah = dl
		ai = ab
		aj = ac
		ak = ad
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = dm | 262144
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bz
	ah = bz
	ai = ab
	aj = ac
	ak = ad
	goto c
i:
	ae = base.B2i32(uint32(g) < 4194304)
	v = bA
	goto J
aK:
	c7 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c == c7 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c8 == 1 {
		goto e
	}
	goto aL
aM:
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	o = dc
	goto aN
aO:
	h = o
	Y = 0
	goto aR
aP:
	de = be - 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(de)
	goto aQ
aS:
	aA = Y
	aB = h
	bn = c
	goto aW
aU:
	dg = ay | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(dg)
	az = 1
	goto aV
aY:
	dh = bq | 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dh)
	br = 1
	goto aZ
a0:
	bt = 1
	di = bs | 32
	*(*uint8)(unsafe.Add(a, uint32(l+bt))) = uint8(di)
	bu = bt
	goto a1
a2:
	dj = bw | 32
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(dj)
	bx = 1
	goto a3
a4:
	dk = aC | 32
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(dk)
	aD = 1
	goto a5
K:
	if ae != 0 {
		bB = ae
		goto O
	}
	E = f + 12
	goto L
M:
	m.StepsLeft = b - 1
	Fn7831(m, d, d, E, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		p = E
		q = v
		r = k
		s = c
		t = 3
		goto a
	}
	goto N
P:
	af = bB
	goto Q
R:
	m.StepsLeft = b - 1
	dt = Fn7832(m, d, af, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		p = af
		q = v
		r = k
		s = c
		t = 4
		goto a
	}
	ag = dt
	goto S
T:
	m.StepsLeft = b - 1
	Fn7584(m, d, ag)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		p = ag
		q = v
		r = k
		s = c
		t = 5
		goto a
	}
	goto U
V:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	bC = dy & 4
	if bC != 0 {
		goto a6
	}
	bD = 2
a7:
	bE = bC
	bF = bD
	goto W
a6:
	bD = d
	goto a7
X:
	m.G0 = f + 16
	m.StepsLeft = b
	return al
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	dC = *(*int32)(unsafe.Add(a, _consts[88]))
	aJ = dC
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16816346, f)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		p = aJ
		q = bH
		r = bI
		s = aI
		t = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7748(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, s, af, P, J, aE, Q, R, K, S, L, bG, bH, bI, bJ, bK int32
	var bL, bM, r, bN, bO, T, bP, bQ, U, bR, aF, bS, bT, ag, bU, c int32
	var aG, bV, bW, aH, aI, V, W, bX, aJ, bY, bZ, aK, b0, aL, N, b1 int32
	var aM, aN, b2, b3, ah, aO, b4, b5, O, X, Y, Z, g, b6, b7, b8 int32
	var h, b9, aP, ca, aQ, aR, aS, cb, cc, aT, ai, l, aj, t, n, u int32
	var cd, aU, v, ak, d, ce, cf, cg, al, ch, aV, aW, aX, aY, am, aZ int32
	var an, ao, ci, a0, a1, a2, a3, i, j, a4, cj, a5, a6, ck, a7, a8 int32
	var cl, a9, ba, cm, cn, co, cp, cq, bb, bc, bd, ap, aq, aa, cr, be int32
	var ab, ac, w, ar, cs, ct, cu, cv, cw, cx, as, cy, cz, cA, ad, at int32
	var au, cB, cC, cD, cE, cF, cG, cH, cI, bf, cJ, cK, bg, cL, cM, cN int32
	var cO, cP, cQ, cR, av, cS, cT, cU, bh, cV, o, cW, aw, ax, bi, bj int32
	var cX, bk, ay, bl, az, cY, cZ, c0, bm, aA, bn, aB, x, aC, ae, c1 int32
	var c2, c3, p, c4, c5, aD, bo, bp, bq, q, c6, c7, c8, y, z, A int32
	var B, C, D, E, F, G, H, I, c9, da, db, dc, dd, de, k, df int32
	var dg, dh int32
	e = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	s = l0
	af = e
	P = e
	J = e
	aE = e
	Q = e
	R = e
	K = e
	S = e
	L = e
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	r = e
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	T = aE
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	U = T
n:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(r == aF) != 0 {
		goto o
	}
	ag = s
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	c = ag
	aG = U
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	V = af
	W = aG
t:
	bX = m.G1
	if W != 0 {
		goto u
	}
	aJ = 1
v:
	if aJ != 0 {
		goto w
	}
	N = V
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	O = P
	X = W
	Y = Q
	Z = R
	g = S
z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	h = K
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	ai = N
	l = O
	aj = J
	t = X
	n = Z
	u = L
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	v = ai
	ak = aj
	d = Y
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
	al = ak
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	ap = al
	aq = t
	aa = n
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	ab = aq
L:
	ac = v
	w = l
	ar = ap
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(r == 4) != 0 {
		goto N
	}
	o = ar
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bi = ac
	bj = w
Q:
	cX = m.G1
	if cX == 0 {
		q = ab
		goto a
	}
	bk = bi
	ay = bj
	bl = o
	az = ab
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	bn = az
T:
	aB = bk
	x = ay
	aC = bl
	ae = bn
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 5) != 0 {
		goto V
	}
	p = aC
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
	bq = ae
Y:
	q = bq
a:
	c6 = m.G1
	if c6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 40
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bw
	af = by
	P = bx
	J = bz
	aE = bF
	Q = bA
	R = bB
	K = bC
	S = bD
	L = bE
	goto h
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = H
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 40
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = bM
	goto j
k:
	bO = *(*int32)(unsafe.Add(a, uint32(s+12)))
	T = base.B2i32(1 < bO)
	goto l
m:
	if T != 0 {
		c = s
		aG = T
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[69]))
	U = bQ
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn7557(m, U, s)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = s
		z = af
		A = P
		B = J
		C = U
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = 0
		goto b
	}
	ag = bS
	goto p
q:
	m.StepsLeft = b
	return ag
s:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 127
	aI = int32(uint32(bW)>>22) & aH
	V = aI
	W = base.B2i32(aI != aH)
	goto t
u:
	aJ = bX
	goto v
w:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 1) != 0 {
		goto aa
	}
	aL = V
ab:
	N = aL
	goto x
aa:
	m.StepsLeft = b - 1
	bZ = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b0 = m.G1
	if b0 == aK {
		y = c
		z = V
		A = P
		B = J
		C = W
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = aK
		goto b
	}
	aL = bZ
	goto ab
y:
	aM = 0
	if N < aM {
		ah = aM
		goto c
	}
	aN = N & 16777215
	b2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if b2 <= aN {
		ah = 0
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN<<4)+uint32(_consts[68])))
	ah = b3
c:
	aO = c + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b5 = *(*int32)(unsafe.Add(a, _consts[69]))
	O = c + 16
	X = b5
	Y = aO
	Z = b4
	g = ah
	goto z
A:
	m.StepsLeft = b - 1
	b7 = Fn7527(m, X, 0, Z, g)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		y = c
		z = N
		A = O
		B = J
		C = X
		D = Y
		E = Z
		F = K
		G = g
		H = L
		I = 2
		goto b
	}
	h = b7
	goto B
C:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&8192 != 0 {
		goto ac
	}
	aQ = O
ad:
	aR = h + 16
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cb&32 != 0 {
		goto ae
	}
	aT = aR
af:
	ai = aT
	l = aQ
	aj = base.B2i32(2 <= aS)
	t = aS
	n = aP & 3145728
	u = h + 12
	goto D
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = ca
	goto ad
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = cc
	goto af
E:
	if aj != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		v = ai + aU
		ak = aU
		d = l + t
		goto F
	}
	q = n
	goto a
G:
	m.StepsLeft = b - 1
	cf = Fn7602(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = c
		z = v
		A = l
		B = ak
		C = t
		D = d
		E = n
		F = h
		G = g
		H = u
		I = 3
		goto b
	}
	al = cf
	goto H
I:
	aV = 0
	aW = base.B2i32(al == aV)
	if aW != aV {
		bd = 2097152
		ap = aW
		aq = bd
		aa = base.B2i32(n != bd)
		goto J
	}
	if uint32(d) <= uint32(l) {
		goto ag
	}
	aX = t & 7
	if aX != 0 {
		goto ah
	}
	a2 = v
	a3 = l
ai:
	if uint32(t) < 8 {
		goto aj
	}
	i = a2 - 8
	j = a3
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 7
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i+a4))) = uint8(cj)
	a5 = 6
	a6 = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j+a6))))
	*(*uint8)(unsafe.Add(a, uint32(i+a5))) = uint8(ck)
	a7 = 5
	a8 = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j+a8))))
	*(*uint8)(unsafe.Add(a, uint32(i+a7))) = uint8(cl)
	a9 = 4
	ba = 3
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j+ba))))
	*(*uint8)(unsafe.Add(a, uint32(i+a9))) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j+a9))))
	*(*uint8)(unsafe.Add(a, uint32(i+ba))) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j+a7))))
	*(*uint8)(unsafe.Add(a, uint32(i+a8))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j+a5))))
	*(*uint8)(unsafe.Add(a, uint32(i+a6))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j+a4))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cq)
	bb = 8
	bc = j + bb
	if d != bc {
		i = i - bb
		j = bc
		goto ak
	}
	q = n
	goto a
ag:
	q = n
	goto a
ah:
	aY = v
	am = l
	aZ = aX
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = aY - an
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ci)
	a0 = am + an
	a1 = aZ - an
	if a1 != 0 {
		aY = ao
		am = a0
		aZ = a1
		goto al
	}
	a2 = ao
	a3 = a0
	goto ai
aj:
	q = n
	goto a
K:
	if aa != 0 {
		bk = v
		ay = l
		bl = ap
		az = aq
		goto R
	}
	be = 2097152
	if uint32(d) <= uint32(l) {
		q = be
		goto a
	}
	ab = be
	goto L
N:
	ct = m.G1
	if ct == 2 {
		goto am
	}
	ad = w
	at = d
	au = g
an:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto ao
	}
	bf = 0
ap:
	if base.B2i32(cB == 0)|base.B2i32(bf == 0) != 0 {
		goto aq
	}
	bg = ad
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		y = c
		z = ac
		A = w
		B = ar
		C = ab
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 4
		goto b
	}
	o = bh
	goto O
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ad = cy
	at = cz
	au = cA
	goto an
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ad
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto d
ao:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bf = cI
	goto ap
aq:
	m.StepsLeft = b - 1
	cJ = Fn7102(m, ad, at, au)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	bg = cJ
	goto ar
as:
	bh = bg
	goto d
P:
	aw = ac - o
	if o == 0 {
		goto e
	}
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, aw, w, o)
e:
	ax = w + o
	if uint32(ax) < uint32(d) {
		ac = aw
		w = ax
		ar = o
		goto M
	}
	bi = aw
	bj = ax
	goto Q
S:
	cZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if cZ == 1 {
		goto au
	}
	aA = az
av:
	if uint32(d) <= uint32(ay) {
		q = aA
		goto a
	}
	bn = aA
	goto T
au:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if c0&1 != 0 {
		goto aw
	}
	bm = 1048576
ax:
	aA = bm
	goto av
aw:
	bm = 2097152
	goto ax
V:
	m.StepsLeft = b - 1
	c2 = Fn3608(m, x, d, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		y = c
		z = aB
		A = x
		B = aC
		C = ae
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 5
		goto b
	}
	p = c2
	goto W
X:
	if p <= 1 {
		goto ay
	}
az:
	aD = 0
aA:
	bo = aB - p
	if p == 0 {
		goto f
	}
	if p == 0 {
		goto f
	}
	base.MemoryCopy(m, bo, x, p)
f:
	bp = x + p
	if uint32(bp) < uint32(d) {
		aB = bo
		x = bp
		aC = p
		ae = aD
		goto U
	}
	bq = aD
	goto Y
ay:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= c5 {
		aD = ae
		goto aA
	}
	goto az
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q | c8&-3145729
	m.StepsLeft = b
	return h
}
func Fn7819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bD, bE, bF, bG, bH, p, bI, bJ, bK, bL, bM, bN, c, d, aK int32
	var ag, t, aL, bO, bP, bQ, bR, bS, bT, bU, g, bV, bW, ah, aM, ai int32
	var u, bX, aN, aj, bY, bZ, b0, b1, b2, z, b3, b4, b5, b6, v, A int32
	var ak, B, b7, b8, b9, ca, cb, cc, cd, C, ce, aO, cf, cg, D, ch int32
	var ci, aP, cj, al, ck, cl, cm, aQ, cn, am, an, ao, co, cp, cq, cr int32
	var cs, ct, E, cu, cv, cw, aR, cx, ap, cy, aS, F, G, cz, aT, aU int32
	var H, I, cA, aV, cB, cC, aW, cD, aX, J, cE, aY, aZ, a0, cF, cG int32
	var aq, cH, cI, cJ, a1, K, L, N, cK, cL, cM, ar, cN, cO, a2, a3 int32
	var as, O, at, cP, P, cQ, a4, Q, w, cR, a5, a6, R, S, cS, a7 int32
	var cT, cU, cV, a8, T, cW, a9, ba, bb, cX, cY, au, cZ, c0, c1, bc int32
	var U, V, W, c2, c3, c4, av, c5, c6, bd, be, bf, bg, X, aw, Y int32
	var c7, c8, bh, bi, ax, c9, bj, da, db, Z, bk, dc, bl, ay, az, bm int32
	var aa, ab, bn, bo, aA, bp, aB, aC, x, dd, ac, y, de, bq, df, dg int32
	var h, dh, ad, di, br, dj, dk, f, dl, q, dm, bs, aD, bt, dn, ae int32
	var af, aE, do, dp, dq, bu, dr, bv, ds, dt, aF, bw, du, dv, aG, aH int32
	var aI, bx, dw, dx, by, aJ, bz, bA, bB, bC, e, dy, i, j, k, l int32
	var n, o, dz, dA, dB, dC, dD, dE, r, dF, dG, dH int32
	s = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	c = l0
	d = l1
	aK = s
	ag = s
	t = s
	aL = s
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	g = s
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	ai = aK
	u = aL
m:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(g == aN) != 0 {
		goto n
	}
	ap = ai
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	F = ap
	G = ag
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	H = F
	I = G
s:
	cA = m.G1
	if H != 0 {
		goto t
	}
	aV = 1
u:
	if aV != 0 {
		goto v
	}
	J = I
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	K = H
	L = J
	N = t
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ar = K
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	a3 = L
C:
	as = ar
	O = a3
	at = N
D:
	cP = m.G1
	if cP != 0 {
		goto E
	}
	P = base.B2i32(as != 1048576)
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	Q = P
	w = at
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	R = Q
	S = O
J:
	cS = m.G1
	if R != 0 {
		goto K
	}
	a7 = 1
L:
	if a7 != 0 {
		goto M
	}
	T = S
N:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	U = R
	V = T
	W = w
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	av = U
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	bf = V
	bg = W
T:
	X = av
	aw = bf
	Y = bg
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	aB = X
	aC = aw
	x = Y
d:
	dd = m.G1
	if dd == 0 {
		goto W
	}
	ac = aB
	y = aC
X:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	h = ac
Z:
	dh = m.G1
	if dh != 0 {
		goto aa
	}
	ad = u + 12
ab:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	f = ad
ad:
	dl = m.G1
	if dl == 0 {
		goto ae
	}
	ae = d
	af = y
	aE = x
af:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	bu = aE
ah:
	dr = m.G1
	if dr == 0 {
		goto ai
	}
	bC = af
aj:
	e = bC
a:
	dy = m.G1
	if dy == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bI
	d = bN
	aK = bJ
	ag = bK
	t = bL
	aL = bM
	goto i
b:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = o
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = u
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto k
l:
	bW = m.G0
	ah = bW - 16
	m.G0 = ah
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aM
	ai = aM
	u = ah
	goto m
n:
	aj = 0
	bY = m.G1
	if bY == 2 {
		goto al
	}
	v = c
	A = d
	ak = aj
	B = aj
am:
	b7 = m.G1
	if b7 == 2 {
		goto an
	}
	C = aj
ao:
	ce = m.G1
	aO = 0
	if base.B2i32(ce == aO)|base.B2i32(C == aO) != 0 {
		goto ap
	}
	D = ak
aq:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 1) != 0 {
		goto ar
	}
	al = B
as:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(C == 2) != 0 {
		goto at
	}
	aQ = v
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		i = c
		j = d
		k = ai
		l = ag
		n = t
		o = 0
		goto b
	}
	ap = aR
	goto o
al:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = b3
	A = b6
	ak = b4
	B = b5
	goto am
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ao
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = an
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aR = 0
	goto e
an:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	C = cd
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn3568(m, v)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		am = ak
		an = B
		ao = 0
		goto c
	}
	D = cf
	goto aq
ar:
	m.StepsLeft = b - 1
	ci = Fn3568(m, A)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cj = m.G1
	if cj == aP {
		am = D
		an = B
		ao = aP
		goto c
	}
	al = ci
	goto as
at:
	m.StepsLeft = b - 1
	cl = Fn3601(m, v, A, D, al)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		am = D
		an = al
		ao = 2
		goto c
	}
	aQ = cl
	goto au
av:
	aR = aQ
	goto e
p:
	if ap != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(c)))
		F = aS & 3145728
		G = aS
		goto q
	}
	e = 2
	goto a
r:
	if F != 0 {
		as = F
		O = G
		at = t
		goto D
	}
	aT = 127
	aU = int32(uint32(G)>>22) & aT
	H = base.B2i32(aU != aT)
	I = aU
	goto s
t:
	aV = cA
	goto u
v:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 1) != 0 {
		goto aw
	}
	aX = I
ax:
	J = aX
	goto w
aw:
	m.StepsLeft = b - 1
	cC = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cD = m.G1
	if cD == aW {
		i = c
		j = d
		k = H
		l = I
		n = t
		o = aW
		goto b
	}
	aX = cC
	goto ax
x:
	aY = c + 16
	aZ = 0
	if J < aZ {
		aq = aZ
		goto f
	}
	a0 = J & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[67]))
	if cF <= a0 {
		aq = 0
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[68])))
	aq = cG
f:
	cH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI&32 != 0 {
		goto ay
	}
	a1 = aY
az:
	K = a1
	L = aq
	N = cH
	goto y
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a1 = cJ
	goto az
z:
	m.StepsLeft = b - 1
	cL = Fn7540(m, K, N, L)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = c
		j = d
		k = K
		l = L
		n = N
		o = 2
		goto b
	}
	ar = cL
	goto A
B:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = cO&-3145729 | ar
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	a3 = a2
	goto C
E:
	P = as
	goto F
G:
	if P != 0 {
		aB = P
		aC = O
		x = at
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = a4 & 3145728
	w = a4
	goto H
I:
	if Q != 0 {
		X = Q
		aw = O
		Y = w
		goto U
	}
	a5 = 127
	a6 = int32(uint32(w)>>22) & a5
	R = base.B2i32(a6 != a5)
	S = a6
	goto J
K:
	a7 = cS
	goto L
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto aA
	}
	a8 = S
aB:
	T = a8
	goto N
aA:
	m.StepsLeft = b - 1
	cU = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = c
		j = d
		k = R
		l = S
		n = w
		o = 3
		goto b
	}
	a8 = cU
	goto aB
O:
	a9 = d + 16
	ba = 0
	if T < ba {
		au = ba
		goto g
	}
	bb = T & 16777215
	cX = *(*int32)(unsafe.Add(a, _consts[67]))
	if cX <= bb {
		au = 0
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[68])))
	au = cY
g:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c0&32 != 0 {
		goto aC
	}
	bc = a9
aD:
	U = bc
	V = au
	W = cZ
	goto P
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	bc = c1
	goto aD
Q:
	m.StepsLeft = b - 1
	c3 = Fn7540(m, U, W, V)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = c
		j = d
		k = U
		l = V
		n = W
		o = 4
		goto b
	}
	av = c3
	goto R
S:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = c6 & -3145729
	be = bd | av
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	bf = bd
	bg = be
	goto T
V:
	c8 = base.B2i32(X != 1048576)
	if X != 1048576 {
		aB = c8
		aC = aw
		x = Y
		goto d
	}
	bh = 0
	bi = 12
	ax = *(*int32)(unsafe.Add(a, uint32(c+bi)))
	c9 = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	if ax != c9 {
		e = bh
		goto a
	}
	bj = c + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aE
	}
	Z = bj
aF:
	bk = d + 16
	if Y&8192 != 0 {
		goto aG
	}
	bl = bk
aH:
	if uint32(Z+ax) <= uint32(Z) {
		goto aI
	}
	ay = bl
	az = Z
	bm = ax
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aa != ab {
		goto aK
	}
aL:
	aA = 1
	bp = bm - aA
	if bp != 0 {
		ay = ay + aA
		az = az + aA
		bm = bp
		goto aJ
	}
	e = 6
	goto a
aE:
	db = *(*int32)(unsafe.Add(a, uint32(bj)))
	Z = db
	goto aF
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dc
	goto aH
aI:
	e = 6
	goto a
aK:
	if uint32((aa-91)&255) < 230 {
		goto aM
	}
	bn = aa | 32
aN:
	if uint32((ab-91)&255) < 230 {
		goto aO
	}
	bo = ab | 32
aP:
	if bn != bo {
		e = bh
		goto a
	}
	goto aL
aM:
	bn = aa
	goto aN
aO:
	bo = ab
	goto aP
W:
	ac = u + 12
	y = 6
	goto X
Y:
	bq = 1
	m.StepsLeft = b - 1
	df = Fn7734(m, bq, ac, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bq {
		i = c
		j = d
		k = ac
		l = y
		n = x
		o = 5
		goto b
	}
	h = df
	goto Z
aa:
	ad = c
	goto ab
ac:
	br = 1
	m.StepsLeft = b - 1
	dj = Fn7734(m, br, ad, d)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == br {
		i = ad
		j = d
		k = h
		l = y
		n = x
		o = 6
		goto b
	}
	f = dj
	goto ad
ae:
	if f == h {
		e = y
		goto a
	}
	q = 0
	if f == q {
		e = q
		goto a
	}
	if f&3 != 0 {
		e = q
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if dm&31 != 5 {
		e = q
		goto a
	}
	bs = 12
	aD = *(*int32)(unsafe.Add(a, uint32(h+bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f+bs)))
	dn = base.B2i32(aD != bt)
	if aD != bt {
		e = q
		goto a
	}
	ae = aD
	af = q
	aE = dn
	goto af
ag:
	m.StepsLeft = b - 1
	dp = Fn7639(m, h, f)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = f
		j = ae
		k = h
		l = af
		n = aE
		o = 7
		goto b
	}
	bu = dp
	goto ah
ai:
	if bu == 0 {
		e = af
		goto a
	}
	bv = h + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ds&32 != 0 {
		goto aQ
	}
	aF = bv
aR:
	bw = f + 16
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if du&32 != 0 {
		goto aS
	}
	aG = bw
aT:
	if aG == aF {
		e = 6
		goto a
	}
	if ae != 0 {
		goto aU
	}
aV:
	bA = 0
aW:
	if bA != 0 {
		goto aX
	}
	bB = 6
aY:
	bC = bB
	goto aj
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(bv)))
	aF = dt
	goto aR
aS:
	dv = *(*int32)(unsafe.Add(a, uint32(bw)))
	aG = dv
	goto aT
aU:
	aH = aF
	aI = aG
	bx = ae
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	by = dw - dx
	if by != 0 {
		bA = by
		goto aW
	}
	aJ = 1
	bz = bx - aJ
	if bz != 0 {
		aH = aH + aJ
		aI = aI + aJ
		bx = bz
		goto aZ
	}
	goto aV
aX:
	bB = 0
	goto aY
ak:
	m.G0 = u + 16
	m.StepsLeft = b
	return e
}
func Fn7929(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cH, cI, cJ, cK, cL, G, cM, cN, cO, cP, d, bF, bG, H, cQ int32
	var cR, cS, cT, cU, cV, cW, f, cX, cY, bH, I, c, cZ, J, c0, aN int32
	var p, c1, aO, bI, c2, c3, aP, bJ, c4, c5, aQ, bK, c6, c7, bL, K int32
	var c8, aR, bM, L, c9, bN, bO, da, db, dc, dd, de, N, df, dg, dh int32
	var di, O, P, Q, bP, dj, dk, dl, dm, dn, do, dp, R, dq, dr, aS int32
	var q, ds, bQ, dt, du, aT, dv, dw, dx, S, T, dy, dz, bR, dA, aU int32
	var dB, dC, dD, aV, aW, aX, dE, dF, dG, dH, dI, dJ, U, dK, dL, dM int32
	var dN, dO, bS, dP, bT, V, e, dQ, W, dR, aY, r, dS, aZ, bU, dT int32
	var dU, a0, bV, dV, dW, a1, bW, dX, dY, bX, X, dZ, a2, Y, Z, a3 int32
	var d0, bY, bZ, d1, d2, d3, d4, d5, aa, d6, d7, d8, d9, ab, ac, ad int32
	var b0, ea, eb, ec, ed, ee, ef, eg, ae, eh, ei, a4, s, ej, b1, ek int32
	var el, a5, em, en, af, ag, eo, ep, b2, eq, a6, er, es, et, a7, a8 int32
	var a9, eu, ev, ew, ex, ey, ez, ah, eA, eB, eC, b3, eD, eE, l, ba int32
	var eF, b4, eG, bb, b5, eH, eI, ai, b6, b7, eJ, eK, t, b8, eL, eM int32
	var b9, bc, aj, bd, u, eN, ca, eO, eP, eQ, eR, eS, cb, eT, eU, v int32
	var cc, eV, eW, eX, eY, eZ, e0, e1, cd, e2, e3, be, e4, ce, e5, e6 int32
	var cf, e7, e8, e9, fa, fb, fc, fd, cg, fe, ff, fg, ch, fh, k, fi int32
	var ci, fj, fk, bf, fl, fm, fn, bg, fo, ak, fp, fq, al, fr, fs, ft int32
	var fu, fv, fw, cj, fx, fy, w, x, fz, fA, fB, fC, fD, fE, fF, bh int32
	var fG, ck, fH, cl, cm, fI, fJ, bi, fK, am, fL, fM, bj, fN, fO, cn int32
	var fP, co, fQ, cp, cq, cr, fR, fS, fT, fU, fV, fW, cs, fX, fY, fZ int32
	var bk, f0, ct, bl, f1, an, f2, f3, f4, y, f5, ao, f6, ap, cu, bm int32
	var bn, f7, f8, f9, n, aq, ga, cv, cw, cx, ar, bo, gb, gc, gd, cy int32
	var bp, bq, as, ge, at, br, bs, gf, au, gg, cz, gh, gi, gj, gk, gl int32
	var av, gm, gn, gp, gq, aw, ax, ay, cA, gr, gs, gt, gu, gv, gw, gx int32
	var az, gy, gz, bt, z, gA, cB, gB, gC, bu, gD, gE, gF, aA, aB, gG int32
	var gH, cC, gI, bv, gJ, gK, gL, bw, bx, by, gM, gN, gO, gP, gQ, gR int32
	var aC, gS, gT, gU, gV, gW, A, B, C, gX, gY, gZ, o, aD, D, g0 int32
	var g1, cD, g2, g3, g4, g5, g6, aE, g7, g8, g9, ha, aF, aG, aH, cE int32
	var hb, hc, hd, he, hf, hg, hh, aI, hi, hj, bz, E, hk, cF, hl, hm int32
	var bA, hn, ho, hp, aJ, aK, hq, hr, cG, hs, bB, ht, hu, hv, bC, bD int32
	var bE, hw, hx, hy, hz, hA, hB, aL, hC, hD, hE, hF, hG, g, h, i int32
	var j, hH, hI, hJ, hK, hL, hM, aM, hN, hO, hP int32
	F = 0
	cH = m.G1
	if cH == 2 {
		goto q
	}
	d = l0
	bF = F
	bG = F
	H = F
r:
	cQ = m.G1
	if cQ == 2 {
		goto s
	}
	f = F
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	I = bF
	c = bG
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	L = I
x:
	c9 = m.G1
	bN = 0
	if base.B2i32(c9 == bN)|base.B2i32(f == bN) != 0 {
		goto y
	}
z:
	dO = m.G1
	if dO == 0 {
		goto A
	}
	bS = L
B:
	dP = m.G1
	if dP == 0 {
		goto C
	}
	V = bS
	e = H
D:
	dQ = m.G1
	if dQ == 0 {
		goto E
	}
	Z = d
	a3 = V
F:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
H:
	eE = m.G1
	if eE == 0 {
		goto I
	}
	l = Z
	ba = a3
J:
	eF = m.G1
	if eF == 0 {
		goto K
	}
	u = ba
L:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	k = l
N:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	bf = u
P:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	bg = bf
R:
	fo = m.G1
	if fo != 0 {
		goto S
	}
	ak = base.B2i32(bg == 0)
T:
	fp = m.G1
	if fp == 0 {
		goto U
	}
	al = ak
V:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	ct = al
X:
	bl = ct
Y:
	f1 = m.G1
	if f1 == 0 {
		goto Z
	}
	an = k
aa:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	y = an
ac:
	f5 = m.G1
	if f5 != 0 {
		goto ad
	}
	ao = base.B2i32(y&1 == 0)
ae:
	f6 = m.G1
	if f6 == 0 {
		goto af
	}
	bm = y
	bn = ao
ag:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
ai:
	f9 = m.G1
	if f9 == 0 {
		goto aj
	}
	n = bm
	aq = bn
ak:
	ga = m.G1
	if ga == 0 {
		goto al
	}
	cx = aq
am:
	ar = n
	bo = cx
an:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
	cy = bo
ap:
	bp = ar
	bq = e
	as = cy
i:
	ge = m.G1
	if ge == 0 {
		goto aq
	}
	at = bp
	br = as
	bs = bq
ar:
	gf = m.G1
	if gf == 0 {
		goto as
	}
	au = br
at:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	gW = m.G1
	if gW == 0 {
		goto aw
	}
	A = at
	B = au
	C = bs
b:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	gZ = m.G1
	if gZ == 0 {
		goto az
	}
	o = A
	aD = B
	D = C
c:
	g0 = m.G1
	if g0 == 0 {
		goto aA
	}
aB:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	hG = m.G1
	if hG == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = cM
	bF = cP
	bG = cN
	H = cO
	goto r
a:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = j
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = i
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 16
	m.StepsLeft = b
	return 0
s:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	f = cW
	goto t
u:
	cY = m.G0
	bH = cY + -64
	m.G0 = bH
	I = base.B2i32(174 < uint32(d))
	c = bH
	goto v
w:
	if I != 0 {
		bS = I
		goto B
	}
	if uint32((d+111)&255) < 2 {
		bp = d
		bq = H
		as = 146
		goto i
	}
	J = 0
	c0 = m.G0
	aN = c0 - 16
	if 174 < uint32(d) {
		goto aF
	}
	p = d
aG:
	if p == 0 {
		aR = J
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(c1) <= uint32(p) {
		aR = J
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	bI = aO + 20
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+16))))
	if c2&1 == 0 {
		goto aH
	}
	aP = bI
aI:
	bJ = int32(uint32(p) >> 9)
	c4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(c4) <= uint32(bJ) {
		K = J
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c5+bJ<<2)))
	if aQ == 0 {
		K = J
		goto k
	}
	bK = aQ + 20
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if c6&1 != 0 {
		goto aJ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = c7
aK:
	K = bL + p&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aN + 12
	if K == 0 {
		goto aL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aR = c8
j:
	bM = aR
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bM
	L = c + 48
	goto x
aF:
	p = int32(uint32(d) >> 4)
	goto aG
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	aP = c3
	goto aI
aJ:
	bL = bK
	goto aK
aL:
	bM = 0
	goto aM
y:
	bO = 0
	da = m.G1
	if da == 2 {
		goto aN
	}
	O = d
	P = 16795491
	Q = L
	bP = bO
aO:
	dj = m.G1
	if dj == 2 {
		goto aP
	}
	R = bO
aQ:
	dq = m.G1
	if dq == 0 {
		goto aR
	}
	q = bP
aS:
	ds = m.G1
	bQ = 0
	if base.B2i32(ds == bQ)|base.B2i32(R == bQ) != 0 {
		goto aT
	}
	aT = P
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	S = O
	T = aT
aW:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(R == 1) != 0 {
		goto aX
	}
	aU = S
aY:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(R == 2) != 0 {
		goto aZ
	}
a0:
	dD = m.G1
	if dD == 0 {
		goto a1
	}
a2:
	dN = m.G1
	if dN == 1 {
		g = d
		h = L
		i = H
		j = 0
		goto a
	}
	goto z
aN:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	dg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(N)+12))
	di = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = df
	P = di
	Q = dg
	bP = dh
	goto aO
d:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aX
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = q
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto a2
aP:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	R = dp
	goto aQ
aR:
	dr = m.G0
	aS = dr - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = Q
	q = aS
	goto aS
aT:
	m.StepsLeft = b - 1
	dt = Fn7448(m, P, Q)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aV = O
		aW = P
		aX = 0
		goto d
	}
	aT = dt
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	m.StepsLeft = b - 1
	dw = Fn4010(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dw
	dx = *(*int32)(unsafe.Add(a, _consts[90]))
	S = q + 8
	T = dx
	goto aW
aX:
	m.StepsLeft = b - 1
	dz = Fn6087(m, 2, S, T)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dA = m.G1
	if dA == bR {
		aV = S
		aW = T
		aX = bR
		goto d
	}
	aU = dz
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4122(m, aU)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aV = aU
		aW = T
		aX = 2
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bT = d & 14
	V = int32(1) << (uint(bT) % 32) & 21573
	e = bT
	goto D
E:
	if V != 0 {
		l = d
		ba = V
		goto J
	}
	if e == 8 {
		bp = d
		bq = e
		as = d
		goto i
	}
	W = 0
	dR = m.G0
	aY = dR - 16
	if 174 < uint32(d) {
		goto a3
	}
	r = d
a4:
	if r == 0 {
		a2 = W
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(dS) <= uint32(r) {
		a2 = W
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aZ
	bU = aZ + 20
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	if dT&1 == 0 {
		goto a5
	}
	a0 = bU
a6:
	bV = int32(uint32(r) >> 9)
	dV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(dV) <= uint32(bV) {
		X = W
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dW+bV<<2)))
	if a1 == 0 {
		X = W
		goto m
	}
	bW = a1 + 20
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if dX&1 != 0 {
		goto a7
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = dY
a8:
	X = bX + r&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aY + 12
	if X == 0 {
		goto a9
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(X+4)))
	a2 = dZ
l:
	Y = a2
ba:
	if Y != 0 {
		at = d
		br = Y
		bs = e
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	Z = c + 16
	a3 = Y
	goto F
a3:
	r = int32(uint32(d) >> 4)
	goto a4
a5:
	dU = *(*int32)(unsafe.Add(a, uint32(bU)))
	a0 = dU
	goto a6
a7:
	bX = bW
	goto a8
a9:
	Y = 0
	goto ba
G:
	bY = 2
	bZ = 0
	d1 = m.G1
	if d1 == bY {
		goto bb
	}
	ab = bY
	ac = 16795352
	ad = Z
	b0 = bZ
bc:
	ea = m.G1
	if ea == 2 {
		goto bd
	}
	ae = bZ
be:
	eh = m.G1
	if eh == 0 {
		goto bf
	}
	s = b0
bg:
	ej = m.G1
	b1 = 0
	if base.B2i32(ej == b1)|base.B2i32(ae == b1) != 0 {
		goto bh
	}
	a5 = ac
bi:
	em = m.G1
	if em == 0 {
		goto bj
	}
	af = ab
	ag = a5
bk:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(ae == 1) != 0 {
		goto bl
	}
	a6 = af
bm:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(ae == 2) != 0 {
		goto bn
	}
bo:
	et = m.G1
	if et == 0 {
		goto bp
	}
bq:
	b3 = 1
	eD = m.G1
	if eD == b3 {
		g = Z
		h = a3
		i = e
		j = b3
		goto a
	}
	goto H
bb:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = d6
	ac = d9
	ad = d7
	b0 = d8
	goto bc
e:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = a9
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = s
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	goto bq
bd:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	ae = eg
	goto be
bf:
	ei = m.G0
	a4 = ei - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ad
	s = a4
	goto bg
bh:
	m.StepsLeft = b - 1
	ek = Fn7448(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		a7 = ab
		a8 = ac
		a9 = 0
		goto e
	}
	a5 = ek
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	en = *(*int32)(unsafe.Add(a, _consts[90]))
	af = s + 8
	ag = en
	goto bk
bl:
	m.StepsLeft = b - 1
	ep = Fn6087(m, 2, af, ag)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eq = m.G1
	if eq == b2 {
		a7 = af
		a8 = ag
		a9 = b2
		goto e
	}
	a6 = ep
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4122(m, a6)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		a7 = a6
		a8 = ag
		a9 = 2
		goto e
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b4 = int32(uint32(l) >> 4)
	eG = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(eG) <= uint32(b4) {
		o = l
		aD = ba
		D = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bb
	b5 = bb + 20
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if eH&1 == 0 {
		goto br
	}
	ai = b5
bs:
	b6 = 0
	b7 = int32(uint32(l) >> 13)
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(eJ) <= uint32(b7) {
		bc = ai
		aj = b6
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	t = *(*int32)(unsafe.Add(a, uint32(eK+b7<<2)))
	if t == 0 {
		bc = t
		aj = b6
		goto n
	}
	b8 = t + 20
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if eL&1 != 0 {
		goto bt
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = eM
bu:
	bc = t
	aj = b9 + b4&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 56
	if aj == 0 {
		o = l
		aD = bc
		D = e
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bd == 0 {
		o = l
		aD = bd
		D = e
		goto c
	}
	u = bd
	goto L
br:
	eI = *(*int32)(unsafe.Add(a, uint32(b5)))
	ai = eI
	goto bs
bt:
	b9 = b8
	goto bu
M:
	ca = 0
	eO = m.G1
	if eO == 2 {
		goto bv
	}
	v = u
	cc = ca
bw:
	eV = m.G1
	if eV == 2 {
		goto bx
	}
	cd = ca
by:
	e2 = m.G1
	if e2 == 0 {
		goto bz
	}
	be = cc
bA:
	e4 = m.G1
	ce = 0
	if base.B2i32(e4 == ce)|base.B2i32(cd == ce) != 0 {
		goto bB
	}
	cf = v
bC:
	e7 = m.G1
	if e7 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fh = m.G1
	if fh == 1 {
		g = l
		h = u
		i = e
		j = 2
		goto a
	}
	k = ch
	goto N
bv:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 8
	eS = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(cb)))
	eU = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	v = eT
	cc = eU
	goto bw
bE:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = v
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = be
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	ch = 0
	goto o
bx:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cd = e1
	goto by
bz:
	m.StepsLeft = b - 1
	e3 = Fn6057(m, v)
	a = m.M
	b = m.StepsLeft
	be = e3
	goto bA
bB:
	m.StepsLeft = b - 1
	e5 = Fn7557(m, be, v)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bE
	}
	cf = e5
	goto bC
bD:
	ch = cf
	goto o
O:
	ci = 1
	m.StepsLeft = b - 1
	fj = Fn7565(m, k, 16942858, ci)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == ci {
		g = k
		h = u
		i = e
		j = 3
		goto a
	}
	bf = fj
	goto P
Q:
	m.StepsLeft = b - 1
	fm = Fn7931(m, k, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = k
		h = bf
		i = e
		j = 4
		goto a
	}
	bg = fm
	goto R
S:
	ak = bg
	goto T
U:
	if ak != 0 {
		bl = ak
		goto Y
	}
	fq = *(*int32)(unsafe.Add(a, _consts[91]))
	al = fq
	goto V
W:
	fs = m.G1
	if fs == 2 {
		goto bF
	}
	w = k
	x = al
bG:
	fz = m.G1
	if fz == 2 {
		goto bH
	}
	bh = 0
bI:
	fG = m.G1
	if x != 0 {
		goto bJ
	}
	ck = 1
bK:
	if ck != 0 {
		goto bL
	}
	am = w
bM:
	fL = m.G1
	if fL == 0 {
		goto bN
	}
	bj = x
bO:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(bh == 1) != 0 {
		goto bP
	}
	co = am
bQ:
	fQ = m.G1
	if fQ == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f0 = m.G1
	if f0 == 1 {
		g = k
		h = al
		i = e
		j = 5
		goto a
	}
	ct = bk
	goto X
bF:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 8
	fw = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(cj)))
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	w = fx
	x = fy
	goto bG
p:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = cr
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cp
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = cq
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 8
	bk = 0
	goto f
bH:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bh = fF
	goto bI
bJ:
	ck = fG
	goto bK
bL:
	fH = m.G1
	cl = 0
	if base.B2i32(fH == cl)|base.B2i32(bh == cl) != 0 {
		goto bS
	}
	bi = w
bT:
	fK = m.G1
	if fK == 0 {
		goto bU
	}
	am = bi
	goto bM
bS:
	cm = 0
	m.StepsLeft = b - 1
	fI = Fn3597(m, w, cm)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		cp = w
		cq = x
		cr = cm
		goto p
	}
	bi = fI
	goto bT
bU:
	bk = bi
	goto f
bN:
	fM = *(*int32)(unsafe.Add(a, uint32(x+68)))
	bj = fM & 16777215
	goto bO
bP:
	m.StepsLeft = b - 1
	fO = Fn3597(m, am, bj)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fP = m.G1
	if fP == cn {
		cp = am
		cq = bj
		cr = cn
		goto p
	}
	co = fO
	goto bQ
bR:
	bk = co
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	an = c + 56 | 1
	goto aa
ab:
	m.StepsLeft = b - 1
	f3 = Fn7513(m, 18691688, an, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		g = an
		h = bl
		i = e
		j = 6
		goto a
	}
	y = f3
	goto ac
ad:
	ao = bl
	goto ae
af:
	if ao != 0 {
		n = y
		aq = ao
		goto ak
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y&-2)))
	cu = base.B2i32(ap&255 == 14)
	if ap&255 == 14 {
		ar = ap
		bo = cu
		goto an
	}
	bm = ap
	bn = cu
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		g = bm
		h = bn
		i = e
		j = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if n == 0 {
		A = n
		B = aq
		C = e
		goto b
	}
	if n&2 != 0 {
		A = n
		B = aq
		C = e
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	cw = base.B2i32(cv&31 != 20)
	if cv&31 != 20 {
		A = n
		B = cw
		C = e
		goto b
	}
	cx = cw
	goto am
ao:
	m.StepsLeft = b - 1
	gc = Fn7932(m, ar)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = ar
		h = bo
		i = e
		j = 8
		goto a
	}
	cy = gc
	goto ap
aq:
	m.G0 = c - -64
	m.StepsLeft = b
	return as
as:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 4
	au = c + 32
	goto at
au:
	cz = 0
	gh = m.G1
	if gh == 2 {
		goto bV
	}
	aw = at
	ax = 16795447
	ay = au
	cA = cz
bW:
	gr = m.G1
	if gr == 2 {
		goto bX
	}
	az = cz
bY:
	gy = m.G1
	if gy == 0 {
		goto bZ
	}
	z = cA
b0:
	gA = m.G1
	cB = 0
	if base.B2i32(gA == cB)|base.B2i32(az == cB) != 0 {
		goto b1
	}
	bu = ax
b2:
	gD = m.G1
	if gD == 0 {
		goto b3
	}
	aA = aw
	aB = bu
b4:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(az == 1) != 0 {
		goto b5
	}
	bv = aA
b6:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(az == 2) != 0 {
		goto b7
	}
b8:
	gL = m.G1
	if gL == 0 {
		goto b9
	}
ca:
	gV = m.G1
	if gV == 1 {
		g = at
		h = au
		i = bs
		j = 9
		goto a
	}
	goto av
bV:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(av)))
	gn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = gm
	ax = gq
	ay = gn
	cA = gp
	goto bW
g:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = by
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = z
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	goto ca
bX:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	az = gx
	goto bY
bZ:
	gz = m.G0
	bt = gz - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ay
	z = bt
	goto b0
b1:
	m.StepsLeft = b - 1
	gB = Fn7448(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		bw = aw
		bx = ax
		by = 0
		goto g
	}
	bu = gB
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bu
	m.StepsLeft = b - 1
	gE = Fn4010(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = gE
	gF = *(*int32)(unsafe.Add(a, _consts[90]))
	aA = z + 8
	aB = gF
	goto b4
b5:
	m.StepsLeft = b - 1
	gH = Fn6087(m, 2, aA, aB)
	a = m.M
	b = m.StepsLeft
	cC = 1
	gI = m.G1
	if gI == cC {
		bw = aA
		bx = aB
		by = cC
		goto g
	}
	bv = gH
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4122(m, bv)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		bw = bv
		bx = aB
		by = 2
		goto g
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		g = A
		h = B
		i = C
		j = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D<<3 + 18084000
	goto aB
aC:
	cD = 0
	g2 = m.G1
	if g2 == 2 {
		goto cb
	}
	aF = o
	aG = 16795405
	aH = c
	cE = cD
cc:
	hb = m.G1
	if hb == 2 {
		goto cd
	}
	aI = cD
ce:
	hi = m.G1
	if hi == 0 {
		goto cf
	}
	E = cE
cg:
	hk = m.G1
	cF = 0
	if base.B2i32(hk == cF)|base.B2i32(aI == cF) != 0 {
		goto ch
	}
	bA = aG
ci:
	hn = m.G1
	if hn == 0 {
		goto cj
	}
	aJ = aF
	aK = bA
ck:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(aI == 1) != 0 {
		goto cl
	}
	bB = aJ
cm:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aI == 2) != 0 {
		goto cn
	}
co:
	hv = m.G1
	if hv == 0 {
		goto cp
	}
cq:
	hF = m.G1
	if hF == 1 {
		g = o
		h = aD
		i = D
		j = 11
		goto a
	}
	goto aD
cb:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 16
	g6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = g7
	aG = ha
	aH = g8
	cE = g9
	goto cc
h:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bE
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = E
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	goto cq
cd:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	aI = hh
	goto ce
cf:
	hj = m.G0
	bz = hj - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aH
	E = bz
	goto cg
ch:
	m.StepsLeft = b - 1
	hl = Fn7448(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bC = aF
		bD = aG
		bE = 0
		goto h
	}
	bA = hl
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bA
	m.StepsLeft = b - 1
	ho = Fn4010(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ho
	hp = *(*int32)(unsafe.Add(a, _consts[90]))
	aJ = E + 8
	aK = hp
	goto ck
cl:
	m.StepsLeft = b - 1
	hr = Fn6087(m, 2, aJ, aK)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hs = m.G1
	if hs == cG {
		bC = aJ
		bD = aK
		bE = cG
		goto h
	}
	bB = hr
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn4122(m, bB)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		bC = bB
		bD = aK
		bE = 2
		goto h
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c3, c4, c5, c6, c7, d, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, i, g, j, G, h, bF, bG, az, u, l, n, o, dk int32
	var dl, dm, dn, do, dp, dq, A, dr, ds, bH, dt, c, p, du, aA, dv int32
	var bI, dw, aX, bJ, aY, aB, dx, bK, aC, dy, dz, dA, dB, dC, af, dD int32
	var dE, dF, dG, dH, H, aD, bL, bM, bN, dI, dJ, dK, dL, dM, dN, dO int32
	var aZ, dP, dQ, B, bO, ag, aE, aF, dR, bP, dS, dT, ah, dU, a0, dV int32
	var a1, aG, dW, dX, bQ, aH, bR, dY, a2, dZ, d0, a3, d1, bS, bT, bU int32
	var d2, bV, bW, bX, d3, d4, d5, d6, d7, d8, ai, d9, ea, eb, bY, ec int32
	var a4, ed, a5, bZ, aI, C, ee, aJ, ef, aK, eg, aL, b0, a6, eh, b1 int32
	var ei, ej, ek, el, em, a7, en, eo, e, b2, ep, eq, er, es, et, eu int32
	var ev, I, ew, a8, ex, ey, b3, b4, a9, ez, b5, eA, eB, b6, eC, eD int32
	var J, eE, eF, b7, eG, eH, eI, eJ, eK, eL, eM, eN, eO, b8, eP, eQ int32
	var b9, eR, aj, ak, eS, eT, eU, eV, eW, eX, ba, eY, eZ, e0, ca, e1 int32
	var e2, cb, cc, aM, aN, e3, e4, e5, e6, cd, ce, bb, e7, cf, e8, aO int32
	var v, e9, cg, w, q, D, x, y, z, bc, fa, fb, fc, ch, fd, ci int32
	var cj, fe, ck, ff, bd, be, fg, bf, fh, fi, fj, fk, fl, K, fm, fn int32
	var fo, fp, fq, fr, bg, bh, bi, aP, cl, cm, fs, ft, fu, fv, fw, fx int32
	var fy, cn, fz, fA, bj, co, bk, bl, fB, cp, fC, fD, cq, fE, fF, fG int32
	var fH, fI, fJ, fK, L, fL, fM, fN, cr, fO, aQ, fP, cs, fQ, fR, fS int32
	var ct, cu, cv, fT, bm, cw, fU, aR, cx, cy, cz, bn, aS, bo, bp, bq int32
	var br, bs, fV, fW, bt, bu, cA, fX, bv, cB, fY, fZ, cC, cD, cE, cF int32
	var cG, cH, cI, al, am, an, ao, N, ap, aq, ar, as, f0, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, f1, f2, bw, f3, f4, f5, O, P, Q, R int32
	var S, T, U, V, W, X, f6, f7, f8, f9, ga, gb, f, gc, gd, ge int32
	var cS, gf, gg, Y, r, aT, cT, cU, cV, E, gh, bx, aU, cW, cX, cY int64
	var s, by, Z, gi, at, aV, bz, bA, au, av, cZ, c0, aa, ab int64
	var gj, k, gk, F, gl, gm, bB, bC, gn, bD, bE, c1, gp, aw, ac, ax float64
	var aW, ad, ay, c2, ae float64
	t = 0
	cS = 0
	c3 = m.G1
	if c3 == 2 {
		goto l
	}
	i = l0
	g = l1
	j = l2
	G = l3
	h = l4
	bF = t
	bG = t
	az = t
	u = t
	l = t
	n = t
	o = t
	Y = cS
	r = cS
	k = float64(0)
m:
	dk = m.G1
	if dk == 2 {
		goto n
	}
	A = t
o:
	dr = m.G1
	if dr == 0 {
		goto p
	}
	c = bF
	p = bG
q:
	du = m.G1
	if du == 0 {
		goto r
	}
	aY = G
	aB = az
s:
	dx = m.G1
	bK = 0
	if base.B2i32(dx == bK)|base.B2i32(A == bK) != 0 {
		goto t
	}
	a4 = aY
u:
	ed = m.G1
	if ed == 0 {
		goto v
	}
	bZ = a4
w:
	aI = bZ
	C = aB
f:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	aJ = aI
	aT = Y
y:
	ef = m.G1
	if ef == 0 {
		goto z
	}
	aK = aJ
A:
	eg = m.G1
	if eg|aK == 0 {
		goto B
	}
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(A == 1) != 0 {
		goto C
	}
	ax = k
D:
	e2 = m.G1
	if e2 != 0 {
		goto E
	}
	if base.F64_le(ax, float64(0)) != 0 {
		goto F
	}
	cT = base.I64_trunc_sat_f64_u(base.F64_mul(ax, float64(1e+09)))
G:
	cb = base.F64_ge(ax, float64(9.223372036854776e+18))
	if cb != 0 {
		goto H
	}
	cU = cT
I:
	cc = cb
	cV = cU
J:
	aM = cc
	aN = p
	aW = ax
	E = cV
g:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(A == 2) != 0 {
		goto K
	}
	bx = r
L:
	e5 = m.G1
	if e5 == 0 {
		goto M
	}
	cd = aM
	cX = E
	cY = bx
N:
	ce = cd
	bb = aN
	s = cX
	by = cY
	ad = aW
O:
	e7 = m.G1
	if e7 == 0 {
		goto P
	}
	aO = ce
	v = u
Q:
	e9 = m.G1
	if e9 == 0 {
		goto R
	}
	w = i
	q = bb
	D = C
	x = l
	y = n
	z = o
S:
	bc = aO
	Z = by
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = m.G1
	if fa == 0 {
		goto U
	}
	be = bc
V:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(A == 3) != 0 {
		goto W
	}
	aQ = be
X:
	fP = m.G1
	cs = 0
	if base.B2i32(fP == cs)&z == cs {
		goto Y
	}
	cv = aQ
	aV = Z
Z:
	fT = m.G1
	if fT == 0 {
		goto aa
	}
	cw = cv
	bz = aV
ab:
	fU = m.G1
	if fU == 0 {
		goto ac
	}
	cy = w
	cz = cw
ad:
	bn = cy
	aS = cz
	bo = q
	bp = D
	bq = x
	br = y
	bs = z
	bA = bz
h:
	fV = m.G1
	if fV == 0 {
		goto ae
	}
	cE = bn
	cF = g
	cG = aS
	cH = bo
	cI = bp
af:
	al = cE
	am = cF
	an = cG
	ao = cH
	N = cI
	ap = v
	aq = bq
	ar = br
	as = bs
	au = s
	av = bA
	ay = ad
d:
	f0 = m.G1
	if f0 == 0 {
		goto ag
	}
	cJ = al
	cK = am
	cL = an
	cM = ao
	cN = N
	cO = ap
	cP = aq
	cQ = ar
	cR = as
	cZ = au
	c0 = av
	c2 = ay
ah:
	f1 = m.G1
	if f1 == 0 {
		goto ai
	}
	bw = cJ
aj:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(A == 5) != 0 {
		goto ak
	}
al:
	f5 = m.G1
	if f5 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 72
	c7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gf = *(*int64)(unsafe.Add(a, uint32(d)+28))
	gg = *(*int64)(unsafe.Add(a, uint32(d)+36))
	de = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gj = *(*float64)(unsafe.Add(a, uint32(d)+48))
	df = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+64))
	di = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = c8
	g = dj
	j = c9
	G = da
	h = db
	bF = dc
	bG = dd
	az = de
	u = df
	l = dg
	n = dh
	o = di
	Y = gf
	r = gg
	k = gj
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = X
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = S
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = W
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 72
	m.StepsLeft = b
	return 0
n:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	A = dq
	goto o
p:
	ds = m.G0
	bH = ds - 48
	m.G0 = bH
	dt = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c = bH
	p = dt
	goto q
r:
	if p != 0 {
		aI = G
		C = az
		goto f
	}
	if G&-3 != 0 {
		cJ = i
		cK = g
		cL = G
		cM = p
		cN = az
		cO = u
		cP = l
		cQ = n
		cR = o
		cZ = Y
		c0 = r
		c2 = k
		goto ah
	}
	aA = 2
	if h == 1 {
		al = i
		am = g
		an = G
		ao = p
		N = aA
		ap = u
		aq = l
		ar = n
		as = o
		au = Y
		av = r
		ay = k
		goto d
	}
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	bI = dv & 32
	if bI == 0 {
		goto an
	}
	bJ = bI
ao:
	aY = bJ
	aB = aA
	goto s
an:
	dw = base.B2i32(h == 0)
	if h == 0 {
		aI = dw
		C = aA
		goto f
	}
	aX = h & 3
	if aX != 0 {
		aI = aX
		C = aA
		goto f
	}
	bJ = aX
	goto ao
t:
	aC = 0
	dy = m.G1
	if dy == 2 {
		goto ap
	}
	H = 1
	aD = h
	bL = aC
	bM = aC
	bN = aC
aq:
	dI = m.G1
	if dI == 2 {
		goto ar
	}
	aZ = aC
as:
	dP = m.G1
	if dP == 0 {
		goto at
	}
	ag = bL
	aE = bM
	aF = bN
au:
	dR = m.G1
	bP = 0
	if base.B2i32(dR == bP)|base.B2i32(aZ == bP) != 0 {
		goto av
	}
	ah = aE
aw:
	dU = m.G1
	if dU != 0 {
		goto ax
	}
	a0 = base.B2i32(ah == 0)
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bR = ah
aA:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aZ == 1) != 0 {
		goto aB
	}
	a3 = H
aC:
	d1 = m.G1
	if d1 != 0 {
		goto aD
	}
	if a3&-3 != 0 {
		goto aE
	}
	bS = 0
aF:
	bT = bS
aG:
	bU = bT
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = m.G1
	if ec == 1 {
		O = i
		P = g
		Q = aY
		R = p
		S = aB
		T = u
		U = l
		V = n
		W = o
		aa = Y
		ab = r
		ae = k
		X = 0
		goto a
	}
	a4 = bY
	goto u
ap:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 20
	dC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	dE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(af)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	H = dD
	aD = dH
	bL = dE
	bM = dF
	bN = dG
	goto aq
j:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bX
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = H
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bW
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	bY = 0
	goto i
ar:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aZ = dO
	goto as
at:
	dQ = m.G0
	B = dQ - 32
	m.G0 = B
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 303130
	ag = B
	aE = bO
	aF = B + 8
	goto au
av:
	m.StepsLeft = b - 1
	dS = Fn8624(m, aE, H, 140, aF)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bV = aE
		bW = aF
		bX = 0
		goto j
	}
	ah = dS
	goto aw
ax:
	a0 = aF
	goto ay
az:
	if a0 != 0 {
		aH = ah
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if a1 == 0 {
		aH = a1
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dW&15 != 1 {
		aH = aG
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if dX != 3406 {
		aH = aG
		goto e
	}
	if H == aD {
		goto aJ
	}
	bQ = 0
aK:
	bU = bQ
	goto aH
e:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD
	bR = aH
	goto aA
aJ:
	bQ = 6
	goto aK
aB:
	a2 = 1
	m.StepsLeft = b - 1
	dZ = Fn8625(m, H, 140, a2, ag)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == a2 {
		bV = bR
		bW = a0
		bX = a2
		goto j
	}
	a3 = dZ
	goto aC
aD:
	bT = a3
	goto aG
aE:
	bS = 6
	goto aF
aI:
	m.G0 = ag + 32
	bY = bU
	goto i
v:
	a5 = a4 & -3
	if a5 != 0 {
		al = i
		am = g
		an = a5
		ao = p
		N = aB
		ap = u
		aq = l
		ar = n
		as = o
		au = Y
		av = r
		ay = k
		goto d
	}
	bZ = a5
	goto w
x:
	aJ = base.B2i32(h == 2)
	aT = 0
	goto y
z:
	if aJ != 0 {
		ce = aJ
		bb = p
		s = aT
		by = r
		ad = k
		goto O
	}
	aK = base.B2i32(h&1 == 0)
	goto A
B:
	aL = h >> 1
	b0 = 0
	a6 = base.B2i32(b0 < aL)
	if a6 == b0 {
		aM = aL
		aN = a6
		aW = k
		E = 0
		goto g
	}
	aM = aL
	aN = a6
	aW = k
	E = base.I64_extend_i32_u(aL) * 1000000000
	goto g
C:
	b1 = 0
	ei = m.G1
	if ei == 2 {
		goto aL
	}
	e = h
	b2 = b1
	F = float64(0)
aM:
	ep = m.G1
	if ep == 2 {
		goto aN
	}
	I = b1
aO:
	ew = m.G1
	if ew != 0 {
		goto aP
	}
	a8 = base.B2i32(e == 0)
aQ:
	ex = m.G1
	if ex == 0 {
		goto aR
	}
	a9 = a8
aS:
	ez = m.G1
	b5 = 0
	if base.B2i32(ez == b5)|base.B2i32(I == b5) != 0 {
		goto aT
	}
aU:
	eB = m.G1
	if eB == 0 {
		goto aV
	}
	b6 = a9
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	J = b6
aY:
	eE = m.G1
	if eE == 0 {
		goto aZ
	}
a0:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(I == 1) != 0 {
		goto a1
	}
	bB = F
a2:
	eH = m.G1
	if eH == 0 {
		goto a3
	}
	bC = bB
a4:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(I == 2) != 0 {
		goto a5
	}
	bD = bC
a6:
	eK = m.G1
	if eK == 0 {
		goto a7
	}
	bE = bD
a8:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(I == 3) != 0 {
		goto a9
	}
ba:
	eN = m.G1
	if eN == 0 {
		goto bb
	}
	c1 = bE
bc:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(I == 4) != 0 {
		goto bd
	}
	b9 = e
be:
	eR = m.G1
	if eR == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ca = 1
	e1 = m.G1
	if e1 == ca {
		O = i
		P = g
		Q = aK
		R = p
		S = C
		T = u
		U = l
		V = n
		W = o
		aa = aT
		ab = r
		ae = k
		X = ca
		goto a
	}
	ax = ac
	goto D
aL:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(a7)))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gk = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	e = en
	b2 = eo
	F = gk
	goto aM
c:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ak
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = e
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aj
	*(*float64)(unsafe.Add(a, uint32(ba)+8)) = aw
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 16
	ac = float64(0)
	goto b
aN:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	I = ev
	goto aO
aP:
	a8 = b2
	goto aQ
aR:
	if a8 == 0 {
		goto bg
	}
bh:
	b3 = 0
	b4 = base.B2i32(e&1 == b3)
	if b4 == b3 {
		goto bi
	}
	a9 = b4
	goto aS
bg:
	ey = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		b6 = ey
		goto aW
	}
	goto bh
bi:
	ac = base.F64_convert_i32_s(e >> 1)
	goto b
aT:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		aj = a9
		aw = F
		ak = 0
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	J = eD&31 - 4
	goto aY
aZ:
	switch J {
	case 0:
		goto bj
	case 1:
		bE = F
		goto a8
	default:
		c1 = F
		goto bc
	case 6:
	case 11:
		bC = F
		goto a4
	}
	goto a0
bj:
	gl = *(*float64)(unsafe.Add(a, uint32(e+12)))
	ac = gl
	goto b
a1:
	m.StepsLeft = b - 1
	gm = Fn3300(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eG = m.G1
	if eG == b7 {
		aj = J
		aw = F
		ak = b7
		goto c
	}
	bB = gm
	goto a2
a3:
	ac = bB
	goto b
a5:
	m.StepsLeft = b - 1
	gn = Fn6115(m, e)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aj = J
		aw = bC
		ak = 2
		goto c
	}
	bD = gn
	goto a6
a7:
	ac = bD
	goto b
a9:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aj = J
		aw = bE
		ak = 3
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	b8 = 4
	m.StepsLeft = b - 1
	eP = Fn6094(m, e, b8, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		aj = J
		aw = c1
		ak = b8
		goto c
	}
	b9 = eP
	goto be
bf:
	gp = *(*float64)(unsafe.Add(a, uint32(b9+12)))
	ac = gp
	goto b
E:
	cc = aK
	cV = aT
	goto J
F:
	cT = 0
	goto G
H:
	cU = -1
	goto I
K:
	m.StepsLeft = b - 1
	gh = Fn8053(m)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		O = i
		P = g
		Q = aM
		R = aN
		S = C
		T = u
		U = l
		V = n
		W = o
		aa = E
		ab = r
		ae = aW
		X = 2
		goto a
	}
	bx = gh
	goto L
M:
	aU = E + bx
	e6 = base.B2i32(uint64(aU) < uint64(E))
	if uint64(aU) < uint64(E) {
		goto bk
	}
	cW = aU
bl:
	cd = e6
	cX = cW
	cY = aU
	goto N
bk:
	cW = -1
	goto bl
P:
	cf = j + 20
	e8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	aO = e8
	v = cf
	goto Q
R:
	if aO != 0 {
		bn = i
		aS = aO
		bo = bb
		bp = C
		bq = l
		br = n
		bs = o
		bA = by
		goto h
	}
	cg = 2
	w = j + 4
	q = c + 12
	D = cg
	x = i + 28
	y = i + 24
	z = base.B2i32(h == cg)
	goto S
U:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fb&2 != 0 {
		al = w
		am = g
		an = bc
		ao = q
		N = D
		ap = v
		aq = x
		ar = y
		as = z
		au = s
		av = Z
		ay = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	fc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fc
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[93]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cj
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	fe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ck = fe + 32
	ff = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ff + 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ci
	if int32(uint32(fd)>>3)&1 != 0 {
		goto bm
	}
	bd = ch
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	be = bd
	goto V
bm:
	bd = cj
	goto bn
W:
	bf = 0
	fh = m.G1
	if fh == 2 {
		goto bo
	}
	bg = 4409
	bh = c
	bi = 4410
	aP = c
	cl = bf
	cm = bf
bp:
	fs = m.G1
	if fs == 2 {
		goto bq
	}
	cn = bf
br:
	fz = m.G1
	if fz == 0 {
		goto bs
	}
	bk = cl
	bl = cm
bt:
	fB = m.G1
	cp = 0
	if base.B2i32(fB == cp)|base.B2i32(cn == cp) != 0 {
		goto bu
	}
	cq = aP
bv:
	fE = m.G1
	if fE == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fO = m.G1
	if fO == 1 {
		O = w
		P = g
		Q = be
		R = q
		S = D
		T = v
		U = x
		V = y
		W = z
		aa = s
		ab = Z
		ae = ad
		X = 3
		goto a
	}
	aQ = cr
	goto X
bo:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 24
	fl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	fn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bg = fm
	bh = fn
	bi = fo
	aP = fp
	cl = fr
	cm = fq
	goto bp
bx:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bk
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 24
	cr = 0
	goto k
bq:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cn = fy
	goto br
bs:
	fA = m.G0
	bj = fA - 16
	m.G0 = bj
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = co
	bk = co
	bl = bj
	goto bt
bu:
	m.StepsLeft = b - 1
	fC = Fn4149(m, bk, bg, bh, bi, aP)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bx
	}
	cq = fC
	goto bv
bw:
	m.G0 = bl + 16
	cr = cq
	goto k
Y:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(A == 4) != 0 {
		goto by
	}
	at = Z
bz:
	fS = m.G1
	if fS == 0 {
		goto bA
	}
	cu = aQ
bB:
	cv = cu
	aV = at
	goto Z
by:
	m.StepsLeft = b - 1
	gi = Fn8053(m)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		O = w
		P = g
		Q = aQ
		R = q
		S = D
		T = v
		U = x
		V = y
		W = z
		aa = s
		ab = Z
		ae = ad
		X = 4
		goto a
	}
	at = gi
	goto bz
bA:
	ct = base.B2i32(uint64(s) <= uint64(at))
	if uint64(s) <= uint64(at) {
		cw = ct
		bz = at
		goto ab
	}
	cu = ct
	goto bB
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if bm == 0 {
		bc = bm
		Z = aV
		goto T
	}
	bn = w
	aS = bm
	bo = q
	bp = D
	bq = x
	br = y
	bs = z
	bA = aV
	goto h
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cx = base.B2i32(aR == 0)
	if aR == 0 {
		al = cx
		am = g
		an = aR
		ao = q
		N = D
		ap = v
		aq = x
		ar = y
		as = z
		au = s
		av = bz
		ay = ad
		goto d
	}
	cy = cx
	cz = aR
	goto ad
ae:
	fW = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bt = j + 24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	cA = fW + bu<<2
	fX = *(*int32)(unsafe.Add(a, uint32(cA)))
	bv = aS - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto bC
	}
	cC = cA
	cD = 0
bD:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cD
	cE = cC
	cF = bt
	cG = bv
	cH = bu
	cI = fX
	goto af
bC:
	cB = bu + 1
	fY = *(*int32)(unsafe.Add(a, uint32(j+16)))
	fZ = base.I32_rem_s(cB, fY)
	cC = cB
	cD = fZ
	goto bD
ag:
	m.G0 = c + 48
	m.StepsLeft = b
	return N
ai:
	f2 = *(*int32)(unsafe.Add(a, _consts[94]))
	bw = f2
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, bw, 16777655, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		O = bw
		P = cK
		Q = cL
		R = cM
		S = cN
		T = cO
		U = cP
		V = cQ
		W = cR
		aa = cZ
		ab = c0
		ae = c2
		X = 5
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, dn, do, dp, dq, dr, J, ds, dt, du, dv, dw, g, i, bZ, b0 int32
	var Z, dx, dy, dz, dA, dB, dC, dD, h, dE, dF, bj, an, c, dG, b1 int32
	var b2, dH, ao, dI, b3, ap, dJ, dK, dL, dM, dN, K, dO, dP, dQ, dR int32
	var dS, dT, bk, L, aq, b4, ar, as, dU, dV, dW, dX, dY, dZ, d0, aa int32
	var d1, d2, at, au, E, d3, b5, d4, d5, b6, d6, d7, av, d8, b7, d9 int32
	var ea, bl, b8, eb, ec, b9, ca, ed, aw, ax, ay, ee, ef, eg, ab, eh int32
	var bm, ei, ej, az, ek, el, em, aA, en, cb, aB, aC, aD, aE, aF, eo int32
	var ep, eq, er, es, et, N, eu, ev, ew, cc, ex, aG, ey, O, ac, ez int32
	var eA, cd, eB, aH, eC, aI, j, eD, eE, eF, ce, k, bn, eG, eH, cf int32
	var eI, eJ, d, cg, ch, eK, ci, cj, ck, e, bo, eL, bp, eM, eN, eO int32
	var eP, eQ, bq, eR, eS, eT, aJ, P, cl, eU, eV, eW, eX, eY, eZ, e0 int32
	var cm, e1, e2, cn, Q, e3, co, e4, e5, z, e6, cp, cq, e7, e8, br int32
	var cr, aK, bs, ad, bt, cs, ct, e9, bu, fa, cu, bv, fb, fc, fd, fe int32
	var ff, fg, bw, fh, fi, fj, cv, fk, aL, fl, fm, aM, fn, ae, fo, fp int32
	var fq, fr, fs, t, ft, fu, fv, fw, fx, fy, fz, fA, fB, af, bx, by int32
	var bz, bA, bB, cw, bC, bD, fC, fD, fE, fF, fG, fH, fI, bE, fJ, fK int32
	var bF, A, fL, cx, fM, fN, bG, fO, cy, cz, F, cA, bH, bI, bJ, fP int32
	var fQ, bK, bL, bM, aN, bN, bO, fR, fS, cB, fT, cC, fU, cD, cE, cF int32
	var cG, fV, fW, fX, fY, fZ, f0, u, f1, f2, f3, cH, f4, R, f5, cI int32
	var f6, cJ, l, v, f7, ag, ah, f8, aO, S, f9, ga, gb, aP, gc, cK int32
	var cL, cM, aQ, gd, cN, ge, gf, gg, gh, gi, bP, gj, cO, gk, gl, gm int32
	var gn, gp, gq, gr, cP, gs, cQ, gt, aR, gu, cR, cS, gv, gw, w, gx int32
	var cT, cU, cV, gy, cW, gz, gA, gB, gC, gD, gE, gF, bQ, gG, gH, gI int32
	var bR, gJ, bS, gK, cX, cY, gL, cZ, aS, G, T, gM, c0, x, aT, gN int32
	var c1, c2, c3, bT, gO, aU, gP, gQ, gR, gS, gT, U, gU, gV, gW, gX int32
	var gY, gZ, bU, V, aV, c4, aW, aX, g0, g1, g2, g3, g4, g5, g6, ai int32
	var g7, g8, aY, aZ, H, g9, c5, ha, hb, c6, hc, hd, a0, he, c7, hf int32
	var hg, bV, c8, hh, hi, c9, da, hj, a1, a2, a3, hk, hl, hm, aj, hn int32
	var bW, ho, hp, a4, hq, hr, hs, a5, ht, db, a6, a7, a8, a9, ba, hu int32
	var hv, hw, hx, hy, hz, W, hA, hB, hC, dc, hD, dd, B, bb, hE, bc int32
	var hF, hG, hH, hI, de, bd, hJ, bX, hK, hL, be, hM, hN, hO, df, hP int32
	var n, o, p, q, r, hQ, hR, hS, hT, hU, hV, X, hW, hX, hY int32
	var hZ, f, ak, bf, dg, bg, dh, y, di, C, dj, dk, bh, bi, al, h0 int64
	var h1, I, dl, dm, D, bY, Y, s int64
	am = 0
	dn = m.G1
	if dn == 2 {
		goto t
	}
	g = l0
	i = l1
	bZ = am
	b0 = am
	Z = am
	f = 0
u:
	dx = m.G1
	if dx == 2 {
		goto v
	}
	h = am
w:
	dE = m.G1
	if dE == 0 {
		goto x
	}
	an = bZ
	c = b0
y:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	ao = an
A:
	dI = m.G1
	b3 = 0
	if base.B2i32(dI == b3)|base.B2i32(h == b3) != 0 {
		goto B
	}
	aG = g
C:
	ey = m.G1
	if ey == 0 {
		goto D
	}
	O = aG
	ac = ao
f:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aH = O
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
	aI = ac
	j = Z
H:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	eF = m.G1
	if eF == 0 {
		goto K
	}
	k = aH
	bn = aI
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	e = k
	bo = bn
N:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	aL = bo
P:
	fl = m.G1
	if fl == 0 {
		goto Q
	}
	aM = aL
	ak = f
R:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	R = aM
T:
	f5 = m.G1
	if f5 == 0 {
		goto U
	}
	l = e
	v = R
	y = ak
b:
	f7 = m.G1
	if f7 != 0 {
		goto V
	}
	di = base.I64_extend_i32_u(l)
W:
	ag = l
	ah = v
	C = di
c:
	f8 = m.G1
	if f8 == 0 {
		goto X
	}
	aO = ag
	S = ah
Y:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
aa:
	gb = m.G1
	if gb == 0 {
		goto ab
	}
	aP = aO
	bh = C
ac:
	gc = m.G1
	if gc == 0 {
		goto ad
	}
	aQ = aP
	al = bh
ae:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
	bS = S
ag:
	gK = m.G1
	if gK == 0 {
		aS = aQ
		G = bS
		T = j
		Y = al
		goto g
	}
	cX = aQ
	cY = bS
	bY = al
ah:
	gL = m.G1
	if gL != 0 {
		goto ai
	}
	cZ = base.I32_wrap_i64(bY)
aj:
	aS = cX
	G = cZ
	T = j
	Y = bY
g:
	gM = m.G1
	if gM == 0 {
		goto ak
	}
	x = aS
	aT = i
al:
	gN = m.G1
	if gN == 0 {
		goto am
	}
	bT = aT
an:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	dd = x
ap:
	B = dd
	bb = bT
h:
	hE = m.G1
	if hE != 0 {
		goto aq
	}
	bc = base.B2i32(B&1 == 0)
ar:
	hF = m.G1
	if bc|hF != 0 {
		goto as
	}
	bd = B >> 1
at:
	hJ = m.G1
	if hJ != 0 {
		goto au
	}
	bX = base.B2i32(uint32(bd) < 64)
av:
	hK = m.G1
	if hK == 0 {
		goto aw
	}
	be = bd
ax:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(h == 9) != 0 {
		goto ay
	}
az:
	hO = m.G1
	if hO == 0 {
		goto aA
	}
	df = be
aB:
	hP = m.G1
	if hP == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 28
	dr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	du = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hZ = *(*int64)(unsafe.Add(a, uint32(J)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = ds
	i = dw
	bZ = dt
	b0 = du
	Z = dv
	f = hZ
	goto u
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = r
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = q
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 28
	m.StepsLeft = b
	return 0
v:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	h = dD
	goto w
x:
	dF = m.G0
	bj = dF - 48
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+28)) = g
	an = base.B2i32(g == 0)
	c = bj
	goto y
z:
	if an != 0 {
		O = g
		ac = an
		goto f
	}
	b1 = g & 3
	if b1 != 0 {
		O = g
		ac = b1
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	dH = base.B2i32(b2&31 != 5)
	if b2&31 != 5 {
		O = g
		ac = dH
		goto f
	}
	ao = 1
	goto A
B:
	ap = 0
	dJ = m.G1
	if dJ == 2 {
		goto aD
	}
	bk = g
	L = 10
	aq = 1
	b4 = ap
	ar = ap
	as = ap
aE:
	dU = m.G1
	if dU == 2 {
		goto aF
	}
	aa = ap
aG:
	d1 = m.G1
	if d1 == 0 {
		goto aH
	}
	au = bk
	E = b4
aI:
	d3 = m.G1
	b5 = 0
	if base.B2i32(d3 == b5)|base.B2i32(aa == b5) != 0 {
		goto aJ
	}
	b6 = au
aK:
	d6 = m.G1
	if d6 == 0 {
		goto aL
	}
	av = b6
aM:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aa == 1) != 0 {
		goto aN
	}
aO:
	ea = m.G1
	if ea == 0 {
		goto aP
	}
	aw = av
	ax = ar
	ay = as
aQ:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aa == 2) != 0 {
		goto aR
	}
	ab = aw
aS:
	eh = m.G1
	if eh != 0 {
		goto aT
	}
	bm = base.B2i32(aq == 0)
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
	az = ab
aW:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aa == 3) != 0 {
		goto aX
	}
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	aA = az
k:
	en = m.G1
	if en == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ex = m.G1
	if ex == 1 {
		n = g
		o = i
		p = ao
		q = Z
		s = f
		r = 0
		goto a
	}
	aG = cc
	goto C
aD:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 24
	dN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	dP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bk = dO
	L = dT
	aq = dP
	b4 = dQ
	ar = dR
	as = dS
	goto aE
d:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = aF
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aE
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 24
	cc = 0
	goto l
aF:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aa = d0
	goto aG
aH:
	d2 = m.G0
	at = d2 - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bk
	au = at + 12
	E = at
	goto aI
aJ:
	m.StepsLeft = b - 1
	d4 = Fn7606(m, au)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aB = au
		aC = L
		aD = ar
		aE = as
		aF = 0
		goto d
	}
	b6 = d4
	goto aK
aL:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	av = d7
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn7610(m, av)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	d9 = m.G1
	if d9 == b7 {
		aB = av
		aC = L
		aD = ar
		aE = as
		aF = b7
		goto d
	}
	goto aO
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b8 = bl + 16
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if eb&32 != 0 {
		goto a1
	}
	b9 = b8
a2:
	if aq != 0 {
		goto a3
	}
	ca = E + 8
a4:
	ed = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	aw = ed
	ax = b9
	ay = ca
	goto aQ
a1:
	ec = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = ec
	goto a2
a3:
	ca = 0
	goto a4
aR:
	m.StepsLeft = b - 1
	ef = Fn3281(m, ax, aw, ay, 0, L, 7)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		aB = aw
		aC = L
		aD = ax
		aE = ay
		aF = 2
		goto d
	}
	ab = ef
	goto aS
aT:
	bm = L
	goto aU
aV:
	if bm != 0 {
		aA = ab
		goto k
	}
	if ab != 2 {
		aA = ab
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(E)+12))
	az = ej
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3286(m, az)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aB = az
		aC = bm
		aD = ax
		aE = ay
		aF = 3
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = E + 16
	if aA == 2 {
		goto a5
	}
	cb = aA
a6:
	cc = cb
	goto l
a5:
	cb = 1
	goto a6
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	aS = aG
	G = ao
	T = Z
	Y = f
	goto g
E:
	m.StepsLeft = b - 1
	eA = Fn8226(m, O)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eB = m.G1
	if eB == cd {
		n = O
		o = i
		p = ac
		q = Z
		s = f
		r = cd
		goto a
	}
	aH = eA
	goto F
G:
	aI = c + 28
	j = c + 24
	goto H
I:
	m.StepsLeft = b - 1
	Fn8300(m, aH, 3, aI, j)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		n = aH
		o = i
		p = aI
		q = j
		s = f
		r = 2
		goto a
	}
	goto J
K:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = ce
	bn = base.B2i32(ce == 0)
	goto L
M:
	if bn != 0 {
		d = k
		goto i
	}
	if k&3 != 0 {
		d = k
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if eH&31 != 15 {
		d = k
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k+16)))
	eI = base.B2i32(cf != 3)
	if cf != 3 {
		l = k
		v = eI
		y = f
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = eJ
i:
	cg = 0
	ch = base.B2i32(d&1 == cg)
	if ch == cg {
		goto a7
	}
	eK = base.B2i32(d == 0)
	if d == 0 {
		l = d
		v = eK
		y = f
		goto b
	}
	ci = d & 2
	if ci != 0 {
		l = d
		v = ci
		y = f
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = base.B2i32(cj&31 != 10)
	if cj&31 != 10 {
		l = d
		v = ck
		y = f
		goto b
	}
	e = d
	bo = ck
	goto N
a7:
	ag = d
	ah = ch
	C = base.I64_extend_i32_s(d)
	goto c
O:
	bp = 0
	eM = m.G1
	if eM == 2 {
		goto a8
	}
	aJ = e
	P = bp
	cl = bp
a9:
	eU = m.G1
	if eU == 2 {
		goto ba
	}
	cm = bp
bb:
	e1 = m.G1
	if e1 == 0 {
		goto bc
	}
	Q = cl
bd:
	e3 = m.G1
	co = 0
	if base.B2i32(e3 == co)|base.B2i32(cm == co) != 0 {
		goto be
	}
	z = aJ
bf:
	e6 = m.G1
	if e6 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fk = m.G1
	if fk == 1 {
		n = e
		o = i
		p = bo
		q = j
		s = f
		r = 3
		goto a
	}
	aL = cv
	goto P
a8:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bq)))
	eS = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aJ = eR
	P = eT
	cl = eS
	goto a9
bh:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = Q
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	cv = 0
	goto m
ba:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cm = e0
	goto bb
bc:
	e2 = m.G0
	cn = e2 - 16
	m.G0 = cn
	Q = cn
	goto bd
be:
	m.StepsLeft = b - 1
	e4 = Fn6098(m, aJ)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bh
	}
	z = e4
	goto bf
bg:
	if z&1 != 0 {
		goto bi
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if cq&16384 == 0 {
		goto bj
	}
	br = z + 12
	cr = int32(uint32(cq)>>15) & 511
bk:
	aK = br
	bs = cr<<2 + br
bl:
	ad = bs
	bt = aK - bs
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(aK) {
		goto bn
	}
	cs = 4
	ct = ad - cs
	e9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if e9 == 0 {
		ad = ct
		bt = bt + cs
		goto bm
	}
bn:
	if ad == aK {
		goto bo
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	cu = base.I32_clz(fa)
	if P != 0 {
		goto bp
	}
bq:
	bv = 0 - (bt + int32(uint32(cu)>>3))
n:
	m.G0 = Q + 16
	cv = bv
	goto m
bi:
	cp = z >> 31
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z>>1 ^ cp - cp
	aK = Q + 12
	bs = Q + 16
	goto bl
bj:
	e7 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	e8 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	br = e7
	cr = e8
	goto bk
bo:
	bu = 0
	if P == bu {
		bv = bu
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	bv = bu
	goto n
bp:
	*(*int32)(unsafe.Add(a, uint32(P))) = cu & 7
	goto bq
Q:
	fm = base.B2i32(8 < uint32(aL))
	if 8 < uint32(aL) {
		l = e
		v = fm
		y = f
		goto b
	}
	aM = c + 40
	ak = 1
	goto R
S:
	ae = 0
	fo = m.G1
	if fo == 2 {
		goto br
	}
	af = e
	bx = aM
	by = 1
	bz = 8
	bA = ae
	bB = 64
	cw = ae
	bC = ae
	bD = ae
bs:
	fC = m.G1
	if fC == 2 {
		goto bt
	}
	bE = ae
bu:
	fJ = m.G1
	if fJ == 0 {
		goto bv
	}
	A = cw
bw:
	fL = m.G1
	cx = 0
	if base.B2i32(fL == cx)|base.B2i32(bE == cx) != 0 {
		goto bx
	}
	bG = af
by:
	fO = m.G1
	if fO == 0 {
		goto bz
	}
	aN = bG
	bN = bC
	bO = bD
bA:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bE == 1) != 0 {
		goto bB
	}
	cC = aN
bC:
	fU = m.G1
	if fU == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f4 = m.G1
	if f4 == 1 {
		n = e
		o = i
		p = aM
		q = j
		s = ak
		r = 4
		goto a
	}
	R = cH
	goto T
br:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 36
	fs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(t)))
	fu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(t)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(t)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af = ft
	bx = fB
	by = fu
	bz = fv
	bA = fw
	bB = fx
	cw = fy
	bC = fz
	bD = fA
	goto bs
p:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cG
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = cE
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = cF
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 36
	cH = 0
	goto o
bt:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bE = fI
	goto bu
bv:
	fK = m.G0
	bF = fK - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = af
	A = bF
	goto bw
bx:
	m.StepsLeft = b - 1
	fM = Fn6098(m, af)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cD = af
		cE = bC
		cF = bD
		cG = 0
		goto p
	}
	bG = fM
	goto by
bz:
	cy = A + 12
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cy))) = bG
	cz = 1
	F = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if F&cz != 0 {
		goto bE
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if bI&8192 != 0 {
		goto bF
	}
	bJ = -1
bG:
	if bI&16384 == 0 {
		goto bH
	}
	bK = int32(uint32(bI)>>15) & 511
	bL = bJ
	bM = F + 12
q:
	aN = bM
	bN = bK
	bO = bL
	goto bA
bE:
	cA = 1
	bH = F >> 31
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = F>>(uint(cA)%32) ^ bH - bH
	bK = cz
	bL = bH | cA
	bM = A + 8
	goto q
bF:
	bJ = 1
	goto bG
bH:
	fP = *(*int32)(unsafe.Add(a, uint32(F+12)))
	fQ = *(*int32)(unsafe.Add(a, uint32(F+16)))
	bK = fP
	bL = bJ
	bM = fQ
	goto q
bB:
	m.StepsLeft = b - 1
	fS = Fn3272(m, bO, aN, bN, bx, by, bz, bA, bB)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fT = m.G1
	if fT == cB {
		cD = aN
		cE = bN
		cF = bO
		cG = cB
		goto p
	}
	cC = fS
	goto bC
bD:
	m.G0 = A + 16
	cH = cC
	goto o
U:
	switch R + 1 {
	case 0:
		goto bI
	case 1:
		ag = e
		ah = R
		C = ak
		goto c
	default:
	}
	f6 = base.B2i32(R != 1)
	if R != 1 {
		l = e
		v = f6
		y = ak
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	cJ = base.B2i32(4611686018427387903 < uint64(bg))
	if 4611686018427387903 < uint64(bg) {
		l = e
		v = cJ
		y = bg
		goto b
	}
	dh = 1
	ag = e
	ah = cJ
	C = bg<<(uint(dh)%64) | dh
	goto c
bI:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	cI = base.B2i32(4611686018427387904 < uint64(bf))
	if 4611686018427387904 < uint64(bf) {
		l = e
		v = cI
		y = bf
		goto b
	}
	dg = 1
	ag = e
	ah = cI
	C = dg - bf<<(uint(dg)%64)
	goto c
V:
	di = y
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	dj = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c))) = dj
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dj
	aO = c + 16
	S = c + 8
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8211(m, aO, S, c)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		n = aO
		o = i
		p = S
		q = j
		s = C
		r = 5
		goto a
	}
	goto aa
ab:
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aP = base.B2i32(dk&1 == 0)
	bh = dk
	goto ac
ad:
	if aP != 0 {
		cX = aP
		cY = S
		bY = bh
		goto ah
	}
	bi = bh >> 1
	cK = base.B2i32(2147483647 < uint64(bi+1073741824))
	if cK != 0 {
		aQ = cK
		al = bi
		goto ae
	}
	cL = 1
	cM = base.I32_wrap_i64(bi) << (uint(cL) % 32)
	aS = cM
	G = cM | cL
	T = j
	Y = bi
	goto g
af:
	cN = 0
	ge = m.G1
	if ge == 2 {
		goto bJ
	}
	I = al
	cO = cN
	dl = 0
bK:
	gk = m.G1
	if gk == 2 {
		goto bL
	}
	cP = cN
bM:
	gs = m.G1
	if gs == 0 {
		goto bN
	}
	aR = cO
	D = dl
bO:
	gu = m.G1
	cR = 0
	if base.B2i32(gu == cR)|base.B2i32(cP == cR) != 0 {
		goto bP
	}
	w = aR
bQ:
	gx = m.G1
	if gx == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gJ = m.G1
	if gJ == 1 {
		n = aQ
		o = i
		p = S
		q = j
		s = al
		r = 6
		goto a
	}
	bS = bR
	goto ag
bJ:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 20
	gi = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(gi)))
	h0 = *(*int64)(unsafe.Add(a, uint32(bP)))
	h1 = *(*int64)(unsafe.Add(a, uint32(bP)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	I = h0
	cO = gj
	dl = h1
	goto bK
bS:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = I
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(bQ)+12)) = D
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	bR = 0
	goto j
bL:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cP = gr
	goto bM
bN:
	if !(uint64(I+1073741824) <= 2147483647) {
		dm = I >> 63
		gt = *(*int32)(unsafe.Add(a, _consts[9]))
		aR = gt
		D = dm ^ I - dm
		goto bO
	}
	cQ = 1
	bR = base.I32_wrap_i64(I)<<(uint(cQ)%32) | cQ
	goto j
bP:
	cS = 1
	m.StepsLeft = b - 1
	gv = Fn3252(m, aR, 2, cS)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == cS {
		goto bS
	}
	w = gv
	goto bQ
bR:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if cT&16384 != 0 {
		goto bT
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int64)(unsafe.Add(a, uint32(gy))) = D
	if 4294967296 <= uint64(D) {
		goto bU
	}
	cW = base.B2i32(base.I32_wrap_i64(D) != 0)
bV:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = cW
bW:
	if I < 0 {
		goto bX
	}
bY:
	bR = w
	goto j
bT:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = D
	if base.I32_wrap_i64(D) != 0 {
		goto bZ
	}
	cU = 0
b0:
	if 4294967296 <= uint64(D) {
		goto b1
	}
	cV = cU
b2:
	*(*int32)(unsafe.Add(a, uint32(w))) = cT&-16744449 | cV
	goto bW
bZ:
	cU = 32768
	goto b0
b1:
	cV = 65536
	goto b2
bU:
	cW = 2
	goto bV
bX:
	gz = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = gz & -8193
	goto bY
ai:
	cZ = cY
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = c0
	aT = base.B2i32(c0 == 0)
	goto al
am:
	if aT != 0 {
		B = x
		bb = aT
		goto h
	}
	c1 = x & 3
	if c1 != 0 {
		B = x
		bb = c1
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	c3 = base.B2i32(c2&31 != 5)
	if c2&31 != 5 {
		B = x
		bb = c3
		goto h
	}
	bT = c3
	goto an
ao:
	aU = 0
	gP = m.G1
	if gP == 2 {
		goto b3
	}
	bU = x
	V = 10
	aV = 1
	c4 = aU
	aW = aU
	aX = aU
b4:
	g0 = m.G1
	if g0 == 2 {
		goto b5
	}
	ai = aU
b6:
	g7 = m.G1
	if g7 == 0 {
		goto b7
	}
	aZ = bU
	H = c4
b8:
	g9 = m.G1
	c5 = 0
	if base.B2i32(g9 == c5)|base.B2i32(ai == c5) != 0 {
		goto b9
	}
	c6 = aZ
ca:
	hc = m.G1
	if hc == 0 {
		goto cb
	}
	a0 = c6
cc:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(ai == 1) != 0 {
		goto cd
	}
ce:
	hg = m.G1
	if hg == 0 {
		goto cf
	}
	a1 = a0
	a2 = aW
	a3 = aX
cg:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(ai == 2) != 0 {
		goto ch
	}
	aj = a1
ci:
	hn = m.G1
	if hn != 0 {
		goto cj
	}
	bW = base.B2i32(aV == 0)
ck:
	ho = m.G1
	if ho == 0 {
		goto cl
	}
	a4 = aj
cm:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(ai == 3) != 0 {
		goto cn
	}
co:
	hs = m.G1
	if hs == 0 {
		goto cp
	}
	a5 = a4
r:
	ht = m.G1
	if ht == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hD = m.G1
	if hD == 1 {
		n = x
		o = bT
		p = G
		q = T
		s = Y
		r = 7
		goto a
	}
	dd = dc
	goto ap
b3:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 24
	gT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(U)))
	gV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(U)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bU = gU
	V = gZ
	aV = gV
	c4 = gW
	aW = gX
	aX = gY
	goto b4
e:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = ba
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(W))) = a6
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = a9
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 24
	dc = 0
	goto s
b5:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	ai = g6
	goto b6
b7:
	g8 = m.G0
	aY = g8 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bU
	aZ = aY + 12
	H = aY
	goto b8
b9:
	m.StepsLeft = b - 1
	ha = Fn7606(m, aZ)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		a6 = aZ
		a7 = V
		a8 = aW
		a9 = aX
		ba = 0
		goto e
	}
	c6 = ha
	goto ca
cb:
	hd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a0 = hd
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn7610(m, a0)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hf = m.G1
	if hf == c7 {
		a6 = a0
		a7 = V
		a8 = aW
		a9 = aX
		ba = c7
		goto e
	}
	goto ce
cf:
	bV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c8 = bV + 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+1)))
	if hh&32 != 0 {
		goto cr
	}
	c9 = c8
cs:
	if aV != 0 {
		goto ct
	}
	da = H + 8
cu:
	hj = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	a1 = hj
	a2 = c9
	a3 = da
	goto cg
cr:
	hi = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = hi
	goto cs
ct:
	da = 0
	goto cu
ch:
	m.StepsLeft = b - 1
	hl = Fn3281(m, a2, a1, a3, 0, V, 7)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		a6 = a1
		a7 = V
		a8 = a2
		a9 = a3
		ba = 2
		goto e
	}
	aj = hl
	goto ci
cj:
	bW = V
	goto ck
cl:
	if bW != 0 {
		a5 = aj
		goto r
	}
	if aj != 2 {
		a5 = aj
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a4 = hp
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn3286(m, a4)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		a6 = a4
		a7 = bW
		a8 = a2
		a9 = a3
		ba = 3
		goto e
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.G0 = H + 16
	if a5 == 2 {
		goto cv
	}
	db = a5
cw:
	dc = db
	goto s
cv:
	db = 1
	goto cw
aq:
	bc = bb
	goto ar
as:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 8) != 0 {
		goto cx
	}
	de = B
cy:
	bd = de
	goto at
cx:
	m.StepsLeft = b - 1
	hH = Fn5901(m, B)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		n = B
		o = bc
		p = G
		q = T
		s = Y
		r = 8
		goto a
	}
	de = hH
	goto cy
au:
	bX = bc
	goto av
aw:
	if bX != 0 {
		df = bd
		goto aB
	}
	hL = *(*int32)(unsafe.Add(a, _consts[34]))
	be = hL
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3993(m, be, 16884059, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		n = be
		o = bX
		p = G
		q = T
		s = Y
		r = 9
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.G0 = c + 48
	m.StepsLeft = b
	return df
}
func Fn8322(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, y, aZ, a0, a1, a2, c, aj, ak, al, a3 int32
	var a4, a5, a6, a7, a8, a9, d, ba, bb, am, an, k, q, o, bc, p int32
	var ao, ap, bd, aq, ar, e, R, be, as, z, bf, at, au, av, A, bg int32
	var aw, ax, bh, bi, S, bj, l, B, bk, C, bl, T, bm, bn, D, bo int32
	var ay, bp, bq, az, U, E, br, bs, aA, f, aB, bt, r, bu, aC, F int32
	var bv, aD, aE, aF, G, bw, bx, by, V, bz, n, s, bA, bB, aG, bC int32
	var bD, H, bE, bF, bG, aH, W, I, bH, aI, aJ, aK, X, bI, aL, t int32
	var J, bJ, aM, bK, bL, bM, aN, aO, bN, aP, Y, Z, bO, bP, K, bQ int32
	var bR, bS, aQ, aa, ab, bT, bU, L, bV, bW, bX, aR, ac, ad, bY, bZ int32
	var N, b0, b1, b2, aS, ae, af, b3, b4, O, b5, b6, b7, aT, ag, ah int32
	var b8, b9, P, ca, cb, cc, u, v, w, cd, ce, ai, cf, cg, ch, g int32
	var h, i, j, ci, cj, ck, cl, cm, cn, Q, co, cp, cq int32
	x = 0
	aU = m.G1
	if aU == 2 {
		goto e
	}
	c = l0
	aj = x
	ak = x
	al = x
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	d = x
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	k = aj
	q = ak
	o = al
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	e = k
	R = q
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	z = R
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	A = z
p:
	bg = m.G1
	aw = 0
	if base.B2i32(bg == aw)|base.B2i32(d == aw) != 0 {
		goto q
	}
	S = e
r:
	bj = m.G1
	if bj == 0 {
		U = A
		E = S >> 1
		goto s
	}
	l = S
	B = A
c:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	C = B
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	D = C
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	az = l
y:
	U = D
	E = az
s:
	br = m.G1
	if br == 0 {
		goto z
	}
	aA = E
A:
	f = aA
	aB = U
B:
	bt = m.G1
	if bt != 0 {
		goto C
	}
	r = base.B2i32(f&1 == 0)
D:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	F = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	G = F
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	V = f
J:
	bz = m.G1
	if bz == 0 {
		W = G
		I = V >> 1
		goto K
	}
	n = V
	s = G
d:
	bA = m.G1
	if bA == 0 {
		goto L
	}
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	H = s
O:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
	aH = n
Q:
	W = H
	I = aH
K:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aJ = I
S:
	aK = aJ
	X = W
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	t = c
	J = aK
V:
	bJ = m.G1
	if t != 0 {
		goto W
	}
	aM = 1
X:
	if aM != 0 {
		goto Y
	}
	aO = t
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	aP = aO
	Y = J
	Z = X
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	K = aP
ad:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	aQ = K
	aa = Y
	ab = Z
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	L = aQ
aj:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	aR = L
	ac = aa
	ad = ab
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	N = aR
ap:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 9) != 0 {
		goto aq
	}
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	aS = N
	ae = ac
	af = ad
at:
	b3 = m.G1
	if b3 == 0 {
		goto au
	}
	O = aS
av:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 10) != 0 {
		goto aw
	}
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
	aT = O
	ag = ae
	ah = af
az:
	b8 = m.G1
	if b8 == 0 {
		goto aA
	}
	P = aT
aB:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
aD:
	cc = m.G1
	if cc == 0 {
		goto aE
	}
	u = P
	v = ag
	w = ah
b:
	cd = m.G1
	if cd == 0 {
		goto aF
	}
	ai = u
aG:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 12) != 0 {
		goto aH
	}
aI:
	ch = m.G1
	if ch == 0 {
		goto aJ
	}
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aZ
	aj = a2
	ak = a0
	al = a1
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = j
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = o
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d = a9
	goto h
i:
	bb = m.G0
	am = bb - 32
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = an
	q = base.B2i32(uint32(int32(uint32(an)>>9)&15-13) <= 4294967283)
	o = am
	goto j
k:
	if q != 0 {
		aP = c
		Y = k
		Z = q
		goto ab
	}
	if k&253952 == 0 {
		aQ = c
		aa = k
		ab = q
		goto ah
	}
	p = int32(uint32(k)>>18) & 31
	if 25 <= uint32(p) {
		aR = c
		ac = k
		ad = p
		goto an
	}
	ao = base.B2i32(p == 24)
	if p == 24 {
		goto aK
	}
	ap = 59
aL:
	if uint32(ap) < uint32(int32(uint32(k)>>23)&63) {
		aS = c
		ae = ao
		af = p
		goto at
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if p == 24 {
		goto aM
	}
	aq = 60
aN:
	if uint32(aq) < uint32(bd&63) {
		aT = c
		ag = ao
		ah = p
		goto az
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = ar
	R = base.B2i32(ar&1 == 0)
	goto l
aK:
	ap = 0
	goto aL
aM:
	aq = 0
	goto aN
m:
	if R != 0 {
		z = base.B2i32(e == 0)
		goto n
	}
	as = base.B2i32(0 < e)
	if 0 < e {
		f = e
		aB = as
		goto B
	}
	u = c
	v = e
	w = as
	goto b
o:
	if z != 0 {
		l = e
		B = z
		goto c
	}
	at = e & 2
	if at != 0 {
		l = e
		B = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = base.B2i32(au&31 != 10)
	if au&31 != 10 {
		l = e
		B = av
		goto c
	}
	A = av
	goto p
q:
	ax = 1
	m.StepsLeft = b - 1
	bh = Fn3303(m, e, ax)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == ax {
		g = c
		h = e
		i = A
		j = 0
		goto a
	}
	S = bh
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	C = o + 16
	goto u
v:
	T = 1
	m.StepsLeft = b - 1
	bm = Fn8625(m, l, 135, T, C)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == T {
		g = c
		h = l
		i = C
		j = T
		goto a
	}
	D = bm
	goto w
x:
	ay = 1
	m.StepsLeft = b - 1
	bp = Fn3263(m, D, l, ay)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ay {
		g = c
		h = l
		i = D
		j = 2
		goto a
	}
	az = bp
	goto y
z:
	if E < 0 {
		u = c
		v = E
		w = U
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = bs
	goto A
C:
	r = aB
	goto D
E:
	if r != 0 {
		F = base.B2i32(f == 0)
		goto F
	}
	aC = base.B2i32(2000000001 <= f)
	if 2000000001 <= f {
		u = c
		v = aC
		w = r
		goto b
	}
	aK = aC
	X = r
	goto T
G:
	if F != 0 {
		n = f
		s = F
		goto d
	}
	aD = f & 2
	if aD != 0 {
		n = f
		s = aD
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		n = f
		s = aF
		goto d
	}
	G = aF
	goto H
I:
	m.StepsLeft = b - 1
	bx = Fn3303(m, f, 2000000001)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = c
		h = f
		i = G
		j = 3
		goto a
	}
	V = bx
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2000000001
	goto M
N:
	aG = 1
	m.StepsLeft = b - 1
	bC = Fn8625(m, n, 135, aG, o)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aG {
		g = c
		h = n
		i = s
		j = 4
		goto a
	}
	H = bC
	goto O
P:
	m.StepsLeft = b - 1
	bF = Fn3263(m, H, n, 2000000001)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = c
		h = n
		i = H
		j = 5
		goto a
	}
	aH = bF
	goto Q
R:
	aI = base.B2i32(0 <= I)
	if 0 <= I {
		u = c
		v = aI
		w = W
		goto b
	}
	aJ = aI
	goto S
U:
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = base.B2i32(aL == 2)
	J = aL
	goto V
W:
	aM = bJ
	goto X
Y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 6) != 0 {
		goto aO
	}
	aN = t
aP:
	aO = aN
	goto Z
aO:
	m.StepsLeft = b - 1
	bL = Fn8219(m, J)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = t
		h = J
		i = X
		j = 6
		goto a
	}
	aN = bL
	goto aP
aa:
	m.G0 = o + 32
	m.StepsLeft = b
	return
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	K = bP
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16884198, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = K
		h = Y
		i = Z
		j = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bU = *(*int32)(unsafe.Add(a, _consts[34]))
	L = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16883965, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = L
		h = aa
		i = ab
		j = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bZ = *(*int32)(unsafe.Add(a, _consts[34]))
	N = bZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16884180, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = ac
		i = ad
		j = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b4 = *(*int32)(unsafe.Add(a, _consts[34]))
	O = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16884215, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = O
		h = ae
		i = af
		j = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	b9 = *(*int32)(unsafe.Add(a, _consts[34]))
	P = b9
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16884278, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = P
		h = ag
		i = ah
		j = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ce = *(*int32)(unsafe.Add(a, _consts[34]))
	ai = ce
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16884038, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = ai
		h = v
		i = w
		j = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, bH, bI, bJ, s, bK, bL, bM, bN, bO, bP, c, i, d int32
	var aB, aC, v, bQ, bR, bS, bT, bU, bV, bW, D, bX, bY, aD, W, e int32
	var bZ, b0, E, b1, aE, b2, X, Y, aF, aG, aH, b3, aI, aJ, b4, Z int32
	var aK, aL, b5, b6, aM, aN, F, aa, b7, aO, b8, b9, g, ca, ab, aP int32
	var cb, ac, ad, G, cc, aQ, H, I, cd, ce, aR, cf, ae, cg, ch, aS int32
	var af, ag, ci, j, J, w, K, aT, cj, aU, aV, x, aW, aX, aY, ck int32
	var aZ, a0, a1, a2, ah, cl, a3, a4, a5, a6, a7, cm, cn, a8, co, k int32
	var cp, cq, L, ai, aj, cr, cs, ct, cu, cv, cw, l, cx, cy, cz, cA int32
	var cB, cC, cD, a9, ba, ak, n, y, al, N, cE, cF, cG, cH, cI, cJ int32
	var cK, O, cL, bb, bc, am, h, cM, bd, cN, cO, o, cP, an, be, cQ int32
	var ao, ap, P, cR, Q, z, cS, cT, bf, cU, R, cV, aq, S, cW, t int32
	var T, A, U, bg, cX, bh, bi, B, bj, bk, bl, cY, bm, bn, bo, bp int32
	var ar, cZ, bq, br, bs, bt, bu, c0, c1, bv, c2, p, c3, bw, bx, by int32
	var c4, c5, bz, C, bA, c6, c7, c8, c9, bB, V, da, as, at, au, av int32
	var db, dc, dd, de, df, dg, q, dh, di, dj, bC, dk, bD, r, dl, aw int32
	var ax, ay, az, dm, dn, do, dp, dq, dr, u, ds, dt, du int32
	var aA, bE int64
	f = 0
	bF = m.G1
	if bF == 2 {
		goto p
	}
	c = l0
	i = l1
	d = l2
	aB = f
	aC = f
	v = f
q:
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	D = f
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	W = aB
	e = aC
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	E = W
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	aa = E
y:
	b7 = m.G1
	aO = 0
	if base.B2i32(b7 == aO)|base.B2i32(D == aO) != 0 {
		goto z
	}
	g = c
A:
	ca = m.G1
	if ca == 0 {
		goto B
	}
	ad = aa
	G = v
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	H = g
	I = ad
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(D == 1) != 0 {
		goto F
	}
	ae = H
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	af = ae
	ag = I
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	L = af
	ai = ag
	aj = G
j:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(D == 2) != 0 {
		goto K
	}
	bD = d
L:
	r = bD
a:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bK
	i = bP
	d = bL
	aB = bM
	aC = bN
	v = bO
	goto q
d:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = az
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ay
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	m.StepsLeft = b
	return 0
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	D = bW
	goto s
t:
	bY = m.G0
	aD = bY - 16
	m.G0 = aD
	W = base.B2i32(c == 0)
	e = aD
	goto u
v:
	if W != 0 {
		r = d
		goto a
	}
	if c&3 != 0 {
		r = d
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	E = base.B2i32(b0&30 != 2)
	goto w
x:
	if E != 0 {
		F = E
		goto e
	}
	aA = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if aA == 0 {
		goto N
	}
	b4 = m.G0
	Z = b4 - 16
	m.G0 = Z
	aK = *(*int32)(unsafe.Add(a, _consts[70]))
	if aK != 0 {
		goto O
	}
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	b5 = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	aM = b6
P:
	bE = *(*int64)(unsafe.Add(a, uint32(aM+8)))
	m.G0 = Z + 16
	aN = base.B2i32(base.B2i32(aA == bE) == 0)
	if base.B2i32(aA == bE) == 0 {
		L = c
		ai = aN
		aj = v
		goto j
	}
	F = aN
e:
	aa = F
	goto y
N:
	aE = *(*int32)(unsafe.Add(a, _consts[70]))
	if aE != 0 {
		F = aE
		goto e
	}
	b2 = m.G0
	X = 16
	Y = b2 - X
	m.G0 = Y
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aG+X)))
	aI = *(*int32)(unsafe.Add(a, uint32(b3+32)))
	m.G0 = Y + X
	aJ = base.B2i32(aI == aH)
	if aI == aH {
		F = aJ
		goto e
	}
	L = c
	ai = aJ
	aj = v
	goto j
O:
	aM = aK
	goto P
z:
	m.StepsLeft = b - 1
	b8 = Fn8478(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aw = c
		ax = aa
		ay = v
		az = 0
		goto d
	}
	g = b8
	goto A
B:
	if g == 0 {
		r = d
		goto a
	}
	if g&3 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&31 != 26 {
		goto f
	}
	if ab&127002 == 53274 {
		goto f
	}
	if ab&131072 != 0 {
		goto Q
	}
	aP = 1610612736
R:
	ac = aP
S:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	ad = ac
	G = base.B2i32(ac&67108864 == 0)
	goto C
f:
	cb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ac = cb
	goto S
Q:
	aP = 1879048193
	goto R
D:
	if G != 0 {
		af = g
		ag = ad
		goto I
	}
	aQ = 12
	H = g + aQ
	I = e + aQ
	goto E
F:
	m.StepsLeft = b - 1
	ce = Fn7464(m, H, i, I)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cf = m.G1
	if cf == aR {
		aw = H
		ax = I
		ay = G
		az = aR
		goto d
	}
	ae = ce
	goto G
H:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != 0 {
		goto T
	}
	aS = d
U:
	r = aS
	goto a
T:
	aS = ch
	goto U
J:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(j)
	if 174 < uint32(i) {
		goto V
	}
	J = i
W:
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	K = w + ag&524287*20
	aT = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aT == 0 {
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if uint32(cj) < 10 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[95]))
	aV = aU + aT<<4 - 16
	if aV == 0 {
		k = j
		goto b
	}
	x = aV
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if J != aW {
		goto Y
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x+4)))
	a6 = w + ck&524287*20
Z:
	a7 = 20
	cm = base.I32_div_s(a6-w, a7)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w+cm&524287*a7+16))))
	a8 = 1
	co = cn - a8
	*(*uint8)(unsafe.Add(a, uint32(e+11))) = uint8(co)
	k = a8
b:
	if k == 0 {
		r = d
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<2+af+12)))
	r = cq
	goto a
V:
	J = int32(uint32(i) >> 4)
	goto W
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if a1 == 524287 {
		k = j
		goto b
	}
	a2 = a1
	ah = K
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if cl == J {
		a6 = ah
		goto Z
	}
	a3 = 524287
	a4 = w + a2&a3*20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	if a5 != a3 {
		a2 = a5
		ah = a4
		goto aa
	}
	k = j
	goto b
ab:
	k = j
	goto b
l:
	a0 = aU + aZ<<4 - 16
	if a0 != 0 {
		x = a0
		goto X
	}
	goto ab
Y:
	if uint32(J) < uint32(aW) {
		goto ac
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if aY != 0 {
		aZ = aY
		goto l
	}
	k = j
	goto b
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if aX == 0 {
		k = j
		goto b
	}
	aZ = aX
	goto l
K:
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	a9 = 0
	ba = f
	ak = f
	n = i
	y = d
	al = f
	N = L
ae:
	cE = m.G1
	if cE == 2 {
		goto af
	}
	O = f
ag:
	cL = m.G1
	if cL == 0 {
		goto ah
	}
	am = a9
	h = ba
ai:
	cM = m.G1
	bd = 0
	if base.B2i32(cM == bd)|base.B2i32(O == bd) != 0 {
		goto aj
	}
	o = am
ak:
	cP = m.G1
	if cP == 0 {
		goto al
	}
	ap = ak
	P = al
am:
	cR = m.G1
	if cR == 0 {
		goto an
	}
	Q = o
	z = ap
ao:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(O == 1) != 0 {
		goto ap
	}
	R = Q
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	aq = R
	S = z
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	bx = aq
	by = S
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	bz = bx
aw:
	C = bz
	bA = by
ax:
	c6 = m.G1
	if base.B2i32(c6 == 0)&base.B2i32(C != 18) != 0 {
		V = C
		goto g
	}
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(O == 2) != 0 {
		goto ay
	}
	bB = C
az:
	V = bB
g:
	da = m.G1
	if da == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dk = m.G1
	if dk == 1 {
		aw = L
		ax = ai
		ay = aj
		az = 2
		goto d
	}
	bD = bC
	goto L
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 28
	cw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a9 = cD
	ba = cz
	ak = cA
	n = cC
	y = cy
	al = cB
	N = cx
	goto ae
h:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = av
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = au
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 28
	bC = 0
	goto m
af:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	O = cK
	goto ag
ah:
	bb = m.G0
	bc = bb - 16
	m.G0 = bc
	am = bb
	h = bc
	goto ai
aj:
	m.StepsLeft = b - 1
	cN = Fn8479(m, N)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		as = am
		at = ak
		au = al
		av = 0
		goto h
	}
	o = cN
	goto ak
al:
	if o&3 != 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an&31 != 26 {
		goto i
	}
	if an&127002 == 53274 {
		goto i
	}
	if an&131072 != 0 {
		goto aB
	}
	be = 1610612736
aC:
	ao = be
aD:
	ap = ao
	P = base.B2i32(ao&67108864 == 0)
	goto am
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ao = cQ
	goto aD
aB:
	be = 1879048193
	goto aC
an:
	if P != 0 {
		aq = o
		S = ap
		goto as
	}
	Q = o + 12
	z = h + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	cT = Fn7464(m, Q, n, z)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cU = m.G1
	if cU == bf {
		as = Q
		at = z
		au = P
		av = bf
		goto h
	}
	R = cT
	goto aq
ar:
	if R != 0 {
		bx = R
		by = z
		goto au
	}
	V = y
	goto g
at:
	t = 0
	if 174 < uint32(n) {
		goto aE
	}
	T = n
aF:
	A = *(*int32)(unsafe.Add(a, _consts[82]))
	U = A + S&524287*20
	bg = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if bg == 0 {
		goto n
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if uint32(cX) < 10 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, _consts[95]))
	bi = bh + bg<<4 - 16
	if bi == 0 {
		p = t
		goto c
	}
	B = bi
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != bj {
		goto aH
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bt = A + cY&524287*20
aI:
	bu = 20
	c0 = base.I32_div_s(bt-A, bu)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+c0&524287*bu+16))))
	bv = 1
	c2 = c1 - bv
	*(*uint8)(unsafe.Add(a, uint32(h+15))) = uint8(c2)
	p = bv
c:
	if p != 0 {
		goto aJ
	}
	V = y
	goto g
aE:
	T = int32(uint32(n) >> 4)
	goto aF
n:
	bo = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if bo == 524287 {
		p = t
		goto c
	}
	bp = bo
	ar = U
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if cZ == T {
		bt = ar
		goto aI
	}
	bq = 524287
	br = A + bp&bq*20
	bs = *(*int32)(unsafe.Add(a, uint32(br+12)))
	if bs != bq {
		bp = bs
		ar = br
		goto aK
	}
	p = t
	goto c
aL:
	p = t
	goto c
o:
	bn = bh + bm<<4 - 16
	if bn != 0 {
		B = bn
		goto aG
	}
	goto aL
aH:
	if uint32(T) < uint32(bj) {
		goto aM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bl != 0 {
		bm = bl
		goto o
	}
	p = t
	goto c
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if bk == 0 {
		p = t
		goto c
	}
	bm = bk
	goto o
aJ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	bw = *(*int32)(unsafe.Add(a, uint32(aq+c3<<2+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bw
	C = bw
	bA = S
	goto ax
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = c5
	goto aw
ay:
	m.StepsLeft = b - 1
	c8 = Fn8486(m, N, n, y)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		as = C
		at = bA
		au = P
		av = 2
		goto h
	}
	bB = c8
	goto az
aA:
	m.G0 = h + 16
	bC = V
	goto m
M:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
}
func Fn8509(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cH, cI, cJ, cK, cL, E, cM, cN, cO, cP, cQ, cR, e, c, bs int32
	var ac, F, d, cS, cT, cU, cV, cW, cX, cY, h, cZ, N, c0, aN, aO int32
	var ad, aP, c1, bt, aQ, c2, bu, c3, c4, bv, bw, bx, by, bz, r, c5 int32
	var c6, bA, bB, bC, bD, O, aR, s, bE, c7, bF, bG, aS, c8, aT, bH int32
	var aU, P, c9, bI, bJ, ae, da, aV, bK, aW, bL, aX, aY, af, ag, db int32
	var dc, bM, dd, f, de, df, dg, g, dh, bN, aZ, di, dj, dk, Q, dl int32
	var dm, dn, bO, a0, do, dp, dq, ah, dr, a1, ds, dt, du, dv, dw, ai int32
	var dx, dy, dz, dA, q, u, bP, bQ, dB, dC, dD, dE, dF, dG, dH, bR int32
	var dI, a2, dJ, bS, a3, dK, bT, bU, bV, aj, a4, dL, bW, dM, dN, a5 int32
	var dO, dP, dQ, bX, dR, bY, bZ, dS, dT, dU, dV, dW, dX, dY, ak, dZ int32
	var d0, d1, R, d2, i, d3, d4, S, b0, d5, a6, d6, d7, d8, d9, ea int32
	var al, eb, ec, ed, ee, v, w, b1, b2, ef, eg, eh, ei, ej, ek, el int32
	var a7, em, b3, en, a8, b4, eo, b5, ep, b6, b7, b8, am, a9, ba, eq int32
	var b9, er, es, an, et, bb, eu, ev, ca, cb, ew, ex, ey, ez, eA, eB int32
	var ao, eC, eD, eE, cc, eF, ap, eG, aq, eH, eI, eJ, eK, eL, ar, eM int32
	var eN, eO, eP, x, as, cd, ce, eQ, eR, eS, eT, eU, eV, eW, G, eX int32
	var eY, cf, eZ, cg, bc, ch, T, e0, ci, e1, at, e2, au, e3, cj, e4 int32
	var bd, e5, e6, ck, e7, av, e8, e9, fa, fb, be, fc, fd, fe, bf, ff int32
	var fg, fh, U, V, fi, fj, fk, fl, fm, fn, aw, fo, fp, fq, fr, fs int32
	var cl, ft, W, fu, cm, cn, fv, ax, bg, fw, ay, fx, fy, fz, fA, fB int32
	var H, fC, fD, fE, fF, fG, fH, bh, az, bi, co, cp, cq, fI, fJ, fK int32
	var fL, fM, fN, fO, cr, fP, fQ, bj, fR, fS, cs, ct, aA, bk, bl, bm int32
	var bn, fT, cu, cv, fU, fV, cw, fW, fX, fY, fZ, f0, f1, f2, I, f3 int32
	var f4, f5, cx, f6, t, f7, cy, X, Y, f8, f9, ga, aB, gb, gc, gd int32
	var ge, gf, aC, gg, gh, gi, gj, y, aD, cz, cA, gk, gl, gm, gn, gp int32
	var gq, gr, J, gs, gt, cB, gu, cC, bo, cD, Z, gv, cE, gw, aE, gx int32
	var aF, gy, cF, gz, bp, gA, gB, cG, gC, aG, gD, gE, gF, gG, bq, gH int32
	var gI, gJ, br, gK, gL, gM, aa, ab, gN, gO, gP, gQ, gR, gS, aH, gT int32
	var gU, gV, gW, z, A, B, C, D, gX, aI, aJ, aK, aL, aM, gY, gZ int32
	var g0, j, k, l, n, o, p, g1, g2, g3, g4, g5, g6, K, g7, g8 int32
	var g9 int32
	L = 0
	cH = m.G1
	if cH == 2 {
		goto t
	}
	e = l0
	c = l1
	bs = L
	ac = L
	F = L
	d = L
u:
	cS = m.G1
	if cS == 2 {
		goto v
	}
	h = L
w:
	cZ = m.G1
	if cZ != 0 {
		goto x
	}
	N = base.B2i32(e == 0)
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	ad = N
	aP = ac
A:
	c1 = m.G1
	if ad != 0 {
		goto B
	}
	bt = 1
C:
	aQ = 0
	c2 = m.G1
	if base.B2i32(c2 == aQ)|base.B2i32(h == aQ) != 0 {
		goto D
	}
	bu = aQ
E:
	if bu != 0 {
		goto F
	}
G:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	by = ad
	bz = aP
	r = F
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	af = by
	ag = bz
K:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	f = r
M:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	g = af
O:
	dh = m.G1
	if dh == 0 {
		goto P
	}
	aZ = ag
Q:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	Q = aZ
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	a0 = Q
W:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	ah = a0
Y:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	i = ah
aa:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto ab
	}
	S = base.B2i32(i&67108864 == 0)
ac:
	if S != 0 {
		goto ad
	}
	b0 = 1
ae:
	if b0 != 0 {
		goto af
	}
	cl = c
ag:
	ft = m.G1
	if ft == 0 {
		goto ah
	}
	ax = cl
	bg = S
ai:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 9) != 0 {
		goto aj
	}
	t = ax
ak:
	f7 = m.G1
	if f7 == 0 {
		goto al
	}
	X = g
	Y = bg
am:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 10) != 0 {
		goto an
	}
ao:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(h == 11) != 0 {
		goto ap
	}
aq:
	z = t
	A = X
	B = i
	C = f
	D = Y
b:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
	aI = z
	aJ = A
	aK = B
	aL = C
	aM = D
g:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 12) != 0 {
		goto as
	}
at:
	g0 = m.G1
	if g0 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
t:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	cN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e = cM
	c = cR
	bs = cN
	ac = cO
	F = cP
	d = cQ
	goto u
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = p
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	m.StepsLeft = b
	return
v:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	h = cY
	goto w
x:
	N = bs
	goto y
z:
	if N != 0 {
		aI = c
		aJ = N
		aK = ac
		aL = F
		aM = d
		goto g
	}
	if e&3 != 0 {
		aI = c
		aJ = N
		aK = ac
		aL = F
		aM = d
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = aN & 2048
	if aO != 0 {
		aI = c
		aJ = aN
		aK = aO
		aL = F
		aM = d
		goto g
	}
	ad = base.B2i32(aN&16415 != 16389)
	aP = aO
	goto A
B:
	bt = c1
	goto C
D:
	bu = bt
	goto E
F:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = ad
		l = aP
		n = F
		o = d
		p = 0
		goto a
	}
	goto G
H:
	bv = 0
	bw = base.B2i32(c == bv)
	bx = base.B2i32(c&3 != bv)
	by = bw
	bz = bx
	r = bw | bx
	goto I
J:
	if r == 0 {
		goto av
	}
	bA = base.I32_rotl(c, int32(31))
	bB = base.B2i32(5 < uint32(bA))
	bC = 1
	if bC<<(uint(bA)%32)&43 != 0 {
		goto aw
	}
	bD = bC
ax:
	if bD == 0 {
		ae = bB
		goto f
	}
	O = c&1 | 20
ay:
	aR = base.B2i32(uint32(O) < 4)
	if uint32(O) < 4 {
		z = c
		A = O
		B = aR
		C = r
		D = d
		goto b
	}
	if O == 26 {
		goto az
	}
	if r != 0 {
		ae = aR
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = base.B2i32(P&31 != 26)
	if P&31 != 26 {
		ae = c9
		goto f
	}
	bI = base.B2i32(P&127002 == 53274)
	if P&127002 == 53274 {
		ae = bI
		goto f
	}
	if P&131072 != 0 {
		goto aA
	}
	bJ = 1610612736
aB:
	aV = bI
	bK = bJ
aC:
	aW = bK & 67633151
	if aW != 0 {
		aX = aW
		aY = aV
		goto h
	}
	z = c
	A = aW
	B = aV
	C = r
	D = d
	goto b
h:
	af = aX
	ag = aY
	goto K
aD:
	bL = base.B2i32(s&131072 == 0)
	if s&131072 == 0 {
		z = c
		A = bL
		B = bE
		C = r
		D = d
		goto b
	}
	aX = bL
	aY = bE
	goto h
f:
	da = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aV = ae
	bK = da
	goto aC
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	O = c6 & 31
	goto ay
aw:
	bD = bB
	goto ax
az:
	if r != 0 {
		aS = aR
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = base.B2i32(s&127007 == 53274)
	if s&127007 == 53274 {
		goto aD
	}
	c7 = base.B2i32(s&31 != 26)
	if s&31 != 26 {
		aS = c7
		goto i
	}
	bF = base.B2i32(s&127002 == 53274)
	if s&127002 == 53274 {
		aS = bF
		goto i
	}
	if s&131072 != 0 {
		goto aE
	}
	bG = 1610612736
aF:
	aT = bF
	bH = bG
aG:
	aU = bH & 67633151
	if aU != 0 {
		aX = aU
		aY = aT
		goto h
	}
	z = c
	A = aU
	B = aT
	C = r
	D = d
	goto b
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aT = aS
	bH = c8
	goto aG
aE:
	bG = 1879048193
	goto aF
aA:
	bJ = 1879048193
	goto aB
L:
	m.StepsLeft = b - 1
	dc = Fn7399(m, c)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dd = m.G1
	if dd == bM {
		j = c
		k = af
		l = ag
		n = r
		o = d
		p = bM
		goto a
	}
	f = dc
	goto M
N:
	m.StepsLeft = b - 1
	df = Fn8478(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		j = c
		k = af
		l = ag
		n = f
		o = d
		p = 2
		goto a
	}
	g = df
	goto O
P:
	bN = base.B2i32(g == 0)
	if g == 0 {
		z = c
		A = g
		B = bN
		C = f
		D = d
		goto b
	}
	aZ = bN
	goto Q
R:
	m.StepsLeft = b - 1
	dj = Fn8510(m, g)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = c
		k = g
		l = aZ
		n = f
		o = d
		p = 3
		goto a
	}
	Q = dj
	goto S
T:
	m.StepsLeft = b - 1
	Fn8480(m, e)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		j = c
		k = g
		l = Q
		n = f
		o = d
		p = 4
		goto a
	}
	goto U
V:
	bO = base.B2i32(Q == 0)
	if Q == 0 {
		z = c
		A = g
		B = bO
		C = f
		D = d
		goto b
	}
	a0 = bO
	goto W
X:
	m.StepsLeft = b - 1
	dp = Fn7399(m, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = c
		k = g
		l = a0
		n = f
		o = d
		p = 5
		goto a
	}
	ah = dp
	goto Y
Z:
	a1 = 0
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	q = ah
	u = f
	bP = a1
	bQ = a1
aI:
	dB = m.G1
	if dB == 2 {
		goto aJ
	}
	bR = a1
aK:
	dI = m.G1
	if dI != 0 {
		goto aL
	}
	a2 = q & 67108864
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	a3 = a2
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	aj = a3
	a4 = bQ
aQ:
	dL = m.G1
	bW = 0
	if base.B2i32(dL == bW)|base.B2i32(bR == bW) != 0 {
		goto aR
	}
	a5 = aj
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	bY = q
aW:
	bZ = bY
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d2 = m.G1
	if d2 == 1 {
		j = c
		k = g
		l = ah
		n = f
		o = d
		p = 6
		goto a
	}
	i = R
	goto aa
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	dy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	q = dx
	u = dy
	bP = dz
	bQ = dA
	goto aI
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = q
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a4
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	R = 0
	goto c
aJ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bR = dH
	goto aK
aL:
	a2 = bP
	goto aM
aN:
	if a2 != 0 {
		bZ = q
		goto aX
	}
	if u&67108864 == 0 {
		a3 = base.B2i32(u&268435456 == 0)
		goto aO
	}
	if q&268435456 != 0 {
		goto a0
	}
	bS = 67108864
a1:
	R = q&1677197312 | bS
	goto c
a0:
	bS = 335544321
	goto a1
aP:
	if a3 != 0 {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, _consts[82]))
	bU = 524287
	bV = 20
	aj = u&bU*bV + bT
	a4 = bT + q&bU*bV
	goto aQ
aR:
	m.StepsLeft = b - 1
	dM = Fn7410(m, a4, aj)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aZ
	}
	a5 = dM
	goto aS
aT:
	if a5 != 0 {
		goto a2
	}
	if q&268435456 != 0 {
		goto a3
	}
	bX = 67108864
a4:
	R = (q|u)&1677197312 | bX
	goto c
a2:
	dP = *(*int32)(unsafe.Add(a, _consts[82]))
	dQ = base.I32_div_s(a5-dP, int32(20))
	R = dQ | q&1677197312
	goto c
a3:
	bX = 335544321
	goto a4
aV:
	bY = q&2079850496 | u&524287
	goto aW
aY:
	R = bZ
	goto c
ab:
	S = d
	goto ac
ad:
	b0 = d3
	goto ae
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 7) != 0 {
		goto a5
	}
	ap = c
a6:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 8) != 0 {
		goto a7
	}
a8:
	fs = m.G1
	if fs == 0 {
		goto a9
	}
	cl = ap
	goto ag
a5:
	a6 = 0
	d6 = m.G1
	if d6 == 2 {
		goto ba
	}
	v = e
	w = c
	b1 = a6
	b2 = a6
bb:
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	a7 = a6
bd:
	em = m.G1
	if em == 0 {
		goto be
	}
	a9 = b1
	ba = b2
bf:
	eq = m.G1
	b9 = 0
	if base.B2i32(eq == b9)|base.B2i32(a7 == b9) != 0 {
		goto bg
	}
	an = v
bh:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(a7 == 1) != 0 {
		goto bi
	}
bj:
	ev = m.G1
	if ev == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eF = m.G1
	if eF == 1 {
		j = c
		k = g
		l = i
		n = f
		o = S
		p = 7
		goto a
	}
	ap = cc
	goto a6
ba:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(al)))
	ec = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(al)+4))
	v = eb
	w = ee
	b1 = ec
	b2 = ed
	goto bb
o:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cb
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	cc = 0
	goto n
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	a7 = el
	goto bd
be:
	b3 = 0
	if w != 0 {
		goto bl
	}
	b6 = b3
bm:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b7&256 == 0 {
		am = b3
		goto j
	}
	b8 = 1
	if v == 0 {
		am = b8
		goto j
	}
	if v&3 != 0 {
		am = b8
		goto j
	}
	am = base.B2i32(b7&30 != 2)
j:
	a9 = b6
	ba = am
	goto bf
bl:
	en = *(*int32)(unsafe.Add(a, _consts[82]))
	if w&3 != 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a8&31 != 26 {
		goto k
	}
	if a8&127002 == 53274 {
		goto k
	}
	if a8&131072 != 0 {
		goto bn
	}
	b4 = 1610612736
bo:
	b5 = b4
bp:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(en+b5&524287*20+16))))
	b6 = ep
	goto bm
k:
	eo = *(*int32)(unsafe.Add(a, uint32(w+8)))
	b5 = eo
	goto bp
bn:
	b4 = 1879048193
	goto bo
bg:
	m.StepsLeft = b - 1
	er = Fn4957(m, v, 67108864, a9, ba)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ca = v
		cb = 0
		goto o
	}
	an = er
	goto bh
bi:
	bb = 1
	m.StepsLeft = b - 1
	Fn8493(m, w, 4668, an, bb)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bb {
		ca = an
		cb = bb
		goto o
	}
	goto bj
bk:
	cc = an
	goto n
a7:
	aq = 0
	eH = m.G1
	if eH == 2 {
		goto bq
	}
	x = e
	as = ap
	cd = aq
	ce = aq
br:
	eQ = m.G1
	if eQ == 2 {
		goto bs
	}
	G = aq
bt:
	eX = m.G1
	if eX == 0 {
		goto bu
	}
	bc = cd
	ch = aq
	T = ce
bv:
	e0 = m.G1
	if e0 == 0 {
		goto bw
	}
	at = bc
bx:
	e2 = m.G1
	if e2 == 0 {
		goto by
	}
	au = at
bz:
	e3 = m.G1
	cj = 0
	if base.B2i32(e3 == cj)|base.B2i32(G == cj) != 0 {
		goto bA
	}
bB:
	bd = au
bC:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(G == 1) != 0 {
		goto bD
	}
	av = bd
bE:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(G == 2) != 0 {
		goto bF
	}
bG:
	fa = m.G1
	if fa == 0 {
		goto bH
	}
	be = av
bI:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(G == 3) != 0 {
		goto bJ
	}
	bf = be
bK:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(G == 4) != 0 {
		goto bL
	}
l:
	fh = m.G1
	if fh == 0 {
		goto bM
	}
p:
	fr = m.G1
	if fr == 1 {
		j = ap
		k = g
		l = i
		n = f
		o = S
		p = 8
		goto a
	}
	goto a8
bq:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = eM
	as = eN
	cd = eO
	ce = eP
	goto br
d:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = V
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = T
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	goto p
bs:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	G = eW
	goto bt
bu:
	eY = m.G0
	cf = eY - 16
	m.G0 = cf
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	cg = eZ & 31
	bc = cg
	ch = base.B2i32(12 < uint32(cg))
	T = cf
	goto bv
bw:
	if ch == 0 {
		goto bN
	}
bO:
	e1 = *(*int32)(unsafe.Add(a, _consts[70]))
	at = e1
	goto bx
bN:
	ci = int32(1) << (uint(bc) % 32) & 4622
	if ci != 0 {
		be = ci
		goto bI
	}
	goto bO
by:
	if at != 0 {
		bd = at
		goto bC
	}
	au = T + 12
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn9085(m, au)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		U = au
		V = 0
		goto d
	}
	goto bB
bD:
	m.StepsLeft = b - 1
	e6 = Fn8478(m, x)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e7 = m.G1
	if e7 == ck {
		U = bd
		V = ck
		goto d
	}
	av = e6
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn8483(m, x, as, av)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		U = av
		V = 2
		goto d
	}
	goto bG
bH:
	fb = *(*int32)(unsafe.Add(a, _consts[70]))
	if fb != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9088(m, T+12)
	a = m.M
	b = m.StepsLeft
	goto l
bJ:
	m.StepsLeft = b - 1
	fd = Fn8478(m, x)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		U = be
		V = 3
		goto d
	}
	bf = fd
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn8483(m, x, as, bf)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		U = bf
		V = 4
		goto d
	}
	goto l
bM:
	m.G0 = T + 16
	goto p
a9:
	m.StepsLeft = b
	return
ah:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	fu = *(*int32)(unsafe.Add(a, _consts[82]))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(fu+i&524287*20+16))))
	if cm != 0 {
		ax = int32(uint32(W&256) >> 8)
		bg = cm
		goto ai
	}
	if W&31 != 26 {
		goto q
	}
	if W&127002 == 53274 {
		goto q
	}
	if i&268435456 != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W & -131078
	m.StepsLeft = b
	return
q:
	cn = e + 8
	fv = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fv&1677197312 | i&-1744306177
	m.StepsLeft = b
	return
bP:
	*(*int32)(unsafe.Add(a, uint32(e))) = W | 131072
	m.StepsLeft = b
	return
aj:
	ay = 0
	fx = m.G1
	if fx == 2 {
		goto bQ
	}
	bh = e
	az = i
	bi = ax
	co = ay
	cp = ay
	cq = ay
bR:
	fI = m.G1
	if fI == 2 {
		goto bS
	}
	cr = ay
bT:
	fP = m.G1
	if fP == 0 {
		goto bU
	}
	aA = az
	bk = bi
	bl = co
	bm = cp
	bn = cq
bV:
	fT = m.G1
	cu = 0
	if base.B2i32(fT == cu)|base.B2i32(cr == cu) != 0 {
		goto bW
	}
	cw = aA
bX:
	fW = m.G1
	if fW == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f6 = m.G1
	if f6 == 1 {
		j = ax
		k = g
		l = i
		n = f
		o = bg
		p = 9
		goto a
	}
	t = cx
	goto ak
bQ:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 24
	fB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bh = fC
	az = fD
	bi = fE
	co = fH
	cp = fF
	cq = fG
	goto bR
bZ:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bl
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 24
	cx = 0
	goto r
bS:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cr = fO
	goto bT
bU:
	fQ = m.G0
	bj = fQ - 16
	m.G0 = bj
	fR = *(*int32)(unsafe.Add(a, _consts[82]))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+az&524287*20+17))))
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cs
	if bi != 0 {
		goto b0
	}
	ct = 53274
b1:
	aA = az & -1610612737
	bk = ct
	bl = cs
	bm = bj
	bn = fS<<2 + 12
	goto bV
b0:
	ct = 53530
	goto b1
bW:
	cv = 1
	m.StepsLeft = b - 1
	fU = Fn4459(m, bl, bh, bk, aA, cv, bn)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == cv {
		goto bZ
	}
	cw = fU
	goto bX
bY:
	m.G0 = bm + 16
	cx = cw
	goto r
al:
	if t != 0 {
		goto b2
	}
	cy = 0
b3:
	X = g + 12
	Y = cy
	goto am
b2:
	cy = t + 12
	goto b3
an:
	m.StepsLeft = b - 1
	Fn7411(m, t, Y, i, X, f)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		j = t
		k = X
		l = i
		n = f
		o = Y
		p = 10
		goto a
	}
	goto ao
ap:
	aB = 0
	gb = m.G1
	if gb == 2 {
		goto b4
	}
	y = e
	aD = t
	cz = aB
	cA = aB
b5:
	gk = m.G1
	if gk == 2 {
		goto b6
	}
	J = aB
b7:
	gs = m.G1
	if gs == 0 {
		goto b8
	}
	bo = cz
	cD = aB
	Z = cA
b9:
	gv = m.G1
	if gv == 0 {
		goto ca
	}
	aE = bo
cb:
	gx = m.G1
	if gx == 0 {
		goto cc
	}
	aF = aE
cd:
	gy = m.G1
	cF = 0
	if base.B2i32(gy == cF)|base.B2i32(J == cF) != 0 {
		goto ce
	}
cf:
	bp = aF
cg:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(J == 1) != 0 {
		goto ch
	}
	aG = bp
ci:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(J == 2) != 0 {
		goto cj
	}
ck:
	gF = m.G1
	if gF == 0 {
		goto cl
	}
	bq = aG
cm:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(J == 3) != 0 {
		goto cn
	}
	br = bq
co:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(J == 4) != 0 {
		goto cp
	}
m:
	gM = m.G1
	if gM == 0 {
		goto cq
	}
s:
	gW = m.G1
	if gW == 1 {
		j = t
		k = X
		l = i
		n = f
		o = Y
		p = 11
		goto a
	}
	goto aq
b4:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aC)))
	gh = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	y = gg
	aD = gh
	cz = gi
	cA = gj
	goto b5
e:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = ab
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Z
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	goto s
b6:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	J = gr
	goto b7
b8:
	gt = m.G0
	cB = gt - 16
	m.G0 = cB
	gu = *(*int32)(unsafe.Add(a, uint32(y)))
	cC = gu & 31
	bo = cC
	cD = base.B2i32(12 < uint32(cC))
	Z = cB
	goto b9
ca:
	if cD == 0 {
		goto cr
	}
cs:
	gw = *(*int32)(unsafe.Add(a, _consts[70]))
	aE = gw
	goto cb
cr:
	cE = int32(1) << (uint(bo) % 32) & 4622
	if cE != 0 {
		bq = cE
		goto cm
	}
	goto cs
cc:
	if aE != 0 {
		bp = aE
		goto cg
	}
	aF = Z + 12
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn9085(m, aF)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		aa = aF
		ab = 0
		goto e
	}
	goto cf
ch:
	m.StepsLeft = b - 1
	gB = Fn8478(m, y)
	a = m.M
	b = m.StepsLeft
	cG = 1
	gC = m.G1
	if gC == cG {
		aa = bp
		ab = cG
		goto e
	}
	aG = gB
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn8483(m, y, aD, aG)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		aa = aG
		ab = 2
		goto e
	}
	goto ck
cl:
	gG = *(*int32)(unsafe.Add(a, _consts[70]))
	if gG != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9088(m, Z+12)
	a = m.M
	b = m.StepsLeft
	goto m
cn:
	m.StepsLeft = b - 1
	gI = Fn8478(m, y)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		aa = bq
		ab = 3
		goto e
	}
	br = gI
	goto co
cp:
	m.StepsLeft = b - 1
	Fn8483(m, y, aD, br)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aa = br
		ab = 4
		goto e
	}
	goto m
cq:
	m.G0 = Z + 16
	goto s
ar:
	m.StepsLeft = b
	return
as:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = aI
		k = aJ
		l = aK
		n = aL
		o = aM
		p = 12
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c0, c1, c2, c3, c4, r, c5, c6, c7, c8, c9, da, db, I, J int32
	var c, by, s, t, bz, dc, dd, de, df, dg, dh, di, e, dj, dk, bA int32
	var x, K, dl, aK, dm, bB, dn, do, ad, u, dp, y, dq, ae, bC, bD int32
	var aL, aM, dr, bE, aN, ds, dt, du, dv, dw, bF, dx, dy, aO, aP, dz int32
	var dA, dB, dC, dD, dE, dF, aQ, dG, bG, dH, dI, aR, dJ, dK, bH, dL int32
	var z, dM, bI, bJ, dN, dO, dP, dQ, dR, dS, bK, dT, dU, dV, bL, dW int32
	var L, dX, dY, bM, bN, bO, dZ, af, ag, N, ah, d0, aS, d1, d2, d3 int32
	var d4, bP, O, P, Q, R, aT, S, d, aU, A, v, d5, bQ, d6, aV int32
	var d7, d8, d9, ea, eb, bR, ec, ed, aW, aX, ee, ef, eg, eh, ei, ej int32
	var ek, aY, el, bS, em, en, aZ, eo, ep, bT, eq, B, er, bU, bV, es int32
	var et, eu, ev, ew, ex, bW, ey, ez, eA, bX, eB, bY, q, eC, eD, bZ int32
	var b0, b1, eE, ai, aj, ak, al, eF, b2, eG, eH, eI, am, eJ, a0, a1 int32
	var b3, b4, a2, C, eK, a3, eL, eM, eN, eO, eP, b5, eQ, eR, b6, b7 int32
	var eS, eT, eU, eV, eW, eX, eY, b8, eZ, e0, b9, e1, an, ao, e2, e3 int32
	var ca, ap, e4, cb, e5, e6, cc, a4, e7, e8, e9, fa, fb, fc, fd, cd int32
	var fe, ff, fg, ce, fh, p, fi, fj, cf, fk, cg, D, aq, fl, ar, fm int32
	var fn, as, T, U, fo, fp, fq, at, fr, ch, fs, ci, cj, E, au, av int32
	var aw, ck, ft, cl, a5, V, W, X, ax, fu, a6, a7, a8, a9, fv, ba int32
	var bb, n, ay, az, aA, fw, bc, fx, fy, fz, fA, fB, cm, fC, fD, bd int32
	var be, fE, fF, fG, fH, fI, fJ, fK, bf, fL, cn, fM, fN, bg, fO, fP int32
	var co, fQ, F, fR, cp, cq, fS, fT, fU, fV, fW, fX, cr, fY, fZ, f0 int32
	var cs, f1, aB, f2, f3, ct, cu, f4, cv, f5, aC, aD, bh, aE, f6, cw int32
	var f7, aF, o, aG, Y, Z, aa, f8, cx, f9, bi, ga, gb, gc, gd, ge int32
	var cy, gf, gg, aH, cz, gh, gi, gj, gk, gl, gm, gn, cA, gp, gq, bj int32
	var gr, cB, gs, gt, cC, gu, gv, gw, gx, gy, gz, gA, cD, gB, gC, gD int32
	var cE, gE, bk, gF, bl, gG, gH, ab, gI, cF, gJ, gK, gL, gM, gN, cG int32
	var gO, gP, aI, cH, gQ, gR, gS, gT, gU, gV, gW, cI, gX, gY, bm, gZ int32
	var cJ, g0, g1, cK, g2, g3, g4, g5, g6, g7, g8, cL, g9, ha, hb, cM int32
	var hc, aJ, hd, cN, he, hf, hg, hh, hi, bn, hj, hk, hl, ac, bo, cO int32
	var hm, hn, ho, hp, hq, hr, hs, bp, ht, hu, G, bq, br, hv, cP, hw int32
	var hx, bs, hy, bt, hz, hA, bu, hB, cQ, hC, hD, hE, cR, cS, hF, hG int32
	var hH, hI, hJ, hK, bv, hL, hM, hN, hO, hP, hQ, hR, cT, bw, hS, bx int32
	var cU, cV, cW, cX, cY, hT, cZ, hU, hV, f, g, h, i, j, k, l int32
	var hW, hX, hY, hZ, h0, h1, w, h2, h3, h4 int32
	H = 0
	c0 = m.G1
	if c0 == 2 {
		goto u
	}
	I = l0
	J = l1
	c = l2
	by = H
	s = H
	t = H
	bz = H
v:
	dc = m.G1
	if dc == 2 {
		goto w
	}
	e = H
x:
	dj = m.G1
	if dj == 0 {
		goto y
	}
	x = by
	K = bz
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	aK = I
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	ad = aK
	u = J
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	aL = ad
	aM = x
F:
	dr = m.G1
	bE = 0
	if base.B2i32(dr == bE)|base.B2i32(e == bE) != 0 {
		goto G
	}
	L = u
H:
	dX = m.G1
	if dX == 0 {
		goto I
	}
	N = aL
	ah = aM
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 1) != 0 {
		goto K
	}
L:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	bP = c
N:
	O = N
	P = L
	Q = bP
	R = ah
b:
	aT = O
	S = P
	d = Q
	aU = R
	A = s
	v = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if S != 0 {
		goto P
	}
	bQ = 1
Q:
	if bQ != 0 {
		goto R
	}
	q = S
S:
	eC = m.G1
	if eC == 0 {
		goto T
	}
	ak = aT
	al = aU
U:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	eH = m.G1
	if eH == 0 {
		goto X
	}
	am = ak
Y:
	eJ = m.G1
	if eJ == 0 {
		goto Z
	}
	a2 = am
	C = al
aa:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	p = A
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	D = a2
	aq = v
ae:
	fl = m.G1
	if fl == 0 {
		goto af
	}
	as = C
	T = p
	U = aq
ag:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	at = as
ai:
	fr = m.G1
	if fr == 0 {
		goto aj
	}
	ci = D
	cj = at
ak:
	E = ci
	au = cj
	av = T
	aw = U
c:
	if E != 0 {
		goto al
	}
	ck = d + 16
am:
	ft = m.G1
	if ft != 0 {
		goto an
	}
	cl = ck
ao:
	a5 = E
	V = au
	W = av
	X = aw
	ax = cl
g:
	fu = m.G1
	if fu == 0 {
		goto ap
	}
	a8 = a5
	a9 = ax
aq:
	fv = m.G1
	if fv == 0 {
		aF = a8
		o = q
		aG = a9
		Y = V
		Z = W
		aa = X
		goto ar
	}
	ba = a8
	bb = q
	n = a9
	ay = V
	az = W
	aA = X
as:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	aB = bb
au:
	f2 = m.G1
	if f2 == 0 {
		goto av
	}
	bh = ba
	aE = n
aw:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
ay:
	aF = bh
	o = aB
	aG = aE
	Y = ay
	Z = az
	aa = aA
ar:
	f8 = m.G1
	if o != 0 {
		goto az
	}
	cx = 1
aA:
	if cx != 0 {
		goto aB
	}
	bl = aG
aC:
	gG = m.G1
	if gG == 0 {
		goto aD
	}
	ab = aF
aE:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
	aJ = bl
aG:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	hP = m.G1
	if hP == 0 {
		goto aJ
	}
aK:
	cT = ab
	bw = aJ
aL:
	hS = m.G1
	if hS == 0 {
		goto aM
	}
	bx = cT
	cU = o
	cV = bw
	cW = Y
	cX = Z
	cY = aa
aN:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 12) != 0 {
		goto aO
	}
aP:
	hV = m.G1
	if hV == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 28
	c4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	da = *(*int32)(unsafe.Add(a, uint32(r)+24))
	db = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = c5
	J = db
	c = c6
	by = c7
	s = c8
	t = c9
	bz = da
	goto v
a:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = l
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = K
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 28
	m.StepsLeft = b
	return 0
w:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	e = di
	goto x
y:
	dk = m.G0
	bA = dk - 16
	m.G0 = bA
	x = base.B2i32(2 <= uint32(I))
	K = bA
	goto z
A:
	if x != 0 {
		bx = I
		cU = J
		cV = c
		cW = x
		cX = s
		cY = t
		goto aN
	}
	aK = base.B2i32(I == 0)
	goto B
C:
	if aK == 0 {
		goto aR
	}
aS:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(do&8223 != 8194)
	u = 0
	goto D
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	dn = base.B2i32(bB&-3 == 0)
	if bB&-3 == 0 {
		ba = dn
		bb = J
		n = c
		ay = x
		az = s
		aA = t
		goto as
	}
	goto aS
E:
	if ad != 0 {
		O = ad
		P = u
		Q = c
		R = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+68)))
	dq = base.B2i32(y == 0)
	if y == 0 {
		O = y
		P = u
		Q = c
		R = dq
		goto b
	}
	ae = y & 3
	if ae != 0 {
		O = y
		P = u
		Q = c
		R = ae
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	bD = base.B2i32(bC&30 != 2)
	if bC&30 != 2 {
		O = bD
		P = u
		Q = c
		R = ae
		goto b
	}
	aL = bD
	aM = ae
	goto F
G:
	aN = 0
	ds = m.G1
	if ds == 2 {
		goto aT
	}
	aO = aN
	aP = aN
aU:
	dz = m.G1
	if dz == 2 {
		goto aV
	}
	aQ = aN
aW:
	dG = m.G1
	bG = 0
	if base.B2i32(dG == bG)|base.B2i32(aQ == bG) != 0 {
		goto aX
	}
	aR = aP
aY:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aQ == 1) != 0 {
		goto aZ
	}
	z = aO
a0:
	dM = m.G1
	if dM == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dW = m.G1
	if dW == 1 {
		f = aL
		g = u
		h = c
		i = aM
		j = s
		k = t
		l = 0
		goto a
	}
	L = bL
	goto H
aT:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bF)))
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aO = dx
	aP = dy
	goto aU
i:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bJ
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aO
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	bL = 0
	goto h
aV:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aQ = dF
	goto aW
aX:
	m.StepsLeft = b - 1
	dH = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bI = aP
		bJ = 0
		goto i
	}
	aR = dH
	goto aY
aZ:
	m.StepsLeft = b - 1
	dK = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dL = m.G1
	if dL == bH {
		bI = aR
		bJ = bH
		goto i
	}
	z = dK
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aR
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(z))) = 770
	bL = z
	goto h
I:
	dY = base.B2i32(c == 0)
	if c == 0 {
		af = c
		ag = dY
		goto d
	}
	bM = c & 3
	if bM != 0 {
		af = c
		ag = bM
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = base.B2i32(bN&31 != 28)
	if bN&31 != 28 {
		af = c
		ag = bO
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = dZ
	ag = bO
d:
	N = af
	ah = ag
	goto J
K:
	aS = 1
	m.StepsLeft = b - 1
	Fn8493(m, N, 4682, L, aS)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == aS {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = aS
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	d3 = Fn8567(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = 2
		goto a
	}
	bP = d3
	goto N
P:
	bQ = d5
	goto Q
R:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 3) != 0 {
		goto a2
	}
	bY = S
a3:
	q = bY
	goto S
a2:
	aV = 0
	d7 = m.G1
	if d7 == 2 {
		goto a4
	}
	aW = aV
	aX = aV
a5:
	ee = m.G1
	if ee == 2 {
		goto a6
	}
	aY = aV
a7:
	el = m.G1
	bS = 0
	if base.B2i32(el == bS)|base.B2i32(aY == bS) != 0 {
		goto a8
	}
	aZ = aX
a9:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(aY == 1) != 0 {
		goto ba
	}
	B = aW
bb:
	er = m.G1
	if er == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eB = m.G1
	if eB == 1 {
		f = aT
		g = S
		h = d
		i = aU
		j = A
		k = v
		l = 3
		goto a
	}
	bY = bX
	goto a3
a4:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bR)))
	ed = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aW = ec
	aX = ed
	goto a5
k:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bV
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aW
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	bX = 0
	goto j
a6:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aY = ek
	goto a7
a8:
	m.StepsLeft = b - 1
	em = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bU = aX
		bV = 0
		goto k
	}
	aZ = em
	goto a9
ba:
	m.StepsLeft = b - 1
	ep = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eq = m.G1
	if eq == bT {
		bU = aZ
		bV = bT
		goto k
	}
	B = ep
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aZ
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	bX = B
	goto j
T:
	eD = base.B2i32(d == 0)
	if d == 0 {
		ai = d
		aj = eD
		goto e
	}
	bZ = d & 3
	if bZ != 0 {
		ai = d
		aj = bZ
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	b1 = base.B2i32(b0&31 != 28)
	if b0&31 != 28 {
		ai = d
		aj = b1
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = eE
	aj = b1
e:
	ak = ai
	al = aj
	goto U
V:
	b2 = 1
	m.StepsLeft = b - 1
	Fn8493(m, ak, 4682, q, b2)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == b2 {
		f = ak
		g = q
		h = d
		i = al
		j = A
		k = v
		l = 4
		goto a
	}
	goto W
X:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	am = base.B2i32(eI&1 == 0)
	goto Y
Z:
	if am == 0 {
		goto bd
	}
	b3 = am
	b4 = al
be:
	a5 = b3
	V = b4
	W = A
	X = v
	ax = d + 16
	goto g
bf:
	a2 = a1
	C = a0
	goto aa
bd:
	a0 = d + 96
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != 0 {
		goto bf
	}
	b3 = a1
	b4 = a0
	goto be
ab:
	a3 = 0
	eL = m.G1
	if eL == 2 {
		goto bg
	}
	b6 = a3
	b7 = a3
bh:
	eS = m.G1
	if eS == 2 {
		goto bi
	}
	b8 = a3
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
	an = b6
	ao = b7
bl:
	e2 = m.G1
	if e2 == 0 {
		goto bm
	}
	ap = an
bn:
	e4 = m.G1
	cb = 0
	if base.B2i32(e4 == cb)|base.B2i32(b8 == cb) != 0 {
		goto bo
	}
	cc = ap
bp:
	a4 = cc
l:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fh = m.G1
	if fh == 1 {
		f = a2
		g = q
		h = d
		i = C
		j = A
		k = v
		l = 5
		goto a
	}
	p = ce
	goto ac
bg:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 8
	eP = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	eR = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = eQ
	b7 = eR
	goto bh
br:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ao
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	ce = 0
	goto m
bi:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	b8 = eY
	goto bj
bk:
	e0 = m.G0
	b9 = e0 - 16
	m.G0 = b9
	e1 = *(*int32)(unsafe.Add(a, _consts[96]))
	an = e1
	ao = b9
	goto bl
bm:
	if an == 0 {
		goto bs
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[97]))
	if e3 == 0 {
		a4 = an
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ca
	ap = ca
	goto bn
bs:
	a4 = 18709248
	goto l
bo:
	m.StepsLeft = b - 1
	e5 = Fn8865(m, ap)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto br
	}
	cc = e5
	goto bp
bq:
	m.G0 = ao + 16
	ce = a4
	goto m
ad:
	if p == 0 {
		goto n
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if fj != 0 {
		goto n
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if cf == 0 {
		a5 = cf
		V = C
		W = p
		X = v
		ax = d + 16
		goto g
	}
n:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cg = 0
	D = cg
	aq = base.B2i32(fk&1 == cg)
	goto ae
af:
	if aq != 0 {
		E = D
		au = C
		av = p
		aw = aq
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	fm = base.B2i32(ar == 0)
	if ar == 0 {
		E = D
		au = ar
		av = p
		aw = fm
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(p)))
	as = ar
	T = fn
	U = K + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	fp = Fn7464(m, as, T, U)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = D
		g = q
		h = d
		i = as
		j = T
		k = U
		l = 6
		goto a
	}
	at = fp
	goto ai
aj:
	ch = base.B2i32(at == 0)
	if at == 0 {
		E = D
		au = ch
		av = T
		aw = U
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ci = fs
	cj = ch
	goto ak
al:
	ck = E
	goto am
an:
	cl = d
	goto ao
ap:
	a6 = ax + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		aT = a6
		S = q
		d = a7
		aU = V
		A = W
		v = X
		goto O
	}
	a8 = a6
	a9 = a7
	goto aq
at:
	bc = 0
	fx = m.G1
	if fx == 2 {
		goto bt
	}
	bd = bc
	be = bc
bu:
	fE = m.G1
	if fE == 2 {
		goto bv
	}
	bf = bc
bw:
	fL = m.G1
	cn = 0
	if base.B2i32(fL == cn)|base.B2i32(bf == cn) != 0 {
		goto bx
	}
	bg = be
by:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(bf == 1) != 0 {
		goto bz
	}
	F = bd
bA:
	fR = m.G1
	if fR == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f1 = m.G1
	if f1 == 1 {
		f = ba
		g = bb
		h = n
		i = ay
		j = az
		k = aA
		l = 7
		goto a
	}
	aB = cs
	goto au
bt:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(cm)))
	fD = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	bd = fC
	be = fD
	goto bu
p:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cq
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = bd
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 8
	cs = 0
	goto o
bv:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bf = fK
	goto bw
bx:
	m.StepsLeft = b - 1
	fM = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cp = be
		cq = 0
		goto p
	}
	bg = fM
	goto by
bz:
	m.StepsLeft = b - 1
	fP = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	co = 1
	fQ = m.G1
	if fQ == co {
		cp = bg
		cq = co
		goto p
	}
	F = fP
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bg
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	cs = F
	goto o
av:
	f3 = base.B2i32(n == 0)
	if n == 0 {
		aC = f3
		aD = n
		goto f
	}
	ct = n & 3
	if ct != 0 {
		aC = ct
		aD = n
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	f4 = base.B2i32(cu&31 != 28)
	if cu&31 != 28 {
		aC = f4
		aD = n
		goto f
	}
	cv = n + 4
	f5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	aC = cv
	aD = f5
f:
	bh = aC
	aE = aD
	goto aw
ax:
	cw = 1
	m.StepsLeft = b - 1
	Fn8493(m, aE, 4682, aB, cw)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == cw {
		f = bh
		g = aB
		h = aE
		i = ay
		j = az
		k = aA
		l = 8
		goto a
	}
	goto ay
az:
	cx = f8
	goto aA
aB:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 9) != 0 {
		goto bC
	}
	bk = aG
bD:
	gF = m.G1
	if gF == 0 {
		cT = aF
		bw = bk
		goto aL
	}
	bl = bk
	goto aC
bC:
	bi = 0
	ga = m.G1
	if ga == 2 {
		goto bE
	}
	aH = bi
	cz = bi
bF:
	gh = m.G1
	if gh == 2 {
		goto bG
	}
	cA = bi
bH:
	gp = m.G1
	if gp == 0 {
		goto bI
	}
	bj = cz
bJ:
	gr = m.G1
	cB = 0
	if base.B2i32(gr == cB)|base.B2i32(cA == cB) != 0 {
		goto bK
	}
	cC = aH
bL:
	gu = m.G1
	if gu == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gE = m.G1
	if gE == 1 {
		f = aF
		g = o
		h = aG
		i = Y
		j = Z
		k = aa
		l = 9
		goto a
	}
	bk = cE
	goto bD
bE:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 8
	ge = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(cy)))
	gg = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aH = gf
	cz = gg
	goto bF
bN:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aH
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bj
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 8
	cE = 0
	goto q
bG:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cA = gn
	goto bH
bI:
	gq = *(*int32)(unsafe.Add(a, _consts[74]))
	bj = gq
	goto bJ
bK:
	m.StepsLeft = b - 1
	gs = Fn3063(m, bj, aH)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bN
	}
	cC = gs
	goto bL
bM:
	cE = cC
	goto q
aD:
	gH = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ab = gH
	goto aE
aF:
	cF = 0
	gJ = m.G1
	if gJ == 2 {
		goto bO
	}
	aI = ab
	cH = cF
bP:
	gQ = m.G1
	if gQ == 2 {
		goto bQ
	}
	cI = cF
bR:
	gX = m.G1
	if gX == 0 {
		goto bS
	}
	bm = cH
bT:
	gZ = m.G1
	cJ = 0
	if base.B2i32(gZ == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bU
	}
	cK = aI
bV:
	g2 = m.G1
	if g2 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hc = m.G1
	if hc == 1 {
		f = ab
		g = o
		h = bl
		i = Y
		j = Z
		k = aa
		l = 10
		goto a
	}
	aJ = cM
	goto aG
bO:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 8
	gN = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(cG)))
	gP = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aI = gO
	cH = gP
	goto bP
bX:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = 0
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aI
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bm
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 8
	cM = 0
	goto r
bQ:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	cI = gW
	goto bR
bS:
	gY = *(*int32)(unsafe.Add(a, _consts[74]))
	bm = gY
	goto bT
bU:
	m.StepsLeft = b - 1
	g0 = Fn3063(m, bm, aI)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto bX
	}
	cK = g0
	goto bV
bW:
	cM = cK
	goto r
aH:
	cN = 0
	he = m.G1
	if he == 2 {
		goto bY
	}
	ac = o
	bo = 4683
	cO = cN
bZ:
	hm = m.G1
	if hm == 2 {
		goto b0
	}
	bp = cN
b1:
	ht = m.G1
	if ht == 0 {
		goto b2
	}
	bq = bo
	br = cO
b3:
	hv = m.G1
	cP = 0
	if base.B2i32(hv == cP)|base.B2i32(bp == cP) != 0 {
		goto b4
	}
	bs = ac
b5:
	hy = m.G1
	if hy != 0 {
		goto b6
	}
	bt = base.B2i32(bs == 0)
b7:
	hz = m.G1
	if hz == 0 {
		goto b8
	}
	bu = bt
b9:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(bp == 1) != 0 {
		goto ca
	}
cb:
	hD = m.G1
	if hD == 0 {
		goto cc
	}
cd:
	hE = m.G1
	if hE == 0 {
		goto ce
	}
s:
	hO = m.G1
	if hO == 1 {
		f = ab
		g = o
		h = aJ
		i = Y
		j = Z
		k = aa
		l = 11
		goto a
	}
	goto aI
bY:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bn)))
	hk = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ac = hj
	bo = hk
	cO = hl
	goto bZ
t:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = cS
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cR
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = br
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	goto s
b0:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bp = hs
	goto b1
b2:
	hu = m.G0
	G = hu - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	bq = G + 4
	br = G
	goto b3
b4:
	m.StepsLeft = b - 1
	hw = Fn7482(m, ac, 2616, bq)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		cR = ac
		cS = 0
		goto t
	}
	bs = hw
	goto b5
b6:
	bt = bs
	goto b7
b8:
	if bt != 0 {
		goto cd
	}
	hA = *(*int32)(unsafe.Add(a, _consts[62]))
	bu = hA
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3993(m, bu, 16841846, 0)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hC = m.G1
	if hC == cQ {
		cR = bu
		cS = cQ
		goto t
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	m.G0 = br + 16
	goto s
aJ:
	hQ = *(*int32)(unsafe.Add(a, uint32(o+20)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if !(5 <= uint32(hR)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, hQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, o)
	a = m.M
	b = m.StepsLeft
	goto aK
aM:
	m.G0 = K + 16
	m.StepsLeft = b
	return bw
aO:
	cZ = 1
	m.StepsLeft = b - 1
	Fn8601(m, bx, 0, cZ)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == cZ {
		f = bx
		g = cU
		h = cV
		i = cW
		j = cX
		k = cY
		l = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8638(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cm, cn, co, cp, cq, s, cr, cs, ct, cu, cv, cw, d, a6, a7 int32
	var aG, K, a8, cx, cy, cz, cA, cB, cC, cD, o, cE, cF, a9, ba, g int32
	var Y, h, cG, e, cH, bb, p, cI, L, bc, bd, be, bf, bg, i, N int32
	var bh, aH, O, cJ, Z, cK, aI, aJ, bi, bj, aK, t, cL, bk, aL, cM int32
	var cN, cO, cP, cQ, bl, cR, cS, bm, bn, cT, cU, cV, cW, cX, cY, cZ int32
	var bo, c0, c1, bp, c2, aa, ab, c3, c4, bq, ac, c5, br, c6, c7, bs int32
	var aM, c8, c9, da, db, dc, dd, de, bt, df, dg, dh, bu, di, j, dj int32
	var dk, bv, dl, bw, u, ad, dm, ae, dn, do, af, P, Q, dp, dq, bx int32
	var dr, ag, ds, by, dt, bz, bA, ah, v, ai, aj, bB, du, bC, aN, aO int32
	var aP, ak, al, dv, q, aQ, aR, aS, bD, bE, aT, bF, bG, bH, dw, w int32
	var x, R, S, T, dx, bI, bJ, am, y, c, l, n, dy, aU, dz, bK int32
	var aV, dA, aW, dB, dC, dD, dE, dF, bL, dG, dH, bM, bN, dI, dJ, dK int32
	var dL, dM, dN, dO, bO, dP, dQ, bP, dR, an, ao, dS, dT, bQ, ap, dU int32
	var bR, dV, dW, bS, aX, dX, dY, dZ, d0, d1, d2, d3, bT, d4, d5, d6 int32
	var bU, d7, k, d8, d9, ea, eb, bV, z, aq, ec, ar, ed, ee, as, U int32
	var V, ef, eg, eh, at, ei, bW, ej, bX, bY, A, au, av, aw, ek, bZ int32
	var b0, b1, b2, ax, aY, ay, az, aA, el, b3, em, f, aZ, en, b4, a0 int32
	var eo, a1, ep, eq, er, es, et, b5, eu, ev, b6, b7, ew, ex, ey, ez int32
	var eA, eB, eC, b8, eD, eE, b9, eF, aB, aC, eG, eH, ca, aD, eI, cb int32
	var eJ, eK, cc, a2, eL, eM, eN, eO, eP, eQ, eR, cd, eS, eT, eU, ce int32
	var eV, B, eW, eX, eY, eZ, cf, C, a3, e0, cg, e1, aE, a4, a5, e2 int32
	var e3, e4, ch, e5, e6, ci, W, cj, e7, ck, aF, e8, e9, cl, X, fa int32
	var D, E, F, G, H, I, fb, fc, fd, fe, ff, fg, J, fh, fi, fj int32
	r = 0
	cm = m.G1
	if cm == 2 {
		goto t
	}
	d = l0
	a6 = r
	a7 = r
	aG = r
	K = r
	a8 = r
u:
	cx = m.G1
	if cx == 2 {
		goto v
	}
	o = r
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	g = a6
	Y = a7
	h = a8
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	be = Y
	bf = aG
	bg = K
A:
	i = d
	N = g
	bh = be
	aH = bf
	O = bg
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ != 0 {
		goto C
	}
	Z = base.B2i32(N&65536 == 0)
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	aK = Z
	t = aH
F:
	cL = m.G1
	bk = 0
	if base.B2i32(cL == bk)|base.B2i32(o == bk) != 0 {
		goto G
	}
	j = N
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	u = aK
	ad = O
J:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	af = j
	P = t
	Q = ad
L:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(o == 1) != 0 {
		goto M
	}
	ag = af
N:
	ds = m.G1
	if ds == 0 {
		goto O
	}
	bz = ag
	bA = u
P:
	ah = bz
	v = bA
	ai = P
	aj = Q
d:
	if v != 0 {
		goto Q
	}
	bB = i + 16
R:
	du = m.G1
	if du != 0 {
		goto S
	}
	bC = bB
T:
	aN = ah
	aO = v
	aP = ai
	ak = aj
	al = bC
h:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	aT = al
	bF = aN
	bG = aO
	bH = aP
V:
	dw = m.G1
	if dw == 0 {
		X = aT
		goto b
	}
	w = aT
	x = bF
	R = bG
	S = bH
	T = ak
c:
	dx = m.G1
	if dx == 0 {
		goto W
	}
	bI = R
	bJ = S
X:
	am = w
	y = x
	c = bI
	l = bJ
	n = T
e:
	dy = m.G1
	if dy != 0 {
		goto Y
	}
	aU = base.B2i32(l&65536 == 0)
Z:
	dz = m.G1
	if dz == 0 {
		goto aa
	}
	aV = aU
ab:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 2) != 0 {
		goto ac
	}
	k = y
ad:
	d8 = m.G1
	if d8 == 0 {
		goto ae
	}
	z = aV
	aq = l
af:
	ec = m.G1
	if ec == 0 {
		goto ag
	}
	as = k
	U = aq
	V = n
ah:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(o == 3) != 0 {
		goto ai
	}
	at = as
aj:
	ei = m.G1
	if ei == 0 {
		goto ak
	}
	bX = z
	bY = at
al:
	A = bX
	au = bY
	av = U
	aw = V
f:
	ek = m.G1
	if ek != 0 {
		goto am
	}
	bZ = c + 16
	if A != 0 {
		goto an
	}
	b0 = bZ
ao:
	b1 = bZ
	b2 = b0
ap:
	ax = au
	aY = b1
	ay = av
	az = aw
	aA = b2
i:
	el = m.G1
	if el == 0 {
		goto aq
	}
	f = aA
	aZ = aY
ar:
	en = m.G1
	if en == 0 {
		goto as
	}
	a0 = aZ
at:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 4) != 0 {
		goto au
	}
	B = ax
av:
	eW = m.G1
	if eW == 0 {
		goto aw
	}
	C = a0
	a3 = ay
ax:
	e0 = m.G1
	if e0 == 0 {
		goto ay
	}
	aE = B
	a4 = a3
	a5 = az
az:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(o == 5) != 0 {
		goto aA
	}
	ch = aE
aB:
	e5 = m.G1
	if e5 == 0 {
		goto aC
	}
	ci = C
aD:
	W = ci
g:
	if W != 0 {
		goto aE
	}
	cj = f + 16
aF:
	e7 = m.G1
	if e7 != 0 {
		goto aG
	}
	ck = cj
aH:
	aF = ck
j:
	e8 = m.G1
	if e8 == 0 {
		goto aI
	}
	cl = aF
aJ:
	X = cl
b:
	fa = m.G1
	if fa == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = cr
	a6 = cw
	a7 = cs
	aG = ct
	K = cu
	a8 = cv
	goto u
a:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = I
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = D
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = h
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 24
	m.StepsLeft = b
	return 0
v:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	o = cD
	goto w
x:
	cF = m.G0
	a9 = cF - 16
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	g = ba
	Y = base.B2i32(ba&31 != 28)
	h = a9
	goto y
z:
	if Y != 0 {
		w = d
		x = g
		R = Y
		S = aG
		T = K
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cH = base.B2i32(e == 0)
	if e == 0 {
		w = d
		x = g
		R = e
		S = cH
		T = K
		goto c
	}
	bb = e & 3
	if bb != 0 {
		w = d
		x = g
		R = e
		S = bb
		T = K
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = base.B2i32(p&8223 != 8195)
	if p&8223 != 8195 {
		w = d
		x = g
		R = e
		S = p
		T = cI
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if L == 0 {
		am = d
		y = g
		c = e
		l = p
		n = L
		goto e
	}
	if L&3 != 0 {
		am = d
		y = g
		c = e
		l = p
		n = L
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = base.B2i32(bc&31 != 3)
	if bc&31 != 3 {
		am = d
		y = g
		c = e
		l = p
		n = bd
		goto e
	}
	be = e
	bf = p
	bg = bd
	goto A
C:
	Z = bh
	goto D
E:
	if Z == 0 {
		goto aL
	}
	bi = Z
	bj = aH
aM:
	aN = N
	aO = bi
	aP = bj
	ak = O
	al = i + 16
	goto h
aN:
	aK = aJ
	t = aI
	goto F
aL:
	aI = i + 96
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		goto aN
	}
	bi = aJ
	bj = aI
	goto aM
G:
	aL = 0
	cM = m.G1
	if cM == 2 {
		goto aO
	}
	bm = aL
	bn = aL
aP:
	cT = m.G1
	if cT == 2 {
		goto aQ
	}
	bo = aL
aR:
	c0 = m.G1
	if c0 == 0 {
		goto aS
	}
	aa = bm
	ab = bn
aT:
	c3 = m.G1
	if c3 == 0 {
		goto aU
	}
	ac = aa
aV:
	c5 = m.G1
	br = 0
	if base.B2i32(c5 == br)|base.B2i32(bo == br) != 0 {
		goto aW
	}
	bs = ac
aX:
	aM = bs
k:
	c8 = m.G1
	if c8 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	di = m.G1
	if di == 1 {
		D = i
		E = N
		F = aK
		G = t
		H = O
		I = 0
		goto a
	}
	j = bu
	goto H
aO:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bl)))
	cS = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = cR
	bn = cS
	goto aP
aZ:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ac
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ab
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bu = 0
	goto l
aQ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bo = cZ
	goto aR
aS:
	c1 = m.G0
	bp = c1 - 16
	m.G0 = bp
	c2 = *(*int32)(unsafe.Add(a, _consts[96]))
	aa = c2
	ab = bp
	goto aT
aU:
	if aa == 0 {
		goto a0
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[97]))
	if c4 == 0 {
		aM = aa
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bq
	ac = bq
	goto aV
a0:
	aM = 18709248
	goto k
aW:
	m.StepsLeft = b - 1
	c6 = Fn8865(m, ac)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aZ
	}
	bs = c6
	goto aX
aY:
	m.G0 = ab + 16
	bu = aM
	goto l
I:
	if j == 0 {
		goto m
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if dk != 0 {
		goto m
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if bv == 0 {
		aN = j
		aO = bv
		aP = t
		ak = O
		al = i + 16
		goto h
	}
m:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bw = 0
	u = bw
	ad = base.B2i32(dl&1 == bw)
	goto J
K:
	if ad != 0 {
		ah = j
		v = u
		ai = t
		aj = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	dn = base.B2i32(ae == 0)
	if ae == 0 {
		ah = j
		v = u
		ai = ae
		aj = dn
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	af = do
	P = ae
	Q = h + 4
	goto L
M:
	m.StepsLeft = b - 1
	dq = Fn7464(m, P, af, Q)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dr = m.G1
	if dr == bx {
		D = i
		E = af
		F = u
		G = P
		H = Q
		I = bx
		goto a
	}
	ag = dq
	goto N
O:
	by = base.B2i32(ag == 0)
	if ag == 0 {
		ah = by
		v = u
		ai = P
		aj = Q
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bz = by
	bA = dt
	goto P
Q:
	bB = v
	goto R
S:
	bC = i
	goto T
U:
	q = *(*int32)(unsafe.Add(a, uint32(al+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aQ&31 != 28 {
		X = q
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aR == 0 {
		X = q
		goto b
	}
	aS = aR & 3
	if aS != 0 {
		X = q
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aR)))
	bE = base.B2i32(bD&8223 == 8195)
	if bD&8223 == 8195 {
		i = q
		N = aQ
		bh = bE
		aH = aS
		O = ak
		goto B
	}
	aT = q
	bF = aQ
	bG = bE
	bH = aS
	goto V
W:
	bI = w
	bJ = x
	goto X
Y:
	aU = am
	goto Z
aa:
	if aU == 0 {
		goto a1
	}
a2:
	ax = y
	aY = c
	ay = l
	az = n
	aA = c + 16
	goto i
a3:
	aV = bK
	goto ab
a1:
	bK = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bK != 0 {
		goto a3
	}
	goto a2
ac:
	aW = 0
	dB = m.G1
	if dB == 2 {
		goto a4
	}
	bM = aW
	bN = aW
a5:
	dI = m.G1
	if dI == 2 {
		goto a6
	}
	bO = aW
a7:
	dP = m.G1
	if dP == 0 {
		goto a8
	}
	an = bM
	ao = bN
a9:
	dS = m.G1
	if dS == 0 {
		goto ba
	}
	ap = an
bb:
	dU = m.G1
	bR = 0
	if base.B2i32(dU == bR)|base.B2i32(bO == bR) != 0 {
		goto bc
	}
	bS = ap
bd:
	aX = bS
n:
	dX = m.G1
	if dX == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d7 = m.G1
	if d7 == 1 {
		D = aV
		E = y
		F = c
		G = l
		H = n
		I = 2
		goto a
	}
	k = bU
	goto ad
a4:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bL)))
	dH = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = dG
	bN = dH
	goto a5
bf:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = ao
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bU = 0
	goto o
a6:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bO = dO
	goto a7
a8:
	dQ = m.G0
	bP = dQ - 16
	m.G0 = bP
	dR = *(*int32)(unsafe.Add(a, _consts[96]))
	an = dR
	ao = bP
	goto a9
ba:
	if an == 0 {
		goto bg
	}
	dT = *(*int32)(unsafe.Add(a, _consts[97]))
	if dT == 0 {
		aX = an
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bQ
	ap = bQ
	goto bb
bg:
	aX = 18709248
	goto n
bc:
	m.StepsLeft = b - 1
	dV = Fn8865(m, ap)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto bf
	}
	bS = dV
	goto bd
be:
	m.G0 = ao + 16
	bU = aX
	goto o
ae:
	if k == 0 {
		goto p
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if d9 != 0 {
		goto p
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if ea == 0 {
		ax = k
		aY = c
		ay = l
		az = n
		aA = c + 16
		goto i
	}
p:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bV = 0
	z = bV
	aq = base.B2i32(eb&1 == bV)
	goto af
ag:
	if aq != 0 {
		A = z
		au = k
		av = aq
		aw = n
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+96)))
	ed = base.B2i32(ar == 0)
	if ar == 0 {
		A = z
		au = k
		av = ar
		aw = ed
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	as = ee
	U = ar
	V = h + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	eg = Fn7464(m, U, as, V)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		D = z
		E = as
		F = c
		G = U
		H = V
		I = 3
		goto a
	}
	at = eg
	goto aj
ak:
	bW = base.B2i32(at == 0)
	if at == 0 {
		A = z
		au = bW
		av = U
		aw = V
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = ej
	bY = bW
	goto al
am:
	b1 = c
	b2 = A
	goto ap
an:
	b0 = A
	goto ao
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(aA+44)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+2)))
	f = b3
	aZ = base.B2i32(em&1 == 0)
	goto ar
as:
	if aZ == 0 {
		goto bh
	}
bi:
	aF = f + 16
	goto j
bj:
	a0 = b4
	goto at
bh:
	b4 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if b4 != 0 {
		goto bj
	}
	goto bi
au:
	a1 = 0
	ep = m.G1
	if ep == 2 {
		goto bk
	}
	b6 = a1
	b7 = a1
bl:
	ew = m.G1
	if ew == 2 {
		goto bm
	}
	b8 = a1
bn:
	eD = m.G1
	if eD == 0 {
		goto bo
	}
	aB = b6
	aC = b7
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	aD = aB
br:
	eI = m.G1
	cb = 0
	if base.B2i32(eI == cb)|base.B2i32(b8 == cb) != 0 {
		goto bs
	}
	cc = aD
bt:
	a2 = cc
q:
	eL = m.G1
	if eL == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eV = m.G1
	if eV == 1 {
		D = f
		E = ax
		F = a0
		G = ay
		H = az
		I = 4
		goto a
	}
	B = ce
	goto av
bk:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	ev = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = eu
	b7 = ev
	goto bl
bv:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aD
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aC
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	ce = 0
	goto r
bm:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	b8 = eC
	goto bn
bo:
	eE = m.G0
	b9 = eE - 16
	m.G0 = b9
	eF = *(*int32)(unsafe.Add(a, _consts[96]))
	aB = eF
	aC = b9
	goto bp
bq:
	if aB == 0 {
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, _consts[97]))
	if eH == 0 {
		a2 = aB
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = ca
	aD = ca
	goto br
bw:
	a2 = 18709248
	goto q
bs:
	m.StepsLeft = b - 1
	eJ = Fn8865(m, aD)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bv
	}
	cc = eJ
	goto bt
bu:
	m.G0 = aC + 16
	ce = a2
	goto r
aw:
	if B == 0 {
		goto s
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if eX != 0 {
		goto s
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if eY == 0 {
		aF = f + 16
		goto j
	}
s:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cf = 0
	C = cf
	a3 = base.B2i32(eZ&1 == cf)
	goto ax
ay:
	if a3 != 0 {
		W = C
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if cg == 0 {
		W = C
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = e1
	a4 = cg
	a5 = h + 12
	goto az
aA:
	m.StepsLeft = b - 1
	e3 = Fn7464(m, a4, aE, a5)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		D = f
		E = aE
		F = C
		G = a4
		H = a5
		I = 5
		goto a
	}
	ch = e3
	goto aB
aC:
	if ch == 0 {
		W = C
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ci = e6
	goto aD
aE:
	cj = W
	goto aF
aG:
	ck = f
	goto aH
aI:
	e9 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	cl = e9
	goto aJ
aK:
	m.G0 = h + 16
	m.StepsLeft = b
	return X
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, bD, bE, e int32
	var b, I, ay, P, az, k, g, bF, bG, bH, bI, bJ, bK, bL, p, bM int32
	var bN, aA, Q, l, bO, aB, R, aC, aj, S, bP, aD, ak, bQ, aE, al int32
	var bR, bS, bT, bU, bV, aF, bW, bX, aG, aH, bY, bZ, b0, b1, b2, b3 int32
	var b4, aI, b5, b6, aJ, b7, T, U, b8, b9, aK, V, ca, aL, cb, cc int32
	var aM, am, cd, ce, cf, cg, ch, ci, cj, aN, ck, cl, cm, aO, cn, i int32
	var co, cp, cq, cr, aP, u, W, cs, an, ct, X, J, K, cu, cv, aQ int32
	var cw, Y, cx, aR, cy, aS, aT, v, Z, aa, ab, cz, aU, aV, aW, aX int32
	var ac, w, x, ad, cA, aY, cB, n, cC, aZ, a0, cD, a1, a2, a3, a4 int32
	var d, q, r, s, h, cE, a5, a6, cF, L, ao, a7, cG, cH, cI, cJ int32
	var y, z, cK, cL, cM, ap, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, f, a8, a9, cZ, c0, ba, c1, aq, N, c2, c3, ae, c4, c5 int32
	var O, c6, bb, c7, c8, c9, da, db, dc, dd, de, af, df, dg, dh, di int32
	var dj, dk, dl, dm, bc, bd, dn, do, be, dp, dq, dr, ds, dt, du, bf int32
	var dv, dw, dx, dy, dz, bg, dA, ar, dB, ag, dC, dD, dE, bh, dF, as int32
	var bi, dG, at, dH, dI, dJ, dK, dL, au, dM, dN, dO, ah, bj, bk, dP int32
	var dQ, dR, dS, dT, dU, dV, av, dW, dX, bl, bm, dY, ai, A, dZ, bn int32
	var d0, d1, aw, d2, d3, d4, d5, bo, d6, d7, bp, bq, d8, d9, ea, eb int32
	var ec, ed, ax, ee, ef, eg, eh, ei, ej, br, ek, el, em, B, C, D int32
	var E, F, G, H, en, eo, ep, eq, er, es, o, et, eu, ev int32
	t = 0
	bs = m.G1
	if bs == 2 {
		goto n
	}
	e = l0
	b = l1
	I = l2
	ay = t
	P = t
	az = t
	k = t
	g = t
o:
	bF = m.G1
	if bF == 2 {
		goto p
	}
	p = t
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	Q = ay
	l = az
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aj = Q
	S = P
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	ak = aj
w:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(p == aE) != 0 {
		goto x
	}
	i = S
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	u = ak
	W = k
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	X = i
	J = W
	K = g
C:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
	Y = X
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	aS = u
	aT = Y
G:
	v = aS
	Z = aT
	aa = J
	ab = K
f:
	cz = m.G1
	if cz != 0 {
		goto H
	}
	aU = b + 16
	if v != 0 {
		goto I
	}
	aV = aU
J:
	aW = aU
	aX = aV
K:
	ac = aW
	w = aa
	x = ab
	ad = aX
g:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	a2 = b
	a3 = ad
	a4 = ac
M:
	d = a2
	q = a3
	r = a4
	s = w
	h = x
b:
	cE = m.G1
	if cE == 0 {
		goto N
	}
	L = q
	ao = r
	a7 = s
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	y = ao
	z = a7
Q:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
	ap = L
S:
	cN = m.G1
	if cN == 0 {
		goto T
	}
	aq = d
	N = ap
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	ae = aq
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
	O = ae
Y:
	c6 = m.G1
	if O != 0 {
		goto Z
	}
	bb = 1
aa:
	if bb != 0 {
		goto ab
	}
	ag = O
ac:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(p == 4) != 0 {
		goto ad
	}
	bh = e
ae:
	dF = m.G1
	if dF == 0 {
		goto e
	}
	as = bh
	bi = ag
af:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(p == 5) != 0 {
		goto ag
	}
e:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
d:
	em = m.G1
	if em == 0 {
		goto ai
	}
aj:
	m.StepsLeft = c
	return
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 32
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bx
	b = bE
	I = by
	ay = bz
	P = bA
	az = bB
	k = bC
	g = bD
	goto o
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = H
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = G
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 32
	m.StepsLeft = c
	return
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	p = bL
	goto q
r:
	bN = m.G0
	aA = bN - 16
	m.G0 = aA
	Q = base.B2i32(b == 0)
	l = aA
	goto s
t:
	if Q != 0 {
		d = b
		q = Q
		r = P
		s = k
		h = g
		goto b
	}
	aB = b & 3
	if aB != 0 {
		d = b
		q = aB
		r = P
		s = k
		h = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = base.B2i32(R&31 != 28)
	if R&31 != 28 {
		d = b
		q = R
		r = aC
		s = k
		h = g
		goto b
	}
	aj = base.B2i32(R&65536 == 0)
	S = aC
	goto u
v:
	if aj == 0 {
		goto ak
	}
al:
	ac = S
	w = k
	x = g
	ad = b + 16
	goto g
am:
	ak = aD
	goto w
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aD != 0 {
		goto am
	}
	goto al
x:
	al = 0
	bR = m.G1
	if bR == 2 {
		goto an
	}
	aG = al
	aH = al
ao:
	bY = m.G1
	if bY == 2 {
		goto ap
	}
	aI = al
aq:
	b5 = m.G1
	if b5 == 0 {
		goto ar
	}
	T = aG
	U = aH
as:
	b8 = m.G1
	if b8 == 0 {
		goto at
	}
	V = T
au:
	ca = m.G1
	aL = 0
	if base.B2i32(ca == aL)|base.B2i32(aI == aL) != 0 {
		goto av
	}
	aM = V
aw:
	am = aM
h:
	cd = m.G1
	if cd == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cn = m.G1
	if cn == 1 {
		B = e
		C = b
		D = ak
		E = S
		F = k
		G = g
		H = 0
		goto c
	}
	i = aO
	goto y
an:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aF)))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = bW
	aH = bX
	goto ao
ay:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = U
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aO = 0
	goto i
ap:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto aq
ar:
	b6 = m.G0
	aJ = b6 - 16
	m.G0 = aJ
	b7 = *(*int32)(unsafe.Add(a, _consts[96]))
	T = b7
	U = aJ
	goto as
at:
	if T == 0 {
		goto az
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[97]))
	if b9 == 0 {
		am = T
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	V = aK
	goto au
az:
	am = 18709248
	goto h
av:
	m.StepsLeft = c - 1
	cb = Fn8865(m, V)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ay
	}
	aM = cb
	goto aw
ax:
	m.G0 = U + 16
	aO = am
	goto i
z:
	if i == 0 {
		goto j
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if cp != 0 {
		goto j
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if cq == 0 {
		ac = i
		w = k
		x = g
		ad = b + 16
		goto g
	}
j:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aP = 0
	u = aP
	W = base.B2i32(cr&1 == aP)
	goto A
B:
	if W != 0 {
		v = u
		Z = i
		aa = W
		ab = g
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if an == 0 {
		v = u
		Z = i
		aa = an
		ab = g
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	X = ct
	J = an
	K = l + 8
	goto C
D:
	m.StepsLeft = c - 1
	cv = Fn7464(m, J, X, K)
	a = m.M
	c = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		B = e
		C = b
		D = u
		E = X
		F = J
		G = K
		H = aQ
		goto c
	}
	Y = cv
	goto E
F:
	aR = base.B2i32(Y == 0)
	if Y == 0 {
		v = u
		Z = aR
		aa = J
		ab = K
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = cy
	aT = aR
	goto G
H:
	aW = Z
	aX = v
	goto K
I:
	aV = v
	goto J
L:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+78))))
	cB = base.B2i32(aY&4 == 0)
	if aY&4 == 0 {
		d = b
		q = cB
		r = ac
		s = w
		h = x
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cC = base.B2i32(n == 0)
	if n == 0 {
		d = b
		q = n
		r = cC
		s = w
		h = x
		goto b
	}
	aZ = n & 3
	if aZ != 0 {
		d = b
		q = n
		r = aZ
		s = w
		h = x
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = base.B2i32(a0&31 == 2)
	if a0&31 == 2 {
		goto aA
	}
	a1 = b
aB:
	a2 = a1
	a3 = n
	a4 = cD
	goto M
aA:
	a1 = n
	goto aB
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	cF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = a5
	ao = base.B2i32(a6 != cF)
	a7 = a6
	goto O
P:
	if ao != 0 {
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cH&16 == 0 {
		goto aC
	}
aD:
	cJ = *(*int32)(unsafe.Add(a, _consts[98]))
	y = cJ
	z = l + 4
	goto Q
aC:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if (cI&15-1)&-9 != 0 {
		goto d
	}
	goto aD
R:
	m.StepsLeft = c - 1
	cL = Fn7464(m, y, L, z)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		B = e
		C = d
		D = L
		E = y
		F = z
		G = h
		H = 2
		goto c
	}
	ap = cL
	goto S
T:
	if ap == 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == cO {
		f = 8193
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	if d == cP {
		f = 8194
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[69]))
	if d == cQ {
		f = 8196
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, _consts[74]))
	if d == cR {
		f = 8200
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[99]))
	if d == cS {
		f = 8208
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[100]))
	if d == cT {
		f = 8256
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[101]))
	if d == cU {
		f = 8448
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, _consts[102]))
	if d == cV {
		f = 8704
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[103]))
	if d == cW {
		f = 9216
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, _consts[104]))
	if d == cX {
		f = 10240
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[61]))
	if cY != d {
		goto d
	}
	f = 12288
a:
	a8 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a8 != 0 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	cZ = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	ba = c0
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(ba+312)))
	aq = base.B2i32(c1 == 2)
	N = f
	goto U
aE:
	ba = a8
	goto aF
V:
	if aq != 0 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[105]))
	if base.B2i32(int32(uint32(c3)>>3)&1 == 0) == 0 {
		goto e
	}
	ae = base.B2i32(I == 0)
	goto W
X:
	if ae != 0 {
		as = e
		bi = ae
		goto af
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	O = c5
	goto Y
Z:
	bb = c6
	goto aa
ab:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(p == 3) != 0 {
		goto aG
	}
	ar = O
aH:
	dB = m.G1
	if dB == 0 {
		goto aI
	}
aJ:
	ag = ar
	goto ac
aG:
	c8 = m.G1
	if c8 == 2 {
		goto aK
	}
	af = 1
aL:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aM
	}
	bc = 0
aN:
	if base.B2i32(df == 0)|base.B2i32(bc == 0) != 0 {
		goto aO
	}
	be = af
aP:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dA = m.G1
	if dA == 1 {
		B = e
		C = O
		D = N
		E = y
		F = z
		G = h
		H = 3
		goto c
	}
	ar = bg
	goto aH
aK:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	af = de
	goto aL
aR:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bd
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bf
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = af
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bf
	bg = 0
	goto k
aM:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bc = dm
	goto aN
aO:
	bd = 0
	m.StepsLeft = c - 1
	dn = Fn3063(m, bd, af)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aR
	}
	be = dn
	goto aP
aQ:
	bg = be
	goto k
aI:
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	goto aJ
ad:
	m.StepsLeft = c - 1
	dD = Fn3077(m, ag, e)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		B = e
		C = ag
		D = N
		E = y
		F = z
		G = h
		H = 4
		goto c
	}
	bh = dD
	goto ae
ag:
	at = 0
	dH = m.G1
	if dH == 2 {
		goto aS
	}
	ah = as
	bj = at
	bk = at
aT:
	dP = m.G1
	if dP == 2 {
		goto aU
	}
	av = at
aV:
	dW = m.G1
	if dW == 0 {
		goto aW
	}
	ai = bj
	A = bk
aX:
	dZ = m.G1
	bn = 0
	if base.B2i32(dZ == bn)|base.B2i32(av == bn) != 0 {
		goto aY
	}
	aw = ai
aZ:
	d2 = m.G1
	if d2 == 0 {
		goto a0
	}
a1:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(av == 1) != 0 {
		goto a2
	}
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
l:
	eh = m.G1
	if eh == 1 {
		B = as
		C = bi
		D = N
		E = y
		F = z
		G = h
		H = 5
		goto c
	}
	goto e
aS:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	dN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ah = dM
	bj = dO
	bk = dN
	goto aT
m:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ah
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bp
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto l
aU:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	av = dV
	goto aV
aW:
	dX = m.G0
	bl = 16
	bm = dX - bl
	m.G0 = bm
	dY = *(*int32)(unsafe.Add(a, uint32(ah+bl)))
	ai = dY
	A = bm
	goto aX
aY:
	m.StepsLeft = c - 1
	d0 = Fn8439(m, ai)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bp = ai
		bq = 0
		goto m
	}
	aw = d0
	goto aZ
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	m.StepsLeft = c - 1
	d4 = Fn7947(m, d3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	goto a1
a2:
	m.StepsLeft = c - 1
	Fn4004(m, 3, 16806055, A)
	a = m.M
	c = m.StepsLeft
	bo = 1
	d6 = m.G1
	if d6 == bo {
		bp = aw
		bq = bo
		goto m
	}
	goto a3
a4:
	m.G0 = A + 16
	goto l
ah:
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = ej << 1
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[106]))))
	el = N | ek
	*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[106]))) = uint16(el)
	goto d
ai:
	m.G0 = l + 16
	goto aj
}
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, a3, c, h, o int32
	var G, p, H, a4, a5, a6, a7, a8, a9, ba, q, bb, V, I, bc, bd int32
	var be, bf, bg, W, bh, bi, X, Y, bj, bk, bl, bm, bn, bo, bp, Z int32
	var bq, br, aa, bs, t, u, bt, bu, ab, v, bv, ac, bw, bx, ad, J int32
	var by, bz, bA, bB, bC, bD, bE, ae, bF, bG, bH, af, bI, r, bJ, K int32
	var L, bK, bL, bM, bN, bO, bP, ag, bQ, bR, i, N, bS, bT, bU, bV int32
	var bW, bX, bY, O, bZ, ah, ai, b0, b1, b, b2, b3, aj, b4, b5, w int32
	var ak, al, g, P, am, b6, an, b7, b8, ao, ap, aq, b9, ca, cb, cc int32
	var cd, ce, ar, cf, cg, ch, as, ci, cj, at, Q, ck, au, R, x, l int32
	var cl, cm, cn, e, co, y, f, av, S, T, aw, ax, ay, az, aA, aB int32
	var aC, cp, z, cq, aD, cr, A, aE, s, aF, cs, ct, cu, cv, cw, cx int32
	var aG, aH, aI, cy, aJ, cz, cA, cB, cC, cD, cE, cF, aK, cG, cH, cI int32
	var cJ, cK, cL, cM, aL, cN, cO, aM, aN, U, cP, aO, aP, cQ, cR, cS int32
	var cT, cU, cV, cW, aQ, cX, cY, cZ, c0, c1, c2, c3, B, C, D, E int32
	var F, c4, c5, c6, c7, c8, c9, n, da, db, dc int32
	var aR, aS, dd int64
	j = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	c = l0
	h = l1
	o = l2
	G = j
	p = j
	H = j
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	q = j
i:
	bb = m.G1
	V = 0
	if base.B2i32(bb == V)|base.B2i32(q == V) != 0 {
		goto j
	}
	r = H
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	L = G
m:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	Q = L
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	R = h
	x = Q
	l = p
s:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
	e = R
u:
	co = m.G1
	if co == 0 {
		goto v
	}
	az = x
w:
	aA = e
	aB = az
	aC = l
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	aG = aA
	aH = aB
	aI = aC
z:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 3) != 0 {
		goto A
	}
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	m.StepsLeft = d
	return
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aY
	h = a3
	o = aZ
	G = a0
	p = a1
	H = a2
	goto g
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = F
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = E
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = d
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	q = ba
	goto i
j:
	I = 0
	bc = m.G1
	if bc == 2 {
		goto D
	}
	X = I
	Y = I
E:
	bj = m.G1
	if bj == 2 {
		goto F
	}
	Z = I
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	t = X
	u = Y
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	v = t
K:
	bv = m.G1
	ac = 0
	if base.B2i32(bv == ac)|base.B2i32(Z == ac) != 0 {
		goto L
	}
	ad = v
M:
	J = ad
b:
	by = m.G1
	if by == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		B = h
		C = G
		D = p
		E = H
		F = 0
		goto a
	}
	r = af
	goto k
D:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	bi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = bh
	Y = bi
	goto E
O:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = u
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	af = 0
	goto c
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	Z = bp
	goto G
H:
	br = m.G0
	aa = br - 16
	m.G0 = aa
	bs = *(*int32)(unsafe.Add(a, _consts[96]))
	t = bs
	u = aa
	goto I
J:
	if t == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, _consts[97]))
	if bu == 0 {
		J = t
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ab
	v = ab
	goto K
P:
	J = 18709248
	goto b
L:
	m.StepsLeft = d - 1
	bw = Fn8865(m, v)
	a = m.M
	d = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto O
	}
	ad = bw
	goto M
N:
	m.G0 = u + 16
	af = J
	goto c
l:
	K = c + 212
	*(*int32)(unsafe.Add(a, uint32(c+216))) = K
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	*(*int32)(unsafe.Add(a, uint32(K))) = K
	L = c + 188
	goto m
n:
	bL = m.G1
	if bL == 2 {
		goto Q
	}
	i = c
	N = j
R:
	bS = m.G1
	if bS == 2 {
		goto S
	}
	O = j
T:
	bZ = m.G1
	ah = 0
	if base.B2i32(bZ == ah)|base.B2i32(O == ah) != 0 {
		goto U
	}
	b = N
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	am = i
X:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(O == 1) != 0 {
		goto Y
	}
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
d:
	as = 1
	ci = m.G1
	if ci == as {
		B = h
		C = L
		D = p
		E = r
		F = as
		goto a
	}
	goto o
Q:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = bQ
	N = bR
	goto R
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aq
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	goto d
S:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	O = bY
	goto T
U:
	ai = 1
	m.StepsLeft = d - 1
	b0 = Fn4475(m, ai, 114992)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == ai {
		ao = i
		ap = N
		aq = 0
		goto e
	}
	b = b0
	goto V
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aj = b3 + 280
	aR = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))))
	b5 = b4&228 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = w
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = b + 114940
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = b + 49404
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = w
	*(*int32)(unsafe.Add(a, uint32(i+240))) = b
	ak = b + 48
	*(*int32)(unsafe.Add(a, uint32(i+24))) = ak
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = uint8(al)
	m.StepsLeft = d - 1
	g = Fn9850(m, al, 12)
	a = m.M
	d = m.StepsLeft
	if g == 0 {
		am = g
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[114]))
	if P != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[114])) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = g
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = g
	goto ac
Y:
	m.StepsLeft = d - 1
	Fn4452(m)
	a = m.M
	d = m.StepsLeft
	an = 1
	b7 = m.G1
	if b7 == an {
		ao = am
		ap = b
		aq = an
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	at = c + 244
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967298
	Q = at
	goto q
r:
	if h != 0 {
		aA = h
		aB = Q
		aC = p
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	R = o + 4840
	x = au
	l = int32(uint32(au) >> 2)
	goto s
t:
	m.StepsLeft = d - 1
	cm = Fn4537(m, l, 4)
	a = m.M
	d = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		B = R
		C = x
		D = l
		E = r
		F = 2
		goto a
	}
	e = cm
	goto u
v:
	y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	f = x&-4 + e
	*(*int32)(unsafe.Add(a, uint32(y+8))) = f
	*(*int32)(unsafe.Add(a, uint32(y+4))) = l
	av = 28
	S = f - av
	if uint32(S) <= uint32(e+av) {
		aG = e
		aH = f
		aI = l
		goto z
	}
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = aS
	T = 8
	aw = e + T
	*(*int32)(unsafe.Add(a, uint32(aw))) = 2040070307
	*(*int64)(unsafe.Add(a, uint32(f-T))) = aS
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	ay = 12
	*(*int32)(unsafe.Add(a, uint32(f-ay))) = aw
	*(*int32)(unsafe.Add(a, uint32(f-20))) = ax
	*(*int32)(unsafe.Add(a, uint32(f-24))) = e + ay
	*(*int32)(unsafe.Add(a, uint32(f-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(y+T))) = S
	az = f
	goto w
y:
	z = c + 160
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aD = 252
	cr = cq & aD
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cr)
	A = 2
	*(*int32)(unsafe.Add(a, uint32(c+aD))) = A
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c+156))) = aE
	*(*int32)(unsafe.Add(a, uint32(c+144))) = A
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 10
	s = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(s+76))) = A
	*(*int32)(unsafe.Add(a, uint32(s+68))) = aE
	*(*int32)(unsafe.Add(a, uint32(s+60))) = A
	*(*int64)(unsafe.Add(a, uint32(s+52))) = 8589934594
	aF = 8
	cs = *(*int32)(unsafe.Add(a, uint32(r+aF)))
	*(*int32)(unsafe.Add(a, uint32(c+152))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dd = *(*int64)(unsafe.Add(a, uint32(ct+aF)))
	*(*int64)(unsafe.Add(a, uint32(s+40))) = dd
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o+200))))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(c+260))) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cx = cw&191 | cu<<4&64
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cx)
	m.StepsLeft = d
	return
A:
	aJ = 0
	cz = m.G1
	if cz == 2 {
		goto ad
	}
	aK = aJ
ae:
	cG = m.G1
	if cG == 2 {
		goto af
	}
	aL = aJ
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	U = aK
ai:
	cP = m.G1
	aO = 0
	if base.B2i32(cP == aO)|base.B2i32(aL == aO) != 0 {
		goto aj
	}
ak:
	cR = m.G1
	if cR == 0 {
		goto al
	}
am:
	c2 = m.G1
	if c2 == 1 {
		B = aG
		C = aH
		D = aI
		E = r
		F = 3
		goto a
	}
	goto B
ad:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aK = cF
	goto ae
an:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aQ
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = U
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aQ
	goto am
af:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aL = cM
	goto ag
ah:
	cO = m.G0
	aM = cO - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	U = aN
	goto ai
aj:
	aP = 1
	m.StepsLeft = d - 1
	Fn8597(m, U, aP)
	a = m.M
	d = m.StepsLeft
	cQ = m.G1
	if cQ == aP {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cH, cI, cJ, cK, cL, e, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, c, ay, az, aA, i, bq, br, aB, aC, aD, V, cX, cY, cZ int32
	var c0, c1, c2, c3, l, c4, c5, W, bs, c6, I, bt, c7, aE, aF, aG int32
	var X, d, aH, Y, c8, bu, Z, c9, da, db, dc, dd, aa, de, df, dg int32
	var dh, ab, aI, aJ, aK, di, dj, dk, dl, dm, dn, do, aL, dp, dq, ac int32
	var dr, bv, bw, ds, dt, J, du, dv, dw, dx, aM, aN, aO, dy, dz, bx int32
	var dA, by, dB, bz, bA, bB, bC, bD, dC, dD, dE, dF, dG, dH, ad, dI int32
	var dJ, dK, bE, dL, n, dM, K, bF, dN, dO, bG, ae, dP, dQ, bH, bI int32
	var s, j, dR, bJ, bK, dS, t, bL, dT, bM, dU, bN, L, u, v, dV int32
	var bO, dW, dX, dY, dZ, d0, d1, d2, d3, aP, d4, d5, d6, d7, d8, d9 int32
	var ea, bP, eb, ec, aQ, bQ, af, ed, bR, ee, ef, bS, eg, eh, ei, ej int32
	var ek, el, bT, em, en, eo, ep, eq, aR, bU, er, aS, es, ag, et, ah int32
	var eu, ev, ew, ex, ey, aT, ez, eA, eB, N, bV, bW, eC, eD, eE, eF int32
	var eG, eH, eI, aU, eJ, eK, eL, ai, aV, eM, aj, eN, eO, eP, w, x int32
	var O, bX, eQ, eR, eS, bY, P, bZ, eT, ak, eU, b0, eV, eW, aW, eX int32
	var b1, aX, eY, eZ, b2, e0, b3, Q, e1, e2, b4, aY, e3, e4, b5, al int32
	var e5, b6, b7, b8, e6, e7, e8, e9, fa, fb, aZ, fc, fd, fe, b9, ff int32
	var ca, o, R, S, p, fg, cb, cc, fh, a0, fi, a1, a2, fj, fk, a3 int32
	var fl, cd, am, fm, a4, fn, an, fo, fp, fq, ce, T, fr, fs, cf, ft int32
	var ao, fu, cg, ch, fv, a5, fw, fx, fy, fz, fA, a6, fB, fC, fD, U int32
	var ci, cj, fE, fF, fG, fH, fI, fJ, fK, ck, fL, cl, fM, ap, aq, fN int32
	var cm, a7, fO, fP, q, fQ, a8, cn, fR, co, cp, fS, fT, fU, fV, fW int32
	var fX, a9, fY, fZ, f0, cq, f1, cr, cs, ba, f2, ar, f3, as, at, y int32
	var f4, bb, f5, f6, r, ct, cu, bc, bd, f7, au, f8, f9, ga, gb, gc int32
	var be, gd, ge, gf, cv, cw, cx, gg, gh, gi, gj, gk, gl, gm, cy, gn int32
	var gp, bf, bg, gq, av, bh, bi, gr, cz, gs, gt, cA, gu, gv, gw, gx int32
	var gy, gz, gA, bj, gB, gC, gD, cB, gE, bk, gF, g, h, gG, bl, cC int32
	var cD, gH, cE, gI, gJ, gK, gL, gM, aw, gN, gO, gP, gQ, bm, bn, bo int32
	var bp, gR, gS, gT, gU, gV, gW, gX, gY, cF, cG, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, ax, g8, g9, ha, hb, hc, z, A, B, C, D, E int32
	var F, G, H, hd, he, hf, hg, hh, hi, f, hj, hk, hl int32
	_ = gZ
	k = 0
	cH = m.G1
	if cH == 2 {
		goto u
	}
	c = l0
	ay = l1
	az = l2
	aA = l3
	i = l4
	bq = k
	br = k
	aB = k
	aC = k
	aD = k
	V = k
v:
	cX = m.G1
	if cX == 2 {
		goto w
	}
	l = k
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	X = aA
	d = bq
	aH = br
	Y = aC
z:
	c8 = m.G1
	bu = 0
	if base.B2i32(c8 == bu)|base.B2i32(l == bu) != 0 {
		goto A
	}
	n = aD
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	s = X
	j = aH
D:
	dR = m.G1
	if dR == 0 {
		goto E
	}
	L = aB
	u = Y
	v = V
F:
	dV = m.G1
	bO = 0
	if v&base.B2i32(dV == bO) == bO {
		goto G
	}
	ag = s
H:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	ca = ag
J:
	o = L
	R = u
	S = v
	p = ca
g:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	ao = i
L:
	fu = m.G1
	if fu|ao == 0 {
		goto M
	}
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	cr = ao
O:
	cs = p
	ba = cr
P:
	f2 = m.G1
	if f2 == 0 {
		goto Q
	}
	at = cs
	y = ba
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	bc = c
	bd = y
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	bk = bc
V:
	gF = m.G1
	if gF == 0 {
		goto W
	}
X:
	g = bk
	h = bd
a:
	gG = m.G1
	if gG == 0 {
		goto Y
	}
	cD = h
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 5) != 0 {
		goto aa
	}
ab:
	hc = m.G1
	if hc == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
u:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 44
	cL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cM
	ay = cW
	az = cN
	aA = cO
	i = cP
	bq = cQ
	br = cR
	aB = cS
	aC = cT
	aD = cU
	V = cV
	goto v
b:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = H
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 44
	m.StepsLeft = b
	return
w:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	l = c3
	goto x
y:
	c5 = m.G0
	W = c5 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = aA
	bs = 16837158
	c6 = base.B2i32(base.I32_popcnt(c) != 1)
	if base.I32_popcnt(c) != 1 {
		aE = bs
		aF = c6
		aG = aC
		goto h
	}
	I = base.I32_ctz(c)
	bt = base.B2i32(16 < uint32(I))
	if 16 < uint32(I) {
		aE = bs
		aF = I
		aG = bt
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[117])))
	aE = c7
	aF = I
	aG = bt
h:
	X = aE
	d = W
	aH = aF
	Y = aG
	goto z
A:
	Z = 0
	c9 = m.G1
	if c9 == 2 {
		goto ae
	}
	ab = X
	aI = Z
	aJ = Z
	aK = Z
af:
	di = m.G1
	if di == 2 {
		goto ag
	}
	aL = Z
ah:
	dp = m.G1
	if dp == 0 {
		goto ai
	}
	ac = ab
aj:
	dr = m.G1
	bv = 0
	if base.B2i32(dr == bv)|base.B2i32(aL == bv) != 0 {
		goto ak
	}
al:
	dt = m.G1
	if dt == 0 {
		goto am
	}
	J = ac
an:
	du = m.G1
	if du == 0 {
		goto ao
	}
	aM = aI
	aN = aJ
	aO = aK
ap:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aL == 1) != 0 {
		goto aq
	}
	by = J
ar:
	dB = m.G1
	if dB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		z = c
		A = X
		B = i
		C = aH
		D = aB
		E = Y
		F = aD
		G = V
		H = 0
		goto b
	}
	n = bE
	goto B
ae:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = de
	aI = dh
	aJ = df
	aK = dg
	goto af
j:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bD
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	bE = 0
	goto i
ag:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aL = do
	goto ah
ai:
	if ab != 0 {
		J = ab
		goto an
	}
	dq = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = dq
	goto aj
ak:
	bw = 0
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16845420, bw)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		bz = ac
		bA = aI
		bB = aJ
		bC = aK
		bD = bw
		goto j
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dv = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	dw = Fn9840(m, J)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, _consts[76]))
	aM = dw
	aN = dx
	aO = dv
	goto ap
aq:
	m.StepsLeft = b - 1
	dz = Fn7527(m, aO, J, aM, aN)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		bz = J
		bA = aM
		bB = aN
		bC = aO
		bD = bx
		goto j
	}
	by = dz
	goto ar
as:
	bE = by
	goto i
C:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	bF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	dO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bG = dN + dO<<2
	if uint32(bF) < uint32(bG) {
		goto at
	}
au:
	bI = 0
av:
	s = bI
	j = K
	goto D
at:
	ae = bF
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ&128 == 0 {
		goto ax
	}
	bH = ae + 28
	if uint32(bH) < uint32(bG) {
		ae = bH
		goto aw
	}
	goto au
ax:
	bI = ae
	goto av
E:
	if s == 0 {
		goto ay
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dS = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	t = *(*int32)(unsafe.Add(a, uint32(dS+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == bJ {
		goto k
	}
	if t&3 != 0 {
		goto k
	}
	if bL&31 == 5 {
		bN = t
		goto az
	}
k:
	if bL&8192 != 0 {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, uint32(t+20)))
	bM = dT
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dU
az:
	L = bN
	u = bK
	v = base.B2i32(c&266 == bJ)
	goto F
ay:
	o = 2
	R = Y
	S = V
	p = 0
	goto g
aA:
	bM = t + 12
	goto aB
G:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(l == 1) != 0 {
		goto aC
	}
	aS = s
aD:
	es = m.G1
	if es == 0 {
		o = L
		R = u
		S = v
		p = aS >> 1
		goto g
	}
	ag = aS
	goto H
aC:
	dX = m.G1
	if dX == 2 {
		goto aE
	}
	aP = u
aF:
	d4 = m.G1
	if d4 == 2 {
		goto aG
	}
	bP = 0
aH:
	eb = m.G1
	if eb == 0 {
		goto aI
	}
	af = aP
aJ:
	ed = m.G1
	bR = 0
	if base.B2i32(ed == bR)|base.B2i32(bP == bR) != 0 {
		goto aK
	}
	bS = af
aL:
	eg = m.G1
	if eg == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = 1
	er = m.G1
	if er == bU {
		z = c
		A = s
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = bU
		goto b
	}
	aS = aR
	goto aD
aE:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aP = d3
	goto aF
aN:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bT
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = af
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bT
	aR = 0
	goto d
aG:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bP = ea
	goto aH
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec+36)))
	if !(0 <= aQ+1073741824) {
		af = aQ
		goto aJ
	}
	bQ = 1
	aR = aQ<<(uint(bQ)%32) | bQ
	goto d
aK:
	m.StepsLeft = b - 1
	ee = Fn3269(m, af)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aN
	}
	bS = ee
	goto aL
aM:
	aR = bS
	goto d
I:
	ah = 0
	eu = m.G1
	if eu == 2 {
		goto aO
	}
	N = ag
	bV = ah
	bW = ah
aP:
	eC = m.G1
	if eC == 2 {
		goto aQ
	}
	aU = ah
aR:
	eJ = m.G1
	if eJ == 0 {
		goto aS
	}
	ai = bV
	aV = bW
aT:
	eM = m.G1
	if eM == 0 {
		goto aU
	}
	w = N
	x = ai
	O = aV
	bX = ah
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	P = x
	bZ = bX
aX:
	eT = m.G1
	if eT == 0 {
		goto aY
	}
	ak = w
aZ:
	eU = m.G1
	b0 = 0
	if base.B2i32(eU == b0)|base.B2i32(aU == b0) != 0 {
		goto a0
	}
	aW = P
a1:
	eX = m.G1
	if eX == 0 {
		Q = aW
		goto l
	}
	b1 = ak
	aX = aW
a2:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aU == 1) != 0 {
		goto a3
	}
	b3 = aX
a4:
	Q = b3
l:
	e1 = m.G1
	if e1 == 0 {
		goto a5
	}
	b4 = Q
a6:
	aY = b4
a7:
	e3 = m.G1
	if e3 == 0 {
		goto a8
	}
	b5 = aY
a9:
	al = b5
e:
	e5 = m.G1
	if e5 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		z = c
		A = ag
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = 2
		goto b
	}
	ca = b9
	goto J
aO:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 12
	ey = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	eA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	N = ez
	bV = eA
	bW = eB
	goto aP
n:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b8
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b6
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = O
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	b9 = 0
	goto m
aQ:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aU = eI
	goto aR
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(N+16)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	ai = 0
	aV = eL & 128
	goto aT
aU:
	if aV != 0 {
		al = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(N+8)))
	eN = base.B2i32(aj == 0)
	if aj == 0 {
		al = ai
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	w = eP
	x = eO
	O = aj
	bX = eN
	goto aV
aW:
	if w != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(x)))
		P = bY
		bZ = base.B2i32(bY == w)
		goto aX
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(x+84))))
	if eR&31 == 0 {
		aY = x
		goto a7
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x+36)))
	Q = eS
	goto l
aY:
	if bZ != 0 {
		b1 = w
		aX = P
		goto a2
	}
	ak = (w - P) >> 2
	goto aZ
a0:
	m.StepsLeft = b - 1
	eV = Fn5675(m, O, ak)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		b6 = ak
		b7 = P
		b8 = 0
		goto n
	}
	aW = eV
	goto a1
a3:
	m.StepsLeft = b - 1
	eZ = Fn5674(m, O, 0)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	e0 = m.G1
	if e0 == b2 {
		b6 = b1
		b7 = aX
		b8 = b2
		goto n
	}
	b3 = eZ
	goto a4
a5:
	if Q != 0 {
		al = Q
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b4 = e2
	goto a6
a8:
	e4 = *(*int32)(unsafe.Add(a, uint32(aY+36)))
	b5 = e4
	goto a9
ba:
	b9 = al
	goto m
K:
	if i == 0 {
		goto bb
	}
	T = i
bc:
	if T&3 != 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if fr&31 != 28 {
		goto o
	}
	cf = 4
bd:
	ft = *(*int32)(unsafe.Add(a, uint32(cf+T)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ft
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	ao = base.B2i32(p+1073741824 < 0)
	goto L
bb:
	cb = d + 28
	cc = d + 24
	fh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fi&2 == 0 {
		goto be
	}
	cd = a0
bf:
	am = *(*int32)(unsafe.Add(a, uint32(cd-8)))
	if am == 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	switch int32(uint32(fm)>>12)&31 - 2 {
	case 0:
		goto bg
	default:
	case 4:
		an = am
		goto f
	}
c:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ce == 0 {
		goto p
	}
	T = ce
	goto bc
f:
	if cb != 0 {
		goto bh
	}
bi:
	if cc == 0 {
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fq
	goto c
be:
	a1 = a0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1-8)))
	if a2 != 0 {
		goto bk
	}
bl:
	fk = *(*int32)(unsafe.Add(a, uint32(a1-4)))
	a3 = fk & -4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fl&2 == 0 {
		a1 = a3
		goto bj
	}
	cd = a3
	goto bf
bk:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fj&126976 == 24576 {
		an = a2
		goto f
	}
	goto bl
bg:
	a4 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if a4 == 0 {
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fn&126976 != 24576 {
		goto c
	}
	an = a4
	goto f
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+32)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = fp
	goto bi
o:
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	if fs&8223 != 8194 {
		goto p
	}
	cf = 68
	goto bd
M:
	cg = 1
	ch = p << (uint(cg) % 32)
	cs = ch
	ba = ch | cg
	goto P
N:
	a5 = 0
	fw = m.G1
	if fw == 2 {
		goto bm
	}
	U = p
	ci = a5
	cj = a5
bn:
	fE = m.G1
	if fE == 2 {
		goto bo
	}
	ck = a5
bp:
	fL = m.G1
	if fL == 0 {
		goto bq
	}
	ap = ci
	aq = cj
br:
	fN = m.G1
	cm = 0
	if base.B2i32(fN == cm)|base.B2i32(ck == cm) != 0 {
		goto bs
	}
	q = ap
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f1 = m.G1
	if f1 == 1 {
		z = c
		A = p
		B = ao
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 3
		goto b
	}
	cr = cq
	goto O
bm:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(a6)))
	fC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	U = fB
	ci = fC
	cj = fD
	goto bn
bv:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = U
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = aq
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	cq = 0
	goto q
bo:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ck = fK
	goto bp
bq:
	cl = U >> 31
	fM = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = fM
	aq = cl ^ U - cl
	goto br
bs:
	a7 = 1
	m.StepsLeft = b - 1
	fO = Fn3252(m, ap, a7, a7)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == a7 {
		goto bv
	}
	q = fO
	goto bt
bu:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8&16384 != 0 {
		goto bw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aq
	co = a8
	cp = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = cp
	if U < 0 {
		goto by
	}
bz:
	cq = q
	goto q
bw:
	cn = a8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	co = cn
	cp = aq
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(q))) = co & -8193
	goto bz
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ar == 0 {
		as = 2
		goto r
	}
	if ar&1 != 0 {
		as = ar<<8 | 14
		goto r
	}
	m.StepsLeft = b - 1
	f3 = Fn7945(m, ar)
	a = m.M
	b = m.StepsLeft
	as = f3
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	at = base.B2i32(c == 64)
	y = as
	goto R
S:
	if at != 0 {
		g = c
		h = y
		goto a
	}
	if c == 32 {
		g = c
		h = y
		goto a
	}
	if az == 0 {
		g = c
		h = y
		goto a
	}
	if o == 2 {
		g = c
		h = y
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if f6&128 != 0 {
		g = c
		h = bb
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if r == 0 {
		g = c
		h = r
		goto a
	}
	if r&3 != 0 {
		g = c
		h = r
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = base.B2i32(ct&127007 != 28698)
	if ct&127007 != 28698 {
		g = cu
		h = r
		goto a
	}
	bc = cu
	bd = r
	goto T
U:
	au = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	cv = au
	cw = au
	cx = au
bB:
	gg = m.G1
	if gg == 2 {
		goto bC
	}
	cy = au
bD:
	gn = m.G1
	if gn == 0 {
		goto bE
	}
	av = cv
	bh = cw
	bi = cx
bF:
	gr = m.G1
	cz = 0
	if base.B2i32(gr == cz)|base.B2i32(cy == cz) != 0 {
		goto bG
	}
	cA = av
bH:
	gu = m.G1
	if gu == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gE = m.G1
	if gE == 1 {
		z = bc
		A = at
		B = bd
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 4
		goto b
	}
	bk = cB
	goto V
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 12
	gc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	ge = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cv = gf
	cw = gd
	cx = ge
	goto bB
bJ:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	cB = 0
	goto s
bC:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cy = gm
	goto bD
bE:
	gp = m.G0
	bf = gp - 16
	m.G0 = bf
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	gq = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	av = bg
	bh = bf
	bi = gq
	goto bF
bG:
	m.StepsLeft = b - 1
	gs = Fn8839(m, av, bi)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bJ
	}
	cA = gs
	goto bH
bI:
	m.G0 = bh + 16
	cB = cA
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	goto X
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bl != 0 {
		goto bK
	}
	cC = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cC
	cD = bl
	goto Z
bK:
	cC = bl
	goto bL
aa:
	cE = 2
	gI = m.G1
	if gI == cE {
		goto bM
	}
	bm = ay
	bn = 6
	bo = d
	bp = cE
bN:
	gR = m.G1
	gS = m.G1
	if gS == 2 {
		goto bO
	}
	cF = 0
bP:
	if base.B2i32(gR == 0)|base.B2i32(cF == 0) != 0 {
		goto bQ
	}
bR:
	g1 = m.G1
	if g1 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hb = m.G1
	if hb == 1 {
		z = g
		A = at
		B = cD
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 5
		goto b
	}
	goto ab
bM:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bm = gN
	bn = gO
	bo = gP
	bp = gQ
	goto bN
bS:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cG
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bp
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	goto t
bO:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cF = gY
	goto bP
bQ:
	cG = 0
	m.StepsLeft = b - 1
	gZ = Fn6421(m, bm, bn, bo, bp, cG)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto bS
	}
	goto bR
ac:
	m.G0 = d + 32
	goto ad
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, cb, cc, cd, ce, cf, c, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, b, j, aw, ax, ay, W, a4, A, v, l, n int32
	var a5, X, o, cu, cv, cw, cx, cy, cz, cA, B, cB, cC, cD, C, f int32
	var cE, az, Y, a6, a7, cF, Z, a8, a9, aa, p, q, i, ab, cG, cH int32
	var D, ac, E, k, ba, bb, aA, aB, aC, aD, aE, aF, aG, aH, cI, bc int32
	var cJ, cK, bd, be, bf, aI, aJ, w, cL, ad, aK, cM, aL, cN, bg, ae int32
	var bh, bi, bj, bk, bl, bm, bn, F, bo, bp, af, G, x, H, cO, bq int32
	var br, I, r, h, cP, cQ, J, bs, bt, y, s, ag, ah, ai, cR, cS int32
	var aM, bu, bv, t, bw, aN, aO, cT, cU, bx, cV, by, cW, bz, cX, cY int32
	var bA, bB, bC, aj, bD, ak, aP, bE, cZ, bF, c0, c1, bG, c2, bH, bI int32
	var aQ, aR, K, bJ, bK, bL, bM, c3, bN, u, bO, bP, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, c4, L, N, O, P, Q, R, S, T, U int32
	var V, c5, bQ, c6, c7, c8, c9, da, db, dc, bR, dd, de, df, dg, dh int32
	var di, dj, bS, dk, dl, a2, dm, bT, bU, dn, do, dp, dq, dr, ds, dt int32
	var du, bV, dv, dw, dx, dy, dz, dA, dB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, dC, b6, dD, dE, dF, dG, dH, dI, dJ, b7, dK, dL, dM int32
	var dN, dO, dP, dQ, b8, dR, dS, z, a3, dT, b9, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, ca, d2, d3, d4, d5, d6, d7, d8, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, d9, ea, eb, ec, ed, ee, d, ef, eg, eh int32
	_, _ = dn, dU
	g = 0
	cb = m.G1
	if cb == 2 {
		goto g
	}
	b = l0
	j = l1
	aw = l2
	ax = l3
	ay = l4
	W = g
	a4 = g
	A = g
	v = g
	l = g
	n = g
	a5 = g
	X = g
	o = g
h:
	cu = m.G1
	if cu == 2 {
		goto i
	}
	B = g
j:
	cB = m.G1
	if cB == 0 {
		goto k
	}
	C = a4
	f = a5
l:
	cE = m.G1
	if cE == 0 {
		goto m
	}
	aa = W
	p = C
	q = A
	i = v
	ab = X
n:
	cG = m.G1
	if cG == 0 {
		goto o
	}
	aE = aa
	aF = l
	aG = n
	aH = o
p:
	cI = m.G1
	bc = 0
	if base.B2i32(cI == bc)|base.B2i32(B == bc) != 0 {
		goto q
	}
	bd = p
r:
	be = aE
	bf = aF
	aI = aG
	aJ = aH
	w = bd
s:
	cL = m.G1
	if cL == 0 {
		goto t
	}
	bj = be
	bk = i
	bl = bf
	bm = ab
u:
	bn = bj
	F = w
	bo = q
	bp = bk
	af = bl
	G = aI
	x = bm
	H = aJ
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	I = bn
	r = bo
	h = bp
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	y = I
	s = F
	ag = af
	ah = G
	ai = H
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	aO = ah
B:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
	by = y
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	bA = s
	bB = r
	bC = h
F:
	aj = by
	bD = bA
	ak = bB
	aP = bC
	bE = aO
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	bH = bD
	bI = ak
I:
	aQ = aj
	aR = bH
	K = bI
	bJ = aP
	bK = ag
	bL = bE
	bM = ai
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	bO = b
	bP = f
L:
	aS = bO
	aT = aQ
	aU = aR
	aV = K
	aW = bJ
	aX = bK
	aY = bL
	aZ = bP
	a0 = x
	a1 = bM
e:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	L = aS
	N = aT
	O = aU
	P = aV
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
	V = a1
b:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(B == 2) != 0 {
		goto N
	}
O:
	dB = m.G1
	if dB == 0 {
		goto P
	}
	bW = L
	bX = N
	bY = O
	bZ = P
	b0 = Q
	b1 = R
	b2 = S
	b3 = T
	b4 = U
	b5 = V
Q:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(B == 3) != 0 {
		goto R
	}
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	m.StepsLeft = e
	return
g:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 56
	cf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	co = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = cg
	j = ct
	aw = ch
	ax = ci
	ay = cj
	W = ck
	a4 = cl
	A = cn
	v = cm
	l = co
	n = cp
	a5 = cq
	X = cr
	o = cs
	goto h
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = av
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 56
	m.StepsLeft = e
	return
i:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	B = cA
	goto j
k:
	cC = *(*int32)(unsafe.Add(a, uint32(b+308)))
	cD = *(*int32)(unsafe.Add(a, uint32(b+288)))
	C = base.B2i32(uint32(cC) <= uint32(j))
	f = cD
	goto l
m:
	if C == 0 {
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cF == 0 {
		aS = b
		aT = W
		aU = C
		aV = A
		aW = v
		aX = l
		aY = n
		aZ = f
		a0 = X
		a1 = o
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+376)))
	if 1073741824 <= uint32(Z) {
		L = b
		N = W
		O = C
		P = Z
		Q = v
		R = l
		S = n
		T = f
		U = X
		V = o
		goto b
	}
	a8 = b + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = base.B2i32(a9 == 0)
	p = a9
	q = Z
	i = Z << 2
	ab = a8
	goto n
U:
	az = *(*int32)(unsafe.Add(a, uint32(b+304)))
	Y = *(*int32)(unsafe.Add(a, uint32(az+j<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a7 = base.B2i32(uint32(Y) < uint32(a6))
	if uint32(Y) < uint32(a6) {
		bn = a7
		F = az
		bo = A
		bp = v
		af = l
		G = n
		x = Y
		H = o
		goto v
	}
	aS = b
	aT = a7
	aU = az
	aV = A
	aW = v
	aX = l
	aY = n
	aZ = f
	a0 = Y
	a1 = o
	goto e
o:
	if aa != 0 {
		aA = aa
		aB = l
		aC = n
		aD = o
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ac = cH - D
	E = p + D
	k = (-12 - E) & 3
	if uint32(ac) < uint32(k) {
		aA = k
		aB = D
		aC = ac
		aD = E
		goto c
	}
	ba = base.B2i32(uint32(ac-k) < uint32(i))
	if uint32(ac-k) < uint32(i) {
		aA = k
		aB = D
		aC = ba
		aD = E
		goto c
	}
	bb = i + D + k
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bb
	be = k
	bf = bb
	aI = ba
	aJ = E
	w = k + (E + 12)
	goto s
c:
	aE = aA
	aF = aB
	aG = aC
	aH = aD
	goto p
q:
	m.StepsLeft = e - 1
	cJ = Fn9182(m, ab, i, 4)
	a = m.M
	e = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		al = b
		am = aE
		an = p
		ao = q
		ap = i
		aq = aF
		ar = aG
		as = f
		at = ab
		au = aH
		av = 0
		goto a
	}
	bd = cJ
	goto r
t:
	if i != 0 {
		goto V
	}
W:
	ad = b + 308
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	cM = base.B2i32(aK == 0)
	if aK == 0 {
		ae = cM
		goto f
	}
	aL = aK << 2
	cN = base.B2i32(aL == 0)
	if aL == 0 {
		ae = cN
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+304)))
	base.MemoryCopy(m, w, bg, aL)
	ae = bg
f:
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	*(*int32)(unsafe.Add(a, uint32(b+304))) = w
	bh = 0
	bi = base.B2i32(uint32(q) <= uint32(j))
	if uint32(q) <= uint32(j) {
		bW = b
		bX = bi
		bY = w
		bZ = q
		b0 = ad
		b1 = ae
		b2 = aI
		b3 = f
		b4 = bh
		b5 = aJ
		goto Q
	}
	bj = bi
	bk = ad
	bl = ae
	bm = bh
	goto u
V:
	base.MemoryFill(m, w, int32(0), i)
	goto W
w:
	bq = *(*int32)(unsafe.Add(a, uint32(b+300)))
	br = *(*int32)(unsafe.Add(a, uint32(b+296)))
	I = base.B2i32(uint32(bq) <= uint32(br))
	r = br
	h = bq
	goto x
y:
	if I == 0 {
		goto X
	}
	if h < 0 {
		L = b
		N = I
		O = F
		P = r
		Q = h
		R = af
		S = G
		T = f
		U = x
		V = H
		goto b
	}
	if h != 0 {
		goto Y
	}
	J = 16
Z:
	if 178956971 <= uint32(J) {
		L = b
		N = I
		O = F
		P = r
		Q = h
		R = J
		S = G
		T = f
		U = x
		V = H
		goto b
	}
	bs = b + 16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	y = J * 24
	s = bt
	ag = J
	ah = base.B2i32(bt == 0)
	ai = bs
	goto z
X:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+292)))
	aQ = cQ
	aR = F
	K = r
	bJ = h
	bK = af
	bL = G
	bM = H
	goto J
Y:
	J = h << 1
	goto Z
A:
	if ah != 0 {
		aN = ah
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bu = cS - aM
	bv = aM + s
	t = (-12 - bv) & 3
	if uint32(bu) < uint32(t) {
		aN = t
		goto d
	}
	if uint32(bu-t) < uint32(y) {
		aN = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s+8))) = t + (aM + y)
	bw = bv + 12
	aj = t + bw
	bD = bw
	ak = r
	aP = h
	bE = t
	goto G
d:
	aO = aN
	goto B
C:
	m.StepsLeft = e - 1
	cU = Fn9182(m, ai, y, 4)
	a = m.M
	e = m.StepsLeft
	bx = 1
	cV = m.G1
	if cV == bx {
		al = b
		am = y
		an = s
		ao = r
		ap = h
		aq = ag
		ar = aO
		as = f
		at = x
		au = ai
		av = bx
		goto a
	}
	by = cU
	goto D
E:
	bz = b + 300
	cX = *(*int32)(unsafe.Add(a, uint32(bz)))
	cY = *(*int32)(unsafe.Add(a, uint32(b+296)))
	bA = bz
	bB = cY
	bC = cX
	goto F
H:
	if aP != 0 {
		goto aa
	}
	bG = ak
ab:
	*(*int32)(unsafe.Add(a, uint32(b+300))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+292))) = aj
	c2 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	bH = c2
	bI = bG
	goto I
aa:
	bF = ak * 24
	if bF != 0 {
		goto ac
	}
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(b+296)))
	bG = c1
	goto ab
ac:
	c0 = *(*int32)(unsafe.Add(a, uint32(b+292)))
	base.MemoryCopy(m, aj, c0, bF)
	goto ad
K:
	*(*int32)(unsafe.Add(a, uint32(b+296))) = K + 1
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	u = aQ + K*24
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(aR+j<<2))) = K
	bO = u
	bP = bN
	goto L
M:
	m.StepsLeft = e
	return
N:
	bQ = 0
	c6 = m.G1
	if c6 == 2 {
		goto ae
	}
	bR = bQ
af:
	dd = m.G1
	if dd == 2 {
		goto ag
	}
	bS = bQ
ah:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
	a2 = bR
aj:
	dm = m.G1
	bT = 0
	if base.B2i32(dm == bT)|base.B2i32(bS == bT) != 0 {
		goto ak
	}
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
an:
	dA = m.G1
	if dA == 1 {
		al = L
		am = N
		an = O
		ao = P
		ap = Q
		aq = R
		ar = S
		as = T
		at = U
		au = V
		av = 2
		goto a
	}
	goto O
ae:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bR = dc
	goto af
ao:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bV
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a2
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bV
	goto an
ag:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bS = dj
	goto ah
ai:
	dl = *(*int32)(unsafe.Add(a, _consts[118]))
	a2 = dl
	goto aj
ak:
	bU = 1
	m.StepsLeft = e - 1
	dn = Fn9814(m, 17003065, 33, bU, a2)
	a = m.M
	e = m.StepsLeft
	do = m.G1
	if do == bU {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b6 = 0
	dD = m.G1
	if dD == 2 {
		goto ap
	}
	b7 = b6
aq:
	dK = m.G1
	if dK == 2 {
		goto ar
	}
	b8 = b6
as:
	dR = m.G1
	if dR == 0 {
		goto at
	}
	a3 = b7
au:
	dT = m.G1
	b9 = 0
	if base.B2i32(dT == b9)|base.B2i32(b8 == b9) != 0 {
		goto av
	}
aw:
	dW = m.G1
	if dW == 0 {
		goto ax
	}
ay:
	d7 = m.G1
	if d7 == 1 {
		al = bW
		am = bX
		an = bY
		ao = bZ
		ap = b0
		aq = b1
		ar = b2
		as = b3
		at = b4
		au = b5
		av = 3
		goto a
	}
	goto S
ap:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	b7 = dJ
	goto aq
az:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + ca
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = a3
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + ca
	goto ay
ar:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	b8 = dQ
	goto as
at:
	dS = m.G0
	z = dS - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 921
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 16868277
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(z))) = 16778039
	a3 = z
	goto au
av:
	m.StepsLeft = e - 1
	dU = Fn9809(m, 18694048, 17011899, a3)
	a = m.M
	e = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cj, ck, cl, cm, cn, e, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, c, aB, a9, ba, bb, bc, K, q, bd, L, r, cz, cA, cB int32
	var cC, cD, cE, cF, s, cG, cH, be, bf, bg, o, t, N, O, d, cI int32
	var bh, cJ, bi, cK, bj, bk, aC, cL, u, P, bl, cM, aD, bm, v, bn int32
	var bo, bp, cN, bq, br, Q, bs, cO, bt, bu, bv, R, w, x, y, S int32
	var T, cP, cQ, bw, U, V, W, X, cR, bx, by, cS, bz, bA, bB, bC int32
	var cT, cU, bD, cV, bE, bF, bG, h, i, aE, k, aF, z, aG, A, cW int32
	var cX, bH, aH, Y, l, cY, bI, aI, bJ, aJ, bK, bL, cZ, aK, bM, Z int32
	var aL, aM, aN, aO, c0, aP, c1, B, aa, c2, aQ, bN, C, bO, bP, bQ int32
	var c3, bR, bS, ab, bT, c4, bU, bV, bW, D, ac, E, p, ad, c5, bX int32
	var c6, ae, af, ag, ah, c7, aR, c8, bY, bZ, b0, b1, c9, da, n, b2 int32
	var b3, b4, b5, aS, aT, db, aU, dc, dd, ai, aV, aj, ak, F, de, df int32
	var dg, j, aW, aX, al, am, aY, aZ, dh, a0, di, G, an, dj, a1, b6 int32
	var H, b7, b8, b9, dk, ca, cb, ao, cc, dl, cd, ce, cf, ap, a2, aq int32
	var I, a3, dm, cg, dn, a4, a5, a6, a7, do, ch, dp, dq, dr, a8, ds int32
	var dt, ci, J, du, ar, as, at, au, av, aw, ax, ay, az, aA, dv, dw int32
	var dx, dy, dz, dA, f, dB, dC, dD int32
	g = 0
	cj = m.G1
	if cj == 2 {
		goto j
	}
	c = l0
	aB = l1
	a9 = g
	ba = g
	bb = g
	bc = g
	K = g
	q = g
	bd = g
	L = g
	r = g
k:
	cz = m.G1
	if cz == 2 {
		goto l
	}
	s = g
m:
	cG = m.G1
	if cG == 0 {
		goto n
	}
	o = a9
	t = ba
	N = bb
	O = bc
	d = bd
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	R = o
	w = t
	x = N
	y = O
	S = K
	T = L
q:
	cP = m.G1
	if cP == 0 {
		goto r
	}
	U = R
	V = q
	W = T
	X = r
s:
	cR = m.G1
	bx = 0
	if base.B2i32(cR == bx)|base.B2i32(s == bx) != 0 {
		goto t
	}
u:
	bz = U
	bA = V
	bB = W
	bC = X
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	bE = bz
	bF = w
	bG = y
x:
	h = bE
	i = bF
	aE = x
	k = bG
	aF = S
	z = bA
	aG = bB
	A = bC
c:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	aH = aE
	Y = aF
	l = aG
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	Z = h
	aL = i
	aM = aH
	aN = k
	aO = Y
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	D = Z
	ac = aL
	E = aM
	p = aN
	ad = aO
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	ae = c
	af = ac
	ag = ad
	ah = l
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
H:
	bY = ae
	bZ = af
	b0 = ag
	b1 = ah
I:
	c9 = m.G1
	if c9 == 0 {
		goto J
	}
	n = bY
	b2 = D
	b3 = bZ
	b4 = E
	b5 = p
	aS = b0
	aT = b1
K:
	db = m.G1
	if db == 0 {
		goto L
	}
	ai = n
	aV = b2
	aj = b3
	ak = b4
	F = b5
M:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(s == 2) != 0 {
		goto N
	}
O:
	dg = m.G1
	if dg == 0 {
		a8 = F
		goto d
	}
	j = ai
	aW = aV
	aX = aj
	al = ak
	am = F
	aY = aS
	aZ = aT
e:
	dh = m.G1
	if dh == 0 {
		goto P
	}
	ap = aW
	a2 = aX
	aq = al
	I = am
	a3 = aY
Q:
	dm = m.G1
	if dm == 0 {
		goto R
	}
	a4 = j
	a5 = a2
	a6 = a3
	a7 = aZ
S:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(s == 3) != 0 {
		goto T
	}
f:
	dq = m.G1
	if dq == 0 {
		goto U
	}
V:
	a8 = I
d:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	ci = a8
X:
	J = ci
a:
	du = m.G1
	if du == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 44
	cn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = co
	aB = cp
	a9 = cq
	ba = cr
	bb = cs
	bc = ct
	K = cu
	q = cy
	bd = cv
	L = cw
	r = cx
	goto k
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aA
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ax
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 44
	m.StepsLeft = b
	return 0
l:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	s = cF
	goto m
n:
	cH = m.G0
	be = cH - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bg = *(*int32)(unsafe.Add(a, uint32(c+176)))
	o = bf
	t = bg
	N = base.B2i32(uint32(bg) <= uint32(bf))
	O = 72
	d = be
	goto o
p:
	if N != 0 {
		h = o
		i = t
		aE = N
		k = O
		aF = K
		z = q
		aG = L
		A = r
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cJ = base.B2i32(bh != 46)
	if bh != 46 {
		h = o
		i = t
		aE = cJ
		k = O
		aF = K
		z = q
		aG = L
		A = r
		goto c
	}
	bi = o + 1
	if uint32(bi) < uint32(t) {
		goto Z
	}
	bj = 0
aa:
	bk = 255
	if base.B2i32(uint32((bj&bk-48)&bk) < 10) == 0 {
		J = 72
		goto a
	}
	aC = c + 204
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = cL + 2
	*(*int32)(unsafe.Add(a, uint32(aC))) = u
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	bl = c + 176
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	aD = cM - u
	bm = d + 4
	if P < aD {
		goto ab
	}
ac:
	bt = 0
ad:
	bu = bt
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = u
	w = aC
	x = bv
	y = bu
	S = bl
	T = base.B2i32(bv == 0)
	goto q
Z:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = cK
	goto aa
g:
	bs = u + Q - 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if cO != 95 {
		bt = Q
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bs
	bu = Q
	goto ae
ab:
	v = P
	bn = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = u + v
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[119]))))
	if cN&32 == 0 {
		goto ag
	}
	bq = base.B2i32(bp == 95)
	if bq&bn != 0 {
		goto ah
	}
ai:
	br = v + 1
	if aD != br {
		v = br
		bn = bq
		goto af
	}
	Q = aD
	goto g
ag:
	if v != 0 {
		Q = v
		goto g
	}
	goto ac
ah:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
	goto ai
r:
	if T != 0 {
		bz = R
		bA = q
		bB = T
		bC = r
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if x == R+y-1 {
		goto aj
	}
	bw = 161
ak:
	U = bw
	V = x - cQ
	W = c + 4
	X = c + 276
	goto s
aj:
	bw = 162
	goto ak
t:
	by = 1
	m.StepsLeft = b - 1
	Fn9227(m, W, X, V, by, U)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == by {
		ar = c
		as = U
		at = w
		au = x
		av = y
		aw = S
		ax = V
		ay = W
		az = X
		aA = 0
		goto b
	}
	goto u
w:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	bD = y + cU
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	bE = bD
	bF = cV
	bG = 59
	goto x
y:
	if uint32(i) <= uint32(h) {
		J = k
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cX|32 != 101 {
		J = k
		goto a
	}
	bH = h + 1
	aH = 0
	Y = bH
	l = base.B2i32(uint32(i) <= uint32(bH))
	goto z
A:
	if l != 0 {
		j = c
		aW = h
		aX = i
		al = aH
		am = k
		aY = Y
		aZ = l
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aI = bI - 43
	switch aI {
	case 0, 2:
	default:
		j = c
		aW = h
		aX = i
		al = bI
		am = k
		aY = aI
		aZ = l
		goto e
	}
	bJ = c + 204
	aJ = h + 2
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aJ
	bK = 0
	bL = base.B2i32(uint32(i) <= uint32(aJ))
	if bL == bK {
		goto al
	}
	aK = bK
am:
	bM = 255
	Z = base.B2i32(base.B2i32(uint32((aK&bM-48)&bM) < 10) == 0)
	aL = bL
	aM = bJ
	aN = aK
	aO = aI
	goto B
al:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = cZ
	goto am
C:
	if Z != 0 {
		n = c
		b2 = Z
		b3 = aL
		b4 = aM
		b5 = aN
		aS = aO
		aT = l
		goto K
	}
	aP = c + 204
	c1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = B
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	c2 = *(*int32)(unsafe.Add(a, uint32(c+176)))
	aQ = c2 - B
	bN = d + 8
	if aa < aQ {
		goto an
	}
ao:
	bU = 0
ap:
	bV = bU
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aP
	ac = B
	E = bW
	p = bV
	ad = base.B2i32(bW == 0)
	goto D
h:
	bT = B + ab - 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if c4 != 95 {
		bU = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = bT
	bV = ab
	goto aq
an:
	C = aa
	bO = aa
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = B + C
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119]))))
	if c3&32 == 0 {
		goto as
	}
	bR = base.B2i32(bQ == 95)
	if bR&bO != 0 {
		goto at
	}
au:
	bS = C + 1
	if aQ != bS {
		C = bS
		bO = bR
		goto ar
	}
	ab = aQ
	goto h
as:
	if C != 0 {
		ab = C
		goto h
	}
	goto ao
at:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP
	goto au
E:
	if ad != 0 {
		bY = c
		bZ = ac
		b0 = ad
		b1 = l
		goto I
	}
	if ac+p-1 == E {
		goto av
	}
	bX = 161
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ae = E - c6
	af = bX
	ag = c + 4
	ah = c + 276
	goto F
av:
	bX = 162
	goto aw
G:
	aR = 1
	m.StepsLeft = b - 1
	Fn9227(m, ag, ah, ae, aR, af)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aR {
		ar = ae
		as = D
		at = af
		au = E
		av = p
		aw = ag
		ax = z
		ay = ah
		az = A
		aA = aR
		goto b
	}
	goto H
J:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p + da
	a8 = p
	goto d
L:
	aU = *(*int32)(unsafe.Add(a, uint32(n+200)))
	dc = *(*int32)(unsafe.Add(a, uint32(n+172)))
	dd = *(*int32)(unsafe.Add(a, uint32(n+204)))
	ai = dd - aU
	aV = aU
	aj = n + 4
	ak = n + 276
	F = aU - dc
	goto M
N:
	m.StepsLeft = b - 1
	Fn9227(m, aj, ak, F, ai, 149)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		ar = ai
		as = aV
		at = aj
		au = ak
		av = F
		aw = aS
		ax = z
		ay = aT
		az = A
		aA = 2
		goto b
	}
	goto O
P:
	if base.B2i32(uint32((al-48)&255) < 10) == 0 {
		J = am
		goto a
	}
	a0 = j + 204
	di = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = di + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	dj = *(*int32)(unsafe.Add(a, uint32(j+176)))
	a1 = dj - G
	b6 = d + 12
	if an < a1 {
		goto ax
	}
ay:
	cd = 0
az:
	ce = cd
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = a0
	a2 = G
	aq = cf
	I = ce
	a3 = base.B2i32(cf == 0)
	goto Q
i:
	cc = G + ao - 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if dl != 95 {
		cd = ao
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = cc
	ce = ao
	goto aA
ax:
	H = an
	b7 = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = G + H
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[119]))))
	if dk&32 == 0 {
		goto aC
	}
	ca = base.B2i32(b9 == 95)
	if ca&b7 != 0 {
		goto aD
	}
aE:
	cb = H + 1
	if a1 != cb {
		H = cb
		b7 = ca
		goto aB
	}
	ao = a1
	goto i
aC:
	if H != 0 {
		ao = H
		goto i
	}
	goto ay
aD:
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8
	goto aE
R:
	if a3 != 0 {
		goto f
	}
	if a2+I-1 == aq {
		goto aF
	}
	cg = 161
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(j+172)))
	a4 = aq - dn
	a5 = cg
	a6 = j + 4
	a7 = j + 276
	goto S
aF:
	cg = 162
	goto aG
T:
	ch = 1
	m.StepsLeft = b - 1
	Fn9227(m, a6, a7, a4, ch, a5)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == ch {
		ar = a4
		as = ap
		at = a5
		au = aq
		av = I
		aw = a6
		ax = z
		ay = a7
		az = A
		aA = 3
		goto b
	}
	goto f
U:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = I + dr
	goto V
W:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(dt)
	ci = 59
	goto X
Y:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, c, Z, az, aA, aB, aa, a1, aC, a2, a3, O int32
	var aD, G, H, cD, cE, cF, cG, cH, cI, cJ, h, cK, cL, a4, a5, cM int32
	var A, u, B, cN, a6, a7, cO, cP, cQ, cR, cS, ab, cT, cU, cV, cW int32
	var ac, aE, aF, a8, cX, cY, cZ, c0, c1, c2, c3, a9, c4, c5, aG, c6 int32
	var ba, c7, c8, bb, c9, da, db, dc, dd, de, df, ad, dg, dh, di, bc int32
	var dj, f, dk, ae, g, dl, dm, af, dn, bd, do, dp, dq, dr, ds, be int32
	var dt, du, ag, bf, dv, dw, dx, dy, dz, dA, dB, bg, dC, dD, aH, dE int32
	var bh, dF, dG, bi, dH, dI, dJ, dK, dL, dM, dN, bj, dO, dP, dQ, bk int32
	var bl, dR, x, dS, dT, ah, dU, bm, bn, bo, P, I, bp, Q, bq, dV int32
	var dW, br, R, J, bs, dX, dY, bt, dZ, d0, d1, d2, d3, bu, d4, d5 int32
	var ai, bv, d6, d7, d8, d9, ea, eb, ec, bw, ed, ee, aj, ef, bx, aI int32
	var eg, eh, K, ei, by, ej, bz, ek, el, em, en, eo, ep, bA, eq, er int32
	var es, bB, et, bC, ak, eu, ev, ew, bD, ex, bE, al, bF, bG, bH, bI int32
	var bJ, aJ, am, an, ao, ap, ey, ez, eA, aK, eB, bK, bL, aL, aM, aN int32
	var aO, eC, eD, eE, aq, ar, eF, aP, eG, eH, eI, eJ, eK, as, eL, eM int32
	var eN, eO, at, aQ, bM, bN, eP, eQ, eR, eS, eT, eU, eV, bO, eW, eX int32
	var eY, aR, aS, eZ, bP, e0, e1, bQ, e2, e3, e4, e5, e6, e7, e8, au int32
	var e9, fa, fb, bR, fc, bS, bT, aT, bU, y, C, D, fd, fe, ff, S int32
	var z, fg, bV, fh, fi, fj, aU, fk, L, fl, bW, T, U, bX, fm, fn int32
	var aV, fo, fp, fq, fr, fs, aW, ft, fu, fv, V, bY, bZ, fw, fx, fy int32
	var fz, fA, fB, fC, b0, fD, b1, fE, av, aw, fF, b2, aX, fG, fH, E int32
	var fI, aY, b3, fJ, b4, b5, fK, fL, fM, fN, fO, fP, aZ, fQ, fR, fS int32
	var b6, fT, b7, N, fU, a0, ax, b8, b9, ca, cb, ay, fV, cc, cd, fW int32
	var fX, fY, ce, cf, W, fZ, cg, X, f0, f1, f2, Y, f3, f4, ch, ci int32
	var f5, f6, f7, f8, f9, ga, gb, i, j, k, l, n, o, p, q, r int32
	var s, gc, gd, ge, gf, gg, gh, e, gi, gj, gk int32
	var gl, v, cj, F, t int64
	_, _ = f6, f9
	w = 0
	ck = m.G1
	if ck == 2 {
		goto g
	}
	c = l0
	Z = l1
	az = l2
	aA = l3
	aB = l4
	aa = l5
	a1 = w
	aC = w
	a2 = w
	a3 = w
	O = w
	aD = w
	G = w
	H = w
	v = 0
h:
	cD = m.G1
	if cD == 2 {
		goto i
	}
	h = w
j:
	cK = m.G1
	if cK == 0 {
		goto k
	}
	A = a1
	u = a2
	B = a3
l:
	cN = m.G1
	a6 = 0
	if base.B2i32(cN == a6)|base.B2i32(h == a6) != 0 {
		goto m
	}
	f = aD
n:
	dk = m.G1
	if dk == 0 {
		goto o
	}
	ae = Z
	g = aC
p:
	dl = m.G1
	if dl == 0 {
		goto q
	}
	af = ae
r:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	x = O
t:
	dS = m.G1
	if dS == 0 {
		goto u
	}
	ah = af
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	bn = ah
	bo = B
	P = H
x:
	I = bn
	bp = A
	Q = bo
	bq = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = m.G1
	if dV == 0 {
		goto z
	}
	R = bp
	J = bq
A:
	bs = 1
	dX = m.G1
	if dX|J == 0 {
		ak = R<<(uint(bs)%32) | bs
		goto B
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	bC = R
D:
	ak = bC
B:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	bD = ak
F:
	ex = m.G1
	if ex == 0 {
		goto G
	}
	bH = I
	bI = bD
	bJ = Q
H:
	aJ = bH
	am = bI
	an = bJ
	ao = J
	ap = P
I:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	aK = aJ
K:
	eB = m.G1
	if eB == 0 {
		bT = aK
		aT = am
		bU = an
		y = x
		C = ao
		D = ap
		goto L
	}
	bK = aK
	bL = am
	aL = an
	aM = x
	aN = ao
	aO = ap
M:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	aq = bK
	ar = bL
O:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	bS = aM
Q:
	bT = aq
	aT = ar
	bU = aL
	y = bS
	C = aN
	D = aO
L:
	fd = m.G1
	if fd == 0 {
		goto R
	}
	S = bT
	z = bU
S:
	fg = m.G1
	if S != 0 {
		goto T
	}
	bV = 1
U:
	if bV != 0 {
		goto V
	}
	L = S
W:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	T = aT
	U = g
Y:
	bX = 1
	fm = m.G1
	if fm|U == 0 {
		N = T<<(uint(bX)%32) | bX
		goto Z
	}
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
	b7 = T
ab:
	N = b7
Z:
	fU = m.G1
	if fU == 0 {
		goto ac
	}
	ay = c
	F = v
ad:
	fV = m.G1
	if fV|ay == 0 {
		goto ae
	}
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 8) != 0 {
		goto af
	}
	ce = U
ag:
	cf = ay
	W = ce
ah:
	fZ = m.G1
	if fZ == 0 {
		goto ai
	}
	X = cf
aj:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
	Y = L
al:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto am
	}
	ch = base.B2i32(aa == 0)
an:
	if ch != 0 {
		goto ao
	}
	ci = 1
ap:
	if ci != 0 {
		goto aq
	}
ar:
	gb = m.G1
	if gb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + -64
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
	gl = *(*int64)(unsafe.Add(a, uint32(d)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cp
	Z = cC
	az = cq
	aA = cr
	aB = cs
	aa = ct
	a1 = cu
	aC = cv
	a2 = cw
	a3 = cx
	O = cy
	aD = cz
	G = cB
	H = cA
	v = gl
	goto h
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = s
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = q
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - -64
	m.StepsLeft = b
	return 0
i:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	h = cJ
	goto j
k:
	cL = m.G0
	a4 = cL - 32
	m.G0 = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	cM = *(*int32)(unsafe.Add(a, uint32(c+176)))
	A = cM - a5
	u = a4
	B = a5
	goto l
m:
	a7 = 0
	cO = m.G1
	if cO == 2 {
		goto at
	}
	ac = B
	aE = A
	aF = Z
	a8 = a7
au:
	cX = m.G1
	if cX == 2 {
		goto av
	}
	a9 = a7
aw:
	c4 = m.G1
	if c4 == 0 {
		goto ax
	}
	aG = a8
ay:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(a9 == ba) != 0 {
		goto az
	}
	bb = ac
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dj = m.G1
	if dj == 1 {
		i = c
		j = Z
		k = A
		l = aC
		n = B
		o = O
		p = aD
		q = G
		r = H
		t = v
		s = 0
		goto a
	}
	f = bc
	goto n
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cT
	aE = cU
	aF = cV
	a8 = cW
	goto au
aC:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	bc = 0
	goto b
av:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a9 = c3
	goto aw
ax:
	c5 = *(*int32)(unsafe.Add(a, _consts[69]))
	aG = c5
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn7527(m, aG, ac, aE, aF)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aC
	}
	bb = c7
	goto aA
aB:
	bc = bb
	goto b
o:
	ae = base.B2i32(aa == 0)
	g = c + 380
	goto p
q:
	if ae != 0 {
		bK = ae
		bL = A
		aL = B
		aM = O
		aN = G
		aO = H
		goto M
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	af = dm
	goto r
s:
	bd = 0
	do = m.G1
	if do == 2 {
		goto aD
	}
	ag = af
	bf = bd
aE:
	dv = m.G1
	if dv == 2 {
		goto aF
	}
	bg = bd
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	aH = bf
aI:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(bg == bh) != 0 {
		goto aJ
	}
	bi = ag
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = 1
	dR = m.G1
	if dR == bl {
		i = c
		j = af
		k = A
		l = g
		n = B
		o = O
		p = f
		q = G
		r = H
		t = v
		s = bl
		goto a
	}
	x = bk
	goto t
aD:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(be)))
	du = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ag = dt
	bf = du
	goto aE
aM:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aH
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bk = 0
	goto c
aF:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bg = dB
	goto aG
aH:
	dD = *(*int32)(unsafe.Add(a, _consts[74]))
	aH = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn3063(m, aH, ag)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aM
	}
	bi = dF
	goto aK
aL:
	bk = bi
	goto c
u:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = base.B2i32(dT == 0)
	goto v
w:
	if ah != 0 {
		aJ = ah
		am = A
		an = B
		ao = G
		ap = H
		goto I
	}
	bm = 0
	bn = bm
	bo = bm
	P = g + 8
	goto x
z:
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	br = *(*int32)(unsafe.Add(a, uint32(dW+I)))
	R = br
	J = base.B2i32(1073741823 < uint32(br))
	goto A
C:
	bt = 0
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	ai = R
	bv = bt
aO:
	d6 = m.G1
	if d6 == 2 {
		goto aP
	}
	bw = bt
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	aj = bv
aS:
	ef = m.G1
	bx = 0
	if base.B2i32(ef == bx)|base.B2i32(bw == bx) != 0 {
		goto aT
	}
	K = aj
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	et = m.G1
	if et == 1 {
		i = c
		j = I
		k = R
		l = g
		n = Q
		o = x
		p = f
		q = J
		r = P
		t = v
		s = 2
		goto a
	}
	bC = bB
	goto D
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ai = d4
	bv = d5
	goto aO
aW:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ai
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aj
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	bB = 0
	goto d
aP:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bw = ec
	goto aQ
aR:
	ee = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = ee
	goto aS
aT:
	aI = 1
	m.StepsLeft = b - 1
	eg = Fn3252(m, aj, aI, aI)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == aI {
		goto aW
	}
	K = eg
	goto aU
aV:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by&16384 != 0 {
		goto aX
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ai
	bz = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = bz
	bB = K
	goto d
aX:
	*(*int32)(unsafe.Add(a, uint32(K))) = by&-16744449 | 32768
	bz = ai
	goto aY
E:
	m.StepsLeft = b - 1
	ev = Fn3077(m, x, ak)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		i = c
		j = I
		k = ak
		l = g
		n = Q
		o = x
		p = f
		q = J
		r = P
		t = v
		s = 3
		goto a
	}
	bD = ev
	goto F
G:
	bE = I + 4
	al = Q + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = base.B2i32(uint32(al) < uint32(bF))
	if uint32(al) < uint32(bF) {
		I = bE
		bp = bG
		Q = al
		bq = J
		goto y
	}
	bH = bE
	bI = bG
	bJ = al
	goto H
J:
	m.StepsLeft = b - 1
	ez = Fn6077(m, x)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = c
		j = aJ
		k = am
		l = g
		n = an
		o = x
		p = f
		q = ao
		r = ap
		t = v
		s = 4
		goto a
	}
	aK = ez
	goto K
N:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aq = eE
	ar = eD << 2
	goto O
P:
	aP = 0
	eG = m.G1
	if eG == 2 {
		goto aZ
	}
	at = aq
	aQ = ar
	bM = aP
	bN = aP
a0:
	eP = m.G1
	if eP == 2 {
		goto a1
	}
	bO = aP
a2:
	eW = m.G1
	if eW == 0 {
		goto a3
	}
	aR = bM
	aS = bN
a4:
	eZ = m.G1
	bP = 0
	if base.B2i32(eZ == bP)|base.B2i32(bO == bP) != 0 {
		goto a5
	}
	bQ = at
a6:
	e2 = m.G1
	if e2 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		i = c
		j = aq
		k = ar
		l = g
		n = aL
		o = aM
		p = f
		q = aN
		r = aO
		t = v
		s = 5
		goto a
	}
	bS = bR
	goto Q
aZ:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(as)))
	eM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eL
	aQ = eM
	bM = eO
	bN = eN
	goto a0
a8:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aR
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bR = 0
	goto e
a1:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bO = eV
	goto a2
a3:
	eX = *(*int32)(unsafe.Add(a, _consts[76]))
	eY = *(*int32)(unsafe.Add(a, _consts[69]))
	aR = eY
	aS = eX
	goto a4
a5:
	m.StepsLeft = b - 1
	e0 = Fn7527(m, aR, at, aQ, aS)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a8
	}
	bQ = e0
	goto a6
a7:
	bR = bQ
	goto e
R:
	fe = *(*int32)(unsafe.Add(a, _consts[120]))
	ff = *(*int32)(unsafe.Add(a, _consts[121]))
	S = ff
	z = fe
	goto S
T:
	bV = fg
	goto U
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 6) != 0 {
		goto a9
	}
	aU = S
ba:
	fk = m.G1
	if fk == 0 {
		goto bb
	}
bc:
	L = aU
	goto W
a9:
	m.StepsLeft = b - 1
	fi = Fn7939(m, 16825656, 3)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = c
		j = S
		k = aT
		l = g
		n = z
		o = y
		p = f
		q = C
		r = D
		t = v
		s = 6
		goto a
	}
	aU = fi
	goto ba
bb:
	*(*int32)(unsafe.Add(a, _consts[121])) = aU
	goto bc
X:
	bW = *(*int32)(unsafe.Add(a, uint32(c+452)))
	T = bW
	U = base.B2i32(bW+1073741824 < 0)
	goto Y
aa:
	aV = 0
	fo = m.G1
	if fo == 2 {
		goto bd
	}
	V = T
	bY = aV
	bZ = aV
be:
	fw = m.G1
	if fw == 2 {
		goto bf
	}
	b0 = aV
bg:
	fD = m.G1
	if fD == 0 {
		goto bh
	}
	av = bY
	aw = bZ
bi:
	fF = m.G1
	b2 = 0
	if base.B2i32(fF == b2)|base.B2i32(b0 == b2) != 0 {
		goto bj
	}
	E = av
bk:
	fI = m.G1
	if fI == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fT = m.G1
	if fT == 1 {
		i = c
		j = L
		k = T
		l = U
		n = z
		o = y
		p = f
		q = C
		r = D
		t = v
		s = 7
		goto a
	}
	b7 = b6
	goto ab
bd:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aW)))
	fu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	V = ft
	bY = fu
	bZ = fv
	goto be
bm:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aw
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	b6 = 0
	goto f
bf:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	b0 = fC
	goto bg
bh:
	b1 = V >> 31
	fE = *(*int32)(unsafe.Add(a, _consts[9]))
	av = fE
	aw = b1 ^ V - b1
	goto bi
bj:
	aX = 1
	m.StepsLeft = b - 1
	fG = Fn3252(m, av, aX, aX)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == aX {
		goto bm
	}
	E = fG
	goto bk
bl:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if aY&16384 != 0 {
		goto bn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aw
	b4 = aY
	b5 = 1
bo:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = b5
	if V < 0 {
		goto bp
	}
bq:
	b6 = E
	goto f
bn:
	b3 = aY&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	b4 = b3
	b5 = aw
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(E))) = b4 & -8193
	goto bq
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if a0 != ax {
		goto br
	}
	ca = ax
bs:
	cb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	m.StepsLeft = b - 1
	cj = Fn9592(m, cb, ca-cb)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(1073741823 < uint64(cj))
	F = cj
	goto ad
br:
	m.StepsLeft = b - 1
	b8 = Fn9322(m, a0, 10, ax-a0)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto bt
	}
	b9 = ax
bu:
	ca = b9
	goto bs
bt:
	b9 = b8 + 1
	goto bu
ae:
	cc = 1
	cd = base.I32_wrap_i64(F) << (uint(cc) % 32)
	cf = cd
	W = cd | cc
	goto ah
af:
	m.StepsLeft = b - 1
	fX = Fn3288(m, F)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		i = ay
		j = L
		k = N
		l = U
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 8
		goto a
	}
	ce = fX
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(u+24))) = W
	*(*int32)(unsafe.Add(a, uint32(u+20))) = aB
	cg = u + 16
	*(*int32)(unsafe.Add(a, uint32(cg))) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	X = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	f1 = Fn8625(m, z, L, 7, u)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = X
		j = L
		k = N
		l = W
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 9
		goto a
	}
	Y = f1
	goto al
am:
	ch = X
	goto an
ao:
	ci = f3
	goto ap
aq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 10) != 0 {
		goto bv
	}
bw:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 11) != 0 {
		goto bx
	}
by:
	goto ar
bv:
	m.StepsLeft = b - 1
	f6 = Fn6077(m, f)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = X
		j = Y
		k = N
		l = W
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 10
		goto a
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	f9 = Fn6077(m, Y)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		i = X
		j = Y
		k = N
		l = W
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 11
		goto a
	}
	goto by
as:
	m.G0 = u + 32
	m.StepsLeft = b
	return Y
}
