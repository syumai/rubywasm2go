package p110

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p100"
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
	Fn4103(m, ad, 6, 10)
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
	cT = Fn7569(m, L, ak, al, aP)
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
	ap = 16893705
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
	dD = Fn7409(m, ao, ap, O)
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
	Fn4103(m, as, 6, 10)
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
	eJ = Fn8771(m, u, be, 7)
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
	Fn4111(m, V, 7)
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
	eR = Fn6531(m, 16834828)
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
	eW = Fn6056(m, bg, aa, ab)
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
	Fn4091(m, aw)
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
	Fn7533(m, c)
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
	ap = base.B2i32(A == 17199156)
	if A == 17199156 {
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
	Fn3988(m, k, 17199156)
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
	if R == 17199156 {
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
	Fn3988(m, D, 17199156)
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
	Fn4072(m, c)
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
	Fn3989(m, c, 16870980)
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
	Fn3989(m, u, 16870980)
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
	Fn3962(m, aj, 16878603, 0)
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
func Fn343(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	bM = Fn8594(m, n, 60, ay, L)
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
	ah = 18701352
ad:
	cV = *(*float64)(unsafe.Add(a, uint32(ah)))
	N = ah
	u = cV
	goto b
ac:
	ah = 18701344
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
	cX = *(*float64)(unsafe.Add(a, _consts[4]))
	aA = w
	bk = cX
	goto x
ae:
	cW = *(*float64)(unsafe.Add(a, _consts[5]))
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
	Fn383(m, b3, f, d+16, d+12)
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
	Fn383(m, aJ+p+1, f, d+16, d+12)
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
	bV = Fn382(m, c, 12, aj^31, f, d+28, d+24, d+20, d+8)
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
	bZ = Fn382(m, c, 1, P, f, d+28, d+24, O, d+20)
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
	Fn348(m, R, o, q)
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
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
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
	cf = Fn8594(m, g, S, aZ, j)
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
	Fn344(m, n, ae, W, r)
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
	Fn344(m, n, l, Y, r)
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
	Fn383(m, cE, l, e+16, e+12)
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
	Fn383(m, a9+z+1, l, e+16, e+12)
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
	cw = Fn382(m, h, 12, ar^31, l, e+28, e+24, e+20, e+8)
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
	cA = Fn382(m, h, 1, Z, l, e+28, e+24, t, e+20)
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
	eE = *(*int32)(unsafe.Add(a, _consts[7]))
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
	eY = Fn3990(m, ar, 18082768)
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
	e4 = Fn7943(m, cZ, as, K+12)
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
	fl = *(*int32)(unsafe.Add(a, _consts[7]))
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
	fI = Fn3990(m, i, 18082768)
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
	fN = Fn7946(m, n, O)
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
	fQ = Fn7938(m, 0)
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
	fV = Fn7944(m, aw, O, l)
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
	Fn4071(m, S)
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
	gw = Fn5895(m, aF, aH)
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
	gB = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = gB
	aK = o + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3962(m, aJ, 16975469, aK)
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
	gG = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = gG
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn3962(m, aL, 16975522, A)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16962156
	gW = *(*int32)(unsafe.Add(a, _consts[9]))
	aM = gW
	goto U
V:
	m.StepsLeft = b - 1
	Fn3962(m, aM, 16819443, c)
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
	g4 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ho = Fn3990(m, aP, 18082768)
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
	hu = Fn7943(m, ds, aQ, V+12)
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
	hL = *(*int32)(unsafe.Add(a, _consts[7]))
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
	h8 = Fn3990(m, j, 18082768)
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
	id = Fn7946(m, q, Y)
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
	ih = Fn7938(m, 0)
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
	im = Fn7944(m, aU, Y, p)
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
	Fn4071(m, ac)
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
	iW = Fn5895(m, a3, a5)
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
	i1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a7 = i1
	a8 = r + 16
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3962(m, a7, 16975469, a8)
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
	i6 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = i6
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn3962(m, a9, 16975522, E)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16975294
	jm = *(*int32)(unsafe.Add(a, _consts[9]))
	ba = jm
	bb = c + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3962(m, ba, 16819443, bb)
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
	jw = *(*int32)(unsafe.Add(a, _consts[7]))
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
	jQ = Fn3990(m, bf, 18082768)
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
	jW = Fn7943(m, dY, bg, af+12)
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
	kd = *(*int32)(unsafe.Add(a, _consts[7]))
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
	kA = Fn3990(m, k, 18082768)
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
	kF = Fn7946(m, t, ai)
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
	kI = Fn7938(m, 0)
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
	kN = Fn7944(m, bk, ai, s)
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
	Fn4071(m, am)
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
	ln = Fn5895(m, bt, bv)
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
	ls = *(*int32)(unsafe.Add(a, _consts[8]))
	bx = ls
	by = u + 16
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn3962(m, bx, 16975469, by)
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
	lx = *(*int32)(unsafe.Add(a, _consts[8]))
	bz = lx
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn3962(m, bz, 16975522, I)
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
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 16975225
	lN = *(*int32)(unsafe.Add(a, _consts[9]))
	cM = lN
	cN = v + 32
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3962(m, cM, 16819443, cN)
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
func Fn718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aA, aB, aC, aD, aE, s, aF, aG, aH, aI, aJ, aK, c, e, x int32
	var ab, ac, y, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, ad, t, h int32
	var aU, aV, ae, af, L, z, f, aW, E, N, O, aX, ag, aY, aZ, ah int32
	var a0, ai, a1, P, F, i, j, a2, a3, a4, a5, a6, a7, aj, a8, a9 int32
	var d, Q, ba, bb, bc, bd, be, bf, bg, ak, bh, al, bi, am, an, bj int32
	var bk, bl, bm, bn, bo, bp, ao, bq, br, bs, bt, bu, bv, bw, ap, bx int32
	var by, u, R, bz, aq, bA, bB, bC, bD, bE, bF, bG, bH, ar, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, as, bQ, bR, bS, bT, bU, bV, at, bW, bX int32
	var bY, au, av, bZ, G, b0, H, b1, b2, b3, I, b4, A, B, C, D int32
	var b5, b6, b7, J, S, T, U, b8, b9, ca, V, W, X, Y, cb, cc int32
	var K, cd, ce, cf, aw, ax, Z, ay, az, cg, ch, ci, aa, cj, ck, cl int32
	var k, l, n, o, p, q, cm, cn, co, cp, cq, cr, v, cs, ct, cu int32
	var w int64
	_ = bA
	r = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	e = l1
	x = r
	ab = r
	ac = r
	y = r
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	g = r
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	t = ab
	h = ac
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	L = x
	z = t
	f = y
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	O = L
m:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(g == ag) != 0 {
		goto n
	}
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	ah = O
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	F = e
	i = ah
	j = z
s:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	G = F
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	H = G
w:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	I = H
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	A = I
	B = i
	C = j
	D = f
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	J = A
	S = B
	T = C
	U = D
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	V = J
	W = S
	X = T
	Y = U
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	K = c
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	aw = K
	ax = V
	Z = W
	ay = X
	az = Y
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	aa = aw
P:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
R:
	cl = m.G1
	if cl == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aF
	e = aK
	x = aG
	ab = aH
	ac = aI
	y = aJ
	goto e
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	m.StepsLeft = b
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto g
h:
	aT = m.G0
	ad = aT + -64
	m.G0 = ad
	t = base.B2i32(c == 0)
	h = ad
	goto i
j:
	if t != 0 {
		A = e
		B = x
		C = t
		D = y
		goto b
	}
	if c&3 != 0 {
		A = e
		B = x
		C = t
		D = y
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		A = e
		B = x
		C = t
		D = y
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ae & -2
	L = af
	z = af
	f = ae
	goto k
l:
	E = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17216376 {
		ah = E
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if N != 0 {
		E = N
		goto T
	}
	O = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn3988(m, z, 17216376)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		k = c
		l = e
		n = O
		o = z
		p = f
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ai = c + 20
	if f&1 == 0 {
		goto U
	}
	P = ai
V:
	if e&1 == 0 {
		J = e
		S = P
		T = z
		U = f
		goto D
	}
	F = e >> 1
	i = P
	j = h + 8
	goto s
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	P = a1
	goto V
t:
	a3 = m.G1
	if a3 == 2 {
		goto W
	}
	d = j
	Q = F
X:
	ba = m.G1
	if ba == 2 {
		goto Y
	}
	ak = r
Z:
	bh = m.G1
	if d != 0 {
		goto aa
	}
	al = 1
ab:
	if al != 0 {
		goto ac
	}
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = 1
	bZ = m.G1
	if bZ == av {
		k = c
		l = F
		n = i
		o = j
		p = f
		q = av
		goto a
	}
	G = au
	goto u
W:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d = a8
	Q = a9
	goto X
af:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(at))) = d
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	au = 0
	goto c
Y:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ak = bg
	goto Z
aa:
	al = bh
	goto ab
ac:
	bi = m.G1
	am = 0
	if base.B2i32(bi == am)|base.B2i32(ak == am) != 0 {
		goto ag
	}
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	goto ad
ag:
	an = 0
	bj = m.G1
	if bj == 2 {
		goto aj
	}
	ao = an
ak:
	bq = m.G1
	if bq == 2 {
		goto al
	}
	ap = an
am:
	bx = m.G1
	if bx == 0 {
		goto an
	}
	R = ao
ao:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(ap == aq) != 0 {
		goto ap
	}
aq:
	bC = m.G1
	if bC == 0 {
		goto ar
	}
as:
	bN = m.G1
	if bN == 1 {
		goto af
	}
	goto ah
aj:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ao = bp
	goto ak
at:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ar
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = R
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ar
	goto as
al:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = bw
	goto am
an:
	by = m.G0
	u = by - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 674
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16864337
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908092
	*(*int32)(unsafe.Add(a, uint32(u))) = 16789843
	R = u
	goto ao
ap:
	m.StepsLeft = b - 1
	bA = Fn9792(m, 18700336, 17010044, R)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	as = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	au = as
	goto c
v:
	if G == 0 {
		V = G
		W = i
		X = j
		Y = f
		goto H
	}
	H = h + 8
	goto w
x:
	m.StepsLeft = b - 1
	b2 = Fn581(m, i, H)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = c
		l = H
		n = i
		o = j
		p = f
		q = 2
		goto a
	}
	I = b2
	goto y
z:
	if I == 0 {
		aw = c
		ax = I
		Z = i
		ay = j
		az = f
		goto N
	}
	m.G0 = h - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16825840)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		k = c
		l = A
		n = B
		o = C
		p = D
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn3965(m, J, 21)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		k = c
		l = J
		n = S
		o = T
		p = U
		q = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cc = *(*int32)(unsafe.Add(a, _consts[10]))
	K = cc
	goto J
K:
	m.StepsLeft = b - 1
	Fn3962(m, K, 16789474, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = K
		l = V
		n = W
		o = X
		p = Y
		q = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	ci = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = ci
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3962(m, aa, 16819443, h)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = aa
		l = ax
		n = Z
		o = ay
		p = az
		q = 6
		goto a
	}
	goto R
S:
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
	J = 16791246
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
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = b5
	goto Y
Z:
	m.StepsLeft = d - 1
	b7 = Fn7496(m, ap, J, an, ao)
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
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	L = cm
	y = cl
	z = p + 16
	goto u
v:
	ar = 1
	m.StepsLeft = d - 1
	co = Fn8594(m, y, L, ar, z)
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
	Q = 16791210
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
	cS = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = cS
	goto aj
ak:
	m.StepsLeft = d - 1
	cU = Fn7496(m, ay, Q, aw, ax)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = c8
	aB = c9
	goto E
F:
	a9 = 1
	m.StepsLeft = d - 1
	db = Fn8594(m, aA, aB, a9, p)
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
func Fn884(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bi, bj, bk, bl, bm, u, bn, bo, bp, bq, br, bs, h, T, aJ int32
	var aK, aq, ar, bt, bu, bv, bw, bx, by, bz, F, bA, aL, as, U, bB int32
	var aM, e, d, aN, aO, aP, bC, aQ, aR, g, b, f, bD, aS, q, bE int32
	var bF, bG, aT, at, v, G, au, V, H, W, X, bH, aU, bI, bJ, av int32
	var Y, aV, aw, bK, r, w, aW, aX, bL, aY, x, bM, bN, ax, I, Z int32
	var aa, bO, aZ, bP, bQ, ay, ab, a0, az, bR, ac, l, a1, aA, bS, bT int32
	var aB, bU, a2, y, ad, bV, aC, ae, aD, aE, aF, bW, bX, af, s, J int32
	var K, bY, bZ, a3, aG, a4, a5, a6, b0, a7, a8, a9, n, o, i, k int32
	var p, b1, ag, b2, ba, bb, z, t, A, B, C, b3, bc, L, N, O int32
	var P, Q, R, b4, S, ah, aH, bd, be, bf, b5, b6, aI, b7, b8, b9 int32
	var j, ca, cb, bg, ai, cc, aj, ak, al, am, an, ao, ap, cd, ce, cf int32
	var cg, ch, ci, D, cj, ck, cl int32
	var bh, cm, cn int64
	E = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	h = l0
	T = l1
	aJ = E
	aK = E
	aq = E
	ar = E
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	F = E
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	as = aJ
	U = aK
m:
	bB = m.G1
	if U != 0 {
		goto n
	}
	aM = 1
o:
	if aM != 0 {
		goto p
	}
	S = h
	ah = T
	aH = as
	bd = U
	be = aq
	bf = ar
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	aI = bd
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(F == 3) != 0 {
		goto t
	}
	j = aH
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	ai = ah
e:
	cc = m.G1
	if cc == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	h = bn
	T = bo
	aJ = bp
	aK = bq
	aq = bs
	ar = br
	goto i
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ap
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = an
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 24
	m.StepsLeft = c
	return
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	F = bz
	goto k
l:
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	as = aL
	U = base.B2i32(aL == 0)
	goto m
n:
	aM = bB
	goto o
p:
	e = T
	d = as
	aN = U
	aO = aq
	aP = ar
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = m.G1
	if bC == 0 {
		goto z
	}
	g = aN
	b = aO
	f = aP
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	V = e
	H = d
	W = g
	X = f
C:
	bH = m.G1
	aU = 0
	if base.B2i32(bH == aU)|base.B2i32(F == aU) != 0 {
		goto D
	}
E:
	bJ = m.G1
	if bJ == 0 {
		n = V
		o = H
		i = W
		k = b
		p = X
		goto a
	}
	av = V
	Y = H
	aV = W
	aw = X
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	r = av
	w = Y
	aW = aV
	aX = aw
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	I = w
	Z = aW
	aa = aX
J:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		n = r
		o = I
		i = Z
		k = b
		p = aa
		goto a
	}
	ay = r
	ab = I
	a0 = Z
	az = aa
M:
	bR = m.G1
	if bR == 0 {
		goto N
	}
	ac = ay
	l = ab
	a1 = a0
	aA = az
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	aB = a1
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	ae = l
	aD = aB
	aE = b
	aF = aA
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(F == 2) != 0 {
		goto T
	}
U:
	af = ae
	s = aD
	J = aE
	K = aF
f:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	a3 = ac
	aG = af
	a4 = s
	a5 = J
	a6 = K
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	a8 = a3
	a9 = a4
Y:
	n = a8
	o = aG
	i = a9
	k = a5
	p = a6
a:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	ba = n
	bb = o
aa:
	z = ba
	t = bb
	A = i
	B = k
	C = p
c:
	b3 = m.G1
	if t != 0 {
		goto ab
	}
	bc = 1
ac:
	if bc == 0 {
		e = z
		d = t
		aN = A
		aO = B
		aP = C
		goto y
	}
	L = h
	N = z
	O = t
	P = A
	Q = B
	R = C
d:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	S = L
	ah = N
	aH = O
	bd = P
	be = Q
	bf = R
	goto q
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = int32(uint32(aQ)>>8) & 127
	g = aR
	b = aQ & 128
	f = aR - 1
	goto A
B:
	switch f {
	case 0:
		a3 = e
		aG = d
		a4 = g
		a5 = b
		a6 = f
		goto W
	case 1, 2:
		goto ae
	case 3:
		av = e
		Y = d
		aV = g
		aw = f
		goto F
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 19:
		L = h
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	case 6:
		r = e
		w = d
		aW = g
		aX = f
		goto H
	case 17:
		goto af
	case 18:
		ac = e
		l = d
		a1 = g
		aA = f
		goto O
	case 20:
		ay = e
		ab = d
		a0 = g
		az = f
		goto M
	default:
	}
	aS = base.B2i32(g != 95)
	if g != 95 {
		L = aS
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	}
	if b != 0 {
		L = aS
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	}
	ai = e
	goto e
ae:
	at = d + 32
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if G == 0 {
		goto ag
	}
	au = d + 28
	if v == 0 {
		goto ah
	}
	V = v
	H = au
	W = at
	X = G
	goto C
af:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	bE = base.B2i32(b == 0)
	if b == 0 {
		z = e
		t = q
		A = bE
		B = b
		C = f
		goto c
	}
	bF = base.B2i32(q == 0)
	if q == 0 {
		z = e
		t = q
		A = bF
		B = b
		C = f
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = bG | 128
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	z = e
	t = q
	A = aT
	B = b
	C = f
	goto c
ag:
	if v != 0 {
		n = v
		o = d
		i = at
		k = b
		p = G
		goto a
	}
	L = h
	N = v
	O = d
	P = at
	Q = b
	R = G
	goto d
ah:
	n = v
	o = au
	i = au
	k = b
	p = G
	goto a
D:
	m.StepsLeft = c - 1
	Fn884(m, h, H)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aj = h
		ak = V
		al = H
		am = W
		an = b
		ao = X
		ap = 0
		goto b
	}
	goto E
G:
	n = av
	o = Y
	i = Y + 28
	k = b
	p = aw
	goto a
I:
	aY = w + 32
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bM == 0 {
		goto ai
	}
	ax = w + 28
	if x == 0 {
		goto aj
	}
	I = ax
	Z = aY
	aa = x
	goto J
ai:
	bN = base.B2i32(x == 0)
	if x == 0 {
		ai = r
		goto e
	}
	n = r
	o = bN
	i = aY
	k = b
	p = x
	goto a
aj:
	n = r
	o = ax
	i = ax
	k = b
	p = x
	goto a
K:
	m.StepsLeft = c - 1
	Fn884(m, h, I)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	bP = m.G1
	if bP == aZ {
		aj = h
		ak = r
		al = I
		am = Z
		an = b
		ao = aa
		ap = aZ
		goto b
	}
	goto L
N:
	n = ay
	o = ab
	i = ab + 24
	k = b
	p = az
	goto a
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aB = base.B2i32(bT == 0)
	goto Q
R:
	if aB == 0 {
		goto ak
	}
	a2 = l + 28
	y = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ad == 0 {
		goto al
	}
	aC = l + 24
	if y == 0 {
		goto am
	}
	ae = aC
	aD = a2
	aE = y
	aF = ad
	goto S
ak:
	af = l
	s = l + 28
	J = b
	K = aA
	goto f
al:
	bV = base.B2i32(y == 0)
	if y == 0 {
		ai = ac
		goto e
	}
	af = bV
	s = a2
	J = y
	K = ad
	goto f
am:
	af = aC
	s = aC
	J = y
	K = ad
	goto f
T:
	m.StepsLeft = c - 1
	Fn884(m, h, ae)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aj = h
		ak = ac
		al = ae
		am = aD
		an = aE
		ao = aF
		ap = 2
		goto b
	}
	goto U
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	z = s
	t = bZ
	A = s
	B = J
	C = K
	goto c
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	a8 = a7
	a9 = a7 + 24
	goto Y
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto g
	}
	if ag == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 | 128
g:
	ba = i
	bb = ag
	goto aa
ab:
	bc = b3
	goto ac
ad:
	m.StepsLeft = c
	return
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+204))
	aI = b6
	goto s
t:
	m.StepsLeft = c - 1
	b8 = Fn5837(m, aI, 95, 24)
	a = m.M
	c = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aj = S
		ak = ah
		al = aH
		am = aI
		an = be
		ao = bf
		ap = 3
		goto b
	}
	j = b8
	goto u
v:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bh
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bh
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 24320
	cm = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cn
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cb & 32767
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	bg = *(*int32)(unsafe.Add(a, uint32(S)+208))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(S)+208)) = bg + 1
	m.StepsLeft = c
	return
w:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto x
}
func Fn994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, V, W, X, Y, Z, aa, ab, ac, k, ad, a8, a9, ba, bb, bc int64
	var bd, be, bf, ae, aq, bg, ar, G, as, bh, at, v, au, H, av, I int64
	var aw, w, ax, l, bi, bj, bk, bl, bm, bn, bo, bp, b9, bq, br, bs int64
	var af, ay, J, az, bt, aA, x, aB, K, aC, y, aD, L, aE, bu, aF int64
	var ca, cb, aG, aH, bv, cc, bw, bx, by, cd, ce, ag, ah, bz, bA, bB int64
	var bC, bD, bE, bF, bG, ai, aI, bH, aJ, N, aK, bI, aL, z, aM, O int64
	var aN, P, aO, A, aP, n, bJ, bK, bL, bM, bN, bO, bP, bQ, cf, bR int64
	var bS, bT, aj, aQ, Q, aR, bU, aS, B, aT, R, aU, C, aV, S, aW int64
	var bV, aX, cg, ch, aY, aZ, bW, ci, bX, bY, bZ, o, c, d, e, f int64
	var g, h, i, p, q, r, s, t int64
	var u, D, cj, b0, b1, b2, ak, T, a0, b3, a1, a2, E, a3, al, am int32
	var b4, b5, ck, an, U, a4, b6, a5, a6, F, a7, ao, ap, b7, b8 int32
	if l1 != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		V = 56
		W = 65280
		X = 40
		Y = 16711680
		Z = 24
		aa = 4278190080
		ab = 8
		ac = j<<(uint(V)%64) | j&W<<(uint(X)%64) | (j&Y<<(uint(Z)%64) | j&aa<<(uint(ab)%64)) | (int64(uint64(j)>>(uint(ab)%64))&aa | int64(uint64(j)>>(uint(Z)%64))&Y | (int64(uint64(j)>>(uint(X)%64))&W | int64(uint64(j)>>(uint(V)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ac
		k = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		ad = k<<(uint(V)%64) | k&W<<(uint(X)%64) | (k&Y<<(uint(Z)%64) | k&aa<<(uint(ab)%64)) | (int64(uint64(k)>>(uint(ab)%64))&aa | int64(uint64(k)>>(uint(Z)%64))&Y | (int64(uint64(k)>>(uint(X)%64))&W | int64(uint64(k)>>(uint(V)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ad
		u = l0 + 80
		D = int32(uint32(base.I32_wrap_i64(j))>>3) & 127
		if D != 0 {
			cj = 128
			*(*uint8)(unsafe.Add(a, uint32(D+u))) = uint8(cj)
			b0 = D + 1
			if uint32(D) <= 111 {
				b1 = 111 - D
				if b1 == 0 {
					ag = ad
					ah = ac
				} else {
					base.MemoryFill(m, u+b0, int32(0), b1)
					ag = ad
					ah = ac
				}
			} else {
				if D == 127 {
				} else {
					b2 = D ^ 127
					if b2 == 0 {
					} else {
						base.MemoryFill(m, u+b0, int32(0), b2)
					}
				}
				ak = l0 + 80
				a8 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				a9 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				ba = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				bb = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				bc = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				bd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				bf = *(*int64)(unsafe.Add(a, uint32(l0)))
				aq = ba
				ar = bc
				as = be
				at = a8
				au = a9
				av = bb
				aw = bd
				ax = bf
				a0 = 0
				ae = aq
				bg = ar
				G = as
				bh = at
				v = au
				H = av
				I = aw
				w = ax
				T = a0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					l = *(*int64)(unsafe.Add(a, uint32(u+T)))
					bi = 56
					bj = 65280
					bk = 40
					bl = 16711680
					bm = 24
					bn = 4278190080
					bo = 8
					bp = l<<(uint(bi)%64) | l&bj<<(uint(bk)%64) | (l&bl<<(uint(bm)%64) | l&bn<<(uint(bo)%64)) | (int64(uint64(l)>>(uint(bo)%64))&bn | int64(uint64(l)>>(uint(bm)%64))&bl | (int64(uint64(l)>>(uint(bk)%64))&bj | int64(uint64(l)>>(uint(bi)%64))))
					*(*int64)(unsafe.Add(a, uint32(l0+T+80))) = bp
					b9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
					bq = b9 + (bp + (bg + (base.I64_rotl(v, int64(50)) ^ base.I64_rotl(v, int64(46)) ^ base.I64_rotl(v, int64(23))) + (H ^ (H^ae)&v)))
					br = bq + (base.I64_rotl(w, int64(36)) ^ base.I64_rotl(w, int64(30)) ^ base.I64_rotl(w, int64(25)) + (w&(G^I) ^ G&I))
					bs = bh + bq
					b3 = T + 8
					if b3 != 128 {
						aq = v
						ar = H
						as = w
						at = I
						au = bs
						av = ae
						aw = G
						ax = br
						a0 = b3
						ae = aq
						bg = ar
						G = as
						bh = at
						v = au
						H = av
						I = aw
						w = ax
						T = a0
						continue
					}
					break
					break
				}
				a2 = 17311696
				ay = v
				az = w
				aA = H
				aB = bs
				aC = ae
				aD = br
				aE = G
				aF = I
				a3 = 30
				a1 = a2
				af = ay
				J = az
				bt = aA
				x = aB
				K = aC
				y = aD
				L = aE
				bu = aF
				E = a3
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					al = 15
					am = 3
					b4 = ak + (E-14)&al<<(uint(am)%32)
					ca = *(*int64)(unsafe.Add(a, uint32(b4)))
					cb = *(*int64)(unsafe.Add(a, uint32(ak+(E-5)&al<<(uint(am)%32))))
					aG = *(*int64)(unsafe.Add(a, uint32(ak+(E-13)&al<<(uint(am)%32))))
					aH = *(*int64)(unsafe.Add(a, uint32(ak+E&al<<(uint(am)%32))))
					bv = ca + (cb + (base.I64_rotl(aG, int64(63)) ^ base.I64_rotl(aG, int64(56)) ^ int64(uint64(aG)>>7)) + (base.I64_rotl(aH, int64(45)) ^ base.I64_rotl(aH, int64(3)) ^ int64(uint64(aH)>>6)))
					*(*int64)(unsafe.Add(a, uint32(b4))) = bv
					cc = *(*int64)(unsafe.Add(a, uint32(a1)))
					bw = bv + (cc + (bt + (base.I64_rotl(x, int64(50)) ^ base.I64_rotl(x, int64(46)) ^ base.I64_rotl(x, int64(23))) + (K ^ (K^af)&x)))
					bx = base.I64_rotl(y, int64(36)) ^ base.I64_rotl(y, int64(30)) ^ base.I64_rotl(y, int64(25)) + (y&(J^L) ^ J&L) + bw
					by = bw + bu
					b5 = E + 1
					if b5 != 94 {
						a2 = a1 + 8
						ay = x
						az = y
						aA = K
						aB = by
						aC = af
						aD = bx
						aE = J
						aF = L
						a3 = b5
						a1 = a2
						af = ay
						J = az
						bt = aA
						x = aB
						K = aC
						y = aD
						L = aE
						bu = aF
						E = a3
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+56)) = K + bc
				*(*int64)(unsafe.Add(a, uint32(l0)+48)) = af + bb
				*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x + ba
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by + a9
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L + a8
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J + bd
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y + be
				*(*int64)(unsafe.Add(a, uint32(l0))) = bx + bf
				base.MemoryFill(m, u, int32(0), int32(112))
				cd = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				ce = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				ag = ce
				ah = cd
			}
		} else {
			base.MemoryFill(m, u, int32(0), int32(112))
			ck = 128
			*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ck)
			ag = ad
			ah = ac
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+200)) = ah
		*(*int64)(unsafe.Add(a, uint32(l0)+192)) = ag
		an = l0 + 80
		bz = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		bA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		bB = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		bC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		bD = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		bE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		bG = *(*int64)(unsafe.Add(a, uint32(l0)))
		aI = bB
		aJ = bD
		aK = bF
		aL = bz
		aM = bA
		aN = bC
		aO = bE
		aP = bG
		a4 = 0
		ai = aI
		bH = aJ
		N = aK
		bI = aL
		z = aM
		O = aN
		P = aO
		A = aP
		U = a4
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			n = *(*int64)(unsafe.Add(a, uint32(u+U)))
			bJ = 56
			bK = 65280
			bL = 40
			bM = 16711680
			bN = 24
			bO = 4278190080
			bP = 8
			bQ = n<<(uint(bJ)%64) | n&bK<<(uint(bL)%64) | (n&bM<<(uint(bN)%64) | n&bO<<(uint(bP)%64)) | (int64(uint64(n)>>(uint(bP)%64))&bO | int64(uint64(n)>>(uint(bN)%64))&bM | (int64(uint64(n)>>(uint(bL)%64))&bK | int64(uint64(n)>>(uint(bJ)%64))))
			*(*int64)(unsafe.Add(a, uint32(l0+U+80))) = bQ
			cf = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
			bR = cf + (bQ + (bH + (base.I64_rotl(z, int64(50)) ^ base.I64_rotl(z, int64(46)) ^ base.I64_rotl(z, int64(23))) + (O ^ (O^ai)&z)))
			bS = bR + (base.I64_rotl(A, int64(36)) ^ base.I64_rotl(A, int64(30)) ^ base.I64_rotl(A, int64(25)) + (A&(N^P) ^ N&P))
			bT = bI + bR
			b6 = U + 8
			if b6 != 128 {
				aI = z
				aJ = O
				aK = A
				aL = P
				aM = bT
				aN = ai
				aO = N
				aP = bS
				a4 = b6
				ai = aI
				bH = aJ
				N = aK
				bI = aL
				z = aM
				O = aN
				P = aO
				A = aP
				U = a4
				continue
			}
			break
			break
		}
		a6 = 17311696
		aQ = z
		aR = A
		aS = O
		aT = bT
		aU = ai
		aV = bS
		aW = N
		aX = P
		a7 = 30
		a5 = a6
		aj = aQ
		Q = aR
		bU = aS
		B = aT
		R = aU
		C = aV
		S = aW
		bV = aX
		F = a7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ao = 15
			ap = 3
			b7 = an + (F-14)&ao<<(uint(ap)%32)
			cg = *(*int64)(unsafe.Add(a, uint32(b7)))
			ch = *(*int64)(unsafe.Add(a, uint32(an+(F-5)&ao<<(uint(ap)%32))))
			aY = *(*int64)(unsafe.Add(a, uint32(an+(F-13)&ao<<(uint(ap)%32))))
			aZ = *(*int64)(unsafe.Add(a, uint32(an+F&ao<<(uint(ap)%32))))
			bW = cg + (ch + (base.I64_rotl(aY, int64(63)) ^ base.I64_rotl(aY, int64(56)) ^ int64(uint64(aY)>>7)) + (base.I64_rotl(aZ, int64(45)) ^ base.I64_rotl(aZ, int64(3)) ^ int64(uint64(aZ)>>6)))
			*(*int64)(unsafe.Add(a, uint32(b7))) = bW
			ci = *(*int64)(unsafe.Add(a, uint32(a5)))
			bX = bW + (ci + (bU + (base.I64_rotl(B, int64(50)) ^ base.I64_rotl(B, int64(46)) ^ base.I64_rotl(B, int64(23))) + (R ^ (R^aj)&B)))
			bY = base.I64_rotl(C, int64(36)) ^ base.I64_rotl(C, int64(30)) ^ base.I64_rotl(C, int64(25)) + (C&(Q^S) ^ Q&S) + bX
			bZ = bX + bV
			b8 = F + 1
			if b8 != 94 {
				a6 = a5 + 8
				aQ = B
				aR = C
				aS = R
				aT = bZ
				aU = aj
				aV = bY
				aW = Q
				aX = S
				a7 = b8
				a5 = a6
				aj = aQ
				Q = aR
				bU = aS
				B = aT
				R = aU
				C = aV
				S = aW
				bV = aX
				F = a7
				continue
			}
			break
			break
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = R + bD
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aj + bC
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = B + bB
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bZ + bA
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S + bz
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q + bE
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C + bF
		*(*int64)(unsafe.Add(a, uint32(l0))) = bY + bG
		o = *(*int64)(unsafe.Add(a, uint32(l0)))
		c = 56
		d = 65280
		e = 40
		f = 16711680
		g = 24
		h = 4278190080
		i = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))
		q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))
		r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))
		s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))
		t = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))
	} else {
	}
	base.MemoryFill(m, l0, int32(0), int32(208))
	m.StepsLeft = b
	return 1
}
func Fn1418(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bg, bh, bi, bj, bk, o, bl, bm, bn, bo, bp, bq, br, bs, c int32
	var al, am, an, ao, ap, aq, ar, bt, bu, bv, bw, bx, by, bz, f, bA int32
	var bB, as, bC, bD, at, bE, t, d, e, p, T, C, D, bF, q, bG int32
	var bH, au, av, bI, bJ, bK, bL, bM, aw, bN, bO, E, ax, bP, bQ, bR int32
	var bS, bT, bU, bV, ay, bW, bX, F, bY, az, U, bZ, b0, v, b1, aA int32
	var b2, aB, b3, b4, b5, b6, b7, b8, aC, b9, ca, cb, aD, cc, aE, aF int32
	var G, cd, ce, V, cf, cg, y, ch, aG, W, ci, X, cj, ck, cl, cm int32
	var cn, aH, co, cp, H, aI, cq, cr, cs, ct, cu, cv, cw, aJ, cx, aK int32
	var u, aL, cy, cz, cA, aM, cB, cC, Y, cD, aN, cE, cF, cG, cH, cI int32
	var cJ, cK, aO, cL, cM, cN, aP, cO, Z, cP, w, I, cQ, cR, aQ, aR int32
	var cS, aS, cT, cU, cV, cW, cX, aT, cY, cZ, J, aU, c0, c1, c2, c3 int32
	var c4, c5, c6, aV, c7, c8, K, c9, aW, aa, da, db, x, dc, aX, dd int32
	var aY, de, df, dg, dh, di, dj, aZ, dk, dl, dm, a0, dn, a1, do, dp int32
	var a2, ab, z, dq, L, dr, ds, dt, N, du, a3, a4, a5, A, dv, O int32
	var P, a6, dw, dx, a7, dy, a8, Q, r, B, a9, dz, dA, dB, dC, dD int32
	var ac, ad, ae, af, dE, dF, R, dG, dH, dI, ba, ag, ah, ai, aj, dJ int32
	var dK, S, dL, dM, dN, bb, bc, bd, be, bf, dO, dP, ak, dQ, dR, dS int32
	var g, h, i, j, k, l, dT, dU, dV, dW, dX, dY, s, dZ, d0, d1 int32
	n = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	c = l0
	al = n
	am = n
	an = n
	ao = n
	ap = n
	aq = n
	ar = n
h:
	bt = m.G1
	if bt == 2 {
		goto i
	}
	f = n
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	t = al
	d = am
	e = an
	p = ao
	T = ap
	C = aq
	D = ar
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	q = T
n:
	bG = m.G1
	if bG|q != 0 {
		goto o
	}
	aF = 1
	G = t<<(uint(aF)%32) | aF
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	y = G
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	W = y
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Z = W
x:
	cP = m.G1
	if cP == 0 {
		a5 = Z
		A = q
		goto y
	}
	w = Z
	I = q
z:
	cQ = m.G1
	cR = m.G1
	if cR != 0 {
		goto A
	}
	aQ = base.B2i32(1073741823 < uint32(w))
B:
	if cQ|aQ == 0 {
		goto C
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	a1 = w
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	a2 = I
G:
	ab = a1
	z = a2
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
	L = ab
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	N = L
L:
	du = m.G1
	if du == 0 {
		goto M
	}
	a4 = N
N:
	a5 = a4
	A = z
y:
	dv = m.G1
	if dv != 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		bb = c
		bc = O
		bd = P
		be = e
		bf = A
		goto P
	}
	a6 = O + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if dw&32 != 0 {
		goto Q
	}
	a7 = a6
R:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = a8
	r = P
	B = a7
	a9 = base.B2i32(uint32(dy-a8) < uint32(P))
S:
	dz = m.G1
	if a9|dz == 0 {
		goto T
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
b:
	dD = m.G1
	if dD == 0 {
		goto V
	}
	ac = Q
	ad = r
	ae = B
	af = A
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	R = c
Y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	dI = m.G1
	if dI == 0 {
		goto ab
	}
	ba = R
	ag = ac
	ah = ad
	ai = ae
	aj = af
ac:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	S = ba
ae:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
ag:
	dN = m.G1
	if dN == 0 {
		goto ah
	}
	bb = S
	bc = ag
	bd = ah
	be = ai
	bf = aj
P:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	ak = bb
aj:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	dS = m.G1
	if dS == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+24))
	br = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bl
	al = bs
	am = bm
	an = bn
	ao = bo
	ap = bp
	aq = bq
	ar = br
	goto h
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = l
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = D
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 32
	m.StepsLeft = b
	return 0
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto j
k:
	bB = m.G0
	as = bB - 32
	m.G0 = as
	bC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = bE
	d = c + 56
	e = bC
	p = as
	T = at
	C = bD
	D = base.B2i32(at != 2)
	goto l
m:
	if D != 0 {
		w = t
		I = T
		goto z
	}
	q = base.B2i32(1073741823 < uint32(t))
	goto n
o:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(f == au) != 0 {
		goto an
	}
	aE = t
ao:
	G = aE
	goto p
an:
	av = 0
	bI = m.G1
	if bI == 2 {
		goto ap
	}
	E = t
	ax = av
aq:
	bP = m.G1
	if bP == 2 {
		goto ar
	}
	ay = av
as:
	bW = m.G1
	if bW == 0 {
		goto at
	}
	F = ax
au:
	bY = m.G1
	az = 0
	if base.B2i32(bY == az)|base.B2i32(ay == az) != 0 {
		goto av
	}
	v = F
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		g = c
		h = t
		i = d
		j = e
		k = q
		l = 0
		goto a
	}
	aE = aD
	goto ao
ap:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	E = bN
	ax = bO
	goto aq
ay:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = E
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = F
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aD = 0
	goto c
ar:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ay = bV
	goto as
at:
	bX = *(*int32)(unsafe.Add(a, _consts[17]))
	F = bX
	goto au
av:
	U = 1
	m.StepsLeft = b - 1
	bZ = Fn3221(m, F, U, U)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == U {
		goto ay
	}
	v = bZ
	goto aw
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if aA&16384 != 0 {
		goto az
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = E
	aB = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aB
	aD = v
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(v))) = aA&-16744449 | 32768
	aB = E
	goto aA
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	goto r
s:
	V = 1
	m.StepsLeft = b - 1
	cf = Fn8594(m, C, e, V, p)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == V {
		g = c
		h = G
		i = d
		j = e
		k = q
		l = V
		goto a
	}
	y = cf
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	aG = base.B2i32(y == 2)
	if y == 2 {
		ac = aG
		ad = d
		ae = e
		af = q
		goto W
	}
	W = aG
	goto v
w:
	X = 0
	cj = m.G1
	if cj == 2 {
		goto aB
	}
	H = d
	aI = X
aC:
	cq = m.G1
	if cq == 2 {
		goto aD
	}
	aJ = X
aE:
	cx = m.G1
	if cx == 0 {
		goto aF
	}
	u = aI
	aL = X
aG:
	cy = m.G1
	if cy == 0 {
		goto aH
	}
aI:
	cA = m.G1
	aM = 0
	if base.B2i32(cA == aM)|base.B2i32(aJ == aM) != 0 {
		goto aJ
	}
	Y = u
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
aM:
	aN = Y
aN:
	cE = m.G1
	if cE == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		g = c
		h = W
		i = d
		j = e
		k = q
		l = 2
		goto a
	}
	Z = aP
	goto x
aB:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aH)))
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	H = co
	aI = cp
	goto aC
aP:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = H
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = u
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aP = 0
	goto d
aD:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aJ = cw
	goto aE
aF:
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	u = aK
	aL = base.B2i32(aK == 0)
	goto aG
aH:
	if aL != 0 {
		goto e
	}
	if u&3 != 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if cz&31 == 5 {
		aN = u
		goto aN
	}
e:
	goto aI
aJ:
	m.StepsLeft = b - 1
	cB = Fn6063(m, u, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aP
	}
	Y = cB
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	goto aM
aO:
	aP = aN
	goto d
A:
	aQ = D
	goto B
C:
	aR = 1
	ab = w<<(uint(aR)%32) | aR
	z = I
	goto H
D:
	aS = 0
	cT = m.G1
	if cT == 2 {
		goto aQ
	}
	J = w
	aU = aS
aR:
	c0 = m.G1
	if c0 == 2 {
		goto aS
	}
	aV = aS
aT:
	c7 = m.G1
	if c7 == 0 {
		goto aU
	}
	K = aU
aV:
	c9 = m.G1
	aW = 0
	if base.B2i32(c9 == aW)|base.B2i32(aV == aW) != 0 {
		goto aW
	}
	x = K
aX:
	dc = m.G1
	if dc == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		g = c
		h = w
		i = d
		j = e
		k = I
		l = 3
		goto a
	}
	a1 = a0
	goto E
aQ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	J = cY
	aU = cZ
	goto aR
aZ:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = J
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = K
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	a0 = 0
	goto f
aS:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aV = c6
	goto aT
aU:
	c8 = *(*int32)(unsafe.Add(a, _consts[17]))
	K = c8
	goto aV
aW:
	aa = 1
	m.StepsLeft = b - 1
	da = Fn3221(m, K, aa, aa)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aa {
		goto aZ
	}
	x = da
	goto aX
aY:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX&16384 != 0 {
		goto a0
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = J
	aY = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = aY
	a0 = x
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(x))) = aX&-16744449 | 32768
	aY = J
	goto a1
F:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = dp
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	L = p + 16
	goto J
K:
	m.StepsLeft = b - 1
	ds = Fn8594(m, C, e, 2, L)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = L
		i = d
		j = e
		k = z
		l = 4
		goto a
	}
	N = ds
	goto L
M:
	a3 = base.B2i32(N == 2)
	if N == 2 {
		ba = c
		ag = a3
		ah = d
		ai = e
		aj = z
		goto ac
	}
	a4 = a3
	goto N
O:
	Q = a5
	r = d
	B = e
	a9 = A
	goto S
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dx
	goto R
T:
	if r != 0 {
		goto a2
	}
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + dA
	goto b
a2:
	base.MemoryCopy(m, Q, B, r)
	goto a3
U:
	m.StepsLeft = b - 1
	Fn1421(m, c, B, r, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = c
		h = Q
		i = r
		j = B
		k = A
		l = 5
		goto a
	}
	goto b
V:
	m.G0 = p + 32
	m.StepsLeft = b
	return r
X:
	dF = *(*int32)(unsafe.Add(a, _consts[16]))
	R = dF
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3962(m, R, 16879335, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = R
		h = ac
		i = ad
		j = ae
		k = af
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dK = *(*int32)(unsafe.Add(a, _consts[16]))
	S = dK
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3962(m, S, 16879335, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = S
		h = ag
		i = ah
		j = ai
		k = aj
		l = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dP = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = dP
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3962(m, ak, 16879335, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = ak
		h = bc
		i = bd
		j = be
		k = bf
		l = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bu, bv, bw, bx, by, v, bz, bA, bB, bC, bD, bE, bF, e, g int32
	var aA, af, aB, z, A, bG, bH, bI, bJ, bK, bL, bM, h, bN, bO, aC int32
	var bP, Q, d, bQ, aD, bR, bS, bT, bU, bV, aE, bW, bX, R, ag, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aF, b6, b7, aG, b8, b9, ca, cb, cc int32
	var cd, ce, aH, cf, cg, ch, aI, ci, ah, cj, aJ, B, i, ck, cl, aK int32
	var aL, ai, S, j, cm, T, aj, ak, cn, aM, co, cp, aN, cq, aO, al int32
	var aP, U, aQ, aR, aS, aT, C, V, H, k, w, cr, cs, W, ct, aU int32
	var cu, aV, X, I, cv, cw, cx, am, cy, cz, f, aW, cA, cB, cC, aX int32
	var aY, J, n, aZ, a0, cD, cE, cF, an, cG, K, cH, ao, a1, ap, cI int32
	var a2, cJ, cK, cL, cM, cN, a3, cO, cP, c, a4, cQ, cR, cS, cT, cU int32
	var cV, cW, a5, cX, cY, a6, aq, cZ, a7, c0, c1, Y, ar, as, a8, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, a9, da, db, dc, at, dd, ba, Z, D int32
	var L, l, de, bb, bc, bd, au, df, be, dg, dh, di, dj, dk, bf, dl int32
	var dm, aa, bg, dn, do, dp, dq, dr, ds, dt, bh, du, dv, ab, dw, bi int32
	var av, dx, dy, E, dz, bj, dA, bk, dB, dC, dD, dE, dF, dG, bl, dH int32
	var dI, dJ, bm, dK, bn, aw, ax, ac, ay, dL, F, ad, N, G, O, P int32
	var dM, dN, ae, dO, dP, dQ, bo, bp, bq, br, bs, bt, dR, dS, az, dT int32
	var dU, dV, o, p, q, r, s, t, u, dW, dX, dY, dZ, d0, d1, x int32
	var d2, d3, d4 int32
	y = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = l0
	g = l1
	aA = y
	af = y
	aB = y
	z = y
	A = y
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	h = y
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	Q = aA
	d = aB
m:
	bQ = m.G1
	aD = 0
	if base.B2i32(bQ == aD)|base.B2i32(h == aD) != 0 {
		goto n
	}
	ah = Q
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	B = ah
	i = af
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	ai = B
	S = z
	j = A
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	ak = ai
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	aN = ak
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	C = e
	V = g
	H = aN
	k = i
	w = S
A:
	cr = m.G1
	if cr == 0 {
		goto B
	}
	W = V
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	X = C
	I = W
E:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	am = X
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	f = am
	aW = I
I:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	J = aY
	n = aX
	aZ = base.B2i32(uint32(k) <= uint32(aX-aY))
K:
	if aZ != 0 {
		goto L
	}
	a0 = 1
M:
	if a0 != 0 {
		goto N
	}
	K = k
O:
	cH = m.G1
	if cH == 0 {
		goto P
	}
	ap = J
Q:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	ba = f
S:
	Z = ba
	D = ap
	L = n
	l = K
b:
	de = m.G1
	if de == 0 {
		goto T
	}
	au = Z
U:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	bn = L
W:
	aw = au
	ax = D
	ac = bn
	ay = l
e:
	dL = m.G1
	if dL == 0 {
		goto X
	}
	F = aw
	ad = ax
	N = ac
	G = ay
	O = w
	P = j
c:
	dM = m.G1
	if dM == 0 {
		goto Y
	}
	ae = ad
Z:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	bo = F
	bp = ae
	bq = N
	br = G
	bs = O
	bt = P
ad:
	dR = m.G1
	if dR == 0 {
		goto ae
	}
	az = bo
af:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	dV = m.G1
	if dV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = bz
	g = bF
	aA = bA
	af = bC
	aB = bB
	z = bD
	A = bE
	goto i
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = u
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = t
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 28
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
	h = bM
	goto k
l:
	bO = m.G0
	aC = bO - 48
	m.G0 = aC
	bP = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = bP
	d = aC
	goto m
n:
	bR = m.G1
	if bR == 2 {
		goto aj
	}
	R = e
	ag = Q
ak:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto al
	}
	aF = 0
am:
	if base.B2i32(bY == 0)|base.B2i32(aF == 0) != 0 {
		goto an
	}
	aG = R
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		o = e
		p = g
		q = Q
		r = af
		s = z
		t = A
		u = 0
		goto a
	}
	ah = aI
	goto o
aj:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	R = bW
	ag = bX
	goto ak
aq:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ag
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aI = 0
	goto f
al:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aF = b5
	goto am
an:
	m.StepsLeft = b - 1
	b6 = Fn8454(m, R, ag, 2)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aq
	}
	aG = b6
	goto ao
ap:
	aI = aG
	goto f
p:
	if ah&-3 != 0 {
		goto ar
	}
	aJ = 17922868
as:
	B = base.B2i32(e == 0)
	i = aJ
	goto q
ar:
	aJ = 17922804
	goto as
r:
	if B != 0 {
		F = e
		ad = g
		N = B
		G = i
		O = z
		P = A
		goto c
	}
	if e&3 != 0 {
		F = e
		ad = g
		N = B
		G = i
		O = z
		P = A
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if cl&31 != 12 {
		F = e
		ad = g
		N = B
		G = i
		O = z
		P = A
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = aK & -2
	ai = aL
	S = aL
	j = aK
	goto s
t:
	T = ai
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == i {
		aN = T
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if aj != 0 {
		T = aj
		goto at
	}
	ak = aj
	goto u
v:
	m.StepsLeft = b - 1
	Fn3988(m, S, i)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		o = e
		p = g
		q = ak
		r = i
		s = S
		t = j
		u = aM
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aO = e + 20
	al = 1
	aP = j & al
	if aP == 0 {
		goto au
	}
	aR = aO
	aS = aP
av:
	aT = g >> 1
	C = aR
	V = base.B2i32(aT == 0)
	H = al
	k = aT
	w = aS
	goto A
au:
	U = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = base.B2i32(U == 0)
	if U == 0 {
		bo = U
		bp = g
		bq = al
		br = i
		bs = aQ
		bt = j
		goto ad
	}
	aR = U
	aS = aQ
	goto av
B:
	if V != 0 {
		aw = C
		ax = V
		ac = H
		ay = k
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)+52))
	W = base.B2i32(cs == 2)
	goto C
D:
	if W != 0 {
		f = C
		aW = W
		goto I
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	cu = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 44
	aV = d + 16
	X = aV
	I = aV
	goto E
F:
	m.StepsLeft = b - 1
	cw = Fn4115(m, 968, X, 969, I, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		o = X
		p = I
		q = H
		r = k
		s = w
		t = j
		u = 2
		goto a
	}
	am = cw
	goto G
H:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Z = am
	D = I
	L = H
	l = cz
	goto b
J:
	J = aW
	n = H
	aZ = w
	goto K
L:
	a0 = cA
	goto M
N:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 3) != 0 {
		goto aw
	}
	an = k
ax:
	cG = m.G1
	if cG == 0 {
		Z = f
		D = J
		L = n
		l = an
		goto b
	}
	K = an
	goto O
aw:
	m.StepsLeft = b - 1
	cE = Fn1415(m, f, 0, k)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		o = f
		p = J
		q = n
		r = k
		s = w
		t = j
		u = 3
		goto a
	}
	an = cE
	goto ax
P:
	ao = J + K
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	a1 = base.B2i32(uint32(ao) < uint32(n))
	if uint32(ao) < uint32(n) {
		Z = f
		D = a1
		L = n
		l = K
		goto b
	}
	ap = a1
	goto Q
R:
	a2 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ay
	}
	c = f
	a4 = a2
az:
	cQ = m.G1
	if cQ == 2 {
		goto aA
	}
	a5 = a2
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aq = a4
aD:
	cZ = m.G1
	a7 = 0
	if base.B2i32(cZ == a7)|base.B2i32(a5 == a7) != 0 {
		goto aE
	}
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dd = m.G1
	if dd == 1 {
		o = f
		p = ap
		q = n
		r = K
		s = w
		t = j
		u = 4
		goto a
	}
	ba = at
	goto S
ay:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a3)))
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	c = cO
	a4 = cP
	goto az
aH:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aq
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	at = 0
	goto d
aA:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a5 = cW
	goto aB
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cY == a6+8 {
		goto aI
	}
aJ:
	aq = a6
	goto aD
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aJ
aE:
	m.StepsLeft = b - 1
	Fn1409(m, aq)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aH
	}
	goto aF
aG:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = base.B2i32(Y != c+8)
	if ar != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		c2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = a8
		c3 = *(*int32)(unsafe.Add(a, uint32(a8)))
		*(*int32)(unsafe.Add(a, uint32(c))) = c3
		at = ar
		goto d
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = ar
	goto d
T:
	bb = base.B2i32(1073741823 < uint32(l))
	if bb != 0 {
		au = bb
		goto U
	}
	bc = 1
	bd = l << (uint(bc) % 32)
	aw = bd
	ax = D
	ac = bd | bc
	ay = l
	goto e
V:
	be = 0
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	aa = l
	bg = be
aL:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	bh = be
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	ab = bg
aP:
	dw = m.G1
	bi = 0
	if base.B2i32(dw == bi)|base.B2i32(bh == bi) != 0 {
		goto aQ
	}
	E = ab
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dK = m.G1
	if dK == 1 {
		o = au
		p = D
		q = L
		r = l
		s = w
		t = j
		u = 5
		goto a
	}
	bn = bm
	goto W
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bf)))
	dm = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aa = dl
	bg = dm
	goto aL
aT:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ab
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	bm = 0
	goto g
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bh = dt
	goto aN
aO:
	dv = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = dv
	goto aP
aQ:
	av = 1
	m.StepsLeft = b - 1
	dx = Fn3221(m, ab, av, av)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == av {
		goto aT
	}
	E = dx
	goto aR
aS:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if bj&16384 != 0 {
		goto aU
	}
	dA = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aa
	bk = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bk
	bm = E
	goto g
aU:
	*(*int32)(unsafe.Add(a, uint32(E))) = bj&-16744449 | 32768
	bk = aa
	goto aV
X:
	m.G0 = d + 48
	m.StepsLeft = b
	return ac
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	ae = dN
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3989(m, F, ae)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = F
		p = ae
		q = N
		r = G
		s = O
		t = P
		u = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dS = *(*int32)(unsafe.Add(a, _consts[3]))
	az = dS
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3962(m, az, 16797804, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = az
		p = bp
		q = bq
		r = br
		s = bs
		t = bt
		u = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1534(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aY, aZ, a0, a1, a2, A, a3, a4, a5, a6, e, l, ag, n, a7 int32
	var a8, a9, ba, bb, bc, bd, i, be, j, bf, bg, ah, ai, O, g, h int32
	var bh, B, P, Q, bi, aj, bj, bk, C, bl, ak, R, al, o, bm, bn int32
	var bo, bp, bq, br, D, bs, bt, bu, bv, am, d, an, ao, bw, bx, by int32
	var bz, bA, bB, bC, S, bD, ap, T, U, bE, aq, bF, ar, E, F, G int32
	var bG, bH, as, V, bI, at, bJ, bK, au, bL, av, bM, bN, aw, ax, ay int32
	var az, p, W, bO, bP, bQ, X, q, aA, aB, aC, bR, aD, bS, bT, bU int32
	var bV, bW, aE, bX, bY, c, aF, bZ, b0, b1, b2, b3, b4, b5, aG, b6 int32
	var b7, aH, Y, b8, aI, b9, ca, H, Z, aJ, cb, cc, cd, ce, cf, cg int32
	var ch, ci, aK, cj, ck, cl, aL, cm, cn, I, co, aM, aa, cp, aN, aO int32
	var cq, aP, aQ, aR, aS, cr, cs, ct, cu, cv, cw, J, cx, cy, cz, K int32
	var aT, cA, r, cB, aU, k, s, t, u, cC, cD, cE, aV, ab, ac, ad int32
	var cF, cG, L, cH, cI, cJ, ae, af, aW, aX, cK, cL, cM, v, w, x int32
	var y, z, cN, cO, cP, cQ, cR, cS, N, cT, cU, cV int32
	f = 0
	aY = m.G1
	if aY == 2 {
		goto f
	}
	e = l0
	l = f
	ag = f
	n = f
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	i = f
i:
	be = m.G1
	if be != 0 {
		goto j
	}
	j = base.B2i32(e == 0)
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	O = l
	g = j
	h = n
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	Q = O
o:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(i == aj) != 0 {
		goto p
	}
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	C = Q
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	o = e
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	r = C
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	k = o
	s = r
	t = g
	u = h
c:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	aV = k
	ab = s
	ac = t
	ad = u
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	L = aV
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	ae = L
	af = ab
	aW = ac
	aX = ad
H:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = a3
	l = a6
	ag = a4
	n = a5
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	m.StepsLeft = b
	return 0
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	i = bd
	goto i
j:
	j = ag
	goto k
l:
	if j != 0 {
		k = e
		s = l
		t = j
		u = n
		goto c
	}
	if e&3 != 0 {
		k = e
		s = l
		t = j
		u = n
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg&31 != 12 {
		k = e
		s = l
		t = j
		u = n
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = ah & -2
	O = ai
	g = ai
	h = ah
	goto m
n:
	B = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17923060 {
		C = B
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if P != 0 {
		B = P
		goto L
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn3988(m, g, 17923060)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = e
		w = Q
		x = g
		y = h
		z = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ak = e + 20
	if h&1 == 0 {
		goto M
	}
	al = ak
N:
	o = al
	goto u
M:
	R = *(*int32)(unsafe.Add(a, uint32(ak)))
	if R == 0 {
		aV = R
		ab = C
		ac = g
		ad = h
		goto B
	}
	al = R
	goto N
v:
	bn = m.G1
	if bn == 2 {
		goto O
	}
	am = 0
	d = o
	an = f
	ao = f
P:
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	S = f
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	T = am
	U = an
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	E = T
	F = U
	G = ao
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	V = E
X:
	bI = m.G1
	at = 0
	if base.B2i32(bI == at)|base.B2i32(S == at) != 0 {
		goto Y
	}
	au = V
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	aw = au
	ax = F
	ay = G
ab:
	az = aw
	p = ax
	W = ay
ac:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto ad
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	X = p + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	q = bQ
	aA = X
	aB = base.B2i32(uint32(X) < uint32(W))
ae:
	if aB != 0 {
		goto af
	}
	aC = 1
ag:
	if aC != 0 {
		goto ah
	}
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	I = q
ak:
	co = m.G1
	aM = 0
	if base.B2i32(co == aM)&base.B2i32(I < aM) != 0 {
		aO = I
		goto al
	}
	aa = I
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	aN = aa
ao:
	aO = aN
al:
	cq = m.G1
	if cq == 0 {
		K = aO
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = 1
	cA = m.G1
	if cA == aT {
		v = o
		w = C
		x = g
		y = h
		z = aT
		goto a
	}
	r = K
	goto w
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = bv
	d = bs
	an = bt
	ao = bu
	goto P
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aS
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aR
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	K = 0
	goto b
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	S = bC
	goto R
S:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	T = ap
	U = base.B2i32(ap != 256)
	goto T
U:
	if U != 0 {
		I = T
		goto ak
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	E = base.B2i32(aq != ar)
	F = aq
	G = ar
	goto V
W:
	if E != 0 {
		az = E
		p = F
		W = G
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	as = base.B2i32(bH != 2)
	if as == 0 {
		K = -1
		goto b
	}
	V = as
	goto X
Y:
	m.StepsLeft = b - 1
	bJ = Fn1418(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aP = V
		aQ = F
		aR = G
		aS = 0
		goto e
	}
	au = bJ
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = av
	ax = bN
	ay = bM
	goto ab
ad:
	q = az
	aA = p
	aB = p
	goto ae
af:
	aC = bO
	goto ag
ah:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(S == 1) != 0 {
		goto ap
	}
aq:
	goto ai
ap:
	aD = 0
	bS = m.G1
	if bS == 2 {
		goto ar
	}
	c = d
	aF = aD
as:
	bZ = m.G1
	if bZ == 2 {
		goto at
	}
	aG = aD
au:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
	Y = aF
aw:
	b8 = m.G1
	aI = 0
	if base.B2i32(b8 == aI)|base.B2i32(aG == aI) != 0 {
		goto ax
	}
ay:
	ca = m.G1
	if ca == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = 1
	cm = m.G1
	if cm == aL {
		aP = q
		aQ = aA
		aR = W
		aS = aL
		goto e
	}
	goto aq
ar:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c = bX
	aF = bY
	goto as
aA:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Y
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	goto d
at:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aG = b5
	goto au
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b7 == aH+8 {
		goto aB
	}
aC:
	Y = aH
	goto aw
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aC
ax:
	m.StepsLeft = b - 1
	Fn1409(m, Y)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aA
	}
	goto ay
az:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(H != c+8) != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
		cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(H)+12)) = cb
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = aJ
		cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
		*(*int32)(unsafe.Add(a, uint32(c))) = cc
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = q
	aa = q
	goto am
an:
	if aa != 192 {
		K = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = 256
	aN = 1
	goto ao
x:
	if r < 0 {
		ae = o
		af = r
		aW = g
		aX = h
		goto H
	}
	if r != 0 {
		goto aD
	}
	aU = 0
aE:
	m.StepsLeft = b
	return aU
aD:
	aU = 6
	goto aE
y:
	m.StepsLeft = b - 1
	Fn3989(m, k, 16828499)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		v = k
		w = s
		x = t
		y = u
		z = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	L = cG
	goto D
E:
	m.StepsLeft = b - 1
	Fn3962(m, L, 16797746, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		v = L
		w = ab
		x = ac
		y = ad
		z = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn1544(m, ae, af)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		v = ae
		w = af
		x = aW
		y = aX
		z = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cV, cW, cX, cY, cZ, O, c0, c1, d, bf, c2, c3, c4, c5, c6 int32
	var c7, c8, e, c9, da, db, l, bg, dc, ar, dd, bh, de, bi, df, dg int32
	var dh, di, dj, bj, dk, x, dl, dm, dn, do, dp, dq, dr, bk, ds, as int32
	var dt, bl, du, dv, dw, dx, dy, dz, dA, dB, bm, dC, dD, dE, dF, dG int32
	var P, dH, dI, dJ, dK, dL, Q, dM, dN, dO, bn, bo, bp, dP, dQ, dR int32
	var dS, dT, dU, dV, at, dW, dX, au, bq, dY, R, S, av, dZ, br, d0 int32
	var d1, o, d2, aw, d3, d4, d5, bs, d6, d7, bt, bu, bv, d8, d9, ea int32
	var eb, ec, ed, T, ee, ef, eg, bw, bx, eh, ax, ei, y, ej, ay, ek int32
	var el, em, en, eo, by, ep, eq, t, bz, er, es, et, eu, ev, ew, ex int32
	var bA, ey, bB, G, bC, ez, bD, bE, eA, eB, eC, bF, bG, eD, eE, bH int32
	var az, eF, eG, eH, eI, eJ, eK, eL, bI, eM, eN, eO, aA, eP, z, eQ int32
	var aB, eR, eS, eT, eU, eV, bJ, eW, eX, p, bK, eY, eZ, e0, e1, e2 int32
	var e3, e4, bL, e5, aC, e6, e7, aD, aE, e8, bM, e9, bN, aF, fa, bO int32
	var bP, fb, fc, bQ, aG, fd, fe, ff, fg, fh, fi, fj, bR, fk, fl, fm int32
	var U, fn, V, fo, aH, fp, fq, fr, fs, ft, W, fu, fv, fw, fx, X int32
	var aI, bS, bT, fy, fz, fA, fB, fC, fD, fE, bU, fF, fG, fH, aJ, aK int32
	var fI, bV, fJ, fK, bW, fL, fM, fN, fO, fP, fQ, fR, Y, fS, fT, fU int32
	var bX, fV, H, fW, fX, fY, bY, fZ, A, aL, f0, aM, f1, f2, f3, f4 int32
	var f5, bZ, f6, f7, q, b0, f8, f9, ga, gb, gc, gd, ge, b1, gf, aN int32
	var gg, gh, aO, aP, gi, b2, gj, b3, aQ, gk, b4, b5, gl, gm, b6, aR int32
	var gn, gp, gq, gr, gs, gt, gu, b7, gv, gw, gx, Z, gy, B, gz, I int32
	var gA, gB, gC, gD, gE, J, gF, gG, gH, gI, gJ, c, b8, b9, aS, aa int32
	var gK, gL, gM, gN, gO, gP, gQ, aT, gR, ca, r, ab, gS, gT, C, ac int32
	var gU, aU, gV, cb, cc, cd, ad, ae, gW, ce, cf, gX, gY, aV, gZ, cg int32
	var g0, g1, g2, g3, ch, g4, ci, cj, af, ag, aW, aX, g5, g6, g7, ah int32
	var ck, cl, aY, g8, cm, g9, ha, hb, aZ, hc, hd, cn, co, he, cp, cq int32
	var cr, cs, ct, hf, hg, hh, hi, hj, hk, K, hl, hm, hn, D, ho, ai int32
	var hp, a0, hq, hr, hs, ht, hu, aj, hv, hw, hx, hy, ak, a1, cu, cv int32
	var hz, hA, hB, hC, hD, hE, hF, cw, hG, hH, hI, a2, a3, hJ, cx, hK int32
	var hL, cy, hM, hN, hO, hP, hQ, hR, hS, al, hT, hU, hV, cz, hW, L int32
	var hX, hY, hZ, cA, h0, cB, a4, h1, h2, am, h3, h4, h5, cC, a5, h6 int32
	var cD, h7, h8, h9, ia, ib, a6, ic, cE, id, ie, ig, ih, ii, ij, ik int32
	var cF, il, cG, im, an, in, cH, cI, io, ip, n, iq, cJ, cK, cL, ir int32
	var cM, is, it, iu, iv, iw, ix, iy, a7, iz, iA, iB, a8, iC, cN, cO int32
	var iD, g, h, i, iE, iF, iG, iH, iI, iJ, ao, iK, iL, iM int32
	var cP, iN, u, a9, iO, ba, iP, iQ, cQ, N, ap, iR, bb, E, F, bc float64
	var cR, j float64
	var iS, f, cS, iT, iU, bd, v, iV, be, iW, iX, w, cT, cU, s, k int64
	aq = 0
	cP = float64(0)
	cV = m.G1
	if cV == 2 {
		goto t
	}
	d = l0
	bf = aq
	u = cP
	f = 0
u:
	c2 = m.G1
	if c2 == 2 {
		goto v
	}
	e = aq
w:
	c9 = m.G1
	if c9 == 0 {
		goto x
	}
	l = bf
	bg = aq
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
A:
	de = m.G1
	bi = 0
	if base.B2i32(de == bi)|base.B2i32(e == bi) != 0 {
		goto B
	}
	ap = u
C:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ax = d
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	y = ax
	E = ap
G:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	z = l
I:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	V = y
K:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	H = V
M:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	bY = z
O:
	fZ = m.G1
	if fZ == 0 {
		goto P
	}
	A = H
	aL = bY
	F = E
Q:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	B = aL
S:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	ai = A
U:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
	L = ai
W:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 9) != 0 {
		goto X
	}
	cA = B
Y:
	h0 = m.G1
	if h0 == 0 {
		goto Z
	}
	cB = L
	a4 = cA
	bc = F
aa:
	h1 = m.G1
	if h1 == 0 {
		goto ab
	}
	am = cB
ac:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 10) != 0 {
		goto ad
	}
ae:
	h5 = m.G1
	if h5 == 0 {
		goto af
	}
	cC = am
	a5 = a4
	cR = bc
	be = f
ag:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(e == 11) != 0 {
		goto ah
	}
	cN = a5
ai:
	cO = cN
aj:
	iD = m.G1
	if iD == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 24
	cZ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	iS = *(*int64)(unsafe.Add(a, uint32(O)+8))
	iN = *(*float64)(unsafe.Add(a, uint32(O)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = c0
	bf = c1
	u = iN
	f = iS
	goto u
a:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = i
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(ao)+16)) = j
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 24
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
	e = c8
	goto w
x:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da&63)+uint32(_consts[19]))))
	l = 2
	bg = db - 1
	goto y
z:
	switch bg {
	case 0:
		goto al
	case 1:
	case 2:
		y = d
		E = u
		goto G
	case 3:
		A = d
		aL = l
		F = u
		goto Q
	case 4:
		cO = l
		goto aj
	default:
		cB = d
		a4 = l
		bc = u
		goto aa
	}
	goto A
al:
	cS = 0
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if ar&36 != 0 {
		goto am
	}
	if ar&8 != 0 {
		goto an
	}
	if ar&18 == 0 {
		bd = cS
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dd == 0 {
		bd = cS
		goto j
	}
	m.StepsLeft = b - 1
	iU = Fn1668(m, d)
	a = m.M
	b = m.StepsLeft
	bd = iU
j:
	v = bd
d:
	if 2147483647 < uint64(v+1073741824) {
		cC = d
		a5 = l
		cR = u
		be = v
		goto ag
	}
	bh = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(v)<<(uint(bh)%32) | bh
am:
	iT = *(*int64)(unsafe.Add(a, uint32(d)))
	v = iT
	goto d
an:
	a9 = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(a9, float64(-9.223372036854775e+18)) != 0 {
		goto ao
	}
	if base.F64_gt(a9, float64(9.223372036854775e+18)) != 0 {
		goto ap
	}
	v = base.I64_trunc_sat_f64_s(a9)
	goto d
ao:
	v = int64(-9223372036854775807 - 1)
	goto d
ap:
	v = 9223372036854775807
	goto d
B:
	df = m.G1
	if df == 2 {
		goto aq
	}
	x = d
	ba = cP
ar:
	dl = m.G1
	if dl == 2 {
		goto as
	}
	bk = 0
at:
	ds = m.G1
	if ds == 0 {
		goto au
	}
av:
	dt = m.G1
	bl = 0
	if base.B2i32(dt == bl)|base.B2i32(bk == bl) != 0 {
		goto aw
	}
	cQ = ba
ax:
	dv = m.G1
	if dv == 0 {
		N = cQ
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dF = m.G1
	if dF == 1 {
		g = d
		h = l
		j = u
		k = f
		i = 0
		goto a
	}
	ap = N
	goto C
aq:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	iO = *(*float64)(unsafe.Add(a, uint32(bj)+4))
	x = dk
	ba = iO
	goto ar
ay:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = x
	*(*float64)(unsafe.Add(a, uint32(bm)+4)) = ba
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 12
	N = float64(0)
	goto c
as:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bk = dr
	goto at
au:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	if as&8 != 0 {
		goto az
	}
	if as&36 != 0 {
		goto aA
	}
	if as&18 == 0 {
		N = float64(0)
		goto c
	}
	goto av
az:
	iP = *(*float64)(unsafe.Add(a, uint32(x)))
	N = iP
	goto c
aA:
	iV = *(*int64)(unsafe.Add(a, uint32(x)))
	N = base.F64_convert_i64_s(iV)
	goto c
aw:
	m.StepsLeft = b - 1
	iQ = Fn1669(m, x)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto ay
	}
	cQ = iQ
	goto ax
D:
	P = 0
	dH = m.G1
	if dH == 2 {
		goto aB
	}
	bb = ap
	bn = P
	bo = P
	bp = P
aC:
	dP = m.G1
	if dP == 2 {
		goto aD
	}
	at = P
aE:
	dW = m.G1
	if dW == 0 {
		goto aF
	}
	R = bn
	S = bo
	av = bp
aG:
	dZ = m.G1
	br = 0
	if base.B2i32(dZ == br)|base.B2i32(at == br) != 0 {
		goto aH
	}
	o = R
aI:
	d2 = m.G1
	if d2 == 0 {
		goto aJ
	}
	aw = S
aK:
	d3 = m.G1
	if d3 == 0 {
		goto aL
	}
aM:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(at == 1) != 0 {
		goto aN
	}
e:
	d7 = m.G1
	if d7 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bx = 1
	eh = m.G1
	if eh == bx {
		g = d
		h = l
		j = ap
		k = f
		i = bx
		goto a
	}
	ax = bw
	goto E
aB:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dL)))
	iR = *(*float64)(unsafe.Add(a, uint32(Q)))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bb = iR
	bn = dO
	bo = dM
	bp = dN
	goto aC
l:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bv
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*float64)(unsafe.Add(a, uint32(T))) = bb
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = av
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	bw = 0
	goto k
aD:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	at = dV
	goto aE
aF:
	dX = m.G0
	au = dX - 16
	m.G0 = au
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bq
	dY = *(*int32)(unsafe.Add(a, _consts[20]))
	R = bq
	S = dY
	av = au
	goto aG
aH:
	m.StepsLeft = b - 1
	d0 = Fn4431(m, R, S, 4, 20)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bt = R
		bu = S
		bv = 0
		goto l
	}
	o = d0
	goto aI
aJ:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = bb
	aw = base.B2i32(o == 0)
	goto aK
aL:
	if aw != 0 {
		goto e
	}
	if o&3 != 0 {
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if d4&8 != 0 {
		goto e
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn8400(m, o)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d6 = m.G1
	if d6 == bs {
		bt = o
		bu = aw
		bv = bs
		goto l
	}
	goto e
aO:
	m.G0 = av + 16
	bw = o
	goto k
F:
	m.StepsLeft = b
	return ax
H:
	ay = 0
	ek = m.G1
	if ek == 2 {
		goto aP
	}
	t = y
	bz = ay
aQ:
	er = m.G1
	if er == 2 {
		goto aR
	}
	bA = ay
aS:
	ey = m.G1
	if ey == 0 {
		goto aT
	}
	G = bz
	bC = ay
aU:
	ez = m.G1
	if ez == 0 {
		goto aV
	}
aW:
	eC = m.G1
	bF = 0
	if base.B2i32(eC == bF)|base.B2i32(bA == bF) != 0 {
		goto aX
	}
	bH = G
aY:
	az = bH
m:
	eF = m.G1
	if eF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eP = m.G1
	if eP == 1 {
		g = y
		h = l
		j = E
		k = f
		i = 2
		goto a
	}
	z = aA
	goto I
aP:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(by)))
	eq = *(*int32)(unsafe.Add(a, uint32(by)+4))
	t = ep
	bz = eq
	goto aQ
a0:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = t
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = G
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	aA = 0
	goto h
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bA = ex
	goto aS
aT:
	bB = 0
	G = bB
	bC = base.B2i32(t == bB)
	goto aU
aV:
	if bC != 0 {
		az = G
		goto m
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	bE = 514
	if bD&bE != bE {
		goto a1
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	if eA == 1 {
		eB = *(*int32)(unsafe.Add(a, uint32(t)+8))
		aA = eB
		goto h
	}
a1:
	if bD&1 != 0 {
		az = G
		goto m
	}
	goto aW
aX:
	bG = 1
	m.StepsLeft = b - 1
	eD = Fn1670(m, t, bG)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bG {
		goto a0
	}
	bH = eD
	goto aY
aZ:
	aA = az
	goto h
J:
	aB = 0
	eR = m.G1
	if eR == 2 {
		goto a2
	}
	p = y
	bK = aB
a3:
	eY = m.G1
	if eY == 2 {
		goto a4
	}
	bL = aB
a5:
	e5 = m.G1
	if e5 == 0 {
		goto a6
	}
	aD = bK
	aE = aB
a7:
	e8 = m.G1
	if e8 == 0 {
		goto a8
	}
	aF = aD
a9:
	fa = m.G1
	bO = 0
	if base.B2i32(fa == bO)|base.B2i32(bL == bO) != 0 {
		goto ba
	}
	bQ = aF
bb:
	aG = bQ
n:
	fd = m.G1
	if fd == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fn = m.G1
	if fn == 1 {
		g = y
		h = z
		j = E
		k = f
		i = 3
		goto a
	}
	V = U
	goto K
a2:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 8
	eV = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	p = eW
	bK = eX
	goto a3
bd:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = p
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aF
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	U = 0
	goto f
a4:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bL = e4
	goto a5
a6:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if aC&2 == 0 {
		goto be
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	if e6 == 1 {
		e7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		U = e7
		goto f
	}
be:
	aD = base.B2i32(aC&16 == 0)
	aE = aC
	goto a7
a8:
	if aD == 0 {
		goto bf
	}
	bN = 0
	if aE&1 != 0 {
		aG = bN
		goto n
	}
	aF = bN
	goto a9
bf:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aE&1024 == 0 {
		aG = bM
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	U = bM + e9
	goto f
ba:
	bP = 1
	m.StepsLeft = b - 1
	fb = Fn1787(m, p, bP)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == bP {
		goto bd
	}
	bQ = fb
	goto bb
bc:
	U = aG
	goto f
L:
	aH = 0
	fp = m.G1
	if fp == 2 {
		goto bg
	}
	X = z
	aI = V
	bS = aH
	bT = aH
bh:
	fy = m.G1
	if fy == 2 {
		goto bi
	}
	bU = aH
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	aJ = bS
	aK = bT
bl:
	fI = m.G1
	bV = 0
	if base.B2i32(fI == bV)|base.B2i32(bU == bV) != 0 {
		goto bm
	}
	bW = X
bn:
	fL = m.G1
	if fL == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fV = m.G1
	if fV == 1 {
		g = V
		h = z
		j = E
		k = f
		i = 4
		goto a
	}
	H = bX
	goto M
bg:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 16
	ft = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	fv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = fu
	aI = fv
	bS = fx
	bT = fw
	goto bh
bp:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	bX = 0
	goto o
bi:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bU = fE
	goto bj
bk:
	fG = *(*int32)(unsafe.Add(a, _consts[21]))
	fH = *(*int32)(unsafe.Add(a, _consts[11]))
	aJ = fH
	aK = fG
	goto bl
bm:
	m.StepsLeft = b - 1
	fJ = Fn7496(m, aJ, X, aI, aK)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto bp
	}
	bW = fJ
	goto bn
bo:
	bX = bW
	goto o
N:
	m.StepsLeft = b - 1
	fX = Fn6046(m, H)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = H
		h = z
		j = E
		k = f
		i = 5
		goto a
	}
	bY = fX
	goto O
P:
	m.StepsLeft = b
	return H
R:
	aM = 0
	f1 = m.G1
	if f1 == 2 {
		goto bq
	}
	q = A
	b0 = aM
br:
	f8 = m.G1
	if f8 == 2 {
		goto bs
	}
	b1 = aM
bt:
	gf = m.G1
	if gf == 0 {
		goto bu
	}
	aO = b0
	aP = aM
bv:
	gi = m.G1
	if gi == 0 {
		goto bw
	}
	aQ = aO
bx:
	gk = m.G1
	b4 = 0
	if base.B2i32(gk == b4)|base.B2i32(b1 == b4) != 0 {
		goto by
	}
	b6 = aQ
bz:
	aR = b6
p:
	gn = m.G1
	if gn == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gy = m.G1
	if gy == 1 {
		g = A
		h = aL
		j = F
		k = f
		i = 6
		goto a
	}
	B = Z
	goto S
bq:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	q = f6
	b0 = f7
	goto br
bB:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aQ
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 8
	Z = 0
	goto g
bs:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	b1 = ge
	goto bt
bu:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aN&2 == 0 {
		goto bC
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if gg == 1 {
		gh = *(*int32)(unsafe.Add(a, uint32(q)+12))
		Z = gh
		goto g
	}
bC:
	aO = base.B2i32(aN&16 == 0)
	aP = aN
	goto bv
bw:
	if aO == 0 {
		goto bD
	}
	b3 = 0
	if aP&1 != 0 {
		aR = b3
		goto p
	}
	aQ = b3
	goto bx
bD:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aP&1024 == 0 {
		aR = b2
		goto p
	}
	gj = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = b2 + gj
	goto g
by:
	b5 = 1
	m.StepsLeft = b - 1
	gl = Fn1787(m, q, b5)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == b5 {
		goto bB
	}
	b6 = gl
	goto bz
bA:
	Z = aR
	goto g
T:
	I = 0
	gA = m.G1
	if gA == 2 {
		goto bE
	}
	c = A
	b8 = I
	b9 = I
	aS = I
	aa = I
bF:
	gK = m.G1
	if gK == 2 {
		goto bG
	}
	aT = I
bH:
	gR = m.G1
	if gR == 0 {
		goto bI
	}
	r = b8
	ab = b9
bJ:
	gS = m.G1
	if gS == 0 {
		goto bK
	}
	C = ab
	ac = aS
bL:
	gU = m.G1
	if gU == 0 {
		goto bM
	}
	ad = ac
	ae = aa
bN:
	gW = m.G1
	ce = 0
	if base.B2i32(gW == ce)|base.B2i32(aT == ce) != 0 {
		goto bO
	}
	aV = r
bP:
	gZ = m.G1
	if gZ == 0 {
		goto bQ
	}
	ci = aV
	cj = C
bR:
	af = ci
	ag = cj
	aW = ad
	aX = ae
q:
	g5 = m.G1
	if g5 == 0 {
		goto bS
	}
	ah = af
	ck = ag
	cl = aW
	aY = aX
bT:
	g8 = m.G1
	if g8 == 0 {
		goto bU
	}
bV:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aT == 1) != 0 {
		goto bW
	}
	cn = aY
bX:
	co = cn
bY:
	he = m.G1
	if he == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ho = m.G1
	if ho == 1 {
		g = A
		h = B
		j = F
		k = f
		i = 7
		goto a
	}
	ai = D
	goto U
bE:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 20
	gE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	gG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = gF
	b8 = gJ
	b9 = gG
	aS = gH
	aa = gI
	goto bF
r:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = ct
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cs
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	D = 0
	goto b
bG:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	aT = gQ
	goto bH
bI:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = ca
	ab = base.B2i32(ca&18 == 0)
	goto bJ
bK:
	if ab != 0 {
		ah = r
		ck = ab
		cl = aS
		aY = aa
		goto bT
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = gT
	ac = base.B2i32(r&1024 == 0)
	goto bL
bM:
	if ac != 0 {
		af = r
		ag = C
		aW = ac
		aX = aa
		goto q
	}
	aU = 0
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = gV + C
	if cb <= aU {
		goto b0
	}
	cd = cb
b1:
	ad = cd
	ae = aU
	goto bN
b0:
	cc = 1
	if r&16 == 0 {
		af = r
		ag = C
		aW = cc
		aX = aU
		goto q
	}
	cd = cc
	goto b1
bO:
	cf = 1
	m.StepsLeft = b - 1
	gX = Fn1719(m, c, ad, cf)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == cf {
		cp = r
		cq = C
		cr = ad
		cs = ae
		ct = 0
		goto r
	}
	aV = gX
	goto bP
bQ:
	if aV != 0 {
		co = ae
		goto bY
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg != 0 {
		goto b2
	}
b3:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = g2 + g3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ch
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ci = g4 & -1537
	cj = ch
	goto bR
b2:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, g0+g1, int32(0), cg)
	goto b3
bS:
	g6 = af | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(g6)
	if ag != 0 {
		g7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = g7
		goto b
	}
	D = 0
	goto b
bU:
	cm = 514
	if ah&cm != cm {
		goto b4
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if g9 == 1 {
		ha = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = ha
		goto b
	}
b4:
	if ah&1 == 0 {
		goto bV
	}
	D = 0
	goto b
bW:
	aZ = 1
	m.StepsLeft = b - 1
	hc = Fn1670(m, c, aZ)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == aZ {
		cp = ah
		cq = ck
		cr = cl
		cs = aY
		ct = aZ
		goto r
	}
	cn = hc
	goto bX
bZ:
	D = co
	goto b
V:
	a0 = 0
	hq = m.G1
	if hq == 2 {
		goto b5
	}
	ak = ai
	a1 = B
	cu = a0
	cv = a0
b6:
	hz = m.G1
	if hz == 2 {
		goto b7
	}
	cw = a0
b8:
	hG = m.G1
	if hG == 0 {
		goto b9
	}
	a2 = cu
	a3 = cv
ca:
	hJ = m.G1
	cx = 0
	if base.B2i32(hJ == cx)|base.B2i32(cw == cx) != 0 {
		goto cb
	}
	cy = ak
cc:
	hM = m.G1
	if hM == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hW = m.G1
	if hW == 1 {
		g = ai
		h = B
		j = F
		k = f
		i = 8
		goto a
	}
	L = cz
	goto W
b5:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	hw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = hv
	a1 = hw
	cu = hy
	cv = hx
	goto b6
ce:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a2
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 16
	cz = 0
	goto s
b7:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cw = hF
	goto b8
b9:
	hH = *(*int32)(unsafe.Add(a, _consts[22]))
	hI = *(*int32)(unsafe.Add(a, _consts[11]))
	a2 = hI
	a3 = hH
	goto ca
cb:
	m.StepsLeft = b - 1
	hK = Fn7496(m, a2, ak, a1, a3)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto ce
	}
	cy = hK
	goto cc
cd:
	cz = cy
	goto s
X:
	m.StepsLeft = b - 1
	hY = Fn6046(m, L)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		g = L
		h = B
		j = F
		k = f
		i = 9
		goto a
	}
	cA = hY
	goto Y
Z:
	m.StepsLeft = b
	return L
ab:
	h2 = *(*int32)(unsafe.Add(a, _consts[10]))
	am = h2
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16874866, 0)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		g = am
		h = a4
		j = bc
		k = f
		i = 10
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cD = 0
	h7 = m.G1
	if h7 == 2 {
		goto cf
	}
	w = be
	cE = cD
	cT = 0
cg:
	id = m.G1
	if id == 2 {
		goto ch
	}
	cF = cD
ci:
	il = m.G1
	if il == 0 {
		goto cj
	}
	an = cE
	s = cT
ck:
	in = m.G1
	cH = 0
	if base.B2i32(in == cH)|base.B2i32(cF == cH) != 0 {
		goto cl
	}
	n = an
cm:
	iq = m.G1
	if iq == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iC = m.G1
	if iC == 1 {
		g = cC
		h = a5
		j = cR
		k = be
		i = 11
		goto a
	}
	cN = a8
	goto ai
cf:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 20
	ib = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ib)))
	iW = *(*int64)(unsafe.Add(a, uint32(a6)))
	iX = *(*int64)(unsafe.Add(a, uint32(a6)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	w = iW
	cE = ic
	cT = iX
	goto cg
co:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = w
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(a7)+12)) = s
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	a8 = 0
	goto i
ch:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	cF = ik
	goto ci
cj:
	if !(uint64(w+1073741824) <= 2147483647) {
		cU = w >> 63
		im = *(*int32)(unsafe.Add(a, _consts[17]))
		an = im
		s = cU ^ w - cU
		goto ck
	}
	cG = 1
	a8 = base.I32_wrap_i64(w)<<(uint(cG)%32) | cG
	goto i
cl:
	cI = 1
	m.StepsLeft = b - 1
	io = Fn3221(m, an, 2, cI)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == cI {
		goto co
	}
	n = io
	goto cm
cn:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if cJ&16384 != 0 {
		goto cp
	}
	ir = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int64)(unsafe.Add(a, uint32(ir))) = s
	if 4294967296 <= uint64(s) {
		goto cq
	}
	cM = base.B2i32(base.I32_wrap_i64(s) != 0)
cr:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cM
cs:
	if w < 0 {
		goto ct
	}
cu:
	a8 = n
	goto i
cp:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto cv
	}
	cK = 0
cw:
	if 4294967296 <= uint64(s) {
		goto cx
	}
	cL = cK
cy:
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ&-16744449 | cL
	goto cs
cv:
	cK = 32768
	goto cw
cx:
	cL = 65536
	goto cy
cq:
	cM = 2
	goto cr
ct:
	is = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = is & -8193
	goto cu
ak:
	m.StepsLeft = b
	return cO
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b9, ca, cb, cc, cd, s, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var c, at, d, a6, E, F, a7, q, au, cn, co, cp, cq, cr, cs, ct int32
	var e, cu, a8, av, C, G, T, cv, cw, a9, ba, aw, U, D, cx, H int32
	var bb, ax, ay, az, cy, bc, cz, cA, bd, V, cB, be, cC, W, bf, bg int32
	var f, aA, cD, bh, cE, cF, cG, cH, cI, cJ, cK, bi, cL, cM, cN, cO int32
	var cP, cQ, cR, bj, cS, cT, X, cU, bk, bl, cV, cW, bm, cX, cY, cZ int32
	var c0, c1, c2, bn, c3, c4, c5, c6, c7, bo, bp, c8, g, c9, da, z int32
	var Y, db, aB, dc, dd, de, df, dg, aC, dh, di, dj, Z, bq, br, dk int32
	var dl, dm, dn, do, dp, dq, bs, dr, bt, aa, A, ds, bu, aD, aE, aF int32
	var dt, bv, du, dv, ab, dw, dx, bw, bx, by, dy, bz, dz, bA, dA, dB int32
	var dC, dD, dE, dF, aG, dG, dH, dI, bB, dJ, r, dK, aH, dL, dM, dN int32
	var dO, dP, aI, dQ, dR, dS, ac, bC, bD, dT, dU, dV, dW, dX, dY, dZ int32
	var bE, d0, d1, bF, aJ, bG, d2, d3, bH, ad, ae, af, d4, bI, d5, d6 int32
	var I, d7, bJ, d8, aK, d9, ea, eb, ec, ed, ee, aL, ef, eg, eh, bK int32
	var ei, t, ej, ek, bL, el, em, en, bM, ag, eo, ah, ep, eq, er, es int32
	var et, u, eu, ev, ew, ex, ey, ez, eA, eB, eC, J, aM, aN, aO, aP int32
	var aQ, aR, ai, bN, eD, aj, eE, eF, eG, eH, eI, eJ, eK, aS, eL, bO int32
	var ak, eM, eN, al, eO, eP, eQ, eR, bP, eS, bQ, bR, eT, bS, bT, eU int32
	var eV, eW, eX, eY, eZ, v, e0, e1, e2, bU, e3, K, e4, e5, B, e6 int32
	var e7, e8, aT, e9, fa, fb, fc, fd, am, fe, ff, fg, fh, an, L, bV int32
	var bW, fi, fj, fk, fl, fm, fn, fo, aU, fp, fq, fr, aV, aW, fs, bX int32
	var ft, fu, ao, fv, fw, fx, bY, fy, bZ, fz, b0, b1, fA, fB, fC, fD int32
	var fE, fF, ap, fG, fH, fI, aX, fJ, w, fK, fL, fM, fN, aq, fO, fP int32
	var fQ, fR, N, O, P, Q, R, S, fS, fT, fU, aY, aZ, a0, a1, a2 int32
	var a3, fV, fW, fX, fY, fZ, f0, f1, f2, ar, f3, f4, f5, f6, f7, f8 int32
	var f9, a4, ga, b2, gb, gc, as, gd, ge, b3, gf, b4, gg, b5, b6, gh int32
	var gi, gj, gk, gl, b7, gm, gn, gp, gq, gr, b8, gs, a5, gt, gu, gv int32
	var h, i, j, k, l, n, o, p, gw, gx, gy, gz, gA, gB, x, gC int32
	var gD, gE int32
	_ = fL
	y = 0
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	c = l0
	at = l1
	d = l2
	a6 = y
	E = y
	F = y
	a7 = y
	q = y
	au = y
p:
	cn = m.G1
	if cn == 2 {
		goto q
	}
	e = y
r:
	cu = m.G1
	if cu == 0 {
		goto s
	}
	C = at
	G = a6
	T = a7
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	aw = C
	U = G
	D = E
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	ay = aw
	az = F
x:
	cy = m.G1
	bc = 0
	if base.B2i32(cy == bc)|base.B2i32(e == bc) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	bd = ay
	V = az
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	f = bd
	aA = U
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	g = D
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	z = aA
	Y = V
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	r = Y
J:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	t = q
L:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto M
	}
	bL = base.B2i32(d&1 == 0)
N:
	if ej|bL != 0 {
		goto O
	}
	ag = d >> 1
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	K = ag
R:
	e4 = m.G1
	if e4 == 0 {
		goto S
	}
	B = z
T:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	w = K
X:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
Z:
	fN = m.G1
	if fN == 0 {
		goto aa
	}
	aq = f
ab:
	fO = m.G1
	if fO == 0 {
		goto ac
	}
ad:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
b:
	fR = m.G1
	if fR == 0 {
		goto af
	}
	N = aq
	O = w
	P = B
	Q = g
	R = r
	S = t
c:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 10) != 0 {
		goto ag
	}
ah:
	fU = m.G1
	if fU == 0 {
		goto ai
	}
	aY = N
	aZ = O
	a0 = P
	a1 = Q
	a2 = R
	a3 = S
aj:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
	a5 = c
al:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 12) != 0 {
		goto am
	}
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 36
	cd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ce
	at = cm
	d = cf
	a6 = cg
	E = ch
	F = ci
	a7 = cj
	q = ck
	au = cl
	goto p
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = p
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = au
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 36
	m.StepsLeft = b
	return 0
q:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	e = ct
	goto r
s:
	a8 = m.G0
	av = a8 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	C = base.B2i32(c == 0)
	G = a8
	T = av
	goto t
u:
	if C != 0 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	if c&3 != 0 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw&31 != 12 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = a9 & -2
	aw = ba
	U = ba
	D = a9
	goto v
w:
	H = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.B2i32(H == 17923252)
	if H == 17923252 {
		bd = H
		V = bb
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ax != 0 {
		H = ax
		goto ap
	}
	ay = ax
	az = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn3988(m, U, 17923252)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = c
		i = ay
		j = d
		k = U
		l = D
		n = az
		o = q
		p = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	be = c + 20
	if D&1 == 0 {
		goto aq
	}
	W = be
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	bg = base.B2i32(bf == 0)
	if bf == 0 {
		aY = W
		aZ = d
		a0 = bg
		a1 = D
		a2 = V
		a3 = q
		goto aj
	}
	f = W
	aA = bg
	goto D
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	W = cC
	goto ar
E:
	bh = 0
	cE = m.G1
	if cE == 2 {
		goto as
	}
	bi = bh
at:
	cL = m.G1
	if cL == 2 {
		goto au
	}
	bj = bh
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	X = bi
ax:
	cU = m.G1
	bk = 0
	if base.B2i32(cU == bk)|base.B2i32(bj == bk) != 0 {
		goto ay
	}
	bm = X
az:
	cX = m.G1
	if cX == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = 1
	c8 = m.G1
	if c8 == bp {
		h = c
		i = f
		j = d
		k = aA
		l = D
		n = V
		o = q
		p = bp
		goto a
	}
	g = bo
	goto F
as:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bi = cK
	goto at
aB:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bl
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + bn
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = X
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + bn
	bo = 0
	goto e
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bj = cR
	goto av
aw:
	cT = *(*int32)(unsafe.Add(a, _consts[23]))
	X = cT
	goto ax
ay:
	bl = 0
	m.StepsLeft = b - 1
	cV = Fn6385(m, X, bl)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aB
	}
	bm = cV
	goto az
aA:
	bo = bm
	goto e
G:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	z = da
	Y = T + 12
	goto H
I:
	aB = 0
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	Z = Y
	bq = aB
	br = aB
aD:
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	bs = aB
aF:
	dr = m.G1
	if dr == 0 {
		goto aG
	}
	aa = bq
	A = br
aH:
	ds = m.G1
	if ds == 0 {
		goto aI
	}
	aF = aa
aJ:
	dt = m.G1
	bv = 0
	if base.B2i32(dt == bv)|base.B2i32(bs == bv) != 0 {
		goto aK
	}
	ab = A
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
	bw = aF
aN:
	bx = bw
	by = ab
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = Y
		o = q
		p = 2
		goto a
	}
	r = bB
	goto J
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	di = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Z = dh
	bq = dj
	br = di
	goto aD
aQ:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Z
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bB = 0
	goto f
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bs = dq
	goto aF
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = base.B2i32(bt == 0)
	A = bt
	goto aH
aI:
	if aa != 0 {
		aE = aa
		goto g
	}
	bu = A & 3
	if bu != 0 {
		aE = bu
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD&31 == 5 {
		bx = aD
		by = A
		goto aO
	}
	aE = aD
g:
	aF = aE
	goto aJ
aK:
	m.StepsLeft = b - 1
	du = Fn6063(m, A, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aQ
	}
	ab = du
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	bw = dx
	goto aN
aP:
	bz = by + 16
	if bx&8192 != 0 {
		goto aR
	}
	bA = bz
aS:
	bB = bA
	goto f
aR:
	dz = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dz
	goto aS
K:
	aH = 0
	dL = m.G1
	if dL == 2 {
		goto aT
	}
	ac = g
	bC = aH
	bD = aH
aU:
	dT = m.G1
	if dT == 2 {
		goto aV
	}
	bE = aH
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	ad = ac
	ae = bC
	af = bD
aY:
	d4 = m.G1
	bI = 0
	if base.B2i32(d4 == bI)|base.B2i32(bE == bI) != 0 {
		goto aZ
	}
	I = ad
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ei = m.G1
	if ei == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = r
		o = q
		p = 3
		goto a
	}
	t = bK
	goto L
aT:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	dR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ac = dQ
	bC = dS
	bD = dR
	goto aU
a2:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ad
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ae
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	bK = 0
	goto h
aV:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bE = dZ
	goto aW
aX:
	d1 = m.G0
	bF = 16
	aJ = d1 - bF
	m.G0 = aJ
	bG = ac + 20
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bF))))
	if d2&1 == 0 {
		goto a3
	}
	bH = bG
a4:
	ad = aJ + 12
	ae = aJ
	af = bH
	goto aY
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = d3
	goto a4
aZ:
	m.StepsLeft = b - 1
	d5 = Fn6393(m, af, ad)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a2
	}
	I = d5
	goto a0
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if d8&2 != 0 {
		goto a5
	}
	if bJ != -1 {
		aK = I
		goto i
	}
a6:
	aK = I ^ -1
i:
	m.G0 = ae + 16
	bK = aK
	goto h
a5:
	if I != bJ {
		goto a6
	}
	aK = I
	goto i
M:
	bL = au
	goto N
O:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 4) != 0 {
		goto a7
	}
	bM = d
a8:
	ag = bM
	goto P
a7:
	m.StepsLeft = b - 1
	em = Fn5870(m, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = r
		o = t
		p = 4
		goto a
	}
	bM = em
	goto a8
Q:
	ah = 0
	ep = m.G1
	if ep == 2 {
		goto a9
	}
	J = z
	aM = r
	aN = t
	aO = ag
	aP = g
	aQ = 1094
	aR = ah
	ai = ah
	bN = ah
ba:
	eD = m.G1
	if eD != 0 {
		goto bb
	}
	aj = 0
bc:
	eE = m.G1
	if eE == 2 {
		goto bd
	}
	aS = ah
be:
	eL = m.G1
	bO = 0
	if base.B2i32(eL == bO)|base.B2i32(aS == bO) != 0 {
		goto bf
	}
	al = ai
bg:
	eO = m.G1
	if eO|al == 0 {
		goto bh
	}
bi:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aS == 1) != 0 {
		goto bj
	}
	bQ = aj
bk:
	bR = bQ
bl:
	eT = m.G1
	if eT == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		h = c
		i = f
		j = ag
		k = z
		l = g
		n = r
		o = t
		p = 5
		goto a
	}
	K = bU
	goto R
a9:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 36
	et = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(u)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = eu
	aM = eC
	aN = ev
	aO = ew
	aP = ex
	aQ = ey
	aR = ez
	ai = eA
	bN = eB
	goto ba
k:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bT
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = bS
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = aj
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	bU = 0
	goto j
bb:
	aj = bN
	goto bc
bd:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aS = eK
	goto be
bf:
	ak = 0
	m.StepsLeft = b - 1
	eM = Fn1887(m, J, aM, aN, aO, aP, aQ, aR, ai, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bS = ai
		bT = ak
		goto k
	}
	al = eM
	goto bg
bh:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+83)))
	if eP == 0 {
		bR = aj
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	eR = Fn1717(m, J, al)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eS = m.G1
	if eS == bP {
		bS = al
		bT = bP
		goto k
	}
	bQ = eR
	goto bk
bm:
	bU = bR
	goto j
S:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = e5
	goto T
U:
	m.StepsLeft = b - 1
	Fn1549(m, B, K)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = c
		i = f
		j = K
		k = B
		l = g
		n = r
		o = t
		p = 6
		goto a
	}
	goto V
W:
	aT = 0
	e9 = m.G1
	if e9 == 2 {
		goto bn
	}
	an = c
	L = 16805652
	bV = aT
	bW = aT
bo:
	fi = m.G1
	if fi == 2 {
		goto bp
	}
	aU = aT
bq:
	fp = m.G1
	if fp == 0 {
		goto br
	}
	aV = bV
	aW = bW
bs:
	fs = m.G1
	bX = 0
	if base.B2i32(fs == bX)|base.B2i32(aU == bX) != 0 {
		goto bt
	}
	ao = L
bu:
	fv = m.G1
	if fv|ao == 0 {
		goto bv
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aU == 1) != 0 {
		goto bw
	}
	bZ = an
bx:
	fz = m.G1
	if fz == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = f
		j = K
		k = B
		l = g
		n = r
		o = t
		p = 7
		goto a
	}
	w = aX
	goto X
bn:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(am)))
	ff = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = fe
	L = fh
	bV = ff
	bW = fg
	goto bo
l:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = b1
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aW
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	aX = 0
	goto d
bp:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aU = fo
	goto bq
br:
	m.StepsLeft = b - 1
	fq = Fn9825(m, L)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = fr
	aW = fq
	goto bs
bt:
	m.StepsLeft = b - 1
	ft = Fn7929(m, L, aW, aV)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		b0 = L
		b1 = 0
		goto l
	}
	ao = ft
	goto bu
bv:
	aX = 2
	goto d
bw:
	m.StepsLeft = b - 1
	fx = Fn8454(m, an, ao, 2)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fy = m.G1
	if fy == bY {
		b0 = ao
		b1 = bY
		goto l
	}
	bZ = fx
	goto bx
by:
	aX = bZ
	goto d
Y:
	m.StepsLeft = b - 1
	fL = Fn3046(m, w, g)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = c
		i = f
		j = w
		k = B
		l = g
		n = r
		o = t
		p = 8
		goto a
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	aq = base.B2i32(w == 0)
	goto ab
ac:
	if aq != 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4436(m, c, w)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		h = c
		i = aq
		j = w
		k = B
		l = g
		n = r
		o = t
		p = 9
		goto a
	}
	goto b
af:
	m.G0 = T + 16
	m.StepsLeft = b
	return c
ag:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16873262)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = c
		i = N
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 10
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fW = m.G1
	if fW == 2 {
		goto bz
	}
	ar = 16838931
bA:
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	a4 = 0
bC:
	ga = m.G1
	b2 = 0
	if base.B2i32(ga == b2)|base.B2i32(a4 == b2) != 0 {
		goto bD
	}
	as = ar
bE:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a4 == 1) != 0 {
		goto bF
	}
	b4 = as
bG:
	gg = m.G1
	if gg == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gs = m.G1
	if gs == 1 {
		h = c
		i = aY
		j = aZ
		k = a0
		l = a1
		n = a2
		o = a3
		p = 11
		goto a
	}
	a5 = b8
	goto al
bz:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ar = f2
	goto bA
n:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = b6
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + b7
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = b5
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + b7
	b8 = 0
	goto m
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	a4 = f9
	goto bC
bD:
	m.StepsLeft = b - 1
	gb = Fn7516(m, ar)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		b5 = ar
		b6 = 0
		goto n
	}
	as = gb
	goto bE
bF:
	m.StepsLeft = b - 1
	ge = Fn8404(m, as)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	gf = m.G1
	if gf == b3 {
		b5 = as
		b6 = b3
		goto n
	}
	b4 = ge
	goto bG
bH:
	b8 = b4
	goto m
am:
	m.StepsLeft = b - 1
	Fn3962(m, a5, 16873150, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		h = a5
		i = aY
		j = aZ
		k = a0
		l = a1
		n = a2
		o = a3
		p = 12
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cr, cs, ct, cu, cv, q, cw, cx, cy, cz, cA, cB, cC, f, X int32
	var Y, bl, w, bm, x, cD, cE, cF, cG, cH, cI, cJ, e, cK, bn, aI int32
	var c, y, cL, bo, z, cM, cN, cO, cP, cQ, H, cR, cS, cT, cU, cV int32
	var bp, bq, br, aJ, Z, cW, cX, cY, cZ, c0, c1, c2, aa, c3, c4, bs int32
	var c5, c6, I, ab, ac, c7, bt, c8, bu, c9, da, aK, db, ad, dc, bv int32
	var ae, dd, de, bw, df, J, dg, bx, by, aL, aM, dh, di, dj, bz, dk int32
	var bA, dl, aN, aO, aP, aQ, dm, dn, do, dp, dq, dr, K, ds, dt, du int32
	var bB, dv, d, dw, bC, A, dx, dy, bD, bE, aR, r, p, dz, L, bF int32
	var aS, aT, aU, dA, bG, dB, dC, aV, B, dD, bH, dE, af, dF, o, ag int32
	var dG, aW, dH, dI, dJ, dK, dL, bI, dM, dN, ah, bJ, dO, dP, dQ, dR int32
	var dS, dT, dU, bK, dV, bL, s, bM, dW, dX, dY, bN, dZ, d0, aX, d1 int32
	var bO, d2, d3, d4, d5, d6, d7, d8, bP, d9, ea, eb, bQ, ec, ai, ed int32
	var bR, ee, ef, eg, eh, ei, bS, ej, ek, t, bT, el, em, en, eo, ep int32
	var eq, er, bU, es, et, aY, eu, ev, aZ, ew, bV, bW, ex, ey, bX, bY int32
	var ez, eA, eB, eC, eD, eE, eF, bZ, eG, eH, eI, b0, eJ, N, eK, b1 int32
	var eL, eM, b2, aj, O, eN, ak, eO, eP, eQ, eR, eS, al, eT, eU, eV int32
	var eW, C, b3, b4, D, eX, eY, eZ, e0, e1, e2, e3, am, e4, e5, e6 int32
	var an, ao, e7, b5, e8, e9, u, fa, ap, fb, b6, b7, fc, fd, aq, fe int32
	var a0, ar, as, ff, at, a1, a2, fg, fh, b8, fi, au, fj, fk, fl, a3 int32
	var a4, fm, fn, fo, a5, fp, b9, fq, a6, a7, a8, a9, fr, fs, ft, fu int32
	var fv, fw, av, fx, fy, fz, fA, fB, fC, aw, P, E, fD, fE, fF, Q int32
	var fG, ba, fH, fI, fJ, bb, fK, fL, ax, bc, ay, fM, fN, fO, F, R int32
	var S, T, U, fP, fQ, fR, bd, az, aA, aB, aC, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, aD, f0, f1, f2, f3, f4, f5, f6, be, f7, ca, f8, f9 int32
	var aE, ga, gb, cb, gc, cc, gd, cd, ce, ge, gf, gg, gh, gi, cf, gj int32
	var gk, gl, gm, gn, cg, gp, aF, gq, gr, gs, ch, bf, aG, bg, bh, gt int32
	var gu, aH, gv, gw, gx, bi, gy, gz, gA, gB, gC, ci, gD, gE, V, cj int32
	var gF, gG, gH, gI, gJ, gK, gL, bj, gM, gN, ck, W, cl, gO, gP, cm int32
	var gQ, gR, gS, gT, bk, gU, cn, gV, gW, co, cp, gX, gY, gZ, g0, g1 int32
	var g2, cq, g3, g4, g5, g6, g7, g, h, i, j, k, l, n, g8, g9 int32
	var ha, hb, hc, hd, v, he, hf, hg int32
	_ = fn
	G = 0
	cr = m.G1
	if cr == 2 {
		goto n
	}
	f = l0
	X = l1
	Y = l2
	bl = G
	w = G
	bm = G
	x = G
o:
	cD = m.G1
	if cD == 2 {
		goto p
	}
	e = G
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	c = bl
	y = bm
s:
	cL = m.G1
	bo = 0
	if base.B2i32(cL == bo)|base.B2i32(e == bo) != 0 {
		goto t
	}
	d = X
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	A = Y
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	aR = A
	r = w
	p = y
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	aT = aR
	aU = x
A:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	dC = m.G1
	if dC == 0 {
		goto D
	}
	aV = aT
	B = aU
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	o = f
	ag = aV
G:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	ai = ag
I:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	N = ai
K:
	eK = m.G1
	if eK == 0 {
		goto L
	}
	aj = N
	O = r
M:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	aw = aj
	P = p
	E = B
Q:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	Q = aw
S:
	fG = m.G1
	if fG == 0 {
		goto T
	}
	ax = o
	bc = O
	ay = P
U:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	fO = m.G1
	if fO == 0 {
		goto X
	}
	F = ax
	R = Q
	S = bc
	T = ay
	U = E
b:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	fR = m.G1
	if fR == 0 {
		goto aa
	}
	bd = F
	az = R
	aA = S
	aB = T
	aC = U
ab:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
	aF = bd
ad:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	gs = m.G1
	if gs == 0 {
		goto ag
	}
	ch = aF
	bf = az
	aG = aA
	bg = aB
	bh = aC
ah:
	gt = m.G1
	if gt == 0 {
		goto ai
	}
	aH = ch
aj:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
an:
	g7 = m.G1
	if g7 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = cw
	X = cC
	Y = cx
	bl = cy
	w = cz
	bm = cA
	x = cB
	goto o
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = n
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = l
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 28
	m.StepsLeft = b
	return 0
p:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	e = cJ
	goto q
r:
	bn = m.G0
	aI = bn - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = X
	c = aI
	y = bn
	goto s
t:
	z = 0
	cM = m.G1
	if cM == 2 {
		goto ap
	}
	bp = z
	bq = z
	br = z
	aJ = z
	Z = z
aq:
	cW = m.G1
	if cW == 2 {
		goto ar
	}
	aa = z
as:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
	I = bp
	ab = bq
	ac = br
au:
	c7 = m.G1
	if ab != 0 {
		goto av
	}
	bt = 1
aw:
	if bt != 0 {
		goto ax
	}
	ad = I
ay:
	dc = m.G1
	if dc == 0 {
		goto az
	}
	ae = ab
aA:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aa == 1) != 0 {
		goto aB
	}
	J = ad
aC:
	dg = m.G1
	if dg == 0 {
		goto aD
	}
	aL = ae
	aM = Z
aE:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aa == 2) != 0 {
		goto aF
	}
	bz = aJ
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
aI:
	bA = J
aJ:
	dl = m.G1
	if dl == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dv = m.G1
	if dv == 1 {
		g = f
		h = X
		i = Y
		j = w
		k = y
		l = x
		n = 0
		goto a
	}
	d = bB
	goto u
ap:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(H)))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bp = cR
	bq = cS
	br = cT
	aJ = cV
	Z = cU
	goto aq
c:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aQ
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aJ
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	bB = 0
	goto f
ar:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aa = c2
	goto as
at:
	c4 = m.G0
	bs = c4 - 16
	m.G0 = bs
	c5 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	c6 = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	I = c5
	ab = base.B2i32(c6 == 0)
	ac = bs
	goto au
av:
	bt = c7
	goto aw
ax:
	c8 = m.G1
	bu = 0
	if base.B2i32(c8 == bu)|base.B2i32(aa == bu) != 0 {
		goto aL
	}
	aK = I
aM:
	db = m.G1
	if db == 0 {
		bA = aK
		goto aJ
	}
	ad = aK
	goto ay
aL:
	m.StepsLeft = b - 1
	c9 = Fn4432(m, I, 8199, 24)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		aN = I
		aO = ab
		aP = Z
		aQ = 0
		goto c
	}
	aK = c9
	goto aM
az:
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bv
	ae = bv
	goto aA
aB:
	m.StepsLeft = b - 1
	de = Fn4431(m, ae, ad, 7, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	df = m.G1
	if df == bw {
		aN = ad
		aO = ae
		aP = Z
		aQ = bw
		goto c
	}
	J = de
	goto aC
aD:
	bx = J + 20
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = J + 12
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	aL = bx
	aM = by
	goto aE
aF:
	m.StepsLeft = b - 1
	di = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aN = J
		aO = aL
		aP = aM
		aQ = 2
		goto c
	}
	bz = di
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = bz
	goto aI
aK:
	m.G0 = ac + 16
	bB = bA
	goto f
v:
	if Y == 6 {
		goto aN
	}
	bC = 1099
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	A = base.B2i32(f == 0)
	goto w
aN:
	bC = 1098
	goto aO
x:
	if A != 0 {
		F = f
		R = A
		S = w
		T = y
		U = x
		goto b
	}
	if f&3 != 0 {
		F = f
		R = A
		S = w
		T = y
		U = x
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if dy&31 != 12 {
		F = f
		R = A
		S = w
		T = y
		U = x
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = bD & -2
	aR = bE
	r = bD
	p = bE
	goto y
z:
	L = aR
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = base.B2i32(L == 17923252)
	if L == 17923252 {
		aV = L
		B = bF
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if aS != 0 {
		L = aS
		goto aP
	}
	aT = aS
	aU = bF
	goto A
B:
	m.StepsLeft = b - 1
	Fn3988(m, p, 17923252)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dB = m.G1
	if dB == bG {
		g = f
		h = d
		i = aT
		j = r
		k = p
		l = aU
		n = bG
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bH = f + 20
	if r&1 == 0 {
		goto aQ
	}
	af = bH
aR:
	dF = *(*int32)(unsafe.Add(a, uint32(af)))
	if dF == 0 {
		bd = af
		az = aV
		aA = r
		aB = p
		aC = B
		goto ab
	}
	o = af
	ag = c + 28
	goto G
aQ:
	dE = *(*int32)(unsafe.Add(a, uint32(bH)))
	af = dE
	goto aR
H:
	aW = 0
	dH = m.G1
	if dH == 2 {
		goto aS
	}
	ah = ag
	bJ = aW
aT:
	dO = m.G1
	if dO == 2 {
		goto aU
	}
	bK = aW
aV:
	dV = m.G1
	if dV == 0 {
		goto aW
	}
	s = bJ
	bM = aW
aX:
	dW = m.G1
	if dW == 0 {
		goto aY
	}
aZ:
	dY = m.G1
	bN = 0
	if base.B2i32(dY == bN)|base.B2i32(bK == bN) != 0 {
		goto a0
	}
	aX = s
a1:
	d1 = m.G1
	if d1 == 0 {
		goto a2
	}
a3:
	bO = aX
a4:
	d2 = m.G1
	if d2 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		g = o
		h = d
		i = ag
		j = r
		k = p
		l = B
		n = 2
		goto a
	}
	ai = bQ
	goto I
aS:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	dN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ah = dM
	bJ = dN
	goto aT
a6:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ah
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = s
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	bQ = 0
	goto g
aU:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bK = dU
	goto aV
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	s = bL
	bM = base.B2i32(bL == 0)
	goto aX
aY:
	if bM != 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)))
	if dX&31 == 5 {
		bO = s
		goto a4
	}
h:
	goto aZ
a0:
	m.StepsLeft = b - 1
	dZ = Fn6063(m, s, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto a6
	}
	aX = dZ
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX
	goto a3
a5:
	bQ = bO
	goto g
J:
	bR = 0
	ee = m.G1
	if ee == 2 {
		goto a7
	}
	t = ai
	bT = bR
a8:
	el = m.G1
	if el == 2 {
		goto a9
	}
	bU = bR
ba:
	es = m.G1
	if es == 0 {
		goto bb
	}
	aY = bT
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	aZ = aY
be:
	ew = m.G1
	bV = 0
	if base.B2i32(ew == bV)|base.B2i32(bU == bV) != 0 {
		goto bf
	}
	bX = t
bg:
	bY = bX
bh:
	ez = m.G1
	if ez == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eJ = m.G1
	if eJ == 1 {
		g = o
		h = d
		i = ai
		j = r
		k = p
		l = B
		n = 3
		goto a
	}
	N = b0
	goto K
a7:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(bS)))
	ek = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	t = ej
	bT = ek
	goto a8
bj:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = t
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aZ
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	b0 = 0
	goto i
a9:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bU = er
	goto ba
bb:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = base.B2i32(et&18432 == 2048)
	goto bc
bd:
	if aY != 0 {
		bY = t
		goto bh
	}
	m.StepsLeft = b - 1
	ev = Fn6026(m, t)
	a = m.M
	b = m.StepsLeft
	aZ = ev
	goto be
bf:
	bW = 1
	m.StepsLeft = b - 1
	ex = Fn7501(m, aZ, t, bW)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bW {
		goto bj
	}
	bX = ex
	goto bg
bi:
	b0 = bY
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	b1 = N + 16
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if eL&32 != 0 {
		goto bk
	}
	b2 = b1
bl:
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 0
	aj = c + 8
	O = b2
	goto M
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = eM
	goto bl
N:
	ak = 0
	eO = m.G1
	if eO == 2 {
		goto bm
	}
	C = aj
	b3 = ak
	b4 = ak
	D = ak
bn:
	eX = m.G1
	if eX == 2 {
		goto bo
	}
	am = ak
bp:
	e4 = m.G1
	if e4 == 0 {
		goto bq
	}
	an = b3
	ao = b4
br:
	e7 = m.G1
	b5 = 0
	if base.B2i32(e7 == b5)|base.B2i32(am == b5) != 0 {
		goto bs
	}
	u = an
bt:
	fa = m.G1
	if fa != 0 {
		goto bu
	}
	ap = base.B2i32(u == 0)
bv:
	fb = m.G1
	if fb == 0 {
		goto bw
	}
	at = u
	a1 = ap
	a2 = D
bx:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(am == 1) != 0 {
		goto by
	}
	au = at
bz:
	fj = m.G1
	if fj == 0 {
		goto bA
	}
	a3 = a1
	a4 = a2
bB:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(am == 2) != 0 {
		goto bC
	}
bD:
	a5 = au
bE:
	fp = m.G1
	if fp == 0 {
		goto bF
	}
j:
	fA = m.G1
	if fA == 1 {
		g = o
		h = d
		i = aj
		j = O
		k = p
		l = B
		n = 4
		goto a
	}
	goto O
bm:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(al)))
	eU = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	C = eT
	b3 = eW
	b4 = eU
	D = eV
	goto bn
d:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = a9
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = C
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	goto j
bo:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	am = e3
	goto bp
bq:
	m.StepsLeft = b - 1
	e5 = Fn8087(m)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, _consts[26]))
	an = e5
	ao = e6
	goto br
bs:
	m.StepsLeft = b - 1
	e8 = Fn8089(m, an, ao)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		a6 = an
		a7 = ao
		a8 = D
		a9 = 0
		goto d
	}
	u = e8
	goto bt
bu:
	ap = ao
	goto bv
bw:
	if ap != 0 {
		ar = ap
		as = D
		goto e
	}
	b6 = u & 3
	if b6 != 0 {
		ar = b6
		as = D
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	fc = base.B2i32(b7&31 != 12)
	if b7&31 != 12 {
		ar = fc
		as = D
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aq = fd & -2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = base.B2i32(aq == 17923124)
	if aq == 17923124 {
		a5 = u
		goto bE
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	if a0 != 0 {
		aq = a0
		goto bG
	}
	ar = a0
	as = fe
e:
	ff = *(*int32)(unsafe.Add(a, _consts[27]))
	at = ff
	a1 = ar
	a2 = as
	goto bx
by:
	m.StepsLeft = b - 1
	fh = Fn4442(m, at, 4, 17923124)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fi = m.G1
	if fi == b8 {
		a6 = at
		a7 = a1
		a8 = a2
		a9 = b8
		goto d
	}
	au = fh
	goto bz
bA:
	m.StepsLeft = b - 1
	fk = Fn8087(m)
	a = m.M
	b = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, _consts[26]))
	a3 = fk
	a4 = fl
	goto bB
bC:
	m.StepsLeft = b - 1
	fn = Fn8090(m, a3, a4, au)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		a6 = au
		a7 = a3
		a8 = a4
		a9 = 2
		goto d
	}
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a5
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fq
	goto j
P:
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = fC
	P = c + 20
	E = c + 4
	goto Q
R:
	m.StepsLeft = b - 1
	fE = Fn1710(m, aw, O, 1100, P, E)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		g = o
		h = d
		i = aw
		j = O
		k = P
		l = E
		n = 5
		goto a
	}
	Q = fE
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ba = c + 8
	fH = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 0 {
		ch = o
		bf = Q
		aG = bb
		bg = P
		bh = E
		goto ah
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = fL
	bc = bb
	ay = fK
	goto U
V:
	m.StepsLeft = b - 1
	Fn1550(m, ax, Q, ay)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		g = ax
		h = d
		i = Q
		j = bc
		k = ay
		l = E
		n = 6
		goto a
	}
	goto W
X:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
Y:
	m.StepsLeft = b - 1
	Fn3989(m, F, 16873262)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		g = F
		h = d
		i = R
		j = S
		k = T
		l = U
		n = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fT = m.G1
	if fT == 2 {
		goto bH
	}
	aD = 16838931
bI:
	f0 = m.G1
	if f0 == 2 {
		goto bJ
	}
	be = 0
bK:
	f7 = m.G1
	ca = 0
	if base.B2i32(f7 == ca)|base.B2i32(be == ca) != 0 {
		goto bL
	}
	aE = aD
bM:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(be == 1) != 0 {
		goto bN
	}
	cc = aE
bO:
	gd = m.G1
	if gd == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gp = m.G1
	if gp == 1 {
		g = bd
		h = d
		i = az
		j = aA
		k = aB
		l = aC
		n = 8
		goto a
	}
	aF = cg
	goto ad
bH:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aD = fZ
	goto bI
l:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ce
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + cf
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cd
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + cf
	cg = 0
	goto k
bJ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	be = f6
	goto bK
bL:
	m.StepsLeft = b - 1
	f8 = Fn7516(m, aD)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cd = aD
		ce = 0
		goto l
	}
	aE = f8
	goto bM
bN:
	m.StepsLeft = b - 1
	gb = Fn8404(m, aE)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gc = m.G1
	if gc == cb {
		cd = aE
		ce = cb
		goto l
	}
	cc = gb
	goto bO
bP:
	cg = cc
	goto k
ae:
	m.StepsLeft = b - 1
	Fn3962(m, aF, 16873150, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		g = aF
		h = d
		i = az
		j = aA
		k = aB
		l = aC
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = gu
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1664(m, aH)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = aH
		h = d
		i = bf
		j = aG
		k = bg
		l = bh
		n = 10
		goto a
	}
	goto al
am:
	bi = 0
	gy = m.G1
	if gy == 2 {
		goto bQ
	}
	V = aG
	cj = bi
bR:
	gF = m.G1
	if gF == 2 {
		goto bS
	}
	bj = bi
bT:
	gM = m.G1
	if gM == 0 {
		goto bU
	}
	W = cj
	cl = bi
bV:
	gO = m.G1
	if gO == 0 {
		goto bW
	}
bX:
	gP = m.G1
	cm = 0
	if base.B2i32(gP == cm)|base.B2i32(bj == cm) != 0 {
		goto bY
	}
bZ:
	gR = m.G1
	if gR == 0 {
		goto b0
	}
b1:
	gS = m.G1
	if gS == 0 {
		goto b2
	}
	bk = W
b3:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bj == 1) != 0 {
		goto b4
	}
b5:
	gW = m.G1
	if gW == 0 {
		goto b6
	}
b7:
	g6 = m.G1
	if g6 == 1 {
		g = aH
		h = d
		i = bf
		j = aG
		k = bg
		l = bh
		n = 11
		goto a
	}
	goto an
bQ:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 8
	gC = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(ci)))
	gE = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	V = gD
	cj = gE
	goto bR
m:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = cp
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = V
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 8
	goto b7
bS:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bj = gL
	goto bT
bU:
	gN = m.G0
	ck = gN - 16
	m.G0 = ck
	W = ck
	cl = base.B2i32(4294967287 < uint32(V-9))
	goto bV
bW:
	if cl != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3982(m, 16904625, W)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		co = W
		cp = 0
		goto m
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	m.StepsLeft = b - 1
	gT = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	bk = gT
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4111(m, bk, V)
	a = m.M
	b = m.StepsLeft
	cn = 1
	gV = m.G1
	if gV == cn {
		co = bk
		cp = cn
		goto m
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, Q, J, R, K, aJ, aK, L, S, aL, aM, o, p int32
	var q, bB, bC, bD, bE, bF, bG, bH, l, bI, bJ, aN, T, aO, N, j int32
	var r, s, bK, aP, bL, aQ, bM, bN, U, bO, aR, aS, bP, aT, aU, V int32
	var W, bQ, bR, aV, bS, X, bT, aW, aX, aY, aj, bU, aZ, a0, e, Y int32
	var bV, ak, a1, al, am, an, n, bW, a2, a3, k, ao, a4, h, i, O int32
	var bX, bY, f, bZ, b0, b1, Z, b2, aa, b3, b4, b5, ab, b6, ap, a5 int32
	var aq, ar, b7, as, t, b8, b9, ca, u, cb, at, a6, a7, a8, a9, ba int32
	var ac, ad, au, av, aw, ax, cc, bb, ae, ay, af, az, aA, aB, aC, aD int32
	var cd, ce, cf, bc, cg, v, w, x, y, z, A, B, C, D, ch, ci int32
	var cj, ck, cl, cm, d, cn, co, cp int32
	var bd, cq, cr, be, ag, cs, E, P, aE, F, G, aF, ct, bf, bg, cu int64
	var aG, aH, bh, ah, ai, aI, bi, H, I int64
	g = 0
	bd = 0
	bj = m.G1
	if bj == 2 {
		goto d
	}
	Q = l0
	J = l1
	R = l2
	K = l3
	aJ = g
	aK = g
	L = g
	S = g
	aL = g
	aM = g
	o = g
	p = g
	q = g
	be = bd
	ag = bd
e:
	bB = m.G1
	if bB == 2 {
		goto f
	}
	l = g
g:
	bI = m.G1
	if bI == 0 {
		goto h
	}
	N = aJ
	j = aK
	r = aL
	s = aM
	E = be
i:
	bK = m.G1
	aP = 0
	if s&base.B2i32(bK == aP) == aP {
		goto j
	}
	aS = N
k:
	bP = m.G1
	if bP == 0 {
		goto l
	}
	V = aS
	W = S
	P = ag
m:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	X = L
o:
	bT = m.G1
	if X != 0 {
		goto p
	}
	aW = 1
q:
	if aW == 0 {
		a0 = V
		e = X
		Y = W
		F = P
		goto r
	}
	aX = V
	aY = X
	aj = W
	aE = P
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	a0 = aX
	e = aY
	Y = aj
	F = aE
r:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	al = a0
	am = j
	an = Y
	n = s
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	a2 = an
	a3 = o
	k = p
x:
	ao = al
	a4 = am
	h = a2
	i = a3
	O = q
	G = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if bX == 0 {
		goto z
	}
	f = a4
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	Z = ao
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	aa = Z
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	ab = aa
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	a5 = O
	bf = G
I:
	aq = ab
	ar = a5
	bg = bf
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	as = aq
	t = ar
	aG = bg
L:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	u = as
N:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	a8 = f
	a9 = h
	ba = i
	bh = aG
P:
	ac = u
	ad = a8
	au = a9
	av = ba
	aw = k
	ax = t
	ah = bh
b:
	cc = m.G1
	if ad != 0 {
		goto Q
	}
	bb = 1
R:
	if bb == 0 {
		bc = ac
		bi = ah
		goto S
	}
	ae = ac
	ay = ad
	af = e
	az = au
	aA = n
	aB = av
	aC = aw
	aD = ax
	ai = ah
	aI = F
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
W:
	bc = ae
	bi = ai
S:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int64)(unsafe.Add(a, uint32(c)+52))
	by = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bo
	J = bA
	R = bp
	K = bq
	aJ = br
	aK = bs
	L = bt
	S = bu
	aL = bv
	aM = bw
	o = bx
	p = by
	q = bz
	be = cq
	ag = cr
	goto e
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = C
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 68
	m.StepsLeft = b
	return 0
f:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	l = bH
	goto g
h:
	bJ = m.G0
	aN = bJ - 16
	m.G0 = aN
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	T = 2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T < J {
		T = T << 1
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, _consts[28]))
	N = aO
	j = T
	r = aN
	s = base.B2i32(aO == 0)
	E = cs
	goto i
j:
	bL = m.G1
	aQ = 0
	if base.B2i32(bL == aQ)|base.B2i32(l == aQ) != 0 {
		goto Z
	}
	U = N
aa:
	bO = m.G1
	if U != 0 {
		goto ab
	}
	aR = 1
ac:
	if aR == 0 {
		aX = U
		aY = L
		aj = S
		aE = ag
		goto s
	}
	aS = U
	goto k
Z:
	m.StepsLeft = b - 1
	bM = m.T0[N].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = N
		w = j
		x = L
		y = S
		z = s
		A = o
		B = p
		C = q
		H = E
		I = ag
		D = 0
		goto a
	}
	U = bM
	goto aa
ab:
	aR = bO
	goto ac
l:
	aT = j * 60
	aU = aT + 16
	V = aT
	W = aU
	P = base.I64_extend_i32_u(aU)
	goto m
n:
	m.StepsLeft = b - 1
	bR = Fn1662(m, P)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bS = m.G1
	if bS == aV {
		v = V
		w = j
		x = L
		y = W
		z = s
		A = o
		B = p
		C = q
		H = E
		I = P
		D = aV
		goto a
	}
	X = bR
	goto o
p:
	aW = bT
	goto q
t:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	ae = 7
	ay = j
	af = aZ
	az = aj
	aA = s
	aB = o
	aC = p
	aD = q
	ai = E
	aI = aE
	goto c
u:
	if Y != 0 {
		goto ad
	}
ae:
	ak = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak + j*56
	al = 0
	am = 1
	an = ak
	n = base.B2i32(J <= a1)
	goto v
ad:
	base.MemoryFill(m, e, int32(0), Y)
	goto ae
w:
	if n != 0 {
		ac = al
		ad = am
		au = an
		av = o
		aw = p
		ax = q
		ah = E
		goto b
	}
	a2 = 0
	a3 = 1
	k = Q + 48
	goto x
z:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = h + bY
	goto A
B:
	m.StepsLeft = b - 1
	b0 = Fn2131(m, Q, f, k, G)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = ao
		w = f
		x = e
		y = h
		z = n
		A = i
		B = k
		C = O
		H = G
		I = F
		D = 2
		goto a
	}
	Z = b0
	goto C
D:
	if Z != 0 {
		aq = Z
		ar = O
		bg = G
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	aa = r + 8
	goto E
F:
	m.StepsLeft = b - 1
	b4 = Fn2132(m, f, aa)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		v = aa
		w = f
		x = e
		y = h
		z = n
		A = i
		B = k
		C = O
		H = G
		I = F
		D = 3
		goto a
	}
	ab = b4
	goto G
H:
	ap = f + 8
	aF = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = aF + ct
	if ab == 0 {
		as = ab
		t = ap
		aG = aF
		goto L
	}
	a5 = ap
	bf = aF
	goto I
K:
	cu = *(*int64)(unsafe.Add(a, uint32(f+8)))
	ae = aq
	ay = f
	af = e
	az = h
	aA = n
	aB = i
	aC = k
	aD = ar
	ai = cu
	aI = F
	goto c
M:
	m.StepsLeft = b - 1
	b9 = Fn2130(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		v = as
		w = f
		x = e
		y = h
		z = n
		A = i
		B = k
		C = t
		H = aG
		I = F
		D = 4
		goto a
	}
	u = b9
	goto N
O:
	aH = *(*int64)(unsafe.Add(a, uint32(t)))
	at = base.B2i32(u == 0)
	if J <= i {
		ac = u
		ad = at
		au = h
		av = i
		aw = k
		ax = t
		ah = aH
		goto b
	}
	a6 = h + 56
	a7 = i + 1
	if u == 0 {
		ao = u
		a4 = at
		h = a6
		i = a7
		O = t
		G = aH
		goto y
	}
	a8 = at
	a9 = a6
	ba = a7
	bh = aH
	goto P
Q:
	bb = cc
	goto R
T:
	m.StepsLeft = b - 1
	Fn2023(m, af)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		v = ae
		w = ay
		x = af
		y = az
		z = aA
		A = aB
		B = aC
		C = aD
		H = ai
		I = aI
		D = 5
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(R))) = bi
	m.G0 = r + 16
	m.StepsLeft = b
	return bc
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var k, aH, aI, aJ, aK, aL, e, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var c, n, b, P, Q, R, S, T, U, aV, aW, aX, aY, aZ, a0, a1 int32
	var V, a2, a3, x, y, a4, z, W, X, Y, Z, a5, A, B, a6, aa int32
	var a7, ab, C, D, E, ac, s, F, G, f, i, ad, H, a8, ae, l int32
	var I, a9, af, q, J, ba, ag, ah, bb, j, ai, bc, bd, be, bf, aj int32
	var bg, bh, t, bi, bj, bk, ak, al, K, L, u, bl, am, N, an, bm int32
	var O, ao, ap, r, aq, bn, ar, as, v, bo, d, bp, bq, w, br, bs int32
	var bt, bu, bv, bw, bx, at, au, av, aw, by, ax, bz, bA, bB, bC, bD int32
	var bE, bF, bG, g, bH, bI, bJ int32
	var ay, bK, bL, az, aA, aB, aC, o, aD, aE, aF, aG, p, bM int64
	k = 0
	ay = 0
	aH = m.G1
	if aH == 2 {
		goto f
	}
	c = l0
	n = l1
	b = l2
	P = k
	Q = k
	R = k
	S = k
	T = k
	U = k
	az = ay
	aA = ay
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	V = k
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	x = P
	y = S
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	s = x
	F = Q
	G = R
	f = y
	i = T
	ad = k
	H = U
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	l = G
	I = ad
	aC = az
	o = aA
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	q = s
	J = I
	aE = aC
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	j = q
	ai = J
	p = aE
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
u:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(V == aj) != 0 {
		goto v
	}
	t = i
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	ak = j
	al = l
y:
	K = ak
	L = al
	u = t
c:
	bl = m.G1
	if bl == 0 {
		goto z
	}
A:
	am = K
	N = L
	an = u
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	r = am
	aq = N
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
F:
	v = r
a:
	bo = m.G1
	if bo == 0 {
		goto G
	}
H:
	d = v
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	au = c
K:
	av = au
	aw = f
L:
	by = m.G1
	if by == 0 {
		goto M
	}
	ax = av
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 52
	aL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c = aM
	n = aN
	b = aO
	P = aP
	Q = aU
	R = aQ
	S = aR
	T = aS
	U = aT
	az = bK
	aA = bL
	goto g
P:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 52
	m.StepsLeft = h
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	V = a1
	goto i
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	x = a3
	y = 0
	goto k
l:
	if x != 0 {
		av = c
		aw = y
		goto L
	}
	z = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = W + n
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32(Y) < 192 {
		A = z
		goto d
	}
	Z = int32(uint32(Y)>>4) - 12
	if 2 < uint32(Z) {
		A = -8
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[29])))
	A = a5
d:
	B = 0
	a6 = base.B2i32(uint32(b) < 12)
	if uint32(b) < 12 {
		C = B
		D = z
		E = B
		goto e
	}
	if uint32(b) < 256 {
		goto Q
	}
	a7 = base.B2i32(uint32(b) < 65536)
	if uint32(b) < 65536 {
		goto R
	}
	ab = 4
S:
	C = a7
	D = z
	E = ab
e:
	ac = E + A
	s = X
	F = C
	G = base.B2i32(ac == 0)
	f = ac
	i = W
	ad = a6
	H = D
	goto m
Q:
	aa = 1
	C = B
	D = aa
	E = aa
	goto e
R:
	ab = 2
	goto S
n:
	if G != 0 {
		d = s
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.I64_extend_i32_u(ae)
	l = ae
	I = base.B2i32(f <= 0)
	aC = aB
	o = aB + base.I64_extend_i32_s(f)
	goto o
p:
	if I != 0 {
		r = s
		aq = l
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = base.I64_extend_i32_u(af)
	q = af
	J = base.B2i32(uint64(o) <= uint64(aD))
	aE = aD
	goto q
r:
	if J != 0 {
		am = q
		N = l
		an = i
		goto B
	}
	if q != 0 {
		goto T
	}
	ag = 100
U:
	aF = base.I64_extend_i32_u(ag)
	if uint64(aF) < uint64(o) {
		goto V
	}
	aG = aF
W:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+380))
	j = ah
	ai = base.B2i32(uint32(bb) <= uint32(i))
	p = aG
	goto s
T:
	ag = q << 1
	goto U
V:
	aG = o + 100
	goto W
t:
	if ai != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+372))
	if uint32(bd) <= uint32(i) {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+376))
	if uint32(i) < uint32(be) {
		goto b
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(j)+334)))
	if uint64(p) <= uint64(bM) {
		K = j
		L = l
		u = i
		goto c
	}
b:
	goto u
X:
	if 129 <= uint64(p) {
		goto b
	}
	K = j
	L = l
	u = i
	goto c
v:
	m.StepsLeft = h - 1
	bg = Fn1678(m, j, i, p)
	a = m.M
	h = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto P
	}
	t = bg
	goto w
x:
	bj = base.B2i32(t == 0)
	if t == 0 {
		ax = c
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = bj
	al = bk
	goto y
z:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto A
C:
	O = n + an
	ao = N + (n ^ -1)
	if ao == 0 {
		v = O
		goto a
	}
	ap = O + 1
	base.MemoryCopy(m, f+ap, ap, ao)
	v = O
	goto a
E:
	ar = aq + (f + (n ^ -1))
	if ar == 0 {
		v = r
		goto a
	}
	as = 1
	base.MemoryCopy(m, r+as, r-f+as, ar)
	goto F
G:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(o)
	goto H
J:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = bq & 15
	if uint32(b) <= 11 {
		goto Y
	}
	if H != 0 {
		goto Z
	}
	if F != 0 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(b)
	bv = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bv)
	bw = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bw)
	bx = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bx)
	at = w | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	au = at
	goto K
Y:
	br = b<<4 | w
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(br)
	m.StepsLeft = h
	return f
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	bs = w | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bs)
	m.StepsLeft = h
	return f
aa:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b)
	bt = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bt)
	bu = w | 208
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bu)
	m.StepsLeft = h
	return f
M:
	m.StepsLeft = h
	return aw
O:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+35)) = uint8(bA)
	m.StepsLeft = h
	return 0
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a7, a8, a9, ba, bb, n, bc, bd, be, bf, bg, bh, bi, S, f int32
	var T, ao, ap, aq, ar, bj, bk, bl, bm, bn, bo, bp, k, bq, as, at int32
	var d, c, au, av, U, V, br, bs, aw, bt, ax, bu, ay, G, H, bv int32
	var z, az, bw, bx, by, bz, bA, bB, bC, aA, bD, e, W, g, h, bE int32
	var aB, aC, bF, bG, bH, bI, bJ, aD, bK, A, bL, bM, bN, bO, bP, bQ int32
	var bR, X, bS, bT, aE, aF, bU, aG, bV, bW, Y, bX, Z, bY, bZ, aH int32
	var b0, aI, I, b1, aJ, aK, aL, b2, b3, b4, b5, b6, b7, aM, b8, b9 int32
	var ca, aN, cb, l, cc, cd, ce, aO, cf, cg, ch, ci, cj, aP, ck, cl int32
	var J, aQ, cm, cn, co, cp, cq, cr, cs, aR, ct, cu, o, cv, K, cw int32
	var aS, cx, cy, cz, cA, cB, cC, cD, cE, cF, aT, cG, cH, cI, aU, cJ int32
	var cK, cL, cM, cN, aV, cO, cP, cQ, cR, L, y, cS, cT, cU, aa, cV int32
	var N, cW, cX, O, cY, cZ, c0, ab, c1, ac, c2, c3, c4, c5, aW, c6 int32
	var ad, c7, B, ae, c8, af, c9, da, db, dc, dd, aX, de, df, ag, aY int32
	var dg, dh, di, dj, dk, dl, dm, aZ, dn, do, a0, dp, i, a1, dq, dr int32
	var a2, ds, dt, du, dv, dw, dx, dy, dz, dA, a3, dB, dC, dD, dE, dF int32
	var E, P, a4, ah, ai, aj, dG, dH, dI, ak, Q, dJ, dK, dL, a5, dM int32
	var p, q, r, s, t, u, v, dN, dO, dP, dQ, dR, dS, w, dT, dU int32
	var dV int32
	var dW, a6, al, j, dX, F, am, C, R, an, x int64
	_, _ = cx, ds
	D = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	S = l0
	f = l1
	T = l2
	ao = D
	ap = D
	aq = D
	ar = D
	a6 = 0
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	k = D
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	at = ao
n:
	d = S
	c = T
	au = at
	av = ap
	U = aq
	V = ar
	al = a6
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if br == 0 {
		goto p
	}
	G = au
	H = av
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	e = G
	W = H
	g = U
	h = V
	j = al
s:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(k == aB) != 0 {
		goto t
	}
	l = W
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
w:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	L = c
	y = l
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	aa = L
E:
	cV = m.G1
	if cV == 0 {
		goto F
	}
	N = aa
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	O = N
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	ab = O
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
M:
	ac = ab
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
P:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
	aW = d
R:
	c6 = m.G1
	if c6 == 0 {
		goto S
	}
	B = aW
	ae = ac
T:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 6) != 0 {
		goto U
	}
V:
	dF = m.G1
	if dF == 0 {
		goto W
	}
	E = B
	P = ae
	a4 = e
	ah = y
	ai = g
	aj = h
	an = j
X:
	dG = m.G1
	if dG == 0 {
		goto Y
	}
	ak = P
	Q = a4
Z:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 7) != 0 {
		goto aa
	}
ab:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
a:
	m.StepsLeft = b
	return
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 36
	bb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dW = *(*int64)(unsafe.Add(a, uint32(n)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = bc
	f = bi
	T = bd
	ao = be
	ap = bf
	aq = bg
	ar = bh
	a6 = dW
	goto j
b:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = v
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = x
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 36
	m.StepsLeft = b
	return
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	k = bp
	goto l
m:
	if T == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if as != 0 {
		goto a
	}
	at = as
	goto n
p:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bs&3 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aw == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 63 < bt {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ax != 0 {
		goto ad
	}
ae:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = ay
	H = base.B2i32(ay == 44)
	goto q
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if bu != 0 {
		goto a
	}
	goto ae
r:
	if H != 0 {
		E = d
		P = c
		a4 = G
		ah = H
		ai = U
		aj = V
		an = al
		goto X
	}
	if G != 20 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(z)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	if bw != 1 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bx&8 != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(az)+21)))
	if by&4 != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aA = bC<<2 + 8
	bD = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e = z
	W = aA
	g = bD
	h = bB
	j = base.I64_extend_i32_u(aA)
	goto s
t:
	aC = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	A = h
	F = j
ag:
	bL = m.G1
	if bL == 2 {
		goto ah
	}
	X = aC
ai:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto aj
	}
	aE = base.B2i32(A == 0)
ak:
	if aE != 0 {
		goto al
	}
	aF = 1
am:
	if aF != 0 {
		goto an
	}
	Z = A
ao:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(X == 1) != 0 {
		goto ap
	}
	aI = Z
aq:
	I = aI
ar:
	b1 = m.G1
	if b1 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		p = d
		q = c
		r = e
		s = W
		t = g
		u = h
		x = j
		v = 0
		goto b
	}
	l = aN
	goto u
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)))
	dX = *(*int64)(unsafe.Add(a, uint32(aD)+4))
	A = bK
	F = dX
	goto ag
d:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aL
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aK
	*(*int64)(unsafe.Add(a, uint32(aM)+4)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	aN = 0
	goto c
ah:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	X = bR
	goto ai
aj:
	aE = aC
	goto ak
al:
	aF = bS
	goto am
an:
	bU = m.G1
	aG = 0
	if base.B2i32(bU == aG)|base.B2i32(X == aG) != 0 {
		goto at
	}
	Y = A
au:
	bX = m.G1
	if bX == 0 {
		I = Y
		goto ar
	}
	Z = Y
	goto ao
at:
	m.StepsLeft = b - 1
	bV = Fn1677(m, A, F)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aK = A
		aL = 0
		goto d
	}
	Y = bV
	goto au
ap:
	m.StepsLeft = b - 1
	bZ = Fn1662(m, F)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b0 = m.G1
	if b0 == aH {
		aK = Z
		aL = aH
		goto d
	}
	aI = bZ
	goto aq
as:
	if I == 0 {
		goto e
	}
	aJ = base.I32_wrap_i64(F)
	if aJ == 0 {
		goto e
	}
	base.MemoryFill(m, I, int32(0), aJ)
e:
	aN = I
	goto c
v:
	if l == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l))) = cd + 1
	goto w
x:
	aO = 0
	cf = m.G1
	if cf == 2 {
		goto av
	}
	J = e
	aQ = aO
aw:
	cm = m.G1
	if cm == 2 {
		goto ax
	}
	aR = aO
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	K = aQ
aA:
	cw = m.G1
	aS = 0
	if base.B2i32(cw == aS)|base.B2i32(aR == aS) != 0 {
		goto aB
	}
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
f:
	aU = 1
	cJ = m.G1
	if cJ == aU {
		p = d
		q = c
		r = e
		s = l
		t = g
		u = h
		x = j
		v = aU
		goto b
	}
	goto y
av:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	J = ck
	aQ = cl
	goto aw
aE:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = K
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	goto f
ax:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aR = cs
	goto ay
az:
	cu = m.G0
	o = cu - 32
	m.G0 = o
	cv = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	Fn2539(m, d, l, cv, -1)
	a = m.M
	b = m.StepsLeft
	am = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(o))) = am
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1185
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1219
	K = o
	goto aA
aB:
	m.StepsLeft = b - 1
	cx = Fn2153(m, K, J)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = K + 32
	goto f
z:
	m.StepsLeft = b - 1
	Fn1679(m, h, l)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		p = d
		q = c
		r = e
		s = l
		t = g
		u = h
		x = j
		v = 2
		goto b
	}
	goto A
B:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2048
	cN = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cN)
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+23)))
	cP = cO | 4
	*(*uint8)(unsafe.Add(a, uint32(aV)+23)) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	L = cR
	y = cQ
	goto C
D:
	m.StepsLeft = b - 1
	cT = Fn2249(m, d, L, y)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		p = d
		q = L
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 3
		goto b
	}
	aa = cT
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	N = base.B2i32(g == 0)
	goto G
H:
	if N != 0 {
		ac = N
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	O = cX
	goto I
J:
	m.StepsLeft = b - 1
	cZ = Fn2224(m, d, 44, O, g)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = d
		q = O
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 4
		goto b
	}
	ab = cZ
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	goto P
Q:
	m.StepsLeft = b - 1
	c4 = Fn2326(m, d, 1199, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		p = d
		q = ac
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 5
		goto b
	}
	aW = c4
	goto R
S:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = c7*48 + ad - 40
	ae = ad
	goto T
U:
	af = 0
	c9 = m.G1
	if c9 == 2 {
		goto aF
	}
	ag = f
	aY = af
aG:
	dg = m.G1
	if dg == 2 {
		goto aH
	}
	aZ = af
aI:
	dn = m.G1
	if dn == 0 {
		goto aJ
	}
	i = aY
	a1 = af
aK:
	dq = m.G1
	if dq == 0 {
		goto aL
	}
aM:
	dr = m.G1
	a2 = 0
	if base.B2i32(dr == a2)|base.B2i32(aZ == a2) != 0 {
		goto aN
	}
g:
	du = m.G1
	if du == 0 {
		goto aO
	}
h:
	dE = m.G1
	if dE == 1 {
		p = B
		q = ae
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 6
		goto b
	}
	goto V
aF:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aX)))
	df = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ag = de
	aY = df
	goto aG
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ag
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = i
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	goto h
aH:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aZ = dm
	goto aI
aJ:
	do = m.G0
	a0 = do - 32
	m.G0 = a0
	dp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i = a0
	a1 = base.B2i32(dp == 0)
	goto aK
aL:
	if a1 != 0 {
		goto g
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1185
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1220
	goto aM
aN:
	m.StepsLeft = b - 1
	ds = Fn2153(m, i, ag)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	goto g
aO:
	m.G0 = i + 32
	goto h
W:
	m.StepsLeft = b
	return
Y:
	dH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ak = dI
	Q = dH
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, E, f, ak)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		p = E
		q = ak
		r = Q
		s = ah
		t = ai
		u = aj
		x = an
		v = 7
		goto b
	}
	goto ab
ac:
	if Q == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+40))
	dM = base.B2i32(a5 == 0)
	if a5 == 0 {
		d = E
		c = Q
		au = dM
		av = ah
		U = ai
		V = aj
		al = an
		goto o
	}
	goto a
	goto a
}
func Fn2359(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bj, bk, bl, bm, bn, d, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, o, g, at, au, av, aw, ax, ay, az, aA, aB, bz, bA, bB int32
	var bC, bD, bE, bF, B, bG, bH, aC, bI, aD, bJ, ab, b, ac, bK, aE int32
	var aF, aG, ad, C, D, E, F, aH, bL, bM, aI, aJ, G, i, j, bN int32
	var H, bO, aK, aL, aM, p, ae, aN, I, aO, bP, aP, af, J, q, bQ int32
	var K, bR, aQ, bS, bT, aR, bU, bV, aS, r, bW, aT, L, aU, aV, aW int32
	var aX, ag, s, k, l, n, bX, aY, N, O, bY, h, bZ, P, b0, aZ int32
	var Q, a0, a1, t, ah, a2, R, a3, b1, a4, ai, S, u, b2, T, b3 int32
	var b4, a5, b5, a6, b6, b7, a7, v, b8, a8, U, a9, ba, bb, bc, V int32
	var w, x, y, z, A, b9, ca, W, cb, cc, X, Y, cd, Z, aa, ce int32
	var cf, cg, bd, aj, ak, ch, al, be, bf, bg, ci, cj, bh, bi, ck, am int32
	var an, ao, ap, aq, ar, as, cl, cm, cn, co, cp, cq, e, cr, cs, ct int32
	f = 0
	bj = m.G1
	if bj == 2 {
		goto e
	}
	o = l0
	g = l1
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	B = f
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	ab = at
	b = au
	ac = av
j:
	bK = m.G1
	if bK == 0 {
		goto k
	}
	aE = aA
l:
	aF = ab
	aG = ac
	ad = aw
	C = ax
	D = ay
	E = az
	F = aE
	aH = aB
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = m.G1
	if bL == 0 {
		goto n
	}
	G = aF
	i = aG
	j = aH
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	aK = G
	aL = ad
	aM = D
q:
	p = aK
	ae = aL
	aN = C
	I = aM
	aO = E
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = m.G1
	if bP == 0 {
		goto s
	}
	J = aN
	q = aO
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	K = ae
v:
	bR = m.G1
	aQ = 0
	if base.B2i32(bR == aQ)|base.B2i32(B == aQ) != 0 {
		goto w
	}
	aR = K
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	aS = aR
z:
	r = aS
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	aV = p
	aW = J
	aX = I
C:
	ag = aV
	s = r
	k = aW
	l = aX
	n = q
c:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	N = ag
	O = i
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	aZ = N
	Q = O
	a0 = s
	a1 = l
G:
	t = aZ
	ah = a0
	a2 = k
	R = a1
	a3 = n
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	S = a2
	u = a3
J:
	b2 = m.G1
	if b2 == 0 {
		goto K
	}
	T = ah
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(B == 1) != 0 {
		goto M
	}
	a6 = T
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	a7 = a6
P:
	v = a7
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ba = t
	bb = S
	bc = R
S:
	V = ba
	w = Q
	x = v
	y = bb
	z = bc
	A = u
a:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	W = V
U:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	Z = W
	aa = w
W:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(B == 2) != 0 {
		goto X
	}
	bd = Z
Y:
	aj = bd
	ak = aa
d:
	ch = m.G1
	if ch == 0 {
		goto Z
	}
	bg = aj
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	bh = bg
ac:
	bi = bh
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
af:
	m.StepsLeft = c
	return
e:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 44
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bo
	g = by
	at = bp
	au = bq
	av = br
	aw = bs
	ax = bt
	ay = bu
	az = bv
	aA = bw
	aB = bx
	goto f
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = as
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 44
	m.StepsLeft = c
	return
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	B = bF
	goto h
i:
	bH = m.G0
	aC = bH - 32
	m.G0 = aC
	bI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = bI | 131072
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aD
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ab = aD
	b = aC
	ac = base.B2i32(bJ <= 0)
	goto j
k:
	if ac != 0 {
		bi = ab
		goto ad
	}
	aE = 0
	goto l
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(bM+F*24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	G = base.B2i32(aJ == 0)
	i = aJ
	j = aI
	goto o
p:
	if G != 0 {
		ag = G
		s = ad
		k = C
		l = D
		n = E
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = base.B2i32(H <= 0)
	if H <= 0 {
		ag = bO
		s = H
		k = C
		l = D
		n = E
		goto c
	}
	aK = i + 8
	aL = H
	aM = 0
	goto q
s:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1187
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1188
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	J = aP
	q = base.B2i32(aP == af)
	goto t
u:
	if q != 0 {
		r = ae
		goto A
	}
	K = b + 4
	goto v
w:
	m.StepsLeft = c - 1
	bS = Fn1837(m, K, J)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		am = p
		an = i
		ao = K
		ap = J
		aq = I
		ar = q
		as = 0
		goto b
	}
	aR = bS
	goto x
y:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = bV
	goto z
B:
	aT = p + 16
	L = I + 1
	aU = base.B2i32(L < r)
	if L < r {
		p = aT
		ae = r
		aN = aU
		I = L
		aO = q
		goto r
	}
	aV = aT
	aW = aU
	aX = L
	goto C
D:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = aY
	O = base.B2i32(aY == 0)
	goto E
F:
	if O != 0 {
		V = N
		w = O
		x = s
		y = k
		z = l
		A = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bZ = base.B2i32(h == 0)
	if h == 0 {
		V = bZ
		w = h
		x = s
		y = k
		z = l
		A = n
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = base.B2i32(P <= 0)
	if P <= 0 {
		V = b0
		w = h
		x = P
		y = k
		z = l
		A = n
		goto a
	}
	aZ = h + 8
	Q = h
	a0 = P
	a1 = 0
	goto G
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1187
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1188
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	S = a4
	u = base.B2i32(a4 == ai)
	goto J
K:
	if u != 0 {
		v = ah
		goto Q
	}
	T = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn1837(m, T, S)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	b5 = m.G1
	if b5 == a5 {
		am = t
		an = Q
		ao = T
		ap = S
		aq = R
		ar = u
		as = a5
		goto b
	}
	a6 = b4
	goto N
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a7 = b7
	goto P
R:
	a8 = t + 16
	U = R + 1
	a9 = base.B2i32(U < v)
	if U < v {
		t = a8
		ah = v
		a2 = a9
		R = U
		a3 = u
		goto H
	}
	ba = a8
	bb = a9
	bc = U
	goto S
T:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	W = base.B2i32(ca&1 == 0)
	goto U
V:
	if W != 0 {
		aj = W
		ak = w
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+44))
	X = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1187
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1188
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	cd = base.B2i32(X == Y)
	if X == Y {
		aj = X
		ak = cd
		goto d
	}
	Z = X
	aa = b + 4
	goto W
X:
	m.StepsLeft = c - 1
	cf = Fn1837(m, aa, Z)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		am = Z
		an = aa
		ao = x
		ap = y
		aq = z
		ar = A
		as = 2
		goto b
	}
	bd = cf
	goto Y
Z:
	al = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(o)+40))
	bf = base.B2i32(al < be)
	if al < be {
		aF = bf
		aG = ak
		ad = x
		C = y
		D = z
		E = A
		F = al
		aH = j
		goto m
	}
	bg = bf
	goto aa
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = cj
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bi & -131073
	m.G0 = b + 32
	goto af
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, b, n, C, U, ag, ah, ai, aj, ak, al, bb, bc, bd, be, bf int32
	var bg, bh, u, bi, am, V, an, ao, k, d, D, E, o, p, q, bj int32
	var ap, F, v, bk, aq, ar, as, at, bl, w, G, g, l, h, bm, au int32
	var bn, av, W, bo, bp, X, bq, H, br, bs, i, x, aw, ax, y, bt int32
	var bu, ay, bv, az, aA, bw, z, I, bx, aB, by, bz, aC, aD, aE, aF int32
	var J, bA, aG, bB, aH, bC, K, r, s, A, bD, aI, bE, bF, bG, Y int32
	var bH, L, bI, aJ, t, aK, aL, aM, Z, aa, ab, ac, ad, bJ, ae, aN int32
	var aO, aP, aQ, bK, bL, aR, bM, N, aS, aT, bN, bO, bP, aU, bQ, af int32
	var bR, bS, B, aV, bT, O, P, Q, R, S, T, bU, bV, bW, bX, bY int32
	var bZ, f, b0, b1, b2 int32
	j = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	b = l0
	n = l1
	C = l2
	U = l3
	ag = j
	ah = j
	ai = j
	aj = j
	ak = j
	al = j
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	u = j
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	an = U
	ao = ag
	k = ai
i:
	d = an
	D = ao
	E = ah
	o = aj
	p = ak
	q = al
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = m.G1
	if bj == 0 {
		goto j
	}
	F = D
	v = E
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	w = F
	G = v
	g = o
	l = p
	h = q
m:
	bm = m.G1
	if w != 0 {
		goto n
	}
	au = 1
o:
	if au != 0 {
		goto p
	}
	H = G
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	aw = w
s:
	ax = aw
	y = H
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	z = ax
	I = y
v:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	aC = z
	aD = I
	aE = g
	aF = l
	J = h
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	K = aC
	r = aD
	s = aE
	A = aF
B:
	bD = m.G1
	if A != 0 {
		goto C
	}
	aI = 1
D:
	if aI != 0 {
		goto E
	}
	L = K
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	aL = L
	aM = A
H:
	Z = aL
	aa = r
	ab = s
	ac = aM
	ad = J
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	ae = Z
	aN = aa
	aO = ab
	aP = ac
	aQ = ad
K:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto L
	}
	if ae != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	N = aR
	aS = base.B2i32(aR < bM)
M:
	if aS != 0 {
		goto N
	}
	aT = 1
O:
	if aT != 0 {
		goto P
	}
	af = b
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
a:
	bT = m.G1
	if bT == 0 {
		goto S
	}
T:
	m.StepsLeft = c
	return
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 40
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a1
	n = ba
	C = a2
	U = a3
	ag = a4
	ah = a5
	ai = a6
	aj = a7
	ak = a8
	al = a9
	goto e
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = T
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = S
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 40
	m.StepsLeft = c
	return
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	u = bh
	goto g
h:
	am = m.G0
	V = am - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	an = 0
	ao = am
	k = V
	goto i
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C+d))))
	F = ap
	v = ap - 105
	goto k
l:
	switch v {
	case 0:
		aC = F
		aD = v
		aE = o
		aF = p
		J = q
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto a
	case 10:
	default:
		ae = F
		aN = v
		aO = o
		aP = p
		aQ = q
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto U
	}
	as = 76
V:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	w = base.B2i32(at < bl)
	G = at
	g = as
	l = ar
	h = n + d
	goto m
U:
	as = 118
	goto V
n:
	au = bm
	goto o
p:
	bn = m.G1
	av = 0
	if base.B2i32(bn == av)|base.B2i32(u == av) != 0 {
		goto W
	}
	X = G
X:
	bq = m.G1
	if bq == 0 {
		ax = w
		y = X
		goto t
	}
	H = X
	goto q
W:
	W = 0
	m.StepsLeft = c - 1
	bo = Fn1851(m, b, g, W, h, W)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		O = w
		P = G
		Q = g
		R = l
		S = h
		T = W
		goto b
	}
	X = bo
	goto X
r:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = bs + H*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(x)
	aw = i
	goto s
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+83)))
	if ay != 0 {
		Z = ay
		aa = y
		ab = g
		ac = l
		ad = h
		goto I
	}
	if y < 0 {
		goto Y
	}
	az = y
Z:
	aA = az * 20
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = aA + bw
	I = aA
	goto v
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = bv - 1
	goto Z
w:
	m.StepsLeft = c - 1
	Fn1841(m, b, z, l, 0)
	a = m.M
	c = m.StepsLeft
	aB = 1
	by = m.G1
	if by == aB {
		O = z
		P = I
		Q = g
		R = l
		S = h
		T = aB
		goto b
	}
	goto x
y:
	d = d + 1
	D = z
	E = I
	o = g
	p = l
	q = h
	goto c
A:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aG + 4
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = aH
	r = n + d
	s = bB
	A = base.B2i32(aH < bC)
	goto B
C:
	aI = bD
	goto D
E:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(u == 2) != 0 {
		goto aa
	}
	Y = K
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	L = Y
	goto F
aa:
	m.StepsLeft = c - 1
	bF = Fn1851(m, b, 72, s, r, 0)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = K
		P = r
		Q = s
		R = A
		S = J
		T = 2
		goto b
	}
	Y = bF
	goto ab
ac:
	d = d + 1
	D = Y
	E = r
	o = s
	p = A
	q = J
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = aJ + L*20
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = 72
	aL = t
	aM = aJ
	goto H
J:
	d = d + 1
	D = Z
	E = aa
	o = ab
	p = ac
	q = ad
	goto c
L:
	N = ae
	aS = C
	goto M
N:
	aT = bK
	goto O
P:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(u == 3) != 0 {
		goto ad
	}
	aU = b
ae:
	bQ = m.G1
	if bQ == 0 {
		goto a
	}
	af = aU
	goto Q
ad:
	m.StepsLeft = c - 1
	bO = Fn1851(m, b, 85, n, d, 0)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		O = N
		P = aN
		Q = aO
		R = aP
		S = aQ
		T = 3
		goto b
	}
	aU = bO
	goto ae
R:
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = N + 1
	bS = *(*int32)(unsafe.Add(a, uint32(af)+104))
	B = bS + N*20
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B))) = 85
	goto a
S:
	m.G0 = k + 16
	goto T
}
func Fn2607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aM, aN, aO, aP, aQ, x, aR, aS, p, y, aT, aU, aV, aW, aX int32
	var aY, aZ, z, a0, A, T, U, V, i, W, a1, a2, a3, a4, X, Y int32
	var a5, a6, Z, c, a7, B, C, D, E, F, G, H, g, h, a8, e int32
	var f, a9, ba, aa, ab, d, bb, q, bc, r, bd, ac, s, be, I, j int32
	var ad, ae, af, ag, J, ah, ai, aj, K, ak, al, bf, l, am, an, t int32
	var L, ao, u, N, ap, aq, ar, bg, as, v, at, bh, bi, au, av, bj int32
	var bk, aw, ax, ay, bl, O, n, bm, az, bn, aA, bo, bp, bq, br, bs int32
	var aB, bt, k, bu, bv, bw, bx, by, bz, bA, aC, bB, bC, bD, aD, aE int32
	var P, bE, aF, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aG, bO, bP, bQ int32
	var aH, bR, bS, bT, bU, aI, aJ, aK, bV, bW, bX, bY, bZ, b0, Q, b1 int32
	var b2, b3 int32
	var b4, R, w, b5, S, aL int64
	o = 0
	aM = m.G1
	if aM == 2 {
		goto j
	}
	p = l0
	y = l2
	R = 0
k:
	aT = m.G1
	if aT == 2 {
		goto l
	}
	z = o
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	V = l1
	i = y
	W = o
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
q:
	a4 = m.G1
	X = 0
	if base.B2i32(a4 == X)|base.B2i32(z == X) != 0 {
		goto r
	}
	Z = i
s:
	c = Z
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	O = p
	n = c
	w = R
v:
	bm = m.G1
	if O != 0 {
		goto w
	}
	az = 1
x:
	if az != 0 {
		goto y
	}
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
c:
	m.StepsLeft = b
	return
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	b4 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p = aR
	y = aS
	R = b4
	goto k
g:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aJ
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aL
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	m.StepsLeft = b
	return
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	z = aZ
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if A == 0 {
		goto c
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	U = 514
	V = T
	i = A
	W = base.B2i32(T&U != U)
	goto o
p:
	if W != 0 {
		goto B
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if a2 == 1 {
		a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
		c = a3
		goto t
	}
B:
	if V&1 != 0 {
		goto c
	}
	goto q
r:
	Y = 1
	m.StepsLeft = b - 1
	a5 = Fn1670(m, i, Y)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == Y {
		aI = p
		aJ = i
		aL = R
		aK = 0
		goto g
	}
	Z = a5
	goto s
u:
	if c == 0 {
		goto c
	}
	if c != 0 {
		goto C
	}
	an = o
	t = 0
D:
	L = o
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[30])))
	if t == 0 {
		goto h
	}
	u = ao
	N = an
	ap = t + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq != 0 {
		goto G
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[31]))))
	au = 0
	av = bi
H:
	if au != av {
		goto f
	}
h:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(t+ao))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[32]))))
	if bk&70 != 0 {
		goto f
	}
	ax = 1
I:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+17)))
	O = base.B2i32(bl&144 == 0)
	n = ay
	w = base.I64_extend_i32_u(ax)
	goto v
C:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B == 0 {
		goto J
	}
	if B&223 != 83 {
		goto K
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if C == 0 {
		goto L
	}
	if C&223 != 81 {
		goto M
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if D == 0 {
		goto N
	}
	if D&223 != 76 {
		goto O
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if E == 0 {
		goto P
	}
	if E&223 != 73 {
		goto Q
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F == 0 {
		goto R
	}
	if F&223 != 84 {
		goto S
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if G == 0 {
		goto T
	}
	if G&223 != 69 {
		goto U
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if H == 0 {
		goto V
	}
	if H == 95 {
		ab = 7
		goto W
	}
	g = H + 17923632
	h = 16912206
b:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = h
	f = a8
a:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[31]))))
	if f == ba {
		goto X
	}
	aa = 0
Y:
	ab = aa
W:
	d = ab + c
	if d&3 == 0 {
		j = d
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bb == 0 {
		goto Z
	}
	q = d + 1
	if q&3 == 0 {
		j = q
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bc == 0 {
		l = q
		goto e
	}
	r = d + 2
	if r&3 == 0 {
		j = r
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bd == 0 {
		l = r
		goto e
	}
	ac = 3
	s = d + ac
	if s&ac == 0 {
		j = s
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if be == 0 {
		l = s
		goto e
	}
	I = d + 4
	if I&3 != 0 {
		l = I
		goto e
	}
	j = I
d:
	ad = j - 5
	ae = j - 4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	ag = ad + af
	J = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = J
		goto aa
	}
	aj = ag
	K = J
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bf != 0 {
		aj = al
		K = K + ak
		goto ab
	}
	l = al
e:
	am = l - d
ac:
	an = d
	t = am & 1073741823
	goto D
J:
	e = 16912200
	f = 0
	goto a
K:
	g = B + 17923632
	h = 16912200
	goto b
L:
	e = 16912201
	f = 0
	goto a
M:
	g = C + 17923632
	h = 16912201
	goto b
N:
	e = 16912202
	f = 0
	goto a
O:
	g = D + 17923632
	h = 16912202
	goto b
P:
	e = 16912203
	f = 0
	goto a
Q:
	g = E + 17923632
	h = 16912203
	goto b
R:
	e = 16912204
	f = 0
	goto a
S:
	g = F + 17923632
	h = 16912204
	goto b
T:
	e = 16912205
	f = 0
	goto a
U:
	g = G + 17923632
	h = 16912205
	goto b
V:
	e = 16912206
	f = 0
	goto a
X:
	aa = 7
	goto Y
Z:
	am = 0
	goto ac
ad:
	ax = 0
	goto I
f:
	aw = L + 1
	if aw != 42 {
		L = aw
		goto E
	}
	goto ad
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[31]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[31]))))
	if ar != as {
		au = ar
		av = as
		goto H
	}
	v = 1
	at = ap - v
	if uint32(v) < uint32(at) {
		u = u + v
		N = N + v
		ap = at
		goto F
	}
	goto h
w:
	az = bm
	goto x
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(z == 1) != 0 {
		goto ae
	}
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	goto z
ae:
	aA = 0
	bo = m.G1
	if bo == 2 {
		goto ah
	}
	k = n
	S = w
ai:
	bu = m.G1
	if bu == 2 {
		goto aj
	}
	aC = aA
ak:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto al
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	aD = base.B2i32(bD&144 == 0)
am:
	if aD != 0 {
		goto an
	}
	aE = 1
ao:
	P = 0
	bE = m.G1
	if base.B2i32(bE == P)|base.B2i32(aC == P) != 0 {
		goto ap
	}
	aF = P
aq:
	if aF != 0 {
		goto ar
	}
as:
	bG = m.G1
	if bG == 0 {
		goto at
	}
i:
	aH = 1
	bR = m.G1
	if bR == aH {
		aI = O
		aJ = n
		aL = w
		aK = aH
		goto g
	}
	goto af
ah:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	b5 = *(*int64)(unsafe.Add(a, uint32(aB)+4))
	k = bt
	S = b5
	goto ai
au:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = S
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	goto i
aj:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aC = bA
	goto ak
al:
	aD = aA
	goto am
an:
	aE = bB
	goto ao
ap:
	aF = aE
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1723(m, k)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto au
	}
	goto as
at:
	bH = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(k))) = S
	goto i
ag:
	m.StepsLeft = b
	return
A:
	bU = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(bU)
	*(*int64)(unsafe.Add(a, uint32(n))) = w
	goto c
}
func Fn2666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aE, aF, aG, aH, aI, j, aJ, aK, aL, aM, aN, aO, aP, aQ, o int32
	var B, k, f, g, aa, ab, ac, aR, aS, aT, aU, aV, aW, aX, l, aY int32
	var aZ, ad, L, ae, w, h, N, a0, af, ag, a1, a2, ah, O, a3, ai int32
	var aj, a4, a5, ak, e, a6, C, a7, z, al, a8, a9, P, ba, Q, bb int32
	var bc, am, D, i, bd, be, an, bf, ao, x, E, bg, ap, bh, bi, bj int32
	var bk, bl, F, bm, bn, bo, bp, R, S, A, aq, bq, br, bs, bt, bu int32
	var bv, bw, ar, bx, by, T, U, bz, as, bA, bB, at, bC, bD, bE, bF int32
	var bG, bH, bI, G, bJ, bK, bL, au, bM, c, bN, bO, H, bP, av, bQ int32
	var bR, aw, bS, V, bT, ax, I, d, bU, bV, bW, bX, bY, bZ, ay, az int32
	var W, b0, b1, b2, X, b3, b4, J, b5, b6, K, b7, b8, b9, Y, ca int32
	var cb, cc, cd, ce, aA, aB, aC, aD, cf, cg, Z, ch, ci, cj, p, q int32
	var r, s, t, u, v, ck, cl, cm, cn, co, cp, n, cq, cr, cs int32
	_, _ = cb, cd
	y = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	o = l0
	B = l1
	k = l2
	f = l3
	g = l4
	aa = y
	ab = y
	ac = y
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	l = y
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	ae = y
	w = aa
	h = ab
	N = ac
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	O = N
n:
	a3 = m.G1
	ai = 0
	if base.B2i32(a3 == ai)|base.B2i32(l == ai) != 0 {
		goto o
	}
	ak = O
p:
	e = ak
c:
	a6 = m.G1
	if a6 != 0 {
		goto q
	}
	C = base.B2i32(f == 0)
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	P = C
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	am = w
v:
	D = P
	i = am
d:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	x = D
	E = f
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	c = E
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	H = o
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aw = H
D:
	bS = m.G1
	if bS != 0 {
		goto E
	}
	V = base.B2i32(c == 0)
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	I = V
	d = g
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	W = I
J:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	b2 = m.G1
	if b2 == 0 {
		goto b
	}
	X = W
e:
	b3 = m.G1
	if b3 == 0 {
		goto M
	}
	J = X
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	K = J
P:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 5) != 0 {
		goto Q
	}
	Y = d
R:
	ca = m.G1
	if ca == 0 {
		goto S
	}
	aB = K
T:
	aC = aB
	aD = Y
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	Z = aC
W:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	o = aJ
	B = aK
	k = aL
	f = aM
	g = aN
	aa = aQ
	ab = aO
	ac = aP
	goto h
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = t
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	l = aX
	goto j
k:
	aZ = m.G0
	ad = aZ - 32
	m.G0 = ad
	L = 0
	ae = base.B2i32(k == L)
	w = L
	h = ad
	N = L
	goto l
m:
	if ae != 0 {
		e = N
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ag = 514
	if af&ag != ag {
		goto aa
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if a1 == 1 {
		a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
		e = a2
		goto c
	}
aa:
	ah = 0
	if af&1 != 0 {
		e = ah
		goto c
	}
	O = ah
	goto n
o:
	aj = 1
	m.StepsLeft = b - 1
	a4 = Fn1670(m, k, aj)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == aj {
		p = o
		q = k
		r = f
		s = g
		t = w
		u = O
		v = 0
		goto a
	}
	ak = a4
	goto p
q:
	C = k
	goto r
s:
	if C != 0 {
		D = C
		i = w
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	al = 514
	if z&al != al {
		goto ab
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if a8 == 1 {
		a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		D = z
		i = a9
		goto d
	}
ab:
	if z&1 != 0 {
		D = z
		i = w
		goto d
	}
	P = z
	goto t
u:
	Q = 1
	m.StepsLeft = b - 1
	bb = Fn1670(m, f, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == Q {
		p = o
		q = P
		r = f
		s = g
		t = w
		u = e
		v = Q
		goto a
	}
	am = bb
	goto v
w:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	if an != 0 {
		goto ac
	}
	ao = 17012021
ad:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	x = an
	E = be
	goto x
ac:
	ao = 16992375
	goto ad
y:
	ap = 0
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	R = E
	S = 16815574
	A = h
	aq = ap
af:
	bq = m.G1
	if bq == 2 {
		goto ag
	}
	ar = ap
ah:
	bx = m.G1
	if bx == 0 {
		goto ai
	}
	U = aq
aj:
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(ar == as) != 0 {
		goto ak
	}
	at = A
al:
	bC = m.G1
	if bC == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		p = o
		q = x
		r = E
		s = g
		t = i
		u = e
		v = 2
		goto a
	}
	c = au
	goto z
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	R = bm
	S = bn
	A = bo
	aq = bp
	goto af
an:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = R
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	au = 0
	goto f
ag:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ar = bw
	goto ah
ai:
	by = m.G0
	T = by - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	U = T
	goto aj
ak:
	m.StepsLeft = b - 1
	bA = Fn1733(m, R, S, A)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto an
	}
	at = bA
	goto al
am:
	m.G0 = U + 16
	au = at
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 1
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	H = bO
	goto B
C:
	av = 1
	m.StepsLeft = b - 1
	bQ = Fn1722(m, H, c, -1, av, -1)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == av {
		p = H
		q = x
		r = c
		s = g
		t = i
		u = e
		v = 3
		goto a
	}
	aw = bQ
	goto D
E:
	V = aw
	goto F
G:
	if V != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	I = base.B2i32(ax == 0)
	d = ax
	goto H
I:
	if I != 0 {
		X = I
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bV) <= uint32(c) {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bW) <= uint32(c) {
		goto ap
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(bY)) {
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bZ
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		goto b
	}
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+552))
	az = base.B2i32(ay == 0)
	if ay == 0 {
		X = az
		goto e
	}
	W = az
	goto J
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	goto b
K:
	m.StepsLeft = b - 1
	Fn1656(m, d, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		p = W
		q = x
		r = c
		s = d
		t = i
		u = e
		v = 4
		goto a
	}
	goto L
M:
	b4 = *(*int32)(unsafe.Add(a, _consts[33]))
	J = base.B2i32(b4 == 0)
	goto N
O:
	if J != 0 {
		aC = J
		aD = d
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	K = b6
	goto P
Q:
	m.StepsLeft = b - 1
	b8 = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		p = K
		q = x
		r = c
		s = d
		t = i
		u = e
		v = 5
		goto a
	}
	Y = b8
	goto R
S:
	cb = 18705640
	cc = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cc - Y
	cd = 18705676
	ce = *(*int32)(unsafe.Add(a, _consts[36]))
	aA = ce - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = aA
	aB = aA
	goto T
V:
	cg = *(*int32)(unsafe.Add(a, _consts[37]))
	Z = cg
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		p = Z
		q = x
		r = c
		s = aD
		t = i
		u = e
		v = 6
		goto a
	}
	goto b
Y:
	m.G0 = h + 32
	goto Z
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aZ, a0, a1, a2, a3, p, a4, a5, a6, a7, a8, a9, e, q, h int32
	var am, an, r, ba, bb, bc, bd, be, bf, bg, f, bh, bi, V, bj, c int32
	var w, bk, ao, bl, ap, bm, bn, C, bo, aq, ar, bp, W, s, bq, as int32
	var br, bs, at, D, E, bt, bu, X, au, bv, bw, av, F, bx, Y, by int32
	var bz, bA, bB, bC, G, bD, bE, bF, d, aw, ax, bG, bH, bI, bJ, bK int32
	var bL, bM, H, bN, ay, x, I, bO, az, bP, aA, bQ, bR, Z, bS, aa int32
	var bT, bU, aB, bV, aC, g, bW, bX, bY, aD, bZ, b0, b1, b2, b3, aE int32
	var aF, b4, b5, b6, ab, ac, b7, b8, b9, ca, cb, cc, J, cd, ce, cf int32
	var ad, cg, ae, ch, K, ci, cj, aG, L, ck, af, aH, aI, aJ, cl, aK int32
	var aL, aM, aN, y, N, z, cm, aO, t, A, cn, co, O, cp, cq, P int32
	var cr, cs, ct, ag, cu, cv, cw, cx, cy, aP, aQ, aR, cz, cA, Q, cB int32
	var cC, cD, cE, aS, ah, cF, aT, u, R, ai, aj, cG, cH, S, cI, cJ int32
	var T, cK, cL, cM, ak, cN, cO, cP, cQ, cR, aU, aV, aW, aX, cS, cT int32
	var al, cU, cV, cW, i, j, k, l, n, o, cX, cY, cZ, c0, c1, c2 int32
	var v, c3, c4, c5 int32
	var c6, aY, c7, U int64
	_, _, _, _ = cv, cx, cO, cQ
	B = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	e = l0
	q = l1
	h = l2
	am = B
	an = B
	r = B
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	f = B
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	c = am
	w = an
k:
	bk = m.G1
	if w != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	ar = w
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	s = ar
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	D = q
	E = h
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	F = D
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	ae = F
y:
	ch = m.G1
	if ch == 0 {
		L = ae
		goto z
	}
	K = ae
c:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	aG = K
B:
	L = aG
z:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aH = L
	aI = E
	aJ = s
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	aL = aH
	aM = aI
	aN = aJ
F:
	y = aL
	N = aM
	z = aN
G:
	cm = m.G1
	if cm == 0 {
		goto H
	}
	t = e
	A = r
I:
	cn = m.G1
	if cn == 0 {
		goto J
	}
	O = N
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	P = O
M:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	ag = P
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	aQ = ag
Q:
	aR = aQ
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	Q = aR
T:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	aS = Q
X:
	ah = aS
Y:
	cF = m.G1
	if cF == 0 {
		goto Z
	}
	aT = t
	u = y
	R = ah
	ai = z
	aj = A
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	S = aT
ac:
	cI = m.G1
	if cI == 0 {
		goto ad
	}
	T = S
ae:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	ak = R
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	aV = T
ai:
	aW = aV
	aX = ak
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	al = aW
al:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
b:
	cW = m.G1
	if cW == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = a4
	q = a9
	h = a5
	am = a6
	an = a7
	r = a8
	goto g
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = o
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	m.StepsLeft = b
	return
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto i
j:
	bi = m.G0
	V = bi - 112
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	bj = *(*int32)(unsafe.Add(a, _consts[38]))
	c = V
	w = bj
	goto k
l:
	ao = bk
	goto m
n:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(f == ap) != 0 {
		goto ap
	}
	C = w
aq:
	bo = m.G1
	if C != 0 {
		goto ar
	}
	aq = 1
as:
	if aq == 0 {
		aH = q
		aI = h
		aJ = C
		goto D
	}
	ar = C
	goto o
ap:
	m.StepsLeft = b - 1
	bm = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		i = e
		j = q
		k = h
		l = w
		n = r
		o = 0
		goto a
	}
	C = bm
	goto aq
ar:
	aq = bo
	goto as
p:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	s = c + 8
	goto q
r:
	m.StepsLeft = b - 1
	Fn1666(m, s, q, h)
	a = m.M
	b = m.StepsLeft
	as = 1
	br = m.G1
	if br == as {
		i = e
		j = q
		k = h
		l = s
		n = r
		o = as
		goto a
	}
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = base.B2i32(at == 0)
	E = at
	goto u
v:
	if D != 0 {
		K = D
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(E+bu))) = uint8(X)
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bv = base.B2i32(au == X)
	if au == X {
		K = bv
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	av = bw & 4
	if av != 0 {
		K = av
		goto c
	}
	F = c + 8
	goto w
x:
	Y = 0
	by = m.G1
	if by == 2 {
		goto at
	}
	d = F
	aw = Y
	ax = Y
	aY = 0
au:
	bG = m.G1
	if bG == 2 {
		goto av
	}
	H = Y
aw:
	bN = m.G1
	if bN == 0 {
		goto ax
	}
	x = aw
	I = ax
	U = aY
ay:
	bO = m.G1
	if I != 0 {
		goto az
	}
	az = 1
aA:
	if az != 0 {
		goto aB
	}
	aa = x
aC:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(H == 1) != 0 {
		goto aD
	}
	aC = aa
aE:
	g = aC
aF:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aG
	}
	if g != 0 {
		goto aH
	}
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(b3 == 0)
aI:
	if aE != 0 {
		goto aJ
	}
	aF = 1
aK:
	if aF != 0 {
		goto aL
	}
aM:
	b6 = m.G1
	if b6 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		i = e
		j = F
		k = E
		l = s
		n = r
		o = 2
		goto a
	}
	ae = ad
	goto y
at:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(G)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = bD
	aw = bF
	ax = bE
	aY = c6
	goto au
e:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = U
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	ad = 0
	goto d
av:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	H = bM
	goto aw
ax:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	x = ay
	I = base.B2i32(ay == 0)
	U = c7 + 1
	goto ay
az:
	az = bO
	goto aA
aB:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(H == aA) != 0 {
		goto aO
	}
	Z = x
aP:
	bS = m.G1
	if bS == 0 {
		g = Z
		goto aF
	}
	aa = Z
	goto aC
aO:
	m.StepsLeft = b - 1
	bQ = Fn1677(m, x, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ab = x
		ac = 0
		goto e
	}
	Z = bQ
	goto aP
aD:
	m.StepsLeft = b - 1
	bU = Fn1662(m, U)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		ab = aa
		ac = aB
		goto e
	}
	aC = bU
	goto aE
aG:
	aE = I
	goto aI
aH:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = bY + 1
	if aD != 0 {
		goto aQ
	}
aR:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	b1 = b0 | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = g
	goto d
aQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, g, bZ, aD)
	goto aR
aJ:
	aF = bW
	goto aK
aL:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(H == 2) != 0 {
		goto aS
	}
aT:
	goto aM
aS:
	m.StepsLeft = b - 1
	Fn1673(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ab = g
		ac = 2
		goto e
	}
	goto aT
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = g
	goto d
A:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = cj
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if af == 0 {
		aT = e
		u = L
		R = af
		ai = s
		aj = r
		goto aa
	}
	y = L
	N = af
	z = e + 164
	goto G
E:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if aK == 0 {
		goto b
	}
	aL = 0
	aM = aK
	aN = e + 164
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	t = aO
	A = base.B2i32(aO == 0)
	goto I
J:
	if A != 0 {
		ah = N
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, _consts[33]))
	O = base.B2i32(co == 0)
	goto K
L:
	if O != 0 {
		aR = O
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, _consts[34]))
	P = cq
	goto M
N:
	m.StepsLeft = b - 1
	cs = m.T0[P].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = t
		j = y
		k = P
		l = z
		n = A
		o = 3
		goto a
	}
	ag = cs
	goto O
P:
	cv = 18705640
	cw = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cw - ag
	cx = 18705676
	cy = *(*int32)(unsafe.Add(a, _consts[36]))
	aP = cy - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = aP
	aQ = aP
	goto Q
S:
	cA = *(*int32)(unsafe.Add(a, _consts[37]))
	Q = cA
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = t
		j = y
		k = Q
		l = z
		n = A
		o = 4
		goto a
	}
	goto V
W:
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = cE
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	goto b
ab:
	if u == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, _consts[33]))
	S = base.B2i32(cH == 0)
	goto ac
ad:
	if S != 0 {
		aW = S
		aX = R
		goto aj
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[34]))
	T = cJ
	goto ae
af:
	m.StepsLeft = b - 1
	cL = m.T0[T].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = T
		j = u
		k = R
		l = ai
		n = aj
		o = 5
		goto a
	}
	ak = cL
	goto ag
ah:
	cO = 18705640
	cP = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cP - ak
	cQ = 18705676
	cR = *(*int32)(unsafe.Add(a, _consts[36]))
	aU = cR - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = aU
	aV = aU
	goto ai
ak:
	cT = *(*int32)(unsafe.Add(a, _consts[37]))
	al = cT
	goto al
am:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = al
		j = u
		k = aX
		l = ai
		n = aj
		o = 6
		goto a
	}
	goto b
an:
	m.G0 = c + 112
	goto ao
}
func Fn2872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, N, j, k, l, aN int32
	var aO, aP, aQ, aR, aS, aT, d, aU, n, aV, aW, t, aX, W, aY, aZ int32
	var X, a0, Y, a1, o, u, a2, a3, v, a4, a5, Z, a6, O, a7, a8 int32
	var aa, a9, ba, ab, ac, ad, ae, P, bb, bc, w, bd, be, bf, af, x int32
	var ag, bg, Q, bh, y, c, bi, ah, ai, r, z, aj, bj, bk, A, bl int32
	var bm, bn, ak, B, al, am, an, ao, ap, aq, ar, p, bo, as, q, C int32
	var bp, bq, D, br, bs, E, bt, bu, bv, R, bw, bx, by, bz, bA, at int32
	var au, av, bB, bC, F, bD, bE, G, bF, bG, H, bH, bI, I, bJ, bK int32
	var bL, S, bM, bN, aw, bO, bP, ax, ay, az, aA, T, bQ, bR, J, bS int32
	var bT, bU, aB, U, aC, aD, bV, bW, V, bX, bY, e, f, g, h, i int32
	var bZ, b0, b1, b2, b3, b4, K, b5, b6, b7 int32
	_, _, _, _, _, _ = a8, a9, bx, bz, bN, bO
	L = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	N = l0
	j = l1
	k = L
	l = L
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	d = L
f:
	aU = m.G1
	if aU != 0 {
		goto g
	}
	n = N - 17
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	t = n
j:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(d == W) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	X = t
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	o = X
	u = j
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	v = u
r:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	O = v
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ac = O
	ad = k
v:
	ae = ac
	P = ad
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	w = ae
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	af = o
	x = w
	ag = P
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	y = af
	c = ag
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	ah = y
	ai = x
G:
	r = ah
	z = ai
	aj = l
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto I
	}
	A = aj
J:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	an = r
	ao = z
	ap = A
N:
	aq = an
	ar = ao
	p = ap
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	q = aq
	C = ar
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	D = C
S:
	br = m.G1
	if br == 0 {
		goto T
	}
	E = D
U:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	R = E
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	au = R
Y:
	av = au
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	F = av
ab:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	G = F
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	H = q
ag:
	bH = m.G1
	if bH == 0 {
		goto ah
	}
	I = H
ai:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 6) != 0 {
		goto aj
	}
	S = I
ak:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	ay = S
	az = G
am:
	aA = ay
	T = az
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	J = aA
ap:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
	aB = J
	U = T
	aC = c
	aD = p
at:
	bV = m.G1
	if bV == 0 {
		goto au
	}
	V = aB
av:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
b:
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = aJ
	j = aM
	k = aK
	l = aL
	goto d
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = i
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = h
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	m.StepsLeft = b
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aT
	goto f
g:
	n = N
	goto h
i:
	switch n {
	case 0, 1, 2:
	case 3, 4:
		X = n
		goto n
	case 5, 6:
		af = n
		x = j
		ag = k
		goto C
	case 7:
		aB = n
		U = j
		aC = k
		aD = l
		goto at
	default:
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	t = aW
	goto j
k:
	m.StepsLeft = b - 1
	Fn2809(m, t)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = t
		f = j
		g = k
		h = l
		i = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	o = Y
	u = base.B2i32(a1 == 0)
	goto p
q:
	if u != 0 {
		ae = u
		P = k
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	v = a3
	goto r
s:
	m.StepsLeft = b - 1
	a5 = m.T0[v].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a6 = m.G1
	if a6 == Z {
		e = o
		f = v
		g = k
		h = l
		i = Z
		goto a
	}
	O = a5
	goto t
u:
	a8 = 18705640
	aa = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aa - O
	a9 = 18705676
	ba = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = ba - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = ab
	ac = ab
	ad = aa
	goto v
x:
	bc = *(*int32)(unsafe.Add(a, _consts[37]))
	w = bc
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = o
		f = w
		g = P
		h = l
		i = 2
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return
D:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = base.B2i32(bh <= 0)
	c = Q
	goto E
F:
	if y != 0 {
		aq = y
		ar = x
		p = l
		goto O
	}
	ah = c + 12
	ai = 0
	goto G
I:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	A = bk
	goto J
K:
	m.StepsLeft = b - 1
	Fn2868(m, A)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		e = r
		f = z
		g = c
		h = A
		i = 3
		goto a
	}
	goto L
M:
	ak = r + 4
	B = z + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = base.B2i32(B < al)
	if B < al {
		r = ak
		z = B
		aj = am
		goto H
	}
	an = ak
	ao = B
	ap = am
	goto N
P:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = as
	C = base.B2i32(as == 0)
	goto Q
R:
	if C != 0 {
		G = C
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	D = base.B2i32(bq == 0)
	goto S
T:
	if D != 0 {
		av = D
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, _consts[34]))
	E = bs
	goto U
V:
	m.StepsLeft = b - 1
	bu = m.T0[E].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		e = q
		f = E
		g = c
		h = p
		i = 4
		goto a
	}
	R = bu
	goto W
X:
	bx = 18705640
	by = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = by - R
	bz = 18705676
	bA = *(*int32)(unsafe.Add(a, _consts[36]))
	at = bA - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = at
	au = at
	goto Y
aa:
	bC = *(*int32)(unsafe.Add(a, _consts[37]))
	F = bC
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		e = q
		f = F
		g = c
		h = p
		i = 5
		goto a
	}
	goto ad
af:
	bG = *(*int32)(unsafe.Add(a, _consts[33]))
	H = base.B2i32(bG == 0)
	goto ag
ah:
	if H != 0 {
		aA = H
		T = G
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, _consts[34]))
	I = bI
	goto ai
aj:
	m.StepsLeft = b - 1
	bK = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		e = I
		f = G
		g = c
		h = p
		i = 6
		goto a
	}
	S = bK
	goto ak
al:
	bN = 18705640
	aw = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aw - S
	bO = 18705676
	bP = *(*int32)(unsafe.Add(a, _consts[36]))
	ax = bP - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = ax
	ay = ax
	az = aw
	goto am
ao:
	bR = *(*int32)(unsafe.Add(a, _consts[37]))
	J = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		e = J
		f = T
		g = c
		h = p
		i = 7
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return
au:
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bW
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2868(m, V)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		e = V
		f = U
		g = aC
		h = aD
		i = 8
		goto a
	}
	goto b
	goto b
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, c, e, d, ad int32
	var ae, aI, aJ, aK, aL, aM, aN, aO, h, aP, af, V, y, aQ, W, z int32
	var aR, ag, ah, aS, u, q, aT, ai, aU, aj, aV, aW, A, aX, ak, al int32
	var aY, am, aZ, a0, B, a1, a2, an, a3, i, a4, a5, a6, a7, a8, ao int32
	var k, ap, a9, aq, ba, C, D, bb, bc, bd, ar, as, at, be, f, r int32
	var E, bf, bg, v, bh, bi, bj, j, bk, bl, F, bm, bn, bo, X, bp int32
	var bq, br, Y, bs, bt, bu, Z, bv, G, au, aa, bw, bx, H, by, bz int32
	var bA, I, bB, av, J, w, K, bC, bD, L, aw, bE, bF, bG, s, N int32
	var O, g, bH, bI, bJ, ab, ac, P, bK, l, n, o, p, bL, bM, bN int32
	var bO, bP, bQ, x, bR, bS, bT int32
	var Q, R, S, T, ax int64
	_, _ = bq, bt
	U = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	c = l0
	e = l1
	d = l2
	ad = U
	ae = U
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	h = U
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	V = ad
	y = ae
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	u = V
	q = y
m:
	aT = m.G1
	if u != 0 {
		goto n
	}
	ai = 1
o:
	if ai != 0 {
		goto p
	}
	al = u
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	B = al
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	i = B
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	k = i
	ap = q
w:
	a9 = m.G1
	if a9 == 0 {
		goto x
	}
	C = c
	D = ap
y:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	bd = m.G1
	if bd == 0 {
		ab = e
		ac = d
		P = k
		goto e
	}
	ar = C
	as = k
	at = D
B:
	be = m.G1
	if be == 0 {
		goto C
	}
D:
	f = ar
	r = as
	E = at
b:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	v = E
F:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	j = r
H:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	F = v
J:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	X = F
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	G = f
	au = j
	aa = X
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	H = au
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	I = H
R:
	bB = m.G1
	if I != 0 {
		goto S
	}
	av = 1
T:
	if av == 0 {
		s = G
		N = e
		O = d
		g = I
		goto c
	}
	J = G
	w = I
	K = aa
d:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto U
	}
	L = base.B2i32(d == 0)
V:
	if L != 0 {
		goto W
	}
	aw = 1
X:
	if aw != 0 {
		goto Y
	}
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	s = L
	N = e
	O = d
	g = w
c:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
ac:
	ab = N
	ac = O
	P = g
e:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aD
	e = aH
	d = aE
	ad = aF
	ae = aG
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = aO
	goto i
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+100))
	V = af
	y = base.B2i32(af == 0)
	goto k
l:
	if y == 0 {
		goto ae
	}
	ah = y
af:
	aS = *(*int32)(unsafe.Add(a, _consts[38]))
	u = aS
	q = ah
	goto m
ae:
	W = *(*int32)(unsafe.Add(a, uint32(c)+96))
	z = V
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR == W {
		k = z
		ap = W
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ag != 0 {
		z = ag
		goto ag
	}
	ah = W
	goto af
n:
	ai = aT
	goto o
p:
	aU = m.G1
	aj = 0
	if base.B2i32(aU == aj)|base.B2i32(h == aj) != 0 {
		goto ah
	}
	A = u
ai:
	aX = m.G1
	if A != 0 {
		goto aj
	}
	ak = 1
ak:
	if ak == 0 {
		J = c
		w = A
		K = q
		goto d
	}
	al = A
	goto q
ah:
	m.StepsLeft = b - 1
	aV = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		l = c
		n = u
		o = q
		p = 0
		goto a
	}
	A = aV
	goto ai
aj:
	ak = aX
	goto ak
r:
	am = *(*int32)(unsafe.Add(a, _consts[33]))
	aZ = base.B2i32(am == 0)
	if am == 0 {
		G = c
		au = aZ
		aa = q
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[39]))
	B = a0
	goto s
t:
	m.StepsLeft = b - 1
	a2 = m.T0[B].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	an = 1
	a3 = m.G1
	if a3 == an {
		l = c
		n = B
		o = q
		p = an
		goto a
	}
	i = a2
	goto u
v:
	a5 = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(a5) <= 15 {
		goto al
	}
am:
	Q = *(*int64)(unsafe.Add(a, _consts[41]))
	a6 = base.B2i32(Q <= 0)
	if Q <= 0 {
		f = c
		r = i
		E = a6
		goto b
	}
	R = base.I64_extend_i32_s(i)
	S = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	a7 = base.B2i32(S < Q-R)
	if S < Q-R {
		ar = c
		as = i
		at = a7
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	T = *(*int64)(unsafe.Add(a, _consts[43]))
	a8 = base.B2i32(T == 0)
	if T == 0 {
		f = c
		r = i
		E = a8
		goto b
	}
	ao = base.B2i32(S < T-R)
	if S < T-R {
		f = c
		r = i
		E = ao
		goto b
	}
	J = c
	w = i
	K = ao
	goto d
al:
	*(*int32)(unsafe.Add(a, _consts[40])) = 16
	goto am
x:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aq == 0 {
		ab = e
		ac = d
		P = k
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	C = ba
	D = aq
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = C
		n = k
		o = D
		p = 2
		goto a
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, _consts[44]))
	v = bg
	goto F
G:
	m.StepsLeft = b - 1
	bi = m.T0[v].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = f
		n = r
		o = v
		p = 3
		goto a
	}
	j = bi
	goto H
I:
	if j == 0 {
		J = f
		w = j
		K = v
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, _consts[34]))
	F = bl
	goto J
K:
	m.StepsLeft = b - 1
	bn = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = f
		n = j
		o = F
		p = 4
		goto a
	}
	X = bn
	goto L
M:
	bq = 18705640
	br = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = br + X
	*(*int32)(unsafe.Add(a, _consts[35])) = Y
	bs = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(bs) < uint32(Y) {
		goto an
	}
ao:
	bt = 18705676
	bu = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = bu + 1
	*(*int32)(unsafe.Add(a, _consts[36])) = Z
	bv = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(Z) <= uint32(bv) {
		s = f
		N = e
		O = d
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = Z
	s = f
	N = e
	O = d
	g = j
	goto c
an:
	*(*int32)(unsafe.Add(a, _consts[45])) = Y
	goto ao
O:
	bx = *(*int32)(unsafe.Add(a, _consts[44]))
	H = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = m.T0[H].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		l = G
		n = H
		o = aa
		p = 5
		goto a
	}
	I = bz
	goto R
S:
	av = bB
	goto T
U:
	L = J
	goto V
W:
	aw = bC
	goto X
Y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
aq:
	goto Z
ap:
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		l = L
		n = w
		o = K
		p = 6
		goto a
	}
	goto aq
aa:
	m.StepsLeft = b
	return 7
ab:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(g))) = ax
	bI = *(*int32)(unsafe.Add(a, uint32(s)+96))
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+100))
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bJ
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ac
	m.StepsLeft = b
	return 0
}
func Fn3115(m *base.Module, l0 int32) int32 {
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
	dq = *(*int32)(unsafe.Add(a, _consts[47]))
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
	ds = Fn4432(m, Y, 8, Z)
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
	bz = 17962144
aL:
	ab = n + 16
	ac = bz
	goto aw
aK:
	bz = 17962032
	goto aL
ax:
	m.StepsLeft = b - 1
	dy = Fn7419(m, ab, ac, e)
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
	Fn3962(m, aE, 16964819, 0)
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
	dV = Fn8557(m, dU)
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
	Fn8583(m, 16845135, 2, cb)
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
	et = Fn8745(m, aQ, aj, ak, aW, aX, aX, aX, ak)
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
	a3 = 16781379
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
	e3 = Fn8731(m, an, ap, a6, a6)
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
	e8 = Fn7916(m, ap)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[48])))
	a7 = P
	a8 = e7
	goto o
bo:
	m.StepsLeft = b - 1
	Fn4009(m, an, a3, a9, i)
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
	fs = Fn4744(m, o, Q, ar)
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
	fw = *(*int32)(unsafe.Add(a, _consts[49]))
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
		R = 18731348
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
	cF = 18732892
bC:
	R = cF
	goto c
bA:
	R = 18731344
	goto c
bz:
	R = 18731340
	goto c
bB:
	cF = 18731276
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
	Fn3962(m, au, 16957488, l)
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
	Fn3962(m, bk, 16966976, bl)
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
func Fn3300(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = 18731348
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
	ab = 18732892
F:
	r = ab
	goto a
D:
	r = 18731344
	goto a
C:
	r = 18731340
	goto a
E:
	ab = 18731276
	goto F
n:
	ad = 0
	m.StepsLeft = b - 1
	a8 = Fn3221(m, v, c, ad)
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
	Fn3962(m, R, 16957968, S)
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
func Fn3324(m *base.Module) int32 {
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
	bI = *(*int32)(unsafe.Add(a, _consts[50]))
	B = bI
	C = aG
	goto p
q:
	if B == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, _consts[51]))
	if bK == 0 {
		aB = B
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aH
	D = aH
	goto r
w:
	aB = 18715472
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
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	if aM != 0 {
		goto an
	}
	aN = 18715472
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
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	aY = *(*int32)(unsafe.Add(a, _consts[53]))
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
		x = 18731348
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
	aV = 18732892
ax:
	x = aV
	goto d
av:
	x = 18731344
	goto d
au:
	x = 18731340
	goto d
aw:
	aV = 18731276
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
		cx = *(*int32)(unsafe.Add(a, _consts[54]))
		z = cx
		L = a3
		goto aE
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if a4 != 0 {
		goto aZ
	}
	a5 = 18715472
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
	cA = Fn7908(m, 16911651, 13)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aj
	goto a4
aJ:
	m.StepsLeft = b - 1
	cE = Fn8456(m, p, l)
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
	if P == 17959036 {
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
	Fn3988(m, N, 17959036)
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
	Fn3989(m, e, 16778417)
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
	c6 = Fn8834(m, d, c)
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
	da = Fn8834(m, d, c)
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
	de = Fn8834(m, d, c)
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
	di = Fn8834(m, d, n)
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
	do = Fn8834(m, ac, aA)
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
func Fn3876(m *base.Module, l0 int32) int32 {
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
	b7 = base.B2i32(T == 17960212)
	if T == 17960212 {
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
	Fn3988(m, ab, 17960212)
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
	cA = Fn8606(m, ai, aN, aO, aP, 10, bl)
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
	Fn4005(m, c, 16798824)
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
	d2 = Fn3269(m, c)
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
	d3 = Fn6084(m, c)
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
	Fn4005(m, c, 16798824)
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
	dn = Fn6063(m, c, bz, 16798824, 3505)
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
	dE = Fn8594(m, p, 43, bE, S)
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
	Fn3962(m, ay, 16844592, 0)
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
	Fn3989(m, Y, 16844624)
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
func Fn4036(m *base.Module, l0 int32, l1 int32) int32 {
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
	bh = Fn6039(m, c, d)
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
	bm = base.B2i32(E == 17960816)
	if E == 17960816 {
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
	Fn3988(m, u, 17960816)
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
	if U == 17960816 {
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
	Fn3988(m, H, 17960816)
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
	Fn4436(m, c, I)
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
	Fn4436(m, c, o)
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
	Fn4436(m, c, X)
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
	Fn3989(m, c, 16857890)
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
	Fn3989(m, A, 16857890)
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
	bS = *(*int32)(unsafe.Add(a, _consts[49]))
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
		T = 18731348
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
	aQ = 18732892
ax:
	T = aQ
	goto b
av:
	T = 18731344
	goto b
au:
	T = 18731340
	goto b
aw:
	aQ = 18731276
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
	Fn3962(m, as, 16994340, C)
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
func Fn4139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	be = *(*int32)(unsafe.Add(a, _consts[55]))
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
	bh = Fn7908(m, 16808711, 15)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = W
	goto ar
n:
	bl = *(*int32)(unsafe.Add(a, _consts[56]))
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
	bo = Fn7908(m, 16902047, 8)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = X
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
	Fn3965(m, B, 3)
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
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	O = bA
	goto J
K:
	m.StepsLeft = b - 1
	Fn3962(m, O, 16793047, 0)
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
	bJ = Fn8655(m, Q, g, R)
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
	bO = Fn8655(m, S, j, I)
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
	bU = *(*int32)(unsafe.Add(a, _consts[49]))
	T = bU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3962(m, T, 16896018, 0)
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
	Fn8570(m, aj, aR, -1)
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
func Fn4497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	Fn4481(m, A, c)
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
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	Fn4481(m, U, f)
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
func Fn4614(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7533(m, c)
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
	ap = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	ar = *(*int32)(unsafe.Add(a, _consts[60]))
	bK = base.B2i32(ar == 0)
	if ar == 0 {
		aw = bK
		Y = A
		ax = W
		goto I
	}
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, _consts[61]))
	as = bM + 616
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if bN != 0 {
		at = as
		goto ap
	}
	goto an
ao:
	bO = *(*int32)(unsafe.Add(a, _consts[61]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+32)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+328)))
	au = bQ
	goto aq
F:
	m.StepsLeft = b - 1
	Fn4072(m, c)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	aH = *(*int32)(unsafe.Add(a, _consts[61]))
	aI = *(*int32)(unsafe.Add(a, _consts[58]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn9054(m, ad, I, F)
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
	cJ = Fn7444(m, N, L, 0)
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
	cM = *(*int32)(unsafe.Add(a, _consts[58]))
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
	O = *(*int32)(unsafe.Add(a, _consts[61]))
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
	cT = *(*int32)(unsafe.Add(a, _consts[62]))
	af = cT
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3962(m, af, 16821318, 0)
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
func Fn4761(m *base.Module, l0 int32) int32 {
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
	Fn7533(m, b)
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
	bT = *(*int32)(unsafe.Add(a, _consts[63]))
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
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 17962032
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
	co = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	cj = Fn4429(m, E, s, K, aM, L, ah)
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
	Fn4430(m, i)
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
	cG = Fn7419(m, g, 17962032, F)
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
	Fn4703(m, b, 2598, f)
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
	Fn4584(m, cN)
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
	cT = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn4072(m, b)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
	am = c0
	goto R
S:
	m.StepsLeft = c - 1
	Fn3962(m, am, 16841134, 0)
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
func Fn4794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bz, bA, bB, bC, bD, p, bE, bF, bG, bH, bI, bJ, bK, E, t int32
	var e, aF, q, aG, f, bL, bM, bN, bO, bP, bQ, bR, g, bS, bT, L int32
	var r, F, bU, N, bV, bW, O, bX, aH, bY, bZ, G, b0, b1, aI, an int32
	var aJ, b2, b3, aK, aL, b4, aM, b5, aN, ao, aO, b6, aP, b7, b8, ap int32
	var aQ, b9, aR, ca, cb, P, aS, aT, cc, aU, Q, R, S, cd, T, ce int32
	var cf, cg, ch, ci, u, cj, ck, cl, cm, cn, co, U, aq, ar, as, at int32
	var aV, cp, cq, cr, cs, ct, cu, cv, aW, cw, cx, au, cy, aX, cz, cA int32
	var aY, cB, cC, cD, cE, cF, cG, cH, v, cI, cJ, cK, aZ, a0, cL, av int32
	var cM, V, aw, ax, cN, a1, cO, cP, ay, az, d, cQ, a2, W, cR, H int32
	var cS, a3, X, w, Y, cT, Z, cU, cV, cW, cX, cY, x, cZ, c0, c1 int32
	var c2, c3, c4, y, aa, ab, a4, a5, a6, c5, c6, c7, c8, c9, da, db int32
	var aA, dc, dd, ac, a7, a8, de, df, dg, ad, I, aB, dh, a9, ba, di int32
	var dj, h, dk, dl, bb, z, aC, ae, aD, dm, bc, bd, be, bf, dn, bg int32
	var bh, bi, bj, bk, do, bl, dp, dq, bm, bn, bo, bp, bq, dr, ds, dt int32
	var du, dv, dw, A, dx, dy, dz, br, dA, c, dB, af, dC, dD, bs, ag int32
	var ah, dE, dF, dG, dH, dI, B, C, dJ, ai, dK, bt, J, dL, dM, dN int32
	var dO, dP, dQ, K, aj, ak, al, am, dR, bu, bv, bw, bx, by, dS, dT int32
	var aE, dU, dV, dW, i, j, k, l, n, o, dX, dY, dZ, d0, d1, d2 int32
	var s, d3, d4, d5 int32
	_ = dF
	D = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	E = l0
	t = l1
	e = l2
	aF = D
	q = D
	aG = D
	f = D
j:
	bL = m.G1
	if bL == 2 {
		goto k
	}
	g = D
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	r = aF
	F = aG
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	N = E
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	O = N
r:
	bX = m.G1
	aH = 0
	if base.B2i32(bX == aH)|base.B2i32(g == aH) != 0 {
		goto s
	}
	G = O
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	aL = G
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	Q = aL
	R = t
	S = F
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	av = Q
z:
	cM = m.G1
	if cM == 0 {
		K = av
		aj = R
		ak = q
		al = S
		am = f
		goto b
	}
	V = av
	aw = R
	ax = S
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	ay = V
	az = aw
	d = ax
d:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	X = ay
	w = az
	Y = q
F:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	c = X
H:
	dB = m.G1
	if dB == 0 {
		goto I
	}
	af = Y
J:
	dC = m.G1
	if dC == 0 {
		goto K
	}
	ag = af
	ah = f
L:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
P:
	B = ag
	C = ah
Q:
	dJ = m.G1
	if dJ == 0 {
		goto R
	}
	J = w
S:
	dL = m.G1
	if dL == 0 {
		goto T
	}
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	dO = m.G1
	if dO == 0 {
		K = c
		aj = J
		ak = B
		al = d
		am = C
		goto b
	}
X:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	K = c
	aj = J
	ak = B
	al = d
	am = C
b:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	bu = K
	bv = aj
	bw = ak
	bx = al
	by = am
ab:
	dS = m.G1
	if dS == 0 {
		goto ac
	}
	aE = bu
ad:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
af:
	dW = m.G1
	if dW == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 28
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = bE
	t = bK
	e = bF
	aF = bG
	q = bH
	aG = bI
	f = bJ
	goto j
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = o
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 28
	m.StepsLeft = b
	return 0
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g = bR
	goto l
m:
	bT = m.G0
	L = bT - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	r = L
	F = base.B2i32(2 <= uint32(E))
	goto n
o:
	if F != 0 {
		V = E
		aw = t
		ax = F
		goto A
	}
	N = base.B2i32(E == 0)
	goto p
q:
	if N != 0 {
		aL = N
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	O = bW
	goto r
s:
	m.StepsLeft = b - 1
	bY = Fn6063(m, O, 8, 16857204, 3409)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = O
		j = t
		k = q
		l = F
		n = f
		o = 0
		goto a
	}
	G = bY
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	b1 = m.G0
	aI = 16
	an = b1 - aI
	m.G0 = an
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aJ
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	b3 = Fn8557(m, b2)
	a = m.M
	b = m.StepsLeft
	m.G0 = an + aI
	aK = base.B2i32(b3 != 0)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aK
	ay = G
	az = aK
	d = base.B2i32(G == 0)
	goto d
w:
	aM = 1
	b5 = m.G0
	aN = 16
	ao = b5 - aN
	m.G0 = ao
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aO
	b6 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	aP = Fn8557(m, b6)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + aN
	b7 = base.B2i32(aP != 0)
	if aP != 0 {
		ay = b7
		az = t
		d = aM
		goto d
	}
	b8 = m.G0
	ap = b8 - 16
	m.G0 = ap
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aQ
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn8574(m, b9)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto ah
	}
	P = 0
ai:
	m.G0 = ap + 16
	aS = 0
	aT = base.B2i32(P&1 == aS)
	if aT == aS {
		goto aj
	}
	m.StepsLeft = b - 1
	cc = Fn7914(m, P)
	a = m.M
	b = m.StepsLeft
	aU = cc
ak:
	Q = aU
	R = aT
	S = aM
	goto x
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+32)))
	P = cb
	goto ai
aj:
	aU = P<<8 | 14
	goto ak
y:
	T = 0
	ce = m.G1
	if ce == 2 {
		goto al
	}
	U = e
	aq = Q
	ar = T
	as = T
	at = 2599
	aV = T
am:
	cp = m.G1
	if cp == 2 {
		goto an
	}
	aW = T
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	au = aV
aq:
	cy = m.G1
	aX = 0
	if base.B2i32(cy == aX)|base.B2i32(aW == aX) != 0 {
		goto ar
	}
	aY = U
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = 1
	cL = m.G1
	if cL == a0 {
		i = Q
		j = R
		k = q
		l = S
		n = f
		o = a0
		goto a
	}
	av = aZ
	goto z
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 24
	ci = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	co = *(*int32)(unsafe.Add(a, uint32(u)+20))
	U = cj
	aq = ck
	ar = cl
	as = cm
	at = cn
	aV = co
	goto am
au:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = au
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	aZ = 0
	goto e
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aW = cv
	goto ao
ap:
	m.StepsLeft = b - 1
	cx = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	au = cx
	goto aq
ar:
	m.StepsLeft = b - 1
	cz = Fn3812(m, U, aq, ar, as, at, au)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto au
	}
	aY = cz
	goto as
at:
	aZ = aY
	goto e
B:
	a1 = 1
	m.StepsLeft = b - 1
	Fn8570(m, V, 0, a1)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a1 {
		i = V
		j = aw
		k = q
		l = ax
		n = f
		o = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2&32768 == 0 {
		goto av
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cR = base.B2i32(W < 0)
	if W < 0 {
		bu = cR
		bv = W
		bw = q
		bx = d
		by = f
		goto ab
	}
	H = W
aw:
	cS = *(*int32)(unsafe.Add(a, _consts[47]))
	if 4 < uint32(H) {
		goto f
	}
	if uint32(H) <= 2 {
		goto f
	}
	a3 = H<<3 + 20
ax:
	X = a3
	w = H
	Y = cS
	goto F
av:
	H = int32(uint32(a2)>>16) & 15
	goto aw
f:
	a3 = 40
	goto ax
G:
	Z = 0
	cU = m.G1
	if cU == 2 {
		goto ay
	}
	y = Y
	aa = 8
	ab = X
	a4 = Z
	a5 = Z
	a6 = Z
az:
	c5 = m.G1
	if c5 == 2 {
		goto aA
	}
	aA = Z
aB:
	dc = m.G1
	if dc == 0 {
		goto aC
	}
	ad = a4
	I = a5
	aB = a6
aD:
	dh = m.G1
	a9 = 0
	if base.B2i32(dh == a9)|base.B2i32(aA == a9) != 0 {
		goto aE
	}
	h = ab
aF:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto aG
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if h&3 != 0 {
		aC = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z&31 != 26 {
		aC = z
		goto c
	}
	if z&127002 == 53274 {
		aC = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z & -131078
	bd = z
	be = bb
	bf = I
aH:
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	bg = bd
	bh = be
	bi = bf
	bj = base.B2i32(dn&64 == 0)
aI:
	if bj != 0 {
		goto aJ
	}
	bk = 1
aK:
	if bk != 0 {
		goto aL
	}
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		i = X
		j = w
		k = Y
		l = d
		n = f
		o = 3
		goto a
	}
	c = br
	goto H
ay:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = cZ
	aa = c4
	ab = c0
	a4 = c1
	a5 = c2
	a6 = c3
	goto az
h:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bq
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aB
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	br = 0
	goto g
aA:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aA = db
	goto aB
aC:
	dd = m.G0
	ac = dd - 16
	m.G0 = ac
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = a7
	a8 = 12
	de = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	df = *(*int32)(unsafe.Add(a, uint32(de+a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+328)))
	ad = ac
	I = dg
	aB = ac + a8
	goto aD
aE:
	ba = 1
	m.StepsLeft = b - 1
	di = Fn4429(m, I, y, aa, ba, ab, aB)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == ba {
		bm = y
		bn = aa
		bo = ab
		bp = I
		bq = 0
		goto h
	}
	h = di
	goto aF
aG:
	bg = y
	bh = aa
	bi = I
	bj = y
	goto aI
c:
	ae = int32(uint32(bb-12) >> 2)
	aD = 127
	dm = base.B2i32(uint32(ae) < uint32(aD))
	if uint32(ae) < uint32(aD) {
		goto aO
	}
	bc = aD
aP:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bc<<19 | 1610612736
	bd = aC
	be = ae
	bf = dm
	goto aH
aO:
	bc = ae
	goto aP
aJ:
	bk = dk
	goto aK
aL:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aA == 1) != 0 {
		goto aQ
	}
aR:
	goto aM
aQ:
	m.StepsLeft = b - 1
	Fn4430(m, h)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dp = m.G1
	if dp == bl {
		bm = bg
		bn = bh
		bo = h
		bp = bi
		bq = bl
		goto h
	}
	goto aR
aN:
	m.G0 = ad + 16
	br = h
	goto g
I:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	af = base.B2i32(uint32(w) < 5)
	goto J
K:
	if af != 0 {
		B = af
		C = f
		goto Q
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD&16777216 != 0 {
		goto aS
	}
	bs = 17962144
aT:
	ag = c + 16
	ah = bs
	goto L
aS:
	bs = 17962032
	goto aT
M:
	m.StepsLeft = b - 1
	dF = Fn7419(m, ag, ah, w)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = c
		j = w
		k = ag
		l = d
		n = ah
		o = 4
		goto a
	}
	goto N
O:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dI | 32768
	goto P
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai&32768 == 0 {
		goto aU
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bt = dK
aV:
	if bt == 0 {
		K = c
		aj = ai
		ak = B
		al = d
		am = C
		goto b
	}
	J = ai
	goto S
aU:
	bt = int32(uint32(ai)>>16) & 15
	goto aV
T:
	if d != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	goto U
V:
	m.StepsLeft = b - 1
	Fn4703(m, e, 2729, r)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = c
		j = J
		k = B
		l = d
		n = C
		o = 5
		goto a
	}
	goto W
Y:
	m.StepsLeft = b - 1
	Fn4703(m, e, 2730, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = c
		j = J
		k = B
		l = d
		n = C
		o = 6
		goto a
	}
	goto Z
aa:
	m.G0 = r + 16
	m.StepsLeft = b
	return K
ac:
	dT = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = dT
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3962(m, aE, 16964819, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		i = aE
		j = bv
		k = bw
		l = bx
		n = by
		o = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bU, bV, bW, bX, bY, e, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var r, ar, G, a0, as, a1, at, au, av, b8, b9, ca, cb, cc, cd, ce int32
	var l, cf, cg, a2, R, c, ch, ci, a3, h, d, a4, a5, s, H, t int32
	var cj, a6, n, S, ck, a7, a8, a9, aw, I, cl, ba, bb, cm, cn, co int32
	var cp, cq, T, cr, cs, ct, cu, U, ax, ay, bc, cv, cw, cx, cy, cz int32
	var cA, cB, bd, cC, cD, az, cE, be, aA, cF, cG, bf, cH, cI, cJ, cK int32
	var cL, cM, cN, V, cO, cP, cQ, bg, cR, W, cS, cT, X, cU, aB, cV int32
	var cW, cX, cY, cZ, aC, c0, c1, c2, f, bh, aD, c3, c4, c5, c6, c7 int32
	var c8, c9, aE, da, db, bi, bj, dc, aF, aG, dd, bk, aH, de, df, o int32
	var dg, aI, dh, di, dj, dk, bl, dl, bm, bn, dm, bo, bp, bq, dn, do int32
	var dp, dq, dr, ds, aJ, dt, du, dv, aK, br, dw, bs, i, bt, dx, bu int32
	var dy, Y, Z, dz, dA, bv, dB, bw, dC, bx, by, bz, aa, p, j, J int32
	var dD, bA, dE, dF, dG, bB, ab, dH, bC, bD, dI, dJ, aL, q, ac, dK int32
	var aM, ad, ae, dL, aN, dM, u, v, w, K, dN, dO, dP, af, dQ, dR int32
	var bE, ag, L, N, ah, dS, bF, dT, ai, aj, ak, al, am, dU, dV, bG int32
	var an, O, P, Q, x, dW, ao, dX, dY, dZ, bH, aO, aP, aQ, aR, aS int32
	var d0, bI, aT, bJ, bK, d1, bL, bM, bN, bO, bP, bQ, bR, d2, d3, d4 int32
	var aU, aV, d5, d6, d7, d8, d9, ea, ap, eb, ec, ed, ee, aW, aX, aY int32
	var aZ, ef, eg, eh, ei, ej, ek, el, em, bS, bT, en, eo, ep, eq, er int32
	var es, et, eu, ev, aq, ew, ex, ey, ez, eA, y, z, A, B, C, D int32
	var E, F, eB, eC, eD, eE, eF, eG, g, eH, eI, eJ int32
	_ = en
	k = 0
	bU = m.G1
	if bU == 2 {
		goto m
	}
	r = l0
	ar = l1
	G = l2
	a0 = k
	as = k
	a1 = k
	at = k
	au = k
	av = k
n:
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	l = k
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	R = a0
	c = a1
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	a3 = R
t:
	h = r
	d = ar
	a4 = a3
	a5 = as
	s = at
	H = au
	t = av
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto v
	}
	n = a4
	S = a5
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	I = S
y:
	cl = m.G1
	ba = 0
	if base.B2i32(cl == ba)|base.B2i32(l == ba) != 0 {
		goto z
	}
	W = n
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	X = W
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	bs = X
E:
	i = bs
	bt = I
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	Y = bt
	Z = H
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	aa = Y
	p = s
	j = Z
	J = t
J:
	dD = m.G1
	if J != 0 {
		goto K
	}
	bA = 1
L:
	if bA != 0 {
		goto M
	}
	ab = aa
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	q = i
	ac = ab
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	ad = ac
	ae = J
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	u = ad
	v = p
	w = j
	K = ae
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(l == 3) != 0 {
		goto U
	}
	af = q
V:
	dQ = m.G1
	if dQ == 0 {
		goto W
	}
	bE = af
	ag = u
	L = v
	N = w
	ah = K
X:
	dS = m.G1
	if dS == 0 {
		goto Y
	}
	ai = bE
	aj = ag
	ak = L
	al = N
	am = ah
b:
	dU = m.G1
	if dU != 0 {
		goto Z
	}
	dV = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV
	bG = 2
aa:
	an = aj
	O = ak
	P = al
	Q = am
	x = bG
c:
	dW = m.G1
	if dW != 0 {
		goto ab
	}
	ao = c + 4
ac:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 4) != 0 {
		goto ad
	}
	bH = x
ae:
	aO = bH
	aP = ao
	aQ = O
	aR = P
	aS = Q
af:
	d0 = m.G1
	if d0 == 0 {
		goto ag
	}
	bJ = h
	bK = d
ah:
	d1 = m.G1
	if d1 == 0 {
		goto d
	}
	bL = bJ
	bM = bK
	bN = aO
	bO = aP
	bP = aQ
	bQ = aR
	bR = aS
ai:
	d2 = m.G1
	if d2 == 0 {
		goto aj
	}
	aU = bL
	aV = bM
ak:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(l == 5) != 0 {
		goto al
	}
d:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 36
	bY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bZ
	ar = b7
	G = b0
	a0 = b1
	as = b2
	a1 = b3
	at = b4
	au = b5
	av = b6
	goto n
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = F
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 36
	m.StepsLeft = b
	return 0
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	l = ce
	goto p
q:
	cg = m.G0
	a2 = cg - 16
	m.G0 = a2
	R = base.B2i32(r == 0)
	c = a2
	goto r
s:
	if R != 0 {
		bL = r
		bM = ar
		bN = R
		bO = as
		bP = at
		bQ = au
		bR = av
		goto ai
	}
	ci = base.B2i32(r <= 0)
	if r <= 0 {
		goto d
	}
	a3 = ci
	goto t
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	n = a6
	S = base.B2i32(a6 == 0)
	goto w
x:
	if S != 0 {
		aw = S
		goto g
	}
	a7 = n & 3
	if a7 != 0 {
		aw = a7
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = base.B2i32(a8&31 == 5)
	if a8&31 == 5 {
		i = n
		bt = a9
		goto F
	}
	aw = a9
g:
	I = aw
	goto y
z:
	bb = 0
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = 2806
	ax = n
	ay = G
	bc = bb
ao:
	cv = m.G1
	if cv == 2 {
		goto ap
	}
	bd = bb
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	az = bc
as:
	cE = m.G1
	be = 0
	if base.B2i32(cE == be)|base.B2i32(bd == be) != 0 {
		goto at
	}
	bf = U
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		y = h
		z = d
		A = n
		B = I
		C = s
		D = H
		E = t
		F = 0
		goto a
	}
	W = bg
	goto A
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cr
	ax = cs
	ay = ct
	bc = cu
	goto ao
aw:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aA
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	bg = 0
	goto h
ap:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bd = cB
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn4122(m)
	a = m.M
	b = m.StepsLeft
	az = cD
	goto as
at:
	aA = 0
	m.StepsLeft = b - 1
	cF = Fn8096(m, U, ax, aA, ay, aA, az)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aw
	}
	bf = cF
	goto au
av:
	bg = bf
	goto h
B:
	if W != 0 {
		aO = W
		aP = I
		aQ = s
		aR = H
		aS = t
		goto af
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	X = cT
	goto C
D:
	aB = 0
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	f = X
	bh = aB
	aD = aB
ay:
	c3 = m.G1
	if c3 == 2 {
		goto az
	}
	aE = aB
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	aG = bh
aC:
	dd = m.G1
	bk = 0
	if base.B2i32(dd == bk)|base.B2i32(aE == bk) != 0 {
		goto aD
	}
	o = aG
aE:
	dg = m.G1
	if dg != 0 {
		goto aF
	}
	aI = base.B2i32(o == 0)
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
aI:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aE == 1) != 0 {
		goto aJ
	}
	bm = o
aK:
	bn = bm
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = 1
	dw = m.G1
	if dw == br {
		y = h
		z = d
		A = X
		B = I
		C = s
		D = H
		E = t
		F = br
		goto a
	}
	bs = aK
	goto E
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	f = c0
	bh = c2
	aD = c1
	goto ay
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bq
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bp
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	aK = 0
	goto e
az:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto aA
aB:
	db = base.B2i32(f == 0)
	if f == 0 {
		aF = db
		goto f
	}
	bi = f & 3
	if bi != 0 {
		aF = bi
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = base.B2i32(bj&31 != 5)
	if bj&31 != 5 {
		aF = dc
		goto f
	}
	aK = f
	goto e
f:
	aG = aF
	goto aC
aD:
	aH = 0
	m.StepsLeft = b - 1
	de = Fn8594(m, f, 3473, aH, aH)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bo = aG
		bp = aD
		bq = aH
		goto i
	}
	o = de
	goto aE
aF:
	aI = aD
	goto aG
aH:
	if aI != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if di&31 == 5 {
		bn = o
		goto aL
	}
j:
	goto aI
aJ:
	m.StepsLeft = b - 1
	dk = Fn6041(m, f)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dl = m.G1
	if dl == bl {
		bo = o
		bp = aI
		bq = bl
		goto i
	}
	bm = dk
	goto aK
aM:
	aK = bn
	goto e
G:
	bu = i + 12
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	Y = dy
	Z = bu
	goto H
I:
	if Y == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bv = i + 16
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw&8192 != 0 {
		goto aO
	}
	bx = bv
aP:
	by = 127
	bz = int32(uint32(bw)>>22) & by
	aa = bz
	p = bx
	j = dB
	J = base.B2i32(bz != by)
	goto J
aN:
	dA = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	an = Y
	O = s
	P = Z
	Q = t
	x = 1
	goto c
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = dC
	goto aP
K:
	bA = dD
	goto L
M:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 2) != 0 {
		goto aQ
	}
	bB = aa
aR:
	ab = bB
	goto N
aQ:
	m.StepsLeft = b - 1
	dF = Fn3537(m, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		y = h
		z = d
		A = i
		B = aa
		C = p
		D = j
		E = J
		F = 2
		goto a
	}
	bB = dF
	goto aR
O:
	bC = 0
	if ab < bC {
		aL = bC
		goto k
	}
	bD = ab & 16777215
	dI = *(*int32)(unsafe.Add(a, _consts[66]))
	if dI <= bD {
		aL = 0
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[67])))
	aL = dJ
k:
	q = aL
	ac = base.B2i32(j == 0)
	goto P
Q:
	if ac != 0 {
		ai = q
		aj = ac
		ak = p
		al = j
		am = J
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	ad = aM
	ae = base.B2i32(aM == 1)
	goto R
S:
	if ae != 0 {
		bE = q
		ag = ad
		L = p
		N = j
		ah = ae
		goto X
	}
	aN = j - 1
	dM = base.I32_rem_s(aN, ad)
	u = p + (aN - dM)
	v = c + 12
	w = p + j
	K = aN
	goto T
U:
	m.StepsLeft = b - 1
	dO = Fn3579(m, u, w, v, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		y = h
		z = d
		A = q
		B = u
		C = v
		D = w
		E = K
		F = 3
		goto a
	}
	af = dO
	goto V
W:
	dR = base.B2i32(af != 10)
	if af != 10 {
		ai = dR
		aj = u
		ak = v
		al = w
		am = K
		goto b
	}
	an = u
	O = v
	P = w
	Q = K
	x = 1
	goto c
Y:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L+N-1))))
	dT = base.B2i32(bF != 10)
	if bF != 10 {
		ai = dT
		aj = ag
		ak = L
		al = N
		am = ah
		goto b
	}
	an = ag
	O = L
	P = N
	Q = ah
	x = 1
	goto c
Z:
	bG = ai
	goto aa
ab:
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	dY = Fn5049(m, G, x, ao)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		y = h
		z = d
		A = x
		B = ao
		C = O
		D = P
		E = Q
		F = 4
		goto a
	}
	bH = dY
	goto ae
ag:
	bI = d + 4
	aT = h - 1
	if aT != 0 {
		h = aT
		d = bI
		a4 = aO
		a5 = aP
		s = aQ
		H = aR
		t = aS
		goto u
	}
	bJ = aT
	bK = bI
	goto ah
aj:
	d3 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[68]))
	aU = d4
	aV = c + 4
	goto ak
al:
	d6 = m.G1
	if d6 == 2 {
		goto aS
	}
	aW = G
	aX = aU
	aY = 1
	aZ = aV
aT:
	ef = m.G1
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	bS = 0
aV:
	if base.B2i32(ef == 0)|base.B2i32(bS == 0) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ez = m.G1
	if ez == 1 {
		y = aU
		z = aV
		A = bN
		B = bO
		C = bP
		D = bQ
		E = bR
		F = 5
		goto a
	}
	goto d
aS:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	ec = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aW = eb
	aX = ec
	aY = ed
	aZ = ee
	goto aT
aY:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aZ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto l
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bS = em
	goto aV
aW:
	bT = 1
	m.StepsLeft = b - 1
	en = Fn8618(m, aW, aX, aY, aZ, bT)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == bT {
		goto aY
	}
	goto aX
am:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn5066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b5 = Fn6063(m, k, 5, 16860276, 3377)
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
	ca = Fn7583(m, I, u)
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
	Fn3962(m, K, 16867534, 0)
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
	Fn3962(m, aj, 16831703, 0)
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
	cy = Fn8061(m, 2810, P, -1, 0, 4)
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
	aT = *(*int32)(unsafe.Add(a, _consts[69]))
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
	R = *(*int32)(unsafe.Add(a, _consts[70]))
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
	cF = Fn9655(m, c, 3, 0)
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
	cJ = 18697576
	o = *(*int32)(unsafe.Add(a, _consts[70]))
	if aZ == o {
		goto aW
	}
	a0 = o
aX:
	*(*int32)(unsafe.Add(a, _consts[70])) = a0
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
	aY = *(*int32)(unsafe.Add(a, _consts[69]))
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
	S = *(*int32)(unsafe.Add(a, _consts[69]))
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
	c3 = *(*int32)(unsafe.Add(a, _consts[61]))
	aq = base.B2i32(c3 == 0)
	U = a7
	goto a3
a4:
	if aq != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a8 == 0 {
		goto a9
	}
	x = a8
ba:
	if x == 0 {
		V = x
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	c8 = Fn4417(m, V)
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
	Fn4546(m, at, y, y, y, bc, y)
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
	do = Fn8061(m, 2810, W, -1, 0, bf)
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
	dr = *(*int32)(unsafe.Add(a, _consts[69]))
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
	X = *(*int32)(unsafe.Add(a, _consts[70]))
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
	du = Fn9655(m, d, 3, 0)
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
	dy = 18697576
	p = *(*int32)(unsafe.Add(a, _consts[70]))
	if bi == p {
		goto bf
	}
	bj = p
bg:
	*(*int32)(unsafe.Add(a, _consts[70])) = bj
	dz = base.B2i32(uint32(p) < uint32(d))
	if uint32(p) < uint32(d) {
		bi = p
		goto be
	}
	bk = dz
	bl = p
	goto aa
bc:
	bh = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn3982(m, 16953263, e)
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
	Fn3982(m, 16953263, ac)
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
	ae = 16846076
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
	d0 = Fn4068(m, ae, aA, aB)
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
	Fn4091(m, aD)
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
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cm = Fn6065(m, v, 8, 16857204, 3409)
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
	cV = Fn6065(m, w, 8, 16857204, 3409)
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
	df = Fn5041(m, T, g, e, f)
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
	be = Fn8557(m, dk)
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
	dm = Fn4117(m, 371, 2, 0)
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
	dp = Fn6616(m)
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
	dH = Fn5000(m, K, K)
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
	dW = Fn6617(m)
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
	ee = Fn5000(m, L, L)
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
	Fn9656(m, 0)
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
	Fn4436(m, u, c)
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
	eC = Fn8557(m, eB)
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
	at = 371
	au = u
	av = 2967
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
	eZ = Fn4118(m, ax, at, au, av, Y)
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
	Fn8570(m, aB, aD, aC)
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
func Fn5104(m *base.Module, l0 int32) int32 {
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
	bU = Fn8557(m, bT)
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
	aQ = Fn8574(m, bX)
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
	b0 = Fn7914(m, B)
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
	cl = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	ab = cl
	goto aD
aE:
	m.StepsLeft = b - 1
	cn = Fn3812(m, D, X, Y, Z, aa, ab)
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
	Fn7533(m, c)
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
	Fn4985(m, d)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[71]))
	G = c2
	goto aP
aQ:
	if G != 0 {
		I = G
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[72]))
	if !(0 <= an) {
		ap = an
		H = 0
		goto aR
	}
	ba = an & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[66]))
	if ba < c4 {
		goto aY
	}
	ao = 0
aZ:
	*(*int32)(unsafe.Add(a, _consts[71])) = ao
	ar = ao
	goto d
aY:
	c5 = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[67])))
	ao = c5
	goto aZ
aS:
	m.StepsLeft = b - 1
	c7 = Fn3583(m)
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
	da = *(*int32)(unsafe.Add(a, _consts[66]))
	if da <= bc {
		I = 0
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc<<4)+uint32(_consts[67])))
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
	dp = Fn5225(m, d, l)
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
	du = Fn8746(m, K)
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
	dx = Fn5225(m, d, l)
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
	Fn4072(m, c)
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
	dF = *(*int32)(unsafe.Add(a, _consts[73]))
	N = dF
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3962(m, N, 16848051, 0)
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
	Fn8056(m, aB)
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
	ee = *(*int32)(unsafe.Add(a, _consts[73]))
	R = ee
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3962(m, R, 17962768, 0)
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
	Fn8056(m, aJ)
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
	eN = *(*int32)(unsafe.Add(a, _consts[73]))
	aL = eN
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3962(m, aL, 17962768, 0)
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
func Fn5239(m *base.Module, l0 int32) int32 {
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
	a3 = Fn9685(m, u, t, 2, s)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = v
	d = -1
	goto a
d:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ae
	d = ae
	goto a
P:
	*(*int32)(unsafe.Add(a, _consts[69])) = ac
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
	a9 = Fn9679(m, j, w)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = x
	d = -1
	goto a
S:
	ai = ah
	goto T
G:
	m.StepsLeft = c - 1
	bg = Fn9680(m, j, z)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = H
	d = -1
	goto a
K:
	*(*int32)(unsafe.Add(a, _consts[69])) = 28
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
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, _consts[49]))
	ac = bI
	goto ap
aq:
	az = 0
	m.StepsLeft = b - 1
	Fn3962(m, ac, 16829442, az)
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
	cf = Fn5895(m, N, aC)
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
	Fn5294(m, A, F, x)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = cQ
	goto aM
aN:
	m.StepsLeft = b - 1
	cS = Fn3032(m, ag, P)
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
	Fn3965(m, j, 20)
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
	dk = Fn7901(m, j)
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
	do = Fn5367(m, D, C, G, S)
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
	dr = Fn3046(m, y, T)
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
	Fn3962(m, U, 16984030, 0)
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
	Fn3962(m, as, 16982460, 0)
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
func Fn5404(m *base.Module, l0 int32, l1 int32) int32 {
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
	if aj == 17963712 {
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
	Fn3988(m, p, 17963712)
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
	Fn3989(m, c, 16786742)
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
	cn = *(*int32)(unsafe.Add(a, _consts[74]))
	an = cn
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3962(m, an, 16893979, G)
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
		cG = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn3962(m, W, 16885274, 0)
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
	cL = *(*int32)(unsafe.Add(a, _consts[74]))
	Y = cL
	goto A
B:
	m.StepsLeft = b - 1
	Fn3962(m, Y, 16784922, k)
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
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = cR
	goto I
J:
	m.StepsLeft = b - 1
	Fn3962(m, Z, 16888684, 0)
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
	cW = *(*int32)(unsafe.Add(a, uint32(aI&31<<2)+uint32(_consts[75])))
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
	Fn5410(m, aJ, n, u)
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
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bv = Fn5452(m, h, c, e, X)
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
	bA = Fn5447(m, h, Y, c)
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
	aH = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bN = Fn7495(m, r)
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
	b0 = Fn7560(m, r, an, o)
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
	b3 = Fn6627(m, az)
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
func Fn5477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	be = Fn5383(m, d, I, -1, 14, U, U)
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
	bj = Fn5500(m, d, J, V, g, k, 0, L, N)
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
	bq = Fn5500(m, t, F, u, g, k, 0, G, H)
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
	Fn5501(m, t, i, Q, k, P)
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
	Fn3982(m, 16905572, b)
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
	bG = Fn5390(m, ae, i, k, 0)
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
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = Fn7433(m, o, l, B)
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
	a2 = Fn7436(m, o, l, C)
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
	a8 = Fn7433(m, h, g, E)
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
	be = Fn7436(m, h, g, F)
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
	bl = Fn7534(m, H, K, J)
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
	bs = Fn7534(m, Y, Z, X)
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
func Fn5542(m *base.Module, l0 int32, l1 int32) {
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
	bg = *(*int32)(unsafe.Add(a, _consts[76]))
	A = bg
	c = aq
	goto k
l:
	m.StepsLeft = b - 1
	bi = Fn6044(m, p, A)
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
	bn = Fn6786(m, p, C, D, f)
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
	bu = Fn7433(m, n, s, E)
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
	bA = Fn7436(m, n, s, F)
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
	bH = Fn7433(m, o, t, G)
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
	bN = Fn7436(m, o, t, H)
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
	bU = Fn7534(m, w, 17963447, K)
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
	b1 = Fn7534(m, L, N, 20)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[77]))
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
		aJ = 18731348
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
	aI = 18732892
av:
	aJ = aI
ar:
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = b9
	goto b
at:
	b8 = *(*int32)(unsafe.Add(a, _consts[78]))
	O = b8
	goto b
as:
	b7 = *(*int32)(unsafe.Add(a, _consts[79]))
	O = b7
	goto b
au:
	aI = 18731276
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
	ct = Fn6025(m, aj)
	a = m.M
	b = m.StepsLeft
	T = ct
	U = 2
	am = al
	V = al + 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cv = Fn8399(m, T, V, 4621)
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
	cA = Fn7529(m, W)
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
	Fn3962(m, P, 16993609, c)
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
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = Fn6943(m, T, ai, H, I)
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
	ck = Fn8454(m, K, am, 2)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[80]))
	N = cQ
	goto ay
az:
	m.StepsLeft = b - 1
	cS = Fn6044(m, k, N)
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
	cV = *(*int32)(unsafe.Add(a, _consts[49]))
	O = cV
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3962(m, O, 16985128, 0)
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
	aw = 16995888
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
	du = Fn5636(m, au)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = du
	aA = dv
	goto aM
aN:
	bj = 0
	m.StepsLeft = b - 1
	dx = Fn3961(m, 2, Q, av, -1, bj, aw, aA)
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
	Fn4091(m, aB)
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
	dO = Fn6046(m, x)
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
	Fn6599(m, S)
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
func Fn5859(m *base.Module, l0 int32, l1 int32) int32 {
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
	cU = *(*int32)(unsafe.Add(a, _consts[20]))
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
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	dk = Fn4429(m, Z, W, X, bg, Y, aG)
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
	Fn4430(m, r)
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
	Fn8400(m, e)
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
	gk = Fn3270(m, ad)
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
	Fn3975(m, 16882962, 0)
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
	ej = *(*int32)(unsafe.Add(a, _consts[20]))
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
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	eJ = Fn4429(m, aj, ag, ah, bM, ai, aQ)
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
	Fn4430(m, s)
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
	Fn8400(m, f)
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
	e8 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	fy = Fn4429(m, as, ap, aq, b8, ar, aZ)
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
	Fn4430(m, t)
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
	Fn8400(m, g)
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
	Fn5852(m, aw, ax)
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
	f3 = Fn8594(m, ay, 43, co, c)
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
func Fn5860(m *base.Module, l0 int32, l1 int32) int32 {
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
	cU = *(*int32)(unsafe.Add(a, _consts[20]))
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
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	dk = Fn4429(m, Z, W, X, bg, Y, aG)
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
	Fn4430(m, r)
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
	Fn8400(m, e)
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
	gk = Fn3270(m, ad)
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
	Fn3975(m, 16882962, 0)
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
	ej = *(*int32)(unsafe.Add(a, _consts[20]))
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
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	eJ = Fn4429(m, aj, ag, ah, bM, ai, aQ)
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
	Fn4430(m, s)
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
	Fn8400(m, f)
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
	e8 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	fy = Fn4429(m, as, ap, aq, b8, ar, aZ)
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
	Fn4430(m, t)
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
	Fn8400(m, g)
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
	Fn5852(m, aw, ax)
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
	f3 = Fn8594(m, ay, 45, co, c)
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
func Fn5861(m *base.Module, l0 int32, l1 int32) int32 {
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
	cU = *(*int32)(unsafe.Add(a, _consts[20]))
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
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	dk = Fn4429(m, Z, W, X, bg, Y, aG)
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
	Fn4430(m, r)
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
	Fn8400(m, e)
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
	gk = Fn3270(m, ad)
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
	Fn3975(m, 16882962, 0)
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
	ej = *(*int32)(unsafe.Add(a, _consts[20]))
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
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	eJ = Fn4429(m, aj, ag, ah, bM, ai, aQ)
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
	Fn4430(m, s)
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
	Fn8400(m, f)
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
	e8 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	fy = Fn4429(m, as, ap, aq, b8, ar, aZ)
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
	Fn4430(m, t)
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
	Fn8400(m, g)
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
	Fn5852(m, aw, ax)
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
	f3 = Fn8594(m, ay, 42, co, c)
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
func Fn6287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ar, as, at, au, av, r, aw, ax, ay, az, aA, h, x, i, y int32
	var s, aB, aC, aD, aE, aF, aG, aH, j, aI, aJ, z, aK, X, A, aL int32
	var aM, aN, aO, aP, B, aQ, aR, aS, aT, C, N, O, Y, aU, aV, aW int32
	var aX, aY, aZ, a0, Z, a1, a2, a3, P, Q, a4, aa, a5, a6, ab, a7 int32
	var a8, a9, ba, bb, bc, bd, D, be, bf, bg, ac, bh, t, bi, bj, E int32
	var bk, bl, ad, bm, c, bn, ae, af, ag, bo, ah, bp, F, R, S, bq int32
	var br, bs, T, bt, u, e, f, ai, U, bu, bv, G, bw, bx, by, bz int32
	var bA, bB, bC, V, bD, v, bE, aj, bF, H, I, bG, bH, bI, d, bJ int32
	var W, ak, al, bK, bL, bM, J, K, bN, bO, bP, g, bQ, am, an, bR int32
	var bS, k, l, n, o, p, q, bT, bU, bV, bW, bX, bY, w, bZ, b0 int32
	var b1 int32
	var ao, b2, b3, b4, b5, ap, b6, b7, aq, b8, b9 int64
	L = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	h = l0
	x = l1
	i = l2
	y = L
	s = L
d:
	aB = m.G1
	if aB == 2 {
		goto e
	}
	j = L
f:
	aI = m.G1
	if aI == 0 {
		goto g
	}
	z = x
h:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(j == X) != 0 {
		goto i
	}
	t = y
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	E = z
l:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	c = E
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	F = h
	R = i
	S = s
p:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	T = R
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	u = F
	e = c
	f = T
	ai = t
	U = S
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	G = ai
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	V = u
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	v = V
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	H = G
	I = U
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
	d = H
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	J = v
	K = e
H:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 5) != 0 {
		goto I
	}
	g = K
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = aw
	x = aA
	i = ax
	y = ay
	s = az
	goto d
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	m.StepsLeft = b
	return 0
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = aH
	goto f
g:
	if x != 0 {
		u = h
		e = x
		f = i
		ai = y
		U = s
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+156)))
	z = aJ
	goto h
i:
	A = 0
	aL = m.G1
	if aL == 2 {
		goto L
	}
	C = A
	N = A
	O = z
	Y = A
M:
	aU = m.G1
	if aU == 2 {
		goto N
	}
	Z = A
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	P = O
	Q = Y
Q:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(Z == aa) != 0 {
		goto R
	}
	ab = C
S:
	a7 = m.G1
	if a7 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		k = h
		l = z
		n = i
		o = y
		p = s
		q = 0
		goto a
	}
	t = ac
	goto j
L:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aQ
	N = aR
	O = aS
	Y = aT
	goto M
U:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Q
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ac = 0
	goto b
N:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto O
P:
	a2 = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	a3 = Fn3533(m, O)
	a = m.M
	b = m.StepsLeft
	P = a3
	Q = a2
	goto Q
R:
	m.StepsLeft = b - 1
	a5 = Fn7521(m, Q, C, N, P)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto U
	}
	ab = a5
	goto S
T:
	ac = ab
	goto b
k:
	bj = *(*int32)(unsafe.Add(a, uint32(h+204)))
	E = bj
	goto l
m:
	m.StepsLeft = b - 1
	bl = Fn5837(m, E, 101, 28)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		k = h
		l = E
		n = i
		o = t
		p = s
		q = ad
		goto a
	}
	c = bl
	goto n
o:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ao
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ao
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25856
	b2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = b3
	ae = h + 208
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = af
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = bo << 15
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah | bp&32767
	F = c + 24
	R = ah
	S = ag
	goto p
q:
	m.StepsLeft = b - 1
	br = Fn6171(m, c, t)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = F
		l = c
		n = R
		o = t
		p = S
		q = 2
		goto a
	}
	T = br
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	m.StepsLeft = b
	return c
u:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(uint32(bv)>>8)&127 - 63
	goto v
w:
	switch G {
	case 0:
	case 1:
		goto V
	default:
		v = u
		goto B
	}
	goto x
V:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bx&-32513 | 26112
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b5
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by&32767 | bz<<15
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	bB = Fn6316(m, u, e, f)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = u
		l = e
		n = f
		o = G
		p = U
		q = 3
		goto a
	}
	V = bB
	goto z
A:
	m.StepsLeft = b
	return V
C:
	aj = v + 204
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	H = bF
	I = aj
	goto D
E:
	m.StepsLeft = b - 1
	bH = Fn5837(m, H, 43, 36)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = v
		l = e
		n = f
		o = H
		p = I
		q = 4
		goto a
	}
	d = bH
	goto F
G:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ap
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = b7
	W = v + 208
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + al
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = al
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ak
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL&32767 | bK<<15
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = W
	K = bM
	goto H
I:
	m.StepsLeft = b - 1
	bO = Fn5837(m, K, 102, 36)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = J
		l = K
		n = f
		o = d
		p = I
		q = 5
		goto a
	}
	g = bO
	goto J
K:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aq
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 26112
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b9
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = am + an
	*(*int32)(unsafe.Add(a, uint32(g+32))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = am
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bR&32767 | bS<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = an
	m.StepsLeft = b
	return g
}
func Fn6305(m *base.Module, l0 int32, l1 int32) {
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
	Fn6305(m, h, H)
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
	Fn6305(m, h, I)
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
	Fn6305(m, h, ah)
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
	b9 = Fn5837(m, aK, 95, 24)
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
	cn = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cn
	co = *(*int64)(unsafe.Add(a, _consts[82]))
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
func Fn6313(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bl, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, g, Q, ay int32
	var R, C, az, bw, bx, by, bz, bA, bB, bC, h, bD, bE, aA, bF, D int32
	var e, bG, E, bH, aB, F, bI, bJ, bK, bL, bM, p, bN, bO, bP, bQ int32
	var bR, S, G, aC, T, aD, bS, bT, bU, bV, bW, bX, bY, U, bZ, aE int32
	var V, W, X, b0, aF, b1, b2, i, b3, aG, b4, b5, aH, Y, b6, aI int32
	var b7, b8, aJ, aK, aL, b9, ca, cb, cc, cd, ce, q, cf, cg, ch, aM int32
	var ci, d, cj, aN, Z, H, ck, aO, j, k, aP, cl, cm, r, aQ, cn int32
	var co, aR, cp, aS, aT, cq, aU, aa, cr, aV, cs, ct, cu, cv, cw, I int32
	var cx, cy, cz, cA, ab, ac, s, aW, cB, cC, cD, cE, cF, cG, cH, aX int32
	var cI, cJ, ad, ae, cK, aY, cL, cM, aZ, cN, cO, cP, cQ, cR, cS, cT int32
	var J, cU, cV, cW, a0, cX, af, cY, a1, ag, a2, a3, ah, ai, aj, cZ int32
	var c0, c1, a4, c2, c3, ak, c4, c5, c6, c7, c8, c9, t, da, db, dc int32
	var dd, de, l, u, a5, n, a6, df, dg, dh, di, dj, dk, dl, al, dm int32
	var dn, am, an, K, a7, v, do, dp, L, dq, a8, a9, dr, ds, ba, ao int32
	var ap, dt, aq, du, dv, dw, ar, dx, as, dy, dz, dA, dB, dC, N, dD int32
	var dE, dF, dG, at, au, bb, bc, dH, dI, dJ, dK, dL, dM, dN, bd, dO int32
	var dP, O, dQ, av, aw, ax, dR, be, bf, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, P, d1, d2, d3, bg, d4, d5, bh, bi, bj, bk, d6, d7, d8 int32
	var d9, ea, eb, w, ec, ed, ee, ef, eg, x, y, z, A, B, eh, ei int32
	var ej, ek, el, em, o, en, eo, ep int32
	var eq int64
	_ = dS
	c = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	g = l0
	Q = l1
	ay = c
	R = c
	C = c
	az = c
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	h = c
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	D = ay
	e = az
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	E = Q
r:
	bH = m.G1
	aB = 0
	if base.B2i32(bH == aB)|base.B2i32(h == aB) != 0 {
		goto s
	}
	d = D
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	Z = E
	H = R
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	aO = H
x:
	j = Z
	k = aO
	aP = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto z
	}
	r = base.B2i32(k <= 0)
A:
	if r != 0 {
		goto B
	}
	aQ = 1
C:
	if aQ != 0 {
		goto D
	}
	aT = r
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	aa = aT
G:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	af = aa
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	a2 = j
	a3 = k
K:
	ah = a2
	ai = a3
	aj = af
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	a4 = ah
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	ak = a4
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
c:
	eg = m.G1
	if eg == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bq
	Q = bv
	ay = br
	R = bs
	C = bu
	az = bt
	goto l
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = B
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	m.StepsLeft = b
	return
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	h = bC
	goto n
o:
	bE = m.G0
	aA = bE - 32
	m.G0 = aA
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g+241))))
	D = base.B2i32(bF&1 == 0)
	e = aA
	goto p
q:
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	E = e + 16
	goto r
s:
	F = 0
	bI = m.G1
	if bI == 2 {
		goto T
	}
	S = 16912579
	G = E
	aC = F
	T = F
	aD = F
U:
	bS = m.G1
	if bS == 2 {
		goto V
	}
	U = F
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	W = aC
	X = aD
Y:
	b0 = m.G1
	aF = 0
	if base.B2i32(b0 == aF)|base.B2i32(U == aF) != 0 {
		goto Z
	}
	i = W
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	Y = T
ac:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(U == 1) != 0 {
		goto ad
	}
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ci = m.G1
	if ci == 1 {
		x = E
		y = D
		z = R
		A = C
		B = 0
		goto a
	}
	d = aM
	goto t
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = bN
	G = bR
	aC = bO
	T = bP
	aD = bQ
	goto U
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aL
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	aM = 0
	goto d
V:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	U = bY
	goto W
X:
	aE = m.G0
	V = aE - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = G
	W = aE
	X = V
	goto Y
Z:
	m.StepsLeft = b - 1
	b1 = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aJ = W
		aK = T
		aL = 0
		goto e
	}
	i = b1
	goto aa
ab:
	aG = i + 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if b4&32 != 0 {
		goto ag
	}
	aH = aG
ah:
	Y = aH
	goto ac
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = b5
	goto ah
ad:
	m.StepsLeft = b - 1
	Fn7414(m, i, Y, S, G)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b7 = m.G1
	if b7 == aI {
		aJ = i
		aK = Y
		aL = aI
		goto e
	}
	goto ae
af:
	m.G0 = X + 16
	aM = i
	goto d
u:
	aN = *(*int32)(unsafe.Add(a, uint32(g+268)))
	Z = aN
	H = base.B2i32(aN == 0)
	goto v
w:
	if H != 0 {
		ah = Z
		ai = H
		aj = C
		goto L
	}
	aO = 0
	goto x
z:
	r = aP
	goto A
B:
	aQ = cl
	goto C
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	aS = r
aj:
	aT = aS
	goto E
ai:
	m.StepsLeft = b - 1
	co = Fn7534(m, d, 16992332, 2)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cp = m.G1
	if cp == aR {
		x = j
		y = d
		z = k
		A = r
		B = aR
		goto a
	}
	aS = co
	goto aj
F:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	eq = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eq
	aa = aU
	goto G
H:
	aV = 0
	cs = m.G1
	if cs == 2 {
		goto ak
	}
	ab = d
	ac = 16912410
	s = e
	aW = aV
al:
	cB = m.G1
	if cB == 2 {
		goto am
	}
	aX = aV
an:
	cI = m.G1
	if cI == 0 {
		goto ao
	}
	ae = aW
ap:
	cK = m.G1
	aY = 0
	if base.B2i32(cK == aY)|base.B2i32(aX == aY) != 0 {
		goto aq
	}
	aZ = s
ar:
	cN = m.G1
	if cN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		x = j
		y = d
		z = k
		A = aa
		B = 2
		goto a
	}
	af = a0
	goto I
ak:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ab = cx
	ac = cy
	s = cz
	aW = cA
	goto al
at:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a0 = 0
	goto f
am:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aX = cH
	goto an
ao:
	cJ = m.G0
	ad = cJ - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = s
	ae = ad
	goto ap
aq:
	m.StepsLeft = b - 1
	cL = Fn7409(m, ab, ac, s)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto at
	}
	aZ = cL
	goto ar
as:
	m.G0 = ae + 16
	a0 = aZ
	goto f
J:
	a1 = k + 1
	ag = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ag != 0 {
		j = ag
		k = a1
		aP = af
		goto y
	}
	a2 = ag
	a3 = a1
	goto K
M:
	m.StepsLeft = b - 1
	c0 = Fn7534(m, d, 17006457, 2)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		x = ah
		y = d
		z = ai
		A = aj
		B = 3
		goto a
	}
	a4 = c0
	goto N
O:
	c3 = *(*int32)(unsafe.Add(a, uint32(g+180)))
	ak = c3
	goto P
Q:
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	l = ak
	u = d
	a5 = c
	n = g
	a6 = c
av:
	df = m.G1
	if df == 2 {
		goto aw
	}
	al = c
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
	K = a5
	a7 = c
	v = a6
az:
	do = m.G1
	if do == 0 {
		goto aA
	}
	L = v
aB:
	dq = m.G1
	a8 = 0
	if base.B2i32(dq == a8)|base.B2i32(al == a8) != 0 {
		goto aC
	}
	ba = l
aD:
	ao = ba
	ap = L
g:
	dt = m.G1
	if dt != 0 {
		goto aE
	}
	aq = base.B2i32(u == 2)
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	ar = n
aH:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(al == 1) != 0 {
		goto aI
	}
b:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
h:
	ef = m.G1
	if ef == 1 {
		x = ak
		y = d
		z = ai
		A = aj
		B = 4
		goto a
	}
	goto c
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	db = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	l = db
	u = dc
	a5 = de
	n = da
	a6 = dd
	goto av
i:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bk
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = K
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	goto h
aw:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	al = dl
	goto ax
ay:
	dn = m.G0
	am = dn - 16
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(n+176)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	K = am
	a7 = base.B2i32(an == 2)
	v = an
	goto az
aA:
	if a7 != 0 {
		ao = l
		ap = v
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dp == 0 {
		ao = l
		ap = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n+176))) = 2
	L = K + 12
	goto aB
aC:
	a9 = 1
	m.StepsLeft = b - 1
	dr = Fn5047(m, a9, L, l)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == a9 {
		bh = l
		bi = n
		bj = L
		bk = 0
		goto i
	}
	ba = dr
	goto aD
aE:
	aq = ao
	goto aF
aG:
	if aq != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if dv == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n+180)))
	ar = dw
	goto aH
aI:
	as = 0
	dy = m.G1
	if dy == 2 {
		goto aK
	}
	at = ar
	au = u
	bb = as
	bc = as
aL:
	dH = m.G1
	if dH == 2 {
		goto aM
	}
	bd = as
aN:
	dO = m.G1
	if dO == 0 {
		goto aO
	}
	av = au
	aw = bb
	ax = bc
aP:
	dR = m.G1
	be = 0
	if base.B2i32(dR == be)|base.B2i32(bd == be) != 0 {
		goto aQ
	}
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bg = 1
	d4 = m.G1
	if d4 == bg {
		bh = aq
		bi = ar
		bj = ap
		bk = bg
		goto i
	}
	goto b
aK:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(N)))
	dE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	at = dD
	au = dE
	bb = dG
	bc = dF
	goto aL
aT:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto j
aM:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bd = dN
	goto aN
aO:
	dP = m.G0
	O = dP - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = au
	dQ = *(*int32)(unsafe.Add(a, _consts[68]))
	av = dQ
	aw = O + 12
	ax = O
	goto aP
aQ:
	bf = 1
	m.StepsLeft = b - 1
	dS = Fn8681(m, at, av, bf, aw)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bf {
		goto aT
	}
	goto aR
aS:
	m.G0 = ax + 16
	goto j
aJ:
	m.G0 = K + 16
	goto h
R:
	m.G0 = e + 32
	goto S
}
func Fn6404(m *base.Module, l0 int32, l1 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, _consts[83]))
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
	b8 = Fn8454(m, v, G, 2)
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
	cU = Fn4694(m, x, 2589)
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
	dr = Fn4694(m, z, 2589)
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
	Fn3982(m, 16904916, o)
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
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cS = Fn6386(m, g)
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
	cW = *(*int32)(unsafe.Add(a, _consts[23]))
	an = am & -4
	ao = cW
	goto aq
ar:
	m.StepsLeft = b - 1
	cY = Fn8573(m, L, an, ao, 0)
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
	Fn4436(m, h, l)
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
func Fn6604(m *base.Module, l0 int32, l1 int32) int32 {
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
	cI = Fn6730(m, d, R)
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
	dg = Fn7444(m, V, W, X)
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
	Fn6597(m, ac)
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
	Fn4584(m, Z-12)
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
	Fn4584(m, H)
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
	dM = Fn6639(m, c)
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
	Fn6597(m, ag)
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
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	goto aT
K:
	m.StepsLeft = b
	return a5
M:
	dY = *(*int32)(unsafe.Add(a, _consts[84]))
	ai = dY
	goto N
O:
	m.StepsLeft = b - 1
	Fn3962(m, ai, 16898160, 0)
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
	em = *(*int32)(unsafe.Add(a, _consts[85]))
	ap = em
	goto aZ
a0:
	m.StepsLeft = b - 1
	eo = Fn3991(m, ap, 16952851, 24)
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
	er = *(*int32)(unsafe.Add(a, _consts[86]))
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
	eu = Fn7908(m, 16820490, 7)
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
	*(*int32)(unsafe.Add(a, _consts[86])) = bg
	goto bg
a8:
	m.StepsLeft = b - 1
	ey = Fn8469(m, v, aq, be)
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
	Fn4102(m, 0, v, bd)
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
	Fn6597(m, bm)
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
	Fn4584(m, w)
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
	Fn4103(m, bo, 6, 10)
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
func Fn7097(m *base.Module, l0 int32) int32 {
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
		a = 16857478
		goto ah
	}
	a = 16885305
ah:
	return a
a:
	return 0
b:
	return 16805550
c:
	return 16841732
d:
	return 16866920
e:
	return 16866729
t:
	return 16901390
f:
	return 16847785
g:
	return 16854540
h:
	return 16799295
i:
	return 16777279
j:
	return 16843220
k:
	return 16849269
l:
	return 16939488
m:
	return 16889182
n:
	return 16889213
o:
	return 16939432
p:
	return 16939464
q:
	return 16777614
r:
	return 16866895
s:
	return 16801690
u:
	return 16965695
v:
	return 16877133
w:
	return 16859822
x:
	return 16901473
y:
	return 16803339
z:
	return 16883021
A:
	return 16882989
B:
	return 16830457
C:
	return 16837288
D:
	return 16777244
E:
	return 16892004
F:
	return 16874677
G:
	return 16837979
H:
	return 16832318
I:
	return 16807483
J:
	return 16807455
K:
	return 16894385
L:
	return 16901103
M:
	return 16803102
N:
	return 16883722
O:
	return 16782881
P:
	return 16782909
Q:
	return 16848284
R:
	return 16909097
S:
	return 16875192
T:
	return 16803142
U:
	return 16803085
V:
	return 16890130
W:
	return 16790966
X:
	return 16795871
Y:
	return 16825652
Z:
	return 16825629
aa:
	return 16964396
ab:
	return 16964422
ac:
	return 16964357
ad:
	return 16964329
ae:
	return 16964375
af:
	return 16779149
ag:
	return 16841013
}
func Fn7253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ci = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cq = Fn4561(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87]))) = 0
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
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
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
	Fn9721(m, 16981085, 16908010, 108, 16851228)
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	m.StepsLeft = b - 1
	Fn9847(m, d)
	a = m.M
	b = m.StepsLeft
	ar = -1
	goto c
al:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = 2
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	ar = cM
	goto c
ak:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = 2
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = a4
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
	c0 = *(*int32)(unsafe.Add(a, _consts[92]))
	P = 0
	Q = c0
	as = a9
	at = ba
	goto v
w:
	bb = 2
	m.StepsLeft = b - 1
	c2 = Fn8594(m, i, Q, bb, c)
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
	Fn9060(m, ay, az)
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
	ef = Fn7982(m, ac, bB)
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
	Fn8756(m)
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
	eA = *(*int32)(unsafe.Add(a, _consts[61]))
	if eA != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn9834(m, p)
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
	bK = *(*int32)(unsafe.Add(a, _consts[58]))
	if bK == 0 {
		goto a1
	}
	N = bK
a2:
	if N == 0 {
		ag = N
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, _consts[60]))
	if eC != 0 {
		ag = N
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(N+328)))
	m.StepsLeft = b - 1
	Fn4507(m, eD, p)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	eE = Fn4417(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, eE, p)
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
	eO = Fn7982(m, ai, 0)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = ap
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
	Fn9629(m, aO)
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
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, _consts[93]))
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
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	if 524286 < uint32(k) {
		H = J
		goto b
	}
	bQ = 18732544
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	if K == k {
		goto W
	}
	ar = K
X:
	*(*int32)(unsafe.Add(a, _consts[94])) = ar
	if k != K {
		goto e
	}
	as = 0
	bR = *(*int32)(unsafe.Add(a, _consts[93]))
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
	Fn3982(m, 16882154, ay)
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
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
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
	cx = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[96]))))
	if uint32(Q) < 5 {
		aO = Q
		goto ay
	}
	aM = Q
	goto aE
av:
	m.StepsLeft = b - 1
	Fn3982(m, 16957868, o)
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
	cE = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[97])))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[61]))
	ba = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn9054(m, aa, E, B)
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
	dL = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	ab = Fn7382(m, dL+bn&524287*20)
	a = m.M
	b = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if dM == 1 {
		goto aR
	}
	if ab == 0 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, _consts[98]))
	ac = ab - dR
o:
	bp = ac>>4 + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bp
	if bp == 0 {
		goto d
	}
m:
	dT = *(*int32)(unsafe.Add(a, _consts[58]))
	if dT != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[61]))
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
	dS = *(*int32)(unsafe.Add(a, _consts[98]))
	ac = q - dS
	goto o
aR:
	dN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dO = *(*int32)(unsafe.Add(a, _consts[93]))
	dP = base.I32_div_s(c-dO, int32(20))
	m.StepsLeft = b - 1
	q = Fn7383(m, ab, dN, dP)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[98]))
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
func Fn7394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = 16789348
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
	a2 = Fn6062(m, A)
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
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<3)+uint32(_consts[99]))))
	L = cS
	goto aL
aJ:
	m.StepsLeft = b - 1
	cU = Fn7909(m, A)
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
	cX = Fn8731(m, n, L, a7, a7)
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
	dg = Fn5870(m, o)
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
	bn = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	ar = bn
	goto a3
a4:
	m.StepsLeft = b - 1
	dC = Fn7418(m, 16811635, u)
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
	dH = Fn7418(m, 16784442, O)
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
	dY = Fn7388(m, S, bw, bw, y)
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
	T = 18075848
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
	ei = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = ei
	goto bh
bi:
	bD = 0
	m.StepsLeft = b - 1
	ek = Fn7521(m, aw, T, av, bD)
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
	eU = Fn6063(m, p, 5, 16860276, 3377)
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
	eY = Fn7602(m, aA, X)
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
	ft = Fn8666(m, aa, aG, bQ)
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
	fH = *(*int32)(unsafe.Add(a, _consts[101]))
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
	f0 = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = f0
	ac = bY ^ F - bY
	goto bR
bS:
	aJ = 1
	m.StepsLeft = b - 1
	f2 = Fn3221(m, ab, aJ, aJ)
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
	Fn8467(m, ae)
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
	gA = Fn8470(m, ae, aN, af)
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
	Fn8570(m, ag, cb, 2)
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
	Fn3962(m, ai, 16967497, e)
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
	Fn8570(m, aj, aW, aW)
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
func Fn7642(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM, b int32
	var G, B, aM, x, y, z, g, bN, bO, bP, bQ, bR, bS, bT, h, bU int32
	var H, bV, aN, aO, av, aP, aQ, bW, bX, aw, ax, N, ay, bY, aR, az int32
	var bZ, aS, aA, b0, b1, b2, b3, b4, aT, b5, b6, aU, aV, b7, b8, b9 int32
	var ca, cb, cc, cd, aW, ce, cf, O, cg, aB, aX, ch, ci, aC, aD, P int32
	var cj, aY, ck, cl, aE, cm, aZ, cn, co, a0, Q, cp, cq, cr, cs, ct int32
	var cu, cv, a1, cw, cx, cy, aF, cz, R, cA, cB, a2, a3, S, T, cC int32
	var a4, cD, cE, a5, cF, a6, U, cG, a7, a8, cH, cI, V, aG, a9, cJ int32
	var ba, cK, W, A, C, D, d, E, cL, X, cM, bb, bc, Y, Z, cN int32
	var bd, cO, cP, cQ, be, aa, cR, bf, bg, cS, cT, aH, cU, cV, cW, bh int32
	var ab, ac, ad, cX, cY, cZ, aI, c0, c1, bi, bj, I, bk, aJ, c2, bl int32
	var bm, bn, bo, bp, c3, e, u, v, bq, f, J, c4, br, aK, c5, c6 int32
	var c7, F, c8, c9, ae, da, db, dc, K, dd, de, af, ag, df, dg, dh int32
	var ah, di, bs, ai, aj, ak, al, am, an, dj, dk, dl, bt, aL, bu, bv int32
	var bw, bx, by, bz, dm, L, ao, ap, aq, ar, as, at, au, dn, do, dp int32
	var i, j, k, l, n, o, p, q, r, dq, dr, ds, dt, du, dv, w int32
	var dw, dx, dy int32
	s = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	b = l0
	G = s
	B = s
	aM = s
	x = s
	y = s
	z = s
	g = s
j:
	bN = m.G1
	if bN == 2 {
		goto k
	}
	h = s
l:
	bU = m.G1
	if bU != 0 {
		goto m
	}
	H = base.B2i32(b == 0)
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	N = G
	ay = H
p:
	bY = m.G1
	if N != 0 {
		goto q
	}
	aR = 1
r:
	az = 0
	bZ = m.G1
	if base.B2i32(bZ == az)|base.B2i32(h == az) != 0 {
		goto s
	}
	aS = az
t:
	if aS != 0 {
		goto u
	}
	R = N
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	S = B
	T = ay
x:
	cC = m.G1
	if S != 0 {
		goto y
	}
	a4 = 1
z:
	if a4 != 0 {
		goto A
	}
	U = T
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	W = R
	A = S
	C = U
	D = x
	d = y
	E = z
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	X = W
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	Y = X
	Z = D
H:
	cN = m.G1
	if Z != 0 {
		goto I
	}
	bd = 1
J:
	if bd != 0 {
		goto K
	}
	aa = Y
L:
	cR = m.G1
	if cR == 0 {
		goto M
	}
	ab = aa
	ac = A
	ad = Z
N:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	aI = ab
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	bj = ac
R:
	I = aI
	bk = bj
	aJ = ad
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	bm = bk
U:
	bn = I
	bo = bm
	bp = aJ
V:
	c3 = m.G1
	if c3 == 0 {
		goto W
	}
	e = bn
	u = E
	v = g
X:
	bq = bo
	f = C
	J = bp
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = m.G1
	if c4 == 0 {
		goto Z
	}
	aK = bq
aa:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	F = aK
ac:
	c8 = m.G1
	if c8 == 0 {
		goto ad
	}
	ae = J
ae:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	K = ae
ag:
	dd = m.G1
	if dd == 0 {
		goto ah
	}
	af = F
	ag = f
ai:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 6) != 0 {
		goto aj
	}
	ah = af
ak:
	di = m.G1
	if ah != 0 {
		goto al
	}
	bs = 1
am:
	if bs == 0 {
		bq = ah
		f = ag
		J = K
		goto Y
	}
	ai = e
	aj = ah
	ak = ag
	al = K
	am = u
	an = v
e:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	bt = b
ao:
	aL = bt
	bu = ai
	bv = aj
	bw = ak
	bx = al
	by = am
	bz = an
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
	L = aL
	ao = bu
	ap = bv
	aq = bw
	ar = bx
	as = d
	at = by
	au = bz
b:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 8) != 0 {
		goto ar
	}
as:
	dp = m.G1
	if dp == 0 {
		goto at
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
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = bF
	G = bM
	B = bG
	aM = bH
	x = bI
	y = bJ
	z = bK
	g = bL
	goto j
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = r
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 32
	m.StepsLeft = c
	return 0
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	h = bT
	goto l
m:
	H = aM
	goto n
o:
	if H != 0 {
		L = b
		ao = G
		ap = B
		aq = H
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	if b&3 != 0 {
		L = b
		ao = G
		ap = B
		aq = H
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = base.B2i32(aN&31 != 5)
	if aN&31 != 5 {
		L = b
		ao = G
		ap = B
		aq = aO
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[102]))
	if av != 0 {
		ax = av
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[103]))
	if aP < 0 {
		ax = av
		goto f
	}
	aQ = aP & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[66]))
	if aQ < bW {
		goto au
	}
	aw = 0
av:
	*(*int32)(unsafe.Add(a, _consts[102])) = aw
	ax = aw
f:
	N = ax
	ay = aO
	goto p
au:
	bX = *(*int32)(unsafe.Add(a, uint32(aQ<<4)+uint32(_consts[67])))
	aw = bX
	goto av
q:
	aR = bY
	goto r
s:
	aS = aR
	goto t
u:
	aA = 0
	b0 = m.G1
	if b0 == 2 {
		goto aw
	}
	aU = aA
	aV = aA
ax:
	b7 = m.G1
	if b7 == 2 {
		goto ay
	}
	aW = aA
az:
	ce = m.G1
	if ce == 0 {
		goto aA
	}
	O = aV
aB:
	cg = m.G1
	if cg == 0 {
		goto aC
	}
	aD = aU
	P = O
aD:
	cj = m.G1
	aY = 0
	if base.B2i32(cj == aY)|base.B2i32(aW == aY) != 0 {
		goto aE
	}
	aE = aD
aF:
	cm = m.G1
	if cm == 0 {
		goto aG
	}
	a0 = P
aH:
	Q = a0
c:
	cp = m.G1
	if cp == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		i = b
		j = N
		k = B
		l = ay
		n = x
		o = y
		p = z
		q = g
		r = 0
		goto a
	}
	R = aF
	goto v
aw:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = b6
	aV = b5
	goto ax
aJ:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aF = 0
	goto d
ay:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aW = cd
	goto az
aA:
	cf = *(*int32)(unsafe.Add(a, _consts[71]))
	O = cf
	goto aB
aC:
	if O != 0 {
		Q = O
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[72]))
	if !(0 <= aB) {
		aD = aB
		P = 0
		goto aD
	}
	aX = aB & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[66]))
	if aX < ch {
		goto aK
	}
	aC = 0
aL:
	*(*int32)(unsafe.Add(a, _consts[71])) = aC
	aF = aC
	goto d
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[67])))
	aC = ci
	goto aL
aE:
	m.StepsLeft = c - 1
	ck = Fn3583(m)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aJ
	}
	aE = ck
	goto aF
aG:
	if aE < 0 {
		Q = P
		goto c
	}
	aZ = aE & 16777215
	cn = *(*int32)(unsafe.Add(a, _consts[66]))
	if cn <= aZ {
		Q = 0
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(aZ<<4)+uint32(_consts[67])))
	a0 = co
	goto aH
aI:
	aF = Q
	goto d
w:
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = 127
	a3 = int32(uint32(cB)>>22) & a2
	S = base.B2i32(a3 != a2)
	T = a3
	goto x
y:
	a4 = cC
	goto z
A:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 1) != 0 {
		goto aM
	}
	a6 = T
aN:
	U = a6
	goto B
aM:
	m.StepsLeft = c - 1
	cE = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	cF = m.G1
	if cF == a5 {
		i = b
		j = R
		k = S
		l = T
		n = x
		o = y
		p = z
		q = g
		r = a5
		goto a
	}
	a6 = cE
	goto aN
C:
	a7 = 0
	if U < a7 {
		V = a7
		goto g
	}
	a8 = U & 16777215
	cH = *(*int32)(unsafe.Add(a, _consts[66]))
	if cH <= a8 {
		V = 0
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[67])))
	V = cI
g:
	aG = b + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a9&8192 != 0 {
		goto aO
	}
	ba = aG
aP:
	cK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	W = base.B2i32(R == V)
	A = aG
	C = ba
	D = a9
	d = V
	E = cK
	goto D
aO:
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	ba = cJ
	goto aP
E:
	if W != 0 {
		bn = W
		bo = A
		bp = D
		goto V
	}
	X = D & 3145728
	goto F
G:
	if X != 0 {
		I = X
		bk = A
		aJ = D
		goto S
	}
	bb = 127
	bc = int32(uint32(D)>>22) & bb
	Y = bc
	Z = base.B2i32(bc != bb)
	goto H
I:
	bd = cN
	goto J
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 2) != 0 {
		goto aQ
	}
	be = Y
aR:
	aa = be
	goto L
aQ:
	m.StepsLeft = c - 1
	cP = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = b
		j = Y
		k = A
		l = C
		n = Z
		o = d
		p = E
		q = g
		r = 2
		goto a
	}
	be = cP
	goto aR
M:
	bf = 0
	if aa < bf {
		aH = bf
		goto h
	}
	bg = aa & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[66]))
	if cS <= bg {
		aH = 0
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg<<4)+uint32(_consts[67])))
	aH = cT
h:
	cU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cV&32 != 0 {
		goto aS
	}
	bh = A
aT:
	ab = aH
	ac = bh
	ad = cU
	goto N
aS:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = cW
	goto aT
O:
	m.StepsLeft = c - 1
	cY = Fn7509(m, ac, ad, ab)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		i = b
		j = ab
		k = ac
		l = C
		n = ad
		o = d
		p = E
		q = g
		r = 3
		goto a
	}
	aI = cY
	goto P
Q:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = aI | c1&-3145729
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = bi
	goto R
T:
	bl = base.B2i32(I != 1048576)
	if I != 1048576 {
		ai = I
		aj = bl
		ak = C
		al = aJ
		am = E
		an = g
		goto e
	}
	bm = bl
	goto U
W:
	e = C + E
	u = d + 48
	v = d + 20
	goto X
Z:
	br = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		aL = b
		bu = e
		bv = br
		bw = f
		bx = J
		by = u
		bz = v
		goto ap
	}
	aK = br
	goto aa
ab:
	m.StepsLeft = c - 1
	c6 = Fn3578(m, f, e, d)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = b
		j = e
		k = aK
		l = f
		n = J
		o = d
		p = u
		q = v
		r = 4
		goto a
	}
	F = c6
	goto ac
ad:
	if F <= 0 {
		ai = e
		aj = F
		ak = f
		al = J
		am = u
		an = v
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = c9
	goto ae
af:
	m.StepsLeft = c - 1
	db = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, e, d)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = b
		j = e
		k = F
		l = f
		n = ae
		o = d
		p = u
		q = v
		r = 5
		goto a
	}
	K = db
	goto ag
ah:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	af = de
	ag = F + f
	goto ai
aj:
	m.StepsLeft = c - 1
	dg = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, K, 7, d)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = b
		j = e
		k = af
		l = ag
		n = K
		o = d
		p = u
		q = v
		r = 6
		goto a
	}
	ah = dg
	goto ak
al:
	bs = di
	goto am
an:
	m.StepsLeft = c - 1
	dk = Fn7628(m, b)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = b
		j = ai
		k = aj
		l = ak
		n = al
		o = d
		p = am
		q = an
		r = 7
		goto a
	}
	bt = dk
	goto ao
aq:
	m.StepsLeft = c
	return aL
ar:
	m.StepsLeft = c - 1
	Fn3965(m, L, 5)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = L
		j = ao
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, a8, a9, ba, bb, bc, s, bd, be, bf, bg, bh, t, o, d, aG int32
	var aH, bi, bj, bk, bl, bm, bn, bo, e, bp, bq, aI, P, k, br, aJ int32
	var aK, Q, l, bs, aL, bt, bu, u, bv, aM, bw, bx, ah, ai, y, R int32
	var by, aN, bz, bA, bB, z, bC, bD, bE, bF, bG, A, bH, bI, bJ, bK int32
	var bL, n, B, C, aO, aP, bM, bN, bO, bP, bQ, bR, bS, S, bT, bU int32
	var aQ, v, D, bV, bW, aR, aS, aj, E, F, bX, T, ak, al, bY, aT int32
	var bZ, b0, aU, b1, aV, b2, U, b3, G, H, I, b4, aW, b5, b6, aX int32
	var aY, aZ, b7, b8, b9, am, ca, cb, cc, an, ao, ap, aq, cd, ce, cf int32
	var cg, ch, ci, J, cj, ck, cl, a0, cm, c, cn, a1, q, V, co, cp int32
	var ar, as, cq, cr, W, cs, a2, K, X, ct, at, au, cu, cv, av, cw int32
	var a3, L, Y, cx, aw, ax, cy, cz, ay, cA, a4, N, Z, cB, az, aA int32
	var cC, cD, aB, cE, a5, O, aa, cF, cG, cH, cI, a6, cJ, cK, ab, aC int32
	var aD, cL, a7, cM, cN, ac, ad, ae, cO, cP, cQ, f, g, h, i, cR int32
	var cS, cT, cU, cV, cW, w, cX, cY, cZ int32
	var c0, p, c1, r, c2, c3, aE, x, aF, af, j int64
	ag = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	t = l0
	o = l1
	d = l2
	aG = ag
	aH = ag
	p = 0
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	e = ag
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	P = aG
	k = aH
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	Q = t
	l = P
r:
	bs = m.G1
	aL = 0
	if base.B2i32(bs == aL)|base.B2i32(e == aL) != 0 {
		goto s
	}
t:
	bu = m.G1
	if bu != 0 {
		goto u
	}
	u = k + 8
v:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	y = u
	R = o
	r = p
z:
	by = m.G1
	if y != 0 {
		goto A
	}
	aN = 1
B:
	if aN != 0 {
		goto C
	}
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	c = y
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	q = R
	V = l
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	as = V
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	W = as
b:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	K = q
	X = W
	x = r
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	au = X
P:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	av = au
g:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	L = K
	Y = av
T:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	ax = Y
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	ay = ax
h:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	N = L
	Z = ay
Z:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	aA = Z
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	aB = aA
i:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	O = N
	aa = aB
af:
	cF = m.G1
	if cF == 0 {
		goto ag
	}
ah:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
c:
	cI = m.G1
	if cI == 0 {
		goto aj
	}
	ab = c
	aC = O
	aD = aa
	aF = x
ak:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	ac = ab
	ad = aC
	ae = aD
	af = aF
d:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 10) != 0 {
		goto ao
	}
ap:
	cQ = m.G1
	if cQ == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c0 = *(*int64)(unsafe.Add(a, uint32(s)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bd
	o = bh
	d = be
	aG = bf
	aH = bg
	p = c0
	goto l
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = i
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = j
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 28
	m.StepsLeft = b
	return 0
m:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	e = bo
	goto n
o:
	bq = m.G0
	aI = bq - 32
	m.G0 = aI
	P = base.B2i32(uint32(t-8) <= 4294967288)
	k = aI
	goto p
q:
	if P != 0 {
		ab = t
		aC = o
		aD = P
		aF = p
		goto ak
	}
	aJ = 6
	if uint32(aJ) <= uint32(t) {
		goto ar
	}
	aK = t
as:
	Q = aK
	l = k + 8
	goto r
ar:
	aK = aJ
	goto as
s:
	m.StepsLeft = b - 1
	Fn8256(m, Q, o, l)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = Q
		g = o
		h = l
		j = p
		i = 0
		goto a
	}
	goto t
u:
	u = Q
	goto v
w:
	m.StepsLeft = b - 1
	Fn8257(m, k, u)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bw = m.G1
	if bw == aM {
		f = u
		g = o
		h = l
		j = p
		i = aM
		goto a
	}
	goto x
y:
	if d == 0 {
		ac = u
		ad = o
		ae = l
		af = p
		goto d
	}
	if d&3 != 0 {
		ac = u
		ad = o
		ae = l
		af = p
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah & 2048
	if ai != 0 {
		ac = ah
		ad = ai
		ae = l
		af = p
		goto d
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(k)))
	y = base.B2i32(ah&16415 != 16389)
	R = ai
	r = c1
	goto z
A:
	aN = by
	goto B
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto at
	}
au:
	goto D
at:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = y
		g = R
		h = l
		j = r
		i = 2
		goto a
	}
	goto au
E:
	z = 0
	bC = m.G1
	if bC == 2 {
		goto av
	}
	n = d
	B = z
	C = z
	aO = z
	aP = z
aw:
	bM = m.G1
	if bM == 2 {
		goto ax
	}
	S = z
ay:
	bT = m.G1
	if bT == 0 {
		goto az
	}
	v = aO
	D = aP
aA:
	bV = m.G1
	if bV == 0 {
		goto aB
	}
	aj = B
	E = C
	F = v
aC:
	bX = m.G1
	if bX == 0 {
		goto aD
	}
	al = aj
aE:
	bY = m.G1
	aT = 0
	if base.B2i32(bY == aT)|base.B2i32(S == aT) != 0 {
		goto aF
	}
aG:
	b0 = m.G1
	if b0 == 0 {
		goto aH
	}
	aU = al
aI:
	b1 = m.G1
	if b1 == 0 {
		goto aJ
	}
	G = aU
	H = E
	I = F
e:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(S == 1) != 0 {
		goto aK
	}
aL:
	b6 = m.G1
	if b6 == 0 {
		goto aM
	}
	aX = G
	aY = H
	aZ = I
aN:
	b7 = m.G1
	if b7 == 0 {
		goto aO
	}
	am = aX
aP:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(S == 2) != 0 {
		goto aQ
	}
aR:
	cc = m.G1
	if cc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = m.G1
	if cm == 1 {
		f = y
		g = R
		h = l
		j = r
		i = 3
		goto a
	}
	c = a0
	goto F
av:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	n = bH
	B = bI
	C = bL
	aO = bJ
	aP = bK
	goto aw
f:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aq
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ao
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	a0 = 0
	goto j
ax:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	S = bS
	goto ay
az:
	bU = m.G0
	aQ = bU - 16
	m.G0 = aQ
	v = base.B2i32(n == 0)
	D = aQ
	goto aA
aB:
	if v != 0 {
		G = B
		H = C
		I = v
		goto e
	}
	if n&3 != 0 {
		G = B
		H = C
		I = v
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if bW&31 != 12 {
		G = B
		H = C
		I = v
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aS = aR & -2
	aj = aS
	E = aR
	F = aS
	goto aC
aD:
	T = aj
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 18079216 {
		aU = T
		goto aI
	}
	ak = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if ak != 0 {
		T = ak
		goto aT
	}
	al = ak
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3988(m, F, 18079216)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		an = al
		ao = E
		ap = F
		aq = 0
		goto f
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aV = n + 20
	if E&1 == 0 {
		goto aU
	}
	U = aV
aV:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(U+28))))
	if b3&14336 != 6144 {
		aX = U
		aY = E
		aZ = F
		goto aN
	}
	m.G0 = D + 16
	a0 = U
	goto j
aU:
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = b2
	goto aV
aK:
	m.StepsLeft = b - 1
	Fn3989(m, n, 16876733)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b5 = m.G1
	if b5 == aW {
		an = G
		ao = H
		ap = I
		aq = aW
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	b8 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	b9 = Fn6026(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	am = b8
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16994340, D)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		an = am
		ao = aY
		ap = aZ
		aq = 2
		goto f
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	a1 = base.I32_wrap_i64(r)
	q = a1
	V = a1 & 1
	goto H
I:
	if V != 0 {
		W = V
		goto b
	}
	cp = base.B2i32(q == 0)
	if q == 0 {
		W = cp
		goto b
	}
	ar = q & 2
	if ar != 0 {
		W = ar
		goto b
	}
	as = ar
	goto J
K:
	m.StepsLeft = b - 1
	Fn4436(m, d, q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = c
		g = q
		h = as
		j = r
		i = 4
		goto a
	}
	goto L
M:
	c2 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = c3
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = aE
	a2 = base.I32_wrap_i64(aE)
	K = a2
	X = base.B2i32(a2 == 0)
	x = aE
	goto N
O:
	if X != 0 {
		av = X
		goto g
	}
	at = K & 3
	if at != 0 {
		av = at
		goto g
	}
	au = at
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4436(m, d, K)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = K
		h = au
		j = x
		i = 5
		goto a
	}
	goto R
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	L = a3
	Y = base.B2i32(a3 == 0)
	goto T
U:
	if Y != 0 {
		ay = Y
		goto h
	}
	aw = L & 3
	if aw != 0 {
		ay = aw
		goto h
	}
	ax = aw
	goto V
W:
	m.StepsLeft = b - 1
	Fn4436(m, d, L)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		f = c
		g = L
		h = ax
		j = x
		i = 6
		goto a
	}
	goto X
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = a4
	Z = base.B2i32(a4 == 0)
	goto Z
aa:
	if Z != 0 {
		aB = Z
		goto i
	}
	az = N & 3
	if az != 0 {
		aB = az
		goto i
	}
	aA = az
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4436(m, d, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		f = c
		g = N
		h = aA
		j = x
		i = 7
		goto a
	}
	goto ad
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	O = a5
	aa = base.B2i32(a5 == 0)
	goto af
ag:
	if aa != 0 {
		goto c
	}
	if O&3 != 0 {
		goto c
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4436(m, d, O)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = c
		g = O
		h = aa
		j = x
		i = 8
		goto a
	}
	goto c
aj:
	a6 = c + 28
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cK = cJ&51199 | 2048
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(cK)
	m.G0 = k + 32
	m.StepsLeft = b
	return d
al:
	a7 = 1
	m.StepsLeft = b - 1
	Fn8570(m, ab, a7, 7)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == a7 {
		f = ab
		g = aC
		h = aD
		j = aF
		i = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn4072(m, d)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = ac
		g = ad
		h = ae
		j = af
		i = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bS = Fn8393(m, c, D)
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
	bX = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(bX) <= uint32(y) {
		aj = E
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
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
	cl = Fn6026(m, z)
	a = m.M
	b = m.StepsLeft
	ak = cl
	goto aC
aD:
	m.StepsLeft = b - 1
	cn = Fn7526(m, ak, z)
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
	cB = Fn7534(m, p, 16943716, aT)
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
	cY = Fn6063(m, n, 5, 16860276, 3377)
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
	c2 = Fn7602(m, ao, H)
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
	dg = Fn7495(m, p)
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
	Fn8495(m, c, I)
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
	dE = *(*int32)(unsafe.Add(a, _consts[50]))
	J = dE
	K = a7
	goto a5
a6:
	if J == 0 {
		goto bc
	}
	dG = *(*int32)(unsafe.Add(a, _consts[51]))
	if dG == 0 {
		aw = J
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a8
	L = a8
	goto a7
bc:
	aw = 18715472
	goto l
a8:
	m.StepsLeft = b - 1
	dI = Fn8833(m, L)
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
	d2 = Fn7433(m, A, O, B)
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
	es = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = es
	Z = bl
	goto bi
bj:
	if Y == 0 {
		goto bp
	}
	eu = *(*int32)(unsafe.Add(a, _consts[51]))
	if eu == 0 {
		az = Y
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bm
	aa = bm
	goto bk
bp:
	az = 18715472
	goto o
bl:
	m.StepsLeft = b - 1
	ew = Fn8833(m, aa)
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
	eN = Fn3361(m, c, w)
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
func Fn8593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int32)(unsafe.Add(a, _consts[50]))
	t = bf
	u = af
	goto N
O:
	if t == 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, _consts[51]))
	if bh == 0 {
		I = t
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ag
	v = ag
	goto P
U:
	I = 18715472
	goto f
Q:
	m.StepsLeft = c - 1
	bj = Fn8833(m, v)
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
	Fn8730(m, b, n)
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
		y = 18731348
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
	ao = 18732892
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
	y = 18731344
	goto c
V:
	x = b
	y = 18731340
	goto c
X:
	ao = 18731276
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
	b6 = Fn8585(m, C, B)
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
	Fn4436(m, D, d)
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
	if d != 18082656 {
		goto ap
	}
aq:
	aC = d
	goto i
ap:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))))
	if ce == 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(R<<2+k+744))) = d
	goto aq
ar:
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))) = uint8(cf)
	goto as
H:
	m.StepsLeft = c
	return aE
}
func Fn8704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bc, bd, be, bf, bg, f, bh, bi, bj, bk, bl, bm, bn, bo, i int32
	var B, c, az, aA, aB, ab, aC, bp, bq, br, bs, bt, bu, bv, j, bw int32
	var bx, ac, aD, I, o, J, K, by, bz, ad, bA, ae, C, aE, L, N int32
	var g, p, k, bB, aF, bC, bD, O, bE, aG, D, bF, bG, E, P, bH int32
	var af, bI, bJ, bK, bL, bM, ag, bN, bO, bP, d, aH, aI, bQ, bR, bS int32
	var bT, bU, bV, bW, Q, bX, bY, aJ, R, F, bZ, S, b0, ah, b1, aK int32
	var b2, ai, aj, b3, aL, b4, b5, T, b6, U, b7, b8, aM, b9, aN, V int32
	var ak, ca, al, aO, cb, cc, am, cd, ce, cf, an, ao, ap, cg, ch, ci int32
	var cj, ck, cl, aq, cm, cn, co, aP, aQ, cp, G, cq, cr, cs, H, ct int32
	var cu, aR, l, aS, e, cv, aT, q, cw, ar, r, s, cx, aU, cy, cz int32
	var t, cA, W, cB, cC, aV, cD, cE, aW, aX, cF, aY, X, Y, cG, cH int32
	var cI, Z, cJ, aZ, a0, a1, a2, a3, as, a4, cK, a5, a6, a7, a8, a9 int32
	var ba, at, cL, aa, au, av, aw, ax, ay, cM, bb, cN, cO, u, v, w int32
	var x, y, z, A, cP, cQ, cR, cS, cT, cU, h, cV, cW, cX int32
	n = 0
	bc = m.G1
	if bc == 2 {
		goto l
	}
	i = l0
	B = l1
	c = l2
	az = n
	aA = n
	aB = n
	ab = n
	aC = n
m:
	bp = m.G1
	if bp == 2 {
		goto n
	}
	j = n
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	I = az
	o = aA
	J = aB
	K = aC
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	L = i
	N = B
	g = I
	p = J
	k = ab
s:
	bB = m.G1
	aF = 0
	if base.B2i32(bB == aF)|base.B2i32(j == aF) != 0 {
		goto t
	}
	O = L
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	E = O
	P = N
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	G = P
y:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	H = c
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	l = E
	aS = G
	e = H
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	ar = aS
	r = g
	s = p
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	t = ar
G:
	cA = m.G1
	if cA != 0 {
		goto H
	}
	W = base.B2i32(t == 0)
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	X = l
	Y = t
K:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	Z = e
M:
	cJ = m.G1
	if cJ != 0 {
		goto N
	}
	aZ = base.B2i32(Z != 10)
	a0 = aZ
	a1 = aZ & base.B2i32(Z&-3 != 0)
O:
	a2 = a0
	a3 = Y
	as = a1
P:
	if as != 0 {
		goto Q
	}
	a4 = 0
R:
	cK = m.G1
	if cK != 0 {
		goto S
	}
	a5 = a4
T:
	a6 = a2
	a7 = a3
	a8 = r
	a9 = s
	ba = W
	at = a5
U:
	cL = m.G1
	if cL == 0 {
		goto V
	}
	aa = a6
	au = a7
	av = at
	aw = a8
	ax = a9
	ay = ba
f:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	cO = m.G1
	if cO == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 32
	bg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = bh
	B = bo
	c = bi
	az = bj
	aA = bk
	aB = bl
	ab = bm
	aC = bn
	goto m
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = A
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = K
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 32
	m.StepsLeft = b
	return 0
n:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	j = bv
	goto o
p:
	bx = m.G0
	ac = bx - 16
	m.G0 = ac
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	I = base.B2i32(i <= 0)
	o = ac
	J = 1
	K = aD
	goto q
r:
	if I != 0 {
		aa = i
		au = B
		av = c
		aw = I
		ax = J
		ay = ab
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bz
	ad = base.B2i32(i == 1)
	if ad == 0 {
		goto Z
	}
	ae = 2
	C = J
aa:
	aE = base.B2i32(C == 0)
	if C == 0 {
		aa = i
		au = aE
		av = c
		aw = ae
		ax = C
		ay = ad
		goto f
	}
	L = o + 8
	N = aE
	g = ae
	p = C
	k = ad
	goto s
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ae = bA
	C = base.B2i32(i == 2)
	goto aa
t:
	m.StepsLeft = b - 1
	bC = Fn7926(m, L)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		u = L
		v = N
		w = c
		x = g
		y = p
		z = k
		A = 0
		goto a
	}
	O = bC
	goto u
v:
	if O != 0 {
		l = O
		aS = N
		e = c
		goto C
	}
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	D = c + 4
b:
	bF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	E = bG
	P = bF
	goto w
g:
	switch c {
	case 0:
		D = 18731348
		goto b
	default:
	case 2:
		goto ab
	case 6:
		goto ac
	}
	if c&1 != 0 {
		goto ad
	}
	aG = 18732892
ae:
	D = aG
	goto b
ac:
	D = 18731344
	goto b
ab:
	D = 18731340
	goto b
ad:
	aG = 18731276
	goto ae
x:
	af = 0
	bI = m.G1
	if bI == 2 {
		goto af
	}
	d = P
	aH = af
	aI = af
ag:
	bQ = m.G1
	if bQ == 2 {
		goto ah
	}
	Q = af
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	R = aH
	F = aI
ak:
	bZ = m.G1
	if bZ == 0 {
		goto al
	}
	S = R
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	aj = S
ao:
	b3 = m.G1
	aL = 0
	if base.B2i32(b3 == aL)|base.B2i32(Q == aL) != 0 {
		goto ap
	}
	T = aj
aq:
	b6 = m.G1
	if base.B2i32(b6 == 0)&base.B2i32(T == 2) != 0 {
		al = d
		aO = T
		goto ar
	}
	U = T
as:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(Q == 1) != 0 {
		goto at
	}
	aN = d
au:
	V = aN
	ak = U
h:
	ca = m.G1
	if ca == 0 {
		goto av
	}
	al = V
	aO = ak
ar:
	cb = m.G1
	if cb == 0 {
		goto aw
	}
	am = al
ax:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(Q == 2) != 0 {
		goto ay
	}
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = 1
	cp = m.G1
	if cp == aQ {
		u = E
		v = P
		w = c
		x = g
		y = p
		z = k
		A = aQ
		goto a
	}
	G = aP
	goto y
af:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d = bN
	aH = bP
	aI = bO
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
	aq = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	aP = 0
	goto i
ah:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	Q = bW
	goto ai
aj:
	bY = m.G0
	aJ = bY - 16
	m.G0 = aJ
	R = base.B2i32(d&255 == 14)
	F = aJ
	goto ak
al:
	if R != 0 {
		V = d
		ak = R
		goto h
	}
	S = base.B2i32(d == 0)
	goto am
an:
	if S != 0 {
		ai = S
		goto e
	}
	ah = d & 3
	if ah != 0 {
		ai = ah
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&31 == 20 {
		V = d
		ak = ah
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = base.B2i32(aK&31 != 5)
	if aK&31 != 5 {
		ai = b2
		goto e
	}
	U = d
	goto as
e:
	aj = ai
	goto ao
ap:
	m.StepsLeft = b - 1
	b4 = Fn6065(m, d, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		an = d
		ao = aj
		ap = 0
		goto d
	}
	T = b4
	goto aq
at:
	m.StepsLeft = b - 1
	b8 = Fn7913(m, U)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b9 = m.G1
	if b9 == aM {
		an = d
		ao = U
		ap = aM
		goto d
	}
	aN = b8
	goto au
av:
	m.G0 = F + 16
	aP = V
	goto i
aw:
	*(*int32)(unsafe.Add(a, uint32(F))) = al
	cc = *(*int32)(unsafe.Add(a, _consts[49]))
	am = cc
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16860219, F)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		an = am
		ao = aO
		ap = 2
		goto d
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	cr = Fn8702(m, K, E, c, G, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		u = E
		v = G
		w = c
		x = g
		y = p
		z = k
		A = 2
		goto a
	}
	H = cr
	goto A
B:
	cu = base.B2i32(H == 10)
	if H == 10 {
		goto aB
	}
	aR = H
aC:
	a6 = cu
	a7 = G
	a8 = g
	a9 = p
	ba = k
	at = aR
	goto U
aB:
	aR = 0
	goto aC
D:
	if e == 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	q = e + 4
c:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = q
	r = cw
	s = g & -3
	goto E
j:
	switch e {
	case 0:
		q = 18731348
		goto c
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if e&1 != 0 {
		goto aF
	}
	aT = 18732892
aG:
	q = aT
	goto c
aE:
	q = 18731344
	goto c
aD:
	q = 18731340
	goto c
aF:
	aT = 18731276
	goto aG
F:
	aU = 1
	m.StepsLeft = b - 1
	cy = Fn8605(m, r, l, 0, aU)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aU {
		u = l
		v = ar
		w = e
		x = r
		y = s
		z = k
		A = 3
		goto a
	}
	t = cy
	goto G
H:
	W = k
	goto I
J:
	if W != 0 {
		goto k
	}
	if s == 0 {
		goto aH
	}
aI:
	aV = 8
	cD = *(*int32)(unsafe.Add(a, uint32(t+aV)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	aW = cE & 15
	a2 = aW
	a3 = t
	as = base.B2i32(aW != aV)
	goto P
k:
	if s != 0 {
		goto aJ
	}
	aX = 0
aK:
	if l&1 != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	cF = Fn7914(m, l)
	a = m.M
	b = m.StepsLeft
	aY = cF
aM:
	X = aY
	Y = aX
	goto K
aH:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if cC&8 != 0 {
		goto k
	}
	goto aI
aJ:
	aX = 6
	goto aK
aL:
	aY = l<<8 | 14
	goto aM
L:
	m.StepsLeft = b - 1
	cH = Fn8702(m, K, r, e, X, Y)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		u = X
		v = Y
		w = e
		x = r
		y = s
		z = W
		A = 4
		goto a
	}
	Z = cH
	goto M
N:
	a0 = X
	a1 = Z
	goto O
Q:
	a4 = 6
	goto R
S:
	a5 = as
	goto T
V:
	m.G0 = o + 16
	m.StepsLeft = b
	return at
W:
	bb = 1
	m.StepsLeft = b - 1
	Fn8570(m, aa, bb, 2)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == bb {
		u = aa
		v = au
		w = av
		x = aw
		y = ax
		z = ay
		A = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	cf = Fn7914(m, l)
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
	ch = Fn8702(m, e, o, W, X, 6)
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
	cn = Fn8587(m, o, 2961, n)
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
	Fn3962(m, af, 16964780, bf)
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
	cW = Fn4428(m, ag, bh, 32794, 1610612736, bh, 16)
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
	Fn4438(m)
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
	c1 = Fn4561(m, T)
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
	df = Fn7914(m, l)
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
	dh = *(*int32)(unsafe.Add(a, _consts[107]))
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
	dj = Fn4115(m, 4718, aj, 4719, ai, c)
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
	Fn4584(m, dn)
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
	Fn3962(m, aO, 16957968, aP)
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
	Fn3962(m, aS, 16957968, aT)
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
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4584(m, n)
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
	Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
ah:
	m.StepsLeft = b - 1
	Fn9065(m, at, R, ar, as)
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
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if dt&1 != 0 {
		E = A
		t = bA
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[58]))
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
	dx = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bG = *(*int32)(unsafe.Add(a, _consts[61]))
	bH = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn9054(m, az, aa, X)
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
	Fn4584(m, p)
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
	Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	goto c
aU:
	m.StepsLeft = b - 1
	Fn9065(m, aM, af, aK, aL)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto aV
	}
	goto c
M:
	eX = *(*int32)(unsafe.Add(a, _consts[58]))
	if base.B2i32(eX == 0)&t != 0 {
		goto a1
	}
a2:
	m.G0 = l + 16
	m.StepsLeft = b
	return aF + ak
a1:
	ah = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn9185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bT = Fn9150(m, e, f, 4)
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
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16787901
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16908058
	*(*int32)(unsafe.Add(a, uint32(r))) = 16950846
	am = r
	goto ah
ai:
	m.StepsLeft = b - 1
	ch = Fn9792(m, 18700336, 17010044, am)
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
	cM = *(*int32)(unsafe.Add(a, _consts[108]))
	an = cM
	goto as
at:
	ba = 1
	m.StepsLeft = b - 1
	cO = Fn9797(m, 17001210, 33, ba, an)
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
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16788521
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16908058
	*(*int32)(unsafe.Add(a, uint32(s))) = 16950791
	aw = s
	goto aD
aE:
	m.StepsLeft = b - 1
	dl = Fn9792(m, 18700336, 17010044, aw)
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
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16788521
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908058
	*(*int32)(unsafe.Add(a, uint32(t))) = 16950791
	ax = t
	goto aO
aP:
	m.StepsLeft = b - 1
	dS = Fn9792(m, 18700336, 17010044, ax)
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
func Fn9391(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var g, ay, az, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, c, j, L, N, O, P, Q, R, S, T, aN, aO, aP, aQ, aR int32
	var aS, aT, z, aU, aV, b, U, aW, V, aX, n, o, p, q, r, s int32
	var t, u, aY, W, aZ, a0, i, a1, X, A, a2, B, Y, Z, a3, aa int32
	var ab, a4, ac, ad, a5, a6, ae, af, a7, k, C, l, D, ag, ah, a8 int32
	var a9, ba, v, E, F, G, bb, bc, bd, be, bf, bg, w, bh, bi, bj int32
	var bk, x, H, I, J, bl, bm, bn, bo, bp, bq, br, bs, ai, aj, bt int32
	var bu, ak, bv, bw, bx, by, bz, bA, bB, y, bC, bD, bE, al, am, bF int32
	var K, bG, an, bH, ao, ap, aq, ar, as, at, au, av, aw, bI, bJ, bK int32
	var bL, bM, bN, f, bO, bP, bQ int32
	var d, ax int64
	g = 0
	ay = m.G1
	if ay == 2 {
		goto c
	}
	c = l0
	j = l1
	L = g
	N = g
	O = g
	P = g
	Q = g
	R = g
	S = g
	T = g
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	z = g
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	n = L
	o = N
	p = O
	q = P
	r = Q
	s = R
	t = S
	u = T
h:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(z == W) != 0 {
		goto i
	}
	i = p
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	k = j
	C = o
	l = q
	D = r
	ag = s
	ah = t
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = C
	E = ag
	F = ah
	G = u
n:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(z == 1) != 0 {
		goto o
	}
	K = v
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
r:
	an = K
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 40
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aD
	j = aM
	L = aE
	N = aF
	O = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	T = aL
	goto d
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = av
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 40
	m.StepsLeft = h
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	z = aT
	goto f
g:
	aV = m.G0
	b = aV - 96
	m.G0 = b
	U = c + 28
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aW + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	n = b
	o = b + 40
	p = V
	q = aX
	r = b + 32
	s = b + 24
	t = b + 16
	u = b + 8
	goto h
i:
	m.StepsLeft = h - 1
	aZ = Fn9235(m, q, p, 32, o, r, s, t, u, n)
	a = m.M
	h = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		ao = j
		ap = o
		aq = p
		ar = q
		as = r
		at = s
		au = t
		av = u
		aw = 0
		goto a
	}
	i = aZ
	goto j
k:
	X = 8
	A = j + X
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = j + 4
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = 32
	Z = c + 172
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i+X))) = base.I64_extend_i32_u(a2-Y)<<(uint(ax)%64) | base.I64_extend_i32_u(Y-a3)
	aa = 32
	ab = i + aa
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = a4 - ac
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_extend_i32_u(ad)<<(uint(ax)%64) | base.I64_extend_i32_u(ac-a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	af = c + aa
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	k = ae
	C = base.B2i32(ae != a7)
	l = a6
	D = af
	ag = ab
	ah = ad
	goto l
m:
	if C != 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if l == a9 {
		ba = *(*int32)(unsafe.Add(a, uint32(c+40)))
		an = ba
		goto s
	}
u:
	v = c + 4
	E = c + 40
	F = c + 364
	G = l - k
	goto n
o:
	bc = m.G1
	if bc == 2 {
		goto v
	}
	x = v
	H = F
	I = k
	J = G
w:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto x
	}
	ai = 0
y:
	if base.B2i32(bl == 0)|base.B2i32(ai == 0) != 0 {
		goto z
	}
	ak = x
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = 1
	bF = m.G1
	if bF == am {
		ao = k
		ap = v
		aq = i
		ar = l
		as = D
		at = E
		au = F
		av = G
		aw = am
		goto a
	}
	K = al
	goto p
v:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bh
	H = bi
	I = bj
	J = bk
	goto w
C:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = J
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	al = 0
	goto b
x:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ai = bs
	goto y
z:
	aj = 0
	m.StepsLeft = h - 1
	bt = Fn9189(m, x, H, I, J, aj)
	a = m.M
	h = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto C
	}
	ak = bt
	goto A
B:
	al = ak
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = K
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = an
	m.G0 = n + 96
	m.StepsLeft = h
	return i
}
