package p95

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p85"
	"math"
	"unsafe"
)

func Fn334(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bW, bX, bY, bZ, b0, x, b1, b2, b3, b4, b5, b6, l, F, aV int32
	var G, aW, H, b7, b8, b9, ca, cb, cc, cd, d, ce, cf, aX, y, e int32
	var cg, ch, aY, aZ, I, au, r, ci, J, a0, av, aw, ax, cj, a1, ck int32
	var cl, a2, s, cm, a3, a4, cn, a5, c, ay, co, cp, a6, cq, t, cr int32
	var W, cs, a7, a8, az, ct, cu, cv, X, cw, Y, cx, a9, cy, cz, ba int32
	var aA, Z, cA, bb, cB, cC, cD, cE, cF, aB, cG, cH, cI, aa, aC, bc int32
	var cJ, cK, cL, cM, cN, cO, cP, bd, cQ, cR, aD, cS, be, cT, cU, bf int32
	var cV, cW, cX, cY, cZ, c0, c1, aE, c2, c3, c4, bg, c5, u, c6, bh int32
	var ab, z, c7, c8, bi, aF, bj, c9, K, bk, bl, aG, aH, bm, ac, L int32
	var N, da, bn, ad, db, bo, dc, dd, de, df, dg, aI, dh, di, dj, ae int32
	var aJ, bp, dk, dl, dm, dn, do, dp, dq, bq, dr, ds, aK, dt, br, du int32
	var dv, bs, dw, dx, dy, dz, dA, dB, dC, aL, dD, dE, dF, bt, dG, aM int32
	var dH, af, dI, bu, dJ, dK, bv, dL, dM, bw, bx, n, o, dN, aN, ag int32
	var dO, A, dP, B, by, bz, bA, bB, q, C, bC, bD, bE, bF, bG, bH int32
	var dQ, ah, O, P, dR, bI, dS, dT, ai, dU, bJ, aj, p, v, dV, ak int32
	var dW, dX, al, dY, bK, dZ, d0, d1, d2, d3, aO, d4, d5, d6, am, aP int32
	var bL, d7, d8, d9, ea, eb, ec, ed, bM, ee, ef, aQ, eg, bN, eh, ei int32
	var bO, ej, ek, el, em, en, eo, ep, aR, eq, er, es, bP, et, aS, eu int32
	var bQ, ev, ew, Q, ex, bR, ey, ez, eA, aT, eB, an, eC, eD, ao, eE int32
	var bS, eF, eG, bT, ap, aU, eH, eI, bU, eJ, eK, bV, R, S, D, T int32
	var U, eL, V, aq, ar, as, at, eM, eN, eO, f, g, h, i, j, k int32
	var eP, eQ, eR, eS, eT, eU, E, eV, eW, eX int32
	w = 0
	bW = m.G1
	if bW == 2 {
		goto j
	}
	l = l0
	F = w
	aV = w
	G = w
	aW = w
	H = w
k:
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	d = w
m:
	ce = m.G1
	if ce == 0 {
		goto n
	}
	y = aV
	e = aW
o:
	cg = m.G1
	if cg == 0 {
		goto p
	}
	I = F
	au = y
	r = H
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	aw = au
	ax = G
s:
	cj = m.G1
	a1 = 0
	if base.B2i32(cj == a1)|base.B2i32(d == a1) != 0 {
		goto t
	}
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	a2 = aw
	s = ax
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	c = l
	ay = a2
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	t = ay
A:
	cr = m.G1
	if cr != 0 {
		goto B
	}
	W = base.B2i32(t < -2142683646)
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	az = W
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	X = t
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	Y = az
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	ba = X
K:
	aA = Y
	Z = ba
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	u = Z
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	ab = aA
	z = r
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	ac = ab
	L = s
	N = z
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	ad = ac
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aM = ad
V:
	dH = m.G1
	if dH == 0 {
		goto W
	}
	af = aM
X:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
	bv = u
Z:
	dL = m.G1
	if dL == 0 {
		goto aa
	}
	bw = N
ab:
	bx = af
	n = bv
	o = bw
ac:
	dN = m.G1
	if dN == 0 {
		goto ad
	}
	aN = bx
	ag = L
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	ah = c
	O = aN
	P = ag
ag:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	ai = ah
ai:
	dU = m.G1
	if ai != 0 {
		goto aj
	}
	bJ = 1
ak:
	if bJ == 0 {
		R = ai
		S = O
		D = n
		T = P
		U = o
		goto b
	}
	aj = ai
	p = O
	v = P
c:
	dV = m.G1
	if dV != 0 {
		goto al
	}
	ak = base.B2i32(p&1 == 0)
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	al = ak
ao:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 8) != 0 {
		goto ap
	}
	aS = al
aq:
	eu = m.G1
	if eu == 0 {
		ap = aS
		aU = v
		goto ar
	}
	bQ = aS
as:
	ev = m.G1
	if ev == 0 {
		goto at
	}
	Q = bQ
au:
	ex = m.G1
	if Q != 0 {
		goto av
	}
	bR = 1
aw:
	if bR != 0 {
		goto ax
	}
	an = Q
ay:
	eC = m.G1
	if eC == 0 {
		goto az
	}
	ao = v
aA:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	bT = an
aC:
	ap = bT
	aU = ao
ar:
	eH = m.G1
	if eH == 0 {
		goto aD
	}
aE:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	bV = n
aG:
	R = ap
	S = p
	D = bV
	T = aU
	U = o
b:
	eL = m.G1
	if eL == 0 {
		goto aH
	}
	V = R
	aq = S
	ar = D
	as = T
	at = U
d:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 12) != 0 {
		goto aI
	}
aJ:
	eO = m.G1
	if eO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = b1
	F = b6
	aV = b5
	G = b2
	aW = b3
	H = b4
	goto k
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = k
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = j
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	m.StepsLeft = b
	return 0
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	d = cd
	goto m
n:
	cf = m.G0
	aX = cf - 80
	m.G0 = aX
	y = base.B2i32(l == 0)
	e = aX
	goto o
p:
	if y != 0 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	if l&3 != 0 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if ch&31 != 12 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = aY & -2
	I = aZ
	au = aZ
	r = aY
	goto q
r:
	J = au
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.B2i32(J == 17210948)
	if J == 17210948 {
		a2 = J
		s = a0
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if av != 0 {
		J = av
		goto aL
	}
	aw = av
	ax = a0
	goto s
t:
	m.StepsLeft = b - 1
	Fn4999(m, I, 17210948)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		f = l
		g = I
		h = aw
		i = ax
		j = r
		k = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a3 = l + 20
	a4 = r & 1
	if a4 != 0 {
		goto aM
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = cn
aN:
	c = a5
	ay = a4
	goto y
aM:
	a5 = a3
	goto aN
z:
	m.StepsLeft = b - 1
	cp = Fn443(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cq = m.G1
	if cq == a6 {
		f = c
		g = I
		h = ay
		i = s
		j = r
		k = a6
		goto a
	}
	t = cp
	goto A
B:
	W = I
	goto C
D:
	if W != 0 {
		a8 = W
		goto f
	}
	a7 = base.B2i32(t&1 == 0)
	if t&1 == 0 {
		a8 = a7
		goto f
	}
	aA = a7
	Z = t - 4800002
	goto L
f:
	az = a8
	goto E
F:
	m.StepsLeft = b - 1
	cu = Fn443(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = az
		h = t
		i = s
		j = r
		k = 2
		goto a
	}
	X = cu
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 4800003
	Y = e - -64
	goto I
J:
	a9 = 1
	m.StepsLeft = b - 1
	cy = Fn10737(m, X, 45, a9, Y)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == a9 {
		f = c
		g = Y
		h = X
		i = s
		j = r
		k = 3
		goto a
	}
	ba = cy
	goto K
M:
	bb = 0
	cB = m.G1
	if cB == 2 {
		goto aO
	}
	aa = Z
	aC = 3
	bc = bb
aP:
	cJ = m.G1
	if cJ == 2 {
		goto aQ
	}
	bd = bb
aR:
	cQ = m.G1
	if cQ == 0 {
		goto aS
	}
	aD = bc
aT:
	cS = m.G1
	be = 0
	if base.B2i32(cS == be)|base.B2i32(bd == be) != 0 {
		goto aU
	}
	bf = aa
aV:
	cV = m.G1
	if cV == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c5 = m.G1
	if c5 == 1 {
		f = c
		g = aA
		h = Z
		i = s
		j = r
		k = 4
		goto a
	}
	u = bg
	goto N
aO:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aB)))
	cH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aa = cG
	aC = cH
	bc = cI
	goto aP
aX:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aa
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	bg = 0
	goto g
aQ:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bd = cP
	goto aR
aS:
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = cR
	goto aT
aU:
	m.StepsLeft = b - 1
	cT = Fn8532(m, aD, aa, aC)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aX
	}
	bf = cT
	goto aV
aW:
	bg = bf
	goto g
O:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = base.B2i32(bh&128 == 0)
	z = bh
	goto P
Q:
	if ab != 0 {
		R = c
		S = ab
		D = u
		T = s
		U = z
		goto b
	}
	if z&2 != 0 {
		goto aY
	}
	bi = z | 2
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = 63
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aF&bj - c9 + int32(uint32(aF)>>12)&31*3600 + int32(uint32(aF)>>6)&bj*60
	bk = 86400
	if 86399 < uint32(K) {
		goto aZ
	}
	bl = K
a0:
	if K < 0 {
		goto a1
	}
	aG = bl
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = aG
	bm = bi
a3:
	ac = aH
	L = base.B2i32(aH == 0)
	N = bm
	goto R
aY:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = c8
	bm = z
	goto a3
aZ:
	bl = K - bk
	goto a0
a1:
	aG = K + bk
	goto a2
S:
	if L != 0 {
		bx = ac
		n = u
		o = N
		goto ac
	}
	bn = 1
	ad = ac<<(uint(bn)%32) | bn
	goto T
U:
	bo = 0
	dc = m.G1
	if dc == 2 {
		goto a4
	}
	ae = ad
	aJ = 172801
	bp = bo
a5:
	dk = m.G1
	if dk == 2 {
		goto a6
	}
	bq = bo
a7:
	dr = m.G1
	if dr == 0 {
		goto a8
	}
	aK = bp
a9:
	dt = m.G1
	br = 0
	if base.B2i32(dt == br)|base.B2i32(bq == br) != 0 {
		goto ba
	}
	bs = ae
bb:
	dw = m.G1
	if dw == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G1
	if dG == 1 {
		f = c
		g = ad
		h = u
		i = L
		j = N
		k = 5
		goto a
	}
	aM = bt
	goto V
a4:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aI)))
	di = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ae = dh
	aJ = di
	bp = dj
	goto a5
bd:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ae
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	bt = 0
	goto h
a6:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bq = dq
	goto a7
a8:
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = ds
	goto a9
ba:
	m.StepsLeft = b - 1
	du = Fn8532(m, aK, ae, aJ)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto bd
	}
	bs = du
	goto bb
bc:
	bt = bs
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	af = e + 48
	goto X
Y:
	bu = 1
	m.StepsLeft = b - 1
	dJ = Fn10737(m, u, 43, bu, af)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bu {
		f = c
		g = af
		h = u
		i = L
		j = N
		k = 6
		goto a
	}
	bv = dJ
	goto Z
aa:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = dM
	goto ab
ad:
	aN = 1
	ag = base.B2i32(o&128 == 0)
	goto ae
af:
	if ag != 0 {
		B = aN
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A == 0 {
		B = A
		goto e
	}
	if A&3 != 0 {
		B = A
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	q = A
	C = ag
	bC = dP & 31
be:
	bD = bC - 10
	switch bD {
	case 0:
		aj = bD
		p = q
		v = C
		goto c
	default:
		bH = q
	case 5:
		goto bf
	case 11:
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = e + 32
	O = bH
	P = dQ
	goto ag
bf:
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bG = base.B2i32(bF != 1)
	if bF != 1 {
		aj = bG
		p = q
		v = C
		goto c
	}
	R = bG
	S = q
	D = n
	T = C
	U = o
	goto b
bg:
	bE = base.B2i32(2 <= uint32(q))
	if 2 <= uint32(q) {
		aj = bE
		p = q
		v = C
		goto c
	}
	R = bE
	S = q
	D = n
	T = C
	U = o
	goto b
e:
	by = base.I32_rotl(B, int32(31))
	bz = base.B2i32(5 < uint32(by))
	bA = 1
	if bA<<(uint(by)%32)&43 != 0 {
		goto bi
	}
	bB = bA
bj:
	if bB == 0 {
		bH = B
		goto bh
	}
	q = B
	C = bz
	bC = B&1 | 20
	goto be
bi:
	bB = bz
	goto bj
ah:
	bI = 1
	m.StepsLeft = b - 1
	dS = Fn10737(m, O, P, bI, ah)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bI {
		f = ah
		g = O
		h = n
		i = P
		j = o
		k = 7
		goto a
	}
	ai = dS
	goto ai
aj:
	bJ = dU
	goto ak
al:
	ak = aj
	goto am
an:
	if ak != 0 {
		bQ = ak
		goto as
	}
	dX = *(*int32)(unsafe.Add(a, _consts[2]))
	al = dX
	goto ao
ap:
	bK = 0
	dZ = m.G1
	if dZ == 2 {
		goto bk
	}
	am = p
	aP = al
	bL = bK
bl:
	d7 = m.G1
	if d7 == 2 {
		goto bm
	}
	bM = bK
bn:
	ee = m.G1
	if ee == 0 {
		goto bo
	}
	aQ = bL
bp:
	eg = m.G1
	bN = 0
	if base.B2i32(eg == bN)|base.B2i32(bM == bN) != 0 {
		goto bq
	}
	bO = am
br:
	ej = m.G1
	if ej == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	et = m.G1
	if et == 1 {
		f = al
		g = p
		h = n
		i = v
		j = o
		k = 8
		goto a
	}
	aS = bP
	goto aq
bk:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	am = d4
	aP = d5
	bL = d6
	goto bl
bt:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = am
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bP = 0
	goto i
bm:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bM = ed
	goto bn
bo:
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = ef
	goto bp
bq:
	m.StepsLeft = b - 1
	eh = Fn8532(m, aQ, am, aP)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bt
	}
	bO = eh
	goto br
bs:
	bP = bO
	goto i
at:
	ew = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = ew
	goto au
av:
	bR = ex
	goto aw
ax:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 9) != 0 {
		goto bu
	}
	aT = Q
bv:
	eB = m.G1
	if eB == 0 {
		goto bw
	}
bx:
	an = aT
	goto ay
bu:
	m.StepsLeft = b - 1
	ez = Fn9860(m, 16835386, 3)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = Q
		g = p
		h = n
		i = v
		j = o
		k = 9
		goto a
	}
	aT = ez
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[3])) = aT
	goto bx
az:
	eD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eD
	ao = e + 16
	goto aA
aB:
	bS = 1
	m.StepsLeft = b - 1
	eF = Fn10737(m, p, an, bS, ao)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bS {
		f = an
		g = p
		h = n
		i = ao
		j = o
		k = 10
		goto a
	}
	bT = eF
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	goto aE
aF:
	bU = 1
	m.StepsLeft = b - 1
	eJ = Fn10737(m, n, 43, bU, e)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bU {
		f = ap
		g = p
		h = n
		i = aU
		j = o
		k = 11
		goto a
	}
	bV = eJ
	goto aG
aH:
	m.G0 = e + 80
	m.StepsLeft = b
	return D
aI:
	m.StepsLeft = b - 1
	Fn5000(m, V, 16872165)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		f = V
		g = aq
		h = ar
		i = as
		j = at
		k = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn357(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, dI, dJ, dK, dL, dM, y, dN, dO, dP, dQ, dR, dS, j, P, bs int32
	var Q, bt, u, dT, dU, dV, dW, dX, dY, dZ, i, d0, d1, bu, I, d int32
	var d2, d3, bv, bw, aC, ac, R, d4, ad, aD, aE, d5, bx, d6, d7, aF int32
	var d8, by, bz, d9, bA, b, aG, ea, eb, bB, ec, D, ed, bC, S, v int32
	var ee, bD, ef, aH, eg, aI, z, eh, ei, ej, bE, bF, bG, bH, aJ, bI int32
	var bJ, bK, bL, bM, bN, bO, aK, ek, el, bP, bQ, bR, em, bS, en, eo int32
	var ep, bT, eq, bU, aL, aM, er, ae, es, et, eu, ev, ew, af, ex, ey int32
	var ez, e, bV, bW, eA, eB, eC, eD, eE, eF, eG, bX, eH, eI, bY, bZ int32
	var ag, b0, w, eJ, eK, eL, aN, b1, b2, T, b3, b4, aO, b5, b6, eM int32
	var b7, b8, aP, eN, b9, eO, eP, ca, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, ah, e2, e3, e4, e5, aQ, U, V, e6, E, aR, cb int32
	var e7, e8, cc, cd, W, ai, aj, e9, aS, fa, aT, A, fb, fc, fd, ce int32
	var cf, cg, ch, aU, ci, cj, ck, cl, cm, cn, co, aV, fe, ff, cp, cq int32
	var cr, fg, cs, fh, fi, ct, fj, cu, fk, cv, aW, aX, fl, ak, fm, fn int32
	var fo, fp, fq, al, fr, fs, ft, f, cw, cx, fu, fv, fw, fx, fy, fz int32
	var fA, cy, fB, fC, cz, cA, am, cB, x, fD, fE, fF, aY, cC, cD, X int32
	var cE, cF, aZ, cG, cH, fG, cI, cJ, a0, fH, cK, fI, fJ, cL, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, an, fW, fX, fY, fZ, f0 int32
	var f1, cM, a1, a2, J, F, f2, f3, g, K, f4, cN, f5, f6, f7, f8 int32
	var f9, ga, gb, cO, gc, gd, a3, a4, a5, cP, cQ, ge, gf, a6, a7, ao int32
	var cR, cS, a8, ap, gg, B, aq, ar, cT, cU, gh, gi, gj, gk, gl, gm int32
	var cV, cW, cX, cY, a9, cZ, c0, c1, c2, c3, c4, c5, ba, gn, gp, c6 int32
	var c7, c8, gq, c9, gr, da, db, bb, bc, bd, be, as, gs, Y, at, au int32
	var av, aw, gt, gu, gv, k, l, n, o, p, q, gw, gx, gy, gz, gA int32
	var gB, C, gC, gD, gE int32
	var dc, gF, gG, h, r, gH, L, ax, dd, de, df, dg, dh, di, bf, dj float64
	var dk, bg, gI, bh, gJ, dl, Z, aa, gK, N, ay, dm, dn, do, dp, dq float64
	var dr, bi, ds, dt, bj, gL, bk, gM, du, G, gN, bl, bm, gO, dv, O float64
	var gP, bn, bo, gQ, dw, ab, az, dx, dy, dz, dA, dB, dC, bp, dD, dE float64
	var bq, br, aA, aB, s, t float64
	var dF, dG, dH int64
	H = 0
	dc = float64(0)
	dI = m.G1
	if dI == 2 {
		goto n
	}
	j = l0
	P = H
	bs = H
	Q = H
	bt = H
	h = dc
	u = H
	r = dc
o:
	dT = m.G1
	if dT == 2 {
		goto p
	}
	i = H
q:
	d0 = m.G1
	if d0 == 0 {
		goto r
	}
	I = bs
	d = bt
s:
	d2 = m.G1
	if d2 == 0 {
		goto t
	}
	aC = P
	ac = I
	R = Q
u:
	d4 = m.G1
	if d4 == 0 {
		goto v
	}
	aE = aC
w:
	d5 = m.G1
	bx = 0
	if base.B2i32(d5 == bx)|base.B2i32(i == bx) != 0 {
		goto x
	}
y:
	d7 = m.G1
	if d7 == 0 {
		goto z
	}
	aF = aE
A:
	d8 = m.G1
	if d8 == 0 {
		goto B
	}
	b = j
	aG = ac
C:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	D = aF
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	S = aG
	v = R
G:
	ee = m.G1
	if D != 0 {
		goto H
	}
	bD = 1
I:
	if bD != 0 {
		goto J
	}
	W = D
	ai = S
	aj = u
	aa = r
K:
	e9 = m.G1
	if e9 == 0 {
		goto L
	}
	aT = ai
	A = aj
M:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	N = aa
O:
	fd = m.G1
	if fd == 0 {
		goto P
	}
	aW = aT
	aX = A
	bj = N
Q:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	f0 = m.G1
	if f0 == 0 {
		goto T
	}
	cM = v
U:
	a1 = W
	a2 = aW
	J = cM
	F = aX
	G = bj
c:
	f2 = m.G1
	if f2 == 0 {
		goto V
	}
	g = a1
	K = a2
W:
	f4 = m.G1
	if K != 0 {
		goto X
	}
	cN = 1
Y:
	if cN != 0 {
		goto Z
	}
	bm = h
aa:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	dv = bm
ac:
	O = dv
ad:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto ae
	}
	if base.F64_eq(O, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto af
	}
	if g < 0 {
		goto ag
	}
	gf = base.I32_div_u_s(g, int32(100))
	a6 = gf
ah:
	a7 = 2
	ao = g * 1461
	if g < 0 {
		goto ai
	}
	cR = int32(uint32(ao) >> (uint(a7) % 32))
aj:
	cS = a6>>(uint(a7)%32) + (cR - a6) + 1721120
	if base.F64_gt(O, base.F64_convert_i32_s(cS)) == 0 {
		a8 = ao
		ap = cS
		goto d
	}
	a8 = ao
	ap = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(g+4716), float64(365.25))), float64(122)), float64(1)), float64(-1524)))
d:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = ap - 1
	aq = a8
	ar = ap
	cT = gg & 128
ak:
	if cT != 0 {
		goto al
	}
	cU = 1
am:
	if cU != 0 {
		goto an
	}
	bo = O
ao:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
	dw = bo
aq:
	ab = dw
ar:
	gm = m.G1
	if gm != 0 {
		goto as
	}
	cV = d + 12
	cW = d + 8
	cX = d + 4
	az = base.F64_convert_i32_s(B)
	if uint32(B-538000001) < 3392967295 {
		goto e
	}
	if base.B2i32(base.F64_le(ab, az) == 0)&base.F64_ne(ab, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	cY = B << 2
	a9 = cY - 6884477
	if a9 < 0 {
		goto at
	}
	c2 = 146097
	c3 = base.I32_div_u_s(a9, c2)
	c4 = a9 - c3*c2
	c5 = c3
au:
	dH = base.I64_extend_i32_u(c4|3) * 2939745
	ba = base.I32_wrap_i64(dH)
	gn = base.B2i32(3598247879 < uint32(ba))
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_wrap_i64(int64(uint64(dH)>>32)) + c5*100 + gn
	gp = base.I32_div_u_s(ba, int32(11758980))
	c6 = gp*2141 + 197913
	c7 = int32(uint32(c6) >> 16)
	if 3598247879 < uint32(ba) {
		goto av
	}
	c8 = c7
aw:
	*(*int32)(unsafe.Add(a, uint32(cW))) = c8
	gq = base.I32_div_u_s(c6&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cX))) = gq + 1
ax:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gr == 29 {
		goto ay
	}
	da = 0
az:
	db = da
aA:
	bb = B
	bc = aq
	bd = ar
	bq = ab
	be = F
	br = G
	as = db
f:
	gs = m.G1
	if gs == 0 {
		goto aB
	}
	Y = as
	at = bb
	au = bc
	av = bd
	aA = bq
	aw = be
	aB = br
b:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 10) != 0 {
		goto aC
	}
aD:
	gv = m.G1
	if gv == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 40
	dM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gF = *(*float64)(unsafe.Add(a, uint32(y)+32))
	gG = *(*float64)(unsafe.Add(a, uint32(y)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = dN
	P = dS
	bs = dO
	Q = dP
	bt = dQ
	h = gG
	u = dR
	r = gF
	goto o
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = q
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(C)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = t
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 40
	m.StepsLeft = c
	return 0
p:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	i = dZ
	goto q
r:
	d1 = m.G0
	bu = d1 - 16
	m.G0 = bu
	I = base.B2i32(j == 0)
	d = bu
	goto s
t:
	if I != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aA = h
		aw = u
		aB = r
		goto b
	}
	if j&3 != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aA = h
		aw = u
		aB = r
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d3&31 != 12 {
		Y = j
		at = P
		au = I
		av = Q
		aA = h
		aw = u
		aB = r
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bw = bv & -2
	aC = bw
	ac = bw
	R = bv
	goto u
v:
	ad = aC
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ad == 17210948 {
		aF = ad
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aD != 0 {
		ad = aD
		goto aF
	}
	aE = aD
	goto w
x:
	m.StepsLeft = c - 1
	Fn4999(m, ac, 17210948)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = j
		l = aE
		n = ac
		o = R
		s = h
		p = u
		t = r
		q = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = j + 20
	bz = R & 1
	if bz != 0 {
		goto aG
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = d9
aH:
	b = bA
	aG = bz
	goto C
aG:
	bA = by
	goto aH
D:
	m.StepsLeft = c - 1
	eb = Fn454(m, b)
	a = m.M
	c = m.StepsLeft
	bB = 1
	ec = m.G1
	if ec == bB {
		k = b
		l = aF
		n = aG
		o = R
		s = h
		p = u
		t = r
		q = bB
		goto a
	}
	D = eb
	goto E
F:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bC & 128
	v = bC
	goto G
H:
	bD = ee
	goto I
J:
	ef = m.G1
	if ef == 0 {
		goto aI
	}
	aI = S
	z = u
aJ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 2) != 0 {
		goto aK
	}
	L = r
aL:
	ej = m.G1
	if ej == 0 {
		goto aM
	}
	aL = aI
	aM = z
	bg = L
aN:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto aO
	}
aP:
	aQ = D
	U = aL
	V = aM
	Z = bg
g:
	e6 = m.G1
	if e6 == 0 {
		goto aQ
	}
	W = aQ
	ai = U
	aj = V
	aa = Z
	goto K
aI:
	if S != 0 {
		aL = S
		aM = u
		bg = r
		goto aN
	}
	aH = v & 4
	if aH != 0 {
		aQ = D
		U = aH
		V = u
		Z = r
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = aH
	z = eg
	goto aJ
aK:
	m.StepsLeft = c - 1
	gH = Fn449(m, b)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = b
		l = D
		n = aI
		o = v
		s = h
		p = z
		t = r
		q = 2
		goto a
	}
	L = gH
	goto aL
aM:
	bE = d + 12
	bF = d + 8
	bG = d + 4
	ax = base.F64_convert_i32_s(z)
	if uint32(z-538000001) < 3392967295 {
		goto h
	}
	if base.B2i32(base.F64_le(L, ax) == 0)&base.F64_ne(L, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	bH = z << 2
	aJ = bH - 6884477
	if aJ < 0 {
		goto aR
	}
	bL = 146097
	bM = base.I32_div_u_s(aJ, bL)
	bN = aJ - bM*bL
	bO = bM
aS:
	dF = base.I64_extend_i32_u(bN|3) * 2939745
	aK = base.I32_wrap_i64(dF)
	ek = base.B2i32(3598247879 < uint32(aK))
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_wrap_i64(int64(uint64(dF)>>32)) + bO*100 + ek
	el = base.I32_div_u_s(aK, int32(11758980))
	bP = el*2141 + 197913
	bQ = int32(uint32(bP) >> 16)
	if 3598247879 < uint32(aK) {
		goto aT
	}
	bR = bQ
aU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bR
	em = base.I32_div_u_s(bP&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bG))) = em + 1
aV:
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eo | 4
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = ep << 17
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = bT | eq<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	aQ = bT
	U = bU
	V = z
	Z = L
	goto g
h:
	if base.F64_gt(L, ax) == 0 {
		goto aW
	}
	de = ax
aX:
	df = base.F64_add(de, float64(1524))
	dg = float64(365.25)
	dh = base.F64_floor(base.F64_div(base.F64_add(df, float64(-122.1)), dg))
	di = base.F64_sub(df, base.F64_floor(base.F64_mul(dh, dg)))
	bf = base.F64_floor(base.F64_div(di, float64(30.6001)))
	bS = base.F64_le(bf, float64(13))
	if bS != 0 {
		goto aY
	}
	dj = float64(-4715)
aZ:
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_trunc_sat_f64_s(base.F64_add(dh, dj))
	if bS != 0 {
		goto a0
	}
	dk = float64(-13)
a1:
	*(*int32)(unsafe.Add(a, uint32(bF))) = base.I32_trunc_sat_f64_s(base.F64_add(bf, dk))
	*(*int32)(unsafe.Add(a, uint32(bG))) = base.I32_trunc_sat_f64_s(base.F64_sub(di, base.F64_floor(base.F64_mul(bf, float64(30.6001)))))
	goto aV
aR:
	bI = 6884476 - bH
	bJ = 146097
	bK = base.I32_div_u_s(bI, bJ)
	bN = bK*bJ - bI + 146096
	bO = bK ^ -1
	goto aS
aT:
	bR = bQ - 12
	goto aU
aW:
	dd = base.F64_floor(base.F64_div(base.F64_add(ax, float64(-1.86721625e+06)), float64(36524.25)))
	de = base.F64_sub(base.F64_add(dd, base.F64_convert_i32_s(z+1)), base.F64_floor(base.F64_mul(dd, float64(0.25))))
	goto aX
aY:
	dj = float64(-4716)
	goto aZ
a0:
	dk = float64(-1)
	goto a1
aO:
	ae = 0
	es = m.G1
	if es == 2 {
		goto a2
	}
	e = b
	bV = ae
	bW = ae
	bh = float64(0)
a3:
	eA = m.G1
	if eA == 2 {
		goto a4
	}
	bX = ae
a5:
	eH = m.G1
	if eH == 0 {
		goto a6
	}
	ag = bV
	b0 = ae
	w = bW
a7:
	eJ = m.G1
	if eJ == 0 {
		goto a8
	}
	aP = ag
a9:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(bX == b9) != 0 {
		goto ba
	}
	dl = bh
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
i:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
j:
	e5 = m.G1
	if e5 == 1 {
		k = b
		l = D
		n = aL
		o = v
		s = h
		p = aM
		t = bg
		q = 3
		goto a
	}
	goto aP
a2:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 20
	ew = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	ey = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gI = *(*float64)(unsafe.Add(a, uint32(af)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e = ex
	bV = ez
	bW = ey
	bh = gI
	goto a3
be:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(ah)+12)) = bh
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 20
	goto j
a4:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bX = eG
	goto a5
a6:
	eI = m.G0
	bY = eI - 16
	m.G0 = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bZ
	b0 = bZ & 4
	w = bY
	goto a7
a8:
	if b0 != 0 {
		goto i
	}
	if ag&2 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag | 2
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = 63
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = aN&b1 - b2 + int32(uint32(aN)>>12)&31*3600 + int32(uint32(aN)>>6)&b1*60
	b3 = 86400
	if 86399 < uint32(T) {
		goto bg
	}
	b4 = T
bh:
	if T < 0 {
		goto bi
	}
	aO = b4
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	b5 = aO
	b6 = b2
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = b5 + b6
	if b7 < 0 {
		goto bl
	}
	b8 = base.B2i32(86399 < uint32(b7))
bm:
	aP = eM + b8
	goto a9
bf:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = eL
	b6 = eK
	goto bk
bg:
	b4 = T - b3
	goto bh
bi:
	aO = T + b3
	goto bj
bl:
	b8 = -1
	goto bm
ba:
	m.StepsLeft = c - 1
	gJ = Fn452(m, e)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto be
	}
	dl = gJ
	goto bb
bc:
	ca = 4
	m.StepsLeft = c - 1
	Fn450(m, aP, dl, w+12, w+8, w+ca)
	a = m.M
	c = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eR | ca
	eS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eS&131071 | eT<<22 | eU<<17
	goto i
bd:
	m.G0 = w + 16
	goto j
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = base.I32_rem_s(E, int32(100))
	if E&3 == 0 {
		goto bn
	}
bo:
	cb = 0
	if E < cb {
		goto bp
	}
	e8 = base.I32_rem_u_s(E, int32(400))
	cc = e8
bq:
	if cc != 0 {
		goto br
	}
	cd = 6
bs:
	bb = E
	bc = U
	bd = aR
	bq = h
	be = V
	br = Z
	as = cd
	goto f
bn:
	if aR != 0 {
		bb = E
		bc = U
		bd = aR
		bq = h
		be = V
		br = Z
		as = 6
		goto f
	}
	goto bo
bp:
	e7 = base.I32_rem_u_s(E^-1, int32(400))
	cc = 399 - e7
	goto bq
br:
	cd = cb
	goto bs
L:
	if ai != 0 {
		aW = ai
		aX = aj
		bj = aa
		goto Q
	}
	aS = v & 4
	if aS != 0 {
		a1 = W
		a2 = aS
		J = v
		F = aj
		G = aa
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = aS
	A = fa
	goto M
N:
	m.StepsLeft = c - 1
	gK = Fn449(m, b)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = b
		l = W
		n = aT
		o = v
		s = h
		p = A
		t = aa
		q = 4
		goto a
	}
	N = gK
	goto O
P:
	ce = d + 12
	cf = d + 8
	cg = d + 4
	ay = base.F64_convert_i32_s(A)
	if uint32(A-538000001) < 3392967295 {
		goto k
	}
	if base.B2i32(base.F64_le(N, ay) == 0)&base.F64_ne(N, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	ch = A << 2
	aU = ch - 6884477
	if aU < 0 {
		goto bt
	}
	cl = 146097
	cm = base.I32_div_u_s(aU, cl)
	cn = aU - cm*cl
	co = cm
bu:
	dG = base.I64_extend_i32_u(cn|3) * 2939745
	aV = base.I32_wrap_i64(dG)
	fe = base.B2i32(3598247879 < uint32(aV))
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_wrap_i64(int64(uint64(dG)>>32)) + co*100 + fe
	ff = base.I32_div_u_s(aV, int32(11758980))
	cp = ff*2141 + 197913
	cq = int32(uint32(cp) >> 16)
	if 3598247879 < uint32(aV) {
		goto bv
	}
	cr = cq
bw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = cr
	fg = base.I32_div_u_s(cp&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cg))) = fg + 1
bx:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = fi | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = fj << 17
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = cu | fk<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	a1 = cu
	a2 = cv
	J = ct
	F = A
	G = N
	goto c
k:
	if base.F64_gt(N, ay) == 0 {
		goto by
	}
	dn = ay
bz:
	do = base.F64_add(dn, float64(1524))
	dp = float64(365.25)
	dq = base.F64_floor(base.F64_div(base.F64_add(do, float64(-122.1)), dp))
	dr = base.F64_sub(do, base.F64_floor(base.F64_mul(dq, dp)))
	bi = base.F64_floor(base.F64_div(dr, float64(30.6001)))
	cs = base.F64_le(bi, float64(13))
	if cs != 0 {
		goto bA
	}
	ds = float64(-4715)
bB:
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_trunc_sat_f64_s(base.F64_add(dq, ds))
	if cs != 0 {
		goto bC
	}
	dt = float64(-13)
bD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = base.I32_trunc_sat_f64_s(base.F64_add(bi, dt))
	*(*int32)(unsafe.Add(a, uint32(cg))) = base.I32_trunc_sat_f64_s(base.F64_sub(dr, base.F64_floor(base.F64_mul(bi, float64(30.6001)))))
	goto bx
bt:
	ci = 6884476 - ch
	cj = 146097
	ck = base.I32_div_u_s(ci, cj)
	cn = ck*cj - ci + 146096
	co = ck ^ -1
	goto bu
bv:
	cr = cq - 12
	goto bw
by:
	dm = base.F64_floor(base.F64_div(base.F64_add(ay, float64(-1.86721625e+06)), float64(36524.25)))
	dn = base.F64_sub(base.F64_add(dm, base.F64_convert_i32_s(A+1)), base.F64_floor(base.F64_mul(dm, float64(0.25))))
	goto bz
bA:
	ds = float64(-4716)
	goto bB
bC:
	dt = float64(-1)
	goto bD
R:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bE
	}
	f = b
	cw = ak
	cx = ak
	bk = float64(0)
bF:
	fu = m.G1
	if fu == 2 {
		goto bG
	}
	cy = ak
bH:
	fB = m.G1
	if fB == 0 {
		goto bI
	}
	am = cw
	cB = ak
	x = cx
bJ:
	fD = m.G1
	if fD == 0 {
		goto bK
	}
	a0 = am
bL:
	fH = m.G1
	cK = 0
	if base.B2i32(fH == cK)|base.B2i32(cy == cK) != 0 {
		goto bM
	}
	du = bk
bN:
	fJ = m.G1
	if fJ == 0 {
		goto bO
	}
l:
	fP = m.G1
	if fP == 0 {
		goto bP
	}
m:
	fZ = m.G1
	if fZ == 1 {
		k = b
		l = W
		n = aW
		o = v
		s = h
		p = aX
		t = bj
		q = 5
		goto a
	}
	goto S
bE:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(al)))
	fs = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gL = *(*float64)(unsafe.Add(a, uint32(al)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = fr
	cw = ft
	cx = fs
	bk = gL
	goto bF
bQ:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(an)+12)) = bk
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	goto m
bG:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cy = fA
	goto bH
bI:
	fC = m.G0
	cz = fC - 16
	m.G0 = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cA
	cB = cA & 4
	x = cz
	goto bJ
bK:
	if cB != 0 {
		goto l
	}
	if am&2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am | 2
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = 63
	cD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	X = aY&cC - cD + int32(uint32(aY)>>12)&31*3600 + int32(uint32(aY)>>6)&cC*60
	cE = 86400
	if 86399 < uint32(X) {
		goto bS
	}
	cF = X
bT:
	if X < 0 {
		goto bU
	}
	aZ = cF
bV:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aZ
	cG = aZ
	cH = cD
bW:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = cG + cH
	if cI < 0 {
		goto bX
	}
	cJ = base.B2i32(86399 < uint32(cI))
bY:
	a0 = fG + cJ
	goto bL
bR:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cG = fF
	cH = fE
	goto bW
bS:
	cF = X - cE
	goto bT
bU:
	aZ = X + cE
	goto bV
bX:
	cJ = -1
	goto bY
bM:
	m.StepsLeft = c - 1
	gM = Fn452(m, f)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bQ
	}
	du = gM
	goto bN
bO:
	cL = 4
	m.StepsLeft = c - 1
	Fn450(m, a0, du, x+12, x+8, x+cL)
	a = m.M
	c = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fL | cL
	fM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fM&131071 | fN<<22 | fO<<17
	goto l
bP:
	m.G0 = x + 16
	goto m
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = f1
	goto U
V:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = f3
	K = J & 128
	goto W
X:
	cN = f4
	goto Y
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 6) != 0 {
		goto bZ
	}
	bl = h
b0:
	f7 = m.G1
	if f7 == 0 {
		O = bl
		goto ad
	}
	bm = bl
	goto aa
bZ:
	m.StepsLeft = c - 1
	gN = Fn449(m, b)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		k = b
		l = g
		n = K
		o = J
		s = h
		p = F
		t = G
		q = 6
		goto a
	}
	bl = gN
	goto b0
ab:
	m.StepsLeft = c - 1
	gO = Fn452(m, b)
	a = m.M
	c = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		k = b
		l = g
		n = K
		o = J
		s = bm
		p = F
		t = G
		q = 7
		goto a
	}
	dv = gO
	goto ac
ae:
	B = g
	aq = K
	ar = J
	cT = K
	goto ak
af:
	if g < 0 {
		goto b1
	}
	gd = base.I32_div_u_s(g, int32(100))
	a3 = gd
b2:
	a4 = 2
	a5 = g * 1461
	if g < 0 {
		goto b3
	}
	cP = int32(uint32(a5) >> (uint(a4) % 32))
b4:
	a8 = a5
	ap = a3>>(uint(a4)%32) + (cP - a3) + 1721120
	goto d
b1:
	cO = -1
	gc = base.I32_div_u_s(g^cO, int32(100))
	a3 = gc ^ cO
	goto b2
b3:
	cP = a5 >> (uint(a4) % 32)
	goto b4
ag:
	cQ = -1
	ge = base.I32_div_u_s(g^cQ, int32(100))
	a6 = ge ^ cQ
	goto ah
ai:
	cR = ao >> (uint(a7) % 32)
	goto aj
al:
	cU = ga
	goto am
an:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 8) != 0 {
		goto b5
	}
	bn = O
b6:
	gj = m.G1
	if gj == 0 {
		ab = bn
		goto ar
	}
	bo = bn
	goto ao
b5:
	m.StepsLeft = c - 1
	gP = Fn449(m, b)
	a = m.M
	c = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		k = b
		l = B
		n = aq
		o = ar
		s = O
		p = F
		t = G
		q = 8
		goto a
	}
	bn = gP
	goto b6
ap:
	m.StepsLeft = c - 1
	gQ = Fn452(m, b)
	a = m.M
	c = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		k = b
		l = B
		n = aq
		o = ar
		s = bo
		p = F
		t = G
		q = 9
		goto a
	}
	dw = gQ
	goto aq
as:
	db = b
	goto aA
e:
	if base.F64_gt(ab, az) == 0 {
		goto b7
	}
	dy = az
b8:
	dz = base.F64_add(dy, float64(1524))
	dA = float64(365.25)
	dB = base.F64_floor(base.F64_div(base.F64_add(dz, float64(-122.1)), dA))
	dC = base.F64_sub(dz, base.F64_floor(base.F64_mul(dB, dA)))
	bp = base.F64_floor(base.F64_div(dC, float64(30.6001)))
	c9 = base.F64_le(bp, float64(13))
	if c9 != 0 {
		goto b9
	}
	dD = float64(-4715)
ca:
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_trunc_sat_f64_s(base.F64_add(dB, dD))
	if c9 != 0 {
		goto cb
	}
	dE = float64(-13)
cc:
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.I32_trunc_sat_f64_s(base.F64_add(bp, dE))
	*(*int32)(unsafe.Add(a, uint32(cX))) = base.I32_trunc_sat_f64_s(base.F64_sub(dC, base.F64_floor(base.F64_mul(bp, float64(30.6001)))))
	goto ax
at:
	cZ = 6884476 - cY
	c0 = 146097
	c1 = base.I32_div_u_s(cZ, c0)
	c4 = c1*c0 - cZ + 146096
	c5 = c1 ^ -1
	goto au
av:
	c8 = c7 - 12
	goto aw
b7:
	dx = base.F64_floor(base.F64_div(base.F64_add(az, float64(-1.86721625e+06)), float64(36524.25)))
	dy = base.F64_sub(base.F64_add(dx, base.F64_convert_i32_s(B+1)), base.F64_floor(base.F64_mul(dx, float64(0.25))))
	goto b8
b9:
	dD = float64(-4716)
	goto ca
cb:
	dE = float64(-1)
	goto cc
ay:
	da = 6
	goto az
aB:
	m.G0 = d + 16
	m.StepsLeft = c
	return as
aC:
	m.StepsLeft = c - 1
	Fn5000(m, Y, 16872165)
	a = m.M
	c = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = Y
		l = at
		n = au
		o = av
		s = aA
		p = aw
		t = aB
		q = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn426(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, de, df, dg, dh, di, x, dj, dk, dl, dm, dn, do, dp, dq, e int32
	var W, bm, bn, X, Y, h, t, dr, ds, dt, du, dv, dw, dx, i, dy int32
	var dz, aN, O, d, dA, dB, bo, bp, aO, an, v, dC, Z, bq, aP, aQ int32
	var aR, dD, br, dE, dF, bs, E, dG, bt, bu, dH, bv, y, aS, dI, dJ int32
	var bw, dK, aT, dL, F, dM, dN, dO, dP, u, dQ, dR, bx, by, aU, ao int32
	var ap, dS, aa, bz, aV, aW, aX, dT, dU, dV, bA, bB, dW, bC, bD, dX int32
	var bE, bF, bG, aq, c, ar, bH, J, dY, dZ, d0, ab, w, d1, bI, d2 int32
	var d3, d4, aY, d5, z, d6, d7, d8, G, d9, bJ, as, P, ea, bK, eb int32
	var K, ec, ed, ee, bL, bM, bN, bO, aZ, bP, bQ, bR, bS, bT, bU, bV int32
	var a0, ef, eg, bW, bX, bY, eh, bZ, ei, ej, ek, el, b0, b1, b2, a1 int32
	var em, at, en, eo, ep, eq, er, au, es, et, eu, f, b3, b4, ev, ew int32
	var ex, ey, ez, eA, eB, b5, eC, eD, b6, b7, av, b8, A, eE, eF, eG int32
	var a2, b9, ca, ac, cb, cc, a3, cd, ce, eH, cf, cg, a4, eI, ch, eJ int32
	var eK, ci, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aw, eX int32
	var eY, eZ, e0, a5, a6, a7, e1, cj, e2, Q, ax, R, e3, e4, L, e5 int32
	var e6, e7, ck, cl, cm, cn, a8, co, cp, cq, cr, cs, ct, cu, a9, e8 int32
	var e9, cv, cw, cx, fa, cy, fb, fc, cz, fd, cA, ba, fe, ay, ff, fg int32
	var fh, fi, fj, az, fk, fl, fm, g, cB, cC, fn, fo, fp, fq, fr, fs int32
	var ft, cD, fu, fv, cE, cF, aA, cG, B, fw, fx, fy, bb, cH, cI, ad int32
	var cJ, cK, bc, cL, cM, fz, cN, cO, bd, fA, cP, fB, fC, cQ, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, aB, fP, fQ, fR, fS, fT int32
	var fU, cR, ae, aC, fV, cS, cT, be, fW, fX, fY, bf, fZ, S, af, ag int32
	var ah, ai, aj, ak, f0, f1, f2, al, aD, aE, aF, aG, aH, aI, f3, f4 int32
	var f5, j, k, l, n, o, p, q, r, f6, f7, f8, f9, ga, gb, C int32
	var gc, gd, ge int32
	var gf, H, gg, I, N, gh, T, aJ, cU, cV, cW, cX, cY, cZ, bg, c0 float64
	var c1, bh, gi, bi, gj, c2, U, gk, V, aK, c3, c4, c5, c6, c7, c8 float64
	var bj, c9, da, bk, gl, bl, gm, db, aL, am, aM, s float64
	var dc, dd int64
	D = 0
	de = m.G1
	if de == 2 {
		goto l
	}
	e = l0
	W = D
	bm = D
	bn = D
	X = D
	H = float64(0)
	Y = D
	h = D
	t = D
m:
	dr = m.G1
	if dr == 2 {
		goto n
	}
	i = D
o:
	dy = m.G1
	if dy == 0 {
		goto p
	}
	O = bm
	d = bn
q:
	dA = m.G1
	if dA == 0 {
		goto r
	}
	aO = W
	an = O
	v = X
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	aQ = aO
	aR = Y
u:
	dD = m.G1
	br = 0
	if base.B2i32(dD == br)|base.B2i32(i == br) != 0 {
		goto v
	}
w:
	dF = m.G1
	if dF == 0 {
		goto x
	}
	bs = aQ
	E = aR
y:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	y = bs
	aS = an
A:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	aT = aS
C:
	dL = m.G1
	if dL != 0 {
		goto D
	}
	F = base.B2i32(aT == 0)
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	I = H
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	u = e
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aU = y
	ao = F
	ap = v
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	aW = aU
	aX = E
M:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	bA = aW
	bB = aX
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bF = bA
	bG = ao
S:
	aq = u
	c = bF
	ar = bG
	bH = ap
	N = I
	J = bB
T:
	dY = m.G1
	if dY == 0 {
		goto U
	}
	ab = bH
	w = t
V:
	d1 = m.G1
	if ab != 0 {
		goto W
	}
	bI = 1
X:
	if bI != 0 {
		goto Y
	}
	z = ab
Z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
	G = h
ab:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	as = aq
	P = ar
ad:
	ea = m.G1
	if ea == 0 {
		goto ae
	}
	K = as
af:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	T = N
ah:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	a1 = K
	bh = T
aj:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
al:
	a5 = a1
	a6 = P
	U = bh
	a7 = J
d:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	Q = a5
	ax = a6
	R = a7
an:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
	L = ax
ap:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	V = U
ar:
	e7 = m.G1
	if e7 == 0 {
		goto as
	}
	ba = L
	bk = V
at:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
av:
	fT = m.G1
	if fT == 0 {
		goto aw
	}
	cR = ba
ax:
	ae = cR
	aL = bk
	aC = R
e:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	be = Q
az:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 10) != 0 {
		goto aA
	}
	bf = c
aB:
	fZ = m.G1
	if fZ == 0 {
		goto aC
	}
	S = be
	af = bf
	ag = ae
	ah = z
	am = aL
	ai = aC
	aj = G
	ak = w
b:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 11) != 0 {
		goto aD
	}
aE:
	f2 = m.G1
	if f2 == 0 {
		goto aF
	}
	al = S
	aD = af
	aE = ag
	aF = ah
	aM = am
	aG = ai
	aH = aj
	aI = ak
c:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 12) != 0 {
		goto aG
	}
aH:
	f5 = m.G1
	if f5 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 40
	di = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(x)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gf = *(*float64)(unsafe.Add(a, uint32(x)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+32))
	do = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = dj
	W = dq
	bm = dp
	bn = dk
	X = dl
	H = gf
	Y = dm
	h = do
	t = dn
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 40
	m.StepsLeft = b
	return 0
n:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	i = dx
	goto o
p:
	dz = m.G0
	aN = dz - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = e
	O = base.B2i32(e == 0)
	d = aN
	goto q
r:
	if O != 0 {
		S = e
		af = W
		ag = O
		ah = X
		am = H
		ai = Y
		aj = h
		ak = t
		goto b
	}
	if e&3 != 0 {
		S = e
		af = W
		ag = O
		ah = X
		am = H
		ai = Y
		aj = h
		ak = t
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dB&31 != 12 {
		S = e
		af = W
		ag = O
		ah = X
		am = H
		ai = Y
		aj = h
		ak = t
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = bo & -2
	aO = bp
	an = bp
	v = bo
	goto s
t:
	Z = aO
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = base.B2i32(Z == 17210948)
	if Z == 17210948 {
		bs = Z
		E = bq
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if aP != 0 {
		Z = aP
		goto aJ
	}
	aQ = aP
	aR = bq
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, an, 17210948)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		j = e
		k = aQ
		l = an
		n = v
		s = H
		o = aR
		p = h
		q = t
		r = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bt = e + 20
	bu = v & 1
	if bu != 0 {
		goto aK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = dH
aL:
	y = bv
	aS = bu
	goto A
aK:
	bv = bt
	goto aL
B:
	m.StepsLeft = b - 1
	dJ = Fn454(m, y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dK = m.G1
	if dK == bw {
		j = e
		k = y
		l = aS
		n = v
		s = H
		o = E
		p = h
		q = t
		r = bw
		goto a
	}
	aT = dJ
	goto C
D:
	F = aT
	goto E
F:
	if F != 0 {
		aq = e
		c = y
		ar = F
		bH = v
		N = H
		J = E
		goto T
	}
	gg = *(*float64)(unsafe.Add(a, _consts[4]))
	I = gg
	goto G
H:
	m.StepsLeft = b - 1
	dO = Fn456(m, e, I)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = e
		k = y
		l = F
		n = v
		s = I
		o = E
		p = h
		q = t
		r = 2
		goto a
	}
	u = dO
	goto I
J:
	if u == 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aM = I
		aG = E
		aH = h
		aI = t
		goto c
	}
	if u&3 != 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aM = I
		aG = E
		aH = h
		aI = t
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if dR&31 != 12 {
		al = u
		aD = y
		aE = F
		aF = v
		aM = I
		aG = E
		aH = h
		aI = t
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = bx & -2
	aU = by
	ao = by
	ap = bx
	goto K
L:
	aa = aU
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(aa == 17210948)
	if aa == 17210948 {
		bA = aa
		bB = bz
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aV != 0 {
		aa = aV
		goto aM
	}
	aW = aV
	aX = bz
	goto M
N:
	m.StepsLeft = b - 1
	Fn4999(m, ao, 17210948)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = u
		k = aW
		l = ao
		n = ap
		s = I
		o = aX
		p = h
		q = t
		r = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = u + 20
	bD = ap & 1
	if bD == 0 {
		goto aN
	}
	bE = bC
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	bF = bE
	bG = bD
	goto S
aN:
	dX = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = dX
	goto aO
U:
	dZ = *(*int32)(unsafe.Add(a, _consts[5]))
	d0 = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = d0
	w = dZ
	goto V
W:
	bI = d1
	goto X
Y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 4) != 0 {
		goto aP
	}
	aY = ab
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
aS:
	z = aY
	goto Z
aP:
	m.StepsLeft = b - 1
	d3 = Fn9860(m, 16852983, 5)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aq
		k = c
		l = ar
		n = ab
		s = N
		o = J
		p = h
		q = w
		r = 4
		goto a
	}
	aY = d3
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[6])) = aY
	goto aS
aa:
	m.StepsLeft = b - 1
	d7 = Fn447(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = aq
		k = c
		l = ar
		n = z
		s = N
		o = J
		p = h
		q = w
		r = 5
		goto a
	}
	G = d7
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bJ
	P = bJ & 128
	goto ad
ae:
	if P != 0 {
		a1 = as
		bh = N
		goto aj
	}
	bK = as & 4
	if bK != 0 {
		a5 = bK
		a6 = P
		U = N
		a7 = J
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = eb
	goto af
ag:
	m.StepsLeft = b - 1
	gh = Fn449(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = K
		k = c
		l = P
		n = z
		s = N
		o = J
		p = G
		q = w
		r = 6
		goto a
	}
	T = gh
	goto ah
ai:
	bL = d + 28
	bM = d + 24
	bN = d + 20
	aJ = base.F64_convert_i32_s(K)
	if uint32(K-538000001) < 3392967295 {
		goto f
	}
	if base.B2i32(base.F64_le(T, aJ) == 0)&base.F64_ne(T, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	bO = K << 2
	aZ = bO - 6884477
	if aZ < 0 {
		goto aT
	}
	bS = 146097
	bT = base.I32_div_u_s(aZ, bS)
	bU = aZ - bT*bS
	bV = bT
aU:
	dc = base.I64_extend_i32_u(bU|3) * 2939745
	a0 = base.I32_wrap_i64(dc)
	ef = base.B2i32(3598247879 < uint32(a0))
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_wrap_i64(int64(uint64(dc)>>32)) + bV*100 + ef
	eg = base.I32_div_u_s(a0, int32(11758980))
	bW = eg*2141 + 197913
	bX = int32(uint32(bW) >> 16)
	if 3598247879 < uint32(a0) {
		goto aV
	}
	bY = bX
aW:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bY
	eh = base.I32_div_u_s(bW&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eh + 1
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+24))
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = el | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = ek << 22
	b2 = b1 | ej<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b2
	a5 = b2
	a6 = b1
	U = T
	a7 = b0
	goto d
f:
	if base.F64_gt(T, aJ) == 0 {
		goto aY
	}
	cV = aJ
aZ:
	cW = base.F64_add(cV, float64(1524))
	cX = float64(365.25)
	cY = base.F64_floor(base.F64_div(base.F64_add(cW, float64(-122.1)), cX))
	cZ = base.F64_sub(cW, base.F64_floor(base.F64_mul(cY, cX)))
	bg = base.F64_floor(base.F64_div(cZ, float64(30.6001)))
	bZ = base.F64_le(bg, float64(13))
	if bZ != 0 {
		goto a0
	}
	c0 = float64(-4715)
a1:
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_trunc_sat_f64_s(base.F64_add(cY, c0))
	if bZ != 0 {
		goto a2
	}
	c1 = float64(-13)
a3:
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.I32_trunc_sat_f64_s(base.F64_add(bg, c1))
	*(*int32)(unsafe.Add(a, uint32(bN))) = base.I32_trunc_sat_f64_s(base.F64_sub(cZ, base.F64_floor(base.F64_mul(bg, float64(30.6001)))))
	goto aX
aT:
	bP = 6884476 - bO
	bQ = 146097
	bR = base.I32_div_u_s(bP, bQ)
	bU = bR*bQ - bP + 146096
	bV = bR ^ -1
	goto aU
aV:
	bY = bX - 12
	goto aW
aY:
	cU = base.F64_floor(base.F64_div(base.F64_add(aJ, float64(-1.86721625e+06)), float64(36524.25)))
	cV = base.F64_sub(base.F64_add(cU, base.F64_convert_i32_s(K+1)), base.F64_floor(base.F64_mul(cU, float64(0.25))))
	goto aZ
a0:
	c0 = float64(-4716)
	goto a1
a2:
	c1 = float64(-1)
	goto a3
ak:
	at = 0
	en = m.G1
	if en == 2 {
		goto a4
	}
	f = c
	b3 = at
	b4 = at
	bi = float64(0)
a5:
	ev = m.G1
	if ev == 2 {
		goto a6
	}
	b5 = at
a7:
	eC = m.G1
	if eC == 0 {
		goto a8
	}
	av = b3
	b8 = at
	A = b4
a9:
	eE = m.G1
	if eE == 0 {
		goto ba
	}
	a4 = av
bb:
	eI = m.G1
	ch = 0
	if base.B2i32(eI == ch)|base.B2i32(b5 == ch) != 0 {
		goto bc
	}
	c2 = bi
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
g:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
h:
	e0 = m.G1
	if e0 == 1 {
		j = a1
		k = c
		l = P
		n = z
		s = bh
		o = J
		p = G
		q = w
		r = 7
		goto a
	}
	goto al
a4:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(au)))
	et = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(au)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f = es
	b3 = eu
	b4 = et
	bi = gi
	goto a5
bg:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = f
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(aw)+12)) = bi
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	goto h
a6:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b5 = eB
	goto a7
a8:
	eD = m.G0
	b6 = eD - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	av = b7
	b8 = b7 & 4
	A = b6
	goto a9
ba:
	if b8 != 0 {
		goto g
	}
	if av&2 != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av | 2
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b9 = 63
	ca = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ac = a2&b9 - ca + int32(uint32(a2)>>12)&31*3600 + int32(uint32(a2)>>6)&b9*60
	cb = 86400
	if 86399 < uint32(ac) {
		goto bi
	}
	cc = ac
bj:
	if ac < 0 {
		goto bk
	}
	a3 = cc
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a3
	cd = a3
	ce = ca
bm:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = cd + ce
	if cf < 0 {
		goto bn
	}
	cg = base.B2i32(86399 < uint32(cf))
bo:
	a4 = eH + cg
	goto bb
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cd = eG
	ce = eF
	goto bm
bi:
	cc = ac - cb
	goto bj
bk:
	a3 = ac + cb
	goto bl
bn:
	cg = -1
	goto bo
bc:
	m.StepsLeft = b - 1
	gj = Fn452(m, f)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bg
	}
	c2 = gj
	goto bd
be:
	ci = 4
	m.StepsLeft = b - 1
	Fn450(m, a4, c2, A+12, A+8, A+ci)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eM | ci
	eN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eN&131071 | eO<<22 | eP<<17
	goto g
bf:
	m.G0 = A + 16
	goto h
am:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = e2
	ax = cj & 128
	R = cj
	goto an
ao:
	if ax != 0 {
		ba = ax
		bk = U
		goto at
	}
	if R&4 != 0 {
		ae = Q
		aL = U
		aC = R
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = e4
	goto ap
aq:
	m.StepsLeft = b - 1
	gk = Fn449(m, c)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		j = Q
		k = c
		l = L
		n = z
		s = U
		o = R
		p = G
		q = w
		r = 8
		goto a
	}
	V = gk
	goto ar
as:
	ck = d + 28
	cl = d + 24
	cm = d + 20
	aK = base.F64_convert_i32_s(L)
	if uint32(L-538000001) < 3392967295 {
		goto i
	}
	if base.B2i32(base.F64_le(V, aK) == 0)&base.F64_ne(V, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	cn = L << 2
	a8 = cn - 6884477
	if a8 < 0 {
		goto bp
	}
	cr = 146097
	cs = base.I32_div_u_s(a8, cr)
	ct = a8 - cs*cr
	cu = cs
bq:
	dd = base.I64_extend_i32_u(ct|3) * 2939745
	a9 = base.I32_wrap_i64(dd)
	e8 = base.B2i32(3598247879 < uint32(a9))
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_wrap_i64(int64(uint64(dd)>>32)) + cu*100 + e8
	e9 = base.I32_div_u_s(a9, int32(11758980))
	cv = e9*2141 + 197913
	cw = int32(uint32(cv) >> 16)
	if 3598247879 < uint32(a9) {
		goto br
	}
	cx = cw
bs:
	*(*int32)(unsafe.Add(a, uint32(cl))) = cx
	fa = base.I32_div_u_s(cv&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fa + 1
bt:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fd | 4
	cA = fc<<17 | cz<<22
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cA
	ae = cA
	aL = V
	aC = cz
	goto e
i:
	if base.F64_gt(V, aK) == 0 {
		goto bu
	}
	c4 = aK
bv:
	c5 = base.F64_add(c4, float64(1524))
	c6 = float64(365.25)
	c7 = base.F64_floor(base.F64_div(base.F64_add(c5, float64(-122.1)), c6))
	c8 = base.F64_sub(c5, base.F64_floor(base.F64_mul(c7, c6)))
	bj = base.F64_floor(base.F64_div(c8, float64(30.6001)))
	cy = base.F64_le(bj, float64(13))
	if cy != 0 {
		goto bw
	}
	c9 = float64(-4715)
bx:
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_trunc_sat_f64_s(base.F64_add(c7, c9))
	if cy != 0 {
		goto by
	}
	da = float64(-13)
bz:
	*(*int32)(unsafe.Add(a, uint32(cl))) = base.I32_trunc_sat_f64_s(base.F64_add(bj, da))
	*(*int32)(unsafe.Add(a, uint32(cm))) = base.I32_trunc_sat_f64_s(base.F64_sub(c8, base.F64_floor(base.F64_mul(bj, float64(30.6001)))))
	goto bt
bp:
	co = 6884476 - cn
	cp = 146097
	cq = base.I32_div_u_s(co, cp)
	ct = cq*cp - co + 146096
	cu = cq ^ -1
	goto bq
br:
	cx = cw - 12
	goto bs
bu:
	c3 = base.F64_floor(base.F64_div(base.F64_add(aK, float64(-1.86721625e+06)), float64(36524.25)))
	c4 = base.F64_sub(base.F64_add(c3, base.F64_convert_i32_s(L+1)), base.F64_floor(base.F64_mul(c3, float64(0.25))))
	goto bv
bw:
	c9 = float64(-4716)
	goto bx
by:
	da = float64(-1)
	goto bz
au:
	ay = 0
	ff = m.G1
	if ff == 2 {
		goto bA
	}
	g = c
	cB = ay
	cC = ay
	bl = float64(0)
bB:
	fn = m.G1
	if fn == 2 {
		goto bC
	}
	cD = ay
bD:
	fu = m.G1
	if fu == 0 {
		goto bE
	}
	aA = cB
	cG = ay
	B = cC
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	bd = aA
bH:
	fA = m.G1
	cP = 0
	if base.B2i32(fA == cP)|base.B2i32(cD == cP) != 0 {
		goto bI
	}
	db = bl
bJ:
	fC = m.G1
	if fC == 0 {
		goto bK
	}
j:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
k:
	fS = m.G1
	if fS == 1 {
		j = Q
		k = c
		l = ba
		n = z
		s = bk
		o = R
		p = G
		q = w
		r = 9
		goto a
	}
	goto av
bA:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(az)))
	fl = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gl = *(*float64)(unsafe.Add(a, uint32(az)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+4))
	g = fk
	cB = fm
	cC = fl
	bl = gl
	goto bB
bM:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(aB)+12)) = bl
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto k
bC:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cD = ft
	goto bD
bE:
	fv = m.G0
	cE = fv - 16
	m.G0 = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = cF
	cG = cF & 4
	B = cE
	goto bF
bG:
	if cG != 0 {
		goto j
	}
	if aA&2 != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA | 2
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cH = 63
	cI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ad = bb&cH - cI + int32(uint32(bb)>>12)&31*3600 + int32(uint32(bb)>>6)&cH*60
	cJ = 86400
	if 86399 < uint32(ad) {
		goto bO
	}
	cK = ad
bP:
	if ad < 0 {
		goto bQ
	}
	bc = cK
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bc
	cL = bc
	cM = cI
bS:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = cL + cM
	if cN < 0 {
		goto bT
	}
	cO = base.B2i32(86399 < uint32(cN))
bU:
	bd = fz + cO
	goto bH
bN:
	fx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cL = fy
	cM = fx
	goto bS
bO:
	cK = ad - cJ
	goto bP
bQ:
	bc = ad + cJ
	goto bR
bT:
	cO = -1
	goto bU
bI:
	m.StepsLeft = b - 1
	gm = Fn452(m, g)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bM
	}
	db = gm
	goto bJ
bK:
	cQ = 4
	m.StepsLeft = b - 1
	Fn450(m, bd, db, B+12, B+8, B+cQ)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fE | cQ
	fF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fF&131071 | fG<<22 | fH<<17
	goto j
bL:
	m.G0 = B + 16
	goto k
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = fU
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(ae)>>16)&62 | cS
	cT = int32(uint32(Q)>>21)&30 | cS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	be = cT
	goto az
aA:
	m.StepsLeft = b - 1
	fX = Fn10737(m, w, z, 3, d)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = be
		k = c
		l = ae
		n = z
		s = aL
		o = aC
		p = G
		q = w
		r = 10
		goto a
	}
	bf = fX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	m.G0 = d + 32
	m.StepsLeft = b
	return bf
aD:
	m.StepsLeft = b - 1
	Fn5000(m, S, 16872165)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = S
		k = af
		l = ag
		n = ah
		s = am
		o = ai
		p = aj
		q = ak
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn5000(m, al, 16872165)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = al
		k = aD
		l = aE
		n = aF
		s = aM
		o = aG
		p = aH
		q = aI
		r = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, aT, aU, aV, aW, b int32
	var k, f, z, ac, P, Q, E, aX, aY, aZ, a0, a1, a2, a3, l, a4 int32
	var a5, F, a6, ad, a7, a8, e, a9, ae, ba, af, bb, bc, G, R, bd int32
	var be, ag, bf, g, bg, ah, ai, bh, aj, ak, bi, bj, H, S, bk, bl int32
	var bm, h, bn, al, bo, bp, am, T, bq, br, bs, x, bt, bu, I, bv int32
	var an, bw, bx, i, by, ao, bz, bA, bB, J, bC, bD, bE, c, bF, ap int32
	var aq, bG, bH, bI, bJ, D, bK, ar, bL, bM, bN, U, bO, V, bP, bQ int32
	var K, bR, bS, bT, j, bU, as, bV, bW, at, au, av, L, bX, bY, aw int32
	var W, bZ, b0, b1, X, b2, b3, b4, N, b5, o, p, q, r, s, t int32
	var b6, b7, b8, b9, ca, cb, u, cc, cd, ce int32
	var ax, cf, cg, Y, y, ay, ch, az, Z, aA, ci, aB, aa, aC, cj, aD int64
	var O, aE, ck, aF, ab, aG, cl, cm, aH, aI, A, B, aJ, cn, co, cp int64
	var v, w int64
	C = 0
	ax = 0
	aK = m.G1
	if aK == 2 {
		goto b
	}
	b = l0
	k = l1
	f = l2
	z = l3
	ac = C
	P = C
	Q = C
	E = C
	Y = ax
	y = ax
c:
	aX = m.G1
	if aX == 2 {
		goto d
	}
	l = C
e:
	a4 = m.G1
	if a4 == 0 {
		goto f
	}
	F = ac
g:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(l == ad) != 0 {
		goto h
	}
	e = Q
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	G = F
	R = P
	Z = Y
k:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	g = G
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	H = R
	S = E
	aa = Z
o:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	h = H
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	T = S
	O = aa
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	x = T
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	I = g
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 4) != 0 {
		goto x
	}
	i = h
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	J = I
	ab = O
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(l == 5) != 0 {
		goto B
	}
	c = J
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	D = i
	A = ab
	B = y
E:
	bK = m.G1
	if D != 0 {
		goto F
	}
	ar = 1
G:
	if ar != 0 {
		goto H
	}
	V = D
I:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	K = k
K:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 7) != 0 {
		goto L
	}
	j = V
M:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	au = K
O:
	av = au
	L = j
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
	W = av
R:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 8) != 0 {
		goto S
	}
	X = W
T:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 9) != 0 {
		goto U
	}
	N = b
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 48
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cf = *(*int64)(unsafe.Add(a, uint32(n)+32))
	cg = *(*int64)(unsafe.Add(a, uint32(n)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = aP
	k = aW
	f = aQ
	z = aR
	ac = aS
	P = aT
	Q = aU
	E = aV
	Y = cf
	y = cg
	goto c
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = t
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = w
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 48
	m.StepsLeft = d
	return 0
d:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	l = a3
	goto e
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	F = a5
	goto g
h:
	m.StepsLeft = d - 1
	a7 = Fn7281(m, F, 48, 28, 4)
	a = m.M
	d = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		o = k
		p = F
		q = P
		r = Q
		s = E
		v = Y
		w = y
		t = 0
		goto a
	}
	e = a7
	goto i
j:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ay
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ay
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12288
	ch = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ch
	az = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 42
	ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae + 1
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	af = ba << 15
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | bb&32767
	bc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	G = bc
	R = af
	Z = az
	goto k
l:
	m.StepsLeft = d - 1
	be = Fn7281(m, G, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	ag = 1
	bf = m.G1
	if bf == ag {
		o = k
		p = G
		q = R
		r = e
		s = E
		v = Z
		w = y
		t = ag
		goto a
	}
	g = be
	goto m
n:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aA
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aA
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ci
	aB = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aB
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah + ai
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	ak = bh << 15
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak | bi&32767
	bj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H = bj
	S = ak
	aa = aB
	goto o
p:
	m.StepsLeft = d - 1
	bl = Fn7281(m, H, 48, 28, 4)
	a = m.M
	d = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = k
		p = g
		q = H
		r = e
		s = S
		v = aa
		w = y
		t = 2
		goto a
	}
	h = bl
	goto q
r:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = aC
	*(*int64)(unsafe.Add(a, uint32(h+12))) = aC
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 12288
	cj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = cj
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 134
	al = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al + 1
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	am = bo&32767 | bp<<15
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	T = am
	O = aD
	goto s
t:
	m.StepsLeft = d - 1
	br = Fn1113(m, b, g, h)
	a = m.M
	d = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		o = k
		p = g
		q = h
		r = e
		s = T
		v = O
		w = y
		t = 3
		goto a
	}
	x = br
	goto u
v:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	I = bu
	goto w
x:
	an = 4
	m.StepsLeft = d - 1
	bw = Fn7281(m, I, 48, 28, an)
	a = m.M
	d = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = k
		p = I
		q = h
		r = e
		s = x
		v = O
		w = y
		t = an
		goto a
	}
	i = bw
	goto y
z:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aE
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 12288
	ck = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = ck
	aF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 38
	ao = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao + 1
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bz&32767 | bA<<15
	bB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	J = bB
	ab = aF
	goto A
B:
	m.StepsLeft = d - 1
	bD = Fn7281(m, J, 79, 52, 4)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = k
		p = J
		q = i
		r = e
		s = x
		v = ab
		w = y
		t = 5
		goto a
	}
	c = bD
	goto C
D:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aG
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 20224
	cl = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cm
	ap = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bH&32767 | bG<<15
	aI = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aI
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bJ = bI & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bJ)
	D = base.B2i32(k == aq)
	A = aH
	B = aI
	goto E
F:
	ar = bK
	goto G
H:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
	U = D
Y:
	bO = m.G1
	if bO == 0 {
		av = k
		L = U
		goto P
	}
	V = U
	goto I
X:
	m.StepsLeft = d - 1
	bM = Fn1227(m, b, k, e, z)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = k
		p = c
		q = D
		r = e
		s = x
		v = A
		w = B
		t = 6
		goto a
	}
	U = bM
	goto Y
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	K = bQ
	goto K
L:
	m.StepsLeft = d - 1
	bS = Fn7281(m, K, 78, 44, 4)
	a = m.M
	d = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = K
		p = c
		q = V
		r = e
		s = x
		v = A
		w = B
		t = 7
		goto a
	}
	j = bS
	goto M
N:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aJ
	*(*int64)(unsafe.Add(a, uint32(j+12))) = aJ
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 19968
	cn = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = co
	as = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as + 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = as
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	at = bV&32767 | bW<<15
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = B
	au = at
	goto O
Q:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aw = bY | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aw)
	W = aw
	goto R
S:
	m.StepsLeft = d - 1
	b0 = Fn1129(m, b, x, f)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		o = W
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 8
		goto a
	}
	X = b0
	goto T
U:
	m.StepsLeft = d - 1
	b3 = Fn1130(m, b, L, X, z)
	a = m.M
	d = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = X
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 9
		goto a
	}
	N = b3
	goto V
W:
	if N != 0 {
		goto Z
	}
aa:
	m.StepsLeft = d
	return c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	cp = *(*int64)(unsafe.Add(a, uint32(N)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cp
	goto aa
}
func Fn1465(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, da, db, dc, dd, de, E, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var h, bX, aB, aC, aD, bY, aE, aF, aG, do, dp, dq, dr, ds, dt, du int32
	var o, dv, dw, bZ, aH, C, dx, bp, b0, bq, N, b1, T, O, l, I int32
	var dy, aI, U, aJ, dz, b2, br, dA, b3, dB, dC, aK, dD, dE, dF, dG int32
	var dH, aL, dI, dJ, dK, dL, J, V, al, b4, dM, dN, dO, dP, dQ, dR int32
	var dS, bs, dT, W, dU, dV, b5, b6, b7, aM, aN, dW, bt, b8, dX, b9 int32
	var dY, dZ, d0, ca, d1, cb, aO, aP, d2, d3, bu, d4, cc, d5, d6, cd int32
	var ce, cf, cg, d7, d8, d9, ea, eb, ec, aQ, ed, ee, ef, ch, ci, eg int32
	var am, eh, cj, aR, k, p, ei, ck, ej, ek, aS, aT, el, cl, r, F int32
	var n, g, em, en, cm, cn, bv, co, cp, aU, aV, aW, eo, ep, eq, bw int32
	var er, P, Q, X, Y, es, an, et, cq, bx, cr, cs, aX, aY, ao, aZ int32
	var eu, by, ct, cu, a0, a1, a2, ev, ew, ex, bz, ey, G, R, K, S int32
	var ez, eA, cv, cw, a3, ap, eB, a4, bA, a5, a6, a7, eC, eD, eE, bB int32
	var eF, aq, ar, as, a8, eG, bC, eH, eI, eJ, cx, i, j, c, e, d int32
	var f, eK, bD, bE, at, au, eL, cy, eM, eN, eO, a9, eP, eQ, eR, eS int32
	var eT, ba, eU, eV, eW, eX, L, Z, av, cz, eY, eZ, e0, e1, e2, e3 int32
	var e4, bF, e5, aa, e6, e7, cA, cB, cC, bb, bc, e8, bG, cD, e9, cE int32
	var fa, fb, fc, cF, fd, cG, bd, be, fe, ff, bH, fg, cH, fh, fi, cI int32
	var cJ, cK, cL, fj, fk, fl, fm, fn, fo, bf, fp, fq, fr, cM, fs, q int32
	var ft, cN, cO, cP, fu, cQ, cR, fv, fw, bg, fx, aw, fy, fz, fA, bh int32
	var bi, fB, fC, fD, cS, fE, fF, bj, fG, cT, fH, fI, fJ, fK, fL, bI int32
	var fM, fN, fO, B, ax, ay, fP, fQ, fR, fS, fT, fU, fV, ab, fW, bJ int32
	var fX, fY, cU, cV, cW, bK, fZ, cX, f0, f1, f2, cY, f3, ac, f4, f5 int32
	var bk, f6, f7, cZ, c0, f8, ad, f9, ga, gb, c1, gc, gd, bl, ge, gf int32
	var gg, bm, gh, gi, bL, gj, gk, gl, az, aA, gm, gn, gp, gq, gr, gs int32
	var bM, gt, gu, gv, gw, bn, bN, bO, gx, ae, af, ag, ah, ai, aj, ak int32
	var gy, gz, gA, bP, bQ, bR, bS, bT, bU, bV, gB, gC, bo, gD, gE, gF int32
	var c2, c3, c4, c5, c6, c7, c8, c9, gG, gH, bW, gI, gJ, gK, s, t int32
	var u, v, w, x, y, z, A, gL, gM, gN, gO, gP, gQ, H, gR, gS int32
	var gT int32
	var gU int64
	D = 0
	da = m.G1
	if da == 2 {
		goto r
	}
	h = l0
	bX = D
	aB = D
	aC = D
	aD = D
	bY = D
	aE = D
	aF = D
	aG = D
s:
	do = m.G1
	if do == 2 {
		goto t
	}
	o = D
u:
	dv = m.G1
	if dv == 0 {
		goto v
	}
	aH = bX
	C = bY
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	b0 = aH
y:
	bq = b0
	N = aB
	b1 = aC
	T = aD
	O = aE
	l = aF
	I = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto A
	}
	U = bq
	aJ = b1
B:
	dz = m.G1
	if U != 0 {
		goto C
	}
	b2 = 1
D:
	br = 0
	dA = m.G1
	if base.B2i32(dA == br)|base.B2i32(o == br) != 0 {
		goto E
	}
	b3 = br
F:
	if b3 != 0 {
		goto G
	}
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	am = aJ
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	aR = U
	k = am
	p = T
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
	r = aR
	F = N
	n = O
	g = I
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	aU = r
	aV = F
	aW = l
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 2) != 0 {
		goto Q
	}
	bw = p
R:
	er = m.G1
	if er == 0 {
		i = aU
		j = aV
		c = bw
		e = n
		d = aW
		f = g
		goto a
	}
	P = aU
	Q = aV
	X = bw
	Y = aW
S:
	es = m.G1
	if es == 0 {
		goto T
	}
	aX = P
	aY = Q
	ao = X
	aZ = Y
U:
	eu = m.G1
	if eu == 0 {
		goto V
	}
	a0 = aX
	a1 = aY
	a2 = aZ
W:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	bz = ao
Y:
	ey = m.G1
	if ey == 0 {
		i = a0
		j = a1
		c = bz
		e = n
		d = a2
		f = g
		goto a
	}
	G = a0
	R = a1
	K = bz
	S = a2
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	a3 = R
	ap = n
ab:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	a5 = G
	a6 = a3
	a7 = S
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(o == 4) != 0 {
		goto ae
	}
	bB = K
af:
	eF = m.G1
	if eF == 0 {
		i = a5
		j = a6
		c = bB
		e = ap
		d = a7
		f = g
		goto a
	}
	aq = a5
	ar = a6
	as = bB
	a8 = a7
e:
	eG = m.G1
	if eG != 0 {
		goto ag
	}
	bC = 2
ah:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(o == 5) != 0 {
		goto ai
	}
	cx = as
aj:
	i = aq
	j = ar
	c = cx
	e = ap
	d = bC
	f = g
a:
	eK = m.G1
	if eK == 0 {
		goto ak
	}
	at = i
	au = j
al:
	eL = m.G1
	if at != 0 {
		goto am
	}
	cy = 1
an:
	if cy != 0 {
		goto ao
	}
ap:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(o == 7) != 0 {
		goto aq
	}
	q = at
ar:
	ft = m.G1
	if ft == 0 {
		goto as
	}
	cP = au
at:
	fu = m.G1
	if fu == 0 {
		goto au
	}
	bh = cP
	bi = e
av:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 8) != 0 {
		goto aw
	}
	cS = k
ax:
	fE = m.G1
	if fE == 0 {
		goto ay
	}
	bj = cS
az:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(o == 9) != 0 {
		goto aA
	}
aB:
	bn = bh
	bN = bj
	bO = bi
j:
	gx = m.G1
	if gx == 0 {
		goto aC
	}
	ae = q
	af = bn
	ag = bN
	ah = c
	ai = bO
	aj = d
	ak = f
d:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(o == 10) != 0 {
		goto aD
	}
aE:
	gA = m.G1
	if gA == 0 {
		goto aF
	}
	bP = ae
	bQ = af
	bR = ag
	bS = ah
	bT = ai
	bU = aj
	bV = ak
aG:
	gB = m.G1
	if gB == 0 {
		goto aH
	}
	bo = h
aI:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(o == 11) != 0 {
		goto aJ
	}
aK:
	gF = m.G1
	if gF == 0 {
		goto aL
	}
	c2 = bo
	c3 = bP
	c4 = bQ
	c5 = bR
	c6 = bS
	c7 = bT
	c8 = bU
	c9 = bV
aM:
	gG = m.G1
	if gG == 0 {
		goto aN
	}
	bW = c2
aO:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(o == 12) != 0 {
		goto aP
	}
aQ:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 36
	de = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	di = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = df
	bX = dn
	aB = dg
	aC = dh
	aD = dm
	bY = di
	aE = dj
	aF = dk
	aG = dl
	goto s
b:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = A
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = z
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 36
	m.StepsLeft = b
	return 0
t:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	o = du
	goto u
v:
	dw = m.G0
	bZ = dw - 32
	m.G0 = bZ
	aH = base.B2i32(h == 0)
	C = bZ
	goto w
x:
	if aH != 0 {
		ae = aH
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	bp = h & 3
	if bp != 0 {
		ae = bp
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	b0 = bp
	goto y
A:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&2048 != 0 {
		ae = bq
		af = N
		ag = aI
		ah = T
		ai = O
		aj = l
		ak = I
		goto d
	}
	U = base.B2i32(aI&16415 != 16389)
	aJ = aI
	goto B
C:
	b2 = dz
	goto D
E:
	b3 = b2
	goto F
G:
	m.StepsLeft = b - 1
	Fn9432(m, h)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = 0
		goto b
	}
	goto H
I:
	aK = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	J = h
	V = 17353756
	al = aK
	b4 = aK
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	bs = aK
aV:
	dT = m.G1
	if dT != 0 {
		goto aW
	}
	W = base.B2i32(J == 0)
aX:
	dU = m.G1
	if dU == 0 {
		goto aY
	}
	b7 = aK
	aM = al
	aN = W
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
a1:
	dX = m.G1
	b9 = 0
	if base.B2i32(dX == b9)|base.B2i32(bs == b9) != 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	aO = aM
	aP = aN
f:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	bu = V
a8:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(bs == 1) != 0 {
		goto a9
	}
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ci = 1
	eg = m.G1
	if eg == ci {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = ci
		goto b
	}
	am = ch
	goto J
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	J = dI
	V = dJ
	al = dL
	b4 = dK
	goto aT
l:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = cg
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ce
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	ch = 0
	goto k
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bs = dS
	goto aV
aW:
	W = b4
	goto aX
aY:
	if W != 0 {
		aO = al
		aP = W
		goto f
	}
	if J&3 != 0 {
		aO = al
		aP = W
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if dV&31 != 12 {
		aO = al
		aP = W
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	b6 = b5 & -2
	b7 = b6
	aM = b5
	aN = b6
	goto aZ
a0:
	bt = b7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bt {
		goto a5
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	if b8 != 0 {
		bt = b8
		goto bc
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4999(m, aN, V)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		cd = V
		ce = aM
		cf = aN
		cg = 0
		goto l
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ca = J + 20
	if aM&1 != 0 {
		goto bd
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = d1
be:
	ch = cb
	goto k
bd:
	cb = ca
	goto be
a7:
	d3 = *(*int32)(unsafe.Add(a, uint32(V)))
	bu = d3
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5000(m, J, bu)
	a = m.M
	b = m.StepsLeft
	cc = 1
	d5 = m.G1
	if d5 == cc {
		cd = bu
		ce = aO
		cf = aP
		cg = cc
		goto l
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if am == 0 {
		bP = U
		bQ = N
		bR = am
		bS = T
		bT = O
		bU = l
		bV = I
		goto aG
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = base.B2i32(cj == 2)
	k = cj
	p = 0
	goto L
M:
	if aR != 0 {
		i = aR
		j = N
		c = p
		e = O
		d = l
		f = I
		goto a
	}
	ck = k + 16
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ej&32 != 0 {
		goto bf
	}
	aS = ck
bg:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	el = base.B2i32(aT <= 0)
	if aT <= 0 {
		i = aS
		j = aT
		c = p
		e = el
		d = l
		f = I
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	r = aS
	F = aT
	n = cl
	g = cl - 239
	goto N
bf:
	ek = *(*int32)(unsafe.Add(a, uint32(ck)))
	aS = ek
	goto bg
O:
	switch g {
	case 0:
		P = r
		Q = F
		X = p
		Y = l
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	case 15:
		aX = r
		aY = F
		ao = p
		aZ = l
		goto U
	case 16:
		G = r
		R = F
		K = p
		S = l
		goto Z
	default:
	}
	if n != 0 {
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	en = base.B2i32(uint32(F) < 4)
	if uint32(F) < 4 {
		i = r
		j = en
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cm != 0 {
		i = r
		j = cm
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bv = base.B2i32(cn != 254)
	if cn != 254 {
		i = r
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	cp = base.B2i32(co != 255)
	if co != 255 {
		i = cp
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	aU = cp
	aV = bv
	aW = 4
	goto P
Q:
	m.StepsLeft = b - 1
	ep = Fn4485(m, 16936044)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		s = h
		t = aU
		u = aV
		v = k
		w = p
		x = n
		y = aW
		z = g
		A = 2
		goto b
	}
	bw = ep
	goto R
T:
	an = base.B2i32(Q == 1)
	if Q == 1 {
		i = P
		j = Q
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	et = base.B2i32(uint32(Q) < 3)
	if uint32(Q) < 3 {
		i = P
		j = et
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	bx = base.B2i32(cq != 187)
	if cq != 187 {
		i = P
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	cs = base.B2i32(cr != 191)
	if cr != 191 {
		i = cs
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	i = cs
	j = bx
	c = 1
	e = an
	d = 3
	f = g
	goto a
V:
	by = base.B2i32(aY == 1)
	if aY == 1 {
		i = aX
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cu = base.B2i32(ct != 255)
	if ct != 255 {
		i = cu
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	a0 = cu
	a1 = by
	a2 = 2
	goto W
X:
	m.StepsLeft = b - 1
	ew = Fn4485(m, 16936027)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		s = h
		t = a0
		u = a1
		v = k
		w = ao
		x = n
		y = a2
		z = g
		A = 3
		goto b
	}
	bz = ew
	goto Y
aa:
	eA = base.B2i32(R == 1)
	if R == 1 {
		i = G
		j = R
		c = K
		e = eA
		d = S
		f = g
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cw = base.B2i32(cv != 254)
	if cv != 254 {
		i = G
		j = R
		c = K
		e = cw
		d = S
		f = g
		goto a
	}
	a3 = base.B2i32(uint32(R) < 4)
	ap = cw
	goto ab
ac:
	if a3 != 0 {
		aq = G
		ar = a3
		as = K
		a8 = S
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if a4 != 0 {
		aq = G
		ar = a4
		as = K
		a8 = S
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if bA != 0 {
		aq = bA
		ar = a4
		as = K
		a8 = S
		goto e
	}
	a5 = bA
	a6 = a4
	a7 = 4
	goto ad
ae:
	m.StepsLeft = b - 1
	eD = Fn4485(m, 16931548)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		s = h
		t = a5
		u = a6
		v = k
		w = K
		x = ap
		y = a7
		z = g
		A = 4
		goto b
	}
	bB = eD
	goto af
ag:
	bC = a8
	goto ah
ai:
	m.StepsLeft = b - 1
	eI = Fn4485(m, 16931531)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		s = h
		t = aq
		u = ar
		v = k
		w = as
		x = ap
		y = bC
		z = g
		A = 5
		goto b
	}
	cx = eI
	goto aj
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = bD & 2048
	if bE != 0 {
		ae = bD
		af = bE
		ag = k
		ah = c
		ai = e
		aj = d
		ak = f
		goto d
	}
	at = base.B2i32(bD&16415 != 16389)
	au = bE
	goto al
am:
	cy = eL
	goto an
ao:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(o == 6) != 0 {
		goto bh
	}
bi:
	goto ap
bh:
	m.StepsLeft = b - 1
	Fn9432(m, h)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 6
		goto b
	}
	goto bi
aq:
	a9 = 0
	eP = m.G1
	if eP == 2 {
		goto bj
	}
	L = h
	Z = 17353756
	av = a9
	cz = a9
bk:
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	bF = a9
bm:
	e5 = m.G1
	if e5 != 0 {
		goto bn
	}
	aa = base.B2i32(L == 0)
bo:
	e6 = m.G1
	if e6 == 0 {
		goto bp
	}
	cC = a9
	bb = av
	bc = aa
bq:
	e8 = m.G1
	if e8 == 0 {
		goto br
	}
bs:
	e9 = m.G1
	cE = 0
	if base.B2i32(e9 == cE)|base.B2i32(bF == cE) != 0 {
		goto bt
	}
bu:
	fb = m.G1
	if fb == 0 {
		goto bv
	}
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	bd = bb
	be = bc
g:
	fe = m.G1
	if fe == 0 {
		goto by
	}
	bH = Z
bz:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(bF == 1) != 0 {
		goto bA
	}
bB:
	fi = m.G1
	if fi == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G1
	if fs == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 7
		goto b
	}
	q = cM
	goto ar
bj:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 16
	eT = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	eV = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	L = eU
	Z = eV
	av = eX
	cz = eW
	goto bk
n:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cL
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cJ
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	cM = 0
	goto m
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bF = e4
	goto bm
bn:
	aa = cz
	goto bo
bp:
	if aa != 0 {
		bd = av
		be = aa
		goto g
	}
	if L&3 != 0 {
		bd = av
		be = aa
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e7&31 != 12 {
		bd = av
		be = aa
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L+16)))
	cB = cA & -2
	cC = cB
	bb = cA
	bc = cB
	goto bq
br:
	bG = cC
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == bG {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bG+52)))
	if cD != 0 {
		bG = cD
		goto bD
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4999(m, bc, Z)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cI = Z
		cJ = bb
		cK = bc
		cL = 0
		goto n
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	cF = L + 20
	if bb&1 != 0 {
		goto bE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fd
bF:
	cM = cG
	goto m
bE:
	cG = cF
	goto bF
by:
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = ff
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5000(m, L, bH)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fh = m.G1
	if fh == cH {
		cI = bH
		cJ = bd
		cK = be
		cL = cH
		goto n
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if q == 0 {
		c2 = h
		c3 = q
		c4 = au
		c5 = k
		c6 = c
		c7 = e
		c8 = d
		c9 = f
		goto aM
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	cO = base.B2i32(k != cN)
	if k != cN {
		bq = q
		N = cO
		b1 = k
		T = c
		O = e
		l = d
		I = f
		goto z
	}
	cP = cO
	goto at
au:
	if c == 0 {
		goto bG
	}
	cQ = 0
	if c < cQ {
		bg = cQ
		goto o
	}
	cR = c & 16777215
	fv = *(*int32)(unsafe.Add(a, _consts[9]))
	if fv <= cR {
		bg = 0
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cR<<4)+uint32(_consts[10])))
	bg = fw
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fx&2 == 0 {
		bn = bg
		bN = k
		bO = e
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aw
	if aw != 2 {
		goto bH
	}
bI:
	bh = bg
	bi = aw
	goto av
bG:
	bn = 0
	bN = k
	bO = e
	goto j
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aw)))
	fA = int32(uint32(fz)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(fA)
	goto bI
aw:
	m.StepsLeft = b - 1
	fC = Fn4516(m, k, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		s = h
		t = q
		u = bh
		v = k
		w = c
		x = bi
		y = d
		z = f
		A = 8
		goto b
	}
	cS = fC
	goto ax
ay:
	fF = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fF
	gU = *(*int64)(unsafe.Add(a, uint32(C)+20))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gU
	bj = C + 8
	goto az
aA:
	cT = 0
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	B = h
	ax = q
	ay = bj
bK:
	fP = m.G1
	if fP == 2 {
		goto bL
	}
	ab = cT
bM:
	fW = m.G1
	if fW != 0 {
		goto bN
	}
	bJ = base.B2i32(B == 0)
bO:
	fX = m.G1
	fY = m.G1
	if fY != 0 {
		goto bP
	}
	if bJ != 0 {
		ad = B
		goto h
	}
	if B&3 != 0 {
		ad = B
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if cU&2048 != 0 {
		ad = B
		goto h
	}
	cV = base.B2i32(cU&16415 != 16389)
bQ:
	if cV != 0 {
		goto bR
	}
	cW = 1
bS:
	bK = 0
	fZ = m.G1
	if base.B2i32(fZ == bK)|base.B2i32(ab == bK) != 0 {
		goto bT
	}
	cX = bK
bU:
	if cX != 0 {
		goto bV
	}
bW:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(ab == 1) != 0 {
		goto bX
	}
	ac = B
bY:
	f4 = m.G1
	if f4 == 0 {
		goto bZ
	}
	ad = ac
h:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(ab == 2) != 0 {
		goto b0
	}
b1:
	gb = m.G1
	if gb == 0 {
		goto b2
	}
	c1 = ad
b3:
	gc = m.G1
	if gc == 0 {
		goto b4
	}
	bl = c1
b5:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(ab == 3) != 0 {
		goto b6
	}
b7:
	gg = m.G1
	if gg == 0 {
		goto b8
	}
	bm = bl
i:
	gh = m.G1
	if gh == 0 {
		goto b9
	}
	bL = bm
ca:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ab == 4) != 0 {
		goto cb
	}
cc:
	gl = m.G1
	if gl == 0 {
		goto cd
	}
p:
	gw = m.G1
	if gw == 1 {
		s = h
		t = q
		u = bh
		v = bj
		w = c
		x = bi
		y = d
		z = f
		A = 9
		goto b
	}
	goto aB
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bI)))
	fN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	B = fM
	ax = fN
	ay = fO
	goto bK
c:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = aA
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = ay
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	goto p
bL:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	ab = fV
	goto bM
bN:
	bJ = cT
	goto bO
bP:
	cV = bJ
	goto bQ
bR:
	cW = fX
	goto bS
bT:
	cX = cW
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn9432(m, B)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		az = B
		aA = 0
		goto c
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	f2 = Fn5004(m, B, 17353756)
	a = m.M
	b = m.StepsLeft
	cY = 1
	f3 = m.G1
	if f3 == cY {
		az = B
		aA = cY
		goto c
	}
	ac = f2
	goto bY
bZ:
	if ac == 0 {
		c1 = ac
		goto b3
	}
	f5 = base.B2i32(ac != ax)
	if ac != ax {
		bm = f5
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk == 2 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if f6 != bk {
		bm = bk
		goto i
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if f7 != 1 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	f8 = base.B2i32(cZ != c0)
	if cZ != c0 {
		bm = f8
		goto i
	}
q:
	goto p
b0:
	m.StepsLeft = b - 1
	Fn5100(m, ad)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		az = ad
		aA = 2
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gd = *(*int32)(unsafe.Add(a, _consts[11]))
	bl = gd
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4959(m, bl, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		az = bl
		aA = 3
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gi = *(*int32)(unsafe.Add(a, _consts[11]))
	bL = gi
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn4959(m, bL, 16902437, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		az = bL
		aA = 4
		goto c
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bn
	m.G0 = C + 32
	m.StepsLeft = b
	return q
aD:
	m.StepsLeft = b - 1
	Fn5100(m, h)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		s = h
		t = ae
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		z = ak
		A = 10
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gC = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = gC
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4959(m, bo, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		s = bo
		t = bP
		u = bQ
		v = bR
		w = bS
		x = bT
		y = bU
		z = bV
		A = 11
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gH = *(*int32)(unsafe.Add(a, _consts[11]))
	bW = gH
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4959(m, bW, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		s = bW
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = 12
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2255(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, v, aU, aV, aW, aX, aY, f, R, ab, ac int32
	var n, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7, a8, D, b, a9, o int32
	var ba, bb, ad, bc, ae, bd, w, h, be, af, bf, ag, bg, bh, bi, bj int32
	var bk, E, bl, bm, F, bn, bo, ah, bp, S, bq, br, ai, bs, bt, aj int32
	var ak, al, am, T, bu, bv, G, bw, bx, r, s, q, by, an, H, U int32
	var bz, ao, ap, d, aq, bA, bB, bC, bD, I, p, bE, bF, bG, bH, V int32
	var bI, bJ, ar, bK, as, bL, x, bM, at, bN, bO, bP, bQ, bR, J, bS int32
	var bT, K, bU, bV, bW, W, bX, bY, au, bZ, b0, av, aw, ax, ay, X int32
	var b1, b2, L, b3, b4, y, z, b5, Y, az, aA, aB, A, b6, aC, N int32
	var e, b7, b8, b9, aD, ca, aE, cb, B, cc, aF, cd, ce, cf, cg, ch int32
	var O, ci, cj, P, ck, cl, cm, Z, cn, co, cp, cq, cr, aG, aH, aI int32
	var cs, ct, Q, cu, cv, t, cw, cx, aJ, aa, aK, aL, cy, cz, cA, aM int32
	var aN, cB, aO, cC, i, j, k, l, cD, cE, cF, cG, cH, cI, C, cJ int32
	var cK, cL int32
	_, _, _, _, _, _ = br, bs, bY, bZ, co, cq
	u = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	f = l0
	R = u
	ab = u
	ac = u
	n = u
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	g = u
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	D = ab
	b = ac
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	w = R
	h = D
l:
	be = m.G1
	if w != 0 {
		goto m
	}
	af = 1
n:
	if af != 0 {
		goto o
	}
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	E = w
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	F = E
t:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	S = F
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	ak = S
	al = n
x:
	am = ak
	T = al
y:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	G = am
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	r = G
	s = h
	q = T
b:
	by = m.G1
	if by == 0 {
		goto D
	}
	H = r
	U = s
E:
	bz = m.G1
	if H != 0 {
		goto F
	}
	ao = 1
G:
	if ao != 0 {
		goto H
	}
	aA = H
	aB = U
	A = q
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	N = aA
	e = aB
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	B = N
M:
	cc = m.G1
	if B != 0 {
		goto N
	}
	aF = 1
O:
	if aF != 0 {
		goto P
	}
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	O = B
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	P = O
U:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 8) != 0 {
		goto V
	}
	Z = P
W:
	cn = m.G1
	if cn == 0 {
		goto X
	}
	aH = Z
Y:
	aI = aH
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	Q = aI
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 9) != 0 {
		goto ac
	}
ad:
	t = Q
c:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+76))
	aa = aJ
	aK = base.B2i32(aJ == 0)
af:
	if aK != 0 {
		goto ag
	}
	aL = 1
ah:
	if aL != 0 {
		goto ai
	}
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
al:
	m.StepsLeft = c
	return
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = aU
	R = aY
	ab = aV
	ac = aW
	n = aX
	goto f
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	m.StepsLeft = c
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g = a5
	goto h
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	D = base.B2i32(a8 == 0)
	b = a7
	goto j
k:
	if D != 0 {
		r = R
		s = D
		q = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+200))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ba) <= uint32(o) {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bb) <= uint32(o) {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(o) < uint32(bc)) {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(o))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
		r = ae
		s = o
		q = n
		goto b
	}
am:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+552))
	w = base.B2i32(bd == 0)
	h = o
	goto l
an:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = o
	r = ad
	s = o
	q = n
	goto b
m:
	af = be
	goto n
o:
	bf = m.G1
	ag = 0
	if base.B2i32(bf == ag)|base.B2i32(g == ag) != 0 {
		goto ao
	}
ap:
	bh = m.G1
	if bh == 0 {
		r = w
		s = h
		q = n
		goto b
	}
	goto p
ao:
	m.StepsLeft = c - 1
	Fn2165(m, b, h)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = w
		j = h
		k = n
		l = 0
		goto a
	}
	goto ap
q:
	bj = base.B2i32(h == 0)
	if h == 0 {
		r = bj
		s = h
		q = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	E = base.B2i32(bk == 0)
	goto r
s:
	if E != 0 {
		am = E
		T = n
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, _consts[13]))
	F = bm
	goto t
u:
	m.StepsLeft = c - 1
	bo = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bp = m.G1
	if bp == ah {
		i = F
		j = h
		k = n
		l = ah
		goto a
	}
	S = bo
	goto v
w:
	br = 20090600
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ai - S
	bs = 20090636
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = bt - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aj
	ak = aj
	al = ai
	goto x
z:
	bv = *(*int32)(unsafe.Add(a, _consts[16]))
	G = bv
	goto A
B:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = G
		j = h
		k = T
		l = 2
		goto a
	}
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(f)+124))
	H = base.B2i32(an == 0)
	U = an
	goto E
F:
	ao = bz
	goto G
H:
	ap = H
	d = U
	aq = q
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = m.G1
	if bA == 0 {
		goto ar
	}
	I = ap
	p = aq
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
au:
	bG = m.G1
	if bG == 0 {
		goto av
	}
	V = I
aw:
	bI = m.G1
	if bI == 0 {
		goto ax
	}
	x = V
ay:
	bM = m.G1
	if x != 0 {
		goto az
	}
	at = 1
aA:
	if at != 0 {
		goto aB
	}
aC:
	bQ = m.G1
	if bQ == 0 {
		goto aD
	}
	J = x
aE:
	bS = m.G1
	if bS == 0 {
		goto aF
	}
	K = J
aG:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 5) != 0 {
		goto aH
	}
	W = K
aI:
	bX = m.G1
	if bX == 0 {
		goto aJ
	}
	aw = W
	ax = p
aK:
	ay = aw
	X = ax
aL:
	b1 = m.G1
	if b1 == 0 {
		goto aM
	}
	L = ay
aN:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 6) != 0 {
		goto aO
	}
aP:
	y = L
	z = X
d:
	b5 = m.G1
	if b5 == 0 {
		goto aQ
	}
	az = d
aR:
	aA = y
	aB = az
	A = z
	goto I
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = bD
	p = bC
	goto as
at:
	m.StepsLeft = c - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, b, I)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = I
		j = d
		k = p
		l = 3
		goto a
	}
	goto au
av:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	V = base.B2i32(uint32(bH) <= uint32(d))
	goto aw
ax:
	if V != 0 {
		goto aS
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bJ) <= uint32(d) {
		goto aT
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bK)) {
		as = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = as
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		y = as
		z = p
		goto d
	}
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+552))
	x = base.B2i32(bL == 0)
	goto ay
aT:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	y = ar
	z = p
	goto d
az:
	at = bM
	goto aA
aB:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 4) != 0 {
		goto aU
	}
aV:
	bP = m.G1
	if bP == 0 {
		y = x
		z = p
		goto d
	}
	goto aC
aU:
	m.StepsLeft = c - 1
	Fn2165(m, b, d)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = x
		j = d
		k = p
		l = 4
		goto a
	}
	goto aV
aD:
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	J = base.B2i32(bR == 0)
	goto aE
aF:
	if J != 0 {
		ay = J
		X = p
		goto aL
	}
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	K = bT
	goto aG
aH:
	m.StepsLeft = c - 1
	bV = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = K
		j = d
		k = p
		l = 5
		goto a
	}
	W = bV
	goto aI
aJ:
	bY = 20090600
	au = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = au - W
	bZ = 20090636
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	av = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = av
	aw = av
	ax = au
	goto aK
aM:
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	L = b2
	goto aN
aO:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = L
		j = d
		k = X
		l = 6
		goto a
	}
	goto aP
aQ:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if Y != 0 {
		ap = y
		d = Y
		aq = z
		goto aq
	}
	az = Y
	goto aR
J:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+72))
	N = base.B2i32(aC == 0)
	e = aC
	goto K
L:
	if N != 0 {
		t = N
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(b8) <= uint32(e) {
		goto aW
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(b9) <= uint32(e) {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(ca)) {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		t = aE
		goto c
	}
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+552))
	B = base.B2i32(cb == 0)
	goto M
aX:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	t = aD
	goto c
N:
	aF = cc
	goto O
P:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 7) != 0 {
		goto aY
	}
aZ:
	cf = m.G1
	if cf == 0 {
		t = B
		goto c
	}
	goto Q
aY:
	m.StepsLeft = c - 1
	Fn2165(m, b, e)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = B
		j = e
		k = A
		l = 7
		goto a
	}
	goto aZ
R:
	ch = *(*int32)(unsafe.Add(a, _consts[12]))
	O = base.B2i32(ch == 0)
	goto S
T:
	if O != 0 {
		aI = O
		goto Z
	}
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	P = cj
	goto U
V:
	m.StepsLeft = c - 1
	cl = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = P
		j = e
		k = A
		l = 8
		goto a
	}
	Z = cl
	goto W
X:
	co = 20090600
	cp = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cp - Z
	cq = 20090636
	cr = *(*int32)(unsafe.Add(a, _consts[15]))
	aG = cr - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aG
	aH = aG
	goto Y
aa:
	ct = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = ct
	goto ab
ac:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = Q
		j = e
		k = A
		l = 9
		goto a
	}
	goto ad
ae:
	aa = e
	aK = t
	goto af
ag:
	aL = cw
	goto ah
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 10) != 0 {
		goto a0
	}
a1:
	goto aj
a0:
	m.StepsLeft = c - 1
	Fn2411(m, b, aa)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = t
		j = aa
		k = A
		l = 10
		goto a
	}
	goto a1
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aM - aN
	if aM == aN {
		goto a2
	}
	aO = 0
a3:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(aO)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cC
	goto al
a2:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	aO = cB
	goto a3
}
func Fn2299(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aO, aP, aQ, aR, aS, n, aT, aU, aV, aW, i, ai, Q, aj, aX int32
	var aY, aZ, a0, a1, a2, a3, d, a4, ak, al, R, c, a5, am, S, a6 int32
	var a7, a8, T, a9, o, U, ba, an, bb, p, ao, bc, bd, be, q, r int32
	var bf, ap, bg, bh, aq, s, t, bi, V, u, bj, bk, W, bl, ar, v int32
	var k, bm, bn, w, bo, bp, x, bq, br, bs, X, bt, bu, bv, bw, bx int32
	var as, at, au, by, bz, y, bA, bB, av, bC, aw, z, A, bD, Y, bE int32
	var Z, j, bF, bG, bH, bI, bJ, bK, ax, bL, bM, aa, bN, ay, bO, B int32
	var bP, bQ, bR, ab, bS, bT, bU, bV, C, bW, bX, D, bY, bZ, b0, ac int32
	var b1, b2, b3, b4, b5, az, aA, aB, b6, b7, E, b8, b9, aC, aD, ca int32
	var aE, F, cb, cc, G, cd, ce, H, cf, cg, ch, ad, ci, cj, ck, cl int32
	var cm, aF, aG, aH, ae, cn, co, I, cp, cq, aI, aJ, cr, J, K, cs int32
	var L, af, N, ct, cu, O, cv, cw, cx, ag, cy, cz, cA, cB, cC, aK int32
	var aL, aM, aN, cD, cE, ah, cF, cG, e, f, g, h, cH, cI, cJ, cK int32
	var cL, cM, P, cN, cO, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _ = bu, bw, bH, bJ, bL, bT, b2, b4, cj, cl, cz, cB
	l = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	i = l0
	ai = l
	Q = l
	aj = l
f:
	aX = m.G1
	if aX == 2 {
		goto g
	}
	d = l
h:
	a4 = m.G1
	if a4 == 0 {
		goto i
	}
	R = ai
	c = aj
j:
	a5 = m.G1
	am = 0
	if base.B2i32(a5 == am)|base.B2i32(d == am) != 0 {
		goto k
	}
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	T = R
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	q = T
	r = Q
p:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	s = q
	t = r
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	u = s
v:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	W = u
c:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	v = W
	k = t
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	w = v
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	x = w
D:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	X = x
F:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	at = X
H:
	au = at
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	y = au
K:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	av = y
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
	z = av
	A = k
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	Z = z
	j = A
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	B = Z
T:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	ab = B
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	C = ab
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
	D = C
Z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	ac = D
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	aA = ac
ad:
	aB = aA
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	E = aB
ag:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
ai:
	aC = E
	aD = j
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
al:
	aE = aC
	F = aD
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	G = aE
ao:
	cd = m.G1
	if cd == 0 {
		goto ap
	}
	H = G
aq:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	ad = F
as:
	ci = m.G1
	if ci == 0 {
		goto at
	}
	aG = H
au:
	aH = aG
	ae = ad
av:
	cn = m.G1
	if cn == 0 {
		goto aw
	}
	I = aH
ax:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
az:
	aI = I
	aJ = ae
aA:
	cr = m.G1
	if cr == 0 {
		goto aB
	}
	L = aI
	af = aJ
	N = c
aC:
	ct = m.G1
	if ct == 0 {
		goto aD
	}
	O = L
aE:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	ag = N
aG:
	cy = m.G1
	if cy == 0 {
		goto aH
	}
	aL = O
aI:
	aM = aL
	aN = ag
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	ah = aM
aL:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 11) != 0 {
		goto aM
	}
d:
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = aT
	ai = aW
	Q = aU
	aj = aV
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = h
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	m.StepsLeft = b
	return
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	d = a3
	goto h
i:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = al
	R = al
	c = ak
	goto j
k:
	S = 0
	m.StepsLeft = b - 1
	Fn2294(m, i, S, S)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = R
		f = Q
		g = c
		h = S
		goto a
	}
	goto l
m:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	T = base.B2i32(a8 == 0)
	goto n
o:
	if T != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o - U
	ba = base.B2i32(U < o)
	if U < o {
		aI = ba
		aJ = o
		goto aA
	}
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	if an == c {
		goto aN
	}
	p = an
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if c != ao {
		p = ao
		goto aO
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = bc
b:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	q = be
	r = bd
	goto p
aN:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, _consts[17])) = bb
	goto b
q:
	m.StepsLeft = b - 1
	Fn2639(m, r, q)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bg = m.G1
	if bg == ap {
		e = q
		f = r
		g = c
		h = ap
		goto a
	}
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s = base.B2i32(aq == 0)
	t = aq
	goto t
u:
	if s != 0 {
		W = s
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if V == 0 {
		W = V
		goto c
	}
	u = V
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		e = u
		f = t
		g = c
		h = 2
		goto a
	}
	goto x
y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	v = base.B2i32(ar == 0)
	k = ar
	goto z
A:
	if v != 0 {
		av = v
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	w = base.B2i32(bn == 0)
	goto B
C:
	if w != 0 {
		au = w
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	x = bp
	goto D
E:
	m.StepsLeft = b - 1
	br = m.T0[x].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		e = x
		f = k
		g = c
		h = 3
		goto a
	}
	X = br
	goto F
G:
	bu = 20090600
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bv - X
	bw = 20090636
	bx = *(*int32)(unsafe.Add(a, _consts[15]))
	as = bx - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = as
	at = as
	goto H
J:
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	y = bz
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		e = y
		f = k
		g = c
		h = 4
		goto a
	}
	goto M
O:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	z = base.B2i32(aw == 0)
	A = aw
	goto P
Q:
	if z != 0 {
		aE = z
		F = A
		goto am
	}
	Y = A - 4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Y
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = base.B2i32(uint32(Y) < uint32(bE))
	j = Y
	goto R
S:
	if Z != 0 {
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, _consts[19]))
	if !(uint32(bG) <= uint32(j)) {
		bH = 20090968
		bI = *(*int32)(unsafe.Add(a, _consts[20]))
		*(*int32)(unsafe.Add(a, uint32(j))) = bI
		*(*int32)(unsafe.Add(a, _consts[20])) = j
		bJ = 20090604
		bK = *(*int32)(unsafe.Add(a, _consts[21]))
		ax = 1
		*(*int32)(unsafe.Add(a, _consts[21])) = bK - ax
		bL = 20090972
		bM = *(*int32)(unsafe.Add(a, _consts[22]))
		aa = bM + ax
		*(*int32)(unsafe.Add(a, _consts[22])) = aa
		bN = *(*int32)(unsafe.Add(a, _consts[23]))
		ay = base.B2i32(aa < bN)
		*(*int32)(unsafe.Add(a, _consts[24])) = ay
		aC = ay
		aD = aa
		goto aj
	}
aP:
	bO = *(*int32)(unsafe.Add(a, _consts[13]))
	B = bO
	goto T
U:
	m.StepsLeft = b - 1
	bQ = m.T0[B].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		e = B
		f = j
		g = c
		h = 5
		goto a
	}
	ab = bQ
	goto V
W:
	bT = 20090608
	bU = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bU - ab
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	C = base.B2i32(bV == 0)
	goto X
Y:
	if C != 0 {
		aB = C
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	D = bX
	goto Z
aa:
	m.StepsLeft = b - 1
	bZ = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		e = D
		f = j
		g = c
		h = 6
		goto a
	}
	ac = bZ
	goto ab
ac:
	b2 = 20090600
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = b3 - ac
	b4 = 20090636
	b5 = *(*int32)(unsafe.Add(a, _consts[15]))
	az = b5 - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = az
	aA = az
	goto ad
af:
	b7 = *(*int32)(unsafe.Add(a, _consts[16]))
	E = b7
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		e = E
		f = j
		g = c
		h = 7
		goto a
	}
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto al
an:
	cc = *(*int32)(unsafe.Add(a, _consts[12]))
	G = base.B2i32(cc == 0)
	goto ao
ap:
	if G != 0 {
		aH = G
		ae = F
		goto av
	}
	ce = *(*int32)(unsafe.Add(a, _consts[13]))
	H = ce
	goto aq
ar:
	m.StepsLeft = b - 1
	cg = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		e = H
		f = F
		g = c
		h = 8
		goto a
	}
	ad = cg
	goto as
at:
	cj = 20090600
	ck = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ck - ad
	cl = 20090636
	cm = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = cm - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aF
	aG = aF
	goto au
aw:
	co = *(*int32)(unsafe.Add(a, _consts[16]))
	I = co
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		e = I
		f = ae
		g = c
		h = 9
		goto a
	}
	goto az
aB:
	J = *(*int32)(unsafe.Add(a, uint32(i)+24))
	K = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if K != 0 {
		goto aQ
	}
aR:
	if J != 0 {
		goto aS
	}
aT:
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	L = base.B2i32(cs == 0)
	af = K
	N = J
	goto aC
aQ:
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = J
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = K
	goto aT
aD:
	if L != 0 {
		aM = L
		aN = N
		goto aJ
	}
	cu = *(*int32)(unsafe.Add(a, _consts[13]))
	O = cu
	goto aE
aF:
	m.StepsLeft = b - 1
	cw = m.T0[O].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		e = O
		f = af
		g = N
		h = 10
		goto a
	}
	ag = cw
	goto aG
aH:
	cz = 20090600
	cA = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cA - ag
	cB = 20090636
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	aK = cC - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aK
	aL = aK
	goto aI
aK:
	cE = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = cE
	goto aL
aM:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = ah
		f = af
		g = aN
		h = 11
		goto a
	}
	goto d
	goto d
}
func Fn2324(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, c, I, i int32
	var ag, ah, ai, bv, bw, bx, by, bz, bA, bB, j, bC, bD, J, bE, aA int32
	var bF, aB, bG, bH, bI, bJ, d, bK, bL, K, bM, L, bN, aC, N, bO int32
	var aj, A, aD, aE, aF, aG, ak, aH, aI, aJ, al, aK, aL, bP, B, aM int32
	var aN, aO, e, am, k, bQ, O, bR, h, bS, bT, bU, aP, bV, aQ, bW int32
	var C, bX, aR, bY, aS, bZ, b0, b1, b2, P, b3, b4, Q, b5, b6, b7 int32
	var an, b8, b9, aT, ca, cb, aU, aV, aW, aX, R, cc, cd, D, ce, cf int32
	var cg, S, ao, ch, ci, w, x, y, cj, ck, T, cl, aY, cm, cn, co int32
	var cp, cq, cr, aZ, a0, U, a1, cs, f, V, a2, l, ct, W, cu, a3 int32
	var cv, ap, X, cw, a4, cx, a5, Y, cy, cz, cA, aq, cB, cC, a6, a7 int32
	var ar, cD, Z, cE, cF, E, a8, cG, cH, as, cI, a9, ba, at, cJ, cK int32
	var bb, cL, au, cM, bc, u, aa, cN, bd, cO, cP, be, cQ, cR, av, cS int32
	var ab, aw, cT, cU, cV, bf, ac, ax, cW, F, cX, bg, ad, ae, cY, cZ int32
	var ay, c0, bh, af, c1, n, o, p, q, r, s, c2, c3, c4, c5, c6 int32
	var c7, z, c8, c9, da int32
	var db, G, az, dc, g, bi, bj, t int64
	_, _ = b9, ca
	H = 0
	bk = m.G1
	if bk == 2 {
		goto k
	}
	c = l0
	I = l1
	G = l2
	i = l3
	ag = H
	ah = H
	ai = H
l:
	bv = m.G1
	if bv == 2 {
		goto m
	}
	j = H
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	J = I
p:
	bE = m.G1
	if J != 0 {
		goto q
	}
	aA = 1
r:
	if aA != 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	d = J
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	g = G
	e = ag
	am = ah
	k = ai
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	O = am
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	h = O
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	C = i
D:
	bX = m.G1
	if C != 0 {
		goto E
	}
	aR = 1
F:
	if aR != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	P = C
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	Q = P
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	an = Q
N:
	b8 = m.G1
	if b8 == 0 {
		goto O
	}
	aV = an
	aW = e
P:
	aX = aV
	R = aW
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	D = aX
S:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	cg = m.G1
	if cg == 0 {
		w = D
		x = R
		y = h
		goto b
	}
	S = D
	ao = R
V:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	w = S
	x = ao
	y = h
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	T = d
Z:
	cl = m.G1
	if T != 0 {
		goto aa
	}
	aY = 1
ab:
	if aY != 0 {
		goto ac
	}
ad:
	cp = m.G1
	if cp == 0 {
		goto ae
	}
h:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	f = T
	V = w
	a2 = x
	l = y
ag:
	ct = m.G1
	if ct != 0 {
		goto ah
	}
	W = base.B2i32(V != -1)
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
	ap = V
	X = W
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	Y = ap
am:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 6) != 0 {
		goto an
	}
	aq = X
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	a6 = aq
aq:
	a7 = Y
	ar = a6
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	E = a7
	a8 = ar
at:
	cG = m.G1
	if cG == 0 {
		goto au
	}
	as = a8
av:
	cI = m.G1
	if cI|as == 0 {
		goto aw
	}
	at = as
ax:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(j == 7) != 0 {
		goto ay
	}
az:
	bb = at
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
	au = bb
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
	u = E
	aa = au
aE:
	cN = m.G1
	if cN == 0 {
		goto aF
	}
	ab = u
	aw = aa
aG:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 8) != 0 {
		goto aH
	}
	bf = aw
aI:
	ac = ab
	ax = bf
i:
	cW = m.G1
	if cW == 0 {
		goto aJ
	}
	F = ac
aK:
	cX = m.G1
	if cX == 0 {
		goto aL
	}
	bg = l
aM:
	ad = F
	ae = bg
e:
	cY = m.G1
	if cY == 0 {
		goto aN
	}
aO:
	ay = ad
j:
	c0 = m.G1
	if c0 != 0 {
		goto aP
	}
	bh = 0
aQ:
	af = bh
f:
	c1 = m.G1
	if c1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 32
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	db = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	br = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bp
	I = bu
	G = db
	i = bq
	ag = br
	ah = bs
	ai = bt
	goto l
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 32
	m.StepsLeft = b
	return 0
m:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = bB
	goto n
o:
	if I != 0 {
		d = I
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	J = base.B2i32(bD&144 == 0)
	goto p
q:
	aA = bE
	goto r
s:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(j == aB) != 0 {
		goto aS
	}
aT:
	bH = m.G1
	if bH == 0 {
		ay = i
		goto j
	}
	goto t
aS:
	m.StepsLeft = b - 1
	Fn2239(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = J
		t = G
		o = i
		p = ag
		q = ah
		r = ai
		s = 0
		goto a
	}
	goto aT
u:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bJ)
	ay = i
	goto j
w:
	if G < 0 {
		goto aU
	}
	az = G
	aN = 2
aV:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dc = int64(*(*int32)(unsafe.Add(a, uint32(aO)+128)))
	g = az
	e = aO
	am = aN
	k = base.B2i32(az <= dc)
	goto x
aU:
	if d&3 == 0 {
		A = d
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bL == 0 {
		goto aW
	}
	K = d + 1
	if K&3 == 0 {
		A = K
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 0 {
		B = K
		goto d
	}
	L = d + 2
	if L&3 == 0 {
		A = L
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bN == 0 {
		B = L
		goto d
	}
	aC = 3
	N = d + aC
	if N&aC == 0 {
		A = N
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bO == 0 {
		B = N
		goto d
	}
	aj = d + 4
	if aj&3 != 0 {
		B = aj
		goto d
	}
	A = aj
c:
	aD = A - 5
	aE = A - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 4
	aG = aD + aF
	ak = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = ak
		goto aX
	}
	aJ = aG
	al = ak
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	aL = aJ + aK
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bP != 0 {
		aJ = aL
		al = al + aK
		goto aY
	}
	B = aL
d:
	aM = B - d
aZ:
	az = base.I64_extend_i32_u(aM)
	aN = 514
	goto aV
aW:
	aM = 0
	goto aZ
y:
	if k != 0 {
		f = d
		V = i
		a2 = e
		l = am
		goto ag
	}
	O = base.B2i32(4294967293 < uint32(i-1))
	goto z
A:
	if O != 0 {
		w = i
		x = e
		y = O
		goto b
	}
	h = base.B2i32(i != 1355)
	goto B
C:
	if h != 0 {
		S = i
		ao = e
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(bT) <= uint32(d) {
		goto a0
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(bU) <= uint32(d) {
		goto a1
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(d) < uint32(bV)) {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aQ
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = d
		w = aQ
		x = e
		y = h
		goto b
	}
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+552))
	C = base.B2i32(bW == 0)
	goto D
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = d
	w = aP
	x = e
	y = h
	goto b
E:
	aR = bX
	goto F
G:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(j == 1) != 0 {
		goto a2
	}
a3:
	b0 = m.G1
	if b0 == 0 {
		w = C
		x = e
		y = h
		goto b
	}
	goto H
a2:
	m.StepsLeft = b - 1
	Fn2165(m, e, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bZ = m.G1
	if bZ == aS {
		n = d
		t = g
		o = C
		p = e
		q = h
		r = k
		s = aS
		goto a
	}
	goto a3
I:
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	P = base.B2i32(b2 == 0)
	goto J
K:
	if P != 0 {
		aX = P
		R = e
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = b4
	goto L
M:
	m.StepsLeft = b - 1
	b6 = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = d
		t = g
		o = Q
		p = e
		q = h
		r = k
		s = 2
		goto a
	}
	an = b6
	goto N
O:
	b9 = 20090600
	aT = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = aT - an
	ca = 20090636
	cb = *(*int32)(unsafe.Add(a, _consts[15]))
	aU = cb - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aU
	aV = aU
	aW = aT
	goto P
R:
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	D = cd
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = d
		t = g
		o = D
		p = R
		q = h
		r = k
		s = 3
		goto a
	}
	goto U
W:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = d
		t = g
		o = S
		p = ao
		q = h
		r = k
		s = 4
		goto a
	}
	goto X
Y:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	T = base.B2i32(ck&144 == 0)
	goto Z
aa:
	aY = cl
	goto ab
ac:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 5) != 0 {
		goto a4
	}
a5:
	co = m.G1
	if co == 0 {
		goto h
	}
	goto ad
a4:
	m.StepsLeft = b - 1
	Fn2239(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = T
		t = g
		o = w
		p = x
		q = y
		r = k
		s = 5
		goto a
	}
	goto a5
ae:
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cq)
	goto h
af:
	aZ = 18
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a0 == 0 {
		af = aZ
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(a0)+288))
	if U == 0 {
		af = aZ
		goto f
	}
	a1 = 18
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a1
	cs = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = cs + 1
	m.StepsLeft = b
	return a1
ah:
	W = a2
	goto ai
aj:
	if W != 0 {
		E = V
		a8 = W
		goto at
	}
	bi = 31
	if uint64(g) <= uint64(bi) {
		goto a6
	}
	bj = g
a7:
	a3 = base.I32_wrap_i64(bj) + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = base.B2i32(cv < a3)
	X = a3
	goto ak
a6:
	bj = bi
	goto a7
al:
	if ap != 0 {
		Y = 7
		goto am
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a5 = cx & 45
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a5)
	a7 = a5
	ar = a4
	goto ar
an:
	m.StepsLeft = b - 1
	cz = Fn2235(m, c, X, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		n = f
		t = g
		o = Y
		p = X
		q = l
		r = k
		s = 6
		goto a
	}
	aq = cz
	goto ao
ap:
	if aq != 0 {
		af = Y
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = cC
	goto aq
as:
	Z = base.I32_wrap_i64(g)
	if Z != 0 {
		goto a8
	}
a9:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+cE))) = uint8(cF)
	ad = Z
	ae = l
	goto e
a8:
	base.MemoryCopy(m, ar, f, Z)
	goto a9
au:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	as = cH & 144
	goto av
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = base.B2i32(a9 == 0)
	if a9 == 0 {
		bb = ba
		goto aA
	}
	at = ba
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2307(m, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		n = f
		t = g
		o = E
		p = at
		q = l
		r = k
		s = 7
		goto a
	}
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	au = base.B2i32(E != 1355)
	goto aC
aD:
	if au != 0 {
		F = E
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = bc
	aa = base.B2i32(bc == 0)
	goto aE
aF:
	if aa != 0 {
		av = aa
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+384))
	cO = base.B2i32(uint32(bd) <= uint32(f))
	if uint32(bd) <= uint32(f) {
		av = cO
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(u)+372))
	if uint32(cP) <= uint32(f) {
		ac = u
		ax = 128
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+376))
	cQ = base.B2i32(uint32(f) < uint32(be))
	if uint32(f) < uint32(be) {
		av = cQ
		goto g
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(u)+334)))
	ac = u
	ax = cR
	goto i
g:
	cS = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cS
	aw = av
	goto aG
aH:
	m.StepsLeft = b - 1
	cU = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		n = f
		t = g
		o = ab
		p = aw
		q = l
		r = k
		s = 8
		goto a
	}
	bf = cU
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	ad = ac
	ae = l
	goto e
aL:
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
		bg = l | 4096
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ad = F
	ae = l | 8192
	goto e
aN:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(cZ)
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ae)
	goto aO
aP:
	bh = ay
	goto aQ
aR:
	m.StepsLeft = b
	return af
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, ba, bb, bc, bd, be, f, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, d, j, I, J, u, K, L, N, O, C, c, P int32
	var v, bs, bt, bu, bv, bw, bx, by, g, bz, aG, bA, aH, aI, bB, bC int32
	var an, bD, r, bE, bF, Q, bG, bH, R, bI, bJ, aJ, bK, y, bL, bM int32
	var bN, D, bO, bP, bQ, t, bR, bS, S, bT, bU, bV, ao, bW, bX, bY int32
	var ap, bZ, b0, b1, E, b2, aK, T, b3, b4, U, b5, b6, b7, V, b8 int32
	var aL, F, z, b9, ca, W, cb, aM, cc, cd, aq, ce, X, aN, ar, Y int32
	var cf, cg, ch, aO, Z, ci, G, cj, aP, as, aQ, aR, w, x, ck, cl int32
	var cm, A, e, s, cn, co, cp, cq, B, cr, at, au, cs, ct, cu, cv int32
	var aa, cw, cx, ab, cy, cz, cA, av, cB, cC, cD, cE, cF, aS, aT, aU int32
	var aw, cG, cH, ac, cI, cJ, ad, H, ae, af, ag, cK, ax, cL, aV, ay int32
	var ah, ai, az, aA, cM, aB, cN, cO, cP, cQ, cR, aW, cS, cT, h, aj int32
	var cU, cV, cW, cX, cY, cZ, c0, aX, c1, c2, ak, aY, c3, c4, aZ, al int32
	var c5, a0, c6, aC, aD, aE, c7, a1, c8, c9, a2, da, db, dc, dd, de int32
	var df, dg, dh, a3, di, dj, dk, aF, dl, a4, a5, dm, k, l, n, o int32
	var p, q, dn, do, dp, dq, dr, ds, i, dt, du, dv int32
	var a6, a7, a8, a9 int64
	_, _, _, _ = bX, b0, cC, cE
	am = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	d = l0
	j = l1
	I = l2
	J = l3
	u = l4
	K = l5
	L = l6
	N = l7
	O = l8
	C = l9
	c = l10
	P = am
	v = am
k:
	bs = m.G1
	if bs == 2 {
		goto l
	}
	g = am
m:
	bz = m.G1
	if c != 0 {
		goto n
	}
	aG = 1
o:
	if aG != 0 {
		goto p
	}
	r = C
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	Q = P
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	R = Q
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	y = R
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	D = v
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	t = y
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	S = D
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ao = S
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	aK = t
	T = ao
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	U = aK
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	V = U
K:
	b8 = m.G1
	if V != 0 {
		goto L
	}
	aL = 1
M:
	if aL == 0 {
		A = j
		e = V
		s = T
		goto c
	}
	F = V
	z = T
f:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	W = j
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	ar = W
	Y = F
Q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ch = m.G1
	if ch == 0 {
		goto T
	}
	aQ = ar
	aR = Y
U:
	w = aQ
	x = aR
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	A = w
	e = x
	s = z
c:
	cn = m.G1
	if cn == 0 {
		goto Y
	}
Z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	B = r
ab:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	au = A
ad:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	aa = au
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	ab = aa
aj:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 9) != 0 {
		goto ak
	}
	av = c
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	aT = ab
an:
	aU = aT
	aw = av
ao:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	ac = aU
aq:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
as:
	ad = ac
	H = B
	ae = aw
	af = e
	ag = s
g:
	cK = m.G1
	if cK == 0 {
		goto at
	}
	aV = ae
au:
	ay = ad
	ah = H
	ai = aV
	az = af
	aA = ag
h:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 11) != 0 {
		goto av
	}
	a4 = ai
aw:
	a5 = a4
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 52
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bf
	j = br
	I = bg
	J = bh
	u = bi
	K = bj
	L = bk
	N = bl
	O = bm
	C = bn
	c = bo
	P = bp
	v = bq
	goto k
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = p
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 52
	m.StepsLeft = b
	return 0
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = by
	goto m
n:
	aG = bz
	goto o
p:
	bA = m.G1
	aH = 0
	if base.B2i32(bA == aH)|base.B2i32(g == aH) != 0 {
		goto az
	}
	an = C
aA:
	bD = m.G1
	if bD == 0 {
		ad = j
		H = an
		ae = c
		af = P
		ag = v
		goto g
	}
	r = an
	goto q
az:
	aI = 0
	m.StepsLeft = b - 1
	bB = Fn2463(m, d, j, I, J, u, K, L, N, O, C, aI)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = j
		l = C
		n = c
		o = P
		p = v
		q = aI
		goto a
	}
	an = bB
	goto aA
r:
	bF = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = base.B2i32(bF == 0)
	goto s
t:
	if Q != 0 {
		aK = Q
		T = v
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, _consts[26]))
	R = bH
	goto u
v:
	m.StepsLeft = b - 1
	bJ = m.T0[R].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bK = m.G1
	if bK == aJ {
		k = j
		l = r
		n = c
		o = R
		p = v
		q = aJ
		goto a
	}
	y = bJ
	goto w
x:
	bM = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(bM) <= 11 {
		goto aB
	}
aC:
	a6 = *(*int64)(unsafe.Add(a, _consts[28]))
	if a6 <= 0 {
		goto d
	}
	a7 = base.I64_extend_i32_s(y)
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if a6-a7 <= a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
d:
	bN = *(*int32)(unsafe.Add(a, _consts[30]))
	D = bN
	goto y
aB:
	*(*int32)(unsafe.Add(a, _consts[27])) = 12
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[29])) = 1
	a9 = *(*int64)(unsafe.Add(a, _consts[31]))
	if a9 == 0 {
		goto d
	}
	if a8 < a9-a7 {
		goto d
	}
	F = y
	z = v
	goto f
z:
	m.StepsLeft = b - 1
	bP = m.T0[D].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		k = j
		l = r
		n = c
		o = y
		p = D
		q = 2
		goto a
	}
	t = bP
	goto A
B:
	if t == 0 {
		F = t
		z = D
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, _consts[13]))
	S = bS
	goto C
D:
	m.StepsLeft = b - 1
	bU = m.T0[S].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = j
		l = r
		n = c
		o = t
		p = S
		q = 3
		goto a
	}
	ao = bU
	goto E
F:
	bX = 20090600
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = bY + ao
	*(*int32)(unsafe.Add(a, _consts[14])) = ap
	bZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bZ) < uint32(ap) {
		goto aE
	}
aF:
	b0 = 20090636
	b1 = *(*int32)(unsafe.Add(a, _consts[15]))
	E = b1 + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = E
	b2 = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(E) <= uint32(b2) {
		A = j
		e = t
		s = E
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = E
	A = j
	e = t
	s = E
	goto c
aE:
	*(*int32)(unsafe.Add(a, _consts[32])) = ap
	goto aF
H:
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	U = b4
	goto I
J:
	m.StepsLeft = b - 1
	b6 = m.T0[U].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = j
		l = r
		n = c
		o = U
		p = T
		q = 4
		goto a
	}
	V = b6
	goto K
L:
	aL = b8
	goto M
N:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	W = ca
	goto O
P:
	if W != 0 {
		w = W
		x = F
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aM != 0 {
		w = aM
		x = F
		goto b
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cd {
		goto aG
	}
aH:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aq)
	ce = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ce + 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+288))
	aN = base.B2i32(X == aq)
	if X == aq {
		w = aN
		x = X
		goto b
	}
	ar = aN
	Y = X
	goto Q
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aH
R:
	m.StepsLeft = b - 1
	Fn2234(m, Y, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = ar
		l = r
		n = c
		o = Y
		p = z
		q = 5
		goto a
	}
	goto S
T:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 7
	Z = *(*int32)(unsafe.Add(a, uint32(aO)+164))
	ci = base.B2i32(Z == 0)
	if Z == 0 {
		w = ci
		x = Z
		goto b
	}
	G = Z
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 7
	cj = *(*int32)(unsafe.Add(a, uint32(G)+40))
	aP = cj + 1
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = aP
	as = *(*int32)(unsafe.Add(a, uint32(G)+164))
	if as != 0 {
		G = as
		goto aI
	}
	aQ = aP
	aR = as
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = w
		l = r
		n = c
		o = x
		p = z
		q = 6
		goto a
	}
	goto W
X:
	ay = w
	ah = 1
	ai = c
	az = x
	aA = z
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto Z
aa:
	m.StepsLeft = b - 1
	cp = Fn2463(m, d, A, I, J, u, K, L, N, O, r, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = A
		l = r
		n = c
		o = e
		p = s
		q = 7
		goto a
	}
	B = cp
	goto ab
ac:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != 0 {
		ad = at
		H = B
		ae = c
		af = e
		ag = s
		goto g
	}
	au = at
	goto ad
ae:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = au
		l = B
		n = c
		o = e
		p = s
		q = 8
		goto a
	}
	goto af
ag:
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = base.B2i32(cv == 0)
	goto ah
ai:
	if aa != 0 {
		aU = aa
		aw = c
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cx
	goto aj
ak:
	m.StepsLeft = b - 1
	cz = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = ab
		l = B
		n = c
		o = e
		p = s
		q = 9
		goto a
	}
	av = cz
	goto al
am:
	cC = 20090600
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cD - av
	cE = 20090636
	cF = *(*int32)(unsafe.Add(a, _consts[15]))
	aS = cF - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = aS
	aT = aS
	goto an
ap:
	cH = *(*int32)(unsafe.Add(a, _consts[16]))
	ac = cH
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = ac
		l = B
		n = aw
		o = e
		p = s
		q = 10
		goto a
	}
	goto as
at:
	if H != 0 {
		ay = ad
		ah = H
		ai = ae
		az = af
		aA = ag
		goto h
	}
	ax = 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if cL == ax {
		a5 = ax
		goto ax
	}
	aV = ax
	goto au
av:
	aB = 0
	cN = m.G1
	if cN == 2 {
		goto aJ
	}
	h = d
	aj = ah
aK:
	cU = m.G1
	if cU == 2 {
		goto aL
	}
	aX = aB
aM:
	c1 = m.G1
	if c1 == 0 {
		goto aN
	}
	ak = aB
	aY = aB
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aE = aj
aQ:
	c7 = m.G1
	a1 = 0
	if base.B2i32(c7 == a1)|base.B2i32(aX == a1) != 0 {
		goto aR
	}
aS:
	c9 = m.G1
	if c9 == 0 {
		goto aT
	}
	a2 = aE
aU:
	da = m.G1
	if da == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		k = ay
		l = ah
		n = ai
		o = az
		p = aA
		q = 11
		goto a
	}
	a4 = aF
	goto aw
aJ:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	h = cS
	aj = cT
	goto aK
aW:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = h
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aE
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aF = 0
	goto e
aL:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aX = c0
	goto aM
aN:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	ak = c2
	aY = base.B2i32(aj == 3082)
	goto aO
aP:
	if aY|ak&255 == 0 {
		a2 = aj
		goto aU
	}
	c4 = base.B2i32(ak&255 == 0)
	if ak&255 == 0 {
		aD = c4
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if aZ != 0 {
		aD = aZ
		goto i
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = al
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(al)
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+328))
	a0 = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = a0
	if a0 == al {
		goto aX
	}
	aC = al
aY:
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(aC)
	aD = aC
i:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 7
	aE = aD
	goto aQ
aX:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+334)))
	aC = c6
	goto aY
aR:
	m.StepsLeft = b - 1
	Fn2242(m, h, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aW
	}
	goto aS
aT:
	aF = 7
	goto e
aV:
	db = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aF = a2 & db
	goto e
ay:
	m.StepsLeft = b
	return a5
}
func Fn2693(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, bp, bq, br, bs, bt, s, bu, bv, bw, bx, by, bz, b, ay, az int32
	var C, aA, x, bA, bB, bC, bD, bE, bF, bG, e, bH, bI, aB, aC, D int32
	var n, d, bJ, aD, aE, bK, o, E, bL, y, aF, bM, aG, bN, aH, bO int32
	var bP, bQ, aI, aJ, af, ag, ah, bR, ai, aj, F, bS, G, z, aK, aL int32
	var bT, bU, aM, bV, p, H, bW, A, bX, bY, aN, bZ, aO, b0, b1, b2 int32
	var aP, ak, aQ, al, b3, I, am, aR, aS, aT, an, ao, ap, b4, aU, aV int32
	var aq, aW, J, b5, aX, b6, aY, K, L, N, b7, b8, aZ, t, u, b9 int32
	var ca, O, cb, cc, P, cd, ce, cf, ar, cg, ch, a0, ci, cj, a1, a2 int32
	var a3, a4, as, ck, cl, Q, cm, cn, co, cp, a5, a6, a7, cq, cr, R int32
	var a8, a9, cs, ct, cu, S, T, U, cv, cw, cx, V, cy, cz, cA, ba int32
	var bb, bc, bd, v, be, W, X, cB, cC, bf, bg, cD, Y, cE, cF, cG int32
	var f, at, Z, aa, cH, au, cI, cJ, cK, cL, cM, ab, cN, cO, ac, cP int32
	var ad, ae, cQ, cR, cS, B, bh, cT, cU, cV, bi, cW, bj, bk, av, aw int32
	var cX, cY, cZ, ax, c0, bl, bm, c1, c2, bn, c3, bo, q, c4, g, h int32
	var i, j, k, l, c5, c6, c7, c8, c9, da, w, db, dc, dd int32
	_, _ = ch, ci
	r = 0
	bp = m.G1
	if bp == 2 {
		goto d
	}
	b = l0
	ay = r
	az = r
	C = r
	aA = r
	x = r
e:
	bA = m.G1
	if bA == 2 {
		goto f
	}
	e = r
g:
	bH = m.G1
	if bH == 0 {
		goto h
	}
	D = ay
	n = az
	d = aA
i:
	bJ = m.G1
	if bJ == 0 {
		goto j
	}
	o = D
	E = C
k:
	bL = m.G1
	if bL|E == 0 {
		goto l
	}
	bN = m.G1
	aH = 0
	if base.B2i32(bN == aH)|base.B2i32(e == aH) != 0 {
		goto m
	}
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	aI = n
p:
	aJ = o
	af = aI
	ag = E
	ah = x
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	aj = aJ
	F = af
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	G = ah
u:
	z = aj
	aK = F
	aL = ag
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = m.G1
	if bT == 0 {
		goto w
	}
	p = aK
	H = aL
x:
	bW = m.G1
	if bW|H == 0 {
		goto y
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	aP = z
C:
	ak = aP
	aQ = p
	al = H
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	aR = ak
	aS = aQ
F:
	aT = aR
	an = aS
	ao = al
	ap = G
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	aV = aT
	aq = an
	aW = ao
	J = ap
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	K = aV
	L = aq
	N = aW
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	t = L
	u = N
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	O = K
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	P = O
Q:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	ar = P
S:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	a2 = ar
	a3 = u
U:
	a4 = a2
	as = a3
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	Q = a4
X:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto Y
	}
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	a5 = Q
ab:
	a6 = a5
	a7 = as
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
ae:
	R = a6
	a8 = t
	a9 = a7
af:
	cs = m.G1
	if cs == 0 {
		goto ag
	}
	S = a8
	T = a9
	U = J
ah:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 4) != 0 {
		goto ai
	}
	V = S
aj:
	cy = m.G1
	if cy == 0 {
		goto ak
	}
	bc = R
	bd = V
al:
	v = bc
	be = bd
	W = T
	X = U
am:
	cB = m.G1
	if cB == 0 {
		goto an
	}
	Y = be
ao:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
aq:
	cG = m.G1
	if cG == 0 {
		q = Y
		goto b
	}
	f = v
	at = Y
	Z = W
	aa = X
c:
	cH = m.G1
	if cH == 0 {
		goto ar
	}
	ab = at
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
	ac = ab
au:
	cP = m.G1
	if cP == 0 {
		goto av
	}
	ad = b
	ae = ac
aw:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
ay:
	cS = m.G1
	if cS == 0 {
		q = ae
		goto b
	}
	B = ad
	bh = ae
az:
	cT = m.G1
	if cT == 0 {
		goto aA
	}
	av = f
	aw = bh
aB:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 7) != 0 {
		goto aC
	}
	ax = aw
aD:
	c0 = m.G1
	if c0 == 0 {
		q = ax
		goto b
	}
	bl = B
	bm = ax
aE:
	c1 = m.G1
	if c1 == 0 {
		goto aF
	}
aG:
	bn = bm
aH:
	c3 = m.G1
	if c3 != 0 {
		goto aI
	}
	bo = 16
aJ:
	q = bo
b:
	c4 = m.G1
	if c4 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+20))
	by = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = bu
	ay = bz
	az = by
	C = bv
	aA = bw
	x = bx
	goto e
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = l
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	m.StepsLeft = c
	return 0
f:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto g
h:
	bI = m.G0
	aB = bI - 32
	m.G0 = aB
	aC = int32(*(*int8)(unsafe.Add(a, uint32(b)+68)))
	D = base.B2i32(aC < 0)
	n = aC
	d = aB
	goto i
j:
	if D != 0 {
		aV = D
		aq = n
		aW = C
		J = x
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		v = aD
		be = n
		W = C
		X = x
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+28)))
	o = aE
	E = base.B2i32(bK&32 == 0)
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aF
	bM = *(*int32)(unsafe.Add(a, uint32(y)+128))
	aG = bM - 1
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = aG
	aJ = aG
	af = n
	ag = y
	ah = aF
	goto q
m:
	m.StepsLeft = c - 1
	Fn2227(m, o)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = b
		h = o
		i = n
		j = E
		k = x
		l = 0
		goto a
	}
	goto n
o:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aI = bQ
	goto p
r:
	ai = af - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ai)
	aj = ai
	F = base.B2i32(ai&255 == 0)
	goto s
t:
	if F != 0 {
		aT = aj
		an = F
		ao = ag
		ap = ah
		goto G
	}
	G = b + 120
	goto u
w:
	bU = *(*int32)(unsafe.Add(a, uint32(G+base.I32_extend8_s(z)<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+28)))
	p = aM
	H = base.B2i32(bV&32 == 0)
	goto x
y:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(A)+128))
	aN = bY - 1
	*(*int32)(unsafe.Add(a, uint32(A)+128)) = aN
	ak = z
	aQ = aN
	al = A
	goto D
z:
	m.StepsLeft = c - 1
	Fn2227(m, p)
	a = m.M
	c = m.StepsLeft
	aO = 1
	b0 = m.G1
	if b0 == aO {
		g = b
		h = z
		i = p
		j = H
		k = G
		l = aO
		goto a
	}
	goto A
B:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aP = b2
	goto C
E:
	I = ak - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(I)
	am = I & 255
	if am != 0 {
		z = I
		aK = am
		aL = al
		goto v
	}
	aR = I
	aS = am
	goto F
H:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	f = aU
	at = an
	Z = ao
	aa = ap
	goto c
J:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		K = aX
		L = aY
		N = base.B2i32(uint32(aY) < 3)
		goto K
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b6)
	bn = aq
	goto aH
L:
	if N != 0 {
		R = K
		a8 = L
		a9 = N
		goto af
	}
	if L != 4 {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
		t = aZ
		u = base.B2i32(aZ == 0)
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = b8
	goto b
N:
	if u != 0 {
		a6 = K
		a7 = u
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	O = base.B2i32(ca == 0)
	goto O
P:
	if O != 0 {
		a4 = O
		as = u
		goto V
	}
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	P = cc
	goto Q
R:
	m.StepsLeft = c - 1
	ce = m.T0[P].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		g = b
		h = P
		i = t
		j = u
		k = J
		l = 2
		goto a
	}
	ar = ce
	goto S
T:
	ch = 20090600
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = a0 - ar
	ci = 20090636
	cj = *(*int32)(unsafe.Add(a, _consts[15]))
	a1 = cj - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a1
	a2 = a1
	a3 = a0
	goto U
W:
	cl = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = cl
	goto X
Y:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = b
		h = Q
		i = t
		j = as
		k = J
		l = 3
		goto a
	}
	goto Z
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = cp
	goto ab
ad:
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto ae
ag:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = cu
	T = b + 116
	U = ct
	goto ah
ai:
	m.StepsLeft = c - 1
	cw = Fn2727(m, S, R, T, U)
	a = m.M
	c = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = b
		h = R
		i = S
		j = T
		k = U
		l = 4
		goto a
	}
	V = cw
	goto aj
ak:
	if V == 0 {
		cA = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cA)
		ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(bb)
		bc = ba
		bd = bb
		goto al
	}
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cz)
	q = V
	goto b
an:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cC != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 79781
	*(*int32)(unsafe.Add(a, uint32(d))) = 16838833
	Y = 11
	goto ao
aL:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cD = base.B2i32(bf == base.B2i32(bg == 0))
	if bf == base.B2i32(bg == 0) {
		f = v
		at = cD
		Z = W
		aa = X
		goto c
	}
	goto aM
ap:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, d)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = b
		h = v
		i = Y
		j = W
		k = X
		l = 5
		goto a
	}
	goto aq
ar:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(b)+70)) = uint16(au)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cJ = cI & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cJ)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if cK == 0 {
		cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		ab = cM
		goto as
	}
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cL)
	q = au
	goto b
at:
	if ab != 0 {
		bl = b
		bm = ab
		goto aE
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = base.B2i32(cO == 1)
	goto au
av:
	if ac != 0 {
		B = b
		bh = ac
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 79793
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16838833
	ad = d + 16
	ae = 11
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, ad)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = ad
		h = f
		i = ae
		j = Z
		k = aa
		l = 6
		goto a
	}
	goto ay
aA:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(cU+cV)+8))
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cW)
	bj = 16711935
	bk = base.I32_rotr(bi&bj, int32(8))
	av = bk | base.I32_rotr(bi, int32(24))&bj
	aw = bk
	goto aB
aC:
	m.StepsLeft = c - 1
	cY = Fn2719(m, B, av)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = B
		h = av
		i = aw
		j = Z
		k = aa
		l = 7
		goto a
	}
	ax = cY
	goto aD
aF:
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(c2)
	goto aG
aI:
	bo = bn
	goto aJ
aK:
	m.G0 = d + 32
	m.StepsLeft = c
	return q
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, ch, ci, cj, ck, cl, b, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, C, D, E, g, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, cN, cO, cP int32
	var cQ, cR, cS, cT, F, cU, cV, a7, G, cW, ab, cX, cY, a8, a9, H int32
	var I, ba, cZ, bb, c0, bc, bd, ac, be, bf, bg, bh, bi, bj, bk, f int32
	var bl, h, bm, bn, bo, J, ad, ae, q, af, ag, K, bp, L, bq, br int32
	var bs, N, bt, bu, bv, ah, bw, bx, by, bz, bA, bB, c1, ai, aj, bC int32
	var c2, O, bD, bE, bF, bG, bH, l, i, P, bI, bJ, y, bK, bL, r int32
	var z, A, B, Q, R, c3, c4, ak, c5, bM, n, s, j, S, c6, al int32
	var bN, T, am, an, c7, bO, c8, c9, o, t, ao, da, ap, bP, U, V int32
	var aq, ar, db, bQ, dc, dd, bR, as, bS, bT, de, bU, bV, bW, W, X int32
	var at, au, df, av, aw, bX, dg, bY, k, u, v, Y, dh, Z, aa, di int32
	var dj, dk, ax, ay, dl, bZ, az, w, dm, b0, b1, b2, b3, b4, b5, b6 int32
	var aA, b7, aB, b8, b9, aC, ca, dn, cb, cc, cd, ce, do, p, dp, dq int32
	var dr, ds, dt, cf, cg, x, du, aD, aE, aF, aG, aH, aI, aJ, dv, dw int32
	var dx, dy, dz, dA, c, dB, dC, dD int32
	d = 0
	ch = m.G1
	if ch == 2 {
		goto e
	}
	C = l0
	D = l1
	E = l2
	g = l3
	aK = d
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	aQ = d
	aR = d
	aS = d
	aT = d
	aU = d
	aV = d
	aW = d
	aX = d
	aY = d
	aZ = d
	a0 = d
	a1 = d
	a2 = d
	a3 = d
	a4 = d
	a5 = d
	a6 = d
f:
	cN = m.G1
	if cN == 2 {
		goto g
	}
	F = d
h:
	cU = m.G1
	if cU == 0 {
		goto i
	}
	bj = aL
	bk = aM
	f = aN
	bl = aO
	h = aP
	bm = aQ
	bn = aR
	bo = aT
	J = aU
	ad = a0
	ae = a1
	q = a2
	af = a4
	ag = a5
	K = a6
j:
	bp = C
	L = D
	bq = aK
	br = bj
	bs = bk
	N = bl
	bt = bm
	bu = bn
	bv = aS
	ah = bo
	bw = aV
	bx = aW
	by = aX
	bz = aY
	bA = aZ
	bB = a3
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c1 = m.G1
	if c1 == 0 {
		goto l
	}
	O = bq
	bD = br
	bE = bs
	bF = bw
	bG = bx
	bH = by
	l = bB
m:
	i = bp
	P = L
	bI = bD
	bJ = bE
	y = bt
	bK = bu
	bL = bv
	r = ah
	z = bF
	A = bG
	B = bH
	Q = bz
	R = bA
n:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c3 = m.G1
	if c3 == 0 {
		goto o
	}
	n = bI
	s = bJ
	j = bK
	S = bL
p:
	c6 = m.G1
	if c6 == 0 {
		goto q
	}
	T = n
	am = s
	an = S
r:
	c7 = m.G1
	bO = 0
	if base.B2i32(c7 == bO)|base.B2i32(F == bO) != 0 {
		goto s
	}
t:
	c9 = m.G1
	if c9 == 0 {
		x = T
		goto a
	}
	o = T
	t = am
	ao = an
c:
	da = m.G1
	if da == 0 {
		goto u
	}
	U = i
	V = o
	aq = t
	ar = ao
v:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(F == 1) != 0 {
		goto w
	}
x:
	dd = m.G1
	if dd == 0 {
		x = V
		goto a
	}
	bR = U
	as = V
	bS = aq
	bT = ar
y:
	de = m.G1
	if de == 0 {
		goto z
	}
	bV = as
	bW = bS
A:
	W = bR
	X = bV
	at = bW
	au = bT
d:
	df = m.G1
	if df == 0 {
		goto B
	}
	k = at
	u = au
	v = Q
	Y = R
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	Z = W
	aa = X
E:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(F == 2) != 0 {
		goto F
	}
G:
	dk = m.G1
	if dk == 0 {
		x = aa
		goto a
	}
	ax = Z
	ay = aa
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	b6 = P
	aA = ay
	b7 = y
	aB = r
	b8 = z
	b9 = A
	aC = B
	ca = Y
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	cb = aA
	cc = b7
	cd = aB
	ce = aC
L:
	do = m.G1
	if do == 0 {
		goto M
	}
	cg = cb
N:
	x = cg
a:
	du = m.G1
	if du == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 108
	cl = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = cm
	D = cn
	E = co
	g = cp
	aK = cM
	aL = cq
	aM = cr
	aN = cs
	aO = ct
	aP = cu
	aQ = cv
	aR = cw
	aS = cx
	aT = cy
	aU = cz
	aV = cA
	aW = cB
	aX = cC
	aY = cD
	aZ = cE
	a0 = cF
	a1 = cG
	a2 = cH
	a3 = cI
	a4 = cJ
	a5 = cK
	a6 = cL
	goto f
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aJ
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = O
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 108
	m.StepsLeft = e
	return 0
g:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	F = cT
	goto h
i:
	cV = m.G0
	a7 = cV - 48
	m.G0 = a7
	G = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	ab = G + cW
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	a8 = cX<<8 | cY
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	H = *(*int32)(unsafe.Add(a, uint32(a9)+40))
	if uint32(a8) <= uint32(H) {
		goto P
	}
	I = 0
Q:
	ba = G + I
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+224))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	bc = H - I
	if bc != 0 {
		goto R
	}
S:
	bd = C + 40
	ac = bd
	be = -1
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bf = be + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = ac + 4
	if bg <= D {
		ac = bh
		be = bf
		goto T
	}
	bi = H + G
	bj = bh
	bk = H
	f = a7
	bl = bf
	h = ab
	bm = bi
	bn = bg
	bo = c0
	J = G
	ad = ba
	ae = bb
	q = bi
	af = bd
	ag = C + 16
	K = D + E
	goto j
P:
	I = a8
	goto Q
R:
	base.MemoryCopy(m, I+bb, ba, bc)
	goto S
l:
	ai = 2
	aj = N << (uint(ai) % 32)
	bC = aj + ag
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	O = af + aj
	bD = aj
	bE = bC
	bF = L << (uint(ai) % 32)
	bG = L << 1
	bH = ah + ai
	l = c2
	goto m
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(z+c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(A+c5))))
	n = ak
	s = ak + bM
	j = bM
	S = base.B2i32(uint32(ak) < uint32(ad))
	goto p
q:
	if S != 0 {
		o = n
		t = s
		ao = S
		goto c
	}
	al = base.B2i32(uint32(q) <= uint32(n))
	if uint32(q) <= uint32(n) {
		o = n
		t = s
		ao = al
		goto c
	}
	bN = base.B2i32(uint32(s) <= uint32(q))
	if uint32(s) <= uint32(q) {
		bR = i
		as = n
		bS = bN
		bT = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 81852
	*(*int32)(unsafe.Add(a, uint32(f))) = 16838833
	T = 11
	am = bN
	an = al
	goto r
s:
	m.StepsLeft = e - 1
	Fn2159(m, 11, 16913728, f)
	a = m.M
	e = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aD = i
		aE = T
		aF = am
		aG = an
		aH = Q
		aI = R
		aJ = 0
		goto b
	}
	goto t
u:
	ap = base.B2i32(uint32(l) <= uint32(o))
	if uint32(l) <= uint32(o) {
		W = i
		X = o
		at = t
		au = ap
		goto d
	}
	bP = base.B2i32(uint32(t) <= uint32(l))
	if uint32(t) <= uint32(l) {
		W = i
		X = o
		at = bP
		au = ap
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 81857
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 16838833
	U = f + 32
	V = 11
	aq = bP
	ar = ap
	goto v
w:
	m.StepsLeft = e - 1
	Fn2159(m, 11, 16913728, U)
	a = m.M
	e = m.StepsLeft
	bQ = 1
	dc = m.G1
	if dc == bQ {
		aD = U
		aE = V
		aF = aq
		aG = ar
		aH = Q
		aI = R
		aJ = bQ
		goto b
	}
	goto x
z:
	bU = as - J
	bV = ae + bU
	bW = bU
	goto A
B:
	av = y - j
	aw = av - J
	bX = 8
	dg = aw<<(uint(bX)%32) | int32(uint32(aw&65280)>>(uint(bX)%32))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dg)
	bY = r + 2
	k = av
	u = bY
	v = aw
	Y = base.B2i32(uint32(bY) <= uint32(av))
	goto C
D:
	if Y != 0 {
		ax = W
		ay = X
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 81863
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16838833
	Z = f + 16
	aa = 11
	goto E
F:
	m.StepsLeft = e - 1
	Fn2159(m, 11, 16913728, Z)
	a = m.M
	e = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aD = Z
		aE = aa
		aF = k
		aG = u
		aH = v
		aI = Y
		aJ = 2
		goto b
	}
	goto G
I:
	bZ = 0
	az = base.B2i32(j == bZ)
	if az == bZ {
		goto U
	}
V:
	w = P + 1
	dm = base.B2i32(K <= w)
	if K <= w {
		cb = dm
		cc = y
		cd = r
		ce = B
		goto L
	}
	b0 = z + 4
	b1 = 2
	b2 = A + b1
	b3 = B + b1
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	b5 = base.B2i32(w < b4)
	if w < b4 {
		i = ax
		P = w
		bI = b5
		bJ = k
		y = k
		bK = j
		bL = u
		r = u
		z = b0
		A = b2
		B = b3
		Q = v
		R = az
		goto n
	}
	b6 = w
	aA = b5
	b7 = k
	aB = u
	b8 = b0
	b9 = b2
	aC = b3
	ca = az
	goto J
U:
	base.MemoryCopy(m, k, ay, j)
	goto V
K:
	bp = ax
	L = b6
	bq = O
	br = aA
	bs = k
	N = N + 1
	bt = k
	bu = j
	bv = u
	ah = aB
	bw = b8
	bx = b9
	by = aC
	bz = v
	bA = ca
	bB = l
	goto k
M:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(h)+1)) = uint16(p)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(v)
	dr = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(dq)
	ds = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+24)))
	if dt&12 == p {
		x = p
		goto a
	}
	cf = cc - j - ce
	if cf == 0 {
		x = p
		goto a
	}
	base.MemoryFill(m, cd+2, int32(0), cf)
	cg = p
	goto N
O:
	m.G0 = f + 48
	m.StepsLeft = e
	return x
}
func Fn2884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, dj, dk, dl, dm, dn, f, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, e, d, aQ, i, j, bn, cd, v, ce int32
	var aj, cf, ak, w, al, z, x, dE, dF, dG, dH, dI, dJ, dK, A, dL int32
	var dM, cg, ch, aR, c, g, dN, ci, am, at, dO, dP, au, dQ, cj, dR int32
	var dS, s, dT, ck, bo, dU, aS, dV, dW, bp, aT, bq, br, cl, aU, aV int32
	var aW, aX, aY, dX, cm, dY, dZ, bs, cn, bt, bu, bv, d0, aZ, co, cp int32
	var cq, cr, cs, ct, an, a0, cu, cv, cw, av, cx, aw, a1, d1, cy, cz int32
	var a2, d2, cA, ax, cB, bw, B, ay, a3, d3, bx, cC, d4, by, d5, d6 int32
	var bz, az, cD, aA, a4, cE, cF, cG, bA, d7, cH, cI, a5, d8, cJ, cK int32
	var cL, cM, d9, ea, bB, bC, bD, cN, eb, ec, cO, cP, cQ, cR, a6, cS int32
	var ed, ee, bE, bF, bG, cT, ef, eg, cU, cV, O, eh, a7, a8, bH, bI int32
	var bJ, bK, bL, bM, ei, ej, ao, aB, ap, aq, ar, ek, a9, cW, cX, cY int32
	var el, cZ, t, P, o, k, p, u, n, q, r, em, en, eo, c0, ep int32
	var bN, c1, ba, eq, c2, bO, bb, er, bP, aC, es, bQ, bR, Q, aD, R int32
	var bc, et, eu, bd, ev, be, bS, ew, c3, bT, c4, c5, bU, c6, bV, bf int32
	var bg, bh, bi, bj, bk, ex, ey, ez, C, y, D, E, F, G, H, I int32
	var J, K, L, N, eA, eB, eC, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, eD, eE, c7, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, eF, eG, bl, eH, eI, eJ, b8, b9, ca, c8, cb, c9, da, db int32
	var dc, dd, cc, de, df, dg, dh, di, eK, as, eL, bm, eM, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, eN, eO int32
	var eP, eQ, eR, eS, h, eT, eU, eV int32
	l = 0
	dj = m.G1
	if dj == 2 {
		goto p
	}
	e = l0
	d = l1
	aQ = l2
	i = l3
	j = l4
	bn = l
	cd = l
	v = l
	ce = l
	aj = l
	cf = l
	ak = l
	w = l
	al = l
	z = l
	x = l
q:
	dE = m.G1
	if dE == 2 {
		goto r
	}
	A = l
s:
	dL = m.G1
	if dL == 0 {
		goto t
	}
	aR = cd
	c = ce
	g = cf
u:
	dN = m.G1
	if dN == 0 {
		goto v
	}
	am = bn
	at = aR
w:
	dO = m.G1
	if dO == 0 {
		goto x
	}
	au = aQ
y:
	dQ = m.G1
	cj = 0
	if base.B2i32(dQ == cj)|base.B2i32(A == cj) != 0 {
		goto z
	}
A:
	dS = m.G1
	if dS == 0 {
		bW = au
		bX = i
		bY = j
		bZ = am
		b0 = at
		b1 = v
		b2 = aj
		b3 = ak
		b4 = w
		b5 = al
		b6 = z
		b7 = x
		goto h
	}
	s = au
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	bo = at
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	aU = am
	aV = bo
	aW = aj
	aX = ak
	aY = al
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
H:
	dZ = m.G1
	if dZ == 0 {
		t = aU
		P = aV
		o = v
		k = aW
		p = aX
		u = w
		n = aY
		q = z
		r = x
		goto i
	}
	bs = aU
	cn = aV
	bt = aW
	bu = aX
	bv = aY
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	cq = cn
	cr = bt
	cs = w
	ct = bv
	an = z
	a0 = x
K:
	cu = bs
	cv = cq
	cw = v
	av = cr
	cx = bu
	aw = cs
	a1 = ct
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	bw = cu
	B = cv
	ay = cw
	a3 = cx
N:
	d3 = m.G1
	if d3 == 0 {
		goto O
	}
	bI = bw
	bJ = B
	bK = av
	bL = a3
	bM = a1
P:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(A == 2) != 0 {
		goto Q
	}
R:
	ao = bI
	aB = bJ
	ap = bK
	aq = bL
	ar = bM
c:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	cX = aB
	cY = aw
T:
	el = m.G1
	if el != 0 {
		goto U
	}
	cZ = base.B2i32(an == 1)
V:
	t = cZ
	P = cX
	o = ay
	k = ap
	p = aq
	u = cY
	n = ar
	q = an
	r = a0
i:
	em = m.G1
	if em == 0 {
		goto W
	}
	bf = s
	bg = i
	bh = j
	bi = t
	bj = P
	bk = u
X:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(A == 3) != 0 {
		goto Y
	}
Z:
	ez = m.G1
	if ez == 0 {
		aE = bf
		aF = bg
		aG = bh
		aH = bi
		aI = bj
		aJ = o
		aK = k
		aL = p
		aM = bk
		aN = n
		aO = q
		aP = r
		goto e
	}
	C = bf
	y = bg
	D = bh
	E = bi
	F = bj
	G = o
	H = k
	I = p
	J = bk
	K = n
	L = q
	N = r
b:
	eA = m.G1
	if eA|y == 0 {
		b8 = e
		b9 = d
		ca = C
		c8 = y
		cb = D
		c9 = E
		da = F
		db = G
		dc = c
		dd = H
		cc = g
		de = I
		df = J
		dg = K
		dh = L
		di = N
		goto aa
	}
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(A == 4) != 0 {
		goto ab
	}
ac:
	bW = C
	bX = y
	bY = D
	bZ = E
	b0 = F
	b1 = G
	b2 = H
	b3 = I
	b4 = J
	b5 = K
	b6 = L
	b7 = N
h:
	eD = m.G1
	if eD == 0 {
		goto ad
	}
	c7 = bW
ae:
	aE = c7
	aF = bX
	aG = bY
	aH = bZ
	aI = b0
	aJ = b1
	aK = b2
	aL = b3
	aM = b4
	aN = b5
	aO = b6
	aP = b7
e:
	eF = m.G1
	if eF == 0 {
		goto af
	}
	bl = e
ag:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(A == 5) != 0 {
		goto ah
	}
ai:
	eJ = m.G1
	if eJ == 0 {
		bm = g
		goto f
	}
	b8 = bl
	b9 = d
	ca = aE
	c8 = aF
	cb = aG
	c9 = aH
	da = aI
	db = aJ
	dc = c
	dd = aK
	cc = g
	de = aL
	df = aM
	dg = aN
	dh = aO
	di = aP
aa:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(A == 6) != 0 {
		goto aj
	}
ak:
	bm = cc
f:
	eM = m.G1
	if eM == 0 {
		goto al
	}
am:
	m.StepsLeft = b
	return
p:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + -64
	dn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	du = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	e = do
	d = dp
	aQ = dq
	i = dr
	j = ds
	bn = dt
	cd = du
	v = dD
	ce = dv
	aj = dw
	cf = dx
	ak = dy
	w = dz
	al = dA
	z = dB
	x = dC
	goto q
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = ai
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = Z
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - -64
	m.StepsLeft = b
	return
r:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	A = dK
	goto s
t:
	dM = m.G0
	cg = dM - 32
	m.G0 = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+268))
	aR = base.B2i32(ch == 0)
	c = ch
	g = cg
	goto u
v:
	if aR != 0 {
		bW = aQ
		bX = i
		bY = j
		bZ = bn
		b0 = aR
		b1 = v
		b2 = aj
		b3 = ak
		b4 = w
		b5 = al
		b6 = z
		b7 = x
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = ci
	at = base.B2i32(ci&4 == 0)
	goto w
x:
	if at != 0 {
		s = aQ
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dP
	au = g + 16
	goto y
z:
	m.StepsLeft = b - 1
	Fn2234(m, e, 16780456, au)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		S = e
		T = d
		U = au
		V = i
		W = j
		X = am
		Y = at
		Z = v
		aa = c
		ab = aj
		ac = g
		ad = ak
		ae = w
		af = al
		ag = z
		ah = x
		ai = 0
		goto a
	}
	goto A
C:
	ck = am | 4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ck
	bo = ck
	goto D
E:
	if d != 0 {
		bs = am
		cn = bo
		bt = aj
		bu = ak
		bv = al
		goto I
	}
	aS = 1
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	bp = dW - aS
	aT = dV + bp*12
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+10)))
	br = bq | aS
	*(*uint16)(unsafe.Add(a, uint32(aT)+10)) = uint16(br)
	cl = base.B2i32(bq&96 == 0)
	if bq&96 == 0 {
		t = aS
		P = cl
		o = v
		k = aT
		p = br
		u = w
		n = bp
		q = z
		r = x
		goto i
	}
	aU = aS
	aV = cl
	aW = aT
	aX = br
	aY = bp
	goto F
G:
	m.StepsLeft = b - 1
	Fn2234(m, e, 16914591, 0)
	a = m.M
	b = m.StepsLeft
	cm = 1
	dY = m.G1
	if dY == cm {
		S = e
		T = d
		U = s
		V = i
		W = j
		X = aU
		Y = aV
		Z = v
		aa = c
		ab = aW
		ac = g
		ad = aX
		ae = w
		af = aY
		ag = z
		ah = x
		ai = cm
		goto a
	}
	goto H
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	co = base.B2i32(aZ <= 0)
	if aZ <= 0 {
		C = s
		y = i
		D = j
		E = bs
		F = co
		G = v
		H = bt
		I = bu
		J = w
		K = bv
		L = aZ
		N = x
		goto b
	}
	cp = 0
	cq = co
	cr = cp
	cs = cp
	ct = -1
	an = aZ
	a0 = d + 8
	goto K
M:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(a0+aw<<4)))
	if cz == cy {
		ax = cy
		goto j
	}
	a2 = cz
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+5)))
	if d2&32 == 0 {
		ax = a2
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cA != 0 {
		a2 = cA
		goto an
	}
	ax = 0
j:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bw = cB
	B = ax
	ay = cB - 114
	a3 = ax
	goto N
O:
	switch ay {
	case 0:
		goto ao
	default:
		bz = bw
		az = a3
	case 4:
		by = a3
		goto k
	}
ap:
	cD = base.B2i32(bz&255 != 60)
	if bz&255 != 60 {
		ao = cD
		aB = B
		ap = av
		aq = az
		ar = a1
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a4 = 0
	if aA == a4 {
		a5 = a4
		goto l
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cE == 0 {
		a5 = a4
		goto l
	}
	cF = cE
	cG = a4
	bA = aA + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(cF&255)+uint32(_consts[34]))))
	cH = d7 + cG
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if cI != 0 {
		cF = cI
		cG = cH
		bA = bA + 1
		goto aq
	}
	a5 = cH
l:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	cJ = a5 & 255
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c+a5&15)+64)))
	cM = cK + cL*12
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+7)))
	if cJ != d9 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(cM)))
	bB = ea
	bC = aA
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD == cN {
		goto as
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[34]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[34]))))
	if eb != ec {
		goto m
	}
at:
	cO = 1
	bB = bB + cO
	bC = bC + cO
	goto ar
k:
	d5 = 60
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bz = d6
	az = by
	goto ap
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	d4 = base.B2i32(cC != 118)
	if cC != 118 {
		ao = d4
		aB = B
		ap = av
		aq = bx
		ar = a1
		goto c
	}
	by = bx
	goto k
au:
	if O < 0 {
		ao = cD
		aB = B
		ap = av
		aq = az
		ar = O
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = eh + O*12
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+10)))
	bH = a8 | 1
	*(*uint16)(unsafe.Add(a, uint32(a7)+10)) = uint16(bH)
	if a8&96 == 0 {
		ao = a8
		aB = bH
		ap = a7
		aq = az
		ar = O
		goto c
	}
	bI = a8
	bJ = bH
	bK = a7
	bL = az
	bM = O
	goto P
g:
	goto au
m:
	cP = 1
	cQ = base.I32_extend16_s(d8)
	if cQ <= cP {
		goto av
	}
	cR = cQ
aw:
	a6 = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = cK + a6*12
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+7)))
	if ed != cJ {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	bE = ee
	bF = aA
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == cT {
		goto az
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[34]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[34]))))
	if ef != eg {
		goto n
	}
aA:
	cU = 1
	bE = bE + cU
	bF = bF + cU
	goto ay
as:
	if bD != 0 {
		goto at
	}
	O = cL
	goto g
av:
	cR = cP
	goto aw
aB:
	O = -1
	goto g
n:
	cV = a6 + 1
	if cV != cR {
		a6 = cV
		goto ax
	}
	goto aB
az:
	if bG != 0 {
		goto aA
	}
	O = a6
	goto g
Q:
	m.StepsLeft = b - 1
	Fn2234(m, e, 16914591, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		S = e
		T = d
		U = s
		V = i
		W = j
		X = bI
		Y = bJ
		Z = ay
		aa = c
		ab = bK
		ac = g
		ad = bL
		ae = aw
		af = bM
		ag = an
		ah = a0
		ai = 2
		goto a
	}
	goto R
S:
	a9 = aw + 1
	cW = base.B2i32(an != a9)
	if an != a9 {
		cu = ao
		cv = cW
		cw = ay
		av = ap
		cx = aq
		aw = a9
		a1 = ar
		goto L
	}
	cX = cW
	cY = a9
	goto T
U:
	cZ = ao
	goto V
W:
	if t == 0 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	if k == 0 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	if j == 1 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if en&-16 != 64 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	eo = base.B2i32(d == 0)
	if d == 0 {
		Q = eo
		aD = t
		R = u
		goto d
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	ep = base.B2i32(uint32(c0) < 2)
	if uint32(c0) < 2 {
		Q = ep
		aD = t
		R = u
		goto d
	}
	bN = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c1 == bN {
		bO = bN
		goto o
	}
	ba = c1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+5)))
	if eq&32 == 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if c2 != 0 {
		ba = c2
		goto aC
	}
	bO = bN
o:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+300))
	er = base.B2i32(bb == 0)
	if bb == 0 {
		Q = er
		aD = bb
		R = u
		goto d
	}
	bP = c + 32
	aC = bb
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = base.B2i32(bO != es)
	if bQ == 0 {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if bR != 0 {
		aC = bR
		goto aE
	}
	Q = bQ
	aD = bR
	R = bP
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(n)
	bc = i << 3
	et = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bc | et
	if d == 0 {
		bm = g
		goto f
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(e)+240)) = uint8(eu)
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ev = base.B2i32(bd <= 0)
	if bd <= 0 {
		aE = ev
		aF = bc
		aG = Q
		aH = aD
		aI = bd
		aJ = o
		aK = k
		aL = p
		aM = R
		aN = n
		aO = q
		aP = r
		goto e
	}
	be = d + 16
	bS = bd
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(be+1))))
	if ew&32 == 0 {
		goto aH
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bU == 3 {
		goto aI
	}
	c6 = 16916934
aJ:
	if bU != 0 {
		goto aK
	}
	bV = 16916847
aL:
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	bf = bV
	bg = bc
	bh = Q
	bi = bU
	bj = bS
	bk = R
	goto X
aD:
	bO = ba
	goto o
aF:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bP
	Q = bQ
	aD = aC
	R = bP
	goto d
aH:
	c3 = be + 16
	bT = bS - 1
	c4 = 0
	c5 = base.B2i32(bT == c4)
	if c5 == c4 {
		be = c3
		bS = bT
		goto aG
	}
	aE = c5
	aF = bc
	aG = Q
	aH = c3
	aI = bT
	aJ = o
	aK = k
	aL = p
	aM = R
	aN = n
	aO = q
	aP = r
	goto e
aI:
	c6 = 16916847
	goto aJ
aK:
	bV = c6
	goto aL
Y:
	m.StepsLeft = b - 1
	Fn2234(m, e, 16815052, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		S = e
		T = d
		U = bf
		V = bg
		W = bh
		X = bi
		Y = bj
		Z = o
		aa = c
		ab = k
		ac = g
		ad = p
		ae = bk
		af = n
		ag = q
		ah = r
		ai = 3
		goto a
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn2234(m, e, 16914643, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		S = e
		T = d
		U = C
		V = y
		W = D
		X = E
		Y = F
		Z = G
		aa = c
		ab = H
		ac = g
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = 4
		goto a
	}
	goto ac
ad:
	eE = base.B2i32(d == 0)
	if d == 0 {
		bm = g
		goto f
	}
	c7 = eE
	goto ae
af:
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = eG
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2411(m, bl, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		S = bl
		T = d
		U = aE
		V = aF
		W = aG
		X = aH
		Y = aI
		Z = aJ
		aa = c
		ab = aK
		ac = g
		ad = aL
		ae = aM
		af = aN
		ag = aO
		ah = aP
		ai = 5
		goto a
	}
	goto ai
aj:
	as = 0
	m.StepsLeft = b - 1
	Fn2885(m, b8, as, as, as, b9, ca, as, as, cb, as, 2)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		S = b8
		T = b9
		U = ca
		V = c8
		W = cb
		X = c9
		Y = da
		Z = db
		aa = dc
		ab = dd
		ac = cc
		ad = de
		ae = df
		af = dg
		ag = dh
		ah = di
		ai = 6
		goto a
	}
	goto ak
al:
	m.G0 = bm + 32
	goto am
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, e, E, w, aa, ab, ac, ad, i, ae, az, af, aA int32
	var F, bh, bi, bj, bk, bl, bm, bn, j, bo, bp, aB, bq, N, G, br int32
	var aC, bs, bt, g, aD, bu, b, bv, bw, O, bx, by, aE, bz, d, bA int32
	var aF, bB, bC, bD, P, bE, aG, bF, bG, bH, bI, bJ, ag, bK, bL, bM int32
	var Q, H, ah, bN, bO, bP, bQ, bR, bS, bT, ai, bU, aH, bV, bW, l int32
	var bX, bY, aI, bZ, b0, b1, b2, aJ, aK, b3, b4, b5, b6, b7, b8, aj int32
	var b9, ca, cb, ak, cc, aL, al, x, cd, ce, cf, cg, am, an, ch, aM int32
	var I, J, ci, aN, cj, ck, cl, ao, cm, R, cn, co, S, cp, cq, T int32
	var cr, cs, ct, A, cu, cv, cw, U, y, cx, cy, cz, v, cA, cB, V int32
	var cC, cD, cE, ap, cF, cG, cH, aq, cI, cJ, cK, ar, cL, aO, as, at int32
	var cM, cN, W, cO, cP, cQ, aP, X, Y, Z, cR, au, k, av, cS, K int32
	var B, L, cT, aQ, aR, cU, aw, ax, cV, ay, cW, cX, cY, aS, aT, cZ int32
	var n, o, p, q, r, s, t, u, c0, c1, c2, c3, c4, c5, h, c6 int32
	var c7, c8 int32
	var C, aU, aV, aW, aX, z, aY int64
	_, _ = cG, cJ
	D = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	e = l0
	E = l1
	w = l2
	aa = l3
	ab = l4
	ac = l5
	ad = l6
	i = l7
	ae = l8
	az = D
	af = D
	aA = D
	F = D
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	j = D
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	N = az
	G = aA
m:
	br = m.G1
	aC = 0
	if base.B2i32(br == aC)|base.B2i32(j == aC) != 0 {
		goto n
	}
	g = af
o:
	if g != 0 {
		goto p
	}
	aD = G + 12
q:
	bu = m.G1
	if bu != 0 {
		goto r
	}
	b = aD
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	O = E
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	d = O
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	P = F
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aL = d
A:
	al = aL
	x = P
B:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	an = al
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	I = an
	J = w
F:
	ci = m.G1
	if I != 0 {
		goto G
	}
	aN = 1
H:
	if aN != 0 {
		goto I
	}
	R = J
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	S = I
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	T = S
N:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	A = T
P:
	cu = m.G1
	if cu == 0 {
		goto Q
	}
	U = R
	y = i
R:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	v = A
T:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	V = U
V:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
	ap = V
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	aO = v
	as = ap
	at = y
Z:
	cM = m.G1
	if cM == 0 {
		goto aa
	}
	W = aO
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	aP = as
ad:
	X = W
	Y = aP
	Z = at
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
	au = X
	k = Y
	av = Z
e:
	cS = m.G1
	if cS == 0 {
		goto ag
	}
ah:
	K = au
	B = k
	L = av
b:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	aw = e
	ax = K
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
	ay = ax
al:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
an:
	cY = m.G1
	if cY != 0 {
		goto ao
	}
	aS = 0
ap:
	aT = aS
aq:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 52
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	be = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a4
	E = bg
	w = a5
	aa = a6
	ab = a7
	ac = a8
	ad = a9
	i = ba
	ae = bb
	az = bc
	af = bd
	aA = be
	F = bf
	goto i
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = u
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 52
	m.StepsLeft = c
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	j = bn
	goto k
l:
	bp = m.G0
	aB = bp - 80
	m.G0 = aB
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	N = bq
	G = aB
	goto m
n:
	m.StepsLeft = c - 1
	bs = Fn2190(m, N, 68)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = e
		o = E
		p = w
		q = i
		r = N
		s = af
		t = F
		u = 0
		goto a
	}
	g = bs
	goto o
p:
	aD = g
	goto q
r:
	b = N
	goto s
t:
	if E != 0 {
		al = E
		x = F
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	O = bw
	goto u
v:
	m.StepsLeft = c - 1
	by = Fn2190(m, O, 53)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bz = m.G1
	if bz == aE {
		n = e
		o = O
		p = w
		q = i
		r = b
		s = g
		t = F
		u = aE
		goto a
	}
	d = by
	goto w
x:
	if d != 0 {
		goto as
	}
at:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bD
	goto y
as:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(aF)
	bB = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(bB)
	bC = 180
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	goto at
z:
	aG = 0
	bF = m.G1
	if bF == 2 {
		goto au
	}
	Q = P
	H = d
	ah = aG
av:
	bN = m.G1
	if bN == 2 {
		goto aw
	}
	ai = aG
ax:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(ai == aH) != 0 {
		goto ay
	}
	l = ah
az:
	bX = m.G1
	if bX == 0 {
		goto aA
	}
aB:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(ai == 1) != 0 {
		goto aC
	}
aD:
	b0 = m.G1
	if b0 == 0 {
		goto aE
	}
aF:
	b1 = m.G1
	if b1 == 0 {
		goto aG
	}
f:
	b2 = m.G1
	if b2 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		n = e
		o = d
		p = w
		q = i
		r = b
		s = g
		t = P
		u = 2
		goto a
	}
	aL = ak
	goto A
au:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ag)))
	bL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Q = bK
	H = bM
	ah = bL
	goto av
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = Q
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aJ
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ak = 0
	goto c
aw:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ai = bT
	goto ax
ay:
	m.StepsLeft = c - 1
	bV = Fn2190(m, Q, 72)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aJ = ah
		aK = 0
		goto g
	}
	l = bV
	goto az
aA:
	if l != 0 {
		goto aF
	}
	if H == 0 {
		goto f
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn2166(m, Q, H)
	a = m.M
	c = m.StepsLeft
	aI = 1
	bZ = m.G1
	if bZ == aI {
		aJ = l
		aK = aI
		goto g
	}
	goto aD
aE:
	ak = l
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	goto f
aH:
	ak = l
	goto c
C:
	ce = 139
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(e)+100))
	am = cg + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	an = am
	goto D
E:
	if w != 0 {
		K = an
		B = w
		L = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	I = base.B2i32(aM == 0)
	J = aM
	goto F
G:
	aN = ci
	goto H
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 3) != 0 {
		goto aI
	}
	ao = J
aJ:
	cm = m.G1
	if cm == 0 {
		X = I
		Y = ao
		Z = i
		goto ae
	}
	R = ao
	goto J
aI:
	m.StepsLeft = c - 1
	ck = Fn2190(m, J, 56)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		n = e
		o = I
		p = J
		q = i
		r = b
		s = g
		t = x
		u = 3
		goto a
	}
	ao = ck
	goto aJ
K:
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	S = base.B2i32(co == 0)
	goto L
M:
	if S != 0 {
		aO = S
		as = R
		at = i
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, _consts[26]))
	T = cq
	goto N
O:
	m.StepsLeft = c - 1
	cs = m.T0[T].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = e
		o = T
		p = R
		q = i
		r = b
		s = g
		t = x
		u = 4
		goto a
	}
	A = cs
	goto P
Q:
	cv = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(cv) <= 55 {
		goto aK
	}
aL:
	aU = *(*int64)(unsafe.Add(a, _consts[28]))
	if aU <= 0 {
		goto d
	}
	aV = base.I64_extend_i32_s(A)
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if aU-aV <= aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
d:
	cw = *(*int32)(unsafe.Add(a, _consts[30]))
	U = 0
	y = cw
	goto R
aK:
	*(*int32)(unsafe.Add(a, _consts[27])) = 56
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[29])) = 1
	aX = *(*int64)(unsafe.Add(a, _consts[31]))
	if aX == 0 {
		goto d
	}
	if aW < aX-aV {
		goto d
	}
	K = A
	B = 0
	L = i
	goto b
S:
	m.StepsLeft = c - 1
	cy = m.T0[y].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = e
		o = A
		p = U
		q = y
		r = b
		s = g
		t = x
		u = 5
		goto a
	}
	v = cy
	goto T
U:
	if v == 0 {
		K = v
		B = U
		L = y
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[13]))
	V = cB
	goto V
W:
	m.StepsLeft = c - 1
	cD = m.T0[V].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = e
		o = v
		p = V
		q = y
		r = b
		s = g
		t = x
		u = 6
		goto a
	}
	ap = cD
	goto X
Y:
	cG = 20090600
	cH = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = cH + ap
	*(*int32)(unsafe.Add(a, _consts[14])) = aq
	cI = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(cI) < uint32(aq) {
		goto aN
	}
aO:
	cJ = 20090636
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = cK + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ar
	cL = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(cL) < uint32(ar) {
		goto aP
	}
aQ:
	au = v
	k = v
	av = y
	goto e
aN:
	*(*int32)(unsafe.Add(a, _consts[32])) = aq
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[33])) = ar
	goto aQ
aa:
	cN = *(*int32)(unsafe.Add(a, _consts[30]))
	W = cN
	goto ab
ac:
	m.StepsLeft = c - 1
	cP = m.T0[W].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = e
		o = W
		p = as
		q = at
		r = b
		s = g
		t = x
		u = 7
		goto a
	}
	aP = cP
	goto ad
af:
	if Y != 0 {
		au = X
		k = Y
		av = Z
		goto e
	}
	K = X
	B = 0
	L = Z
	goto b
ag:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(k))) = z
	goto ah
ai:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+83)))
	aw = aR
	ax = base.B2i32(cU == aQ)
	goto aj
ak:
	if ax != 0 {
		aT = g
		goto aq
	}
	ay = base.B2i32(b != G+12)
	goto al
am:
	m.StepsLeft = c - 1
	Fn2755(m, aw, b, ay)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = aw
		o = ay
		p = B
		q = L
		r = b
		s = g
		t = x
		u = 8
		goto a
	}
	goto an
ao:
	aS = g
	goto ap
ar:
	m.G0 = G + 80
	m.StepsLeft = c
	return aT
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bv, bw, bx, by, bz, h, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var v, f, y, d, c, aO, aP, aq, aQ, bJ, bK, bL, bM, bN, bO, bP int32
	var g, bQ, bR, bS, w, W, i, bT, aR, X, Y, bU, aS, bV, H, bW int32
	var aT, aU, Z, aa, bX, aV, aW, bY, bZ, aX, b0, b1, aY, ar, b2, aZ int32
	var a0, ab, I, b3, b4, b5, as, b6, a1, ac, b7, b8, A, b9, ca, ad int32
	var cb, cc, cd, B, ce, cf, cg, ae, af, ch, ci, cj, t, ck, a2, cl int32
	var ag, at, cm, cn, co, au, cp, cq, cr, av, cs, ct, cu, C, a3, a4 int32
	var aw, a5, ax, cv, cw, ah, cx, cy, cz, a6, ay, J, a7, cA, a8, a9 int32
	var ai, e, aj, cB, cC, ba, cD, cE, az, cF, bb, bc, bd, aA, aB, aC int32
	var cG, cH, be, bf, aD, aE, bg, bh, bi, cI, D, ak, aF, al, cJ, cK int32
	var cL, x, cM, bj, aG, bk, aH, cN, cO, bl, aI, K, L, cP, bm, aJ int32
	var aK, am, cQ, bn, N, O, bo, bp, bq, P, Q, R, E, S, T, cR int32
	var cS, cT, j, k, l, n, o, p, q, cU, cV, cW, cX, cY, cZ, r int32
	var c0, c1, c2 int32
	var c3, u, aL, br, F, bs, an, z, aM, aN, ao, U, bt, bu, ap, V int64
	var s int64
	_, _ = cq, ct
	G = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	v = l0
	f = l1
	y = l2
	d = l3
	c = l4
	aO = G
	aP = G
	aq = G
	aQ = G
	u = 0
i:
	bJ = m.G1
	if bJ == 2 {
		goto j
	}
	g = G
k:
	bQ = m.G1
	if bQ == 0 {
		goto l
	}
	w = aO
	W = aP
	i = aQ
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	X = W
	Y = aq
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	Z = X
	aa = Y
q:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(g == aV) != 0 {
		goto r
	}
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	aY = Z
	ar = aa
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	a0 = aY
y:
	ab = a0
	I = ar
e:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	as = ab
A:
	b6 = m.G1
	if b6 == 0 {
		ay = w
		J = as
		a7 = I
		aN = u
		goto B
	}
	a1 = as
	ac = I
C:
	b7 = m.G1
	if b7 == 0 {
		goto D
	}
	A = a1
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	ad = w
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	B = ac
I:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	ae = ad
	af = A
	z = u
K:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	t = af
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	ag = ae
	at = B
O:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	au = ag
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	aw = au
	a5 = t
	ax = at
	aM = z
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	ah = a5
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	a6 = ah
W:
	ay = aw
	J = a6
	a7 = ax
	aN = aM
B:
	cA = m.G1
	if cA == 0 {
		goto X
	}
	a9 = a7
Y:
	ai = ay
	e = J
	aj = a9
	ao = aN
f:
	cB = m.G1
	if cB == 0 {
		goto Z
	}
aa:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	az = ai
ac:
	cF = m.G1
	if cF == 0 {
		goto ad
	}
	D = f
	ak = d
	aF = az
	al = aj
	ap = ao
ae:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(g == 8) != 0 {
		goto af
	}
	x = c
ag:
	cM = m.G1
	if cM == 0 {
		goto ah
	}
	bo = D
	bp = ak
	bq = aF
ai:
	P = bo
	Q = bp
	R = x
	E = bq
	S = e
	T = al
	V = ap
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bA
	f = bI
	y = bB
	d = bC
	c = bD
	aO = bE
	aP = bF
	aq = bG
	aQ = bH
	u = c3
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = q
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = s
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 44
	m.StepsLeft = b
	return 0
j:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	g = bP
	goto k
l:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+40))
	w = 0
	W = bS
	i = bR
	goto m
n:
	if W != 0 {
		P = f
		Q = d
		R = c
		E = w
		S = W
		T = aq
		V = u
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)+276))
	X = base.B2i32(aR == 0)
	Y = aR
	goto o
p:
	if X != 0 {
		aY = X
		ar = Y
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	bW = base.B2i32(aS == H)
	if aS == H {
		ab = bW
		I = H
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)+52))
	aU = base.B2i32(aT == 0)
	if aT == 0 {
		ab = aU
		I = H
		goto e
	}
	Z = aU
	aa = H
	goto q
r:
	aW = 0
	m.StepsLeft = b - 1
	Fn2234(m, v, 16805121, aW)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = f
		k = d
		l = c
		n = w
		o = Z
		p = aa
		s = u
		q = aW
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2754(m, i, y)
	a = m.M
	b = m.StepsLeft
	aX = 1
	b0 = m.G1
	if b0 == aX {
		j = f
		k = d
		l = c
		n = w
		o = Z
		p = aa
		s = u
		q = aX
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 0
x:
	aZ = base.B2i32(i == 0)
	if i == 0 {
		a1 = aZ
		ac = ar
		goto C
	}
	a0 = aZ
	goto y
z:
	m.StepsLeft = b - 1
	b4 = Fn2190(m, i, 44)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = f
		k = d
		l = c
		n = w
		o = ab
		p = I
		s = u
		q = 2
		goto a
	}
	as = b4
	goto A
D:
	b8 = *(*int32)(unsafe.Add(a, _consts[12]))
	A = base.B2i32(b8 == 0)
	goto E
F:
	if A != 0 {
		aw = w
		a5 = A
		ax = ac
		aM = u
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = ca
	goto G
H:
	m.StepsLeft = b - 1
	cc = m.T0[ad].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = f
		k = d
		l = c
		n = ad
		o = A
		p = ac
		s = u
		q = 3
		goto a
	}
	B = cc
	goto I
J:
	cf = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(cf) <= 43 {
		goto am
	}
an:
	aL = *(*int64)(unsafe.Add(a, _consts[28]))
	if aL <= 0 {
		an = aL
		goto d
	}
	br = base.I64_extend_i32_s(B)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if aL-br <= F {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	an = F
d:
	cg = *(*int32)(unsafe.Add(a, _consts[30]))
	ae = 0
	af = cg
	z = an
	goto K
am:
	*(*int32)(unsafe.Add(a, _consts[27])) = 44
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[29])) = 1
	bs = *(*int64)(unsafe.Add(a, _consts[31]))
	if bs == 0 {
		an = F
		goto d
	}
	if F < bs-br {
		an = F
		goto d
	}
	P = f
	Q = d
	R = c
	E = 0
	S = A
	T = B
	V = F
	goto b
L:
	m.StepsLeft = b - 1
	ci = m.T0[af].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = f
		k = d
		l = c
		n = ae
		o = af
		p = B
		s = z
		q = 4
		goto a
	}
	t = ci
	goto M
N:
	a2 = base.B2i32(t == 0)
	if t == 0 {
		P = f
		Q = d
		R = c
		E = ae
		S = t
		T = a2
		V = z
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = cl
	at = a2
	goto O
P:
	m.StepsLeft = b - 1
	cn = m.T0[ag].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = f
		k = d
		l = c
		n = ag
		o = t
		p = at
		s = z
		q = 5
		goto a
	}
	au = cn
	goto Q
R:
	cq = 20090600
	cr = *(*int32)(unsafe.Add(a, _consts[14]))
	av = cr + au
	*(*int32)(unsafe.Add(a, _consts[14])) = av
	cs = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(cs) < uint32(av) {
		goto ap
	}
aq:
	ct = 20090636
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	C = cu + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = C
	a3 = *(*int32)(unsafe.Add(a, _consts[33]))
	a4 = base.B2i32(uint32(C) <= uint32(a3))
	if uint32(C) <= uint32(a3) {
		ai = C
		e = t
		aj = a4
		ao = z
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = C
	ai = C
	e = t
	aj = a4
	ao = z
	goto f
ap:
	*(*int32)(unsafe.Add(a, _consts[32])) = av
	goto aq
T:
	cw = *(*int32)(unsafe.Add(a, _consts[30]))
	ah = cw
	goto U
V:
	m.StepsLeft = b - 1
	cy = m.T0[ah].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		j = f
		k = d
		l = c
		n = aw
		o = ah
		p = ax
		s = aM
		q = 6
		goto a
	}
	a6 = cy
	goto W
X:
	a8 = base.B2i32(J == 0)
	if J == 0 {
		P = f
		Q = d
		R = c
		E = ay
		S = J
		T = a8
		V = aN
		goto b
	}
	a9 = a8
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	goto aa
ab:
	ba = 1
	m.StepsLeft = b - 1
	cD = Fn3166(m, i, y, ba)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == ba {
		j = f
		k = d
		l = c
		n = ai
		o = e
		p = aj
		s = ao
		q = 7
		goto a
	}
	az = cD
	goto ac
ad:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	bb = 1
	bc = c - d + bb
	bd = d - bb
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = bc - aA
	aC = bd + aA
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[35]))))
	if cH&aA != 0 {
		bc = aB
		bd = aC
		goto ar
	}
	be = 1
	bf = aB + be
	aD = c - be
	bt = base.I64_extend_i32_s(aB) + 2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = bt - 1
	aE = 1
	bg = bf - aE
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bi = aD - aE
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[35]))))
	if cI&aE != 0 {
		bf = bg
		aD = bi
		bt = bu
		goto as
	}
	D = bg
	ak = bh
	aF = bi
	al = aC
	ap = bu
	goto ae
af:
	m.StepsLeft = b - 1
	cK = Fn2190(m, i, ap)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		j = D
		k = ak
		l = c
		n = aF
		o = e
		p = al
		s = ap
		q = 8
		goto a
	}
	x = cK
	goto ag
ah:
	if x == 0 {
		K = ak
		goto g
	}
	if D != 0 {
		goto at
	}
au:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(D+x))) = uint8(bj)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aG == bj {
		K = aG
		goto g
	}
	bk = aG
	aH = x
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bk&255)+uint32(_consts[35]))))
	if cN&1 != 0 {
		goto aw
	}
ax:
	bl = aH + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if aI != 0 {
		bk = aI
		aH = bl
		goto av
	}
	K = aI
g:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		N = L
		O = K
		goto c
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+242)))
	if uint32(cP) < 2 {
		N = L
		O = K
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+300))
	if bm == 0 {
		N = L
		O = K
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	am = bm
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ == aJ {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bn != 0 {
		am = bn
		goto ay
	}
	N = aK
	O = aJ
c:
	bo = N
	bp = O
	bq = e
	goto ai
at:
	base.MemoryCopy(m, x, al, D)
	goto au
aw:
	cO = 32
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cO)
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(am))) = aK
	N = aK
	O = aJ
	goto c
aj:
	m.StepsLeft = b - 1
	Fn2754(m, i, y)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = P
		k = Q
		l = R
		n = E
		o = S
		p = T
		s = V
		q = 9
		goto a
	}
	goto ak
al:
	m.StepsLeft = b
	return E
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c0, c1, c2, c3, c4, c, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, K, f, l, L, aN, bn, aO, aP, aQ, aR, aS, bo, dh int32
	var di, dj, dk, dl, dm, dn, n, do, dp, dq, ap, aT, dr, bp, bq, br int32
	var ad, bs, aq, bt, bu, ae, ds, bv, bw, o, ar, k, dt, aU, du, dv int32
	var dw, bx, dx, by, bz, aV, aW, aX, dy, bA, dz, dA, dB, dC, dD, bB int32
	var dE, dF, as, at, dG, dH, dI, dJ, dK, dL, dM, dN, bC, dO, dP, bD int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, bE, dY, dZ, d0, aY, d1, bF, af int32
	var S, d2, bG, au, av, N, d3, bH, aZ, bI, a0, d4, d5, bJ, bK, a1 int32
	var t, u, v, O, w, d6, aw, d7, d8, ax, d9, a2, ea, eb, bL, ec int32
	var p, ed, ee, ag, ef, bM, eg, eh, ei, ay, ej, bN, a3, ek, el, em int32
	var en, P, eo, ep, bO, az, aA, eq, bP, er, es, et, eu, ev, bQ, ew int32
	var ex, T, a4, ey, ez, eA, eB, eC, eD, eE, a5, eF, eG, bR, eH, ah int32
	var bS, bT, eI, bU, eJ, eK, eL, eM, eN, a6, eO, bV, eP, h, a7, eQ int32
	var eR, eS, eT, bW, eU, bX, a8, eV, bY, eW, eX, bZ, b0, ai, eY, b1 int32
	var b2, b3, b4, eZ, e0, e1, e2, e3, e4, b5, e5, e6, e7, e8, e9, b6 int32
	var U, fa, b7, aj, Q, b8, b9, ca, q, ak, fb, cb, cc, e, aB, r int32
	var fc, a9, fd, fe, ff, cd, fg, ce, cf, ba, bb, bc, fh, fi, fj, fk int32
	var fl, fm, cg, fn, fo, aC, aD, fp, fq, fr, fs, ft, fu, fv, fw, ch int32
	var fx, fy, ci, fz, fA, fB, fC, fD, fE, fF, fG, cj, fH, fI, fJ, bd int32
	var fK, be, fL, aE, ck, cl, cm, i, j, al, fM, cn, co, aF, aG, fN int32
	var cp, cq, fO, bf, bg, bh, bi, fP, cr, fQ, fR, cs, ct, bj, V, fS int32
	var fT, cu, cv, cw, cx, cy, cz, W, X, Y, Z, aa, fU, cA, bk, cB int32
	var cC, cD, cE, cF, cG, cH, cI, aH, cJ, fV, fW, fX, fY, x, y, z int32
	var A, B, C, D, E, F, G, fZ, f0, f1, f2, f3, f4, d, f5, f6 int32
	var f7 int32
	var cK, f8, f9, cL, bl, cM, am, cN, cO, aI, cP, cQ, cR, an, aJ, cS int64
	var cT, cU, H, bm, cV, R, ab, aK, cW, cX, ao, g, aL, cY, ac, aM int64
	var cZ, I, J int64
	s = 0
	cK = 0
	c0 = m.G1
	if c0 == 2 {
		goto n
	}
	K = l0
	f = l1
	l = l2
	L = l3
	aN = l4
	bn = s
	cL = cK
	aO = s
	aP = s
	aQ = s
	aR = s
	aS = s
	bl = cK
	bo = s
o:
	dh = m.G1
	if dh == 2 {
		goto p
	}
	n = s
q:
	do = m.G1
	if do == 0 {
		goto r
	}
	ap = bn
	aT = bo
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	bp = ap
	cM = cL
	bq = aP
	br = aS
u:
	ad = bp
	am = cM
	bs = aO
	aq = bq
	bt = aQ
	bu = aR
	ae = br
	cN = bl
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto w
	}
	o = bs
	ar = bt
	k = bu
	aI = cN
x:
	dt = m.G1
	if dt == 0 {
		goto y
	}
	aU = ar
z:
	du = m.G1
	if du == 0 {
		goto A
	}
	aW = o
	aX = aU
B:
	dy = m.G1
	bA = 0
	if base.B2i32(dy == bA)|base.B2i32(n == bA) != 0 {
		goto C
	}
	bF = aX
D:
	af = aW
	S = bF
c:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	cQ = am
	bG = ae
	cR = aI
F:
	an = cQ
	au = af
	av = S
	N = bG
	aJ = cR
G:
	d3 = m.G1
	if d3 == 0 {
		goto H
	}
	bI = ad
	a0 = aq
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	bK = bI
	cT = an
	cU = aJ
K:
	a1 = bK
	H = cT
	t = au
	u = a0
	v = av
	O = k
	w = N
	bm = cU
h:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
	aw = a1
	R = bm
M:
	d7 = m.G1
	if d7 == 0 {
		goto N
	}
	ax = K
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
	bL = ax
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	p = bL
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	ag = aw
U:
	ef = m.G1
	if ag != 0 {
		goto V
	}
	bM = 1
W:
	if bM != 0 {
		goto X
	}
	a3 = ag
Y:
	ek = m.G1
	if ek != 0 {
		goto Z
	}
	ab = H + 1
aa:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	P = O
ac:
	eo = m.G1
	if eo == 0 {
		goto ad
	}
	az = a3
	aK = ab
	aA = P
i:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 4) != 0 {
		goto ae
	}
af:
	e9 = m.G1
	if e9 == 0 {
		goto ag
	}
	b6 = az
	cW = aK
	U = aA
ah:
	fa = m.G1
	if fa == 0 {
		goto ai
	}
	cX = cW
	b7 = v
	ao = R
aj:
	aj = f
	Q = l
	b8 = b6
	g = cX
	b9 = t
	ca = u
	q = b7
	ak = w
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = m.G1
	if fb == 0 {
		goto al
	}
	e = b8
	aB = b9
	r = ca
am:
	fc = m.G1
	if fc == 0 {
		goto an
	}
	a9 = aB
ao:
	fd = m.G1
	if fd == 0 {
		goto ap
	}
	bb = a9
	bc = r
aq:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(n == 5) != 0 {
		goto ar
	}
	be = bb
as:
	fL = m.G1
	if fL == 0 {
		goto at
	}
	cl = e
	cm = bc
au:
	i = cl
	j = be
	al = cm
d:
	fM = m.G1
	if fM == 0 {
		goto av
	}
	aF = al
	aG = ak
aw:
	fN = m.G1
	if fN == 0 {
		goto ax
	}
	bh = aF
	bi = aG
ay:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(n == 6) != 0 {
		goto az
	}
	cs = i
aA:
	ct = bh
	bj = bi
	V = cs
aB:
	fS = m.G1
	if fS == 0 {
		goto aC
	}
	cY = g
	cy = ct
	cz = q
aD:
	W = V
	ac = cY
	X = j
	Y = cy
	Z = cz
	aa = bj
e:
	fU = m.G1
	if fU == 0 {
		goto aE
	}
	cB = aj
	cC = Q
aF:
	cD = cB
	cE = cC
	cF = W
	aM = ac
	cG = X
	cH = Y
	cI = Z
	aH = U
	cJ = aa
	cZ = ao
aG:
	fV = m.G1
	if fV == 0 {
		goto aH
	}
aI:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(n == 7) != 0 {
		goto aJ
	}
j:
	m.StepsLeft = b
	return
n:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + -64
	c4 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	da = *(*int32)(unsafe.Add(a, uint32(c)+32))
	db = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	de = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f9 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	df = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c5
	f = dg
	l = c6
	L = c7
	aN = c8
	bn = c9
	cL = f8
	aO = da
	aP = db
	aQ = dc
	aR = dd
	aS = de
	bl = f9
	bo = df
	goto o
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = G
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aT
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - -64
	m.StepsLeft = b
	return
p:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	n = dn
	goto q
r:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	ap = base.B2i32(0 < f)
	aT = dq
	goto s
t:
	if ap != 0 {
		bp = l
		cM = 0
		bq = f
		br = 0
		goto u
	}
	a1 = ap
	H = 0
	t = aO
	u = aP
	v = aQ
	O = aR
	w = aS
	bm = bl
	goto h
w:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+16)))
	cO = int64(1) << (uint(base.I64_extend_i32_u(bw)) % 64) & -6148914691236517206
	o = bw
	ar = base.B2i32(cO != 0)
	k = bv
	aI = cO
	goto x
y:
	if ar != 0 {
		an = am
		au = o
		av = ar
		N = ae
		aJ = aI
		goto G
	}
	aU = base.B2i32(o&2 == 0)
	goto z
A:
	if aU != 0 {
		goto aK
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if dv == 1 {
		dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
		af = o
		S = dw
		goto c
	}
aK:
	if o&16 != 0 {
		goto aL
	}
	bz = 0
	aV = o & 1
	if aV != 0 {
		af = aV
		S = bz
		goto c
	}
	aW = aV
	aX = bz
	goto B
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = base.B2i32(o&1024 == 0)
	if o&1024 == 0 {
		af = dx
		S = bx
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	af = by
	S = bx + by
	goto c
C:
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	as = k
	at = 1
aN:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	bC = 0
aP:
	if base.B2i32(dG == 0)|base.B2i32(bC == 0) != 0 {
		goto aQ
	}
	bD = at
aR:
	dQ = m.G1
	if dQ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d1 = m.G1
	if d1 == 1 {
		x = K
		y = f
		z = l
		A = ad
		I = am
		B = aW
		C = aq
		D = aX
		E = k
		F = ae
		J = aI
		G = 0
		goto a
	}
	bF = aY
	goto D
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	dF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	as = dE
	at = dF
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = at
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	aY = 0
	goto f
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bC = dN
	goto aP
aQ:
	m.StepsLeft = b - 1
	dO = Fn2183(m, as, at)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aT
	}
	bD = dO
	goto aR
aS:
	if bD != 0 {
		dR = *(*int32)(unsafe.Add(a, uint32(as)+12))
		aY = dR
		goto f
	}
	aY = 0
	goto f
E:
	cP = base.I64_extend_i32_s(S)
	cQ = cP + am
	bG = ae + 1
	cR = cP
	goto F
H:
	bH = ad + 4
	aZ = aq - 1
	if aZ != 0 {
		ad = bH
		am = an
		bs = au
		aq = aZ
		bt = av
		bu = k
		ae = N
		cN = aJ
		goto v
	}
	bI = bH
	a0 = aZ
	goto I
J:
	d5 = base.B2i32(N < 2)
	if N < 2 {
		a1 = d5
		H = an
		t = au
		u = a0
		v = av
		O = k
		w = N
		bm = aJ
		goto h
	}
	bJ = N - 1
	cS = base.I64_extend_i32_s(L) * base.I64_extend_i32_u(bJ)
	bK = bJ
	cT = cS + an
	cU = cS
	goto K
L:
	cV = int64(*(*int32)(unsafe.Add(a, uint32(aT)+128)))
	aw = base.B2i32(H <= cV)
	R = cV
	goto M
N:
	if aw != 0 {
		p = K
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 18
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = d8
	goto O
P:
	a2 = 1
	m.StepsLeft = b - 1
	ea = Fn2238(m, ax, 16863410, -1, a2, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == a2 {
		x = ax
		y = f
		z = l
		A = aw
		I = H
		B = t
		C = u
		D = v
		E = O
		F = w
		J = R
		G = a2
		goto a
	}
	bL = ea
	goto Q
R:
	m.StepsLeft = b
	return
T:
	ee = *(*int32)(unsafe.Add(a, _consts[36]))
	ag = ee
	goto U
V:
	bM = ef
	goto W
X:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(n == 2) != 0 {
		goto aU
	}
	ay = ag
aV:
	ej = m.G1
	if ay != 0 {
		goto aW
	}
	bN = 1
aX:
	if bN == 0 {
		az = ay
		aK = H
		aA = O
		goto i
	}
	a3 = ay
	goto Y
aU:
	m.StepsLeft = b - 1
	eh = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		x = p
		y = f
		z = l
		A = ag
		I = H
		B = t
		C = u
		D = v
		E = O
		F = w
		J = R
		G = 2
		goto a
	}
	ay = eh
	goto aV
aW:
	bN = ej
	goto aX
Z:
	ab = H
	goto aa
ab:
	m.StepsLeft = b - 1
	em = Fn2174(m, ab)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		x = p
		y = f
		z = l
		A = a3
		I = ab
		B = t
		C = u
		D = v
		E = O
		F = w
		J = R
		G = 3
		goto a
	}
	P = em
	goto ac
ad:
	ep = base.B2i32(P == 0)
	if P == 0 {
		az = ep
		aK = ab
		aA = P
		goto i
	}
	bO = base.B2i32(0 < f)
	if 0 < f {
		b6 = bO
		cW = ab
		U = P
		goto ah
	}
	cD = f
	cE = l
	cF = bO
	aM = 0
	cG = t
	cH = u
	cI = v
	aH = P
	cJ = w
	cZ = R
	goto aG
ae:
	bP = 0
	er = m.G1
	if er == 2 {
		goto aY
	}
	T = p
	a4 = bP
aZ:
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	a5 = bP
a1:
	eF = m.G1
	eG = m.G1
	if eG != 0 {
		goto a2
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+17)))
	ah = bR
	bS = base.B2i32(eH&144 == 0)
a3:
	if bS != 0 {
		goto a4
	}
	bT = 1
a5:
	if bT != 0 {
		goto a6
	}
a7:
	eM = m.G1
	if eM == 0 {
		goto a8
	}
a9:
	a6 = ah
ba:
	eO = m.G1
	if eO == 0 {
		goto bb
	}
	h = T
	a7 = a6
bc:
	eQ = m.G1
	if eQ == 0 {
		goto bd
	}
	a8 = a7
be:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a5 == 1) != 0 {
		goto bf
	}
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
b:
	e8 = m.G1
	if e8 == 1 {
		x = p
		y = f
		z = l
		A = az
		I = aK
		B = t
		C = u
		D = v
		E = aA
		F = w
		J = R
		G = 4
		goto a
	}
	goto af
aY:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	T = ew
	a4 = ex
	goto aZ
k:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = b4
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	goto b
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	a5 = eE
	goto a1
a2:
	ah = a4
	bS = a4
	goto a3
a4:
	bT = eF
	goto a5
a6:
	eI = m.G1
	bU = 0
	if base.B2i32(eI == bU)|base.B2i32(a5 == bU) != 0 {
		goto bi
	}
bj:
	eK = m.G1
	if eK == 0 {
		goto bk
	}
	goto a7
bi:
	m.StepsLeft = b - 1
	Fn2239(m, ah)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		b2 = T
		b3 = ah
		b4 = 0
		goto k
	}
	goto bj
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	a6 = eL
	goto ba
a8:
	eN = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+16)) = uint16(eN)
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 7
	bV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+83)))
	h = bV
	a7 = eP
	goto bc
bd:
	if a7 != 0 {
		goto b
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if eR != 0 {
		goto b
	}
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < eT {
		goto bl
	}
bm:
	bW = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(bW)
	eU = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = eU + 1
	bX = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if bX == bW {
		goto b
	}
	a8 = bX
	goto be
bl:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto bm
bf:
	m.StepsLeft = b - 1
	Fn2234(m, a8, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eW = m.G1
	if eW == bY {
		b2 = h
		b3 = a8
		b4 = bY
		goto k
	}
	goto bg
bh:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+164))
	if b0 == 0 {
		goto b
	}
	ai = b0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 7
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = eY + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+164))
	if b1 != 0 {
		ai = b1
		goto bn
	}
	goto b
ag:
	m.StepsLeft = b
	return
ai:
	cX = 0
	b7 = 0
	ao = base.I64_extend_i32_u(L)
	goto aj
al:
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+16)))
	e = cb
	aB = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(cc))%64)&-6148914691236517206 != 0)
	r = cc
	goto am
an:
	if aB != 0 {
		W = e
		ac = g
		X = aB
		Y = r
		Z = q
		aa = ak
		goto e
	}
	a9 = base.B2i32(r&2 == 0)
	goto ao
ap:
	if a9 != 0 {
		goto bo
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if fe == 1 {
		ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = e
		j = ff
		al = r
		goto d
	}
bo:
	if r&16 != 0 {
		goto bp
	}
	cf = 0
	ba = r & 1
	if ba != 0 {
		i = e
		j = cf
		al = ba
		goto d
	}
	bb = cf
	bc = ba
	goto aq
bp:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fg = base.B2i32(r&1024 == 0)
	if r&1024 == 0 {
		i = e
		j = cd
		al = fg
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	i = e
	j = cd + ce
	al = ce
	goto d
ar:
	fi = m.G1
	if fi == 2 {
		goto bq
	}
	aC = e
	aD = 1
br:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bs
	}
	ch = 0
bt:
	if base.B2i32(fp == 0)|base.B2i32(ch == 0) != 0 {
		goto bu
	}
	ci = aD
bv:
	fz = m.G1
	if fz == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fK = m.G1
	if fK == 1 {
		x = p
		y = aj
		z = Q
		A = e
		I = g
		B = bb
		C = bc
		D = q
		E = U
		F = ak
		J = ao
		G = 5
		goto a
	}
	be = bd
	goto as
bq:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cg)))
	fo = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aC = fn
	aD = fo
	goto br
bx:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aD
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	bd = 0
	goto g
bs:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	ch = fw
	goto bt
bu:
	m.StepsLeft = b - 1
	fx = Fn2183(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bx
	}
	ci = fx
	goto bv
bw:
	if ci != 0 {
		fA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		bd = fA
		goto g
	}
	bd = 0
	goto g
at:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	ck = base.B2i32(aE == 0)
	if aE == 0 {
		W = aE
		ac = g
		X = be
		Y = ck
		Z = q
		aa = ak
		goto e
	}
	cl = aE
	cm = ck
	goto au
av:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	co = 514
	aF = cn
	aG = base.B2i32(cn&co != co)
	goto aw
ax:
	if aG != 0 {
		bf = aG
		goto l
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	cq = base.B2i32(cp != 1)
	if cp != 1 {
		bf = cq
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ct = aF
	bj = cq
	V = fO
	goto aB
l:
	bg = aF & 1
	if bg != 0 {
		W = i
		ac = g
		X = j
		Y = bg
		Z = q
		aa = bf
		goto e
	}
	bh = bg
	bi = bf
	goto ay
az:
	cr = 1
	m.StepsLeft = b - 1
	fQ = Fn2183(m, i, cr)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cr {
		x = p
		y = aj
		z = Q
		A = i
		I = g
		B = j
		C = bh
		D = q
		E = U
		F = bi
		J = ao
		G = 6
		goto a
	}
	cs = fQ
	goto aA
aC:
	fT = base.B2i32(V == 0)
	if V == 0 {
		W = V
		ac = g
		X = j
		Y = fT
		Z = q
		aa = bj
		goto e
	}
	if L <= 0 {
		aL = g
		goto m
	}
	if q == 0 {
		aL = g
		goto m
	}
	if L != 0 {
		goto by
	}
bz:
	aL = g + ao
m:
	cu = 0
	cv = base.B2i32(j == cu)
	if cv == cu {
		goto bA
	}
	cx = cv
bB:
	cY = base.I64_extend_i32_s(j) + aL
	cy = cx
	cz = 1
	goto aD
by:
	base.MemoryCopy(m, U+base.I32_wrap_i64(g), aN, L)
	goto bz
bA:
	cw = U + base.I32_wrap_i64(aL)
	base.MemoryCopy(m, cw, V, j)
	cx = cw
	goto bB
aE:
	cA = Q + 4
	bk = aj - 1
	if bk != 0 {
		aj = bk
		Q = cA
		b8 = W
		g = ac
		b9 = X
		ca = Y
		q = Z
		ak = aa
		goto ak
	}
	cB = bk
	cC = cA
	goto aF
aH:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+base.I32_wrap_i64(aM)))) = uint8(fW)
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2332(m, p, aH, aM, 1353, 16)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		x = p
		y = cD
		z = cE
		A = cF
		I = aM
		B = cG
		C = cH
		D = cI
		E = aH
		F = cJ
		J = cZ
		G = 7
		goto a
	}
	goto j
	goto j
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, dc, dd, de, df, dg, u, dh, di, dj, dk, dl, dm, af, bS, a6 int32
	var bT, bU, j, dn, do, dp, dq, dr, ds, dt, f, du, dv, A, bV, dw int32
	var bW, dx, bX, bY, dy, k, g, B, c, dz, ay, dA, bZ, az, a7, a8 int32
	var a9, dB, b0, dC, L, N, dD, ag, dE, b1, dF, dG, dH, dI, dJ, aA int32
	var dK, dL, dM, dN, ba, bb, aB, b2, dO, dP, dQ, dR, dS, dT, dU, b3 int32
	var dV, dW, bc, bd, dX, b4, dY, dZ, d0, d1, d2, d3, d4, d5, aC, d6 int32
	var d7, d8, b5, d9, ea, x, ah, b6, eb, b7, b8, b9, C, ec, ed, ca int32
	var ai, ee, ef, eg, eh, D, aj, ak, aD, ei, cb, ej, ek, el, em, en int32
	var aE, eo, ep, eq, er, be, bf, aF, cc, es, et, eu, ev, ew, ex, ey int32
	var cd, ez, eA, bg, bh, eB, ce, eC, eD, eE, eF, eG, eH, eI, eJ, aG int32
	var eK, eL, eM, eN, eO, e, bi, bj, eP, al, eQ, eR, eS, eT, eU, am int32
	var eV, eW, eX, eY, eZ, d, cf, cg, bk, aH, e0, e1, e2, e3, e4, e5 int32
	var e6, bl, e7, ch, y, aI, e8, e9, O, aJ, fa, bm, fb, ci, cj, ck int32
	var aK, aL, fc, cl, cm, fd, fe, bn, ff, cn, fg, fh, fi, fj, co, fk int32
	var cp, cq, aM, aN, bo, bp, fl, fm, fn, aO, cr, cs, bq, fo, ct, fp int32
	var fq, fr, br, fs, ft, cu, cv, fu, cw, cx, cy, cz, cA, fv, fw, fx int32
	var fy, fz, fA, an, fB, fC, fD, P, fE, Q, fF, cB, bs, E, fG, fH int32
	var fI, cC, cD, cE, cF, bt, bu, bv, fJ, fK, fL, fM, fN, fO, cG, fP int32
	var fQ, aP, aQ, fR, fS, fT, fU, fV, fW, fX, fY, cH, fZ, f0, cI, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, cJ, f9, ga, gb, bw, gc, cK, ao, F int32
	var h, gd, aR, ge, gf, gg, cL, gh, cM, aS, aT, aU, cN, bx, gi, gj int32
	var gk, gl, by, cO, bz, gm, gn, cP, R, ap, cQ, cR, gp, gq, gr, cS int32
	var bA, S, gs, gt, gu, cT, bB, bC, bD, gv, cU, gw, gx, cV, bE, aV int32
	var gy, cW, aq, ar, as, gz, cX, gA, gB, gC, gD, gE, aW, gF, gG, gH int32
	var gI, bF, bG, aX, cY, gJ, gK, gL, gM, gN, gO, gP, cZ, gQ, gR, bH int32
	var bI, gS, c0, gT, gU, gV, gW, gX, gY, gZ, g0, aY, g1, g2, g3, g4 int32
	var g5, c1, bJ, bK, bL, g6, aZ, g7, g8, g9, ha, hb, hc, a0, hd, he int32
	var hf, G, bM, a1, hg, hh, hi, hj, hk, hl, hm, hn, ho, c2, hp, hq int32
	var at, hr, c3, hs, ht, hu, hv, hw, hx, hy, hz, hA, a2, hB, hC, hD int32
	var hE, T, U, V, W, hF, bN, hG, c4, hH, hI, l, n, o, p, q int32
	var hJ, hK, hL, hM, hN, hO, v, hP, hQ, hR int32
	var c5, hS, hT, w, i, c6, X, c7, hU, c8, hV, z, a3, a4, c9, Y int64
	var Z, au, av, bO, bP, hW, da, bQ, aa, ab, r, s int64
	var hX, H, hY, hZ, db, I, ac, ad, J, a5, K, aw, bR, ae, t float64
	_ = eh
	ax = 0
	c5 = 0
	dc = m.G1
	if dc == 2 {
		goto o
	}
	af = l0
	bS = l1
	a6 = l2
	bT = ax
	bU = ax
	j = ax
	w = c5
	H = float64(0)
	i = c5
p:
	dn = m.G1
	if dn == 2 {
		goto q
	}
	f = ax
r:
	du = m.G1
	if du == 0 {
		goto s
	}
	k = bS
	g = a6
	B = bT
	c = bU
t:
	dz = m.G1
	if dz == 0 {
		goto u
	}
	ay = B
v:
	dA = m.G1
	if dA == 0 {
		goto w
	}
	a8 = g
	a9 = ay
x:
	dB = m.G1
	b0 = 0
	if base.B2i32(dB == b0)|base.B2i32(f == b0) != 0 {
		goto y
	}
	db = H
z:
	L = a8
	N = a9
	X = w
	I = db
f:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	ag = k
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	ea = m.G1
	if ea == 0 {
		T = ag
		U = L
		V = N
		W = j
		aa = X
		ae = I
		ab = i
		goto d
	}
	x = ag
	ah = L
	b6 = N
	c7 = X
	ac = I
E:
	eb = m.G1
	if eb == 0 {
		goto F
	}
	aj = x
	ak = ah
	aD = b6
	a3 = c7
	a5 = ac
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	eO = m.G1
	if eO == 0 {
		T = aj
		U = ak
		V = aD
		W = j
		aa = a3
		ae = a5
		ab = i
		goto d
	}
	e = aj
	bi = ak
	bj = aD
	a4 = a3
	K = a5
J:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	Q = bi
L:
	fF = m.G1
	if fF == 0 {
		goto M
	}
	bs = bj
	E = j
N:
	fG = m.G1
	if fG == 0 {
		goto O
	}
	bu = bs
	bv = E
P:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	cK = bu
R:
	ao = e
	F = bv
	h = cK
e:
	gd = m.G1
	if gd == 0 {
		goto S
	}
	aR = ao
	Y = a4
	Z = i
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	cL = aR
V:
	gh = m.G1
	if gh == 0 {
		goto W
	}
	R = cL
	ap = Q
	cQ = h
	cR = F
	au = Y
	aw = K
	av = Z
X:
	gp = m.G1
	if gp == 0 {
		goto Y
	}
	bA = cQ
	S = cR
Z:
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	bC = ap
	bD = bA
ab:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	cV = bD
ad:
	bE = bC
	aV = cV
h:
	gy = m.G1
	if gy == 0 {
		goto ae
	}
	aq = R
	ar = bE
	as = aV
af:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	g5 = m.G1
	if g5 == 0 {
		T = aq
		U = ar
		V = as
		W = S
		aa = au
		ae = aw
		ab = av
		goto d
	}
	c1 = aq
	bJ = ar
	bK = as
	bL = S
	bO = au
	bR = aw
	bP = av
ai:
	g6 = m.G1
	if g6 != 0 {
		goto aj
	}
	aZ = c + 40
ak:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
am:
	T = aZ
	U = bJ
	V = bK
	W = bL
	aa = bO
	ae = bR
	ab = bP
d:
	hF = m.G1
	if hF != 0 {
		goto an
	}
	bN = c + 40
ao:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
aq:
	hI = m.G1
	if hI == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
o:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 48
	dg = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	di = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hS = *(*int64)(unsafe.Add(a, uint32(u)+24))
	hX = *(*float64)(unsafe.Add(a, uint32(u)+32))
	hT = *(*int64)(unsafe.Add(a, uint32(u)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	af = dh
	bS = dm
	a6 = di
	bT = dj
	bU = dk
	j = dl
	w = hS
	H = hX
	i = hT
	goto p
a:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = q
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = s
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 48
	m.StepsLeft = b
	return
q:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	f = dt
	goto r
s:
	dv = m.G0
	A = dv + -64
	m.G0 = A
	bV = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+60)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = bV
	*(*int64)(unsafe.Add(a, uint32(A)+44)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	bW = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = bW
	dx = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = dx
	bX = *(*int32)(unsafe.Add(a, uint32(a6)))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+16)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bY&63)+uint32(_consts[37]))))
	k = bX
	g = bY
	B = dy - 1
	c = A
	goto t
u:
	switch B {
	case 0:
		x = k
		ah = g
		b6 = B
		c7 = w
		ac = H
		goto E
	case 1:
	case 2:
		R = k
		ap = g
		cQ = B
		cR = j
		au = w
		aw = H
		av = i
		goto X
	case 3:
		e = k
		bi = g
		bj = B
		a4 = w
		K = H
		goto J
	default:
		c1 = k
		bJ = g
		bK = B
		bL = j
		bO = w
		bR = H
		bP = i
		goto ai
	}
	ay = base.B2i32(g&8 == 0)
	goto v
w:
	if ay == 0 {
		goto at
	}
	bZ = 0
	az = base.B2i32(g&36 == bZ)
	if az == bZ {
		goto au
	}
	a7 = g & 18
	if a7 == 0 {
		L = a7
		N = az
		X = w
		I = float64(0)
		goto f
	}
	a8 = a7
	a9 = az
	goto x
at:
	hY = *(*float64)(unsafe.Add(a, uint32(k)))
	L = g
	N = ay
	X = w
	I = hY
	goto f
au:
	c6 = *(*int64)(unsafe.Add(a, uint32(k)))
	L = g
	N = az
	X = c6
	I = base.F64_convert_i64_s(c6)
	goto f
y:
	m.StepsLeft = b - 1
	hZ = Fn2182(m, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = k
		n = a8
		o = a9
		p = j
		r = w
		t = H
		s = i
		q = 0
		goto a
	}
	db = hZ
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c))) = I
	ag = c + 40
	goto B
C:
	b1 = 0
	dF = m.G1
	if dF == 2 {
		goto av
	}
	ba = ag
	bb = 16863687
	aB = c
	b2 = b1
aw:
	dO = m.G1
	if dO == 2 {
		goto ax
	}
	b3 = b1
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bd = b2
aA:
	dX = m.G1
	b4 = 0
	if base.B2i32(dX == b4)|base.B2i32(b3 == b4) != 0 {
		goto aB
	}
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
i:
	b5 = 1
	d9 = m.G1
	if d9 == b5 {
		l = ag
		n = L
		o = N
		p = j
		r = X
		t = I
		s = i
		q = b5
		goto a
	}
	goto D
av:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)))
	dL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ba = dK
	bb = dL
	aB = dM
	b2 = dN
	goto aw
aE:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bd
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	goto i
ax:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	b3 = dU
	goto ay
az:
	dW = m.G0
	bc = dW - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = aB
	bd = bc
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2179(m, ba, bb, aB)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = bd + 16
	goto i
F:
	b7 = 0
	b8 = base.B2i32(ah&36 == b7)
	if b8 == b7 {
		goto aF
	}
	b9 = 0
	C = base.B2i32(ah&8 == b9)
	if C == b9 {
		goto aG
	}
	c8 = 0
	if ah&18 == 0 {
		D = C
		z = c8
		J = ac
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ec == 0 {
		D = C
		z = c8
		J = ac
		goto b
	}
	ed = m.G0
	ca = 16
	ai = ed - ca
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	m.StepsLeft = b - 1
	eh = Fn2383(m, ee, ai+8, ef, eg)
	a = m.M
	b = m.StepsLeft
	hV = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	m.G0 = ai + ca
	D = C
	z = hV
	J = ac
b:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	aj = c + 40
	ak = c + 16
	aD = D
	a3 = z
	a5 = J
	goto G
aF:
	hU = *(*int64)(unsafe.Add(a, uint32(x)))
	D = b8
	z = hU
	J = ac
	goto b
aG:
	ad = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(ad, float64(-9.223372036854775e+18)) != 0 {
		goto aH
	}
	if base.F64_gt(ad, float64(9.223372036854775e+18)) != 0 {
		goto aI
	}
	D = C
	z = base.I64_trunc_sat_f64_s(ad)
	J = ad
	goto b
aH:
	D = C
	z = int64(-9223372036854775807 - 1)
	J = ad
	goto b
aI:
	D = C
	z = 9223372036854775807
	J = ad
	goto b
H:
	cb = 0
	ej = m.G1
	if ej == 2 {
		goto aJ
	}
	be = aj
	bf = 16894275
	aF = ak
	cc = cb
aK:
	es = m.G1
	if es == 2 {
		goto aL
	}
	cd = cb
aM:
	ez = m.G1
	if ez == 0 {
		goto aN
	}
	bh = cc
aO:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(cd == ce) != 0 {
		goto aP
	}
aQ:
	eD = m.G1
	if eD == 0 {
		goto aR
	}
j:
	eN = m.G1
	if eN == 1 {
		l = aj
		n = ak
		o = aD
		p = j
		r = a3
		t = a5
		s = i
		q = 2
		goto a
	}
	goto I
aJ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	ep = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	be = eo
	bf = ep
	aF = eq
	cc = er
	goto aK
aS:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = be
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bh
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto j
aL:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	cd = ey
	goto aM
aN:
	eA = m.G0
	bg = eA - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = aF
	bh = bg
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2179(m, be, bf, aF)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = bh + 16
	goto j
K:
	al = 0
	eQ = m.G1
	if eQ == 2 {
		goto aT
	}
	d = e
	cf = al
	cg = al
	bk = al
	aH = al
aU:
	e0 = m.G1
	if e0 == 2 {
		goto aV
	}
	bl = al
aW:
	e7 = m.G1
	if e7 == 0 {
		goto aX
	}
	y = cf
	aI = cg
aY:
	e8 = m.G1
	if e8 == 0 {
		goto aZ
	}
	O = aI
	aJ = bk
a0:
	fa = m.G1
	if fa == 0 {
		goto a1
	}
	aK = aJ
	aL = aH
a2:
	fc = m.G1
	cl = 0
	if base.B2i32(fc == cl)|base.B2i32(bl == cl) != 0 {
		goto a3
	}
	bn = y
a4:
	ff = m.G1
	if ff == 0 {
		goto a5
	}
	cp = bn
	cq = O
a6:
	aM = cp
	aN = cq
	bo = aK
	bp = aL
k:
	fl = m.G1
	if fl == 0 {
		goto a7
	}
	aO = aM
	cr = aN
	cs = bo
	bq = bp
a8:
	fo = m.G1
	if fo == 0 {
		goto a9
	}
ba:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bl == 1) != 0 {
		goto bb
	}
	cu = bq
bc:
	cv = cu
bd:
	fu = m.G1
	if fu == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fE = m.G1
	if fE == 1 {
		l = e
		n = bi
		o = bj
		p = j
		r = a4
		t = K
		s = i
		q = 3
		goto a
	}
	Q = P
	goto L
aT:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(am)))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(am)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d = eV
	cf = eZ
	cg = eW
	bk = eX
	aH = eY
	goto aU
l:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cA
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = cz
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	P = 0
	goto c
aV:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bl = e6
	goto aW
aX:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	y = ch
	aI = base.B2i32(ch&18 == 0)
	goto aY
aZ:
	if aI != 0 {
		aO = y
		cr = aI
		cs = bk
		bq = aH
		goto a8
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = e9
	aJ = base.B2i32(y&1024 == 0)
	goto a0
a1:
	if aJ != 0 {
		aM = y
		aN = O
		bo = aJ
		bp = aH
		goto k
	}
	bm = 0
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = fb + O
	if ci <= bm {
		goto bf
	}
	ck = ci
bg:
	aK = ck
	aL = bm
	goto a2
bf:
	cj = 1
	if y&16 == 0 {
		aM = y
		aN = O
		bo = cj
		bp = bm
		goto k
	}
	ck = cj
	goto bg
a3:
	cm = 1
	m.StepsLeft = b - 1
	fd = Fn2235(m, d, aK, cm)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == cm {
		cw = y
		cx = O
		cy = aK
		cz = aL
		cA = 0
		goto l
	}
	bn = fd
	goto a4
a5:
	if bn != 0 {
		cv = aL
		goto bd
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn != 0 {
		goto bh
	}
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = fi + fj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	cp = fk & -1537
	cq = co
	goto a6
bh:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, fg+fh, int32(0), cn)
	goto bi
a7:
	fm = aM | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fm)
	if aN != 0 {
		fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
		P = fn
		goto c
	}
	P = 0
	goto c
a9:
	ct = 514
	if aO&ct != ct {
		goto bj
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if fp == 1 {
		fq = *(*int32)(unsafe.Add(a, uint32(d)+8))
		P = fq
		goto c
	}
bj:
	if aO&1 == 0 {
		goto ba
	}
	P = 0
	goto c
bb:
	br = 1
	m.StepsLeft = b - 1
	fs = Fn2183(m, d, br)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == br {
		cw = aO
		cx = cr
		cy = cs
		cz = bq
		cA = br
		goto l
	}
	cu = fs
	goto bc
be:
	P = cv
	goto c
M:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	bs = base.B2i32(cB&2 == 0)
	E = cB
	goto N
O:
	if bs != 0 {
		goto bk
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if fH == 1 {
		fI = *(*int32)(unsafe.Add(a, uint32(e)+12))
		ao = e
		F = E
		h = fI
		goto e
	}
bk:
	if E&16 != 0 {
		goto bl
	}
	cF = 0
	bt = E & 1
	if bt != 0 {
		ao = e
		F = bt
		h = cF
		goto e
	}
	bu = cF
	bv = bt
	goto P
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = base.B2i32(E&1024 == 0)
	if E&1024 == 0 {
		ao = e
		F = cD
		h = cC
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = cE
	F = cD
	h = cC + cE
	goto e
Q:
	fK = m.G1
	if fK == 2 {
		goto bm
	}
	aP = e
	aQ = 1
bn:
	fR = m.G1
	fS = m.G1
	if fS == 2 {
		goto bo
	}
	cH = 0
bp:
	if base.B2i32(fR == 0)|base.B2i32(cH == 0) != 0 {
		goto bq
	}
	cI = aQ
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gc = m.G1
	if gc == 1 {
		l = e
		n = Q
		o = bu
		p = bv
		r = a4
		t = K
		s = i
		q = 4
		goto a
	}
	cK = bw
	goto R
bm:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cG)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aP = fP
	aQ = fQ
	goto bn
bt:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aP
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aQ
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	bw = 0
	goto g
bo:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cH = fY
	goto bp
bq:
	m.StepsLeft = b - 1
	fZ = Fn2183(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bt
	}
	cI = fZ
	goto br
bs:
	if cI != 0 {
		f2 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		bw = f2
		goto g
	}
	bw = 0
	goto g
S:
	c9 = base.I64_extend_i32_s(h) << 1
	aR = c + 40
	Y = c9
	Z = c9 + 4
	goto T
U:
	m.StepsLeft = b - 1
	gf = Fn2184(m, aR, Z)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		l = aR
		n = Q
		o = h
		p = F
		r = Y
		t = K
		s = Z
		q = 5
		goto a
	}
	cL = gf
	goto V
W:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if cM != 0 {
		T = cM
		U = Q
		V = h
		W = F
		aa = Y
		ae = K
		ab = Z
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < h {
		goto bu
	}
	cO = h
bv:
	bz = base.I32_wrap_i64(Y)
	gm = 39
	*(*uint16)(unsafe.Add(a, uint32(aS+bz+2))) = uint16(gm)
	gn = 10072
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(gn)
	cP = bz + 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cP
	T = cP
	U = bz
	V = cO
	W = aS
	aa = Y
	ae = K
	ab = Z
	goto d
bu:
	aT = aS + 3
	aU = Q
	cN = h
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gi)>>4))+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(aT-bx))) = uint8(gj)
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk&15)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(gl)
	by = cN - bx
	if by != 0 {
		aT = aT + 2
		aU = aU + bx
		cN = by
		goto bw
	}
	cO = by
	goto bv
Y:
	gq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	cS = 514
	bA = base.B2i32(ap&cS != cS)
	S = gr
	goto Z
aa:
	if bA != 0 {
		goto bx
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	if gt == 1 {
		gu = *(*int32)(unsafe.Add(a, uint32(R)+8))
		bE = ap
		aV = gu
		goto h
	}
bx:
	cT = 0
	bB = ap & 1
	if bB != 0 {
		bE = bB
		aV = cT
		goto h
	}
	bC = bB
	bD = cT
	goto ab
ac:
	cU = 1
	m.StepsLeft = b - 1
	gw = Fn2183(m, R, cU)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == cU {
		l = R
		n = bC
		o = bD
		p = S
		r = au
		t = aw
		s = av
		q = 6
		goto a
	}
	cV = gw
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	if S != 0 {
		goto by
	}
	cW = 16923192
bz:
	aq = c + 40
	ar = cW
	as = c + 32
	goto af
by:
	cW = 16923195
	goto bz
ag:
	cX = 0
	gA = m.G1
	if gA == 2 {
		goto bA
	}
	bF = aq
	bG = ar
	aX = as
	cY = cX
bB:
	gJ = m.G1
	if gJ == 2 {
		goto bC
	}
	cZ = cX
bD:
	gQ = m.G1
	if gQ == 0 {
		goto bE
	}
	bI = cY
bF:
	gS = m.G1
	c0 = 0
	if base.B2i32(gS == c0)|base.B2i32(cZ == c0) != 0 {
		goto bG
	}
bH:
	gU = m.G1
	if gU == 0 {
		goto bI
	}
m:
	g4 = m.G1
	if g4 == 1 {
		l = aq
		n = ar
		o = as
		p = S
		r = au
		t = aw
		s = av
		q = 7
		goto a
	}
	goto ah
bA:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aW)))
	gG = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	bF = gF
	bG = gG
	aX = gH
	cY = gI
	goto bB
bJ:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bI
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	goto m
bC:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cZ = gP
	goto bD
bE:
	gR = m.G0
	bH = gR - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aX
	bI = bH
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn2179(m, bF, bG, aX)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		goto bJ
	}
	goto bH
bI:
	m.G0 = bI + 16
	goto m
aj:
	aZ = c1
	goto ak
al:
	g8 = m.G1
	if g8 == 2 {
		goto bK
	}
	G = aZ
	bM = 16926549
	a1 = 4
	da = 0
bL:
	hg = m.G1
	if hg != 0 {
		goto bM
	}
	bQ = base.I64_extend_i32_s(a1)
bN:
	hh = m.G1
	hi = m.G1
	if hi == 2 {
		goto bO
	}
	c2 = 0
bP:
	if base.B2i32(hh == 0)|base.B2i32(c2 == 0) != 0 {
		goto bQ
	}
	at = a1
bR:
	hr = m.G1
	c3 = 0
	if base.B2i32(hr == c3)&base.B2i32(c3 < at) != 0 {
		goto bS
	}
n:
	hE = m.G1
	if hE == 1 {
		l = aZ
		n = bJ
		o = bK
		p = bL
		r = bO
		t = bR
		s = bP
		q = 8
		goto a
	}
	goto am
bK:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 20
	hc = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(a0)))
	he = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(a0)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	G = hd
	bM = hf
	a1 = he
	da = hW
	goto bL
bT:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = G
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(a2)+12)) = bQ
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 20
	goto n
bM:
	bQ = da
	goto bN
bO:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	c2 = ho
	goto bP
bQ:
	m.StepsLeft = b - 1
	hp = Fn2184(m, G, bQ)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto bT
	}
	at = hp
	goto bR
bS:
	if at != 0 {
		goto bU
	}
bV:
	hu = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = at + hu
	goto n
bU:
	hs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(G)+16))
	base.MemoryCopy(m, hs+ht, bM, at)
	goto bV
an:
	bN = T
	goto ao
ap:
	c4 = 1
	m.StepsLeft = b - 1
	Fn2337(m, af, bN, c4)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == c4 {
		l = bN
		n = U
		o = V
		p = W
		r = aa
		t = ae
		s = ab
		q = 9
		goto a
	}
	goto aq
ar:
	m.G0 = c - -64
	goto as
}
func Fn3597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, bj, bk, bl, bm, h, bn, bo, bp, bq, br, bs, bt, bu, G int32
	var c, aE, aF, aG, aH, aI, A, bv, bw, bx, by, bz, bA, bB, e, bC int32
	var bD, B, ao, Q, ap, C, bE, R, bF, bG, bH, bI, y, S, f, H int32
	var g, bJ, aJ, aK, bK, bL, aq, bM, bN, T, bO, bP, bQ, I, J, bR int32
	var aL, bS, bT, aM, bU, U, bV, aN, V, bW, aO, aP, W, K, bX, bY int32
	var bZ, i, b0, b1, aQ, b2, L, b3, ar, aR, aS, aT, X, Y, Z, b4 int32
	var as, b5, aU, b6, aV, aW, at, b7, aX, aY, au, av, aZ, a0, a1, a2 int32
	var a3, aw, ax, a4, a5, a6, aa, d, j, z, k, b8, a7, D, ab, b9 int32
	var ca, ac, cb, cc, ad, cd, ce, cf, ay, cg, ch, ci, cj, ck, a8, a9 int32
	var ba, az, cl, cm, ae, cn, co, N, O, cp, cq, af, cr, cs, ag, ct int32
	var cu, cv, aA, cw, cx, cy, cz, cA, bb, bc, bd, cB, cC, ah, cD, cE int32
	var cF, be, cG, ai, E, cH, cI, aj, cJ, cK, cL, aB, cM, cN, cO, cP int32
	var cQ, bf, bg, bh, cR, cS, ak, cT, cU, cV, aC, al, am, cW, an, cX int32
	var l, n, o, p, q, r, s, t, cY, cZ, c0, c1, c2, c3, u, c4 int32
	var c5, c6 int32
	var c7, F, aD, P, v, w int64
	_, _, _, _, _, _ = ch, cj, cx, cz, cN, cP
	x = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	G = l0
	c = l1
	aE = x
	aF = x
	aG = x
	aH = x
	aI = x
	F = 0
	A = x
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	e = x
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	Q = aE
	ap = aF
	C = aI
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	y = G
	S = Q
	f = ap
	H = aG
	g = aH
n:
	bJ = m.G1
	aJ = 0
	if base.B2i32(bJ == aJ)|base.B2i32(e == aJ) != 0 {
		goto o
	}
	aq = S
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	T = aq
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	I = T
	J = H
t:
	bR = m.G1
	if J != 0 {
		goto u
	}
	aL = 1
v:
	if aL == 0 {
		V = J
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	U = J
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	V = U
d:
	bW = m.G1
	if bW == 0 {
		goto z
	}
	W = y
	P = F
	K = A
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = V
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	a4 = W
	a5 = I
	a6 = g
E:
	aa = a4
	d = a5
	j = i
	z = a6
	v = P
	k = K
b:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	D = aa
	ab = f
G:
	b9 = m.G1
	if b9 == 0 {
		goto H
	}
	ac = ab
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	ad = ac
K:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	ay = z
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
	a9 = ad
O:
	ba = a9
	az = ay
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	ae = ba
R:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	N = ae
	O = az
U:
	cp = m.G1
	if cp == 0 {
		goto V
	}
	af = D
W:
	cr = m.G1
	if cr == 0 {
		goto X
	}
	ag = af
Y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	aA = ag
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	bc = aA
ac:
	bd = bc
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	ah = bd
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	ai = ah
	E = c
aj:
	cH = m.G1
	if cH == 0 {
		goto ak
	}
	aj = ai
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	aB = aj
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bg = aB
ap:
	bh = bg
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	ak = bh
as:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		an = d
		goto c
	}
	aC = ak
	al = E
	am = d
e:
	cW = m.G1
	if cW == 0 {
		goto av
	}
aw:
	an = am
c:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	br = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c7 = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = bn
	c = bu
	aE = bo
	aF = bp
	aG = bq
	aH = br
	aI = bs
	F = c7
	A = bt
	goto h
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = t
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 40
	m.StepsLeft = b
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto j
k:
	bD = m.G0
	B = bD - 32
	m.G0 = B
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = ao
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(B))) = aD
	Q = ao
	ap = base.B2i32(c == ao)
	C = B
	goto l
m:
	if ap != 0 {
		aC = G
		al = c
		am = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if R == 0 {
		aC = G
		al = c
		am = Q
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = bI
	S = bG
	f = R
	H = bH
	g = bF
	goto n
o:
	aK = 0
	m.StepsLeft = b - 1
	bK = Fn3679(m, C, 2, S, H, aK)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		l = y
		n = c
		o = S
		p = f
		q = H
		r = g
		w = F
		s = A
		t = aK
		goto a
	}
	aq = bK
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = bN
	goto r
s:
	if T != 0 {
		aa = y
		d = T
		j = H
		z = g
		v = F
		k = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, _consts[36]))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = bQ
	J = bP
	goto t
u:
	aL = bR
	goto v
w:
	m.StepsLeft = b - 1
	bT = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bU = m.G1
	if bU == aM {
		l = y
		n = c
		o = I
		p = f
		q = J
		r = g
		w = F
		s = A
		t = aM
		goto a
	}
	U = bT
	goto x
y:
	aN = base.B2i32(U == 0)
	if U == 0 {
		V = aN
		goto d
	}
	aa = y
	d = 7
	j = aN
	z = g
	v = F
	k = A
	goto b
z:
	aO = y + g
	aP = aO << 2
	W = aP
	P = base.I64_extend_i32_u(aP)
	K = aO
	goto A
B:
	m.StepsLeft = b - 1
	bY = Fn2177(m, I, P)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		l = W
		n = c
		o = I
		p = f
		q = V
		r = g
		w = P
		s = K
		t = 2
		goto a
	}
	i = bY
	goto C
D:
	if i == 0 {
		goto ay
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = b1 << 2
	if aQ != 0 {
		goto az
	}
aA:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = base.B2i32(L <= 0)
	if L <= 0 {
		aw = b3
		ax = g
		goto f
	}
	ar = L & 3
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = 0
	if 4 <= uint32(L) {
		goto aB
	}
	aX = aS
aC:
	aY = aX << 2
	au = aY + i
	av = aR + aY
	aZ = ar
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a0
	a1 = 4
	a2 = au + a1
	a3 = aZ - 1
	if a3 != 0 {
		au = a2
		av = av + a1
		aZ = a3
		goto aD
	}
	aw = a2
	ax = a0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	a4 = aw
	a5 = 0
	a6 = ax
	goto E
ay:
	aa = W
	d = 7
	j = i
	z = g
	v = P
	k = K
	goto b
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, i+b2<<2, i, aQ)
	goto aA
aB:
	aT = aS
	X = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X + i
	Z = X + aR
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	as = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(Z+as)))
	*(*int32)(unsafe.Add(a, uint32(Y+as))) = b5
	aU = 8
	b6 = *(*int32)(unsafe.Add(a, uint32(Z+aU)))
	*(*int32)(unsafe.Add(a, uint32(Y+aU))) = b6
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(Z+aV)))
	*(*int32)(unsafe.Add(a, uint32(Y+aV))) = aW
	at = aT + as
	if L&2147483644 != at {
		aT = at
		X = X + 16
		goto aE
	}
	b7 = base.B2i32(ar == 0)
	if ar == 0 {
		aw = b7
		ax = aW
		goto f
	}
	aX = at
	goto aC
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = a7
	ab = base.B2i32(a7 == 0)
	goto G
H:
	if ab != 0 {
		N = ab
		O = z
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = base.B2i32(ca == 0)
	goto I
J:
	if ac != 0 {
		ba = ac
		az = z
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = cc
	goto K
L:
	m.StepsLeft = b - 1
	ce = m.T0[ad].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = D
		n = c
		o = d
		p = ad
		q = j
		r = z
		w = v
		s = k
		t = 3
		goto a
	}
	ay = ce
	goto M
N:
	ch = 20090600
	ci = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ci - ay
	cj = 20090636
	ck = *(*int32)(unsafe.Add(a, _consts[15]))
	a8 = ck - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a8
	a9 = a8
	goto O
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[16]))
	ae = cm
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = D
		n = c
		o = d
		p = ae
		q = j
		r = az
		w = v
		s = k
		t = 4
		goto a
	}
	goto T
V:
	cq = *(*int32)(unsafe.Add(a, _consts[12]))
	af = base.B2i32(cq == 0)
	goto W
X:
	if af != 0 {
		bd = af
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = cs
	goto Y
Z:
	m.StepsLeft = b - 1
	cu = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = ag
		n = c
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 5
		goto a
	}
	aA = cu
	goto aa
ab:
	cx = 20090600
	cy = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cy - aA
	cz = 20090636
	cA = *(*int32)(unsafe.Add(a, _consts[15]))
	bb = cA - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bb
	bc = bb
	goto ac
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = cC
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = ah
		n = c
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 6
		goto a
	}
	goto ah
ai:
	be = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if be == 0 {
		an = d
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = base.B2i32(cG == 0)
	E = be
	goto aj
ak:
	if ai != 0 {
		bh = ai
		goto aq
	}
	cI = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = cI
	goto al
am:
	m.StepsLeft = b - 1
	cK = m.T0[aj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		l = aj
		n = E
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 7
		goto a
	}
	aB = cK
	goto an
ao:
	cN = 20090600
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cO - aB
	cP = 20090636
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = cQ - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = bf
	bg = bf
	goto ap
ar:
	cS = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = cS
	goto as
at:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = ak
		n = E
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 8
		goto a
	}
	goto au
av:
	if al == 0 {
		an = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = al
	goto aw
ax:
	m.G0 = C + 32
	m.StepsLeft = b
	return an
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a8, a9, ba, bb, bc, p, bd, be, bf, bg, bh, bi, c, d, ac int32
	var ay, w, az, bj, bk, bl, bm, bn, bo, bp, e, bq, br, aA, bs, bt int32
	var bu, f, I, A, bv, bw, B, bx, aB, by, aC, bz, bA, J, bB, aD int32
	var ad, bC, bD, aE, bE, K, bF, aF, ae, bG, L, bH, bI, af, aG, aH int32
	var aI, aJ, ag, ah, bJ, ai, aK, C, N, bK, aL, bL, bM, x, D, bN int32
	var aM, bO, bP, bQ, O, bR, aN, aj, bS, bT, bU, q, bV, aO, ak, al int32
	var bW, am, an, bX, aP, E, r, bY, aQ, bZ, b0, y, F, b1, aR, b2 int32
	var b3, b4, P, b5, aS, ao, b6, b7, b8, s, b9, aT, ap, aq, ca, ar int32
	var as, cb, cc, o, Q, cd, aU, at, ce, cf, cg, g, ch, ci, R, cj int32
	var S, ck, cl, cm, T, cn, aV, co, cp, U, cq, au, aW, cr, aX, cs int32
	var ct, aY, aZ, cu, cv, V, cw, cx, W, cy, cz, cA, av, cB, cC, cD int32
	var cE, cF, a0, a1, a2, cG, cH, X, cI, cJ, a3, a4, cK, cL, cM, cN int32
	var aw, cO, a5, cP, cQ, cR, h, i, j, k, l, cS, cT, cU, cV, cW int32
	var cX, t, cY, cZ, c0 int32
	var c1, G, Y, u, Z, aa, v, ab, a6, z, a7, c2, ax, n int64
	_, _, _ = cC, cE, cP
	H = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	c = l0
	d = l1
	ac = l2
	ay = H
	w = H
	G = 0
	az = H
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	e = H
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	f = ac
	I = ay
	A = az
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	B = I
o:
	bx = m.G1
	if B != 0 {
		goto p
	}
	aB = 1
q:
	if aB != 0 {
		goto r
	}
	ad = B
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	K = ad
u:
	bF = m.G1
	if K != 0 {
		goto v
	}
	aF = 1
w:
	if aF == 0 {
		L = K
		goto x
	}
	ae = K
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	L = ae
x:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	aJ = w
B:
	ag = L
	ah = aJ
c:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	C = ag
	N = ah
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	x = C
	D = N
	u = G
F:
	bN = m.G1
	if D != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aj = D
J:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	q = x
L:
	bV = m.G1
	if bV == 0 {
		goto M
	}
	ak = q
	al = aj
d:
	bW = m.G1
	if bW == 0 {
		goto N
	}
O:
	am = ak
	an = al
	Z = u
e:
	bX = m.G1
	if bX == 0 {
		goto P
	}
	E = am
	r = an
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	y = f
	F = E
	v = Z
S:
	b1 = m.G1
	if F != 0 {
		goto T
	}
	aR = 1
U:
	if aR != 0 {
		goto V
	}
	ao = F
W:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	s = y
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	ap = s
	aq = ao
f:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
ab:
	ar = ap
	as = aq
	ab = v
g:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	o = ar
	Q = as
ad:
	cd = m.G1
	if cd == 0 {
		goto ae
	}
	at = Q
	z = ab
af:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	g = at
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
	R = r
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	S = R
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	T = S
an:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
	U = T
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	aW = U
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
	aX = aW
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	aY = aX
av:
	aZ = aY
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	V = aZ
ay:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	W = V
aA:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
	av = W
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	a1 = av
aE:
	a2 = a1
aF:
	cG = m.G1
	if cG == 0 {
		goto aG
	}
	X = a2
aH:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
aJ:
	a3 = g
	a4 = X
	a7 = z
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
	aw = c
	ax = a7
aM:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 10) != 0 {
		goto aN
	}
b:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c1 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bd
	d = bi
	ac = be
	ay = bg
	w = bf
	G = c1
	az = bh
	goto i
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = l
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = A
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 32
	m.StepsLeft = b
	return
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto k
l:
	br = m.G0
	aA = br - 16
	m.G0 = aA
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+124))
	base.MemoryFill(m, d, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = bt + 20
	I = bu
	A = aA
	goto m
n:
	if I != 0 {
		ag = I
		ah = w
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, _consts[36]))
	B = bw
	goto o
p:
	aB = bx
	goto q
r:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(e == aC) != 0 {
		goto aQ
	}
	J = B
aR:
	bB = m.G1
	if J != 0 {
		goto aS
	}
	aD = 1
aT:
	if aD == 0 {
		ae = J
		goto y
	}
	ad = J
	goto s
aQ:
	m.StepsLeft = b - 1
	bz = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = c
		i = f
		j = B
		k = w
		n = G
		l = 0
		goto a
	}
	J = bz
	goto aR
aS:
	aD = bB
	goto aT
t:
	m.StepsLeft = b - 1
	bD = Fn2177(m, 0, 32)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bE = m.G1
	if bE == aE {
		h = c
		i = f
		j = ad
		k = w
		n = G
		l = aE
		goto a
	}
	K = bD
	goto u
v:
	aF = bF
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	ag = ae
	ah = w
	goto c
A:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	af = bI << 5
	aG = 32 - af
	if aG != 0 {
		goto aU
	}
	aI = af
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = L
	aJ = aI
	goto B
aU:
	aH = L + af
	base.MemoryFill(m, aH, int32(0), aG)
	aI = aH
	goto aV
C:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+58)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	C = aK
	N = base.B2i32(uint32(f) <= uint32(aK))
	goto D
E:
	if N != 0 {
		am = C
		an = N
		Z = G
		goto e
	}
	if C != 0 {
		goto aW
	}
	aL = 64
aX:
	Y = base.I64_extend_i32_s(aL)
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(Y) < uint64(base.I64_extend_i32_u(f)) {
		Y = Y << 1
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, _consts[36]))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = bM
	D = bL
	u = Y
	goto F
aW:
	aL = C
	goto aX
G:
	aM = bN
	goto H
I:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 2) != 0 {
		goto aZ
	}
	O = D
a0:
	bR = m.G1
	if O != 0 {
		goto a1
	}
	aN = 1
a2:
	if aN == 0 {
		ak = x
		al = O
		goto d
	}
	aj = O
	goto J
aZ:
	m.StepsLeft = b - 1
	bP = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = c
		i = f
		j = x
		k = D
		n = u
		l = 2
		goto a
	}
	O = bP
	goto a0
a1:
	aN = bR
	goto a2
K:
	m.StepsLeft = b - 1
	bT = Fn2177(m, x, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = c
		i = f
		j = x
		k = aj
		n = u
		l = 3
		goto a
	}
	q = bT
	goto L
M:
	aO = base.B2i32(q == 0)
	if q == 0 {
		ak = q
		al = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(u)
	am = q
	an = aO
	Z = u
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto O
P:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = aP
	r = base.B2i32(uint32(f) <= uint32(aP))
	goto Q
R:
	if r != 0 {
		ar = f
		as = E
		ab = Z
		goto g
	}
	if E != 0 {
		goto a3
	}
	aQ = 64
a4:
	aa = base.I64_extend_i32_s(aQ)
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aa) < uint64(base.I64_extend_i32_u(f)) {
		aa = aa << 1
		goto a5
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[36]))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = b0
	F = bZ
	v = aa
	goto S
a3:
	aQ = E
	goto a4
T:
	aR = b1
	goto U
V:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto a6
	}
	P = F
a7:
	b5 = m.G1
	if P != 0 {
		goto a8
	}
	aS = 1
a9:
	if aS == 0 {
		ap = y
		aq = P
		goto f
	}
	ao = P
	goto W
a6:
	m.StepsLeft = b - 1
	b3 = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		h = c
		i = y
		j = F
		k = r
		n = v
		l = 4
		goto a
	}
	P = b3
	goto a7
a8:
	aS = b5
	goto a9
X:
	m.StepsLeft = b - 1
	b7 = Fn2177(m, y, v)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = c
		i = y
		j = ao
		k = r
		n = v
		l = 5
		goto a
	}
	s = b7
	goto Y
Z:
	aT = base.B2i32(s == 0)
	if s == 0 {
		ap = s
		aq = aT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(v)
	ar = s
	as = aT
	ab = v
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto ab
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	o = c + 68
	Q = cc
	goto ad
ae:
	if Q != 0 {
		a3 = Q
		a4 = r
		a7 = ab
		goto aK
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = a6
	at = aU
	z = a6
	goto af
ag:
	m.StepsLeft = b - 1
	cf = Fn2195(m, 16972074, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		h = c
		i = o
		j = at
		k = r
		n = z
		l = 6
		goto a
	}
	g = cf
	goto ah
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = ci
	goto aj
ak:
	if R != 0 {
		aX = R
		goto at
	}
	S = base.B2i32(g == 0)
	goto al
am:
	if S != 0 {
		aW = S
		goto ar
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	T = cm
	goto an
ao:
	aV = 0
	m.StepsLeft = b - 1
	co = Fn2221(m, T, g, -1, 165, aV, o, aV)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = c
		i = o
		j = g
		k = T
		n = z
		l = 7
		goto a
	}
	U = co
	goto ap
aq:
	if U == 1 {
		goto ba
	}
	au = U
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	aZ = au
	goto aw
ba:
	au = 11
	goto bb
as:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto b
au:
	ct = base.B2i32(g == 0)
	if g == 0 {
		goto b
	}
	aY = ct
	goto av
ax:
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	V = base.B2i32(cv == 0)
	goto ay
az:
	if V != 0 {
		a2 = V
		goto aF
	}
	cx = *(*int32)(unsafe.Add(a, _consts[13]))
	W = cx
	goto aA
aB:
	m.StepsLeft = b - 1
	cz = m.T0[W].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = c
		i = o
		j = g
		k = W
		n = z
		l = 8
		goto a
	}
	av = cz
	goto aC
aD:
	cC = 20090600
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = cD - av
	cE = 20090636
	cF = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = cF - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a0
	a1 = a0
	goto aE
aG:
	cH = *(*int32)(unsafe.Add(a, _consts[16]))
	X = cH
	goto aH
aI:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = c
		i = o
		j = g
		k = X
		n = z
		l = 9
		goto a
	}
	goto aJ
aL:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cL != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = cN
	ax = c2
	goto aM
aN:
	a5 = 1
	m.StepsLeft = b - 1
	cP = Fn2364(m, aw, a5, ax)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a5 {
		h = aw
		i = o
		j = a3
		k = a4
		n = ax
		l = 10
		goto a
	}
	goto b
aO:
	m.G0 = A + 16
	goto aP
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bB, bC, bD, bE, bF, x, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, c, w, h, B, C, U, aQ, aR, P, aS, bQ, bR, bS, bT, bU int32
	var bV, bW, e, bX, bY, aT, bZ, at, Q, b0, b1, d, V, b2, aU, au int32
	var b3, aV, b4, b5, y, b6, b7, W, b8, X, b9, ca, cb, Y, cc, aW int32
	var cd, aX, ce, R, cf, cg, av, aY, ch, aZ, ci, cj, a0, a1, Z, ck int32
	var cl, aa, cm, cn, ab, co, cp, cq, aw, cr, cs, a2, ct, cu, a3, a4 int32
	var a5, a6, ax, cv, cw, ac, cx, cy, cz, a7, a8, a9, ba, ay, cA, cB int32
	var f, z, cC, cD, cE, ad, cF, cG, I, cH, bb, cI, cJ, D, cK, ae int32
	var cL, af, cM, cN, cO, cP, ag, cQ, az, cR, cS, cT, cU, cV, bc, cW int32
	var cX, u, ah, cY, cZ, c0, c1, c2, c3, c4, bd, c5, c6, ai, be, c7 int32
	var c8, bf, aj, c9, bg, da, aA, aB, aC, db, bh, dc, dd, bi, de, df int32
	var dg, dh, di, dj, dk, dl, bj, dm, dn, do, aD, dp, bk, aE, E, F int32
	var dq, dr, G, ds, dt, du, bl, dv, dw, ak, dx, dy, dz, bm, dA, dB int32
	var al, dC, dD, dE, bn, dF, bo, am, g, dG, dH, S, H, dI, bp, dJ int32
	var dK, dL, T, dM, dN, dO, N, dP, aF, dQ, dR, dS, dT, aG, dU, dV int32
	var dW, dX, dY, bq, dZ, d0, v, an, d1, d2, d3, d4, d5, d6, d7, br int32
	var d8, d9, ao, bs, ea, eb, bt, ap, ec, bu, ed, aH, aI, aJ, ee, bv int32
	var ef, eg, bw, eh, ei, ej, ek, el, em, en, eo, bx, ep, eq, er, aK int32
	var es, by, aL, aM, aq, et, eu, aN, ev, ew, ex, ey, i, j, k, l int32
	var n, o, p, q, r, s, ez, eA, eB, eC, eD, eE, A, eF, eG, eH int32
	var eI, aO, bz, O, ar, K, aP, as, J, eJ, bA, t int64
	_, _, _ = cs, ct, ew
	L = 0
	bB = m.G1
	if bB == 2 {
		goto i
	}
	c = l0
	w = l1
	h = l2
	B = l3
	C = l4
	U = L
	aQ = L
	aR = L
	aO = 0
	P = L
	aS = L
j:
	bQ = m.G1
	if bQ == 2 {
		goto k
	}
	e = L
l:
	bX = m.G1
	if bX == 0 {
		goto m
	}
	at = aQ
	Q = aS
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	d = at
	V = aR
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	au = V
	O = aO
r:
	b3 = m.G1
	aV = 0
	if base.B2i32(b3 == aV)|base.B2i32(e == aV) != 0 {
		goto s
	}
	y = au
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	W = U
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	X = W
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	Y = X
z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	R = Y
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	aY = R
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	aZ = aY
F:
	ci = m.G1
	if ci == 0 {
		goto G
	}
	a0 = aZ
H:
	a1 = a0
	Z = P
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	aa = a1
K:
	cm = m.G1
	if cm == 0 {
		goto L
	}
	ab = aa
M:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	aw = ab
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	a4 = aw
	a5 = Z
Q:
	a6 = a4
	ax = a5
R:
	cv = m.G1
	if cv == 0 {
		goto S
	}
	ac = a6
T:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
V:
	cz = m.G1
	if cz == 0 {
		goto W
	}
	a8 = y
X:
	a9 = ac
	ba = a8
	ar = O
	ay = ax
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	f = a9
	z = ba
aa:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
	ad = ay
ac:
	cF = m.G1
	if cF == 0 {
		goto ad
	}
	K = ar
	I = ad
ae:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
	D = C
ag:
	cK = m.G1
	if cK == 0 {
		goto ah
	}
	af = B
ai:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
ak:
	cO = m.G1
	if cO == 0 {
		goto al
	}
	ag = af
am:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
	bk = ag
ao:
	aE = bk
	E = D
	aP = K
	F = I
e:
	dq = m.G1
	if dq == 0 {
		goto ap
	}
	G = aE
	as = aP
aq:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	bl = w
as:
	dv = m.G1
	if dv == 0 {
		goto at
	}
	ak = bl
	J = as
au:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
	bm = ak
aw:
	dA = m.G1
	if dA == 0 {
		goto ax
	}
	al = bm
ay:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	bn = al
aA:
	dF = m.G1
	if dF == 0 {
		goto aB
	}
	am = bn
	g = d
aC:
	dG = m.G1
	if dG == 0 {
		goto aD
	}
	S = am
	H = h
aE:
	dI = m.G1
	if S != 0 {
		goto aF
	}
	bp = 1
aG:
	if bp != 0 {
		goto aH
	}
aI:
	dL = m.G1
	if dL != 0 {
		goto aJ
	}
	T = 0
aK:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 12) != 0 {
		goto aL
	}
	N = S
aM:
	dP = m.G1
	if dP == 0 {
		goto aN
	}
aO:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
	by = T
aQ:
	aL = N
	aM = H
	aq = by
f:
	et = m.G1
	if et == 0 {
		goto aR
	}
	aN = c
aS:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
b:
	ey = m.G1
	if ey == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 48
	bF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+28))
	eI = *(*int64)(unsafe.Add(a, uint32(x)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+40))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bG
	w = bP
	h = bH
	B = bI
	C = bJ
	U = bK
	aQ = bL
	aR = bM
	aO = eI
	P = bN
	aS = bO
	goto j
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = s
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = Q
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 48
	m.StepsLeft = b
	return
k:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	e = bW
	goto l
m:
	bY = m.G0
	aT = bY - 16
	m.G0 = aT
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	at = bZ
	Q = aT
	goto n
o:
	if at != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	d = c + 92
	V = b1
	goto p
q:
	if V != 0 {
		a9 = U
		ba = V
		ar = aO
		ay = P
		goto Y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = bz
	au = aU
	O = bz
	goto r
s:
	m.StepsLeft = b - 1
	b4 = Fn2195(m, 16972317, Q)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		i = c
		j = w
		k = h
		l = B
		n = C
		o = U
		p = d
		q = au
		t = O
		r = P
		s = 0
		goto a
	}
	y = b4
	goto t
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	W = b7
	goto v
w:
	if W != 0 {
		aZ = W
		goto F
	}
	X = base.B2i32(y == 0)
	goto x
y:
	if X != 0 {
		aY = X
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	Y = cb
	goto z
A:
	aW = 0
	m.StepsLeft = b - 1
	cd = Fn2221(m, Y, y, -1, 165, aW, d, aW)
	a = m.M
	b = m.StepsLeft
	aX = 1
	ce = m.G1
	if ce == aX {
		i = c
		j = w
		k = h
		l = B
		n = C
		o = Y
		p = d
		q = y
		t = O
		r = P
		s = aX
		goto a
	}
	R = cd
	goto B
C:
	cg = base.B2i32(R == 1)
	if R == 1 {
		goto aW
	}
	av = R
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	a1 = av
	Z = cg
	goto I
aW:
	av = 11
	goto aX
E:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 7
	goto b
G:
	cj = base.B2i32(y == 0)
	if y == 0 {
		goto b
	}
	a0 = cj
	goto H
J:
	cl = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = base.B2i32(cl == 0)
	goto K
L:
	if aa != 0 {
		a6 = aa
		ax = Z
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cn
	goto M
N:
	m.StepsLeft = b - 1
	cp = m.T0[ab].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = c
		j = w
		k = h
		l = B
		n = C
		o = ab
		p = d
		q = y
		t = O
		r = Z
		s = 2
		goto a
	}
	aw = cp
	goto O
P:
	cs = 20090600
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = a2 - aw
	ct = 20090636
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	a3 = cu - 1
	*(*int32)(unsafe.Add(a, _consts[15])) = a3
	a4 = a3
	a5 = a2
	goto Q
S:
	cw = *(*int32)(unsafe.Add(a, _consts[16]))
	ac = cw
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = c
		j = w
		k = h
		l = B
		n = C
		o = ac
		p = d
		q = y
		t = O
		r = ax
		s = 3
		goto a
	}
	goto V
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a7 != 0 {
		goto b
	}
	a8 = a7
	goto X
Z:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	f = cB
	z = 0
	goto aa
ab:
	m.StepsLeft = b - 1
	cD = Fn2361(m, f, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = c
		j = w
		k = h
		l = B
		n = C
		o = f
		p = d
		q = z
		t = ar
		r = ay
		s = 4
		goto a
	}
	ad = cD
	goto ac
ad:
	if ad != 0 {
		aE = B
		E = C
		aP = ar
		F = ad
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+100))
	K = base.I64_extend_i32_s(C)
	I = cG
	goto ae
af:
	bb = 0
	m.StepsLeft = b - 1
	cI = Fn2238(m, I, B, K, bb, bb)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		i = c
		j = w
		k = h
		l = B
		n = C
		o = f
		p = d
		q = z
		t = K
		r = I
		s = 5
		goto a
	}
	D = cI
	goto ag
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+80)))
	*(*uint8)(unsafe.Add(a, uint32(I)+18)) = uint8(cL)
	if D == 0 {
		aE = ae
		E = D
		aP = K
		F = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = D
	af = ae
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2242(m, af, D)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		i = c
		j = w
		k = h
		l = af
		n = D
		o = f
		p = d
		q = z
		t = K
		r = I
		s = 6
		goto a
	}
	goto ak
al:
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = cP
	goto am
an:
	az = 0
	cR = m.G1
	if cR == 2 {
		goto aY
	}
	u = ag
	ah = D
aZ:
	cY = m.G1
	if cY == 2 {
		goto a0
	}
	bd = az
a1:
	c5 = m.G1
	if c5 == 0 {
		goto a2
	}
	ai = az
	be = az
a3:
	c7 = m.G1
	if c7 == 0 {
		goto a4
	}
	aC = ah
a5:
	db = m.G1
	bh = 0
	if base.B2i32(db == bh)|base.B2i32(bd == bh) != 0 {
		goto a6
	}
a7:
	dd = m.G1
	if dd == 0 {
		goto a8
	}
	bi = aC
a9:
	de = m.G1
	if de == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dp = m.G1
	if dp == 1 {
		i = c
		j = w
		k = h
		l = ag
		n = D
		o = f
		p = d
		q = z
		t = K
		r = I
		s = 7
		goto a
	}
	bk = aD
	goto ao
aY:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bc)))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	u = cW
	ah = cX
	goto aZ
bb:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = u
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aC
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	aD = 0
	goto c
a0:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bd = c4
	goto a1
a2:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	ai = c6
	be = base.B2i32(ah == 3082)
	goto a3
a4:
	if be|ai&255 == 0 {
		bi = ah
		goto a9
	}
	c8 = base.B2i32(ai&255 == 0)
	if ai&255 == 0 {
		aB = c8
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)+220))
	if bf != 0 {
		aB = bf
		goto g
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+320)) = aj
	*(*uint8)(unsafe.Add(a, uint32(u)+83)) = uint8(aj)
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+328))
	bg = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(u)+328)) = bg
	if bg == aj {
		goto bc
	}
	aA = aj
bd:
	*(*uint16)(unsafe.Add(a, uint32(u)+332)) = uint16(aA)
	aB = aA
g:
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = 7
	aC = aB
	goto a5
bc:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(u)+334)))
	aA = da
	goto bd
a6:
	m.StepsLeft = b - 1
	Fn2242(m, u, 7)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto bb
	}
	goto a7
a8:
	aD = 7
	goto c
ba:
	df = *(*int32)(unsafe.Add(a, uint32(u)+72))
	aD = bi & df
	goto c
ap:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	G = dr
	as = base.I64_extend_i32_s(w)
	goto aq
ar:
	m.StepsLeft = b - 1
	dt = Fn2364(m, G, 2, as)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		i = c
		j = w
		k = h
		l = G
		n = E
		o = f
		p = d
		q = z
		t = as
		r = F
		s = 8
		goto a
	}
	bl = dt
	goto as
at:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = dw
	J = base.I64_extend_i32_s(h)
	goto au
av:
	m.StepsLeft = b - 1
	dy = Fn2364(m, ak, 3, J)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = c
		j = ak
		k = h
		l = G
		n = E
		o = f
		p = d
		q = z
		t = J
		r = F
		s = 9
		goto a
	}
	bm = dy
	goto aw
ax:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	al = dB
	goto ay
az:
	m.StepsLeft = b - 1
	dD = Fn2222(m, al)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = c
		j = al
		k = h
		l = G
		n = E
		o = f
		p = d
		q = z
		t = J
		r = F
		s = 10
		goto a
	}
	bn = dD
	goto aA
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	am = base.B2i32(bo == 0)
	g = bo
	goto aC
aD:
	if am != 0 {
		aL = am
		aM = h
		aq = z
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	eJ = *(*int64)(unsafe.Add(a, uint32(g)+136))
	S = base.B2i32(eJ <= 0)
	H = dH
	goto aE
aF:
	bp = dI
	goto aG
aH:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 11) != 0 {
		goto be
	}
bf:
	goto aI
be:
	m.StepsLeft = b - 1
	Fn2231(m, H, g)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = c
		j = S
		k = H
		l = G
		n = E
		o = f
		p = g
		q = z
		t = J
		r = F
		s = 11
		goto a
	}
	goto bf
aJ:
	T = z
	goto aK
aL:
	m.StepsLeft = b - 1
	dN = Fn2232(m, g)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = c
		j = S
		k = H
		l = G
		n = E
		o = f
		p = g
		q = T
		t = J
		r = F
		s = 12
		goto a
	}
	N = dN
	goto aM
aN:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aF
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+151)) = uint8(dQ)
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bA
	dR = 65282
	*(*uint16)(unsafe.Add(a, uint32(g)+148)) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aF
	if N == aF {
		goto bg
	}
bh:
	goto aO
bg:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(H)+83)))
	if dS == 0 {
		aL = N
		aM = H
		aq = T
		goto f
	}
	goto bh
aP:
	aG = 0
	dU = m.G1
	if dU == 2 {
		goto bi
	}
	v = H
	an = N
bj:
	d1 = m.G1
	if d1 == 2 {
		goto bk
	}
	br = aG
bl:
	d8 = m.G1
	if d8 == 0 {
		goto bm
	}
	ao = aG
	bs = aG
bn:
	ea = m.G1
	if ea == 0 {
		goto bo
	}
	aJ = an
bp:
	ee = m.G1
	bv = 0
	if base.B2i32(ee == bv)|base.B2i32(br == bv) != 0 {
		goto bq
	}
br:
	eg = m.G1
	if eg == 0 {
		goto bs
	}
	bw = aJ
bt:
	eh = m.G1
	if eh == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	es = m.G1
	if es == 1 {
		i = c
		j = N
		k = H
		l = G
		n = E
		o = f
		p = g
		q = T
		t = J
		r = F
		s = 13
		goto a
	}
	by = aK
	goto aQ
bi:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	v = dZ
	an = d0
	goto bj
bv:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = v
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aJ
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	aK = 0
	goto d
bk:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	br = d7
	goto bl
bm:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	ao = d9
	bs = base.B2i32(an == 3082)
	goto bn
bo:
	if bs|ao&255 == 0 {
		bw = an
		goto bt
	}
	eb = base.B2i32(ao&255 == 0)
	if ao&255 == 0 {
		aI = eb
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)+220))
	if bt != 0 {
		aI = bt
		goto h
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(v)+320)) = ap
	*(*uint8)(unsafe.Add(a, uint32(v)+83)) = uint8(ap)
	ec = *(*int32)(unsafe.Add(a, uint32(v)+328))
	bu = ec - 1
	*(*int32)(unsafe.Add(a, uint32(v)+328)) = bu
	if bu == ap {
		goto bw
	}
	aH = ap
bx:
	*(*uint16)(unsafe.Add(a, uint32(v)+332)) = uint16(aH)
	aI = aH
h:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 7
	aJ = aI
	goto bp
bw:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(v)+334)))
	aH = ed
	goto bx
bq:
	m.StepsLeft = b - 1
	Fn2242(m, v, 7)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bv
	}
	goto br
bs:
	aK = 7
	goto d
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(v)+72))
	aK = bw & ei
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	eu = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aN = eu
	goto aS
aT:
	m.StepsLeft = b - 1
	ew = Fn2361(m, aN, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = aN
		j = aL
		k = aM
		l = G
		n = E
		o = f
		p = g
		q = aq
		t = J
		r = F
		s = 14
		goto a
	}
	goto b
aU:
	m.G0 = Q + 16
	goto aV
}
func Fn3779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bC, bD, bE, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, d, G, H, aR, aS, aT, aU, I, J, aV, K int32
	var L, N, O, bV, bW, bX, bY, bZ, b0, b1, n, b2, b3, aW, aX, b4 int32
	var b5, aY, az, c, P, ag, j, b6, b7, ah, b8, aZ, ai, Q, b9, ca int32
	var aj, cb, cc, R, cd, a0, a1, ce, cf, a2, cg, ch, a3, a4, aA, ci int32
	var cj, ck, ak, al, cl, cm, a5, cn, aB, co, a6, aC, aD, cp, cq, a7 int32
	var cr, a8, cs, a9, ba, aE, aF, ct, cu, cv, aG, bb, aH, cw, cx, cy int32
	var am, cz, bc, bd, be, bf, k, o, aI, bg, p, B, h, i, cA, cB int32
	var cC, cD, aJ, aK, cE, aL, cF, cG, an, C, ao, cH, cI, cJ, ap, cK int32
	var bh, cL, cM, cN, S, T, D, l, cO, bi, cP, cQ, cR, aq, cS, bj int32
	var bk, cT, bl, U, ar, as, cU, cV, cW, V, W, cX, cY, cZ, aM, c0 int32
	var at, bm, bn, c1, c2, c3, c4, c5, c6, au, av, aw, ax, c7, c8, c9 int32
	var bo, X, Y, Z, aa, ab, ac, da, ad, bp, bq, br, bs, bt, db, dc int32
	var E, dd, de, ay, df, aN, dg, dh, bu, aO, bv, di, bw, bx, dj, dk int32
	var dl, dm, by, bz, aP, q, r, s, t, u, v, w, x, y, z, dn int32
	var do, dp, dq, dr, ds, f, dt, du, dv int32
	var dw, ae, dx, dy, aQ, bA, dz, bB, af, F, A int64
	g = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	d = l0
	G = l1
	H = l2
	aR = g
	aS = g
	aT = g
	aU = g
	I = g
	J = g
	aV = g
	K = g
	ae = 0
	L = g
	N = g
	O = g
g:
	bV = m.G1
	if bV == 2 {
		goto h
	}
	n = g
i:
	b2 = m.G1
	if b2 == 0 {
		goto j
	}
	az = aR
	c = aS
	P = aT
	ag = aU
	j = aV
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	ah = az
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	ai = ah
	Q = ag
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	aj = ai
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	R = aj
s:
	cd = m.G1
	a0 = 0
	if base.B2i32(cd == a0)|base.B2i32(n == a0) != 0 {
		goto t
	}
	aQ = ae
u:
	cf = m.G1
	if cf == 0 {
		aA = R
		af = aQ
		goto d
	}
	a2 = R
	bA = aQ
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	a4 = a2
	bB = bA
x:
	aA = a4
	af = bB
d:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ak = aA
	al = P
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	aB = ak
B:
	co = m.G1
	if co == 0 {
		E = aB
		goto b
	}
	a6 = aB
	aC = al
	aD = Q
	F = af
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	aH = a6
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	am = aH
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	bd = aC
	be = aD
I:
	bf = am
	k = bd
	o = be
	aI = I
	bg = J
	p = K
	B = L
	h = N
	i = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto K
	}
	aJ = bf
	aK = bg
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	an = aJ
	C = aI
	ao = aK
N:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	ap = an
P:
	cK = m.G1
	if cK == 0 {
		goto Q
	}
	S = ap
	T = C
	D = ao
	l = B
R:
	cO = m.G1
	if S != 0 {
		goto S
	}
	bi = 1
T:
	if bi != 0 {
		goto U
	}
	bk = S
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	U = bk
	ar = T
	as = p
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
	V = ar
	W = as
Z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 5) != 0 {
		goto aa
	}
	aM = U
ab:
	c0 = m.G1
	if c0 == 0 {
		X = aM
		Y = V
		Z = W
		aa = l
		ab = h
		ac = i
		goto c
	}
	at = aM
	bm = V
	bn = W
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	au = bm
	av = bn
	aw = h
	ax = i
ae:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(n == 6) != 0 {
		goto af
	}
	bo = at
ag:
	X = bo
	Y = au
	Z = av
	aa = l
	ab = aw
	ac = ax
c:
	da = m.G1
	if da == 0 {
		goto ah
	}
ai:
	ad = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
al:
	E = ad
b:
	dd = m.G1
	if dd == 0 {
		goto am
	}
an:
	ay = E
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + -64
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dw = *(*int64)(unsafe.Add(a, uint32(e)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bH
	G = bU
	H = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	I = bN
	J = bO
	aV = bP
	K = bQ
	ae = dw
	L = bR
	N = bS
	O = bT
	goto g
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = y
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - -64
	m.StepsLeft = b
	return 0
h:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto i
j:
	b3 = m.G0
	aW = b3 - 16
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aY = 0
	az = aY
	c = b4
	P = aX
	ag = base.B2i32(b5&4 == aY)
	j = aW
	goto k
l:
	if ag != 0 {
		ay = az
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ah = base.B2i32(b7 == 0)
	goto m
n:
	if ah != 0 {
		a6 = ah
		aC = P
		aD = ag
		F = ae
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ai = base.B2i32(aZ == 0)
	Q = aZ
	goto o
p:
	if ai != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
		aj = base.B2i32(ca < 5)
		goto q
	}
	dx = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	aA = ai
	af = dx
	goto d
r:
	if aj != 0 {
		a2 = aj
		bA = ae
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = cc
	goto s
t:
	a1 = 0
	m.StepsLeft = b - 1
	dy = Fn2223(m, R, a1)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		q = R
		r = P
		s = Q
		t = I
		u = J
		v = K
		A = ae
		w = L
		x = N
		y = O
		z = a1
		goto a
	}
	aQ = dy
	goto u
w:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(a3)+24))
	a4 = a3
	bB = dz
	goto x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = cj
	al = ck
	goto z
A:
	m.StepsLeft = b - 1
	cm = Fn3780(m, ak, af, al)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cn = m.G1
	if cn == a5 {
		q = ak
		r = al
		s = Q
		t = I
		u = J
		v = K
		A = af
		w = L
		x = N
		y = O
		z = a5
		goto a
	}
	aB = cm
	goto B
D:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cq != 0 {
		goto aq
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a8 <= 0 {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = 0
	ba = a8
	aE = a9
	aF = a9
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cs))))
	if ct == 0 {
		goto au
	}
	aG = ba
av:
	bb = aE + 1
	if bb < aG {
		ba = aG
		aE = bb
		aF = aF + 4
		goto at
	}
	E = 0
	goto b
aw:
	aH = cr
	goto E
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cr = base.B2i32(a7 != 3)
	if a7 != 3 {
		goto aw
	}
	goto ar
as:
	E = 0
	goto b
au:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aF+cu))) = -1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = cv
	goto av
F:
	m.StepsLeft = b - 1
	cx = Fn3611(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		q = aH
		r = aC
		s = aD
		t = I
		u = J
		v = K
		A = F
		w = L
		x = N
		y = O
		z = 2
		goto a
	}
	am = cx
	goto G
H:
	if am != 0 {
		E = am
		goto b
	}
	bc = 0
	bd = bc
	be = bc
	goto I
K:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if !(cB <= k) {
		cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+k))))
		aJ = 0
		aK = cD
		goto L
	}
	E = 0
	goto b
M:
	if aK != 0 {
		ad = aJ
		bp = aI
		bq = p
		br = B
		bs = h
		bt = i
		goto aj
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o+cF))) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aL
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	an = cG
	C = j + 8
	ao = j + 12
	goto N
O:
	m.StepsLeft = b - 1
	cI = Fn3612(m, c, an, k, ao, C)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = an
		r = k
		s = o
		t = C
		u = ao
		v = p
		A = F
		w = B
		x = h
		y = i
		z = 3
		goto a
	}
	ap = cI
	goto P
Q:
	if ap != 0 {
		X = ap
		Y = C
		Z = p
		aa = B
		ab = h
		ac = i
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bh != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
		cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
		cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
		S = cN
		T = cL
		D = bh
		l = cM
		goto R
	}
	X = 0
	Y = C
	Z = p
	aa = B
	ab = h
	ac = i
	goto c
S:
	bi = cO
	goto T
U:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 4) != 0 {
		goto ax
	}
	aq = S
ay:
	cS = m.G1
	if aq != 0 {
		goto az
	}
	bj = 1
aA:
	if bj == 0 {
		X = aq
		Y = T
		Z = p
		aa = l
		ab = h
		ac = i
		goto c
	}
	bk = aq
	goto V
ax:
	m.StepsLeft = b - 1
	cQ = Fn3629(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		q = S
		r = k
		s = o
		t = T
		u = D
		v = p
		A = F
		w = l
		x = h
		y = i
		z = 4
		goto a
	}
	aq = cQ
	goto ay
az:
	bj = cS
	goto aA
W:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	U = o + T
	ar = bl
	as = base.B2i32(bl == 0)
	goto X
Y:
	if as != 0 {
		at = U
		bm = ar
		bn = as
		goto ac
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	V = cW
	W = cV
	goto Z
aa:
	m.StepsLeft = b - 1
	cY = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, W, U, 8, D, l, 1513)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = U
		r = k
		s = o
		t = V
		u = D
		v = W
		A = F
		w = l
		x = h
		y = i
		z = 5
		goto a
	}
	aM = cY
	goto ab
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	au = c6
	av = c2
	aw = c3
	ax = c5
	goto ae
af:
	m.StepsLeft = b - 1
	c8 = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, au, at, 8, D, l, av, aw, 1513)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		q = at
		r = k
		s = o
		t = au
		u = D
		v = av
		A = F
		w = l
		x = aw
		y = ax
		z = 6
		goto a
	}
	bo = c8
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	goto ai
ak:
	dc = base.B2i32(ad == 0)
	if ad == 0 {
		bf = ad
		k = k + 1
		o = o + 4
		aI = bp
		bg = dc
		p = bq
		B = br
		h = bs
		i = bt
		goto J
	}
	goto al
am:
	de = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = de & -5
	goto an
ap:
	if G < 0 {
		goto aB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dk <= G {
		goto aC
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+G<<2)))
	by = ay
	bz = dm
aD:
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	aP = by
e:
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
aB:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dg <= aN {
		aP = ay
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = 0
	aO = dh
	bv = aN
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(aO)))
	bw = bv + di
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	bx = bu + 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx < dj {
		bu = bx
		aO = aO + 4
		bv = bw
		goto aE
	}
	aP = ay
	goto e
aC:
	by = 25
	bz = 0
	goto aD
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, dA, dB, dC, dD, dE, k, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, c, g, h, bX, bY, aO, aP, bZ, b0, b1, dP, dQ, dR, dS, dT int32
	var dU, dV, i, dW, dX, b2, aQ, dY, b3, ai, aR, O, D, aS, dZ, aT int32
	var b4, d0, b5, aU, b6, d1, b7, b8, aj, aV, ak, P, d2, b9, aW, d3 int32
	var d4, d5, d6, d7, ca, d8, d9, E, cb, ea, eb, ec, ed, ee, ef, eg int32
	var aX, eh, cc, al, cd, ei, am, ej, ce, ek, el, aY, em, Q, cf, en int32
	var eo, aZ, ep, eq, cg, er, ch, es, ci, cj, ck, et, eu, ev, ew, ex int32
	var ey, cl, ez, eA, eB, a0, eC, an, eD, cm, cn, a1, a2, a3, eE, co int32
	var cp, ao, a4, a5, a6, eF, eG, cq, cr, cs, ap, F, e, d, R, eH int32
	var ct, eI, cu, a7, cv, eJ, eK, S, j, eL, eM, a8, cw, eN, cx, eO int32
	var eP, aq, cy, cz, cA, eQ, cB, cC, ar, T, eR, a9, eS, eT, eU, eV int32
	var eW, G, eX, eY, eZ, e0, e1, e2, as, ba, bb, bc, bd, cD, e3, e4 int32
	var e5, e6, e7, e8, e9, cE, fa, fb, be, fc, cF, fd, fe, cG, ff, fg int32
	var fh, fi, fj, fk, fl, H, fm, fn, fo, cH, cI, fp, bf, fq, at, I int32
	var au, fr, cJ, bg, fs, U, ft, fu, fv, fw, fx, V, fy, fz, fA, fB int32
	var fC, W, J, cK, cL, bh, fD, fE, fF, fG, fH, fI, fJ, av, fK, fL int32
	var cM, fM, fN, bi, y, fO, aw, fP, cN, fQ, fR, ax, fS, fT, ay, fU int32
	var fV, cO, fW, bj, fX, fY, fZ, bk, bl, bm, f0, cP, f1, f2, f3, bn int32
	var bo, bp, bq, br, f4, f5, f6, f7, f8, f9, X, ga, gb, gc, gd, bs int32
	var bt, bu, z, ge, cQ, K, B, az, gf, gg, Y, gh, cR, gi, gj, gk int32
	var bv, gl, cS, gm, aA, gn, cT, gp, gq, cU, gr, Z, cV, aB, bw, aa int32
	var gs, gt, gu, gv, cW, ab, gw, cX, gx, aC, aD, gy, aE, aF, gz, cY int32
	var cZ, c0, c1, L, bx, aG, gA, gB, gC, c2, v, A, f, by, c3, gD int32
	var gE, c4, gF, ac, w, gG, c5, gH, gI, gJ, bz, gK, bA, bB, gL, gM int32
	var gN, aH, gO, c6, c7, c8, gP, c9, da, bC, gQ, bD, gR, gS, gT, gU int32
	var gV, bE, gW, gX, gY, ad, db, dc, gZ, g0, g1, g2, g3, g4, g5, dd int32
	var g6, de, g7, aI, aJ, g8, df, bF, g9, ha, C, hb, bG, dg, hc, dh int32
	var di, hd, he, hf, hg, hh, hi, bH, hj, hk, hl, dj, hm, bI, hn, bJ int32
	var ho, aK, hp, bK, dk, aL, dl, dm, dn, do, dp, dq, dr, ds, dt, hq int32
	var du, ae, N, af, ag, ah, hr, bL, bM, aM, bN, bO, bP, bQ, hs, dv int32
	var ht, hu, hv, hw, hx, bR, hy, hz, hA, aN, bS, bT, hB, hC, hD, hE int32
	var hF, hG, hH, bU, hI, dw, hJ, hK, bV, hL, dx, hM, hN, dy, dz, hO int32
	var hP, hQ, hR, hS, hT, bW, hU, hV, hW, hX, hY, l, n, o, p, q int32
	var r, s, t, hZ, h0, h1, h2, h3, h4, u, h5, h6, h7 int32
	_ = f1
	x = 0
	dA = m.G1
	if dA == 2 {
		goto q
	}
	c = l0
	g = l1
	h = l2
	bX = x
	bY = x
	aO = x
	aP = x
	bZ = x
	b0 = x
	b1 = x
r:
	dP = m.G1
	if dP == 2 {
		goto s
	}
	i = x
t:
	dW = m.G1
	if dW == 0 {
		goto u
	}
	ai = bX
	aR = bY
	O = bZ
	D = b0
	aS = b1
v:
	dZ = m.G1
	if dZ == 0 {
		goto w
	}
	aj = ai
	aV = aR
	ak = aO
	P = aP
x:
	d2 = m.G1
	b9 = 0
	if base.B2i32(d2 == b9)|base.B2i32(i == b9) != 0 {
		goto y
	}
	an = aV
z:
	eD = m.G1
	if eD == 0 {
		goto A
	}
	cn = aj
	a1 = an
	a2 = ak
	a3 = P
B:
	eE = m.G1
	if eE == 0 {
		goto C
	}
	ao = cn
	a4 = a1
	a5 = a2
	a6 = a3
e:
	eF = m.G1
	if eF != 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = eG
	cr = 0
	cs = base.B2i32(ao == 1)
E:
	ap = ao
	F = a4
	e = cq
	d = cr
	R = cs
f:
	eH = m.G1
	if eH == 0 {
		goto F
	}
	S = ap
	j = R
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	ar = S
	T = F
I:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	bf = g
K:
	fq = m.G1
	if fq == 0 {
		ae = c
		N = bf
		af = ar
		ag = T
		ah = j
		goto b
	}
	at = bf
	I = ar
	au = T
L:
	fr = m.G1
	if fr == 0 {
		goto M
	}
	bg = c
N:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	bs = bg
	bt = at
	bu = I
	z = au
g:
	ge = m.G1
	if ge == 0 {
		goto Q
	}
	K = bs
	B = bt
	az = bu
R:
	gf = m.G1
	if gf == 0 {
		goto S
	}
	Y = az
T:
	gh = m.G1
	if Y != 0 {
		goto U
	}
	cR = 1
V:
	if cR != 0 {
		goto W
	}
	cS = Y
X:
	gm = m.G1
	if gm != 0 {
		goto Y
	}
	aA = O + 12
Z:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	cU = aA
ab:
	gr = m.G1
	if gr == 0 {
		goto ac
	}
	aB = K
	bw = cU
	aa = z
ad:
	gs = m.G1
	if gs|aB == 0 {
		ab = aa >> 1
		goto ae
	}
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
	cW = aB
ag:
	ab = cW
ae:
	gw = m.G1
	if gw == 0 {
		goto ah
	}
	cZ = ab
	c0 = bw
	c1 = aa
ai:
	L = cZ
	bx = c0
	aG = c1
h:
	gA = m.G1
	if gA == 0 {
		goto aj
	}
	c2 = B
	v = bx
	A = j
ak:
	f = L
	by = c2
	c3 = aG
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto am
	}
	ac = by
	w = c3
an:
	gG = m.G1
	if ac != 0 {
		goto ao
	}
	c5 = 1
ap:
	if c5 != 0 {
		goto aq
	}
	bB = ac
ar:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
	aH = bB
at:
	gO = m.G1
	if gO == 0 {
		goto au
	}
	c7 = aH
av:
	c8 = c7
aw:
	gP = m.G1
	if gP == 0 {
		goto ax
	}
	bC = c8
ay:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(i == 8) != 0 {
		goto az
	}
	bI = bC
aA:
	hn = m.G1
	if hn == 0 {
		ae = f
		N = bI
		af = v
		ag = w
		ah = A
		goto b
	}
	bJ = bI
i:
	ho = m.G1
	if ho == 0 {
		goto aB
	}
	dm = f
	dn = bJ
	do = w
aC:
	dp = dm
	dq = dn
	dr = v
	ds = do
	dt = A
aD:
	hq = m.G1
	if hq != 0 {
		goto aE
	}
	du = 2
aF:
	ae = dp
	N = du
	af = dr
	ag = ds
	ah = dt
b:
	hr = m.G1
	if hr == 0 {
		goto aG
	}
	bL = ae
	bM = N
	aM = af
	bN = ag
	bO = ah
	bP = e
	bQ = d
j:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(i == 9) != 0 {
		goto aH
	}
aI:
	hY = m.G1
	if hY == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 40
	dE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = dF
	g = dO
	h = dG
	bX = dH
	bY = dI
	aO = dJ
	aP = dK
	bZ = dL
	b0 = dM
	b1 = dN
	goto r
a:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = t
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aS
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 40
	m.StepsLeft = b
	return 0
s:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	i = dV
	goto t
u:
	dX = m.G0
	b2 = dX - 16
	m.G0 = b2
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ&8192 != 0 {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b3 = dY
aL:
	ai = base.B2i32(c <= 0)
	aR = aQ
	O = b2
	D = 1
	aS = b3
	goto v
aK:
	b3 = int32(uint32(aQ)>>15) & 127
	goto aL
w:
	if ai != 0 {
		cn = ai
		a1 = aR
		a2 = aO
		a3 = aP
		goto B
	}
	aT = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(c<<(uint(aT)%32)+g-4)))
	d0 = m.G0
	b5 = 16
	aU = d0 - b5
	m.G0 = aU
	m.StepsLeft = b - 1
	b6 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b6
	d1 = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	m.StepsLeft = b - 1
	b7 = Fn10683(m, d1)
	a = m.M
	b = m.StepsLeft
	m.G0 = aU + b5
	b8 = base.B2i32(b7 == 0)
	if b7 == 0 {
		ao = c
		a4 = aT
		a5 = b8
		a6 = b4
		goto e
	}
	aj = c
	aV = aT
	ak = b8
	P = b4
	goto x
y:
	aW = 0
	d3 = m.G1
	if d3 == 2 {
		goto aM
	}
	E = P
	cb = aW
aN:
	ea = m.G1
	if ea == 2 {
		goto aO
	}
	aX = aW
aP:
	eh = m.G1
	if eh == 0 {
		goto aQ
	}
	al = cb
	cd = aW
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	am = al
aT:
	ej = m.G1
	ce = 0
	if base.B2i32(ej == ce)|base.B2i32(aX == ce) != 0 {
		goto aU
	}
	aY = E
aV:
	em = m.G1
	if em == 0 {
		goto aW
	}
	Q = aY
	cf = am
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	aZ = cf
aZ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aX == 1) != 0 {
		goto a0
	}
	ch = Q
a1:
	es = m.G1
	if es == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eC = m.G1
	if eC == 1 {
		l = c
		n = g
		o = aj
		p = aV
		q = ak
		r = P
		s = D
		t = 0
		goto a
	}
	an = a0
	goto z
aM:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	E = d8
	cb = d9
	goto aN
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ck
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = cj
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	a0 = 0
	goto c
aO:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aX = eg
	goto aP
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	al = cc
	cd = cc & 32768
	goto aR
aS:
	if cd != 0 {
		Q = E
		cf = al
		goto aX
	}
	am = int32(uint32(al)>>16) & 15
	goto aT
aU:
	m.StepsLeft = b - 1
	ek = Fn5876(m, E, am)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		ci = E
		cj = am
		ck = 0
		goto k
	}
	aY = ek
	goto aV
aW:
	a0 = aY
	goto c
aY:
	eo = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aZ = eo
	goto aZ
a0:
	m.StepsLeft = b - 1
	eq = Fn5876(m, Q, aZ)
	a = m.M
	b = m.StepsLeft
	cg = 1
	er = m.G1
	if er == cg {
		ci = Q
		cj = aZ
		ck = cg
		goto k
	}
	ch = eq
	goto a1
a2:
	a0 = ch
	goto c
A:
	cm = aj - 1
	if cm != 0 {
		ao = cm
		a4 = an
		a5 = ak
		a6 = P
		goto e
	}
	ap = 0
	F = an
	e = 2
	d = D
	R = 1
	goto f
C:
	co = 0
	if !(c < co) {
		cp = 2
		ap = co
		F = cp
		e = cp
		d = D
		R = 1
		goto f
	}
	bL = c
	bM = g
	aM = c
	bN = a1
	bO = a2
	bP = a3
	bQ = D
	goto j
D:
	cq = a6
	cr = D
	cs = a5
	goto E
F:
	if R == 0 {
		bL = c
		bM = g
		aM = ap
		bN = F
		bO = R
		bP = e
		bQ = d
		goto j
	}
	ct = 0
	eI = m.G0
	cu = 16
	a7 = eI - cu
	m.G0 = a7
	m.StepsLeft = b - 1
	cv = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cv
	eJ = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.StepsLeft = b - 1
	eK = Fn10684(m, eJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = a7 + cu
	S = base.B2i32(eK != ct)
	j = base.B2i32(d == ct)
	goto G
H:
	if j != 0 {
		at = g
		I = S
		au = F
		goto L
	}
	if S != 0 {
		bs = c
		bt = g
		bu = S
		z = F
		goto g
	}
	eM = m.G0
	a8 = eM - 16
	m.G0 = a8
	m.StepsLeft = b - 1
	cw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cw
	eN = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	m.StepsLeft = b - 1
	cx = Fn10708(m, eN)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto a3
	}
	aq = 0
a4:
	m.G0 = a8 + 16
	cy = 0
	cz = base.B2i32(aq&1 == cy)
	if cz == cy {
		goto a5
	}
	m.StepsLeft = b - 1
	eQ = Fn9868(m, aq)
	a = m.M
	b = m.StepsLeft
	cB = cz
	cC = eQ
a6:
	ar = cB
	T = cC
	goto I
a3:
	eO = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+32)))
	aq = eP
	goto a4
a5:
	cA = aq << 8
	cB = cA
	cC = cA | 14
	goto a6
J:
	a9 = 0
	eS = m.G1
	if eS == 2 {
		goto a7
	}
	as = h
	ba = T
	bb = c
	bc = g
	bd = a9
	cD = a9
a8:
	e3 = m.G1
	if e3 == 2 {
		goto a9
	}
	cE = a9
ba:
	fa = m.G1
	if fa == 0 {
		goto bb
	}
	be = cD
bc:
	fc = m.G1
	cF = 0
	if base.B2i32(fc == cF)|base.B2i32(cE == cF) != 0 {
		goto bd
	}
	cG = as
be:
	ff = m.G1
	if ff == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cI = 1
	fp = m.G1
	if fp == cI {
		l = c
		n = g
		o = ar
		p = T
		q = j
		r = e
		s = d
		t = cI
		goto a
	}
	bf = cH
	goto K
a7:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(G)))
	eY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	as = eX
	ba = eY
	bb = eZ
	bc = e0
	bd = e1
	cD = e2
	goto a8
bg:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(H))) = as
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = be
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
	cH = 0
	goto l
a9:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	cE = e9
	goto ba
bb:
	m.StepsLeft = b - 1
	fb = Fn5167(m)
	a = m.M
	b = m.StepsLeft
	be = fb
	goto bc
bd:
	m.StepsLeft = b - 1
	fd = Fn4793(m, as, ba, bb, bc, bd, be)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bg
	}
	cG = fd
	goto be
bf:
	cH = cG
	goto l
M:
	cJ = base.B2i32(I == 0)
	if I == 0 {
		bs = cJ
		bt = at
		bu = I
		z = au
		goto g
	}
	bg = cJ
	goto N
O:
	U = 0
	ft = m.G1
	if ft == 2 {
		goto bh
	}
	W = 16899435
	J = U
	cK = U
	cL = U
	bh = U
bi:
	fD = m.G1
	if fD == 2 {
		goto bj
	}
	av = U
bk:
	fK = m.G1
	if fK == 0 {
		goto bl
	}
	bi = cK
	y = cL
bm:
	fO = m.G1
	if fO == 0 {
		goto bn
	}
	aw = bi
bo:
	fP = m.G1
	cN = 0
	if base.B2i32(fP == cN)|base.B2i32(av == cN) != 0 {
		goto bp
	}
	ax = aw
bq:
	fS = m.G1
	if fS == 0 {
		goto br
	}
	ay = bh
bs:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(av == 1) != 0 {
		goto bt
	}
	bj = J
bu:
	fX = m.G1
	if fX == 0 {
		goto bv
	}
	bk = W
	bl = bj
	bm = ax
bw:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(av == 2) != 0 {
		goto bx
	}
m:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
n:
	gd = m.G1
	if gd == 1 {
		l = bg
		n = at
		o = I
		p = au
		q = j
		r = e
		s = d
		t = 2
		goto a
	}
	goto P
bh:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 20
	fx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	fz = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = fy
	J = fC
	cK = fz
	cL = fA
	bh = fB
	goto bi
d:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = br
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bq
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	goto n
bj:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	av = fJ
	goto bk
bl:
	fL = m.G0
	cM = fL - 16
	m.G0 = cM
	m.StepsLeft = b - 1
	fM = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bi = base.B2i32(fN == 2)
	y = cM
	goto bm
bn:
	if bi != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = J
	aw = y + 8
	goto bo
bp:
	m.StepsLeft = b - 1
	fQ = Fn11001(m, aw)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		bn = W
		bo = J
		bp = aw
		bq = bh
		br = 0
		goto d
	}
	ax = fQ
	goto bq
br:
	fT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ay = fT
	goto bs
bt:
	m.StepsLeft = b - 1
	fV = Fn4967(m, 0, ax, ay, W, J)
	a = m.M
	b = m.StepsLeft
	cO = 1
	fW = m.G1
	if fW == cO {
		bn = W
		bo = J
		bp = ax
		bq = ay
		br = cO
		goto d
	}
	bj = fV
	goto bu
bv:
	fY = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bj
	fZ = *(*int32)(unsafe.Add(a, _consts[40]))
	bk = fY
	bl = fZ
	bm = y + 12
	goto bw
bx:
	cP = 1
	m.StepsLeft = b - 1
	f1 = Fn10856(m, bk, bl, cP, bm)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cP {
		bn = bk
		bo = bl
		bp = bm
		bq = ay
		br = 2
		goto d
	}
	goto m
by:
	m.G0 = y + 16
	goto n
Q:
	cQ = 2
	K = aS - 1
	B = cQ
	az = base.B2i32(z == cQ)
	goto R
S:
	if az != 0 {
		L = K
		bx = az
		aG = z
		goto h
	}
	gg = *(*int32)(unsafe.Add(a, _consts[41]))
	Y = gg
	goto T
U:
	cR = gh
	goto V
W:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(i == 3) != 0 {
		goto bz
	}
	bv = Y
bA:
	gl = m.G1
	if gl == 0 {
		goto bB
	}
bC:
	cS = bv
	goto X
bz:
	m.StepsLeft = b - 1
	gj = Fn9860(m, 16795626, 6)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		l = K
		n = B
		o = Y
		p = z
		q = j
		r = e
		s = d
		t = 3
		goto a
	}
	bv = gj
	goto bA
bB:
	*(*int32)(unsafe.Add(a, _consts[41])) = bv
	goto bC
Y:
	aA = cS
	goto Z
aa:
	cT = 1
	m.StepsLeft = b - 1
	gp = Fn4375(m, z, 20091200, 0, cT, aA)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == cT {
		l = K
		n = B
		o = aA
		p = z
		q = j
		r = e
		s = d
		t = 4
		goto a
	}
	cU = gp
	goto ab
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cV = base.B2i32(Z == 10)
	if Z == 10 {
		L = K
		bx = cV
		aG = Z
		goto h
	}
	aB = base.B2i32(Z&1 == 0)
	bw = cV
	aa = Z
	goto ad
af:
	m.StepsLeft = b - 1
	gu = Fn7322(m, aa)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		l = aB
		n = B
		o = bw
		p = aa
		q = j
		r = e
		s = d
		t = 5
		goto a
	}
	cW = gu
	goto ag
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if cX&8192 != 0 {
		goto bD
	}
	gx = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aC = gx
bE:
	if ab < 0 {
		goto bF
	}
	aE = ab
bG:
	aF = aC - 1
	gz = base.B2i32(aE < aF)
	if aE < aF {
		goto bH
	}
	cY = aF
bI:
	cZ = cY
	c0 = gz
	c1 = aF
	goto ai
bD:
	aC = int32(uint32(cX)>>15) & 127
	goto bE
bF:
	aD = ab + aC
	gy = base.B2i32(aD < 0)
	if aD < 0 {
		dp = aD
		dq = B
		dr = gy
		ds = aC
		dt = j
		goto aD
	}
	aE = aD
	goto bG
bH:
	cY = aE
	goto bI
aj:
	gB = base.B2i32(L < 0)
	if L < 0 {
		ae = L
		N = B
		af = gB
		ag = aG
		ah = j
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	c2 = gC
	v = h + 12
	A = h + 20
	goto ak
am:
	if by&8192 != 0 {
		goto bJ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(A)))
	c4 = gE
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(c4+f<<2)))
	ac = base.B2i32(d == 0)
	w = gF
	goto an
bJ:
	c4 = v
	goto bK
ao:
	c5 = gG
	goto ap
aq:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(i == 6) != 0 {
		goto bL
	}
	bz = ac
bM:
	gK = m.G1
	if gK == 0 {
		goto bN
	}
	bB = bz
	goto ar
bL:
	m.StepsLeft = b - 1
	gI = Fn10936(m, w)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		l = f
		n = ac
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 6
		goto a
	}
	bz = gI
	goto bM
bN:
	bA = bz & -3
	if bA != 0 {
		c8 = bA
		goto aw
	}
	bJ = bA
	goto i
as:
	m.StepsLeft = b - 1
	gM = Fn3954(m, w, e)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		l = f
		n = bB
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 7
		goto a
	}
	aH = gM
	goto at
au:
	c6 = base.B2i32(aH == 0)
	if aH == 0 {
		bJ = c6
		goto i
	}
	c7 = c6
	goto av
ax:
	c9 = base.B2i32(1073741823 < uint32(f))
	if c9 != 0 {
		bC = c9
		goto ay
	}
	da = 1
	ae = f
	N = f<<(uint(da)%32) | da
	af = v
	ag = w
	ah = A
	goto b
az:
	bD = 0
	gR = m.G1
	if gR == 2 {
		goto bO
	}
	ad = f
	db = bD
	dc = bD
bP:
	gZ = m.G1
	if gZ == 2 {
		goto bQ
	}
	dd = bD
bR:
	g6 = m.G1
	if g6 == 0 {
		goto bS
	}
	aI = db
	aJ = dc
bT:
	g8 = m.G1
	df = 0
	if base.B2i32(g8 == df)|base.B2i32(dd == df) != 0 {
		goto bU
	}
	C = aI
bV:
	hb = m.G1
	if hb == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hm = m.G1
	if hm == 1 {
		l = f
		n = bC
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 8
		goto a
	}
	bI = dj
	goto aA
bO:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bE)))
	gX = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	ad = gW
	db = gX
	dc = gY
	goto bP
bX:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ad
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = aJ
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	dj = 0
	goto o
bQ:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dd = g5
	goto bR
bS:
	de = ad >> 31
	g7 = *(*int32)(unsafe.Add(a, _consts[42]))
	aI = g7
	aJ = de ^ ad - de
	goto bT
bU:
	bF = 1
	m.StepsLeft = b - 1
	g9 = Fn4097(m, aI, bF, bF)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == bF {
		goto bX
	}
	C = g9
	goto bV
bW:
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if bG&16384 != 0 {
		goto bY
	}
	hc = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = aJ
	dh = bG
	di = 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = di
	if ad < 0 {
		goto b0
	}
b1:
	dj = C
	goto o
bY:
	dg = bG&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	dh = dg
	di = aJ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(C))) = dh & -8193
	goto b1
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK&8192 != 0 {
		goto b2
	}
	hp = *(*int32)(unsafe.Add(a, uint32(v)))
	bK = hp
b3:
	if f < bK {
		goto b4
	}
	dk = bK
b5:
	aL = dk - 1
	dl = base.B2i32(0 <= aL)
	if 0 <= aL {
		f = aL
		by = aK
		c3 = dl
		goto al
	}
	dm = aL
	dn = aK
	do = dl
	goto aC
b2:
	bK = int32(uint32(aK)>>15) & 127
	goto b3
b4:
	dk = f
	goto b5
aE:
	du = dq
	goto aF
aG:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
aH:
	dv = 0
	ht = m.G1
	if ht == 2 {
		goto b6
	}
	aN = aM
	bS = dv
	bT = 1
b7:
	hB = m.G1
	if hB == 2 {
		goto b8
	}
	bU = dv
b9:
	hI = m.G1
	dw = 0
	if base.B2i32(hI == dw)|base.B2i32(bU == dw) != 0 {
		goto ca
	}
	bV = aN
cb:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bU == 1) != 0 {
		goto cc
	}
cd:
	hN = m.G1
	if hN == 0 {
		goto ce
	}
cf:
	hX = m.G1
	if hX == 1 {
		l = bL
		n = bM
		o = aM
		p = bN
		q = bO
		r = bP
		s = bQ
		t = 9
		goto a
	}
	goto aI
b6:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 12
	hx = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(bR)))
	hz = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aN = hy
	bS = hz
	bT = hA
	goto b7
p:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dz
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dy
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bT
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	goto cf
b8:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	bU = hH
	goto b9
ca:
	m.StepsLeft = b - 1
	hJ = Fn10703(m, aN, bS, bT)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		dy = aN
		dz = 0
		goto p
	}
	bV = hJ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5130(m, bV)
	a = m.M
	b = m.StepsLeft
	dx = 1
	hM = m.G1
	if hM == dx {
		dy = bV
		dz = dx
		goto p
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4018(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, h, a4, a5, T, ae, af, ag, ah, ai, a6 int32
	var a7, aj, ak, al, am, cb, cc, cd, ce, cf, cg, ch, o, ci, cj, a8 int32
	var a9, aD, U, O, ck, V, cl, ba, aE, bb, cm, an, ao, cn, bc, bd int32
	var co, cp, l, cq, cr, be, cs, bf, bg, aF, ap, ct, bh, bi, cu, cv int32
	var bj, W, aG, aH, i, cw, bk, bl, bm, bn, p, t, j, bo, bp, X int32
	var Y, bq, aI, g, br, q, r, cx, bs, aJ, cy, aq, cz, cA, bt, bu int32
	var cB, bv, bw, ar, aK, aL, s, cC, cD, cE, f, cF, bx, as, P, n int32
	var cG, cH, by, cI, at, k, cJ, cK, cL, J, cM, bz, Q, bA, cN, cO int32
	var au, cP, cQ, cR, av, cS, cT, cU, aw, bB, aM, aN, cV, aO, bC, Z int32
	var K, cW, cX, aa, ax, cY, ay, aP, aQ, cZ, c0, c1, az, aR, aS, L int32
	var R, c2, bD, bE, bF, bG, ab, ac, N, bH, S, bI, c3, bJ, c4, c5 int32
	var bK, c6, aT, bL, c7, c8, bM, c9, aU, aA, ad, da, db, dc, bN, aV int32
	var bO, bP, bQ, aW, aX, aB, aY, aZ, a0, a1, a2, dd, a3, de, aC, df int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	c = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	h = l0
	a4 = c
	a5 = c
	T = c
	ae = c
	af = c
	ag = c
	ah = c
	ai = c
	a6 = c
	a7 = c
	aj = c
	ak = c
	al = c
	am = c
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	o = c
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	aD = a4
	U = a5
	O = a6
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	an = aD
	ao = a7
q:
	cn = m.G1
	bc = 0
	if base.B2i32(cn == bc)|base.B2i32(o == bc) != 0 {
		goto r
	}
	l = T
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	aF = h
	ap = an
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	W = aF
	aG = ap
	aH = l
	i = ao
c:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	bl = aH
	bm = ae
	bn = ah
	p = aj
	t = am
z:
	j = W
	bo = aG
	bp = U
	X = bl
	Y = bm
	bq = af
	aI = ag
	g = bn
	br = ai
	q = ak
	r = al
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto B
	}
	ar = bo
	aK = bp
	aL = bq
	s = br
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	f = aI
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	as = ar
	P = aK
	n = aL
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	at = as
	k = Y
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	J = X
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	bz = at
M:
	Q = bz
	bA = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto O
	}
	au = bA
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
	av = au
R:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 5) != 0 {
		goto S
	}
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	aM = Q
	aN = av
V:
	cV = m.G1
	if cV == 0 {
		az = j
		aR = aM
		aS = aN
		L = J
		R = k
		goto d
	}
	aO = aM
	bC = aN
	Z = J
	K = k
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	ay = j
	aP = aO
	aQ = bC
Y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 6) != 0 {
		goto Z
	}
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	az = ay
	aR = aP
	aS = aQ
	L = Z
	R = K
d:
	c2 = m.G1
	if c2 == 0 {
		goto ac
	}
	bF = aR
	bG = n
	ab = q
	ac = r
ad:
	N = bF
	bH = aS
	S = bG
	bI = s
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto af
	}
	aA = bH
	ad = bI
ag:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 7) != 0 {
		goto ah
	}
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	bP = aA
	bQ = S
ak:
	aW = az
	aX = bP
	aB = L
	aY = R
	aZ = bQ
	a0 = ad
	a1 = ab
	a2 = ac
e:
	dd = m.G1
	if dd == 0 {
		goto al
	}
am:
	aC = aB
b:
	df = m.G1
	if df == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 60
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bW
	a4 = ca
	a5 = bX
	T = b9
	ae = bY
	af = bZ
	ag = b0
	ah = b1
	ai = b2
	a6 = b3
	a7 = b4
	aj = b5
	ak = b6
	al = b7
	am = b8
	goto k
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = I
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 60
	m.StepsLeft = b
	return 0
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	o = ch
	goto m
n:
	cj = m.G0
	a8 = cj - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = a9
	U = a9 & 8192
	O = a8
	goto o
p:
	if U == 0 {
		goto ao
	}
	ba = int32(uint32(aD) >> 15)
	aE = ba & 127
	if aE != 0 {
		W = h
		aG = ba
		aH = T
		i = aE
		goto c
	}
	bb = aE
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[43]))
	an = cm
	ao = bb
	goto q
ao:
	V = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if V == 0 {
		bb = V
		goto ap
	}
	cl = base.B2i32(0 < V)
	if 0 < V {
		W = h
		aG = cl
		aH = T
		i = V
		goto c
	}
	aC = 0
	goto b
r:
	bd = 0
	m.StepsLeft = b - 1
	co = Fn3887(m, an, bd)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = h
		v = an
		w = U
		x = T
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bd
		goto a
	}
	l = co
	goto s
t:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cr&32 != 0 {
		goto aq
	}
	be = h + 20
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = cs
ar:
	aF = bf
	ap = bg
	goto u
aq:
	bf = h
	bg = h + 12
	goto ar
v:
	bh = 0
	m.StepsLeft = b - 1
	Fn3891(m, l, bh, bh, ap, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cu = m.G1
	if cu == bi {
		u = aF
		v = ap
		w = U
		x = l
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bi
		goto a
	}
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
		aC = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bj & -4161537
	aC = l
	goto b
y:
	bk = 0
	bl = bk
	bm = -1
	bn = bk
	p = W + 12
	t = W + 20
	goto z
B:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = bs & 8192
	if aJ != 0 {
		goto as
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = cy
at:
	cz = base.B2i32(aq <= g)
	if aq <= g {
		goto au
	}
	if aJ != 0 {
		goto av
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = cA
aw:
	bu = g << 2
	cB = *(*int32)(unsafe.Add(a, uint32(bt+bu)))
	bv = bu
	bw = cB
ax:
	ar = bw
	aK = bv
	aL = aq
	s = aJ
	goto C
as:
	aq = int32(uint32(bs)>>15) & 127
	goto at
au:
	bv = cz
	bw = 2
	goto ax
av:
	bt = p
	goto aw
D:
	m.StepsLeft = b - 1
	cD = Fn7537(m, ar, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = j
		v = ar
		w = aK
		x = X
		y = Y
		z = aL
		A = aI
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 2
		goto a
	}
	f = cD
	goto E
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bx & 8192
	P = base.B2i32(0 <= Y)
	n = bx
	goto G
H:
	if P != 0 {
		aO = as
		bC = P
		Z = X
		K = Y
		goto W
	}
	if as != 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	by = cH
az:
	cI = *(*int32)(unsafe.Add(a, _consts[43]))
	at = cI
	k = by
	goto I
ay:
	by = int32(uint32(n)>>15) & 127
	goto az
J:
	m.StepsLeft = b - 1
	cK = Fn3887(m, at, k)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = j
		v = at
		w = P
		x = X
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 3
		goto a
	}
	J = cK
	goto K
L:
	if k <= 0 {
		aW = j
		aX = P
		aB = J
		aY = k
		aZ = n
		a0 = s
		a1 = q
		a2 = r
		goto e
	}
	bz = 0
	goto M
O:
	cO = *(*int32)(unsafe.Add(a, _consts[43]))
	au = cO
	goto P
Q:
	m.StepsLeft = b - 1
	cQ = Fn3887(m, au, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		u = j
		v = Q
		w = au
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 4
		goto a
	}
	av = cQ
	goto R
S:
	m.StepsLeft = b - 1
	Fn3904(m, J, Q, av)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = j
		v = Q
		w = av
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 5
		goto a
	}
	goto T
U:
	aw = Q + 1
	bB = base.B2i32(k != aw)
	if k != aw {
		Q = aw
		bA = bB
		goto N
	}
	aM = aw
	aN = bB
	goto V
X:
	if aO != 0 {
		goto aA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aa = cX
aB:
	ax = base.B2i32(K != aa)
	if ax == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	cY = *(*int32)(unsafe.Add(a, _consts[44]))
	ay = cY
	aP = aa
	aQ = ax
	goto Y
aA:
	aa = int32(uint32(n)>>15) & 127
	goto aB
aC:
	if K != 0 {
		az = j
		aR = aa
		aS = ax
		L = Z
		R = K
		goto d
	}
	aW = j
	aX = ax
	aB = Z
	aY = 0
	aZ = n
	a0 = s
	a1 = q
	a2 = r
	goto e
Z:
	m.StepsLeft = b - 1
	Fn4959(m, ay, 16969482, O)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = ay
		v = aP
		w = aQ
		x = Z
		y = K
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bD = 12
	bE = 0
	bF = bE
	bG = bE
	ab = f + bD
	ac = L + bD
	goto ad
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if bJ&8192 == 0 {
		goto aD
	}
	if uint32(N) < uint32(int32(uint32(bJ)>>15)&127) {
		bK = ac
		goto f
	}
	aT = 2
g:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&8192 == 0 {
		goto aE
	}
	if uint32(N) < uint32(int32(uint32(bL)>>15)&127) {
		bM = ab
		goto h
	}
	aU = 2
i:
	aA = aU
	ad = aT
	goto ag
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK+S)))
	aT = c6
	goto g
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	bK = c5
	goto f
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N < c4 {
		goto aF
	}
	aT = 2
	goto g
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(bM+S)))
	aU = c9
	goto i
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bM = c8
	goto h
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if N < c7 {
		goto aG
	}
	aU = 2
	goto i
ah:
	m.StepsLeft = b - 1
	Fn3904(m, ad, g, aA)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = az
		v = N
		w = aA
		x = L
		y = R
		z = S
		A = f
		B = g
		C = ad
		D = i
		E = p
		F = ab
		G = ac
		H = t
		I = 7
		goto a
	}
	goto ai
aj:
	bN = S + 4
	aV = N + 1
	bO = base.B2i32(R != aV)
	if R != aV {
		N = aV
		bH = bO
		S = bN
		bI = ad
		goto ae
	}
	bP = bO
	bQ = bN
	goto ak
al:
	a3 = g + 1
	de = base.B2i32(a3 != i)
	if a3 != i {
		j = aW
		bo = de
		bp = aX
		X = aB
		Y = aY
		bq = aZ
		aI = f
		g = a3
		br = a0
		q = a1
		r = a2
		goto A
	}
	goto am
an:
	m.G0 = O + 16
	m.StepsLeft = b
	return aC
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b6, b7, b8, b9, ca, i, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var Q, R, c, S, T, U, be, bf, V, ck, cl, cm, cn, co, cp, cq int32
	var e, cr, cs, bg, H, f, ct, af, cu, ag, bh, ah, aE, cv, bi, aF int32
	var bj, cw, cx, aG, cy, aH, aI, cz, bk, cA, bl, cB, bm, aJ, bn, cC int32
	var cD, ai, aK, cE, bo, bp, bq, br, j, B, g, k, bs, aL, y, cF int32
	var aj, cG, cH, bt, cI, W, z, cJ, cK, cL, bu, cM, ak, cN, cO, cP int32
	var al, cQ, bv, bw, bx, cR, by, aM, aN, cS, bz, C, I, aO, J, K int32
	var aP, cT, cU, L, N, cV, bA, D, cW, cX, cY, bB, cZ, aQ, bC, am int32
	var an, aR, c0, bD, ao, aS, bE, bF, bG, bH, bI, bJ, O, X, l, P int32
	var bK, ap, E, c1, c2, c3, aT, c4, aU, aq, c5, c6, c7, c8, c9, da int32
	var ar, db, dc, dd, de, as, aV, aW, aX, df, dg, dh, di, dj, dk, dl int32
	var dm, bL, bM, dn, do, bN, dp, dq, dr, ds, dt, du, dv, at, dw, dx int32
	var dy, bO, dz, au, dA, dB, av, dC, dD, dE, aY, dF, bP, bQ, dG, aw int32
	var aZ, a0, a1, a2, a3, a4, dH, bR, dI, dJ, dK, dL, dM, a5, dN, dO int32
	var dP, ax, a6, a7, dQ, dR, dS, dT, dU, dV, dW, a8, dX, bS, dY, dZ int32
	var a9, d0, bT, d1, d2, bU, bV, d3, d4, d5, d6, d7, d8, ba, d9, ea int32
	var eb, ec, ed, F, ay, az, aA, aB, aC, aD, ee, ef, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, eg, d, bb, Y, Z, aa, ab, ac, eh, ad, ei, ej int32
	var n, ek, el, em, en, eo, ep, eq, bc, er, ae, es, et, eu, ev, ew int32
	var bd, ex, o, G, ey, b4, ez, eA, b5, h, eB, p, q, r, s, t int32
	var u, v, w, eC, eD, eE, eF, eG, eH, x, eI, eJ, eK int32
	A = 0
	b6 = m.G1
	if b6 == 2 {
		goto i
	}
	Q = l0
	R = l1
	c = l2
	S = A
	T = A
	U = A
	be = A
	bf = A
	V = A
j:
	ck = m.G1
	if ck == 2 {
		goto k
	}
	e = A
l:
	cr = m.G1
	if cr == 0 {
		goto m
	}
	H = be
	f = bf
n:
	ct = m.G1
	if ct == 0 {
		goto o
	}
	af = Q
p:
	cu = m.G1
	if cu == 0 {
		goto q
	}
	ah = af
	aE = R
r:
	cv = m.G1
	bi = 0
	if base.B2i32(cv == bi)|base.B2i32(e == bi) != 0 {
		goto s
	}
	aG = ah
t:
	cy = m.G1
	if cy == 0 {
		h = aG
		goto a
	}
	aH = aG
	aI = aE
e:
	cz = m.G1
	if cz == 0 {
		goto u
	}
	ai = aH
	aK = aI
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	bp = ai
	bq = aK
	br = U
	j = H
	B = V
x:
	g = bp
	k = bq
	bs = S
	aL = T
	y = br
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto z
	}
	W = bs
	z = aL
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ak = W
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	al = ak
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	bw = al
I:
	bx = bw
J:
	cR = m.G1
	if cR != 0 {
		goto K
	}
	by = z
L:
	aM = by
	aN = bx
M:
	cS = m.G1
	if cS == 0 {
		goto N
	}
	bz = aM
	C = k
	I = aN
	aO = z
	J = y
	K = j
	aP = B
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	bF = bz
	bG = C
	bH = I
	bI = aO
	bJ = J
	O = K
	X = aP
Q:
	l = bF
	P = bG
	bK = bH
	ap = bI
	E = bJ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 == 0 {
		goto S
	}
	aU = bK
	aq = ap
T:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	au = aq
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	av = aU
X:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	aY = au
Z:
	dF = m.G1
	if dF == 0 {
		goto aa
	}
	aw = l
	aZ = P
	a0 = av
	a1 = aY
	a2 = E
	a3 = O
	a4 = X
ab:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	ed = m.G1
	if ed == 0 {
		goto ae
	}
	F = aw
	ay = aZ
	az = a0
	aA = a1
	aB = a2
	aC = a3
	aD = a4
d:
	ee = m.G1
	if ee == 0 {
		goto af
	}
	bW = ay
ag:
	bX = F
	bY = bW
	bZ = az
	b0 = aA
	b1 = aB
	b2 = aC
	b3 = aD
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	d = bX
	bb = bY
	Y = bZ
	Z = b0
	aa = b1
	ab = b2
	ac = b3
f:
	eh = m.G1
	if eh != 0 {
		goto aj
	}
	ad = base.B2i32(d == 0)
ak:
	ei = m.G1
	if ei == 0 {
		goto al
	}
	n = ad
am:
	ek = m.G1
	if ek == 0 {
		goto an
	}
ao:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	bc = d
aq:
	er = m.G1
	if er == 0 {
		h = bc
		goto a
	}
	ae = bc
ar:
	es = m.G1
	if es == 0 {
		goto as
	}
at:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	bd = ae
av:
	ex = m.G1
	if ex == 0 {
		h = bd
		goto a
	}
	o = bd
	G = n
c:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b5 = o
ax:
	h = b5
a:
	eB = m.G1
	if eB == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = cb
	R = cj
	c = cc
	S = cd
	T = ce
	U = cf
	be = cg
	bf = ch
	V = ci
	goto j
b:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = w
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = v
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 36
	m.StepsLeft = b
	return 0
k:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	e = cq
	goto l
m:
	cs = m.G0
	bg = cs - 16
	m.G0 = bg
	H = base.B2i32(2 <= uint32(Q))
	f = bg
	goto n
o:
	if H != 0 {
		aw = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = H
		a4 = V
		goto ab
	}
	af = base.B2i32(Q == 0)
	goto p
q:
	if af != 0 {
		aH = af
		aI = R
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	bh = base.B2i32(ag == 2)
	if ag == 2 {
		aH = ag
		aI = bh
		goto e
	}
	ah = ag
	aE = bh
	goto r
s:
	aF = 0
	bj = 1
	m.StepsLeft = b - 1
	cw = Fn4575(m, c, ah, aF, aF, bj)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == bj {
		p = ah
		q = aE
		r = S
		s = T
		t = U
		u = H
		v = V
		w = aF
		goto b
	}
	aG = cw
	goto t
u:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&8192 != 0 {
		goto az
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bl = cA
aA:
	cB = m.G0
	bm = 16
	aJ = cB - bm
	m.G0 = aJ
	m.StepsLeft = b - 1
	bn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bn
	cC = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	cD = Fn10684(m, cC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + bm
	ai = base.B2i32(base.B2i32(cD != 0) == 0)
	aK = bl
	goto v
az:
	bl = int32(uint32(bk)>>15) & 127
	goto aA
w:
	if ai != 0 {
		bz = ai
		C = aK
		I = S
		aO = T
		J = U
		K = H
		aP = V
		goto O
	}
	bo = 0
	bp = 10
	bq = bo
	br = bo
	j = c + 12
	B = c + 20
	goto x
z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&8192 == 0 {
		goto aB
	}
	if uint32(int32(uint32(aj)>>15)&127) <= uint32(k) {
		F = g
		ay = k
		az = aj
		aA = j
		aB = y
		aC = j
		aD = B
		goto d
	}
	bt = j
aC:
	cI = *(*int32)(unsafe.Add(a, uint32(bt+y)))
	W = base.B2i32(g == 10)
	z = cI
	goto A
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if cG <= k {
		F = g
		ay = k
		az = aj
		aA = aL
		aB = y
		aC = j
		aD = B
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	bt = cH
	goto aC
B:
	if W != 0 {
		bx = W
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	goto C
D:
	m.StepsLeft = b - 1
	cL = Fn10938(m, 2, f)
	a = m.M
	b = m.StepsLeft
	bu = 1
	cM = m.G1
	if cM == bu {
		p = g
		q = k
		r = W
		s = z
		t = y
		u = j
		v = B
		w = bu
		goto b
	}
	ak = cL
	goto E
F:
	m.StepsLeft = b - 1
	cO = Fn4112(m, ak, z, g)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = g
		q = k
		r = ak
		s = z
		t = y
		u = j
		v = B
		w = 2
		goto b
	}
	al = cO
	goto G
H:
	bv = base.B2i32(0 <= al)
	if 0 <= al {
		aM = g
		aN = bv
		goto M
	}
	bw = bv
	goto I
K:
	by = g
	goto L
N:
	g = aM
	k = k + 1
	bs = aN
	aL = z
	y = y + 4
	goto y
P:
	cU = base.B2i32(C <= 0)
	if C <= 0 {
		bX = cU
		bY = C
		bZ = I
		b0 = aO
		b1 = J
		b2 = K
		b3 = aP
		goto ah
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L & 8192
	if N != 0 {
		goto aD
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bA = cV
aE:
	D = *(*int32)(unsafe.Add(a, uint32(bA)))
	cW = base.B2i32(C == 1)
	if C == 1 {
		F = D
		ay = cW
		az = I
		aA = L
		aB = J
		aC = K
		aD = N
		goto d
	}
	cX = base.B2i32(D&1 == 0)
	if D&1 == 0 {
		d = D
		bb = cX
		Y = I
		Z = L
		aa = J
		ab = K
		ac = N
		goto f
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	bB = cY & 1
	if bB != 0 {
		d = D
		bb = bB
		Y = I
		Z = L
		aa = J
		ab = K
		ac = N
		goto f
	}
	if N != 0 {
		goto aF
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aQ = cZ
aG:
	if aQ < 2 {
		h = D
		goto a
	}
	bC = c + 12
	am = D
	an = 4
	aR = 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto aI
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bD = c0
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(bD+an)))
	if ao&1 != 0 {
		goto aK
	}
	bF = am
	bG = an
	bH = ao
	bI = L
	bJ = aR
	O = bC
	X = c + 20
	goto Q
aD:
	bA = c + 12
	goto aE
aF:
	aQ = int32(uint32(L)>>15) & 127
	goto aG
aI:
	bD = bC
	goto aJ
aK:
	if am < ao {
		goto aL
	}
	aS = ao
aM:
	bE = aR + 1
	if aQ != bE {
		am = aS
		an = an + 4
		aR = bE
		goto aH
	}
	h = aS
	goto a
aL:
	aS = am
	goto aM
S:
	if ap&8192 == 0 {
		goto aN
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(E) {
		h = l
		goto a
	}
	aT = O
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(P+aT)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c4
	aU = aT
	aq = f + 12
	goto T
aN:
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c2 <= E {
		h = l
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	aT = c3
	goto aO
U:
	c6 = m.G1
	if c6 == 2 {
		goto aP
	}
	as = l
	aV = 135
	aW = 1
	aX = aq
aQ:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aR
	}
	bL = 0
aS:
	if base.B2i32(df == 0)|base.B2i32(bL == 0) != 0 {
		goto aT
	}
	bN = as
aU:
	dp = m.G1
	if dp == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dz = m.G1
	if dz == 1 {
		p = l
		q = P
		r = aU
		s = aq
		t = E
		u = O
		v = X
		w = 3
		goto b
	}
	au = bO
	goto V
aP:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = db
	aV = dc
	aW = dd
	aX = de
	goto aQ
aW:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aX
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bO = 0
	goto g
aR:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bL = dm
	goto aS
aT:
	bM = 1
	m.StepsLeft = b - 1
	dn = Fn10770(m, as, aV, aW, aX, bM)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == bM {
		goto aW
	}
	bN = dn
	goto aU
aV:
	bO = bN
	goto g
W:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = dB
	goto X
Y:
	m.StepsLeft = b - 1
	dD = Fn4112(m, au, l, av)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		p = l
		q = P
		r = av
		s = au
		t = E
		u = O
		v = X
		w = 4
		goto b
	}
	aY = dD
	goto Z
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < aY {
		goto aX
	}
	bQ = l
aY:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	l = bQ
	P = P + 4
	bK = bP
	ap = dG
	E = E + 1
	goto R
aX:
	bQ = bP
	goto aY
ac:
	bR = 0
	dI = m.G1
	if dI == 2 {
		goto aZ
	}
	ax = aw
	a6 = bR
	a7 = 1
a0:
	dQ = m.G1
	if dQ == 2 {
		goto a1
	}
	a8 = bR
a2:
	dX = m.G1
	bS = 0
	if base.B2i32(dX == bS)|base.B2i32(a8 == bS) != 0 {
		goto a3
	}
	a9 = ax
a4:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(a8 == 1) != 0 {
		goto a5
	}
a6:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
a8:
	ec = m.G1
	if ec == 1 {
		p = aw
		q = aZ
		r = a0
		s = a1
		t = a2
		u = a3
		v = a4
		w = 5
		goto b
	}
	goto ad
aZ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(a5)))
	dO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ax = dN
	a6 = dO
	a7 = dP
	goto a0
h:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bV
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bU
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a7
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto a8
a1:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a8 = dW
	goto a2
a3:
	m.StepsLeft = b - 1
	dY = Fn10703(m, ax, a6, a7)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bU = ax
		bV = 0
		goto h
	}
	a9 = dY
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5130(m, a9)
	a = m.M
	b = m.StepsLeft
	bT = 1
	d1 = m.G1
	if d1 == bT {
		bU = a9
		bV = bT
		goto h
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ef = base.B2i32(F != 10)
	if F != 10 {
		h = F
		goto a
	}
	bW = ef
	goto ag
ai:
	h = 2
	goto a
aj:
	ad = bb
	goto ak
al:
	if ad != 0 {
		o = d
		G = ad
		goto c
	}
	if d&3 != 0 {
		o = d
		G = ad
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ej&31 - 4
	goto am
an:
	switch n {
	case 0:
		ae = d
		goto ar
	case 1:
	default:
		o = d
		G = n
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	em = *(*int32)(unsafe.Add(a, _consts[46]))
	if el != em {
		o = d
		G = n
		goto c
	}
	en = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if en&4 != 0 {
		o = d
		G = n
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	ep = Fn4065(m, c, d)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		p = d
		q = n
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		w = 6
		goto b
	}
	bc = ep
	goto aq
as:
	et = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if et&2 != 0 {
		o = ae
		G = n
		goto c
	}
	goto at
au:
	m.StepsLeft = b - 1
	ev = Fn4066(m, c, ae)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ae
		q = n
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		w = 7
		goto b
	}
	bd = ev
	goto av
aw:
	b4 = 1
	m.StepsLeft = b - 1
	ez = Fn4067(m, c, b4, o)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b4 {
		p = o
		q = G
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		w = 8
		goto b
	}
	b5 = ez
	goto ax
ay:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
}
func Fn4740(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ef, eg, eh, ei, ej, g, ek, el, em, en, eo, ep, eq, er, es int32
	var et, S, b8, b9, ca, cb, cc, v, cd, w, x, eu, ev, ew, ex, ey int32
	var ez, eA, h, eB, eC, d, eD, eE, eF, ce, eG, eH, ap, a8, cf, cg int32
	var ch, a9, ci, eI, cj, eJ, ba, T, c, bb, aq, K, y, z, eK, ck int32
	var eL, eM, e, eN, eO, cl, eP, eQ, eR, eS, eT, cm, eU, eV, ar, cn int32
	var eW, eX, bc, eY, eZ, e0, e1, e2, e3, e4, e5, co, e6, e7, cp, e8 int32
	var e9, fa, fb, fc, fd, fe, cq, ff, fg, fh, cr, cs, fi, bd, fj, U int32
	var fk, fl, V, fm, W, fn, fo, fp, fq, fr, as, fs, ft, fu, fv, X int32
	var ct, cu, cv, fw, fx, fy, fz, fA, fB, fC, cw, fD, fE, cx, cy, cz int32
	var cA, fF, cB, cC, cD, fG, fH, fI, be, cE, bf, bg, bh, cF, cG, bi int32
	var fJ, cH, fK, fL, fM, fN, fO, fP, fQ, fR, at, fS, fT, fU, cI, fV int32
	var L, fW, fX, bj, fY, cJ, bk, bl, cK, fZ, Y, f0, f1, au, f2, bm int32
	var f3, f4, N, D, cL, f5, bn, Z, av, cM, cN, f6, f7, cO, cP, f8 int32
	var f9, bo, cQ, cR, ga, gb, gc, gd, cS, bp, cT, ge, cU, gf, cV, gg int32
	var bq, gh, gi, gj, br, gk, gl, gm, cW, gn, aa, E, O, aw, ax, F int32
	var G, H, gp, cX, cY, gq, cZ, gr, ay, az, gs, gt, c0, bs, gu, gv int32
	var gw, aA, gx, aB, gy, gz, gA, gB, gC, bt, gD, gE, gF, I, c1, c2 int32
	var gG, gH, gI, gJ, gK, gL, gM, bu, gN, c3, c4, gO, gP, bv, gQ, bw int32
	var ab, c5, gR, gS, gT, aC, gU, c6, bx, gV, c7, gW, gX, gY, by, gZ int32
	var g0, c8, g1, aD, g2, g3, g4, c9, g5, da, db, g6, dc, dd, g7, g8 int32
	var g9, ha, hb, hc, bz, hd, he, hf, de, hg, ac, hh, hi, hj, hk, aE int32
	var ad, hl, aF, hm, hn, ho, hp, hq, A, hr, hs, ht, hu, hv, hw, hx int32
	var hy, ae, P, aG, aH, aI, aJ, bA, df, hz, hA, hB, hC, hD, hE, hF int32
	var bB, hG, hH, aK, dg, hI, hJ, hK, dh, hL, aL, di, dj, hM, dk, dl int32
	var hN, hO, bC, hP, aM, hQ, hR, dm, hS, dn, hT, do, dp, hU, hV, hW int32
	var hX, hY, hZ, B, h0, h1, h2, bD, h3, bE, h4, dq, af, h5, bF, h6 int32
	var dr, bG, bH, ds, h7, ag, h8, h9, aN, ia, dt, j, du, dv, ah, ai int32
	var aj, ak, al, ib, bI, dw, ic, aO, aP, bJ, id, dx, ie, ig, ih, ii int32
	var ij, bK, ik, il, im, aQ, bL, dy, in, io, ip, iq, ir, is, it, dz int32
	var iu, iv, bM, iw, dA, ix, iy, iz, dB, iA, iB, iC, iD, iE, iF, iG int32
	var iH, bN, iI, iJ, iK, iL, iM, bO, am, aR, bP, bQ, bR, bS, bT, bU int32
	var iN, Q, iO, iP, iQ, iR, iS, aS, iT, iU, iV, iW, aT, dC, dD, dE int32
	var iX, iY, iZ, i0, i1, i2, i3, dF, i4, i5, dG, aU, an, bV, dH, dI int32
	var i6, aV, dJ, i7, i8, aW, aX, aY, bW, i9, dK, ja, jb, dL, dM, jc int32
	var jd, je, jf, jg, jh, ji, aZ, jj, jk, jl, dN, jm, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, jn, dY, ao, a0, a1, R, a2, a3, a4, a5 int32
	var a6, jo, jp, bX, jq, dZ, jr, js, jt, ju, jv, bY, jw, jx, jy, C int32
	var bZ, d0, jz, jA, jB, jC, jD, jE, jF, b0, jG, jH, d1, J, jI, jJ int32
	var jK, d2, jL, d3, b1, d4, d5, jM, jN, b2, d6, b3, d7, jO, jP, d8 int32
	var d9, ea, eb, b4, b5, b6, jQ, ec, a7, jR, jS, jT, ed, jU, jV, ee int32
	var jW, jX, jY, jZ, j0, j1, b7, j2, j3, j4, j5, j6, k, l, n, o int32
	var p, q, r, s, t, u, j7, j8, j9, ka, kb, kc, i, kd, ke, kf int32
	_, _ = ix, jR
	f = 0
	ef = m.G1
	if ef == 2 {
		goto v
	}
	S = l0
	b8 = f
	b9 = f
	ca = f
	cb = f
	cc = f
	v = f
	cd = f
	w = f
	x = f
w:
	eu = m.G1
	if eu == 2 {
		goto x
	}
	h = f
y:
	eB = m.G1
	if eB == 0 {
		goto z
	}
	T = S
	c = b8
	bb = b9
	aq = ca
	K = cb
	y = cc
	z = cd
A:
	eK = m.G1
	ck = 0
	if base.B2i32(eK == ck)|base.B2i32(h == ck) != 0 {
		goto B
	}
	e = bb
C:
	eN = m.G1
	if eN == 0 {
		goto D
	}
E:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	bd = aq
G:
	fj = m.G1
	if fj != 0 {
		goto H
	}
	U = base.B2i32(bd == 0)
I:
	fk = m.G1
	if fk == 0 {
		goto J
	}
	V = T
K:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	L = U
M:
	fW = m.G1
	if fW == 0 {
		goto N
	}
	D = V
	cL = L
O:
	f5 = m.G1
	if f5 == 0 {
		goto P
	}
	aa = e
	E = cL
	O = K
	aw = y
	ax = v
	F = z
	G = w
	H = x
Q:
	gp = m.G1
	if gp == 0 {
		goto R
	}
	ay = aw
	az = ax
S:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
U:
	c0 = ay
	bs = az
V:
	gu = m.G1
	if gu == 0 {
		goto W
	}
	aA = c0
X:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	ac = aA
Z:
	hh = m.G1
	if hh == 0 {
		goto aa
	}
	aE = aa
	ad = bs
ab:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	bE = aE
ad:
	h4 = m.G1
	if h4 == 0 {
		goto ae
	}
	dt = D
	j = bE
	du = E
	dv = O
	ah = ac
	ai = ad
	aj = F
	ak = G
	al = H
af:
	ib = m.G1
	if ib == 0 {
		goto ag
	}
	aO = dt
	aP = du
	bJ = dv
ah:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
aj:
	iM = m.G1
	if iM == 0 {
		goto ak
	}
	bO = aO
	am = j
	aR = aP
	bP = bJ
	bQ = ah
	bR = ai
	bS = aj
	bT = ak
	bU = al
al:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(h == 7) != 0 {
		goto am
	}
	dO = bP
an:
	dP = bO
	dQ = am
	dR = aR
	dS = dO
	dT = bQ
	dU = bR
	dV = bS
	dW = bT
	dX = bU
ao:
	jn = m.G1
	if jn != 0 {
		goto ap
	}
	dY = 1
aq:
	ao = dY
	a0 = dQ
	a1 = dR
	R = dS
	a2 = dT
	a3 = dU
	a4 = dV
	a5 = dW
	a6 = dX
d:
	jo = m.G1
	if jo == 0 {
		goto ar
	}
	bX = a0
as:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
au:
	j6 = m.G1
	if j6 == 0 {
		goto av
	}
	m.StepsLeft = b
	return
v:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 40
	ej = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	el = *(*int32)(unsafe.Add(a, uint32(g)+12))
	em = *(*int32)(unsafe.Add(a, uint32(g)+16))
	en = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	er = *(*int32)(unsafe.Add(a, uint32(g)+36))
	es = *(*int32)(unsafe.Add(a, uint32(g)+8))
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = ek
	b8 = et
	b9 = es
	ca = el
	cb = em
	cc = en
	v = eo
	cd = ep
	w = eq
	x = er
	goto w
a:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = u
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 40
	m.StepsLeft = b
	return
x:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	h = eA
	goto y
z:
	eC = m.G0
	d = eC - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = S
	eD = *(*int32)(unsafe.Add(a, uint32(S+76)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eD
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[47]))))
	if eE&8 != 0 {
		goto aw
	}
ax:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(eH+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8
	cf = 12
	cg = *(*int32)(unsafe.Add(a, uint32(ap+cf)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ch+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(a9+44)))
	eI = *(*int32)(unsafe.Add(a, uint32(ch+cf)))
	cj = base.B2i32(ci != eI)
	if cj == a8 {
		goto ay
	}
	ba = a8
az:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ba
	T = ap
	c = d
	bb = ba
	aq = cj
	K = cg
	y = ci
	z = a9
	goto A
aw:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ce = eF + 248
	eG = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = eG + 1
	goto ax
ay:
	eJ = *(*int32)(unsafe.Add(a, uint32(a9+48)))
	ba = eJ
	goto az
B:
	m.StepsLeft = b - 1
	eL = Fn5695(m, 49176)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		k = T
		l = bb
		n = aq
		o = K
		p = y
		q = v
		r = z
		s = w
		t = x
		u = 0
		goto a
	}
	e = eL
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	goto E
F:
	cl = 0
	eP = m.G1
	if eP == 2 {
		goto aA
	}
	ar = e
	cn = cl
aB:
	eW = m.G0
	eX = m.G1
	if eX != 0 {
		goto aC
	}
	bc = eW
aD:
	eY = m.G1
	eZ = m.G1
	if eZ == 2 {
		goto aE
	}
	co = cl
aF:
	if base.B2i32(eY == 0)|base.B2i32(co == 0) != 0 {
		goto aG
	}
	cp = ar
aH:
	e8 = m.G1
	if e8 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cs = 1
	fi = m.G1
	if fi == cs {
		k = T
		l = e
		n = aq
		o = K
		p = y
		q = v
		r = z
		s = w
		t = x
		u = cs
		goto a
	}
	bd = cr
	goto G
aJ:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ar
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bc
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	cr = 0
	goto j
aA:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cm)))
	eV = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ar = eU
	cn = eV
	goto aB
aC:
	bc = cn
	goto aD
aE:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	co = e5
	goto aF
aG:
	m.StepsLeft = b - 1
	e6 = Fn12260(m, ar)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aJ
	}
	cp = e6
	goto aH
aI:
	m.G0 = bc
	cr = cp
	goto j
H:
	U = bd
	goto I
J:
	if U != 0 {
		D = T
		cL = U
		goto O
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = fl
	goto K
L:
	W = 0
	fn = m.G1
	if fn == 2 {
		goto aK
	}
	X = V
	ct = W
	cu = W
	cv = W
aL:
	fw = m.G1
	if fw == 2 {
		goto aM
	}
	cw = W
aN:
	fD = m.G1
	fE = m.G1
	if fE != 0 {
		goto aO
	}
	cx = 12
	cy = *(*int32)(unsafe.Add(a, uint32(X+cx)))
	cz = 16
	cA = cy + cz
	fF = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(X+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+cz)))
	fG = *(*int32)(unsafe.Add(a, uint32(cD+44)))
	fH = *(*int32)(unsafe.Add(a, uint32(cC+cx)))
	if fG == fH {
		goto aP
	}
	be = cB
aQ:
	cE = *(*int32)(unsafe.Add(a, uint32(cy+20)))
	bf = fF
	bg = cE
	bh = be
	cF = base.B2i32(be == cE)
aR:
	if cF != 0 {
		goto aS
	}
	cG = 1
aT:
	bi = 0
	fJ = m.G1
	if base.B2i32(fJ == bi)|base.B2i32(cw == bi) != 0 {
		goto aU
	}
	cH = bi
aV:
	if cH != 0 {
		goto aW
	}
aX:
	fL = m.G1
	if fL == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fV = m.G1
	if fV == 1 {
		k = V
		l = e
		n = U
		o = K
		p = y
		q = v
		r = z
		s = w
		t = x
		u = 2
		goto a
	}
	L = cI
	goto M
aK:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(as)))
	ft = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	X = fs
	ct = fv
	cu = ft
	cv = fu
	goto aL
aZ:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(at))) = X
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bf
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	cI = 0
	goto k
aM:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cw = fC
	goto aN
aO:
	bf = ct
	bg = cu
	bh = cv
	cF = W
	goto aR
aP:
	fI = *(*int32)(unsafe.Add(a, uint32(cD+48)))
	be = fI
	goto aQ
aS:
	cG = fD
	goto aT
aU:
	cH = cG
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn11346(m, X, bg, bh)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto aZ
	}
	goto aX
aY:
	cI = bf
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = K
	fX = m.G0
	bj = fX - 16
	m.G0 = bj
	if e == 0 {
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, _consts[49]))
	if fY != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn12592(m, e)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = bj + 16
	bm = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+24)))
	N = *(*int32)(unsafe.Add(a, uint32(f4+76)))
	switch L - 6 {
	case 0:
		ao = bm
		a0 = N
		a1 = L
		R = N
		a2 = y
		a3 = v
		a4 = z
		a5 = w
		a6 = x
		goto d
	default:
		bO = bm
		am = N
		aR = L
		bP = N
		bQ = y
		bR = v
		bS = z
		bT = w
		bU = x
		goto al
	case 2:
		dt = bm
		j = N
		du = L
		dv = N
		ah = y
		ai = v
		aj = z
		ak = w
		al = x
		goto af
	}
a0:
	cJ = *(*int32)(unsafe.Add(a, _consts[50]))
	if cJ == 0 {
		goto a1
	}
	Y = cJ
a2:
	if Y == 0 {
		au = Y
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[51]))
	if f0 != 0 {
		au = Y
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	m.StepsLeft = b - 1
	Fn5620(m, f1, e)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	f2 = Fn5502(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, f2, e)
	a = m.M
	b = m.StepsLeft
	goto e
a1:
	m.StepsLeft = b - 1
	bk = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bk
	bl = 0
	if bk == bl {
		au = bl
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if cK == 0 {
		au = bl
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	Y = fZ
	goto a2
P:
	bn = 16
	*(*int32)(unsafe.Add(a, uint32(D+12))) = c + bn
	Z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	av = *(*int32)(unsafe.Add(a, uint32(Z+bn)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	cN = cM + 20
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+bn))))
	if f6&1 == 0 {
		goto a3
	}
	cO = cN
a4:
	cP = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if cP < 2 {
		bo = c + 12
		goto l
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if f8&32 != 0 {
		bo = av + 12
		goto l
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(av+20)))
	bo = f9
l:
	cQ = Z + 16
	cR = 2
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+24)))
	*(*int32)(unsafe.Add(a, uint32(gb+76))) = cR
	gc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[52])))
	cS = gd
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cS+20)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cT != 3 {
		goto a6
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	cS = ge
	goto a5
a3:
	f7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = f7
	goto a4
m:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = 24
	gh = *(*int32)(unsafe.Add(a, uint32(gg+bq)))
	*(*int32)(unsafe.Add(a, uint32(gh - -64))) = cV
	gi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gj = *(*int32)(unsafe.Add(a, uint32(gi+bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(gj+68))) = br
	gk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+bq)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(gm+12)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cW+22))))
	aa = Z
	E = cO
	O = br
	aw = cW
	ax = base.B2i32(gn&8 == br)
	F = bo
	G = cP
	H = cQ
	goto Q
n:
	cV = 0
	goto m
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	if cU == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	gf = Fn10682(m, cU)
	a = m.M
	b = m.StepsLeft
	cV = gf
	goto m
a6:
	if cT-2 != 0 {
		goto a7
	}
	goto n
R:
	if ax != 0 {
		c0 = aw
		bs = ax
		goto V
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cY = 8
	gq = *(*int32)(unsafe.Add(a, uint32(cX+cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cX+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 524288
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gq
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(cZ+cY)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gr
	ay = aw + 16
	az = c + 52
	goto S
T:
	m.StepsLeft = b - 1
	Fn11358(m, az, ay, 0)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		k = D
		l = aa
		n = E
		o = O
		p = ay
		q = az
		r = F
		s = G
		t = H
		u = 3
		goto a
	}
	goto U
W:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[52])))
	aA = gw
	goto X
Y:
	aB = 0
	gy = m.G1
	if gy == 2 {
		goto a8
	}
	I = aA
	c1 = aB
	c2 = aB
a9:
	gG = m.G1
	if gG == 2 {
		goto ba
	}
	bu = aB
bb:
	gN = m.G1
	if gN == 0 {
		goto bc
	}
	bw = c1
	ab = c2
	c5 = aB
bd:
	gR = m.G1
	if gR == 0 {
		goto be
	}
	aC = bw
bf:
	gU = m.G1
	if aC != 0 {
		goto bg
	}
	c6 = 1
bh:
	bx = 0
	gV = m.G1
	if base.B2i32(gV == bx)|base.B2i32(bu == bx) != 0 {
		goto bi
	}
	c7 = bx
bj:
	if c7 != 0 {
		goto bk
	}
bl:
	gX = m.G1
	if gX == 0 {
		goto bm
	}
	by = ab
bn:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bu == 1) != 0 {
		goto bo
	}
	aD = I
bp:
	g2 = m.G1
	if g2 == 0 {
		goto bq
	}
	da = aC
br:
	db = da
bs:
	g6 = m.G1
	if g6 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hg = m.G1
	if hg == 1 {
		k = D
		l = aa
		n = E
		o = O
		p = aA
		q = bs
		r = F
		s = G
		t = H
		u = 4
		goto a
	}
	ac = de
	goto Z
a8:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 12
	gC = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(bt)))
	gE = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	I = gD
	c1 = gF
	c2 = gE
	goto a9
p:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dd
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = I
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aC
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	de = 0
	goto o
ba:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	bu = gM
	goto bb
bc:
	c3 = I + 20
	c4 = 0
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if gO&1 == c4 {
		goto bu
	}
	bv = c3
bv:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	bw = c4
	ab = bv
	c5 = base.B2i32(gQ&8 == 0)
	goto bd
bu:
	gP = *(*int32)(unsafe.Add(a, uint32(c3)))
	bv = gP
	goto bv
be:
	if c5 != 0 {
		db = bw
		goto bs
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+2)))
	aC = gT & 64
	goto bf
bg:
	c6 = gU
	goto bh
bi:
	c7 = c6
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn7956(m, I, ab)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		dc = ab
		dd = 0
		goto p
	}
	goto bl
bm:
	gY = *(*int32)(unsafe.Add(a, _consts[53]))
	by = gY
	goto bn
bo:
	m.StepsLeft = b - 1
	g0 = Fn10548(m, I, by)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	g1 = m.G1
	if g1 == c8 {
		dc = by
		dd = c8
		goto p
	}
	aD = g0
	goto bp
bq:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if g3&32 != 0 {
		goto bw
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	c9 = g4
bx:
	g5 = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = g5
	goto br
bw:
	c9 = aD + 12
	goto bx
bt:
	de = db
	goto o
aa:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+24)))
	hk = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	aE = hk
	ad = hj
	goto ab
ac:
	aF = 0
	hm = m.G1
	if hm == 2 {
		goto by
	}
	ae = ad
	P = E
	aG = G
	aH = F
	aI = aE
	aJ = aF
	bA = ac
	df = aF
bz:
	hz = m.G1
	if hz == 2 {
		goto bA
	}
	bB = aF
bB:
	hG = m.G1
	hH = m.G1
	if hH != 0 {
		goto bC
	}
	aK = P
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dg != 3 {
		goto bE
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+20)))
	aK = hK
	goto bD
f:
	h3 = m.G1
	if h3 == 1 {
		k = D
		l = aE
		n = E
		o = O
		p = ac
		q = ad
		r = F
		s = G
		t = H
		u = 5
		goto a
	}
	bE = bD
	goto ad
by:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 32
	hq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(A)))
	hs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ae = hr
	P = hs
	aG = ht
	aH = hu
	aI = hv
	aJ = hw
	bA = hx
	df = hy
	goto bz
q:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dp
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = aL
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 32
	bD = 0
	goto f
bA:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	bB = hF
	goto bB
bC:
	aL = df
	di = aF
bF:
	if di != 0 {
		goto bG
	}
	dj = 1
bH:
	if dj != 0 {
		goto bI
	}
	aM = ae
bJ:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bB == 1) != 0 {
		goto bK
	}
	dn = aM
bL:
	hT = m.G1
	if hT == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	aL = dh
	di = base.B2i32(hL&1 == 0)
	goto bF
bN:
	dh = 10
	goto r
bE:
	if dg == 2 {
		goto bN
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	dh = hI
	goto r
bG:
	dj = hG
	goto bH
bI:
	hM = m.G1
	dk = 0
	if base.B2i32(hM == dk)|base.B2i32(bB == dk) != 0 {
		goto bO
	}
	bC = ae
bP:
	hP = m.G1
	if hP == 0 {
		goto bQ
	}
	aM = bC
	goto bJ
bO:
	dl = 0
	m.StepsLeft = b - 1
	hN = Fn11018(m, ae, P, aL, aG, aH, aI, aJ, dl)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		do = ae
		dp = dl
		goto q
	}
	bC = hN
	goto bP
bQ:
	bD = bC
	goto f
bK:
	m.StepsLeft = b - 1
	hR = Fn11019(m, aM, P, aL, aG, aH, aI, aJ, bA)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hS = m.G1
	if hS == dm {
		do = aM
		dp = dm
		goto q
	}
	dn = hR
	goto bL
bM:
	bD = dn
	goto f
ae:
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	dq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = dq
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h5 = m.G0
	bF = h5 - 16
	m.G0 = bF
	if af == 0 {
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if h6 != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn12592(m, af)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = bF + 16
	dP = af
	dQ = dq
	dR = E
	dS = O
	dT = ac
	dU = ad
	dV = F
	dW = G
	dX = H
	goto ao
bR:
	dr = *(*int32)(unsafe.Add(a, _consts[50]))
	if dr == 0 {
		goto bS
	}
	ag = dr
bT:
	if ag == 0 {
		aN = ag
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if h8 != 0 {
		aN = ag
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ag+328)))
	m.StepsLeft = b - 1
	Fn5620(m, h9, af)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	ia = Fn5502(m, aN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, ia, af)
	a = m.M
	b = m.StepsLeft
	goto g
bS:
	m.StepsLeft = b - 1
	bG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bG
	bH = 0
	if bG == bH {
		aN = bH
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if ds == 0 {
		aN = bH
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	ag = h7
	goto bT
ag:
	bI = 0
	dw = base.B2i32(j == 5)
	if j == 5 {
		ao = bI
		a0 = j
		a1 = dw
		R = bI
		a2 = ah
		a3 = ai
		a4 = aj
		a5 = ak
		a6 = al
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = ic
	aP = dw
	bJ = bI
	goto ah
ai:
	dx = 0
	ie = m.G1
	if ie == 2 {
		goto bU
	}
	aQ = aO
	bL = j
	dy = dx
bV:
	in = m.G1
	if in == 2 {
		goto bW
	}
	dz = dx
bX:
	iu = m.G1
	if iu == 0 {
		goto bY
	}
	bM = dy
bZ:
	iw = m.G1
	dA = 0
	if base.B2i32(iw == dA)|base.B2i32(dz == dA) != 0 {
		goto b0
	}
b1:
	iz = m.G1
	if iz == 0 {
		goto b2
	}
s:
	iL = m.G1
	if iL == 1 {
		k = aO
		l = j
		n = aP
		o = bJ
		p = ah
		q = ai
		r = aj
		s = ak
		t = al
		u = 6
		goto a
	}
	goto aj
bU:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(bK)))
	il = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	im = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aQ = ik
	bL = il
	dy = im
	goto bV
b3:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	goto s
bW:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	dz = it
	goto bX
bY:
	iv = *(*int32)(unsafe.Add(a, uint32(aQ+180)))
	bM = iv
	goto bZ
b0:
	m.StepsLeft = b - 1
	ix = Fn3907(m, bM, bL)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto b3
	}
	goto b1
b2:
	dB = aQ + 160
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	iB = iA & 127
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(iB)
	goto s
ak:
	ao = 1
	a0 = j
	a1 = aP
	R = j
	a2 = ah
	a3 = ai
	a4 = aj
	a5 = ak
	a6 = al
	goto d
am:
	Q = 0
	iO = m.G1
	if iO == 2 {
		goto b4
	}
	aT = aR
	dC = Q
	dD = Q
	dE = Q
b5:
	iX = m.G1
	if iX == 2 {
		goto b6
	}
	dF = Q
b7:
	i4 = m.G1
	if i4 == 0 {
		goto b8
	}
	aU = dC
	an = dD
	bV = dE
	dH = Q
	dI = Q
b9:
	i6 = m.G1
	if i6 == 0 {
		goto ca
	}
	aY = an
	bW = bV
cb:
	i9 = m.G1
	dK = 0
	if base.B2i32(i9 == dK)|base.B2i32(dF == dK) != 0 {
		goto cc
	}
	dL = aY
cd:
	dM = dL
ce:
	jc = m.G1
	if jc == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jm = m.G1
	if jm == 1 {
		k = bO
		l = am
		n = aR
		o = bP
		p = bQ
		q = bR
		r = bS
		s = bT
		t = bU
		u = 7
		goto a
	}
	dO = dN
	goto an
b4:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 16
	iS = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(aS)))
	iU = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = iT
	dC = iW
	dD = iU
	dE = iV
	goto b5
cg:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aT
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aU
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 16
	dN = 0
	goto t
b6:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dF = i3
	goto b7
b8:
	i5 = m.G0
	dG = i5 - 16
	m.G0 = dG
	aU = dG
	an = 2
	bV = 16837717
	dH = 16838111
	dI = aT - 1
	goto b9
ca:
	switch dI {
	case 0:
		aV = dH
		goto h
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	case 4:
		aW = an
		aX = bV
	default:
		dM = an
		goto ce
	}
i:
	aY = aW
	bW = aX
	goto cb
h:
	if am != 10 {
		goto ck
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dJ
	i7 = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+4)))
	aW = i8
	aX = aV
	goto i
ch:
	aV = 16856236
	goto h
cj:
	aW = an
	aX = 16872328
	goto i
ci:
	aV = 16785606
	goto h
ck:
	aW = am
	aX = aV
	goto i
cc:
	m.StepsLeft = b - 1
	ja = Fn11034(m, bW, aY, aT)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		goto cg
	}
	dL = ja
	goto cd
cf:
	m.G0 = aU + 16
	dN = dM
	goto t
ap:
	dY = dP
	goto aq
ar:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = jp
	goto as
at:
	dZ = 0
	jr = m.G1
	if jr == 2 {
		goto cl
	}
	C = bX
	bZ = ao
	d0 = dZ
cm:
	jz = m.G1
	if jz == 2 {
		goto cn
	}
	b0 = dZ
co:
	jG = m.G1
	if jG == 0 {
		goto cp
	}
	b4 = C
	b5 = bZ
	b6 = d0
cq:
	jQ = m.G1
	ec = 0
	if base.B2i32(jQ == ec)|base.B2i32(b0 == ec) != 0 {
		goto cr
	}
cs:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(b0 == 1) != 0 {
		goto ct
	}
cu:
	jV = m.G1
	if jV == 0 {
		goto cv
	}
cw:
	j5 = m.G1
	if j5 == 1 {
		k = ao
		l = bX
		n = a1
		o = R
		p = a2
		q = a3
		r = a4
		s = a5
		t = a6
		u = 8
		goto a
	}
	goto au
cl:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 12
	jv = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bY)))
	jx = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	C = jw
	bZ = jx
	d0 = jy
	goto cm
u:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = ee
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b4
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b6
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 12
	goto cw
cn:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	b0 = jF
	goto co
cp:
	jH = m.G0
	d1 = 16
	J = jH - d1
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = R
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[47]))))
	jJ = jI | 3
	*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[47]))) = uint8(jJ)
	jK = *(*int32)(unsafe.Add(a, uint32(C+d1)))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = jK
	m.StepsLeft = b - 1
	Fn11071(m, C+48)
	a = m.M
	b = m.StepsLeft
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(C+44))) = d2
	*(*int32)(unsafe.Add(a, uint32(C+36))) = d2
	m.StepsLeft = b - 1
	jL = Fn10994(m)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(jL+24)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[55])))
	if b1 != 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	d5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d5
	jM = *(*int32)(unsafe.Add(a, uint32(d5+28)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM+240)))
	b2 = jN
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[56])))
	if d6 != 0 {
		b2 = d6
		goto cy
	}
	b3 = b2
cz:
	if bZ != 0 {
		goto cA
	}
	d8 = R
cB:
	d9 = d8 & -3
	if d9 != 0 {
		goto cC
	}
	ea = 1
cD:
	if d9 != 0 {
		goto cE
	}
	eb = J + 4
cF:
	b4 = eb
	b5 = ea
	b6 = b3
	goto cq
cx:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[56]))) = d4
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[55]))) = d4
	b3 = b1
	goto cz
cA:
	d7 = b3 - -64
	jO = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = jO | 2
	jP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d8 = jP
	goto cB
cC:
	ea = -1
	goto cD
cE:
	eb = J + 8
	goto cF
cr:
	a7 = 0
	m.StepsLeft = b - 1
	jR = Fn4743(m, b6, b5, b4, a7, a7, a7)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		ee = a7
		goto u
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5147(m, 0)
	a = m.M
	b = m.StepsLeft
	ed = 1
	jU = m.G1
	if jU == ed {
		ee = ed
		goto u
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eN, eO, eP, eQ, eR, x, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, F, ak, Q, cB, G, cC, t, q, e, c, e2, e3, e4, e5, e6 int32
	var e7, e8, d, e9, fa, cD, al, y, fb, cE, fc, cF, bh, cG, fd, cH int32
	var cI, am, z, fe, cJ, bi, ff, fg, fh, fi, fj, cK, fk, fl, R, cL int32
	var fm, fn, fo, fp, fq, fr, fs, bj, ft, cM, an, cN, fu, ao, fv, cO int32
	var fw, fx, bk, fy, V, cP, fz, fA, bl, fB, fC, cQ, fD, cR, fE, cS int32
	var cT, cU, fF, fG, fH, fI, fJ, fK, cV, fL, fM, fN, bm, fO, f, fP int32
	var cW, fQ, fR, I, fS, bn, fT, fU, fV, fW, fX, ap, fY, fZ, f0, f1 int32
	var bo, aq, cX, cY, f2, f3, f4, f5, f6, f7, f8, cZ, f9, ga, bp, bq int32
	var ar, gb, c0, gc, gd, c1, ge, gf, c2, gg, gh, gi, gj, gk, gl, as int32
	var gm, gn, gp, c3, c4, gq, J, gr, gs, br, gt, gu, gv, gw, gx, at int32
	var gy, gz, gA, gB, S, au, c5, c6, gC, gD, gE, gF, gG, gH, gI, bs int32
	var gJ, gK, c7, W, K, gL, gM, c8, gN, gO, c9, av, gP, da, gQ, gR int32
	var bt, bu, gS, db, gT, gU, dc, dd, de, df, gV, gW, gX, gY, gZ, g0 int32
	var aw, g1, g2, g3, dg, g4, dh, g5, bv, g6, ax, g7, g8, g9, ha, hb int32
	var bw, hc, hd, he, di, bx, by, hf, ay, hg, hh, hi, hj, hk, hl, hm int32
	var bz, hn, dj, ho, hp, bA, hq, dk, bB, bC, hr, hs, ht, hu, hv, az int32
	var hw, hx, dl, hy, dm, dn, hz, do, dp, dq, dr, hA, hB, hC, hD, hE int32
	var hF, bD, hG, hH, hI, ds, hJ, bE, dt, hK, du, dv, B, hL, hM, X int32
	var hN, dw, hO, hP, hQ, T, hR, hS, hT, bF, dx, dy, aA, Y, hU, bG int32
	var hV, hW, hX, hY, hZ, aB, h0, h1, h2, h3, bH, aC, dz, dA, h4, h5 int32
	var h6, h7, h8, h9, ia, dB, ib, ic, bI, bJ, aD, id, dC, ie, ig, dD int32
	var ih, ii, dE, ij, ik, il, im, in, io, aE, ip, iq, ir, dF, is, Z int32
	var it, dG, iu, aF, aa, iv, iw, ix, U, iy, iz, dH, aG, iA, iB, iC int32
	var aH, bK, iD, iE, iF, ab, dI, bL, bM, bN, iG, dJ, dK, bO, aI, aJ int32
	var bP, dL, iH, aK, iI, aL, iJ, iK, iL, iM, iN, bQ, iO, iP, iQ, dM int32
	var bR, bS, iR, aM, iS, iT, iU, iV, iW, iX, iY, bT, iZ, dN, i0, i1 int32
	var bU, i2, dO, bV, bW, i3, i4, i5, i6, i7, aN, i8, i9, dP, ja, dQ int32
	var dR, jb, dS, dT, dU, dV, jc, jd, je, jf, jg, jh, bX, ji, jj, jk int32
	var dW, jl, aO, dX, jm, bY, jn, aP, jo, jp, jq, jr, js, aQ, jt, ju int32
	var jv, jw, u, dY, bZ, ac, jx, jy, jz, jA, jB, jC, jD, aR, jE, aS int32
	var jF, jG, dZ, aT, aU, jH, d0, jI, jJ, C, jK, aV, jL, jM, d1, aW int32
	var aX, jN, jO, d2, jP, d3, jQ, jR, d4, d5, d6, d7, d8, jS, d9, ea int32
	var eb, ec, jT, jU, b0, jV, jW, jX, b1, b2, b3, b4, b5, jY, jZ, j0 int32
	var j1, j2, j3, aY, j4, j5, j6, ed, j7, ee, aZ, r, L, s, v, j8 int32
	var j9, a0, ka, kb, kc, a1, kd, b6, ke, kf, kg, kh, ki, b7, kj, kk int32
	var kl, a2, b8, ef, km, kn, ko, kp, kq, kr, ks, eg, kt, ku, b9, kv int32
	var eh, ei, kw, kx, ej, ky, kz, kA, kB, kC, kD, kE, ca, kF, kG, kH int32
	var ek, kI, D, kJ, kK, kL, N, kM, kN, ad, ae, kO, el, kP, cb, kQ int32
	var kR, kS, kT, kU, a3, kV, kW, kX, kY, a4, cc, cd, ce, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, em, en, k7, k8, eo, k9, la, lb, lc, ld, le int32
	var lf, a5, lg, lh, li, ep, lj, cf, lk, a6, ll, a7, lm, eq, ln, lo int32
	var lp, lq, lr, af, ls, lt, lu, lv, lw, a8, cg, ch, ci, cj, lx, ly int32
	var lz, lA, lB, lC, lD, lE, er, lF, lG, es, lH, lI, lJ, lK, lL, lM int32
	var lN, ag, lO, lP, lQ, et, lR, eu, w, ev, lS, ck, ah, lT, lU, ew int32
	var ex, lV, cl, cm, lW, ey, lX, lY, lZ, l3, l4, l5, l6, H, l7, l8 int32
	var l9, ma, mb, mc, md, ez, me, eA, mf, mg, mh, eB, mi, mj, eC, eD int32
	var mk, ml, mm, mn, mo, mp, eE, mq, mr, ms, mt, mu, eF, mv, eG, ai int32
	var mw, mx, my, mz, mA, mB, O, mC, mD, mE, mF, mG, mH, mI, cn, co int32
	var cp, cq, cr, cs, ct, mJ, mK, mL, mM, mN, mO, mP, mQ, eH, eI, mR int32
	var mS, mT, mU, mV, mW, mX, P, mY, mZ, m0, m1, m2, aj, a9, ba, bb int32
	var bc, bd, be, bf, m3, cu, m4, m5, m6, m7, m8, cv, m9, na, nb, bg int32
	var cw, cx, nc, nd, ne, nf, ng, nh, ni, cy, nj, eJ, nk, nl, cz, nm int32
	var eK, nn, no, eL, eM, np, nq, nr, ns, nt, nu, cA, nv, nw, nx, ny int32
	var nz, g, h, i, j, k, l, n, o, p, nA, nB, nC, nD, nE, nF int32
	var A, nG, nH, nI int32
	E = 0
	eN = m.G1
	if eN == 2 {
		goto A
	}
	F = l0
	ak = l1
	Q = l2
	cB = E
	G = E
	cC = E
	t = E
	q = E
	e = E
	c = E
B:
	e2 = m.G1
	if e2 == 2 {
		goto C
	}
	d = E
D:
	e9 = m.G1
	if e9 == 0 {
		goto E
	}
	al = cB
	y = cC
F:
	fb = m.G1
	if fb == 0 {
		goto G
	}
	am = ak
	z = al
H:
	fe = m.G1
	cJ = 0
	if base.B2i32(fe == cJ)|base.B2i32(d == cJ) != 0 {
		goto I
	}
	f = am
J:
	fP = m.G1
	if fP == 0 {
		goto K
	}
	I = F
L:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	J = G
N:
	gr = m.G1
	if gr == 0 {
		goto O
	}
P:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 2) != 0 {
		goto Q
	}
	dh = I
R:
	g5 = m.G1
	if g5 == 0 {
		goto S
	}
	bv = dh
T:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
	bE = bv
V:
	if bE != 0 {
		goto W
	}
	dt = 0
X:
	hK = m.G1
	if hK != 0 {
		goto Y
	}
	du = dt
Z:
	dv = bE
	B = du
aa:
	hL = m.G1
	if hL == 0 {
		goto ab
	}
	X = dv
ac:
	hN = m.G1
	if X != 0 {
		goto ad
	}
	dw = 1
ae:
	if dw != 0 {
		goto af
	}
	aA = X
	Y = z
ag:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 5) != 0 {
		goto ah
	}
	Z = aA
ai:
	it = m.G1
	if it == 0 {
		goto aj
	}
	aF = Z
	aa = t
ak:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	U = aF
am:
	iy = m.G1
	if iy == 0 {
		goto an
	}
	aH = U
	bK = Y
ao:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
aq:
	iF = m.G1
	if iF == 0 {
		goto ar
	}
	ab = aH
	dI = f
	bL = bK
	bM = B
	bN = aa
as:
	iG = m.G1
	if iG == 0 {
		goto at
	}
	dK = dI
au:
	bO = ab
	aI = dK
	aJ = bL
	bP = bM
	dL = bN
av:
	iH = m.G1
	if iH != 0 {
		goto aw
	}
	aK = 0
ax:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	aO = bO
az:
	if aO != 0 {
		goto aA
	}
	dX = 0
aB:
	jm = m.G1
	if jm != 0 {
		goto aC
	}
	bY = dX
aD:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	ee = aI
aF:
	aZ = aO
	r = ee
	L = aJ
	s = bY
	v = aK
b:
	j8 = m.G1
	if j8 == 0 {
		goto aG
	}
	a0 = aZ
aH:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	a1 = a0
aJ:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(d == 11) != 0 {
		goto aK
	}
	D = q
aL:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 12) != 0 {
		goto aM
	}
	N = e
aN:
	kM = m.G1
	if kM == 0 {
		goto aO
	}
	ad = a1
	ae = L
aP:
	kO = m.G1
	if ae != 0 {
		goto aQ
	}
	el = 1
aR:
	if el != 0 {
		goto aS
	}
	a6 = ad
aT:
	ll = m.G1
	if ll != 0 {
		goto aU
	}
	a7 = y + 12
aV:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(d == 14) != 0 {
		goto aW
	}
	eu = a6
aX:
	w = eu
	ev = a7
aY:
	lS = m.G1
	if lS == 0 {
		goto aZ
	}
	ck = ev
	ah = c
a0:
	lT = m.G1
	if lT == 0 {
		goto a1
	}
	cm = ck
a2:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(d == 15) != 0 {
		goto a3
	}
	eG = cm
a4:
	ai = eG
g:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 16) != 0 {
		goto a5
	}
a6:
	m2 = m.G1
	if m2 == 0 {
		goto a7
	}
	aj = w
	a9 = r
	ba = ai
	bb = s
	bc = v
	bd = D
	be = N
	bf = ah
c:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(d == 17) != 0 {
		goto a8
	}
a9:
	nz = m.G1
	if nz == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 40
	eR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	eT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(x)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+24))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	F = eS
	ak = e1
	Q = eT
	cB = eU
	G = eW
	cC = eV
	t = eX
	q = eY
	e = eZ
	c = e0
	goto B
a:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = p
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = o
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 40
	m.StepsLeft = b
	return 0
C:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	d = e8
	goto D
E:
	fa = m.G0
	cD = fa - 16
	m.G0 = cD
	al = base.B2i32(F <= 0)
	y = cD
	goto F
G:
	if al != 0 {
		ab = F
		dI = ak
		bL = al
		bM = G
		bN = t
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F<<2+ak-4)))
	fc = m.G0
	cF = 16
	bh = fc - cF
	m.G0 = bh
	m.StepsLeft = b - 1
	cG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cG
	fd = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	m.StepsLeft = b - 1
	cH = Fn10683(m, fd)
	a = m.M
	b = m.StepsLeft
	m.G0 = bh + cF
	cI = base.B2i32(cH == 0)
	if cH == 0 {
		aj = F
		a9 = cE
		ba = cI
		bb = G
		bc = t
		bd = q
		be = e
		bf = c
		goto c
	}
	am = cE
	z = cI
	goto H
I:
	bi = 0
	ff = m.G1
	if ff == 2 {
		goto bb
	}
	R = am
	cL = bi
bc:
	fm = m.G1
	if fm == 2 {
		goto bd
	}
	bj = bi
be:
	ft = m.G1
	if ft == 0 {
		goto bf
	}
	an = cL
	cN = bi
bg:
	fu = m.G1
	if fu == 0 {
		goto bh
	}
	ao = an
bi:
	fv = m.G1
	cO = 0
	if base.B2i32(fv == cO)|base.B2i32(bj == cO) != 0 {
		goto bj
	}
	bk = R
bk:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	V = bk
	cP = ao
bm:
	fz = m.G1
	if fz == 0 {
		goto bn
	}
	bl = cP
bo:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(bj == 1) != 0 {
		goto bp
	}
	cR = V
bq:
	fE = m.G1
	if fE == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fO = m.G1
	if fO == 1 {
		g = F
		h = am
		i = z
		j = G
		k = t
		l = q
		n = e
		o = c
		p = 0
		goto a
	}
	f = bm
	goto J
bb:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(cK)))
	fl = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	R = fk
	cL = fl
	goto bc
h:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cU
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cT
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	bm = 0
	goto d
bd:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bj = fs
	goto be
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	an = cM
	cN = cM & 32768
	goto bg
bh:
	if cN != 0 {
		V = R
		cP = an
		goto bm
	}
	ao = int32(uint32(an)>>16) & 15
	goto bi
bj:
	m.StepsLeft = b - 1
	fw = Fn5876(m, R, ao)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		cS = R
		cT = ao
		cU = 0
		goto h
	}
	bk = fw
	goto bk
bl:
	bm = bk
	goto d
bn:
	fA = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bl = fA
	goto bo
bp:
	m.StepsLeft = b - 1
	fC = Fn5876(m, V, bl)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fD = m.G1
	if fD == cQ {
		cS = V
		cT = bl
		cU = cQ
		goto h
	}
	cR = fC
	goto bq
br:
	bm = cR
	goto d
K:
	cW = F - 1
	if cW != 0 {
		aj = cW
		a9 = f
		ba = z
		bb = G
		bc = t
		bd = q
		be = e
		bf = c
		goto c
	}
	fQ = base.B2i32(f == 2)
	if f == 2 {
		bO = fQ
		aI = f
		aJ = z
		bP = G
		dL = t
		goto av
	}
	fR = *(*int32)(unsafe.Add(a, _consts[57]))
	I = fR
	goto L
M:
	bn = 0
	fT = m.G1
	if fT == 2 {
		goto bs
	}
	bo = f
	aq = I
	cX = bn
	cY = bn
bt:
	f2 = m.G1
	if f2 == 2 {
		goto bu
	}
	cZ = bn
bv:
	f9 = m.G1
	if f9 == 0 {
		goto bw
	}
	bq = cX
	ar = cY
bx:
	gb = m.G1
	c0 = 0
	if base.B2i32(gb == c0)|base.B2i32(cZ == c0) != 0 {
		goto by
	}
	c1 = aq
bz:
	ge = m.G1
	if ge == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c4 = 1
	gq = m.G1
	if gq == c4 {
		g = I
		h = f
		i = z
		j = G
		k = t
		l = q
		n = e
		o = c
		p = c4
		goto a
	}
	J = c3
	goto N
bs:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 16
	fX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bo = fY
	aq = fZ
	cX = f1
	cY = f0
	goto bt
bB:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bq
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	c3 = 0
	goto i
bu:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cZ = f8
	goto bv
bw:
	ga = m.G0
	bp = ga - 16
	m.G0 = bp
	bq = bp + 12
	ar = bp
	goto bx
by:
	m.StepsLeft = b - 1
	gc = Fn5893(m, bo, aq, bq)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bB
	}
	c1 = gc
	goto bz
bA:
	gf = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	m.G0 = ar + 16
	if c1 != 0 {
		goto bC
	}
	c2 = 2
bD:
	c3 = c2
	goto i
bC:
	c2 = gf
	goto bD
O:
	switch J {
	case 0, 6:
		dv = I
		B = J
		goto aa
	default:
	case 2:
		bv = I
		goto T
	}
	goto P
Q:
	br = 0
	gt = m.G1
	if gt == 2 {
		goto bE
	}
	S = J
	au = 16794987
	c5 = br
	c6 = br
bF:
	gC = m.G1
	if gC == 2 {
		goto bG
	}
	bs = br
bH:
	gJ = m.G1
	if gJ == 0 {
		goto bI
	}
	W = c5
	K = c6
bJ:
	gL = m.G1
	if gL == 0 {
		goto bK
	}
	gM = m.G1
	c8 = 0
	if base.B2i32(gM == c8)|base.B2i32(bs == c8) != 0 {
		goto bL
	}
bM:
	gO = m.G1
	if gO != 0 {
		goto bN
	}
	c9 = base.B2i32(S != 2)
bO:
	av = c9
j:
	gP = m.G1
	if gP == 0 {
		goto bP
	}
	da = av
bQ:
	gQ = m.G1
	if gQ == 0 {
		goto bR
	}
	bt = S
	bu = au
bS:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bs == 1) != 0 {
		goto bT
	}
bU:
	gU = m.G1
	if gU == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g4 = m.G1
	if g4 == 1 {
		g = I
		h = f
		i = z
		j = J
		k = t
		l = q
		n = e
		o = c
		p = 2
		goto a
	}
	dh = dg
	goto R
bE:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(at)))
	gz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(at)+12))
	S = gy
	au = gz
	c5 = gB
	c6 = gA
	goto bF
l:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = df
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = de
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	dg = 0
	goto k
bG:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bs = gI
	goto bH
bI:
	gK = m.G0
	c7 = gK - 32
	m.G0 = c7
	W = 1
	K = c7
	goto bJ
bK:
	switch S {
	case 0:
		goto bW
	default:
	case 6:
		av = W
		goto j
	}
	da = W
	goto bQ
bW:
	av = 0
	goto j
bL:
	m.StepsLeft = b - 1
	Fn4977(m, 19368736, K)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		dc = S
		dd = au
		de = W
		df = 0
		goto l
	}
	goto bM
bN:
	c9 = W
	goto bO
bP:
	m.G0 = K + 32
	dg = av
	goto k
bR:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = S
	gR = *(*int32)(unsafe.Add(a, _consts[58]))
	bt = gR
	bu = K + 16
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4959(m, bt, 19368736, bu)
	a = m.M
	b = m.StepsLeft
	db = 1
	gT = m.G1
	if gT == db {
		dc = bt
		dd = bu
		de = da
		df = db
		goto l
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ax = 0
	g7 = m.G1
	if g7 == 2 {
		goto bX
	}
	di = ax
	bx = ax
	by = ax
bY:
	hf = m.G1
	if hf != 0 {
		goto bZ
	}
	ay = 0
b0:
	hg = m.G1
	if hg == 2 {
		goto b1
	}
	bz = ax
b2:
	hn = m.G1
	dj = 0
	if base.B2i32(hn == dj)|base.B2i32(bz == dj) != 0 {
		goto b3
	}
	bA = bx
b4:
	hq = m.G1
	if hq == 0 {
		goto b5
	}
	bB = bA
	bC = by
b6:
	hr = m.G1
	if hr == 0 {
		goto b7
	}
	az = ay
b8:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bz == 1) != 0 {
		goto b9
	}
	dm = az
ca:
	dn = dm
cb:
	hz = m.G1
	if hz == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hJ = m.G1
	if hJ == 1 {
		g = bv
		h = f
		i = z
		j = J
		k = t
		l = q
		n = e
		o = c
		p = 3
		goto a
	}
	bE = ds
	goto V
bX:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bw)))
	hd = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	he = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	di = hc
	bx = he
	by = hd
	goto bY
n:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = dr
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = do
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dq
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 12
	ds = 0
	goto m
bZ:
	ay = di
	goto b0
b1:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bz = hm
	goto b2
b3:
	m.StepsLeft = b - 1
	ho = Fn8261(m)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		do = ay
		dp = bx
		dq = by
		dr = 0
		goto n
	}
	bA = ho
	goto b4
b5:
	dk = *(*int32)(unsafe.Add(a, _consts[59]))
	bB = base.B2i32(bA == dk)
	bC = dk
	goto b6
b7:
	if bB == 0 {
		goto cd
	}
ce:
	hu = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	hv = Fn12528(m, hu)
	a = m.M
	b = m.StepsLeft
	az = hv
	goto b8
cd:
	hs = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+8)))
	if 0 <= ht {
		dn = ay
		goto cb
	}
	goto ce
b9:
	m.StepsLeft = b - 1
	hx = Fn12410(m, az)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hy = m.G1
	if hy == dl {
		do = az
		dp = bB
		dq = bC
		dr = dl
		goto n
	}
	dm = hx
	goto ca
cc:
	ds = dn
	goto m
W:
	dt = 6
	goto X
Y:
	du = J
	goto Z
ab:
	hM = *(*int32)(unsafe.Add(a, _consts[61]))
	X = hM
	goto ac
ad:
	dw = hN
	goto ae
af:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 4) != 0 {
		goto cf
	}
	T = X
cg:
	hR = m.G1
	if hR == 0 {
		goto ch
	}
	dx = T
	dy = z
ci:
	aA = dx
	Y = dy
	goto ag
cf:
	m.StepsLeft = b - 1
	hP = Fn9860(m, 16830066, 5)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		g = X
		h = f
		i = z
		j = B
		k = t
		l = q
		n = e
		o = c
		p = 4
		goto a
	}
	T = hP
	goto cg
ch:
	hS = base.B2i32(T&1 == 0)
	if T&1 == 0 {
		goto cj
	}
	bF = T<<8 | 14
ck:
	*(*int32)(unsafe.Add(a, _consts[61])) = bF
	dx = bF
	dy = hS
	goto ci
cj:
	m.StepsLeft = b - 1
	hT = Fn9868(m, T)
	a = m.M
	b = m.StepsLeft
	bF = hT
	goto ck
ah:
	bG = 0
	hV = m.G1
	if hV == 2 {
		goto cl
	}
	bH = f
	aC = aA
	dz = bG
	dA = bG
cm:
	h4 = m.G1
	if h4 == 2 {
		goto cn
	}
	dB = bG
co:
	ib = m.G1
	if ib == 0 {
		goto cp
	}
	bJ = dz
	aD = dA
cq:
	id = m.G1
	dC = 0
	if base.B2i32(id == dC)|base.B2i32(dB == dC) != 0 {
		goto cr
	}
	dD = aC
cs:
	ih = m.G1
	if ih == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	is = m.G1
	if is == 1 {
		g = aA
		h = f
		i = Y
		j = B
		k = t
		l = q
		n = e
		o = c
		p = 5
		goto a
	}
	Z = dF
	goto ai
cl:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 16
	hZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bH = h0
	aC = h1
	dz = h3
	dA = h2
	goto cm
cu:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bH
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bJ
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	dF = 0
	goto o
cn:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	dB = ia
	goto co
cp:
	ic = m.G0
	bI = ic - 16
	m.G0 = bI
	bJ = bI + 12
	aD = bI
	goto cq
cr:
	m.StepsLeft = b - 1
	ie = Fn5893(m, bH, aC, bJ)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cu
	}
	dD = ie
	goto cs
ct:
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	m.G0 = aD + 16
	if dD != 0 {
		goto cv
	}
	dE = 2
cw:
	dF = dE
	goto o
cv:
	dE = ii
	goto cw
aj:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	dG = 0
	iu = base.B2i32(Z == 2)
	if Z == 2 {
		aZ = iu
		r = f
		L = Y
		s = B
		v = dG
		goto b
	}
	aF = y + 8
	aa = dG
	goto ak
al:
	m.StepsLeft = b - 1
	iw = Fn9883(m, aF)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		g = aF
		h = f
		i = Y
		j = B
		k = aa
		l = q
		n = e
		o = c
		p = 6
		goto a
	}
	U = iw
	goto am
an:
	iz = *(*int32)(unsafe.Add(a, _consts[62]))
	dH = base.B2i32(iz != U)
	if dH == 0 {
		goto cx
	}
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
	iA = base.B2i32(aG == U)
	if aG == U {
		aZ = iA
		r = f
		L = aG
		s = B
		v = aa
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	iC = *(*int32)(unsafe.Add(a, _consts[58]))
	aH = iC
	bK = aG
	goto ao
cx:
	aZ = U
	r = f
	L = dH
	s = B
	v = 6
	goto b
ap:
	m.StepsLeft = b - 1
	Fn4959(m, aH, 16995245, y)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = aH
		h = f
		i = bK
		j = B
		k = aa
		l = q
		n = e
		o = c
		p = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dJ = base.B2i32(ab < 0)
	if ab < 0 {
		aj = ab
		a9 = dJ
		ba = bL
		bb = bM
		bc = bN
		bd = q
		be = e
		bf = c
		goto c
	}
	dK = dJ
	goto au
aw:
	aK = dL
	goto ax
ay:
	aL = 0
	iJ = m.G1
	if iJ == 2 {
		goto cy
	}
	dM = aL
	bR = aL
	bS = aL
cz:
	iR = m.G1
	if iR != 0 {
		goto cA
	}
	aM = 0
cB:
	iS = m.G1
	if iS == 2 {
		goto cC
	}
	bT = aL
cD:
	iZ = m.G1
	dN = 0
	if base.B2i32(iZ == dN)|base.B2i32(bT == dN) != 0 {
		goto cE
	}
	bU = bR
cF:
	i2 = m.G1
	if i2 == 0 {
		goto cG
	}
	bV = bU
	bW = bS
cH:
	i3 = m.G1
	if i3 == 0 {
		goto cI
	}
	aN = aM
cJ:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(bT == 1) != 0 {
		goto cK
	}
	dQ = aN
cL:
	dR = dQ
cM:
	jb = m.G1
	if jb == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jl = m.G1
	if jl == 1 {
		g = bO
		h = aI
		i = aJ
		j = bP
		k = aK
		l = q
		n = e
		o = c
		p = 8
		goto a
	}
	aO = dW
	goto az
cy:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 12
	iN = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	iP = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	dM = iO
	bR = iQ
	bS = iP
	goto cz
q:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = dV
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dS
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dU
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 12
	dW = 0
	goto p
cA:
	aM = dM
	goto cB
cC:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	bT = iY
	goto cD
cE:
	m.StepsLeft = b - 1
	i0 = Fn8261(m)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		dS = aM
		dT = bR
		dU = bS
		dV = 0
		goto q
	}
	bU = i0
	goto cF
cG:
	dO = *(*int32)(unsafe.Add(a, _consts[59]))
	bV = base.B2i32(bU == dO)
	bW = dO
	goto cH
cI:
	if bV == 0 {
		goto cO
	}
cP:
	i6 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	i7 = Fn12528(m, i6)
	a = m.M
	b = m.StepsLeft
	aN = i7
	goto cJ
cO:
	i4 = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4+8)))
	if 0 <= i5 {
		dR = aM
		goto cM
	}
	goto cP
cK:
	m.StepsLeft = b - 1
	i9 = Fn12410(m, aN)
	a = m.M
	b = m.StepsLeft
	dP = 1
	ja = m.G1
	if ja == dP {
		dS = aN
		dT = bV
		dU = bW
		dV = dP
		goto q
	}
	dQ = i9
	goto cL
cN:
	dW = dR
	goto p
aA:
	dX = 6
	goto aB
aC:
	bY = bP
	goto aD
aE:
	aP = 0
	jo = m.G1
	if jo == 2 {
		goto cQ
	}
	u = 1
	dY = aP
	bZ = aP
	ac = aP
cR:
	jx = m.G1
	if jx == 2 {
		goto cS
	}
	aR = aP
cT:
	jE = m.G1
	if jE != 0 {
		goto cU
	}
	aS = base.B2i32(u < 0)
cV:
	jF = m.G1
	if jF == 0 {
		goto cW
	}
	aT = aS
	aU = bZ
cX:
	jH = m.G1
	d0 = 0
	if base.B2i32(jH == d0)|base.B2i32(aR == d0) != 0 {
		goto cY
	}
	C = aT
cZ:
	jK = m.G1
	if jK == 0 {
		goto c0
	}
	aV = aU
c1:
	jL = m.G1
	if jL == 0 {
		goto c2
	}
	aW = aV
	aX = ac
c3:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(aR == 1) != 0 {
		goto c4
	}
	d3 = u
c5:
	jQ = m.G1
	if jQ == 0 {
		goto c6
	}
	d5 = d3
c7:
	d6 = d5
	d7 = aW
	d8 = aX
c8:
	jS = m.G1
	if jS == 0 {
		goto c9
	}
	d9 = d6
	ea = C
	eb = d7
	ec = d8
da:
	jT = m.G1
	if jT == 0 {
		goto db
	}
	b0 = d9
dc:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(aR == 2) != 0 {
		goto dd
	}
de:
	jX = m.G1
	if jX == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j7 = m.G1
	if j7 == 1 {
		g = aO
		h = aI
		i = aJ
		j = bY
		k = aK
		l = q
		n = e
		o = c
		p = 9
		goto a
	}
	ee = ed
	goto aF
cQ:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 16
	js = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ju = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	u = jt
	dY = jw
	bZ = ju
	ac = jv
	goto cR
e:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = b5
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b4
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 16
	ed = 0
	goto r
cS:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	aR = jD
	goto cT
cU:
	aS = dY
	goto cV
cW:
	if aS != 0 {
		d9 = u
		ea = aS
		eb = bZ
		ec = ac
		goto da
	}
	jG = *(*int32)(unsafe.Add(a, _consts[64]))
	if 4 < uint32(u) {
		goto s
	}
	if uint32(u) <= 2 {
		goto s
	}
	dZ = u<<3 + 20
dg:
	aT = jG
	aU = dZ
	goto cX
s:
	dZ = 40
	goto dg
cY:
	m.StepsLeft = b - 1
	jI = Fn5522(m, aT, 8, aU)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		b1 = u
		b2 = aT
		b3 = aU
		b4 = ac
		b5 = 0
		goto e
	}
	C = jI
	goto cZ
c0:
	*(*int64)(unsafe.Add(a, uint32(C+12))) = 2
	aV = base.B2i32(uint32(u) < 5)
	goto c1
c2:
	if aV != 0 {
		d6 = u
		d7 = aV
		d8 = ac
		goto c8
	}
	jM = *(*int32)(unsafe.Add(a, uint32(C)))
	if jM&16777216 != 0 {
		goto dh
	}
	d1 = 19360000
di:
	aW = C + 16
	aX = d1
	goto c3
dh:
	d1 = 19359888
	goto di
c4:
	m.StepsLeft = b - 1
	jO = Fn9282(m, aW, aX, u)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jP = m.G1
	if jP == d2 {
		b1 = u
		b2 = C
		b3 = aW
		b4 = aX
		b5 = d2
		goto e
	}
	d3 = jO
	goto c5
c6:
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	d4 = jR | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	d5 = d4
	goto c7
c9:
	ed = C
	goto r
db:
	jU = *(*int32)(unsafe.Add(a, _consts[58]))
	b0 = jU
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn4959(m, b0, 16967241, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		b1 = b0
		b2 = ea
		b3 = eb
		b4 = ec
		b5 = 2
		goto e
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	j9 = *(*int32)(unsafe.Add(a, _consts[57]))
	a0 = j9
	goto aH
aI:
	m.StepsLeft = b - 1
	kb = Fn5910(m, r, a0, s)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = a0
		h = r
		i = L
		j = s
		k = v
		l = q
		n = e
		o = c
		p = 10
		goto a
	}
	a1 = kb
	goto aJ
aK:
	b6 = 0
	ke = m.G1
	if ke == 2 {
		goto dj
	}
	a2 = 17014558
	b8 = b6
	ef = b6
dk:
	km = m.G1
	if km == 2 {
		goto dl
	}
	eg = b6
dm:
	kt = m.G1
	if kt == 0 {
		goto dn
	}
	b9 = ef
do:
	kv = m.G1
	eh = 0
	if base.B2i32(kv == eh)|base.B2i32(eg == eh) != 0 {
		goto dp
	}
	ej = a2
dq:
	ky = m.G1
	if ky == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kI = m.G1
	if kI == 1 {
		g = a1
		h = r
		i = L
		j = s
		k = v
		l = q
		n = e
		o = c
		p = 11
		goto a
	}
	D = ek
	goto aL
dj:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(b7)))
	kk = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	a2 = kj
	b8 = kk
	ef = kl
	goto dk
ds:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = ei
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = a2
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 12
	ek = 0
	goto t
dl:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	eg = ks
	goto dm
dn:
	ku = *(*int32)(unsafe.Add(a, _consts[46]))
	b9 = ku
	goto do
dp:
	ei = 0
	m.StepsLeft = b - 1
	kw = Fn9419(m, b9, a2, b8, ei)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto ds
	}
	ej = kw
	goto dq
dr:
	ek = ej
	goto t
aM:
	m.StepsLeft = b - 1
	kK = Fn5010(m, Q)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		g = a1
		h = r
		i = L
		j = s
		k = v
		l = D
		n = e
		o = c
		p = 12
		goto a
	}
	N = kK
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	kN = *(*int32)(unsafe.Add(a, _consts[65]))
	ad = kN
	ae = base.B2i32(r != 2)
	goto aP
aQ:
	el = kO
	goto aR
aS:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(d == 13) != 0 {
		goto dt
	}
	cf = ad
du:
	lk = m.G1
	if lk == 0 {
		w = cf
		ev = ae
		goto aY
	}
	a6 = cf
	goto aT
dt:
	cb = 0
	kQ = m.G1
	if kQ == 2 {
		goto dv
	}
	a4 = Q
	cc = ad
	cd = cb
	ce = cb
dw:
	kZ = m.G1
	k0 = m.G1
	if k0 == 2 {
		goto dx
	}
	em = cb
dy:
	if base.B2i32(kZ == 0)|base.B2i32(em == 0) != 0 {
		goto dz
	}
	eo = a4
dA:
	k9 = m.G1
	if k9 == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lj = m.G1
	if lj == 1 {
		g = ad
		h = r
		i = ae
		j = s
		k = v
		l = D
		n = N
		o = c
		p = 13
		goto a
	}
	cf = ep
	goto du
dv:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 16
	kU = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(a3)))
	kW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = kV
	cc = kW
	cd = kX
	ce = kY
	goto dw
dC:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = en
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ce
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 16
	ep = 0
	goto u
dx:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	em = k6
	goto dy
dz:
	en = 0
	m.StepsLeft = b - 1
	k7 = Fn10752(m, a4, cc, cd, ce, 10, en)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto dC
	}
	eo = k7
	goto dA
dB:
	ep = eo
	goto u
aU:
	a7 = ae
	goto aV
aW:
	eq = 1
	ln = m.G1
	if ln == 2 {
		goto dD
	}
	a8 = Q
	cg = a6
	ch = eq
	ci = a7
	cj = eq
dE:
	lx = m.G1
	ly = m.G1
	if ly == 2 {
		goto dF
	}
	er = 0
dG:
	if base.B2i32(lx == 0)|base.B2i32(er == 0) != 0 {
		goto dH
	}
	es = a8
dI:
	lH = m.G1
	if lH == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lR = m.G1
	if lR == 1 {
		g = a6
		h = r
		i = a7
		j = s
		k = v
		l = D
		n = N
		o = c
		p = 14
		goto a
	}
	eu = et
	goto aX
dD:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 20
	lr = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(af)))
	lt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(af)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(af)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(af)+16))
	a8 = ls
	cg = lt
	ch = lu
	ci = lv
	cj = lw
	goto dE
dK:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = 0
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cj
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 20
	et = 0
	goto v
dF:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	er = lE
	goto dG
dH:
	m.StepsLeft = b - 1
	lF = Fn10752(m, a8, cg, ch, ci, 10, cj)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto dK
	}
	es = lF
	goto dI
dJ:
	et = es
	goto v
aZ:
	ck = 2
	ah = base.B2i32(w == 10)
	goto a0
a1:
	if ah != 0 {
		ai = ck
		goto g
	}
	lU = base.B2i32(w == 0)
	if w == 0 {
		cl = lU
		goto f
	}
	ew = w & 3
	if ew != 0 {
		cl = ew
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(w)))
	lV = base.B2i32(ex&31 != 5)
	if ex&31 != 5 {
		cl = lV
		goto f
	}
	ai = w
	goto g
f:
	cm = cl
	goto a2
a3:
	ey = 0
	lX = m.G1
	if lX == 2 {
		goto dL
	}
	H = w
dM:
	l7 = m.G1
	if l7 == 2 {
		goto dN
	}
	ez = ey
dO:
	me = m.G1
	if me != 0 {
		goto dP
	}
	eA = base.B2i32(H == 0)
dQ:
	mf = m.G1
	if mf == 0 {
		goto dR
	}
dS:
	mh = m.G1
	eB = 0
	if base.B2i32(mh == eB)|base.B2i32(ez == eB) != 0 {
		goto dT
	}
	eC = H
dU:
	eD = eC
dV:
	mk = m.G1
	if mk == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mv = m.G1
	if mv == 1 {
		g = w
		h = r
		i = cm
		j = s
		k = v
		l = D
		n = N
		o = ah
		p = 15
		goto a
	}
	eG = eF
	goto a4
dL:
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = l6
	goto dM
dX:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + eE
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = H
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + eE
	eF = 0
	goto w
dN:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	ez = md
	goto dO
dP:
	eA = ey
	goto dQ
dR:
	if eA != 0 {
		goto x
	}
	if H&3 != 0 {
		goto x
	}
	mg = *(*int32)(unsafe.Add(a, uint32(H)))
	if mg&31 == 5 {
		eD = H
		goto dV
	}
x:
	goto dS
dT:
	m.StepsLeft = b - 1
	mi = Fn7540(m, H, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		goto dX
	}
	eC = mi
	goto dU
dW:
	eF = eD
	goto w
a5:
	mx = m.G1
	if mx == 2 {
		goto dY
	}
	cn = Q
	co = ai
	cp = N
	cq = D
	cr = r
	cs = s
	ct = v
dZ:
	mJ = m.G1
	mK = m.G1
	if mK == 2 {
		goto d0
	}
	eH = 0
d1:
	if base.B2i32(mJ == 0)|base.B2i32(eH == 0) != 0 {
		goto d2
	}
y:
	m1 = m.G1
	if m1 == 1 {
		g = w
		h = r
		i = ai
		j = s
		k = v
		l = D
		n = N
		o = ah
		p = 16
		goto a
	}
	goto a6
dY:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 28
	mB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(O)))
	mD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(O)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(O)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(O)+24))
	cn = mC
	co = mD
	cp = mE
	cq = mF
	cr = mG
	cs = mH
	ct = mI
	goto dZ
d3:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = eI
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cn
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = ct
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 28
	goto y
d0:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	eH = mQ
	goto d1
d2:
	eI = 0
	m.StepsLeft = b - 1
	Fn5121(m, cn, co, cp, cq, cr, cs, ct, eI)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto d3
	}
	goto y
a7:
	m.G0 = y + 16
	m.StepsLeft = b
	return D
a8:
	cu = 0
	m4 = m.G1
	if m4 == 2 {
		goto d4
	}
	bg = aj
	cw = cu
	cx = cu
d5:
	nc = m.G1
	if nc == 2 {
		goto d6
	}
	cy = cu
d7:
	nj = m.G1
	eJ = 0
	if base.B2i32(nj == eJ)|base.B2i32(cy == eJ) != 0 {
		goto d8
	}
	cz = bg
d9:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(cy == 1) != 0 {
		goto ea
	}
eb:
	no = m.G1
	if no == 0 {
		goto ec
	}
ed:
	ny = m.G1
	if ny == 1 {
		g = aj
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = bf
		p = 17
		goto a
	}
	goto a9
d4:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 12
	m8 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	na = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	bg = m9
	cw = na
	cx = nb
	goto d5
z:
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = eM
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 4
	nu = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eL
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cx
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 12
	goto ed
d6:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 4
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	cy = ni
	goto d7
d8:
	m.StepsLeft = b - 1
	nk = Fn10703(m, bg, cw, cx)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		eL = bg
		eM = 0
		goto z
	}
	cz = nk
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn5130(m, cz)
	a = m.M
	b = m.StepsLeft
	eK = 1
	nn = m.G1
	if nn == eK {
		eL = cz
		eM = eK
		goto z
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, dt, du, dv, dw, dx, u, dy, dz, dA, dB, dC, dD, dE, bN, d int32
	var C, v, aV, bO, q, dF, dG, dH, dI, dJ, dK, dL, e, dM, dN, aW int32
	var I, n, dO, bP, bQ, bR, dP, dQ, aX, dR, bS, dS, dT, bT, l, dU int32
	var aY, dV, dW, dX, dY, dZ, aZ, d0, d1, d2, r, bU, bV, d3, d4, d5 int32
	var d6, d7, d8, d9, J, ea, eb, bW, ah, D, ec, ed, ee, K, ef, bX int32
	var eg, bY, eh, ei, a0, ej, L, ek, bZ, el, b0, em, a1, en, ai, eo int32
	var ep, eq, b1, er, es, b2, aj, b3, et, eu, ev, b4, ew, ak, al, am int32
	var ex, ey, ez, eA, eB, eC, a2, eD, eE, eF, b5, b6, eG, an, eH, b7 int32
	var eI, ao, eJ, b8, eK, eL, eM, eN, eO, b9, eP, eQ, w, ca, eR, eS int32
	var eT, eU, eV, eW, eX, cb, eY, eZ, a3, e0, e1, a4, e2, cc, cd, e3 int32
	var e4, ce, cf, e5, e6, e7, e8, e9, fa, fb, cg, fc, fd, fe, ch, ff int32
	var c, fg, a5, a6, E, fh, ci, fi, fj, fk, fl, fm, cj, fn, fo, x int32
	var ck, fp, fq, fr, fs, ft, fu, fv, cl, fw, fx, a7, fy, fz, a8, fA int32
	var cm, cn, fB, fC, co, cp, fD, fE, fF, fG, fH, fI, fJ, cq, fK, fL int32
	var fM, cr, fN, a9, fO, F, fP, ap, N, aq, fQ, cs, fR, fS, fT, fU int32
	var ct, ar, fV, cu, cv, y, ba, z, fW, as, bb, bc, fX, fY, fZ, cw int32
	var f0, cx, f1, s, f2, f3, f4, bd, cy, f5, f6, cz, f7, G, o, p int32
	var at, f8, cA, f9, ga, gb, be, gc, bf, gd, au, ge, gf, gg, gh, gi int32
	var av, gj, gk, gl, gm, O, cB, cC, aw, gn, gp, gq, gr, gs, gt, gu int32
	var ax, gv, gw, cD, ay, P, gx, Q, gy, cE, cF, gz, gA, bg, gB, az int32
	var cG, gC, gD, aA, aB, gE, gF, cH, gG, cI, R, cJ, cK, gH, bh, gI int32
	var gJ, bi, gK, gL, gM, cL, cM, gN, bj, bk, bl, bm, gO, gP, gQ, gR int32
	var gS, gT, aC, gU, gV, gW, cN, gX, cO, S, gY, gZ, g0, g1, bn, t int32
	var g2, bo, g3, g4, g5, g6, g7, g8, g9, cP, ha, hb, hc, hd, he, hf int32
	var hg, cQ, hh, cR, cS, T, cT, hi, hj, cU, hk, hl, cV, bp, hm, hn int32
	var ho, hp, hq, hr, cW, hs, ht, hu, hv, hw, cX, hx, bq, hy, aD, hz int32
	var hA, A, hB, cY, hC, hD, hE, aE, hF, aF, hG, aG, hH, hI, hJ, hK int32
	var hL, aH, hM, hN, hO, hP, U, cZ, c0, aI, hQ, hR, hS, hT, hU, hV int32
	var hW, aJ, hX, hY, c1, aK, V, hZ, W, h0, c2, c3, h1, h2, br, h3 int32
	var aL, c4, h4, h5, aM, aN, h6, h7, c5, h8, c6, X, c7, c8, h9, bs int32
	var ia, ib, bt, ic, id, ie, c9, da, ig, bu, bv, bw, bx, ih, ii, ij int32
	var ik, il, im, aO, in, io, ip, db, iq, aP, ir, dc, dd, is, it, de int32
	var by, H, iu, df, dg, dh, bz, bA, iv, aQ, iw, ix, iy, iz, Y, Z int32
	var aa, ab, iA, iB, iC, bB, bC, bD, bE, iD, iE, iF, ac, aR, ad, ae int32
	var iG, iH, di, af, aS, iI, dj, bF, iJ, dk, dl, aT, iK, iL, iM, dm int32
	var dn, do, bG, iN, iO, iP, iQ, iR, iS, iT, bH, iU, iV, iW, aU, bI int32
	var bJ, iX, iY, iZ, i0, i1, i2, i3, bK, i4, dp, i5, i6, bL, i7, dq int32
	var i8, i9, dr, ds, ja, jb, jc, jd, je, jf, bM, jg, jh, ji, jj, jk int32
	var f, g, h, i, j, k, jl, jm, jn, jo, jp, jq, B, jr, js, jt int32
	ag = 0
	dt = m.G1
	if dt == 2 {
		goto u
	}
	bN = l0
	d = l1
	C = l2
	v = l3
	aV = ag
	bO = ag
	q = ag
v:
	dF = m.G1
	if dF == 2 {
		goto w
	}
	e = ag
x:
	dM = m.G1
	if dM == 0 {
		goto y
	}
	I = bN
	n = bO
z:
	dO = m.G1
	if dO|I == 0 {
		goto A
	}
	dR = m.G1
	bS = 0
	if base.B2i32(dR == bS)|base.B2i32(e == bS) != 0 {
		goto B
	}
	bT = aV
C:
	l = bT
D:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	an = C
F:
	eH = m.G1
	if eH == 0 {
		goto G
	}
	ao = I
H:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	c = v
J:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	a6 = ao
	E = an
L:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	a9 = a6
N:
	fO = m.G1
	if fO == 0 {
		goto O
	}
	F = a9
P:
	fP = m.G1
	if fP == 0 {
		goto Q
	}
	N = F
	aq = E
R:
	fQ = m.G1
	if N != 0 {
		goto S
	}
	cs = 1
T:
	if cs != 0 {
		goto U
	}
	ar = aq
V:
	fV = m.G1
	if fV == 0 {
		goto W
	}
	y = N
	ba = ar
	z = q
X:
	fW = m.G1
	if fW == 0 {
		goto Y
	}
	bc = ba
Z:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
ab:
	fZ = m.G1
	if fZ == 0 {
		goto ac
	}
	cw = bc
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	G = y
	o = cw
	p = l
	at = z
af:
	f8 = m.G1
	if G != 0 {
		goto ag
	}
	cA = 1
ah:
	if cA != 0 {
		goto ai
	}
	bf = at
aj:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	cO = bf
al:
	S = cO
am:
	gY = m.G1
	if gY == 0 {
		goto an
	}
ao:
	gZ = m.G1
	if gZ == 0 {
		goto ap
	}
	bn = G
	t = S
aq:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	bq = bn
as:
	hy = m.G1
	if hy != 0 {
		goto at
	}
	aD = base.B2i32(bq == 0)
au:
	hz = m.G1
	if hz == 0 {
		goto av
	}
	A = aD
aw:
	hB = m.G1
	if A != 0 {
		goto ax
	}
	cY = 1
ay:
	if cY != 0 {
		goto az
	}
	aF = p
aA:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
	aP = aF
aC:
	ir = m.G1
	if ir == 0 {
		goto aD
	}
	dc = A
	dd = aP
aE:
	is = m.G1
	if is == 0 {
		goto aF
	}
	de = dd
aG:
	by = dc
	H = de
i:
	iu = m.G1
	if iu == 0 {
		goto aH
	}
	dg = by
aI:
	dh = dg
	bz = H
	bA = t
aJ:
	iv = m.G1
	if iv == 0 {
		goto aK
	}
	aQ = dh
aL:
	iw = m.G1
	if iw == 0 {
		goto aM
	}
aN:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 11) != 0 {
		goto aO
	}
d:
	iz = m.G1
	if iz == 0 {
		goto aP
	}
	Y = aQ
	Z = o
	aa = bz
	ab = bA
e:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
aR:
	iC = m.G1
	if iC == 0 {
		goto aS
	}
	bB = Y
	bC = Z
	bD = aa
	bE = ab
aT:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 13) != 0 {
		goto aU
	}
aV:
	iF = m.G1
	if iF == 0 {
		goto aW
	}
	ac = bB
	aR = bC
	ad = bD
	ae = bE
f:
	iG = m.G1
	if iG == 0 {
		goto aX
	}
	aT = aR
aY:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 14) != 0 {
		goto aZ
	}
a0:
	iM = m.G1
	if iM == 0 {
		goto a1
	}
	dm = ac
	dn = aT
	do = ad
	bG = ae
a2:
	iN = m.G1
	if iN == 0 {
		goto a3
	}
a4:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 15) != 0 {
		goto a5
	}
a6:
	jk = m.G1
	if jk == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 28
	dx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bN = dy
	d = dE
	C = dz
	v = dA
	aV = dB
	bO = dC
	q = dD
	goto v
a:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = k
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 28
	m.StepsLeft = b
	return 0
w:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	e = dL
	goto x
y:
	dN = m.G0
	aW = dN - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	I = base.B2i32(v != 2)
	n = aW
	goto z
A:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[66]))
	if bQ < bP {
		aX = bP
		goto j
	}
	bR = bQ & 16777215
	dP = *(*int32)(unsafe.Add(a, _consts[9]))
	if dP <= bR {
		aX = 0
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[10])))
	aX = dQ
j:
	l = aX
	goto D
B:
	m.StepsLeft = b - 1
	dS = Fn4488(m, v)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = I
		g = C
		h = v
		i = aV
		j = q
		k = 0
		goto a
	}
	bT = dS
	goto C
E:
	aY = 0
	dV = m.G1
	if dV == 2 {
		goto a8
	}
	r = C
	bU = aY
	bV = aY
a9:
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	J = aY
bb:
	ea = m.G1
	if ea == 0 {
		goto bc
	}
	ah = bU
	D = bV
bd:
	ec = m.G1
	if ec == 0 {
		goto be
	}
	K = ah
bf:
	ef = m.G1
	if K != 0 {
		goto bg
	}
	bX = 1
bh:
	if bX != 0 {
		goto bi
	}
	L = K
bj:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(J == 1) != 0 {
		goto bk
	}
	a1 = r
bl:
	en = m.G1
	if en == 0 {
		goto bm
	}
	ai = a1
bn:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(J == 2) != 0 {
		goto bo
	}
	b1 = ai
bp:
	er = m.G1
	if er == 0 {
		goto bq
	}
	b2 = b1
br:
	aj = b2
	b3 = L
bs:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(J == 3) != 0 {
		goto bt
	}
	b4 = aj
bu:
	ew = m.G1
	if ew == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b6 = 1
	eG = m.G1
	if eG == b6 {
		f = I
		g = C
		h = v
		i = l
		j = q
		k = b6
		goto a
	}
	an = b5
	goto F
a8:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	r = d0
	bU = d2
	bV = d1
	goto a9
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = am
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ak
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = D
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	b5 = 0
	goto k
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	J = d9
	goto bb
bc:
	eb = m.G0
	bW = eb - 16
	m.G0 = bW
	ah = base.B2i32(r == 0)
	D = bW
	goto bd
be:
	if ah != 0 {
		goto l
	}
	if r&3 != 0 {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	if ed&31 == 5 {
		aj = r
		b3 = ah
		goto bs
	}
l:
	ee = *(*int32)(unsafe.Add(a, _consts[67]))
	K = ee
	goto bf
bg:
	bX = ef
	goto bh
bi:
	eg = m.G1
	bY = 0
	if base.B2i32(eg == bY)|base.B2i32(J == bY) != 0 {
		goto bw
	}
	a0 = K
bx:
	ej = m.G1
	if ej == 0 {
		goto by
	}
bz:
	L = a0
	goto bj
bw:
	m.StepsLeft = b - 1
	eh = Fn9860(m, 16857283, 7)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		ak = r
		al = K
		am = 0
		goto b
	}
	a0 = eh
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[67])) = a0
	goto bz
bk:
	bZ = 0
	m.StepsLeft = b - 1
	el = Fn10918(m, r, L, bZ, bZ, r)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	em = m.G1
	if em == b0 {
		ak = r
		al = L
		am = b0
		goto b
	}
	a1 = el
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	ai = D + 12
	goto bn
bo:
	m.StepsLeft = b - 1
	ep = Fn9482(m, ai)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		ak = ai
		al = L
		am = 2
		goto b
	}
	b1 = ep
	goto bp
bq:
	es = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b2 = es
	goto br
bt:
	m.StepsLeft = b - 1
	eu = Fn5317(m, aj)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ak = aj
		al = b3
		am = 3
		goto b
	}
	b4 = eu
	goto bu
bv:
	m.G0 = D + 16
	b5 = b4
	goto k
G:
	b7 = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b7))) = an
	eI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = eI
	goto H
I:
	b8 = 0
	eK = m.G1
	if eK == 2 {
		goto bA
	}
	w = ao
	ca = b8
bB:
	eR = m.G1
	if eR == 2 {
		goto bC
	}
	cb = b8
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	a3 = ca
bF:
	e0 = m.G1
	if e0 == 0 {
		goto bG
	}
	a4 = a3
bH:
	e2 = m.G1
	cc = 0
	if base.B2i32(e2 == cc)|base.B2i32(cb == cc) != 0 {
		goto bI
	}
	ce = w
bJ:
	cf = ce
bK:
	e5 = m.G1
	if e5 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		f = ao
		g = an
		h = v
		i = l
		j = q
		k = 2
		goto a
	}
	c = ch
	goto J
bA:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(b9)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	w = eP
	ca = eQ
	goto bB
bM:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = a4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	ch = 0
	goto m
bC:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cb = eX
	goto bD
bE:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	a3 = base.B2i32(eZ&18432 == 2048)
	goto bF
bG:
	if a3 != 0 {
		cf = w
		goto bK
	}
	m.StepsLeft = b - 1
	e1 = Fn7494(m, w)
	a = m.M
	b = m.StepsLeft
	a4 = e1
	goto bH
bI:
	cd = 1
	m.StepsLeft = b - 1
	e3 = Fn9395(m, a4, w, cd)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == cd {
		goto bM
	}
	ce = e3
	goto bJ
bL:
	ch = cf
	goto m
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a5
	a6 = a5
	E = a5
	goto L
M:
	ci = 0
	fi = m.G1
	if fi == 2 {
		goto bN
	}
	x = E
	ck = ci
bO:
	fp = m.G1
	if fp == 2 {
		goto bP
	}
	cl = ci
bQ:
	fw = m.G1
	if fw == 0 {
		goto bR
	}
	a7 = ck
bS:
	fy = m.G1
	if fy == 0 {
		goto bT
	}
	a8 = a7
bU:
	fA = m.G1
	cm = 0
	if base.B2i32(fA == cm)|base.B2i32(cl == cm) != 0 {
		goto bV
	}
	co = x
bW:
	cp = co
bX:
	fD = m.G1
	if fD == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fN = m.G1
	if fN == 1 {
		f = a6
		g = E
		h = c
		i = l
		j = q
		k = 3
		goto a
	}
	a9 = cr
	goto N
bN:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cj)))
	fo = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	x = fn
	ck = fo
	goto bO
bZ:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = x
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a8
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 8
	cr = 0
	goto n
bP:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cl = fv
	goto bQ
bR:
	fx = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = base.B2i32(fx&18432 == 2048)
	goto bS
bT:
	if a7 != 0 {
		cp = x
		goto bX
	}
	m.StepsLeft = b - 1
	fz = Fn7494(m, x)
	a = m.M
	b = m.StepsLeft
	a8 = fz
	goto bU
bV:
	cn = 1
	m.StepsLeft = b - 1
	fB = Fn9395(m, a8, x, cn)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == cn {
		goto bZ
	}
	co = fB
	goto bW
bY:
	cr = cp
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a9
	F = base.B2i32(d == 0)
	goto P
Q:
	if F != 0 {
		Y = F
		Z = E
		aa = l
		ab = q
		goto e
	}
	if d&3 != 0 {
		Y = F
		Z = E
		aa = l
		ab = q
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&2048 != 0 {
		Y = F
		Z = ap
		aa = l
		ab = q
		goto e
	}
	N = base.B2i32(ap&16415 != 16389)
	aq = ap
	goto R
S:
	cs = fQ
	goto T
U:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 4) != 0 {
		goto b0
	}
b1:
	fT = m.G1
	if fT != 0 {
		goto b2
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = fU
b3:
	ar = ct
	goto V
b0:
	m.StepsLeft = b - 1
	Fn9432(m, d)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		f = N
		g = aq
		h = c
		i = l
		j = q
		k = 4
		goto a
	}
	goto b1
b2:
	ct = aq
	goto b3
W:
	if ar&31 != 12 {
		bB = N
		bC = ar
		bD = l
		bE = q
		goto aT
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cv = cu & -2
	y = cv
	ba = cv
	z = cu
	goto X
Y:
	as = ba
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 19359152 {
		cw = as
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if bb != 0 {
		as = bb
		goto b4
	}
	bc = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4999(m, y, 19359152)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		f = y
		g = bc
		h = c
		i = l
		j = z
		k = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cx = d + 20
	if z&1 == 0 {
		goto b5
	}
	s = cx
b6:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if f2 != 0 {
		ac = y
		aR = s
		ad = l
		ae = z
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if f3&-3 != 0 {
		ac = y
		aR = s
		ad = l
		ae = z
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if f4 != 0 {
		ac = y
		aR = s
		ad = l
		ae = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = l
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = bd + 16
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	if f5&32 != 0 {
		goto b7
	}
	cz = cy
b8:
	f7 = *(*int32)(unsafe.Add(a, _consts[68]))
	G = base.B2i32(f7 == 0)
	o = s
	p = cz
	at = bd
	goto af
b5:
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	s = f1
	goto b6
b7:
	f6 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = f6
	goto b8
ag:
	cA = f8
	goto ah
ai:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 6) != 0 {
		goto b9
	}
	be = at
ca:
	gc = m.G1
	if gc == 0 {
		S = be
		goto am
	}
	bf = be
	goto aj
b9:
	m.StepsLeft = b - 1
	ga = Fn10065(m, 2579, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = G
		g = o
		h = c
		i = p
		j = at
		k = 6
		goto a
	}
	be = ga
	goto ca
ak:
	au = 0
	ge = m.G1
	if ge == 2 {
		goto cb
	}
	O = p
	cB = au
	cC = au
	aw = au
cc:
	gn = m.G1
	if gn == 2 {
		goto cd
	}
	ax = au
ce:
	gv = m.G1
	if gv == 0 {
		goto cf
	}
	ay = cB
	P = cC
cg:
	gx = m.G1
	if gx == 0 {
		goto ch
	}
	Q = ay
ci:
	gy = m.G1
	cE = 0
	if base.B2i32(gy == cE)|base.B2i32(ax == cE) != 0 {
		goto cj
	}
	bg = O
ck:
	gB = m.G1
	if gB == 0 {
		R = bg
		cJ = Q
		cK = aw
		goto cl
	}
	az = bg
	cG = Q
cm:
	gC = m.G1
	if gC == 0 {
		goto cn
	}
	aA = cG
	aB = aw
co:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(ax == 1) != 0 {
		goto cp
	}
	cI = az
cq:
	R = cI
	cJ = aA
	cK = aB
cl:
	gH = m.G1
	if gH != 0 {
		goto cr
	}
	bh = base.B2i32(R != -1)
cs:
	gI = m.G1
	if gI == 0 {
		goto ct
	}
	bi = bh
cu:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(ax == 2) != 0 {
		goto cv
	}
	cL = R
cw:
	cM = cL
cx:
	gN = m.G1
	if gN == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gX = m.G1
	if gX == 1 {
		f = G
		g = o
		h = c
		i = p
		j = bf
		k = 7
		goto a
	}
	cO = cN
	goto al
cb:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(av)))
	gk = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	O = gj
	cB = gm
	cC = gk
	aw = gl
	goto cc
g:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = bm
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bj
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bl
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 16
	cN = 0
	goto o
cd:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	ax = gu
	goto ce
cf:
	gw = m.G0
	cD = gw - 16
	m.G0 = cD
	ay = 0
	P = cD
	goto cg
ch:
	if ay != 0 {
		az = O
		cG = ay
		goto cm
	}
	Q = P + 12
	goto ci
cj:
	cF = 1
	m.StepsLeft = b - 1
	gz = Fn12404(m, O, Q, 20306324, 20306328, cF)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cF {
		bj = O
		bk = Q
		bl = aw
		bm = 0
		goto g
	}
	bg = gz
	goto ck
cn:
	gD = *(*int32)(unsafe.Add(a, _consts[69]))
	aA = P + 12
	aB = gD
	goto co
cp:
	m.StepsLeft = b - 1
	gF = Fn12431(m, az, aA, 20306324, aB)
	a = m.M
	b = m.StepsLeft
	cH = 1
	gG = m.G1
	if gG == cH {
		bj = az
		bk = aA
		bl = aB
		bm = cH
		goto g
	}
	cI = gF
	goto cq
cr:
	bh = cJ
	goto cs
ct:
	if bh != 0 {
		gJ = *(*int32)(unsafe.Add(a, _consts[70]))
		bi = gJ
		goto cu
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 44
	cM = 0
	goto cx
cv:
	m.StepsLeft = b - 1
	gL = Fn12389(m, R, bi)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		bj = R
		bk = bi
		bl = cK
		bm = 2
		goto g
	}
	cL = gL
	goto cw
cy:
	m.G0 = P + 16
	cN = cM
	goto o
an:
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	goto ao
ap:
	if S != 0 {
		dh = G
		bz = p
		bA = S
		goto aJ
	}
	g0 = 20306292
	g1 = *(*int32)(unsafe.Add(a, _consts[71]))
	bn = g0
	t = g1
	goto aq
ar:
	bo = 0
	g3 = m.G1
	if g3 == 2 {
		goto cz
	}
	cP = bo
cA:
	ha = m.G1
	if ha == 2 {
		goto cB
	}
	cQ = bo
cC:
	hh = m.G1
	if hh == 0 {
		goto cD
	}
	cS = t
	T = cP
	cT = bo
cE:
	hi = m.G1
	if hi == 0 {
		goto cF
	}
cG:
	hj = m.G1
	cU = 0
	if base.B2i32(hj == cU)|base.B2i32(cQ == cU) != 0 {
		goto cH
	}
cI:
	hl = m.G1
	if hl != 0 {
		goto cJ
	}
	cV = 1
cK:
	bp = cV
p:
	hm = m.G1
	if hm == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hx = m.G1
	if hx == 1 {
		f = bn
		g = o
		h = c
		i = p
		j = t
		k = 8
		goto a
	}
	bq = cX
	goto as
cz:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cP = g9
	goto cA
cM:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cW = 4
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + cW
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = T
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + cW
	cX = 0
	goto q
cB:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cQ = hg
	goto cC
cD:
	cR = t - 33
	cS = cR
	T = 0
	cT = base.B2i32(15 < uint32(cR))
	goto cE
cF:
	if cT != 0 {
		bp = T
		goto p
	}
	if int32(1)<<(uint(cS)%32)&33025 == 0 {
		bp = T
		goto p
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5677(m)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto cM
	}
	goto cI
cJ:
	cV = T
	goto cK
cL:
	cX = bp
	goto q
at:
	aD = bq
	goto au
av:
	if aD != 0 {
		dc = aD
		dd = p
		goto aE
	}
	hA = *(*int32)(unsafe.Add(a, _consts[68]))
	A = base.B2i32(hA == 0)
	goto aw
ax:
	cY = hB
	goto ay
az:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 9) != 0 {
		goto cN
	}
	aE = p
cO:
	hF = m.G1
	if hF == 0 {
		goto cP
	}
	aF = aE
	goto aA
cN:
	m.StepsLeft = b - 1
	hD = Fn10065(m, 2579, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		f = A
		g = o
		h = c
		i = p
		j = t
		k = 9
		goto a
	}
	aE = hD
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	by = A
	H = aE
	goto i
aB:
	aG = 0
	hH = m.G1
	if hH == 2 {
		goto cQ
	}
	U = aF
	cZ = aG
	c0 = aG
	aI = aG
cR:
	hQ = m.G1
	if hQ == 2 {
		goto cS
	}
	aJ = aG
cT:
	hX = m.G1
	if hX == 0 {
		goto cU
	}
	aK = cZ
	V = c0
cV:
	hZ = m.G1
	if hZ == 0 {
		goto cW
	}
	W = aK
cX:
	h0 = m.G1
	c2 = 0
	if base.B2i32(h0 == c2)|base.B2i32(aJ == c2) != 0 {
		goto cY
	}
	br = U
cZ:
	h3 = m.G1
	if h3 == 0 {
		X = br
		c7 = W
		c8 = aI
		goto c0
	}
	aL = br
	c4 = W
c1:
	h4 = m.G1
	if h4 == 0 {
		goto c2
	}
	aM = c4
	aN = aI
c3:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aJ == 1) != 0 {
		goto c4
	}
	c6 = aL
c5:
	X = c6
	c7 = aM
	c8 = aN
c0:
	h9 = m.G1
	if h9 != 0 {
		goto c6
	}
	bs = base.B2i32(X != -1)
c7:
	ia = m.G1
	if ia == 0 {
		goto c8
	}
	bt = bs
c9:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(aJ == 2) != 0 {
		goto da
	}
	c9 = X
db:
	da = c9
dc:
	ig = m.G1
	if ig == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iq = m.G1
	if iq == 1 {
		f = A
		g = o
		h = c
		i = aF
		j = t
		k = 10
		goto a
	}
	aP = db
	goto aC
cQ:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 16
	hL = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aH)))
	hN = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	U = hM
	cZ = hP
	c0 = hN
	aI = hO
	goto cR
h:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = bx
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bw
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 16
	db = 0
	goto r
cS:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	aJ = hW
	goto cT
cU:
	hY = m.G0
	c1 = hY - 16
	m.G0 = c1
	aK = 0
	V = c1
	goto cV
cW:
	if aK != 0 {
		aL = U
		c4 = aK
		goto c1
	}
	W = V + 12
	goto cX
cY:
	c3 = 1
	m.StepsLeft = b - 1
	h1 = Fn12404(m, U, W, 20306324, 20306328, c3)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == c3 {
		bu = U
		bv = W
		bw = aI
		bx = 0
		goto h
	}
	br = h1
	goto cZ
c2:
	h5 = *(*int32)(unsafe.Add(a, _consts[69]))
	aM = V + 12
	aN = h5
	goto c3
c4:
	m.StepsLeft = b - 1
	h7 = Fn12431(m, aL, aM, 20306324, aN)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	h8 = m.G1
	if h8 == c5 {
		bu = aL
		bv = aM
		bw = aN
		bx = c5
		goto h
	}
	c6 = h7
	goto c5
c6:
	bs = c7
	goto c7
c8:
	if bs != 0 {
		ib = *(*int32)(unsafe.Add(a, _consts[70]))
		bt = ib
		goto c9
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 44
	da = 0
	goto dc
da:
	m.StepsLeft = b - 1
	id = Fn12389(m, X, bt)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		bu = X
		bv = bt
		bw = c8
		bx = 2
		goto h
	}
	c9 = id
	goto db
dd:
	m.G0 = V + 16
	db = da
	goto r
aD:
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	by = A
	H = aP
	goto i
aF:
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	de = it
	goto aG
aH:
	df = base.B2i32(H == 0)
	if H == 0 {
		dm = df
		dn = o
		do = H
		bG = t
		goto a2
	}
	dg = df
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = c
	aQ = base.B2i32(c == 0)
	goto aL
aM:
	if aQ != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5526(m, d, c)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = aQ
		g = o
		h = c
		i = bz
		j = bA
		k = 11
		goto a
	}
	goto d
aP:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
aQ:
	m.StepsLeft = b - 1
	Fn5100(m, d)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		f = Y
		g = Z
		h = c
		i = aa
		j = ab
		k = 12
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn5000(m, d, 16825798)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		f = bB
		g = bC
		h = c
		i = bD
		j = bE
		k = 13
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	iH = *(*int32)(unsafe.Add(a, _consts[72]))
	if d == 0 {
		goto s
	}
	if d&3 != 0 {
		goto s
	}
	af = d + 4
c:
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if aS == 0 {
		goto de
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if iI&8220 != 0 {
		goto df
	}
	dk = aS
dg:
	dl = dk
dh:
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	aT = iH
	goto aY
s:
	switch d {
	case 0:
		af = 20116356
		goto c
	default:
	case 2:
		goto di
	case 6:
		goto dj
	}
	if d&1 != 0 {
		goto dk
	}
	di = 20117852
dl:
	af = di
	goto c
dj:
	af = 20116352
	goto c
di:
	af = 20116348
	goto c
dk:
	di = 20116284
	goto dl
de:
	dl = 0
	goto dh
df:
	dj = aS
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(dj+20)))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if iJ&8220 != 0 {
		dj = bF
		goto dm
	}
	dk = bF
	goto dg
aZ:
	m.StepsLeft = b - 1
	Fn4959(m, aT, 16996877, n)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = ac
		g = aT
		h = c
		i = ad
		j = ae
		k = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	goto a4
a5:
	iP = m.G1
	if iP == 2 {
		goto dn
	}
	aU = 16865795
	bI = bG
	bJ = c
do:
	iX = m.G1
	if iX == 2 {
		goto dp
	}
	bK = 0
dq:
	i4 = m.G1
	dp = 0
	if base.B2i32(i4 == dp)|base.B2i32(bK == dp) != 0 {
		goto dr
	}
	bL = aU
ds:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(bK == 1) != 0 {
		goto dt
	}
du:
	i9 = m.G1
	if i9 == 0 {
		goto dv
	}
dw:
	jj = m.G1
	if jj == 1 {
		f = dm
		g = dn
		h = c
		i = do
		j = bG
		k = 15
		goto a
	}
	goto a6
dn:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 12
	iT = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(bH)))
	iV = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aU = iU
	bI = iV
	bJ = iW
	goto do
t:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = ds
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dr
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bJ
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	goto dw
dp:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	bK = i3
	goto dq
dr:
	m.StepsLeft = b - 1
	i5 = Fn5093(m, aU, bI, bJ)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		dr = aU
		ds = 0
		goto t
	}
	bL = i5
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn5130(m, bL)
	a = m.M
	b = m.StepsLeft
	dq = 1
	i8 = m.G1
	if i8 == dq {
		dr = bL
		ds = dq
		goto t
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, df, dg, dh, di, dj, g, dk, dl, dm, dn, do, dp, dq, c, i int32
	var aH, X, bw, aI, bx, dr, ds, dt, du, dv, dw, dx, r, dy, dz, by int32
	var bz, dA, Y, d, dB, bA, dC, aJ, Z, dD, bB, aa, bC, bD, bE, dE int32
	var bF, aK, ab, aL, v, s, j, bG, dF, bH, aM, dG, aN, dH, bI, aO int32
	var bJ, dI, ac, dJ, aP, dK, dL, bK, dM, ad, ae, aQ, dN, bL, bM, dO int32
	var dP, dQ, dR, dS, af, dT, dU, dV, dW, aR, ag, ah, bN, dX, dY, dZ int32
	var d0, d1, d2, d3, ai, d4, d5, k, d6, w, aj, d7, bO, d8, bP, d9 int32
	var ea, bQ, eb, aS, ec, ed, x, ee, aT, ef, eg, bR, eh, ei, aU, ej int32
	var ek, el, em, aV, aW, aX, en, eo, ep, eq, er, es, ak, et, eu, ev int32
	var ew, ex, y, al, ey, am, l, z, bS, bT, n, ez, bU, A, aY, eA int32
	var bV, eB, B, eC, bW, aZ, eD, a0, eE, bX, a1, bY, eF, an, eG, a2 int32
	var eH, eI, bZ, eJ, b0, ao, ap, eK, b1, eL, eM, eN, eO, eP, aq, eQ int32
	var eR, eS, eT, a3, ar, as, b2, eU, eV, eW, eX, eY, eZ, e0, at, e1 int32
	var e2, o, e3, C, au, e4, b3, e5, b4, e6, e7, b5, e8, a4, e9, fa int32
	var D, fb, a5, fc, fd, b6, fe, ff, a6, fg, fh, fi, fj, a7, a8, a9 int32
	var fk, fl, fm, fn, fo, fp, av, fq, fr, fs, b7, ft, fu, ba, b8, fv int32
	var b9, ca, cb, cc, E, bb, bc, cd, aw, fw, ce, bd, fx, cf, ax, cg int32
	var ch, ay, az, F, aA, aB, fy, t, be, bf, bg, ci, fz, cj, u, bh int32
	var bi, fA, aC, bj, bk, bl, fB, bm, fC, fD, fE, fF, fG, ck, fH, fI int32
	var cl, cm, fJ, fK, fL, fM, fN, fO, fP, bn, fQ, fR, bo, aD, f, fS int32
	var cn, fT, fU, bp, fV, bq, fW, br, fX, co, fY, fZ, cp, cq, f0, f1 int32
	var f2, f3, f4, f5, cr, f6, f7, f8, f9, ga, gb, cs, e, ct, cu, cv int32
	var cw, gc, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, gd, cJ int32
	var ge, cK, cL, cM, gf, cN, gg, cO, cP, cQ, G, H, I, J, K, gh int32
	var gi, gj, cR, cS, cT, cU, cV, gk, cW, gl, gm, gn, gp, gq, cX, gr int32
	var gs, bs, aE, gt, gu, gv, gw, gx, gy, gz, cY, gA, gB, cZ, gC, c0 int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, c1, gL, gM, gN, gO, gP, L, N int32
	var O, P, Q, R, gQ, gR, gS, gT, gU, gV, h, gW, gX, gY int32
	var gZ, S, c2, p, bt, c3, T, bu, aF, bv, g0, c4, g1, c5, g2, c6 int64
	var c7, c8, c9, da, U, g3, aG, db, dc, dd, V, de, W int64
	var g4, g5, g6 float64
	_, _ = ek, fh
	q = 0
	df = m.G1
	if df == 2 {
		goto l
	}
	c = l0
	i = l1
	aH = l2
	X = q
	bw = q
	aI = q
	bx = q
	S = 0
m:
	dr = m.G1
	if dr == 2 {
		goto n
	}
	r = q
o:
	dy = m.G1
	if dy == 0 {
		goto p
	}
	Y = bw
	d = bx
q:
	dB = m.G1
	if dB == 0 {
		goto r
	}
	aJ = Y
	Z = aI
s:
	dD = m.G1
	if dD == 0 {
		goto t
	}
	v = X
	s = aJ
	j = Z
	p = S
	bG = q
u:
	dF = m.G1
	if dF == 0 {
		goto v
	}
	ae = c
	aQ = i
w:
	dN = m.G1
	bL = 0
	if base.B2i32(dN == bL)|base.B2i32(r == bL) != 0 {
		goto x
	}
y:
	ex = m.G1
	if ex == 0 {
		goto z
	}
	y = ae
	al = aQ
A:
	ey = m.G1
	if ey == 0 {
		goto B
	}
	l = y
	z = al
	bS = v
	bT = s
	n = j
	bt = p
C:
	ez = m.G1
	if ez == 0 {
		goto D
	}
	A = bS
	aY = bT
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	B = aY
	T = bt
G:
	eC = m.G1
	if eC == 0 {
		goto H
	}
	ao = l
	ap = z
I:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(r == 1) != 0 {
		goto J
	}
K:
	fu = m.G1
	if fu == 0 {
		goto L
	}
	ba = ao
	b8 = ap
M:
	fv = m.G1
	if fv == 0 {
		goto N
	}
	cb = A
	cc = B
O:
	E = ba
	bb = b8
	bc = cb
	cd = cc
	aw = n
	bu = T
P:
	fw = m.G1
	if fw == 0 {
		goto Q
	}
	cg = cd
	ch = aw
R:
	ay = E
	az = bb
	F = bc
	aA = cg
	aB = ch
	aF = bu
f:
	fy = m.G1
	if fy|F == 0 {
		cR = ay
		cS = az
		cT = F
		cU = aA
		cV = aB
		de = aF
		goto S
	}
	t = ay
	be = az
	bf = F
	bg = aA
	ci = aB
	bv = aF
T:
	fz = m.G1
	if fz == 0 {
		goto U
	}
	aC = be
	bj = bf
	bk = bg
	bl = ci
V:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(r == 2) != 0 {
		goto W
	}
	U = bv
X:
	ga = m.G1
	if ga == 0 {
		goto Y
	}
	cs = bk
	dc = U
Z:
	e = t
	ct = aC
	cu = bj
	cv = cs
	cw = bl
	dd = dc
aa:
	gc = m.G1
	if gc == 0 {
		goto ab
	}
	G = e
	H = ct
	I = cu
	J = cv
	K = cw
	V = dd
b:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(r == 3) != 0 {
		goto ac
	}
ad:
	gj = m.G1
	if gj == 0 {
		goto ae
	}
	cR = G
	cS = H
	cT = I
	cU = J
	cV = K
	de = V
S:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(r == 4) != 0 {
		goto af
	}
ag:
	gP = m.G1
	if gP == 0 {
		goto ah
	}
	m.StepsLeft = b
	return
l:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 36
	dj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	do = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gZ = *(*int64)(unsafe.Add(a, uint32(g)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = dk
	i = dq
	aH = dl
	X = dm
	bw = dn
	aI = do
	bx = dp
	S = gZ
	goto m
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = R
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = W
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 36
	m.StepsLeft = b
	return
n:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	r = dx
	goto o
p:
	dz = m.G0
	by = dz - 32
	m.G0 = by
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c+768))) = bz
	*(*int32)(unsafe.Add(a, uint32(c+564))) = i
	dA = *(*int32)(unsafe.Add(a, uint32(c+560)))
	Y = base.B2i32(dA == bz)
	d = by
	goto q
r:
	if Y != 0 {
		e = c
		ct = i
		cu = X
		cv = Y
		cw = aI
		dd = S
		goto aa
	}
	bA = c + 588
	dC = *(*int32)(unsafe.Add(a, uint32(bA)))
	aJ = bA
	Z = dC
	goto s
t:
	if Z != 0 {
		l = c
		z = i
		bS = X
		bT = aJ
		n = Z
		bt = S
		goto C
	}
	bB = c + 584
	aa = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c+576))) = bC
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	bD = c + 568
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c+580))) = 100
	m.StepsLeft = b - 1
	bF = Fn12590(m, 10400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF
	aK = bF
	ab = 100
aj:
	if uint32(aa) < uint32(ab) {
		ay = c
		az = i
		F = aK
		aA = aa
		aB = ab
		aF = S
		goto f
	}
	aL = ab + 1000
	*(*int32)(unsafe.Add(a, uint32(c+580))) = aL
	c2 = base.I64_extend_i32_u(aL) * 104
	v = aK
	s = aa
	j = aL
	p = c2
	bG = base.B2i32(int64(uint64(c2)>>32) == 0)
	goto u
ai:
	dE = *(*int32)(unsafe.Add(a, uint32(c+580)))
	aK = bE
	ab = dE
	goto aj
v:
	if bG != 0 {
		y = c
		al = i
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, _consts[58]))
	aM = 0
	dG = m.G0
	aN = dG - 16
	m.G0 = aN
	dH = *(*int32)(unsafe.Add(a, _consts[49]))
	if dH != 0 {
		goto ak
	}
	ad = aM
al:
	m.G0 = aN + 16
	if ad != 0 {
		G = bH
		H = ad
		I = v
		J = s
		K = j
		V = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	ae = bH
	aQ = ad
	goto w
ak:
	bI = *(*int32)(unsafe.Add(a, _consts[50]))
	if bI == 0 {
		goto am
	}
	ac = bI
an:
	if ac != 0 {
		goto ao
	}
ap:
	aP = ac
g:
	m.StepsLeft = b - 1
	dK = Fn5502(m, aP)
	a = m.M
	b = m.StepsLeft
	bK = dK
aq:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bK+16))))
	ad = int32(uint32(dM)>>6) & 1
	goto al
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	bK = dL
	goto aq
am:
	m.StepsLeft = b - 1
	aO = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	if aO == 0 {
		aP = aM
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if bJ == 0 {
		aP = aM
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	ac = dI
	goto an
ao:
	dJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if dJ == 0 {
		goto ar
	}
	goto ap
x:
	bM = 0
	dO = m.G1
	if dO == 2 {
		goto as
	}
	aR = ae
	ag = 16784172
	ah = d
	bN = bM
at:
	dX = m.G1
	if dX == 2 {
		goto au
	}
	ai = bM
av:
	d4 = m.G1
	if d4 == 0 {
		goto aw
	}
	w = aR
	aj = bN
ax:
	d7 = m.G1
	if w != 0 {
		goto ay
	}
	bO = 1
az:
	if bO != 0 {
		goto aA
	}
	aS = w
aB:
	ec = m.G1
	if ec == 0 {
		goto aC
	}
	x = ah
aD:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(ai == 1) != 0 {
		goto aE
	}
	bR = aS
aF:
	eh = m.G1
	if eh == 0 {
		goto aG
	}
	aU = bR
aH:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(ai == 2) != 0 {
		goto aI
	}
aJ:
	em = m.G1
	if em == 0 {
		goto aK
	}
aL:
	ew = m.G1
	if ew == 1 {
		L = ae
		N = aQ
		O = v
		P = s
		Q = j
		W = p
		R = 0
		goto a
	}
	goto y
as:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	dU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aR = dT
	ag = dW
	ah = dU
	bN = dV
	goto at
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aX
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aj
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	goto aL
au:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ai = d3
	goto av
aw:
	d5 = m.G0
	k = d5 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.StepsLeft = b - 1
	d6 = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(d6 == 0)
	aj = k
	goto ax
ay:
	bO = d7
	goto az
aA:
	d8 = m.G1
	bP = 0
	if base.B2i32(d8 == bP)|base.B2i32(ai == bP) != 0 {
		goto aM
	}
	bQ = w
aN:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
	aS = bQ
	goto aB
aM:
	m.StepsLeft = b - 1
	d9 = Fn10079(m, 2727, aj)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aV = w
		aW = ah
		aX = 0
		goto c
	}
	bQ = d9
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ed = *(*int32)(unsafe.Add(a, _consts[60]))
	x = ed
	goto aD
aE:
	aT = 1
	m.StepsLeft = b - 1
	ef = Fn12537(m, 16988893, 8, aT, x)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == aT {
		aV = aS
		aW = x
		aX = aT
		goto c
	}
	bR = ef
	goto aF
aG:
	ei = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aU = ei
	goto aH
aI:
	m.StepsLeft = b - 1
	ek = Fn12297(m, x, ag, aU)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aV = aU
		aW = x
		aX = 2
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	am = Fn12595(m, v, base.I32_wrap_i64(p))
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		G = y
		H = al
		I = am
		J = s
		K = j
		V = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y+568))) = am
	t = y
	be = al
	bf = am
	bg = s
	ci = j
	bv = p
	goto T
D:
	bU = *(*int32)(unsafe.Add(a, uint32(l+568)))
	A = bU
	aY = base.B2i32(bU == 0)
	goto E
F:
	if aY != 0 {
		*(*int32)(unsafe.Add(a, uint32(l+580))) = n
		c3 = base.I64_extend_i32_u(n) * 104
		B = base.B2i32(int64(uint64(c3)>>32) == 0)
		T = c3
		goto G
	}
	bV = l + 580
	eB = *(*int32)(unsafe.Add(a, uint32(bV)))
	E = l
	bb = z
	bc = A
	cd = bV
	aw = eB
	bu = bt
	goto P
H:
	if B != 0 {
		ba = l
		b8 = z
		goto M
	}
	bW = *(*int32)(unsafe.Add(a, _consts[58]))
	aZ = 0
	eD = m.G0
	a0 = eD - 16
	m.G0 = a0
	eE = *(*int32)(unsafe.Add(a, _consts[49]))
	if eE != 0 {
		goto aP
	}
	b0 = aZ
aQ:
	m.G0 = a0 + 16
	if b0 != 0 {
		G = bW
		H = z
		I = A
		J = B
		K = n
		V = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 104
	ao = bW
	ap = d + 16
	goto I
aP:
	bX = *(*int32)(unsafe.Add(a, _consts[50]))
	if bX == 0 {
		goto aR
	}
	an = bX
aS:
	if an != 0 {
		goto aT
	}
aU:
	a2 = an
h:
	m.StepsLeft = b - 1
	eH = Fn5502(m, a2)
	a = m.M
	b = m.StepsLeft
	bZ = eH
aV:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+16))))
	b0 = int32(uint32(eJ)>>6) & 1
	goto aQ
aW:
	eI = *(*int32)(unsafe.Add(a, uint32(an+328)))
	bZ = eI
	goto aV
aR:
	m.StepsLeft = b - 1
	a1 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	if a1 == 0 {
		a2 = aZ
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if bY == 0 {
		a2 = aZ
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	an = eF
	goto aS
aT:
	eG = *(*int32)(unsafe.Add(a, _consts[51]))
	if eG == 0 {
		goto aW
	}
	goto aU
J:
	b1 = 0
	eL = m.G1
	if eL == 2 {
		goto aX
	}
	a3 = ao
	ar = 16784172
	as = ap
	b2 = b1
aY:
	eU = m.G1
	if eU == 2 {
		goto aZ
	}
	at = b1
a0:
	e1 = m.G1
	if e1 == 0 {
		goto a1
	}
	C = a3
	au = b2
a2:
	e4 = m.G1
	if C != 0 {
		goto a3
	}
	b3 = 1
a4:
	if b3 != 0 {
		goto a5
	}
	a4 = C
a6:
	e9 = m.G1
	if e9 == 0 {
		goto a7
	}
	D = as
a8:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(at == 1) != 0 {
		goto a9
	}
	b6 = a4
ba:
	fe = m.G1
	if fe == 0 {
		goto bb
	}
	a6 = b6
bc:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(at == 2) != 0 {
		goto bd
	}
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
bg:
	b7 = 1
	ft = m.G1
	if ft == b7 {
		L = ao
		N = ap
		O = A
		P = B
		Q = n
		W = T
		R = b7
		goto a
	}
	goto K
aX:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	eR = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a3 = eQ
	ar = eT
	as = eR
	b2 = eS
	goto aY
d:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = a9
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = au
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	goto bg
aZ:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	at = e0
	goto a0
a1:
	e2 = m.G0
	o = e2 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	m.StepsLeft = b - 1
	e3 = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(e3 == 0)
	au = o
	goto a2
a3:
	b3 = e4
	goto a4
a5:
	e5 = m.G1
	b4 = 0
	if base.B2i32(e5 == b4)|base.B2i32(at == b4) != 0 {
		goto bh
	}
	b5 = C
bi:
	e8 = m.G1
	if e8 == 0 {
		goto bj
	}
	a4 = b5
	goto a6
bh:
	m.StepsLeft = b - 1
	e6 = Fn10079(m, 2727, au)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		a7 = C
		a8 = as
		a9 = 0
		goto d
	}
	b5 = e6
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fa = *(*int32)(unsafe.Add(a, _consts[60]))
	D = fa
	goto a8
a9:
	a5 = 1
	m.StepsLeft = b - 1
	fc = Fn12537(m, 16988893, 8, a5, D)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == a5 {
		a7 = a4
		a8 = D
		a9 = a5
		goto d
	}
	b6 = fc
	goto ba
bb:
	ff = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a6 = ff
	goto bc
bd:
	m.StepsLeft = b - 1
	fh = Fn12297(m, D, ar, a6)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		a7 = a6
		a8 = D
		a9 = 2
		goto d
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b9 = ba + 568
	m.StepsLeft = b - 1
	ca = Fn12590(m, base.I32_wrap_i64(T))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = ca
	cc = b9
	goto O
Q:
	ce = E + 576
	bd = *(*int32)(unsafe.Add(a, uint32(ce)))
	fx = base.I32_rem_u_s(bd+1, aw)
	*(*int32)(unsafe.Add(a, uint32(ce))) = fx
	cf = E + 584
	ax = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(aw) <= uint32(ax) {
		ay = E
		az = bb
		F = bc
		aA = bd
		aB = ax
		aF = bu
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ax + 1
	cg = bd
	ch = ax
	goto R
U:
	cj = 104
	u = bf + bg*cj
	*(*int32)(unsafe.Add(a, uint32(t+572))) = u
	base.MemoryFill(m, u, int32(0), cj)
	bh = t + 592
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(u+4))) = bi
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi + 1
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*int32)(unsafe.Add(a, uint32(u))) = fA<<12 | be
	aC = u + 32
	bj = u
	bk = bi
	bl = bh
	goto V
W:
	bm = 0
	fC = m.G1
	if fC == 2 {
		goto bk
	}
	cl = bm
	cm = bm
bl:
	fJ = m.G1
	if fJ == 2 {
		goto bm
	}
	bn = bm
bn:
	fQ = m.G1
	if fQ == 0 {
		goto bo
	}
	aD = cl
	f = cm
bp:
	fS = m.G1
	cn = 0
	if base.B2i32(fS == cn)|base.B2i32(bn == cn) != 0 {
		goto bq
	}
	bp = aD
br:
	fV = m.G1
	if fV != 0 {
		goto bs
	}
	bq = base.B2i32(bp == 0)
bt:
	fW = m.G1
	if fW == 0 {
		goto bu
	}
	br = bq
bv:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(bn == 1) != 0 {
		goto bw
	}
i:
	fZ = m.G1
	if fZ == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f9 = m.G1
	if f9 == 1 {
		L = t
		N = aC
		O = bj
		P = bk
		Q = bl
		W = bv
		R = 2
		goto a
	}
	U = da
	goto X
bk:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(ck)))
	fI = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = fI
	cm = fH
	goto bl
k:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cq
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = f
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	da = 0
	goto j
bm:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bn = fP
	goto bn
bo:
	fR = m.G0
	bo = fR - 32
	m.G0 = bo
	aD = bo + 16
	f = bo
	goto bp
bq:
	m.StepsLeft = b - 1
	fT = Fn12331(m, 20056096, aD)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cp = aD
		cq = 0
		goto k
	}
	bp = fT
	goto br
bs:
	bq = bp
	goto bt
bu:
	if bq != 0 {
		goto i
	}
	br = f + 16
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn10219(m, br)
	a = m.M
	b = m.StepsLeft
	co = 1
	fY = m.G1
	if fY == co {
		cp = br
		cq = co
		goto k
	}
	goto i
bx:
	g0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	c4 = 0
	m.StepsLeft = b - 1
	Fn12614(m, f, g0, c4, 1000000000, c4)
	a = m.M
	b = m.StepsLeft
	g1 = int64(*(*int32)(unsafe.Add(a, uint32(f)+24)))
	c5 = *(*int64)(unsafe.Add(a, uint32(f)))
	g2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + 32
	c6 = g1 + c5
	c7 = -1
	if uint64(c6) < uint64(c5) {
		goto by
	}
	c8 = c6
bz:
	if g2 != 0 {
		goto bA
	}
	c9 = c8
bB:
	da = c9
	goto j
by:
	c8 = c7
	goto bz
bA:
	c9 = c7
	goto bB
Y:
	g3 = *(*int64)(unsafe.Add(a, uint32(t+608)))
	aG = U - g3
	gb = base.B2i32(uint64(U) < uint64(aG))
	if uint64(U) < uint64(aG) {
		goto bC
	}
	db = aG
bD:
	*(*int64)(unsafe.Add(a, uint32(aC))) = db
	cs = gb
	dc = aG
	goto Z
bC:
	db = 0
	goto bD
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	cy = e + 8
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(cz) < uint32(cx) {
		goto bE
	}
	cD = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(cz), float64(0.98)))
	cE = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(cD) < uint32(cE) {
		goto bF
	}
	cF = cD
bG:
	cG = cF
bH:
	*(*int32)(unsafe.Add(a, uint32(cy))) = cG
	if aH == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(e+564))))
	if gf&32 != 0 {
		goto e
	}
	cN = e + 812
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	g6 = *(*float64)(unsafe.Add(a, _consts[77]))
	cO = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(gg), base.F64_add(base.F64_div(base.F64_add(g6, float64(-1)), float64(10)), float64(1))))
	cP = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(cO) < uint32(cP) {
		goto bJ
	}
	cQ = cO
bK:
	*(*int32)(unsafe.Add(a, uint32(cN))) = cQ
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bE:
	cA = *(*int32)(unsafe.Add(a, _consts[73]))
	g4 = *(*float64)(unsafe.Add(a, _consts[74]))
	cB = base.I32_trunc_sat_f64_u(base.F64_mul(g4, base.F64_convert_i32_u(cx)))
	if uint32(cA) < uint32(cB) {
		goto bL
	}
	cC = cB
bM:
	cG = cC
	goto bH
bL:
	cC = cA
	goto bM
bF:
	cF = cE
	goto bG
bI:
	cH = e + 812
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	gd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(gd) <= uint32(cI) {
		goto e
	}
	cJ = e + 784
	ge = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ge | 32
	cK = *(*int32)(unsafe.Add(a, _consts[76]))
	g5 = *(*float64)(unsafe.Add(a, _consts[77]))
	cL = base.I32_trunc_sat_f64_u(base.F64_mul(g5, base.F64_convert_i32_u(cI)))
	if uint32(cK) < uint32(cL) {
		goto bN
	}
	cM = cL
bO:
	*(*int32)(unsafe.Add(a, uint32(cH))) = cM
	goto e
bN:
	cM = cK
	goto bO
bJ:
	cQ = cP
	goto bK
ac:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		L = G
		N = H
		O = I
		P = J
		Q = K
		W = V
		R = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cW = 0
	gl = m.G1
	if gl == 2 {
		goto bP
	}
	bs = 16802474
	aE = cW
bQ:
	gt = m.G1
	if gt == 2 {
		goto bR
	}
	cY = cW
bS:
	gA = m.G1
	if gA == 0 {
		goto bT
	}
bU:
	gC = m.G1
	c0 = 0
	if base.B2i32(gC == c0)|base.B2i32(cY == c0) != 0 {
		goto bV
	}
bW:
	gE = m.G1
	if gE == 0 {
		goto bX
	}
bY:
	gO = m.G1
	if gO == 1 {
		L = cR
		N = cS
		O = cT
		P = cU
		Q = cV
		W = de
		R = 4
		goto a
	}
	goto ag
bP:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(cX)))
	gs = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	bs = gr
	aE = gs
	goto bQ
bZ:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bs
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = aE
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 8
	goto bY
bR:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cY = gz
	goto bS
bT:
	gB = m.G0
	cZ = gB - 16
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = aE
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4987(m, bs, aE)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bZ
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn6526(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 19360848 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, H, 19360848)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn6516(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn6516(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5000(m, J, 16829921)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 19360848 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4999(m, aJ, 19360848)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn6516(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn6516(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn6516(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ & dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC & dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG & dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn5000(m, G, 16829921)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[80]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16986086, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[80]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16985653, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[81]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[82]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[82]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn6526(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 19360848 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, H, 19360848)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn6516(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn6516(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5000(m, J, 16829921)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 19360848 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4999(m, aJ, 19360848)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn6516(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn6516(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn6516(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ | dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC | dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG | dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn5000(m, G, 16829921)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[80]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16986086, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[80]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16985653, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[81]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[82]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[82]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn6526(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 19360848 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, H, 19360848)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn6516(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn6516(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5000(m, J, 16829921)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 19360848 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4999(m, aJ, 19360848)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn6516(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn6516(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn6516(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ ^ dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC ^ dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG ^ dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn5000(m, G, 16829921)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[80]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, an, 16986086, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[80]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16985653, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[81]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[82]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[82]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch int32(uint32(d)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		b = c
		goto a
	case 4:
		goto b
	default:
	}
	b = 0
a:
	return b
b:
	if l2 != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e+100)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	return base.B2i32(g&192 == 64)
}
func Fn7420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cJ, cK, cL, cM, cN, w, cO, cP, cQ, cR, cS, cT, cU, cV, ab int32
	var ac, P, bH, bI, d, h, e, cW, cX, cY, cZ, c0, c1, c2, g, c3 int32
	var c4, bJ, ad, f, c5, Q, bK, c6, ae, af, aL, aM, c7, bL, c8, c9 int32
	var x, y, s, ag, da, bM, bN, aN, db, aO, dc, dd, de, df, dg, aP int32
	var dh, di, dj, ah, F, bO, dk, dl, dm, dn, do, dp, dq, bP, dr, ds int32
	var bQ, G, dt, bR, du, dv, z, dw, bS, bT, dx, dy, aQ, bU, ai, aR int32
	var R, aS, bV, bW, dz, aT, dA, bX, aU, dB, dC, dD, dE, dF, dG, aV int32
	var dH, dI, dJ, bY, bZ, dK, aj, dL, b0, aW, dM, b1, dN, dO, dP, dQ int32
	var dR, b2, dS, dT, S, aX, dU, dV, dW, dX, dY, dZ, d0, aY, d1, b3 int32
	var d2, d3, T, d4, d5, b4, d6, aZ, d7, b5, d8, d9, b6, b7, b8, ea int32
	var eb, ec, ed, ee, ef, b9, eg, eh, ei, ca, ej, cb, U, A, c, t int32
	var ek, ak, el, a0, cc, cd, em, en, a1, al, eo, am, ep, eq, er, ce int32
	var es, et, V, eu, a2, ev, ew, ex, ey, ez, an, eA, eB, eC, eD, ao int32
	var a3, cf, cg, eE, eF, eG, eH, eI, eJ, eK, ch, eL, eM, eN, a4, a5 int32
	var eO, ci, eP, eQ, cj, eR, eS, eT, eU, eV, eW, eX, ap, eY, eZ, e0 int32
	var ck, e1, a6, e2, aq, a7, e3, cl, e4, e5, e6, e7, e8, a8, e9, fa int32
	var fb, ar, a9, ba, fc, fd, fe, ff, fg, fh, fi, bb, fj, cm, fk, fl int32
	var bc, fm, cn, fn, fo, co, cp, fp, fq, fr, fs, ft, fu, bd, fv, fw int32
	var fx, fy, fz, cq, W, fA, fB, as, fC, fD, fE, at, fF, fG, cr, B int32
	var au, fH, fI, fJ, r, fK, X, fL, fM, fN, av, aw, fO, fP, fQ, u int32
	var cs, fR, ct, be, fS, bf, fT, fU, fV, fW, fX, ax, fY, fZ, f0, f1 int32
	var ay, bg, bh, cu, f2, f3, f4, f5, f6, f7, f8, cv, f9, ga, bi, gb int32
	var cw, gc, gd, cx, ge, gf, gg, gh, gi, gj, gk, az, gl, gm, gn, cy int32
	var gp, v, gq, bj, gr, gs, gt, cz, Y, aA, D, gu, gv, gw, cA, gx int32
	var gy, gz, bk, gA, aB, H, gB, gC, gD, Z, gE, gF, gG, aC, aD, gH int32
	var gI, gJ, cB, bl, bm, bn, bo, bp, gK, aE, gL, bq, gM, gN, gO, gP int32
	var gQ, aF, gR, gS, gT, gU, aG, br, cC, cD, gV, gW, gX, gY, gZ, g0 int32
	var g1, cE, g2, g3, g4, bs, bt, g5, cF, g6, g7, cG, g8, g9, ha, hb int32
	var hc, hd, he, aH, hf, hg, hh, cH, hi, cI, bu, aI, bv, bw, bx, by int32
	var hj, aa, I, J, K, L, N, O, hk, hl, aJ, hm, hn, ho, bz, bA int32
	var aK, bB, bC, bD, bE, hp, hq, bF, bG, hr, hs, ht, i, j, k, l int32
	var n, o, p, q, hu, hv, hw, hx, hy, hz, C, hA, hB, hC int32
	E = 0
	cJ = m.G1
	if cJ == 2 {
		goto o
	}
	ab = l0
	ac = l1
	P = l2
	bH = E
	bI = E
	d = E
	h = E
	e = E
p:
	cW = m.G1
	if cW == 2 {
		goto q
	}
	g = E
r:
	c3 = m.G1
	if c3 == 0 {
		goto s
	}
	ad = bH
	f = bI
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	ae = ab
	af = ac
	aL = P
	aM = ad
v:
	c7 = m.G1
	bL = 0
	if base.B2i32(c7 == bL)|base.B2i32(g == bL) != 0 {
		goto w
	}
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	x = ae
	y = af
	s = aL
	ag = aM
z:
	da = m.G1
	if da == 0 {
		goto A
	}
	aN = ag
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aj = aN
D:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	aW = aj
F:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	cb = s
H:
	U = x
	A = y
	c = cb
	t = aW
I:
	ek = m.G1
	if ek == 0 {
		goto J
	}
	ak = U
K:
	el = m.G1
	if el == 0 {
		goto L
	}
	am = ak
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	ce = am
Q:
	es = m.G1
	if es == 0 {
		goto R
	}
	V = ce
S:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	a6 = A
U:
	e2 = m.G1
	if e2 == 0 {
		bu = V
		aI = a6
		bv = t
		bw = d
		bx = h
		by = e
		goto c
	}
	aq = V
	a7 = a6
V:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	fz = m.G1
	if fz == 0 {
		goto Y
	}
	cq = aq
	W = a7
Z:
	fA = m.G1
	if fA == 0 {
		goto aa
	}
	as = cq
ab:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	at = as
ad:
	fF = m.G1
	if fF == 0 {
		goto ae
	}
	cr = at
af:
	B = cr
	au = W
d:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	r = h
ah:
	fK = m.G1
	if fK != 0 {
		goto ai
	}
	X = r + 401
aj:
	fL = m.G1
	if fL == 0 {
		goto ak
	}
	av = B
	aw = X
al:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
an:
	fQ = m.G1
	if fQ == 0 {
		goto ao
	}
	u = av
	cs = aw
ap:
	fR = m.G1
	if fR == 0 {
		goto aq
	}
	be = cs
ar:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 9) != 0 {
		goto as
	}
	v = be
at:
	gq = m.G1
	if gq == 0 {
		goto au
	}
	Y = t
	aA = d
	D = e
av:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 10) != 0 {
		goto aw
	}
	cA = aA
ax:
	gx = m.G1
	if gx == 0 {
		goto ay
	}
	aB = Y
	H = cA
az:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(g == 11) != 0 {
		goto aA
	}
	Z = aB
aB:
	gE = m.G1
	if gE == 0 {
		goto aC
	}
	aC = u
	aD = v
aD:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 12) != 0 {
		goto aE
	}
aF:
	gJ = m.G1
	if gJ == 0 {
		goto aG
	}
	cB = aC
	bl = aD
	bm = Z
	bn = H
	bo = r
	bp = D
aH:
	gK = m.G1
	if gK != 0 {
		goto aI
	}
	aE = f + 79
aJ:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 13) != 0 {
		goto aK
	}
	cI = bl
aL:
	bu = aE
	aI = cI
	bv = bm
	bw = bn
	bx = bo
	by = bp
c:
	hj = m.G1
	if hj == 0 {
		goto aM
	}
	aa = bu
	I = aI
	J = c
	K = bv
	L = bw
	N = bx
	O = by
b:
	hk = m.G1
	if hk == 0 {
		goto aN
	}
	aJ = aa
aO:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 14) != 0 {
		goto aP
	}
aQ:
	ho = m.G1
	if ho == 0 {
		goto aR
	}
	bz = aJ
	bA = I
	aK = J
	bB = K
	bC = L
	bD = N
	bE = O
e:
	hp = m.G1
	if hp == 0 {
		goto aS
	}
	bF = bz
	bG = bA
aT:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(g == 15) != 0 {
		goto aU
	}
aV:
	ht = m.G1
	if ht == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 32
	cN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = cO
	ac = cV
	P = cP
	bH = cR
	bI = cQ
	d = cS
	h = cT
	e = cU
	goto p
a:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = q
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 32
	m.StepsLeft = b
	return 0
q:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	g = c2
	goto r
s:
	c4 = m.G0
	bJ = c4 - 80
	m.G0 = bJ
	ad = base.B2i32(P&1 == 0)
	f = bJ
	goto t
u:
	if ad != 0 {
		x = ab
		y = ac
		s = P
		ag = ad
		goto z
	}
	Q = P >> 1
	bK = base.B2i32(0 <= Q)
	if 0 <= Q {
		U = ab
		A = ac
		c = Q
		t = bK
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Q
	c6 = *(*int32)(unsafe.Add(a, _consts[83]))
	ae = c6
	af = f - -64
	aL = Q
	aM = bK
	goto v
w:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16884593, af)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = ae
		j = af
		k = aL
		l = aM
		n = d
		o = h
		p = e
		q = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if s == 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	if s&2 != 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = base.B2i32(bM&8223 != 8202)
	if bM&8223 != 8202 {
		aa = x
		I = y
		J = s
		K = bN
		L = d
		N = h
		O = e
		goto b
	}
	aN = bN
	goto B
C:
	aO = 0
	dc = m.G1
	if dc == 2 {
		goto aX
	}
	ah = s
	F = aO
	bO = aO
aY:
	dk = m.G1
	if dk == 2 {
		goto aZ
	}
	bP = aO
a0:
	dr = m.G1
	if dr == 0 {
		goto a1
	}
	G = bO
a2:
	dt = m.G1
	bR = 0
	if base.B2i32(dt == bR)|base.B2i32(bP == bR) != 0 {
		goto a3
	}
	z = ah
a4:
	dw = m.G1
	if dw == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = 1
	dK = m.G1
	if dK == bZ {
		i = x
		j = y
		k = s
		l = aN
		n = d
		o = h
		p = e
		q = bZ
		goto a
	}
	aj = bY
	goto D
aX:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	di = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ah = dh
	F = dj
	bO = di
	goto aY
a6:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ah
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = G
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bY = 0
	goto f
aZ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bP = dq
	goto a0
a1:
	ds = m.G0
	bQ = ds - 16
	m.G0 = bQ
	G = bQ
	goto a2
a3:
	m.StepsLeft = b - 1
	du = Fn7542(m, ah)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a6
	}
	z = du
	goto a4
a5:
	if z&1 != 0 {
		goto a7
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if bT&16384 == 0 {
		goto a8
	}
	aQ = z + 12
	bU = int32(uint32(bT)>>15) & 511
a9:
	ai = aQ
	aR = bU<<2 + aQ
ba:
	R = aR
	aS = ai - aR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(ai) {
		goto bc
	}
	bV = 4
	bW = R - bV
	dz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dz == 0 {
		R = bW
		aS = aS + bV
		goto bb
	}
bc:
	if R == ai {
		goto bd
	}
	dA = *(*int32)(unsafe.Add(a, uint32(R-4)))
	bX = base.I32_clz(dA)
	if F != 0 {
		goto be
	}
bf:
	aU = 0 - (aS + int32(uint32(bX)>>3))
g:
	m.G0 = G + 16
	bY = aU
	goto f
a7:
	bS = z >> 31
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = z>>1 ^ bS - bS
	ai = G + 12
	aR = G + 16
	goto ba
a8:
	dx = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aQ = dx
	bU = dy
	goto a9
bd:
	aT = 0
	if F == aT {
		aU = aT
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aU = aT
	goto g
be:
	*(*int32)(unsafe.Add(a, uint32(F))) = bX & 7
	goto bf
E:
	b0 = base.B2i32(4 < uint32(aj))
	if 4 < uint32(aj) {
		aa = x
		I = y
		J = s
		K = b0
		L = d
		N = h
		O = e
		goto b
	}
	aW = b0
	goto F
G:
	b1 = 0
	dN = m.G1
	if dN == 2 {
		goto bg
	}
	S = s
	aX = b1
bh:
	dU = m.G1
	if dU == 2 {
		goto bi
	}
	aY = b1
bj:
	d1 = m.G1
	b3 = 0
	if base.B2i32(d1 == b3)|base.B2i32(aY == b3) != 0 {
		goto bk
	}
	T = aX
bl:
	d4 = m.G1
	if d4 == 0 {
		goto bm
	}
	aZ = S
bn:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aY == 1) != 0 {
		goto bo
	}
bp:
	d9 = m.G1
	if d9 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ej = m.G1
	if ej == 1 {
		i = x
		j = y
		k = s
		l = aW
		n = d
		o = h
		p = e
		q = 2
		goto a
	}
	cb = ca
	goto H
bg:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(b2)))
	dT = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	S = dS
	aX = dT
	goto bh
i:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = b8
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b7
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	ca = 0
	goto h
bi:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aY = d0
	goto bj
bk:
	m.StepsLeft = b - 1
	d2 = Fn4149(m, S, 16859670)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		b6 = S
		b7 = aX
		b8 = 0
		goto i
	}
	T = d2
	goto bl
bm:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if d5&32 != 0 {
		goto br
	}
	if 2147483648 < uint32(T) {
		goto bs
	}
	b4 = 0 - T
bt:
	ca = b4
	goto h
bs:
	d6 = *(*int32)(unsafe.Add(a, _consts[83]))
	aZ = d6
	goto bn
br:
	b4 = T
	goto bt
bo:
	m.StepsLeft = b - 1
	Fn4959(m, aZ, 16859647, 0)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d8 = m.G1
	if d8 == b5 {
		b6 = aZ
		b7 = T
		b8 = b5
		goto i
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	switch U {
	case 0:
	case 1:
		cq = U
		W = A
		goto Z
	default:
		aq = U
		a7 = A
		goto V
	}
	ak = base.B2i32(uint32(c) < 256)
	goto K
L:
	if ak != 0 {
		ce = ak
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a0 != 0 {
		al = a0
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, _consts[85]))
	if cc < 0 {
		al = a0
		goto j
	}
	cd = cc & 16777215
	em = *(*int32)(unsafe.Add(a, _consts[9]))
	if cd < em {
		goto bu
	}
	a1 = 0
bv:
	*(*int32)(unsafe.Add(a, _consts[84])) = a1
	al = a1
j:
	if al != 0 {
		B = al
		au = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	eo = *(*int32)(unsafe.Add(a, _consts[83]))
	am = eo
	goto M
bu:
	en = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[10])))
	a1 = en
	goto bv
N:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16884547, f)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		i = am
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(c)
	et = base.B2i32(127 < uint32(c))
	if 127 < uint32(c) {
		cB = et
		bl = A
		bm = t
		bn = d
		bo = h
		bp = e
		goto aH
	}
	V = f + 79
	goto S
T:
	a2 = 0
	ev = m.G1
	if ev == 2 {
		goto bw
	}
	ao = V
	a3 = 1
	cf = a2
	cg = a2
bx:
	eE = m.G1
	if eE == 2 {
		goto by
	}
	ch = a2
bz:
	eL = m.G1
	if eL == 0 {
		goto bA
	}
	a4 = cf
	a5 = cg
bB:
	eO = m.G1
	ci = 0
	if base.B2i32(eO == ci)|base.B2i32(ch == ci) != 0 {
		goto bC
	}
	cj = ao
bD:
	eR = m.G1
	if eR == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e1 = m.G1
	if e1 == 1 {
		i = V
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 4
		goto a
	}
	a6 = ck
	goto U
bw:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 16
	ez = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(an)))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = eA
	a3 = eB
	cf = eD
	cg = eC
	goto bx
bF:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a4
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 16
	ck = 0
	goto k
by:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ch = eK
	goto bz
bA:
	eM = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	eN = Fn4536(m)
	a = m.M
	b = m.StepsLeft
	a4 = eM
	a5 = eN
	goto bB
bC:
	m.StepsLeft = b - 1
	eP = Fn9388(m, a4, ao, a3, a5)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bF
	}
	cj = eP
	goto bD
bE:
	ck = cj
	goto k
W:
	cl = 0
	e4 = m.G1
	if e4 == 2 {
		goto bG
	}
	ar = aq
	a9 = cl
	ba = 1
bH:
	fc = m.G1
	if fc == 2 {
		goto bI
	}
	bb = cl
bJ:
	fj = m.G1
	cm = 0
	if base.B2i32(fj == cm)|base.B2i32(bb == cm) != 0 {
		goto bK
	}
	bc = ar
bL:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bb == 1) != 0 {
		goto bM
	}
bN:
	fo = m.G1
	if fo == 0 {
		goto bO
	}
bP:
	fy = m.G1
	if fy == 1 {
		i = aq
		j = a7
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 5
		goto a
	}
	goto X
bG:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 12
	e8 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	fa = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ar = e9
	a9 = fa
	ba = fb
	goto bH
l:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = cp
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = co
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ba
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	goto bP
bI:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bb = fi
	goto bJ
bK:
	m.StepsLeft = b - 1
	fk = Fn10703(m, ar, a9, ba)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		co = ar
		cp = 0
		goto l
	}
	bc = fk
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5130(m, bc)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fn = m.G1
	if fn == cn {
		co = bc
		cp = cn
		goto l
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fB = *(*int32)(unsafe.Add(a, uint32(W)))
	as = fB
	goto ab
ac:
	m.StepsLeft = b - 1
	fD = Fn4488(m, as)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		i = as
		j = W
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 6
		goto a
	}
	at = fD
	goto ad
ae:
	if at != 0 {
		B = at
		au = W
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, _consts[86]))
	cr = fG
	goto af
ag:
	m.StepsLeft = b - 1
	fI = Fn4531(m, c, B)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = B
		j = au
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 7
		goto a
	}
	r = fI
	goto ah
ai:
	X = au
	goto aj
ak:
	switch X {
	case 0:
		bz = B
		bA = X
		aK = c
		bB = t
		bC = d
		bD = r
		bE = e
		goto e
	case 1:
	default:
		u = B
		cs = X
		goto ap
	}
	fM = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = fM
	fN = *(*int32)(unsafe.Add(a, _consts[83]))
	av = fN
	aw = f + 32
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16813919, aw)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		i = av
		j = aw
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ct = base.B2i32(r == 0)
	if r == 0 {
		bz = u
		bA = ct
		aK = c
		bB = t
		bC = d
		bD = r
		bE = e
		goto e
	}
	be = ct
	goto ar
as:
	bf = 0
	fT = m.G1
	if fT == 2 {
		goto bQ
	}
	ay = bf
	bg = r
	bh = u
	cu = bf
bR:
	f2 = m.G1
	if f2 == 2 {
		goto bS
	}
	cv = bf
bT:
	f9 = m.G1
	if f9 == 0 {
		goto bU
	}
	bi = cu
bV:
	gb = m.G1
	cw = 0
	if base.B2i32(gb == cw)|base.B2i32(cv == cw) != 0 {
		goto bW
	}
	cx = ay
bX:
	ge = m.G1
	if ge == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gp = m.G1
	if gp == 1 {
		i = u
		j = be
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 9
		goto a
	}
	v = cy
	goto at
bQ:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 16
	fX = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ax)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = fY
	bg = fZ
	bh = f0
	cu = f1
	goto bR
bZ:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bi
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	cy = 0
	goto m
bS:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cv = f8
	goto bT
bU:
	ga = *(*int32)(unsafe.Add(a, _consts[46]))
	bi = ga
	goto bV
bW:
	m.StepsLeft = b - 1
	gc = Fn9388(m, bi, ay, bg, bh)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bZ
	}
	cx = gc
	goto bX
bY:
	cy = cx
	goto m
au:
	bj = v + 16
	gr = *(*int32)(unsafe.Add(a, uint32(u+28)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if gs&32 != 0 {
		goto b0
	}
	cz = bj
b1:
	Y = bj
	aA = cz
	D = gr
	goto av
b0:
	gt = *(*int32)(unsafe.Add(a, uint32(bj)))
	cz = gt
	goto b1
aw:
	m.StepsLeft = b - 1
	gv = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, u)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		i = u
		j = v
		k = c
		l = Y
		n = aA
		o = r
		p = D
		q = 10
		goto a
	}
	cA = gv
	goto ax
ay:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if gy&32 != 0 {
		goto b2
	}
	bk = Y
b3:
	gA = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aB = bk
	H = gA + bk
	goto az
b2:
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	bk = gz
	goto b3
aA:
	m.StepsLeft = b - 1
	gC = Fn4528(m, aB, H, u)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		i = u
		j = v
		k = c
		l = aB
		n = H
		o = r
		p = D
		q = 11
		goto a
	}
	Z = gC
	goto aB
aC:
	if Z == r {
		bu = u
		aI = v
		bv = Z
		bw = H
		bx = r
		by = D
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = gF
	gG = *(*int32)(unsafe.Add(a, _consts[83]))
	aC = gG
	aD = f + 16
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4959(m, aC, 16813919, aD)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = aC
		j = aD
		k = c
		l = Z
		n = H
		o = r
		p = D
		q = 12
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	aE = cB
	goto aJ
aK:
	bq = 0
	gM = m.G1
	if gM == 2 {
		goto b4
	}
	aG = aE
	br = 1
	cC = bq
	cD = bq
b5:
	gV = m.G1
	if gV == 2 {
		goto b6
	}
	cE = bq
b7:
	g2 = m.G1
	if g2 == 0 {
		goto b8
	}
	bs = cC
	bt = cD
b9:
	g5 = m.G1
	cF = 0
	if base.B2i32(g5 == cF)|base.B2i32(cE == cF) != 0 {
		goto ca
	}
	cG = aG
cb:
	g8 = m.G1
	if g8 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hi = m.G1
	if hi == 1 {
		i = aE
		j = bl
		k = c
		l = bm
		n = bn
		o = bo
		p = bp
		q = 13
		goto a
	}
	cI = cH
	goto aL
b4:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = gR
	br = gS
	cC = gU
	cD = gT
	goto b5
cd:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bs
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 16
	cH = 0
	goto n
b6:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cE = g1
	goto b7
b8:
	g3 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	g4 = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	bs = g3
	bt = g4
	goto b9
ca:
	m.StepsLeft = b - 1
	g6 = Fn9388(m, bs, aG, br, bt)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		goto cd
	}
	cG = g6
	goto cb
cc:
	cH = cG
	goto n
aM:
	m.G0 = f + 80
	m.StepsLeft = b
	return aI
aN:
	hl = *(*int32)(unsafe.Add(a, _consts[83]))
	aJ = hl
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16884568, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = aJ
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = 14
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aK
	hq = *(*int32)(unsafe.Add(a, _consts[83]))
	bF = hq
	bG = f + 48
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4959(m, bF, 16884547, bG)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		i = bF
		j = bG
		k = aK
		l = bB
		n = bC
		o = bD
		p = bE
		q = 15
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, be, h, E int32
	var f, l, X, n, o, bf, bg, bh, bi, bj, bk, bl, j, bm, bn, F int32
	var bo, ak, bp, bq, g, br, al, am, an, ao, ap, aq, bs, bt, b, bu int32
	var bv, p, bw, ar, as, bx, at, au, by, av, bz, G, H, Y, I, bA int32
	var bB, aw, bC, d, bD, Z, ax, ay, az, aA, aB, aC, aD, bE, aE, bF int32
	var bG, J, aF, aG, aa, bH, aH, bI, K, L, bJ, bK, bL, N, bM, aI int32
	var A, aJ, aK, ab, aL, bN, aM, bO, bP, O, y, B, bQ, bR, bS, e int32
	var bT, aN, aO, aP, aQ, ac, aR, bU, bV, aS, ad, ae, bW, bX, bY, P int32
	var bZ, aT, b0, C, Q, aU, R, aV, b1, af, ag, b2, S, T, b3, b4 int32
	var b5, U, b6, aW, V, z, ah, ai, aj, b7, b8, W, b9, ca, cb, i int32
	var cc, aX, aY, cd, ce, q, r, s, t, u, v, w, cf, cg, ch, ci int32
	var cj, ck, x, cl, cm, cn int32
	var aZ, co, cp, a0, cq, cr, cs, ct, a1, cu, cv, cw, cx, a2, cy, cz int64
	D = 0
	a3 = m.G1
	if a3 == 2 {
		goto c
	}
	h = l0
	E = l1
	f = l2
	l = l3
	X = D
	n = D
	o = D
d:
	bf = m.G1
	if bf == 2 {
		goto e
	}
	j = D
f:
	bm = m.G1
	if bm == 0 {
		goto g
	}
	F = E
h:
	bo = m.G1
	ak = 0
	if base.B2i32(bo == ak)|base.B2i32(j == ak) != 0 {
		goto i
	}
	g = F
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	b = g
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	p = X
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	G = l
	H = p
	Y = n
	I = o
p:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = G
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	J = d
	aF = H
	aG = Y
	aa = I
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	K = aF
	L = aG
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	N = f
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	A = N
	aJ = J
	aK = K
	ab = L
	aL = aa
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	O = aJ
	y = aK
	B = aL
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = O
D:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	ad = y
	ae = ab
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	P = A
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	C = P
	Q = e
	aU = ad
	R = ae
	aV = B
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	S = aU
	T = aV
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	U = C
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	V = U
	z = Q
	ah = S
	ai = R
	aj = T
b:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	W = ah
Q:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = W
S:
	cc = m.G1
	if cc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = a8
	E = be
	f = a9
	l = ba
	X = bb
	n = bc
	o = bd
	goto d
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = v
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 28
	m.StepsLeft = c
	return 0
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	j = bl
	goto f
g:
	if E != 0 {
		b = E
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h+204)))
	F = bn
	goto h
i:
	m.StepsLeft = c - 1
	bp = Fn7281(m, F, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		q = F
		r = f
		s = l
		t = X
		u = n
		v = o
		w = 0
		goto a
	}
	g = bp
	goto j
k:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	al = 12
	co = *(*int64)(unsafe.Add(a, uint32(f+al)))
	*(*int64)(unsafe.Add(a, uint32(g+al))) = co
	am = 4
	an = f + am
	cp = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g+am))) = cp
	ao = h + 208
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + aq
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ap
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bs&32767 | bt<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aq
	m.StepsLeft = c
	return g
m:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(uint32(bv)>>8)&127 - 43
	goto n
o:
	switch p {
	case 0:
	default:
		V = f
		z = l
		ah = p
		ai = n
		aj = o
		goto b
	case 33:
		C = f
		Q = l
		aU = p
		R = n
		aV = o
		goto J
	case 34:
		A = f
		aJ = l
		aK = p
		ab = n
		aL = o
		goto z
	case 36:
		J = l
		aF = p
		aG = n
		aa = o
		goto t
	}
	ar = b + 32
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto U
	}
	at = b
V:
	au = b + 28
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	av = by + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	bz = *(*int32)(unsafe.Add(a, uint32(h+204)))
	G = bz
	H = at
	Y = av
	I = ar
	goto p
U:
	bx = *(*int32)(unsafe.Add(a, uint32(as+28)))
	at = bx
	goto V
q:
	m.StepsLeft = c - 1
	bB = Fn7281(m, G, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bC = m.G1
	if bC == aw {
		q = b
		r = f
		s = G
		t = H
		u = Y
		v = I
		w = aw
		goto a
	}
	d = bB
	goto r
s:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = a0
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	Z = 12
	ax = f + Z
	cq = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(d+Z))) = cq
	ay = 4
	az = f + ay
	cr = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(d+ay))) = cr
	aA = h + 208
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + aC
	aD = 32
	*(*int32)(unsafe.Add(a, uint32(d+aD))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aE = 28
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(H+aD))) = d
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bF&32767 | bE<<15
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bG+aE))) = d
	cs = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = cs
	m.StepsLeft = c
	return b
u:
	aH = b + 24
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	K = aH
	L = bI
	goto v
w:
	m.StepsLeft = c - 1
	bK = Fn7755(m, h, L, f, J)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = b
		r = f
		s = J
		t = K
		u = L
		v = aa
		w = 2
		goto a
	}
	N = bK
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aI = 12
	ct = *(*int64)(unsafe.Add(a, uint32(N+aI)))
	*(*int64)(unsafe.Add(a, uint32(b+aI))) = ct
	m.StepsLeft = c
	return b
A:
	aM = b + 28
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	bP = *(*int32)(unsafe.Add(a, uint32(h+204)))
	O = bP
	y = bO
	B = aM
	goto B
C:
	m.StepsLeft = c - 1
	bR = Fn7281(m, O, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = b
		r = A
		s = O
		t = y
		u = ab
		v = B
		w = 3
		goto a
	}
	e = bR
	goto D
E:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+12))) = a1
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	aN = 12
	cu = *(*int64)(unsafe.Add(a, uint32(y+aN)))
	*(*int64)(unsafe.Add(a, uint32(e+aN))) = cu
	aO = 4
	aP = y + aO
	cv = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(e+aO))) = cv
	aQ = h + 208
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ac + aR
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ac
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU&32767 | bV<<15
	aS = e + 28
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	ad = aS
	ae = ac
	goto F
G:
	m.StepsLeft = c - 1
	bX = Fn7739(m, h, e, A)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = b
		r = A
		s = e
		t = ad
		u = ae
		v = B
		w = 4
		goto a
	}
	P = bX
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	aT = 12
	cw = *(*int64)(unsafe.Add(a, uint32(P+aT)))
	*(*int64)(unsafe.Add(a, uint32(b+aT))) = cw
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	af = b + 28
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b2&32512 != 11008 {
		V = C
		z = Q
		ah = af
		ai = R
		aj = ag
		goto b
	}
	S = af
	T = ag
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn7739(m, h, T, C)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		q = b
		r = C
		s = Q
		t = S
		u = R
		v = T
		w = 5
		goto a
	}
	U = b4
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	aW = 12
	cx = *(*int64)(unsafe.Add(a, uint32(U+aW)))
	*(*int64)(unsafe.Add(a, uint32(b+aW))) = cx
	m.StepsLeft = c
	return b
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+204)))
	W = b8
	goto Q
R:
	m.StepsLeft = c - 1
	ca = Fn7281(m, W, 77, 32, 4)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		q = b
		r = V
		s = z
		t = W
		u = ai
		v = aj
		w = 6
		goto a
	}
	i = ca
	goto S
T:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = a2
	*(*int64)(unsafe.Add(a, uint32(i+12))) = a2
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	cy = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = cz
	*(*int32)(unsafe.Add(a, uint32(i+28))) = V
	*(*int32)(unsafe.Add(a, uint32(i+24))) = b
	aX = h + 208
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY + 1
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cd&32767 | ce<<15
	m.StepsLeft = c
	return i
}
func Fn8301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ct, cu, cv, cw, cx, D, cy, cz, cA, cB, cC, cD, cE, cF, c int32
	var q, bp, n, U, aV, o, p, cG, cH, cI, cJ, cK, cL, cM, d, cN int32
	var ad, cO, bq, cP, aW, cQ, aX, ae, cR, br, aY, cS, cT, af, cU, bs int32
	var ag, ah, cV, bt, bu, cW, aZ, O, cX, ai, cY, cZ, bv, c0, aj, c1 int32
	var e, c2, c3, c4, bw, c5, bx, a0, c6, c7, c8, u, r, c9, da, ak int32
	var db, dc, dd, a1, de, df, al, dg, dh, di, am, dj, by, dk, dl, dm int32
	var a2, bz, an, a3, dn, do, dp, ao, dq, bA, dr, bB, E, bC, bD, P int32
	var bE, F, bF, Q, ds, ap, bG, dt, du, bH, dv, aq, ar, V, as, dw int32
	var dx, dy, at, dz, bI, dA, a4, au, av, W, aw, ax, dB, dC, dD, ay int32
	var dE, bJ, bK, bL, v, bM, bN, dF, bO, bP, a5, a6, w, G, X, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, az, dO, dP, dQ, dR, dS, dT, dU, bQ int32
	var dV, bR, dW, aA, bS, aB, dX, bT, dY, dZ, bU, d0, d1, d2, d3, d4 int32
	var d5, bV, d6, d7, d8, d9, ea, a7, eb, R, bW, ec, aC, ed, ee, ef int32
	var eg, bX, aD, eh, a8, Y, aE, J, ei, bY, ej, a9, ek, el, em, en int32
	var eo, ba, ep, eq, er, Z, bZ, b0, es, et, eu, ev, ew, ex, ey, b1 int32
	var ez, b2, eA, aF, aG, eB, b3, bb, eC, eD, K, eE, bc, b4, eF, b5 int32
	var b6, eG, eH, eI, eJ, eK, eL, bd, eM, eN, eO, b7, eP, b8, S, eQ int32
	var aa, ab, eR, b9, eS, eT, eU, eV, eW, be, eX, eY, eZ, L, bf, ca int32
	var e0, e1, e2, e3, e4, e5, e6, bg, e7, e8, aH, aI, aJ, e9, cb, cc int32
	var fa, fb, aK, fc, fd, fe, cd, ff, fg, bh, fh, ce, fi, fj, cf, cg int32
	var fk, fl, fm, fn, fo, fp, bi, fq, fr, fs, ch, ft, aL, fu, fv, fw int32
	var aM, fx, ci, fy, bj, aN, aO, T, aP, aQ, fz, fA, fB, cj, fC, fD int32
	var fE, aR, fF, fG, fH, bk, fI, x, y, z, t, A, B, fJ, bl, fK int32
	var fL, fM, fN, fO, aS, fP, fQ, fR, fS, C, ac, aT, ck, fT, fU, fV int32
	var fW, fX, fY, fZ, bm, f0, f1, cl, N, cm, f2, f3, f4, f5, f6, f7 int32
	var cn, co, f8, f9, ga, bn, gb, bo, gc, gd, cp, cq, ge, gf, gg, gh int32
	var gi, gj, aU, gk, gl, gm, gn, gp, gq, cr, s, gr, f, g, h, i int32
	var j, k, l, gs, gt, gu, gv, gw, gx, H, gy, gz, gA int32
	var cs int64
	I = 0
	ct = m.G1
	if ct == 2 {
		goto o
	}
	c = l0
	q = l1
	bp = I
	n = I
	U = I
	aV = I
	o = I
	p = I
p:
	cG = m.G1
	if cG == 2 {
		goto q
	}
	d = I
r:
	cN = m.G1
	if cN != 0 {
		goto s
	}
	ad = base.B2i32(c == 0)
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	aX = ad
	ae = U
v:
	cR = m.G1
	br = 0
	if base.B2i32(cR == br)|base.B2i32(d == br) != 0 {
		goto w
	}
	af = aX
x:
	cU = m.G1
	if af != 0 {
		goto y
	}
	bs = 1
z:
	if bs == 0 {
		aZ = af
		O = ae
		goto A
	}
	ag = af
	ah = ae
e:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	aZ = ag
	O = ah
A:
	cX = m.G1
	if cX != 0 {
		goto C
	}
	ai = 1
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	aj = aZ
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	e = ai
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	bw = aj
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	u = bw
	r = O
L:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	ak = u
N:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	a1 = ak
P:
	de = m.G1
	if de == 0 {
		goto Q
	}
	al = a1
R:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	am = al
T:
	dj = m.G1
	if dj == 0 {
		goto U
	}
	by = am
V:
	dk = m.G1
	if dk == 0 {
		goto W
	}
	a3 = by
X:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	ao = a3
Z:
	dq = m.G1
	if dq == 0 {
		goto aa
	}
	bA = ao
ab:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	E = bA
	bC = r
	bD = o
	P = p
ad:
	bE = n
	F = bC
	bF = e
	Q = bD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto af
	}
	aq = bE
	ar = F
	V = bF
	as = Q
ag:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
	at = aq
ai:
	dz = m.G1
	if at != 0 {
		goto aj
	}
	bI = 1
ak:
	if bI == 0 {
		bE = at
		F = ar
		bF = V
		Q = as
		goto ae
	}
	dA = m.G1
	if dA == 0 {
		s = V
		goto b
	}
	a4 = E
	au = at
	av = ar
	W = V
	aw = as
	ax = P
al:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 7) != 0 {
		goto am
	}
	ay = a4
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	bJ = ay
	bK = au
	bL = av
	v = W
	bM = aw
	bN = ax
ap:
	dF = m.G1
	if dF == 0 {
		goto aq
	}
	bO = bL
	bP = bM
ar:
	a5 = bJ
	a6 = bK
	w = bO
	G = bP
	X = bN
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 8) != 0 {
		goto at
	}
	R = a6
au:
	bW = 1
	ec = m.G1
	if ec != 0 {
		goto av
	}
	aC = base.B2i32(R&bW == 0)
aw:
	ed = m.G1
	if aC|ed == 0 {
		aD = R >> (uint(bW) % 32)
		goto ax
	}
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
	bX = R
az:
	aD = bX
ax:
	eh = m.G1
	if eh == 0 {
		goto aA
	}
	Y = aC
	aE = aD
	J = X
aB:
	ei = m.G1
	if J != 0 {
		goto aC
	}
	bY = 1
aD:
	if bY != 0 {
		goto aE
	}
	S = aE
aF:
	eQ = m.G1
	if eQ == 0 {
		goto aG
	}
	aa = w
	ab = G
aH:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 11) != 0 {
		goto aI
	}
	aL = Y
aJ:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	aM = aL
aL:
	fx = m.G1
	if aM != 0 {
		goto aM
	}
	ci = 1
aN:
	if ci == 0 {
		a5 = aM
		a6 = S
		w = aa
		G = ab
		X = J
		goto as
	}
	fy = m.G1
	if fy == 0 {
		s = v
		goto b
	}
	bj = aM
	aN = S
	aO = aa
	T = v
	aP = ab
	aQ = J
aO:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 13) != 0 {
		goto aP
	}
	cj = bj
aQ:
	fC = m.G1
	if fC == 0 {
		goto aR
	}
	aR = cj
aS:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(d == 14) != 0 {
		goto aT
	}
	bk = aR
aU:
	fI = m.G1
	if fI|bk == 0 {
		s = T
		goto b
	}
	x = bk
	y = aN
	z = aO
	t = T
	A = aP
	B = aQ
c:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 15) != 0 {
		goto aV
	}
aW:
	gp = m.G1
	if gp == 0 {
		goto aX
	}
	cr = t
aY:
	s = cr
b:
	gr = m.G1
	if gr == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = cy
	q = cF
	bp = cz
	n = cA
	U = cB
	aV = cC
	o = cD
	p = cE
	goto p
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = l
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 32
	m.StepsLeft = b
	return 0
q:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	d = cM
	goto r
s:
	ad = bp
	goto t
u:
	if ad != 0 {
		ag = ad
		ah = U
		goto e
	}
	bq = c & 3
	if bq != 0 {
		ag = bq
		ah = U
		goto e
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aW = cP & 1
	if aW != 0 {
		ag = aW
		ah = U
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = aW
	ae = cQ
	goto v
w:
	aY = 0
	m.StepsLeft = b - 1
	cS = Fn8276(m, c, 3922, aY, aY)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		f = aX
		g = n
		h = ae
		i = aV
		j = o
		k = p
		l = aY
		goto a
	}
	af = cS
	goto x
y:
	bs = cU
	goto z
B:
	bt = 1
	bu = q + 8
	cW = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cW + bt
	s = bt
	goto b
C:
	ai = aV
	goto D
E:
	m.StepsLeft = b - 1
	cZ = Fn9298(m, O, c, 0)
	a = m.M
	b = m.StepsLeft
	bv = 1
	c0 = m.G1
	if c0 == bv {
		f = aZ
		g = n
		h = O
		i = ai
		j = o
		k = p
		l = bv
		goto a
	}
	aj = cZ
	goto F
G:
	if aj != 0 {
		s = ai
		goto b
	}
	e = 0
	goto H
I:
	m.StepsLeft = b - 1
	c3 = Fn9301(m, O, c, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		f = aj
		g = n
		h = O
		i = e
		j = o
		k = p
		l = 2
		goto a
	}
	bw = c3
	goto J
K:
	bx = 4
	a0 = q + bx
	c6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = c6 + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	if c7 == 0 {
		s = e
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = c8&31 - 1
	r = a0
	goto L
M:
	switch u {
	case 0, 4, 5:
		x = u
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	default:
		a4 = u
		au = n
		av = r
		W = e
		aw = o
		ax = p
		goto al
	case 6:
		bA = u
		goto ab
	case 7:
		bj = u
		aN = n
		aO = r
		T = e
		aP = o
		aQ = p
		goto aO
	case 8:
		bJ = u
		bK = n
		bL = r
		v = e
		bM = o
		bN = p
		goto ap
	case 11:
		by = u
		goto V
	case 12:
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = da
	goto N
O:
	m.StepsLeft = b - 1
	dc = Fn8301(m, ak, q)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		f = ak
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 3
		goto a
	}
	a1 = dc
	goto P
Q:
	if a1 == 0 {
		s = e
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+12)))
	al = df
	goto R
S:
	m.StepsLeft = b - 1
	dh = Fn8301(m, al, q)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = al
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 4
		goto a
	}
	am = dh
	goto T
U:
	if am != 0 {
		x = am
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	s = e
	goto b
W:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if dl&31 != 12 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a2 = dm & -2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 19482328 {
		an = 1
		goto a1
	}
	bz = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if bz != 0 {
		a2 = bz
		goto a0
	}
f:
	an = 0
a1:
	if an != 0 {
		x = an
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	a3 = an
	goto X
Y:
	m.StepsLeft = b - 1
	do = Fn8303(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = a3
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 5
		goto a
	}
	ao = do
	goto Z
aa:
	if ao != 0 {
		x = ao
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	s = e
	goto b
ac:
	bB = 0
	E = c + 12
	bC = bB
	bD = bB
	P = c + 20
	goto ad
af:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&8192 == 0 {
		goto a2
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(F) {
		x = E
		y = ap
		z = F
		t = E
		A = Q
		B = P
		goto c
	}
	bH = E
a3:
	dv = *(*int32)(unsafe.Add(a, uint32(bH+Q)))
	aq = dv
	ar = F + 1
	V = 0
	as = Q + 4
	goto ag
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	dt = base.B2i32(bG <= F)
	if bG <= F {
		x = E
		y = ap
		z = F
		t = dt
		A = Q
		B = P
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = du
	goto a3
ah:
	m.StepsLeft = b - 1
	dx = Fn8301(m, aq, q)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = E
		g = aq
		h = ar
		i = V
		j = as
		k = P
		l = 6
		goto a
	}
	at = dx
	goto ai
aj:
	bI = dz
	goto ak
am:
	m.StepsLeft = b - 1
	dC = Fn8303(m, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = a4
		g = au
		h = av
		i = W
		j = aw
		k = ax
		l = 7
		goto a
	}
	ay = dC
	goto an
ao:
	if ay == 0 {
		s = W
		goto b
	}
	x = ay
	y = au
	z = av
	t = W
	A = aw
	B = ax
	goto c
aq:
	bO = 1073741824
	bP = 1
	goto ar
at:
	dH = m.G1
	if dH == 2 {
		goto a4
	}
	az = c
a5:
	dO = m.G1
	if dO == 2 {
		goto a6
	}
	bQ = 0
a7:
	dV = m.G1
	if dV == 0 {
		goto a8
	}
	aB = az
a9:
	dX = m.G1
	bT = 0
	if base.B2i32(dX == bT)|base.B2i32(bQ == bT) != 0 {
		goto ba
	}
	bU = aB
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		f = a5
		g = a6
		h = w
		i = v
		j = G
		k = X
		l = 8
		goto a
	}
	R = a7
	goto au
a4:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	az = dN
	goto a5
bd:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + bV
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bV
	a7 = 0
	goto g
a6:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bQ = dU
	goto a7
a8:
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if bR&1040384 != 0 {
		goto be
	}
	dW = *(*int32)(unsafe.Add(a, uint32(az+16)))
	aA = dW
bf:
	if 0 <= aA+1073741824 {
		goto bg
	}
	aB = aA
	goto a9
be:
	aA = int32(uint32(bR)>>13) & 127
	goto bf
bg:
	bS = 1
	a7 = aA<<(uint(bS)%32) | bS
	goto g
ba:
	m.StepsLeft = b - 1
	dY = Fn4118(m, aB)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto bd
	}
	bU = dY
	goto bb
bc:
	a7 = bU
	goto g
av:
	aC = a5
	goto aw
ay:
	m.StepsLeft = b - 1
	ef = Fn7322(m, R)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = aC
		g = R
		h = w
		i = v
		j = G
		k = X
		l = 9
		goto a
	}
	bX = ef
	goto az
aA:
	a8 = w - 1073741824
	if aD <= a8 {
		x = a8
		y = aD
		z = w
		t = v
		A = G
		B = X
		goto c
	}
	Y = a8
	aE = G
	J = base.B2i32(0 <= w)
	goto aB
aC:
	bY = ei
	goto aD
aE:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 10) != 0 {
		goto bh
	}
	b8 = aE
bi:
	S = b8
	goto aF
bh:
	a9 = 0
	ek = m.G1
	if ek == 2 {
		goto bj
	}
	Z = Y
	bZ = a9
	b0 = a9
bk:
	es = m.G1
	if es == 2 {
		goto bl
	}
	b1 = a9
bm:
	ez = m.G1
	if ez == 0 {
		goto bn
	}
	aF = bZ
	aG = b0
bo:
	eB = m.G1
	b3 = 0
	if base.B2i32(eB == b3)|base.B2i32(b1 == b3) != 0 {
		goto bp
	}
	K = aF
bq:
	eE = m.G1
	if eE == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eP = m.G1
	if eP == 1 {
		f = Y
		g = aE
		h = w
		i = v
		j = G
		k = J
		l = 10
		goto a
	}
	b8 = b7
	goto bi
bj:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ba)))
	eq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	Z = ep
	bZ = eq
	b0 = er
	goto bk
bs:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = aG
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	b7 = 0
	goto h
bl:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	b1 = ey
	goto bm
bn:
	b2 = Z >> 31
	eA = *(*int32)(unsafe.Add(a, _consts[42]))
	aF = eA
	aG = b2 ^ Z - b2
	goto bo
bp:
	bb = 1
	m.StepsLeft = b - 1
	eC = Fn4097(m, aF, bb, bb)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bb {
		goto bs
	}
	K = eC
	goto bq
br:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc&16384 != 0 {
		goto bt
	}
	eF = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aG
	b5 = bc
	b6 = 1
bu:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = b6
	if Z < 0 {
		goto bv
	}
bw:
	b7 = K
	goto h
bt:
	b4 = bc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	b5 = b4
	b6 = aG
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(K))) = b5 & -8193
	goto bw
aG:
	aa = w + 1
	ab = G + 2
	goto aH
aI:
	b9 = 0
	eS = m.G1
	if eS == 2 {
		goto bx
	}
	L = c
	bf = S
	ca = b9
by:
	e0 = m.G1
	if e0 == 2 {
		goto bz
	}
	bg = b9
bA:
	e7 = m.G1
	if e7 == 0 {
		goto bB
	}
	aI = bf
	aJ = ca
bC:
	e9 = m.G1
	cb = 0
	if base.B2i32(e9 == cb)|base.B2i32(bg == cb) != 0 {
		goto bD
	}
	aK = aI
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
	bh = aK
bG:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bg == 1) != 0 {
		goto bH
	}
bI:
	fj = m.G1
	if fj == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ft = m.G1
	if ft == 1 {
		f = Y
		g = S
		h = aa
		i = v
		j = ab
		k = J
		l = 11
		goto a
	}
	aL = ch
	goto aJ
bx:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(be)))
	eY = *(*int32)(unsafe.Add(a, uint32(be)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	L = eX
	bf = eZ
	ca = eY
	goto by
j:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = cg
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = L
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aJ
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	ch = 0
	goto i
bz:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bg = e6
	goto bA
bB:
	e8 = m.G0
	aH = e8 - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bf
	aI = aH + 12
	aJ = aH
	goto bC
bD:
	cc = 0
	m.StepsLeft = b - 1
	fa = Fn9803(m, L, aI, cc)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		cf = aI
		cg = cc
		goto j
	}
	aK = fa
	goto bE
bF:
	if !(0 <= aK) {
		fg = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
		bh = fg
		goto bG
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(L)+1)))
	if fd&4064 != 0 {
		goto bK
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cd = fe
bL:
	ff = *(*int32)(unsafe.Add(a, uint32(cd+aK<<2)))
	m.G0 = aJ + 16
	ch = ff
	goto i
bK:
	cd = L + 16
	goto bL
bH:
	m.StepsLeft = b - 1
	Fn9804(m, L, bh)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fi = m.G1
	if fi == ce {
		cf = bh
		cg = ce
		goto j
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	fv = Fn8301(m, aL, q)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		f = aL
		g = S
		h = aa
		i = v
		j = ab
		k = J
		l = 12
		goto a
	}
	aM = fv
	goto aL
aM:
	ci = fx
	goto aN
aP:
	m.StepsLeft = b - 1
	fA = Fn5862(m, c, 3930, q)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		f = bj
		g = aN
		h = aO
		i = T
		j = aP
		k = aQ
		l = 13
		goto a
	}
	cj = fA
	goto aQ
aR:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	if fD != 1 {
		s = T
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = fE
	goto aS
aT:
	m.StepsLeft = b - 1
	fG = Fn8301(m, aR, q)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = aR
		g = aN
		h = aO
		i = T
		j = aP
		k = aQ
		l = 14
		goto a
	}
	bk = fG
	goto aU
aV:
	bl = 0
	fK = m.G1
	if fK == 2 {
		goto bM
	}
	C = c
	ac = 3931
	aT = q
	ck = bl
bN:
	fT = m.G1
	if fT == 2 {
		goto bO
	}
	bm = bl
bP:
	f0 = m.G1
	if f0 == 0 {
		goto bQ
	}
	N = ck
	cm = bl
bR:
	f2 = m.G1
	if f2 == 0 {
		goto bS
	}
bT:
	f7 = m.G1
	cn = 0
	if base.B2i32(f7 == cn)|base.B2i32(bm == cn) != 0 {
		goto bU
	}
bV:
	f9 = m.G1
	if f9 == 0 {
		goto k
	}
l:
	ga = m.G1
	if ga == 0 {
		goto bW
	}
	bn = ac
bX:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bm == 1) != 0 {
		goto bY
	}
k:
	gd = m.G1
	if gd == 0 {
		goto bZ
	}
m:
	gn = m.G1
	if gn == 1 {
		f = x
		g = y
		h = z
		i = t
		j = A
		k = B
		l = 15
		goto a
	}
	goto aW
bM:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 16
	fO = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(aS)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	C = fP
	ac = fQ
	aT = fR
	ck = fS
	goto bN
n:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cq
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = C
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = N
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 16
	goto m
bO:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	bm = fZ
	goto bP
bQ:
	f1 = m.G0
	cl = f1 - 16
	m.G0 = cl
	N = cl
	cm = base.B2i32(C == 0)
	goto bR
bS:
	if cm != 0 {
		goto d
	}
	if C&3 != 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if f3&30 != 2 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(C+80)))
	if cs == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	f6 = Fn4284(m, cs)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto l
	}
d:
	goto bT
b0:
	f4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if f4 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f5 = Fn8244(m)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		goto d
	}
	goto l
bU:
	co = 1
	m.StepsLeft = b - 1
	Fn10556(m, C, ac, aT, co)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == co {
		cp = ac
		cq = 0
		goto n
	}
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = C
	bn = N + 4
	goto bX
bY:
	bo = 1
	m.StepsLeft = b - 1
	Fn10556(m, C, 4878, bn, bo)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == bo {
		cp = bn
		cq = bo
		goto n
	}
	goto k
bZ:
	m.G0 = N + 16
	goto m
aX:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	cr = gq
	goto aY
aZ:
	m.StepsLeft = b
	return s & 1
}
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bn, bo, bp, bq, br, v, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, b, K, aa, aM, S, r, s, L, aN, t, u, bD, bE, bF int32
	var bG, bH, bI, bJ, f, bK, bL, aO, T, U, bM, bN, aP, bO, bP, aQ int32
	var e, bQ, bR, aR, bS, ab, bT, bU, bV, N, aS, bW, O, bX, bY, bZ int32
	var b0, aT, d, b1, b2, V, b3, aU, b4, at, b5, b6, b7, b8, b9, ca int32
	var cb, A, cc, cd, ce, cf, cg, ch, ci, ac, cj, aV, au, aW, ck, cl int32
	var aX, cm, cn, aY, co, cp, cq, av, cr, cs, ct, cu, cv, aZ, cw, cx int32
	var cy, cz, cA, cB, cC, x, cD, cE, a0, cF, cG, ad, W, aw, X, cH int32
	var a1, a2, ae, af, cI, a3, cJ, cK, cL, a4, ag, cM, a5, a6, cN, cO int32
	var ax, a7, cP, a8, a9, ay, ah, cQ, cR, P, Q, C, D, cS, ba, B int32
	var Y, cT, cU, bb, bc, ai, aj, ak, cV, bd, cW, cX, cY, be, al, cZ int32
	var bf, bg, bh, bi, c0, c1, az, am, bj, bk, G, E, an, y, H, I int32
	var c2, c3, ao, aA, c4, c5, c6, aB, c7, bl, J, aC, aD, c8, F, c9 int32
	var da, db, R, dc, dd, de, ap, df, dg, dh, di, aq, dj, dk, bm, dl int32
	var Z, aE, aF, ar, aG, aH, aI, dm, dn, as, do, dp, dq, aJ, aK, aL int32
	var dr, ds, g, h, i, j, k, l, n, o, p, q, dt, du, dv, dw int32
	var dx, dy, w, dz, dA, dB int32
	z = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	b = l0
	K = l1
	aa = l2
	aM = z
	S = z
	r = z
	s = z
	L = z
	aN = z
	t = z
	u = z
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	f = z
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	T = aM
	U = aN
p:
	bM = m.G1
	if bM|T != 0 {
		goto q
	}
	e = K >> 1
r:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	ab = T
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	N = ab
v:
	aS = 1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	O = base.B2i32(N&aS == 0)
x:
	bX = m.G1
	if O|bX == 0 {
		d = N >> (uint(aS) % 32)
		goto y
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aT = L
A:
	d = aT
y:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	V = N
C:
	b3 = m.G1
	if V != 0 {
		goto D
	}
	aU = 1
E:
	if aU == 0 {
		P = V
		Q = O
		C = r
		D = s
		goto c
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	ad = V
	W = O
	aw = r
	X = s
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	ae = ad
	af = aw
K:
	cI = m.G1
	if af != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
	ag = ae
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	a8 = ag
	a9 = af
Q:
	ay = a8
	ah = a9
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	P = ay
	Q = W
	C = ah
	D = X
c:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	B = P
	Y = Q
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	ai = Y
	aj = C
	ak = D
X:
	cV = m.G1
	if ak != 0 {
		goto Y
	}
	bd = 1
Z:
	if bd != 0 {
		goto aa
	}
	al = aj
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	G = e
	E = ai
	an = al
	y = ak
	H = t
	I = u
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	ao = B
	aA = an
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	aB = G
ah:
	c7 = m.G1
	if c7 == 0 {
		goto ai
	}
	J = aB
	aC = ao
	aD = aA
aj:
	c8 = m.G1
	if c8 != 0 {
		goto ak
	}
	F = aC + E
al:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
	R = aD
an:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	ap = E
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
ar:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
	aq = J
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	Z = aq
	aE = F
	aF = ap
	ar = R
	aG = y
	aH = H
	aI = I
g:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	as = b
aw:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	aJ = as
	aK = Z
	aL = ar
h:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
b:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+24))
	by = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = bs
	K = bC
	aa = bt
	aM = bu
	S = bv
	r = bw
	s = bx
	L = by
	aN = bz
	t = bA
	u = bB
	goto l
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = q
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = p
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 44
	m.StepsLeft = c
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto n
o:
	bL = m.G0
	aO = bL - 16
	m.G0 = aO
	T = base.B2i32(K&1 == 0)
	U = aO
	goto p
q:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(f == aP) != 0 {
		goto aC
	}
	aQ = K
aD:
	e = aQ
	goto r
aC:
	m.StepsLeft = c - 1
	bO = Fn7322(m, K)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = b
		h = K
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 0
		goto a
	}
	aQ = bO
	goto aD
s:
	m.StepsLeft = c - 1
	bR = Fn7542(m, aa)
	a = m.M
	c = m.StepsLeft
	aR = 1
	bS = m.G1
	if bS == aR {
		g = b
		h = e
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = aR
		goto a
	}
	ab = bR
	goto t
u:
	m.StepsLeft = c - 1
	bU = Fn7383(m, ab, 511)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = b
		h = e
		i = ab
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 2
		goto a
	}
	N = bU
	goto v
w:
	O = S
	goto x
z:
	m.StepsLeft = c - 1
	bZ = Fn7322(m, N)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = b
		h = e
		i = N
		j = O
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 3
		goto a
	}
	aT = bZ
	goto A
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	V = base.B2i32(b2&1074288640 == 0)
	goto C
D:
	aU = b3
	goto E
F:
	at = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	A = b
aF:
	cc = m.G1
	if cc == 2 {
		goto aG
	}
	ac = at
aH:
	cj = m.G1
	if cj == 0 {
		goto aI
	}
	au = at
	aW = at
aJ:
	ck = m.G1
	if ck == 0 {
		goto aK
	}
aL:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(ac == aX) != 0 {
		goto aM
	}
d:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ac == 1) != 0 {
		goto aN
	}
aO:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ac == 2) != 0 {
		goto aP
	}
e:
	cB = m.G1
	if cB == 1 {
		g = b
		h = e
		i = V
		j = O
		k = r
		l = s
		n = d
		o = t
		p = u
		q = 4
		goto a
	}
	goto G
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	A = cb
	goto aF
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = av
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aZ
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = A
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aZ
	goto e
aG:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ac = ci
	goto aH
aI:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV&542720 == 0 {
		goto e
	}
	au = aV
	aW = base.B2i32(A == 0)
	goto aJ
aK:
	if aW != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	if au&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au & -16411
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn5102(m, A)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		av = 0
		goto f
	}
	goto d
aN:
	m.StepsLeft = c - 1
	Fn9471(m, A)
	a = m.M
	c = m.StepsLeft
	aY = 1
	co = m.G1
	if co == aY {
		av = aY
		goto f
	}
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn9472(m, A)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = 2
		goto f
	}
	goto e
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = base.B2i32(x&8192 == 0)
	if x&8192 == 0 {
		P = x
		Q = cD
		C = r
		D = s
		goto c
	}
	cE = base.B2i32(b == 0)
	if b == 0 {
		P = x
		Q = cE
		C = r
		D = s
		goto c
	}
	a0 = b & 3
	if a0 != 0 {
		P = x
		Q = a0
		C = r
		D = s
		goto c
	}
	cF = base.B2i32(x&1073745920 == 0)
	if x&1073745920 == 0 {
		P = x
		Q = cF
		C = r
		D = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ad = x
	W = cG
	aw = 1
	X = base.B2i32(uint32(x&532676608) < 12582912)
	goto I
J:
	if X != 0 {
		ay = ad
		ah = aw
		goto R
	}
	a1 = 127
	a2 = int32(uint32(ad)>>22) & a1
	ae = a2
	af = base.B2i32(a2 != a1)
	goto K
L:
	a3 = cI
	goto M
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	a4 = ae
aR:
	ag = a4
	goto O
aQ:
	m.StepsLeft = c - 1
	cK = Fn4484(m, b)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = b
		h = e
		i = ae
		j = W
		k = af
		l = X
		n = d
		o = t
		p = u
		q = 5
		goto a
	}
	a4 = cK
	goto aR
P:
	a5 = 0
	if ag < a5 {
		ax = a5
		goto i
	}
	a6 = ag & 16777215
	cN = *(*int32)(unsafe.Add(a, _consts[9]))
	if cN <= a6 {
		ax = 0
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[10])))
	ax = cO
i:
	a7 = ax + 12
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cP
	goto Q
S:
	m.StepsLeft = c - 1
	Fn9378(m, b, W, 0, ah)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = b
		h = e
		i = ay
		j = W
		k = ah
		l = X
		n = d
		o = t
		p = u
		q = 6
		goto a
	}
	goto T
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = ba
	Y = base.B2i32(e < 0-ba)
	goto V
W:
	if Y != 0 {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	if B <= e {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = 127
	bc = int32(uint32(cU)>>22) & bb
	ai = e >> 31 & B
	aj = bc
	ak = base.B2i32(bc != bb)
	goto X
Y:
	bd = cV
	goto Z
aa:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 7) != 0 {
		goto aS
	}
	be = aj
aT:
	al = be
	goto ab
aS:
	m.StepsLeft = c - 1
	cX = Fn4484(m, b)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = b
		h = e
		i = B
		j = ai
		k = aj
		l = ak
		n = d
		o = t
		p = u
		q = 7
		goto a
	}
	be = cX
	goto aT
ac:
	bf = e + ai
	bg = b + 16
	bh = 0
	if al < bh {
		az = bh
		goto j
	}
	bi = al & 16777215
	c0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if c0 <= bi {
		az = 0
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[10])))
	az = c1
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&8192 != 0 {
		bj = am & 3145728
		bk = *(*int32)(unsafe.Add(a, uint32(bg)))
		G = bk + bf
		E = bk
		an = am
		y = az
		H = bj
		I = base.B2i32(bj == 2097152)
		goto ad
	}
	aJ = b
	aK = bf + bg
	aL = am
	goto h
ae:
	if I != 0 {
		J = G
		aC = B
		aD = an
		goto aj
	}
	if H != 1048576 {
		aJ = b
		aK = G
		aL = an
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d)
	c3 = base.B2i32(d&128 == 0)
	if d&128 == 0 {
		goto b
	}
	ao = B + E
	aA = c3
	goto af
ag:
	m.StepsLeft = c - 1
	c5 = Fn4528(m, G, ao, y)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = b
		h = G
		i = ao
		j = E
		k = aA
		l = y
		n = d
		o = H
		p = I
		q = 8
		goto a
	}
	aB = c5
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(aB <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b))) = bl&-3145729 | 2097152
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bl | 3145728
	goto b
ak:
	F = aC
	goto al
am:
	m.StepsLeft = c - 1
	da = Fn8831(m, y, E, J, F)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = b
		h = J
		i = F
		j = E
		k = aD
		l = y
		n = d
		o = H
		p = I
		q = 9
		goto a
	}
	R = da
	goto an
ao:
	m.StepsLeft = c - 1
	dd = Fn4528(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = b
		h = J
		i = F
		j = E
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 10
		goto a
	}
	ap = dd
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d)
	goto ar
as:
	m.StepsLeft = c - 1
	dh = Fn4528(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = b
		h = J
		i = F
		j = ap
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 11
		goto a
	}
	aq = dh
	goto at
au:
	if aq <= 0 {
		goto aU
	}
	if d&128 != 0 {
		goto aV
	}
	bm = 0
aW:
	if bm != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl & -3145729
	goto b
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk | 3145728
	goto b
aV:
	bm = base.B2i32(aq == ap)
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	dn = *(*int32)(unsafe.Add(a, _consts[44]))
	as = dn
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn4959(m, as, 16860748, U)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = as
		h = Z
		i = aE
		j = aF
		k = ar
		l = aG
		n = d
		o = aH
		p = aI
		q = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL & -3145729
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	goto b
aB:
	m.G0 = U + 16
	m.StepsLeft = c
	return aa
}
func Fn9590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, dO, dP, dQ, dR, dS, I, dT, dU, dV, dW, dX, dY, ag, r, s int32
	var b9, ca, n, dZ, d0, d1, d2, d3, d4, d5, c, d6, d7, cb, ah, o int32
	var d8, cc, t, at, d9, cd, ce, cf, ea, J, ai, eb, cg, a5, ec, ed int32
	var ee, ef, eg, au, eh, ei, ej, ek, av, a6, a7, a8, el, em, en, eo int32
	var ep, eq, er, es, ch, ci, cj, et, eu, ck, ev, ew, ex, ey, ez, eA int32
	var eB, aw, eC, eD, eE, cl, eF, a9, eG, cm, cn, eH, K, eI, C, eJ int32
	var eK, eL, eM, co, eN, eO, ba, eP, cp, eQ, bb, eR, eS, cq, L, eT int32
	var eU, cr, eV, eW, cs, ct, bc, eX, eY, bd, be, N, eZ, e0, e1, e2 int32
	var e3, e4, cu, e5, e6, ax, bf, e7, e8, e9, fa, fb, fc, fd, fe, cv int32
	var ff, fg, cw, fh, fi, fj, fk, fl, fm, fn, cx, fo, fp, fq, cy, cz int32
	var fr, ay, fs, bg, ft, fu, fv, fw, fx, az, fy, fz, fA, fB, u, j int32
	var cA, cB, fC, fD, fE, fF, fG, fH, fI, bh, fJ, cC, O, D, fK, fL int32
	var bi, bj, P, fM, cD, cE, bk, cF, fN, bl, fO, bm, bn, fP, fQ, aA int32
	var aB, bo, aC, fR, cG, fS, fT, cH, Q, R, E, S, fU, cI, cJ, cK int32
	var cL, fV, fW, bp, fX, cM, fY, fZ, cN, cO, cP, cQ, cR, f0, f1, f2 int32
	var f3, f4, f5, aD, f6, f7, f8, cS, f9, bq, ga, T, aj, U, ak, gb int32
	var gc, aE, gd, cT, ge, gf, br, gg, aF, bs, bt, bu, gh, cU, gi, gj int32
	var gk, gl, gm, bv, gn, gp, gq, aG, bw, bx, gr, gs, gt, gu, gv, gw int32
	var gx, by, gy, cV, gz, gA, bz, gB, cW, gC, gD, cX, cY, gE, gF, gG int32
	var gH, gI, gJ, bA, gK, gL, gM, gN, gO, cZ, bB, v, w, gP, c0, p int32
	var aH, gQ, aI, gR, c1, gS, y, gT, gU, bC, gV, gW, gX, gY, gZ, aJ int32
	var g0, g1, g2, g3, aK, bD, bE, bF, g4, g5, g6, g7, g8, g9, ha, hb int32
	var c2, c3, c4, hc, hd, c5, he, hf, hg, hh, hi, hj, hk, aL, hl, hm int32
	var hn, c6, ho, bG, hp, c7, c8, hq, V, hr, F, hs, ht, hu, hv, c9 int32
	var hw, hx, bH, hy, da, hz, bI, hA, hB, db, W, hC, hD, dc, hE, hF int32
	var dd, de, bJ, hG, hH, bK, bL, X, hI, hJ, hK, hL, hM, hN, df, hO int32
	var hP, aM, bM, hQ, hR, hS, hT, hU, hV, hW, hX, dg, hY, hZ, dh, h0 int32
	var h1, h2, h3, h4, h5, h6, di, h7, h8, h9, dj, ia, aN, ib, bN, ic int32
	var id, ie, ig, ih, aO, ii, ij, ik, il, x, k, dk, dl, im, in, io int32
	var ip, iq, ir, is, bO, it, dm, Y, G, iu, iv, bP, bQ, Z, iw, dn int32
	var do, bR, dp, ix, bS, iy, bT, bU, iz, iA, aP, aQ, bV, aR, iB, dq int32
	var iC, iD, dr, aa, ab, H, ac, iE, ds, dt, du, dv, iF, iG, bW, iH int32
	var dw, iI, iJ, dx, dy, dz, dA, dB, iK, iL, iM, iN, iO, iP, aS, iQ int32
	var iR, iS, dC, iT, bX, iU, ad, bY, al, iV, dD, iW, iX, bZ, iY, iZ int32
	var aT, i0, i1, i2, b0, i3, z, am, l, i4, i5, i6, an, i7, ae, A int32
	var i8, i9, ja, ao, jb, jc, jd, aU, aV, je, jf, jg, aW, jh, dE, ji int32
	var jj, jk, b1, ap, b2, aq, jl, jm, jn, b3, jo, aX, b4, b5, jp, jq int32
	var jr, dF, dG, B, dH, aY, aZ, js, ar, a0, jt, ju, jv, a1, jw, dI int32
	var dJ, jx, jy, b6, a2, b7, a3, jz, jA, jB, dK, dL, a4, b8, dM, dN int32
	var jC, jD, q, jE, d, e, f, g, h, i, jF, jG, jH, jI, jJ, jK int32
	var af, jL, jM, jN int32
	as = 0
	dO = m.G1
	if dO == 2 {
		goto x
	}
	ag = l0
	r = l1
	s = l2
	b9 = as
	ca = as
	n = as
y:
	dZ = m.G1
	if dZ == 2 {
		goto z
	}
	c = as
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	ah = b9
	o = ca
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	t = ag
	at = ah
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	J = r
	ai = at
G:
	eb = m.G1
	cg = 0
	if base.B2i32(eb == cg)|base.B2i32(c == cg) != 0 {
		goto H
	}
	a9 = t
I:
	eG = m.G1
	if eG == 0 {
		goto J
	}
	be = a9
	N = s
K:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	ay = be
M:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	bq = J
O:
	ga = m.G1
	if ga == 0 {
		q = bq
		goto b
	}
	T = ay
	aj = bq
	U = N
	ak = ai
e:
	gb = m.G1
	if gb == 0 {
		goto P
	}
	aE = aj
Q:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	br = aE
S:
	gg = m.G1
	if gg == 0 {
		q = br
		goto b
	}
	aF = T
	bs = br
	bt = U
	bu = ak
T:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
V:
	gO = m.G1
	if gO == 0 {
		goto W
	}
	cZ = aF
	bB = bs
	v = bt
	w = bu
X:
	gP = m.G1
	if gP == 0 {
		goto Y
	}
	p = cZ
	aH = bB
Z:
	gQ = m.G1
	if gQ == 0 {
		goto aa
	}
	aI = aH
ab:
	gR = m.G1
	if gR == 0 {
		goto ac
	}
	y = aI
ad:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
af:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 5) != 0 {
		goto ag
	}
	bG = p
ah:
	hp = m.G1
	if hp == 0 {
		goto ai
	}
	bL = bG
	X = v
aj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 6) != 0 {
		goto ak
	}
	aN = bL
al:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(c == 7) != 0 {
		goto am
	}
	bX = y
an:
	iU = m.G1
	if iU == 0 {
		q = bX
		goto b
	}
	ad = aN
	bY = bX
	al = X
ao:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 8) != 0 {
		goto ap
	}
	bZ = bY
aq:
	iY = m.G1
	if iY == 0 {
		goto ar
	}
	aT = bZ
as:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c == 9) != 0 {
		goto at
	}
	b0 = aT
au:
	i3 = m.G1
	if i3 == 0 {
		q = b0
		goto b
	}
	z = ad
	am = b0
	l = al
f:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 10) != 0 {
		goto av
	}
	an = am
aw:
	i7 = m.G1
	if i7 == 0 {
		goto ax
	}
	ae = w
	A = n
ay:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(c == 11) != 0 {
		goto az
	}
	ao = an
aA:
	jb = m.G1
	if jb == 0 {
		goto aB
	}
	aU = z
	aV = ao
aC:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	aW = aU
aE:
	jh = m.G1
	if jh == 0 {
		goto aF
	}
	ap = aW
	b2 = aV
	aq = ae
aG:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 13) != 0 {
		goto aH
	}
	b3 = b2
aI:
	jo = m.G1
	if jo == 0 {
		dL = ap
		a4 = b3
		b8 = l
		dM = aq
		dN = A
		goto aJ
	}
	aX = ap
	b4 = b3
	b5 = aq
aK:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(c == 14) != 0 {
		goto aL
	}
	dF = aX
aM:
	dG = b4
	B = l
	dH = b5
	aY = A
	aZ = dF
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	ar = dG
	a0 = dH
aP:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(c == 15) != 0 {
		goto aQ
	}
	a1 = aZ
aR:
	jw = m.G1
	if jw == 0 {
		goto aS
	}
	a2 = a1
	b7 = ar
	a3 = a0
aT:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(c == 16) != 0 {
		goto aU
	}
	dK = b7
aV:
	dL = a2
	a4 = dK
	b8 = B
	dM = a3
	dN = aY
aJ:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 17) != 0 {
		goto aW
	}
aX:
	q = a4
b:
	jE = m.G1
	if jE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(I)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = dT
	r = dY
	s = dU
	b9 = dV
	ca = dW
	n = dX
	goto y
a:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = i
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = h
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 24
	m.StepsLeft = b
	return 0
z:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	c = d5
	goto A
B:
	d7 = m.G0
	cb = d7 - 16
	m.G0 = cb
	ah = ag - 1
	o = cb
	goto C
D:
	switch ah {
	case 0:
		cZ = ag
		bB = r
		v = s
		w = ah
		goto X
	case 1:
	default:
		aF = ag
		bs = r
		bt = s
		bu = ah
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	t = cc
	at = base.B2i32(cc == 0)
	goto E
F:
	if at != 0 {
		T = t
		aj = r
		U = s
		ak = at
		goto e
	}
	cd = t & 3
	if cd != 0 {
		T = t
		aj = r
		U = s
		ak = cd
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	cf = base.B2i32(ce&31 != 6)
	if ce&31 != 6 {
		T = t
		aj = r
		U = s
		ak = cf
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(r+4)))
	J = ea
	ai = cf
	goto G
H:
	a5 = 0
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	av = t
	a6 = s
	a7 = a5
	a8 = a5
a0:
	el = m.G1
	em = m.G1
	if em == 2 {
		goto a1
	}
	ch = a5
a2:
	if base.B2i32(el == 0)|base.B2i32(ch == 0) != 0 {
		goto a3
	}
	ck = av
a4:
	ev = m.G1
	if ev == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		d = t
		e = J
		f = s
		g = ai
		h = n
		i = 0
		goto a
	}
	a9 = cl
	goto I
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = eh
	a6 = ei
	a7 = ej
	a8 = ek
	goto a0
a6:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cj
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a8
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	cl = 0
	goto k
a1:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ch = es
	goto a2
a3:
	ci = 1
	cj = 0
	m.StepsLeft = b - 1
	et = Fn8656(m, av, a6, a7, a8, ci, cj)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == ci {
		goto a6
	}
	ck = et
	goto a4
a5:
	cl = ck
	goto k
J:
	cm = 0
	cn = base.B2i32(cm <= a9)
	if cn == cm {
		goto a7
	}
	eH = m.G0
	K = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(eH-16)+12)) = K
	eI = *(*int32)(unsafe.Add(a, uint32(K+8)))
	C = eI
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if eJ != 0 {
		goto a9
	}
ba:
	eL = *(*int32)(unsafe.Add(a, uint32(C+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM&2147418113 == 1717960705 {
		goto bb
	}
	co = C + 28
	eN = *(*int32)(unsafe.Add(a, uint32(K)))
	eO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(co) < uint32(eN+eO<<2) {
		C = co
		goto a8
	}
g:
	cs = K + 68
bc:
	ct = 2
	bc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if bc == 0 {
		bd = ct
		goto l
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if eX&126976 != 8192 {
		bd = ct
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	bd = eY
l:
	be = cn
	N = bd
	goto K
a7:
	q = 2
	goto b
m:
	cs = L - 8
	goto bc
h:
	eT = *(*int32)(unsafe.Add(a, uint32(K - -64)))
	if eT == L {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(L)))
	cr = 5
	if eU&cr != cr {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+1)))
	if eW&1 == 0 {
		goto m
	}
	goto g
bb:
	eS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(eS+4)))
	if cq == 0 {
		goto g
	}
	L = cq
	goto h
bd:
	ba = *(*int32)(unsafe.Add(a, uint32(C+16)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if eP&2 != 0 {
		L = ba
		goto h
	}
	cp = ba
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp-4)))
	bb = eQ & -4
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if eR&2 == 0 {
		cp = bb
		goto be
	}
	L = bb
	goto h
a9:
	eK = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if eK != 0 {
		goto bd
	}
	goto ba
L:
	e0 = m.G1
	if e0 == 2 {
		goto bf
	}
	ax = N
	bf = J
bg:
	e7 = m.G1
	e8 = m.G1
	if e8 == 2 {
		goto bh
	}
	cv = 0
bi:
	if base.B2i32(e7 == 0)|base.B2i32(cv == 0) != 0 {
		goto bj
	}
	cw = ax
bk:
	fh = m.G1
	if fh == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = 1
	fr = m.G1
	if fr == cz {
		d = be
		e = J
		f = N
		g = ai
		h = n
		i = cz
		goto a
	}
	ay = cy
	goto M
bf:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	ax = e5
	bf = e6
	goto bg
bm:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ax
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bf
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	cy = 0
	goto n
bh:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cv = fe
	goto bi
bj:
	m.StepsLeft = b - 1
	ff = Fn8637(m, ax, bf)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bm
	}
	cw = ff
	goto bk
bl:
	cy = cw
	goto n
N:
	bg = 0
	ft = m.G1
	if ft == 2 {
		goto bn
	}
	u = ay
	j = N
	cA = bg
	cB = bg
bo:
	fC = m.G1
	if fC == 2 {
		goto bp
	}
	bh = bg
bq:
	fJ = m.G1
	if fJ == 0 {
		goto br
	}
	O = cA
	D = cB
bs:
	fK = m.G1
	if fK == 0 {
		goto bt
	}
	aA = u
	aB = j
	bo = O
	aC = D
bu:
	fR = m.G1
	cG = 0
	if base.B2i32(fR == cG)|base.B2i32(bh == cG) != 0 {
		goto bv
	}
	cH = bo
bw:
	Q = aA
	R = aB
	E = cH
	S = aC
c:
	fU = m.G1
	if fU == 0 {
		goto bx
	}
	cI = Q
	cJ = R
	cK = E
	cL = S
by:
	fV = m.G1
	if fV == 0 {
		goto bz
	}
	bp = cI
bA:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(bh == 1) != 0 {
		goto bB
	}
bC:
	fZ = m.G1
	if fZ == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f9 = m.G1
	if f9 == 1 {
		d = ay
		e = J
		f = N
		g = ai
		h = n
		i = 2
		goto a
	}
	bq = cS
	goto O
bn:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(az)))
	fz = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(az)+4))
	u = fy
	j = fB
	cA = fz
	cB = fA
	goto bo
p:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cR
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cQ
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	cS = 0
	goto o
bp:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bh = fI
	goto bq
br:
	cC = 2
	O = cC
	D = base.B2i32(j == cC)
	goto bs
bt:
	if D != 0 {
		Q = u
		R = j
		E = O
		S = D
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if fL == 0 {
		cI = u
		cJ = j
		cK = O
		cL = D
		goto by
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if bi <= u {
		Q = u
		R = j
		E = O
		S = D
		goto c
	}
	if u < 0 {
		goto bE
	}
	P = u
bF:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fM&32 == 0 {
		goto bG
	}
	cF = 2
	fN = *(*int32)(unsafe.Add(a, uint32(j+44)))
	bl = *(*int32)(unsafe.Add(a, uint32(fN+P<<(uint(cF)%32))))
	if bl == -1 {
		Q = P
		R = j
		E = cF
		S = bl
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j+48)))
	bm = bl
	bn = fO
bH:
	fP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bn+P<<2)))
	aA = fQ - bm
	aB = fP
	bo = bn
	aC = bm
	goto bu
bE:
	bj = u + bi
	if bj <= 0 {
		Q = bj
		R = j
		E = O
		S = D
		goto c
	}
	P = bj
	goto bF
bG:
	cD = 2
	cE = j + 36
	bk = *(*int32)(unsafe.Add(a, uint32(cE+P<<(uint(cD)%32))))
	if bk == -1 {
		Q = P
		R = j
		E = cD
		S = bk
		goto c
	}
	bm = bk
	bn = cE + bi<<2
	goto bH
bv:
	m.StepsLeft = b - 1
	fS = Fn9504(m, aB, aC, aA)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cN = aA
		cO = aB
		cP = bo
		cQ = aC
		cR = 0
		goto p
	}
	cH = fS
	goto bw
bx:
	cS = E
	goto o
bz:
	fW = *(*int32)(unsafe.Add(a, _consts[72]))
	bp = fW
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4959(m, bp, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fY = m.G1
	if fY == cM {
		cN = bp
		cO = cJ
		cP = cK
		cQ = cL
		cR = cM
		goto p
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gc = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aE = gc
	goto Q
R:
	cT = 1
	m.StepsLeft = b - 1
	ge = Fn9510(m, U, T, aE, cT)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == cT {
		d = T
		e = aE
		f = U
		g = ak
		h = n
		i = 3
		goto a
	}
	br = ge
	goto S
U:
	cU = 2
	gi = m.G1
	if gi == cU {
		goto bI
	}
	aG = aF
	bw = 1
	bx = cU
bJ:
	gr = m.G1
	if gr == 2 {
		goto bK
	}
	by = 0
bL:
	gy = m.G1
	cV = 0
	if base.B2i32(gy == cV)|base.B2i32(by == cV) != 0 {
		goto bM
	}
	bz = aG
bN:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(by == 1) != 0 {
		goto bO
	}
bP:
	gD = m.G1
	if gD == 0 {
		goto bQ
	}
bR:
	gN = m.G1
	if gN == 1 {
		d = aF
		e = bs
		f = bt
		g = bu
		h = n
		i = 4
		goto a
	}
	goto V
bI:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 12
	gm = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(bv)))
	gp = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aG = gn
	bw = gp
	bx = gq
	goto bJ
q:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = cY
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cX
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bx
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 12
	goto bR
bK:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	by = gx
	goto bL
bM:
	m.StepsLeft = b - 1
	gz = Fn10703(m, aG, bw, bx)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		cX = aG
		cY = 0
		goto q
	}
	bz = gz
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5130(m, bz)
	a = m.M
	b = m.StepsLeft
	cW = 1
	gC = m.G1
	if gC == cW {
		cX = bz
		cY = cW
		goto q
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	p = c0
	aH = base.B2i32(c0&1 == 0)
	goto Z
aa:
	if aH == 0 {
		dG = aH
		B = v
		dH = w
		aY = n
		aZ = p >> 1
		goto aN
	}
	aI = base.B2i32(p == 0)
	goto ab
ac:
	if aI != 0 {
		z = p
		am = aI
		l = v
		goto f
	}
	c1 = p & 2
	if c1 != 0 {
		z = p
		am = c1
		l = v
		goto f
	}
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	y = gS&31 - 5
	goto ad
ae:
	switch y {
	case 0:
		ad = p
		bY = y
		al = v
		goto ao
	case 1:
	default:
		z = p
		am = y
		l = v
		goto f
	}
	goto af
ag:
	bC = 0
	gV = m.G1
	if gV == 2 {
		goto bS
	}
	aK = p
	bD = v
	bE = bC
	bF = bC
bT:
	g4 = m.G1
	g5 = m.G1
	if g5 == 2 {
		goto bU
	}
	c2 = bC
bV:
	if base.B2i32(g4 == 0)|base.B2i32(c2 == 0) != 0 {
		goto bW
	}
	c5 = aK
bX:
	he = m.G1
	if he == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ho = m.G1
	if ho == 1 {
		d = p
		e = y
		f = v
		g = w
		h = n
		i = 5
		goto a
	}
	bG = c6
	goto ah
bS:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 16
	gZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = g0
	bD = g1
	bE = g2
	bF = g3
	goto bT
bZ:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = c4
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bF
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	c6 = 0
	goto r
bU:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	c2 = hb
	goto bV
bW:
	c3 = 1
	c4 = 0
	m.StepsLeft = b - 1
	hc = Fn8656(m, aK, bD, bE, bF, c3, c4)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == c3 {
		goto bZ
	}
	c5 = hc
	goto bX
bY:
	c6 = c5
	goto r
ai:
	c7 = 0
	c8 = base.B2i32(c7 <= bG)
	if c8 == c7 {
		goto b0
	}
	hq = m.G0
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(hq-16)+12)) = V
	hr = *(*int32)(unsafe.Add(a, uint32(V+8)))
	F = hr
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(F)))
	if hs != 0 {
		goto b2
	}
b3:
	hu = *(*int32)(unsafe.Add(a, uint32(F+16)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if hv&2147418113 == 1717960705 {
		goto b4
	}
	c9 = F + 28
	hw = *(*int32)(unsafe.Add(a, uint32(V)))
	hx = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if uint32(c9) < uint32(hw+hx<<2) {
		F = c9
		goto b1
	}
i:
	dd = V + 68
b5:
	de = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if bJ == 0 {
		bK = de
		goto s
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if hG&126976 != 8192 {
		bK = de
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bK = hH
s:
	bL = c8
	X = bK
	goto aj
b0:
	q = 2
	goto b
t:
	dd = W - 8
	goto b5
j:
	hC = *(*int32)(unsafe.Add(a, uint32(V - -64)))
	if hC == W {
		goto i
	}
	hD = *(*int32)(unsafe.Add(a, uint32(W)))
	dc = 5
	if hD&dc != dc {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(W+4)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+1)))
	if hF&1 == 0 {
		goto t
	}
	goto i
b4:
	hB = *(*int32)(unsafe.Add(a, uint32(F+8)))
	db = *(*int32)(unsafe.Add(a, uint32(hB+4)))
	if db == 0 {
		goto i
	}
	W = db
	goto j
b6:
	bH = *(*int32)(unsafe.Add(a, uint32(F+16)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if hy&2 != 0 {
		W = bH
		goto j
	}
	da = bH
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(da-4)))
	bI = hz & -4
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if hA&2 == 0 {
		da = bI
		goto b7
	}
	W = bI
	goto j
b2:
	ht = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if ht != 0 {
		goto b6
	}
	goto b3
ak:
	hJ = m.G1
	if hJ == 2 {
		goto b8
	}
	aM = X
	bM = 1
b9:
	hQ = m.G1
	hR = m.G1
	if hR == 2 {
		goto ca
	}
	dg = 0
cb:
	if base.B2i32(hQ == 0)|base.B2i32(dg == 0) != 0 {
		goto cc
	}
	dh = aM
cd:
	h0 = m.G1
	if h0 == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ia = m.G1
	if ia == 1 {
		d = bL
		e = y
		f = X
		g = w
		h = n
		i = 6
		goto a
	}
	aN = dj
	goto al
b8:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 8
	hN = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(df)))
	hP = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aM = hO
	bM = hP
	goto b9
cf:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aM
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = bM
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 8
	dj = 0
	goto u
ca:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dg = hX
	goto cb
cc:
	m.StepsLeft = b - 1
	hY = Fn8637(m, aM, bM)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		goto cf
	}
	dh = hY
	goto cd
ce:
	dj = dh
	goto u
am:
	bN = 0
	ic = m.G1
	if ic == 2 {
		goto cg
	}
	x = aN
	k = X
	dk = bN
	dl = bN
ch:
	im = m.G1
	if im == 2 {
		goto ci
	}
	bO = bN
cj:
	it = m.G1
	if it == 0 {
		goto ck
	}
	Y = dk
	G = dl
cl:
	iu = m.G1
	if iu == 0 {
		goto cm
	}
	aP = x
	aQ = k
	bV = Y
	aR = G
cn:
	iB = m.G1
	dq = 0
	if base.B2i32(iB == dq)|base.B2i32(bO == dq) != 0 {
		goto co
	}
	dr = bV
cp:
	aa = aP
	ab = aQ
	H = dr
	ac = aR
d:
	iE = m.G1
	if iE == 0 {
		goto cq
	}
	ds = aa
	dt = ab
	du = H
	dv = ac
cr:
	iF = m.G1
	if iF == 0 {
		goto cs
	}
	bW = ds
ct:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bO == 1) != 0 {
		goto cu
	}
cv:
	iJ = m.G1
	if iJ == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iT = m.G1
	if iT == 1 {
		d = aN
		e = y
		f = X
		g = w
		h = n
		i = 7
		goto a
	}
	bX = dC
	goto an
cg:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 16
	ih = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(aO)))
	ij = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	il = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	x = ii
	k = il
	dk = ij
	dl = ik
	goto ch
w:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = dB
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = dx
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dA
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 16
	dC = 0
	goto v
ci:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bO = is
	goto cj
ck:
	dm = 2
	Y = dm
	G = base.B2i32(k == dm)
	goto cl
cm:
	if G != 0 {
		aa = x
		ab = k
		H = Y
		ac = G
		goto d
	}
	iv = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if iv == 0 {
		ds = x
		dt = k
		du = Y
		dv = G
		goto cr
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if bP <= x {
		aa = x
		ab = k
		H = Y
		ac = G
		goto d
	}
	if x < 0 {
		goto cx
	}
	Z = x
cy:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if iw&32 == 0 {
		goto cz
	}
	dp = 2
	ix = *(*int32)(unsafe.Add(a, uint32(k+44)))
	bS = *(*int32)(unsafe.Add(a, uint32(ix+Z<<(uint(dp)%32))))
	if bS == -1 {
		aa = Z
		ab = k
		H = dp
		ac = bS
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(k+48)))
	bT = bS
	bU = iy
cA:
	iz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	iA = *(*int32)(unsafe.Add(a, uint32(bU+Z<<2)))
	aP = iA - bT
	aQ = iz
	bV = bU
	aR = bT
	goto cn
cx:
	bQ = x + bP
	if bQ <= 0 {
		aa = bQ
		ab = k
		H = Y
		ac = G
		goto d
	}
	Z = bQ
	goto cy
cz:
	dn = 2
	do = k + 36
	bR = *(*int32)(unsafe.Add(a, uint32(do+Z<<(uint(dn)%32))))
	if bR == -1 {
		aa = Z
		ab = k
		H = dn
		ac = bR
		goto d
	}
	bT = bR
	bU = do + bP<<2
	goto cA
co:
	m.StepsLeft = b - 1
	iC = Fn9504(m, aQ, aR, aP)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		dx = aP
		dy = aQ
		dz = bV
		dA = aR
		dB = 0
		goto w
	}
	dr = iC
	goto cp
cq:
	dC = H
	goto v
cs:
	iG = *(*int32)(unsafe.Add(a, _consts[72]))
	bW = iG
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4959(m, bW, 16910744, 0)
	a = m.M
	b = m.StepsLeft
	dw = 1
	iI = m.G1
	if iI == dw {
		dx = bW
		dy = dt
		dz = du
		dA = dv
		dB = dw
		goto w
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dD = 0
	m.StepsLeft = b - 1
	iW = Fn9551(m, al, ad, dD, dD)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		d = ad
		e = bY
		f = al
		g = w
		h = n
		i = 8
		goto a
	}
	bZ = iW
	goto aq
ar:
	if bZ != -1 {
		iZ = *(*int32)(unsafe.Add(a, _consts[46]))
		aT = iZ
		goto as
	}
	q = 2
	goto b
at:
	m.StepsLeft = b - 1
	i1 = Fn9425(m, aT, ad)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		d = ad
		e = aT
		f = al
		g = w
		h = n
		i = 9
		goto a
	}
	b0 = i1
	goto au
av:
	m.StepsLeft = b - 1
	i5 = Fn9477(m, l, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		d = z
		e = am
		f = l
		g = w
		h = n
		i = 10
		goto a
	}
	an = i5
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	ae = o + 8
	A = o + 4
	goto ay
az:
	m.StepsLeft = b - 1
	i9 = Fn8471(m, z, ae, A, an, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		d = z
		e = an
		f = l
		g = ae
		h = A
		i = 11
		goto a
	}
	ao = i9
	goto aA
aB:
	switch ao {
	case 0:
		aX = z
		b4 = ao
		b5 = ae
		goto aK
	default:
	case 2:
		q = ao
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jd
	aU = o + 12
	aV = jc
	goto aC
aD:
	m.StepsLeft = b - 1
	jf = Fn9506(m, l, aV, aU)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		d = aU
		e = aV
		f = l
		g = ae
		h = A
		i = 12
		goto a
	}
	aW = jf
	goto aE
aF:
	if aW == 0 {
		goto cB
	}
	dE = l + 16
	ji = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if jj&32 != 0 {
		goto cC
	}
	b1 = dE
cD:
	ap = aW - b1
	b2 = b1
	aq = ji
	goto aG
cB:
	q = 2
	goto b
cC:
	jk = *(*int32)(unsafe.Add(a, uint32(dE)))
	b1 = jk
	goto cD
aH:
	m.StepsLeft = b - 1
	jm = Fn9505(m, l, ap, aq)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		d = ap
		e = b2
		f = l
		g = aq
		h = A
		i = 13
		goto a
	}
	b3 = jm
	goto aI
aL:
	m.StepsLeft = b - 1
	jq = Fn7322(m, aX)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		d = aX
		e = b4
		f = l
		g = b5
		h = A
		i = 14
		goto a
	}
	dF = jq
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	ar = 2
	a0 = o + 12
	goto aP
aQ:
	m.StepsLeft = b - 1
	ju = Fn9506(m, B, aZ, a0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		d = aZ
		e = ar
		f = B
		g = a0
		h = aY
		i = 15
		goto a
	}
	a1 = ju
	goto aR
aS:
	if a1 == 0 {
		q = ar
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if dI == 0 {
		q = ar
		goto b
	}
	dJ = B + 16
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if jx&32 != 0 {
		goto cE
	}
	b6 = dJ
cF:
	a2 = a1 - b6
	b7 = b6
	a3 = dI
	goto aT
cE:
	jy = *(*int32)(unsafe.Add(a, uint32(dJ)))
	b6 = jy
	goto cF
aU:
	m.StepsLeft = b - 1
	jA = Fn9505(m, B, a2, a3)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		d = a2
		e = b7
		f = B
		g = a3
		h = aY
		i = 16
		goto a
	}
	dK = jA
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9485(m, a4, b8)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		d = dL
		e = a4
		f = b8
		g = dM
		h = dN
		i = 17
		goto a
	}
	goto aX
aY:
	m.G0 = o + 16
	m.StepsLeft = b
	return q
}
func Fn9797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, dg, dh, di, dj, dk, k, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, d, g, c, bE, bF, aE, bG, V, u, h, i, dw, dx, dy int32
	var dz, dA, dB, dC, p, dD, dE, bH, bI, ah, aF, dF, bJ, a4, dG, bK int32
	var bL, W, l, e, dH, aG, aH, aI, dI, bM, dJ, bN, dK, dL, dM, bO int32
	var q, dN, ai, dO, Q, a5, bP, a6, bQ, bR, bS, bT, bU, X, bV, bW int32
	var bX, R, a7, bY, a8, bZ, b0, b1, b2, b3, Y, b4, b5, b6, b7, dP int32
	var a9, f, dQ, S, b8, dR, dS, b9, ba, dT, ca, aJ, dU, aK, dV, cb int32
	var aj, Z, cc, dW, dX, K, dY, bb, dZ, L, d0, cd, ce, cf, aL, aM int32
	var bc, bd, be, d1, bf, d2, d3, d4, d5, d6, bg, d7, d8, d9, aN, bh int32
	var bi, ea, eb, ec, ed, ee, ef, eg, bj, eh, cg, ei, ej, bk, ek, ch int32
	var el, em, ci, cj, en, eo, ep, eq, er, es, bl, et, eu, ev, ck, ew int32
	var ex, ak, r, s, ey, ez, N, eA, cl, cm, eB, eC, cn, bm, co, eD int32
	var cp, cq, eE, cr, cs, T, aO, bn, U, eF, eG, aP, ct, bo, cu, cv int32
	var cw, cx, cy, aa, cz, cA, cB, eH, aQ, O, bp, eI, eJ, eK, aR, cC int32
	var eL, bq, ab, ac, eM, cD, eN, eO, eP, eQ, eR, cE, eS, eT, al, cF int32
	var eU, eV, eW, eX, eY, eZ, e0, cG, e1, e2, br, e3, cH, e4, e5, cI int32
	var e6, e7, e8, e9, fa, fb, fc, cJ, fd, fe, ff, cK, fg, aS, fh, fi int32
	var fj, aT, fk, fl, fm, fn, j, n, P, v, w, x, fo, aU, fp, cL int32
	var cM, aV, aW, cN, ad, cO, aX, fq, bs, fr, fs, cP, aY, ae, ft, bt int32
	var bu, fu, fv, aZ, fw, cQ, bv, cR, cS, bw, bx, by, bz, bA, bB, fx int32
	var fy, fz, cT, cU, af, cV, bC, cW, cX, cY, cZ, c0, ag, c1, c2, c3 int32
	var c4, am, an, ao, ap, aq, ar, as, at, au, fA, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, fB, fC, fD, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, fE, fF, bD, fG, fH, fI, y, z, A, B, C, D, E, F int32
	var G, H, I, J, fJ, fK, fL, fM, fN, fO, o, fP, fQ, fR int32
	var a0, a1, a2, a3 int64
	t = 0
	dg = m.G1
	if dg == 2 {
		goto q
	}
	d = l0
	g = l1
	c = l2
	bE = t
	bF = t
	aE = t
	bG = t
	V = t
	u = t
	h = t
	i = t
r:
	dw = m.G1
	if dw == 2 {
		goto s
	}
	p = t
t:
	dD = m.G1
	if dD == 0 {
		goto u
	}
	W = bE
	l = bF
	e = bG
v:
	dH = m.G1
	if dH == 0 {
		goto w
	}
	aH = W
	aI = aE
x:
	dI = m.G1
	if aH != 0 {
		goto y
	}
	bM = 1
z:
	if bM != 0 {
		goto A
	}
	q = aI
B:
	dN = m.G1
	if dN != 0 {
		goto C
	}
	ai = q & 1040384
D:
	dO = m.G1
	if dO == 0 {
		goto E
	}
	a9 = ai
	f = V
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	bc = a9
	bd = l
	be = u
H:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(p == 1) != 0 {
		goto I
	}
J:
	ex = m.G1
	if ex == 0 {
		goto K
	}
	ak = bc
	r = bd
	s = be
c:
	ey = m.G1
	if ey == 0 {
		goto L
	}
	cr = ak
	cs = q
M:
	T = cr
	aO = r
	bn = cs
	U = s
N:
	eF = m.G1
	if eF == 0 {
		goto O
	}
	aQ = d
	O = g
	bp = bn
P:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(p == 2) != 0 {
		goto Q
	}
R:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	bq = aQ
	ab = aO
	ac = bp
T:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(p == 3) != 0 {
		goto U
	}
	aS = bq
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(p == 4) != 0 {
		goto W
	}
	aT = aS
X:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
Z:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(p == 5) != 0 {
		goto aa
	}
ab:
	fn = m.G1
	if fn == 0 {
		goto ac
	}
	j = aT
	n = O
	P = T
	v = ab
	w = ac
	x = U
b:
	fo = m.G1
	if fo == 0 {
		goto ad
	}
	aU = P
ae:
	fp = m.G1
	if fp == 0 {
		goto af
	}
	cL = v
	cM = x
	aV = h
	aW = i
ag:
	cN = aU
	ad = cL
	cO = w
	aX = cM
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = m.G1
	if fq == 0 {
		goto ai
	}
	aY = cN
	ae = cO
aj:
	ft = m.G1
	if ft == 0 {
		goto ak
	}
	bu = aY
al:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(p == 6) != 0 {
		goto am
	}
an:
	aZ = bu
h:
	fw = m.G1
	if fw == 0 {
		goto ao
	}
	cR = ad
	cS = aX
ap:
	bw = aZ
	bx = cR
	by = ae
	bz = cS
	bA = aV
	bB = aW
aq:
	fx = m.G1
	if fx == 0 {
		goto ar
	}
	c4 = j
as:
	am = c4
	an = n
	ao = bw
	ap = bx
	aq = by
	ar = f
	as = bz
	at = bA
	au = bB
d:
	fA = m.G1
	if fA == 0 {
		goto at
	}
	av = am
	aw = an
	ax = ao
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = at
	aD = au
f:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(p == 7) != 0 {
		goto au
	}
av:
	fD = m.G1
	if fD == 0 {
		goto aw
	}
	c5 = av
	c6 = aw
	c7 = c
	c8 = ax
	c9 = ay
	da = az
	db = e
	dc = aA
	dd = aB
	de = aC
	df = aD
ax:
	fE = m.G1
	if fE == 0 {
		goto ay
	}
	bD = c5
az:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(p == 8) != 0 {
		goto aA
	}
aB:
	fI = m.G1
	if fI == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 44
	dk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	do = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+36))
	du = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = dl
	g = dv
	c = dm
	bE = dn
	bF = do
	aE = dp
	bG = dq
	V = dr
	u = ds
	h = dt
	i = du
	goto r
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = J
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = I
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 44
	m.StepsLeft = b
	return 0
s:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	p = dC
	goto t
u:
	dE = m.G0
	bH = dE - 32
	m.G0 = bH
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	ah = c + 4
e:
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aF == 0 {
		goto aD
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if dF&8220 != 0 {
		goto aE
	}
	bK = aF
aF:
	bL = bK
aG:
	W = base.B2i32(c == 0)
	l = bL
	e = bH
	goto v
i:
	switch c {
	case 0:
		ah = 20116356
		goto e
	default:
	case 2:
		goto aH
	case 6:
		goto aI
	}
	if c&1 != 0 {
		goto aJ
	}
	bI = 20117852
aK:
	ah = bI
	goto e
aI:
	ah = 20116352
	goto e
aH:
	ah = 20116348
	goto e
aJ:
	bI = 20116284
	goto aK
aD:
	bL = 0
	goto aG
aE:
	bJ = aF
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if dG&8220 != 0 {
		bJ = a4
		goto aL
	}
	bK = a4
	goto aF
w:
	if W != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	if c&3 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&2048 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aG
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aH = base.B2i32(aG&16415 != 16389)
	aI = aG
	goto x
y:
	bM = dI
	goto z
A:
	dJ = m.G1
	bN = 0
	if base.B2i32(dJ == bN)|base.B2i32(p == bN) != 0 {
		goto aM
	}
aN:
	dL = m.G1
	if dL != 0 {
		goto aO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = dM
aP:
	q = bO
	goto B
aM:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		y = d
		z = g
		A = c
		B = aH
		C = l
		D = aI
		E = e
		F = V
		G = u
		H = h
		I = i
		J = 0
		goto a
	}
	goto aN
aO:
	bO = aI
	goto aP
C:
	ai = aH
	goto D
E:
	if ai == 0 {
		goto aQ
	}
	R = int32(uint32(q)>>13) & 127
	if d != 0 {
		b7 = R
		goto j
	}
	a7 = c + 16
	if R == 0 {
		goto k
	}
	bY = R & 7
	if bY == 0 {
		goto aR
	}
	a8 = a7
	bZ = bY
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 2
	b0 = a8 + 4
	b1 = bZ - 1
	if b1 != 0 {
		a8 = b0
		bZ = b1
		goto aS
	}
	b2 = b0
	b3 = R & -8
aT:
	if uint32(R) < 8 {
		goto k
	}
	Y = b2
	b4 = b3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(Y))) = a1
	*(*int64)(unsafe.Add(a, uint32(Y+24))) = a1
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = a1
	b5 = 8
	*(*int64)(unsafe.Add(a, uint32(Y+b5))) = a1
	b6 = b4 - b5
	if b6 != 0 {
		Y = Y + 32
		b4 = b6
		goto aU
	}
k:
	am = a7
	an = g
	ao = ai
	ap = l
	aq = q
	ar = R
	as = u
	at = h
	au = i
	goto d
j:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l+94))))
	a9 = dP & 32
	f = b7
	goto F
aQ:
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d != 0 {
		b7 = Q
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if Q == 0 {
		goto l
	}
	bP = Q & 7
	if bP == 0 {
		goto aV
	}
	a6 = a5
	bQ = bP
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 2
	bR = a6 + 4
	bS = bQ - 1
	if bS != 0 {
		a6 = bR
		bQ = bS
		goto aW
	}
	bT = bR
	bU = Q & -8
aX:
	if uint32(Q) < 8 {
		goto l
	}
	X = bT
	bV = bU
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(X))) = a0
	*(*int64)(unsafe.Add(a, uint32(X+24))) = a0
	*(*int64)(unsafe.Add(a, uint32(X+16))) = a0
	bW = 8
	*(*int64)(unsafe.Add(a, uint32(X+bW))) = a0
	bX = bV - bW
	if bX != 0 {
		X = X + 32
		bV = bX
		goto aY
	}
l:
	am = a5
	an = g
	ao = ai
	ap = l
	aq = q
	ar = Q
	as = u
	at = h
	au = i
	goto d
aV:
	bT = a5
	bU = Q
	goto aX
aR:
	b2 = a7
	b3 = R
	goto aT
G:
	if a9 == 0 {
		goto aZ
	}
	aK = l
a0:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	if dV&1 != 0 {
		goto a1
	}
	cb = 96
a2:
	aj = *(*int32)(unsafe.Add(a, uint32(aK+cb)))
	Z = base.B2i32(aj == 2)
	if aj == 2 {
		ak = aj
		r = aK
		s = Z
		goto c
	}
	cc = aj + 20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if dW&1 == 0 {
		goto a3
	}
	K = cc
a4:
	dY = base.B2i32(K == 0)
	if K == 0 {
		ak = dY
		r = K
		s = Z
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K+8)))
	switch bb {
	case 0:
		j = d
		n = g
		P = bb
		v = K
		w = q
		x = Z
		goto b
	default:
	case 2:
		ak = bb
		r = K
		s = Z
		goto c
	}
	dZ = base.B2i32(1 < d)
	if 1 < d {
		aL = dZ
		aM = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	d0 = base.B2i32(L == 0)
	if L == 0 {
		aL = d0
		aM = L
		goto g
	}
	cd = L & 3
	if cd != 0 {
		aL = cd
		aM = L
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	cf = base.B2i32(ce&31 == 8)
	if ce&31 == 8 {
		T = cf
		aO = L
		bn = q
		U = Z
		goto N
	}
	aL = cf
	aM = L
g:
	bc = aL
	bd = aM
	be = Z
	goto H
aZ:
	S = l
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	dR = base.B2i32(b8&8223 != 8194)
	if b8&8223 != 8194 {
		ak = dR
		r = S
		s = u
		goto c
	}
	if S == 0 {
		goto a6
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if dS&8220 != 0 {
		goto a7
	}
	ca = S
a8:
	aJ = ca
a9:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+94))))
	if dU&32 == 0 {
		S = aJ
		goto a5
	}
	aK = aJ
	goto a0
a6:
	aJ = 0
	goto a9
a7:
	b9 = S
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b9+20)))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if dT&8220 != 0 {
		b9 = ba
		goto ba
	}
	ca = ba
	goto a8
a1:
	cb = 104
	goto a2
a3:
	dX = *(*int32)(unsafe.Add(a, uint32(cc)))
	K = dX
	goto a4
I:
	bf = 0
	d2 = m.G1
	if d2 == 2 {
		goto bb
	}
	aN = d
	bh = bf
	bi = bf
bc:
	ea = m.G1
	if ea == 2 {
		goto bd
	}
	bj = bf
be:
	eh = m.G1
	cg = 0
	if base.B2i32(eh == cg)|base.B2i32(bj == cg) != 0 {
		goto bf
	}
	bk = aN
bg:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(bj == 1) != 0 {
		goto bh
	}
bi:
	em = m.G1
	if em == 0 {
		goto bj
	}
bk:
	ck = 1
	ew = m.G1
	if ew == ck {
		y = d
		z = g
		A = c
		B = bc
		C = bd
		D = q
		E = e
		F = f
		G = be
		H = h
		I = i
		J = ck
		goto a
	}
	goto J
bb:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	aN = d7
	bh = d8
	bi = d9
	goto bc
m:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = cj
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ci
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bi
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	goto bk
bd:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bj = eg
	goto be
bf:
	m.StepsLeft = b - 1
	ei = Fn10703(m, aN, bh, bi)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		ci = aN
		cj = 0
		goto m
	}
	bk = ei
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5130(m, bk)
	a = m.M
	b = m.StepsLeft
	ch = 1
	el = m.G1
	if el == ch {
		ci = bk
		cj = ch
		goto m
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ez = base.B2i32(1 < d)
	if 1 < d {
		j = d
		n = g
		P = ez
		v = r
		w = q
		x = s
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	eA = base.B2i32(N == 0)
	if N == 0 {
		j = d
		n = g
		P = eA
		v = r
		w = N
		x = s
		goto b
	}
	cl = N & 3
	if cl != 0 {
		j = d
		n = g
		P = cl
		v = r
		w = N
		x = s
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	eB = base.B2i32(cm&31 != 8)
	if cm&31 != 8 {
		j = d
		n = g
		P = eB
		v = r
		w = N
		x = s
		goto b
	}
	eC = m.G0
	cn = 16
	bm = eC - cn
	m.G0 = bm
	m.StepsLeft = b - 1
	co = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = co
	eD = *(*int32)(unsafe.Add(a, uint32(co+8)))
	m.StepsLeft = b - 1
	cp = Fn10683(m, eD)
	a = m.M
	b = m.StepsLeft
	m.G0 = bm + cn
	cq = base.B2i32(cp == 0)
	if cp == 0 {
		j = d
		n = g
		P = cq
		v = r
		w = N
		x = s
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = cq
	cs = eE
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	if bn&1040384 != 0 {
		goto bl
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aP = eG
bm:
	if f == 0 {
		goto n
	}
	ct = f & 7
	if ct == 0 {
		goto bn
	}
	bo = aP
	cu = ct
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 2
	cv = bo + 4
	cw = cu - 1
	if cw != 0 {
		bo = cv
		cu = cw
		goto bo
	}
	cx = cv
	cy = f & -8
bp:
	if uint32(f) < 8 {
		goto n
	}
	aa = cx
	cz = cy
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aa))) = a2
	*(*int64)(unsafe.Add(a, uint32(aa+24))) = a2
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = a2
	cA = 8
	*(*int64)(unsafe.Add(a, uint32(aa+cA))) = a2
	cB = cz - cA
	if cB != 0 {
		aa = aa + 32
		cz = cB
		goto bq
	}
n:
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = eH
	O = e + 16
	bp = aP
	goto P
bl:
	aP = c + 16
	goto bm
bn:
	cx = aP
	cy = f
	goto bp
Q:
	m.StepsLeft = b - 1
	Fn5864(m, aQ, 4552, O)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		y = aQ
		z = O
		A = c
		B = T
		C = aO
		D = bp
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 2
		goto a
	}
	goto R
S:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cC = base.B2i32(aR == 0)
	if aR == 0 {
		am = cC
		an = O
		ao = T
		ap = aO
		aq = aR
		ar = f
		as = U
		at = h
		au = i
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, _consts[58]))
	bq = cC
	ab = eL
	ac = aR
	goto T
U:
	cD = 0
	eN = m.G1
	if eN == 2 {
		goto br
	}
	al = 16994869
	cF = cD
bs:
	eU = m.G1
	if eU == 2 {
		goto bt
	}
	cG = cD
bu:
	e1 = m.G1
	if e1 == 0 {
		goto bv
	}
	br = cF
bw:
	e3 = m.G1
	cH = 0
	if base.B2i32(e3 == cH)|base.B2i32(cG == cH) != 0 {
		goto bx
	}
	cI = al
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fg = m.G1
	if fg == 1 {
		y = bq
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 3
		goto a
	}
	aS = cK
	goto V
br:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cE)))
	eT = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	al = eS
	cF = eT
	goto bs
bA:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = al
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = br
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	cK = 0
	goto o
bt:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cG = e0
	goto bu
bv:
	m.StepsLeft = b - 1
	e2 = Fn12576(m, al)
	a = m.M
	b = m.StepsLeft
	br = e2
	goto bw
bx:
	m.StepsLeft = b - 1
	e4 = Fn9418(m, al, br)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bA
	}
	cI = e4
	goto by
bz:
	cK = cI
	goto o
W:
	m.StepsLeft = b - 1
	fi = Fn3937(m, ac, aS)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		y = aS
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 4
		goto a
	}
	aT = fi
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16997297, e)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		y = aT
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if f < j {
		c5 = j
		c6 = n
		c7 = c
		c8 = P
		c9 = v
		da = w
		db = e
		dc = f
		dd = x
		de = h
		df = i
		goto ax
	}
	aU = base.B2i32(j <= 0)
	goto ae
af:
	if aU != 0 {
		bw = aU
		bx = v
		by = w
		bz = x
		bA = h
		bB = i
		goto aq
	}
	cL = 0
	cM = j
	aV = c + 16
	aW = c + 20
	goto ag
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(n+ad)))
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if fr&4064 != 0 {
		goto bB
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	cP = fs
bC:
	*(*int32)(unsafe.Add(a, uint32(cP+ad))) = bs
	aY = base.B2i32(bs == 0)
	ae = bs
	goto aj
bB:
	cP = aV
	goto bC
ak:
	if aY != 0 {
		aZ = aY
		goto h
	}
	bt = ae & 3
	if bt != 0 {
		aZ = bt
		goto h
	}
	bu = bt
	goto al
am:
	m.StepsLeft = b - 1
	Fn5526(m, c, ae)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		y = j
		z = n
		A = c
		B = bu
		C = ad
		D = ae
		E = e
		F = f
		G = aX
		H = aV
		I = aW
		J = 6
		goto a
	}
	goto an
ao:
	cQ = ad + 4
	bv = aX - 1
	if bv != 0 {
		cN = aZ
		ad = cQ
		cO = ae
		aX = bv
		goto ah
	}
	cR = cQ
	cS = bv
	goto ap
ar:
	if f <= j {
		am = j
		an = n
		ao = bw
		ap = bx
		aq = by
		ar = f
		as = bz
		at = bA
		au = bB
		goto d
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if fy&4064 != 0 {
		goto bD
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cT = fz
bE:
	cU = cT + j<<2
	af = f - j
	if af == 0 {
		goto p
	}
	cV = af & 7
	if cV == 0 {
		goto bF
	}
	bC = cU
	cW = cV
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = 2
	cX = bC + 4
	cY = cW - 1
	if cY != 0 {
		bC = cX
		cW = cY
		goto bG
	}
	cZ = cX
	c0 = af & -8
bH:
	if uint32(af) < 8 {
		goto p
	}
	ag = cZ
	c1 = c0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ag))) = a3
	*(*int64)(unsafe.Add(a, uint32(ag+24))) = a3
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = a3
	c2 = 8
	*(*int64)(unsafe.Add(a, uint32(ag+c2))) = a3
	c3 = c1 - c2
	if c3 != 0 {
		ag = ag + 32
		c1 = c3
		goto bI
	}
p:
	c4 = af
	goto as
bD:
	cT = c + 16
	goto bE
bF:
	cZ = cU
	c0 = af
	goto bH
at:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
au:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		y = av
		z = aw
		A = c
		B = ax
		C = ay
		D = az
		E = e
		F = aA
		G = aB
		H = aC
		I = aD
		J = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fF = *(*int32)(unsafe.Add(a, _consts[58]))
	bD = fF
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4959(m, bD, 16805359, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		y = bD
		z = c6
		A = c7
		B = c8
		C = c9
		D = da
		E = db
		F = dc
		G = dd
		H = de
		I = df
		J = 8
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dB, dC, dD, dE, dF, x, dG, dH, dI, dJ, dK, dL, dM, dN, y int32
	var f, c, cf, cg, V, ch, t, dO, dP, dQ, dR, dS, dT, dU, h, dV int32
	var dW, a8, W, e, g, dX, am, an, ao, dY, ci, dZ, cj, d0, d1, d2 int32
	var ck, i, d3, d4, cl, d, d5, d6, a9, ap, d7, cm, d8, d9, C, ea int32
	var X, cn, co, cp, ba, z, eb, bb, ec, cq, aq, ed, J, ee, ef, eg int32
	var eh, ei, D, ej, ek, el, em, en, eo, ep, bc, Y, bd, cr, cs, ar int32
	var as, eq, er, es, et, eu, ev, ew, at, ex, ey, ct, au, av, ez, eA int32
	var aw, eB, cu, cv, eC, eD, Z, eE, cw, ax, eF, cx, eG, cy, eH, E int32
	var eI, cz, eJ, cA, be, bf, eK, eL, eM, bg, eN, bh, bi, bj, bk, bl int32
	var eO, eP, eQ, eR, eS, eT, F, eU, eV, eW, cB, eX, cC, eY, eZ, cD int32
	var ay, bm, e0, cE, cF, u, az, bn, e1, e2, aA, cG, bo, cH, cI, cJ int32
	var cK, cL, K, cM, cN, cO, e3, aB, L, A, e4, e5, e6, e7, aC, e8 int32
	var cP, e9, fa, fb, fc, aD, fd, cQ, aa, aE, fe, cR, bp, ff, cS, aF int32
	var fg, bq, fh, br, fi, bs, cT, fj, cU, bt, cV, fk, fl, bu, fm, bv int32
	var cW, fn, v, aG, fo, cX, fp, fq, fr, fs, ft, cY, fu, fv, aH, cZ int32
	var fw, fx, fy, fz, fA, fB, fC, c0, fD, fE, bw, fF, c1, fG, fH, c2 int32
	var fI, fJ, fK, fL, fM, fN, fO, c3, fP, fQ, fR, c4, fS, G, fT, aI int32
	var fU, c5, aJ, aK, ab, c6, ac, aL, fV, fW, aM, fX, fY, fZ, c7, f0 int32
	var aN, f1, f2, f3, c8, bx, f4, c9, da, db, by, dc, dd, de, bz, aO int32
	var aP, aQ, aR, aS, f5, f6, f7, aT, f8, f9, ga, gb, gc, gd, ge, gf int32
	var bA, gg, gh, gi, gj, gk, gl, gm, gn, df, gp, gq, gr, gs, gt, gu int32
	var gv, dg, gw, gx, gy, gz, gA, gB, gC, dh, bB, bC, bD, ad, bE, bF int32
	var bG, gD, bH, gE, bI, di, gF, dj, gG, bJ, dk, bK, bL, bM, bN, aU int32
	var bO, bP, bQ, gH, ae, af, N, ag, ah, ai, aj, ak, gI, gJ, gK, dl int32
	var aV, w, aW, aX, aY, aZ, a0, gL, dm, al, a1, gM, dn, bR, gN, do int32
	var a2, gO, bS, gP, bT, gQ, bU, dp, gR, dq, bV, dr, gS, gT, bW, gU int32
	var bX, ds, a3, gV, gW, gX, a4, gY, gZ, g0, g1, g2, g3, g4, g5, bY int32
	var g6, g7, g8, g9, ha, hb, hc, hd, dt, he, hf, hg, hh, hi, hj, hk int32
	var du, hl, hm, hn, ho, hp, hq, hr, H, O, P, Q, R, S, T, U int32
	var hs, bZ, ht, hu, hv, hw, hx, b0, hy, hz, hA, a5, b1, b2, hB, hC int32
	var hD, hE, hF, hG, hH, b3, hI, dv, hJ, hK, b4, hL, dw, hM, hN, dx int32
	var dy, hO, hP, hQ, hR, hS, hT, b5, hU, hV, hW, hX, hY, a6, b6, b7 int32
	var b8, b9, ca, cb, cc, hZ, h0, h1, cd, h2, h3, h4, h5, h6, h7, h8 int32
	var h9, ce, ia, ib, ic, id, ie, ig, ih, ii, dz, ij, ik, il, im, in int32
	var io, ip, dA, iq, ir, is, it, iu, iv, iw, j, k, l, n, o, p int32
	var q, r, s, ix, iy, iz, iA, iB, iC, B, iD, iE, iF int32
	var a7 int64
	I = 0
	dB = m.G1
	if dB == 2 {
		goto r
	}
	y = l0
	f = l1
	c = l2
	cf = I
	cg = I
	V = I
	ch = I
	t = I
s:
	dO = m.G1
	if dO == 2 {
		goto t
	}
	h = I
u:
	dV = m.G1
	if dV == 0 {
		goto v
	}
	W = cf
	e = cg
	g = ch
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	an = W
	ao = V
y:
	dY = m.G1
	if ao != 0 {
		goto z
	}
	ci = 1
A:
	if ci != 0 {
		goto B
	}
	i = an
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	d = ao
E:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
	ap = y
G:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	d9 = m.G1
	if d9 == 0 {
		bK = ap
		bL = f
		bM = c
		bN = i
		aU = e
		bO = d
		bP = g
		bQ = t
		goto g
	}
	C = ap
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	ba = C
	z = t
L:
	eb = m.G1
	if eb == 0 {
		goto M
	}
	bb = ba
N:
	ec = m.G1
	if ec == 0 {
		goto O
	}
	aq = bb
P:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	cC = aq
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	cD = i
T:
	ay = cC
	bm = cD
U:
	e0 = m.G1
	if e0 == 0 {
		goto V
	}
	cF = g
W:
	u = ay
	az = bm
	bn = cF
h:
	e1 = m.G1
	if e1 == 0 {
		goto X
	}
	aB = f
	L = az
	A = bn
Y:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
aa:
	e6 = m.G1
	if e6 == 0 {
		goto ab
	}
	aC = aB
ac:
	e8 = m.G1
	if aC != 0 {
		goto ad
	}
	cP = 1
ae:
	if cP != 0 {
		goto af
	}
ag:
	fb = m.G1
	if fb == 0 {
		goto ah
	}
	aD = aC
ai:
	fd = m.G1
	if fd == 0 {
		goto aj
	}
	v = aD
	aG = c
ak:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
	G = L
am:
	fT = m.G1
	if fT != 0 {
		goto an
	}
	aI = base.B2i32(d <= 0)
ao:
	fU = m.G1
	if fU == 0 {
		goto ap
	}
	c5 = e
	aJ = A
	aK = z
aq:
	ab = u
	c6 = aI
	ac = c5
	aL = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = m.G1
	if fV == 0 {
		goto as
	}
	aM = c6
at:
	fX = m.G1
	if fX == 0 {
		goto au
	}
	aN = aM
av:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	c8 = aN
ax:
	bx = c8
ay:
	f4 = m.G1
	if f4 == 0 {
		goto az
	}
	dc = ab
	dd = ac
	de = aL
aA:
	bz = dc
	aO = bx
	aP = dd
	aQ = de
	aR = aJ
	aS = aK
aB:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 7) != 0 {
		goto aC
	}
	aT = bz
aD:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
aF:
	gC = m.G1
	if gC == 0 {
		goto aG
	}
	dh = aT
	bB = v
	bC = aO
	bD = G
	ad = aP
	bE = aQ
	bF = aR
	bG = aS
aH:
	gD = m.G1
	if gD == 0 {
		goto aI
	}
	dk = dh
aJ:
	bK = dk
	bL = bB
	bM = bC
	bN = bD
	aU = ad
	bO = bE
	bP = bF
	bQ = bG
g:
	gH = m.G1
	if gH == 0 {
		goto aK
	}
	ae = bK
	af = bL
	N = bM
	ag = bN
	ah = aU
	ai = bO
	aj = bP
	ak = bQ
e:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 9) != 0 {
		goto aL
	}
aM:
	gK = m.G1
	if gK == 0 {
		goto aN
	}
	dl = ae
	aV = af
	w = N
	aW = ag
	aX = ah
	aY = ai
	aZ = aj
	a0 = ak
aO:
	gL = m.G1
	if gL == 0 {
		goto aP
	}
	a3 = dl
aQ:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	a4 = a3
aS:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 11) != 0 {
		goto aT
	}
aU:
	hr = m.G1
	if hr == 0 {
		goto aV
	}
	H = a4
	O = aV
	P = w
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
b:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 12) != 0 {
		goto aW
	}
aX:
	hY = m.G1
	if hY == 0 {
		goto aY
	}
	a6 = H
	b6 = O
	b7 = P
	b8 = Q
	b9 = R
	ca = S
	cb = T
	cc = U
aZ:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(h == 13) != 0 {
		goto a0
	}
	cd = a6
a1:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(h == 14) != 0 {
		goto a2
	}
a3:
	iw = m.G1
	if iw == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 32
	dF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	dH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = dG
	f = dN
	c = dH
	cf = dI
	cg = dJ
	V = dK
	ch = dL
	t = dM
	goto s
a:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = s
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 32
	m.StepsLeft = b
	return 0
t:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto u
v:
	dW = m.G0
	a8 = dW - 32
	m.G0 = a8
	W = base.B2i32(c == 0)
	e = a8
	g = a8
	goto w
x:
	if W != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	if c&3 != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&2048 != 0 {
		ae = y
		af = f
		N = c
		ag = am
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	an = am
	ao = base.B2i32(am&16415 != 16389)
	goto y
z:
	ci = dY
	goto A
B:
	dZ = m.G1
	cj = 0
	if base.B2i32(dZ == cj)|base.B2i32(h == cj) != 0 {
		goto a5
	}
a6:
	d1 = m.G1
	if d1 != 0 {
		goto a7
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = d2
a8:
	i = ck
	goto C
a5:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = y
		k = f
		l = c
		n = an
		o = e
		p = ao
		q = g
		r = t
		s = 0
		goto a
	}
	goto a6
a7:
	ck = an
	goto a8
D:
	if i&1040384 != 0 {
		goto a9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cl = d4
ba:
	d = cl
	goto E
a9:
	cl = int32(uint32(i)>>13) & 127
	goto ba
F:
	if y != 0 {
		C = y
		goto J
	}
	d6 = base.B2i32(0 < d)
	if 0 < d {
		dl = d6
		aV = f
		w = c
		aW = i
		aX = e
		aY = d
		aZ = g
		a0 = t
		goto aO
	}
	a9 = i & 2048
	if a9 != 0 {
		bK = a9
		bL = f
		bM = c
		bN = i
		aU = e
		bO = d
		bP = g
		bQ = t
		goto g
	}
	ap = a9
	goto G
H:
	m.StepsLeft = b - 1
	Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	cm = 1
	d8 = m.G1
	if d8 == cm {
		j = ap
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = t
		s = cm
		goto a
	}
	goto I
K:
	if 1 < C {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = t
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X == 0 {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	if X&3 != 0 {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	co = base.B2i32(cn&31 != 8)
	if cn&31 != 8 {
		H = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = co
		goto b
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cp
	ba = base.B2i32(cp < d)
	z = co
	goto L
M:
	if ba != 0 {
		bb = base.B2i32(1023 < uint32(d))
		goto N
	}
	u = 0
	az = i
	bn = g
	goto h
O:
	if bb != 0 {
		aq = e + 28
		goto P
	}
	cq = g - (d+15)&-16
	m.G0 = cq
	ay = cq
	bm = i
	goto U
Q:
	J = 0
	ee = m.G1
	if ee == 2 {
		goto bb
	}
	bc = aq
	Y = d
	bd = J
	cr = J
	cs = J
	ar = J
	as = J
bc:
	eq = m.G1
	if eq == 2 {
		goto bd
	}
	at = J
be:
	ex = m.G1
	if ex == 0 {
		goto bf
	}
	au = cr
	av = cs
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	aw = bc
bi:
	eB = m.G1
	cu = 0
	if base.B2i32(eB == cu)|base.B2i32(at == cu) != 0 {
		goto bj
	}
bk:
	eD = m.G1
	if eD == 0 {
		goto bl
	}
	Z = aw
bm:
	eE = m.G1
	if eE == 0 {
		goto bn
	}
	ax = au
bo:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(at == 1) != 0 {
		goto bp
	}
	E = ax
bq:
	eI = m.G1
	if eI == 0 {
		goto br
	}
	be = ar
	bf = as
bs:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(at == 2) != 0 {
		goto bt
	}
	bg = Z
bu:
	eN = m.G1
	if eN == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eX = m.G1
	if eX == 1 {
		j = aq
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = z
		s = 2
		goto a
	}
	cC = cB
	goto R
bb:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 28
	ei = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(D)))
	ek = *(*int32)(unsafe.Add(a, uint32(D)+8))
	el = *(*int32)(unsafe.Add(a, uint32(D)+12))
	em = *(*int32)(unsafe.Add(a, uint32(D)+16))
	en = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bc = ej
	Y = ep
	bd = ek
	cr = el
	cs = em
	ar = en
	as = eo
	goto bc
f:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bl
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bk
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 28
	cB = 0
	goto i
bd:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	at = ew
	goto be
bf:
	ey = m.G0
	ct = ey - 16
	m.G0 = ct
	au = base.B2i32(0 <= Y)
	av = ct
	goto bg
bh:
	if au != 0 {
		Z = bc
		goto bm
	}
	eA = *(*int32)(unsafe.Add(a, _consts[58]))
	aw = eA
	goto bi
bj:
	cv = 0
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16967202, cv)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		bh = aw
		bi = au
		bj = ar
		bk = as
		bl = cv
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	cw = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cw
	ax = cw
	goto bo
bp:
	cx = 0
	m.StepsLeft = b - 1
	eG = Fn5518(m, ax, cx, 32794, 1610612736, cx, 16)
	a = m.M
	b = m.StepsLeft
	cy = 1
	eH = m.G1
	if eH == cy {
		bh = Z
		bi = ax
		bj = ar
		bk = as
		bl = cy
		goto f
	}
	E = eG
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5528(m, E)
	a = m.M
	b = m.StepsLeft
	cz = E + 12
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(eJ)
	cA = E + 4
	*(*int64)(unsafe.Add(a, uint32(cA))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = E
	be = cz
	bf = cA
	goto bs
bt:
	m.StepsLeft = b - 1
	eL = Fn5695(m, Y)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bh = Z
		bi = E
		bj = be
		bk = bf
		bl = 2
		goto f
	}
	bg = eL
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bd)
	m.G0 = av + 16
	cB = bg
	goto i
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = eZ
	goto T
V:
	cE = base.B2i32(d == 0)
	if d == 0 {
		u = ay
		az = bm
		bn = cE
		goto h
	}
	base.MemoryFill(m, ay, int32(0), d)
	cF = cE
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if az&1040384 != 0 {
		goto bw
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = e2
bx:
	if d == 0 {
		goto j
	}
	cG = d & 7
	if cG == 0 {
		goto by
	}
	bo = aA
	cH = cG
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 2
	cI = bo + 4
	cJ = cH - 1
	if cJ != 0 {
		bo = cI
		cH = cJ
		goto bz
	}
	cK = cI
	cL = d & -8
bA:
	if uint32(d) < 8 {
		goto j
	}
	K = cK
	cM = cL
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(K))) = a7
	*(*int64)(unsafe.Add(a, uint32(K+24))) = a7
	*(*int64)(unsafe.Add(a, uint32(K+16))) = a7
	cN = 8
	*(*int64)(unsafe.Add(a, uint32(K+cN))) = a7
	cO = cM - cN
	if cO != 0 {
		K = K + 32
		cM = cO
		goto bB
	}
j:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = e3
	L = aA
	A = e + 12
	goto Y
bw:
	aA = c + 16
	goto bx
by:
	cK = aA
	cL = d
	goto bA
Z:
	m.StepsLeft = b - 1
	Fn5864(m, aB, 4584, A)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		j = u
		k = aB
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 3
		goto a
	}
	goto aa
ab:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = e7 & 8
	goto ac
ad:
	cP = e8
	goto ae
af:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 4) != 0 {
		goto bC
	}
bD:
	goto ag
bC:
	m.StepsLeft = b - 1
	Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		j = u
		k = aC
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 4
		goto a
	}
	goto bD
ah:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = base.B2i32(fc <= 0)
	goto ai
aj:
	if aD != 0 {
		dh = u
		bB = aD
		bC = c
		bD = L
		ad = e
		bE = d
		bF = A
		bG = z
		goto aH
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	aa = c + 4
c:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE == 0 {
		goto bE
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if fe&8220 != 0 {
		goto bF
	}
	cS = aE
bG:
	aF = cS
bH:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aF+94))))
	if fg&32 == 0 {
		goto bI
	}
	bs = aF
bJ:
	cT = 2
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	if fj&1 != 0 {
		goto bK
	}
	cU = 96
bL:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+cU)))
	if bt == 2 {
		bv = cT
		goto l
	}
	cV = bt + 20
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bt+16))))
	if fk&1 == 0 {
		goto bM
	}
	bu = cV
bN:
	if bu == 0 {
		bv = cT
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = fm
l:
	cW = bv
bO:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = cW
	aG = fn
	goto ak
k:
	switch c {
	case 0:
		aa = 20116356
		goto c
	default:
	case 2:
		goto bP
	case 6:
		goto bQ
	}
	if c&1 != 0 {
		goto bR
	}
	cQ = 20117852
bS:
	aa = cQ
	goto c
bQ:
	aa = 20116352
	goto c
bP:
	aa = 20116348
	goto c
bR:
	cQ = 20116284
	goto bS
bE:
	aF = 0
	goto bH
bF:
	cR = aE
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cR+20)))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if ff&8220 != 0 {
		cR = bp
		goto bT
	}
	cS = bp
	goto bG
bI:
	bq = aF
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fh&8223 != 8194 {
		goto bV
	}
	m.StepsLeft = b - 1
	br = Fn7493(m, bq)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(br+94))))
	if fi&32 == 0 {
		bq = br
		goto bU
	}
	bs = br
	goto bJ
bV:
	cW = 2
	goto bO
bK:
	cU = 104
	goto bL
bM:
	fl = *(*int32)(unsafe.Add(a, uint32(cV)))
	bu = fl
	goto bN
al:
	cX = 0
	fp = m.G1
	if fp == 2 {
		goto bW
	}
	aH = aG
	cZ = cX
bX:
	fw = m.G1
	if fw == 2 {
		goto bY
	}
	c0 = cX
bZ:
	fD = m.G1
	if fD == 0 {
		goto b0
	}
	bw = cZ
b1:
	fF = m.G1
	c1 = 0
	if base.B2i32(fF == c1)|base.B2i32(c0 == c1) != 0 {
		goto b2
	}
	c2 = aH
b3:
	fI = m.G1
	if fI == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fS = m.G1
	if fS == 1 {
		j = u
		k = v
		l = aG
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 5
		goto a
	}
	G = c4
	goto am
bW:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 8
	ft = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(cY)))
	fv = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aH = fu
	cZ = fv
	goto bX
b5:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aH
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bw
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	c4 = 0
	goto m
bY:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	c0 = fC
	goto bZ
b0:
	fE = *(*int32)(unsafe.Add(a, _consts[43]))
	bw = fE
	goto b1
b2:
	m.StepsLeft = b - 1
	fG = Fn3887(m, bw, aH)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto b5
	}
	c2 = fG
	goto b3
b4:
	c4 = c2
	goto m
an:
	aI = aG
	goto ao
ap:
	if aI != 0 {
		bz = u
		aO = aI
		aP = e
		aQ = d
		aR = A
		aS = z
		goto aB
	}
	c5 = 0
	aJ = v + 12
	aK = v + 20
	goto aq
as:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aM = fW
	goto at
au:
	if aM != 0 {
		bx = aM
		goto ay
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fY&32 != 0 {
		goto b6
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	c7 = fZ
b7:
	f0 = *(*int32)(unsafe.Add(a, uint32(c7+ac)))
	aN = f0
	goto av
b6:
	c7 = aJ
	goto b7
aw:
	m.StepsLeft = b - 1
	f2 = Fn3907(m, G, aN)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		j = ab
		k = v
		l = aN
		n = G
		o = ac
		p = aL
		q = aJ
		r = aK
		s = 6
		goto a
	}
	c8 = f2
	goto ax
az:
	c9 = ac + 4
	da = 1
	db = ab + da
	by = aL - da
	if by != 0 {
		ab = db
		c6 = bx
		ac = c9
		aL = by
		goto ar
	}
	dc = db
	dd = c9
	de = by
	goto aA
aC:
	m.StepsLeft = b - 1
	f6 = Fn4374(m, 16859977, G)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = bz
		k = v
		l = aO
		n = G
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 7
		goto a
	}
	aT = f6
	goto aD
aE:
	f9 = m.G1
	if f9 == 2 {
		goto b8
	}
	bA = aT
b9:
	gg = m.G1
	gh = m.G1
	if gh == 2 {
		goto ca
	}
	df = 0
cb:
	if base.B2i32(gg == 0)|base.B2i32(df == 0) != 0 {
		goto cc
	}
cd:
	gq = m.G1
	if gq == 0 {
		goto ce
	}
cf:
	gB = m.G1
	if gB == 1 {
		j = aT
		k = v
		l = aO
		n = G
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 8
		goto a
	}
	goto aF
b8:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bA = gf
	goto b9
cg:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + dg
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bA
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + dg
	goto cf
ca:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	df = gn
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5154(m, bA, 6, 10)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cg
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bH = ad + 28
	gE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gE == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = di
	if bI == di {
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	dj = bI + 4
	gG = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, gG, gF)
	a = m.M
	b = m.StepsLeft
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bJ != 0 {
		a6 = bJ
		b6 = bB
		b7 = bC
		b8 = bD
		b9 = ad
		ca = bE
		cb = bF
		cc = bG
		goto aZ
	}
	dk = bJ
	goto aJ
aK:
	m.G0 = aU + 32
	m.StepsLeft = b
	return 2
aL:
	m.StepsLeft = b - 1
	Fn5100(m, N)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		j = ae
		k = af
		l = N
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = 9
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if w == 0 {
		goto o
	}
	if w&3 != 0 {
		goto o
	}
	al = w + 4
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto ch
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gM&8220 != 0 {
		goto ci
	}
	do = a1
cj:
	a2 = do
ck:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a2+94))))
	if gO&32 == 0 {
		goto cl
	}
	bU = a2
cm:
	dp = 2
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	if gR&1 != 0 {
		goto cn
	}
	dq = 96
co:
	bV = *(*int32)(unsafe.Add(a, uint32(bU+dq)))
	if bV == 2 {
		bX = dp
		goto p
	}
	dr = bV + 20
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bV+16))))
	if gS&1 == 0 {
		goto cp
	}
	bW = dr
cq:
	if bW == 0 {
		bX = dp
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = gU
p:
	ds = bX
cr:
	a3 = ds
	goto aQ
o:
	switch w {
	case 0:
		al = 20116356
		goto d
	default:
	case 2:
		goto cs
	case 6:
		goto ct
	}
	if w&1 != 0 {
		goto cu
	}
	dm = 20117852
cv:
	al = dm
	goto d
ct:
	al = 20116352
	goto d
cs:
	al = 20116348
	goto d
cu:
	dm = 20116284
	goto cv
ch:
	a2 = 0
	goto ck
ci:
	dn = a1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dn+20)))
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if gN&8220 != 0 {
		dn = bR
		goto cw
	}
	do = bR
	goto cj
cl:
	bS = a2
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if gP&8223 != 8194 {
		goto cy
	}
	m.StepsLeft = b - 1
	bT = Fn7493(m, bS)
	a = m.M
	b = m.StepsLeft
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bT+94))))
	if gQ&32 == 0 {
		bS = bT
		goto cx
	}
	bU = bT
	goto cm
cy:
	ds = 2
	goto cr
cn:
	dq = 104
	goto co
cp:
	gT = *(*int32)(unsafe.Add(a, uint32(dr)))
	bW = gT
	goto cq
aR:
	m.StepsLeft = b - 1
	gW = Fn4374(m, 16859977, a3)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		j = a3
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 10
		goto a
	}
	a4 = gW
	goto aS
aT:
	gZ = m.G1
	if gZ == 2 {
		goto cz
	}
	bY = a4
cA:
	g6 = m.G1
	g7 = m.G1
	if g7 == 2 {
		goto cB
	}
	dt = 0
cC:
	if base.B2i32(g6 == 0)|base.B2i32(dt == 0) != 0 {
		goto cD
	}
cE:
	hf = m.G1
	if hf == 0 {
		goto cF
	}
cG:
	hq = m.G1
	if hq == 1 {
		j = a4
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 11
		goto a
	}
	goto aU
cz:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bY = g5
	goto cA
cH:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	du = 4
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + du
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = bY
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + du
	goto cG
cB:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dt = hd
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn5154(m, bY, 6, 10)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		goto cH
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bZ = 0
	ht = m.G1
	if ht == 2 {
		goto cI
	}
	a5 = H
	b1 = bZ
	b2 = bZ
cJ:
	hB = m.G1
	if hB == 2 {
		goto cK
	}
	b3 = bZ
cL:
	hI = m.G1
	dv = 0
	if base.B2i32(hI == dv)|base.B2i32(b3 == dv) != 0 {
		goto cM
	}
	b4 = a5
cN:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(b3 == 1) != 0 {
		goto cO
	}
cP:
	hN = m.G1
	if hN == 0 {
		goto cQ
	}
cR:
	hX = m.G1
	if hX == 1 {
		j = H
		k = O
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 12
		goto a
	}
	goto aX
cI:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 12
	hx = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(b0)))
	hz = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	a5 = hy
	b1 = hz
	b2 = hA
	goto cJ
q:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dy
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dx
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	goto cR
cK:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	b3 = hH
	goto cL
cM:
	m.StepsLeft = b - 1
	hJ = Fn10703(m, a5, b1, b2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		dx = a5
		dy = 0
		goto q
	}
	b4 = hJ
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5130(m, b4)
	a = m.M
	b = m.StepsLeft
	dw = 1
	hM = m.G1
	if hM == dw {
		dx = b4
		dy = dw
		goto q
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	h0 = Fn4374(m, 16837796, a6)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		j = a6
		k = b6
		l = b7
		n = b8
		o = b9
		p = ca
		q = cb
		r = cc
		s = 13
		goto a
	}
	cd = h0
	goto a1
a2:
	h3 = m.G1
	if h3 == 2 {
		goto cS
	}
	ce = cd
cT:
	ia = m.G1
	ib = m.G1
	if ib == 2 {
		goto cU
	}
	dz = 0
cV:
	if base.B2i32(ia == 0)|base.B2i32(dz == 0) != 0 {
		goto cW
	}
cX:
	ik = m.G1
	if ik == 0 {
		goto cY
	}
cZ:
	iv = m.G1
	if iv == 1 {
		j = cd
		k = b6
		l = b7
		n = b8
		o = b9
		p = ca
		q = cb
		r = cc
		s = 14
		goto a
	}
	goto a3
cS:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ce = h9
	goto cT
c0:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = 0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	dA = 4
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + dA
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = ce
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + dA
	goto cZ
cU:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dz = ii
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5154(m, ce, 6, 10)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		goto c0
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c8, c9, da, db, dc, w, dd, de, df, dg, dh, di, dj, dk, dl int32
	var c, an, bJ, aV, bK, q, x, p, r, dm, dn, do, dp, dq, dr, ds int32
	var e, dt, bL, aW, aX, t, du, bM, U, dv, dw, dx, dy, dz, V, dA int32
	var dB, dC, dD, dE, y, W, X, bN, bO, dF, dG, dH, dI, dJ, dK, dL int32
	var ao, dM, dN, bP, N, Y, dO, dP, bQ, bR, aY, Z, aa, dQ, ap, aZ int32
	var a0, dR, bS, dS, dT, bT, dU, bU, dV, aq, dW, ab, ac, ad, dX, bV int32
	var dY, dZ, bW, bX, bY, d0, d1, d2, a1, d3, d4, d5, a2, a3, a4, a5 int32
	var d6, d7, d8, d9, ea, eb, ae, ec, ed, ee, bZ, ef, d, eg, b0, ar int32
	var F, eh, O, ei, ej, ek, b1, el, a6, em, a7, en, eo, ep, a8, eq int32
	var a9, er, es, et, b2, as, eu, ev, at, ew, b3, au, z, ex, b4, ey int32
	var b5, b6, ba, ez, eA, eB, av, eC, b7, aw, eD, b8, bb, b9, P, G int32
	var H, eE, eF, eG, eH, bc, eI, bd, eJ, eK, eL, be, eM, bf, eN, eO int32
	var eP, ca, af, I, s, eQ, ax, eR, bg, eS, eT, eU, eV, eW, cb, eX int32
	var eY, ay, cc, eZ, e0, e1, e2, e3, e4, e5, cd, e6, ce, J, cf, e7 int32
	var e8, e9, cg, fa, fb, bh, fc, ch, fd, fe, ff, fg, fh, fi, fj, ci int32
	var fk, fl, fm, cj, fn, ck, fo, fp, az, fq, cl, fr, fs, ft, fu, fv int32
	var cm, fw, fx, aA, cn, fy, bi, fz, fA, fB, fC, fD, fE, fF, fG, co int32
	var fH, fI, bj, fJ, cp, fK, fL, bk, fM, fN, fO, fP, fQ, fR, cq, fS int32
	var fT, fU, cr, fV, K, fW, fX, ag, fY, fZ, f0, aB, f1, cs, f2, f3 int32
	var f4, f5, f6, f7, f8, ah, f9, ga, gb, gc, gd, ge, gf, ct, gg, gh int32
	var gi, cu, cv, bl, gj, cw, bm, gk, gl, cx, gm, gn, gp, gq, gr, gs int32
	var cy, gt, gu, gv, gw, gx, cz, gy, u, gz, cA, gA, gB, cB, gC, gD int32
	var L, A, v, gE, cC, gF, gG, gH, gI, gJ, cD, gK, gL, aC, cE, gM int32
	var bn, gN, gO, gP, gQ, gR, gS, gT, gU, cF, gV, gW, bo, gX, cG, gY int32
	var gZ, bp, g0, g1, g2, g3, g4, g5, cH, g6, g7, g8, cI, g9, B, ha int32
	var cJ, hb, ai, hc, hd, he, hf, hg, aj, hh, hi, hj, hk, hl, ak, Q int32
	var cK, cL, bq, hm, hn, ho, hp, hq, hr, hs, aD, ht, hu, cM, hv, hw int32
	var br, E, hx, aE, hy, cN, hz, hA, aF, hB, hC, aG, hD, hE, cO, hF int32
	var bs, hG, hH, hI, bt, bu, bv, hJ, cP, hK, hL, hM, bw, bx, by, bz int32
	var bA, hN, hO, hP, hQ, hR, hS, al, hT, hU, hV, hW, hX, aH, hY, hZ int32
	var h0, h1, h2, aI, h3, h4, h5, h6, aJ, bB, bC, cQ, h7, h8, h9, ia int32
	var ib, ic, id, cR, ie, ig, ih, bD, bE, ii, cS, ij, ik, cT, il, im int32
	var in, io, ip, iq, ir, aK, is, it, iu, cU, iv, bF, iw, am, ix, iy int32
	var aL, R, S, iz, iA, iB, T, iC, iD, aM, iE, iF, iG, cV, cW, cX int32
	var bG, cY, cZ, iH, bH, aN, aO, aP, aQ, aR, aS, aT, iI, iJ, aU, iK int32
	var iL, iM, c0, c1, c2, c3, c4, c5, c6, c7, iN, iO, iP, bI, iQ, iR int32
	var iS, f, g, h, i, j, k, l, n, o, iT, iU, iV, iW, iX, iY int32
	var C, iZ, i0, i1 int32
	var i2 int64
	_ = hK
	D = 0
	c8 = m.G1
	if c8 == 2 {
		goto t
	}
	c = l0
	an = l1
	bJ = D
	aV = D
	bK = D
	q = D
	x = D
	p = D
	r = D
u:
	dm = m.G1
	if dm == 2 {
		goto v
	}
	e = D
w:
	dt = m.G1
	if dt == 0 {
		goto x
	}
	aX = bJ
	t = bK
y:
	du = m.G1
	bM = 0
	if base.B2i32(du == bM)|base.B2i32(e == bM) != 0 {
		goto z
	}
	d = an
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	ar = aX
	F = aV
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	O = ar
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
G:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	a6 = O
I:
	em = m.G1
	if em == 0 {
		as = a6
		goto c
	}
	a7 = a6
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	a8 = a7
L:
	eq = m.G1
	if eq == 0 {
		as = a8
		goto c
	}
	a9 = a8
M:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b2 = a9
O:
	as = b2
c:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	at = as
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	au = at
	z = F
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	ba = au
U:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	av = ba
W:
	eC = m.G1
	if av != 0 {
		goto X
	}
	b7 = 1
Y:
	if b7 == 0 {
		af = av
		I = z
		s = x
		goto b
	}
	aw = av
d:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	P = aw
	G = z
	H = x
aa:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 5) != 0 {
		goto ad
	}
	bc = P
ae:
	eI = m.G1
	if eI == 0 {
		af = bc
		I = G
		s = H
		goto b
	}
	bd = bc
af:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	be = bd
ah:
	eM = m.G1
	if eM == 0 {
		af = be
		I = G
		s = H
		goto b
	}
	bf = be
ai:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	ca = bf
ak:
	af = ca
	I = G
	s = H
b:
	eQ = m.G1
	if eQ != 0 {
		goto al
	}
	ax = t + 28
am:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	ck = ax
ao:
	fo = m.G1
	if fo == 0 {
		goto ap
	}
	az = ck
aq:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
	K = I
as:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	ag = az
au:
	fY = m.G1
	if fY == 0 {
		goto av
	}
	aB = ag
aw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	u = K
ay:
	gz = m.G1
	if gz == 0 {
		goto az
	}
	L = aB
	A = q
	v = r
aA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	B = p
aC:
	ha = m.G1
	if v != 0 {
		goto aD
	}
	cJ = 1
aE:
	if cJ != 0 {
		goto aF
	}
	am = d
aG:
	ix = m.G1
	if ix == 0 {
		goto aH
	}
	aL = am
	R = L
	S = s
aI:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(e == 14) != 0 {
		goto aJ
	}
	T = aL
aK:
	iC = m.G1
	if iC == 0 {
		goto aL
	}
	aM = c
aM:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 15) != 0 {
		goto aN
	}
aO:
	iG = m.G1
	if iG == 0 {
		goto aP
	}
	cW = aM
aQ:
	cX = cW
	bG = T
	cY = R
	cZ = S
aR:
	iH = m.G1
	if iH == 0 {
		goto aS
	}
	bH = cX
	aN = bG
	aO = cY
	aP = u
	aQ = A
	aR = cZ
	aS = B
	aT = v
h:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	aU = bH
aU:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 16) != 0 {
		goto aV
	}
aW:
	iM = m.G1
	if iM == 0 {
		goto aX
	}
	c0 = aU
	c1 = aN
	c2 = aO
	c3 = aP
	c4 = aQ
	c5 = aR
	c6 = aS
	c7 = aT
aY:
	iN = m.G1
	if iN == 0 {
		goto aZ
	}
	bI = c0
a0:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 17) != 0 {
		goto a1
	}
a2:
	iS = m.G1
	if iS == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 36
	dc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	de = *(*int32)(unsafe.Add(a, uint32(w)+8))
	df = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+20))
	di = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = dd
	an = dl
	bJ = de
	aV = df
	bK = dg
	q = dh
	x = di
	p = dk
	r = dj
	goto u
a:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = o
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 36
	m.StepsLeft = b
	return 0
v:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	e = ds
	goto w
x:
	bL = m.G0
	aW = bL - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+28)) = an
	aX = bL
	t = aW
	goto y
z:
	U = 0
	dv = m.G1
	if dv == 2 {
		goto a4
	}
	y = c
	W = U
	X = U
	bN = U
	bO = U
a5:
	dF = m.G1
	if dF == 2 {
		goto a6
	}
	ao = U
a7:
	dM = m.G1
	if dM == 0 {
		goto a8
	}
	N = bN
	Y = bO
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	aY = W
	Z = X
	aa = N
bb:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	a0 = aY
bd:
	dR = m.G1
	bS = 0
	if base.B2i32(dR == bS)|base.B2i32(ao == bS) != 0 {
		goto be
	}
bf:
	dT = m.G1
	if dT == 0 {
		goto bg
	}
	bT = a0
bh:
	dU = m.G1
	if dU == 0 {
		goto bi
	}
	ab = bT
	ac = Z
	ad = aa
e:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ao == 1) != 0 {
		goto bj
	}
bk:
	dZ = m.G1
	if dZ == 0 {
		goto bl
	}
	bW = ab
	bX = ac
	bY = ad
bm:
	d0 = m.G1
	if d0 == 0 {
		goto bn
	}
	a1 = bW
bo:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ao == 2) != 0 {
		goto bp
	}
bq:
	d5 = m.G1
	if d5 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ef = m.G1
	if ef == 1 {
		f = c
		g = an
		h = aX
		i = aV
		j = q
		k = x
		l = p
		n = r
		o = 0
		goto a
	}
	d = bZ
	goto A
a4:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 20
	dz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(V)+16))
	y = dA
	W = dB
	X = dE
	bN = dC
	bO = dD
	goto a5
f:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = a5
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = a3
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bZ = 0
	goto i
a6:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ao = dL
	goto a7
a8:
	dN = m.G0
	bP = dN - 16
	m.G0 = bP
	N = base.B2i32(y == 0)
	Y = bP
	goto a9
ba:
	if N != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	if y&3 != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if dP&31 != 12 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bR = bQ & -2
	aY = bR
	Z = bQ
	aa = bR
	goto bb
bc:
	ap = aY
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 19477072 {
		bT = ap
		goto bh
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if aZ != 0 {
		ap = aZ
		goto bs
	}
	a0 = aZ
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4999(m, aa, 19477072)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a2 = a0
		a3 = Z
		a4 = aa
		a5 = 0
		goto f
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	bU = y + 20
	if Z&1 == 0 {
		goto bt
	}
	aq = bU
bu:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aq+28))))
	if dW&14336 == 6144 {
		bW = aq
		bX = Z
		bY = aa
		goto bm
	}
	m.G0 = Y + 16
	bZ = aq
	goto i
bt:
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aq = dV
	goto bu
bj:
	m.StepsLeft = b - 1
	Fn5000(m, y, 16877973)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dY = m.G1
	if dY == bV {
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = bV
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	d1 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	d2 = Fn7494(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	a1 = d1
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4959(m, a1, 16996858, Y)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a2 = a1
		a3 = bX
		a4 = bY
		a5 = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	ar = b0 & 16384
	F = b0
	goto C
D:
	if ar != 0 {
		as = ar
		goto c
	}
	O = int32(uint32(F)>>11)&7 - 1
	goto E
F:
	switch O {
	case 0:
	case 1:
		a7 = O
		goto J
	default:
		a9 = O
		goto M
	}
	goto G
H:
	m.StepsLeft = b - 1
	ek = Fn10225(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	el = m.G1
	if el == b1 {
		f = c
		g = d
		h = O
		i = F
		j = q
		k = x
		l = p
		n = r
		o = b1
		goto a
	}
	a6 = ek
	goto I
K:
	m.StepsLeft = b - 1
	eo = Fn10243(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		f = c
		g = d
		h = a7
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 2
		goto a
	}
	a8 = eo
	goto L
N:
	m.StepsLeft = b - 1
	es = Fn10244(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = c
		g = d
		h = a9
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 3
		goto a
	}
	b2 = es
	goto O
P:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	at = ev & 511
	goto Q
R:
	if at != 0 {
		af = at
		I = F
		s = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	au = base.B2i32(b3 == 2)
	z = b3
	goto S
T:
	if au != 0 {
		aw = au
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[87]))
	ey = base.B2i32(z == b4)
	if z == b4 {
		aw = ey
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[88]))
	b6 = base.B2i32(z == b5)
	if z == b5 {
		aw = b6
		goto d
	}
	ba = b6
	goto U
V:
	m.StepsLeft = b - 1
	eA = Fn10307(m, z, c)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		f = c
		g = d
		h = ba
		i = z
		j = q
		k = x
		l = p
		n = r
		o = 4
		goto a
	}
	av = eA
	goto W
X:
	b7 = eC
	goto Y
Z:
	b8 = d + 28
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	b9 = bb & 49151
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(b9)
	P = int32(uint32(bb)>>11)&7 - 1
	G = bb
	H = b9
	goto aa
ab:
	switch P {
	case 0:
	case 1:
		bd = P
		goto af
	default:
		bf = P
		goto ai
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	eG = Fn10225(m, c)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = c
		g = d
		h = P
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 5
		goto a
	}
	bc = eG
	goto ae
ag:
	m.StepsLeft = b - 1
	eK = Fn10243(m, c)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = c
		g = d
		h = bd
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 6
		goto a
	}
	be = eK
	goto ah
aj:
	m.StepsLeft = b - 1
	eO = Fn10244(m, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = c
		g = d
		h = bf
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 7
		goto a
	}
	ca = eO
	goto ak
al:
	ax = af
	goto am
an:
	bg = 0
	eS = m.G1
	if eS == 2 {
		goto bv
	}
	ay = ax
	cc = bg
bw:
	eZ = m.G1
	if eZ == 2 {
		goto bx
	}
	cd = bg
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	J = cc
	cf = bg
bA:
	e7 = m.G1
	if e7 == 0 {
		goto bB
	}
bC:
	e9 = m.G1
	cg = 0
	if base.B2i32(e9 == cg)|base.B2i32(cd == cg) != 0 {
		goto bD
	}
	bh = J
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
bG:
	ch = bh
bH:
	fd = m.G1
	if fd == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fn = m.G1
	if fn == 1 {
		f = c
		g = d
		h = ax
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 8
		goto a
	}
	ck = cj
	goto ao
bv:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(cb)))
	eY = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ay = eX
	cc = eY
	goto bw
bJ:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = J
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	cj = 0
	goto j
bx:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cd = e5
	goto by
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	J = ce
	cf = base.B2i32(ce == 0)
	goto bA
bB:
	if cf != 0 {
		goto k
	}
	if J&3 != 0 {
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e8&31 == 5 {
		ch = J
		goto bH
	}
k:
	goto bC
bD:
	m.StepsLeft = b - 1
	fa = Fn7537(m, J, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bJ
	}
	bh = fa
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh
	goto bG
bI:
	cj = ch
	goto j
ap:
	fp = *(*int32)(unsafe.Add(a, uint32(t)+28))
	az = fp
	goto aq
ar:
	cl = 0
	fr = m.G1
	if fr == 2 {
		goto bK
	}
	aA = az
	cn = cl
bL:
	fy = m.G1
	if fy != 0 {
		goto bM
	}
	bi = 0
bN:
	fz = m.G1
	fA = m.G1
	if fA == 2 {
		goto bO
	}
	co = cl
bP:
	if base.B2i32(fz == 0)|base.B2i32(co == 0) != 0 {
		goto bQ
	}
	bj = aA
bR:
	fJ = m.G1
	if fJ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fV = m.G1
	if fV == 1 {
		f = c
		g = d
		h = az
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 9
		goto a
	}
	K = cr
	goto as
bT:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aA
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bi
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	cr = 0
	goto l
bK:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(cm)))
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aA = fw
	cn = fx
	goto bL
bM:
	bi = cn
	goto bN
bO:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	co = fG
	goto bP
bQ:
	m.StepsLeft = b - 1
	fH = Fn4484(m, aA)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bT
	}
	bj = fH
	goto bR
bS:
	if bj < 0 {
		bk = bi
		goto m
	}
	cp = bj & 16777215
	fK = *(*int32)(unsafe.Add(a, _consts[9]))
	if fK <= cp {
		bk = 0
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cp<<4)+uint32(_consts[10])))
	bk = fL
m:
	cr = bk
	goto l
at:
	fX = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ag = base.B2i32(fX != 1)
	goto au
av:
	if ag != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+71))))
	if fZ&1 != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aB = f0
	goto aw
ax:
	cs = 0
	f2 = m.G1
	if f2 == 2 {
		goto bU
	}
	ah = aB
bV:
	f9 = m.G1
	if f9 == 2 {
		goto bW
	}
	ct = cs
bX:
	gg = m.G1
	gh = m.G1
	if gh != 0 {
		goto bY
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	cu = gi & 8
bZ:
	if cu != 0 {
		goto b0
	}
	cv = 1
b1:
	bl = 0
	gj = m.G1
	if base.B2i32(gj == bl)|base.B2i32(ct == bl) != 0 {
		goto b2
	}
	cw = bl
b3:
	if cw != 0 {
		goto b4
	}
	cx = ah
b5:
	gm = m.G1
	if gm == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gy = m.G1
	if gy == 1 {
		f = c
		g = d
		h = aB
		i = K
		j = q
		k = s
		l = p
		n = r
		o = 10
		goto a
	}
	u = cz
	goto ay
bU:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ah = f8
	goto bV
b7:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bm
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + cy
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = ah
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + cy
	cz = 0
	goto n
bW:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ct = gf
	goto bX
bY:
	cu = cs
	goto bZ
b0:
	cv = gg
	goto b1
b2:
	cw = cv
	goto b3
b4:
	bm = 0
	m.StepsLeft = b - 1
	gk = Fn9395(m, bm, ah, bm)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto b7
	}
	cx = gk
	goto b5
b6:
	cz = cx
	goto n
az:
	cA = u + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if gA&32 != 0 {
		goto b8
	}
	cB = cA
b9:
	gC = *(*int32)(unsafe.Add(a, uint32(u+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	L = gD
	A = cB
	v = gC
	goto aA
b8:
	gB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = gB
	goto b9
aB:
	cC = 0
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	aC = L
	cE = cC
cb:
	gM = m.G1
	if gM != 0 {
		goto cc
	}
	bn = 0
cd:
	gN = m.G1
	gO = m.G1
	if gO == 2 {
		goto ce
	}
	cF = cC
cf:
	if base.B2i32(gN == 0)|base.B2i32(cF == 0) != 0 {
		goto cg
	}
	bo = aC
ch:
	gX = m.G1
	if gX == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g9 = m.G1
	if g9 == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = p
		n = v
		o = 11
		goto a
	}
	B = cI
	goto aC
cj:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = 0
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aC
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bn
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	cI = 0
	goto o
ca:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 8
	gJ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cD)))
	gL = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aC = gK
	cE = gL
	goto cb
cc:
	bn = cE
	goto cd
ce:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cF = gU
	goto cf
cg:
	m.StepsLeft = b - 1
	gV = Fn4484(m, aC)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		goto cj
	}
	bo = gV
	goto ch
ci:
	if bo < 0 {
		bp = bn
		goto p
	}
	cG = bo & 16777215
	gY = *(*int32)(unsafe.Add(a, _consts[9]))
	if gY <= cG {
		bp = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cG<<4)+uint32(_consts[10])))
	bp = gZ
p:
	cI = bp
	goto o
aD:
	cJ = ha
	goto aE
aF:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 12) != 0 {
		goto ck
	}
cl:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 13) != 0 {
		goto cm
	}
	bF = d
cn:
	iw = m.G1
	if iw == 0 {
		cX = c
		bG = bF
		cY = L
		cZ = s
		goto aR
	}
	am = bF
	goto aG
ck:
	ai = 0
	hc = m.G1
	if hc == 2 {
		goto co
	}
	ak = 16860286
	Q = ai
	cK = ai
	cL = ai
	bq = ai
cp:
	hm = m.G1
	if hm == 2 {
		goto cq
	}
	aD = ai
cr:
	ht = m.G1
	if ht == 0 {
		goto cs
	}
	br = cK
	E = cL
ct:
	hx = m.G1
	if hx == 0 {
		goto cu
	}
	aE = br
cv:
	hy = m.G1
	cN = 0
	if base.B2i32(hy == cN)|base.B2i32(aD == cN) != 0 {
		goto cw
	}
	aF = aE
cx:
	hB = m.G1
	if hB == 0 {
		goto cy
	}
	aG = bq
cz:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aD == 1) != 0 {
		goto cA
	}
	bs = Q
cB:
	hG = m.G1
	if hG == 0 {
		goto cC
	}
	bt = ak
	bu = bs
	bv = aF
cD:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(aD == 2) != 0 {
		goto cE
	}
q:
	hM = m.G1
	if hM == 0 {
		goto cF
	}
r:
	hW = m.G1
	if hW == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 12
		goto a
	}
	goto cl
co:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 20
	hg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aj)))
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = hh
	Q = hl
	cK = hi
	cL = hj
	bq = hk
	goto cp
g:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = bA
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bz
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	goto r
cq:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aD = hs
	goto cr
cs:
	hu = m.G0
	cM = hu - 16
	m.G0 = cM
	m.StepsLeft = b - 1
	hv = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	br = base.B2i32(hw&-3 == 0)
	E = cM
	goto ct
cu:
	if br != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Q
	aE = E + 8
	goto cv
cw:
	m.StepsLeft = b - 1
	hz = Fn11001(m, aE)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		bw = ak
		bx = Q
		by = aE
		bz = bq
		bA = 0
		goto g
	}
	aF = hz
	goto cx
cy:
	hC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = hC
	goto cz
cA:
	m.StepsLeft = b - 1
	hE = Fn4967(m, 0, aF, aG, ak, Q)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hF = m.G1
	if hF == cO {
		bw = ak
		bx = Q
		by = aF
		bz = aG
		bA = cO
		goto g
	}
	bs = hE
	goto cB
cC:
	hH = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bs
	hI = *(*int32)(unsafe.Add(a, _consts[40]))
	bt = hH
	bu = hI
	bv = E + 12
	goto cD
cE:
	cP = 1
	m.StepsLeft = b - 1
	hK = Fn10856(m, bt, bu, cP, bv)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == cP {
		bw = bt
		bx = bu
		by = bv
		bz = aG
		bA = 2
		goto g
	}
	goto q
cF:
	m.G0 = E + 16
	goto r
cm:
	aH = 0
	hY = m.G1
	if hY == 2 {
		goto cG
	}
	aJ = aH
	bB = aH
	bC = B
	cQ = aH
cH:
	h7 = m.G1
	if h7 == 2 {
		goto cI
	}
	cR = aH
cJ:
	ie = m.G1
	if ie == 0 {
		goto cK
	}
	bD = bC
	bE = cQ
cL:
	ii = m.G1
	cS = 0
	if base.B2i32(ii == cS)|base.B2i32(cR == cS) != 0 {
		goto cM
	}
	cT = aJ
cN:
	il = m.G1
	if il == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iv = m.G1
	if iv == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 13
		goto a
	}
	bF = cU
	goto cn
cG:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 16
	h2 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = h3
	bB = h4
	bC = h5
	cQ = h6
	goto cH
cP:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bE
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	cU = 0
	goto s
cI:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	cR = id
	goto cJ
cK:
	ig = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	ih = Fn4480(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = ih
	bE = ig
	goto cL
cM:
	m.StepsLeft = b - 1
	ij = Fn9419(m, bE, aJ, bB, bD)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cP
	}
	cT = ij
	goto cN
cO:
	cU = cT
	goto s
aH:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(am+28))))
	i2 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = i2
	aL = base.B2i32(iy&14336 == 2048)
	R = t + 16
	S = am + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	iA = Fn10312(m, A, v, B, c, S, R, aL)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		f = c
		g = aL
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 14
		goto a
	}
	T = iA
	goto aK
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aM = iD
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn9447(m, aM, u)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = aM
		g = T
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 15
		goto a
	}
	goto aO
aP:
	cV = base.B2i32(T == 0)
	if T == 0 {
		c0 = cV
		c1 = T
		c2 = R
		c3 = u
		c4 = A
		c5 = S
		c6 = B
		c7 = v
		goto aY
	}
	cW = cV
	goto aQ
aS:
	m.G0 = t + 32
	m.StepsLeft = b
	return bG
aT:
	iJ = *(*int32)(unsafe.Add(a, _consts[58]))
	aU = iJ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4959(m, aU, 16862686, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = aU
		g = aN
		h = aO
		i = aP
		j = aQ
		k = aR
		l = aS
		n = aT
		o = 16
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	iO = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t))) = iO
	iP = *(*int32)(unsafe.Add(a, _consts[58]))
	bI = iP
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4959(m, bI, 16997276, t)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = bI
		g = c1
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = c7
		o = 17
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, bF, bG, bH, bI, bJ, u, bK, bL, bM, bN, bO, d, n, o, p int32
	var aX, bP, bQ, bR, bS, bT, bU, bV, e, bW, bX, aY, b, ai, bY, aZ int32
	var a0, a1, bZ, G, a2, aj, H, q, b0, I, b1, a3, a4, b2, b3, b4 int32
	var b5, b6, J, b7, b8, b9, ca, ak, al, K, a5, cb, cc, cd, ce, cf int32
	var cg, ch, a6, ci, cj, v, am, an, ck, a7, ao, cl, cm, a8, cn, co int32
	var cp, cq, cr, cs, ct, L, cu, cv, cw, a9, cx, ba, cy, w, cz, N int32
	var cA, cB, bb, cC, bc, cD, l, ap, aq, cE, ar, cF, cG, as, bd, be int32
	var at, O, r, cH, P, cI, bf, cJ, cK, cL, cM, cN, au, cO, cP, cQ int32
	var x, av, bg, cR, cS, cT, cU, cV, cW, cX, aw, cY, cZ, s, ax, ay int32
	var c0, bh, bi, c1, c2, az, c3, aA, c4, c5, aB, c6, bj, c7, c8, c9 int32
	var bk, bl, da, db, dc, dd, de, df, aC, dg, dh, di, dj, dk, y, dl int32
	var Q, dm, dn, do, bm, dp, R, S, T, dq, dr, ds, j, dt, aD, aE int32
	var bn, du, aF, z, U, t, dv, V, dw, bo, dx, dy, dz, dA, dB, W int32
	var dC, dD, dE, dF, aG, aH, X, bp, dG, dH, dI, dJ, dK, dL, dM, bq int32
	var dN, dO, A, aI, aJ, dP, br, aK, dQ, dR, bs, dS, dT, dU, dV, dW int32
	var dX, dY, Y, dZ, d0, d1, bt, d2, bu, d3, aL, aM, d4, Z, d5, d6 int32
	var d7, bv, d8, aa, ab, ac, d9, ea, eb, k, ec, aN, aO, bw, ed, aP int32
	var B, ad, C, ee, ae, ef, bx, eg, eh, ei, ej, ek, af, el, em, en int32
	var eo, aQ, aR, ag, by, ep, eq, er, es, et, eu, ev, bz, ew, ex, D int32
	var aS, aT, ey, bA, aU, ez, eA, bB, eB, eC, eD, eE, eF, eG, eH, ah int32
	var eI, eJ, eK, bC, eL, bD, eM, aV, bE, eN, aW, eO, eP, eQ, eR, f int32
	var g, h, i, eS, eT, eU, eV, eW, eX, E, eY, eZ, e0 int32
	_ = eP
	F = 0
	bF = m.G1
	if bF == 2 {
		goto j
	}
	d = l0
	n = l1
	o = l2
	p = l3
	aX = F
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	e = F
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	b = aX
	ai = F
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	a0 = F
	a1 = ai
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	aj = d
	H = n
	q = p
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	I = aj
u:
	b1 = m.G1
	a3 = 0
	if base.B2i32(b1 == a3)|base.B2i32(e == a3) != 0 {
		goto v
	}
	ba = I
w:
	cy = m.G1
	if cy == 0 {
		goto a
	}
	w = ba
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	N = H
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	bc = w
B:
	cD = m.G1
	if cD == 0 {
		goto a
	}
	l = bc
	ap = N
	aq = q
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	at = l
	O = ap
	r = aq
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	P = at
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	dk = m.G1
	if dk == 0 {
		goto a
	}
	y = P
J:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	Q = O
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	bm = y
N:
	dp = m.G1
	if dp == 0 {
		goto a
	}
	R = bm
	S = Q
	T = r
O:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	j = R
Q:
	dt = m.G1
	if dt == 0 {
		goto R
	}
	z = j
	U = S
	t = T
S:
	dv = m.G1
	if dv == 0 {
		goto T
	}
	V = U
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	bu = z
W:
	d3 = m.G1
	if d3 == 0 {
		goto a
	}
	aL = bu
	aM = V
X:
	d4 = m.G1
	if d4 == 0 {
		goto Y
	}
	Z = aL
Z:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	bv = Z
ab:
	d8 = m.G1
	if d8 == 0 {
		goto a
	}
	aa = bv
	ab = aM
	ac = t
ac:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	k = aa
ae:
	ec = m.G1
	if ec == 0 {
		goto af
	}
	B = k
	ad = ab
	C = ac
ag:
	ee = m.G1
	if ee == 0 {
		goto ah
	}
	ae = ad
ai:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	bD = B
ak:
	eM = m.G1
	if eM == 0 {
		goto a
	}
	aV = bD
	bE = ae
al:
	eN = m.G1
	if eN == 0 {
		goto am
	}
	aW = aV
an:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
a:
	eR = m.G1
	if eR == 0 {
		goto ap
	}
aq:
	m.StepsLeft = c
	return
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = bK
	n = bL
	o = bM
	p = bN
	aX = bO
	goto k
b:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = i
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
	m.StepsLeft = c
	return
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	e = bV
	goto m
n:
	bX = m.G0
	aY = bX - 32
	m.G0 = aY
	b = aY
	ai = base.B2i32(d == 0)
	goto o
p:
	if ai != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = aZ&31 - 1
	a1 = aZ
	goto q
r:
	switch a0 {
	case 0:
		l = d
		ap = n
		aq = p
		goto C
	case 1, 2:
		R = d
		S = n
		T = p
		goto O
	default:
		aa = d
		ab = n
		ac = p
		goto ac
	case 25:
	}
	if a1&127007 != 53274 {
		goto a
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = a2
	H = base.B2i32(a2&67108864 == G)
	q = d + 12
	goto s
t:
	if H != 0 {
		w = aj
		goto x
	}
	I = b + 4
	goto u
v:
	a4 = 0
	b2 = m.G1
	if b2 == 2 {
		goto ar
	}
	ak = q
	al = 4876
	K = I
	a5 = a4
as:
	cb = m.G1
	if cb == 2 {
		goto at
	}
	a6 = a4
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	am = al
	an = a5
aw:
	ck = m.G1
	a7 = 0
	if base.B2i32(ck == a7)|base.B2i32(a6 == a7) != 0 {
		goto ax
	}
	a8 = K
ay:
	cn = m.G1
	if cn == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		f = I
		g = H
		h = q
		i = 0
		goto b
	}
	ba = a9
	goto w
ar:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = b7
	al = b8
	K = b9
	a5 = ca
	goto as
aA:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ao
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	a9 = 0
	goto e
at:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	a6 = ch
	goto au
av:
	cj = m.G0
	v = cj - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	am = v + 8
	an = v
	goto aw
ax:
	ao = 0
	m.StepsLeft = c - 1
	cl = Fn9318(m, ak, 4364, ao, am, ao)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aA
	}
	a8 = cl
	goto ay
az:
	m.G0 = an + 16
	a9 = a8
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	N = b + 4
	goto z
A:
	m.StepsLeft = c - 1
	cB = Fn9227(m, w, 4877, N)
	a = m.M
	c = m.StepsLeft
	bb = 1
	cC = m.G1
	if cC == bb {
		f = w
		g = N
		h = q
		i = bb
		goto b
	}
	bc = cB
	goto B
D:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l+11))))
	if cF&96 != 0 {
		goto aB
	}
	as = l
aC:
	if as != 0 {
		goto aD
	}
	bd = 0
aE:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	at = be
	O = base.B2i32(be&67108864 == 0)
	r = bd
	goto E
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(l+12)))
	as = cG
	goto aC
aD:
	bd = as + 12
	goto aE
F:
	if O != 0 {
		y = at
		goto J
	}
	P = b + 4
	goto G
H:
	bf = 0
	cJ = m.G1
	if cJ == 2 {
		goto aF
	}
	x = r
	av = 4876
	bg = bf
aG:
	cR = m.G1
	if cR == 2 {
		goto aH
	}
	aw = bf
aI:
	cY = m.G1
	if cY == 0 {
		goto aJ
	}
	ax = av
	ay = bg
aK:
	c0 = m.G1
	bh = 0
	if base.B2i32(c0 == bh)|base.B2i32(aw == bh) != 0 {
		goto aL
	}
	az = x
aM:
	c3 = m.G1
	if c3 != 0 {
		goto aN
	}
	aA = base.B2i32(az == 0)
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	aB = aA
aQ:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	c8 = m.G1
	if c8 == 0 {
		goto aT
	}
aU:
	c9 = m.G1
	if c9 == 0 {
		goto aV
	}
f:
	dj = m.G1
	if dj == 1 {
		f = P
		g = O
		h = r
		i = 2
		goto b
	}
	goto I
aF:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(au)))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	x = cO
	av = cP
	bg = cQ
	goto aG
g:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bl
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bk
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ay
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto f
aH:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aw = cX
	goto aI
aJ:
	cZ = m.G0
	s = cZ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	ax = s + 4
	ay = s
	goto aK
aL:
	bi = 0
	m.StepsLeft = c - 1
	c1 = Fn9321(m, x, 2822, ax, bi)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		bk = x
		bl = bi
		goto g
	}
	az = c1
	goto aM
aN:
	aA = az
	goto aO
aP:
	if aA != 0 {
		goto aU
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[89]))
	aB = c5
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn4959(m, aB, 16842498, 0)
	a = m.M
	c = m.StepsLeft
	bj = 1
	c7 = m.G1
	if c7 == bj {
		bk = aB
		bl = bj
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = ay + 16
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Q = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	dn = Fn9227(m, y, 4877, Q)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		f = y
		g = Q
		h = r
		i = 3
		goto b
	}
	bm = dn
	goto N
P:
	m.StepsLeft = c - 1
	dr = Fn10532(m, R)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = R
		g = S
		h = T
		i = 4
		goto b
	}
	j = dr
	goto Q
R:
	if j == 0 {
		goto a
	}
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j&3 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if aE&31 != 26 {
		goto c
	}
	if aE&127002 == 53274 {
		goto c
	}
	if aE&131072 != 0 {
		goto aW
	}
	bn = 1610612736
aX:
	aF = bn
aY:
	z = j + 12
	U = base.B2i32(aF&67108864 == 0)
	t = aF
	goto S
c:
	du = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aF = du
	goto aY
aW:
	bn = 1879048193
	goto aX
T:
	if U != 0 {
		aL = z
		aM = U
		goto X
	}
	V = b + 4
	goto U
V:
	bo = 0
	dx = m.G1
	if dx == 2 {
		goto aZ
	}
	aG = z
	aH = 4876
	X = V
	bp = bo
a0:
	dG = m.G1
	if dG == 2 {
		goto a1
	}
	bq = bo
a2:
	dN = m.G1
	if dN == 0 {
		goto a3
	}
	aI = aH
	aJ = bp
a4:
	dP = m.G1
	br = 0
	if base.B2i32(dP == br)|base.B2i32(bq == br) != 0 {
		goto a5
	}
	bs = X
a6:
	dS = m.G1
	if dS == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d2 = m.G1
	if d2 == 1 {
		f = z
		g = V
		h = t
		i = 5
		goto b
	}
	bu = bt
	goto W
aZ:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aG = dC
	aH = dD
	X = dE
	bp = dF
	goto a0
a8:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aK
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	bt = 0
	goto h
a1:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bq = dM
	goto a2
a3:
	dO = m.G0
	A = dO - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	aI = A + 8
	aJ = A
	goto a4
a5:
	aK = 0
	m.StepsLeft = c - 1
	dQ = Fn9318(m, aG, 4364, aK, aI, aK)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto a8
	}
	bs = dQ
	goto a6
a7:
	m.G0 = aJ + 16
	bt = bs
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	Z = b + 4
	goto Z
aa:
	m.StepsLeft = c - 1
	d6 = Fn9227(m, t, 4877, Z)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = Z
		g = aM
		h = t
		i = 6
		goto b
	}
	bv = d6
	goto ab
ad:
	m.StepsLeft = c - 1
	ea = Fn10532(m, aa)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = aa
		g = ab
		h = ac
		i = 7
		goto b
	}
	k = ea
	goto ae
af:
	if k == 0 {
		goto a
	}
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aN)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k&3 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO&31 != 26 {
		goto d
	}
	if aO&127002 == 53274 {
		goto d
	}
	if aO&131072 != 0 {
		goto a9
	}
	bw = 1610612736
ba:
	aP = bw
bb:
	B = k + 12
	ad = base.B2i32(aP&67108864 == 0)
	C = aP
	goto ag
d:
	ed = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aP = ed
	goto bb
a9:
	bw = 1879048193
	goto ba
ah:
	if ad != 0 {
		aV = B
		bE = ad
		goto al
	}
	ae = b + 4
	goto ai
aj:
	bx = 0
	eg = m.G1
	if eg == 2 {
		goto bc
	}
	aQ = B
	aR = 4876
	ag = ae
	by = bx
bd:
	ep = m.G1
	if ep == 2 {
		goto be
	}
	bz = bx
bf:
	ew = m.G1
	if ew == 0 {
		goto bg
	}
	aS = aR
	aT = by
bh:
	ey = m.G1
	bA = 0
	if base.B2i32(ey == bA)|base.B2i32(bz == bA) != 0 {
		goto bi
	}
	bB = ag
bj:
	eB = m.G1
	if eB == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eL = m.G1
	if eL == 1 {
		f = B
		g = ae
		h = C
		i = 8
		goto b
	}
	bD = bC
	goto ak
bc:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	em = *(*int32)(unsafe.Add(a, uint32(af)+4))
	en = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aQ = el
	aR = em
	ag = en
	by = eo
	goto bd
bl:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = aU
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aT
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	bC = 0
	goto i
be:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bz = ev
	goto bf
bg:
	ex = m.G0
	D = ex - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	aS = D + 8
	aT = D
	goto bh
bi:
	aU = 0
	m.StepsLeft = c - 1
	ez = Fn9318(m, aQ, 4364, aU, aS, aU)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bl
	}
	bB = ez
	goto bj
bk:
	m.G0 = aT + 16
	bC = bB
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = b + 4
	goto an
ao:
	m.StepsLeft = c - 1
	eP = Fn9227(m, C, 4877, aW)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = aW
		g = bE
		h = C
		i = 9
		goto b
	}
	goto a
ap:
	m.G0 = b + 32
	goto aq
}
func Fn10563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, br, bs, bt, bu, bv, j, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, b, e, E, f, aC, aD, aE, F, aF, G, bG, bH, bI, bJ, bK int32
	var bL, bM, n, bN, aG, ad, aH, bO, bP, aI, ae, aJ, bQ, aK, H, B int32
	var O, af, bR, C, bS, aL, bT, aM, bU, bV, aN, bW, bX, aO, aP, g int32
	var bY, aQ, bZ, b0, P, ag, b1, ah, b2, b3, b4, b5, b6, ai, b7, b8 int32
	var b9, i, aR, aS, ca, cb, cc, cd, ce, cf, cg, aT, ch, ci, aU, aj int32
	var I, cj, ck, ak, cl, al, aV, cm, cn, am, aW, aX, co, cp, an, aY int32
	var cq, cr, aZ, Q, a0, ao, cs, a1, ct, cu, ap, cv, K, cw, a2, aq int32
	var cx, cy, cz, cA, cB, cC, cD, ar, cE, cF, cG, a3, a4, cH, a5, R int32
	var a6, a7, cI, L, cJ, cK, cL, a8, cM, S, cN, as, at, cO, cP, au int32
	var cQ, T, a9, cR, ba, U, bb, cS, bc, p, q, bd, cT, be, bf, bg int32
	var bh, cU, bi, bj, bk, cV, J, V, W, h, cW, bl, av, cX, cY, cZ int32
	var d, c0, aw, bm, bn, N, X, c1, Y, c2, c3, c4, r, c5, Z, c6 int32
	var ax, ay, c7, c8, az, c9, bo, aa, aA, D, da, aB, db, dc, dd, de int32
	var ab, bp, df, k, dg, ac, bq, dh, o, di, s, t, u, v, w, x int32
	var y, z, dj, dk, dl, dm, dn, do, l, dp, dq, dr int32
	A = 0
	br = m.G1
	if br == 2 {
		goto v
	}
	b = l0
	e = l1
	E = l2
	f = l3
	aC = A
	aD = A
	aE = A
	F = A
	aF = A
	G = A
w:
	bG = m.G1
	if bG == 2 {
		goto x
	}
	n = A
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	H = aC
	B = aD
	O = aE
	af = aF
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	C = O
C:
	bS = m.G1
	if C != 0 {
		goto D
	}
	aL = 1
E:
	if aL != 0 {
		goto F
	}
	g = H
G:
	bY = m.G1
	if bY == 0 {
		goto H
	}
	P = E
	ag = B
I:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	a5 = P
K:
	R = a5
	a6 = ag
L:
	if g != 0 {
		goto M
	}
	a7 = 0
N:
	cI = m.G1
	if cI != 0 {
		goto O
	}
	L = a7
P:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 2) != 0 {
		goto Q
	}
	a8 = R
R:
	cM = m.G1
	if cM != 0 {
		goto S
	}
	S = base.B2i32(f == 0)
T:
	cN = m.G1
	if cN == 0 {
		goto U
	}
	at = S
V:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
X:
	au = at
m:
	cQ = m.G1
	if cQ == 0 {
		goto Y
	}
	bc = au
	p = g
	q = L
	bd = C
Z:
	cT = m.G1
	if cT == 0 {
		goto aa
	}
	J = bc
	V = bd
	W = F
	h = G
ab:
	cW = m.G1
	if cW == 0 {
		goto ac
	}
	av = b
ad:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 4) != 0 {
		goto ae
	}
af:
	cZ = m.G1
	if cZ == 0 {
		o = h
		goto a
	}
	d = av
ag:
	c0 = m.G1
	if c0 == 0 {
		goto ah
	}
	N = V
	X = W
ai:
	c1 = m.G1
	if c1 == 0 {
		goto aj
	}
	Y = J
ak:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(n == 5) != 0 {
		goto al
	}
	r = p
am:
	c5 = m.G1
	if c5 == 0 {
		goto an
	}
	Z = Y
ao:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
	ay = Z
aq:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(n == 6) != 0 {
		goto ar
	}
as:
	az = ay
n:
	c9 = m.G1
	if c9 == 0 {
		goto at
	}
	aA = az
	D = r
au:
	da = m.G1
	if da == 0 {
		goto av
	}
	aB = aA
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
ay:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(n == 7) != 0 {
		goto az
	}
g:
	de = m.G1
	if de == 0 {
		goto aA
	}
aB:
	k = D
h:
	dg = m.G1
	if dg == 0 {
		goto aC
	}
aD:
	o = h
a:
	di = m.G1
	if di == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 40
	bv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	by = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = bw
	e = bF
	E = bx
	f = by
	aC = bz
	aD = bA
	aE = bB
	F = bC
	aF = bD
	G = bE
	goto w
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = z
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = y
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 40
	m.StepsLeft = c
	return 0
x:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto y
z:
	aG = 0
	ad = base.B2i32(b == aG) | base.B2i32(b&3 != aG)
	if ad != 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if aH&31 != 26 {
		goto o
	}
	if aH&127002 != 53274 {
		goto aF
	}
o:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if bO&96 == 0 {
		aI = b
		goto aG
	}
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aI = bP
aG:
	if ad != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae&31 != 26 {
		goto i
	}
	if ae&127002 == 53274 {
		goto i
	}
	if ae&131072 != 0 {
		goto aH
	}
	aJ = 1610612736
aI:
	aK = aJ
aJ:
	H = aI
	B = aK
	O = base.B2i32(e&67108864 == 0)
	af = ad
	goto A
i:
	bQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aK = bQ
	goto aJ
aH:
	aJ = 1879048193
	goto aI
B:
	if O != 0 {
		bc = E
		p = H
		q = B
		bd = O
		goto Z
	}
	C = B & 67108864
	goto C
D:
	aL = bS
	goto E
F:
	bT = m.G1
	aM = 0
	if base.B2i32(bT == aM)|base.B2i32(n == aM) != 0 {
		goto aK
	}
aL:
	bV = m.G1
	if bV != 0 {
		goto aM
	}
	if b == 0 {
		goto j
	}
	if b&3 != 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if aN&31 != 26 {
		goto j
	}
	if aN&127002 != 53274 {
		goto aN
	}
j:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if bW&96 == 0 {
		aO = b
		goto aO
	}
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aO = bX
aO:
	aP = aO
aP:
	g = aP
	goto G
aK:
	m.StepsLeft = c - 1
	Fn10571(m, b, H, B)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		s = b
		t = E
		u = H
		v = B
		w = C
		x = F
		y = G
		z = 0
		goto b
	}
	goto aL
aM:
	aP = H
	goto aP
H:
	if E != 0 {
		R = E
		a6 = B
		goto L
	}
	aQ = e & 524287 * 20
	bZ = *(*int32)(unsafe.Add(a, _consts[90]))
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ+bZ+4)))
	P = b0
	ag = aQ
	goto I
J:
	ah = 0
	b2 = m.G1
	if b2 == 2 {
		goto aQ
	}
	i = P
	aR = ah
	aS = ah
aR:
	ca = m.G1
	if ca == 2 {
		goto aS
	}
	aT = ah
aT:
	ch = m.G1
	if ch == 0 {
		goto aU
	}
	aj = aR
	I = aS
aV:
	cj = m.G1
	if cj == 0 {
		goto aW
	}
	ak = aj
aX:
	cl = m.G1
	if cl == 0 {
		goto aY
	}
	ao = ak
aZ:
	cs = m.G1
	a1 = 0
	if base.B2i32(cs == a1)|base.B2i32(aT == a1) != 0 {
		goto a0
	}
	ap = i
a1:
	cv = m.G1
	if cv == 0 {
		aq = ap
		goto p
	}
	K = ap
k:
	cw = m.G1
	if cw != 0 {
		goto a2
	}
	a2 = K<<4 | 15
a3:
	aq = a2
p:
	cx = m.G1
	if cx == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		s = b
		t = P
		u = g
		v = ag
		w = C
		x = F
		y = G
		z = a4
		goto b
	}
	a5 = a3
	goto K
aQ:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = b7
	aR = b9
	aS = b8
	goto aR
a5:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = I
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	a3 = 0
	goto q
aS:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aT = cg
	goto aT
aU:
	ci = m.G0
	aU = ci - 16
	m.G0 = aU
	aj = base.B2i32(uint32(i) < 175)
	I = aU
	goto aV
aW:
	if aj != 0 {
		aq = i
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, _consts[91]))
	ak = base.B2i32(uint32(ck) <= uint32(i))
	goto aX
aY:
	if ak != 0 {
		K = i
		goto k
	}
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = al
	aV = al + 20
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if cm&1 == 0 {
		goto a6
	}
	am = aV
a7:
	aW = 0
	aX = int32(uint32(i) >> 9)
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(co) <= uint32(aX) {
		Q = aW
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = *(*int32)(unsafe.Add(a, uint32(cp+aX<<2)))
	if an == 0 {
		Q = aW
		goto r
	}
	aY = an + 20
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if cq&1 != 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cr
a9:
	Q = aZ + i&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = I + 12
	if Q == 0 {
		K = i
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if a0 == 0 {
		K = i
		goto k
	}
	ao = a0
	goto aZ
a6:
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	am = cn
	goto a7
a8:
	aZ = aY
	goto a9
a0:
	m.StepsLeft = c - 1
	ct = Fn9850(m, ao)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto a5
	}
	ap = ct
	goto a1
a2:
	a2 = K
	goto a3
a4:
	m.G0 = I + 16
	a3 = aq
	goto q
M:
	a7 = g + 12
	goto N
O:
	L = a6
	goto P
Q:
	m.StepsLeft = c - 1
	cK = Fn9301(m, L, R, f)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		s = b
		t = R
		u = g
		v = L
		w = C
		x = F
		y = G
		z = 2
		goto b
	}
	a8 = cK
	goto R
S:
	S = a8
	goto T
U:
	if S != 0 {
		au = S
		goto m
	}
	as = f & 3
	if as != 0 {
		au = as
		goto m
	}
	at = as
	goto V
W:
	m.StepsLeft = c - 1
	Fn5526(m, g, f)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		s = b
		t = at
		u = g
		v = L
		w = C
		x = F
		y = G
		z = 3
		goto b
	}
	goto X
Y:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T&31 != 26 {
		goto c
	}
	if T&127002 == 53274 {
		goto c
	}
	if e&268435456 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T & -131078
s:
	ba = 255
	if b == g {
		o = ba
		goto a
	}
	if g == 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U&31 != 26 {
		goto d
	}
	if U&127002 == 53274 {
		goto d
	}
	if e&268435456 != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U & -131078
t:
	o = ba
	goto a
c:
	a9 = b + 8
	cR = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cR&1677197312 | e&-1677197313
	goto s
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = T | 131072
	goto s
d:
	bb = g + 8
	cS = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cS&1677197312 | e&-1677197313
	goto t
bb:
	*(*int32)(unsafe.Add(a, uint32(g))) = U | 131072
	goto t
aa:
	be = *(*int32)(unsafe.Add(a, _consts[90]))
	bf = 524287
	bg = 20
	bh = 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(be+e&bf*bg+bh))))
	bi = cU - 1
	bj = bi & 255
	bk = q&bf*bg + be
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bh))))
	J = bj
	V = bk
	W = base.B2i32(uint32(cV) <= uint32(bj))
	h = bi
	goto ab
ac:
	if W != 0 {
		d = b
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p+J<<2+12))) = f
	if f == 0 {
		o = h
		goto a
	}
	bl = f & 3
	if bl != 0 {
		o = h
		goto a
	}
	av = bl
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn5526(m, p, f)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		s = av
		t = J
		u = p
		v = q
		w = V
		x = W
		y = h
		z = 4
		goto b
	}
	goto af
ah:
	aw = int32(uint32(q)>>19) & 127
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(V+17))))
	if uint32(bm) < uint32(aw) {
		goto bc
	}
	bn = bm
bd:
	N = base.B2i32(uint32(J) < uint32(bn))
	X = aw
	goto ai
bc:
	bn = aw
	goto bd
aj:
	if N != 0 {
		aA = J
		D = p
		goto au
	}
	Y = d + 12
	goto ak
al:
	m.StepsLeft = c - 1
	c3 = Fn10574(m, d, p, q, e, f)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		s = d
		t = Y
		u = p
		v = q
		w = N
		x = X
		y = h
		z = 5
		goto b
	}
	r = c3
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	Z = base.B2i32(r == 0)
	goto ao
ap:
	if Z != 0 {
		az = Z
		goto n
	}
	ax = r & 3
	if ax != 0 {
		az = ax
		goto n
	}
	ay = ax
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn5526(m, d, r)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		s = d
		t = ay
		u = r
		v = q
		w = N
		x = X
		y = h
		z = 6
		goto b
	}
	goto as
at:
	bo = e&-1677721601 | 1073741824
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa&31 != 26 {
		goto e
	}
	if aa&127002 == 53274 {
		goto e
	}
	if bo&268435456 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa & -131078
u:
	k = r
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bo
	goto u
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa | 131072
	goto u
av:
	*(*int32)(unsafe.Add(a, uint32(D+aA<<2+12))) = f
	aB = base.B2i32(f == 0)
	goto aw
ax:
	if aB != 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	goto ay
az:
	m.StepsLeft = c - 1
	Fn5526(m, D, f)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		s = d
		t = aB
		u = D
		v = q
		w = N
		x = X
		y = h
		z = 7
		goto b
	}
	goto g
aA:
	if af != 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab&31 != 26 {
		goto l
	}
	if ab&127002 == 53274 {
		goto l
	}
	if e&268435456 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab & -131078
	k = D
	goto h
l:
	bp = d + 8
	df = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = df&1677197312 | e&-1744306177
	goto aB
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab | 131072
	k = D
	goto h
aC:
	if d == k {
		o = h
		goto a
	}
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if ac&31 != 26 {
		goto f
	}
	if ac&127002 == 53274 {
		goto f
	}
	if e&268435456 != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac & -131078
	o = h
	goto a
f:
	bq = k + 8
	dh = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = e&-1744306177 | dh&1677197312
	goto aD
bg:
	*(*int32)(unsafe.Add(a, uint32(k))) = ac | 131072
	o = h
	goto a
aE:
	m.StepsLeft = c
	return o & 255
}
func Fn10620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, eX, eY, eZ, e0, e1, w, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var as, cq, cr, cs, ct, cu, cv, cw, cx, fb, fc, fd, fe, ff, fg, fh int32
	var e, fi, fj, cy, bD, z, fk, cz, u, G, Z, at, cA, f, d, c int32
	var fl, au, fm, cB, fn, fo, bE, fp, g, fq, cC, cD, cE, fr, cF, fs int32
	var A, r, ft, fu, cG, fv, H, fw, av, fx, cH, fy, aw, cI, ax, bF int32
	var fz, ay, fA, fB, fC, fD, fE, az, fF, fG, fH, fI, B, N, aa, cJ int32
	var fJ, fK, fL, fM, fN, fO, fP, bG, fQ, O, fR, fS, cK, cL, cM, aA int32
	var aB, fT, bH, cN, fU, cO, fV, fW, fX, cP, fY, cQ, aC, aD, fZ, f0 int32
	var bI, f1, cR, f2, f3, cS, cT, cU, cV, f4, f5, f6, f7, f8, f9, aE int32
	var ga, gb, gc, cW, gd, v, ge, gf, aF, gg, aG, gh, gi, gj, gk, gl int32
	var aH, gm, gn, gp, gq, C, P, ab, cX, gr, gs, gt, gu, gv, gw, gx int32
	var bJ, gy, Q, gz, gA, cY, cZ, c0, aI, aJ, gB, bK, c1, gC, c2, gD int32
	var gE, gF, c3, gG, c4, aK, aL, gH, gI, bL, gJ, c5, gK, gL, c6, c7 int32
	var c8, c9, gM, gN, gO, gP, gQ, gR, aM, gS, gT, gU, da, gV, D, gW int32
	var gX, gY, R, gZ, g0, aN, g1, ac, g2, g3, g4, g5, g6, ad, g7, g8 int32
	var g9, ha, E, ae, db, dc, hb, hc, hd, he, hf, hg, hh, bM, hi, hj int32
	var bN, dd, bO, S, bP, hk, hl, de, df, dg, aO, aP, hm, bQ, dh, hn int32
	var di, ho, hp, hq, dj, hr, dk, dl, aQ, aR, hs, dm, ht, hu, dn, do int32
	var dp, hv, hw, hx, hy, hz, hA, af, hB, hC, hD, dq, hE, aS, hF, hG int32
	var hH, dr, aT, I, T, hI, ds, aU, hJ, dt, hK, hL, hM, hN, hO, du int32
	var hP, hQ, aV, dv, hR, hS, hT, hU, hV, hW, hX, dw, hY, hZ, aW, aX int32
	var h0, dx, h1, h2, dy, h3, h4, h5, h6, h7, h8, h9, dz, ia, ib, ic int32
	var dA, id, bR, ie, aY, ig, bS, ih, ii, ij, ik, il, bT, im, in, io int32
	var ag, dB, dC, ip, iq, ir, is, it, iu, iv, dD, iw, dE, ix, aZ, a0 int32
	var iy, dF, bU, iz, iA, J, iB, bV, dG, iC, dH, dI, iD, iE, iF, iG int32
	var iH, iI, bW, iJ, iK, iL, dJ, iM, a1, iN, dK, iO, iP, iQ, iR, iS int32
	var dL, iT, iU, a2, dM, iV, iW, iX, iY, iZ, i0, i1, dN, i2, i3, a3 int32
	var a4, i4, dO, i5, i6, dP, i7, i8, i9, ja, jb, jc, jd, dQ, je, jf int32
	var jg, dR, jh, bX, ji, a5, bY, bZ, jj, dS, jk, dT, dU, a6, ah, F int32
	var s, jl, jm, ai, dV, jn, U, jo, jp, jq, jr, js, aj, jt, ju, jv int32
	var jw, jx, dW, dX, dY, b0, a7, jy, jz, jA, jB, jC, jD, jE, a8, jF int32
	var jG, dZ, jH, jI, ak, a9, ba, jJ, d0, jK, d1, jL, jM, b1, jN, bb int32
	var jO, d2, bc, jP, jQ, d3, jR, al, jS, d4, d5, b2, b3, jT, jU, jV int32
	var d6, jW, d7, jX, b4, b5, b6, b7, jY, jZ, j0, j1, j2, j3, am, j4 int32
	var j5, j6, d8, j7, b8, j8, d9, j9, ea, bd, V, ka, eb, be, kb, ec int32
	var kc, kd, ke, kf, kg, ed, kh, ki, bf, ee, kj, kk, kl, km, kn, ko int32
	var kp, ef, kq, kr, bg, bh, ks, eg, kt, ku, eh, kv, kw, kx, ky, kz int32
	var kA, kB, ei, kC, kD, kE, ej, kF, b9, kG, bi, kH, ca, kI, kJ, kK int32
	var kL, kM, cb, kN, kO, kP, an, ek, el, kQ, kR, kS, kT, kU, kV, kW int32
	var em, kX, en, kY, bj, bk, kZ, eo, cc, k0, k1, K, k2, cd, ep, k3 int32
	var eq, er, k4, k5, k6, k7, k8, k9, ce, la, lb, lc, es, ld, bl, le int32
	var et, lf, lg, lh, li, lj, eu, lk, ll, bm, ev, lm, ln, lo, lp, lq int32
	var lr, ls, ew, lt, lu, bn, bo, lv, ex, lw, lx, ey, ly, lz, lA, lB int32
	var lC, lD, lE, ez, lF, lG, lH, eA, lI, cf, lJ, t, bp, bq, ao, lK int32
	var lL, cg, lM, eB, ch, eC, br, ci, lN, cj, lO, lP, lQ, lR, lS, eD int32
	var lT, lU, eE, eF, lV, lW, lX, lY, lZ, l4, l5, eG, l6, l7, eH, l8 int32
	var bs, bt, l9, ma, eI, bu, mb, eJ, mc, md, eK, ck, me, mf, mg, mh int32
	var mi, mj, mk, eL, ml, mm, mn, eM, mo, x, mp, mq, eN, mr, eO, W int32
	var bv, ms, cl, mt, mu, bw, ap, aq, mv, mw, mx, eP, my, mz, eQ, bx int32
	var X, by, eR, mA, eS, cm, cn, co, bz, mB, cp, eT, eU, bA, mC, eV int32
	var Y, mD, h, i, j, k, l, n, o, p, q, mE, mF, mG, mH, mI int32
	var mJ, y, mK, mL, mM int32
	var mN, mO, mP, ar, mQ, bB, mR, bC, eW int64
	L = 0
	eX = m.G1
	if eX == 2 {
		goto C
	}
	as = l0
	cq = l1
	cr = l2
	cs = l3
	ct = L
	cu = L
	cv = L
	cw = L
	cx = L
D:
	fb = m.G1
	if fb == 2 {
		goto E
	}
	e = L
F:
	fi = m.G1
	if fi == 0 {
		goto G
	}
	bD = ct
	z = cv
H:
	fk = m.G1
	if bD != 0 {
		goto I
	}
	cz = 1
J:
	if cz == 0 {
		bA = as
		goto c
	}
	u = as
	G = cq
	Z = cr
	at = cs
	cA = bD
	f = cu
	d = cw
	c = cx
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl != 0 {
		goto L
	}
	au = z + 12
M:
	fm = m.G1
	cB = 0
	if base.B2i32(fm == cB)|base.B2i32(e == cB) != 0 {
		goto N
	}
	bE = au
O:
	fp = m.G1
	if fp != 0 {
		goto P
	}
	g = base.B2i32(bE == 0)
Q:
	fq = m.G1
	if fq == 0 {
		goto R
	}
	A = Z
	r = at
S:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	H = u
U:
	fw = m.G1
	if fw != 0 {
		goto V
	}
	av = base.B2i32(H == 0)
W:
	fx = m.G1
	if fx == 0 {
		goto X
	}
	ax = H
	bF = av
Y:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	v = ax
aa:
	ge = m.G1
	if ge == 0 {
		goto ab
	}
	aF = bF
ac:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	D = aF
ae:
	gW = m.G1
	if gW == 0 {
		goto af
	}
	R = A
ag:
	gZ = m.G1
	if gZ == 0 {
		goto ah
	}
	aN = D
ai:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 4) != 0 {
		goto aj
	}
	aS = aN
ak:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	aT = v
	I = aS
	T = R
am:
	hI = m.G1
	if hI == 0 {
		goto an
	}
	aU = aT
ao:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	bR = aU
aq:
	ie = m.G1
	if ie == 0 {
		Y = bR
		goto b
	}
	aY = bR
ar:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	a1 = aY
at:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	bX = a1
av:
	ji = m.G1
	if ji == 0 {
		Y = bX
		goto b
	}
	a5 = bX
	bY = I
	bZ = T
j:
	jj = m.G1
	if jj == 0 {
		goto aw
	}
	dT = a5
	dU = r
ax:
	a6 = dT
	ah = bY
	F = bZ
	s = dU
d:
	jl = m.G1
	jm = m.G1
	if jm != 0 {
		goto ay
	}
	ai = base.B2i32(s != 2)
az:
	if ai != 0 {
		goto aA
	}
	dV = 1
aB:
	if dV != 0 {
		goto aC
	}
	d9 = ai
aD:
	j9 = m.G1
	if j9 == 0 {
		goto aE
	}
	bd = d9
	V = ah
aF:
	ka = m.G1
	if ka == 0 {
		goto aG
	}
	be = bd
aH:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
	b9 = be
aJ:
	kG = m.G1
	if kG == 0 {
		Y = b9
		goto b
	}
	bi = b9
aK:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
	bl = bi
aM:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	cf = bl
aO:
	lJ = m.G1
	if lJ == 0 {
		Y = cf
		goto b
	}
	t = cf
	bp = V
	bq = F
	ao = s
aP:
	lK = m.G1
	if lK == 0 {
		goto aQ
	}
	cg = g
aR:
	lM = m.G1
	if lM == 0 {
		goto aS
	}
	br = cg
	ci = f
aT:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(e == 12) != 0 {
		goto aU
	}
	x = ci
aV:
	mp = m.G1
	if mp == 0 {
		goto aW
	}
	W = d
	bv = c
aX:
	ms = m.G1
	if ms == 0 {
		goto aY
	}
	bw = br
	ap = x
	aq = bv
aZ:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
	eP = bw
a1:
	my = m.G1
	if my == 0 {
		goto a2
	}
	eQ = W
a3:
	bx = ap
	X = eQ
	by = aq
e:
	if X != 0 {
		goto a4
	}
	eR = t + 16
a5:
	mA = m.G1
	if mA != 0 {
		goto a6
	}
	eS = eR
a7:
	cm = bx
	cn = X
	co = by
	bz = eS
k:
	mB = m.G1
	if mB == 0 {
		goto a8
	}
	eU = bz
a9:
	bA = eU
c:
	mC = m.G1
	if mC != 0 {
		goto ba
	}
	eV = 2
bb:
	Y = eV
b:
	mD = m.G1
	if mD == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 36
	e1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	as = e2
	cq = fa
	cr = e3
	cs = e4
	ct = e5
	cu = e6
	cv = e7
	cw = e8
	cx = e9
	goto D
a:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = q
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 36
	m.StepsLeft = b
	return 0
E:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	e = fh
	goto F
G:
	fj = m.G0
	cy = fj - 32
	m.G0 = cy
	bD = base.B2i32(as&-3 == 0)
	z = cy
	goto H
I:
	cz = fk
	goto J
L:
	au = cA
	goto M
N:
	m.StepsLeft = b - 1
	fn = Fn10625(m, u, G, au)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = u
		i = G
		j = Z
		k = at
		l = au
		n = f
		o = d
		p = c
		q = 0
		goto a
	}
	bE = fn
	goto O
P:
	g = bE
	goto Q
R:
	if g != 0 {
		t = u
		bp = G
		bq = Z
		ao = at
		goto aP
	}
	cC = 0
	cD = base.B2i32(Z == cC)
	if cD == cC {
		goto bd
	}
	cF = cD
be:
	fs = *(*int32)(unsafe.Add(a, uint32(z)+24))
	A = cF
	r = fs
	goto S
bd:
	cE = *(*int32)(unsafe.Add(a, _consts[93]))
	fr = base.B2i32(cE == u)
	if cE == u {
		bA = u
		goto c
	}
	cF = fr
	goto be
T:
	m.StepsLeft = b - 1
	fu = Fn10596(m, u, G)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fv = m.G1
	if fv == cG {
		h = u
		i = G
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = cG
		goto a
	}
	H = fu
	goto U
V:
	av = G
	goto W
X:
	if av != 0 {
		a6 = H
		ah = av
		F = A
		s = r
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H+8)))
	fy = base.B2i32(cH != 10)
	if cH != 10 {
		a6 = H
		ah = fy
		F = A
		s = r
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cI = base.B2i32(aw == 0)
	if aw == 0 {
		a6 = aw
		ah = cI
		F = A
		s = r
		goto d
	}
	ax = aw
	bF = cI
	goto Y
Z:
	ay = 0
	fA = m.G1
	if fA == 2 {
		goto bf
	}
	B = ax
	N = 19479944
	aa = ay
	cJ = ay
bg:
	fJ = m.G1
	if fJ == 2 {
		goto bh
	}
	bG = ay
bi:
	fQ = m.G1
	if fQ != 0 {
		goto bj
	}
	O = base.B2i32(B == 0)
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
	cM = ay
	aA = aa
	aB = O
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
bo:
	fU = m.G1
	cO = 0
	if base.B2i32(fU == cO)|base.B2i32(bG == cO) != 0 {
		goto bp
	}
bq:
	fW = m.G1
	if fW == 0 {
		goto br
	}
bs:
	fX = m.G1
	if fX == 0 {
		goto bt
	}
	aC = aA
	aD = aB
f:
	fZ = m.G1
	if fZ == 0 {
		goto bu
	}
	bI = N
bv:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(bG == 1) != 0 {
		goto bw
	}
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gd = m.G1
	if gd == 1 {
		h = ax
		i = bF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 2
		goto a
	}
	v = cW
	goto aa
bf:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(az)))
	fG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(az)+12))
	B = fF
	N = fG
	aa = fI
	cJ = fH
	goto bg
m:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cV
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cT
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cW = 0
	goto l
bh:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bG = fP
	goto bi
bj:
	O = cJ
	goto bk
bl:
	if O != 0 {
		aC = aa
		aD = O
		goto f
	}
	if B&3 != 0 {
		aC = aa
		aD = O
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(B)))
	if fS&31 != 12 {
		aC = aa
		aD = O
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cL = cK & -2
	cM = cL
	aA = cK
	aB = cL
	goto bm
bn:
	bH = cM
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == bH {
		goto bs
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if cN != 0 {
		bH = cN
		goto bz
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4999(m, aB, N)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		cS = N
		cT = aA
		cU = aB
		cV = 0
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cP = B + 20
	if aA&1 != 0 {
		goto bA
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fY
bB:
	cW = cQ
	goto l
bA:
	cQ = cP
	goto bB
bu:
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	bI = f0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5000(m, B, bI)
	a = m.M
	b = m.StepsLeft
	cR = 1
	f2 = m.G1
	if f2 == cR {
		cS = bI
		cT = aC
		cU = aD
		cV = cR
		goto m
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aF = gf
	goto ac
ad:
	aG = 0
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	C = aF
	P = 19480008
	ab = aG
	cX = aG
bD:
	gr = m.G1
	if gr == 2 {
		goto bE
	}
	bJ = aG
bF:
	gy = m.G1
	if gy != 0 {
		goto bG
	}
	Q = base.B2i32(C == 0)
bH:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	c0 = aG
	aI = ab
	aJ = Q
bJ:
	gB = m.G1
	if gB == 0 {
		goto bK
	}
bL:
	gC = m.G1
	c2 = 0
	if base.B2i32(gC == c2)|base.B2i32(bJ == c2) != 0 {
		goto bM
	}
bN:
	gE = m.G1
	if gE == 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
	aK = aI
	aL = aJ
g:
	gH = m.G1
	if gH == 0 {
		goto bR
	}
	bL = P
bS:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bJ == 1) != 0 {
		goto bT
	}
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		h = v
		i = aF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 3
		goto a
	}
	D = da
	goto ae
bC:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aH)))
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	C = gm
	P = gn
	ab = gq
	cX = gp
	goto bD
o:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = c9
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = C
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = c7
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	da = 0
	goto n
bE:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bJ = gx
	goto bF
bG:
	Q = cX
	goto bH
bI:
	if Q != 0 {
		aK = ab
		aL = Q
		goto g
	}
	if C&3 != 0 {
		aK = ab
		aL = Q
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	if gA&31 != 12 {
		aK = ab
		aL = Q
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C+16)))
	cZ = cY & -2
	c0 = cZ
	aI = cY
	aJ = cZ
	goto bJ
bK:
	bK = c0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == bK {
		goto bP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bK+52)))
	if c1 != 0 {
		bK = c1
		goto bW
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4999(m, aJ, P)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		c6 = P
		c7 = aI
		c8 = aJ
		c9 = 0
		goto o
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	c3 = C + 20
	if aI&1 != 0 {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = gG
bY:
	da = c4
	goto n
bX:
	c4 = c3
	goto bY
bR:
	gI = *(*int32)(unsafe.Add(a, uint32(P)))
	bL = gI
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5000(m, C, bL)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	gK = m.G1
	if gK == c5 {
		c6 = bL
		c7 = aK
		c8 = aL
		c9 = c5
		goto o
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if D == 0 {
		goto p
	}
	mN = *(*int64)(unsafe.Add(a, uint32(D+8)))
	gX = *(*int32)(unsafe.Add(a, _consts[49]))
	mO = *(*int64)(unsafe.Add(a, uint32(gX+192)))
	if mN == mO {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(D+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 2
p:
	gY = *(*int32)(unsafe.Add(a, uint32(v+28)))
	R = base.B2i32(gY == 10)
	goto ag
ah:
	if R != 0 {
		a5 = v
		bY = D
		bZ = R
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aN = g0
	goto ai
aj:
	ac = 0
	g2 = m.G1
	if g2 == 2 {
		goto bZ
	}
	E = aN
	ae = ac
	db = ac
	dc = ac
	ar = 0
b0:
	hb = m.G1
	if hb == 2 {
		goto b1
	}
	bM = ac
b2:
	hi = m.G1
	if hi == 0 {
		goto b3
	}
	bO = ac
	S = db
	bP = dc
b4:
	hk = m.G1
	if hk == 0 {
		goto b5
	}
	dg = bO
	aO = ae
	aP = S
	bB = ar
b6:
	hm = m.G1
	if hm == 0 {
		goto b7
	}
b8:
	hn = m.G1
	di = 0
	if base.B2i32(hn == di)|base.B2i32(bM == di) != 0 {
		goto b9
	}
ca:
	hp = m.G1
	if hp == 0 {
		goto cb
	}
cc:
	hq = m.G1
	if hq == 0 {
		goto cd
	}
	aQ = aO
	aR = aP
	bC = bB
h:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bM == 1) != 0 {
		goto ce
	}
cf:
	hu = m.G1
	if hu == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hE = m.G1
	if hE == 1 {
		h = v
		i = aN
		j = R
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 4
		goto a
	}
	aS = dq
	goto ak
bZ:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 24
	g6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mP = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	E = g7
	ae = ha
	db = g8
	dc = g9
	ar = mP
	goto b0
r:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dp
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dn
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 24
	dq = 0
	goto q
b1:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bM = hh
	goto b2
b3:
	hj = m.G0
	bN = hj - 16
	m.G0 = bN
	m.StepsLeft = b - 1
	dd = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dd
	bO = dd
	S = base.B2i32(E == 0)
	bP = bN
	goto b4
b5:
	if S != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	if E&3 != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(E)))
	if hl&31 != 12 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(bO+32)))
	de = *(*int32)(unsafe.Add(a, uint32(E+16)))
	df = de & -2
	dg = df
	aO = de
	aP = df
	bB = mQ
	goto b6
b7:
	bQ = dg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ == 19475808 {
		goto cc
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bQ+52)))
	if dh != 0 {
		bQ = dh
		goto ch
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn4999(m, aP, 19475808)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		dn = aO
		do = aP
		eW = bB
		dp = 0
		goto r
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dj = E + 20
	if aO&1 != 0 {
		goto ci
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = hr
cj:
	mR = *(*int64)(unsafe.Add(a, uint32(dk)))
	m.G0 = bP + 16
	if bB == mR {
		goto ck
	}
	dl = 0
cl:
	dq = dl
	goto q
ci:
	dk = dj
	goto cj
ck:
	dl = 6
	goto cl
ce:
	m.StepsLeft = b - 1
	Fn5000(m, E, 16782526)
	a = m.M
	b = m.StepsLeft
	dm = 1
	ht = m.G1
	if ht == dm {
		dn = aQ
		do = aR
		eW = bC
		dp = dm
		goto r
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hG = base.B2i32(aS&-3 == 0)
	if aS&-3 == 0 {
		a5 = v
		bY = hG
		bZ = R
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(v+36)))
	dr = *(*int32)(unsafe.Add(a, uint32(v+40)))
	aT = dr
	I = hH
	T = base.B2i32(dr+1073741824 < 0)
	goto am
an:
	if T != 0 {
		aY = aT
		goto ar
	}
	ds = 1
	aU = aT<<(uint(ds)%32) | ds
	goto ao
ap:
	dt = 0
	hK = m.G1
	if hK == 2 {
		goto cm
	}
	aV = aU
	dv = dt
cn:
	hR = m.G1
	if hR == 2 {
		goto co
	}
	dw = dt
cp:
	hY = m.G1
	if hY == 0 {
		goto cq
	}
	aX = dv
cr:
	h0 = m.G1
	dx = 0
	if base.B2i32(h0 == dx)|base.B2i32(dw == dx) != 0 {
		goto cs
	}
	dy = aV
ct:
	h3 = m.G1
	if h3 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	id = m.G1
	if id == 1 {
		h = aU
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 5
		goto a
	}
	bR = dA
	goto aq
cm:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(du)))
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	aV = hP
	dv = hQ
	goto cn
cv:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aV
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aX
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	dA = 0
	goto s
co:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dw = hX
	goto cp
cq:
	hZ = m.G0
	aW = hZ - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = I
	aX = aW
	goto cr
cs:
	m.StepsLeft = b - 1
	h1 = Fn3889(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cv
	}
	dy = h1
	goto ct
cu:
	m.G0 = aX + 16
	dA = dy
	goto s
as:
	bS = 0
	ih = m.G1
	if ih == 2 {
		goto cw
	}
	ag = aY
	dB = bS
	dC = bS
cx:
	ip = m.G1
	if ip == 2 {
		goto cy
	}
	dD = bS
cz:
	iw = m.G1
	if iw == 0 {
		goto cA
	}
	aZ = dB
	a0 = dC
cB:
	iy = m.G1
	dF = 0
	if base.B2i32(iy == dF)|base.B2i32(dD == dF) != 0 {
		goto cC
	}
	J = aZ
cD:
	iB = m.G1
	if iB == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iM = m.G1
	if iM == 1 {
		h = aY
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 6
		goto a
	}
	a1 = dJ
	goto at
cw:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bT)))
	in = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ag = im
	dB = in
	dC = io
	goto cx
cF:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ag
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = a0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	dJ = 0
	goto t
cy:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	dD = iv
	goto cz
cA:
	dE = ag >> 31
	ix = *(*int32)(unsafe.Add(a, _consts[42]))
	aZ = ix
	a0 = dE ^ ag - dE
	goto cB
cC:
	bU = 1
	m.StepsLeft = b - 1
	iz = Fn4097(m, aZ, bU, bU)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == bU {
		goto cF
	}
	J = iz
	goto cD
cE:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if bV&16384 != 0 {
		goto cG
	}
	iC = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = a0
	dH = bV
	dI = 1
cH:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = dI
	if ag < 0 {
		goto cI
	}
cJ:
	dJ = J
	goto t
cG:
	dG = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	dH = dG
	dI = a0
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(J))) = dH & -8193
	goto cJ
au:
	dK = 0
	iO = m.G1
	if iO == 2 {
		goto cK
	}
	a2 = a1
	dM = dK
cL:
	iV = m.G1
	if iV == 2 {
		goto cM
	}
	dN = dK
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	a4 = dM
cP:
	i4 = m.G1
	dO = 0
	if base.B2i32(i4 == dO)|base.B2i32(dN == dO) != 0 {
		goto cQ
	}
	dP = a2
cR:
	i7 = m.G1
	if i7 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jh = m.G1
	if jh == 1 {
		h = a1
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 7
		goto a
	}
	bX = dR
	goto av
cK:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(dL)))
	iU = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	a2 = iT
	dM = iU
	goto cL
cT:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a2
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = a4
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 8
	dR = 0
	goto u
cM:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	dN = i1
	goto cN
cO:
	i3 = m.G0
	a3 = i3 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = I
	a4 = a3
	goto cP
cQ:
	m.StepsLeft = b - 1
	i5 = Fn3889(m, 2, a4)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cT
	}
	dP = i5
	goto cR
cS:
	m.G0 = a4 + 16
	dR = dP
	goto u
aw:
	dS = a5 + 20
	jk = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = dS
	dU = jk
	goto ax
ay:
	ai = a6
	goto az
aA:
	dV = jl
	goto aB
aC:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(e == 8) != 0 {
		goto cU
	}
	b8 = ai
cV:
	j8 = m.G1
	if j8 == 0 {
		Y = b8
		goto b
	}
	d9 = b8
	goto aD
cU:
	U = 0
	jo = m.G1
	if jo == 2 {
		goto cW
	}
	dW = U
	dX = U
	dY = U
	b0 = U
	a7 = U
cX:
	jy = m.G1
	if jy == 2 {
		goto cY
	}
	a8 = U
cZ:
	jF = m.G1
	if jF == 0 {
		goto c0
	}
	ak = dW
	a9 = dX
	ba = dY
c1:
	jJ = m.G1
	if a9 != 0 {
		goto c2
	}
	d0 = 1
c3:
	if d0 != 0 {
		goto c4
	}
	bb = ak
c5:
	jO = m.G1
	if jO == 0 {
		goto c6
	}
	bc = a9
c7:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(a8 == 1) != 0 {
		goto c8
	}
	al = bb
c9:
	jS = m.G1
	if jS == 0 {
		goto da
	}
	b2 = bc
	b3 = a7
db:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a8 == 2) != 0 {
		goto dc
	}
	d6 = b0
dd:
	jW = m.G1
	if jW == 0 {
		goto de
	}
df:
	d7 = al
dg:
	jX = m.G1
	if jX == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j7 = m.G1
	if j7 == 1 {
		h = ai
		i = ah
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 8
		goto a
	}
	b8 = d8
	goto cV
cW:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 20
	js = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aj)))
	ju = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dW = jt
	dX = jx
	dY = ju
	b0 = jw
	a7 = jv
	goto cX
i:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = b7
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = b0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 20
	d8 = 0
	goto v
cY:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	a8 = jE
	goto cZ
c0:
	jG = m.G0
	dZ = jG - 16
	m.G0 = dZ
	jH = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	jI = Fn5675(m, 24)
	a = m.M
	b = m.StepsLeft
	ak = jH
	a9 = base.B2i32(jI == 0)
	ba = dZ
	goto c1
c2:
	d0 = jJ
	goto c3
c4:
	jK = m.G1
	d1 = 0
	if base.B2i32(jK == d1)|base.B2i32(a8 == d1) != 0 {
		goto di
	}
	b1 = ak
dj:
	jN = m.G1
	if jN == 0 {
		d7 = b1
		goto dg
	}
	bb = b1
	goto c5
di:
	m.StepsLeft = b - 1
	jL = Fn5522(m, ak, 8199, 24)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		b4 = ak
		b5 = a9
		b6 = a7
		b7 = 0
		goto i
	}
	b1 = jL
	goto dj
c6:
	m.StepsLeft = b - 1
	d2 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = d2
	bc = d2
	goto c7
c8:
	m.StepsLeft = b - 1
	jQ = Fn5521(m, bc, bb, 7, 24)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	jR = m.G1
	if jR == d3 {
		b4 = bb
		b5 = bc
		b6 = a7
		b7 = d3
		goto i
	}
	al = jQ
	goto c9
da:
	d4 = al + 20
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = al + 12
	*(*int64)(unsafe.Add(a, uint32(d5))) = 0
	b2 = d4
	b3 = d5
	goto db
dc:
	m.StepsLeft = b - 1
	jU = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		b4 = al
		b5 = b2
		b6 = b3
		b7 = 2
		goto i
	}
	d6 = jU
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d6
	goto df
dh:
	m.G0 = ba + 16
	d8 = d7
	goto v
aE:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bd = ea
	V = base.B2i32(ea+1073741824 < 0)
	goto aF
aG:
	if V != 0 {
		bi = bd
		goto aK
	}
	eb = 1
	be = bd<<(uint(eb)%32) | eb
	goto aH
aI:
	ec = 0
	kc = m.G1
	if kc == 2 {
		goto dk
	}
	bf = be
	ee = ec
dl:
	kj = m.G1
	if kj == 2 {
		goto dm
	}
	ef = ec
dn:
	kq = m.G1
	if kq == 0 {
		goto do
	}
	bh = ee
dp:
	ks = m.G1
	eg = 0
	if base.B2i32(ks == eg)|base.B2i32(ef == eg) != 0 {
		goto dq
	}
	eh = bf
dr:
	kv = m.G1
	if kv == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kF = m.G1
	if kF == 1 {
		h = be
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 9
		goto a
	}
	b9 = ej
	goto aJ
dk:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(ed)))
	ki = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	bf = kh
	ee = ki
	goto dl
dt:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = 0
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = bh
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 8
	ej = 0
	goto w
dm:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	ef = kp
	goto dn
do:
	kr = m.G0
	bg = kr - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = s
	bh = bg
	goto dp
dq:
	m.StepsLeft = b - 1
	kt = Fn3889(m, 2, bh)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dt
	}
	eh = kt
	goto dr
ds:
	m.G0 = bh + 16
	ej = eh
	goto w
aL:
	ca = 0
	kI = m.G1
	if kI == 2 {
		goto du
	}
	an = bi
	ek = ca
	el = ca
dv:
	kQ = m.G1
	if kQ == 2 {
		goto dw
	}
	em = ca
dx:
	kX = m.G1
	if kX == 0 {
		goto dy
	}
	bj = ek
	bk = el
dz:
	kZ = m.G1
	eo = 0
	if base.B2i32(kZ == eo)|base.B2i32(em == eo) != 0 {
		goto dA
	}
	K = bj
dB:
	k2 = m.G1
	if k2 == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ld = m.G1
	if ld == 1 {
		h = bi
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 10
		goto a
	}
	bl = es
	goto aM
du:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(cb)))
	kO = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	an = kN
	ek = kO
	el = kP
	goto dv
dD:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = 0
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = bk
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 12
	es = 0
	goto x
dw:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	em = kW
	goto dx
dy:
	en = an >> 31
	kY = *(*int32)(unsafe.Add(a, _consts[42]))
	bj = kY
	bk = en ^ an - en
	goto dz
dA:
	cc = 1
	m.StepsLeft = b - 1
	k0 = Fn4097(m, bj, cc, cc)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == cc {
		goto dD
	}
	K = k0
	goto dB
dC:
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if cd&16384 != 0 {
		goto dE
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bk
	eq = cd
	er = 1
dF:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = er
	if an < 0 {
		goto dG
	}
dH:
	es = K
	goto x
dE:
	ep = cd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = ep
	eq = ep
	er = bk
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(K))) = eq & -8193
	goto dH
aN:
	et = 0
	lf = m.G1
	if lf == 2 {
		goto dI
	}
	bm = bl
	ev = et
dJ:
	lm = m.G1
	if lm == 2 {
		goto dK
	}
	ew = et
dL:
	lt = m.G1
	if lt == 0 {
		goto dM
	}
	bo = ev
dN:
	lv = m.G1
	ex = 0
	if base.B2i32(lv == ex)|base.B2i32(ew == ex) != 0 {
		goto dO
	}
	ey = bm
dP:
	ly = m.G1
	if ly == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lI = m.G1
	if lI == 1 {
		h = bl
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 11
		goto a
	}
	cf = eA
	goto aO
dI:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 8
	lj = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ll = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bm = lk
	ev = ll
	goto dJ
dR:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bm
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = bo
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 8
	eA = 0
	goto y
dK:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ew = ls
	goto dL
dM:
	lu = m.G0
	bn = lu - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = bn
	goto dN
dO:
	m.StepsLeft = b - 1
	lw = Fn3889(m, 2, bo)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto dR
	}
	ey = lw
	goto dP
dQ:
	m.G0 = bo + 16
	eA = ey
	goto y
aQ:
	if ao == 0 {
		bA = t
		goto c
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cg = base.B2i32(lL&1 == 0)
	goto aR
aS:
	if cg == 0 {
		goto dS
	}
	eC = f
dT:
	cm = eC
	cn = d
	co = c
	bz = t + 16
	goto k
dU:
	br = eB
	ci = ch
	goto aT
dS:
	eB = t + 96
	ch = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ch != 0 {
		goto dU
	}
	eC = ch
	goto dT
aU:
	cj = 0
	lO = m.G1
	if lO == 2 {
		goto dV
	}
	eE = cj
	eF = cj
dW:
	lV = m.G1
	if lV == 2 {
		goto dX
	}
	eG = cj
dY:
	l6 = m.G1
	if l6 == 0 {
		goto dZ
	}
	bs = eE
	bt = eF
d0:
	l9 = m.G1
	if l9 == 0 {
		goto d1
	}
	bu = bs
d2:
	mb = m.G1
	eJ = 0
	if base.B2i32(mb == eJ)|base.B2i32(eG == eJ) != 0 {
		goto d3
	}
	eK = bu
d4:
	ck = eK
z:
	me = m.G1
	if me == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mo = m.G1
	if mo == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = br
		n = ci
		o = d
		p = c
		q = 12
		goto a
	}
	x = eM
	goto aV
dV:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 8
	lS = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(eD)))
	lU = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = lT
	eF = lU
	goto dW
d6:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = 0
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bu
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = bt
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	eM = 0
	goto A
dX:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	eG = l5
	goto dY
dZ:
	l7 = m.G0
	eH = l7 - 16
	m.G0 = eH
	l8 = *(*int32)(unsafe.Add(a, _consts[94]))
	bs = l8
	bt = eH
	goto d0
d1:
	if bs == 0 {
		goto d7
	}
	ma = *(*int32)(unsafe.Add(a, _consts[95]))
	if ma == 0 {
		ck = bs
		goto z
	}
	m.StepsLeft = b - 1
	eI = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = eI
	bu = eI
	goto d2
d7:
	ck = 20100480
	goto z
d3:
	m.StepsLeft = b - 1
	mc = Fn11049(m, bu)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto d6
	}
	eK = mc
	goto d4
d5:
	m.G0 = bt + 16
	eM = ck
	goto A
aW:
	if x == 0 {
		goto B
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if mq != 0 {
		goto B
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if eN == 0 {
		cm = x
		cn = eN
		co = c
		bz = t + 16
		goto k
	}
B:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eO = 0
	W = eO
	bv = base.B2i32(mr&1 == eO)
	goto aX
aY:
	if bv != 0 {
		bx = x
		X = W
		by = bv
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(br)))
	mt = base.B2i32(cl == 0)
	if cl == 0 {
		bx = x
		X = W
		by = mt
		goto e
	}
	mu = *(*int32)(unsafe.Add(a, uint32(x)))
	bw = cl
	ap = mu
	aq = z + 28
	goto aZ
a0:
	m.StepsLeft = b - 1
	mw = Fn9298(m, bw, ap, aq)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = bw
		n = ap
		o = W
		p = aq
		q = 13
		goto a
	}
	eP = mw
	goto a1
a2:
	if eP == 0 {
		bx = ap
		X = W
		by = aq
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eQ = mz
	goto a3
a4:
	eR = X
	goto a5
a6:
	eS = t
	goto a7
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	eT = cp & -3
	if eT != 0 {
		u = cp
		G = bp
		Z = bq
		at = ao
		cA = eT
		f = cm
		d = cn
		c = co
		goto K
	}
	eU = cp
	goto a9
ba:
	eV = bA
	goto bb
bc:
	m.G0 = z + 32
	m.StepsLeft = b
	return Y
}
func Fn11875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, bV, bW, bX, bY, bZ, e, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, b, f, F, a7, a8, a9, ba, aC, aD, bb, aE, G int32
	var aF, cd, ce, cf, cg, ch, ci, cj, j, ck, cl, R, bc, cm, cn, bd int32
	var co, cp, c, Y, Z, aG, k, cq, be, bf, cr, bg, aa, ab, ac, ad int32
	var ae, aH, cs, bh, ct, aI, bi, S, T, U, E, cu, cv, cw, h, l int32
	var cx, bj, cy, cz, cA, af, cB, bk, cC, cD, cE, cF, cG, bl, cH, ag int32
	var ah, ai, aj, cI, cJ, cK, bm, bn, n, bo, bp, V, cL, bq, cM, ak int32
	var N, H, cN, cO, cP, I, cQ, cR, W, cS, br, cT, cU, cV, cW, cX int32
	var al, am, an, ao, cY, cZ, c0, bs, bt, bu, bv, aJ, ap, aK, aL, aM int32
	var c1, c2, c3, aN, c4, bw, bx, aO, aP, by, c5, X, aq, ar, as, at int32
	var au, av, aQ, c6, aw, c7, c8, c9, da, db, C, dc, dd, de, df, dg int32
	var dh, di, dj, dk, ax, aR, aS, aT, aU, aV, aW, aX, bz, dl, dm, dn int32
	var do, dp, dq, dr, bA, ds, bB, J, bC, dt, du, aY, bD, bE, ay, dv int32
	var bF, dw, dx, bG, o, dy, dz, dA, dB, dC, dD, dE, dF, D, dG, dH int32
	var dI, bH, dJ, O, dK, dL, bI, dM, bJ, aZ, a0, a1, dN, az, dO, dP int32
	var dQ, dR, dS, P, dT, dU, dV, dW, dX, dY, aA, a2, a3, a4, a5, bK int32
	var dZ, d0, d1, d2, d3, d4, d5, bL, d6, bM, K, bN, d7, d8, a6, bO int32
	var bP, aB, d9, bQ, ea, eb, bR, L, ec, ed, ee, ef, eg, eh, ei, ej int32
	var Q, ek, el, em, bS, en, bT, bU, eo, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, ep, eq, er, es, et, eu, g, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	i = 0
	bV = m.G1
	if bV == 2 {
		goto f
	}
	b = l0
	f = l1
	F = l2
	a7 = i
	a8 = i
	a9 = i
	ba = i
	aC = i
	aD = i
	bb = i
	aE = i
	G = i
	aF = i
g:
	cd = m.G1
	if cd == 2 {
		goto h
	}
	j = i
i:
	ck = m.G1
	if ck == 0 {
		goto j
	}
	c = a7
	Y = a8
	Z = a9
	aG = ba
	k = bb
k:
	cq = m.G1
	if cq == 0 {
		goto l
	}
	aa = Y
	ab = Z
	ac = aG
	ad = aC
	ae = aD
	aH = aE
m:
	cs = m.G1
	bh = 0
	if base.B2i32(cs == bh)|base.B2i32(j == bh) != 0 {
		goto n
	}
o:
	aI = aa
	bi = ab
	S = ac
	T = ad
	U = ae
	E = aH
p:
	cu = m.G1
	if cu == 0 {
		goto q
	}
	h = bi
	l = aF
r:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	cz = m.G1
	if cz == 0 {
		goto u
	}
	af = aI
v:
	cB = m.G1
	if af != 0 {
		goto w
	}
	bk = 1
x:
	if bk != 0 {
		goto y
	}
z:
	cG = m.G1
	if cG == 0 {
		goto A
	}
	ag = af
	ah = S
	ai = T
	aj = U
B:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	bn = ah
F:
	n = ag
	bo = bn
	bp = ai
	V = aj
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	ak = F
	N = bo
	H = bp
I:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	I = G
K:
	cQ = m.G1
	if cQ == 0 {
		goto L
	}
	W = ak
M:
	cS = m.G1
	if W != 0 {
		goto N
	}
	br = 1
O:
	if br != 0 {
		goto P
	}
Q:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	al = W
	am = N
	an = V
	ao = E
S:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	c0 = m.G1
	if c0 == 0 {
		goto V
	}
	bu = al
	bv = H
W:
	aJ = bu
	ap = am
	aK = bv
	aL = an
	aM = ao
X:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 7) != 0 {
		goto Y
	}
Z:
	c3 = m.G1
	if c3 == 0 {
		goto aa
	}
	X = aJ
	aq = n
	ar = h
	as = ap
	at = aK
	au = aL
	av = k
	aQ = aM
ab:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(j == 8) != 0 {
		goto ac
	}
	O = ar
ad:
	dK = m.G1
	if dK == 0 {
		goto ae
	}
	aZ = b
	a0 = f
	a1 = aq
af:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 9) != 0 {
		goto ag
	}
	bT = O
ah:
	bU = bT
ai:
	eo = m.G1
	if eo == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 52
	bZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = b0
	f = cc
	F = b1
	a7 = b2
	a8 = b3
	a9 = b4
	ba = b5
	aC = b6
	aD = b7
	bb = b8
	aE = b9
	G = cb
	aF = ca
	goto g
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = B
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 52
	m.StepsLeft = d
	return 0
h:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	j = cj
	goto i
j:
	cl = m.G0
	R = cl - 96
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+48)) = 0
	bc = b + 460
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = R + 48
	cn = *(*int32)(unsafe.Add(a, uint32(b+320)))
	bd = cn << 3
	co = *(*int32)(unsafe.Add(a, uint32(b+316)))
	cp = *(*int32)(unsafe.Add(a, uint32(bd+co)))
	c = R
	Y = cp - 22
	Z = 34
	aG = bd
	k = cm
	goto k
l:
	switch Y {
	case 0, 6:
		goto ak
	default:
		be = Z
	}
al:
	bf = *(*int32)(unsafe.Add(a, uint32(b+200)))
	cr = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aa = bg - bf
	ab = be
	ac = b + 4
	ad = b + 276
	ae = bf - cr
	aH = bg
	goto m
ak:
	if f != 0 {
		aI = Y
		bi = Z
		S = aG
		T = aC
		U = aD
		E = aE
		goto p
	}
	be = 268
	goto al
n:
	m.StepsLeft = d - 1
	Fn11531(m, ac, ad, ae, aa, ab)
	a = m.M
	d = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		p = b
		q = f
		r = F
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = k
		y = aH
		z = G
		A = aF
		B = 0
		goto a
	}
	goto o
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b+204)))
	cw = *(*int32)(unsafe.Add(a, uint32(b+200)))
	h = cw
	l = cv
	goto r
s:
	m.StepsLeft = d - 1
	Fn11836(m, b)
	a = m.M
	d = m.StepsLeft
	bj = 1
	cy = m.G1
	if cy == bj {
		p = b
		q = f
		r = F
		s = aI
		t = h
		u = S
		v = T
		w = U
		x = k
		y = E
		z = G
		A = l
		B = bj
		goto a
	}
	goto t
u:
	cA = *(*int32)(unsafe.Add(a, uint32(b+196)))
	af = base.B2i32(cA != 30)
	goto v
w:
	bk = cB
	goto x
y:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 2) != 0 {
		goto am
	}
an:
	cE = m.G1
	if cE == 0 {
		goto ao
	}
	goto z
am:
	m.StepsLeft = d - 1
	Fn11836(m, b)
	a = m.M
	d = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = b
		q = f
		r = F
		s = af
		t = h
		u = S
		v = T
		w = U
		x = k
		y = E
		z = G
		A = l
		B = 2
		goto a
	}
	goto an
ao:
	cF = *(*int32)(unsafe.Add(a, uint32(b+188)))
	n = cF
	bo = S
	bp = T
	V = U
	goto G
A:
	bl = *(*int32)(unsafe.Add(a, uint32(b+192)))
	cH = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ag = bl
	ah = b + 4
	ai = b + 276
	aj = bl - cH
	goto B
C:
	m.StepsLeft = d - 1
	Fn11531(m, ah, ai, aj, 0, 32)
	a = m.M
	d = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		p = b
		q = f
		r = F
		s = ag
		t = h
		u = ah
		v = ai
		w = aj
		x = k
		y = E
		z = G
		A = l
		B = 3
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	bm = b + 188
	*(*int32)(unsafe.Add(a, uint32(bm))) = ag
	bn = bm
	goto F
H:
	bq = b + 192
	cM = *(*int32)(unsafe.Add(a, uint32(bq)))
	ak = (F + 1) & 65535
	N = cM
	H = bq
	goto I
J:
	m.StepsLeft = d - 1
	cO = Fn11837(m, b, 28, ak)
	a = m.M
	d = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = b
		q = f
		r = ak
		s = n
		t = h
		u = N
		v = H
		w = V
		x = k
		y = E
		z = G
		A = l
		B = 4
		goto a
	}
	I = cO
	goto K
L:
	cR = *(*int32)(unsafe.Add(a, uint32(b+196)))
	W = base.B2i32(cR != 2)
	goto M
N:
	br = cS
	goto O
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	goto Q
ap:
	m.StepsLeft = d - 1
	Fn11836(m, b)
	a = m.M
	d = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		p = b
		q = f
		r = W
		s = n
		t = h
		u = N
		v = H
		w = V
		x = k
		y = E
		z = I
		A = l
		B = 5
		goto a
	}
	goto aq
ar:
	aJ = W
	ap = N - n
	aK = H
	aL = V
	aM = E
	goto X
R:
	cX = *(*int32)(unsafe.Add(a, uint32(b+172)))
	al = b + 4
	am = N - n
	an = b + 276
	ao = n - cX
	goto S
T:
	m.StepsLeft = d - 1
	Fn11531(m, al, an, ao, am, 33)
	a = m.M
	d = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		p = b
		q = f
		r = al
		s = n
		t = h
		u = am
		v = H
		w = an
		x = k
		y = ao
		z = I
		A = l
		B = 6
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	bs = b + 188
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = bs
	bv = bt
	goto W
Y:
	m.StepsLeft = d - 1
	Fn11840(m, b, k)
	a = m.M
	d = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		p = b
		q = f
		r = aJ
		s = n
		t = h
		u = ap
		v = aK
		w = aL
		x = k
		y = aM
		z = I
		A = l
		B = 7
		goto a
	}
	goto Z
aa:
	aN = b + 28
	c4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	bw = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bx - h
	aO = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aP = h - aO
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l - h
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n - aO
	by = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bx - by
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = by - aO
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	ey = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eB
	X = aN
	aq = c + 40
	ar = c5
	as = c + 32
	at = bw
	au = c + 16
	av = c + 24
	aQ = aP
	goto ab
ac:
	aw = 0
	c7 = m.G1
	if c7 == 2 {
		goto as
	}
	ax = ar
	aR = at
	aS = aw
	aT = aq
	aU = I
	aV = as
	aW = av
	aX = au
	bz = aw
at:
	dl = m.G1
	if dl == 2 {
		goto au
	}
	bA = aw
av:
	ds = m.G1
	if ds == 0 {
		goto aw
	}
	J = bz
	bC = aw
ax:
	dt = m.G1
	if dt == 0 {
		goto ay
	}
az:
	dv = m.G1
	bF = 0
	if base.B2i32(dv == bF)|base.B2i32(bA == bF) != 0 {
		goto aA
	}
	bG = J
aB:
	o = bG
aC:
	dy = m.G1
	if dy == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dJ = m.G1
	if dJ == 1 {
		p = b
		q = f
		r = X
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = av
		y = aQ
		z = I
		A = l
		B = 8
		goto a
	}
	O = bH
	goto ad
as:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 36
	db = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	de = *(*int32)(unsafe.Add(a, uint32(C)+12))
	df = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+24))
	di = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ax = dc
	aR = dk
	aS = dd
	aT = de
	aU = df
	aV = dg
	aW = dh
	aX = di
	bz = dj
	goto at
aE:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = J
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 36
	bH = 0
	goto b
au:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bA = dr
	goto av
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	J = bB
	bC = base.B2i32(bB == 0)
	goto ax
ay:
	if bC != 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(J+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bD = du - aY
	bE = J + aY
	ay = (-12 - bE) & 3
	if uint32(bD) < uint32(ay) {
		goto c
	}
	if !(uint32(bD-ay) < 44) {
		*(*int32)(unsafe.Add(a, uint32(J+8))) = ay + aY + 44
		o = ay + (bE + 12)
		goto aC
	}
c:
	goto az
aA:
	m.StepsLeft = d - 1
	dw = Fn11465(m, ax, 44, 4)
	a = m.M
	d = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aE
	}
	bG = dw
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aR
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aS)
	dz = 121
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dz)
	eC = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eF
	bH = o
	goto b
ae:
	if f != 0 {
		bU = O
		goto ai
	}
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	bI = dL + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = 8
	eG = *(*int64)(unsafe.Add(a, uint32(O+bJ)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eG
	aZ = dM
	a0 = c + bJ
	a1 = bI
	goto af
ag:
	az = 0
	dO = m.G1
	if dO == 2 {
		goto aF
	}
	aA = aZ
	a2 = a1
	a3 = az
	a4 = a0
	a5 = O
	bK = az
aG:
	dZ = m.G1
	if dZ == 2 {
		goto aH
	}
	bL = az
aI:
	d6 = m.G1
	if d6 == 0 {
		goto aJ
	}
	K = bK
	bN = az
aK:
	d7 = m.G1
	if d7 == 0 {
		goto aL
	}
aM:
	d9 = m.G1
	bQ = 0
	if base.B2i32(d9 == bQ)|base.B2i32(bL == bQ) != 0 {
		goto aN
	}
	bR = K
aO:
	L = bR
aP:
	ec = m.G1
	if ec == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	en = m.G1
	if en == 1 {
		p = aZ
		q = a0
		r = X
		s = a1
		t = O
		u = as
		v = at
		w = au
		x = av
		y = aQ
		z = I
		A = l
		B = 9
		goto a
	}
	bT = bS
	goto ah
aF:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	dU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aA = dT
	a2 = dY
	a3 = dU
	a4 = dV
	a5 = dW
	bK = dX
	goto aG
aR:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = K
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 24
	bS = 0
	goto d
aH:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bL = d5
	goto aI
aJ:
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = bM
	bN = base.B2i32(bM == 0)
	goto aK
aL:
	if bN != 0 {
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bO = d8 - a6
	bP = K + a6
	aB = (-12 - bP) & 3
	if uint32(bO) < uint32(aB) {
		goto e
	}
	if !(uint32(bO-aB) < 20) {
		*(*int32)(unsafe.Add(a, uint32(K+8))) = aB + a6 + 20
		L = aB + (bP + 12)
		goto aP
	}
e:
	goto aM
aN:
	m.StepsLeft = d - 1
	ea = Fn11465(m, aA, 20, 4)
	a = m.M
	d = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aR
	}
	bR = ea
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a2
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(a3)
	ed = 51
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ed)
	eH = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = eH
	bS = L
	goto d
aj:
	m.G0 = c + 96
	m.StepsLeft = d
	return bU
}
func Fn11930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, b7, b8, b9, ca, cb, e, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, S, c, G, T, ba, bb, bc, o, H, p, bd, cn, co, cp int32
	var cq, cr, cs, ct, i, cu, cv, be, cw, bf, cx, b, aw, g, U, cy int32
	var bg, cz, cA, V, I, cB, cC, bh, cD, bi, cE, bj, W, J, cF, cG int32
	var cH, X, K, L, N, cI, cJ, cK, cL, Y, cM, cN, cO, bk, cP, bl int32
	var ax, ay, Z, cQ, cR, aa, cS, cT, ab, O, ac, cU, cV, cW, bm, cX int32
	var bn, cY, cZ, ad, ae, af, C, ag, c0, az, c1, c2, c3, c4, c5, D int32
	var c6, c7, c8, c9, da, db, ah, aA, aB, aC, aD, bo, dc, dd, de, df int32
	var dg, dh, di, bp, dj, bq, z, br, dk, dl, aE, bs, bt, ai, dm, bu int32
	var dn, do, bv, A, dp, dq, dr, ds, dt, du, dv, dw, E, dx, dy, dz int32
	var bw, dA, j, dB, aF, aG, aH, dC, bx, by, bz, bA, bB, aI, bC, dD int32
	var bD, bE, aj, ak, bF, bG, bH, bI, bJ, bK, aJ, aK, bL, aL, aM, aN int32
	var dE, bM, aO, al, aP, aQ, aR, aS, dF, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, P, am, aT, an, aU, Q, dG, bW, dH, bX, aV, dI, ao, ap int32
	var aq, ar, as, dJ, at, dK, dL, dM, dN, dO, k, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, au, aW, aX, aY, aZ, a0, a1, a2, bY, dY, dZ, d0 int32
	var d1, d2, d3, d4, bZ, d5, b0, B, b1, d6, d7, a3, b2, b3, av, d8 int32
	var b4, d9, ea, b5, h, eb, ec, ed, ee, ef, eg, eh, ei, l, ej, ek int32
	var el, b6, em, R, en, eo, a4, ep, eq, er, es, et, a5, eu, ev, ew int32
	var a6, a7, a8, a9, ex, ey, ez, eA, q, r, s, t, u, v, w, x int32
	var y, eB, eC, eD, eE, eF, eG, f, eH, eI, eJ int32
	var F, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	n = 0
	b7 = m.G1
	if b7 == 2 {
		goto i
	}
	S = l0
	c = l1
	G = l2
	T = l3
	ba = n
	bb = n
	bc = n
	o = n
	H = n
	p = n
	bd = n
j:
	cn = m.G1
	if cn == 2 {
		goto k
	}
	i = n
l:
	cu = m.G1
	if cu == 0 {
		goto m
	}
	b = ba
	aw = bb
	g = bc
	U = bd
n:
	cy = m.G1
	bg = 0
	if base.B2i32(cy == bg)|base.B2i32(i == bg) != 0 {
		goto o
	}
p:
	cA = m.G1
	if cA == 0 {
		goto q
	}
	V = T
	I = aw
r:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	bi = G
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	W = bi
	J = V
v:
	cF = m.G1
	if cF == 0 {
		goto w
	}
	X = W
	K = J
	L = I
	N = H
x:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	cK = m.G1
	if cK == 0 {
		goto A
	}
	Y = X
B:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	bk = Y
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
F:
	bl = bk
	ax = K
	ay = L
	Z = N
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	aa = bl
I:
	cS = m.G1
	if cS == 0 {
		goto J
	}
	ab = aa
	O = ax
	ac = ay
K:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	cW = m.G1
	if cW == 0 {
		goto N
	}
	ad = ab
	ae = O
	af = ac
	C = Z
	ag = p
O:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
	j = ad
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	bz = j
	bA = ae
	bB = af
	aI = C
	bC = ag
S:
	dD = m.G1
	if dD == 0 {
		goto T
	}
	bG = bz
	bH = bA
	bI = bB
	bJ = o
	bK = bC
U:
	aJ = bG
	aK = bH
	bL = bI
	aL = bJ
	aM = aI
	aN = bK
V:
	dE = m.G1
	if dE == 0 {
		goto W
	}
	aO = aJ
	al = aK
	aP = bL
	aQ = aL
	aR = aM
	aS = aN
c:
	dF = m.G1
	if dF == 0 {
		goto X
	}
	bT = aO
	bU = aP
	bV = aQ
Y:
	P = bT
	am = al
	aT = bU
	an = bV
	aU = aR
	Q = aS
d:
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	ao = am
	ap = aT
	aq = g
	ar = an
	as = aU
aa:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 6) != 0 {
		goto ab
	}
	R = aq
ac:
	en = m.G1
	if en == 0 {
		goto ad
	}
	a4 = P
ae:
	ep = m.G1
	if ep == 0 {
		goto af
	}
	a6 = c
	a7 = a4
	a8 = ao
	a9 = ap
ag:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 7) != 0 {
		goto ah
	}
b:
	ez = m.G1
	if ez == 0 {
		goto ai
	}
aj:
	m.StepsLeft = d
	return
i:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 44
	cb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = cc
	c = cm
	G = cd
	T = ce
	ba = cf
	bb = cg
	bc = ch
	o = ci
	H = cj
	p = ck
	bd = cl
	goto j
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = y
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = U
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 44
	m.StepsLeft = d
	return
k:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	i = ct
	goto l
m:
	cv = m.G0
	be = cv - 112
	m.G0 = be
	cw = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bf = c + 200
	cx = *(*int32)(unsafe.Add(a, uint32(bf)))
	b = be
	aw = bf
	g = cx
	U = cw
	goto n
o:
	m.StepsLeft = d - 1
	Fn11836(m, c)
	a = m.M
	d = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = c
		r = G
		s = T
		t = aw
		u = g
		v = o
		w = H
		x = p
		y = 0
		goto a
	}
	goto p
q:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	V = (T + 1) & 65535
	I = b + 48
	goto r
s:
	m.StepsLeft = d - 1
	cC = Fn11908(m, c, I, 2, G, V)
	a = m.M
	d = m.StepsLeft
	bh = 1
	cD = m.G1
	if cD == bh {
		q = c
		r = G
		s = V
		t = I
		u = g
		v = o
		w = H
		x = p
		y = bh
		goto a
	}
	bi = cC
	goto t
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = base.B2i32(bj == 0)
	J = bj
	goto v
w:
	if W != 0 {
		bl = W
		ax = J
		ay = I
		Z = H
		goto G
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(J+12)))
	X = c + 4
	K = cH
	L = c + 276
	N = cG
	goto x
y:
	m.StepsLeft = d - 1
	Fn11531(m, X, L, N, K, 284)
	a = m.M
	d = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = c
		r = X
		s = K
		t = L
		u = g
		v = o
		w = N
		x = p
		y = 2
		goto a
	}
	goto z
A:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Y = cL
	goto B
C:
	m.StepsLeft = d - 1
	cN = Fn11577(m, Y, 5213, c)
	a = m.M
	d = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		q = c
		r = Y
		s = K
		t = L
		u = g
		v = o
		w = N
		x = p
		y = 3
		goto a
	}
	bk = cN
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto F
H:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = base.B2i32(cR == 0)
	goto I
J:
	if aa != 0 {
		bz = aa
		bA = ax
		bB = ay
		aI = Z
		bC = p
		goto S
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = c + 156
	O = b + 56
	ac = cT
	goto K
L:
	m.StepsLeft = d - 1
	Fn11574(m, ab, ac, O)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = c
		r = ab
		s = O
		t = ac
		u = g
		v = o
		w = Z
		x = p
		y = 4
		goto a
	}
	goto M
N:
	bm = c + 28
	cX = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = cX + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eL
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	ad = bn
	ae = cZ
	af = b + 40
	C = b + 32
	ag = cY
	goto O
P:
	az = 0
	c1 = m.G1
	if c1 == 2 {
		goto ak
	}
	ah = ag
	aA = ad
	aB = ae
	aC = af
	aD = C
	bo = az
al:
	dc = m.G1
	if dc == 2 {
		goto am
	}
	bp = az
an:
	dj = m.G1
	if dj == 0 {
		goto ao
	}
	z = bo
	br = az
ap:
	dk = m.G1
	if dk == 0 {
		goto aq
	}
ar:
	dm = m.G1
	bu = 0
	if base.B2i32(dm == bu)|base.B2i32(bp == bu) != 0 {
		goto as
	}
	bv = z
at:
	A = bv
au:
	dp = m.G1
	if dp == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		q = c
		r = ad
		s = ae
		t = af
		u = g
		v = o
		w = C
		x = ag
		y = 5
		goto a
	}
	j = bw
	goto Q
ak:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 24
	c5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	da = *(*int32)(unsafe.Add(a, uint32(D)+20))
	db = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = c6
	aA = db
	aB = c7
	aC = c8
	aD = c9
	bo = da
	goto al
aw:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = z
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	bw = 0
	goto e
am:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bp = di
	goto an
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = bq
	br = base.B2i32(bq == 0)
	goto ap
aq:
	if br != 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bs = dl - aE
	bt = z + aE
	ai = (-12 - bt) & 3
	if uint32(bs) < uint32(ai) {
		goto f
	}
	if !(uint32(bs-ai) < 24) {
		*(*int32)(unsafe.Add(a, uint32(z+8))) = ai + aE + 24
		A = ai + (bt + 12)
		goto au
	}
f:
	goto ar
as:
	m.StepsLeft = d - 1
	dn = Fn11465(m, ah, 24, 4)
	a = m.M
	d = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aw
	}
	bv = dn
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aA
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(aB)
	dq = 5
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(dq)
	eM = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = eN
	bw = A
	goto e
R:
	aF = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aG = b + 76
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH != 0 {
		aJ = j
		aK = aF
		bL = b + 48
		aL = aH
		aM = C
		aN = aG
		goto V
	}
	dC = base.B2i32(j == 0)
	if j == 0 {
		aO = j
		al = aF
		aP = dC
		aQ = aH
		aR = C
		aS = aG
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j+12)))
	by = *(*int32)(unsafe.Add(a, uint32(j+8)))
	P = j
	am = aF
	aT = bx
	an = bx + by
	aU = by
	Q = aG
	goto d
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bE = b + 76
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = base.B2i32(ak == aj)
	if ak == aj {
		aO = aj
		al = bD
		aP = bF
		aQ = ak
		aR = aI
		aS = bE
		goto c
	}
	bG = aj
	bH = bD
	bI = bF
	bJ = ak
	bK = bE
	goto U
W:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	P = aJ
	am = aK
	aT = bM
	an = aL + bM
	aU = aM
	Q = aN
	goto d
X:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bO = 0
	bP = base.B2i32(bN == bO)
	if bP == bO {
		goto ax
	}
	bR = bP
	bS = U - al
ay:
	bT = 0
	bU = bR
	bV = bS
	goto Y
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bR = bQ
	bS = bQ + bN
	goto ay
Z:
	bW = c + 28
	dH = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = dH + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	aV = g - am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an - aV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U - g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	ao = b + 24
	ap = bX
	aq = dI
	ar = b + 8
	as = b + 16
	goto aa
ab:
	at = 0
	dK = m.G1
	if dK == 2 {
		goto az
	}
	au = aq
	aW = ap
	aX = at
	aY = ao
	aZ = as
	a0 = ar
	a1 = P
	a2 = b
	bY = at
aA:
	dY = m.G1
	if dY == 2 {
		goto aB
	}
	bZ = at
aC:
	d5 = m.G1
	if d5 == 0 {
		goto aD
	}
	B = bY
	b1 = at
aE:
	d6 = m.G1
	if d6 == 0 {
		goto aF
	}
aG:
	d8 = m.G1
	b4 = 0
	if base.B2i32(d8 == b4)|base.B2i32(bZ == b4) != 0 {
		goto aH
	}
	b5 = B
aI:
	h = b5
aJ:
	eb = m.G1
	if eb == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		q = c
		r = P
		s = ao
		t = ap
		u = aq
		v = ar
		w = as
		x = Q
		y = 6
		goto a
	}
	R = b6
	goto ac
az:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 36
	dO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	au = dP
	aW = dX
	aX = dQ
	aY = dR
	aZ = dS
	a0 = dT
	a1 = dU
	a2 = dV
	bY = dW
	goto aA
aL:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = B
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 36
	b6 = 0
	goto g
aB:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bZ = d4
	goto aC
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	B = b0
	b1 = base.B2i32(b0 == 0)
	goto aE
aF:
	if b1 != 0 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	b2 = d7 - a3
	b3 = B + a3
	av = (-12 - b3) & 3
	if uint32(b2) < uint32(av) {
		goto h
	}
	if !(uint32(b2-av) < 44) {
		*(*int32)(unsafe.Add(a, uint32(B+8))) = av + a3 + 44
		h = av + (b3 + 12)
		goto aJ
	}
h:
	goto aG
aH:
	m.StepsLeft = d - 1
	d9 = Fn11465(m, au, 44, 4)
	a = m.M
	d = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto aL
	}
	b5 = d9
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aW
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aX)
	ec = 152
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ec)
	eS = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eV
	b6 = h
	goto g
ad:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c+478))))
	a4 = eo
	goto ae
af:
	if a4 != 0 {
		goto b
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c+479))))
	if eq != 0 {
		goto b
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c+329))))
	if er&4 != 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+316)))
	et = *(*int32)(unsafe.Add(a, uint32(c+320)))
	a5 = es + et<<3
aM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a5)))
	switch eu {
	case 0, 7, 23, 34:
		goto aN
	default:
	case 8, 9:
		goto b
	}
	a5 = a5 - 8
	goto aM
aN:
	ev = *(*int32)(unsafe.Add(a, uint32(R+8)))
	ew = *(*int32)(unsafe.Add(a, uint32(R+12)))
	a6 = c + 276
	a7 = c + 4
	a8 = ev
	a9 = ew
	goto ag
ah:
	m.StepsLeft = d - 1
	Fn11531(m, a7, a6, a8, a9, 172)
	a = m.M
	d = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		q = a6
		r = a7
		s = a8
		t = a9
		u = R
		v = ar
		w = as
		x = Q
		y = 7
		goto a
	}
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	eA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = eA
	m.G0 = b + 112
	goto aj
}
func Fn11974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, F, d, z, e, I, K, aF, aG, aH, aI, aJ, aK int32
	var T, br, bs, bt, bu, bv, bw, bx, j, by, bz, ax, bA, aL, aM, aN int32
	var c, U, L, N, n, O, bB, aO, bC, bD, bE, h, bF, bG, bH, V int32
	var W, X, Y, bI, aP, bJ, P, G, H, y, bK, bL, bM, Z, bN, bO int32
	var aa, bP, Q, aQ, bQ, aR, bR, bS, ab, ac, ad, ae, bT, bU, af, D int32
	var k, l, bV, aS, bW, bX, aT, bY, ag, bZ, b0, b1, aU, b2, ah, A int32
	var b3, E, ay, ai, b4, b5, b6, aj, b7, b8, b9, ca, B, ak, cb, cc int32
	var cd, ce, aV, aW, aX, aY, al, cf, cg, ch, aZ, a0, a1, az, R, S int32
	var ci, am, cj, a2, ck, cl, an, cm, ao, ap, cn, a3, co, cp, aq, J int32
	var ar, as, at, au, av, cq, aA, aB, cr, cs, ct, cu, cv, cw, o, p int32
	var q, r, s, t, u, v, w, cx, cy, cz, cA, cB, cC, i, cD, cE int32
	var cF int32
	var cG, f, a4, aC, cH, aw, a5, aD, a6, a7, aE, a8, x int64
	C = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	F = l0
	d = l1
	z = l2
	e = l3
	I = l4
	K = l5
	aF = C
	aG = C
	aH = C
	aI = C
	aJ = C
	aK = C
	f = 0
	T = C
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	j = C
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	c = aF
	U = aG
	L = aH
	N = aI
	n = aJ
	O = aK
k:
	bB = m.G1
	aO = 0
	if base.B2i32(bB == aO)|base.B2i32(j == aO) != 0 {
		goto l
	}
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	h = U
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	V = L
	W = N
	X = O
	Y = T
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	P = V
	G = W
	H = X
	y = Y
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM != 0 {
		goto w
	}
	Z = base.B2i32(z != 2)
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	aa = Z
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ab = aa
	ac = P
	ad = G
	ae = H
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	af = ab
	D = ac
	k = ad
	l = ae
b:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	ag = af
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	ah = ag
	A = h
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	E = D
L:
	ay = ah
	ai = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	b6 = m.G1
	if b6 != 0 {
		goto P
	}
	aj = c + 16
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	B = aj
	ak = ai
U:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 7) != 0 {
		goto V
	}
W:
	cd = m.G1
	if cd == 0 {
		goto X
	}
	al = ak
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 8) != 0 {
		goto Z
	}
aa:
	ch = m.G1
	if ch == 0 {
		goto ab
	}
	a1 = B
ac:
	az = a1
	R = E
	S = al
e:
	ci = m.G1
	if ci != 0 {
		goto ad
	}
	am = c + 24
ae:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 9) != 0 {
		goto af
	}
	an = am
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	ao = an
	ap = e
	aC = f
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 10) != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	aq = ao
	J = ap
	ar = A
	as = R
	at = k
	au = S
	av = l
	aw = aC
c:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	aA = aq
	aB = ar
	aD = aw
an:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 11) != 0 {
		goto ao
	}
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	a7 = aD
ar:
	aE = a7
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	a8 = aE
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
d:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	m.StepsLeft = b
	return
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 60
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cG = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = be
	d = bq
	z = bf
	e = bg
	I = bh
	K = bi
	aF = bj
	aG = bk
	aH = bl
	aI = bm
	aJ = bn
	aK = bo
	f = cG
	T = bp
	goto g
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 60
	m.StepsLeft = b
	return
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	j = bx
	goto i
j:
	bz = m.G0
	ax = bz - 48
	m.G0 = ax
	if z != 2 {
		goto ay
	}
	aL = 1
az:
	if z == 18 {
		goto aA
	}
	aM = base.B2i32(uint32(z) < 6)
aB:
	aN = K + 1
	c = ax
	U = ax + 40
	L = aL
	N = I&4 | aM
	n = aN
	O = aN & 65535
	goto k
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aL = base.B2i32(bA != 165)
	goto az
aA:
	aM = I & 1
	goto aB
l:
	m.StepsLeft = b - 1
	Fn12050(m, U, d, e, N, 94, O)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = z
		p = e
		q = U
		r = L
		s = N
		t = n
		u = O
		x = f
		v = T
		w = 0
		goto a
	}
	goto m
n:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = bE
	goto o
p:
	if L != 0 {
		P = L
		G = N
		H = O
		y = T
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	V = d + 4
	W = d + 276
	X = bG
	Y = bH
	goto q
r:
	m.StepsLeft = b - 1
	Fn11531(m, V, W, X, Y, 288)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bJ = m.G1
	if bJ == aP {
		o = z
		p = e
		q = h
		r = V
		s = W
		t = n
		u = X
		x = f
		v = Y
		w = aP
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn12065(m, d, h)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = z
		p = e
		q = h
		r = P
		s = G
		t = n
		u = H
		x = f
		v = y
		w = 2
		goto a
	}
	goto v
w:
	Z = z
	goto x
y:
	if Z != 0 {
		aq = Z
		J = e
		ar = h
		as = P
		at = G
		au = n
		av = H
		aw = f
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aa = base.B2i32(bO != 3)
	goto z
A:
	if aa != 0 {
		af = aa
		D = P
		k = G
		l = H
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = base.B2i32(6 < uint32(Q))
	if 6 < uint32(Q) {
		af = Q
		D = aQ
		k = G
		l = H
		goto b
	}
	bQ = base.B2i32(int32(1)<<(uint(Q)%32)&88 == 0)
	if int32(1)<<(uint(Q)%32)&88 == 0 {
		af = bQ
		D = aQ
		k = G
		l = H
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+200)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+204)))
	ab = bS - aR
	ac = d + 4
	ad = d + 276
	ae = aR - bR
	goto B
C:
	m.StepsLeft = b - 1
	Fn11531(m, ac, ad, ae, ab, 146)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = ab
		p = e
		q = h
		r = ac
		s = ad
		t = n
		u = ae
		x = f
		v = y
		w = 3
		goto a
	}
	goto D
E:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = base.B2i32(aS == 4)
	if aS == 4 {
		aq = bW
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bX != 140 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ag = c + 24
	goto F
aC:
	aT = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bY = base.B2i32(aT != 3)
	if aT != 3 {
		aq = bY
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	goto aD
G:
	m.StepsLeft = b - 1
	Fn12006(m, d, ag, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = ag
		p = e
		q = h
		r = D
		s = k
		t = n
		u = l
		x = f
		v = y
		w = 4
		goto a
	}
	goto H
I:
	aU = d + 196
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ah = base.B2i32(b2 != 3)
	A = aU
	goto J
K:
	if ah != 0 {
		az = ah
		R = D
		S = n
		goto e
	}
	E = n & 65535
	goto L
N:
	m.StepsLeft = b - 1
	Fn11836(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		o = ay
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		x = f
		v = y
		w = 5
		goto a
	}
	goto O
P:
	aj = ay
	goto Q
R:
	m.StepsLeft = b - 1
	Fn12050(m, aj, d, e, 0, 25, E)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = aj
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		x = f
		v = y
		w = 6
		goto a
	}
	goto S
T:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = ca
	ak = c + 24
	goto U
V:
	m.StepsLeft = b - 1
	Fn12006(m, d, ak, B)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = ak
		u = l
		x = f
		v = y
		w = 7
		goto a
	}
	goto W
X:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aV = base.B2i32(ce != 51)
	if aV == 0 {
		goto aE
	}
	aY = aV
aF:
	al = aY
	goto Y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aX = base.B2i32(aW == 0)
	if aW == 0 {
		az = B
		R = E
		S = aX
		goto e
	}
	aY = aX
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn12065(m, d, B)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = al
		u = l
		x = f
		v = y
		w = 8
		goto a
	}
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = base.B2i32(aZ == 3)
	if aZ == 3 {
		ay = a0
		ai = al
		goto M
	}
	a1 = a0
	goto ac
ad:
	am = az
	goto ae
af:
	a2 = 0
	m.StepsLeft = b - 1
	ck = Fn12007(m, d, a2, am, a2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = am
		p = e
		q = A
		r = R
		s = k
		t = S
		u = l
		x = f
		v = y
		w = 9
		goto a
	}
	an = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	if e == 17 {
		a4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
		ao = c + 24
		ap = c + 8
		aC = a4
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	goto d
aj:
	a3 = 1
	m.StepsLeft = b - 1
	Fn11979(m, ao, d, ap, a3, I, K)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == a3 {
		o = ao
		p = ap
		q = A
		r = R
		s = k
		t = S
		u = l
		x = aC
		v = y
		w = 10
		goto a
	}
	goto ak
al:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aE = cH
	goto as
am:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	aA = c + 24
	aB = base.B2i32(J == 17)
	aD = a5
	goto an
ao:
	m.StepsLeft = b - 1
	Fn11979(m, aA, d, c, aB, I, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		o = aA
		p = J
		q = aB
		r = as
		s = at
		t = au
		u = av
		x = aD
		v = y
		w = 11
		goto a
	}
	goto ap
aq:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if J != 17 {
		a8 = a6
		goto au
	}
	a7 = a6
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aE)
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(F))) = a8
	goto d
aw:
	m.G0 = c + 48
	goto ax
}
func Fn11986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b1, b2, b3, b4, b5, e, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, d, h, l, f, C, bg, aN, aO, ab, ac int32
	var G, H, I, J, K, cl, cm, cn, co, cp, cq, cr, n, cs, ct, bh int32
	var b, cu, bi, bj, cv, cw, L, cx, ad, cy, cz, cA, ae, af, ag, ah int32
	var cB, bk, cC, aP, aQ, ai, aj, cD, bl, cE, cF, N, cG, ak, cH, cI int32
	var cJ, al, am, an, ao, cK, cL, bm, bn, bo, bp, cM, cN, aR, cO, bq int32
	var cP, br, ap, aq, U, ar, as, at, au, O, P, Q, cQ, av, cR, cS int32
	var k, cT, aS, bs, cU, aT, cV, bt, bu, cW, bv, cX, cY, cZ, aU, bw int32
	var c0, bx, c1, by, c2, bz, aV, c3, c4, bA, c5, c6, V, W, aw, ax int32
	var R, X, Y, ay, c7, aW, c8, c9, da, db, dc, az, dd, de, df, dg int32
	var aA, aB, aX, bB, dh, di, dj, dk, dl, dm, dn, bC, do, bD, D, bE int32
	var dp, dq, aY, bF, bG, aC, dr, bH, bI, ds, dt, bJ, aZ, du, dv, dw int32
	var dx, dy, dz, dA, aD, dB, dC, dD, dE, dF, bK, aE, aF, aG, dG, a0 int32
	var dH, dI, dJ, dK, dL, S, dM, dN, dO, dP, dQ, dR, aH, a1, a2, a3 int32
	var a4, bL, dS, dT, dU, dV, dW, dX, dY, bM, dZ, bN, E, bO, d0, d1 int32
	var a5, bP, bQ, aI, d2, bR, d3, d4, bS, F, d5, d6, d7, d8, d9, ea int32
	var eb, ec, T, ed, ee, ef, bT, eg, a6, eh, bU, bV, ei, ej, Z, a7 int32
	var aa, a8, ek, el, em, a9, aJ, ba, bb, en, eo, ep, eq, er, es, aK int32
	var et, eu, ev, ew, aL, bc, bd, be, ex, ey, ez, eA, eB, eC, eD, eE int32
	var bW, bX, eF, eG, bY, eH, eI, eJ, eK, eL, eM, eN, aM, eO, eP, eQ int32
	var bZ, eR, bf, eS, b0, eT, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, eU, eV, eW, eX, eY, eZ, g, e0, e1, e2 int32
	var i, e3, e4, e5, e6 int64
	j = 0
	b1 = m.G1
	if b1 == 2 {
		goto g
	}
	d = l0
	h = l1
	l = l2
	f = l3
	C = l4
	bg = j
	aN = j
	aO = j
	ab = j
	ac = j
	G = j
	H = j
	I = j
	J = j
	K = j
h:
	cl = m.G1
	if cl == 2 {
		goto i
	}
	n = j
j:
	cs = m.G1
	if cs == 0 {
		goto k
	}
	b = bg
l:
	cu = m.G1
	bi = 0
	if base.B2i32(cu == bi)|base.B2i32(n == bi) != 0 {
		goto m
	}
	L = aN
n:
	cx = m.G1
	if cx != 0 {
		goto o
	}
	ad = base.B2i32(L == 0)
p:
	cy = m.G1
	if cy == 0 {
		goto q
	}
	ae = L
	af = ad
	ag = ab
	ah = ac
r:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aP = ae
	aQ = af
	ai = ag
	aj = ah
u:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	N = aP
w:
	cG = m.G1
	if cG != 0 {
		goto x
	}
	ak = base.B2i32(N == 0)
y:
	cH = m.G1
	if cH == 0 {
		goto z
	}
	al = N
	am = ak
	an = ai
	ao = aj
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	bm = al
	bn = am
	bo = an
	bp = ao
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	ap = C
	aq = bm
	U = bn
	ar = bo
	as = bp
	at = G
	au = H
	O = I
	P = J
	Q = K
F:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
	k = aq
H:
	cT = m.G1
	if cT == 0 {
		goto I
	}
	V = h
	W = l
	aw = ap
	ax = U
	R = ar
	X = as
	Y = at
	ay = au
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(n == 5) != 0 {
		goto K
	}
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	aE = f
	aF = aw
	aG = ax
N:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(n == 6) != 0 {
		goto O
	}
	a6 = V
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	Z = a6
	a7 = W
	aa = aE
	a8 = aF
R:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	a9 = a8
	aJ = aG
	ba = R
	bb = X
T:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(n == 7) != 0 {
		goto U
	}
	bf = aJ
V:
	eS = m.G1
	if eS == 0 {
		goto W
	}
X:
	b0 = bf
Y:
	eT = m.G1
	if eT == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 60
	b5 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = b6
	h = ck
	l = b7
	f = b8
	C = b9
	bg = ca
	aN = cb
	aO = cc
	ab = cd
	ac = ce
	G = cf
	H = cg
	I = ch
	J = ci
	K = cj
	goto h
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = B
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = A
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 60
	m.StepsLeft = c
	return 0
i:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	n = cr
	goto j
k:
	ct = m.G0
	bh = ct - 112
	m.G0 = bh
	b = bh
	goto l
m:
	bj = 1
	m.StepsLeft = c - 1
	cv = Fn11978(m, d, h, bj)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == bj {
		o = h
		p = l
		q = f
		r = C
		s = aN
		t = aO
		u = ab
		v = ac
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 0
		goto a
	}
	L = cv
	goto n
o:
	ad = aO
	goto p
q:
	if ad != 0 {
		aP = L
		aQ = ad
		ai = ab
		aj = ac
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ae = cA
	af = d + 4
	ag = d + 276
	ah = cz
	goto r
s:
	m.StepsLeft = c - 1
	Fn11531(m, af, ag, ah, ae, 295)
	a = m.M
	c = m.StepsLeft
	bk = 1
	cC = m.G1
	if cC == bk {
		o = h
		p = l
		q = f
		r = C
		s = ae
		t = af
		u = ag
		v = ah
		w = G
		x = H
		y = I
		z = J
		A = K
		B = bk
		goto a
	}
	goto t
v:
	bl = 1
	m.StepsLeft = c - 1
	cE = Fn11978(m, d, f, bl)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == bl {
		o = h
		p = l
		q = f
		r = C
		s = aP
		t = aQ
		u = ai
		v = aj
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 2
		goto a
	}
	N = cE
	goto w
x:
	ak = aQ
	goto y
z:
	if ak != 0 {
		bm = N
		bn = ak
		bo = ai
		bp = aj
		goto D
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(N+12)))
	al = cJ
	am = d + 4
	an = d + 276
	ao = cI
	goto A
B:
	m.StepsLeft = c - 1
	Fn11531(m, am, an, ao, al, 295)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		o = h
		p = l
		q = f
		r = C
		s = al
		t = am
		u = an
		v = ao
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 3
		goto a
	}
	goto C
E:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aR = d + 28
	cO = *(*int32)(unsafe.Add(a, uint32(aR)))
	bq = cO + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	if cN == 134 {
		goto aa
	}
	br = 0
ab:
	ap = br | C
	aq = b + 56
	U = aR
	ar = bq
	as = cP
	at = b + 48
	au = b + 40
	O = b + 32
	P = b + 24
	Q = b + 16
	goto F
aa:
	br = 32
	goto ab
G:
	av = 0
	m.StepsLeft = c - 1
	cR = Fn11597(m, as, ar, ap, aq, av, at, av, au, O, av, P, Q, av)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		o = h
		p = l
		q = f
		r = ap
		s = aq
		t = U
		u = ar
		v = as
		w = at
		x = au
		y = O
		z = P
		A = Q
		B = 4
		goto a
	}
	k = cR
	goto H
I:
	aS = 8
	bs = h + aS
	cU = *(*int32)(unsafe.Add(a, uint32(bs)))
	aT = f + aS
	cV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(cU) < uint32(cV) {
		goto ac
	}
	bt = f
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	*(*int32)(unsafe.Add(a, uint32(k+aS))) = bu
	*(*int32)(unsafe.Add(a, uint32(k+16))) = h
	cW = *(*int32)(unsafe.Add(a, uint32(bs)))
	bv = 12
	cX = *(*int32)(unsafe.Add(a, uint32(h+bv)))
	cY = *(*int32)(unsafe.Add(a, uint32(f+bv)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(cY+cZ) < uint32(cW+cX) {
		goto ae
	}
	aU = f
af:
	bw = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(aU+bw)))
	bx = 8
	c1 = *(*int32)(unsafe.Add(a, uint32(aU+bx)))
	by = l + bx
	c2 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = l + 4
	aV = *(*int32)(unsafe.Add(a, uint32(bz)))
	c3 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = base.I64_extend_i32_u(c2-aV)<<32 | base.I64_extend_i32_u(aV-c3)
	*(*int32)(unsafe.Add(a, uint32(k+bw))) = c0 + (c1 - bu)
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	bA = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	V = bA
	W = bz
	aw = aT
	ax = c6
	R = c5
	X = b + 104
	Y = by
	ay = aV
	goto J
ac:
	bt = h
	goto ad
ae:
	aU = h
	goto af
K:
	aW = 0
	c8 = m.G1
	if c8 == 2 {
		goto ag
	}
	aA = X
	aB = R
	aX = f
	bB = aW
ah:
	dh = m.G1
	if dh == 2 {
		goto ai
	}
	bC = aW
aj:
	do = m.G1
	if do == 0 {
		goto ak
	}
	D = bB
	bE = aW
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
an:
	dr = m.G1
	bH = 0
	if base.B2i32(dr == bH)|base.B2i32(bC == bH) != 0 {
		goto ao
	}
	bJ = D
ap:
	aZ = bJ
aq:
	du = m.G1
	if du == 0 {
		goto ar
	}
b:
	dE = m.G1
	if dE == 1 {
		o = V
		p = W
		q = f
		r = aw
		s = k
		t = ax
		u = R
		v = X
		w = Y
		x = ay
		y = O
		z = P
		A = Q
		B = 5
		goto a
	}
	goto L
ag:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	de = *(*int32)(unsafe.Add(a, uint32(az)+8))
	df = *(*int32)(unsafe.Add(a, uint32(az)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = dd
	aB = dg
	aX = de
	bB = df
	goto ah
as:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = D
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	goto b
ai:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bC = dn
	goto aj
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	D = bD
	bE = base.B2i32(bD == 0)
	goto al
am:
	if bE != 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bF = dq - aY
	bG = D + aY
	aC = (-12 - bG) & 3
	if uint32(bF) < uint32(aC) {
		goto c
	}
	if !(uint32(bF-aC) < 4) {
		*(*int32)(unsafe.Add(a, uint32(D+8))) = aC + aY + 4
		aZ = aC + (bG + 12)
		goto aq
	}
c:
	goto an
ao:
	bI = 4
	m.StepsLeft = c - 1
	ds = Fn11465(m, aB, bI, bI)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto as
	}
	bJ = ds
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	goto b
M:
	e3 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = e4
	if ax == 140 {
		goto at
	}
	bK = 0
au:
	aE = k + 48
	aF = bK
	aG = b + 8
	goto N
at:
	bK = 32
	goto au
O:
	a0 = 0
	dH = m.G1
	if dH == 2 {
		goto av
	}
	aH = R
	a1 = V
	a2 = aF
	a3 = aG
	a4 = b
	bL = a0
aw:
	dS = m.G1
	if dS == 2 {
		goto ax
	}
	bM = a0
ay:
	dZ = m.G1
	if dZ == 0 {
		goto az
	}
	E = bL
	bO = a0
aA:
	d0 = m.G1
	if d0 == 0 {
		goto aB
	}
aC:
	d2 = m.G1
	bR = 0
	if base.B2i32(d2 == bR)|base.B2i32(bM == bR) != 0 {
		goto aD
	}
	bS = E
aE:
	F = bS
aF:
	d5 = m.G1
	if d5 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eg = m.G1
	if eg == 1 {
		o = V
		p = W
		q = aE
		r = aF
		s = k
		t = aG
		u = R
		v = X
		w = Y
		x = ay
		y = O
		z = P
		A = Q
		B = 6
		goto a
	}
	a6 = bT
	goto P
av:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 24
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(S)))
	dN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aH = dM
	a1 = dR
	a2 = dN
	a3 = dO
	a4 = dP
	bL = dQ
	goto aw
aH:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aH
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = E
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 24
	bT = 0
	goto d
ax:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bM = dY
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(aH)))
	E = bN
	bO = base.B2i32(bN == 0)
	goto aA
aB:
	if bO != 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bP = d1 - a5
	bQ = E + a5
	aI = (-12 - bQ) & 3
	if uint32(bP) < uint32(aI) {
		goto e
	}
	if !(uint32(bP-aI) < 24) {
		*(*int32)(unsafe.Add(a, uint32(E+8))) = aI + a5 + 24
		F = aI + (bQ + 12)
		goto aF
	}
e:
	goto aC
aD:
	m.StepsLeft = c - 1
	d3 = Fn11465(m, aH, 24, 4)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aH
	}
	bS = d3
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a1
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(a2)
	d6 = 5
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(d6)
	e5 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = e6
	bT = F
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(aE))) = a6
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	bV = d + 32
	ei = *(*int32)(unsafe.Add(a, uint32(bV)))
	ej = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ej
	a7 = bV
	aa = bU
	a8 = base.B2i32(bU != ei)
	goto R
S:
	if a8 != 0 {
		goto aI
	}
	el = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if el == Z {
		em = *(*int32)(unsafe.Add(a, uint32(d+40)))
		b0 = em
		goto Y
	}
aI:
	a9 = d + 40
	aJ = d + 4
	ba = d + 364
	bb = Z - aa
	goto T
U:
	eo = m.G1
	if eo == 2 {
		goto aJ
	}
	aL = aJ
	bc = ba
	bd = aa
	be = bb
aK:
	ex = m.G1
	ey = m.G1
	if ey == 2 {
		goto aL
	}
	bW = 0
aM:
	if base.B2i32(ex == 0)|base.B2i32(bW == 0) != 0 {
		goto aN
	}
	bY = aL
aO:
	eH = m.G1
	if eH == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eR = m.G1
	if eR == 1 {
		o = Z
		p = a7
		q = aa
		r = a9
		s = k
		t = aJ
		u = ba
		v = bb
		w = Y
		x = ay
		y = O
		z = P
		A = Q
		B = 7
		goto a
	}
	bf = bZ
	goto V
aJ:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(aK)))
	eu = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = et
	bc = eu
	bd = ev
	be = ew
	goto aK
aQ:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bX
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = be
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	bZ = 0
	goto f
aL:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bW = eE
	goto aM
aN:
	bX = 0
	m.StepsLeft = c - 1
	eF = Fn11519(m, aL, bc, bd, be, bX)
	a = m.M
	c = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto aQ
	}
	bY = eF
	goto aO
aP:
	bZ = bY
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bf
	*(*int32)(unsafe.Add(a, uint32(d+36))) = Z
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(k+28))) = b0
	m.G0 = b + 112
	m.StepsLeft = c
	return k
}
func Fn12163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dI, dJ, dK, dL, dM, z, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, R, S, bP, bQ, G, H, w, x, a7, h, I, y int32
	var a8, d0, d1, d2, d3, d4, d5, d6, g, d7, d8, bR, e, al, d9, bS int32
	var ea, eb, bT, a9, bU, ec, ed, ac, am, E, ee, bV, ef, bW, ba, eg int32
	var eh, ei, ej, ek, bX, el, em, W, bY, en, eo, ep, eq, er, es, et int32
	var bb, eu, bZ, an, b0, ev, ao, ew, b1, ex, ey, bc, ez, ad, b2, eA int32
	var eB, bd, eC, eD, b3, eE, b4, eF, b5, b6, b7, eG, eH, eI, eJ, eK int32
	var eL, b8, eM, eN, eO, be, eP, ap, eQ, b9, T, L, eR, ca, eS, X int32
	var aq, eT, cb, eU, eV, eW, eX, eY, eZ, e0, bf, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, cc, cd, e9, fa, ar, fb, fc, fd, fe, ff, fg, ce, fh int32
	var fi, fj, fk, fl, cf, cg, fm, c, fn, ch, as, fo, fp, fq, fr, fs int32
	var at, ft, fu, fv, fw, O, ae, ci, cj, fx, fy, fz, fA, fB, fC, fD int32
	var bg, fE, fF, ck, fG, cl, fH, cm, au, J, cn, fI, af, fJ, co, fK int32
	var fL, bh, fM, fN, cp, bi, fO, cq, cr, fP, fQ, bj, fR, cs, fS, fT int32
	var ct, cu, cv, cw, fU, fV, fW, fX, fY, fZ, av, f0, f1, f2, cx, f3 int32
	var aw, f4, f5, bk, f6, f7, f8, f9, ga, ag, gb, gc, gd, ge, gf, bl int32
	var bm, bn, bo, bp, gg, gh, gi, gj, gk, gl, gm, bq, gn, cy, gp, gq int32
	var K, gr, gs, gt, cz, gu, cA, gv, gw, cB, cC, gx, gy, gz, gA, gB int32
	var gC, ah, gD, gE, gF, cD, gG, d, gH, ai, gI, cE, gJ, gK, gL, gM int32
	var gN, gO, gP, br, gQ, gR, gS, gT, gU, gV, gW, gX, cF, cG, gY, gZ int32
	var cH, g0, g1, g2, g3, g4, g5, cI, g6, g7, g8, g9, ha, cJ, hb, f int32
	var hc, hd, he, A, hf, hg, Y, ax, U, hh, hi, hj, cK, ay, B, hk int32
	var hl, hm, hn, ho, az, hp, cL, hq, hr, hs, ht, hu, cM, hv, hw, aA int32
	var cN, hx, bs, hy, hz, hA, hB, hC, hD, hE, hF, cO, hG, hH, bt, hI int32
	var cP, cQ, cR, hJ, hK, cS, hL, hM, hN, hO, hP, hQ, cT, hR, hS, hT int32
	var cU, hU, C, hV, hW, hX, aB, hY, cV, hZ, h0, h1, h2, h3, cW, h4 int32
	var h5, aC, cX, h6, h7, h8, h9, ia, ib, ic, cY, id, ie, bu, ig, cZ int32
	var ih, ii, c0, ij, ik, il, im, in, io, ip, c1, iq, ir, is, c2, it int32
	var N, iu, bv, c3, c4, c5, iv, c6, aD, Z, aE, bw, iw, c7, ix, iy int32
	var iz, iA, iB, c8, iC, iD, aF, c9, iE, iF, iG, iH, iI, iJ, iK, da int32
	var iL, iM, bx, iN, db, iO, iP, dc, iQ, iR, iS, iT, iU, iV, iW, dd int32
	var iX, iY, iZ, de, i0, P, df, i1, aG, i2, dg, i3, i4, i5, i6, i7 int32
	var dh, i8, i9, aH, di, ja, jb, jc, jd, je, jf, jg, dj, jh, ji, by int32
	var jj, dk, jk, jl, dl, jm, jn, jo, jp, jq, jr, js, dm, jt, ju, jv int32
	var dn, jw, V, jx, jy, jz, aI, aJ, jA, jB, jC, Q, jD, jE, jF, aK int32
	var aL, jG, jH, jI, jJ, jK, aa, ab, jL, jM, jN, jO, jP, aM, aN, jQ int32
	var jR, jS, aO, jT, jU, jV, jW, aP, aQ, aR, jX, jY, jZ, do, bz, bA int32
	var bB, bC, bD, bE, bF, aj, j0, j1, j2, j3, j4, aS, dp, aT, dq, j5 int32
	var dr, aU, ds, j6, dt, du, j7, bG, dv, j8, dw, j9, ka, dx, dy, dz int32
	var kb, dA, kc, bH, kd, ke, kf, kg, kh, ki, kj, kk, bI, kl, km, kn int32
	var ko, kp, kq, kr, ks, dB, kt, ku, kv, kw, kx, ky, kz, dC, kA, kB int32
	var kC, kD, kE, kF, kG, ak, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, kH, dD, kI, kJ, kK, kL, kM, bJ, kN, kO, kP, a6, bK, bL, kQ int32
	var kR, kS, kT, kU, kV, kW, bM, kX, dE, kY, kZ, bN, k0, dF, k1, k2 int32
	var dG, dH, k3, k4, k5, k6, k7, k8, bO, k9, la, lb, lc, ld, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, le, lf, lg, lh, li int32
	var lj, D, lk, ll, lm int32
	F = 0
	dI = m.G1
	if dI == 2 {
		goto t
	}
	R = l0
	S = l1
	bP = l2
	bQ = F
	G = F
	H = F
	w = F
	x = F
	a7 = F
	h = F
	I = F
	y = F
	a8 = F
u:
	d0 = m.G1
	if d0 == 2 {
		goto v
	}
	g = F
w:
	d7 = m.G1
	if d7 == 0 {
		goto x
	}
	e = bP
	al = bQ
y:
	d9 = m.G1
	if d9 == 0 {
		goto z
	}
	ac = al
	am = a7
	E = a8
A:
	ee = m.G1
	if ac != 0 {
		goto B
	}
	bV = 1
C:
	if bV == 0 {
		T = R
		L = am
		goto d
	}
	ef = m.G1
	bW = 0
	if base.B2i32(ef == bW)|base.B2i32(g == bW) != 0 {
		goto D
	}
	ap = am
E:
	eQ = m.G1
	if eQ == 0 {
		goto F
	}
	T = R
	L = ap
d:
	eR = m.G1
	if eR == 0 {
		goto G
	}
	X = S
	aq = ac
H:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
	c = T
J:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aw = aq
L:
	f4 = m.G1
	if f4 == 0 {
		goto M
	}
N:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	d = X
P:
	gH = m.G1
	if gH != 0 {
		goto Q
	}
	ai = e + 24
R:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	f = L
T:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	A = I
V:
	hf = m.G1
	if hf == 0 {
		goto W
	}
	Y = ai
	ax = G
	U = H
X:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	hj = m.G1
	if hj == 0 {
		goto aa
	}
	ay = ax
	B = E
ab:
	hk = m.G1
	if hk == 0 {
		goto ac
	}
	az = ay
ad:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	C = y
af:
	hV = m.G1
	if hV == 0 {
		goto ag
	}
	aB = az
ah:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(g == 8) != 0 {
		goto ai
	}
	N = U
aj:
	iu = m.G1
	if iu == 0 {
		goto ak
	}
	aD = Y
	Z = aB
	aE = w
	bw = x
al:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
	P = bw
an:
	if Z != 0 {
		goto ao
	}
	df = 0
ap:
	i1 = m.G1
	if i1 != 0 {
		goto aq
	}
	aG = df
ar:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(g == 10) != 0 {
		goto as
	}
	V = Z
at:
	jx = m.G1
	if jx == 0 {
		goto au
	}
	aI = aG
	aJ = aE
av:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(g == 11) != 0 {
		goto aw
	}
	Q = aI
ax:
	jD = m.G1
	if jD == 0 {
		goto ay
	}
	aK = aJ
	aL = h
az:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(g == 12) != 0 {
		goto aA
	}
aB:
	jI = m.G1
	if jI == 0 {
		goto aC
	}
	aa = aK
	ab = aL
aD:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(g == 13) != 0 {
		goto aE
	}
aF:
	jN = m.G1
	if jN == 0 {
		goto aG
	}
	aM = V
	aN = N
aH:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 14) != 0 {
		goto aI
	}
	aO = aN
aJ:
	jT = m.G1
	if jT == 0 {
		goto aK
	}
	aP = aM
	aQ = P
	aR = A
aL:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(g == 15) != 0 {
		goto aM
	}
	do = Q
aN:
	bz = aP
	bA = aO
	bB = aa
	bC = aQ
	bD = ab
	bE = aR
	bF = C
	aj = do
aO:
	j0 = m.G1
	if j0 == 0 {
		goto aP
	}
	bH = c
aQ:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(g == 16) != 0 {
		goto aR
	}
aS:
	kG = m.G1
	if kG == 0 {
		goto aT
	}
	ak = bH
	aV = d
	aW = aj
	aX = bz
	aY = bA
	aZ = bB
	a0 = bC
	a1 = f
	a2 = bD
	a3 = bE
	a4 = bF
	a5 = B
b:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(g == 17) != 0 {
		goto aU
	}
aV:
	ld = m.G1
	if ld == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 52
	dM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+44))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = dN
	S = dZ
	bP = dO
	bQ = dP
	G = dQ
	H = dR
	w = dS
	x = dT
	a7 = dU
	h = dV
	I = dW
	y = dY
	a8 = dX
	goto u
a:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = v
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 52
	m.StepsLeft = b
	return 0
v:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	g = d6
	goto w
x:
	d8 = m.G0
	bR = d8 - 32
	m.G0 = bR
	e = bR
	al = base.B2i32(R <= 0)
	goto y
z:
	if al != 0 {
		ak = R
		aV = S
		aW = al
		aX = G
		aY = H
		aZ = w
		a0 = x
		a1 = a7
		a2 = h
		a3 = I
		a4 = y
		a5 = a8
		goto b
	}
	bS = 2
	ea = *(*int32)(unsafe.Add(a, uint32(R<<(uint(bS)%32)+S-4)))
	eb = m.G0
	bT = 16
	a9 = eb - bT
	m.G0 = a9
	m.StepsLeft = b - 1
	bU = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bU
	ec = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	m.StepsLeft = b - 1
	ed = Fn10683(m, ec)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + bT
	ac = base.B2i32(ed == 0)
	am = bS
	E = ea
	goto A
B:
	bV = ee
	goto C
D:
	ba = 0
	eg = m.G1
	if eg == 2 {
		goto aX
	}
	W = E
	bY = ba
aY:
	en = m.G1
	if en == 2 {
		goto aZ
	}
	bb = ba
a0:
	eu = m.G1
	if eu == 0 {
		goto a1
	}
	an = bY
	b0 = ba
a2:
	ev = m.G1
	if ev == 0 {
		goto a3
	}
	ao = an
a4:
	ew = m.G1
	b1 = 0
	if base.B2i32(ew == b1)|base.B2i32(bb == b1) != 0 {
		goto a5
	}
	bc = W
a6:
	ez = m.G1
	if ez == 0 {
		goto a7
	}
	ad = bc
	b2 = ao
a8:
	eA = m.G1
	if eA == 0 {
		goto a9
	}
	bd = b2
ba:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(bb == 1) != 0 {
		goto bb
	}
	b4 = ad
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eP = m.G1
	if eP == 1 {
		i = R
		j = S
		k = ac
		l = G
		n = H
		o = w
		p = x
		q = am
		r = h
		s = I
		t = y
		u = E
		v = 0
		goto a
	}
	ap = be
	goto E
aX:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bX)))
	em = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	W = el
	bY = em
	goto aY
e:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = b7
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	be = 0
	goto c
aZ:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bb = et
	goto a0
a1:
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	an = bZ
	b0 = bZ & 32768
	goto a2
a3:
	if b0 != 0 {
		ad = W
		b2 = an
		goto a8
	}
	ao = int32(uint32(an)>>16) & 15
	goto a4
a5:
	m.StepsLeft = b - 1
	ex = Fn5876(m, W, ao)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		b5 = W
		b6 = ao
		b7 = 0
		goto e
	}
	bc = ex
	goto a6
a7:
	be = bc
	goto c
a9:
	eB = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bd = eB
	goto ba
bb:
	m.StepsLeft = b - 1
	eD = Fn5876(m, ad, bd)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eE = m.G1
	if eE == b3 {
		b5 = ad
		b6 = bd
		b7 = b3
		goto e
	}
	b4 = eD
	goto bc
bd:
	be = b4
	goto c
F:
	b9 = R - 1
	if b9 != 0 {
		T = b9
		L = ap
		goto d
	}
	ak = 0
	aV = S
	aW = ac
	aX = G
	aY = H
	aZ = w
	a0 = x
	a1 = ap
	a2 = h
	a3 = I
	a4 = y
	a5 = E
	goto b
G:
	ca = base.B2i32(T != 1)
	if T != 1 {
		ak = T
		aV = S
		aW = ca
		aX = G
		aY = H
		aZ = w
		a0 = x
		a1 = L
		a2 = h
		a3 = I
		a4 = y
		a5 = E
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	X = eS
	aq = ca
	goto H
I:
	cb = 0
	eU = m.G1
	if eU == 2 {
		goto be
	}
	bf = cb
bf:
	e1 = m.G1
	e2 = m.G1
	if e2 == 2 {
		goto bg
	}
	cc = cb
bh:
	if base.B2i32(e1 == 0)|base.B2i32(cc == 0) != 0 {
		goto bi
	}
	ar = bf
bj:
	fb = m.G1
	if fb == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cg = 1
	fm = m.G1
	if fm == cg {
		i = T
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = cg
		goto a
	}
	c = cf
	goto J
be:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bf = e0
	goto bf
bl:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + ce
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bf
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + ce
	cf = 0
	goto f
bg:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cc = e8
	goto bh
bi:
	cd = 1
	m.StepsLeft = b - 1
	e9 = Fn5534(m, cd, 52)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cd {
		goto bl
	}
	ar = e9
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 1
	cf = ar
	goto f
K:
	ch = 2
	as = 0
	fo = m.G1
	if fo == ch {
		goto bm
	}
	O = c
	ae = ch
	ci = as
	cj = as
bn:
	fx = m.G1
	if fx == 2 {
		goto bo
	}
	bg = as
bp:
	fE = m.G1
	if fE == 0 {
		goto bq
	}
	au = ci
	J = cj
	cn = as
br:
	fI = m.G1
	if fI == 0 {
		goto bs
	}
	af = ae
bt:
	fJ = m.G1
	co = 0
	if base.B2i32(fJ == co)|base.B2i32(bg == co) != 0 {
		goto bu
	}
	bh = au
bv:
	fM = m.G1
	if fM == 0 {
		goto bw
	}
bx:
	cp = af
	bi = bh
by:
	fO = m.G1
	if fO == 0 {
		goto bz
	}
	cq = cp
	cr = bi
bA:
	fP = m.G1
	if fP == 0 {
		goto bB
	}
	bj = O
bC:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bg == 1) != 0 {
		goto bD
	}
bE:
	fT = m.G1
	if fT == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f3 = m.G1
	if f3 == 1 {
		i = c
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 2
		goto a
	}
	aw = cx
	goto L
bm:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 16
	fs = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	fu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	O = ft
	ae = fu
	ci = fw
	cj = fv
	goto bn
h:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cw
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ct
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cv
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	cx = 0
	goto g
bo:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bg = fD
	goto bp
bq:
	fF = m.G0
	ck = fF - 16
	m.G0 = ck
	m.StepsLeft = b - 1
	Fn11730(m, O, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fG = Fn11734(m, O, 19480084, 3)
	a = m.M
	b = m.StepsLeft
	if fG != 0 {
		goto i
	}
	cl = int32(*(*int8)(unsafe.Add(a, _consts[96])))
	if 51 <= cl {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn11736(m, O)
	a = m.M
	b = m.StepsLeft
i:
	cm = 2
	au = cm
	J = ck
	cn = base.B2i32(ae != cm)
	goto br
j:
	m.StepsLeft = b - 1
	Fn11737(m, O)
	a = m.M
	b = m.StepsLeft
	goto i
bG:
	if cl != 51 {
		goto j
	}
	fH = int32(*(*int8)(unsafe.Add(a, _consts[97])))
	if 50 < fH {
		goto j
	}
	goto bH
bs:
	if base.B2i32(cn == 0)&base.B2i32(L == 2) != 0 {
		cp = ae
		bi = au
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	af = J + 4
	goto bt
bu:
	m.StepsLeft = b - 1
	fK = Fn5172(m, 5241, af, J)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		ct = O
		cu = af
		cv = au
		cw = 0
		goto h
	}
	bh = fK
	goto bv
bw:
	fN = *(*int32)(unsafe.Add(a, uint32(J)))
	if fN != 0 {
		cq = af
		cr = bh
		goto bA
	}
	goto bx
bz:
	m.G0 = J + 16
	cx = bi
	goto g
bB:
	m.StepsLeft = b - 1
	Fn11724(m, O)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(J)))
	bj = fQ
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5164(m, bj)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fS = m.G1
	if fS == cs {
		ct = bj
		cu = cq
		cv = cr
		cw = cs
		goto h
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aw
	goto N
O:
	bk = 0
	f6 = m.G1
	if f6 == 2 {
		goto bI
	}
	bl = X
	bm = 5236
	bn = 5237
	bo = bk
	bp = bk
bJ:
	gg = m.G1
	if gg == 2 {
		goto bK
	}
	bq = bk
bL:
	gn = m.G1
	cy = 0
	if base.B2i32(gn == cy)|base.B2i32(bq == cy) != 0 {
		goto bM
	}
	K = bo
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
bP:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(bq == 1) != 0 {
		goto bQ
	}
	cA = bp
bR:
	gv = m.G1
	if gv == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gG = m.G1
	if gG == 1 {
		i = c
		j = X
		k = aw
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 3
		goto a
	}
	d = cD
	goto P
bI:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 20
	ga = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bl = gb
	bm = gf
	bn = gc
	bo = gd
	bp = ge
	goto bJ
l:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cC
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bp
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 20
	cD = 0
	goto k
bK:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	bq = gm
	goto bL
bM:
	m.StepsLeft = b - 1
	gp = Fn5695(m, 32)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		cB = bo
		cC = 0
		goto l
	}
	K = gp
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	goto bP
bQ:
	m.StepsLeft = b - 1
	gt = Fn11470(m)
	a = m.M
	b = m.StepsLeft
	cz = 1
	gu = m.G1
	if gu == cz {
		cB = K
		cC = cz
		goto l
	}
	cA = gt
	goto bR
bS:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cA
	cD = K
	goto k
Q:
	ai = aw
	goto R
S:
	cE = 0
	gJ = m.G1
	if gJ == 2 {
		goto bT
	}
	br = cE
bU:
	gQ = m.G1
	gR = m.G1
	if gR == 2 {
		goto bV
	}
	cF = cE
bW:
	if base.B2i32(gQ == 0)|base.B2i32(cF == 0) != 0 {
		goto bX
	}
	cH = br
bY:
	g0 = m.G1
	if g0 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hb = m.G1
	if hb == 1 {
		i = c
		j = d
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 4
		goto a
	}
	f = cJ
	goto T
bT:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	br = gP
	goto bU
b0:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cI = 4
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + cI
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = br
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + cI
	cJ = 0
	goto m
bV:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	cF = gX
	goto bW
bX:
	cG = 1
	m.StepsLeft = b - 1
	gY = Fn5534(m, cG, 12)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == cG {
		goto b0
	}
	cH = gY
	goto bY
bZ:
	cJ = cH
	goto m
U:
	m.StepsLeft = b - 1
	hd = Fn11843(m, ai, f, d, c)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		i = c
		j = d
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = f
		r = h
		s = I
		t = y
		u = E
		v = 5
		goto a
	}
	A = hd
	goto V
W:
	hg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Y = 0
	ax = e + 16
	U = hg
	goto X
Y:
	m.StepsLeft = b - 1
	Fn12182(m, ax, U, c, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		i = c
		j = d
		k = Y
		l = ax
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = E
		v = 6
		goto a
	}
	goto Z
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = base.B2i32(cK == 0)
	B = cK
	goto ab
ac:
	if ay != 0 {
		hm = *(*int32)(unsafe.Add(a, uint32(e)+24))
		hn = *(*int32)(unsafe.Add(a, uint32(hm+336)))
		ho = *(*int32)(unsafe.Add(a, uint32(hn)))
		az = ho
		goto ad
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = ay
	bA = U
	bB = w
	bC = x
	bD = h
	bE = A
	bF = y
	aj = hl
	goto aO
ae:
	cL = 0
	hq = m.G1
	if hq == 2 {
		goto b1
	}
	aA = az
	cN = cL
b2:
	hx = m.G1
	if hx != 0 {
		goto b3
	}
	bs = 0
b4:
	hy = m.G1
	hz = m.G1
	if hz == 2 {
		goto b5
	}
	cO = cL
b6:
	if base.B2i32(hy == 0)|base.B2i32(cO == 0) != 0 {
		goto b7
	}
	bt = aA
b8:
	hI = m.G1
	if hI == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hU = m.G1
	if hU == 1 {
		i = c
		j = d
		k = Y
		l = az
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = B
		v = 7
		goto a
	}
	C = cU
	goto af
ca:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aA
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bs
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 8
	cU = 0
	goto n
b1:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(cM)))
	hw = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aA = hv
	cN = hw
	goto b2
b3:
	bs = cN
	goto b4
b5:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cO = hF
	goto b6
b7:
	m.StepsLeft = b - 1
	hG = Fn4485(m, aA)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto ca
	}
	bt = hG
	goto b8
b9:
	cP = 0
	if cP < bt {
		goto cb
	}
	cQ = cP
cc:
	cR = cQ & 16777215
	hJ = *(*int32)(unsafe.Add(a, _consts[9]))
	if cR < hJ {
		goto cd
	}
	cS = bs
ce:
	cU = cS
	goto n
cb:
	cQ = bt
	goto cc
cd:
	hK = *(*int32)(unsafe.Add(a, uint32(cR<<4)+uint32(_consts[10])))
	cS = hK
	goto ce
ag:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+216)))
	aB = hX
	goto ah
ai:
	cV = 0
	hZ = m.G1
	if hZ == 2 {
		goto cf
	}
	aC = aB
	cX = cV
cg:
	h6 = m.G1
	if h6 == 2 {
		goto ch
	}
	cY = cV
ci:
	id = m.G1
	if id == 0 {
		goto cj
	}
	bu = cX
ck:
	ig = m.G1
	cZ = 0
	if base.B2i32(ig == cZ)|base.B2i32(cY == cZ) != 0 {
		goto cl
	}
	c0 = aC
cm:
	ij = m.G1
	if ij == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	it = m.G1
	if it == 1 {
		i = c
		j = d
		k = Y
		l = aB
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 8
		goto a
	}
	N = c2
	goto aj
cf:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aC = h4
	cX = h5
	goto cg
co:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aC
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bu
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	c2 = 0
	goto o
ch:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	cY = ic
	goto ci
cj:
	ie = *(*int32)(unsafe.Add(a, _consts[43]))
	bu = ie
	goto ck
cl:
	m.StepsLeft = b - 1
	ih = Fn3887(m, bu, aC)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto co
	}
	c0 = ih
	goto cm
cn:
	c2 = c0
	goto o
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(bv+240)))
	c4 = 0
	c5 = base.B2i32(c3 == c4)
	if c5 == c4 {
		goto cp
	}
	c6 = Y
cq:
	aD = c6
	Z = c3
	aE = c5
	bw = bv
	goto al
cp:
	iv = *(*int32)(unsafe.Add(a, uint32(bv+216)))
	c6 = iv
	goto cq
am:
	c7 = 0
	ix = m.G1
	if ix == 2 {
		goto cr
	}
	aF = aD
	c9 = c7
cs:
	iE = m.G1
	if iE == 2 {
		goto ct
	}
	da = c7
cu:
	iL = m.G1
	if iL == 0 {
		goto cv
	}
	bx = c9
cw:
	iN = m.G1
	db = 0
	if base.B2i32(iN == db)|base.B2i32(da == db) != 0 {
		goto cx
	}
	dc = aF
cy:
	iQ = m.G1
	if iQ == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i0 = m.G1
	if i0 == 1 {
		i = c
		j = d
		k = aD
		l = Z
		n = N
		o = aE
		p = bw
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 9
		goto a
	}
	P = de
	goto an
cr:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 8
	iB = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(c8)))
	iD = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aF = iC
	c9 = iD
	goto cs
cA:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aF
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = bx
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 8
	de = 0
	goto p
ct:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	da = iK
	goto cu
cv:
	iM = *(*int32)(unsafe.Add(a, _consts[43]))
	bx = iM
	goto cw
cx:
	m.StepsLeft = b - 1
	iO = Fn3887(m, bx, aF)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cA
	}
	dc = iO
	goto cy
cz:
	de = dc
	goto p
ao:
	df = Z + 1
	goto ap
aq:
	aG = aD
	goto ar
as:
	dg = 0
	i3 = m.G1
	if i3 == 2 {
		goto cB
	}
	aH = aG
	di = dg
cC:
	ja = m.G1
	if ja == 2 {
		goto cD
	}
	dj = dg
cE:
	jh = m.G1
	if jh == 0 {
		goto cF
	}
	by = di
cG:
	jj = m.G1
	dk = 0
	if base.B2i32(jj == dk)|base.B2i32(dj == dk) != 0 {
		goto cH
	}
	dl = aH
cI:
	jm = m.G1
	if jm == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jw = m.G1
	if jw == 1 {
		i = c
		j = d
		k = aG
		l = Z
		n = N
		o = aE
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 10
		goto a
	}
	V = dn
	goto at
cB:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 8
	i7 = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(dh)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	aH = i8
	di = i9
	goto cC
cK:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = 0
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aH
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = by
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 8
	dn = 0
	goto q
cD:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	dj = jg
	goto cE
cF:
	ji = *(*int32)(unsafe.Add(a, _consts[43]))
	by = ji
	goto cG
cH:
	m.StepsLeft = b - 1
	jk = Fn3887(m, by, aH)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto cK
	}
	dl = jk
	goto cI
cJ:
	dn = dl
	goto q
au:
	jy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aI = jy
	aJ = jz
	goto av
aw:
	m.StepsLeft = b - 1
	jB = Fn12148(m, aI, C, N, P, V, aJ)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		i = c
		j = d
		k = aI
		l = V
		n = N
		o = aJ
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 11
		goto a
	}
	Q = jB
	goto ax
ay:
	jE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aK = jE
	aL = jF
	goto az
aA:
	m.StepsLeft = b - 1
	Fn12186(m, aK, N, Q, aL)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		i = c
		j = d
		k = Q
		l = V
		n = N
		o = aK
		p = P
		q = f
		r = aL
		s = A
		t = C
		u = B
		v = 12
		goto a
	}
	goto aB
aC:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aa = jJ
	ab = jK
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn12187(m, aa, N, P, V, ab)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		i = c
		j = d
		k = Q
		l = V
		n = N
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 13
		goto a
	}
	goto aF
aG:
	jO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aM = jO
	aN = jP
	goto aH
aI:
	m.StepsLeft = b - 1
	jR = Fn12149(m, aM, A, C, Q, aN)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		i = c
		j = d
		k = Q
		l = aM
		n = aN
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 14
		goto a
	}
	aO = jR
	goto aJ
aK:
	jU = *(*int32)(unsafe.Add(a, _consts[98]))
	jV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aP = jU
	aQ = jV
	aR = jW
	goto aL
aM:
	m.StepsLeft = b - 1
	jY = Fn12188(m, aP, aQ, aO, C, Q, aR)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		i = c
		j = d
		k = Q
		l = aP
		n = aO
		o = aa
		p = aQ
		q = f
		r = ab
		s = aR
		t = C
		u = B
		v = 15
		goto a
	}
	do = jY
	goto aN
aP:
	j1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch j1 - 2 {
	case 0:
		goto cL
	default:
	case 2:
		goto cM
	}
r:
	m.StepsLeft = b - 1
	Fn5720(m, d, 32)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn11494(m, aS+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11467(m, aS+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11467(m, aS+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, aS, 576)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if dp != 0 {
		goto cN
	}
cO:
	dr = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dr != 0 {
		goto cP
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, f, 12)
	a = m.M
	b = m.StepsLeft
	dt = 0
	du = c + 32
	j7 = *(*int32)(unsafe.Add(a, uint32(du)))
	if j7 != 0 {
		goto cR
	}
	dz = 0
cS:
	kb = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5720(m, kb, dz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, c, 52)
	a = m.M
	b = m.StepsLeft
	dA = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dA
	kc = *(*int32)(unsafe.Add(a, uint32(dA)))
	if B == 0 {
		goto cT
	}
	bH = kc
	goto aQ
cM:
	j4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11495(m, j4)
	a = m.M
	b = m.StepsLeft
	goto r
cL:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)))
	j3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5720(m, j2, j3)
	a = m.M
	b = m.StepsLeft
	goto r
cN:
	aT = dp
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aT)))
	j5 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	m.StepsLeft = b - 1
	Fn5720(m, aT, j5+12)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		aT = dq
		goto cU
	}
	goto cO
cP:
	aU = dr
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aU)))
	j6 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	m.StepsLeft = b - 1
	Fn5720(m, aU, j6+12)
	a = m.M
	b = m.StepsLeft
	if ds != 0 {
		aU = ds
		goto cV
	}
	goto cQ
cR:
	bG = dt
	dv = dt
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	dw = j8 + bG
	j9 = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	ka = *(*int32)(unsafe.Add(a, uint32(dw)))
	m.StepsLeft = b - 1
	Fn5720(m, j9, ka<<3)
	a = m.M
	b = m.StepsLeft
	dx = dv + 1
	dy = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(dx) < uint32(dy) {
		bG = bG + 12
		dv = dx
		goto cW
	}
	dz = dy * 12
	goto cS
cT:
	m.G0 = e + 32
	m.StepsLeft = b
	return aj
aR:
	ke = m.G1
	if ke == 2 {
		goto cX
	}
	bI = aj
cY:
	kl = m.G1
	km = m.G1
	if km == 2 {
		goto cZ
	}
	dB = 0
c0:
	if base.B2i32(kl == 0)|base.B2i32(dB == 0) != 0 {
		goto c1
	}
c2:
	ku = m.G1
	if ku == 0 {
		goto c3
	}
c4:
	kF = m.G1
	if kF == 1 {
		i = bH
		j = d
		k = aj
		l = bz
		n = bA
		o = bB
		p = bC
		q = f
		r = bD
		s = bE
		t = bF
		u = B
		v = 16
		goto a
	}
	goto aS
cX:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	bI = kk
	goto cY
c5:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	dC = 4
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + dC
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = bI
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + dC
	goto c4
cZ:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	dB = ks
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5154(m, bI, 6, 10)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		goto c5
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	dD = 1
	kI = m.G1
	if kI == 2 {
		goto c6
	}
	a6 = ak
	bK = dD
	bL = dD
c7:
	kQ = m.G1
	if kQ == 2 {
		goto c8
	}
	bM = 0
c9:
	kX = m.G1
	dE = 0
	if base.B2i32(kX == dE)|base.B2i32(bM == dE) != 0 {
		goto da
	}
	bN = a6
db:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(bM == 1) != 0 {
		goto dc
	}
dd:
	k2 = m.G1
	if k2 == 0 {
		goto de
	}
df:
	lc = m.G1
	if lc == 1 {
		i = ak
		j = aV
		k = aW
		l = aX
		n = aY
		o = aZ
		p = a0
		q = a1
		r = a2
		s = a3
		t = a4
		u = a5
		v = 17
		goto a
	}
	goto aV
c6:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	kO = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	a6 = kN
	bK = kO
	bL = kP
	goto c7
s:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = dH
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dG
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bL
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 12
	goto df
c8:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	bM = kW
	goto c9
da:
	m.StepsLeft = b - 1
	kY = Fn10703(m, a6, bK, bL)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		dG = a6
		dH = 0
		goto s
	}
	bN = kY
	goto db
dc:
	m.StepsLeft = b - 1
	Fn5130(m, bN)
	a = m.M
	b = m.StepsLeft
	dF = 1
	k1 = m.G1
	if k1 == dF {
		dG = bN
		dH = dF
		goto s
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
