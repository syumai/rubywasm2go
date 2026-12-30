package p101

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p91"
	"math"
	"unsafe"
)

func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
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
	ck = Fn7537(m, A, Y)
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
	co = Fn481(m, c, A)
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
	a6 = base.B2i32(K == 17211364)
	if K == 17211364 {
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
	Fn5019(m, D, 17211364)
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
	if aa == 17211364 {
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
	Fn5019(m, Z, 17211364)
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
	cG = Fn474(m, e)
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
	cJ = Fn474(m, f)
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
	cO = Fn481(m, c, d)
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
	Fn480(m, c, e)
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
	Fn480(m, H, f)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(ae)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = c4
	bh = c6
	bi = c5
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
	eT = Fn472(m, h)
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
	Fn470(m, aH, bV, t+12, t+8, t+bw)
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
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eU = *(*float64)(unsafe.Add(a, uint32(aj)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i = dN
	by = dP
	bz = dO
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
	eV = Fn472(m, i)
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
	Fn470(m, aK, bW, v+12, v+8, v+bN)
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
	ep = Fn465(m, e)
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
	es = Fn465(m, f)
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
	ey = Fn10772(m, u, ao, bP, J)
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
	Fn5020(m, I, 16872500)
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
	Fn5020(m, X, 16872500)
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
func Fn452(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bn, bo, bp, bq, br, i, bs, bt, bu, bv, bw, bx, by, bz, n int32
	var p, o, r, q, v, au, av, bA, bB, bC, bD, bE, bF, bG, s, bH int32
	var bI, aw, J, j, bJ, K, bK, L, bL, ax, ay, bM, bN, ag, bO, ah int32
	var az, bP, w, aA, N, bQ, aB, aC, c, bR, O, aD, bS, d, aE, aF int32
	var aG, aH, bT, bU, ai, aj, bV, aI, bW, aJ, bX, bY, ak, P, bZ, b0 int32
	var Q, b1, b2, al, aK, aL, aM, aN, aO, b3, b4, b5, aP, b6, aQ, R int32
	var b7, aR, b8, b9, aS, am, g, ca, cb, aT, an, aU, aV, x, aW, ao int32
	var aX, cc, aY, cd, S, T, ce, aZ, cf, cg, U, ch, ci, a0, a1, cj int32
	var ck, a2, V, y, cl, cm, W, X, cn, co, cp, z, Y, t, ap, cq int32
	var cr, cs, h, a3, ct, e, a4, a5, a6, a7, cu, cv, aq, ar, cw, a8 int32
	var cx, a9, cy, cz, as, Z, cA, cB, aa, cC, cD, at, ba, bb, bc, bd int32
	var be, cE, cF, cG, bf, bg, bh, cH, ab, ac, cI, bi, ad, cJ, A, B int32
	var C, D, E, cK, cL, cM, cN, cO, cP, k, cQ, cR, cS int32
	var cT, cU, f, bj, F, cV, cW, cX, bk, u, G, bl, ae, bm, l, H float64
	var I float64
	af = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	n = l0
	p = l1
	f = l2
	o = l3
	r = l4
	q = l5
	v = l6
	au = af
	av = af
	bj = float64(0)
j:
	bA = m.G1
	if bA == 2 {
		goto k
	}
	s = af
l:
	bH = m.G1
	if bH == 0 {
		goto m
	}
	J = au
	j = av
	F = bj
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	K = J
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	L = K
r:
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(s == ax) != 0 {
		goto s
	}
	ag = L
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	az = ag
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	aA = az
	bk = F
x:
	N = aA
	u = bk
b:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aC = N
z:
	c = aC
	G = u
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	R = p
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	am = R
	g = o
G:
	ca = m.G1
	if ca == 0 {
		goto H
	}
	S = am
	T = q
I:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(s == 2) != 0 {
		goto J
	}
	U = S
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	a0 = U
	a1 = T
M:
	cj = m.G1
	if cj == 0 {
		goto N
	}
	a2 = a0
O:
	V = a2
	y = a1
c:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	W = V
	ae = f
	X = g
Q:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 3) != 0 {
		goto R
	}
S:
	cp = m.G1
	if cp == 0 {
		ad = X
		goto d
	}
	z = W
	bm = ae
	Y = X
	t = y
	ap = c
	l = G
T:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(s == 4) != 0 {
		goto U
	}
V:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	bg = Y
	bh = ap
X:
	cH = m.G1
	if cH == 0 {
		goto Y
	}
	ab = bg
	ac = bh
e:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
	bi = ab
aa:
	ad = bi
d:
	cJ = m.G1
	if cJ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 48
	br = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+32))
	by = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cU = *(*float64)(unsafe.Add(a, uint32(i)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = bs
	p = bz
	f = cT
	o = bt
	r = bu
	q = bv
	v = bw
	au = bx
	av = by
	bj = cU
	goto j
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = E
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = I
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 48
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
	s = bG
	goto l
m:
	bI = m.G0
	aw = bI - 32
	m.G0 = aw
	J = base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	j = aw
	F = f
	goto n
o:
	if J != 0 {
		N = J
		u = F
		goto b
	}
	K = n & 1
	goto p
q:
	if K != 0 {
		az = K
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	L = j + 16
	goto r
s:
	ay = 1
	m.StepsLeft = b - 1
	bM = Fn10772(m, n, 60, ay, L)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == ay {
		A = p
		H = f
		B = o
		C = q
		D = L
		I = F
		E = 0
		goto a
	}
	ag = bM
	goto t
u:
	if ag != 0 {
		goto ac
	}
	ah = 20086792
ad:
	cV = *(*float64)(unsafe.Add(a, uint32(ah)))
	N = ah
	u = cV
	goto b
ac:
	ah = 20086784
	goto ad
w:
	w = n >> 1
	if w <= 1581 {
		goto ae
	}
	if uint32(w) < 1931 {
		c = w
		G = F
		goto A
	}
	cX = *(*float64)(unsafe.Add(a, _consts[2]))
	aA = w
	bk = cX
	goto x
ae:
	cW = *(*float64)(unsafe.Add(a, _consts[3]))
	N = w
	u = cW
	goto b
y:
	aB = base.F64_ne(u, float64(0))
	if aB != 0 {
		z = p
		bm = f
		Y = o
		t = q
		ap = aB
		l = u
		goto T
	}
	aC = n >> 1
	goto z
B:
	O = j + 28
	aD = 0
	bS = m.G0
	d = bS - 32
	m.G0 = d
	if p < aD {
		goto af
	}
	ak = p
ag:
	if base.F64_ne(f, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ah
	}
	Q = c - 1
	if Q < 0 {
		goto ai
	}
	b2 = base.I32_div_u_s(Q, int32(100))
	al = b2
aj:
	aK = Q * 1461
	aL = 2
	if Q < 0 {
		goto ak
	}
	aM = int32(uint32(aK) >> (uint(aL) % 32))
al:
	aN = aM - al + al>>2 + 1721426
am:
	aO = aN + ak - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aO
	*(*int32)(unsafe.Add(a, uint32(v))) = base.B2i32(base.F64_gt(f, base.F64_convert_i32_s(aO)) == 0)
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn495(m, b3, f, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = base.B2i32(b4 == c) & base.B2i32(b5 == ak)
an:
	m.G0 = d + 32
	if aP == 0 {
		bg = o
		bh = c
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aQ = 1
	R = b6<<(uint(aQ)%32) | aQ
	goto C
f:
	aP = 0
	goto an
af:
	if base.F64_ne(f, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ao
	}
	aE = c * 1461
	aF = 2
	if c < 0 {
		goto ap
	}
	aG = int32(uint32(aE) >> (uint(aF) % 32))
aq:
	if c < 0 {
		goto ar
	}
	bU = base.I32_div_u_s(c, int32(100))
	ai = bU
as:
	aJ = aG - ai + ai>>2 + 1721425
at:
	m.StepsLeft = b - 1
	Fn495(m, aJ+p+1, f, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bX != c {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = bY
	goto ag
ao:
	aj = aD
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bV = Fn494(m, c, 12, aj^31, f, d+28, d+24, d+20, d+8)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = bW
	goto at
ap:
	aG = aE >> (uint(aF) % 32)
	goto aq
ar:
	aH = -1
	bT = base.I32_div_u_s(c^aH, int32(100))
	ai = bT ^ aH
	goto as
av:
	aI = aj + 1
	if aI != 30 {
		aj = aI
		goto au
	}
	goto f
ah:
	P = 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bZ = Fn494(m, c, 1, P, f, d+28, d+24, O, d+20)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto ax
	}
ay:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	aN = b0
	goto am
ax:
	if P != 30 {
		P = P + 1
		goto aw
	}
	goto ay
ai:
	b1 = base.I32_div_u_s(0-c, int32(100))
	al = b1 ^ -1
	goto aj
ak:
	aM = aK >> (uint(aL) % 32)
	goto al
D:
	m.StepsLeft = b - 1
	Fn457(m, R, o, q)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b8 = m.G1
	if b8 == aR {
		A = R
		H = f
		B = o
		C = q
		D = c
		I = G
		E = aR
		goto a
	}
	goto E
F:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	am = base.B2i32(aS == 0)
	g = aS
	goto G
H:
	if am != 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	x = q
	aW = cb & 31
az:
	ao = aW - 10
	switch ao {
	case 0:
		V = ao
		y = x
		goto c
	default:
		aY = x
	case 5:
		goto aA
	case 11:
		a0 = ao
		a1 = x
		goto M
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	S = cd
	T = aY
	goto I
aA:
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cc = base.B2i32(aX == 1)
	if aX == 1 {
		ab = g
		ac = c
		goto e
	}
	V = cc
	y = x
	goto c
g:
	aT = base.I32_rotl(g, int32(31))
	an = base.B2i32(5 < uint32(aT))
	aU = 1
	if aU<<(uint(aT)%32)&43 != 0 {
		goto aC
	}
	aV = aU
aD:
	if aV == 0 {
		aY = an
		goto aB
	}
	x = an
	aW = g&1 | 20
	goto az
aC:
	aV = an
	goto aD
J:
	aZ = 1
	m.StepsLeft = b - 1
	cf = Fn10772(m, g, S, aZ, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aZ {
		A = S
		H = f
		B = g
		C = T
		D = c
		I = G
		E = 2
		goto a
	}
	U = cf
	goto K
L:
	ci = base.B2i32(U == 0)
	if U == 0 {
		V = ci
		y = T
		goto c
	}
	ab = g
	ac = c
	goto e
N:
	ck = base.B2i32(uint32(g) < 2)
	if uint32(g) < 2 {
		ab = g
		ac = c
		goto e
	}
	a2 = ck
	goto O
P:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if cm != 0 {
		goto aE
	}
	bl = float64(1)
aF:
	W = j + 24
	ae = bl
	X = 1
	goto Q
aE:
	bl = float64(-1)
	goto aF
R:
	m.StepsLeft = b - 1
	Fn453(m, n, ae, W, r)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		A = W
		H = ae
		B = X
		C = y
		D = c
		I = G
		E = 3
		goto a
	}
	goto S
U:
	m.StepsLeft = b - 1
	Fn453(m, n, l, Y, r)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		A = z
		H = bm
		B = Y
		C = t
		D = ap
		I = l
		E = 4
		goto a
	}
	goto V
W:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = 0
	ct = m.G0
	e = ct - 32
	m.G0 = e
	if z < a3 {
		goto aG
	}
	as = z
aH:
	if base.F64_ne(l, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aI
	}
	aa = h - 1
	if aa < 0 {
		goto aJ
	}
	cD = base.I32_div_u_s(aa, int32(100))
	at = cD
aK:
	ba = aa * 1461
	bb = 2
	if aa < 0 {
		goto aL
	}
	bc = int32(uint32(ba) >> (uint(bb) % 32))
aM:
	bd = bc - at + at>>2 + 1721426
aN:
	be = bd + as - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	*(*int32)(unsafe.Add(a, uint32(v))) = base.B2i32(base.F64_gt(l, base.F64_convert_i32_s(be)) == 0)
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn495(m, cE, l, e+16, e+12)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = base.B2i32(cF == h) & base.B2i32(cG == as)
aO:
	m.G0 = e + 32
	ad = bf
	goto d
h:
	bf = 0
	goto aO
aG:
	if base.F64_ne(l, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aP
	}
	a4 = h * 1461
	a5 = 2
	if h < 0 {
		goto aQ
	}
	a6 = int32(uint32(a4) >> (uint(a5) % 32))
aR:
	if h < 0 {
		goto aS
	}
	cv = base.I32_div_u_s(h, int32(100))
	aq = cv
aT:
	a9 = a6 - aq + aq>>2 + 1721425
aU:
	m.StepsLeft = b - 1
	Fn495(m, a9+z+1, l, e+16, e+12)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cy != h {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = cz
	goto aH
aP:
	ar = a3
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cw = Fn494(m, h, 12, ar^31, l, e+28, e+24, e+20, e+8)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto aW
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = cx
	goto aU
aQ:
	a6 = a4 >> (uint(a5) % 32)
	goto aR
aS:
	a7 = -1
	cu = base.I32_div_u_s(h^a7, int32(100))
	aq = cu ^ a7
	goto aT
aW:
	a8 = ar + 1
	if a8 != 30 {
		ar = a8
		goto aV
	}
	goto h
aI:
	Z = 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cA = Fn494(m, h, 1, Z, l, e+28, e+24, t, e+20)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto aY
	}
aZ:
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = cB
	goto aN
aY:
	if Z != 30 {
		Z = Z + 1
		goto aX
	}
	goto aZ
aJ:
	cC = base.I32_div_u_s(0-h, int32(100))
	at = cC ^ -1
	goto aK
aL:
	bc = ba >> (uint(bb) % 32)
	goto aM
Y:
	ad = 0
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	bi = 1
	goto aa
ab:
	m.G0 = j + 32
	m.StepsLeft = b
	return ad
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dC, dD, dE, dF, dG, A, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, c, g, d, h, e, b3, b4, O, P, Q, dR, dS, dT, dU, dV int32
	var dW, dX, j, dY, dZ, aD, aE, y, d0, b5, b6, d1, b7, b8, a9, aF int32
	var aG, d2, R, b9, ba, bb, bc, d3, ca, d4, d5, cb, cc, d6, cd, ce int32
	var d7, cf, d8, f, S, w, E, d9, cg, ch, bd, ea, ci, eb, ec, ed int32
	var ee, ef, be, eg, eh, ei, J, bf, bg, ej, ek, el, em, en, eo, ep int32
	var bh, eq, er, es, cj, ck, bi, cl, cm, bj, et, cn, eu, ev, bk, ew int32
	var ex, bl, ey, ez, co, eA, cp, eB, cq, cr, eC, eD, eE, eF, eG, eH int32
	var bm, eI, eJ, eK, cs, ct, eL, aH, eM, cu, cv, C, eN, T, k, eO int32
	var cw, cx, bn, eP, cy, eQ, eR, eS, eT, eU, bo, eV, eW, eX, K, bp int32
	var bq, eY, eZ, e0, e1, e2, e3, e4, br, e5, e6, e7, cz, cA, bs, cB int32
	var cC, bt, e8, cD, e9, fa, bu, fb, fc, bv, fd, fe, cE, ff, cF, fg int32
	var cG, cH, fh, fi, fj, fk, fl, fm, bw, fn, fo, fp, cI, fq, aI, fr int32
	var cJ, U, fs, cK, V, aJ, ft, aK, fu, aL, fv, fw, fx, fy, fz, bx int32
	var fA, fB, fC, W, cL, cM, fD, fE, fF, fG, fH, fI, fJ, X, fK, fL int32
	var cN, cO, F, cP, Y, fM, fN, fO, cQ, fP, fQ, by, fR, aM, fS, Z int32
	var fT, fU, cR, fV, aN, fW, cS, fX, aO, fY, fZ, f0, bz, f1, bA, f2 int32
	var f3, f4, aP, aQ, aR, f5, f6, f7, f8, f9, ga, bB, gb, gc, gd, cT int32
	var ge, cU, D, x, gf, aS, gg, aT, gh, gi, gj, gk, gl, bC, gm, gn int32
	var gp, aa, cV, cW, gq, gr, gs, gt, gu, gv, gw, ab, gx, gy, cX, cY int32
	var G, cZ, ac, gz, gA, gB, c0, gC, gD, bD, gE, aU, gF, ad, gG, gH int32
	var c1, gI, aV, gJ, c2, gK, aW, gL, gM, gN, bE, gO, bF, gP, gQ, gR int32
	var aX, aY, aZ, gS, gT, gU, gV, gW, gX, bG, gY, gZ, g0, c3, g1, c4 int32
	var c5, z, g2, c6, ae, a0, g3, g4, g5, g6, c7, H, g7, i, g8, bH int32
	var g9, ha, hb, hc, hd, he, hf, c8, hg, c9, hh, hi, da, a1, hj, hk int32
	var db, dc, hl, dd, hm, hn, ho, hp, hq, hr, hs, bI, ht, a2, hu, a3 int32
	var hv, hw, hx, a4, hy, af, ag, ah, ai, aj, ak, al, am, hz, hA, hB int32
	var L, an, ao, ap, aq, ar, as, at, hC, de, hD, hE, hF, hG, hH, bJ int32
	var hI, hJ, hK, au, bK, df, hL, hM, hN, hO, hP, hQ, hR, bL, hS, hT int32
	var a5, dg, hU, dh, di, hV, hW, hX, hY, bM, hZ, dj, h0, h1, dk, dl int32
	var h2, h3, h4, h5, h6, h7, bN, h8, h9, ia, ib, ic, av, N, aw, ax int32
	var ay, az, aA, aB, id, dm, ie, ig, ih, ii, ij, bO, ik, il, im, aC int32
	var bP, dn, in, io, ip, iq, ir, is, it, bQ, iu, iv, a6, do, iw, dp int32
	var dq, ix, iy, iz, iA, bR, iB, dr, iC, iD, ds, dt, iE, iF, iG, iH int32
	var iI, iJ, bS, iK, iL, iM, iN, iO, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var iP, iQ, a7, iR, iS, iT, du, dv, dw, dx, dy, b1, dz, dA, dB, iU int32
	var iV, iW, b2, iX, iY, iZ, l, n, o, p, q, r, s, t, u, v int32
	var i0, i1, i2, i3, i4, i5, B, i6, i7, i8 int32
	var a8 int64
	I = 0
	dC = m.G1
	if dC == 2 {
		goto t
	}
	c = l0
	g = l1
	d = l2
	h = l3
	e = l4
	b3 = I
	b4 = I
	O = I
	P = I
	Q = I
u:
	dR = m.G1
	if dR == 2 {
		goto v
	}
	j = I
w:
	dY = m.G1
	if dY == 0 {
		goto x
	}
	aE = b3
	y = b4
y:
	d0 = m.G1
	if d0 == 0 {
		goto z
	}
	a9 = aE
	aF = O
	aG = P
A:
	d2 = m.G1
	if d2 == 0 {
		goto B
	}
	bb = a9
	bc = Q
C:
	d3 = m.G1
	ca = 0
	if base.B2i32(d3 == ca)|base.B2i32(j == ca) != 0 {
		goto D
	}
E:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
	cb = bb
	cc = bc
G:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	f = cb
	S = aF
	w = aG
	E = cc
I:
	d9 = m.G1
	if d9 == 0 {
		goto J
	}
	bd = S
K:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	aH = g
M:
	eM = m.G1
	if eM == 0 {
		goto N
	}
	cu = bd
O:
	cv = aH
	C = cu
P:
	eN = m.G1
	if eN == 0 {
		goto Q
	}
	T = cv
	k = E
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	bn = T
T:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
	aI = bn
V:
	fr = m.G1
	if fr == 0 {
		goto W
	}
	cJ = aI
X:
	U = cJ
Y:
	fs = m.G1
	if fs == 0 {
		goto Z
	}
	V = d
	aJ = w
aa:
	ft = m.G1
	if ft == 0 {
		goto ab
	}
	aK = C
ac:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 3) != 0 {
		goto ad
	}
	cU = aJ
ae:
	D = aK
	x = cU
af:
	gf = m.G1
	if gf == 0 {
		goto ag
	}
	aS = U
ah:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(j == 4) != 0 {
		goto ai
	}
	c4 = V
aj:
	c5 = aS
	z = c4
ak:
	g2 = m.G1
	if g2 == 0 {
		goto al
	}
	ae = c5
	a0 = h
am:
	g3 = m.G1
	if g3|a0 != 0 {
		goto an
	}
	H = e >> 1
ao:
	g7 = m.G1
	if g7 != 0 {
		goto ap
	}
	i = y + 16
aq:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(j == 6) != 0 {
		goto ar
	}
	a2 = ae
as:
	hu = m.G1
	if hu == 0 {
		goto at
	}
	a3 = a2
au:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(j == 7) != 0 {
		goto av
	}
	a4 = a3
aw:
	hy = m.G1
	if hy == 0 {
		goto ax
	}
	af = a4
	ag = z
	ah = i
	ai = H
	aj = f
	ak = D
	al = x
	am = k
e:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 8) != 0 {
		goto ay
	}
az:
	hB = m.G1
	if hB == 0 {
		goto aA
	}
	L = af
	an = ag
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = am
f:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 9) != 0 {
		goto aB
	}
aC:
	ic = m.G1
	if ic == 0 {
		goto aD
	}
	av = L
	N = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	aA = as
	aB = at
g:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(j == 10) != 0 {
		goto aE
	}
aF:
	iO = m.G1
	if iO == 0 {
		goto aG
	}
	bT = av
	bU = N
	bV = aw
	bW = ax
	bX = ay
	bY = az
	bZ = aA
	b0 = aB
aH:
	iP = m.G1
	if iP == 0 {
		goto aI
	}
	a7 = c
aJ:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(j == 11) != 0 {
		goto aK
	}
aL:
	iT = m.G1
	if iT == 0 {
		goto aM
	}
	du = a7
	dv = bT
	dw = bU
	dx = bV
	dy = bW
	b1 = bX
	dz = bY
	dA = bZ
	dB = b0
aN:
	iU = m.G1
	if iU == 0 {
		goto aO
	}
	b2 = du
aP:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(j == 12) != 0 {
		goto aQ
	}
aR:
	iZ = m.G1
	if iZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 40
	dG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dH
	g = dQ
	d = dI
	h = dJ
	e = dK
	b3 = dL
	b4 = dM
	O = dN
	P = dO
	Q = dP
	goto u
a:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = v
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = u
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 40
	m.StepsLeft = b
	return 0
v:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	j = dX
	goto w
x:
	dZ = m.G0
	aD = dZ - 80
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = g
	aE = base.B2i32(c == 0)
	y = aD
	goto y
z:
	if aE != 0 {
		af = g
		ag = d
		ah = h
		ai = e
		aj = aE
		ak = O
		al = P
		am = Q
		goto e
	}
	b5 = c & 3
	if b5 != 0 {
		af = g
		ag = d
		ah = h
		ai = e
		aj = b5
		ak = O
		al = P
		am = Q
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = base.B2i32(b6&31 != 12)
	if b6&31 != 12 {
		af = g
		ag = d
		ah = h
		ai = e
		aj = d1
		ak = O
		al = P
		am = Q
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = b7 & -2
	a9 = b8
	aF = b8
	aG = b7
	goto A
B:
	R = a9
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = base.B2i32(R == 17255192)
	if R == 17255192 {
		cb = R
		cc = b9
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if ba != 0 {
		R = ba
		goto aT
	}
	bb = ba
	bc = b9
	goto C
D:
	m.StepsLeft = b - 1
	Fn5019(m, aF, 17255192)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		l = c
		n = g
		o = d
		p = h
		q = e
		r = bb
		s = aF
		t = aG
		u = bc
		v = 0
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cd = c + 20
	ce = 1
	if aG&ce == 0 {
		goto aU
	}
	cf = cd
aV:
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	f = cf
	S = ce
	w = d8
	E = base.B2i32(g == 2)
	goto I
aU:
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = d7
	goto aV
J:
	if E != 0 {
		cv = g
		C = S
		goto P
	}
	if g == 0 {
		L = g
		an = d
		ao = h
		ap = e
		aq = f
		ar = S
		as = w
		at = E
		goto f
	}
	if g&3 != 0 {
		L = g
		an = d
		ao = h
		ap = e
		aq = f
		ar = S
		as = w
		at = E
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = base.B2i32(cg&31 != 5)
	if cg&31 != 5 {
		L = g
		an = d
		ao = h
		ap = e
		aq = f
		ar = ch
		as = w
		at = E
		goto f
	}
	bd = ch
	goto K
L:
	ci = 0
	eb = m.G1
	if eb == 2 {
		goto aW
	}
	J = g
	bf = w
	bg = ci
aX:
	ej = m.G1
	if ej == 2 {
		goto aY
	}
	bh = ci
aZ:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto a0
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	cj = 127
	ck = int32(uint32(es)>>22) & cj
	bi = ck
	cl = base.B2i32(ck != cj)
a1:
	if cl != 0 {
		goto a2
	}
	cm = 1
a3:
	bj = 0
	et = m.G1
	if base.B2i32(et == bj)|base.B2i32(bh == bj) != 0 {
		goto a4
	}
	cn = bj
a5:
	if cn != 0 {
		goto a6
	}
	bk = bi
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	bl = bk
a9:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(bh == 1) != 0 {
		goto ba
	}
	cp = J
bb:
	eB = m.G1
	if eB == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ct = 1
	eL = m.G1
	if eL == ct {
		l = c
		n = g
		o = d
		p = h
		q = e
		r = f
		s = bd
		t = w
		u = E
		v = ct
		goto a
	}
	aH = cs
	goto M
aW:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(be)))
	eh = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(be)+4))
	J = eg
	bf = ei
	bg = eh
	goto aX
j:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cr
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = J
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = cq
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	cs = 0
	goto i
aY:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bh = ep
	goto aZ
a0:
	bi = bg
	cl = bg
	goto a1
a2:
	cm = eq
	goto a3
a4:
	cn = cm
	goto a5
a6:
	m.StepsLeft = b - 1
	eu = Fn4504(m, J)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		cq = bi
		cr = 0
		goto j
	}
	bk = eu
	goto a7
a8:
	m.StepsLeft = b - 1
	ex = Fn4511(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = ex
	goto a9
ba:
	m.StepsLeft = b - 1
	ez = Fn9448(m, J, bl, bf, 0, 2)
	a = m.M
	b = m.StepsLeft
	co = 1
	eA = m.G1
	if eA == co {
		cq = bl
		cr = co
		goto j
	}
	cp = ez
	goto bb
bc:
	cs = cp
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = aH
	cu = base.B2i32(aH == 2)
	goto O
Q:
	T = 1
	k = base.B2i32(d == 2)
	goto R
S:
	if k != 0 {
		U = T
		goto Y
	}
	if d == 0 {
		av = T
		N = d
		aw = h
		ax = e
		ay = f
		az = C
		aA = w
		aB = k
		goto g
	}
	if d&3 != 0 {
		av = T
		N = d
		aw = h
		ax = e
		ay = f
		az = C
		aA = w
		aB = k
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = base.B2i32(cw&31 != 5)
	if cw&31 != 5 {
		av = cx
		N = d
		aw = h
		ax = e
		ay = f
		az = C
		aA = w
		aB = k
		goto g
	}
	bn = cx
	goto T
U:
	cy = 0
	eQ = m.G1
	if eQ == 2 {
		goto bd
	}
	K = d
	bp = w
	bq = cy
be:
	eY = m.G1
	if eY == 2 {
		goto bf
	}
	br = cy
bg:
	e5 = m.G1
	e6 = m.G1
	if e6 != 0 {
		goto bh
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	cz = 127
	cA = int32(uint32(e7)>>22) & cz
	bs = cA
	cB = base.B2i32(cA != cz)
bi:
	if cB != 0 {
		goto bj
	}
	cC = 1
bk:
	bt = 0
	e8 = m.G1
	if base.B2i32(e8 == bt)|base.B2i32(br == bt) != 0 {
		goto bl
	}
	cD = bt
bm:
	if cD != 0 {
		goto bn
	}
	bu = bs
bo:
	fb = m.G1
	if fb == 0 {
		goto bp
	}
	bv = bu
bq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(br == 1) != 0 {
		goto br
	}
	cF = K
bs:
	fg = m.G1
	if fg == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fq = m.G1
	if fq == 1 {
		l = c
		n = bn
		o = d
		p = h
		q = e
		r = f
		s = C
		t = w
		u = k
		v = 2
		goto a
	}
	aI = cI
	goto V
bd:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bo)))
	eW = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	K = eV
	bp = eX
	bq = eW
	goto be
l:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = cH
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = K
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = cG
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	cI = 0
	goto k
bf:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	br = e4
	goto bg
bh:
	bs = bq
	cB = bq
	goto bi
bj:
	cC = e5
	goto bk
bl:
	cD = cC
	goto bm
bn:
	m.StepsLeft = b - 1
	e9 = Fn4504(m, K)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cG = bs
		cH = 0
		goto l
	}
	bu = e9
	goto bo
bp:
	m.StepsLeft = b - 1
	fc = Fn4511(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = fc
	goto bq
br:
	m.StepsLeft = b - 1
	fe = Fn9448(m, K, bv, bp, 0, 2)
	a = m.M
	b = m.StepsLeft
	cE = 1
	ff = m.G1
	if ff == cE {
		cG = bv
		cH = cE
		goto l
	}
	cF = fe
	goto bs
bt:
	cI = cF
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = aI
	cJ = base.B2i32(aI == 2)
	goto X
Z:
	cK = 0
	V = cK
	aJ = cK
	goto aa
ab:
	if C != 0 {
		D = C
		x = aJ
		goto af
	}
	aK = y + 76
	goto ac
ad:
	aL = 0
	fv = m.G1
	if fv == 2 {
		goto bu
	}
	W = aK
	cL = aL
	cM = aL
bv:
	fD = m.G1
	if fD == 2 {
		goto bw
	}
	X = aL
bx:
	fK = m.G1
	if fK == 0 {
		goto by
	}
	F = cL
	cP = aL
	Y = cM
bz:
	fM = m.G1
	if fM == 0 {
		goto bA
	}
bB:
	fO = m.G1
	cQ = 0
	if base.B2i32(fO == cQ)|base.B2i32(X == cQ) != 0 {
		goto bC
	}
	by = F
bD:
	fR = m.G1
	if fR == 0 {
		goto bE
	}
bF:
	aM = by
bG:
	fS = m.G1
	if fS != 0 {
		goto bH
	}
	Z = Y + 12
bI:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(X == 1) != 0 {
		goto bJ
	}
	aN = aM
bK:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	aO = aN
bM:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(X == 2) != 0 {
		goto bN
	}
bO:
	f0 = m.G1
	if f0 == 0 {
		goto bP
	}
	bz = aO
bQ:
	f1 = m.G1
	if f1 == 0 {
		goto bR
	}
	bA = bz
bS:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(X == 3) != 0 {
		goto bT
	}
bU:
	f4 = m.G1
	if f4 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ge = m.G1
	if ge == 1 {
		l = c
		n = U
		o = V
		p = h
		q = e
		r = f
		s = aK
		t = aJ
		u = k
		v = 3
		goto a
	}
	cU = cT
	goto ae
bu:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(bx)))
	fB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	W = fA
	cL = fB
	cM = fC
	goto bv
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aR
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aP
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = Y
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 12
	cT = 0
	goto m
bw:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	X = fJ
	goto bx
by:
	fL = m.G0
	cN = fL - 16
	m.G0 = cN
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	F = cO
	cP = base.B2i32(cO == 0)
	Y = cN
	goto bz
bA:
	if cP != 0 {
		goto n
	}
	if F&3 != 0 {
		goto n
	}
	fN = *(*int32)(unsafe.Add(a, uint32(F)))
	if fN&31 == 5 {
		aM = F
		goto bG
	}
n:
	goto bB
bC:
	m.StepsLeft = b - 1
	fP = Fn7561(m, F, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		aP = W
		aQ = F
		aR = 0
		goto b
	}
	by = fP
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	goto bF
bH:
	Z = W
	goto bI
bJ:
	m.StepsLeft = b - 1
	fU = Fn9516(m, aM, Z)
	a = m.M
	b = m.StepsLeft
	cR = 1
	fV = m.G1
	if fV == cR {
		aP = Z
		aQ = aM
		aR = cR
		goto b
	}
	aN = fU
	goto bK
bL:
	if aN != 0 {
		bz = aN
		goto bQ
	}
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fX != 0 {
		bA = cS
		goto bS
	}
	aO = cS
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn4979(m, aO, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		aP = Z
		aQ = aO
		aR = 2
		goto b
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = Y + 16
	cT = bz
	goto m
bT:
	m.StepsLeft = b - 1
	Fn4979(m, bA, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		aP = Z
		aQ = bA
		aR = 3
		goto b
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if U != 0 {
		c5 = U
		z = V
		goto ak
	}
	aS = y + 72
	goto ah
ai:
	aT = 0
	gh = m.G1
	if gh == 2 {
		goto bW
	}
	aa = aS
	cV = aT
	cW = aT
bX:
	gq = m.G1
	if gq == 2 {
		goto bY
	}
	ab = aT
bZ:
	gx = m.G1
	if gx == 0 {
		goto b0
	}
	G = cV
	cZ = aT
	ac = cW
b1:
	gz = m.G1
	if gz == 0 {
		goto b2
	}
b3:
	gB = m.G1
	c0 = 0
	if base.B2i32(gB == c0)|base.B2i32(ab == c0) != 0 {
		goto b4
	}
	bD = G
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
b7:
	aU = bD
b8:
	gF = m.G1
	if gF != 0 {
		goto b9
	}
	ad = ac + 12
ca:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ab == 1) != 0 {
		goto cb
	}
	aV = aU
cc:
	gJ = m.G1
	if gJ == 0 {
		goto cd
	}
	aW = aV
ce:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(ab == 2) != 0 {
		goto cf
	}
cg:
	gN = m.G1
	if gN == 0 {
		goto ch
	}
	bE = aW
ci:
	gO = m.G1
	if gO == 0 {
		goto cj
	}
	bF = bE
ck:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(ab == 3) != 0 {
		goto cl
	}
cm:
	gR = m.G1
	if gR == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g1 = m.G1
	if g1 == 1 {
		l = c
		n = aS
		o = V
		p = h
		q = e
		r = f
		s = D
		t = x
		u = k
		v = 4
		goto a
	}
	c4 = c3
	goto aj
bW:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 12
	gl = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(bC)))
	gn = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aa = gm
	cV = gn
	cW = gp
	goto bX
c:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aZ
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aX
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = ac
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 12
	c3 = 0
	goto o
bY:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	ab = gw
	goto bZ
b0:
	gy = m.G0
	cX = gy - 16
	m.G0 = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	G = cY
	cZ = base.B2i32(cY == 0)
	ac = cX
	goto b1
b2:
	if cZ != 0 {
		goto p
	}
	if G&3 != 0 {
		goto p
	}
	gA = *(*int32)(unsafe.Add(a, uint32(G)))
	if gA&31 == 5 {
		aU = G
		goto b8
	}
p:
	goto b3
b4:
	m.StepsLeft = b - 1
	gC = Fn7561(m, G, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		aX = aa
		aY = G
		aZ = 0
		goto c
	}
	bD = gC
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	goto b7
b9:
	ad = aa
	goto ca
cb:
	m.StepsLeft = b - 1
	gH = Fn9516(m, aU, ad)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gI = m.G1
	if gI == c1 {
		aX = ad
		aY = aU
		aZ = c1
		goto c
	}
	aV = gH
	goto cc
cd:
	if aV != 0 {
		bE = aV
		goto ci
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if gK != 0 {
		bF = c2
		goto ck
	}
	aW = c2
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn4979(m, aW, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		aX = ad
		aY = aW
		aZ = 2
		goto c
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.G0 = ac + 16
	c3 = bE
	goto o
cl:
	m.StepsLeft = b - 1
	Fn4979(m, bF, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		aX = ad
		aY = bF
		aZ = 3
		goto c
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	c6 = 0
	ae = base.B2i32(h != c6)
	a0 = base.B2i32(e&1 == c6)
	goto am
an:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 5) != 0 {
		goto co
	}
	c7 = e
cp:
	H = c7
	goto ao
co:
	m.StepsLeft = b - 1
	g5 = Fn7346(m, e)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		l = c
		n = ae
		o = z
		p = a0
		q = e
		r = f
		s = D
		t = x
		u = k
		v = 5
		goto a
	}
	c7 = g5
	goto cp
ap:
	i = a0
	goto aq
ar:
	bH = 0
	g9 = m.G1
	if g9 == 2 {
		goto cq
	}
	c8 = bH
cr:
	hg = m.G1
	if i != 0 {
		goto cs
	}
	c9 = 1
ct:
	if c9 == 0 {
		goto cu
	}
	hl = m.G1
	dd = 0
	if base.B2i32(hl == dd)|base.B2i32(c8 == dd) != 0 {
		goto cv
	}
cw:
	hn = m.G1
	if hn == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ht = m.G1
	if ht == 1 {
		l = c
		n = ae
		o = z
		p = i
		q = H
		r = f
		s = D
		t = x
		u = k
		v = 6
		goto a
	}
	a2 = bI
	goto as
cy:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	bI = 0
	goto h
cq:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c8 = hf
	goto cr
cs:
	c9 = hg
	goto ct
cu:
	if x != 0 {
		goto cz
	}
	a1 = 0
cA:
	if z != 0 {
		goto cB
	}
	dc = bH
cC:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = a8
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(i))) = 9
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a1
	bI = 1
	goto h
d:
	bI = bH
	goto h
cz:
	m.StepsLeft = b - 1
	hh = Fn12614(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hi = Fn266(m, x, hh)
	a = m.M
	b = m.StepsLeft
	if hi == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	da = Fn12611(m, x)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto d
	}
	a1 = da
	goto cA
q:
	if a1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12630(m, a1)
	a = m.M
	b = m.StepsLeft
	goto d
cB:
	m.StepsLeft = b - 1
	hj = Fn12614(m, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hk = Fn266(m, z, hj)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	db = Fn12611(m, z)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto q
	}
	dc = db
	goto cC
cv:
	m.StepsLeft = b - 1
	Fn12479(m, 16789930, 16909946, 938, 16865863)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		goto cy
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if a2 == 0 {
		bT = a2
		bU = z
		bV = i
		bW = H
		bX = f
		bY = D
		bZ = x
		b0 = k
		goto aH
	}
	a3 = y + 16
	goto au
av:
	m.StepsLeft = b - 1
	hw = Fn744(m, f, a3)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		l = c
		n = a3
		o = z
		p = i
		q = H
		r = f
		s = D
		t = x
		u = k
		v = 7
		goto a
	}
	a4 = hw
	goto aw
ax:
	if a4 == 0 {
		du = c
		dv = a4
		dw = z
		dx = i
		dy = H
		b1 = f
		dz = D
		dA = x
		dB = k
		goto aN
	}
	m.G0 = y + 80
	m.StepsLeft = b
	return c
ay:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16826316)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		l = c
		n = af
		o = ag
		p = ah
		q = ai
		r = aj
		s = ak
		t = al
		u = am
		v = 8
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	de = 0
	hD = m.G1
	if hD == 2 {
		goto cD
	}
	au = L
	bK = 5
	df = de
cE:
	hL = m.G1
	if hL == 2 {
		goto cF
	}
	bL = de
cG:
	hS = m.G1
	hT = m.G1
	if hT != 0 {
		goto cH
	}
	a5 = base.B2i32(au != 10)
cI:
	if a5 != 0 {
		goto cJ
	}
	dg = 1
cK:
	if dg != 0 {
		goto cL
	}
cM:
	hX = m.G1
	if hX == 0 {
		goto cN
	}
	bM = a5
cO:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(bL == 1) != 0 {
		goto cP
	}
cQ:
	h1 = m.G1
	if h1 == 0 {
		goto cR
	}
cS:
	ib = m.G1
	if ib == 1 {
		l = c
		n = L
		o = an
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = 9
		goto a
	}
	goto aC
cD:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 12
	hH = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	au = hI
	bK = hJ
	df = hK
	goto cE
r:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = dl
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = au
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dk
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 12
	goto cS
cF:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	bL = hR
	goto cG
cH:
	a5 = df
	goto cI
cJ:
	dg = hS
	goto cK
cL:
	hU = m.G1
	dh = 0
	if base.B2i32(hU == dh)|base.B2i32(bL == dh) != 0 {
		goto cT
	}
cU:
	hW = m.G1
	if hW == 0 {
		goto cV
	}
	goto cM
cT:
	di = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, di)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		dk = a5
		dl = di
		goto r
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	hY = Fn5023(m, au)
	a = m.M
	b = m.StepsLeft
	bM = hY
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn5022(m, au, bM, bK)
	a = m.M
	b = m.StepsLeft
	dj = 1
	h0 = m.G1
	if h0 == dj {
		dk = bM
		dl = dj
		goto r
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dm = 0
	ie = m.G1
	if ie == 2 {
		goto cW
	}
	aC = N
	bP = 5
	dn = dm
cX:
	in = m.G1
	if in == 2 {
		goto cY
	}
	bQ = dm
cZ:
	iu = m.G1
	iv = m.G1
	if iv != 0 {
		goto c0
	}
	a6 = base.B2i32(aC != 10)
c1:
	if a6 != 0 {
		goto c2
	}
	do = 1
c3:
	if do != 0 {
		goto c4
	}
c5:
	iz = m.G1
	if iz == 0 {
		goto c6
	}
	bR = a6
c7:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(bQ == 1) != 0 {
		goto c8
	}
c9:
	iD = m.G1
	if iD == 0 {
		goto da
	}
db:
	iN = m.G1
	if iN == 1 {
		l = c
		n = av
		o = N
		p = aw
		q = ax
		r = ay
		s = az
		t = aA
		u = aB
		v = 10
		goto a
	}
	goto aF
cW:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(bO)))
	il = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	im = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	aC = ik
	bP = il
	dn = im
	goto cX
s:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = dt
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = ds
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 12
	goto db
cY:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	bQ = it
	goto cZ
c0:
	a6 = dn
	goto c1
c2:
	do = iu
	goto c3
c4:
	iw = m.G1
	dp = 0
	if base.B2i32(iw == dp)|base.B2i32(bQ == dp) != 0 {
		goto dc
	}
dd:
	iy = m.G1
	if iy == 0 {
		goto de
	}
	goto c5
dc:
	dq = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, dq)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		ds = a6
		dt = dq
		goto s
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.StepsLeft = b - 1
	iA = Fn5023(m, aC)
	a = m.M
	b = m.StepsLeft
	bR = iA
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn5022(m, aC, bR, bP)
	a = m.M
	b = m.StepsLeft
	dr = 1
	iC = m.G1
	if iC == dr {
		ds = bR
		dt = dr
		goto s
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	iQ = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = iQ
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4979(m, a7, 16789601, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		l = a7
		n = bT
		o = bU
		p = bV
		q = bW
		r = bX
		s = bY
		t = bZ
		u = b0
		v = 11
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iV = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = iV
	iW = *(*int32)(unsafe.Add(a, _consts[6]))
	b2 = iW
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4979(m, b2, 16819910, y)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		l = b2
		n = dv
		o = dw
		p = dx
		q = dy
		r = b1
		s = dz
		t = dA
		u = dB
		v = 12
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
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
	b1 = Fn7517(m, b0)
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
		G = 20116836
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
	aO = 20118364
aQ:
	G = aO
	goto c
aO:
	G = 20116832
	goto c
aN:
	G = 20116828
	goto c
aP:
	aO = 20116764
	goto aQ
aJ:
	m.StepsLeft = b - 1
	b3 = Fn10497(m, R, ak, 4875)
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
	Fn4979(m, E, 16955536, U)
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
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	V = cn
	goto z
A:
	m.StepsLeft = b - 1
	Fn4979(m, V, 16972986, u)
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
	if Z == 19316692 {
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
	Fn5019(m, q, 19316692)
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
	Fn1911(m, e, d, c)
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
	cG = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = cG
	goto X
Y:
	m.StepsLeft = b - 1
	cI = Fn5914(m, c, ac)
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
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = cN
	goto ab
ac:
	m.StepsLeft = b - 1
	cP = Fn5914(m, c, ad)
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
	cU = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = cU
	goto af
aY:
	ba = 2
	goto aZ
ag:
	m.StepsLeft = b - 1
	cW = Fn5914(m, c, ae)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	af = c1
	goto aj
a0:
	bb = 4
	goto a1
ak:
	m.StepsLeft = b - 1
	c3 = Fn5914(m, c, af)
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
	Fn5020(m, r, 16828975)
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
	dd = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = dd
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4979(m, aA, 16797978, 0)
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
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cO, cP, cQ, cR, cS, u, cT, cU, cV, cW, cX, cY, cZ, c, q int32
	var v, K, bs, bt, L, c0, c1, c2, c3, c4, c5, c6, e, c7, c8, bu int32
	var Z, o, c9, bv, bw, da, bx, by, aQ, aa, p, db, ab, aR, aS, dc int32
	var bz, dd, de, bA, df, bB, dg, A, bC, dh, di, dj, dk, aT, bD, ac int32
	var x, H, aU, dl, aV, dm, dn, do, dp, dq, bE, dr, ds, ad, bF, dt int32
	var du, dv, dw, dx, dy, dz, bG, dA, bH, B, bI, dB, dC, dD, bJ, dE int32
	var dF, aW, dG, bK, dH, dI, dJ, dK, dL, dM, dN, bL, dO, dP, dQ, bM int32
	var bN, dR, bO, dS, bP, dT, N, aX, dU, ae, dV, dW, dX, dY, dZ, aY int32
	var d0, d1, d2, O, bQ, bR, d3, d4, d5, d6, d7, d8, d9, P, ea, eb int32
	var bS, bT, C, bU, Q, ec, ed, ee, bV, ef, eg, aZ, eh, af, ei, R int32
	var ej, ek, bW, el, ag, em, bX, en, ah, eo, ep, eq, a0, er, a1, es int32
	var et, eu, ai, aj, ak, ev, ew, ex, ey, ez, eA, a2, eB, eC, eD, bY int32
	var eE, a3, eF, S, T, U, V, W, eG, eH, eI, a4, al, am, an, ao int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, ap, eR, eS, eT, eU, eV, eW, eX int32
	var a5, eY, bZ, eZ, e0, aq, e1, e2, b0, e3, b1, e4, b2, b3, e5, e6 int32
	var e7, e8, e9, b4, fa, fb, fc, fd, fe, b5, ff, ar, fg, fh, fi, b6 int32
	var as, at, a6, au, fj, av, fk, a7, fl, fm, fn, fo, fp, b7, fq, fr int32
	var aw, b8, fs, ft, fu, fv, fw, fx, fy, b9, fz, ca, D, cb, fA, fB int32
	var fC, cc, fD, fE, a8, fF, cd, fG, fH, fI, fJ, fK, fL, fM, ce, fN int32
	var fO, fP, cf, fQ, a9, fR, X, ax, ay, az, aA, fS, cg, fT, fU, fV int32
	var fW, fX, ba, fY, fZ, f0, aB, bb, bc, f1, f2, f3, f4, f5, f6, f7 int32
	var bd, f8, ch, f9, ga, be, gb, ci, gc, gd, cj, ck, ge, gf, gg, gh int32
	var gi, gj, bf, gk, gl, gm, gn, gp, aC, I, d, t, E, gq, gr, aD int32
	var gs, gt, cl, F, gu, bg, gv, gw, gx, gy, gz, bh, gA, gB, cm, cn int32
	var gC, gD, gE, gF, gG, gH, gI, bi, gJ, gK, Y, aE, gL, co, gM, cp int32
	var gN, gO, bj, gP, cq, cr, gQ, gR, cs, gS, ct, cu, gT, cv, cw, gU int32
	var gV, gW, gX, gY, gZ, bk, g0, g1, g2, cx, g3, y, g4, cy, cz, g5 int32
	var g6, bl, bm, g7, g8, aF, aG, g9, ha, hb, aH, hc, hd, he, aI, hf int32
	var hg, hh, bn, aJ, aK, hi, hj, hk, hl, hm, hn, ho, hp, aL, hq, hr int32
	var hs, ht, hu, hv, hw, bo, hx, cA, hy, hz, aM, hA, hB, cB, hC, cC int32
	var hD, cD, cE, hE, hF, hG, hH, hI, cF, hJ, hK, hL, hM, hN, cG, hO int32
	var aN, hP, hQ, hR, cH, cI, cJ, hS, hT, bp, hU, hV, hW, f, g, h int32
	var i, j, k, hX, hY, hZ, h0, h1, h2, w, h3, h4, h5 int32
	var cK, h6, h7, r, s, cL, G, z, h8, bq, cM, aO, aP, br, cN, l int64
	var n int64
	J = 0
	cK = 0
	cO = m.G1
	if cO == 2 {
		goto s
	}
	c = l0
	q = l1
	v = l2
	K = J
	bs = J
	bt = J
	L = J
	r = cK
	s = cK
t:
	c0 = m.G1
	if c0 == 2 {
		goto u
	}
	e = J
v:
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	Z = bs
	o = bt
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	aQ = K
	aa = Z
	p = L
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	aS = aQ
B:
	dc = m.G1
	bz = 0
	if base.B2i32(dc == bz)|base.B2i32(e == bz) != 0 {
		goto C
	}
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	bA = aS
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	ac = c
	x = q
	H = bA
	aU = aa
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	bO = ac
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	N = bO
	aX = aU
L:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	a3 = aX
N:
	eF = m.G1
	if eF == 0 {
		aC = N
		I = x
		d = H
		t = a3
		E = p
		goto c
	}
	S = N
	T = x
	U = H
	V = a3
	W = p
d:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	a4 = S
	al = T
	am = U
	an = V
	ao = W
R:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	ar = a4
T:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	b6 = ar
	as = al
	at = am
	a6 = an
	au = ao
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	av = b6
Z:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	a9 = av
ab:
	fR = m.G1
	if fR == 0 {
		goto ac
	}
	X = a9
	ax = as
	ay = at
	az = a6
	aA = au
e:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	aC = X
	I = ax
	d = ay
	t = az
	E = aA
c:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	aD = aC
ah:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
	F = aD
	G = r
	z = s
aj:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
	y = I
al:
	g4 = m.G1
	if g4 == 0 {
		goto am
	}
	aF = F
	aG = E
an:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
	aH = aF
ap:
	hc = m.G1
	if hc == 0 {
		goto aq
	}
	aI = y
ar:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	hh = m.G1
	if hh == 0 {
		goto au
	}
	bn = aH
	aJ = aI
	aK = aG
	aO = G
	aP = z
av:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 11) != 0 {
		goto aw
	}
	aN = bn
ax:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(e == 12) != 0 {
		goto ay
	}
az:
	hR = m.G1
	if hR == 0 {
		goto aA
	}
	cH = aN
	cI = aJ
	cJ = aK
	br = aO
	cN = aP
aB:
	hS = m.G1
	if hS == 0 {
		goto aC
	}
	bp = cH
aD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
aF:
	hW = m.G1
	if hW == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 44
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h6 = *(*int64)(unsafe.Add(a, uint32(u)+28))
	h7 = *(*int64)(unsafe.Add(a, uint32(u)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cT
	q = cZ
	v = cU
	K = cV
	bs = cW
	bt = cX
	L = cY
	r = h6
	s = h7
	goto t
a:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = k
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = n
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 44
	m.StepsLeft = b
	return 0
u:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	e = c6
	goto v
w:
	c8 = m.G0
	bu = c8 - 16
	m.G0 = bu
	Z = base.B2i32(v == 0)
	o = bu
	goto x
y:
	if Z != 0 {
		S = c
		T = q
		U = K
		V = Z
		W = L
		goto d
	}
	bv = v & 3
	if bv != 0 {
		S = c
		T = q
		U = K
		V = bv
		W = L
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	da = base.B2i32(bw&31 != 12)
	if bw&31 != 12 {
		S = c
		T = q
		U = K
		V = da
		W = L
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	by = bx & -2
	aQ = by
	aa = by
	p = bx
	goto z
A:
	ab = aQ
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 19316884 {
		bA = ab
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if aR != 0 {
		ab = aR
		goto aH
	}
	aS = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn5019(m, aa, 19316884)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		f = c
		g = q
		h = aS
		i = aa
		j = p
		l = r
		n = s
		k = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bB = v + 20
	if p&1 == 0 {
		goto aI
	}
	A = bB
aJ:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = base.B2i32(bC == 0)
	if bC == 0 {
		a4 = c
		al = q
		am = A
		an = dh
		ao = p
		goto R
	}
	di = base.B2i32(c <= 0)
	if c <= 0 {
		X = c
		ax = q
		ay = A
		az = di
		aA = p
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dj
	dk = base.B2i32(c == 1)
	if c == 1 {
		b6 = c
		as = q
		at = A
		a6 = dk
		au = p
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aT
	bD = base.B2i32(c != 2)
	if c != 2 {
		X = c
		ax = aT
		ay = A
		az = bD
		aA = p
		goto e
	}
	ac = o + 12
	x = aT
	H = A
	aU = bD
	goto H
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(bB)))
	A = dg
	goto aJ
I:
	aV = 0
	dm = m.G1
	if dm == 2 {
		goto aK
	}
	ad = ac
	bF = aV
aL:
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	bG = aV
aN:
	dA = m.G1
	if dA == 0 {
		goto aO
	}
	B = bF
	bI = aV
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
aR:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(bG == bJ) != 0 {
		goto aS
	}
	aW = B
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
aV:
	bK = aW
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = 1
	dR = m.G1
	if dR == bN {
		f = ac
		g = x
		h = H
		i = aU
		j = p
		l = r
		n = s
		k = bN
		goto a
	}
	bO = bM
	goto J
aK:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bE)))
	ds = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ad = dr
	bF = ds
	goto aL
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = B
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bM = 0
	goto f
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bG = dz
	goto aN
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = bH
	bI = base.B2i32(bH == 0)
	goto aP
aQ:
	if bI != 0 {
		goto g
	}
	if B&3 != 0 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if dC&31 == 5 {
		bK = B
		goto aW
	}
g:
	goto aR
aS:
	m.StepsLeft = b - 1
	dE = Fn7561(m, B, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aY
	}
	aW = dE
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW
	goto aV
aX:
	bM = bK
	goto f
K:
	bP = 0
	dT = base.B2i32(x == 2)
	if x == 2 {
		aC = dT
		I = x
		d = H
		t = bP
		E = p
		goto c
	}
	N = o + 8
	aX = bP
	goto L
M:
	ae = 0
	dV = m.G1
	if dV == 2 {
		goto aZ
	}
	O = N
	bQ = ae
	bR = ae
a0:
	d3 = m.G1
	if d3 == 2 {
		goto a1
	}
	P = ae
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	C = bQ
	bU = ae
	Q = bR
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
a6:
	ee = m.G1
	bV = 0
	if base.B2i32(ee == bV)|base.B2i32(P == bV) != 0 {
		goto a7
	}
	aZ = C
a8:
	eh = m.G1
	if eh == 0 {
		goto a9
	}
ba:
	af = aZ
bb:
	ei = m.G1
	if ei != 0 {
		goto bc
	}
	R = Q + 12
bd:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(P == 1) != 0 {
		goto be
	}
	ag = af
bf:
	em = m.G1
	if em == 0 {
		goto bg
	}
	ah = ag
bh:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(P == 2) != 0 {
		goto bi
	}
bj:
	eq = m.G1
	if eq == 0 {
		goto bk
	}
	a0 = ah
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
	a1 = a0
bn:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(P == 3) != 0 {
		goto bo
	}
bp:
	eu = m.G1
	if eu == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eE = m.G1
	if eE == 1 {
		f = N
		g = x
		h = H
		i = aX
		j = p
		l = r
		n = s
		k = 2
		goto a
	}
	a3 = bY
	goto N
aZ:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	O = d0
	bQ = d1
	bR = d2
	goto a0
b:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ak
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = Q
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	bY = 0
	goto h
a1:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	P = d9
	goto a2
a3:
	eb = m.G0
	bS = eb - 16
	m.G0 = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	C = bT
	bU = base.B2i32(bT == 0)
	Q = bS
	goto a4
a5:
	if bU != 0 {
		goto i
	}
	if C&3 != 0 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if ed&31 == 5 {
		af = C
		goto bb
	}
i:
	goto a6
a7:
	m.StepsLeft = b - 1
	ef = Fn7561(m, C, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ai = O
		aj = C
		ak = 0
		goto b
	}
	aZ = ef
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	goto ba
bc:
	R = O
	goto bd
be:
	m.StepsLeft = b - 1
	ek = Fn9516(m, af, R)
	a = m.M
	b = m.StepsLeft
	bW = 1
	el = m.G1
	if el == bW {
		ai = R
		aj = af
		ak = bW
		goto b
	}
	ag = ek
	goto bf
bg:
	if ag != 0 {
		a0 = ag
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if en != 0 {
		a1 = bX
		goto bn
	}
	ah = bX
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ai = R
		aj = ah
		ak = 2
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.G0 = Q + 16
	bY = a0
	goto h
bo:
	m.StepsLeft = b - 1
	Fn4979(m, a1, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		ai = R
		aj = a1
		ak = 3
		goto b
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5020(m, v, 16874817)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = S
		g = T
		h = U
		i = V
		j = W
		l = r
		n = s
		k = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eK = m.G1
	if eK == 2 {
		goto br
	}
	ap = 16840189
bs:
	eR = m.G1
	if eR == 2 {
		goto bt
	}
	a5 = 0
bu:
	eY = m.G1
	bZ = 0
	if base.B2i32(eY == bZ)|base.B2i32(a5 == bZ) != 0 {
		goto bv
	}
	aq = ap
bw:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bx
	}
	b1 = aq
by:
	e4 = m.G1
	if e4 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ff = m.G1
	if ff == 1 {
		f = a4
		g = al
		h = am
		i = an
		j = ao
		l = r
		n = s
		k = 4
		goto a
	}
	ar = b5
	goto T
br:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	ap = eQ
	goto bs
k:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = b3
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + b4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = b2
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + b4
	b5 = 0
	goto j
bt:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	a5 = eX
	goto bu
bv:
	m.StepsLeft = b - 1
	eZ = Fn9438(m, ap)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		b2 = ap
		b3 = 0
		goto k
	}
	aq = eZ
	goto bw
bx:
	m.StepsLeft = b - 1
	e2 = Fn10504(m, aq)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	e3 = m.G1
	if e3 == b0 {
		b2 = aq
		b3 = b0
		goto k
	}
	b1 = e2
	goto by
bz:
	b5 = b1
	goto j
U:
	m.StepsLeft = b - 1
	Fn4979(m, ar, 16874705, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = ar
		g = al
		h = am
		i = an
		j = ao
		l = r
		n = s
		k = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	av = o + 12
	goto Z
aa:
	a7 = 0
	fl = m.G1
	if fl == 2 {
		goto bA
	}
	aw = av
	b8 = a7
bB:
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	b9 = a7
bD:
	fz = m.G1
	if fz == 0 {
		goto bE
	}
	D = b8
	cb = a7
bF:
	fA = m.G1
	if fA == 0 {
		goto bG
	}
bH:
	fC = m.G1
	cc = 0
	if base.B2i32(fC == cc)|base.B2i32(b9 == cc) != 0 {
		goto bI
	}
	a8 = D
bJ:
	fF = m.G1
	if fF == 0 {
		goto bK
	}
bL:
	cd = a8
bM:
	fG = m.G1
	if fG == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fQ = m.G1
	if fQ == 1 {
		f = av
		g = as
		h = at
		i = a6
		j = au
		l = r
		n = s
		k = 6
		goto a
	}
	a9 = cf
	goto ab
bA:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(b7)))
	fr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aw = fq
	b8 = fr
	goto bB
bO:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aw
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = D
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	cf = 0
	goto l
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	b9 = fy
	goto bD
bE:
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ca
	cb = base.B2i32(ca == 0)
	goto bF
bG:
	if cb != 0 {
		goto m
	}
	if D&3 != 0 {
		goto m
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if fB&31 == 5 {
		cd = D
		goto bM
	}
m:
	goto bH
bI:
	m.StepsLeft = b - 1
	fD = Fn7561(m, D, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bO
	}
	a8 = fD
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a8
	goto bL
bN:
	cf = cd
	goto l
ac:
	aC = a9
	I = as
	d = at
	t = 0
	E = au
	goto c
ad:
	cg = 2
	fT = m.G1
	if fT == cg {
		goto bP
	}
	aB = X
	bb = 1
	bc = cg
bQ:
	f1 = m.G1
	if f1 == 2 {
		goto bR
	}
	bd = 0
bS:
	f8 = m.G1
	ch = 0
	if base.B2i32(f8 == ch)|base.B2i32(bd == ch) != 0 {
		goto bT
	}
	be = aB
bU:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bd == 1) != 0 {
		goto bV
	}
bW:
	gd = m.G1
	if gd == 0 {
		goto bX
	}
bY:
	gn = m.G1
	if gn == 1 {
		f = X
		g = ax
		h = ay
		i = az
		j = aA
		l = r
		n = s
		k = 7
		goto a
	}
	goto ae
bP:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ba)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	aB = fY
	bb = fZ
	bc = f0
	goto bQ
n:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ck
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cj
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	goto bY
bR:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bd = f7
	goto bS
bT:
	m.StepsLeft = b - 1
	f9 = Fn10738(m, aB, bb, bc)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		cj = aB
		ck = 0
		goto n
	}
	be = f9
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5150(m, be)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gc = m.G1
	if gc == ci {
		cj = be
		ck = ci
		goto n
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
ag:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aD = gr
	goto ah
ai:
	if aD != 0 {
		bn = aD
		aJ = I
		aK = E
		aO = r
		aP = s
		goto av
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	cL = base.I64_extend_i32_s(cl)
	F = cl
	G = cL + 20
	z = cL
	goto aj
ak:
	bg = 0
	gv = m.G1
	if gv == 2 {
		goto bZ
	}
	bq = G
	cm = bg
	cn = bg
b0:
	gC = m.G1
	if gC == 2 {
		goto b1
	}
	bi = bg
b2:
	gJ = m.G1
	if gJ == 0 {
		goto b3
	}
	Y = cm
	aE = cn
b4:
	gL = m.G1
	if Y != 0 {
		goto b5
	}
	co = 1
b6:
	if co != 0 {
		goto b7
	}
	cr = Y
b8:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(bi == 1) != 0 {
		goto b9
	}
	ct = aE
ca:
	cu = ct
cb:
	gT = m.G1
	if gT == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g3 = m.G1
	if g3 == 1 {
		f = F
		g = I
		h = d
		i = t
		j = E
		l = G
		n = z
		k = 8
		goto a
	}
	y = cx
	goto al
bZ:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 16
	gz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gz)))
	h8 = *(*int64)(unsafe.Add(a, uint32(bh)))
	gA = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bq = h8
	cm = gB
	cn = gA
	goto b0
p:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = cw
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = bq
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = aE
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	cx = 0
	goto o
b1:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bi = gI
	goto b2
b3:
	gK = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = gK
	aE = 0
	goto b4
b5:
	co = gL
	goto b6
b7:
	gM = m.G1
	cp = 0
	if base.B2i32(gM == cp)|base.B2i32(bi == cp) != 0 {
		goto cd
	}
	bj = Y
ce:
	gP = m.G1
	if bj != 0 {
		goto cf
	}
	cq = 1
cg:
	if cq == 0 {
		cu = aE
		goto cb
	}
	cr = bj
	goto b8
cd:
	m.StepsLeft = b - 1
	gN = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cv = Y
		cw = 0
		goto p
	}
	bj = gN
	goto ce
cf:
	cq = gP
	goto cg
b9:
	m.StepsLeft = b - 1
	gR = Fn2194(m, bq)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gS = m.G1
	if gS == cs {
		cv = cr
		cw = cs
		goto p
	}
	ct = gR
	goto ca
cc:
	cx = cu
	goto o
am:
	if y == 0 {
		cH = F
		cI = y
		cJ = E
		br = G
		cN = z
		goto aB
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cz = cy + 16
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	if g5&32 != 0 {
		goto ch
	}
	bl = cz
ci:
	if F != 0 {
		goto cj
	}
ck:
	bm = F + y
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 0
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(bm))) = cM
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = g7 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = g8
	aG = bl
	goto an
ch:
	g6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	bl = g6
	goto ci
cj:
	base.MemoryCopy(m, y, bl, F)
	goto ck
ao:
	m.StepsLeft = b - 1
	ha = Fn2267(m, aF, t, y, z, z, 3)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = aF
		g = y
		h = d
		i = t
		j = aG
		l = G
		n = z
		k = 9
		goto a
	}
	aH = ha
	goto ap
aq:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hd - 1
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = he
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2061(m, aI, aH)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		f = aH
		g = aI
		h = d
		i = t
		j = aG
		l = G
		n = z
		k = 10
		goto a
	}
	goto at
au:
	m.G0 = o + 16
	m.StepsLeft = b
	return v
aw:
	hj = m.G1
	if hj == 2 {
		goto cl
	}
	aL = 16839512
cm:
	hq = m.G1
	if hq == 2 {
		goto cn
	}
	bo = 0
co:
	hx = m.G1
	cA = 0
	if base.B2i32(hx == cA)|base.B2i32(bo == cA) != 0 {
		goto cp
	}
	aM = aL
cq:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(bo == 1) != 0 {
		goto cr
	}
	cC = aM
cs:
	hD = m.G1
	if hD == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hO = m.G1
	if hO == 1 {
		f = bn
		g = aJ
		h = d
		i = t
		j = aK
		l = aO
		n = aP
		k = 11
		goto a
	}
	aN = cG
	goto ax
cl:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aL = hp
	goto cm
r:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = cE
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	cF = 4
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + cF
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cD
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + cF
	cG = 0
	goto q
cn:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	bo = hw
	goto co
cp:
	m.StepsLeft = b - 1
	hy = Fn9438(m, aL)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		cD = aL
		cE = 0
		goto r
	}
	aM = hy
	goto cq
cr:
	m.StepsLeft = b - 1
	hB = Fn10504(m, aM)
	a = m.M
	b = m.StepsLeft
	cB = 1
	hC = m.G1
	if hC == cB {
		cD = aM
		cE = cB
		goto r
	}
	cC = hB
	goto cs
ct:
	cG = cC
	goto q
ay:
	m.StepsLeft = b - 1
	Fn4979(m, aN, 16903357, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		f = aN
		g = aJ
		h = d
		i = t
		j = aK
		l = aO
		n = aP
		k = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(o))) = br
	hT = *(*int32)(unsafe.Add(a, _consts[12]))
	bp = hT
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4979(m, bp, 16842077, o)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		f = bp
		g = cI
		h = d
		i = t
		j = cJ
		l = br
		n = cN
		k = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2673(m, b, 66, g)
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
	bT = Fn2403(m, bQ, y+8, bR, bS)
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
	bN = Fn2402(m, e, e)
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
	ce = Fn2403(m, cb, z+8, cc, cd)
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
	de = Fn2202(m, b)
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
	Fn2673(m, b, 66, g)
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
	cw = Fn2346(m, b, g)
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
	ai = base.B2i32(aR != 1373)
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
	cG = *(*int32)(unsafe.Add(a, _consts[13]))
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
	if D == 1374 {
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
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, cD, cE, cF, cG, cH, h, cI, cJ, cK, cL, cM, cN, cO, cP, c int32
	var G, aZ, a0, a1, a2, a3, ag, cQ, cR, cS, cT, cU, cV, cW, a4, cX int32
	var cY, a5, cZ, ah, e, c0, a6, ai, z, c1, a7, c2, aj, c3, f, A int32
	var ak, a8, a9, ba, bb, al, bc, p, bd, H, am, j, an, ao, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, I, ap, aq, bq, q, br int32
	var J, ar, k, as, at, bs, bt, bu, bv, c4, K, bw, bx, by, au, L int32
	var N, av, c5, r, s, bz, bA, O, aw, bB, ax, t, ay, c6, u, P int32
	var bC, bD, B, c7, c8, c9, Q, bE, bF, bG, bH, da, R, o, az, aA int32
	var aB, bI, db, bJ, dc, bK, v, bL, S, aC, l, aD, bM, aE, bN, aF int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, dd, T, bX, w, C, aG, de int32
	var d, df, dg, dh, bY, aH, di, aI, dj, dk, bZ, b0, b1, U, dl, aJ int32
	var V, aK, dm, b2, aL, dn, do, dp, dq, dr, W, ds, dt, du, g, aM int32
	var aN, dv, dw, dx, dy, dz, dA, dB, aO, dC, b3, dD, dE, X, dF, dG int32
	var dH, dI, dJ, b4, dK, b5, aP, dL, b6, dM, dN, b7, b8, D, dO, b9 int32
	var dP, ca, cb, cc, dQ, dR, dS, dT, dU, dV, Y, dW, dX, dY, cd, dZ int32
	var Z, d0, ce, cf, cg, d1, aa, aQ, d2, d3, E, d4, d5, d6, ch, ci int32
	var ab, d7, cj, ck, x, aR, ac, aS, cl, aT, d8, y, ad, cm, cn, F int32
	var d9, ea, eb, ae, co, cp, ec, ed, ee, ef, eg, aU, cq, aV, cr, aW int32
	var cs, ct, cu, aX, eh, ei, ej, ek, el, em, i, en, eo, ep int32
	var eq, af, cv, cw, cx, cy, cz, cA, er, aY, cB, cC int64
	n = 0
	cD = m.G1
	if cD == 2 {
		goto m
	}
	c = l0
	G = l1
	af = l2
	aZ = n
	a0 = n
	a1 = n
	a2 = n
	a3 = n
	ag = n
n:
	cQ = m.G1
	if cQ == 2 {
		goto o
	}
	a4 = n
p:
	cX = m.G1
	if cX == 0 {
		goto q
	}
	ah = a1
	e = a2
r:
	c0 = m.G1
	if c0 == 0 {
		goto s
	}
	ai = aZ
	z = ah
t:
	c1 = m.G1
	if c1 == 0 {
		goto u
	}
	au = ai
	L = a0
	N = z
	av = a3
v:
	c5 = m.G1
	if c5 == 0 {
		goto w
	}
	T = au
	bX = L
	w = N
	C = av
	aG = ag
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	V = T
	aK = bX
z:
	dm = m.G1
	b2 = 0
	if base.B2i32(dm == b2)|base.B2i32(a4 == b2) != 0 {
		goto A
	}
	Z = aK
B:
	d0 = m.G1
	if Z != 0 {
		goto C
	}
	ce = 1
D:
	if ce == 0 {
		E = Z
		goto E
	}
	cf = V
	cg = Z
F:
	d1 = m.G1
	if d1 == 0 {
		goto G
	}
	aa = cf
	aQ = cg
f:
	d2 = m.G1
	if d2 == 0 {
		goto H
	}
I:
	E = aQ
E:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	ci = aG
K:
	ab = ci
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
b:
	ec = m.G1
	if ec == 0 {
		goto N
	}
g:
	ef = m.G1
	if ef == 0 {
		goto O
	}
h:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 40
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	eq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cI
	G = cP
	af = eq
	aZ = cJ
	a0 = cK
	a1 = cL
	a2 = cM
	a3 = cN
	ag = cO
	goto n
Q:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aG
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 40
	m.StepsLeft = b
	return 0
o:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a4 = cW
	goto p
q:
	cY = m.G0
	a5 = cY - 32
	m.G0 = a5
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = base.B2i32(cZ == G)
	e = a5
	goto r
s:
	if ah != 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = base.B2i32(a6 == 0)
	z = a6
	goto t
u:
	if ai != 0 {
		goto g
	}
	a7 = c + 20
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if c2&1 == 0 {
		goto R
	}
	bx = z
S:
	by = *(*int32)(unsafe.Add(a, uint32(a7)))
	au = by
	L = base.B2i32(by == 0)
	N = bx
	av = a7
	goto v
R:
	aj = 0
	c3 = m.G0
	f = c3 - 176
	m.G0 = f
	base.MemoryFill(m, f, aj, int32(160))
	if z != 0 {
		goto T
	}
	bp = aj
U:
	I = bp
	ap = 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+ap<<2)))
	if aq == 0 {
		K = I
		goto i
	}
	if I == 0 {
		goto W
	}
	bq = aq
	q = I
	br = f + 160
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int64)(unsafe.Add(a, uint32(q)))
	ar = br
	as = bq
	J = ar
	k = as
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int64)(unsafe.Add(a, uint32(k)))
	if cx <= cy {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bt != 0 {
		ar = k
		as = bt
		J = ar
		k = as
		goto Y
	}
	bu = q
	bv = k
aa:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	K = c4
i:
	bw = ap + 1
	if bw != 40 {
		I = K
		ap = bw
		goto V
	}
	m.G0 = f + 176
	bx = K
	goto S
T:
	A = z
	ak = aj
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a9
	if ak == a9 {
		goto ac
	}
	ba = A
	bb = ak
	al = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = ba
	p = bb
	bd = f + 160
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int64)(unsafe.Add(a, uint32(p)))
	am = bd
	an = bc
	H = am
	j = an
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int64)(unsafe.Add(a, uint32(j)))
	if cv <= cw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bf != 0 {
		am = j
		an = bf
		H = am
		j = an
		goto af
	}
	bg = p
	bh = j
ah:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	bi = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(f+al<<2))) = 0
	bj = al + 1
	bk = f + bj<<2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		ba = bi
		bb = bl
		al = bj
		goto ad
	}
	bm = bi
	bn = bk
ai:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 != 0 {
		A = a8
		ak = bo
		goto ab
	}
	bp = bo
	goto U
ac:
	bm = A
	bn = f
	goto ai
ag:
	if cv < cw {
		goto aj
	}
	ao = H
ak:
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if be != 0 {
		bc = j
		p = be
		bd = ao
		goto ae
	}
	bg = j
	bh = ao
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = p
	ao = p
	goto ak
W:
	K = aq
	goto i
Z:
	if cx < cy {
		goto al
	}
	at = J
am:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bs != 0 {
		bq = k
		q = bs
		br = at
		goto X
	}
	bu = k
	bv = at
	goto aa
al:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = q
	at = q
	goto am
w:
	if L == 0 {
		goto an
	}
	bT = L
	bU = N
	bV = av
	bW = ag
ao:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	T = dd
	bX = bT
	w = bU
	C = bV
	aG = bW
	goto x
an:
	r = au
	s = N
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bz == 0 {
		goto aq
	}
	bF = 8
	bG = r + bF
	bH = e + bF
	da = m.G0
	R = da - 16
	m.G0 = R
	az = bz
	aB = e + 12
	o = az
	aA = aB
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bI != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = o
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bJ != 0 {
		az = bJ
		aB = o + 8
		o = az
		aA = aB
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = o
	m.G0 = R + 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = e + 16
	v = dc
	bL = s
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int64)(unsafe.Add(a, uint32(v)))
	aC = bK
	aD = bL
	S = aC
	l = aD
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l)))
	if cz <= cA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aF != 0 {
		aC = l
		aD = aF
		S = aC
		l = aD
		goto av
	}
	bO = l
	bP = aF
	bQ = v
ax:
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bS != 0 {
		r = bS
		s = bR
		goto ap
	}
	bT = bP
	bU = bR
	bV = bG
	bW = bH
	goto ao
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	if bA == 0 {
		goto ay
	}
	aw = 1
	ax = s
	ay = bA
	O = aw
	bB = ax
	t = ay
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bB
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c6
	u = e + 16
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		goto aA
	}
	if 2 <= O {
		goto aB
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	Q = P
c:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Q
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bE != 0 {
		aw = O + 1
		ax = t
		ay = bE
		O = aw
		bB = ax
		t = ay
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	goto b
aA:
	Q = 0
	goto c
aB:
	bC = O - 1
	m.StepsLeft = b - 1
	bD = Fn2767(m, u, bC)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = bD
		c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
		*(*int32)(unsafe.Add(a, uint32(u))) = c7
		m.StepsLeft = b - 1
		c8 = Fn2767(m, u, bC)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = c8
		Q = B
		goto c
	}
	Q = bD
	goto c
as:
	m.StepsLeft = b - 1
	Fn2768(m, bI, aA, R+12)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = o
	goto at
aw:
	bM = base.B2i32(cA <= cz)
	if bM == 0 {
		goto aC
	}
	aE = S
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bN != 0 {
		bK = aE
		v = bN
		bL = l
		goto au
	}
	bO = aE
	bP = bM
	bQ = l
	goto ax
aC:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = v
	aE = v
	goto aD
y:
	if T == 0 {
		goto aE
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U + 16
	dl = T - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	if U == 0 {
		goto b
	}
	ab = U
	goto L
d:
	V = d
	aK = aJ
	goto z
aE:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+332)))
	if uint32(df) <= 1015 {
		goto aF
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if aH != 0 {
		goto aG
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if aI != 0 {
		goto aH
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+352))
	bZ = dk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = bZ
	aJ = bZ
	goto d
aI:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	b1 = base.B2i32(b0 == 0)
	if b0 == 0 {
		aJ = b1
		goto d
	}
	cf = d
	cg = b1
	goto F
aF:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if dg != 0 {
		goto aI
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+348))
	bY = dh + 1
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = bY
	aJ = bY
	goto d
aG:
	di = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = di
	aa = d
	aQ = aH
	goto f
aH:
	dj = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = dj
	aa = d
	aQ = aI
	goto f
A:
	aL = 0
	dn = m.G1
	if dn == 2 {
		goto aJ
	}
	g = V
	aY = 1016
	aM = aL
	aN = aL
aK:
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	aO = aL
aM:
	dC = m.G1
	b3 = 0
	if base.B2i32(dC == b3)|base.B2i32(aO == b3) != 0 {
		goto aN
	}
	X = aM
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
	aP = aN
aQ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aO == 1) != 0 {
		goto aR
	}
aS:
	dN = m.G1
	if dN == 0 {
		goto aT
	}
a:
	dP = m.G1
	if dP == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dZ = m.G1
	if dZ == 1 {
		goto Q
	}
	Z = cd
	goto B
aJ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(W)))
	dt = *(*int32)(unsafe.Add(a, uint32(W)+12))
	du = *(*int32)(unsafe.Add(a, uint32(W)+16))
	er = *(*int64)(unsafe.Add(a, uint32(W)+4))
	g = ds
	aY = er
	aM = dt
	aN = du
	goto aK
k:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = cc
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cb
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	cd = 0
	goto j
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aO = dB
	goto aM
aN:
	m.StepsLeft = b - 1
	dD = Fn2194(m, aY)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ca = aM
		cb = aN
		cc = 0
		goto k
	}
	X = dD
	goto aO
aP:
	if X != 0 {
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if dG != 0 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if dH != 0 {
		goto a
	}
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < dJ {
		goto aV
	}
aW:
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(b4)
	dK = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = dK + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+288))
	if b5 == b4 {
		goto a
	}
	aP = b5
	goto aQ
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto aW
aR:
	m.StepsLeft = b - 1
	Fn2254(m, aP, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dM = m.G1
	if dM == b6 {
		ca = X
		cb = aP
		cc = b6
		goto k
	}
	goto aS
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = 7
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+164))
	if b8 == 0 {
		goto a
	}
	D = b8
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 7
	dO = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = dO + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if b9 != 0 {
		D = b9
		goto aX
	}
	goto a
aU:
	cd = X
	goto j
C:
	ce = d0
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto b
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)+344))
	*(*int32)(unsafe.Add(a, uint32(aa)+344)) = d3 + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E + 24
	d5 = 62
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	ch = E + 8
	*(*int32)(unsafe.Add(a, uint32(C))) = ch
	ci = ch
	goto K
M:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cj
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = cB
	ck = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cB
	if ck == cj {
		goto aY
	}
	aR = ck
	aS = 1
	aT = w
	x = aR
	ac = aS
	cl = aT
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cl
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d8
	y = e + 16
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if ad == 0 {
		goto a0
	}
	if 2 <= ac {
		goto a1
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = eb
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	ae = ad
e:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ae
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if co != 0 {
		aR = co
		aS = ac + 1
		aT = x
		x = aR
		ac = aS
		cl = aT
		goto aZ
	}
	cp = x
a2:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cp
	goto b
aY:
	cp = w
	goto a2
a0:
	ae = 0
	goto e
a1:
	cm = ac - 1
	m.StepsLeft = b - 1
	cn = Fn2767(m, y, cm)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = cn
		d9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
		*(*int32)(unsafe.Add(a, uint32(y))) = d9
		m.StepsLeft = b - 1
		ea = Fn2767(m, y, cm)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = ea
		ae = F
		goto e
	}
	ae = cn
	goto e
N:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	ee = ed | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(ee)
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	goto h
P:
	aU = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cq == aU {
		aX = aU
		goto l
	}
	aV = cq
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cr != 0 {
		goto a4
	}
a5:
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if cu != 0 {
		aV = cu
		goto a3
	}
	aX = aU
l:
	m.G0 = e + 32
	m.StepsLeft = b
	return aX
a4:
	aW = cr
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int64)(unsafe.Add(a, uint32(aW)))
	if cC < af {
		goto a7
	}
	if cC <= af {
		goto a8
	}
	cs = 12
a9:
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aW)))
	if ct != 0 {
		aW = ct
		goto a6
	}
	goto a5
a7:
	cs = 8
	goto a9
a8:
	aX = 1
	goto l
}
func Fn2711(m *base.Module, l0 int32) int32 {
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
	bD = Fn2439(m, c)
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
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 80619
	*(*int32)(unsafe.Add(a, uint32(h))) = 16839092
	J = 11
	goto G
H:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 16914121, h)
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
	Fn2247(m, j)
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
	cs = Fn2739(m, c, O)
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
	cB = Fn2739(m, c, Q)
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
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bd, be, bf, bg, bh, t, bi, bj, bk, bl, bm, bn, bo, D, ak int32
	var z, au, av, al, am, bp, bq, br, bs, bt, bu, bv, h, bw, bx, aw int32
	var by, ax, bz, an, c, N, bA, O, bB, ay, bC, bD, P, bE, az, bF int32
	var bG, aA, aB, ao, aC, e, aD, bH, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var ap, d, E, Q, bI, aM, aq, bJ, aN, bK, R, S, bL, aO, bM, bN int32
	var aP, ar, bO, aQ, T, i, bP, U, V, bQ, bR, bS, F, bT, as, aR int32
	var aS, aT, bU, bV, aU, bW, bX, W, G, X, bY, bZ, b0, g, b1, b2 int32
	var A, Y, b3, b4, f, b5, b6, j, b7, b8, H, k, b9, aV, ca, aW int32
	var aX, aY, aZ, a0, u, a1, v, cb, cc, cd, Z, ce, aa, I, cf, cg int32
	var ch, at, ab, ci, cj, ck, a2, B, a3, cl, w, cm, cn, a4, a5, J int32
	var a6, co, ac, ad, cp, cq, cr, ae, af, ag, ah, cs, ct, cu, a7, ai int32
	var x, aj, cv, cw, a8, cx, a9, K, cy, l, n, o, p, q, r, s int32
	var cz, cA, cB, cC, cD, cE, y, cF, cG, cH int32
	var ba, cI, cJ, bb, cK, L, cL, bc, cM int64
	C = 0
	bd = m.G1
	if bd == 2 {
		goto e
	}
	D = l0
	ak = l1
	z = l2
	au = C
	av = C
	al = C
	am = C
f:
	bp = m.G1
	if bp == 2 {
		goto g
	}
	h = C
h:
	bw = m.G1
	if bw == 0 {
		goto i
	}
	an = ak
	c = au
	N = av
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	O = an
l:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(h == ay) != 0 {
		goto m
	}
n:
	bD = m.G1
	if bD == 0 {
		K = O
		goto b
	}
	P = O
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	ao = D
	aC = z
	e = N
	aD = am
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	aI = ao
	aJ = P
	aK = aC
s:
	aL = aI
	ap = aJ
	d = aK
	E = al
	Q = aD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto u
	}
	aq = aL
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	R = aq
	S = ap
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	bN = m.G1
	if bN == 0 {
		K = S
		goto b
	}
	aP = R
	ar = S
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	T = aP
	i = Q
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	U = T
	V = ar
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	F = V
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	aR = U
I:
	aS = aR
	aT = F
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	W = aS
	G = aT
	X = E
L:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	g = W
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	aY = g
	aZ = G
	a0 = X
P:
	u = aY
	a1 = aZ
	v = a0
Q:
	cb = m.G1
	if cb == 0 {
		goto R
	}
	Z = a1
S:
	ce = m.G1
	if ce == 0 {
		goto T
	}
	aa = Z
	I = d
U:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	ch = m.G1
	if ch == 0 {
		B = aa
		a3 = I
		goto X
	}
	at = aa
	ab = I
Y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	a2 = at
aa:
	B = a2
	a3 = ab
X:
	cl = m.G1
	if cl == 0 {
		goto ab
	}
	ac = u
	ad = a3
ac:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
ae:
	cr = m.G1
	if cr == 0 {
		ai = ac
		x = B
		aj = v
		goto c
	}
	ae = ac
	af = B
	ag = ad
	ah = v
d:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	a7 = af
ag:
	ai = ae
	x = a7
	aj = ah
c:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
ai:
	a8 = x
aj:
	cx = m.G1
	if cx != 0 {
		goto ak
	}
	a9 = 0
al:
	K = a9
b:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = bi
	ak = bo
	z = bj
	au = bk
	av = bl
	al = bm
	am = bn
	goto f
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = s
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	m.StepsLeft = b
	return 0
g:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	h = bv
	goto h
i:
	bx = m.G0
	aw = bx + -64
	m.G0 = aw
	by = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	ax = by + ak
	bz = *(*int32)(unsafe.Add(a, uint32(D)+60))
	an = ax
	c = aw
	N = base.B2i32(uint32(ax) <= uint32(bz))
	goto j
k:
	if N != 0 {
		P = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81171
	*(*int32)(unsafe.Add(a, uint32(c))) = 16839092
	O = 11
	goto l
m:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 16914121, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		l = D
		n = O
		o = z
		p = N
		q = al
		r = am
		s = 0
		goto a
	}
	goto n
p:
	az = *(*int32)(unsafe.Add(a, uint32(D)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+40))
	ba = base.I64_extend_i32_u(bF - 4)
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	cI = base.I64_div_u_s(ba+base.I64_extend_i32_u(bG-aA)-1, ba)
	aB = base.I32_wrap_i64(cI)
	ao = base.B2i32(aB == 0)
	aC = aA
	e = az
	aD = aB
	goto q
r:
	if ao != 0 {
		a8 = P
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P-4)))
	aF = 16711935
	aG = base.I32_rotr(aE&aF, int32(8))
	aH = base.I32_rotr(aE, int32(24)) & aF
	aI = aG
	aJ = aH
	aK = aG | aH
	goto s
u:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM
	aq = base.B2i32(uint32(d) < 2)
	goto v
w:
	if aq == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 81186
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16839092
	R = c + 16
	S = 11
	goto x
an:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bK = base.B2i32(uint32(d) <= uint32(aN))
	if uint32(d) <= uint32(aN) {
		aP = bK
		ar = ap
		goto A
	}
	goto ao
y:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 16914121, R)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bM = m.G1
	if bM == aO {
		l = R
		n = S
		o = d
		p = e
		q = E
		r = Q
		s = aO
		goto a
	}
	goto z
B:
	aQ = Q - 1
	T = base.B2i32(aQ == 0)
	i = aQ
	goto C
D:
	if T != 0 {
		aS = T
		aT = ar
		goto J
	}
	U = c + 56
	V = c + 60
	goto E
F:
	m.StepsLeft = b - 1
	bR = Fn2633(m, e, d, U, V)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = U
		n = V
		o = d
		p = e
		q = E
		r = i
		s = 2
		goto a
	}
	F = bR
	goto G
H:
	if F != 0 {
		K = F
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if as != 0 {
		u = as
		a1 = F
		v = E
		goto Q
	}
	aR = as
	goto I
K:
	bV = *(*int32)(unsafe.Add(a, _consts[15]))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+228))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	W = bX
	G = aU
	X = bV
	goto L
M:
	m.StepsLeft = b - 1
	bZ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, d, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = W
		n = G
		o = d
		p = e
		q = X
		r = i
		s = 3
		goto a
	}
	g = bZ
	goto N
O:
	b2 = base.B2i32(g == 0)
	if g == 0 {
		ae = g
		af = G
		ag = d
		ah = b2
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(G)+228))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b3 != 0 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 48
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b5
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7 == 0 {
		f = j
		goto aq
	}
	cL = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cL + bc
	cM = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cM + bc
	b8 = base.B2i32(j == 0)
	if j == 0 {
		ae = b8
		af = j
		ag = d
		ah = A
		goto d
	}
	H = j
ar:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = base.B2i32(b9 == d)
	if aV == 0 {
		goto as
	}
	aX = H
at:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	aY = k
	aZ = aX
	a0 = aV
	goto P
ap:
	cJ = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cJ + bb
	cK = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = cK + bb
	H = Y
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = e
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	aW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aW
	aX = aW
	goto at
R:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	Z = base.B2i32(cd == 1)
	goto S
T:
	if Z != 0 {
		at = Z
		ab = d
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16948395
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 81206
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16839092
	aa = 11
	I = c + 32
	goto U
V:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 16914121, I)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		l = u
		n = aa
		o = I
		p = e
		q = v
		r = i
		s = 4
		goto a
	}
	goto W
Z:
	m.StepsLeft = b - 1
	cj = Fn2760(m, e, u, ab)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = u
		n = at
		o = ab
		p = e
		q = v
		r = i
		s = 5
		goto a
	}
	a2 = cj
	goto aa
ab:
	w = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cm = base.B2i32(w == 0)
	if w == 0 {
		ai = cm
		x = B
		aj = v
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	a4 = 0
	a5 = base.B2i32(cn&32 == a4)
	if a5 != a4 {
		ac = a5
		ad = w
		goto ac
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = a6
	co = *(*int32)(unsafe.Add(a, uint32(J)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = co - 1
	ai = J
	x = B
	aj = a6
	goto c
ad:
	m.StepsLeft = b - 1
	Fn2247(m, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = ac
		n = B
		o = ad
		p = e
		q = v
		r = i
		s = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn2760(m, e, 0, ag)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = ae
		n = af
		o = ag
		p = e
		q = ah
		r = i
		s = 7
		goto a
	}
	a7 = ct
	goto ag
ah:
	if x != 0 {
		K = x
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if i != 0 {
		aL = ai
		ap = x
		d = cw
		E = aj
		Q = i
		goto t
	}
	goto ai
ak:
	a9 = a8
	goto al
am:
	m.G0 = c - -64
	m.StepsLeft = b
	return K
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cc, cd, ce, cf, cg, i, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, g, f, R, w, a8, a9, ba, aE, aF, ad, bb, ae, ct int32
	var cu, cv, cw, cx, cy, cz, h, cA, cB, aG, bc, bd, cC, be, af, aH int32
	var bf, bg, bh, cD, aI, bi, bj, bk, bl, bm, cE, cF, ag, c, ah, ai int32
	var aj, S, e, cG, bn, bo, cH, cI, d, cJ, ak, cK, bp, aJ, aK, bq int32
	var br, bs, cL, bt, bu, bv, bw, aL, T, K, G, L, H, cM, cN, U int32
	var cO, bx, cP, cQ, cR, cS, al, cT, cU, am, cV, cW, cX, an, cY, by int32
	var bz, aM, aN, aO, aP, aQ, aR, cZ, c0, c1, x, y, V, A, ao, C int32
	var c2, c3, c4, ap, c5, c6, c7, aS, c8, c9, bA, da, W, I, D, db int32
	var dc, dd, N, de, aq, df, dg, dh, di, dj, X, dk, dl, dm, dn, do int32
	var B, Y, bB, aT, ar, dp, dq, dr, ds, dt, du, dv, aU, dw, dx, as int32
	var dy, bC, dz, bD, bE, aV, dA, bF, dB, dC, bG, E, dD, aW, dE, dF int32
	var aX, bH, bI, bJ, dG, bK, bL, aY, at, bM, dH, dI, dJ, bN, dK, au int32
	var av, bO, bP, dL, dM, bQ, dN, bR, dO, aZ, dP, dQ, Z, bS, bT, bU int32
	var bV, bW, bX, dR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, d0, d1, d2 int32
	var aw, d3, d4, d5, bY, a0, a1, a2, d6, d7, d8, ab, d9, ea, eb, ec int32
	var ed, O, ee, ef, eg, eh, ei, ej, F, J, ax, bZ, b0, b1, ek, el int32
	var em, en, eo, ep, eq, ay, er, az, es, et, eu, ev, b2, ew, ac, aA int32
	var aB, b3, ex, b4, ey, b5, b6, ez, eA, a3, eB, aC, eC, b7, eD, P int32
	var b8, b9, eE, eF, aD, eG, ca, eH, eI, eJ, a4, eK, cb, eL, a5, a6 int32
	var a7, eM, eN, eO, eP, eQ, eR, Q, eS, eT, eU, eV, eW, j, k, l int32
	var n, o, p, q, r, s, t, u, eX, eY, eZ, e0, e1, e2, v, e3 int32
	var e4, e5 int32
	var e6 int64
	z = 0
	cc = m.G1
	if cc == 2 {
		goto g
	}
	g = l0
	f = l1
	R = l2
	w = l3
	a8 = z
	a9 = z
	ba = z
	aE = z
	aF = z
	ad = z
	bb = z
	ae = z
h:
	ct = m.G1
	if ct == 2 {
		goto i
	}
	h = z
j:
	cA = m.G1
	if cA == 0 {
		goto k
	}
	ag = a8
	c = a9
	ah = ba
	ai = aE
	aj = aF
	S = ad
	e = bb
l:
	cG = m.G1
	bn = 0
	if base.B2i32(cG == bn)|base.B2i32(h == bn) != 0 {
		goto m
	}
	d = ah
n:
	cJ = m.G1
	if cJ != 0 {
		goto o
	}
	ak = base.B2i32(d == 0)
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	T = ak
	K = ai
	G = aj
	L = S
	H = ae
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	U = R
t:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	cS = m.G1
	if cS == 0 {
		goto b
	}
	al = U
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	am = T
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	an = K
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	bz = an
E:
	aM = al
	aN = am
	aO = bz
	aP = G
	aQ = L
	aR = H
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	c1 = m.G1
	if c1 == 0 {
		goto b
	}
	x = aM
	y = aN
	V = aO
	A = aP
	ao = aQ
	C = aR
I:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	c4 = m.G1
	if c4 != 0 {
		goto L
	}
	ap = c + 76
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
	aS = ap
O:
	c8 = m.G1
	if c8 == 0 {
		goto P
	}
	W = aS
	I = w
	D = ao
Q:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 7) != 0 {
		goto R
	}
	N = V
S:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 8) != 0 {
		goto T
	}
U:
	d1 = m.G1
	if d1 == 0 {
		goto V
	}
	aw = W
W:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 9) != 0 {
		goto X
	}
Y:
	d5 = m.G1
	if d5 == 0 {
		goto Z
	}
	a1 = aw
	a2 = e
aa:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 10) != 0 {
		goto ab
	}
ac:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 11) != 0 {
		goto ad
	}
b:
	eW = m.G1
	if eW == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
g:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 48
	cg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	co = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = ch
	f = cs
	R = ci
	w = cj
	a8 = ck
	a9 = cl
	ba = cm
	aE = cn
	aF = co
	ad = cp
	bb = cq
	ae = cr
	goto h
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = u
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = t
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 48
	m.StepsLeft = b
	return
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	h = cz
	goto j
k:
	cB = m.G0
	aG = cB - 80
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = 0
	bc = f + 52
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if cC&1 != 0 {
		goto ag
	}
	bj = aE
	bk = aF
	bl = ad
	bm = bc
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(bm)))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = cE
	c = aG
	ah = cF
	ai = bj
	aj = bk
	S = bl
	e = bd
	goto l
ag:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	if af == 0 {
		goto ai
	}
	aH = be + 12
	bf = -1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf + 1
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	cD = base.B2i32(af != bh)
	if af != bh {
		aH = aH + 16
		bf = bg
		goto aj
	}
	aI = bg
	bi = cD
ak:
	bj = af
	bk = aI
	bl = bi
	bm = be + aI<<4
	goto ah
ai:
	aI = -32768
	bi = ad
	goto ak
m:
	bo = 0
	m.StepsLeft = b - 1
	cH = Fn2405(m, g, bo, ah, ag)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = f
		k = R
		l = w
		n = ag
		o = ah
		p = ai
		q = aj
		r = S
		s = e
		t = ae
		u = bo
		goto a
	}
	d = cH
	goto n
o:
	ak = ag
	goto p
q:
	if ak != 0 {
		aM = R
		aN = ak
		aO = ai
		aP = aj
		aQ = S
		aR = ae
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aJ == 0 {
		goto al
	}
	aK = bp + 12
	bq = -1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = bq + 1
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	cL = base.B2i32(aJ != bs)
	if aJ != bs {
		aK = aK + 16
		bq = br
		goto am
	}
	bt = br
	bu = cL
an:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if bv == 2 {
		goto ao
	}
	bw = 0
ap:
	if bv == 1 {
		goto aq
	}
	aL = bw
ar:
	T = aL
	K = base.B2i32(aL == 0)
	G = bt
	L = bu
	H = bp
	goto r
al:
	bt = -32768
	bu = S
	goto an
ao:
	bw = 16783944
	goto ap
aq:
	aL = 16881836
	goto ar
s:
	if K != 0 {
		al = R
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16864217
	U = c - -64
	goto t
u:
	m.StepsLeft = b - 1
	Fn2254(m, g, 16982728, U)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cP = m.G1
	if cP == bx {
		j = f
		k = U
		l = w
		n = T
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = bx
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn2774(m, e, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = f
		k = U
		l = w
		n = T
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = 2
		goto a
	}
	goto x
z:
	cU = *(*int32)(unsafe.Add(a, uint32(H+G<<4)))
	am = cU
	goto A
B:
	m.StepsLeft = b - 1
	cW = Fn3192(m, g, d)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = f
		k = al
		l = w
		n = am
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = 3
		goto a
	}
	an = cW
	goto C
D:
	by = base.B2i32(an == 0)
	if an == 0 {
		x = al
		y = am
		V = by
		A = G
		ao = L
		C = H
		goto I
	}
	bz = by
	goto E
G:
	m.StepsLeft = b - 1
	Fn2774(m, e, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		j = f
		k = aM
		l = w
		n = aN
		o = d
		p = aO
		q = aP
		r = aQ
		s = e
		t = aR
		u = 4
		goto a
	}
	goto H
J:
	m.StepsLeft = b - 1
	Fn2774(m, e, f)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = f
		k = x
		l = w
		n = y
		o = d
		p = V
		q = A
		r = ao
		s = e
		t = C
		u = 5
		goto a
	}
	goto K
L:
	ap = f
	goto M
N:
	m.StepsLeft = b - 1
	c6 = Fn3200(m, g, d, x, ap)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = ap
		k = x
		l = w
		n = y
		o = d
		p = V
		q = A
		r = ao
		s = e
		t = C
		u = 6
		goto a
	}
	aS = c6
	goto O
P:
	if aS != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+204))
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	W = da
	I = c9 - bA
	D = bA
	goto Q
R:
	m.StepsLeft = b - 1
	dc = Fn3195(m, W, D, I)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		j = W
		k = x
		l = I
		n = y
		o = d
		p = V
		q = A
		r = D
		s = e
		t = C
		u = 7
		goto a
	}
	N = dc
	goto S
T:
	aq = 0
	df = m.G1
	if df == 2 {
		goto as
	}
	B = g
	Y = d
	bB = aq
	aT = aq
	ar = aq
at:
	dp = m.G1
	if dp == 2 {
		goto au
	}
	aU = aq
av:
	dw = m.G1
	if dw == 0 {
		goto aw
	}
	as = bB
ax:
	dy = m.G1
	if dy == 0 {
		goto ay
	}
	aV = as
az:
	dA = m.G1
	bF = 0
	if base.B2i32(dA == bF)|base.B2i32(aU == bF) != 0 {
		goto aA
	}
	bG = aV
aB:
	E = bG
aC:
	dD = m.G1
	if dD == 0 {
		goto aD
	}
	aY = B
	at = aT
	bM = ar
aE:
	dH = m.G1
	dI = m.G1
	if dI != 0 {
		goto aF
	}
	if aY != 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+108))
	dK = *(*int32)(unsafe.Add(a, uint32(E)+112))
	au = bN
	av = dJ
	bO = base.B2i32(bN < dK)
aG:
	if bO != 0 {
		goto aH
	}
	bP = 1
aI:
	if bP != 0 {
		goto aJ
	}
	aZ = au
aK:
	dP = m.G1
	if dP == 0 {
		goto aL
	}
c:
	d0 = m.G1
	if d0 == 1 {
		j = W
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = e
		t = C
		u = 8
		goto a
	}
	goto U
as:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	dl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(X)+16))
	do = *(*int32)(unsafe.Add(a, uint32(X)+4))
	B = dk
	Y = do
	bB = dl
	aT = dm
	ar = dn
	goto at
f:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bX
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bW
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	goto c
au:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aU = dv
	goto av
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	as = dx
	goto ax
ay:
	if as != 0 {
		E = as
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if bC == 0 {
		goto aM
	}
	bE = bC
aN:
	aV = bE
	goto az
aM:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(B)+27)))
	bD = dz | 128
	*(*uint16)(unsafe.Add(a, uint32(B)+27)) = uint16(bD)
	bE = bD
	goto aN
aA:
	m.StepsLeft = b - 1
	dB = Fn2410(m, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bT = B
		bU = aV
		bV = aT
		bW = ar
		bX = 0
		goto f
	}
	bG = dB
	goto aB
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	if aW == 0 {
		goto aO
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	aX = dF + 12
	bH = -1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = bH + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	dG = base.B2i32(aW != bJ)
	if aW != bJ {
		aX = aX + 16
		bH = bI
		goto aP
	}
	bK = bI
	bL = dG
aQ:
	aY = base.B2i32(E == 0)
	at = bK
	bM = bL
	goto aE
aO:
	bK = -32768
	bL = ar
	goto aQ
aF:
	au = aY
	av = bM
	bO = Y
	goto aG
aH:
	bP = dH
	goto aI
aJ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aU == 1) != 0 {
		goto aR
	}
	bR = au
aS:
	dO = m.G1
	if dO == 0 {
		goto c
	}
	aZ = bR
	goto aK
aR:
	m.StepsLeft = b - 1
	dM = Fn2425(m, E, 148, av, at, 0)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dN = m.G1
	if dN == bQ {
		bT = au
		bU = E
		bV = at
		bW = av
		bX = bQ
		goto f
	}
	bR = dM
	goto aS
aL:
	*(*int32)(unsafe.Add(a, uint32(E)+108)) = aZ + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+104))
	Z = dQ + aZ*20
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Z))) = 148
	goto c
V:
	e6 = *(*int64)(unsafe.Add(a, uint32(x)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = base.I64_rotl(e6, int64(32))
	aw = c + 32
	goto W
X:
	m.StepsLeft = b - 1
	Fn3010(m, g, 16926859, aw)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aw
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = e
		t = C
		u = 9
		goto a
	}
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bY
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	a1 = bY
	a2 = a0
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3010(m, g, 16874149, c)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = a1
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = a2
		t = C
		u = 10
		goto a
	}
	goto ac
ad:
	ab = 0
	d9 = m.G1
	if d9 == 2 {
		goto aT
	}
	F = g
	J = A
	ax = 4
	bZ = ab
	b0 = ab
	b1 = ab
aU:
	ek = m.G1
	if ek == 2 {
		goto aV
	}
	ay = ab
aW:
	er = m.G1
	if er != 0 {
		goto aX
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if az == 0 {
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(et+J<<4)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(az)+112))
	ac = az
	aA = b2
	aB = ev + 1
	b3 = base.B2i32(b2 < ew)
aY:
	ex = m.G1
	b4 = 0
	if b3&base.B2i32(ex == b4) == b4 {
		goto aZ
	}
	aC = ac
a0:
	eC = m.G1
	if eC == 0 {
		goto a1
	}
	b8 = aC
a2:
	b9 = b8
a3:
	eE = m.G1
	if eE == 0 {
		goto a4
	}
	aD = b9
a5:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ay == 1) != 0 {
		goto a6
	}
a7:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
	a4 = F
a9:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ay == 2) != 0 {
		goto ba
	}
d:
	eV = m.G1
	if eV == 1 {
		j = a1
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = a2
		t = C
		u = 11
		goto a
	}
	goto b
aT:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 24
	ed = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(O)))
	ef = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(O)+20))
	F = ee
	J = ef
	ax = eg
	bZ = eh
	b0 = ej
	b1 = ei
	goto aU
e:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = a7
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aA
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	goto d
aV:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ay = eq
	goto aW
aX:
	ac = bZ
	aA = b0
	aB = b1
	b3 = ab
	goto aY
aZ:
	ey = m.G1
	b5 = 0
	if base.B2i32(ey == b5)|base.B2i32(ay == b5) != 0 {
		goto bb
	}
	a3 = ac
bc:
	eB = m.G1
	if eB == 0 {
		b9 = a3
		goto a3
	}
	aC = a3
	goto a0
bb:
	b6 = 1
	m.StepsLeft = b - 1
	ez = Fn2425(m, ac, 101, J, b6, aB)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b6 {
		a5 = F
		a6 = ac
		a7 = 0
		goto e
	}
	a3 = ez
	goto bc
a1:
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(aC)+108)) = aA + b7
	eD = *(*int32)(unsafe.Add(a, uint32(aC)+104))
	P = eD + aA*20
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(P))) = 101
	b8 = P
	goto a2
a4:
	eF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aD = eF
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3012(m, aD, J, 0, ax)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eH = m.G1
	if eH == ca {
		a5 = F
		a6 = aD
		a7 = ca
		goto e
	}
	goto a7
a8:
	if J == 1 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a4 = eJ
	goto a9
ba:
	cb = 1
	m.StepsLeft = b - 1
	Fn3012(m, a4, cb, 0, ax)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == cb {
		a5 = a4
		a6 = aD
		a7 = 2
		goto e
	}
	goto d
ae:
	m.G0 = c + 80
	goto af
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bs, bt, bu, bv, bw, h, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, f, ah, aA, aB, aC, aD, aE, aF, aG, aH, bH, bI, bJ, bK, bL int32
	var bM, bN, n, bO, bP, aI, aJ, aK, ai, aL, aj, i, bQ, bR, aM, z int32
	var o, A, c, B, ak, aN, N, bS, bT, O, bU, P, aO, aP, bV, bW int32
	var bX, g, Q, C, aQ, R, bY, aR, bZ, b0, D, E, S, b1, aS, b2 int32
	var aT, al, b3, b4, am, b5, T, b6, aU, aV, b7, F, aW, aX, aY, aZ int32
	var a0, b8, b9, a1, a2, a3, an, ao, k, ca, cb, U, cc, cd, a4, ce int32
	var d, cf, ap, cg, a5, V, e, G, ch, a6, ci, a7, cj, ck, aq, cl int32
	var W, cm, cn, H, a8, I, a9, co, cp, cq, X, cr, cs, ct, ba, Y int32
	var Z, cu, bb, cv, bc, aa, cw, bd, be, ab, q, cx, ac, cy, cz, cA int32
	var bf, cB, bg, cC, ar, cD, bh, J, r, p, cE, bi, cF, bj, cG, cH int32
	var as, cI, bk, cJ, bl, K, bm, bn, ad, ae, af, cK, cL, cM, bo, cN int32
	var cO, cP, bp, at, au, av, aw, ag, ax, ay, az, cQ, bq, L, cR, s int32
	var t, u, v, w, x, y, cS, cT, cU, cV, cW, cX, j, cY, cZ, c0 int32
	var br int64
	l = 0
	bs = m.G1
	if bs == 2 {
		goto e
	}
	f = l0
	ah = l1
	aA = l2
	aB = l
	aC = l
	aD = l
	aE = l
	aF = l
	aG = l
	aH = l
f:
	bH = m.G1
	if bH == 2 {
		goto g
	}
	n = l
h:
	bO = m.G1
	if bO == 0 {
		goto i
	}
	ai = aB
	aL = aC
	aj = aD
	i = aG
j:
	bQ = m.G1
	if bQ == 0 {
		goto k
	}
	aM = ai
l:
	z = ah
	o = aA
	A = aM
	c = aL
	B = aj
	ak = aE
	aN = aF
	N = aH
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto n
	}
	O = aN
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	g = z
	Q = A
	C = ak
	aQ = O
	R = N
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	D = Q
	E = B
	S = aQ
s:
	b1 = m.G1
	if E != 0 {
		goto t
	}
	aS = 1
u:
	if aS != 0 {
		goto v
	}
	T = S
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	aW = E
	aX = C
y:
	aY = aW
	aZ = aX
	a0 = T
z:
	b8 = m.G1
	if b8 == 0 {
		goto A
	}
	a2 = D
B:
	a3 = a2
	an = aY
	ao = aZ
	k = a0
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	U = a3
E:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	d = an
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	V = o
	e = U
	G = ao
I:
	ch = m.G1
	if G != 0 {
		goto J
	}
	a6 = 1
K:
	if a6 != 0 {
		goto L
	}
	W = V
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	a8 = G
O:
	I = W
	a9 = a8
P:
	co = m.G1
	if co == 0 {
		goto Q
	}
	X = a9
R:
	cr = m.G1
	if cr == 0 {
		goto S
	}
	Y = I
	Z = X
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	bc = Y
	aa = Z
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	ab = bc
	q = c
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	ac = ab
aa:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 4) != 0 {
		goto ab
	}
	bf = ac
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	J = bf
	r = e
	p = q
ae:
	cE = m.G1
	if J != 0 {
		goto af
	}
	bi = 1
ag:
	if bi != 0 {
		goto ah
	}
	bk = J
ai:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	bm = bk
	bn = p
ak:
	ad = bm
	ae = r
	af = bn
c:
	cK = m.G1
	if cK == 0 {
		goto al
	}
	at = g
	au = ad
	av = ae
	aw = af
	ag = d
	ax = aa
	ay = k
	az = R
d:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
an:
	L = ag
b:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 40
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = bx
	ah = bG
	aA = by
	aB = bz
	aC = bA
	aD = bB
	aE = bC
	aF = bD
	aG = bE
	aH = bF
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = R
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 40
	m.StepsLeft = b
	return 0
g:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	n = bN
	goto h
i:
	bP = m.G0
	aI = bP - 32
	m.G0 = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ai = base.B2i32(aK == aJ)
	aL = aK
	aj = aJ
	i = aI
	goto j
k:
	if ai != 0 {
		L = aj
		goto b
	}
	bR = int32(*(*int16)(unsafe.Add(a, uint32(ah)+32)))
	aM = bR
	goto l
n:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = base.B2i32(bT != A)
	goto o
p:
	if O != 0 {
		at = z
		au = o
		av = A
		aw = c
		ag = B
		ax = ak
		ay = O
		az = N
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aP = base.B2i32(P != aO)
	if P != aO {
		at = z
		au = o
		av = A
		aw = c
		ag = B
		ax = P
		ay = aP
		az = N
		goto d
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = bX
	Q = bW
	C = P
	aQ = aP
	R = bV
	goto q
r:
	if Q != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(g)+108))
		bZ = *(*int32)(unsafe.Add(a, uint32(g)+112))
		b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = b0
		E = base.B2i32(aR < bZ)
		S = aR
		goto s
	}
	a3 = Q
	an = B
	ao = C
	k = 0
	goto C
t:
	aS = b1
	goto u
v:
	b2 = m.G1
	aT = 0
	if base.B2i32(b2 == aT)|base.B2i32(n == aT) != 0 {
		goto ap
	}
	am = S
aq:
	b5 = m.G1
	if b5 == 0 {
		aY = E
		aZ = C
		a0 = am
		goto z
	}
	T = am
	goto w
ap:
	al = 0
	m.StepsLeft = b - 1
	b3 = Fn2425(m, g, 20, D, al, al)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		s = o
		t = D
		u = c
		v = E
		w = C
		x = S
		y = al
		goto a
	}
	am = b3
	goto aq
x:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = T + 1
	aU = 20
	aV = T * aU
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	F = aV + b7
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	aW = F
	aX = aV
	goto y
A:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	a1 = b9 & 65407
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(a1)
	a2 = a1
	goto B
D:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cb
	goto E
F:
	m.StepsLeft = b - 1
	cd = Fn3159(m, f, U, o)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ce = m.G1
	if ce == a4 {
		s = o
		t = U
		u = c
		v = an
		w = ao
		x = k
		y = a4
		goto a
	}
	d = cd
	goto G
H:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	V = a5
	e = ap
	G = base.B2i32(a5 < cg)
	goto I
J:
	a6 = ch
	goto K
L:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 2) != 0 {
		goto ar
	}
	aq = V
as:
	cl = m.G1
	if cl == 0 {
		I = aq
		a9 = G
		goto P
	}
	W = aq
	goto M
ar:
	a7 = 1
	m.StepsLeft = b - 1
	cj = Fn2425(m, e, 97, d, a7, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == a7 {
		s = V
		t = e
		u = c
		v = d
		w = G
		x = k
		y = 2
		goto a
	}
	aq = cj
	goto as
N:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = W + 1
	cn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	H = cn + W*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = 97
	a8 = H
	goto O
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+83)))
	X = cq
	goto R
S:
	if X != 0 {
		bc = I
		aa = X
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if I < 0 {
		goto at
	}
	ba = I
au:
	Y = cs + ba*20
	Z = c + 17
	goto T
at:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ba = ct - 1
	goto au
U:
	bb = 1
	m.StepsLeft = b - 1
	Fn2413(m, e, Y, Z, bb)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == bb {
		s = Y
		t = e
		u = c
		v = d
		w = Z
		x = k
		y = 3
		goto a
	}
	goto V
X:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = be
	br = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = br
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1451
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	ab = base.B2i32(bd == be)
	q = bd
	goto Y
Z:
	if ab != 0 {
		ad = ab
		ae = e
		af = q
		goto c
	}
	ac = i + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	cz = Fn2409(m, ac, q)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = ac
		t = e
		u = q
		v = d
		w = aa
		x = k
		y = 4
		goto a
	}
	bf = cz
	goto ac
ad:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	cC = base.B2i32(bg == 0)
	if bg == 0 {
		ad = cC
		ae = e
		af = q
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	J = base.B2i32(bh < cD)
	r = bh
	p = ar
	goto ae
af:
	bi = cE
	goto ag
ah:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 5) != 0 {
		goto av
	}
	as = J
aw:
	cI = m.G1
	if cI == 0 {
		ad = as
		ae = r
		af = p
		goto c
	}
	bk = as
	goto ai
av:
	bj = 0
	m.StepsLeft = b - 1
	cG = Fn2425(m, p, 184, d, bj, bj)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		s = J
		t = r
		u = p
		v = d
		w = aa
		x = k
		y = 5
		goto a
	}
	as = cG
	goto aw
aj:
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = r + 1
	bl = *(*int32)(unsafe.Add(a, uint32(p)+104))
	K = bl + r*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K))) = 184
	bm = bl
	bn = K
	goto ak
al:
	if k == 0 {
		L = d
		goto b
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	cM = cL&65407 | R&128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(cM)
	bo = *(*int32)(unsafe.Add(a, uint32(g)+108))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+83)))
	if cO == 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(g)+104))
		bp = cP + k*20
		*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bo
		*(*int32)(unsafe.Add(a, uint32(bp)+12)) = d
		L = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = bo
	*(*int32)(unsafe.Add(a, _consts[17])) = d
	L = d
	goto b
am:
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bq != 0 {
		z = at
		o = au
		A = av
		c = bq
		B = ag
		ak = ax
		aN = ay
		N = az
		goto m
	}
	goto an
ao:
	m.G0 = i + 32
	m.StepsLeft = b
	return L
}
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bZ = Fn3213(m, E, w, s)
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
	b3 = Fn3213(m, E, B, aj)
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
	b9 = Fn2425(m, g, 51, I, a3, a3)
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
	ch = Fn3213(m, E, ar, l)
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
	cx = Fn2425(m, g, 51, L, bk, bk)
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
	cF = Fn3213(m, E, aP, aj)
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
func Fn3620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ck = *(*int32)(unsafe.Add(a, _consts[11]))
	h = s + 1
	i = s
	G = a2
	H = ck
	I = at
	o = V + 2
	goto t
aC:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[18]))))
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
	cn = Fn2190(m)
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
	cs = Fn2194(m, R)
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
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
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
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[19]))))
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
	cQ = Fn2190(m)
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
	cV = Fn2194(m, S)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[20]))
	am = base.B2i32(c3 == 0)
	goto af
ag:
	if am != 0 {
		bO = am
		aQ = d
		goto am
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	da = 20091080
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bK - aP
	db = 20091116
	dc = *(*int32)(unsafe.Add(a, _consts[22]))
	bL = dc - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = bL
	bM = bL
	bN = bK
	goto al
an:
	de = *(*int32)(unsafe.Add(a, _consts[23]))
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
func Fn3664(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bH, bI, bJ, bK, bL, i, bM, bN, bO, bP, bQ, bR, bS, G, x int32
	var aC, y, aa, aD, z, bT, bU, bV, bW, bX, bY, bZ, f, b0, aE, aF int32
	var aG, A, B, c, b1, b2, aH, b3, b4, H, b5, ab, aI, ac, I, b6 int32
	var aJ, J, e, b7, aK, K, ad, b8, aL, aM, t, ae, aN, af, b9, ca int32
	var aO, ag, L, cb, aP, j, aQ, aR, N, cc, cd, ce, g, O, cf, cg int32
	var P, ch, ci, aS, cj, ah, ck, cl, aT, cm, cn, aU, aV, aW, aX, Q int32
	var co, cp, C, cq, cr, cs, aY, ct, cu, aZ, a0, D, ai, aj, cv, R int32
	var a1, a2, a3, a4, a5, ak, a6, a7, cw, al, a8, a9, ba, bb, S, bc int32
	var bd, be, bf, bg, am, an, cx, bh, bi, ao, d, cy, bj, bk, bl, ap int32
	var aq, cz, bm, T, ar, cA, bn, bo, u, as, E, bp, bq, cB, br, v int32
	var w, cC, cD, U, cE, cF, V, cG, cH, cI, at, cJ, cK, bs, cL, cM int32
	var bt, bu, bv, bw, au, cN, cO, W, cP, cQ, cR, cS, bx, F, av, cT int32
	var by, X, bz, bA, bB, bC, bD, aw, ax, ay, az, cU, cV, Y, cW, cX int32
	var Z, cY, cZ, c0, aA, c1, c2, c3, c4, c5, bE, bF, bG, c6, c7, aB int32
	var c8, c9, da, db, dc, k, l, n, o, p, q, r, dd, de, df, dg int32
	var dh, di, s, dj, dk, dl int32
	_, _, _, _, _, _ = cl, cm, cK, cL, c2, c4
	h = 0
	bH = m.G1
	if bH == 2 {
		goto e
	}
	G = l0
	x = h
	aC = h
	y = h
	aa = h
	aD = h
	z = h
f:
	bT = m.G1
	if bT == 2 {
		goto g
	}
	f = h
h:
	b0 = m.G1
	if b0 == 0 {
		goto i
	}
	A = G
	B = aC
	c = aD
j:
	b1 = m.G1
	if b1 == 0 {
		goto k
	}
l:
	b2 = m.G1
	aH = 0
	if base.B2i32(b2 == aH)|base.B2i32(f == aH) != 0 {
		goto m
	}
	H = A
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aI = B
p:
	ac = H
	I = aI
b:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	J = ac
	e = aa
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	K = J
	ad = I
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	aL = x
v:
	aM = K
	t = aL
	ae = ad
	aN = y
	af = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	ag = aM
	L = aN
y:
	cb = m.G1
	if L != 0 {
		goto z
	}
	aP = 1
A:
	if aP != 0 {
		goto B
	}
	a0 = ag
	D = ae
	ai = L
	aj = af
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	a2 = a0
	a3 = t
E:
	a4 = a2
	a5 = a3
	ak = D
	a6 = ai
	a7 = aj
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	bc = a4
	bd = ak
H:
	be = bc
	bf = a5
	bg = bd
	am = a6
	an = a7
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	ao = be
	d = e
K:
	cy = m.G1
	if cy == 0 {
		goto L
	}
	ap = ao
	aq = bg
M:
	cz = m.G1
	if cz == 0 {
		goto N
	}
	T = ap
	ar = bf
O:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	bn = T
	bo = aq
Q:
	u = bn
	as = ar
	E = bo
	bp = am
	bq = an
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto S
	}
	v = bp
	w = bq
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	U = as
V:
	cE = m.G1
	if cE == 0 {
		goto W
	}
	V = U
X:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	at = V
Z:
	cJ = m.G1
	if cJ == 0 {
		goto aa
	}
	bu = at
	bv = w
ab:
	bw = bu
	au = bv
ac:
	cN = m.G1
	if cN == 0 {
		goto ad
	}
	W = bw
ae:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	cR = m.G1
	if cR == 0 {
		goto ah
	}
	bx = W
ai:
	F = bx
	av = au
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	bA = u
	bB = E
	bC = v
al:
	bD = bA
	aw = F
	ax = bB
	ay = bC
	az = av
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	Y = bD
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	Z = Y
aq:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 5) != 0 {
		goto ar
	}
	aA = Z
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	bF = aA
au:
	bG = bF
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	aB = bG
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
c:
	da = m.G1
	if da == 0 {
		goto az
	}
d:
	db = m.G1
	if db == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = bM
	x = bS
	aC = bN
	y = bO
	aa = bP
	aD = bQ
	z = bR
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = r
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 28
	m.StepsLeft = b
	return 0
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = bZ
	goto h
i:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	A = aG
	B = base.B2i32(aG == aE)
	c = aF
	goto j
k:
	if B != 0 {
		ac = A
		I = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	b3 = Fn2432(m, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = A
		l = x
		n = B
		o = y
		p = aa
		q = z
		r = 0
		goto a
	}
	H = b3
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ab != 0 {
		ac = H
		I = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	aI = ab
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = base.B2i32(aJ == 0)
	e = aJ
	goto r
s:
	if J != 0 {
		be = J
		bf = x
		bg = I
		am = y
		an = z
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = base.B2i32(aK <= 0)
	ad = aK
	goto t
u:
	if K != 0 {
		a4 = K
		a5 = x
		ak = ad
		a6 = y
		a7 = z
		goto F
	}
	aL = 0
	goto v
x:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ca+t<<2)))
	ag = aO
	L = base.B2i32(aO == 0)
	goto y
z:
	aP = cb
	goto A
B:
	j = ag
	aQ = ae
	aR = L
	N = af
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	g = aQ
	O = aR
aD:
	cf = m.G1
	if cf == 0 {
		goto aE
	}
	P = O
aF:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 1) != 0 {
		goto aG
	}
	ah = P
aH:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	aV = ah
	aW = N
aJ:
	aX = aV
	Q = aW
aK:
	co = m.G1
	if co == 0 {
		goto aL
	}
	C = aX
aM:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 2) != 0 {
		goto aN
	}
aO:
	cs = m.G1
	if cs == 0 {
		goto aP
	}
	aY = j
aQ:
	ct = m.G1
	if ct != 0 {
		goto aR
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = cu
aS:
	a0 = aY
	D = aZ
	ai = C
	aj = Q
	goto C
aC:
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	g = ce
	O = base.B2i32(cd == 0)
	goto aD
aE:
	if O != 0 {
		aX = O
		Q = N
		goto aK
	}
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	P = cg
	goto aF
aG:
	m.StepsLeft = b - 1
	ci = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		k = j
		l = t
		n = g
		o = P
		p = e
		q = N
		r = aS
		goto a
	}
	ah = ci
	goto aH
aI:
	cl = 20091080
	aT = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aT - ah
	cm = 20091116
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	aU = cn - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aU
	aV = aU
	aW = aT
	goto aJ
aL:
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
	C = cp
	goto aM
aN:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = j
		l = t
		n = g
		o = C
		p = e
		q = Q
		r = 2
		goto a
	}
	goto aO
aP:
	if g != 0 {
		j = g
		aQ = g
		aR = C
		N = Q
		goto aB
	}
	aY = g
	goto aQ
aR:
	aZ = g
	goto aS
D:
	R = t + 1
	a1 = base.B2i32(R < D)
	if R < D {
		aM = a1
		t = R
		ae = D
		aN = ai
		af = aj
		goto w
	}
	a2 = a1
	a3 = R
	goto E
G:
	al = ak << 2
	a8 = 0
	a9 = base.B2i32(al == a8)
	if a9 == a8 {
		goto aT
	}
	bb = a9
aU:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	bc = al
	bd = bb
	goto H
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	base.MemoryFill(m, ba, int32(0), al)
	bb = ba
	goto aU
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ao = base.B2i32(bi == bh)
	d = bi
	goto K
L:
	if ao != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = 1
	bl = bj - bk
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	ap = base.B2i32(bk < bj)
	aq = bl
	goto M
N:
	if ap != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = base.B2i32(bm <= 0)
	ar = bm
	goto O
P:
	if T != 0 {
		bD = T
		aw = ar
		ax = aq
		ay = am
		az = an
		goto am
	}
	bn = d + 40
	bo = 0
	goto Q
S:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	v = br
	w = base.B2i32(br == 0)
	goto T
U:
	if w != 0 {
		F = as
		av = w
		goto aj
	}
	cD = *(*int32)(unsafe.Add(a, _consts[20]))
	U = base.B2i32(cD == 0)
	goto V
W:
	if U != 0 {
		bw = U
		au = w
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, _consts[13]))
	V = cF
	goto X
Y:
	m.StepsLeft = b - 1
	cH = m.T0[V].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = u
		l = V
		n = E
		o = v
		p = d
		q = w
		r = 3
		goto a
	}
	at = cH
	goto Z
aa:
	cK = 20091080
	bs = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bs - at
	cL = 20091116
	cM = *(*int32)(unsafe.Add(a, _consts[22]))
	bt = cM - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = bt
	bu = bt
	bv = bs
	goto ab
ad:
	cO = *(*int32)(unsafe.Add(a, _consts[23]))
	W = cO
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = u
		l = W
		n = E
		o = v
		p = d
		q = au
		r = 4
		goto a
	}
	goto ag
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = cS
	goto ai
ak:
	by = u + 12
	X = E + 1
	bz = base.B2i32(X < F)
	if X < F {
		u = by
		as = F
		E = X
		bp = bz
		bq = av
		goto R
	}
	bA = by
	bB = X
	bC = bz
	goto al
an:
	cV = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = base.B2i32(cV == 0)
	goto ao
ap:
	if Y != 0 {
		bG = Y
		goto av
	}
	cX = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	cZ = m.T0[Z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = Z
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 5
		goto a
	}
	aA = cZ
	goto as
at:
	c2 = 20091080
	c3 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = c3 - aA
	c4 = 20091116
	c5 = *(*int32)(unsafe.Add(a, _consts[22]))
	bE = c5 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = bE
	bF = bE
	goto au
aw:
	c7 = *(*int32)(unsafe.Add(a, _consts[23]))
	aB = c7
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		k = aB
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 6
		goto a
	}
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto d
aA:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return dc
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bB = bA
	bM = F
	ae = F
	af = F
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
	bC = P
	K = aP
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
	bB = fH
	bM = dZ
	ae = d0
	af = d1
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
	ef = *(*int32)(unsafe.Add(a, _consts[11]))
	R = ef
	P = aJ
	goto u
U:
	bP = 0
	aQ = aM
	bC = bB
	K = bP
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
	ei = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		aC = G
		aD = c
		aE = R
		aF = I
		aL = P
		aG = ae
		aH = af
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
	em = Fn2197(m, 0, P)
	a = m.M
	b = m.StepsLeft
	bT = 1
	en = m.G1
	if en == bT {
		aC = G
		aD = c
		aE = aO
		aF = I
		aL = P
		aG = ae
		aH = af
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
		dP = bC
		dD = F
		goto al
	}
	cp = -1
	dK = bA
	cq = 1
am:
	r = aj
	am = cq
	C = dJ
	J = cp
	U = F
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
	bG = dO
	ad = J
	bH = i
	bI = C
aB:
	bu = dA + U
	bv = base.B2i32(0 <= ac)
	if 0 <= ac {
		r = ac
		am = bv
		C = bG
		J = ad
		U = bu
		i = bH
		aK = bI
		goto i
	}
	if 0 <= ad {
		r = ac
		am = bv
		C = bG
		J = ad
		U = bu
		i = bH
		aK = bI
		goto i
	}
	dB = bv
	dC = ad
	dP = i
	dD = bu
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if dE == 0 {
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bG = bF
	ad = dy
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
	fi = *(*int32)(unsafe.Add(a, _consts[13]))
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
		aL = bJ
		aG = K
		aH = ag
		aI = 2
		goto g
	}
	bx = fk
	goto J
K:
	fn = 20091080
	fo = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fo - bx
	fp = 20091116
	fq = *(*int32)(unsafe.Add(a, _consts[22]))
	dF = fq - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = dF
	dG = dF
	goto L
N:
	fs = *(*int32)(unsafe.Add(a, _consts[23]))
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
		aL = bJ
		aG = K
		aH = ag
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
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3657(m, O, 16983128, j)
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
func Fn3933(m *base.Module, l0 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[24]))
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
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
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
	cq = Fn5539(m, E, B, C, aU, D, ag)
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
	Fn5540(m, k)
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
	cO = Fn5639(m, i, 4)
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
	Fn3911(m, c, 0, j, x, c)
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
	Fn5546(m, b, c)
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
func Fn4220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bl, bm, bn, bo, bp, l, bq, br, bs, bt, bu, bv, bw, e, c int32
	var v, aM, O, w, aN, bx, by, bz, bA, bB, bC, bD, x, bE, bF, aO int32
	var P, d, bG, aP, n, bH, aQ, bI, bJ, aR, ap, Q, y, r, R, aS int32
	var bK, aq, o, bL, bM, z, aT, ar, as, S, bN, aU, bO, bP, bQ, aV int32
	var A, T, f, h, bR, at, au, bS, av, aw, B, U, C, D, bT, V int32
	var bU, bV, bW, aW, bX, aX, E, bY, bZ, aY, aZ, W, ax, b0, ay, az int32
	var a0, a1, aA, aB, aC, aD, b1, b2, b3, g, b4, a2, a3, b5, b6, aE int32
	var a4, s, aF, p, X, a5, a6, a7, b7, aG, b8, Y, Z, aH, aI, b9 int32
	var a8, aa, ab, ac, F, ca, cb, a9, G, t, H, ad, ae, af, I, cc int32
	var cd, ce, ba, J, bb, aJ, u, cf, K, ag, cg, ch, bc, aK, bd, L int32
	var N, be, bf, bg, aL, ci, bh, bi, bj, bk, i, j, cj, ah, ai, aj int32
	var ak, al, am, an, ao, ck, cl, cm, cn, co, cp, q, cq, cr, cs int32
	k = 0
	bl = m.G1
	if bl == 2 {
		goto j
	}
	e = l0
	c = l1
	v = k
	aM = k
	O = k
	w = k
	aN = k
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	x = k
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	P = aM
	d = aN
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	Q = v
	y = P
	r = O
	R = w
	aS = k
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ar = Q
	as = y
	S = R
s:
	bN = m.G1
	aU = 0
	if base.B2i32(bN == aU)|base.B2i32(x == aU) != 0 {
		goto t
	}
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	aV = r
w:
	A = ar
	T = as
	f = aV
	h = S
e:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	B = A
	U = T
	C = f
	D = h
c:
	bT = m.G1
	if bT != 0 {
		goto y
	}
	V = base.B2i32(c&1 == 0)
z:
	bU = m.G1
	if V|bU != 0 {
		goto A
	}
	E = c >> 1
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	aY = E
	aZ = V
	W = C
	ax = D
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	a0 = aY
	a1 = aZ
F:
	aA = a0
	aB = a1
	aC = W
	aD = ax
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
	g = aA
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	Y = g
	Z = aB
	aH = aC
	aI = aD
f:
	b9 = m.G1
	if b9 != 0 {
		goto K
	}
	a8 = Y - int32(uint32(base.I32_clz(Z))>>3)
L:
	aa = Z
	ab = aH
	ac = aI
	F = a8
g:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	G = e
	t = c
	H = F
	ad = aa
	ae = ab
	af = ac
	I = d
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(x == 3) != 0 {
		goto N
	}
	ba = H
O:
	J = G
	bb = t
	aJ = ba
	u = I
P:
	cf = m.G1
	if cf != 0 {
		goto Q
	}
	K = int32(uint32(aJ) >> 5)
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag&16384 == 0 {
		goto R
	}
	if uint32(K) < uint32(int32(uint32(ag)>>15)&511) {
		goto S
	}
T:
	if ag&8192 != 0 {
		goto U
	}
	bc = 3
V:
	i = u
	j = bc
a:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bq
	c = bw
	v = br
	aM = bs
	O = bt
	w = bu
	aN = bv
	goto k
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ao
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = an
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 28
	m.StepsLeft = b
	return 0
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	x = bD
	goto m
n:
	bF = m.G0
	aO = bF - 16
	m.G0 = aO
	P = base.B2i32(c == 0)
	d = aO
	goto o
p:
	if P != 0 {
		B = v
		U = P
		C = O
		D = w
		goto c
	}
	aP = c & 3
	if aP != 0 {
		B = v
		U = aP
		C = O
		D = w
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = base.B2i32(n&31 != 10)
	if n&31 != 10 {
		B = v
		U = bH
		C = n
		D = w
		goto c
	}
	if n&8192 == 0 {
		i = d
		j = 1
		goto a
	}
	aQ = n & 16384
	if aQ != 0 {
		goto X
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = bI
	ap = bJ
Y:
	Q = aR
	y = ap
	r = n
	R = base.B2i32(ap == 0)
	aS = aQ
	goto q
X:
	aR = c + 12
	ap = int32(uint32(n)>>15) & 511
	goto Y
r:
	if R != 0 {
		A = Q
		T = y
		f = r
		h = R
		goto e
	}
	aq = y<<2 + Q - 4
	o = y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 1 {
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bL == 0 {
		aq = aq - 4
		o = o - 1
		goto Z
	}
aa:
	if aS == 0 {
		goto ab
	}
	z = int32(uint32(r)>>15) & 511
ac:
	aT = base.B2i32(uint32(z) <= uint32(o))
	if uint32(z) <= uint32(o) {
		A = z
		T = aT
		f = r
		h = o
		goto e
	}
	ar = z
	as = aT
	S = o
	goto s
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = bM
	goto ac
t:
	m.StepsLeft = b - 1
	Fn4128(m, c, S)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ah = e
		ai = c
		aj = ar
		ak = as
		al = r
		am = S
		an = d
		ao = 0
		goto b
	}
	goto u
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bQ
	goto w
x:
	if f&16384 == 0 {
		goto ad
	}
	aw = f & 16744448
	if aw != 0 {
		aY = A
		aZ = aw
		W = f
		ax = h
		goto D
	}
	G = e
	t = c
	H = A
	ad = aw
	ae = f
	af = h
	I = d
	goto d
ad:
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		G = e
		t = c
		H = at
		ad = T
		ae = f
		af = h
		I = d
		goto d
	}
	au = at << 2
	bS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = *(*int32)(unsafe.Add(a, uint32(au+bS-4)))
	if av == 0 {
		aA = au
		aB = av
		aC = f
		aD = h
		goto G
	}
	Y = au
	Z = av
	aH = f
	aI = h
	goto f
y:
	V = U
	goto z
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(x == 1) != 0 {
		goto ae
	}
	aX = B
af:
	E = aX
	goto B
ae:
	m.StepsLeft = b - 1
	bW = Fn7346(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		ah = e
		ai = c
		aj = B
		ak = V
		al = C
		am = D
		an = d
		ao = aW
		goto b
	}
	aX = bW
	goto af
C:
	bZ = base.B2i32(0 <= E)
	if 0 <= E {
		J = e
		bb = bZ
		aJ = E
		u = d
		goto P
	}
	i = d
	j = 1
	goto a
E:
	ay = int32(uint32(W)>>13) & 2044
	az = *(*int32)(unsafe.Add(a, uint32(ay+c+8)))
	if az != 0 {
		Y = ay
		Z = az
		aH = W
		aI = ax
		goto f
	}
	a0 = ay
	a1 = az
	goto F
H:
	m.StepsLeft = b - 1
	b2 = Fn7566(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ah = e
		ai = c
		aj = aA
		ak = aB
		al = aC
		am = aD
		an = d
		ao = 2
		goto b
	}
	g = b2
	goto I
J:
	if g&1 != 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3&16384 == 0 {
		goto ah
	}
	aE = g + 12
	a4 = int32(uint32(a3)>>15) & 511
ai:
	s = aE
	aF = a4<<2 + aE
aj:
	p = aF
	X = s - aF
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(s) {
		aG = X
		goto al
	}
	a5 = 4
	a6 = X + a5
	a7 = p - a5
	b7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b7 == 0 {
		p = a7
		X = a6
		goto ak
	}
	aG = a6
al:
	if p == s {
		aa = p
		ab = s
		ac = aG
		F = 0
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p-4)))
	aa = p
	ab = s
	ac = aG
	F = 0 - (X + int32(uint32(base.I32_clz(b8))>>3))
	goto g
ag:
	a2 = g >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g>>1 ^ a2 - a2
	s = d + 12
	aF = d + 16
	goto aj
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aE = b5
	a4 = b6
	goto ai
K:
	a8 = Y
	goto L
M:
	if uint32(F) < 5 {
		G = e
		t = c
		H = F
		ad = aa
		ae = ab
		af = ac
		I = d
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cb&32 != 0 {
		goto am
	}
	a9 = 3
an:
	i = d
	j = a9
	goto a
am:
	a9 = 1
	goto an
N:
	m.StepsLeft = b - 1
	cd = Fn4169(m, t, 16859938)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ah = G
		ai = t
		aj = H
		ak = ad
		al = ae
		am = af
		an = I
		ao = 3
		goto b
	}
	ba = cd
	goto O
Q:
	bk = bb
ao:
	i = u
	j = bk
	goto a
h:
	bd = 1
	L = bd << (uint(aJ) % 32)
	N = *(*int32)(unsafe.Add(a, uint32(aK+K<<2)))
	if L&N != 0 {
		goto ap
	}
	be = bd
aq:
	if ag&8192 != 0 {
		i = u
		j = be
		goto a
	}
	if N&(L-1) == 0 {
		goto ar
	}
	if L&N != 0 {
		goto as
	}
	bf = 3
at:
	i = u
	j = bf
	goto a
S:
	aK = J + 12
	goto h
R:
	cg = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if uint32(cg) <= uint32(K) {
		goto T
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J+16)))
	aK = ch
	goto h
U:
	bc = 1
	goto V
ap:
	be = 3
	goto aq
i:
	if L&N != 0 {
		goto au
	}
	bj = 1
av:
	bk = bj
	goto ao
aw:
	bg = K
	aL = aK
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ci == 0 {
		goto ay
	}
	if L&N != 0 {
		goto az
	}
	bi = 3
aA:
	i = u
	j = bi
	goto a
ar:
	if K == 0 {
		goto i
	}
	goto aw
as:
	bf = 1
	goto at
ay:
	bh = bg - 1
	if bh != 0 {
		bg = bh
		aL = aL + 4
		goto ax
	}
	goto i
az:
	bi = 1
	goto aA
au:
	bj = 3
	goto av
W:
	m.G0 = i + 16
	m.StepsLeft = b
	return j
}
func Fn4354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cK, cL, cM, cN, cO, j, cP, cQ, cR, cS, cT, cU, cV, cW, d int32
	var k, bs, r, l, n, bt, e, cX, cY, cZ, c0, c1, c2, c3, o, c4 int32
	var c5, bu, B, f, c6, c7, c8, Z, c9, a0, bv, a1, da, bw, a2, db int32
	var dc, dd, de, df, bx, dg, dh, by, bz, di, dj, dk, dl, dm, dn, do int32
	var bA, dp, dq, bB, dr, aa, ab, ds, dt, bC, ac, du, bD, dv, dw, bE int32
	var a3, dx, dy, dz, dA, dB, dC, dD, bF, dE, dF, dG, bG, dH, g, dI int32
	var dJ, bH, dK, bI, C, ad, dL, ae, dM, dN, af, R, S, dO, dP, bJ int32
	var dQ, ag, dR, bK, dS, bL, bM, D, ah, ai, aj, bN, dT, bO, a4, ak int32
	var al, a5, am, dU, bP, bQ, a6, an, s, dV, bR, c, bS, bT, ao, E int32
	var dW, bU, ap, F, dX, a7, dY, a8, bV, bW, a9, G, dZ, ba, d0, d1 int32
	var d2, d3, d4, bX, d5, d6, bY, bZ, d7, d8, d9, ea, eb, ec, ed, b0 int32
	var ee, ef, b1, eg, aq, ar, eh, ei, b2, as, ej, b3, ek, el, b4, bb int32
	var em, en, eo, ep, eq, er, es, b5, et, eu, ev, b6, ew, h, ex, ey int32
	var ez, eA, b7, H, at, eB, au, eC, eD, av, T, U, eE, eF, eG, aw int32
	var eH, b8, eI, b9, ca, I, ax, ay, az, eJ, cb, cc, cd, ce, J, K int32
	var L, aA, eK, eL, cf, cg, ch, aB, N, V, t, eM, eN, aC, eO, bc int32
	var bd, ci, cj, be, O, eP, bf, eQ, eR, eS, eT, eU, ck, eV, eW, cl int32
	var cm, eX, eY, eZ, e0, e1, e2, e3, cn, e4, e5, co, e6, aD, aE, e7 int32
	var e8, cp, aF, e9, cq, fa, fb, cr, bg, fc, fd, fe, ff, fg, fh, fi int32
	var cs, fj, fk, fl, ct, fm, i, fn, fo, cu, fp, cv, P, aG, fq, aH int32
	var fr, fs, aI, W, X, ft, fu, fv, aJ, fw, cw, fx, cx, cy, Q, aK int32
	var aL, aM, cz, fy, cA, aN, aO, aP, aQ, aR, fz, bh, cB, bi, bj, bk int32
	var bl, bm, aS, fA, aT, aU, aV, aW, aX, aY, fB, cC, fC, fD, fE, fF int32
	var fG, bn, fH, fI, fJ, Y, bo, cD, fK, fL, fM, fN, fO, fP, fQ, bp int32
	var fR, fS, aZ, cE, fT, cF, cG, fU, fV, fW, fX, bq, fY, cH, fZ, f0 int32
	var cI, cJ, f1, f2, f3, f4, f5, f6, br, f7, f8, f9, ga, gb, u, v int32
	var w, x, y, z, A, gc, gd, ge, gf, gg, gh, p, gi, gj, gk int32
	q = 0
	cK = m.G1
	if cK == 2 {
		goto u
	}
	d = l0
	k = l1
	bs = q
	r = q
	l = q
	n = q
	bt = q
	e = q
v:
	cX = m.G1
	if cX == 2 {
		goto w
	}
	o = q
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	B = bs
	f = bt
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	Z = B
B:
	c9 = m.G1
	if c9 == 0 {
		goto C
	}
	a1 = Z
D:
	da = m.G1
	bw = 0
	if base.B2i32(da == bw)|base.B2i32(o == bw) != 0 {
		goto E
	}
	g = r
F:
	dI = m.G1
	if dI == 0 {
		goto G
	}
	C = a1
	ad = l
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	af = g
	R = ad
	S = e
J:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 1) != 0 {
		goto K
	}
	ag = af
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	bL = C
	bM = ag
N:
	D = bL
	ah = bM
	ai = R
	aj = S
b:
	if D != 0 {
		goto O
	}
	bN = d + 16
P:
	dT = m.G1
	if dT != 0 {
		goto Q
	}
	bO = bN
R:
	a4 = D
	ak = ah
	al = ai
	a5 = aj
	am = bO
g:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	a6 = am
	an = a4
	s = a5
T:
	dV = m.G1
	if an != 0 {
		goto U
	}
	bR = 1
V:
	if bR == 0 {
		bi = a6
		bj = an
		bk = ak
		bl = al
		bm = n
		aS = s
		goto h
	}
	c = a6
	bS = an
	bT = ak
	ao = al
	E = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto X
	}
	ap = bS
	F = bT
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	a7 = ap
aa:
	dY = m.G1
	if dY == 0 {
		goto ab
	}
	a9 = a7
	G = ao
ac:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(o == 2) != 0 {
		goto ad
	}
	h = F
ae:
	ex = m.G1
	if ex == 0 {
		goto af
	}
	H = a9
	at = E
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	av = h
	T = G
	U = at
ai:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(o == 3) != 0 {
		goto aj
	}
	aw = av
ak:
	eH = m.G1
	if eH == 0 {
		goto al
	}
	b9 = H
	ca = aw
am:
	I = b9
	ax = ca
	ay = T
	az = U
c:
	eJ = m.G1
	if eJ != 0 {
		goto an
	}
	cb = c + 16
	if I != 0 {
		goto ao
	}
	cc = cb
ap:
	cd = cb
	ce = cc
aq:
	J = cd
	K = ay
	L = az
	aA = ce
i:
	eK = m.G1
	if eK == 0 {
		goto ar
	}
	aB = aA
	N = J
	V = K
	t = L
d:
	eM = m.G1
	if eM == 0 {
		goto as
	}
	aC = aB
at:
	eO = m.G1
	if eO == 0 {
		goto au
	}
	be = aC
	O = V
av:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(o == 4) != 0 {
		goto aw
	}
	i = N
ax:
	fn = m.G1
	if fn == 0 {
		goto ay
	}
	P = be
	aG = t
az:
	fq = m.G1
	if fq == 0 {
		goto aA
	}
	aI = i
	W = O
	X = aG
aB:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(o == 5) != 0 {
		goto aC
	}
	aJ = aI
aD:
	fw = m.G1
	if fw == 0 {
		goto aE
	}
	cx = P
	cy = aJ
aF:
	Q = cx
	aK = cy
	aL = W
	aM = X
e:
	if Q != 0 {
		goto aG
	}
	cz = c + 16
aH:
	fy = m.G1
	if fy != 0 {
		goto aI
	}
	cA = cz
aJ:
	aN = Q
	aO = aK
	aP = aL
	aQ = aM
	aR = cA
j:
	fz = m.G1
	if fz == 0 {
		goto aK
	}
	cB = aR
aL:
	bi = cB
	bj = aN
	bk = aO
	bl = aP
	bm = aQ
	aS = s
h:
	fA = m.G1
	if fA == 0 {
		goto aM
	}
	aT = bi
	aU = bj
	aV = bk
	aW = bl
	aX = bm
	aY = aS
f:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 6) != 0 {
		goto aN
	}
aO:
	gb = m.G1
	if gb == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 32
	cO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = cP
	k = cW
	bs = cQ
	r = cR
	l = cS
	n = cT
	bt = cU
	e = cV
	goto v
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = A
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = z
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 32
	m.StepsLeft = b
	return 0
w:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	o = c3
	goto x
y:
	c5 = m.G0
	bu = c5 - 16
	m.G0 = bu
	B = base.B2i32(k == 0)
	f = bu
	goto z
A:
	if B != 0 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	if k&3 != 0 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c7&31 != 3 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = base.B2i32(c8&1 == 0)
	goto B
C:
	if Z == 0 {
		goto aQ
	}
	bv = Z
aR:
	a4 = bv
	ak = r
	al = l
	a5 = e
	am = d + 16
	goto g
aS:
	a1 = a0
	goto D
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a0 != 0 {
		goto aS
	}
	bv = a0
	goto aR
E:
	a2 = 0
	db = m.G1
	if db == 2 {
		goto aT
	}
	by = a2
	bz = a2
aU:
	di = m.G1
	if di == 2 {
		goto aV
	}
	bA = a2
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	aa = by
	ab = bz
aY:
	ds = m.G1
	if ds == 0 {
		goto aZ
	}
	ac = aa
a0:
	du = m.G1
	bD = 0
	if base.B2i32(du == bD)|base.B2i32(bA == bD) != 0 {
		goto a1
	}
	bE = ac
a2:
	a3 = bE
k:
	dx = m.G1
	if dx == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dH = m.G1
	if dH == 1 {
		u = d
		v = a1
		w = r
		x = l
		y = n
		z = e
		A = 0
		goto a
	}
	g = bG
	goto F
aT:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bx)))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dg
	bz = dh
	goto aU
a4:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ac
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ab
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bG = 0
	goto l
aV:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bA = do
	goto aW
aX:
	dq = m.G0
	bB = dq - 16
	m.G0 = bB
	dr = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = dr
	ab = bB
	goto aY
aZ:
	if aa == 0 {
		goto a5
	}
	dt = *(*int32)(unsafe.Add(a, _consts[27]))
	if dt == 0 {
		a3 = aa
		goto k
	}
	m.StepsLeft = b - 1
	bC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bC
	ac = bC
	goto a0
a5:
	a3 = 20100960
	goto k
a1:
	m.StepsLeft = b - 1
	dv = Fn11085(m, ac)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a4
	}
	bE = dv
	goto a2
a3:
	m.G0 = ab + 16
	bG = a3
	goto l
G:
	if g == 0 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if dJ != 0 {
		goto m
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if bH == 0 {
		a4 = bH
		ak = g
		al = l
		a5 = e
		am = d + 16
		goto g
	}
m:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bI = 0
	C = bI
	ad = base.B2i32(dK&1 == bI)
	goto H
I:
	if ad != 0 {
		D = C
		ah = g
		ai = ad
		aj = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+96)))
	dM = base.B2i32(ae == 0)
	if ae == 0 {
		D = C
		ah = g
		ai = ae
		aj = dM
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	af = dN
	R = ae
	S = f + 4
	goto J
K:
	m.StepsLeft = b - 1
	dP = Fn9322(m, R, af, S)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dQ = m.G1
	if dQ == bJ {
		u = d
		v = C
		w = af
		x = R
		y = n
		z = S
		A = bJ
		goto a
	}
	ag = dP
	goto L
M:
	bK = base.B2i32(ag == 0)
	if ag == 0 {
		D = C
		ah = bK
		ai = R
		aj = S
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = dS
	bM = bK
	goto N
O:
	bN = D
	goto P
Q:
	bO = d
	goto R
S:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	a6 = bQ
	an = base.B2i32(bQ == bP)
	s = bP
	goto T
U:
	bR = dV
	goto V
X:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bU
	F = base.B2i32(bU&31 != 28)
	goto Y
Z:
	if F != 0 {
		aB = ap
		N = F
		V = ao
		t = E
		goto d
	}
	a7 = base.B2i32(ap&65536 == 0)
	goto aa
ab:
	if a7 == 0 {
		goto a6
	}
	bW = ao
a7:
	J = F
	K = bW
	L = E
	aA = c + 16
	goto i
a8:
	a9 = bV
	G = a8
	goto ac
a6:
	a8 = c + 96
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bV != 0 {
		goto a8
	}
	bW = a8
	goto a7
ad:
	ba = 0
	d0 = m.G1
	if d0 == 2 {
		goto a9
	}
	bY = ba
	bZ = ba
ba:
	d7 = m.G1
	if d7 == 2 {
		goto bb
	}
	b0 = ba
bc:
	ee = m.G1
	if ee == 0 {
		goto bd
	}
	aq = bY
	ar = bZ
be:
	eh = m.G1
	if eh == 0 {
		goto bf
	}
	as = aq
bg:
	ej = m.G1
	b3 = 0
	if base.B2i32(ej == b3)|base.B2i32(b0 == b3) != 0 {
		goto bh
	}
	b4 = as
bi:
	bb = b4
n:
	em = m.G1
	if em == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ew = m.G1
	if ew == 1 {
		u = c
		v = a9
		w = F
		x = G
		y = E
		z = s
		A = 2
		goto a
	}
	h = b6
	goto ae
a9:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = d5
	bZ = d6
	goto ba
bk:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = as
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = ar
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	b6 = 0
	goto o
bb:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	b0 = ed
	goto bc
bd:
	ef = m.G0
	b1 = ef - 16
	m.G0 = b1
	eg = *(*int32)(unsafe.Add(a, _consts[26]))
	aq = eg
	ar = b1
	goto be
bf:
	if aq == 0 {
		goto bl
	}
	ei = *(*int32)(unsafe.Add(a, _consts[27]))
	if ei == 0 {
		bb = aq
		goto n
	}
	m.StepsLeft = b - 1
	b2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b2
	as = b2
	goto bg
bl:
	bb = 20100960
	goto n
bh:
	m.StepsLeft = b - 1
	ek = Fn11085(m, as)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bk
	}
	b4 = ek
	goto bi
bj:
	m.G0 = ar + 16
	b6 = bb
	goto o
af:
	if h == 0 {
		goto p
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if ey != 0 {
		goto p
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if ez == 0 {
		J = h
		K = G
		L = E
		aA = c + 16
		goto i
	}
p:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	b7 = 0
	H = b7
	at = base.B2i32(eA&1 == b7)
	goto ag
ah:
	if at != 0 {
		I = H
		ax = h
		ay = G
		az = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	eC = base.B2i32(au == 0)
	if au == 0 {
		I = H
		ax = h
		ay = au
		az = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	av = eD
	T = au
	U = f + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	eF = Fn9322(m, T, av, U)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		u = c
		v = H
		w = av
		x = T
		y = U
		z = s
		A = 3
		goto a
	}
	aw = eF
	goto ak
al:
	b8 = base.B2i32(aw == 0)
	if aw == 0 {
		I = H
		ax = b8
		ay = T
		az = U
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = eI
	ca = b8
	goto am
an:
	cd = ax
	ce = I
	goto aq
ao:
	cc = I
	goto ap
ar:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aA+78))))
	cf = eL & 4
	if cf != 0 {
		aB = cf
		N = J
		V = K
		t = L
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ch = base.B2i32(cg != k)
	if cg != k {
		aB = ch
		N = J
		V = K
		t = L
		goto d
	}
	bi = c
	bj = ch
	bk = J
	bl = K
	bm = L
	aS = 6
	goto h
as:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aC = base.B2i32(eN&1 == 0)
	goto at
au:
	if aC == 0 {
		goto bm
	}
	ci = aC
	cj = V
bn:
	aN = ci
	aO = N
	aP = cj
	aQ = t
	aR = c + 16
	goto j
bo:
	be = bd
	O = bc
	goto av
bm:
	bc = c + 96
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 0 {
		goto bo
	}
	ci = bd
	cj = bc
	goto bn
aw:
	bf = 0
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	cl = bf
	cm = bf
bq:
	eX = m.G1
	if eX == 2 {
		goto br
	}
	cn = bf
bs:
	e4 = m.G1
	if e4 == 0 {
		goto bt
	}
	aD = cl
	aE = cm
bu:
	e7 = m.G1
	if e7 == 0 {
		goto bv
	}
	aF = aD
bw:
	e9 = m.G1
	cq = 0
	if base.B2i32(e9 == cq)|base.B2i32(cn == cq) != 0 {
		goto bx
	}
	cr = aF
by:
	bg = cr
q:
	fc = m.G1
	if fc == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fm = m.G1
	if fm == 1 {
		u = c
		v = be
		w = N
		x = O
		y = t
		z = s
		A = 4
		goto a
	}
	i = ct
	goto ax
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(ck)))
	eW = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = eV
	cm = eW
	goto bq
bA:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aF
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aE
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	ct = 0
	goto r
br:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cn = e3
	goto bs
bt:
	e5 = m.G0
	co = e5 - 16
	m.G0 = co
	e6 = *(*int32)(unsafe.Add(a, _consts[26]))
	aD = e6
	aE = co
	goto bu
bv:
	if aD == 0 {
		goto bB
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[27]))
	if e8 == 0 {
		bg = aD
		goto q
	}
	m.StepsLeft = b - 1
	cp = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cp
	aF = cp
	goto bw
bB:
	bg = 20100960
	goto q
bx:
	m.StepsLeft = b - 1
	fa = Fn11085(m, aF)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bA
	}
	cr = fa
	goto by
bz:
	m.G0 = aE + 16
	ct = bg
	goto r
ay:
	if i == 0 {
		goto s
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if fo != 0 {
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if cu == 0 {
		aN = cu
		aO = i
		aP = O
		aQ = t
		aR = c + 16
		goto j
	}
s:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cv = 0
	P = cv
	aG = base.B2i32(fp&1 == cv)
	goto az
aA:
	if aG != 0 {
		Q = P
		aK = i
		aL = O
		aM = aG
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	fr = base.B2i32(aH == 0)
	if aH == 0 {
		Q = P
		aK = i
		aL = aH
		aM = fr
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = fs
	W = aH
	X = f + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	fu = Fn9322(m, W, aI, X)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		u = c
		v = P
		w = aI
		x = W
		y = X
		z = s
		A = 5
		goto a
	}
	aJ = fu
	goto aD
aE:
	cw = base.B2i32(aJ == 0)
	if aJ == 0 {
		Q = P
		aK = cw
		aL = W
		aM = X
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = fx
	cy = cw
	goto aF
aG:
	cz = Q
	goto aH
aI:
	cA = c
	goto aJ
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if bh != 0 {
		c = bh
		bS = aN
		bT = aO
		ao = aP
		E = aQ
		goto W
	}
	cB = bh
	goto aL
aM:
	m.G0 = f + 16
	m.StepsLeft = b
	return aS
aN:
	cC = 0
	fC = m.G1
	if fC == 2 {
		goto bC
	}
	Y = k
	bo = 3
	cD = cC
bD:
	fK = m.G1
	if fK == 2 {
		goto bE
	}
	bp = cC
bF:
	fR = m.G1
	fS = m.G1
	if fS != 0 {
		goto bG
	}
	aZ = base.B2i32(Y != 10)
bH:
	if aZ != 0 {
		goto bI
	}
	cE = 1
bJ:
	if cE != 0 {
		goto bK
	}
bL:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	bq = aZ
bN:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(bp == 1) != 0 {
		goto bO
	}
bP:
	f0 = m.G1
	if f0 == 0 {
		goto bQ
	}
bR:
	ga = m.G1
	if ga == 1 {
		u = aT
		v = aU
		w = aV
		x = aW
		y = aX
		z = aY
		A = 6
		goto a
	}
	goto aO
bC:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 12
	fG = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bn)))
	fI = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	Y = fH
	bo = fI
	cD = fJ
	goto bD
t:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cJ
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Y
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cI
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 12
	goto bR
bE:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bp = fQ
	goto bF
bG:
	aZ = cD
	goto bH
bI:
	cE = fR
	goto bJ
bK:
	fT = m.G1
	cF = 0
	if base.B2i32(fT == cF)|base.B2i32(bp == cF) != 0 {
		goto bS
	}
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	goto bL
bS:
	cG = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, cG)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cI = aZ
		cJ = cG
		goto t
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	fX = Fn5023(m, Y)
	a = m.M
	b = m.StepsLeft
	bq = fX
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5022(m, Y, bq, bo)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fZ = m.G1
	if fZ == cH {
		cI = bq
		cJ = cH
		goto t
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, b1, b2, b3, d, e int32
	var n, as, f, a9, ba, b4, b5, b6, b7, b8, b9, ca, o, cb, bb, at int32
	var c, cc, F, cd, ce, bc, O, cf, bd, cg, G, ch, x, ci, cj, be int32
	var ck, cl, au, P, cm, bf, cn, co, av, cp, bg, k, cq, cr, bh, bi int32
	var cs, ct, aw, Q, cu, ax, cv, cw, cx, cy, cz, R, cA, cB, cC, cD int32
	var H, S, ay, az, cE, cF, cG, cH, cI, cJ, cK, T, cL, bj, cM, cN int32
	var y, cO, U, cP, bk, bl, aA, cQ, cR, bm, cS, aB, cT, aC, cU, cV int32
	var cW, aD, aE, aF, aG, cX, cY, cZ, c0, c1, c2, V, c3, c4, c5, aH int32
	var bn, c6, aI, c7, g, h, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var dh, X, aJ, aK, aL, di, dj, dk, dl, dm, dn, do, dp, bo, bp, dq int32
	var dr, bq, ds, dt, du, dv, dw, dx, dy, Y, dz, dA, dB, br, dC, Z int32
	var dD, dE, aa, dF, dG, dH, bs, I, B, dI, bt, bu, aM, C, D, dJ int32
	var aN, dK, ab, dL, dM, aO, dN, aP, ac, E, dO, bv, dP, J, dQ, q int32
	var bw, dR, l, dS, bx, dT, dU, aQ, ad, ae, dV, dW, dX, aR, dY, by int32
	var bz, dZ, p, d0, bA, bB, d1, d2, aS, af, ag, d3, aT, d4, d5, d6 int32
	var d7, d8, ah, d9, ea, eb, ec, K, ai, aU, aV, ed, ee, ef, eg, eh int32
	var ei, ej, aj, ek, bC, el, em, z, en, ak, eo, bD, bE, aW, ep, eq int32
	var bF, er, aX, es, aY, et, eu, ev, aZ, a0, a1, a2, ew, ex, ey, ez int32
	var eA, eB, al, eC, eD, eE, a3, eF, a4, eG, j, i, eH, L, eI, eJ int32
	var eK, eL, eM, eN, am, eO, eP, eQ, eR, an, a5, a6, a7, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, bG, bH, e0, e1, bI, e2, e3, e4, e5, e6, e7 int32
	var e8, ao, e9, fa, fb, bJ, fc, ap, fd, fe, aq, ff, fg, fh, bK, N int32
	var a8, fi, fj, bL, bM, bN, fk, bO, bP, bQ, bR, fl, r, s, t, u int32
	var v, fm, fn, fo, fp, fq, fr, A, fs, ft, fu int32
	ar = 0
	bS = m.G1
	if bS == 2 {
		goto p
	}
	d = l0
	e = l1
	n = l2
	as = l3
	f = l4
	a9 = ar
	ba = ar
q:
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	o = ar
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	at = a9
	c = ba
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	F = at
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	O = F
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	G = O
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	P = G
C:
	cm = m.G1
	bf = 0
	if base.B2i32(cm == bf)|base.B2i32(o == bf) != 0 {
		goto D
	}
	av = c
E:
	cp = m.G1
	if cp == 0 {
		I = P
		B = av
		goto d
	}
	bg = P
	k = av
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	Q = bg
H:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	aI = k
J:
	c7 = m.G1
	if c7 == 0 {
		I = Q
		B = aI
		goto d
	}
	g = Q
	h = aI
a:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	Z = h
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	aa = g
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
	bs = Z
P:
	I = aa
	B = bs
d:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
	bu = d
R:
	aM = bu
	C = I
	D = B
k:
	dJ = m.G1
	if dJ != 0 {
		goto S
	}
	aN = base.B2i32(e&1 == 0)
T:
	dK = m.G1
	if dK == 0 {
		goto U
	}
	ac = aN
	E = n
V:
	dO = m.G1
	if dO == 0 {
		goto W
	}
	J = ac
X:
	dQ = m.G1
	if dQ == 0 {
		goto Y
	}
	ad = J
	ae = E
Z:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 4) != 0 {
		goto aa
	}
	aR = ad
ab:
	dY = m.G1
	if dY == 0 {
		N = aR
		a8 = ae
		goto l
	}
	by = aR
	bz = ae
ac:
	dZ = m.G1
	if dZ == 0 {
		goto ad
	}
	af = by
	ag = bz
ae:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	a4 = af
ag:
	eG = m.G1
	if eG == 0 {
		N = a4
		a8 = ag
		goto l
	}
	j = a4
	i = ag
b:
	eH = m.G1
	if eH != 0 {
		goto ah
	}
	L = f + 4
ai:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(o == 6) != 0 {
		goto aj
	}
	ap = i
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	aq = L
am:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bK = aq
ao:
	N = bK
	a8 = ap
l:
	fi = m.G1
	if fi == 0 {
		goto ap
	}
	bL = N
aq:
	bM = bL
	bN = a8
ar:
	fk = m.G1
	if fk != 0 {
		goto as
	}
	bO = e
	bP = 4
at:
	bQ = bO
	bR = bP
au:
	fl = m.G1
	if fl == 0 {
		goto av
	}
e:
	m.StepsLeft = b
	return
p:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bX
	e = b3
	n = bY
	as = bZ
	f = b0
	a9 = b1
	ba = b2
	goto q
c:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = v
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 28
	m.StepsLeft = b
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	o = ca
	goto s
t:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	at = base.B2i32(bb != 10)
	c = bb
	goto u
v:
	if at != 0 {
		F = base.B2i32(d&c&1 == 0)
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = e
	bQ = n
	bR = 8
	goto au
x:
	if F != 0 {
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ce&1 != 0 {
		goto m
	}
	if c < d {
		aM = d
		C = F
		D = c
		goto k
	}
	if d < c {
		goto aw
	}
	bc = 0
ax:
	I = F
	B = bc
	goto d
m:
	O = base.B2i32(d == 0)
	goto y
aw:
	bc = -1
	goto ax
z:
	if O != 0 {
		g = O
		h = c
		goto a
	}
	bd = d & 3
	if bd != 0 {
		g = bd
		h = c
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	G = cg&31 - 4
	goto A
B:
	switch G {
	case 0:
		bg = G
		k = c
		goto F
	case 1:
	default:
		g = G
		h = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[29]))
	if x != ci {
		g = x
		h = c
		goto a
	}
	if c == 0 {
		g = x
		h = c
		goto a
	}
	if c&3 != 0 {
		g = x
		h = c
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj&31 != 5 {
		g = x
		h = c
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ck = base.B2i32(be != x)
	if be != x {
		g = ck
		h = c
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	au = cl & 4
	if au != 0 {
		g = au
		h = c
		goto a
	}
	P = au
	goto C
D:
	m.StepsLeft = b - 1
	cn = Fn9555(m, d, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = d
		s = n
		t = P
		u = c
		v = 0
		goto c
	}
	av = cn
	goto E
G:
	cr = base.B2i32(k == 0)
	if k == 0 {
		g = cr
		h = k
		goto a
	}
	bh = k & 3
	if bh != 0 {
		g = bh
		h = k
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = base.B2i32(bi&31 != 4)
	if bi&31 != 4 {
		g = cs
		h = k
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aw = ct & 2
	if aw != 0 {
		g = aw
		h = k
		goto a
	}
	Q = aw
	goto H
I:
	ax = 0
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	H = d
	S = k
	ay = ax
	az = ax
az:
	cE = m.G1
	if cE == 2 {
		goto aA
	}
	T = ax
aB:
	cL = m.G1
	bj = 0
	if base.B2i32(cL == bj)|base.B2i32(T == bj) != 0 {
		goto aC
	}
	y = ay
aD:
	cO = m.G1
	if cO != 0 {
		goto aE
	}
	U = base.B2i32(y == 2)
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	aA = H
aH:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	aB = aA
aJ:
	cT = m.G1
	if cT == 0 {
		goto aK
	}
	aC = aB
aL:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
aN:
	cW = m.G1
	if cW == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = 1
	c6 = m.G1
	if c6 == bn {
		r = d
		s = n
		t = Q
		u = k
		v = bn
		goto c
	}
	aI = aH
	goto J
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	H = cA
	S = cD
	ay = cB
	az = cC
	goto az
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aG
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aH = 0
	goto f
aA:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	T = cK
	goto aB
aC:
	m.StepsLeft = b - 1
	cM = Fn7345(m, H, S)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aD = H
		aE = ay
		aF = az
		aG = 0
		goto g
	}
	y = cM
	goto aD
aE:
	U = az
	goto aF
aG:
	if U != 0 {
		aC = H
		goto aL
	}
	bk = 0
	bl = base.B2i32(y&1 == bk)
	if bl != bk {
		aA = bl
		goto aH
	}
	aH = y >> 1
	goto f
aI:
	m.StepsLeft = b - 1
	cR = Fn7346(m, y)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cS = m.G1
	if cS == bm {
		aD = aA
		aE = y
		aF = U
		aG = bm
		goto g
	}
	aB = cR
	goto aJ
aK:
	aH = aB
	goto f
aM:
	m.StepsLeft = b - 1
	Fn4399(m, aC, S, 16851146)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aD = aC
		aE = y
		aF = U
		aG = 2
		goto g
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c9 = m.G1
	if c9 == 2 {
		goto aP
	}
	X = d
	aJ = 135
	aK = 1
	aL = f
aQ:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aR
	}
	bo = 0
aS:
	if base.B2i32(di == 0)|base.B2i32(bo == 0) != 0 {
		goto aT
	}
	bq = X
aU:
	ds = m.G1
	if ds == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dC = m.G1
	if dC == 1 {
		r = d
		s = n
		t = g
		u = h
		v = 2
		goto c
	}
	Z = br
	goto L
aP:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	df = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = de
	aJ = df
	aK = dg
	aL = dh
	goto aQ
aW:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	br = 0
	goto n
aR:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bo = dp
	goto aS
aT:
	bp = 1
	m.StepsLeft = b - 1
	dq = Fn10805(m, X, aJ, aK, aL, bp)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bp {
		goto aW
	}
	bq = dq
	goto aU
aV:
	br = bq
	goto n
M:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = dE
	goto N
O:
	m.StepsLeft = b - 1
	dG = Fn4132(m, Z, d, aa)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		r = d
		s = n
		t = aa
		u = Z
		v = 3
		goto c
	}
	bs = dG
	goto P
Q:
	if 0 <= B {
		aM = d
		C = I
		D = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	bt = f + 8
	*(*int32)(unsafe.Add(a, uint32(bt))) = n
	bu = bt
	goto R
S:
	aN = aM
	goto T
U:
	if aN != 0 {
		aP = n
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dL = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		aP = dL
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aO = dM & 1
	if aO != 0 {
		aP = aO
		goto h
	}
	dN = base.B2i32(ab < e)
	if ab < e {
		bM = dN
		bN = aO
		goto ar
	}
	goto e
h:
	ac = base.B2i32(e == 0)
	E = aP
	goto V
W:
	if ac != 0 {
		j = ac
		i = E
		goto b
	}
	bv = e & 3
	if bv != 0 {
		j = bv
		i = E
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	J = dP&31 - 4
	goto X
Y:
	switch J {
	case 0:
		by = J
		bz = E
		goto ac
	case 1:
	default:
		j = J
		i = E
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bw = *(*int32)(unsafe.Add(a, _consts[29]))
	dR = base.B2i32(q != bw)
	if q != bw {
		j = dR
		i = q
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 0 {
		j = l
		i = q
		goto b
	}
	if l&3 != 0 {
		j = l
		i = q
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if dS&31 != 5 {
		j = l
		i = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dT = base.B2i32(bx != q)
	if bx != q {
		j = l
		i = dT
		goto b
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aQ = dU & 4
	if aQ != 0 {
		j = l
		i = aQ
		goto b
	}
	ad = l
	ae = aQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dW = Fn9555(m, e, ad)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		r = ad
		s = ae
		t = C
		u = D
		v = 4
		goto c
	}
	aR = dW
	goto ab
ad:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d0 = base.B2i32(p == 0)
	if p == 0 {
		j = p
		i = d0
		goto b
	}
	bA = p & 3
	if bA != 0 {
		j = p
		i = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	d1 = base.B2i32(bB&31 != 4)
	if bB&31 != 4 {
		j = p
		i = d1
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aS = d2 & 2
	if aS != 0 {
		j = p
		i = aS
		goto b
	}
	af = p
	ag = aS
	goto ae
af:
	aT = 0
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	K = e
	ai = af
	aU = aT
	aV = aT
aY:
	ed = m.G1
	if ed == 2 {
		goto aZ
	}
	aj = aT
a0:
	ek = m.G1
	bC = 0
	if base.B2i32(ek == bC)|base.B2i32(aj == bC) != 0 {
		goto a1
	}
	z = aU
a2:
	en = m.G1
	if en != 0 {
		goto a3
	}
	ak = base.B2i32(z == 2)
a4:
	eo = m.G1
	if eo == 0 {
		goto a5
	}
	aW = K
a6:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
	aX = aW
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
	aY = aX
ba:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aj == 2) != 0 {
		goto bb
	}
bc:
	ev = m.G1
	if ev == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eF = m.G1
	if eF == 1 {
		r = af
		s = ag
		t = C
		u = D
		v = 5
		goto c
	}
	a4 = a3
	goto ag
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ea = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	K = d9
	ai = ec
	aU = ea
	aV = eb
	goto aY
j:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a2
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a1
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	a3 = 0
	goto i
aZ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aj = ej
	goto a0
a1:
	m.StepsLeft = b - 1
	el = Fn7345(m, K, ai)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		aZ = K
		a0 = aU
		a1 = aV
		a2 = 0
		goto j
	}
	z = el
	goto a2
a3:
	ak = aV
	goto a4
a5:
	if ak != 0 {
		aY = K
		goto ba
	}
	bD = 0
	bE = base.B2i32(z&1 == bD)
	if bE != bD {
		aW = bE
		goto a6
	}
	a3 = z >> 1
	goto i
a7:
	m.StepsLeft = b - 1
	eq = Fn7346(m, z)
	a = m.M
	b = m.StepsLeft
	bF = 1
	er = m.G1
	if er == bF {
		aZ = aW
		a0 = z
		a1 = ak
		a2 = bF
		goto j
	}
	aX = eq
	goto a8
a9:
	a3 = aX
	goto i
bb:
	m.StepsLeft = b - 1
	Fn4399(m, aY, ai, 16851146)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aZ = aY
		a0 = z
		a1 = ak
		a2 = 2
		goto j
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	L = j
	goto ai
aj:
	eJ = m.G1
	if eJ == 2 {
		goto be
	}
	an = e
	a5 = 135
	a6 = 1
	a7 = L
bf:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bg
	}
	bG = 0
bh:
	if base.B2i32(eS == 0)|base.B2i32(bG == 0) != 0 {
		goto bi
	}
	bI = an
bj:
	e2 = m.G1
	if e2 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fc = m.G1
	if fc == 1 {
		r = L
		s = i
		t = C
		u = D
		v = 6
		goto c
	}
	ap = bJ
	goto ak
be:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(am)))
	eP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eO
	a5 = eP
	a6 = eQ
	a7 = eR
	goto bf
bl:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a7
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bJ = 0
	goto o
bg:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bG = eZ
	goto bh
bi:
	bH = 1
	m.StepsLeft = b - 1
	e0 = Fn10805(m, an, a5, a6, a7, bH)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == bH {
		goto bl
	}
	bI = e0
	goto bj
bk:
	bJ = bI
	goto o
al:
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = fe
	goto am
an:
	m.StepsLeft = b - 1
	fg = Fn4132(m, ap, e, aq)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		r = aq
		s = ap
		t = C
		u = D
		v = 7
		goto c
	}
	bK = fg
	goto ao
ap:
	fj = base.B2i32(N <= 0)
	if N <= 0 {
		goto e
	}
	bL = fj
	goto aq
as:
	bO = bN
	bP = bM
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(bR+f))) = bQ
	*(*int32)(unsafe.Add(a, uint32(f+12))) = as
	goto e
}
func Fn4712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dk, dl, dm, dn, do, g, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, bE, ab, x, y, N, bF, aL, bG, O, bH, dz, dA, dB, dC, dD int32
	var dE, dF, e, dG, dH, aM, dI, ac, bI, dJ, aN, C, aO, d, s, ad int32
	var dK, bJ, bK, dL, dM, dN, dO, dP, bL, dQ, dR, ae, bM, dS, dT, dU int32
	var dV, dW, dX, dY, bN, dZ, d0, aP, d1, bO, d2, d3, bP, d4, d5, d6 int32
	var d7, d8, d9, ea, bQ, eb, ec, ed, bR, ee, c, ef, af, eg, eh, ei int32
	var aQ, ej, ek, el, em, en, ag, eo, ep, eq, er, z, ah, bS, aR, es int32
	var et, eu, ev, ew, ex, ey, aS, ez, eA, ai, eB, bT, eC, eD, t, eE int32
	var aT, eF, eG, bU, eH, eI, bV, eJ, bW, bX, bY, eK, eL, eM, eN, eO int32
	var eP, aj, eQ, eR, eS, aU, bZ, eT, b0, P, eU, eV, eW, b1, b2, b3 int32
	var b4, f, Q, A, h, b5, b6, eX, b7, ak, u, eY, b8, eZ, e0, b9 int32
	var e1, e2, ca, cb, al, D, e3, cc, cd, e4, aV, R, E, v, e5, ce int32
	var e6, F, e7, e8, e9, fa, fb, am, fc, fd, fe, ff, aW, cf, cg, ch int32
	var fg, fh, fi, fj, fk, fl, fm, aX, fn, fo, ci, an, aY, fp, cj, ck int32
	var cl, G, H, cm, aZ, ao, cn, fq, co, fr, a0, cp, ap, S, a1, a2 int32
	var T, U, a3, a4, fs, cq, cr, ft, fu, aq, cs, fv, a5, fw, ar, as int32
	var fx, fy, ct, fz, cu, cv, cw, fA, fB, fC, fD, fE, fF, at, fG, fH int32
	var fI, cx, fJ, a6, fK, cy, fL, au, fM, fN, a7, fO, av, aw, fP, fQ int32
	var fR, a8, fS, a9, ax, fT, w, fU, fV, fW, fX, fY, V, fZ, f0, f1 int32
	var f2, f3, ba, bb, cz, cA, cB, f4, f5, f6, f7, f8, f9, ga, bc, gb int32
	var gc, cC, bd, be, gd, cD, cE, cF, cG, I, bf, bg, bh, cH, ge, cI int32
	var gf, bi, cJ, ay, bj, bk, W, bl, gg, cK, cL, gh, gi, az, gj, X int32
	var gk, cM, gl, cN, gm, cO, cP, gn, gp, gq, gr, gs, gt, Y, gu, gv int32
	var gw, cQ, gx, bm, gy, bn, bo, bp, gz, gA, gB, cR, aA, aB, aC, gC int32
	var bq, aD, br, cS, gD, cT, cU, cV, aE, aF, aG, bs, gE, gF, gG, bt int32
	var gH, bu, cW, cX, cY, gI, cZ, Z, J, aH, bv, gJ, gK, gL, c0, aI int32
	var aJ, gM, c1, gN, gO, gP, gQ, gR, K, gS, gT, gU, gV, gW, gX, bw int32
	var bx, by, bz, aa, c2, gY, gZ, g0, g1, g2, g3, g4, c3, g5, g6, bA int32
	var bB, g7, c4, g8, g9, c5, ha, hb, hc, hd, he, hf, hg, L, hh, hi int32
	var hj, c6, hk, c7, hl, c8, c9, hm, hn, da, bC, db, ho, dc, dd, aK int32
	var bD, hp, hq, hr, de, df, dg, dh, di, dj, hs, i, j, k, l, n int32
	var o, p, q, ht, hu, hv, hw, hx, hy, r, hz, hA, hB int32
	B = 0
	dk = m.G1
	if dk == 2 {
		goto o
	}
	bE = l0
	ab = l1
	x = l2
	y = l3
	N = l4
	bF = B
	aL = B
	bG = B
	O = B
	bH = B
p:
	dz = m.G1
	if dz == 2 {
		goto q
	}
	e = B
r:
	dG = m.G1
	if dG == 0 {
		goto s
	}
	C = bE
	aO = ab
	d = bF
	s = bG
	ad = bH
t:
	dK = m.G1
	bJ = 0
	if base.B2i32(dK == bJ)|base.B2i32(e == bJ) != 0 {
		goto u
	}
	c = aL
v:
	ef = m.G1
	if ef != 0 {
		goto w
	}
	af = 2
x:
	eg = m.G1
	if eg == 0 {
		goto y
	}
z:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	b0 = af
B:
	P = b0
g:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	eW = m.G1
	if eW == 0 {
		goto E
	}
	b2 = C
	b3 = P
	b4 = x
	f = O
F:
	Q = b2
	A = b3
	h = b4
	b5 = y
	b6 = N
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto H
	}
	ak = b5
	u = b6
I:
	eY = m.G1
	if eY == 0 {
		goto J
	}
	al = Q
	D = ak
K:
	e3 = m.G1
	if e3 == 0 {
		goto L
	}
	R = al
	E = A
	v = h
M:
	e5 = m.G1
	if R != 0 {
		goto N
	}
	ce = 1
O:
	if ce != 0 {
		goto P
	}
	cy = R
Q:
	fL = m.G1
	if fL != 0 {
		goto R
	}
	au = base.B2i32(E != 1)
S:
	fM = m.G1
	if fM == 0 {
		goto T
	}
	av = au
	aw = E
U:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	a8 = av
W:
	fS = m.G1
	if fS == 0 {
		aA = a8
		aB = aw
		aC = v
		goto d
	}
	a9 = a8
	ax = aw
X:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	bm = a9
Z:
	gy = m.G1
	if gy == 0 {
		aA = bm
		aB = ax
		aC = v
		goto d
	}
	bn = bm
	bo = ax
	bp = v
aa:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	cR = bn
ac:
	aA = cR
	aB = bo
	aC = bp
d:
	gC = m.G1
	if gC == 0 {
		goto ad
	}
	bq = aA
	aD = aB
	br = aC
	cS = D
ae:
	gD = m.G1
	if gD == 0 {
		goto af
	}
	cV = cS
ag:
	aE = bq
	aF = aD
	aG = br
	bs = cV
ah:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
	bt = bs
aj:
	gH = m.G1
	if gH == 0 {
		df = aE
		dg = aF
		dh = aG
		di = bt
		dj = u
		goto ak
	}
	bu = aE
	cW = aF
	cX = aG
	cY = bt
al:
	gI = m.G1
	if gI != 0 {
		goto am
	}
	cZ = bu
an:
	Z = bu
	J = cW
	aH = cX
	bv = cZ
ao:
	gJ = m.G1
	if gJ == 0 {
		goto ap
	}
	aI = bv
	aJ = u
aq:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	c7 = aI
as:
	hl = m.G1
	if hl == 0 {
		goto at
	}
	aK = c7
	bD = aJ
au:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
	de = aK
aw:
	df = Z
	dg = J
	dh = aH
	di = de
	dj = bD
ak:
	hs = m.G1
	if hs == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 40
	do = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	du = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = dp
	ab = dy
	x = dq
	y = dr
	N = ds
	bF = dt
	aL = dv
	bG = du
	O = dw
	bH = dx
	goto p
a:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = q
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = ad
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 40
	m.StepsLeft = b
	return 0
q:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	e = dF
	goto r
s:
	dH = m.G0
	aM = dH - 32
	m.G0 = aM
	dI = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = ac
	bI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bI&8192 != 0 {
		goto ay
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	aN = dJ
az:
	C = aN + 1
	aO = aN
	d = aM
	s = ac
	ad = dI
	goto t
ay:
	aN = int32(uint32(bI)>>15) & 127
	goto az
u:
	bK = 0
	dL = m.G1
	if dL == 2 {
		goto aA
	}
	ae = C
	bM = bK
aB:
	dS = m.G1
	if dS == 2 {
		goto aC
	}
	bN = bK
aD:
	dZ = m.G1
	if dZ == 0 {
		goto aE
	}
	aP = bM
aF:
	d1 = m.G1
	bO = 0
	if base.B2i32(d1 == bO)|base.B2i32(bN == bO) != 0 {
		goto aG
	}
	bP = ae
aH:
	d4 = m.G1
	if d4 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		i = C
		j = aO
		k = x
		l = y
		n = N
		o = aL
		p = O
		q = 0
		goto a
	}
	c = bR
	goto v
aA:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ae = dQ
	bM = dR
	goto aB
aJ:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ae
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aP
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bR = 0
	goto h
aC:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bN = dY
	goto aD
aE:
	d0 = *(*int32)(unsafe.Add(a, _consts[30]))
	aP = d0
	goto aF
aG:
	m.StepsLeft = b - 1
	d2 = Fn3907(m, aP, ae)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aJ
	}
	bP = d2
	goto aH
aI:
	bR = bP
	goto h
w:
	af = aO
	goto x
y:
	switch x {
	case 0:
		P = af
		goto g
	case 1:
		goto aK
	default:
	}
	goto z
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	P = eh
	goto g
A:
	aQ = 0
	ej = m.G1
	if ej == 2 {
		goto aL
	}
	z = x
	ah = y
	bS = aQ
	aR = aQ
aM:
	es = m.G1
	if es == 2 {
		goto aN
	}
	aS = aQ
aO:
	ez = m.G1
	if ez == 0 {
		goto aP
	}
	ai = bS
aQ:
	eB = m.G1
	bT = 0
	if base.B2i32(eB == bT)|base.B2i32(aS == bT) != 0 {
		goto aR
	}
	t = ai
aS:
	eE = m.G1
	if eE != 0 {
		goto aT
	}
	aT = base.B2i32(z <= 0)
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
aW:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aS == 1) != 0 {
		goto aX
	}
aY:
	eI = m.G1
	if eI == 0 {
		goto aZ
	}
e:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = 1
	eT = m.G1
	if eT == bZ {
		i = C
		j = af
		k = x
		l = y
		n = N
		o = c
		p = O
		q = bZ
		goto a
	}
	b0 = aU
	goto B
aL:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	ep = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	z = eo
	ah = er
	bS = ep
	aR = eq
	goto aM
i:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bY
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bX
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	aU = 0
	goto f
aN:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aS = ey
	goto aO
aP:
	eA = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = eA
	goto aQ
aR:
	m.StepsLeft = b - 1
	eC = Fn3907(m, ai, z)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bW = ai
		bX = aR
		bY = 0
		goto i
	}
	t = eC
	goto aS
aT:
	aT = aR
	goto aU
aV:
	if aT != 0 {
		goto e
	}
	if ah == 0 {
		goto e
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3911(m, t, 0, z, ah, t)
	a = m.M
	b = m.StepsLeft
	bU = 1
	eH = m.G1
	if eH == bU {
		bW = t
		bX = aT
		bY = bU
		goto i
	}
	goto aY
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if bV&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bV&-4161537 | z<<15
	aU = t
	goto f
a0:
	aU = t
	goto f
C:
	m.StepsLeft = b - 1
	Fn3924(m, c, 0, P)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = C
		j = P
		k = x
		l = y
		n = N
		o = c
		p = O
		q = 2
		goto a
	}
	goto D
E:
	b1 = 0
	b2 = s + 12
	b3 = b1
	b4 = b1
	f = s + 20
	goto F
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = b7
	u = b7 & 8192
	goto I
J:
	if u == 0 {
		goto a1
	}
	ca = base.B2i32(uint32(h) < uint32(int32(uint32(ak)>>15)&127))
	if uint32(h) < uint32(int32(uint32(ak)>>15)&127) {
		bq = Q
		aD = A
		br = h
		cS = ca
		goto ae
	}
	cb = ca
a2:
	al = base.B2i32(ad != 2)
	D = cb
	goto K
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	eZ = base.B2i32(b8 <= h)
	if b8 <= h {
		cb = eZ
		goto a2
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(e0+A)))
	e1 = base.B2i32(b9 == 2)
	if b9 == 2 {
		aE = Q
		aF = A
		aG = h
		bs = e1
		goto ah
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = Q
	J = A
	aH = h
	bv = e2
	goto ao
L:
	if al != 0 {
		bn = al
		bo = A
		bp = h
		goto aa
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = cc & 8192
	if cd != 0 {
		goto a3
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = e4
a4:
	R = base.B2i32(aV < 2)
	E = aV
	v = cd
	goto M
a3:
	aV = int32(uint32(cc)>>15) & 127
	goto a4
N:
	ce = e5
	goto O
P:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 3) != 0 {
		goto a5
	}
	a6 = R
a6:
	fK = m.G1
	if fK == 0 {
		aA = a6
		aB = E
		aC = v
		goto d
	}
	cy = a6
	goto Q
a5:
	F = 0
	e7 = m.G1
	if e7 == 2 {
		goto a7
	}
	aW = c
	cf = F
	cg = F
	ch = F
a8:
	fg = m.G1
	if fg == 2 {
		goto a9
	}
	aX = F
ba:
	fn = m.G1
	if fn == 0 {
		goto bb
	}
	G = aW
	H = cf
	cm = F
	aZ = cg
	ao = ch
	cn = F
bc:
	fq = m.G1
	if fq == 0 {
		goto bd
	}
	a3 = G
	a4 = H
be:
	fs = m.G1
	cq = 0
	if base.B2i32(fs == cq)|base.B2i32(aX == cq) != 0 {
		goto bf
	}
bg:
	fu = m.G1
	if fu == 0 {
		goto bh
	}
	aq = a3
	cs = a4
bi:
	fv = m.G1
	if fv != 0 {
		goto bj
	}
	a5 = ao + 12
bk:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aX == 1) != 0 {
		goto bl
	}
	ct = aq
bm:
	fz = m.G1
	if fz == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fJ = m.G1
	if fJ == 1 {
		i = R
		j = E
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 3
		goto a
	}
	a6 = cx
	goto a6
a7:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	fd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aW = fc
	cf = fd
	cg = ff
	ch = fe
	goto a8
k:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cw
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aZ
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cx = 0
	goto j
a9:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aX = fm
	goto ba
bb:
	fo = m.G0
	ci = 16
	an = fo - ci
	m.G0 = an
	aY = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aW
	fp = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	cj = *(*int32)(unsafe.Add(a, uint32(fp+ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = ck & 2147418113
	G = cj
	H = cl
	cm = base.B2i32(cl == 858980353)
	aZ = aY
	ao = an
	cn = ck
	goto bc
bd:
	if cm != 0 {
		T = G
		U = H
		goto b
	}
	if H == 1145307137 {
		T = G
		U = H
		goto b
	}
	if cn&2 == 0 {
		goto bo
	}
	ap = G
	S = H
bp:
	if S == 858980353 {
		T = ap
		U = S
		goto b
	}
	a1 = base.B2i32(S == 1145307137)
	if S == 1145307137 {
		T = ap
		U = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if a2 != 0 {
		aq = a2
		cs = a1
		goto bi
	}
	T = a2
	U = a1
b:
	a3 = T
	a4 = U
	goto be
bo:
	co = G
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(co-4)))
	a0 = fr & -4
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cp&2 == 0 {
		co = a0
		goto bq
	}
	ap = a0
	S = cp & 2147418113
	goto bp
bf:
	cr = 0
	m.StepsLeft = b - 1
	Fn10759(m, 16846408, 2, cr)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cu = a3
		cv = a4
		cw = cr
		goto k
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	a5 = cs
	goto bk
bl:
	ar = 1
	as = 0
	m.StepsLeft = b - 1
	fx = Fn10970(m, aZ, aq, ar, a5, as, as, as, as, ar)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == ar {
		cu = aq
		cv = a5
		cw = ar
		goto k
	}
	ct = fx
	goto bm
bn:
	m.G0 = ao + 16
	cx = ct
	goto j
R:
	au = cy
	goto S
T:
	if au != 0 {
		a9 = au
		ax = E
		goto X
	}
	if v != 0 {
		goto br
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a7 = fN
bs:
	fO = *(*int32)(unsafe.Add(a, uint32(a7)))
	av = fO
	aw = a7
	goto U
br:
	a7 = c + 12
	goto bs
V:
	m.StepsLeft = b - 1
	fQ = Fn10971(m, av)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = av
		j = aw
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 4
		goto a
	}
	a8 = fQ
	goto W
Y:
	w = 0
	fU = m.G1
	if fU == 2 {
		goto bt
	}
	ba = w
	bb = w
	cz = w
	cA = w
	cB = w
bu:
	f4 = m.G1
	if f4 == 2 {
		goto bv
	}
	bc = w
bw:
	gb = m.G1
	if gb == 0 {
		goto bx
	}
	cG = w
	I = cz
	bf = cA
	bg = w
	bh = cB
	cH = w
by:
	ge = m.G1
	if ge == 0 {
		goto bz
	}
	bl = I
bA:
	gg = m.G1
	cK = 0
	if base.B2i32(gg == cK)|base.B2i32(bc == cK) != 0 {
		goto bB
	}
bC:
	gi = m.G1
	if gi == 0 {
		goto bD
	}
	az = bl
bE:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bc == 1) != 0 {
		goto bF
	}
	cN = az
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gx = m.G1
	if gx == 1 {
		i = a9
		j = ax
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 5
		goto a
	}
	bm = cQ
	goto Z
bt:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(V)))
	f0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ba = fZ
	bb = f0
	cz = f1
	cA = f3
	cB = f2
	goto bu
m:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = cP
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bf
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	cQ = 0
	goto l
bv:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bc = ga
	goto bw
bx:
	gc = m.G0
	cC = 16
	bd = gc - cC
	m.G0 = bd
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = be
	gd = *(*int32)(unsafe.Add(a, uint32(be+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(gd+cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = cE & 2147418113
	cG = base.B2i32(cF == 858980353)
	I = cD
	bf = be
	bg = cF
	bh = bd
	cH = cE
	goto by
bz:
	if cG != 0 {
		W = I
		goto c
	}
	if bg == 1145307137 {
		W = I
		goto c
	}
	if cH&2 == 0 {
		goto bI
	}
	ay = I
	bj = bg
bJ:
	if bj == 858980353 {
		W = ay
		goto c
	}
	if bj == 1145307137 {
		W = ay
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	if bk != 0 {
		az = bk
		goto bE
	}
	W = bk
c:
	bl = W
	goto bA
bI:
	cI = I
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cI-4)))
	bi = gf & -4
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cJ&2 == 0 {
		cI = bi
		goto bK
	}
	ay = bi
	bj = cJ & 2147418113
	goto bJ
bB:
	cL = 0
	m.StepsLeft = b - 1
	Fn10759(m, 16846408, 2, cL)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		cO = bl
		cP = cL
		goto m
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	X = 0
	m.StepsLeft = b - 1
	gk = Fn10970(m, bf, az, ba, bb, X, X, X, X, X)
	a = m.M
	b = m.StepsLeft
	cM = 1
	gl = m.G1
	if gl == cM {
		cO = az
		cP = cM
		goto m
	}
	cN = gk
	goto bG
bH:
	m.G0 = bh + 16
	cQ = cN
	goto l
ab:
	m.StepsLeft = b - 1
	gA = Fn3927(m, ad, c)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		i = bn
		j = bo
		k = bp
		l = D
		n = u
		o = c
		p = f
		q = 6
		goto a
	}
	cR = gA
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 20
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
af:
	cT = *(*int32)(unsafe.Add(a, uint32(aD+s+12)))
	cU = base.B2i32(cT != 2)
	if cT != 2 {
		bu = bq
		cW = aD
		cX = br
		cY = cU
		goto al
	}
	cV = cU
	goto ag
ai:
	m.StepsLeft = b - 1
	gF = Fn3927(m, c, 2)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		i = aE
		j = aF
		k = aG
		l = bs
		n = u
		o = c
		p = f
		q = 7
		goto a
	}
	bt = gF
	goto aj
am:
	cZ = cY
	goto an
ap:
	gK = *(*int32)(unsafe.Add(a, uint32(J+bv)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gK
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	gL = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d))) = gL
	c0 = d + 12
	aI = c0
	aJ = c0
	goto aq
ar:
	c1 = 0
	gN = m.G1
	if gN == 2 {
		goto bL
	}
	bw = 2274
	bx = aI
	by = 2275
	bz = aJ
	aa = d
	c2 = c1
bM:
	gY = m.G1
	if gY == 2 {
		goto bN
	}
	c3 = c1
bO:
	g5 = m.G1
	if g5 == 0 {
		goto bP
	}
	bB = c2
bQ:
	g7 = m.G1
	c4 = 0
	if base.B2i32(g7 == c4)|base.B2i32(c3 == c4) != 0 {
		goto bR
	}
	c5 = aa
bS:
	ha = m.G1
	if ha == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hk = m.G1
	if hk == 1 {
		i = Z
		j = J
		k = aH
		l = aI
		n = aJ
		o = c
		p = f
		q = 8
		goto a
	}
	c7 = c6
	goto as
bL:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 24
	gR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(K)))
	gT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bw = gS
	bx = gT
	by = gU
	bz = gV
	aa = gW
	c2 = gX
	goto bM
bU:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bB
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 24
	c6 = 0
	goto n
bN:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	c3 = g4
	goto bO
bP:
	g6 = m.G0
	bA = g6 - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = aa
	bB = bA
	goto bQ
bR:
	m.StepsLeft = b - 1
	g8 = Fn5190(m, bw, bx, by, bz, aa)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bU
	}
	c5 = g8
	goto bS
bT:
	m.G0 = bB + 16
	c6 = c5
	goto n
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = base.B2i32(c8 != 10)
	if c9 == 0 {
		goto bV
	}
	dc = c8
	dd = c9
bW:
	aK = dc
	bD = dd
	goto au
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hm&32 != 0 {
		goto bX
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	da = hn
bY:
	bC = 2
	*(*int32)(unsafe.Add(a, uint32(da+J))) = bC
	db = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = db
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC
	dc = bC
	dd = ho
	goto bW
bX:
	da = Z
	goto bY
av:
	m.StepsLeft = b - 1
	hq = Fn3927(m, c, aK)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		i = Z
		j = J
		k = aH
		l = aK
		n = bD
		o = c
		p = f
		q = 9
		goto a
	}
	de = hq
	goto aw
ax:
	Q = df
	A = dg + 4
	h = dh + 1
	b5 = di
	b6 = dj
	goto G
}
func Fn4826(m *base.Module, l0 int32, l1 int32) int32 {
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
	bB = Fn7532(m, c, d)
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
	bG = base.B2i32(G == 19357744)
	if G == 19357744 {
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
	Fn5019(m, q, 19357744)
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
	if W == 19357744 {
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
	Fn5019(m, H, 19357744)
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
	Fn5546(m, c, r)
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
	Fn5546(m, c, J)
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
	Fn5546(m, c, K)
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
	Fn5546(m, c, L)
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
	Fn5020(m, z, 16823849)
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
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = cg
	goto x
y:
	m.StepsLeft = b - 1
	Fn4979(m, ag, 16823812, 0)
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
	cl = *(*int32)(unsafe.Add(a, _consts[32]))
	ah = cl
	goto D
E:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 16785401, 0)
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
	Fn5020(m, A, 16823849)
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
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = ct
	goto M
N:
	m.StepsLeft = b - 1
	Fn4979(m, aG, 16823837, 0)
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
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c5, c6, c7, c8, c9, v, da, db, dc, dd, de, df, dg, dh, di int32
	var ah, ai, S, x, aj, bv, bw, aQ, bx, dj, dk, dl, dm, dn, do, dp int32
	var g, dq, dr, ak, by, bz, al, c, am, ds, an, dt, bA, D, du, dv int32
	var dw, dx, dy, T, dz, dA, dB, dC, dD, E, bB, bC, bD, bE, dE, dF int32
	var dG, dH, dI, dJ, dK, bF, dL, dM, aR, ao, dN, dO, bG, bH, aS, aT int32
	var U, aU, bI, dP, ap, dQ, dR, bJ, bK, aq, ar, dS, bL, dT, bM, dU int32
	var dV, bN, dW, dX, dY, aV, bO, dZ, d0, bP, V, d1, d2, d3, d4, d5 int32
	var d6, d7, W, d8, d9, ea, bQ, eb, bR, bS, h, ec, bT, ed, aW, bU int32
	var z, as, ee, aX, bV, bW, at, bX, bY, au, ef, av, eg, aY, eh, ei int32
	var ej, ek, el, aZ, em, en, eo, a0, aw, bZ, ep, a1, eq, er, es, et int32
	var eu, ev, ew, ex, b0, b1, ey, ez, a2, eA, b2, eB, eC, eD, eE, eF int32
	var eG, a3, eH, eI, eJ, b3, b4, eK, ax, eL, a4, a5, eM, t, a6, a7 int32
	var eN, eO, ay, az, eP, eQ, eR, d, eS, b5, a8, eT, b6, eU, eV, b7 int32
	var eW, y, eX, a9, eY, eZ, e0, e1, e2, F, e3, e4, e5, e6, e7, e8 int32
	var A, aA, ba, bb, b8, b9, e9, fa, fb, fc, fd, fe, ff, ca, fg, fh int32
	var cb, aB, u, fi, cc, cd, fj, ce, bc, bd, be, fk, cf, fl, fm, bf int32
	var fn, fo, fp, bg, fq, fr, fs, ft, fu, fv, fw, G, fx, fy, fz, cg int32
	var fA, ch, fB, aC, fC, ci, fD, fE, fF, fG, fH, bh, fI, fJ, fK, X int32
	var bi, cj, fL, fM, fN, fO, fP, fQ, fR, ck, fS, fT, aD, fU, cl, cm int32
	var fV, fW, cn, fX, co, fY, fZ, f0, f1, f2, f3, bj, f4, f5, f6, cp int32
	var f7, cq, f8, f9, aE, ga, bk, gb, gc, gd, ge, gf, H, gg, gh, gi int32
	var gj, gk, gl, B, aF, bl, aG, cr, cs, gm, gn, gp, gq, gr, gs, gt int32
	var ct, gu, gv, cu, aH, i, gw, cv, cw, gx, cx, bm, bn, bo, gy, cy int32
	var gz, gA, bp, gB, gC, gD, bq, gE, gF, gG, gH, gI, gJ, gK, I, gL int32
	var gM, gN, cz, gO, cA, gP, aI, gQ, cB, gR, gS, gT, gU, gV, br, gW int32
	var gX, gY, Y, bs, cC, gZ, g0, g1, g2, g3, g4, g5, cD, g6, g7, aJ int32
	var g8, cE, cF, g9, ha, cG, hb, cH, hc, hd, he, hf, hg, hh, bt, hi int32
	var hj, hk, cI, hl, aK, hm, hn, ho, cJ, hp, hq, aL, hr, cK, cL, cM int32
	var cN, J, aM, hs, ht, hu, aN, Z, hv, hw, hx, cO, aO, cP, cQ, cR int32
	var cS, cT, cU, aa, ab, ac, hy, cV, hz, cW, cX, bu, hA, hB, hC, cY int32
	var C, K, L, N, O, hD, hE, cZ, c0, hF, hG, hH, hI, hJ, hK, hL int32
	var hM, hN, hO, aP, hP, hQ, hR, hS, hT, hU, hV, c1, hW, hX, hY, c2 int32
	var hZ, h0, h1, h2, h3, h4, h5, c3, h6, h7, h8, h9, ia, ib, ic, id int32
	var j, k, l, n, o, p, q, ie, ig, ih, ii, ij, ik, w, il, im int32
	var in int32
	var c4, io, ip, ad, ae, iq, ir, af, ag, e, f, P, Q, r, s int64
	_, _, _, _ = ed, hX, hZ, id
	R = 0
	c4 = 0
	c5 = m.G1
	if c5 == 2 {
		goto n
	}
	ah = l0
	ai = l1
	S = l2
	x = l3
	aj = l4
	bv = R
	bw = R
	aQ = R
	bx = R
	ad = c4
	ae = c4
o:
	dj = m.G1
	if dj == 2 {
		goto p
	}
	g = R
q:
	dq = m.G1
	if dq == 0 {
		goto r
	}
	al = bv
	c = bw
	am = bx
s:
	ds = m.G1
	if ds == 0 {
		goto t
	}
	an = al
u:
	dt = m.G1
	bA = 0
	if base.B2i32(dt == bA)|base.B2i32(g == bA) != 0 {
		goto v
	}
	bR = am
w:
	bS = an
	h = bR
x:
	ec = m.G1
	if ec == 0 {
		goto y
	}
	z = bS
	as = aQ
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	at = z
	bX = as
	af = ad
	ag = ae
B:
	bY = S
	au = bX
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto D
	}
	av = bY
E:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	ax = av
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	a5 = au
I:
	eM = m.G1
	if eM == 0 {
		C = ax
		K = x
		L = at
		N = c
		O = a5
		P = af
		Q = ag
		goto b
	}
	t = ax
	a6 = at
	a7 = a5
	e = af
	f = ag
d:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	ay = a6
	az = a7
K:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	d = ay
M:
	eS = m.G1
	if eS == 0 {
		goto N
	}
	a8 = az
O:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
	b7 = a8
Q:
	eW = m.G1
	if eW != 0 {
		goto R
	}
	y = c + 16
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	ch = x
U:
	fB = m.G1
	if fB != 0 {
		goto V
	}
	aC = c + 16
W:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	cq = aC
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	aE = cq
aa:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	cA = aE
ac:
	gP = m.G1
	if gP != 0 {
		goto ad
	}
	aI = c + 16
ae:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	aK = aI
ag:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
	cJ = t
ai:
	hp = m.G1
	if hp == 0 {
		goto aj
	}
	aL = cJ
ak:
	hr = m.G1
	if hr == 0 {
		goto al
	}
	cK = c
	cL = y
am:
	cM = aL
	cN = aK
	J = cK
	aM = cL
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs == 0 {
		goto ao
	}
	aN = cM
	Z = cN
ap:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(g == 9) != 0 {
		goto aq
	}
ar:
	hx = m.G1
	if hx == 0 {
		goto as
	}
	cR = aN
	cS = J
	cT = aM
at:
	cU = cR
	aa = Z
	ab = cS
	ac = cT
au:
	hy = m.G1
	if hy == 0 {
		goto av
	}
	bu = cU
aw:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(g == 10) != 0 {
		goto ax
	}
	cY = bu
ay:
	C = cY
	K = aa
	L = d
	N = ab
	O = ac
	P = e
	Q = f
b:
	hD = m.G1
	hE = m.G1
	if hE != 0 {
		goto az
	}
	cZ = base.B2i32(ah == 0)
aA:
	if cZ != 0 {
		goto aB
	}
	c0 = 1
aC:
	if c0 != 0 {
		goto aD
	}
aE:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 12) != 0 {
		goto aF
	}
aG:
	ic = m.G1
	if ic == 0 {
		goto aH
	}
	m.StepsLeft = b
	return
n:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 52
	c9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	db = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	de = *(*int32)(unsafe.Add(a, uint32(v)+20))
	df = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+32))
	io = *(*int64)(unsafe.Add(a, uint32(v)+36))
	ip = *(*int64)(unsafe.Add(a, uint32(v)+44))
	di = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ah = da
	ai = di
	S = db
	x = dc
	aj = dd
	bv = de
	bw = df
	aQ = dg
	bx = dh
	ad = io
	ae = ip
	goto o
a:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = q
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(w)+44)) = s
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 52
	m.StepsLeft = b
	return
p:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	g = dp
	goto q
r:
	dr = m.G0
	ak = dr - 272
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 0
	by = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = by
	bz = 0
	al = base.B2i32(by == bz)
	c = ak
	am = bz
	goto s
t:
	if al != 0 {
		bS = al
		h = am
		goto x
	}
	an = c + 12
	goto u
v:
	D = 0
	du = m.G1
	if du == 2 {
		goto aI
	}
	E = an
	bB = D
	bC = D
	bD = D
	bE = D
aJ:
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	bF = D
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
	aS = bB
	aT = bC
	U = bD
	aU = bE
	bI = D
aN:
	dP = m.G1
	if dP == 0 {
		goto aO
	}
	aq = aS
	ar = aT
aP:
	dS = m.G1
	if ar != 0 {
		goto aQ
	}
	bL = 1
aR:
	if bL != 0 {
		goto aS
	}
aT:
	dX = m.G1
	if dX == 0 {
		goto aU
	}
	bP = U
aV:
	V = bP
c:
	d1 = m.G1
	if d1 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eb = m.G1
	if eb == 1 {
		j = S
		k = x
		l = an
		n = c
		o = aQ
		p = am
		r = ad
		s = ae
		q = 0
		goto a
	}
	bR = bQ
	goto w
aI:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	dA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	E = dz
	bB = dD
	bC = dC
	bD = dA
	bE = dB
	goto aJ
aX:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(W))) = E
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aU
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	bQ = 0
	goto e
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bF = dK
	goto aL
aM:
	dM = m.G0
	aR = dM - 16
	m.G0 = aR
	ao = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ao
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	dO = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	bG = dN + dO<<2
	bH = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	aS = bH
	aT = bG
	U = 0
	aU = aR
	bI = base.B2i32(uint32(bG) <= uint32(bH))
	goto aN
aO:
	if bI == 0 {
		goto aY
	}
aZ:
	if E == 0 {
		V = U
		goto c
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	V = bK
	goto c
a0:
	aq = ap
	ar = base.B2i32(E == 0)
	goto aP
aY:
	ap = aS
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if dR&128 == 0 {
		goto a0
	}
	bJ = ap + 28
	if uint32(bJ) < uint32(aT) {
		ap = bJ
		goto a1
	}
	goto aZ
aQ:
	bL = dS
	goto aR
aS:
	dT = m.G1
	bM = 0
	if base.B2i32(dT == bM)|base.B2i32(bF == bM) != 0 {
		goto a2
	}
	bN = ar
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
a5:
	goto aT
a2:
	m.StepsLeft = b - 1
	dU = Fn11314(m, aq)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aX
	}
	bN = dU
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(E))) = bN
	goto a5
aU:
	dY = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	m.StepsLeft = b - 1
	aV = Fn7048(m, dY)
	a = m.M
	b = m.StepsLeft
	if aV == 2 {
		V = U
		goto c
	}
	bO = aV + 16
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if dZ&32 == 0 {
		V = bO
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = d0
	goto aV
aW:
	m.G0 = aU + 16
	bQ = V
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	bT = *(*int32)(unsafe.Add(a, _consts[24]))
	ed = 20111964
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	if aW != 0 {
		goto a6
	}
	bU = 1
a7:
	*(*int32)(unsafe.Add(a, _consts[33])) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bT
	z = bT
	as = aW
	goto z
a6:
	bU = aW
	goto a7
A:
	if as == 0 {
		goto a8
	}
	if z != 0 {
		goto a9
	}
	bW = z
ba:
	iq = *(*int64)(unsafe.Add(a, _consts[34]))
	ir = *(*int64)(unsafe.Add(a, _consts[35]))
	at = bW
	bX = 100
	af = iq
	ag = ir
	goto B
a8:
	*(*int32)(unsafe.Add(a, _consts[36])) = z
	t = S
	a6 = z
	a7 = as
	e = ad
	f = ae
	goto d
a9:
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	bV = base.B2i32(aX == z)
	if aX == z {
		t = S
		a6 = bV
		a7 = aX
		e = ad
		f = ae
		goto d
	}
	bW = bV
	goto ba
D:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	av = c + 16
	goto E
F:
	aY = 0
	eh = m.G1
	if eh == 2 {
		goto bb
	}
	a0 = av
	aw = aY
	bZ = aY
bc:
	ep = m.G1
	if ep != 0 {
		goto bd
	}
	a1 = 0
be:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto bf
	}
	b0 = aY
bg:
	if base.B2i32(eq == 0)|base.B2i32(b0 == 0) != 0 {
		goto bh
	}
	a2 = aw
bi:
	eA = m.G1
	if eA == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b4 = 1
	eK = m.G1
	if eK == b4 {
		j = av
		k = x
		l = at
		n = c
		o = au
		p = h
		r = af
		s = ag
		q = b4
		goto a
	}
	ax = b3
	goto G
bk:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = b1
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a1
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	b3 = 0
	goto f
bb:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aZ)))
	en = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a0 = em
	aw = en
	bZ = eo
	goto bc
bd:
	a1 = bZ
	goto be
bf:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	b0 = ex
	goto bg
bh:
	b1 = 0
	m.StepsLeft = b - 1
	ey = Fn12370(m, 20056516, b1, a0, aw)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bk
	}
	a2 = ey
	goto bi
bj:
	if a2 != 0 {
		goto bl
	}
	b2 = a1
bm:
	b3 = b2
	goto f
bl:
	*(*int32)(unsafe.Add(a, _consts[37])) = a2
	b2 = -1
	goto bm
H:
	a4 = au - 1
	if a4 != 0 {
		bY = ax
		au = a4
		goto C
	}
	a5 = a4
	goto I
J:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = eO
	az = c + 8
	goto K
L:
	m.StepsLeft = b - 1
	eQ = Fn5008(m, h, ay, az)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = t
		k = x
		l = ay
		n = c
		o = az
		p = h
		r = e
		s = f
		q = 2
		goto a
	}
	d = eQ
	goto M
N:
	b5 = base.B2i32(d == 0)
	if d == 0 {
		C = t
		K = x
		L = d
		N = c
		O = b5
		P = e
		Q = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	a8 = b5
	goto O
P:
	b6 = 1
	m.StepsLeft = b - 1
	eU = Fn12575(m, 16989315, 6, b6, d)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == b6 {
		j = t
		k = x
		l = d
		n = c
		o = a8
		p = h
		r = e
		s = f
		q = 3
		goto a
	}
	b7 = eU
	goto Q
R:
	y = b7
	goto S
T:
	a9 = 0
	eY = m.G1
	if eY == 2 {
		goto bn
	}
	A = y
	aA = 256
	ba = x
	bb = aj
	b8 = a9
	b9 = a9
bo:
	e9 = m.G1
	if e9 == 2 {
		goto bp
	}
	ca = a9
bq:
	fg = m.G1
	if fg == 0 {
		goto br
	}
	aB = b8
	u = b9
bs:
	fi = m.G1
	if fi == 0 {
		goto bt
	}
	bd = aA
	be = aB
bu:
	fk = m.G1
	cf = 0
	if base.B2i32(fk == cf)|base.B2i32(ca == cf) != 0 {
		goto bv
	}
	bf = be
bw:
	fn = m.G1
	if fn == 0 {
		goto bx
	}
by:
	bg = bf
g:
	fq = m.G1
	if fq == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fA = m.G1
	if fA == 1 {
		j = t
		k = x
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 4
		goto a
	}
	ch = cg
	goto U
bn:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 24
	e2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)))
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	A = e3
	aA = e4
	ba = e5
	bb = e6
	b8 = e8
	b9 = e7
	goto bo
bA:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = be
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 24
	cg = 0
	goto h
bp:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	ca = ff
	goto bq
br:
	fh = m.G0
	cb = fh - 32
	m.G0 = cb
	aB = base.B2i32(A == 0)
	u = cb
	goto bs
bt:
	if aB == 0 {
		goto bB
	}
	cd = aB
bC:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = A
	fj = 520
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 4382
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = ce
	if A != 0 {
		goto bD
	}
	bc = ce
bE:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bc
	bd = u + 4
	be = cd
	goto bu
bB:
	cc = -1
	if aA <= 0 {
		bg = cc
		goto g
	}
	cd = cc
	goto bC
bD:
	bc = aA - 1
	goto bE
bv:
	m.StepsLeft = b - 1
	fl = Fn9299(m, bd, ba, bb)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bA
	}
	bf = fl
	goto bw
bx:
	if A == 0 {
		bg = bf
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(fp)
	goto by
bz:
	m.G0 = u + 32
	cg = bg
	goto h
V:
	aC = ch
	goto W
X:
	ci = 0
	fD = m.G1
	if fD == 2 {
		goto bF
	}
	X = aC
	bi = d
	cj = ci
bG:
	fL = m.G1
	if fL == 2 {
		goto bH
	}
	ck = ci
bI:
	fS = m.G1
	if fS == 0 {
		goto bJ
	}
	aD = cj
bK:
	fU = m.G1
	cl = 0
	if base.B2i32(fU == cl)|base.B2i32(ck == cl) != 0 {
		goto bL
	}
	cn = X
bM:
	fX = m.G1
	if fX == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f7 = m.G1
	if f7 == 1 {
		j = t
		k = aC
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 5
		goto a
	}
	cq = cp
	goto Y
bF:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 12
	fH = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(bh)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	X = fI
	bi = fJ
	cj = fK
	goto bG
bO:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = X
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aD
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	cp = 0
	goto i
bH:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ck = fR
	goto bI
bJ:
	m.StepsLeft = b - 1
	fT = Fn12614(m, X)
	a = m.M
	b = m.StepsLeft
	aD = fT
	goto bK
bL:
	cm = 1
	m.StepsLeft = b - 1
	fV = Fn12575(m, X, cm, aD, bi)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == cm {
		goto bO
	}
	cn = fV
	goto bM
bN:
	if cn != aD {
		goto bP
	}
	co = 0
bQ:
	cp = co
	goto i
bP:
	co = -1
	goto bQ
Z:
	f9 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c))) = f9
	aE = c + 16
	goto aa
ab:
	bk = 0
	gb = m.G1
	if gb == 2 {
		goto bR
	}
	B = aE
	aF = 256
	bl = 17014622
	aG = c
	cr = bk
	cs = bk
bS:
	gm = m.G1
	if gm == 2 {
		goto bT
	}
	ct = bk
bU:
	gu = m.G1
	if gu == 0 {
		goto bV
	}
	aH = cr
	i = cs
bW:
	gw = m.G1
	if gw == 0 {
		goto bX
	}
	bn = aF
	bo = aH
bY:
	gy = m.G1
	cy = 0
	if base.B2i32(gy == cy)|base.B2i32(ct == cy) != 0 {
		goto bZ
	}
	bp = bo
b0:
	gB = m.G1
	if gB == 0 {
		goto b1
	}
b2:
	bq = bp
j:
	gE = m.G1
	if gE == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gO = m.G1
	if gO == 1 {
		j = t
		k = aE
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 6
		goto a
	}
	cA = cz
	goto ac
bR:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 24
	gf = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	gh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(H)+20))
	B = gg
	aF = gh
	bl = gi
	aG = gj
	cr = gl
	cs = gk
	goto bS
b4:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(I))) = B
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bo
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 24
	cz = 0
	goto k
bT:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ct = gt
	goto bU
bV:
	gv = m.G0
	cu = gv - 32
	m.G0 = cu
	aH = base.B2i32(B == 0)
	i = cu
	goto bW
bX:
	if aH == 0 {
		goto b5
	}
	cw = aH
b6:
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	gx = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(gx)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4382
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cx
	if B != 0 {
		goto b7
	}
	bm = cx
b8:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bm
	bn = i + 4
	bo = cw
	goto bY
b5:
	cv = -1
	if aF <= 0 {
		bq = cv
		goto j
	}
	cw = cv
	goto b6
b7:
	bm = aF - 1
	goto b8
bZ:
	m.StepsLeft = b - 1
	gz = Fn9299(m, bn, bl, aG)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto b4
	}
	bp = gz
	goto b0
b1:
	if B == 0 {
		bq = bp
		goto j
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(gC))) = uint8(gD)
	goto b2
b3:
	m.G0 = i + 32
	cz = bq
	goto k
ad:
	aI = cA
	goto ae
af:
	cB = 0
	gR = m.G1
	if gR == 2 {
		goto b9
	}
	Y = aI
	bs = d
	cC = cB
ca:
	gZ = m.G1
	if gZ == 2 {
		goto cb
	}
	cD = cB
cc:
	g6 = m.G1
	if g6 == 0 {
		goto cd
	}
	aJ = cC
ce:
	g8 = m.G1
	cE = 0
	if base.B2i32(g8 == cE)|base.B2i32(cD == cE) != 0 {
		goto cf
	}
	cG = Y
cg:
	hb = m.G1
	if hb == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hl = m.G1
	if hl == 1 {
		j = t
		k = aI
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 7
		goto a
	}
	aK = cI
	goto ag
b9:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	gX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(br)+8))
	Y = gW
	bs = gX
	cC = gY
	goto ca
ci:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Y
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aJ
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	cI = 0
	goto l
cb:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cD = g5
	goto cc
cd:
	m.StepsLeft = b - 1
	g7 = Fn12614(m, Y)
	a = m.M
	b = m.StepsLeft
	aJ = g7
	goto ce
cf:
	cF = 1
	m.StepsLeft = b - 1
	g9 = Fn12575(m, Y, cF, aJ, bs)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cF {
		goto ci
	}
	cG = g9
	goto cg
ch:
	if cG != aJ {
		goto cj
	}
	cH = 0
ck:
	cI = cH
	goto l
cj:
	cH = -1
	goto ck
ah:
	m.StepsLeft = b - 1
	hn = Fn11371(m, t, d)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		j = t
		k = aK
		l = d
		n = c
		o = y
		p = h
		r = e
		s = f
		q = 8
		goto a
	}
	cJ = hn
	goto ai
aj:
	hq = *(*int32)(unsafe.Add(a, _consts[39]))
	aL = base.B2i32(hq <= 0)
	goto ak
al:
	if aL != 0 {
		cU = aL
		aa = aK
		ab = c
		ac = y
		goto au
	}
	cK = 20109680
	cL = 0
	goto am
ao:
	ht = *(*int32)(unsafe.Add(a, uint32(J)))
	hu = *(*int32)(unsafe.Add(a, uint32(J+4)))
	aN = hu
	Z = ht
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, d, aN)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		j = aN
		k = Z
		l = d
		n = J
		o = aM
		p = h
		r = e
		s = f
		q = 9
		goto a
	}
	goto ar
as:
	cO = J + 8
	aO = aM + 1
	cP = *(*int32)(unsafe.Add(a, _consts[39]))
	cQ = base.B2i32(aO < cP)
	if aO < cP {
		cM = cQ
		cN = Z
		J = cO
		aM = aO
		goto an
	}
	cR = cQ
	cS = cO
	cT = aO
	goto at
av:
	cV = *(*int32)(unsafe.Add(a, _consts[40]))
	hz = base.B2i32(d == cV)
	if d == cV {
		C = hz
		K = aa
		L = d
		N = ab
		O = ac
		P = e
		Q = f
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, _consts[41]))
	cX = base.B2i32(d == cW)
	if d == cW {
		C = cX
		K = aa
		L = d
		N = ab
		O = ac
		P = e
		Q = f
		goto b
	}
	bu = cX
	goto aw
ax:
	m.StepsLeft = b - 1
	hB = Fn12564(m, d)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		j = bu
		k = aa
		l = d
		n = ab
		o = ac
		p = h
		r = e
		s = f
		q = 10
		goto a
	}
	cY = hB
	goto ay
az:
	cZ = C
	goto aA
aB:
	c0 = hD
	goto aC
aD:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(g == 11) != 0 {
		goto cl
	}
cm:
	goto aE
cl:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		j = C
		k = K
		l = L
		n = N
		o = O
		p = h
		r = P
		s = Q
		q = 11
		goto a
	}
	goto cm
aF:
	hI = m.G1
	if hI == 2 {
		goto cn
	}
	aP = ai
co:
	hP = m.G1
	if hP == 2 {
		goto cp
	}
	c1 = 0
cq:
	hW = m.G1
	if hW == 0 {
		goto cr
	}
cs:
	hY = m.G1
	c2 = 0
	if base.B2i32(hY == c2)|base.B2i32(c1 == c2) != 0 {
		goto ct
	}
m:
	ib = m.G1
	if ib == 1 {
		j = C
		k = K
		l = L
		n = N
		o = O
		p = h
		r = P
		s = Q
		q = 12
		goto a
	}
	goto aG
cn:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	aP = hO
	goto co
cu:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + c3
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = aP
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + c3
	goto m
cp:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	c1 = hV
	goto cq
cr:
	m.StepsLeft = b - 1
	hX = Fn12324(m, aP, 0)
	a = m.M
	b = m.StepsLeft
	goto cs
ct:
	m.StepsLeft = b - 1
	hZ = Fn12323(m, aP)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		goto cu
	}
	goto m
aH:
	m.StepsLeft = b - 1
	id = Fn12324(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5177(m *base.Module, l0 int32, l1 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 10
	s = v + 8
	c = v
	d = aD
	goto s
t:
	m.StepsLeft = b - 1
	bP = Fn5178(m, D, p, s)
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
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ce = Fn9434(m, I, J)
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
	ci = Fn7552(m, af, ae, ab)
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
	cx = Fn5179(m, L, p)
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
	cK = *(*int32)(unsafe.Add(a, _consts[42]))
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
	cM = Fn7537(m, t, Q)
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
	cS = *(*int32)(unsafe.Add(a, _consts[43]))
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
	c9 = Fn10580(m, T, am, 2)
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
	dt = Fn7529(m, e)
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
	dw = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn10596(m, Y)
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
	dQ = Fn10600(m, Y, aq, ar)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, Z, 16800847, 0)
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
	ea = *(*int32)(unsafe.Add(a, _consts[32]))
	aa = ea
	goto au
av:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 16898826, 0)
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
	ef = *(*int32)(unsafe.Add(a, _consts[5]))
	az = ef
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4979(m, az, 16808962, 0)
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
func Fn5372(m *base.Module, l0 int32, l1 int32) int32 {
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
	var gr, gs, gt, gu, N, gv, gw, gx, gy, gz, gA, gB, bP, O, bQ, bR int32
	var db, dc, dd, gC, gD, gE, gF, gG, gH, gI, de, gJ, bS, bT, gK, df int32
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
	d9 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	ec = Fn9884(m, 16857542, 7)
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
	*(*int32)(unsafe.Add(a, _consts[44])) = bu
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
	ey = Fn10787(m, aI, bw, bx, by, bz, cs)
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
	e5 = Fn7561(m, I, 5, 16861676, 3377)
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
	fs = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d = fr
	cH = fu
	cI = ft
	ag = fs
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
	fG = Fn4504(m, d)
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
	m.StepsLeft = b - 1
	aQ = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if aQ == j {
		J = d
		S = aQ
		T = j
		U = ag
		goto d
	}
	m.StepsLeft = b - 1
	cN = Fn4566(m)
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
	fL = Fn9433(m, d)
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
	fO = Fn4511(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn4511(m, ah)
	a = m.M
	b = m.StepsLeft
	aR = fP
	aS = fO
	goto bj
bk:
	m.StepsLeft = b - 1
	fR = Fn9458(m, d, aS, aR)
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
	fU = Fn5338(m, J)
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
	fX = Fn9465(m, aT)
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
	gf = Fn4504(m, aV)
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
	gi = *(*int32)(unsafe.Add(a, _consts[45]))
	if gi <= c2 {
		aq = 0
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[46])))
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
	bQ = 1
	bR = B
	db = a4
	dc = a4
	dd = a4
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
	bQ = gw
	bR = gx
	db = gy
	dc = gz
	dd = gA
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
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bR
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
		a7 = base.B2i32(bQ == 0)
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
	gR = Fn4547(m, D, O, bR)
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
	hb = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = hb
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4979(m, bf, 16907560, f)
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
	bm = 16959656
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
	hA = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	hB = Fn4500(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = hB
	cf = hA
	goto b9
ca:
	m.StepsLeft = b - 1
	hD = Fn9443(m, cf, bm, cc, ce)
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
	ia = *(*int32)(unsafe.Add(a, _consts[29]))
	cj = ia
	goto cj
ck:
	m.StepsLeft = b - 1
	ic = Fn9412(m, cj, bq, ch, ci)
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
func Fn6857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bN, bO, bP, bQ, bR, d, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, z, F, h, S, a5, a6, G, a7, v, A, w, x, b4 int32
	var b5, b6, b7, b8, b9, ca, f, cb, cc, a8, cd, ce, L, c, N, cf int32
	var cg, a9, aC, ch, ci, cj, ck, cl, aD, cm, cn, co, aE, ba, bb, cp int32
	var cq, cr, cs, ct, cu, cv, aF, cw, aG, cx, cy, cz, af, ag, aH, cA int32
	var bc, cB, cC, T, cD, cE, cF, bd, be, cG, cH, bf, cI, cJ, bg, bh int32
	var cK, cL, cM, cN, cO, cP, aI, cQ, cR, cS, bi, cT, ah, cU, U, cV int32
	var cW, cX, cY, cZ, H, c0, c1, c2, c3, c4, c5, c6, aJ, ai, O, aj int32
	var ak, bj, bk, c7, c8, c9, da, db, dc, dd, P, de, df, bl, dg, V int32
	var aK, dh, bm, di, dj, B, dk, al, dl, dm, Q, dn, do, bn, dp, W int32
	var dq, dr, ds, dt, du, dv, bo, bp, dw, dx, dy, dz, X, Y, Z, aa int32
	var dA, dB, dC, dD, dE, dF, I, dG, dH, dI, bq, br, dJ, C, dK, bs int32
	var dL, dM, am, aL, an, dN, bt, dO, dP, R, dQ, bu, bv, aM, bw, aN int32
	var aO, aP, dR, dS, dT, y, g, D, bx, J, dU, ao, dV, dW, dX, aQ int32
	var dY, by, ap, ab, dZ, d0, d1, K, d2, d3, d4, E, d5, d6, aR, d7 int32
	var bz, d8, aq, ar, as, ac, d9, bA, ea, eb, ad, ec, bB, aS, bC, at int32
	var aT, aU, ed, aV, aW, ee, ef, aX, eg, eh, bD, bE, bF, bG, aY, aZ int32
	var a0, ei, bH, ej, bI, au, av, aw, ax, ay, a1, ek, el, em, ae, en int32
	var a2, a3, eo, ep, az, aA, a4, bJ, eq, bK, bL, er, es, aB, et, bM int32
	var eu, i, j, k, l, n, o, p, q, r, s, t, ev, ew, ex, ey int32
	var ez, eA, e, eB, eC, eD int32
	_, _ = cH, dx
	u = 0
	bN = m.G1
	if bN == 2 {
		goto i
	}
	z = l0
	F = l1
	h = l2
	S = l3
	a5 = u
	a6 = u
	G = u
	a7 = u
	v = u
	A = u
	w = u
	x = u
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	f = u
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	L = a5
	c = a6
	N = a7
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
p:
	cg = m.G1
	a9 = 0
	if base.B2i32(cg == a9)|base.B2i32(f == a9) != 0 {
		goto q
	}
	ah = S
r:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	C = ah
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	am = h
	aL = L
	an = N
v:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	R = am
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	aN = F
	aO = aL
	aP = an
z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	dT = m.G1
	if dT == 0 {
		goto b
	}
	y = aN
	g = R
	D = C
	bx = aO
	J = aP
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	ao = bx
E:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aQ = ao
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	ap = aQ
	ab = G
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	K = A
K:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
	E = ap
M:
	d5 = m.G1
	if d5 == 0 {
		goto N
	}
	aq = ab
	ar = v
	as = w
	ac = x
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
	ad = aq
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	at = ad
	aT = ar
	aU = as
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	aW = at
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto V
	}
W:
	aX = aW
d:
	eg = m.G1
	if eg != 0 {
		goto X
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = eh + 1
Y:
	bE = aX
	bF = aT
	bG = K
	aY = aU
	aZ = ac
	a0 = bD
Z:
	ei = m.G1
	if ei == 0 {
		goto aa
	}
	av = a0
	aw = bE
	ax = J
	ay = bF
	a1 = bG
ab:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 8) != 0 {
		goto ac
	}
	ae = ax
ad:
	en = m.G1
	if en == 0 {
		goto ae
	}
	az = y
	aA = g
	a4 = D
	bJ = av
af:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
	aB = aA
ah:
	et = m.G1
	if et == 0 {
		goto ai
	}
b:
	eu = m.G1
	if eu == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
i:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 48
	bR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = bS
	F = b3
	h = bT
	S = bU
	a5 = bV
	a6 = bW
	G = bX
	a7 = bY
	v = bZ
	A = b0
	w = b1
	x = b2
	goto j
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = t
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 48
	m.StepsLeft = b
	return
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = ca
	goto l
m:
	cc = m.G0
	a8 = cc + -64
	m.G0 = a8
	cd = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ce = *(*int32)(unsafe.Add(a, uint32(h+32)))
	L = ce
	c = a8
	N = cd
	goto n
o:
	if L != 0 {
		y = F
		g = h
		D = S
		bx = L
		J = N
		goto C
	}
	if S != 0 {
		goto b
	}
	goto p
q:
	aC = 0
	ch = m.G1
	if ch == 2 {
		goto al
	}
	aE = h
	ba = aC
	bb = aC
am:
	cp = m.G1
	if cp == 2 {
		goto an
	}
	aF = aC
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	af = aE
	ag = ba
	aH = bb
aq:
	cA = m.G1
	bc = 0
	if base.B2i32(cA == bc)|base.B2i32(aF == bc) != 0 {
		goto ar
	}
	T = af
as:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto at
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	bd = cF & 48
au:
	if bd != 0 {
		goto av
	}
	be = 1
aw:
	if be != 0 {
		goto ax
	}
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		i = F
		j = h
		k = S
		l = L
		n = G
		o = N
		p = v
		q = A
		r = w
		s = x
		t = 0
		goto a
	}
	ah = bi
	goto r
al:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aD)))
	cn = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = cm
	ba = co
	bb = cn
	goto am
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bh
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	bi = 0
	goto e
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aF = cv
	goto ao
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	cx = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cy = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	af = cz
	ag = cx
	aH = cy
	goto aq
ar:
	m.StepsLeft = b - 1
	cB = Fn9603(m, ag, aH, af)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		bg = af
		bh = 0
		goto f
	}
	T = cB
	goto as
at:
	bd = ag
	goto au
av:
	be = cD
	goto aw
ax:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(aF == 1) != 0 {
		goto aA
	}
aB:
	goto ay
aA:
	m.StepsLeft = b - 1
	cH = Fn9432(m, T)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cI = m.G1
	if cI == bf {
		bg = T
		bh = bf
		goto f
	}
	goto aB
az:
	bi = T
	goto e
s:
	U = 0
	cV = m.G1
	if cV == 2 {
		goto aC
	}
	aJ = z
	ai = ah
	O = N
	aj = U
	ak = U
	bj = U
	bk = U
aD:
	c7 = m.G1
	if c7 == 2 {
		goto aE
	}
	P = U
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	V = bj
	aK = bk
aH:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(P == bm) != 0 {
		goto aI
	}
	B = aj
aJ:
	dk = m.G1
	if dk != 0 {
		goto aK
	}
	al = base.B2i32(B != 2)
aL:
	dl = m.G1
	if dl == 0 {
		goto aM
	}
	Q = al
aN:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(P == 1) != 0 {
		goto aO
	}
	W = O
aP:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(P == 2) != 0 {
		goto aQ
	}
aR:
	ds = m.G1
	if ds == 0 {
		goto aS
	}
aT:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(P == 3) != 0 {
		goto aU
	}
aV:
	dv = m.G1
	if dv == 0 {
		goto g
	}
	bo = Q
	bp = W
aW:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(P == 4) != 0 {
		goto aX
	}
g:
	dz = m.G1
	if dz == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = 1
	dJ = m.G1
	if dJ == br {
		i = F
		j = h
		k = ah
		l = L
		n = G
		o = N
		p = v
		q = A
		r = w
		s = x
		t = br
		goto a
	}
	C = bq
	goto t
aC:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aJ = c0
	ai = c6
	O = c1
	aj = c2
	ak = c3
	bj = c4
	bk = c5
	goto aD
c:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aa
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aK
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	bq = 0
	goto h
aE:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	P = dd
	goto aF
aG:
	df = m.G0
	bl = df - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	dg = Fn5207(m)
	a = m.M
	b = m.StepsLeft
	V = bl
	aK = dg
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn8705(m, ai, O, aj, ak)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		X = ai
		Y = O
		Z = aj
		aa = 0
		goto c
	}
	B = di
	goto aJ
aK:
	al = ai
	goto aL
aM:
	if al != 0 {
		bo = al
		bp = O
		goto aW
	}
	m.StepsLeft = b - 1
	dm = Fn5207(m)
	a = m.M
	b = m.StepsLeft
	Q = dm
	goto aN
aO:
	m.StepsLeft = b - 1
	do = Fn10584(m, Q, 3601)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dp = m.G1
	if dp == bn {
		X = Q
		Y = O
		Z = B
		aa = bn
		goto c
	}
	W = do
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5208(m, aK)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		X = Q
		Y = W
		Z = B
		aa = 2
		goto c
	}
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6681(m, aJ, ak, 16998838, V)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		X = Q
		Y = W
		Z = B
		aa = 3
		goto c
	}
	goto aV
aX:
	m.StepsLeft = b - 1
	dx = Fn8256(m, B)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		X = bo
		Y = bp
		Z = B
		aa = 4
		goto c
	}
	goto g
aY:
	m.G0 = V + 16
	bq = B
	goto h
u:
	bs = h + 20
	dL = *(*int32)(unsafe.Add(a, uint32(bs)))
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	am = dM >> 15
	aL = bs
	an = dL
	goto v
w:
	bt = 1
	m.StepsLeft = b - 1
	dO = Fn6675(m, z, am, an, 7, bt, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bt {
		i = F
		j = am
		k = C
		l = aL
		n = G
		o = an
		p = v
		q = A
		r = w
		s = x
		t = 2
		goto a
	}
	R = dO
	goto x
y:
	bu = R + 8
	bv = F + 12
	aM = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aM
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = R
	if C == 0 {
		goto b
	}
	bw = C & 3
	if bw != 0 {
		goto b
	}
	aN = bw
	aO = bu
	aP = aM
	goto z
A:
	m.StepsLeft = b - 1
	Fn5546(m, z, C)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = aN
		j = R
		k = C
		l = aO
		n = G
		o = aP
		p = v
		q = A
		r = w
		s = x
		t = 3
		goto a
	}
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	ao = c + 40
	goto E
F:
	m.StepsLeft = b - 1
	dW = Fn6892(m, ao, g)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		i = y
		j = g
		k = D
		l = ao
		n = G
		o = J
		p = v
		q = A
		r = w
		s = x
		t = 4
		goto a
	}
	aQ = dW
	goto G
H:
	if aQ == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = by
	ab = base.B2i32(by != 2)
	goto I
J:
	if ab != 0 {
		d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		K = d1
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = ab
	bF = v
	bG = A
	aY = w
	aZ = x
	a0 = d0
	goto Z
L:
	m.StepsLeft = b - 1
	d3 = Fn9411(m, ap)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		i = y
		j = g
		k = D
		l = ap
		n = ab
		o = J
		p = v
		q = K
		r = w
		s = x
		t = 5
		goto a
	}
	E = d3
	goto M
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aR != 0 {
		goto aZ
	}
	bz = -1
a0:
	d8 = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	aq = d8
	ar = d6
	as = bz
	ac = c + 32
	goto O
aZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bz = d7 >> 15
	goto a0
P:
	bA = 1
	m.StepsLeft = b - 1
	ea = Fn6675(m, K, as, aq, 7, bA, ac)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bA {
		i = y
		j = g
		k = D
		l = E
		n = aq
		o = J
		p = ar
		q = K
		r = as
		s = ac
		t = 6
		goto a
	}
	ad = ea
	goto Q
R:
	bB = ar + 12
	aS = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad
	bC = aS + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = ad
	at = base.B2i32(E == 0)
	aT = bC
	aU = aS
	goto S
T:
	if at != 0 {
		aX = at
		goto d
	}
	aV = E & 3
	if aV != 0 {
		aX = aV
		goto d
	}
	aW = aV
	goto U
V:
	m.StepsLeft = b - 1
	Fn5546(m, K, E)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = y
		j = g
		k = D
		l = E
		n = aW
		o = J
		p = aT
		q = K
		r = aU
		s = ac
		t = 7
		goto a
	}
	goto W
X:
	bD = E
	goto Y
aa:
	bH = g + 20
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0<<(uint(au)%32) | au
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J<<(uint(au)%32) | au
	av = bI >> 15
	aw = ej
	ax = c + 16
	ay = bH
	a1 = bI
	goto ab
ac:
	m.StepsLeft = b - 1
	el = Fn6675(m, z, av, aw, 43, 2, ax)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		i = y
		j = g
		k = D
		l = av
		n = aw
		o = ax
		p = ay
		q = a1
		r = aY
		s = aZ
		t = 8
		goto a
	}
	ae = el
	goto ad
ae:
	a2 = y + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = ae
	if D == 0 {
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	az = a2
	aA = ep >> 15
	a4 = eo
	bJ = a3
	goto af
ag:
	bK = 9
	bL = 0
	m.StepsLeft = b - 1
	er = Fn6672(m, z, aA, a4, bK, bL, bL)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = az
		j = aA
		k = a4
		l = bJ
		n = aw
		o = ae
		p = ay
		q = a1
		r = aY
		s = aZ
		t = bK
		goto a
	}
	aB = er
	goto ah
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = bM
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = aB
	goto b
aj:
	m.G0 = c - -64
	goto ak
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dg = Fn3907(m, bB, Y)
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
	dL = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = dL
	goto aB
aC:
	m.StepsLeft = b - 1
	dN = Fn3907(m, aK, Z)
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
	d6 = Fn6702(m, d, D)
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
	d9 = Fn3927(m, g, ad)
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
	em = *(*int32)(unsafe.Add(a, uint32(F)+12))
	en = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = el
	ch = eq
	ci = ep
	ak = em
	aP = en
	al = eo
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
	eD = Fn5738(m, ao, V, 4, an)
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
	eH = Fn7541(m, f)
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
	eV = Fn8298(m, g)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = eZ
	goto V
W:
	m.StepsLeft = b - 1
	Fn4979(m, ax, 16890325, 0)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[6]))
	bd = e4
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4979(m, bd, 16890325, 0)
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
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = Fn7880(m, g, x, h, i)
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
	bj = Fn7305(m, B, 43, 36, 4)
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
	bu = Fn7305(m, C, 43, 36, 4)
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
	bN = Fn7305(m, H, 76, 32, 4)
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
func Fn7926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, b, e, s, O, aS, ag, ah, aT, ai, aj, ak, cg, ch, ci int32
	var cj, ck, cl, cm, o, cn, co, aU, cp, P, i, cq, aV, al, aW, aX int32
	var cr, am, aY, aZ, an, ao, ap, aq, ar, as, at, cs, a0, ct, a1, a2 int32
	var au, a3, Q, av, t, cu, aw, cv, a4, a5, p, R, q, cw, a6, a7 int32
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
	var dK, dL, dM, bQ, bR, dN, N, x, ac, ad, dO, dP, dQ, dR, dS, dT int32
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
	aT = l
	ai = l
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
	Q = ar
	av = as
	t = at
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
	G = Q
	H = av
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
	x = aC
	ac = aD
	ad = t
W:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto X
	}
	af = ad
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
	aT = cb
	ai = cc
	aj = cd
	ak = ce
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
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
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
		Q = ai
		av = aj
		t = ak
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
	ar = aX
	as = am
	at = aY
	goto o
p:
	m.StepsLeft = c - 1
	Fn7694(m, b, 17012857, i)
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
		J = Q
		K = av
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
	G = be
	H = bf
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
	Fn7698(m, b, 321, 7944)
	a = m.M
	c = m.StepsLeft
	bi = 1
	cD = m.G1
	if cD == bi {
		y = p
		z = az
		A = u
		B = q
		C = G
		D = H
		E = t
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
	cJ = Fn5554(m, bo, 16)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == bo {
		y = U
		z = I
		A = V
		B = q
		C = J
		D = K
		E = t
		F = 2
		goto a
	}
	h = cJ
	goto J
K:
	aB = 1
	m.StepsLeft = c - 1
	cM = Fn5554(m, aB, aB)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == aB {
		y = h
		z = I
		A = V
		B = q
		C = J
		D = K
		E = t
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
	aE = 16863511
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
		C = aC
		D = aD
		E = t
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
	dp = Fn6218(m, Z)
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
	dy = Fn4978(m, aL, aM, aJ, aI, ab, aE, Y)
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
	bQ = w + r
	bR = v + 12
	dN = *(*int32)(unsafe.Add(a, uint32(bR)))
	N = bQ
	x = dN
	ac = bR
	ad = bQ + 1
	goto W
X:
	dP = m.G1
	if dP == 2 {
		goto aB
	}
	ae = x
	aO = ad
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
		C = x
		D = ac
		E = ad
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
	d5 = Fn5738(m, ae, aO, aP, bT)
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
	*(*int32)(unsafe.Add(a, uint32(ac))) = af
	if w != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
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
func Fn7946(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	O = 16852501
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
	aM = 16817696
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
	x = 16884058
	goto g
an:
	x = 16848975
	goto g
ao:
	x = 16852677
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
	d3 = Fn4505(m, c)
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
	g = 16817696
	goto f
L:
	ct = 0
	if av < ct {
		f = ct
		goto o
	}
	cu = av & 16777215
	d8 = *(*int32)(unsafe.Add(a, _consts[45]))
	if d8 <= cu {
		f = 0
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(cu<<4)+uint32(_consts[46])))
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
	g = 16881141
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
	eE = Fn9450(m, 120)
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
	Fn9301(m, H, bf, a9, aB)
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
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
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
	m.StepsLeft = b - 1
	cS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cS
	aC = cS
	bl = bk
	goto bq
br:
	ag = 0
	m.StepsLeft = b - 1
	ff = Fn11325(m, aC, ag, -1, ag, ag, ag)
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
	fi = Fn11326(m, aD)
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
	bn = 16905837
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
	fQ = Fn9450(m, 120)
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
	Fn9301(m, K, bt, bn, aF)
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
	gs = Fn3934(m, di, aH, bv)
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
	gH = Fn5179(m, 3, aI)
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
	Fn7870(m, L, L, aJ, aK, aL)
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
	Fn7311(m, dn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5643(m, dn)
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
	Fn5174(m, bB, 6, 10)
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
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bW, bX, bY, bZ, b0, s, b1, b2, b3, b4, b5, b6, d, c, e int32
	var E, aU, aV, b7, b8, b9, ca, cb, cc, cd, g, ce, cf, aW, aj, cg int32
	var aX, F, G, ch, ci, aY, aZ, cj, ck, ak, cl, H, cm, al, cn, a0 int32
	var I, co, cp, am, cq, cr, an, cs, J, ct, ao, cu, a1, K, cv, cw int32
	var a2, cx, cy, ap, cz, L, cA, aq, cB, a3, N, cC, a4, cD, cE, cF int32
	var ar, cG, U, cH, as, cI, a5, O, cJ, a6, a7, at, a8, V, au, cK int32
	var W, cL, cM, cN, cO, cP, X, cQ, cR, cS, a9, ba, bb, cT, cU, cV int32
	var cW, cX, cY, cZ, av, c0, c1, aw, bc, c2, Y, Z, ax, c3, bd, c4 int32
	var c5, h, c6, ay, c7, c8, c9, be, da, db, bf, bg, bh, dc, dd, de int32
	var df, dg, dh, aa, di, dj, dk, bi, dl, az, dm, i, P, dn, aA, do int32
	var bj, t, dp, dq, dr, ds, dt, du, dv, bk, dw, ab, dx, dy, dz, dA int32
	var dB, dC, dD, bl, dE, bm, aB, dF, bn, dG, dH, bo, dI, dJ, dK, dL int32
	var dM, dN, dO, bp, dP, dQ, dR, bq, dS, aC, dT, A, dU, Q, dV, br int32
	var bs, bt, aD, aE, dW, ac, dX, dY, dZ, d0, d1, ad, d2, d3, d4, bu int32
	var bv, bw, d5, d6, d7, d8, d9, ea, eb, aF, ec, ed, aG, bx, ee, ae int32
	var af, aH, ef, by, eg, eh, j, ei, aI, ej, ek, el, bz, em, en, bA int32
	var bB, bC, eo, ep, eq, er, es, et, ag, eu, ev, ew, bD, ex, bE, u int32
	var v, k, w, ey, bF, bG, aJ, bH, ez, eA, aK, eB, eC, eD, l, n int32
	var o, p, q, eE, eF, eG, eH, eI, eJ, x, eK, eL, eM int32
	var eN, f, bI, aL, R, eO, aM, S, eP, bJ, aN, ah, eQ, aO, y, bK float64
	var r float64
	var B, bL, bM, bN, bO, bP, aP, z, aQ, bQ, eR, eS, bR, eT, aR, eU int64
	var C, T, bS, bT, bU, aS, D, aT, bV, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2 int64
	ai = 0
	bW = m.G1
	if bW == 2 {
		goto l
	}
	d = l0
	c = l1
	e = l2
	E = l3
	aU = ai
	f = float64(0)
	aV = ai
m:
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	g = ai
o:
	ce = m.G1
	if ce == 0 {
		goto p
	}
	F = aU
	G = aV
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
s:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	ak = E
u:
	cl = m.G1
	if cl == 0 {
		u = d
		v = c
		k = ak
		w = F
		y = f
		goto b
	}
	H = ak
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	I = F
x:
	co = m.G1
	if co == 0 {
		goto y
	}
z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	an = H
B:
	cs = m.G1
	if cs == 0 {
		u = d
		v = c
		k = an
		w = I
		y = f
		goto b
	}
	J = an
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	K = I
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	ap = J
I:
	cz = m.G1
	if cz == 0 {
		u = d
		v = c
		k = ap
		w = K
		y = f
		goto b
	}
	L = ap
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	N = K
L:
	cC = m.G1
	if N != 0 {
		goto M
	}
	a4 = 1
N:
	if a4 != 0 {
		goto O
	}
	U = L
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	O = N
R:
	cJ = m.G1
	if cJ == 0 {
		goto S
	}
	V = d
	au = U
	R = f
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	az = au
V:
	dm = m.G1
	if dm == 0 {
		u = V
		v = c
		k = az
		w = O
		y = R
		goto b
	}
	i = V
	P = az
	S = R
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	t = O
Y:
	dp = m.G1
	if dp == 0 {
		goto Z
	}
aa:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	aC = P
ac:
	dT = m.G1
	if dT == 0 {
		u = i
		v = c
		k = aC
		w = t
		y = S
		goto b
	}
	A = aC
ad:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
	aD = i
	aE = c
	ah = S
af:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	bE = A
ah:
	u = aD
	v = aE
	k = bE
	w = t
	y = ah
b:
	ey = m.G1
	if ey == 0 {
		goto ai
	}
	bF = u
	bG = v
	aJ = k
	bH = w
	bK = y
aj:
	ez = m.G1
	if ez == 0 {
		goto ak
	}
	aK = bF
al:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	eD = m.G1
	if eD == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 32
	b0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eN = *(*float64)(unsafe.Add(a, uint32(s)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = b1
	c = b6
	e = b2
	E = b3
	aU = b4
	f = eN
	aV = b5
	goto m
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = q
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = G
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	m.StepsLeft = b
	return 0
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	g = cd
	goto o
p:
	cf = m.G0
	aW = cf - 16
	m.G0 = aW
	aj = *(*int32)(unsafe.Add(a, _consts[47]))
	if aj&1 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cg = Fn9892(m, aj)
	a = m.M
	b = m.StepsLeft
	aX = cg
aq:
	F = base.B2i32(aX != E)
	G = aW
	goto q
ap:
	aX = aj<<8 | 14
	goto aq
r:
	if F != 0 {
		H = E
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000000
	goto s
t:
	aZ = 1
	m.StepsLeft = b - 1
	cj = Fn8237(m, d, c, aZ, e)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aZ {
		l = d
		n = c
		o = E
		p = F
		r = f
		q = 0
		goto a
	}
	ak = cj
	goto u
w:
	al = *(*int32)(unsafe.Add(a, _consts[48]))
	if al&1 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	cn = Fn9892(m, al)
	a = m.M
	b = m.StepsLeft
	a0 = cn
as:
	I = base.B2i32(a0 != H)
	goto x
ar:
	a0 = al<<8 | 14
	goto as
y:
	if I != 0 {
		J = H
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	goto z
A:
	am = 1
	m.StepsLeft = b - 1
	cq = Fn8237(m, d, c, am, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == am {
		l = d
		n = c
		o = H
		p = I
		r = f
		q = am
		goto a
	}
	an = cq
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	if ao&1 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	cu = Fn9892(m, ao)
	a = m.M
	b = m.StepsLeft
	a1 = cu
au:
	K = base.B2i32(a1 != J)
	goto E
at:
	a1 = ao<<8 | 14
	goto au
F:
	if K != 0 {
		L = J
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto G
H:
	a2 = 1
	m.StepsLeft = b - 1
	cx = Fn8237(m, d, c, a2, e)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == a2 {
		l = d
		n = c
		o = J
		p = K
		r = f
		q = 2
		goto a
	}
	ap = cx
	goto I
K:
	aq = *(*int32)(unsafe.Add(a, _consts[50]))
	if aq&1 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	cB = Fn9892(m, aq)
	a = m.M
	b = m.StepsLeft
	a3 = cB
aw:
	N = base.B2i32(a3 != L)
	goto L
av:
	a3 = aq<<8 | 14
	goto aw
M:
	a4 = cC
	goto N
O:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 3) != 0 {
		goto ax
	}
	ar = L
ay:
	cG = m.G1
	if cG == 0 {
		u = d
		v = c
		k = ar
		w = N
		y = f
		goto b
	}
	U = ar
	goto P
ax:
	m.StepsLeft = b - 1
	cE = Fn8237(m, d, c, 0, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = d
		n = c
		o = L
		p = N
		r = f
		q = 3
		goto a
	}
	ar = cE
	goto ay
Q:
	as = *(*int32)(unsafe.Add(a, _consts[51]))
	if as&1 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	cI = Fn9892(m, as)
	a = m.M
	b = m.StepsLeft
	a5 = cI
aA:
	O = base.B2i32(a5 != U)
	goto R
az:
	a5 = as<<8 | 14
	goto aA
S:
	if O != 0 {
		i = d
		P = U
		S = f
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	bI = float64(1e+06)
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	a6 = base.B2i32(B != 1)
	if a6 == 0 {
		goto aB
	}
	bL = 1000000
	if bL <= B {
		goto aC
	}
	bM = B
aD:
	bN = 1000000
	if B <= bN {
		goto aE
	}
	bO = B
aF:
	aP = bO
	aQ = bM
	bP = aP
	z = aQ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = base.I64_rem_s(bP, z)
	if bQ != 0 {
		aP = z
		aQ = bQ
		bP = aP
		z = aQ
		goto aG
	}
	a7 = base.B2i32(z == 1)
	if z == 1 {
		at = a7
		aL = bI
		aR = B
		goto f
	}
	eR = base.I64_div_s(int64(1000000), z)
	*(*int64)(unsafe.Add(a, uint32(c))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(e)))
	bR = base.I64_div_s(eS, z)
	*(*int64)(unsafe.Add(a, uint32(e))) = bR
	eT = *(*int64)(unsafe.Add(a, uint32(c)))
	at = a7
	aL = base.F64_convert_i64_s(eT)
	aR = bR
f:
	eU = *(*int64)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = a8
	au = at
	R = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(eU), float64(1e+09)), base.F64_convert_i32_s(a8)), aL), base.F64_convert_i64_s(aR))
	goto T
aB:
	at = a6
	aL = bI
	aR = 1
	goto f
aC:
	bM = bL
	goto aD
aE:
	bO = bN
	goto aF
U:
	W = 0
	cL = m.G1
	if cL == 2 {
		goto aH
	}
	aM = R
	a9 = W
	ba = W
	bb = W
aI:
	cT = m.G1
	if cT == 2 {
		goto aJ
	}
	av = W
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	Y = a9
	Z = ba
	ax = bb
aM:
	c3 = m.G1
	bd = 0
	if base.B2i32(c3 == bd)|base.B2i32(av == bd) != 0 {
		goto aN
	}
	h = Y
aO:
	c6 = m.G1
	if c6 == 0 {
		goto aP
	}
	ay = Z
aQ:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
aS:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(av == 1) != 0 {
		goto aT
	}
c:
	db = m.G1
	if db == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		l = V
		n = c
		o = au
		p = O
		r = R
		q = 4
		goto a
	}
	az = bi
	goto V
aH:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cP)))
	eO = *(*float64)(unsafe.Add(a, uint32(X)))
	cQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aM = eO
	a9 = cS
	ba = cQ
	bb = cR
	goto aI
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bh
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(aa))) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = ax
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	bi = 0
	goto g
aJ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	av = cZ
	goto aK
aL:
	c1 = m.G0
	aw = c1 - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bc = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bc
	c2 = *(*int32)(unsafe.Add(a, _consts[52]))
	Y = bc
	Z = c2
	ax = aw
	goto aM
aN:
	m.StepsLeft = b - 1
	c4 = Fn5541(m, Y, Z, 4, 20)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bf = Y
		bg = Z
		bh = 0
		goto h
	}
	h = c4
	goto aO
aP:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aM
	ay = base.B2i32(h == 0)
	goto aQ
aR:
	if ay != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if c8&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10498(m, h)
	a = m.M
	b = m.StepsLeft
	be = 1
	da = m.G1
	if da == be {
		bf = h
		bg = ay
		bh = be
		goto h
	}
	goto c
aU:
	m.G0 = ax + 16
	bi = h
	goto g
X:
	aA = *(*int32)(unsafe.Add(a, _consts[53]))
	if aA&1 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	do = Fn9892(m, aA)
	a = m.M
	b = m.StepsLeft
	bj = do
aW:
	t = base.B2i32(bj != P)
	goto Y
aV:
	bj = aA<<8 | 14
	goto aW
Z:
	if t != 0 {
		A = P
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto aa
ab:
	dr = m.G1
	if dr == 2 {
		goto aX
	}
	ab = i
	bJ = float64(0)
aY:
	dx = m.G1
	if dx == 2 {
		goto aZ
	}
	bl = 0
a0:
	dE = m.G1
	if dE == 0 {
		goto a1
	}
	aB = ab
	aN = bJ
a2:
	dF = m.G1
	bn = 0
	if base.B2i32(dF == bn)|base.B2i32(bl == bn) != 0 {
		goto a3
	}
	bo = aB
a4:
	dI = m.G1
	if dI == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = m.G1
	if dS == 1 {
		l = i
		n = c
		o = P
		p = t
		r = S
		q = 5
		goto a
	}
	aC = bq
	goto ac
aX:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	eP = *(*float64)(unsafe.Add(a, uint32(bk)+4))
	ab = dw
	bJ = eP
	goto aY
a6:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aB
	*(*float64)(unsafe.Add(a, uint32(bp)+4)) = aN
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bq = 0
	goto i
aZ:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bl = dD
	goto a0
a1:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if C == 1 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	if T == 1 {
		goto e
	}
	if C < T {
		goto a7
	}
	bS = T
a8:
	if T < C {
		goto a9
	}
	bT = T
ba:
	aS = bT
	aT = bS
	bU = aS
	D = aT
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = base.I64_rem_s(bU, D)
	if bV != 0 {
		aS = D
		aT = bV
		bU = aS
		D = aT
		goto bb
	}
	if D == 1 {
		goto e
	}
	eV = base.I64_div_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(e)))
	eX = base.I64_div_s(eW, D)
	*(*int64)(unsafe.Add(a, uint32(e))) = eX
e:
	eY = *(*int64)(unsafe.Add(a, uint32(ab)))
	bm = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	eZ = *(*int64)(unsafe.Add(a, uint32(c)))
	e0 = *(*int64)(unsafe.Add(a, uint32(e)))
	aB = bm
	aN = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(eY), float64(1e+09)), base.F64_convert_i32_s(bm)), base.F64_convert_i64_s(eZ)), base.F64_convert_i64_s(e0))
	goto a2
a7:
	bS = C
	goto a8
a9:
	bT = C
	goto ba
a3:
	m.StepsLeft = b - 1
	dG = Fn7330(m, aN)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a6
	}
	bo = dG
	goto a4
a5:
	bq = bo
	goto i
ae:
	if A != 2 {
		goto bc
	}
	bs = c
bd:
	e1 = *(*int64)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e2 = *(*int64)(unsafe.Add(a, uint32(e)))
	aD = bt
	aE = bs
	ah = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i64_s(e1), float64(1e+09)), base.F64_convert_i32_s(bt)), base.F64_convert_i64_s(e2))
	goto af
bc:
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	if Q&1 != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	dV = Fn9892(m, Q)
	a = m.M
	b = m.StepsLeft
	br = dV
bf:
	if br != A {
		bF = i
		bG = Q
		aJ = A
		bH = t
		bK = S
		goto aj
	}
	bs = Q
	goto bd
be:
	br = Q<<8 | 14
	goto bf
ag:
	ac = 0
	dX = m.G1
	if dX == 2 {
		goto bg
	}
	aO = ah
	bu = ac
	bv = ac
	bw = ac
bh:
	d5 = m.G1
	if d5 == 2 {
		goto bi
	}
	aF = ac
bj:
	ec = m.G1
	if ec == 0 {
		goto bk
	}
	ae = bu
	af = bv
	aH = bw
bl:
	ef = m.G1
	by = 0
	if base.B2i32(ef == by)|base.B2i32(aF == by) != 0 {
		goto bm
	}
	j = ae
bn:
	ei = m.G1
	if ei == 0 {
		goto bo
	}
	aI = af
bp:
	ej = m.G1
	if ej == 0 {
		goto bq
	}
br:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aF == 1) != 0 {
		goto bs
	}
d:
	en = m.G1
	if en == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ex = m.G1
	if ex == 1 {
		l = aD
		n = aE
		o = A
		p = t
		r = ah
		q = 6
		goto a
	}
	bE = bD
	goto ah
bg:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d1)))
	eQ = *(*float64)(unsafe.Add(a, uint32(ad)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aO = eQ
	bu = d4
	bv = d2
	bw = d3
	goto bh
k:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bC
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aH
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	bD = 0
	goto j
bi:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aF = eb
	goto bj
bk:
	ed = m.G0
	aG = ed - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bx = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bx
	ee = *(*int32)(unsafe.Add(a, _consts[52]))
	ae = bx
	af = ee
	aH = aG
	goto bl
bm:
	m.StepsLeft = b - 1
	eg = Fn5541(m, ae, af, 4, 20)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bA = ae
		bB = af
		bC = 0
		goto k
	}
	j = eg
	goto bn
bo:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aO
	aI = base.B2i32(j == 0)
	goto bp
bq:
	if aI != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ek&8 != 0 {
		goto d
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10498(m, j)
	a = m.M
	b = m.StepsLeft
	bz = 1
	em = m.G1
	if em == bz {
		bA = j
		bB = aI
		bC = bz
		goto k
	}
	goto d
bt:
	m.G0 = aH + 16
	bD = j
	goto j
ai:
	m.G0 = G + 16
	m.StepsLeft = b
	return k
ak:
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = eA
	goto al
am:
	m.StepsLeft = b - 1
	Fn4979(m, aK, 16997590, G)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		l = aK
		n = bG
		o = aJ
		p = bH
		r = bK
		q = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8411(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cL, cM, cN, cO, cP, t, cQ, cR, cS, cT, cU, cV, cW, c, ao int32
	var bc, ap, aq, v, h, cX, i, cY, cZ, c0, c1, c2, c3, c4, f, c5 int32
	var bd, ar, c6, c7, c8, c9, da, L, db, dc, dd, de, as, at, N, be int32
	var df, dg, dh, di, dj, dk, dl, bf, dm, dn, z, au, av, do, bg, aw int32
	var dp, dq, bh, dr, ds, dt, du, dv, dw, dx, O, dy, dz, dA, bi, dB int32
	var bj, dC, bk, bl, A, B, j, dD, bm, dE, ax, dF, dG, dH, dI, dJ int32
	var P, dK, dL, dM, dN, ay, az, Q, bn, dO, dP, dQ, dR, dS, dT, dU int32
	var bo, dV, dW, C, aA, aB, dX, bp, aC, dY, dZ, bq, d0, d1, d2, d3 int32
	var d4, d5, d6, R, d7, d8, d9, br, bs, ea, bt, eb, S, ec, aD, ed int32
	var bu, bv, bw, bx, ee, aE, by, bz, ef, T, aF, eg, bA, eh, ei, ej int32
	var ek, el, em, en, w, eo, ep, eq, er, es, et, eu, bB, ev, ew, bC int32
	var U, ex, bD, ey, ez, bE, bF, aG, eA, bG, eB, eC, eD, eE, eF, eG int32
	var bH, eH, eI, eJ, eK, eL, eM, eN, eO, aH, eP, bI, bJ, eQ, bK, bL int32
	var eR, aI, eS, eT, bM, V, D, E, eU, aJ, aK, eV, eW, eX, bN, bO int32
	var aL, eY, bP, W, d, eZ, bQ, aM, X, e0, bR, g, bS, bT, bU, bV int32
	var e1, aN, bW, aO, aP, e2, x, F, Y, aQ, aR, e3, aS, Z, bX, aT int32
	var aa, ab, e4, e5, e6, ac, ad, ae, e7, bY, bZ, b0, b1, b2, b3, b4 int32
	var e8, b5, b6, G, af, ag, e9, fa, b7, b8, H, I, b9, ca, fb, aU int32
	var fc, fd, fe, ff, fg, ah, fh, fi, fj, fk, aV, aW, ai, cb, fl, fm int32
	var fn, fo, fp, fq, fr, cc, fs, ft, J, aX, aY, fu, cd, aZ, fv, fw int32
	var ce, fx, fy, fz, fA, fB, fC, fD, aj, fE, fF, fG, cf, fH, cg, fI int32
	var ak, fJ, a0, fK, ch, ci, cj, fL, ck, fM, fN, cl, cm, fO, fP, a1 int32
	var al, fQ, fR, e, fS, a2, fT, fU, fV, fW, fX, fY, fZ, cn, f0, f1 int32
	var f2, f3, f4, f5, f6, a3, f7, co, am, cp, f8, a4, cq, a5, f9, cr int32
	var y, cs, ga, a6, ct, gb, gc, K, cu, cv, cw, gd, cx, a7, ge, cy int32
	var cz, gf, gg, a8, gh, cA, gi, gj, cB, cC, gk, gl, gm, gn, gp, cD int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, a9, gz, gA, gB, gC, ba, gD int32
	var bb, cE, an, cF, gE, cG, cH, gF, gG, gH, cI, gI, cJ, gJ, cK, gK int32
	var k, l, n, o, p, q, r, gL, gM, gN, gO, gP, gQ, u, gR, gS int32
	var gT int32
	s = 0
	cL = m.G1
	if cL == 2 {
		goto m
	}
	c = l0
	ao = s
	bc = s
	ap = s
	aq = s
	v = s
	h = s
n:
	cX = m.G1
	if cX != 0 {
		goto o
	}
	i = c + 36
p:
	cY = m.G1
	if cY == 2 {
		goto q
	}
	f = s
r:
	c5 = m.G1
	bd = 0
	if base.B2i32(c5 == bd)|base.B2i32(f == bd) != 0 {
		goto s
	}
	bj = ao
t:
	dC = m.G1
	if dC == 0 {
		goto u
	}
	A = bj
	B = ap
	j = aq
v:
	dD = m.G1
	if B != 0 {
		goto w
	}
	bm = 1
x:
	if bm != 0 {
		goto y
	}
	bw = A
	bx = B
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	T = bw
	aF = bx
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	eN = m.G1
	if eN == 0 {
		goto E
	}
	V = T
	D = i
	E = aF
F:
	eU = m.G1
	if eU == 0 {
		goto G
	}
	aK = V
H:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	eX = m.G1
	if eX == 0 {
		goto K
	}
	bO = aK
L:
	aL = bO
b:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	W = aL
	d = v
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aM = W
	X = D
P:
	e0 = m.G1
	if X != 0 {
		goto Q
	}
	bR = 1
R:
	if bR != 0 {
		goto S
	}
	b0 = aM
	b1 = X
	b2 = E
	b3 = j
	b4 = h
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
V:
	b5 = b0
	b6 = b1
	G = b2
	af = b3
	ag = b4
W:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto X
	}
	b7 = c + 84
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	H = b8
	I = b7
	b9 = base.B2i32(b8 == 0)
Y:
	if b9 != 0 {
		goto Z
	}
	ca = 1
aa:
	if ca != 0 {
		goto ab
	}
	cj = H
ac:
	fL = m.G1
	if fL == 0 {
		goto ad
	}
	a1 = cj
	al = I
ae:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	e = a1
ag:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	gw = m.G1
	if gw == 0 {
		goto aj
	}
	a9 = e
ak:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	gB = m.G1
	if gB == 0 {
		goto c
	}
an:
	gC = m.G1
	if gC == 0 {
		goto ao
	}
c:
	gH = m.G1
	if gH == 0 {
		goto ap
	}
aq:
	m.StepsLeft = b
	return
a:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = r
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 28
	m.StepsLeft = b
	return
m:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = cQ
	ao = cV
	bc = cW
	ap = cR
	aq = cS
	v = cT
	h = cU
	goto n
o:
	i = bc
	goto p
q:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto r
s:
	ar = 0
	c6 = m.G1
	if c6 == 2 {
		goto ar
	}
	as = i
	at = 3977
	N = ar
	be = ar
as:
	df = m.G1
	if df == 2 {
		goto at
	}
	bf = ar
au:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	au = at
	av = be
aw:
	do = m.G1
	bg = 0
	if base.B2i32(do == bg)|base.B2i32(bf == bg) != 0 {
		goto ax
	}
	bh = N
ay:
	dr = m.G1
	if dr == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dB = m.G1
	if dB == 1 {
		k = ao
		l = i
		n = ap
		o = aq
		p = v
		q = h
		r = 0
		goto a
	}
	bj = bi
	goto t
ar:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	dc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	de = *(*int32)(unsafe.Add(a, uint32(L)+12))
	as = db
	at = dc
	N = dd
	be = de
	goto as
aA:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aw
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bi = 0
	goto d
at:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bf = dl
	goto au
av:
	dn = m.G0
	z = dn - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	au = z + 8
	av = z
	goto aw
ax:
	aw = 0
	m.StepsLeft = b - 1
	dp = Fn9342(m, as, 4385, aw, au, aw)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aA
	}
	bh = dp
	goto ay
az:
	m.G0 = av + 16
	bi = bh
	goto d
u:
	bk = c + 288
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	A = bk
	B = base.B2i32(bl == 0)
	j = bl
	goto v
w:
	bm = dD
	goto x
y:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
	bt = B
aC:
	eb = m.G1
	if eb == 0 {
		goto aD
	}
	bv = A
aE:
	bw = bv
	bx = bt
	goto z
aB:
	ax = 0
	dF = m.G1
	if dF == 2 {
		goto aF
	}
	ay = j
	az = 3976
	Q = ax
	bn = ax
aG:
	dO = m.G1
	if dO == 2 {
		goto aH
	}
	bo = ax
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	aA = az
	aB = bn
aK:
	dX = m.G1
	bp = 0
	if base.B2i32(dX == bp)|base.B2i32(bo == bp) != 0 {
		goto aL
	}
	bq = Q
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	ea = m.G1
	if ea == bs {
		k = A
		l = i
		n = B
		o = j
		p = v
		q = h
		r = bs
		goto a
	}
	bt = br
	goto aC
aF:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	dL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ay = dK
	az = dL
	Q = dM
	bn = dN
	goto aG
aO:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aC
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aB
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	br = 0
	goto e
aH:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bo = dU
	goto aI
aJ:
	dW = m.G0
	C = dW - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
	aA = C + 8
	aB = C
	goto aK
aL:
	aC = 0
	m.StepsLeft = b - 1
	dY = Fn9342(m, ay, 4385, aC, aA, aC)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aO
	}
	bq = dY
	goto aM
aN:
	m.G0 = aB + 16
	br = bq
	goto e
aD:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 5 <= uint32(aD) {
		goto aP
	}
	bu = 0
aQ:
	m.StepsLeft = b - 1
	Fn5740(m, ec, int32(int64(bu)+int64(int32(12)<<(uint(aD)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, S, 24)
	a = m.M
	b = m.StepsLeft
	bv = S
	goto aE
aP:
	ed = *(*int32)(unsafe.Add(a, uint32(aD<<3)+uint32(_consts[55])))
	bu = ed << 2
	goto aQ
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c+292)))
	by = 0
	bz = base.B2i32(aE == by)
	if bz == by {
		goto aR
	}
aS:
	T = c + 16
	aF = bz
	goto B
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	m.StepsLeft = b - 1
	Fn5643(m, ef)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5643(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aS
C:
	bA = 0
	eh = m.G1
	if eh == 2 {
		goto aT
	}
	w = T
aU:
	eo = m.G1
	if eo == 2 {
		goto aV
	}
	bB = bA
aW:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC != 0 {
		goto aY
	}
aZ:
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(w+16))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bE = ez
a0:
	if bE != 0 {
		goto a1
	}
	bF = 1
a2:
	aG = 0
	eA = m.G1
	if base.B2i32(eA == aG)|base.B2i32(bB == aG) != 0 {
		goto a3
	}
	bG = aG
a4:
	if bG != 0 {
		goto a5
	}
f:
	eM = m.G1
	if eM == 1 {
		k = T
		l = i
		n = aF
		o = j
		p = v
		q = h
		r = 2
		goto a
	}
	goto D
aT:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	w = en
	goto aU
a6:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + bH
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = w
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + bH
	goto f
aV:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bB = eu
	goto aW
aX:
	bE = bA
	goto a0
aY:
	U = bC
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ex | 2
	bD = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if bD != 0 {
		U = bD
		goto a7
	}
	goto aZ
a1:
	bF = ev
	goto a2
a3:
	bG = bF
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn11386(m, w)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto a6
	}
	goto f
E:
	eO = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 5 <= uint32(aH) {
		goto a8
	}
	bI = 0
a9:
	m.StepsLeft = b - 1
	Fn5740(m, eO, int32(int64(bI)+int64(int32(12)<<(uint(aH)%32))))
	a = m.M
	b = m.StepsLeft
	bJ = c + 324
	eQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	bL = base.B2i32(eQ == bK)
	if bL == bK {
		goto ba
	}
bb:
	bM = *(*int32)(unsafe.Add(a, uint32(c+328)))
	V = base.B2i32(bM == 0)
	D = bM
	E = bL
	goto F
a8:
	eP = *(*int32)(unsafe.Add(a, uint32(aH<<3)+uint32(_consts[55])))
	bI = eP << 2
	goto a9
ba:
	eR = m.G0
	aI = eR - 16
	m.G0 = aI
	eS = *(*int32)(unsafe.Add(a, _consts[56]))
	if eS == 0 {
		goto bc
	}
bd:
	m.G0 = aI + 16
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	goto bb
bc:
	m.StepsLeft = b - 1
	eT = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = eT
	goto bd
G:
	if V != 0 {
		aL = V
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if aJ != 0 {
		aL = aJ
		goto b
	}
	aK = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn5671(m, D)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = aK
		l = D
		n = E
		o = j
		p = v
		q = h
		r = 3
		goto a
	}
	goto J
K:
	bN = c + 328
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = bN
	goto L
M:
	bP = *(*int32)(unsafe.Add(a, uint32(c+68)))
	W = base.B2i32(bP == 0)
	d = bP
	goto N
O:
	if W != 0 {
		b5 = W
		b6 = D
		G = E
		af = j
		ag = h
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = bQ
	X = base.B2i32(d == bQ)
	goto P
Q:
	bR = e0
	goto R
S:
	g = aM
	bS = X
	bT = E
	bU = j
	bV = h
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
	x = g
	F = bS
	Y = bT
	aQ = bU
	aR = bV
bg:
	e3 = m.G1
	if e3 == 0 {
		goto bh
	}
	aT = Y
	aa = aQ
	ab = aR
bi:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 4) != 0 {
		goto bj
	}
bk:
	e6 = m.G1
	if e6 == 0 {
		goto bl
	}
bm:
	ac = aT
	ad = aa
	ae = ab
g:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	bZ = F
bo:
	b0 = x
	b1 = bZ
	b2 = ac
	b3 = ad
	b4 = ae
	goto T
bf:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = 4
	aO = g + bW
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN+bW))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	x = aN
	F = g
	Y = base.B2i32(e2 != 1)
	aQ = aO
	aR = aP
	goto bg
bh:
	if Y != 0 {
		ac = Y
		ad = aQ
		ae = aR
		goto g
	}
	aS = F - 4
	Z = *(*int32)(unsafe.Add(a, uint32(aS)))
	bX = base.B2i32(Z == 0)
	if Z == 0 {
		ac = bX
		ad = aS
		ae = Z
		goto g
	}
	aT = bX
	aa = aS
	ab = Z
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8252(m, ab)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = x
		l = F
		n = aT
		o = aa
		p = d
		q = ab
		r = 4
		goto a
	}
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5740(m, F-12, 24)
	a = m.M
	b = m.StepsLeft
	bY = base.B2i32(x != d)
	if x != d {
		g = x
		bS = bY
		bT = ac
		bU = ad
		bV = ae
		goto be
	}
	bZ = bY
	goto bo
U:
	m.StepsLeft = b - 1
	Fn5740(m, d, 12)
	a = m.M
	b = m.StepsLeft
	goto V
X:
	H = b5
	I = b6
	b9 = G
	goto Y
Z:
	ca = e9
	goto aa
ab:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 5) != 0 {
		goto bp
	}
	cg = H
bq:
	fI = m.G1
	if fI == 0 {
		goto br
	}
	ci = cg
bs:
	cj = ci
	goto ac
bp:
	aU = 0
	fc = m.G1
	if fc == 2 {
		goto bt
	}
	aV = H
	aW = 3978
	ai = aU
	cb = aU
bu:
	fl = m.G1
	if fl == 2 {
		goto bv
	}
	cc = aU
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
	aX = aW
	aY = cb
by:
	fu = m.G1
	cd = 0
	if base.B2i32(fu == cd)|base.B2i32(cc == cd) != 0 {
		goto bz
	}
	ce = ai
bA:
	fx = m.G1
	if fx == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		k = H
		l = I
		n = G
		o = af
		p = d
		q = ag
		r = 5
		goto a
	}
	cg = cf
	goto bq
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(ah)))
	fi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aV = fh
	aW = fi
	ai = fj
	cb = fk
	goto bu
bC:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aZ
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aY
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	cf = 0
	goto h
bv:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cc = fr
	goto bw
bx:
	ft = m.G0
	J = ft - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aW
	aX = J + 8
	aY = J
	goto by
bz:
	aZ = 0
	m.StepsLeft = b - 1
	fv = Fn9342(m, aV, 4385, aZ, aX, aZ)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bC
	}
	ce = fv
	goto bA
bB:
	m.G0 = aY + 16
	cf = ce
	goto h
br:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 5 <= uint32(a0) {
		goto bD
	}
	ch = 0
bE:
	m.StepsLeft = b - 1
	Fn5740(m, fJ, int32(int64(ch)+int64(int32(12)<<(uint(a0)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, ak, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	ci = ak
	goto bs
bD:
	fK = *(*int32)(unsafe.Add(a, uint32(a0<<3)+uint32(_consts[55])))
	ch = fK << 2
	goto bE
ad:
	ck = c + 276
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if fM == 1 {
		goto bF
	}
bG:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	fP = *(*int32)(unsafe.Add(a, _consts[57]))
	a1 = fO
	al = fP
	goto ae
bF:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(fN)
	cl = *(*int32)(unsafe.Add(a, uint32(c+272)))
	cm = *(*int32)(unsafe.Add(a, uint32(c+268)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = cl
	goto bG
af:
	if a1 != 0 {
		goto an
	}
	fR = *(*int32)(unsafe.Add(a, uint32(al+32)))
	e = fR
	goto ag
ah:
	a2 = 0
	fT = m.G1
	if fT == 2 {
		goto bH
	}
	cn = a2
bI:
	f0 = m.G1
	if f0 == 2 {
		goto bJ
	}
	a3 = a2
bK:
	f7 = m.G1
	if f7 == 0 {
		goto bL
	}
	am = cn
	cp = a2
bM:
	f8 = m.G1
	if f8 == 0 {
		goto bN
	}
	a7 = am
bO:
	ge = m.G1
	cy = 0
	if base.B2i32(ge == cy)|base.B2i32(a3 == cy) != 0 {
		goto bP
	}
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	a8 = a7
bS:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(a3 == 1) != 0 {
		goto bT
	}
bU:
	gj = m.G1
	if gj == 0 {
		goto bV
	}
i:
	gv = m.G1
	if gv == 1 {
		k = e
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 6
		goto a
	}
	goto ai
bH:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cn = fZ
	goto bI
j:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cC
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cD = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cD
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cB
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cD
	goto i
bJ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	a3 = f6
	goto bK
bL:
	co = *(*int32)(unsafe.Add(a, uint32(c+132)))
	am = co
	cp = base.B2i32(co == 0)
	goto bM
bN:
	if cp == 0 {
		goto bW
	}
bX:
	goto i
bY:
	a7 = y
	goto bO
bW:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+136)))
	cq = *(*int32)(unsafe.Add(a, uint32(e+132)))
	a5 = cq + am
	if uint32(a5) <= uint32(a4) {
		goto bZ
	}
	if a4 != 0 {
		goto b0
	}
	cr = 64
b1:
	y = cr
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(a5) {
		y = y << 1
		goto b2
	}
	cs = e + 128
	ga = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	a6 = Fn12633(m, ga, y<<2)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = y
	*(*int32)(unsafe.Add(a, uint32(cs))) = a6
	ct = 132
	gb = *(*int32)(unsafe.Add(a, uint32(c+ct)))
	gc = *(*int32)(unsafe.Add(a, uint32(e+ct)))
	K = gb
	cu = a6
	cv = gc
b3:
	if 1073741824 <= uint32(K) {
		a8 = K
		goto bS
	}
	if K == 0 {
		goto k
	}
	cw = K << 2
	if cw == 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, cv<<2+cu, gd, cw)
k:
	cx = 132
	*(*int32)(unsafe.Add(a, uint32(e+cx))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+cx))) = 0
	goto bX
bZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(e+128)))
	K = am
	cu = f9
	cv = cq
	goto b3
b0:
	cr = a4
	goto b1
bP:
	cz = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16778882, cz)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cB = a7
		cC = cz
		goto j
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn5650(m, 4, a8)
	a = m.M
	b = m.StepsLeft
	cA = 1
	gi = m.G1
	if gi == cA {
		cB = a8
		cC = cA
		goto j
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gx = *(*int32)(unsafe.Add(a, _consts[57]))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+32)))
	a9 = gy
	goto ak
al:
	m.StepsLeft = b - 1
	Fn8248(m, a9, c)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		k = a9
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 7
		goto a
	}
	goto am
ao:
	ba = *(*int32)(unsafe.Add(a, _consts[57]))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if gD == 1 {
		goto b4
	}
b5:
	goto c
b4:
	bb = *(*int32)(unsafe.Add(a, uint32(ba+600)))
	if bb == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ba+596)))
	an = cE
	cF = bb
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(an)))
	if c != gE {
		goto b7
	}
	cH = bb - 1
	*(*int32)(unsafe.Add(a, uint32(ba+600))) = cH
	gF = *(*int32)(unsafe.Add(a, uint32(cE+cH<<2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = gF
l:
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(gG)
	goto b5
b7:
	cG = cF - 1
	if cG != 0 {
		an = an + 4
		cF = cG
		goto b6
	}
	goto l
ap:
	cI = c + 128
	gI = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.StepsLeft = b - 1
	Fn12631(m, gI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+136))) = 0
	*(*int64)(unsafe.Add(a, uint32(cI))) = 0
	cJ = c + 140
	gJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.StepsLeft = b - 1
	Fn12631(m, gJ)
	a = m.M
	b = m.StepsLeft
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(c+148))) = cK
	*(*int64)(unsafe.Add(a, uint32(cJ))) = 0
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if gK == cK {
		goto b8
	}
b9:
	goto aq
b8:
	m.StepsLeft = b - 1
	Fn5740(m, c, 336)
	a = m.M
	b = m.StepsLeft
	goto b9
}
func Fn9201(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9456(m, c)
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
	bX = base.B2i32(J == 19472892)
	if J == 19472892 {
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
	Fn5019(m, F, 19472892)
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
	ag = 19472892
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
	m.StepsLeft = b - 1
	a0 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	ar = cq
	as = aq
	goto aJ
aK:
	m.StepsLeft = b - 1
	cs = Fn5553(m, ar, ao, ap, ag)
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
	cJ = Fn9361(m, D, i, t)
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
	if ah == 19472892 {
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
	Fn5019(m, v, 19472892)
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
	Fn9128(m, c, 4353, ai)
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
	Fn5648(m, c)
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
	Fn5648(m, e)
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
	Fn5120(m, c)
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
	Fn5020(m, c, 16796565)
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
	Fn5020(m, H, 16796565)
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
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = dd
	goto U
V:
	m.StepsLeft = b - 1
	Fn4979(m, aF, 16842429, 0)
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
func Fn9505(m *base.Module, l0 int32, l1 int32) int32 {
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
	bY = Fn7561(m, j, 5, 16861676, 3377)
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
	b3 = Fn4539(m, c, r)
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
	cc = *(*int32)(unsafe.Add(a, _consts[29]))
	W = cc
	n = cb
	p = i + l
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn9412(m, W, 0, p, d)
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
	cr = Fn4504(m, c)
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
	cu = *(*int32)(unsafe.Add(a, _consts[45]))
	if cu <= aT {
		ad = 0
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[46])))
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
	cD = Fn4504(m, t)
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
	cG = *(*int32)(unsafe.Add(a, _consts[45]))
	if cG <= bb {
		as = 0
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[46])))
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
	Fn9456(m, q)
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
	c6 = Fn4528(m, ai)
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
	Fn4535(m, q, ai)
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
	Fn5120(m, q)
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
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = dr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4979(m, ax, 16863651, 0)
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
func Fn9624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c7, c8, c9, da, db, E, dc, dd, de, df, dg, dh, di, s, B int32
	var z, bB, aQ, bC, aR, dj, dk, dl, dm, dn, do, dp, f, dq, dr, bD int32
	var ag, A, ds, ah, aS, dt, bE, ai, e, X, t, du, dv, bF, dw, dx int32
	var bG, C, dy, aT, bH, F, aj, dz, dA, Y, ak, dB, bI, bJ, bK, al int32
	var am, an, ao, dC, bL, ap, dD, dE, dF, dG, dH, aq, dI, dJ, dK, dL int32
	var aU, bM, bN, bO, dM, dN, dO, dP, dQ, dR, dS, bP, dT, dU, aV, Z int32
	var dV, G, dW, dX, dY, dZ, d0, d1, bQ, d2, d3, aW, d4, bR, d5, aX int32
	var d6, ar, aY, aZ, a0, d7, bS, bT, d8, d9, ea, eb, ec, ed, ee, ef int32
	var as, eg, eh, ei, bU, ej, ek, aa, at, au, av, aw, ax, el, bV, em int32
	var en, eo, ep, eq, a1, er, es, et, ay, a2, a3, eu, ev, ew, ex, ey int32
	var ez, eA, a4, eB, bW, eC, eD, a5, eE, bX, eF, eG, bY, bZ, eH, eI int32
	var eJ, eK, eL, eM, a6, eN, eO, eP, eQ, eR, ab, H, d, T, c, I int32
	var eS, eT, eU, az, eV, b0, eW, eX, b1, eY, aA, D, eZ, b2, e0, e1 int32
	var e2, e3, e4, b3, e5, e6, aB, b4, e7, a7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, b5, fg, fh, a8, fi, b6, fj, fk, a9, fl, fm, fn, fo, fp int32
	var fq, b7, fr, fs, ft, b8, fu, ac, fv, aC, J, fw, fx, fy, aD, fz int32
	var b9, fA, ca, cb, cc, g, q, h, fB, aE, fC, cd, ce, cf, ba, fD int32
	var cg, fE, fF, fG, fH, fI, aF, fJ, fK, fL, fM, aG, bb, bc, bd, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, ch, ci, cj, fV, fW, ck, fX, fY, fZ int32
	var f0, f1, f2, f3, aH, f4, f5, f6, cl, f7, be, f8, cm, cn, f9, U int32
	var ga, K, gb, gc, gd, ge, co, gf, gg, bf, gh, cp, gi, bg, gj, gk int32
	var cq, V, gl, gm, cr, gn, gp, cs, ct, bh, gq, gr, ad, gs, gt, cu int32
	var bi, cv, cw, cx, cy, aI, aJ, gu, bj, gv, gw, gx, gy, gz, bk, gA int32
	var gB, gC, ae, cz, cA, gD, gE, gF, gG, gH, gI, gJ, cB, gK, cC, gL int32
	var aK, aL, gM, cD, bl, gN, gO, L, gP, bm, cE, gQ, cF, cG, gR, gS int32
	var gT, gU, gV, gW, bn, gX, gY, gZ, cH, g0, bo, g1, aM, N, g2, cI int32
	var aN, O, g3, cJ, cK, cL, bp, bq, g4, g5, g6, br, g7, bs, P, g8 int32
	var cM, g9, ha, Q, hb, cN, cO, cP, cQ, cR, bt, hc, bu, hd, he, hf int32
	var hg, hh, bv, hi, hj, hk, af, cS, cT, hl, hm, hn, ho, hp, hq, hr int32
	var cU, hs, cV, ht, aO, aP, hu, cW, bw, hv, hw, R, hx, bx, cX, hy int32
	var cY, cZ, hz, hA, hB, hC, hD, hE, by, hF, hG, hH, c0, hI, c1, u int32
	var v, r, w, x, y, hJ, c2, c3, c4, c5, bz, c6, hK, hL, bA, hM int32
	var hN, hO, i, j, k, l, n, o, p, hP, hQ, hR, hS, hT, hU, S int32
	var hV, hW, hX int32
	W = 0
	c7 = m.G1
	if c7 == 2 {
		goto s
	}
	s = l0
	B = l1
	z = l2
	bB = W
	aQ = W
	bC = W
	aR = W
t:
	dj = m.G1
	if dj == 2 {
		goto u
	}
	f = W
v:
	dq = m.G1
	if dq == 0 {
		goto w
	}
	ag = bB
	A = bC
x:
	ds = m.G1
	if ds == 0 {
		goto y
	}
	ai = s
	e = ag
	X = aQ
	t = aR
z:
	du = m.G1
	if du|ai == 0 {
		C = X >> 1
		goto A
	}
	dv = m.G1
	bF = 0
	if base.B2i32(dv == bF)|base.B2i32(f == bF) != 0 {
		goto B
	}
	bG = X
C:
	C = bG
A:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	al = ai
	am = B
	an = z
	ao = C
E:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	ek = m.G1
	if ek == 0 {
		u = al
		v = am
		r = an
		w = e
		x = ao
		y = t
		goto b
	}
	aa = al
	at = am
	au = an
	av = e
	aw = ao
	ax = t
h:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	eR = m.G1
	if eR == 0 {
		goto J
	}
	ab = aa
	H = at
	d = au
	T = av
	c = aw
	I = ax
c:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	az = ab
L:
	eV = m.G1
	if eV == 0 {
		goto M
	}
	aA = az
	D = T
N:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	ac = I
P:
	fv = m.G1
	if fv == 0 {
		goto Q
	}
	aC = aA
	J = H
R:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	aD = aC
T:
	fz = m.G1
	if fz == 0 {
		goto U
	}
	ca = aD
	cb = D
V:
	cc = ca
	g = J
	q = cb
	h = ac
W:
	fB = m.G1
	if fB != 0 {
		goto X
	}
	aE = base.B2i32(q == 0)
Y:
	fC = m.G1
	if fC == 0 {
		goto Z
	}
	ba = aE
aa:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	be = ba
ac:
	f8 = m.G1
	if f8 == 0 {
		goto ad
	}
	aI = be
	aJ = d
ae:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	bo = aJ
ag:
	g1 = m.G1
	if g1 == 0 {
		u = aI
		v = g
		r = bo
		w = q
		x = c
		y = h
		goto b
	}
	aM = aI
	N = bo
d:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
	aN = aM
	O = q
ai:
	g3 = m.G1
	if g3 == 0 {
		goto aj
	}
	bq = aN
ak:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	br = O
am:
	g7 = m.G1
	if g7 == 0 {
		goto an
	}
ao:
	bs = bq
	P = br
ap:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	Q = N
ar:
	hb = m.G1
	if hb == 0 {
		goto as
	}
	bt = bs
at:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 10) != 0 {
		goto au
	}
	c1 = Q
av:
	u = bt
	v = g
	r = c1
	w = P
	x = c
	y = h
b:
	hJ = m.G1
	if hJ == 0 {
		goto aw
	}
	c2 = u
	c3 = v
	c4 = r
	c5 = w
	bz = x
	c6 = y
ax:
	hK = m.G1
	if hK == 0 {
		goto ay
	}
	bA = c2
az:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
aB:
	hO = m.G1
	if hO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 28
	db = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	de = *(*int32)(unsafe.Add(a, uint32(E)+12))
	df = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+24))
	di = *(*int32)(unsafe.Add(a, uint32(E)+4))
	s = dc
	B = di
	z = dd
	bB = de
	aQ = df
	bC = dg
	aR = dh
	goto t
a:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = p
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = o
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 28
	m.StepsLeft = b
	return 0
u:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	f = dp
	goto v
w:
	dr = m.G0
	bD = dr - 16
	m.G0 = bD
	ag = base.B2i32(s <= 0)
	A = bD
	goto x
y:
	if ag != 0 {
		aa = s
		at = B
		au = z
		av = ag
		aw = aQ
		ax = aR
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ah
	aS = base.B2i32(s == 1)
	if s == 1 {
		ab = s
		H = B
		d = z
		T = ah
		c = 0
		I = aS
		goto c
	}
	dt = base.B2i32(s != 2)
	if s != 2 {
		aa = s
		at = B
		au = z
		av = ah
		aw = dt
		ax = aS
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ai = base.B2i32(bE&1 == 0)
	e = ah
	X = bE
	t = aS
	goto z
B:
	m.StepsLeft = b - 1
	dw = Fn7346(m, X)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = ai
		j = B
		k = z
		l = e
		n = X
		o = t
		p = 0
		goto a
	}
	bG = dw
	goto C
D:
	aT = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bH = 0
	F = base.B2i32(bH <= C)
	if F == bH {
		goto aD
	}
	dA = base.B2i32(C <= aT)
	if C <= aT {
		ab = dA
		H = F
		d = z
		T = e
		c = C
		I = t
		goto c
	}
	Y = C
aE:
	ak = 2
	dB = base.B2i32(e == 0)
	if e == 0 {
		u = dB
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bI = e & 3
	if bI != 0 {
		u = bI
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = base.B2i32(bJ&31 != 6)
	if bJ&31 != 6 {
		u = bK
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	al = bK
	am = F
	an = ak
	ao = Y
	goto E
aD:
	aj = aT + C
	dz = base.B2i32(aj < 0)
	if aj < 0 {
		Y = aj
		goto aE
	}
	ab = dz
	H = F
	d = z
	T = e
	c = aj
	I = t
	goto c
F:
	bL = 2
	ap = 0
	dD = m.G1
	if dD == bL {
		goto aF
	}
	aU = bL
	bM = ap
	bN = ap
	bO = ap
aG:
	dM = m.G1
	if dM == 2 {
		goto aH
	}
	bP = ap
aI:
	dT = m.G1
	if dT == 0 {
		goto aJ
	}
	aY = bM
	aZ = bN
	a0 = bO
aK:
	d7 = m.G1
	bS = 0
	if base.B2i32(d7 == bS)|base.B2i32(bP == bS) != 0 {
		goto aL
	}
aM:
	d9 = m.G1
	if d9 == 0 {
		goto aN
	}
i:
	bU = 1
	ej = m.G1
	if ej == bU {
		i = al
		j = am
		k = an
		l = e
		n = ao
		o = t
		p = bU
		goto a
	}
	goto G
aF:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aU = dI
	bM = dJ
	bN = dL
	bO = dK
	goto aG
aO:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aU
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aZ
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto i
aH:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bP = dS
	goto aI
aJ:
	dU = m.G0
	aV = dU - 16
	m.G0 = aV
	Z = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = Z
	dV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	G = dV
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if dW != 0 {
		goto aQ
	}
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ&2147418113 == 1717960705 {
		goto aS
	}
	bQ = G + 28
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(bQ) < uint32(d2+d3<<2) {
		G = bQ
		goto aP
	}
	ar = 0
e:
	aY = ar
	aZ = Z
	a0 = aV
	goto aK
aT:
	aW = *(*int32)(unsafe.Add(a, uint32(G+16)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if d4&2 != 0 {
		ar = aW
		goto e
	}
	bR = aW
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bR-4)))
	aX = d5 & -4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if d6&2 == 0 {
		bR = aX
		goto aU
	}
	ar = aX
	goto e
aQ:
	dX = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dX != 0 {
		goto aT
	}
	goto aR
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	ar = d1
	goto e
aL:
	bT = 1
	m.StepsLeft = b - 1
	Fn10813(m, aZ, aY, bT, aU)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bT {
		goto aO
	}
	goto aM
aN:
	m.G0 = a0 + 16
	goto i
H:
	bV = 2
	em = m.G1
	if em == bV {
		goto aV
	}
	ay = aa
	a2 = 1
	a3 = bV
aW:
	eu = m.G1
	if eu == 2 {
		goto aX
	}
	a4 = 0
aY:
	eB = m.G1
	bW = 0
	if base.B2i32(eB == bW)|base.B2i32(a4 == bW) != 0 {
		goto aZ
	}
	a5 = ay
a0:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(a4 == 1) != 0 {
		goto a1
	}
a2:
	eG = m.G1
	if eG == 0 {
		goto a3
	}
a4:
	eQ = m.G1
	if eQ == 1 {
		i = aa
		j = at
		k = au
		l = av
		n = aw
		o = ax
		p = 2
		goto a
	}
	goto I
aV:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	es = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ay = er
	a2 = es
	a3 = et
	goto aW
j:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bZ
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	goto a4
aX:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a4 = eA
	goto aY
aZ:
	m.StepsLeft = b - 1
	eC = Fn10738(m, ay, a2, a3)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bY = ay
		bZ = 0
		goto j
	}
	a5 = eC
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5150(m, a5)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eF = m.G1
	if eF == bX {
		bY = a5
		bZ = bX
		goto j
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	eT = Fn9502(m, d)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = ab
		j = H
		k = d
		l = T
		n = c
		o = I
		p = 3
		goto a
	}
	az = eT
	goto L
M:
	if az != 0 {
		cc = az
		g = H
		q = T
		h = I
		goto W
	}
	b0 = d + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eW&32 != 0 {
		goto a5
	}
	b1 = b0
a6:
	eY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = eY
	D = b1
	goto N
a5:
	eX = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eX
	goto a6
O:
	b2 = 0
	e0 = m.G1
	if e0 == 2 {
		goto a7
	}
	aB = d
	b4 = b2
a8:
	e7 = m.G1
	if e7 != 0 {
		goto a9
	}
	a7 = 0
ba:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bb
	}
	b5 = b2
bc:
	if base.B2i32(e8 == 0)|base.B2i32(b5 == 0) != 0 {
		goto bd
	}
	a8 = aB
be:
	fi = m.G1
	if fi == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		i = aA
		j = H
		k = d
		l = D
		n = c
		o = I
		p = 4
		goto a
	}
	ac = b8
	goto P
bg:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aB
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = a7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	b8 = 0
	goto k
a7:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aB = e5
	b4 = e6
	goto a8
a9:
	a7 = b4
	goto ba
bb:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	b5 = ff
	goto bc
bd:
	m.StepsLeft = b - 1
	fg = Fn4504(m, aB)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bg
	}
	a8 = fg
	goto be
bf:
	if a8 < 0 {
		a9 = a7
		goto l
	}
	b6 = a8 & 16777215
	fj = *(*int32)(unsafe.Add(a, _consts[45]))
	if fj <= b6 {
		a9 = 0
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[46])))
	a9 = fk
l:
	b8 = a9
	goto k
Q:
	aC = aA + D
	J = D + c
	goto R
S:
	m.StepsLeft = b - 1
	fx = Fn8855(m, ac, D, J, aC)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = aC
		j = J
		k = d
		l = D
		n = c
		o = ac
		p = 5
		goto a
	}
	aD = fx
	goto T
U:
	b9 = base.B2i32(aD != J)
	if aD != J {
		c2 = b9
		c3 = J
		c4 = d
		c5 = D
		bz = c
		c6 = ac
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ca = b9
	cb = fA
	goto V
X:
	aE = cc
	goto Y
Z:
	if aE != 0 {
		aM = aE
		N = d
		goto d
	}
	cd = q & 3
	if cd != 0 {
		aM = cd
		N = d
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	cf = base.B2i32(ce&31 != 6)
	if ce&31 != 6 {
		aM = cf
		N = d
		goto d
	}
	ba = cf
	goto aa
ab:
	cg = 0
	fE = m.G1
	if fE == 2 {
		goto bh
	}
	aG = q
	bb = d
	bc = c
	bd = cg
bi:
	fN = m.G1
	fO = m.G1
	if fO == 2 {
		goto bj
	}
	ch = cg
bk:
	if base.B2i32(fN == 0)|base.B2i32(ch == 0) != 0 {
		goto bl
	}
	ck = aG
bm:
	fX = m.G1
	if fX == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f7 = m.G1
	if f7 == 1 {
		i = ba
		j = g
		k = d
		l = q
		n = c
		o = h
		p = 6
		goto a
	}
	be = cl
	goto ac
bh:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	fK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = fJ
	bb = fK
	bc = fL
	bd = fM
	goto bi
bo:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cj
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bd
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	cl = 0
	goto m
bj:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ch = fU
	goto bk
bl:
	ci = 1
	cj = 0
	m.StepsLeft = b - 1
	fV = Fn8680(m, aG, bb, bc, bd, ci, cj)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == ci {
		goto bo
	}
	ck = fV
	goto bm
bn:
	cl = ck
	goto m
ad:
	cm = 0
	cn = base.B2i32(cm <= be)
	if cn == cm {
		goto bp
	}
	f9 = m.G0
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(f9-16)+12)) = U
	ga = *(*int32)(unsafe.Add(a, uint32(U+8)))
	K = ga
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(K)))
	if gb != 0 {
		goto br
	}
bs:
	gd = *(*int32)(unsafe.Add(a, uint32(K+16)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge&2147418113 == 1717960705 {
		goto bt
	}
	co = K + 28
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	gg = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(co) < uint32(gf+gg<<2) {
		K = co
		goto bq
	}
f:
	cs = U + 68
bu:
	ct = 2
	bh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if bh == 0 {
		ad = ct
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gq&126976 != 8192 {
		ad = ct
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	ad = gr
n:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if gs&32 != 0 {
		goto bv
	}
	cu = ad + 36
bw:
	bi = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = 0
	cw = base.B2i32(bi+1073741824 < cv)
	if cw == cv {
		goto bx
	}
	aI = cw
	aJ = bi
	goto ae
bp:
	u = cn
	v = g
	r = 2
	w = q
	x = c
	y = h
	goto b
o:
	cs = V - 8
	goto bu
g:
	gl = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	if gl == V {
		goto f
	}
	gm = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = 5
	if gm&cr != cr {
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(V+4)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+1)))
	if gp&1 == 0 {
		goto o
	}
	goto f
bt:
	gk = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(gk+4)))
	if cq == 0 {
		goto f
	}
	V = cq
	goto g
by:
	bf = *(*int32)(unsafe.Add(a, uint32(K+16)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if gh&2 != 0 {
		V = bf
		goto g
	}
	cp = bf
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cp-4)))
	bg = gi & -4
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if gj&2 == 0 {
		cp = bg
		goto bz
	}
	V = bg
	goto g
br:
	gc = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if gc != 0 {
		goto by
	}
	goto bs
bv:
	gt = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	cu = gt
	goto bw
bx:
	cx = 1
	cy = bi << (uint(cx) % 32)
	u = cy
	v = g
	r = cy | cx
	w = q
	x = c
	y = h
	goto b
af:
	bj = 0
	gv = m.G1
	if gv == 2 {
		goto bA
	}
	ae = aJ
	cz = bj
	cA = bj
bB:
	gD = m.G1
	if gD == 2 {
		goto bC
	}
	cB = bj
bD:
	gK = m.G1
	if gK == 0 {
		goto bE
	}
	aK = cz
	aL = cA
bF:
	gM = m.G1
	cD = 0
	if base.B2i32(gM == cD)|base.B2i32(cB == cD) != 0 {
		goto bG
	}
	L = aK
bH:
	gP = m.G1
	if gP == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g0 = m.G1
	if g0 == 1 {
		i = aI
		j = g
		k = aJ
		l = q
		n = c
		o = h
		p = 7
		goto a
	}
	bo = cH
	goto ag
bA:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bk)))
	gB = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ae = gA
	cz = gB
	cA = gC
	goto bB
bJ:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ae
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = aL
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 12
	cH = 0
	goto p
bC:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cB = gJ
	goto bD
bE:
	cC = ae >> 31
	gL = *(*int32)(unsafe.Add(a, _consts[58]))
	aK = gL
	aL = cC ^ ae - cC
	goto bF
bG:
	bl = 1
	m.StepsLeft = b - 1
	gN = Fn4117(m, aK, bl, bl)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == bl {
		goto bJ
	}
	L = gN
	goto bH
bI:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if bm&16384 != 0 {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aL
	cF = bm
	cG = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = cG
	if ae < 0 {
		goto bM
	}
bN:
	cH = L
	goto p
bK:
	cE = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	cF = cE
	cG = aL
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(L))) = cF & -8193
	goto bN
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aN = base.B2i32(cI == 0)
	O = cI
	goto ai
aj:
	if aN != 0 {
		bp = aN
		goto q
	}
	cJ = O & 3
	if cJ != 0 {
		bp = cJ
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	cL = base.B2i32(cK&31 == 5)
	if cK&31 == 5 {
		bs = cL
		P = O
		goto ap
	}
	bp = cL
q:
	bq = bp
	goto ak
al:
	m.StepsLeft = b - 1
	g5 = Fn7561(m, O, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		i = bq
		j = g
		k = N
		l = O
		n = c
		o = h
		p = 8
		goto a
	}
	br = g5
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = br
	goto ao
aq:
	cM = 1
	m.StepsLeft = b - 1
	g9 = Fn9575(m, N, P, c, cM)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cM {
		i = bs
		j = g
		k = N
		l = P
		n = c
		o = h
		p = 9
		goto a
	}
	Q = g9
	goto ar
as:
	cN = 0
	cO = base.B2i32(cN <= Q)
	if cO == cN {
		goto bO
	}
	cP = base.B2i32(1073741823 < uint32(Q))
	if cP == 0 {
		goto bP
	}
	bt = cP
	goto at
bO:
	u = cO
	v = g
	r = 2
	w = P
	x = c
	y = h
	goto b
bP:
	cQ = 1
	cR = Q << (uint(cQ) % 32)
	u = cR
	v = g
	r = cR | cQ
	w = P
	x = c
	y = h
	goto b
au:
	bu = 0
	hd = m.G1
	if hd == 2 {
		goto bQ
	}
	af = Q
	cS = bu
	cT = bu
bR:
	hl = m.G1
	if hl == 2 {
		goto bS
	}
	cU = bu
bT:
	hs = m.G1
	if hs == 0 {
		goto bU
	}
	aO = cS
	aP = cT
bV:
	hu = m.G1
	cW = 0
	if base.B2i32(hu == cW)|base.B2i32(cU == cW) != 0 {
		goto bW
	}
	R = aO
bX:
	hx = m.G1
	if hx == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hI = m.G1
	if hI == 1 {
		i = bt
		j = g
		k = Q
		l = P
		n = c
		o = h
		p = 10
		goto a
	}
	c1 = c0
	goto av
bQ:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	hj = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	af = hi
	cS = hj
	cT = hk
	goto bR
bZ:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(by))) = af
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aP
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	c0 = 0
	goto r
bS:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cU = hr
	goto bT
bU:
	cV = af >> 31
	ht = *(*int32)(unsafe.Add(a, _consts[58]))
	aO = ht
	aP = cV ^ af - cV
	goto bV
bW:
	bw = 1
	m.StepsLeft = b - 1
	hv = Fn4117(m, aO, bw, bw)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == bw {
		goto bZ
	}
	R = hv
	goto bX
bY:
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if bx&16384 != 0 {
		goto b0
	}
	hy = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = aP
	cY = bx
	cZ = 1
b1:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cZ
	if af < 0 {
		goto b2
	}
b3:
	c0 = R
	goto r
b0:
	cX = bx&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	cY = cX
	cZ = aP
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(R))) = cY & -8193
	goto b3
aw:
	m.G0 = A + 16
	m.StepsLeft = b
	return r
ay:
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	hL = *(*int32)(unsafe.Add(a, _consts[59]))
	bA = hL
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4979(m, bA, 16779521, A)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		i = bA
		j = c3
		k = c4
		l = c5
		n = bz
		o = c6
		p = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, r, av, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	r = L
	av = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	r = bs
	av = bt
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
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
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn9755(m, N, O, 8192)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[45]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[46])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[60]))
	bV = base.B2i32(aH != g)
	if aH != g {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, _consts[29]))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int32)(unsafe.Add(a, _consts[60]))
	U = bY
	V = aJ
	W = bZ
	w = b0
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	if bS == g {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn9412(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn9456(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn4528(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4535(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5120(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-97)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-97)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-97)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-97)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-97)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 - 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 - 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba - 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc - 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd - 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[29]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, _consts[60]))
	af = c3
	ag = c4
	y = c5
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn9412(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn9756(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn9757(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[61]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, at, 16816546, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, r, av, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	r = L
	av = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	r = bs
	av = bt
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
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
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn9755(m, N, O, 16384)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[45]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[46])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[60]))
	bV = base.B2i32(aH != g)
	if aH != g {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, _consts[29]))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int32)(unsafe.Add(a, _consts[60]))
	U = bY
	V = aJ
	W = bZ
	w = b0
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[4]))
	if bS == g {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn9412(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn9456(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn4528(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4535(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5120(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-65)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-65)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-65)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-65)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-65)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc | 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd | 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[29]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, _consts[60]))
	af = c3
	ag = c4
	y = c5
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn9412(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn9756(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn9757(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[61]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, at, 16816546, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9670(m *base.Module, l0 int32) int32 {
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
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = bw
	af = bx
	P = bF
	J = by
	aE = bE
	Q = bz
	R = bA
	K = bB
	S = bC
	L = bD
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
	bQ = *(*int32)(unsafe.Add(a, _consts[29]))
	U = bQ
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn9449(m, U, s)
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
	bZ = Fn4504(m, c)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b2 <= aN {
		ah = 0
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN<<4)+uint32(_consts[46])))
	ah = b3
c:
	aO = c + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b5 = *(*int32)(unsafe.Add(a, _consts[29]))
	O = c + 16
	X = b5
	Y = aO
	Z = b4
	g = ah
	goto z
A:
	m.StepsLeft = b - 1
	b7 = Fn9412(m, X, 0, Z, g)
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
	cf = Fn9502(m, c)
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
	cJ = Fn8846(m, ad, at, au)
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
	c2 = Fn4547(m, x, d, g)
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
func Fn9742(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, _consts[62]))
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
	cf = Fn4504(m, v)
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
	ci = Fn4504(m, A)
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
	cl = Fn4540(m, v, A, D, al)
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
	cC = Fn4504(m, c)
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
	cF = *(*int32)(unsafe.Add(a, _consts[45]))
	if cF <= a0 {
		aq = 0
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[46])))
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
	cL = Fn9431(m, K, N, L)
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
	cU = Fn4504(m, d)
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
	cX = *(*int32)(unsafe.Add(a, _consts[45]))
	if cX <= bb {
		au = 0
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[46])))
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
	c3 = Fn9431(m, U, W, V)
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
	df = Fn9656(m, bq, ac, c)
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
	dj = Fn9656(m, br, ad, d)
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
	dp = Fn9554(m, h, f)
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
func Fn10025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, dN, dO, dP, dQ, dR, d, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, i, g, j, I, h, bV, bW, aB, w, l, n, o, d4 int32
	var d5, d6, d7, d8, d9, ea, C, eb, ec, bX, ed, c, p, ee, aC, ef int32
	var bY, eg, a1, bZ, a2, aD, eh, b0, aE, ei, ej, ek, el, em, ah, en int32
	var eo, ep, eq, er, J, aF, b1, b2, b3, es, et, eu, ev, ew, ex, ey int32
	var a3, ez, eA, D, b4, ai, aG, aH, eB, b5, eC, eD, aj, eE, a4, eF int32
	var a5, aI, eG, eH, b6, aJ, b7, eI, a6, eJ, eK, a7, eL, b8, b9, ca int32
	var eM, cb, cc, cd, eN, eO, eP, eQ, eR, eS, ak, eT, eU, eV, ce, eW int32
	var a8, eX, a9, cf, aK, E, eY, aL, eZ, aM, e0, aN, cg, ba, e1, ch int32
	var e2, e3, e4, e5, e6, bb, e7, e8, e, ci, e9, fa, fb, fc, fd, fe int32
	var ff, K, fg, bc, fh, fi, cj, ck, bd, fj, cl, fk, fl, cm, fm, fn int32
	var L, fo, fp, cn, fq, fr, fs, ft, fu, fv, fw, fx, fy, co, fz, fA int32
	var cp, fB, al, am, fC, fD, fE, fF, fG, fH, be, fI, fJ, fK, cq, fL int32
	var fM, cr, cs, aO, aP, fN, bf, fO, fP, fQ, fR, fS, ct, fT, fU, cu int32
	var cv, fV, fW, fX, fY, fZ, f0, f1, bg, f2, f3, bh, aQ, q, f4, cw int32
	var f5, f6, bi, f7, bj, f8, bk, f9, cx, ga, gb, cy, cz, gc, gd, ge int32
	var gf, gg, gh, cA, gi, gj, gk, gl, gm, gn, cB, cC, bl, gp, cD, gq int32
	var aR, x, gr, cE, y, r, F, z, A, B, bm, gs, gt, gu, cF, gv int32
	var cG, cH, gw, cI, gx, bn, bo, gy, bp, gz, gA, gB, gC, gD, N, gE int32
	var gF, gG, gH, gI, gJ, bq, br, bs, aS, cJ, cK, gK, gL, gM, gN, gO int32
	var gP, gQ, cL, gR, gS, bt, cM, bu, bv, gT, cN, gU, gV, cO, gW, gX int32
	var gY, gZ, g0, g1, g2, O, g3, g4, g5, cP, g6, aT, g7, cQ, g8, bw int32
	var g9, ha, hb, hc, hd, cR, he, hf, cS, cT, hg, hh, hi, hj, hk, hl int32
	var hm, bx, hn, ho, by, aU, s, hp, cU, hq, hr, bz, hs, bA, ht, bB int32
	var hu, cV, hv, hw, cW, cX, hx, hy, hz, hA, hB, hC, cY, hD, hE, hF int32
	var hG, hH, cZ, c0, c1, hI, bC, c2, hJ, aV, c3, c4, c5, bD, aW, bE int32
	var bF, bG, bH, bI, hK, hL, bJ, bK, c6, hM, bL, c7, hN, hO, c8, c9 int32
	var da, db, dc, dd, de, an, ao, ap, aq, P, ar, as, at, au, hP, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, hQ, hR, bM, hS, hT, hU, Q, R int32
	var S, T, U, V, W, X, Y, Z, hV, hW, hX, hY, hZ, h0, f, h1 int32
	var h2, h3 int32
	var do, h4, h5, aa, t, aX, dp, dq, dr, G, h6, ds, h7, dt, h8, du int64
	var dv, dw, dx, dy, bN, aY, dz, dA, dB, u, bO, ab, h9, dC, ia, dD int64
	var ib, dE, dF, dG, dH, dI, av, aZ, bP, bQ, aw, ax, dJ, dK, ac, ad int64
	var ic, k, id, H, ie, ig, bR, bS, ih, bT, bU, dL, ii, ay, ae, az float64
	var a0, af, aA, dM, ag float64
	v = 0
	do = 0
	dN = m.G1
	if dN == 2 {
		goto r
	}
	i = l0
	g = l1
	j = l2
	I = l3
	h = l4
	bV = v
	bW = v
	aa = do
	t = do
	k = float64(0)
	aB = v
	w = v
	l = v
	n = v
	o = v
s:
	d4 = m.G1
	if d4 == 2 {
		goto t
	}
	C = v
u:
	eb = m.G1
	if eb == 0 {
		goto v
	}
	c = bV
	p = bW
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	a2 = I
	aD = aB
y:
	eh = m.G1
	b0 = 0
	if base.B2i32(eh == b0)|base.B2i32(C == b0) != 0 {
		goto z
	}
	a8 = a2
A:
	eX = m.G1
	if eX == 0 {
		goto B
	}
	cf = a8
C:
	aK = cf
	E = aD
f:
	eY = m.G1
	if eY == 0 {
		goto D
	}
	aL = aK
	aX = aa
E:
	eZ = m.G1
	if eZ == 0 {
		goto F
	}
	aM = aL
G:
	e0 = m.G1
	if e0|aM == 0 {
		goto H
	}
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(C == 1) != 0 {
		goto I
	}
	az = k
J:
	fM = m.G1
	if fM != 0 {
		goto K
	}
	if base.F64_le(az, float64(0)) != 0 {
		goto L
	}
	dp = base.I64_trunc_sat_f64_u(base.F64_mul(az, float64(1e+09)))
M:
	cr = base.F64_ge(az, float64(9.223372036854776e+18))
	if cr != 0 {
		goto N
	}
	dq = dp
O:
	cs = cr
	dr = dq
P:
	aO = cs
	aP = p
	a0 = az
	G = dr
g:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(C == 2) != 0 {
		goto Q
	}
	bN = t
R:
	gm = m.G1
	if gm == 0 {
		goto S
	}
	cB = aO
	dA = G
	dB = bN
T:
	cC = cB
	bl = aP
	u = dA
	bO = dB
	af = a0
U:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	aR = cC
	x = w
W:
	gr = m.G1
	if gr == 0 {
		goto X
	}
	y = i
	r = bl
	F = E
	z = l
	A = n
	B = o
Y:
	bm = aR
	ab = bO
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	bo = bm
ab:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 3) != 0 {
		goto ac
	}
	aT = bo
ad:
	g7 = m.G1
	cQ = 0
	if base.B2i32(g7 == cQ)&B == cQ {
		goto ae
	}
	c1 = aT
	aZ = ab
af:
	hI = m.G1
	if hI == 0 {
		goto ag
	}
	c2 = c1
	bP = aZ
ah:
	hJ = m.G1
	if hJ == 0 {
		goto ai
	}
	c4 = y
	c5 = c2
aj:
	bD = c4
	aW = c5
	bE = r
	bQ = bP
	bF = F
	bG = z
	bH = A
	bI = B
h:
	hK = m.G1
	if hK == 0 {
		goto ak
	}
	da = bD
	db = g
	dc = aW
	dd = bE
	de = bF
al:
	an = da
	ao = db
	ap = dc
	aq = dd
	aw = u
	ax = bQ
	aA = af
	P = de
	ar = x
	as = bG
	at = bH
	au = bI
d:
	hP = m.G1
	if hP == 0 {
		goto am
	}
	df = an
	dg = ao
	dh = ap
	di = aq
	dJ = aw
	dK = ax
	dM = aA
	dj = P
	dk = ar
	dl = as
	dm = at
	dn = au
an:
	hQ = m.G1
	if hQ == 0 {
		goto ao
	}
	bM = df
ap:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(C == 5) != 0 {
		goto aq
	}
ar:
	hU = m.G1
	if hU == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 72
	dR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h4 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	h5 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ic = *(*float64)(unsafe.Add(a, uint32(d)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = dS
	g = d3
	j = dT
	I = dU
	h = dV
	bV = dW
	bW = dX
	aa = h4
	t = h5
	k = ic
	aB = dY
	w = dZ
	l = d0
	n = d1
	o = d2
	goto s
a:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = Z
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = Y
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 72
	m.StepsLeft = b
	return 0
t:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	C = ea
	goto u
v:
	ec = m.G0
	bX = ec - 48
	m.G0 = bX
	ed = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c = bX
	p = ed
	goto w
x:
	if p != 0 {
		aK = I
		E = aB
		goto f
	}
	if I&-3 != 0 {
		df = i
		dg = g
		dh = I
		di = p
		dJ = aa
		dK = t
		dM = k
		dj = aB
		dk = w
		dl = l
		dm = n
		dn = o
		goto an
	}
	aC = 2
	if h == 1 {
		an = i
		ao = g
		ap = I
		aq = p
		aw = aa
		ax = t
		aA = k
		P = aC
		ar = w
		as = l
		at = n
		au = o
		goto d
	}
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	bY = ef & 32
	if bY == 0 {
		goto at
	}
	bZ = bY
au:
	a2 = bZ
	aD = aC
	goto y
at:
	eg = base.B2i32(h == 0)
	if h == 0 {
		aK = eg
		E = aC
		goto f
	}
	a1 = h & 3
	if a1 != 0 {
		aK = a1
		E = aC
		goto f
	}
	bZ = a1
	goto au
z:
	aE = 0
	ei = m.G1
	if ei == 2 {
		goto av
	}
	J = 1
	aF = h
	b1 = aE
	b2 = aE
	b3 = aE
aw:
	es = m.G1
	if es == 2 {
		goto ax
	}
	a3 = aE
ay:
	ez = m.G1
	if ez == 0 {
		goto az
	}
	ai = b1
	aG = b2
	aH = b3
aA:
	eB = m.G1
	b5 = 0
	if base.B2i32(eB == b5)|base.B2i32(a3 == b5) != 0 {
		goto aB
	}
	aj = aG
aC:
	eE = m.G1
	if eE != 0 {
		goto aD
	}
	a4 = base.B2i32(aj == 0)
aE:
	eF = m.G1
	if eF == 0 {
		goto aF
	}
	b7 = aj
aG:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(a3 == 1) != 0 {
		goto aH
	}
	a7 = J
aI:
	eL = m.G1
	if eL != 0 {
		goto aJ
	}
	if a7&-3 != 0 {
		goto aK
	}
	b8 = 0
aL:
	b9 = b8
aM:
	ca = b9
aN:
	eM = m.G1
	if eM == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		Q = i
		R = g
		S = a2
		T = p
		ac = aa
		ad = t
		ag = k
		U = aD
		V = w
		W = l
		X = n
		Y = o
		Z = 0
		goto a
	}
	a8 = ce
	goto A
av:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 20
	em = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	er = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = en
	aF = er
	b1 = eo
	b2 = ep
	b3 = eq
	goto aw
j:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cd
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cc
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	ce = 0
	goto i
ax:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	a3 = ey
	goto ay
az:
	eA = m.G0
	D = eA - 32
	m.G0 = D
	b4 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 303130
	ai = D
	aG = b4
	aH = D + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	eC = Fn10771(m, aG, J, 140, aH)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		cb = aG
		cc = aH
		cd = 0
		goto j
	}
	aj = eC
	goto aC
aD:
	a4 = aH
	goto aE
aF:
	if a4 != 0 {
		aJ = aj
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if a5 == 0 {
		aJ = a5
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eG&15 != 1 {
		aJ = aI
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if eH != 3633 {
		aJ = aI
		goto e
	}
	if J == aF {
		goto aP
	}
	b6 = 0
aQ:
	ca = b6
	goto aN
e:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF
	b7 = aJ
	goto aG
aP:
	b6 = 6
	goto aQ
aH:
	a6 = 1
	m.StepsLeft = b - 1
	eJ = Fn10772(m, J, 140, a6, ai)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == a6 {
		cb = b7
		cc = a4
		cd = a6
		goto j
	}
	a7 = eJ
	goto aI
aJ:
	b9 = a7
	goto aM
aK:
	b8 = 6
	goto aL
aO:
	m.G0 = ai + 32
	ce = ca
	goto i
B:
	a9 = a8 & -3
	if a9 != 0 {
		an = i
		ao = g
		ap = a9
		aq = p
		aw = aa
		ax = t
		aA = k
		P = aD
		ar = w
		as = l
		at = n
		au = o
		goto d
	}
	cf = a9
	goto C
D:
	aL = base.B2i32(h == 2)
	aX = 0
	goto E
F:
	if aL != 0 {
		cC = aL
		bl = p
		u = aX
		bO = t
		af = k
		goto U
	}
	aM = base.B2i32(h&1 == 0)
	goto G
H:
	aN = h >> 1
	cg = 0
	ba = base.B2i32(cg < aN)
	if ba == cg {
		aO = aN
		aP = ba
		a0 = k
		G = 0
		goto g
	}
	aO = aN
	aP = ba
	a0 = k
	G = base.I64_extend_i32_u(aN) * 1000000000
	goto g
I:
	ch = 0
	e2 = m.G1
	if e2 == 2 {
		goto aR
	}
	e = h
	ci = ch
	H = float64(0)
aS:
	e9 = m.G1
	if e9 == 2 {
		goto aT
	}
	K = ch
aU:
	fg = m.G1
	if fg != 0 {
		goto aV
	}
	bc = base.B2i32(e == 0)
aW:
	fh = m.G1
	if fh == 0 {
		goto aX
	}
	bd = bc
aY:
	fj = m.G1
	cl = 0
	if base.B2i32(fj == cl)|base.B2i32(K == cl) != 0 {
		goto aZ
	}
a0:
	fl = m.G1
	if fl == 0 {
		goto a1
	}
	cm = bd
a2:
	fm = m.G1
	if fm == 0 {
		goto a3
	}
	L = cm
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
a6:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(K == 1) != 0 {
		goto a7
	}
	bR = H
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	bS = bR
ba:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(K == 2) != 0 {
		goto bb
	}
	bT = bS
bc:
	fu = m.G1
	if fu == 0 {
		goto bd
	}
	bU = bT
be:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(K == 3) != 0 {
		goto bf
	}
bg:
	fx = m.G1
	if fx == 0 {
		goto bh
	}
	dL = bU
bi:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(K == 4) != 0 {
		goto bj
	}
	cp = e
bk:
	fB = m.G1
	if fB == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = 1
	fL = m.G1
	if fL == cq {
		Q = i
		R = g
		S = aM
		T = p
		ac = aX
		ad = t
		ag = k
		U = E
		V = w
		W = l
		X = n
		Y = o
		Z = cq
		goto a
	}
	az = ae
	goto J
aR:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	id = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	e = e7
	ci = e8
	H = id
	goto aS
c:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = am
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(be))) = e
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = al
	*(*float64)(unsafe.Add(a, uint32(be)+8)) = ay
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	ae = float64(0)
	goto b
aT:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	K = ff
	goto aU
aV:
	bc = ci
	goto aW
aX:
	if bc == 0 {
		goto bm
	}
bn:
	cj = 0
	ck = base.B2i32(e&1 == cj)
	if ck == cj {
		goto bo
	}
	bd = ck
	goto aY
bm:
	fi = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cm = fi
		goto a2
	}
	goto bn
bo:
	ae = base.F64_convert_i32_s(e >> 1)
	goto b
aZ:
	m.StepsLeft = b - 1
	Fn5041(m, e, 16799056)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		al = bd
		ay = H
		am = 0
		goto c
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	L = fn&31 - 4
	goto a4
a5:
	switch L {
	case 0:
		goto bp
	case 1:
		bU = H
		goto be
	default:
		dL = H
		goto bi
	case 6:
	case 11:
		bS = H
		goto ba
	}
	goto a6
bp:
	ie = *(*float64)(unsafe.Add(a, uint32(e+12)))
	ae = ie
	goto b
a7:
	m.StepsLeft = b - 1
	ig = Fn4176(m, e)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fq = m.G1
	if fq == cn {
		al = L
		ay = H
		am = cn
		goto c
	}
	bR = ig
	goto a8
a9:
	ae = bR
	goto b
bb:
	m.StepsLeft = b - 1
	ih = Fn7584(m, e)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		al = L
		ay = bS
		am = 2
		goto c
	}
	bT = ih
	goto bc
bd:
	ae = bT
	goto b
bf:
	m.StepsLeft = b - 1
	Fn5041(m, e, 16799056)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		al = L
		ay = bU
		am = 3
		goto c
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	co = 4
	m.StepsLeft = b - 1
	fz = Fn7561(m, e, co, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		al = L
		ay = dL
		am = co
		goto c
	}
	cp = fz
	goto bk
bl:
	ii = *(*float64)(unsafe.Add(a, uint32(cp+12)))
	ae = ii
	goto b
K:
	cs = aM
	dr = aX
	goto P
L:
	dp = 0
	goto M
N:
	dq = -1
	goto O
Q:
	bf = 0
	fO = m.G1
	if fO == 2 {
		goto bq
	}
	cu = bf
	cv = bf
br:
	fV = m.G1
	if fV == 2 {
		goto bs
	}
	bg = bf
bt:
	f2 = m.G1
	if f2 == 0 {
		goto bu
	}
	aQ = cu
	q = cv
bv:
	f4 = m.G1
	cw = 0
	if base.B2i32(f4 == cw)|base.B2i32(bg == cw) != 0 {
		goto bw
	}
	bi = aQ
bx:
	f7 = m.G1
	if f7 != 0 {
		goto by
	}
	bj = base.B2i32(bi == 0)
bz:
	f8 = m.G1
	if f8 == 0 {
		goto bA
	}
	bk = bj
bB:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(bg == 1) != 0 {
		goto bC
	}
k:
	gb = m.G1
	if gb == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gl = m.G1
	if gl == 1 {
		Q = i
		R = g
		S = aO
		T = aP
		ac = G
		ad = t
		ag = a0
		U = E
		V = w
		W = l
		X = n
		Y = o
		Z = 2
		goto a
	}
	bN = dy
	goto R
bq:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(ct)))
	fU = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = fU
	cv = fT
	goto br
m:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cz
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = q
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 8
	dy = 0
	goto l
bs:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	bg = f1
	goto bt
bu:
	f3 = m.G0
	bh = f3 - 32
	m.G0 = bh
	aQ = bh + 16
	q = bh
	goto bv
bw:
	m.StepsLeft = b - 1
	f5 = Fn12369(m, 20056512, aQ)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		cy = aQ
		cz = 0
		goto m
	}
	bi = f5
	goto bx
by:
	bj = bi
	goto bz
bA:
	if bj != 0 {
		goto k
	}
	bk = q + 16
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10254(m, bk)
	a = m.M
	b = m.StepsLeft
	cx = 1
	ga = m.G1
	if ga == cx {
		cy = bk
		cz = cx
		goto m
	}
	goto k
bD:
	h6 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	ds = 0
	m.StepsLeft = b - 1
	Fn12652(m, q, h6, ds, 1000000000, ds)
	a = m.M
	b = m.StepsLeft
	h7 = int64(*(*int32)(unsafe.Add(a, uint32(q)+24)))
	dt = *(*int64)(unsafe.Add(a, uint32(q)))
	h8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + 32
	du = h7 + dt
	dv = -1
	if uint64(du) < uint64(dt) {
		goto bE
	}
	dw = du
bF:
	if h8 != 0 {
		goto bG
	}
	dx = dw
bH:
	dy = dx
	goto l
bE:
	dw = dv
	goto bF
bG:
	dx = dv
	goto bH
S:
	aY = G + bN
	gn = base.B2i32(uint64(aY) < uint64(G))
	if uint64(aY) < uint64(G) {
		goto bI
	}
	dz = aY
bJ:
	cB = gn
	dA = dz
	dB = aY
	goto T
bI:
	dz = -1
	goto bJ
V:
	cD = j + 20
	gq = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = gq
	x = cD
	goto W
X:
	if aR != 0 {
		bD = i
		aW = aR
		bE = bl
		bQ = bO
		bF = E
		bG = l
		bH = n
		bI = o
		goto h
	}
	cE = 2
	y = j + 4
	r = c + 12
	F = cE
	z = i + 28
	A = i + 24
	B = base.B2i32(h == cE)
	goto Y
aa:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if gt&2 != 0 {
		an = y
		ao = g
		ap = bm
		aq = r
		aw = u
		ax = ab
		aA = af
		P = F
		ar = x
		as = z
		at = A
		au = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	gu = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gu
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[64]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(cG))) = r
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	gw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cI = gw + 32
	gx = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = gx + 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cG
	if int32(uint32(gv)>>3)&1 != 0 {
		goto bK
	}
	bn = cF
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bo = bn
	goto ab
bK:
	bn = cH
	goto bL
ac:
	bp = 0
	gz = m.G1
	if gz == 2 {
		goto bM
	}
	bq = 4636
	br = c
	bs = 4637
	aS = c
	cJ = bp
	cK = bp
bN:
	gK = m.G1
	if gK == 2 {
		goto bO
	}
	cL = bp
bP:
	gR = m.G1
	if gR == 0 {
		goto bQ
	}
	bu = cJ
	bv = cK
bR:
	gT = m.G1
	cN = 0
	if base.B2i32(gT == cN)|base.B2i32(cL == cN) != 0 {
		goto bS
	}
	cO = aS
bT:
	gW = m.G1
	if gW == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g6 = m.G1
	if g6 == 1 {
		Q = y
		R = g
		S = bo
		T = r
		ac = u
		ad = ab
		ag = af
		U = F
		V = x
		W = z
		X = A
		Y = B
		Z = 3
		goto a
	}
	aT = cP
	goto ad
bM:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 24
	gD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(N)))
	gF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bq = gE
	br = gF
	bs = gG
	aS = gH
	cJ = gJ
	cK = gI
	goto bN
bV:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bu
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	cP = 0
	goto n
bO:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cL = gQ
	goto bP
bQ:
	gS = m.G0
	bt = gS - 16
	m.G0 = bt
	m.StepsLeft = b - 1
	cM = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cM
	bu = cM
	bv = bt
	goto bR
bS:
	m.StepsLeft = b - 1
	gU = Fn5193(m, bu, bq, br, bs, aS)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto bV
	}
	cO = gU
	goto bT
bU:
	m.G0 = bv + 16
	cP = cO
	goto n
ae:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(C == 4) != 0 {
		goto bW
	}
	av = ab
bX:
	hH = m.G1
	if hH == 0 {
		goto bY
	}
	c0 = aT
bZ:
	c1 = c0
	aZ = av
	goto af
bW:
	bw = 0
	g9 = m.G1
	if g9 == 2 {
		goto b0
	}
	cS = bw
	cT = bw
b1:
	hg = m.G1
	if hg == 2 {
		goto b2
	}
	bx = bw
b3:
	hn = m.G1
	if hn == 0 {
		goto b4
	}
	aU = cS
	s = cT
b5:
	hp = m.G1
	cU = 0
	if base.B2i32(hp == cU)|base.B2i32(bx == cU) != 0 {
		goto b6
	}
	bz = aU
b7:
	hs = m.G1
	if hs != 0 {
		goto b8
	}
	bA = base.B2i32(bz == 0)
b9:
	ht = m.G1
	if ht == 0 {
		goto ca
	}
	bB = bA
cb:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bx == 1) != 0 {
		goto cc
	}
o:
	hw = m.G1
	if hw == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hG = m.G1
	if hG == 1 {
		Q = y
		R = g
		S = aT
		T = r
		ac = u
		ad = ab
		ag = af
		U = F
		V = x
		W = z
		X = A
		Y = B
		Z = 4
		goto a
	}
	av = dI
	goto bX
b0:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cR)))
	hf = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cS = hf
	cT = he
	goto b1
q:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cX
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = s
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cW
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 8
	dI = 0
	goto p
b2:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bx = hm
	goto b3
b4:
	ho = m.G0
	by = ho - 32
	m.G0 = by
	aU = by + 16
	s = by
	goto b5
b6:
	m.StepsLeft = b - 1
	hq = Fn12369(m, 20056512, aU)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		cW = aU
		cX = 0
		goto q
	}
	bz = hq
	goto b7
b8:
	bA = bz
	goto b9
ca:
	if bA != 0 {
		goto o
	}
	bB = s + 16
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn10254(m, bB)
	a = m.M
	b = m.StepsLeft
	cV = 1
	hv = m.G1
	if hv == cV {
		cW = bB
		cX = cV
		goto q
	}
	goto o
cd:
	h9 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	dC = 0
	m.StepsLeft = b - 1
	Fn12652(m, s, h9, dC, 1000000000, dC)
	a = m.M
	b = m.StepsLeft
	ia = int64(*(*int32)(unsafe.Add(a, uint32(s)+24)))
	dD = *(*int64)(unsafe.Add(a, uint32(s)))
	ib = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + 32
	dE = ia + dD
	dF = -1
	if uint64(dE) < uint64(dD) {
		goto ce
	}
	dG = dE
cf:
	if ib != 0 {
		goto cg
	}
	dH = dG
ch:
	dI = dH
	goto p
ce:
	dG = dF
	goto cf
cg:
	dH = dF
	goto ch
bY:
	cZ = base.B2i32(uint64(u) <= uint64(av))
	if uint64(u) <= uint64(av) {
		c2 = cZ
		bP = av
		goto ah
	}
	c0 = cZ
	goto bZ
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if bC == 0 {
		bm = bC
		ab = aZ
		goto Z
	}
	bD = y
	aW = bC
	bE = r
	bQ = aZ
	bF = F
	bG = z
	bH = A
	bI = B
	goto h
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c3 = base.B2i32(aV == 0)
	if aV == 0 {
		an = c3
		ao = g
		ap = aV
		aq = r
		aw = u
		ax = bP
		aA = af
		P = F
		ar = x
		as = z
		at = A
		au = B
		goto d
	}
	c4 = c3
	c5 = aV
	goto aj
ak:
	hL = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bJ = j + 24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	c6 = hL + bK<<2
	hM = *(*int32)(unsafe.Add(a, uint32(c6)))
	bL = aW - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto ci
	}
	c8 = c6
	c9 = 0
cj:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c9
	da = c8
	db = bJ
	dc = bL
	dd = bK
	de = hM
	goto al
ci:
	c7 = bK + 1
	hN = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hO = base.I32_rem_s(c7, hN)
	c8 = c7
	c9 = hO
	goto cj
am:
	m.G0 = c + 48
	m.StepsLeft = b
	return P
ao:
	hR = *(*int32)(unsafe.Add(a, _consts[65]))
	bM = hR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, bM, 16777655, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		Q = bM
		R = dg
		S = dh
		T = di
		ac = dJ
		ad = dK
		ag = dM
		U = dj
		V = dk
		W = dl
		X = dm
		Y = dn
		Z = 5
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, d, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, g, h, j, C, e, aM, aN, aO, aP, ae, af, bV, bW, bX int32
	var bY, bZ, b0, b1, n, b2, b3, ag, ah, b4, c, ai, i, k, b5, aQ int32
	var aj, aR, aS, b6, aT, aU, aV, aW, J, K, ak, b7, b8, al, aX, aY int32
	var b9, ca, L, N, D, cb, aZ, cc, cd, O, ce, cf, cg, ch, P, Q int32
	var ci, a0, cj, a1, a2, R, E, S, p, o, ck, cl, a3, cm, am, cn int32
	var a4, an, T, q, U, co, a5, cp, cq, cr, cs, ct, a6, cu, cv, V int32
	var a7, cw, cx, ao, cy, cz, cA, cB, cC, cD, cE, cF, a8, cG, cH, a9 int32
	var cI, cJ, cK, cL, cM, cN, cO, ba, cP, cQ, cR, bb, cS, bc, cT, cU int32
	var bd, cV, ap, cW, cX, cY, aq, cZ, be, bf, W, bg, c0, c1, c2, bh int32
	var c3, c4, bi, c5, X, F, c6, c7, bj, bk, bl, bm, bn, bo, ar, Y int32
	var G, as, at, H, c8, au, c9, av, bp, aw, da, bq, db, br, bs, bt int32
	var dc, dd, ax, de, bu, bv, bw, ay, r, az, aA, df, bx, dg, dh, aB int32
	var di, dj, dk, dl, dm, aC, aD, dn, Z, do, dp, dq, dr, ds, aa, dt int32
	var du, dv, dw, ab, by, bz, aE, dx, dy, dz, dA, dB, dC, dD, aF, dE int32
	var dF, bA, dG, ac, I, dH, bB, aG, dI, dJ, aH, dK, aI, dL, dM, aJ int32
	var dN, aK, dO, dP, dQ, bC, bD, bE, dR, dS, dT, dU, dV, dW, ad, dX int32
	var dY, dZ, d0, d1, aL, d2, s, t, u, v, w, x, y, z, A, B int32
	var d3, d4, d5, d6, d7, d8, f, d9, ea, eb int32
	_ = dO
	l = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	g = l0
	h = l1
	j = l2
	C = l3
	e = l4
	aM = l
	aN = l
	aO = l
	aP = l
	ae = l
	af = l
l:
	bV = m.G1
	if bV == 2 {
		goto m
	}
	n = l
n:
	b2 = m.G1
	if b2 == 0 {
		goto o
	}
	c = aM
	ai = aN
	i = aO
	k = aP
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	J = ai
	K = ae
	ak = af
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	N = J
	D = K
t:
	cb = m.G1
	aZ = 0
	if base.B2i32(cb == aZ)|base.B2i32(n == aZ) != 0 {
		goto u
	}
	O = N
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	P = O
	Q = D
c:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	R = j
	E = C
	S = P
	p = Q
	o = ak
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	am = R
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	T = am
	q = E
	U = S
C:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	bc = T
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	ap = bc
G:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	aq = U
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	bk = g
	bl = h
	bm = ap
	bn = q
	bo = c
K:
	ar = bk
	Y = bl
	G = bm
	as = bn
	at = bo
	H = aq
d:
	c8 = m.G1
	if c8 != 0 {
		goto L
	}
	au = e & 1
M:
	c9 = m.G1
	if c9 == 0 {
		goto N
	}
	ay = au
	r = as
	az = e
	aA = at
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
	aB = ay
Q:
	di = m.G1
	if di == 0 {
		goto R
	}
	aD = aA
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(n == 5) != 0 {
		goto T
	}
b:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
V:
	aL = H
e:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 44
	bJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bK
	h = bU
	j = bL
	C = bM
	e = bN
	aM = bO
	aN = bP
	aO = bQ
	aP = bR
	ae = bS
	af = bT
	goto l
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = B
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 44
	m.StepsLeft = b
	return 0
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto n
o:
	b3 = m.G0
	ag = b3 - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ah
	b4 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	c = b4
	ai = base.B2i32(e&8 == 0)
	i = ag
	k = ah
	goto p
q:
	if ai != 0 {
		aV = ae
		aW = af
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+180)))
	aj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 0
	aS = base.B2i32(aj&8192 == aR)
	if aS == aR {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aT = b6
Y:
	if aT == 0 {
		aV = aj
		aW = aS
		goto f
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aU
	aL = aU
	goto e
f:
	J = base.B2i32(e&4 == 0)
	K = aV
	ak = aW
	goto r
X:
	aT = int32(uint32(aj)>>15) & 127
	goto Y
s:
	if J != 0 {
		P = J
		Q = K
		goto c
	}
	b8 = m.G0
	al = b8 - 16
	m.G0 = al
	m.StepsLeft = b - 1
	aX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aY+248)))
	if b9 == 0 {
		goto Z
	}
	L = 2
aa:
	m.G0 = al + 16
	if L == 2 {
		P = L
		Q = K
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	N = L
	D = i + 8
	goto t
Z:
	ca = *(*int32)(unsafe.Add(a, uint32(aY+244)))
	L = ca
	goto aa
u:
	m.StepsLeft = b - 1
	cc = Fn9116(m, N, g, h, j, C, e, D)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		s = g
		t = h
		u = j
		v = C
		w = e
		x = c
		y = N
		z = D
		A = ak
		B = 0
		goto a
	}
	O = cc
	goto v
w:
	cf = base.B2i32(O == 10)
	if O == 10 {
		P = cf
		Q = D
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, _consts[37])) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = ch
	goto e
x:
	a0 = 0
	cj = base.B2i32(j == -1)
	if j == -1 {
		goto ab
	}
	a1 = j
ac:
	if j == -1 {
		goto ad
	}
	a2 = C
ae:
	R = a1
	E = a2
	S = a0
	p = cj
	o = i + 8
	goto y
ab:
	a1 = a0
	goto ac
ad:
	a2 = c
	goto ae
z:
	m.StepsLeft = b - 1
	cl = Fn10090(m, c, o, R, E, e)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cm = m.G1
	if cm == a3 {
		s = g
		t = h
		u = R
		v = E
		w = e
		x = c
		y = S
		z = p
		A = o
		B = a3
		goto a
	}
	am = cl
	goto A
B:
	if am != 0 {
		a4 = c + 24
		an = *(*int32)(unsafe.Add(a, uint32(a4)))
		*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[66]))) = 0
		T = an + 112
		q = a4
		U = an
		goto C
	}
	ar = g
	Y = h
	G = 0
	as = E
	at = c
	H = S
	goto d
D:
	a5 = 0
	cp = m.G1
	if cp == 2 {
		goto af
	}
	V = T
	a7 = a5
ag:
	cw = m.G0
	cx = m.G1
	if cx != 0 {
		goto ah
	}
	ao = cw
ai:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	a8 = a5
ak:
	if base.B2i32(cy == 0)|base.B2i32(a8 == 0) != 0 {
		goto al
	}
	a9 = V
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		s = g
		t = h
		u = T
		v = q
		w = e
		x = c
		y = U
		z = p
		A = o
		B = 2
		goto a
	}
	bc = bb
	goto E
ao:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = V
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ao
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	bb = 0
	goto g
af:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	cv = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	V = cu
	a7 = cv
	goto ag
ah:
	ao = a7
	goto ai
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a8 = cF
	goto ak
al:
	m.StepsLeft = b - 1
	cG = Fn12298(m, V)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ao
	}
	a9 = cG
	goto am
an:
	m.G0 = ao
	bb = a9
	goto g
F:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = cU + 104
	cV = m.G0
	*(*int32)(unsafe.Add(a, uint32(bd))) = cV - 4
	ap = bd
	goto G
H:
	m.StepsLeft = b - 1
	cX = m.T0[g].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		s = g
		t = h
		u = ap
		v = q
		w = e
		x = c
		y = U
		z = p
		A = o
		B = 3
		goto a
	}
	aq = cX
	goto I
J:
	be = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c+192))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bg = W + 228
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bf != c0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf
	c1 = *(*int32)(unsafe.Add(a, uint32(W+244)))
	if c1 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bi = c4 + 172
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = c5 - 1
	X = c + 160
	F = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	c6 = base.B2i32(F&3 != 1)
	if F&3 != 1 {
		ar = c6
		Y = W
		G = be
		as = F
		at = X
		H = aq
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	bj = c7&3 | F&252
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bj)
	bk = bj
	bl = W
	bm = be
	bn = F
	bo = X
	goto K
ap:
	*(*int32)(unsafe.Add(a, uint32(c+164))) = 0
	goto aq
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bh = c2 + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = c3 | 4
	goto as
L:
	au = ar
	goto M
N:
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bp = *(*int32)(unsafe.Add(a, uint32(av+180)))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if aw&8192 != 0 {
		goto at
	}
	da = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = da
au:
	if bq == 0 {
		goto av
	}
	bt = av + 160
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dd = dc & 127
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(dd)
	ax = k + 16
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = de | 2
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu
	bv = bu
	bw = ax
aw:
	ay = bv
	r = av
	az = aw
	aA = bw
	goto O
at:
	bq = int32(uint32(aw)>>15) & 127
	goto au
av:
	db = *(*int32)(unsafe.Add(a, uint32(k+16)))
	br = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bs = db & (br ^ -1)
	if bs != 0 {
		bv = bs
		bw = br
		goto aw
	}
	goto b
P:
	bx = 1
	m.StepsLeft = b - 1
	dg = Fn9968(m, r, bx)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == bx {
		s = ay
		t = Y
		u = G
		v = r
		w = az
		x = aA
		y = H
		z = p
		A = o
		B = 4
		goto a
	}
	aB = dg
	goto Q
R:
	if aB == 0 {
		goto ax
	}
ay:
	dl = *(*int32)(unsafe.Add(a, uint32(r+248)))
	if dl == 0 {
		goto az
	}
	aC = 2
aA:
	if aC == 2 {
		goto b
	}
	aD = aC
	goto S
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if dj&(dk^-1)&10 == 0 {
		goto b
	}
	goto ay
az:
	dm = *(*int32)(unsafe.Add(a, uint32(r+244)))
	aC = dm
	goto aA
T:
	Z = 0
	do = m.G1
	if do == 2 {
		goto aB
	}
	ab = aD
	by = Z
	bz = Z
	aE = Z
aC:
	dx = m.G1
	if dx == 2 {
		goto aD
	}
	aF = Z
aE:
	dE = m.G1
	if dE == 0 {
		goto aF
	}
	ac = by
	I = bz
aG:
	dH = m.G1
	bB = 0
	if base.B2i32(dH == bB)|base.B2i32(aF == bB) != 0 {
		goto aH
	}
	aH = ac
aI:
	dK = m.G1
	if dK != 0 {
		goto aJ
	}
	aI = base.B2i32(aH != 10)
aK:
	dL = m.G1
	if dL == 0 {
		goto aL
	}
	aJ = aH
aM:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aF == 1) != 0 {
		goto aN
	}
h:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		s = aB
		t = Y
		u = G
		v = r
		w = az
		x = aD
		y = H
		z = p
		A = o
		B = 5
		goto a
	}
	goto b
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	du = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = dt
	by = dw
	bz = du
	aE = dv
	goto aC
j:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bE
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bD
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	goto i
aD:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aF = dD
	goto aE
aF:
	dF = m.G0
	bA = dF - 16
	m.G0 = bA
	dG = *(*int32)(unsafe.Add(a, _consts[67]))
	ac = dG
	I = bA
	goto aG
aH:
	aG = 0
	m.StepsLeft = b - 1
	dI = Fn10952(m, ab, ac, aG, aG)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bC = ac
		bD = aE
		bE = aG
		goto j
	}
	aH = dI
	goto aI
aJ:
	aI = aE
	goto aK
aL:
	if aI != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	dM = *(*int32)(unsafe.Add(a, _consts[68]))
	aJ = dM
	goto aM
aN:
	aK = 1
	m.StepsLeft = b - 1
	dO = Fn10772(m, ab, aJ, aK, I)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == aK {
		bC = aJ
		bD = aI
		bE = aK
		goto j
	}
	goto h
aO:
	m.G0 = I + 16
	goto i
U:
	*(*int32)(unsafe.Add(a, _consts[37])) = G
	goto V
W:
	m.G0 = i + 16
	m.StepsLeft = b
	return aL
}
func Fn10375(m *base.Module, l0 int32) {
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
	bh = Fn4179(m, e, ax)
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
	bm = Fn10772(m, l, 135, T, C)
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
	bp = Fn4132(m, D, l, ay)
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
	bx = Fn4179(m, f, 2000000001)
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
	bC = Fn10772(m, n, 135, aG, o)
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
	bF = Fn4132(m, H, n, 2000000001)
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
	bL = Fn10264(m, J)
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
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	K = bP
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4979(m, K, 16885213, 0)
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
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	L = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, L, 16884980, 0)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	N = bZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, N, 16885195, 0)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	O = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4979(m, O, 16885230, 0)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	P = b9
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4979(m, P, 16885293, 0)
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
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = ce
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4979(m, ai, 16885053, 0)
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
func Fn10602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var x, d, S, e, aj, ak, T, U, i, b5, b6, b7, b8, b9, ca, cb int32
	var g, cc, a3, cd, ce, V, al, cf, a4, am, cg, ch, ci, cj, ck, an int32
	var cl, cm, cn, h, a5, a6, co, cp, cq, cr, cs, ct, cu, a7, cv, cw int32
	var a8, ao, F, cx, cy, ap, cz, aq, a9, cA, cB, ar, ba, bb, cC, cD int32
	var as, bc, cE, cF, bd, W, be, at, cG, bf, cH, cI, au, cJ, K, cK int32
	var bg, av, cL, cM, cN, cO, cP, cQ, cR, aw, cS, cT, cU, bh, cV, bi int32
	var y, ax, cW, X, cX, cY, bj, cZ, b, c0, bk, c1, c2, bl, ay, bm int32
	var c3, az, Y, G, u, c4, Z, c5, bn, aa, ab, c6, c7, c8, aA, c9 int32
	var aB, aC, da, bo, db, dc, dd, de, df, L, dg, dh, di, dj, dk, C int32
	var D, aD, aE, bp, dl, dm, dn, do, dp, dq, dr, aF, ds, bq, dt, aG int32
	var br, du, bs, dv, bt, bu, bv, ac, aH, aI, dw, bw, dx, dy, ad, dz int32
	var bx, dA, dB, by, bz, dC, dD, dE, dF, dG, dH, N, dI, dJ, dK, bA int32
	var dL, bB, f, aJ, bC, dM, H, dN, dO, dP, bD, dQ, ae, dR, aK, aL int32
	var dS, dT, af, dU, ag, bE, dV, dW, dX, dY, bF, v, ah, dZ, I, d0 int32
	var aM, d1, aN, aO, O, z, A, d2, d3, d4, d5, d6, bG, B, d7, d8 int32
	var J, bH, aP, d9, bI, bJ, P, Q, R, ea, eb, ec, aQ, ed, bK, aR int32
	var bL, bM, bN, ee, aS, aT, aU, aV, aW, aX, ef, bO, aY, ai, aZ, a0 int32
	var a1, a2, eg, eh, ei, ej, ek, bP, bQ, el, j, k, l, n, o, p int32
	var q, r, s, em, en, eo, ep, eq, er, w, es, et, eu int32
	E = 0
	bR = m.G1
	if bR == 2 {
		goto u
	}
	x = l0
	d = l1
	S = l2
	e = l3
	aj = E
	ak = E
	T = E
	U = E
	i = E
v:
	b5 = m.G1
	if b5 == 2 {
		goto w
	}
	g = E
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	V = S
	al = ak
z:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(g == a4) != 0 {
		goto A
	}
	bi = V
B:
	y = bi
	ax = al
C:
	cW = m.G1
	if cW != 0 {
		goto D
	}
	X = 0
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	b = ax
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	Y = X
	G = T
	u = U
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	Z = Y
K:
	c5 = m.G1
	if c5 == 0 {
		goto L
	}
	aa = Z
	ab = G
M:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	aA = aa
O:
	c9 = m.G1
	if c9 == 0 {
		f = aA
		aJ = ab
		goto h
	}
	aB = aA
	aC = ab
P:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bB = aB
R:
	f = bB
	aJ = aC
h:
	if f != 0 {
		goto S
	}
	bC = 0
T:
	dM = m.G1
	if dM != 0 {
		goto U
	}
	H = bC
V:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	bD = y
X:
	dQ = m.G1
	if dQ != 0 {
		goto Y
	}
	ae = base.B2i32(e == 0)
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	aL = ae
ab:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	af = aL
i:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
af:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
ah:
	dY = m.G1
	if dY == 0 {
		bQ = 255
		goto ai
	}
	bF = af
	v = f
	ah = H
aj:
	dZ = m.G1
	if dZ != 0 {
		goto ak
	}
	I = d & 524287
al:
	d0 = m.G1
	if d0 == 0 {
		goto am
	}
	O = ah
	z = u
	A = i
an:
	d2 = m.G1
	if d2 == 0 {
		goto ao
	}
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
ar:
	d5 = m.G1
	if d5 == 0 {
		goto as
	}
	bG = O
at:
	B = bG
j:
	d7 = m.G1
	if d7 == 0 {
		goto au
	}
	P = B
	Q = z
	R = A
k:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
	aQ = e
aw:
	ed = m.G1
	if ed == 0 {
		aY = d
		ai = aQ
		aZ = v
		a0 = P
		a1 = Q
		a2 = R
		goto l
	}
	bK = aQ
	aR = v
	bL = P
	bM = Q
	bN = R
ax:
	ee = m.G1
	if ee == 0 {
		goto ay
	}
az:
	aS = d
	aT = bK
	aU = aR
	aV = bL
	aW = bM
	aX = bN
m:
	ef = m.G1
	if ef != 0 {
		goto aA
	}
	bO = b
aB:
	aY = aS
	ai = bO
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
l:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 9) != 0 {
		goto aC
	}
aD:
	ei = m.G1
	if ei != 0 {
		goto aE
	}
	ej = *(*int32)(unsafe.Add(a, _consts[69]))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+I*20+16))))
	bP = ek - 1
aF:
	bQ = bP
ai:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 36
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = bW
	d = b4
	S = bX
	e = bY
	aj = bZ
	ak = b0
	T = b1
	U = b2
	i = b3
	goto v
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = s
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 36
	m.StepsLeft = c
	return 0
w:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	g = cb
	goto x
y:
	if S != 0 {
		y = S
		ax = ak
		goto C
	}
	a3 = d & 524287 * 20
	cd = *(*int32)(unsafe.Add(a, _consts[69]))
	ce = *(*int32)(unsafe.Add(a, uint32(a3+cd+4)))
	V = ce
	al = a3
	goto z
A:
	am = 0
	cg = m.G1
	if cg == 2 {
		goto aH
	}
	h = V
	a5 = am
	a6 = am
aI:
	co = m.G1
	if co == 2 {
		goto aJ
	}
	a7 = am
aK:
	cv = m.G1
	if cv == 0 {
		goto aL
	}
	ao = a5
	F = a6
aM:
	cx = m.G1
	if cx == 0 {
		goto aN
	}
	ap = ao
aO:
	cz = m.G1
	if cz == 0 {
		goto aP
	}
	at = ap
aQ:
	cG = m.G1
	bf = 0
	if base.B2i32(cG == bf)|base.B2i32(a7 == bf) != 0 {
		goto aR
	}
	au = h
aS:
	cJ = m.G1
	if cJ == 0 {
		av = au
		goto n
	}
	K = au
d:
	cK = m.G1
	if cK != 0 {
		goto aT
	}
	bg = K<<4 | 15
aU:
	av = bg
n:
	cL = m.G1
	if cL == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cV = m.G1
	if cV == 1 {
		j = d
		k = V
		l = e
		n = aj
		o = al
		p = T
		q = U
		r = i
		s = 0
		goto a
	}
	bi = bh
	goto B
aH:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	h = cl
	a5 = cn
	a6 = cm
	goto aI
aW:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = h
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = F
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto o
aJ:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a7 = cu
	goto aK
aL:
	cw = m.G0
	a8 = cw - 16
	m.G0 = a8
	ao = base.B2i32(uint32(h) < 175)
	F = a8
	goto aM
aN:
	if ao != 0 {
		av = h
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, _consts[70]))
	ap = base.B2i32(uint32(cy) <= uint32(h))
	goto aO
aP:
	if ap != 0 {
		K = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aq
	a9 = aq + 20
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if cA&1 == 0 {
		goto aX
	}
	ar = a9
aY:
	ba = 0
	bb = int32(uint32(h) >> 9)
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(cC) <= uint32(bb) {
		W = ba
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(cD+bb<<2)))
	if as == 0 {
		W = ba
		goto p
	}
	bc = as + 20
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if cE&1 != 0 {
		goto aZ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cF
a0:
	W = bd + h&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	if W == 0 {
		K = h
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if be == 0 {
		K = h
		goto d
	}
	at = be
	goto aQ
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	ar = cB
	goto aY
aZ:
	bd = bc
	goto a0
aR:
	m.StepsLeft = c - 1
	cH = Fn9874(m, at)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aW
	}
	au = cH
	goto aS
aT:
	bg = K
	goto aU
aV:
	m.G0 = F + 16
	bh = av
	goto o
D:
	X = aj
	goto E
F:
	m.StepsLeft = c - 1
	cY = Fn10567(m, x)
	a = m.M
	c = m.StepsLeft
	bj = 1
	cZ = m.G1
	if cZ == bj {
		j = d
		k = y
		l = e
		n = X
		o = ax
		p = T
		q = U
		r = i
		s = bj
		goto a
	}
	b = cY
	goto G
H:
	bk = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[56]))
	if c1 == bk {
		goto a1
	}
	bl = bk
a2:
	if b == 0 {
		az = X
		goto q
	}
	if b&3 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay&31 != 26 {
		goto e
	}
	if ay&127002 == 53274 {
		goto e
	}
	if ay&131072 != 0 {
		goto a3
	}
	bm = 1610612736
a4:
	az = bm
q:
	Y = az
	G = bl
	u = base.B2i32(d&67108864 == 0)
	goto I
a1:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bl = c2 & 1
	goto a2
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	az = c3
	goto q
a3:
	bm = 1879048193
	goto a4
J:
	if u != 0 {
		bF = y
		v = Y
		ah = G
		goto aj
	}
	Z = base.B2i32(Y&67108864 == 0)
	goto K
L:
	if Z != 0 {
		aB = Z
		aC = G
		goto P
	}
	bn = base.B2i32(G == 0)
	if G == 0 {
		f = b
		aJ = bn
		goto h
	}
	aa = b
	ab = bn
	goto M
N:
	m.StepsLeft = c - 1
	c7 = Fn6127(m, aa)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		j = d
		k = y
		l = e
		n = aa
		o = b
		p = ab
		q = u
		r = i
		s = 2
		goto a
	}
	aA = c7
	goto O
Q:
	bo = 0
	db = m.G1
	if db == 2 {
		goto a5
	}
	C = x
	D = b
	aD = d
	aE = 1
	bp = bo
a6:
	dl = m.G1
	if dl == 2 {
		goto a7
	}
	aF = bo
a8:
	ds = m.G1
	if ds == 0 {
		goto a9
	}
	aH = aE
	aI = bp
ba:
	dw = m.G1
	bw = 0
	if base.B2i32(dw == bw)|base.B2i32(aF == bw) != 0 {
		goto bb
	}
	ad = C
bc:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aF == 1) != 0 {
		goto bd
	}
be:
	dB = m.G1
	if dB == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dL = m.G1
	if dL == 1 {
		j = d
		k = y
		l = e
		n = aB
		o = b
		p = aC
		q = u
		r = i
		s = 3
		goto a
	}
	bB = bA
	goto R
a5:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = dg
	D = dk
	aD = dh
	aE = di
	bp = dj
	goto a6
s:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bz
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aI
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bA = 0
	goto r
a7:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aF = dr
	goto a8
a9:
	bq = 0
	if D != 0 {
		goto bg
	}
	bt = bq
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if bu&256 == 0 {
		ac = bq
		goto f
	}
	bv = 1
	if C == 0 {
		ac = bv
		goto f
	}
	if C&3 != 0 {
		ac = bv
		goto f
	}
	ac = base.B2i32(bu&30 != 2)
f:
	aH = aE + bt
	aI = ac
	goto ba
bg:
	dt = *(*int32)(unsafe.Add(a, _consts[69]))
	if D&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if aG&31 != 26 {
		goto g
	}
	if aG&127002 == 53274 {
		goto g
	}
	if aG&131072 != 0 {
		goto bi
	}
	br = 1610612736
bj:
	bs = br
bk:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(dt+bs&524287*20+16))))
	bt = dv
	goto bh
g:
	du = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bs = du
	goto bk
bi:
	br = 1879048193
	goto bj
bb:
	m.StepsLeft = c - 1
	dx = Fn6126(m, C, aD, aH, aI)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		by = C
		bz = 0
		goto s
	}
	ad = dx
	goto bc
bd:
	m.StepsLeft = c - 1
	Fn10591(m, D, 4899, ad, 0)
	a = m.M
	c = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		by = ad
		bz = bx
		goto s
	}
	goto be
bf:
	bA = ad
	goto r
S:
	bC = f + 12
	goto T
U:
	H = aJ
	goto V
W:
	m.StepsLeft = c - 1
	dO = Fn9325(m, H, y, e)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = d
		k = y
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 4
		goto a
	}
	bD = dO
	goto X
Y:
	ae = bD
	goto Z
aa:
	if ae != 0 {
		af = ae
		goto i
	}
	aK = e & 3
	if aK != 0 {
		af = aK
		goto i
	}
	aL = aK
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5546(m, f, e)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = d
		k = aL
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 5
		goto a
	}
	goto ad
ae:
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag&31 != 26 {
		goto b
	}
	if ag&127002 == 53274 {
		goto b
	}
	if d&268435456 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag & -131078
t:
	goto af
b:
	bE = f + 8
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV&1677197312 | d&-1677197313
	goto t
bl:
	*(*int32)(unsafe.Add(a, uint32(f))) = ag | 131072
	goto t
ag:
	m.StepsLeft = c - 1
	Fn10577(m, x, f, b)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = d
		k = af
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 6
		goto a
	}
	goto ah
ak:
	I = bF
	goto al
am:
	if ah != 0 {
		P = ah
		Q = u
		R = i
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, _consts[69]))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+I*20+16))))
	aN = d1 - 1
	aO = aN & 255
	if uint32(int32(uint32(v)>>19)&127) <= uint32(aO) {
		P = aM
		Q = aN
		R = aO
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aO<<2+b+12))) = e
	O = aM
	z = aN
	A = base.B2i32(e == 0)
	goto an
ao:
	if A != 0 {
		B = O
		goto j
	}
	if e&3 != 0 {
		B = O
		goto j
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn5546(m, b, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = O
		q = z
		r = A
		s = 7
		goto a
	}
	goto ar
as:
	d6 = *(*int32)(unsafe.Add(a, _consts[69]))
	bG = d6
	goto at
au:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(B+v&524287*20+16))))
	if uint32(z&255) < uint32(d8) {
		aY = d
		ai = b
		aZ = v
		a0 = B
		a1 = z
		a2 = A
		goto l
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&31 != 26 {
		goto c
	}
	bH = base.B2i32(J&127002 == 53274)
	if J&127002 == 53274 {
		goto c
	}
	if d&268435456 == 0 {
		bK = bH
		aR = J
		bL = B
		bM = z
		bN = A
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J | 131072
	aS = d
	aT = bH
	aU = J
	aV = B
	aW = z
	aX = A
	goto m
c:
	aP = b + 8
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	bI = d9 & 1677197312
	bJ = bI | d&-1744306177
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ
	aS = bJ
	aT = bI
	aU = aP
	aV = B
	aW = z
	aX = A
	goto m
av:
	m.StepsLeft = c - 1
	eb = Fn10609(m, x, b, v, d, e)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = P
		q = Q
		r = R
		s = 8
		goto a
	}
	aQ = eb
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = aR & -131078
	goto az
aA:
	bO = aT
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn10577(m, x, ai, b)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = aY
		k = I
		l = ai
		n = aZ
		o = b
		p = a0
		q = a1
		r = a2
		s = 9
		goto a
	}
	goto aD
aE:
	bP = b
	goto aF
aG:
	m.StepsLeft = c
	return bQ & 255
}
func Fn10613(m *base.Module, l0 int32, l1 int32) {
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
	Fn9456(m, e)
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
	dc = Fn9232(m, c)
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
	df = Fn10567(m, c)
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
	dj = Fn10614(m, g)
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
	Fn10569(m, e)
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
	dp = Fn9232(m, e)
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
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	bU = 524287
	bV = 20
	aj = u&bU*bV + bT
	a4 = bT + q&bU*bV
	goto aQ
aR:
	m.StepsLeft = b - 1
	dM = Fn9247(m, a4, aj)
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
	dP = *(*int32)(unsafe.Add(a, _consts[69]))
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
	en = *(*int32)(unsafe.Add(a, _consts[69]))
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
	er = Fn6126(m, v, 67108864, a9, ba)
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
	Fn10591(m, w, 4899, an, bb)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn11374(m, au)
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
	e6 = Fn10567(m, x)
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
	Fn10577(m, x, as, av)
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
	fb = *(*int32)(unsafe.Add(a, _consts[56]))
	if fb != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11378(m, T+12)
	a = m.M
	b = m.StepsLeft
	goto l
bJ:
	m.StepsLeft = b - 1
	fd = Fn10567(m, x)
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
	Fn10577(m, x, as, bf)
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
	fu = *(*int32)(unsafe.Add(a, _consts[69]))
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
	fR = *(*int32)(unsafe.Add(a, _consts[69]))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+az&524287*20+17))))
	m.StepsLeft = b - 1
	cs = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	fU = Fn5538(m, bl, bh, bk, aA, cv, bn)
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
	Fn9248(m, t, Y, i, X, f)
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
	gw = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn11374(m, aF)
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
	gB = Fn10567(m, y)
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
	Fn10577(m, y, aD, aG)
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
	gG = *(*int32)(unsafe.Add(a, _consts[56]))
	if gG != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11378(m, Z+12)
	a = m.M
	b = m.StepsLeft
	goto m
cn:
	m.StepsLeft = b - 1
	gI = Fn10567(m, y)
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
	Fn10577(m, y, aD, br)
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
	Fn5120(m, e)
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
func Fn10690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, de, df, dg, dh, di, r, dj, dk, dl, dm, dn, do, dp, I, J int32
	var c, bG, s, t, bH, dq, dr, ds, dt, du, dv, dw, e, dx, dy, bI int32
	var x, K, dz, aL, dA, bJ, dB, dC, ad, u, dD, y, dE, ae, bK, bL int32
	var aM, aN, dF, bM, aO, dG, dH, dI, dJ, dK, bN, dL, dM, aP, aQ, dN int32
	var dO, dP, dQ, dR, dS, dT, aR, dU, bO, dV, dW, aS, dX, dY, bP, dZ int32
	var z, d0, bQ, bR, d1, d2, d3, d4, d5, d6, bS, d7, d8, d9, bT, ea int32
	var L, eb, ec, bU, bV, bW, ed, af, ag, N, ah, ee, aT, ef, eg, eh int32
	var ei, bX, O, P, Q, R, aU, S, d, aV, A, v, ej, bY, ek, aW int32
	var el, em, en, eo, ep, bZ, eq, er, aX, aY, es, et, eu, ev, ew, ex int32
	var ey, aZ, ez, b0, eA, eB, a0, eC, eD, b1, eE, B, eF, b2, b3, eG int32
	var eH, eI, eJ, eK, eL, b4, eM, eN, eO, b5, eP, b6, q, eQ, eR, b7 int32
	var b8, b9, eS, ai, aj, ak, al, eT, ca, eU, eV, eW, am, eX, a1, a2 int32
	var cb, cc, a3, C, eY, a4, eZ, e0, e1, e2, e3, cd, e4, e5, ce, cf int32
	var e6, e7, e8, e9, fa, fb, fc, cg, fd, fe, ch, ff, an, ao, fg, fh int32
	var ci, ap, fi, cj, fj, fk, ck, a5, fl, fm, fn, fo, fp, fq, fr, cl int32
	var fs, ft, fu, cm, fv, p, fw, fx, cn, fy, co, D, aq, fz, ar, fA int32
	var fB, as, T, U, fC, fD, fE, at, fF, cp, fG, cq, cr, E, au, av int32
	var aw, cs, fH, ct, a6, V, W, X, ax, fI, a7, a8, a9, ba, fJ, bb int32
	var bc, n, ay, az, aA, fK, bd, fL, fM, fN, fO, fP, cu, fQ, fR, be int32
	var bf, fS, fT, fU, fV, fW, fX, fY, bg, fZ, cv, f0, f1, bh, f2, f3 int32
	var cw, f4, F, f5, cx, cy, f6, f7, f8, f9, ga, gb, cz, gc, gd, ge int32
	var cA, gf, aB, gg, gh, cB, cC, gi, cD, gj, aC, aD, bi, aE, gk, cE int32
	var gl, aF, o, aG, Y, Z, aa, gm, cF, gn, bj, gp, gq, gr, gs, gt int32
	var cG, gu, gv, aH, cH, gw, gx, gy, gz, gA, gB, gC, cI, gD, gE, bk int32
	var gF, cJ, gG, gH, cK, gI, gJ, gK, gL, gM, gN, gO, cL, gP, gQ, gR int32
	var cM, gS, bl, gT, bm, gU, gV, ab, gW, cN, gX, gY, gZ, g0, g1, cO int32
	var g2, g3, aI, cP, g4, g5, g6, g7, g8, g9, ha, cQ, hb, hc, bn, hd int32
	var cR, he, hf, cS, hg, hh, hi, hj, hk, hl, hm, cT, hn, ho, hp, cU int32
	var hq, aJ, hr, cV, hs, ht, hu, hv, hw, bo, hx, hy, hz, ac, bp, cW int32
	var hA, hB, hC, hD, hE, hF, hG, bq, hH, hI, G, br, bs, hJ, cX, cY int32
	var hK, hL, bt, hM, bu, hN, hO, bv, hP, cZ, hQ, hR, hS, c0, c1, hT int32
	var hU, hV, hW, hX, hY, bw, hZ, h0, h1, h2, h3, h4, bx, h5, c2, c3 int32
	var by, h6, bz, c4, c5, c6, c7, c8, h7, c9, h8, h9, ia, ib, ic, bA int32
	var id, ie, ig, aK, bB, bC, ih, ii, ij, ik, il, im, in, bD, io, da int32
	var ip, iq, bE, ir, db, is, it, dc, dd, iu, iv, iw, ix, iy, iz, bF int32
	var iA, iB, iC, iD, iE, f, g, h, i, j, k, l, iF, iG, iH, iI int32
	var iJ, iK, w, iL, iM, iN int32
	H = 0
	de = m.G1
	if de == 2 {
		goto v
	}
	I = l0
	J = l1
	c = l2
	bG = H
	s = H
	t = H
	bH = H
w:
	dq = m.G1
	if dq == 2 {
		goto x
	}
	e = H
y:
	dx = m.G1
	if dx == 0 {
		goto z
	}
	x = bG
	K = bH
A:
	dz = m.G1
	if dz == 0 {
		goto B
	}
	aL = I
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	ad = aL
	u = J
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	aM = ad
	aN = x
G:
	dF = m.G1
	bM = 0
	if base.B2i32(dF == bM)|base.B2i32(e == bM) != 0 {
		goto H
	}
	L = u
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	N = aM
	ah = aN
K:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
M:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	bX = c
O:
	O = N
	P = L
	Q = bX
	R = ah
b:
	aU = O
	S = P
	d = Q
	aV = R
	A = s
	v = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = m.G1
	if S != 0 {
		goto Q
	}
	bY = 1
R:
	if bY != 0 {
		goto S
	}
	q = S
T:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	ak = aU
	al = aV
V:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
X:
	eV = m.G1
	if eV == 0 {
		goto Y
	}
	am = ak
Z:
	eX = m.G1
	if eX == 0 {
		goto aa
	}
	a3 = am
	C = al
ab:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	p = A
ad:
	fw = m.G1
	if fw == 0 {
		goto ae
	}
	D = a3
	aq = v
af:
	fz = m.G1
	if fz == 0 {
		goto ag
	}
	as = C
	T = p
	U = aq
ah:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	at = as
aj:
	fF = m.G1
	if fF == 0 {
		goto ak
	}
	cq = D
	cr = at
al:
	E = cq
	au = cr
	av = T
	aw = U
c:
	if E != 0 {
		goto am
	}
	cs = d + 16
an:
	fH = m.G1
	if fH != 0 {
		goto ao
	}
	ct = cs
ap:
	a6 = E
	V = au
	W = av
	X = aw
	ax = ct
g:
	fI = m.G1
	if fI == 0 {
		goto aq
	}
	a9 = a6
	ba = ax
ar:
	fJ = m.G1
	if fJ == 0 {
		aF = a9
		o = q
		aG = ba
		Y = V
		Z = W
		aa = X
		goto as
	}
	bb = a9
	bc = q
	n = ba
	ay = V
	az = W
	aA = X
at:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	aB = bc
av:
	gg = m.G1
	if gg == 0 {
		goto aw
	}
	bi = bb
	aE = n
ax:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	aF = bi
	o = aB
	aG = aE
	Y = ay
	Z = az
	aa = aA
as:
	gm = m.G1
	if o != 0 {
		goto aA
	}
	cF = 1
aB:
	if cF != 0 {
		goto aC
	}
	bm = aG
aD:
	gU = m.G1
	if gU == 0 {
		goto aE
	}
	ab = aF
aF:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
	aJ = bm
aH:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
aJ:
	h3 = m.G1
	if h3 == 0 {
		goto aK
	}
aL:
	c3 = ab
	by = aJ
aM:
	h6 = m.G1
	if h6 == 0 {
		goto aN
	}
	bz = c3
	c4 = o
	c5 = by
	c6 = Y
	c7 = Z
	c8 = aa
aO:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 12) != 0 {
		goto aP
	}
aQ:
	iE = m.G1
	if iE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 28
	di = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	dk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	do = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = dj
	J = dp
	c = dk
	bG = dl
	s = dm
	t = dn
	bH = do
	goto w
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = l
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = K
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 28
	m.StepsLeft = b
	return 0
x:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	e = dw
	goto y
z:
	dy = m.G0
	bI = dy - 16
	m.G0 = bI
	x = base.B2i32(2 <= uint32(I))
	K = bI
	goto A
B:
	if x != 0 {
		bz = I
		c4 = J
		c5 = c
		c6 = x
		c7 = s
		c8 = t
		goto aO
	}
	aL = base.B2i32(I == 0)
	goto C
D:
	if aL == 0 {
		goto aS
	}
aT:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(dC&8223 != 8194)
	u = 0
	goto E
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	dB = base.B2i32(bJ&-3 == 0)
	if bJ&-3 == 0 {
		bb = dB
		bc = J
		n = c
		ay = x
		az = s
		aA = t
		goto at
	}
	goto aT
F:
	if ad != 0 {
		O = ad
		P = u
		Q = c
		R = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+68)))
	dE = base.B2i32(y == 0)
	if y == 0 {
		O = y
		P = u
		Q = c
		R = dE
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
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	bL = base.B2i32(bK&30 != 2)
	if bK&30 != 2 {
		O = bL
		P = u
		Q = c
		R = ae
		goto b
	}
	aM = bL
	aN = ae
	goto G
H:
	aO = 0
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	aP = aO
	aQ = aO
aV:
	dN = m.G1
	if dN == 2 {
		goto aW
	}
	aR = aO
aX:
	dU = m.G1
	bO = 0
	if base.B2i32(dU == bO)|base.B2i32(aR == bO) != 0 {
		goto aY
	}
	aS = aQ
aZ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aR == 1) != 0 {
		goto a0
	}
	z = aP
a1:
	d0 = m.G1
	if d0 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		f = aM
		g = u
		h = c
		i = aN
		j = s
		k = t
		l = 0
		goto a
	}
	L = bT
	goto I
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bN)))
	dM = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aP = dL
	aQ = dM
	goto aV
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bR
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aP
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bT = 0
	goto h
aW:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aR = dT
	goto aX
aY:
	m.StepsLeft = b - 1
	dV = Fn5715(m, 48)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bQ = aQ
		bR = 0
		goto i
	}
	aS = dV
	goto aZ
a0:
	m.StepsLeft = b - 1
	dY = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dZ = m.G1
	if dZ == bP {
		bQ = aS
		bR = bP
		goto i
	}
	z = dY
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aS
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 19474448
	*(*int64)(unsafe.Add(a, uint32(z))) = 770
	bT = z
	goto h
J:
	ec = base.B2i32(c == 0)
	if c == 0 {
		af = c
		ag = ec
		goto d
	}
	bU = c & 3
	if bU != 0 {
		af = c
		ag = bU
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = base.B2i32(bV&31 != 28)
	if bV&31 != 28 {
		af = c
		ag = bW
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = ed
	ag = bW
d:
	N = af
	ah = ag
	goto K
L:
	aT = 1
	m.StepsLeft = b - 1
	Fn10591(m, N, 4913, L, aT)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == aT {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = aT
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	eh = Fn10683(m, c)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = 2
		goto a
	}
	bX = eh
	goto O
Q:
	bY = ej
	goto R
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 3) != 0 {
		goto a3
	}
	b6 = S
a4:
	q = b6
	goto T
a3:
	aW = 0
	el = m.G1
	if el == 2 {
		goto a5
	}
	aX = aW
	aY = aW
a6:
	es = m.G1
	if es == 2 {
		goto a7
	}
	aZ = aW
a8:
	ez = m.G1
	b0 = 0
	if base.B2i32(ez == b0)|base.B2i32(aZ == b0) != 0 {
		goto a9
	}
	a0 = aY
ba:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aZ == 1) != 0 {
		goto bb
	}
	B = aX
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		f = aU
		g = S
		h = d
		i = aV
		j = A
		k = v
		l = 3
		goto a
	}
	b6 = b5
	goto a4
a5:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	er = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aX = eq
	aY = er
	goto a6
k:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = b3
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aX
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	b5 = 0
	goto j
a7:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aZ = ey
	goto a8
a9:
	m.StepsLeft = b - 1
	eA = Fn5715(m, 48)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		b2 = aY
		b3 = 0
		goto k
	}
	a0 = eA
	goto ba
bb:
	m.StepsLeft = b - 1
	eD = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eE = m.G1
	if eE == b1 {
		b2 = a0
		b3 = b1
		goto k
	}
	B = eD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a0
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 19474448
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	b5 = B
	goto j
U:
	eR = base.B2i32(d == 0)
	if d == 0 {
		ai = d
		aj = eR
		goto e
	}
	b7 = d & 3
	if b7 != 0 {
		ai = d
		aj = b7
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = base.B2i32(b8&31 != 28)
	if b8&31 != 28 {
		ai = d
		aj = b9
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = eS
	aj = b9
e:
	ak = ai
	al = aj
	goto V
W:
	ca = 1
	m.StepsLeft = b - 1
	Fn10591(m, ak, 4913, q, ca)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == ca {
		f = ak
		g = q
		h = d
		i = al
		j = A
		k = v
		l = 4
		goto a
	}
	goto X
Y:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	am = base.B2i32(eW&1 == 0)
	goto Z
aa:
	if am == 0 {
		goto be
	}
	cb = am
	cc = al
bf:
	a6 = cb
	V = cc
	W = A
	X = v
	ax = d + 16
	goto g
bg:
	a3 = a2
	C = a1
	goto ab
be:
	a1 = d + 96
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 0 {
		goto bg
	}
	cb = a2
	cc = a1
	goto bf
ac:
	a4 = 0
	eZ = m.G1
	if eZ == 2 {
		goto bh
	}
	ce = a4
	cf = a4
bi:
	e6 = m.G1
	if e6 == 2 {
		goto bj
	}
	cg = a4
bk:
	fd = m.G1
	if fd == 0 {
		goto bl
	}
	an = ce
	ao = cf
bm:
	fg = m.G1
	if fg == 0 {
		goto bn
	}
	ap = an
bo:
	fi = m.G1
	cj = 0
	if base.B2i32(fi == cj)|base.B2i32(cg == cj) != 0 {
		goto bp
	}
	ck = ap
bq:
	a5 = ck
l:
	fl = m.G1
	if fl == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fv = m.G1
	if fv == 1 {
		f = a3
		g = q
		h = d
		i = C
		j = A
		k = v
		l = 5
		goto a
	}
	p = cm
	goto ad
bh:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 8
	e3 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = e4
	cf = e5
	goto bi
bs:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ap
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ao
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	cm = 0
	goto m
bj:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cg = fc
	goto bk
bl:
	fe = m.G0
	ch = fe - 16
	m.G0 = ch
	ff = *(*int32)(unsafe.Add(a, _consts[26]))
	an = ff
	ao = ch
	goto bm
bn:
	if an == 0 {
		goto bt
	}
	fh = *(*int32)(unsafe.Add(a, _consts[27]))
	if fh == 0 {
		a5 = an
		goto l
	}
	m.StepsLeft = b - 1
	ci = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ci
	ap = ci
	goto bo
bt:
	a5 = 20100960
	goto l
bp:
	m.StepsLeft = b - 1
	fj = Fn11085(m, ap)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bs
	}
	ck = fj
	goto bq
br:
	m.G0 = ao + 16
	cm = a5
	goto m
ae:
	if p == 0 {
		goto n
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if fx != 0 {
		goto n
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if cn == 0 {
		a6 = cn
		V = C
		W = p
		X = v
		ax = d + 16
		goto g
	}
n:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	co = 0
	D = co
	aq = base.B2i32(fy&1 == co)
	goto af
ag:
	if aq != 0 {
		E = D
		au = C
		av = p
		aw = aq
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	fA = base.B2i32(ar == 0)
	if ar == 0 {
		E = D
		au = ar
		av = p
		aw = fA
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(p)))
	as = ar
	T = fB
	U = K + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	fD = Fn9322(m, as, T, U)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = D
		g = q
		h = d
		i = as
		j = T
		k = U
		l = 6
		goto a
	}
	at = fD
	goto aj
ak:
	cp = base.B2i32(at == 0)
	if at == 0 {
		E = D
		au = cp
		av = T
		aw = U
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cq = fG
	cr = cp
	goto al
am:
	cs = E
	goto an
ao:
	ct = d
	goto ap
aq:
	a7 = ax + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		aU = a7
		S = q
		d = a8
		aV = V
		A = W
		v = X
		goto P
	}
	a9 = a7
	ba = a8
	goto ar
au:
	bd = 0
	fL = m.G1
	if fL == 2 {
		goto bu
	}
	be = bd
	bf = bd
bv:
	fS = m.G1
	if fS == 2 {
		goto bw
	}
	bg = bd
bx:
	fZ = m.G1
	cv = 0
	if base.B2i32(fZ == cv)|base.B2i32(bg == cv) != 0 {
		goto by
	}
	bh = bf
bz:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bg == 1) != 0 {
		goto bA
	}
	F = be
bB:
	f5 = m.G1
	if f5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gf = m.G1
	if gf == 1 {
		f = bb
		g = bc
		h = n
		i = ay
		j = az
		k = aA
		l = 7
		goto a
	}
	aB = cA
	goto av
bu:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	fR = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	be = fQ
	bf = fR
	goto bv
p:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = cy
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = be
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 8
	cA = 0
	goto o
bw:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bg = fY
	goto bx
by:
	m.StepsLeft = b - 1
	f0 = Fn5715(m, 48)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		cx = bf
		cy = 0
		goto p
	}
	bh = f0
	goto bz
bA:
	m.StepsLeft = b - 1
	f3 = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	cw = 1
	f4 = m.G1
	if f4 == cw {
		cx = bh
		cy = cw
		goto p
	}
	F = f3
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 19474448
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	cA = F
	goto o
aw:
	gh = base.B2i32(n == 0)
	if n == 0 {
		aC = gh
		aD = n
		goto f
	}
	cB = n & 3
	if cB != 0 {
		aC = cB
		aD = n
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	gi = base.B2i32(cC&31 != 28)
	if cC&31 != 28 {
		aC = gi
		aD = n
		goto f
	}
	cD = n + 4
	gj = *(*int32)(unsafe.Add(a, uint32(cD)))
	aC = cD
	aD = gj
f:
	bi = aC
	aE = aD
	goto ax
ay:
	cE = 1
	m.StepsLeft = b - 1
	Fn10591(m, aE, 4913, aB, cE)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cE {
		f = bi
		g = aB
		h = aE
		i = ay
		j = az
		k = aA
		l = 8
		goto a
	}
	goto az
aA:
	cF = gm
	goto aB
aC:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 9) != 0 {
		goto bD
	}
	bl = aG
bE:
	gT = m.G1
	if gT == 0 {
		c3 = aF
		by = bl
		goto aM
	}
	bm = bl
	goto aD
bD:
	bj = 0
	gp = m.G1
	if gp == 2 {
		goto bF
	}
	aH = bj
	cH = bj
bG:
	gw = m.G1
	if gw == 2 {
		goto bH
	}
	cI = bj
bI:
	gD = m.G1
	if gD == 0 {
		goto bJ
	}
	bk = cH
bK:
	gF = m.G1
	cJ = 0
	if base.B2i32(gF == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bL
	}
	cK = aH
bM:
	gI = m.G1
	if gI == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gS = m.G1
	if gS == 1 {
		f = aF
		g = o
		h = aG
		i = Y
		j = Z
		k = aa
		l = 9
		goto a
	}
	bl = cM
	goto bE
bF:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	gv = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aH = gu
	cH = gv
	goto bG
bO:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aH
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bk
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cM = 0
	goto q
bH:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cI = gC
	goto bI
bJ:
	gE = *(*int32)(unsafe.Add(a, _consts[30]))
	bk = gE
	goto bK
bL:
	m.StepsLeft = b - 1
	gG = Fn3907(m, bk, aH)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bO
	}
	cK = gG
	goto bM
bN:
	cM = cK
	goto q
aE:
	gV = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ab = gV
	goto aF
aG:
	cN = 0
	gX = m.G1
	if gX == 2 {
		goto bP
	}
	aI = ab
	cP = cN
bQ:
	g4 = m.G1
	if g4 == 2 {
		goto bR
	}
	cQ = cN
bS:
	hb = m.G1
	if hb == 0 {
		goto bT
	}
	bn = cP
bU:
	hd = m.G1
	cR = 0
	if base.B2i32(hd == cR)|base.B2i32(cQ == cR) != 0 {
		goto bV
	}
	cS = aI
bW:
	hg = m.G1
	if hg == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hq = m.G1
	if hq == 1 {
		f = ab
		g = o
		h = bm
		i = Y
		j = Z
		k = aa
		l = 10
		goto a
	}
	aJ = cU
	goto aH
bP:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 8
	g1 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	g3 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aI = g2
	cP = g3
	goto bQ
bY:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aI
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bn
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	cU = 0
	goto r
bR:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cQ = ha
	goto bS
bT:
	hc = *(*int32)(unsafe.Add(a, _consts[30]))
	bn = hc
	goto bU
bV:
	m.StepsLeft = b - 1
	he = Fn3907(m, bn, aI)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto bY
	}
	cS = he
	goto bW
bX:
	cU = cS
	goto r
aI:
	cV = 0
	hs = m.G1
	if hs == 2 {
		goto bZ
	}
	ac = o
	bp = 4914
	cW = cV
b0:
	hA = m.G1
	if hA == 2 {
		goto b1
	}
	bq = cV
b2:
	hH = m.G1
	if hH == 0 {
		goto b3
	}
	br = bp
	bs = cW
b4:
	hJ = m.G1
	cX = 0
	if base.B2i32(hJ == cX)|base.B2i32(bq == cX) != 0 {
		goto b5
	}
	bt = ac
b6:
	hM = m.G1
	if hM != 0 {
		goto b7
	}
	bu = base.B2i32(bt == 0)
b8:
	hN = m.G1
	if hN == 0 {
		goto b9
	}
	bv = bu
ca:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bq == 1) != 0 {
		goto cb
	}
cc:
	hR = m.G1
	if hR == 0 {
		goto cd
	}
ce:
	hS = m.G1
	if hS == 0 {
		goto cf
	}
s:
	h2 = m.G1
	if h2 == 1 {
		f = ab
		g = o
		h = aJ
		i = Y
		j = Z
		k = aa
		l = 11
		goto a
	}
	goto aJ
bZ:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 12
	hw = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(bo)))
	hy = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ac = hx
	bp = hy
	cW = hz
	goto b0
t:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = c1
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bs
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	goto s
b1:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bq = hG
	goto b2
b3:
	hI = m.G0
	G = hI - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	br = G + 4
	bs = G
	goto b4
b5:
	cY = 0
	m.StepsLeft = b - 1
	hK = Fn9345(m, ac, 2842, br, cY)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		c0 = ac
		c1 = cY
		goto t
	}
	bt = hK
	goto b6
b7:
	bu = bt
	goto b8
b9:
	if bu != 0 {
		goto ce
	}
	hO = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = hO
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn4979(m, bv, 16842757, 0)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hQ = m.G1
	if hQ == cZ {
		c0 = bv
		c1 = cZ
		goto t
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.G0 = bs + 16
	goto s
aK:
	h4 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 5 <= uint32(bx) {
		goto cg
	}
	c2 = 0
ch:
	m.StepsLeft = b - 1
	Fn5740(m, h4, int32(int64(c2)+int64(int32(12)<<(uint(bx)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, o, 24)
	a = m.M
	b = m.StepsLeft
	goto aL
cg:
	h5 = *(*int32)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[55])))
	c2 = h5 << 2
	goto ch
aN:
	m.G0 = K + 16
	m.StepsLeft = b
	return by
aP:
	c9 = 0
	h8 = m.G1
	if h8 == 2 {
		goto ci
	}
	aK = bz
	bB = c9
	bC = 1
cj:
	ih = m.G1
	if ih == 2 {
		goto ck
	}
	bD = c9
cl:
	io = m.G1
	da = 0
	if base.B2i32(io == da)|base.B2i32(bD == da) != 0 {
		goto cm
	}
	bE = aK
cn:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bD == 1) != 0 {
		goto co
	}
cp:
	it = m.G1
	if it == 0 {
		goto cq
	}
cr:
	iD = m.G1
	if iD == 1 {
		f = bz
		g = c4
		h = c5
		i = c6
		j = c7
		k = c8
		l = 12
		goto a
	}
	goto aQ
ci:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bA)))
	ie = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aK = id
	bB = ie
	bC = ig
	goto cj
u:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = dd
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dc
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 12
	goto cr
ck:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	bD = in
	goto cl
cm:
	m.StepsLeft = b - 1
	ip = Fn10738(m, aK, bB, bC)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		dc = aK
		dd = 0
		goto u
	}
	bE = ip
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5150(m, bE)
	a = m.M
	b = m.StepsLeft
	db = 1
	is = m.G1
	if is == db {
		dc = bE
		dd = db
		goto u
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10788(m *base.Module, l0 int32) int32 {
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
	cs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cr
	a6 = cv
	a7 = cw
	aG = cs
	K = ct
	a8 = cu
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
	c2 = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = c2
	ab = bp
	goto aT
aU:
	if aa == 0 {
		goto a0
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if c4 == 0 {
		aM = aa
		goto k
	}
	m.StepsLeft = b - 1
	bq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bq
	ac = bq
	goto aV
a0:
	aM = 20100960
	goto k
aW:
	m.StepsLeft = b - 1
	c6 = Fn11085(m, ac)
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
	dq = Fn9322(m, P, af, Q)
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
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
	an = dR
	ao = bP
	goto a9
ba:
	if an == 0 {
		goto bg
	}
	dT = *(*int32)(unsafe.Add(a, _consts[27]))
	if dT == 0 {
		aX = an
		goto n
	}
	m.StepsLeft = b - 1
	bQ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bQ
	ap = bQ
	goto bb
bg:
	aX = 20100960
	goto n
bc:
	m.StepsLeft = b - 1
	dV = Fn11085(m, ap)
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
	eg = Fn9322(m, U, as, V)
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
	eF = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = eF
	aC = b9
	goto bp
bq:
	if aB == 0 {
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, _consts[27]))
	if eH == 0 {
		a2 = aB
		goto q
	}
	m.StepsLeft = b - 1
	ca = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = ca
	aD = ca
	goto br
bw:
	a2 = 20100960
	goto q
bs:
	m.StepsLeft = b - 1
	eJ = Fn11085(m, aD)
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
	e3 = Fn9322(m, a4, aE, a5)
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
func Fn10879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, bD, bE, e int32
	var c, I, ay, P, az, k, g, bF, bG, bH, bI, bJ, bK, bL, p, bM int32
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
	c = l1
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
	aU = c + 16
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
	a2 = c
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
	m.StepsLeft = b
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
	c = bE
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
	m.StepsLeft = b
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
	Q = base.B2i32(c == 0)
	l = aA
	goto s
t:
	if Q != 0 {
		d = c
		q = Q
		r = P
		s = k
		h = g
		goto b
	}
	aB = c & 3
	if aB != 0 {
		d = c
		q = aB
		r = P
		s = k
		h = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = base.B2i32(R&31 != 28)
	if R&31 != 28 {
		d = c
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
	ad = c + 16
	goto g
am:
	ak = aD
	goto w
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
		C = c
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
	b7 = *(*int32)(unsafe.Add(a, _consts[26]))
	T = b7
	U = aJ
	goto as
at:
	if T == 0 {
		goto az
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if b9 == 0 {
		am = T
		goto h
	}
	m.StepsLeft = b - 1
	aK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	V = aK
	goto au
az:
	am = 20100960
	goto h
av:
	m.StepsLeft = b - 1
	cb = Fn11085(m, V)
	a = m.M
	b = m.StepsLeft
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
		ad = c + 16
		goto g
	}
j:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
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
	an = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	m.StepsLeft = b - 1
	cv = Fn9322(m, J, X, K)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		B = e
		C = c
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
		d = c
		q = cB
		r = ac
		s = w
		h = x
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cC = base.B2i32(n == 0)
	if n == 0 {
		d = c
		q = n
		r = cC
		s = w
		h = x
		goto b
	}
	aZ = n & 3
	if aZ != 0 {
		d = c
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
	a1 = c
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
	cJ = *(*int32)(unsafe.Add(a, _consts[72]))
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
	m.StepsLeft = b - 1
	cL = Fn9322(m, y, L, z)
	a = m.M
	b = m.StepsLeft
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
	cO = *(*int32)(unsafe.Add(a, _consts[58]))
	if d == cO {
		f = 8193
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[52]))
	if d == cP {
		f = 8194
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if d == cQ {
		f = 8196
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, _consts[30]))
	if d == cR {
		f = 8200
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[73]))
	if d == cS {
		f = 8208
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[74]))
	if d == cT {
		f = 8256
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[75]))
	if d == cU {
		f = 8448
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, _consts[76]))
	if d == cV {
		f = 8704
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[77]))
	if d == cW {
		f = 9216
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, _consts[78]))
	if d == cX {
		f = 10240
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[79]))
	if cY != d {
		goto d
	}
	f = 12288
a:
	a8 = *(*int32)(unsafe.Add(a, _consts[56]))
	if a8 != 0 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	c3 = *(*int32)(unsafe.Add(a, _consts[80]))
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
	m.StepsLeft = b - 1
	dn = Fn3907(m, bd, af)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	dD = Fn3927(m, ag, e)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	d0 = Fn10509(m, ai)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	d4 = Fn9894(m, d3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4995(m, 3, 16806232, A)
	a = m.M
	b = m.StepsLeft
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
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[81]))))
	el = N | ek
	*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[81]))) = uint16(el)
	goto d
ai:
	m.G0 = l + 16
	goto aj
}
func Fn10881(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var aA, H, aT, I, B, aU, aV, s, e, b5, b6, b7, b8, b9, ca, cb int32
	var n, cc, aW, aX, aY, h, cd, t, ce, aZ, cf, cg, c, Y, d, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aB, ct, a0, aC, cu int32
	var a1, aD, cv, cw, cx, cy, cz, a2, cA, cB, a3, a4, cC, cD, cE, cF int32
	var cG, cH, cI, a5, cJ, cK, a6, cL, Z, aa, cM, cN, a7, ab, cO, a8 int32
	var cP, cQ, a9, aE, cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, c0, bb int32
	var c1, i, c2, c3, c4, c5, bc, C, ac, c6, ad, c7, c8, ae, J, K int32
	var c9, da, bd, db, af, dc, be, dd, bf, bg, D, ag, ah, ai, de, bh int32
	var bi, bj, bk, aF, L, E, aj, df, bl, dg, f, ak, dh, aG, bm, aH int32
	var di, aI, dj, dk, dl, dm, dn, bn, do, dp, bo, bp, dq, dr, ds, dt int32
	var du, dv, dw, bq, dx, dy, br, dz, al, am, dA, dB, bs, an, dC, bt int32
	var dD, dE, bu, aJ, dF, dG, dH, dI, dJ, dK, dL, bv, dM, dN, dO, bw int32
	var dP, j, dQ, dR, bx, dS, by, F, ao, dT, aK, dU, ap, N, O, dV int32
	var dW, dX, aq, dY, dZ, bz, G, ar, as, at, bA, d0, bB, au, o, p int32
	var q, P, d1, bC, aL, aM, av, bD, bE, bF, bG, bH, aN, bI, bJ, aO int32
	var bK, bL, aP, bM, bN, d2, aQ, aw, bO, r, ax, d3, bP, d4, d5, Q int32
	var d6, R, d7, aR, bQ, aS, d8, d9, ay, az, ea, eb, S, T, U, V int32
	var W, X, ec, ed, ee, u, v, w, x, y, z, A, ef, eg, eh, ei int32
	var ej, ek, k, el, em, en int32
	l = 0
	bR = m.G1
	if bR == 2 {
		goto r
	}
	aA = l0
	H = l1
	aT = l
	I = l
	B = l
	aU = l
	aV = l
	s = l
	e = l
s:
	b5 = m.G1
	if b5 == 2 {
		goto t
	}
	n = l
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	aY = aT
	h = aV
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	c = aA
	Y = aY
	d = aU
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	aB = Y
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	aC = aB
C:
	cu = m.G1
	a1 = 0
	if base.B2i32(cu == a1)|base.B2i32(n == a1) != 0 {
		goto D
	}
	i = I
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	C = aC
	ac = B
G:
	c6 = m.G1
	if c6 == 0 {
		goto H
	}
	ae = i
	J = ac
	K = s
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	af = ae
K:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	bf = C
	bg = af
M:
	D = bf
	ag = bg
	ah = J
	ai = K
d:
	de = m.G1
	if de != 0 {
		goto N
	}
	bh = c + 16
	if D != 0 {
		goto O
	}
	bi = bh
P:
	bj = bh
	bk = bi
Q:
	aF = bj
	L = ah
	E = ai
	aj = bk
g:
	df = m.G1
	if df == 0 {
		goto R
	}
	f = aj
	ak = aF
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	aH = ak
U:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(n == 2) != 0 {
		goto V
	}
	j = L
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	F = aH
	ao = E
Y:
	dT = m.G1
	if dT == 0 {
		goto Z
	}
	ap = j
	N = ao
	O = e
aa:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	aq = ap
ac:
	dY = m.G1
	if dY == 0 {
		goto ad
	}
	bz = F
ae:
	G = bz
	ar = aq
	as = N
	at = O
e:
	if G != 0 {
		goto af
	}
	bA = f + 16
ag:
	d0 = m.G1
	if d0 != 0 {
		goto ah
	}
	bB = bA
ai:
	au = G
	o = ar
	p = as
	q = at
	P = bB
h:
	d1 = m.G1
	if d1 == 0 {
		goto aj
	}
	r = P
	ax = au
ak:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 4) != 0 {
		goto al
	}
	Q = d
am:
	d6 = m.G1
	if d6 == 0 {
		goto an
	}
	ay = ax
	az = Q
ao:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(n == 5) != 0 {
		goto ap
	}
aq:
	S = r
	T = ay
	U = o
	V = az
	W = p
	X = q
c:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(n == 6) != 0 {
		goto ar
	}
i:
	ee = m.G1
	if ee == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 36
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
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = bW
	H = b4
	aT = bX
	I = bY
	B = bZ
	aU = b0
	aV = b1
	s = b2
	e = b3
	goto s
b:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = A
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = z
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 36
	m.StepsLeft = b
	return
t:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	n = cb
	goto u
v:
	aW = m.G0
	aX = aW - 16
	m.G0 = aX
	aY = aW
	h = aX
	goto w
x:
	t = aA
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto f
	}
	if t&3 != 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if ce&31 != 28 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t+68)))
	switch aZ {
	case 0, 10:
		goto i
	default:
		t = aZ
		goto au
	}
av:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, _consts[58]))
	c = t
	Y = base.B2i32(cg == t)
	d = cf
	goto y
f:
	goto av
z:
	if Y != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[52]))
	if ci == c {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, _consts[29]))
	if cj == c {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[30]))
	if ck == c {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[73]))
	if cl == c {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[74]))
	if cm == c {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, _consts[75]))
	if cn == c {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[76]))
	if co == c {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[77]))
	if cp == c {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[78]))
	if cq == c {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[79]))
	if cr != c {
		S = Y
		T = I
		U = B
		V = d
		W = s
		X = e
		goto c
	}
a:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = base.B2i32(cs&1 == 0)
	goto A
B:
	if aB == 0 {
		goto aw
	}
ax:
	aF = I
	L = B
	E = s
	aj = c + 16
	goto g
ay:
	aC = a0
	goto C
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a0 != 0 {
		goto ay
	}
	goto ax
D:
	aD = 0
	cv = m.G1
	if cv == 2 {
		goto az
	}
	a3 = aD
	a4 = aD
aA:
	cC = m.G1
	if cC == 2 {
		goto aB
	}
	a5 = aD
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	Z = a3
	aa = a4
aE:
	cM = m.G1
	if cM == 0 {
		goto aF
	}
	ab = Z
aG:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(a5 == a8) != 0 {
		goto aH
	}
	a9 = ab
aI:
	aE = a9
j:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c1 = m.G1
	if c1 == 1 {
		u = aC
		v = I
		w = B
		x = d
		y = s
		z = e
		A = 0
		goto b
	}
	i = bb
	goto E
az:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cA
	a4 = cB
	goto aA
aK:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aa
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	bb = 0
	goto k
aB:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto aC
aD:
	cK = m.G0
	a6 = cK - 16
	m.G0 = a6
	cL = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = cL
	aa = a6
	goto aE
aF:
	if Z == 0 {
		goto aL
	}
	cN = *(*int32)(unsafe.Add(a, _consts[27]))
	if cN == 0 {
		aE = Z
		goto j
	}
	m.StepsLeft = b - 1
	a7 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a7
	ab = a7
	goto aG
aL:
	aE = 20100960
	goto j
aH:
	m.StepsLeft = b - 1
	cP = Fn11085(m, ab)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aK
	}
	a9 = cP
	goto aI
aJ:
	m.G0 = aa + 16
	bb = aE
	goto k
F:
	if i == 0 {
		goto l
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if c3 != 0 {
		goto l
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if c4 == 0 {
		aF = i
		L = B
		E = s
		aj = c + 16
		goto g
	}
l:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = 0
	C = bc
	ac = base.B2i32(c5&1 == bc)
	goto G
H:
	if ac != 0 {
		D = C
		ag = i
		ah = ac
		ai = s
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+96)))
	c7 = base.B2i32(ad == 0)
	if ad == 0 {
		D = C
		ag = i
		ah = ad
		ai = c7
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = c8
	J = ad
	K = h + 4
	goto I
J:
	m.StepsLeft = b - 1
	da = Fn9322(m, J, ae, K)
	a = m.M
	b = m.StepsLeft
	bd = 1
	db = m.G1
	if db == bd {
		u = C
		v = ae
		w = J
		x = d
		y = K
		z = e
		A = bd
		goto b
	}
	af = da
	goto K
L:
	be = base.B2i32(af == 0)
	if af == 0 {
		D = C
		ag = be
		ah = J
		ai = K
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = dd
	bg = be
	goto M
N:
	bj = ag
	bk = D
	goto Q
O:
	bi = D
	goto P
R:
	bl = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+2)))
	f = bl
	ak = base.B2i32(dg&1 == 0)
	goto S
T:
	if ak == 0 {
		goto aM
	}
	bm = ak
aN:
	au = bm
	o = L
	p = E
	q = e
	P = f + 16
	goto h
aO:
	aH = aG
	goto U
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aG != 0 {
		goto aO
	}
	bm = aG
	goto aN
V:
	aI = 0
	dj = m.G1
	if dj == 2 {
		goto aP
	}
	bo = aI
	bp = aI
aQ:
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	bq = aI
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	al = bo
	am = bp
aU:
	dA = m.G1
	if dA == 0 {
		goto aV
	}
	an = al
aW:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(bq == bt) != 0 {
		goto aX
	}
	bu = an
aY:
	aJ = bu
m:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dP = m.G1
	if dP == 1 {
		u = f
		v = aH
		w = L
		x = d
		y = E
		z = e
		A = 2
		goto b
	}
	j = bw
	goto W
aP:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bn)))
	dp = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = do
	bp = dp
	goto aQ
a0:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = am
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bw = 0
	goto n
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bq = dw
	goto aS
aT:
	dy = m.G0
	br = dy - 16
	m.G0 = br
	dz = *(*int32)(unsafe.Add(a, _consts[26]))
	al = dz
	am = br
	goto aU
aV:
	if al == 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, _consts[27]))
	if dB == 0 {
		aJ = al
		goto m
	}
	m.StepsLeft = b - 1
	bs = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bs
	an = bs
	goto aW
a1:
	aJ = 20100960
	goto m
aX:
	m.StepsLeft = b - 1
	dD = Fn11085(m, an)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a0
	}
	bu = dD
	goto aY
aZ:
	m.G0 = am + 16
	bw = aJ
	goto n
X:
	if j == 0 {
		goto o
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if dR != 0 {
		goto o
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if bx == 0 {
		au = bx
		o = j
		p = E
		q = e
		P = f + 16
		goto h
	}
o:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	by = 0
	F = by
	ao = base.B2i32(dS&1 == by)
	goto Y
Z:
	if ao != 0 {
		G = F
		ar = j
		as = ao
		at = e
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aK == 0 {
		G = F
		ar = j
		as = aK
		at = e
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = dU
	N = aK
	O = h + 12
	goto aa
ab:
	m.StepsLeft = b - 1
	dW = Fn9322(m, N, ap, O)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		u = f
		v = F
		w = ap
		x = d
		y = N
		z = O
		A = 3
		goto b
	}
	aq = dW
	goto ac
ad:
	if aq == 0 {
		G = F
		ar = aq
		as = N
		at = O
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = dZ
	goto ae
af:
	bA = G
	goto ag
ah:
	bB = f
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if aM <= aL {
		aQ = aL
		goto p
	}
	if 174 < uint32(d) {
		goto a2
	}
	av = d
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	bE = 2
	bF = bD + aM<<(uint(bE)%32)
	bG = 1
	bH = aM - bG
	aN = av & bH
	bI = *(*int32)(unsafe.Add(a, uint32(bF+aN<<(uint(bE)%32))))
	if av != int32(uint32(bI)>>(uint(bG)%32)) {
		goto a4
	}
	bN = aN
a5:
	d2 = *(*int32)(unsafe.Add(a, uint32(bD+bN<<2)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = d2
	aQ = 1
p:
	if aQ == 0 {
		S = P
		T = au
		U = o
		V = d
		W = p
		X = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bO = base.B2i32(aw == 0)
	if aw == 0 {
		S = aw
		T = bO
		U = o
		V = d
		W = p
		X = q
		goto c
	}
	r = aw
	ax = bO
	goto ak
a2:
	av = int32(uint32(d) >> 4)
	goto a3
a4:
	bJ = aN
	aO = 1
	bK = bI
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK&1 == 0 {
		aQ = aL
		goto p
	}
	bL = 1
	aP = (bJ + aO) & bH
	bM = *(*int32)(unsafe.Add(a, uint32(bF+aP<<2)))
	if av != int32(uint32(bM)>>(uint(bL)%32)) {
		bJ = aP
		aO = aO + bL
		bK = bM
		goto a6
	}
	bN = aP
	goto a5
al:
	bP = 0
	m.StepsLeft = b - 1
	d4 = Fn10835(m, c, d, bP, bP)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		u = r
		v = ax
		w = o
		x = d
		y = p
		z = q
		A = 4
		goto b
	}
	Q = d4
	goto am
an:
	if Q == 0 {
		aR = ax
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if R == 0 {
		aR = R
		goto q
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if d7&15 != 7 {
		bQ = R
		aS = Q
		goto a7
	}
	aR = R
q:
	bQ = aR
	aS = 0
a7:
	if r == aS {
		S = r
		T = bQ
		U = o
		V = aS
		W = p
		X = q
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ay = d9
	az = d8
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn10879(m, r, ay, az)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		u = r
		v = ay
		w = o
		x = az
		y = p
		z = q
		A = 5
		goto b
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4303(m, c, 4951, H)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		u = S
		v = T
		w = U
		x = V
		y = W
		z = X
		A = 6
		goto b
	}
	goto i
as:
	m.G0 = h + 16
	goto at
}
func Fn10893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dl, dm, dn, do, dp, w, dq, dr, ds, dt, du, dv, dw, dx, c int32
	var p, q, H, bw, bx, ag, by, dy, dz, dA, dB, dC, dD, dE, e, dF int32
	var dG, bz, bA, aG, x, Q, dH, dI, dJ, ah, dK, dL, bB, aH, dM, dN int32
	var dO, dP, dQ, bC, dR, dS, bD, bE, dT, dU, dV, dW, dX, dY, dZ, bF int32
	var d0, d1, bG, d2, ai, aj, d3, d4, bH, ak, d5, bI, d6, d7, bJ, aI int32
	var d8, d9, ea, eb, ec, ed, ee, bK, ef, eg, eh, bL, ei, y, ej, ek int32
	var bM, aJ, aK, aL, el, em, bN, en, bO, aM, al, eo, bP, d, f, ep int32
	var aN, bQ, eq, er, aO, aP, am, bR, bS, bT, bU, bV, aQ, bW, bX, bY int32
	var aR, bZ, aS, b0, b1, es, aT, et, eu, z, ev, ew, ex, s, ey, R int32
	var ez, eA, eB, eC, eD, an, eE, eF, eG, eH, A, aU, aV, aW, eI, eJ int32
	var eK, eL, eM, eN, eO, ao, eP, b2, b3, eQ, eR, D, eS, b4, eT, b5 int32
	var eU, b6, aX, E, eV, eW, b7, eX, b8, eY, aY, eZ, aZ, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ap, ch, a0, e0, ci, e1, e2, cj, e3, e4, a1 int32
	var a2, a3, a4, a5, e5, e6, e7, e8, e9, fa, aq, fb, fc, fd, ck, fe int32
	var t, ff, a6, fg, fh, fi, fj, fk, S, fl, fm, fn, fo, fp, I, T int32
	var J, cl, cm, fq, fr, fs, ft, fu, fv, fw, a7, fx, fy, cn, a8, co int32
	var fz, fA, cp, cq, ar, a9, U, fB, cr, fC, fD, ba, fE, fF, cs, fG int32
	var fH, ct, cu, fI, fJ, fK, fL, fM, fN, V, fO, fP, fQ, cv, fR, cw int32
	var fS, fT, as, fU, fV, bb, fW, fX, fY, fZ, f0, cx, f1, f2, cy, cz int32
	var f3, f4, f5, f6, f7, f8, f9, cA, ga, gb, cB, gc, at, au, gd, ge int32
	var cC, av, gf, cD, gg, gh, cE, bc, gi, gj, gk, gl, gm, gn, gp, cF int32
	var gq, gr, gs, cG, gt, B, gu, gv, cH, bd, be, bf, gw, gx, gy, cI int32
	var aw, ax, gz, cJ, bg, gA, gB, gC, F, W, bh, ay, gD, gE, v, gF int32
	var gG, gH, o, gI, gJ, X, gK, cK, gL, gM, gN, u, gO, bi, gP, gQ int32
	var gR, gS, gT, Y, gU, gV, gW, gX, gY, K, Z, L, cL, cM, gZ, g0 int32
	var g1, g2, g3, g4, g5, bj, g6, g7, cN, bk, cO, g8, g9, cP, cQ, az int32
	var bl, aa, ha, cR, hb, hc, bm, hd, he, cS, hf, hg, cT, cU, hh, hi int32
	var hj, hk, hl, hm, ab, hn, ho, hp, cV, hq, cW, hr, hs, aA, ht, hu int32
	var bn, hv, hw, hx, hy, hz, cX, hA, hB, cY, cZ, hC, hD, hE, hF, hG int32
	var hH, hI, c0, hJ, hK, c1, hL, aB, aC, hM, hN, c2, aD, hO, c3, hP int32
	var hQ, c4, bo, hR, hS, hT, hU, hV, hW, hX, c5, hY, hZ, h0, c6, h1 int32
	var G, h2, h3, h4, h5, h6, h7, c7, aE, h8, c8, bp, h9, ia, ib, bq int32
	var c9, ic, br, id, ie, ig, ih, ii, ac, ij, ik, il, im, in, N, ad int32
	var O, da, db, io, ip, iq, ir, is, it, iu, bs, iv, iw, dc, bt, dd int32
	var ix, iy, de, df, aF, bu, ae, iz, dg, iA, iB, bv, iC, iD, dh, iE int32
	var iF, di, dj, iG, iH, iI, iJ, iK, iL, af, iM, iN, iO, iP, r, iQ int32
	var g, h, i, j, k, l, n, iR, iS, iT, iU, iV, iW, C, iX, iY int32
	var iZ int32
	var dk int64
	P = 0
	dl = m.G1
	if dl == 2 {
		goto B
	}
	c = l0
	p = l1
	q = l2
	H = l3
	bw = P
	bx = P
	ag = P
	by = P
C:
	dy = m.G1
	if dy == 2 {
		goto D
	}
	e = P
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	aG = bw
	x = bx
	Q = by
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	ah = aG
I:
	dK = m.G1
	if dK|ah == 0 {
		aM = ag
		al = c + 16
		goto i
	}
	dL = m.G1
	bB = 0
	if base.B2i32(dL == bB)|base.B2i32(e == bB) != 0 {
		goto J
	}
	y = ah
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	aL = ag
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	bO = y
O:
	aM = aL
	al = bO
i:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	d = al
	f = aM
Q:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	z = H
S:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	s = x
U:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	t = q
W:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	cw = p
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	as = cw
aa:
	fU = m.G1
	if fU|as == 0 {
		aw = z
		ax = c + 16
		goto j
	}
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	B = as
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	bf = z
ae:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	cI = B
ag:
	aw = bf
	ax = cI
j:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	bg = ax
ai:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	gC = m.G1
	if gC == 0 {
		r = s
		goto b
	}
	F = bg
	W = t
	bh = aw
	ay = s
al:
	gD = m.G1
	if gD == 0 {
		goto am
	}
	v = bh
an:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	o = ay
ap:
	gI = m.G1
	if gI == 0 {
		goto aq
	}
	X = W
ar:
	gK = m.G1
	if X != 0 {
		goto as
	}
	cK = 1
at:
	if cK != 0 {
		goto au
	}
	bq = F
	c9 = X
av:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 14) != 0 {
		goto aw
	}
ax:
	r = o
b:
	iQ = m.G1
	if iQ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 32
	dp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(w)+16))
	du = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = dq
	p = dx
	q = dr
	H = ds
	bw = dt
	bx = du
	ag = dv
	by = dw
	goto C
a:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = n
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = Q
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 32
	m.StepsLeft = b
	return 0
D:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	e = dE
	goto E
F:
	dG = m.G0
	bz = dG - 16
	m.G0 = bz
	bA = 0
	aG = base.B2i32(q == bA)
	x = bA
	Q = bz
	goto G
H:
	if aG != 0 {
		r = x
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dI == 0 {
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		ah = base.B2i32(dJ&64 == 0)
		goto I
	}
	r = q
	goto b
J:
	aH = 0
	dM = m.G1
	if dM == 2 {
		goto az
	}
	bD = aH
	bE = aH
aA:
	dT = m.G1
	if dT == 2 {
		goto aB
	}
	bF = aH
aC:
	d0 = m.G1
	if d0 == 0 {
		goto aD
	}
	ai = bD
	aj = bE
aE:
	d3 = m.G1
	if d3 == 0 {
		goto aF
	}
	ak = ai
aG:
	d5 = m.G1
	bI = 0
	if base.B2i32(d5 == bI)|base.B2i32(bF == bI) != 0 {
		goto aH
	}
	bJ = ak
aI:
	aI = bJ
k:
	d8 = m.G1
	if d8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ei = m.G1
	if ei == 1 {
		g = p
		h = q
		i = H
		j = ah
		k = x
		l = ag
		n = 0
		goto a
	}
	y = bL
	goto K
az:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)))
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = dR
	bE = dS
	goto aA
aK:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ak
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aj
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	bL = 0
	goto l
aB:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bF = dZ
	goto aC
aD:
	d1 = m.G0
	bG = d1 - 16
	m.G0 = bG
	d2 = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = d2
	aj = bG
	goto aE
aF:
	if ai == 0 {
		goto aL
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if d4 == 0 {
		aI = ai
		goto k
	}
	m.StepsLeft = b - 1
	bH = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bH
	ak = bH
	goto aG
aL:
	aI = 20100960
	goto k
aH:
	m.StepsLeft = b - 1
	d6 = Fn11085(m, ak)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aK
	}
	bJ = d6
	goto aI
aJ:
	m.G0 = aj + 16
	bL = aI
	goto l
L:
	ek = base.B2i32(y == 0)
	if y == 0 {
		aK = ek
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if bM != 0 {
		aK = bM
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if aJ != 0 {
		aK = aJ
		goto c
	}
	aM = aJ
	al = c + 16
	goto i
c:
	aL = aK
	goto M
N:
	m.StepsLeft = b - 1
	em = Fn10757(m, c, y)
	a = m.M
	b = m.StepsLeft
	bN = 1
	en = m.G1
	if en == bN {
		g = p
		h = q
		i = H
		j = y
		k = x
		l = aL
		n = bN
		goto a
	}
	bO = em
	goto O
P:
	bP = *(*int32)(unsafe.Add(a, uint32(al+24)))
	d = bP
	f = base.B2i32(bP == 0)
	goto Q
R:
	if f == 0 {
		goto aM
	}
	if H == 0 {
		r = x
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = eu
	goto S
aM:
	aN = 0
	bQ = d + 20
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if eq&1 == aN {
		goto aN
	}
	aO = bQ
aO:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP <= 0 {
		aT = aN
		goto m
	}
	if 174 < uint32(p) {
		goto aP
	}
	am = p
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	bS = 2
	bT = bR + aP<<(uint(bS)%32)
	bU = 1
	bV = aP - bU
	aQ = am & bV
	bW = *(*int32)(unsafe.Add(a, uint32(bT+aQ<<(uint(bS)%32))))
	if am != int32(uint32(bW)>>(uint(bU)%32)) {
		goto aR
	}
	b1 = aQ
aS:
	es = *(*int32)(unsafe.Add(a, uint32(bR+b1<<2)))
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = es
	aT = 1
m:
	if aT == 0 {
		F = p
		W = q
		bh = H
		ay = x
		goto al
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = et
	goto b
aN:
	er = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aO = er
	goto aO
aP:
	am = int32(uint32(p) >> 4)
	goto aQ
aR:
	bX = aQ
	bY = bW
	aR = 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY&1 == 0 {
		aT = aN
		goto m
	}
	bZ = 1
	aS = (bX + aR) & bV
	b0 = *(*int32)(unsafe.Add(a, uint32(bT+aS<<2)))
	if am != int32(uint32(b0)>>(uint(bZ)%32)) {
		bX = aS
		bY = b0
		aR = aR + bZ
		goto aT
	}
	b1 = aS
	goto aS
T:
	m.StepsLeft = b - 1
	ew = Fn10776(m, q, z, c)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = p
		h = q
		i = z
		j = d
		k = x
		l = f
		n = 2
		goto a
	}
	s = ew
	goto U
V:
	R = 0
	ez = m.G1
	if ez == 2 {
		goto aU
	}
	A = R
	aU = R
	aV = R
	aW = R
aV:
	eI = m.G1
	if eI == 2 {
		goto aW
	}
	ao = R
aX:
	eP = m.G1
	b2 = 0
	if base.B2i32(eP == b2)|base.B2i32(ao == b2) != 0 {
		goto aY
	}
	D = aW
aZ:
	eS = m.G1
	if eS == 0 {
		goto a0
	}
	aX = aU
	E = aV
a1:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ao == 1) != 0 {
		goto a2
	}
	b8 = aX
a3:
	eY = m.G1
	if eY == 0 {
		goto a4
	}
	aY = b8
a5:
	eZ = m.G1
	if eZ == 0 {
		goto a6
	}
	ap = A
	ch = aY
	a0 = E
a7:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(ao == 2) != 0 {
		goto a8
	}
	cj = ap
a9:
	e3 = m.G1
	if e3 == 0 {
		goto ba
	}
n:
	e4 = m.G1
	if e4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fe = m.G1
	if fe == 1 {
		g = p
		h = q
		i = z
		j = d
		k = s
		l = f
		n = 3
		goto a
	}
	t = ck
	goto W
aU:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 16
	eD = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	eF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = eE
	aU = eH
	aV = eF
	aW = eG
	goto aV
d:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a5
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	ck = 0
	goto o
aW:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	ao = eO
	goto aX
aY:
	b3 = 0
	m.StepsLeft = b - 1
	eQ = Fn5552(m, b3, 16, 19475840)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		a1 = A
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = b3
		goto d
	}
	D = eQ
	goto aZ
a0:
	b4 = D + 20
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	b5 = eT & 1
	if b5 != 0 {
		goto bc
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = eU
bd:
	aX = b5
	E = b6
	goto a1
bc:
	b6 = b4
	goto bd
a2:
	m.StepsLeft = b - 1
	eW = Fn8256(m, D)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eX = m.G1
	if eX == b7 {
		a1 = A
		a2 = aX
		a3 = E
		a4 = D
		a5 = b7
		goto d
	}
	b8 = eW
	goto a3
a4:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(E))) = dk
	aY = base.B2i32(A <= 0)
	goto a5
a6:
	if aY != 0 {
		goto n
	}
	aZ = 2
	b9 = 3
	ca = int32(uint32(A) >> (uint(b9) % 32))
	cb = ca | int32(uint32(int32(uint32(A)>>(uint(aZ)%32))|A|ca)>>(uint(aZ)%32))
	cc = 4
	cd = cb | int32(uint32(cb)>>(uint(cc)%32))
	ce = cd | int32(uint32(cd)>>8)
	cf = int32(uint32(ce) >> 16)
	cg = (ce|cf)<<(uint(aZ)%32) + cc
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	ap = cg << (uint(b9) % 32)
	ch = cf
	a0 = E + 12
	goto a7
a8:
	ci = 1
	m.StepsLeft = b - 1
	e1 = Fn5554(m, ci, ap)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == ci {
		a1 = ap
		a2 = ch
		a3 = a0
		a4 = D
		a5 = 2
		goto d
	}
	cj = e1
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cj
	goto n
bb:
	ck = D
	goto o
X:
	a6 = 0
	fg = m.G1
	if fg == 2 {
		goto be
	}
	I = t
	T = p
	J = s
	cl = a6
	cm = a6
bf:
	fq = m.G1
	if fq == 2 {
		goto bg
	}
	a7 = a6
bh:
	fx = m.G1
	if fx == 0 {
		goto bi
	}
	ar = T
	a9 = cl
	U = cm
bj:
	fB = m.G1
	cr = 0
	if base.B2i32(fB == cr)|base.B2i32(a7 == cr) != 0 {
		goto bk
	}
bl:
	fD = m.G1
	if fD == 0 {
		goto bm
	}
	ba = ar
bn:
	fE = m.G1
	if fE == 0 {
		goto bo
	}
bp:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(a7 == 1) != 0 {
		goto bq
	}
e:
	fH = m.G1
	if fH == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fR = m.G1
	if fR == 1 {
		g = p
		h = t
		i = z
		j = d
		k = s
		l = f
		n = 4
		goto a
	}
	cw = cv
	goto Y
be:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	fm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(S)+16))
	I = fl
	T = fm
	J = fn
	cl = fp
	cm = fo
	goto bf
q:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cu
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = I
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a9
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	cv = 0
	goto p
bg:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a7 = fw
	goto bh
bi:
	fy = m.G0
	cn = 16
	a8 = fy - cn
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = I
	co = I + 20
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(I+cn))))
	if fz&1 == 0 {
		goto bs
	}
	cp = co
bt:
	if 174 < uint32(T) {
		goto bu
	}
	cq = T
bv:
	ar = cq
	a9 = cp
	U = a8
	goto bj
bs:
	fA = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = fA
	goto bt
bu:
	cq = int32(uint32(T) >> 4)
	goto bv
bk:
	m.StepsLeft = b - 1
	Fn9928(m, a9, ar, J)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ct = ar
		cu = 0
		goto q
	}
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
	ba = base.B2i32(J == 0)
	goto bn
bo:
	if ba != 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5546(m, I, J)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fG = m.G1
	if fG == cs {
		ct = ba
		cu = cs
		goto q
	}
	goto e
br:
	m.G0 = U + 16
	cv = 1
	goto p
Z:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = base.B2i32(fT&64 == 0)
	goto aa
ab:
	bb = 0
	fW = m.G1
	if fW == 2 {
		goto bw
	}
	cy = bb
	cz = bb
bx:
	f3 = m.G1
	if f3 == 2 {
		goto by
	}
	cA = bb
bz:
	ga = m.G1
	if ga == 0 {
		goto bA
	}
	at = cy
	au = cz
bB:
	gd = m.G1
	if gd == 0 {
		goto bC
	}
	av = at
bD:
	gf = m.G1
	cD = 0
	if base.B2i32(gf == cD)|base.B2i32(cA == cD) != 0 {
		goto bE
	}
	cE = av
bF:
	bc = cE
r:
	gi = m.G1
	if gi == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gt = m.G1
	if gt == 1 {
		g = as
		h = t
		i = z
		j = d
		k = s
		l = f
		n = 5
		goto a
	}
	B = cG
	goto ac
bw:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = f1
	cz = f2
	goto bx
bH:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = av
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = au
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cG = 0
	goto s
by:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	cA = f9
	goto bz
bA:
	gb = m.G0
	cB = gb - 16
	m.G0 = cB
	gc = *(*int32)(unsafe.Add(a, _consts[26]))
	at = gc
	au = cB
	goto bB
bC:
	if at == 0 {
		goto bI
	}
	ge = *(*int32)(unsafe.Add(a, _consts[27]))
	if ge == 0 {
		bc = at
		goto r
	}
	m.StepsLeft = b - 1
	cC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cC
	av = cC
	goto bD
bI:
	bc = 20100960
	goto r
bE:
	m.StepsLeft = b - 1
	gg = Fn11085(m, av)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bH
	}
	cE = gg
	goto bF
bG:
	m.G0 = au + 16
	cG = bc
	goto s
ad:
	gv = base.B2i32(B == 0)
	if B == 0 {
		be = gv
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if cH != 0 {
		be = cH
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if bd != 0 {
		be = bd
		goto f
	}
	aw = bd
	ax = c + 16
	goto j
f:
	bf = be
	goto ae
af:
	m.StepsLeft = b - 1
	gx = Fn10757(m, c, B)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = B
		h = t
		i = bf
		j = d
		k = s
		l = f
		n = 6
		goto a
	}
	cI = gx
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ax+24))) = t
	if t == 0 {
		r = s
		goto b
	}
	cJ = t & 3
	if cJ != 0 {
		r = s
		goto b
	}
	bg = cJ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5546(m, c, t)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = bg
		h = t
		i = aw
		j = d
		k = s
		l = f
		n = 7
		goto a
	}
	goto ak
am:
	if bh == 0 {
		r = ay
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	v = gE
	goto an
ao:
	m.StepsLeft = b - 1
	gG = Fn10776(m, W, v, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = F
		h = W
		i = v
		j = d
		k = ay
		l = f
		n = 8
		goto a
	}
	o = gG
	goto ap
aq:
	gJ = *(*int32)(unsafe.Add(a, _consts[56]))
	X = gJ
	goto ar
as:
	cK = gK
	goto at
au:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 9) != 0 {
		goto bJ
	}
	u = X
bK:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 10) != 0 {
		goto bL
	}
	cW = F
bM:
	hr = m.G1
	if hr == 0 {
		goto bN
	}
	aA = cW
bO:
	ht = m.G1
	if ht|aA == 0 {
		aE = c + 16
		goto t
	}
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 11) != 0 {
		goto bP
	}
	G = aA
bQ:
	h2 = m.G1
	if h2 == 0 {
		goto bR
	}
bS:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 12) != 0 {
		goto bT
	}
	c7 = G
bU:
	aE = c7
t:
	h8 = m.G1
	if h8 == 0 {
		goto bV
	}
	bp = aE
bW:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 13) != 0 {
		goto bX
	}
bY:
	ib = m.G1
	if ib == 0 {
		r = o
		goto b
	}
	bq = bp
	c9 = u
	goto av
bJ:
	m.StepsLeft = b - 1
	gM = Fn9951(m, d)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		g = F
		h = X
		i = v
		j = d
		k = o
		l = f
		n = 9
		goto a
	}
	u = gM
	goto bK
bL:
	bi = 0
	gP = m.G1
	if gP == 2 {
		goto bZ
	}
	K = u
	Z = F
	L = o
	cL = bi
	cM = bi
b0:
	gZ = m.G1
	if gZ == 2 {
		goto b1
	}
	bj = bi
b2:
	g6 = m.G1
	if g6 == 0 {
		goto b3
	}
	az = Z
	bl = cL
	aa = cM
b4:
	ha = m.G1
	cR = 0
	if base.B2i32(ha == cR)|base.B2i32(bj == cR) != 0 {
		goto b5
	}
b6:
	hc = m.G1
	if hc == 0 {
		goto b7
	}
	bm = az
b8:
	hd = m.G1
	if hd == 0 {
		goto b9
	}
ca:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(bj == 1) != 0 {
		goto cb
	}
g:
	hg = m.G1
	if hg == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hq = m.G1
	if hq == 1 {
		g = F
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 10
		goto a
	}
	cW = cV
	goto bM
bZ:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 20
	gT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(Y)))
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	K = gU
	Z = gV
	L = gW
	cL = gY
	cM = gX
	goto b0
v:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cU
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = K
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bl
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 20
	cV = 0
	goto u
b1:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bj = g5
	goto b2
b3:
	g7 = m.G0
	cN = 16
	bk = g7 - cN
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = K
	cO = K + 20
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(K+cN))))
	if g8&1 == 0 {
		goto cd
	}
	cP = cO
ce:
	if 174 < uint32(Z) {
		goto cf
	}
	cQ = Z
cg:
	az = cQ
	bl = cP
	aa = bk
	goto b4
cd:
	g9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = g9
	goto ce
cf:
	cQ = int32(uint32(Z) >> 4)
	goto cg
b5:
	m.StepsLeft = b - 1
	Fn9928(m, bl, az, L)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		cT = az
		cU = 0
		goto v
	}
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	bm = base.B2i32(L == 0)
	goto b8
b9:
	if bm != 0 {
		goto g
	}
	if L&3 != 0 {
		goto g
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5546(m, K, L)
	a = m.M
	b = m.StepsLeft
	cS = 1
	hf = m.G1
	if hf == cS {
		cT = bm
		cU = cS
		goto v
	}
	goto g
cc:
	m.G0 = aa + 16
	cV = 1
	goto u
bN:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aA = base.B2i32(hs&64 == 0)
	goto bO
bP:
	bn = 0
	hv = m.G1
	if hv == 2 {
		goto ch
	}
	cY = bn
	cZ = bn
ci:
	hC = m.G1
	if hC == 2 {
		goto cj
	}
	c0 = bn
ck:
	hJ = m.G1
	if hJ == 0 {
		goto cl
	}
	aB = cY
	aC = cZ
cm:
	hM = m.G1
	if hM == 0 {
		goto cn
	}
	aD = aB
co:
	hO = m.G1
	c3 = 0
	if base.B2i32(hO == c3)|base.B2i32(c0 == c3) != 0 {
		goto cp
	}
	c4 = aD
cq:
	bo = c4
w:
	hR = m.G1
	if hR == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h1 = m.G1
	if h1 == 1 {
		g = aA
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 11
		goto a
	}
	G = c6
	goto bQ
ch:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 8
	hz = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(cX)))
	hB = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = hA
	cZ = hB
	goto ci
cs:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aD
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aC
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	c6 = 0
	goto x
cj:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	c0 = hI
	goto ck
cl:
	hK = m.G0
	c1 = hK - 16
	m.G0 = c1
	hL = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = hL
	aC = c1
	goto cm
cn:
	if aB == 0 {
		goto ct
	}
	hN = *(*int32)(unsafe.Add(a, _consts[27]))
	if hN == 0 {
		bo = aB
		goto w
	}
	m.StepsLeft = b - 1
	c2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = c2
	aD = c2
	goto co
ct:
	bo = 20100960
	goto w
cp:
	m.StepsLeft = b - 1
	hP = Fn11085(m, aD)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cs
	}
	c4 = hP
	goto cq
cr:
	m.G0 = aC + 16
	c6 = bo
	goto x
bR:
	if G == 0 {
		goto y
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if h3 != 0 {
		goto y
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	if h4 == 0 {
		aE = c + 16
		goto t
	}
y:
	goto bS
bT:
	m.StepsLeft = b - 1
	h6 = Fn10757(m, c, G)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		g = G
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 12
		goto a
	}
	c7 = h6
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(aE+24))) = u
	if u == 0 {
		r = o
		goto b
	}
	c8 = u & 3
	if c8 != 0 {
		r = o
		goto b
	}
	bp = c8
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5546(m, c, u)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = bp
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 13
		goto a
	}
	goto bY
aw:
	br = 0
	id = m.G1
	if id == 2 {
		goto cu
	}
	N = d
	ad = bq
	O = o
	da = br
	db = br
cv:
	io = m.G1
	if io == 2 {
		goto cw
	}
	bs = br
cx:
	iv = m.G1
	if iv == 0 {
		goto cy
	}
	aF = ad
	bu = da
	ae = db
cz:
	iz = m.G1
	dg = 0
	if base.B2i32(iz == dg)|base.B2i32(bs == dg) != 0 {
		goto cA
	}
cB:
	iB = m.G1
	if iB == 0 {
		goto cC
	}
	bv = aF
cD:
	iC = m.G1
	if iC == 0 {
		goto cE
	}
cF:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bs == 1) != 0 {
		goto cG
	}
h:
	iF = m.G1
	if iF == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iP = m.G1
	if iP == 1 {
		g = bq
		h = c9
		i = v
		j = d
		k = o
		l = f
		n = 14
		goto a
	}
	goto ax
cu:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 20
	ii = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(ac)))
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	in = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	N = ij
	ad = ik
	O = il
	da = in
	db = im
	goto cv
A:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dj
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(af))) = N
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bu
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 20
	goto z
cw:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bs = iu
	goto cx
cy:
	iw = m.G0
	dc = 16
	bt = iw - dc
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = N
	dd = N + 20
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(N+dc))))
	if ix&1 == 0 {
		goto cI
	}
	de = dd
cJ:
	if 174 < uint32(ad) {
		goto cK
	}
	df = ad
cL:
	aF = df
	bu = de
	ae = bt
	goto cz
cI:
	iy = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = iy
	goto cJ
cK:
	df = int32(uint32(ad) >> 4)
	goto cL
cA:
	m.StepsLeft = b - 1
	Fn9928(m, bu, aF, O)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		di = aF
		dj = 0
		goto A
	}
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ae + 12
	bv = base.B2i32(O == 0)
	goto cD
cE:
	if bv != 0 {
		goto h
	}
	if O&3 != 0 {
		goto h
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5546(m, N, O)
	a = m.M
	b = m.StepsLeft
	dh = 1
	iE = m.G1
	if iE == dh {
		di = bv
		dj = dh
		goto A
	}
	goto h
cH:
	m.G0 = ae + 16
	goto z
ay:
	m.G0 = Q + 16
	m.StepsLeft = b
	return r
}
func Fn11132(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ew, ex, ey, ez, eA, aj, eB, eC, eD, bI, bJ, ak, eE, eF, eG int32
	var eH, eI, eJ, eK, c, eL, bK, bL, eM, eN, eO, bM, O, v, eP, bN int32
	var w, eQ, eR, eS, eT, eU, eV, eW, k, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, bO, e5, e6, bP, al, e7, am, bQ, an, ao, e8, bR, e9, bS, x int32
	var fa, fb, fc, fd, fe, bT, ff, fg, fh, fi, fj, ap, fk, y, fl, P int32
	var z, aq, bU, bV, bW, fm, bX, bY, bZ, b0, b1, ar, b2, b3, b4, b5 int32
	var fn, b6, as, Q, at, fo, b7, fp, au, b8, av, A, fq, B, fr, fs int32
	var ft, fu, fv, fw, fx, l, fy, fz, fA, fB, fC, fD, fE, fF, b9, fG int32
	var fH, ca, aw, fI, ax, cb, ay, az, fJ, cc, fK, cd, C, fL, fM, fN int32
	var fO, fP, ce, fQ, fR, fS, fT, fU, aA, cf, fV, D, fW, R, E, aB int32
	var cg, ch, ci, fX, cj, ck, cl, cm, cn, aC, co, cp, cq, cr, fY, cs int32
	var aD, aE, ct, cu, cv, cw, aF, aG, r, fZ, F, f0, f1, f2, f3, f4 int32
	var f5, f6, n, f7, f8, f9, ga, gb, gc, gd, ge, cx, gf, gg, cy, aH int32
	var gh, aI, cz, aJ, aK, gi, cA, gj, cB, G, gk, gl, gm, gn, gp, cC int32
	var gq, gr, gs, gt, gu, aL, gv, S, gw, T, H, aM, cD, cE, cF, gx int32
	var cG, cH, cI, cJ, cK, aN, cL, cM, cN, cO, gy, cP, aO, U, aP, gz int32
	var cQ, gA, cR, aQ, aR, V, gB, I, gC, gD, gE, gF, gG, gH, gI, o int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, cS, gR, gS, cT, aS, gT, aT, cU int32
	var aU, aV, gU, cV, gV, cW, J, gW, gX, gY, gZ, g0, cX, g1, g2, g3 int32
	var g4, g5, aW, g6, W, g7, X, K, aX, cY, cZ, c0, g8, c1, c2, c3 int32
	var c4, c5, aY, c6, c7, c8, c9, g9, da, aZ, Y, a0, ha, db, hb, dc int32
	var a1, a2, a3, i, hc, a4, hd, he, hf, hg, hh, dd, hi, hj, de, df int32
	var hk, hl, hm, hn, ho, hp, hq, dg, hr, dh, hs, ht, di, dj, dk, hu int32
	var dl, Z, dm, hv, aa, a5, hw, dn, hx, hy, hz, a6, do, dp, dq, dr int32
	var hA, hB, hC, hD, hE, hF, ds, hG, hH, hI, hJ, hK, hL, a7, hM, hN int32
	var dt, hO, du, a8, j, hP, dv, hQ, hR, hS, hT, hU, a9, hV, hW, hX int32
	var p, s, dw, hY, hZ, h0, h1, h2, h3, h4, dx, h5, ba, h6, bb, dy int32
	var dz, dA, dB, dC, dD, dE, ab, bc, h7, dF, dG, h8, h9, dH, ia, ib int32
	var ic, id, ie, ig, ih, ii, bd, ij, ik, il, dI, im, be, in, dJ, io int32
	var ip, iq, ir, is, dK, it, iu, ac, bf, iv, iw, ix, iy, iz, iA, iB int32
	var iC, dL, iD, iE, dM, iF, iG, iH, iI, iJ, iK, iL, dN, iM, iN, iO int32
	var dO, iP, bg, iQ, dP, iR, iS, iT, iU, iV, dQ, iW, iX, ad, bh, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, dR, i6, i7, dS, i8, i9, ja, jb, jc int32
	var jd, je, dT, jf, jg, jh, dU, ji, bi, jj, bj, jk, jl, jm, jn, jo int32
	var bk, jp, jq, jr, h, q, dV, js, jt, ju, jv, jw, jx, jy, bl, jz int32
	var ae, jA, dW, dX, af, dY, jB, dZ, jC, jD, d0, d1, d2, bm, ag, jE int32
	var d3, jF, jG, ah, jH, bn, d4, jI, d5, jJ, d6, d7, jK, jL, bo, jM int32
	var d8, jN, jO, d9, ea, eb, ec, jP, jQ, jR, jS, jT, jU, bp, jV, jW int32
	var jX, ed, jY, bq, jZ, j0, ee, j1, j2, br, j3, ef, bs, j4, bt, j5 int32
	var j6, j7, j8, bu, j9, ka, kb, kc, bv, bw, kd, bx, ke, kf, kg, kh int32
	var ki, eg, kj, kk, by, bz, kl, km, kn, ko, kp, kq, kr, bA, ks, eh int32
	var kt, ku, bB, kv, kw, ei, kx, t, ky, ej, ek, kz, kA, kB, kC, kD int32
	var kE, el, kF, kG, kH, em, kI, ai, kJ, kK, bC, kL, kM, kN, kO, kP int32
	var en, kQ, kR, bD, bE, kS, kT, kU, kV, kW, kX, kY, bF, kZ, eo, k0 int32
	var k1, bG, k2, k3, ep, k4, u, k5, eq, er, k6, k7, k8, k9, la, lb int32
	var es, lc, ld, le, et, lf, eu, lg, d, e, f, g, lh, li, lj, lk int32
	var ll, lm, bH, ln, lo, lp int32
	var L, ev int64
	_, _ = eM, j8
	N = 0
	ew = m.G1
	if ew == 2 {
		goto D
	}
	bI = N
	bJ = N
	ak = N
E:
	eE = m.G1
	if eE == 2 {
		goto F
	}
	c = N
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	O = bI
	v = bJ
I:
	eP = m.G1
	bN = 0
	if base.B2i32(eP == bN)|base.B2i32(c == bN) != 0 {
		goto J
	}
	y = ak
K:
	fl = m.G1
	if fl == 0 {
		goto L
	}
	av = O
	A = y
M:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 1) != 0 {
		goto N
	}
	D = av
O:
	fW = m.G1
	if fW == 0 {
		goto P
	}
	aG = D
	r = v
Q:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(c == 2) != 0 {
		goto R
	}
	S = aG
S:
	gw = m.G1
	if gw == 0 {
		goto T
	}
	aR = S
	V = A
U:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(c == 3) != 0 {
		goto V
	}
	W = aR
W:
	g7 = m.G1
	if g7 == 0 {
		goto X
	}
	a3 = W
	i = V
Y:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
aa:
	hK = m.G1
	if hK == 0 {
		goto ab
	}
	a8 = a3
	j = r
ac:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(c == 5) != 0 {
		goto ad
	}
	be = a8
ae:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 6) != 0 {
		goto af
	}
	bg = be
ag:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 7) != 0 {
		goto ah
	}
	bi = bg
ai:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 8) != 0 {
		goto aj
	}
	bq = bi
ak:
	jZ = m.G1
	if jZ == 0 {
		goto al
	}
am:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
	br = bq
ao:
	j3 = m.G1
	if j3 == 0 {
		goto ap
	}
	bt = br
aq:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	j7 = m.G1
	if j7 == 0 {
		goto at
	}
	bv = bt
	bw = j
au:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
	ai = bv
aw:
	kJ = m.G1
	if kJ == 0 {
		goto ax
	}
ay:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(c == 12) != 0 {
		goto az
	}
	eu = ai
aA:
	lg = m.G1
	if lg == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b
	return
D:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aj)))
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bI = eB
	bJ = eD
	ak = eC
	goto E
a:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = g
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = f
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	m.StepsLeft = b
	return
F:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	c = eK
	goto G
H:
	bK = 20120064
	*(*int32)(unsafe.Add(a, _consts[82])) = bK
	bL = 20120056
	*(*int32)(unsafe.Add(a, _consts[83])) = bL
	*(*int32)(unsafe.Add(a, _consts[84])) = bL
	*(*int32)(unsafe.Add(a, _consts[85])) = bK
	*(*int32)(unsafe.Add(a, _consts[86])) = -1
	eM = 20120248
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	eO = eN | 4
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(eO)
	bM = 524288
	O = bM
	v = bM
	goto I
J:
	w = 0
	eQ = m.G1
	if eQ == 2 {
		goto aD
	}
	k = 16930112
aE:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto aF
	}
	bO = w
aG:
	if base.B2i32(eX == 0)|base.B2i32(bO == 0) != 0 {
		goto aH
	}
aI:
	e6 = m.G1
	if e6 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fk = m.G1
	if fk == 1 {
		d = O
		e = v
		f = ak
		g = 0
		goto a
	}
	y = ap
	goto K
aD:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	k = eW
	goto aE
aK:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + bT
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = k
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + bT
	ap = 0
	goto f
aF:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bO = e4
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto aK
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	bP = Fn12606(m, k, 61)
	a = m.M
	b = m.StepsLeft
	if k == bP {
		goto aL
	}
	al = bP - k
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+k))))
	if e7 != 0 {
		x = w
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[88]))
	if am == 0 {
		x = w
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if bQ == 0 {
		x = w
		goto b
	}
	an = bQ
	ao = am + 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e8 = Fn12616(m, k, an, al)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		goto aN
	}
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bS != 0 {
		an = bS
		ao = ao + 4
		goto aM
	}
	x = w
b:
	ap = x
	goto f
aL:
	ap = 0
	goto f
aP:
	x = bR + 1
	goto b
aN:
	bR = an + al
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if e9 == 61 {
		goto aP
	}
	goto aO
L:
	if y != 0 {
		goto aQ
	}
	au = O
	b8 = y
aR:
	*(*int32)(unsafe.Add(a, _consts[89])) = au
	av = au
	A = b8
	goto M
aQ:
	P = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = P + 1
	aq = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	bU = aq & 255
	if bU == 32 {
		P = z
		goto k
	}
	if 4294967290 < uint32(aq-14) {
		P = z
		goto k
	}
	bV = 1
	switch bU - 43 {
	case 0:
		bW = bV
		goto l
	default:
	case 2:
		goto aS
	}
	bX = z - 1
	bY = aq
	bZ = bV
aT:
	b0 = 0
	b1 = bY - 48
	if uint32(b1) <= 9 {
		goto aU
	}
	as = b0
aV:
	if bZ != 0 {
		goto aW
	}
	Q = as
aX:
	at = 8192
	fo = base.B2i32(at < Q)
	if at < Q {
		goto aY
	}
	b7 = at
aZ:
	fp = base.I32_div_s(b7+4095, int32(4096))
	au = fp << 12
	b8 = fo
	goto aR
l:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bX = z
	bY = fm
	bZ = bW
	goto aT
aS:
	bW = 0
	goto l
aU:
	ar = bX + 1
	b2 = b1
	b3 = b0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 10
	b5 = b3*b4 - b2
	fn = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	b6 = fn - 48
	if uint32(b6) < uint32(b4) {
		ar = ar + 1
		b2 = b6
		b3 = b5
		goto a0
	}
	as = b5
	goto aV
aW:
	Q = 0 - as
	goto aX
aY:
	b7 = Q
	goto aZ
N:
	B = 0
	fr = m.G1
	if fr == 2 {
		goto a1
	}
	l = 16930168
a2:
	fy = m.G1
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	b9 = B
a4:
	if base.B2i32(fy == 0)|base.B2i32(b9 == 0) != 0 {
		goto a5
	}
a6:
	fH = m.G1
	if fH == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = 1
	fV = m.G1
	if fV == cf {
		d = av
		e = v
		f = A
		g = cf
		goto a
	}
	D = aA
	goto O
a1:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	l = fx
	goto a2
a8:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + ce
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = l
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + ce
	aA = 0
	goto g
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b9 = fF
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto a8
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	ca = Fn12606(m, l, 61)
	a = m.M
	b = m.StepsLeft
	if l == ca {
		goto a9
	}
	aw = ca - l
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aw+l))))
	if fI != 0 {
		C = B
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[88]))
	if ax == 0 {
		C = B
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cb == 0 {
		C = B
		goto c
	}
	ay = cb
	az = ax + 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fJ = Fn12616(m, l, ay, aw)
	a = m.M
	b = m.StepsLeft
	if fJ == 0 {
		goto bb
	}
bc:
	cd = *(*int32)(unsafe.Add(a, uint32(az)))
	if cd != 0 {
		ay = cd
		az = az + 4
		goto ba
	}
	C = B
c:
	aA = C
	goto g
a9:
	aA = 0
	goto g
bd:
	C = cc + 1
	goto c
bb:
	cc = ay + aw
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fK == 61 {
		goto bd
	}
	goto bc
P:
	if D != 0 {
		goto be
	}
	cw = D
	aF = v
bf:
	*(*int32)(unsafe.Add(a, _consts[90])) = aF
	aG = cw
	r = aF
	goto Q
be:
	R = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = R + 1
	aB = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	cg = aB & 255
	if cg == 32 {
		R = E
		goto m
	}
	if 4294967290 < uint32(aB-14) {
		R = E
		goto m
	}
	ch = 1
	switch cg - 43 {
	case 0:
		ci = ch
		goto n
	default:
	case 2:
		goto bg
	}
	cj = E - 1
	ck = aB
	cl = ch
bh:
	cm = 0
	cn = ck - 48
	if uint32(cn) <= 9 {
		goto bi
	}
	aD = cm
bj:
	if cl != 0 {
		goto bk
	}
	aE = aD
bl:
	ct = 65536
	if ct < aE {
		goto bm
	}
	cu = ct
bn:
	cv = base.I32_div_s(cu+4095, int32(4096))
	cw = cv
	aF = cv << 12
	goto bf
n:
	fX = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	cj = E
	ck = fX
	cl = ci
	goto bh
bg:
	ci = 0
	goto n
bi:
	aC = cj + 1
	co = cn
	cp = cm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 10
	cr = cp*cq - co
	fY = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	cs = fY - 48
	if uint32(cs) < uint32(cq) {
		aC = aC + 1
		co = cs
		cp = cr
		goto bo
	}
	aD = cr
	goto bj
bk:
	aE = 0 - aD
	goto bl
bm:
	cu = aE
	goto bn
R:
	F = 0
	f0 = m.G1
	if f0 == 2 {
		goto bp
	}
	n = 16930087
bq:
	f7 = m.G1
	f8 = m.G1
	if f8 == 2 {
		goto br
	}
	cx = F
bs:
	if base.B2i32(f7 == 0)|base.B2i32(cx == 0) != 0 {
		goto bt
	}
bu:
	gg = m.G1
	if gg == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gv = m.G1
	if gv == 1 {
		d = aG
		e = r
		f = A
		g = 2
		goto a
	}
	S = aL
	goto S
bp:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	n = f6
	goto bq
bw:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cC
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = n
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cC
	aL = 0
	goto h
br:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cx = ge
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bw
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	cy = Fn12606(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == cy {
		goto bx
	}
	aH = cy - n
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aH+n))))
	if gh != 0 {
		G = F
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	if aI == 0 {
		G = F
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cz == 0 {
		G = F
		goto d
	}
	aJ = cz
	aK = aI + 4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gi = Fn12616(m, n, aJ, aH)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		goto bz
	}
bA:
	cB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cB != 0 {
		aJ = cB
		aK = aK + 4
		goto by
	}
	G = F
d:
	aL = G
	goto h
bx:
	aL = 0
	goto h
bB:
	G = cA + 1
	goto d
bz:
	cA = aJ + aH
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if gj == 61 {
		goto bB
	}
	goto bA
T:
	if S != 0 {
		goto bC
	}
	cR = A
	aQ = 65536
bD:
	*(*int32)(unsafe.Add(a, _consts[91])) = aQ
	aR = aQ
	V = cR
	goto U
bC:
	T = S
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = T + 1
	aM = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cD = aM & 255
	if cD == 32 {
		T = H
		goto o
	}
	if 4294967290 < uint32(aM-14) {
		T = H
		goto o
	}
	cE = 1
	switch cD - 43 {
	case 0:
		cF = cE
		goto p
	default:
	case 2:
		goto bE
	}
	cG = H - 1
	cH = aM
	cI = cE
bF:
	cJ = 0
	cK = cH - 48
	if uint32(cK) <= 9 {
		goto bG
	}
	aO = cJ
bH:
	if cI != 0 {
		goto bI
	}
	U = aO
bJ:
	aP = 8192
	gz = base.B2i32(aP < U)
	if aP < U {
		goto bK
	}
	cQ = aP
bL:
	gA = base.I32_div_s(cQ+4095, int32(4096))
	cR = gz
	aQ = gA << 12
	goto bD
p:
	gx = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	cG = H
	cH = gx
	cI = cF
	goto bF
bE:
	cF = 0
	goto p
bG:
	aN = cG + 1
	cL = cK
	cM = cJ
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 10
	cO = cM*cN - cL
	gy = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	cP = gy - 48
	if uint32(cP) < uint32(cN) {
		aN = aN + 1
		cL = cP
		cM = cO
		goto bM
	}
	aO = cO
	goto bH
bI:
	U = 0 - aO
	goto bJ
bK:
	cQ = U
	goto bL
V:
	I = 0
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	o = 16930138
bO:
	gJ = m.G1
	gK = m.G1
	if gK == 2 {
		goto bP
	}
	cS = I
bQ:
	if base.B2i32(gJ == 0)|base.B2i32(cS == 0) != 0 {
		goto bR
	}
bS:
	gS = m.G1
	if gS == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g6 = m.G1
	if g6 == 1 {
		d = aR
		e = r
		f = V
		g = 3
		goto a
	}
	W = aW
	goto W
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	o = gI
	goto bO
bU:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cX
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = o
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + cX
	aW = 0
	goto i
bP:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cS = gQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bU
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	cT = Fn12606(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == cT {
		goto bV
	}
	aS = cT - o
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+o))))
	if gT != 0 {
		J = I
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, _consts[88]))
	if aT == 0 {
		J = I
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cU == 0 {
		J = I
		goto e
	}
	aU = cU
	aV = aT + 4
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gU = Fn12616(m, o, aU, aS)
	a = m.M
	b = m.StepsLeft
	if gU == 0 {
		goto bX
	}
bY:
	cW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cW != 0 {
		aU = cW
		aV = aV + 4
		goto bW
	}
	J = I
e:
	aW = J
	goto i
bV:
	aW = 0
	goto i
bZ:
	J = cV + 1
	goto e
bX:
	cV = aU + aS
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if gV == 61 {
		goto bZ
	}
	goto bY
X:
	if W != 0 {
		goto b0
	}
	dc = V
	a1 = 262144
b1:
	*(*int32)(unsafe.Add(a, _consts[92])) = a1
	if r == 0 {
		goto b2
	}
b3:
	if a1 == 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, _consts[57])) = 20120048
	m.StepsLeft = b - 1
	Fn9973(m, 20117464)
	a = m.M
	b = m.StepsLeft
	a2 = 20083048
	*(*int32)(unsafe.Add(a, _consts[56])) = a2
	*(*int32)(unsafe.Add(a, _consts[93])) = a2
	a3 = a2
	i = dc
	goto Y
b0:
	X = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = X + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	cY = aX & 255
	if cY == 32 {
		X = K
		goto q
	}
	if 4294967290 < uint32(aX-14) {
		X = K
		goto q
	}
	cZ = 1
	switch cY - 43 {
	case 0:
		c0 = cZ
		goto r
	default:
	case 2:
		goto b6
	}
	c1 = K - 1
	c2 = aX
	c3 = cZ
b7:
	c4 = 0
	c5 = c2 - 48
	if uint32(c5) <= 9 {
		goto b8
	}
	aZ = c4
b9:
	if c3 != 0 {
		goto ca
	}
	Y = aZ
cb:
	a0 = 65536
	ha = base.B2i32(a0 < Y)
	if a0 < Y {
		goto cc
	}
	db = a0
cd:
	hb = base.I32_div_s(db+4095, int32(4096))
	dc = ha
	a1 = hb << 12
	goto b1
r:
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	c1 = K
	c2 = g8
	c3 = c0
	goto b7
b6:
	c0 = 0
	goto r
b8:
	aY = c1 + 1
	c6 = c5
	c7 = c4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 10
	c9 = c7*c8 - c6
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	da = g9 - 48
	if uint32(da) < uint32(c8) {
		aY = aY + 1
		c6 = da
		c7 = c9
		goto ce
	}
	aZ = c9
	goto b9
ca:
	Y = 0 - aZ
	goto cb
cc:
	db = Y
	goto cd
b2:
	*(*int32)(unsafe.Add(a, _consts[90])) = 4096
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[92])) = 4096
	goto b5
Z:
	a4 = 0
	hd = m.G1
	if hd == 2 {
		goto cf
	}
	de = a4
	df = a4
cg:
	hk = m.G1
	if hk == 2 {
		goto ch
	}
	dg = a4
ci:
	hr = m.G1
	if hr == 0 {
		goto cj
	}
	aa = de
	a5 = df
ck:
	hw = m.G1
	dn = 0
	if base.B2i32(hw == dn)|base.B2i32(dg == dn) != 0 {
		goto cl
	}
cm:
	hy = m.G1
	if hy == 0 {
		goto cn
	}
s:
	hJ = m.G1
	if hJ == 1 {
		d = a3
		e = r
		f = i
		g = 4
		goto a
	}
	goto aa
cf:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dd)))
	hj = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = hi
	df = hj
	goto cg
co:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aa
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a5
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 8
	goto s
ch:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	dg = hq
	goto ci
cj:
	dh = 0
	hs = *(*int32)(unsafe.Add(a, _consts[57]))
	ht = *(*int32)(unsafe.Add(a, _consts[94]))
	if ht == dh {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Z = Fn12632(m, 1, 1408)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto cr
	}
cs:
	dm = hs + 32
	hv = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(hv+328))) = Z
	aa = Z
	a5 = dm
	goto ck
cp:
	m.StepsLeft = b - 1
	Fn9973(m, 20112256)
	a = m.M
	b = m.StepsLeft
	L = 0
	*(*int64)(unsafe.Add(a, _consts[95])) = L
	di = 20112264
	*(*int32)(unsafe.Add(a, _consts[96])) = di
	*(*int32)(unsafe.Add(a, _consts[97])) = di
	*(*int64)(unsafe.Add(a, _consts[98])) = L
	*(*int64)(unsafe.Add(a, _consts[99])) = L
	*(*int64)(unsafe.Add(a, _consts[100])) = L
	*(*int32)(unsafe.Add(a, _consts[101])) = -1
	*(*int64)(unsafe.Add(a, _consts[102])) = L
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = dj
	m.StepsLeft = b - 1
	dk = Fn12496(m, 30)
	a = m.M
	b = m.StepsLeft
	if dj < dk {
		goto ct
	}
	dl = dh
cu:
	*(*int32)(unsafe.Add(a, _consts[94])) = 20112256
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(dl)
	goto cq
ct:
	hu = base.I32_rem_u_s(int32(65536), dk)
	dl = base.B2i32(hu == 0)
	goto cu
cr:
	m.StepsLeft = b - 1
	Fn9973(m, Z+1352)
	a = m.M
	b = m.StepsLeft
	goto cs
cl:
	m.StepsLeft = b - 1
	Fn5530(m, aa)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto co
	}
	goto cm
cn:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(aa+1404))) = hz
	a6 = *(*int32)(unsafe.Add(a, _consts[105]))
	do = a6 & -3
	dp = 0
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(base.B2i32(do != dp))
	if do != 0 {
		goto cv
	}
	dq = dp
cw:
	if a6&1 != 0 {
		goto cx
	}
	dr = dq
cy:
	*(*int32)(unsafe.Add(a, _consts[107])) = dr
	goto s
cv:
	dq = 6
	goto cw
cx:
	dr = a6
	goto cy
ab:
	hL = m.G0
	a7 = hL - 16
	m.G0 = a7
	hM = *(*int32)(unsafe.Add(a, _consts[56]))
	if hM == 0 {
		goto cz
	}
cA:
	m.G0 = a7 + 16
	dt = 0
	hO = *(*int32)(unsafe.Add(a, _consts[93]))
	du = hO + 324
	*(*int32)(unsafe.Add(a, uint32(du))) = dt
	a8 = du
	j = dt
	goto ac
cz:
	m.StepsLeft = b - 1
	hN = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = hN
	goto cA
ad:
	dv = 0
	hQ = m.G1
	if hQ == 2 {
		goto cB
	}
	p = 20120700
	s = 16
	dw = dv
cC:
	hY = m.G1
	if hY == 2 {
		goto cD
	}
	dx = dv
cE:
	h5 = m.G1
	if h5 == 0 {
		goto cF
	}
	ba = dw
cG:
	h6 = m.G1
	if h6 == 0 {
		goto cH
	}
	ab = s
	bc = ba
cI:
	h7 = m.G1
	dF = 0
	if base.B2i32(h7 == dF)|base.B2i32(dx == dF) != 0 {
		goto cJ
	}
	dH = ab
cK:
	ia = m.G1
	if ia == 0 {
		goto cL
	}
t:
	ib = m.G1
	if ib == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	im = m.G1
	if im == 1 {
		d = a8
		e = j
		f = i
		g = 5
		goto a
	}
	be = dI
	goto ae
cB:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 12
	hU = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(a9)))
	hW = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	p = hV
	s = hW
	dw = hX
	goto cC
cN:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = p
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bc
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 12
	dI = 0
	goto u
cD:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dx = h4
	goto cE
cF:
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(p))) = ev
	ba = base.B2i32(s <= 0)
	goto cG
cH:
	if ba != 0 {
		goto t
	}
	bb = 2
	dy = 3
	dz = int32(uint32(s) >> (uint(dy) % 32))
	dA = dz | int32(uint32(int32(uint32(s)>>(uint(bb)%32))|s|dz)>>(uint(bb)%32))
	dB = 4
	dC = dA | int32(uint32(dA)>>(uint(dB)%32))
	dD = dC | int32(uint32(dC)>>8)
	dE = (dD|int32(uint32(dD)>>16))<<(uint(bb)%32) + dB
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	ab = dE << (uint(dy) % 32)
	bc = p + 12
	goto cI
cJ:
	dG = 1
	m.StepsLeft = b - 1
	h8 = Fn5554(m, dG, ab)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == dG {
		goto cN
	}
	dH = h8
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(bc))) = dH
	goto t
cM:
	dI = p
	goto u
af:
	dJ = 0
	io = m.G1
	if io == 2 {
		goto cO
	}
	ac = 20120716
	bf = dJ
cP:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cQ
	}
	dL = dJ
cR:
	if base.B2i32(iv == 0)|base.B2i32(dL == 0) != 0 {
		goto cS
	}
	dM = ac
cT:
	iF = m.G1
	if iF == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iP = m.G1
	if iP == 1 {
		d = be
		e = j
		f = i
		g = 6
		goto a
	}
	bg = dO
	goto ag
cO:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(dK)))
	iu = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ac = it
	bf = iu
	goto cP
cV:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ac
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = bf
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	dO = 0
	goto v
cQ:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	dL = iC
	goto cR
cS:
	m.StepsLeft = b - 1
	iD = Fn9306(m, ac, 19474448, bf)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto cV
	}
	dM = iD
	goto cT
cU:
	dO = dM
	goto v
ah:
	dP = 0
	iR = m.G1
	if iR == 2 {
		goto cW
	}
	ad = 20120284
	bh = dP
cX:
	iY = m.G1
	iZ = m.G1
	if iZ == 2 {
		goto cY
	}
	dR = dP
cZ:
	if base.B2i32(iY == 0)|base.B2i32(dR == 0) != 0 {
		goto c0
	}
	dS = ad
c1:
	i8 = m.G1
	if i8 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ji = m.G1
	if ji == 1 {
		d = bg
		e = j
		f = i
		g = 7
		goto a
	}
	bi = dU
	goto ai
cW:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 8
	iV = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iX = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	ad = iW
	bh = iX
	goto cX
c3:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ad
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = bh
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	dU = 0
	goto w
cY:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	dR = i5
	goto cZ
c0:
	m.StepsLeft = b - 1
	i6 = Fn9306(m, ad, 19474456, bh)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto c3
	}
	dS = i6
	goto c1
c2:
	dU = dS
	goto w
aj:
	bj = 0
	jk = m.G1
	if jk == 2 {
		goto c4
	}
	h = 20120740
	q = bj
	dV = bj
c5:
	js = m.G1
	if js == 2 {
		goto c6
	}
	bl = bj
c7:
	jz = m.G1
	if jz != 0 {
		goto c8
	}
	ae = base.B2i32(134217728 <= uint32(q))
c9:
	jA = m.G1
	if jA == 0 {
		goto da
	}
	bm = q
	ag = ae
db:
	jE = m.G1
	d3 = 0
	if base.B2i32(jE == d3)|base.B2i32(bl == d3) != 0 {
		goto dc
	}
	ah = bm
dd:
	jH = m.G1
	if jH == 0 {
		goto de
	}
	d6 = ah
	d7 = ag
df:
	jK = m.G1
	if jK == 0 {
		goto dg
	}
	bo = h
dh:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(bl == 1) != 0 {
		goto di
	}
dj:
	jO = m.G1
	if jO == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jY = m.G1
	if jY == 1 {
		d = bi
		e = j
		f = i
		g = 8
		goto a
	}
	bq = ed
	goto ak
c4:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 12
	jo = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(bk)))
	jq = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	h = jp
	q = jr
	dV = jq
	goto c5
y:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = ec
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = d9
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = eb
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	ed = 0
	goto x
c6:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bl = jy
	goto c7
c8:
	ae = dV
	goto c9
da:
	if ae != 0 {
		d6 = q
		d7 = ae
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 19474448
	dW = 32 - base.I32_clz(q)
	dX = 2
	if uint32(dX) < uint32(dW) {
		goto dl
	}
	af = dX
dm:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(af)
	dY = af << 3
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+uint32(_consts[108]))))
	*(*uint16)(unsafe.Add(a, uint32(h+1))) = uint16(jB)
	dZ = int32(8) << (uint(af) % 32)
	jC = base.B2i32(uint32(q) < 16)
	if uint32(q) < 16 {
		goto dn
	}
	jD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[55])))
	d0 = jD << 2
	d1 = d0
	d2 = int32(int64(dZ) + int64(d0))
do:
	bm = d1
	ag = d2
	goto db
dl:
	af = dW
	goto dm
dn:
	d1 = jC
	d2 = dZ
	goto do
dc:
	m.StepsLeft = b - 1
	jF = Fn5715(m, ag)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		d9 = h
		ea = bm
		eb = ag
		ec = 0
		goto y
	}
	ah = jF
	goto dd
de:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(bn) < 5 {
		goto j
	}
	d4 = int32(int64(int32(8)<<(uint(bn)%32)) + int64(ah))
	if d4 == 0 {
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bn<<3)+uint32(_consts[55])))
	d5 = jI << 2
	if d5 == 0 {
		goto j
	}
	base.MemoryFill(m, d4, int32(0), d5)
j:
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(jJ)
	ed = h
	goto x
dg:
	jL = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = jL
	goto dh
di:
	m.StepsLeft = b - 1
	Fn4979(m, bo, 16863671, 0)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	jN = m.G1
	if jN == d8 {
		d9 = bo
		ea = d6
		eb = d7
		ec = d8
		goto y
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[109])) = 3
	goto am
an:
	ee = 1
	m.StepsLeft = b - 1
	j1 = Fn5554(m, ee, 64)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == ee {
		d = bq
		e = j
		f = i
		g = 9
		goto a
	}
	br = j1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[110])) = br
	ef = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[111])) = ef
	bs = *(*int32)(unsafe.Add(a, _consts[112]))
	if bs == 0 {
		goto dp
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	Fn11030(m, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j4+228))) = bs
dp:
	*(*int32)(unsafe.Add(a, _consts[113])) = 20083448
	m.StepsLeft = b - 1
	Fn9973(m, 20109528)
	a = m.M
	b = m.StepsLeft
	bt = ef
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn11109(m, 20083448, 0, 20120048)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		d = bt
		e = j
		f = i
		g = 10
		goto a
	}
	goto as
at:
	j8 = 20083472
	bu = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bu
	j9 = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(j9+228))) = bu
	ka = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	kb = Fn12296(m)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(kc+100))) = kb
	*(*int32)(unsafe.Add(a, _consts[115])) = -1
	bv = ka
	bw = bu
	goto au
av:
	bx = 0
	ke = m.G1
	if ke == 2 {
		goto dq
	}
	by = bx
	bz = bx
dr:
	kl = m.G1
	if kl == 2 {
		goto ds
	}
	bA = bx
dt:
	ks = m.G1
	eh = 0
	if base.B2i32(ks == eh)|base.B2i32(bA == eh) != 0 {
		goto du
	}
	bB = bz
dv:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(bA == 1) != 0 {
		goto dw
	}
	t = by
dx:
	ky = m.G1
	if ky == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kI = m.G1
	if kI == 1 {
		d = bv
		e = bw
		f = i
		g = 11
		goto a
	}
	ai = em
	goto aw
dq:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 8
	ki = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(eg)))
	kk = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	by = kj
	bz = kk
	goto dr
A:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = ek
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(el))) = by
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ej
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 8
	em = 0
	goto z
ds:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bA = kr
	goto dt
du:
	m.StepsLeft = b - 1
	kt = Fn5715(m, 48)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		ej = bz
		ek = 0
		goto A
	}
	bB = kt
	goto dv
dw:
	m.StepsLeft = b - 1
	kw = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	ei = 1
	kx = m.G1
	if kx == ei {
		ej = bB
		ek = ei
		goto A
	}
	t = kw
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bB
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 19474448
	*(*int64)(unsafe.Add(a, uint32(t))) = 770
	em = t
	goto z
ax:
	*(*int32)(unsafe.Add(a, _consts[72])) = ai
	goto ay
az:
	bC = 0
	kL = m.G1
	if kL == 2 {
		goto dz
	}
	bD = bC
	bE = bC
dA:
	kS = m.G1
	if kS == 2 {
		goto dB
	}
	bF = bC
dC:
	kZ = m.G1
	eo = 0
	if base.B2i32(kZ == eo)|base.B2i32(bF == eo) != 0 {
		goto dD
	}
	bG = bE
dE:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(bF == 1) != 0 {
		goto dF
	}
	u = bD
dG:
	k5 = m.G1
	if k5 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lf = m.G1
	if lf == 1 {
		d = ai
		e = bw
		f = i
		g = 12
		goto a
	}
	eu = et
	goto aA
dz:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 8
	kP = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(en)))
	kR = *(*int32)(unsafe.Add(a, uint32(en)+4))
	bD = kQ
	bE = kR
	goto dA
C:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = er
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bD
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = eq
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 8
	et = 0
	goto B
dB:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	bF = kY
	goto dC
dD:
	m.StepsLeft = b - 1
	k0 = Fn5715(m, 48)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		eq = bE
		er = 0
		goto C
	}
	bG = k0
	goto dE
dF:
	m.StepsLeft = b - 1
	k3 = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	ep = 1
	k4 = m.G1
	if k4 == ep {
		eq = bG
		er = ep
		goto C
	}
	u = k3
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 19474448
	*(*int64)(unsafe.Add(a, uint32(u))) = 770
	et = u
	goto B
aB:
	*(*int32)(unsafe.Add(a, _consts[116])) = eu
	goto aC
}
func Fn11866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, cb, cc, cd, ce, cf, d, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, b, j, aw, ax, ay, W, a4, v, A, l, n int32
	var a5, X, o, cu, cv, cw, cx, cy, cz, cA, B, cB, cC, cD, C, f int32
	var cE, az, Y, a6, a7, cF, Z, a8, a9, aa, p, i, q, ab, cG, cH int32
	var D, ac, E, k, ba, bb, aA, aB, aC, aD, aE, aF, aG, aH, cI, bc int32
	var cJ, cK, bd, be, bf, aI, aJ, w, cL, ad, aK, cM, aL, cN, bg, ae int32
	var bh, bi, bj, bk, bl, bm, bn, F, bo, bp, af, G, x, H, cO, bq int32
	var br, I, h, r, cP, cQ, J, bs, bt, y, s, ag, ah, ai, cR, cS int32
	var aM, bu, bv, t, bw, aN, aO, cT, cU, bx, cV, by, cW, cX, bz, cY int32
	var bA, bB, bC, aj, bD, aP, ak, bE, cZ, bF, c0, c1, bG, c2, bH, bI int32
	var aQ, aR, bJ, K, bK, bL, bM, c3, bN, u, bO, bP, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, c4, L, N, O, P, Q, R, S, T, U int32
	var V, c5, bQ, c6, c7, c8, c9, da, db, dc, bR, dd, de, df, dg, dh int32
	var di, dj, bS, dk, dl, a2, dm, bT, bU, dn, do, dp, dq, dr, ds, dt int32
	var du, bV, dv, dw, dx, dy, dz, dA, dB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, dC, b6, dD, dE, dF, dG, dH, dI, dJ, b7, dK, dL, dM int32
	var dN, dO, dP, dQ, b8, dR, dS, z, a3, dT, b9, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, ca, d2, d3, d4, d5, d6, d7, d8, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, d9, ea, eb, ec, ed, ee, e, ef, eg, eh int32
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
	v = g
	A = g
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
	i = v
	q = A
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
	bo = bk
	bp = q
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
	h = bo
	r = bp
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
	bB = h
	bC = r
F:
	aj = by
	bD = bA
	aP = bB
	ak = bC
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
	bJ = aP
	K = bI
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
	aV = bJ
	aW = K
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
	m.StepsLeft = c
	return
g:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 56
	cf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	co = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = cg
	j = ct
	aw = ch
	ax = ci
	ay = cj
	W = ck
	a4 = cl
	v = cm
	A = cn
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
	e = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = au
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 56
	m.StepsLeft = c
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
	cC = *(*int32)(unsafe.Add(a, uint32(b+288)))
	cD = *(*int32)(unsafe.Add(a, uint32(b+308)))
	C = base.B2i32(uint32(cD) <= uint32(j))
	f = cC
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
		aV = v
		aW = A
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
		P = v
		Q = Z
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
	i = Z << 2
	q = Z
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
		bo = v
		bp = A
		af = l
		G = n
		x = Y
		H = o
		goto v
	}
	aS = b
	aT = a7
	aU = az
	aV = v
	aW = A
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
	m.StepsLeft = c - 1
	cJ = Fn11503(m, ab, i, 4)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		al = b
		am = aE
		an = p
		ao = i
		ap = q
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
		bZ = ad
		b0 = q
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
	h = bq
	r = br
	goto x
y:
	if I == 0 {
		goto X
	}
	if h < 0 {
		L = b
		N = I
		O = F
		P = h
		Q = r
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
		P = h
		Q = r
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
	bJ = h
	K = r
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
	aP = h
	ak = r
	bE = t
	goto G
d:
	aO = aN
	goto B
C:
	m.StepsLeft = c - 1
	cU = Fn11503(m, ai, y, 4)
	a = m.M
	c = m.StepsLeft
	bx = 1
	cV = m.G1
	if cV == bx {
		al = b
		am = y
		an = s
		ao = h
		ap = r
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
	cX = *(*int32)(unsafe.Add(a, uint32(b+296)))
	bz = b + 300
	cY = *(*int32)(unsafe.Add(a, uint32(bz)))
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
	m.StepsLeft = c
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
	dl = *(*int32)(unsafe.Add(a, _consts[41]))
	a2 = dl
	goto aj
ak:
	bU = 1
	m.StepsLeft = c - 1
	dn = Fn12575(m, 17004160, 33, bU, a2)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bU {
		goto ao
	}
	goto al
am:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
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
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 16869264
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(z))) = 16778039
	a3 = z
	goto au
av:
	m.StepsLeft = c - 1
	dU = Fn12569(m, 20085776, 17012994, a3)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto az
	}
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11920(m *base.Module, l0 int32, l1 int32) int32 {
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
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[117]))))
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
	Fn11569(m, W, X, V, by, U)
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
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117]))))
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
	Fn11569(m, ag, ah, ae, aR, af)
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
	Fn11569(m, aj, ak, F, ai, 149)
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
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[117]))))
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
	Fn11569(m, a6, a7, a4, ch, a5)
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
func Fn12121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bn, bo, bp, bq, br, l, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var B, U, aL, aM, aN, aO, as, V, W, bB, bC, bD, bE, bF, bG, bH int32
	var x, bI, bJ, aP, aQ, aR, at, C, e, c, bK, aS, bL, au, bM, bN int32
	var X, Y, Z, bO, aT, bP, bQ, aa, av, aU, bR, aV, ab, t, bS, aw int32
	var bT, bU, ac, ad, ae, bV, aW, bW, bX, y, f, aX, bY, aY, z, d int32
	var D, bZ, ax, E, af, u, w, n, F, G, v, ag, H, aZ, h, i int32
	var j, k, g, a0, a1, a2, a3, a4, ay, I, az, J, a5, a6, ah, a7 int32
	var a8, aA, aB, b0, b1, ai, aj, ak, aC, b2, b3, b4, aD, a9, ba, aE int32
	var b5, aF, b6, b7, al, am, an, b8, b9, ca, bb, bc, bd, aG, cb, be int32
	var aH, aI, ao, bf, bg, bh, bi, ap, cc, aJ, cd, ce, aK, aq, ar, cf int32
	var cg, ch, bj, bk, bl, ci, bm, o, p, q, cj, A, ck, K, L, N int32
	var O, P, Q, R, S, T, cl, cm, cn, co, cp, cq, r, cr, cs, ct int32
	s = 0
	bn = m.G1
	if bn == 2 {
		goto f
	}
	B = l0
	U = l1
	aL = s
	aM = s
	aN = s
	aO = s
	as = s
	V = s
	W = s
g:
	bB = m.G1
	if bB == 2 {
		goto h
	}
	x = s
i:
	bI = m.G1
	if bI == 0 {
		goto j
	}
	at = aL
	C = aM
	e = aN
	c = aO
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	X = B
	Y = U
	Z = at
m:
	bO = m.G1
	aT = 0
	if base.B2i32(bO == aT)|base.B2i32(x == aT) != 0 {
		goto n
	}
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	aa = X
	av = Y
	aU = Z
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	ab = aU
	t = as
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	ac = aa
	ad = av
	ae = ab
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	y = ac
	f = ad
	aX = ae
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	z = aX
	d = V
	D = W
A:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	ai = y
	aj = f
	ak = z
	aC = c
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(x == 2) != 0 {
		goto D
	}
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	aD = ai
	a9 = aj
	ba = ak
	aE = aC
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
	al = aD
	am = a9
	an = ba
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(x == 3) != 0 {
		goto J
	}
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	bb = al
	bc = am
	bd = an
	aG = aE
M:
	cb = m.G1
	if cb != 0 {
		goto N
	}
	be = aG + d
O:
	aH = bb
	aI = bc
	ao = bd
	bf = e
	bg = aG
	bh = t
	bi = D
	ap = be
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	aK = aH
	aq = aI
	ar = ao
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 4) != 0 {
		goto S
	}
T:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	bj = aq
	bk = ar
	bl = ap
V:
	ci = m.G1
	if ci != 0 {
		goto W
	}
	bm = 10
X:
	o = bj
	p = bm
	q = bl
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
Z:
	A = p
c:
	ck = m.G1
	if ck == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 36
	br = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	by = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+32))
	B = bs
	U = bt
	aL = bu
	aM = bA
	aN = bv
	aO = bw
	as = bx
	V = by
	W = bz
	goto g
d:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 36
	m.StepsLeft = b
	return 0
h:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	x = bH
	goto i
j:
	bJ = m.G0
	aP = bJ - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	at = base.B2i32(aQ == aR)
	C = aP
	e = aQ
	c = aR
	goto k
l:
	if at == 0 {
		goto ab
	}
ac:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	bM = *(*int32)(unsafe.Add(a, uint32(au+20)))
	bN = *(*int32)(unsafe.Add(a, uint32(au+24)))
	X = au
	Y = bM
	Z = bN
	goto m
ab:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bL = base.B2i32(aS == 92)
	if aS == 92 {
		aa = B
		av = U
		aU = bL
		goto q
	}
	goto ac
n:
	m.StepsLeft = b - 1
	Fn12115(m, X, Y, Z, 16828091, 37)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		K = X
		L = Y
		N = Z
		O = e
		P = c
		Q = as
		R = V
		S = W
		T = 0
		goto d
	}
	goto o
p:
	A = -1
	goto c
r:
	aV = c + 1
	ab = base.B2i32(e != aV)
	t = aV
	goto s
t:
	if ab != 0 {
		y = aa
		f = av
		aX = ab
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	bT = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	bU = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	ac = aw
	ad = bT
	ae = bU
	goto u
v:
	m.StepsLeft = b - 1
	Fn12115(m, ac, ad, ae, 16890375, 25)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bW = m.G1
	if bW == aW {
		K = ac
		L = ad
		N = ae
		O = e
		P = c
		Q = t
		R = V
		S = W
		T = aW
		goto d
	}
	goto w
x:
	A = -1
	goto c
z:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	z = aY
	d = c + 2
	D = aY - 48
	goto A
B:
	switch D {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto ad
	default:
		aD = y
		a9 = f
		ba = z
		aE = c
		goto G
	case 44:
		o = f
		p = z
		q = d
		goto b
	case 49:
		goto ae
	case 53:
		goto af
	case 54:
		goto ag
	case 62:
		bj = f
		bk = z
		bl = d
		goto V
	case 66:
		goto ah
	case 68:
		goto ai
	case 70:
		goto aj
	case 72:
	}
	a0 = 2
	a1 = 16
	a2 = C + 12
	a3 = 0
	a4 = e - d
	if uint32(a4) <= uint32(e) {
		goto ak
	}
	ay = a3
al:
	I = 0
	az = a3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == a0 {
		a8 = a0
		goto an
	}
	if I == ay {
		goto ao
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	a5 = J - 48
	if uint32(a5&255) <= 9 {
		ah = a5
		goto e
	}
	if uint32((J-97)&255) <= 5 {
		goto ap
	}
	if 6 <= uint32((J-65)&255) {
		goto aq
	}
	a6 = J - 55
ar:
	ah = a6
e:
	a7 = I + 1
	if uint32(ah) < uint32(a1) {
		I = a7
		az = ah + a1*az
		goto am
	}
	a8 = a7 - 1
an:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a8
as:
	aA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aA != 0 {
		bb = y
		bc = f
		bd = az
		aG = aA
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	ai = aB
	aj = b0
	ak = b1
	aC = aA
	goto C
ad:
	if uint32(e) <= uint32(t) {
		goto at
	}
	ax = e - t
	E = z - 48
	af = 1
	if uint32(e) < uint32(ax) {
		goto au
	}
	u = ax
av:
	if u == 1 {
		h = E
		i = u
		j = c
		k = ax
		g = af
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if 10 <= uint32((w-48)&255) {
		goto aw
	}
	n = w - 48
ax:
	if 7 < uint32(n) {
		h = E
		i = u
		j = c
		k = n
		g = af
		goto a
	}
	F = n + E<<3
	G = 2
	if u == G {
		h = F
		i = u
		j = c
		k = n
		g = G
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ag = v - 48
	if 10 <= uint32(ag&255) {
		goto ay
	}
	H = ag
az:
	if 7 < uint32(H) {
		h = F
		i = v
		j = H
		k = n
		g = G
		goto a
	}
	aZ = 3
	h = H | F<<(uint(aZ)%32)
	i = v
	j = H
	k = n
	g = aZ
a:
	aH = y
	aI = f
	ao = h
	bf = i
	bg = j
	bh = k
	bi = g
	ap = d + g - 1
	goto P
af:
	o = f
	p = 27
	q = d
	goto b
ae:
	o = f
	p = 7
	q = d
	goto b
aj:
	o = f
	p = 11
	q = d
	goto b
ag:
	o = f
	p = 12
	q = d
	goto b
ah:
	o = f
	p = 13
	q = d
	goto b
ai:
	o = f
	p = 9
	q = d
	goto b
at:
	h = 0
	i = e
	j = c
	k = t
	g = 0
	goto a
au:
	u = 0
	goto av
aw:
	if uint32((w-97)&255) < 6 {
		h = E
		i = u
		j = c
		k = w
		g = af
		goto a
	}
	if 6 <= uint32((w-65)&255) {
		h = E
		i = u
		j = c
		k = w
		g = af
		goto a
	}
	n = w - 55
	goto ax
ay:
	if uint32((v-97)&255) < 6 {
		h = F
		i = v
		j = ag
		k = n
		g = G
		goto a
	}
	if 6 <= uint32((v-65)&255) {
		h = F
		i = v
		j = ag
		k = n
		g = G
		goto a
	}
	H = v - 55
	goto az
ak:
	ay = a4
	goto al
ao:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ay
	goto as
ap:
	ah = J - 87
	goto e
aq:
	a6 = -1
	goto ar
D:
	m.StepsLeft = b - 1
	Fn12115(m, ai, aj, ak, 16876645, 18)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		K = ai
		L = aj
		N = ak
		O = e
		P = aC
		Q = t
		R = d
		S = D
		T = 2
		goto d
	}
	goto E
F:
	A = -1
	goto c
H:
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	al = aF
	am = b6
	an = b7
	goto I
J:
	m.StepsLeft = b - 1
	Fn12115(m, al, am, an, 16890433, 26)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		K = al
		L = am
		N = an
		O = e
		P = aE
		Q = t
		R = d
		S = D
		T = 3
		goto d
	}
	goto K
L:
	A = -1
	goto c
N:
	be = d
	goto O
Q:
	if uint32(ao) < 256 {
		o = aI
		p = ao
		q = ap
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	ce = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	aK = aJ
	aq = cd
	ar = ce
	goto R
S:
	m.StepsLeft = b - 1
	Fn12115(m, aK, aq, ar, 16887034, 19)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		K = aK
		L = aq
		N = ar
		O = bf
		P = bg
		Q = bh
		R = ap
		S = bi
		T = 4
		goto d
	}
	goto T
U:
	A = -1
	goto c
W:
	bm = bk
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	goto Z
aa:
	m.G0 = C + 16
	m.StepsLeft = b
	return A
}
