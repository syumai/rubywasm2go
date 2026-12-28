package p101

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p91"
	"math"
	"unsafe"
)

func Fn294(m *base.Module, l0 int32, l1 int32) int32 {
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
	ck = Fn6068(m, A, Y)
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
	co = Fn370(m, c, A)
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
	a6 = base.B2i32(K == 17199780)
	if K == 17199780 {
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
	Fn4012(m, D, 17199780)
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
	if aa == 17199780 {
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
	Fn4012(m, Z, 17199780)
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
	cG = Fn364(m, e)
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
	cJ = Fn364(m, f)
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
	cO = Fn370(m, c, d)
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
	Fn369(m, c, e)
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
	Fn369(m, H, f)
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
	eT = Fn360(m, h)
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
	Fn361(m, aH, bV, t+12, t+8, t+bw)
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
	eV = Fn360(m, i)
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
	Fn361(m, aK, bW, v+12, v+8, v+bN)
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
	ep = Fn356(m, e)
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
	es = Fn356(m, f)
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
	ey = Fn8618(m, u, ao, bP, J)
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
	Fn4013(m, I, 16871255)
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
	Fn4013(m, X, 16871255)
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
func Fn306(m *base.Module, l0 int32) int32 {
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
	br = base.B2i32(X == 17199780)
	if X == 17199780 {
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
	Fn4012(m, ah, 17199780)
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
	fd = Fn360(m, d)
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
	Fn361(m, aM, cv, C+12, C+8, C+bM)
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
	fe = Fn360(m, c)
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
	Fn365(m, c)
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
	Fn365(m, c)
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
	Fn365(m, c)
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
	eA = Fn4455(m, as, at, 4, 20)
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
	Fn8424(m, F)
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
	eU = Fn3058(m, 6, e)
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
	Fn8502(m, ad, y)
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
	Fn4013(m, y, 16871255)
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
func Fn342(m *base.Module, l0 int32) int32 {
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
	aS = base.B2i32(I == 17199780)
	if I == 17199780 {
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
	Fn4012(m, ad, 17199780)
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
	ag = 17199780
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
	b5 = Fn4467(m, aB, ay, az, ag)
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
	if ai == 17199780 {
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
	Fn4012(m, L, 17199780)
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
	ct = Fn356(m, d)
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
	if al == 17199780 {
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
	Fn4012(m, ak, 17199780)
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
	Fn4460(m, c, Q)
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
	cN = Fn356(m, d)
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
	Fn4013(m, B, 16871255)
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
	Fn4013(m, C, 16871255)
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
	Fn4013(m, ac, 16871255)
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
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, d, q, r, s, c, e, f, t, u, v, w int32
	var x, y, z, A, h, i, B, C, j, D, E, F, G, H, I, J int32
	var g, K, L, N int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	e = l1
	f = l2
b:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(t == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	j = c
f:
	D = m.G1
	if D == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 12
	p = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = q
	e = r
	f = s
	goto b
h:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 12
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	B = Fn7105(m, 83, 17213952, i, c, e, f)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto h
	}
	j = B
	goto f
g:
	m.StepsLeft = b
	return j
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = cB
	as = ar
	goto aE
aF:
	aV = 0
	m.StepsLeft = b - 1
	Fn3986(m, Y, 16845354, aV)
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
	cG = Fn4735(m)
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
	Fn4727(m, o, 496, o)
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
	Fn8594(m, Z, 0, a0)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 490
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l
	d = c3 - 1
	ad = l + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn4550(m, 488, ad)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[6]))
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
	da = Fn7932(m, 16848751, 21)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = aB
	goto a4
B:
	if E&1 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	de = Fn7938(m, E)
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
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	af = dw
	goto bc
bd:
	aC = 1
	m.StepsLeft = b - 1
	dy = Fn3245(m, af, aC, aC)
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
	dN = Fn4768(m, c, F, H)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[8]))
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
	dT = Fn7932(m, 16848749, 23)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = aD
	goto bm
O:
	if J&1 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	dX = Fn7938(m, J)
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
	ef = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = ef
	goto bu
bv:
	aE = 1
	m.StepsLeft = b - 1
	eh = Fn3245(m, ah, aE, aE)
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
	ew = Fn4768(m, c, K, N)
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
	ez = *(*int32)(unsafe.Add(a, _consts[9]))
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
	eC = Fn7932(m, 16848726, 22)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = aF
	goto bE
ab:
	if P&1 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	eG = Fn7938(m, P)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = eZ
	goto bM
bN:
	aG = 1
	m.StepsLeft = b - 1
	e1 = Fn3245(m, aj, aG, aG)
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
	fg = Fn4768(m, c, Q, S)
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
	fj = *(*int32)(unsafe.Add(a, _consts[10]))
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
	fm = Fn7932(m, 16848682, 15)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = aH
	goto bW
ao:
	if U&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	fq = Fn7938(m, U)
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
	fI = *(*int32)(unsafe.Add(a, _consts[7]))
	an = fI
	goto b6
b7:
	aI = 1
	m.StepsLeft = b - 1
	fK = Fn3245(m, an, aI, aI)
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
	fZ = Fn4768(m, c, ak, aJ)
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
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	r = a6
	Q = P
	goto H
I:
	am = 0
	m.StepsLeft = b - 1
	Fn3986(m, r, 16845354, am)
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
	bb = Fn4735(m)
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
	Fn4727(m, i, 496, i)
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
	Fn8594(m, s, 0, ar)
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
	by = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bB = Fn7932(m, 16783915, 9)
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
	*(*int32)(unsafe.Add(a, _consts[11])) = w
	goto ah
ai:
	m.StepsLeft = b - 1
	bF = Fn7932(m, 16863343, 10)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = x
	goto al
am:
	m.StepsLeft = b - 1
	bJ = Fn7932(m, 16831136, 10)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = y
	goto ap
aq:
	m.StepsLeft = b - 1
	bN = Fn7932(m, 16909578, 16)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = z
	goto at
au:
	m.StepsLeft = b - 1
	bR = Fn7932(m, 16907609, 11)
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
	*(*int32)(unsafe.Add(a, _consts[15])) = A
	goto ax
ay:
	m.StepsLeft = b - 1
	bV = Fn7932(m, 16836573, 10)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	goto aB
aC:
	m.StepsLeft = b - 1
	bZ = Fn7932(m, 16793299, 10)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = C
	goto aF
aG:
	m.StepsLeft = b - 1
	b3 = Fn7932(m, 16831943, 10)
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
	*(*int32)(unsafe.Add(a, _consts[18])) = D
	goto aJ
aK:
	m.StepsLeft = b - 1
	b7 = Fn7932(m, 16862828, 12)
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
	*(*int32)(unsafe.Add(a, _consts[19])) = E
	goto aN
aO:
	m.StepsLeft = b - 1
	cb = Fn7932(m, 16778279, 16)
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
	*(*int32)(unsafe.Add(a, _consts[20])) = F
	goto aR
aS:
	m.StepsLeft = b - 1
	cf = Fn7932(m, 16836713, 14)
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
	*(*int32)(unsafe.Add(a, _consts[21])) = G
	goto aV
aW:
	m.StepsLeft = b - 1
	cj = Fn7932(m, 16882908, 15)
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
	*(*int32)(unsafe.Add(a, _consts[22])) = H
	goto aZ
a0:
	m.StepsLeft = b - 1
	cn = Fn7932(m, 16882891, 16)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = I
	goto a3
a4:
	m.StepsLeft = b - 1
	cr = Fn7932(m, 16810779, 12)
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
	*(*int32)(unsafe.Add(a, _consts[24])) = J
	goto a7
a8:
	m.StepsLeft = b - 1
	cv = Fn7932(m, 16808657, 16)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = K
	goto bb
bc:
	m.StepsLeft = b - 1
	cz = Fn7932(m, 16856876, 12)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = L
	goto bf
bg:
	m.StepsLeft = b - 1
	cD = Fn7932(m, 16884436, 18)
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
	*(*int32)(unsafe.Add(a, _consts[27])) = Z
	goto bj
t:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 492
	aa = j + 8
	goto u
v:
	m.StepsLeft = b - 1
	Fn4550(m, 488, aa)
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
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aG = base.B2i32(H == 17217000)
	if H == 17217000 {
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
	Fn4012(m, L, 17217000)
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
	Fn8594(m, l, ar, 2)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[28]))
	s = b5
	P = b6
	goto G
H:
	aN = 0
	m.StepsLeft = b - 1
	b8 = Fn8618(m, s, P, aN, aN)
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
	cb = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = cb
	goto K
L:
	aO = 0
	m.StepsLeft = b - 1
	cd = Fn8618(m, s, Q, aO, aO)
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
	cg = *(*int32)(unsafe.Add(a, _consts[30]))
	r = cg
	goto O
P:
	aP = 0
	m.StepsLeft = b - 1
	ci = Fn8618(m, s, r, aP, aP)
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
	cn = Fn5894(m, t)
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
	Fn9746(m, 16825942, 16908527, 550, 16856121)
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
	cW = Fn5894(m, o)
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
	Fn9746(m, 16825942, 16908527, 538, 16793310)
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
	Fn9746(m, 16825942, 16908527, 526, 16852107)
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
	dY = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn8491(m, ac)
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
	ei = Fn8494(m, ac, av, aw)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 529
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
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16908527
	*(*int32)(unsafe.Add(a, uint32(A))) = 16825942
	az = A
	goto bJ
bK:
	m.StepsLeft = b - 1
	eY = Fn9802(m, 18692752, 17010676, az)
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
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 16908527
	*(*int32)(unsafe.Add(a, uint32(B))) = 16828504
	aA = B
	goto bU
bV:
	m.StepsLeft = b - 1
	fv = Fn9802(m, 18692752, 17010676, aA)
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
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 16908527
	*(*int32)(unsafe.Add(a, uint32(C))) = 16828554
	aB = C
	goto b5
b6:
	m.StepsLeft = b - 1
	f2 = Fn9802(m, 18692752, 17010676, aB)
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
	Fn4013(m, n, 16825936)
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
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, am, an, ao, ap, aq, w, ar, as, at, au, av, f, z, g, l int32
	var N, aw, ax, ay, az, aA, aB, aC, j, aD, aE, A, aF, S, aG, aH int32
	var h, aI, T, U, aJ, aK, b, aL, aM, n, aN, V, aO, W, aP, aQ int32
	var B, C, aR, aS, X, aT, d, aU, Y, Z, aV, aW, aX, D, aa, aY int32
	var aZ, E, a0, a1, a2, F, a3, k, ab, ac, a4, a5, a6, G, o, a7 int32
	var a8, a9, e, ba, ad, ae, bb, bc, af, O, bd, be, bf, H, bg, bh int32
	var x, I, ag, bi, P, bj, J, bk, bl, bm, K, bn, u, v, Q, bo int32
	var bp, L, bq, br, bs, i, bt, ah, bu, bv, p, q, r, s, t, bw int32
	var bx, by, bz, bA, bB, y, bC, bD, bE int32
	var ai, bF, bG, aj, bH, bI, bJ, bK, ak, bL, bM, bN, bO, al, bP, bQ int64
	R = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	f = l0
	z = l1
	g = l2
	l = l3
	N = R
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	j = R
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	A = z
h:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(j == S) != 0 {
		goto i
	}
	h = A
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	b = h
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	n = N
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = l
	C = n
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = B
r:
	aU = m.G1
	if aU == 0 {
		goto s
	}
	D = d
	aa = C
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	E = aa
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	F = f
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	k = F
	ab = D
	ac = E
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	G = ab
	o = ac
B:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = G
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	O = o
F:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	H = k
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	x = H
	I = e
	ag = O
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	J = ag
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	K = x
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	u = K
	v = I
	Q = J
b:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	L = Q
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = L
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = ar
	z = av
	g = as
	l = at
	N = au
	goto d
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = t
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = c
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	j = aC
	goto f
g:
	if z != 0 {
		b = z
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+204))
	A = aE
	goto h
i:
	m.StepsLeft = c - 1
	aG = Fn5861(m, A, 43, 36)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = f
		q = A
		r = l
		s = N
		t = 0
		goto a
	}
	h = aG
	goto j
k:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = ai
	*(*int64)(unsafe.Add(a, uint32(h+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 11008
	bF = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bG
	T = *(*int32)(unsafe.Add(a, uint32(f)+208))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = T + U
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ&32767 | aK<<15
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = U
	m.StepsLeft = c
	return h
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(uint32(aM)>>8)&127 - 43
	goto n
o:
	switch n {
	case 0:
	default:
		u = f
		v = l
		Q = n
		goto b
	case 33:
		x = f
		I = l
		ag = n
		goto J
	case 34:
		k = f
		ab = l
		ac = n
		goto z
	case 36:
		D = l
		aa = n
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 0 {
		goto U
	}
	W = b
V:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+204))
	B = aQ
	C = W
	goto p
U:
	aO = *(*int32)(unsafe.Add(a, uint32(V)+28))
	W = aO
	goto V
q:
	m.StepsLeft = c - 1
	aS = Fn5861(m, B, 43, 36)
	a = m.M
	c = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		p = f
		q = b
		r = B
		s = C
		t = X
		goto a
	}
	d = aS
	goto r
s:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aj
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	bH = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bI
	Y = *(*int32)(unsafe.Add(a, uint32(f)+208))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = Y + Z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&32767 | aV<<15
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = d
	bJ = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bJ
	m.StepsLeft = c
	return b
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = aZ
	goto v
w:
	m.StepsLeft = c - 1
	a1 = Fn829(m, f, E, g, D)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		p = f
		q = b
		r = D
		s = E
		t = 2
		goto a
	}
	F = a1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	bK = *(*int64)(unsafe.Add(a, uint32(F)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bK
	m.StepsLeft = c
	return b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	G = a6
	o = a5
	goto B
C:
	m.StepsLeft = c - 1
	a8 = Fn5861(m, G, 43, 36)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		p = k
		q = b
		r = G
		s = o
		t = 3
		goto a
	}
	e = a8
	goto D
E:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ak
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	bL = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bM
	ad = *(*int32)(unsafe.Add(a, uint32(k)+208))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = bb&32767 | bc<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	O = af
	goto F
G:
	m.StepsLeft = c - 1
	be = Fn815(m, k, e, g)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = k
		q = b
		r = e
		s = O
		t = 4
		goto a
	}
	H = be
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	bN = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bN
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj&32512 != 11008 {
		u = x
		v = I
		Q = P
		goto b
	}
	J = P
	goto L
M:
	m.StepsLeft = c - 1
	bl = Fn815(m, x, J, g)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = x
		q = b
		r = I
		s = J
		t = 5
		goto a
	}
	K = bl
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	bO = *(*int64)(unsafe.Add(a, uint32(K)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bO
	m.StepsLeft = c
	return b
P:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+204))
	L = bp
	goto Q
R:
	m.StepsLeft = c - 1
	br = Fn5861(m, L, 77, 32)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		p = u
		q = b
		r = v
		s = L
		t = 6
		goto a
	}
	i = br
	goto S
T:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = al
	*(*int64)(unsafe.Add(a, uint32(i+12))) = al
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	bP = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
	ah = *(*int32)(unsafe.Add(a, uint32(u)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+208)) = ah + 1
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bu&32767 | bv<<15
	m.StepsLeft = c
	return i
}
func Fn1419(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, bt, bu, e, h int32
	var au, av, A, aw, H, bv, bw, bx, by, bz, bA, bB, i, bC, bD, ax int32
	var ay, B, I, C, bE, bF, J, bG, az, bH, bI, aA, bJ, aB, aC, bK int32
	var ab, K, L, bL, bM, bN, N, O, bO, ac, bP, bQ, aD, bR, j, ad int32
	var aE, bS, aF, bT, ae, x, bU, af, aG, bV, ag, P, ah, Q, bW, aH int32
	var bX, bY, c, y, aI, aJ, R, z, bZ, aK, ai, aj, b0, S, aL, aM int32
	var T, ak, b1, aN, b2, b3, b4, b5, b6, aO, b7, b8, D, aP, b9, ca int32
	var cb, cc, cd, ce, cf, aQ, cg, ch, al, ci, aR, cj, ck, aS, cl, cm int32
	var cn, co, cp, cq, cr, aT, cs, ct, cu, aU, cv, U, cw, cx, V, cy int32
	var aV, cz, cA, cB, cC, cD, aW, cE, cF, k, W, cG, cH, cI, cJ, cK int32
	var cL, cM, E, cN, am, cO, cP, aX, aY, aZ, an, cQ, a0, cR, cS, cT int32
	var a1, cU, cV, cW, cX, cY, cZ, c0, X, c1, c2, c3, c4, c5, c6, a2 int32
	var c7, c8, c9, da, n, a3, a4, db, a5, a6, ao, Y, d, dc, dd, a7 int32
	var F, Z, de, a8, df, dg, dh, a9, f, ba, di, dj, ap, bb, dk, aq int32
	var bc, bd, G, ar, be, dl, dm, dn, do, dp, bf, g, dq, dr, ds, dt int32
	var du, bg, dv, dw, bh, dx, dy, aa, dz, bi, dA, dB, o, p, q, r int32
	var s, t, u, dC, dD, dE, dF, dG, dH, v, dI, dJ, dK int32
	var as, dL, dM, dN, at, dO, dP, dQ int64
	_ = cT
	w = 0
	bj = m.G1
	if bj == 2 {
		goto h
	}
	e = l0
	h = l1
	au = w
	av = w
	A = w
	aw = w
	H = w
i:
	bv = m.G1
	if bv == 2 {
		goto j
	}
	i = w
k:
	bC = m.G1
	if bC == 0 {
		goto l
	}
	B = au
	I = av
	C = aw
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	J = I
o:
	bG = m.G1
	az = 0
	if base.B2i32(bG == az)|base.B2i32(i == az) != 0 {
		goto p
	}
	aA = J
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	ab = B
	K = aA
	L = H
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	N = ab
	O = A
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aD = e
w:
	bR = m.G1
	if bR == 0 {
		goto b
	}
	j = aD
	ad = N
	aE = O
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	ag = h
	P = ad
	ah = K
	Q = aE
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	bY = m.G1
	if bY == 0 {
		goto b
	}
	c = j
	y = ag
	aI = P
	aJ = ah
	R = Q
	z = L
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	ai = aI
	aj = aJ
E:
	b0 = m.G1
	if b0|aj == 0 {
		goto F
	}
	T = ai
	ak = aj
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
	U = y
I:
	cw = m.G1
	if cw == 0 {
		goto J
	}
	V = ak
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	n = U
	a3 = T
	a4 = V
N:
	db = m.G1
	if db == 0 {
		goto O
	}
	ao = a3
	Y = a4
	d = R
P:
	dc = m.G1
	if dc == 0 {
		goto Q
	}
	F = ao
	Z = Y
R:
	de = m.G1
	if de|Z == 0 {
		goto S
	}
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	a9 = F
U:
	f = a9
	ba = Z
V:
	di = m.G1
	if di == 0 {
		goto W
	}
	ap = f
	bb = ba
X:
	dk = m.G1
	if dk != 0 {
		goto Y
	}
	aq = ap
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if d != bc {
		aq = bc
		goto Z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = bd
	ar = aq
	be = base.B2i32(bd == 0)
aa:
	dl = m.G1
	if be|dl == 0 {
		goto ab
	}
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
	bf = G
ad:
	g = bf
ae:
	dq = m.G1
	if dq == 0 {
		goto af
	}
ag:
	bg = g
ah:
	dv = m.G1
	if dv == 0 {
		goto ai
	}
e:
	dw = m.G1
	if dw == 0 {
		goto aj
	}
b:
	dB = m.G1
	if dB == 0 {
		goto ak
	}
al:
	m.StepsLeft = b
	return
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bo
	h = bu
	au = bp
	av = bq
	A = br
	aw = bs
	H = bt
	goto i
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = u
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 28
	m.StepsLeft = b
	return
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	i = bB
	goto k
l:
	bD = m.G0
	ax = bD - 16
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+52))
	B = ay
	I = base.B2i32(ay == 2)
	C = ax
	goto m
n:
	if I != 0 {
		c = e
		y = h
		aI = B
		aJ = I
		R = A
		z = H
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+60))
	J = bF
	goto o
p:
	m.StepsLeft = b - 1
	bH = Fn1420(m, e, B, J)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		o = e
		p = h
		q = B
		r = J
		s = A
		t = H
		u = 0
		goto a
	}
	aA = bH
	goto q
r:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = int32(uint32(aB)>>22) & 127
	bK = *(*int32)(unsafe.Add(a, _consts[32]))
	ab = aB
	K = base.B2i32(aC != bK)
	L = aC
	goto s
t:
	if K != 0 {
		j = e
		ad = ab
		aE = A
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	N = bM
	O = bN
	goto u
v:
	ac = 1
	m.StepsLeft = b - 1
	bP = Fn8618(m, O, N, ac, C)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == ac {
		o = e
		p = h
		q = N
		r = K
		s = O
		t = L
		u = ac
		goto a
	}
	aD = bP
	goto w
y:
	aF = h + 16
	if ad&8192 != 0 {
		goto am
	}
	ae = aF
an:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = base.B2i32(uint32(bU-af) < uint32(x))
	if aG == 0 {
		goto ao
	}
	ag = aG
	P = x
	ah = af
	Q = ae
	goto z
am:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	ae = bT
	goto an
ao:
	if x != 0 {
		goto ap
	}
aq:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x + bV
	goto b
ap:
	base.MemoryCopy(m, af, ae, x)
	goto aq
A:
	aH = 1
	m.StepsLeft = b - 1
	Fn1421(m, j, Q, P, aH)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aH {
		o = j
		p = ag
		q = P
		r = ah
		s = Q
		t = L
		u = 2
		goto a
	}
	goto B
D:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = aK
	aj = base.B2i32(aK&2048 == 0)
	goto E
F:
	S = int32(uint32(ai)>>22) & 127
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	aM = base.B2i32(S == aL)
	if S == aL {
		n = y
		a3 = S
		a4 = aM
		goto N
	}
	T = S
	ak = aM
	goto G
H:
	aN = 0
	b2 = m.G1
	if b2 == 2 {
		goto ar
	}
	D = y
	aP = aN
as:
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	aQ = aN
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	al = aP
aw:
	ci = m.G1
	aR = 0
	if base.B2i32(ci == aR)|base.B2i32(aQ == aR) != 0 {
		goto ax
	}
	aS = D
ay:
	cl = m.G1
	if cl == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		o = c
		p = y
		q = T
		r = ak
		s = R
		t = z
		u = 3
		goto a
	}
	U = aU
	goto I
ar:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	D = b7
	aP = b8
	goto as
aA:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = al
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	aU = 0
	goto f
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aQ = cf
	goto au
av:
	m.StepsLeft = b - 1
	ch = Fn6050(m, D)
	a = m.M
	b = m.StepsLeft
	al = ch
	goto aw
ax:
	m.StepsLeft = b - 1
	cj = Fn7550(m, al, D)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aA
	}
	aS = cj
	goto ay
az:
	aU = aS
	goto f
J:
	cx = *(*int32)(unsafe.Add(a, _consts[32]))
	V = cx
	goto K
L:
	aV = 0
	cz = m.G1
	if cz == 2 {
		goto aB
	}
	k = U
	W = V
aC:
	cG = m.G1
	if cG == 2 {
		goto aD
	}
	E = aV
aE:
	cN = m.G1
	if cN != 0 {
		goto aF
	}
	am = base.B2i32(k == 0)
aG:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto aH
	}
	if am != 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX&2048 != 0 {
		goto d
	}
	aY = base.B2i32(aX&16415 != 16389)
aI:
	if aY != 0 {
		goto aJ
	}
	aZ = 1
aK:
	an = 0
	cQ = m.G1
	if base.B2i32(cQ == an)|base.B2i32(E == an) != 0 {
		goto aL
	}
	a0 = an
aM:
	if a0 != 0 {
		goto aN
	}
aO:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(E == 1) != 0 {
		goto aP
	}
aQ:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(E == 2) != 0 {
		goto aR
	}
aS:
	cX = m.G1
	if cX == 0 {
		goto g
	}
d:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(E == 3) != 0 {
		goto aT
	}
aU:
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
g:
	da = m.G1
	if da == 1 {
		o = c
		p = U
		q = T
		r = V
		s = R
		t = z
		u = 4
		goto a
	}
	goto M
aB:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aW)))
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	k = cE
	W = cF
	goto aC
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = X
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = k
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = W
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto g
aD:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	E = cM
	goto aE
aF:
	am = aV
	goto aG
aH:
	aY = am
	goto aI
aJ:
	aZ = cO
	goto aK
aL:
	a0 = aZ
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn7557(m, k)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		X = 0
		goto c
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	cT = Fn3583(m, W)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cU = m.G1
	if cU == a1 {
		X = a1
		goto c
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3589(m, k, W)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		X = 2
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4096(m, k)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		X = 3
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a6 = c + 8
	ao = a5
	Y = base.B2i32(a5 != a6)
	d = a6
	goto P
Q:
	if Y != 0 {
		ap = ao
		bb = Y
		goto X
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = a7
	Z = base.B2i32(a7 == 0)
	goto R
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a8
	f = F
	ba = a8
	goto V
T:
	m.StepsLeft = b - 1
	dg = Fn4585(m, 24)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		o = c
		p = n
		q = F
		r = Z
		s = d
		t = z
		u = 5
		goto a
	}
	a9 = dg
	goto U
W:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(f))) = as
	dL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dN
	dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dj == c+16 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bg = f
	goto ah
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + 8
	goto aX
Y:
	G = ap
	ar = bb
	be = z
	goto aa
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dm
	g = G
	goto ae
ac:
	m.StepsLeft = b - 1
	do = Fn4585(m, 24)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = c
		p = n
		q = G
		r = ar
		s = d
		t = z
		u = 6
		goto a
	}
	bf = do
	goto ad
af:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dr == ds {
		goto aY
	}
aZ:
	dO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dQ
	du = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if du == c+16 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = g
	goto ag
aY:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dt
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g + 8
	goto a1
ai:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = d
	goto e
aj:
	bh = n + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if dx&32 != 0 {
		goto a2
	}
	aa = bh
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bi = aa + dz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bi
	dA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d != dA {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	goto b
a2:
	dy = *(*int32)(unsafe.Add(a, uint32(bh)))
	aa = dy
	goto a3
ak:
	m.G0 = C + 16
	goto al
}
func Fn1875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cp, cq, cr, cs, ct, r, cu, cv, cw, cx, cy, cz, cA, s, ac int32
	var aS, aT, aU, aV, B, cB, cC, cD, cE, cF, cG, cH, ad, cI, aW, ae int32
	var d, cJ, cK, e, g, k, l, cL, aX, cM, aY, aZ, h, p, O, cN int32
	var cO, a0, cP, cQ, cR, C, D, cS, a1, a2, cT, cU, af, cV, ag, n int32
	var q, cW, v, a3, a4, a5, ah, E, ai, cX, F, a6, cY, cZ, a7, aj int32
	var a8, a9, j, c0, P, c1, Q, c2, ba, R, c3, ak, w, bb, bc, bd int32
	var be, al, bf, bg, bh, am, bi, bj, c4, G, S, x, T, c5, U, c6 int32
	var V, c7, W, c8, an, y, bk, bl, bm, bn, ao, bo, bp, bq, ap, br int32
	var bs, c9, H, bt, X, bu, aq, bv, bw, bx, by, bz, ar, I, da, bA int32
	var db, dc, bB, bC, as, bD, at, dd, bE, bF, bG, z, bH, de, df, J int32
	var au, av, aw, bI, bJ, dg, bK, bL, ax, bM, ay, az, aA, aB, bN, dh int32
	var aC, K, Y, di, bO, bP, Z, aD, dj, bQ, bR, bS, bT, aa, aE, dk int32
	var dl, bU, L, i, N, dm, bV, aF, dn, bW, c, A, do, bX, ab, bY int32
	var bZ, dp, b0, b1, aG, b2, b3, b4, aH, b5, b6, b7, aI, dq, b8, b9 int32
	var ca, cb, aJ, o, aK, aL, aM, aN, dr, aO, ds, dt, du, dv, aP, aQ int32
	var aR, cc, dw, dx, cd, dy, ce, cf, dz, cg, f, dA, ch, ci, cj, ck int32
	var cl, cm, cn, dB, dC, dD, dE, dF, dG, t, dH, dI, dJ, co int32
	u = 0
	cp = m.G1
	if cp == 2 {
		goto o
	}
	s = l0
	ac = l1
	aS = u
	aT = u
	aU = u
	aV = u
	B = u
p:
	cB = m.G1
	if cB == 2 {
		goto q
	}
	ad = u
r:
	cI = m.G1
	if cI == 0 {
		goto s
	}
	ae = aT
	d = aV
t:
	cJ = m.G1
	if cJ == 0 {
		goto u
	}
	e = aU
v:
	g = ac
	k = aS
	l = ae
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto w
	}
	h = g
	p = k
	O = l
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	C = h
	D = O
z:
	cS = m.G1
	a1 = 0
	if base.B2i32(cS == a1)|base.B2i32(ad == a1) != 0 {
		goto A
	}
	af = p
B:
	cV = m.G1
	if cV == 0 {
		aJ = C
		o = af
		aK = D
		aL = e
		aM = d
		aN = B
		goto i
	}
	ag = C
	n = af
	q = D
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	a5 = ag
E:
	ah = a5
	E = n
	ai = q
j:
	cX = m.G1
	if cX == 0 {
		goto F
	}
	aC = ah
	K = E
	Y = ai
k:
	di = m.G1
	if di == 0 {
		goto G
	}
	bP = aC
	Z = K
	aD = Y
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	bS = bP
J:
	bT = bS
	aa = Z
	aE = aD
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	L = bT
	i = aa
	N = aE
c:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	b4 = L
	aH = i
	b5 = N
	b6 = e
	b7 = d
	aI = B
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	ca = b4
	cb = aH
P:
	aJ = ca
	o = cb
	aK = b5
	aL = b6
	aM = b7
	aN = aI
i:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	aP = aJ
	aQ = aK
	aR = aM
R:
	cc = 0
	dw = m.G1
	if base.B2i32(dw == cc)|base.B2i32(ad == 1) != 0 {
		goto S
	}
	ce = s
T:
	if ce != 0 {
		goto U
	}
	cf = cc
V:
	dz = m.G1
	if dz != 0 {
		goto W
	}
	cg = cf
X:
	f = cg
a:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 28
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = cu
	ac = cA
	aS = cv
	aT = cw
	aU = cx
	aV = cy
	B = cz
	goto p
l:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = cn
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cm
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 28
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
	ad = cH
	goto r
s:
	aW = 0
	ae = base.B2i32(ac == aW)
	d = aW
	goto t
u:
	if ae != 0 {
		f = d
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	e = cK
	goto v
w:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aX == 176 {
		goto Z
	}
	aY = aX
aa:
	aZ = aY & 255
	h = aZ
	p = g
	O = base.B2i32(167 < uint32(aZ))
	goto x
Z:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aY = cM
	goto aa
y:
	if O != 0 {
		ag = h
		n = p
		q = O
		goto C
	}
	cO = base.B2i32(h == 36)
	if h == 36 {
		aC = h
		K = p
		Y = cO
		goto k
	}
	a0 = base.B2i32(h == 78)
	if h == 78 {
		ah = h
		E = p
		ai = a0
		goto j
	}
	cP = base.B2i32(h != 114)
	if h != 114 {
		L = cP
		i = p
		N = a0
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	C = cR
	D = cQ
	goto z
A:
	a2 = 0
	m.StepsLeft = b - 1
	cT = Fn2217(m, s, D, a2, C)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ch = C
		ci = p
		cj = D
		ck = e
		cl = d
		cm = B
		cn = a2
		goto l
	}
	af = cT
	goto B
D:
	v = ag - 168
	switch v {
	case 0:
		ah = v
		E = n
		ai = q
		goto j
	default:
		L = v
		i = n
		N = q
		goto c
	case 2:
	case 4:
		bP = v
		Z = n
		aD = q
		goto H
	case 5:
		aC = v
		K = n
		Y = q
		goto k
	case 9:
		bT = v
		aa = n
		aE = q
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		L = a4
		i = n
		N = q
		goto c
	}
	a5 = a4
	goto E
F:
	F = 0
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(E)+32)))
	if a6 < F {
		f = F
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	a7 = cZ + a6*12
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+10)))
	a8 = 0
	a9 = base.B2i32(aj&512 == a8)
	if a9 != a8 {
		dh = *(*int32)(unsafe.Add(a, uint32(e)+8))
		aJ = aj
		o = dh
		aK = a9
		aL = e
		aM = F
		aN = B
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	if j&3 == 0 {
		w = j
		goto d
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c0 == 0 {
		goto ab
	}
	P = j + 1
	if P&3 == 0 {
		w = P
		goto d
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c1 == 0 {
		G = P
		goto e
	}
	Q = j + 2
	if Q&3 == 0 {
		w = Q
		goto d
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c2 == 0 {
		G = Q
		goto e
	}
	ba = 3
	R = j + ba
	if R&ba == 0 {
		w = R
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c3 == 0 {
		G = R
		goto e
	}
	ak = j + 4
	if ak&3 != 0 {
		G = ak
		goto e
	}
	w = ak
d:
	bb = w - 5
	bc = w - 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 4
	be = bb + bd
	al = bc + bd
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	bg = -2139062144
	if (16843008-bf|bf)&bg == bg {
		bb = be
		bc = al
		goto ac
	}
	bh = be
	am = al
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	bj = bh + bi
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if c4 != 0 {
		bh = bj
		am = am + bi
		goto ad
	}
	G = bj
e:
	S = G - j
ae:
	x = j + S
	if aj&4 != 0 {
		goto af
	}
	X = x
ag:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bu == 0 {
		goto ah
	}
	aq = X + 2
	bv = bu
	bw = F
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = bw + bv&223
	by = bx * -1640531535
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bz != 0 {
		aq = aq + 1
		bv = bz
		bw = by
		goto ai
	}
	ar = bx
	I = by
aj:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+468))
	if bA != 0 {
		goto ak
	}
	bC = e + 460
	as = e + 464
al:
	bD = 18698356
	at = *(*int32)(unsafe.Add(a, uint32(bC)))
	dd = base.B2i32(at == 0)
	if at == 0 {
		ay = dd
		az = ar
		aA = bD
		aB = as
		goto h
	}
	bE = ar
	bF = as
	bG = at
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	de = base.B2i32(I != bH)
	if I != bH {
		bL = de
		ax = bE
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)+12))
	J = X + 1
	au = df
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av == aw {
		goto ao
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[33]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[33]))))
	dg = base.B2i32(bI != bJ)
	if bI != bJ {
		bL = J
		ax = dg
		goto m
	}
ap:
	bK = 1
	J = J + bK
	au = au + bK
	goto an
ab:
	S = 0
	goto ae
af:
	T = x + 1
	if T&3 == 0 {
		y = T
		goto f
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c5 == 0 {
		goto aq
	}
	U = x + 2
	if U&3 == 0 {
		y = U
		goto f
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if c6 == 0 {
		H = U
		goto g
	}
	co = 3
	V = x + co
	if V&co == 0 {
		y = V
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if c7 == 0 {
		H = V
		goto g
	}
	W = x + 4
	if W&3 == 0 {
		y = W
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if c8 == 0 {
		H = W
		goto g
	}
	an = x + 5
	if an&3 != 0 {
		H = an
		goto g
	}
	y = an
f:
	bk = y - 5
	bl = y - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 4
	bn = bk + bm
	ao = bl + bm
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	bp = -2139062144
	if (16843008-bo|bo)&bp == bp {
		bk = bn
		bl = ao
		goto ar
	}
	bq = bn
	ap = ao
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = bq + br
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if c9 != 0 {
		bq = bs
		ap = ap + br
		goto as
	}
	H = bs
g:
	bt = H - T
at:
	X = S + (bt + j) + 1
	goto ag
aq:
	bt = 0
	goto at
ah:
	ar = S
	I = F
	goto aj
ak:
	db = *(*int32)(unsafe.Add(a, uint32(e)+456))
	dc = base.I32_rem_u_s(I, db)
	bB = bA + dc<<3
	bC = bB
	as = bB + 4
	goto al
h:
	bN = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bN != 0 {
		b4 = ay
		aH = bN
		b5 = az
		b6 = aB
		b7 = I
		aI = da
		goto N
	}
	m.StepsLeft = b
	return 0
au:
	ay = bL
	az = ax
	aA = bD
	aB = z
	goto h
m:
	bM = bG - 1
	if bM != 0 {
		bE = ax
		bF = z
		bG = bM
		goto am
	}
	goto au
ao:
	if aw != 0 {
		goto ap
	}
	ay = J
	az = av
	aA = z
	aB = z
	goto h
G:
	bO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bO != 0 {
		g = bO
		k = K
		l = Y
		goto b
	}
	f = d
	goto a
I:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	bR = base.B2i32(bQ != 88)
	if bQ != 88 {
		L = bR
		i = Z
		N = aD
		goto c
	}
	bS = bR
	goto J
L:
	dl = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if bU != 0 {
		g = bU
		k = aa
		l = aE
		goto b
	}
	f = d
	goto a
M:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bV&512 == 0 {
		f = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aF != 0 {
		goto av
	}
aw:
	c = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bV&4096 != 0 {
		goto ax
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if A == 0 {
		goto ay
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if do != 0 {
		goto az
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if bX <= 0 {
		goto aA
	}
	ab = A + 8
	bY = bX
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+5)))
	if dp&2 != 0 {
		aG = bZ
		b2 = ab
		b3 = c
		goto n
	}
	b0 = ab + 16
	b1 = bY - 1
	if b1 != 0 {
		ab = b0
		bY = b1
		goto aB
	}
	if c != 0 {
		g = c
		k = b0
		l = c
		goto b
	}
	f = d
	goto a
n:
	if aG != 0 {
		g = aG
		k = b2
		l = b3
		goto b
	}
	f = d
	goto a
av:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	bW = dn & 2
	if bW != 0 {
		aG = aF
		b2 = i
		b3 = bW
		goto n
	}
	goto aw
ax:
	if c != 0 {
		g = c
		k = i
		l = c
		goto b
	}
	f = d
	goto a
ay:
	if c != 0 {
		g = c
		k = A
		l = c
		goto b
	}
	f = d
	goto a
az:
	if c != 0 {
		g = c
		k = A
		l = c
		goto b
	}
	f = d
	goto a
aA:
	if c != 0 {
		g = c
		k = A
		l = c
		goto b
	}
	f = d
	goto a
O:
	b8 = 20
	b9 = aH + aI*b8
	ca = b9
	cb = b9 - b8
	goto P
Q:
	aO = 0
	if o == aO {
		f = aO
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ds == 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(s)))
		du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+80)))
		dv = *(*int32)(unsafe.Add(a, uint32(o)))
		aP = dv
		aQ = du
		aR = aO
		goto R
	}
	m.StepsLeft = b
	return o
S:
	m.StepsLeft = b - 1
	dx = Fn2217(m, s, aQ, o, aP)
	a = m.M
	b = m.StepsLeft
	cd = 1
	dy = m.G1
	if dy == cd {
		ch = aP
		ci = o
		cj = aQ
		ck = aL
		cl = aR
		cm = aN
		cn = cd
		goto l
	}
	ce = dx
	goto T
U:
	cf = o
	goto V
W:
	cg = aR
	goto X
Y:
	m.StepsLeft = b
	return f
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = Fn1665(m, E, V)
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
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	G = base.B2i32(bb == 0)
	goto u
v:
	if G != 0 {
		aw = G
		ag = x
		aj = y
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(bi) <= 32767 {
		goto ag
	}
ah:
	ai = *(*int64)(unsafe.Add(a, _consts[37]))
	if ai <= 0 {
		W = ai
		goto d
	}
	aF = base.I64_extend_i32_s(s)
	z = int64(*(*uint32)(unsafe.Add(a, _consts[38])))
	if ai-aF <= z {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	W = z
d:
	bj = *(*int32)(unsafe.Add(a, _consts[40]))
	I = bj
	X = W
	goto A
ag:
	*(*int32)(unsafe.Add(a, _consts[36])) = 32768
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
	aG = *(*int64)(unsafe.Add(a, _consts[41]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bu = 18697960
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	ae = bv + ad
	*(*int32)(unsafe.Add(a, _consts[38])) = ae
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(bw) < uint32(ae) {
		goto aj
	}
ak:
	bx = 18697996
	by = *(*int32)(unsafe.Add(a, _consts[44]))
	af = by + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = af
	bz = *(*int32)(unsafe.Add(a, _consts[45]))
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
	*(*int32)(unsafe.Add(a, _consts[43])) = ae
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[45])) = af
	goto am
J:
	bC = *(*int32)(unsafe.Add(a, _consts[40]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[46]))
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
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2037(m, b, 66, g)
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
	bT = Fn1831(m, bQ, y+8, bR, bS)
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
	bN = Fn1830(m, e, e)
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
	ce = Fn1831(m, cb, z+8, cc, cd)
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
	de = Fn1669(m, b)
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
	Fn2037(m, b, 66, g)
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
	cw = Fn1796(m, b, g)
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
	ai = base.B2i32(aR != 1140)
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
	cG = *(*int32)(unsafe.Add(a, _consts[42]))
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
	if D == 1141 {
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
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cw = Fn2465(m, a4, ac, j, -1)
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
	cD = Fn2304(m, ah, j, bd, bd)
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
	cL = Fn1851(m, h, 15, aw, aw, aw)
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
	Fn2284(m, c, e, al)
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
	Fn1657(m, an, e)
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
	by = 18698376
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
	ds = Fn1677(m, ap, 72)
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
	Fn1657(m, ap, T)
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
	ec = Fn1678(m, o, f, aX)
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
	Fn1857(m, o, f)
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
	Fn1657(m, o, V)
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
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ck = *(*int32)(unsafe.Add(a, _consts[47]))
	h = s + 1
	i = s
	G = a2
	H = ck
	I = at
	o = V + 2
	goto t
aC:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[48]))))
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
	cn = Fn1661(m)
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
	cs = Fn1662(m, R)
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
	cN = *(*int32)(unsafe.Add(a, _consts[47]))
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
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[33]))))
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
	cQ = Fn1661(m)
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
	cV = Fn1662(m, S)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[34]))
	am = base.B2i32(c3 == 0)
	goto af
ag:
	if am != 0 {
		bO = am
		aQ = d
		goto am
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	da = 18697960
	bK = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = bK - aP
	db = 18697996
	dc = *(*int32)(unsafe.Add(a, _consts[44]))
	bL = dc - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = bL
	bM = bL
	bN = bK
	goto al
an:
	de = *(*int32)(unsafe.Add(a, _consts[49]))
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
func Fn2919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ef = *(*int32)(unsafe.Add(a, _consts[47]))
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
	ei = Fn1661(m)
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
	em = Fn1665(m, 0, P)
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
	fg = *(*int32)(unsafe.Add(a, _consts[34]))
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
	fi = *(*int32)(unsafe.Add(a, _consts[42]))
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
	fn = 18697960
	fo = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = fo - bx
	fp = 18697996
	fq = *(*int32)(unsafe.Add(a, _consts[44]))
	dF = fq - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = dF
	dG = dF
	goto L
N:
	fs = *(*int32)(unsafe.Add(a, _consts[49]))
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
func Fn2953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2841(m, O, 16980810, j)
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
func Fn2968(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cF, cG, cH, cI, cJ, k, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var L, h, aE, bh, bi, bj, A, l, B, cT, cU, cV, cW, cX, cY, cZ int32
	var j, c0, c1, ac, c2, c3, ad, e, G, c4, bk, c5, c6, ae, c7, bl int32
	var aF, c, c8, N, c9, aG, da, db, aH, dc, dd, de, aI, df, af, dg int32
	var bm, aJ, ag, dh, aK, bn, bo, ah, aL, di, dj, dk, bp, ai, aM, dl int32
	var O, dm, dn, do, dp, dq, P, dr, ds, dt, du, dv, d, bq, br, aN int32
	var aj, dw, dx, dy, dz, dA, dB, dC, aO, dD, bs, C, ak, dE, dF, H int32
	var al, dG, aP, dH, bt, bu, bv, am, an, dI, bw, bx, dJ, dK, aQ, dL int32
	var by, dM, dN, dO, dP, bz, dQ, bA, bB, ao, ap, aR, aS, dR, dS, dT int32
	var aq, bC, bD, aT, dU, bE, dV, dW, dX, aU, dY, dZ, bF, bG, d0, bH int32
	var bI, bJ, bK, bL, d1, d2, d3, d4, d5, d6, Q, d7, d8, d9, I, ea int32
	var J, eb, ec, ed, R, D, ee, aV, ef, aW, eg, aX, eh, ei, ej, ek int32
	var el, bM, em, en, f, ar, eo, ep, eq, er, es, et, eu, bN, ev, ew int32
	var as, bO, ex, ey, bP, at, ez, bQ, eA, aY, aZ, a0, eB, bR, eC, eD int32
	var bS, eE, eF, eG, eH, eI, eJ, eK, eL, bT, eM, eN, eO, a1, eP, bU int32
	var au, eQ, av, eR, eS, eT, S, eU, T, E, a2, bV, i, bW, U, bX int32
	var bY, bZ, x, a3, b0, b1, b2, a4, b3, V, b4, aw, b5, a5, b6, b7 int32
	var a6, ax, b8, b9, ca, cb, cc, cd, eV, ce, y, eW, ay, cf, cg, a7 int32
	var a8, ch, ci, cj, ck, cl, cm, cn, co, a9, ba, K, W, X, Y, Z int32
	var eX, eY, az, F, eZ, cp, e0, e1, e2, aa, e3, e4, e5, aA, e6, cq int32
	var e7, e8, e9, fa, fb, bb, fc, fd, fe, ff, fg, cr, fh, fi, g, aB int32
	var fj, fk, fl, fm, fn, fo, fp, cs, fq, fr, aC, ct, fs, ft, cu, aD int32
	var fu, cv, fv, bc, bd, be, fw, cw, fx, fy, cx, fz, fA, fB, fC, fD int32
	var fE, fF, fG, cy, fH, fI, fJ, bf, fK, cz, ab, cA, cB, fL, cC, cD int32
	var fM, n, o, p, q, r, s, t, u, v, fN, fO, fP, fQ, fR, fS int32
	var w, fT, fU, fV int32
	var fW, bg, fX, cE int64
	z = 0
	cF = m.G1
	if cF == 2 {
		goto l
	}
	L = l0
	bg = l1
	h = l2
	aE = z
	bh = z
	bi = z
	bj = z
	A = z
	l = z
	B = z
m:
	cT = m.G1
	if cT == 2 {
		goto n
	}
	j = z
o:
	c0 = m.G1
	if c0 == 0 {
		goto p
	}
	ad = bh
	e = bi
	G = bj
q:
	c4 = m.G1
	bk = 0
	if base.B2i32(c4 == bk)|base.B2i32(j == bk) != 0 {
		goto r
	}
	ae = L
s:
	c7 = m.G1
	if c7 == 0 {
		goto t
	}
	aF = aE
	c = ad
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	N = aF
w:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	aH = ae
y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aI = aH
A:
	df = m.G1
	if df != 0 {
		goto B
	}
	af = base.B2i32(aI != 100)
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	aJ = af
	ag = N
E:
	dh = m.G1
	if dh == 0 {
		goto F
	}
	ah = aJ
	aL = ag
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	dk = m.G1
	if dk != 0 {
		goto J
	}
	bp = 17928904
K:
	ai = bp
	aM = aL
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	J = B
N:
	eb = m.G1
	if eb == 0 {
		goto O
	}
	R = ai
	D = A
P:
	ee = m.G1
	if ee|D == 0 {
		goto Q
	}
	aW = aM
R:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	bU = aW
T:
	au = bU
U:
	eQ = m.G1
	if eQ == 0 {
		goto V
	}
	av = R
W:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	S = l
Y:
	eU = m.G1
	if eU == 0 {
		goto Z
	}
	ck = av
	cl = h
	cm = au
	cn = e
	co = D
aa:
	a9 = ck
	ba = cl
	K = cm
	W = cn
	X = co
	Y = S
	Z = J
g:
	eX = m.G1
	if eX == 0 {
		goto ab
	}
	az = a9
	F = ba
ac:
	eZ = m.G1
	if az != 0 {
		goto ad
	}
	cp = 1
ae:
	if cp != 0 {
		goto af
	}
ag:
	e2 = m.G1
	if e2 != 0 {
		goto ah
	}
	aa = 0
ai:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(j == 8) != 0 {
		goto aj
	}
	aA = W
ak:
	e6 = m.G1
	if e6 == 0 {
		goto al
	}
am:
	e9 = m.G1
	if e9|aA == 0 {
		goto an
	}
ao:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(j == 9) != 0 {
		goto ap
	}
	cz = aa
aq:
	ab = cz
ar:
	if ab != 0 {
		goto as
	}
	cA = 267
at:
	if K != 0 {
		goto au
	}
	cB = ab
av:
	fL = m.G1
	if fL != 0 {
		goto aw
	}
	cC = cB
ax:
	cD = cC
ay:
	fM = m.G1
	if fM == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 44
	cJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+40))
	fW = *(*int64)(unsafe.Add(a, uint32(k)+4))
	L = cK
	bg = fW
	h = cL
	aE = cM
	bh = cN
	bi = cP
	bj = cO
	A = cQ
	l = cR
	B = cS
	goto m
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = v
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = u
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 44
	m.StepsLeft = b
	return 0
n:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	j = cZ
	goto o
p:
	c1 = m.G0
	ac = c1 - 16
	m.G0 = ac
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	ad = ac + 4
	e = c3
	G = ac
	goto q
r:
	m.StepsLeft = b - 1
	c5 = Fn2807(m, L, 9, ad)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		n = L
		o = h
		p = aE
		q = ad
		r = e
		s = A
		t = l
		u = B
		v = 0
		goto a
	}
	ae = c5
	goto s
t:
	bl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aF = base.B2i32(bl == 0)
	c = bl
	goto u
v:
	if aF != 0 {
		cD = ae
		goto ay
	}
	N = 1
	goto w
x:
	aG = 1
	m.StepsLeft = b - 1
	da = Fn1820(m, c, aG, bg)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aG {
		n = ae
		o = h
		p = N
		q = c
		r = e
		s = A
		t = l
		u = B
		v = aG
		goto a
	}
	aH = da
	goto y
z:
	m.StepsLeft = b - 1
	dd = Fn1707(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		n = aH
		o = h
		p = N
		q = c
		r = e
		s = A
		t = l
		u = B
		v = 2
		goto a
	}
	aI = dd
	goto A
B:
	af = aI
	goto C
D:
	if af != 0 {
		a9 = af
		ba = h
		K = N
		W = e
		X = A
		Y = l
		Z = B
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aJ = bm
	ag = base.B2i32(bm == 0)
	goto E
F:
	if ag == 0 {
		goto aA
	}
	bn = ag
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bo)+64)) = 25
	ah = bo
	aL = bn
	goto G
aA:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if aK != 0 {
		ai = aJ
		aM = aK
		goto L
	}
	bn = aK
	goto aB
H:
	m.StepsLeft = b - 1
	Fn1725(m, ah, 25)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		n = ah
		o = h
		p = aL
		q = c
		r = e
		s = A
		t = l
		u = B
		v = 3
		goto a
	}
	goto I
J:
	bp = ah
	goto K
M:
	O = 0
	dm = m.G1
	if dm == 2 {
		goto aC
	}
	d = ai
	bq = O
	br = O
	aN = O
	aj = O
aD:
	dw = m.G1
	if dw == 2 {
		goto aE
	}
	aO = O
aF:
	dD = m.G1
	if dD == 0 {
		goto aG
	}
	C = bq
	ak = br
aH:
	dE = m.G1
	if dE == 0 {
		goto aI
	}
	H = ak
	al = aN
aJ:
	dG = m.G1
	if dG == 0 {
		goto aK
	}
	am = al
	an = aj
aL:
	dI = m.G1
	bw = 0
	if base.B2i32(dI == bw)|base.B2i32(aO == bw) != 0 {
		goto aM
	}
	aQ = C
aN:
	dL = m.G1
	if dL == 0 {
		goto aO
	}
	bA = aQ
	bB = H
aP:
	ao = bA
	ap = bB
	aR = am
	aS = an
h:
	dR = m.G1
	if dR == 0 {
		goto aQ
	}
	aq = ao
	bC = ap
	bD = aR
	aT = aS
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
aT:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aO == 1) != 0 {
		goto aU
	}
	bF = aT
aV:
	bG = bF
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ea = m.G1
	if ea == 1 {
		n = ai
		o = h
		p = aM
		q = c
		r = e
		s = A
		t = l
		u = B
		v = 4
		goto a
	}
	J = I
	goto N
aC:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 20
	dq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	du = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = dr
	bq = dv
	br = ds
	aN = dt
	aj = du
	goto aD
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bL
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bK
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	I = 0
	goto c
aE:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aO = dC
	goto aF
aG:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	C = bs
	ak = base.B2i32(bs&18 == 0)
	goto aH
aI:
	if ak != 0 {
		aq = C
		bC = ak
		bD = aN
		aT = aj
		goto aR
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = dF
	al = base.B2i32(C&1024 == 0)
	goto aJ
aK:
	if al != 0 {
		ao = C
		ap = H
		aR = al
		aS = aj
		goto h
	}
	aP = 0
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = dH + H
	if bt <= aP {
		goto aY
	}
	bv = bt
aZ:
	am = bv
	an = aP
	goto aL
aY:
	bu = 1
	if C&16 == 0 {
		ao = C
		ap = H
		aR = bu
		aS = aP
		goto h
	}
	bv = bu
	goto aZ
aM:
	bx = 1
	m.StepsLeft = b - 1
	dJ = Fn1719(m, d, am, bx)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bx {
		bH = C
		bI = H
		bJ = am
		bK = an
		bL = 0
		goto i
	}
	aQ = dJ
	goto aN
aO:
	if aQ != 0 {
		bG = an
		goto aW
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != 0 {
		goto a0
	}
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = dO + dP
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bz
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bA = dQ & -1537
	bB = bz
	goto aP
a0:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, dM+dN, int32(0), by)
	goto a1
aQ:
	dS = ao | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dS)
	if ap != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = dT
		goto c
	}
	I = 0
	goto c
aS:
	bE = 514
	if aq&bE != bE {
		goto a2
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if dV == 1 {
		dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = dW
		goto c
	}
a2:
	if aq&1 == 0 {
		goto aT
	}
	I = 0
	goto c
aU:
	aU = 1
	m.StepsLeft = b - 1
	dY = Fn1670(m, d, aU)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == aU {
		bH = aq
		bI = bC
		bJ = bD
		bK = aT
		bL = aU
		goto i
	}
	bF = dY
	goto aV
aX:
	I = bG
	goto c
O:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	R = ed
	D = ec
	goto P
Q:
	aV = 0
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(R)+83)))
	if ef == aV {
		au = aV
		goto U
	}
	aW = aV
	goto R
S:
	aX = 0
	eh = m.G1
	if eh == 2 {
		goto a3
	}
	f = R
	ar = D
a4:
	eo = m.G1
	if eo == 2 {
		goto a5
	}
	bN = aX
a6:
	ev = m.G1
	if ev == 0 {
		goto a7
	}
	as = aX
	bO = aX
a8:
	ex = m.G1
	if ex == 0 {
		goto a9
	}
	a0 = ar
ba:
	eB = m.G1
	bR = 0
	if base.B2i32(eB == bR)|base.B2i32(bN == bR) != 0 {
		goto bb
	}
bc:
	eD = m.G1
	if eD == 0 {
		goto bd
	}
	bS = a0
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eP = m.G1
	if eP == 1 {
		n = R
		o = h
		p = aW
		q = c
		r = e
		s = D
		t = l
		u = J
		v = 5
		goto a
	}
	bU = a1
	goto T
a3:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bM)))
	en = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	f = em
	ar = en
	goto a4
bg:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = f
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = a0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	a1 = 0
	goto d
a5:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bN = eu
	goto a6
a7:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	as = ew
	bO = base.B2i32(ar == 3082)
	goto a8
a9:
	if bO|as&255 == 0 {
		bS = ar
		goto be
	}
	ey = base.B2i32(as&255 == 0)
	if as&255 == 0 {
		aZ = ey
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if bP != 0 {
		aZ = bP
		goto j
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = at
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(at)
	ez = *(*int32)(unsafe.Add(a, uint32(f)+328))
	bQ = ez - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bQ
	if bQ == at {
		goto bh
	}
	aY = at
bi:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(aY)
	aZ = aY
j:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	a0 = aZ
	goto ba
bh:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	aY = eA
	goto bi
bb:
	m.StepsLeft = b - 1
	Fn1725(m, f, 7)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bg
	}
	goto bc
bd:
	a1 = 7
	goto d
bf:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a1 = bS & eF
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au
	av = 0
	goto W
X:
	m.StepsLeft = b - 1
	eS = Fn1816(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		n = av
		o = h
		p = au
		q = c
		r = e
		s = D
		t = l
		u = J
		v = 6
		goto a
	}
	S = eS
	goto Y
Z:
	if 0 < e {
		goto bj
	}
	a8 = av
	ch = h
	ci = e
	cj = D
bk:
	ck = a8
	cl = ch
	cm = base.B2i32(a8 != S)
	cn = ci
	co = cj
	goto aa
bj:
	T = 0
	E = h
	a2 = e
	bV = D
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S <= T {
		goto bm
	}
	i = T + J
	bW = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	U = bW & 255
	if 0 <= bW {
		goto bn
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bY = bX & 255
	if 0 <= bX {
		goto bo
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= bZ {
		goto bp
	}
	x = G + 8
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= a3 {
		goto bq
	}
	b0 = 255
	b1 = a3 & b0
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	a4 = b2 & b0
	if 0 <= b2 {
		goto br
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	V = (b3&127 | b1<<14) & 2080895
	if 0 <= b3 {
		goto bs
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aw = (a4<<14 | b4&127) & 2080895
	if 0 <= b4 {
		goto bt
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	a5 = b5 | V<<14
	b6 = base.I32_extend8_s(b5)
	if 0 <= b6 {
		goto bu
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	a6 = b7&255 | aw<<14
	ax = aw | V<<7
	if 0 <= b7 {
		goto bv
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	b9 = b8&255 | a5<<14
	if 0 <= b8 {
		goto bw
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	cc = cb&255 | a6<<14
	cd = b9 & 2080895
	if 0 <= cb {
		goto bx
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ce = 15
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(cc<<8&532709120|(eV|cd<<(uint(ce)%32))) | base.I64_extend_i32_u(int32(uint32(b6)>>3)&ce|ax<<4)<<32
	y = 9
b:
	eW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = eW & 2147483647
	ay = y
e:
	cf = E + 4
	cg = T + ay
	a7 = a2 - 1
	if a7 != 0 {
		T = cg
		E = cf
		a2 = a7
		bV = U
		goto bl
	}
	a8 = cg
	ch = cf
	ci = a7
	cj = U
	goto bk
bm:
	a9 = T
	ba = E
	K = 1
	W = a2
	X = bV
	Y = S
	Z = J
	goto g
bn:
	*(*int32)(unsafe.Add(a, uint32(E))) = U
	ay = 1
	goto e
bo:
	*(*int32)(unsafe.Add(a, uint32(E))) = bY | U<<7&16256
	ay = 2
	goto e
bp:
	*(*int32)(unsafe.Add(a, uint32(E))) = U<<14&2080768 | bY<<7&16256 | bZ
	ay = 3
	goto e
bq:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(a3) & 255
	y = 1
	goto b
br:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(b1<<7&16256 | a4)
	y = 2
	goto b
bs:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(V | a4<<7&16256)
	y = 3
	goto b
bt:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(aw | V<<7)
	y = 4
	goto b
bu:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(a5|aw<<7) | base.I64_extend_i32_u(int32(uint32(V)>>18))<<32
	y = 5
	goto b
bv:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(a6|a5<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ax)>>18))<<32
	y = 6
	goto b
bw:
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(b9&-266354561|a6<<(uint(ca)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ax)>>11))<<32
	y = ca
	goto b
bx:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(cc&-266354561|cd<<7) | base.I64_extend_i32_u(int32(uint32(ax)>>4))<<32
	y = 8
	goto b
ab:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	fX = *(*int64)(unsafe.Add(a, uint32(c)+136))
	az = base.B2i32(fX <= 0)
	F = eY
	goto ac
ad:
	cp = eZ
	goto ae
af:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 7) != 0 {
		goto by
	}
bz:
	goto ag
by:
	m.StepsLeft = b - 1
	Fn1715(m, F, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		n = az
		o = F
		p = K
		q = c
		r = W
		s = X
		t = Y
		u = Z
		v = 7
		goto a
	}
	goto bz
ah:
	aa = az
	goto ai
aj:
	m.StepsLeft = b - 1
	e4 = Fn1716(m, c)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = aa
		o = F
		p = K
		q = c
		r = W
		s = X
		t = Y
		u = Z
		v = 8
		goto a
	}
	aA = e4
	goto ak
al:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cq
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(e7)
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cE
	e8 = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(e8)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	goto am
an:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(F)+83)))
	if fa == 0 {
		ab = aa
		goto ar
	}
	goto ao
ap:
	bb = 0
	fc = m.G1
	if fc == 2 {
		goto bA
	}
	g = F
	aB = aA
bB:
	fj = m.G1
	if fj == 2 {
		goto bC
	}
	cs = bb
bD:
	fq = m.G1
	if fq == 0 {
		goto bE
	}
	aC = bb
	ct = bb
bF:
	fs = m.G1
	if fs == 0 {
		goto bG
	}
	be = aB
bH:
	fw = m.G1
	cw = 0
	if base.B2i32(fw == cw)|base.B2i32(cs == cw) != 0 {
		goto bI
	}
bJ:
	fy = m.G1
	if fy == 0 {
		goto bK
	}
	cx = be
bL:
	fz = m.G1
	if fz == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fK = m.G1
	if fK == 1 {
		n = aa
		o = F
		p = K
		q = c
		r = aA
		s = X
		t = Y
		u = Z
		v = 9
		goto a
	}
	cz = bf
	goto aq
bA:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 8
	fg = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(cr)))
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	g = fh
	aB = fi
	goto bB
bN:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = g
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = be
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	bf = 0
	goto f
bC:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cs = fp
	goto bD
bE:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	aC = fr
	ct = base.B2i32(aB == 3082)
	goto bF
bG:
	if ct|aC&255 == 0 {
		cx = aB
		goto bL
	}
	ft = base.B2i32(aC&255 == 0)
	if aC&255 == 0 {
		bd = ft
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if cu != 0 {
		bd = cu
		goto k
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = aD
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(aD)
	fu = *(*int32)(unsafe.Add(a, uint32(g)+328))
	cv = fu - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = cv
	if cv == aD {
		goto bO
	}
	bc = aD
bP:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(bc)
	bd = bc
k:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 7
	be = bd
	goto bH
bO:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	bc = fv
	goto bP
bI:
	m.StepsLeft = b - 1
	Fn1725(m, g, 7)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bN
	}
	goto bJ
bK:
	bf = 7
	goto f
bM:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+72))
	bf = cx & fA
	goto f
as:
	cA = ab
	goto at
au:
	cB = cA
	goto av
aw:
	cC = ab
	goto ax
az:
	m.G0 = G + 16
	m.StepsLeft = b
	return cD
}
func Fn3017(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a8, a9, ba, bb, bc, o, bd, be, bf, bg, bh, bi, bj, bk, c int32
	var at, au, u, Z, p, q, av, bl, bm, bn, bo, bp, bq, br, e, bs int32
	var bt, bu, bv, aw, r, D, aa, bw, bx, by, s, y, bz, ax, bA, bB int32
	var ay, bC, bD, az, z, E, bE, bF, bG, bH, aA, aB, bI, aC, ab, aD int32
	var bJ, aE, F, d, bK, ac, ad, ae, bL, aF, G, af, ag, bM, aG, aH int32
	var v, A, ah, aI, aJ, bN, aK, w, x, bO, bP, H, bQ, bR, I, bS int32
	var bT, bU, ai, bV, bW, aL, bX, bY, aM, aN, aO, aP, aj, bZ, b0, J int32
	var b1, b2, b3, b4, aQ, B, ak, b5, aR, K, aS, aT, aU, aV, aW, L int32
	var N, O, P, b6, b7, Q, b8, b9, R, ca, cb, cc, al, cd, ce, aX int32
	var cf, cg, aY, aZ, a0, a1, am, ch, ci, S, cj, ck, an, ao, T, U int32
	var V, cl, a2, C, ap, cm, cn, W, co, cp, X, cq, cr, cs, aq, ct int32
	var cu, cv, cw, cx, a3, a4, a5, cy, cz, ar, cA, cB, cC, Y, as, a6 int32
	var cD, cE, f, g, h, i, j, k, l, cF, cG, cH, cI, cJ, cK, t int32
	var cL, cM, cN int32
	var a7 int64
	_, _, _, _, _, _ = bW, bX, ce, cf, cu, cw
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto d
	}
	c = l0
	at = n
	au = n
	u = n
	Z = n
	p = n
	q = n
	av = n
e:
	bl = m.G1
	if bl == 2 {
		goto f
	}
	e = n
g:
	bs = m.G1
	if bs == 0 {
		goto h
	}
	r = at
	D = au
	aa = av
i:
	bw = m.G1
	if bw == 0 {
		goto j
	}
	s = D
	y = Z
k:
	bz = m.G1
	ax = 0
	if base.B2i32(bz == ax)|base.B2i32(e == ax) != 0 {
		goto l
	}
m:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	z = r
	E = y
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	aA = z
u:
	aB = aA
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
x:
	aC = aB
	ab = s
	aD = E
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	F = aC
	d = aD
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	G = F
	af = ab
	ag = u
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	aG = G
	aH = af
E:
	v = aG
	A = aH
	ah = ag
	aI = p
	aJ = q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto G
	}
	w = aI
	x = aJ
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	H = ah
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	I = H
L:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	ai = I
N:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	aN = ai
	aO = x
P:
	aP = aN
	aj = aO
Q:
	bZ = m.G1
	if bZ == 0 {
		goto R
	}
	J = aP
S:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
U:
	b3 = m.G1
	if b3 == 0 {
		goto V
	}
	aQ = J
W:
	B = aQ
	ak = aj
X:
	b5 = m.G1
	if b5 == 0 {
		goto Y
	}
	aT = v
	aU = A
	aV = w
Z:
	aW = aT
	L = aU
	N = B
	O = aV
	P = ak
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	Q = aW
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	R = Q
ae:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
	al = R
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	aZ = al
	a0 = L
ai:
	a1 = aZ
	am = a0
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	S = a1
al:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
an:
	an = S
	ao = am
	T = N
	U = O
	V = P
b:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	C = an
	ap = ao
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	W = ap
ar:
	co = m.G1
	if co == 0 {
		goto as
	}
	X = W
at:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	aq = X
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
	a4 = aq
ax:
	a5 = a4
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	ar = a5
aA:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
c:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
aD:
	m.StepsLeft = b
	return
d:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bd
	at = bk
	au = be
	u = bf
	Z = bg
	p = bh
	q = bi
	av = bj
	goto e
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = l
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aa
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 32
	m.StepsLeft = b
	return
f:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	e = br
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = aw
	D = base.B2i32(aw == 0)
	aa = bv
	goto i
j:
	if D != 0 {
		aC = r
		ab = D
		aD = Z
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	by = *(*int32)(unsafe.Add(a, uint32(r)+28))
	s = by
	y = bx
	goto k
l:
	m.StepsLeft = b - 1
	Fn2869(m, y)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = r
		g = s
		h = u
		i = y
		j = p
		k = q
		l = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2870(m, r)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bC = m.G1
	if bC == ay {
		f = r
		g = s
		h = u
		i = y
		j = p
		k = q
		l = ay
		goto a
	}
	goto o
p:
	az = *(*int32)(unsafe.Add(a, uint32(s)+56))
	z = az
	E = base.B2i32(az == 0)
	goto q
r:
	if E != 0 {
		aB = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	goto s
t:
	m.StepsLeft = b - 1
	bG = Fn1858(m, z)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		f = z
		g = s
		h = u
		i = E
		j = p
		k = q
		l = 2
		goto a
	}
	aA = bG
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = 0
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = base.B2i32(aE == 0)
	d = aE
	goto A
B:
	if F != 0 {
		an = F
		ao = ab
		T = u
		U = p
		V = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = 1
	ae = ac - ad
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	bL = base.B2i32(ad < ac)
	if ad < ac {
		an = bL
		ao = ae
		T = u
		U = p
		V = q
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	G = base.B2i32(aF <= 0)
	af = ae
	ag = aF
	goto C
D:
	if G != 0 {
		aW = G
		L = af
		N = ag
		O = p
		P = q
		goto aa
	}
	aG = d + 40
	aH = 0
	goto E
G:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aK
	x = base.B2i32(aK == 0)
	goto H
I:
	if x != 0 {
		B = ah
		ak = x
		goto X
	}
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	H = base.B2i32(bP == 0)
	goto J
K:
	if H != 0 {
		aP = H
		aj = x
		goto Q
	}
	bR = *(*int32)(unsafe.Add(a, _consts[42]))
	I = bR
	goto L
M:
	m.StepsLeft = b - 1
	bT = m.T0[I].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		f = v
		g = A
		h = I
		i = d
		j = w
		k = x
		l = 3
		goto a
	}
	ai = bT
	goto N
O:
	bW = 18697960
	aL = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = aL - ai
	bX = 18697996
	bY = *(*int32)(unsafe.Add(a, _consts[44]))
	aM = bY - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = aM
	aN = aM
	aO = aL
	goto P
R:
	b0 = *(*int32)(unsafe.Add(a, _consts[49]))
	J = b0
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = v
		g = A
		h = J
		i = d
		j = w
		k = aj
		l = 4
		goto a
	}
	goto U
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = b4
	goto W
Y:
	aR = v + 12
	K = A + 1
	aS = base.B2i32(K < B)
	if K < B {
		v = aR
		A = K
		ah = B
		aI = aS
		aJ = ak
		goto F
	}
	aT = aR
	aU = K
	aV = aS
	goto Z
ab:
	b7 = *(*int32)(unsafe.Add(a, _consts[34]))
	Q = base.B2i32(b7 == 0)
	goto ac
ad:
	if Q != 0 {
		a1 = Q
		am = L
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[42]))
	R = b9
	goto ae
af:
	m.StepsLeft = b - 1
	cb = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		f = R
		g = L
		h = N
		i = d
		j = O
		k = P
		l = 5
		goto a
	}
	al = cb
	goto ag
ah:
	ce = 18697960
	aX = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = aX - al
	cf = 18697996
	cg = *(*int32)(unsafe.Add(a, _consts[44]))
	aY = cg - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = aY
	aZ = aY
	a0 = aX
	goto ai
ak:
	ci = *(*int32)(unsafe.Add(a, _consts[49]))
	S = ci
	goto al
am:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		f = S
		g = am
		h = N
		i = d
		j = O
		k = P
		l = 6
		goto a
	}
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = a2
	ap = base.B2i32(a2 == 0)
	goto ap
aq:
	if ap != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, _consts[34]))
	W = base.B2i32(cn == 0)
	goto ar
as:
	if W != 0 {
		a5 = W
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, _consts[42]))
	X = cp
	goto at
au:
	m.StepsLeft = b - 1
	cr = m.T0[X].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = C
		g = X
		h = T
		i = d
		j = U
		k = V
		l = 7
		goto a
	}
	aq = cr
	goto av
aw:
	cu = 18697960
	cv = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cv - aq
	cw = 18697996
	cx = *(*int32)(unsafe.Add(a, _consts[44]))
	a3 = cx - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = a3
	a4 = a3
	goto ax
az:
	cz = *(*int32)(unsafe.Add(a, _consts[49]))
	ar = cz
	goto aA
aB:
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = C
		g = ar
		h = T
		i = d
		j = U
		k = V
		l = 8
		goto a
	}
	goto c
aC:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Y
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a7
	as = aa << 3
	a6 = base.B2i32(as == Y)
	if a6 == Y {
		goto aE
	}
aF:
	if a6 == 0 {
		goto aG
	}
aH:
	goto aD
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	base.MemoryFill(m, cD, int32(0), as)
	goto aF
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	base.MemoryFill(m, cE, int32(0), as)
	goto aH
}
func Fn3028(m *base.Module, l0 int32) int32 {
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
	cn = 1623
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
	a7 = 16979717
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
	B = 1620
	r = base.B2i32(bd-dC == 0)
	goto T
an:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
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
	be = 16979712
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
	bl = 16979663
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
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB)>>2))+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(dN)
	aB = 63
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bA&aB)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(dO)
	bC = dL << 8
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bB<<16|bC)>>12)&aB)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(dP)
	bD = 6
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC|bA)>>(uint(bD)%32))&aB)+uint32(_consts[51]))))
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
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF)>>2))+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(dT)
	aC = 63
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bE&aC)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(dU)
	bG = dR << 8
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF<<16|bG)>>12)&aC)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG|bE)>>6)&aC)+uint32(_consts[51]))))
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
	*(*int32)(unsafe.Add(a, _consts[50])) = bH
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
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>18))+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(d4)
	u = 63
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(F&u)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(d5)
	bK = 12
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(bK)%32))&u)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(d6)
	bL = 6
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(bL)%32))&u)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(d7)
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(d9)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bN)>>2))+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ea)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bM&u)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(eb)
	bO = d8 << 8
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bN<<16|bO)>>(uint(bK)%32))&u)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ec)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bM|bO)>>(uint(bL)%32))&u)+uint32(_consts[51]))))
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
	*(*int32)(unsafe.Add(a, _consts[50])) = bP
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
	bS = 17962976
	bT = 64
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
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
	b5 = 17962976
	b6 = 64
	el = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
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
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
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
	eW = Fn9833(m, ah)
	a = m.M
	b = m.StepsLeft
	x = eW + 1
	goto a2
a3:
	m.StepsLeft = b - 1
	eY = Fn4585(m, x)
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
func Fn3075(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7557(m, b)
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
	b0 = Fn3076(m, b)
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
	Fn4096(m, b)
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
	cy = *(*int32)(unsafe.Add(a, _consts[52]))
	au = cy
	av = T
	goto ar
as:
	m.StepsLeft = c - 1
	Fn3986(m, au, 16958485, av)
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
func Fn3076(m *base.Module, l0 int32) int32 {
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
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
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
	cq = Fn4453(m, E, B, C, aU, D, ag)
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
	Fn4454(m, k)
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
	cO = Fn4530(m, i, 4)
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
	Fn3060(m, c, 0, j, x, c)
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
	Fn4460(m, b, c)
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
func Fn3846(m *base.Module, l0 int32, l1 int32) int32 {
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
	bB = Fn6063(m, c, d)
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
	bG = base.B2i32(G == 17964736)
	if G == 17964736 {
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
	Fn4012(m, q, 17964736)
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
	if W == 17964736 {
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
	Fn4012(m, H, 17964736)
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
	Fn4460(m, c, r)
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
	Fn4460(m, c, J)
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
	Fn4460(m, c, K)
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
	Fn4460(m, c, L)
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
	Fn4013(m, z, 16823469)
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
	cg = *(*int32)(unsafe.Add(a, _consts[52]))
	ag = cg
	goto x
y:
	m.StepsLeft = b - 1
	Fn3986(m, ag, 16823432, 0)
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
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = cl
	goto D
E:
	m.StepsLeft = b - 1
	Fn3986(m, ah, 16785348, 0)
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
	Fn4013(m, A, 16823469)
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
	ct = *(*int32)(unsafe.Add(a, _consts[52]))
	aG = ct
	goto M
N:
	m.StepsLeft = b - 1
	Fn3986(m, aG, 16823457, 0)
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
func Fn3899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bQ = Fn8581(m, bP)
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
	aS = Fn8598(m, bT)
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
	bW = Fn7938(m, ab)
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
	bZ = Fn8580(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + aU
	if 0 < f {
		goto aa
	}
	aW = 2172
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
	aW = 2171
	goto ab
o:
	m.StepsLeft = b - 1
	b1 = Fn3836(m, H, ac, f, Z, ad, ae)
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
	a1 = base.B2i32(L == 17965476)
	if L == 17965476 {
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
	Fn4012(m, K, 17965476)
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
	ct = *(*int32)(unsafe.Add(a, _consts[54]))
	ah = ct
	goto ak
al:
	ba = 0
	m.StepsLeft = b - 1
	cv = Fn6409(m, ah, ba)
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
	da = Fn8642(m, ay, aB, az, aA, bn)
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
	Fn4013(m, c, 16844770)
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
	ds = *(*int32)(unsafe.Add(a, _consts[52]))
	aN = ds
	goto R
S:
	m.StepsLeft = b - 1
	Fn3986(m, aN, 16844738, 0)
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
func Fn4129(m *base.Module, l0 int32, l1 int32) int32 {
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
	bP = Fn4130(m, D, p, s)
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
	bT = *(*int32)(unsafe.Add(a, _consts[55]))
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
	ce = Fn7536(m, I, J)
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
	ci = Fn6080(m, af, ae, ab)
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
	cx = Fn4131(m, L, p)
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
	cK = *(*int32)(unsafe.Add(a, _consts[56]))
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
	cM = Fn6068(m, t, Q)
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
	cS = *(*int32)(unsafe.Add(a, _consts[57]))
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
	c9 = Fn8478(m, T, am, 2)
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
	dt = Fn6060(m, e)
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
	dw = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn8491(m, Y)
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
	dQ = Fn8494(m, Y, aq, ar)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[52]))
	Z = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3986(m, Z, 16800518, 0)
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
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = ea
	goto au
av:
	m.StepsLeft = b - 1
	Fn3986(m, aa, 16897472, 0)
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
	ef = *(*int32)(unsafe.Add(a, _consts[52]))
	az = ef
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3986(m, az, 16808605, 0)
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
func Fn4307(m *base.Module, l0 int32, l1 int32) int32 {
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
	d9 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	ec = Fn7932(m, 16856401, 7)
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
	*(*int32)(unsafe.Add(a, _consts[58])) = bu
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
	ey = Fn8630(m, aI, bw, bx, by, bz, cs)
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
	e5 = Fn6087(m, I, 5, 16860535, 3377)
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
	fG = Fn3561(m, d)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[59]))
	if aQ == j {
		J = d
		S = aQ
		T = j
		U = ag
		goto d
	}
	m.StepsLeft = b - 1
	cN = Fn3614(m)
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
	fL = Fn7535(m, d)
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
	fO = Fn3568(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn3568(m, ah)
	a = m.M
	b = m.StepsLeft
	aR = fP
	aS = fO
	goto bj
bk:
	m.StepsLeft = b - 1
	fR = Fn7559(m, d, aS, aR)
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
	fU = Fn4277(m, J)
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
	fX = Fn7565(m, aT)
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
	gf = Fn3561(m, aV)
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
	gi = *(*int32)(unsafe.Add(a, _consts[60]))
	if gi <= c2 {
		aq = 0
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[61])))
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
	gR = Fn3601(m, D, O, bQ)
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
	hb = *(*int32)(unsafe.Add(a, _consts[52]))
	bf = hb
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3986(m, bf, 16906141, f)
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
	bm = 16957344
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
	hA = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	hB = Fn3557(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = hB
	cf = hA
	goto b9
ca:
	m.StepsLeft = b - 1
	hD = Fn7545(m, cf, bm, cc, ce)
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
	ia = *(*int32)(unsafe.Add(a, _consts[62]))
	cj = ia
	goto cj
ck:
	m.StepsLeft = b - 1
	ic = Fn7520(m, cj, bq, ch, ci)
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
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aZ, a0, a1, a2, a3, e, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var d, p, q, r, g, c, X, Y, Z, bd, be, bf, bg, bh, bi, bj int32
	var s, bk, bl, t, aa, bm, bn, ab, ac, C, ad, ae, af, bo, bp, ag int32
	var bq, br, D, ah, u, h, bs, ai, aj, ak, al, bt, E, bu, F, G int32
	var am, an, H, v, I, w, bv, ao, bw, bx, i, by, ap, aq, ar, as int32
	var at, bz, bA, au, bB, bC, x, av, aw, bD, bE, J, ax, ay, az, bF int32
	var aA, aB, aC, aD, aE, aF, j, y, k, l, n, bG, bH, aG, bI, bJ int32
	var bK, aH, K, bL, aI, aJ, aK, L, bM, N, bN, O, aL, aM, aN, bO int32
	var bP, z, bQ, bR, A, aO, aP, aQ, aR, bS, bT, aS, aT, aU, P, bU int32
	var bV, bW, Q, aV, aW, aX, bX, bY, bZ, R, S, T, U, V, W, b0 int32
	var b1, b2, b3, b4, b5, f, b6, b7, b8 int32
	var B, aY int64
	o = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	d = l0
	p = l1
	q = l2
	r = l3
	g = l4
	c = l5
	X = o
	Y = o
	Z = o
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	s = o
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	v = X
	I = Y
	w = Z
l:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(s == ao) != 0 {
		goto m
	}
	i = v
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	j = p
	y = q
	k = r
	l = i
	n = I
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
r:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
v:
	bK = m.G1
	if bK != 0 {
		goto w
	}
	aH = 2
x:
	K = aH
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	aJ = j
A:
	aK = aJ
	L = K
B:
	bM = m.G1
	if bM != 0 {
		goto C
	}
	N = base.B2i32(c <= 0)
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	Q = N
	aV = k
	aW = l
	aX = L
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(s == 2) != 0 {
		goto G
	}
b:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a4
	p = bc
	q = a5
	r = a6
	g = a7
	c = a8
	X = a9
	Y = ba
	Z = bb
	goto h
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = W
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 36
	m.StepsLeft = b
	return
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto j
k:
	bl = m.G0
	t = bl - 16
	m.G0 = t
	if c == 0 {
		u = d
		goto c
	}
	if c&1 != 0 {
		goto J
	}
	ac = c
	C = d
K:
	if c == 1 {
		u = C
		goto c
	}
	ad = ac
	ae = C
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	bo = *(*int32)(unsafe.Add(a, uint32(ae+af)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+104)))
	ag = *(*int32)(unsafe.Add(a, uint32(bp+af)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ag+86))))
	if bq&32 != 0 {
		goto M
	}
	D = 0
N:
	ah = ad - 2
	if ah != 0 {
		ad = ah
		ae = D
		goto L
	}
	u = D
c:
	h = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if bs&32 != 0 {
		goto O
	}
P:
	B = *(*int64)(unsafe.Add(a, uint32(h+16)))
	aj = base.I32_wrap_i64(B)
	aY = B & 1
	if aY == 0 {
		goto Q
	}
	ak = h + 17
R:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bt = base.B2i32(al&64 == 0)
	if al&64 == 0 {
		G = bt
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto S
	}
	if B&16384 == 0 {
		F = 0
		goto e
	}
	F = base.I32_wrap_i64(int64(uint64(B)>>40))&255 - 1
e:
	if E-F == g {
		am = E
		an = 31
		goto T
	}
	G = E
d:
	am = G
	an = 29
T:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c<<(uint(H)%32) | H
	*(*int32)(unsafe.Add(a, uint32(t))) = g<<(uint(H)%32) + 5
	v = an
	I = am
	w = t
	goto l
J:
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aa+86))))
	if bm&32 != 0 {
		goto U
	}
	ab = 0
V:
	ac = c - 1
	C = ab
	goto K
U:
	bn = *(*int32)(unsafe.Add(a, uint32(aa+104)))
	ab = bn
	goto V
M:
	br = *(*int32)(unsafe.Add(a, uint32(ag+104)))
	D = br
	goto N
O:
	ai = *(*int32)(unsafe.Add(a, uint32(h+108)))
	if u != ai {
		G = ai
		goto d
	}
	goto P
Q:
	ak = aj
	goto R
S:
	bu = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	F = bu
	goto e
m:
	m.StepsLeft = b - 1
	bw = Fn5410(m, d, q, r, v, 2, w)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		R = p
		S = q
		T = r
		U = v
		V = I
		W = 0
		goto a
	}
	i = bw
	goto n
o:
	ap = p + 12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = i
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = i
	if c <= 0 {
		J = d
		goto f
	}
	if c != 1 {
		goto W
	}
	aw = d
X:
	bD = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+104)))
	J = bE
f:
	ax = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ay = ax - -64
	az = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if 20 <= uint32(az+3) {
		goto Y
	}
	aA = ay
Z:
	aB = 1
	aC = az - g
	aD = aA + int32(uint32(aC)>>2)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = aC << (uint(aB) % 32) & 6
	j = int32(uint32(aE)>>(uint(aF)%32)) & 3
	y = aE
	k = aD
	l = aF
	n = aB
	goto p
W:
	ar = c & 2147483646
	as = d
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	bz = *(*int32)(unsafe.Add(a, uint32(as+at)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+104)))
	au = *(*int32)(unsafe.Add(a, uint32(bA+at)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(au+86))))
	if bB&32 != 0 {
		goto ab
	}
	x = 0
ac:
	av = ar - 2
	if av != 0 {
		ar = av
		as = x
		goto aa
	}
	if c&1 == 0 {
		J = x
		goto f
	}
	aw = x
	goto X
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(au+104)))
	x = bC
	goto ac
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = bF
	goto Z
q:
	switch j - 1 {
	case 0:
		goto v
	case 1:
		aK = j
		L = n
		goto B
	case 2:
	default:
		K = n
		goto y
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4006(m, 16882449, 0)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bI = m.G1
	if bI == aG {
		R = j
		S = y
		T = k
		U = l
		V = n
		W = aG
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aH = n
	goto x
z:
	aI = int32(int64(int32(int64(int32(3)<<(uint(l)%32))^int64(int32(-1)))&y) | int64(K<<(uint(l)%32)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aI)
	aJ = aI
	goto A
C:
	N = aK
	goto D
E:
	if N != 0 {
		goto b
	}
	if c != 1 {
		goto ad
	}
	aP = k
	aQ = d
	aR = L
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+104)))
	aS = aP
	aT = bT
	aU = aR
af:
	P = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(P+24)))
	bV = *(*int32)(unsafe.Add(a, uint32(P+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(bU+(bV-g)<<2)))
	Q = bW
	aV = aS
	aW = P
	aX = aU
	goto F
ad:
	O = c & 1
	aL = c & 2147483646
	aM = d
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 4
	bO = *(*int32)(unsafe.Add(a, uint32(aM+aN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+104)))
	z = *(*int32)(unsafe.Add(a, uint32(bP+aN)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+86))))
	if bQ&32 != 0 {
		goto ah
	}
	A = 0
ai:
	aO = aL - 2
	if aO != 0 {
		aL = aO
		aM = A
		goto ag
	}
	if O == 0 {
		aS = O
		aT = A
		aU = z
		goto af
	}
	aP = O
	aQ = A
	aR = z
	goto ae
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(z+104)))
	A = bR
	goto ai
G:
	m.StepsLeft = b - 1
	Fn5420(m, d, c, Q)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		R = Q
		S = y
		T = aV
		U = aW
		V = aX
		W = 2
		goto a
	}
	goto b
H:
	m.G0 = w + 16
	goto I
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	by = Fn5407(m, d, G, I, 18, ac, ac)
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
	bH = Fn5407(m, d, K, -1, 14, aC, aC)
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
	bL = Fn5414(m, d, h, L, 0)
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
	bU = Fn5410(m, d, A, z, 56, aL, Q)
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
	b0 = Fn5410(m, d, R, S, 64, aN, T)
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
	Fn5546(m, d, h, c, D)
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
	b8 = Fn5410(m, d, W, V, 64, aP, X)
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
	ce = Fn5410(m, d, al, Y, 15, a0, f)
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
func Fn5580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dg = Fn3056(m, bB, Y)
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
	dL = *(*int32)(unsafe.Add(a, _consts[63]))
	aK = dL
	goto aB
aC:
	m.StepsLeft = b - 1
	dN = Fn3056(m, aK, Z)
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
	d6 = Fn5428(m, d, D)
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
	d9 = Fn3070(m, g, ad)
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
	eD = Fn4606(m, ao, V, 4, an)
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
	eH = Fn6070(m, f)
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
	eV = Fn6651(m, g)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[55]))
	ax = eZ
	goto V
W:
	m.StepsLeft = b - 1
	Fn3986(m, ax, 16888996, 0)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[55]))
	bd = e4
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3986(m, bd, 16888996, 0)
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
func Fn5678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b3, b4, b5, b6, b7, d, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, f, x, a6, a7, a8, a9, ba, ao, aL int32
	var y, i, j, k, l, n, o, co, cp, cq, cr, cs, ct, cu, s, cv int32
	var cw, av, bb, cx, t, p, aw, h, z, cy, bc, cz, cA, ax, cB, aM int32
	var q, aN, bd, be, A, ay, aO, bf, cC, bg, cD, az, aA, bh, bi, bj int32
	var bk, cE, bl, cF, aP, bm, bn, aQ, cG, bo, bp, bq, br, aB, B, r int32
	var ap, aC, C, cH, bs, aD, aq, aE, cI, cJ, bt, cK, aR, cL, bu, cM int32
	var cN, cO, cP, cQ, cR, cS, D, cT, cU, cV, cW, cX, cY, cZ, bv, c0 int32
	var c1, bw, aF, c2, bx, c3, c4, by, bz, aS, c5, bA, c6, c7, c8, c9 int32
	var da, db, bB, dc, dd, de, df, dg, dh, di, dj, bC, E, aG, aH, dk int32
	var bD, dl, bE, aI, dm, bF, bG, ar, F, G, H, I, J, aT, g, aU int32
	var aV, aW, aX, aY, dn, do, dp, dq, dr, bH, bI, bJ, ds, as, bK, dt int32
	var bL, bM, bN, aZ, bO, bP, a0, bQ, bR, du, bS, a1, dv, a2, bT, dw int32
	var bU, dx, dy, at, u, au, aJ, K, L, dz, dA, dB, aK, dC, bV, a3 int32
	var bW, bX, dD, bY, dE, bZ, a4, dF, dG, dH, v, N, O, P, Q, R int32
	var w, S, T, U, V, W, X, Y, dI, a5, dJ, b0, b1, b2, dK, dL int32
	var dM, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var dN, dO, dP, dQ, dR, dS, e, dT, dU, dV int32
	var dW, dX, dY int64
	c = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	f = l0
	x = l1
	a6 = c
	a7 = c
	a8 = c
	a9 = c
	ba = c
	ao = c
	aL = c
	y = c
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
h:
	co = m.G1
	if co == 2 {
		goto i
	}
	s = c
j:
	cv = m.G1
	if cv == 0 {
		goto k
	}
	t = a6
	p = a7
	aw = a8
	h = a9
	z = ba
l:
	cy = m.G1
	bc = 0
	if base.B2i32(cy == bc)|base.B2i32(s == bc) != 0 {
		goto m
	}
	ax = aw
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	aB = t
	B = ax
	r = z
	ap = ao
	aC = aL
	C = y
p:
	cH = m.G1
	if cH == 0 {
		goto q
	}
	aD = aB
	aq = p
	aE = ap
r:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	aR = aD
t:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
v:
	di = m.G1
	if di == 0 {
		goto w
	}
	bC = aR
x:
	E = bC
	aG = aq
	aH = aE
c:
	dk = m.G1
	if dk == 0 {
		goto y
	}
	bF = E
	bG = aG
	ar = aC
	F = C
	G = i
	H = j
	I = k
	J = l
z:
	aT = bF
	g = bG
	aU = B
	aV = r
	aW = aH
	aX = n
	aY = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto B
	}
	at = aT
	u = aU
	au = aV
	aJ = aW
	K = aX
	L = aY
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(s == 3) != 0 {
		goto D
	}
	aK = aJ
E:
	dC = m.G1
	if aK != 0 {
		goto F
	}
	bV = 1
G:
	if bV == 0 {
		goto H
	}
	dE = m.G1
	if dE == 0 {
		goto I
	}
	a4 = f
J:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 4) != 0 {
		goto K
	}
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	v = a4
	N = at
	O = g
	P = u
	Q = au
	R = aK
	w = ar
	S = F
	T = G
	U = H
	V = I
	W = J
	X = K
	Y = L
b:
	dI = m.G1
	if dI == 0 {
		goto N
	}
	b1 = N
	b2 = O
O:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(s == 5) != 0 {
		goto P
	}
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + -64
	b7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = b8
	x = cn
	a6 = ca
	a7 = b9
	a8 = cb
	a9 = cc
	ba = cd
	ao = ce
	aL = cf
	y = cg
	i = ch
	j = ci
	k = cj
	l = ck
	n = cl
	o = cm
	goto h
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = an
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = am
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - -64
	m.StepsLeft = b
	return
i:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	s = cu
	goto j
k:
	cw = m.G0
	av = cw - 16
	m.G0 = av
	bb = *(*int32)(unsafe.Add(a, uint32(x+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = f
	t = cx
	p = bb
	aw = bb + 36
	h = av
	z = av + 12
	goto l
m:
	m.StepsLeft = b - 1
	cz = Fn7457(m, aw, f, z)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		Z = f
		aa = t
		ab = p
		ac = aw
		ad = z
		ae = ao
		af = aL
		ag = y
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 0
		goto a
	}
	ax = cz
	goto n
o:
	if ax == 0 {
		goto T
	}
	aM = 0
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == aM {
		v = f
		N = t
		O = p
		P = q
		Q = z
		R = ao
		w = aM
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	aN = q + 4
	bd = *(*int32)(unsafe.Add(a, uint32(aN)))
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if be != 0 {
		goto U
	}
	bi = c
	bj = c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bi
	if bj == 0 {
		v = f
		N = t
		O = p
		P = q
		Q = aN
		R = bd
		w = aM
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	bk = f + 8
	cE = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = cE - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	cF = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = 0
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if bm == aP {
		br = aP
		goto W
	}
	bn = aP
	aQ = bm
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bo = 1
	bp = int32(uint32(cG^-1)>>(uint(bo)%32))&bo + bn
	bq = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	if bq != 0 {
		bn = bp
		aQ = bq
		goto X
	}
	br = bp
W:
	aB = f
	B = q
	r = cF
	ap = bd
	aC = bl
	C = br
	goto p
T:
	v = f
	N = t
	O = p
	P = ax
	Q = z
	R = ao
	w = 0
	S = y
	T = i
	U = j
	V = k
	W = l
	X = n
	Y = o
	goto b
U:
	A = be
	ay = c
	aO = c
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	cC = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if t == cC {
		goto Z
	}
	if bf&2 != 0 {
		az = ay
		aA = aO
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A+4)))
	az = cD | ay
	aA = aO
d:
	bh = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bh != 0 {
		A = bh
		ay = az
		aO = aA
		goto Y
	}
	bi = az
	bj = aA
	goto V
Z:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(A))) = bf | 2
	az = ay
	aA = bg
	goto d
q:
	if r != 0 {
		E = aB
		aG = p
		aH = ap
		goto c
	}
	bs = base.B2i32(ap == 0)
	if ap == 0 {
		E = aB
		aG = p
		aH = bs
		goto c
	}
	aD = p + 36
	aq = h + 8
	aE = bs
	goto r
s:
	m.StepsLeft = b - 1
	cJ = Fn7468(m, aD, aq, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	cK = m.G1
	if cK == bt {
		Z = f
		aa = aD
		ab = aq
		ac = B
		ad = r
		ae = aE
		af = aC
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = bt
		goto a
	}
	aR = cJ
	goto t
u:
	bu = 0
	cM = m.G1
	if cM == 2 {
		goto aa
	}
	D = B
ab:
	cT = m.G1
	if cT == 2 {
		goto ac
	}
	bv = bu
ad:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto ae
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if bw != 0 {
		goto af
	}
ag:
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(D+16))) = uint8(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	by = c4
ah:
	if by != 0 {
		goto ai
	}
	bz = 1
aj:
	aS = 0
	c5 = m.G1
	if base.B2i32(c5 == aS)|base.B2i32(bv == aS) != 0 {
		goto ak
	}
	bA = aS
al:
	if bA != 0 {
		goto am
	}
e:
	dh = m.G1
	if dh == 1 {
		Z = f
		aa = aR
		ab = aq
		ac = B
		ad = r
		ae = aE
		af = aC
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 2
		goto a
	}
	goto v
aa:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	D = cS
	goto ab
an:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + bB
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = D
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + bB
	goto e
ac:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bv = cZ
	goto ad
ae:
	by = bu
	goto ah
af:
	aF = bw
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2 | 2
	bx = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	if bx != 0 {
		aF = bx
		goto ao
	}
	goto ag
ai:
	bz = c0
	goto aj
ak:
	bA = bz
	goto al
am:
	m.StepsLeft = b - 1
	Fn9089(m, D)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto an
	}
	goto e
w:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = dj
	goto x
y:
	bD = 1
	dl = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if C != dl {
		v = f
		N = E
		O = aG
		P = B
		Q = r
		R = aH
		w = bD
		S = C
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	bE = E + 4
	aI = *(*int32)(unsafe.Add(a, uint32(bE)))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)))
	bF = bE
	bG = 0
	ar = bD
	F = aI + 86
	G = r | r<<5&768
	H = dm
	I = aI + 88
	J = aI + 80
	goto z
B:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if do&128 == 0 {
		goto ap
	}
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+24)))
	bH = dr
aq:
	if uint32(bH) <= uint32(g) {
		v = f
		N = aT
		O = g
		P = aU
		Q = aV
		R = aW
		w = ar
		S = F
		T = G
		U = H
		V = I
		W = J
		X = aX
		Y = aY
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = 0
	ds = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ds+60)))
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	switch bK {
	case 0:
		a2 = bJ
		goto f
	case 1:
		goto ar
	default:
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as+4)))
	bL = as + (dt+bK<<3+15)&-8
	if g <= 53 {
		goto as
	}
	aZ = g - 54
	bO = bL + int32(uint32(aZ)>>9)*80
	bP = bO + 48
	a0 = int32(uint32(aZ)>>6) & 7
	if a0 != 0 {
		goto at
	}
	bR = 0
au:
	dY = *(*int64)(unsafe.Add(a, uint32(bP+a0<<3+16)))
	du = *(*int32)(unsafe.Add(a, uint32(bP)))
	bS = base.I32_wrap_i64(base.I64_popcnt(dY<<(uint(base.I64_extend_i32_u(aZ^-1))%64))) + (du + bR)
av:
	a1 = as + bS<<3
aw:
	if a1 == 0 {
		a2 = bJ
		goto f
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(a1+4))))
	a2 = dv
f:
	bT = 12
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bI+bT))))
	bU = H + g<<2
	dx = *(*int32)(unsafe.Add(a, uint32(bU)))
	dy = *(*int32)(unsafe.Add(a, _consts[64]))
	at = a2
	u = bU
	au = dw
	aJ = dy
	K = dx
	L = h + bT
	goto C
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	bH = dp & 8191
	goto aq
ar:
	a1 = as + 8
	goto aw
as:
	bM = 9
	bN = base.I32_div_s(g, bM)
	dW = *(*int64)(unsafe.Add(a, uint32(bL+bN<<3)))
	bS = base.I32_wrap_i64(int64(uint64(dW)>>(uint(base.I64_extend_i32_u((g-bN*bM)*7))%64))) & 127
	goto av
at:
	dX = *(*int64)(unsafe.Add(a, uint32(bO+56)))
	bQ = 9
	bR = base.I32_wrap_i64(int64(uint64(dX)>>(uint(base.I64_extend_i32_u(a0*bQ-bQ))%64))) & 511
	goto au
D:
	m.StepsLeft = b - 1
	dA = Fn7457(m, aJ, K, L)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		Z = f
		aa = at
		ab = g
		ac = u
		ad = au
		ae = aJ
		af = ar
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 3
		goto a
	}
	aK = dA
	goto E
F:
	bV = dC
	goto G
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bW = au | G
	if bW&at != 0 {
		goto ax
	}
	bX = 8
ay:
	dD = *(*int32)(unsafe.Add(a, uint32(a3+bX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	bY = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	aT = bY
	g = g + bY
	aU = u
	aV = bW
	aW = a3
	aX = K
	aY = L
	goto A
ax:
	bX = 12
	goto ay
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	a4 = bZ
	goto J
K:
	m.StepsLeft = b - 1
	Fn4006(m, 16835025, h)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		Z = a4
		aa = at
		ab = g
		ac = u
		ad = au
		ae = aK
		af = ar
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a5 = x + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	b0 = w + dJ
	*(*int32)(unsafe.Add(a, uint32(a5))) = b0
	b1 = b0
	b2 = a5
	goto O
P:
	m.StepsLeft = b - 1
	Fn5677(m, v, 3160, x)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		Z = v
		aa = b1
		ab = b2
		ac = P
		ad = Q
		ae = R
		af = w
		ag = S
		ah = T
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = 5
		goto a
	}
	goto Q
R:
	m.G0 = h + 16
	goto S
}
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bG, bH, bI, bJ, bK, ab, bL, bM, bN, y, ac, aM, bO, bP, bQ int32
	var bR, bS, bT, bU, L, bV, aN, aO, N, bW, bX, bY, aP, ad, G, bZ int32
	var aQ, b0, b1, O, b2, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, aR, aS, c, z, aT, A, w, B, ae, ch, ci, cj int32
	var ck, cl, cm, cn, g, co, cp, aU, aV, cq, H, x, C, cr, cs, ct int32
	var af, aW, ag, cu, ah, aX, ai, aj, cv, aY, P, cw, cx, cy, cz, cA int32
	var I, cB, cC, cD, cE, cF, ak, al, Q, aZ, a0, cG, cH, cI, cJ, cK int32
	var cL, cM, a1, cN, cO, am, a2, cP, cQ, cR, an, ao, cS, a3, cT, cU int32
	var a4, cV, cW, cX, cY, cZ, c0, c1, J, c2, c3, c4, a5, c5, j, c6 int32
	var a6, c7, a7, c8, K, a8, a9, d, ap, h, k, c9, R, da, db, dc int32
	var dd, de, aq, df, dg, dh, S, ar, ba, di, dj, dk, dl, dm, dn, do int32
	var bb, dp, dq, as, dr, bc, bd, ds, dt, be, du, dv, dw, dx, dy, dz int32
	var dA, at, dB, dC, dD, bf, bg, dE, e, dF, v, dG, dH, dI, dJ, au int32
	var dK, dL, dM, dN, dO, bh, dP, dQ, av, aw, dR, dS, dT, dU, dV, dW int32
	var dX, ax, dY, bi, dZ, d0, ay, d1, d2, bj, d3, D, d4, bk, bl, d5 int32
	var d6, d7, d8, d9, ea, bm, eb, ec, ed, bn, ee, E, ef, eg, eh, ei int32
	var ej, az, ek, el, em, en, eo, bo, ep, eq, aA, aB, er, es, et, eu int32
	var ev, ew, ex, aC, ey, bp, ez, eA, aD, eB, eC, bq, eD, F, eE, br int32
	var bs, eF, eG, eH, eI, eJ, eK, bt, eL, eM, eN, bu, eO, T, eP, eQ int32
	var eR, eS, aE, eT, U, V, W, X, Y, Z, eU, eV, aa, eW, eX, eY int32
	var bv, bw, bx, by, bz, bA, bB, eZ, e0, aF, e1, e2, e3, l, n, o int32
	var p, q, r, s, t, e4, e5, e6, e7, e8, e9, u, fa, fb, fc, bC int32
	var bD, fd, aG, fe, aH, bE, ff, bF, fg, fh, aI, aJ, aK, fi, fj, fk int32
	var fl, fm, fn, aL, fo, fp, fq int32
	_ = eg
	f = 0
	bG = m.G1
	if bG == 2 {
		goto l
	}
	y = l0
	ac = l2
	aM = f
m:
	bO = m.G1
	if bO == 2 {
		goto n
	}
	L = f
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	aO = f
	N = aM
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	ad = y
	G = N
s:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(L == aQ) != 0 {
		goto t
	}
	O = ad
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(L == 1) != 0 {
		goto v
	}
	aG = O
w:
	fe = m.G1
	if fe == 0 {
		goto x
	}
	aH = aG
	bE = G
y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(L == 2) != 0 {
		goto z
	}
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	bM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	y = bL
	ac = bM
	aM = bN
	goto m
b:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aK
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aJ
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	m.StepsLeft = b
	return 0
n:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	L = bU
	goto o
p:
	aN = 2
	aO = base.B2i32(uint32(aN) <= uint32(y))
	N = aN
	goto q
r:
	if aO != 0 {
		aH = y
		bE = N
		goto y
	}
	bX = base.B2i32(y == 0)
	if y == 0 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = bY
D:
	ad = bX
	G = aP
	goto s
C:
	aP = N
	goto D
t:
	m.StepsLeft = b - 1
	b0 = Fn5656(m, ac)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aI = ad
		aJ = G
		aK = 0
		goto b
	}
	O = b0
	goto u
v:
	b3 = m.G1
	if b3 == 2 {
		goto E
	}
	aR = 0
	aS = f
	c = O
	z = f
	aT = f
	A = f
	w = f
	B = f
	ae = G
F:
	ch = m.G1
	if ch == 2 {
		goto G
	}
	g = f
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	H = aR
	x = aS
	C = aT
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	ai = H
	aj = x
L:
	cv = m.G1
	aY = 0
	if base.B2i32(cv == aY)|base.B2i32(g == aY) != 0 {
		goto M
	}
	j = ai
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	d = aj
	ap = z
	h = A
	k = B
P:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	e = ap
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	v = w
T:
	dG = m.G1
	if dG == 0 {
		goto U
	}
V:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
c:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	E = j
Y:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	T = E
ae:
	eP = m.G1
	if eP == 0 {
		goto af
	}
ag:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	aE = d
ai:
	eT = m.G1
	if eT == 0 {
		goto aj
	}
	U = T
	V = aE
	W = e
	X = h
	Y = v
	Z = k
d:
	eU = m.G1
	if eU == 0 {
		goto ak
	}
	aa = c
al:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	eY = m.G1
	if eY == 0 {
		goto ao
	}
	bv = U
	bw = V
	bx = aa
	by = W
	bz = X
	bA = Y
	bB = Z
ap:
	eZ = m.G1
	if eZ == 0 {
		goto aq
	}
	aF = bx
ar:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
at:
	e3 = m.G1
	if e3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = 1
	fd = m.G1
	if fd == bD {
		aI = O
		aJ = G
		aK = bD
		goto b
	}
	aG = bC
	goto w
E:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 36
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = cg
	aS = b9
	c = b8
	z = cb
	aT = ca
	A = cc
	w = cd
	B = ce
	ae = cf
	goto F
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = t
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	bC = 0
	goto e
G:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	g = cn
	goto H
I:
	cp = m.G0
	aU = cp - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aV+86))))
	H = base.B2i32(cq&32 == 0)
	x = aV
	C = aU
	goto J
K:
	if H == 0 {
		goto av
	}
aw:
	af = *(*int32)(unsafe.Add(a, uint32(x+80)))
	aW = 0
	ag = base.B2i32(af == aW)
	if ag == aW {
		goto ax
	}
	aX = af
ay:
	ai = ag
	aj = aX
	goto L
av:
	cs = *(*int32)(unsafe.Add(a, uint32(x+104)))
	if cs != 0 {
		U = H
		V = x
		W = z
		X = A
		Y = w
		Z = B
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x+108)))
	if ct != c {
		U = H
		V = x
		W = z
		X = A
		Y = w
		Z = B
		goto d
	}
	goto aw
ax:
	cu = *(*int32)(unsafe.Add(a, uint32(af+8)))
	ah = cu & -3
	if ah != 0 {
		bv = ag
		bw = ah
		bx = c
		by = z
		bz = A
		bA = w
		bB = B
		goto ap
	}
	aX = ah
	goto ay
M:
	P = 0
	cw = m.G1
	if cw == 2 {
		goto az
	}
	ak = P
	al = 16
	Q = 17968336
	aZ = P
	a0 = P
aA:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	a1 = P
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	an = aZ
	ao = a0
aE:
	cS = m.G1
	a3 = 0
	if base.B2i32(cS == a3)|base.B2i32(a1 == a3) != 0 {
		goto aF
	}
	a4 = Q
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c5 = m.G1
	if c5 == 1 {
		l = ai
		n = aj
		o = c
		p = z
		q = A
		r = w
		s = B
		t = 0
		goto a
	}
	j = a5
	goto N
az:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ak = cB
	al = cC
	Q = cD
	aZ = cF
	a0 = cE
	goto aA
aI:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = an
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	a5 = 0
	goto f
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a1 = cM
	goto aC
aD:
	cO = m.G0
	am = cO - 16
	m.G0 = am
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	cP = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+328)))
	an = cR
	ao = am
	goto aE
aF:
	m.StepsLeft = b - 1
	cT = Fn4467(m, an, ak, al, Q)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aI
	}
	a4 = cT
	goto aG
aH:
	m.G0 = ao + 16
	a5 = a4
	goto f
O:
	a6 = j + 20
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	a7 = c7 & 1
	if a7 == 0 {
		goto aJ
	}
	K = a6
aK:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	a9 = K + 8
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	d = K
	ap = a7
	h = K + 4
	k = a9
	goto P
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	K = c8
	goto aK
Q:
	R = 0
	da = m.G1
	if da == 2 {
		goto aL
	}
	S = R
	ar = R
	ba = R
aM:
	di = m.G1
	if di == 2 {
		goto aN
	}
	bb = R
aO:
	dp = m.G1
	if dp == 0 {
		goto aP
	}
	as = ba
aQ:
	dr = m.G1
	bc = 0
	if base.B2i32(dr == bc)|base.B2i32(bb == bc) != 0 {
		goto aR
	}
	be = S
aS:
	du = m.G1
	if du == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dE = m.G1
	if dE == bg {
		l = j
		n = d
		o = c
		p = ap
		q = h
		r = w
		s = k
		t = bg
		goto a
	}
	e = bf
	goto R
aL:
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
	ba = dh
	goto aM
aU:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bd
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(at))) = S
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bf = 0
	goto g
aN:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bb = do
	goto aO
aP:
	dq = *(*int32)(unsafe.Add(a, _consts[62]))
	as = dq
	goto aQ
aR:
	bd = 0
	m.StepsLeft = b - 1
	ds = Fn7545(m, as, S, ar, bd)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aU
	}
	be = ds
	goto aS
aT:
	bf = be
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	v = base.B2i32(e == 0)
	goto T
U:
	if v != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4460(m, j, e)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = j
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 2
		goto a
	}
	goto c
X:
	au = 0
	dK = m.G1
	if dK == 2 {
		goto aV
	}
	av = au
	aw = au
aW:
	dR = m.G1
	if dR == 2 {
		goto aX
	}
	ax = au
aY:
	dY = m.G1
	bi = 0
	if base.B2i32(dY == bi)|base.B2i32(ax == bi) != 0 {
		goto aZ
	}
	ay = aw
a0:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ax == 1) != 0 {
		goto a1
	}
	D = av
a2:
	d4 = m.G1
	if d4 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		l = j
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 3
		goto a
	}
	E = bn
	goto Y
aV:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bh)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	av = dP
	aw = dQ
	goto aW
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bl
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bn = 0
	goto h
aX:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ax = dX
	goto aY
aZ:
	m.StepsLeft = b - 1
	dZ = Fn4585(m, 48)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bk = aw
		bl = 0
		goto i
	}
	ay = dZ
	goto a0
a1:
	m.StepsLeft = b - 1
	d2 = Fn4585(m, 24)
	a = m.M
	b = m.StepsLeft
	bj = 1
	d3 = m.G1
	if d3 == bj {
		bk = ay
		bl = bj
		goto i
	}
	D = d2
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ay
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 18081440
	*(*int64)(unsafe.Add(a, uint32(D))) = 770
	bn = D
	goto h
Z:
	m.StepsLeft = b - 1
	eg = Fn7460(m, E, 2, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = E
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 4
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	goto ac
ad:
	az = 0
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	aA = az
	aB = az
a5:
	er = m.G1
	if er == 2 {
		goto a6
	}
	aC = az
a7:
	ey = m.G1
	bp = 0
	if base.B2i32(ey == bp)|base.B2i32(aC == bp) != 0 {
		goto a8
	}
	aD = aB
a9:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aC == 1) != 0 {
		goto ba
	}
	F = aA
bb:
	eE = m.G1
	if eE == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eO = m.G1
	if eO == 1 {
		l = E
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 5
		goto a
	}
	T = bu
	goto ae
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bo)))
	eq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aA = ep
	aB = eq
	goto a5
k:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bs
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aA
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bu = 0
	goto j
a6:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aC = ex
	goto a7
a8:
	m.StepsLeft = b - 1
	ez = Fn4585(m, 48)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		br = aB
		bs = 0
		goto k
	}
	aD = ez
	goto a9
ba:
	m.StepsLeft = b - 1
	eC = Fn4585(m, 24)
	a = m.M
	b = m.StepsLeft
	bq = 1
	eD = m.G1
	if eD == bq {
		br = aD
		bs = bq
		goto k
	}
	F = eC
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 18081440
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	bu = F
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	goto ag
ah:
	m.StepsLeft = b - 1
	eR = Fn5425(m, d, c, ae)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		l = T
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 6
		goto a
	}
	aE = eR
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	m.G0 = C + 16
	bC = aE
	goto e
ak:
	eV = *(*int32)(unsafe.Add(a, _consts[55]))
	aa = eV
	goto al
am:
	m.StepsLeft = b - 1
	Fn3986(m, aa, 16832007, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		l = U
		n = V
		o = aa
		p = W
		q = X
		r = Y
		s = Z
		t = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	e0 = *(*int32)(unsafe.Add(a, _consts[55]))
	aF = e0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3986(m, aF, 16884463, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		l = bv
		n = bw
		o = aF
		p = by
		q = bz
		r = bA
		s = bB
		t = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return aG
z:
	bF = 1
	m.StepsLeft = b - 1
	Fn8594(m, aH, 0, bF)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == bF {
		aI = aH
		aJ = bE
		aK = 2
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bu, bv, bw, bx, by, Q, bz, bA, bB, bC, f, c, aJ, s, bD int32
	var bE, bF, bG, bH, bI, bJ, n, bK, R, bL, S, bM, t, bN, aK, bO int32
	var bP, o, bQ, aL, aM, aj, bR, bS, aN, bT, ak, bU, u, aO, v, bV int32
	var T, bW, aP, aQ, aR, al, am, bX, bY, bZ, an, b0, ao, U, b1, V int32
	var b2, ap, b3, b4, b5, b6, b7, aq, b8, b9, ca, w, aS, aT, cb, cc int32
	var cd, ce, cf, cg, ch, aU, ci, aV, cj, W, X, ck, aW, ar, cl, cm int32
	var i, cn, as, aX, co, aY, aZ, cp, cq, cr, cs, ct, cu, at, cv, cw int32
	var cx, a0, cy, au, cz, x, a1, a2, cA, Y, cB, a3, av, aw, a4, cC int32
	var cD, cE, cF, cG, cH, y, cI, cJ, cK, cL, cM, p, a5, g, a6, ax int32
	var cN, cO, cP, cQ, cR, cS, cT, q, cU, cV, a7, Z, z, cW, a8, a9 int32
	var cX, aa, A, j, cY, ba, ay, cZ, c0, d, c1, az, bb, c2, bc, bd int32
	var c3, be, e, bf, B, c4, bg, c5, c6, C, c7, bh, c8, c9, bi, da int32
	var aA, db, ab, dc, bj, dd, de, df, dg, dh, ac, di, dj, dk, dl, aB int32
	var aC, aD, bk, dm, dn, do, dp, dq, dr, ds, aE, dt, du, r, ad, ae int32
	var k, dv, bl, dw, dx, dy, dz, aF, dA, aG, dB, dC, bm, dD, bn, bo int32
	var dE, dF, dG, dH, dI, dJ, af, dK, dL, dM, bp, dN, aH, dO, l, ag int32
	var D, dP, ah, dQ, dR, dS, dT, aI, dU, dV, dW, bq, br, dX, E, F int32
	var G, H, I, dY, dZ, d0, d1, d2, d3, J, d4, d5, d6, bs, d7, bt int32
	var K, d8, L, N, O, P, d9, ea, eb, ec, ed, ee, ai, ef, eg, eh int32
	h = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	f = l0
	c = l1
	aJ = h
	s = h
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	n = h
n:
	bK = m.G1
	if bK != 0 {
		goto o
	}
	R = base.B2i32(f&1 == 0)
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	S = R
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	t = S
t:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(n == aK) != 0 {
		goto u
	}
	o = s
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	aj = f
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	ak = aj
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	u = ak
	aO = t
	v = o
B:
	bV = m.G1
	if bV != 0 {
		goto C
	}
	T = base.B2i32(c == 0)
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	am = T
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	an = u
H:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	ao = an
	U = am
J:
	b1 = m.G1
	if b1 != 0 {
		goto K
	}
	V = ao >> 1
L:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	au = V
N:
	cz = m.G1
	if cz == 0 {
		av = au
		aw = U
		a4 = v
		goto O
	}
	x = au
	a1 = U
	a2 = v
P:
	cA = m.G1
	if cA == 0 {
		goto Q
	}
	a3 = a1
R:
	av = x
	aw = a3
	a4 = a2
O:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
	bt = aw
T:
	K = bt
c:
	d8 = m.G1
	if d8 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f = bz
	c = bC
	aJ = bA
	s = bB
	goto l
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = P
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = O
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	m.StepsLeft = b
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	n = bJ
	goto n
o:
	R = aJ
	goto p
q:
	if R != 0 {
		x = f
		a1 = R
		a2 = s
		goto P
	}
	S = base.B2i32(c&1 == 0)
	goto r
s:
	if S != 0 {
		u = f
		aO = S
		v = s
		goto B
	}
	t = 1
	goto t
u:
	m.StepsLeft = b - 1
	bO = Fn5910(m, f, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		L = f
		N = t
		O = s
		P = 0
		goto a
	}
	o = bO
	goto v
w:
	if o == 1 {
		K = t
		goto c
	}
	aL = 0
	aM = base.B2i32(f^c < aL)
	if aM != aL {
		aj = aM
		goto x
	}
	m.StepsLeft = b
	return o
y:
	m.StepsLeft = b - 1
	bS = Fn5912(m, o, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bT = m.G1
	if bT == aN {
		L = aj
		N = t
		O = o
		P = aN
		goto a
	}
	ak = bS
	goto z
A:
	m.StepsLeft = b
	return ak
C:
	T = aO
	goto D
E:
	if T != 0 {
		al = T
		goto e
	}
	aP = c & 2
	if aP != 0 {
		al = aP
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(aQ&31 == 10)
	if aQ&31 == 10 {
		ao = u
		U = aR
		goto J
	}
	al = aR
e:
	am = al
	goto F
G:
	m.StepsLeft = b - 1
	bY = Fn5967(m, u, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		L = u
		N = am
		O = v
		P = 2
		goto a
	}
	an = bY
	goto H
I:
	m.StepsLeft = b
	return an
K:
	V = ao
	goto L
M:
	ap = 0
	b3 = m.G1
	if b3 == 2 {
		goto V
	}
	w = V
	aS = ap
	aT = ap
W:
	cb = m.G1
	if cb == 2 {
		goto X
	}
	aU = ap
Y:
	ci = m.G1
	if ci == 0 {
		goto Z
	}
	W = aS
	X = aT
aa:
	ck = m.G1
	aW = 0
	if base.B2i32(ck == aW)|base.B2i32(aU == aW) != 0 {
		goto ab
	}
	i = W
ac:
	cn = m.G1
	if cn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		L = V
		N = U
		O = v
		P = 3
		goto a
	}
	au = a0
	goto N
V:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	w = b8
	aS = b9
	aT = ca
	goto W
ae:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = X
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	a0 = 0
	goto f
X:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aU = ch
	goto Y
Z:
	aV = w >> 31
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	W = cj
	X = aV ^ w - aV
	goto aa
ab:
	ar = 1
	m.StepsLeft = b - 1
	cl = Fn3245(m, W, ar, ar)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == ar {
		goto ae
	}
	i = cl
	goto ac
ad:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as&16384 != 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(co))) = X
	aY = as
	aZ = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aZ
	if w < 0 {
		goto ah
	}
ai:
	a0 = i
	goto f
af:
	aX = as&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	aY = aX
	aZ = X
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = aY & -8193
	goto ai
Q:
	Y = 2
	if x == 0 {
		K = Y
		goto c
	}
	if x&2 != 0 {
		K = Y
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if cB&31 != 10 {
		K = Y
		goto c
	}
	a3 = Y
	goto R
S:
	cD = m.G1
	if cD == 2 {
		goto aj
	}
	p = c
	a5 = h
	g = av
	a6 = h
	ax = h
ak:
	cN = m.G1
	if cN == 2 {
		goto al
	}
	q = h
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	Z = a5
	z = a6
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	aa = p
	A = Z
	j = ax
aq:
	cY = m.G1
	ba = 0
	if base.B2i32(cY == ba)|base.B2i32(q == ba) != 0 {
		goto ar
	}
	d = aa
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	e = d
	bf = A
	B = j
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	C = bf
aw:
	c7 = m.G1
	if C != 0 {
		goto ax
	}
	bh = 1
ay:
	if bh != 0 {
		goto az
	}
	ab = C
aA:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(q == 2) != 0 {
		goto aB
	}
	aH = e
aC:
	dO = m.G1
	if dO == 0 {
		br = aH
		goto aD
	}
	l = aH
	ag = ab
	D = B
d:
	dP = m.G1
	if dP != 0 {
		goto aE
	}
	ah = z + 12
aF:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(q == 3) != 0 {
		goto aG
	}
aH:
	dS = m.G1
	if dS == 0 {
		goto aI
	}
	aI = g
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(q == 4) != 0 {
		goto aK
	}
	bq = l
aL:
	br = bq
aD:
	dX = m.G1
	if dX == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d7 = m.G1
	if d7 == 1 {
		L = av
		N = aw
		O = a4
		P = 4
		goto a
	}
	bt = bs
	goto T
aj:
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
	p = cM
	a5 = cJ
	g = cI
	a6 = cK
	ax = cL
	goto ak
b:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = I
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bs = 0
	goto g
al:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	q = cT
	goto am
an:
	cV = m.G0
	a7 = cV - 16
	m.G0 = a7
	Z = base.B2i32(p&1 == 0)
	z = a7
	goto ao
ap:
	if Z != 0 {
		e = p
		bf = Z
		B = ax
		goto au
	}
	a8 = p >> 1
	a9 = p >> 31
	cX = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = cX
	A = a8 ^ a9 - a9
	j = a8
	goto aq
ar:
	ay = 1
	m.StepsLeft = b - 1
	cZ = Fn3245(m, aa, ay, ay)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == ay {
		E = aa
		F = A
		G = g
		H = j
		I = 0
		goto b
	}
	d = cZ
	goto as
at:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&16384 != 0 {
		goto aN
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = A
	bc = az
	bd = 1
aO:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bd
	c3 = base.B2i32(0 <= j)
	if 0 <= j {
		l = d
		ag = c3
		D = j
		goto d
	}
	be = bc & -8193
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	l = d
	ag = be
	D = j
	goto d
aN:
	bb = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	bc = bb
	bd = A
	goto aO
av:
	if e == 0 {
		goto h
	}
	if e&2 != 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	c5 = base.B2i32(bg&31 == 10)
	if bg&31 == 10 {
		l = e
		ag = c5
		D = B
		goto d
	}
h:
	c6 = *(*int32)(unsafe.Add(a, _consts[65]))
	C = c6
	goto aw
ax:
	bh = c7
	goto ay
az:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(q == 1) != 0 {
		goto aP
	}
	aA = C
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
aS:
	ab = aA
	goto aA
aP:
	m.StepsLeft = b - 1
	c9 = Fn7932(m, 16829882, 9)
	a = m.M
	b = m.StepsLeft
	bi = 1
	da = m.G1
	if da == bi {
		E = e
		F = C
		G = g
		H = B
		I = bi
		goto b
	}
	aA = c9
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[65])) = aA
	goto aS
aB:
	bj = 0
	dd = m.G1
	if dd == 2 {
		goto aT
	}
	aB = g
	aC = e
	aD = ab
	bk = bj
aU:
	dm = m.G1
	if dm == 2 {
		goto aV
	}
	aE = bj
aW:
	dt = m.G1
	if dt == 0 {
		goto aX
	}
	ad = aB
	ae = aC
	k = bk
aY:
	dv = m.G1
	bl = 0
	if base.B2i32(dv == bl)|base.B2i32(aE == bl) != 0 {
		goto aZ
	}
a0:
	dx = m.G1
	if dx == 0 {
		goto a1
	}
	aF = ad
a2:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
	bm = ae
a4:
	dD = m.G1
	if dD == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		E = e
		F = ab
		G = g
		H = B
		I = 2
		goto b
	}
	aH = bp
	goto aC
aT:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	dj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aB = di
	aC = dj
	aD = dk
	bk = dl
	goto aU
j:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bo
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bn
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = k
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	bp = 0
	goto i
aV:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aE = ds
	goto aW
aX:
	du = m.G0
	r = du - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aB
	ad = r + 12
	ae = r + 8
	k = r
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5876(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bn = ad
		bo = 0
		goto j
	}
	goto a0
a1:
	dy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aF = dz
	goto a2
a3:
	aG = 1
	m.StepsLeft = b - 1
	dB = Fn8618(m, aF, aD, aG, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == aG {
		bn = aF
		bo = aG
		goto j
	}
	bm = dB
	goto a4
a5:
	m.G0 = k + 16
	bp = bm
	goto i
aE:
	ah = ag
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3316(m, g, l, 0, ah)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		E = l
		F = ah
		G = g
		H = D
		I = 3
		goto b
	}
	goto aH
aI:
	dT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aI = dT
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn3260(m, aI)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		E = l
		F = ah
		G = aI
		H = D
		I = 4
		goto b
	}
	bq = dV
	goto aL
aM:
	m.G0 = z + 16
	bs = br
	goto g
U:
	m.StepsLeft = b
	return K
}
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = 16992553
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
	dp = *(*int32)(unsafe.Add(a, _consts[62]))
	aH = dp
	goto aN
aO:
	bn = 0
	m.StepsLeft = b - 1
	dr = Fn7545(m, aH, O, aG, bn)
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
	by = P<<3 + 18072080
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
	dK = Fn7558(m, c, 16777336, aJ)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[52]))
	R = d3
	goto aZ
a0:
	bE = 0
	m.StepsLeft = b - 1
	Fn3986(m, R, 16845204, bE)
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
	d8 = Fn9833(m, F)
	a = m.M
	b = m.StepsLeft
	aP = d8
	goto a5
a6:
	m.StepsLeft = b - 1
	ea = Fn7558(m, S, F, aP)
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
	er = Fn7558(m, c, 18072068, 4)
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
	eu = Fn7558(m, c, 16987498, bV)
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
	b6 = ad<<3 + 18072080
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
	eC = Fn7558(m, c, 16777336, b9)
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
	eV = *(*int32)(unsafe.Add(a, _consts[52]))
	af = eV
	goto bg
bh:
	cd = 0
	m.StepsLeft = b - 1
	Fn3986(m, af, 16845204, cd)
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
	e0 = Fn9833(m, H)
	a = m.M
	b = m.StepsLeft
	aY = e0
	goto bm
bn:
	m.StepsLeft = b - 1
	e2 = Fn7558(m, ag, H, aY)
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
	fj = Fn7558(m, c, 18072068, 4)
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
	a2 = 17005079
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
	fG = Fn7433(m, a1, a2, L)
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
	fY = Fn5071(m, cC, au, as)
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
	gn = *(*int32)(unsafe.Add(a, _consts[66]))
	bc = gn
	bd = aw + 12
	be = aw
	goto bF
bG:
	cI = 1
	m.StepsLeft = b - 1
	gq = Fn8705(m, ba, bc, cI, bd)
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
func Fn6335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = Fn6335(m, g, x, h, i)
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
	bj = Fn5861(m, B, 43, 36)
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
	bu = Fn5861(m, C, 43, 36)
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
	bN = Fn5861(m, H, 76, 32)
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
func Fn6352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	co = *(*int32)(unsafe.Add(a, _consts[67]))
	X = c + e
	Y = co
	Z = E + 12
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn7532(m, c, X, Y, Z)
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
	cv = Fn7928(m, c, e, x, az)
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
	cP = Fn7931(m, ab, aB, aC, bd)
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
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[68]))))
	if 3 <= uint32(e) {
		goto as
	}
	bg = 2
at:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[68]))))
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
	S = int32(*(*int16)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[69]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[70]))))
	aE = base.B2i32(y != bh)
	if y != bh {
		G = c
		H = S + 18072600
		I = aE
		J = y
		goto c
	}
	bi = S + 18072601
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[71]))))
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
	aH = S + 18072602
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
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[68]))))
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
	dg = Fn5424(m, h, df)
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
	dd = Fn6331(m, f, h, 0)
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
	dr = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(dr) <= uint32(T) {
		aW = al
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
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
	dB = Fn5861(m, an, 101, 28)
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
	dH = Fn6195(m, d, U)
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
	d8 = Fn6269(m, ap, a1, aq, z)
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
	ev = Fn5861(m, au, 108, 24)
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
	eB = Fn6207(m, f, a3, as)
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
func Fn6361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn6197(m, b, 17010539, i)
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
	Fn6199(m, b, 321, 7944)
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
	cJ = Fn4468(m, bo, 16)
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
	cM = Fn4468(m, aB, aB)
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
	aE = 16862285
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
	dp = Fn5025(m, Z)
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
	dy = Fn3985(m, aL, aM, aJ, aI, ab, aE, Y)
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
	d5 = Fn4606(m, ae, aO, aP, bT)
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
func Fn6658(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3051(m, c)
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
	Fn6623(m, c)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[73]))
	if c1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c2 = Fn4484(m, e)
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
	c6 = Fn7393(m, n)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[74]))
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
	dc = Fn4474(m, e)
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
	Fn6623(m, c)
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
	bm = *(*int32)(unsafe.Add(a, _consts[73]))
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
	dv = Fn4441(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = dv
aH:
	bp = 0
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	du = *(*int32)(unsafe.Add(a, _consts[76]))
	if du == 0 {
		goto aN
	}
	goto aG
aI:
	bq = 2
	dA = m.G0
	al = dA - 16
	m.G0 = al
	dB = *(*int32)(unsafe.Add(a, _consts[77]))
	br = *(*int32)(unsafe.Add(a, _consts[73]))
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
	bv = *(*int32)(unsafe.Add(a, _consts[77]))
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
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	d9 = *(*int32)(unsafe.Add(a, _consts[77]))
	bH = *(*int32)(unsafe.Add(a, _consts[73]))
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
	az = 3713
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
	Fn4584(m, ay, az, aA, bN)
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
	aE = 3713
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
	bS = *(*int32)(unsafe.Add(a, _consts[73]))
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
	e3 = Fn4441(m, aJ)
	a = m.M
	b = m.StepsLeft
	bU = e3
by:
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	e2 = *(*int32)(unsafe.Add(a, _consts[76]))
	if e2 == 0 {
		goto bz
	}
	goto bx
bl:
	bW = 1
	m.StepsLeft = b - 1
	Fn4584(m, j, aE, aF, bW)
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
	fc = Fn4588(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = fc
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4006(m, 16821211, p)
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
	Fn3051(m, q)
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
	gg = *(*int32)(unsafe.Add(a, _consts[73]))
	if gg != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	gh = Fn4484(m, f)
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
	gl = Fn7393(m, r)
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
	gp = *(*int32)(unsafe.Add(a, _consts[74]))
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
	gs = Fn4474(m, f)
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
	Fn6623(m, q)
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
func Fn7024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cp = Fn7615(m, X, aD, Y)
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
	Fn7601(m, Z, X)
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
	cG = Fn7042(m, d, A)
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
	c7 = Fn7615(m, af, aO, ag)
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
	Fn7601(m, ah, af)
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
	do = Fn7043(m, ai, aj, 2)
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
	du = Fn5894(m, G)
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
	dz = Fn5894(m, C)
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
	dE = Fn7044(m, l, an, am, 2)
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
	dI = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = dI
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3986(m, ao, 16909718, 0)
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
	Fn8594(m, O, bA, 2)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = dQ
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3986(m, a5, 16909718, 0)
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
func Fn7343(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7557(m, c)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[78]))
	J = b0
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn6068(m, n, J)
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
	b7 = Fn7313(m, c, n)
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
	cc = *(*int32)(unsafe.Add(a, _consts[79]))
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
	cx = Fn8628(m, al, aj, N, aZ)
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
	c5 = Fn8628(m, aq, ao, Q, a8)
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
	Fn7557(m, c)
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
	if X == 18079884 {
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
	Fn4012(m, W, 18079884)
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
	dx = *(*int32)(unsafe.Add(a, uint32(aw<<3)+uint32(_consts[80])))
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
	Fn7360(m, c, l)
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
	if aa == 18079884 {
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
	Fn4012(m, D, 18079884)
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
	Fn7500(m, ab)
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
	Fn4096(m, c)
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
	dR = *(*int32)(unsafe.Add(a, _consts[55]))
	ac = dR
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3986(m, ac, 16841422, 0)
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
	dW = *(*int32)(unsafe.Add(a, _consts[52]))
	ad = dW
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3986(m, ad, 16881021, 0)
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
	Fn4013(m, ae, 16796388)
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
	Fn4013(m, aO, 16796388)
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
func Fn7366(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7557(m, c)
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
	bX = base.B2i32(J == 18079884)
	if J == 18079884 {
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
	Fn4012(m, F, 18079884)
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
	ag = 18079884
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
	cs = Fn4467(m, ar, ao, ap, ag)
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
	cJ = Fn7485(m, D, i, t)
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
	if ah == 18079884 {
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
	Fn4012(m, v, 18079884)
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
	Fn7297(m, c, 4119, ai)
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
	Fn4537(m, c)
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
	Fn4537(m, e)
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
	Fn4096(m, c)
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
	Fn4013(m, c, 16796388)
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
	Fn4013(m, H, 16796388)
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
	dd = *(*int32)(unsafe.Add(a, _consts[55]))
	aF = dd
	goto U
V:
	m.StepsLeft = b - 1
	Fn3986(m, aF, 16841317, 0)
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
func Fn7598(m *base.Module, l0 int32, l1 int32) int32 {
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
	bY = Fn6087(m, j, 5, 16860535, 3377)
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
	b3 = Fn3593(m, c, r)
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
	cc = *(*int32)(unsafe.Add(a, _consts[62]))
	W = cc
	n = cb
	p = i + l
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn7520(m, W, 0, p, d)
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
	cr = Fn3561(m, c)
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
	cu = *(*int32)(unsafe.Add(a, _consts[60]))
	if cu <= aT {
		ad = 0
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[61])))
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
	cD = Fn3561(m, t)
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
	cG = *(*int32)(unsafe.Add(a, _consts[60]))
	if cG <= bb {
		as = 0
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[61])))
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
	Fn7557(m, q)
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
	c6 = Fn3583(m, ai)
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
	Fn3589(m, q, ai)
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
	Fn4096(m, q)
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
	dr = *(*int32)(unsafe.Add(a, _consts[52]))
	ax = dr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3986(m, ax, 16862425, 0)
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
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b3 = Fn7823(m, G, x, 40960)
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
	Fn7524(m, e)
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
	cx = Fn3561(m, e)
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
	cA = Fn3568(m, ap)
	a = m.M
	b = m.StepsLeft
	aZ = cA + 12
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cB
	goto ax
az:
	m.StepsLeft = b - 1
	Fn7514(m, e, O, 0, ar)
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
	cV = Fn3561(m, d)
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
	cY = *(*int32)(unsafe.Add(a, _consts[60]))
	if cY <= ba {
		T = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[61])))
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
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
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
	c7 = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn7824(m, d, d, E, c)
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
	dt = Fn7825(m, d, af, c)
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
	Fn7577(m, d, ag)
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
	dC = *(*int32)(unsafe.Add(a, _consts[82]))
	aJ = dC
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3986(m, aJ, 16816166, f)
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
func Fn7741(m *base.Module, l0 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[62]))
	U = bQ
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn7550(m, U, s)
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
	bZ = Fn3561(m, c)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[60]))
	if b2 <= aN {
		ah = 0
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN<<4)+uint32(_consts[61])))
	ah = b3
c:
	aO = c + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b5 = *(*int32)(unsafe.Add(a, _consts[62]))
	O = c + 16
	X = b5
	Y = aO
	Z = b4
	g = ah
	goto z
A:
	m.StepsLeft = b - 1
	b7 = Fn7520(m, X, 0, Z, g)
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
	cf = Fn7595(m, c)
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
	cJ = Fn7095(m, ad, at, au)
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
	c2 = Fn3601(m, x, d, g)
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
func Fn7785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bL, bM, bN, bO, bP, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, G, H, A, I, a1, as, Y, a2, J, Z, aa, b1, b2, b3 int32
	var b4, b5, b6, b7, k, b8, b9, a3, c, K, ca, ab, ac, cb, a4, L int32
	var ad, cc, cd, a5, ce, cf, a6, N, cg, at, ch, a7, a8, a9, ba, au int32
	var d, ci, av, cj, ck, ae, bb, bc, af, e, g, f, i, cl, bd, be int32
	var bf, bg, O, x, P, bh, cm, B, cn, bi, ag, co, aw, cp, cq, ah int32
	var cr, cs, ct, ax, cu, bj, cv, bk, ay, y, cw, cx, bl, ai, bm, z int32
	var az, C, cy, bn, bo, bp, aj, ak, cz, bq, cA, cB, aA, cC, br, al int32
	var aB, am, cD, bs, aC, bt, Q, aD, cE, bu, bv, aE, aF, bw, aG, cF int32
	var aH, bx, by, bz, R, bA, S, D, cG, T, cH, bB, an, cI, bC, cJ int32
	var cK, bD, bE, E, cL, bF, ao, cM, bG, cN, cO, ap, cP, U, cQ, bH int32
	var cR, cS, aI, cT, aq, cU, bI, cV, cW, bJ, V, W, F, X, cX, ar int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, cY, bK, cZ, c0, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, c1, c2, a0, c3, c4, c5, n, o, p, q, r int32
	var s, t, u, v, w, c6, c7, c8, c9, da, db, j, dc, dd, de int32
	l = 0
	bL = m.G1
	if bL == 2 {
		goto d
	}
	G = l0
	H = l1
	A = l2
	I = l
	a1 = l
	as = l
	Y = l
	a2 = l
	J = l
	Z = l
	aa = l
e:
	b1 = m.G1
	if b1 == 2 {
		goto f
	}
	k = l
g:
	b8 = m.G1
	if b8 == 0 {
		goto h
	}
	c = a1
	K = a2
i:
	ca = m.G1
	if ca == 0 {
		goto j
	}
	ab = G
	ac = as
k:
	cb = m.G1
	if cb == 0 {
		goto l
	}
	L = ab
	ad = H
m:
	cc = m.G1
	if cc|ad == 0 {
		N = L >> 1
		goto n
	}
	cd = m.G1
	a5 = 0
	if base.B2i32(cd == a5)|base.B2i32(k == a5) != 0 {
		goto o
	}
	a6 = L
p:
	N = a6
n:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	a8 = ad
	a9 = ac
r:
	ba = N
	au = a8
	d = a9
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	af = ba
	e = Y
	g = K
	f = Z
	i = aa
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	be = af
	bf = au
	bg = I
w:
	O = be
	x = bf
	P = bg
	bh = J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm != 0 {
		goto y
	}
	B = base.B2i32(uint32(O) < 1073741569)
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	ag = O
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	ah = P
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	bk = ag
F:
	ay = bk
	y = ah
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	z = ay
	az = x
	C = B
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	aj = z
	ak = az
K:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 2) != 0 {
		goto L
	}
	aA = y
M:
	cC = m.G1
	if cC == 0 {
		V = aj
		W = ak
		F = aA
		X = C
		goto b
	}
	br = aj
	al = ak
	aB = aA
	am = C
N:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	aC = br
	bt = al
	Q = aB
	aD = am
P:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	bv = bt
R:
	aE = aC
	aF = bv
	bw = Q
	aG = aD
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	R = aE
	bA = aF
	S = bw
	D = aG
U:
	cG = m.G1
	if cG != 0 {
		goto V
	}
	T = base.B2i32(R == 0)
W:
	cH = m.G1
	if cH == 0 {
		goto X
	}
	an = R
Y:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 3) != 0 {
		goto Z
	}
	bD = S
aa:
	bE = an
	E = bD
ab:
	cL = m.G1
	if cL == 0 {
		goto ac
	}
	ao = bE
ad:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 4) != 0 {
		goto ae
	}
	ap = ao
af:
	cP = m.G1
	if cP == 0 {
		goto ag
	}
	U = T
ah:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 5) != 0 {
		goto ai
	}
	aI = ap
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	aq = aI
al:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 6) != 0 {
		goto am
	}
	bJ = E
an:
	V = aq
	W = U
	F = bJ
	X = D
b:
	cX = m.G1
	if cX == 0 {
		goto ao
	}
	ar = V
	aJ = W
	aK = F
	aL = d
	aM = e
	aN = g
	aO = X
	aP = f
	aQ = i
ap:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(k == 7) != 0 {
		goto aq
	}
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
	aR = ar
	aS = aJ
	aT = aK
	aU = aL
	aV = aM
	aW = aN
	aX = aO
	aY = aP
	aZ = aQ
c:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	a0 = aR
au:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 8) != 0 {
		goto av
	}
aw:
	c5 = m.G1
	if c5 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 44
	bP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = bQ
	H = b0
	A = bR
	I = bT
	a1 = bS
	as = bU
	Y = bV
	a2 = bW
	J = bX
	Z = bY
	aa = bZ
	goto e
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = w
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = v
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 44
	m.StepsLeft = b
	return 0
f:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	k = b7
	goto g
h:
	b9 = m.G0
	a3 = b9 - 96
	m.G0 = a3
	c = a3
	K = base.B2i32(2 <= uint32(G))
	goto i
j:
	if K != 0 {
		ar = G
		aJ = H
		aK = I
		aL = as
		aM = Y
		aN = K
		aO = J
		aP = Z
		aQ = aa
		goto ap
	}
	ab = base.B2i32(G == 0)
	ac = 16
	goto k
l:
	if ab != 0 {
		ba = ab
		au = H
		d = ac
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	L = a4
	ad = base.B2i32(a4&1 == 0)
	goto m
o:
	m.StepsLeft = b - 1
	ce = Fn5894(m, L)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = L
		o = ad
		p = I
		q = ac
		r = Y
		s = K
		t = J
		u = Z
		v = aa
		w = 0
		goto a
	}
	a6 = ce
	goto p
q:
	at = 0
	ch = base.B2i32(at < N)
	if at < N {
		goto ay
	}
	a7 = at
az:
	a8 = ch
	a9 = a7
	goto r
ay:
	a7 = N
	goto az
t:
	av = A + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if cj&32 != 0 {
		goto aA
	}
	ae = av
aB:
	bb = A + 12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = base.B2i32(uint32(bc+ae) <= uint32(ae))
	e = ae
	g = av
	f = bc
	i = bb
	goto u
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	ae = ck
	goto aB
v:
	if af != 0 {
		br = af
		al = au
		aB = I
		am = J
		goto N
	}
	bd = 0
	be = bd
	bf = bd
	bg = 1
	goto w
y:
	B = bh
	goto z
A:
	if B != 0 {
		ay = O
		y = P
		goto G
	}
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O<<(uint(bi)%32) | bi
	ag = c + 80
	goto B
C:
	aw = 1
	m.StepsLeft = b - 1
	cp = Fn8618(m, P, 43, aw, ag)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aw {
		n = ag
		o = x
		p = P
		q = d
		r = e
		s = g
		t = B
		u = f
		v = i
		w = aw
		goto a
	}
	ah = cp
	goto D
E:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if cs&32 != 0 {
		goto aC
	}
	ax = g
aD:
	cu = base.B2i32(ax != e)
	if ax != e {
		aR = cu
		aS = x
		aT = ah
		aU = d
		aV = e
		aW = g
		aX = B
		aY = f
		aZ = i
		goto c
	}
	bj = 0
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if f != cv {
		aR = bj
		aS = x
		aT = ah
		aU = d
		aV = e
		aW = g
		aX = B
		aY = f
		aZ = i
		goto c
	}
	bk = bj
	goto F
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = ct
	goto aD
H:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(x+e))))
	bl = cx + ay
	ai = x + 1
	bm = base.B2i32(f != ai)
	if f != ai {
		O = bl
		x = ai
		P = y
		bh = bm
		goto x
	}
	z = bl
	az = ai
	C = bm
	goto I
J:
	if d != 0 {
		aC = z
		bt = az
		Q = y
		aD = C
		goto P
	}
	bn = base.B2i32(z == 0)
	if z == 0 {
		V = z
		W = bn
		F = y
		X = C
		goto b
	}
	bo = 1
	bp = z<<(uint(bo)%32) | bo
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	aj = bp
	ak = bn
	goto K
L:
	bq = 1
	m.StepsLeft = b - 1
	cA = Fn8618(m, y, 43, bq, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == bq {
		n = aj
		o = ak
		p = y
		q = d
		r = e
		s = g
		t = C
		u = f
		v = i
		w = 2
		goto a
	}
	aA = cA
	goto M
O:
	bs = 0
	if d != 0 {
		aE = bs
		aF = al
		bw = aB
		aG = am
		goto S
	}
	V = bs
	W = al
	F = 1
	X = am
	goto b
Q:
	bu = base.B2i32(Q != 1)
	if Q != 1 {
		R = aC
		bA = bu
		S = Q
		D = aD
		goto U
	}
	bv = bu
	goto R
T:
	aH = -1
	if 32 <= uint32(d) {
		goto aE
	}
	bx = int32(int64(aH<<(uint(d)%32)) ^ int64(aH))
aF:
	by = 1
	bz = bx & aE << (uint(by) % 32)
	V = bz
	W = aF
	F = bz | by
	X = aG
	goto b
aE:
	bx = aH
	goto aF
V:
	T = bA
	goto W
X:
	if T != 0 {
		bE = R
		E = S
		goto ab
	}
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R<<(uint(bB)%32) | bB
	an = c - -64
	goto Y
Z:
	bC = 1
	m.StepsLeft = b - 1
	cJ = Fn8618(m, S, 43, bC, an)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == bC {
		n = an
		o = T
		p = S
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 3
		goto a
	}
	bD = cJ
	goto aa
ac:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d<<(uint(bF)%32) | bF
	ao = c + 48
	goto ad
ae:
	bG = 1
	m.StepsLeft = b - 1
	cN = Fn8618(m, 3, 136, bG, ao)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == bG {
		n = ao
		o = T
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 4
		goto a
	}
	ap = cN
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	U = c + 32
	goto ah
ai:
	bH = 1
	m.StepsLeft = b - 1
	cR = Fn8618(m, ap, 45, bH, U)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == bH {
		n = ap
		o = U
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 5
		goto a
	}
	aI = cR
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	aq = c + 16
	goto al
am:
	bI = 1
	m.StepsLeft = b - 1
	cV = Fn8618(m, E, 38, bI, aq)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == bI {
		n = aq
		o = U
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 6
		goto a
	}
	bJ = cV
	goto an
ao:
	m.G0 = c + 96
	m.StepsLeft = b
	return F
aq:
	bK = 1
	m.StepsLeft = b - 1
	Fn8594(m, ar, 0, bK)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bK {
		n = ar
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		w = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	c2 = *(*int32)(unsafe.Add(a, _consts[55]))
	a0 = c2
	goto au
av:
	m.StepsLeft = b - 1
	Fn3986(m, a0, 16901366, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		n = a0
		o = aS
		p = aT
		q = aU
		r = aV
		s = aW
		t = aX
		u = aY
		v = aZ
		w = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7922(m *base.Module, l0 int32) int32 {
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
	c1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(c1) <= uint32(p) {
		aR = J
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, _consts[72]))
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
	dt = Fn7441(m, P, Q)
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
	dw = Fn4003(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dw
	dx = *(*int32)(unsafe.Add(a, _consts[83]))
	S = q + 8
	T = dx
	goto aW
aX:
	m.StepsLeft = b - 1
	dz = Fn6080(m, 2, S, T)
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
	Fn4115(m, aU)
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
	dS = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(dS) <= uint32(r) {
		a2 = W
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[72]))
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
	ek = Fn7441(m, ac, ad)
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
	en = *(*int32)(unsafe.Add(a, _consts[83]))
	af = s + 8
	ag = en
	goto bk
bl:
	m.StepsLeft = b - 1
	ep = Fn6080(m, 2, af, ag)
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
	Fn4115(m, a6)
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
	eG = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(eG) <= uint32(b4) {
		o = l
		aD = ba
		D = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[72]))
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
	e3 = Fn6050(m, v)
	a = m.M
	b = m.StepsLeft
	be = e3
	goto bA
bB:
	m.StepsLeft = b - 1
	e5 = Fn7550(m, be, v)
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
	fj = Fn7558(m, k, 16941650, ci)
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
	fm = Fn7924(m, k, 0)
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
	fq = *(*int32)(unsafe.Add(a, _consts[84]))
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
	fI = Fn3590(m, w, cm)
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
	fO = Fn3590(m, am, bj)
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
	f3 = Fn7506(m, 18690392, an, 0)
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
	Fn4006(m, 16846897, 0)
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
	gc = Fn7925(m, ar)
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
	gB = Fn7441(m, ax, ay)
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
	gE = Fn4003(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = gE
	gF = *(*int32)(unsafe.Add(a, _consts[83]))
	aA = z + 8
	aB = gF
	goto b4
b5:
	m.StepsLeft = b - 1
	gH = Fn6080(m, 2, aA, aB)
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
	Fn4115(m, bv)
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
	Fn4006(m, 16846897, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D<<3 + 18082704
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
	hl = Fn7441(m, aG, aH)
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
	ho = Fn4003(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ho
	hp = *(*int32)(unsafe.Add(a, _consts[83]))
	aJ = E + 8
	aK = hp
	goto ck
cl:
	m.StepsLeft = b - 1
	hr = Fn6080(m, 2, aJ, aK)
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
	Fn4115(m, bB)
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
func Fn8033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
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
	dS = Fn8617(m, aE, H, 140, aF)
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
	if dX != 3399 {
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
	dZ = Fn8618(m, H, 140, a2, ag)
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
	Fn4029(m, e, 16798879)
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
	gm = Fn3293(m, e)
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
	gn = Fn6108(m, e)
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
	Fn4029(m, e, 16798879)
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
	eP = Fn6087(m, e, b8, 16798879, 3505)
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
	gh = Fn8046(m)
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
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[86]))))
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
	bg = 4402
	bh = c
	bi = 4403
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
	fC = Fn4142(m, bk, bg, bh, bi, aP)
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
	gi = Fn8046(m)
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
	f2 = *(*int32)(unsafe.Add(a, _consts[87]))
	bw = f2
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3986(m, bw, 16777655, 0)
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
func Fn8306(m *base.Module, l0 int32, l1 int32) int32 {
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
	d4 = Fn7599(m, au)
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
	Fn7603(m, av)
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
	ef = Fn3274(m, ax, aw, ay, 0, L, 7)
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
	Fn3279(m, az)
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
	eA = Fn8219(m, O)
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
	Fn8293(m, aH, 3, aI, j)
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
	e4 = Fn6091(m, aJ)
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
	fM = Fn6091(m, af)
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
	fS = Fn3265(m, bO, aN, bN, bx, by, bz, bA, bB)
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
	Fn8204(m, aO, S, c)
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
		gt = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gv = Fn3245(m, aR, 2, cS)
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
	ha = Fn7599(m, aZ)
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
	Fn7603(m, a0)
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
	hl = Fn3274(m, a2, a1, a3, 0, V, 7)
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
	Fn3279(m, a4)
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
	hH = Fn5894(m, B)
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
	hL = *(*int32)(unsafe.Add(a, _consts[52]))
	be = hL
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3986(m, be, 16883754, 0)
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
func Fn8478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, _consts[73]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[73]))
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
	b8 = Fn8471(m, c)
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
	ce = Fn7457(m, H, i, I)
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
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	K = w + ag&524287*20
	aT = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aT == 0 {
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if uint32(cj) < 10 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[88]))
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
	cN = Fn8472(m, N)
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
	cT = Fn7457(m, Q, n, z)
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
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	U = A + S&524287*20
	bg = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if bg == 0 {
		goto n
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if uint32(cX) < 10 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, _consts[88]))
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
	c8 = Fn8479(m, N, n, y)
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
func Fn8695(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b7 = *(*int32)(unsafe.Add(a, _consts[89]))
	T = b7
	U = aJ
	goto as
at:
	if T == 0 {
		goto az
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[90]))
	if b9 == 0 {
		am = T
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	V = aK
	goto au
az:
	am = 18707840
	goto h
av:
	m.StepsLeft = c - 1
	cb = Fn8858(m, V)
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
	cv = Fn7457(m, J, X, K)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[91]))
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
	cL = Fn7457(m, y, L, z)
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
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == cO {
		f = 8193
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	if d == cP {
		f = 8194
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[62]))
	if d == cQ {
		f = 8196
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, _consts[63]))
	if d == cR {
		f = 8200
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[92]))
	if d == cS {
		f = 8208
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[93]))
	if d == cT {
		f = 8256
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[94]))
	if d == cU {
		f = 8448
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, _consts[95]))
	if d == cV {
		f = 8704
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[96]))
	if d == cW {
		f = 9216
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, _consts[97]))
	if d == cX {
		f = 10240
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[54]))
	if cY != d {
		goto d
	}
	f = 12288
a:
	a8 = *(*int32)(unsafe.Add(a, _consts[73]))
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
	c3 = *(*int32)(unsafe.Add(a, _consts[98]))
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
	dn = Fn3056(m, bd, af)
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
	dD = Fn3070(m, ag, e)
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
	d0 = Fn8432(m, ai)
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
	d4 = Fn7940(m, d3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	goto a1
a2:
	m.StepsLeft = c - 1
	Fn3997(m, 3, 16805875, A)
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
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[99]))))
	el = N | ek
	*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[99]))) = uint16(el)
	goto d
ai:
	m.G0 = l + 16
	goto aj
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bX, bY, bZ, b0, b1, w, b2, b3, b4, b5, b6, b7, b8, b9, e int32
	var x, d, aU, aV, ay, aW, az, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aX, Y, r, Z, cj, ck, cl, L, aA, cm, H, aY, cn, aB, aC int32
	var aa, ab, aD, s, N, c, co, aZ, aE, cp, cq, cr, cs, ct, a0, cu int32
	var cv, ac, a1, cw, cx, cy, cz, cA, cB, cC, a2, cD, a3, D, a4, cE int32
	var cF, cG, a5, cH, cI, aF, cJ, a6, cK, cL, cM, cN, cO, cP, cQ, a7 int32
	var cR, cS, cT, a8, cU, a9, cV, ad, I, cW, ae, cX, aG, cY, cZ, c0 int32
	var c1, c2, ba, c3, c4, af, bb, c5, c6, c7, c8, c9, da, db, bc, dc int32
	var bd, E, be, dd, de, df, bf, dg, dh, aH, di, bg, dj, dk, dl, dm int32
	var dn, do, dp, bh, dq, dr, ds, bi, bj, dt, O, du, dv, bk, aI, aJ int32
	var dw, dx, dy, bl, ag, ah, u, dz, bm, bn, dA, P, y, t, dB, bo int32
	var dC, dD, dE, aK, dF, bp, dG, bq, g, dH, ai, dI, dJ, dK, dL, dM int32
	var aj, dN, dO, dP, dQ, z, J, Q, br, dR, dS, dT, dU, dV, dW, dX int32
	var aL, dY, K, dZ, d0, bs, bt, bu, ak, al, d1, aM, bv, d2, bw, d3 int32
	var d4, d5, bx, d6, by, am, an, d7, d8, aN, d9, bz, ea, eb, bA, bB int32
	var bC, bD, ec, ed, ee, ef, eg, eh, ao, ei, ej, ek, bE, el, h, em int32
	var en, eo, v, ep, bF, aO, eq, er, es, et, eu, ap, ev, ew, aq, A int32
	var ex, ey, ez, B, eA, aP, F, R, eB, eC, eD, eE, bG, bH, S, ar int32
	var eF, eG, T, U, V, W, eH, eI, eJ, bI, aQ, bJ, bK, bL, bM, bN int32
	var eK, X, as, at, au, av, aw, ax, eL, bO, eM, eN, aR, bP, bQ, bR int32
	var bS, bT, bU, eO, eP, aS, eQ, eR, eS, eT, eU, eV, eW, eX, aT, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, bV, e6, e7, e8, e9, fa, fb, fc, bW int32
	var fd, fe, ff, fg, fh, fi, fj, i, j, k, l, n, o, p, q, fk int32
	var fl, fm, fn, fo, fp, C, fq, fr, fs int32
	G = 0
	bX = m.G1
	if bX == 2 {
		goto m
	}
	e = l0
	x = l1
	d = l2
	aU = G
	aV = G
	ay = G
	aW = G
	az = G
n:
	ca = m.G1
	if ca == 2 {
		goto o
	}
	f = G
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	Y = aU
	r = aV
	Z = aW
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	ab = x
	aD = Y
	s = ay
	N = Z
	c = az
t:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto u
	}
	a9 = ab
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	ad = a9
	I = aD
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	ae = ad
z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	O = ae
B:
	du = m.G1
	if du == 0 {
		goto C
	}
	aJ = e
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	bl = I
F:
	ag = aJ
	ah = O
	u = bl
b:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	P = ag
	y = ah
	t = N
H:
	dB = m.G1
	if P != 0 {
		goto I
	}
	bo = 1
J:
	if bo != 0 {
		goto K
	}
	bp = P
L:
	dG = m.G1
	if dG == 0 {
		goto M
	}
	g = bp
N:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	h = s
P:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	v = u
R:
	ep = m.G1
	if ep == 0 {
		goto S
	}
	aO = y
T:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	ap = aO
X:
	ev = m.G1
	if ev == 0 {
		goto Y
	}
	aq = ap
	A = t
Z:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	B = aq
ab:
	eA = m.G1
	if eA == 0 {
		goto ac
	}
	F = d
	R = v
ad:
	eB = m.G1
	if eB == 0 {
		goto ae
	}
af:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
c:
	eE = m.G1
	if eE == 0 {
		goto ah
	}
	ar = R
ai:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	T = B
	U = F
	V = ar
	W = A
d:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 10) != 0 {
		goto al
	}
	bI = g
am:
	aQ = bI
	bJ = T
	bK = U
	bL = V
	bM = h
	bN = W
an:
	eK = m.G1
	if eK == 0 {
		goto ao
	}
	X = aQ
	as = bJ
	at = bK
	au = bL
	av = bM
	aw = bN
	ax = c
f:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
aq:
	eN = m.G1
	if eN == 0 {
		goto ar
	}
	aR = X
	bP = as
	bQ = at
	bR = au
	bS = av
	bT = aw
	bU = ax
as:
	eO = m.G1
	if eO == 0 {
		goto at
	}
	aS = aR
au:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 12) != 0 {
		goto av
	}
aw:
	fj = m.G1
	if fj == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = b2
	x = b9
	d = b3
	aU = b4
	aV = b5
	ay = b7
	aW = b6
	az = b8
	goto n
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 32
	m.StepsLeft = b
	return 0
o:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto p
q:
	ci = m.G0
	aX = ci - 16
	m.G0 = aX
	Y = 1
	r = aX
	Z = base.B2i32(e <= 0)
	goto r
s:
	if Z != 0 {
		X = e
		as = x
		at = d
		au = Y
		av = ay
		aw = Z
		ax = az
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ck
	if e != 1 {
		goto ay
	}
	L = Y
	aA = 2
az:
	if uint32(e) <= uint32(L) {
		goto aA
	}
	cm = *(*int32)(unsafe.Add(a, uint32(L<<2+x)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cm
	H = L + 1
aB:
	if uint32(e) <= uint32(H) {
		goto aC
	}
	aY = H << 2
	cn = *(*int32)(unsafe.Add(a, uint32(aY+x)))
	aB = aY
	aC = cn
	aa = H + 1
aD:
	if e != aa {
		X = e
		as = x
		at = d
		au = aB
		av = aC
		aw = aa
		ax = aA
		goto f
	}
	ab = r + 8
	aD = aB
	s = aC
	N = aa
	c = aA
	goto t
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	L = 2
	aA = cl
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	H = L
	goto aB
aC:
	aB = H
	aC = 2
	aa = H
	goto aD
u:
	aE = 0
	cp = m.G1
	if cp == 2 {
		goto aE
	}
	ac = ab
	a1 = aE
aF:
	cw = m.G1
	if cw == 2 {
		goto aG
	}
	a2 = aE
aH:
	cD = m.G1
	if cD == 0 {
		goto aI
	}
	D = a1
	a4 = aE
aJ:
	cE = m.G1
	if cE == 0 {
		goto aK
	}
aL:
	cG = m.G1
	a5 = 0
	if base.B2i32(cG == a5)|base.B2i32(a2 == a5) != 0 {
		goto aM
	}
	aF = D
aN:
	cJ = m.G1
	if cJ == 0 {
		goto aO
	}
aP:
	a6 = aF
aQ:
	cK = m.G1
	if cK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		i = e
		j = ab
		k = d
		l = aD
		n = s
		o = N
		p = c
		q = 0
		goto a
	}
	a9 = a8
	goto v
aE:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ac = cu
	a1 = cv
	goto aF
aS:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ac
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = D
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	a8 = 0
	goto g
aG:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a2 = cC
	goto aH
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	D = a3
	a4 = base.B2i32(a3 == 0)
	goto aJ
aK:
	if a4 != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if cF&31 == 5 {
		a6 = D
		goto aQ
	}
h:
	goto aL
aM:
	m.StepsLeft = b - 1
	cH = Fn6087(m, D, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aS
	}
	aF = cH
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF
	goto aP
aR:
	a8 = a6
	goto g
w:
	ad = base.B2i32(uint32(e) < 3)
	I = 1
	goto x
y:
	if ad != 0 {
		ag = e
		ah = ad
		u = I
		goto b
	}
	ae = r + 4
	goto z
A:
	aG = 0
	cY = m.G1
	if cY == 2 {
		goto aT
	}
	af = ae
	bb = aG
aU:
	c5 = m.G1
	if c5 == 2 {
		goto aV
	}
	bc = aG
aW:
	dc = m.G1
	if dc == 0 {
		goto aX
	}
	E = bb
	be = aG
aY:
	dd = m.G1
	if dd == 0 {
		goto aZ
	}
a0:
	df = m.G1
	bf = 0
	if base.B2i32(df == bf)|base.B2i32(bc == bf) != 0 {
		goto a1
	}
	aH = E
a2:
	di = m.G1
	if di == 0 {
		goto a3
	}
a4:
	bg = aH
a5:
	dj = m.G1
	if dj == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = 1
	dt = m.G1
	if dt == bj {
		i = e
		j = ae
		k = d
		l = I
		n = s
		o = N
		p = c
		q = bj
		goto a
	}
	O = bi
	goto B
aT:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	af = c3
	bb = c4
	goto aU
a7:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = af
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = E
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bi = 0
	goto i
aV:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bc = db
	goto aW
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	E = bd
	be = base.B2i32(bd == 0)
	goto aY
aZ:
	if be != 0 {
		goto j
	}
	if E&3 != 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if de&31 == 5 {
		bg = E
		goto a5
	}
j:
	goto a0
a1:
	m.StepsLeft = b - 1
	dg = Fn6087(m, E, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto a7
	}
	aH = dg
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(af))) = aH
	goto a4
a6:
	bi = bg
	goto i
C:
	dv = base.B2i32(e == 3)
	if e == 3 {
		ag = dv
		ah = O
		u = I
		goto b
	}
	bk = 0
	aI = base.B2i32(s&1 == bk)
	if aI != bk {
		aJ = aI
		goto D
	}
	ag = aI
	ah = O
	u = s >> 1
	goto b
E:
	m.StepsLeft = b - 1
	dx = Fn5894(m, s)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		i = aJ
		j = O
		k = d
		l = I
		n = s
		o = N
		p = c
		q = 2
		goto a
	}
	bl = dx
	goto F
G:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bm == 2 {
		goto a8
	}
	bn = bm
a9:
	dA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = base.B2i32(c != 2)
	y = bn
	t = dA
	goto H
a8:
	bn = 10
	goto a9
I:
	bo = dB
	goto J
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 3) != 0 {
		goto ba
	}
	aK = P
bb:
	dF = m.G1
	if dF == 0 {
		aQ = aK
		bJ = y
		bK = d
		bL = u
		bM = s
		bN = t
		goto an
	}
	bp = aK
	goto L
ba:
	m.StepsLeft = b - 1
	dD = Fn8783(m, d, t, 0, y, u)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = P
		j = y
		k = d
		l = u
		n = s
		o = t
		p = c
		q = 3
		goto a
	}
	aK = dD
	goto bb
M:
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bq
	g = bq
	goto N
O:
	ai = 0
	dI = m.G1
	if dI == 2 {
		goto bc
	}
	z = c
	J = 18073264
	Q = ai
	br = ai
bd:
	dR = m.G1
	if dR == 2 {
		goto be
	}
	aL = ai
bf:
	dY = m.G1
	if dY != 0 {
		goto bg
	}
	K = base.B2i32(z == 0)
bh:
	dZ = m.G1
	if dZ == 0 {
		goto bi
	}
	bu = ai
	ak = Q
	al = K
bj:
	d1 = m.G1
	if d1 == 0 {
		goto bk
	}
bl:
	d2 = m.G1
	bw = 0
	if base.B2i32(d2 == bw)|base.B2i32(aL == bw) != 0 {
		goto bm
	}
bn:
	d4 = m.G1
	if d4 == 0 {
		goto bo
	}
bp:
	d5 = m.G1
	if d5 == 0 {
		goto bq
	}
	am = ak
	an = al
e:
	d7 = m.G1
	if d7 == 0 {
		goto br
	}
	aN = J
bs:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aL == 1) != 0 {
		goto bt
	}
bu:
	eb = m.G1
	if eb == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	el = m.G1
	if el == 1 {
		i = g
		j = y
		k = d
		l = u
		n = s
		o = t
		p = c
		q = 4
		goto a
	}
	h = bE
	goto P
bc:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aj)))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = dN
	J = dO
	Q = dQ
	br = dP
	goto bd
l:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bD
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = z
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bB
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bE = 0
	goto k
be:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aL = dX
	goto bf
bg:
	K = br
	goto bh
bi:
	if K != 0 {
		am = Q
		an = K
		goto e
	}
	if z&3 != 0 {
		am = Q
		an = K
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d0&31 != 12 {
		am = Q
		an = K
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bt = bs & -2
	bu = bt
	ak = bs
	al = bt
	goto bj
bk:
	aM = bu
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == aM {
		goto bp
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aM+52)))
	if bv != 0 {
		aM = bv
		goto bw
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn4012(m, al, J)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bA = J
		bB = ak
		bC = al
		bD = 0
		goto l
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	bx = z + 20
	if ak&1 != 0 {
		goto bx
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = d6
by:
	bE = by
	goto k
bx:
	by = bx
	goto by
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	aN = d8
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4013(m, z, aN)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ea = m.G1
	if ea == bz {
		bA = aN
		bB = am
		bC = an
		bD = bz
		goto l
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	en = Fn8784(m, t, y, u, h)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = g
		j = y
		k = d
		l = u
		n = h
		o = t
		p = c
		q = 5
		goto a
	}
	v = en
	goto R
S:
	bF = base.B2i32(v == 0)
	if v == 0 {
		aR = g
		bP = bF
		bQ = d
		bR = v
		bS = h
		bT = t
		bU = c
		goto as
	}
	aO = bF
	goto T
U:
	m.StepsLeft = b - 1
	Fn8785(m, g, v, 0, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = g
		j = aO
		k = d
		l = v
		n = h
		o = t
		p = c
		q = 6
		goto a
	}
	goto V
W:
	et = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(et+8)))
	ap = base.B2i32(eu == 0)
	goto X
Y:
	if ap != 0 {
		T = ap
		U = d
		V = v
		W = t
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aq = ew
	A = h + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	ey = Fn8786(m, g, aq, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = g
		j = aq
		k = d
		l = v
		n = h
		o = A
		p = c
		q = 7
		goto a
	}
	B = ey
	goto ab
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	F = base.B2i32(aP == 0)
	R = aP
	goto ad
ae:
	if F != 0 {
		goto c
	}
	if R&3 != 0 {
		goto c
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4460(m, c, R)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = g
		j = B
		k = F
		l = R
		n = h
		o = A
		p = c
		q = 8
		goto a
	}
	goto c
ah:
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(B+bG)))
	*(*int32)(unsafe.Add(a, uint32(h+bG))) = bH
	S = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if S == 0 {
		T = B
		U = F
		V = S
		W = A
		goto d
	}
	if S&3 != 0 {
		T = B
		U = F
		V = S
		W = A
		goto d
	}
	ar = S
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4460(m, c, ar)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		i = g
		j = B
		k = F
		l = ar
		n = h
		o = A
		p = c
		q = 9
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	eI = Fn8634(m, g)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = g
		j = T
		k = U
		l = V
		n = h
		o = W
		p = c
		q = 10
		goto a
	}
	bI = eI
	goto am
ao:
	m.G0 = r + 16
	m.StepsLeft = b
	return aQ
ap:
	bO = 1
	m.StepsLeft = b - 1
	Fn8594(m, X, bO, 4)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bO {
		i = X
		j = as
		k = at
		l = au
		n = av
		o = aw
		p = ax
		q = 11
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eP = *(*int32)(unsafe.Add(a, uint32(aR+76)))
	aS = eP
	goto au
av:
	eR = m.G1
	if eR == 2 {
		goto bz
	}
	aT = aS
bA:
	eY = m.G1
	eZ = m.G1
	if eZ == 2 {
		goto bB
	}
	bV = 0
bC:
	if base.B2i32(eY == 0)|base.B2i32(bV == 0) != 0 {
		goto bD
	}
bE:
	e7 = m.G1
	if e7 == 0 {
		goto bF
	}
bG:
	fi = m.G1
	if fi == 1 {
		i = aS
		j = bP
		k = bQ
		l = bR
		n = bS
		o = bT
		p = bU
		q = 12
		goto a
	}
	goto aw
bz:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aT = eX
	goto bA
bH:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bW
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bW
	goto bG
bB:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bV = e5
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4127(m, aT, 6, 10)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bH
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8874(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bs = *(*int32)(unsafe.Add(a, _consts[89]))
	t = bs
	u = aa
	goto I
J:
	if t == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, _consts[90]))
	if bu == 0 {
		J = t
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ab
	v = ab
	goto K
P:
	J = 18707840
	goto b
L:
	m.StepsLeft = d - 1
	bw = Fn8858(m, v)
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
	b0 = Fn4468(m, ai, 114992)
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
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	b5 = b4&228 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = w
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = b + 114940
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = b + 49404
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = w
	*(*int32)(unsafe.Add(a, uint32(i+240))) = b
	ak = b + 48
	*(*int32)(unsafe.Add(a, uint32(i+24))) = ak
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = uint8(al)
	m.StepsLeft = d - 1
	g = Fn9843(m, al, 12)
	a = m.M
	d = m.StepsLeft
	if g == 0 {
		am = g
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	if P != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[107])) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = g
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = g
	goto ac
Y:
	m.StepsLeft = d - 1
	Fn4445(m)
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
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	R = o + 4840
	x = au
	l = int32(uint32(au) >> 2)
	goto s
t:
	m.StepsLeft = d - 1
	cm = Fn4530(m, l, 4)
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
	Fn8590(m, U, aP)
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
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bs = 16836957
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
	c7 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[110])))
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
	dq = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = dq
	goto aj
ak:
	bw = 0
	m.StepsLeft = b - 1
	Fn3986(m, ac, 16845204, bw)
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
	dv = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	dw = Fn9833(m, J)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, _consts[67]))
	aM = dw
	aN = dx
	aO = dv
	goto ap
aq:
	m.StepsLeft = b - 1
	dz = Fn7520(m, aO, J, aM, aN)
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
	ee = Fn3262(m, af)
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
	eV = Fn5668(m, O, ak)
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
	eZ = Fn5667(m, O, 0)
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
	fM = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = fM
	aq = cl ^ U - cl
	goto br
bs:
	a7 = 1
	m.StepsLeft = b - 1
	fO = Fn3245(m, ap, a7, a7)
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
	f3 = Fn7938(m, ar)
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
	gs = Fn8832(m, av, bi)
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
	gZ = Fn6414(m, bm, bn, bo, bp, cG)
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
func Fn9357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	cJ = Fn9175(m, ab, i, 4)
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
	cU = Fn9175(m, ai, y, 4)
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
	dl = *(*int32)(unsafe.Add(a, _consts[111]))
	a2 = dl
	goto aj
ak:
	bU = 1
	m.StepsLeft = e - 1
	dn = Fn9807(m, 17001842, 33, bU, a2)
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
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 16868019
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16908479
	*(*int32)(unsafe.Add(a, uint32(z))) = 16778039
	a3 = z
	goto au
av:
	m.StepsLeft = e - 1
	dU = Fn9802(m, 18692752, 17010676, a3)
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
func Fn9405(m *base.Module, l0 int32, l1 int32) int32 {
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
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[112]))))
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
	Fn9220(m, W, X, V, by, U)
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
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112]))))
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
	Fn9220(m, ag, ah, ae, aR, af)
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
	Fn9220(m, aj, ak, F, ai, 149)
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
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[112]))))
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
	Fn9220(m, a6, a7, a4, ch, a5)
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
func Fn9481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bt, bu, bv, bw, bx, i, by, bz, bA, bB, bC, bD, bE, bF, g int32
	var p, F, ax, Y, ay, az, Z, bG, bH, bI, bJ, bK, bL, bM, aa, bN int32
	var bO, v, aA, c, G, H, bP, aB, bQ, bR, bS, bT, ab, I, aC, J int32
	var w, aD, ac, aE, bU, aF, aG, K, aH, L, bV, bW, bX, N, ad, O int32
	var P, bY, Q, ae, aI, af, x, ag, ah, aJ, aK, ai, bZ, b0, b1, b2 int32
	var b3, b4, j, b5, b6, b7, b8, b9, ca, cb, aj, h, q, y, aL, o int32
	var ak, cc, cd, ce, cf, cg, ch, ci, r, cj, ck, aM, d, aN, cl, aO int32
	var aP, R, S, al, aQ, cm, am, cn, aR, aS, T, U, co, aT, cp, cq int32
	var aU, k, V, cr, cs, s, aV, aW, W, an, ao, ct, cu, aX, cv, aY int32
	var ap, e, cw, cx, cy, cz, cA, cB, cC, cD, cE, aZ, cF, a0, a1, cG int32
	var cH, cI, a2, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aq, ar, as, cS int32
	var a3, cT, cU, cV, cW, cX, cY, cZ, a4, c0, c1, c2, c3, c4, c5, c6 int32
	var a5, c7, c8, t, at, c9, a6, da, db, dc, dd, de, df, dg, dh, a7 int32
	var di, dj, dk, dl, dm, dn, do, a8, a9, ba, dp, bb, dq, dr, ds, dt int32
	var du, dv, dw, bc, dx, dy, dz, dA, dB, dC, dD, bd, dE, dF, u, au int32
	var dG, be, dH, dI, dJ, dK, dL, dM, dN, dO, bf, dP, dQ, dR, dS, dT int32
	var dU, dV, z, A, B, C, dW, dX, dY, dZ, d0, d1, l, d2, d3, d4 int32
	var bg, d5, d6, d7, bh, bi, bj, bk, bl, bm, bn, bo, d8, d9, ea, eb int32
	var ec, ed, n, ee, ef, eg int32
	var eh, bp, bq, ei, ej, X, br, av, ek, D, aw, bs, E int64
	_, _, _ = bY, da, dH
	f = 0
	bt = m.G1
	if bt == 2 {
		goto f
	}
	g = l0
	p = l1
	F = l2
	ax = f
	Y = f
	ay = f
	az = f
	Z = f
g:
	bG = m.G1
	if bG == 2 {
		goto h
	}
	aa = f
i:
	bN = m.G1
	if bN == 0 {
		goto j
	}
	c = ax
	G = ay
	H = az
k:
	bP = m.G1
	aB = 0
	if base.B2i32(bP == aB)|base.B2i32(aa == aB) != 0 {
		goto l
	}
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	af = g
	x = p
	ag = F
	ah = Y
	aJ = G
	aK = H
	ai = Z
o:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(aa == 1) != 0 {
		goto p
	}
q:
	d6 = m.G1
	if d6 == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	g = by
	p = bz
	F = bA
	ax = bB
	Y = bF
	ay = bD
	az = bC
	Z = bE
	goto g
c:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bo
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bk
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 32
	m.StepsLeft = b
	return
h:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aa = bM
	goto i
j:
	bO = m.G0
	v = bO - 32
	m.G0 = v
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	c = v
	G = aA
	H = v + 16
	goto k
l:
	m.StepsLeft = b - 1
	Fn9578(m, H, g, p)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		bh = g
		bi = p
		bj = F
		bk = Y
		bl = G
		bm = H
		bn = Z
		bo = 0
		goto c
	}
	goto m
n:
	bS = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+24)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I != 0 {
		goto t
	}
	K = G
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	if K != 0 {
		goto v
	}
	aH = I
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	L = *(*int32)(unsafe.Add(a, uint32(F+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(g+452)))
	bW = *(*int32)(unsafe.Add(a, uint32(g+380)))
	bX = *(*int32)(unsafe.Add(a, uint32(g+388)))
	N = 0
	ad = bW - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(uint32(ad-N)>>1) + N
	P = *(*int32)(unsafe.Add(a, uint32(bX+O<<2)))
	if P == L {
		aI = O
		goto y
	}
	bY = base.B2i32(uint32(P) < uint32(L))
	if uint32(P) < uint32(L) {
		goto z
	}
	Q = N
A:
	if uint32(P) < uint32(L) {
		goto B
	}
	ae = O - 1
C:
	if uint32(Q) <= uint32(ae) {
		N = Q
		ad = ae
		goto x
	}
	aI = Q - 1
y:
	ei = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ei
	af = g + 264
	x = bV + aI
	ag = g + 4
	ah = bT
	aJ = K
	aK = I
	ai = bS
	goto o
t:
	aC = 0
	J = ab
	w = I
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) < 8 {
		goto E
	}
	aD = 8
	eh = *(*int64)(unsafe.Add(a, uint32(J)))
	bp = eh ^ base.I64_extend_i32_u(aC)*72340172838076673
	bq = -9187201950435737472
	if (72340172838076672-bp|bp)&bq == bq {
		J = J + aD
		w = w - aD
		goto D
	}
F:
	ac = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = ac + J
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bU == aC {
		aG = aE
		goto H
	}
	aF = ac + 1
	if w != aF {
		ac = aF
		goto G
	}
I:
	aG = 0
H:
	K = aG
	goto u
E:
	if w == 0 {
		goto I
	}
	goto F
v:
	aH = K - ab
	goto w
z:
	Q = O + 1
	goto A
B:
	ae = ad
	goto C
p:
	b0 = m.G1
	if b0 == 2 {
		goto J
	}
	aj = ai
	h = ag
	q = 313
	y = c
	aL = f
	o = af
	ak = ah
	X = 0
K:
	cc = m.G1
	if cc == 2 {
		goto L
	}
	r = f
M:
	cj = m.G1
	if cj == 0 {
		goto N
	}
	d = aL
	aN = f
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	T = q
	U = y
	av = X
Q:
	co = m.G1
	aT = 0
	if base.B2i32(co == aT)|base.B2i32(r == aT) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	k = T
	V = U
	D = av
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	ao = V
W:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(r == 1) != 0 {
		goto X
	}
	aY = h
Y:
	ap = ao
	e = aY
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
ab:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(r == 2) != 0 {
		goto ac
	}
ad:
	cR = m.G1
	if cR == 0 {
		goto ae
	}
	aq = e
	ar = k
	as = ap
	aw = D
af:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(r == 3) != 0 {
		goto ag
	}
ah:
	do = m.G1
	if do == 0 {
		goto ai
	}
	a8 = aq
	a9 = ar
	ba = as
	bs = aw
aj:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 4) != 0 {
		goto ak
	}
al:
	dV = m.G1
	if dV == 0 {
		goto am
	}
d:
	bg = 1
	d5 = m.G1
	if d5 == bg {
		bh = af
		bi = x
		bj = ag
		bk = ah
		bl = aJ
		bm = aK
		bn = ai
		bo = bg
		goto c
	}
	goto q
J:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 36
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ej = *(*int64)(unsafe.Add(a, uint32(j)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = cb
	h = b5
	q = b7
	y = b8
	aL = b9
	o = ca
	ak = b6
	X = ej
	goto K
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = C
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = E
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 36
	goto d
L:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	r = ci
	goto M
N:
	ck = m.G0
	aM = ck - 48
	m.G0 = aM
	d = aM
	aN = base.B2i32(331 <= uint32(q))
	goto O
P:
	if aN != 0 {
		aq = h
		ar = q
		as = y
		aw = X
		goto af
	}
	if q != 313 {
		a8 = h
		a9 = q
		ba = y
		bs = X
		goto aj
	}
	br = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = br
	aO = d + 37
	aP = x >> 31
	R = x ^ aP - aP
	S = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 10
	aQ = base.I32_div_u_s(R, al)
	cm = R - aQ*al | 48
	*(*uint8)(unsafe.Add(a, uint32(aO-S&255+al))) = uint8(cm)
	am = S + 1
	if 9 < uint32(R) {
		R = aQ
		S = am
		goto an
	}
	if x < 0 {
		goto ao
	}
	aR = am
ap:
	aS = aR & 255
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d - aS + 48
	T = d + 8
	U = d + 16
	av = br
	goto Q
ao:
	cn = 45
	*(*uint8)(unsafe.Add(a, uint32(aO-am&255+10))) = uint8(cn)
	aR = S + 2
	goto ap
R:
	m.StepsLeft = b - 1
	Fn9222(m, T, h, 18094764, U, 2)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		z = h
		A = T
		B = U
		E = av
		C = 0
		goto a
	}
	goto S
T:
	ek = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	k = aU
	V = base.B2i32(aU == 0)
	D = ek
	goto U
V:
	if V != 0 {
		an = V
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	s = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aV = cs - s
	aW = k + s
	W = (-12 - aW) & 3
	if uint32(aV) < uint32(W) {
		an = s
		goto b
	}
	if uint32(aV-W) < 24 {
		an = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = W + s + 24
	ap = s
	e = W + (aW + 12)
	goto Z
b:
	ao = an
	goto W
X:
	m.StepsLeft = b - 1
	cu = Fn9175(m, h, 24, 4)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cv = m.G1
	if cv == aX {
		z = h
		A = k
		B = ao
		E = D
		C = aX
		goto a
	}
	aY = cu
	goto Y
aa:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 313
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ab
ac:
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	aZ = 0
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
at:
	cI = m.G1
	a2 = 0
	if base.B2i32(cI == a2)|base.B2i32(aZ == a2) != 0 {
		goto au
	}
av:
	cK = m.G1
	if cK == 0 {
		goto aw
	}
e:
	cQ = m.G1
	if cQ == 1 {
		z = e
		A = k
		B = ap
		E = D
		C = 2
		goto a
	}
	goto ad
ax:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	goto e
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aZ = cE
	goto ar
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a0 == -1 {
		goto at
	}
	a1 = o + 4
	cG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cG == 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = e
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = e
	goto e
ay:
	*(*int32)(unsafe.Add(a, uint32(a1))) = e
	goto az
au:
	m.StepsLeft = b - 1
	Fn9174(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ax
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = d + 48
	goto d
ag:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aA
	}
	a4 = a3
aB:
	c0 = m.G1
	if c0 == 2 {
		goto aC
	}
	a5 = a3
aD:
	c7 = m.G1
	if c7 == 0 {
		goto aE
	}
	at = a4
aF:
	c9 = m.G1
	a6 = 0
	if base.B2i32(c9 == a6)|base.B2i32(a5 == a6) != 0 {
		goto aG
	}
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
aJ:
	dn = m.G1
	if dn == 1 {
		z = aq
		A = ar
		B = as
		E = aw
		C = 3
		goto a
	}
	goto ah
aA:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a4 = cZ
	goto aB
aK:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + a7
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = at
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + a7
	goto aJ
aC:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a5 = c6
	goto aD
aE:
	c8 = m.G0
	t = c8 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16839350
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908615
	*(*int32)(unsafe.Add(a, uint32(t))) = 16948584
	at = t
	goto aF
aG:
	m.StepsLeft = b - 1
	da = Fn9802(m, 18692752, 17010676, at)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bb = 0
	dq = m.G1
	if dq == 2 {
		goto aL
	}
	bc = bb
aM:
	dx = m.G1
	if dx == 2 {
		goto aN
	}
	bd = bb
aO:
	dE = m.G1
	if dE == 0 {
		goto aP
	}
	au = bc
aQ:
	dG = m.G1
	be = 0
	if base.B2i32(dG == be)|base.B2i32(bd == be) != 0 {
		goto aR
	}
aS:
	dJ = m.G1
	if dJ == 0 {
		goto aT
	}
aU:
	dU = m.G1
	if dU == 1 {
		z = a8
		A = a9
		B = ba
		E = bs
		C = 4
		goto a
	}
	goto al
aL:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bc = dw
	goto aM
aV:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bf
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = au
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bf
	goto aU
aN:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bd = dD
	goto aO
aP:
	dF = m.G0
	u = dF - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16839350
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908615
	*(*int32)(unsafe.Add(a, uint32(u))) = 16873738
	au = u
	goto aQ
aR:
	m.StepsLeft = b - 1
	dH = Fn9802(m, 18692752, 17010676, au)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn4608(m, d7)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	goto s
}
func Fn9586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c5 = *(*int32)(unsafe.Add(a, _consts[62]))
	aG = c5
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn7520(m, aG, ac, aE, aF)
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
	dD = *(*int32)(unsafe.Add(a, _consts[63]))
	aH = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn3056(m, aH, ag)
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
	ee = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = ee
	goto aS
aT:
	aI = 1
	m.StepsLeft = b - 1
	eg = Fn3245(m, aj, aI, aI)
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
	ev = Fn3070(m, x, ak)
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
	ez = Fn6070(m, x)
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
	eX = *(*int32)(unsafe.Add(a, _consts[67]))
	eY = *(*int32)(unsafe.Add(a, _consts[62]))
	aR = eY
	aS = eX
	goto a4
a5:
	m.StepsLeft = b - 1
	e0 = Fn7520(m, aR, at, aQ, aS)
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
	fe = *(*int32)(unsafe.Add(a, _consts[113]))
	ff = *(*int32)(unsafe.Add(a, _consts[114]))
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
	fi = Fn7932(m, 16825476, 3)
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
	*(*int32)(unsafe.Add(a, _consts[114])) = aU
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
	fE = *(*int32)(unsafe.Add(a, _consts[7]))
	av = fE
	aw = b1 ^ V - b1
	goto bi
bj:
	aX = 1
	m.StepsLeft = b - 1
	fG = Fn3245(m, av, aX, aX)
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
	cj = Fn9585(m, cb, ca-cb)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(1073741823 < uint64(cj))
	F = cj
	goto ad
br:
	m.StepsLeft = b - 1
	b8 = Fn9315(m, a0, 10, ax-a0)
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
	fX = Fn3281(m, F)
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
	f1 = Fn8618(m, z, L, 7, u)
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
	f6 = Fn6070(m, f)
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
	f9 = Fn6070(m, Y)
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
