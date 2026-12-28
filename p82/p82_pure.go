package p82

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p72"
	"math"
	"unsafe"
)

func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bh, bi, bj, bk, bl, x, bm, bn, bo, bp, bq, p, i, j, ax int32
	var ay, br, bs, bt, bu, bv, bw, bx, c, by, bz, az, aA, aB, l, d int32
	var bA, bB, aC, bC, bD, E, bE, aD, bF, aE, bG, F, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ad, bP, bQ, bR, bS, bT, bU, bV, bW, aF, bX, bY int32
	var bZ, b0, b1, b2, b3, aG, b4, b5, b6, b7, b8, b9, ca, G, cb, cc int32
	var cd, n, ce, H, I, cf, cg, ch, ci, cj, ck, q, cl, cm, cn, co int32
	var cp, cq, aH, aI, aJ, o, ae, af, cr, cs, ct, cu, cv, cw, cx, aK int32
	var cy, ag, aL, ah, cz, J, aM, cA, cB, K, ai, y, cC, aN, cD, cE int32
	var cF, cG, cH, aj, cI, cJ, cK, L, ak, al, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, aO, aP, cT, cU, aQ, cV, cW, cX, cY, cZ, c0, c1, am, c2 int32
	var c3, c4, aR, c5, aS, c6, aT, aU, aV, aW, an, c7, aX, aY, c8, c9 int32
	var da, db, dc, dd, r, de, df, dg, dh, di, aZ, a0, s, t, dj, a1 int32
	var dk, dl, dm, dn, do, N, dp, dq, dr, ds, ao, ap, O, a2, dt, du int32
	var dv, dw, dx, dy, dz, a3, dA, dB, aq, ar, dC, a4, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, P, dM, dN, dO, dP, dQ, dR, dS, Q, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, as, d1, d2, d3, d4, d5, d6, d7, d8, a5 int32
	var d9, ea, eb, ec, ed, ee, ef, a6, eg, eh, ei, ej, ek, el, em, a7 int32
	var a8, R, en, S, eo, ep, eq, er, es, T, et, eu, ev, ew, u, U int32
	var a9, ba, ex, ey, ez, eA, eB, eC, eD, v, eE, eF, at, au, bb, V int32
	var w, eG, bc, W, eH, z, eI, bd, be, eJ, eK, X, eL, eM, bf, eN int32
	var eO, Y, Z, eP, eQ, eR, eS, av, eT, eU, aa, ab, eV, bg, eW, eX int32
	var aw, eY, eZ, e0, A, B, C, e1, e2, e3, e4, e5, e6, ac, e7, e8 int32
	var e9, fa, fb, e, f, g, h, fc, fd, fe, ff, fg, fh, D, fi, fj int32
	var fk int32
	_ = dD
	k = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	p = l0
	i = l1
	j = l2
	ax = k
	ay = k
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	c = k
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	aB = k
	l = ax
	d = ay
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
m:
	bB = m.G1
	aC = 0
	if base.B2i32(bB == aC)|base.B2i32(c == aC) != 0 {
		goto n
	}
	E = p
o:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(c == 1) != 0 {
		goto p
	}
	F = E
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 2) != 0 {
		goto r
	}
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	G = F
u:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(c == 3) != 0 {
		goto v
	}
	n = G
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	H = j
	I = l
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(c == 4) != 0 {
		goto z
	}
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	s = H
	t = I
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 6) != 0 {
		goto F
	}
	Q = n
G:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(c == 7) != 0 {
		goto H
	}
I:
	em = m.G1
	if em == 0 {
		goto J
	}
	a7 = Q
	a8 = s
	R = t
K:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(c == 8) != 0 {
		goto L
	}
M:
	fb = m.G1
	if fb == 0 {
		goto N
	}
	m.StepsLeft = b
	return
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	p = bm
	i = bn
	j = bo
	ax = bq
	ay = bp
	goto g
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = h
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = g
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 20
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
	c = bx
	goto i
j:
	bz = m.G0
	az = bz - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+292))
	aB = base.B2i32(aA == 0)
	l = aA
	d = az
	goto k
l:
	if aB != 0 {
		G = p
		goto u
	}
	if j != 0 {
		a7 = p
		a8 = j
		R = l
		goto K
	}
	goto m
n:
	m.StepsLeft = b - 1
	bC = Fn110(m, p, i)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		e = p
		f = j
		g = l
		h = 0
		goto a
	}
	E = bC
	goto o
p:
	aD = 0
	m.StepsLeft = b - 1
	bF = Fn111(m, i, E, aD, aD)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bG = m.G1
	if bG == aE {
		e = E
		f = j
		g = l
		h = aE
		goto a
	}
	F = bF
	goto q
r:
	bI = m.G1
	if bI == 2 {
		goto O
	}
	ad = F
P:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto Q
	}
	aF = 0
R:
	if base.B2i32(bP == 0)|base.B2i32(aF == 0) != 0 {
		goto S
	}
T:
	bY = m.G1
	if bY == 0 {
		goto U
	}
V:
	b9 = m.G1
	if b9 == 1 {
		e = F
		f = j
		g = l
		h = 2
		goto a
	}
	goto s
O:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ad = bO
	goto P
W:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aG
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ad
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aG
	goto V
Q:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aF = bW
	goto R
S:
	m.StepsLeft = b - 1
	Fn2486(m, ad, 6, 10)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	cc = Fn110(m, G, i)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		e = G
		f = j
		g = l
		h = 3
		goto a
	}
	n = cc
	goto w
x:
	H = d + 12
	I = d + 8
	goto y
z:
	cg = m.G1
	if cg == 2 {
		goto X
	}
	aH = 0
	aI = k
	aJ = k
	o = i
	ae = H
	af = I
Y:
	cr = m.G1
	if cr == 2 {
		goto Z
	}
	aK = k
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	K = aH
	ai = aI
	y = aJ
ac:
	cC = m.G1
	aN = 0
	if base.B2i32(cC == aN)|base.B2i32(aK == aN) != 0 {
		goto ad
	}
	aS = K
ae:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
c:
	dh = m.G1
	if dh == 1 {
		e = n
		f = H
		g = I
		h = 4
		goto a
	}
	goto A
X:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aH = cq
	aI = co
	aJ = cp
	o = cl
	ae = cm
	af = cn
	goto Y
ag:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = K
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	goto c
Z:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aK = cx
	goto aa
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ag) < uint32(aL) {
		goto ah
	}
	ah = aL
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	J = ah
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cz) < uint32(J) {
		goto ak
	}
al:
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	K = ah
	ai = cB
	y = J
	goto ac
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	ah = ag
	goto ai
ak:
	aM = J - 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cA != 10 {
		J = aM
		goto aj
	}
	goto al
ad:
	cD = m.G1
	if cD == 2 {
		goto am
	}
	L = y
	ak = K
	al = ai
an:
	cL = m.G1
	cM = m.G1
	if cM == 2 {
		goto ao
	}
	aO = 0
ap:
	if base.B2i32(cL == 0)|base.B2i32(aO == 0) != 0 {
		goto aq
	}
	aQ = L
ar:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c5 = m.G1
	if c5 == 1 {
		goto ag
	}
	aS = aR
	goto ae
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	L = cI
	ak = cJ
	al = cK
	goto an
at:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aP
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(am))) = L
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	aR = 0
	goto d
ao:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aO = cS
	goto ap
aq:
	aP = 0
	m.StepsLeft = b - 1
	cT = Fn5954(m, L, ak, al, aP)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto at
	}
	aQ = cT
	goto ar
as:
	aR = aQ
	goto d
af:
	aT = 1
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aU) < uint32(y) {
		goto au
	}
	aY = aT
av:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	goto c
au:
	aV = aT
	aW = y
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = aW - 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	aX = aV + base.B2i32(c7 == 10)
	if uint32(aU) < uint32(an) {
		aV = aX
		aW = an
		goto aw
	}
	aY = aX
	goto av
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	s = aZ
	t = a0
	goto C
D:
	a1 = 0
	dk = m.G1
	if dk == 2 {
		goto ax
	}
	ao = n
	ap = 16874855
	O = d
	a2 = a1
ay:
	dt = m.G1
	if dt == 2 {
		goto az
	}
	a3 = a1
aA:
	dA = m.G1
	if dA == 0 {
		goto aB
	}
	ar = a2
aC:
	dC = m.G1
	a4 = 0
	if base.B2i32(dC == a4)|base.B2i32(a3 == a4) != 0 {
		goto aD
	}
aE:
	dF = m.G1
	if dF == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dP = m.G1
	if dP == 1 {
		e = n
		f = s
		g = t
		h = 5
		goto a
	}
	goto E
ax:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	dq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ao = dp
	ap = dq
	O = dr
	a2 = ds
	goto ay
aG:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ar
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	goto e
az:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a3 = dz
	goto aA
aB:
	dB = m.G0
	aq = dB - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = O
	ar = aq
	goto aC
aD:
	m.StepsLeft = b - 1
	dD = Fn5794(m, ao, ap, O)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aG
	}
	goto aE
aF:
	m.G0 = ar + 16
	goto e
F:
	m.StepsLeft = b - 1
	dR = Fn111(m, i, n, s, t)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		e = n
		f = s
		g = t
		h = 6
		goto a
	}
	Q = dR
	goto G
H:
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	as = Q
aI:
	d1 = m.G1
	d2 = m.G1
	if d2 == 2 {
		goto aJ
	}
	a5 = 0
aK:
	if base.B2i32(d1 == 0)|base.B2i32(a5 == 0) != 0 {
		goto aL
	}
aM:
	ea = m.G1
	if ea == 0 {
		goto aN
	}
aO:
	el = m.G1
	if el == 1 {
		e = Q
		f = s
		g = t
		h = 7
		goto a
	}
	goto I
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	as = d0
	goto aI
aP:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + a6
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = as
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + a6
	goto aO
aJ:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	a5 = d8
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2486(m, as, 6, 10)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	S = 0
	eo = m.G1
	if eo == 2 {
		goto aQ
	}
	u = R
	U = R
	a9 = S
	ba = S
aR:
	ex = m.G1
	if ex == 2 {
		goto aS
	}
	v = S
aT:
	eE = m.G1
	if eE == 0 {
		goto aU
	}
	bb = S
	V = a9
	w = ba
aV:
	eG = m.G1
	if eG == 0 {
		goto aW
	}
	z = U
aX:
	eI = m.G1
	bd = 0
	if base.B2i32(eI == bd)|base.B2i32(v == bd) != 0 {
		goto aY
	}
	X = u
aZ:
	eL = m.G1
	if eL == 0 {
		goto a0
	}
a1:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(v == 1) != 0 {
		goto a2
	}
a3:
	eO = m.G1
	if eO == 0 {
		goto a4
	}
	Y = X
	Z = z
a5:
	eP = m.G1
	if eP == 0 {
		goto a6
	}
a7:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(v == 2) != 0 {
		goto a8
	}
	av = Y
a9:
	eT = m.G1
	if eT == 0 {
		goto ba
	}
	aa = av
	ab = Z
bb:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(v == 3) != 0 {
		goto bc
	}
	aw = aa
bd:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(v == 4) != 0 {
		goto be
	}
bf:
	e0 = m.G1
	if e0 == 0 {
		goto bg
	}
bh:
	fa = m.G1
	if fa == 1 {
		e = a7
		f = a8
		g = R
		h = 8
		goto a
	}
	goto M
aQ:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(T)))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = et
	U = eu
	a9 = ew
	ba = ev
	goto aR
b:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = C
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = V
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 16
	goto bh
aS:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	v = eD
	goto aT
aU:
	eF = m.G0
	at = eF - 16
	m.G0 = at
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = au
	bb = au
	V = au
	w = at
	goto aV
aW:
	bc = bb
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	if W == 0 {
		Y = u
		Z = U
		goto a5
	}
	eH = *(*int32)(unsafe.Add(a, uint32(W)))
	if eH != u {
		bc = W
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = U
	z = V + 76
	goto aX
aY:
	be = 0
	m.StepsLeft = b - 1
	eJ = Fn7154(m, u, be, 7)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		A = u
		B = z
		C = be
		goto b
	}
	X = eJ
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2494(m, V, 7)
	a = m.M
	b = m.StepsLeft
	bf = 1
	eN = m.G1
	if eN == bf {
		A = X
		B = z
		C = bf
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Y
	goto a7
a8:
	m.StepsLeft = b - 1
	eR = Fn4915(m, 16823943)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		A = Y
		B = Z
		C = 2
		goto b
	}
	av = eR
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = av
	eU = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = w + 4
	ab = eU
	goto bb
bc:
	bg = 3
	m.StepsLeft = b - 1
	eW = Fn4440(m, bg, aa, ab)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		A = aa
		B = ab
		C = bg
		goto b
	}
	aw = eW
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2474(m, aw)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		A = aw
		B = ab
		C = 4
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aK, aL, aM, aN, aO, t, aP, aQ, aR, aS, aT, aU, c, e, ak int32
	var O, g, h, aV, aW, aX, aY, aZ, a0, a1, i, a2, x, a3, U, V int32
	var P, y, a4, al, W, a5, am, a6, a7, z, a8, a9, an, ao, X, j int32
	var k, ba, A, ap, Y, Z, aa, bb, aq, bc, bd, ar, B, be, as, bf int32
	var C, bg, at, au, d, ab, D, Q, bh, R, ac, ad, bi, bj, bk, av int32
	var bl, aw, bm, S, bn, f, T, bo, bp, bq, br, bs, ax, ay, az, aA int32
	var aB, aC, aD, aE, bt, E, F, G, H, I, bu, bv, bw, ae, af, ag int32
	var ah, ai, bx, by, bz, u, J, K, L, N, bA, bB, bC, aF, aG, aH int32
	var aI, aJ, bD, bE, aj, bF, bG, bH, l, n, o, p, q, r, s, bI int32
	var bJ, bK, bL, bM, bN, v, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX int64
	var bY float32
	w = 0
	aK = m.G1
	if aK == 2 {
		goto d
	}
	c = l0
	e = l1
	ak = w
	O = w
	g = w
	h = w
e:
	aV = m.G1
	if aV == 2 {
		goto f
	}
	i = w
g:
	a2 = m.G1
	if a2 != 0 {
		goto h
	}
	x = base.B2i32(c == 0)
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	P = x
	y = O
k:
	a4 = m.G1
	if P != 0 {
		goto l
	}
	al = 1
m:
	W = 0
	a5 = m.G1
	if base.B2i32(a5 == W)|base.B2i32(i == W) != 0 {
		goto n
	}
	am = W
o:
	if am != 0 {
		goto p
	}
q:
	a7 = m.G1
	if a7 != 0 {
		goto r
	}
	z = base.B2i32(c == e)
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	X = z
	j = y
	k = h
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	Z = X
	aa = g
w:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	ar = Z
	B = aa
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	d = ar
	ab = j
	D = B
	Q = k
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	ad = ab
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
G:
	bk = m.G1
	if bk == 0 {
		goto H
	}
	av = ad
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	ax = e
	ay = av
	az = Q
K:
	aA = ax
	aB = d
	aC = ay
	aD = D
	aE = az
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	E = aA
	F = aB
	G = aC
	H = aD
	I = aE
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	ae = E
	af = F
	ag = G
	ah = H
	ai = I
Q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	u = ae
	J = af
	K = ag
	L = ah
	N = ai
c:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	aF = u
	aG = J
	aH = K
	aI = L
	aJ = N
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	aj = c
Z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	c = aP
	e = aQ
	ak = aR
	O = aS
	g = aU
	h = aT
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = s
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	m.StepsLeft = b
	return 0
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	i = a1
	goto g
h:
	x = ak
	goto i
j:
	if x != 0 {
		E = e
		F = x
		G = O
		H = g
		I = h
		goto b
	}
	if c&3 != 0 {
		E = e
		F = x
		G = O
		H = g
		I = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = U & 2048
	if V != 0 {
		E = e
		F = U
		G = V
		H = g
		I = h
		goto b
	}
	P = base.B2i32(U&16415 != 16389)
	y = V
	goto k
l:
	al = a4
	goto m
n:
	am = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = c
		n = e
		o = P
		p = y
		q = g
		r = h
		s = 0
		goto a
	}
	goto q
r:
	z = P
	goto s
t:
	if z != 0 {
		aA = e
		aB = z
		aC = y
		aD = g
		aE = h
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		ae = e
		af = z
		ag = y
		ah = g
		ai = h
		goto Q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = an & -2
	X = ao
	j = an
	k = ao
	goto u
v:
	A = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.B2i32(A == 17163796)
	if A == 17163796 {
		ar = A
		B = ap
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if Y != 0 {
		A = Y
		goto ad
	}
	Z = Y
	aa = ap
	goto w
x:
	m.StepsLeft = b - 1
	Fn2371(m, k, 17163796)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bc = m.G1
	if bc == aq {
		l = c
		n = e
		o = Z
		p = j
		q = aa
		r = k
		s = aq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	as = c + 20
	if j&1 == 0 {
		goto ae
	}
	C = as
af:
	if e == 0 {
		u = e
		J = C
		K = j
		L = B
		N = k
		goto c
	}
	if e&3 != 0 {
		u = e
		J = C
		K = j
		L = B
		N = k
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg&31 != 12 {
		u = e
		J = C
		K = j
		L = B
		N = k
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = at & -2
	d = C
	ab = au
	D = au
	Q = at
	goto C
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(as)))
	C = bf
	goto af
D:
	R = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 17163796 {
		av = R
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if ac != 0 {
		R = ac
		goto ag
	}
	ad = ac
	goto E
F:
	m.StepsLeft = b - 1
	Fn2371(m, D, 17163796)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = c
		n = e
		o = d
		p = ad
		q = D
		r = Q
		s = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aw = e + 20
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bm & 128
	if Q&1 == 0 {
		goto ah
	}
	f = aw
ai:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T&128 == 0 {
		goto aj
	}
	if S == 0 {
		aF = f
		aG = d
		aH = S
		aI = D
		aJ = T
		goto X
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bs
	bU = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bX
	ax = f
	ay = S
	az = T
	goto K
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = bn
	goto ai
aj:
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = T | 128
		bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
		bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bp
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
		bY = *(*float32)(unsafe.Add(a, uint32(f)+12))
		*(*float32)(unsafe.Add(a, uint32(d)+12)) = bY
		bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq
		br = *(*int32)(unsafe.Add(a, uint32(f)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = br
		m.StepsLeft = b
		return c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bT
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b
	return c
N:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		l = c
		n = E
		o = F
		p = G
		q = H
		r = I
		s = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16855314)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		l = c
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn2372(m, u, 16855314)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		l = c
		n = u
		o = J
		p = K
		q = L
		r = N
		s = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = bE
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16861446, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		l = aj
		n = aF
		o = aG
		p = aH
		q = aI
		r = aJ
		s = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn521(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, ei, ej, ek, el, em, bB, en, eo, ep, bC, J, cP, eq, er, es int32
	var et, eu, ev, ew, d, ex, ey, cQ, ez, w, c, eA, eB, cR, bD, cS int32
	var eC, eD, eE, ap, aq, eF, cT, cU, eG, eH, eI, eJ, eK, bE, eL, eM int32
	var eN, ar, as, cV, eO, eP, eQ, eR, eS, eT, eU, cW, eV, eW, cX, K int32
	var eX, cY, eY, eZ, bF, e0, e1, e2, e3, cZ, e4, e5, c0, bG, e6, e7 int32
	var e8, e9, fa, fb, bH, fc, fd, fe, c1, ff, at, fg, au, fh, fi, c2 int32
	var bI, c3, fj, fk, fl, av, L, fm, bJ, fn, fo, fp, fq, fr, N, fs int32
	var ft, fu, fv, fw, i, O, l, c4, x, fx, fy, fz, fA, fB, fC, fD int32
	var P, fE, Q, fF, fG, bK, bL, fH, c5, fI, fJ, y, fK, c6, fL, n int32
	var R, fM, fN, fO, c7, fP, fQ, c8, fR, bM, fS, fT, aw, fU, fV, fW int32
	var c9, da, fX, S, ax, ay, fY, fZ, f0, az, aA, aB, aC, f1, f2, f3 int32
	var f4, f5, f6, T, f7, f8, f9, aD, db, ga, bN, gb, aE, bO, gc, bP int32
	var gd, ge, gf, gg, gh, bQ, gi, gj, gk, aF, dc, dd, gl, gm, gn, gp int32
	var gq, gr, gs, aG, gt, gu, bR, o, aH, gv, de, gw, gx, z, gy, gz int32
	var aI, gA, gB, aJ, aK, gC, df, gD, gE, U, A, gF, gG, aL, gH, gI int32
	var gJ, bS, bT, gK, bU, bV, bW, bX, gL, gM, gN, gO, gP, gQ, bY, gR int32
	var gS, gT, dg, gU, dh, di, bZ, gV, gW, aM, gX, gY, gZ, dj, dk, g0 int32
	var g1, dl, b0, dm, g2, g3, g4, aN, aO, g5, dn, g6, g7, g8, g9, ha int32
	var b1, hb, hc, hd, aP, aQ, do, he, hf, hg, hh, hi, hj, hk, dp, hl int32
	var hm, dq, V, hn, dr, ho, hp, b2, hq, hr, hs, ht, ds, hu, hv, dt int32
	var b3, hw, hx, hy, hz, hA, hB, b4, hC, hD, hE, du, hF, aR, hG, aS int32
	var hH, hI, dv, b5, dw, hJ, hK, hL, aT, W, hM, b6, hN, hO, hP, hQ int32
	var hR, X, hS, hT, hU, hV, hW, j, Y, p, dx, B, hX, hY, hZ, h0 int32
	var h1, h2, h3, Z, h4, aa, h5, h6, b7, b8, h7, dy, h8, h9, C, ia int32
	var dz, ib, q, ab, ic, id, ie, dA, ig, ih, dB, ii, b9, ij, ik, aU int32
	var il, im, in, dC, dD, io, ac, aV, aW, ip, iq, ir, aX, aY, aZ, a0 int32
	var is, it, iu, iv, iw, ix, ad, iy, iz, iA, a1, iB, ca, iC, a2, cb int32
	var iD, cc, iE, iF, iG, iH, iI, cd, iJ, iK, iL, a3, dE, dF, iM, iN int32
	var iO, iP, iQ, iR, iS, a4, iT, iU, ce, r, a5, iV, dG, iW, iX, D int32
	var iY, iZ, a6, i0, i1, a7, a8, i2, dH, i3, i4, ae, E, i5, i6, a9 int32
	var i7, i8, i9, cf, cg, ja, ch, ci, cj, ck, jb, jc, jd, je, jf, jg int32
	var cl, jh, ji, jj, dI, jk, dJ, dK, cm, jl, jm, ba, bb, jn, jo, jp int32
	var bc, cn, co, jq, dL, dM, dN, dO, cp, jr, dP, dQ, v, js, jt, dR int32
	var cq, dS, ju, jv, jw, bd, be, jx, dT, jy, jz, jA, jB, jC, cr, jD int32
	var jE, jF, bf, bg, dU, jG, jH, jI, jJ, jK, jL, jM, dV, jN, jO, dW int32
	var af, jP, dX, jQ, jR, cs, jS, jT, jU, jV, dY, jW, jX, dZ, ct, jY int32
	var jZ, j0, j1, j2, j3, cu, j4, j5, j6, d0, j7, bh, j8, bi, j9, ka int32
	var d1, cv, d2, kb, kc, kd, bj, ag, ke, cw, kf, kg, kh, ki, kj, ah int32
	var kk, kl, km, kn, ko, k, ai, s, d3, F, kp, kq, kr, ks, kt, ku int32
	var kv, aj, kw, ak, kx, ky, cx, cy, kz, d4, kA, kB, G, kC, d5, kD int32
	var t, al, kE, kF, kG, d6, kH, kI, d7, kJ, cz, kK, kL, bk, kM, kN int32
	var kO, d8, d9, kP, am, bl, bm, kQ, kR, kS, bn, bo, bp, bq, kT, kU int32
	var kV, kW, kX, kY, an, kZ, k0, k1, br, k2, cA, k3, bs, cB, k4, cC int32
	var k5, k6, k7, k8, k9, cD, la, lb, lc, bt, ea, eb, ld, le, lf, lg int32
	var lh, li, lj, bu, lk, ll, cE, u, bv, lm, ec, ln, lo, H, lp, lq int32
	var bw, lr, ls, bx, by, lt, ed, lu, lv, ao, I, lw, lx, bz, ly, lz int32
	var lA, cF, cG, lB, cH, cI, cJ, cK, lC, lD, lE, lF, lG, lH, cL, lI int32
	var lJ, lK, ee, lL, ef, eg, eh, lM, lN, cM, cN, lO, lP, lQ, e, f int32
	var g, h, lR, lS, lT, lU, lV, lW, cO, lX, lY, lZ int32
	_, _, _ = fN, id, kF
	bA = 0
	ei = m.G1
	if ei == 2 {
		goto z
	}
	bC = l0
	J = bA
	cP = bA
A:
	eq = m.G1
	if eq == 2 {
		goto B
	}
	d = bA
C:
	ex = m.G1
	if ex == 0 {
		goto D
	}
	w = bC
	c = cP
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	ap = w
	aq = J
G:
	eF = m.G1
	cT = 0
	if base.B2i32(eF == cT)|base.B2i32(d == cT) != 0 {
		goto H
	}
	at = ap
I:
	fg = m.G1
	if fg != 0 {
		goto J
	}
	au = base.B2i32(at != 2)
K:
	fh = m.G1
	if fh == 0 {
		goto L
	}
	av = at
	L = au
M:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 1) != 0 {
		goto N
	}
	bN = av
O:
	gb = m.G1
	if gb == 0 {
		di = bN
		bZ = L
		goto P
	}
	aE = bN
	bO = L
Q:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	dh = aE
S:
	di = dh
	bZ = bO
P:
	gV = m.G1
	if gV == 0 {
		goto T
	}
	aM = di
U:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
W:
	gZ = m.G1
	if gZ == 0 {
		goto X
	}
	dj = aM
	dk = bZ
Y:
	g0 = m.G1
	if g0 == 0 {
		goto Z
	}
	aN = dj
	aO = dk
aa:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	aR = aN
ac:
	hG = m.G1
	if hG != 0 {
		goto ad
	}
	aS = base.B2i32(aR != 2)
ae:
	hH = m.G1
	if hH == 0 {
		goto af
	}
	aT = aR
	W = aS
ag:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 5) != 0 {
		goto ah
	}
	ca = aT
ai:
	iC = m.G1
	if iC == 0 {
		dK = ca
		cm = W
		goto aj
	}
	a2 = ca
	cb = W
ak:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	dJ = a2
am:
	dK = dJ
	cm = cb
aj:
	jl = m.G1
	if jl == 0 {
		goto an
	}
	ba = dK
	bb = c
ao:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
aq:
	jp = m.G1
	if jp == 0 {
		goto ar
	}
	bc = ba
	cn = cm
	co = bb
as:
	jq = m.G1
	if jq == 0 {
		goto at
	}
	dM = bc
au:
	dN = dM
	dO = cn
	cp = co
av:
	jr = m.G1
	if jr == 0 {
		goto aw
	}
	dP = dN
	dQ = dO
	v = cp
ax:
	js = m.G1
	if js == 0 {
		goto ay
	}
	bd = dP
	be = dQ
az:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	bh = bd
aB:
	j8 = m.G1
	if j8 != 0 {
		goto aC
	}
	bi = base.B2i32(bh != 2)
aD:
	j9 = m.G1
	if j9 == 0 {
		goto aE
	}
	bj = bh
	ag = bi
aF:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	cA = bj
aH:
	k3 = m.G1
	if k3 == 0 {
		eg = cA
		eh = ag
		goto aI
	}
	bs = cA
	cB = ag
aJ:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
	ef = bs
aL:
	eg = ef
	eh = cB
aI:
	lM = m.G1
	if lM == 0 {
		goto aM
	}
	cM = eg
	cN = v
aN:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(d == 11) != 0 {
		goto aO
	}
aP:
	lQ = m.G1
	if lQ == 0 {
		goto aQ
	}
	m.StepsLeft = b
	return
z:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bB)))
	eo = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = en
	J = ep
	cP = eo
	goto A
a:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = h
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = e
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = g
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 12
	m.StepsLeft = b
	return
B:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	d = ew
	goto C
D:
	ey = m.G0
	cQ = ey - 48
	m.G0 = cQ
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+12)))
	w = ez
	c = cQ
	goto E
F:
	switch w {
	case 0:
	case 1, 2:
		dN = w
		dO = J
		cp = c
		goto av
	case 3:
		dj = w
		dk = J
		goto Y
	default:
		bc = w
		cn = J
		co = c
		goto as
	}
	eB = m.G0
	cR = 16
	bD = eB - cR
	m.G0 = bD
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cS
	eC = *(*int32)(unsafe.Add(a, uint32(cS+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+8)))
	m.G0 = bD + cR
	eE = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = eD
	aq = eE
	goto G
H:
	cU = 0
	eG = m.G1
	if eG == 2 {
		goto aR
	}
	ar = ap
	as = aq
	cV = cU
aS:
	eO = m.G1
	if eO == 2 {
		goto aT
	}
	cW = cU
aU:
	eV = m.G1
	if eV == 0 {
		goto aV
	}
	K = cV
aW:
	eX = m.G1
	cY = 0
	if base.B2i32(eX == cY)|base.B2i32(cW == cY) != 0 {
		goto aX
	}
	bF = ar
aY:
	e0 = m.G1
	if e0 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ff = m.G1
	if ff == 1 {
		e = ap
		f = aq
		g = c
		h = 0
		goto a
	}
	at = c1
	goto I
aR:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bE)))
	eM = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	ar = eL
	as = eM
	cV = eN
	goto aS
a0:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ar
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = K
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	c1 = 0
	goto n
aT:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cW = eU
	goto aU
aV:
	eW = m.G0
	cX = eW - 16
	m.G0 = cX
	K = cX
	goto aW
aX:
	m.StepsLeft = b - 1
	eY = Fn2373(m, ar, 18012304)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto a0
	}
	bF = eY
	goto aY
aZ:
	if as == 3249 {
		goto a1
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e3+48)))
	if cZ == 0 {
		bG = 2
		goto o
	}
	m.StepsLeft = b - 1
	e4 = Fn6327(m, cZ, as, K+12)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if e4 != 0 {
		goto a2
	}
	c0 = 2
a3:
	bG = c0
o:
	m.G0 = K + 16
	c1 = bG
	goto n
a1:
	e1 = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+52)))
	bG = e2
	goto o
a2:
	c0 = e5
	goto a3
J:
	au = aq
	goto K
L:
	if au != 0 {
		aE = at
		bO = au
		goto Q
	}
	fi = m.G0
	c2 = 16
	bI = fi - c2
	m.G0 = bI
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = c3
	fj = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+8)))
	m.G0 = bI + c2
	fl = *(*int32)(unsafe.Add(a, _consts[4]))
	av = fk
	L = fl
	goto M
N:
	bJ = 0
	fn = m.G1
	if fn == 2 {
		goto a4
	}
	i = av
	O = L
	l = 1
	c4 = bJ
	x = bJ
a5:
	fx = m.G1
	if fx == 2 {
		goto a6
	}
	P = bJ
a7:
	fE = m.G1
	if fE != 0 {
		goto a8
	}
	Q = base.B2i32(i == 0)
a9:
	fF = m.G1
	if fF == 0 {
		goto ba
	}
	bL = Q
bb:
	fH = m.G1
	c5 = 0
	if base.B2i32(fH == c5)|base.B2i32(P == c5) != 0 {
		goto bc
	}
	y = bL
bd:
	fK = m.G1
	if fK == 0 {
		goto be
	}
	n = i
	R = x
bf:
	fM = m.G1
	if fM|R == 0 {
		goto bg
	}
	fO = m.G1
	if n != 0 {
		goto bh
	}
	c7 = 1
bi:
	if c7 != 0 {
		goto bj
	}
	aw = n
bk:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(P == 2) != 0 {
		goto bl
	}
	c9 = aw
bm:
	da = c9
bn:
	fX = m.G1
	if fX == 0 {
		goto bo
	}
	S = da
	ax = y
	ay = R
h:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(P == 3) != 0 {
		goto bp
	}
bq:
	f0 = m.G1
	if f0 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	db = 1
	ga = m.G1
	if ga == db {
		e = av
		f = L
		g = c
		h = db
		goto a
	}
	bN = aD
	goto O
a4:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 20
	fr = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	ft = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i = fs
	O = fw
	l = ft
	c4 = fu
	x = fv
	goto a5
c:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = aC
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aB
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 20
	aD = 0
	goto b
a6:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	P = fD
	goto a7
a8:
	Q = c4
	goto a9
ba:
	if Q != 0 {
		S = i
		ax = Q
		ay = x
		goto h
	}
	if i&3 != 0 {
		S = i
		ax = Q
		ay = x
		goto h
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bK = fG & 8
	if bK != 0 {
		S = i
		ax = bK
		ay = x
		goto h
	}
	bL = bK
	goto bb
bc:
	m.StepsLeft = b - 1
	fI = Fn2373(m, i, 18012304)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		az = i
		aA = bL
		aB = x
		aC = 0
		goto c
	}
	y = fI
	goto bd
be:
	c6 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	if O != 3249 {
		fL = *(*int32)(unsafe.Add(a, uint32(c6+48)))
		n = fL
		R = base.B2i32(l != 2)
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c6+52))) = l
	aD = l
	goto b
bg:
	if n == 0 {
		da = n
		goto bn
	}
	m.StepsLeft = b - 1
	fN = Fn6330(m, n, O)
	a = m.M
	b = m.StepsLeft
	aD = l
	goto b
bh:
	c7 = fO
	goto bi
bj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(P == 1) != 0 {
		goto bs
	}
	bM = n
bt:
	fS = m.G1
	if fS == 0 {
		goto bu
	}
bv:
	aw = bM
	goto bk
bs:
	m.StepsLeft = b - 1
	fQ = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	fR = m.G1
	if fR == c8 {
		az = n
		aA = y
		aB = R
		aC = c8
		goto c
	}
	bM = fQ
	goto bt
bu:
	fT = *(*int32)(unsafe.Add(a, uint32(y+24)))
	*(*int32)(unsafe.Add(a, uint32(fT+48))) = bM
	goto bv
bl:
	m.StepsLeft = b - 1
	fV = Fn6328(m, aw, O, l)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		az = aw
		aA = y
		aB = R
		aC = 2
		goto c
	}
	c9 = fV
	goto bm
bo:
	aD = l
	goto b
bp:
	m.StepsLeft = b - 1
	Fn2454(m, S)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		az = S
		aA = ax
		aB = ay
		aC = 3
		goto c
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bP = 0
	gd = m.G1
	if gd == 2 {
		goto bw
	}
	aF = aE
	dc = bP
	dd = bP
bx:
	gl = m.G1
	if gl == 2 {
		goto by
	}
	aG = bP
bz:
	gt = m.G1
	if gt == 0 {
		goto bA
	}
	o = dc
	aH = dd
bB:
	gv = m.G1
	de = 0
	if base.B2i32(gv == de)|base.B2i32(aG == de) != 0 {
		goto bC
	}
	z = aF
bD:
	gy = m.G1
	if gy == 0 {
		goto bE
	}
	aI = aH
bF:
	gA = m.G1
	if gA == 0 {
		goto bG
	}
	aJ = z
	aK = o
bH:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(aG == 1) != 0 {
		goto bI
	}
bJ:
	gE = m.G1
	if gE == 0 {
		goto bK
	}
	U = aJ
	A = aK
bL:
	gF = m.G1
	if gF == 0 {
		goto bM
	}
	aL = U
bN:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aG == 2) != 0 {
		goto bO
	}
bP:
	gJ = m.G1
	if gJ == 0 {
		goto bQ
	}
	bS = aL
	bT = A
p:
	gK = m.G1
	if gK == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gU = m.G1
	if gU == 1 {
		e = aE
		f = bO
		g = c
		h = 2
		goto a
	}
	dh = dg
	goto S
bw:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 12
	gh = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gj = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aF = gi
	dc = gk
	dd = gj
	goto bx
i:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = bX
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bU
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bW
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	dg = 0
	goto q
by:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	aG = gs
	goto bz
bA:
	gu = m.G0
	bR = gu - 32
	m.G0 = bR
	o = bR
	aH = bR + 28
	goto bB
bC:
	m.StepsLeft = b - 1
	gw = Fn4279(m, aF, aH)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bU = aF
		bV = o
		bW = aH
		bX = 0
		goto i
	}
	z = gw
	goto bD
bE:
	gz = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aI = base.B2i32(gz == 0)
	goto bF
bG:
	if aI != 0 {
		U = z
		A = o
		goto bL
	}
	if 4294934527 < uint32(z) {
		bS = z
		bT = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	gB = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = gB
	aK = o + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16943302, aK)
	a = m.M
	b = m.StepsLeft
	df = 1
	gD = m.G1
	if gD == df {
		bU = aJ
		bV = aK
		bW = aI
		bX = df
		goto i
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	if uint32(U) < 65536 {
		bS = U
		bT = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	gG = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = gG
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16943355, A)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		bU = aL
		bV = A
		bW = aI
		bX = 2
		goto i
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = bT + 32
	dg = bS & 65535
	goto q
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16933674
	gW = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = gW
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, aM, 16810140, c)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = aM
		f = bZ
		g = c
		h = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	g1 = m.G0
	dl = 16
	b0 = g1 - dl
	m.G0 = b0
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = dm
	g2 = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2+8)))
	m.G0 = b0 + dl
	g4 = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = g3
	aO = g4
	goto aa
ab:
	dn = 0
	g6 = m.G1
	if g6 == 2 {
		goto bS
	}
	aP = aN
	aQ = aO
	do = dn
bT:
	he = m.G1
	if he == 2 {
		goto bU
	}
	dp = dn
bV:
	hl = m.G1
	if hl == 0 {
		goto bW
	}
	V = do
bX:
	hn = m.G1
	dr = 0
	if base.B2i32(hn == dr)|base.B2i32(dp == dr) != 0 {
		goto bY
	}
	b2 = aP
bZ:
	hq = m.G1
	if hq == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hF = m.G1
	if hF == 1 {
		e = aN
		f = aO
		g = c
		h = 4
		goto a
	}
	aR = du
	goto ac
bS:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(b1)))
	hc = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aP = hb
	aQ = hc
	do = hd
	goto bT
b1:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aP
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = V
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	du = 0
	goto r
bU:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dp = hk
	goto bV
bW:
	hm = m.G0
	dq = hm - 16
	m.G0 = dq
	V = dq
	goto bX
bY:
	m.StepsLeft = b - 1
	ho = Fn2373(m, aP, 18012304)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto b1
	}
	b2 = ho
	goto bZ
b0:
	if aQ == 3249 {
		goto b2
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b2+24)))
	ds = *(*int32)(unsafe.Add(a, uint32(ht+48)))
	if ds == 0 {
		b3 = 2
		goto s
	}
	m.StepsLeft = b - 1
	hu = Fn6327(m, ds, aQ, V+12)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if hu != 0 {
		goto b3
	}
	dt = 2
b4:
	b3 = dt
s:
	m.G0 = V + 16
	du = b3
	goto r
b2:
	hr = *(*int32)(unsafe.Add(a, uint32(b2+24)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr+52)))
	b3 = hs
	goto s
b3:
	dt = hv
	goto b4
ad:
	aS = aO
	goto ae
af:
	if aS != 0 {
		a2 = aR
		cb = aS
		goto ak
	}
	hI = m.G0
	dv = 16
	b5 = hI - dv
	m.G0 = b5
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = dw
	hJ = *(*int32)(unsafe.Add(a, uint32(dw+28)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+8)))
	m.G0 = b5 + dv
	hL = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = hK
	W = hL
	goto ag
ah:
	b6 = 0
	hN = m.G1
	if hN == 2 {
		goto b5
	}
	j = aT
	Y = W
	p = 1
	dx = b6
	B = b6
b6:
	hX = m.G1
	if hX == 2 {
		goto b7
	}
	Z = b6
b8:
	h4 = m.G1
	if h4 != 0 {
		goto b9
	}
	aa = base.B2i32(j == 0)
ca:
	h5 = m.G1
	if h5 == 0 {
		goto cb
	}
	b8 = aa
cc:
	h7 = m.G1
	dy = 0
	if base.B2i32(h7 == dy)|base.B2i32(Z == dy) != 0 {
		goto cd
	}
	C = b8
ce:
	ia = m.G1
	if ia == 0 {
		goto cf
	}
	q = j
	ab = B
cg:
	ic = m.G1
	if ic|ab == 0 {
		goto ch
	}
	ie = m.G1
	if q != 0 {
		goto ci
	}
	dA = 1
cj:
	if dA != 0 {
		goto ck
	}
	aU = q
cl:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(Z == 2) != 0 {
		goto cm
	}
	dC = aU
cn:
	dD = dC
co:
	io = m.G1
	if io == 0 {
		goto cp
	}
	ac = dD
	aV = C
	aW = ab
j:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(Z == 3) != 0 {
		goto cq
	}
cr:
	ir = m.G1
	if ir == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iB = m.G1
	if iB == 1 {
		e = aT
		f = W
		g = c
		h = 5
		goto a
	}
	ca = a1
	goto ai
b5:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 20
	hR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	hT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = hS
	Y = hW
	p = hT
	dx = hU
	B = hV
	goto b6
e:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = a0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aZ
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	a1 = 0
	goto d
b7:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	Z = h3
	goto b8
b9:
	aa = dx
	goto ca
cb:
	if aa != 0 {
		ac = j
		aV = aa
		aW = B
		goto j
	}
	if j&3 != 0 {
		ac = j
		aV = aa
		aW = B
		goto j
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	b7 = h6 & 8
	if b7 != 0 {
		ac = j
		aV = b7
		aW = B
		goto j
	}
	b8 = b7
	goto cc
cd:
	m.StepsLeft = b - 1
	h8 = Fn2373(m, j, 18012304)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		aX = j
		aY = b8
		aZ = B
		a0 = 0
		goto e
	}
	C = h8
	goto ce
cf:
	dz = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if Y != 3249 {
		ib = *(*int32)(unsafe.Add(a, uint32(dz+48)))
		q = ib
		ab = base.B2i32(p != 2)
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dz+52))) = p
	a1 = p
	goto d
ch:
	if q == 0 {
		dD = q
		goto co
	}
	m.StepsLeft = b - 1
	id = Fn6330(m, q, Y)
	a = m.M
	b = m.StepsLeft
	a1 = p
	goto d
ci:
	dA = ie
	goto cj
ck:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(Z == 1) != 0 {
		goto ct
	}
	b9 = q
cu:
	ij = m.G1
	if ij == 0 {
		goto cv
	}
cw:
	aU = b9
	goto cl
ct:
	m.StepsLeft = b - 1
	ih = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	dB = 1
	ii = m.G1
	if ii == dB {
		aX = q
		aY = C
		aZ = ab
		a0 = dB
		goto e
	}
	b9 = ih
	goto cu
cv:
	ik = *(*int32)(unsafe.Add(a, uint32(C+24)))
	*(*int32)(unsafe.Add(a, uint32(ik+48))) = b9
	goto cw
cm:
	m.StepsLeft = b - 1
	im = Fn6328(m, aU, Y, p)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		aX = aU
		aY = C
		aZ = ab
		a0 = 2
		goto e
	}
	dC = im
	goto cn
cp:
	a1 = p
	goto d
cq:
	m.StepsLeft = b - 1
	Fn2454(m, ac)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		aX = ac
		aY = aV
		aZ = aW
		a0 = 3
		goto e
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cc = 0
	iE = m.G1
	if iE == 2 {
		goto cx
	}
	a3 = a2
	dE = cc
	dF = cc
cy:
	iM = m.G1
	if iM == 2 {
		goto cz
	}
	a4 = cc
cA:
	iT = m.G1
	if iT == 0 {
		goto cB
	}
	r = dE
	a5 = dF
cC:
	iV = m.G1
	dG = 0
	if base.B2i32(iV == dG)|base.B2i32(a4 == dG) != 0 {
		goto cD
	}
	D = a3
cE:
	iY = m.G1
	if iY == 0 {
		goto cF
	}
	a6 = a5
cG:
	i0 = m.G1
	if i0 == 0 {
		goto cH
	}
	a7 = D
	a8 = r
cI:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(a4 == 1) != 0 {
		goto cJ
	}
cK:
	i4 = m.G1
	if i4 == 0 {
		goto cL
	}
	ae = a7
	E = a8
cM:
	i5 = m.G1
	if i5 == 0 {
		goto cN
	}
	a9 = ae
cO:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(a4 == 2) != 0 {
		goto cP
	}
cQ:
	i9 = m.G1
	if i9 == 0 {
		goto cR
	}
	cf = a9
	cg = E
t:
	ja = m.G1
	if ja == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jk = m.G1
	if jk == 1 {
		e = a2
		f = cb
		g = c
		h = 6
		goto a
	}
	dJ = dI
	goto am
cx:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	iK = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	a3 = iJ
	dE = iL
	dF = iK
	goto cy
k:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = ck
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ch
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = cj
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 12
	dI = 0
	goto u
cz:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	a4 = iS
	goto cA
cB:
	iU = m.G0
	ce = iU - 32
	m.G0 = ce
	r = ce
	a5 = ce + 28
	goto cC
cD:
	m.StepsLeft = b - 1
	iW = Fn4279(m, a3, a5)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		ch = a3
		ci = r
		cj = a5
		ck = 0
		goto k
	}
	D = iW
	goto cE
cF:
	iZ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	a6 = base.B2i32(iZ == 0)
	goto cG
cH:
	if a6 != 0 {
		ae = D
		E = r
		goto cM
	}
	if 4294934527 < uint32(D) {
		cf = D
		cg = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = D
	i1 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = i1
	a8 = r + 16
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn2345(m, a7, 16943302, a8)
	a = m.M
	b = m.StepsLeft
	dH = 1
	i3 = m.G1
	if i3 == dH {
		ch = a7
		ci = a8
		cj = a6
		ck = dH
		goto k
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	if uint32(ae) < 65536 {
		cf = ae
		cg = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	i6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = i6
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn2345(m, a9, 16943355, E)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		ch = a9
		ci = E
		cj = a6
		ck = 2
		goto k
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	m.G0 = cg + 32
	dI = cf & 65535
	goto u
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16943268
	jm = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = jm
	bb = c + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2345(m, ba, 16810140, bb)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = ba
		f = cm
		g = bb
		h = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dL = base.B2i32(bc == 65533)
	if bc == 65533 {
		dP = dL
		dQ = cn
		v = co
		goto ax
	}
	dM = dL
	goto au
aw:
	m.G0 = cp + 48
	m.StepsLeft = b
	return
ay:
	jt = m.G0
	dR = 16
	cq = jt - dR
	m.G0 = cq
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = dS
	ju = *(*int32)(unsafe.Add(a, uint32(dS+28)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+8)))
	m.G0 = cq + dR
	jw = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = jv
	be = jw
	goto az
aA:
	dT = 0
	jy = m.G1
	if jy == 2 {
		goto cT
	}
	bf = bd
	bg = be
	dU = dT
cU:
	jG = m.G1
	if jG == 2 {
		goto cV
	}
	dV = dT
cW:
	jN = m.G1
	if jN == 0 {
		goto cX
	}
	af = dU
cY:
	jP = m.G1
	dX = 0
	if base.B2i32(jP == dX)|base.B2i32(dV == dX) != 0 {
		goto cZ
	}
	cs = bf
c0:
	jS = m.G1
	if jS == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j7 = m.G1
	if j7 == 1 {
		e = bd
		f = be
		g = v
		h = 8
		goto a
	}
	bh = d0
	goto aB
cT:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 12
	jC = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(cr)))
	jE = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bf = jD
	bg = jE
	dU = jF
	goto cU
c2:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bf
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = af
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 12
	d0 = 0
	goto v
cV:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	dV = jM
	goto cW
cX:
	jO = m.G0
	dW = jO - 16
	m.G0 = dW
	af = dW
	goto cY
cZ:
	m.StepsLeft = b - 1
	jQ = Fn2373(m, bf, 18012304)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto c2
	}
	cs = jQ
	goto c0
c1:
	if bg == 3249 {
		goto c3
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cs+24)))
	dY = *(*int32)(unsafe.Add(a, uint32(jV+48)))
	if dY == 0 {
		ct = 2
		goto w
	}
	m.StepsLeft = b - 1
	jW = Fn6327(m, dY, bg, af+12)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if jW != 0 {
		goto c4
	}
	dZ = 2
c5:
	ct = dZ
w:
	m.G0 = af + 16
	d0 = ct
	goto v
c3:
	jT = *(*int32)(unsafe.Add(a, uint32(cs+24)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT+52)))
	ct = jU
	goto w
c4:
	dZ = jX
	goto c5
aC:
	bi = be
	goto aD
aE:
	if bi != 0 {
		bs = bh
		cB = bi
		goto aJ
	}
	ka = m.G0
	d1 = 16
	cv = ka - d1
	m.G0 = cv
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = d2
	kb = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+8)))
	m.G0 = cv + d1
	kd = *(*int32)(unsafe.Add(a, _consts[4]))
	bj = kc
	ag = kd
	goto aF
aG:
	cw = 0
	kf = m.G1
	if kf == 2 {
		goto c6
	}
	k = bj
	ai = ag
	s = 1
	d3 = cw
	F = cw
c7:
	kp = m.G1
	if kp == 2 {
		goto c8
	}
	aj = cw
c9:
	kw = m.G1
	if kw != 0 {
		goto da
	}
	ak = base.B2i32(k == 0)
db:
	kx = m.G1
	if kx == 0 {
		goto dc
	}
	cy = ak
dd:
	kz = m.G1
	d4 = 0
	if base.B2i32(kz == d4)|base.B2i32(aj == d4) != 0 {
		goto de
	}
	G = cy
df:
	kC = m.G1
	if kC == 0 {
		goto dg
	}
	t = k
	al = F
dh:
	kE = m.G1
	if kE|al == 0 {
		goto di
	}
	kG = m.G1
	if t != 0 {
		goto dj
	}
	d6 = 1
dk:
	if d6 != 0 {
		goto dl
	}
	bk = t
dm:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(aj == 2) != 0 {
		goto dn
	}
	d8 = bk
do:
	d9 = d8
dp:
	kP = m.G1
	if kP == 0 {
		goto dq
	}
	am = d9
	bl = G
	bm = al
l:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(aj == 3) != 0 {
		goto dr
	}
ds:
	kS = m.G1
	if kS == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k2 = m.G1
	if k2 == 1 {
		e = bj
		f = ag
		g = v
		h = 9
		goto a
	}
	cA = br
	goto aH
c6:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 20
	kj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(ah)))
	kl = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	km = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	k = kk
	ai = ko
	s = kl
	d3 = km
	F = kn
	goto c7
g:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = bq
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bp
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 20
	br = 0
	goto f
c8:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	aj = kv
	goto c9
da:
	ak = d3
	goto db
dc:
	if ak != 0 {
		am = k
		bl = ak
		bm = F
		goto l
	}
	if k&3 != 0 {
		am = k
		bl = ak
		bm = F
		goto l
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cx = ky & 8
	if cx != 0 {
		am = k
		bl = cx
		bm = F
		goto l
	}
	cy = cx
	goto dd
de:
	m.StepsLeft = b - 1
	kA = Fn2373(m, k, 18012304)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		bn = k
		bo = cy
		bp = F
		bq = 0
		goto g
	}
	G = kA
	goto df
dg:
	d5 = *(*int32)(unsafe.Add(a, uint32(G+24)))
	if ai != 3249 {
		kD = *(*int32)(unsafe.Add(a, uint32(d5+48)))
		t = kD
		al = base.B2i32(s != 2)
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d5+52))) = s
	br = s
	goto f
di:
	if t == 0 {
		d9 = t
		goto dp
	}
	m.StepsLeft = b - 1
	kF = Fn6330(m, t, ai)
	a = m.M
	b = m.StepsLeft
	br = s
	goto f
dj:
	d6 = kG
	goto dk
dl:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(aj == 1) != 0 {
		goto du
	}
	cz = t
dv:
	kK = m.G1
	if kK == 0 {
		goto dw
	}
dx:
	bk = cz
	goto dm
du:
	m.StepsLeft = b - 1
	kI = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	kJ = m.G1
	if kJ == d7 {
		bn = t
		bo = G
		bp = al
		bq = d7
		goto g
	}
	cz = kI
	goto dv
dw:
	kL = *(*int32)(unsafe.Add(a, uint32(G+24)))
	*(*int32)(unsafe.Add(a, uint32(kL+48))) = cz
	goto dx
dn:
	m.StepsLeft = b - 1
	kN = Fn6328(m, bk, ai, s)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		bn = bk
		bo = G
		bp = al
		bq = 2
		goto g
	}
	d8 = kN
	goto do
dq:
	br = s
	goto f
dr:
	m.StepsLeft = b - 1
	Fn2454(m, am)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		bn = am
		bo = bl
		bp = bm
		bq = 3
		goto g
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cC = 0
	k5 = m.G1
	if k5 == 2 {
		goto dy
	}
	bt = bs
	ea = cC
	eb = cC
dz:
	ld = m.G1
	if ld == 2 {
		goto dA
	}
	bu = cC
dB:
	lk = m.G1
	if lk == 0 {
		goto dC
	}
	u = ea
	bv = eb
dD:
	lm = m.G1
	ec = 0
	if base.B2i32(lm == ec)|base.B2i32(bu == ec) != 0 {
		goto dE
	}
	H = bt
dF:
	lp = m.G1
	if lp == 0 {
		goto dG
	}
	bw = bv
dH:
	lr = m.G1
	if lr == 0 {
		goto dI
	}
	bx = H
	by = u
dJ:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(bu == 1) != 0 {
		goto dK
	}
dL:
	lv = m.G1
	if lv == 0 {
		goto dM
	}
	ao = bx
	I = by
dN:
	lw = m.G1
	if lw == 0 {
		goto dO
	}
	bz = ao
dP:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(bu == 2) != 0 {
		goto dQ
	}
dR:
	lA = m.G1
	if lA == 0 {
		goto dS
	}
	cF = bz
	cG = I
x:
	lB = m.G1
	if lB == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lL = m.G1
	if lL == 1 {
		e = bs
		f = cB
		g = v
		h = 10
		goto a
	}
	ef = ee
	goto aL
dy:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 12
	k9 = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(cD)))
	lb = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	bt = la
	ea = lc
	eb = lb
	goto dz
m:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = cK
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 4
	lH = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cH
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = cJ
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 12
	ee = 0
	goto y
dA:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	bu = lj
	goto dB
dC:
	ll = m.G0
	cE = ll - 32
	m.G0 = cE
	u = cE
	bv = cE + 28
	goto dD
dE:
	m.StepsLeft = b - 1
	ln = Fn4279(m, bt, bv)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		cH = bt
		cI = u
		cJ = bv
		cK = 0
		goto m
	}
	H = ln
	goto dF
dG:
	lq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bw = base.B2i32(lq == 0)
	goto dH
dI:
	if bw != 0 {
		ao = H
		I = u
		goto dN
	}
	if 4294934527 < uint32(H) {
		cF = H
		cG = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = H
	ls = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = ls
	by = u + 16
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn2345(m, bx, 16943302, by)
	a = m.M
	b = m.StepsLeft
	ed = 1
	lu = m.G1
	if lu == ed {
		cH = bx
		cI = by
		cJ = bw
		cK = ed
		goto m
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	if uint32(ao) < 65536 {
		cF = ao
		cG = I
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	lx = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = lx
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn2345(m, bz, 16943355, I)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		cH = bz
		cI = I
		cJ = bw
		cK = 2
		goto m
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	m.G0 = cG + 32
	ee = cF & 65535
	goto y
aM:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 16943199
	lN = *(*int32)(unsafe.Add(a, _consts[6]))
	cM = lN
	cN = v + 32
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, cM, 16810140, cN)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		e = cM
		f = eh
		g = cN
		h = 11
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn883(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, ba, bb, bc, bd, be, f, bf, bg, bh, bi, bj, bk, bl, bm, b int32
	var n, aC, aD, aE, aF, o, g, bn, bo, bp, bq, br, bs, bt, v, bu int32
	var bv, aG, Z, p, bw, aH, aa, B, ab, bx, aI, w, by, bz, C, ac int32
	var t, ad, aJ, bA, D, ae, bB, af, bC, bD, aK, E, aL, e, bE, aM int32
	var bF, aN, aO, F, bG, G, bH, bI, ag, bJ, bK, bL, ah, ai, aj, ak int32
	var bM, H, h, al, x, u, am, bN, aP, aQ, bO, bP, bQ, bR, bS, I int32
	var bT, bU, bV, bW, J, an, ao, aR, bX, bY, bZ, b0, b1, b2, b3, aS int32
	var b4, b5, ap, b6, aT, b7, b8, aU, b9, ca, cb, cc, cd, ce, cf, K int32
	var cg, ch, ci, aV, cj, aq, ck, cl, cm, L, y, z, cn, ar, co, cp int32
	var aW, cq, cr, cs, aX, aY, q, r, s, c, i, j, ct, aZ, a0, cu int32
	var cv, cw, a1, cx, cy, a2, as, at, au, cz, A, N, O, av, cA, a3 int32
	var cB, cC, cD, cE, cF, P, cG, cH, cI, cJ, Q, aw, ax, a4, cK, cL int32
	var cM, cN, cO, cP, cQ, a5, cR, cS, ay, cT, a6, cU, cV, a7, cW, cX int32
	var cY, cZ, c0, c1, c2, R, c3, c4, c5, a8, c6, az, c7, c8, c9, aA int32
	var aB, da, a9, db, dc, dd, de, df, dg, S, T, U, V, W, X, Y int32
	var dh, di, dj, dk, dl, dm, k, dn, do, dp int32
	_ = db
	l = 0
	ba = m.G1
	if ba == 2 {
		goto h
	}
	b = l0
	n = l1
	aC = l
	aD = l
	aE = l
	aF = l
	o = l
	g = l
i:
	bn = m.G1
	if bn == 2 {
		goto j
	}
	v = l
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	Z = aC
	p = aF
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	aa = Z
	B = aD
	ab = aE
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	H = n
	h = aa
	al = B
	x = ab
	u = o
	am = g
q:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(v == aP) != 0 {
		goto r
	}
	aq = H
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	L = aq
	y = al
	z = am
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	aW = L
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aY = aW
y:
	q = aY
	r = h
	s = y
	c = x
	i = u
	j = z
a:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	A = q
	N = r
	O = s
	av = c
A:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(v == 2) != 0 {
		goto B
	}
	az = av
C:
	c7 = m.G1
	if c7 == 0 {
		goto D
	}
	aA = N
	aB = az
E:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(v == 3) != 0 {
		goto F
	}
G:
	dd = m.G1
	if dd == 0 {
		goto H
	}
b:
	dg = m.G1
	if dg == 0 {
		goto I
	}
J:
	m.StepsLeft = d
	return
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 32
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bf
	n = bm
	aC = bg
	aD = bh
	aE = bi
	aF = bj
	o = bk
	g = bl
	goto i
c:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Y
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = X
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 32
	m.StepsLeft = d
	return
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	v = bt
	goto k
l:
	bv = m.G0
	aG = bv - 32
	m.G0 = aG
	Z = base.B2i32(n == 0)
	p = aG
	goto m
n:
	if Z != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = aH
	B = base.B2i32(aH&32512 == 20224)
	ab = 0
	goto o
p:
	if B != 0 {
		goto K
	}
	C = n
	ac = aa
	t = ab
L:
	ad = int32(uint32(ac)>>8)&127 - 76
	switch ad {
	case 0:
		goto M
	case 1:
		goto N
	default:
		D = C
		ae = ac
	}
O:
	bB = base.B2i32(ae&32512 != 11008)
	if ae&32512 != 11008 {
		q = D
		r = bB
		s = ad
		c = t
		i = o
		j = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bC = base.B2i32(af == 0)
	if af == 0 {
		goto P
	}
	bD = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aK = bD
Q:
	E = bC
	aL = aK + 24
R:
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	bE = base.B2i32(e == 0)
	if e == 0 {
		q = e
		r = bE
		s = E
		c = t
		i = o
		j = g
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = base.B2i32(aM&32512 != 11520)
	if aM&32512 != 11520 {
		q = e
		r = bF
		s = E
		c = t
		i = o
		j = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aN != 0 {
		q = e
		r = aN
		s = E
		c = t
		i = o
		j = g
		goto a
	}
	aO = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F != bG {
		goto S
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = base.B2i32(G != F)
	if G != F {
		ah = aO
		ai = bH
		aj = 0
		ak = G
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag + bL
	ah = bK
	ai = ag
	aj = bI
	ak = G
d:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	H = bM
	h = ah
	al = ai
	x = t
	u = aj
	am = ak
	goto q
K:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+28))
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	by = base.B2i32(w == 0)
	if w == 0 {
		q = w
		r = by
		s = B
		c = aI
		i = o
		j = g
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	C = w
	ac = bz
	t = aI
	goto L
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = aJ
	ae = bA
	goto O
N:
	E = ad
	aL = C + 28
	goto R
P:
	aK = D
	goto Q
S:
	ah = aO
	ai = F
	aj = 0
	ak = g
	goto d
r:
	aQ = 0
	bO = m.G1
	if bO == 2 {
		goto T
	}
	J = 16789045
	an = 37
	ao = H
	aR = aQ
U:
	bX = m.G1
	if bX == 2 {
		goto V
	}
	aS = aQ
W:
	b4 = m.G1
	if b4 == 0 {
		goto X
	}
	ap = aR
Y:
	b6 = m.G1
	aT = 0
	if base.B2i32(b6 == aT)|base.B2i32(aS == aT) != 0 {
		goto Z
	}
	aU = J
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		S = H
		T = h
		U = al
		V = x
		W = u
		X = am
		Y = 0
		goto c
	}
	aq = aV
	goto s
T:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bT
	an = bU
	ao = bV
	aR = bW
	goto U
ac:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ap
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aV = 0
	goto e
V:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aS = b3
	goto W
X:
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = b5
	goto Y
Z:
	m.StepsLeft = d - 1
	b7 = Fn5881(m, ap, J, an, ao)
	a = m.M
	d = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ac
	}
	aU = b7
	goto aa
ab:
	aV = aU
	goto e
t:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aq
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	L = cm
	y = cl
	z = p + 16
	goto u
v:
	ar = 1
	m.StepsLeft = d - 1
	co = Fn6978(m, y, L, ar, z)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == ar {
		S = L
		T = h
		U = y
		V = x
		W = u
		X = z
		Y = ar
		goto c
	}
	aW = co
	goto w
x:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	cs = cr | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(cs)
	aX = base.B2i32(h == 0)
	if h == 0 {
		q = aX
		r = h
		s = y
		c = x
		i = u
		j = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	aY = aX
	goto y
z:
	if c == 0 {
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a0 != cu {
		goto ad
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cv != a0 {
		as = aZ
		at = 0
		au = c
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1 + cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2 + a1
	as = cy
	at = cw
	au = a2
f:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A = as
	N = cz
	O = at
	av = au
	goto A
ad:
	as = aZ
	at = 0
	au = c
	goto f
B:
	a3 = 0
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	Q = 16789009
	aw = 35
	ax = N
	a4 = a3
af:
	cK = m.G1
	if cK == 2 {
		goto ag
	}
	a5 = a3
ah:
	cR = m.G1
	if cR == 0 {
		goto ai
	}
	ay = a4
aj:
	cT = m.G1
	a6 = 0
	if base.B2i32(cT == a6)|base.B2i32(a5 == a6) != 0 {
		goto ak
	}
	a7 = Q
al:
	cW = m.G1
	if cW == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c6 = m.G1
	if c6 == 1 {
		S = A
		T = N
		U = O
		V = av
		W = i
		X = j
		Y = 2
		goto c
	}
	az = a8
	goto C
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cG
	aw = cH
	ax = cI
	a4 = cJ
	goto af
an:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ay
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a8 = 0
	goto g
ag:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a5 = cQ
	goto ah
ai:
	cS = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = cS
	goto aj
ak:
	m.StepsLeft = d - 1
	cU = Fn5881(m, ay, Q, aw, ax)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto an
	}
	a7 = cU
	goto al
am:
	a8 = a7
	goto g
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = c8
	aB = c9
	goto E
F:
	a9 = 1
	m.StepsLeft = d - 1
	db = Fn6978(m, aA, aB, a9, p)
	a = m.M
	d = m.StepsLeft
	dc = m.G1
	if dc == a9 {
		S = A
		T = aA
		U = O
		V = aB
		W = i
		X = j
		Y = 3
		goto c
	}
	goto G
H:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	df = de | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(df)
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	goto b
I:
	m.G0 = p + 32
	goto J
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, br, bs, bt, bu, bv, x, bw, bx, by, bz, bA, s, t, c, aK int32
	var aL, bB, bC, bD, bE, bF, bG, bH, i, bI, I, J, bJ, bK, al, am int32
	var aM, aN, y, K, g, an, bL, bM, aO, bN, bO, aP, f, bP, L, N int32
	var bQ, aQ, z, bR, bS, aR, aS, ao, ap, bT, bU, aT, bV, aU, e, d int32
	var bW, bX, O, P, aV, aW, bY, bZ, b0, Q, b1, b2, b3, b4, b5, R int32
	var b6, b7, b8, b9, q, u, A, aX, ca, cb, cc, cd, ce, cf, cg, aq int32
	var ch, v, ci, cj, aY, aZ, a0, S, T, ck, ar, a1, cl, a2, cm, cn int32
	var co, a3, cp, a4, U, V, cq, cr, as, cs, a5, ct, cu, a6, a7, a8 int32
	var a9, cv, cw, cx, cy, cz, cA, W, cB, cC, cD, ba, cE, h, cF, cG int32
	var cH, cI, cJ, X, cK, cL, cM, cN, cO, cP, cQ, bb, cR, cS, Y, at int32
	var cT, cU, cV, cW, cX, cY, cZ, au, c0, bc, c1, c2, av, c3, bd, c4 int32
	var c5, be, bf, c6, c7, c8, c9, da, db, bg, dc, dd, de, df, dg, dh int32
	var di, bh, r, B, dj, aw, C, Z, aa, ab, ac, dk, bi, dl, dm, D int32
	var E, w, F, G, dn, do, dp, bj, ax, ay, az, aA, dq, dr, ad, ds int32
	var dt, du, aB, ae, af, ag, ah, dv, dw, ai, dx, dy, dz, aC, aD, aE int32
	var aF, aG, dA, bk, dB, dC, dD, dE, dF, bl, dG, dH, aj, aH, dI, dJ int32
	var dK, dL, dM, dN, dO, aI, dP, bm, dQ, dR, aJ, dS, bn, dT, dU, bo int32
	var bp, dV, dW, dX, dY, dZ, d0, bq, d1, d2, d3, d4, d5, j, k, l int32
	var n, o, p, d6, d7, d8, d9, ea, eb, H, ec, ed, ee int32
	ak = 0
	br = m.G1
	if br == 2 {
		goto m
	}
	s = l0
	t = l1
	c = l2
	aK = ak
	aL = ak
n:
	bB = m.G1
	if bB == 2 {
		goto o
	}
	i = ak
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	I = aK
	J = aL
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	y = s
	K = t
	g = I
	an = J
t:
	bL = m.G1
	if bL|K == 0 {
		f = y >> 1
		goto u
	}
	bM = m.G1
	aO = 0
	if base.B2i32(bM == aO)|base.B2i32(i == aO) != 0 {
		goto v
	}
	aP = an
w:
	f = aP
u:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	L = y
	N = K
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	ao = L
	ap = N
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	aU = ao
C:
	e = aU
	d = ap
b:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto D
	}
	if c == 0 {
		D = e
		E = d
		w = c
		F = g
		G = f
		goto c
	}
	if c&3 != 0 {
		D = e
		E = d
		w = c
		F = g
		G = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		D = e
		E = d
		w = c
		F = O
		G = f
		goto c
	}
	P = O
	aV = base.B2i32(O&16415 != 16389)
E:
	if aV != 0 {
		goto F
	}
	aW = 1
G:
	if aW != 0 {
		goto H
	}
I:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	h = P
K:
	cF = m.G1
	if cF == 0 {
		goto L
	}
M:
	cJ = m.G1
	if cJ == 0 {
		goto N
	}
O:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	dg = m.G1
	if dg == 0 {
		goto R
	}
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bh = e
U:
	r = bh
	B = c
d:
	dj = m.G1
	if dj == 0 {
		goto V
	}
	C = r
	Z = d
	aa = B
	ab = h
	ac = f
f:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	dm = m.G1
	if dm == 0 {
		goto Y
	}
	D = C
	E = Z
	w = aa
	F = ab
	G = ac
c:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bj = D
	ax = E
	ay = w
	az = F
	aA = G
ac:
	dq = m.G1
	if dq == 0 {
		goto ad
	}
	ad = bj
ae:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 7) != 0 {
		goto af
	}
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aB = ad
	ae = ax
	af = ay
	ag = az
	ah = aA
g:
	dv = m.G1
	if dv == 0 {
		goto ai
	}
	ai = aB
aj:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(i == 8) != 0 {
		goto ak
	}
al:
	dz = m.G1
	if dz == 0 {
		goto am
	}
	aC = ai
	aD = ae
	aE = af
	aF = ag
	aG = ah
h:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 9) != 0 {
		goto an
	}
ao:
	d5 = m.G1
	if d5 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	by = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s = bw
	t = bA
	c = bx
	aK = by
	aL = bz
	goto n
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = p
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
o:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto p
q:
	I = base.B2i32(s <= 0)
	J = 1
	goto r
s:
	if I != 0 {
		C = s
		Z = t
		aa = c
		ab = I
		ac = J
		goto f
	}
	if s != 1 {
		goto aq
	}
	al = 2
	am = J
ar:
	aM = base.B2i32(am == 0)
	if am == 0 {
		C = s
		Z = t
		aa = c
		ab = al
		ac = aM
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	y = aN
	K = base.B2i32(aN&1 == 0)
	g = al
	an = aM
	goto t
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	al = bK
	am = base.B2i32(s == 2)
	goto ar
v:
	m.StepsLeft = b - 1
	bN = Fn4254(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = y
		k = K
		l = c
		n = g
		o = an
		p = 0
		goto a
	}
	aP = bN
	goto w
x:
	L = 0
	N = base.B2i32(g == 2)
	goto y
z:
	if N != 0 {
		e = L
		d = N
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	z = base.B2i32(g == aQ)
	if g == aQ {
		e = L
		d = z
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[10]))
	if bR == g {
		goto as
	}
	bS = *(*int32)(unsafe.Add(a, _consts[11]))
	if bS == g {
		goto at
	}
	aR = 0
	aS = base.B2i32(g&1 == aR)
	if aS == aR {
		goto au
	}
	ao = aS
	ap = z
	goto A
as:
	e = 1
	d = z
	goto b
at:
	e = 2
	d = z
	goto b
au:
	e = g >> 1
	d = z
	goto b
B:
	m.StepsLeft = b - 1
	bU = Fn4254(m, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bV = m.G1
	if bV == aT {
		j = ao
		k = ap
		l = c
		n = g
		o = f
		p = aT
		goto a
	}
	aU = bU
	goto C
D:
	P = g
	aV = d
	goto E
F:
	aW = bW
	goto G
H:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 2) != 0 {
		goto av
	}
aw:
	goto I
av:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = e
		k = d
		l = c
		n = P
		o = f
		p = 2
		goto a
	}
	goto aw
J:
	Q = 0
	b1 = m.G1
	if b1 == 2 {
		goto ax
	}
	q = c
	u = 17279996
	A = Q
	aX = Q
ay:
	ca = m.G1
	if ca == 2 {
		goto az
	}
	aq = Q
aA:
	ch = m.G1
	if ch != 0 {
		goto aB
	}
	v = base.B2i32(q == 0)
aC:
	ci = m.G1
	if ci == 0 {
		goto aD
	}
	a0 = Q
	S = A
	T = v
aE:
	ck = m.G1
	if ck == 0 {
		goto aF
	}
aG:
	cl = m.G1
	a2 = 0
	if base.B2i32(cl == a2)|base.B2i32(aq == a2) != 0 {
		goto aH
	}
aI:
	cn = m.G1
	if cn == 0 {
		goto aJ
	}
aK:
	co = m.G1
	if co == 0 {
		goto aL
	}
	U = S
	V = T
e:
	cq = m.G1
	if cq == 0 {
		goto aM
	}
	as = u
aN:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(aq == 1) != 0 {
		goto aO
	}
aP:
	cu = m.G1
	if cu == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cE = m.G1
	if cE == 1 {
		j = e
		k = d
		l = c
		n = P
		o = f
		p = 3
		goto a
	}
	h = ba
	goto K
ax:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = b6
	u = b7
	A = b9
	aX = b8
	goto ay
j:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a9
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a7
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	ba = 0
	goto i
az:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aq = cg
	goto aA
aB:
	v = aX
	goto aC
aD:
	if v != 0 {
		U = A
		V = v
		goto e
	}
	if q&3 != 0 {
		U = A
		V = v
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cj&31 != 12 {
		U = A
		V = v
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aZ = aY & -2
	a0 = aZ
	S = aY
	T = aZ
	goto aE
aF:
	ar = a0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == ar {
		goto aK
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	if a1 != 0 {
		ar = a1
		goto aR
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2371(m, T, u)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		a6 = u
		a7 = S
		a8 = T
		a9 = 0
		goto j
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	a3 = q + 20
	if S&1 != 0 {
		goto aS
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cp
aT:
	ba = a4
	goto i
aS:
	a4 = a3
	goto aT
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	as = cr
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2372(m, q, as)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	ct = m.G1
	if ct == a5 {
		a6 = as
		a7 = U
		a8 = V
		a9 = a5
		goto j
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if h == 0 {
		bj = e
		ax = d
		ay = c
		az = h
		aA = f
		goto ac
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cG&3 == 0 {
		aB = e
		ae = d
		af = c
		ag = h
		ah = f
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+16)))
	if cI&3 == 0 {
		aB = e
		ae = d
		af = c
		ag = h
		ah = f
		goto g
	}
	goto M
N:
	switch e {
	case 0:
		r = e
		B = c
		goto d
	case 1:
		goto S
	case 2:
		goto aU
	default:
	}
	goto O
aU:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X == 2 {
		r = 0
		B = X
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = cK
	B = X
	goto d
P:
	cM = m.G1
	if cM == 2 {
		goto aV
	}
	Y = 28
	at = 16870788
aW:
	cT = m.G1
	if cT == 2 {
		goto aX
	}
	au = 0
aY:
	c0 = m.G1
	bc = 0
	if base.B2i32(c0 == bc)|base.B2i32(au == bc) != 0 {
		goto aZ
	}
	av = Y
a0:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(au == 1) != 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
a4:
	df = m.G1
	if df == 1 {
		j = e
		k = d
		l = c
		n = h
		o = f
		p = 4
		goto a
	}
	goto Q
aV:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	cS = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Y = cR
	at = cS
	goto aW
k:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bf
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto a4
aX:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	au = cZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	c1 = Fn2444(m, Y, at)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		be = Y
		bf = 0
		goto k
	}
	av = c1
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2474(m, av)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c4 = m.G1
	if c4 == bd {
		be = av
		bf = bd
		goto k
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	di = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = di
	goto U
V:
	if r^2147483647 < f {
		aC = r
		aD = d
		aE = B
		aF = h
		aG = f
		goto h
	}
	aw = r + f
	if aw < 0 {
		aC = r
		aD = d
		aE = aw
		aF = h
		aG = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	m.StepsLeft = b
	return 1
W:
	bi = 1
	m.StepsLeft = b - 1
	Fn6954(m, C, bi, 2)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bi {
		j = C
		k = Z
		l = aa
		n = ab
		o = ac
		p = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn2455(m, w)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = D
		k = E
		l = w
		n = F
		o = G
		p = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dr = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = dr
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ad
		k = ax
		l = ay
		n = az
		o = aA
		p = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dw = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = dw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16834666, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = ai
		k = ae
		l = af
		n = ag
		o = ah
		p = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bk = 0
	dB = m.G1
	if dB == 2 {
		goto a5
	}
	aj = 28
	aH = bk
a6:
	dI = m.G1
	if dI == 2 {
		goto a7
	}
	aI = bk
a8:
	dP = m.G1
	bm = 0
	if base.B2i32(dP == bm)|base.B2i32(aI == bm) != 0 {
		goto a9
	}
	aJ = aj
ba:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(aI == 1) != 0 {
		goto bb
	}
bc:
	dU = m.G1
	if dU == 0 {
		goto bd
	}
be:
	d4 = m.G1
	if d4 == 1 {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = 9
		goto a
	}
	goto ao
a5:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	dH = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aj = dG
	aH = dH
	goto a6
l:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bp
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aH
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	goto be
a7:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aI = dO
	goto a8
a9:
	m.StepsLeft = b - 1
	dQ = Fn2444(m, aj, aH)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bo = aj
		bp = 0
		goto l
	}
	aJ = dQ
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2474(m, aJ)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dT = m.G1
	if dT == bn {
		bo = aJ
		bp = bn
		goto l
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1123(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dg, dh, di, dj, dk, v, dl, dm, dn, do, dp, dq, o, aB, aC int32
	var bz, aD, p, dr, ds, dt, du, dv, dw, dx, e, dy, dz, bA, c, dA int32
	var bB, W, dB, dC, dD, dE, dF, X, dG, dH, dI, dJ, r, w, G, bC int32
	var dK, dL, dM, dN, dO, dP, dQ, aE, dR, x, dS, dT, bD, bE, bF, Y int32
	var Z, dU, aF, bG, dV, bH, dW, dX, dY, bI, dZ, bJ, aa, ab, d0, d1 int32
	var aG, d2, bK, d3, d4, bL, bM, bN, bO, d5, d6, d7, d8, d9, ea, ac int32
	var eb, ec, ed, bP, ee, g, ef, bQ, ad, ae, eg, bR, H, af, eh, bS int32
	var aH, ei, bT, aI, aJ, ej, ag, ek, el, em, en, eo, I, ep, eq, er int32
	var es, et, aK, ah, bU, aL, bV, eu, ev, ew, ex, ey, ez, eA, aM, eB int32
	var bW, aN, aO, aP, eC, bX, eD, eE, y, eF, bY, eG, eH, bZ, aQ, eI int32
	var b0, eJ, eK, b1, b2, b3, eL, eM, eN, eO, eP, eQ, J, eR, eS, eT int32
	var b4, b5, eU, aR, eV, s, eW, b6, eX, z, A, eY, b7, K, ai, eZ int32
	var b8, aS, e0, b9, ca, aj, e1, ak, e2, e3, e4, e5, e6, L, e7, e8 int32
	var e9, fa, fb, aT, al, cb, aU, cc, fc, fd, fe, ff, fg, fh, fi, aV int32
	var fj, cd, aW, aX, aY, fk, ce, fl, fm, B, fn, cf, fo, fp, cg, aZ int32
	var fq, ch, fr, fs, ci, cj, ck, ft, fu, fv, fw, fx, fy, N, fz, fA int32
	var fB, cl, fC, a0, fD, q, fE, cm, fF, fG, fH, am, fI, cn, O, an int32
	var fJ, co, a1, fK, cp, cq, cr, fL, cs, ao, a2, a3, fM, ap, fN, fO int32
	var fP, fQ, fR, P, fS, fT, fU, fV, fW, a4, aq, ct, a5, cu, fX, fY int32
	var fZ, f0, f1, f2, f3, a6, f4, cv, a7, a8, a9, f5, cw, f6, f7, C int32
	var f8, cx, f9, ga, cy, ba, gb, cz, gc, gd, cA, cB, cC, ge, gf, gg int32
	var gh, gi, gj, Q, gk, gl, gm, cD, gn, bb, gp, f, bc, bd, d, gq int32
	var R, gr, ar, gs, cE, gt, gu, gv, gw, gx, be, gy, gz, gA, as, bf int32
	var cF, gB, gC, gD, gE, gF, gG, gH, cG, gI, gJ, bg, gK, cH, cI, gL int32
	var gM, cJ, gN, gO, gP, gQ, gR, gS, gT, bh, gU, gV, gW, cK, gX, bi int32
	var gY, bj, bk, gZ, at, g0, g1, g2, g3, g4, bl, g5, g6, g7, au, bm int32
	var cL, g8, g9, ha, hb, hc, hd, he, cM, hf, hg, bn, hh, cN, cO, hi int32
	var hj, cP, hk, hl, hm, hn, ho, hp, hq, bo, hr, hs, ht, cQ, hu, cR int32
	var hv, hw, cS, t, S, hx, cT, cU, hy, hz, cV, hA, D, hB, hC, hD int32
	var bp, hE, hF, hG, av, hH, hI, hJ, bq, hK, cW, T, aw, hL, cX, br int32
	var hM, cY, cZ, c0, hN, c1, ax, c2, c3, hO, ay, hP, hQ, hR, hS, hT int32
	var U, hU, hV, hW, hX, hY, bs, az, c4, bt, c5, hZ, h0, h1, h2, h3 int32
	var h4, h5, bu, h6, c6, bv, bw, bx, h7, c7, h8, h9, E, ia, c8, ib int32
	var ic, c9, by, id, da, ie, ig, db, dc, dd, ih, ii, ij, ik, il, im int32
	var V, in, io, ip, de, iq, df, aA, ir, h, i, j, k, l, n, is int32
	var it, iu, iv, iw, ix, F, iy, iz, iA int32
	u = 0
	dg = m.G1
	if dg == 2 {
		goto x
	}
	o = l0
	aB = u
	aC = u
	bz = u
	aD = u
	p = u
y:
	dr = m.G1
	if dr == 2 {
		goto z
	}
	e = u
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	c = bz
C:
	dA = m.G1
	bB = 0
	if base.B2i32(dA == bB)|base.B2i32(e == bB) != 0 {
		goto D
	}
	g = aD
E:
	ef = m.G1
	if ef == 0 {
		goto F
	}
	ad = aB
	ae = aC
G:
	eg = m.G1
	if eg == 0 {
		goto H
	}
	aJ = o
I:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	aR = aJ
K:
	eV = m.G1
	if eV == 0 {
		aA = aR
		goto f
	}
	s = aR
L:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	z = ad
	A = ae
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	aj = s
P:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	a0 = aj
R:
	fD = m.G1
	if fD == 0 {
		aA = a0
		goto f
	}
	q = a0
S:
	fE = m.G1
	if z != 0 {
		goto T
	}
	cm = 1
U:
	if cm != 0 {
		goto V
	}
	f = q
	bc = z
	bd = A
	d = g
W:
	gq = m.G1
	if gq != 0 {
		goto X
	}
	R = base.B2i32(bc < 6)
Y:
	gr = m.G1
	if gr == 0 {
		goto Z
	}
	ar = bd
aa:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bi = R
ac:
	gY = m.G1
	if gY == 0 {
		t = bi
		S = ar
		goto ad
	}
	bj = bi
	bk = ar
ae:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	cR = bj
ag:
	hv = m.G1
	if hv == 0 {
		goto ah
	}
	cS = bk
ai:
	t = cR
	S = cS
ad:
	hx = m.G1
	if hx == 0 {
		goto aj
	}
	D = p
ak:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	bp = S
am:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	av = bp
ao:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
	bq = t
aq:
	hK = m.G1
	if hK == 0 {
		goto ar
	}
	ax = f
	c2 = d
	c3 = D
as:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	df = ax
au:
	aA = df
f:
	ir = m.G1
	if ir == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	do = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	o = dl
	aB = dq
	aC = do
	bz = dm
	aD = dn
	p = dp
	goto y
a:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = n
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = l
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 24
	m.StepsLeft = b
	return 0
z:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	e = dx
	goto A
B:
	dz = m.G0
	bA = dz - 80
	m.G0 = bA
	c = bA
	goto C
D:
	W = 0
	dB = m.G1
	if dB == 2 {
		goto aw
	}
	r = o
	w = 17280060
	G = W
	bC = W
ax:
	dK = m.G1
	if dK == 2 {
		goto ay
	}
	aE = W
az:
	dR = m.G1
	if dR != 0 {
		goto aA
	}
	x = base.B2i32(r == 0)
aB:
	dS = m.G1
	if dS == 0 {
		goto aC
	}
	bF = W
	Y = G
	Z = x
aD:
	dU = m.G1
	if dU == 0 {
		goto aE
	}
aF:
	dV = m.G1
	bH = 0
	if base.B2i32(dV == bH)|base.B2i32(aE == bH) != 0 {
		goto aG
	}
aH:
	dX = m.G1
	if dX == 0 {
		goto aI
	}
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	aa = Y
	ab = Z
g:
	d0 = m.G1
	if d0 == 0 {
		goto aL
	}
	aG = w
aM:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aE == 1) != 0 {
		goto aN
	}
aO:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		h = o
		i = aB
		j = aC
		k = aD
		l = p
		n = 0
		goto a
	}
	g = bP
	goto E
aw:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	dH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = dG
	w = dH
	G = dJ
	bC = dI
	goto ax
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bO
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bM
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	bP = 0
	goto h
ay:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aE = dQ
	goto az
aA:
	x = bC
	goto aB
aC:
	if x != 0 {
		aa = G
		ab = x
		goto g
	}
	if r&3 != 0 {
		aa = G
		ab = x
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if dT&31 != 12 {
		aa = G
		ab = x
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bE = bD & -2
	bF = bE
	Y = bD
	Z = bE
	goto aD
aE:
	aF = bF
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == aF {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if bG != 0 {
		aF = bG
		goto aQ
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2371(m, Z, w)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bL = w
		bM = Y
		bN = Z
		bO = 0
		goto i
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bI = r + 20
	if Y&1 != 0 {
		goto aR
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dZ
aS:
	bP = bJ
	goto h
aR:
	bJ = bI
	goto aS
aL:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = d1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2372(m, r, aG)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d3 = m.G1
	if d3 == bK {
		bL = aG
		bM = aa
		bN = ab
		bO = bK
		goto i
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = base.B2i32(bQ != 2)
	ae = bQ
	goto G
H:
	if ad != 0 {
		s = o
		goto L
	}
	if o == 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	H = o + 4
b:
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af == 0 {
		goto aT
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if eh&8220 != 0 {
		goto aU
	}
	bT = af
aV:
	aI = bT
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = aI
	goto I
j:
	switch o {
	case 0:
		H = 18652948
		goto b
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if o&1 != 0 {
		goto aZ
	}
	bR = 18654428
a0:
	H = bR
	goto b
aY:
	H = 18652944
	goto b
aX:
	H = 18652940
	goto b
aZ:
	bR = 18652876
	goto a0
aT:
	aI = 0
	goto aW
aU:
	bS = af
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bS+20)))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ei&8220 != 0 {
		bS = aH
		goto a1
	}
	bT = aH
	goto aV
J:
	ag = 0
	ek = m.G1
	if ek == 2 {
		goto a2
	}
	aK = 16914397
	ah = c
	bU = ag
	aL = ag
	bV = ag
a3:
	eu = m.G1
	if eu == 2 {
		goto a4
	}
	aM = ag
a5:
	eB = m.G1
	if eB == 0 {
		goto a6
	}
	aO = bU
	aP = bV
a7:
	eC = m.G1
	bX = 0
	if base.B2i32(eC == bX)|base.B2i32(aM == bX) != 0 {
		goto a8
	}
	y = aO
a9:
	eF = m.G1
	if eF == 0 {
		goto ba
	}
	aQ = aL
bb:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aM == 1) != 0 {
		goto bc
	}
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b5 = 1
	eU = m.G1
	if eU == b5 {
		h = aJ
		i = ad
		j = ae
		k = g
		l = p
		n = b5
		goto a
	}
	aR = b4
	goto K
a2:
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
	aK = ep
	ah = et
	bU = eq
	aL = er
	bV = es
	goto a3
l:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = b3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aP
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	b4 = 0
	goto k
a4:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aM = eA
	goto a5
a6:
	bW = m.G0
	aN = bW - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ah
	aO = bW
	aP = aN
	goto a7
a8:
	m.StepsLeft = b - 1
	eD = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		b1 = aO
		b2 = aL
		b3 = 0
		goto l
	}
	y = eD
	goto a9
ba:
	bY = y + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if eG&32 != 0 {
		goto bf
	}
	bZ = bY
bg:
	aQ = bZ
	goto bb
bf:
	eH = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = eH
	goto bg
bc:
	m.StepsLeft = b - 1
	Fn5799(m, y, aQ, aK, ah)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eJ = m.G1
	if eJ == b0 {
		b1 = y
		b2 = aQ
		b3 = b0
		goto l
	}
	goto bd
be:
	m.G0 = aP + 16
	b4 = y
	goto k
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = b6
	A = base.B2i32(b6 < eX)
	goto N
O:
	if A != 0 {
		q = s
		goto S
	}
	if s == 0 {
		goto m
	}
	if s&3 != 0 {
		goto m
	}
	K = s + 4
c:
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if ai == 0 {
		goto bh
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if eZ&8220 != 0 {
		goto bi
	}
	b9 = ai
bj:
	ca = b9
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ca
	aj = c - -64
	goto P
m:
	switch s {
	case 0:
		K = 18652948
		goto c
	default:
	case 2:
		goto bl
	case 6:
		goto bm
	}
	if s&1 != 0 {
		goto bn
	}
	b7 = 18654428
bo:
	K = b7
	goto c
bm:
	K = 18652944
	goto c
bl:
	K = 18652940
	goto c
bn:
	b7 = 18652876
	goto bo
bh:
	ca = 0
	goto bk
bi:
	b8 = ai
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b8+20)))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if e0&8220 != 0 {
		b8 = aS
		goto bp
	}
	b9 = aS
	goto bj
Q:
	ak = 0
	e2 = m.G1
	if e2 == 2 {
		goto bq
	}
	aT = 16913836
	al = aj
	cb = ak
	aU = ak
	cc = ak
br:
	fc = m.G1
	if fc == 2 {
		goto bs
	}
	aV = ak
bt:
	fj = m.G1
	if fj == 0 {
		goto bu
	}
	aX = cb
	aY = cc
bv:
	fk = m.G1
	ce = 0
	if base.B2i32(fk == ce)|base.B2i32(aV == ce) != 0 {
		goto bw
	}
	B = aX
bx:
	fn = m.G1
	if fn == 0 {
		goto by
	}
	aZ = aU
bz:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aV == 1) != 0 {
		goto bA
	}
bB:
	fs = m.G1
	if fs == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fC = m.G1
	if fC == 1 {
		h = aj
		i = z
		j = A
		k = g
		l = p
		n = 2
		goto a
	}
	a0 = cl
	goto R
bq:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	e8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aT = e7
	al = fb
	cb = e8
	aU = e9
	cc = fa
	goto br
o:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ck
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aY
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 20
	cl = 0
	goto n
bs:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aV = fi
	goto bt
bu:
	cd = m.G0
	aW = cd - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = al
	aX = cd
	aY = aW
	goto bv
bw:
	m.StepsLeft = b - 1
	fl = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		ci = aX
		cj = aU
		ck = 0
		goto o
	}
	B = fl
	goto bx
by:
	cf = B + 16
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fo&32 != 0 {
		goto bD
	}
	cg = cf
bE:
	aZ = cg
	goto bz
bD:
	fp = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = fp
	goto bE
bA:
	m.StepsLeft = b - 1
	Fn5799(m, B, aZ, aT, al)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fr = m.G1
	if fr == ch {
		ci = B
		cj = aZ
		ck = ch
		goto o
	}
	goto bB
bC:
	m.G0 = aY + 16
	cl = B
	goto n
T:
	cm = fE
	goto U
V:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 3) != 0 {
		goto bF
	}
	am = A
bG:
	fI = m.G1
	if fI == 0 {
		goto bH
	}
	ao = q
	a2 = z
	a3 = g
bI:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 4) != 0 {
		goto bJ
	}
	bb = ao
bK:
	gp = m.G1
	if gp == 0 {
		aA = bb
		goto f
	}
	f = bb
	bc = a2
	bd = am
	d = a3
	goto W
bF:
	m.StepsLeft = b - 1
	fG = Fn1129(m, g)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = q
		i = z
		j = A
		k = g
		l = p
		n = 3
		goto a
	}
	am = fG
	goto bG
bH:
	if q == 0 {
		goto p
	}
	if q&3 != 0 {
		goto p
	}
	O = q + 4
d:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if an == 0 {
		goto bL
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if fJ&8220 != 0 {
		goto bM
	}
	cp = an
bN:
	cq = cp
bO:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cq
	ao = c + 16
	a2 = cr
	a3 = cs
	goto bI
p:
	switch q {
	case 0:
		O = 18652948
		goto d
	default:
	case 2:
		goto bP
	case 6:
		goto bQ
	}
	if q&1 != 0 {
		goto bR
	}
	cn = 18654428
bS:
	O = cn
	goto d
bQ:
	O = 18652944
	goto d
bP:
	O = 18652940
	goto d
bR:
	cn = 18652876
	goto bS
bL:
	cq = 0
	goto bO
bM:
	co = an
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(co+20)))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if fK&8220 != 0 {
		co = a1
		goto bT
	}
	cp = a1
	goto bN
bJ:
	ap = 0
	fN = m.G1
	if fN == 2 {
		goto bU
	}
	a4 = 16914654
	aq = ao
	ct = ap
	a5 = ap
	cu = ap
bV:
	fX = m.G1
	if fX == 2 {
		goto bW
	}
	a6 = ap
bX:
	f4 = m.G1
	if f4 == 0 {
		goto bY
	}
	a8 = ct
	a9 = cu
bZ:
	f5 = m.G1
	cw = 0
	if base.B2i32(f5 == cw)|base.B2i32(a6 == cw) != 0 {
		goto b0
	}
	C = a8
b1:
	f8 = m.G1
	if f8 == 0 {
		goto b2
	}
	ba = a5
b3:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(a6 == 1) != 0 {
		goto b4
	}
b5:
	gd = m.G1
	if gd == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gn = m.G1
	if gn == 1 {
		h = ao
		i = a2
		j = am
		k = a3
		l = p
		n = 4
		goto a
	}
	bb = cD
	goto bK
bU:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 20
	fR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(P)))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a4 = fS
	aq = fW
	ct = fT
	a5 = fU
	cu = fV
	goto bV
r:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cC
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a9
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 20
	cD = 0
	goto q
bW:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	a6 = f3
	goto bX
bY:
	cv = m.G0
	a7 = cv - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aq
	a8 = cv
	a9 = a7
	goto bZ
b0:
	m.StepsLeft = b - 1
	f6 = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		cA = a8
		cB = a5
		cC = 0
		goto r
	}
	C = f6
	goto b1
b2:
	cx = C + 16
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if f9&32 != 0 {
		goto b7
	}
	cy = cx
b8:
	ba = cy
	goto b3
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = ga
	goto b8
b4:
	m.StepsLeft = b - 1
	Fn5799(m, C, ba, a4, aq)
	a = m.M
	b = m.StepsLeft
	cz = 1
	gc = m.G1
	if gc == cz {
		cA = C
		cB = ba
		cC = cz
		goto r
	}
	goto b5
b6:
	m.G0 = a9 + 16
	cD = C
	goto q
X:
	R = bc
	goto Y
Z:
	if R != 0 {
		bj = R
		bk = bd
		goto ae
	}
	ar = 5
	goto aa
ab:
	cE = 0
	gt = m.G1
	if gt == 2 {
		goto b9
	}
	as = 16927971
	bf = 3
	cF = cE
ca:
	gB = m.G1
	if gB == 2 {
		goto cb
	}
	cG = cE
cc:
	gI = m.G1
	if gI == 0 {
		goto cd
	}
	bg = cF
ce:
	gK = m.G1
	cH = 0
	if base.B2i32(gK == cH)|base.B2i32(cG == cH) != 0 {
		goto cf
	}
	cJ = as
cg:
	gN = m.G1
	if gN == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gX = m.G1
	if gX == 1 {
		h = f
		i = R
		j = ar
		k = d
		l = p
		n = 5
		goto a
	}
	bi = cK
	goto ac
b9:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(be)))
	gz = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(be)+8))
	as = gy
	bf = gz
	cF = gA
	goto ca
ci:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = cI
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = as
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 12
	cK = 0
	goto s
cb:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	cG = gH
	goto cc
cd:
	gJ = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = gJ
	goto ce
cf:
	cI = 0
	m.StepsLeft = b - 1
	gL = Fn5906(m, bg, as, bf, cI)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto ci
	}
	cJ = gL
	goto cg
ch:
	cK = cJ
	goto s
af:
	at = 0
	g0 = m.G1
	if g0 == 2 {
		goto cj
	}
	au = at
	bm = at
	cL = at
ck:
	g8 = m.G1
	if g8 == 2 {
		goto cl
	}
	cM = at
cm:
	hf = m.G1
	if hf == 0 {
		goto cn
	}
	bn = cL
co:
	hh = m.G1
	cN = 0
	if base.B2i32(hh == cN)|base.B2i32(cM == cN) != 0 {
		goto cp
	}
	cP = au
cq:
	hk = m.G1
	if hk == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hu = m.G1
	if hu == 1 {
		h = f
		i = bj
		j = bk
		k = d
		l = p
		n = 6
		goto a
	}
	cR = cQ
	goto ag
cj:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 12
	g4 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	au = g5
	bm = g6
	cL = g7
	goto ck
cs:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = cO
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = au
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	cQ = 0
	goto t
cl:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	cM = he
	goto cm
cn:
	hg = *(*int32)(unsafe.Add(a, _consts[7]))
	bn = hg
	goto co
cp:
	cO = 0
	m.StepsLeft = b - 1
	hi = Fn5906(m, bn, au, bm, cO)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto cs
	}
	cP = hi
	goto cq
cr:
	cQ = cP
	goto t
ah:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = hw
	goto ai
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = cT + 16
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1)))
	if hy&32 != 0 {
		goto ct
	}
	cV = cU
cu:
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = cV + hA - S
	goto ak
ct:
	hz = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = hz
	goto cu
al:
	m.StepsLeft = b - 1
	hC = Fn5919(m, t, D, S)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		h = f
		i = t
		j = S
		k = d
		l = D
		n = 7
		goto a
	}
	bp = hC
	goto am
an:
	m.StepsLeft = b - 1
	hF = Fn6015(m, t)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		h = f
		i = t
		j = bp
		k = d
		l = D
		n = 8
		goto a
	}
	av = hF
	goto ao
ap:
	m.StepsLeft = b - 1
	hI = Fn1129(m, d)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		h = f
		i = t
		j = av
		k = d
		l = D
		n = 9
		goto a
	}
	bq = hI
	goto aq
ar:
	if f == 0 {
		goto u
	}
	if f&3 != 0 {
		goto u
	}
	T = f + 4
e:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw == 0 {
		goto cv
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if hL&8220 != 0 {
		goto cw
	}
	cY = aw
cx:
	cZ = cY
cy:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cZ
	ax = c + 32
	c2 = c1
	c3 = c0
	goto as
u:
	switch f {
	case 0:
		T = 18652948
		goto e
	default:
	case 2:
		goto cz
	case 6:
		goto cA
	}
	if f&1 != 0 {
		goto cB
	}
	cW = 18654428
cC:
	T = cW
	goto e
cA:
	T = 18652944
	goto e
cz:
	T = 18652940
	goto e
cB:
	cW = 18652876
	goto cC
cv:
	cZ = 0
	goto cy
cw:
	cX = aw
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(cX+20)))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if hM&8220 != 0 {
		cX = br
		goto cD
	}
	cY = br
	goto cx
at:
	ay = 0
	hP = m.G1
	if hP == 2 {
		goto cE
	}
	bs = 16914677
	az = ax
	c4 = ay
	bt = ay
	c5 = ay
cF:
	hZ = m.G1
	if hZ == 2 {
		goto cG
	}
	bu = ay
cH:
	h6 = m.G1
	if h6 == 0 {
		goto cI
	}
	bw = c4
	bx = c5
cJ:
	h7 = m.G1
	c7 = 0
	if base.B2i32(h7 == c7)|base.B2i32(bu == c7) != 0 {
		goto cK
	}
	E = bw
cL:
	ia = m.G1
	if ia == 0 {
		goto cM
	}
	by = bt
cN:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bu == 1) != 0 {
		goto cO
	}
cP:
	ig = m.G1
	if ig == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iq = m.G1
	if iq == 1 {
		h = ax
		i = bq
		j = av
		k = c2
		l = c3
		n = 10
		goto a
	}
	df = de
	goto au
cE:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 20
	hT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(U)))
	hV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bs = hU
	az = hY
	c4 = hV
	bt = hW
	c5 = hX
	goto cF
w:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = dd
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bs
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bx
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 20
	de = 0
	goto v
cG:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	bu = h5
	goto cH
cI:
	c6 = m.G0
	bv = c6 - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = az
	bw = c6
	bx = bv
	goto cJ
cK:
	m.StepsLeft = b - 1
	h8 = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		db = bw
		dc = bt
		dd = 0
		goto w
	}
	E = h8
	goto cL
cM:
	c8 = E + 16
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if ib&32 != 0 {
		goto cR
	}
	c9 = c8
cS:
	by = c9
	goto cN
cR:
	ic = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = ic
	goto cS
cO:
	m.StepsLeft = b - 1
	Fn5799(m, E, by, bs, az)
	a = m.M
	b = m.StepsLeft
	da = 1
	ie = m.G1
	if ie == da {
		db = E
		dc = by
		dd = da
		goto w
	}
	goto cP
cQ:
	m.G0 = bx + 16
	de = E
	goto v
av:
	m.G0 = c + 80
	m.StepsLeft = b
	return aA
}
func Fn1497(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cI, cJ, cK, cL, cM, g, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, d, bm, bn, bo, aw, ax, bp, ay, bq, az, cX, cY, cZ, c0, c1 int32
	var c2, c3, q, c4, c5, br, aA, bs, bt, c6, bu, S, aB, l, aC, T int32
	var c7, bv, U, c8, c9, da, db, dc, V, dd, de, df, dg, e, bw, aD int32
	var H, dh, di, dj, dk, dl, dm, dn, W, do, X, dp, dq, bx, Y, Z int32
	var dr, by, ds, dt, n, du, aa, dv, dw, bz, ab, ac, dx, dy, bA, dz int32
	var bB, dA, dB, bC, bD, bE, bF, bG, dC, bH, bI, bJ, bK, dD, dE, aE int32
	var dF, dG, dH, aF, aG, aH, aI, aJ, dI, dJ, dK, dL, dM, dN, ad, dO int32
	var dP, dQ, bL, dR, o, dS, dT, bM, aK, bN, dU, dV, bO, r, bP, bQ int32
	var c, bR, p, dW, bS, bT, aL, dX, aM, dY, bU, bV, dZ, bW, d0, bX int32
	var I, ae, J, d1, bY, d2, t, d3, d4, d5, d6, d7, af, d8, d9, ea int32
	var eb, aN, bZ, b0, b1, ec, ed, ee, ef, eg, eh, ei, aO, ej, ek, b2 int32
	var ag, aP, el, b3, b4, b5, u, v, b6, aQ, ah, b7, em, b8, en, aR int32
	var b9, ai, K, aS, aT, L, N, aU, aV, eo, ca, cb, ep, eq, aj, cc int32
	var er, aW, es, ak, aX, et, eu, cd, ev, ce, cf, cg, ew, ex, ey, ez int32
	var eA, eB, al, eC, eD, eE, ch, ci, eF, cj, h, eG, am, eH, ck, cl int32
	var cm, aY, aZ, a0, a1, eI, a2, eJ, eK, eL, eM, eN, w, eO, eP, eQ int32
	var eR, eS, eT, an, ao, a3, ap, a4, cn, eU, O, eV, eW, eX, eY, eZ int32
	var e0, e1, a5, e2, co, a6, e3, e4, i, e5, e6, cp, P, e7, a7, a8 int32
	var cq, e8, a9, cr, e9, cs, fa, fb, ct, cu, cv, cw, fc, fd, fe, ff int32
	var fg, fh, x, fi, fj, fk, cx, fl, cy, cz, j, fm, aq, fn, cA, ba int32
	var cB, fo, bb, cC, cD, bc, fp, fq, ar, Q, as, fr, fs, ft, bd, fu int32
	var s, cE, be, fv, fw, cF, R, at, fx, cG, bf, fy, cH, bg, bh, au int32
	var fz, fA, fB, av, bi, bj, fC, fD, bk, bl, fE, fF, fG, fH, y, z int32
	var A, B, C, D, E, F, G, fI, fJ, fK, fL, fM, fN, k, fO, fP int32
	var fQ int32
	f = 0
	cI = m.G1
	if cI == 2 {
		goto q
	}
	d = l0
	bm = f
	bn = f
	bo = f
	aw = f
	ax = f
	bp = f
	ay = f
	bq = f
	az = f
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	q = f
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	S = bm
	aB = bn
	l = bo
	aC = bp
	T = bq
v:
	c7 = m.G1
	bv = 0
	if base.B2i32(c7 == bv)|base.B2i32(q == bv) != 0 {
		goto w
	}
	o = ay
x:
	dS = m.G1
	if dS == 0 {
		goto y
	}
	bO = aw
	r = az
z:
	bP = S
	bQ = aB
	c = bO
	bR = ax
	p = aC
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto B
	}
	I = bP
	ae = bQ
	J = bR
C:
	d1 = m.G1
	if ae != 0 {
		goto D
	}
	bY = 1
E:
	if bY != 0 {
		goto F
	}
	h = I
G:
	eG = m.G1
	if eG != 0 {
		goto H
	}
	am = base.B2i32(h == 0)
I:
	eH = m.G1
	if eH == 0 {
		goto J
	}
	a0 = am
	a1 = J
K:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(q == 2) != 0 {
		goto L
	}
	cy = a0
M:
	cz = a1
	j = cy
N:
	fm = m.G1
	if fm != 0 {
		goto O
	}
	aq = base.B2i32(j == 2)
P:
	fn = m.G1
	if fn == 0 {
		goto Q
	}
	ar = h
	Q = j
	as = aq
R:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(q == 3) != 0 {
		goto S
	}
	bd = ar
T:
	fu = m.G1
	if fu == 0 {
		goto U
	}
	s = bd
	cE = Q
	be = as
V:
	fv = m.G1
	if fv == 0 {
		goto W
	}
	bh = s
	au = cE
X:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(q == 4) != 0 {
		goto Y
	}
Z:
	fB = m.G1
	if fB == 0 {
		goto aa
	}
	av = bh
	bi = au
	bj = be
e:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	bk = d
	bl = av
ac:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(q == 5) != 0 {
		goto ad
	}
ae:
	fG = m.G1
	if fG == 0 {
		goto af
	}
f:
	fH = m.G1
	if fH == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cN
	bm = cW
	bn = cO
	bo = cP
	aw = cQ
	ax = cR
	bp = cS
	ay = cU
	bq = cT
	az = cV
	goto r
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = G
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = F
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 40
	m.StepsLeft = b
	return 0
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto t
u:
	c5 = m.G0
	br = c5 - 32
	m.G0 = br
	aA = 0
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = base.B2i32(bs&8192 == aA)
	if bt == aA {
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bu = c6
ai:
	S = bu
	aB = bt
	l = br
	aC = aA
	T = d + 12
	goto v
ah:
	bu = int32(uint32(bs)>>15) & 127
	goto ai
w:
	U = 0
	c8 = m.G1
	if c8 == 2 {
		goto aj
	}
	e = S
	bw = U
	aD = U
	H = U
ak:
	dh = m.G1
	if dh == 2 {
		goto al
	}
	W = U
am:
	do = m.G1
	if do != 0 {
		goto an
	}
	X = base.B2i32(e < 0)
ao:
	dp = m.G1
	if dp == 0 {
		goto ap
	}
	Y = X
	Z = aD
aq:
	dr = m.G1
	by = 0
	if base.B2i32(dr == by)|base.B2i32(W == by) != 0 {
		goto ar
	}
	n = Y
as:
	du = m.G1
	if du == 0 {
		goto at
	}
	aa = Z
au:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	ab = aa
	ac = H
aw:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
	bB = e
ay:
	dA = m.G1
	if dA == 0 {
		goto az
	}
	bD = bB
aA:
	bE = bD
	bF = ab
	bG = ac
aB:
	dC = m.G1
	if dC == 0 {
		goto aC
	}
	bH = bE
	bI = n
	bJ = bF
	bK = bG
aD:
	dD = m.G1
	if dD == 0 {
		goto aE
	}
	aE = bH
aF:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(W == 2) != 0 {
		goto aG
	}
aH:
	dH = m.G1
	if dH == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		y = d
		z = S
		A = aB
		B = aw
		C = ax
		D = aC
		E = ay
		F = az
		G = 0
		goto a
	}
	o = bL
	goto x
aj:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = *(*int32)(unsafe.Add(a, uint32(V)+8))
	df = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = dd
	bw = dg
	aD = de
	H = df
	goto ak
d:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aJ
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aI
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bL = 0
	goto g
al:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	W = dn
	goto am
an:
	X = bw
	goto ao
ap:
	if X != 0 {
		bH = e
		bI = X
		bJ = aD
		bK = H
		goto aD
	}
	dq = *(*int32)(unsafe.Add(a, _consts[13]))
	if 4 < uint32(e) {
		goto h
	}
	if uint32(e) <= 2 {
		goto h
	}
	bx = e<<3 + 20
aJ:
	Y = dq
	Z = bx
	goto aq
h:
	bx = 40
	goto aJ
ar:
	m.StepsLeft = b - 1
	ds = Fn2815(m, Y, 8, Z)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aF = e
		aG = Y
		aH = Z
		aI = H
		aJ = 0
		goto d
	}
	n = ds
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 2
	aa = base.B2i32(uint32(e) < 5)
	goto au
av:
	if aa != 0 {
		bE = e
		bF = aa
		bG = H
		goto aB
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if dw&16777216 != 0 {
		goto aK
	}
	bz = 17891680
aL:
	ab = n + 16
	ac = bz
	goto aw
aK:
	bz = 17891568
	goto aL
ax:
	m.StepsLeft = b - 1
	dy = Fn5804(m, ab, ac, e)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dz = m.G1
	if dz == bA {
		aF = e
		aG = n
		aH = ab
		aI = ac
		aJ = bA
		goto d
	}
	bB = dy
	goto ay
az:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	bC = dB | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	bD = bC
	goto aA
aC:
	bL = n
	goto g
aE:
	dE = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = dE
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aF = aE
		aG = bI
		aH = bJ
		aI = bK
		aJ = 2
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dT = m.G0
	bM = 16
	aK = dT - bM
	m.G0 = aK
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bN
	dU = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	m.StepsLeft = b - 1
	dV = Fn6941(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + bM
	bO = 0
	r = base.B2i32(dV != 0)
	goto z
B:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = bS & 8192
	if bT == 0 {
		goto aM
	}
	aM = int32(uint32(bS)>>15) & 127
	dY = base.B2i32(uint32(aM) <= uint32(c))
	if uint32(aM) <= uint32(c) {
		goto f
	}
	bU = aM
	bV = dY
aN:
	if bU != 0 {
		goto aO
	}
	bX = 2
aP:
	I = bX
	ae = base.B2i32(r == 0)
	J = bV
	goto C
aM:
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	dX = base.B2i32(c < aL)
	if c < aL {
		bU = aL
		bV = dX
		goto aN
	}
	goto f
aO:
	if bT != 0 {
		goto aQ
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bW = dZ
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(bW+p)))
	bX = d0
	goto aP
aQ:
	bW = T
	goto aR
D:
	bY = d1
	goto E
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(q == 1) != 0 {
		goto aS
	}
	cj = I
aT:
	h = cj
	goto G
aS:
	t = 0
	d3 = m.G1
	if d3 == 2 {
		goto aU
	}
	aN = I
	bZ = t
	b0 = t
	b1 = t
aV:
	ec = m.G1
	if ec == 2 {
		goto aW
	}
	aO = t
aX:
	ej = m.G1
	if ej == 0 {
		goto aY
	}
	u = aN
	v = bZ
	b6 = t
	aQ = b0
	ah = b1
	b7 = t
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	aU = u
	aV = v
a1:
	eo = m.G1
	ca = 0
	if base.B2i32(eo == ca)|base.B2i32(aO == ca) != 0 {
		goto a2
	}
a3:
	eq = m.G1
	if eq == 0 {
		goto a4
	}
	aj = aU
	cc = aV
a5:
	er = m.G1
	if er != 0 {
		goto a6
	}
	aW = ah + 12
a7:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aO == 1) != 0 {
		goto a8
	}
	cd = aj
a9:
	ev = m.G1
	if ev == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ci = 1
	eF = m.G1
	if eF == ci {
		y = d
		z = I
		A = ae
		B = c
		C = J
		D = p
		E = o
		F = r
		G = ci
		goto a
	}
	cj = ch
	goto aT
aU:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aN = d8
	bZ = d9
	b0 = eb
	b1 = ea
	goto aV
j:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cg
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ce
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aQ
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	ch = 0
	goto i
aW:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aO = ei
	goto aX
aY:
	ek = m.G0
	b2 = 16
	ag = ek - b2
	m.G0 = ag
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aN
	el = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	b3 = *(*int32)(unsafe.Add(a, uint32(el+b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = b4 & 2147418113
	u = b3
	v = b5
	b6 = base.B2i32(b5 == 858980353)
	aQ = aP
	ah = ag
	b7 = b4
	goto aZ
a0:
	if b6 != 0 {
		L = u
		N = v
		goto b
	}
	if v == 1145307137 {
		L = u
		N = v
		goto b
	}
	if b7&2 == 0 {
		goto bb
	}
	ai = u
	K = v
bc:
	if K == 858980353 {
		L = ai
		N = K
		goto b
	}
	aS = base.B2i32(K == 1145307137)
	if K == 1145307137 {
		L = ai
		N = aS
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	if aT != 0 {
		aj = aT
		cc = aS
		goto a5
	}
	L = aT
	N = aS
b:
	aU = L
	aV = N
	goto a1
bb:
	b8 = u
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(b8-4)))
	aR = en & -4
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b9&2 == 0 {
		b8 = aR
		goto bd
	}
	ai = aR
	K = b9 & 2147418113
	goto bc
a2:
	cb = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, cb)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ce = aU
		cf = aV
		cg = cb
		goto j
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	aW = cc
	goto a7
a8:
	ak = 1
	aX = 0
	m.StepsLeft = b - 1
	et = Fn7128(m, aQ, aj, ak, aW, aX, aX, aX, ak)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == ak {
		ce = aj
		cf = aW
		cg = ak
		goto j
	}
	cd = et
	goto a9
ba:
	m.G0 = ah + 16
	ch = cd
	goto i
H:
	am = ae
	goto I
J:
	if am != 0 {
		aY = am
		aZ = J
		goto k
	}
	ck = h & 3
	if ck != 0 {
		aY = ck
		aZ = J
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = base.B2i32(cl&31 == 7)
	if cl&31 == 7 {
		cz = cm
		j = h
		goto N
	}
	aY = h
	aZ = cm
k:
	a0 = aY
	a1 = aZ
	goto K
L:
	a2 = 0
	eJ = m.G1
	if eJ == 2 {
		goto be
	}
	an = h
	ao = 7
	a3 = 16780924
	ap = 3361
	a4 = a2
	cn = a2
bf:
	eU = m.G1
	if eU != 0 {
		goto bg
	}
	O = 2
bh:
	eV = m.G1
	if eV == 2 {
		goto bi
	}
	a5 = a2
bj:
	e2 = m.G1
	co = 0
	if base.B2i32(e2 == co)|base.B2i32(a5 == co) != 0 {
		goto bk
	}
	i = a4
bl:
	e5 = m.G1
	if e5 == 0 {
		goto bm
	}
	a9 = ao
	cr = O
bn:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bo
	}
bp:
	fb = m.G1
	if fb == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fl = m.G1
	if fl == 1 {
		y = d
		z = h
		A = a0
		B = c
		C = a1
		D = p
		E = o
		F = r
		G = 2
		goto a
	}
	cy = cx
	goto M
m:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = cw
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cu
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	cx = 0
	goto l
be:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 24
	eN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+20))
	an = eO
	ao = eP
	a3 = eQ
	ap = eR
	a4 = eS
	cn = eT
	goto bf
bg:
	O = cn
	goto bh
bi:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	a5 = e1
	goto bj
bk:
	a6 = 0
	m.StepsLeft = b - 1
	e3 = Fn7115(m, an, ap, a6, a6)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		ct = ao
		cu = O
		cv = a4
		cw = a6
		goto m
	}
	i = e3
	goto bl
bm:
	switch i - 2 {
	case 0, 8:
		cq = O
		goto br
	default:
	}
	if i == 0 {
		goto n
	}
	if i&3 != 0 {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = O
	a8 = e6 & 31
o:
	if a8 != ao {
		goto bs
	}
	cq = i
br:
	cx = cq
	goto l
bs:
	m.StepsLeft = b - 1
	e8 = Fn6300(m, ap)
	a = m.M
	b = m.StepsLeft
	a9 = e8
	cr = a7
	goto bn
n:
	cp = 1
	P = base.I32_rotl(i, int32(31))
	if base.B2i32(uint32(P) <= 5)&(int32(base.Ui32(int32(43))>>(uint(P)%32))&cp) == 0 {
		a7 = P
		a8 = i&cp | 20
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[14])))
	a7 = P
	a8 = e7
	goto o
bo:
	m.StepsLeft = b - 1
	Fn2392(m, an, a3, a9, i)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fa = m.G1
	if fa == cs {
		ct = a9
		cu = cr
		cv = i
		cw = cs
		goto m
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aq = cz
	goto P
Q:
	if aq != 0 {
		s = h
		cE = j
		be = aq
		goto V
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if cA&8192 == 0 {
		goto bt
	}
	bb = int32(uint32(cA)>>15) & 127
	cC = base.B2i32(bb != 2)
	if bb != 2 {
		av = bb
		bi = j
		bj = cC
		goto e
	}
	cD = cC
	bc = j + 12
bu:
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	fq = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	ar = fq
	Q = fp
	as = cD
	goto R
bt:
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cB = base.B2i32(ba != 2)
	if ba != 2 {
		av = ba
		bi = j
		bj = cB
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cD = cB
	bc = fo
	goto bu
S:
	m.StepsLeft = b - 1
	fs = Fn3127(m, o, Q, ar)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		y = d
		z = ar
		A = Q
		B = c
		C = as
		D = p
		E = o
		F = r
		G = 3
		goto a
	}
	bd = fs
	goto T
U:
	bP = bd
	bQ = Q
	c = c + 1
	bR = as
	p = p + 4
	goto A
W:
	fw = *(*int32)(unsafe.Add(a, _consts[15]))
	if s == 0 {
		goto p
	}
	if s&3 != 0 {
		goto p
	}
	R = s + 4
c:
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	if at == 0 {
		goto bv
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if fx&8220 != 0 {
		goto bw
	}
	cH = at
bx:
	bg = cH
by:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	bh = bg
	au = fw
	goto X
p:
	switch s {
	case 0:
		R = 18652948
		goto c
	default:
	case 2:
		goto bz
	case 6:
		goto bA
	}
	if s&1 != 0 {
		goto bB
	}
	cF = 18654428
bC:
	R = cF
	goto c
bA:
	R = 18652944
	goto c
bz:
	R = 18652940
	goto c
bB:
	cF = 18652876
	goto bC
bv:
	bg = 0
	goto by
bw:
	cG = at
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if fy&8220 != 0 {
		cG = bf
		goto bD
	}
	cH = bf
	goto bx
Y:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16929422, l)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		y = d
		z = bh
		A = au
		B = c
		C = be
		D = p
		E = o
		F = r
		G = 4
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = av
	fD = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = fD
	bl = l + 16
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, bk, 16938169, bl)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		y = bk
		z = bl
		A = bi
		B = c
		C = bj
		D = p
		E = o
		F = r
		G = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = l + 32
	m.StepsLeft = b
	return o
}
func Fn1681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, u, n, T int32
	var U, o, V, aU, aV, aW, aX, aY, aZ, a0, C, a1, p, D, a2, a3 int32
	var E, W, F, j, e, G, f, a4, H, q, a5, X, Y, Z, aa, ab int32
	var r, a6, v, c, a7, ac, ad, a8, a9, d, ba, bb, bc, I, ae, bd int32
	var be, k, s, J, t, af, ag, ah, ai, aj, w, ak, bf, K, L, h int32
	var al, bg, x, am, an, bh, ao, bi, ap, bj, aq, ar, y, as, at, z int32
	var A, N, O, bk, au, P, av, aw, bl, ax, bm, bn, bo, bp, bq, ay int32
	var br, bs, Q, az, bt, bu, bv, bw, bx, by, bz, aA, bA, bB, B, bC int32
	var R, S, bD, aB, bE, bF, bG, bH, bI, bJ, bK, bL, aC, bM, bN, bO int32
	var aD, bP, bQ, aE, aF, aG, aH, aI, bR, bS, bT, bU, bV, bW, l, bX int32
	var bY, bZ int32
	g = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	u = l0
	n = l1
	T = g
	U = g
	o = g
	V = g
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	C = g
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	F = T
	j = g
	e = U
	G = g
	f = V
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	v = F
	c = e
m:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(C == ac) != 0 {
		goto n
	}
	d = o
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	as = v
	at = f
q:
	z = as
	A = c
	N = d
	O = at
c:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	au = z
	P = A
	av = N
	aw = O
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(C == 1) != 0 {
		goto t
	}
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	u = aO
	n = aP
	T = aQ
	U = aR
	o = aT
	V = aS
	goto g
d:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aI
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aG
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	C = a0
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D&16384 != 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	E = a2
	W = a3
x:
	F = base.B2i32(E <= 0)
	j = p
	e = E
	G = D
	f = W
	goto k
w:
	E = int32(uint32(D)>>15) & 511
	W = p + 12
	goto x
l:
	if F == 0 {
		goto y
	}
	Z = 0
	if G&8192 != 0 {
		z = Z
		A = e
		N = o
		O = f
		goto c
	}
	if e == 0 {
		z = Z
		A = e
		N = o
		O = f
		goto c
	}
	aa = e
z:
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	r = j + 4
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	v = a6
	c = aa
	goto m
A:
	if G&8192 == 0 {
		aa = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	m.StepsLeft = b
	return 0
y:
	H = f + e<<2 - 4
	q = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 != 0 {
		goto A
	}
	X = 1
	if X < q {
		H = H - 4
		q = q - X
		goto B
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	m.StepsLeft = b
	return Y
e:
	switch j {
	case 0:
		r = 18652948
		goto a
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	if j&1 != 0 {
		goto E
	}
	ab = 18654428
F:
	r = ab
	goto a
D:
	r = 18652944
	goto a
C:
	r = 18652940
	goto a
E:
	ab = 18652876
	goto F
n:
	ad = 0
	m.StepsLeft = b - 1
	a8 = Fn1604(m, v, c, ad)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		aE = v
		aF = c
		aG = o
		aH = f
		aI = ad
		goto d
	}
	d = a8
	goto o
p:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bb&64 != 0 {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = bc
H:
	if 1073741824 <= uint32(c) {
		au = I
		P = c
		av = d
		aw = f
		goto s
	}
	ae = c << 2
	if ae != 0 {
		goto I
	}
J:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bd&64 != 0 {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	k = be
L:
	s = k
	J = c + 3
	t = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if af != 0 {
		goto N
	}
	ag = t + 1
	if ag != c {
		s = s + 4
		J = J + 3
		t = ag
		goto M
	}
	y = k
b:
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	as = -1
	at = y
	goto q
G:
	I = d + 12
	goto H
I:
	base.MemoryCopy(m, I, f, ae)
	goto J
K:
	k = d + 12
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - af
	ah = t + 1
	if uint32(c) <= uint32(ah) {
		y = k
		goto b
	}
	ai = c - t
	if (ai-1)&3 != 0 {
		goto O
	}
	L = ah
P:
	if uint32(ai-2) < 3 {
		y = k
		goto b
	}
	h = k + L<<2
	al = c - L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	x = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg ^ x
	am = 4
	an = h + am
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh ^ x
	ao = h + 8
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bi ^ x
	ap = h + 12
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bj ^ x
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = al - am
	if ar != 0 {
		h = h + 16
		al = ar
		goto Q
	}
	y = aq
	goto b
O:
	aj = 0
	w = s + 4
	ak = aj
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bf ^ -1
	K = ak - 1
	if K != aj-J&3 {
		w = w + 4
		ak = K
		goto R
	}
	L = t - K + 1
	goto P
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	m.StepsLeft = b
	return z
t:
	ax = 0
	bm = m.G1
	if bm == 2 {
		goto S
	}
	Q = 4
	az = ax
T:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	aA = ax
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	R = Q
	S = az
X:
	bD = m.G1
	aB = 0
	if base.B2i32(bD == aB)|base.B2i32(aA == aB) != 0 {
		goto Y
	}
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
ab:
	aD = 1
	bP = m.G1
	if bP == aD {
		aE = au
		aF = P
		aG = av
		aH = aw
		aI = aD
		goto d
	}
	goto u
S:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Q = br
	az = bs
	goto T
ac:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = S
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	goto ab
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aA = bz
	goto V
W:
	bB = m.G0
	B = bB - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = P
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bC
	S = B
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16929902, S)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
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
}
func Fn1705(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bs, bt, bu, bv, bw, aC, bx, by, aD, aE, bz, bA, bB, bC, bD int32
	var bE, bF, aF, bG, bH, aG, bI, B, C, bJ, bK, aH, D, bL, aI, bM int32
	var bN, bO, bP, bQ, E, bR, bS, bT, bU, aJ, h, aK, aL, bV, bW, bX int32
	var bY, bZ, b0, b1, i, b2, b3, aM, aN, aO, b4, b5, aP, F, G, o int32
	var b6, aQ, aR, ae, w, j, b7, aS, b8, b9, af, ca, aT, aU, f, cb int32
	var aV, x, H, cc, aW, ag, cd, aX, ah, aY, aZ, ce, ai, I, cf, a0 int32
	var J, cg, ch, ci, cj, ck, K, cl, cm, cn, co, p, a1, a2, k, cp int32
	var cq, cr, cs, ct, cu, cv, y, cw, a3, a4, a5, cx, z, L, cy, a6 int32
	var cz, a7, cA, cB, aj, cC, l, cD, cE, a8, cF, e, cG, q, cH, cI int32
	var a9, ba, ak, N, O, cJ, P, al, am, cK, cL, cM, bb, cN, bc, cO int32
	var bd, Q, R, S, cP, cQ, cR, T, U, V, W, X, cS, cT, cU, cV int32
	var cW, cX, Y, cY, cZ, c0, an, c1, ao, c2, ap, d, be, c, c3, c4 int32
	var bf, bg, aq, c5, c6, bh, c7, Z, c8, bi, ar, c9, da, db, as, dc int32
	var at, au, dd, de, df, av, dg, bj, aa, bk, bl, bm, r, n, dh, di int32
	var dj, aw, dk, ax, ay, az, dl, ab, dm, bn, aA, ac, bo, dn, do, dp int32
	var bp, dq, s, t, u, v, dr, ds, dt, du, dv, dw, ad, dx, dy, dz int32
	var A, dA, bq, aB, dB, dC, dD, dE, dF, dG, dH, br, dI, dJ, dK int32
	g = 0
	bs = m.G1
	if bs == 2 {
		goto k
	}
	aD = g
	aE = g
l:
	bz = m.G1
	if bz == 2 {
		goto m
	}
	aF = g
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	B = aD
	C = aE
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	D = B
r:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(aF == aI) != 0 {
		goto s
	}
	bq = D
t:
	aB = bq
h:
	dB = m.G1
	if dB == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(aC)))
	by = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = bx
	aE = by
	goto l
v:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(br))) = D
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = C
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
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
	aF = bF
	goto n
o:
	bH = m.G0
	aG = bH - 16
	m.G0 = aG
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	B = bI
	C = aG
	goto p
q:
	if B == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, _consts[17]))
	if bK == 0 {
		aB = B
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aH
	D = aH
	goto r
w:
	aB = 18637072
	goto h
s:
	bM = m.G1
	if bM == 2 {
		goto x
	}
	aJ = g
	h = D
	aK = g
	aL = g
y:
	bV = m.G1
	if bV == 2 {
		goto z
	}
	i = g
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	F = aJ
	G = aK
	o = aL
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	aQ = G
E:
	aR = 0
	ae = F
	w = h
	j = aQ
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	af = aR
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	aU = af
	f = ae
J:
	cb = m.G1
	if cb == 0 {
		goto K
	}
	ai = f
	I = w
L:
	cf = m.G1
	a0 = 0
	if base.B2i32(cf == a0)|base.B2i32(i == a0) != 0 {
		goto M
	}
	ao = I
N:
	c2 = m.G1
	if c2 == 0 {
		A = ao
		goto b
	}
	ap = ai
	d = ao
i:
	be = ap
	c = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	aq = be
Q:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 1) != 0 {
		goto R
	}
	Z = aq
S:
	c8 = m.G1
	if c8 == 0 {
		goto T
	}
	ar = Z
U:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	as = ar
W:
	dc = m.G1
	if dc == 0 {
		goto X
	}
	au = as
Y:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	av = au
aa:
	dg = m.G1
	if dg == 0 {
		goto ab
	}
	bl = av
	bm = c
ac:
	r = bl
	n = bm
c:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(i == 4) != 0 {
		goto ad
	}
	aw = d
ae:
	dk = m.G1
	if dk == 0 {
		A = aw
		goto b
	}
	ax = r
	ay = aw
	az = n
af:
	dl = m.G1
	if dl == 0 {
		goto ag
	}
	bn = az
ah:
	aA = ax
	ac = ay
	bo = bn
ai:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
	bp = ac
ak:
	dq = m.G1
	if dq == 0 {
		A = bp
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dA = m.G1
	if dA == 1 {
		goto v
	}
	bq = A
	goto t
x:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aJ = bS
	h = bR
	aK = bT
	aL = bU
	goto y
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = v
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = o
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	A = 0
	goto b
z:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	i = b1
	goto A
B:
	if h != 0 {
		goto al
	}
am:
	aM = *(*int32)(unsafe.Add(a, _consts[16]))
	if aM != 0 {
		goto an
	}
	aN = 18637072
ao:
	A = aN
	goto b
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aP = b4 + b5<<2
	F = aO
	G = base.B2i32(uint32(aP) <= uint32(aO))
	o = aP
	goto C
al:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if b3&1 != 0 {
		goto ap
	}
	goto am
an:
	aN = aM
	goto ao
D:
	if G != 0 {
		aA = F
		ac = h
		bo = G
		goto ai
	}
	aQ = F
	goto E
G:
	aS = 16
	b8 = *(*int32)(unsafe.Add(a, uint32(j+aS)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	af = base.B2i32(b9&aS == 0)
	goto H
I:
	if af != 0 {
		ax = ae
		ay = w
		az = j
		goto af
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aU = base.B2i32(aT&-3 == 0)
	f = aT
	goto J
K:
	if aU != 0 {
		ap = f
		d = w
		goto i
	}
	if f == 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	x = f + 4
d:
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if H == 0 {
		goto aq
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if cc&8220 != 0 {
		goto ar
	}
	aX = H
as:
	ah = aX
at:
	aY = *(*int32)(unsafe.Add(a, _consts[19]))
	aZ = base.B2i32(ah != aY)
	if ah != aY {
		ap = aZ
		d = w
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ai = aZ
	I = ce
	goto L
j:
	switch f {
	case 0:
		x = 18652948
		goto d
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if f&1 != 0 {
		goto aw
	}
	aV = 18654428
ax:
	x = aV
	goto d
av:
	x = 18652944
	goto d
au:
	x = 18652940
	goto d
aw:
	aV = 18652876
	goto ax
aq:
	ah = 0
	goto at
ar:
	aW = H
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aW+20)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if cd&8220 != 0 {
		aW = ag
		goto ay
	}
	aX = ag
	goto as
M:
	J = 0
	cg = m.G1
	if cg == 2 {
		goto az
	}
	p = I
	a1 = J
	a2 = J
	k = J
aA:
	cp = m.G1
	if cp == 2 {
		goto aB
	}
	y = J
aC:
	cw = m.G1
	if cw == 0 {
		goto aD
	}
	z = a1
	L = a2
aE:
	cy = m.G1
	if z != 0 {
		goto aF
	}
	a6 = 1
aG:
	if a6 != 0 {
		goto aH
	}
	l = z
aI:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(y == 1) != 0 {
		goto aJ
	}
	e = p
aK:
	cG = m.G1
	if cG != 0 {
		goto aL
	}
	q = base.B2i32(e == 0)
aM:
	cH = m.G1
	if cH == 0 {
		goto aN
	}
	ak = l
	N = q
	O = k
aO:
	cJ = m.G1
	if cJ == 0 {
		goto aP
	}
	am = ak
aQ:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(y == 2) != 0 {
		goto aR
	}
aS:
	cM = m.G1
	if cM == 0 {
		goto aT
	}
	bb = am
aU:
	cN = m.G1
	if cN == 0 {
		goto aV
	}
	Q = bb
	R = N
	S = O
f:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(y == 3) != 0 {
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
g:
	c1 = m.G1
	if c1 == 1 {
		s = ai
		t = I
		u = j
		v = 0
		goto a
	}
	ao = an
	goto N
az:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	co = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = cl
	a1 = co
	a2 = cm
	k = cn
	goto aA
e:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = X
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	an = 0
	goto g
aB:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	y = cv
	goto aC
aD:
	a3 = base.B2i32(p != 2)
	if a3 != 0 {
		cx = *(*int32)(unsafe.Add(a, _consts[20]))
		z = cx
		L = a3
		goto aE
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a4 != 0 {
		goto aZ
	}
	a5 = 18637072
a0:
	an = a5
	goto g
aZ:
	a5 = a4
	goto a0
aF:
	a6 = cy
	goto aG
aH:
	cz = m.G1
	a7 = 0
	if base.B2i32(cz == a7)|base.B2i32(y == a7) != 0 {
		goto a1
	}
	aj = z
a2:
	cC = m.G1
	if cC == 0 {
		goto a3
	}
a4:
	l = aj
	goto aI
a1:
	m.StepsLeft = b - 1
	cA = Fn6292(m, 16889793, 13)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		T = p
		U = z
		V = L
		W = k
		X = 0
		goto e
	}
	aj = cA
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[20])) = aj
	goto a4
aJ:
	m.StepsLeft = b - 1
	cE = Fn6840(m, p, l)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cF = m.G1
	if cF == a8 {
		T = p
		U = l
		V = L
		W = k
		X = a8
		goto e
	}
	e = cE
	goto aK
aL:
	q = L
	goto aM
aN:
	if q != 0 {
		Q = l
		R = q
		S = k
		goto f
	}
	if e&3 != 0 {
		Q = l
		R = q
		S = k
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if cI&31 != 12 {
		Q = l
		R = q
		S = k
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ba = a9 & -2
	ak = ba
	N = ba
	O = a9
	goto aO
aP:
	P = ak
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 17888572 {
		bb = P
		goto aU
	}
	al = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if al != 0 {
		P = al
		goto a5
	}
	am = al
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2371(m, N, 17888572)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		T = e
		U = am
		V = N
		W = O
		X = 2
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bc = e + 20
	if O&1 != 0 {
		goto a6
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cO
a7:
	an = bd
	goto g
a6:
	bd = bc
	goto a7
aW:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16778359)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		T = e
		U = Q
		V = R
		W = S
		X = 3
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(c4)))
	bg = base.B2i32(bf&2147418113 != 1431633921)
	if bf&2147418113 != 1431633921 {
		r = bg
		n = c
		goto c
	}
	aq = bg
	goto Q
R:
	m.StepsLeft = b - 1
	c6 = Fn7217(m, d, c)
	a = m.M
	b = m.StepsLeft
	bh = 1
	c7 = m.G1
	if c7 == bh {
		s = aq
		t = d
		u = c
		v = bh
		goto a
	}
	Z = c6
	goto S
T:
	bi = base.B2i32(Z == 0)
	if Z == 0 {
		r = bi
		n = c
		goto c
	}
	ar = bi
	goto U
V:
	m.StepsLeft = b - 1
	da = Fn7217(m, d, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		s = ar
		t = d
		u = c
		v = 2
		goto a
	}
	as = da
	goto W
X:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+72))))
	if at != 0 {
		r = at
		n = c
		goto c
	}
	au = at
	goto Y
Z:
	m.StepsLeft = b - 1
	de = Fn7217(m, d, c)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		s = au
		t = d
		u = c
		v = 3
		goto a
	}
	av = de
	goto aa
ab:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(av+73))))
	if bj != 0 {
		r = bj
		n = c
		goto c
	}
	aa = c + 28
	bk = base.B2i32(uint32(aa) < uint32(o))
	if uint32(aa) < uint32(o) {
		be = bk
		c = aa
		goto O
	}
	bl = bk
	bm = aa
	goto ac
ad:
	m.StepsLeft = b - 1
	di = Fn7217(m, d, n)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		s = r
		t = d
		u = n
		v = 4
		goto a
	}
	aw = di
	goto ae
ag:
	ab = az + 28
	dm = base.B2i32(uint32(ab) < uint32(o))
	if uint32(ab) < uint32(o) {
		aR = dm
		ae = ax
		w = ay
		j = ab
		goto F
	}
	bn = ab
	goto ah
aj:
	m.StepsLeft = b - 1
	do = Fn7217(m, ac, aA)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		s = aA
		t = ac
		u = bo
		v = 5
		goto a
	}
	bp = do
	goto ak
u:
	m.G0 = C + 16
	m.StepsLeft = b
	return aB
}
func Fn1939(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, b3, b4, b5, b6, b7, j, b8, b9, ca, cb, cc, cd, ce, c, d int32
	var aN, J, aO, v, A, cf, cg, ch, ci, cj, ck, cl, g, cm, cn, aP int32
	var co, K, e, cp, L, cq, aQ, B, cr, cs, ct, cu, cv, N, cw, cx int32
	var cy, cz, O, aR, aS, aT, cA, cB, cC, cD, cE, cF, cG, aU, cH, cI int32
	var an, aV, aW, aX, aY, aZ, cJ, P, cK, a0, Q, a1, R, cL, a2, cM int32
	var a3, a4, a5, a6, a7, cN, ao, ap, cO, a8, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, S, cX, cY, cZ, c0, a9, c1, ba, T, c2, bb, C, U, c3 int32
	var D, c4, c5, bc, c6, V, c7, c8, W, bd, be, bf, aq, X, c9, da int32
	var Y, db, Z, dc, bg, aa, dd, ar, w, bh, bi, bj, bk, as, bl, bm int32
	var bn, at, bo, bp, de, E, au, bq, br, bs, bt, df, bu, bv, bw, dg int32
	var av, bx, x, by, aw, ax, ab, ac, dh, di, dj, k, dk, bz, bA, bB int32
	var bC, y, bD, bE, dl, bF, F, dm, dn, ad, do, ae, dp, bG, af, dq int32
	var ay, z, bH, bI, bJ, bK, az, bL, bM, bN, aA, bO, bP, dr, G, aB int32
	var bQ, ds, ag, aC, aD, dt, du, dv, aE, dw, bR, bS, aF, bT, bU, dx int32
	var bV, h, f, H, i, dy, dz, ah, dA, dB, aG, dC, bW, dD, I, dE int32
	var ai, dF, bX, aj, dG, dH, aH, aI, ak, aJ, dI, dJ, bY, bZ, dK, aK int32
	var aL, dL, dM, al, am, dN, dO, dP, b0, b1, b2, dQ, dR, aM, dS, dT int32
	var dU, l, n, o, p, q, r, s, dV, dW, dX, dY, dZ, d0, t, d1 int32
	var d2, d3 int32
	u = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	c = l0
	d = l1
	aN = u
	J = u
	aO = u
	v = u
	A = u
n:
	cf = m.G1
	if cf == 2 {
		goto o
	}
	g = u
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	K = aN
	e = aO
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	L = K
t:
	cq = m.G1
	aQ = 0
	if base.B2i32(cq == aQ)|base.B2i32(g == aQ) != 0 {
		goto u
	}
v:
	a9 = L
w:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	T = a9
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
	C = T
	U = J
A:
	c3 = m.G1
	if c3 == 0 {
		goto B
	}
	D = U
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	V = C
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	be = V
	bf = D
G:
	aq = be
	X = bf
g:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	br = aq
I:
	bs = br
	bt = X
J:
	df = m.G1
	if df == 0 {
		goto K
	}
	bv = bs
	bw = bt
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	aw = bv
	ax = bw
	ab = v
	ac = A
N:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	k = ax
P:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	bA = aw
	bB = ab
R:
	bC = bA
	y = k
	bD = bB
	bE = ac
S:
	dl = m.G1
	if dl == 0 {
		goto T
	}
	ag = bC
	aC = bD
	aD = bE
U:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
	aE = ag
W:
	dw = m.G1
	if dw != 0 {
		goto X
	}
	bR = base.B2i32(aE == 0)
Y:
	bS = aE
	aF = y
	bT = aC
	bU = bR
Z:
	dx = m.G1
	if dx != 0 {
		goto aa
	}
	bV = aF
ab:
	h = bV
	f = aF
	H = bT
	i = bU
b:
	dy = m.G1
	if dy == 0 {
		goto ac
	}
	I = H
ad:
	dE = m.G1
	if dE == 0 {
		goto ae
	}
	ai = d
af:
	dF = m.G1
	if dF == 0 {
		goto ag
	}
	ak = ai
	aJ = f
ah:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto ai
	}
aj:
	bY = ak
	bZ = aJ
ak:
	dK = m.G1
	if dK == 0 {
		goto al
	}
	aK = bY
	aL = bZ
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
	al = c
	am = aK
ao:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 5) != 0 {
		goto ap
	}
aq:
	dP = m.G1
	if dP == 0 {
		goto ar
	}
	b0 = al
	b1 = am
	b2 = aL
as:
	dQ = m.G1
	if dQ == 0 {
		goto at
	}
	aM = b0
au:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto av
	}
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 28
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = b8
	d = ce
	aN = b9
	J = ca
	aO = cb
	v = cc
	A = cd
	goto n
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = s
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 28
	m.StepsLeft = b
	return
o:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	g = cl
	goto p
q:
	cn = m.G0
	aP = cn - 32
	m.G0 = aP
	co = *(*int32)(unsafe.Add(a, _consts[21]))
	K = co
	e = aP
	goto r
s:
	if K != 0 {
		a9 = K
		goto w
	}
	L = e + 24
	goto t
u:
	B = 0
	cr = m.G1
	if cr == 2 {
		goto ay
	}
	O = L
	aR = B
	aS = B
	aT = B
az:
	cA = m.G1
	if cA == 2 {
		goto aA
	}
	aU = B
aB:
	cH = m.G1
	if cH == 0 {
		goto aC
	}
	a0 = B
	Q = aR
	a1 = aS
	R = aT
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	ap = a1
aF:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(aU == a8) != 0 {
		goto aG
	}
h:
	cQ = m.G1
	if cQ == 0 {
		goto aH
	}
i:
	c0 = m.G1
	if c0 == 1 {
		l = c
		n = d
		o = L
		p = J
		q = v
		r = A
		s = 0
		goto a
	}
	goto v
ay:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cw
	aR = cz
	aS = cx
	aT = cy
	goto az
aI:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	goto i
aA:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aU = cG
	goto aB
aC:
	cI = m.G0
	an = cI - 16
	m.G0 = an
	aV = *(*int32)(unsafe.Add(a, _consts[22]))
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	if aW != 0 {
		P = aW
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		P = aY
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	P = cJ
j:
	cK = *(*int32)(unsafe.Add(a, uint32(aV+44)))
	a0 = base.B2i32(P != cK)
	Q = an
	a1 = P
	R = aV
	goto aD
aE:
	if a0 == 0 {
		goto aJ
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
	if a4 != 0 {
		ao = a4
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if a7 == a6 {
		ao = a6
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ao = cN
k:
	ap = ao
	goto aF
aJ:
	a2 = R + 48
	cM = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cM + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	goto h
aG:
	m.StepsLeft = b - 1
	Fn7437(m, ap, R, O)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aI
	}
	goto h
aH:
	m.G0 = Q + 16
	goto i
x:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ba
	T = base.B2i32(d == ba)
	goto y
z:
	if T != 0 {
		bs = T
		bt = J
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, _consts[24]))
	C = bb
	U = base.B2i32(bb == 0)
	goto A
B:
	if U != 0 {
		aq = C
		X = U
		goto g
	}
	D = e + 28
	goto C
D:
	m.StepsLeft = b - 1
	c5 = Fn5818(m, C, d, D)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c6 = m.G1
	if c6 == bc {
		l = c
		n = d
		o = C
		p = D
		q = v
		r = A
		s = bc
		goto a
	}
	V = c5
	goto E
F:
	c8 = base.B2i32(V == 0)
	if V == 0 {
		aq = c8
		X = D
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bd = base.B2i32(0 <= W)
	if 0 <= W {
		bC = bd
		y = W
		bD = v
		bE = A
		goto S
	}
	be = bd
	bf = W
	goto G
H:
	if d&3 == 0 {
		w = d
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if da == 0 {
		goto aK
	}
	Y = d + 1
	if Y&3 == 0 {
		w = Y
		goto c
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if db == 0 {
		E = Y
		goto d
	}
	Z = d + 2
	if Z&3 == 0 {
		w = Z
		goto c
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dc == 0 {
		E = Z
		goto d
	}
	bg = 3
	aa = d + bg
	if aa&bg == 0 {
		w = aa
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dd == 0 {
		E = aa
		goto d
	}
	ar = d + 4
	if ar&3 != 0 {
		E = ar
		goto d
	}
	w = ar
c:
	bh = w - 5
	bi = w - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	as = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = as
		goto aL
	}
	bn = bk
	at = as
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	de = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if de != 0 {
		bn = bp
		at = at + bo
		goto aM
	}
	E = bp
d:
	au = E - d
aN:
	bq = base.B2i32(uint32(au) <= 63)
	if uint32(au) <= 63 {
		bv = bq
		bw = X
		goto L
	}
	br = bq
	goto I
aK:
	au = 0
	goto aN
K:
	bu = -1
	h = bu
	f = bu
	H = v
	i = 0
	goto b
M:
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	bx = av + 1
	if 256 < bx {
		goto aO
	}
	x = bx
aP:
	by = base.B2i32(x < 0)
	if x < 0 {
		bS = by
		aF = x
		bT = av
		bU = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = x
	aw = by
	ax = x
	ab = av
	ac = 0
	goto N
aO:
	x = -2
	goto aP
O:
	m.StepsLeft = b - 1
	di = Fn1928(m, 18641356, ab, d, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		l = c
		n = d
		o = aw
		p = ax
		q = ab
		r = ac
		s = 2
		goto a
	}
	k = di
	goto P
Q:
	bz = base.B2i32(k < 0)
	if k < 0 {
		h = k
		f = k
		H = bz
		i = ac
		goto b
	}
	bA = k
	bB = bz
	goto R
T:
	bF = -1
	F = 0
	dm = base.B2i32(c == F)
	if c == F {
		h = bF
		f = y
		H = dm
		i = F
		goto b
	}
	if c&3 == 0 {
		z = c
		goto e
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dn == 0 {
		goto aQ
	}
	ad = c + 1
	if ad&3 == 0 {
		z = ad
		goto e
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if do == 0 {
		G = ad
		goto f
	}
	ae = c + 2
	if ae&3 == 0 {
		z = ae
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dp == 0 {
		G = ae
		goto f
	}
	bG = 3
	af = c + bG
	if af&bG == 0 {
		z = af
		goto e
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dq == 0 {
		G = af
		goto f
	}
	ay = c + 4
	if ay&3 != 0 {
		G = ay
		goto f
	}
	z = ay
e:
	bH = z - 5
	bI = z - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	az = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = az
		goto aR
	}
	bN = bK
	aA = az
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if dr != 0 {
		bN = bP
		aA = aA + bO
		goto aS
	}
	G = bP
f:
	aB = G - c
aT:
	bQ = base.B2i32(63 < uint32(aB))
	if 63 < uint32(aB) {
		h = bF
		f = y
		H = bQ
		i = F
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = ds
	aC = bQ
	aD = F
	goto U
aQ:
	aB = 0
	goto aT
V:
	m.StepsLeft = b - 1
	du = Fn5826(m, ag, c, y)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		l = c
		n = d
		o = ag
		p = y
		q = aC
		r = aD
		s = 3
		goto a
	}
	aE = du
	goto W
X:
	bR = aD
	goto Y
aa:
	bV = bS
	goto ab
ac:
	dz = *(*int32)(unsafe.Add(a, _consts[21]))
	if dz == 0 {
		goto aU
	}
aV:
	I = h + 3
	goto ad
aU:
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	dA = *(*int32)(unsafe.Add(a, uint32(ah+184)))
	dB = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	if dA == dB {
	}
	aG = ah + 48
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	bW = dC - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bW
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dD == 0 {
		goto aW
	}
aX:
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(ah+44))) = 0
	goto aX
ae:
	switch I {
	case 0:
		aK = d
		aL = f
		goto am
	case 1:
		b0 = c
		b1 = d
		b2 = f
		goto as
	default:
	}
	ai = base.B2i32(i == 0)
	goto af
ag:
	if ai != 0 {
		bY = ai
		bZ = f
		goto ak
	}
	bX = 0
	if f < bX {
		aH = f
		aI = bX
		goto l
	}
	aj = f & 16777215
	dG = *(*int32)(unsafe.Add(a, _consts[25]))
	if dG <= aj {
		aH = aj
		aI = 0
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[26])))
	aH = aj
	aI = dH
l:
	ak = aI
	aJ = aH
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1929(m, c, ak)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		l = c
		n = ak
		o = h
		p = aJ
		q = I
		r = i
		s = 4
		goto a
	}
	goto aj
al:
	m.G0 = e + 32
	m.StepsLeft = b
	return
an:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
	dM = *(*int32)(unsafe.Add(a, _consts[3]))
	al = e + 16
	am = dM
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16879400, al)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		l = al
		n = am
		o = h
		p = aL
		q = I
		r = i
		s = 5
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = 256
	dR = *(*int32)(unsafe.Add(a, _consts[23]))
	aM = dR
	goto au
av:
	m.StepsLeft = b - 1
	Fn2345(m, aM, 16939446, e)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		l = aM
		n = b1
		o = h
		p = b2
		q = I
		r = i
		s = 6
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, am, e, x int32
	var y, an, W, a7, a8, a9, ba, bb, bc, bd, g, be, bf, ao, D, h int32
	var bg, bh, bi, ap, X, bj, bk, bl, bm, bn, E, bo, bp, bq, br, i int32
	var F, aq, Y, bs, bt, bu, bv, bw, bx, by, Z, bz, bA, G, bB, ar int32
	var bC, bD, f, bE, aa, bF, bG, as, bH, bI, at, bJ, au, av, aw, bK int32
	var bL, bM, bN, bO, bP, H, bQ, bR, bS, ab, bT, ax, c, bU, ay, az int32
	var I, s, J, bV, aA, ac, bW, aB, bX, bY, aC, bZ, aD, d, t, b0 int32
	var aE, aF, aG, j, ad, b1, b2, b3, K, b4, b5, L, z, b6, b7, b8 int32
	var b9, ca, cb, N, cc, cd, ce, cf, O, ae, af, ag, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aH, aI, co, cp, aJ, cq, cr, cs, ct, cu, cv, cw int32
	var P, cx, cy, cz, aK, cA, k, cB, aL, ah, cC, cD, cE, A, B, u int32
	var C, cF, aM, Q, R, cG, aN, cH, cI, cJ, cK, cL, S, cM, cN, cO int32
	var cP, aO, T, ai, aj, cQ, cR, cS, cT, cU, cV, cW, aP, cX, cY, aQ int32
	var ak, aR, cZ, c0, aS, al, c1, aT, c2, c3, aU, c4, c5, c6, c7, c8 int32
	var c9, da, U, db, dc, dd, aV, de, v, df, dg, dh, di, l, n, o int32
	var p, q, dj, dk, dl, dm, dn, do, w, dp, dq, dr int32
	V = 0
	aW = m.G1
	if aW == 2 {
		goto j
	}
	am = l0
	e = l1
	x = l2
	y = l3
	an = l4
	W = V
k:
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	g = V
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	D = am
	h = an
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
q:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(g == ap) != 0 {
		goto r
	}
	ax = D
s:
	c = ax
f:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	I = x
	s = y
	J = W
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	ac = I
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	bY = m.G1
	if bY == 0 {
		goto a
	}
	aC = ac
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	d = aC
	t = J
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	j = s
	ad = t
D:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	K = c
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	L = d
	z = ad
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	k = K
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	ah = L
L:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	cE = m.G1
	if cE == 0 {
		goto a
	}
	A = k
	B = ah
	u = j
	C = z
c:
	cF = m.G1
	if cF == 0 {
		goto O
	}
	Q = A
	R = B
P:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	v = Q
R:
	df = m.G1
	if df == 0 {
		goto S
	}
T:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
a:
	di = m.G1
	if di == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	am = a1
	e = a6
	x = a2
	y = a3
	an = a4
	W = a5
	goto k
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = q
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	m.StepsLeft = b
	return 0
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	g = bd
	goto m
n:
	bf = m.G0
	ao = bf - 16
	m.G0 = ao
	D = 2
	h = ao
	goto o
p:
	switch x {
	case 0:
		c = D
		goto f
	case 1:
		goto W
	default:
	}
	goto q
W:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	c = bh
	goto f
r:
	X = 0
	bj = m.G1
	if bj == 2 {
		goto X
	}
	i = x
	F = y
	aq = X
	Y = X
Y:
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	Z = X
aa:
	bz = m.G1
	if bz == 0 {
		goto ab
	}
	G = aq
ac:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(Z == ar) != 0 {
		goto ad
	}
	f = G
ae:
	bE = m.G1
	if bE != 0 {
		goto af
	}
	aa = base.B2i32(i <= 0)
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(Z == 1) != 0 {
		goto aj
	}
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
d:
	bJ = m.G1
	if bJ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bT = m.G1
	if bT == 1 {
		l = D
		n = x
		o = y
		p = W
		q = 0
		goto b
	}
	ax = ab
	goto s
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = bo
	F = br
	aq = bp
	Y = bq
	goto Y
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = av
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	ab = 0
	goto e
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Z = by
	goto aa
ab:
	bA = *(*int32)(unsafe.Add(a, _consts[27]))
	G = bA
	goto ac
ad:
	m.StepsLeft = b - 1
	bC = Fn1414(m, G, i)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		au = G
		av = Y
		aw = 0
		goto g
	}
	f = bC
	goto ae
af:
	aa = Y
	goto ag
ah:
	if aa != 0 {
		goto d
	}
	if F == 0 {
		goto d
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1418(m, f, 0, i, F, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		au = f
		av = aa
		aw = as
		goto g
	}
	goto ak
al:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at&-4161537 | i<<15
	ab = f
	goto e
am:
	ab = f
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	ay = e + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = ay
	s = az
	J = base.B2i32(az != 10)
	goto u
v:
	if J != 0 {
		aC = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	if c == 0 {
		goto a
	}
	aA = c & 3
	if aA != 0 {
		goto a
	}
	ac = aA
	goto w
x:
	m.StepsLeft = b - 1
	Fn2819(m, e, c)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bX = m.G1
	if bX == aB {
		l = c
		n = ac
		o = s
		p = J
		q = aB
		goto b
	}
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = aD
	t = base.B2i32(aD&255 == 14)
	goto B
C:
	if t == 0 {
		goto an
	}
	aG = t
ao:
	j = e + 4
	ad = aG
	goto D
an:
	if d == 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	if d&3 != 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = base.B2i32(aE&31 != 20)
	if aE&31 != 20 {
		A = c
		B = d
		u = s
		C = aF
		goto c
	}
	aG = aF
	goto ao
E:
	m.StepsLeft = b - 1
	b2 = Fn6285(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		l = c
		n = d
		o = j
		p = ad
		q = 2
		goto b
	}
	K = b2
	goto F
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	L = b5
	z = h + 12
	goto H
I:
	b7 = m.G1
	if b7 == 2 {
		goto ap
	}
	O = L
	ae = K
	af = 1
	ag = z
aq:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	aH = 0
as:
	if base.B2i32(cg == 0)|base.B2i32(aH == 0) != 0 {
		goto at
	}
	aJ = O
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cA = m.G1
	if cA == 1 {
		l = K
		n = L
		o = j
		p = z
		q = 3
		goto b
	}
	k = aK
	goto J
ap:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cc
	ae = cd
	af = ce
	ag = cf
	goto aq
aw:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aI
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ag
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aK = 0
	goto h
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aH = cn
	goto as
at:
	aI = 0
	m.StepsLeft = b - 1
	co = Fn7002(m, O, ae, af, ag, aI)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aw
	}
	aJ = co
	goto au
av:
	aK = aJ
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k == 0 {
		goto a
	}
	aL = k & 3
	if aL != 0 {
		goto a
	}
	ah = aL
	goto L
M:
	m.StepsLeft = b - 1
	Fn2819(m, e, k)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		l = k
		n = ah
		o = j
		p = z
		q = 4
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	aM = 4
	Q = h + aM
	R = e + aM
	goto P
Q:
	aN = 2
	cH = m.G1
	if cH == aN {
		goto ax
	}
	aO = V
	T = aN
	ai = Q
	aj = u
ay:
	cQ = m.G1
	if cQ == 2 {
		goto az
	}
	aP = 0
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	al = aO
aC:
	c1 = m.G1
	aT = 0
	if base.B2i32(c1 == aT)|base.B2i32(aP == aT) != 0 {
		goto aD
	}
	aU = T
aE:
	c4 = m.G1
	if c4 == 0 {
		aV = aU
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		l = Q
		n = R
		o = u
		p = C
		q = 5
		goto b
	}
	v = aV
	goto R
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aO = cP
	T = cM
	ai = cN
	aj = cO
	goto ay
aF:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	aV = 0
	goto i
az:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aP = cW
	goto aA
aB:
	cY = m.G0
	aQ = 16
	ak = cY - aQ
	m.G0 = ak
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aR
	cZ = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	c0 = Fn6940(m, cZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aQ
	if c0 != 0 {
		goto aG
	}
	aS = 1
aH:
	al = aS
	goto aC
aG:
	aS = 4
	goto aH
aD:
	m.StepsLeft = b - 1
	c2 = Fn7127(m, T, ai, aj, al)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aF
	}
	aU = c2
	goto aE
S:
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	if v == 0 {
		goto a
	}
	if v&3 != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn2819(m, e, v)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		l = v
		n = R
		o = u
		p = C
		q = 6
		goto b
	}
	goto a
V:
	m.G0 = h + 16
	m.StepsLeft = b
	return 2
}
func Fn2178(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bQ, bR, bS, bT, bU, u, bV, bW, bX, bY, bZ, b0, b1, c, a8 int32
	var G, v, H, I, w, b2, b3, b4, b5, b6, b7, b8, h, b9, y, ca int32
	var cb, a9, ba, aw, J, K, cc, L, bb, ax, ay, az, cd, bc, ce, cf int32
	var bd, be, cg, X, ch, z, bf, d, aA, i, e, f, Y, ci, cj, aB int32
	var g, ck, bg, cl, cm, Z, cn, bh, co, bi, cp, bj, bk, aa, aC, aD int32
	var cq, cr, cs, ct, cu, cv, cw, cx, aE, cy, cz, cA, cB, cC, cD, cE int32
	var bl, cF, bm, bn, cG, aF, cH, bo, cI, cJ, cK, cL, cM, cN, cO, bp int32
	var cP, cQ, cR, cS, cT, bq, cU, cV, j, aG, aH, cW, cX, br, bs, aI int32
	var A, B, cY, ab, aJ, aK, cZ, c0, c1, ac, c2, c3, ad, ae, c4, bt int32
	var aL, c5, c6, c7, c8, c9, af, da, db, dc, dd, N, O, bu, bv, de int32
	var df, dg, dh, di, dj, dk, ag, dl, dm, bw, dn, do, ah, C, dp, ai int32
	var D, dq, dr, ds, E, aj, ak, dt, P, du, bx, al, dv, dw, aM, dx int32
	var by, aN, dy, am, dz, dA, bz, dB, bA, bB, bC, dC, aO, an, aP, dD int32
	var dE, dF, aQ, aR, aS, aT, dG, dH, dI, dJ, dK, dL, ao, dM, dN, dO int32
	var dP, aU, bD, bE, bF, bG, dQ, bH, ap, aq, Q, ar, as, at, dR, F int32
	var R, S, T, U, V, W, dS, dT, dU, bI, aV, aW, aX, aY, aZ, a0 int32
	var dV, dW, au, dX, dY, dZ, av, a1, a2, a3, a4, a5, a6, d0, d1, d2 int32
	var bJ, bK, bL, bM, bN, bO, bP, d3, d4, a7, d5, d6, d7, k, l, n int32
	var o, p, q, r, s, d8, d9, ea, eb, ec, ed, x, ee, ef, eg int32
	t = 0
	bQ = m.G1
	if bQ == 2 {
		goto g
	}
	c = l0
	a8 = t
	G = t
	v = t
	H = t
	I = t
	w = t
h:
	b2 = m.G1
	if b2 == 2 {
		goto i
	}
	h = t
j:
	b9 = m.G1
	if b9 != 0 {
		goto k
	}
	y = base.B2i32(c == 0)
l:
	ca = m.G1
	if ca == 0 {
		goto m
	}
	aw = y
	J = G
	K = H
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	ay = aw
	az = I
p:
	cd = m.G1
	bc = 0
	if base.B2i32(cd == bc)|base.B2i32(h == bc) != 0 {
		goto q
	}
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	bd = ay
	be = az
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	d = bd
	aA = J
	i = v
	e = K
	f = be
	Y = w
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aB = aA
	g = Y
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	Z = aB
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	aa = c
	aC = d
	aD = Z
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	j = aa
	aG = aC
	aH = aD
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	aI = aG
	A = aH
	B = e
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	aK = aI
J:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	ac = aK
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	ae = f
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
R:
	aU = j
	bD = ac
	bE = A
	bF = B
	bG = ae
S:
	dQ = m.G1
	if dQ != 0 {
		goto T
	}
	bH = aU
U:
	ap = aU
	aq = bD
	Q = bH
	ar = bF
	as = bG
	at = g
b:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	F = ap
	R = aq
	S = Q
	T = i
	U = ar
	V = as
	W = at
c:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	dU = m.G1
	if dU == 0 {
		goto Y
	}
	bI = F
	aV = R
	aW = S
	aX = T
	aY = U
	aZ = V
	a0 = W
Z:
	dV = m.G1
	if dV == 0 {
		goto aa
	}
	au = bI
ab:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
ad:
	dZ = m.G1
	if dZ == 0 {
		goto ae
	}
	av = au
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
af:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if d2 == 0 {
		goto ai
	}
	bJ = av
	bK = a1
	bL = a2
	bM = a3
	bN = a4
	bO = a5
	bP = a6
aj:
	d3 = m.G1
	if d3 == 0 {
		goto ak
	}
	a7 = bJ
al:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 7) != 0 {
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
g:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 28
	bU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	c = bV
	a8 = bW
	G = bX
	v = b1
	H = bY
	I = bZ
	w = b0
	goto h
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = s
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 28
	m.StepsLeft = b
	return 0
i:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	h = b8
	goto j
k:
	y = a8
	goto l
m:
	if y != 0 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	if c&3 != 0 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ba = a9 & -2
	aw = ba
	J = a9
	K = ba
	goto n
o:
	L = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.B2i32(L == 17888916)
	if L == 17888916 {
		bd = L
		be = bb
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ax != 0 {
		L = ax
		goto ap
	}
	ay = ax
	az = bb
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, K, 17888916)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = c
		l = ay
		n = J
		o = v
		p = K
		q = az
		r = w
		s = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = c + 20
	if J&1 == 0 {
		goto aq
	}
	z = X
ar:
	if z == 0 {
		bI = c
		aV = z
		aW = J
		aX = v
		aY = K
		aZ = X
		a0 = w
		goto Z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[28]))))
	d = z
	aA = 0
	i = bf & 16
	e = bf
	f = X
	Y = z + 49380
	goto v
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	z = ch
	goto ar
w:
	if i != 0 {
		ap = c
		aq = d
		Q = aA
		ar = e
		as = f
		at = Y
		goto b
	}
	cj = e | 16
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cj)
	aB = c
	g = e & 3
	goto x
y:
	switch g {
	case 0:
		goto as
	default:
	case 3:
		ap = c
		aq = d
		Q = aB
		ar = e
		as = f
		at = g
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+24)))
	Z = base.B2i32(cm != d)
	goto z
as:
	bg = e | 19
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = uint8(bg)
	aU = c
	bD = d
	bE = bg
	bF = e
	bG = f
	goto S
A:
	if Z != 0 {
		j = c
		aG = d
		aH = Z
		goto F
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	co = base.B2i32(bh&16 == 0)
	if bh&16 == 0 {
		ap = co
		aq = d
		Q = c
		ar = e
		as = f
		at = g
		goto b
	}
	bi = 76
	cp = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(cp+24)))
	bk = bj + bi
	*(*int32)(unsafe.Add(a, uint32(bk))) = 5
	aa = bj
	aC = bk
	aD = c
	goto B
C:
	cr = m.G1
	if cr == 2 {
		goto at
	}
	aE = aa
au:
	cy = m.G1
	if cy == 2 {
		goto av
	}
	bl = 0
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	aF = aE
ay:
	cH = m.G1
	bo = 0
	if base.B2i32(cH == bo)|base.B2i32(bl == bo) != 0 {
		goto az
	}
aA:
	cJ = m.G1
	if cJ == 0 {
		goto aB
	}
aC:
	bq = 1
	cU = m.G1
	if cU == bq {
		k = aa
		l = aC
		n = aD
		o = i
		p = e
		q = f
		r = g
		s = bq
		goto a
	}
	goto D
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aE = cx
	goto au
aD:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + bp
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aF
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + bp
	goto aC
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bl = cE
	goto aw
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(bm+16))) = bn
	cG = *(*int32)(unsafe.Add(a, uint32(bm+bn)))
	aF = cG
	goto ay
az:
	m.StepsLeft = b - 1
	Fn8012(m, aF)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if cX&31 != 12 {
		av = j
		a1 = aG
		a2 = aH
		a3 = i
		a4 = e
		a5 = f
		a6 = g
		goto af
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bs = br & -2
	aI = bs
	A = br
	B = bs
	goto H
I:
	ab = aI
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17888916 {
		ac = ab
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aJ != 0 {
		ab = aJ
		goto aE
	}
	aK = aJ
	goto J
K:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17888916)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = j
		l = aK
		n = A
		o = i
		p = B
		q = f
		r = g
		s = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if A&1 == 0 {
		goto aF
	}
	ad = f
aG:
	if ad == 0 {
		bJ = j
		bK = ac
		bL = A
		bM = i
		bN = B
		bO = ad
		bP = g
		goto aj
	}
	ae = ad
	goto P
aF:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = c3
	goto aG
Q:
	bt = 2
	aL = 0
	c5 = m.G1
	if c5 == bt {
		goto aH
	}
	N = ae
	O = bt
	bu = aL
	bv = aL
aI:
	de = m.G1
	if de == 2 {
		goto aJ
	}
	ag = aL
aK:
	dl = m.G1
	if dl == 0 {
		goto aL
	}
	ah = bu
	C = bv
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	E = N
	aj = O
	ak = ah
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	P = aj
aQ:
	du = m.G1
	bx = 0
	if base.B2i32(du == bx)|base.B2i32(ag == bx) != 0 {
		goto aR
	}
	aM = ak
aS:
	dx = m.G1
	if dx == 0 {
		bB = P
		bC = aM
		goto aT
	}
	by = P
	aN = aM
aU:
	dy = m.G1
	if dy != 0 {
		goto aV
	}
	am = C + 12
aW:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ag == 1) != 0 {
		goto aX
	}
	bA = aN
aY:
	bB = am
	bC = bA
aT:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
	aO = E
	an = bB
	aP = bC
e:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ag == 2) != 0 {
		goto a0
	}
a1:
	dF = m.G1
	if dF == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dP = m.G1
	if dP == 1 {
		k = j
		l = ac
		n = A
		o = i
		p = B
		q = ae
		r = g
		s = 3
		goto a
	}
	goto R
aH:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(af)))
	db = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	N = da
	O = dd
	bu = db
	bv = dc
	goto aI
d:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aT
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	goto f
aJ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ag = dk
	goto aK
aL:
	dm = m.G0
	bw = dm - 16
	m.G0 = bw
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*int32)(unsafe.Add(a, uint32(dn+24)))
	ah = base.B2i32(do == N)
	C = bw
	goto aM
aN:
	if ah != 0 {
		aO = N
		an = O
		aP = ah
		goto e
	}
	ai = N
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(C)+12)) = O
		ds = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[28]))))
		E = ai
		aj = base.B2i32(ds&7 != 2)
		ak = D
		goto aO
	}
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+24)))
	if D != dr {
		ai = D
		goto a3
	}
	aO = D
	an = O
	aP = D
	goto e
aP:
	if aj != 0 {
		by = aj
		aN = ak
		goto aU
	}
	P = C + 12
	goto aQ
aR:
	al = 0
	m.StepsLeft = b - 1
	dv = Fn2153(m, E, -1, P, al, al, al)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aQ = E
		aR = P
		aS = ak
		aT = al
		goto d
	}
	aM = dv
	goto aS
aV:
	am = by
	goto aW
aX:
	m.StepsLeft = b - 1
	dA = Fn2164(m, E, -1, am, 0)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dB = m.G1
	if dB == bz {
		aQ = E
		aR = am
		aS = aN
		aT = bz
		goto d
	}
	bA = dA
	goto aY
aZ:
	m.G0 = C + 16
	goto f
a0:
	m.StepsLeft = b - 1
	Fn2474(m, an)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aQ = aO
		aR = an
		aS = aP
		aT = 2
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bH = bE
	goto U
V:
	m.StepsLeft = b
	return Q
W:
	m.StepsLeft = b - 1
	Fn2372(m, F, 16820554)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		k = F
		l = R
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dW = *(*int32)(unsafe.Add(a, _consts[30]))
	au = dW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		k = au
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn2372(m, av, 16820554)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		k = av
		l = a1
		n = a2
		o = a3
		p = a4
		q = a5
		r = a6
		s = 6
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d4 = *(*int32)(unsafe.Add(a, _consts[30]))
	a7 = d4
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, a7, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = a7
		l = bK
		n = bL
		o = bM
		p = bN
		q = bO
		r = bP
		s = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a3, a4, a5, a6, a7, s, a8, a9, ba, bb, bc, d, af, c, t int32
	var av, bd, be, bf, bg, bh, bi, bj, u, bk, h, bl, bm, aw, ax, ay int32
	var i, j, bn, ag, az, bo, aA, bp, bq, br, aB, bs, G, H, bt, bu int32
	var bv, bw, bx, by, k, bz, bA, bB, bC, bD, bE, aC, I, g, aD, aE int32
	var J, bF, bG, bH, bI, bJ, bK, bL, v, bM, bN, ah, e, l, w, bO int32
	var aF, ai, bP, bQ, n, bR, aj, bS, bT, o, bU, aG, bV, p, bW, bX int32
	var bY, bZ, b0, x, b1, b2, b3, b4, b5, aH, aI, aJ, ak, K, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, aK, cf, cg, y, N, O, ch, aL int32
	var ci, aM, cj, ck, al, cl, P, cm, aN, Q, cn, co, aO, cp, z, cq int32
	var aP, aQ, am, an, cr, cs, ct, aR, cu, aS, cv, ao, ap, aq, ar, cw int32
	var cx, cy, cz, cA, cB, A, cC, cD, cE, aT, aU, cF, as, cG, B, cH int32
	var R, cI, aV, cJ, cK, S, cL, cM, cN, cO, cP, aW, cQ, T, cR, U int32
	var V, W, X, Y, Z, cS, cT, cU, cV, cW, cX, q, cY, cZ, c0, aX int32
	var aY, c1, at, c2, C, r, D, E, c3, c4, c5, aZ, a0, a1, a2, c6 int32
	var c7, au, c8, c9, da, aa, ab, ac, ad, ae, db, dc, dd, de, df, dg int32
	var F, dh, di, dj int32
	f = 0
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	d = l0
	af = l1
	c = l2
	t = f
	av = f
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	u = f
k:
	bk = m.G1
	if bk != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	ay = f
	i = t
	j = h
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
q:
	bo = m.G1
	aA = 0
	if base.B2i32(bo == aA)|base.B2i32(u == aA) != 0 {
		goto r
	}
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	H = c
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
	at = d
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
	C = at
	r = H
	D = i
	E = j
c:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(u == 2) != 0 {
		goto A
	}
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	aZ = C
	a0 = r
	a1 = D
	a2 = E
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	au = aZ
F:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(u == 3) != 0 {
		goto G
	}
H:
	da = m.G1
	if da == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d = a8
	af = a9
	c = ba
	t = bc
	av = bb
	goto i
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ae
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ac
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	u = bj
	goto k
l:
	h = av
	goto m
n:
	if h != 0 {
		C = d
		r = c
		D = t
		E = h
		goto c
	}
	if c&3 != 0 {
		C = d
		r = c
		D = t
		E = h
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		C = d
		r = c
		D = t
		E = h
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	ay = ax
	i = aw
	j = ax
	goto o
p:
	ag = ay
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 17888916 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if az != 0 {
		ag = az
		goto J
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, j, 17888916)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aa = d
		ab = c
		ac = i
		ad = j
		ae = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aB = c + 20
	if i&1 == 0 {
		goto K
	}
	G = aB
L:
	if G == 0 {
		aZ = d
		a0 = G
		a1 = i
		a2 = j
		goto D
	}
	H = G + 48
	goto w
K:
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = bs
	goto L
x:
	bu = m.G1
	if bu == 2 {
		goto M
	}
	aC = f
	I = d
	g = H
	aD = f
	aE = f
	J = af
N:
	bF = m.G1
	if bF == 2 {
		goto O
	}
	v = f
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	e = aC
	l = aD
	w = aE
R:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(v == aF) != 0 {
		goto S
	}
	n = J
T:
	bR = m.G1
	if bR != 0 {
		goto U
	}
	aj = base.B2i32(n < 0)
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	o = aj
X:
	bU = m.G1
	if o != 0 {
		goto Y
	}
	aG = 1
Z:
	if aG != 0 {
		goto aa
	}
	B = l
ab:
	cH = m.G1
	if cH != 0 {
		goto ac
	}
	R = e + 4
ad:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 2) != 0 {
		goto ae
	}
	S = g
af:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
ah:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(v == 3) != 0 {
		goto ai
	}
	aW = B
aj:
	cQ = m.G1
	if cQ == 0 {
		goto ak
	}
al:
	T = aW
d:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = 1
	c1 = m.G1
	if c1 == aY {
		aa = d
		ab = H
		ac = i
		ad = j
		ae = aY
		goto a
	}
	at = aX
	goto y
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = bA
	I = bz
	g = bE
	aD = bC
	aE = bB
	J = bD
	goto N
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = Z
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = W
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 24
	aX = 0
	goto f
O:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	v = bL
	goto P
Q:
	bN = m.G0
	ah = bN - 16
	m.G0 = ah
	e = ah
	l = 2
	w = ah + 12
	goto R
S:
	ai = 0
	m.StepsLeft = b - 1
	bP = Fn7410(m, g, I, J, ai, ai, w)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		U = I
		V = g
		W = l
		X = w
		Y = J
		Z = ai
		goto b
	}
	n = bP
	goto T
U:
	aj = I
	goto V
W:
	if aj != 0 {
		T = l
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = bT
	goto X
Y:
	aG = bU
	goto Z
aa:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(v == 1) != 0 {
		goto an
	}
	as = l
ao:
	cG = m.G1
	if cG == 0 {
		T = as
		goto d
	}
	B = as
	goto ab
an:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto ap
	}
	aH = p
	aI = p
	aJ = p
	ak = p
	K = p
aq:
	b6 = m.G1
	if b6 == 2 {
		goto ar
	}
	L = p
as:
	cd = m.G1
	if cd == 0 {
		goto at
	}
	y = aH
	N = aI
	O = aJ
au:
	ch = m.G1
	if N != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
	P = y
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	Q = N
aA:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto aB
	}
	z = P
aC:
	cq = m.G1
	if cq == 0 {
		goto aD
	}
	am = Q
	an = K
aE:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(L == 2) != 0 {
		goto aF
	}
	aR = ak
aG:
	cu = m.G1
	if cu == 0 {
		goto aH
	}
aI:
	aS = z
aJ:
	cv = m.G1
	if cv == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = 1
	cF = m.G1
	if cF == aU {
		U = o
		V = g
		W = l
		X = w
		Y = n
		Z = aU
		goto b
	}
	as = aT
	goto ao
ap:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aH = b1
	aI = b2
	aJ = b3
	ak = b5
	K = b4
	goto aq
e:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ar
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ak
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	aT = 0
	goto g
ar:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto as
at:
	ce = m.G0
	aK = ce - 16
	m.G0 = aK
	cf = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	cg = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cf
	N = base.B2i32(cg == 0)
	O = aK
	goto au
av:
	aL = ch
	goto aw
ax:
	ci = m.G1
	aM = 0
	if base.B2i32(ci == aM)|base.B2i32(L == aM) != 0 {
		goto aL
	}
	al = y
aM:
	cl = m.G1
	if cl == 0 {
		aS = al
		goto aJ
	}
	P = al
	goto ay
aL:
	m.StepsLeft = b - 1
	cj = Fn2815(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		ao = y
		ap = N
		aq = K
		ar = 0
		goto e
	}
	al = cj
	goto aM
az:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	Q = aN
	goto aA
aB:
	m.StepsLeft = b - 1
	co = Fn2814(m, Q, P, 7, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cp = m.G1
	if cp == aO {
		ao = P
		ap = Q
		aq = K
		ar = aO
		goto e
	}
	z = co
	goto aC
aD:
	aP = z + 20
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = z + 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 0
	am = aP
	an = aQ
	goto aE
aF:
	m.StepsLeft = b - 1
	cs = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ao = z
		ap = am
		aq = an
		ar = 2
		goto e
	}
	aR = cs
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = aR
	goto aI
aK:
	m.G0 = O + 16
	aT = aS
	goto g
ac:
	R = w
	goto ad
ae:
	aV = 0
	m.StepsLeft = b - 1
	cJ = Fn7403(m, g, n, o, R, aV, aV)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		U = o
		V = g
		W = B
		X = R
		Y = n
		Z = 2
		goto b
	}
	S = cJ
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cM != 0 {
		T = B
		goto d
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	cO = Fn7408(m, S)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		U = o
		V = S
		W = B
		X = R
		Y = n
		Z = 3
		goto b
	}
	aW = cO
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	goto al
am:
	m.G0 = e + 16
	aX = T
	goto f
z:
	m.StepsLeft = b
	return at
A:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16820554)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aa = C
		ab = r
		ac = D
		ad = E
		ae = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c7 = *(*int32)(unsafe.Add(a, _consts[30]))
	au = c7
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aa = au
		ab = a0
		ac = a1
		ad = a2
		ae = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bH, bI, bJ, bK, bL, f, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var e, P, a2, Q, R, a3, l, i, j, bV, bW, bX, bY, bZ, b0, b1 int32
	var n, b2, b3, a4, v, S, b4, b5, a5, a6, ab, aH, w, b6, T, b7 int32
	var a7, aI, aJ, aK, b8, a8, b9, ca, ac, ad, cb, a9, cc, aL, ae, U int32
	var cd, x, ba, bb, bc, bd, be, bf, y, o, z, bg, bh, p, q, A int32
	var ce, bi, cf, cg, bj, ch, af, ag, ci, aM, cj, ck, cl, cm, cn, ah int32
	var co, cp, cq, cr, ai, aN, aO, aP, cs, ct, cu, cv, cw, cx, cy, cz int32
	var bk, bl, cA, cB, bm, cC, cD, cE, cF, cG, cH, cI, aj, cJ, cK, cL int32
	var bn, bo, cM, ak, cN, al, d, am, cO, bp, bq, br, aQ, cP, bs, cQ int32
	var cR, cS, cT, cU, aR, cV, cW, c, bt, cX, cY, cZ, c0, c1, c2, c3 int32
	var B, c4, aS, c5, c6, bu, bv, aT, c7, bw, c8, c9, bx, da, db, C int32
	var dc, dd, by, de, df, dg, dh, di, dj, dk, dl, dm, bz, dn, do, bA int32
	var dp, V, W, dq, dr, ds, dt, du, dv, aU, dw, dx, dy, dz, dA, bB int32
	var X, dB, bC, an, dC, bD, ao, ap, aq, dD, bE, dE, dF, aV, dG, aW int32
	var ar, as, at, au, av, aw, ax, dH, dI, ay, dJ, dK, dL, Y, Z, az int32
	var aA, aB, aC, aD, aE, dM, dN, dO, r, dP, D, E, F, G, H, I int32
	var J, K, L, dQ, dR, dS, dT, dU, dV, g, dW, dX, dY int32
	var dZ, k, s, d0, t, d1, d2, aX, aY, d3, aZ, a0, bF, d4, aa, N float64
	var a1, bG, u, aF, aG, O float64
	h = 0
	bH = m.G1
	if bH == 2 {
		goto j
	}
	e = l0
	P = h
	a2 = h
	Q = h
	R = h
	a3 = h
	l = h
	i = h
	j = h
	k = float64(0)
k:
	bV = m.G1
	if bV == 2 {
		goto l
	}
	n = h
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	v = a2
	S = a3
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	ab = v
	aH = Q
	w = R
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aJ = P
	aK = aH
s:
	b8 = m.G1
	a8 = 0
	if base.B2i32(b8 == a8)|base.B2i32(n == a8) != 0 {
		goto t
	}
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	ac = aJ
	ad = aK
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	ae = e
	U = ab
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	bc = ae
	bd = U
	be = ad
	bf = w
	y = l
	o = i
	z = j
A:
	bg = bc
	bh = ac
	p = bd
	q = be
	A = bf
	s = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto C
	}
	af = bg
	ag = bh
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
	ak = af
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	d = ak
	am = ag
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	aQ = am
J:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
	a1 = s
L:
	dA = m.G1
	if dA == 0 {
		goto M
	}
	X = aQ
	u = a1
e:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	ao = X
	ap = q
	aq = A
O:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	aV = p
Q:
	dG = m.G1
	if dG == 0 {
		bg = d
		bh = ao
		p = aV
		q = ap
		A = aq
		s = u
		goto B
	}
	aW = d
	ar = ao
	as = aV
	at = ap
	au = aq
	av = y
	aw = o
	ax = z
	aF = u
g:
	dH = m.G1
	if dH == 0 {
		goto R
	}
	ay = aW
S:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(n == 4) != 0 {
		goto T
	}
U:
	dL = m.G1
	if dL == 0 {
		goto V
	}
	Y = ay
	Z = ar
	az = as
	aA = at
	aB = au
	aC = av
	aD = aw
	aE = ax
	aG = aF
f:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(n == 5) != 0 {
		goto W
	}
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	r = Z
a:
	dP = m.G1
	if dP == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 44
	bL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dZ = *(*float64)(unsafe.Add(a, uint32(f)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = bM
	P = bT
	a2 = bU
	Q = bN
	R = bO
	a3 = bP
	l = bQ
	i = bR
	j = bS
	k = dZ
	goto k
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = L
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = K
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 44
	m.StepsLeft = b
	return 0
l:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto m
n:
	b3 = m.G0
	a4 = b3 - 16
	m.G0 = a4
	v = base.B2i32(e == 0)
	S = a4
	goto o
p:
	if v != 0 {
		Y = e
		Z = P
		az = v
		aA = Q
		aB = R
		aC = l
		aD = i
		aE = j
		aG = k
		goto f
	}
	if e&3 != 0 {
		Y = e
		Z = P
		az = v
		aA = Q
		aB = R
		aC = l
		aD = i
		aE = j
		aG = k
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5&31 != 12 {
		Y = e
		Z = P
		az = v
		aA = Q
		aB = R
		aC = l
		aD = i
		aE = j
		aG = k
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a6 = a5 & -2
	ab = a6
	aH = a6
	w = a5
	goto q
r:
	T = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = base.B2i32(T == 17889748)
	if T == 17889748 {
		ac = b7
		ad = T
		goto w
	}
	a7 = T + 52
	aI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aI != 0 {
		T = aI
		goto aa
	}
	aJ = a7
	aK = aI
	goto s
t:
	m.StepsLeft = b - 1
	Fn2371(m, ab, 17889748)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		D = e
		E = aJ
		F = ab
		G = aK
		H = w
		I = l
		J = i
		K = j
		O = k
		L = 0
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a9 = e + 20
	if w&1 == 0 {
		goto ab
	}
	aL = a9
ac:
	ae = aL
	U = base.B2i32(aL == 0)
	goto y
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	aL = cc
	goto ac
z:
	if U != 0 {
		aW = ae
		ar = ac
		as = U
		at = ad
		au = w
		av = l
		aw = i
		ax = j
		aF = k
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = base.B2i32(x == 10)
	if x == 10 {
		aW = ba
		ar = ac
		as = U
		at = ad
		au = w
		av = x
		aw = i
		ax = j
		aF = k
		goto g
	}
	bb = 0
	bc = ba
	bd = 1
	be = bb
	bf = bb
	y = x
	o = x + 12
	z = x + 20
	goto A
C:
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if bi&8192 == 0 {
		goto ad
	}
	if uint32(q) < uint32(int32(uint32(bi)>>15)&127) {
		bj = o
		goto h
	}
ae:
	r = p
	goto a
h:
	ch = *(*int32)(unsafe.Add(a, uint32(bj+A)))
	af = ch
	ag = 2
	goto D
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if cf <= q {
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = cg
	goto h
E:
	aM = 0
	cj = m.G1
	if cj == 2 {
		goto af
	}
	ai = af
	aN = 3121
	aO = aM
	aP = aM
ag:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto ah
	}
	bk = aM
ai:
	if base.B2i32(cs == 0)|base.B2i32(bk == 0) != 0 {
		goto aj
	}
	bm = ai
ak:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = 1
	cM = m.G1
	if cM == bo {
		D = af
		E = ag
		F = p
		G = q
		H = A
		I = y
		J = o
		K = z
		O = s
		L = bo
		goto b
	}
	ak = bn
	goto F
af:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = co
	aN = cp
	aO = cq
	aP = cr
	goto ag
am:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bl
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	bn = 0
	goto i
ah:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	bk = cz
	goto ai
aj:
	bl = 0
	m.StepsLeft = b - 1
	cA = Fn6990(m, ai, aN, aO, aP, 10, bl)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto am
	}
	bm = cA
	goto ak
al:
	bn = bm
	goto i
G:
	if ak == 10 {
		goto an
	}
	al = ak
ao:
	if al == 2 {
		r = ag
		goto a
	}
	d = al
	am = base.B2i32(al == 0)
	goto H
an:
	al = 2
	goto ao
I:
	if am != 0 {
		X = am
		u = s
		goto e
	}
	bp = d & 3
	if bp != 0 {
		X = bp
		u = s
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = base.B2i32(bq&31 != 4)
	if bq&31 != 4 {
		X = br
		u = s
		goto e
	}
	aQ = br
	goto J
K:
	bs = 0
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	c = d
	bt = bs
	t = float64(0)
aq:
	cX = m.G1
	if cX == 2 {
		goto ar
	}
	B = bs
as:
	c4 = m.G1
	if c4 != 0 {
		goto at
	}
	aS = base.B2i32(c == 0)
au:
	c5 = m.G1
	if c5 == 0 {
		goto av
	}
	aT = aS
aw:
	c7 = m.G1
	bw = 0
	if base.B2i32(c7 == bw)|base.B2i32(B == bw) != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
	bx = aT
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	C = bx
aC:
	dc = m.G1
	if dc == 0 {
		goto aD
	}
aE:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(B == 1) != 0 {
		goto aF
	}
	aX = t
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	aY = aX
aI:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(B == 2) != 0 {
		goto aJ
	}
	aZ = aY
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	a0 = aZ
aM:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(B == 3) != 0 {
		goto aN
	}
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	bF = a0
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(B == 4) != 0 {
		goto aR
	}
	bA = c
aS:
	dp = m.G1
	if dp == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		D = d
		E = aQ
		F = p
		G = q
		H = A
		I = y
		J = o
		K = z
		O = s
		L = 2
		goto b
	}
	a1 = N
	goto L
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	cW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	d0 = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	c = cV
	bt = cW
	t = d0
	goto aq
d:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = W
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = c
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = V
	*(*float64)(unsafe.Add(a, uint32(aU)+8)) = aa
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	N = float64(0)
	goto c
ar:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	B = c3
	goto as
at:
	aS = bt
	goto au
av:
	if aS == 0 {
		goto aU
	}
aV:
	bu = 0
	bv = base.B2i32(c&1 == bu)
	if bv == bu {
		goto aW
	}
	aT = bv
	goto aw
aU:
	c6 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		bx = c6
		goto aA
	}
	goto aV
aW:
	N = base.F64_convert_i32_s(c >> 1)
	goto c
ax:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		V = aT
		aa = t
		W = 0
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	C = db&31 - 4
	goto aC
aD:
	switch C {
	case 0:
		goto aX
	case 1:
		a0 = t
		goto aM
	default:
		bF = t
		goto aQ
	case 6:
	case 11:
		aY = t
		goto aI
	}
	goto aE
aX:
	d1 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	N = d1
	goto c
aF:
	m.StepsLeft = b - 1
	d2 = Fn1650(m, c)
	a = m.M
	b = m.StepsLeft
	by = 1
	de = m.G1
	if de == by {
		V = C
		aa = t
		W = by
		goto d
	}
	aX = d2
	goto aG
aH:
	N = aX
	goto c
aJ:
	m.StepsLeft = b - 1
	d3 = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		V = C
		aa = aY
		W = 2
		goto d
	}
	aZ = d3
	goto aK
aL:
	N = aZ
	goto c
aN:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		V = C
		aa = a0
		W = 3
		goto d
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bz = 4
	m.StepsLeft = b - 1
	dn = Fn4447(m, c, bz, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		V = C
		aa = bF
		W = bz
		goto d
	}
	bA = dn
	goto aS
aT:
	d4 = *(*float64)(unsafe.Add(a, uint32(bA+12)))
	N = d4
	goto c
M:
	bG = base.F64_abs(a1)
	bB = base.F64_ne(bG, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bB != 0 {
		X = bB
		u = bG
		goto e
	}
	r = d
	goto a
N:
	bC = d & 1
	if bC == 0 {
		goto aY
	}
	bD = bC
aZ:
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	ao = bD
	ap = q + 1
	aq = A + 4
	goto O
aY:
	an = 2
	if d == 0 {
		r = an
		goto a
	}
	if d&2 != 0 {
		r = an
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if dC&31 != 10 {
		r = an
		goto a
	}
	bD = an
	goto aZ
P:
	bE = 1
	m.StepsLeft = b - 1
	dE = Fn6978(m, p, 43, bE, S)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bE {
		D = d
		E = ao
		F = p
		G = ap
		H = aq
		I = y
		J = o
		K = z
		O = u
		L = 3
		goto b
	}
	aV = dE
	goto Q
R:
	dI = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = dI
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, ay, 16831501, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		D = ay
		E = ar
		F = as
		G = at
		H = au
		I = av
		J = aw
		K = ax
		O = aF
		L = 4
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn2372(m, Y, 16831533)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		D = Y
		E = Z
		F = az
		G = aA
		H = aB
		I = aC
		J = aD
		K = aE
		O = aG
		L = 5
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.G0 = S + 16
	m.StepsLeft = b
	return r
}
func Fn2419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, p, aZ, a0, a1, a2, a3, a4, a5, c, d int32
	var at, q, r, au, s, a6, a7, a8, a9, ba, bb, bc, f, bd, be, av int32
	var B, C, bf, aw, bg, ax, bh, bi, D, bj, bk, ay, az, aA, aB, t int32
	var ae, u, bl, E, bm, aC, af, ag, ah, bn, aD, bo, bp, F, aE, bq int32
	var aF, br, G, bs, aG, aH, H, ai, e, g, bt, U, aj, ak, bu, bv int32
	var bw, al, bx, aI, by, V, bz, am, y, W, I, bA, an, ao, bB, bC int32
	var ap, bD, aJ, aq, v, o, bE, bF, bG, bH, aK, z, X, bI, bJ, Y int32
	var Z, aa, ab, ac, bK, J, K, L, N, O, bL, bM, bN, A, P, Q int32
	var R, S, bO, bP, bQ, aL, aM, aN, aO, aP, bR, bS, aQ, T, ad, bT int32
	var aR, ar, bU, aS, aT, as, bV, bW, bX, h, i, j, k, l, n, bY int32
	var bZ, b0, b1, b2, b3, w, b4, b5, b6 int32
	x = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	c = l0
	d = l1
	at = x
	q = x
	r = x
	au = x
	s = x
j:
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	f = x
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	B = at
	C = au
n:
	bf = m.G1
	if B != 0 {
		goto o
	}
	aw = 1
p:
	if aw == 0 {
		Y = d
		Z = B
		aa = q
		ab = r
		ac = s
		goto c
	}
	bg = m.G1
	ax = 0
	if base.B2i32(bg == ax)|base.B2i32(f == ax) != 0 {
		goto q
	}
	D = B
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	aB = D
	t = q
	ae = r
	u = s
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	ag = aB
	ah = ae
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	F = ag
	aE = ah
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	H = F
	ai = t
	e = aE
	g = u
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	ak = ai
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
	al = ak
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	y = d
	W = H
	I = al
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	ao = W
L:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	ap = ao
g:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	v = ap
	o = I
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
d:
	bH = m.G1
	if bH == 0 {
		goto T
	}
	X = y
U:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	Y = X
	Z = v
	aa = o
	ab = e
	ac = g
c:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	J = Y
	K = Z
	L = aa
	N = ab
	O = ac
e:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	A = J
	P = K
	Q = L
	R = N
	S = O
f:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	aL = A
	aM = P
	aN = Q
	aO = R
	aP = S
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	as = aL
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aZ
	d = a5
	at = a0
	q = a1
	r = a2
	au = a3
	s = a4
	goto j
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 28
	m.StepsLeft = b
	return 0
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
	goto l
m:
	be = m.G0
	av = be - 16
	m.G0 = av
	B = base.B2i32(c == d)
	C = av
	goto n
o:
	aw = bf
	goto p
q:
	m.StepsLeft = b - 1
	bh = Fn4423(m, c, d)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		h = d
		i = B
		j = q
		k = r
		l = s
		n = 0
		goto a
	}
	D = bh
	goto r
s:
	if c == 0 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	if c&3 != 0 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	ay = c + 16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = az & -2
	aB = ay
	t = az
	ae = aA
	u = aA
	goto t
u:
	E = ae
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = base.B2i32(E == 17890352)
	if E == 17890352 {
		F = bm
		aE = E
		goto z
	}
	aC = E + 52
	af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if af != 0 {
		E = af
		goto ak
	}
	ag = aC
	ah = af
	goto v
w:
	m.StepsLeft = b - 1
	Fn2371(m, u, 17890352)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bo = m.G1
	if bo == aD {
		h = d
		i = ag
		j = t
		k = ah
		l = u
		n = aD
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = c + 20
	if t&1 == 0 {
		goto al
	}
	G = aF
am:
	if d == 0 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	if d&3 != 0 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	H = aH
	ai = aH
	e = G
	g = aG
	goto B
al:
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	G = br
	goto am
C:
	U = ai
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17890352 {
		al = U
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aj != 0 {
		U = aj
		goto an
	}
	ak = aj
	goto D
E:
	m.StepsLeft = b - 1
	Fn2371(m, H, 17890352)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = d
		i = H
		j = ak
		k = e
		l = g
		n = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aI = d + 20
	if g&1 == 0 {
		goto ao
	}
	V = aI
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz != 2 {
		aL = V
		aM = H
		aN = al
		aO = e
		aP = g
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	y = V
	W = base.B2i32(am == 0)
	I = am
	goto J
ao:
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	V = by
	goto ap
K:
	if W != 0 {
		ap = W
		goto g
	}
	an = I & 3
	if an != 0 {
		ap = an
		goto g
	}
	ao = an
	goto L
M:
	m.StepsLeft = b - 1
	Fn2819(m, c, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = y
		i = ao
		j = I
		k = e
		l = g
		n = 3
		goto a
	}
	goto N
O:
	aJ = 4
	aq = *(*int32)(unsafe.Add(a, uint32(y+aJ)))
	*(*int32)(unsafe.Add(a, uint32(e+aJ))) = aq
	v = base.B2i32(aq == 0)
	o = aq
	goto P
Q:
	if v != 0 {
		goto d
	}
	if o&3 != 0 {
		goto d
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn2819(m, c, o)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = y
		i = v
		j = o
		k = e
		l = g
		n = 4
		goto a
	}
	goto d
T:
	aK = 8
	z = *(*int32)(unsafe.Add(a, uint32(y+aK)))
	*(*int32)(unsafe.Add(a, uint32(e+aK))) = z
	if z == 0 {
		Y = z
		Z = v
		aa = o
		ab = e
		ac = g
		goto c
	}
	if z&3 != 0 {
		Y = z
		Z = v
		aa = o
		ab = e
		ac = g
		goto c
	}
	X = z
	goto U
V:
	m.StepsLeft = b - 1
	Fn2819(m, c, X)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		h = X
		i = v
		j = o
		k = e
		l = g
		n = 5
		goto a
	}
	goto W
X:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
Y:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16843598)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = J
		i = K
		j = L
		k = N
		l = O
		n = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn2372(m, A, 16843598)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = A
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	T = c + 4
b:
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if ad == 0 {
		goto aq
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bT&8220 != 0 {
		goto ar
	}
	aS = ad
as:
	aT = aS
at:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	as = bS
	goto ag
h:
	switch c {
	case 0:
		T = 18652948
		goto b
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if c&1 != 0 {
		goto aw
	}
	aQ = 18654428
ax:
	T = aQ
	goto b
av:
	T = 18652944
	goto b
au:
	T = 18652940
	goto b
aw:
	aQ = 18652876
	goto ax
aq:
	aT = 0
	goto at
ar:
	aR = ad
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bU&8220 != 0 {
		aR = ar
		goto ay
	}
	aS = ar
	goto as
ah:
	m.StepsLeft = b - 1
	Fn2345(m, as, 16959002, C)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = as
		i = aM
		j = aN
		k = aO
		l = aP
		n = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aS, aT, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var i, c, d, ak, J, al, y, am, U, a6, a7, a8, a9, ba, bb, bc int32
	var f, bd, an, V, be, K, z, C, bf, ao, bg, ap, bh, bi, W, bj int32
	var g, bk, bl, D, bm, aq, bn, bo, ar, bp, X, bq, j, br, as, E int32
	var F, bs, at, au, L, A, G, av, aw, bt, ax, B, N, bu, ay, Y int32
	var Z, aa, bv, bw, bx, v, by, w, bz, bA, O, bB, bC, bD, P, bE int32
	var az, ab, aA, aB, bF, aC, aD, aE, H, aF, x, aG, bG, bH, Q, R int32
	var bI, bJ, bK, aH, bL, bM, S, I, bN, bO, bP, ac, bQ, aI, ad, aJ int32
	var aK, bR, bS, aL, ae, af, ag, ah, ai, bT, bU, T, bV, bW, bX, aj int32
	var aM, aN, aO, aP, aQ, bY, aR, bZ, b0, k, l, n, o, p, q, r int32
	var s, t, b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	u = 0
	aS = m.G1
	if aS == 2 {
		goto d
	}
	i = l0
	c = l1
	d = l2
	ak = u
	J = u
	al = u
	y = u
	am = u
	U = u
e:
	a6 = m.G1
	if a6 == 2 {
		goto f
	}
	f = u
g:
	bd = m.G1
	if bd == 0 {
		goto h
	}
	K = ak
	z = al
	C = am
i:
	bf = m.G1
	if C != 0 {
		goto j
	}
	ao = 1
k:
	if ao != 0 {
		goto l
	}
	g = C
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	D = U
o:
	bm = m.G1
	if D != 0 {
		goto p
	}
	aq = 1
q:
	if aq != 0 {
		goto r
	}
	j = D
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	E = K
	F = J
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	at = d
	au = E
w:
	L = i
	A = at
	G = au
	av = F
	aw = y
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt == 0 {
		goto y
	}
	B = av
	N = aw
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	aa = N
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	v = aa
F:
	by = m.G1
	if by != 0 {
		goto G
	}
	w = base.B2i32(v&8192 == 0)
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	O = L
J:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	P = O
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	aA = A
	aB = G
P:
	bF = m.G1
	if bF == 0 {
		goto Q
	}
	aD = c
	aE = aA
R:
	H = P
	aF = aD
	x = aE
	aG = aB
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	if bG == 0 {
		goto T
	}
	Q = aF
	R = aG
U:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	aH = Q
W:
	bL = m.G1
	if bL == 0 {
		goto X
	}
	S = aH
	I = R
Y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	ac = S
aa:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	aJ = H
	aK = x
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	aL = aJ
	ae = ac
	af = aK
	ag = I
	ah = w
	ai = v
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	T = aL
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	aj = T
	aM = ae
	aN = af
	aO = ag
	aP = ah
	aQ = ai
ak:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aX
	c = a5
	d = aY
	ak = aZ
	J = a0
	al = a1
	y = a2
	am = a3
	U = a4
	goto e
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = t
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 36
	m.StepsLeft = b
	return 0
f:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
	goto g
h:
	an = m.G0
	V = an - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = d
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	K = an
	z = V
	C = be
	goto i
j:
	ao = bf
	goto k
l:
	bg = m.G1
	ap = 0
	if base.B2i32(bg == ap)|base.B2i32(f == ap) != 0 {
		goto ao
	}
	W = C
ap:
	bj = m.G1
	if bj == 0 {
		goto aq
	}
ar:
	g = W
	goto m
ao:
	m.StepsLeft = b - 1
	bh = Fn6292(m, 16803322, 15)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		k = i
		l = c
		n = d
		o = K
		p = J
		q = y
		r = C
		s = U
		t = 0
		goto a
	}
	W = bh
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[31])) = W
	goto ar
n:
	bl = *(*int32)(unsafe.Add(a, _consts[32]))
	D = bl
	goto o
p:
	aq = bm
	goto q
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	X = D
at:
	bq = m.G1
	if bq == 0 {
		goto au
	}
av:
	j = X
	goto s
as:
	m.StepsLeft = b - 1
	bo = Fn6292(m, 16881629, 8)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bp = m.G1
	if bp == ar {
		k = i
		l = c
		n = d
		o = K
		p = J
		q = y
		r = g
		s = D
		t = ar
		goto a
	}
	X = bo
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[32])) = X
	goto av
t:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	E = base.B2i32(as&31 != 3)
	F = as
	goto u
v:
	if E != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	if F&8192 != 0 {
		aL = i
		ae = c
		af = d
		ag = E
		ah = F
		ai = y
		goto ae
	}
b:
	if i <= 0 {
		aj = i
		aM = c
		aN = d
		aO = E
		aP = F
		aQ = y
		goto ak
	}
	at = c
	au = i
	goto w
y:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ax
	N = base.B2i32(ax == 0)
	goto z
A:
	if N != 0 {
		Z = N
		goto c
	}
	ay = B & 3
	if ay != 0 {
		Z = ay
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y&31 == 3 {
		v = Y
		goto F
	}
	Z = Y
c:
	aa = Z
	goto B
C:
	m.StepsLeft = b - 1
	Fn2348(m, B, 3)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		k = L
		l = c
		n = A
		o = G
		p = B
		q = aa
		r = g
		s = j
		t = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	w = B
	goto H
I:
	if w != 0 {
		P = L
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, _consts[15]))
	O = bA
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16790712, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = O
		l = c
		n = A
		o = G
		p = w
		q = v
		r = g
		s = j
		t = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	az = A + 4
	ab = G - 1
	if ab != 0 {
		L = P
		A = az
		G = ab
		av = w
		aw = v
		goto x
	}
	aA = az
	aB = ab
	goto P
Q:
	aC = P<<2 + c
	aD = aC
	aE = aC - 4
	goto R
T:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = bH
	R = z + 12
	goto U
V:
	m.StepsLeft = b - 1
	bJ = Fn7039(m, Q, g, R)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		k = H
		l = Q
		n = x
		o = R
		p = w
		q = v
		r = g
		s = j
		t = 4
		goto a
	}
	aH = bJ
	goto W
X:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	S = bM
	I = z + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	bO = Fn7039(m, S, j, I)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = H
		l = S
		n = x
		o = I
		p = w
		q = v
		r = g
		s = j
		t = 5
		goto a
	}
	ac = bO
	goto aa
ab:
	aI = x - 4
	ad = H - 1
	if ad != 0 {
		H = ad
		aF = ac
		x = aI
		aG = I
		goto S
	}
	aJ = ad
	aK = aI
	goto ac
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.G0 = z + 16
	m.StepsLeft = b
	return bS
af:
	bU = *(*int32)(unsafe.Add(a, _consts[15]))
	T = bU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16876768, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		k = T
		l = ae
		n = af
		o = ag
		p = ah
		q = ai
		r = g
		s = j
		t = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aR = 1
	m.StepsLeft = b - 1
	Fn6954(m, aj, aR, -1)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == aR {
		k = aj
		l = aM
		n = aN
		o = aO
		p = aP
		q = aQ
		r = g
		s = j
		t = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a1, a2, a3, a4, a5, d, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var i, c, e, ar, as, at, z, Y, K, bf, bg, bh, bi, bj, bk, bl int32
	var f, bm, bn, Z, au, L, v, A, bo, N, av, aa, O, P, bp, D int32
	var E, F, bq, aw, br, ax, bs, bt, ab, bu, g, bv, bw, G, bx, ay int32
	var by, bz, az, bA, ac, bB, j, bC, aA, aB, Q, B, H, aC, aD, bD int32
	var aE, C, R, bE, aF, ad, ae, af, bF, bG, bH, w, bI, x, bJ, bK int32
	var S, bL, bM, bN, T, bO, aG, ag, aH, aI, bP, aJ, aK, aL, I, aM int32
	var y, aN, bQ, bR, U, V, bS, bT, bU, aO, bV, bW, W, J, bX, bY int32
	var bZ, ah, b0, aP, ai, aQ, aR, b1, b2, aS, aj, ak, al, am, an, ao int32
	var ap, b3, b4, X, b5, b6, b7, aq, aT, aU, aV, aW, aX, aY, aZ, b8 int32
	var a0, b9, ca, k, l, n, o, p, q, r, s, t, cb, cc, cd, ce int32
	var cf, cg, h, ch, ci, cj int32
	u = 0
	a1 = m.G1
	if a1 == 2 {
		goto d
	}
	i = l0
	c = l1
	e = l2
	ar = u
	as = u
	at = u
	z = u
	Y = u
	K = u
e:
	bf = m.G1
	if bf == 2 {
		goto f
	}
	f = u
g:
	bm = m.G1
	if bm == 0 {
		goto h
	}
	L = ar
	v = as
	A = at
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	D = e
	E = L
	F = Y
k:
	bq = m.G1
	if F != 0 {
		goto l
	}
	aw = 1
m:
	if aw != 0 {
		goto n
	}
	g = F
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	G = K
q:
	bx = m.G1
	if G != 0 {
		goto r
	}
	ay = 1
s:
	if ay != 0 {
		goto t
	}
	j = G
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	aA = D
	aB = E
w:
	Q = i
	B = aA
	H = aB
	aC = v
	aD = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = m.G1
	if bD == 0 {
		goto y
	}
	C = aC
	R = aD
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	af = R
B:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	w = af
F:
	bI = m.G1
	if bI != 0 {
		goto G
	}
	x = base.B2i32(w&8192 == 0)
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	S = Q
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	T = S
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	aH = B
	aI = H
P:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	aK = c
	aL = aH
R:
	I = T
	aM = aK
	y = aL
	aN = aI
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	U = aM
	V = aN
U:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	aO = U
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	W = aO
	J = V
Y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	ah = W
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	aQ = I
	aR = y
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	aS = aQ
	aj = ah
	ak = aR
	al = J
	am = x
	an = w
	ao = g
	ap = j
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	X = aS
ag:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	b7 = m.G1
	if b7 == 0 {
		goto aj
	}
	aq = X
	aT = aj
	aU = ak
	aV = al
	aW = am
	aX = an
	aY = ao
	aZ = ap
ak:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 36
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = a6
	c = be
	e = a7
	ar = a8
	as = a9
	at = ba
	z = bb
	Y = bc
	K = bd
	goto e
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = t
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 36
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
	f = bl
	goto g
h:
	bn = m.G0
	Z = bn - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = e
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	L = base.B2i32(au&31 != 3)
	v = au
	A = Z
	goto i
j:
	if L != 0 {
		O = e
		P = L
		goto b
	}
	N = base.B2i32(e == 0)
	if e == 0 {
		O = e
		P = N
		goto b
	}
	av = e & 3
	if av != 0 {
		O = av
		P = N
		goto b
	}
	aa = v & 8192
	if aa != 0 {
		aS = i
		aj = c
		ak = aa
		al = N
		am = v
		an = z
		ao = Y
		ap = K
		goto ae
	}
	O = aa
	P = N
b:
	bp = *(*int32)(unsafe.Add(a, _consts[33]))
	D = O
	E = P
	F = bp
	goto k
l:
	aw = bq
	goto m
n:
	br = m.G1
	ax = 0
	if base.B2i32(br == ax)|base.B2i32(f == ax) != 0 {
		goto ao
	}
	ab = F
ap:
	bu = m.G1
	if bu == 0 {
		goto aq
	}
ar:
	g = ab
	goto o
ao:
	m.StepsLeft = b - 1
	bs = Fn6292(m, 16803338, 16)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		k = i
		l = c
		n = D
		o = E
		p = v
		q = z
		r = F
		s = K
		t = 0
		goto a
	}
	ab = bs
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[33])) = ab
	goto ar
p:
	bw = *(*int32)(unsafe.Add(a, _consts[34]))
	G = bw
	goto q
r:
	ay = bx
	goto s
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	ac = G
at:
	bB = m.G1
	if bB == 0 {
		goto au
	}
av:
	j = ac
	goto u
as:
	m.StepsLeft = b - 1
	bz = Fn6292(m, 16881658, 9)
	a = m.M
	b = m.StepsLeft
	az = 1
	bA = m.G1
	if bA == az {
		k = i
		l = c
		n = D
		o = E
		p = v
		q = z
		r = g
		s = G
		t = az
		goto a
	}
	ac = bz
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[34])) = ac
	goto av
v:
	if i <= 0 {
		aq = i
		aT = c
		aU = D
		aV = E
		aW = v
		aX = z
		aY = g
		aZ = j
		goto ak
	}
	aA = c
	aB = i
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aE
	R = base.B2i32(aE == 0)
	goto z
A:
	if R != 0 {
		ae = R
		goto c
	}
	aF = C & 3
	if aF != 0 {
		ae = aF
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if ad&31 == 3 {
		w = ad
		goto F
	}
	ae = ad
c:
	af = ae
	goto B
C:
	m.StepsLeft = b - 1
	Fn2348(m, C, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		k = Q
		l = c
		n = B
		o = H
		p = C
		q = af
		r = g
		s = j
		t = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = C
	goto H
I:
	if x != 0 {
		T = Q
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	S = bK
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16790738, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = S
		l = c
		n = B
		o = H
		p = x
		q = w
		r = g
		s = j
		t = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aG = B + 4
	ag = H - 1
	if ag != 0 {
		Q = T
		B = aG
		H = ag
		aC = x
		aD = w
		goto x
	}
	aH = aG
	aI = ag
	goto P
Q:
	aJ = T<<2 + c
	aK = aJ
	aL = aJ - 4
	goto R
T:
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	U = bR
	V = A + 12
	goto U
V:
	m.StepsLeft = b - 1
	bT = Fn7039(m, U, g, V)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		k = I
		l = U
		n = y
		o = V
		p = x
		q = w
		r = g
		s = j
		t = 4
		goto a
	}
	aO = bT
	goto W
X:
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	W = bW
	J = A + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	bY = Fn7039(m, W, j, J)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = I
		l = W
		n = y
		o = J
		p = x
		q = w
		r = g
		s = j
		t = 5
		goto a
	}
	ah = bY
	goto aa
ab:
	aP = y - 4
	ai = I - 1
	if ai != 0 {
		I = ai
		aM = ah
		y = aP
		aN = J
		goto S
	}
	aQ = ai
	aR = aP
	goto ac
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.G0 = A + 16
	m.StepsLeft = b
	return b2
af:
	b4 = *(*int32)(unsafe.Add(a, _consts[15]))
	X = b4
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16876804, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		k = X
		l = aj
		n = ak
		o = al
		p = am
		q = an
		r = ao
		s = ap
		t = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	a0 = 1
	m.StepsLeft = b - 1
	Fn6954(m, aq, a0, -1)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == a0 {
		k = aq
		l = aT
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = aZ
		t = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2837(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var aw, B, C, ax, D, E, i, h, F, G, ay, az, aA, j, k, H int32
	var aB, I, aC, aD, J, aE, K, l, L, n, N, aF, aG, O, o, P int32
	var p, Q, aH, aI, R, q, S, r, T, aJ, aK, U, s, V, t, W int32
	var aL, aM, X, u, Y, v, Z, aN, aO, aa, w, ab, c, ac, ad, aP int32
	var aQ, ae, x, af, d, ag, ah, aR, aS, ai, y, aj, e, ak, al, aT int32
	var aU, am, z, an, f, ao, ap, aV, aW, aq, A, ar, g, as, at, aX int32
	var aY, au, av, aZ, a0 int32
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1400))))
	if aw == 1 {
		B = l0 + 480
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		if C != 0 {
			ax = *(*int32)(unsafe.Add(a, uint32(l0+488)))
			D = l0 + 484
			E = l0 + 496
			i = ax
			h = C
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if i == 1 {
					F = h + 2000
					G = *(*int32)(unsafe.Add(a, uint32(F)))
					ay = *(*int32)(unsafe.Add(a, uint32(D)))
					*(*int32)(unsafe.Add(a, uint32(F))) = ay
					*(*int32)(unsafe.Add(a, uint32(D))) = h
					*(*int32)(unsafe.Add(a, uint32(B))) = G
					az = *(*int32)(unsafe.Add(a, uint32(E)))
					*(*int32)(unsafe.Add(a, uint32(E))) = az + 1
					aA = *(*int32)(unsafe.Add(a, uint32(l0+492)))
					j = G
					k = aA
				} else {
					j = h
					k = i - 1
				}
				if j != 0 {
					i = k
					h = j
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(a, uint32(l0+488))) = k
		} else {
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0+1328)))
		if H != 0 {
			*(*int32)(unsafe.Add(a, uint32(H))) = 0
		} else {
		}
		aB = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+1400))) = uint8(aB)
		I = l0 + 16
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
		aD = aC & 65532
		*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(aD)
	} else {
	}
	J = l0 + 1340
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if aE == 0 {
	} else {
		K = 0
		*(*int32)(unsafe.Add(a, uint32(l0+88))) = K
		*(*int32)(unsafe.Add(a, uint32(J))) = K
		l = l0 + 80
		L = *(*int32)(unsafe.Add(a, uint32(l)))
		if L != l {
			n = L
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				N = n - 24
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
				aG = aF & 254
				*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aG)
				O = *(*int32)(unsafe.Add(a, uint32(n)))
				if O != l {
					n = O
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+176))) = 0
		o = l0 + 168
		P = *(*int32)(unsafe.Add(a, uint32(o)))
		if P != o {
			p = P
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Q = p - 24
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
				aI = aH & 254
				*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aI)
				R = *(*int32)(unsafe.Add(a, uint32(p)))
				if R != o {
					p = R
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+264))) = 0
		q = l0 + 256
		S = *(*int32)(unsafe.Add(a, uint32(q)))
		if S != q {
			r = S
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				T = r - 24
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
				aK = aJ & 254
				*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aK)
				U = *(*int32)(unsafe.Add(a, uint32(r)))
				if U != q {
					r = U
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 0
		s = l0 + 344
		V = *(*int32)(unsafe.Add(a, uint32(s)))
		if V != s {
			t = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				W = t - 24
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
				aM = aL & 254
				*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aM)
				X = *(*int32)(unsafe.Add(a, uint32(t)))
				if X != s {
					t = X
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0+440))) = 0
		u = l0 + 432
		Y = *(*int32)(unsafe.Add(a, uint32(u)))
		if Y == u {
		} else {
			v = Y
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				Z = v - 24
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
				aO = aN & 254
				*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aO)
				aa = *(*int32)(unsafe.Add(a, uint32(v)))
				if aa != u {
					v = aa
					continue
				}
				break
				break
			}
		}
	}
	w = l0 + 80
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab != w {
		c = ab
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ac = 0
			base.MemoryFill(m, c+1800, ac, int32(256))
			base.MemoryFill(m, c+264, ac, int32(1024))
			ad = c - 24
			aP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
			aQ = aP & 249
			*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aQ)
			ae = *(*int32)(unsafe.Add(a, uint32(c)))
			if ae != w {
				c = ae
				continue
			}
			break
			break
		}
	} else {
	}
	x = l0 + 168
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if af != x {
		d = af
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ag = 0
			base.MemoryFill(m, d+1800, ag, int32(256))
			base.MemoryFill(m, d+264, ag, int32(1024))
			ah = d - 24
			aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
			aS = aR & 249
			*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aS)
			ai = *(*int32)(unsafe.Add(a, uint32(d)))
			if ai != x {
				d = ai
				continue
			}
			break
			break
		}
	} else {
	}
	y = l0 + 256
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if aj != y {
		e = aj
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ak = 0
			base.MemoryFill(m, e+1800, ak, int32(256))
			base.MemoryFill(m, e+264, ak, int32(1024))
			al = e - 24
			aT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
			aU = aT & 249
			*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aU)
			am = *(*int32)(unsafe.Add(a, uint32(e)))
			if am != y {
				e = am
				continue
			}
			break
			break
		}
	} else {
	}
	z = l0 + 344
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if an != z {
		f = an
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ao = 0
			base.MemoryFill(m, f+1800, ao, int32(256))
			base.MemoryFill(m, f+264, ao, int32(1024))
			ap = f - 24
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
			aW = aV & 249
			*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aW)
			aq = *(*int32)(unsafe.Add(a, uint32(f)))
			if aq != z {
				f = aq
				continue
			}
			break
			break
		}
	} else {
	}
	A = l0 + 432
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if ar != A {
		g = ar
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			as = 0
			base.MemoryFill(m, g+1800, as, int32(256))
			base.MemoryFill(m, g+264, as, int32(1024))
			at = g - 24
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
			aY = aX & 249
			*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(aY)
			au = *(*int32)(unsafe.Add(a, uint32(g)))
			if au != A {
				g = au
				continue
			}
			break
			break
		}
	} else {
	}
	av = l0 + 16
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	a0 = aZ & 65532
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(a0)
	m.StepsLeft = b
	return
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aR, aS, aT, aU, aV, j, aW, aX, aY, aZ, a0, a1, a2, c, f int32
	var g, aw, F, y, i, a3, a4, a5, a6, a7, a8, a9, z, ba, G, bb int32
	var ax, ay, bc, ad, H, bd, ae, d, be, bf, az, aA, bg, I, af, bh int32
	var ag, bi, bj, bk, l, bl, aB, ah, ai, aC, aD, aj, bm, aE, n, o int32
	var p, J, A, K, L, bn, aF, bo, bp, B, q, aG, aH, bq, br, bs int32
	var N, O, bt, aI, bu, bv, C, P, h, D, bw, ak, bx, aJ, by, Q int32
	var r, bz, al, e, bA, bB, aK, aL, bC, R, am, bD, an, bE, bF, bG int32
	var s, bH, aM, ao, S, T, ap, bI, aN, t, u, v, w, U, aq, ar int32
	var as, at, bJ, bK, bL, E, aO, aP, V, aQ, bM, bN, bO, au, av, bP int32
	var bQ, bR, bS, W, X, Y, Z, aa, ab, ac, bT, bU, bV, bW, bX, bY int32
	var k, bZ, b0, b1 int32
	var b2, b3 int64
	x = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	c = l0
	f = l1
	g = l2
	aw = x
	F = x
	y = x
	i = x
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	z = x
i:
	ba = m.G1
	if ba != 0 {
		goto j
	}
	G = base.B2i32(c == 0)
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	ad = G
	H = F
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	J = ad
	A = H
	K = y
	L = i
o:
	bn = m.G1
	aF = 0
	if base.B2i32(bn == aF)|base.B2i32(z == aF) != 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		C = J
		P = A
		h = K
		D = L
		goto d
	}
	B = J
	q = A
	aG = K
	aH = L
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	N = aG
	O = aH
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
x:
	C = B
	P = q
	h = N
	D = O
d:
	bw = m.G1
	if bw != 0 {
		goto y
	}
	ak = base.B2i32(f == 0)
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	Q = ak
	r = P
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	U = Q
	aq = g
	ar = C
	as = r
	at = h
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(z == 2) != 0 {
		goto E
	}
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	E = U
	aO = aq
	aP = ar
	V = as
	aQ = at
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	au = aO
	av = aP
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 3) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		goto M
	}
e:
	bS = m.G1
	if bS == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c = aW
	f = aX
	g = aY
	aw = aZ
	F = a0
	y = a1
	i = a2
	goto g
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ac
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 28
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
	z = a9
	goto i
j:
	G = aw
	goto k
l:
	if G != 0 {
		C = G
		P = F
		h = y
		D = i
		goto d
	}
	ax = c & 3
	if ax != 0 {
		C = ax
		P = F
		h = y
		D = i
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ay)))
	ad = ay
	H = bc
	goto m
n:
	if H != 0 {
		B = ad
		q = H
		aG = y
		aH = i
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(ae+16))))
	be = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		n = d
		o = be
		p = i
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	az = 0
	aA = base.B2i32(bf == az)
	if aA == az {
		goto O
	}
	bj = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		n = bj
		o = aA
		p = i
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	l = bk
P:
	b2 = *(*int64)(unsafe.Add(a, uint32(l+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aB = base.I32_wrap_i64(int64(uint64(b2*base.I64_extend_i32_u(c-bl)) >> 48))
	ah = int32(1) << (uint(aB) % 32)
	ai = int32(uint32(aB)>>3)&8188 + l + 1852
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah&aC != 0 {
		n = l
		o = ai
		p = ah
		goto a
	}
	aD = int32(int64(ah) | int64(aC))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD
	aj = l + 24
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aE = bm + 1
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(aE)
	n = aj
	o = aE
	p = aD
a:
	J = n
	A = ae
	K = o
	L = p
	goto o
O:
	bg = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		n = d
		o = bg
		p = i
		goto a
	}
	I = 0
	af = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bh = *(*int32)(unsafe.Add(a, uint32(af+36)))
	ag = base.B2i32(bh != ae)
	bi = base.B2i32(base.B2i32(d&128 == I)&ag == I)
	if base.B2i32(d&128 == I)&ag == I {
		l = af
		goto P
	}
	n = af
	o = bi
	p = ag
	goto a
p:
	m.StepsLeft = b - 1
	Fn2864(m, A, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		W = c
		X = g
		Y = J
		Z = A
		aa = K
		ab = L
		ac = 0
		goto c
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	N = bs
	O = br
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c, N)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bu = m.G1
	if bu == aI {
		W = c
		X = g
		Y = B
		Z = q
		aa = N
		ab = O
		ac = aI
		goto c
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	goto x
y:
	ak = c
	goto z
A:
	if ak != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Q = by
	r = aJ
	goto B
C:
	if Q != 0 {
		E = Q
		aO = g
		aP = C
		V = r
		aQ = h
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(al+16))))
	bA = base.B2i32(e&256 == 0)
	if e&256 == 0 {
		t = e
		u = bA
		v = r
		w = h
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	aK = 0
	aL = base.B2i32(bB == aK)
	if aL == aK {
		goto Q
	}
	bF = base.B2i32(e&64 == 0)
	if e&64 == 0 {
		t = bF
		u = aL
		v = r
		w = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	s = bG
R:
	b3 = *(*int64)(unsafe.Add(a, uint32(s+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aM = base.I32_wrap_i64(int64(uint64(b3*base.I64_extend_i32_u(f-bH)) >> 48))
	ao = int32(1) << (uint(aM) % 32)
	S = int32(uint32(aM)>>3)&8188 + s + 1852
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if ao&T != 0 {
		t = s
		u = ao
		v = S
		w = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(ao) | int64(T))
	ap = s + 24
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	aN = bI + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aN)
	t = ap
	u = aN
	v = S
	w = T
b:
	U = al
	aq = t
	ar = u
	as = v
	at = w
	goto D
Q:
	bC = base.B2i32(e&64 == 0)
	if e&64 == 0 {
		t = e
		u = bC
		v = r
		w = h
		goto b
	}
	R = 0
	am = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bD = *(*int32)(unsafe.Add(a, uint32(am+36)))
	an = base.B2i32(bD != al)
	bE = base.B2i32(base.B2i32(e&128 == R)&an == R)
	if base.B2i32(e&128 == R)&an == R {
		s = am
		goto R
	}
	t = am
	u = bE
	v = an
	w = h
	goto b
E:
	m.StepsLeft = b - 1
	Fn2864(m, U, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		W = U
		X = aq
		Y = ar
		Z = as
		aa = at
		ab = D
		ac = 2
		goto c
	}
	goto F
G:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	au = bO
	av = bN
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, f, au)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		W = E
		X = au
		Y = av
		Z = V
		aa = aQ
		ab = D
		ac = 3
		goto c
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	goto e
N:
	m.StepsLeft = b
	return 0
}
func Fn2997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a5, a6, a7, a8, a9, ag, ba, bb, Q, R, bc, bd, be, bf, bg int32
	var bh, bi, bj, ah, bk, bl, bm, bn, bo, h, bp, bq, br, bs, bt, ai int32
	var v, c, aj, i, bu, bv, bw, bx, by, bz, bA, e, bB, bC, ak, w int32
	var d, bD, al, x, am, y, S, bE, an, T, bF, ao, bG, bH, U, ap int32
	var z, bI, V, aq, bJ, A, W, ar, bK, j, X, bL, bM, as, bN, bO int32
	var bP, bQ, at, bR, au, k, l, bS, av, bT, bU, aw, Y, ax, bV, ay int32
	var bW, az, aA, aB, Z, f, bX, bY, bZ, B, b0, aC, b1, aa, C, b2 int32
	var D, b3, n, b4, b5, b6, b7, b8, E, b9, ca, cb, cc, F, aD, aE int32
	var aF, cd, ce, cf, cg, ch, ci, cj, aG, ck, cl, ab, aH, aI, aJ, aK int32
	var aL, cm, G, cn, aM, H, aN, I, co, aO, cp, aP, aQ, aR, aS, aT int32
	var cq, ac, ad, cr, aU, cs, ct, cu, cv, cw, cx, cy, cz, J, cA, cB int32
	var cC, cD, cE, cF, aV, K, cG, cH, L, N, cI, cJ, cK, cL, cM, O int32
	var cN, cO, ae, cP, aW, cQ, cR, o, aX, P, aY, aZ, a0, a1, cS, cT int32
	var af, cU, cV, cW, p, q, r, s, t, cX, cY, cZ, c0, c1, c2, u int32
	var c3, c4, c5, a2, c6, a3, c7, c8, c9, da, db, dc, dd, a4, de, df int32
	var dg int32
	_ = cJ
	g = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	Q = l0
	R = l1
j:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto k
	}
	ah = 0
l:
	if base.B2i32(bc == 0)|base.B2i32(ah == 0) != 0 {
		goto m
	}
	a3 = Q
n:
	c7 = m.G1
	if c7 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Q = ba
	R = bb
	goto j
p:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Q
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = R
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	m.StepsLeft = b
	return 0
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto l
m:
	bk = m.G1
	if bk == 2 {
		goto q
	}
	ai = g
	v = g
	c = R
	aj = g
	i = g
r:
	bu = m.G1
	if bu == 2 {
		goto s
	}
	e = g
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	w = ai
	d = aj
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	y = w
	S = v
x:
	bE = m.G1
	if y != 0 {
		goto y
	}
	an = 1
z:
	T = 0
	bF = m.G1
	if base.B2i32(bF == T)|base.B2i32(e == T) != 0 {
		goto A
	}
	ao = T
B:
	if ao != 0 {
		goto C
	}
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	k = y
	l = S
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	aw = k
	Y = l
	ax = i
I:
	bV = m.G1
	if bV != 0 {
		goto J
	}
	ay = Y + 328
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = ay
	aA = bW
K:
	aB = az
	Z = ax
	f = aA
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	B = aB
N:
	b0 = m.G1
	if b0 == 0 {
		goto O
	}
	aa = B
	C = Z
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	D = aa
R:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
T:
	cE = m.G1
	if cE == 0 {
		goto U
	}
	aV = D
V:
	K = aV
W:
	cG = m.G1
	if cG == 0 {
		goto X
	}
	L = f
	N = C
Y:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
aa:
	cL = m.G1
	if cL == 0 {
		goto ab
	}
	aZ = K
	a0 = L
	a1 = N
ac:
	cS = m.G1
	if cS == 0 {
		goto ad
	}
	af = c
ae:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	cW = m.G1
	if cW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c6 = m.G1
	if c6 == 1 {
		goto p
	}
	a3 = a2
	goto n
q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = bt
	v = bq
	c = bp
	aj = br
	i = bs
	goto r
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = t
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	a2 = 0
	goto c
s:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto t
u:
	bC = m.G0
	ak = bC - 16
	m.G0 = ak
	w = base.B2i32(c == 0)
	d = ak
	goto v
w:
	if w != 0 {
		k = w
		l = v
		goto b
	}
	al = c & 3
	if al != 0 {
		k = al
		l = v
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	am = x & 2048
	if am != 0 {
		k = am
		l = x
		goto b
	}
	y = base.B2i32(x&16415 != 16389)
	S = x
	goto x
y:
	an = bE
	goto z
A:
	ao = an
	goto B
C:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = y
		q = S
		r = c
		s = i
		t = 0
		goto a
	}
	goto D
E:
	U = 0
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	if ap == U {
		goto ai
	}
	A = ap
	W = i
aj:
	if A != 0 {
		goto ak
	}
al:
	j = A
	X = W
d:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bL == 1 {
		goto am
	}
an:
	if j == 0 {
		goto ao
	}
	at = j + 328
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bR
aq:
	aB = j
	Z = X
	f = au
	goto L
ai:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	bI = base.B2i32(z == 0)
	if z == 0 {
		j = U
		X = bI
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aq = base.B2i32(V == 0)
	if V == 0 {
		j = U
		X = aq
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V+12)))
	A = bJ
	W = aq
	goto aj
ak:
	ar = *(*int32)(unsafe.Add(a, _consts[37]))
	bK = base.B2i32(ar == 0)
	if ar == 0 {
		aw = bK
		Y = A
		ax = W
		goto I
	}
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, _consts[22]))
	as = bM + 616
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if bN != 0 {
		at = as
		goto ap
	}
	goto an
ao:
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+32)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+328)))
	au = bQ
	goto aq
F:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bT = m.G1
	if bT == av {
		p = k
		q = l
		r = c
		s = i
		t = av
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	az = aw
	aA = Y
	goto K
M:
	bY = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+36)))
	B = base.B2i32(f != bZ)
	goto N
O:
	if B != 0 {
		aZ = B
		a0 = f
		a1 = Z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	b1 = *(*int32)(unsafe.Add(a, _consts[21]))
	aa = aC
	C = b1
	goto P
Q:
	if C != 0 {
		K = aa
		goto W
	}
	D = d + 12
	goto R
S:
	n = 0
	b4 = m.G1
	if b4 == 2 {
		goto ar
	}
	F = D
	aD = n
	aE = n
	aF = n
as:
	cd = m.G1
	if cd == 2 {
		goto at
	}
	aG = n
au:
	ck = m.G1
	if ck == 0 {
		goto av
	}
	aM = n
	H = aD
	aN = aE
	I = aF
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	ad = aN
ay:
	cr = m.G1
	aU = 0
	if base.B2i32(cr == aU)|base.B2i32(aG == aU) != 0 {
		goto az
	}
e:
	ct = m.G1
	if ct == 0 {
		goto aA
	}
f:
	cD = m.G1
	if cD == 1 {
		p = D
		q = f
		r = c
		s = C
		t = 2
		goto a
	}
	goto T
ar:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = b9
	aD = cc
	aE = ca
	aF = cb
	goto as
aB:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	goto f
at:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aG = cj
	goto au
av:
	cl = m.G0
	ab = cl - 16
	m.G0 = ab
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	aI = *(*int32)(unsafe.Add(a, _consts[21]))
	if aI != 0 {
		G = aI
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aJ
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if aL == aK {
		G = aK
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	G = cm
g:
	cn = *(*int32)(unsafe.Add(a, uint32(aH+44)))
	aM = base.B2i32(G != cn)
	H = ab
	aN = G
	I = aH
	goto aw
ax:
	if aM == 0 {
		goto aC
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[21]))
	if aQ != 0 {
		ac = aQ
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aR
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	if aT == aS {
		ac = aS
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	ac = cq
h:
	ad = ac
	goto ay
aC:
	aO = I + 48
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cp + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	goto e
az:
	m.StepsLeft = b - 1
	Fn7437(m, ad, I, F)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aB
	}
	goto e
aA:
	m.G0 = H + 16
	goto f
U:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = cF
	goto V
X:
	cH = *(*int32)(unsafe.Add(a, uint32(f+556)))
	L = d + 8
	N = cH
	goto Y
Z:
	m.StepsLeft = b - 1
	cJ = Fn5829(m, N, L, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		p = K
		q = L
		r = c
		s = N
		t = 3
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	cM = *(*int32)(unsafe.Add(a, _consts[21]))
	if cM == 0 {
		goto aD
	}
aE:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cR
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = o & -129
	if o != aX {
		goto aG
	}
aH:
	m.G0 = d + 16
	a2 = c
	goto c
aD:
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	cN = *(*int32)(unsafe.Add(a, uint32(O+184)))
	cO = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if cN == cO {
	}
	ae = O + 48
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = cP - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aW
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cQ == 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	*(*int32)(unsafe.Add(a, uint32(O+44))) = 0
	goto aJ
aG:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == P {
		goto aK
	}
	aY = P
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if P != o {
		o = P
		goto aF
	}
	goto aH
aK:
	aY = aX
	goto aL
ad:
	cT = *(*int32)(unsafe.Add(a, _consts[38]))
	af = cT
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, af, 16811930, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = aZ
		q = a0
		r = af
		s = a1
		t = 4
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b
	return a3
}
func Fn3006(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, a6, aw, a7, ax, X, k, l, n, o, p, q, r, cq int32
	var cr, cs, ct, cu, cv, cw, j, cx, cy, a8, L, f, cz, a9, E, cA int32
	var cB, cC, cD, cE, N, cF, cG, cH, cI, cJ, Y, ba, bb, bc, bd, cK int32
	var cL, cM, cN, cO, cP, cQ, Z, cR, cS, be, bf, bg, ay, cT, cU, O int32
	var P, Q, aa, cV, bh, ab, cW, bi, cX, cY, R, cZ, bj, F, bk, c0 int32
	var bl, ac, c1, c2, bm, c3, G, c4, az, c5, bn, c6, c7, aA, c8, c9 int32
	var bo, da, aB, aC, aD, aE, db, dc, dd, de, df, dg, S, dh, di, dj int32
	var bp, dk, h, dl, bq, ad, dm, aF, br, dn, ae, aG, do, af, aH, dp int32
	var dq, bs, dr, ds, dt, du, bt, dv, bu, dw, bv, aI, dx, c, aJ, bw int32
	var dy, bx, dz, ag, i, dA, ah, dB, dC, dD, dE, dF, T, dG, dH, dI int32
	var dJ, dK, aK, ai, by, aL, bz, dL, dM, dN, dO, dP, dQ, dR, aM, dS int32
	var bA, aN, aO, aP, dT, bB, dU, dV, H, dW, bC, dX, dY, bD, aQ, dZ int32
	var bE, d0, d1, bF, bG, bH, d2, d3, d4, d5, d6, d7, U, d8, d9, ea int32
	var bI, bJ, eb, aj, ec, ed, ee, aR, ef, bK, eg, eh, ei, ej, ek, aS int32
	var el, em, en, ak, aT, bL, eo, ep, eq, er, es, et, eu, bM, ev, ew int32
	var aU, ex, bN, bO, ey, ez, bP, eA, eB, eC, eD, eE, eF, eG, aV, eH int32
	var eI, eJ, bQ, eK, al, eL, eM, eN, bR, eO, bS, am, an, ao, ap, aq int32
	var ar, as, bT, I, eP, eQ, eR, bU, eS, eT, eU, aW, at, bV, eV, bW int32
	var bX, aX, J, eW, au, eX, eY, eZ, e0, e1, V, e2, e3, e4, e5, e6 int32
	var aY, av, bY, aZ, bZ, e7, e8, e9, fa, fb, fc, fd, a0, fe, b0, a1 int32
	var a2, a3, ff, b1, fg, fh, K, fi, b2, fj, fk, b3, a4, fl, b4, fm int32
	var fn, b5, b6, b7, fo, fp, fq, fr, fs, ft, W, fu, fv, fw, b8, fx int32
	var a5, fy, fz, fA, fB, fC, fD, s, t, u, v, w, x, y, z, A int32
	var B, C, D, fE, fF, fG, fH, fI, fJ, g, fK, fL, fM int32
	var fN, fO float64
	var fP int64
	_ = fz
	d = 0
	b9 = m.G1
	if b9 == 2 {
		goto l
	}
	a6 = l0
	aw = d
	a7 = d
	ax = d
	X = d
	k = d
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
m:
	cq = m.G1
	if cq == 2 {
		goto n
	}
	j = d
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	L = a6
	f = a7
q:
	cz = m.G1
	a9 = 0
	if base.B2i32(cz == a9)|base.B2i32(j == a9) != 0 {
		goto r
	}
	h = ax
s:
	dl = m.G1
	if dl == 0 {
		goto t
	}
	c = L
	aJ = aw
	bw = X
u:
	dy = m.G1
	if dy == 0 {
		goto v
	}
	ag = aJ
	i = bw
w:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	aj = ag
y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	aR = aj
A:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	al = aR
C:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
	bR = al
E:
	eO = m.G1
	if eO == 0 {
		goto F
	}
	bS = bR
	am = k
	an = l
	ao = n
	ap = o
	aq = p
	ar = q
	as = r
G:
	bT = c
	I = bS
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto I
	}
	aX = bT
	J = I
J:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(j == 5) != 0 {
		goto K
	}
	a5 = aX
L:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(j == 6) != 0 {
		goto M
	}
N:
	fB = m.G1
	if fB == 0 {
		goto O
	}
b:
	fD = m.G1
	if fD == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 48
	cd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	co = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = ce
	aw = cp
	a7 = cf
	ax = cg
	X = ch
	k = ci
	l = cj
	n = ck
	o = cl
	p = cm
	q = cn
	r = co
	goto m
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = D
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = C
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 48
	m.StepsLeft = b
	return 0
n:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	j = cw
	goto o
p:
	cy = m.G0
	a8 = cy + -64
	m.G0 = a8
	L = 0
	f = a8
	goto q
r:
	E = 0
	cA = m.G1
	if cA == 2 {
		goto Q
	}
	Y = E
	ba = E
	bb = E
	bc = E
	bd = E
R:
	cK = m.G1
	if cK == 2 {
		goto S
	}
	Z = E
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	O = ba
	P = bb
	Q = bc
	aa = bd
V:
	cV = m.G1
	if cV == 0 {
		goto W
	}
	ab = Y
X:
	cW = m.G1
	bi = 0
	if base.B2i32(cW == bi)|base.B2i32(Z == bi) != 0 {
		goto Y
	}
	R = O
Z:
	cZ = m.G1
	if cZ == 0 {
		goto aa
	}
	F = ab
	bk = R
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ac = bk
ad:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(Z == 1) != 0 {
		goto ae
	}
	G = ac
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	az = P
ah:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(Z == 2) != 0 {
		goto ai
	}
	aA = F
aj:
	c8 = m.G1
	if c8 == 0 {
		goto ak
	}
al:
	bo = G
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		s = L
		t = aw
		u = ax
		v = X
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 0
		goto a
	}
	h = bp
	goto s
Q:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	cG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Y = cF
	ba = cJ
	bb = cG
	bc = cH
	bd = cI
	goto R
c:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aE
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aB
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aa
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bp = 0
	goto d
S:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	Z = cQ
	goto T
U:
	cS = m.G0
	be = cS - 16
	m.G0 = be
	bf = Y + 17
	bg = 24
	if uint32(bg) < uint32(bf) {
		goto ao
	}
	ay = bg
ap:
	m.StepsLeft = b - 1
	cT = Fn2931(m, ay)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	O = base.B2i32(cT == 0)
	P = ay
	Q = be
	aa = cU
	goto V
ao:
	ay = bf
	goto ap
W:
	if O != 0 {
		F = Y
		bk = O
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bh
	ab = bh
	goto X
Y:
	m.StepsLeft = b - 1
	cX = Fn2814(m, ab, aa, 5, P)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		aB = ab
		aC = O
		aD = P
		aE = 0
		goto c
	}
	R = cX
	goto Z
aa:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(R+16))) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bj
	bo = R
	goto am
ac:
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bl
	ac = bl
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn2814(m, ac, aa, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c3 = m.G1
	if c3 == bm {
		aB = F
		aC = ac
		aD = P
		aE = bm
		goto c
	}
	G = c2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(G+20))) = F
	*(*int64)(unsafe.Add(a, uint32(G+12))) = 0
	az = G + 16
	goto ah
ai:
	bn = 1
	m.StepsLeft = b - 1
	c6 = Fn2969(m, F, bn)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bn {
		aB = F
		aC = G
		aD = az
		aE = 2
		goto c
	}
	aA = c6
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(c9)
	goto al
an:
	m.G0 = Q + 16
	bp = bo
	goto d
t:
	bq = *(*int32)(unsafe.Add(a, _consts[21]))
	if bq == 0 {
		goto aq
	}
	ae = bq
	aG = X
ar:
	if ae != 0 {
		goto as
	}
at:
	af = ae
	aH = aG
e:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if dp == 1 {
		goto au
	}
av:
	if af == 0 {
		goto aw
	}
	bt = af + 328
ax:
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dv
ay:
	bv = aH
	aI = bu
az:
	dx = *(*int32)(unsafe.Add(a, uint32(aI+560)))
	c = aI
	aJ = base.B2i32(dx == 0)
	bw = bv
	goto u
aA:
	dw = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	bv = aG
	aI = dw
	goto az
aq:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ad
	dm = base.B2i32(ad == 0)
	if ad == 0 {
		af = L
		aH = dm
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	br = base.B2i32(aF == 0)
	if aF == 0 {
		af = L
		aH = br
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ae = dn
	aG = br
	goto ar
as:
	do = *(*int32)(unsafe.Add(a, _consts[37]))
	if do == 0 {
		goto aA
	}
	goto at
au:
	dq = *(*int32)(unsafe.Add(a, _consts[22]))
	bs = dq + 616
	dr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dr != 0 {
		bt = bs
		goto ax
	}
	goto av
aw:
	ds = *(*int32)(unsafe.Add(a, _consts[22]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+32)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+328)))
	bu = du
	goto ay
v:
	if aJ != 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if bx == 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+712)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dz
	ag = f + 48
	i = bx
	goto w
x:
	ah = 0
	dB = m.G1
	if dB == 2 {
		goto aB
	}
	aK = 16971965
	ai = ag
	by = ah
	aL = ah
	bz = ah
aC:
	dL = m.G1
	if dL == 2 {
		goto aD
	}
	aM = ah
aE:
	dS = m.G1
	if dS == 0 {
		goto aF
	}
	aO = by
	aP = bz
aG:
	dT = m.G1
	bB = 0
	if base.B2i32(dT == bB)|base.B2i32(aM == bB) != 0 {
		goto aH
	}
	H = aO
aI:
	dW = m.G1
	if dW == 0 {
		goto aJ
	}
	aQ = aL
aK:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aM == 1) != 0 {
		goto aL
	}
aM:
	d1 = m.G1
	if d1 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = 1
	eb = m.G1
	if eb == bJ {
		s = c
		t = ag
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bJ
		goto a
	}
	aj = bI
	goto y
aB:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	dH = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aK = dG
	ai = dK
	by = dH
	aL = dI
	bz = dJ
	goto aC
g:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bH
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aP
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	bI = 0
	goto f
aD:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aM = dR
	goto aE
aF:
	bA = m.G0
	aN = bA - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ai
	aO = bA
	aP = aN
	goto aG
aH:
	m.StepsLeft = b - 1
	dU = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bF = aO
		bG = aL
		bH = 0
		goto g
	}
	H = dU
	goto aI
aJ:
	bC = H + 16
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if dX&32 != 0 {
		goto aO
	}
	bD = bC
aP:
	aQ = bD
	goto aK
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dY
	goto aP
aL:
	m.StepsLeft = b - 1
	Fn5799(m, H, aQ, aK, ai)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d0 = m.G1
	if d0 == bE {
		bF = H
		bG = aQ
		bH = bE
		goto g
	}
	goto aM
aN:
	m.G0 = aP + 16
	bI = H
	goto f
z:
	m.StepsLeft = b - 1
	ed = Fn5987(m, h, aj)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = c
		t = aj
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
	aR = ed
	goto A
B:
	bK = 0
	eg = m.G1
	if eg == 2 {
		goto aQ
	}
	ak = 16973456
	aT = 120
	bL = bK
aR:
	eo = m.G1
	if eo == 2 {
		goto aS
	}
	bM = bK
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	aU = bL
aV:
	ex = m.G1
	bN = 0
	if base.B2i32(ex == bN)|base.B2i32(bM == bN) != 0 {
		goto aW
	}
	bP = ak
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eK = m.G1
	if eK == 1 {
		s = c
		t = aR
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
	al = bQ
	goto C
aQ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	em = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ak = el
	aT = em
	bL = en
	goto aR
aZ:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bO
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ak
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	bQ = 0
	goto h
aS:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bM = eu
	goto aT
aU:
	ew = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = ew
	goto aV
aW:
	bO = 0
	m.StepsLeft = b - 1
	ey = Fn5906(m, aU, ak, aT, bO)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aZ
	}
	bP = ey
	goto aX
aY:
	bQ = bP
	goto h
D:
	m.StepsLeft = b - 1
	eM = Fn5987(m, h, al)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = c
		t = al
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
	bR = eM
	goto E
F:
	bS = 0
	am = c + 568
	an = c + 588
	ao = f + 24
	ap = f + 32
	aq = c + 580
	ar = c + 584
	as = c + 576
	goto G
I:
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	eR = *(*int32)(unsafe.Add(a, uint32(an)))
	if eR == 0 {
		aW = I
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bU != eS {
		aW = I
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(as)))
	eU = base.I32_rem_u_s(eT+I, bU)
	aW = eU
i:
	at = eQ + aW*104
	bV = 16
	fN = *(*float64)(unsafe.Add(a, uint32(at+bV)))
	fO = *(*float64)(unsafe.Add(a, uint32(at+8)))
	fP = *(*int64)(unsafe.Add(a, uint32(at+92)))
	eV = *(*int32)(unsafe.Add(a, uint32(at+88)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	bW = f + bV
	*(*int64)(unsafe.Add(a, uint32(bW))) = fP
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_mul(fO, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = fN
	bX = I + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	aX = bW
	J = bX
	goto J
K:
	au = 0
	eX = m.G1
	if eX == 2 {
		goto a0
	}
	aY = 16965967
	av = f
	bY = au
	aZ = au
	bZ = au
a1:
	e7 = m.G1
	if e7 == 2 {
		goto a2
	}
	a0 = au
a3:
	fe = m.G1
	if fe == 0 {
		goto a4
	}
	a2 = bY
	a3 = bZ
a5:
	ff = m.G1
	b1 = 0
	if base.B2i32(ff == b1)|base.B2i32(a0 == b1) != 0 {
		goto a6
	}
	K = a2
a7:
	fi = m.G1
	if fi == 0 {
		goto a8
	}
	a4 = aZ
a9:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(a0 == 1) != 0 {
		goto ba
	}
bb:
	fn = m.G1
	if fn == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fx = m.G1
	if fx == 1 {
		s = aX
		t = J
		u = h
		v = i
		w = am
		x = an
		y = ao
		z = ap
		A = aq
		B = ar
		C = as
		D = 5
		goto a
	}
	a5 = b8
	goto L
a0:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 20
	e1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(V)))
	e3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aY = e2
	av = e6
	bY = e3
	aZ = e4
	bZ = e5
	goto a1
k:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = b7
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aY
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a3
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	b8 = 0
	goto j
a2:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	a0 = fd
	goto a3
a4:
	b0 = m.G0
	a1 = b0 - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = av
	a2 = b0
	a3 = a1
	goto a5
a6:
	m.StepsLeft = b - 1
	fg = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		b5 = a2
		b6 = aZ
		b7 = 0
		goto k
	}
	K = fg
	goto a7
a8:
	b2 = K + 16
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fj&32 != 0 {
		goto bd
	}
	b3 = b2
be:
	a4 = b3
	goto a9
bd:
	fk = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fk
	goto be
ba:
	m.StepsLeft = b - 1
	Fn5799(m, K, a4, aY, av)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fm = m.G1
	if fm == b4 {
		b5 = K
		b6 = a4
		b7 = b4
		goto k
	}
	goto bb
bc:
	m.G0 = a3 + 16
	b8 = K
	goto j
M:
	m.StepsLeft = b - 1
	fz = Fn5987(m, h, a5)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		s = a5
		t = J
		u = h
		v = i
		w = am
		x = an
		y = ao
		z = ap
		A = aq
		B = ar
		C = as
		D = 6
		goto a
	}
	goto N
O:
	fC = base.B2i32(J != i)
	if J != i {
		bT = fC
		I = J
		goto H
	}
	goto b
P:
	m.G0 = f - -64
	m.StepsLeft = b
	return h
}
func Fn3102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ck, cl, cm, cn, co, l, cp, cq, cr, cs, ct, cu, cv, cw, c int32
	var s, x, a7, av, aw, a8, y, cx, cy, cz, cA, cB, cC, cD, e, cE int32
	var cF, a9, cG, U, E, cH, ba, cI, bb, cJ, cK, ax, cL, d, cM, ay int32
	var F, cN, V, cO, bc, az, bd, cP, be, cQ, bf, aA, bg, cR, bh, aB int32
	var aC, W, X, cS, Y, cT, cU, cV, cW, cX, G, cY, cZ, c0, c1, c2 int32
	var t, H, bi, bj, bk, c3, c4, c5, c6, c7, c8, c9, I, da, db, dc int32
	var dd, bl, Z, n, aa, aD, de, bm, df, dg, o, dh, J, di, dj, bn int32
	var dk, dl, bo, aE, dm, dn, do, ab, dp, dq, dr, ac, ad, ae, af, ds int32
	var dt, du, dv, dw, dx, K, dy, dz, dA, bp, bq, dB, br, aF, ag, L int32
	var u, dC, aG, bs, bt, aH, aI, aJ, dD, bu, bv, bw, bx, by, bz, dE int32
	var bA, ah, aK, aL, aM, dF, bB, dG, dH, aN, bC, p, v, dI, dJ, N int32
	var dK, bD, dL, dM, dN, aO, dO, ai, dP, aj, dQ, bE, dR, dS, bF, dT int32
	var bG, ak, al, dU, bH, dV, dW, dX, aP, dY, am, dZ, O, d0, d1, bI int32
	var bJ, bK, bL, aQ, P, d2, an, d3, d4, d5, d6, d7, z, d8, d9, ea int32
	var eb, ec, ed, A, ao, ap, bM, bN, bO, ee, ef, eg, eh, ei, ej, ek int32
	var aR, el, em, aq, bP, bQ, en, eo, ep, ar, Q, aS, eq, bR, bS, er int32
	var es, q, et, eu, bT, B, aT, as, aU, ev, bU, bV, bW, bX, ew, bY int32
	var bZ, b0, b1, b2, ex, b3, ey, ez, b4, b5, b6, b7, b8, eA, eB, eC int32
	var eD, eE, eF, C, eG, eH, eI, b9, eJ, D, eK, eL, ca, aV, cb, eM int32
	var eN, at, eO, cc, eP, eQ, eR, eS, eT, R, eU, eV, eW, eX, eY, aW int32
	var aX, aY, aZ, cd, eZ, e0, e1, e2, e3, e4, e5, ce, e6, e7, cf, a0 int32
	var a1, cg, e8, e9, fa, ch, fb, a2, fc, ci, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, S, fm, fn, fo, fp, fq, T, a3, a4, a5, a6, fr, fs int32
	var ft, cj, au, fu, f, g, h, i, j, k, fv, fw, fx, fy, fz, fA int32
	var r, fB, fC, fD int32
	_ = fd
	w = 0
	ck = m.G1
	if ck == 2 {
		goto n
	}
	c = l0
	s = l1
	x = l2
	a7 = w
	av = w
	aw = w
	a8 = w
	y = w
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	e = w
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	U = a7
	E = a8
s:
	cH = m.G1
	if U != 0 {
		goto t
	}
	ba = 1
u:
	if ba != 0 {
		goto v
	}
	d = x
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	ay = U
	F = av
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	aB = ay
	aC = F
	W = aw
	X = y
A:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	br = W
C:
	aF = aB
	ag = aC
	L = X
	u = br
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	bt = aF
	aH = ag
	aI = u
	aJ = L
F:
	dD = m.G1
	if dD == 0 {
		goto G
	}
	bv = bt
H:
	bw = bv
	bx = aH
	by = aI
	bz = aJ
I:
	dE = m.G1
	if dE != 0 {
		goto J
	}
	bA = c
K:
	ah = bA
	aK = bx
	aL = by
	aM = bz
L:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	aN = ah
	bC = aK
	p = aL
	v = aM
P:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
	N = bC
R:
	dK = m.G1
	if N != 0 {
		goto S
	}
	bD = 1
T:
	if bD != 0 {
		goto U
	}
	ai = N
V:
	dP = m.G1
	if dP == 0 {
		goto W
	}
	aj = aN
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	bF = aj
Z:
	dT = m.G1
	if dT == 0 {
		goto aa
	}
	ak = bF
	al = ai
ab:
	dU = m.G1
	if ak != 0 {
		goto ac
	}
	bH = 1
ad:
	if bH != 0 {
		goto ae
	}
	am = d
af:
	dZ = m.G1
	if dZ == 0 {
		goto ag
	}
	aQ = ak
	P = al
ah:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	D = am
aj:
	eK = m.G1
	if eK == 0 {
		goto ak
	}
	at = aQ
al:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
an:
	fq = m.G1
	if fq == 0 {
		au = D
		goto c
	}
	T = D
	a3 = at
	a4 = P
	a5 = p
	a6 = v
f:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	cj = T
ap:
	au = cj
c:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 32
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cp
	s = cw
	x = cq
	a7 = cr
	av = cs
	aw = ct
	a8 = cu
	y = cv
	goto o
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = k
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = j
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 32
	m.StepsLeft = b
	return 0
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e = cD
	goto q
r:
	cF = m.G0
	a9 = cF - 16
	m.G0 = a9
	cG = *(*int32)(unsafe.Add(a, _consts[13]))
	U = base.B2i32(cG == x)
	E = a9
	goto s
t:
	ba = cH
	goto u
v:
	cI = m.G1
	bb = 0
	if base.B2i32(cI == bb)|base.B2i32(e == bb) != 0 {
		goto ar
	}
	ax = x
as:
	cL = m.G1
	if cL == 0 {
		au = ax
		goto c
	}
	d = ax
	goto w
ar:
	m.StepsLeft = b - 1
	cJ = Fn4438(m, c, s, x)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		f = x
		g = U
		h = av
		i = aw
		j = y
		k = 0
		goto a
	}
	ax = cJ
	goto as
x:
	ay = base.B2i32(c <= 0)
	F = 1
	goto y
z:
	if ay == 0 {
		goto at
	}
	aA = 0
	bg = 2
	if aA <= c {
		aF = aA
		ag = F
		L = y
		u = bg
		goto D
	}
	bw = aA
	bx = F
	by = bg
	bz = y
	goto I
g:
	aB = c - 1
	aC = base.B2i32(uint32(c) < 3)
	W = V
	X = bh
	goto A
au:
	cR = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bh = cR
	goto g
at:
	V = *(*int32)(unsafe.Add(a, uint32(c<<2+s-4)))
	cO = m.G0
	bc = 16
	az = cO - bc
	m.G0 = az
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bd
	cP = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	be = Fn6940(m, cP)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + bc
	cQ = base.B2i32(be == 0)
	if be == 0 {
		bt = cQ
		aH = F
		aI = V
		aJ = y
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	if bf&32768 != 0 {
		goto au
	}
	bh = int32(uint32(bf)>>16) & 15
	goto g
B:
	Y = 0
	cT = m.G1
	if cT == 2 {
		goto av
	}
	t = W
	H = X
	bi = Y
	bj = Y
	bk = Y
aw:
	c3 = m.G1
	if c3 == 2 {
		goto ax
	}
	I = Y
ay:
	da = m.G1
	if da == 0 {
		goto az
	}
	Z = H
	n = bi
	aa = bj
	aD = bk
aA:
	de = m.G1
	bm = 0
	if base.B2i32(de == bm)|base.B2i32(I == bm) != 0 {
		goto aB
	}
	o = Z
aC:
	dh = m.G1
	if dh == 0 {
		goto aD
	}
	J = aa
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
aG:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(I == 1) != 0 {
		goto aH
	}
d:
	dl = m.G1
	if dl == 0 {
		goto aI
	}
	aE = n
aJ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(I == 2) != 0 {
		goto aK
	}
	ab = aE
aL:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(I == 3) != 0 {
		goto aM
	}
aN:
	dr = m.G1
	if dr == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = 1
	dB = m.G1
	if dB == bq {
		f = d
		g = aB
		h = aC
		i = W
		j = X
		k = bq
		goto a
	}
	br = bp
	goto C
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	t = cY
	H = c2
	bi = cZ
	bj = c0
	bk = c1
	goto aw
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = af
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aD
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	bp = 0
	goto h
ax:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	I = c9
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	dc = Fn4410(m, t)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if 4 < uint32(H) {
		goto i
	}
	if uint32(H) <= 2 {
		goto i
	}
	bl = H<<3 + 20
aP:
	Z = bl
	n = dd
	aa = db&16384 | 8
	aD = dc
	goto aA
i:
	bl = 40
	goto aP
aB:
	m.StepsLeft = b - 1
	df = Fn2815(m, aD, aa, Z)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ac = Z
		ad = n
		ae = aa
		af = 0
		goto b
	}
	o = df
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = n
	J = base.B2i32(n == 0)
	goto aE
aF:
	if J != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2819(m, o, n)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dk = m.G1
	if dk == bn {
		ac = o
		ad = n
		ae = J
		af = bn
		goto b
	}
	goto d
aI:
	bo = o + 16
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	aE = bo
	goto aJ
aK:
	m.StepsLeft = b - 1
	dn = Fn3098(m, o, t)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ac = o
		ad = aE
		ae = J
		af = 2
		goto b
	}
	ab = dn
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn6862(m, ab, t)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		ac = o
		ad = ab
		ae = J
		af = 3
		goto b
	}
	goto aN
aO:
	bp = ab
	goto h
E:
	aG = base.B2i32(ag == 0)
	if ag == 0 {
		ah = aF
		aK = aG
		aL = u
		aM = L
		goto L
	}
	bs = base.B2i32(u != 2)
	if u != 2 {
		aN = bs
		bC = aG
		p = u
		v = L
		goto P
	}
	T = d
	a3 = bs
	a4 = aG
	a5 = u
	a6 = L
	goto f
G:
	bu = base.B2i32(c == 1)
	if c == 1 {
		T = d
		a3 = bu
		a4 = aH
		a5 = aI
		a6 = aJ
		goto f
	}
	bv = bu
	goto H
J:
	bA = bw
	goto K
M:
	bB = 1
	m.StepsLeft = b - 1
	Fn6954(m, ah, 0, bB)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == bB {
		f = d
		g = ah
		h = aK
		i = aL
		j = aM
		k = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dJ = *(*int32)(unsafe.Add(a, _consts[39]))
	N = dJ
	goto R
S:
	bD = dK
	goto T
U:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 3) != 0 {
		goto aQ
	}
	aO = N
aR:
	dO = m.G1
	if dO == 0 {
		goto aS
	}
aT:
	ai = aO
	goto V
aQ:
	m.StepsLeft = b - 1
	dM = Fn6292(m, 16778129, 8)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = d
		g = aN
		h = N
		i = p
		j = v
		k = 3
		goto a
	}
	aO = dM
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[39])) = aO
	goto aT
W:
	*(*int32)(unsafe.Add(a, _consts[40])) = ai
	aj = E + 8
	goto X
Y:
	bE = 1
	m.StepsLeft = b - 1
	dR = Fn1828(m, p, 18649344, bE, aj)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bE {
		f = d
		g = aj
		h = ai
		i = p
		j = v
		k = 4
		goto a
	}
	bF = dR
	goto Z
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ak = bG & 1
	al = bG
	goto ab
ac:
	bH = dU
	goto ad
ae:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 5) != 0 {
		goto aU
	}
	aP = d
aV:
	dY = m.G1
	if dY == 0 {
		au = aP
		goto c
	}
	am = aP
	goto af
aU:
	m.StepsLeft = b - 1
	dW = Fn4438(m, c, s, d)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		f = d
		g = ak
		h = al
		i = p
		j = v
		k = 5
		goto a
	}
	aP = dW
	goto aV
ag:
	O = al >> 1
	d0 = base.B2i32(4 < uint32(O))
	if 4 < uint32(O) {
		bJ = d0
		goto j
	}
	d1 = base.B2i32(uint32(O) <= 2)
	if uint32(O) <= 2 {
		bJ = d1
		goto j
	}
	bI = O << 3
	bK = bI
	bL = bI + 20
aW:
	aQ = bK
	P = bL
	goto ah
j:
	bK = bJ
	bL = 40
	goto aW
ai:
	an = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	A = am
	ao = 8
	ap = P
	bM = an
	bN = an
	bO = an
aY:
	ee = m.G1
	if ee == 2 {
		goto aZ
	}
	aR = an
a0:
	el = m.G1
	if el == 0 {
		goto a1
	}
	ar = bM
	Q = bN
	aS = bO
a2:
	eq = m.G1
	bR = 0
	if base.B2i32(eq == bR)|base.B2i32(aR == bR) != 0 {
		goto a3
	}
	q = ap
a4:
	et = m.G1
	eu = m.G1
	if eu != 0 {
		goto a5
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if q&3 != 0 {
		aT = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&31 != 26 {
		aT = B
		goto e
	}
	if B&127002 == 53274 {
		aT = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B & -131078
	bV = B
	bW = bT
	bX = Q
a6:
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bY = bV
	bZ = bW
	b0 = bX
	b1 = base.B2i32(ew&64 == 0)
a7:
	if b1 != 0 {
		goto a8
	}
	b2 = 1
a9:
	if b2 != 0 {
		goto ba
	}
bb:
	ez = m.G1
	if ez == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eJ = m.G1
	if eJ == 1 {
		f = am
		g = aQ
		h = P
		i = p
		j = v
		k = 6
		goto a
	}
	D = b9
	goto aj
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 24
	d7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = d8
	ao = ed
	ap = d9
	bM = ea
	bN = eb
	bO = ec
	goto aY
l:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = b8
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aS
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 24
	b9 = 0
	goto k
aZ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aR = ek
	goto a0
a1:
	em = m.G0
	aq = em - 16
	m.G0 = aq
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bP
	bQ = 12
	en = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+bQ)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+328)))
	ar = aq
	Q = ep
	aS = aq + bQ
	goto a2
a3:
	bS = 1
	m.StepsLeft = b - 1
	er = Fn2812(m, Q, A, ao, bS, ap, aS)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == bS {
		b4 = A
		b5 = ao
		b6 = ap
		b7 = Q
		b8 = 0
		goto l
	}
	q = er
	goto a4
a5:
	bY = A
	bZ = ao
	b0 = Q
	b1 = A
	goto a7
e:
	as = int32(uint32(bT-12) >> 2)
	aU = 127
	ev = base.B2i32(uint32(as) < uint32(aU))
	if uint32(as) < uint32(aU) {
		goto bd
	}
	bU = aU
be:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = bU<<19 | 1610612736
	bV = aT
	bW = as
	bX = ev
	goto a6
bd:
	bU = as
	goto be
a8:
	b2 = et
	goto a9
ba:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aR == 1) != 0 {
		goto bf
	}
bg:
	goto bb
bf:
	m.StepsLeft = b - 1
	Fn2813(m, q)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	ey = m.G1
	if ey == b3 {
		b4 = bY
		b5 = bZ
		b6 = q
		b7 = b0
		b8 = b3
		goto l
	}
	goto bg
bc:
	m.G0 = ar + 16
	b9 = q
	goto k
ak:
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 2
	eL = m.G0
	ca = 16
	aV = eL - ca
	m.G0 = aV
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cb
	eM = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	eN = Fn6940(m, eM)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + ca
	at = base.B2i32(eN != 0)
	goto al
am:
	cc = 0
	eP = m.G1
	if eP == 2 {
		goto bh
	}
	aW = D
	aX = c
	aY = s
	aZ = at
	cd = cc
bi:
	eZ = m.G1
	if eZ == 2 {
		goto bj
	}
	ce = cc
bk:
	e6 = m.G1
	if e6 == 0 {
		goto bl
	}
	a2 = cd
bm:
	fc = m.G1
	ci = 0
	if base.B2i32(fc == ci)|base.B2i32(ce == ci) != 0 {
		goto bn
	}
bo:
	ff = m.G1
	if ff == 0 {
		goto bp
	}
m:
	fp = m.G1
	if fp == 1 {
		f = D
		g = at
		h = P
		i = p
		j = v
		k = 7
		goto a
	}
	goto an
bh:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	eV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aW = eU
	aX = eV
	aY = eW
	aZ = eX
	cd = eY
	goto bi
bq:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aW
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a2
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	goto m
bj:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	ce = e5
	goto bk
bl:
	e7 = m.G0
	cf = 16
	a0 = e7 - cf
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	cg = a1 + 8
	e8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	e9 = Fn6941(m, e8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1+80))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(fa+cf)))
	fb = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = fb | 2048
	a2 = a0
	goto bm
bn:
	m.StepsLeft = b - 1
	fd = Fn7122(m, aW, 3281, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bq
	}
	goto bo
bp:
	m.G0 = a2 + 16
	goto m
ao:
	m.StepsLeft = b - 1
	fs = Fn4438(m, c, s, T)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		f = T
		g = a3
		h = a4
		i = a5
		j = a6
		k = 8
		goto a
	}
	cj = fs
	goto ap
aq:
	m.G0 = E + 16
	m.StepsLeft = b
	return au
}
func Fn3144(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, bp, bq, br, bs, bt, o, bu, bv, bw, bx, by, bz, b, aq, ar int32
	var H, d, as, bA, bB, bC, bD, bE, bF, bG, j, bH, bI, at, au, p int32
	var h, k, bJ, Y, C, I, bK, av, bL, aw, bM, bN, bO, ax, l, bP int32
	var q, bQ, Z, aa, J, ay, az, bR, bS, bT, ab, aA, aB, ac, aC, aD int32
	var aE, ad, aF, ae, af, e, bU, D, bV, bW, bX, bY, bZ, r, b0, b1 int32
	var b2, b3, b4, b5, s, K, L, aG, aH, aI, b6, b7, b8, b9, ca, cb int32
	var cc, ag, cd, ce, N, aJ, aK, cf, cg, ch, O, E, ah, ci, aL, aM int32
	var cj, ck, i, cl, cm, aN, t, ai, P, aj, cn, aO, aP, aQ, aR, co int32
	var aS, aT, aU, aV, aW, cp, aX, cq, cr, aY, aZ, a0, a1, a2, cs, ct int32
	var cu, cv, cw, cx, u, cy, cz, cA, a3, a4, cB, f, cC, cD, a5, cE int32
	var a6, g, F, cF, cG, cH, cI, cJ, cK, cL, cM, ak, cN, cO, cP, a7 int32
	var a8, Q, R, S, T, cQ, cR, cS, al, cT, cU, a9, ba, bb, bc, cV int32
	var U, V, W, X, cW, cX, cY, bd, be, bf, bg, cZ, c0, am, c1, c2 int32
	var c3, v, w, x, y, z, A, c4, c5, c6, c7, c8, c9, B, da, db int32
	var dc int32
	var an, bh, G, bi, bj, ao, bk, bl, bm, bn, bo, dd, de, df, dg, dh int64
	var ap int64
	_ = cG
	n = 0
	bp = m.G1
	if bp == 2 {
		goto g
	}
	b = l0
	aq = n
	ar = n
	H = n
	d = n
	as = n
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	j = n
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	p = aq
	h = ar
	k = as
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	C = p
	I = H
n:
	bK = m.G1
	if C != 0 {
		goto o
	}
	av = 1
p:
	if av != 0 {
		goto q
	}
	l = h
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	q = C
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	af = l
	e = I
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	f = q
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	g = af
	F = d
z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
D:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	a8 = f
H:
	Q = a8
	R = g
	S = e
	T = F
b:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
J:
	a9 = Q
	ba = R
	bb = S
	bc = T
K:
	cV = m.G1
	if cV == 0 {
		goto L
	}
	U = a9
	V = ba
	W = bb
	X = bc
d:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	bd = U
	be = V
	bf = W
	bg = X
P:
	cZ = m.G1
	if cZ == 0 {
		goto Q
	}
	am = b
R:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	c3 = m.G1
	if c3 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	by = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = bu
	aq = bz
	ar = bv
	H = bw
	d = bx
	as = by
	goto h
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = A
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = c
	return 0
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = bG
	goto j
k:
	bI = m.G0
	at = bI - 16
	m.G0 = at
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	p = au & 16777216
	h = au
	k = at
	goto l
m:
	if p != 0 {
		a9 = p
		ba = h
		bb = H
		bc = d
		goto K
	}
	if b == 0 {
		U = p
		V = h
		W = H
		X = d
		goto d
	}
	Y = b & 3
	if Y|h&2048 != 0 {
		U = p
		V = h
		W = Y
		X = d
		goto d
	}
	C = base.B2i32(h&16415 != 16389)
	I = Y
	goto n
o:
	av = bK
	goto p
q:
	bL = m.G1
	aw = 0
	if base.B2i32(bL == aw)|base.B2i32(j == aw) != 0 {
		goto V
	}
W:
	bN = m.G1
	if bN != 0 {
		goto X
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = bO
Y:
	l = ax
	goto r
V:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		v = b
		w = C
		x = h
		y = I
		z = d
		A = 0
		goto a
	}
	goto W
X:
	ax = h
	goto Y
s:
	if 33554432 <= uint32(l) {
		bd = C
		be = l
		bf = I
		bg = d
		goto P
	}
	q = l & 32768
	goto t
u:
	if q == 0 {
		goto Z
	}
	aF = b + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if ae == 0 {
		goto aa
	}
	af = ae
	e = aF
	goto v
Z:
	Z = int32(uint32(l)>>20) & 15
	if Z == 0 {
		Q = q
		R = l
		S = Z
		T = d
		goto b
	}
	aa = b + 20
	J = b + 16
	ay = Z
	az = d
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bR != 0 {
		goto ac
	}
	ac = az
ad:
	aC = 1
	aD = J + aC
	aE = aa + 8
	ad = ay - aC
	if ad != 0 {
		aa = aE
		J = aD
		ay = ad
		az = ac
		goto ab
	}
	Q = aE
	R = aD
	S = ad
	T = ac
	goto b
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	bT = *(*int32)(unsafe.Add(a, _consts[43]))
	an = base.I64_extend_i32_u(bT+bS) + 2198850233
	bh = 0
	G = 32
	bi = 772520036
	bj = int64(uint64(an) >> (uint(G) % 64))
	ao = 4294967295
	bk = 3924458997
	bl = an & ao
	bm = bk * bl
	bn = int64(uint64(bm)>>(uint(G)%64)) + bk*bj
	bo = bl*bi + bn&ao
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = an*bh + bh + bi*bj + int64(uint64(bn)>>(uint(G)%64)) + int64(uint64(bo)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(k))) = bm&ao | bo<<(uint(G)%64)
	dd = *(*int64)(unsafe.Add(a, uint32(k)+8))
	de = *(*int64)(unsafe.Add(a, uint32(k)))
	ab = base.I32_wrap_i64(dd^de) & 255
	aA = 1
	if uint32(aA) < uint32(ab) {
		goto ae
	}
	aB = aA
af:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aB)
	ac = ab
	goto ad
ae:
	aB = ab
	goto af
aa:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 17891568
	Q = q
	R = ae
	S = aF
	T = d
	goto b
w:
	D = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	s = D
	K = 8
	L = 40
	aG = D
	aH = D
	aI = D
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	ag = D
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	O = aG
	E = aH
	ah = aI
al:
	ci = m.G1
	aL = 0
	if base.B2i32(ci == aL)|base.B2i32(ag == aL) != 0 {
		goto am
	}
	i = L
an:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if i&3 != 0 {
		ai = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t&31 != 26 {
		ai = t
		goto c
	}
	if t&127002 == 53274 {
		ai = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t & -131078
	aP = t
	aQ = aN
	aR = E
ap:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	aS = aP
	aT = aQ
	aU = aR
	aV = base.B2i32(co&64 == 0)
aq:
	if aV != 0 {
		goto ar
	}
	aW = 1
as:
	if aW != 0 {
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
e:
	a4 = 1
	cB = m.G1
	if cB == a4 {
		v = b
		w = q
		x = af
		y = e
		z = d
		A = a4
		goto a
	}
	f = a3
	goto x
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = b0
	K = b5
	L = b1
	aG = b2
	aH = b3
	aI = b4
	goto ah
f:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = a2
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ah
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	a3 = 0
	goto e
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ag = cc
	goto aj
ak:
	ce = m.G0
	N = ce - 16
	m.G0 = N
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aJ
	aK = 12
	cf = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aK)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	O = N
	E = ch
	ah = N + aK
	goto al
am:
	aM = 1
	m.StepsLeft = c - 1
	cj = Fn2812(m, E, s, K, aM, L, ah)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == aM {
		aY = s
		aZ = K
		a0 = L
		a1 = E
		a2 = 0
		goto f
	}
	i = cj
	goto an
ao:
	aS = s
	aT = K
	aU = E
	aV = s
	goto aq
c:
	P = int32(uint32(aN-12) >> 2)
	aj = 127
	cn = base.B2i32(uint32(P) < uint32(aj))
	if uint32(P) < uint32(aj) {
		goto aw
	}
	aO = aj
ax:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aO<<19 | 1610612736
	aP = ai
	aQ = P
	aR = cn
	goto ap
aw:
	aO = P
	goto ax
ar:
	aW = cl
	goto as
at:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ag == 1) != 0 {
		goto ay
	}
az:
	goto au
ay:
	m.StepsLeft = c - 1
	Fn2813(m, i)
	a = m.M
	c = m.StepsLeft
	aX = 1
	cq = m.G1
	if cq == aX {
		aY = aS
		aZ = aT
		a0 = i
		a1 = aU
		a2 = aX
		goto f
	}
	goto az
av:
	m.G0 = O + 16
	a3 = i
	goto e
y:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cD | 16777216
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5&32768 == 0 {
		goto aA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a6 = cE
aB:
	g = f + 16
	F = a6
	goto z
aA:
	a6 = int32(uint32(a5)>>16) & 15
	goto aB
A:
	m.StepsLeft = c - 1
	cG = Fn5804(m, g, 17891568, F)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		v = b
		w = f
		x = g
		y = e
		z = F
		A = 2
		goto a
	}
	goto B
C:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ | 32768
	goto D
E:
	m.StepsLeft = c - 1
	Fn3086(m, b, 1933, f)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		v = b
		w = f
		x = g
		y = e
		z = F
		A = 3
		goto a
	}
	goto F
G:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak&32768 != 0 {
		goto aC
	}
	a7 = ak
aD:
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 | 32768
	df = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dh
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ap
	a8 = ak
	goto H
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(e+20)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(5 <= uint32(cO)) {
	}
	m.StepsLeft = c - 1
	Fn2967(m, cN)
	a = m.M
	c = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = cP
	goto aD
I:
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR | 16777216
	cS = m.G0
	al = cS - 16
	m.G0 = al
	cT = *(*int32)(unsafe.Add(a, _consts[21]))
	if cT == 0 {
		goto aE
	}
aF:
	m.G0 = al + 16
	goto J
aE:
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cU
	goto aF
L:
	m.G0 = k + 16
	m.StepsLeft = c
	return b
M:
	m.StepsLeft = c - 1
	Fn2455(m, b)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		v = b
		w = U
		x = V
		y = W
		z = X
		A = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	c0 = *(*int32)(unsafe.Add(a, _consts[42]))
	am = c0
	goto R
S:
	m.StepsLeft = c - 1
	Fn2345(m, am, 16828621, 0)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		v = am
		w = bd
		x = be
		y = bf
		z = bg
		A = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bX, bY, bZ, b0, b1, r, b2, b3, b4, b5, b6, b7, b8, e, d int32
	var c, g, aT, w, aU, b9, ca, cb, cc, cd, ce, cf, f, cg, ch, aV int32
	var L, h, ci, aW, cj, aX, al, ck, cl, cm, cn, co, aY, cp, cq, aZ int32
	var a0, cr, cs, ct, cu, cv, cw, cx, a1, cy, cz, am, a2, an, ao, cA int32
	var a3, cB, cC, cD, cE, cF, cG, cH, cI, a4, cJ, cK, cL, cM, cN, cO int32
	var N, cP, cQ, a5, O, cR, ap, cS, cT, aq, cU, ar, as, cV, a6, cW int32
	var s, A, cX, a7, cY, at, cZ, c0, c1, c2, c3, a8, c4, c5, a9, au int32
	var c6, c7, c8, c9, da, db, dc, ba, dd, de, av, df, bb, dg, dh, P int32
	var di, bc, dj, dk, aw, ax, dl, dm, dn, do, dp, dq, bd, dr, ds, dt int32
	var be, du, B, dv, dw, dx, dy, dz, dA, dB, bf, dC, dD, C, ay, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bg, dM, dN, dO, dP, bh, dQ, dR, dS int32
	var dT, dU, dV, bi, dW, dX, dY, dZ, D, d0, d1, d2, bj, bk, d3, d4 int32
	var Q, bl, bm, bn, bo, d5, R, S, az, aA, d6, d7, d8, aB, d9, t int32
	var u, aC, aD, ea, bp, eb, T, U, ec, V, ed, ee, ef, eg, eh, aE int32
	var ei, ej, ek, i, E, bq, el, em, en, eo, ep, eq, er, aF, es, x int32
	var et, eu, br, bs, bt, W, X, ev, aG, bu, ew, bv, ex, ey, ez, bw int32
	var eA, bx, by, Y, Z, eB, bz, eC, eD, bA, bB, bC, eE, eF, eG, eH int32
	var eI, eJ, aH, eK, eL, eM, bD, eN, aI, eO, aa, eP, eQ, ab, eR, F int32
	var eS, eT, eU, eV, eW, G, eX, eY, eZ, e0, j, H, bE, bF, e1, e2 int32
	var e3, e4, e5, e6, e7, aJ, e8, e9, aK, bG, aL, y, aM, fa, fb, bH int32
	var bI, bJ, ac, ad, fc, aN, bK, fd, bL, fe, ff, fg, bM, fh, bN, bO int32
	var ae, af, fi, bP, fj, fk, bQ, bR, bS, fl, fm, fn, fo, fp, fq, I int32
	var fr, fs, ft, bT, fu, aO, fv, fw, ag, ah, fx, fy, fz, aP, fA, aQ int32
	var z, fB, bU, aR, bV, aS, fC, fD, fE, ai, fF, k, l, n, o, p int32
	var q, fG, fH, fI, fJ, fK, fL, v, fM, fN, fO int32
	var fP, fQ, J, fR, aj, fS, ak, bW int64
	_ = dM
	K = 0
	bX = m.G1
	if bX == 2 {
		goto p
	}
	e = l0
	d = l1
	c = l2
	g = l3
	aT = K
	w = K
	aU = K
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	f = K
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	L = aT
	h = aU
u:
	ci = m.G1
	if L != 0 {
		goto v
	}
	aW = 1
w:
	if aW == 0 {
		ai = d
		goto b
	}
	cj = m.G1
	aX = 0
	if base.B2i32(cj == aX)|base.B2i32(f == aX) != 0 {
		goto x
	}
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	N = L
A:
	cP = m.G1
	if cP == 0 {
		goto B
	}
	O = N
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	aq = w
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
G:
	ar = O
	as = aq
e:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	s = ar
	A = as
I:
	cX = m.G1
	if A != 0 {
		goto J
	}
	a7 = 1
K:
	if a7 != 0 {
		goto L
	}
	D = A
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
	R = e
	S = d
	az = g
	aA = s
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	aB = S
S:
	d9 = m.G1
	if d9 == 0 {
		ai = aB
		goto b
	}
	t = R
	u = aB
	aC = az
	aD = aA
f:
	ea = m.G1
	if ea == 0 {
		goto T
	}
	T = aC
	U = aD
U:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	aI = U
W:
	eO = m.G1
	if eO != 0 {
		goto X
	}
	aa = base.B2i32(aI == 0)
Y:
	eP = m.G1
	if eP == 0 {
		goto Z
	}
	ab = T
aa:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	aO = ab
ac:
	fv = m.G1
	if fv == 0 {
		goto ad
	}
	ag = t
	ah = u
ae:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	aP = ah
ag:
	fA = m.G1
	if fA == 0 {
		ai = aP
		goto b
	}
	aQ = ag
	z = aP
g:
	fB = m.G1
	if fB == 0 {
		goto ah
	}
ai:
	ai = z
b:
	fF = m.G1
	if fF == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = b2
	d = b8
	c = b3
	g = b4
	aT = b5
	w = b6
	aU = b7
	goto q
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = h
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 28
	m.StepsLeft = b
	return 0
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto s
t:
	ch = m.G0
	aV = ch - 16
	m.G0 = aV
	L = base.B2i32(d <= 0)
	h = aV
	goto u
v:
	aW = ci
	goto w
x:
	al = 0
	ck = m.G1
	if ck == 2 {
		goto ak
	}
	aZ = al
	a0 = al
al:
	cr = m.G1
	if cr == 2 {
		goto am
	}
	a1 = al
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	an = aZ
	ao = a0
ap:
	cA = m.G1
	a3 = 0
	if base.B2i32(cA == a3)|base.B2i32(a1 == a3) != 0 {
		goto aq
	}
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
h:
	cM = m.G1
	if cM == 1 {
		k = e
		l = d
		n = g
		o = L
		p = w
		q = 0
		goto a
	}
	goto y
ak:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aY)))
	cq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = cq
	a0 = cp
	goto al
at:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ao
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = an
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
am:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a1 = cx
	goto an
ao:
	cz = m.G0
	am = cz - 16
	m.G0 = am
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	an = a2
	ao = am
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn6440(m, an)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto at
	}
	goto ar
as:
	m.G0 = ao + 16
	goto h
z:
	cO = *(*int32)(unsafe.Add(a, uint32(c+32)))
	N = cO
	goto A
B:
	if N != 0 {
		ar = N
		as = w
		goto e
	}
	if g == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 8192
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	O = c + 32
	goto C
au:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	a5 = cQ & 8
	if a5 != 0 {
		ar = a5
		as = w
		goto e
	}
	goto av
D:
	ap = 1
	m.StepsLeft = b - 1
	cS = Fn2889(m, 8192, ap)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == ap {
		k = e
		l = d
		n = g
		o = O
		p = w
		q = ap
		goto a
	}
	aq = cS
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	goto G
H:
	a6 = c + 124
	cW = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a6
	A = base.B2i32(cW != 2)
	goto I
J:
	a7 = cX
	goto K
L:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	B = A
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
az:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
aB:
	D = B
	goto M
aw:
	at = 0
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	a9 = at
	au = at
aD:
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	ba = at
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	av = a9
aH:
	df = m.G1
	bb = 0
	if base.B2i32(df == bb)|base.B2i32(ba == bb) != 0 {
		goto aI
	}
	P = au
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	du = m.G1
	if du == 1 {
		k = e
		l = d
		n = g
		o = s
		p = A
		q = 2
		goto a
	}
	B = be
	goto ax
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = c4
	au = c5
	goto aD
aL:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = av
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = au
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	be = 0
	goto i
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ba = dc
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, _consts[44]))
	av = de
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn2825(m, av, 24, 18007488)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aL
	}
	P = dg
	goto aJ
aK:
	bc = P + 20
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if dj&1 == 0 {
		goto aM
	}
	aw = bc
aN:
	ax = aw + 16
	*(*int32)(unsafe.Add(a, uint32(aw+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = ax
	be = P
	goto i
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	aw = dk
	goto aN
ay:
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	goto az
aA:
	dx = m.G1
	if dx == 2 {
		goto aO
	}
	C = B
	ay = 1
aP:
	dE = m.G1
	dF = m.G1
	if dF == 2 {
		goto aQ
	}
	bg = 0
aR:
	if base.B2i32(dE == 0)|base.B2i32(bg == 0) != 0 {
		goto aS
	}
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
j:
	dZ = m.G1
	if dZ == 1 {
		k = e
		l = d
		n = g
		o = s
		p = B
		q = 3
		goto a
	}
	goto aB
aO:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	C = dC
	ay = dD
	goto aP
aV:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = C
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ay
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto j
aQ:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bg = dL
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn2373(m, C, 18007488)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aV
	}
	goto aT
aU:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if ay != 0 {
		goto aW
	}
	bh = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(C))) = dP&-8193 | bh
	goto j
aW:
	bh = 8192
	goto aX
N:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto O
P:
	if g == 0 {
		goto aY
	}
aZ:
	bk = *(*int32)(unsafe.Add(a, uint32(c+32)))
	d3 = base.B2i32(bk == 0)
	if bk == 0 {
		t = e
		u = d
		aC = d3
		aD = s
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	Q = d4 + d
	bl = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bm = base.B2i32(Q < bl)
	if Q < bl {
		t = e
		u = d
		aC = bm
		aD = Q
		goto f
	}
	bn = bm
	bo = Q
a0:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+124)))
	R = d5
	S = h + 4
	az = bn
	aA = bo
	goto Q
aY:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	bj = d2 & 24
	if bj != 0 {
		bn = bj
		bo = s
		goto a0
	}
	goto aZ
R:
	m.StepsLeft = b - 1
	d7 = Fn6386(m, R, 2133, S)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = R
		l = S
		n = az
		o = aA
		p = D
		q = 4
		goto a
	}
	aB = d7
	goto S
T:
	bp = c + 124
	eb = *(*int32)(unsafe.Add(a, uint32(bp)))
	T = bp
	U = eb
	goto U
V:
	V = 0
	ed = m.G1
	if ed == 2 {
		goto a1
	}
	i = U
	E = V
	bq = V
a2:
	el = m.G1
	if el == 2 {
		goto a3
	}
	aF = V
a4:
	es = m.G1
	if es != 0 {
		goto a5
	}
	x = base.B2i32(i == 0)
a6:
	et = m.G1
	if et == 0 {
		goto a7
	}
	bt = V
	W = E
	X = x
a8:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
ba:
	ew = m.G1
	bv = 0
	if base.B2i32(ew == bv)|base.B2i32(aF == bv) != 0 {
		goto bb
	}
bc:
	ey = m.G1
	if ey == 0 {
		goto bd
	}
be:
	ez = m.G1
	if ez == 0 {
		goto bf
	}
	Y = W
	Z = X
c:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aF == 1) != 0 {
		goto bg
	}
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eN = m.G1
	if eN == 1 {
		k = t
		l = u
		n = T
		o = U
		p = D
		q = 5
		goto a
	}
	aI = bD
	goto W
a1:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	ej = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	i = ei
	E = ek
	bq = ej
	goto a2
l:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bC
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = i
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bA
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	bD = 0
	goto k
a3:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aF = er
	goto a4
a5:
	x = bq
	goto a6
a7:
	if x != 0 {
		Y = E
		Z = x
		goto c
	}
	if i&3 != 0 {
		Y = E
		Z = x
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if eu&31 != 12 {
		Y = E
		Z = x
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bs = br & -2
	bt = bs
	W = br
	X = bs
	goto a8
a9:
	aG = bt
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 18007488 {
		goto be
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aG+52)))
	if bu != 0 {
		aG = bu
		goto bj
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2371(m, X, 18007488)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bA = W
		bB = X
		bC = 0
		goto l
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bw = i + 20
	if W&1 != 0 {
		goto bk
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = eA
bl:
	fP = *(*int64)(unsafe.Add(a, uint32(bx)))
	if fP == 0 {
		goto bm
	}
	by = 6
bn:
	bD = by
	goto k
bk:
	bx = bw
	goto bl
bm:
	by = 0
	goto bn
bg:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16782005)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eC = m.G1
	if eC == bz {
		bA = Y
		bB = Z
		bC = bz
		goto l
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aa = aI
	goto Y
Z:
	if aa != 0 {
		aQ = t
		z = u
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	ab = eQ
	goto aa
ab:
	F = 0
	eS = m.G1
	if eS == 2 {
		goto bo
	}
	j = ab
	H = F
	bE = F
	bF = F
	J = 0
bp:
	e1 = m.G1
	if e1 == 2 {
		goto bq
	}
	aJ = F
br:
	e8 = m.G1
	if e8 == 0 {
		goto bs
	}
	aL = F
	y = bE
	aM = bF
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	bJ = aL
	ac = H
	ad = y
	aj = J
bv:
	fc = m.G1
	if fc == 0 {
		goto bw
	}
bx:
	fd = m.G1
	bL = 0
	if base.B2i32(fd == bL)|base.B2i32(aJ == bL) != 0 {
		goto by
	}
bz:
	ff = m.G1
	if ff == 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	ae = ac
	af = ad
	ak = aj
d:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aJ == 1) != 0 {
		goto bD
	}
bE:
	fk = m.G1
	if fk == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fu = m.G1
	if fu == 1 {
		k = t
		l = u
		n = ab
		o = aa
		p = D
		q = 6
		goto a
	}
	aO = bT
	goto ac
bo:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(G)))
	eY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(G)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	j = eX
	H = e0
	bE = eY
	bF = eZ
	J = fQ
	goto bp
n:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bS
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bQ
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	bT = 0
	goto m
bq:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aJ = e7
	goto br
bs:
	e9 = m.G0
	aK = e9 - 16
	m.G0 = aK
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bG
	aL = bG
	y = base.B2i32(j == 0)
	aM = aK
	goto bt
bu:
	if y != 0 {
		ae = H
		af = y
		ak = J
		goto d
	}
	if j&3 != 0 {
		ae = H
		af = y
		ak = J
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb&31 != 12 {
		ae = H
		af = y
		ak = J
		goto d
	}
	fR = *(*int64)(unsafe.Add(a, uint32(aL+32)))
	bH = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bI = bH & -2
	bJ = bI
	ac = bH
	ad = bI
	aj = fR
	goto bv
bw:
	aN = bJ
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 18007488 {
		goto bB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bK != 0 {
		aN = bK
		goto bG
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2371(m, ad, 18007488)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bQ = ac
		bR = ad
		bW = aj
		bS = 0
		goto n
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	bM = j + 20
	if ac&1 != 0 {
		goto bH
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = fh
bI:
	fS = *(*int64)(unsafe.Add(a, uint32(bN)))
	m.G0 = aM + 16
	if aj == fS {
		goto bJ
	}
	bO = 0
bK:
	bT = bO
	goto m
bH:
	bN = bM
	goto bI
bJ:
	bO = 6
	goto bK
bD:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16782005)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fj = m.G1
	if fj == bP {
		bQ = ae
		bR = af
		bW = ak
		bS = bP
		goto n
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if aO != 0 {
		aQ = t
		z = u
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c+124)))
	ag = fw
	ah = h + 4
	goto ae
af:
	m.StepsLeft = b - 1
	fy = Fn6386(m, ag, 2134, ah)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = ag
		l = ah
		n = aO
		o = aa
		p = D
		q = 7
		goto a
	}
	aP = fy
	goto ag
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bU != 0 {
		goto bL
	}
bM:
	aS = c + 40
	if z != 0 {
		goto bN
	}
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = z + fE
	goto ai
bL:
	aR = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if aR == 0 {
		goto o
	}
	if aR == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+32)))
	base.MemoryCopy(m, bV, bV+bU, aR)
o:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 0
	goto bM
bN:
	fC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fD = *(*int32)(unsafe.Add(a, uint32(aS)))
	base.MemoryCopy(m, fC+fD, aQ, z)
	goto bO
aj:
	m.G0 = h + 16
	m.StepsLeft = b
	return ai
}
func Fn3450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, br, bs, bt, bu, bv, q, bw, bx, by, bz, bA, n, E, F, aF int32
	var aG, bB, bC, bD, bE, bF, bG, bH, f, bI, bJ, G, e, ag, bK, aH int32
	var H, bL, bM, bN, bO, bP, ah, bQ, bR, bS, r, aI, aJ, bT, bU, bV int32
	var bW, bX, bY, bZ, s, b0, b1, aK, aL, k, aM, t, b2, b3, b4, aN int32
	var b5, b6, ai, b7, I, b8, u, b9, ca, aO, cb, J, cc, aP, cd, K int32
	var ce, cf, cg, aQ, ch, aj, ci, cj, ck, L, N, O, cl, cm, cn, co int32
	var cp, cq, ak, cr, cs, ct, cu, cv, aR, al, cw, P, cx, cy, aS, cz int32
	var c, cA, cB, aT, aU, aV, aW, cC, Q, cD, R, aX, am, v, cE, cF int32
	var cG, an, cH, aY, cI, aZ, cJ, o, a0, cK, l, a1, cL, S, T, a2 int32
	var w, ao, cM, ap, cN, cO, cP, cQ, cR, a3, cS, cT, a4, a5, cU, cV int32
	var cW, cX, cY, cZ, c0, a6, c1, c2, a7, c3, aq, U, c4, a8, ar, as int32
	var a9, c5, x, c6, c7, V, c8, ba, at, c9, bb, y, bc, da, db, dc int32
	var dd, de, df, dg, dh, bd, di, dj, dk, dl, be, dm, W, dn, bf, do int32
	var dp, d, dq, dr, ds, X, bg, au, z, dt, du, dv, av, dw, bh, dx int32
	var bi, dy, p, bj, dz, bk, bl, Y, Z, A, dA, aw, ax, aa, dB, dC int32
	var dD, dE, bm, ay, ab, dF, ac, dG, dH, dI, B, C, ad, dJ, dK, dL int32
	var dM, dN, dO, az, dP, dQ, dR, ae, aA, aB, dS, dT, dU, dV, dW, dX int32
	var dY, aC, dZ, bn, d0, d1, aD, d2, bo, d3, d4, bp, bq, d5, d6, d7 int32
	var d8, d9, ea, aE, eb, ec, ed, ee, ef, g, h, i, j, eg, eh, ei int32
	var ej, ek, el, D, em, en, eo int32
	_, _ = cJ, dy
	af = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	n = l0
	E = l1
	F = l2
	aF = af
	aG = af
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	f = af
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	e = aF
	ag = aG
q:
	bK = m.G1
	aH = 0
	if base.B2i32(bK == aH)|base.B2i32(f == aH) != 0 {
		goto r
	}
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
u:
	aR = E
	al = F
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw != 0 {
		goto w
	}
	P = e + 20
x:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	c = al
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	aV = P
B:
	aW = aV
C:
	cC = m.G1
	if cC != 0 {
		goto D
	}
	Q = base.B2i32(c < 0)
E:
	cD = m.G1
	if cD == 0 {
		goto F
	}
	am = n
	v = Q
G:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	an = am
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	l = an
	a1 = v
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	w = a1
	ao = c
M:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	be = ao
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if dm != 0 {
		goto Q
	}
	W = e + 20
R:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	d = W
T:
	dq = m.G1
	if dq == 0 {
		goto U
	}
f:
	ds = m.G1
	if ds == 0 {
		goto V
	}
	au = l
	z = w
W:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	av = au
Y:
	dw = m.G1
	if dw == 0 {
		goto Z
	}
	bk = av
	bl = z
aa:
	Y = bk
	Z = bl
	A = d
d:
	dA = m.G1
	if dA == 0 {
		goto ab
	}
	aw = Y
	ax = Z
	aa = A
ac:
	dB = m.G1
	if dB == 0 {
		goto ad
	}
ae:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
ag:
	dE = m.G1
	if dE == 0 {
		goto ah
	}
	bm = aw
	ay = ax
	ab = aa
ai:
	dF = m.G1
	if dF == 0 {
		goto aj
	}
	ac = bm
ak:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	dI = m.G1
	if dI == 0 {
		goto an
	}
	B = ac
	C = ay
	ad = ab
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	ef = m.G1
	if ef == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = bw
	E = bA
	F = bx
	aF = by
	aG = bz
	goto m
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = j
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ag
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	m.StepsLeft = b
	return 0
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	f = bH
	goto o
p:
	bJ = m.G0
	G = bJ - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	e = G
	ag = G + 20
	goto q
r:
	H = 0
	bL = m.G1
	if bL == 2 {
		goto ar
	}
	r = ag
	aI = H
	aJ = H
as:
	bT = m.G1
	if bT == 2 {
		goto at
	}
	s = H
au:
	b0 = m.G1
	if b0 == 0 {
		goto av
	}
	k = aI
	aM = H
	t = aJ
aw:
	b2 = m.G1
	if b2 == 0 {
		goto ax
	}
ay:
	b4 = m.G1
	aN = 0
	if base.B2i32(b4 == aN)|base.B2i32(s == aN) != 0 {
		goto az
	}
	ai = k
aA:
	b7 = m.G1
	if b7 == 0 {
		goto aB
	}
aC:
	I = ai
aD:
	b8 = m.G1
	if b8 != 0 {
		goto aE
	}
	u = t + 12
aF:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(s == 1) != 0 {
		goto aG
	}
	J = I
aH:
	cc = m.G1
	if cc == 0 {
		goto aI
	}
	K = J
aJ:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(s == 2) != 0 {
		goto aK
	}
aL:
	cg = m.G1
	if cg == 0 {
		goto aM
	}
	aQ = K
aN:
	ch = m.G1
	if ch == 0 {
		goto aO
	}
	aj = aQ
aP:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 3) != 0 {
		goto aQ
	}
aR:
	ck = m.G1
	if ck == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cu = m.G1
	if cu == 1 {
		g = n
		h = E
		i = F
		j = 0
		goto a
	}
	goto s
ar:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	bR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	r = bQ
	aI = bR
	aJ = bS
	goto as
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = O
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = t
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	goto g
at:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = bZ
	goto au
av:
	b1 = m.G0
	aK = b1 - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	k = aL
	aM = base.B2i32(aL == 0)
	t = aK
	goto aw
ax:
	if aM != 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3&31 == 5 {
		I = k
		goto aD
	}
h:
	goto ay
az:
	m.StepsLeft = b - 1
	b5 = Fn4447(m, k, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		L = r
		N = k
		O = 0
		goto b
	}
	ai = b5
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	goto aC
aE:
	u = r
	goto aF
aG:
	m.StepsLeft = b - 1
	ca = Fn5968(m, I, u)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cb = m.G1
	if cb == aO {
		L = u
		N = I
		O = aO
		goto b
	}
	J = ca
	goto aH
aI:
	if J != 0 {
		aQ = J
		goto aN
	}
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cd != 0 {
		aj = aP
		goto aP
	}
	K = aP
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		L = u
		N = K
		O = 2
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = t + 16
	goto g
aQ:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		L = u
		N = aj
		O = 3
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	goto u
w:
	P = aR
	goto x
y:
	m.StepsLeft = b - 1
	cy = Fn6445(m, 2145, P, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cz = m.G1
	if cz == aS {
		g = n
		h = P
		i = al
		j = aS
		goto a
	}
	c = cy
	goto z
A:
	cB = base.B2i32(0 <= c)
	if 0 <= c {
		aW = cB
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, _consts[45]))
	aU = base.B2i32(aT == 27)
	if aT == 27 {
		aR = aU
		al = c
		goto v
	}
	aV = aU
	goto B
D:
	Q = aW
	goto E
F:
	if Q != 0 {
		l = n
		a1 = Q
		goto K
	}
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	aX = base.B2i32(uint32(c) <= uint32(R))
	if uint32(c) <= uint32(R) {
		Y = aX
		Z = R
		A = c
		goto d
	}
	am = aX
	v = R
	goto G
H:
	m.StepsLeft = b - 1
	cF = Fn8038(m, c, 3, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = am
		h = v
		i = c
		j = 2
		goto a
	}
	an = cF
	goto I
J:
	if an == -1 {
		goto aT
	}
aU:
	aZ = v
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 18620160
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	if aZ == o {
		goto aW
	}
	a0 = o
aX:
	*(*int32)(unsafe.Add(a, _consts[46])) = a0
	cK = base.B2i32(uint32(o) < uint32(c))
	if uint32(o) < uint32(c) {
		aZ = o
		goto aV
	}
	Y = cK
	Z = o
	A = c
	goto d
aT:
	aY = *(*int32)(unsafe.Add(a, _consts[45]))
	cI = base.B2i32(aY == 8)
	if aY == 8 {
		aw = cI
		ax = v
		aa = c
		goto ac
	}
	goto aU
aW:
	a0 = c
	goto aX
L:
	S = *(*int32)(unsafe.Add(a, _consts[45]))
	T = S - 33
	if 15 < uint32(T) {
		B = l
		C = S
		ad = T
		goto e
	}
	a2 = base.B2i32(int32(1)<<(uint(T)%32)&33025 == 0)
	if int32(1)<<(uint(T)%32)&33025 == 0 {
		B = l
		C = S
		ad = a2
		goto e
	}
	w = S
	ao = a2
	goto M
N:
	ap = 0
	cN = m.G1
	if cN == 2 {
		goto aY
	}
	a4 = ap
	a5 = ap
aZ:
	cU = m.G1
	if cU == 2 {
		goto a0
	}
	a6 = ap
a1:
	c1 = m.G1
	if c1 == 0 {
		goto a2
	}
	aq = a4
	U = a5
a3:
	c4 = m.G1
	if c4 == 0 {
		goto a4
	}
	at = aq
a5:
	c9 = m.G1
	bb = 0
	if base.B2i32(c9 == bb)|base.B2i32(a6 == bb) != 0 {
		goto a6
	}
i:
	db = m.G1
	if db == 0 {
		goto a7
	}
j:
	dl = m.G1
	if dl == 1 {
		g = l
		h = w
		i = ao
		j = 3
		goto a
	}
	goto O
aY:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a3)))
	cT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = cS
	a5 = cT
	goto aZ
a8:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bc
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = at
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = U
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto j
a0:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a6 = c0
	goto a1
a2:
	c2 = m.G0
	a7 = c2 - 16
	m.G0 = a7
	c3 = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = base.B2i32(c3 == 0)
	U = a7
	goto a3
a4:
	if aq != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[21]))
	if a8 == 0 {
		goto a9
	}
	x = a8
ba:
	if x == 0 {
		V = x
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[37]))
	if c6 != 0 {
		V = x
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x+328)))
	ba = c7
bb:
	at = ba
	goto a5
c:
	m.StepsLeft = b - 1
	c8 = Fn2800(m, V)
	a = m.M
	b = m.StepsLeft
	ba = c8
	goto bb
a9:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ar
	as = 0
	if ar == as {
		V = as
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if a9 == 0 {
		V = as
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	x = c5
	goto ba
a6:
	y = 1
	bc = 0
	m.StepsLeft = b - 1
	Fn2929(m, at, y, y, y, bc, y)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == y {
		goto a8
	}
	goto i
a7:
	m.G0 = U + 16
	goto j
Q:
	W = be
	goto R
S:
	bf = 4
	m.StepsLeft = b - 1
	do = Fn6445(m, 2145, W, -1, 0, bf)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = l
		h = w
		i = W
		j = bf
		goto a
	}
	d = do
	goto T
U:
	if 0 <= d {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, _consts[45]))
	if dr == 27 {
		be = d
		goto P
	}
	goto f
V:
	if d < 0 {
		B = l
		C = w
		ad = d
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[46]))
	bg = base.B2i32(uint32(d) <= uint32(X))
	if uint32(d) <= uint32(X) {
		Y = bg
		Z = X
		A = d
		goto d
	}
	au = bg
	z = X
	goto W
X:
	m.StepsLeft = b - 1
	du = Fn8038(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = au
		h = z
		i = d
		j = 5
		goto a
	}
	av = du
	goto Y
Z:
	if av == -1 {
		goto bc
	}
bd:
	bi = z
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 18620160
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if bi == p {
		goto bf
	}
	bj = p
bg:
	*(*int32)(unsafe.Add(a, _consts[46])) = bj
	dz = base.B2i32(uint32(p) < uint32(d))
	if uint32(p) < uint32(d) {
		bi = p
		goto be
	}
	bk = dz
	bl = p
	goto aa
bc:
	bh = *(*int32)(unsafe.Add(a, _consts[45]))
	dx = base.B2i32(bh == 8)
	if bh == 8 {
		bm = dx
		ay = z
		ab = d
		goto ai
	}
	goto bd
bf:
	bj = d
	goto bg
ab:
	m.G0 = e + 32
	m.StepsLeft = b
	return A
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2365(m, 16925237, e)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = aw
		h = ax
		i = aa
		j = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	ac = e + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2365(m, 16925237, ac)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = ac
		h = ay
		i = ab
		j = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dK = m.G1
	if dK == 2 {
		goto bh
	}
	ae = 16832968
	aA = C
	aB = B
bi:
	dS = m.G1
	if dS == 2 {
		goto bj
	}
	aC = 0
bk:
	dZ = m.G1
	bn = 0
	if base.B2i32(dZ == bn)|base.B2i32(aC == bn) != 0 {
		goto bl
	}
	aD = ae
bm:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aC == 1) != 0 {
		goto bn
	}
bo:
	d4 = m.G1
	if d4 == 0 {
		goto bp
	}
bq:
	ee = m.G1
	if ee == 1 {
		g = B
		h = C
		i = ad
		j = 8
		goto a
	}
	goto ap
bh:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	dQ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ae = dP
	aA = dQ
	aB = dR
	goto bi
k:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bq
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bp
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	goto bq
bj:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aC = dY
	goto bk
bl:
	m.StepsLeft = b - 1
	d0 = Fn2451(m, ae, aA, aB)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bp = ae
		bq = 0
		goto k
	}
	aD = d0
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2474(m, aD)
	a = m.M
	b = m.StepsLeft
	bo = 1
	d3 = m.G1
	if d3 == bo {
		bp = aD
		bq = bo
		goto k
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bH, bI, bJ, bK, bL, x, bM, bN, bO, bP, bQ, bR, bS, r, s int32
	var c, aE, aF, O, aG, bT, bU, bV, bW, bX, bY, bZ, d, b0, aH, aa int32
	var z, b1, aI, aJ, b2, P, Q, b3, aK, aL, b4, b5, b6, b7, b8, b9 int32
	var ca, v, cb, cc, cd, ce, cf, cg, ch, aM, ci, aN, cj, ck, cl, aO int32
	var cm, cn, aP, aQ, co, cp, cq, cr, cs, ct, aR, cu, cv, cw, cx, cy int32
	var aS, cz, A, cA, aT, ab, aU, aV, cB, G, R, ac, cC, aW, cD, cE int32
	var cF, cG, cH, cI, cJ, w, cK, cL, cM, cN, cO, cP, cQ, aX, cR, aY int32
	var cS, cT, cU, aZ, cV, cW, a0, a1, cX, cY, cZ, c0, c1, c2, a2, c3 int32
	var c4, c5, c6, c7, a3, a4, c8, ad, c9, ae, a5, a6, a7, B, C, H int32
	var I, af, da, S, a8, db, a9, ba, bb, ag, J, e, f, ah, g, dc int32
	var dd, T, h, de, df, dg, U, dh, t, di, dj, bc, ai, bd, dk, be int32
	var bf, aj, dl, dm, dn, ak, do, dp, dq, V, dr, ds, dt, du, dv, dw int32
	var dx, dy, K, dz, dA, dB, dC, dD, dE, dF, dG, bg, dH, dI, bh, dJ int32
	var dK, dL, dM, dN, dO, bi, dP, dQ, dR, dS, dT, bj, dU, al, dV, dW int32
	var dX, W, dY, dZ, d0, d1, d2, d3, d4, d5, L, d6, d7, d8, d9, ea int32
	var eb, ec, ed, bk, ee, ef, bl, eg, eh, ei, ej, ek, el, bm, em, en int32
	var eo, ep, eq, bn, er, am, es, et, eu, u, ev, X, ew, an, ao, ex int32
	var ey, ap, ez, eA, bo, aq, bp, eB, eC, bq, ar, eD, as, eE, eF, eG int32
	var eH, eI, D, eJ, eK, eL, eM, eN, eO, at, au, av, Y, br, bs, eP int32
	var eQ, eR, eS, eT, eU, eV, bt, eW, eX, aw, bu, ax, ay, eY, bv, eZ int32
	var e0, bw, e1, e2, e3, e4, e5, e6, e7, E, e8, e9, fa, bx, fb, by int32
	var bz, bA, az, fc, aA, bB, bC, N, bD, bE, fd, Z, fe, bF, bG, aB int32
	var aC, aD, ff, fg, fh, i, j, k, l, n, o, p, q, fi, fj, fk int32
	var fl, fm, fn, y, fo, fp, fq int32
	F = 0
	bH = m.G1
	if bH == 2 {
		goto l
	}
	r = l0
	s = l1
	c = l2
	aE = F
	aF = F
	O = F
	aG = F
m:
	bT = m.G1
	if bT == 2 {
		goto n
	}
	d = F
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	aa = aE
	z = aG
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	P = aa
	Q = aF
s:
	b3 = m.G1
	aK = 0
	if base.B2i32(b3 == aK)|base.B2i32(d == aK) != 0 {
		goto t
	}
	A = Q
u:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	G = r
	R = P
	ac = O
w:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	ad = R
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	a5 = G
	a6 = s
	a7 = ac
A:
	B = a5
	C = a6
	H = ad
	I = A
	af = a7
b:
	da = m.G1
	if da == 0 {
		goto B
	}
	a9 = B
	ba = af
	bb = z
C:
	ag = a9
	J = C
	e = H
	f = I
	ah = ba
	g = bb
c:
	dc = m.G1
	if dc == 0 {
		goto D
	}
	T = ag
	h = ah
E:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	U = T
G:
	dh = m.G1
	if dh != 0 {
		goto H
	}
	t = base.B2i32(U != 2)
I:
	di = m.G1
	if di == 0 {
		goto J
	}
	aj = U
K:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	ak = aj
M:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	V = ak
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
	al = V
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
	W = al
S:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
	am = W
U:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 8) != 0 {
		goto V
	}
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	u = am
Y:
	ev = m.G1
	if ev == 0 {
		goto Z
	}
	X = t
aa:
	ew = m.G1
	if ew == 0 {
		goto ab
	}
	ao = X
ac:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 9) != 0 {
		goto ad
	}
ae:
	ap = ao
d:
	ez = m.G1
	if ez == 0 {
		goto af
	}
	ar = ap
ag:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(d == 10) != 0 {
		goto ah
	}
	by = h
ai:
	bz = u
	bA = ar
	az = by
aj:
	fc = m.G1
	if fc == 0 {
		goto ak
	}
	aA = bz
	bB = bA
	bC = e
	N = f
	bD = az
	bE = g
al:
	fd = m.G1
	if fd == 0 {
		goto am
	}
	aB = aA
	aC = bB
	aD = c
an:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 11) != 0 {
		goto ao
	}
ap:
	fh = m.G1
	if fh == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	r = bM
	s = bS
	c = bN
	aE = bO
	aF = bP
	O = bQ
	aG = bR
	goto m
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = q
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 28
	m.StepsLeft = b
	return 0
n:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	d = bZ
	goto o
p:
	aH = 2
	aa = base.B2i32(aH <= r)
	z = aH
	goto q
r:
	if aa != 0 {
		aJ = 2
		b2 = *(*int32)(unsafe.Add(a, uint32(r<<(uint(aJ)%32)+s-4)))
		P = aJ
		Q = b2
		goto s
	}
	aI = 2
	B = r
	C = s
	H = aI
	I = aI
	af = O
	goto b
t:
	aL = 0
	b4 = m.G1
	if b4 == 2 {
		goto ar
	}
	v = Q
as:
	cb = m.G1
	if cb == 2 {
		goto at
	}
	aM = aL
au:
	ci = m.G1
	if ci != 0 {
		goto av
	}
	aN = base.B2i32(v == 0)
aw:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
ay:
	cl = m.G1
	aO = 0
	if base.B2i32(cl == aO)|base.B2i32(aM == aO) != 0 {
		goto az
	}
	aP = v
aA:
	aQ = aP
aB:
	co = m.G1
	if co == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		i = r
		j = s
		k = c
		l = P
		n = Q
		o = O
		p = z
		q = 0
		goto a
	}
	A = aS
	goto u
ar:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	v = ca
	goto as
aD:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aR
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = v
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aR
	aS = 0
	goto e
at:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aM = ch
	goto au
av:
	aN = aL
	goto aw
ax:
	if aN != 0 {
		goto f
	}
	if v&3 != 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if ck&31 == 8 {
		aQ = v
		goto aB
	}
f:
	goto ay
az:
	m.StepsLeft = b - 1
	cm = Fn4449(m, v, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aD
	}
	aP = cm
	goto aA
aC:
	aS = aQ
	goto e
v:
	aT = base.B2i32(A == 2)
	if aT == 0 {
		goto aE
	}
	aU = r
	aV = aT
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	G = aU
	R = cB
	ac = aV
	goto w
aE:
	ab = base.B2i32(r != 2)
	if ab != 0 {
		aU = r - 1
		aV = ab
		goto aF
	}
	ag = r
	J = s
	e = P
	f = A
	ah = ab
	g = 2
	goto c
x:
	aW = 0
	cD = m.G1
	if cD == 2 {
		goto aG
	}
	w = R
aH:
	cK = m.G1
	if cK == 2 {
		goto aI
	}
	aX = aW
aJ:
	cR = m.G1
	if cR != 0 {
		goto aK
	}
	aY = base.B2i32(w == 0)
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
aN:
	cU = m.G1
	aZ = 0
	if base.B2i32(cU == aZ)|base.B2i32(aX == aZ) != 0 {
		goto aO
	}
	a0 = w
aP:
	a1 = a0
aQ:
	cX = m.G1
	if cX == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = 1
	c8 = m.G1
	if c8 == a4 {
		i = G
		j = s
		k = c
		l = R
		n = A
		o = ac
		p = z
		q = a4
		goto a
	}
	ad = a3
	goto y
aG:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	w = cJ
	goto aH
aS:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + a2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = w
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a2
	a3 = 0
	goto g
aI:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aX = cQ
	goto aJ
aK:
	aY = aW
	goto aL
aM:
	if aY != 0 {
		goto h
	}
	if w&3 != 0 {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if cT&31 == 8 {
		a1 = w
		goto aQ
	}
h:
	goto aN
aO:
	m.StepsLeft = b - 1
	cV = Fn4449(m, w, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aS
	}
	a0 = cV
	goto aP
aR:
	a3 = a1
	goto g
z:
	ae = base.B2i32(ad != 2)
	if ae != 0 {
		a5 = G - 1
		a6 = s + 4
		a7 = ae
		goto A
	}
	B = G
	C = s
	H = 2
	I = A
	af = ae
	goto b
B:
	S = B - 1
	switch S {
	case 0:
		ag = B
		J = C
		e = H
		f = I
		ah = S
		g = z
		goto c
	case 1:
	default:
		aA = B
		bB = C
		bC = H
		N = I
		bD = S
		bE = z
		goto al
	}
	a8 = C + 4
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = a8
	ba = S
	bb = db
	goto C
D:
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	T = dd
	h = 2
	goto E
F:
	m.StepsLeft = b - 1
	df = Fn3424(m, T, g, e, f)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = T
		j = J
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 2
		goto a
	}
	U = df
	goto G
H:
	t = J
	goto I
J:
	if t != 0 {
		u = U
		goto Y
	}
	dj = m.G0
	bc = 16
	ai = dj - bc
	m.G0 = ai
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bd
	dk = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	be = Fn6941(m, dk)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + bc
	bf = base.B2i32(base.B2i32(be != 0) == 0)
	if base.B2i32(be != 0) == 0 {
		bz = bf
		bA = t
		az = h
		goto aj
	}
	aj = bf
	goto K
L:
	m.StepsLeft = b - 1
	dm = Fn2500(m, 369, 2, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = aj
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 3
		goto a
	}
	ak = dm
	goto M
N:
	m.StepsLeft = b - 1
	dp = Fn5001(m)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = ak
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 4
		goto a
	}
	V = dp
	goto O
P:
	ds = m.G1
	if ds == 2 {
		goto aT
	}
	K = V
aU:
	dz = m.G1
	dA = m.G1
	if dA == 2 {
		goto aV
	}
	bg = 0
aW:
	if base.B2i32(dz == 0)|base.B2i32(bg == 0) != 0 {
		goto aX
	}
	bh = K
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dU = m.G1
	if dU == 1 {
		i = V
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 5
		goto a
	}
	al = bj
	goto Q
aT:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	K = dy
	goto aU
a0:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bi
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = K
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bi
	bj = 0
	goto i
aV:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bg = dG
	goto aW
aX:
	m.StepsLeft = b - 1
	dH = Fn3383(m, K, K)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto a0
	}
	bh = dH
	goto aY
aZ:
	bj = bh
	goto i
R:
	m.StepsLeft = b - 1
	dW = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		i = al
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 6
		goto a
	}
	W = dW
	goto S
T:
	dZ = m.G1
	if dZ == 2 {
		goto a1
	}
	L = W
a2:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a3
	}
	bk = 0
a4:
	if base.B2i32(d6 == 0)|base.B2i32(bk == 0) != 0 {
		goto a5
	}
	bl = L
a6:
	eg = m.G1
	if eg == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	er = m.G1
	if er == 1 {
		i = W
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 7
		goto a
	}
	am = bn
	goto U
a1:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	L = d5
	goto a2
a8:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bm
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = L
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bm
	bn = 0
	goto j
a3:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bk = ed
	goto a4
a5:
	m.StepsLeft = b - 1
	ee = Fn3383(m, L, L)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto a8
	}
	bl = ee
	goto a6
a7:
	bn = bl
	goto j
V:
	m.StepsLeft = b - 1
	Fn8039(m, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = am
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 8
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = c
	X = base.B2i32(c == 0)
	goto aa
ab:
	if X != 0 {
		ap = X
		goto d
	}
	an = c & 3
	if an != 0 {
		ap = an
		goto d
	}
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2819(m, u, c)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		i = u
		j = ao
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 9
		goto a
	}
	goto ae
af:
	eA = m.G0
	bo = 16
	aq = eA - bo
	m.G0 = aq
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bp
	eB = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	eC = Fn6941(m, eB)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + bo
	bq = base.B2i32(eC != 0)
	if bq != 0 {
		ar = bq
		goto ag
	}
	m.StepsLeft = b
	return u
ah:
	as = 0
	eE = m.G1
	if eE == 2 {
		goto a9
	}
	at = 369
	au = u
	av = 2302
	Y = u
	br = as
	bs = as
ba:
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	bt = as
bc:
	eW = m.G1
	if eW == 0 {
		goto bd
	}
	ax = br
	ay = bs
be:
	eY = m.G1
	bv = 0
	if base.B2i32(eY == bv)|base.B2i32(bt == bv) != 0 {
		goto bf
	}
	bw = Y
bg:
	e1 = m.G1
	if e1 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		i = u
		j = ar
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 10
		goto a
	}
	by = bx
	goto ai
a9:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 24
	eI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(D)))
	eK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+20))
	at = eJ
	au = eK
	av = eL
	Y = eM
	br = eO
	bs = eN
	goto ba
bi:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = at
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ax
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	bx = 0
	goto k
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bt = eV
	goto bc
bd:
	eX = m.G0
	aw = eX - 16
	m.G0 = aw
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bu
	ax = bu
	ay = aw
	goto be
bf:
	m.StepsLeft = b - 1
	eZ = Fn2501(m, ax, at, au, av, Y)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bi
	}
	bw = eZ
	goto bg
bh:
	m.G0 = ay + 16
	bx = bw
	goto k
ak:
	m.StepsLeft = b
	return az
am:
	Z = 2
	fe = base.B2i32(N != Z)
	if N != Z {
		goto bj
	}
	bF = 1
bk:
	if N != Z {
		goto bl
	}
	bG = 2
bm:
	aB = fe + aA
	aC = bG
	aD = bF
	goto an
bj:
	bF = Z
	goto bk
bl:
	bG = 3
	goto bm
ao:
	m.StepsLeft = b - 1
	Fn6954(m, aB, aD, aC)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = aB
		j = aC
		k = aD
		l = bC
		n = N
		o = bD
		p = bE
		q = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bA, bB, bC, bD, bE, q, bF, bG, bH, bI, bJ, r, aM, S, k int32
	var T, bK, bL, bM, bN, bO, bP, bQ, e, bR, bS, aN, U, aO, bT, bU int32
	var A, bV, bW, V, aP, bX, aQ, bY, bZ, B, aR, aS, b0, aT, C, W int32
	var b1, aU, s, b2, b3, b4, b5, b6, n, b7, b8, b9, ca, cb, cc, D int32
	var X, Y, Z, aa, aV, cd, ce, cf, cg, ch, ci, cj, aW, ck, cl, ab int32
	var cm, aX, cn, co, aY, cp, cq, cr, cs, ct, cu, cv, o, cw, cx, cy int32
	var aZ, cz, ac, cA, c, a0, E, cB, t, cC, ad, ae, u, af, cD, a1 int32
	var cE, a2, cF, cG, v, a3, a4, ag, d, cH, cI, cJ, a5, cK, ah, F int32
	var cL, ai, aj, ak, al, cM, am, cN, cO, cP, cQ, cR, a6, cS, cT, a7 int32
	var a8, cU, cV, cW, cX, cY, cZ, c0, a9, c1, c2, G, c3, an, ba, c4 int32
	var c5, ao, ap, H, c6, bb, c7, c8, aq, c9, bc, da, db, bd, I, dc int32
	var dd, de, df, dg, dh, di, be, dj, dk, dl, ar, dm, bf, as, l, dn int32
	var bg, bh, bi, bj, at, do, dp, dq, J, dr, ds, bk, K, dt, du, dv int32
	var au, dw, dx, dy, L, dz, bl, dA, w, x, y, dB, dC, dD, av, aw int32
	var ax, dE, dF, N, dG, dH, dI, ay, O, P, Q, dJ, az, dK, dL, dM int32
	var dN, dO, bm, dP, dQ, bn, bo, dR, dS, dT, dU, dV, dW, dX, bp, dY int32
	var dZ, aA, bq, aB, aC, d0, br, d1, d2, d3, d4, d5, d6, d7, d8, bs int32
	var d9, ea, eb, ec, ed, ee, R, ef, eg, eh, aD, aE, aF, aG, ei, aH int32
	var ej, ek, el, em, en, bt, eo, ep, bu, bv, eq, er, es, et, eu, ev int32
	var ew, bw, ex, ey, aI, bx, aJ, aK, ez, by, eA, eB, eC, eD, eE, eF int32
	var eG, eH, bz, eI, eJ, eK, eL, eM, eN, aL, eO, eP, eQ, f, g, h int32
	var i, j, eR, eS, eT, eU, eV, eW, z, eX, eY, eZ int32
	p = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	r = l0
	aM = p
	S = p
	k = p
	T = p
j:
	bK = m.G1
	if bK == 2 {
		goto k
	}
	e = p
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	A = aM
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	C = A
	W = S
p:
	b1 = m.G1
	aU = 0
	if base.B2i32(b1 == aU)|base.B2i32(e == aU) != 0 {
		goto q
	}
	ac = r
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
	c = ac
	a0 = C
	E = W
t:
	cB = m.G1
	if cB != 0 {
		goto u
	}
	t = base.B2i32(c == 0)
v:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	u = t
	af = E
x:
	cD = m.G1
	if u != 0 {
		goto y
	}
	a1 = 1
z:
	if a1 != 0 {
		goto A
	}
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	ag = u
	d = af
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	ah = ag
	F = k
H:
	cL = m.G1
	if cL == 0 {
		goto I
	}
	ak = ah
	al = F
J:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	bf = al
L:
	as = ak
	l = bf
e:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	at = as
N:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	J = at
P:
	dr = m.G1
	ds = m.G1
	if ds != 0 {
		goto Q
	}
	bk = base.B2i32(J == 2)
R:
	if base.B2i32(dr == 0)&bk == 0 {
		goto S
	}
	bl = J
T:
	dA = m.G1
	if dA == 0 {
		goto U
	}
	w = bl
	x = d
	y = l
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
W:
	dD = m.G1
	if dD == 0 {
		goto X
	}
	av = w
	aw = x
	ax = y
Y:
	dE = m.G1
	if dE == 0 {
		goto Z
	}
	N = c
aa:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	dI = m.G1
	if dI == 0 {
		goto ad
	}
	ay = N
	O = av
	P = aw
	Q = ax
ae:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	R = ay
ai:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 10) != 0 {
		goto aj
	}
ak:
	eh = m.G1
	if eh == 0 {
		goto al
	}
	aD = R
	aE = O
	aF = P
	aG = Q
am:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 11) != 0 {
		goto an
	}
ao:
	eM = m.G1
	if eM == 0 {
		goto ap
	}
	aL = aD
aq:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 12) != 0 {
		goto ar
	}
as:
	eQ = m.G1
	if eQ == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bF
	aM = bJ
	S = bG
	k = bH
	T = bI
	goto j
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = j
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = T
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = b
	return 0
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	e = bQ
	goto l
m:
	bS = m.G0
	aN = 16
	U = bS - aN
	m.G0 = U
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aO
	bT = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	bU = Fn6941(m, bT)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aN
	A = base.B2i32(bU != 0)
	goto n
o:
	if A != 0 {
		c = r
		a0 = A
		E = S
		goto t
	}
	bW = m.G0
	V = bW - 16
	m.G0 = V
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aP
	bX = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	aQ = Fn6958(m, bX)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto au
	}
	B = 0
av:
	m.G0 = V + 16
	aR = 0
	aS = base.B2i32(B&1 == aR)
	if aS == aR {
		goto aw
	}
	m.StepsLeft = b - 1
	b0 = Fn6298(m, B)
	a = m.M
	b = m.StepsLeft
	aT = b0
ax:
	C = aT
	W = aS
	goto p
au:
	bY = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+32)))
	B = bZ
	goto av
aw:
	aT = B<<8 | 14
	goto ax
q:
	s = 0
	b2 = m.G1
	if b2 == 2 {
		goto ay
	}
	D = r
	X = C
	Y = s
	Z = s
	aa = s
	aV = s
az:
	cd = m.G1
	if cd == 2 {
		goto aA
	}
	aW = s
aB:
	ck = m.G1
	if ck == 0 {
		goto aC
	}
	ab = aV
aD:
	cm = m.G1
	aX = 0
	if base.B2i32(cm == aX)|base.B2i32(aW == aX) != 0 {
		goto aE
	}
	aY = D
aF:
	cp = m.G1
	if cp == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cz = m.G1
	if cz == 1 {
		f = r
		g = C
		h = W
		i = k
		j = 0
		goto a
	}
	ac = aZ
	goto r
ay:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	D = b7
	X = b8
	Y = b9
	Z = ca
	aa = cb
	aV = cc
	goto az
aH:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	aZ = 0
	goto f
aA:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aW = cj
	goto aB
aC:
	m.StepsLeft = b - 1
	cl = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ab = cl
	goto aD
aE:
	m.StepsLeft = b - 1
	cn = Fn2194(m, D, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aH
	}
	aY = cn
	goto aF
aG:
	aZ = aY
	goto f
s:
	m.StepsLeft = b
	return ac
u:
	t = a0
	goto v
w:
	if t != 0 {
		w = t
		x = E
		y = k
		goto b
	}
	if c&3 != 0 {
		w = t
		x = E
		y = k
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = ad & 2048
	if ae != 0 {
		w = ad
		x = ae
		y = k
		goto b
	}
	u = base.B2i32(ad&16415 != 16389)
	af = ae
	goto x
y:
	a1 = cD
	goto z
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 1) != 0 {
		goto aI
	}
aJ:
	goto B
aI:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cF = m.G1
	if cF == a2 {
		f = c
		g = u
		h = af
		i = k
		j = a2
		goto a
	}
	goto aJ
C:
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if v == 0 {
		av = u
		aw = v
		ax = k
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	a4 = base.B2i32(a3 < 0)
	if a3 < 0 {
		ay = c
		O = a4
		P = v
		Q = k
		goto ae
	}
	ag = a4
	d = v
	goto D
E:
	m.StepsLeft = b - 1
	Fn3368(m, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		f = c
		g = ag
		h = d
		i = k
		j = 2
		goto a
	}
	goto F
G:
	a5 = d + 72
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	ah = a5
	F = cK
	goto H
I:
	if F != 0 {
		as = ah
		l = F
		goto e
	}
	ai = d + 68
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		as = ai
		l = aj
		goto e
	}
	ak = ai
	al = aj
	goto J
K:
	am = 0
	cN = m.G1
	if cN == 2 {
		goto aK
	}
	a7 = am
	a8 = am
aL:
	cU = m.G1
	if cU == 2 {
		goto aM
	}
	a9 = am
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	G = a8
aP:
	c3 = m.G1
	if c3 == 0 {
		goto aQ
	}
	ap = a7
	H = G
aR:
	c6 = m.G1
	bb = 0
	if base.B2i32(c6 == bb)|base.B2i32(a9 == bb) != 0 {
		goto aS
	}
	aq = ap
aT:
	c9 = m.G1
	if c9 == 0 {
		goto aU
	}
	bd = H
aV:
	I = bd
c:
	dc = m.G1
	if dc == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dm = m.G1
	if dm == 1 {
		f = c
		g = ak
		h = d
		i = al
		j = 3
		goto a
	}
	bf = ar
	goto L
aK:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = cT
	a8 = cS
	goto aL
aX:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = H
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ap
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	ar = 0
	goto d
aM:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a9 = c0
	goto aN
aO:
	c2 = *(*int32)(unsafe.Add(a, _consts[47]))
	G = c2
	goto aP
aQ:
	if G != 0 {
		I = G
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(0 <= an) {
		ap = an
		H = 0
		goto aR
	}
	ba = an & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if ba < c4 {
		goto aY
	}
	ao = 0
aZ:
	*(*int32)(unsafe.Add(a, _consts[47])) = ao
	ar = ao
	goto d
aY:
	c5 = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[26])))
	ao = c5
	goto aZ
aS:
	m.StepsLeft = b - 1
	c7 = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aX
	}
	aq = c7
	goto aT
aU:
	if aq < 0 {
		I = H
		goto c
	}
	bc = aq & 16777215
	da = *(*int32)(unsafe.Add(a, _consts[25]))
	if da <= bc {
		I = 0
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc<<4)+uint32(_consts[26])))
	bd = db
	goto aV
aW:
	ar = I
	goto d
M:
	bg = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bg == 0 {
		goto a0
	}
	bj = bg
a1:
	at = bj
	goto N
a0:
	bh = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bi = base.B2i32(bh < 0)
	if bh < 0 {
		aD = c
		aE = bi
		aF = d
		aG = l
		goto am
	}
	bj = bi
	goto a1
O:
	m.StepsLeft = b - 1
	dp = Fn3609(m, d, l)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = c
		g = at
		h = d
		i = l
		j = 4
		goto a
	}
	J = dp
	goto P
Q:
	bk = T
	goto R
S:
	K = J
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 5) != 0 {
		goto a3
	}
	au = K
a4:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 6) != 0 {
		goto a5
	}
	L = au
a6:
	dz = m.G1
	if base.B2i32(dz == 0)&base.B2i32(L != 2) != 0 {
		K = L
		goto a2
	}
	bl = L
	goto T
a3:
	m.StepsLeft = b - 1
	du = Fn7129(m, K)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = c
		g = K
		h = d
		i = l
		j = 5
		goto a
	}
	au = du
	goto a4
a5:
	m.StepsLeft = b - 1
	dx = Fn3609(m, d, l)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = c
		g = au
		h = d
		i = l
		j = 6
		goto a
	}
	L = dx
	goto a6
U:
	m.StepsLeft = b
	return c
V:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		f = c
		g = w
		h = x
		i = y
		j = 7
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dF = *(*int32)(unsafe.Add(a, _consts[12]))
	N = dF
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2345(m, N, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = N
		g = av
		h = aw
		i = ax
		j = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	az = 0
	dK = m.G1
	if dK == 2 {
		goto a7
	}
	bn = az
	bo = az
a8:
	dR = m.G1
	if dR == 2 {
		goto a9
	}
	bp = az
ba:
	dY = m.G1
	if dY == 0 {
		goto bb
	}
	aB = bn
	aC = bo
bc:
	d0 = m.G1
	br = 0
	if base.B2i32(d0 == br)|base.B2i32(bp == br) != 0 {
		goto bd
	}
be:
	d2 = m.G1
	if d2 == 0 {
		goto bf
	}
g:
	ec = m.G1
	if ec == 1 {
		f = ay
		g = O
		h = P
		i = Q
		j = 9
		goto a
	}
	goto ag
a7:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bm)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = dQ
	bo = dP
	goto a8
bg:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aC
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aB
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	goto g
a9:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bp = dX
	goto ba
bb:
	dZ = m.G0
	aA = dZ - 16
	m.G0 = aA
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bq
	aB = bq
	aC = aA
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn6440(m, aB)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto bg
	}
	goto be
bf:
	m.G0 = aC + 16
	goto g
ah:
	ee = *(*int32)(unsafe.Add(a, _consts[12]))
	R = ee
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, R, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = R
		g = O
		h = P
		i = Q
		j = 10
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aH = 0
	ej = m.G1
	if ej == 2 {
		goto bh
	}
	bu = aH
	bv = aH
bi:
	eq = m.G1
	if eq == 2 {
		goto bj
	}
	bw = aH
bk:
	ex = m.G1
	if ex == 0 {
		goto bl
	}
	aJ = bu
	aK = bv
bm:
	ez = m.G1
	by = 0
	if base.B2i32(ez == by)|base.B2i32(bw == by) != 0 {
		goto bn
	}
bo:
	eB = m.G1
	if eB == 0 {
		goto bp
	}
h:
	eL = m.G1
	if eL == 1 {
		f = aD
		g = aE
		h = aF
		i = aG
		j = 11
		goto a
	}
	goto ao
bh:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bt)))
	ep = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = ep
	bv = eo
	goto bi
bq:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aK
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aJ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	goto h
bj:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bw = ew
	goto bk
bl:
	ey = m.G0
	aI = ey - 16
	m.G0 = aI
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bx
	aJ = bx
	aK = aI
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn6440(m, aJ)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bq
	}
	goto bo
bp:
	m.G0 = aK + 16
	goto h
ap:
	eN = *(*int32)(unsafe.Add(a, _consts[12]))
	aL = eN
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = aL
		g = aE
		h = aF
		i = aG
		j = 12
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3623(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, l, as, at, au, av, g, N, O, P, aw int32
	var ax, ay, az, aA, aB, aC, Q, aD, aE, B, aF, aG, R, C, D, n int32
	var E, aH, S, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, T, F int32
	var U, f, o, aS, aT, aU, aV, aW, aX, aY, p, aZ, a0, V, q, r int32
	var b, a1, W, X, s, t, u, a2, Y, a3, a4, v, a5, Z, aa, i int32
	var ab, ac, a6, ad, ae, G, af, j, a7, w, a8, a9, ag, ba, x, bb int32
	var ah, bc, bd, be, ai, aj, y, z, bf, bg, bh, H, bi, ak, bj, d int32
	var bk, I, J, K, L, bl, bm, bn, bo, bp, bq, k, br, bs, bt, al int32
	var bu, am, bv, bw, bx, by, bz, bA, bB, A, bC, bD, bE int32
	var bF int64
	e = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	g = l0
	N = e
	O = e
	P = e
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	Q = e
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	C = g
	D = N
	n = O
	E = P
j:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(Q == S) != 0 {
		goto k
	}
	am = C
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = as
	N = av
	O = at
	P = au
	goto f
n:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = D
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = c
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	Q = aC
	goto h
i:
	aE = m.G0
	B = aE - 16
	m.G0 = B
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	C = R
	D = aG
	n = B
	E = aF
	goto j
k:
	aI = m.G1
	if aI == 2 {
		goto o
	}
	T = e
	F = E
	U = e
	f = n
	o = D
p:
	aS = m.G1
	if aS == 2 {
		goto q
	}
	p = e
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	q = T
	r = F
	b = U
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	s = q
	t = r
	u = o
v:
	a2 = m.G1
	Y = 0
	if base.B2i32(a2 == Y)|base.B2i32(p == Y) != 0 {
		goto w
	}
	v = s
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	G = v
	af = t
	j = u
z:
	a7 = m.G1
	if a7 != 0 {
		goto A
	}
	w = b + 80
B:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	x = G
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	y = x
	z = w
F:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	H = z
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	ak = y
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	d = ak
a:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		goto n
	}
	am = al
	goto l
o:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = aP
	F = aR
	U = aQ
	f = aO
	o = aN
	goto p
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = L
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	al = 0
	goto c
q:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	p = aY
	goto r
s:
	a0 = m.G0
	V = a0 - 176
	m.G0 = V
	q = -1
	r = F - 1
	b = V
	goto t
u:
	switch r {
	case 0:
	case 1:
		G = q
		af = r
		j = o
		goto z
	default:
		ak = q
		goto J
	}
	W = b + 80
	base.MemoryFill(m, W, int32(0), int32(96))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(X)
	s = b + 12
	t = b + 16
	u = W
	goto v
w:
	m.StepsLeft = c - 1
	a3 = Fn8066(m, u, t, 2, s)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		I = s
		J = t
		K = u
		L = 0
		goto b
	}
	v = a3
	goto x
y:
	if v != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + 4
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa == 0 {
		goto d
	}
	i = b + 32
	ab = aa
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i-8))))
	if ac != 0 {
		goto P
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i-6))))
	if a6 != 1 {
		goto Q
	}
	bF = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*uint32)(unsafe.Add(a, uint32(Z))) = uint32(bF)
	d = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, _consts[45])) = v
	d = -1
	goto a
d:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ae
	d = ae
	goto a
P:
	*(*int32)(unsafe.Add(a, _consts[45])) = ac
	d = -1
	goto a
Q:
	ad = ab - 1
	if ad == 0 {
		goto d
	}
	i = i + 32
	ab = ad
	goto O
A:
	w = af
	goto B
C:
	m.StepsLeft = c - 1
	a9 = Fn8060(m, j, w)
	a = m.M
	c = m.StepsLeft
	ag = 1
	ba = m.G1
	if ba == ag {
		I = G
		J = w
		K = j
		L = ag
		goto b
	}
	x = a9
	goto D
E:
	if x != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + ah
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be != 0 {
		goto S
	}
	ai = 0
T:
	aj = bc&65531 | ai
	*(*uint16)(unsafe.Add(a, uint32(b)+82)) = uint16(aj)
	y = 0
	z = aj
	goto F
R:
	*(*int32)(unsafe.Add(a, _consts[45])) = x
	d = -1
	goto a
S:
	ai = ah
	goto T
G:
	m.StepsLeft = c - 1
	bg = Fn8061(m, j, z)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = y
		J = z
		K = j
		L = 2
		goto b
	}
	H = bg
	goto H
I:
	if H == 0 {
		d = y
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = H
	d = -1
	goto a
K:
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
	goto L
M:
	m.G0 = b + 176
	al = d
	goto c
m:
	m.G0 = n + 16
	m.StepsLeft = c
	return am
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a5, a6, a7, a8, a9, t, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var A, c, u, ab, f, at, g, h, i, bj, bk, bl, bm, bn, bo, bp int32
	var e, bq, br, au, v, bs, av, bt, bu, bv, bw, bx, by, bz, B, bA int32
	var bB, bC, bD, bE, bF, bG, aw, bH, ax, bI, ac, bJ, ay, az, bK, bL int32
	var bM, bN, bO, bP, bQ, aA, bR, bS, bT, bU, bV, ad, bW, K, bX, L int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, N, b7, b8, b9, ca, cb, cc int32
	var cd, ce, aB, aC, cf, cg, aD, ch, ci, cj, ck, cl, cm, aE, cn, co int32
	var cp, cq, cr, aF, aG, cs, aH, ae, ct, F, x, cu, cv, cw, cx, aI int32
	var H, cy, cz, aJ, O, af, cA, aK, cB, cC, cD, cE, cF, aL, cG, cH int32
	var P, aM, cI, cJ, cK, cL, cM, cN, cO, aN, cP, cQ, ag, cR, aO, cS int32
	var cT, aP, cU, cV, cW, cX, cY, cZ, c0, aQ, c1, c2, c3, aR, c4, y int32
	var c5, c6, c7, C, D, E, aS, d, aT, c8, aU, c9, aV, aW, da, db int32
	var aX, Q, ah, aY, aZ, dc, I, j, R, dd, de, a0, a1, df, ai, aj int32
	var dg, dh, di, ak, dj, dk, dl, a2, G, dm, S, dn, do, dp, T, dq int32
	var dr, ds, al, dt, a3, am, an, ao, ap, aq, ar, du, dv, U, dw, dx int32
	var dy, V, W, J, X, Y, Z, aa, dz, dA, as, dB, dC, dD, a4, dE int32
	var k, l, n, o, p, q, r, s, dF, dG, dH, dI, dJ, dK, w, dL int32
	var dM, dN int32
	z = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	A = l0
	c = l1
	u = l2
	ab = z
	f = z
	at = z
	g = z
	h = z
	i = z
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	e = z
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	v = at
n:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(e == av) != 0 {
		goto o
	}
	K = ab
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	L = K
r:
	bY = m.G1
	if bY|L != 0 {
		goto s
	}
	ae = u >> 1
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	F = ae
	x = L
v:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	O = A
	af = F
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	y = x
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	C = g
	D = h
	E = i
D:
	aS = O
	d = af
	aT = f
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	j = aS
	R = aT
G:
	dd = m.G1
	if dd == 0 {
		goto H
	}
	aj = R
I:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	di = m.G1
	if di == 0 {
		goto L
	}
	ak = aj
M:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	a2 = ak
O:
	G = a2
P:
	dm = m.G1
	if dm != 0 {
		goto Q
	}
	S = v + 12
R:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	T = S
T:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	al = T
V:
	dt = m.G1
	if dt == 0 {
		goto W
	}
	a3 = al
	am = d
	an = y
	ao = G
	ap = C
	aq = D
	ar = E
X:
	du = m.G1
	if du == 0 {
		goto Y
	}
	U = a3
Z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
ab:
	dy = m.G1
	if dy == 0 {
		goto ac
	}
	V = U
	W = am
	J = an
	X = ao
	Y = ap
	Z = aq
	aa = ar
b:
	dz = m.G1
	if dz == 0 {
		goto ad
	}
	as = V
ae:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	dD = m.G1
	if dD == 0 {
		goto ah
	}
	a4 = J
ai:
	dE = m.G1
	if dE == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 36
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	be = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	A = ba
	c = bi
	u = bb
	ab = bc
	f = be
	at = bd
	g = bf
	h = bg
	i = bh
	goto j
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = s
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 36
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto l
m:
	br = m.G0
	au = br - 16
	m.G0 = au
	v = au
	goto n
o:
	bt = m.G1
	if bt == 2 {
		goto ak
	}
	B = u
al:
	bA = m.G1
	if bA == 2 {
		goto am
	}
	aw = 0
an:
	bH = m.G1
	if bH == 0 {
		goto ao
	}
	ac = B
ap:
	bJ = m.G1
	ay = 0
	if base.B2i32(bJ == ay)|base.B2i32(aw == ay) != 0 {
		goto aq
	}
ar:
	bL = m.G1
	if bL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		k = A
		l = u
		n = ab
		o = f
		p = g
		q = h
		r = i
		s = 0
		goto a
	}
	K = ad
	goto p
ak:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	B = bz
	goto al
at:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + aA
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ac
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aA
	ad = 0
	goto c
am:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aw = bG
	goto an
ao:
	if B&1 != 0 {
		goto au
	}
	if B == 0 {
		goto d
	}
	if B&2 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax&31 != 10 {
		goto d
	}
	ad = base.B2i32(ax&8192 == 0)
	goto c
au:
	ad = int32(uint32(B) >> 31)
	goto c
d:
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = bI
	goto ap
aq:
	az = 0
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16819254, az)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto at
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if K != 0 {
		a3 = A
		am = u
		an = K
		ao = f
		ap = g
		aq = h
		ar = i
		goto X
	}
	L = base.B2i32(u&1 == 0)
	goto r
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto av
	}
	aH = u
aw:
	ae = aH
	goto t
av:
	b0 = m.G1
	if b0 == 2 {
		goto ax
	}
	N = u
ay:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto az
	}
	aB = 0
aA:
	if base.B2i32(b7 == 0)|base.B2i32(aB == 0) != 0 {
		goto aB
	}
	aD = N
aC:
	ch = m.G1
	if ch == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	cs = m.G1
	if cs == aG {
		k = A
		l = u
		n = L
		o = f
		p = g
		q = h
		r = i
		s = aG
		goto a
	}
	aH = aF
	goto aw
ax:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	N = b6
	goto ay
aE:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aE
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = N
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aE
	aF = 0
	goto f
az:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aB = ce
	goto aA
aB:
	aC = 0
	m.StepsLeft = b - 1
	cf = Fn4279(m, N, aC)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aE
	}
	aD = cf
	goto aC
aD:
	aF = aD
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ae
	F = v + 8
	x = v + 4
	goto v
w:
	m.StepsLeft = b - 1
	Fn3678(m, A, F, x)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = A
		l = F
		n = x
		o = f
		p = g
		q = h
		r = i
		s = 2
		goto a
	}
	goto x
y:
	cx = base.B2i32(c == 0)
	if c == 0 {
		V = cx
		W = F
		J = x
		X = f
		Y = g
		Z = h
		aa = i
		goto b
	}
	aI = c & 3
	if aI != 0 {
		V = aI
		W = F
		J = x
		X = f
		Y = g
		Z = h
		aa = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = base.B2i32(H&31 != 7)
	if H&31 != 7 {
		V = cy
		W = H
		J = x
		X = f
		Y = g
		Z = h
		aa = i
		goto b
	}
	if H&8192 != 0 {
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = cz
aG:
	O = aJ
	af = 0
	goto z
aF:
	aJ = int32(uint32(H)>>15) & 127
	goto aG
A:
	aK = 0
	cB = m.G1
	if cB == 2 {
		goto aH
	}
	P = O
	aM = aK
aI:
	cI = m.G1
	if cI == 2 {
		goto aJ
	}
	aN = aK
aK:
	cP = m.G1
	if cP == 0 {
		goto aL
	}
	ag = aM
aM:
	cR = m.G1
	aO = 0
	if base.B2i32(cR == aO)|base.B2i32(aN == aO) != 0 {
		goto aN
	}
	aP = P
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = m.G1
	if c4 == 1 {
		k = O
		l = af
		n = x
		o = f
		p = g
		q = h
		r = i
		s = 3
		goto a
	}
	y = aR
	goto B
aH:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 8
	cF = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	cH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	P = cG
	aM = cH
	goto aI
aQ:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ag
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	aR = 0
	goto g
aJ:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aN = cO
	goto aK
aL:
	cQ = *(*int32)(unsafe.Add(a, _consts[27]))
	ag = cQ
	goto aM
aN:
	m.StepsLeft = b - 1
	cS = Fn1414(m, ag, P)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aQ
	}
	aP = cS
	goto aO
aP:
	aR = aP
	goto g
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = c7
	D = c6
	E = c + 12
	goto D
F:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&8192 != 0 {
		goto aR
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	aV = c9
aS:
	if aV <= d {
		a4 = y
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&8192 != 0 {
		goto aT
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+20)))
	db = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aX = da
	Q = db
aU:
	ah = 2
	if Q == 0 {
		I = ah
		goto e
	}
	if d < 0 {
		goto aV
	}
	if Q <= d {
		I = ah
		goto e
	}
	aZ = d
aW:
	dc = *(*int32)(unsafe.Add(a, uint32(aX+aZ<<2)))
	I = dc
e:
	j = I
	R = base.B2i32(I&255 == 14)
	goto G
aR:
	aV = int32(uint32(aU)>>15) & 127
	goto aS
aT:
	aX = c + 12
	Q = int32(uint32(aW)>>15) & 127
	goto aU
aV:
	aY = Q + d
	if 0 <= aY {
		aZ = aY
		goto aW
	}
	I = ah
	goto e
H:
	if R != 0 {
		ak = R
		goto M
	}
	de = base.B2i32(j == 0)
	if j == 0 {
		ai = de
		goto h
	}
	a0 = j & 3
	if a0 != 0 {
		ai = a0
		goto h
	}
	a1 = 0
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if df&31 == 20 {
		G = a1
		goto P
	}
	ai = a1
h:
	aj = ai
	goto I
J:
	m.StepsLeft = b - 1
	Fn2348(m, j, 20)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		k = j
		l = d
		n = y
		o = aj
		p = C
		q = D
		r = E
		s = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	dk = Fn6285(m, j)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		k = j
		l = d
		n = y
		o = ak
		p = C
		q = D
		r = E
		s = 5
		goto a
	}
	a2 = dk
	goto O
Q:
	S = j
	goto R
S:
	m.StepsLeft = b - 1
	do = Fn3751(m, D, C, G, S)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		k = S
		l = d
		n = y
		o = G
		p = C
		q = D
		r = E
		s = 6
		goto a
	}
	T = do
	goto T
U:
	m.StepsLeft = b - 1
	dr = Fn1428(m, y, T)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		k = T
		l = d
		n = y
		o = G
		p = C
		q = D
		r = E
		s = 7
		goto a
	}
	al = dr
	goto V
W:
	aS = al
	d = d + 1
	aT = G
	goto E
Y:
	dv = *(*int32)(unsafe.Add(a, _consts[3]))
	U = dv
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16949522, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		k = U
		l = am
		n = an
		o = ao
		p = ap
		q = aq
		r = ar
		s = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dA = *(*int32)(unsafe.Add(a, _consts[3]))
	as = dA
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, as, 16947975, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		k = as
		l = W
		n = J
		o = X
		p = Y
		q = Z
		r = aa
		s = 9
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.G0 = v + 16
	m.StepsLeft = b
	return a4
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, be, bf, bg, bh, bi, q, bj, bk, bl, bm, bn, bo, bp, bq, e int32
	var f, H, I, x, y, au, z, br, bs, bt, bu, bv, bw, bx, g, by int32
	var v, bz, bA, av, aw, V, J, A, bB, K, W, X, bC, ax, bD, bE int32
	var ay, bF, az, bG, aA, aB, Y, c, L, bH, bI, aC, N, h, d, bJ int32
	var aD, bK, bL, bM, bN, bO, bP, bQ, bR, s, bS, bT, bU, bV, bW, bX int32
	var bY, aE, bZ, aF, b0, Z, b1, aG, aH, b2, b3, b4, b5, b6, b7, b8 int32
	var aI, b9, ca, cb, cc, cd, aa, aJ, ce, O, cf, aK, aL, ab, cg, ch int32
	var ci, cj, ck, cl, cm, cn, P, co, cp, cq, cr, cs, ct, cu, cv, aM int32
	var aN, cw, cx, aO, cy, cz, cA, cB, cC, cD, aP, cE, cF, cG, cH, cI int32
	var aQ, cJ, aR, t, cK, Q, cL, ac, i, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, u, cU, cV, cW, cX, cY, cZ, c0, aS, c1, aT, c2, ad, c3, aU int32
	var aV, c4, c5, c6, c7, c8, c9, da, aW, db, dc, dd, de, df, ae, dg int32
	var R, dh, aX, aY, af, di, dj, dk, dl, dm, dn, do, dp, S, dq, dr int32
	var ds, dt, du, dv, dw, dx, aZ, a0, dy, dz, a1, dA, dB, dC, dD, dE int32
	var dF, a2, dG, dH, dI, dJ, dK, a3, dL, ag, dM, B, ah, dN, ai, a4 int32
	var aj, ak, a5, a6, dO, w, C, D, E, F, dP, dQ, dR, a7, al, am int32
	var an, ao, dS, dT, T, dU, dV, dW, a8, ap, aq, ar, as, dX, dY, U int32
	var dZ, d0, d1, a9, ba, bb, bc, bd, d2, d3, at, d4, d5, d6, j, k int32
	var l, n, o, p, d7, d8, d9, ea, eb, ec, r, ed, ee, ef int32
	G = 0
	be = m.G1
	if be == 2 {
		goto k
	}
	e = l0
	f = l1
	H = l2
	I = l3
	x = l4
	y = G
	au = G
	z = G
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	g = G
n:
	by = m.G1
	if by != 0 {
		goto o
	}
	v = base.B2i32(e == 0)
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	V = y
	J = v
	A = z
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	X = V
t:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(g == ax) != 0 {
		goto u
	}
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	ay = X
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	Y = e
	c = ay
	L = J
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	N = Y
	h = L
	d = A
B:
	bJ = m.G1
	if h != 0 {
		goto C
	}
	aD = 1
D:
	if aD == 0 {
		t = N
		goto g
	}
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	O = N
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	ab = O
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aR = ab
J:
	t = aR
g:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	Q = f
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	i = Q
N:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	R = t
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	af = R
R:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ag = af
T:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	B = ag
	ah = i
h:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	a4 = ah
W:
	aj = B
	ak = a4
	a5 = h
	a6 = d
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	w = aj
	C = ak
	D = c
	E = a5
	F = a6
b:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	dR = m.G1
	if dR == 0 {
		goto ab
	}
	a7 = w
	al = C
	am = D
	an = E
	ao = F
ac:
	dS = m.G1
	if dS == 0 {
		goto ad
	}
	T = a7
ae:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
ag:
	dW = m.G1
	if dW == 0 {
		goto ah
	}
	a8 = T
	ap = al
	aq = am
	ar = an
	as = ao
ai:
	dX = m.G1
	if dX == 0 {
		goto aj
	}
	U = a8
ak:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	d1 = m.G1
	if d1 == 0 {
		goto an
	}
	a9 = U
	ba = ap
	bb = aq
	bc = ar
	bd = as
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	at = a9
aq:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
as:
	d6 = m.G1
	if d6 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bj
	f = bq
	H = bk
	I = bl
	x = bm
	y = bn
	au = bo
	z = bp
	goto l
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = p
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 32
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
	g = bx
	goto n
o:
	v = au
	goto p
q:
	if v != 0 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	if e&3 != 0 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA&31 != 12 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aw = av & -2
	V = aw
	J = aw
	A = av
	goto r
s:
	K = V
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17892528 {
		ay = K
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto au
	}
	X = W
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, J, 17892528)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = e
		k = f
		l = X
		n = J
		o = A
		p = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	az = e + 20
	if A&1 == 0 {
		goto av
	}
	aA = az
aw:
	aB = 0
	Y = aB
	c = aA
	L = base.B2i32(aB < f)
	goto z
av:
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bG
	goto aw
A:
	if L != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(H)))
		N = 0
		h = base.B2i32(aC == 2)
		d = aC
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aj = Y
	ak = bI
	a5 = L
	a6 = A
	goto X
C:
	aD = bJ
	goto D
E:
	bL = m.G1
	if bL == 2 {
		goto ax
	}
	s = d
ay:
	bS = m.G1
	if bS == 2 {
		goto az
	}
	aE = 0
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
	Z = s
aC:
	b1 = m.G1
	aG = 0
	if base.B2i32(b1 == aG)|base.B2i32(aE == aG) != 0 {
		goto aD
	}
aE:
	b3 = m.G1
	if b3 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = 1
	ce = m.G1
	if ce == aJ {
		j = N
		k = f
		l = c
		n = h
		o = d
		p = aJ
		goto a
	}
	O = aa
	goto F
ax:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	s = bR
	goto ay
aG:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aH
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aI
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = Z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aI
	aa = 0
	goto c
az:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aE = bY
	goto aA
aB:
	if s&1 != 0 {
		goto aH
	}
	if s == 0 {
		goto d
	}
	if s&2 != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if aF&31 != 10 {
		goto d
	}
	aa = base.B2i32(aF&8192 == 0)
	goto c
aH:
	aa = int32(uint32(s) >> 31)
	goto c
d:
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = b0
	goto aC
aD:
	aH = 0
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16819254, aH)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aG
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if O != 0 {
		a7 = O
		al = f
		am = c
		an = h
		ao = d
		goto ac
	}
	aK = 0
	aL = base.B2i32(d&1 == aK)
	if aL != aK {
		ab = aL
		goto H
	}
	t = d >> 1
	goto g
I:
	ch = m.G1
	if ch == 2 {
		goto aI
	}
	P = d
aJ:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto aK
	}
	aM = 0
aL:
	if base.B2i32(co == 0)|base.B2i32(aM == 0) != 0 {
		goto aM
	}
	aO = P
aN:
	cy = m.G1
	if cy == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cJ = m.G1
	if cJ == 1 {
		j = ab
		k = f
		l = c
		n = h
		o = d
		p = 2
		goto a
	}
	aR = aQ
	goto J
aI:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto aJ
aP:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aN
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aP
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = P
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aP
	aQ = 0
	goto i
aK:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aM = cv
	goto aL
aM:
	aN = 0
	m.StepsLeft = b - 1
	cw = Fn4279(m, P, aN)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aP
	}
	aO = cw
	goto aN
aO:
	aQ = aO
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	Q = base.B2i32(f == 1)
	goto L
M:
	if Q != 0 {
		B = t
		ah = Q
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ac == 2 {
		B = t
		ah = ac
		goto h
	}
	i = ac
	goto N
O:
	cN = m.G1
	if cN == 2 {
		goto aQ
	}
	u = i
aR:
	cU = m.G1
	if cU == 2 {
		goto aS
	}
	aS = 0
aT:
	c1 = m.G1
	if c1 == 0 {
		goto aU
	}
	ad = u
aV:
	c3 = m.G1
	aU = 0
	if base.B2i32(c3 == aU)|base.B2i32(aS == aU) != 0 {
		goto aW
	}
aX:
	c5 = m.G1
	if c5 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dg = m.G1
	if dg == 1 {
		j = t
		k = i
		l = c
		n = h
		o = d
		p = 3
		goto a
	}
	R = ae
	goto P
aQ:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	u = cT
	goto aR
aZ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aV
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aW
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + aW
	ae = 0
	goto e
aS:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aS = c0
	goto aT
aU:
	if u&1 != 0 {
		goto a0
	}
	if u == 0 {
		goto f
	}
	if u&2 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT&31 != 10 {
		goto f
	}
	ae = base.B2i32(aT&8192 == 0)
	goto e
a0:
	ae = int32(uint32(u) >> 31)
	goto e
f:
	c2 = *(*int32)(unsafe.Add(a, _consts[15]))
	ad = c2
	goto aV
aW:
	aV = 0
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16819254, aV)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aZ
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if R != 0 {
		a8 = R
		ap = i
		aq = c
		ar = h
		as = d
		goto ai
	}
	aX = 0
	aY = base.B2i32(i&1 == aX)
	if aY != aX {
		af = aY
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = i >> 1
	m.StepsLeft = b
	return c
S:
	dj = m.G1
	if dj == 2 {
		goto a1
	}
	S = i
a2:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto a3
	}
	aZ = 0
a4:
	if base.B2i32(dq == 0)|base.B2i32(aZ == 0) != 0 {
		goto a5
	}
	a1 = S
a6:
	dA = m.G1
	if dA == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = m.G1
	if dL == 1 {
		j = af
		k = i
		l = c
		n = h
		o = d
		p = 4
		goto a
	}
	ag = a3
	goto T
a1:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	S = dp
	goto a2
a8:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + a2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = S
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a2
	a3 = 0
	goto j
a3:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aZ = dx
	goto a4
a5:
	a0 = 0
	m.StepsLeft = b - 1
	dy = Fn4279(m, S, a0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a8
	}
	a1 = dy
	goto a6
a7:
	a3 = a1
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	m.StepsLeft = b
	return c
V:
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(ai) < uint32(B) {
		a9 = B
		ba = ai
		bb = c
		bc = h
		bd = d
		goto ao
	}
	a4 = ai
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(x))) = ak - aj
	m.StepsLeft = b
	return c
Z:
	m.StepsLeft = b - 1
	Fn2372(m, w, 16819401)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = w
		k = C
		l = D
		n = E
		o = F
		p = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dT = *(*int32)(unsafe.Add(a, _consts[3]))
	T = dT
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16949522, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = T
		k = al
		l = am
		n = an
		o = ao
		p = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dY = *(*int32)(unsafe.Add(a, _consts[3]))
	U = dY
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16949573, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = U
		k = ap
		l = aq
		n = ar
		o = as
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	d3 = *(*int32)(unsafe.Add(a, _consts[3]))
	at = d3
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16949290, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = at
		k = ba
		l = bb
		n = bc
		o = bd
		p = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, br, bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, bC, bD, l int32
	var n, aL, aM, O, aN, ag, ah, bE, bF, bG, bH, bI, bJ, bK, j, bL int32
	var aO, aP, aQ, k, bM, aR, bN, bO, P, Q, bP, aS, C, bQ, bR, bS int32
	var bT, bU, D, bV, bW, bX, bY, bZ, c, o, E, aT, F, b0, b1, b2 int32
	var b3, b4, b5, b6, R, b7, b8, aU, ai, G, b9, ca, aV, aW, aX, p int32
	var q, cb, aj, aY, cc, aZ, cd, ce, cf, a0, cg, H, ch, ci, I, J int32
	var cj, a1, ck, cl, ak, al, am, cm, cn, an, co, cp, cq, ao, ap, aq int32
	var ar, cr, cs, ct, cu, cv, cw, K, cx, cy, cz, a2, cA, S, cB, as int32
	var cC, a3, a4, T, e, d, f, cD, at, a5, U, r, s, a6, t, au int32
	var cE, av, a7, aw, ax, V, a8, a9, ay, ba, bb, bc, bd, az, be, bf int32
	var cF, bg, bh, bi, aA, cG, W, cH, bj, cI, cJ, bk, aB, X, cK, cL int32
	var Y, cM, cN, cO, aC, aD, aE, cP, bl, aF, aG, aH, cQ, cR, Z, cS int32
	var cT, cU, L, aI, bm, aa, cV, cW, ab, ac, cX, cY, cZ, bn, c0, bo int32
	var c1, bp, bq, ad, u, ae, af, N, c2, c3, aJ, c4, c5, aK, c6, v int32
	var w, x, y, z, A, B, c7, c8, c9, da, db, dc, h, dd, de, df int32
	i = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	l = l0
	n = l1
	aL = i
	aM = i
	O = i
	aN = i
	ag = i
	ah = i
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	j = i
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	aQ = aL
	k = aN
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	P = aQ
	Q = aM
o:
	bP = m.G1
	aS = 0
	if base.B2i32(bP == aS)|base.B2i32(j == aS) != 0 {
		goto p
	}
	S = P
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	T = S
	e = Q
	d = ag
	f = ah
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	W = l
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	bk = W
	aB = T
	X = O
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	Y = bk
A:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	aC = Y
	aD = aB
	aE = X
E:
	cP = m.G1
	if cP == 0 {
		goto F
	}
	bl = aC
	aF = aD
	aG = e
	aH = aE
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	Z = bl
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	L = Z
	aI = aF
	bm = aG
	aa = aH
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	ab = aI
	ac = bm
O:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
	bn = ab
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	bp = L
	bq = d
S:
	ad = bp
	u = bn
	ae = ac
	af = aa
	N = bq
b:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	aJ = ad
U:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	aK = u
e:
	c6 = m.G1
	if c6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bw
	n = bD
	aL = bx
	aM = by
	O = bz
	aN = bA
	ag = bB
	ah = bC
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = B
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 32
	m.StepsLeft = b
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	j = bK
	goto k
l:
	aO = m.G0
	aP = aO - 16
	m.G0 = aP
	aQ = aO
	k = aP
	goto m
n:
	if n != 0 {
		aR = l - -64
		bN = *(*int32)(unsafe.Add(a, uint32(aR)))
		bO = *(*int32)(unsafe.Add(a, uint32(bN+8)))
		P = bO
		Q = aR
		goto o
	}
	aK = 2
	goto e
p:
	C = 0
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	c = P
	o = n
	E = C
	aT = C
	F = C
Z:
	b0 = m.G1
	if b0 == 2 {
		goto aa
	}
	R = C
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
	ai = C
	G = aT
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	aX = ai
	p = E
	q = F
af:
	cb = m.G1
	if cb == 0 {
		goto ag
	}
ah:
	cc = m.G1
	aZ = 0
	if base.B2i32(cc == aZ)|base.B2i32(R == aZ) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	I = p
	J = q
c:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(R == 1) != 0 {
		goto an
	}
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	ak = c
	al = I
	am = J
f:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	an = ak
ar:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(R == 2) != 0 {
		goto as
	}
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cA = m.G1
	if cA == 1 {
		v = l
		w = P
		x = Q
		y = O
		z = ag
		A = ah
		B = 0
		goto a
	}
	S = a2
	goto q
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = bV
	o = bW
	E = bZ
	aT = bX
	F = bY
	goto Z
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ar
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ap
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	a2 = 0
	goto g
aa:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	R = b6
	goto ab
ac:
	b8 = m.G0
	aU = b8 - 16
	m.G0 = aU
	ai = base.B2i32(c == 0)
	G = aU
	goto ad
ae:
	if ai != 0 {
		I = E
		J = F
		goto c
	}
	if c&3 != 0 {
		I = E
		J = F
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&31 != 12 {
		I = E
		J = F
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = aV & -2
	aX = aW
	p = aW
	q = aV
	goto af
ag:
	aj = aX
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 17893248 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aY != 0 {
		aj = aY
		goto av
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2371(m, p, 17893248)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ao = c
		ap = p
		aq = q
		ar = 0
		goto d
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a0 = c + 20
	if q&1 == 0 {
		goto aw
	}
	H = a0
ax:
	if o < 0 {
		ak = H
		al = p
		am = q
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if ch <= o {
		ak = H
		al = p
		am = q
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o<<2+H+4)))
	m.G0 = G + 16
	a2 = ci
	goto g
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	H = cg
	goto ax
an:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16785271)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ck = m.G1
	if ck == a1 {
		ao = c
		ap = I
		aq = J
		ar = a1
		goto d
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	cn = *(*int32)(unsafe.Add(a, _consts[49]))
	an = cn
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16875129, G)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ao = an
		ap = al
		aq = am
		ar = 2
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if S != 0 {
		aK = S
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	cC = *(*int32)(unsafe.Add(a, uint32(as+20)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cC+n<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	T = base.B2i32(uint32(a4) <= uint32(a3))
	e = a4
	d = as
	f = a3
	goto s
t:
	if T != 0 {
		cG = *(*int32)(unsafe.Add(a, _consts[42]))
		W = cG
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = at + f
	U = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(U)
	r = f + 1
	if uint32(e) <= uint32(r) {
		bk = l
		aB = U
		X = r
		goto y
	}
	if U&32 == 0 {
		L = l
		aI = U
		bm = e
		aa = r
		goto M
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+at))))
	a6 = s & 1
	if a6 != 0 {
		aC = a6
		aD = s
		aE = r
		goto E
	}
	if s != 0 {
		goto ay
	}
	t = 9
az:
	au = r + t
	cE = base.B2i32(uint32(e) < uint32(au))
	if uint32(e) < uint32(au) {
		bl = t
		aF = s
		aG = cE
		aH = au
		goto G
	}
	av = t - 1
	a7 = 3
	aw = av & a7
	if uint32(t-2) < uint32(a7) {
		goto aA
	}
	ax = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = ax + 4
	if av&-4 != V {
		ax = V
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V+a5-2)))
	a9 = 16711935
	ay = base.I32_rotr(a8&a9, int32(8))
	ba = ay | base.I32_rotr(a8, int32(24))&a9
	if aw == 0 {
		ad = V
		u = ba
		ae = aw
		af = ay
		N = d
		goto b
	}
	bb = ba
	bc = ay
	bd = ax + 5
aC:
	az = at + (bd + f) + 1
	be = bb
	bf = aw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bg = cF | be<<8
	bh = 1
	bi = az + bh
	aA = bf - bh
	if aA != 0 {
		az = bi
		be = bg
		bf = aA
		goto aD
	}
	ad = bi
	u = bg
	ae = aA
	af = bc
	N = d
	goto b
ay:
	t = base.I32_ctz(s) + 1
	goto az
aA:
	bb = int32(uint32(s) >> (uint(t) % 32))
	bc = av
	bd = 1
	goto aC
v:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16866884, 0)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cI = m.G1
	if cI == bj {
		v = W
		w = T
		x = e
		y = O
		z = d
		A = f
		B = bj
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	cL = *(*int32)(unsafe.Add(a, _consts[49]))
	Y = cL
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16783734, k)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		v = Y
		w = aB
		x = e
		y = X
		z = d
		A = f
		B = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ad = aC
	u = int32(uint32(aD) >> 1)
	ae = e
	af = aE
	N = d
	goto b
H:
	cR = *(*int32)(unsafe.Add(a, _consts[42]))
	Z = cR
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16870244, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		v = Z
		w = aF
		x = aG
		y = aH
		z = d
		A = f
		B = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cW = *(*int32)(unsafe.Add(a, uint32(aI&31<<2)+uint32(_consts[50])))
	ab = cW
	ac = k + 12
	goto O
P:
	m.StepsLeft = b - 1
	cY = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, L, ac, aa)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = L
		w = ab
		x = ac
		y = aa
		z = d
		A = f
		B = 4
		goto a
	}
	bn = cY
	goto Q
R:
	bo = L - -64
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = bo
	bq = c1
	goto S
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aJ = c3
	goto U
V:
	m.StepsLeft = b - 1
	Fn3794(m, aJ, n, u)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		v = aJ
		w = u
		x = ae
		y = af
		z = N
		A = f
		B = 5
		goto a
	}
	goto W
X:
	m.G0 = k + 16
	m.StepsLeft = b
	return aK
}
func Fn3829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, h, e, c, aB, z, A, B, aC, V, C, bj, bk, bl, bm, bn int32
	var bo, bp, q, bq, br, aD, bs, W, D, bt, X, bu, aE, bv, bw, ao int32
	var bx, aF, by, Y, bz, bA, aG, bB, r, bC, bD, bE, bF, ap, bG, bH int32
	var aH, aI, aJ, aK, bI, aq, aL, bJ, i, aM, f, l, ar, n, aN, bK int32
	var E, Z, bL, aO, aa, F, G, H, aP, aQ, as, at, bM, bN, bO, au int32
	var bP, I, ab, J, K, ac, bQ, aR, aS, ad, ae, aT, av, aw, aU, af int32
	var ag, ah, p, j, s, bR, aV, ai, bS, aW, aj, ax, ak, al, bT, am int32
	var ay, aX, bU, aY, aZ, t, o, u, v, w, x, bV, bW, y, a0, bX int32
	var a1, bY, a2, an, bZ, b0, b1, az, b2, b3, b4, a3, aA, b5, L, N int32
	var O, P, Q, R, S, T, U, b6, b7, b8, b9, ca, cb, g, cc, cd int32
	var ce int32
	_ = bT
	k = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	h = l0
	e = l1
	c = l2
	aB = k
	z = k
	A = k
	B = k
	aC = k
	V = k
	C = k
h:
	bj = m.G1
	if bj == 2 {
		goto i
	}
	q = k
j:
	bq = m.G1
	if bq == 0 {
		goto k
	}
	W = aB
	D = aC
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	X = W
n:
	bu = m.G1
	aE = 0
	if base.B2i32(bu == aE)|base.B2i32(q == aE) != 0 {
		goto o
	}
	ao = X
p:
	bx = m.G1
	if bx == 0 {
		aA = ao
		goto d
	}
	aF = ao
q:
	by = m.G1
	if by != 0 {
		goto r
	}
	Y = e + 24
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	r = V
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	ap = Y
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	at = ap
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	au = at
A:
	bP = m.G1
	if bP == 0 {
		aA = au
		goto d
	}
	I = au
	ab = z
	J = A
	K = B
	ac = C
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	af = e
	ag = I
	ah = ab
	p = J
	j = K
	s = ac
c:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	aZ = ag
E:
	t = af
	o = aZ
	u = ah
	v = p
	w = j
	x = s
b:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	an = h
G:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 3) != 0 {
		goto H
	}
	az = an
I:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(q == 4) != 0 {
		goto J
	}
	a3 = o
K:
	aA = a3
d:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 40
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
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = a9
	e = bi
	c = ba
	aB = bb
	z = bc
	A = bd
	B = be
	aC = bf
	V = bg
	C = bh
	goto h
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = U
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = T
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 40
	m.StepsLeft = b
	return 0
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	q = bp
	goto j
k:
	br = m.G0
	aD = br - 16
	m.G0 = aD
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	W = base.B2i32(bs != 142)
	D = aD
	goto l
m:
	if W != 0 {
		aF = W
		goto q
	}
	X = e + 40
	goto n
o:
	m.StepsLeft = b - 1
	bv = Fn3836(m, h, c, e, X)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		L = h
		N = e
		O = X
		P = z
		Q = A
		R = B
		S = V
		T = C
		U = 0
		goto a
	}
	ao = bv
	goto p
r:
	Y = aF
	goto s
t:
	m.StepsLeft = b - 1
	bA = Fn3831(m, h, Y, c)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bB = m.G1
	if bB == aG {
		L = h
		N = e
		O = Y
		P = z
		Q = A
		R = B
		S = V
		T = C
		U = aG
		goto a
	}
	r = bA
	goto u
v:
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+100)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	ap = bF & 1
	goto w
x:
	if ap == 0 {
		goto M
	}
N:
	i = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	aM = 8
	f = *(*int32)(unsafe.Add(a, uint32(e+aM)))
	l = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ar = *(*int32)(unsafe.Add(a, uint32(l+aM)))
	n = *(*int32)(unsafe.Add(a, uint32(c+112)))
	aN = ar + n<<2
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(f) < uint32(bK) {
		I = n
		ab = aN
		J = i
		K = f
		ac = l
		goto B
	}
	E = n + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(E) < uint32(Z) {
		goto O
	}
P:
	t = E
	o = n + i
	u = Z
	v = i
	w = f
	x = l
	goto b
Q:
	at = bJ
	goto y
M:
	bH = m.G0
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	if aH != 0 {
		aq = aH
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bH-16)+12)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if aK == aJ {
		aq = aJ
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	aq = bI
e:
	aL = *(*int32)(unsafe.Add(a, uint32(aq+316)))
	bJ = base.B2i32(aL&-3 == 0)
	if aL&-3 == 0 {
		goto Q
	}
	goto N
R:
	aO = n + 9
	if uint32(aO) < uint32(Z) {
		goto S
	}
	aa = Z
T:
	if uint32(aa) <= uint32(E) {
		af = E
		ag = n
		ah = aa
		p = i
		j = f
		s = l
		goto c
	}
	F = ar + n<<2 + 4
	G = n
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(f) < uint32(H) {
		goto V
	}
	if H == f {
		goto W
	}
	aQ = F + 4
	as = G + 1
	if aa-1 != as {
		F = aQ
		G = as
		goto U
	}
	af = aQ
	ag = as
	ah = H
	p = i
	j = f
	s = l
	goto c
O:
	bL = *(*int32)(unsafe.Add(a, uint32(ar+E<<2)))
	if uint32(bL) <= uint32(f) {
		goto R
	}
	goto P
S:
	aa = aO
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = G
	t = F
	o = G + i
	u = H
	v = i
	w = f
	x = l
	goto b
W:
	aP = G + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aP
	t = F
	o = aP + i
	u = H
	v = i
	w = f
	x = l
	goto b
z:
	m.StepsLeft = b - 1
	bN = Fn5880(m, r)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		L = h
		N = e
		O = at
		P = z
		Q = A
		R = B
		S = r
		T = C
		U = 2
		goto a
	}
	au = bN
	goto A
C:
	aR = I - 8
	if uint32(I) < uint32(aR) {
		goto X
	}
	aS = aR
Y:
	ad = ab - 4
	ae = I
	aT = ab
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(aS) {
		af = ad
		ag = ae
		ah = aT
		p = J
		j = K
		s = ac
		goto c
	}
	av = ae - 1
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	aU = ad - 4
	if uint32(K) < uint32(aw) {
		ad = aU
		ae = av
		aT = aw
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = av
	t = aU
	o = av + J
	u = aw
	v = J
	w = K
	x = ac
	goto b
X:
	aS = 0
	goto Y
D:
	aV = 8
	ai = D + aV
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s+aV)))
	aj = 0
	ax = bS - 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(uint32(ax-aj)>>1) + aj
	al = *(*int32)(unsafe.Add(a, uint32(aW+ak<<2)))
	if j == al {
		goto ab
	}
	bT = base.B2i32(uint32(al) < uint32(j))
	if uint32(al) < uint32(j) {
		goto ac
	}
	am = aj
ad:
	if uint32(al) < uint32(j) {
		goto ae
	}
	ay = ak - 1
af:
	if uint32(am) <= uint32(ay) {
		aj = am
		ax = ay
		goto aa
	}
	aX = am - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX + p
	bU = *(*int32)(unsafe.Add(a, uint32(aW+aX<<2)))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j - bU
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aY - p
	aZ = aY
	goto E
ab:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = p + ak
	goto ag
ac:
	am = ak + 1
	goto ad
ae:
	ay = ax
	goto af
F:
	bW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if y == 0 {
		goto f
	}
	if y&3 != 0 {
		goto f
	}
	if a0&31 == 5 {
		a2 = y
		goto ah
	}
f:
	if a0&8192 != 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y+20)))
	a1 = bX
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bY
ah:
	an = a2
	goto G
ai:
	a1 = y + 12
	goto aj
H:
	m.StepsLeft = b - 1
	b0 = Fn5945(m, r, an, o)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		L = an
		N = t
		O = o
		P = u
		Q = v
		R = w
		S = r
		T = x
		U = 3
		goto a
	}
	az = b0
	goto I
J:
	m.StepsLeft = b - 1
	b3 = Fn5012(m, az)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		L = az
		N = t
		O = o
		P = u
		Q = v
		R = w
		S = r
		T = x
		U = 4
		goto a
	}
	a3 = b3
	goto K
L:
	m.G0 = D + 16
	m.StepsLeft = b
	return aA
}
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, d, i, j, g, k, ag, ah, ai, p, q, a0, a1, a2, a3, a4 int32
	var a5, a6, l, a7, a8, n, S, aj, b, r, s, a9, ba, ak, al, bb int32
	var am, bc, an, ao, T, I, bd, ap, U, be, bf, D, bg, aq, ar, as int32
	var at, bh, J, K, L, N, bi, V, bj, bk, W, bl, au, av, aw, bm int32
	var bn, t, u, E, ax, ay, bo, F, G, H, bp, bq, br, X, bs, bt int32
	var O, bu, P, Q, bv, bw, bx, az, aA, by, aB, aC, aD, aE, bz, bA int32
	var Y, R, Z, aa, ab, ac, ad, bB, bC, bD, bE, ae, aF, aG, af, aH int32
	var aI, aJ, bF, bG, bH, aK, h, bI, v, w, x, y, z, A, B, C int32
	var bJ, bK, bL, bM, bN, bO, f, bP, bQ, bR int32
	o = 0
	aL = m.G1
	if aL == 2 {
		goto c
	}
	d = l0
	i = l1
	j = l2
	g = l3
	k = l4
	ag = o
	ah = o
	ai = o
	p = o
	q = o
d:
	a0 = m.G1
	if a0 == 2 {
		goto e
	}
	l = o
f:
	a7 = m.G1
	if a7 == 0 {
		goto g
	}
	b = ag
	r = ah
	s = ai
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	T = j
	I = r
j:
	bd = m.G1
	ap = 0
	if base.B2i32(bd == ap)|base.B2i32(l == ap) != 0 {
		goto k
	}
	D = I
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	as = T
	at = D
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	J = as
	K = at
	L = s
	N = p
p:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	W = d
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	t = W
	u = J
	E = K
	ax = L
	ay = N
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	F = ax
	G = ay
	H = q
v:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	X = g
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	O = X
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	P = u
	Q = O
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	az = P
	aA = Q
F:
	by = m.G1
	if by == 0 {
		goto G
	}
	Y = t
	R = az
	Z = aA
	aa = E
	ab = F
	ac = G
	ad = H
H:
	bB = m.G1
	if bB == 0 {
		goto I
	}
J:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	bE = m.G1
	if bE == 0 {
		goto M
	}
	ae = Y
	aF = R
	aG = Z
	af = aa
	aH = ab
	aI = ac
	aJ = ad
N:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	aK = af
P:
	h = aK
a:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 40
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aQ
	i = aZ
	j = aR
	g = aS
	k = aT
	ag = aU
	ah = aV
	ai = aW
	p = aX
	q = aY
	goto d
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = C
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 40
	m.StepsLeft = c
	return 0
e:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = a6
	goto f
g:
	a8 = m.G0
	n = a8 - 48
	m.G0 = n
	S = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	aj = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aj
	b = n
	r = S
	s = aj
	goto h
i:
	switch j {
	case 0:
	case 1:
		as = j
		at = r
		goto n
	case 2, 3:
		t = d
		u = j
		E = r
		ax = s
		ay = p
		goto t
	default:
		Y = d
		R = j
		Z = g
		aa = r
		ab = s
		ac = p
		ad = q
		goto H
	}
	if k != 0 {
		ae = d
		aF = j
		aG = g
		af = r
		aH = s
		aI = p
		aJ = q
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = ba - -64
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	am = bb + 36
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bc
S:
	T = an
	I = ao
	goto j
R:
	an = ak
	ao = al
	goto S
k:
	U = 0
	m.StepsLeft = c - 1
	be = Fn3767(m, d, I, -1, 14, U, U)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		v = d
		w = T
		x = g
		y = I
		z = s
		A = p
		B = q
		C = U
		goto b
	}
	D = be
	goto l
m:
	aq = i + 12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = D
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = D
	h = 1
	goto a
o:
	J = b + 16
	K = 0
	L = b + 40
	N = b + 44
	goto p
q:
	V = 1
	m.StepsLeft = c - 1
	bj = Fn3884(m, d, J, V, g, k, 0, L, N)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == V {
		v = d
		w = J
		x = g
		y = K
		z = L
		A = N
		B = q
		C = V
		goto b
	}
	W = bj
	goto r
s:
	if W == 0 {
		h = K
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au != 0 {
		av = i + 12
		aw = *(*int32)(unsafe.Add(a, uint32(av)))
		*(*int32)(unsafe.Add(a, uint32(aw+4))) = au
		bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(av))) = bm
		bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(bn+8))) = aw
		h = 1
		goto a
	}
	h = 1
	goto a
u:
	F = b + 16
	G = b + 40
	H = b + 44
	goto v
w:
	m.StepsLeft = c - 1
	bq = Fn3884(m, t, F, u, g, k, 0, G, H)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		v = t
		w = u
		x = g
		y = E
		z = F
		A = G
		B = H
		C = 2
		goto b
	}
	X = bq
	goto x
y:
	if X == 0 {
		h = E
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = bt
	goto z
A:
	if O != 0 {
		az = u
		aA = O
		goto F
	}
	P = base.B2i32(u == 2)
	Q = b + 16
	goto B
C:
	m.StepsLeft = c - 1
	Fn3885(m, t, i, Q, k, P)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		v = t
		w = P
		x = Q
		y = E
		z = F
		A = G
		B = H
		C = 3
		goto b
	}
	goto D
E:
	h = 1
	goto a
G:
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 0 {
		h = aB
		goto a
	}
	aD = i + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = aC
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bA+8))) = aE
	h = aB
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	goto J
K:
	m.StepsLeft = c - 1
	Fn2365(m, 16884059, b)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		v = Y
		w = R
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = 4
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = c - 1
	bG = Fn3774(m, ae, i, k, 0)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		v = ae
		w = aF
		x = aG
		y = af
		z = aH
		A = aI
		B = aJ
		C = 5
		goto b
	}
	aK = bG
	goto P
Q:
	m.G0 = b + 48
	m.StepsLeft = c
	return h
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, aJ, l, g int32
	var f, aa, ab, ac, A, aK, aL, aM, aN, aO, aP, aQ, n, aR, aS, L int32
	var aT, aU, B, o, b, aV, ad, aW, aX, N, aY, O, aZ, P, ae, af int32
	var a0, C, Q, a1, a2, ag, a3, ah, ai, d, D, a4, a5, a6, h, E int32
	var a7, a8, a9, R, ba, S, bb, T, aj, ak, bc, F, U, bd, be, bf int32
	var al, am, e, an, bg, ao, ap, aq, z, i, ar, V, bh, as, bi, bj int32
	var G, H, I, J, K, bk, bl, bm, at, bn, au, av, aw, j, q, W int32
	var bo, bp, bq, X, Y, Z, ax, br, bs, bt, bu, r, s, t, u, v int32
	var w, x, bv, bw, bx, by, bz, bA, p, bB, bC, bD int32
	_ = bs
	y = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	l = l0
	g = l1
	f = l2
	aa = y
	ab = y
	ac = y
	A = y
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	n = y
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	B = aa
	o = ab
	b = ac
i:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(n == ad) != 0 {
		goto j
	}
	N = B
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	O = base.B2i32(N == 0)
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	C = O
	Q = A
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	ah = l
q:
	ai = ah
	d = C
	D = Q
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	h = ai
	E = o
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	R = E
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	S = base.B2i32(R == 0)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = S
	U = D
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	al = h
B:
	am = al
	e = F
	an = U
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	G = am
	H = g
	I = f
	J = d
	K = an
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
	at = H
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
	X = G
	Y = at
	Z = I
	ax = J
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 5) != 0 {
		goto J
	}
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aD
	g = aJ
	f = aE
	aa = aF
	ab = aG
	ac = aH
	A = aI
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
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
	n = aQ
	goto g
h:
	aS = m.G0
	L = aS - 16
	m.G0 = L
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	B = L + 8
	o = aU
	b = L
	goto i
j:
	m.StepsLeft = c - 1
	aW = Fn5818(m, o, l, B)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = l
		s = g
		t = f
		u = B
		v = o
		w = A
		x = 0
		goto a
	}
	N = aW
	goto k
l:
	O = N
	goto m
n:
	if O == 0 {
		goto M
	}
	af = A
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	C = a0
	Q = af
	goto o
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = base.B2i32(0 <= P)
	if 0 <= P {
		ai = l
		d = P
		D = ae
		goto r
	}
	af = ae
	goto N
p:
	m.StepsLeft = c - 1
	a2 = Fn5821(m, o, l, C)
	a = m.M
	c = m.StepsLeft
	ag = 1
	a3 = m.G1
	if a3 == ag {
		r = l
		s = g
		t = f
		u = C
		v = o
		w = Q
		x = ag
		goto a
	}
	ah = a2
	goto q
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	h = a6
	E = b + 8
	goto t
u:
	m.StepsLeft = c - 1
	a8 = Fn5818(m, h, g, E)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = h
		s = g
		t = f
		u = d
		v = E
		w = D
		x = 2
		goto a
	}
	R = a8
	goto v
w:
	S = R
	goto x
y:
	if S == 0 {
		goto O
	}
	ak = D
P:
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	F = bc
	U = ak
	goto z
O:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = base.B2i32(0 <= T)
	if 0 <= T {
		am = h
		e = T
		an = aj
		goto C
	}
	ak = aj
	goto P
A:
	m.StepsLeft = c - 1
	be = Fn5821(m, h, g, F)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		r = h
		s = g
		t = f
		u = d
		v = F
		w = U
		x = 3
		goto a
	}
	al = be
	goto B
D:
	if uint32(d) < 128 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	ao = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		z = ao
		i = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	ap = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		z = ap
		i = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ap)
	aq = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		z = aq
		i = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aq)
	z = 0
	i = 4
b:
	ar = 12
	V = 1
	bh = (z<<(uint(V)%32) | V) << (uint(i) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-i+ar))) = uint8(bh)
	as = f + ar
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	G = 0
	H = bj
	I = as
	J = i + V
	K = b + (i ^ -1) + 13
	goto E
Q:
	z = d
	i = 0
	goto b
F:
	m.StepsLeft = c - 1
	bl = Fn5919(m, H, K, J)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		r = G
		s = H
		t = I
		u = J
		v = e
		w = K
		x = 4
		goto a
	}
	at = bl
	goto G
H:
	if uint32(e) < 128 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	au = int32(uint32(e) >> 8)
	if uint32(e) < 16384 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(au)
	av = int32(uint32(e) >> 16)
	if uint32(e) < 2097152 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(av)
	aw = int32(uint32(e) >> 24)
	if uint32(e) < 268435456 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aw)
	j = 4
	q = 0
c:
	W = 1
	bo = (q<<(uint(W)%32) | W) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-j+12))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	X = j + W
	Y = bq
	Z = b + (j ^ -1) + 13
	ax = q
	goto I
R:
	j = G
	q = e
	goto c
S:
	j = 1
	q = au
	goto c
T:
	j = 2
	q = av
	goto c
U:
	j = 3
	q = aw
	goto c
J:
	m.StepsLeft = c - 1
	bs = Fn5919(m, Y, Z, X)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = X
		s = Y
		t = Z
		u = ax
		v = e
		w = K
		x = 5
		goto a
	}
	goto K
L:
	m.G0 = b + 16
	m.StepsLeft = c
	return 0
}
func Fn3926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, d, p, ao int32
	var ap, y, z, a7, a8, a9, ba, bb, bc, bd, e, be, bf, aq, bg, A int32
	var c, bh, ar, bi, bj, Y, bk, B, bl, C, D, f, bm, bn, as, bo int32
	var at, bp, bq, br, bs, E, n, s, bt, bu, bv, Z, bw, aa, bx, au int32
	var by, F, bz, bA, bB, av, ab, aw, bC, bD, bE, bF, G, o, t, bG int32
	var bH, bI, ac, bJ, ad, bK, ax, bL, H, bM, bN, bO, ay, ae, az, bP int32
	var aA, aB, bQ, aC, bR, aD, w, I, J, x, bS, K, bT, bU, bV, aE int32
	var bW, bX, bY, aF, L, af, bZ, N, b0, b1, b2, aG, b3, aH, q, ag int32
	var ah, ai, b4, b5, b6, b7, b8, aI, aJ, b9, O, P, Q, ca, R, cb int32
	var cc, cd, ce, cf, S, cg, ch, ci, cj, aj, aK, aL, aM, ck, cl, cm int32
	var cn, co, cp, cq, ak, cr, cs, al, ct, T, U, am, V, cu, aN, cv int32
	var cw, W, cx, cy, aO, aP, cz, cA, aQ, cB, aR, aS, cC, aT, aU, cD int32
	var cE, cF, cG, cH, cI, X, cJ, cK, cL, aV, cM, an, cN, cO, cP, cQ int32
	var g, h, i, j, k, l, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	v = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	d = l0
	p = l1
	ao = v
	ap = v
	y = v
	z = v
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	e = v
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	A = ao
	c = ap
k:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(e == ar) != 0 {
		goto l
	}
	Y = A
m:
	bk = m.G1
	if bk != 0 {
		goto n
	}
	B = base.B2i32(Y == 0)
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	C = B
	D = y
	f = z
q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	at = p
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	E = at
	n = C
	s = D
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	Z = E
w:
	bw = m.G1
	if bw != 0 {
		goto x
	}
	aa = base.B2i32(Z == 0)
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	F = aa
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	av = n
C:
	ab = F
	aw = av
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	G = ab
	o = aw
	t = s
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ac = G
H:
	bJ = m.G1
	if bJ != 0 {
		goto I
	}
	ad = base.B2i32(ac == 0)
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
	H = ad
L:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	ay = o
N:
	ae = H
	az = ay
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	w = d
	I = ae
	J = az
	x = t
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	K = J
S:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	aE = w
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	aF = aE
W:
	L = aF
	af = K
X:
	bZ = m.G1
	if bZ != 0 {
		goto Y
	}
	N = c + 24
Z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	aG = L
ab:
	b3 = m.G1
	if b3 == 0 {
		goto ac
	}
	aH = aG
	q = N
	ag = af
	ah = x
	ai = f
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	P = aH
	Q = q
af:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	an = Q
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
aj:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
	m.StepsLeft = b
	return
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = a1
	p = a6
	ao = a2
	ap = a3
	y = a4
	z = a5
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = l
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e = bd
	goto i
j:
	bf = m.G0
	aq = bf - 48
	m.G0 = aq
	bg = *(*int32)(unsafe.Add(a, _consts[51]))
	A = bg
	c = aq
	goto k
l:
	m.StepsLeft = b - 1
	bi = Fn4428(m, p, A)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = d
		h = p
		i = A
		j = y
		k = z
		l = 0
		goto a
	}
	Y = bi
	goto m
n:
	B = Y
	goto o
p:
	if B != 0 {
		aH = d
		q = p
		ag = B
		ah = y
		ai = z
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 12884901888
	C = c + 20
	D = c + 16
	f = c + 40
	goto q
r:
	m.StepsLeft = b - 1
	bn = Fn5171(m, p, C, D, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bo = m.G1
	if bo == as {
		g = d
		h = p
		i = C
		j = D
		k = f
		l = as
		goto a
	}
	at = bn
	goto s
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = c + 44
	n = br
	s = bs
	goto u
v:
	m.StepsLeft = b - 1
	bu = Fn5818(m, n, s, E)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = d
		h = E
		i = n
		j = s
		k = f
		l = 2
		goto a
	}
	Z = bu
	goto w
x:
	aa = Z
	goto y
z:
	if aa == 0 {
		goto an
	}
ao:
	by = *(*int32)(unsafe.Add(a, uint32(n+12)))
	F = by
	goto A
an:
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= au {
		ab = au
		aw = n
		goto D
	}
	goto ao
B:
	m.StepsLeft = b - 1
	bA = Fn5821(m, n, s, F)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = d
		h = F
		i = n
		j = s
		k = f
		l = 3
		goto a
	}
	av = bA
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	bD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 44
	o = bE
	t = bF
	goto F
G:
	m.StepsLeft = b - 1
	bH = Fn5818(m, o, t, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = d
		h = G
		i = o
		j = t
		k = f
		l = 4
		goto a
	}
	ac = bH
	goto H
I:
	ad = ac
	goto J
K:
	if ad == 0 {
		goto ap
	}
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	H = bL
	goto L
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= ax {
		ae = ax
		az = o
		goto O
	}
	goto aq
M:
	m.StepsLeft = b - 1
	bN = Fn5821(m, o, t, H)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = d
		h = H
		i = o
		j = t
		k = f
		l = 5
		goto a
	}
	ay = bN
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	aA = 12
	aB = d + aA
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aC+aA)))
	aD = bR & 3
	w = aC
	I = aB
	J = aD
	x = base.B2i32(aD == 0)
	goto Q
R:
	if x != 0 {
		L = w
		af = J
		goto X
	}
	K = 4 - J
	goto S
T:
	m.StepsLeft = b - 1
	bU = Fn5919(m, w, 17892983, K)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = w
		h = I
		i = K
		j = x
		k = f
		l = 6
		goto a
	}
	aE = bU
	goto U
V:
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aF = bY
	goto W
Y:
	N = I
	goto Z
aa:
	m.StepsLeft = b - 1
	b1 = Fn5919(m, L, N, 20)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = L
		h = N
		i = af
		j = x
		k = f
		l = 7
		goto a
	}
	aG = b1
	goto ab
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ae:
	b5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if q == 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	O = b6
b:
	P = b5
	Q = O
	goto af
c:
	switch q {
	case 0:
		aJ = 18652948
		goto ar
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if q&1 != 0 {
		goto au
	}
	aI = 18654428
av:
	aJ = aI
ar:
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = b9
	goto b
at:
	b8 = *(*int32)(unsafe.Add(a, _consts[53]))
	O = b8
	goto b
as:
	b7 = *(*int32)(unsafe.Add(a, _consts[54]))
	O = b7
	goto b
au:
	aI = 18652876
	goto av
ag:
	R = 0
	cb = m.G1
	if cb == 2 {
		goto aw
	}
	aj = Q
	aK = R
	aL = R
	aM = R
ax:
	ck = m.G1
	if ck == 2 {
		goto ay
	}
	ak = R
az:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
	T = aj
	U = aK
	am = aL
	V = aM
aB:
	cu = m.G1
	aN = 0
	if base.B2i32(cu == aN)|base.B2i32(ak == aN) != 0 {
		goto aC
	}
	W = T
aD:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto aE
	}
	aO = base.B2i32(W == 2)
aF:
	if aO != 0 {
		goto aG
	}
	aP = 1
aH:
	if aP != 0 {
		goto aI
	}
	aS = U
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cM = m.G1
	if cM == 1 {
		g = P
		h = Q
		i = ag
		j = ah
		k = ai
		l = 8
		goto a
	}
	an = aV
	goto ah
aw:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aj = cg
	aK = cj
	aL = ch
	aM = ci
	goto ax
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aU
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aV = 0
	goto d
ay:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ak = cq
	goto az
aA:
	cs = m.G0
	al = cs - 16
	m.G0 = al
	m.StepsLeft = b - 1
	ct = Fn4409(m, aj)
	a = m.M
	b = m.StepsLeft
	T = ct
	U = 2
	am = al
	V = al + 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cv = Fn6783(m, T, V, 3956)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aT = T
		aU = 0
		goto e
	}
	W = cv
	goto aD
aE:
	aO = V
	goto aF
aG:
	aP = cx
	goto aH
aI:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ak == 1) != 0 {
		goto aL
	}
	aR = U
aM:
	aS = aR
	goto aJ
aL:
	m.StepsLeft = b - 1
	cA = Fn5914(m, W)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cB = m.G1
	if cB == aQ {
		aT = W
		aU = aQ
		goto e
	}
	aR = cA
	goto aM
aK:
	m.G0 = am + 16
	aV = aS
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16958271, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = P
		h = an
		i = ag
		j = ah
		k = ai
		l = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, g int32
	var c, y, T, aE, aF, aG, aH, bE, bF, bG, bH, bI, bJ, bK, i, bL int32
	var bM, U, z, bN, V, aI, bO, j, aJ, d, A, W, e, aK, bP, X int32
	var Y, bQ, aL, Z, s, aa, aM, aN, aO, aP, aQ, ab, ac, ad, bR, aR int32
	var B, bS, aS, C, ae, D, E, bT, F, af, aT, bU, aU, t, aV, G int32
	var aW, aX, ag, ah, aY, aZ, bV, bW, H, ai, aj, I, u, ak, bX, a0 int32
	var bY, bZ, v, b0, J, b1, b2, a1, al, a2, b3, l, b4, b5, b6, b7 int32
	var b8, b9, a3, ca, cb, K, am, cc, cd, ce, cf, cg, ch, ci, cj, a4 int32
	var ck, cl, a5, cm, cn, co, cp, cq, cr, cs, a6, ct, cu, cv, a7, a8 int32
	var cw, w, cx, an, cy, cz, cA, cB, cC, ao, cD, cE, cF, k, a9, ba int32
	var cG, cH, cI, cJ, cK, cL, cM, ap, cN, cO, bb, aq, L, cP, cQ, N int32
	var cR, bc, cS, cT, ar, cU, cV, O, cW, bd, cX, cY, as, cZ, be, bf int32
	var bg, bh, c0, c1, c2, c3, c4, c5, at, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, P, dh, di, dj, dk, au, av, aw, ax, dl, dm, dn int32
	var do, dp, dq, dr, ay, ds, dt, az, du, dv, Q, aA, dw, bi, bj, dx int32
	var dy, aB, dz, bk, dA, dB, bl, bm, dC, dD, dE, dF, dG, dH, R, dI int32
	var dJ, dK, dL, dM, aC, x, dN, dO, dP, aD, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, S, dY, dZ, d0, d1, d2, d3, d4, d5, bn, d6, d7, d8, d9 int32
	var ea, eb, ec, bo, ed, ee, ef, eg, eh, bp, ei, bq, ej, n, o, p int32
	var q, ek, el, em, en, eo, ep, h, eq, er, es int32
	_ = bT
	r = 0
	br = m.G1
	if br == 2 {
		goto j
	}
	g = l0
	c = l1
	y = l2
	T = l3
	aE = r
	aF = r
	aG = r
	aH = r
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	i = r
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	H = c
	ai = y
	aj = aE
	I = aF
	u = aG
	ak = aH
o:
	bX = m.G1
	a0 = 0
	if base.B2i32(bX == a0)|base.B2i32(i == a0) != 0 {
		goto p
	}
	v = aj
q:
	b0 = m.G1
	if b0 != 0 {
		goto r
	}
	J = base.B2i32(v != 2)
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	l = J
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	w = v
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	da = m.G1
	if da == 0 {
		goto z
	}
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	aC = l
	x = w
E:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
	aD = g
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 5) != 0 {
		goto H
	}
	bq = x
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bw
	c = bD
	y = bx
	T = by
	aE = bz
	aF = bA
	aG = bB
	aH = bC
	goto k
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ak
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 32
	m.StepsLeft = b
	return 0
l:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	i = bK
	goto m
n:
	bM = m.G0
	U = 16
	z = bM - U
	m.G0 = z
	bN = m.G0
	V = bN - U
	m.G0 = V
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aI
	bO = *(*int32)(unsafe.Add(a, uint32(aI+76)))
	m.G0 = V + U
	j = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	aJ = 8
	d = *(*int32)(unsafe.Add(a, uint32(y+aJ)))
	A = *(*int32)(unsafe.Add(a, uint32(c+60)))
	W = *(*int32)(unsafe.Add(a, uint32(A+aJ)))
	e = *(*int32)(unsafe.Add(a, uint32(c+112)))
	aK = W + e<<2
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(bP) <= uint32(d) {
		goto K
	}
	aP = e - 8
	if uint32(e) < uint32(aP) {
		goto L
	}
	aQ = aP
M:
	ab = e
	ac = aK - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(aQ) {
		goto c
	}
	ad = ab - 1
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(d) < uint32(bR) {
		ab = ad
		ac = ac - 4
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ad
	t = ad + j
b:
	aV = 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y+aV))))
	aW = int32(uint32(G) >> (uint(aV) % 32))
	aX = aW & 32
	if G&64 != 0 {
		goto O
	}
	ag = aX
P:
	if G&256 != 0 {
		goto Q
	}
	ah = ag
R:
	if G&512 != 0 {
		goto S
	}
	aY = ah
T:
	aZ = aW & 7
	bV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+356)))
	H = bW
	ai = aY | aZ
	aj = aZ
	I = t
	u = z
	ak = bO
	goto o
c:
	aR = 8
	B = z + aR
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = *(*int32)(unsafe.Add(a, uint32(A+aR)))
	C = 0
	ae = bS - 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(uint32(ae-C)>>1) + C
	E = *(*int32)(unsafe.Add(a, uint32(aS+D<<2)))
	if d == E {
		goto V
	}
	bT = base.B2i32(uint32(E) < uint32(d))
	if uint32(E) < uint32(d) {
		goto W
	}
	F = C
X:
	if uint32(E) < uint32(d) {
		goto Y
	}
	af = D - 1
Z:
	if uint32(F) <= uint32(af) {
		C = F
		ae = af
		goto U
	}
	aT = F - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + j
	bU = *(*int32)(unsafe.Add(a, uint32(aS+aT<<2)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d - bU
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aU - j
	t = aU
	goto b
K:
	X = e + 1
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(X) < uint32(Y) {
		goto ab
	}
ac:
	t = e + j
	goto b
ad:
	aL = e + 9
	if uint32(aL) < uint32(Y) {
		goto ae
	}
	Z = Y
af:
	if uint32(Z) <= uint32(X) {
		goto c
	}
	s = e
	aa = W + e<<2 + 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(d) < uint32(aM) {
		goto ah
	}
	if d == aM {
		goto ai
	}
	aO = s + 1
	if Z-1 != aO {
		s = aO
		aa = aa + 4
		goto ag
	}
	goto c
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(X<<2+W)))
	if uint32(bQ) <= uint32(d) {
		goto ad
	}
	goto ac
ae:
	Z = aL
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = s
	t = s + j
	goto b
ai:
	aN = s + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aN
	t = aN + j
	goto b
L:
	aQ = 0
	goto M
V:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = j + D
	goto aa
W:
	F = D + 1
	goto X
Y:
	af = ae
	goto Z
O:
	ag = aX | 528
	goto P
Q:
	ah = ag | 784
	goto R
S:
	aY = ah | 1040
	goto T
p:
	m.StepsLeft = b - 1
	bY = Fn5328(m, T, ai, H, I)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		n = g
		o = H
		p = aj
		q = 0
		goto a
	}
	v = bY
	goto q
r:
	J = H
	goto s
t:
	if J != 0 {
		aC = J
		x = v
		goto E
	}
	b2 = m.G0
	a1 = 16
	al = b2 - a1
	m.G0 = al
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a2
	b3 = *(*int32)(unsafe.Add(a, uint32(a2+76)))
	m.G0 = al + a1
	l = b3
	goto u
v:
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	K = l
	am = 3601
ak:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto al
	}
	a4 = 0
am:
	if base.B2i32(cc == 0)|base.B2i32(a4 == 0) != 0 {
		goto an
	}
	a5 = K
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = 1
	cw = m.G1
	if cw == a8 {
		n = g
		o = l
		p = v
		q = a8
		goto a
	}
	w = a7
	goto w
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(a3)))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	K = ca
	am = cb
	goto ak
aq:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = K
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = am
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	a7 = 0
	goto d
al:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	a4 = cj
	goto am
an:
	m.StepsLeft = b - 1
	ck = Fn6838(m, K, am, 2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aq
	}
	a5 = ck
	goto ao
ap:
	a7 = a5
	goto d
x:
	an = 0
	cy = m.G1
	if cy == 2 {
		goto ar
	}
	k = ak
	a9 = an
	ba = an
as:
	cG = m.G1
	if cG == 2 {
		goto at
	}
	ap = an
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	aq = a9
	L = ba
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	N = aq
ay:
	cR = m.G1
	bc = 0
	if base.B2i32(cR == bc)|base.B2i32(ap == bc) != 0 {
		goto az
	}
	ar = N
aA:
	cU = m.G1
	if cU == 0 {
		goto aB
	}
	O = k
aC:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ap == 1) != 0 {
		goto aD
	}
aE:
	cY = m.G1
	if cY == 0 {
		goto aF
	}
	as = O
e:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
f:
	c9 = m.G1
	if c9 == 1 {
		n = g
		o = l
		p = w
		q = 2
		goto a
	}
	goto y
ar:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = cD
	a9 = cF
	ba = cE
	goto as
g:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bh
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bf
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = L
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	goto f
at:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ap = cM
	goto au
av:
	cO = m.G0
	bb = cO - 16
	m.G0 = bb
	aq = base.B2i32(k == 2)
	L = bb
	goto aw
ax:
	if aq != 0 {
		as = k
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[55]))
	N = cQ
	goto ay
az:
	m.StepsLeft = b - 1
	cS = Fn4428(m, k, N)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		bf = k
		bg = N
		bh = 0
		goto g
	}
	ar = cS
	goto aA
aB:
	if ar != 0 {
		as = k
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	O = cV
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cX = m.G1
	if cX == bd {
		bf = O
		bg = ar
		bh = bd
		goto g
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(be+76))) = as
	m.G0 = L + 16
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto A
B:
	dc = m.G1
	if dc == 2 {
		goto aH
	}
	au = g
	av = I
	aw = 16960550
	ax = u
aI:
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	ay = 0
aK:
	ds = m.G1
	if ds == 0 {
		goto aL
	}
	Q = au
	aA = ax
aM:
	dw = m.G1
	bi = 0
	if base.B2i32(dw == bi)|base.B2i32(ay == bi) != 0 {
		goto aN
	}
	aB = Q
aO:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ay == 1) != 0 {
		goto aP
	}
aQ:
	dB = m.G1
	if dB == 0 {
		goto aR
	}
aS:
	dL = m.G1
	if dL == 1 {
		n = g
		o = l
		p = w
		q = 3
		goto a
	}
	goto C
aH:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	di = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+12))
	au = dh
	av = di
	aw = dj
	ax = dk
	goto aI
h:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bm
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aA
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	goto aS
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ay = dr
	goto aK
aL:
	dt = m.G0
	az = dt - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	m.StepsLeft = b - 1
	du = Fn4020(m, au)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = du
	aA = dv
	goto aM
aN:
	bj = 0
	m.StepsLeft = b - 1
	dx = Fn2344(m, 2, Q, av, -1, bj, aw, aA)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bl = Q
		bm = bj
		goto h
	}
	aB = dx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2474(m, aB)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dA = m.G1
	if dA == bk {
		bl = aB
		bm = bk
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	dO = Fn4430(m, x)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		n = g
		o = aC
		p = x
		q = 4
		goto a
	}
	aD = dO
	goto G
H:
	dR = m.G1
	if dR == 2 {
		goto aT
	}
	S = aD
aU:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aV
	}
	bn = 0
aW:
	if base.B2i32(dY == 0)|base.B2i32(bn == 0) != 0 {
		goto aX
	}
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ei = m.G1
	if ei == 1 {
		n = aD
		o = aC
		p = x
		q = 5
		goto a
	}
	bq = bp
	goto I
aT:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	S = dX
	goto aU
a0:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bo
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = S
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bo
	bp = 0
	goto i
aV:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bn = d5
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4984(m, S)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a0
	}
	goto aY
aZ:
	bp = S
	goto i
J:
	m.G0 = u + 16
	m.StepsLeft = b
	return bq
}
func Fn4078(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cE, cF, cG, cH, cI, l, cJ, cK, cL, cM, cN, cO, j, bb, bc int32
	var bd, ao, ap, cP, cQ, cR, cS, cT, cU, cV, A, cW, be, bf, aq, c int32
	var B, cX, bg, ar, cY, cZ, c0, c1, c2, bh, c3, c4, bi, bj, c5, c6 int32
	var c7, c8, c9, da, db, bk, dc, dd, bl, de, C, D, df, dg, bm, E int32
	var dh, bn, di, dj, bo, as, dk, dl, dm, dn, do, dp, dq, bp, dr, ds int32
	var dt, bq, du, f, dv, dw, at, dx, dy, br, dz, dA, e, r, bs, dB int32
	var F, dC, G, dD, bt, H, dE, au, n, bu, bv, bw, bx, av, by, bz int32
	var bA, aw, bB, bC, dF, s, bD, dG, dH, dI, bE, dJ, g, dK, bF, bG int32
	var dL, t, ax, I, ay, az, aA, J, bH, K, L, aB, N, aC, aD, aE int32
	var O, bI, P, Q, R, dM, dN, dO, u, v, dP, d, S, aF, h, dQ int32
	var T, dR, w, dS, dT, dU, dV, dW, U, dX, dY, dZ, d0, V, bJ, bK int32
	var bL, d1, d2, d3, d4, d5, d6, d7, bM, d8, d9, aG, bN, bO, bP, bQ int32
	var bR, ea, W, eb, bS, X, bT, Y, ec, bU, ed, bV, bW, bX, bY, bZ int32
	var ee, aH, aI, ef, b0, eg, eh, ei, ej, ek, el, em, en, Z, eo, ep int32
	var eq, b1, er, b2, es, et, aJ, aK, eu, aa, aL, ev, ew, b3, ex, ey int32
	var b4, ez, eA, b5, b6, aM, aN, eB, eC, b7, eD, eE, b8, eF, eG, b9 int32
	var eH, eI, aO, aP, ab, aQ, aR, aS, ac, ca, ad, ae, aT, aU, eJ, cb int32
	var eK, eL, af, eM, ag, eN, cc, ah, eO, aV, o, cd, ce, cf, cg, aW int32
	var ch, ci, cj, aX, ck, cl, eP, x, aY, eQ, ai, eR, aj, eS, cm, ak int32
	var eT, aZ, p, cn, co, cp, cq, a0, cr, cs, ct, a1, cu, cv, eU, y int32
	var cw, a2, a3, cx, cy, cz, al, am, cA, eV, eW, eX, cB, eY, cC, z int32
	var eZ, e0, an, e1, e2, a4, e3, cD, e4, i, e5, a5, a6, a7, a8, a9 int32
	var ba, e6, e7, e8, e9, fa, fb, q, fc, fd, fe int32
	k = 0
	cE = m.G1
	if cE == 2 {
		goto x
	}
	j = l0
	bb = k
	bc = k
	bd = k
	ao = k
	ap = k
y:
	cP = m.G1
	if cP == 2 {
		goto z
	}
	A = k
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	aq = bb
	c = bc
	B = bd
C:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(A == bg) != 0 {
		goto D
	}
	f = ap
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	at = aq
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	d = j
	S = at
	aF = B
	h = ao
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	T = S
K:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(A == 1) != 0 {
		goto L
	}
M:
	b2 = T
N:
	es = m.G1
	if es == 0 {
		goto O
	}
	aJ = b2
	aK = aF
P:
	eu = m.G1
	if eu == 0 {
		goto Q
	}
	al = aJ
	am = aK
	cA = h
R:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(A == 2) != 0 {
		goto S
	}
	cB = al
T:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	cC = am
V:
	z = cC
b:
	eZ = m.G1
	if eZ == 0 {
		goto W
	}
X:
	i = z
a:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 24
	cI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = cJ
	bb = cO
	bc = cK
	bd = cL
	ao = cM
	ap = cN
	goto y
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ba
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = a9
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 24
	m.StepsLeft = b
	return 0
z:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	A = cV
	goto A
B:
	be = m.G0
	bf = be + -64
	m.G0 = bf
	aq = be
	c = bf
	B = 0
	goto C
D:
	ar = 0
	cY = m.G1
	if cY == 2 {
		goto Z
	}
	bi = ar
	bj = ar
aa:
	c5 = m.G1
	if c5 == 2 {
		goto ab
	}
	bk = ar
ac:
	dc = m.G1
	if dc == 0 {
		goto ad
	}
	C = bi
	D = bj
ae:
	df = m.G1
	if df == 0 {
		goto af
	}
	E = C
ag:
	dh = m.G1
	bn = 0
	if base.B2i32(dh == bn)|base.B2i32(bk == bn) != 0 {
		goto ah
	}
	bo = E
ai:
	as = bo
p:
	dk = m.G1
	if dk == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	du = m.G1
	if du == 1 {
		a5 = j
		a6 = aq
		a7 = B
		a8 = ao
		a9 = ap
		ba = 0
		goto j
	}
	f = bq
	goto E
Z:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = c3
	bj = c4
	goto aa
ak:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = E
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = D
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bq = 0
	goto q
ab:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bk = db
	goto ac
ad:
	dd = m.G0
	bl = dd - 16
	m.G0 = bl
	de = *(*int32)(unsafe.Add(a, _consts[16]))
	C = de
	D = bl
	goto ae
af:
	if C == 0 {
		goto al
	}
	dg = *(*int32)(unsafe.Add(a, _consts[17]))
	if dg == 0 {
		as = C
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bm
	E = bm
	goto ag
al:
	as = 18637072
	goto p
ah:
	m.StepsLeft = b - 1
	di = Fn7216(m, E)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto ak
	}
	bo = di
	goto ai
aj:
	m.G0 = D + 16
	bq = as
	goto q
F:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	at = base.B2i32(dw != 1)
	goto G
H:
	if at == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	br = j + 16
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dz&32 != 0 {
		goto ao
	}
	e = br
ap:
	r = 0
	bs = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bs == r {
		i = r
		goto a
	}
	if e&3 == 0 {
		n = e
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dB == 0 {
		goto aq
	}
	F = e + 1
	if F&3 == 0 {
		n = F
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dC == 0 {
		s = F
		goto d
	}
	G = e + 2
	if G&3 == 0 {
		n = G
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dD == 0 {
		s = G
		goto d
	}
	bt = 3
	H = e + bt
	if H&bt == 0 {
		n = H
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dE == 0 {
		s = H
		goto d
	}
	au = e + 4
	if au&3 != 0 {
		s = au
		goto d
	}
	n = au
c:
	bu = n - 5
	bv = n - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 4
	bx = bu + bw
	av = bv + bw
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	bz = -2139062144
	if (16843008-by|by)&bz == bz {
		bu = bx
		bv = av
		goto ar
	}
	bA = bx
	aw = av
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	bC = bA + bB
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dF != 0 {
		bA = bC
		aw = aw + bB
		goto as
	}
	s = bC
d:
	bD = s - e
at:
	if bD != bs {
		i = r
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dG != 46 {
		goto r
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch dH - 46 {
	case 0:
		goto au
	case 1:
		i = r
		goto a
	default:
	}
r:
	bE = 0
	m.StepsLeft = b - 1
	dJ = Fn8202(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn8193(m, e, 46, dJ+1)
	a = m.M
	b = m.StepsLeft
	dK = base.B2i32(g == 0)
	if g == 0 {
		u = bE
		v = dK
		goto e
	}
	bF = 47
	m.StepsLeft = b - 1
	bG = Fn8196(m, g, bF)
	a = m.M
	b = m.StepsLeft
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dL == bF {
		goto av
	}
	t = 0
aw:
	if t != 0 {
		u = bE
		v = t
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I == 0 {
		K = ax
		L = I
		goto k
	}
	if ax != I {
		K = ax
		L = I
		goto k
	}
	ay = g + 1
	az = 16887276
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if J == 0 {
		K = aA
		L = J
		goto k
	}
	bH = 1
	if aA == J {
		ay = ay + bH
		az = az + bH
		goto ax
	}
	K = aA
	L = J
k:
	if L-K == 0 {
		goto ay
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N == 0 {
		P = aB
		Q = N
		goto l
	}
	if aB != N {
		P = aB
		Q = N
		goto l
	}
	aC = g + 1
	aD = 16825109
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if O == 0 {
		P = aE
		Q = O
		goto l
	}
	bI = 1
	if aE == O {
		aC = aC + bI
		aD = aD + bI
		goto az
	}
	P = aE
	Q = O
l:
	if Q-P == 0 {
		goto aA
	}
	R = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dM != 46 {
		i = R
		goto a
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dN != 111 {
		i = R
		goto a
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if dO != 0 {
		i = R
		goto a
	}
	u = g
	v = R
e:
	dP = *(*int32)(unsafe.Add(a, _consts[21]))
	d = u
	S = dP
	aF = v
	h = e
	goto I
am:
	dy = *(*int32)(unsafe.Add(a, _consts[17]))
	if f != dy {
		i = B
		goto a
	}
	goto an
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(br)))
	e = dA
	goto ap
aq:
	bD = 0
	goto at
au:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if dI == 47 {
		i = r
		goto a
	}
	goto r
av:
	t = bG
	goto aw
ay:
	u = g
	v = t
	goto e
aA:
	u = g
	v = t
	goto e
J:
	if S != 0 {
		b2 = S
		goto N
	}
	T = c + 12
	goto K
L:
	w = 0
	dS = m.G1
	if dS == 2 {
		goto aB
	}
	V = T
	bJ = w
	bK = w
	bL = w
aC:
	d1 = m.G1
	if d1 == 2 {
		goto aD
	}
	bM = w
aE:
	d8 = m.G1
	if d8 == 0 {
		goto aF
	}
	bS = w
	X = bJ
	bT = bK
	Y = bL
aG:
	ec = m.G1
	if ec == 0 {
		goto aH
	}
	aI = bT
aI:
	ef = m.G1
	b0 = 0
	if base.B2i32(ef == b0)|base.B2i32(bM == b0) != 0 {
		goto aJ
	}
s:
	eh = m.G1
	if eh == 0 {
		goto aK
	}
t:
	b1 = 1
	er = m.G1
	if er == b1 {
		a5 = d
		a6 = T
		a7 = aF
		a8 = h
		a9 = f
		ba = b1
		goto j
	}
	goto M
aB:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(U)))
	dY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dX
	bJ = d0
	bK = dY
	bL = dZ
	goto aC
aL:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	goto t
aD:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bM = d7
	goto aE
aF:
	d9 = m.G0
	aG = d9 - 16
	m.G0 = aG
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	bO = *(*int32)(unsafe.Add(a, _consts[21]))
	if bO != 0 {
		W = bO
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bP
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if bR == bQ {
		W = bQ
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	W = ea
u:
	eb = *(*int32)(unsafe.Add(a, uint32(bN+44)))
	bS = base.B2i32(W != eb)
	X = aG
	bT = W
	Y = bN
	goto aG
aH:
	if bS == 0 {
		goto aM
	}
	bW = *(*int32)(unsafe.Add(a, _consts[21]))
	if bW != 0 {
		aH = bW
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bX
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	if bZ == bY {
		aH = bY
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	aH = ee
v:
	aI = aH
	goto aI
aM:
	bU = Y + 48
	ed = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = ed + 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	goto s
aJ:
	m.StepsLeft = b - 1
	Fn7437(m, aI, Y, V)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aL
	}
	goto s
aK:
	m.G0 = X + 16
	goto t
O:
	et = *(*int32)(unsafe.Add(a, uint32(f+56)))
	aJ = et
	aK = 0
	goto P
Q:
	if aJ != 0 {
		z = aK
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+36)))
	aL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ev&12288 != 4096 {
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ew&12288 != 4096 {
		goto m
	}
	b3 = 16
	ex = *(*int32)(unsafe.Add(a, uint32(aa+b3)))
	ey = *(*int32)(unsafe.Add(a, uint32(aL+b3)))
	if ex != ey {
		goto m
	}
	b4 = 12
	ez = *(*int32)(unsafe.Add(a, uint32(aa+b4)))
	eA = *(*int32)(unsafe.Add(a, uint32(aL+b4)))
	if ez == eA {
		b5 = 6
		goto aN
	}
m:
	b5 = 0
aN:
	if b5&-3 == 0 {
		z = 0
		goto b
	}
	b6 = 0
	aM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if eB&12288 != 4096 {
		goto n
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eC&12288 != 4096 {
		goto n
	}
	b7 = 16
	eD = *(*int32)(unsafe.Add(a, uint32(aM+b7)))
	eE = *(*int32)(unsafe.Add(a, uint32(aN+b7)))
	if eD != eE {
		goto n
	}
	b8 = 12
	eF = *(*int32)(unsafe.Add(a, uint32(aM+b8)))
	eG = *(*int32)(unsafe.Add(a, uint32(aN+b8)))
	if eF == eG {
		b9 = 6
		goto aO
	}
n:
	b9 = 0
aO:
	if b9&-3 == 0 {
		aO = b6
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if eH != 0 {
		aO = b6
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aO = eI
w:
	if d != 0 {
		goto aP
	}
	aT = 0
aQ:
	aU = 0
	eJ = base.B2i32(aT == aU)
	cb = c + 61
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	eK = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eK
	if h&3 == aU {
		o = h
		goto f
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if eL == 0 {
		goto aR
	}
	af = h + 1
	if af&3 == 0 {
		o = af
		goto f
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eM == 0 {
		x = af
		goto g
	}
	ag = h + 2
	if ag&3 == 0 {
		o = ag
		goto f
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eN == 0 {
		x = ag
		goto g
	}
	cc = 3
	ah = h + cc
	if ah&cc == 0 {
		o = ah
		goto f
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eO == 0 {
		x = ah
		goto g
	}
	aV = h + 4
	if aV&3 != 0 {
		x = aV
		goto g
	}
	o = aV
f:
	cd = o - 5
	ce = o - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 4
	cg = cd + cf
	aW = ce + cf
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	ci = -2139062144
	if (16843008-ch|ch)&ci == ci {
		cd = cg
		ce = aW
		goto aS
	}
	cj = cg
	aX = aW
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = 1
	cl = cj + ck
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if eP != 0 {
		cj = cl
		aX = aX + ck
		goto aT
	}
	x = cl
g:
	aY = x - h
aU:
	if d != 0 {
		goto aV
	}
	a2 = aY
aW:
	a3 = 0
	*(*uint16)(unsafe.Add(a, uint32(cb))) = uint16(a3)
	*(*uint8)(unsafe.Add(a, uint32(cb)+2)) = uint8(a3)
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eJ
	if aT == aU {
		goto aX
	}
	cy = 115
aY:
	if d != 0 {
		goto aZ
	}
	cz = 0
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cz
	al = c + 20
	am = cx
	cA = a2
	goto R
aP:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ab == 0 {
		ad = aP
		ae = ab
		goto o
	}
	if aP != ab {
		ad = aP
		ae = ab
		goto o
	}
	aQ = d + 1
	aR = 16887276
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ac == 0 {
		ad = aS
		ae = ac
		goto o
	}
	ca = 1
	if aS == ac {
		aQ = aQ + ca
		aR = aR + ca
		goto a1
	}
	ad = aS
	ae = ac
o:
	aT = ae - ad
	goto aQ
aR:
	aY = 0
	goto aU
aV:
	if d&3 == 0 {
		p = d
		goto h
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eQ == 0 {
		goto a2
	}
	ai = d + 1
	if ai&3 == 0 {
		p = ai
		goto h
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if eR == 0 {
		y = ai
		goto i
	}
	aj = d + 2
	if aj&3 == 0 {
		p = aj
		goto h
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eS == 0 {
		y = aj
		goto i
	}
	cm = 3
	ak = d + cm
	if ak&cm == 0 {
		p = ak
		goto h
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if eT == 0 {
		y = ak
		goto i
	}
	aZ = d + 4
	if aZ&3 != 0 {
		y = aZ
		goto i
	}
	p = aZ
h:
	cn = p - 5
	co = p - 4
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 4
	cq = cn + cp
	a0 = co + cp
	cr = *(*int32)(unsafe.Add(a, uint32(a0)))
	cs = -2139062144
	if (16843008-cr|cr)&cs == cs {
		cn = cq
		co = a0
		goto a3
	}
	ct = cq
	a1 = a0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 1
	cv = ct + cu
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eU != 0 {
		ct = cv
		a1 = a1 + cu
		goto a4
	}
	y = cv
i:
	cw = y - d
a5:
	a2 = aY - cw
	goto aW
a2:
	cw = 0
	goto a5
aX:
	cy = 114
	goto aY
aZ:
	cz = cy
	goto a0
S:
	m.StepsLeft = b - 1
	eW = Fn4080(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		a5 = d
		a6 = al
		a7 = am
		a8 = cA
		a9 = f
		ba = 2
		goto j
	}
	cB = eW
	goto T
U:
	switch cB - 114 {
	case 0:
		z = am
		goto b
	case 1:
		goto a6
	default:
	}
	cC = 0
	goto V
a6:
	z = base.B2i32(d != 0)
	goto b
W:
	e0 = *(*int32)(unsafe.Add(a, _consts[21]))
	if e0 == 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	goto X
a7:
	an = *(*int32)(unsafe.Add(a, _consts[22]))
	e1 = *(*int32)(unsafe.Add(a, uint32(an+184)))
	e2 = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if e1 == e2 {
	}
	a4 = an + 48
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	cD = e3 - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cD
	*(*int32)(unsafe.Add(a, uint32(c+12))) = cD
	e4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e4 == 0 {
		goto a9
	}
ba:
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(an+44))) = 0
	goto ba
Y:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bi, bj, bk, bl, bm, R, bn, bo, bp, S, T, U, bq, br, bs int32
	var bt, bu, bv, bw, V, bx, by, k, u, bz, av, bA, aw, bB, bC, bD int32
	var bE, bF, W, bG, bH, bI, e, X, ax, bJ, bK, bL, bM, bN, bO, bP int32
	var v, bQ, bR, ay, l, bS, az, w, bT, bU, bV, bW, bX, x, bY, bZ int32
	var b0, b1, c, f, n, aA, b2, b3, b4, b5, b6, b7, b8, Y, b9, g int32
	var ca, cb, aB, aC, aD, y, z, cc, Z, aE, cd, aF, ce, cf, cg, aG int32
	var ch, aH, A, B, ci, cj, aa, ck, aI, cl, cm, aJ, aK, aL, aM, cn int32
	var co, cp, cq, cr, cs, C, ct, cu, cv, aN, cw, o, cx, cy, D, cz int32
	var aO, cA, cB, E, cC, cD, cE, cF, cG, aP, ab, ac, ad, cH, cI, cJ int32
	var cK, cL, cM, ae, cN, cO, cP, aQ, cQ, aR, cR, af, cS, ag, cT, cU int32
	var cV, cW, cX, ah, cY, cZ, c0, h, ai, aS, c1, c2, c3, c4, c5, c6 int32
	var c7, F, c8, c9, aT, p, da, aU, G, db, dc, dd, de, df, H, dg int32
	var dh, di, dj, d, i, q, aV, dk, dl, dm, dn, do, dp, dq, aj, dr int32
	var j, ds, dt, aW, aX, aY, I, J, du, ak, aZ, dv, a0, dw, dx, dy int32
	var a1, dz, a2, K, L, dA, dB, al, dC, a3, dD, dE, a4, a5, a6, a7 int32
	var dF, dG, dH, dI, dJ, dK, N, dL, dM, dN, a8, dO, r, dP, dQ, O int32
	var dR, a9, dS, dT, am, dU, dV, dW, dX, ba, an, ao, ap, dY, dZ, d0 int32
	var d1, d2, d3, aq, d4, d5, d6, bb, bc, d7, bd, d8, d9, P, ea, ar int32
	var eb, be, as, at, bf, ec, s, ed, ee, Q, ef, bg, bh, eg, eh, ei int32
	var ej, ek, el, au, em, en, eo int32
	t = 0
	bi = m.G1
	if bi == 2 {
		goto o
	}
	S = l0
	T = l1
	U = l3
p:
	bq = m.G1
	if bq == 2 {
		goto q
	}
	V = t
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	k = T
	u = U
t:
	bz = m.G1
	if k != 0 {
		goto u
	}
	av = 1
v:
	if av != 0 {
		goto w
	}
	af = k
x:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(V == 1) != 0 {
		goto y
	}
	bd = af
z:
	d8 = m.G1
	if d8 == 0 {
		goto A
	}
g:
	d9 = m.G1
	if d9 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bn
	T = bo
	U = bp
	goto p
h:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bh
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(au))) = S
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = u
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 12
	m.StepsLeft = b
	return 0
q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	V = bw
	goto r
s:
	if U != 0 {
		by = *(*int32)(unsafe.Add(a, uint32(T)))
		k = base.B2i32(l2 == 0)
		u = by
		goto t
	}
	m.StepsLeft = b
	return 1
u:
	av = bz
	goto v
w:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(V == aw) != 0 {
		goto C
	}
	aR = k
D:
	cR = m.G1
	if cR == 0 {
		goto g
	}
	af = aR
	goto x
C:
	bB = m.G1
	if bB == 2 {
		goto E
	}
	e = u
	X = t
	ax = t
F:
	bJ = m.G1
	if bJ == 2 {
		goto G
	}
	v = t
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	l = ax
J:
	bS = m.G1
	az = 0
	if base.B2i32(bS == az)|base.B2i32(v == az) != 0 {
		goto K
	}
	o = X
L:
	cx = m.G1
	if cx == 0 {
		goto M
	}
	D = e
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(v == 1) != 0 {
		goto O
	}
P:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	E = D
R:
	cC = m.G1
	if cC == 0 {
		goto S
	}
T:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(v == 2) != 0 {
		goto U
	}
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cQ = m.G1
	if cQ == 1 {
		bg = k
		bh = 0
		goto h
	}
	aR = aQ
	goto D
E:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	bH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e = bG
	X = bI
	ax = bH
	goto F
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ad
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aQ = 0
	goto i
G:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	v = bP
	goto H
I:
	bR = m.G0
	ay = bR - 16
	m.G0 = ay
	l = ay
	goto J
K:
	w = 0
	bT = m.G1
	if bT == 2 {
		goto X
	}
	c = e
	f = 18008128
	n = w
	aA = w
Y:
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	Y = w
aa:
	b9 = m.G1
	if b9 != 0 {
		goto ab
	}
	g = base.B2i32(c == 0)
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	aD = w
	y = n
	z = g
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
ag:
	cd = m.G1
	aF = 0
	if base.B2i32(cd == aF)|base.B2i32(Y == aF) != 0 {
		goto ah
	}
ai:
	cf = m.G1
	if cf == 0 {
		goto aj
	}
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	A = y
	B = z
c:
	ci = m.G1
	if ci == 0 {
		goto am
	}
	aa = f
an:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(Y == 1) != 0 {
		goto ao
	}
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = m.G1
	if cw == 1 {
		ab = e
		ac = X
		ad = 0
		goto b
	}
	o = aN
	goto L
X:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = bY
	f = bZ
	n = b1
	aA = b0
	goto Y
k:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aM
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aN = 0
	goto j
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	Y = b8
	goto aa
ab:
	g = aA
	goto ac
ad:
	if g != 0 {
		A = n
		B = g
		goto c
	}
	if c&3 != 0 {
		A = n
		B = g
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		A = n
		B = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = aB & -2
	aD = aC
	y = aB
	z = aC
	goto ae
af:
	Z = aD
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == Z {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aE != 0 {
		Z = aE
		goto ar
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2371(m, z, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aJ = f
		aK = y
		aL = z
		aM = 0
		goto k
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aG = c + 20
	if y&1 != 0 {
		goto as
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ch
at:
	aN = aH
	goto j
as:
	aH = aG
	goto at
am:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = cj
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2372(m, c, aa)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cl = m.G1
	if cl == aI {
		aJ = aa
		aK = A
		aL = B
		aM = aI
		goto k
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if o != 0 {
		E = e
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	cy = *(*int32)(unsafe.Add(a, _consts[58]))
	D = cy
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16824163, l)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cA = m.G1
	if cA == aO {
		ab = D
		ac = o
		ad = aO
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(E+20))) = 0
	goto T
U:
	m.StepsLeft = b - 1
	Fn6380(m, o)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ab = E
		ac = o
		ad = 2
		goto b
	}
	goto V
W:
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	m.G0 = l + 16
	if 4096 <= uint32(cG) {
		goto au
	}
	aP = 0
av:
	aQ = aP
	goto i
au:
	aP = 6
	goto av
y:
	ag = 0
	cT = m.G1
	if cT == 2 {
		goto aw
	}
	h = u
	ai = ag
	aS = ag
ax:
	c1 = m.G1
	if c1 == 2 {
		goto ay
	}
	F = ag
az:
	c8 = m.G1
	if c8 == 0 {
		goto aA
	}
	p = aS
aB:
	da = m.G1
	aU = 0
	if base.B2i32(da == aU)|base.B2i32(F == aU) != 0 {
		goto aC
	}
	r = ai
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	O = h
aF:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	am = O
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(F == 2) != 0 {
		goto aK
	}
aL:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = 1
	d7 = m.G1
	if d7 == bc {
		bg = af
		bh = bc
		goto h
	}
	bd = bb
	goto z
aw:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	h = cY
	ai = c0
	aS = cZ
	goto ax
d:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ap
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	bb = 0
	goto l
ay:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	F = c7
	goto az
aA:
	c9 = m.G0
	aT = c9 - 16
	m.G0 = aT
	p = aT
	goto aB
aC:
	G = 0
	db = m.G1
	if db == 2 {
		goto aN
	}
	d = h
	i = 18008128
	q = G
	aV = G
aO:
	dk = m.G1
	if dk == 2 {
		goto aP
	}
	aj = G
aQ:
	dr = m.G1
	if dr != 0 {
		goto aR
	}
	j = base.B2i32(d == 0)
aS:
	ds = m.G1
	if ds == 0 {
		goto aT
	}
	aY = G
	I = q
	J = j
aU:
	du = m.G1
	if du == 0 {
		goto aV
	}
aW:
	dv = m.G1
	a0 = 0
	if base.B2i32(dv == a0)|base.B2i32(aj == a0) != 0 {
		goto aX
	}
aY:
	dx = m.G1
	if dx == 0 {
		goto aZ
	}
a0:
	dy = m.G1
	if dy == 0 {
		goto a1
	}
	K = I
	L = J
e:
	dA = m.G1
	if dA == 0 {
		goto a2
	}
	al = i
a3:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aj == 1) != 0 {
		goto a4
	}
a5:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dO = m.G1
	if dO == 1 {
		an = h
		ao = ai
		ap = 0
		goto d
	}
	r = a8
	goto aD
aN:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	di = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d = dg
	i = dh
	q = dj
	aV = di
	goto aO
n:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = a7
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	a8 = 0
	goto m
aP:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aj = dq
	goto aQ
aR:
	j = aV
	goto aS
aT:
	if j != 0 {
		K = q
		L = j
		goto e
	}
	if d&3 != 0 {
		K = q
		L = j
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if dt&31 != 12 {
		K = q
		L = j
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = aW & -2
	aY = aX
	I = aW
	J = aX
	goto aU
aV:
	ak = aY
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ak {
		goto a0
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aZ != 0 {
		ak = aZ
		goto a7
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2371(m, J, i)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		a4 = i
		a5 = I
		a6 = J
		a7 = 0
		goto n
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	a1 = d + 20
	if I&1 != 0 {
		goto a8
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dz
a9:
	a8 = a2
	goto m
a8:
	a2 = a1
	goto a9
a2:
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	al = dB
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2372(m, d, al)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dD = m.G1
	if dD == a3 {
		a4 = al
		a5 = K
		a6 = L
		a7 = a3
		goto n
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if r != 0 {
		am = h
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	dQ = *(*int32)(unsafe.Add(a, _consts[58]))
	O = dQ
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16824163, p)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dS = m.G1
	if dS == a9 {
		an = O
		ao = r
		ap = a9
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn6380(m, r)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		an = am
		ao = r
		ap = 2
		goto d
	}
	goto aL
aM:
	dX = *(*int32)(unsafe.Add(a, uint32(am)))
	m.G0 = p + 16
	if 4096 <= uint32(dX) {
		goto ba
	}
	ba = 0
bb:
	bb = ba
	goto l
ba:
	ba = 6
	goto bb
A:
	if bd == 0 {
		goto g
	}
	m.StepsLeft = b
	return 0
B:
	P = *(*int32)(unsafe.Add(a, uint32(S)))
	ea = m.G0
	ar = ea - 16
	m.G0 = ar
	if P == 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, _consts[22]))
	if eb != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn8210(m, P)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ar + 16
	m.StepsLeft = b
	return 2
bc:
	be = *(*int32)(unsafe.Add(a, _consts[21]))
	if be == 0 {
		goto bd
	}
	s = be
be:
	if s == 0 {
		Q = s
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[37]))
	if ed != 0 {
		Q = s
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn2890(m, ee, P)
	a = m.M
	b = m.StepsLeft
	goto f
a:
	m.StepsLeft = b - 1
	ef = Fn2800(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, ef, P)
	a = m.M
	b = m.StepsLeft
	goto f
bd:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	at = 0
	if as == at {
		Q = at
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if bf == 0 {
		Q = at
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	s = ec
	goto be
}
func Fn4243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, cB, cC, cD, cE, cF, w, cG, cH, cI, cJ, S, x, a7, a8, cK int32
	var cL, cM, cN, cO, cP, cQ, i, cR, cS, a9, c, T, cT, ba, cU, U int32
	var V, cV, bb, aC, cW, cX, cY, cZ, c0, y, c1, c2, c3, c4, c5, c6 int32
	var aD, W, X, Y, bc, bd, c7, c8, c9, da, db, dc, dd, aE, de, df int32
	var aF, be, dg, dh, di, Z, aa, aG, dj, bf, bg, dk, dl, r, dm, dn int32
	var bh, ab, ac, aH, do, bi, bj, bk, dp, bl, bm, bn, bo, dq, bp, dr int32
	var ds, bq, br, bs, bt, dt, du, dv, dw, dx, dy, z, dz, dA, dB, bu int32
	var dC, e, dD, bv, dE, bw, aI, aJ, dF, bx, dG, dH, u, h, by, dI int32
	var H, dJ, dK, j, dL, bz, aK, dM, dN, dO, dP, dQ, dR, bA, dS, ad int32
	var dT, dU, dV, dW, dX, dY, dZ, aL, d0, bB, d1, d2, d3, bC, bD, d4 int32
	var bE, d5, d6, d7, bF, d8, d9, ea, eb, ec, ed, bG, ee, ef, eg, eh int32
	var ei, bH, ej, ae, af, ek, aM, el, em, en, eo, ep, A, eq, er, es int32
	var et, eu, ev, aN, ag, ah, ai, bI, bJ, ew, ex, ey, ez, eA, eB, eC int32
	var aO, eD, eE, aP, bK, eF, eG, eH, aj, ak, aQ, eI, bL, bM, eJ, eK int32
	var s, eL, eM, bN, al, am, aR, eN, bO, bP, bQ, eO, bR, bS, bT, bU int32
	var eP, bV, eQ, eR, bW, bX, bY, bZ, eS, eT, eU, eV, eW, eX, B, eY int32
	var eZ, e0, b0, e1, f, e2, e3, b1, aS, e4, e5, e6, aT, aU, e7, b2 int32
	var b3, e8, an, ao, e9, aV, fa, fb, fc, fd, fe, C, ff, fg, fh, fi int32
	var fj, fk, aW, ap, aq, ar, b4, b5, fl, fm, fn, fo, fp, fq, fr, aX int32
	var fs, ft, aY, b6, fu, fv, fw, as, at, aZ, fx, b7, b8, fy, fz, t int32
	var fA, fB, b9, au, av, a0, fC, ca, cb, cc, fD, cd, ce, cf, cg, fE int32
	var ch, fF, fG, ci, cj, ck, cl, fH, fI, fJ, fK, fL, fM, D, fN, fO int32
	var fP, cm, fQ, g, fR, fS, cn, a1, fT, fU, fV, I, J, K, fW, aw int32
	var ax, fX, fY, fZ, f0, f1, ay, f2, co, f3, f4, cp, d, f5, k, l int32
	var n, o, f6, f7, f8, f9, ga, gb, E, gc, gd, ge int32
	var cq, gf, gg, a2, az, gh, aA, cr, cs, a3, a4, F, v, gi, L, gj float64
	var a5, gk, G, ct, cu, cv, cw, cx, N, cy, a6, cz, cA, gl, gm, O float64
	var P, Q, R, p, q float64
	aB = 0
	cq = float64(0)
	cB = m.G1
	if cB == 2 {
		goto o
	}
	S = l0
	x = l1
	a7 = aB
	a8 = aB
	a2 = cq
	az = cq
p:
	cK = m.G1
	if cK == 2 {
		goto q
	}
	i = aB
r:
	cR = m.G1
	if cR == 0 {
		goto s
	}
	c = a7
	T = a8
t:
	cT = m.G1
	if cT == 0 {
		goto u
	}
	U = S
	V = T
	aA = a2
v:
	cV = m.G1
	bb = 0
	if base.B2i32(cV == bb)|base.B2i32(i == bb) != 0 {
		goto w
	}
	e = U
x:
	dD = m.G1
	if dD == 0 {
		goto y
	}
	aI = x
	aJ = V
	a3 = aA
	a4 = az
z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dH = m.G1
	if dH == 0 {
		d = e
		goto a
	}
	u = e
	h = aI
	by = aJ
	F = a3
	v = a4
C:
	dI = m.G1
	if dI != 0 {
		goto D
	}
	H = base.B2i32(h == 0)
E:
	dJ = m.G1
	if dJ == 0 {
		goto F
	}
	j = H
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	aK = u
	L = F
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	N = v
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	ae = aK
	af = h
M:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	f = ae
O:
	e2 = m.G1
	if e2 == 0 {
		goto P
	}
	aS = af
	a6 = L
Q:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	e6 = m.G1
	if e6 == 0 {
		d = f
		goto a
	}
	aT = f
	aU = aS
	cz = a6
	cA = N
T:
	e7 = m.G1
	if e7 == 0 {
		goto U
	}
	an = aT
	ao = aU
	O = cz
	P = cA
V:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	g = an
X:
	fR = m.G1
	if fR == 0 {
		goto Y
	}
	a1 = ao
Z:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	fV = m.G1
	if fV == 0 {
		d = g
		goto a
	}
	I = g
	J = a1
	K = j
	Q = O
	R = P
c:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	aw = I
	ax = J
ad:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	fZ = m.G1
	if fZ == 0 {
		goto ag
	}
	ay = aw
ah:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
	cp = ay
aj:
	d = cp
a:
	f5 = m.G1
	if f5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 32
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gf = *(*float64)(unsafe.Add(a, uint32(w)+16))
	gg = *(*float64)(unsafe.Add(a, uint32(w)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = cG
	x = cJ
	a7 = cH
	a8 = cI
	a2 = gf
	az = gg
	goto p
b:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = o
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = q
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 32
	m.StepsLeft = b
	return 0
q:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	i = cQ
	goto r
s:
	cS = m.G0
	a9 = cS - 16
	m.G0 = a9
	c = a9
	T = base.B2i32(x&1 == 0)
	goto t
u:
	if T != 0 {
		u = S
		h = x
		by = T
		F = a2
		v = az
		goto C
	}
	gh = *(*float64)(unsafe.Add(a, uint32(S+12)))
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cU = *(*int32)(unsafe.Add(a, _consts[59]))
	U = ba
	V = cU
	aA = gh
	goto v
w:
	aC = 0
	cW = m.G1
	if cW == 2 {
		goto al
	}
	aD = U
	W = V
	X = 4
	Y = 20
	bc = aC
	bd = aC
am:
	c7 = m.G1
	if c7 == 2 {
		goto an
	}
	aE = aC
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	Z = aD
	aa = bc
	aG = bd
aq:
	dj = m.G1
	bf = 0
	if base.B2i32(dj == bf)|base.B2i32(aE == bf) != 0 {
		goto ar
	}
	r = Z
as:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if r&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab & -131078
	bj = ab
	bk = bh
au:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bl = bj
	bm = bk
	bn = base.B2i32(dp&64 == 0)
av:
	if bn != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dC = m.G1
	if dC == 1 {
		k = U
		l = x
		n = V
		p = aA
		q = az
		o = 0
		goto b
	}
	e = bu
	goto x
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 24
	c0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = c1
	W = c6
	X = c2
	Y = c3
	bc = c4
	bd = c5
	goto am
h:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bt
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aG
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	bu = 0
	goto g
an:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aE = dd
	goto ao
ap:
	df = m.G0
	aF = df - 16
	m.G0 = aF
	be = 12
	dg = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+be)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+328)))
	Z = di
	aa = aF
	aG = aF + be
	goto aq
ar:
	bg = 1
	m.StepsLeft = b - 1
	dk = Fn2812(m, Z, W, X, bg, Y, aG)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bg {
		bq = Z
		br = X
		bs = Y
		bt = 0
		goto h
	}
	r = dk
	goto as
at:
	bl = X
	bm = Y
	bn = W
	goto av
d:
	ac = int32(uint32(bh-12) >> 2)
	aH = 127
	do = base.B2i32(uint32(ac) < uint32(aH))
	if uint32(ac) < uint32(aH) {
		goto aB
	}
	bi = aH
aC:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bi<<19 | 1610612736
	bj = do
	bk = ac
	goto au
aB:
	bi = ac
	goto aC
aw:
	bo = dm
	goto ax
ay:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aE == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn2813(m, r)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dr = m.G1
	if dr == bp {
		bq = r
		br = bl
		bs = bm
		bt = bp
		goto h
	}
	goto aE
aA:
	m.G0 = aa + 16
	bu = r
	goto g
y:
	bv = e + 12
	cr = base.F64_convert_i32_s(x >> 1)
	cs = base.F64_add(aA, cr)
	*(*float64)(unsafe.Add(a, uint32(bv))) = cs
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bw = dE & 8
	if bw != 0 {
		d = e
		goto a
	}
	aI = bw
	aJ = bv
	a3 = cs
	a4 = cr
	goto z
A:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dG = m.G1
	if dG == bx {
		k = e
		l = aI
		n = aJ
		p = a3
		q = a4
		o = bx
		goto b
	}
	goto B
D:
	H = by
	goto E
F:
	if H != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	if h&2 != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	j = dK&31 - 4
	goto G
H:
	switch j {
	case 0:
		aT = u
		aU = h
		cz = F
		cA = v
		goto T
	default:
		I = u
		J = h
		K = j
		Q = F
		R = v
		goto c
	case 6:
	}
	bz = u + 12
	gi = *(*float64)(unsafe.Add(a, uint32(bz)))
	aK = bz
	L = gi
	goto I
J:
	dN = m.G1
	if dN == 2 {
		goto aF
	}
	ad = h
	a5 = float64(0)
aG:
	dT = m.G1
	if dT == 2 {
		goto aH
	}
	aL = 0
aI:
	d0 = m.G1
	bB = 0
	if base.B2i32(d0 == bB)|base.B2i32(aL == bB) != 0 {
		goto aJ
	}
	G = a5
aK:
	d2 = m.G1
	d3 = m.G1
	if d3 != 0 {
		goto aL
	}
	bC = base.F64_ne(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if bC != 0 {
		goto aN
	}
	bD = 1
aO:
	if bD != 0 {
		goto aP
	}
	cv = G
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eh = m.G1
	if eh == 1 {
		k = aK
		l = h
		n = j
		p = L
		q = v
		o = 2
		goto b
	}
	N = cx
	goto K
aF:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bA)))
	gj = *(*float64)(unsafe.Add(a, uint32(bA)+4))
	ad = dS
	a5 = gj
	goto aG
j:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bF
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*float64)(unsafe.Add(a, uint32(bG)+4)) = cw
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	cx = float64(0)
	goto i
aH:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aL = dZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	gk = Fn1651(m, ad)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		cw = a5
		bF = 0
		goto j
	}
	G = gk
	goto aK
aL:
	bC = ad
	goto aM
aN:
	bD = d2
	goto aO
aP:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aL == 1) != 0 {
		goto aS
	}
aT:
	d6 = m.G1
	if d6 != 0 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto aV
	}
	ct = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	cu = ct
aX:
	cv = cu
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn2358(m, 16864882, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d5 = m.G1
	if d5 == bE {
		cw = G
		bF = bE
		goto j
	}
	goto aT
aU:
	cu = G
	goto aX
aV:
	ct = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	cx = cv
	goto i
L:
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	ej = *(*int32)(unsafe.Add(a, _consts[59]))
	ae = bH
	af = ej
	goto M
N:
	aM = 0
	el = m.G1
	if el == 2 {
		goto aY
	}
	aN = ae
	ag = af
	ah = 4
	ai = 20
	bI = aM
	bJ = aM
aZ:
	ew = m.G1
	if ew == 2 {
		goto a0
	}
	aO = aM
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	aj = aN
	ak = bI
	aQ = bJ
a3:
	eI = m.G1
	bL = 0
	if base.B2i32(eI == bL)|base.B2i32(aO == bL) != 0 {
		goto a4
	}
	s = aj
a5:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto a6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if s&3 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 26 {
		goto e
	}
	if al&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al & -131078
	bP = al
	bQ = bN
a7:
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bR = bP
	bS = bQ
	bT = base.B2i32(eO&64 == 0)
a8:
	if bT != 0 {
		goto a9
	}
	bU = 1
ba:
	if bU != 0 {
		goto bb
	}
bc:
	eR = m.G1
	if eR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e1 = m.G1
	if e1 == 1 {
		k = ae
		l = af
		n = j
		p = L
		q = N
		o = 3
		goto b
	}
	f = b0
	goto O
aY:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 24
	ep = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	er = *(*int32)(unsafe.Add(a, uint32(A)+8))
	es = *(*int32)(unsafe.Add(a, uint32(A)+12))
	et = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = eq
	ag = ev
	ah = er
	ai = es
	bI = et
	bJ = eu
	goto aZ
l:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bZ
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 24
	b0 = 0
	goto k
a0:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aO = eC
	goto a1
a2:
	eE = m.G0
	aP = eE - 16
	m.G0 = aP
	bK = 12
	eF = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+bK)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+328)))
	aj = eH
	ak = aP
	aQ = aP + bK
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	eJ = Fn2812(m, aj, ag, ah, bM, ai, aQ)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bM {
		bW = aj
		bX = ah
		bY = ai
		bZ = 0
		goto l
	}
	s = eJ
	goto a5
a6:
	bR = ah
	bS = ai
	bT = ag
	goto a8
e:
	am = int32(uint32(bN-12) >> 2)
	aR = 127
	eN = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto be
	}
	bO = aR
bf:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bO<<19 | 1610612736
	bP = eN
	bQ = am
	goto a7
be:
	bO = am
	goto bf
a9:
	bU = eL
	goto ba
bb:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aO == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn2813(m, s)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eQ = m.G1
	if eQ == bV {
		bW = s
		bX = bR
		bY = bS
		bZ = bV
		goto l
	}
	goto bh
bd:
	m.G0 = ak + 16
	b0 = s
	goto k
P:
	cy = base.F64_add(L, N)
	*(*float64)(unsafe.Add(a, uint32(f+12))) = cy
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b1 = e3 & 8
	if b1 != 0 {
		d = f
		goto a
	}
	aS = b1
	a6 = cy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6784(m, f)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = f
		l = aS
		n = j
		p = a6
		q = N
		o = 4
		goto b
	}
	goto S
U:
	b2 = 12
	gl = *(*float64)(unsafe.Add(a, uint32(aU+b2)))
	gm = *(*float64)(unsafe.Add(a, uint32(aT+b2)))
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	e8 = *(*int32)(unsafe.Add(a, _consts[59]))
	an = b3
	ao = e8
	O = gl
	P = gm
	goto V
W:
	aV = 0
	fa = m.G1
	if fa == 2 {
		goto bi
	}
	aW = an
	ap = ao
	aq = 4
	ar = 20
	b4 = aV
	b5 = aV
bj:
	fl = m.G1
	if fl == 2 {
		goto bk
	}
	aX = aV
bl:
	fs = m.G1
	if fs == 0 {
		goto bm
	}
	as = aW
	at = b4
	aZ = b5
bn:
	fx = m.G1
	b7 = 0
	if base.B2i32(fx == b7)|base.B2i32(aX == b7) != 0 {
		goto bo
	}
	t = as
bp:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto bq
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if t&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if au&31 != 26 {
		goto f
	}
	if au&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au & -131078
	cb = au
	cc = b9
br:
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	cd = cb
	ce = cc
	cf = base.B2i32(fD&64 == 0)
bs:
	if cf != 0 {
		goto bt
	}
	cg = 1
bu:
	if cg != 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fQ = m.G1
	if fQ == 1 {
		k = an
		l = ao
		n = j
		p = O
		q = P
		o = 5
		goto b
	}
	g = cm
	goto X
bi:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 24
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aW = ff
	ap = fk
	aq = fg
	ar = fh
	b4 = fi
	b5 = fj
	goto bj
n:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cl
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 24
	cm = 0
	goto m
bk:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aX = fr
	goto bl
bm:
	ft = m.G0
	aY = ft - 16
	m.G0 = aY
	b6 = 12
	fu = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+b6)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+328)))
	as = fw
	at = aY
	aZ = aY + b6
	goto bn
bo:
	b8 = 1
	m.StepsLeft = b - 1
	fy = Fn2812(m, as, ap, aq, b8, ar, aZ)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == b8 {
		ci = as
		cj = aq
		ck = ar
		cl = 0
		goto n
	}
	t = fy
	goto bp
bq:
	cd = aq
	ce = ar
	cf = ap
	goto bs
f:
	av = int32(uint32(b9-12) >> 2)
	a0 = 127
	fC = base.B2i32(uint32(av) < uint32(a0))
	if uint32(av) < uint32(a0) {
		goto by
	}
	ca = a0
bz:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ca<<19 | 1610612736
	cb = fC
	cc = av
	goto br
by:
	ca = av
	goto bz
bt:
	cg = fA
	goto bu
bv:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aX == 1) != 0 {
		goto bA
	}
bB:
	goto bw
bA:
	m.StepsLeft = b - 1
	Fn2813(m, t)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fF = m.G1
	if fF == ch {
		ci = t
		cj = cd
		ck = ce
		cl = ch
		goto n
	}
	goto bB
bx:
	m.G0 = at + 16
	cm = t
	goto m
Y:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_add(P, O)
	if g == 0 {
		d = g
		goto a
	}
	if g&3 != 0 {
		d = g
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cn = fS & 8
	if cn != 0 {
		d = g
		goto a
	}
	a1 = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		k = g
		l = a1
		n = j
		p = O
		q = P
		o = 6
		goto b
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	aw = c + 12
	ax = c + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4236(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		k = aw
		l = ax
		n = K
		p = Q
		q = R
		o = 7
		goto b
	}
	goto af
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = f1
	goto ah
ai:
	co = 1
	m.StepsLeft = b - 1
	f3 = Fn6978(m, ay, 43, co, c)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == co {
		k = ay
		l = ax
		n = K
		p = Q
		q = R
		o = 8
		goto b
	}
	cp = f3
	goto aj
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn4244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, cB, cC, cD, cE, cF, w, cG, cH, cI, cJ, S, x, a7, a8, cK int32
	var cL, cM, cN, cO, cP, cQ, i, cR, cS, a9, c, T, cT, ba, cU, U int32
	var V, cV, bb, aC, cW, cX, cY, cZ, c0, y, c1, c2, c3, c4, c5, c6 int32
	var aD, W, X, Y, bc, bd, c7, c8, c9, da, db, dc, dd, aE, de, df int32
	var aF, be, dg, dh, di, Z, aa, aG, dj, bf, bg, dk, dl, r, dm, dn int32
	var bh, ab, ac, aH, do, bi, bj, bk, dp, bl, bm, bn, bo, dq, bp, dr int32
	var ds, bq, br, bs, bt, dt, du, dv, dw, dx, dy, z, dz, dA, dB, bu int32
	var dC, e, dD, bv, dE, bw, aI, aJ, dF, bx, dG, dH, u, h, by, dI int32
	var H, dJ, dK, j, dL, bz, aK, dM, dN, dO, dP, dQ, dR, bA, dS, ad int32
	var dT, dU, dV, dW, dX, dY, dZ, aL, d0, bB, d1, d2, d3, bC, bD, d4 int32
	var bE, d5, d6, d7, bF, d8, d9, ea, eb, ec, ed, bG, ee, ef, eg, eh int32
	var ei, bH, ej, ae, af, ek, aM, el, em, en, eo, ep, A, eq, er, es int32
	var et, eu, ev, aN, ag, ah, ai, bI, bJ, ew, ex, ey, ez, eA, eB, eC int32
	var aO, eD, eE, aP, bK, eF, eG, eH, aj, ak, aQ, eI, bL, bM, eJ, eK int32
	var s, eL, eM, bN, al, am, aR, eN, bO, bP, bQ, eO, bR, bS, bT, bU int32
	var eP, bV, eQ, eR, bW, bX, bY, bZ, eS, eT, eU, eV, eW, eX, B, eY int32
	var eZ, e0, b0, e1, f, e2, e3, b1, aS, e4, e5, e6, aT, aU, e7, b2 int32
	var b3, e8, an, ao, e9, aV, fa, fb, fc, fd, fe, C, ff, fg, fh, fi int32
	var fj, fk, aW, ap, aq, ar, b4, b5, fl, fm, fn, fo, fp, fq, fr, aX int32
	var fs, ft, aY, b6, fu, fv, fw, as, at, aZ, fx, b7, b8, fy, fz, t int32
	var fA, fB, b9, au, av, a0, fC, ca, cb, cc, fD, cd, ce, cf, cg, fE int32
	var ch, fF, fG, ci, cj, ck, cl, fH, fI, fJ, fK, fL, fM, D, fN, fO int32
	var fP, cm, fQ, g, fR, fS, cn, a1, fT, fU, fV, I, J, K, fW, aw int32
	var ax, fX, fY, fZ, f0, f1, ay, f2, co, f3, f4, cp, d, f5, k, l int32
	var n, o, f6, f7, f8, f9, ga, gb, E, gc, gd, ge int32
	var cq, gf, gg, a2, az, gh, aA, cr, cs, a3, a4, F, v, gi, L, gj float64
	var a5, gk, G, ct, cu, cv, cw, cx, N, cy, a6, cz, cA, gl, gm, O float64
	var P, Q, R, p, q float64
	aB = 0
	cq = float64(0)
	cB = m.G1
	if cB == 2 {
		goto o
	}
	S = l0
	x = l1
	a7 = aB
	a8 = aB
	a2 = cq
	az = cq
p:
	cK = m.G1
	if cK == 2 {
		goto q
	}
	i = aB
r:
	cR = m.G1
	if cR == 0 {
		goto s
	}
	c = a7
	T = a8
t:
	cT = m.G1
	if cT == 0 {
		goto u
	}
	U = S
	V = T
	aA = a2
v:
	cV = m.G1
	bb = 0
	if base.B2i32(cV == bb)|base.B2i32(i == bb) != 0 {
		goto w
	}
	e = U
x:
	dD = m.G1
	if dD == 0 {
		goto y
	}
	aI = x
	aJ = V
	a3 = aA
	a4 = az
z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dH = m.G1
	if dH == 0 {
		d = e
		goto a
	}
	u = e
	h = aI
	by = aJ
	F = a3
	v = a4
C:
	dI = m.G1
	if dI != 0 {
		goto D
	}
	H = base.B2i32(h == 0)
E:
	dJ = m.G1
	if dJ == 0 {
		goto F
	}
	j = H
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	aK = u
	L = F
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	N = v
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	ae = aK
	af = h
M:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	f = ae
O:
	e2 = m.G1
	if e2 == 0 {
		goto P
	}
	aS = af
	a6 = L
Q:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	e6 = m.G1
	if e6 == 0 {
		d = f
		goto a
	}
	aT = f
	aU = aS
	cz = a6
	cA = N
T:
	e7 = m.G1
	if e7 == 0 {
		goto U
	}
	an = aT
	ao = aU
	O = cz
	P = cA
V:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	g = an
X:
	fR = m.G1
	if fR == 0 {
		goto Y
	}
	a1 = ao
Z:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	fV = m.G1
	if fV == 0 {
		d = g
		goto a
	}
	I = g
	J = a1
	K = j
	Q = O
	R = P
c:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	aw = I
	ax = J
ad:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	fZ = m.G1
	if fZ == 0 {
		goto ag
	}
	ay = aw
ah:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
	cp = ay
aj:
	d = cp
a:
	f5 = m.G1
	if f5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 32
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gf = *(*float64)(unsafe.Add(a, uint32(w)+16))
	gg = *(*float64)(unsafe.Add(a, uint32(w)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = cG
	x = cJ
	a7 = cH
	a8 = cI
	a2 = gf
	az = gg
	goto p
b:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = o
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = q
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 32
	m.StepsLeft = b
	return 0
q:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	i = cQ
	goto r
s:
	cS = m.G0
	a9 = cS - 16
	m.G0 = a9
	c = a9
	T = base.B2i32(x&1 == 0)
	goto t
u:
	if T != 0 {
		u = S
		h = x
		by = T
		F = a2
		v = az
		goto C
	}
	gh = *(*float64)(unsafe.Add(a, uint32(S+12)))
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cU = *(*int32)(unsafe.Add(a, _consts[59]))
	U = ba
	V = cU
	aA = gh
	goto v
w:
	aC = 0
	cW = m.G1
	if cW == 2 {
		goto al
	}
	aD = U
	W = V
	X = 4
	Y = 20
	bc = aC
	bd = aC
am:
	c7 = m.G1
	if c7 == 2 {
		goto an
	}
	aE = aC
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	Z = aD
	aa = bc
	aG = bd
aq:
	dj = m.G1
	bf = 0
	if base.B2i32(dj == bf)|base.B2i32(aE == bf) != 0 {
		goto ar
	}
	r = Z
as:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if r&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab & -131078
	bj = ab
	bk = bh
au:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bl = bj
	bm = bk
	bn = base.B2i32(dp&64 == 0)
av:
	if bn != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dC = m.G1
	if dC == 1 {
		k = U
		l = x
		n = V
		p = aA
		q = az
		o = 0
		goto b
	}
	e = bu
	goto x
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 24
	c0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = c1
	W = c6
	X = c2
	Y = c3
	bc = c4
	bd = c5
	goto am
h:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bt
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aG
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	bu = 0
	goto g
an:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aE = dd
	goto ao
ap:
	df = m.G0
	aF = df - 16
	m.G0 = aF
	be = 12
	dg = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+be)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+328)))
	Z = di
	aa = aF
	aG = aF + be
	goto aq
ar:
	bg = 1
	m.StepsLeft = b - 1
	dk = Fn2812(m, Z, W, X, bg, Y, aG)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bg {
		bq = Z
		br = X
		bs = Y
		bt = 0
		goto h
	}
	r = dk
	goto as
at:
	bl = X
	bm = Y
	bn = W
	goto av
d:
	ac = int32(uint32(bh-12) >> 2)
	aH = 127
	do = base.B2i32(uint32(ac) < uint32(aH))
	if uint32(ac) < uint32(aH) {
		goto aB
	}
	bi = aH
aC:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bi<<19 | 1610612736
	bj = do
	bk = ac
	goto au
aB:
	bi = ac
	goto aC
aw:
	bo = dm
	goto ax
ay:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aE == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn2813(m, r)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dr = m.G1
	if dr == bp {
		bq = r
		br = bl
		bs = bm
		bt = bp
		goto h
	}
	goto aE
aA:
	m.G0 = aa + 16
	bu = r
	goto g
y:
	bv = e + 12
	cr = base.F64_convert_i32_s(x >> 1)
	cs = base.F64_sub(aA, cr)
	*(*float64)(unsafe.Add(a, uint32(bv))) = cs
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bw = dE & 8
	if bw != 0 {
		d = e
		goto a
	}
	aI = bw
	aJ = bv
	a3 = cs
	a4 = cr
	goto z
A:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dG = m.G1
	if dG == bx {
		k = e
		l = aI
		n = aJ
		p = a3
		q = a4
		o = bx
		goto b
	}
	goto B
D:
	H = by
	goto E
F:
	if H != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	if h&2 != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	j = dK&31 - 4
	goto G
H:
	switch j {
	case 0:
		aT = u
		aU = h
		cz = F
		cA = v
		goto T
	default:
		I = u
		J = h
		K = j
		Q = F
		R = v
		goto c
	case 6:
	}
	bz = u + 12
	gi = *(*float64)(unsafe.Add(a, uint32(bz)))
	aK = bz
	L = gi
	goto I
J:
	dN = m.G1
	if dN == 2 {
		goto aF
	}
	ad = h
	a5 = float64(0)
aG:
	dT = m.G1
	if dT == 2 {
		goto aH
	}
	aL = 0
aI:
	d0 = m.G1
	bB = 0
	if base.B2i32(d0 == bB)|base.B2i32(aL == bB) != 0 {
		goto aJ
	}
	G = a5
aK:
	d2 = m.G1
	d3 = m.G1
	if d3 != 0 {
		goto aL
	}
	bC = base.F64_ne(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if bC != 0 {
		goto aN
	}
	bD = 1
aO:
	if bD != 0 {
		goto aP
	}
	cv = G
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eh = m.G1
	if eh == 1 {
		k = aK
		l = h
		n = j
		p = L
		q = v
		o = 2
		goto b
	}
	N = cx
	goto K
aF:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bA)))
	gj = *(*float64)(unsafe.Add(a, uint32(bA)+4))
	ad = dS
	a5 = gj
	goto aG
j:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bF
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*float64)(unsafe.Add(a, uint32(bG)+4)) = cw
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	cx = float64(0)
	goto i
aH:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aL = dZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	gk = Fn1651(m, ad)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		cw = a5
		bF = 0
		goto j
	}
	G = gk
	goto aK
aL:
	bC = ad
	goto aM
aN:
	bD = d2
	goto aO
aP:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aL == 1) != 0 {
		goto aS
	}
aT:
	d6 = m.G1
	if d6 != 0 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto aV
	}
	ct = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	cu = ct
aX:
	cv = cu
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn2358(m, 16864882, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d5 = m.G1
	if d5 == bE {
		cw = G
		bF = bE
		goto j
	}
	goto aT
aU:
	cu = G
	goto aX
aV:
	ct = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	cx = cv
	goto i
L:
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	ej = *(*int32)(unsafe.Add(a, _consts[59]))
	ae = bH
	af = ej
	goto M
N:
	aM = 0
	el = m.G1
	if el == 2 {
		goto aY
	}
	aN = ae
	ag = af
	ah = 4
	ai = 20
	bI = aM
	bJ = aM
aZ:
	ew = m.G1
	if ew == 2 {
		goto a0
	}
	aO = aM
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	aj = aN
	ak = bI
	aQ = bJ
a3:
	eI = m.G1
	bL = 0
	if base.B2i32(eI == bL)|base.B2i32(aO == bL) != 0 {
		goto a4
	}
	s = aj
a5:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto a6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if s&3 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 26 {
		goto e
	}
	if al&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al & -131078
	bP = al
	bQ = bN
a7:
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bR = bP
	bS = bQ
	bT = base.B2i32(eO&64 == 0)
a8:
	if bT != 0 {
		goto a9
	}
	bU = 1
ba:
	if bU != 0 {
		goto bb
	}
bc:
	eR = m.G1
	if eR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e1 = m.G1
	if e1 == 1 {
		k = ae
		l = af
		n = j
		p = L
		q = N
		o = 3
		goto b
	}
	f = b0
	goto O
aY:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 24
	ep = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	er = *(*int32)(unsafe.Add(a, uint32(A)+8))
	es = *(*int32)(unsafe.Add(a, uint32(A)+12))
	et = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = eq
	ag = ev
	ah = er
	ai = es
	bI = et
	bJ = eu
	goto aZ
l:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bZ
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 24
	b0 = 0
	goto k
a0:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aO = eC
	goto a1
a2:
	eE = m.G0
	aP = eE - 16
	m.G0 = aP
	bK = 12
	eF = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+bK)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+328)))
	aj = eH
	ak = aP
	aQ = aP + bK
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	eJ = Fn2812(m, aj, ag, ah, bM, ai, aQ)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bM {
		bW = aj
		bX = ah
		bY = ai
		bZ = 0
		goto l
	}
	s = eJ
	goto a5
a6:
	bR = ah
	bS = ai
	bT = ag
	goto a8
e:
	am = int32(uint32(bN-12) >> 2)
	aR = 127
	eN = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto be
	}
	bO = aR
bf:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bO<<19 | 1610612736
	bP = eN
	bQ = am
	goto a7
be:
	bO = am
	goto bf
a9:
	bU = eL
	goto ba
bb:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aO == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn2813(m, s)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eQ = m.G1
	if eQ == bV {
		bW = s
		bX = bR
		bY = bS
		bZ = bV
		goto l
	}
	goto bh
bd:
	m.G0 = ak + 16
	b0 = s
	goto k
P:
	cy = base.F64_sub(L, N)
	*(*float64)(unsafe.Add(a, uint32(f+12))) = cy
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b1 = e3 & 8
	if b1 != 0 {
		d = f
		goto a
	}
	aS = b1
	a6 = cy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6784(m, f)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = f
		l = aS
		n = j
		p = a6
		q = N
		o = 4
		goto b
	}
	goto S
U:
	b2 = 12
	gl = *(*float64)(unsafe.Add(a, uint32(aU+b2)))
	gm = *(*float64)(unsafe.Add(a, uint32(aT+b2)))
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	e8 = *(*int32)(unsafe.Add(a, _consts[59]))
	an = b3
	ao = e8
	O = gl
	P = gm
	goto V
W:
	aV = 0
	fa = m.G1
	if fa == 2 {
		goto bi
	}
	aW = an
	ap = ao
	aq = 4
	ar = 20
	b4 = aV
	b5 = aV
bj:
	fl = m.G1
	if fl == 2 {
		goto bk
	}
	aX = aV
bl:
	fs = m.G1
	if fs == 0 {
		goto bm
	}
	as = aW
	at = b4
	aZ = b5
bn:
	fx = m.G1
	b7 = 0
	if base.B2i32(fx == b7)|base.B2i32(aX == b7) != 0 {
		goto bo
	}
	t = as
bp:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto bq
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if t&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if au&31 != 26 {
		goto f
	}
	if au&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au & -131078
	cb = au
	cc = b9
br:
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	cd = cb
	ce = cc
	cf = base.B2i32(fD&64 == 0)
bs:
	if cf != 0 {
		goto bt
	}
	cg = 1
bu:
	if cg != 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fQ = m.G1
	if fQ == 1 {
		k = an
		l = ao
		n = j
		p = O
		q = P
		o = 5
		goto b
	}
	g = cm
	goto X
bi:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 24
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aW = ff
	ap = fk
	aq = fg
	ar = fh
	b4 = fi
	b5 = fj
	goto bj
n:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cl
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 24
	cm = 0
	goto m
bk:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aX = fr
	goto bl
bm:
	ft = m.G0
	aY = ft - 16
	m.G0 = aY
	b6 = 12
	fu = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+b6)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+328)))
	as = fw
	at = aY
	aZ = aY + b6
	goto bn
bo:
	b8 = 1
	m.StepsLeft = b - 1
	fy = Fn2812(m, as, ap, aq, b8, ar, aZ)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == b8 {
		ci = as
		cj = aq
		ck = ar
		cl = 0
		goto n
	}
	t = fy
	goto bp
bq:
	cd = aq
	ce = ar
	cf = ap
	goto bs
f:
	av = int32(uint32(b9-12) >> 2)
	a0 = 127
	fC = base.B2i32(uint32(av) < uint32(a0))
	if uint32(av) < uint32(a0) {
		goto by
	}
	ca = a0
bz:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ca<<19 | 1610612736
	cb = fC
	cc = av
	goto br
by:
	ca = av
	goto bz
bt:
	cg = fA
	goto bu
bv:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aX == 1) != 0 {
		goto bA
	}
bB:
	goto bw
bA:
	m.StepsLeft = b - 1
	Fn2813(m, t)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fF = m.G1
	if fF == ch {
		ci = t
		cj = cd
		ck = ce
		cl = ch
		goto n
	}
	goto bB
bx:
	m.G0 = at + 16
	cm = t
	goto m
Y:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_sub(P, O)
	if g == 0 {
		d = g
		goto a
	}
	if g&3 != 0 {
		d = g
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cn = fS & 8
	if cn != 0 {
		d = g
		goto a
	}
	a1 = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		k = g
		l = a1
		n = j
		p = O
		q = P
		o = 6
		goto b
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	aw = c + 12
	ax = c + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4236(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		k = aw
		l = ax
		n = K
		p = Q
		q = R
		o = 7
		goto b
	}
	goto af
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = f1
	goto ah
ai:
	co = 1
	m.StepsLeft = b - 1
	f3 = Fn6978(m, ay, 45, co, c)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == co {
		k = ay
		l = ax
		n = K
		p = Q
		q = R
		o = 8
		goto b
	}
	cp = f3
	goto aj
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn4245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, cB, cC, cD, cE, cF, w, cG, cH, cI, cJ, S, x, a7, a8, cK int32
	var cL, cM, cN, cO, cP, cQ, i, cR, cS, a9, c, T, cT, ba, cU, U int32
	var V, cV, bb, aC, cW, cX, cY, cZ, c0, y, c1, c2, c3, c4, c5, c6 int32
	var aD, W, X, Y, bc, bd, c7, c8, c9, da, db, dc, dd, aE, de, df int32
	var aF, be, dg, dh, di, Z, aa, aG, dj, bf, bg, dk, dl, r, dm, dn int32
	var bh, ab, ac, aH, do, bi, bj, bk, dp, bl, bm, bn, bo, dq, bp, dr int32
	var ds, bq, br, bs, bt, dt, du, dv, dw, dx, dy, z, dz, dA, dB, bu int32
	var dC, e, dD, bv, dE, bw, aI, aJ, dF, bx, dG, dH, u, h, by, dI int32
	var H, dJ, dK, j, dL, bz, aK, dM, dN, dO, dP, dQ, dR, bA, dS, ad int32
	var dT, dU, dV, dW, dX, dY, dZ, aL, d0, bB, d1, d2, d3, bC, bD, d4 int32
	var bE, d5, d6, d7, bF, d8, d9, ea, eb, ec, ed, bG, ee, ef, eg, eh int32
	var ei, bH, ej, ae, af, ek, aM, el, em, en, eo, ep, A, eq, er, es int32
	var et, eu, ev, aN, ag, ah, ai, bI, bJ, ew, ex, ey, ez, eA, eB, eC int32
	var aO, eD, eE, aP, bK, eF, eG, eH, aj, ak, aQ, eI, bL, bM, eJ, eK int32
	var s, eL, eM, bN, al, am, aR, eN, bO, bP, bQ, eO, bR, bS, bT, bU int32
	var eP, bV, eQ, eR, bW, bX, bY, bZ, eS, eT, eU, eV, eW, eX, B, eY int32
	var eZ, e0, b0, e1, f, e2, e3, b1, aS, e4, e5, e6, aT, aU, e7, b2 int32
	var b3, e8, an, ao, e9, aV, fa, fb, fc, fd, fe, C, ff, fg, fh, fi int32
	var fj, fk, aW, ap, aq, ar, b4, b5, fl, fm, fn, fo, fp, fq, fr, aX int32
	var fs, ft, aY, b6, fu, fv, fw, as, at, aZ, fx, b7, b8, fy, fz, t int32
	var fA, fB, b9, au, av, a0, fC, ca, cb, cc, fD, cd, ce, cf, cg, fE int32
	var ch, fF, fG, ci, cj, ck, cl, fH, fI, fJ, fK, fL, fM, D, fN, fO int32
	var fP, cm, fQ, g, fR, fS, cn, a1, fT, fU, fV, I, J, K, fW, aw int32
	var ax, fX, fY, fZ, f0, f1, ay, f2, co, f3, f4, cp, d, f5, k, l int32
	var n, o, f6, f7, f8, f9, ga, gb, E, gc, gd, ge int32
	var cq, gf, gg, a2, az, gh, aA, cr, cs, a3, a4, F, v, gi, L, gj float64
	var a5, gk, G, ct, cu, cv, cw, cx, N, cy, a6, cz, cA, gl, gm, O float64
	var P, Q, R, p, q float64
	aB = 0
	cq = float64(0)
	cB = m.G1
	if cB == 2 {
		goto o
	}
	S = l0
	x = l1
	a7 = aB
	a8 = aB
	a2 = cq
	az = cq
p:
	cK = m.G1
	if cK == 2 {
		goto q
	}
	i = aB
r:
	cR = m.G1
	if cR == 0 {
		goto s
	}
	c = a7
	T = a8
t:
	cT = m.G1
	if cT == 0 {
		goto u
	}
	U = S
	V = T
	aA = a2
v:
	cV = m.G1
	bb = 0
	if base.B2i32(cV == bb)|base.B2i32(i == bb) != 0 {
		goto w
	}
	e = U
x:
	dD = m.G1
	if dD == 0 {
		goto y
	}
	aI = x
	aJ = V
	a3 = aA
	a4 = az
z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dH = m.G1
	if dH == 0 {
		d = e
		goto a
	}
	u = e
	h = aI
	by = aJ
	F = a3
	v = a4
C:
	dI = m.G1
	if dI != 0 {
		goto D
	}
	H = base.B2i32(h == 0)
E:
	dJ = m.G1
	if dJ == 0 {
		goto F
	}
	j = H
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	aK = u
	L = F
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	N = v
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	ae = aK
	af = h
M:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	f = ae
O:
	e2 = m.G1
	if e2 == 0 {
		goto P
	}
	aS = af
	a6 = L
Q:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	e6 = m.G1
	if e6 == 0 {
		d = f
		goto a
	}
	aT = f
	aU = aS
	cz = a6
	cA = N
T:
	e7 = m.G1
	if e7 == 0 {
		goto U
	}
	an = aT
	ao = aU
	O = cz
	P = cA
V:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	g = an
X:
	fR = m.G1
	if fR == 0 {
		goto Y
	}
	a1 = ao
Z:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	fV = m.G1
	if fV == 0 {
		d = g
		goto a
	}
	I = g
	J = a1
	K = j
	Q = O
	R = P
c:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	aw = I
	ax = J
ad:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	fZ = m.G1
	if fZ == 0 {
		goto ag
	}
	ay = aw
ah:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
	cp = ay
aj:
	d = cp
a:
	f5 = m.G1
	if f5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 32
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gf = *(*float64)(unsafe.Add(a, uint32(w)+16))
	gg = *(*float64)(unsafe.Add(a, uint32(w)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = cG
	x = cJ
	a7 = cH
	a8 = cI
	a2 = gf
	az = gg
	goto p
b:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = o
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = q
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 32
	m.StepsLeft = b
	return 0
q:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	i = cQ
	goto r
s:
	cS = m.G0
	a9 = cS - 16
	m.G0 = a9
	c = a9
	T = base.B2i32(x&1 == 0)
	goto t
u:
	if T != 0 {
		u = S
		h = x
		by = T
		F = a2
		v = az
		goto C
	}
	gh = *(*float64)(unsafe.Add(a, uint32(S+12)))
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cU = *(*int32)(unsafe.Add(a, _consts[59]))
	U = ba
	V = cU
	aA = gh
	goto v
w:
	aC = 0
	cW = m.G1
	if cW == 2 {
		goto al
	}
	aD = U
	W = V
	X = 4
	Y = 20
	bc = aC
	bd = aC
am:
	c7 = m.G1
	if c7 == 2 {
		goto an
	}
	aE = aC
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	Z = aD
	aa = bc
	aG = bd
aq:
	dj = m.G1
	bf = 0
	if base.B2i32(dj == bf)|base.B2i32(aE == bf) != 0 {
		goto ar
	}
	r = Z
as:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if r&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab & -131078
	bj = ab
	bk = bh
au:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bl = bj
	bm = bk
	bn = base.B2i32(dp&64 == 0)
av:
	if bn != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dC = m.G1
	if dC == 1 {
		k = U
		l = x
		n = V
		p = aA
		q = az
		o = 0
		goto b
	}
	e = bu
	goto x
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 24
	c0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = c1
	W = c6
	X = c2
	Y = c3
	bc = c4
	bd = c5
	goto am
h:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bt
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aG
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	bu = 0
	goto g
an:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aE = dd
	goto ao
ap:
	df = m.G0
	aF = df - 16
	m.G0 = aF
	be = 12
	dg = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+be)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+328)))
	Z = di
	aa = aF
	aG = aF + be
	goto aq
ar:
	bg = 1
	m.StepsLeft = b - 1
	dk = Fn2812(m, Z, W, X, bg, Y, aG)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bg {
		bq = Z
		br = X
		bs = Y
		bt = 0
		goto h
	}
	r = dk
	goto as
at:
	bl = X
	bm = Y
	bn = W
	goto av
d:
	ac = int32(uint32(bh-12) >> 2)
	aH = 127
	do = base.B2i32(uint32(ac) < uint32(aH))
	if uint32(ac) < uint32(aH) {
		goto aB
	}
	bi = aH
aC:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bi<<19 | 1610612736
	bj = do
	bk = ac
	goto au
aB:
	bi = ac
	goto aC
aw:
	bo = dm
	goto ax
ay:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aE == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn2813(m, r)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dr = m.G1
	if dr == bp {
		bq = r
		br = bl
		bs = bm
		bt = bp
		goto h
	}
	goto aE
aA:
	m.G0 = aa + 16
	bu = r
	goto g
y:
	bv = e + 12
	cr = base.F64_convert_i32_s(x >> 1)
	cs = base.F64_mul(aA, cr)
	*(*float64)(unsafe.Add(a, uint32(bv))) = cs
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bw = dE & 8
	if bw != 0 {
		d = e
		goto a
	}
	aI = bw
	aJ = bv
	a3 = cs
	a4 = cr
	goto z
A:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dG = m.G1
	if dG == bx {
		k = e
		l = aI
		n = aJ
		p = a3
		q = a4
		o = bx
		goto b
	}
	goto B
D:
	H = by
	goto E
F:
	if H != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	if h&2 != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	j = dK&31 - 4
	goto G
H:
	switch j {
	case 0:
		aT = u
		aU = h
		cz = F
		cA = v
		goto T
	default:
		I = u
		J = h
		K = j
		Q = F
		R = v
		goto c
	case 6:
	}
	bz = u + 12
	gi = *(*float64)(unsafe.Add(a, uint32(bz)))
	aK = bz
	L = gi
	goto I
J:
	dN = m.G1
	if dN == 2 {
		goto aF
	}
	ad = h
	a5 = float64(0)
aG:
	dT = m.G1
	if dT == 2 {
		goto aH
	}
	aL = 0
aI:
	d0 = m.G1
	bB = 0
	if base.B2i32(d0 == bB)|base.B2i32(aL == bB) != 0 {
		goto aJ
	}
	G = a5
aK:
	d2 = m.G1
	d3 = m.G1
	if d3 != 0 {
		goto aL
	}
	bC = base.F64_ne(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if bC != 0 {
		goto aN
	}
	bD = 1
aO:
	if bD != 0 {
		goto aP
	}
	cv = G
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eh = m.G1
	if eh == 1 {
		k = aK
		l = h
		n = j
		p = L
		q = v
		o = 2
		goto b
	}
	N = cx
	goto K
aF:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bA)))
	gj = *(*float64)(unsafe.Add(a, uint32(bA)+4))
	ad = dS
	a5 = gj
	goto aG
j:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bF
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*float64)(unsafe.Add(a, uint32(bG)+4)) = cw
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	cx = float64(0)
	goto i
aH:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aL = dZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	gk = Fn1651(m, ad)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		cw = a5
		bF = 0
		goto j
	}
	G = gk
	goto aK
aL:
	bC = ad
	goto aM
aN:
	bD = d2
	goto aO
aP:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aL == 1) != 0 {
		goto aS
	}
aT:
	d6 = m.G1
	if d6 != 0 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto aV
	}
	ct = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	cu = ct
aX:
	cv = cu
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn2358(m, 16864882, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d5 = m.G1
	if d5 == bE {
		cw = G
		bF = bE
		goto j
	}
	goto aT
aU:
	cu = G
	goto aX
aV:
	ct = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	cx = cv
	goto i
L:
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	ej = *(*int32)(unsafe.Add(a, _consts[59]))
	ae = bH
	af = ej
	goto M
N:
	aM = 0
	el = m.G1
	if el == 2 {
		goto aY
	}
	aN = ae
	ag = af
	ah = 4
	ai = 20
	bI = aM
	bJ = aM
aZ:
	ew = m.G1
	if ew == 2 {
		goto a0
	}
	aO = aM
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	aj = aN
	ak = bI
	aQ = bJ
a3:
	eI = m.G1
	bL = 0
	if base.B2i32(eI == bL)|base.B2i32(aO == bL) != 0 {
		goto a4
	}
	s = aj
a5:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto a6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if s&3 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 26 {
		goto e
	}
	if al&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al & -131078
	bP = al
	bQ = bN
a7:
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bR = bP
	bS = bQ
	bT = base.B2i32(eO&64 == 0)
a8:
	if bT != 0 {
		goto a9
	}
	bU = 1
ba:
	if bU != 0 {
		goto bb
	}
bc:
	eR = m.G1
	if eR == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e1 = m.G1
	if e1 == 1 {
		k = ae
		l = af
		n = j
		p = L
		q = N
		o = 3
		goto b
	}
	f = b0
	goto O
aY:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 24
	ep = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	er = *(*int32)(unsafe.Add(a, uint32(A)+8))
	es = *(*int32)(unsafe.Add(a, uint32(A)+12))
	et = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = eq
	ag = ev
	ah = er
	ai = es
	bI = et
	bJ = eu
	goto aZ
l:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bZ
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 24
	b0 = 0
	goto k
a0:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aO = eC
	goto a1
a2:
	eE = m.G0
	aP = eE - 16
	m.G0 = aP
	bK = 12
	eF = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+bK)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+328)))
	aj = eH
	ak = aP
	aQ = aP + bK
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	eJ = Fn2812(m, aj, ag, ah, bM, ai, aQ)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bM {
		bW = aj
		bX = ah
		bY = ai
		bZ = 0
		goto l
	}
	s = eJ
	goto a5
a6:
	bR = ah
	bS = ai
	bT = ag
	goto a8
e:
	am = int32(uint32(bN-12) >> 2)
	aR = 127
	eN = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto be
	}
	bO = aR
bf:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bO<<19 | 1610612736
	bP = eN
	bQ = am
	goto a7
be:
	bO = am
	goto bf
a9:
	bU = eL
	goto ba
bb:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aO == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn2813(m, s)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eQ = m.G1
	if eQ == bV {
		bW = s
		bX = bR
		bY = bS
		bZ = bV
		goto l
	}
	goto bh
bd:
	m.G0 = ak + 16
	b0 = s
	goto k
P:
	cy = base.F64_mul(L, N)
	*(*float64)(unsafe.Add(a, uint32(f+12))) = cy
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b1 = e3 & 8
	if b1 != 0 {
		d = f
		goto a
	}
	aS = b1
	a6 = cy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6784(m, f)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = f
		l = aS
		n = j
		p = a6
		q = N
		o = 4
		goto b
	}
	goto S
U:
	b2 = 12
	gl = *(*float64)(unsafe.Add(a, uint32(aU+b2)))
	gm = *(*float64)(unsafe.Add(a, uint32(aT+b2)))
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	e8 = *(*int32)(unsafe.Add(a, _consts[59]))
	an = b3
	ao = e8
	O = gl
	P = gm
	goto V
W:
	aV = 0
	fa = m.G1
	if fa == 2 {
		goto bi
	}
	aW = an
	ap = ao
	aq = 4
	ar = 20
	b4 = aV
	b5 = aV
bj:
	fl = m.G1
	if fl == 2 {
		goto bk
	}
	aX = aV
bl:
	fs = m.G1
	if fs == 0 {
		goto bm
	}
	as = aW
	at = b4
	aZ = b5
bn:
	fx = m.G1
	b7 = 0
	if base.B2i32(fx == b7)|base.B2i32(aX == b7) != 0 {
		goto bo
	}
	t = as
bp:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto bq
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if t&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if au&31 != 26 {
		goto f
	}
	if au&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au & -131078
	cb = au
	cc = b9
br:
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	cd = cb
	ce = cc
	cf = base.B2i32(fD&64 == 0)
bs:
	if cf != 0 {
		goto bt
	}
	cg = 1
bu:
	if cg != 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fQ = m.G1
	if fQ == 1 {
		k = an
		l = ao
		n = j
		p = O
		q = P
		o = 5
		goto b
	}
	g = cm
	goto X
bi:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 24
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aW = ff
	ap = fk
	aq = fg
	ar = fh
	b4 = fi
	b5 = fj
	goto bj
n:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cl
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 24
	cm = 0
	goto m
bk:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aX = fr
	goto bl
bm:
	ft = m.G0
	aY = ft - 16
	m.G0 = aY
	b6 = 12
	fu = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+b6)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+328)))
	as = fw
	at = aY
	aZ = aY + b6
	goto bn
bo:
	b8 = 1
	m.StepsLeft = b - 1
	fy = Fn2812(m, as, ap, aq, b8, ar, aZ)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == b8 {
		ci = as
		cj = aq
		ck = ar
		cl = 0
		goto n
	}
	t = fy
	goto bp
bq:
	cd = aq
	ce = ar
	cf = ap
	goto bs
f:
	av = int32(uint32(b9-12) >> 2)
	a0 = 127
	fC = base.B2i32(uint32(av) < uint32(a0))
	if uint32(av) < uint32(a0) {
		goto by
	}
	ca = a0
bz:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ca<<19 | 1610612736
	cb = fC
	cc = av
	goto br
by:
	ca = av
	goto bz
bt:
	cg = fA
	goto bu
bv:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aX == 1) != 0 {
		goto bA
	}
bB:
	goto bw
bA:
	m.StepsLeft = b - 1
	Fn2813(m, t)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fF = m.G1
	if fF == ch {
		ci = t
		cj = cd
		ck = ce
		cl = ch
		goto n
	}
	goto bB
bx:
	m.G0 = at + 16
	cm = t
	goto m
Y:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_mul(P, O)
	if g == 0 {
		d = g
		goto a
	}
	if g&3 != 0 {
		d = g
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cn = fS & 8
	if cn != 0 {
		d = g
		goto a
	}
	a1 = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		k = g
		l = a1
		n = j
		p = O
		q = P
		o = 6
		goto b
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	aw = c + 12
	ax = c + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4236(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		k = aw
		l = ax
		n = K
		p = Q
		q = R
		o = 7
		goto b
	}
	goto af
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = f1
	goto ah
ai:
	co = 1
	m.StepsLeft = b - 1
	f3 = Fn6978(m, ay, 42, co, c)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == co {
		k = ay
		l = ax
		n = K
		p = Q
		q = R
		o = 8
		goto b
	}
	cp = f3
	goto aj
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn4262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cw, cx, cy, cz, cA, C, cB, cC, cD, cE, cF, cG, o, X, a6 int32
	var aw, ax, ay, cH, cI, cJ, cK, cL, cM, cN, k, cO, Y, cP, a7, a8 int32
	var a9, az, cQ, ba, aA, cR, cS, cT, cU, cV, aB, cW, cX, cY, L, bb int32
	var bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, be, c7, Z, aa, c8, bf int32
	var aC, c9, da, p, db, aD, bg, dc, bh, bi, dd, de, df, dg, dh, di int32
	var aE, dj, dk, dl, bj, dm, aF, dn, N, ab, do, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, h, bx, D, ac, c, by, dp, aG int32
	var dq, O, P, bz, bA, aH, l, d, e, bB, bC, bD, bE, bF, E, bG int32
	var bH, bI, bJ, bK, bL, F, G, H, I, aI, ad, ae, f, dr, aJ, ds int32
	var dt, du, dv, dw, aK, dx, dy, dz, Q, bM, bN, dA, dB, dC, dD, dE int32
	var dF, dG, bO, dH, bP, dI, af, ag, dJ, bQ, aL, dK, dL, q, dM, aM int32
	var bR, dN, bS, bT, dO, dP, dQ, dR, dS, dT, aN, dU, dV, dW, bU, bV int32
	var dX, R, dY, ah, dZ, d0, aO, d1, d2, d3, d4, d5, aP, d6, d7, d8 int32
	var S, bW, bX, d9, ea, eb, ec, ed, ee, ef, bY, eg, bZ, eh, ai, aj int32
	var ei, b0, aQ, ej, ek, r, el, aR, b1, em, b2, b3, en, eo, ep, eq int32
	var er, es, aS, et, eu, ev, b4, ew, b5, b6, ak, ex, T, ey, ez, eA int32
	var g, eB, eC, al, b7, am, an, eD, aT, eE, eF, eG, eH, eI, aU, eJ int32
	var eK, eL, U, b8, b9, eM, eN, eO, eP, eQ, eR, eS, ca, eT, cb, eU int32
	var ao, ap, eV, cc, aV, eW, eX, s, eY, aW, cd, eZ, ce, cf, e0, e1 int32
	var e2, e3, e4, e5, aX, e6, e7, e8, cg, e9, aq, fa, fb, fc, aY, fd int32
	var n, t, i, j, fe, ch, aZ, ci, ar, ff, as, cj, ck, cl, a0, at int32
	var fg, a1, fh, fi, fj, fk, fl, a2, fm, fn, fo, V, cm, cn, fp, fq int32
	var fr, fs, ft, fu, fv, co, fw, cp, fx, au, av, fy, cq, a3, fz, fA int32
	var u, fB, a4, cr, fC, cs, ct, fD, fE, fF, fG, fH, fI, a5, fJ, fK int32
	var fL, cu, fM, cv, fN, W, fO, v, w, x, y, z, A, B, fP, fQ int32
	var fR, fS, fT, fU, J, fV, fW, fX int32
	K = 0
	cw = m.G1
	if cw == 2 {
		goto k
	}
	o = l0
	X = l1
	a6 = K
	aw = K
	ax = K
	ay = K
l:
	cH = m.G1
	if cH == 2 {
		goto m
	}
	k = K
n:
	cO = m.G1
	if cO != 0 {
		goto o
	}
	Y = 3
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	az = X
r:
	cQ = m.G1
	ba = 0
	if base.B2i32(cQ == ba)|base.B2i32(k == ba) != 0 {
		goto s
	}
	aF = o
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	N = aF
	ab = az
v:
	do = m.G1
	if do == 0 {
		goto w
	}
	bs = N
	bt = ab
	bu = Y
	bv = aw
	bw = ax
	h = ay
x:
	bx = bs
	D = bt
	ac = bu
	c = bv
	by = bw
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp != 0 {
		goto z
	}
	aG = base.B2i32(D&1 == 0)
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	aI = aG
	ad = D
	ae = ac
	f = by
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	R = ae
E:
	dY = m.G1
	if dY != 0 {
		goto F
	}
	ah = base.B2i32(f+1073741824 < 0)
G:
	dZ = m.G1
	if ah|dZ != 0 {
		goto H
	}
	b6 = 1
	ak = f<<(uint(b6)%32) | b6
I:
	ex = m.G1
	if ex != 0 {
		goto J
	}
	T = 0
K:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	g = R
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	am = ak
	an = T
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
	aq = am
Q:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	aY = g
S:
	fd = m.G1
	if fd == 0 {
		W = aY
		goto d
	}
	n = aq
	t = an
	i = aY
	j = f
b:
	fe = m.G1
	if fe == 0 {
		goto T
	}
	ci = t
	ar = c
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	a0 = n
	at = i
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 6) != 0 {
		goto X
	}
	cv = a0
Y:
	fN = m.G1
	if fN == 0 {
		goto Z
	}
	W = at
d:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = cB
	X = cG
	a6 = cC
	aw = cD
	ax = cE
	ay = cF
	goto l
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = B
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = A
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	m.StepsLeft = b
	return 0
m:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	k = cN
	goto n
o:
	Y = a6
	goto p
q:
	switch X {
	case 0:
		W = Y
		goto d
	case 1:
	default:
		N = o
		ab = X
		goto v
	}
	a7 = 0
	a8 = base.B2i32(o+1073741824 < a7)
	if a8 != a7 {
		az = a8
		goto r
	}
	a9 = 1
	m.StepsLeft = b
	return o<<(uint(a9)%32) | a9
s:
	aA = 0
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	L = o
	bb = aA
	bc = aA
ac:
	cZ = m.G1
	if cZ == 2 {
		goto ad
	}
	bd = aA
ae:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
	Z = bb
	aa = bc
ag:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(bd == bf) != 0 {
		goto ah
	}
	p = Z
ai:
	db = m.G1
	if db == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dm = m.G1
	if dm == 1 {
		v = o
		w = az
		x = Y
		y = aw
		z = ax
		A = ay
		B = 0
		goto a
	}
	aF = bj
	goto t
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	cX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = cW
	bb = cX
	bc = cY
	goto ac
ak:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aa
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	bj = 0
	goto e
ad:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto ae
af:
	be = L >> 31
	c7 = *(*int32)(unsafe.Add(a, _consts[60]))
	Z = c7
	aa = be ^ L - be
	goto ag
ah:
	aC = 1
	m.StepsLeft = b - 1
	c9 = Fn1604(m, Z, aC, aC)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aC {
		goto ak
	}
	p = c9
	goto ai
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD&16384 != 0 {
		goto al
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aa
	bh = aD
	bi = 1
am:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bi
	if L < 0 {
		goto an
	}
ao:
	bj = p
	goto e
al:
	bg = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	bh = bg
	bi = aa
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = bh & -8193
	goto ao
u:
	m.StepsLeft = b
	return aF
w:
	bk = N >> 31
	bl = bk ^ N - bk
	bm = 1
	bn = ab & bm
	if bn != 0 {
		goto ap
	}
	bo = bm
aq:
	bp = 0
	bq = base.B2i32(bp <= N)
	br = base.B2i32(bn == bp)
	bs = bq
	bt = ab & -2
	bu = bl
	bv = bo
	bw = br
	h = bq | br
	goto x
ap:
	bo = bl
	goto aq
z:
	aG = bx
	goto A
B:
	if aG == 0 {
		goto ar
	}
	O = D
	P = ac
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(uint32(P+32768) <= 65535)
	if bz == 0 {
		goto at
	}
	bA = P * P
	aH = int32(uint32(O) >> 1)
	if O&2 == 0 {
		O = aH
		P = bA
		goto as
	}
	l = aH
	d = bA
	e = aH
au:
	bB = d + 1
	switch bB {
	case 0:
		goto av
	case 1:
		n = bB
		t = l
		i = d
		j = e
		goto b
	default:
	}
	if 0 < d {
		goto aw
	}
	bF = 0
	E = bF - d
	if bF < c {
		goto ax
	}
	bI = base.I32_div_u_s(int32(1073741823), E)
	bJ = base.B2i32(c < 0-bI)
	if c < 0-bI {
		F = bJ
		G = E
		H = d
		I = e
		goto c
	}
	n = bJ
	t = E
	i = d
	j = e
	goto b
c:
	aI = F
	ad = G
	ae = H
	f = I
	goto C
ar:
	l = D
	d = ac
	e = D
	goto au
at:
	F = bz
	G = O
	H = P
	I = O
	goto c
av:
	bC = base.B2i32(-1073741823 <= c)
	if -1073741823 <= c {
		n = bC
		t = l
		i = d
		j = e
		goto b
	}
	F = bC
	G = l
	H = -1
	I = e
	goto c
ay:
	bK = base.I32_div_u_s(int32(1073741824), d)
	bL = base.B2i32(0-bK <= c)
	if 0-bK <= c {
		n = bL
		t = l
		i = d
		j = e
		goto b
	}
	F = bL
	G = l
	H = d
	I = e
	goto c
aw:
	if c <= 0 {
		goto ay
	}
	bD = base.I32_div_u_s(int32(1073741823), d)
	bE = base.B2i32(uint32(c) <= uint32(bD))
	if uint32(c) <= uint32(bD) {
		n = bE
		t = l
		i = d
		j = e
		goto b
	}
	F = bE
	G = l
	H = d
	I = e
	goto c
ax:
	bG = base.I32_div_u_s(int32(1073741824), E)
	bH = base.B2i32(uint32(c) <= uint32(bG))
	if uint32(c) <= uint32(bG) {
		n = bH
		t = E
		i = d
		j = e
		goto b
	}
	F = bH
	G = E
	H = d
	I = e
	goto c
D:
	aJ = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	Q = ae
	bM = aJ
	bN = aJ
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	bO = aJ
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	af = bM
	ag = bN
aE:
	dJ = m.G1
	bQ = 0
	if base.B2i32(dJ == bQ)|base.B2i32(bO == bQ) != 0 {
		goto aF
	}
	q = af
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = 1
	dX = m.G1
	if dX == bV {
		v = aI
		w = ad
		x = ae
		y = c
		z = f
		A = h
		B = bV
		goto a
	}
	R = bU
	goto E
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aK)))
	dy = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	Q = dx
	bM = dy
	bN = dz
	goto aA
aI:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Q
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = ag
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	bU = 0
	goto f
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bO = dG
	goto aC
aD:
	bP = Q >> 31
	dI = *(*int32)(unsafe.Add(a, _consts[60]))
	af = dI
	ag = bP ^ Q - bP
	goto aE
aF:
	aL = 1
	m.StepsLeft = b - 1
	dK = Fn1604(m, af, aL, aL)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aL {
		goto aI
	}
	q = dK
	goto aG
aH:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM&16384 != 0 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ag
	bS = aM
	bT = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bT
	if Q < 0 {
		goto aL
	}
aM:
	bU = q
	goto f
aJ:
	bR = aM&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	bS = bR
	bT = ag
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(q))) = bS & -8193
	goto aM
F:
	ah = aI
	goto G
H:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(k == 2) != 0 {
		goto aN
	}
	b5 = ah
aO:
	ak = b5
	goto I
aN:
	aO = 0
	d1 = m.G1
	if d1 == 2 {
		goto aP
	}
	S = f
	bW = aO
	bX = aO
aQ:
	d9 = m.G1
	if d9 == 2 {
		goto aR
	}
	bY = aO
aS:
	eg = m.G1
	if eg == 0 {
		goto aT
	}
	ai = bW
	aj = bX
aU:
	ei = m.G1
	b0 = 0
	if base.B2i32(ei == b0)|base.B2i32(bY == b0) != 0 {
		goto aV
	}
	r = ai
aW:
	el = m.G1
	if el == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ew = m.G1
	if ew == 1 {
		v = ah
		w = ad
		x = R
		y = c
		z = f
		A = h
		B = 2
		goto a
	}
	b5 = b4
	goto aO
aP:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 12
	d5 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	S = d6
	bW = d7
	bX = d8
	goto aQ
aY:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = S
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aj
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	b4 = 0
	goto g
aR:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bY = ef
	goto aS
aT:
	bZ = S >> 31
	eh = *(*int32)(unsafe.Add(a, _consts[60]))
	ai = eh
	aj = bZ ^ S - bZ
	goto aU
aV:
	aQ = 1
	m.StepsLeft = b - 1
	ej = Fn1604(m, ai, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == aQ {
		goto aY
	}
	r = ej
	goto aW
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if aR&16384 != 0 {
		goto aZ
	}
	em = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aj
	b2 = aR
	b3 = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = b3
	if S < 0 {
		goto a1
	}
a2:
	b4 = r
	goto g
aZ:
	b1 = aR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	b2 = b1
	b3 = aj
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(r))) = b2 & -8193
	goto a2
J:
	T = ad
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn1679(m, R, ak)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		v = ak
		w = T
		x = R
		y = c
		z = f
		A = h
		B = 3
		goto a
	}
	g = ez
	goto M
N:
	if g == 0 {
		al = T
		goto h
	}
	if g&3 != 0 {
		al = T
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	al = base.B2i32(eC&31 == 4)
h:
	if al != 0 {
		W = g
		goto d
	}
	if c == 1 {
		W = g
		goto d
	}
	if h != 0 {
		goto a3
	}
	b7 = 0 - c
a4:
	am = b7
	an = al
	goto O
a3:
	b7 = c
	goto a4
P:
	aT = 0
	eE = m.G1
	if eE == 2 {
		goto a5
	}
	U = am
	b8 = aT
	b9 = aT
a6:
	eM = m.G1
	if eM == 2 {
		goto a7
	}
	ca = aT
a8:
	eT = m.G1
	if eT == 0 {
		goto a9
	}
	ao = b8
	ap = b9
ba:
	eV = m.G1
	cc = 0
	if base.B2i32(eV == cc)|base.B2i32(ca == cc) != 0 {
		goto bb
	}
	s = ao
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e9 = m.G1
	if e9 == 1 {
		v = am
		w = an
		x = g
		y = c
		z = f
		A = h
		B = 4
		goto a
	}
	aq = cg
	goto Q
a5:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 12
	eI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	eK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	U = eJ
	b8 = eK
	b9 = eL
	goto a6
be:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ap
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	cg = 0
	goto i
a7:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ca = eS
	goto a8
a9:
	cb = U >> 31
	eU = *(*int32)(unsafe.Add(a, _consts[60]))
	ao = eU
	ap = cb ^ U - cb
	goto ba
bb:
	aV = 1
	m.StepsLeft = b - 1
	eW = Fn1604(m, ao, aV, aV)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == aV {
		goto be
	}
	s = eW
	goto bc
bd:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if aW&16384 != 0 {
		goto bf
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ap
	ce = aW
	cf = 1
bg:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = cf
	if U < 0 {
		goto bh
	}
bi:
	cg = s
	goto i
bf:
	cd = aW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	ce = cd
	cf = ap
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(s))) = ce & -8193
	goto bi
R:
	m.StepsLeft = b - 1
	fb = Fn1665(m, aq, g)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		v = aq
		w = an
		x = g
		y = c
		z = f
		A = h
		B = 5
		goto a
	}
	aY = fb
	goto S
T:
	ch = i * c
	aZ = j - 1
	if aZ != 0 {
		bx = n
		D = aZ
		ac = i
		c = ch
		by = j
		goto y
	}
	ci = aZ
	ar = ch
	goto U
V:
	if h != 0 {
		goto bj
	}
	as = 0 - ar
bk:
	cj = 0
	ck = base.B2i32(as+1073741824 < cj)
	if ck == cj {
		goto bl
	}
	a0 = ck
	at = as
	goto W
bj:
	as = ar
	goto bk
bl:
	cl = 1
	m.StepsLeft = b
	return as<<(uint(cl)%32) | cl
X:
	a1 = 0
	fh = m.G1
	if fh == 2 {
		goto bm
	}
	V = at
	cm = a1
	cn = a1
bn:
	fp = m.G1
	if fp == 2 {
		goto bo
	}
	co = a1
bp:
	fw = m.G1
	if fw == 0 {
		goto bq
	}
	au = cm
	av = cn
br:
	fy = m.G1
	cq = 0
	if base.B2i32(fy == cq)|base.B2i32(co == cq) != 0 {
		goto bs
	}
	u = au
bt:
	fB = m.G1
	if fB == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fM = m.G1
	if fM == 1 {
		v = a0
		w = ci
		x = at
		y = ar
		z = j
		A = h
		B = 6
		goto a
	}
	cv = cu
	goto Y
bm:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	fn = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	V = fm
	cm = fn
	cn = fo
	goto bn
bv:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = av
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	cu = 0
	goto j
bo:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	co = fv
	goto bp
bq:
	cp = V >> 31
	fx = *(*int32)(unsafe.Add(a, _consts[60]))
	au = fx
	av = cp ^ V - cp
	goto br
bs:
	a3 = 1
	m.StepsLeft = b - 1
	fz = Fn1604(m, au, a3, a3)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == a3 {
		goto bv
	}
	u = fz
	goto bt
bu:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a4&16384 != 0 {
		goto bw
	}
	fC = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = av
	cs = a4
	ct = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ct
	if V < 0 {
		goto by
	}
bz:
	cu = u
	goto j
bw:
	cr = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	cs = cr
	ct = av
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(u))) = cs & -8193
	goto bz
Z:
	m.StepsLeft = b
	return cv
aa:
	m.StepsLeft = b
	return W
}
func Fn4689(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bj, bk, bl, bm, bn, u, bo, bp, bq, br, bs, bt, h, S, aL int32
	var aM, au, av, bu, bv, bw, bx, by, bz, bA, F, bB, aN, aw, T, bC int32
	var aO, d, e, aP, aQ, aR, bD, aS, aT, g, b, f, bE, aU, p, bF int32
	var bG, bH, aV, U, v, w, G, V, H, W, X, bI, aW, bJ, bK, ax int32
	var Y, aX, ay, bL, q, Z, aY, aZ, bM, az, x, aa, bN, bO, I, ab int32
	var ac, bP, a0, bQ, bR, aA, ad, a1, aB, bS, ae, r, a2, aC, bT, bU int32
	var aD, bV, aE, y, af, ag, bW, ah, aF, aG, aH, bX, bY, ai, s, J int32
	var K, bZ, b0, a3, aI, a4, a5, a6, b1, a7, a8, a9, l, n, i, k int32
	var o, b2, aj, b3, ba, bb, z, t, A, B, C, b4, bc, L, N, O int32
	var P, Q, R, b5, ak, al, aJ, bd, be, bf, b6, b7, aK, b8, b9, ca int32
	var j, cb, cc, bg, bh, am, cd, an, ao, ap, aq, ar, as, at, ce, cf int32
	var cg, ch, ci, cj, D, ck, cl, cm int32
	var bi, cn, co int64
	E = 0
	bj = m.G1
	if bj == 2 {
		goto h
	}
	h = l0
	S = l1
	aL = E
	aM = E
	au = E
	av = E
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	F = E
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	aw = aL
	T = aM
m:
	bC = m.G1
	if T != 0 {
		goto n
	}
	aO = 1
o:
	if aO != 0 {
		goto p
	}
	ak = h
	al = S
	aJ = aw
	bd = T
	be = au
	bf = av
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aK = bd
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 3) != 0 {
		goto t
	}
	j = aJ
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	am = al
e:
	cd = m.G1
	if cd == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	br = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	h = bo
	S = bp
	aL = bq
	aM = br
	au = bt
	av = bs
	goto i
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = at
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ar
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	m.StepsLeft = c
	return
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	F = bA
	goto k
l:
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = aN
	T = base.B2i32(aN == 0)
	goto m
n:
	aO = bC
	goto o
p:
	d = S
	e = aw
	aP = T
	aQ = au
	aR = av
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = m.G1
	if bD == 0 {
		goto z
	}
	g = aP
	b = aQ
	f = aR
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	V = d
	H = e
	W = g
	X = f
C:
	bI = m.G1
	aW = 0
	if base.B2i32(bI == aW)|base.B2i32(F == aW) != 0 {
		goto D
	}
E:
	bK = m.G1
	if bK == 0 {
		l = V
		n = H
		i = W
		k = b
		o = X
		goto a
	}
	ax = V
	Y = H
	aX = W
	ay = X
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	q = ax
	Z = Y
	aY = aX
	aZ = ay
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	I = Z
	ab = aY
	ac = aZ
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		l = q
		n = I
		i = ab
		k = b
		o = ac
		goto a
	}
	aA = q
	ad = I
	a1 = ab
	aB = ac
M:
	bS = m.G1
	if bS == 0 {
		goto N
	}
	ae = aA
	r = ad
	a2 = a1
	aC = aB
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	aD = a2
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	ah = r
	aF = aD
	aG = b
	aH = aC
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(F == 2) != 0 {
		goto T
	}
U:
	ai = ah
	s = aF
	J = aG
	K = aH
f:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	a3 = ae
	aI = ai
	a4 = s
	a5 = J
	a6 = K
W:
	b1 = m.G1
	if b1 == 0 {
		goto X
	}
	a8 = a3
	a9 = a4
Y:
	l = a8
	n = aI
	i = a9
	k = a5
	o = a6
a:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	ba = l
	bb = n
aa:
	z = ba
	t = bb
	A = i
	B = k
	C = o
c:
	b4 = m.G1
	if t != 0 {
		goto ab
	}
	bc = 1
ac:
	if bc == 0 {
		d = z
		e = t
		aP = A
		aQ = B
		aR = C
		goto y
	}
	L = h
	N = z
	O = t
	P = A
	Q = B
	R = C
d:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
	ak = L
	al = N
	aJ = O
	bd = P
	be = Q
	bf = R
	goto q
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = int32(uint32(aS)>>8) & 127
	g = aT
	b = aS & 128
	f = aT - 1
	goto A
B:
	switch f {
	case 0:
		a3 = d
		aI = e
		a4 = g
		a5 = b
		a6 = f
		goto W
	case 1, 2:
		goto ae
	case 3:
		ax = d
		Y = e
		aX = g
		ay = f
		goto F
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 19:
		L = h
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	case 6:
		q = d
		Z = e
		aY = g
		aZ = f
		goto H
	case 17:
		goto af
	case 18:
		ae = d
		r = e
		a2 = g
		aC = f
		goto O
	case 20:
		aA = d
		ad = e
		a1 = g
		aB = f
		goto M
	default:
	}
	aU = base.B2i32(g != 95)
	if g != 95 {
		L = aU
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	}
	if b != 0 {
		L = aU
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	}
	am = d
	goto e
ae:
	U = e + 32
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	w = e + 28
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G == 0 {
		goto ag
	}
	if v == 0 {
		goto ah
	}
	V = v
	H = w
	W = U
	X = G
	goto C
af:
	p = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	bF = base.B2i32(b == 0)
	if b == 0 {
		z = d
		t = p
		A = bF
		B = b
		C = f
		goto c
	}
	bG = base.B2i32(p == 0)
	if p == 0 {
		z = d
		t = p
		A = bG
		B = b
		C = f
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = bH | 128
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	z = d
	t = p
	A = aV
	B = b
	C = f
	goto c
ag:
	if v != 0 {
		l = v
		n = w
		i = U
		k = b
		o = G
		goto a
	}
	L = h
	N = v
	O = w
	P = U
	Q = b
	R = G
	goto d
ah:
	l = v
	n = w
	i = w
	k = b
	o = G
	goto a
D:
	m.StepsLeft = c - 1
	Fn4689(m, h, H)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		an = h
		ao = V
		ap = H
		aq = W
		ar = b
		as = X
		at = 0
		goto b
	}
	goto E
G:
	l = ax
	n = Y
	i = Y + 28
	k = b
	o = ay
	goto a
I:
	az = Z + 32
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = Z + 28
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bN == 0 {
		goto ai
	}
	if x == 0 {
		goto aj
	}
	I = aa
	ab = az
	ac = x
	goto J
ai:
	bO = base.B2i32(x == 0)
	if x == 0 {
		am = q
		goto e
	}
	l = q
	n = bO
	i = az
	k = b
	o = x
	goto a
aj:
	l = q
	n = aa
	i = aa
	k = b
	o = x
	goto a
K:
	m.StepsLeft = c - 1
	Fn4689(m, h, I)
	a = m.M
	c = m.StepsLeft
	a0 = 1
	bQ = m.G1
	if bQ == a0 {
		an = h
		ao = q
		ap = I
		aq = ab
		ar = b
		as = ac
		at = a0
		goto b
	}
	goto L
N:
	l = aA
	n = ad
	i = ad + 24
	k = b
	o = aB
	goto a
P:
	bU = *(*int32)(unsafe.Add(a, uint32(r+32)))
	aD = base.B2i32(bU == 0)
	goto Q
R:
	if aD == 0 {
		goto ak
	}
	aE = r + 28
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = r + 24
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto al
	}
	if y == 0 {
		goto am
	}
	ah = af
	aF = aE
	aG = y
	aH = ag
	goto S
ak:
	ai = r
	s = r + 28
	J = b
	K = aC
	goto f
al:
	bW = base.B2i32(y == 0)
	if y == 0 {
		am = ae
		goto e
	}
	ai = bW
	s = aE
	J = y
	K = ag
	goto f
am:
	ai = af
	s = af
	J = y
	K = ag
	goto f
T:
	m.StepsLeft = c - 1
	Fn4689(m, h, ah)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		an = h
		ao = ae
		ap = ah
		aq = aF
		ar = aG
		as = aH
		at = 2
		goto b
	}
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	z = s
	t = b0
	A = s
	B = J
	C = K
	goto c
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	a8 = a7
	a9 = a7 + 24
	goto Y
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto g
	}
	if aj == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = b3 | 128
g:
	ba = i
	bb = aj
	goto aa
ab:
	bc = b4
	goto ac
ad:
	m.StepsLeft = c
	return
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak+204)))
	aK = b7
	goto s
t:
	m.StepsLeft = c - 1
	b9 = Fn4221(m, aK, 95, 24)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		an = ak
		ao = al
		ap = aJ
		aq = aK
		ar = be
		as = bf
		at = 3
		goto b
	}
	j = b9
	goto u
v:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bi
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 24320
	cn = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cn
	co = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = co
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cc & 32767
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	bg = ak + 208
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bh
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh + 1
	m.StepsLeft = c
	return
w:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto x
}
func Fn4788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, by, bz, c, g int32
	var U, V, l, W, X, bA, bB, bC, bD, bE, bF, bG, n, bH, bI, Y int32
	var Z, E, aa, ab, bJ, F, bK, ac, h, o, d, r, ad, bL, bM, ae int32
	var bN, bO, af, bP, s, t, bQ, bR, u, bS, ag, bT, bU, bV, bW, bX int32
	var ah, bY, bZ, v, G, b0, b1, b2, b3, b4, b5, b6, b7, ai, b8, b9 int32
	var aj, ca, cb, cc, cd, ce, cf, cg, ak, ch, ci, cj, al, ck, am, an int32
	var i, cl, ao, ap, cm, cn, H, I, co, aq, ar, J, cp, p, cq, as int32
	var at, au, cr, av, aw, ax, cs, ay, az, aA, ct, aB, aC, K, aD, L int32
	var N, aE, cu, aF, cv, aG, aH, aI, aJ, aK, aL, cw, cx, q, cy, aM int32
	var aN, aO, cz, aP, aQ, aR, cA, aS, aT, aU, cB, aV, aW, O, P, cC int32
	var cD, w, cE, cF, cG, cH, cI, cJ, cK, cL, x, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, aX, cU, cV, aY, cW, cX, cY, cZ, c0, c1, aZ, c2, c3 int32
	var c4, c5, c6, a0, a1, c7, Q, c8, a2, a3, a4, R, S, c9, da, y int32
	var db, dc, dd, de, df, dg, dh, di, z, dj, dk, dl, dm, dn, do, dp int32
	var dq, a5, dr, ds, a6, dt, du, dv, dw, dx, dy, a7, dz, dA, dB, dC int32
	var dD, a8, dE, T, dF, a9, ba, bb, bc, bd, dG, dH, dI, dJ, dK, be int32
	var dL, bf, bg, bh, dM, bi, bj, bk, e, dN, dO, dP, bl, bm, bn, A int32
	var B, C, D, dQ, dR, dS, dT, dU, dV, k, dW, dX, dY int32
	f = 0
	bo = m.G1
	if bo == 2 {
		goto f
	}
	c = l0
	g = l1
	U = f
	V = f
	l = f
	W = f
	X = f
g:
	bA = m.G1
	if bA == 2 {
		goto h
	}
	n = f
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	ac = f
	h = U
	o = V
	d = W
	r = X
	ad = f
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	ae = ac
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	s = h
	t = l
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	u = s
q:
	bS = m.G1
	ag = 0
	if base.B2i32(bS == ag)|base.B2i32(n == ag) != 0 {
		goto r
	}
	am = t
s:
	an = u
	i = am
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	aK = an
	aL = i
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	O = aK
	P = aL
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	w = g
z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	Q = w
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	a4 = Q
	R = O
	S = P
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	y = a4
F:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	T = y
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	bb = T
	bc = R
	bd = S
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
L:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	bk = c
R:
	e = bk
a:
	dN = m.G1
	if dN == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	by = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c = bt
	g = bu
	U = bv
	V = bz
	l = bx
	W = bw
	X = by
	goto g
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = D
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 28
	m.StepsLeft = b
	return 0
h:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	n = bG
	goto i
j:
	bI = m.G0
	Y = 16
	Z = bI - Y
	m.G0 = Z
	E = g + 20
	aa = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	ab = aa & 1
	if ab == 0 {
		goto T
	}
	F = E
U:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ac = aa
	h = E
	o = Z
	d = F
	r = bK
	ad = ab
	goto k
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	F = bJ
	goto U
l:
	switch r {
	case 0:
	case 1:
		goto P
	case 2:
		O = h
		P = l
		goto x
	case 3:
		a4 = g
		R = h
		S = l
		goto D
	default:
		bb = g
		bc = h
		bd = l
		goto J
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ae = base.B2i32(bM&8 == 0)
	goto m
n:
	if ae != 0 {
		aK = h
		aL = l
		goto v
	}
	if ad != 0 {
		goto V
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bO
W:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	s = base.B2i32(bP&8 == 0)
	t = 2
	goto o
V:
	af = h
	goto W
p:
	if s != 0 {
		an = s
		i = t
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, _consts[63]))
	u = bR
	goto q
r:
	bT = m.G1
	if bT == 2 {
		goto X
	}
	v = g
	G = u
Y:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto Z
	}
	ai = 0
aa:
	if base.B2i32(b0 == 0)|base.B2i32(ai == 0) != 0 {
		goto ab
	}
	aj = v
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		A = g
		B = u
		C = t
		D = 0
		goto b
	}
	am = al
	goto s
X:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	v = bY
	G = bZ
	goto Y
ae:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = v
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = G
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	al = 0
	goto c
Z:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ai = b7
	goto aa
ab:
	m.StepsLeft = b - 1
	b8 = Fn6838(m, v, G, 2)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ae
	}
	aj = b8
	goto ac
ad:
	al = aj
	goto c
u:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = ao & 8192
	if ap != 0 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cn = *(*int32)(unsafe.Add(a, uint32(i+20)))
	H = cm
	I = cn
ag:
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	aq = c + co
	ar = int32(uint32(aq*-862048943)>>15) | aq*1520566272 ^ c
	J = int32(uint32(ar*461845907)>>21) | ar*967612416
	cp = *(*int32)(unsafe.Add(a, uint32(I+8)))
	p = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	if p != 0 {
		goto ah
	}
	K = J
ai:
	if H < 4 {
		e = K
		goto a
	}
	aD = 12
	L = K
	N = aD
	aE = H - 3
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != 0 {
		goto ak
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aF = cu
al:
	cv = *(*int32)(unsafe.Add(a, uint32(aF+N)))
	aG = L + cv
	aH = int32(uint32(aG*-862048943)>>15) | aG*1520566272 ^ L
	aI = int32(uint32(aH*461845907)>>21) | aH*967612416
	aJ = aE - 1
	if aJ != 0 {
		L = aI
		N = N + 4
		aE = aJ
		goto aj
	}
	e = aI
	goto a
af:
	H = int32(uint32(ao)>>15) & 127
	I = i + 12
	goto ag
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(p+44)))
	as = J + cq
	at = int32(uint32(as*-862048943)>>15) | as*1520566272 ^ J
	au = int32(uint32(at*461845907)>>21) | at*967612416
	cr = *(*int32)(unsafe.Add(a, uint32(p+48)))
	av = au + cr
	aw = int32(uint32(av*-862048943)>>15) | av*1520566272 ^ au
	ax = int32(uint32(aw*461845907)>>21) | aw*967612416
	cs = *(*int32)(unsafe.Add(a, uint32(p+52)))
	ay = ax + cs
	az = int32(uint32(ay*-862048943)>>15) | ay*1520566272 ^ ax
	aA = int32(uint32(az*461845907)>>21) | az*967612416
	ct = *(*int32)(unsafe.Add(a, uint32(p+56)))
	aB = aA + ct
	aC = int32(uint32(aB*-862048943)>>15) | aB*1520566272 ^ aA
	K = int32(uint32(aC*461845907)>>21) | aC*967612416
	goto ai
ak:
	aF = i + aD
	goto al
w:
	cx = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	if q == 0 {
		e = c
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q+44)))
	aM = c + cy
	aN = int32(uint32(aM*-862048943)>>15) | aM*1520566272 ^ c
	aO = int32(uint32(aN*461845907)>>21) | aN*967612416
	cz = *(*int32)(unsafe.Add(a, uint32(q+48)))
	aP = aO + cz
	aQ = int32(uint32(aP*-862048943)>>15) | aP*1520566272 ^ aO
	aR = int32(uint32(aQ*461845907)>>21) | aQ*967612416
	cA = *(*int32)(unsafe.Add(a, uint32(q+52)))
	aS = aR + cA
	aT = int32(uint32(aS*-862048943)>>15) | aS*1520566272 ^ aR
	aU = int32(uint32(aT*461845907)>>21) | aT*967612416
	cB = *(*int32)(unsafe.Add(a, uint32(q+56)))
	aV = aU + cB
	aW = int32(uint32(aV*-862048943)>>15) | aV*1520566272 ^ aU
	e = int32(uint32(aW*461845907)>>21) | aW*967612416
	goto a
y:
	cD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	w = cD
	goto z
A:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	x = w
an:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto ao
	}
	aX = 0
ap:
	if base.B2i32(cM == 0)|base.B2i32(aX == 0) != 0 {
		goto aq
	}
	aY = x
ar:
	cW = m.G1
	if cW == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = 1
	c7 = m.G1
	if c7 == a1 {
		A = w
		B = O
		C = P
		D = a1
		goto b
	}
	Q = a0
	goto B
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	x = cL
	goto an
at:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aZ
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = x
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + aZ
	a0 = 0
	goto d
ao:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aX = cT
	goto ap
aq:
	m.StepsLeft = b - 1
	cU = Fn3077(m, x, 1924)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto at
	}
	aY = cU
	goto ar
as:
	a0 = aY
	goto d
C:
	a2 = c + Q
	a3 = int32(uint32(a2*-862048943)>>15) | a2*1520566272 ^ c
	e = int32(uint32(a3*461845907)>>21) | a3*967612416
	goto a
E:
	da = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = da
	goto F
G:
	dc = m.G1
	if dc == 2 {
		goto au
	}
	z = y
av:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aw
	}
	a5 = 0
ax:
	if base.B2i32(dj == 0)|base.B2i32(a5 == 0) != 0 {
		goto ay
	}
	a6 = z
az:
	dt = m.G1
	if dt == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dE = m.G1
	if dE == 1 {
		A = y
		B = R
		C = S
		D = 2
		goto b
	}
	T = a8
	goto H
au:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	z = di
	goto av
aB:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + a7
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = z
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + a7
	a8 = 0
	goto e
aw:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a5 = dq
	goto ax
ay:
	m.StepsLeft = b - 1
	dr = Fn3077(m, z, 1924)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aB
	}
	a6 = dr
	goto az
aA:
	a8 = a6
	goto e
I:
	a9 = c + T
	ba = int32(uint32(a9*-862048943)>>15) | a9*1520566272 ^ c
	e = int32(uint32(ba*461845907)>>21) | ba*967612416
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	goto L
M:
	m.StepsLeft = b - 1
	Fn2365(m, 16883675, o)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		A = bb
		B = bc
		C = bd
		D = 3
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	be = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(be+8)))
	bf = c + dL
	bg = int32(uint32(bf*-862048943)>>15) | bf*1520566272 ^ c
	bh = int32(uint32(bg*461845907)>>21) | bg*967612416
	dM = *(*int32)(unsafe.Add(a, uint32(be+12)))
	bi = bh + dM
	bj = int32(uint32(bi*-862048943)>>15) | bi*1520566272 ^ bh
	bk = int32(uint32(bj*461845907)>>21) | bj*967612416
	goto R
S:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dO == 0 {
		goto aC
	}
	bn = e
aD:
	m.G0 = o + 16
	m.StepsLeft = b
	return bn
aC:
	dP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bl = e + dP
	bm = int32(uint32(bl*-862048943)>>15) | bl*1520566272 ^ e
	bn = int32(uint32(bm*461845907)>>21) | bm*967612416
	goto aD
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bP, bQ, bR, bS, bT, c, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, p, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, b8, b9, ca, cb, cc, cd, ce, S, cf, aP, aQ, cg, aR int32
	var aS, y, T, U, aT, h, z, aU, V, aV, W, aW, aX, aY, ch, aZ int32
	var X, a0, a1, a2, a3, Y, A, j, B, n, q, ci, cj, a4, a5, a6 int32
	var a7, C, D, i, k, f, r, a8, ck, cl, E, cm, cn, Z, co, a9 int32
	var cp, aa, ab, ba, bb, cq, cr, o, bc, cs, ct, bd, be, cu, s, cv int32
	var cw, bf, cx, ac, ad, F, ae, G, af, H, cy, bg, ag, cz, cA, cB int32
	var cC, cD, ah, cE, cF, cG, ai, g, bh, cH, cI, cJ, cK, cL, cM, cN int32
	var aj, cO, bi, bj, I, cP, J, cQ, bk, bl, ak, cR, bm, cS, cT, bn int32
	var al, K, cU, L, am, cV, cW, an, ao, cX, cY, bo, cZ, bp, c0, bq int32
	var br, bs, bt, c1, c2, c3, c4, c5, c6, ap, c7, c8, c9, N, da, l int32
	var db, O, dc, aq, ar, dd, bu, de, as, df, dg, bv, bw, t, u, v int32
	var w, x, dh, di, bx, dj, by, at, au, bz, av, aw, dk, bA, ax, bB int32
	var bC, bD, bE, P, Q, bF, bG, bH, dl, dm, bI, dn, bJ, do, dp, ay int32
	var az, dq, bK, bL, aA, dr, bM, bN, bO, ds, dt, du, dv, dw, dx, d int32
	var dy, dz, dA int32
	var R, aB int64
	e = 0
	bP = m.G1
	if bP == 2 {
		goto k
	}
	p = l0
	aC = l1
	aD = l2
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	aN = e
	aO = e
l:
	b8 = m.G1
	if b8 == 2 {
		goto m
	}
	S = e
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
	aR = aE
	aS = aF
	y = aK
p:
	T = aC
	U = aD
	aT = aR
	h = aS
	z = aG
	aU = aH
	V = aI
	aV = aJ
	W = aL
	aW = aM
	aX = aN
	aY = aO
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = m.G1
	if ch == 0 {
		goto r
	}
	Y = aT
	A = aU
	j = aV
	B = aW
	n = aX
	q = aY
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	a5 = Y
	a6 = z
	a7 = V
u:
	C = T
	D = U
	i = a5
	k = a6
	f = A
	r = a7
	a8 = W
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = m.G1
	if ck == 0 {
		goto w
	}
	E = a8
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	Z = C
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	F = Z
	ae = D
	G = i
	af = f
	H = r
B:
	cy = m.G1
	bg = 0
	if base.B2i32(cy == bg)|base.B2i32(S == bg) != 0 {
		goto C
	}
	l = G
D:
	db = m.G1
	if db == 0 {
		goto E
	}
	O = F
F:
	dc = m.G1
	if dc == 0 {
		goto G
	}
	ar = O
H:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(S == 1) != 0 {
		goto I
	}
J:
	as = ar
c:
	df = m.G1
	if df == 0 {
		goto K
	}
	bw = as
L:
	t = bw
	u = ae
	v = l
	w = af
	x = H
a:
	dh = m.G1
	if dh == 0 {
		goto M
	}
	at = t
	au = u
	bz = v
	av = w
	aw = x
N:
	dk = m.G1
	if dk == 0 {
		goto O
	}
	bC = k
	bD = E
P:
	bE = at
	P = au
	Q = bC
	bF = av
	bG = aw
	bH = bD
Q:
	dl = m.G1
	if dl == 0 {
		goto R
	}
S:
	az = Q
d:
	dq = m.G1
	if dq != 0 {
		goto T
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	bL = bK
U:
	aA = bL
e:
	dr = m.G1
	if dr == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 56
	bT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = bU
	aC = b7
	aD = bV
	aE = bW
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
	goto l
f:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bO
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = q
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 56
	m.StepsLeft = b
	return 0
m:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	S = ce
	goto n
o:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = aP
	aS = cg
	y = aQ
	goto p
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	X = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if X&128 != 0 {
		az = z
		goto d
	}
	if X&16 != 0 {
		aA = 0
		goto e
	}
	a0 = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(h+a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+a0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	Y = base.B2i32(a3 == 0)
	A = a2
	j = aZ
	B = X
	n = a3
	q = a1
	goto s
t:
	if Y != 0 {
		bE = T
		P = U
		Q = z
		bF = A
		bG = V
		bH = W
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A+24)))
	a4 = 0
	a5 = a4
	a6 = a4
	a7 = cj
	goto u
w:
	cl = *(*int32)(unsafe.Add(a, uint32(k+r)))
	E = base.B2i32(cl != C)
	goto x
y:
	if E != 0 {
		at = C
		au = D
		bz = i
		av = f
		aw = r
		goto N
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f+86))))
	Z = base.B2i32(cn&32 == 0)
	goto z
A:
	if Z == 0 {
		goto W
	}
X:
	R = *(*int64)(unsafe.Add(a, uint32(f+16)))
	aa = base.I32_wrap_i64(R)
	aB = R & 1
	ab = base.B2i32(aB == 0)
	if aB == 0 {
		goto Y
	}
	ba = f + 17
Z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cq = base.B2i32(bb&64 == 0)
	if bb&64 == 0 {
		t = cq
		u = ab
		v = i
		w = f
		x = aa
		goto a
	}
	if aB == 0 {
		goto aa
	}
	if R&16384 == 0 {
		o = 0
		goto g
	}
	o = base.I32_wrap_i64(int64(uint64(R)>>40))&255 - 1
g:
	bc = B & 512
	if bc != 0 {
		t = bc
		u = ab
		v = i
		w = f
		x = o
		goto a
	}
	cs = base.B2i32(i != o)
	if i != o {
		t = cs
		u = ab
		v = i
		w = f
		x = o
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bd
	be = 0
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	s = cu & 2147418113
	cv = base.B2i32(s == 858980353)
	if s == 858980353 {
		ac = cv
		ad = be
		goto h
	}
	cw = base.B2i32(s == 1145307137)
	if s == 1145307137 {
		ac = cw
		ad = be
		goto h
	}
	bf = j - 4
	cx = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bf
	ad = cx
h:
	F = bd
	ae = ac
	G = ad
	af = s
	H = ct + k
	goto B
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+108)))
	cp = base.B2i32(q != a9)
	if q != a9 {
		t = cp
		u = D
		v = i
		w = f
		x = r
		goto a
	}
	goto X
Y:
	ba = aa
	goto Z
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	o = cr
	goto g
C:
	ag = 0
	cz = m.G1
	if cz == 2 {
		goto ab
	}
	ai = F
	g = G
	bh = ag
ac:
	cH = m.G1
	if cH == 2 {
		goto ad
	}
	aj = ag
ae:
	cO = m.G1
	if cO == 0 {
		goto af
	}
	bj = ag
	I = bh
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	J = ai
ai:
	cQ = m.G1
	if cQ|J == 0 {
		goto aj
	}
	ak = J
ak:
	cR = m.G1
	bm = 0
	if base.B2i32(cR == bm)|base.B2i32(aj == bm) != 0 {
		goto al
	}
	bn = g
am:
	al = ak
	K = bn
i:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	L = al
	am = K
ao:
	cV = m.G1
	if cV == 0 {
		goto ap
	}
	an = am
	ao = I
aq:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aj == 1) != 0 {
		goto ar
	}
	bp = L
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	da = m.G1
	if da == 1 {
		bM = F
		bN = G
		bO = 0
		goto f
	}
	l = N
	goto D
ab:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cE
	g = cF
	bh = cG
	goto ac
j:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bt
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bs
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	N = 0
	goto b
ad:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aj = cN
	goto ae
af:
	if g != 0 {
		bi = g & 3
		bj = bi - 1
		I = bi
		goto ag
	}
	N = 2
	goto b
ah:
	switch bj {
	case 0, 2:
		L = ai
		am = g
		goto ao
	default:
	}
	J = base.B2i32(g&255 == 14)
	goto ai
aj:
	if I != 0 {
		al = J
		K = g
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = base.B2i32(bk&31 != 20)
	if bk&31 != 20 {
		al = bl
		K = g
		goto i
	}
	ak = bl
	goto ak
al:
	m.StepsLeft = b - 1
	cS = Fn4770(m, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		bq = ak
		br = g
		bs = I
		bt = 0
		goto j
	}
	bn = cS
	goto am
an:
	N = K
	goto b
ap:
	cW = *(*int32)(unsafe.Add(a, _consts[64]))
	an = am & -4
	ao = cW
	goto aq
ar:
	m.StepsLeft = b - 1
	cY = Fn6957(m, L, an, ao, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cZ = m.G1
	if cZ == bo {
		bq = L
		br = an
		bs = ao
		bt = bo
		goto j
	}
	bp = cY
	goto as
at:
	N = bp
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	O = base.B2i32(l == 0)
	goto F
G:
	if O != 0 {
		as = O
		goto c
	}
	aq = l & 3
	if aq != 0 {
		as = aq
		goto c
	}
	ar = aq
	goto H
I:
	m.StepsLeft = b - 1
	Fn2819(m, h, l)
	a = m.M
	b = m.StepsLeft
	bu = 1
	de = m.G1
	if de == bu {
		bM = ar
		bN = l
		bO = bu
		goto f
	}
	goto J
K:
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = dg | 512
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	bw = bv
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	di = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bx = 16
	dj = *(*int32)(unsafe.Add(a, uint32(h+bx)))
	by = 2
	aA = k + (di + dj<<(uint(by)%32) - n<<(uint(by)%32)) - bx
	goto e
O:
	bA = k + 4
	ax = bz + 1
	bB = base.B2i32(n != ax)
	if n != ax {
		C = at
		D = au
		i = ax
		k = bA
		f = av
		r = aw
		a8 = bB
		goto v
	}
	bC = bA
	bD = bB
	goto P
R:
	dm = base.B2i32(P == 0)
	if P == 0 {
		az = Q
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if dn&2 != 0 {
		goto au
	}
	bJ = 4
	do = *(*int32)(unsafe.Add(a, uint32(bI-bJ)))
	dp = *(*int32)(unsafe.Add(a, uint32(do&-4+bJ)))
	ay = dp
av:
	if ay != 0 {
		T = bE
		U = P
		aT = dm
		h = ay
		z = Q
		aU = bF
		V = bG
		aV = j
		W = bH
		aW = B
		aX = n
		aY = q
		goto q
	}
	goto S
au:
	ay = 0
	goto av
T:
	bL = az
	goto U
V:
	m.G0 = y + 16
	m.StepsLeft = b
	return aA
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cb, cc, cd, ce, cf, o, cg, ch, ci, cj, ck, cl, cm, cn, af int32
	var k, A, aR, ag, ah, r, aS, co, cp, cq, cr, cs, ct, cu, d, cv int32
	var cw, B, cx, C, c, ai, cy, aT, aj, cz, cA, cB, cC, cD, aU, cE int32
	var cF, D, aV, cG, cH, cI, cJ, cK, cL, cM, aW, cN, aX, s, aY, cO int32
	var cP, cQ, aZ, cR, cS, ak, cT, a0, cU, cV, cW, cX, cY, cZ, c0, a1 int32
	var c1, c2, c3, a2, c4, a3, c5, a4, c6, a5, a6, E, t, w, c7, a7 int32
	var c8, c9, a8, da, a9, F, db, ba, bb, dc, dd, al, de, G, df, dg int32
	var H, dh, di, dj, bc, dk, I, bd, dl, dm, J, be, bf, dn, bg, bh int32
	var p, K, n, l, do, L, dp, am, dq, dr, ds, dt, du, bi, dv, dw int32
	var N, bj, dx, dy, dz, dA, dB, dC, dD, bk, dE, bl, u, bm, dF, dG int32
	var dH, bn, dI, dJ, an, dK, bo, dL, dM, dN, dO, dP, dQ, dR, bp, dS int32
	var dT, dU, bq, dV, br, dW, dX, bs, dY, bt, bu, y, O, bv, bw, dZ int32
	var d0, d1, bx, P, d2, by, bz, d3, d4, ao, bA, bB, d5, Q, ap, d6 int32
	var d7, d8, bC, d9, ea, bD, aq, x, eb, ar, R, as, at, au, S, bE int32
	var T, U, bF, bG, bH, av, ec, bI, ed, ee, ef, eg, eh, bJ, ei, ej int32
	var V, bK, ek, el, em, en, eo, ep, eq, bL, er, es, W, X, et, bM int32
	var eu, ev, bN, ew, ex, ey, ez, eA, eB, eC, bO, eD, eE, eF, bP, eG int32
	var z, eH, bQ, aw, eI, eJ, eK, bR, eL, ax, ay, az, Y, aA, eM, aB int32
	var eN, eO, eP, eQ, eR, aC, eS, eT, eU, Z, bS, bT, eV, eW, eX, eY int32
	var eZ, e0, e1, aD, e2, e3, bU, e4, aa, aE, e5, bV, e6, e7, aF, e8 int32
	var e9, fa, bW, fb, fc, bX, bY, fd, fe, ff, fg, fh, fi, aG, fj, fk int32
	var fl, fm, fn, bZ, aH, aI, ab, aJ, fo, fp, ac, fq, fr, fs, b0, aK int32
	var b1, b2, b3, ft, aL, fu, fv, fw, fx, fy, aM, fz, fA, fB, ad, b4 int32
	var b5, fC, fD, fE, fF, fG, fH, fI, aN, fJ, fK, b6, fL, ae, aO, fM int32
	var b7, fN, fO, aP, fP, fQ, fR, b8, fS, fT, b9, ca, fU, fV, fW, fX int32
	var fY, fZ, aQ, f0, f1, f2, f3, f4, e, f, g, h, i, j, f5, f6 int32
	var f7, f8, f9, ga, q, gb, gc, gd int32
	v = 0
	cb = m.G1
	if cb == 2 {
		goto l
	}
	af = l0
	k = l1
	A = l2
	aR = v
	ag = v
	ah = v
	r = v
	aS = v
m:
	co = m.G1
	if co == 2 {
		goto n
	}
	d = v
o:
	cv = m.G1
	if cv == 0 {
		goto p
	}
	C = af
	c = aR
	ai = aS
q:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(d == aT) != 0 {
		goto r
	}
	a3 = C
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	E = a3
	t = ag
	w = ah
u:
	c7 = m.G1
	if t != 0 {
		goto v
	}
	a7 = 1
w:
	if a7 != 0 {
		goto x
	}
	F = E
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	G = F
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	H = G
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	bc = H
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	p = bc
	K = t
	n = w
	l = r
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	L = k
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	br = L
K:
	dW = m.G1
	dX = m.G1
	if dX != 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 127
	bu = int32(uint32(dY)>>22) & bt
	y = bs
	O = bu
	bv = base.B2i32(bu != bt)
M:
	if bv != 0 {
		goto N
	}
	bw = 1
O:
	if bw != 0 {
		goto P
	}
	P = O
Q:
	d2 = m.G1
	if d2 == 0 {
		goto R
	}
	Q = y
	ap = P
S:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	bC = Q
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	bD = ap
W:
	aq = bC
	x = bD
X:
	eb = m.G1
	if eb == 0 {
		goto Y
	}
	av = p
Z:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	z = av
ab:
	eH = m.G1
	if eH == 0 {
		goto ac
	}
	aw = aq
ad:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	bR = z
af:
	eL = m.G1
	if eL == 0 {
		goto ag
	}
	ax = bR
	ay = aw
	az = x
	Y = n
	aA = l
ah:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
aj:
	fn = m.G1
	if fn == 0 {
		goto ak
	}
	bZ = ax
	aH = ay
	aI = az
	ab = Y
	aJ = aA
al:
	fo = m.G1
	if fo == 0 {
		goto am
	}
	ac = bZ
an:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
ap:
	fs = m.G1
	if fs == 0 {
		goto aq
	}
	b0 = ac
	aK = aH
	b1 = aI
	b2 = ab
	b3 = aJ
ar:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
at:
	f4 = m.G1
	if f4 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	af = cg
	k = cn
	A = ch
	aR = ci
	ag = cj
	ah = ck
	r = cl
	aS = cm
	goto m
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = j
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = ai
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 32
	m.StepsLeft = b
	return 0
n:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	d = cu
	goto o
p:
	cw = m.G0
	B = cw - 16
	m.G0 = B
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	C = B + 8
	c = B
	ai = cx
	goto q
r:
	aj = 0
	cz = m.G1
	if cz == 2 {
		goto av
	}
	D = C
	aV = aj
aw:
	cG = m.G1
	if cG == 2 {
		goto ax
	}
	aW = aj
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
	s = aV
	aY = aj
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
aC:
	cQ = m.G1
	aZ = 0
	if base.B2i32(cQ == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aD
	}
	ak = s
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
aG:
	a0 = ak
aH:
	cU = m.G1
	if cU == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		e = C
		f = k
		g = ag
		h = ah
		i = r
		j = 0
		goto a
	}
	a3 = a2
	goto s
av:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	cF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	D = cE
	aV = cF
	goto aw
aJ:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = D
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	a2 = 0
	goto c
ax:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aW = cM
	goto ay
az:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	s = aX
	aY = base.B2i32(aX == 0)
	goto aA
aB:
	if aY != 0 {
		goto d
	}
	if s&3 != 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if cP&31 == 5 {
		a0 = s
		goto aH
	}
d:
	goto aC
aD:
	m.StepsLeft = b - 1
	cR = Fn4447(m, s, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aJ
	}
	ak = cR
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	goto aG
aI:
	a2 = a0
	goto c
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 127
	a6 = int32(uint32(c6)>>22) & a5
	E = a6
	t = base.B2i32(a6 != a5)
	w = a4
	goto u
v:
	a7 = c7
	goto w
x:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 1) != 0 {
		goto aK
	}
	a9 = E
aL:
	F = a9
	goto y
aK:
	m.StepsLeft = b - 1
	c9 = Fn1919(m, w)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	da = m.G1
	if da == a8 {
		e = E
		f = k
		g = t
		h = w
		i = r
		j = a8
		goto a
	}
	a9 = c9
	goto aL
z:
	ba = 0
	if F < ba {
		al = ba
		goto e
	}
	bb = F & 16777215
	dc = *(*int32)(unsafe.Add(a, _consts[25]))
	if dc <= bb {
		al = 0
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[26])))
	al = dd
e:
	de = *(*int32)(unsafe.Add(a, uint32(al+12)))
	G = base.B2i32(2 <= de)
	goto A
B:
	if G != 0 {
		ax = G
		ay = k
		az = t
		Y = w
		aA = r
		goto ah
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = dg
	goto C
D:
	m.StepsLeft = b - 1
	di = Fn5967(m, H)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		e = H
		f = k
		g = t
		h = w
		i = r
		j = 2
		goto a
	}
	bc = di
	goto E
F:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = I + 16
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if dl&32 != 0 {
		goto aM
	}
	J = bd
aN:
	be = 61
	m.StepsLeft = b - 1
	bf = Fn8196(m, J, be)
	a = m.M
	b = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if dn == be {
		goto aO
	}
	bg = 0
aP:
	if bg != 0 {
		bZ = J
		aH = k
		aI = t
		ab = I
		aJ = r
		goto al
	}
	bh = 2
	p = J
	K = bh
	n = I
	l = base.B2i32(k == bh)
	goto G
aM:
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = dm
	goto aN
aO:
	bg = bf
	goto aP
H:
	if l != 0 {
		aq = k
		x = K
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	L = c + 12
	goto I
J:
	am = 0
	dq = m.G1
	if dq == 2 {
		goto aQ
	}
	N = L
	bj = am
aR:
	dx = m.G1
	if dx == 2 {
		goto aS
	}
	bk = am
aT:
	dE = m.G1
	if dE == 0 {
		goto aU
	}
	u = bj
	bm = am
aV:
	dF = m.G1
	if dF == 0 {
		goto aW
	}
aX:
	dH = m.G1
	bn = 0
	if base.B2i32(dH == bn)|base.B2i32(bk == bn) != 0 {
		goto aY
	}
	an = u
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
a1:
	bo = an
a2:
	dL = m.G1
	if dL == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		e = p
		f = L
		g = K
		h = n
		i = l
		j = 3
		goto a
	}
	br = bq
	goto K
aQ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	dw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	N = dv
	bj = dw
	goto aR
a4:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = N
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = u
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	bq = 0
	goto f
aS:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bk = dD
	goto aT
aU:
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	u = bl
	bm = base.B2i32(bl == 0)
	goto aV
aW:
	if bm != 0 {
		goto g
	}
	if u&3 != 0 {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if dG&31 == 5 {
		bo = u
		goto a2
	}
g:
	goto aX
aY:
	m.StepsLeft = b - 1
	dI = Fn4447(m, u, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto a4
	}
	an = dI
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	goto a1
a3:
	bq = bo
	goto f
L:
	y = br
	O = K
	bv = l
	goto M
N:
	bw = dW
	goto O
P:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 4) != 0 {
		goto a5
	}
	bx = O
a6:
	P = bx
	goto Q
a5:
	m.StepsLeft = b - 1
	d0 = Fn1919(m, y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		e = p
		f = y
		g = O
		h = n
		i = l
		j = 4
		goto a
	}
	bx = d0
	goto a6
R:
	by = 0
	if P < by {
		ao = by
		goto h
	}
	bz = P & 16777215
	d3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if d3 <= bz {
		ao = 0
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[26])))
	ao = d4
h:
	bA = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	bB = base.B2i32(2 <= bA)
	if 2 <= bA {
		b0 = p
		aK = y
		b1 = bB
		b2 = n
		b3 = l
		goto ar
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = d5
	ap = bB
	goto S
T:
	m.StepsLeft = b - 1
	d7 = Fn5967(m, Q)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		e = p
		f = Q
		g = ap
		h = n
		i = l
		j = 5
		goto a
	}
	bC = d7
	goto U
V:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = ea
	goto W
Y:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if R == 0 {
		T = ar
		U = R
		goto b
	}
	if ar != R {
		T = ar
		U = R
		goto b
	}
	as = p + 1
	at = 16901570
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if S == 0 {
		T = au
		U = S
		goto b
	}
	bE = 1
	if au == S {
		as = as + bE
		at = at + bE
		goto a7
	}
	T = au
	U = S
b:
	bF = U - T
	if bF == 0 {
		goto a8
	}
	bH = bF
a9:
	av = bH
	goto Z
a8:
	bG = A + 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = x
	bH = bG
	goto a9
aa:
	bI = 0
	ed = m.G1
	if ed == 2 {
		goto ba
	}
	V = x
	bK = bI
bb:
	ek = m.G1
	if ek == 2 {
		goto bc
	}
	bL = bI
bd:
	er = m.G1
	if er == 0 {
		goto be
	}
	X = bK
bf:
	et = m.G1
	bM = 0
	if base.B2i32(et == bM)|base.B2i32(bL == bM) != 0 {
		goto bg
	}
	bN = V
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eG = m.G1
	if eG == 1 {
		e = av
		f = aq
		g = x
		h = n
		i = l
		j = 6
		goto a
	}
	z = bP
	goto ab
ba:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ej = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	V = ei
	bK = ej
	goto bb
bj:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = V
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = X
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	bP = 0
	goto i
bc:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bL = eq
	goto bd
be:
	es = m.G0
	W = es - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = n
	X = W
	goto bf
bg:
	m.StepsLeft = b - 1
	eu = Fn1416(m, 2, X)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bj
	}
	bN = eu
	goto bh
bi:
	m.G0 = X + 16
	bP = bN
	goto i
ac:
	bQ = z + 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	aw = bQ
	goto ad
ae:
	m.StepsLeft = b - 1
	eJ = Fn1428(m, ai, z)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		e = z
		f = aw
		g = x
		h = n
		i = l
		j = 7
		goto a
	}
	bR = eJ
	goto af
ag:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
ai:
	aB = 0
	eN = m.G1
	if eN == 2 {
		goto bk
	}
	Z = Y
	bS = aB
	bT = aB
bl:
	eV = m.G1
	if eV == 2 {
		goto bm
	}
	aD = aB
bn:
	e2 = m.G1
	if e2 == 0 {
		goto bo
	}
	aa = bS
	aE = bT
bp:
	e5 = m.G1
	bV = 0
	if base.B2i32(e5 == bV)|base.B2i32(aD == bV) != 0 {
		goto bq
	}
	aF = Z
br:
	e8 = m.G1
	if e8 == 0 {
		goto bs
	}
bt:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aD == 1) != 0 {
		goto bu
	}
bv:
	fc = m.G1
	if fc == 0 {
		goto bw
	}
bx:
	fm = m.G1
	if fm == 1 {
		e = ax
		f = ay
		g = az
		h = Y
		i = aA
		j = 8
		goto a
	}
	goto aj
bk:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	eT = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Z = eS
	bS = eU
	bT = eT
	goto bl
j:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bY
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bX
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aE
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto bx
bm:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aD = e1
	goto bn
bo:
	e3 = m.G0
	bU = e3 - 16
	m.G0 = bU
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = bU
	aE = e4
	goto bp
bq:
	m.StepsLeft = b - 1
	e6 = Fn2637(m, Z)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		bX = Z
		bY = 0
		goto j
	}
	aF = e6
	goto br
bs:
	e9 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16808497, aa)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fb = m.G1
	if fb == bW {
		bX = aF
		bY = bW
		goto j
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	fp = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = fp
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16960287, c)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		e = ac
		f = aH
		g = aI
		h = ab
		i = aJ
		j = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aL = 0
	fu = m.G1
	if fu == 2 {
		goto by
	}
	ad = aK
	b4 = aL
	b5 = aL
bz:
	fC = m.G1
	if fC == 2 {
		goto bA
	}
	aN = aL
bB:
	fJ = m.G1
	if fJ == 0 {
		goto bC
	}
	ae = b4
	aO = b5
bD:
	fM = m.G1
	b7 = 0
	if base.B2i32(fM == b7)|base.B2i32(aN == b7) != 0 {
		goto bE
	}
	aP = ad
bF:
	fP = m.G1
	if fP == 0 {
		goto bG
	}
bH:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(aN == 1) != 0 {
		goto bI
	}
bJ:
	fT = m.G1
	if fT == 0 {
		goto bK
	}
bL:
	f3 = m.G1
	if f3 == 1 {
		e = b0
		f = aK
		g = b1
		h = b2
		i = b3
		j = 10
		goto a
	}
	goto at
by:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 12
	fy = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(aM)))
	fA = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ad = fz
	b4 = fB
	b5 = fA
	goto bz
k:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = ca
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b9
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aO
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	goto bL
bA:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aN = fI
	goto bB
bC:
	fK = m.G0
	b6 = fK - 16
	m.G0 = b6
	fL = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = b6
	aO = fL
	goto bD
bE:
	m.StepsLeft = b - 1
	fN = Fn2637(m, ad)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		b9 = ad
		ca = 0
		goto k
	}
	aP = fN
	goto bF
bG:
	fQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16808497, ae)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fS = m.G1
	if fS == b8 {
		b9 = aP
		ca = b8
		goto k
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4989(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cm, cn, co, cp, cq, s, cr, cs, ct, cu, cv, cw, cx, d, i int32
	var ax, P, bp, bq, Q, cy, cz, cA, cB, cC, cD, cE, f, cF, cG, z int32
	var R, cH, br, cI, cJ, e, cK, S, cL, g, bs, bt, ay, bu, bv, bw int32
	var bx, az, aA, cM, T, c, t, u, cN, cO, cP, aB, cQ, cR, cS, aC int32
	var U, aD, cT, F, cU, cV, cW, cX, cY, A, cZ, c0, c1, c2, c3, c4 int32
	var aE, aF, by, bz, aG, aH, c5, c6, c7, c8, c9, da, db, aI, dc, dd int32
	var G, de, V, W, X, Y, df, bA, dg, dh, aJ, di, aK, dj, aL, bB int32
	var bC, aM, H, dk, bD, h, bE, bF, bG, dl, aN, bH, bI, aO, dm, I int32
	var Z, aa, aP, dn, aQ, aR, ab, ac, do, bJ, dp, dq, aS, aT, dr, ds int32
	var dt, du, bK, bL, bM, bN, bO, bP, dv, dw, dx, dy, dz, dA, B, dB int32
	var dC, dD, bQ, dE, dF, aU, bR, bS, dG, dH, bT, dI, bU, bV, bW, J int32
	var C, aV, D, dJ, ad, dK, bX, dL, dM, dN, ae, dO, bY, dP, K, bZ int32
	var aW, aX, dQ, af, aY, aZ, a0, dR, a1, a2, ag, ah, dS, dT, dU, a3 int32
	var a4, dV, b0, b1, a5, b2, b3, dW, b4, a6, a7, a8, a9, ba, bb, dX int32
	var dY, ai, dZ, d0, d1, b5, aj, ak, al, E, am, an, d2, d3, L, d4 int32
	var bc, d5, d6, d7, d8, d9, ao, ea, eb, ec, ed, bd, be, b6, bf, ee int32
	var ef, eg, eh, ei, ej, ek, N, el, em, ap, en, b7, eo, ep, v, eq int32
	var er, O, es, b8, et, eu, b9, ev, bg, ew, aq, ex, ey, ez, eA, eB int32
	var eC, ar, as, at, eD, eE, eF, eG, eH, eI, au, eJ, eK, eL, ca, eM int32
	var av, eN, bh, eO, eP, eQ, eR, eS, bi, eT, eU, eV, w, cb, cc, eW int32
	var eX, eY, eZ, e0, e1, e2, cd, e3, aw, bj, ce, cf, e4, bk, cg, e5 int32
	var ch, ci, bl, bm, e6, cj, e7, e8, e9, fa, fb, fc, fd, fe, ff, bn int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, bo, fs, ft, fu int32
	var fv, fw, fx, fy, fz, ck, fA, fB, fC, fD, fE, fF, fG, cl, fH, fI int32
	var fJ, fK, fL, fM, fN, j, k, l, n, o, p, q, r, fO, fP, fQ int32
	var fR, fS, fT, x, fU, fV, fW int32
	_ = ey
	y = 0
	cm = m.G1
	if cm == 2 {
		goto m
	}
	d = l0
	i = l1
	ax = y
	P = y
	bp = y
	bq = y
	Q = y
n:
	cy = m.G1
	if cy == 2 {
		goto o
	}
	f = y
p:
	cF = m.G1
	if cF == 0 {
		goto q
	}
	z = bp
	R = bq
r:
	cH = m.G1
	br = 0
	if base.B2i32(cH == br)|base.B2i32(f == br) != 0 {
		goto s
	}
	e = ax
t:
	cK = m.G1
	if cK != 0 {
		goto u
	}
	S = base.B2i32(e == 0)
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	T = P
	c = z
	t = S
	u = Q
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	aC = i
	U = e
	aD = T
z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
B:
	dF = m.G1
	if dF == 0 {
		goto C
	}
	bV = d
	bW = U
D:
	J = bV
	C = aC
	aV = bW
	D = aD
d:
	dJ = m.G1
	if dJ != 0 {
		goto E
	}
	ad = 10
F:
	dK = m.G1
	if u != 0 {
		goto G
	}
	bX = 1
H:
	if bX != 0 {
		goto I
	}
	b0 = J
	b1 = C
	a5 = ad
	b2 = D
	b3 = u
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	b4 = b0
	a6 = b1
	a7 = a5
	a8 = b2
	a9 = c
	ba = t
	bb = b3
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	ai = b4
N:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	b5 = ai
	aj = a6
	ak = a7
	al = a8
	E = a9
	am = ba
	an = bb
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	L = b5
T:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	av = ak
V:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	fN = m.G1
	if fN == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 28
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cr
	i = cx
	ax = cs
	P = ct
	bp = cu
	bq = cv
	Q = cw
	goto n
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = r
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
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = q
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 28
	m.StepsLeft = b
	return 0
o:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	f = cE
	goto p
q:
	cG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = 0
	R = cG
	goto r
s:
	m.StepsLeft = b - 1
	cI = Fn5115(m, d, R)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = d
		k = i
		l = ax
		n = P
		o = z
		p = R
		q = Q
		r = 0
		goto a
	}
	e = cI
	goto t
u:
	S = R
	goto v
w:
	if S != 0 {
		b4 = d
		a6 = i
		a7 = e
		a8 = P
		a9 = z
		ba = S
		bb = Q
		goto L
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == e {
		az = z
		aA = 1
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = 4
	ay = g + bt
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(bs+bt))) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = bs
	bv = g - 12
	if bv == 0 {
		az = z
		aA = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 100
	bw = d + 104
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = g
	*(*int32)(unsafe.Add(a, uint32(bw))) = g
	az = bv
	aA = 0
e:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	T = g
	c = az
	t = base.B2i32(cM != 1)
	u = aA
	goto x
y:
	if t != 0 {
		J = d
		C = i
		aV = e
		D = T
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if e != cO {
		J = d
		C = i
		aV = e
		D = T
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB != 0 {
		goto ab
	}
ac:
	aC = aB
	U = cP
	aD = d - -64
	goto z
ab:
	cQ = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+320))) = uint8(cS)
	goto ac
A:
	F = 0
	cU = m.G1
	if cU == 2 {
		goto ad
	}
	aE = d
	aF = U
	by = F
	bz = F
	aG = F
	aH = F
ae:
	c5 = m.G1
	if c5 == 2 {
		goto af
	}
	aI = F
ag:
	dc = m.G1
	if dc == 0 {
		goto ah
	}
	V = aE
	W = aF
	X = by
	Y = bz
ai:
	df = m.G1
	bA = 0
	if base.B2i32(df == bA)|base.B2i32(aI == bA) != 0 {
		goto aj
	}
	aJ = V
ak:
	di = m.G1
	if di != 0 {
		goto al
	}
	aK = base.B2i32(aJ == 0)
am:
	dj = m.G1
	if dj == 0 {
		goto an
	}
	bC = aK
	aM = W
	H = aG
ao:
	dk = m.G1
	if aM != 0 {
		goto ap
	}
	bD = 1
aq:
	if bD != 0 {
		goto ar
	}
as:
	dt = m.G1
	if dt == 0 {
		goto at
	}
f:
	du = m.G1
	if du == 0 {
		goto au
	}
g:
	bQ = 1
	dE = m.G1
	if dE == bQ {
		j = d
		k = aC
		l = U
		n = aD
		o = c
		p = t
		q = u
		r = bQ
		goto a
	}
	goto B
ad:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = cZ
	aF = c4
	by = c0
	bz = c1
	aG = c2
	aH = c3
	goto ae
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bP
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bO
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
	goto g
af:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aI = db
	goto ag
ah:
	dd = m.G0
	G = dd - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aF
	de = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	V = de
	W = G + 12
	X = G + 8
	Y = G
	goto ai
aj:
	m.StepsLeft = b - 1
	dg = Fn5829(m, V, W, X)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bK = V
		bL = W
		bM = X
		bN = aG
		bO = aH
		bP = 0
		goto h
	}
	aJ = dg
	goto ak
al:
	aK = aJ
	goto am
an:
	if aK != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aL)))
	bC = bB
	aM = base.B2i32(bB == aL)
	H = aL
	goto ao
ap:
	bD = dk
	goto aq
ar:
	h = bC
	bE = aM
	bF = X
	bG = aH
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto aw
	}
	I = h
	Z = bE
	aa = bF
	aP = bG
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
	ab = aa
	ac = aP
az:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aI == 1) != 0 {
		goto aA
	}
aB:
	dq = m.G1
	if dq == 0 {
		goto aC
	}
aD:
	aS = ab
	aT = ac
i:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
aF:
	goto as
aw:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	bH = 4
	bI = h + bH
	aO = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(aN+bH))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	*(*int32)(unsafe.Add(a, uint32(bI))) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = h
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	I = aN
	Z = h
	aa = base.B2i32(dm != 1)
	aP = aO
	goto ax
ay:
	if aa != 0 {
		aS = aa
		aT = aP
		goto i
	}
	aQ = Z - 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		aS = aQ
		aT = aR
		goto i
	}
	ab = aQ
	ac = aR
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4982(m, ac)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dp = m.G1
	if dp == bJ {
		bK = I
		bL = Z
		bM = ab
		bN = H
		bO = ac
		bP = bJ
		goto h
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2967(m, Z-12)
	a = m.M
	b = m.StepsLeft
	ds = base.B2i32(I != H)
	if I != H {
		h = I
		bE = ds
		bF = aS
		bG = aT
		goto av
	}
	goto aF
at:
	m.StepsLeft = b - 1
	Fn2967(m, H)
	a = m.M
	b = m.StepsLeft
	goto f
au:
	m.G0 = Y + 16
	goto g
C:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = 0
	bS = base.B2i32(aU == bR)
	if bS == bR {
		goto aG
	}
	bU = bS
aH:
	bV = bU
	bW = aU
	goto D
aG:
	dG = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+12)))
	bT = dH + 320
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dI)
	bU = bT
	goto aH
E:
	ad = aV
	goto F
G:
	bX = dK
	goto H
I:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 2) != 0 {
		goto aI
	}
	ae = ad
aJ:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	af = J
	aY = C
	aZ = D
	a0 = u
aL:
	dR = m.G1
	if dR == 0 {
		goto aM
	}
	ag = af
	ah = aZ
aN:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 3) != 0 {
		goto aO
	}
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
aR:
	a3 = ag
	a4 = ah
j:
	dV = m.G1
	if dV == 0 {
		goto aS
	}
aT:
	b0 = a3
	b1 = aY
	a5 = ae
	b2 = a4
	b3 = a0
	goto J
aI:
	m.StepsLeft = b - 1
	dM = Fn5024(m, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		j = J
		k = C
		l = ad
		n = D
		o = c
		p = t
		q = u
		r = 2
		goto a
	}
	ae = dM
	goto aJ
aK:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	dP = base.B2i32(bY == 1)
	if bY == 1 {
		b5 = dP
		aj = C
		ak = ae
		al = D
		E = c
		am = t
		an = u
		goto R
	}
	K = c + 12
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	aW = c + 16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(bZ+4))) = aX
	*(*int32)(unsafe.Add(a, uint32(aX))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aW))) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = K
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	af = base.B2i32(dQ != 1)
	aY = aX
	aZ = K
	a0 = aW
	goto aL
aM:
	if af != 0 {
		a3 = af
		a4 = aZ
		goto j
	}
	a1 = c + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		a3 = a2
		a4 = a1
		goto j
	}
	ag = a2
	ah = a1
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4982(m, ag)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = ag
		k = aY
		l = ae
		n = ah
		o = c
		p = t
		q = a0
		r = 3
		goto a
	}
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	goto aT
K:
	m.StepsLeft = b
	return a5
M:
	dY = *(*int32)(unsafe.Add(a, _consts[66]))
	ai = dY
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16878642, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = ai
		k = a6
		l = a7
		n = a8
		o = a9
		p = ba
		q = bb
		r = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	L = d3
	goto T
U:
	bc = 0
	d5 = m.G1
	if d5 == 2 {
		goto aU
	}
	bd = ak
	be = L
	b6 = bc
	bf = bc
aV:
	ee = m.G1
	if ee == 2 {
		goto aW
	}
	N = bc
aX:
	el = m.G1
	if el == 0 {
		goto aY
	}
	ap = b6
aZ:
	en = m.G1
	b7 = 0
	if base.B2i32(en == b7)|base.B2i32(N == b7) != 0 {
		goto a0
	}
	v = bf
a1:
	eq = m.G1
	if eq == 0 {
		goto a2
	}
	O = ap
a3:
	es = m.G1
	if O != 0 {
		goto a4
	}
	b8 = 1
a5:
	if b8 != 0 {
		goto a6
	}
	aq = O
a7:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(N == 2) != 0 {
		goto a8
	}
a9:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(N == 3) != 0 {
		goto ba
	}
bb:
	eC = m.G1
	if eC == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eM = m.G1
	if eM == 1 {
		j = L
		k = aj
		l = ak
		n = al
		o = E
		p = am
		q = an
		r = 5
		goto a
	}
	av = ca
	goto V
aU:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(ao)))
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bd = ea
	be = ed
	b6 = eb
	bf = ec
	goto aV
b:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = at
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	ca = 0
	goto k
aW:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	N = ek
	goto aX
aY:
	em = *(*int32)(unsafe.Add(a, _consts[67]))
	ap = em
	goto aZ
a0:
	m.StepsLeft = b - 1
	eo = Fn2374(m, ap, 16924825, 24)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ar = ap
		as = bf
		at = 0
		goto b
	}
	v = eo
	goto a1
a2:
	er = *(*int32)(unsafe.Add(a, _consts[68]))
	O = er
	goto a3
a4:
	b8 = es
	goto a5
a6:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bg = O
be:
	ew = m.G1
	if ew == 0 {
		goto bf
	}
bg:
	aq = bg
	goto a7
bd:
	m.StepsLeft = b - 1
	eu = Fn6292(m, 16811102, 7)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	ev = m.G1
	if ev == b9 {
		ar = O
		as = v
		at = b9
		goto b
	}
	bg = eu
	goto be
bf:
	*(*int32)(unsafe.Add(a, _consts[68])) = bg
	goto bg
a8:
	m.StepsLeft = b - 1
	ey = Fn6853(m, v, aq, be)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		ar = aq
		as = v
		at = 2
		goto b
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2485(m, 0, v, bd)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ar = aq
		as = v
		at = 3
		goto b
	}
	goto bb
bc:
	ca = v
	goto k
W:
	bh = 0
	eO = m.G1
	if eO == 2 {
		goto bh
	}
	w = E
	cb = bh
	cc = bh
bi:
	eW = m.G1
	if eW == 2 {
		goto bj
	}
	cd = bh
bk:
	e3 = m.G1
	if e3 == 0 {
		goto bl
	}
	bk = cb
	cg = cc
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	bl = bk
	bm = cg
bo:
	e6 = m.G1
	cj = 0
	if base.B2i32(e6 == cj)|base.B2i32(cd == cj) != 0 {
		goto bp
	}
bq:
	e8 = m.G1
	if e8 == 0 {
		goto br
	}
c:
	e9 = m.G1
	if e9 == 0 {
		goto bs
	}
l:
	fj = m.G1
	if fj == 1 {
		j = L
		k = aj
		l = av
		n = al
		o = E
		p = am
		q = an
		r = 6
		goto a
	}
	goto X
bh:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bi)))
	eU = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	w = eT
	cb = eU
	cc = eV
	goto bi
bt:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = w
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 12
	goto l
bj:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cd = e2
	goto bk
bl:
	aw = w + 12
	bj = *(*int32)(unsafe.Add(a, uint32(aw)))
	ce = w + 16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = cf
	*(*int32)(unsafe.Add(a, uint32(cf))) = bj
	*(*int32)(unsafe.Add(a, uint32(ce))) = aw
	*(*int32)(unsafe.Add(a, uint32(aw))) = aw
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+21))))
	bk = base.B2i32(e4 != 1)
	cg = bj
	goto bm
bn:
	if bk != 0 {
		goto c
	}
	ch = w + 8
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci == 0 {
		goto c
	}
	bl = ch
	bm = ci
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4982(m, bm)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto bt
	}
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	goto c
bs:
	m.StepsLeft = b - 1
	Fn2967(m, w)
	a = m.M
	b = m.StepsLeft
	goto l
Y:
	fl = m.G1
	if fl == 2 {
		goto bu
	}
	bo = av
bv:
	fs = m.G1
	ft = m.G1
	if ft == 2 {
		goto bw
	}
	ck = 0
bx:
	if base.B2i32(fs == 0)|base.B2i32(ck == 0) != 0 {
		goto by
	}
bz:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
bB:
	fM = m.G1
	if fM == 1 {
		j = L
		k = aj
		l = av
		n = al
		o = E
		p = am
		q = an
		r = 7
		goto a
	}
	goto Z
bu:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bo = fr
	goto bv
bC:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + cl
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bo
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cl
	goto bB
bw:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	ck = fz
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2486(m, bo, 6, 10)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5482(m *base.Module, l0 int32) int32 {
	var a int32
	if 0 <= l0 {
		goto a
	}
	switch l0 + 403 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 177:
		goto f
	case 178:
		goto g
	case 179:
		goto h
	case 180:
		goto i
	case 182:
		goto j
	case 183:
		goto k
	case 184:
		goto l
	case 185:
		goto m
	case 186:
		goto n
	case 187:
		goto o
	case 188:
		goto p
	case 189:
		goto q
	case 191:
		goto r
	case 192:
		goto s
	case 193:
		goto t
	case 194:
		goto u
	case 195:
		goto v
	case 197:
		goto w
	case 198:
		goto x
	case 200:
		goto y
	case 201:
		goto z
	case 202:
		goto A
	case 203:
		goto B
	case 279:
		goto C
	case 280:
		goto D
	case 281:
		goto E
	case 282:
		goto F
	case 284:
		goto G
	case 285:
		goto H
	case 286:
		goto I
	case 287:
		goto J
	case 289:
		goto K
	case 290:
		goto L
	case 291:
		goto M
	case 293:
		goto N
	case 294:
		goto O
	case 295:
		goto P
	case 297:
		goto Q
	case 298:
		goto R
	case 299:
		goto S
	case 300:
		goto T
	case 301:
		goto U
	case 303:
		goto V
	case 373:
		goto W
	case 382:
		goto X
	case 387:
		goto Y
	case 388:
		goto Z
	case 389:
		goto aa
	case 390:
		goto ab
	case 391:
		goto ac
	case 392:
		goto ad
	case 397:
		goto ae
	case 398:
		goto af
	case 401:
		goto ag
	case 402:
		a = 16843305
		goto ah
	}
	a = 16866909
ah:
	return a
a:
	return 0
b:
	return 16800941
c:
	return 16829201
d:
	return 16851445
e:
	return 16851313
t:
	return 16881127
f:
	return 16834412
g:
	return 16840627
h:
	return 16796136
i:
	return 16777279
j:
	return 16830576
k:
	return 16835690
l:
	return 16913920
m:
	return 16870727
n:
	return 16870758
o:
	return 16913864
p:
	return 16913896
q:
	return 16777591
r:
	return 16851420
s:
	return 16797918
u:
	return 16936903
v:
	return 16860044
w:
	return 16845417
x:
	return 16881210
y:
	return 16799223
z:
	return 16864941
A:
	return 16864909
B:
	return 16820102
C:
	return 16826139
D:
	return 16777244
E:
	return 16873270
F:
	return 16857773
G:
	return 16826753
H:
	return 16821829
I:
	return 16802378
J:
	return 16802350
K:
	return 16875401
L:
	return 16880902
M:
	return 16799046
N:
	return 16865616
O:
	return 16782265
P:
	return 16782293
Q:
	return 16834856
R:
	return 16887383
S:
	return 16858221
T:
	return 16799086
U:
	return 16799029
V:
	return 16871543
W:
	return 16788765
X:
	return 16793205
Y:
	return 16816057
Z:
	return 16816034
aa:
	return 16935778
ab:
	return 16935804
ac:
	return 16935739
ad:
	return 16935711
ae:
	return 16935757
af:
	return 16778922
ag:
	return 16828500
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bU, bV, bW, bX, bY, f, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, i, A, B, aP, aQ, aR, aS, aT, aU, aV, b9, ca, cb, cc, cd int32
	var ce, cf, j, cg, ch, e, ci, aj, ak, cj, ck, F, cl, al, aW, aX int32
	var aY, am, cm, cn, aZ, co, an, c, l, ao, O, G, n, ap, cp, a0 int32
	var cq, cr, o, cs, ct, cu, cv, cw, cx, cy, a1, cz, cA, d, a2, cB int32
	var cC, aq, cD, cE, cF, cG, cH, cI, cJ, cK, a3, cL, a4, cM, ar, cN int32
	var a5, cO, cP, cQ, cR, cS, cT, cU, a6, cV, cW, cX, a7, a8, cY, k int32
	var cZ, a9, ba, c0, P, Q, as, at, c1, bb, c2, c3, au, c4, c5, c6 int32
	var av, R, S, T, c7, c8, H, c9, I, da, db, dc, dd, de, U, df int32
	var dg, dh, di, V, bc, bd, be, dj, dk, dl, dm, dn, do, dp, bf, dq int32
	var dr, bg, bh, bi, bj, ds, bk, bl, bm, dt, du, dv, aw, bn, ax, ay int32
	var az, bo, bp, aA, dw, bq, dx, dy, dz, dA, dB, dC, dD, dE, W, dF int32
	var dG, dH, br, dI, aB, dJ, dK, dL, X, Y, dM, J, dN, dO, dP, dQ int32
	var dR, C, dS, dT, dU, dV, dW, dX, D, K, bs, bt, bu, bv, dY, dZ int32
	var d0, d1, d2, d3, d4, aC, d5, bw, bx, aD, by, Z, bz, L, d6, d7 int32
	var d8, aa, d9, ea, eb, ab, ec, ed, ac, ee, bA, bB, ef, eg, bC, eh int32
	var bD, bE, ei, bF, ej, ek, el, bG, ad, em, en, bH, bI, eo, ep, eq int32
	var er, es, et, E, eu, ev, ew, ex, bJ, aE, ae, aF, p, af, aG, ey int32
	var ez, aH, eA, bK, aI, aJ, bL, eB, N, eC, eD, ag, eE, eF, bM, eG int32
	var eH, aK, q, eI, eJ, bN, eK, ah, aL, eL, eM, ai, eN, eO, eP, bO int32
	var eQ, bP, aM, eR, eS, eT, eU, eV, eW, eX, eY, aN, eZ, e0, e1, e2 int32
	var e3, e4, e5, bQ, e6, bR, e7, aO, e8, bS, e9, fa, fb, fc, fd, fe int32
	var ff, bT, fg, fh, fi, fj, fk, fl, fm, r, s, t, u, v, w, x int32
	var y, z, fn, fo, fp, fq, fr, fs, g, ft, fu, fv int32
	_, _ = ef, eO
	h = 0
	bU = m.G1
	if bU == 2 {
		goto i
	}
	i = l0
	A = l1
	B = l2
	aP = h
	aQ = h
	aR = h
	aS = h
	aT = h
	aU = h
	aV = h
j:
	b9 = m.G1
	if b9 == 2 {
		goto k
	}
	j = h
l:
	cg = m.G1
	if cg == 0 {
		goto m
	}
	c = aP
	l = aQ
	ao = aR
	O = aS
	G = aT
	n = aU
	ap = aV
n:
	cp = m.G1
	a0 = 0
	if base.B2i32(cp == a0)|base.B2i32(j == a0) != 0 {
		goto o
	}
	o = ao
p:
	cs = m.G1
	if cs == 0 {
		goto q
	}
r:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	k = O
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	P = A
	Q = B
	as = o
	at = G
v:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	au = Q
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	av = P
	R = au
	S = as
	T = at
z:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	H = l
B:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	aB = av
D:
	dJ = m.G1
	if dJ == 0 {
		goto E
	}
	X = i
	Y = n
F:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	bJ = X
	aE = aB
	ae = R
	aF = H
	p = S
	af = T
	aG = Y
I:
	ey = m.G1
	if ey == 0 {
		goto J
	}
	aK = bJ
	q = aF
K:
	eI = m.G1
	if eI == 0 {
		goto L
	}
	ah = aK
	aL = aE
M:
	eL = m.G1
	if eL == 0 {
		goto N
	}
	ai = ah
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	bO = ai
R:
	eQ = m.G1
	if eQ == 0 {
		goto S
	}
	bP = bO
	aM = aL
T:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	fm = m.G1
	if fm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 40
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = bZ
	A = b8
	B = b0
	aP = b1
	aQ = b2
	aR = b3
	aS = b4
	aT = b5
	aU = b6
	aV = b7
	goto j
a:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = z
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ap
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 40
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
	j = cf
	goto l
m:
	ch = m.G0
	e = ch - 48
	m.G0 = e
	ci = *(*int32)(unsafe.Add(a, _consts[45]))
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aj
	ak = aj + 20
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck | 2
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(F+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	al = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = al
	aW = 12
	aX = *(*int32)(unsafe.Add(a, uint32(F+aW)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(F+28)))
	am = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(am+44)))
	cn = *(*int32)(unsafe.Add(a, uint32(aY+aW)))
	aZ = base.B2i32(cm != cn)
	if aZ == al {
		goto X
	}
	an = al
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	c = e
	l = F
	ao = an
	O = aZ
	G = aX
	n = am
	ap = ci
	goto n
X:
	co = *(*int32)(unsafe.Add(a, uint32(am+48)))
	an = co
	goto Y
o:
	m.StepsLeft = b - 1
	cq = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		r = i
		s = A
		t = B
		u = l
		v = ao
		w = O
		x = G
		y = n
		z = 0
		goto a
	}
	o = cq
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	goto r
s:
	cu = m.G1
	if cu == 2 {
		goto Z
	}
	d = o
	a2 = 0
aa:
	cB = m.G0
	cC = m.G1
	if cC != 0 {
		goto ab
	}
	aq = cB
ac:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto ad
	}
	a3 = 0
ae:
	if base.B2i32(cD == 0)|base.B2i32(a3 == 0) != 0 {
		goto af
	}
	a5 = d
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = 1
	cY = m.G1
	if cY == a8 {
		r = i
		s = A
		t = B
		u = l
		v = o
		w = O
		x = G
		y = n
		z = a8
		goto a
	}
	k = a7
	goto t
ai:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = d
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	a7 = 0
	goto f
Z:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(a1)))
	cA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	d = cz
	a2 = cA
	goto aa
ab:
	aq = a2
	goto ac
ad:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a3 = cK
	goto ae
af:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	switch cL {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	case 3:
		goto al
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cN = m.G1
	if cN == 1 {
		goto ai
	}
	a5 = ar
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[73])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	ar = -1
	goto c
al:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = 2
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	ar = cM
	goto c
ak:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = 2
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = a4
	ar = a4
	goto c
ah:
	m.G0 = aq
	a7 = a5
	goto f
u:
	if k != 0 {
		av = A
		R = B
		S = o
		T = G
		goto z
	}
	a9 = l + 12
	ba = c + 8
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	c0 = *(*int32)(unsafe.Add(a, _consts[74]))
	P = 0
	Q = c0
	as = a9
	at = ba
	goto v
w:
	bb = 2
	m.StepsLeft = b - 1
	c2 = Fn6978(m, i, Q, bb, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		r = i
		s = P
		t = Q
		u = l
		v = as
		w = k
		x = at
		y = n
		z = bb
		goto a
	}
	au = c2
	goto x
y:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = i
	aE = P
	ae = au
	aF = l
	p = c5
	af = c6
	aG = n
	goto I
A:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = c8
	goto B
C:
	I = 0
	da = m.G1
	if da == 2 {
		goto am
	}
	V = H
	bc = I
	bd = I
	be = I
an:
	dj = m.G1
	if dj == 2 {
		goto ao
	}
	bf = I
ap:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto aq
	}
	bg = 12
	bh = *(*int32)(unsafe.Add(a, uint32(V+bg)))
	bi = 16
	bj = bh + bi
	ds = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+bi)))
	dt = *(*int32)(unsafe.Add(a, uint32(bm+44)))
	du = *(*int32)(unsafe.Add(a, uint32(bl+bg)))
	if dt == du {
		goto ar
	}
	aw = bk
as:
	bn = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	ax = ds
	ay = bn
	az = aw
	bo = base.B2i32(aw == bn)
at:
	if bo != 0 {
		goto au
	}
	bp = 1
av:
	aA = 0
	dw = m.G1
	if base.B2i32(dw == aA)|base.B2i32(bf == aA) != 0 {
		goto aw
	}
	bq = aA
ax:
	if bq != 0 {
		goto ay
	}
az:
	dy = m.G1
	if dy == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dI = m.G1
	if dI == 1 {
		r = i
		s = av
		t = R
		u = H
		v = S
		w = k
		x = T
		y = n
		z = 3
		goto a
	}
	aB = br
	goto D
am:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	dg = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	di = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = df
	bc = di
	bd = dg
	be = dh
	goto an
aB:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ax
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	br = 0
	goto g
ao:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bf = dp
	goto ap
aq:
	ax = bc
	ay = bd
	az = be
	bo = I
	goto at
ar:
	dv = *(*int32)(unsafe.Add(a, uint32(bm+48)))
	aw = dv
	goto as
au:
	bp = dq
	goto av
aw:
	bq = bp
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn7443(m, ay, az)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aB
	}
	goto az
aA:
	br = ax
	goto g
E:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	X = dL
	Y = dK
	goto F
G:
	J = 0
	dN = m.G1
	if dN == 2 {
		goto aC
	}
	D = X
	K = Y
	bs = J
	bt = J
	bu = J
	bv = J
aD:
	dY = m.G1
	if dY == 2 {
		goto aE
	}
	aC = J
aF:
	d5 = m.G1
	if d5 == 0 {
		goto aG
	}
	aD = bs
	by = bu
	Z = bv
aH:
	bz = bt
	L = by
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = m.G1
	if d6 == 0 {
		goto aJ
	}
	aa = bz
aK:
	d9 = m.G1
	if d9 == 0 {
		goto aL
	}
	ab = aa
aM:
	ec = m.G1
	if ec == 0 {
		goto aN
	}
	ac = ab
aO:
	ee = m.G1
	bA = 0
	if base.B2i32(ee == bA)|base.B2i32(aC == bA) != 0 {
		goto aP
	}
aQ:
	bC = ac
aR:
	eh = m.G1
	if eh == 0 {
		goto aS
	}
	bE = bC
aT:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aC == 1) != 0 {
		goto aU
	}
aV:
	ek = m.G1
	if ek == 0 {
		goto aW
	}
	bG = L
aX:
	ad = bG
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
d:
	ex = m.G1
	if ex == 1 {
		r = X
		s = aB
		t = R
		u = H
		v = S
		w = k
		x = T
		y = Y
		z = 4
		goto a
	}
	goto H
aC:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 24
	dR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	dT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(C)+20))
	D = dS
	K = dT
	bs = dX
	bt = dU
	bu = dV
	bv = dW
	goto aD
h:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bI
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aD
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 24
	goto d
aE:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aC = d4
	goto aF
aG:
	bw = D + 8
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx == K {
		goto d
	}
	aD = D + 20
	by = bx
	Z = bw
	goto aH
aJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aa = base.B2i32(d8&2147418113 == 1431633921)
	goto aK
aL:
	if aa != 0 {
		bE = aa
		goto aT
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	ab = base.B2i32(ea&(eb^-1) == 0)
	goto aM
aN:
	if ab != 0 {
		bC = ab
		goto aR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(D+28)))
	ac = ed
	goto aO
aP:
	bB = 0
	m.StepsLeft = b - 1
	ef = Fn6366(m, ac, bB)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bH = ac
		bI = bB
		goto h
	}
	goto aQ
aS:
	bD = L + 28
	*(*int32)(unsafe.Add(a, uint32(Z))) = bD
	ad = bD
	goto aY
aU:
	m.StepsLeft = b - 1
	Fn7139(m)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ej = m.G1
	if ej == bF {
		bH = bE
		bI = bF
		goto h
	}
	goto aV
aW:
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	bG = el
	goto aX
aZ:
	en = base.B2i32(K != ad)
	if K != ad {
		bz = en
		L = ad
		goto aI
	}
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = af
	ez = m.G0
	aH = ez - 16
	m.G0 = aH
	if p == 0 {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, _consts[22]))
	if eA != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn8210(m, p)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aH + 16
	eF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bM = eF + 20
	eG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bM))) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aK = bM
	q = eH
	goto K
a0:
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	if bK == 0 {
		goto a1
	}
	N = bK
a2:
	if N == 0 {
		ag = N
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, _consts[37]))
	if eC != 0 {
		ag = N
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(N+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eD, p)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	eE = Fn2800(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eE, p)
	a = m.M
	b = m.StepsLeft
	goto e
a1:
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aI
	aJ = 0
	if aI == aJ {
		ag = aJ
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if bL == 0 {
		ag = aJ
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	N = eB
	goto a2
L:
	if k != 0 {
		bP = aK
		aM = aE
		goto T
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q+20)))
	bN = eJ ^ -1
	eK = *(*int32)(unsafe.Add(a, uint32(q+16)))
	ah = base.B2i32(bN&eK == 0)
	aL = bN
	goto M
N:
	if ah != 0 {
		bO = ah
		goto R
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ai = eM
	goto O
P:
	m.StepsLeft = b - 1
	eO = Fn6366(m, ai, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		r = ai
		s = aL
		t = ae
		u = q
		v = p
		w = k
		x = af
		y = aG
		z = 5
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, _consts[45])) = ap
	m.G0 = c + 48
	m.StepsLeft = b
	return ae
U:
	eS = m.G1
	if eS == 2 {
		goto a3
	}
	aN = q
a4:
	eZ = m.G1
	if eZ == 2 {
		goto a5
	}
	bQ = 0
a6:
	e6 = m.G1
	if e6 == 0 {
		goto a7
	}
	aO = aN
a8:
	e8 = m.G1
	bS = 0
	if base.B2i32(e8 == bS)|base.B2i32(bQ == bS) != 0 {
		goto a9
	}
ba:
	fa = m.G1
	if fa == 0 {
		goto bb
	}
bc:
	fl = m.G1
	if fl == 1 {
		r = bP
		s = aM
		t = ae
		u = q
		v = p
		w = k
		x = af
		y = aG
		z = 6
		goto a
	}
	goto V
a3:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aN = eY
	goto a4
bd:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + bT
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = aO
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + bT
	goto bc
a5:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bQ = e5
	goto a6
a7:
	bR = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	*(*int32)(unsafe.Add(a, uint32(bR+16))) = aM
	e7 = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	aO = e7
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8012(m, aO)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bd
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5669(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, c, aq, t, k int32
	var l, a0, a1, a2, a3, a4, a5, a6, e, a7, u, a8, G, H, v, a9 int32
	var ar, ba, as, bb, bc, bd, at, I, be, au, av, Q, J, n, bf, w int32
	var aw, R, S, T, bg, ax, bh, bi, ay, az, bj, U, aA, bk, aB, bl int32
	var K, d, V, bm, aC, x, y, bn, aD, bo, bp, bq, br, aE, aF, W int32
	var o, p, bs, L, X, Y, bt, bu, bv, aG, bw, bx, q, Z, by, aH int32
	var bz, aI, aJ, bA, bB, N, aK, aL, aa, z, A, bC, O, ab, ac, bD int32
	var bE, bF, ad, bG, bH, P, bI, bJ, ae, af, ag, ah, bK, B, C, D int32
	var E, bL, bM, bN, ai, aj, ak, al, bO, bP, bQ, am, an, ao, ap, bR int32
	var bS, bT, aM, aN, aO, aP, bU, bV, bW, f, g, h, i, j, bX, bY int32
	var bZ, b0, b1, b2, F, b3, b4, b5 int32
	r = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	c = l0
	aq = r
	t = r
	k = r
	l = r
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	e = r
h:
	a7 = m.G1
	if a7 != 0 {
		goto i
	}
	u = base.B2i32(c == 0)
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	H = u
	v = t
l:
	a9 = m.G1
	if v != 0 {
		goto m
	}
	ar = 1
n:
	if ar != 0 {
		goto o
	}
	I = H
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	Q = I
	J = v
	n = l
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	S = Q
	T = k
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	ay = S
	az = T
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	K = ay
	d = J
	V = az
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	x = K
	y = V
B:
	bn = m.G1
	if y != 0 {
		goto C
	}
	aD = 1
D:
	if aD != 0 {
		goto E
	}
F:
	br = m.G1
	if br == 0 {
		goto G
	}
	W = x
	o = y
	p = n
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	Y = W
J:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	aG = Y
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	aa = aG
	z = o
	A = p
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
	ac = aa
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	ad = ac
V:
	bG = m.G1
	if bG|A&1 == 0 {
		goto W
	}
	P = d
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	ae = ad
	af = P
	ag = z
	ah = A
d:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	B = ae
	C = af
	D = ag
	E = ah
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	ai = B
	aj = C
	ak = D
	al = E
ae:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	bQ = m.G1
	if bQ == 0 {
		goto ah
	}
	am = ai
	an = aj
	ao = ak
	ap = al
ai:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	bT = m.G1
	if bT == 0 {
		goto al
	}
	aM = am
	aN = an
	aO = ao
	aP = ap
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = aV
	aq = aW
	t = aZ
	k = aX
	l = aY
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = j
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	e = a6
	goto h
i:
	u = aq
	goto j
k:
	if u != 0 {
		B = u
		C = t
		D = k
		E = l
		goto b
	}
	if c&3 != 0 {
		B = u
		C = t
		D = k
		E = l
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		B = G
		C = t
		D = k
		E = l
		goto b
	}
	H = G
	v = base.B2i32(G&16415 != 16389)
	goto l
m:
	ar = a9
	goto n
o:
	ba = m.G1
	as = 0
	if base.B2i32(ba == as)|base.B2i32(e == as) != 0 {
		goto aq
	}
ar:
	bc = m.G1
	if bc != 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bd
at:
	I = at
	goto p
aq:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = H
		g = v
		h = k
		i = l
		j = 0
		goto a
	}
	goto ar
as:
	at = H
	goto at
q:
	if I&31 != 12 {
		ai = I
		aj = v
		ak = k
		al = l
		goto ae
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	Q = av
	J = av
	n = au
	goto r
s:
	w = Q
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(w == 18004156)
	if w == 18004156 {
		ay = w
		az = aw
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if R != 0 {
		w = R
		goto au
	}
	S = R
	T = aw
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, J, 18004156)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bh = m.G1
	if bh == ax {
		f = S
		g = J
		h = T
		i = n
		j = ax
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	U = c + 20
	aA = n & 1
	if aA != 0 {
		goto av
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U)))
	aB = bk
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	K = base.B2i32(bl == 0)
	d = U
	V = aA
	goto z
av:
	aB = U
	goto aw
A:
	if K != 0 {
		ae = K
		af = d
		ag = V
		ah = n
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aC
	y = base.B2i32(uint32(aC) < 33554432)
	goto B
C:
	aD = bn
	goto D
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 2) != 0 {
		goto ax
	}
ay:
	bq = m.G1
	if bq == 0 {
		goto az
	}
	goto F
ax:
	m.StepsLeft = b - 1
	Fn5658(m, c, 3366, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		f = x
		g = d
		h = y
		i = n
		j = 2
		goto a
	}
	goto ay
az:
	m.StepsLeft = b
	return c
G:
	if x&31 != 12 {
		am = x
		an = d
		ao = y
		ap = n
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	W = aF
	o = aF
	p = aE
	goto H
I:
	L = W
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 18004156 {
		aG = L
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if X != 0 {
		L = X
		goto aA
	}
	Y = X
	goto J
K:
	m.StepsLeft = b - 1
	Fn2371(m, o, 18004156)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		f = Y
		g = d
		h = o
		i = p
		j = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if p&1 != 0 {
		goto aB
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bx
aC:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(Z) < 5 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aH = int32(int64(by) + int64(int32(8)<<(uint(Z)%32)))
	if aH == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z<<3)+uint32(_consts[75])))
	aI = bz << 2
	if aI == 0 {
		goto c
	}
	base.MemoryFill(m, aH, int32(0), aI)
c:
	aJ = q + 3
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bB = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bB)
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554431 < uint32(N) {
		ae = N
		af = d
		ag = o
		ah = p
		goto d
	}
	if N&31 != 12 {
		aM = N
		aN = d
		aO = o
		aP = p
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aa = aL
	z = aL
	A = aK
	goto P
aB:
	q = d
	goto aC
Q:
	O = aa
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 18004156 {
		ad = O
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ab != 0 {
		O = ab
		goto aD
	}
	ac = ab
	goto R
S:
	m.StepsLeft = b - 1
	Fn2371(m, z, 18004156)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = ac
		g = d
		h = z
		i = A
		j = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bH
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5861(m, P)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = ad
		g = P
		h = z
		i = A
		j = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return c
ab:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		f = B
		g = C
		h = D
		i = E
		j = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = ai
		g = aj
		h = ak
		i = al
		j = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = am
		g = an
		h = ao
		i = ap
		j = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = aM
		g = aN
		h = aO
		i = aP
		j = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bs, bt, bu, bv, bw, e, bx, by, bz, bA, bB, bC, bD, I, i int32
	var f, aj, ak, al, am, bE, bF, bG, bH, bI, bJ, bK, r, bL, bM, an int32
	var bN, ao, bO, ap, J, aq, j, bP, k, bQ, K, ar, as, bR, d, at int32
	var au, av, aw, s, c, L, t, bS, N, bT, ax, ay, bU, bV, az, bW int32
	var aA, aB, l, u, v, bX, w, bY, bZ, b0, b1, b2, b3, b4, b5, O int32
	var b6, b7, b8, b9, ca, cb, cc, aC, cd, aD, n, aE, ce, cf, cg, aF int32
	var x, ch, ci, cj, ck, cl, aG, cm, cn, aH, aI, co, cp, cq, cr, cs int32
	var ct, cu, aJ, cv, cw, P, cx, cy, aK, y, o, aL, cz, Q, aM, R int32
	var cA, aN, cB, cC, aO, cD, cE, cF, cG, cH, cI, cJ, cK, aP, cL, cM int32
	var cN, aQ, cO, S, cP, aR, aS, aT, aU, aV, cQ, cR, cS, cT, cU, cV int32
	var aW, cW, cX, cY, cZ, c0, aX, aY, c1, T, c2, aZ, c3, a0, a1, a2 int32
	var a3, z, c4, U, V, a4, c5, c6, W, c7, X, c8, p, c9, da, db int32
	var dc, dd, A, de, df, dg, dh, B, a5, a6, a7, di, dj, dk, dl, dm int32
	var dn, do, a8, dp, dq, Y, a9, ba, bb, bc, bd, dr, C, ds, be, D int32
	var bf, E, dt, bg, du, bh, bi, bj, bk, bl, dv, Z, aa, dw, bm, dx int32
	var dy, dz, dA, dB, dC, dD, dE, F, dF, dG, dH, dI, dJ, dK, bn, dL int32
	var ab, dM, dN, dO, dP, q, bo, dQ, dR, dS, ac, bp, dT, G, dU, dV int32
	var ad, dW, bq, dX, dY, br, H, dZ, ae, af, ag, ah, ai, d0, d1, d2 int32
	var d3, d4, d5, g, d6, d7, d8 int32
	_ = bQ
	h = 0
	bs = m.G1
	if bs == 2 {
		goto p
	}
	I = l0
	i = l1
	f = l2
	aj = h
	ak = h
	al = h
	am = h
q:
	bE = m.G1
	if bE == 2 {
		goto r
	}
	r = h
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	ap = aj
	J = ak
	aq = h
	j = am
u:
	bP = m.G1
	if bP == 0 {
		goto e
	}
	s = I
	c = ap
	L = J
	t = al
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	N = L
x:
	bT = m.G1
	ax = 0
	if base.B2i32(bT == ax)|base.B2i32(r == ax) != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	az = N
B:
	bW = m.G1
	if bW == 0 {
		goto C
	}
	l = s
	u = az
	v = t
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	w = f
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
	T = l
H:
	c2 = m.G1
	if c2 == 0 {
		goto I
	}
	a0 = T
	a1 = u
J:
	a2 = a0
	a3 = w
	z = a1
K:
	c4 = m.G1
	if c4 == 0 {
		goto L
	}
	V = a2
	a4 = v
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	W = V
O:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	X = W
Q:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(r == 2) != 0 {
		goto R
	}
f:
	dJ = m.G1
	if dJ == 0 {
		goto S
	}
a:
	dY = m.G1
	if dY != 0 {
		goto T
	}
	br = c
U:
	H = br
b:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = bx
	i = bD
	f = by
	aj = bz
	ak = bA
	al = bB
	am = bC
	goto q
c:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ai
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 28
	m.StepsLeft = b
	return 0
r:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	r = bK
	goto s
t:
	bM = m.G0
	an = bM - 16
	m.G0 = an
	bN = *(*int32)(unsafe.Add(a, _consts[76]))
	ao = i - bN
	bO = base.I32_div_s(ao, int32(20))
	ap = ao
	J = 0
	aq = bO
	j = an
	goto u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, _consts[77]))
	if 524286 < uint32(k) {
		H = J
		goto b
	}
	bQ = 18654080
	K = *(*int32)(unsafe.Add(a, _consts[77]))
	if K == k {
		goto W
	}
	ar = K
X:
	*(*int32)(unsafe.Add(a, _consts[77])) = ar
	if k != K {
		goto e
	}
	as = 0
	bR = *(*int32)(unsafe.Add(a, _consts[76]))
	d = bR + k*20
	if d == as {
		H = as
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+18))) = uint8(f)
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d+4))) = I
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aq
	au = 17
	av = d + au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i+au))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	s = base.B2i32(uint32(f-1) < 2)
	c = d
	L = av
	t = aw
	goto v
W:
	ar = k + 1
	goto X
w:
	if s != 0 {
		az = L
		goto B
	}
	if f != 0 {
		H = c
		goto b
	}
	N = c
	goto x
y:
	ay = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16864225, ay)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		ae = s
		af = f
		ag = N
		ah = t
		ai = ay
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	aB = t & 255
	l = base.B2i32(uint32(aA) < uint32(aB))
	u = aA
	v = aB
	goto D
E:
	if l != 0 {
		a2 = l
		a3 = f
		z = u
		goto K
	}
	w = c + 17
	goto F
G:
	bZ = m.G1
	if bZ == 2 {
		goto Y
	}
	O = v
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	aC = 0
ab:
	cd = m.G1
	if cd != 0 {
		goto ac
	}
	aD = O<<2 + 16
	n = aD
	aE = base.B2i32(uint32(aD) < 513)
ad:
	ce = m.G1
	if aE|ce == 0 {
		goto ae
	}
	cg = m.G1
	aF = 0
	if base.B2i32(cg == aF)|base.B2i32(aC == aF) != 0 {
		goto af
	}
	S = n
ag:
	cP = m.G1
	if cP != 0 {
		goto ah
	}
	aR = int32(uint32(S-12) >> 2)
	aS = 127
	if uint32(aR) < uint32(aS) {
		goto ai
	}
	aT = aS
aj:
	aU = aT
ak:
	aV = aU
al:
	cQ = m.G1
	if cQ == 0 {
		aX = aV & 255
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = 1
	c1 = m.G1
	if c1 == aY {
		ae = l
		af = w
		ag = u
		ah = v
		ai = aY
		goto c
	}
	T = aX
	goto H
Y:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	O = b5
	goto Z
am:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + aW
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = n
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + aW
	aX = 0
	goto g
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aC = cc
	goto ab
ac:
	n = O
	aE = 0
	goto ad
ae:
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	aV = cf
	goto al
af:
	x = 0
	ch = m.G1
	if ch == 2 {
		goto an
	}
	aH = x
	aI = x
ao:
	co = m.G1
	if co == 2 {
		goto ap
	}
	aJ = x
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	y = aH
	o = aI
	aL = x
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	R = y
au:
	cA = m.G1
	aN = 0
	if base.B2i32(cA == aN)|base.B2i32(aJ == aN) != 0 {
		goto av
	}
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	aO = R
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cO = m.G1
	if cO == 1 {
		goto am
	}
	S = aQ
	goto ag
an:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aG)))
	cn = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = cn
	aI = cm
	goto ao
aA:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = o
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aQ = 0
	goto h
ap:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aJ = cu
	goto aq
ar:
	cw = m.G0
	P = cw - 16
	m.G0 = P
	cx = *(*int32)(unsafe.Add(a, _consts[21]))
	if cx == 0 {
		goto aB
	}
aC:
	aK = n + 7
	y = aK
	o = P
	aL = base.B2i32(519 < uint32(aK))
	goto as
aB:
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cy
	goto aC
at:
	if aL == 0 {
		goto aD
	}
	aM = y
aE:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	R = aM
	goto au
aD:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[79]))))
	if uint32(Q) < 5 {
		aO = Q
		goto ay
	}
	aM = Q
	goto aE
av:
	m.StepsLeft = b - 1
	Fn2365(m, 16929802, o)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aA
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cE = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[80])))
	m.G0 = o + 16
	aQ = cE
	goto h
ah:
	aU = S
	goto ak
ai:
	aT = aR
	goto aj
I:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(T)
	aZ = i + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = aZ
	a1 = c3
	goto J
L:
	U = z + 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(U)
	V = base.B2i32(uint32(U&255) < 11)
	a4 = U
	goto M
N:
	if V != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[21]))
	W = c6
	goto O
P:
	if W != 0 {
		goto f
	}
	X = j + 12
	goto Q
R:
	p = 0
	c9 = m.G1
	if c9 == 2 {
		goto aF
	}
	B = X
	a5 = p
	a6 = p
	a7 = p
aG:
	di = m.G1
	if di == 2 {
		goto aH
	}
	a8 = p
aI:
	dp = m.G1
	if dp == 0 {
		goto aJ
	}
	be = p
	D = a5
	bf = a6
	E = a7
aK:
	dt = m.G1
	if dt == 0 {
		goto aL
	}
	aa = bf
aM:
	dw = m.G1
	bm = 0
	if base.B2i32(dw == bm)|base.B2i32(a8 == bm) != 0 {
		goto aN
	}
i:
	dy = m.G1
	if dy == 0 {
		goto aO
	}
j:
	dI = m.G1
	if dI == 1 {
		ae = X
		af = a3
		ag = z
		ah = a4
		ai = 2
		goto c
	}
	goto f
aF:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	df = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = de
	a5 = dh
	a6 = df
	a7 = dg
	goto aG
aP:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	goto j
aH:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a8 = do
	goto aI
aJ:
	dq = m.G0
	Y = dq - 16
	m.G0 = Y
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	ba = *(*int32)(unsafe.Add(a, _consts[21]))
	if ba != 0 {
		C = ba
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	if bd == bc {
		C = bc
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	C = dr
k:
	ds = *(*int32)(unsafe.Add(a, uint32(a9+44)))
	be = base.B2i32(C != ds)
	D = Y
	bf = C
	E = a9
	goto aK
aL:
	if be == 0 {
		goto aQ
	}
	bi = *(*int32)(unsafe.Add(a, _consts[21]))
	if bi != 0 {
		Z = bi
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if bl == bk {
		Z = bk
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	Z = dv
l:
	aa = Z
	goto aM
aQ:
	bg = E + 48
	du = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = du + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	goto i
aN:
	m.StepsLeft = b - 1
	Fn7437(m, aa, E, B)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aP
	}
	goto i
aO:
	m.G0 = D + 16
	goto j
S:
	dK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dK != 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bn == 524287 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	ab = Fn5767(m, dL+bn&524287*20)
	a = m.M
	b = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if dM == 1 {
		goto aR
	}
	if ab == 0 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = ab - dR
o:
	bp = ac>>4 + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bp
	if bp == 0 {
		goto d
	}
m:
	dT = *(*int32)(unsafe.Add(a, _consts[21]))
	if dT != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	dU = *(*int32)(unsafe.Add(a, uint32(G+184)))
	dV = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if dU == dV {
	}
	ad = G + 48
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	bq = dW - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bq
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bq
	dX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dX == 0 {
		goto aS
	}
aT:
	goto a
d:
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	goto d
aU:
	dS = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = q - dS
	goto o
aR:
	dN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dO = *(*int32)(unsafe.Add(a, _consts[76]))
	dP = base.I32_div_s(c-dO, int32(20))
	m.StepsLeft = b - 1
	q = Fn5768(m, ab, dN, dP)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bo&67108864 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bo & -67108865
	dQ = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = q - dQ
	goto o
aS:
	*(*int32)(unsafe.Add(a, uint32(G+44))) = 0
	goto aT
T:
	br = z
	goto U
V:
	m.G0 = j + 16
	m.StepsLeft = b
	return H
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cd, ce, cf, cg, ch, w, ci, cj, ck, cl, cm, cn, l, d, H int32
	var aX, aY, I, co, cp, cq, cr, cs, ct, cu, f, cv, cw, aZ, J, e int32
	var cx, cy, K, cz, a0, cA, cB, cC, cD, cE, a1, cF, cG, n, A, cH int32
	var cI, cJ, cK, cL, cM, cN, ak, cO, al, cP, cQ, a2, a3, a4, cR, cS int32
	var cT, a5, cU, cV, a6, L, cW, a7, cX, a8, cY, r, cZ, am, c0, a9 int32
	var ba, x, c1, bb, bc, c2, c3, c4, c5, c6, c7, bd, c8, c9, da, an int32
	var db, o, dc, c, dd, be, de, df, dg, bf, dh, bg, s, di, bh, bi int32
	var ao, dj, ap, dk, dl, dm, dn, do, bj, dp, dq, t, bk, dr, ds, dt int32
	var du, dv, dw, dx, aq, dy, dz, bl, u, bm, dA, bn, ar, dB, bo, dC int32
	var dD, as, dE, N, dF, O, dG, dH, bp, dI, bq, br, dJ, bs, bt, dK int32
	var dL, dM, dN, dO, dP, bu, dQ, dR, dS, bv, dT, P, dU, Q, R, dV int32
	var dW, S, y, dX, bw, dY, dZ, B, d0, bx, by, at, d1, bz, d2, d3 int32
	var d4, d5, d6, au, d7, d8, d9, T, av, bA, ea, eb, ec, ed, ee, ef int32
	var eg, bB, eh, ei, aw, ej, bC, bD, ek, el, bE, em, en, eo, ep, eq int32
	var er, es, ax, et, eu, ev, bF, ew, U, ex, ey, V, ez, ay, eA, eB int32
	var eC, eD, eE, az, eF, eG, eH, aA, p, bG, eI, eJ, eK, eL, eM, eN int32
	var eO, aB, eP, eQ, aC, bH, W, eR, eS, eT, bI, eU, eV, aD, eW, X int32
	var eX, eY, bJ, eZ, bK, e0, bL, bM, e1, e2, e3, e4, e5, e6, aE, e7 int32
	var e8, e9, bN, fa, aF, fb, Y, C, q, fc, Z, fd, fe, ff, fg, fh int32
	var fi, bO, fj, fk, aa, aG, fl, fm, fn, fo, fp, fq, fr, fs, bP, bQ int32
	var ft, fu, bR, fv, fw, fx, fy, fz, fA, fB, bS, fC, fD, fE, bT, fF int32
	var bU, fG, fH, D, E, fI, fJ, aH, fK, fL, fM, fN, fO, aI, fP, fQ int32
	var fR, F, bV, bW, fS, fT, fU, fV, fW, fX, fY, bX, fZ, bY, f0, ab int32
	var ac, f1, bZ, aJ, f2, f3, v, f4, aK, b0, f5, b1, b2, f6, f7, f8 int32
	var f9, ga, gb, aL, gc, gd, ge, b3, gf, b4, b5, ad, gg, gh, gi, gj int32
	var gk, gl, aM, gm, gn, gp, ae, aN, af, gq, gr, gs, gt, gu, gv, gw int32
	var aO, gx, b6, gy, gz, gA, b7, gB, gC, b8, gD, gE, gF, gG, gH, gI int32
	var aP, gJ, gK, gL, b9, gM, ca, gN, ag, aQ, aR, gO, cb, gP, gQ, cc int32
	var aS, ah, gR, gS, ai, gT, gU, gV, aj, aT, aU, aV, gW, aW, gX, gY int32
	var g, h, i, j, k, gZ, g0, g1, g2, g3, g4, z, g5, g6, g7 int32
	_ = gA
	G = 0
	cd = m.G1
	if cd == 2 {
		goto s
	}
	l = l0
	d = l1
	H = l2
	aX = G
	aY = G
	I = G
t:
	co = m.G1
	if co == 2 {
		goto u
	}
	f = G
v:
	cv = m.G1
	if cv == 0 {
		goto w
	}
	J = aX
	e = aY
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	K = J
z:
	cz = m.G1
	a0 = 0
	if base.B2i32(cz == a0)|base.B2i32(f == a0) != 0 {
		goto A
	}
	o = K
B:
	dc = m.G1
	if dc != 0 {
		goto C
	}
	c = base.B2i32(o == 2)
D:
	dd = m.G1
	if dd != 0 {
		goto E
	}
	if c != 0 {
		Q = l
		R = o
		goto F
	}
	if 3 <= uint32(l) {
		ag = l
		aQ = d
		aR = o
		goto G
	}
	be = base.B2i32(o&1 == 0)
H:
	de = m.G1
	if be|de != 0 {
		goto I
	}
	s = o >> 1
J:
	di = m.G1
	if di == 0 {
		goto K
	}
	ao = l
L:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	P = ao
N:
	dU = m.G1
	if dU == 0 {
		goto O
	}
	Q = P
	R = s
F:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	S = Q
	y = d
Q:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	B = R
S:
	d0 = m.G1
	if d0 == 0 {
		goto T
	}
	at = S
U:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	U = at
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	V = y
Y:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	aF = U
aa:
	fb = m.G1
	if fb == 0 {
		goto ab
	}
ac:
	Y = aF
	C = V
	q = B
c:
	fc = m.G1
	if fc != 0 {
		goto ad
	}
	Z = e + 12
ae:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	bU = Z
ag:
	fG = m.G1
	if fG == 0 {
		goto ah
	}
	D = bU
	E = C
ai:
	fI = m.G1
	if fI|E != 0 {
		goto aj
	}
	b5 = 1
	ad = q<<(uint(b5)%32) | b5
ak:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	ca = D
am:
	gN = m.G1
	if gN == 0 {
		goto an
	}
	ag = ca
	aQ = E
	aR = ad
G:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
ap:
	gQ = m.G1
	if gQ == 0 {
		goto aq
	}
	cc = ag
	aS = aQ
	ah = aR
ar:
	gR = m.G1
	if gR == 0 {
		goto as
	}
	ai = cc
at:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 10) != 0 {
		goto au
	}
av:
	gV = m.G1
	if gV == 0 {
		goto aw
	}
	aj = ai
	aT = aS
	aU = ah
	aV = c
e:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 11) != 0 {
		goto ax
	}
ay:
	gY = m.G1
	if gY == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = ci
	d = cn
	H = cj
	aX = ck
	aY = cl
	I = cm
	goto t
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = k
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
	m.StepsLeft = b
	return 0
u:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	f = cu
	goto v
w:
	cw = m.G0
	aZ = cw - 16
	m.G0 = aZ
	J = base.B2i32(l <= 0)
	e = aZ
	goto x
y:
	if J != 0 {
		aj = l
		aT = d
		aU = J
		aV = I
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	K = cy
	goto z
A:
	cA = m.G1
	if cA == 2 {
		goto aA
	}
	n = K
	A = 16787278
aB:
	cH = m.G1
	if cH == 2 {
		goto aC
	}
	ak = 0
aD:
	cO = m.G1
	if cO != 0 {
		goto aE
	}
	al = n & 1
aF:
	cP = m.G1
	if cP != 0 {
		goto aG
	}
	if al != 0 {
		x = n
		goto b
	}
	if n == 0 {
		goto f
	}
	if n&2 != 0 {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if cQ&31 == 10 {
		x = n
		goto b
	}
f:
	m.StepsLeft = b - 1
	a2 = Fn4446(m, A)
	a = m.M
	b = m.StepsLeft
	a3 = a2
	a4 = base.B2i32(11 < uint32(a2))
aH:
	cR = m.G1
	if a4|cR == 0 {
		goto aI
	}
	cT = m.G1
	a5 = 0
	if base.B2i32(cT == a5)|base.B2i32(ak == a5) != 0 {
		goto aJ
	}
	a6 = A
aK:
	L = a6
aL:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ak == 1) != 0 {
		goto aM
	}
	r = L
aN:
	cZ = m.G1
	if cZ == 0 {
		goto aO
	}
	ba = n
aP:
	x = ba
b:
	c1 = m.G1
	if c1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	db = m.G1
	if db == 1 {
		g = l
		h = d
		i = K
		j = I
		k = 0
		goto a
	}
	o = an
	goto B
aA:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(a1)))
	cG = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	n = cF
	A = cG
	goto aB
g:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bc
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = n
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bb
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	an = 0
	goto d
aC:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ak = cN
	goto aD
aE:
	al = 0
	goto aF
aG:
	a3 = al
	a4 = 0
	goto aH
aI:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<3)+uint32(_consts[82]))))
	L = cS
	goto aL
aJ:
	m.StepsLeft = b - 1
	cU = Fn6293(m, A)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bb = A
		bc = 0
		goto g
	}
	a6 = cU
	goto aK
aM:
	a7 = 0
	m.StepsLeft = b - 1
	cX = Fn7115(m, n, L, a7, a7)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cY = m.G1
	if cY == a8 {
		bb = L
		bc = a8
		goto g
	}
	r = cX
	goto aN
aO:
	am = 2
	if r == 10 {
		x = am
		goto b
	}
	if r&1 != 0 {
		goto aR
	}
	if r == 0 {
		x = am
		goto b
	}
	if r&2 != 0 {
		x = am
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c0&31 != 10 {
		goto aS
	}
	a9 = r
aT:
	ba = a9
	goto aP
aR:
	an = r
	goto d
aS:
	a9 = 2
	goto aT
aQ:
	an = x
	goto d
C:
	c = I
	goto D
E:
	be = c
	goto H
I:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 1) != 0 {
		goto aU
	}
	bg = o
aV:
	s = bg
	goto J
aU:
	m.StepsLeft = b - 1
	dg = Fn4254(m, o)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dh = m.G1
	if dh == bf {
		g = l
		h = d
		i = o
		j = c
		k = bf
		goto a
	}
	bg = dg
	goto aV
K:
	if 66 <= uint32(s) {
		cc = l
		aS = d
		ah = s
		goto ar
	}
	bh = base.B2i32(l == 1)
	if bh != 0 {
		ao = bh
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bi
	Y = bi
	C = d
	q = s
	goto c
M:
	ap = 0
	dk = m.G1
	if dk == 2 {
		goto aW
	}
	t = s
	bk = ap
aX:
	dr = m.G1
	if dr == 2 {
		goto aY
	}
	aq = ap
aZ:
	dy = m.G1
	if dy == 0 {
		goto a0
	}
	u = bk
	bm = ap
a1:
	dA = m.G1
	if dA == 0 {
		goto a2
	}
	ar = t
a3:
	dB = m.G1
	bo = 0
	if base.B2i32(dB == bo)|base.B2i32(aq == bo) != 0 {
		goto a4
	}
	as = ar
a5:
	dE = m.G1
	if dE == 0 {
		br = as
		goto a6
	}
	N = as
h:
	dF = m.G1
	if dF == 0 {
		goto a7
	}
	O = N
a8:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aq == 1) != 0 {
		goto a9
	}
	bq = O
ba:
	br = bq
a6:
	dJ = m.G1
	if dJ == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dT = m.G1
	if dT == 1 {
		g = ao
		h = d
		i = s
		j = c
		k = 2
		goto a
	}
	P = bv
	goto N
aW:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(bj)))
	dq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	t = dp
	bk = dq
	goto aX
j:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bt
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = u
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bv = 0
	goto i
aY:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aq = dx
	goto aZ
a0:
	dz = m.G0
	bl = dz - 32
	m.G0 = bl
	u = bl
	bm = base.B2i32(31 < uint32(t))
	goto a1
a2:
	if bm != 0 {
		N = t
		goto h
	}
	if int32(base.Ui32(int32(-65537))>>(uint(t)%32))&1 == 0 {
		N = t
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	ar = bn
	goto a3
a4:
	m.StepsLeft = b - 1
	dC = Fn5803(m, 16805462, u)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bs = ar
		bt = 0
		goto j
	}
	as = dC
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = N
	O = u + 16
	goto a8
a9:
	m.StepsLeft = b - 1
	dH = Fn5803(m, 16783545, O)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dI = m.G1
	if dI == bp {
		bs = O
		bt = bp
		goto j
	}
	bq = dH
	goto ba
bb:
	m.G0 = u + 32
	bv = br
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	Y = P
	C = d
	q = s
	goto c
P:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dW
	if Q != 1 {
		aj = Q
		aT = d
		aU = R
		aV = c
		goto e
	}
	S = e + 12
	y = e + 8
	goto Q
R:
	bw = 0
	m.StepsLeft = b - 1
	dY = Fn5773(m, S, bw, bw, y)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = S
		h = y
		i = R
		j = c
		k = 3
		goto a
	}
	B = dY
	goto S
T:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = base.B2i32(bx == 3)
	if bx == 3 {
		Y = by
		C = y
		q = B
		goto c
	}
	at = by
	goto U
V:
	bz = 0
	d2 = m.G1
	if d2 == 2 {
		goto bc
	}
	T = 18005384
	av = 3
	bA = bz
bd:
	ea = m.G1
	if ea == 2 {
		goto be
	}
	bB = bz
bf:
	eh = m.G1
	if eh == 0 {
		goto bg
	}
	aw = bA
bh:
	ej = m.G1
	bC = 0
	if base.B2i32(ej == bC)|base.B2i32(bB == bC) != 0 {
		goto bi
	}
	bE = T
bj:
	em = m.G1
	if em == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ew = m.G1
	if ew == 1 {
		g = at
		h = y
		i = B
		j = c
		k = 4
		goto a
	}
	U = bF
	goto W
bc:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	T = d7
	av = d8
	bA = d9
	goto bd
bl:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bF = 0
	goto k
be:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bB = eg
	goto bf
bg:
	ei = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = ei
	goto bh
bi:
	bD = 0
	m.StepsLeft = b - 1
	ek = Fn5906(m, aw, T, av, bD)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bl
	}
	bE = ek
	goto bj
bk:
	bF = bE
	goto k
X:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = ey
	goto Y
Z:
	ay = 0
	eA = m.G1
	if eA == 2 {
		goto bm
	}
	aA = U
	p = V
	bG = ay
bn:
	eI = m.G1
	if eI == 2 {
		goto bo
	}
	aB = ay
bp:
	eP = m.G1
	if eP == 0 {
		goto bq
	}
	bH = ay
	W = bG
br:
	eR = m.G1
	if eR == 0 {
		goto bs
	}
bt:
	eT = m.G1
	bI = 0
	if base.B2i32(eT == bI)|base.B2i32(aB == bI) != 0 {
		goto bu
	}
	aD = p
bv:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
bx:
	X = aD
by:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aB == 1) != 0 {
		goto bz
	}
	bK = X
bA:
	e0 = m.G1
	if e0 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		g = U
		h = V
		i = B
		j = c
		k = 5
		goto a
	}
	aF = bN
	goto aa
bm:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 12
	eE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(az)))
	eG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = eF
	p = eG
	bG = eH
	goto bn
m:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = bM
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = W
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	bN = 0
	goto l
bo:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	aB = eO
	goto bp
bq:
	eQ = m.G0
	aC = eQ - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = p
	bH = base.B2i32(p == 0)
	W = aC
	goto br
bs:
	if bH != 0 {
		goto n
	}
	if p&3 != 0 {
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(p)))
	if eS&31 == 5 {
		X = p
		goto by
	}
n:
	goto bt
bu:
	m.StepsLeft = b - 1
	eU = Fn4447(m, p, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bL = p
		bM = 0
		goto m
	}
	aD = eU
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	goto bx
bz:
	m.StepsLeft = b - 1
	eY = Fn5987(m, aA, X)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eZ = m.G1
	if eZ == bJ {
		bL = X
		bM = bJ
		goto m
	}
	bK = eY
	goto bA
bB:
	m.G0 = W + 16
	bN = bK
	goto l
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF
	goto ac
ad:
	Z = Y
	goto ae
af:
	fe = m.G1
	if fe == 2 {
		goto bC
	}
	aa = 1
	aG = Z
bD:
	fl = m.G1
	fm = m.G1
	if fm == 2 {
		goto bE
	}
	bP = 0
bF:
	if base.B2i32(fl == 0)|base.B2i32(bP == 0) != 0 {
		goto bG
	}
	bR = aa
bH:
	fv = m.G1
	if fv == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fF = m.G1
	if fF == 1 {
		g = Z
		h = C
		i = q
		j = c
		k = 6
		goto a
	}
	bU = bT
	goto ag
bC:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bO)))
	fk = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aa = fj
	aG = fk
	goto bD
bJ:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bQ
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aa
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aG
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 8
	bT = 0
	goto o
bE:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bP = fs
	goto bF
bG:
	bQ = 0
	m.StepsLeft = b - 1
	ft = Fn7050(m, aa, aG, bQ)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		goto bJ
	}
	bR = ft
	goto bH
bI:
	bT = bR
	goto o
ah:
	fH = *(*int32)(unsafe.Add(a, _consts[84]))
	D = fH
	E = base.B2i32(q+1073741824 < 0)
	goto ai
aj:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 7) != 0 {
		goto bK
	}
	b4 = q
bL:
	ad = b4
	goto ak
bK:
	aH = 0
	fK = m.G1
	if fK == 2 {
		goto bM
	}
	F = q
	bV = aH
	bW = aH
bN:
	fS = m.G1
	if fS == 2 {
		goto bO
	}
	bX = aH
bP:
	fZ = m.G1
	if fZ == 0 {
		goto bQ
	}
	ab = bV
	ac = bW
bR:
	f1 = m.G1
	bZ = 0
	if base.B2i32(f1 == bZ)|base.B2i32(bX == bZ) != 0 {
		goto bS
	}
	v = ab
bT:
	f4 = m.G1
	if f4 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gf = m.G1
	if gf == 1 {
		g = D
		h = E
		i = q
		j = c
		k = 7
		goto a
	}
	b4 = b3
	goto bL
bM:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 12
	fO = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(aI)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	F = fP
	bV = fQ
	bW = fR
	goto bN
bV:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = F
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ac
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 12
	b3 = 0
	goto p
bO:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bX = fY
	goto bP
bQ:
	bY = F >> 31
	f0 = *(*int32)(unsafe.Add(a, _consts[60]))
	ab = f0
	ac = bY ^ F - bY
	goto bR
bS:
	aJ = 1
	m.StepsLeft = b - 1
	f2 = Fn1604(m, ab, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == aJ {
		goto bV
	}
	v = f2
	goto bT
bU:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if aK&16384 != 0 {
		goto bW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = ac
	b1 = aK
	b2 = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = b2
	if F < 0 {
		goto bY
	}
bZ:
	b3 = v
	goto p
bW:
	b0 = aK&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	b1 = b0
	b2 = ac
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(v))) = b1 & -8193
	goto bZ
al:
	gh = m.G1
	if gh == 2 {
		goto b0
	}
	ae = H
	aN = D
	af = ad
b1:
	gq = m.G1
	if gq == 2 {
		goto b2
	}
	aO = 0
b3:
	gx = m.G1
	b6 = 0
	if base.B2i32(gx == b6)|base.B2i32(aO == b6) != 0 {
		goto b4
	}
b5:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aO == 1) != 0 {
		goto b6
	}
b7:
	gC = m.G1
	if gC == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gM = m.G1
	if gM == 1 {
		g = D
		h = E
		i = ad
		j = c
		k = 8
		goto a
	}
	ca = b9
	goto am
b0:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 12
	gl = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	gn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ae = gm
	aN = gn
	af = gp
	goto b1
r:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = b8
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ae
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = af
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 12
	b9 = 0
	goto q
b2:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	aO = gw
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn6851(m, ae)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		b8 = 0
		goto r
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	gA = Fn6854(m, ae, aN, af)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	gB = m.G1
	if gB == b7 {
		b8 = b7
		goto r
	}
	goto b7
b8:
	b9 = af
	goto q
an:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
ao:
	cb = 1
	m.StepsLeft = b - 1
	Fn6954(m, ag, cb, 2)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == cb {
		g = ag
		h = aQ
		i = aR
		j = c
		k = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	gS = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = gS
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16938670, e)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		g = ai
		h = aS
		i = ah
		j = c
		k = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aW = 1
	m.StepsLeft = b - 1
	Fn6954(m, aj, aW, aW)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == aW {
		g = aj
		h = aT
		i = aU
		j = aV
		k = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aY, aZ, a0, a1, a2, H, a3, a4, a5, a6, f, I, c, an, a7 int32
	var a8, a9, ba, bb, bc, bd, j, be, bf, ao, ap, p, bg, aq, bh, ar int32
	var X, as, bi, bj, J, bk, at, Y, bl, bm, bn, bo, bp, au, bq, br int32
	var k, av, bs, bt, bu, bv, bw, bx, by, Z, bz, aw, K, ax, bA, L int32
	var bB, ay, bC, bD, aa, bE, q, az, bF, bG, ab, bH, bI, aA, bJ, aB int32
	var bK, aC, aD, aE, bL, bM, bN, bO, bP, bQ, aF, bR, bS, bT, ac, bU int32
	var g, bV, aG, bW, ad, bX, bY, aH, bZ, r, b0, b1, b2, b3, b4, b5 int32
	var b6, s, b7, b8, b9, ca, cb, h, aI, d, e, aJ, cc, cd, ce, cf int32
	var cg, ch, ci, l, cj, ck, aK, t, n, cl, ae, u, cm, aL, af, cn int32
	var aM, co, cp, cq, aN, cr, o, cs, v, ct, w, cu, cv, cw, ag, cx int32
	var cy, aO, cz, N, O, P, cA, cB, cC, x, y, z, A, cD, cE, cF int32
	var cG, cH, cI, B, cJ, cK, cL, aP, cM, aQ, cN, aR, C, Q, cO, aS int32
	var ah, cP, aT, aU, R, S, cQ, ai, cR, cS, aj, cT, ak, aV, al, cU int32
	var aW, T, am, U, cV, aX, cW, cX, V, cY, D, E, F, G, cZ, c0 int32
	var c1, c2, c3, c4, W, c5, c6, c7 int32
	i = 0
	aY = m.G1
	if aY == 2 {
		goto k
	}
	f = l0
	I = l1
	c = l2
	an = i
l:
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	j = i
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	ap = i
	p = an
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	J = I
r:
	bk = m.G1
	at = 0
	if base.B2i32(bk == at)|base.B2i32(j == at) != 0 {
		goto s
	}
	g = J
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	ad = f
v:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	r = ad
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aQ = r
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	R = aQ
	S = g
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	aj = c
F:
	cT = m.G1
	if cT == 0 {
		V = aj
		goto d
	}
	ak = R
	aV = S
	al = aj
G:
	cU = m.G1
	aW = 0
	if base.B2i32(cU == aW)&base.B2i32(aW <= ak) != 0 {
		V = al
		goto d
	}
	T = ak
	am = aV
	U = al
g:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	cX = m.G1
	if cX == 0 {
		goto J
	}
	V = U
d:
	cY = m.G1
	if cY == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = a3
	I = a4
	c = a5
	an = a6
	goto l
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = G
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = D
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	m.StepsLeft = b
	return 0
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	j = bd
	goto n
o:
	bf = m.G0
	ao = bf - 16
	m.G0 = ao
	ap = base.B2i32(f <= 0)
	p = ao
	goto p
q:
	if ap != 0 {
		ak = f
		aV = I
		al = c
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f<<2+I-4)))
	bh = m.G0
	ar = 16
	X = bh - ar
	m.G0 = X
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = as
	bi = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bj = Fn6940(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + ar
	if bj == 0 {
		T = f
		am = aq
		U = c
		goto g
	}
	J = aq
	goto r
s:
	Y = 0
	bl = m.G1
	if bl == 2 {
		goto L
	}
	k = J
	av = Y
M:
	bs = m.G1
	if bs == 2 {
		goto N
	}
	Z = Y
O:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	K = av
	ax = Y
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
	L = K
S:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(Z == ay) != 0 {
		goto T
	}
	aa = k
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	q = aa
	az = L
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	ab = az
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(Z == 1) != 0 {
		goto Z
	}
	aB = q
aa:
	bK = m.G1
	if bK == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bU = m.G1
	if bU == 1 {
		D = f
		E = J
		F = c
		G = 0
		goto a
	}
	g = ac
	goto t
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	br = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k = bq
	av = br
	goto M
h:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aE
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ac = 0
	goto e
N:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Z = by
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	K = aw
	ax = aw & 32768
	goto Q
R:
	if ax != 0 {
		q = k
		az = K
		goto W
	}
	L = int32(uint32(K)>>16) & 15
	goto S
T:
	m.StepsLeft = b - 1
	bC = Fn3097(m, k, L)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aC = k
		aD = L
		aE = 0
		goto h
	}
	aa = bC
	goto U
V:
	ac = aa
	goto e
X:
	bG = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ab = bG
	goto Y
Z:
	m.StepsLeft = b - 1
	bI = Fn3097(m, q, ab)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bJ = m.G1
	if bJ == aA {
		aC = q
		aD = ab
		aE = aA
		goto h
	}
	aB = bI
	goto aa
ab:
	ac = aB
	goto e
u:
	aG = f - 1
	if aG != 0 {
		T = aG
		am = g
		U = c
		goto g
	}
	bW = base.B2i32(g == 2)
	if g == 2 {
		V = c
		goto d
	}
	ad = bW
	goto v
w:
	m.StepsLeft = b - 1
	bY = Fn6257(m, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bZ = m.G1
	if bZ == aH {
		D = ad
		E = g
		F = c
		G = aH
		goto a
	}
	r = bY
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	goto z
A:
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	h = g
	aI = i
	d = r
	e = i
	aJ = i
ad:
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	l = i
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	t = aI
	n = aJ
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	u = t
aj:
	cm = m.G1
	if u != 0 {
		goto ak
	}
	aL = 1
al:
	af = 0
	cn = m.G1
	if base.B2i32(cn == af)|base.B2i32(l == af) != 0 {
		goto am
	}
	aM = af
an:
	if aM != 0 {
		goto ao
	}
ap:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 1) != 0 {
		goto aq
	}
	o = h
ar:
	cs = m.G1
	if cs != 0 {
		goto as
	}
	v = base.B2i32(e == 0)
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
	w = e
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 2) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		aO = w
		goto ay
	}
	ag = w
az:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 3) != 0 {
		goto aA
	}
aB:
	aO = ag
ay:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	N = o
	O = v
	P = aO
f:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 4) != 0 {
		goto aD
	}
aE:
	cC = m.G1
	if cC == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cM = m.G1
	if cM == 1 {
		D = r
		E = g
		F = c
		G = 2
		goto a
	}
	aQ = aP
	goto B
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = cb
	aI = b9
	d = b7
	e = b8
	aJ = ca
	goto ad
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = A
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	aP = 0
	goto i
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	l = ci
	goto af
ag:
	ck = m.G0
	aK = ck - 16
	m.G0 = aK
	t = base.B2i32(d == 0)
	n = aK
	goto ah
ai:
	if t != 0 {
		N = h
		O = t
		P = e
		goto f
	}
	if d&3 != 0 {
		N = h
		O = t
		P = e
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&2048 != 0 {
		N = h
		O = ae
		P = e
		goto f
	}
	u = base.B2i32(ae&16415 != 16389)
	goto aj
ak:
	aL = cm
	goto al
am:
	aM = aL
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = h
		y = u
		z = e
		A = 0
		goto b
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cq = Fn4447(m, h, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cr = m.G1
	if cr == aN {
		x = h
		y = u
		z = e
		A = aN
		goto b
	}
	o = cq
	goto ar
as:
	v = u
	goto at
au:
	if v != 0 {
		ag = e
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	w = n + 4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3086(m, o, 1942, w)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		x = o
		y = v
		z = w
		A = 2
		goto b
	}
	goto ax
aA:
	m.StepsLeft = b - 1
	Fn3086(m, o, 1943, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		x = o
		y = v
		z = ag
		A = 3
		goto b
	}
	goto aB
aC:
	m.G0 = n + 16
	aP = d
	goto i
aD:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		x = N
		y = O
		z = P
		A = 4
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	C = c + 4
c:
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q == 0 {
		goto aG
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if cO&8220 != 0 {
		goto aH
	}
	aT = Q
aI:
	aU = aT
aJ:
	R = p + 12
	S = aU
	goto D
j:
	switch c {
	case 0:
		C = 18652948
		goto c
	default:
	case 2:
		goto aK
	case 6:
		goto aL
	}
	if c&1 != 0 {
		goto aM
	}
	aR = 18654428
aN:
	C = aR
	goto c
aL:
	C = 18652944
	goto c
aK:
	C = 18652940
	goto c
aM:
	aR = 18652876
	goto aN
aG:
	aU = 0
	goto aJ
aH:
	aS = Q
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if cP&8220 != 0 {
		aS = ah
		goto aO
	}
	aT = ah
	goto aI
E:
	ai = 1
	m.StepsLeft = b - 1
	cR = Fn4439(m, ai, R, S, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == ai {
		D = R
		E = S
		F = c
		G = 3
		goto a
	}
	aj = cR
	goto F
H:
	aX = 0
	m.StepsLeft = b - 1
	Fn6954(m, T, aX, aX)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		D = T
		E = am
		F = U
		G = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = p + 16
	m.StepsLeft = b
	return V
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, c, ad, ae, aG, aH, L, aI, aJ, o, p, bT, bU, bV, bW, bX int32
	var bY, bZ, k, b0, aK, af, aL, q, l, r, b1, b2, N, b3, b4, ag int32
	var aM, aN, b5, b6, aO, b7, b8, ah, ai, aP, aQ, aR, b9, aS, ca, aT int32
	var aU, aj, ak, cb, aV, cc, cd, aW, ce, aX, f, e, cf, cg, aY, ch int32
	var d, ci, al, cj, O, ck, aZ, P, Q, cl, E, cm, cn, co, cp, cq int32
	var s, cr, cs, ct, cu, cv, cw, cx, am, F, an, a0, a1, R, S, cy int32
	var cz, cA, cB, cC, cD, cE, T, cF, cG, a2, U, V, cH, cI, W, cJ int32
	var a3, a4, cK, cL, G, cM, a5, X, cN, a6, cO, a7, cP, C, cQ, a8 int32
	var cR, a9, ao, ap, cS, cT, cU, aq, cV, ar, as, at, au, av, cW, cX int32
	var cY, cZ, c0, c1, t, c2, c3, c4, ba, c5, bb, Y, bc, c6, Z, c7 int32
	var bd, c8, c9, be, bf, n, bg, i, bh, H, da, db, D, aa, dc, bi int32
	var dd, ab, aw, de, df, dg, I, dh, bj, bk, J, ax, di, dj, K, dk int32
	var dl, dm, ay, dn, do, bl, bm, dp, dq, bn, az, aA, dr, bo, bp, bq int32
	var br, bs, bt, ds, bu, dt, du, dv, dw, dx, bv, dy, dz, aB, bw, dA int32
	var dB, dC, dD, dE, dF, dG, bx, dH, dI, ac, dJ, aC, aD, dK, by, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, bz, dT, dU, dV, dW, dX, dY, aE, dZ int32
	var bA, bB, bC, d0, d1, u, v, w, x, y, z, A, B, d2, d3, d4 int32
	var d5, d6, d7, h, d8, d9, ea int32
	var aF, bD int64
	j = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	c = l0
	ad = l1
	ae = l2
	aG = j
	aH = j
	L = j
	aI = j
	aJ = j
	o = j
	p = j
k:
	bT = m.G1
	if bT == 2 {
		goto l
	}
	k = j
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	aL = aG
	q = aH
	l = aI
	r = aJ
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	aj = aL
	ak = r
q:
	cb = m.G1
	aV = 0
	if base.B2i32(cb == aV)|base.B2i32(k == aV) != 0 {
		goto r
	}
	aW = aj
s:
	ce = m.G1
	if ce != 0 {
		goto t
	}
	aX = c
u:
	f = aW
	e = aX
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	d = L
w:
	ci = m.G1
	if ci != 0 {
		goto x
	}
	al = base.B2i32(d == 0)
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	O = al
A:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	P = O
	Q = q
C:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	bb = P
E:
	Y = bb
	bc = Q
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	Z = bc
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	be = Z
	bf = p
L:
	n = Y
	bg = f
	i = be
	bh = o
	H = bf
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto N
	}
	D = bg
	aa = bh
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	ab = D
	aw = aa
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	I = ab
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bk = aw
U:
	J = I
	ax = bk
e:
	di = m.G1
	if di == 0 {
		goto V
	}
	K = ax
W:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
	ay = J
Y:
	dn = m.G1
	if dn == 0 {
		goto Z
	}
	bl = ay
	bm = K
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bn = bl
ac:
	az = bn
	aA = bm
ad:
	dr = m.G1
	if dr == 0 {
		goto ae
	}
	bp = n
	bq = az
	br = i
	bs = aA
	bt = H
af:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(k == 6) != 0 {
		goto ag
	}
ah:
	dX = m.G1
	if dX == 0 {
		goto ai
	}
c:
	dY = m.G1
	if dY == 0 {
		goto aj
	}
f:
	d1 = m.G1
	if d1 == 0 {
		goto ak
	}
al:
	m.StepsLeft = b
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bJ
	ad = bS
	ae = bK
	aG = bL
	aH = bM
	L = bN
	aI = bO
	aJ = bP
	o = bQ
	p = bR
	goto k
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = B
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 40
	m.StepsLeft = b
	return
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	k = bZ
	goto m
n:
	aK = m.G0
	af = aK - 16
	m.G0 = af
	aL = aK
	q = af
	l = af
	r = 0
	goto o
p:
	if c == 0 {
		goto am
	}
	if c&3 != 0 {
		goto an
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&30 != 2 {
		goto ao
	}
	aF = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if aF == 0 {
		goto ap
	}
	b4 = m.G0
	ag = b4 - 16
	m.G0 = ag
	aM = *(*int32)(unsafe.Add(a, _consts[21]))
	if aM != 0 {
		goto aq
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aN
	b5 = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	aO = b6
ar:
	bD = *(*int64)(unsafe.Add(a, uint32(aO+8)))
	m.G0 = ag + 16
	b7 = base.B2i32(base.B2i32(aF == bD) == 0)
	if base.B2i32(aF == bD) == 0 {
		aT = b7
		aU = r
		goto g
	}
	f = c
	e = r
	goto b
am:
	f = c
	e = r
	goto b
an:
	f = c
	e = r
	goto b
ao:
	f = c
	e = r
	goto b
g:
	aj = aT
	ak = aU
	goto q
as:
	b8 = m.G0
	ah = 16
	ai = b8 - ah
	m.G0 = ai
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ+ah)))
	aS = *(*int32)(unsafe.Add(a, uint32(b9+32)))
	m.G0 = ai + ah
	ca = base.B2i32(base.B2i32(aS == aR) == 0)
	if base.B2i32(aS == aR) == 0 {
		aT = ca
		aU = N
		goto g
	}
	f = c
	e = N
	goto b
ap:
	N = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[21]))
	if b3 == N {
		goto as
	}
	f = c
	e = N
	goto b
aq:
	aO = aM
	goto ar
r:
	m.StepsLeft = b - 1
	cc = Fn6832(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		u = c
		v = aj
		w = q
		x = L
		y = ak
		z = o
		A = p
		B = 0
		goto a
	}
	aW = cc
	goto s
t:
	aX = ak
	goto u
v:
	m.StepsLeft = b - 1
	cg = Fn6863(m, f)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ch = m.G1
	if ch == aY {
		u = c
		v = f
		w = q
		x = L
		y = e
		z = o
		A = p
		B = aY
		goto a
	}
	d = cg
	goto w
x:
	al = c
	goto y
z:
	if al != 0 {
		goto f
	}
	O = base.B2i32(127 < uint32(d))
	goto A
B:
	if O == 0 {
		goto at
	}
	if 536870912 <= uint32(d) {
		bp = O
		bq = f
		br = q
		bs = o
		bt = p
		goto af
	}
	P = d << 3
	Q = l + 12
	goto C
at:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aZ = q - (d<<3+15)&-16
	m.G0 = aZ
	Y = aZ
	bc = q
	goto F
D:
	E = 0
	cm = m.G1
	if cm == 2 {
		goto au
	}
	am = Q
	F = P
	an = 1
	a0 = E
	a1 = E
	R = E
	S = E
av:
	cy = m.G1
	if cy == 2 {
		goto aw
	}
	T = E
ax:
	cF = m.G1
	if cF == 0 {
		goto ay
	}
	U = a0
	V = a1
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	W = am
aB:
	cJ = m.G1
	a3 = 0
	if base.B2i32(cJ == a3)|base.B2i32(T == a3) != 0 {
		goto aC
	}
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	G = W
aF:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	X = U
aH:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	C = X
aJ:
	cQ = m.G1
	if cQ == 0 {
		goto aK
	}
	ao = R
	ap = S
aL:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
	aq = G
aN:
	cV = m.G1
	if cV == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c5 = m.G1
	if c5 == 1 {
		u = P
		v = f
		w = Q
		x = d
		y = e
		z = o
		A = p
		B = 2
		goto a
	}
	bb = ba
	goto E
au:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 28
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = cr
	F = cx
	an = cs
	a0 = ct
	a1 = cu
	R = cv
	S = cw
	goto av
d:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = av
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = au
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 28
	ba = 0
	goto h
aw:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	T = cE
	goto ax
ay:
	cG = m.G0
	a2 = cG - 16
	m.G0 = a2
	U = base.B2i32(0 <= F)
	V = a2
	goto az
aA:
	if U != 0 {
		G = am
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	W = cI
	goto aB
aC:
	a4 = 0
	m.StepsLeft = b - 1
	Fn2345(m, W, 16936162, a4)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ar = W
		as = U
		at = R
		au = S
		av = a4
		goto d
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a5
	X = a5
	goto aH
aI:
	a6 = 0
	m.StepsLeft = b - 1
	cO = Fn2811(m, X, a6, 32794, 1610612736, a6, 16)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cP = m.G1
	if cP == a7 {
		ar = G
		as = X
		at = R
		au = S
		av = a7
		goto d
	}
	C = cO
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	a8 = C + 12
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cR)
	a9 = C + 4
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	ao = a8
	ap = a9
	goto aL
aM:
	m.StepsLeft = b - 1
	cT = Fn2944(m, F)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ar = G
		as = C
		at = ao
		au = ap
		av = 2
		goto d
	}
	aq = cT
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = F
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(an)
	m.G0 = V + 16
	ba = aq
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Y
	Z = l + 8
	goto H
I:
	bd = 1
	m.StepsLeft = b - 1
	Fn6846(m, f, 3985, Z, bd)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bd {
		u = Y
		v = f
		w = Z
		x = d
		y = e
		z = o
		A = p
		B = 3
		goto a
	}
	goto J
K:
	be = 1
	bf = 0
	goto L
N:
	db = *(*int32)(unsafe.Add(a, uint32(n+4)))
	D = db
	aa = base.B2i32(e == 0)
	goto O
P:
	if aa != 0 {
		J = D
		ax = aa
		goto e
	}
	bi = base.B2i32(D != 18)
	if D != 18 {
		J = D
		ax = bi
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = dd
	aw = bi
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn6839(m, e, ab, 10)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		u = n
		v = ab
		w = i
		x = d
		y = e
		z = aw
		A = H
		B = 4
		goto a
	}
	I = df
	goto S
T:
	bj = base.B2i32(I == 10)
	if I == 10 {
		bl = I
		bm = bj
		goto aa
	}
	bk = bj
	goto U
V:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	K = dj
	goto W
X:
	m.StepsLeft = b - 1
	dl = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, K, J, ae)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		u = n
		v = J
		w = i
		x = d
		y = e
		z = K
		A = H
		B = 5
		goto a
	}
	ay = dl
	goto Y
Z:
	if ay == 1 {
		goto c
	}
	do = base.B2i32(uint32(i) < uint32(d))
	if uint32(i) < uint32(d) {
		az = do
		aA = K
		goto ad
	}
	goto c
ab:
	dq = base.B2i32(uint32(d) <= uint32(i))
	if uint32(d) <= uint32(i) {
		goto c
	}
	bn = dq
	goto ac
ae:
	bo = 1
	n = n + 8
	bg = az
	i = i + bo
	bh = aA
	H = H + bo
	goto M
ag:
	bu = 0
	dt = m.G1
	if dt == 2 {
		goto aP
	}
	aB = d
	bw = bu
aQ:
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	bx = bu
aS:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	aC = aB
	aD = bw
aU:
	dK = m.G1
	by = 0
	if base.B2i32(dK == by)|base.B2i32(bx == by) != 0 {
		goto aV
	}
aW:
	dM = m.G1
	if dM == 0 {
		goto aX
	}
aY:
	dW = m.G1
	if dW == 1 {
		u = bp
		v = bq
		w = br
		x = d
		y = e
		z = bs
		A = bt
		B = 6
		goto a
	}
	goto ah
aP:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(bv)))
	dz = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aB = dy
	bw = dz
	goto aQ
aZ:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aC
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aD
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto aY
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bx = dG
	goto aS
aT:
	dI = m.G0
	ac = dI - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 8
	dJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = dJ
	aD = ac
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16929902, aD)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aE = l + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dZ == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB
	if bA == bB {
		goto i
	}
	bC = bA + 4
	d0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, d0)
	a = m.M
	b = m.StepsLeft
i:
	goto f
ak:
	m.G0 = l + 16
	goto al
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cq, cr, cs, ct, cu, v, cv, cw, cx, cy, cz, cA, D, s, t int32
	var aU, aV, c, cB, cC, cD, cE, cF, cG, cH, g, cI, cJ, aW, d, u int32
	var cK, aq, cL, aX, aY, ar, cM, aZ, a0, cN, cO, e, cP, a1, cQ, as int32
	var cR, cS, cT, cU, cV, a2, cW, cX, R, a3, cY, cZ, c0, c1, c2, c3 int32
	var c4, a4, c5, c6, at, c7, a5, c8, c9, a6, da, db, dc, dd, de, df int32
	var dg, a7, dh, di, dj, a8, a9, dk, au, dl, av, dm, dn, w, do, ba int32
	var dp, dq, dr, ds, dt, bb, du, dv, S, bc, dw, dx, dy, dz, dA, dB int32
	var dC, bd, dD, dE, aw, dF, be, dG, dH, bf, dI, dJ, dK, dL, dM, dN int32
	var dO, bg, dP, dQ, dR, bh, dS, E, dT, bi, dU, dV, dW, dX, dY, ax int32
	var dZ, d0, d1, F, ay, bj, d2, d3, d4, d5, d6, d7, d8, az, d9, ea int32
	var x, aA, aB, eb, bk, ec, ed, aC, ee, aD, ef, eg, aE, eh, bl, ei int32
	var ej, ek, bm, bn, el, em, en, eo, ep, eq, aF, er, es, et, eu, ev int32
	var ew, ex, bo, T, f, ey, ez, aG, eA, bp, aH, eB, aI, eC, eD, eE int32
	var eF, eG, bq, eH, eI, br, bs, eJ, eK, eL, eM, eN, eO, eP, bt, eQ int32
	var eR, bu, eS, U, V, eT, eU, bv, W, eV, bw, eW, eX, bx, aJ, eY int32
	var eZ, e0, e1, e2, e3, e4, by, e5, e6, e7, bz, e8, p, e9, fa, fb int32
	var fc, bA, y, X, fd, aK, fe, Y, G, H, ff, fg, fh, Z, fi, bB int32
	var fj, bC, bD, z, aa, ab, ac, fk, bE, bF, bG, bH, I, q, r, ad int32
	var fl, fm, o, fn, bI, fo, aL, fp, fq, fr, fs, ft, bJ, fu, fv, ae int32
	var bK, fw, fx, fy, fz, fA, fB, fC, bL, fD, fE, aM, fF, bM, fG, fH int32
	var bN, fI, fJ, fK, fL, fM, fN, fO, bO, fP, fQ, fR, bP, fS, aN, fT int32
	var af, fU, fV, ag, fW, ah, fX, J, fY, fZ, f0, f1, f2, ai, f3, f4 int32
	var f5, f6, aj, bQ, bR, bS, f7, f8, f9, ga, gb, gc, gd, bT, ge, gf int32
	var aO, bU, bV, bW, bX, bY, gg, ak, gh, bZ, al, b0, am, gi, b1, gj int32
	var b2, b3, b4, b5, b6, gk, aP, aQ, gl, b7, gm, gn, gp, gq, gr, gs int32
	var gt, gu, an, gv, gw, gx, gy, b8, gz, gA, A, gB, b9, gC, gD, gE int32
	var gF, gG, ca, gH, gI, ao, cb, gJ, gK, gL, gM, gN, gO, gP, cc, gQ int32
	var gR, aR, gS, cd, gT, gU, ce, gV, gW, gX, gY, gZ, g0, g1, cf, g2 int32
	var g3, g4, cg, g5, K, g6, g7, g8, ch, ci, ap, g9, ha, aS, hb, cj int32
	var hc, ck, L, N, B, O, P, hd, aT, cl, cm, cn, co, he, cp, hf int32
	var hg, h, i, j, k, l, n, hh, hi, hj, hk, hl, hm, C, hn, ho int32
	var hp int32
	Q = 0
	cq = m.G1
	if cq == 2 {
		goto r
	}
	D = l0
	s = l1
	t = l2
	aU = Q
	aV = Q
	c = Q
s:
	cB = m.G1
	if cB == 2 {
		goto t
	}
	g = Q
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	d = aU
	u = aV
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aq = D
y:
	cL = m.G1
	if cL|aq == 0 {
		goto z
	}
	ar = aq
A:
	cM = m.G1
	aZ = 0
	if base.B2i32(cM == aZ)|base.B2i32(g == aZ) != 0 {
		goto B
	}
	e = ar
C:
	cP = m.G1
	if e != 0 {
		goto D
	}
	a1 = 1
E:
	if a1 != 0 {
		goto F
	}
	av = t
G:
	dm = m.G1
	if dm == 0 {
		goto H
	}
	w = s
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	E = av
K:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	ev = m.G1
	if ev == 0 {
		goto N
	}
	bo = e
	T = w
	f = E
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	aG = bo
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	aH = aG
S:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	p = T
U:
	e9 = m.G1
	if e9 == 0 {
		goto V
	}
	y = aH
	X = d
W:
	fd = m.G1
	if fd == 0 {
		goto X
	}
	Y = p
	G = X
	H = c
Y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	Z = Y
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	bC = y
	bD = Z
ac:
	z = bC
	aa = bD
	ab = G
	ac = H
c:
	fk = m.G1
	if fk != 0 {
		goto ad
	}
	bE = f + 16
	if z != 0 {
		goto ae
	}
	bF = bE
af:
	bG = bE
	bH = bF
ag:
	I = bG
	q = ab
	r = ac
	ad = bH
d:
	fl = m.G1
	if fl == 0 {
		goto ah
	}
	o = ad
ai:
	fn = m.G1
	if o != 0 {
		goto aj
	}
	bI = 1
ak:
	if bI != 0 {
		goto al
	}
	af = f
am:
	fU = m.G1
	if fU == 0 {
		goto an
	}
	ag = I
ao:
	fW = m.G1
	if fW == 0 {
		goto ap
	}
	ah = ag
aq:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	b8 = ah
at:
	gz = m.G1
	if gz == 0 {
		goto au
	}
	A = b8
av:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(g == 8) != 0 {
		goto aw
	}
	K = af
ax:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 9) != 0 {
		goto ay
	}
az:
	g8 = m.G1
	if g8 == 0 {
		goto aA
	}
	ck = o
aB:
	L = ck
	N = A
	B = K
	O = q
	P = r
b:
	hd = m.G1
	if hd == 0 {
		goto aC
	}
	aT = L
	cl = N
	cm = B
	cn = O
	co = P
aD:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(g == 10) != 0 {
		goto aE
	}
aF:
	hg = m.G1
	if hg == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 24
	cu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	D = cv
	s = cA
	t = cw
	aU = cx
	aV = cy
	c = cz
	goto s
a:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = n
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 24
	m.StepsLeft = b
	return 0
t:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	g = cH
	goto u
v:
	cJ = m.G0
	aW = cJ - 16
	m.G0 = aW
	d = base.B2i32(2 <= uint32(D))
	u = aW
	goto w
x:
	if d != 0 {
		aT = D
		cl = s
		cm = t
		cn = d
		co = c
		goto aD
	}
	aq = base.B2i32(D == 0)
	goto y
z:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = base.B2i32(aX&-3 == 0)
	if aX&-3 == 0 {
		bo = aY
		T = s
		f = t
		goto O
	}
	ar = aY
	goto A
B:
	a0 = 0
	m.StepsLeft = b - 1
	cN = Fn6904(m, t, a0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = ar
		i = s
		j = t
		k = d
		l = c
		n = a0
		goto a
	}
	e = cN
	goto C
D:
	a1 = cP
	goto E
F:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 1) != 0 {
		goto aH
	}
	au = t
aI:
	dl = m.G1
	if dl == 0 {
		L = e
		N = s
		B = au
		O = d
		P = c
		goto b
	}
	av = au
	goto G
aH:
	as = 0
	cR = m.G1
	if cR == 2 {
		goto aJ
	}
	R = as
	a3 = as
aK:
	cY = m.G1
	if cY == 2 {
		goto aL
	}
	a4 = as
aM:
	c5 = m.G1
	if c5 == 0 {
		goto aN
	}
	at = a3
aO:
	c7 = m.G1
	a5 = 0
	if base.B2i32(c7 == a5)|base.B2i32(a4 == a5) != 0 {
		goto aP
	}
	a6 = R
aQ:
	da = m.G1
	if da == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = 1
	dk = m.G1
	if dk == a9 {
		h = e
		i = s
		j = t
		k = d
		l = c
		n = a9
		goto a
	}
	au = a8
	goto aI
aJ:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)))
	cX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	R = cW
	a3 = cX
	goto aK
aS:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = R
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	a8 = 0
	goto e
aL:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a4 = c4
	goto aM
aN:
	c6 = *(*int32)(unsafe.Add(a, _consts[27]))
	at = c6
	goto aO
aP:
	m.StepsLeft = b - 1
	c8 = Fn1414(m, at, R)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aS
	}
	a6 = c8
	goto aQ
aR:
	a8 = a6
	goto e
H:
	dn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	w = dn
	goto I
J:
	ba = 0
	dp = m.G1
	if dp == 2 {
		goto aT
	}
	S = w
	bc = ba
aU:
	dw = m.G1
	if dw == 2 {
		goto aV
	}
	bd = ba
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	aw = bc
aY:
	dF = m.G1
	be = 0
	if base.B2i32(dF == be)|base.B2i32(bd == be) != 0 {
		goto aZ
	}
	bf = S
a0:
	dI = m.G1
	if dI == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dS = m.G1
	if dS == 1 {
		h = e
		i = w
		j = av
		k = d
		l = c
		n = 2
		goto a
	}
	E = bh
	goto K
aT:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bb)))
	dv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	S = du
	bc = dv
	goto aU
a2:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aw
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	bh = 0
	goto f
aV:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bd = dC
	goto aW
aX:
	dE = *(*int32)(unsafe.Add(a, _consts[27]))
	aw = dE
	goto aY
aZ:
	m.StepsLeft = b - 1
	dG = Fn1414(m, aw, S)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a2
	}
	bf = dG
	goto a0
a1:
	bh = bf
	goto f
L:
	bi = 0
	dU = m.G1
	if dU == 2 {
		goto a3
	}
	F = e
	ay = 3992
	bj = bi
a4:
	d2 = m.G1
	if d2 == 2 {
		goto a5
	}
	az = bi
a6:
	d9 = m.G1
	if d9 == 0 {
		goto a7
	}
	aA = ay
	aB = bj
a8:
	eb = m.G1
	bk = 0
	if base.B2i32(eb == bk)|base.B2i32(az == bk) != 0 {
		goto a9
	}
	aC = F
ba:
	ee = m.G1
	if ee != 0 {
		goto bb
	}
	aD = base.B2i32(aC == 0)
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	aE = aD
be:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(az == 1) != 0 {
		goto bf
	}
bg:
	ej = m.G1
	if ej == 0 {
		goto bh
	}
bi:
	ek = m.G1
	if ek == 0 {
		goto bj
	}
g:
	eu = m.G1
	if eu == 1 {
		h = e
		i = w
		j = E
		k = d
		l = c
		n = 3
		goto a
	}
	goto M
a3:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	F = dZ
	ay = d0
	bj = d1
	goto a4
h:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bn
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aB
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto g
a5:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	az = d8
	goto a6
a7:
	ea = m.G0
	x = ea - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = F
	aA = x + 4
	aB = x
	goto a8
a9:
	m.StepsLeft = b - 1
	ec = Fn5836(m, F, 1928, aA)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bm = F
		bn = 0
		goto h
	}
	aC = ec
	goto ba
bb:
	aD = aC
	goto bc
bd:
	if aD != 0 {
		goto bi
	}
	eg = *(*int32)(unsafe.Add(a, _consts[42]))
	aE = eg
	goto be
bf:
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16828986, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ei = m.G1
	if ei == bl {
		bm = aE
		bn = bl
		goto h
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.G0 = aB + 16
	goto g
N:
	ew = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(5 <= uint32(ex)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	L = e
	N = w
	B = E
	O = d
	P = c
	goto b
P:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aG = base.B2i32(ez&1 == 0)
	goto Q
R:
	if aG == 0 {
		goto bk
	}
bl:
	I = T
	q = d
	r = c
	ad = f + 16
	goto d
bm:
	aH = bp
	goto S
bk:
	bp = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if bp != 0 {
		goto bm
	}
	goto bl
T:
	aI = 0
	eC = m.G1
	if eC == 2 {
		goto bn
	}
	br = aI
	bs = aI
bo:
	eJ = m.G1
	if eJ == 2 {
		goto bp
	}
	bt = aI
bq:
	eQ = m.G1
	if eQ == 0 {
		goto br
	}
	U = br
	V = bs
bs:
	eT = m.G1
	if eT == 0 {
		goto bt
	}
	W = U
bu:
	eV = m.G1
	bw = 0
	if base.B2i32(eV == bw)|base.B2i32(bt == bw) != 0 {
		goto bv
	}
	bx = W
bw:
	aJ = bx
i:
	eY = m.G1
	if eY == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e8 = m.G1
	if e8 == 1 {
		h = aH
		i = T
		j = f
		k = d
		l = c
		n = 4
		goto a
	}
	p = bz
	goto U
bn:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(bq)))
	eI = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = eH
	bs = eI
	goto bo
by:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(by))) = W
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = V
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	bz = 0
	goto j
bp:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bt = eP
	goto bq
br:
	eR = m.G0
	bu = eR - 16
	m.G0 = bu
	eS = *(*int32)(unsafe.Add(a, _consts[16]))
	U = eS
	V = bu
	goto bs
bt:
	if U == 0 {
		goto bz
	}
	eU = *(*int32)(unsafe.Add(a, _consts[17]))
	if eU == 0 {
		aJ = U
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bv
	W = bv
	goto bu
bz:
	aJ = 18637072
	goto i
bv:
	m.StepsLeft = b - 1
	eW = Fn7216(m, W)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto by
	}
	bx = eW
	goto bw
bx:
	m.G0 = V + 16
	bz = aJ
	goto j
V:
	if p == 0 {
		goto k
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if fa != 0 {
		goto k
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if fb == 0 {
		I = p
		q = d
		r = c
		ad = f + 16
		goto d
	}
k:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bA = 0
	y = bA
	X = base.B2i32(fc&1 == bA)
	goto W
X:
	if X != 0 {
		z = y
		aa = p
		ab = X
		ac = c
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aK == 0 {
		z = y
		aa = p
		ab = aK
		ac = c
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = fe
	G = aK
	H = u + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	fg = Fn5818(m, G, Y, H)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		h = y
		i = Y
		j = f
		k = G
		l = H
		n = 5
		goto a
	}
	Z = fg
	goto aa
ab:
	bB = base.B2i32(Z == 0)
	if Z == 0 {
		z = y
		aa = bB
		ab = G
		ac = H
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = fj
	bD = bB
	goto ac
ad:
	bG = aa
	bH = z
	goto ag
ae:
	bF = z
	goto af
ah:
	fm = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	o = fm
	goto ai
aj:
	bI = fn
	goto ak
al:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 6) != 0 {
		goto bA
	}
	aN = f
bB:
	fT = m.G1
	if fT == 0 {
		L = o
		N = I
		B = aN
		O = q
		P = r
		goto b
	}
	af = aN
	goto am
bA:
	aL = 0
	fp = m.G1
	if fp == 2 {
		goto bC
	}
	ae = aL
	bK = aL
bD:
	fw = m.G1
	if fw == 2 {
		goto bE
	}
	bL = aL
bF:
	fD = m.G1
	if fD == 0 {
		goto bG
	}
	aM = bK
bH:
	fF = m.G1
	bM = 0
	if base.B2i32(fF == bM)|base.B2i32(bL == bM) != 0 {
		goto bI
	}
	bN = ae
bJ:
	fI = m.G1
	if fI == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fS = m.G1
	if fS == 1 {
		h = o
		i = I
		j = f
		k = q
		l = r
		n = 6
		goto a
	}
	aN = bP
	goto bB
bC:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 8
	ft = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fv = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ae = fu
	bK = fv
	goto bD
bL:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ae
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aM
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	bP = 0
	goto l
bE:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bL = fC
	goto bF
bG:
	fE = *(*int32)(unsafe.Add(a, _consts[27]))
	aM = fE
	goto bH
bI:
	m.StepsLeft = b - 1
	fG = Fn1414(m, aM, ae)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bL
	}
	bN = fG
	goto bJ
bK:
	bP = bN
	goto l
an:
	fV = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = fV
	goto ao
ap:
	if ag != 0 {
		b8 = ag
		goto at
	}
	ah = u + 8
	goto aq
ar:
	J = 0
	fY = m.G1
	if fY == 2 {
		goto bM
	}
	aj = ah
	bQ = J
	bR = J
	bS = J
bN:
	f7 = m.G1
	if f7 == 2 {
		goto bO
	}
	bT = J
bP:
	ge = m.G1
	if ge == 0 {
		goto bQ
	}
	bZ = J
	al = bQ
	b0 = bR
	am = bS
bR:
	gi = m.G1
	if gi == 0 {
		goto bS
	}
	aQ = b0
bT:
	gl = m.G1
	b7 = 0
	if base.B2i32(gl == b7)|base.B2i32(bT == b7) != 0 {
		goto bU
	}
m:
	gn = m.G1
	if gn == 0 {
		goto bV
	}
n:
	gy = m.G1
	if gy == 1 {
		h = o
		i = ah
		j = af
		k = q
		l = r
		n = 7
		goto a
	}
	goto as
bM:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = f3
	bQ = f6
	bR = f4
	bS = f5
	goto bN
bW:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto n
bO:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bT = gd
	goto bP
bQ:
	gf = m.G0
	aO = gf - 16
	m.G0 = aO
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	bV = *(*int32)(unsafe.Add(a, _consts[21]))
	if bV != 0 {
		ak = bV
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bW
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	if bY == bX {
		ak = bX
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	ak = gg
o:
	gh = *(*int32)(unsafe.Add(a, uint32(bU+44)))
	bZ = base.B2i32(ak != gh)
	al = aO
	b0 = ak
	am = bU
	goto bR
bS:
	if bZ == 0 {
		goto bX
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[21]))
	if b3 != 0 {
		aP = b3
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b4
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	if b6 == b5 {
		aP = b5
		goto p
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	aP = gk
p:
	aQ = aP
	goto bT
bX:
	b1 = am + 48
	gj = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = gj + 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	goto m
bU:
	m.StepsLeft = b - 1
	Fn7437(m, aQ, am, aj)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bW
	}
	goto m
bV:
	m.G0 = al + 16
	goto n
au:
	gA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	A = gA
	goto av
aw:
	b9 = 0
	gC = m.G1
	if gC == 2 {
		goto bY
	}
	ao = A
	cb = b9
bZ:
	gJ = m.G1
	if gJ == 2 {
		goto b0
	}
	cc = b9
b1:
	gQ = m.G1
	if gQ == 0 {
		goto b2
	}
	aR = cb
b3:
	gS = m.G1
	cd = 0
	if base.B2i32(gS == cd)|base.B2i32(cc == cd) != 0 {
		goto b4
	}
	ce = ao
b5:
	gV = m.G1
	if gV == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g5 = m.G1
	if g5 == 1 {
		h = o
		i = A
		j = af
		k = q
		l = r
		n = 8
		goto a
	}
	K = cg
	goto ax
bY:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 8
	gG = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ca)))
	gI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ao = gH
	cb = gI
	goto bZ
b7:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ao
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = aR
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 8
	cg = 0
	goto q
b0:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cc = gP
	goto b1
b2:
	gR = *(*int32)(unsafe.Add(a, _consts[27]))
	aR = gR
	goto b3
b4:
	m.StepsLeft = b - 1
	gT = Fn1414(m, aR, ao)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto b7
	}
	ce = gT
	goto b5
b6:
	cg = ce
	goto q
ay:
	m.StepsLeft = b - 1
	Fn6331(m, o, 3993, K)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		h = o
		i = A
		j = K
		k = q
		l = r
		n = 9
		goto a
	}
	goto az
aA:
	ch = *(*int32)(unsafe.Add(a, _consts[21]))
	if ch != 0 {
		L = ch
		N = A
		B = K
		O = q
		P = r
		goto b
	}
	ci = u + 8
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap+184)))
	ha = *(*int32)(unsafe.Add(a, uint32(ap+44)))
	if g9 == ha {
	}
	aS = ap + 48
	hb = *(*int32)(unsafe.Add(a, uint32(aS)))
	cj = hb - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cj
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	hc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hc == 0 {
		goto b8
	}
b9:
	ck = ci
	goto aB
b8:
	*(*int32)(unsafe.Add(a, uint32(ap+44))) = 0
	goto b9
aC:
	m.G0 = u + 16
	m.StepsLeft = b
	return B
aE:
	cp = 1
	m.StepsLeft = b - 1
	Fn6954(m, aT, 0, cp)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == cp {
		h = aT
		i = cl
		j = cm
		k = cn
		l = co
		n = 10
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, a7, a8, a9, ba, bb, n, bc, bd, be, bf, bg, bh, bi, bj, c int32
	var u, o, ar, F, as, p, d, bk, bl, bm, bn, bo, bp, bq, e, br int32
	var bs, at, bt, G, A, bu, bv, au, aa, bw, bx, by, bz, bA, av, bB int32
	var bC, aw, ax, bD, bE, bF, bG, bH, bI, bJ, ay, bK, bL, az, bM, H int32
	var I, bN, bO, aA, J, bP, aB, bQ, bR, aC, ab, bS, bT, bU, bV, bW int32
	var bX, bY, aD, bZ, b0, b1, aE, b2, q, b3, b4, aF, ac, ad, ae, b5 int32
	var b6, aG, b7, aH, af, v, b8, K, b9, ag, ah, ca, cb, ai, cc, aI int32
	var cd, aJ, ce, L, N, cf, aj, aK, ak, cg, al, ch, ci, cj, ck, cl int32
	var aL, cm, cn, aM, aN, co, cp, cq, cr, cs, ct, cu, aO, cv, cw, aP int32
	var cx, O, P, cy, cz, aQ, Q, cA, aR, cB, cC, aS, am, cD, cE, cF int32
	var cG, cH, cI, cJ, aT, cK, cL, cM, aU, cN, f, cO, cP, aV, cQ, aW int32
	var w, R, cR, an, cS, S, B, C, cT, cU, cV, T, cW, aX, cX, aY int32
	var aZ, x, U, V, W, a0, cY, a1, ao, X, y, z, Y, cZ, a2, s int32
	var Z, c0, a3, c1, a4, c2, c3, c4, c5, ap, a5, c6, a6, D, E, c7 int32
	var c8, c9, da, db, dc, dd, aq, de, df, dg, g, h, i, j, k, l int32
	var dh, di, dj, dk, dl, dm, r, dn, do, dp int32
	_ = c8
	t = 0
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	c = l0
	u = l1
	o = l2
	ar = t
	F = t
	as = t
	p = t
	d = t
n:
	bk = m.G1
	if bk == 2 {
		goto o
	}
	e = t
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	G = ar
	A = as
r:
	bu = m.G1
	if bu|G == 0 {
		af = F
		v = c + 16
		goto e
	}
	bv = m.G1
	au = 0
	if base.B2i32(bv == au)|base.B2i32(e == au) != 0 {
		goto s
	}
	q = G
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	ae = F
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	aH = q
x:
	af = ae
	v = aH
e:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	K = af
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	ah = K
B:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	ai = ah
f:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	L = v
	N = ai
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	ak = L
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	f = N
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	w = ak
	R = p
L:
	cR = m.G1
	if cR == 0 {
		goto M
	}
	S = f
	B = R
	C = d
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	T = S
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	aY = w
	aZ = T
R:
	x = aY
	U = aZ
	V = B
	W = C
b:
	if x != 0 {
		goto S
	}
	a0 = c + 16
T:
	cY = m.G1
	if cY != 0 {
		goto U
	}
	a1 = a0
V:
	ao = x
	X = U
	y = V
	z = W
	Y = a1
g:
	cZ = m.G1
	if cZ == 0 {
		goto W
	}
	s = Y
	Z = ao
X:
	c0 = m.G1
	if Z != 0 {
		goto Y
	}
	a3 = 1
Z:
	if a3 == 0 {
		goto c
	}
	c1 = m.G1
	if o != 0 {
		goto aa
	}
	a4 = 1
ab:
	if a4 != 0 {
		goto ac
	}
ad:
	c5 = m.G1
	if c5 == 0 {
		goto ae
	}
	D = Z
	E = X
af:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
ah:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	aq = s
al:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
c:
	dg = m.G1
	if dg == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 32
	bb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bc
	u = bj
	o = bd
	ar = be
	F = bf
	as = bg
	p = bh
	d = bi
	goto n
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 32
	m.StepsLeft = b
	return
o:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto p
q:
	bs = m.G0
	at = bs - 16
	m.G0 = at
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	G = base.B2i32(bt&64 == 0)
	A = at
	goto r
s:
	aa = 0
	bw = m.G1
	if bw == 2 {
		goto ap
	}
	aw = aa
	ax = aa
aq:
	bD = m.G1
	if bD == 2 {
		goto ar
	}
	ay = aa
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
	H = aw
	I = ax
au:
	bN = m.G1
	if bN == 0 {
		goto av
	}
	J = H
aw:
	bP = m.G1
	aB = 0
	if base.B2i32(bP == aB)|base.B2i32(ay == aB) != 0 {
		goto ax
	}
	aC = J
ay:
	ab = aC
h:
	bS = m.G1
	if bS == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b2 = m.G1
	if b2 == 1 {
		g = c
		h = G
		i = F
		j = p
		k = d
		l = 0
		goto a
	}
	q = aE
	goto t
ap:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bB
	ax = bC
	goto aq
aA:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = I
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	aE = 0
	goto i
ar:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ay = bJ
	goto as
at:
	bL = m.G0
	az = bL - 16
	m.G0 = az
	bM = *(*int32)(unsafe.Add(a, _consts[16]))
	H = bM
	I = az
	goto au
av:
	if H == 0 {
		goto aB
	}
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
	if bO == 0 {
		ab = H
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	J = aA
	goto aw
aB:
	ab = 18637072
	goto h
ax:
	m.StepsLeft = b - 1
	bQ = Fn7216(m, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto aA
	}
	aC = bQ
	goto ay
az:
	m.G0 = I + 16
	aE = ab
	goto i
u:
	b4 = base.B2i32(q == 0)
	if q == 0 {
		ad = b4
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if aF != 0 {
		ad = aF
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if ac != 0 {
		ad = ac
		goto d
	}
	af = ac
	v = c + 16
	goto e
d:
	ae = ad
	goto v
w:
	m.StepsLeft = b - 1
	b6 = Fn1743(m, c, q)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b7 = m.G1
	if b7 == aG {
		g = c
		h = q
		i = ae
		j = p
		k = d
		l = aG
		goto a
	}
	aH = b6
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(v+56))) = o
	K = base.B2i32(o == 0)
	goto z
A:
	if K != 0 {
		ai = K
		goto f
	}
	ag = o & 3
	if ag != 0 {
		ai = ag
		goto f
	}
	ah = ag
	goto B
C:
	m.StepsLeft = b - 1
	Fn2819(m, c, o)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = c
		h = v
		i = ah
		j = p
		k = d
		l = 2
		goto a
	}
	goto D
E:
	aI = v + 78
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = cd & 254
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	L = base.B2i32(ce&1 == 0)
	N = aJ
	goto F
G:
	if L == 0 {
		goto aC
	}
	aK = L
aD:
	ao = aK
	X = N
	y = p
	z = d
	Y = c + 16
	goto g
aE:
	ak = aj
	goto H
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj != 0 {
		goto aE
	}
	aK = aj
	goto aD
I:
	al = 0
	ch = m.G1
	if ch == 2 {
		goto aF
	}
	aM = al
	aN = al
aG:
	co = m.G1
	if co == 2 {
		goto aH
	}
	aO = al
aI:
	cv = m.G1
	if cv == 0 {
		goto aJ
	}
	O = aM
	P = aN
aK:
	cy = m.G1
	if cy == 0 {
		goto aL
	}
	Q = O
aM:
	cA = m.G1
	aR = 0
	if base.B2i32(cA == aR)|base.B2i32(aO == aR) != 0 {
		goto aN
	}
	aS = Q
aO:
	am = aS
j:
	cD = m.G1
	if cD == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cN = m.G1
	if cN == 1 {
		g = c
		h = ak
		i = N
		j = p
		k = d
		l = 3
		goto a
	}
	f = aU
	goto J
aF:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aL)))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = cm
	aN = cn
	goto aG
aQ:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = P
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aU = 0
	goto k
aH:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aO = cu
	goto aI
aJ:
	cw = m.G0
	aP = cw - 16
	m.G0 = aP
	cx = *(*int32)(unsafe.Add(a, _consts[16]))
	O = cx
	P = aP
	goto aK
aL:
	if O == 0 {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, _consts[17]))
	if cz == 0 {
		am = O
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aQ
	Q = aQ
	goto aM
aR:
	am = 18637072
	goto j
aN:
	m.StepsLeft = b - 1
	cB = Fn7216(m, Q)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aQ
	}
	aS = cB
	goto aO
aP:
	m.G0 = P + 16
	aU = am
	goto k
K:
	if f == 0 {
		goto l
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cP != 0 {
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if aV == 0 {
		ao = aV
		X = f
		y = p
		z = d
		Y = c + 16
		goto g
	}
l:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aW = 0
	w = aW
	R = base.B2i32(cQ&1 == aW)
	goto L
M:
	if R != 0 {
		x = w
		U = f
		V = R
		W = d
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if an == 0 {
		x = w
		U = f
		V = an
		W = d
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	S = cS
	B = an
	C = A + 12
	goto N
O:
	m.StepsLeft = b - 1
	cU = Fn5818(m, B, S, C)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = c
		h = w
		i = S
		j = B
		k = C
		l = 4
		goto a
	}
	T = cU
	goto P
Q:
	aX = base.B2i32(T == 0)
	if T == 0 {
		x = w
		U = aX
		V = B
		W = C
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aY = cX
	aZ = aX
	goto R
S:
	a0 = x
	goto T
U:
	a1 = c
	goto V
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	s = a2
	Z = base.B2i32(a2 == 0)
	goto X
Y:
	a3 = c0
	goto Z
aa:
	a4 = c1
	goto ab
ac:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto aS
	}
aT:
	c4 = m.G1
	if c4 == 0 {
		goto c
	}
	goto ad
aS:
	m.StepsLeft = b - 1
	Fn6331(m, s, 3997, u)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = s
		h = Z
		i = X
		j = y
		k = z
		l = 5
		goto a
	}
	goto aT
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a5&8192 != 0 {
		goto aU
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	a6 = c6
aV:
	D = ap
	E = a6
	goto af
aU:
	a6 = int32(uint32(a5)>>15) & 127
	goto aV
ag:
	m.StepsLeft = b - 1
	c8 = Fn1428(m, D, o)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = s
		h = D
		i = E
		j = y
		k = z
		l = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6331(m, s, 3997, u)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = s
		h = D
		i = E
		j = y
		k = z
		l = 7
		goto a
	}
	goto aj
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = dd
	goto al
am:
	m.StepsLeft = b - 1
	Fn1446(m, aq, E)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aq
		h = D
		i = E
		j = y
		k = z
		l = 8
		goto a
	}
	goto c
an:
	m.G0 = A + 16
	goto ao
}
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bt, bu, bv, bw, bx, r, by, bz, bA, bB, bC, bD, l, ac, ad int32
	var aA, aB, d, bE, bF, bG, bH, bI, bJ, bK, e, bL, bM, aC, bN, bO int32
	var c, s, ae, q, bP, bQ, D, bR, aD, bS, bT, aE, bU, bV, E, bW int32
	var af, y, bX, ag, aF, bY, bZ, ah, aG, b0, b1, ai, aH, b2, b3, aI int32
	var F, b4, aj, aJ, f, b5, aK, b6, b7, b8, b9, ca, aL, cb, cc, z int32
	var aM, cd, ce, cf, cg, ch, ci, cj, aN, ck, cl, ak, cm, aO, cn, co int32
	var aP, cp, cq, cr, cs, ct, cu, cv, aQ, cw, cx, cy, aR, aS, cz, p int32
	var cA, aT, cB, cC, al, cD, am, cE, cF, cG, cH, cI, an, cJ, cK, cL int32
	var ao, n, aU, cM, cN, cO, cP, cQ, cR, cS, ap, cT, cU, aq, aV, G int32
	var cV, cW, cX, aW, cY, cZ, ar, c0, H, c1, c2, aX, c3, aY, c4, aZ int32
	var a0, c5, c6, c7, c8, c9, da, as, db, dc, dd, a1, de, t, df, dg int32
	var dh, I, di, dj, dk, dl, at, dm, a2, au, dn, av, do, dp, dq, dr int32
	var ds, a3, dt, du, a4, a5, dv, dw, dx, dy, dz, dA, dB, a6, dC, dD int32
	var a7, dE, J, K, dF, dG, a8, L, dH, a9, dI, dJ, ba, aw, dK, dL int32
	var dM, dN, dO, dP, dQ, bb, dR, dS, dT, bc, dU, o, dV, dW, dX, dY int32
	var bd, u, N, dZ, ax, d0, O, A, B, d1, d2, d3, P, d4, d5, be int32
	var v, Q, R, S, bf, d6, bg, T, U, V, W, d7, d8, d9, X, ea int32
	var eb, ay, ec, ed, ee, ef, eg, bh, eh, ei, bi, bj, ej, ek, el, em int32
	var en, eo, ep, bk, eq, er, bl, es, Y, Z, et, eu, bm, aa, ev, bn int32
	var ew, ex, bo, az, ey, ez, eA, eB, eC, eD, eE, bp, eF, eG, eH, bq int32
	var eI, w, eJ, eK, eL, eM, eN, eO, br, ab, eP, bs, eQ, eR, eS, g int32
	var h, i, j, k, eT, eU, eV, eW, eX, eY, x, eZ, e0, e1 int32
	C = 0
	bt = m.G1
	if bt == 2 {
		goto r
	}
	l = l0
	ac = l1
	ad = l2
	aA = C
	aB = C
	d = C
s:
	bE = m.G1
	if bE == 2 {
		goto t
	}
	e = C
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	c = ac
	s = ad
	ae = aA
	q = aB
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	D = ae
y:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(e == aD) != 0 {
		goto z
	}
	aE = D
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	f = aE
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	p = l
E:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	al = s
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	t = al
I:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	I = p
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	at = I
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	au = at
Q:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	o = t
S:
	dV = m.G1
	if dV == 0 {
		goto T
	}
	u = au
	N = f
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	O = o
	A = N
	B = d
W:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	P = O
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	be = u
aa:
	v = be
	Q = P
	R = A
	S = B
c:
	if v != 0 {
		goto ab
	}
	bf = c + 16
ac:
	d6 = m.G1
	if d6 != 0 {
		goto ad
	}
	bg = bf
ae:
	T = Q
	U = R
	V = S
	W = bg
d:
	d7 = m.G1
	if d7 == 0 {
		goto af
	}
	X = W
ag:
	ea = m.G1
	if ea|X == 0 {
		ab = c + 16
		goto e
	}
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	w = X
ai:
	eJ = m.G1
	if eJ == 0 {
		goto aj
	}
ak:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	br = c
am:
	ab = br
e:
	eP = m.G1
	if eP == 0 {
		goto an
	}
b:
	eS = m.G1
	if eS == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = by
	ac = bD
	ad = bz
	aA = bA
	aB = bB
	d = bC
	goto s
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	m.StepsLeft = b
	return 0
t:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = bK
	goto u
v:
	bM = m.G0
	aC = bM - 16
	m.G0 = aC
	bN = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	c = bN
	s = bO
	ae = base.B2i32(base.B2i32(l&14 == 10)&base.B2i32(174 < uint32(l)) == 0)
	q = aC
	goto w
x:
	if ae != 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ&30 != 2 {
		goto b
	}
	D = q + 11
	goto y
z:
	m.StepsLeft = b - 1
	bS = Fn6777(m, c, D)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = l
		h = s
		i = D
		j = d
		k = 0
		goto a
	}
	aE = bS
	goto A
B:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if bV != 0 {
		goto b
	}
	E = 0
	bW = m.G0
	af = bW - 16
	if 174 < uint32(l) {
		goto ap
	}
	y = l
aq:
	if y == 0 {
		aj = E
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(bX) <= uint32(y) {
		aj = E
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ag
	aF = ag + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if bY&1 == 0 {
		goto ar
	}
	ah = aF
as:
	aG = int32(uint32(y) >> 9)
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(b0) <= uint32(aG) {
		F = E
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(b1+aG<<2)))
	if ai == 0 {
		F = E
		goto g
	}
	aH = ai + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if b2&1 != 0 {
		goto at
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b3
au:
	F = aI + y&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = af + 12
	if F == 0 {
		goto av
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aj = b4
f:
	aJ = aj
aw:
	f = aJ
	goto C
ap:
	y = int32(uint32(l) >> 4)
	goto aq
ar:
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	ah = bZ
	goto as
at:
	aI = aH
	goto au
av:
	aJ = 0
	goto aw
D:
	aK = 0
	b6 = m.G1
	if b6 == 2 {
		goto ax
	}
	z = s
	aM = aK
ay:
	cd = m.G1
	if cd == 2 {
		goto az
	}
	aN = aK
aA:
	ck = m.G1
	if ck == 0 {
		goto aB
	}
	ak = aM
aC:
	cm = m.G1
	aO = 0
	if base.B2i32(cm == aO)|base.B2i32(aN == aO) != 0 {
		goto aD
	}
	aP = z
aE:
	cp = m.G1
	if cp == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = 1
	cz = m.G1
	if cz == aS {
		g = l
		h = s
		i = f
		j = d
		k = aS
		goto a
	}
	p = aR
	goto E
ax:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z = cb
	aM = cc
	goto ay
aG:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = z
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ak
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aR = 0
	goto h
az:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aN = cj
	goto aA
aB:
	m.StepsLeft = b - 1
	cl = Fn4410(m, z)
	a = m.M
	b = m.StepsLeft
	ak = cl
	goto aC
aD:
	m.StepsLeft = b - 1
	cn = Fn5911(m, ak, z)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aG
	}
	aP = cn
	goto aE
aF:
	aR = aP
	goto h
F:
	aT = 2
	m.StepsLeft = b - 1
	cB = Fn5919(m, p, 16917665, aT)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = p
		h = s
		i = f
		j = d
		k = aT
		goto a
	}
	al = cB
	goto G
H:
	am = 0
	cE = m.G1
	if cE == 2 {
		goto aH
	}
	ao = p
	n = f
	aU = am
aI:
	cM = m.G1
	if cM == 2 {
		goto aJ
	}
	ap = am
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
	aV = am
	G = aU
aM:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
aO:
	cX = m.G1
	aW = 0
	if base.B2i32(cX == aW)|base.B2i32(ap == aW) != 0 {
		goto aP
	}
	ar = n
aQ:
	c0 = m.G1
	if c0 == 0 {
		goto aR
	}
aS:
	H = ar
aT:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ap == 1) != 0 {
		goto aU
	}
	aY = H
aV:
	c4 = m.G1
	if c4 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		g = p
		h = al
		i = f
		j = d
		k = 3
		goto a
	}
	t = a1
	goto I
aH:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	cK = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = cJ
	n = cK
	aU = cL
	goto aI
j:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = a0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	a1 = 0
	goto i
aJ:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ap = cS
	goto aK
aL:
	cU = m.G0
	aq = cU - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = n
	aV = base.B2i32(n == 0)
	G = aq
	goto aM
aN:
	if aV != 0 {
		goto k
	}
	if n&3 != 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if cW&31 == 5 {
		H = n
		goto aT
	}
k:
	goto aO
aP:
	m.StepsLeft = b - 1
	cY = Fn4447(m, n, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aZ = n
		a0 = 0
		goto j
	}
	ar = cY
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ar
	goto aS
aU:
	m.StepsLeft = b - 1
	c2 = Fn5987(m, ao, H)
	a = m.M
	b = m.StepsLeft
	aX = 1
	c3 = m.G1
	if c3 == aX {
		aZ = H
		a0 = aX
		goto j
	}
	aY = c2
	goto aV
aW:
	m.G0 = G + 16
	a1 = aY
	goto i
J:
	m.StepsLeft = b - 1
	dg = Fn5880(m, p)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = p
		h = t
		i = f
		j = d
		k = 4
		goto a
	}
	I = dg
	goto K
L:
	m.StepsLeft = b - 1
	Fn6879(m, c, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		g = I
		h = t
		i = f
		j = d
		k = 5
		goto a
	}
	goto M
N:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	at = base.B2i32(dl&1 == 0)
	goto O
P:
	if at == 0 {
		goto aX
	}
aY:
	T = t
	U = f
	V = d
	W = c + 16
	goto d
aZ:
	au = a2
	goto Q
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a2 != 0 {
		goto aZ
	}
	goto aY
R:
	av = 0
	do = m.G1
	if do == 2 {
		goto a0
	}
	a4 = av
	a5 = av
a1:
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	a6 = av
a3:
	dC = m.G1
	if dC == 0 {
		goto a4
	}
	J = a4
	K = a5
a5:
	dF = m.G1
	if dF == 0 {
		goto a6
	}
	L = J
a7:
	dH = m.G1
	a9 = 0
	if base.B2i32(dH == a9)|base.B2i32(a6 == a9) != 0 {
		goto a8
	}
	ba = L
a9:
	aw = ba
l:
	dK = m.G1
	if dK == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dU = m.G1
	if dU == 1 {
		g = au
		h = t
		i = f
		j = d
		k = 6
		goto a
	}
	o = bc
	goto S
a0:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a3)))
	du = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = dt
	a5 = du
	goto a1
bb:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = L
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = K
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bc = 0
	goto m
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	a6 = dB
	goto a3
a4:
	dD = m.G0
	a7 = dD - 16
	m.G0 = a7
	dE = *(*int32)(unsafe.Add(a, _consts[16]))
	J = dE
	K = a7
	goto a5
a6:
	if J == 0 {
		goto bc
	}
	dG = *(*int32)(unsafe.Add(a, _consts[17]))
	if dG == 0 {
		aw = J
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a8
	L = a8
	goto a7
bc:
	aw = 18637072
	goto l
a8:
	m.StepsLeft = b - 1
	dI = Fn7216(m, L)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bb
	}
	ba = dI
	goto a9
ba:
	m.G0 = K + 16
	bc = aw
	goto m
T:
	if o == 0 {
		goto n
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o+72))))
	if dW != 0 {
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o+73))))
	if dX == 0 {
		T = o
		U = f
		V = d
		W = c + 16
		goto d
	}
n:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bd = 0
	u = bd
	N = base.B2i32(dY&1 == bd)
	goto U
V:
	if N != 0 {
		v = u
		Q = o
		R = N
		S = d
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ax == 0 {
		v = u
		Q = o
		R = ax
		S = d
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	O = d0
	A = ax
	B = q + 12
	goto W
X:
	m.StepsLeft = b - 1
	d2 = Fn5818(m, A, O, B)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		g = u
		h = O
		i = A
		j = B
		k = 7
		goto a
	}
	P = d2
	goto Y
Z:
	if P == 0 {
		v = u
		Q = P
		R = A
		S = B
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = d5
	goto aa
ab:
	bf = v
	goto ac
ad:
	bg = v
	goto ae
af:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(W+78))))
	if d8&1 != 0 {
		goto b
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = base.B2i32(d9&64 == 0)
	goto ag
ah:
	ay = 0
	ec = m.G1
	if ec == 2 {
		goto bd
	}
	bi = ay
	bj = ay
be:
	ej = m.G1
	if ej == 2 {
		goto bf
	}
	bk = ay
bg:
	eq = m.G1
	if eq == 0 {
		goto bh
	}
	Y = bi
	Z = bj
bi:
	et = m.G1
	if et == 0 {
		goto bj
	}
	aa = Y
bk:
	ev = m.G1
	bn = 0
	if base.B2i32(ev == bn)|base.B2i32(bk == bn) != 0 {
		goto bl
	}
	bo = aa
bm:
	az = bo
o:
	ey = m.G1
	if ey == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eI = m.G1
	if eI == 1 {
		g = X
		h = T
		i = U
		j = V
		k = 8
		goto a
	}
	w = bq
	goto ai
bd:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = eh
	bj = ei
	goto be
bo:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aa
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = Z
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	bq = 0
	goto p
bf:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bk = ep
	goto bg
bh:
	er = m.G0
	bl = er - 16
	m.G0 = bl
	es = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = es
	Z = bl
	goto bi
bj:
	if Y == 0 {
		goto bp
	}
	eu = *(*int32)(unsafe.Add(a, _consts[17]))
	if eu == 0 {
		az = Y
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bm
	aa = bm
	goto bk
bp:
	az = 18637072
	goto o
bl:
	m.StepsLeft = b - 1
	ew = Fn7216(m, aa)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bo
	}
	bo = ew
	goto bm
bn:
	m.G0 = Z + 16
	bq = az
	goto p
aj:
	if w == 0 {
		goto q
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if eK != 0 {
		goto q
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if eL == 0 {
		ab = c + 16
		goto e
	}
q:
	goto ak
al:
	m.StepsLeft = b - 1
	eN = Fn1743(m, c, w)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		g = w
		h = T
		i = U
		j = V
		k = 9
		goto a
	}
	br = eN
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(ab+56))) = 0
	bs = ab + 78
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	eR = eQ & 254
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(eR)
	goto b
ao:
	m.G0 = q + 16
	m.StepsLeft = b
	return 0
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, l, b int32
	var n, E, F, G, r, aR, aS, aT, aU, aV, aW, aX, s, aY, aa, H int32
	var aZ, a0, a1, a2, a3, ab, a4, a5, ac, ad, a6, a7, a8, a9, ba, bb int32
	var bc, ae, bd, be, af, bf, t, u, bg, bh, ag, v, bi, ah, bj, bk int32
	var ai, I, bl, bm, bn, bo, bp, bq, br, aj, bs, bt, bu, ak, bv, i int32
	var bw, w, bx, al, J, K, by, am, bz, bA, L, bB, an, ao, x, y int32
	var bC, ap, aq, ar, f, bD, bE, bF, N, as, at, bG, O, au, P, j int32
	var Q, o, bH, bI, z, bJ, bK, A, av, bL, bM, bN, bO, bP, bQ, p int32
	var bR, bS, bT, bU, bV, B, aw, R, C, k, bW, bX, bY, bZ, b0, b1 int32
	var b2, S, b3, b4, D, b5, ax, b6, b7, d, b8, T, b9, ca, cb, ay int32
	var cc, cd, ce, cf, az, aA, aB, cg, ch, ci, cj, ck, cl, q, cm, cn int32
	var co, aC, cp, aD, aE, cq, U, V, W, X, Y, Z, cr, cs, ct, cu int32
	var cv, cw, g, cx, cy, cz int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto k
	}
	l = l0
	b = l1
	n = l2
	E = l3
	F = h
	G = h
	r = h
l:
	aR = m.G1
	if aR == 2 {
		goto m
	}
	s = h
n:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(s == aa) != 0 {
		goto o
	}
	i = G
p:
	bw = m.G1
	if bw != 0 {
		goto q
	}
	w = base.B2i32(b == 0)
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	K = w
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	L = K
e:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	ap = b
	aq = L
y:
	ar = ap
	f = aq
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	P = l
	j = ar
	Q = i
	o = r
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	av = o
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
	aD = j
F:
	aE = aD
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = aK
	b = aQ
	n = aL
	E = aM
	F = aN
	G = aO
	r = aP
	goto l
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = Z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Y
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 28
	m.StepsLeft = c
	return 0
m:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	s = aX
	goto n
o:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto I
	}
	ac = H
	ad = H
J:
	a6 = m.G1
	if a6 == 2 {
		goto K
	}
	ae = H
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	t = ac
	u = ad
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
	v = t
P:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(ae == ah) != 0 {
		goto Q
	}
	ai = v
R:
	I = ai
f:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bv = m.G1
	if bv == 1 {
		U = l
		V = b
		W = F
		X = G
		Y = r
		Z = 0
		goto b
	}
	i = ak
	goto p
I:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = a4
	ad = a5
	goto J
T:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = u
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	ak = 0
	goto g
K:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ae = bc
	goto L
M:
	be = m.G0
	af = be - 16
	m.G0 = af
	bf = *(*int32)(unsafe.Add(a, _consts[16]))
	t = bf
	u = af
	goto N
O:
	if t == 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	if bh == 0 {
		I = t
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ag
	v = ag
	goto P
U:
	I = 18637072
	goto f
Q:
	m.StepsLeft = c - 1
	bj = Fn7216(m, v)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto T
	}
	ai = bj
	goto R
S:
	m.G0 = u + 16
	ak = I
	goto g
q:
	w = F
	goto r
s:
	if w != 0 {
		L = w
		goto e
	}
	al = b & 3
	if al != 0 {
		L = al
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J != 0 {
		ar = b
		f = J
		goto z
	}
	K = J
	goto t
u:
	m.StepsLeft = c - 1
	Fn7114(m, b, n)
	a = m.M
	c = m.StepsLeft
	am = 1
	bz = m.G1
	if bz == am {
		U = l
		V = b
		W = K
		X = i
		Y = r
		Z = am
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	switch b {
	case 0:
		x = b
		y = 18652948
		goto c
	default:
	case 2:
		goto V
	case 6:
		goto W
	}
	an = b & 1
	if an != 0 {
		goto X
	}
	ao = 18654428
Y:
	x = an
	y = ao
c:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = x
	aq = bC
	goto y
W:
	x = b
	y = 18652944
	goto c
V:
	x = b
	y = 18652940
	goto c
X:
	ao = 18652876
	goto Y
A:
	if i == 0 {
		N = f
		goto h
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if bE != 1 {
		N = f
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	N = bF ^ f
h:
	as = base.I32_rem_u_s(n^int32(uint32(N)>>3), int32(1023))
	at = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if at != 0 {
		goto Z
	}
	O = 0
aa:
	au = *(*int32)(unsafe.Add(a, uint32(O+as<<2+744)))
	P = O
	j = au
	Q = as
	o = base.B2i32(au == 0)
	goto B
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(at+16)))
	O = bG
	goto aa
C:
	if o != 0 {
		A = o
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if f != bI {
		A = o
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if bJ&128 != 0 {
		A = z
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bK == n {
		aE = j
		goto G
	}
	A = z
d:
	av = A
	goto D
E:
	bM = m.G1
	if bM == 2 {
		goto ab
	}
	B = f
	aw = h
	R = Q
	C = E
	k = P
ac:
	bW = m.G1
	if bW == 2 {
		goto ad
	}
	S = h
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	D = aw
ag:
	b5 = m.G1
	ax = 0
	if base.B2i32(b5 == ax)|base.B2i32(S == ax) != 0 {
		goto ah
	}
	d = B
ai:
	b8 = m.G1
	if b8 != 0 {
		goto aj
	}
	T = base.B2i32(D == 0)
ak:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
am:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(S == 1) != 0 {
		goto an
	}
a:
	cd = m.G1
	if cd == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cp = m.G1
	if cp == 1 {
		U = P
		V = j
		W = f
		X = Q
		Y = av
		Z = 2
		goto b
	}
	aD = aC
	goto F
ab:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	B = bV
	aw = bU
	R = bS
	C = bT
	k = bR
	goto ac
j:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = D
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	aC = 0
	goto i
ad:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	S = b2
	goto ae
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	D = b4
	goto ag
ah:
	m.StepsLeft = c - 1
	b6 = Fn6969(m, C, B)
	a = m.M
	c = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		az = B
		aA = C
		aB = 0
		goto j
	}
	d = b6
	goto ai
aj:
	T = C
	goto ak
al:
	if T != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ca&64 != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto am
an:
	m.StepsLeft = c - 1
	Fn2819(m, D, d)
	a = m.M
	c = m.StepsLeft
	ay = 1
	cc = m.G1
	if cc == ay {
		az = d
		aA = T
		aB = ay
		goto j
	}
	goto a
ao:
	if d != 18012192 {
		goto ap
	}
aq:
	aC = d
	goto i
ap:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))))
	if ce == 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(R<<2+k+744))) = d
	goto aq
ar:
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = uint8(cf)
	goto as
H:
	m.StepsLeft = c
	return aE
}
func Fn6980(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, bP, bQ, bR, b int32
	var ao, aK, aL, G, e, aM, H, bS, bT, bU, bV, bW, bX, bY, x, bZ int32
	var b0, aN, I, n, o, b1, aO, y, aP, ap, J, z, b2, aq, aQ, ar int32
	var b3, aR, as, b4, b5, b6, b7, b8, aS, b9, ca, aT, aU, cb, cc, cd int32
	var ce, cf, cg, ch, aV, ci, cj, aW, ck, K, L, cl, cm, aX, N, cn int32
	var aY, co, cp, aZ, at, cq, cr, cs, ct, cu, cv, cw, a0, cx, cy, cz int32
	var a1, cA, h, cB, cC, a2, cD, a3, s, O, cE, P, cF, cG, Q, A int32
	var B, cH, cI, a4, cJ, R, cK, a5, cL, a6, a7, S, t, T, U, a8 int32
	var cM, a9, au, V, u, W, cN, ba, cO, i, cP, av, cQ, bb, bc, bd int32
	var be, p, j, q, r, cR, cS, aw, bf, bg, d, bh, ax, C, cT, bi int32
	var bj, bk, cU, ay, az, cV, aA, X, cW, aB, bl, bm, aC, v, cX, aD int32
	var cY, cZ, c0, c1, c2, bn, c3, c4, bo, bp, c5, c6, c7, c8, c9, da int32
	var db, bq, dc, dd, br, de, Y, Z, df, dg, bs, aa, dh, bt, di, dj int32
	var bu, aE, dk, dl, dm, dn, do, dp, dq, bv, dr, ds, dt, bw, du, f int32
	var dv, dw, dx, dy, bx, w, ab, dz, ac, dA, dB, ad, D, E, dC, dD int32
	var dE, ae, dF, by, dG, bz, bA, F, af, ag, ah, bB, dH, bC, aF, aG int32
	var aH, aI, dI, bD, bE, aJ, dJ, ai, aj, ak, al, am, an, dK, dL, dM int32
	var dN, dO, dP, k, dQ, dR, dS int32
	l = 0
	bF = m.G1
	if bF == 2 {
		goto o
	}
	b = l0
	ao = l1
	aK = l
	aL = l
	G = l
	e = l
	aM = l
	H = l
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	x = l
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	I = aK
	n = aL
	o = aM
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	ap = I
	J = n
	z = G
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	ar = J
x:
	b3 = m.G1
	aR = 0
	if base.B2i32(b3 == aR)|base.B2i32(x == aR) != 0 {
		goto y
	}
	h = ap
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	s = ar
	O = z
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	Q = h
	A = O
	B = e
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(x == 1) != 0 {
		goto E
	}
	R = Q
F:
	cK = m.G1
	if cK == 0 {
		goto G
	}
	a6 = R
	a7 = s
H:
	S = a6
	t = a7
	T = A
	U = B
c:
	if t != 0 {
		goto I
	}
	a8 = b + 16
J:
	cM = m.G1
	if cM != 0 {
		goto K
	}
	a9 = a8
L:
	au = t
	V = T
	u = U
	W = a9
e:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	bc = W
	bd = au
	be = V
N:
	p = bc
	j = bd
	q = be
	r = u
a:
	cR = m.G1
	cS = m.G1
	if cS != 0 {
		goto O
	}
	aw = base.B2i32(j&-3 == 0)
P:
	if aw != 0 {
		goto Q
	}
	bf = 1
R:
	if bf == 0 {
		aJ = b
		goto f
	}
	bg = aw
	d = j
	bh = q
	ax = r
	C = H
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cT = m.G1
	if cT == 0 {
		goto T
	}
	aA = bg
	X = bh
U:
	cW = m.G1
	if cW == 0 {
		goto V
	}
	aC = aA
	v = ax
W:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	f = X
Y:
	dv = m.G1
	if dv == 0 {
		goto Z
	}
	w = aC
	ab = C
aa:
	dz = m.G1
	if dz == 0 {
		goto ab
	}
	ad = f
	D = v
	E = ab
ac:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
	ae = ad
ae:
	dF = m.G1
	if dF == 0 {
		goto af
	}
	bz = w
	bA = ae
ag:
	F = bz
	af = bA
	ag = D
	ah = E
d:
	if F != 0 {
		goto ah
	}
	bB = d + 16
ai:
	dH = m.G1
	if dH != 0 {
		goto aj
	}
	bC = bB
ak:
	aF = af
	aG = ag
	aH = ah
	aI = bC
g:
	dI = m.G1
	if dI == 0 {
		goto al
	}
am:
	aJ = b
f:
	dJ = m.G1
	if dJ == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 32
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = bK
	ao = bR
	aK = bL
	aL = bM
	G = bN
	e = bO
	aM = bP
	H = bQ
	goto p
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = an
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = am
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 32
	m.StepsLeft = c
	return 0
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	x = bY
	goto r
s:
	b0 = m.G0
	aN = b0 - 16
	m.G0 = aN
	I = base.B2i32(b == 0)
	n = b
	o = aN
	goto t
u:
	if I != 0 {
		p = I
		j = n
		q = G
		r = e
		goto a
	}
	aO = n & 3
	if aO != 0 {
		p = aO
		j = n
		q = G
		r = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = base.B2i32(y&31 != 28)
	if y&31 != 28 {
		p = y
		j = n
		q = aP
		r = e
		goto a
	}
	ap = y
	J = base.B2i32(y&65536 == 0)
	z = aP
	goto v
w:
	if J == 0 {
		goto ao
	}
	aQ = J
ap:
	au = aQ
	V = z
	u = e
	W = b + 16
	goto e
aq:
	ar = aq
	goto x
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aq != 0 {
		goto aq
	}
	aQ = aq
	goto ap
y:
	as = 0
	b4 = m.G1
	if b4 == 2 {
		goto ar
	}
	aT = as
	aU = as
as:
	cb = m.G1
	if cb == 2 {
		goto at
	}
	aV = as
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	K = aT
	L = aU
aw:
	cl = m.G1
	if cl == 0 {
		goto ax
	}
	N = K
ay:
	cn = m.G1
	aY = 0
	if base.B2i32(cn == aY)|base.B2i32(aV == aY) != 0 {
		goto az
	}
	aZ = N
aA:
	at = aZ
h:
	cq = m.G1
	if cq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cA = m.G1
	if cA == 1 {
		ai = ap
		aj = ar
		ak = z
		al = e
		am = H
		an = 0
		goto b
	}
	h = a1
	goto z
ar:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = b9
	aU = ca
	goto as
aC:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = N
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = L
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	a1 = 0
	goto i
at:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aV = ch
	goto au
av:
	cj = m.G0
	aW = cj - 16
	m.G0 = aW
	ck = *(*int32)(unsafe.Add(a, _consts[16]))
	K = ck
	L = aW
	goto aw
ax:
	if K == 0 {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, _consts[17]))
	if cm == 0 {
		at = K
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	N = aX
	goto ay
aD:
	at = 18637072
	goto h
az:
	m.StepsLeft = c - 1
	co = Fn7216(m, N)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aC
	}
	aZ = co
	goto aA
aB:
	m.G0 = L + 16
	a1 = at
	goto i
A:
	if h == 0 {
		goto j
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if cC != 0 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if a2 == 0 {
		au = a2
		V = z
		u = e
		W = b + 16
		goto e
	}
j:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a3 = 0
	s = a3
	O = base.B2i32(cD&1 == a3)
	goto B
C:
	if O != 0 {
		S = h
		t = s
		T = O
		U = e
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cF = base.B2i32(P == 0)
	if P == 0 {
		S = h
		t = s
		T = P
		U = cF
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = cG
	A = P
	B = o + 8
	goto D
E:
	m.StepsLeft = c - 1
	cI = Fn5818(m, A, Q, B)
	a = m.M
	c = m.StepsLeft
	a4 = 1
	cJ = m.G1
	if cJ == a4 {
		ai = Q
		aj = s
		ak = A
		al = B
		am = H
		an = a4
		goto b
	}
	R = cI
	goto F
G:
	a5 = base.B2i32(R == 0)
	if R == 0 {
		S = a5
		t = s
		T = A
		U = B
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = a5
	a7 = cL
	goto H
I:
	a8 = t
	goto J
K:
	a9 = S
	goto L
M:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W+78))))
	cO = base.B2i32(ba&4 == 0)
	if ba&4 == 0 {
		p = cO
		j = b
		q = V
		r = u
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cP = base.B2i32(i == 0)
	if i == 0 {
		p = i
		j = b
		q = cP
		r = u
		goto a
	}
	av = i & 3
	if av != 0 {
		p = i
		j = b
		q = av
		r = u
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if cQ&31 == 2 {
		goto aE
	}
	bb = b
aF:
	bc = i
	bd = bb
	be = av
	goto N
aE:
	bb = i
	goto aF
O:
	aw = p
	goto P
Q:
	bf = cR
	goto R
T:
	bi = d & 3
	if bi != 0 {
		ay = bi
		az = d
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = base.B2i32(bj&31 != 28)
	if bj&31 != 28 {
		ay = bk
		az = d
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = bk
	az = cU
k:
	if az != ao {
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		aA = base.B2i32(cV&1 == 0)
		X = ay
		goto U
	}
	aJ = d
	goto f
V:
	if aA == 0 {
		goto aG
	}
	bm = ax
aH:
	aF = X
	aG = bm
	aH = C
	aI = d + 16
	goto g
aI:
	aC = bl
	v = aB
	goto W
aG:
	aB = d + 96
	bl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bl != 0 {
		goto aI
	}
	bm = aB
	goto aH
X:
	aD = 0
	cY = m.G1
	if cY == 2 {
		goto aJ
	}
	bo = aD
	bp = aD
aK:
	c5 = m.G1
	if c5 == 2 {
		goto aL
	}
	bq = aD
aM:
	dc = m.G1
	if dc == 0 {
		goto aN
	}
	Y = bo
	Z = bp
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
	aa = Y
aQ:
	dh = m.G1
	bt = 0
	if base.B2i32(dh == bt)|base.B2i32(bq == bt) != 0 {
		goto aR
	}
	bu = aa
aS:
	aE = bu
l:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	du = m.G1
	if du == 1 {
		ai = aC
		aj = d
		ak = X
		al = v
		am = C
		an = 2
		goto b
	}
	f = bw
	goto Y
aJ:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = c3
	bp = c4
	goto aK
aU:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = Z
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bw = 0
	goto m
aL:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bq = db
	goto aM
aN:
	dd = m.G0
	br = dd - 16
	m.G0 = br
	de = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = de
	Z = br
	goto aO
aP:
	if Y == 0 {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, _consts[17]))
	if dg == 0 {
		aE = Y
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bs
	aa = bs
	goto aQ
aV:
	aE = 18637072
	goto l
aR:
	m.StepsLeft = c - 1
	di = Fn7216(m, aa)
	a = m.M
	c = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aU
	}
	bu = di
	goto aS
aT:
	m.G0 = Z + 16
	bw = aE
	goto m
Z:
	if f == 0 {
		goto n
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if dw != 0 {
		goto n
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if dx == 0 {
		aF = f
		aG = v
		aH = C
		aI = d + 16
		goto g
	}
n:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bx = 0
	w = bx
	ab = base.B2i32(dy&1 == bx)
	goto aa
ab:
	if ab != 0 {
		F = w
		af = f
		ag = v
		ah = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	dA = base.B2i32(ac == 0)
	if ac == 0 {
		F = w
		af = f
		ag = ac
		ah = dA
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = dB
	D = ac
	E = o + 12
	goto ac
ad:
	m.StepsLeft = c - 1
	dD = Fn5818(m, D, ad, E)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ai = w
		aj = d
		ak = ad
		al = D
		am = E
		an = 3
		goto b
	}
	ae = dD
	goto ae
af:
	by = base.B2i32(ae == 0)
	if ae == 0 {
		F = w
		af = by
		ag = D
		ah = E
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = dG
	bA = by
	goto ag
ah:
	bB = F
	goto ai
aj:
	bC = d
	goto ak
al:
	bD = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bE = bD & -3
	if bE != 0 {
		bg = bE
		d = bD
		bh = aF
		ax = aG
		C = aH
		goto S
	}
	goto am
an:
	m.G0 = o + 16
	m.StepsLeft = c
	return aJ
}
func Fn7051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bI, bJ, bK, bL, bM, f, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, c, l, n, i, j, P, ah, aV, aW, aX, ai, aY, bZ int32
	var b0, b1, b2, b3, b4, b5, o, b6, b7, aj, aZ, b8, I, Q, t, ak int32
	var b9, a0, d, J, ca, a1, cb, R, S, cc, a2, K, cd, ce, cf, cg int32
	var ch, p, ci, cj, ck, cl, cm, cn, co, al, L, am, a3, a4, T, U int32
	var cp, cq, cr, cs, ct, cu, cv, V, cw, cx, a5, W, X, cy, cz, Y int32
	var cA, a6, a7, cB, cC, N, cD, a8, Z, cE, a9, cF, ba, cG, u, cH int32
	var bb, cI, bc, an, ao, cJ, cK, cL, ap, cM, aq, ar, as, at, au, cN int32
	var cO, cP, cQ, cR, cS, q, cT, cU, cV, bd, cW, be, e, k, cX, cY int32
	var bf, cZ, bg, bh, O, aa, bi, av, ab, c0, c1, bj, c2, g, c3, c4 int32
	var ac, ad, bk, c5, c6, bl, bm, aw, ax, c7, c8, c9, ay, da, db, az int32
	var dc, bn, bo, bp, dd, aA, aB, aC, aD, aE, aF, de, bq, df, dg, dh int32
	var di, dj, br, dk, dl, aG, bs, dm, dn, do, dp, dq, dr, ds, bt, dt int32
	var du, ae, dv, aH, aI, dw, bu, dx, dy, dz, dA, dB, dC, dD, dE, bv int32
	var dF, dG, dH, dI, dJ, aJ, aK, af, aL, aM, aN, dK, bw, dL, dM, dN int32
	var dO, dP, bx, dQ, dR, aO, by, dS, dT, dU, dV, dW, dX, dY, bz, dZ int32
	var d0, ag, d1, aP, aQ, d2, bA, d3, d4, d5, d6, d7, d8, d9, ea, bB int32
	var eb, ec, ed, ee, ef, v, w, x, y, r, z, eg, bC, bD, aR, bE int32
	var aS, aT, bF, bG, bH, eh, aU, ei, ej, ek, A, B, C, D, E, F int32
	var G, H, el, em, en, eo, ep, eq, h, er, es, et int32
	s = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	c = l0
	l = l1
	n = l2
	i = l3
	j = l4
	P = l5
	ah = l6
	aV = s
	aW = s
	aX = s
	ai = s
	aY = s
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	o = s
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	I = aV
	Q = aW
	t = aX
	ak = aY
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	d = Q
	J = ai
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	R = I
	S = J
r:
	cc = m.G1
	a2 = 0
	if base.B2i32(cc == a2)|base.B2i32(o == a2) != 0 {
		goto s
	}
	be = R
t:
	e = be
	k = S
u:
	cX = m.G1
	if cX == 0 {
		goto v
	}
	av = n
	ab = i
w:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	g = ab
y:
	c3 = m.G1
	if c3 == 0 {
		goto z
	}
	aw = av
	ax = j
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	ay = c
C:
	da = m.G1
	if da == 0 {
		goto D
	}
	aA = ay
	aB = aw
	aC = g
	aD = ax
	aE = e
	aF = k
E:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	aJ = aA
	aK = aB
	af = aC
	aL = aD
	aM = aE
	aN = aF
I:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	v = aJ
	w = aK
	x = af
	y = aL
	r = aM
	z = aN
b:
	eg = m.G1
	if eg == 0 {
		goto M
	}
	bC = x
	bD = y
N:
	aR = v
	bE = w
	aS = bC
	aT = bD
	bF = r
	bG = d
	bH = z
O:
	eh = m.G1
	if eh != 0 {
		goto P
	}
	aU = P | 32
Q:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 48
	bM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bN
	l = bY
	n = bO
	i = bP
	j = bQ
	P = bR
	ah = bS
	aV = bT
	aW = bU
	aX = bV
	ai = bW
	aY = bX
	goto j
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = H
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ak
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 48
	m.StepsLeft = b
	return 0
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	o = b5
	goto l
m:
	b7 = m.G0
	aj = b7 - 16
	m.G0 = aj
	*(*uint8)(unsafe.Add(a, uint32(c+85))) = uint8(P)
	aZ = c + 80
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	I = aj
	Q = base.B2i32(n == 2961)
	t = aj
	ak = b8
	goto n
o:
	if Q != 0 {
		aR = c
		bE = n
		aS = i
		aT = j
		bF = I
		bG = Q
		bH = ai
		goto O
	}
	a0 = i + 1
	d = a0
	J = base.B2i32(255 < uint32(a0))
	goto p
q:
	if J == 0 {
		goto U
	}
	cb = base.B2i32(1073741824 <= uint32(d))
	if 1073741824 <= uint32(d) {
		aA = c
		aB = n
		aC = i
		aD = j
		aE = cb
		aF = J
		goto E
	}
	R = t + 12
	S = d << 2
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	a1 = I - (d<<2+15)&-16
	m.G0 = a1
	e = a1
	k = J
	goto u
s:
	K = 0
	cd = m.G1
	if cd == 2 {
		goto V
	}
	al = R
	L = S
	am = 1
	a3 = K
	a4 = K
	T = K
	U = K
W:
	cp = m.G1
	if cp == 2 {
		goto X
	}
	V = K
Y:
	cw = m.G1
	if cw == 0 {
		goto Z
	}
	W = a3
	X = a4
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	Y = al
ac:
	cA = m.G1
	a6 = 0
	if base.B2i32(cA == a6)|base.B2i32(V == a6) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	N = Y
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	Z = W
ai:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(V == 1) != 0 {
		goto aj
	}
	u = Z
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	an = T
	ao = U
am:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(V == 2) != 0 {
		goto an
	}
	ap = N
ao:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = m.G1
	if cW == 1 {
		A = c
		B = n
		C = i
		D = j
		E = R
		F = d
		G = S
		H = 0
		goto a
	}
	be = bd
	goto t
V:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	cj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+24))
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = ci
	L = co
	am = cj
	a3 = ck
	a4 = cl
	T = cm
	U = cn
	goto W
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = au
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = at
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	bd = 0
	goto e
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	V = cv
	goto Y
Z:
	cx = m.G0
	a5 = cx - 16
	m.G0 = a5
	W = base.B2i32(0 <= L)
	X = a5
	goto aa
ab:
	if W != 0 {
		N = al
		goto ag
	}
	cz = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = cz
	goto ac
ad:
	a7 = 0
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16936162, a7)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aq = Y
		ar = W
		as = T
		at = U
		au = a7
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a8
	Z = a8
	goto ai
aj:
	a9 = 0
	m.StepsLeft = b - 1
	cF = Fn2811(m, Z, a9, 32794, 1610612736, a9, 16)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cG = m.G1
	if cG == ba {
		aq = N
		ar = Z
		as = T
		at = U
		au = ba
		goto d
	}
	u = cF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	bb = u + 12
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cI)
	bc = u + 4
	*(*int64)(unsafe.Add(a, uint32(bc))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	an = bb
	ao = bc
	goto am
an:
	m.StepsLeft = b - 1
	cK = Fn2944(m, L)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = N
		ar = u
		as = an
		at = ao
		au = 2
		goto d
	}
	ap = cK
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = L
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	m.G0 = X + 16
	bd = ap
	goto e
v:
	if n&1 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cY = Fn6298(m, n)
	a = m.M
	b = m.StepsLeft
	bf = cY
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	cZ = base.B2i32(1073741824 <= uint32(i))
	if 1073741824 <= uint32(i) {
		aJ = c
		aK = cZ
		af = i
		aL = j
		aM = e
		aN = k
		goto I
	}
	if i == 0 {
		goto f
	}
	bg = i << 2
	if bg == 0 {
		goto f
	}
	base.MemoryCopy(m, e+4, j, bg)
f:
	if l == 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	O = l + 4
c:
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	bi = base.B2i32(aa == 0)
	if aa == 0 {
		v = c
		w = bi
		x = aa
		y = j
		r = e
		z = k
		goto b
	}
	av = bi
	ab = aa
	goto w
aq:
	bf = n<<8 | 14
	goto ar
g:
	switch l {
	case 0:
		O = 18652948
		goto c
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if l&1 != 0 {
		goto au
	}
	bh = 18654428
av:
	O = bh
	goto c
at:
	O = 18652944
	goto c
as:
	O = 18652940
	goto c
au:
	bh = 18652876
	goto av
x:
	m.StepsLeft = b - 1
	c1 = Fn6971(m, ab, 2961, 0)
	a = m.M
	b = m.StepsLeft
	bj = 1
	c2 = m.G1
	if c2 == bj {
		A = c
		B = av
		C = ab
		D = j
		E = e
		F = d
		G = k
		H = bj
		goto a
	}
	g = c1
	goto y
z:
	c4 = base.B2i32(g == 0)
	if g == 0 {
		v = c
		w = c4
		x = g
		y = j
		r = e
		z = k
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ad = base.B2i32(ac == 0)
	if ac == 0 {
		v = c
		w = ac
		x = g
		y = ad
		r = e
		z = k
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c5 = base.B2i32(bk&15 == 7)
	if bk&15 == 7 {
		v = c
		w = c5
		x = g
		y = ad
		r = e
		z = k
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bl = c6 & 16
	if bl != 0 {
		v = c
		w = bl
		x = g
		y = ad
		r = e
		z = k
		goto b
	}
	bm = c + 80
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	aw = bm
	ax = ad
	goto A
B:
	m.StepsLeft = b - 1
	c8 = Fn6996(m, c, l, 2961, d, e, g, ah)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		A = c
		B = aw
		C = g
		D = ax
		E = e
		F = d
		G = k
		H = 2
		goto a
	}
	ay = c8
	goto C
D:
	db = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if db != 0 {
		goto aw
	}
ax:
	m.G0 = t + 16
	m.StepsLeft = b
	return ay
aw:
	az = t + 12
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if dc == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = bo
	if bn == bo {
		goto h
	}
	bp = bn + 4
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, dd)
	a = m.M
	b = m.StepsLeft
h:
	goto ax
F:
	bq = 0
	df = m.G1
	if df == 2 {
		goto ay
	}
	aG = d
	bs = bq
az:
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	bt = bq
aB:
	dt = m.G1
	if dt == 0 {
		goto aC
	}
	aH = aG
	aI = bs
aD:
	dw = m.G1
	bu = 0
	if base.B2i32(dw == bu)|base.B2i32(bt == bu) != 0 {
		goto aE
	}
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
aH:
	dI = m.G1
	if dI == 1 {
		A = aA
		B = aB
		C = aC
		D = aD
		E = aE
		F = d
		G = aF
		H = 3
		goto a
	}
	goto G
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(br)))
	dl = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aG = dk
	bs = dl
	goto az
aI:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aH
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aI
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto aH
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bt = ds
	goto aB
aC:
	du = m.G0
	ae = du - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 4
	dv = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = dv
	aI = ae
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, aH, 16929902, aI)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bw = 0
	dL = m.G1
	if dL == 2 {
		goto aJ
	}
	aO = 4
	by = bw
aK:
	dS = m.G1
	if dS == 2 {
		goto aL
	}
	bz = bw
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
	aP = aO
	aQ = by
aO:
	d2 = m.G1
	bA = 0
	if base.B2i32(d2 == bA)|base.B2i32(bz == bA) != 0 {
		goto aP
	}
aQ:
	d4 = m.G1
	if d4 == 0 {
		goto aR
	}
aS:
	ee = m.G1
	if ee == 1 {
		A = aJ
		B = aK
		C = af
		D = aL
		E = aM
		F = d
		G = aN
		H = 4
		goto a
	}
	goto K
aJ:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aO = dQ
	by = dR
	goto aK
aT:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aP
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aQ
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto aS
aL:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bz = dY
	goto aM
aN:
	d0 = m.G0
	ag = d0 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	d1 = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = d1
	aQ = ag
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2345(m, aP, 16929902, aQ)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bC = d
	bD = r
	goto N
P:
	aU = bE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn7176(m, aR, aS, aT, l, aU)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		A = aR
		B = aU
		C = aS
		D = aT
		E = bF
		F = bG
		G = bH
		H = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bN, bO, bP, bQ, bR, f, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, e, o, W, l, d, an, Q, k, ao, aU, aV int32
	var aW, aX, aY, b6, b7, b8, b9, ca, cb, cc, p, cd, ce, ap, aZ, a0 int32
	var a1, a2, cf, a3, a4, c, X, i, aq, ar, cg, a5, ch, ci, q, cj int32
	var r, ck, a6, a7, cl, n, cm, cn, a8, co, h, cp, x, cq, cr, a9 int32
	var R, j, y, cs, ba, Y, Z, ct, S, cu, cv, cw, cx, cy, s, cz int32
	var cA, cB, cC, cD, cE, cF, as, T, at, bb, bc, aa, ab, cG, cH, cI int32
	var cJ, cK, cL, cM, ac, cN, cO, bd, ad, ae, cP, cQ, af, cR, be, bf int32
	var cS, cT, U, cU, bg, ag, cV, bh, cW, bi, cX, z, cY, bj, cZ, bk int32
	var au, av, c0, c1, c2, aw, c3, ax, ay, az, aA, aB, c4, c5, c6, c7 int32
	var c8, c9, t, da, db, dc, bl, dd, bm, ah, u, de, df, bn, V, dg int32
	var bo, aC, aD, bp, dh, bq, ai, aj, aE, aF, di, dj, dk, br, dl, aG int32
	var dm, bs, bt, bu, dn, A, B, C, D, v, E, F, do, aH, aI, aJ int32
	var aK, ak, aL, aM, dp, bv, dq, dr, ds, dt, du, bw, dv, dw, aN, bx int32
	var dx, dy, dz, dA, dB, dC, dD, by, dE, dF, al, dG, aO, aP, dH, bz int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, bA, dQ, dR, dS, dT, dU, bB, bC int32
	var aQ, bD, bE, bF, bG, dV, bH, dW, dX, dY, dZ, d0, bI, d1, d2, aR int32
	var bJ, d3, d4, d5, d6, d7, d8, d9, bK, ea, eb, am, ec, aS, aT, ed int32
	var bL, ee, ef, eg, eh, ei, ej, ek, el, bM, em, en, eo, ep, eq, G int32
	var H, I, J, K, L, N, O, P, er, es, et, eu, ev, ew, g, ex int32
	var ey, ez int32
	w = 0
	bN = m.G1
	if bN == 2 {
		goto g
	}
	e = l0
	o = l1
	W = l2
	l = l3
	d = l4
	an = l5
	Q = l6
	k = l7
	ao = l8
	aU = w
	aV = w
	aW = w
	aX = w
	aY = w
h:
	b6 = m.G1
	if b6 == 2 {
		goto i
	}
	p = w
j:
	cd = m.G1
	if cd == 0 {
		goto k
	}
	c = aU
	X = aV
	i = aW
	aq = aX
	ar = aY
l:
	cg = m.G1
	a5 = 0
	if base.B2i32(cg == a5)|base.B2i32(p == a5) != 0 {
		goto m
	}
	q = X
n:
	cj = m.G1
	if cj != 0 {
		goto o
	}
	r = base.B2i32(q&-3 == 0)
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	n = Q
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	h = o
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	R = n
	j = k
	y = q
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	Y = R
	Z = i
x:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	bm = Z
z:
	ah = Y
	u = bm
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	ai = e
	aj = h
	aE = d
	aF = y
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	br = j
E:
	dl = m.G1
	if dl == 0 {
		goto F
	}
G:
	A = ai
	B = aj
	C = aE
	D = ah
	v = br
	E = aF
	F = u
b:
	do = m.G1
	if do == 0 {
		goto H
	}
	aH = A
	aI = B
	aJ = C
	aK = D
	ak = v
	aL = E
	aM = F
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(p == 4) != 0 {
		goto J
	}
K:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	bB = aH
	bC = aI
	aQ = aJ
	bD = aK
	bE = ak
	bF = aL
	bG = aM
M:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(p == 5) != 0 {
		goto N
	}
O:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 56
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = bS
	o = b5
	W = bT
	l = bU
	d = bV
	an = bW
	Q = bX
	k = bY
	ao = bZ
	aU = b0
	aV = b1
	aW = b2
	aX = b3
	aY = b4
	goto h
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = P
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ar
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 56
	m.StepsLeft = b
	return 0
i:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	p = cc
	goto j
k:
	ce = m.G0
	ap = ce - 48
	m.G0 = ap
	aZ = l & 1
	a0 = 0
	a1 = base.B2i32(aZ == a0)
	if a1 == a0 {
		goto Q
	}
	m.StepsLeft = b - 1
	cf = Fn6298(m, l)
	a = m.M
	b = m.StepsLeft
	a3 = a1
	a4 = cf
R:
	c = ap
	X = a4
	i = ap
	aq = a3
	ar = aZ
	goto l
Q:
	a2 = l << 8
	a3 = a2
	a4 = a2 | 14
	goto R
m:
	m.StepsLeft = b - 1
	ch = Fn7086(m, e, o, W, X, 6)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		G = e
		H = o
		I = d
		J = Q
		K = k
		L = X
		N = i
		O = aq
		P = 0
		goto a
	}
	q = ch
	goto n
o:
	r = aq
	goto p
q:
	if r != 0 {
		A = e
		B = o
		C = d
		D = Q
		v = k
		E = q
		F = i
		goto b
	}
	a6 = 0
	if q != 10 {
		goto S
	}
	a7 = a6
T:
	cl = base.B2i32(a6 < Q) | a7
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cl)
	n = c + 12
	goto r
S:
	a7 = 2
	goto T
s:
	m.StepsLeft = b - 1
	cn = Fn6971(m, o, 2961, n)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	co = m.G1
	if co == a8 {
		G = e
		H = o
		I = d
		J = n
		K = k
		L = q
		N = i
		O = r
		P = a8
		goto a
	}
	h = cn
	goto t
u:
	if h == 0 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = q
		F = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if x == 0 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = x
		F = i
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cq&15 == 7 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = x
		F = i
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if cr&16 != 0 {
		A = e
		B = h
		C = d
		D = n
		v = k
		E = x
		F = i
		goto b
	}
	a9 = d + 1
	R = base.B2i32(255 < uint32(a9))
	j = a9
	y = x
	goto v
w:
	if R == 0 {
		goto U
	}
	if 1073741824 <= uint32(j) {
		aH = e
		aI = h
		aJ = d
		aK = R
		ak = j
		aL = y
		aM = i
		goto I
	}
	Y = j << 2
	Z = c + 8
	goto x
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ba = i - (j<<2+15)&-16
	m.G0 = ba
	ah = R
	u = ba
	goto A
y:
	S = 0
	cu = m.G1
	if cu == 2 {
		goto V
	}
	as = Z
	T = Y
	at = 1
	bb = S
	bc = S
	aa = S
	ab = S
W:
	cG = m.G1
	if cG == 2 {
		goto X
	}
	ac = S
Y:
	cN = m.G1
	if cN == 0 {
		goto Z
	}
	ad = bb
	ae = bc
aa:
	cP = m.G1
	if cP == 0 {
		goto ab
	}
	af = as
ac:
	cR = m.G1
	be = 0
	if base.B2i32(cR == be)|base.B2i32(ac == be) != 0 {
		goto ad
	}
ae:
	cT = m.G1
	if cT == 0 {
		goto af
	}
	U = af
ag:
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	ag = ad
ai:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ac == 1) != 0 {
		goto aj
	}
	z = ag
ak:
	cY = m.G1
	if cY == 0 {
		goto al
	}
	au = aa
	av = ab
am:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ac == 2) != 0 {
		goto an
	}
	aw = U
ao:
	c3 = m.G1
	if c3 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dd = m.G1
	if dd == 1 {
		G = e
		H = h
		I = d
		J = Y
		K = j
		L = y
		N = Z
		O = r
		P = 2
		goto a
	}
	bm = bl
	goto z
V:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 28
	cy = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	as = cz
	T = cF
	at = cA
	bb = cB
	bc = cC
	aa = cD
	ab = cE
	goto W
c:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aB
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aA
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 28
	bl = 0
	goto d
X:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ac = cM
	goto Y
Z:
	cO = m.G0
	bd = cO - 16
	m.G0 = bd
	ad = base.B2i32(0 <= T)
	ae = bd
	goto aa
ab:
	if ad != 0 {
		U = as
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	af = cQ
	goto ac
ad:
	bf = 0
	m.StepsLeft = b - 1
	Fn2345(m, af, 16936162, bf)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ax = af
		ay = ad
		az = aa
		aA = ab
		aB = bf
		goto c
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bg
	ag = bg
	goto ai
aj:
	bh = 0
	m.StepsLeft = b - 1
	cW = Fn2811(m, ag, bh, 32794, 1610612736, bh, 16)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cX = m.G1
	if cX == bi {
		ax = U
		ay = ag
		az = aa
		aA = ab
		aB = bi
		goto c
	}
	z = cW
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	bj = z + 12
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(cZ)
	bk = z + 4
	*(*int64)(unsafe.Add(a, uint32(bk))) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	au = bj
	av = bk
	goto am
an:
	m.StepsLeft = b - 1
	c1 = Fn2944(m, T)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ax = U
		ay = z
		az = au
		aA = av
		aB = 2
		goto c
	}
	aw = c1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = T
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(at)
	m.G0 = ae + 16
	bl = aw
	goto d
B:
	if ar != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	df = Fn6298(m, l)
	a = m.M
	b = m.StepsLeft
	bn = df
ar:
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if 1073741824 <= uint32(d) {
		bB = e
		bC = h
		aQ = d
		bD = ah
		bE = j
		bF = y
		bG = u
		goto M
	}
	if d == 0 {
		aC = d
		aD = y
		goto e
	}
	V = d << 2
	dg = base.B2i32(V == 0)
	if V == 0 {
		aC = dg
		aD = V
		goto e
	}
	bo = u + 4
	base.MemoryCopy(m, bo, an, V)
	aC = bo
	aD = V
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(e+85))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp
	dh = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	bq = c + 12
	ai = bq
	aj = bq
	aE = aC
	aF = aD
	goto C
aq:
	bn = l<<8 | 14
	goto ar
D:
	m.StepsLeft = b - 1
	dj = Fn2498(m, 4053, aj, 4054, ai, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		G = ai
		H = aj
		I = aE
		J = ah
		K = j
		L = aF
		N = u
		O = r
		P = 3
		goto a
	}
	br = dj
	goto E
F:
	aG = c + 8
	dm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dm == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = bt
	if bs == bt {
		goto f
	}
	bu = bs + 4
	dn = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, dn)
	a = m.M
	b = m.StepsLeft
f:
	goto G
H:
	m.G0 = c + 48
	m.StepsLeft = b
	return v
J:
	bv = 0
	dq = m.G1
	if dq == 2 {
		goto as
	}
	aN = ak
	bx = bv
at:
	dx = m.G1
	if dx == 2 {
		goto au
	}
	by = bv
av:
	dE = m.G1
	if dE == 0 {
		goto aw
	}
	aO = aN
	aP = bx
ax:
	dH = m.G1
	bz = 0
	if base.B2i32(dH == bz)|base.B2i32(by == bz) != 0 {
		goto ay
	}
az:
	dJ = m.G1
	if dJ == 0 {
		goto aA
	}
aB:
	dT = m.G1
	if dT == 1 {
		G = aH
		H = aI
		I = aJ
		J = aK
		K = ak
		L = aL
		N = aM
		O = r
		P = 4
		goto a
	}
	goto K
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bw)))
	dw = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aN = dv
	bx = dw
	goto at
aC:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aO
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aP
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto aB
au:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	by = dD
	goto av
aw:
	dF = m.G0
	al = dF - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al))) = aN
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 4
	dG = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = dG
	aP = al
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16929902, aP)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bH = 0
	dW = m.G1
	if dW == 2 {
		goto aD
	}
	aR = 4
	bJ = bH
aE:
	d3 = m.G1
	if d3 == 2 {
		goto aF
	}
	bK = bH
aG:
	ea = m.G1
	if ea == 0 {
		goto aH
	}
	aS = aR
	aT = bJ
aI:
	ed = m.G1
	bL = 0
	if base.B2i32(ed == bL)|base.B2i32(bK == bL) != 0 {
		goto aJ
	}
aK:
	ef = m.G1
	if ef == 0 {
		goto aL
	}
aM:
	ep = m.G1
	if ep == 1 {
		G = bB
		H = bC
		I = aQ
		J = bD
		K = bE
		L = bF
		N = bG
		O = r
		P = 5
		goto a
	}
	goto O
aD:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aR = d1
	bJ = d2
	goto aE
aN:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aS
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aT
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	goto aM
aF:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bK = d9
	goto aG
aH:
	eb = m.G0
	am = eb - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am))) = aR
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aQ
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = ec
	aT = am
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, aS, 16929902, aT)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bc, bd, be, bf, bg, c, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, h, T, U, V, y, W, av, G, aw, ax, ay int32
	var z, A, X, bv, bw, bx, by, bz, bA, bB, j, bC, bD, Y, Z, az int32
	var bE, aa, o, k, ab, bF, aA, ac, ad, bG, bH, bI, bJ, bK, B, bL int32
	var bM, bN, bO, bP, bQ, H, ae, af, ag, ah, ai, bR, bS, bT, bU, bV int32
	var bW, bX, bY, aB, aj, bZ, b0, aC, b1, b2, b3, b4, b5, b6, b7, C int32
	var b8, b9, ca, aD, cb, l, cc, cd, f, ce, aE, cf, cg, ch, ci, cj int32
	var ak, ck, cl, cm, al, am, an, cn, co, cp, cq, cr, cs, ct, aF, cu int32
	var I, cv, aG, cw, cx, aH, cy, cz, cA, cB, cC, cD, cE, ao, cF, cG int32
	var cH, aI, aJ, cI, e, cJ, J, cK, ap, K, cL, cM, cN, aK, cO, aL int32
	var aM, aq, ar, cP, cQ, aN, cR, aO, L, N, cS, aP, cT, as, cU, cV int32
	var aQ, O, cW, aR, aS, aT, aU, aV, i, D, n, E, F, cX, aW, aX int32
	var aY, aZ, at, cY, cZ, c0, P, c1, c2, c3, c4, Q, R, c5, c6, S int32
	var c7, c8, c9, a0, da, a1, a2, a3, db, a4, dc, dd, de, df, dg, dh int32
	var di, a5, dj, dk, dl, dm, dn, do, dp, a6, dq, dr, a7, a8, au, ds int32
	var a9, ba, dt, du, dv, dw, dx, dy, dz, bb, dA, dB, dC, dD, dE, dF int32
	var dG, p, q, r, s, t, u, v, w, x, dH, dI, dJ, dK, dL, dM int32
	var d, dN, dO, dP int32
	_ = c8
	g = 0
	bc = m.G1
	if bc == 2 {
		goto e
	}
	h = l0
	T = l1
	U = l2
	V = l3
	y = l4
	W = l5
	av = g
	G = g
	aw = g
	ax = g
	ay = g
	z = g
	A = g
	X = g
f:
	bv = m.G1
	if bv == 2 {
		goto g
	}
	j = g
h:
	bC = m.G1
	if bC == 0 {
		goto i
	}
	aa = av
	o = aw
	k = ax
	ab = ay
j:
	bF = m.G1
	aA = 0
	if base.B2i32(bF == aA)|base.B2i32(j == aA) != 0 {
		goto k
	}
	l = X
l:
	cc = m.G1
	if cc == 0 {
		goto m
	}
	f = aa
n:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	e = y
p:
	cJ = m.G1
	if cJ != 0 {
		goto q
	}
	J = base.B2i32(f == 0)
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	K = J
t:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	cN = m.G1
	if cN == 0 {
		aq = f
		ar = K
		goto b
	}
	aK = K
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	aM = f
y:
	aq = aM
	ar = aK
b:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	L = aq
	N = ar
A:
	cS = m.G1
	if N != 0 {
		goto B
	}
	aP = 1
C:
	if aP != 0 {
		goto D
	}
	O = e
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	i = L
	D = N
	n = o
	E = z
	F = A
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	at = O
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	P = at
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	Q = h
	R = D
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	S = Q
O:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	a0 = S
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	a1 = a0
	a2 = P
	a3 = R
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	dG = m.G1
	if dG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 56
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bh
	T = bu
	U = bi
	V = bj
	y = bk
	W = bl
	av = bm
	G = bn
	aw = bo
	ax = bp
	ay = bq
	z = br
	A = bs
	X = bt
	goto f
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = x
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 56
	m.StepsLeft = b
	return 0
g:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = bB
	goto h
i:
	bD = m.G0
	Y = bD - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	az = Z + 8
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = az
	o = bE
	k = Z
	ab = Y
	goto j
k:
	ac = 2
	ad = 0
	bG = m.G1
	if bG == ac {
		goto X
	}
	H = ac
	ae = y
	af = y
	ag = ac
	ah = ad
	ai = ad
Y:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	aB = ad
aa:
	if base.B2i32(bR == 0)|base.B2i32(aB == 0) != 0 {
		goto ab
	}
	aC = H
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		p = h
		q = y
		r = aa
		s = G
		t = o
		u = z
		v = A
		w = X
		x = 0
		goto a
	}
	l = aD
	goto l
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	H = bL
	ae = bM
	af = bN
	ag = bO
	ah = bP
	ai = bQ
	goto Y
ae:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aj
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	aD = 0
	goto c
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto aa
ab:
	aj = 0
	m.StepsLeft = b - 1
	bZ = Fn4009(m, H, ae, af, ag, aj, ah, aj, ai, 18620168, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ae
	}
	aC = bZ
	goto ac
ad:
	aD = aC
	goto c
m:
	cd = *(*int32)(unsafe.Add(a, _consts[89]))
	f = cd
	goto n
o:
	aE = 2
	cf = m.G1
	if cf == aE {
		goto af
	}
	al = 1
	am = aE
	an = 20
ag:
	cn = m.G1
	if cn == 2 {
		goto ah
	}
	aF = 0
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
	I = al
ak:
	cv = m.G1
	aG = 0
	if base.B2i32(cv == aG)|base.B2i32(aF == aG) != 0 {
		goto al
	}
	aH = I
am:
	cy = m.G1
	if cy == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = 1
	cI = m.G1
	if cI == aJ {
		p = h
		q = y
		r = f
		s = G
		t = o
		u = z
		v = A
		w = l
		x = aJ
		goto a
	}
	e = aI
	goto p
af:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = ck
	am = cl
	an = cm
	goto ag
ao:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = I
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aI = 0
	goto d
ah:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aF = ct
	goto ai
aj:
	I = al<<12 | 0 | 26
	goto ak
al:
	m.StepsLeft = b - 1
	cw = Fn2815(m, am, I, an)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ao
	}
	aH = cw
	goto am
an:
	aI = aH
	goto d
q:
	J = G
	goto r
s:
	if J != 0 {
		aK = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	ap = f & 3
	if ap != 0 {
		aq = f
		ar = ap
		goto b
	}
	K = ap
	goto t
u:
	m.StepsLeft = b - 1
	Fn2819(m, e, f)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = h
		q = e
		r = f
		s = K
		t = o
		u = z
		v = A
		w = l
		x = 2
		goto a
	}
	goto v
x:
	aL = e + 8
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto y
z:
	cQ = 2
	*(*uint8)(unsafe.Add(a, uint32(e+16))) = uint8(cQ)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aN
	cR = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(cR+156)))
	L = aO
	N = base.B2i32(aO == aN)
	goto A
B:
	aP = cS
	goto C
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 3) != 0 {
		goto ap
	}
	aQ = e
aq:
	O = aQ
	goto E
ap:
	as = 0
	m.StepsLeft = b - 1
	cU = Fn6943(m, L, 2, as, e, as, as)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = h
		q = e
		r = L
		s = N
		t = o
		u = z
		v = A
		w = l
		x = 3
		goto a
	}
	aQ = cU
	goto aq
F:
	aR = k + 8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = 28
	aU = aS - aT
	aV = *(*int32)(unsafe.Add(a, uint32(o+4)))
	i = aS
	D = aR
	n = aV
	E = aU
	F = base.B2i32(uint32(aU) <= uint32(aV+aT))
	goto G
H:
	if F != 0 {
		a1 = h
		a2 = O
		a3 = D
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	aW = 8
	aX = n + aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1145307171
	*(*int32)(unsafe.Add(a, uint32(n+4))) = W | 1
	*(*int64)(unsafe.Add(a, uint32(i-aW))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	aY = 12
	*(*int32)(unsafe.Add(a, uint32(i-aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(i-20))) = l
	*(*int32)(unsafe.Add(a, uint32(i-24))) = n + aY
	aZ = i - 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	at = aZ
	goto I
J:
	m.StepsLeft = b - 1
	cZ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, U, V)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = h
		q = at
		r = i
		s = D
		t = n
		u = E
		v = F
		w = l
		x = 4
		goto a
	}
	P = cZ
	goto K
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	c3 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	Q = base.B2i32(c3&(c4^-1) == 0)
	R = c2
	goto M
N:
	if Q != 0 {
		a0 = Q
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	S = c6
	goto O
P:
	m.StepsLeft = b - 1
	c8 = Fn6366(m, S, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = S
		q = P
		r = i
		s = R
		t = n
		u = E
		v = F
		w = l
		x = 5
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = R + 28
	m.G0 = ab + 16
	m.StepsLeft = b
	return P
U:
	a4 = 0
	dc = m.G1
	if dc == 2 {
		goto ar
	}
	a5 = a4
as:
	dj = m.G1
	if dj == 2 {
		goto at
	}
	a6 = a4
au:
	dq = m.G1
	if dq == 0 {
		goto av
	}
	au = a5
aw:
	ds = m.G1
	a9 = 0
	if base.B2i32(ds == a9)|base.B2i32(a6 == a9) != 0 {
		goto ax
	}
ay:
	du = m.G1
	if du == 0 {
		goto az
	}
aA:
	dF = m.G1
	if dF == 1 {
		p = a1
		q = a2
		r = i
		s = a3
		t = n
		u = E
		v = F
		w = l
		x = 6
		goto a
	}
	goto V
ar:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a5 = di
	goto as
aB:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bb
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = au
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bb
	goto aA
at:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a6 = dp
	goto au
av:
	dr = m.G0
	a7 = dr - 16
	m.G0 = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a8
	au = a8
	goto aw
ax:
	ba = 1
	m.StepsLeft = b - 1
	Fn6950(m, au, ba)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == ba {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7217(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aX, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7, a8, a9, u int32
	var ac, ad, ae, af, ag, ah, ai, ba, bb, bc, bd, be, bf, bg, P, bh int32
	var bi, aj, ak, bj, bk, al, bl, D, E, am, v, bm, Q, an, ao, w int32
	var ap, bn, aq, bo, R, bp, n, x, ar, as, c, y, o, z, d, e int32
	var h, bq, br, S, bs, at, bt, au, T, av, bu, F, G, p, bv, bw int32
	var bx, aw, by, ax, ay, H, az, I, J, aA, bz, bA, q, j, bB, aB int32
	var aC, K, U, A, bC, aD, bD, bE, k, bF, bG, V, aE, bH, bI, B int32
	var W, X, bJ, aF, aG, r, l, s, t, bK, bL, aH, aI, aJ, aK, aL int32
	var bM, aM, aN, aO, L, N, Y, O, Z, bN, bO, aP, bP, bQ, aa, ab int32
	var bR, bS, aQ, C, bT, aR, aS, aT, aU, aV, aW, bU, bV, bW, bX, bY int32
	var bZ, i, b0, b1, b2 int32
	f = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	u = l0
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	P = f
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	c = ac
	y = ad
	o = ae
	z = af
	d = ag
	e = ah
	h = ai
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	F = c
	G = y
	p = o
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	ay = F
q:
	H = l1
	az = ay
	I = p
	J = d
	aA = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto s
	}
	q = az
	j = aA
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	aC = I
	K = J
v:
	U = q
	A = aC
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	aD = 0
	if base.B2i32(bC == aD)|base.B2i32(P == aD) != 0 {
		goto x
	}
	k = U
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	aE = A
A:
	bH = m.G1
	if bH == 0 {
		goto B
	}
	B = k
	W = aE
	X = K
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	aG = B
E:
	r = aG
	l = W
	s = X
	t = j
a:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	aH = r
	aI = G
	aJ = l
	aK = s
	aL = t
G:
	bM = m.G1
	if bM == 0 {
		goto H
	}
	L = aH
	N = aI
	Y = aJ
	O = aK
	Z = aL
d:
	bN = m.G1
	if bN == 0 {
		goto I
	}
J:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(P == 1) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	aa = L
	ab = O
e:
	bR = m.G1
	if bR == 0 {
		goto N
	}
	aQ = aa
O:
	C = aQ
b:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 32
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	u = a2
	ac = a3
	ad = a4
	ae = a5
	af = a9
	ag = a6
	ah = a7
	ai = a8
	goto i
f:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aW
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 32
	m.StepsLeft = b
	return 0
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	P = bg
	goto k
l:
	bi = m.G0
	aj = 16
	ak = bi - aj
	m.G0 = ak
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+4)))
	al = bj + bk<<2
	bl = *(*int32)(unsafe.Add(a, uint32(l1+aj)))
	D = l1 + 44
	E = bl
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	v = am & 2147418113
	bm = base.B2i32(v == 1431633921)
	if v == 1431633921 {
		an = bm
		goto g
	}
	Q = base.B2i32(v == 1717960705)
	if v == 1717960705 {
		an = Q
		goto g
	}
	if am&2 == 0 {
		goto R
	}
	n = E
	x = Q
c:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = ar & 2147418113
	c = as
	y = ar
	o = base.B2i32(1145307136 < uint32(as))
	z = ak
	d = n
	e = al
	h = x
	goto m
R:
	aq = E
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	R = bo & -4
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bp&2 == 0 {
		aq = R
		goto S
	}
	n = R
	x = Q
	goto c
g:
	ao = 0
	if uint32(al) <= uint32(D-16) {
		n = ao
		x = an
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(w == 0)
	if w == 0 {
		n = ao
		x = ap
		goto c
	}
	if v != 1717960705 {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if bn&2147418113 == 1431633921 {
		n = w
		x = ap
		goto c
	}
T:
	D = D + 28
	E = w
	goto Q
n:
	if o == 0 {
		goto U
	}
	if c == 1145307137 {
		aa = c
		ab = d
		goto e
	}
	if c == 2040070145 {
		aH = c
		aI = y
		aJ = o
		aK = d
		aL = h
		goto G
	}
	br = base.B2i32(c != 1431633921)
	if c != 1431633921 {
		L = br
		N = y
		Y = o
		O = d
		Z = h
		goto d
	}
V:
	S = *(*int32)(unsafe.Add(a, uint32(d-8)))
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if bs&126976 != 24576 {
		goto W
	}
	T = S
X:
	av = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	F = bu & 15
	G = T
	p = av
	goto o
U:
	if c == 286326785 {
		goto V
	}
	if c != 858980353 {
		L = c
		N = y
		Y = o
		O = d
		Z = h
		goto d
	}
	aa = c
	ab = d
	goto e
W:
	at = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if bt&126976 == 24576 {
		goto Y
	}
	au = 0
Z:
	T = au
	goto X
Y:
	au = at
	goto Z
p:
	if F != 0 {
		r = F
		l = p
		s = d
		t = h
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bx+85))))
	by = base.B2i32(aw&32 == 0)
	if aw&32 == 0 {
		r = by
		l = p
		s = d
		t = h
		goto a
	}
	ax = base.B2i32(uint32(e) <= uint32(l1))
	if uint32(e) <= uint32(l1) {
		r = ax
		l = p
		s = d
		t = h
		goto a
	}
	ay = ax
	goto q
s:
	bA = *(*int32)(unsafe.Add(a, uint32(H+16)))
	q = H + 28
	j = base.B2i32(bA != J)
	goto t
u:
	if j != 0 {
		B = q
		W = I
		X = J
		goto C
	}
	aB = base.B2i32(uint32(e) <= uint32(q))
	if uint32(e) <= uint32(q) {
		r = q
		l = I
		s = aB
		t = j
		goto a
	}
	aC = H + 28
	K = aB
	goto v
x:
	m.StepsLeft = b - 1
	bD = Fn7217(m, u, A)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aR = U
		aS = G
		aT = A
		aU = K
		aV = j
		aW = 0
		goto f
	}
	k = bD
	goto y
z:
	if k != 0 {
		goto aa
	}
ab:
	V = A + 28
	if uint32(V) < uint32(e) {
		U = k
		A = V
		goto w
	}
	aE = V
	goto A
aa:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if bG != 0 {
		C = k
		goto b
	}
	goto ab
B:
	bI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	r = k
	l = bI
	s = K
	t = j
	goto a
D:
	aF = base.B2i32(uint32(B) < uint32(e))
	if uint32(B) < uint32(e) {
		H = B
		az = aF
		I = W
		J = X
		aA = j
		goto r
	}
	aG = aF
	goto E
F:
	bL = *(*int32)(unsafe.Add(a, uint32(l+44)))
	C = bL
	goto b
H:
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	if aM != 0 {
		C = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	if aN != 0 {
		goto ac
	}
	aO = 18637072
ad:
	C = aO
	goto b
ac:
	aO = aN
	goto ad
I:
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	goto J
K:
	m.StepsLeft = b - 1
	Fn2365(m, 16891175, z)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bP = m.G1
	if bP == aP {
		aR = L
		aS = N
		aT = Y
		aU = O
		aV = Z
		aW = aP
		goto f
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bS = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	aQ = bS & -4
	goto O
P:
	m.G0 = z + 16
	m.StepsLeft = b
	return C
}
func Fn7266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, k int32
	var g, c, Q, w, R, S, T, aR, aS, aT, aU, aV, aW, aX, r, aY int32
	var aZ, x, a0, U, a1, V, W, X, a2, Y, a3, a4, a5, n, h, o int32
	var e, a6, Z, a7, a8, p, a9, ba, s, bb, aa, y, ab, bc, t, bd int32
	var u, ac, ad, be, ae, z, A, af, ag, B, C, i, ah, D, q, bf int32
	var bg, bh, bi, E, ai, aj, l, ak, al, F, am, G, an, H, ao, I int32
	var ap, aq, bj, ar, bk, bl, as, at, au, bm, av, bn, bo, bp, bq, br int32
	var bs, bt, aw, bu, bv, bw, bx, by, bz, bA, ax, bB, bC, ay, az, J int32
	var bD, aA, aB, bE, bF, bG, bH, bI, bJ, bK, aC, bL, bM, bN, bO, bP int32
	var bQ, bR, K, L, N, O, P, bS, bT, bU, bV, bW, bX, f, bY, bZ int32
	var b0 int32
	var aD, v int64
	j = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	k = l0
	g = l1
	c = l2
	Q = j
	w = j
	R = j
	S = j
	T = j
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	r = j
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	n = Q
	h = R
	o = S
	e = T
h:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(r == Z) != 0 {
		goto i
	}
	p = w
j:
	a9 = m.G1
	if a9 != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	if s&1 != 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aa = bb
m:
	y = s
	ab = aa & 128
n:
	bc = m.G1
	if ab|bc == 0 {
		goto o
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	as = g
	at = y
	au = o
s:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 2) != 0 {
		goto t
	}
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = aJ
	g = aK
	c = aL
	Q = aM
	w = aQ
	R = aN
	S = aO
	T = aP
	goto d
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 32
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
	r = aX
	goto f
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	x = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+x)))
	U = *(*int32)(unsafe.Add(a, uint32(a0+x)))
	a1 = *(*int32)(unsafe.Add(a, uint32(U+x)))
	V = 16
	W = *(*int32)(unsafe.Add(a, uint32(U+V)))
	aD = *(*int64)(unsafe.Add(a, uint32(W+V)))
	X = base.I32_wrap_i64(aD)
	if X&1 == 0 {
		goto w
	}
	Y = base.I32_wrap_i64(int64(uint64(aD)>>40)) & 255
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	n = a1
	h = a5
	o = a3 - a4<<2
	e = Y
	goto h
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a2
	goto x
i:
	m.StepsLeft = b - 1
	a7 = Fn7269(m, k, c, n, o, e, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		K = g
		L = n
		N = w
		O = o
		P = 0
		goto a
	}
	p = a7
	goto j
k:
	y = n
	ab = n
	goto n
l:
	aa = int32(uint32(s) >> 4)
	goto m
o:
	t = 4
	bd = *(*int32)(unsafe.Add(a, uint32(c+t)))
	u = 8
	ac = *(*int32)(unsafe.Add(a, uint32(bd+u)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+u)))
	be = *(*int32)(unsafe.Add(a, uint32(ad+u)))
	ae = 16
	z = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	A = g + t
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	B = 2
	C = af - ag<<(uint(B)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = C - t
	i = *(*int32)(unsafe.Add(a, uint32(k+u)))
	ah = 28
	D = i - ah
	q = C + h<<(uint(B)%32)
	bf = *(*int32)(unsafe.Add(a, uint32(z+t)))
	if uint32(D) <= uint32(q+bf<<(uint(B)%32)+ah) {
		as = A
		at = z
		au = i
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	E = h - e
	if E <= 0 {
		goto b
	}
	ai = E & 7
	if uint32(e-h) <= 4294967288 {
		goto y
	}
	am = 0
z:
	G = 2
	an = ai
	H = af + (am<<(uint(G)%32) + e<<(uint(G)%32) - ag<<(uint(G)%32))
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	ao = an - 1
	if ao != 0 {
		an = ao
		H = H + 4
		goto A
	}
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	I = 8
	ap = q + I
	*(*int32)(unsafe.Add(a, uint32(ap))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bh
	*(*int64)(unsafe.Add(a, uint32(i-I))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bg + p<<2
	aq = 12
	*(*int32)(unsafe.Add(a, uint32(i-aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(i-20))) = be
	*(*int32)(unsafe.Add(a, uint32(i-24))) = q + aq
	*(*int32)(unsafe.Add(a, uint32(i-16))) = bi
	*(*int32)(unsafe.Add(a, uint32(k+I))) = D
	m.StepsLeft = b
	return 10
y:
	aj = 0
	l = C + e<<2
	ak = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = v
	*(*int64)(unsafe.Add(a, uint32(l+24))) = v
	*(*int64)(unsafe.Add(a, uint32(l+16))) = v
	al = 8
	*(*int64)(unsafe.Add(a, uint32(l+al))) = v
	F = ak - al
	if F != aj-E&2147483640 {
		l = l + 32
		ak = F
		goto B
	}
	if ai == 0 {
		goto b
	}
	am = 0 - F
	goto z
p:
	m.StepsLeft = b - 1
	Fn7270(m, k, g, c, p, e, h)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bk = m.G1
	if bk == ar {
		K = g
		L = y
		N = p
		O = o
		P = ar
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 10
t:
	av = 0
	bn = m.G1
	if bn == 2 {
		goto C
	}
	aw = av
D:
	bu = m.G1
	if bu == 2 {
		goto E
	}
	ax = av
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
	J = aw
H:
	bD = m.G1
	aA = 0
	if base.B2i32(bD == aA)|base.B2i32(ax == aA) != 0 {
		goto I
	}
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 1 {
		K = as
		L = at
		N = p
		O = au
		P = 2
		goto a
	}
	goto u
C:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aw = bt
	goto D
M:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + aC
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + aC
	goto L
E:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ax = bA
	goto F
G:
	bC = m.G0
	ay = bC - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	J = az
	goto H
I:
	aB = 1
	m.StepsLeft = b - 1
	Fn6950(m, J, aB)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aB {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cb, cc, cd, ce, cf, f, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, u, k, i, v, aR, ae, af, aS, ag, aT, cq, cr, cs, ct, cu int32
	var cv, cw, A, cx, cy, ah, K, B, q, cz, aU, cA, cB, aV, ai, aW int32
	var r, C, l, c, g, cC, aX, cD, L, n, w, cE, aY, cF, cG, cH int32
	var cI, cJ, cK, cL, N, cM, cN, cO, cP, cQ, cR, cS, cT, aZ, a0, cU int32
	var cV, a1, cW, cX, cY, cZ, c0, c1, a2, c2, c3, c4, c5, c6, a3, c7 int32
	var j, c8, O, c9, aj, da, db, dc, dd, de, D, df, dg, dh, di, dj int32
	var d, ak, E, a4, a5, dk, dl, dm, dn, do, dp, dq, al, dr, a6, a7 int32
	var a8, ds, a9, am, P, dt, ba, du, dv, an, dw, bb, dx, dy, bc, bd int32
	var be, bf, dz, dA, dB, dC, dD, dE, F, dF, dG, dH, ao, bg, dI, ap int32
	var dJ, aq, dK, dL, dM, dN, dO, G, dP, dQ, dR, dS, dT, e, ar, H int32
	var bh, bi, dU, dV, dW, dX, dY, dZ, d0, as, d1, bj, bk, bl, d2, bm int32
	var at, Q, d3, bn, d4, d5, au, d6, bo, d7, d8, bp, bq, br, bs, d9 int32
	var ea, eb, ec, ed, ee, I, ef, eg, eh, av, ei, aw, ej, ek, bt, ax int32
	var s, J, t, x, el, ay, az, bu, aA, bv, aB, o, R, y, bw, bx int32
	var S, by, z, T, em, aC, en, bz, eo, bA, ep, aD, aE, bB, bC, bD int32
	var bE, aF, aG, bF, eq, bG, bH, bI, bJ, aH, bK, bL, bM, bN, bO, aI int32
	var bP, bQ, bR, bS, bT, bU, aJ, aK, aL, aM, aN, aO, aP, U, er, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, es, b3, et, eu, ev, ew, ex, ey, ez int32
	var b4, eA, eB, eC, eD, eE, eF, eG, b5, eH, eI, b6, b7, aQ, eJ, b8 int32
	var b9, eK, eL, eM, eN, eO, eP, eQ, ca, eR, eS, eT, eU, eV, eW, eX int32
	var V, W, X, Y, Z, aa, ab, ac, ad, eY, eZ, e0, e1, e2, e3, h int32
	var e4, e5, e6 int32
	p = 0
	cb = m.G1
	if cb == 2 {
		goto i
	}
	u = l0
	k = l1
	i = l2
	v = l3
	aR = p
	ae = p
	af = p
	aS = p
	ag = p
	aT = p
j:
	cq = m.G1
	if cq == 2 {
		goto k
	}
	A = p
l:
	cx = m.G1
	if cx == 0 {
		goto m
	}
	K = aR
	B = aS
	q = aT
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	r = i
	C = K
	l = ae
	c = af
	g = ag
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	L = u
	n = v
	w = C
r:
	cE = m.G1
	aY = 0
	if base.B2i32(cE == aY)|base.B2i32(A == aY) != 0 {
		goto s
	}
	j = r
t:
	c8 = m.G1
	if c8 != 0 {
		goto u
	}
	O = w - c<<2
v:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(A == 1) != 0 {
		goto w
	}
	ap = O
x:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(A == 2) != 0 {
		goto y
	}
	aw = ap
z:
	ej = m.G1
	if ej == 0 {
		goto A
	}
	s = aw
	J = j
	t = n
	x = w
d:
	el = m.G1
	if el == 0 {
		goto B
	}
	bP = J
	bQ = t
	bR = x
	bS = l
	bT = c
	bU = q
C:
	aJ = s
	aK = bP
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = g
	U = bU
e:
	er = m.G1
	if er == 0 {
		goto D
	}
	bV = aJ
	bW = aK
	bX = aL
	bY = aM
	bZ = aN
	b0 = aO
	b1 = aP
	b2 = U
E:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(A == 3) != 0 {
		goto F
	}
G:
	eX = m.G1
	if eX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	co = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = cg
	k = cp
	i = ch
	v = ci
	aR = cj
	ae = ck
	af = cl
	aS = cm
	ag = cn
	aT = co
	goto j
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ad
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 40
	m.StepsLeft = b
	return 0
k:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	A = cw
	goto l
m:
	cy = m.G0
	ah = cy - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = i
	K = base.B2i32(i == 2)
	B = ah
	q = 0
	goto n
o:
	if K != 0 {
		aJ = u
		aK = i
		aL = v
		aM = K
		aN = ae
		aO = af
		aP = ag
		U = q
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if aU&8192 != 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aV = cA
	ai = cB
J:
	aW = *(*int32)(unsafe.Add(a, uint32(k+16)))
	r = ai + aW
	C = base.B2i32(-2 < v)
	l = ai
	c = aW
	g = aV
	goto p
I:
	aV = i + 12
	ai = int32(uint32(aU)>>15) & 127
	goto J
q:
	if C != 0 {
		s = u
		J = r
		t = v
		x = C
		goto d
	}
	if r < 129 {
		s = u
		J = r
		t = v
		x = C
		goto d
	}
	aX = u + 4
	cD = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = r + 1
	n = aX
	w = cD
	goto r
s:
	cF = m.G1
	if cF == 2 {
		goto K
	}
	N = L
L:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto M
	}
	aZ = 0
N:
	if base.B2i32(cM == 0)|base.B2i32(aZ == 0) != 0 {
		goto O
	}
	a1 = N
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c7 = m.G1
	if c7 == 1 {
		V = L
		W = r
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = 0
		goto a
	}
	j = a3
	goto t
K:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	N = cL
	goto L
R:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + a2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = N
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + a2
	a3 = 0
	goto f
M:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aZ = cT
	goto N
O:
	a0 = 0
	m.StepsLeft = b - 1
	cU = Fn1414(m, a0, N)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto R
	}
	a1 = cU
	goto P
Q:
	a3 = a1
	goto f
u:
	O = L
	goto v
w:
	aj = 0
	da = m.G1
	if da == 2 {
		goto S
	}
	d = j
	ak = O
	E = c
	a4 = aj
	a5 = aj
T:
	dk = m.G1
	if dk == 2 {
		goto U
	}
	al = aj
V:
	dr = m.G1
	if dr == 0 {
		goto W
	}
	am = a4
	P = a5
X:
	dt = m.G1
	ba = 0
	if base.B2i32(dt == ba)|base.B2i32(al == ba) != 0 {
		goto Y
	}
	an = am
Z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(al == 1) != 0 {
		goto aa
	}
ab:
	dy = m.G1
	if dy == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = 1
	dI = m.G1
	if dI == bg {
		V = O
		W = j
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = bg
		goto a
	}
	ap = ao
	goto x
S:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	dg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	di = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = df
	ak = dg
	E = dh
	a4 = dj
	a5 = di
	goto T
g:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bf
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = be
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	ao = 0
	goto b
U:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	al = dq
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = 0
	a8 = base.B2i32(a6&8192 == a7)
	if a8 == a7 {
		goto ad
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a9 = ds
ae:
	am = a8
	P = a9
	goto X
ad:
	a9 = int32(uint32(a6)>>15) & 127
	goto ae
Y:
	m.StepsLeft = b - 1
	du = Fn1429(m, d, E)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		be = am
		bf = 0
		goto g
	}
	an = du
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1418(m, d, P, E, ak, an)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dx = m.G1
	if dx == bb {
		be = an
		bf = bb
		goto g
	}
	goto ab
ac:
	bc = E + P
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = bc
		ao = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd&-4161537 | bc<<15
	ao = d
	goto b
y:
	aq = 0
	dK = m.G1
	if dK == 2 {
		goto af
	}
	e = j
	ar = g
	H = l
	bh = aq
	bi = aq
ag:
	dU = m.G1
	if dU == 2 {
		goto ah
	}
	as = aq
ai:
	d1 = m.G1
	if d1 == 0 {
		goto aj
	}
	at = bh
	Q = bi
ak:
	d3 = m.G1
	bn = 0
	if base.B2i32(d3 == bn)|base.B2i32(as == bn) != 0 {
		goto al
	}
	au = at
am:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(as == 1) != 0 {
		goto an
	}
ao:
	d8 = m.G1
	if d8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ei = m.G1
	if ei == 1 {
		V = ap
		W = j
		X = n
		Y = w
		Z = l
		aa = c
		ab = g
		ac = q
		ad = 2
		goto a
	}
	aw = av
	goto z
af:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = dP
	ar = dQ
	H = dR
	bh = dT
	bi = dS
	goto ag
h:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bs
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = br
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	av = 0
	goto c
ah:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	as = d0
	goto ai
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = 0
	bl = base.B2i32(bj&8192 == bk)
	if bl == bk {
		goto aq
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bm = d2
ar:
	at = bl
	Q = bm
	goto ak
aq:
	bm = int32(uint32(bj)>>15) & 127
	goto ar
al:
	m.StepsLeft = b - 1
	d4 = Fn1429(m, e, H)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		br = at
		bs = 0
		goto h
	}
	au = d4
	goto am
an:
	m.StepsLeft = b - 1
	Fn1418(m, e, Q, H, ar, au)
	a = m.M
	b = m.StepsLeft
	bo = 1
	d7 = m.G1
	if d7 == bo {
		br = au
		bs = bo
		goto h
	}
	goto ao
ap:
	bp = H + Q
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = bp
		av = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq&-4161537 | bp<<15
	av = e
	goto c
A:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = 1
	ax = ek + (bt-c)<<2
	*(*int32)(unsafe.Add(a, uint32(ax-4))) = j
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(k+24))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	aJ = aw
	aK = j
	aL = n
	aM = ax
	aN = l
	aO = c
	aP = g
	U = q
	goto e
B:
	ay = base.B2i32(t < J) & base.B2i32(0 <= t)
	if ay != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 0
	aB = t
	o = l
	R = c
at:
	y = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(s) <= uint32(y+o<<2+28) {
		bV = s
		bW = y
		bX = aB
		bY = x
		bZ = o
		b0 = R
		b1 = g
		b2 = ay
		goto E
	}
	if o <= 0 {
		goto au
	}
	bw = o & 3
	bx = 0
	if 4 <= uint32(o) {
		goto av
	}
	bC = y
	bD = bx
	bE = x
aw:
	aF = bC
	aG = g + bD<<2
	bF = bw
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = eq
	bG = 4
	bH = aG + bG
	bI = aF + bG
	bJ = bF - 1
	if bJ != 0 {
		aF = bI
		aG = bH
		bF = bJ
		goto ax
	}
	aH = bI
	bK = bH
	bL = bE
ay:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = aH
	bM = aH
	bN = bK
	bO = bL
	aI = o
az:
	*(*int32)(unsafe.Add(a, uint32(k+16))) = aI + R
	bP = bM
	bQ = bN
	bR = bO
	bS = aI
	bT = R
	bU = ay
	goto C
as:
	az = t - c + 1
	bu = 0
	if bu < az {
		goto aA
	}
	aA = bu
aB:
	bv = J - aA
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bv
	aB = az
	o = aA
	R = bv
	goto at
aA:
	aA = az
	goto aB
au:
	bM = y
	bN = aB
	bO = x
	aI = 0
	goto az
av:
	S = 0
	by = bx
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y + S
	T = S + g
	em = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	aC = 4
	en = *(*int32)(unsafe.Add(a, uint32(T+aC)))
	*(*int32)(unsafe.Add(a, uint32(z+aC))) = en
	bz = 8
	eo = *(*int32)(unsafe.Add(a, uint32(T+bz)))
	*(*int32)(unsafe.Add(a, uint32(z+bz))) = eo
	bA = 12
	ep = *(*int32)(unsafe.Add(a, uint32(T+bA)))
	*(*int32)(unsafe.Add(a, uint32(z+bA))) = ep
	aD = S + 16
	aE = by + aC
	if o&2147483644 != aE {
		S = aD
		by = aE
		goto aC
	}
	bB = y + aD
	if bw == 0 {
		aH = bB
		bK = aD
		bL = z
		goto ay
	}
	bC = bB
	bD = aE
	bE = z
	goto aw
D:
	m.G0 = B + 16
	m.StepsLeft = b
	return U
F:
	b3 = 0
	et = m.G1
	if et == 2 {
		goto aD
	}
	b4 = b3
aE:
	eA = m.G1
	if eA == 2 {
		goto aF
	}
	b5 = b3
aG:
	eH = m.G1
	if eH == 0 {
		goto aH
	}
	aQ = b4
aI:
	eJ = m.G1
	b8 = 0
	if base.B2i32(eJ == b8)|base.B2i32(b5 == b8) != 0 {
		goto aJ
	}
aK:
	eL = m.G1
	if eL == 0 {
		goto aL
	}
aM:
	eW = m.G1
	if eW == 1 {
		V = bV
		W = bW
		X = bX
		Y = bY
		Z = bZ
		aa = b0
		ab = b1
		ac = b2
		ad = 3
		goto a
	}
	goto G
aD:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b4 = ez
	goto aE
aN:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + ca
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aQ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + ca
	goto aM
aF:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b5 = eG
	goto aG
aH:
	eI = m.G0
	b6 = eI - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b7
	aQ = b7
	goto aI
aJ:
	b9 = 1
	m.StepsLeft = b - 1
	Fn6950(m, aQ, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == b9 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cj, ck, cl, cm, cn, c, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, q, g, i, j, aV, ai, aW, aX, aY, aZ, cy, cz, cA, cB, cC int32
	var cD, cE, J, cF, cG, a0, a1, a2, cH, w, a3, a4, a5, a6, a7, k int32
	var x, a8, cI, a9, cJ, ba, cK, bb, cL, bc, K, y, bd, be, bf, bg int32
	var cM, L, aj, l, d, N, bh, ak, cN, al, am, cO, bi, r, cP, cQ int32
	var cR, cS, cT, O, cU, cV, cW, cX, bj, bk, bl, bm, cY, cZ, c0, c1 int32
	var c2, c3, c4, bn, c5, s, z, c6, bo, n, P, Q, an, c7, c8, c9 int32
	var bp, bq, br, bs, da, db, ao, ap, aq, bt, bu, bv, dc, dd, bw, R int32
	var ar, as, at, bx, de, df, by, dg, dh, di, dj, dk, dl, dm, S, dn int32
	var do, dp, dq, au, dr, bz, av, A, aw, T, ds, bA, dt, du, U, B int32
	var dv, bB, C, dw, dx, V, dy, D, dz, dA, dB, dC, dD, W, dE, dF int32
	var dG, dH, X, bC, bD, bE, dI, dJ, dK, dL, dM, dN, dO, bF, dP, dQ int32
	var ax, bG, bH, bI, bJ, bK, dR, Y, dS, bL, Z, bM, aa, dT, bN, dU int32
	var bO, bP, bQ, bR, bS, dV, ay, az, dW, bT, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, ab, d5, d6, d7, bU, d8, aA, d9, bV, E, t, ea, bW, eb int32
	var F, bX, aB, o, G, ec, ed, ee, bY, ef, H, aC, bZ, b0, eg, h int32
	var aD, b1, aE, aF, eh, ei, ej, u, ek, el, em, en, eo, ac, ep, eq int32
	var er, es, b2, b3, b4, b5, et, eu, ev, ew, ex, ey, ez, b6, eA, v int32
	var I, eB, b7, p, ad, ae, aG, eC, eD, eE, b8, b9, ca, cb, eF, eG int32
	var aH, aI, aJ, cc, cd, ce, eH, eI, cf, af, aK, aL, aM, cg, eJ, eK int32
	var ch, eL, eM, eN, eO, eP, eQ, eR, ag, eS, eT, eU, eV, eW, eX, ah int32
	var eY, eZ, aN, e0, ci, e1, aO, aP, aQ, aR, aS, aT, aU, e2, e3, e4 int32
	var e5, e6, e7, e, e8, e9, fa int32
	f = 0
	cj = m.G1
	if cj == 2 {
		goto n
	}
	q = l0
	g = l1
	i = l2
	j = l3
	aV = f
	ai = f
	aW = f
	aX = f
	aY = f
	aZ = f
o:
	cy = m.G1
	if cy == 2 {
		goto p
	}
	J = f
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	L = aV
	aj = ai
	l = aW
	d = aX
	N = aY
	bh = f
	ak = aZ
s:
	cN = m.G1
	if cN == 0 {
		goto t
	}
	am = L
u:
	cO = m.G1
	bi = 0
	if base.B2i32(cO == bi)|base.B2i32(J == bi) != 0 {
		goto v
	}
w:
	au = am
h:
	dr = m.G1
	if dr == 0 {
		goto x
	}
	A = au
	aw = aj
	T = d
y:
	ds = m.G1
	if ds == 0 {
		goto z
	}
	U = A
	B = aw
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	V = U
C:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(J == 1) != 0 {
		goto D
	}
E:
	aA = V
i:
	d9 = m.G1
	if d9 != 0 {
		goto F
	}
	bV = 1
G:
	E = aA
	t = bV
a:
	ea = m.G1
	if ea == 0 {
		goto H
	}
	h = q
	aD = g
	b1 = E
	aE = T
	aF = N
I:
	eh = m.G1
	if eh == 0 {
		goto J
	}
K:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(J == 2) != 0 {
		goto L
	}
d:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 40
	cn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = co
	g = cx
	i = cp
	j = cq
	aV = cr
	ai = cs
	aW = ct
	aX = cu
	aY = cv
	aZ = cw
	goto o
e:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = aU
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ak
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 40
	m.StepsLeft = b
	return 0
p:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	J = cE
	goto q
r:
	cG = m.G0
	a0 = cG - 16
	m.G0 = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if a2 != 0 {
		goto N
	}
	w = f
O:
	a3 = w + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = 0
	a6 = base.B2i32(a4 == a5)
	if a6 == a5 {
		goto P
	}
	be = ai
	bf = a6
	bg = a1
Q:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(w+32))))
	L = base.B2i32(cM != 1)
	aj = be
	l = a0
	d = a3
	N = bf
	bh = w
	ak = bg
	goto s
N:
	cH = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	w = cH
	goto O
P:
	a7 = base.B2i32(j == 10)
	k = a4
	x = a1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto S
	}
T:
	if base.B2i32(g == 1) == 0 {
		goto U
	}
V:
	if a7 == 0 {
		goto W
	}
X:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(w+32))) = uint8(bb)
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	bc = cL | 2
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	K = bc
	y = x + bb
f:
	bd = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if bd != 0 {
		k = bd
		x = y
		goto R
	}
	be = K
	bf = a7
	bg = y
	goto Q
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	cI = base.B2i32(a8 != i)
	if a8 != i {
		K = cI
		y = x
		goto f
	}
	goto T
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	cJ = base.B2i32(a9 != g)
	if a9 != g {
		K = cJ
		y = x
		goto f
	}
	goto V
W:
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cK = base.B2i32(ba != j)
	if ba != j {
		K = cK
		y = x
		goto f
	}
	goto X
t:
	if L != 0 {
		au = L
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	if al != 0 {
		au = al
		goto h
	}
	am = al
	goto u
v:
	r = 0
	cP = m.G1
	if cP == 2 {
		goto Y
	}
	bj = r
	bk = r
	bl = r
	bm = r
Z:
	cY = m.G1
	if cY == 2 {
		goto aa
	}
	bn = r
ab:
	c5 = m.G1
	if c5 != 0 {
		goto ac
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(s)
	z = d + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo != 0 {
		goto ad
	}
	bu = s
	bv = s
ae:
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	dd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bw = 1
	R = dc
	ar = bu
	as = bv
	at = c6
	bx = base.B2i32(uint32(bw) < uint32(dd-bw))
af:
	de = m.G1
	if bx|de == 0 {
		goto ag
	}
	df = m.G1
	by = 0
	if base.B2i32(df == by)|base.B2i32(bn == by) != 0 {
		goto ah
	}
b:
	dq = m.G1
	if dq == 1 {
		aO = q
		aP = g
		aQ = am
		aR = aj
		aS = d
		aT = N
		aU = 0
		goto e
	}
	goto w
Y:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bj = cU
	bk = cW
	bl = cX
	bm = cV
	goto Z
ai:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = at
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	goto b
aa:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bn = c4
	goto ab
ac:
	R = bj
	ar = bk
	as = bl
	at = bm
	bx = r
	goto af
ad:
	n = bo
	P = s
	Q = s
	an = d
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c7&2 != 0 {
		goto ak
	}
	da = *(*int32)(unsafe.Add(a, uint32(n+4)))
	db = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = da | db
	ao = P
	ap = Q
	aq = n + 16
al:
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bt != 0 {
		n = bt
		P = ao
		Q = ap
		an = aq
		goto aj
	}
	bu = ao
	bv = ap
	goto ae
ak:
	c8 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 <= uint32(c9-1) {
		goto am
	}
	br = P
	bs = Q
an:
	m.StepsLeft = b - 1
	Fn2967(m, n)
	a = m.M
	b = m.StepsLeft
	ao = br
	ap = bs
	aq = an
	goto al
am:
	bp = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bq = 0
	br = P - base.B2i32(bp&20351 != bq)
	bs = Q - base.B2i32(bp&96 != bq)
	goto an
ag:
	if R != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
ah:
	m.StepsLeft = b - 1
	Fn7448(m, at, R, ar, as)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ai
	}
	goto b
x:
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bz
	av = 0
	A = base.B2i32(bz == av)
	aw = av
	T = av
	goto y
z:
	if A != 0 {
		E = A
		t = aw
		goto a
	}
	bA = 0
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if dt&1 != 0 {
		E = A
		t = bA
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[21]))
	U = du
	B = bA
	goto A
B:
	if U != 0 {
		aA = U
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bB
	C = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if C == 0 {
		E = C
		t = B
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dw == 0 {
		E = C
		t = B
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[21]))
	if dx != 0 {
		aA = C
		goto i
	}
	V = l + 4
	goto C
D:
	D = 0
	dz = m.G1
	if dz == 2 {
		goto ao
	}
	X = V
	bC = D
	bD = D
	bE = D
ap:
	dI = m.G1
	if dI == 2 {
		goto aq
	}
	bF = D
ar:
	dP = m.G1
	if dP == 0 {
		goto as
	}
	bL = D
	Z = bC
	bM = bD
	aa = bE
at:
	dT = m.G1
	if dT == 0 {
		goto au
	}
	az = bM
av:
	dW = m.G1
	bT = 0
	if base.B2i32(dW == bT)|base.B2i32(bF == bT) != 0 {
		goto aw
	}
j:
	dY = m.G1
	if dY == 0 {
		goto ax
	}
k:
	bU = 1
	d8 = m.G1
	if d8 == bU {
		aO = q
		aP = g
		aQ = V
		aR = B
		aS = T
		aT = N
		aU = bU
		goto e
	}
	goto E
ao:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	dF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dE
	bC = dH
	bD = dF
	bE = dG
	goto ap
ay:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	goto k
aq:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bF = dO
	goto ar
as:
	dQ = m.G0
	ax = dQ - 16
	m.G0 = ax
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	bH = *(*int32)(unsafe.Add(a, _consts[21]))
	if bH != 0 {
		Y = bH
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if bK == bJ {
		Y = bJ
		goto l
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	Y = dR
l:
	dS = *(*int32)(unsafe.Add(a, uint32(bG+44)))
	bL = base.B2i32(Y != dS)
	Z = ax
	bM = Y
	aa = bG
	goto at
au:
	if bL == 0 {
		goto az
	}
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	if bP != 0 {
		ay = bP
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bQ
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
	if bS == bR {
		ay = bR
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	ay = dV
m:
	az = ay
	goto av
az:
	bN = aa + 48
	dU = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dU + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	*(*int32)(unsafe.Add(a, uint32(X))) = bO
	goto j
aw:
	m.StepsLeft = b - 1
	Fn7437(m, az, aa, X)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto ay
	}
	goto j
ax:
	m.G0 = Z + 16
	goto k
F:
	bV = B
	goto G
H:
	bW = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if bW != 0 {
		goto aA
	}
	F = T
aB:
	bX = F + 520
	aB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if aB == 0 {
		goto aC
	}
	o = aB
	G = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto aE
	}
aF:
	if base.B2i32(g == 1) == 0 {
		goto aG
	}
aH:
	if base.B2i32(j == 10) == 0 {
		goto aI
	}
aJ:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(F+536))) = uint8(bY)
	ef = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ef | 2
	H = G + bY
g:
	aC = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if aC != 0 {
		o = aC
		G = H
		goto aD
	}
	bZ = aC
	b0 = H
aK:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(F+536))))
	h = bX
	aD = base.B2i32(eg != 1)
	b1 = bZ
	aE = F
	aF = b0
	goto I
aA:
	eb = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	F = eb
	goto aB
aC:
	bZ = aB
	b0 = 0
	goto aK
aE:
	ec = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ec != i {
		H = G
		goto g
	}
	goto aF
aG:
	ed = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if ed != g {
		H = G
		goto g
	}
	goto aH
aI:
	ee = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ee != j {
		H = G
		goto g
	}
	goto aJ
J:
	if aD != 0 {
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE+528)))
	if ei != 0 {
		goto d
	}
	goto K
L:
	u = 0
	ek = m.G1
	if ek == 2 {
		goto aL
	}
	b2 = u
	b3 = u
	b4 = u
	b5 = u
aM:
	et = m.G1
	if et == 2 {
		goto aN
	}
	b6 = u
aO:
	eA = m.G1
	if eA != 0 {
		goto aP
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h+16))) = uint8(v)
	I = h + 4
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b7 != 0 {
		goto aQ
	}
	cd = v
	ce = v
aR:
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	eI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cf = 1
	af = eH
	aK = cd
	aL = ce
	aM = eB
	cg = base.B2i32(uint32(cf) < uint32(eI-cf))
aS:
	eJ = m.G1
	if cg|eJ == 0 {
		goto aT
	}
	eK = m.G1
	ch = 0
	if base.B2i32(eK == ch)|base.B2i32(b6 == ch) != 0 {
		goto aU
	}
c:
	eV = m.G1
	if eV == 1 {
		aO = h
		aP = aD
		aQ = b1
		aR = t
		aS = aE
		aT = aF
		aU = 2
		goto e
	}
	goto d
aL:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)))
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	er = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b2 = ep
	b3 = er
	b4 = es
	b5 = eq
	goto aM
aV:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aM
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	goto c
aN:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b6 = ez
	goto aO
aP:
	af = b2
	aK = b3
	aL = b4
	aM = b5
	cg = u
	goto aS
aQ:
	p = b7
	ad = v
	ae = v
	aG = h
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if eC&2 != 0 {
		goto aX
	}
	eF = *(*int32)(unsafe.Add(a, uint32(p+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = eF | eG
	aH = ad
	aI = ae
	aJ = p + 16
aY:
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cc != 0 {
		p = cc
		ad = aH
		ae = aI
		aG = aJ
		goto aW
	}
	cd = aH
	ce = aI
	goto aR
aX:
	eD = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if 2 <= uint32(eE-1) {
		goto aZ
	}
	ca = ad
	cb = ae
a0:
	m.StepsLeft = b - 1
	Fn2967(m, p)
	a = m.M
	b = m.StepsLeft
	aH = ca
	aI = cb
	aJ = aG
	goto aY
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	b9 = 0
	ca = ad - base.B2i32(b8&20351 != b9)
	cb = ae - base.B2i32(b8&96 != b9)
	goto a0
aT:
	if af != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2967(m, h)
	a = m.M
	b = m.StepsLeft
	goto c
aU:
	m.StepsLeft = b - 1
	Fn7448(m, aM, af, aK, aL)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto aV
	}
	goto c
M:
	eX = *(*int32)(unsafe.Add(a, _consts[21]))
	if base.B2i32(eX == 0)&t != 0 {
		goto a1
	}
a2:
	m.G0 = l + 16
	m.StepsLeft = b
	return aF + ak
a1:
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	eY = *(*int32)(unsafe.Add(a, uint32(ah+184)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	if eY == eZ {
	}
	aN = ah + 48
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	ci = e0 - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ci
	*(*int32)(unsafe.Add(a, uint32(l+4))) = ci
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if e1 == 0 {
		goto a3
	}
a4:
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(ah+44))) = 0
	goto a4
}
func Fn7568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bu, bv, bw, bx, by, h, bz, bA, bB, bC, bD, bE, bF, e, c int32
	var d, ay, o, R, S, bG, bH, bI, bJ, bK, bL, bM, i, bN, H, bO int32
	var az, aA, p, j, g, bP, u, aB, f, v, I, k, bQ, bR, w, aC int32
	var aD, J, T, U, bS, aE, bT, bU, aF, q, bV, aG, aH, bW, V, W int32
	var X, x, Y, aI, aJ, aK, aL, Z, aM, aa, aN, aO, ab, ac, aP, aQ int32
	var aR, aS, aT, ad, ae, af, y, bX, ag, aU, aV, aW, bY, aX, aY, aZ int32
	var K, ah, ai, aj, ak, al, bZ, a0, b0, b1, b2, b3, b4, b5, b6, a1 int32
	var b7, b8, b9, ca, cb, cc, cd, a2, ce, cf, r, am, cg, a3, ch, ci int32
	var cj, ck, cl, cm, cn, co, a4, cp, cq, cr, cs, ct, a5, cu, cv, L int32
	var N, O, P, Q, cw, a6, cx, cy, cz, cA, cB, cC, cD, a7, cE, cF int32
	var cG, cH, cI, cJ, cK, a8, cL, cM, an, cN, a9, ba, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, bb, cW, cX, cY, cZ, c0, c1, c2, ao, ap, aq, ar int32
	var as, at, au, av, c3, bc, c4, c5, c6, c7, c8, c9, da, bd, db, dc int32
	var dd, de, df, dg, dh, be, di, dj, s, aw, dk, bf, dl, dm, dn, do int32
	var dp, dq, dr, ds, bg, dt, du, dv, dw, dx, dy, dz, bh, bi, bj, bk int32
	var bl, bm, bn, bo, dA, bp, dB, dC, dD, dE, dF, dG, dH, bq, dI, dJ int32
	var dK, dL, dM, dN, dO, br, dP, dQ, t, ax, dR, bs, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, bt, d0, d1, d2, d3, d4, d5, d6, z, A, B, C int32
	var D, E, F, G, d7, d8, d9, ea, eb, ec, l, ed, ee, ef int32
	_, _, _, _ = ch, cO, dl, dS
	n = 0
	bu = m.G1
	if bu == 2 {
		goto d
	}
	e = l0
	c = l1
	d = l2
	ay = n
	o = n
	R = n
	S = n
e:
	bG = m.G1
	if bG == 2 {
		goto f
	}
	i = n
g:
	bN = m.G1
	if bN != 0 {
		goto h
	}
	H = base.B2i32(d == 0)
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	p = H
	j = R
	g = S
k:
	bP = m.G1
	if bP == 0 {
		goto l
	}
	f = p
	v = n
	I = o
	k = j
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	U = I
o:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)|base.B2i32(i == aE) != 0 {
		goto p
	}
	aF = U
q:
	q = aF
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	aS = e
	aT = f
t:
	ad = aS
	ae = aT
	af = q
	y = k
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	ah = ad
	ai = ae
	aj = af
	ak = y
	al = g
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	L = ah
	N = ai
	O = aj
	P = ak
	Q = al
c:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	ao = L
	ap = c
	aq = d
	ar = N
	as = O
	at = P
	au = i
	av = Q
D:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(au == 3) != 0 {
		goto E
	}
F:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	bl = as
	bm = at
	bn = au
	bo = av
H:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(bn == 4) != 0 {
		goto I
	}
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bz
	c = bF
	d = bA
	ay = bB
	o = bC
	R = bD
	S = bE
	goto e
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = G
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
f:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	i = bM
	goto g
h:
	H = ay
	goto i
j:
	if H != 0 {
		ah = e
		ai = H
		aj = o
		ak = R
		al = S
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = base.B2i32(uint32(az) < uint32(int32(uint32(aA)>>2)*3))
	j = aA
	g = az
	goto k
l:
	if p != 0 {
		ad = e
		ae = p
		af = o
		y = j
		goto u
	}
	if j < 0 {
		L = e
		N = p
		O = o
		P = j
		Q = g
		goto c
	}
	if j != 0 {
		goto L
	}
	u = 8
M:
	if 1073741824 <= uint32(u) {
		L = e
		N = p
		O = o
		P = u
		Q = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	f = u << 2
	v = aB
	I = base.B2i32(aB == 0)
	k = u
	goto m
L:
	u = j << 1
	goto M
n:
	if I != 0 {
		T = I
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aC = bR - w
	aD = v + w
	J = (-12 - aD) & 3
	if uint32(aC) < uint32(J) {
		T = w
		goto b
	}
	if uint32(aC-J) < uint32(f) {
		T = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v+8))) = J + (f + w)
	q = J + (aD + 12)
	goto r
b:
	U = T
	goto o
p:
	m.StepsLeft = b - 1
	bT = Fn7533(m, e, f, 4)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		z = e
		A = c
		B = d
		C = f
		D = U
		E = k
		F = g
		G = 0
		goto a
	}
	aF = bT
	goto q
s:
	if f != 0 {
		goto N
	}
O:
	aG = c + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		goto P
	}
	aQ = e
	aR = f
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	aS = aQ
	aT = aR
	goto t
N:
	base.MemoryFill(m, q, int32(0), f)
	goto O
P:
	bW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	V = e
	W = f
	X = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(bW+X<<2)))
	if x != 0 {
		goto S
	}
	ab = V
	ac = W
T:
	aP = X + 1
	if aH != aP {
		V = ab
		W = ac
		X = aP
		goto R
	}
	aQ = ab
	aR = ac
	goto Q
S:
	if k == 0 {
		ao = V
		ap = c
		aq = d
		ar = W
		as = q
		at = k
		au = i
		av = g
		goto D
	}
	Y = 16
	aI = 73244475
	aJ = (x ^ int32(uint32(x)>>(uint(Y)%32))) * aI
	aK = (int32(uint32(aJ)>>(uint(Y)%32)) ^ aJ) * aI
	aL = int32(uint32(aK)>>(uint(Y)%32)) ^ aK
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aL & (k - 1)
	aM = q + Z<<2
	aa = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aa != 0 {
		goto V
	}
	aO = Z
W:
	*(*int32)(unsafe.Add(a, uint32(aM))) = x
	ab = aa
	ac = aO
	goto T
V:
	aN = Z + 1
	if aa != x {
		aL = aN
		goto U
	}
	aO = aN
	goto W
v:
	if y == 0 {
		bh = ad
		bi = c
		bj = d
		bk = ae
		bl = af
		bm = y
		bn = i
		bo = g
		goto H
	}
	ag = 16
	aU = 73244475
	aV = (d ^ int32(uint32(d)>>(uint(ag)%32))) * aU
	aW = (int32(uint32(aV)>>(uint(ag)%32)) ^ aV) * aU
	bY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aX = int32(uint32(aW)>>(uint(ag)%32)) ^ aW
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX & (y - 1)
	aZ = bY + aY<<2
	K = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if K != 0 {
		goto Y
	}
Z:
	if d != K {
		goto aa
	}
ab:
	m.StepsLeft = b
	return base.B2i32(d != K)
Y:
	if d != K {
		aX = aY + 1
		goto X
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	goto ab
x:
	a0 = 0
	b0 = m.G1
	if b0 == 2 {
		goto ac
	}
	a1 = a0
ad:
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	a2 = a0
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	am = a1
ah:
	cg = m.G1
	a3 = 0
	if base.B2i32(cg == a3)|base.B2i32(a2 == a3) != 0 {
		goto ai
	}
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
al:
	a5 = 1
	cu = m.G1
	if cu == a5 {
		z = ah
		A = c
		B = d
		C = ai
		D = aj
		E = ak
		F = al
		G = a5
		goto a
	}
	goto y
ac:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	a1 = b6
	goto ad
am:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + a4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = am
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + a4
	goto al
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	a2 = cd
	goto af
ag:
	cf = m.G0
	r = cf - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 83
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16786284
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16886418
	*(*int32)(unsafe.Add(a, uint32(r))) = 16922884
	am = r
	goto ah
ai:
	m.StepsLeft = b - 1
	ch = Fn8169(m, 18622928, 16974679, am)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a6 = 0
	cx = m.G1
	if cx == 2 {
		goto an
	}
	a7 = a6
ao:
	cE = m.G1
	if cE == 2 {
		goto ap
	}
	a8 = a6
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	an = a7
as:
	cN = m.G1
	a9 = 0
	if base.B2i32(cN == a9)|base.B2i32(a8 == a9) != 0 {
		goto at
	}
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
aw:
	c1 = m.G1
	if c1 == 1 {
		z = L
		A = c
		B = d
		C = N
		D = O
		E = P
		F = Q
		G = 2
		goto a
	}
	goto B
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a7 = cD
	goto ao
ax:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + bb
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = an
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + bb
	goto aw
ap:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a8 = cK
	goto aq
ar:
	cM = *(*int32)(unsafe.Add(a, _consts[90]))
	an = cM
	goto as
at:
	ba = 1
	m.StepsLeft = b - 1
	cO = Fn8174(m, 16965872, 33, ba, an)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == ba {
		goto ax
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bc = 0
	c4 = m.G1
	if c4 == 2 {
		goto ay
	}
	bd = bc
az:
	db = m.G1
	if db == 2 {
		goto aA
	}
	be = bc
aB:
	di = m.G1
	if di == 0 {
		goto aC
	}
	aw = bd
aD:
	dk = m.G1
	bf = 0
	if base.B2i32(dk == bf)|base.B2i32(be == bf) != 0 {
		goto aE
	}
aF:
	dn = m.G1
	if dn == 0 {
		goto aG
	}
aH:
	dy = m.G1
	if dy == 1 {
		z = ao
		A = ap
		B = aq
		C = ar
		D = as
		E = at
		F = av
		G = 3
		goto a
	}
	goto F
ay:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bd = da
	goto az
aI:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bg
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aw
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + bg
	goto aH
aA:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	be = dh
	goto aB
aC:
	dj = m.G0
	s = dj - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 65
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16786848
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16886418
	*(*int32)(unsafe.Add(a, uint32(s))) = 16922829
	aw = s
	goto aD
aE:
	m.StepsLeft = b - 1
	dl = Fn8169(m, 18622928, 16974679, aw)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bp = 0
	dB = m.G1
	if dB == 2 {
		goto aJ
	}
	bq = bp
aK:
	dI = m.G1
	if dI == 2 {
		goto aL
	}
	br = bp
aM:
	dP = m.G1
	if dP == 0 {
		goto aN
	}
	ax = bq
aO:
	dR = m.G1
	bs = 0
	if base.B2i32(dR == bs)|base.B2i32(br == bs) != 0 {
		goto aP
	}
aQ:
	dU = m.G1
	if dU == 0 {
		goto aR
	}
aS:
	d5 = m.G1
	if d5 == 1 {
		z = bh
		A = bi
		B = bj
		C = bk
		D = bl
		E = bm
		F = bo
		G = 4
		goto a
	}
	goto J
aJ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bq = dH
	goto aK
aT:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bt
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ax
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bt
	goto aS
aL:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	br = dO
	goto aM
aN:
	dQ = m.G0
	t = dQ - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 65
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16786848
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16886418
	*(*int32)(unsafe.Add(a, uint32(t))) = 16922829
	ax = t
	goto aO
aP:
	m.StepsLeft = b - 1
	dS = Fn8169(m, 18622928, 16974679, ax)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8097(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, ag, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as int32
	var at, D, au, av, aw, ax, ay, az, aA, E, aB, aC, aD, F, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, G, h, H, i, I, J, j, K, e, t int32
	var L, u, N, O, P, v, w, Q, x, R, n, S, d, o, p, aM int32
	var y, T, q, z, U, V, A, f, B, k, W, C, X, Y, r, s int32
	var Z, aa, aN, ab, ac, aO, ad, l, aP, aQ, aR, aS, aT, ae, aU, aV int32
	var aW, aX, aY int32
	g = 0
	af = m.G1
	if af == 2 {
		goto i
	}
	c = l0
j:
	am = m.G1
	an = m.G1
	if an == 2 {
		goto k
	}
	D = g
l:
	if base.B2i32(am == 0)|base.B2i32(D == 0) != 0 {
		goto m
	}
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = al
	goto j
p:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + ae
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = c
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + ae
	m.StepsLeft = b
	return 0
k:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto l
m:
	au = m.G1
	if au == 2 {
		goto q
	}
	E = 0
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
t:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(E == F) != 0 {
		goto u
	}
d:
	aK = m.G1
	if aK == 1 {
		goto p
	}
	goto n
v:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	goto d
q:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = aA
	goto r
s:
	aC = *(*int32)(unsafe.Add(a, _consts[91]))
	if aC != -1 {
		goto d
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn8080(m)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto v
	}
	goto d
o:
	if c&3 == 0 {
		e = c
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G == 0 {
		goto w
	}
	if G != 61 {
		goto x
	}
	o = c
f:
	if c == o {
		goto y
	}
	p = o - c
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p+c))))
	if aM != 0 {
		l = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	if y == 0 {
		l = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T == 0 {
		l = g
		goto c
	}
	q = T
	z = y + 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto A
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if U == 0 {
		goto B
	}
	V = 1
	A = c + V
	f = q
	B = p - V
	k = U
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != W {
		r = f
		s = k
		goto e
	}
	if W == 0 {
		r = f
		s = k
		goto e
	}
	if B == 0 {
		r = f
		s = k
		goto e
	}
	C = 1
	X = f + C
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Y != 0 {
		A = A + C
		f = X
		B = B - C
		k = Y
		goto C
	}
	r = X
	s = 0
e:
	Z = r
	aa = s
D:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = aa - aN
E:
	if ab == 0 {
		goto F
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad != 0 {
		q = ad
		z = z + 4
		goto z
	}
	l = g
c:
	m.StepsLeft = b
	return l
a:
	o = d
	goto f
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	L = -2139062144
	if (16843008-t|t)&L != L {
		x = e
		goto h
	}
	u = e
	N = t
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N ^ 1027423549
	P = -2139062144
	if (16843008-O|O)&P != P {
		x = u
		goto h
	}
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = -2139062144
	if (16843008-w|w)&Q == Q {
		u = v
		N = w
		goto G
	}
	x = v
h:
	R = x - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = R + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if S == 0 {
		d = n
		goto a
	}
	if S != 61 {
		R = n
		goto H
	}
	d = n
	goto a
x:
	h = c + 1
	if h&3 == 0 {
		goto I
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		d = h
		goto a
	}
	if H == 61 {
		d = h
		goto a
	}
	i = c + 2
	if i&3 == 0 {
		goto J
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		d = i
		goto a
	}
	if I == 61 {
		d = i
		goto a
	}
	J = 3
	j = c + J
	if j&J == 0 {
		goto K
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		d = j
		goto a
	}
	if K == 61 {
		d = j
		goto a
	}
	e = c + 4
	goto b
w:
	o = c
	goto f
I:
	e = h
	goto b
J:
	e = i
	goto b
K:
	e = j
	goto b
y:
	m.StepsLeft = b
	return 0
L:
	l = ac + 1
	goto c
A:
	ab = 0
	goto E
B:
	Z = q
	aa = 0
	goto D
F:
	ac = q + p
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aO == 61 {
		goto L
	}
	goto g
	goto g
}
