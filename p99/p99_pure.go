package p99

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p89"
	"math"
	"unsafe"
)

func Fn117(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, cW, cX, cY, cZ, c0, h, c1, c2, c3, c4, c5, c6, r, aM, V int32
	var j, T, bp, c7, c8, c9, da, db, dc, dd, k, de, df, bq, dg, g int32
	var br, dh, W, di, bs, aN, dj, dk, dl, dm, dn, X, do, dp, dq, dr int32
	var Y, aO, bt, bu, ds, dt, du, dv, dw, dx, dy, bv, dz, dA, dB, aP int32
	var aQ, dC, bw, dD, dE, bx, dF, dG, dH, dI, dJ, dK, dL, Z, dM, dN int32
	var dO, by, dP, aR, dQ, dR, dS, aa, ab, ac, dT, dU, dV, dW, dX, dY int32
	var ad, dZ, d0, d1, d2, ae, aS, aT, aU, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, bz, bA, eb, ec, bB, ed, ee, ef, eg, eh, ei, ej, af, ek, el int32
	var em, bC, bD, en, aV, eo, bE, U, e, ep, ag, eq, ah, er, ai, es int32
	var et, eu, aW, ev, bF, bG, ew, bH, ex, bI, aj, ey, ak, ez, eA, al int32
	var eB, eC, eD, eE, eF, am, eG, eH, eI, bJ, bK, bL, eJ, eK, eL, eM int32
	var eN, eO, eP, aX, eQ, eR, aY, bM, eS, an, ao, aZ, eT, bN, eU, eV int32
	var l, eW, a0, eX, eY, eZ, bO, e0, e1, bP, bQ, bR, e2, e3, e4, e5 int32
	var e6, e7, ap, e8, e9, fa, bS, fb, a1, fc, s, fd, aq, fe, ar, ff int32
	var fg, as, fh, fi, fj, fk, fl, at, fm, fn, fo, bT, bU, bV, fp, fq int32
	var fr, fs, ft, fu, fv, a2, fw, fx, a3, bW, fy, au, av, a4, fz, bX int32
	var fA, fB, n, fC, a5, fD, fE, fF, bY, fG, fH, bZ, b0, b1, fI, fJ int32
	var fK, fL, fM, fN, aw, fO, fP, fQ, b2, fR, a6, fS, a7, fT, ax, fU int32
	var fV, fW, a8, fX, ay, az, fY, b3, b4, C, a9, D, b5, b6, aA, E int32
	var F, G, b7, ba, b8, fZ, aB, f0, f1, f2, f3, f4, aC, f5, f6, f7 int32
	var b9, ca, cb, f8, f9, ga, gb, gc, gd, ge, bb, gf, gg, bc, cc, gh int32
	var aD, aE, bd, gi, cd, gj, gk, o, gl, be, gm, gn, gp, ce, gq, gr int32
	var cf, cg, ch, gs, gt, gu, gv, gw, gx, aF, gy, gz, gA, ci, gB, cj int32
	var t, gC, u, v, w, x, gD, gE, gF, gG, gH, gI, i, gJ, gK, gL int32
	var gM, gN, gO, d, c, H, p, I, bf, ck, cl, J, K, cm, cn, aG int64
	var co, cp, cq, cr, cs, ct, bg, cu, bh, cv, L, cw, cx, aH, cy, cz int64
	var cA, cB, cC, cD, cE, q, cF, cG, cH, f, cI, cJ, bi, cK, cL, cM int64
	var cN, bj, N, cO, O, P, Q, cP, cQ, cR, y, z, A int64
	var gP, R, cS, aI, gQ, bk, aJ, cT, aK, gR, bl, bm, cU, cV, S, bn float64
	var gS, bo, B float64
	aL = 0
	cW = m.G1
	if cW == 2 {
		goto o
	}
	r = l0
	d = l1
	aM = l2
	c = l3
	V = l4
	j = l5
	T = l6
	H = 0
	bp = aL
	R = float64(0)
p:
	c7 = m.G1
	if c7 == 2 {
		goto q
	}
	k = aL
r:
	de = m.G1
	if de == 0 {
		goto s
	}
	g = bp
	br = aL
t:
	dh = m.G1
	if dh == 0 {
		goto u
	}
	W = aM
v:
	di = m.G1
	bs = 0
	if base.B2i32(di == bs)|base.B2i32(k == bs) != 0 {
		goto w
	}
	aR = W
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	aa = r
	ab = aR
	ac = V
z:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	aV = ab
B:
	eo = m.G1
	if eo == 0 {
		t = aV
		goto b
	}
	bE = aa
	U = aV
	e = ac
C:
	ep = m.G1
	if ep != 0 {
		goto D
	}
	ag = base.B2i32(c < 2147483647)
E:
	eq = m.G1
	if eq == 0 {
		goto F
	}
	ah = ag
G:
	er = m.G1
	if er == 0 {
		goto H
	}
	ai = ah
I:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
	aW = U
K:
	ev = m.G1
	if ev == 0 {
		t = aW
		goto b
	}
	bF = ai
	bG = aW
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	bI = bF
	aj = bG
N:
	ey = m.G1
	if ey != 0 {
		goto O
	}
	ak = base.B2i32(-2147483648 < c)
P:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	aI = R
R:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	a1 = aj
T:
	fc = m.G1
	if fc == 0 {
		t = a1
		goto b
	}
	s = a1
	aJ = aI
U:
	fd = m.G1
	if fd == 0 {
		goto V
	}
	aq = ak
	p = H
W:
	fe = m.G1
	if fe == 0 {
		goto X
	}
	ar = aq
Y:
	ff = m.G1
	if ff == 0 {
		goto Z
	}
	aK = aJ
aa:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 4) != 0 {
		goto ab
	}
	a6 = s
ac:
	fS = m.G1
	if fS == 0 {
		t = a6
		goto b
	}
	a7 = a6
	bm = aK
ad:
	fT = m.G1
	if fT != 0 {
		goto ae
	}
	ax = T - j
af:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(k == 5) != 0 {
		goto ag
	}
	a8 = a7
ah:
	fX = m.G1
	if fX == 0 {
		t = a8
		goto b
	}
	ay = ax
	az = a8
	cU = bm
ai:
	fY = m.G1
	if fY == 0 {
		goto aj
	}
	b7 = ay
	cP = d
	ba = az
	cQ = c
	b8 = e
	cR = p
	bn = cU
ak:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(k == 6) != 0 {
		goto al
	}
	cj = ba
am:
	t = cj
b:
	gC = m.G1
	if gC == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 56
	c0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gM = *(*int64)(unsafe.Add(a, uint32(h)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	gN = *(*int64)(unsafe.Add(a, uint32(h)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	gP = *(*float64)(unsafe.Add(a, uint32(h)+48))
	gO = *(*int64)(unsafe.Add(a, uint32(h)+4))
	r = c1
	d = gO
	aM = c2
	c = gM
	V = c3
	j = c4
	T = c5
	H = gN
	bp = c6
	R = gP
	goto p
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = x
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = g
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = B
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 56
	m.StepsLeft = b
	return 0
q:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	k = dd
	goto r
s:
	df = m.G0
	bq = df - 48
	m.G0 = bq
	dg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = bq
	br = base.B2i32(dg == 0)
	goto t
u:
	if br != 0 {
		bE = r
		U = aM
		e = V
		goto C
	}
	W = T - j
	goto v
w:
	aN = 0
	dj = m.G1
	if dj == 2 {
		goto ao
	}
	Y = j
	aO = W
	bt = aN
	bu = aN
ap:
	ds = m.G1
	if ds == 2 {
		goto aq
	}
	bv = aN
ar:
	dz = m.G1
	if dz == 0 {
		goto as
	}
	aP = bt
	aQ = bu
at:
	dC = m.G1
	bw = 0
	if base.B2i32(dC == bw)|base.B2i32(bv == bw) != 0 {
		goto au
	}
	bx = Y
av:
	dF = m.G1
	if dF == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dP = m.G1
	if dP == 1 {
		u = r
		y = d
		v = W
		z = c
		w = V
		A = H
		B = R
		x = 0
		goto a
	}
	aR = by
	goto x
ao:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	dp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = do
	aO = dp
	bt = dr
	bu = dq
	goto ap
ax:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aP
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	by = 0
	goto g
aq:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bv = dy
	goto ar
as:
	dA = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	dB = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aP = dA
	aQ = dB
	goto at
au:
	m.StepsLeft = b - 1
	dD = Fn9412(m, aP, Y, aO, aQ)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto ax
	}
	bx = dD
	goto av
aw:
	by = bx
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aR
	dR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aa = dS
	ab = dR
	ac = g + 44
	goto z
A:
	dU = m.G1
	if dU == 2 {
		goto ay
	}
	ae = ab
	aS = aa
	aT = 1
	aU = ac
az:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto aA
	}
	bz = 0
aB:
	if base.B2i32(d3 == 0)|base.B2i32(bz == 0) != 0 {
		goto aC
	}
	bB = ae
aD:
	ed = m.G1
	if ed == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bD = 1
	en = m.G1
	if en == bD {
		u = aa
		y = d
		v = ab
		z = c
		w = ac
		A = H
		B = R
		x = bD
		goto a
	}
	aV = bC
	goto B
ay:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = dZ
	aS = d0
	aT = d1
	aU = d2
	goto az
aF:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bC = 0
	goto h
aA:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bz = ea
	goto aB
aC:
	bA = 1
	m.StepsLeft = b - 1
	eb = Fn10805(m, ae, aS, aT, aU, bA)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bA {
		goto aF
	}
	bB = eb
	goto aD
aE:
	bC = bB
	goto h
D:
	ag = bE
	goto E
F:
	if ag != 0 {
		bI = ag
		aj = U
		goto N
	}
	ah = base.B2i32(d != 0)
	goto G
H:
	if ah != 0 {
		bF = ah
		bG = U
		goto L
	}
	ai = T - j
	goto I
J:
	m.StepsLeft = b - 1
	et = Fn130(m, j, ai)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		u = ai
		y = d
		v = U
		z = c
		w = e
		A = H
		B = R
		x = 2
		goto a
	}
	aW = et
	goto K
M:
	if e != 0 {
		goto aG
	}
	bH = 28474992
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	t = ex
	goto b
aG:
	bH = 28474996
	goto aH
O:
	ak = bI
	goto P
Q:
	if ak != 0 {
		s = aj
		aJ = R
		goto U
	}
	if e != 0 {
		goto aI
	}
	cS = float64(0)
aJ:
	aI = cS
	goto R
aI:
	cS = math.Float64frombits(uint64(0x8000000000000000))
	goto aJ
S:
	al = 0
	eB = m.G1
	if eB == 2 {
		goto aK
	}
	bk = aI
	bJ = al
	bK = al
	bL = al
aL:
	eJ = m.G1
	if eJ == 2 {
		goto aM
	}
	aX = al
aN:
	eQ = m.G1
	if eQ == 0 {
		goto aO
	}
	an = bJ
	ao = bK
	aZ = bL
aP:
	eT = m.G1
	bN = 0
	if base.B2i32(eT == bN)|base.B2i32(aX == bN) != 0 {
		goto aQ
	}
	l = an
aR:
	eW = m.G1
	if eW == 0 {
		goto aS
	}
	a0 = ao
aT:
	eX = m.G1
	if eX == 0 {
		goto aU
	}
aV:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aX == 1) != 0 {
		goto aW
	}
d:
	e1 = m.G1
	if e1 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fb = m.G1
	if fb == 1 {
		u = ak
		y = d
		v = aj
		z = c
		w = e
		A = H
		B = aI
		x = 3
		goto a
	}
	a1 = bS
	goto T
aK:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 20
	eF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eF)))
	gQ = *(*float64)(unsafe.Add(a, uint32(am)))
	eG = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(am)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bk = gQ
	bJ = eI
	bK = eG
	bL = eH
	goto aL
j:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bR
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*float64)(unsafe.Add(a, uint32(ap))) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aZ
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	bS = 0
	goto i
aM:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aX = eP
	goto aN
aO:
	eR = m.G0
	aY = eR - 16
	m.G0 = aY
	m.StepsLeft = b - 1
	bM = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	eS = *(*int32)(unsafe.Add(a, _consts[2]))
	an = bM
	ao = eS
	aZ = aY
	goto aP
aQ:
	m.StepsLeft = b - 1
	eU = Fn5541(m, an, ao, 4, 20)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bP = an
		bQ = ao
		bR = 0
		goto j
	}
	l = eU
	goto aR
aS:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = bk
	a0 = base.B2i32(l == 0)
	goto aT
aU:
	if a0 != 0 {
		goto d
	}
	if l&3 != 0 {
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if eY&8 != 0 {
		goto d
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn10498(m, l)
	a = m.M
	b = m.StepsLeft
	bO = 1
	e0 = m.G1
	if e0 == bO {
		bP = l
		bQ = a0
		bR = bO
		goto j
	}
	goto d
aX:
	m.G0 = aZ + 16
	bS = l
	goto i
V:
	aq = base.B2i32(18 < s)
	p = base.I64_extend_i32_s(s) + c
	goto W
X:
	if base.B2i32(aq == 0)&base.B2i32(-308 < p) != 0 {
		ay = aq
		az = s
		cU = aJ
		goto ai
	}
	ar = base.B2i32(-325 < p)
	goto Y
Z:
	if ar != 0 {
		a7 = s
		bm = aJ
		goto ad
	}
	if e != 0 {
		goto aY
	}
	cT = float64(0)
aZ:
	aK = cT
	goto aa
aY:
	cT = math.Float64frombits(uint64(0x8000000000000000))
	goto aZ
ab:
	as = 0
	fh = m.G1
	if fh == 2 {
		goto a0
	}
	bl = aK
	bT = as
	bU = as
	bV = as
a1:
	fp = m.G1
	if fp == 2 {
		goto a2
	}
	a2 = as
a3:
	fw = m.G1
	if fw == 0 {
		goto a4
	}
	au = bT
	av = bU
	a4 = bV
a5:
	fz = m.G1
	bX = 0
	if base.B2i32(fz == bX)|base.B2i32(a2 == bX) != 0 {
		goto a6
	}
	n = au
a7:
	fC = m.G1
	if fC == 0 {
		goto a8
	}
	a5 = av
a9:
	fD = m.G1
	if fD == 0 {
		goto ba
	}
bb:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(a2 == 1) != 0 {
		goto bc
	}
e:
	fH = m.G1
	if fH == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fR = m.G1
	if fR == 1 {
		u = ar
		y = d
		v = s
		z = c
		w = e
		A = p
		B = aK
		x = 4
		goto a
	}
	a6 = b2
	goto ac
a0:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 20
	fl = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fl)))
	gR = *(*float64)(unsafe.Add(a, uint32(at)))
	fm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(at)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bl = gR
	bT = fo
	bU = fm
	bV = fn
	goto a1
l:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = b1
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*float64)(unsafe.Add(a, uint32(aw))) = bl
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = a4
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	b2 = 0
	goto k
a2:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	a2 = fv
	goto a3
a4:
	fx = m.G0
	a3 = fx - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	bW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = bW
	fy = *(*int32)(unsafe.Add(a, _consts[2]))
	au = bW
	av = fy
	a4 = a3
	goto a5
a6:
	m.StepsLeft = b - 1
	fA = Fn5541(m, au, av, 4, 20)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bZ = au
		b0 = av
		b1 = 0
		goto l
	}
	n = fA
	goto a7
a8:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = bl
	a5 = base.B2i32(n == 0)
	goto a9
ba:
	if a5 != 0 {
		goto e
	}
	if n&3 != 0 {
		goto e
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if fE&8 != 0 {
		goto e
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10498(m, n)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fG = m.G1
	if fG == bY {
		bZ = n
		b0 = a5
		b1 = bY
		goto l
	}
	goto e
bd:
	m.G0 = a4 + 16
	b2 = n
	goto k
ae:
	ax = ar
	goto af
ag:
	m.StepsLeft = b - 1
	fV = Fn130(m, j, ax)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		u = ax
		y = d
		v = a7
		z = c
		w = e
		A = p
		B = bm
		x = 5
		goto a
	}
	a8 = fV
	goto ah
aj:
	if e != 0 {
		goto be
	}
	cV = float64(0)
bf:
	if d == 0 {
		E = ay
		O = d
		F = az
		P = c
		G = e
		Q = p
		S = cV
		goto c
	}
	if e != 0 {
		goto bg
	}
	I = 0
bh:
	if 309 <= c {
		E = ay
		O = d
		F = az
		P = c
		G = e
		Q = p
		S = base.F64_reinterpret_i64(I | 9218868437227405312)
		goto c
	}
	b3 = g + 16
	b4 = base.I32_wrap_i64(c)
	C = b4 << 4
	bf = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	ck = 0
	cl = base.I64_clz(d)
	J = d << (uint(cl) % 64)
	K = 32
	cm = int64(uint64(J) >> (uint(K) % 64))
	cn = int64(uint64(bf) >> (uint(K) % 64))
	aG = 4294967295
	co = J & aG
	cp = bf & aG
	cq = co * cp
	cr = int64(uint64(cq)>>(uint(K)%64)) + co*cn
	cs = cp*cm + cr&aG
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = bf*ck + ck*J + cm*cn + int64(uint64(cr)>>(uint(K)%64)) + int64(uint64(cs)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(b3))) = cq&aG | cs<<(uint(K)%64)
	a9 = base.I32_wrap_i64(cl)
	ct = *(*int64)(unsafe.Add(a, uint32(g)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(g)+24))
	cu = 511
	if bg&cu == cu {
		goto bi
	}
	q = bg
	cF = ct
bj:
	cG = int64(uint64(q) >> 63)
	cH = cG + 9
	f = int64(uint64(q) >> (uint(cH) % 64))
	D = base.I32_wrap_i64(cG) + (a9 ^ 63 + b4*217706>>16)
	if D <= -1023 {
		goto bk
	}
	if f<<(uint(cH)%64) == q {
		goto bl
	}
	cL = f
bm:
	if f&3 == 1 {
		goto bn
	}
	cM = f
bo:
	if uint64(cF) < 2 {
		goto bp
	}
	cN = f
bq:
	if uint64(c+4) < 28 {
		goto br
	}
	bj = f
bs:
	N = bj&1 + bj
	b5 = base.B2i32(18014398509481983 < uint64(N))
	if 18014398509481983 < uint64(N) {
		goto bt
	}
	b6 = 1023
bu:
	aA = b6 + D
	if 2047 <= uint32(aA) {
		E = b5
		O = f
		F = aA
		P = N
		G = C
		Q = q
		S = base.F64_reinterpret_i64(I | 9218868437227405312)
		goto c
	}
	if 18014398509481983 < uint64(N) {
		goto bv
	}
	cO = int64(uint64(N)>>1) & 9218868437227405311
bw:
	E = b5
	O = f
	F = aA
	P = N
	G = C
	Q = q
	S = base.F64_reinterpret_i64(I | (base.I64_extend_i32_u(aA)<<52 | cO))
c:
	b7 = E
	cP = O
	ba = F
	cQ = P
	b8 = G
	cR = Q
	bn = S
	goto ak
be:
	cV = math.Float64frombits(uint64(0x8000000000000000))
	goto bf
bg:
	I = int64(-9223372036854775807 - 1)
	goto bh
bi:
	bh = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	cv = 0
	L = 32
	cw = int64(uint64(J) >> (uint(L) % 64))
	cx = int64(uint64(bh) >> (uint(L) % 64))
	aH = 4294967295
	cy = J & aH
	cz = bh & aH
	cA = cy * cz
	cB = int64(uint64(cA)>>(uint(L)%64)) + cy*cx
	cC = cz*cw + cB&aH
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bh*cv + cv*J + cw*cx + int64(uint64(cB)>>(uint(L)%64)) + int64(uint64(cC)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(g))) = cA&aH | cC<<(uint(L)%64)
	cD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cE = ct + cD
	q = bg + base.I64_extend_i32_u(base.B2i32(uint64(cE) < uint64(cD)))
	cF = cE
	goto bj
bk:
	if uint32(D) <= 4294966210 {
		E = a9
		O = f
		F = D
		P = c
		G = C
		Q = q
		S = base.F64_reinterpret_i64(I)
		goto c
	}
	cI = int64(uint64(f) >> (uint(base.I64_extend_i32_u(-1022-D)) % 64))
	cJ = 1
	bi = cI&cJ + cI
	if 9007199254740991 < uint64(bi) {
		goto bx
	}
	cK = 0
by:
	E = a9
	O = f
	F = D
	P = bi
	G = C
	Q = q
	S = base.F64_reinterpret_i64(I | (int64(uint64(bi)>>(uint(cJ)%64)) | cK))
	goto c
bx:
	cK = 4503599627370496
	goto by
bl:
	cL = f & 72057594037927932
	goto bm
bn:
	cM = cL
	goto bo
bp:
	cN = cM
	goto bq
br:
	bj = cN
	goto bs
bt:
	b6 = 1024
	goto bu
bv:
	cO = 0
	goto bw
al:
	aB = 0
	f0 = m.G1
	if f0 == 2 {
		goto bz
	}
	bo = bn
	b9 = aB
	ca = aB
	cb = aB
bA:
	f8 = m.G1
	if f8 == 2 {
		goto bB
	}
	bb = aB
bC:
	gf = m.G1
	if gf == 0 {
		goto bD
	}
	aD = b9
	aE = ca
	bd = cb
bE:
	gi = m.G1
	cd = 0
	if base.B2i32(gi == cd)|base.B2i32(bb == cd) != 0 {
		goto bF
	}
	o = aD
bG:
	gl = m.G1
	if gl == 0 {
		goto bH
	}
	be = aE
bI:
	gm = m.G1
	if gm == 0 {
		goto bJ
	}
bK:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(bb == 1) != 0 {
		goto bL
	}
f:
	gr = m.G1
	if gr == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gB = m.G1
	if gB == 1 {
		u = b7
		y = cP
		v = ba
		z = cQ
		w = b8
		A = cR
		B = bn
		x = 6
		goto a
	}
	cj = ci
	goto am
bz:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 20
	f4 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(f4)))
	gS = *(*float64)(unsafe.Add(a, uint32(aC)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bo = gS
	b9 = f7
	ca = f5
	cb = f6
	goto bA
n:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = ch
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = bo
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = bd
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 20
	ci = 0
	goto m
bB:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bb = ge
	goto bC
bD:
	gg = m.G0
	bc = gg - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	cc = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cc
	gh = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = cc
	aE = gh
	bd = bc
	goto bE
bF:
	m.StepsLeft = b - 1
	gj = Fn5541(m, aD, aE, 4, 20)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		cf = aD
		cg = aE
		ch = 0
		goto n
	}
	o = gj
	goto bG
bH:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = bo
	be = base.B2i32(o == 0)
	goto bI
bJ:
	if be != 0 {
		goto f
	}
	if o&3 != 0 {
		goto f
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if gn&8 != 0 {
		goto f
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn10498(m, o)
	a = m.M
	b = m.StepsLeft
	ce = 1
	gq = m.G1
	if gq == ce {
		cf = o
		cg = be
		ch = ce
		goto n
	}
	goto f
bM:
	m.G0 = bd + 16
	ci = o
	goto m
an:
	m.G0 = g + 48
	m.StepsLeft = b
	return t
}
func Fn156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bh, bi, bj, bk, bl, w, bm, bn, bo, bp, bq, br, c, e, aT int32
	var X, q, r, bs, bt, bu, bv, bw, bx, by, f, bz, B, bA, al, am int32
	var Y, C, bB, aU, an, bC, aV, bD, bE, D, bF, bG, aW, aX, ao, t int32
	var u, bH, E, aY, ap, aq, ar, bI, aZ, bJ, bK, a0, F, bL, a1, bM int32
	var G, bN, a2, a3, d, as, g, h, bO, Z, at, au, bP, bQ, bR, av int32
	var bS, a4, bT, s, a5, H, aa, bU, aw, ax, bV, bW, ay, bX, a6, I int32
	var ab, bY, az, aA, bZ, b0, aB, b1, a7, J, ac, b2, aC, aD, b3, b4 int32
	var aE, b5, a8, K, ad, b6, aF, aG, b7, b8, aH, b9, a9, L, ae, ca int32
	var aI, aJ, cb, cc, aK, cd, ba, N, v, ce, cf, cg, ch, x, ci, aL int32
	var aM, af, cj, ck, ag, ah, ai, aj, ak, cl, O, P, Q, R, S, cm int32
	var cn, co, aN, aO, aP, aQ, aR, cp, cq, cr, y, T, U, V, W, cs int32
	var ct, cu, bb, bc, bd, be, bf, cv, cw, aS, cx, cy, cz, i, j, k int32
	var l, n, o, p, cA, cB, cC, cD, cE, cF, z, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, bg int64
	A = 0
	bh = m.G1
	if bh == 2 {
		goto k
	}
	c = l0
	e = l1
	aT = A
	X = A
	q = A
	r = A
l:
	bs = m.G1
	if bs == 2 {
		goto m
	}
	f = A
n:
	bz = m.G1
	if bz != 0 {
		goto o
	}
	B = base.B2i32(c == 0)
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	Y = B
	C = X
r:
	bB = m.G1
	if Y != 0 {
		goto s
	}
	aU = 1
t:
	an = 0
	bC = m.G1
	if base.B2i32(bC == an)|base.B2i32(f == an) != 0 {
		goto u
	}
	aV = an
v:
	if aV != 0 {
		goto w
	}
x:
	bE = m.G1
	if bE != 0 {
		goto y
	}
	D = base.B2i32(c == e)
z:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	ao = D
	t = C
	u = r
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	aq = ao
	ar = q
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	a0 = aq
	F = ar
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	d = a0
	as = t
	g = F
	h = u
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	au = as
L:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	av = au
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	H = e
	aa = av
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	ax = aa
T:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
V:
	ay = ax
f:
	bX = m.G1
	if bX == 0 {
		goto W
	}
	I = H
	ab = ay
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	aA = ab
Z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
ab:
	aB = aA
g:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	J = I
	ac = aB
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	aD = ac
af:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
ah:
	aE = aD
h:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	K = J
	ad = aE
aj:
	b6 = m.G1
	if b6 == 0 {
		goto ak
	}
	aG = ad
al:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
an:
	aH = aG
i:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
	L = K
	ae = aH
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	aJ = ae
ar:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	aK = aJ
j:
	cd = m.G1
	if cd == 0 {
		goto au
	}
	N = L
	v = aK
av:
	ce = m.G1
	if ce == 0 {
		goto aw
	}
ax:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
b:
	ch = m.G1
	if ch == 0 {
		goto az
	}
	aM = N
	af = d
aA:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
aC:
	ag = aM
	ah = af
	ai = v
	aj = g
	ak = h
c:
	cl = m.G1
	if cl == 0 {
		goto aD
	}
	O = ag
	P = ah
	Q = ai
	R = aj
	S = ak
d:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	aN = O
	aO = P
	aP = Q
	aQ = R
	aR = S
aH:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 11) != 0 {
		goto aI
	}
aJ:
	cr = m.G1
	if cr == 0 {
		goto aK
	}
	y = aN
	T = aO
	U = aP
	V = aQ
	W = aR
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
aM:
	cu = m.G1
	if cu == 0 {
		goto aN
	}
	bb = y
	bc = T
	bd = U
	be = V
	bf = W
aO:
	cv = m.G1
	if cv == 0 {
		goto aP
	}
	aS = c
aQ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 13) != 0 {
		goto aR
	}
aS:
	cz = m.G1
	if cz == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	br = *(*int32)(unsafe.Add(a, uint32(w)+20))
	c = bm
	e = bn
	aT = bo
	X = bp
	q = br
	r = bq
	goto l
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = p
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	m.StepsLeft = b
	return 0
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto n
o:
	B = aT
	goto p
q:
	if B != 0 {
		O = e
		P = B
		Q = X
		R = q
		S = r
		goto d
	}
	if c&3 != 0 {
		O = e
		P = B
		Q = X
		R = q
		S = r
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = al & 2048
	if am != 0 {
		O = e
		P = al
		Q = am
		R = q
		S = r
		goto d
	}
	Y = base.B2i32(al&16415 != 16389)
	C = am
	goto r
s:
	aU = bB
	goto t
u:
	aV = aU
	goto v
w:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = c
		j = e
		k = Y
		l = C
		n = q
		o = r
		p = 0
		goto a
	}
	goto x
y:
	D = Y
	goto z
A:
	if D != 0 {
		ag = e
		ah = D
		ai = C
		aj = q
		ak = r
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		aN = e
		aO = D
		aP = C
		aQ = q
		aR = r
		goto aH
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = aW & -2
	ao = aX
	t = aW
	u = aX
	goto B
C:
	E = ao
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = base.B2i32(E == 25588240)
	if E == 25588240 {
		a0 = E
		F = aY
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if ap != 0 {
		E = ap
		goto aU
	}
	aq = ap
	ar = aY
	goto D
E:
	m.StepsLeft = b - 1
	Fn5019(m, u, 25588240)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	bJ = m.G1
	if bJ == aZ {
		i = c
		j = e
		k = aq
		l = t
		n = ar
		o = u
		p = aZ
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a1 = c + 20
	if t&1 == 0 {
		goto aV
	}
	G = a1
aW:
	if e == 0 {
		y = e
		T = G
		U = t
		V = F
		W = u
		goto e
	}
	if e&3 != 0 {
		y = e
		T = G
		U = t
		V = F
		W = u
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN&31 != 12 {
		y = e
		T = G
		U = t
		V = F
		W = u
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = a2 & -2
	d = G
	as = a3
	g = a3
	h = a2
	goto J
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(a1)))
	G = bM
	goto aW
K:
	Z = as
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 25588240 {
		av = Z
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if at != 0 {
		Z = at
		goto aX
	}
	au = at
	goto L
M:
	m.StepsLeft = b - 1
	Fn5019(m, g, 25588240)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = c
		j = e
		k = d
		l = au
		n = g
		o = h
		p = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a4 = e + 20
	if h&1 == 0 {
		goto aY
	}
	s = a4
aZ:
	if d == 0 {
		bb = s
		bc = d
		bd = av
		be = g
		bf = h
		goto aO
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cN
	bg = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	a5 = base.I32_wrap_i64(bg)
	H = a5
	aa = base.B2i32(a5 == 0)
	goto R
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = bT
	goto aZ
S:
	if aa != 0 {
		ay = aa
		goto f
	}
	aw = H & 3
	if aw != 0 {
		ay = aw
		goto f
	}
	ax = aw
	goto T
U:
	m.StepsLeft = b - 1
	Fn5546(m, c, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = c
		j = H
		k = d
		l = ax
		n = g
		o = h
		p = 3
		goto a
	}
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = a6
	ab = base.B2i32(a6 == 0)
	goto X
Y:
	if ab != 0 {
		aB = ab
		goto g
	}
	az = I & 3
	if az != 0 {
		aB = az
		goto g
	}
	aA = az
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5546(m, c, I)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = c
		j = I
		k = d
		l = aA
		n = g
		o = h
		p = 4
		goto a
	}
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = a7
	ac = base.B2i32(a7 == 0)
	goto ad
ae:
	if ac != 0 {
		aE = ac
		goto h
	}
	aC = J & 3
	if aC != 0 {
		aE = aC
		goto h
	}
	aD = aC
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5546(m, c, J)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = J
		k = d
		l = aD
		n = g
		o = h
		p = 5
		goto a
	}
	goto ah
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = a8
	ad = base.B2i32(a8 == 0)
	goto aj
ak:
	if ad != 0 {
		aH = ad
		goto i
	}
	aF = K & 3
	if aF != 0 {
		aH = aF
		goto i
	}
	aG = aF
	goto al
am:
	m.StepsLeft = b - 1
	Fn5546(m, c, K)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = c
		j = K
		k = d
		l = aG
		n = g
		o = h
		p = 6
		goto a
	}
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = a9
	ae = base.B2i32(a9 == 0)
	goto ap
aq:
	if ae != 0 {
		aK = ae
		goto j
	}
	aI = L & 3
	if aI != 0 {
		aK = aI
		goto j
	}
	aJ = aI
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5546(m, c, L)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = c
		j = L
		k = d
		l = aJ
		n = g
		o = h
		p = 7
		goto a
	}
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = ba
	v = base.B2i32(ba == 0)
	goto av
aw:
	if v != 0 {
		goto b
	}
	if N&3 != 0 {
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5546(m, c, N)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = c
		j = N
		k = d
		l = v
		n = g
		o = h
		p = 8
		goto a
	}
	goto b
az:
	x = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ci = base.B2i32(x == 0)
	if x == 0 {
		ag = ci
		ah = x
		ai = v
		aj = g
		ak = h
		goto c
	}
	aL = x & 3
	if aL != 0 {
		ag = aL
		ah = x
		ai = v
		aj = g
		ak = h
		goto c
	}
	aM = aL
	af = x
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5546(m, c, af)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = c
		j = aM
		k = af
		l = v
		n = g
		o = h
		p = 9
		goto a
	}
	goto aC
aD:
	m.StepsLeft = b
	return c
aE:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = c
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 10
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25258411)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = c
		j = aN
		k = aO
		l = aP
		n = aQ
		o = aR
		p = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn5020(m, y, 25258411)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = c
		j = y
		k = T
		l = U
		n = V
		o = W
		p = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = cw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4979(m, aS, 25258387, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = aS
		j = bb
		k = bc
		l = bd
		n = be
		o = bf
		p = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cs, ct, cu, cv, cw, t, cx, cy, cz, cA, cB, cC, c, d, D int32
	var aZ, a0, a1, cD, cE, cF, cG, cH, cI, cJ, f, cK, cL, ar, a2, cM int32
	var E, e, p, cN, cO, a3, a4, a5, cP, T, u, cQ, a6, a7, cR, cS int32
	var cT, cU, cV, U, cW, cX, cY, cZ, V, as, at, au, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, a8, a9, c8, c9, ba, da, db, dc, dd, de, df, dg int32
	var W, dh, di, dj, bb, dk, v, dl, dm, bc, dn, do, dp, dq, dr, bd int32
	var ds, dt, q, F, du, dv, dw, dx, dy, dz, dA, av, dB, dC, be, dD int32
	var G, dE, bf, dF, dG, dH, bg, dI, dJ, bh, dK, dL, dM, dN, dO, dP int32
	var bi, dQ, dR, dS, bj, dT, dU, bk, aw, dV, X, dW, Y, H, dX, bl int32
	var dY, dZ, d0, d1, d2, Z, d3, d4, d5, d6, aa, ax, ay, az, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, bm, bn, ef, eg, bo, eh, ei, ej, ek, el int32
	var em, en, ab, eo, ep, eq, bp, er, I, es, et, bq, eu, ev, ew, ex int32
	var ey, br, ez, eA, r, J, eB, eC, eD, eE, eF, eG, eH, aA, eI, eJ int32
	var bs, eK, K, eL, bt, eM, eN, eO, bu, eP, eQ, bv, eR, eS, eT, eU int32
	var eV, eW, bw, eX, eY, eZ, e0, aB, aC, e1, bx, e2, e3, L, ac, e4 int32
	var aD, ad, e5, e6, aE, ae, by, aF, aG, bz, bA, bB, bC, aH, e7, bD int32
	var bE, bF, e8, bG, e9, fa, w, af, n, fb, N, fc, bH, fd, fe, ff int32
	var fg, bI, aI, fh, fi, fj, fk, bJ, fl, bK, O, bL, fm, fn, ag, bM int32
	var fo, bN, fp, fq, fr, bO, aJ, fs, ft, fu, fv, bP, ah, ai, fw, fx int32
	var fy, fz, fA, bQ, fB, bR, P, x, bS, bT, fC, Q, fD, fE, fF, fG int32
	var fH, y, fI, fJ, fK, fL, fM, fN, o, z, aK, bU, bV, aL, fO, fP int32
	var fQ, fR, fS, fT, fU, aM, fV, fW, aN, fX, A, aj, fY, bW, fZ, bX int32
	var f0, f1, aO, f2, R, f3, bY, f4, f5, bZ, b0, s, aP, aQ, f6, f7 int32
	var f8, b1, ak, b2, b3, f9, b4, ga, gb, gc, b5, b6, gd, ge, gf, gg int32
	var b7, b8, b9, ca, gh, gi, gj, gk, gl, gm, B, gn, gp, gq, gr, gs int32
	var gt, al, cb, am, aR, gu, gv, aS, aT, gw, cc, gx, an, ao, gy, cd int32
	var gz, ce, gA, gB, gC, cf, aU, gD, cg, gE, gF, ch, ci, cj, ck, cl int32
	var gG, cm, aV, ap, aW, aX, gH, gI, aq, gJ, gK, gL, cn, co, cp, cq int32
	var cr, gM, gN, aY, gO, gP, gQ, g, h, i, j, k, l, gR, gS, gT int32
	var gU, gV, gW, C, gX, gY, gZ int32
	S = 0
	cs = m.G1
	if cs == 2 {
		goto t
	}
	c = l0
	d = l1
	D = l2
	aZ = S
	a0 = S
	a1 = S
u:
	cD = m.G1
	if cD == 2 {
		goto v
	}
	f = S
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	E = aZ
	e = a0
	p = a1
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	T = D
	u = E
A:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(f == a6) != 0 {
		goto B
	}
	v = T
C:
	dl = m.G1
	if dl == 0 {
		goto D
	}
E:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	dU = m.G1
	if dU == 0 {
		aB = v
		aC = u
		goto d
	}
	bk = v
	aw = u
H:
	dV = m.G1
	if dV == 0 {
		goto I
	}
	Y = bk
	H = aw
J:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	I = Y
L:
	es = m.G1
	if es == 0 {
		goto M
	}
N:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	aB = I
	aC = H
d:
	e1 = m.G1
	if e1 == 0 {
		goto Q
	}
	L = aB
	ac = aC
R:
	e4 = m.G1
	if e4 == 0 {
		goto S
	}
	w = L
	af = ac
	n = p
T:
	fb = m.G1
	if fb == 0 {
		goto U
	}
	N = af
V:
	fc = m.G1
	if N != 0 {
		goto W
	}
	bH = 1
X:
	if bH != 0 {
		goto Y
	}
	aI = w
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	O = aI
	bL = N
ab:
	fm = m.G1
	fn = m.G1
	if fn != 0 {
		goto ac
	}
	ag = base.B2i32(O != n)
ad:
	if ag != 0 {
		goto ae
	}
	bM = 1
af:
	if bM != 0 {
		goto ag
	}
	aJ = O
ah:
	fs = m.G1
	if fs == 0 {
		goto ai
	}
	ah = aJ
	ai = ag
aj:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 6) != 0 {
		goto ak
	}
al:
	fy = m.G1
	fz = m.G1
	if fz != 0 {
		goto am
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = fA - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bQ
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	P = bR
	x = bQ
	bS = base.B2i32(bR == 0)
an:
	if bS != 0 {
		goto ao
	}
	bT = 1
ap:
	if bT == 0 {
		aS = d
		aT = P
		goto e
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 7) != 0 {
		goto aq
	}
ar:
	gs = m.G1
	if gs == 0 {
		goto as
	}
	am = d
	aR = P
at:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
av:
	aS = am
	aT = aR
e:
	gw = m.G1
	if gw == 0 {
		goto aw
	}
	an = aS
	ao = aT
ax:
	gy = m.G1
	if ao != 0 {
		goto ay
	}
	cd = 1
az:
	if cd != 0 {
		goto aA
	}
	aU = an
aB:
	gD = m.G1
	if gD == 0 {
		goto aC
	}
	ch = ao
aD:
	ci = c
	cj = aU
	ck = ch
	cl = x
aE:
	gG = m.G1
	if gG == 0 {
		goto aF
	}
	cm = ci
	aV = cj
	ap = ck
	aW = cl
	aX = n
aG:
	gH = m.G1
	if gH == 0 {
		goto aH
	}
	aq = cm
aI:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 10) != 0 {
		goto aJ
	}
aK:
	gL = m.G1
	if gL == 0 {
		goto aL
	}
	cn = aq
	co = aV
	cp = ap
	cq = aW
	cr = aX
aM:
	gM = m.G1
	if gM == 0 {
		goto aN
	}
	aY = cn
aO:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 11) != 0 {
		goto aP
	}
aQ:
	gQ = m.G1
	if gQ == 0 {
		goto aR
	}
	m.StepsLeft = b
	return
t:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cx
	d = cC
	D = cy
	aZ = cz
	a0 = cA
	a1 = cB
	goto u
a:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = l
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 24
	m.StepsLeft = b
	return
v:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto w
x:
	cL = m.G0
	ar = cL - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = D
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+41)))
	E = a2
	e = ar
	p = base.B2i32(cM != 1)
	goto y
z:
	if p != 0 {
		bk = D
		aw = E
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if cO != 0 {
		goto aS
	}
	a3 = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if a4&-3 != 0 {
		goto aU
	}
	a5 = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a5
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	T = cP
	u = e + 12
	goto A
aS:
	a3 = 6
	goto aT
aU:
	a5 = a4
	goto aV
B:
	a7 = 2
	cR = m.G1
	if cR == a7 {
		goto aW
	}
	V = T
	as = 3
	at = u
	au = a7
aX:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto aY
	}
	a8 = 0
aZ:
	if base.B2i32(c0 == 0)|base.B2i32(a8 == 0) != 0 {
		goto a0
	}
	ba = V
a1:
	da = m.G1
	if da == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		g = c
		h = d
		i = T
		j = u
		k = p
		l = 0
		goto a
	}
	v = bb
	goto C
aW:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	cX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = cW
	as = cX
	at = cY
	au = cZ
	goto aX
a3:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a9
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = au
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	bb = 0
	goto f
aY:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a8 = c7
	goto aZ
a0:
	a9 = 0
	m.StepsLeft = b - 1
	c8 = Fn7997(m, V, as, at, au, a9)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto a3
	}
	ba = c8
	goto a1
a2:
	bb = ba
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	goto E
F:
	bc = 0
	dn = m.G1
	if dn == 2 {
		goto a4
	}
	q = v
	F = 8
a5:
	du = m.G1
	if du == 2 {
		goto a6
	}
	av = bc
a7:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto a8
	}
	be = base.B2i32(F == 12)
a9:
	if dB|be == 0 {
		goto ba
	}
	dE = m.G1
	bf = 0
	if base.B2i32(dE == bf)|base.B2i32(av == bf) != 0 {
		goto bb
	}
bc:
	dG = m.G1
	if dG == 0 {
		goto bd
	}
g:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(av == 1) != 0 {
		goto be
	}
bf:
	dJ = m.G1
	if dJ == 0 {
		goto bg
	}
h:
	bj = 1
	dT = m.G1
	if dT == bj {
		g = c
		h = d
		i = v
		j = u
		k = p
		l = bj
		goto a
	}
	goto G
a4:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bd)))
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	q = ds
	F = dt
	goto a5
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bh
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = q
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = F
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto h
a6:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	av = dA
	goto a7
a8:
	be = bc
	goto a9
ba:
	if q == 0 {
		goto j
	}
	if q&3 != 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	G = dD & 31
b:
	if F != G {
		goto g
	}
	goto h
j:
	switch base.I32_rotl(q, int32(31)) {
	case 0:
		G = 19
		goto b
	case 1:
		goto bh
	default:
	case 3:
		goto bi
	case 5:
		goto g
	}
	G = q&1 | 20
	goto b
bi:
	G = 18
	goto b
bh:
	G = 17
	goto b
bb:
	m.StepsLeft = b - 1
	Fn5015(m, 25247806, 428, 25265045, 25327622)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bh = 0
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn4982(m, q, F)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dI = m.G1
	if dI == bg {
		bh = bg
		goto i
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	dW = base.B2i32(X == 0)
	if X == 0 {
		aB = X
		aC = dW
		goto d
	}
	Y = X
	H = e + 28
	goto J
K:
	bl = 2
	dY = m.G1
	if dY == bl {
		goto bj
	}
	aa = Y
	ax = 1
	ay = H
	az = bl
bk:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto bl
	}
	bm = 0
bm:
	if base.B2i32(d7 == 0)|base.B2i32(bm == 0) != 0 {
		goto bn
	}
	bo = aa
bo:
	eh = m.G1
	if eh == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	er = m.G1
	if er == 1 {
		g = c
		h = d
		i = Y
		j = H
		k = p
		l = 2
		goto a
	}
	I = bp
	goto L
bj:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = d3
	ax = d4
	ay = d5
	az = d6
	goto bk
bq:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bn
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = az
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	bp = 0
	goto k
bl:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bm = ee
	goto bm
bn:
	bn = 0
	m.StepsLeft = b - 1
	ef = Fn7997(m, aa, ax, ay, az, bn)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bq
	}
	bo = ef
	goto bo
bp:
	bp = bo
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	goto N
O:
	bq = 0
	eu = m.G1
	if eu == 2 {
		goto br
	}
	r = I
	J = 8
bs:
	eB = m.G1
	if eB == 2 {
		goto bt
	}
	aA = bq
bu:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto bv
	}
	bs = base.B2i32(J == 12)
bw:
	if eI|bs == 0 {
		goto bx
	}
	eL = m.G1
	bt = 0
	if base.B2i32(eL == bt)|base.B2i32(aA == bt) != 0 {
		goto by
	}
bz:
	eN = m.G1
	if eN == 0 {
		goto bA
	}
l:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aA == 1) != 0 {
		goto bB
	}
bC:
	eQ = m.G1
	if eQ == 0 {
		goto bD
	}
m:
	e0 = m.G1
	if e0 == 1 {
		g = c
		h = d
		i = I
		j = H
		k = p
		l = 3
		goto a
	}
	goto P
br:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 8
	ey = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	eA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	r = ez
	J = eA
	goto bs
n:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = bv
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = J
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	goto m
bt:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aA = eH
	goto bu
bv:
	bs = bq
	goto bw
bx:
	if r == 0 {
		goto o
	}
	if r&3 != 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	K = eK & 31
c:
	if J != K {
		goto l
	}
	goto m
o:
	switch base.I32_rotl(r, int32(31)) {
	case 0:
		K = 19
		goto c
	case 1:
		goto bE
	default:
	case 3:
		goto bF
	case 5:
		goto l
	}
	K = r&1 | 20
	goto c
bF:
	K = 18
	goto c
bE:
	K = 17
	goto c
by:
	m.StepsLeft = b - 1
	Fn5015(m, 25247806, 428, 25265045, 25327622)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bv = 0
		goto n
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn4982(m, r, J)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eP = m.G1
	if eP == bu {
		bv = bu
		goto n
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+24))
	L = bx
	ac = base.B2i32(uint32(e3-1) < uint32(bx))
	goto R
S:
	if ac != 0 {
		cm = c
		aV = d
		ap = L
		aW = ac
		aX = p
		goto aG
	}
	aD = e + 12
	if uint32(d) < uint32(aD) {
		goto bG
	}
	ad = d - aD
bH:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(e5+4096) < uint32(ad) {
		goto bI
	}
	bD = L
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bD + 1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF&32768 == 0 {
		goto bK
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	bG = e8
bL:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = fa
	af = bG
	n = e9
	goto T
bG:
	ad = aD - d
	goto bH
bI:
	e6 = m.G0
	aE = e6 - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	ae = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = ae
	by = ae + 104
	m.StepsLeft = b - 1
	Fn10088(m, by)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(by)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae+100)))
	if uint32(aF) < uint32(aG) {
		goto bM
	}
	bz = (aF-aG)>>2 + 1
bN:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(ae+108)))
	bC = int32(uint32(bB) >> 2)
	if bC == bA {
		aH = bA
		goto p
	}
	if uint32(bB) < 8196 {
		aH = 1
		goto p
	}
	aH = base.B2i32(uint32(bC-2048) < uint32(bz))
p:
	m.G0 = aE + 16
	if aH != 0 {
		cn = c
		co = d
		cp = L
		cq = ad
		cr = p
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = e7
	goto bJ
bM:
	bz = (aG - aF) >> 2
	goto bN
bK:
	bG = int32(uint32(bF)>>16) & 15
	goto bL
U:
	if af != 0 {
		O = w
		bL = af
		goto ab
	}
	N = base.B2i32(1 < uint32(n-w))
	goto V
W:
	bH = fc
	goto X
Y:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 4) != 0 {
		goto bO
	}
bP:
	ff = m.G1
	if ff != 0 {
		goto bQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = fg
bR:
	aI = bI
	goto Z
bO:
	m.StepsLeft = b - 1
	Fn214(m, c, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = c
		h = d
		i = w
		j = N
		k = n
		l = 4
		goto a
	}
	goto bP
bQ:
	bI = w
	goto bR
aa:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fj = 32123
	*(*uint16)(unsafe.Add(a, uint32(fi+aI))) = uint16(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = fk + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	fl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = fl - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bK
	ci = bK
	cj = d
	ck = bJ
	cl = N
	goto aE
ac:
	ag = bL
	goto ad
ae:
	bM = fm
	goto af
ag:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 5) != 0 {
		goto bS
	}
bT:
	fq = m.G1
	if fq != 0 {
		goto bU
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = fr
bV:
	aJ = bO
	goto ah
bS:
	bN = 1
	m.StepsLeft = b - 1
	Fn214(m, c, bN)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == bN {
		g = c
		h = d
		i = O
		j = ag
		k = n
		l = 5
		goto a
	}
	goto bT
bU:
	bO = O
	goto bV
ai:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fu = 123
	*(*uint8)(unsafe.Add(a, uint32(ft+aJ))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fv + 1
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bP
	ah = bP
	ai = e + 12
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5884(m, ah, 181, ai)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		g = c
		h = d
		i = ah
		j = ai
		k = n
		l = 6
		goto a
	}
	goto al
am:
	P = ah
	x = ai
	bS = n
	goto an
ao:
	bT = fy
	goto ap
aq:
	Q = 0
	fD = m.G1
	if fD == 2 {
		goto bW
	}
	o = c
	z = P
	aK = Q
	bU = Q
	bV = Q
	aL = Q
bX:
	fO = m.G1
	if fO == 2 {
		goto bY
	}
	aM = Q
bZ:
	fV = m.G1
	if fV == 0 {
		goto b0
	}
	A = bU
	aj = bV
b1:
	fY = m.G1
	if aj != 0 {
		goto b2
	}
	bW = 1
b3:
	if bW != 0 {
		goto b4
	}
	R = z
b5:
	f3 = m.G1
	if f3 == 0 {
		goto b6
	}
	s = R
	aP = aK
	aQ = aj
b7:
	f6 = m.G1
	f7 = m.G1
	if f7 != 0 {
		goto b8
	}
	if aP != 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = b1
	b2 = base.B2i32(uint32(s) <= uint32(f8-b1))
b9:
	if b2 != 0 {
		goto ca
	}
	b3 = 1
cb:
	if b3 != 0 {
		goto cc
	}
	b6 = ak
cd:
	gd = m.G1
	if gd == 0 {
		goto ce
	}
q:
	gg = m.G1
	if gg == 0 {
		goto cf
	}
r:
	gr = m.G1
	if gr == 1 {
		g = c
		h = d
		i = P
		j = x
		k = n
		l = 7
		goto a
	}
	goto ar
bW:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 24
	fH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(y)))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = fI
	z = fN
	aK = fJ
	bU = fK
	bV = fL
	aL = fM
	goto bX
s:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ca
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aL
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 24
	goto r
bY:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aM = fU
	goto bZ
b0:
	fW = m.G0
	aN = fW - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = z
	fX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	A = aN
	aj = base.B2i32(fX == 0)
	goto b1
b2:
	bW = fY
	goto b3
b4:
	fZ = m.G1
	bX = 0
	if base.B2i32(fZ == bX)|base.B2i32(aM == bX) != 0 {
		goto cg
	}
	aO = z
ch:
	f2 = m.G1
	if f2 == 0 {
		goto ci
	}
cj:
	R = aO
	goto b5
cg:
	m.StepsLeft = b - 1
	f0 = Fn9465(m, z)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		b7 = z
		b8 = aK
		b9 = aj
		ca = 0
		goto s
	}
	aO = f0
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aO
	goto cj
b6:
	bY = R + 16
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if f4&32 != 0 {
		goto ck
	}
	bZ = bY
cl:
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s = b0
	aP = base.B2i32(b0 == 0)
	aQ = bZ
	goto b7
ck:
	f5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = f5
	goto cl
b8:
	ak = aP
	b2 = aL
	goto b9
ca:
	b3 = f6
	goto cb
cc:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aM == 1) != 0 {
		goto cm
	}
cn:
	gb = m.G1
	if gb != 0 {
		goto co
	}
	gc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b5 = gc
cp:
	b6 = b5
	goto cd
cm:
	m.StepsLeft = b - 1
	Fn214(m, o, s)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	ga = m.G1
	if ga == b4 {
		b7 = s
		b8 = ak
		b9 = aQ
		ca = b4
		goto s
	}
	goto cn
co:
	b5 = ak
	goto cp
ce:
	if s != 0 {
		goto cq
	}
cr:
	gf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gf + s
	goto q
cq:
	ge = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, ge+b6, aQ, s)
	goto cr
cf:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	m.G0 = A + 16
	goto r
as:
	gt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(gt)))
	cb = base.B2i32(al == 0)
	if al == 0 {
		aS = al
		aT = cb
		goto e
	}
	am = al
	aR = cb
	goto at
au:
	m.StepsLeft = b - 1
	Fn232(m, c, am, x)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		g = c
		h = am
		i = aR
		j = x
		k = n
		l = 8
		goto a
	}
	goto av
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = cc
	ao = base.B2i32(cc != gx)
	goto ax
ay:
	cd = gy
	goto az
aA:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 9) != 0 {
		goto cs
	}
ct:
	gB = m.G1
	if gB != 0 {
		goto cu
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = gC
cv:
	aU = cf
	goto aB
cs:
	ce = 1
	m.StepsLeft = b - 1
	Fn214(m, c, ce)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == ce {
		g = c
		h = an
		i = ao
		j = x
		k = n
		l = 9
		goto a
	}
	goto ct
cu:
	cf = an
	goto cv
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gE = 125
	*(*uint8)(unsafe.Add(a, uint32(cg+aU))) = uint8(gE)
	gF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gF + 1
	ch = cg
	goto aD
aF:
	m.G0 = e + 32
	m.StepsLeft = b
	return
aH:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
	gI = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = gI
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 25328407, e)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		g = aq
		h = aV
		i = ap
		j = aW
		k = aX
		l = 10
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gN = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = gN
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4979(m, aY, 25222943, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		g = aY
		h = co
		i = cp
		j = cq
		k = cr
		l = 11
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, bE, bF, bG, bH, bI, t, bJ, bK, bL, bM, bN, bO, bP, d, G int32
	var C, w, D, aP, aQ, bQ, bR, bS, bT, bU, bV, bW, g, bX, bY, aR int32
	var c, af, bZ, b0, aS, b1, b2, aT, x, b3, ag, b4, b5, b6, aU, b7 int32
	var aV, y, b8, z, b9, ca, cb, cc, aW, E, cd, aX, ce, cf, cg, ch int32
	var ci, aB, cj, ck, f, aY, cl, cm, cn, co, cp, cq, cr, H, cs, aC int32
	var ct, cu, aZ, a0, aD, cv, a1, cw, cx, a2, cy, cz, I, cA, cB, a3 int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, a4, cL, cM, a5, cN, Q, R int32
	var cO, cP, cQ, cR, cS, cT, aE, cU, cV, cW, cX, cY, ah, cZ, ai, c0 int32
	var aj, c1, a6, c2, c3, aF, c4, aG, a7, c5, J, a8, a9, ba, bb, ak int32
	var S, c6, bc, bd, h, be, c7, bf, c8, al, u, c9, da, bg, am, an int32
	var ao, db, dc, dd, bh, e, aH, de, df, aI, bi, A, bj, bk, bl, bm int32
	var bn, dg, ap, aq, dh, bo, di, dj, ar, dk, bp, as, at, dl, dm, T int32
	var U, dn, do, dp, bq, br, bs, dq, au, av, aw, bt, bu, dr, ax, ay int32
	var ds, dt, du, dv, bv, dw, bw, bx, V, K, W, X, Y, Z, dx, dy int32
	var az, aJ, dz, dA, dB, dC, by, aK, dD, i, j, k, l, n, o, p int32
	var dE, dF, dG, dH, dI, dJ, v, dK, dL, dM int32
	var bz, dN, dO, L, N, dP, F, dQ, dR, aL, aM, dS, aN, aO, bA, dT float64
	var aa, O, q, ab, dU, dV, dW, bB, P, B, bC, ac, bD, ad, ae, r float64
	var s float64
	aA = 0
	bz = float64(0)
	bE = m.G1
	if bE == 2 {
		goto i
	}
	d = l0
	G = l1
	C = l2
	w = l3
	D = l4
	aP = aA
	aQ = aA
	L = bz
	N = bz
j:
	bQ = m.G1
	if bQ == 2 {
		goto k
	}
	g = aA
l:
	bX = m.G1
	if bX == 0 {
		goto m
	}
	c = aP
	af = aQ
n:
	bZ = m.G1
	if bZ|af != 0 {
		goto o
	}
	x = G >> 1
p:
	b3 = m.G1
	if b3 != 0 {
		goto q
	}
	ag = base.B2i32(C&1 == 0)
r:
	b4 = m.G1
	if ag|b4 != 0 {
		goto s
	}
	y = C >> 1
t:
	b8 = m.G1
	if b8 != 0 {
		goto u
	}
	z = base.B2i32(w&1 == 0)
v:
	b9 = m.G1
	if z|b9 != 0 {
		goto w
	}
	E = int32(uint32(w) >> 1)
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	q = N
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	ah = D
	ab = L
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	ai = ah
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aj = ai
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	aF = aj
H:
	c4 = m.G1
	if c4 == 0 {
		goto I
	}
	a7 = aF
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	ba = a7
	bb = z
	bB = ab
L:
	ak = ba
	S = bb
	P = bB
e:
	c6 = m.G1
	if c6 == 0 {
		goto M
	}
	bd = ak
N:
	h = bd
	be = S
	B = P
O:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	al = x
	u = be
Q:
	c9 = m.G1
	if c9 == 0 {
		goto R
	}
	am = al
	an = y
	ao = E
S:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
U:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	e = am
	aH = an
W:
	de = m.G1
	if de == 0 {
		goto X
	}
	ap = aH
	aq = ao
Y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	ar = ap
aa:
	dk = m.G1
	if ar != 0 {
		goto ab
	}
	bp = 1
ac:
	if bp == 0 {
		V = d
		K = e
		W = ar
		X = aq
		Y = h
		Z = u
		ae = B
		goto d
	}
	as = ar
	at = aq
f:
	dl = m.G1
	if dl == 0 {
		goto ad
	}
	T = as
	U = at
	ac = B
ae:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
ag:
	dp = m.G1
	if dp == 0 {
		V = d
		K = e
		W = T
		X = U
		Y = h
		Z = u
		ae = ac
		goto d
	}
	bq = e
	br = T
	bs = U
	bD = ac
ah:
	dq = m.G1
	if dq == 0 {
		aK = 2
		goto g
	}
	au = bq
	av = br
	aw = bs
	bt = h
	bu = u
	ad = bD
ai:
	dr = m.G1
	if dr == 0 {
		goto aj
	}
	ax = bt
	ay = bu
ak:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	du = m.G1
	if du == 0 {
		goto an
	}
	bw = d
	bx = au
ao:
	V = bw
	K = bx
	W = av
	X = aw
	Y = ax
	Z = ay
	ae = ad
d:
	dx = m.G1
	if dx == 0 {
		goto ap
	}
	az = V
	aJ = W
aq:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
as:
	dB = m.G1
	if dB != 0 {
		goto at
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	by = dC
au:
	aK = by
g:
	dD = m.G1
	if dD == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 44
	bI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dN = *(*float64)(unsafe.Add(a, uint32(t)+28))
	dO = *(*float64)(unsafe.Add(a, uint32(t)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bJ
	G = bP
	C = bK
	w = bL
	D = bM
	aP = bN
	aQ = bO
	L = dN
	N = dO
	goto j
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = p
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(v)+28)) = r
	*(*float64)(unsafe.Add(a, uint32(v)+36)) = s
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 44
	m.StepsLeft = b
	return 0
k:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto l
m:
	bY = m.G0
	aR = bY + -64
	m.G0 = aR
	c = aR
	af = base.B2i32(G&1 == 0)
	goto n
o:
	b0 = m.G1
	aS = 0
	if base.B2i32(b0 == aS)|base.B2i32(g == aS) != 0 {
		goto aw
	}
	aT = G
ax:
	x = aT
	goto p
aw:
	m.StepsLeft = b - 1
	b1 = Fn7346(m, G)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		i = d
		j = G
		k = C
		l = w
		n = D
		o = af
		r = L
		s = N
		p = 0
		goto a
	}
	aT = b1
	goto ax
q:
	ag = af
	goto r
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 1) != 0 {
		goto ay
	}
	aV = C
az:
	y = aV
	goto t
ay:
	m.StepsLeft = b - 1
	b6 = Fn7346(m, C)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b7 = m.G1
	if b7 == aU {
		i = d
		j = x
		k = C
		l = w
		n = D
		o = ag
		r = L
		s = N
		p = aU
		goto a
	}
	aV = b6
	goto az
u:
	z = ag
	goto v
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	aW = w
aB:
	E = aW
	goto x
aA:
	m.StepsLeft = b - 1
	cb = Fn7346(m, w)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = d
		j = x
		k = y
		l = w
		n = D
		o = z
		r = L
		s = N
		p = 2
		goto a
	}
	aW = cb
	goto aB
y:
	aX = 0
	ce = m.G1
	if ce == 2 {
		goto aC
	}
	f = D
	aY = aX
	F = float64(0)
aD:
	cl = m.G1
	if cl == 2 {
		goto aE
	}
	H = aX
aF:
	cs = m.G1
	if cs != 0 {
		goto aG
	}
	aC = base.B2i32(f == 0)
aH:
	ct = m.G1
	if ct == 0 {
		goto aI
	}
	aD = aC
aJ:
	cv = m.G1
	a1 = 0
	if base.B2i32(cv == a1)|base.B2i32(H == a1) != 0 {
		goto aK
	}
aL:
	cx = m.G1
	if cx == 0 {
		goto aM
	}
	a2 = aD
aN:
	cy = m.G1
	if cy == 0 {
		goto aO
	}
	I = a2
aP:
	cA = m.G1
	if cA == 0 {
		goto aQ
	}
aR:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(H == 1) != 0 {
		goto aS
	}
	aL = F
aT:
	cD = m.G1
	if cD == 0 {
		goto aU
	}
	aM = aL
aV:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(H == 2) != 0 {
		goto aW
	}
	aN = aM
aX:
	cG = m.G1
	if cG == 0 {
		goto aY
	}
	aO = aN
aZ:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(H == 3) != 0 {
		goto a0
	}
a1:
	cJ = m.G1
	if cJ == 0 {
		goto a2
	}
	bA = aO
a3:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(H == 4) != 0 {
		goto a4
	}
	a5 = f
a5:
	cN = m.G1
	if cN == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cX = m.G1
	if cX == 1 {
		i = d
		j = x
		k = y
		l = E
		n = D
		o = z
		r = L
		s = N
		p = 3
		goto a
	}
	q = O
	goto z
aC:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	dP = *(*float64)(unsafe.Add(a, uint32(aB)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	f = cj
	aY = ck
	F = dP
	goto aD
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = R
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = f
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Q
	*(*float64)(unsafe.Add(a, uint32(aE)+8)) = aa
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	O = float64(0)
	goto b
aE:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	H = cr
	goto aF
aG:
	aC = aY
	goto aH
aI:
	if aC == 0 {
		goto a7
	}
a8:
	aZ = 0
	a0 = base.B2i32(f&1 == aZ)
	if a0 == aZ {
		goto a9
	}
	aD = a0
	goto aJ
a7:
	cu = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		a2 = cu
		goto aN
	}
	goto a8
a9:
	O = base.F64_convert_i32_s(f >> 1)
	goto b
aK:
	m.StepsLeft = b - 1
	Fn5041(m, f, 25187664)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		Q = aD
		aa = F
		R = 0
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	I = cz&31 - 4
	goto aP
aQ:
	switch I {
	case 0:
		goto ba
	case 1:
		aO = F
		goto aZ
	default:
		bA = F
		goto a3
	case 6:
	case 11:
		aM = F
		goto aV
	}
	goto aR
ba:
	dQ = *(*float64)(unsafe.Add(a, uint32(f+12)))
	O = dQ
	goto b
aS:
	m.StepsLeft = b - 1
	dR = Fn4176(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cC = m.G1
	if cC == a3 {
		Q = I
		aa = F
		R = a3
		goto c
	}
	aL = dR
	goto aT
aU:
	O = aL
	goto b
aW:
	m.StepsLeft = b - 1
	dS = Fn7584(m, f)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		Q = I
		aa = aM
		R = 2
		goto c
	}
	aN = dS
	goto aX
aY:
	O = aN
	goto b
a0:
	m.StepsLeft = b - 1
	Fn5041(m, f, 25187664)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		Q = I
		aa = aO
		R = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	a4 = 4
	m.StepsLeft = b - 1
	cL = Fn7561(m, f, a4, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		Q = I
		aa = bA
		R = a4
		goto c
	}
	a5 = cL
	goto a5
a6:
	dT = *(*float64)(unsafe.Add(a, uint32(a5+12)))
	O = dT
	goto b
A:
	ah = base.F64_eq(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000)))
	ab = q
	goto B
C:
	if ah != 0 {
		ak = ah
		S = z
		P = ab
		goto e
	}
	ai = d & 1
	goto D
E:
	if ai != 0 {
		a7 = ai
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	aj = c + 16
	goto F
G:
	a6 = 1
	m.StepsLeft = b - 1
	c2 = Fn10772(m, d, 60, a6, aj)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a6 {
		i = d
		j = x
		k = y
		l = E
		n = aj
		o = z
		r = ab
		s = q
		p = 4
		goto a
	}
	aF = c2
	goto H
I:
	if aF != 0 {
		goto bb
	}
	aG = 28475400
bc:
	dU = *(*float64)(unsafe.Add(a, uint32(aG)))
	ak = aG
	S = z
	P = dU
	goto e
bb:
	aG = 28475392
	goto bc
K:
	J = d >> 1
	a8 = base.B2i32(1581 < J)
	if a8 == 0 {
		goto bd
	}
	a9 = base.B2i32(uint32(J) < 1931)
	if uint32(J) < 1931 {
		h = J
		be = a9
		B = ab
		goto O
	}
	dW = *(*float64)(unsafe.Add(a, _consts[8]))
	ba = J
	bb = a9
	bB = dW
	goto L
bd:
	dV = *(*float64)(unsafe.Add(a, _consts[9]))
	ak = J
	S = a8
	P = dV
	goto e
M:
	bc = base.F64_ne(P, float64(0))
	if bc != 0 {
		au = x
		av = y
		aw = E
		bt = bc
		bu = S
		ad = P
		goto ai
	}
	bd = d >> 1
	goto N
P:
	bf = c + 44
	m.StepsLeft = b - 1
	c8 = Fn506(m, h, x, y, E, q, bf, c+40, c+60, c+32)
	a = m.M
	b = m.StepsLeft
	al = base.B2i32(c8 == 0)
	u = bf
	goto Q
R:
	if al != 0 {
		bq = al
		br = y
		bs = E
		bD = B
		goto ah
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = 1
	am = da<<(uint(bg)%32) | bg
	an = c + 52
	ao = c + 36
	goto S
T:
	m.StepsLeft = b - 1
	Fn457(m, am, an, ao)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = d
		j = am
		k = an
		l = ao
		n = h
		o = u
		r = B
		s = q
		p = 5
		goto a
	}
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e = bh
	aH = base.B2i32(bh == 0)
	goto W
X:
	if aH != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	A = df & 31
be:
	bj = A - 10
	switch bj {
	case 0:
		as = bj
		at = A
		goto f
	default:
		bn = A
	case 5:
		goto bf
	case 11:
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	dg = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = dg
	aq = bn
	goto Y
bf:
	bl = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bm = base.B2i32(bl != 1)
	if bl != 1 {
		as = bm
		at = A
		goto f
	}
	V = d
	K = e
	W = bm
	X = A
	Y = h
	Z = u
	ae = B
	goto d
bg:
	bk = base.B2i32(2 <= uint32(e))
	if 2 <= uint32(e) {
		as = bk
		at = A
		goto f
	}
	V = d
	K = e
	W = bk
	X = A
	Y = h
	Z = u
	ae = B
	goto d
h:
	aI = base.I32_rotl(e, int32(31))
	if int32(1)<<(uint(aI)%32)&43 != 0 {
		goto bi
	}
	bi = 0
bj:
	if bi != 0 {
		bn = aI
		goto bh
	}
	A = e&1 | 20
	goto be
bi:
	bi = base.B2i32(uint32(aI) <= 5)
	goto bj
Z:
	bo = 1
	m.StepsLeft = b - 1
	di = Fn10772(m, e, ap, bo, c)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == bo {
		i = d
		j = e
		k = ap
		l = aq
		n = h
		o = u
		r = B
		s = q
		p = 6
		goto a
	}
	ar = di
	goto aa
ab:
	bp = dk
	goto ac
ad:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dm != 0 {
		goto bk
	}
	bC = float64(1)
bl:
	T = c + 56
	U = c + 48
	ac = bC
	goto ae
bk:
	bC = float64(-1)
	goto bl
af:
	m.StepsLeft = b - 1
	Fn453(m, d, ac, T, U)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = d
		j = e
		k = T
		l = U
		n = h
		o = u
		r = ac
		s = q
		p = 7
		goto a
	}
	goto ag
aj:
	ax = c + 52
	ay = c + 48
	goto ak
al:
	m.StepsLeft = b - 1
	Fn453(m, d, ad, ax, ay)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = d
		j = au
		k = av
		l = aw
		n = ax
		o = ay
		r = ad
		s = q
		p = 8
		goto a
	}
	goto am
an:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	bv = Fn506(m, dv, au, av, aw, ad, c+44, c+40, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		aK = 2
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bw = bv
	bx = dw
	goto ao
ap:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = dy
	aJ = c + 60
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn466(m, K, az, aJ)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = az
		j = K
		k = aJ
		l = X
		n = Y
		o = Z
		r = ae
		s = q
		p = 9
		goto a
	}
	goto as
at:
	by = az
	goto au
av:
	m.G0 = c - -64
	m.StepsLeft = b
	return aK
}
func Fn1002(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bS, bT, bU, bV, bW, h, bX, bY, bZ, b0, b1, b2, b3, b4, d int32
	var c, aY, av, Z, A, aZ, i, b5, b6, b7, b8, b9, ca, cb, e, cc int32
	var cd, a0, ce, aa, f, cf, cg, ch, ab, g, ci, a1, aw, ax, cj, a2 int32
	var ac, ad, ck, B, cl, a3, a4, cm, cn, C, co, ay, cp, L, a5, cq int32
	var ae, a6, af, cr, ag, ah, N, O, cs, ct, a7, cu, az, cv, a8, ai int32
	var aA, P, a9, cw, D, ba, aB, aj, bb, bc, bd, be, bf, E, Q, j int32
	var v, w, cx, bg, cy, bh, aC, bi, aD, cz, bj, ak, cA, aE, cB, R int32
	var S, al, cC, cD, cE, x, bk, k, bl, am, y, cF, bm, aF, aG, cG int32
	var bn, an, ao, cH, F, cI, bo, cJ, cK, G, cL, aH, cM, T, bp, cN int32
	var aI, bq, aJ, ap, aq, U, V, cO, cP, cQ, aK, cR, br, W, aL, X int32
	var aM, cS, H, aN, bs, bt, I, Y, z, J, K, cT, cU, cV, bu, aO int32
	var bv, aP, cW, bw, ar, cX, aQ, cY, as, at, aR, cZ, c0, bx, by, bz int32
	var bA, bB, bC, c1, c2, bD, bE, bF, bG, bH, bI, bJ, bK, c3, bL, aS int32
	var aT, aU, aV, aW, c4, c5, au, c6, c7, c8, bM, bN, bO, bP, bQ, bR int32
	var c9, da, aX, db, dc, dd, l, n, o, p, q, r, s, de, df, dg int32
	var dh, di, dj, t, dk, dl, dm int32
	var dn, do int64
	u = 0
	bS = m.G1
	if bS == 2 {
		goto d
	}
	d = l0
	c = l1
	aY = u
	av = u
	Z = u
	A = u
	aZ = u
	i = u
e:
	b5 = m.G1
	if b5 == 2 {
		goto f
	}
	e = u
g:
	cc = m.G1
	if cc == 0 {
		goto h
	}
	aa = aY
	f = aZ
i:
	cf = m.G1
	if cf == 0 {
		goto j
	}
	ab = aa
	g = av
k:
	ci = m.G1
	if ci == 0 {
		goto l
	}
	aw = ab
	ax = Z
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	ac = aw
	ad = ax
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	B = A
q:
	cl = m.G1
	a3 = 0
	if base.B2i32(cl == a3)|base.B2i32(e == a3) != 0 {
		goto r
	}
	C = g
s:
	co = m.G1
	if co == 0 {
		goto t
	}
	L = C
	a5 = B
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	ag = ac
	ah = ad
	N = a5
	O = i
w:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	az = L
y:
	cv = m.G1
	if cv == 0 {
		E = ag
		Q = az
		j = ah
		v = N
		w = O
		goto b
	}
	a8 = ag
	ai = az
	aA = ah
	P = N
	a9 = O
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	bc = a8
	bd = ai
	be = aA
	bf = a9
B:
	E = bc
	Q = bd
	j = be
	v = P
	w = bf
b:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	R = d
	S = E
	al = Q
D:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cE = m.G1
	if cE == 0 {
		bx = R
		by = S
		bz = al
		bA = j
		bB = v
		bC = w
		goto G
	}
	x = R
	bk = S
	k = al
	bl = j
	am = v
	y = w
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	aF = bk
	aG = bl
J:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	an = aF
	ao = aG
L:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	F = am
N:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
	G = k
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
	T = G
	bp = F
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
	ap = an
	aq = ao
	U = bp
	V = y
T:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	aK = T
V:
	cR = m.G1
	if cR == 0 {
		I = ap
		Y = aK
		z = aq
		J = U
		K = V
		goto c
	}
	br = ap
	W = aK
	aL = aq
	X = U
	aM = V
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	bs = br
	bt = aL
Y:
	I = bs
	Y = W
	z = bt
	J = X
	K = aM
c:
	cT = m.G1
	if cT == 0 {
		goto Z
	}
	as = x
	at = I
	aR = Y
aa:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
ac:
	bx = as
	by = at
	bz = aR
	bA = z
	bB = J
	bC = K
G:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	bE = bx
ae:
	bF = bE
	bG = by
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
af:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
	bL = bF
	aS = bG
	aT = bH
	aU = bI
	aV = bJ
	aW = bK
ah:
	c4 = m.G1
	if c4 == 0 {
		goto ai
	}
	au = bL
aj:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
al:
	c8 = m.G1
	if c8 == 0 {
		goto am
	}
	bM = au
	bN = aS
	bO = aT
	bP = aU
	bQ = aV
	bR = aW
an:
	c9 = m.G1
	if c9 == 0 {
		goto ao
	}
	aX = bM
ap:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
ar:
	dd = m.G1
	if dd == 0 {
		goto as
	}
	m.StepsLeft = b
	return
d:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 32
	bW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bX
	c = b4
	aY = bY
	av = bZ
	Z = b0
	A = b1
	aZ = b2
	i = b3
	goto e
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = s
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 32
	m.StepsLeft = b
	return
f:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	e = cb
	goto g
h:
	cd = m.G0
	a0 = cd - 16
	m.G0 = a0
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = base.B2i32(ce == d)
	f = a0
	goto i
j:
	if aa != 0 {
		bF = d
		bG = aa
		bH = av
		bI = Z
		bJ = A
		bK = i
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ab = ch
	g = cg
	goto k
l:
	if ab != 0 {
		x = d
		bk = ab
		k = g
		bl = Z
		am = A
		y = i
		goto H
	}
	a1 = g + 16
	aw = base.B2i32(4096 <= uint32(a1))
	ax = a1
	goto m
n:
	if aw != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		ac = base.B2i32(a2 == 0)
		ad = a2
		goto o
	}
	E = g
	Q = g
	j = ax
	v = A
	w = i
	goto b
p:
	if ac != 0 {
		L = g
		a5 = A
		goto u
	}
	B = c + 56
	goto q
r:
	a4 = 1
	m.StepsLeft = b - 1
	cm = Fn12575(m, B, a4, g, ad)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == a4 {
		l = d
		n = ac
		o = g
		p = ad
		q = B
		r = i
		s = 0
		goto a
	}
	C = cm
	goto s
t:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cp = base.B2i32(uint32(C) < uint32(ay))
	if uint32(C) < uint32(ay) {
		a8 = cp
		ai = C
		aA = ay
		P = B
		a9 = i
		goto z
	}
	E = 0
	Q = C
	j = 16
	v = B
	w = i
	goto b
v:
	ae = 0
	a6 = 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = base.B2i32(af == ae)
	if af == ae {
		E = ae
		Q = L
		j = a6
		v = af
		w = cr
		goto b
	}
	ag = ae
	ah = a6
	N = af
	O = c + 56
	goto w
x:
	m.StepsLeft = b - 1
	ct = Fn9457(m, N, O, L)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cu = m.G1
	if cu == a7 {
		l = d
		n = ag
		o = L
		p = ah
		q = N
		r = O
		s = a7
		goto a
	}
	az = ct
	goto y
A:
	D = aA - ai
	ba = 0
	aB = base.B2i32(D == ba)
	if aB == ba {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	aj = D + 16
	bb = base.B2i32(4096 <= uint32(aj))
	if 4096 <= uint32(aj) {
		bL = d
		aS = D
		aT = bb
		aU = aj
		aV = P
		aW = aB
		goto ah
	}
	bc = D
	bd = bb
	be = aj
	bf = aB
	goto B
at:
	base.MemoryCopy(m, P, ai+P, D)
	goto au
C:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	bg = c + E
	dn = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(bg)+64)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(bg)+56)) = do
	cy = 34
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(cy)
	bh = f + 15
	if d != 0 {
		goto av
	}
	ak = bh
aw:
	cA = 120
	*(*uint8)(unsafe.Add(a, uint32(ak-1))) = uint8(cA)
	aE = ak - 3
	cB = 12322
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cB)
	R = aE
	S = f - aE + 16
	al = ak
	goto D
av:
	aC = d
	bi = bh
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = bi - 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cz)
	bj = int32(uint32(aC) >> 4)
	if bj != 0 {
		aC = bj
		bi = aD
		goto ax
	}
	ak = aD
	goto aw
E:
	m.StepsLeft = b - 1
	Fn991(m, c, R, S)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		l = R
		n = S
		o = al
		p = j
		q = v
		r = w
		s = 2
		goto a
	}
	goto F
I:
	bm = k + 2
	aF = base.B2i32(4096 <= uint32(bm))
	aG = bm
	goto J
K:
	if aF != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
		an = base.B2i32(bn == 0)
		ao = bn
		goto L
	}
	I = k
	Y = k
	z = aG
	J = am
	K = y
	goto c
M:
	if an != 0 {
		T = k
		bp = am
		goto R
	}
	F = c + 56
	goto N
O:
	bo = 1
	m.StepsLeft = b - 1
	cJ = Fn12575(m, F, bo, k, ao)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == bo {
		l = x
		n = an
		o = k
		p = ao
		q = F
		r = y
		s = 3
		goto a
	}
	G = cJ
	goto P
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cM = base.B2i32(uint32(G) < uint32(aH))
	if uint32(G) < uint32(aH) {
		br = cM
		W = G
		aL = aH
		X = F
		aM = y
		goto W
	}
	I = 0
	Y = G
	z = 2
	J = F
	K = y
	goto c
S:
	aI = 0
	bq = 2
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == aI {
		I = aI
		Y = T
		z = bq
		J = aJ
		K = y
		goto c
	}
	ap = aI
	aq = bq
	U = aJ
	V = c + 56
	goto T
U:
	m.StepsLeft = b - 1
	cP = Fn9457(m, U, V, T)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		l = x
		n = ap
		o = T
		p = aq
		q = U
		r = V
		s = 4
		goto a
	}
	aK = cP
	goto V
X:
	H = aL - W
	if H != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	aN = H + 2
	if 4096 <= uint32(aN) {
		bM = x
		bN = H
		bO = W
		bP = aN
		bQ = X
		bR = aM
		goto an
	}
	bs = H
	bt = aN
	goto Y
ay:
	base.MemoryCopy(m, X, W+X, H)
	goto az
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	cU = 8236
	*(*uint16)(unsafe.Add(a, uint32(c+I)+56)) = uint16(cU)
	cV = 34
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(cV)
	bu = f + 15
	if x != 0 {
		goto aA
	}
	ar = bu
aB:
	cX = 120
	*(*uint8)(unsafe.Add(a, uint32(ar-1))) = uint8(cX)
	aQ = ar - 3
	cY = 12322
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(cY)
	as = aQ
	at = f - aQ + 16
	aR = ar
	goto aa
aA:
	aO = x
	bv = bu
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = bv - 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aO&15)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cW)
	bw = int32(uint32(aO) >> 4)
	if bw != 0 {
		aO = bw
		bv = aP
		goto aC
	}
	ar = aP
	goto aB
ab:
	m.StepsLeft = b - 1
	Fn991(m, c, as, at)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		l = as
		n = at
		o = aR
		p = z
		q = J
		r = K
		s = 5
		goto a
	}
	goto ac
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bD = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bD
	bE = bD
	goto ae
ag:
	m.G0 = f + 16
	m.StepsLeft = b
	return
ai:
	c5 = *(*int32)(unsafe.Add(a, _consts[11]))
	au = c5
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, au, 25218696, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		l = au
		n = aS
		o = aT
		p = aU
		q = aV
		r = aW
		s = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	da = *(*int32)(unsafe.Add(a, _consts[11]))
	aX = da
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, aX, 25218696, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		l = aX
		n = bN
		o = bO
		p = bP
		q = bQ
		r = bR
		s = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, bJ, bK, bL, bM, g, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, c, q, n, x, ay, az, aA, P, Q, R, bX, bY, bZ, b0, b1 int32
	var b2, b3, S, b4, b5, aB, y, T, z, d, l, b6, b7, r, b8, aC int32
	var b9, aD, ca, cb, A, cc, aE, aF, aG, cd, B, ce, aH, aI, s, C int32
	var e, f, aJ, cf, aK, cg, aL, aM, aN, aO, U, ch, ci, aP, V, cj int32
	var W, X, aQ, ck, cl, cm, D, aR, aS, aT, cn, Y, aU, aV, aW, Z int32
	var co, cp, aX, aa, cq, ab, ac, aY, cr, cs, ct, E, aZ, a0, o, cu int32
	var ad, a1, ae, cv, cw, cx, cy, a2, t, cz, cA, cB, a3, a4, a5, a6 int32
	var af, cC, cD, a7, cE, ag, cF, ah, ai, a8, cG, cH, cI, F, aj, cJ int32
	var a9, cK, G, ba, cL, ak, bb, al, bc, am, cM, cN, u, cO, cP, bd int32
	var cQ, cR, H, cS, cT, an, be, cU, bf, bg, cV, bh, ao, p, ap, cW int32
	var cX, bi, cY, I, cZ, c0, aq, ar, as, c1, J, K, at, c2, L, bj int32
	var bk, c3, au, av, N, c4, bl, bm, bn, bo, c5, v, w, c6, bp, j int32
	var h, c7, bq, br, bs, aw, bt, bu, bv, bw, bx, by, bz, ax, O, c8 int32
	var bA, c9, bB, bC, bD, bE, bF, bG, da, db, dc, dd, de, df, i, dg int32
	var dh, di int32
	var dj, dk, dl, dm, dn, do, bH, dp, dq, dr int64
	k = 0
	bI = m.G1
	if bI == 2 {
		goto m
	}
	c = l0
	q = l1
	n = l2
	x = l3
	ay = k
	az = k
	aA = k
	P = k
	Q = k
	R = k
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	S = k
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	z = ay
	d = az
	l = aA
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	r = z
t:
	b8 = m.G1
	if r != 0 {
		goto u
	}
	aC = 1
v:
	if aC != 0 {
		goto w
	}
	aG = r
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	aH = aG
	aI = l
	s = Q
	C = R
z:
	e = aH
	f = aI
	aJ = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto B
	}
	ae = aJ
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	ao = e
	p = f
	ap = ae
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(S == 1) != 0 {
		goto F
	}
	I = ao
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	ar = I
	as = p
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	J = c
	K = ar
	at = as
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	L = J
	bj = K
	bk = at
M:
	c3 = m.G1
	if c3 == 0 {
		goto N
	}
O:
	au = L
	av = bj
	N = bk
f:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
	bm = au
	bn = av
	bo = N
Q:
	c5 = m.G1
	if c5 == 0 {
		goto R
	}
S:
	v = bn
	w = bo
b:
	c6 = m.G1
	if c6 != 0 {
		goto T
	}
	bp = 0
U:
	j = v
	h = bp
a:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	by = j
	bz = h
W:
	ax = by
	O = bz
g:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
Y:
	bA = ax
Z:
	c9 = m.G1
	if c9 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 40
	bM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bN
	q = bW
	n = bO
	x = bP
	ay = bQ
	az = bR
	aA = bS
	P = bT
	Q = bU
	R = bV
	goto n
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bG
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bD
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bF
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 40
	m.StepsLeft = b
	return 0
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	S = b3
	goto p
q:
	b5 = m.G0
	aB = 128
	y = b5 - aB
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+88)) = 0
	m.StepsLeft = b - 1
	T = Fn12627(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = T
	z = base.B2i32(T == 0)
	d = y
	l = T
	goto r
s:
	if z != 0 {
		bm = c
		bn = z
		bo = l
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l + 128
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	r = b7
	goto t
u:
	aC = b8
	goto v
w:
	b9 = m.G1
	aD = 0
	if base.B2i32(b9 == aD)|base.B2i32(S == aD) != 0 {
		goto ab
	}
	A = r
ac:
	cc = m.G1
	if cc == 0 {
		goto ad
	}
	aF = A
ae:
	aG = aF
	goto x
ab:
	m.StepsLeft = b - 1
	ca = Fn1368(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		bB = r
		bC = l
		bD = P
		bE = Q
		bF = R
		bG = 0
		goto h
	}
	A = ca
	goto ac
ad:
	aE = base.B2i32(A == 0)
	if A == 0 {
		v = aE
		w = l
		goto b
	}
	aF = aE
	goto ae
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ce = base.B2i32(B == 0)
	if B == 0 {
		v = B
		w = ce
		goto b
	}
	aH = B
	aI = 0
	s = d + 88
	C = d + 92
	goto z
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(2 <= uint32(aK-3)) {
		ae = base.B2i32(aK != 3)
		goto C
	}
	dj = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dk
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cg
	aL = d - -64
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if aN == aO {
		goto i
	}
	U = aN
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	ci = Fn12607(m, aM, ch)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto ag
	}
	aR = 1
ah:
	aS = aR
ai:
	if aS == 0 {
		j = e
		h = f
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dl
	aT = e + 16
	dm = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dm
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cn
	Y = d + 40
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if aV == aW {
		goto j
	}
	Z = aV
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	cp = Fn12607(m, aU, co)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto ak
	}
	aZ = 1
al:
	a0 = aZ
am:
	if a0 == 0 {
		j = Y
		h = f
		goto a
	}
	if q != 0 {
		goto an
	}
ao:
	o = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cu = base.B2i32(n == 0)
	if n == 0 {
		L = o
		bj = cu
		bk = f
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if ad != o {
		J = o
		K = ad
		at = f
		goto K
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if o != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 0
	au = o
	av = ad
	N = f
	goto f
ar:
	aR = 0
	goto ah
i:
	m.StepsLeft = b - 1
	V = Fn243(m, aM)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	W = Fn243(m, cj)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
	if W == 0 {
		goto c
	}
	X = c + 228
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aQ == ck {
		goto as
	}
	D = aQ
at:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	*(*int32)(unsafe.Add(a, uint32(X))) = D + 8
	aS = 1
	goto ai
ag:
	aP = U + 8
	if aO != aP {
		U = aP
		goto af
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn242(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn242(m, W)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	cl = Fn246(m, c+220, X, c+224)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	D = cm
	goto at
au:
	aZ = 0
	goto al
j:
	m.StepsLeft = b - 1
	aa = Fn243(m, aU)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	ab = Fn243(m, cq)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto d
	}
	if ab == 0 {
		goto d
	}
	ac = c + 228
	aY = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aY == cr {
		goto av
	}
	E = aY
aw:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(ac))) = E + 8
	a0 = 1
	goto am
ak:
	aX = Z + 8
	if aW != aX {
		Z = aX
		goto aj
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn242(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn242(m, ab)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn246(m, c+220, ac, c+224)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = ct
	goto aw
an:
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn12630(m, o)
	a = m.M
	b = m.StepsLeft
	goto aq
D:
	if ae == 0 {
		goto ax
	}
	bH = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bH
	cB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cB
	dp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dp
	a3 = d + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if a5 == a6 {
		goto k
	}
	af = a5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	cD = Fn12607(m, a4, cC)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25255288
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	dq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dq
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cE
aA:
	aj = 0
aB:
	cJ = base.B2i32(aj == 0)
	if aj == 0 {
		j = cJ
		h = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if a9 == cK {
		goto aC
	}
	an = a9
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = an + 8
	dr = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(an))) = dr
	be = f
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cU + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bg = bf + 40
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bg
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = base.B2i32(cV == 2)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bh
	ao = bh
	p = be
	ap = bg
	goto E
ax:
	if f != 0 {
		goto aF
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cx == 1 {
		goto aG
	}
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	do = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25179872
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	v = e
	w = a2
	goto b
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25255194
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	j = e
	h = f
	goto a
aI:
	m.StepsLeft = b - 1
	t = Fn12627(m, 8)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cA
	be = t
	goto aE
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(cy-1) < 2 {
		goto aI
	}
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	v = e
	w = t
	goto b
k:
	m.StepsLeft = b - 1
	ag = Fn243(m, a4)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	ah = Fn243(m, cF)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto e
	}
	if ah == 0 {
		goto e
	}
	ai = c + 228
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if a8 == cG {
		goto aK
	}
	F = a8
aL:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai))) = F + 8
	aj = 1
	goto aB
az:
	a7 = af + 8
	if a6 != a7 {
		af = a7
		goto ay
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn242(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn242(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aA
aK:
	m.StepsLeft = b - 1
	cH = Fn246(m, c+220, ai, c+224)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	F = cI
	goto aL
aC:
	G = d + 84
	ba = 0
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	bb = cL - ak
	if 1073741822 < bb {
		H = ba
		goto l
	}
	al = 1
	bc = bb << (uint(al) % 32)
	if uint32(bc) <= uint32(al) {
		goto aM
	}
	am = bc
aN:
	if ak != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	cN = Fn12627(m, am)
	a = m.M
	b = m.StepsLeft
	u = cN
aP:
	if u == 0 {
		H = ba
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(C))) = u + (cO - cP)
	bd = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + (cQ-cR)<<(uint(bd)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	H = bd
l:
	cS = base.B2i32(H == 0)
	if H == 0 {
		ar = cS
		as = f
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+92))
	an = cT
	goto aD
aM:
	am = al
	goto aN
aO:
	m.StepsLeft = b - 1
	cM = Fn12633(m, ak, am)
	a = m.M
	b = m.StepsLeft
	u = cM
	goto aP
F:
	m.StepsLeft = b - 1
	cX = Fn1368(m, c)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cY = m.G1
	if cY == bi {
		bB = ao
		bC = p
		bD = ap
		bE = s
		bF = C
		bG = bi
		goto h
	}
	I = cX
	goto G
H:
	c0 = base.B2i32(I == 0)
	if I == 0 {
		j = c0
		h = p
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq != 0 {
		e = aq
		f = p
		aJ = ap
		goto A
	}
	j = aq
	h = p
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	j = ar
	h = as
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	au = J
	av = K
	N = at
	goto f
N:
	if L != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 0
	goto O
aQ:
	m.StepsLeft = b - 1
	Fn12630(m, L)
	a = m.M
	b = m.StepsLeft
	goto aR
P:
	bl = 1
	if q == 0 {
		ax = bl
		O = N
		goto g
	}
	bA = bl
	goto Z
R:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	goto S
T:
	bp = w
	goto U
V:
	if h != 0 {
		goto aS
	}
aT:
	bq = 0
	br = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if br == bs {
		ax = bq
		O = bs
		goto g
	}
	aw = br
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	bu = aw - 8
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		goto aV
	}
aW:
	if bt != 0 {
		goto aX
	}
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if bw != bx {
		aw = bw
		goto aU
	}
	by = bq
	bz = bx
	goto W
aS:
	m.StepsLeft = b - 1
	Fn12630(m, h)
	a = m.M
	b = m.StepsLeft
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn12630(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn12630(m, bt)
	a = m.M
	b = m.StepsLeft
	goto aY
X:
	if O != 0 {
		goto aZ
	}
a0:
	goto Y
aZ:
	m.StepsLeft = b - 1
	Fn12630(m, O)
	a = m.M
	b = m.StepsLeft
	goto a0
aa:
	m.G0 = d + 128
	m.StepsLeft = b
	return bA
}
func Fn1810(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eR, eS, eT, eU, eV, v, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, aO, cD, bH, aP, bI, X, cE, G, H, I, e6, e7, e8, e9, fa int32
	var fb, fc, i, fd, cF, cG, bJ, C, fe, cH, aQ, ff, fg, fh, fi, fj int32
	var bK, fk, fl, fm, w, al, cI, fn, fo, fp, fq, fr, fs, ft, am, fu int32
	var Y, fv, fw, cJ, cK, cL, Z, aa, fx, bL, cM, fy, cN, fz, fA, fB int32
	var cO, fC, an, cP, ao, ap, fD, cQ, fE, fF, cR, bM, bN, fG, fH, aR int32
	var fI, fJ, fK, cS, cT, cU, fL, fM, bO, fN, fO, fP, aS, aT, aU, aV int32
	var fQ, fR, fS, fT, fU, fV, bP, fW, fX, fY, cV, fZ, c, f0, cW, cX int32
	var f1, cY, aW, bQ, aX, f2, f3, ab, cZ, c0, c1, f4, aq, f5, f6, c2 int32
	var bR, bS, c3, bT, bU, aY, f7, c4, f8, f9, aZ, c5, c6, c7, c8, ar int32
	var c9, da, ga, a0, bV, db, a1, dc, dd, de, df, dg, bW, bX, a2, bY int32
	var gb, dh, gc, gd, as, bZ, at, ac, ad, ge, gf, a3, gg, gh, di, dj int32
	var gi, a4, b0, a5, gj, b1, gk, gl, gm, gn, gp, a6, gq, gr, gs, gt int32
	var a7, b2, b3, dk, gu, gv, gw, gx, gy, gz, gA, dl, gB, gC, gD, b4 int32
	var b5, gE, dm, gF, gG, dn, gH, gI, gJ, gK, gL, gM, gN, a8, gO, gP int32
	var gQ, do, gR, x, gS, a9, dp, gT, gU, dq, dr, b6, gV, ds, dt, gW int32
	var gX, ba, gY, au, O, bb, ae, P, Q, R, gZ, g0, g1, du, g2, g3 int32
	var bc, g4, g5, g6, g7, g8, g9, ha, hb, bd, hc, hd, he, hf, hg, hh int32
	var hi, b7, hj, dv, hk, hl, be, hm, hn, dw, ho, hp, dx, dy, hq, hr int32
	var hs, ht, hu, dz, hv, hw, hx, hy, hz, hA, hB, dA, bf, b8, hC, hD int32
	var hE, af, hF, bg, bh, b9, hG, hH, hI, dB, h, S, D, bi, hJ, hK int32
	var ca, dC, dD, dE, hL, cb, hM, cc, dF, dG, hN, hO, cd, dH, dI, dJ int32
	var hP, hQ, dK, ag, T, ah, ce, dL, dM, U, dN, dO, dP, dQ, dR, hR int32
	var bj, av, g, hS, aw, hT, ax, hU, ay, az, hV, dS, hW, bk, hX, hY int32
	var hZ, h0, dT, h1, bl, h2, h3, h4, h5, dU, h6, bm, h7, h8, h9, ia int32
	var dV, ib, bn, ic, id, ie, ig, dW, dX, dY, dZ, V, d0, d1, d2, d3 int32
	var ih, ii, ij, ik, il, d4, d, e, f, im, d5, in, d6, io, d7, ip int32
	var d8, iq, d9, ir, ea, is, eb, it, ec, iu, ed, iv, ee, iw, ef, ix int32
	var eg, iy, eh, iz, ei, iA, ej, iB, ek, iC, el, iD, em, iE, en, iF int32
	var cf, cg, bo, ch, y, eo, iG, J, E, iH, z, ep, iI, iJ, eq, iK int32
	var iL, er, iM, iN, es, iO, iP, et, iQ, iR, eu, iS, iT, ev, ew, iU int32
	var iV, ex, ey, ci, bp, K, L, iW, iX, cj, iY, ez, iZ, ck, i0, i1 int32
	var cl, i2, i3, cm, i4, i5, cn, i6, i7, co, i8, i9, N, eA, eB, eC int32
	var cp, ja, bq, cq, cr, cs, ct, jb, jc, jd, eD, je, A, ai, cu, cv int32
	var cw, aA, aB, aC, aD, jf, eE, jg, jh, cx, ji, jj, eF, jk, eG, br int32
	var aE, aF, aj, jl, jm, jn, bs, jo, jp, jq, bt, jr, js, bu, jt, ju int32
	var jv, jw, jx, aG, jy, jz, jA, jB, jC, aH, F, cy, eH, cz, jD, jE int32
	var jF, jG, jH, jI, jJ, aI, jK, jL, aJ, jM, jN, bv, jO, eI, jP, jQ int32
	var eJ, jR, W, jS, eK, bw, aK, jT, eL, eM, bx, jU, jV, eN, jW, aL int32
	var jX, jY, by, jZ, j0, j1, eO, j2, ak, bz, cA, j3, j4, j5, j6, bA int32
	var cB, cC, j7, j8, j9, eP, ka, bB, bC, bD, bE, bF, kb, kc, kd, ke int32
	var kf, kg, aM, kh, ki, kj, bG, kk, eQ, aN, kl, j, k, l, n, o int32
	var p, q, r, s, t, km, kn, ko, kp, kq, kr, B, ks, kt, ku int32
	u = 0
	eR = m.G1
	if eR == 2 {
		goto s
	}
	aO = l0
	cD = u
	bH = u
	aP = u
	bI = u
	X = u
	cE = u
	G = u
	H = u
	I = u
t:
	e6 = m.G1
	if e6 == 2 {
		goto u
	}
	i = u
v:
	fd = m.G1
	if fd == 0 {
		goto w
	}
	bJ = cD
	C = cE
x:
	fe = m.G1
	cH = 0
	if base.B2i32(fe == cH)|base.B2i32(i == cH) != 0 {
		goto y
	}
	c = aO
z:
	f0 = m.G1
	if f0 == 0 {
		goto A
	}
	aW = bJ
	bQ = bH
	aX = bI
B:
	f2 = m.G1
	if f2 == 0 {
		goto C
	}
	ab = aX
D:
	cZ = aW
	c0 = bQ
	c1 = aP
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = m.G1
	if f4 == 0 {
		goto F
	}
	bT = cZ
	bU = c0
	aY = c1
G:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
I:
	f9 = m.G1
	if f9 == 0 {
		goto J
	}
	c6 = bT
	c7 = bU
K:
	c8 = c6
	ar = c7
	c9 = aY
	da = ab
L:
	ga = m.G1
	if ga == 0 {
		goto M
	}
	bW = c8
	bX = c9
	a2 = da
	bY = X
N:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	gd = m.G1
	if gd == 0 {
		aN = a2
		goto c
	}
	as = bW
	bZ = ar
	at = bX
	ac = a2
	ad = bY
i:
	ge = m.G1
	if ge == 0 {
		goto Q
	}
	a3 = bZ
R:
	gg = m.G1
	if gg == 0 {
		goto S
	}
	a4 = as
	b0 = a3
	a5 = at
T:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
	x = ac
V:
	gS = m.G1
	if gS == 0 {
		goto W
	}
	au = a4
	O = b0
	bb = a5
	ae = ad
	P = G
	Q = H
	R = I
X:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
	du = bb
Z:
	g2 = m.G1
	if g2 == 0 {
		goto aa
	}
	bc = du
ab:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
ad:
	hB = m.G1
	if hB == 0 {
		goto ae
	}
	bf = au
	b8 = bc
af:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	af = b8
ah:
	hF = m.G1
	if hF == 0 {
		goto ai
	}
	bq = c
	cq = bf
	cr = af
	cs = ae
	ct = P
aj:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
	eD = bq
al:
	je = m.G1
	if je == 0 {
		aN = x
		goto c
	}
	A = eD
	ai = cq
	cu = O
	cv = cr
	cw = x
	aA = cs
	aB = ct
	aC = Q
	aD = R
j:
	jf = m.G1
	if jf == 0 {
		goto am
	}
	br = ai
	aE = cu
	aF = cv
	aj = cw
an:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	bs = br
ap:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(i == 9) != 0 {
		goto aq
	}
	bt = aE
ar:
	jr = m.G1
	if base.B2i32(jr == 0)&base.B2i32(bt == 2) != 0 {
		aN = aj
		goto c
	}
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(i == 10) != 0 {
		goto as
	}
	eQ = aj
at:
	aN = eQ
c:
	kl = m.G1
	if kl == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 40
	eV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	eX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+36))
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aO = eW
	cD = e5
	bH = eX
	aP = e4
	bI = eY
	X = eZ
	cE = e0
	G = e1
	H = e2
	I = e3
	goto t
a:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = t
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = s
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 40
	m.StepsLeft = b
	return 0
u:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	i = fc
	goto v
w:
	cF = m.G0
	cG = cF - 16
	m.G0 = cG
	bJ = cF
	C = cG
	goto x
y:
	aQ = 0
	ff = m.G1
	if ff == 2 {
		goto av
	}
	w = aO
	al = aQ
	cI = aQ
aw:
	fn = m.G1
	if fn == 2 {
		goto ax
	}
	am = aQ
ay:
	fu = m.G1
	if fu != 0 {
		goto az
	}
	Y = base.B2i32(w == 0)
aA:
	fv = m.G1
	if fv == 0 {
		goto aB
	}
	cL = aQ
	Z = al
	aa = Y
aC:
	fx = m.G1
	if fx == 0 {
		goto aD
	}
aE:
	fy = m.G1
	cN = 0
	if base.B2i32(fy == cN)|base.B2i32(am == cN) != 0 {
		goto aF
	}
aG:
	fA = m.G1
	if fA == 0 {
		goto aH
	}
aI:
	fB = m.G1
	if fB == 0 {
		goto aJ
	}
	ao = Z
	ap = aa
h:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(am == 1) != 0 {
		goto aK
	}
aL:
	fF = m.G1
	if fF == 0 {
		goto aM
	}
	cR = w
	bM = ao
	bN = ap
aN:
	fG = m.G1
	if fG == 0 {
		goto aO
	}
	aR = cR
aP:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(am == 2) != 0 {
		goto aQ
	}
aR:
	fK = m.G1
	if fK == 0 {
		goto aS
	}
	cS = aR
	cT = bM
	cU = bN
aT:
	fL = m.G1
	if fL == 0 {
		goto aU
	}
	bO = cS
aV:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(am == 3) != 0 {
		goto aW
	}
aX:
	fP = m.G1
	if fP == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fZ = m.G1
	if fZ == 1 {
		j = aO
		k = bJ
		l = bH
		n = aP
		o = bI
		p = X
		q = G
		r = H
		s = I
		t = 0
		goto a
	}
	c = cV
	goto z
av:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	fl = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	w = fk
	al = fm
	cI = fl
	goto aw
d:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aV
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aS
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = aT
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	cV = 0
	goto k
ax:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	am = ft
	goto ay
az:
	Y = cI
	goto aA
aB:
	if Y != 0 {
		ao = al
		ap = Y
		goto h
	}
	if w&3 != 0 {
		ao = al
		ap = Y
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if fw&31 != 12 {
		ao = al
		ap = Y
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cK = cJ & -2
	cL = cK
	Z = cJ
	aa = cK
	goto aC
aD:
	bL = cL
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 27704912 {
		goto aI
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bL)+52))
	if cM != 0 {
		bL = cM
		goto aZ
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5019(m, aa, 27704912)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		aS = w
		aT = Z
		aU = aa
		aV = 0
		goto d
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	cO = w + 20
	if Z&1 == 0 {
		goto a0
	}
	an = cO
a1:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if cP&1 == 0 {
		cR = an
		bM = Z
		bN = aa
		goto aN
	}
	if cP&64 != 0 {
		cS = an
		cT = Z
		cU = aa
		goto aT
	}
	cV = an
	goto k
a0:
	fC = *(*int32)(unsafe.Add(a, uint32(cO)))
	an = fC
	goto a1
aK:
	m.StepsLeft = b - 1
	Fn5020(m, w, 25268933)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fE = m.G1
	if fE == cQ {
		aS = w
		aT = ao
		aU = ap
		aV = cQ
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fH = *(*int32)(unsafe.Add(a, _consts[17]))
	aR = fH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4979(m, aR, 25237957, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		aS = aR
		aT = bM
		aU = bN
		aV = 2
		goto d
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	fM = *(*int32)(unsafe.Add(a, _consts[18]))
	bO = fM
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4979(m, bO, 25191493, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aS = bO
		aT = cT
		aU = cU
		aV = 3
		goto d
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if cX != 0 {
		goto a2
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cY = f1
a3:
	aW = cY
	bQ = cW
	aX = cW & 4
	goto B
a2:
	cY = cX
	goto a3
C:
	if aX != 0 {
		c8 = aW
		ar = bQ
		c9 = aP
		da = aX
		goto L
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ab = f3
	goto D
F:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = base.B2i32(aq == 2)
	if aq == 2 {
		goto a4
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = c2
	bS = f6 - c2
a5:
	c3 = base.B2i32(ab <= bS)
	if ab <= bS {
		as = aq
		bZ = c3
		at = bR
		ac = ab
		ad = X
		goto i
	}
	bT = aq
	bU = c3
	aY = bR
	goto G
a4:
	bR = f5
	bS = 0
	goto a5
H:
	m.StepsLeft = b - 1
	Fn1844(m, c, 2)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	f8 = m.G1
	if f8 == c4 {
		j = c
		k = bT
		l = bU
		n = aY
		o = ab
		p = X
		q = G
		r = H
		s = I
		t = c4
		goto a
	}
	goto I
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = base.B2i32(aZ&4 == 0)
	if aZ&4 == 0 {
		cZ = c5
		c0 = aZ
		c1 = aY
		goto E
	}
	c6 = c5
	c7 = aZ
	goto K
M:
	a0 = 2
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = base.B2i32(bV == a0)
	if db == 0 {
		goto a6
	}
	de = db
	df = X
a7:
	dg = ar & 512
	if dg != 0 {
		aN = a0
		goto c
	}
	bW = dg
	bX = de
	a2 = a0
	bY = df
	goto N
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	dd = base.B2i32(a1 != dc)
	if a1 != dc {
		as = bV
		bZ = ar
		at = dd
		ac = a0
		ad = a1
		goto i
	}
	de = dd
	df = a1
	goto a7
O:
	dh = 2
	m.StepsLeft = b - 1
	Fn1854(m, c, dh)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		j = c
		k = bW
		l = ar
		n = bX
		o = a2
		p = bY
		q = G
		r = H
		s = I
		t = dh
		goto a
	}
	goto P
Q:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a3 = base.B2i32(gf == 0)
	goto R
S:
	if a3 != 0 {
		A = c
		ai = as
		cu = a3
		cv = at
		cw = ac
		aA = ad
		aB = G
		aC = H
		aD = I
		goto j
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+136))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(gh+71))))
	dj = base.B2i32(di&1 == 0)
	if di&1 == 0 {
		A = c
		ai = as
		cu = dj
		cv = at
		cw = ac
		aA = ad
		aB = G
		aC = H
		aD = I
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+132))
	a4 = gi
	b0 = dj
	a5 = 0
	goto T
U:
	b1 = 0
	gk = m.G1
	if gk == 2 {
		goto a8
	}
	a7 = b1
	b2 = 10
	b3 = a4
	dk = b1
a9:
	gu = m.G1
	if gu == 2 {
		goto ba
	}
	dl = b1
bb:
	gB = m.G1
	if gB == 0 {
		goto bc
	}
	b4 = b3
	b5 = dk
bd:
	gE = m.G1
	dm = 0
	if base.B2i32(gE == dm)|base.B2i32(dl == dm) != 0 {
		goto be
	}
	dn = a7
bf:
	gH = m.G1
	if gH == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gR = m.G1
	if gR == 1 {
		j = c
		k = a4
		l = b0
		n = a5
		o = ac
		p = ad
		q = G
		r = H
		s = I
		t = 3
		goto a
	}
	x = do
	goto V
a8:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 16
	gp = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(a6)))
	gr = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = gq
	b2 = gr
	b3 = gs
	dk = gt
	goto a9
bh:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	do = 0
	goto l
ba:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	dl = gA
	goto bb
bc:
	gC = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	gD = Fn4500(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = gD
	b5 = gC
	goto bd
be:
	m.StepsLeft = b - 1
	gF = Fn9443(m, b5, a7, b2, b4)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bh
	}
	dn = gF
	goto bf
bg:
	do = dn
	goto l
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = a9 + 16
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if gT&32 != 0 {
		goto bi
	}
	dq = dp
bj:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b6 = dq + dr
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b6
	if a9 != 2 {
		goto bk
	}
	ds = a5
bl:
	dt = x + 16
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if gW&32 != 0 {
		goto bm
	}
	ba = dt
bn:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ba
	gY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	au = b6
	O = ba
	bb = b6 + ds
	ae = gY
	P = C + 12
	Q = C + 8
	R = ba + 10
	goto X
bi:
	gU = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = gU
	goto bj
bk:
	gV = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ds = gV - dr
	goto bl
bm:
	gX = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = gX
	goto bn
Y:
	m.StepsLeft = b - 1
	g0 = Fn10397(m, ae, P, bb, Q, R, 393216)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		j = c
		k = au
		l = O
		n = bb
		o = x
		p = ae
		q = P
		r = Q
		s = R
		t = 4
		goto a
	}
	du = g0
	goto Z
aa:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bc = g3
	goto ab
ac:
	g5 = m.G1
	if g5 == 2 {
		goto bo
	}
	bd = bc
bp:
	hc = m.G1
	if hc == 2 {
		goto bq
	}
	b7 = 0
br:
	hj = m.G1
	dv = 0
	if base.B2i32(hj == dv)|base.B2i32(b7 == dv) != 0 {
		goto bs
	}
	be = bd
bt:
	hm = m.G1
	if base.B2i32(hm == 0)&base.B2i32(be == 2) != 0 {
		goto m
	}
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(b7 == 1) != 0 {
		goto bu
	}
bv:
	hp = m.G1
	if hp == 0 {
		goto bw
	}
m:
	hA = m.G1
	if hA == 1 {
		j = c
		k = au
		l = O
		n = bc
		o = x
		p = ae
		q = P
		r = Q
		s = R
		t = 5
		goto a
	}
	goto ad
bo:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bd = hb
	goto bp
n:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = dy
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + dz
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dx
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + dz
	goto m
bq:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	b7 = hi
	goto br
bs:
	m.StepsLeft = b - 1
	hk = Fn10409(m, bd)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		dx = bd
		dy = 0
		goto n
	}
	be = hk
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5150(m, be)
	a = m.M
	b = m.StepsLeft
	dw = 1
	ho = m.G1
	if ho == dw {
		dx = be
		dy = dw
		goto n
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bf = dA - au
	b8 = dA
	goto af
ag:
	m.StepsLeft = b - 1
	hD = Fn1856(m, c, bf, 2)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		j = c
		k = bf
		l = O
		n = b8
		o = x
		p = ae
		q = P
		r = Q
		s = R
		t = 6
		goto a
	}
	af = hD
	goto ah
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bh <= bg {
		goto bx
	}
	b9 = af + 16
	hG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if hH&32 != 0 {
		goto by
	}
	dB = b9
bz:
	h = dB + bg
	S = bh - bg
	D = 0
	if h == D {
		goto bA
	}
	bi = hG ^ -1
	if 23 <= uint32(S) {
		goto bB
	}
	cf = bi
	cg = h
	bo = S
bC:
	if 8 <= uint32(bo) {
		goto bD
	}
	bp = cf
	K = cg
	L = bo
bE:
	if L == 0 {
		N = bp
		goto b
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	iX = *(*int32)(unsafe.Add(a, uint32((iW^bp)&255<<2)+uint32(_consts[19])))
	cj = iX ^ int32(uint32(bp)>>8)
	if L == 1 {
		N = cj
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ez = 2
	iZ = *(*int32)(unsafe.Add(a, uint32((iY^cj)&255<<(uint(ez)%32))+uint32(_consts[19])))
	ck = iZ ^ int32(uint32(cj)>>8)
	if L == ez {
		N = ck
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	i1 = *(*int32)(unsafe.Add(a, uint32((i0^ck)&255<<2)+uint32(_consts[19])))
	cl = i1 ^ int32(uint32(ck)>>8)
	if L == 3 {
		N = cl
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	i3 = *(*int32)(unsafe.Add(a, uint32((i2^cl)&255<<2)+uint32(_consts[19])))
	cm = i3 ^ int32(uint32(cl)>>8)
	if L == 4 {
		N = cm
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	i5 = *(*int32)(unsafe.Add(a, uint32((i4^cm)&255<<2)+uint32(_consts[19])))
	cn = i5 ^ int32(uint32(cm)>>8)
	if L == 5 {
		N = cn
		goto b
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	i7 = *(*int32)(unsafe.Add(a, uint32((i6^cn)&255<<2)+uint32(_consts[19])))
	co = i7 ^ int32(uint32(cn)>>8)
	if L == 6 {
		N = co
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	i9 = *(*int32)(unsafe.Add(a, uint32((i8^co)&255<<2)+uint32(_consts[19])))
	N = i9 ^ int32(uint32(co)>>8)
b:
	eA = N ^ -1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eA
	eB = h
	eC = b9
	cp = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cp
	ja = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bq = ja - O
	cq = cp
	cr = eB
	cs = bh
	ct = eC
	goto aj
bx:
	eB = af
	eC = P
	cp = bg - bh
	goto bG
by:
	hI = *(*int32)(unsafe.Add(a, uint32(b9)))
	dB = hI
	goto bz
bA:
	eA = 0
	goto bF
bB:
	if h&3 == 0 {
		ag = bi
		T = h
		ah = S
		goto e
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	hK = *(*int32)(unsafe.Add(a, uint32((hJ^bi)&255<<2)+uint32(_consts[19])))
	ca = hK ^ int32(uint32(bi)>>8)
	dC = 1
	dD = h + dC
	dE = S - dC
	if dE == 0 {
		goto o
	}
	if dD&3 == 0 {
		goto o
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cb = 2
	hM = *(*int32)(unsafe.Add(a, uint32((hL^ca)&255<<(uint(cb)%32))+uint32(_consts[19])))
	cc = hM ^ int32(uint32(ca)>>8)
	dF = h + cb
	dG = S - cb
	if dG == 0 {
		goto p
	}
	if dF&3 == 0 {
		goto p
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	hO = *(*int32)(unsafe.Add(a, uint32((hN^cc)&255<<2)+uint32(_consts[19])))
	cd = hO ^ int32(uint32(cc)>>8)
	dH = 3
	dI = h + dH
	dJ = S - dH
	if dJ == 0 {
		goto q
	}
	if dI&3 == 0 {
		goto q
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	hQ = *(*int32)(unsafe.Add(a, uint32((hP^cd)&255<<2)+uint32(_consts[19])))
	dK = 4
	ag = hQ ^ int32(uint32(cd)>>8)
	T = h + dK
	ah = S - dK
e:
	ce = base.I32_div_u_s(ah, int32(20))
	dL = ce - 1
	if dL == 0 {
		goto bH
	}
	dM = ag
	U = T
	dN = D
	dO = D
	dP = D
	dQ = D
	dR = dL
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	bj = hR ^ dM
	av = 22
	g = 1020
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(av)%32))&g)+uint32(_consts[20])))
	aw = 14
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	ax = 6
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	ay = 255
	az = 2
	hV = *(*int32)(unsafe.Add(a, uint32(bj&ay<<(uint(az)%32))+uint32(_consts[23])))
	dS = hS ^ (hT ^ (hU ^ hV))
	hW = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bk = hW ^ dQ
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(av)%32))&g)+uint32(_consts[20])))
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	hZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bk&ay<<(uint(az)%32))+uint32(_consts[23])))
	dT = hX ^ (hY ^ (hZ ^ h0))
	h1 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bl = h1 ^ dP
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(av)%32))&g)+uint32(_consts[20])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	h4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bl&ay<<(uint(az)%32))+uint32(_consts[23])))
	dU = h2 ^ (h3 ^ (h4 ^ h5))
	h6 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bm = h6 ^ dN
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(av)%32))&g)+uint32(_consts[20])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	ia = *(*int32)(unsafe.Add(a, uint32(bm&ay<<(uint(az)%32))+uint32(_consts[23])))
	dV = h7 ^ (h8 ^ (h9 ^ ia))
	ib = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bn = ib ^ dO
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(av)%32))&g)+uint32(_consts[20])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aw)%32))&g)+uint32(_consts[21])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(ax)%32))&g)+uint32(_consts[22])))
	ig = *(*int32)(unsafe.Add(a, uint32(bn&ay<<(uint(az)%32))+uint32(_consts[23])))
	dW = ic ^ (id ^ (ie ^ ig))
	dX = dR - 1
	if dX != 0 {
		dM = dS
		U = U + 20
		dN = dV
		dO = dW
		dP = dU
		dQ = dT
		dR = dX
		goto bI
	}
	dY = 20
	dZ = dS
	V = T + ce*dY - dY
	d0 = dV
	d1 = dW
	d2 = dU
	d3 = dT
bJ:
	ih = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(V)+4))
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	d4 = il ^ dZ
	d = 8
	e = 255
	f = 2
	im = *(*int32)(unsafe.Add(a, uint32(d4&e<<(uint(f)%32))+uint32(_consts[19])))
	d5 = int32(uint32(d4)>>(uint(d)%32)) ^ im
	in = *(*int32)(unsafe.Add(a, uint32(d5&e<<(uint(f)%32))+uint32(_consts[19])))
	d6 = int32(uint32(d5)>>(uint(d)%32)) ^ in
	io = *(*int32)(unsafe.Add(a, uint32(d6&e<<(uint(f)%32))+uint32(_consts[19])))
	d7 = int32(uint32(d6)>>(uint(d)%32)) ^ io
	ip = *(*int32)(unsafe.Add(a, uint32(d7&e<<(uint(f)%32))+uint32(_consts[19])))
	d8 = ik ^ (ip ^ d1) ^ int32(uint32(d7)>>(uint(d)%32))
	iq = *(*int32)(unsafe.Add(a, uint32(d8&e<<(uint(f)%32))+uint32(_consts[19])))
	d9 = int32(uint32(d8)>>(uint(d)%32)) ^ iq
	ir = *(*int32)(unsafe.Add(a, uint32(d9&e<<(uint(f)%32))+uint32(_consts[19])))
	ea = int32(uint32(d9)>>(uint(d)%32)) ^ ir
	is = *(*int32)(unsafe.Add(a, uint32(ea&e<<(uint(f)%32))+uint32(_consts[19])))
	eb = int32(uint32(ea)>>(uint(d)%32)) ^ is
	it = *(*int32)(unsafe.Add(a, uint32(eb&e<<(uint(f)%32))+uint32(_consts[19])))
	ec = ij ^ (it ^ d0) ^ int32(uint32(eb)>>(uint(d)%32))
	iu = *(*int32)(unsafe.Add(a, uint32(ec&e<<(uint(f)%32))+uint32(_consts[19])))
	ed = int32(uint32(ec)>>(uint(d)%32)) ^ iu
	iv = *(*int32)(unsafe.Add(a, uint32(ed&e<<(uint(f)%32))+uint32(_consts[19])))
	ee = int32(uint32(ed)>>(uint(d)%32)) ^ iv
	iw = *(*int32)(unsafe.Add(a, uint32(ee&e<<(uint(f)%32))+uint32(_consts[19])))
	ef = int32(uint32(ee)>>(uint(d)%32)) ^ iw
	ix = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[19])))
	eg = ii ^ (ix ^ d2) ^ int32(uint32(ef)>>(uint(d)%32))
	iy = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[19])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ iy
	iz = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[19])))
	ei = int32(uint32(eh)>>(uint(d)%32)) ^ iz
	iA = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[19])))
	ej = int32(uint32(ei)>>(uint(d)%32)) ^ iA
	iB = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[19])))
	ek = ih ^ (iB ^ d3) ^ int32(uint32(ej)>>(uint(d)%32))
	iC = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[19])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ iC
	iD = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[19])))
	em = int32(uint32(el)>>(uint(d)%32)) ^ iD
	iE = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[19])))
	en = int32(uint32(em)>>(uint(d)%32)) ^ iE
	iF = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[19])))
	cf = int32(uint32(en)>>(uint(d)%32)) ^ iF
	cg = V + 20
	bo = ah + ce*-20
	goto bC
o:
	ag = ca
	T = dD
	ah = dE
	goto e
p:
	ag = cc
	T = dF
	ah = dG
	goto e
q:
	ag = cd
	T = dI
	ah = dJ
	goto e
bH:
	dZ = ag
	V = T
	d0 = D
	d1 = D
	d2 = D
	d3 = D
	goto bJ
bD:
	ch = cf
	y = cg
	eo = bo
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	J = 255
	E = 2
	iH = *(*int32)(unsafe.Add(a, uint32((iG^ch)&J<<(uint(E)%32))+uint32(_consts[19])))
	z = 8
	ep = iH ^ int32(uint32(ch)>>(uint(z)%32))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^ep)&J<<(uint(E)%32))+uint32(_consts[19])))
	eq = int32(uint32(ep)>>(uint(z)%32)) ^ iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y+E))))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^eq)&J<<(uint(E)%32))+uint32(_consts[19])))
	er = int32(uint32(eq)>>(uint(z)%32)) ^ iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^er)&J<<(uint(E)%32))+uint32(_consts[19])))
	es = int32(uint32(er)>>(uint(z)%32)) ^ iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	iP = *(*int32)(unsafe.Add(a, uint32((iO^es)&J<<(uint(E)%32))+uint32(_consts[19])))
	et = int32(uint32(es)>>(uint(z)%32)) ^ iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	iR = *(*int32)(unsafe.Add(a, uint32((iQ^et)&J<<(uint(E)%32))+uint32(_consts[19])))
	eu = int32(uint32(et)>>(uint(z)%32)) ^ iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	iT = *(*int32)(unsafe.Add(a, uint32((iS^eu)&J<<(uint(E)%32))+uint32(_consts[19])))
	ev = int32(uint32(eu)>>(uint(z)%32)) ^ iT
	ew = 7
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(y+ew))))
	iV = *(*int32)(unsafe.Add(a, uint32((iU^ev)&J<<(uint(E)%32))+uint32(_consts[19])))
	ex = int32(uint32(ev)>>(uint(z)%32)) ^ iV
	ey = y + z
	ci = eo - z
	if uint32(ew) < uint32(ci) {
		ch = ex
		y = ey
		eo = ci
		goto bK
	}
	bp = ex
	K = ey
	L = ci
	goto bE
ak:
	m.StepsLeft = b - 1
	jc = Fn9415(m, x, bq)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		j = bq
		k = cq
		l = O
		n = cr
		o = x
		p = cs
		q = ct
		r = Q
		s = R
		t = 7
		goto a
	}
	eD = jc
	goto al
am:
	eE = ai + 16
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if jg&32 != 0 {
		goto bL
	}
	cx = eE
bM:
	ji = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+136))
	if eF != 0 {
		goto bN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(A)+132))
	eG = jk
bO:
	br = cx + ji
	aE = eG
	aF = jj + cx
	aj = 2
	goto an
bL:
	jh = *(*int32)(unsafe.Add(a, uint32(eE)))
	cx = jh
	goto bM
bN:
	eG = eF
	goto bO
ao:
	m.StepsLeft = b - 1
	jm = Fn4547(m, aF, br, aE)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = A
		k = br
		l = aE
		n = aF
		o = aj
		p = aA
		q = aB
		r = aC
		s = aD
		t = 8
		goto a
	}
	bs = jm
	goto ap
aq:
	m.StepsLeft = b - 1
	jp = Fn1855(m, A, bs, 2)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		j = A
		k = bs
		l = aE
		n = aF
		o = aj
		p = aA
		q = aB
		r = aC
		s = aD
		t = 9
		goto a
	}
	bt = jp
	goto ar
as:
	bu = 0
	jt = m.G1
	if jt == 2 {
		goto bP
	}
	aH = A
	F = bt
	cy = bu
	eH = bu
	cz = bu
bQ:
	jD = m.G1
	if jD == 2 {
		goto bR
	}
	aI = bu
bS:
	jK = m.G1
	if jK == 0 {
		goto bT
	}
	aJ = eH
bU:
	jM = m.G1
	if jM == 0 {
		goto bV
	}
	bv = aH
bW:
	jO = m.G1
	eI = 0
	if base.B2i32(jO == eI)|base.B2i32(aI == eI) != 0 {
		goto bX
	}
	eJ = bv
bY:
	jR = m.G1
	if jR == 0 {
		goto bZ
	}
	W = eJ
b0:
	jS = m.G1
	if jS == 0 {
		goto b1
	}
	bw = cy
	aK = cz
b2:
	jT = m.G1
	if jT == 0 {
		goto b3
	}
	bx = bw
b4:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(aI == 1) != 0 {
		goto b5
	}
	aL = F
b6:
	jX = m.G1
	if jX == 0 {
		goto b7
	}
	by = W
b8:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(aI == 2) != 0 {
		goto b9
	}
	eO = by
ca:
	j2 = m.G1
	if j2 == 0 {
		goto cb
	}
	ak = eO
	bz = aL
	cA = bx
r:
	j3 = m.G1
	if j3 == 0 {
		goto cc
	}
	bA = ak
	cB = cA
	cC = aK
cd:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aI == 3) != 0 {
		goto ce
	}
	eP = bA
cf:
	ka = m.G1
	if ka == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	kk = m.G1
	if kk == 1 {
		j = A
		k = bs
		l = bt
		n = aF
		o = aj
		p = aA
		q = aB
		r = aC
		s = aD
		t = 10
		goto a
	}
	eQ = bG
	goto at
bP:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 20
	jx = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(aG)))
	jz = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = jy
	F = jC
	cy = jz
	eH = jA
	cz = jB
	goto bQ
g:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = bF
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bB
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = bE
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 20
	bG = 0
	goto f
bR:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	aI = jJ
	goto bS
bT:
	jL = *(*int32)(unsafe.Add(a, uint32(aH)+136))
	aJ = jL
	goto bU
bV:
	if aJ != 0 {
		W = aH
		goto b0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	bv = jN
	goto bW
bX:
	m.StepsLeft = b - 1
	jP = Fn4537(m, F, bv)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		bB = bv
		bC = F
		bD = cy
		bE = cz
		bF = 0
		goto g
	}
	eJ = jP
	goto bY
bZ:
	bG = F
	goto f
b1:
	eK = *(*int32)(unsafe.Add(a, uint32(W)+140))
	bw = base.B2i32(eK == 0)
	aK = eK
	goto b2
b3:
	if bw != 0 {
		ak = W
		bz = F
		cA = bw
		goto r
	}
	m.StepsLeft = b - 1
	eL = Fn4501(m, aJ)
	a = m.M
	b = m.StepsLeft
	eM = base.B2i32(eL == 0)
	if eL == 0 {
		ak = W
		bz = F
		cA = eM
		goto r
	}
	bx = eM
	goto b4
b5:
	m.StepsLeft = b - 1
	jV = Fn10411(m, aK, F, 131072)
	a = m.M
	b = m.StepsLeft
	eN = 1
	jW = m.G1
	if jW == eN {
		bB = W
		bC = F
		bD = bx
		bE = aK
		bF = eN
		goto g
	}
	aL = jV
	goto b6
b7:
	jY = *(*int32)(unsafe.Add(a, uint32(W)+132))
	by = jY
	goto b8
b9:
	m.StepsLeft = b - 1
	j0 = Fn4537(m, aL, by)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		bB = by
		bC = aL
		bD = bx
		bE = aK
		bF = 2
		goto g
	}
	eO = j0
	goto ca
cb:
	bG = aL
	goto f
cc:
	j4 = *(*int32)(unsafe.Add(a, uint32(ak)+132))
	j5 = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	j6 = *(*int32)(unsafe.Add(a, uint32(ak)+144))
	bA = j6
	cB = j5
	cC = j4
	goto cd
ce:
	m.StepsLeft = b - 1
	j8 = Fn9448(m, bz, aJ, cC, cB, bA)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		bB = bA
		bC = bz
		bD = cB
		bE = cC
		bF = 3
		goto g
	}
	eP = j8
	goto cf
cg:
	bG = eP
	goto f
au:
	m.G0 = C + 16
	m.StepsLeft = b
	return aN
}
func Fn2181(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, aq, ar, as, at, au, p, av, aw, ax, ay, b, d, J, R, az int32
	var aA, aB, aC, aD, aE, aF, g, aG, aH, aI, q, aJ, S, aK, aL, T int32
	var r, e, aM, s, aN, aO, aP, U, aQ, V, W, X, t, aR, Y, aS int32
	var aT, K, aU, aV, u, aW, aX, v, aY, aZ, a0, L, a1, a2, a3, a4 int32
	var a5, Z, aa, ab, a6, a7, w, a8, a9, n, ba, ac, x, f, bb, y int32
	var bc, bd, be, ad, bf, ae, af, ag, z, bg, bh, bi, N, bj, bk, A int32
	var bl, bm, B, bn, bo, bp, O, bq, br, bs, bt, bu, ah, ai, aj, bv int32
	var bw, C, bx, by, l, bz, bA, ak, D, al, am, bB, bC, bD, bE, E int32
	var bF, bG, bH, o, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var F, bU, bV, G, bW, bX, bY, P, bZ, b0, b1, b2, b3, an, ao, ap int32
	var b4, b5, Q, b6, b7, h, i, j, k, b8, b9, ca, cb, cc, cd, H int32
	var ce, cf, cg int32
	_, _, _, _, _, _ = a2, a4, br, bt, b0, b2
	I = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	b = l0
	d = l1
	J = I
	R = I
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	g = I
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	q = R
m:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(g == S) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	r = J
	e = q
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	s = r
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	t = s
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		n = t
		goto b
	}
	K = t
e:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	u = K
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	v = u
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	L = v
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	aa = L
E:
	ab = aa
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	w = ab
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	n = w
b:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	x = n
	f = e
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	y = x
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	z = y
P:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	bi = m.G1
	if bi == 0 {
		l = z
		goto c
	}
	N = z
f:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	A = N
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	B = A
V:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	O = B
X:
	bq = m.G1
	if bq == 0 {
		goto Y
	}
	ai = O
Z:
	aj = ai
aa:
	bv = m.G1
	if bv == 0 {
		goto ab
	}
	C = aj
ac:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
ae:
	l = C
c:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ak
	al = base.B2i32(ak == 0)
ag:
	if al != 0 {
		goto ah
	}
	am = 1
ai:
	if am != 0 {
		goto aj
	}
ak:
	bD = m.G1
	if bD == 0 {
		goto al
	}
	E = D
am:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
ao:
	bH = m.G1
	if bH != 0 {
		goto ap
	}
	o = base.B2i32(b == 0)
aq:
	bI = m.G1
	if bI == 0 {
		goto ar
	}
as:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
au:
	bR = m.G1
	if bR == 0 {
		goto av
	}
g:
	bS = m.G1
	if bS == 0 {
		goto aw
	}
	F = b
ax:
	bU = m.G1
	if bU == 0 {
		goto ay
	}
	G = F
az:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 10) != 0 {
		goto aA
	}
	P = G
aB:
	bZ = m.G1
	if bZ == 0 {
		goto aC
	}
	ao = P
aD:
	ap = ao
aE:
	b4 = m.G1
	if b4 == 0 {
		goto aF
	}
	Q = ap
aG:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 11) != 0 {
		goto aH
	}
d:
	m.StepsLeft = c
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = av
	d = ay
	J = aw
	R = ax
	goto i
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = k
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	m.StepsLeft = c
	return
j:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto k
l:
	if d == 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aH != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = aI
	goto m
n:
	m.StepsLeft = c - 1
	Fn2184(m, b, q)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		h = b
		i = J
		j = q
		k = 0
		goto a
	}
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	r = base.B2i32(T == 0)
	e = T
	goto q
r:
	if r != 0 {
		n = r
		goto b
	}
	s = base.B2i32(b == 0)
	goto s
t:
	if s != 0 {
		K = s
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aO) <= uint32(e) {
		goto aI
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aP) <= uint32(e) {
		goto aJ
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aQ)) {
		V = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		n = V
		goto b
	}
aI:
	W = *(*int32)(unsafe.Add(a, uint32(b)+552))
	X = base.B2i32(W == 0)
	if W == 0 {
		K = X
		goto e
	}
	t = X
	goto u
aJ:
	U = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	n = U
	goto b
v:
	m.StepsLeft = c - 1
	Fn2185(m, b, e)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aS = m.G1
	if aS == Y {
		h = b
		i = t
		j = e
		k = Y
		goto a
	}
	goto w
x:
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	u = base.B2i32(aV == 0)
	goto y
z:
	if u != 0 {
		ab = u
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
	v = aX
	goto A
B:
	m.StepsLeft = c - 1
	aZ = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		h = b
		i = v
		j = e
		k = 2
		goto a
	}
	L = aZ
	goto C
D:
	a2 = 28479688
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = a3 - L
	a4 = 28479724
	a5 = *(*int32)(unsafe.Add(a, _consts[27]))
	Z = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = Z
	aa = Z
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[28]))
	w = a7
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		h = b
		i = w
		j = e
		k = 3
		goto a
	}
	goto J
K:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = base.B2i32(ac == 0)
	f = ac
	goto L
M:
	if x != 0 {
		l = x
		goto c
	}
	y = base.B2i32(b == 0)
	goto N
O:
	if y != 0 {
		N = y
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bd) <= uint32(f) {
		goto aK
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(be) <= uint32(f) {
		goto aL
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bf)) {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		l = ae
		goto c
	}
aK:
	af = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ag = base.B2i32(af == 0)
	if af == 0 {
		N = ag
		goto f
	}
	z = ag
	goto P
aL:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	l = ad
	goto c
Q:
	m.StepsLeft = c - 1
	Fn2185(m, b, f)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		h = b
		i = z
		j = f
		k = 4
		goto a
	}
	goto R
S:
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	A = base.B2i32(bk == 0)
	goto T
U:
	if A != 0 {
		aj = A
		goto aa
	}
	bm = *(*int32)(unsafe.Add(a, _consts[25]))
	B = bm
	goto V
W:
	m.StepsLeft = c - 1
	bo = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = b
		i = B
		j = f
		k = 5
		goto a
	}
	O = bo
	goto X
Y:
	br = 28479688
	bs = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = bs - O
	bt = 28479724
	bu = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = bu - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ah
	ai = ah
	goto Z
ab:
	bw = *(*int32)(unsafe.Add(a, _consts[28]))
	C = bw
	goto ac
ad:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		h = b
		i = C
		j = f
		k = 6
		goto a
	}
	goto ae
af:
	D = f
	al = l
	goto ag
ah:
	am = bz
	goto ai
aj:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 7) != 0 {
		goto aM
	}
aN:
	goto ak
aM:
	m.StepsLeft = c - 1
	Fn2186(m, b, D)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = b
		i = l
		j = D
		k = 7
		goto a
	}
	goto aN
al:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = bE
	goto am
an:
	m.StepsLeft = c - 1
	Fn2187(m, b, E)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = b
		i = l
		j = E
		k = 8
		goto a
	}
	goto ao
ap:
	o = E
	goto aq
ar:
	if o != 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bJ) <= uint32(d) {
		goto aO
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bK) <= uint32(d) {
		goto aP
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bM)) {
		bN = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bN
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		m.StepsLeft = c
		return
	}
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bO == 0 {
		goto g
	}
	goto as
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
at:
	m.StepsLeft = c - 1
	Fn2185(m, b, d)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = b
		i = l
		j = o
		k = 9
		goto a
	}
	goto au
av:
	m.StepsLeft = c
	return
aw:
	bT = *(*int32)(unsafe.Add(a, _consts[24]))
	F = base.B2i32(bT == 0)
	goto ax
ay:
	if F != 0 {
		ap = F
		goto aE
	}
	bV = *(*int32)(unsafe.Add(a, _consts[25]))
	G = bV
	goto az
aA:
	m.StepsLeft = c - 1
	bX = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = G
		i = l
		j = o
		k = 10
		goto a
	}
	P = bX
	goto aB
aC:
	b0 = 28479688
	b1 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b1 - P
	b2 = 28479724
	b3 = *(*int32)(unsafe.Add(a, _consts[27]))
	an = b3 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = an
	ao = an
	goto aD
aF:
	b5 = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = b5
	goto aG
aH:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		h = Q
		i = l
		j = o
		k = 11
		goto a
	}
	goto d
	goto d
}
func Fn2267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var c, P, y, Q, aI, aJ, H, aK, aL, bB, bC, bD, bE, bF, bG, bH int32
	var j, bI, aM, aN, aO, u, bJ, bK, aP, v, aQ, af, bL, ag, aR, I int32
	var aS, R, ah, ai, aT, bM, aU, J, S, aj, aV, bN, ak, z, A, k int32
	var K, al, T, am, an, ao, ap, d, aq, ar, L, e, bO, aW, bP, bQ int32
	var f, bR, U, bS, aX, bT, aY, bU, B, bV, bW, V, bX, bY, W, bZ int32
	var b0, b1, as, b2, b3, b4, b5, b6, aZ, a0, a1, b7, b8, l, b9, ca int32
	var cb, cc, cd, ce, C, cf, cg, ch, a2, ci, cj, a3, X, ck, cl, cm int32
	var Y, cn, a4, co, a5, at, a6, D, au, a7, av, aw, ax, a8, a9, cp int32
	var cq, ba, Z, ay, bb, cr, cs, bc, az, aA, aB, aC, bd, ct, cu, aD int32
	var cv, cw, cx, be, aa, ab, bf, E, i, w, F, G, cy, cz, ac, cA int32
	var cB, ad, cC, cD, cE, aE, cF, cG, cH, cI, cJ, bg, bh, bi, bj, cK int32
	var cL, aF, cM, cN, cO, aG, cP, N, bk, ae, cQ, n, o, p, q, r int32
	var s, t, cR, cS, cT, cU, cV, cW, h, cX, cY, cZ int32
	var c0, c1, aH, O, bl, bm int64
	_, _, _, _ = b3, b5, cG, cI
	x = 0
	bn = m.G1
	if bn == 2 {
		goto n
	}
	c = l0
	P = l1
	y = l2
	aH = l3
	O = l4
	Q = l5
	aI = x
	aJ = x
	H = x
	aK = x
	aL = x
o:
	bB = m.G1
	if bB == 2 {
		goto p
	}
	j = x
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	aO = aI
	u = aL
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	d = P
	aq = aO
	ar = aJ
	L = H
	e = aK
u:
	bO = m.G1
	aW = 0
	if base.B2i32(bO == aW)|base.B2i32(j == aW) != 0 {
		goto v
	}
	f = ar
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	U = aq
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	B = U
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	V = L
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	W = V
E:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
	as = W
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	a0 = as
I:
	a1 = a0
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	l = a1
L:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	C = B
P:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	a2 = f
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
	X = a2
T:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
	Y = C
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	bf = Y
X:
	E = d
	i = bf
	w = X
	F = l
	G = e
b:
	cy = m.G1
	if cy == 0 {
		goto Y
	}
	ac = c
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	ad = ac
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
	aE = w
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	bh = ad
af:
	bi = bh
	bj = aE
ag:
	cK = m.G1
	if cK == 0 {
		goto ah
	}
	aF = bi
ai:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 7) != 0 {
		goto aj
	}
ak:
	cO = m.G1
	if cO == 0 {
		ae = i
		goto d
	}
	aG = i
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
	bk = aG
an:
	ae = bk
d:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 52
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+40))
	by = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bs
	P = bA
	y = bt
	aH = c0
	O = c1
	Q = bu
	aI = bv
	aJ = bw
	H = bx
	aK = by
	aL = bz
	goto o
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = u
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return 0
p:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	j = bH
	goto q
r:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	aO = aM
	u = aN
	goto s
t:
	if P != 0 {
		v = P
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aP != 0 {
		v = aP
		goto h
	}
	z = 0
	A = H
	k = -1
e:
	K = 1
	al = base.B2i32(K < k)
	if K < k {
		T = z
		am = K
		an = al
		ao = A
		ap = k
		goto i
	}
	if k != 0 {
		E = z
		i = K
		w = al
		F = A
		G = k
		goto b
	}
	T = z
	am = K
	an = al
	ao = A
	ap = k
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	d = T
	aq = am
	ar = an
	L = ao
	e = ap
	goto u
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = aQ - 1
	if aQ <= 0 {
		z = v
		A = H
		k = af
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = bL + af<<4
	aR = H
	I = af
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aS == 0 {
		aU = aR
		goto j
	}
	R = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(R+aS))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v+R))))
	if ah == ai {
		goto ar
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[29]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[29]))))
	if aT != bM {
		aU = aT
		goto j
	}
as:
	R = R + 1
	goto aq
at:
	z = v
	A = ak
	k = -1
	goto e
j:
	if I != 0 {
		ak = aU
		goto k
	}
	J = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[30]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v+J))))
	if S == aj {
		goto av
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[29]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[29]))))
	if aV != bN {
		ak = aV
		goto k
	}
aw:
	J = J + 1
	goto au
ar:
	if ah != 0 {
		goto as
	}
	z = v
	A = ai
	k = I
	goto e
k:
	if 0 < I {
		ag = ag - 16
		aR = ak
		I = I - 1
		goto ap
	}
	goto at
av:
	if S != 0 {
		goto aw
	}
	T = v
	am = J
	an = S
	ao = aj
	ap = 0
	goto i
v:
	m.StepsLeft = b - 1
	bP = Fn2215(m, 25311900, u)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = c
		o = d
		p = aq
		q = ar
		r = L
		s = e
		t = 0
		goto a
	}
	f = bP
	goto w
x:
	if f != 0 {
		U = u + 12
		goto y
	}
	E = d
	i = 7
	w = f
	F = L
	G = e
	goto b
z:
	aX = 0
	m.StepsLeft = b - 1
	bT = Fn2241(m, c, f, -1, 128, aX, U, aX)
	a = m.M
	b = m.StepsLeft
	aY = 1
	bU = m.G1
	if bU == aY {
		n = c
		o = d
		p = U
		q = f
		r = L
		s = e
		t = aY
		goto a
	}
	B = bT
	goto A
B:
	bW = *(*int32)(unsafe.Add(a, _consts[24]))
	V = base.B2i32(bW == 0)
	goto C
D:
	if V != 0 {
		a1 = V
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, _consts[25]))
	W = bY
	goto E
F:
	m.StepsLeft = b - 1
	b0 = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		n = c
		o = d
		p = B
		q = f
		r = W
		s = e
		t = 2
		goto a
	}
	as = b0
	goto G
H:
	b3 = 28479688
	b4 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b4 - as
	b5 = 28479724
	b6 = *(*int32)(unsafe.Add(a, _consts[27]))
	aZ = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aZ
	a0 = aZ
	goto I
K:
	b8 = *(*int32)(unsafe.Add(a, _consts[28]))
	l = b8
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = c
		o = d
		p = B
		q = f
		r = l
		s = e
		t = 3
		goto a
	}
	goto N
O:
	if B != 0 {
		E = d
		i = B
		w = f
		F = l
		G = e
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(e)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cd = cc | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(u)+12))
	C = ce
	goto P
Q:
	m.StepsLeft = b - 1
	cg = Fn2242(m, C)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = c
		o = d
		p = C
		q = f
		r = l
		s = e
		t = 4
		goto a
	}
	a2 = cg
	goto R
S:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	a3 = cj & 247
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(a3)
	X = a3
	goto T
U:
	m.StepsLeft = b - 1
	cl = Fn2248(m, C)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		n = c
		o = d
		p = C
		q = X
		r = l
		s = e
		t = 5
		goto a
	}
	Y = cl
	goto V
W:
	if Y != 0 {
		E = d
		i = Y
		w = X
		F = l
		G = e
		goto b
	}
	a4 = 0
	if d == a4 {
		goto ax
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a5 <= 0 {
		goto ay
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = a5 - 1
	D = a6
	au = at + a6<<4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a7 == 0 {
		goto l
	}
	av = a7
	aw = d
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax == a8 {
		goto aB
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[29]))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[29]))))
	if cp != cq {
		goto l
	}
aC:
	ba = 1
	av = av + ba
	aw = aw + ba
	goto aA
f:
	if ab != 0 {
		aG = ab
		goto al
	}
	bf = 1
	goto X
c:
	ab = aa
	goto f
g:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(aA+az<<4)+4))
	if aC == aB {
		aa = aB
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(bd)))
	aD = *(*int32)(unsafe.Add(a, uint32(cu)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cv != 27709128 {
		aa = aB
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	if cx != 0 {
		goto aD
	}
	be = aD
aE:
	ab = be
	goto f
ax:
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = a4
	aA = co
	goto g
ay:
	ab = 0
	goto f
aF:
	aa = bc
	goto c
l:
	if D != 0 {
		goto m
	}
	Z = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[30]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Z+d))))
	if ay == bb {
		goto aH
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[29]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[29]))))
	if cr != cs {
		goto m
	}
aI:
	Z = Z + 1
	goto aG
aB:
	if ax != 0 {
		goto aC
	}
	a9 = 0
	if D < a9 {
		aa = a9
		goto c
	}
	az = D
	aA = at
	goto g
m:
	bc = 0
	if bc < D {
		D = D - 1
		au = au - 16
		goto az
	}
	goto aF
aH:
	if ay != 0 {
		goto aI
	}
	az = 0
	aA = at
	goto g
aD:
	be = 0
	goto aE
Y:
	if y == 0 {
		ae = i
		goto d
	}
	if Q&1 == 0 {
		ae = i
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = base.B2i32(cz == 0)
	goto Z
aa:
	if ac != 0 {
		bi = ac
		bj = w
		goto ag
	}
	cB = *(*int32)(unsafe.Add(a, _consts[25]))
	ad = cB
	goto ab
ac:
	m.StepsLeft = b - 1
	cD = m.T0[ad].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = ad
		o = E
		p = i
		q = w
		r = F
		s = G
		t = 6
		goto a
	}
	aE = cD
	goto ad
ae:
	cG = 28479688
	cH = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = cH - aE
	cI = 28479724
	cJ = *(*int32)(unsafe.Add(a, _consts[27]))
	bg = cJ - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = bg
	bh = bg
	goto af
ah:
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
	aF = cL
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		n = aF
		o = E
		p = i
		q = bj
		r = F
		s = G
		t = 7
		goto a
	}
	goto ak
am:
	N = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = Q
	bl = *(*int64)(unsafe.Add(a, _consts[31]))
	if bl < O {
		goto aJ
	}
	bm = bl
aK:
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = bm
	bk = 0
	goto an
aJ:
	bm = O
	goto aK
ao:
	m.G0 = u + 16
	m.StepsLeft = b
	return ae
}
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c2, c3, c4, c5, c6, G, c7, c8, c9, da, db, dc, c, T, I int32
	var bB, bC, bD, dd, de, df, dg, dh, di, dj, f, dk, dl, bE, dm, U int32
	var w, dn, bF, V, J, do, W, dp, bG, dq, dr, ax, ds, bH, bI, ay int32
	var dt, du, X, dv, dw, az, dx, dy, dz, Y, aA, dA, dB, Z, bJ, bK int32
	var bL, aB, aC, aD, bM, dC, aa, x, dD, bN, dE, d, aE, aF, aG, ab int32
	var bO, bP, aH, aI, aJ, bQ, y, aK, bR, aL, bS, aM, dF, aN, aO, q int32
	var aP, dG, bT, bU, bV, bW, bX, bY, dH, z, aQ, bZ, aR, b0, aS, dI int32
	var aT, aU, r, aV, dJ, b1, b2, b3, b4, dK, dL, b5, b6, ac, aW, aX int32
	var A, aY, b7, aZ, b8, a0, dM, a1, a2, s, a3, dN, b9, ca, cb, cc int32
	var dO, ad, cd, a4, K, dP, dQ, ae, af, dR, a5, dS, dT, ce, dU, cf int32
	var cg, ch, a6, ag, dV, dW, ah, dX, ci, dY, dZ, B, d0, cj, n, ai int32
	var d1, d2, ck, cl, L, cm, d3, cn, a7, d4, d5, a8, aj, ak, d6, d7 int32
	var al, d8, d9, ea, l, o, a9, C, eb, ec, ed, N, ee, co, ef, eg int32
	var eh, O, ei, cp, ej, ek, el, am, em, en, eo, e, ba, bb, bc, an int32
	var cq, cr, bd, be, bf, cs, D, bg, ct, bh, cu, bi, ep, bj, bk, t int32
	var bl, eq, cv, cw, cx, cy, cz, cA, er, E, bm, cB, bn, cC, bo, es int32
	var bp, bq, u, br, et, cD, cE, cF, cG, eu, ev, cH, cI, ao, bs, bt int32
	var F, bu, cJ, bv, cK, bw, ew, bx, by, v, bz, ex, cL, cM, cN, cO int32
	var ey, ap, cP, aq, ez, eA, eB, ar, eC, eD, as, eE, eF, eG, cQ, eH int32
	var P, at, eI, eJ, au, eK, eL, eM, av, eN, cR, aw, eO, cS, eP, eQ int32
	var eR, cT, Q, eS, cU, R, eT, eU, eV, bA, eW, cV, p, eX, g, h int32
	var i, j, k, eY, eZ, e0, e1, e2, e3, H, e4, e5, e6 int32
	var cW, cX, cY, cZ, c0, c1, e7 int64
	S = 0
	c2 = m.G1
	if c2 == 2 {
		goto k
	}
	c = l0
	T = l1
	I = l2
	bB = S
	bC = S
	bD = S
l:
	dd = m.G1
	if dd == 2 {
		goto m
	}
	f = S
n:
	dk = m.G1
	if dk == 0 {
		goto o
	}
	U = bB
	w = bD
p:
	dn = m.G1
	if dn == 0 {
		goto q
	}
	V = U
	J = bC
r:
	do = m.G1
	if do == 0 {
		goto s
	}
	W = V
t:
	dp = m.G1
	bG = 0
	if base.B2i32(dp == bG)|base.B2i32(f == bG) != 0 {
		goto u
	}
	ax = J
v:
	ds = m.G1
	if ax != 0 {
		goto w
	}
	bH = 1
x:
	if bH == 0 {
		p = W
		goto b
	}
	bI = W
	ay = ax
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	X = bI
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	az = X
C:
	dx = m.G1
	if dx == 0 {
		goto D
	}
	aa = az
	x = ay
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	a4 = T
	K = aa
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	ae = a4
	af = I
I:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	ce = ae
K:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	cg = K
M:
	ch = ce
	a6 = af
	ag = cg
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
	ah = ch
P:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	B = ag
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	n = ah
	ai = a6
T:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	a7 = ai
V:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
X:
	a8 = n
	aj = a7
	ak = x
d:
	d6 = m.G1
	if d6 == 0 {
		goto Y
	}
	al = a8
Z:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
ab:
	ea = m.G1
	if ea == 0 {
		Q = B
		goto e
	}
	l = al
	o = aj
	a9 = B
	C = ak
ac:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	N = a9
ae:
	ee = m.G1
	if N != 0 {
		goto af
	}
	co = 1
ag:
	if co == 0 {
		p = N
		goto b
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	O = N
ai:
	ei = m.G1
	if O != 0 {
		goto aj
	}
	cp = 1
ak:
	if cp == 0 {
		p = O
		goto b
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	am = O
am:
	em = m.G1
	if em == 0 {
		goto an
	}
	aq = am
ao:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
	ar = aq
aq:
	eC = m.G1
	if eC == 0 {
		goto ar
	}
	as = ar
as:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	eG = m.G1
	if eG == 0 {
		goto av
	}
	P = as
	at = C
aw:
	eI = m.G1
	if eI == 0 {
		goto ax
	}
	au = P
ay:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
	av = au
aA:
	eN = m.G1
	if av != 0 {
		goto aB
	}
	cR = 1
aC:
	if cR == 0 {
		p = av
		goto b
	}
	aw = av
aD:
	eO = m.G1
	if o != 0 {
		goto aE
	}
	cS = 1
aF:
	if cS == 0 {
		R = aw
		goto c
	}
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 11) != 0 {
		goto aG
	}
	cT = aw
aH:
	Q = cT
e:
	eS = m.G1
	if Q != 0 {
		goto aI
	}
	cU = 1
aJ:
	if cU == 0 {
		p = Q
		goto b
	}
	R = Q
c:
	eT = m.G1
	if eT == 0 {
		goto aK
	}
aL:
	bA = R
f:
	eW = m.G1
	if eW != 0 {
		goto aM
	}
	cV = 0
aN:
	p = cV
b:
	eX = m.G1
	if eX == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 24
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	da = *(*int32)(unsafe.Add(a, uint32(G)+16))
	db = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = c7
	T = dc
	I = c8
	bB = c9
	bC = da
	bD = db
	goto l
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = k
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = w
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 24
	m.StepsLeft = b
	return 0
m:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	f = dj
	goto n
o:
	dl = m.G0
	bE = dl - 16
	m.G0 = bE
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = dm
	w = bE
	goto p
q:
	if U != 0 {
		p = U
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, _consts[32]))
	V = base.B2i32(bF == 0)
	J = bF
	goto r
s:
	if V != 0 {
		bI = V
		ay = J
		goto y
	}
	W = 10
	goto t
u:
	m.StepsLeft = b - 1
	dq = m.T0[J].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		g = T
		h = I
		i = W
		j = J
		k = 0
		goto a
	}
	ax = dq
	goto v
w:
	bH = ds
	goto x
z:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	X = base.B2i32(uint32(du) < 3)
	goto A
B:
	if X != 0 {
		bA = X
		goto f
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	az = base.B2i32(dw == 0)
	goto C
D:
	if az != 0 {
		bM = ay
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+228))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if aA < 0 {
		goto aP
	}
	Z = aA
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bJ == 0 {
		goto aR
	}
	bK = bJ
	cZ = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = cZ + 100
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	if bL != 0 {
		bK = bL
		cZ = c0
		goto aS
	}
	c1 = c0
aT:
	if Z == 0 {
		goto h
	}
	e7 = base.I64_div_s(c1, base.I64_extend_i32_s(Z))
	if 24 < base.I32_wrap_i64(e7) {
		bM = Z
		goto g
	}
h:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aB == 0 {
		R = aB
		goto c
	}
	aC = aB
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+48))
	if aD != 0 {
		aC = aD
		goto aU
	}
	R = aD
	goto c
g:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aa = base.B2i32(dC == 0)
	x = bM
	goto E
aP:
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	cW = base.I64_div_s(0-base.I64_extend_i32_s(aA)<<10, base.I64_extend_i32_s(dA+dB))
	cX = 1000000000
	if cW < cX {
		goto aV
	}
	cY = cX
aW:
	Z = base.I32_wrap_i64(cY)
	goto aQ
aV:
	cY = cW
	goto aW
aR:
	c1 = 0
	goto aT
F:
	if aa != 0 {
		l = T
		o = I
		a9 = aa
		C = x
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(c)+228))
	dE = m.G0
	d = dE - 176
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aE != 0 {
		goto aX
	}
	b5 = 0
	base.MemoryFill(m, d, b5, int32(128))
	b6 = b5
aY:
	ac = b6
	aW = 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+aW<<2)))
	if aX == 0 {
		ad = ac
		goto i
	}
	if ac == 0 {
		goto a0
	}
	aY = ac
	aZ = d + 128
	a0 = aX
	A = aY
	b7 = aZ
	b8 = a0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(A)+24))
	a2 = b7
	a3 = b8
	a1 = a2
	s = a3
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(dM) < uint32(dN) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = s
	ca = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ca != 0 {
		a2 = s
		a3 = ca
		a1 = a2
		s = a3
		goto a2
	}
	cb = A
	cc = s
a4:
	*(*int32)(unsafe.Add(a, uint32(cc)+16)) = cb
	dO = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ad = dO
i:
	cd = aW + 1
	if cd != 32 {
		ac = ad
		aW = cd
		goto aZ
	}
	m.G0 = d + 176
	a4 = bN
	K = ad
	goto G
aX:
	aF = aE
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = aG
	if aG != 0 {
		aF = aG
		goto a5
	}
	base.MemoryFill(m, d, int32(0), int32(128))
	ab = aE
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bP
	aH = ab
	aI = bP
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = d + aI<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bQ == 0 {
		goto a8
	}
	aK = bQ
	aL = d + 128
	aM = aH
	y = aK
	bR = aL
	bS = aM
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)+24))
	aO = bR
	aP = bS
	aN = aO
	q = aP
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(dF) < uint32(dG) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = q
	bU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bU != 0 {
		aO = q
		aP = bU
		aN = aO
		q = aP
		goto ba
	}
	bV = y
	bW = q
bc:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = bV
	bX = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	bY = aI + 1
	if bY != 31 {
		aH = bX
		aI = bY
		goto a7
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aQ = dH
	aR = d + 128
	aS = bX
	z = aQ
	bZ = aR
	b0 = aS
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(z)+24))
	aU = bZ
	aV = b0
	aT = aU
	r = aV
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(dI) < uint32(dJ) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = r
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if b2 != 0 {
		aU = r
		aV = b2
		aT = aU
		r = aV
		goto be
	}
	b3 = z
	b4 = r
bg:
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = b3
	dK = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = dK
bh:
	if bO != 0 {
		ab = bO
		goto a6
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = dL
	goto aY
a8:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aH
	goto bh
bb:
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = y
	bT = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bT != 0 {
		aK = bT
		aL = y
		aM = q
		y = aK
		bR = aL
		bS = aM
		goto a9
	}
	bV = q
	bW = y
	goto bc
bf:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = z
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b1 != 0 {
		aQ = b1
		aR = z
		aS = r
		z = aQ
		bZ = aR
		b0 = aS
		goto bd
	}
	b3 = r
	b4 = z
	goto bg
a0:
	ad = aX
	goto i
a3:
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = A
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if b9 != 0 {
		aY = b9
		aZ = A
		a0 = s
		A = aY
		b7 = aZ
		b8 = a0
		goto a1
	}
	cb = s
	cc = A
	goto a4
H:
	if K != 0 {
		ch = a4
		a6 = I
		ag = K
		goto N
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	ae = w + 12
	af = dQ
	goto I
J:
	a5 = 1
	m.StepsLeft = b - 1
	dS = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, a5, ae, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == a5 {
		g = ae
		h = af
		i = K
		j = x
		k = a5
		goto a
	}
	ce = dS
	goto K
L:
	cf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = 0
	cg = cf
	goto M
O:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = dW
	goto P
Q:
	ci = 1
	m.StepsLeft = b - 1
	dY = Fn2298(m, c, ag, ah, ci)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == ci {
		g = ah
		h = a6
		i = ag
		j = x
		k = 2
		goto a
	}
	B = dY
	goto R
S:
	cj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	n = cj
	ai = base.B2i32(cj == 0)
	goto T
U:
	if ai != 0 {
		a8 = n
		aj = ai
		ak = x
		goto d
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	ck = 0
	cl = base.B2i32(d2&32 == ck)
	if cl != ck {
		a7 = cl
		goto V
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+144))
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cm
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+128))
	cn = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(L)+128)) = cn
	a8 = cn
	aj = L
	ak = cm
	goto d
W:
	m.StepsLeft = b - 1
	Fn2247(m, n)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = n
		h = a7
		i = B
		j = x
		k = 3
		goto a
	}
	goto X
Y:
	if B != 0 {
		Q = B
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	al = d7
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2299(m, al)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = al
		h = aj
		i = B
		j = ak
		k = 4
		goto a
	}
	goto ab
ad:
	m.StepsLeft = b - 1
	ec = Fn2300(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		g = l
		h = o
		i = a9
		j = C
		k = 5
		goto a
	}
	N = ec
	goto ae
af:
	co = ee
	goto ag
ah:
	m.StepsLeft = b - 1
	eg = Fn2301(m, c, l)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = l
		h = o
		i = N
		j = C
		k = 6
		goto a
	}
	O = eg
	goto ai
aj:
	cp = ei
	goto ak
al:
	m.StepsLeft = b - 1
	ek = Fn2302(m, c, 0)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = l
		h = o
		i = O
		j = C
		k = 7
		goto a
	}
	am = ek
	goto am
an:
	if am != 0 {
		p = am
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+228))
	eo = m.G0
	e = eo - 176
	m.G0 = e
	ba = *(*int32)(unsafe.Add(a, uint32(en)))
	if ba != 0 {
		goto bi
	}
	cH = 0
	base.MemoryFill(m, e, cH, int32(128))
	cI = cH
bj:
	ao = cI
	bs = 1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+bs<<2)))
	if bt == 0 {
		ap = ao
		goto j
	}
	if ao == 0 {
		goto bl
	}
	bu = ao
	bv = e + 128
	bw = bt
	F = bu
	cJ = bv
	cK = bw
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(F)+24))
	by = cJ
	bz = cK
	bx = by
	v = bz
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(ew) < uint32(ex) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = v
	cM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cM != 0 {
		by = v
		bz = cM
		bx = by
		v = bz
		goto bn
	}
	cN = F
	cO = v
bp:
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = cN
	ey = *(*int32)(unsafe.Add(a, uint32(e)+144))
	ap = ey
j:
	cP = bs + 1
	if cP != 32 {
		ao = ap
		bs = cP
		goto bk
	}
	m.G0 = e + 176
	aq = ap
	goto ao
bi:
	bb = ba
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = bc
	if bc != 0 {
		bb = bc
		goto bq
	}
	base.MemoryFill(m, e, int32(0), int32(128))
	an = ba
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)+16))
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = cr
	bd = an
	be = cr
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = e + be<<2
	cs = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cs == 0 {
		goto bt
	}
	bg = cs
	bh = e + 128
	bi = bd
	D = bg
	ct = bh
	cu = bi
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D)+24))
	bk = ct
	bl = cu
	bj = bk
	t = bl
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uint32(ep) < uint32(eq) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = t
	cw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cw != 0 {
		bk = t
		bl = cw
		bj = bk
		t = bl
		goto bv
	}
	cx = D
	cy = t
bx:
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = cx
	cz = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	cA = be + 1
	if cA != 31 {
		bd = cz
		be = cA
		goto bs
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+124))
	bm = er
	bn = e + 128
	bo = cz
	E = bm
	cB = bn
	cC = bo
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)+24))
	bq = cB
	br = cC
	bp = bq
	u = br
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(es) < uint32(et) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = u
	cE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cE != 0 {
		bq = u
		br = cE
		bp = bq
		u = br
		goto bz
	}
	cF = E
	cG = u
bB:
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = cF
	eu = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = eu
bC:
	if cq != 0 {
		an = cq
		goto br
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = ev
	goto bj
bt:
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	goto bC
bw:
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = D
	cv = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cv != 0 {
		bg = cv
		bh = D
		bi = t
		D = bg
		ct = bh
		cu = bi
		goto bu
	}
	cx = t
	cy = D
	goto bx
bA:
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = E
	cD = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cD != 0 {
		bm = cD
		bn = E
		bo = u
		E = bm
		cB = bn
		cC = bo
		goto by
	}
	cF = u
	cG = E
	goto bB
bl:
	ap = bt
	goto j
bo:
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = F
	cL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cL != 0 {
		bu = cL
		bv = F
		bw = v
		F = bu
		cJ = bv
		cK = bw
		goto bm
	}
	cN = v
	cO = F
	goto bp
ap:
	m.StepsLeft = b - 1
	eA = Fn2303(m, c, aq)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = l
		h = o
		i = aq
		j = C
		k = 8
		goto a
	}
	ar = eA
	goto aq
ar:
	if ar != 0 {
		p = ar
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+228))
	as = eD
	goto as
at:
	m.StepsLeft = b - 1
	Fn2299(m, as)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		g = l
		h = o
		i = as
		j = C
		k = 9
		goto a
	}
	goto au
av:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = cQ
	at = base.B2i32(uint32(cQ) <= uint32(eH))
	goto aw
ax:
	if at != 0 {
		aw = P
		goto aD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	au = P - base.B2i32(eJ == P)
	goto ay
az:
	m.StepsLeft = b - 1
	eL = Fn2304(m, c, au)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		g = l
		h = o
		i = au
		j = at
		k = 10
		goto a
	}
	av = eL
	goto aA
aB:
	cR = eN
	goto aC
aE:
	cS = eO
	goto aF
aG:
	m.StepsLeft = b - 1
	eQ = Fn2289(m, c, l)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		g = l
		h = o
		i = aw
		j = at
		k = 11
		goto a
	}
	cT = eQ
	goto aH
aI:
	cU = eS
	goto aJ
aK:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if eU != 0 {
		bA = R
		goto f
	}
	eV = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(eV)
	goto aL
aM:
	cV = bA
	goto aN
aO:
	m.G0 = w + 16
	m.StepsLeft = b
	return p
}
func Fn2682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var d, Z, aa, G, aE, aF, H, aG, aH, bN, bO, bP, bQ, bR, bS, bT int32
	var p, bU, bV, aI, bW, bX, aJ, bY, I, aK, aL, ab, aM, aN, aO, J int32
	var aP, aQ, aR, bZ, b0, aS, aT, aU, ac, aV, aW, aX, aY, aZ, a0, a1 int32
	var K, b1, b2, ad, q, ae, af, a2, b3, a3, ag, ah, a4, ai, aj, ak int32
	var a5, L, al, N, g, O, r, s, a6, b4, am, P, an, ao, ap, aq int32
	var ar, b5, a7, a8, b6, b7, b8, b9, ca, Q, cb, cc, cd, ce, as, at int32
	var t, a9, cf, cg, ch, ci, cj, ck, cl, ba, cm, cn, au, av, co, bb int32
	var cp, cq, bc, cr, cs, ct, cu, cv, cw, cx, R, cy, cz, cA, bd, cB int32
	var aw, cC, c, be, S, cD, cE, bf, ax, cF, cG, bg, cH, T, cI, cJ int32
	var U, bh, ay, cK, bi, bj, cL, V, j, k, u, cM, cN, v, cO, bk int32
	var cP, cQ, cR, az, cS, h, cT, cU, cV, cW, cX, cY, cZ, bl, aA, c0 int32
	var c1, bm, w, W, c2, X, bn, bo, bp, c3, bq, o, c4, br, bs, c5 int32
	var c6, c7, c8, Y, bt, c9, bu, da, aB, aC, aD, bv, db, dc, dd, bw int32
	var i, de, x, y, z, A, B, C, D, df, dg, dh, di, dj, dk, f int32
	var dl, dm, dn int32
	var do, E, l, dp, bx, by, F int64
	n = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	d = l0
	Z = l1
	aa = l2
	G = l3
	aE = n
	aF = n
	H = n
	E = 0
	aG = n
	aH = n
j:
	bN = m.G1
	if bN == 2 {
		goto k
	}
	p = n
l:
	bU = m.G1
	if bU == 0 {
		goto m
	}
	L = Z
	al = aa
	N = aE
	g = aF
	O = H
	r = aG
	s = aH
	a6 = n
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	aq = L
	ar = al
p:
	b5 = m.G1
	a7 = 0
	if base.B2i32(b5 == a7)|base.B2i32(p == a7) != 0 {
		goto q
	}
	aw = d
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	c = aw
	be = aq
	S = ar
t:
	cD = m.G1
	if cD == 0 {
		goto u
	}
	ax = be
v:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	T = S
x:
	cI = m.G1
	if cI == 0 {
		goto y
	}
	V = ax
	j = T
	k = N
	u = O
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	v = V
	l = E
B:
	cO = m.G1
	if v != 0 {
		goto C
	}
	bk = 1
D:
	if bk != 0 {
		goto E
	}
	h = v
F:
	cT = m.G1
	if cT == 0 {
		goto G
	}
H:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	bl = h
J:
	aA = bl
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	bm = k
M:
	w = aA
	W = bm
e:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	bn = W
O:
	bo = w
	bp = bn
	by = l
P:
	c3 = m.G1
	if c3 == 0 {
		goto Q
	}
	aB = c
	aC = bo
	aD = g
	bv = u
R:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(p == 4) != 0 {
		goto S
	}
	bw = j
T:
	i = bw
a:
	de = m.G1
	if de == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 44
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	do = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bE
	Z = bM
	aa = bF
	G = bG
	aE = bH
	aF = bI
	H = bJ
	E = do
	aG = bK
	aH = bL
	goto j
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = D
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 44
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
	p = bT
	goto l
m:
	bV = m.G0
	aI = bV - 16
	m.G0 = aI
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+Z<<4)))
	m.StepsLeft = b - 1
	aJ = Fn2417(m, d, aa, bX)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	I = *(*int32)(unsafe.Add(a, uint32(bY)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aK == 0 {
		goto V
	}
	aL = aK
	ab = I + 1
	aM = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = (aM + aL&223) * -1640531535
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aO != 0 {
		aL = aO
		ab = ab + 1
		aM = aN
		goto W
	}
	J = aN
X:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+424))
	aQ = 0
	aR = base.B2i32(aP == aQ)
	if aR == aQ {
		goto Y
	}
	aU = d + 416
	ac = aR
	aV = d + 420
Z:
	aW = 28480084
	aX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aX == 0 {
		ai = ac
		aj = H
		ak = aW
		goto c
	}
	aY = ac
	aZ = aV
	a0 = H
	a1 = aX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if J != b1 {
		ag = aY
		ah = a0
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ad = b2
	q = I
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ae == af {
		goto ac
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[29]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[29]))))
	if a2 != b3 {
		ag = q
		ah = a2
		goto f
	}
ad:
	a3 = 1
	ad = ad + a3
	q = q + a3
	goto ab
V:
	J = 0
	goto X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+412))
	b0 = base.I32_rem_u_s(J, bZ)
	aS = b0 << 3
	aT = aS + aP
	aU = aT
	ac = aS
	aV = aT + 4
	goto Z
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	L = base.B2i32(a5 == 0)
	al = ai
	N = J
	g = a5
	O = aj
	r = aI
	s = aJ
	a6 = I
	goto n
ae:
	ai = ag
	aj = ah
	ak = aW
	goto c
f:
	a4 = a1 - 1
	if a4 != 0 {
		aY = ag
		aZ = K
		a0 = ah
		a1 = a4
		goto aa
	}
	goto ae
ac:
	if ae != 0 {
		goto ad
	}
	ai = q
	aj = af
	ak = K
	goto c
o:
	if L != 0 {
		ao = L
		ap = al
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if P == 0 {
		ao = am
		ap = P
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if an != 0 {
		c = d
		be = an
		S = P
		goto t
	}
	ao = an
	ap = P
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	aq = ao
	ar = ap
	goto p
q:
	a8 = 0
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	as = d
	at = 25206415
	t = r
	a9 = a8
ag:
	cf = m.G1
	if cf == 2 {
		goto ah
	}
	ba = a8
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	av = a9
ak:
	co = m.G1
	bb = 0
	if base.B2i32(co == bb)|base.B2i32(ba == bb) != 0 {
		goto al
	}
	bc = t
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cB = m.G1
	if cB == 1 {
		x = d
		y = aq
		z = ar
		A = N
		B = g
		C = O
		F = E
		D = 0
		goto b
	}
	aw = bd
	goto r
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	as = cb
	at = cc
	t = cd
	a9 = ce
	goto ag
ao:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	bd = 0
	goto h
ah:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ba = cl
	goto ai
aj:
	cn = m.G0
	au = cn - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = t
	av = au
	goto ak
al:
	m.StepsLeft = b - 1
	cp = Fn2272(m, as, at, t)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ao
	}
	bc = cp
	goto am
an:
	m.G0 = av + 16
	bd = bc
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	i = 1
	goto a
u:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bf = cE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	ax = bf
	goto v
w:
	m.StepsLeft = b - 1
	cG = Fn2421(m, c, s, g, S, G)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cH = m.G1
	if cH == bg {
		x = c
		y = ax
		z = S
		A = N
		B = g
		C = O
		F = E
		D = bg
		goto b
	}
	T = cG
	goto x
y:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cJ - 1
	if T != 0 {
		i = T
		goto a
	}
	U = 0
	bh = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if bh == U {
		i = U
		goto a
	}
	ay = bh
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cK == c {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if bi != 0 {
		ay = bi
		goto ap
	}
	i = U
	goto a
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+408))
	cL = base.I32_rem_s(bj, int32(5))
	V = cL
	j = U
	k = bj
	u = s + 52
	goto z
A:
	if V != 0 {
		bo = V
		bp = k
		by = E
		goto P
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+432))
	v = cN
	l = base.I64_extend_i32_s(k)<<2 + 20
	goto B
C:
	bk = cO
	goto D
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(p == 2) != 0 {
		goto ar
	}
	az = v
as:
	cS = m.G1
	if cS == 0 {
		aA = az
		goto K
	}
	h = az
	goto F
ar:
	m.StepsLeft = b - 1
	cQ = Fn2210(m, c, l)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		x = c
		y = v
		z = j
		A = k
		B = g
		C = u
		F = l
		D = 2
		goto b
	}
	az = cQ
	goto as
G:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cU) <= uint32(h) {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(cV) <= uint32(h) {
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if uint32(h) < uint32(cW) {
		goto d
	}
	dp = int64(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	if uint64(l) <= uint64(dp) {
		w = h
		W = k
		goto e
	}
d:
	goto H
at:
	if 129 <= uint64(l) {
		goto d
	}
	w = h
	W = k
	goto e
I:
	m.StepsLeft = b - 1
	cY = Fn2211(m, c, h, l)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		x = c
		y = h
		z = j
		A = k
		B = g
		C = u
		F = l
		D = 3
		goto b
	}
	bl = cY
	goto J
L:
	if aA != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(c)+408))
		bm = c1
		goto M
	}
	i = 7
	goto a
N:
	X = W<<2 + w
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(X))) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = w
	bn = X
	goto O
Q:
	bq = u
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c4 != c {
		bq = o + 24
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+408))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = br + bs
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c5 + bs
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	*(*int32)(unsafe.Add(a, uint32(c6+br<<2))) = o
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+532))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Y = c7 + c8
	if Y == 0 {
		i = j
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if c9 < 2 {
		i = j
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+80))
	if bu == 0 {
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = Y
	da = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = da
	aC = Y - 1
	aD = bu
	bv = Y
	goto R
S:
	m.StepsLeft = b - 1
	dc = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = aB
		y = aC
		z = j
		A = bp
		B = aD
		C = bv
		F = by
		D = 4
		goto b
	}
	bw = dc
	goto T
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return i
}
func Fn2751(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, bo, bp, bq, br, bs, e, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, g, aL, aM, aN, aO, aP, aQ, Q, aR, aS int32
	var aT, aU, R, S, T, bI, bJ, bK, bL, bM, bN, bO, k, bP, bQ, aV int32
	var bR, bS, aW, aX, G, bT, aY, bU, aZ, a0, bV, bW, bX, bY, bZ, a1 int32
	var A, b, H, I, U, B, au, av, aw, ax, b0, a2, a3, h, ay, V int32
	var a4, az, C, aA, aB, W, b1, X, b2, Y, Z, b3, a5, b4, b5, J int32
	var D, b6, aa, b7, b8, b9, ca, a6, E, ab, i, j, cb, a7, K, F int32
	var cc, a8, cd, ce, a9, cf, ac, cg, ba, aC, ch, ad, ae, ci, cj, ck int32
	var L, af, aD, l, cl, bb, ag, ah, bc, aE, N, n, O, cm, ai, cn int32
	var aj, ak, co, cp, cq, aF, bd, cr, cs, al, am, ct, cu, cv, P, aG int32
	var an, ao, o, ap, aq, ar, as, cw, aH, cx, be, at, cy, cz, cA, aI int32
	var cB, bf, bg, bh, bi, bj, bk, bl, bm, bn, cC, aJ, aK, cD, cE, p int32
	var cF, q, r, s, t, u, v, w, x, y, z, cG, cH, cI, cJ, cK int32
	var cL, f, cM, cN, cO int32
	d = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	g = l0
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	aQ = d
	Q = d
	aR = d
	aS = d
	aT = d
	aU = d
	R = d
	S = d
	T = d
f:
	bI = m.G1
	if bI == 2 {
		goto g
	}
	k = d
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	A = aL
	b = aM
	H = aN
	I = aO
	U = aP
	B = aQ
	au = aR
	av = aS
	aw = aT
	ax = aU
j:
	b0 = m.G1
	if b0 == 0 {
		goto k
	}
	a3 = H
	h = Q
l:
	ay = g
	V = A
	a4 = a3
	az = I
	C = U
	aA = R
	aB = S
	W = T
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = m.G1
	if b1 != 0 {
		goto n
	}
	X = base.B2i32(V <= h)
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	Y = ay
	Z = V
q:
	b3 = m.G1
	a5 = 0
	if base.B2i32(b3 == a5)|base.B2i32(k == a5) != 0 {
		goto r
	}
s:
	b5 = m.G1
	if b5 == 0 {
		p = Z
		goto b
	}
	J = Y
	D = Z
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	E = X
	ab = az
	i = aA
	j = aB
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	K = ab
	F = W
x:
	cc = m.G1
	a8 = 0
	if F&base.B2i32(cc == a8) == a8 {
		goto y
	}
	aC = K
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ad = J
	ae = D
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	ck = m.G1
	if ck == 0 {
		p = ae
		goto b
	}
	L = ad
	af = ae
	aD = aC
	l = F
c:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	aE = af
	N = E
	n = aD
	O = C
F:
	cm = m.G1
	if cm != 0 {
		goto G
	}
	ai = base.B2i32(aE == 0)
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	aj = L
	ak = ai
J:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
L:
	cq = m.G1
	if cq == 0 {
		p = ak
		goto b
	}
	aF = aj
	bd = ak
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	al = aF
	am = bd
O:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
Q:
	cv = m.G1
	if cv == 0 {
		p = am
		goto b
	}
	P = al
	aG = am
	an = N
	ao = n
	o = O
	ap = h
	aq = i
	ar = j
	as = l
d:
	cw = m.G1
	if cw != 0 {
		goto R
	}
	aH = base.B2i32(B < o)
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	at = aH
U:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
W:
	cA = m.G1
	if cA == 0 {
		p = at
		goto b
	}
	aI = at
X:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	bf = P
	bg = aI
	bh = an
	bi = ao
	bj = o
	bk = ap
	bl = aq
	bm = ar
	bn = as
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	aJ = bf
	aK = bg
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 6) != 0 {
		goto ac
	}
ad:
	p = aK
b:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 60
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = bt
	aL = bH
	aM = bu
	aN = bv
	aO = bG
	aP = bw
	aQ = bx
	Q = by
	aR = bz
	aS = bA
	aT = bB
	aU = bC
	R = bD
	S = bE
	T = bF
	goto f
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = z
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 60
	m.StepsLeft = c
	return 0
g:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = bO
	goto h
i:
	bQ = m.G0
	aV = bQ - 96
	m.G0 = aV
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	G = aW + aX
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	aY = 8
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	aZ = 1
	a0 = (bT<<(uint(aY)%32) | bU - aZ) & 65535
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	a1 = bY | bZ<<(uint(aY)%32)
	A = a1
	b = aV
	H = a0
	I = base.B2i32(a1 == 0)
	U = a0 + bV + aZ
	B = bX
	au = bR
	av = bS
	aw = aW
	ax = aX
	goto j
k:
	if I != 0 {
		P = g
		aG = A
		an = H
		ao = I
		o = U
		ap = Q
		aq = R
		ar = S
		as = T
		goto d
	}
	a2 = base.B2i32(uint32(A) <= uint32(H))
	if uint32(A) <= uint32(H) {
		bf = g
		bg = A
		bh = a2
		bi = I
		bj = U
		bk = Q
		bl = R
		bm = S
		bn = T
		goto Z
	}
	a3 = a2
	h = B - 4
	goto l
n:
	X = a4
	goto o
p:
	if X != 0 {
		J = ay
		D = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76294
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25227700
	Y = b + 16
	Z = 11
	goto q
r:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, Y)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = Y
		r = Z
		s = X
		t = az
		u = C
		v = h
		w = aA
		x = aB
		y = W
		z = 0
		goto a
	}
	goto s
u:
	aa = D + aw
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	a6 = b9 | ca<<8
	E = a6
	ab = base.B2i32(3 < uint32(a6))
	i = b7
	j = b8
	goto v
w:
	if ab != 0 {
		L = J
		af = D
		aD = ab
		l = W
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	K = a7
	F = base.B2i32(a7 == 0)
	goto x
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 1) != 0 {
		goto af
	}
	ac = K
ag:
	cg = m.G1
	if ac != 0 {
		goto ah
	}
	ba = 1
ai:
	if ba == 0 {
		L = J
		af = D
		aD = ac
		l = F
		goto c
	}
	aC = ac
	goto z
af:
	m.StepsLeft = c - 1
	ce = m.T0[K].(func(*base.Module, int32) int32)(m, 422)
	a = m.M
	c = m.StepsLeft
	a9 = 1
	cf = m.G1
	if cf == a9 {
		q = J
		r = D
		s = E
		t = K
		u = C
		v = h
		w = i
		x = j
		y = F
		z = a9
		goto a
	}
	ac = ce
	goto ag
ah:
	ba = cg
	goto ai
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76303
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25227700
	ad = b + 32
	ae = 11
	goto B
C:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, ad)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		q = ad
		r = ae
		s = E
		t = aC
		u = C
		v = h
		w = i
		x = j
		y = F
		z = 2
		goto a
	}
	goto D
E:
	bb = E + C
	ag = af + E
	ah = j | i<<8
	bc = base.B2i32(uint32(ag+4) <= uint32(ah))
	if uint32(ag+4) <= uint32(ah) {
		ay = L
		V = ah
		a4 = bc
		az = ag
		C = bb
		aA = i
		aB = j
		W = l
		goto m
	}
	aE = ah
	N = bc
	n = ag
	O = bb
	goto F
G:
	ai = aE
	goto H
I:
	if ai != 0 {
		aF = L
		bd = ai
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 76311
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25227700
	aj = b - -64
	ak = 11
	goto J
K:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aj)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		q = aj
		r = ak
		s = N
		t = n
		u = O
		v = h
		w = i
		x = j
		y = l
		z = 3
		goto a
	}
	goto L
N:
	cs = base.B2i32(uint32(n) <= uint32(B))
	if uint32(n) <= uint32(B) {
		P = aF
		aG = cs
		an = N
		ao = n
		o = O
		ap = h
		aq = i
		ar = j
		as = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 76315
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25227700
	al = b + 48
	am = 11
	goto O
P:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, al)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		q = al
		r = am
		s = N
		t = n
		u = O
		v = h
		w = i
		x = j
		y = l
		z = 4
		goto a
	}
	goto Q
R:
	aH = aG
	goto S
T:
	if aH == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 76327
	*(*int32)(unsafe.Add(a, uint32(b))) = 25227700
	at = 11
	goto U
aj:
	be = av + ax + au<<1 + 8
	if be <= o {
		aI = be
		goto X
	}
	goto ak
V:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, b)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = P
		r = at
		s = an
		t = ao
		u = o
		v = ap
		w = aq
		x = ar
		y = as
		z = 5
		goto a
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = (o - aI) & 65535
	p = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 76289
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25227700
	aJ = b + 80
	aK = 11
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, aJ)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		q = aJ
		r = aK
		s = bh
		t = bi
		u = bj
		v = bk
		w = bl
		x = bm
		y = bn
		z = 6
		goto a
	}
	goto ad
ae:
	m.G0 = b + 96
	m.StepsLeft = c
	return p
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, aV, aW, aX, aY, aZ, j, a0, a1, a2, a3, a4, b, q, l, ad int32
	var K, a5, a6, a7, a8, a9, ba, bb, r, bc, s, bd, t, be, ae, bf int32
	var bg, L, bh, af, bi, ag, bj, ah, bk, ai, aj, g, f, ak, al, bl int32
	var h, u, bm, bn, bo, bp, bq, br, bs, bt, am, v, w, bu, bv, an int32
	var d, n, bw, bx, by, bz, bA, N, ao, ap, x, i, o, e, bB, bC int32
	var y, bD, z, bE, bF, aq, bG, O, bH, ar, bI, bJ, bK, bL, as, at int32
	var bM, au, bN, av, bO, P, bP, A, bQ, B, bR, bS, bT, Q, bU, aw int32
	var ax, bV, bW, bX, bY, bZ, b0, ay, az, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, aA, b9, ca, cb, cc, aB, cd, ce, cf, aC, aD, aE, aF, C, D int32
	var cg, aG, R, S, T, U, V, ch, ci, cj, ck, cl, cm, k, cn, co int32
	var cp int32
	var cq, aH, cr, aI, E, cs, aJ, F, W, aK, ct, X, cu, aL, aM, p int64
	var cv, aN, G, cw, aO, H, aP, Y, aQ, Z, aa, cx, aR, cy, ab, cz int64
	var aS, cA, aT, aU, I, ac int64
	J = 0
	aV = m.G1
	if aV == 2 {
		goto f
	}
	b = l0
	q = l1
	l = l2
	ad = J
	aH = 0
	K = J
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	r = J
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	s = ad
	E = aH
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	t = s
m:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(r == ae) != 0 {
		goto n
	}
	L = t
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	aJ = E
q:
	af = L
	F = aJ
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	ai = af
	aj = K
t:
	g = q
	f = l
	ak = ai
	W = F
	al = aj
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = m.G1
	if bl == 0 {
		goto v
	}
	x = g
	i = f
	o = ak
	p = W
	e = al
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	y = o
	G = p
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	z = y
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	O = z
C:
	bH = m.G1
	if bH == 0 {
		goto D
	}
	aO = G
E:
	ar = O
	H = aO
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	at = ar
	aQ = H
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	P = at
	aa = aQ
e:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	A = P
	ab = aa
K:
	bQ = m.G1
	if bQ == 0 {
		goto L
	}
	B = A
M:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(r == 2) != 0 {
		goto N
	}
	Q = B
O:
	bU = m.G1
	if Q != 0 {
		goto P
	}
	aw = 1
Q:
	if aw == 0 {
		goto a
	}
	ax = Q
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	aE = ax
	aU = ab
	aF = e
T:
	C = aE
	I = aU
	D = aF
c:
	cg = m.G1
	if cg == 0 {
		goto U
	}
a:
	m.StepsLeft = c
	return
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 28
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cq = *(*int64)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = a0
	q = a4
	l = a1
	ad = a2
	aH = cq
	K = a3
	goto g
d:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = V
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = U
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
	m.StepsLeft = c
	return
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = bb
	goto i
j:
	if q == 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = base.B2i32(uint64(aI+base.I64_extend_i32_u(l)+2) < uint64(cr))
	E = aI
	goto k
l:
	if s != 0 {
		af = s
		F = E
		goto r
	}
	t = l + 2
	goto m
n:
	m.StepsLeft = c - 1
	bf = Fn2874(m, b, t)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		R = q
		S = l
		T = t
		ac = E
		U = K
		V = 0
		goto d
	}
	L = bf
	goto o
p:
	if L != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aJ = cs
	goto q
s:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F + 1
	ag = base.I32_wrap_i64(F)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = ag + bj
	bk = 34
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bk)
	ai = ah
	aj = ag
	goto t
v:
	if 4 <= uint32(f) {
		goto V
	}
	v = 0
W:
	if uint32(f) <= uint32(v) {
		goto X
	}
	w = v
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g+w))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[33]))))
	if bv != 0 {
		goto Z
	}
	d = w
b:
	if uint32(d) < uint32(f) {
		goto aa
	}
	n = d
ab:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto ac
	}
	X = aK
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = 34
	*(*uint8)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(X)))) = uint8(by)
	goto a
aa:
	if d != 0 {
		goto ae
	}
	N = g
	ao = f
	aM = W
af:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	x = N
	i = ao
	o = ap - 34
	p = aM
	e = ap
	goto w
ag:
	d = h + 3
	goto b
ah:
	d = h + 1
	goto b
ai:
	d = h + 2
	goto b
V:
	h = 0
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = g + h
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[33]))))
	if bn == 0 {
		d = h
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[33]))))
	if bp == 0 {
		goto ah
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[33]))))
	if br == 0 {
		goto ai
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[33]))))
	if bt == 0 {
		goto ag
	}
	am = h + 4
	if uint32(h+7) < uint32(f) {
		h = am
		goto aj
	}
	v = am
	goto W
X:
	d = v
	goto b
Z:
	an = w + 1
	if f != an {
		w = an
		goto Y
	}
	n = f
	goto ab
ac:
	if n != 0 {
		goto ak
	}
al:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+16))
	X = ct + base.I64_extend_i32_u(n)
	goto ad
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bw+base.I32_wrap_i64(aK), g, n)
	goto al
ae:
	if d != 0 {
		goto am
	}
an:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aL = cu + base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	N = g + d
	ao = f - d
	aM = aL
	goto af
am:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bz+bA, g, d)
	goto an
x:
	switch o {
	case 0:
		goto ao
	case 1, 2, 3, 4:
		P = o
		aa = p
		goto e
	case 5:
		at = o
		aQ = p
		goto H
	default:
	}
	bC = base.B2i32(e != 92)
	if e != 92 {
		P = bC
		aa = p
		goto e
	}
ao:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	y = base.B2i32(uint64(aN+base.I64_extend_i32_u(i)+3) <= uint64(cv))
	G = aN
	goto y
z:
	if y != 0 {
		ar = y
		H = G
		goto F
	}
	z = i + 3
	goto A
B:
	m.StepsLeft = c - 1
	bF = Fn2874(m, b, z)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bG = m.G1
	if bG == aq {
		R = x
		S = i
		T = z
		ac = G
		U = e
		V = aq
		goto d
	}
	O = bF
	goto C
D:
	if O != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aO = cw
	goto E
G:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H + aP
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = 92
	*(*uint8)(unsafe.Add(a, uint32(bJ+base.I32_wrap_i64(H)))) = uint8(bK)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y + aP
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = bL + base.I32_wrap_i64(Y)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(e)
	C = as
	I = Y
	D = e
	goto c
I:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z + 1
	au = base.I32_wrap_i64(Z)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = au + bN
	bO = 39
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bO)
	C = av
	I = Z
	D = au
	goto c
J:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aR = cx + base.I64_extend_i32_u(i) + 7
	cy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	A = base.B2i32(uint64(aR) <= uint64(cy))
	ab = aR
	goto K
L:
	if A != 0 {
		ax = A
		goto R
	}
	B = i + 7
	goto M
N:
	m.StepsLeft = c - 1
	bS = Fn2874(m, b, B)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		R = x
		S = i
		T = B
		ac = ab
		U = e
		V = 2
		goto d
	}
	Q = bS
	goto O
P:
	aw = bU
	goto Q
S:
	if int32(1)<<(uint(e)%32)&-14081 != 0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		b3 = 92
		*(*uint8)(unsafe.Add(a, uint32(b1+b2))) = uint8(b3)
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		b6 = 117
		*(*uint8)(unsafe.Add(a, uint32(b4+b5+1))) = uint8(b6)
		b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aA = 48
		*(*uint8)(unsafe.Add(a, uint32(b7+b8+2))) = uint8(aA)
		b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*uint8)(unsafe.Add(a, uint32(b9+ca+3))) = uint8(aA)
		cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aB = 4
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(aB)%32)))+uint32(_consts[34]))))
		*(*uint8)(unsafe.Add(a, uint32(cb+cc+aB))) = uint8(cd)
		ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aC = ce + cf + 5
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[34]))))
		*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
		cA = *(*int64)(unsafe.Add(a, uint32(b)+16))
		aT = cA + 6
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
		aE = aC
		aU = aT
		aF = aD
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bY = 92
	*(*uint8)(unsafe.Add(a, uint32(bW+bX))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = bZ + b0 + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(az)
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aS = cz + 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	C = ay
	I = aS
	D = az
	goto c
U:
	aG = 1
	g = x + aG
	f = i - aG
	ak = C
	W = I
	al = D
	goto u
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bs, bt, bu, bv, bw, h, bx, by, bz, bA, bB, bC, bD, bE, n int32
	var i, c, f, U, V, aK, N, bF, bG, bH, bI, bJ, bK, bL, o, bM int32
	var bN, p, bO, aL, bP, aM, bQ, bR, W, bS, ar, bT, bU, t, bV, as int32
	var bW, bX, u, bY, aN, at, bZ, au, b0, b1, b2, aO, aP, g, b3, aQ int32
	var aR, O, q, X, b4, Y, l, b5, Z, b6, aS, aa, v, b7, b8, b9 int32
	var d, ca, cb, aT, aU, aV, av, cc, P, ab, ac, aW, aX, cd, aY, aZ int32
	var a0, ce, aw, a1, ad, w, ax, cf, ae, cg, a2, r, x, ch, ci, cj int32
	var e, ck, a3, ay, az, cl, a4, y, Q, af, a5, a6, a7, cm, a8, a9 int32
	var ba, cn, bb, bc, bd, be, bf, bg, bh, ag, R, ah, ai, aj, co, aA int32
	var aB, z, aC, ak, cp, bi, aD, aE, cq, aF, bj, bk, S, al, aG, cr int32
	var cs, ct, j, cu, bl, aH, cv, am, an, ao, bm, bn, cw, bo, bp, bq int32
	var cx, br, ap, cy, A, B, C, D, E, F, G, H, cz, cA, cB, cC int32
	var cD, cE, k, cF, cG, cH int32
	var cI, s, I, J, T, aq, aI, aJ, K int64
	L = 0
	bs = m.G1
	if bs == 2 {
		goto f
	}
	n = l0
	i = l1
	c = l2
	f = l3
	U = L
	V = L
	s = 0
	aK = L
	N = L
g:
	bF = m.G1
	if bF == 2 {
		goto h
	}
	o = L
i:
	bM = m.G1
	if bM == 0 {
		goto j
	}
	p = aK
k:
	bO = m.G1
	if i != 0 {
		goto l
	}
	aL = 1
m:
	if aL != 0 {
		goto n
	}
	ar = V
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	t = U
q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	u = ar
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	au = n
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	aO = au
	aP = t
	g = u
y:
	b3 = m.G1
	if b3 != 0 {
		goto z
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	aQ = 1
A:
	aR = aO
	O = aP
	q = g
	X = aQ
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	Y = aR
	l = N
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	aa = Y
	v = X
	J = s
F:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	d = O
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	ad = aa
	w = v
	ax = f
J:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	r = ad
	x = ax
	T = J
L:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	e = d
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	be = r
	bf = w
	bg = c
	bh = x
P:
	ag = be
	R = bf
	ah = bg
	ai = bh
	aj = e
	aq = T
b:
	co = m.G1
	if co == 0 {
		goto Q
	}
	aA = ag
	aB = R
	z = ah
	aC = ai
	ak = aj
	aI = aq
e:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	aD = aA
	aE = aB
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	S = aD
	al = aE
	aG = aC
	aJ = aI
U:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	j = ak
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	br = al
Y:
	ap = br
c:
	cy = m.G1
	if cy == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	cI = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = bx
	i = bE
	c = by
	f = bz
	U = bA
	V = bB
	s = cI
	aK = bC
	N = bD
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = H
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = G
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 40
	m.StepsLeft = b
	return 0
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	o = bL
	goto i
j:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	p = bN
	goto k
l:
	aL = bO
	goto m
n:
	bP = m.G1
	aM = 0
	if base.B2i32(bP == aM)|base.B2i32(o == aM) != 0 {
		goto aa
	}
	W = V
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	ar = W
	goto o
aa:
	m.StepsLeft = b - 1
	bQ = Fn2210(m, p, 56)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		A = n
		B = i
		C = c
		D = f
		E = U
		F = V
		K = s
		G = N
		H = 0
		goto a
	}
	W = bQ
	goto ab
ac:
	if W != 0 {
		aO = n
		aP = U
		g = W
		goto y
	}
	m.StepsLeft = b
	return 0
p:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	t = bU
	goto q
r:
	as = 1
	m.StepsLeft = b - 1
	bW = Fn3111(m, n, i, as, t)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == as {
		A = n
		B = i
		C = c
		D = f
		E = t
		F = ar
		K = s
		G = N
		H = as
		goto a
	}
	u = bW
	goto s
t:
	aN = 0
	at = base.B2i32(u == aN)
	if at != aN {
		au = at
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = at
	O = t
	q = u
	X = bZ
	goto B
v:
	m.StepsLeft = b - 1
	Fn2774(m, p, i)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = au
		B = i
		C = c
		D = f
		E = t
		F = u
		K = s
		G = N
		H = 2
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return 0
z:
	aQ = i
	goto A
C:
	Y = base.B2i32(f == 0)
	l = q + X*48 - 40
	goto D
E:
	if Y != 0 {
		aA = Y
		aB = X
		z = c
		aC = f
		ak = O
		aI = s
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = base.B2i32(Z == 0)
	if Z == 0 {
		aA = Z
		aB = b6
		z = c
		aC = f
		ak = O
		aI = s
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = Z
	v = aS
	J = base.I64_extend_i32_u(aS) + 1
	goto F
G:
	m.StepsLeft = b - 1
	b8 = Fn2210(m, p, J)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		A = aa
		B = v
		C = c
		D = f
		E = O
		F = q
		K = J
		G = l
		H = 3
		goto a
	}
	d = b8
	goto H
I:
	cb = base.B2i32(d == 0)
	if d == 0 {
		aw = cb
		goto d
	}
	aT = 0
	aU = base.B2i32(v == aT)
	if aU == aT {
		goto ad
	}
ae:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d))) = uint8(aV)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(av)+uint32(_consts[36]))))
	if aV <= cc {
		aw = aU
		goto d
	}
	if av == 91 {
		goto af
	}
	P = av
ag:
	ab = d
	ac = 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ac+d))))
	if aW == P {
		goto ai
	}
	aY = ac
	aZ = aW
aj:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aZ)
	a0 = 1
	ab = ab + a0
	ac = aY + a0
	goto ah
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	a1 = 0
	ad = base.B2i32(c == a1)
	w = a1
	ax = aw
	goto J
ad:
	base.MemoryCopy(m, d, aa, v)
	goto ae
af:
	P = 93
	goto ag
ak:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ce)
	aw = P
	goto d
ai:
	aX = ac + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d+aX))))
	if P != cd {
		goto ak
	}
	aY = aX
	aZ = P
	goto aj
K:
	if ad != 0 {
		ag = ad
		R = w
		ah = c
		ai = ax
		aj = d
		aq = J
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = base.B2i32(ae == 0)
	if ae == 0 {
		ag = cg
		R = w
		ah = c
		ai = ae
		aj = d
		aq = J
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = a2
	x = ae
	T = base.I64_extend_i32_u(a2) + 1
	goto L
M:
	m.StepsLeft = b - 1
	ci = Fn2210(m, p, T)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		A = r
		B = w
		C = c
		D = x
		E = d
		F = q
		K = T
		G = l
		H = 4
		goto a
	}
	e = ci
	goto N
O:
	a3 = base.B2i32(e == 0)
	if e == 0 {
		ag = r
		R = w
		ah = a3
		ai = x
		aj = e
		aq = T
		goto b
	}
	if r != 0 {
		goto al
	}
am:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(r+e))) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(az)+uint32(_consts[36]))))
	a4 = base.B2i32(ay <= cl)
	if a4 == ay {
		goto an
	}
	bb = a4
	bc = a3
	bd = x
ao:
	be = bb
	bf = e
	bg = bc
	bh = bd
	goto P
al:
	base.MemoryCopy(m, e, x, r)
	goto am
an:
	if az == 91 {
		goto ap
	}
	y = az
aq:
	Q = e
	af = 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(af+e))))
	if a5 == y {
		goto as
	}
	a8 = af
	a9 = a5
at:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a9)
	ba = 1
	Q = Q + ba
	af = a8 + ba
	goto ar
ap:
	y = 93
	goto aq
au:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cn)
	bb = Q
	bc = cm
	bd = y
	goto ao
as:
	a6 = af + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+a6))))
	cm = base.B2i32(y != a7)
	if y != a7 {
		goto au
	}
	a8 = a6
	a9 = y
	goto at
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = R
	m.StepsLeft = b
	return q
R:
	bi = 0
	aD = base.B2i32(z == bi)
	aE = bi
	goto S
T:
	if aD != 0 {
		ap = aE
		goto c
	}
	aF = 0
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if bj == aF {
		ap = aF
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	S = bk
	al = aF
	aG = bj
	aJ = base.I64_extend_i32_u(bk) + 1
	goto U
V:
	m.StepsLeft = b - 1
	cs = Fn2210(m, p, aJ)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		A = S
		B = al
		C = z
		D = aG
		E = ak
		F = q
		K = aJ
		G = l
		H = 5
		goto a
	}
	j = cs
	goto W
X:
	if j == 0 {
		ap = al
		goto c
	}
	if S != 0 {
		goto av
	}
aw:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(S+j))) = uint8(bl)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(aH)+uint32(_consts[36]))))
	if cv < bl {
		goto ax
	}
ay:
	br = j
	goto Y
av:
	base.MemoryCopy(m, j, aG, S)
	goto aw
ax:
	if aH == 91 {
		goto az
	}
	am = aH
aA:
	an = j
	ao = 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ao+j))))
	if bm == am {
		goto aC
	}
	bo = ao
	bp = bm
aD:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bp)
	bq = 1
	an = an + bq
	ao = bo + bq
	goto aB
az:
	am = 93
	goto aA
aE:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cx)
	goto ay
aC:
	bn = ao + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(j+bn))))
	if am != cw {
		goto aE
	}
	bo = bn
	bp = am
	goto aD
Z:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	m.StepsLeft = b
	return q
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cQ, cR, cS, cT, cU, g, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, e, aQ, L, by, bz, bA, bB, n, o, bC, c5, c6, c7, c8, c9 int32
	var da, db, j, dc, dd, f, de, df, dg, bD, dh, bE, bF, N, c, ad int32
	var k, p, ae, di, bG, bH, dj, dk, dl, dm, dn, af, do, dp, dq, dr int32
	var aR, aS, ag, bI, ds, dt, du, dv, dw, dx, dy, bJ, dz, dA, aT, aU int32
	var dB, bK, dC, dD, dE, dF, dG, dH, dI, dJ, ah, dK, dL, dM, dN, dO int32
	var bL, dP, aV, ai, dQ, bM, bN, aj, ak, A, dR, dS, dT, O, P, dU int32
	var bO, dV, dW, dX, dY, dZ, al, d0, d1, d2, d3, aW, aX, am, bP, d4 int32
	var d5, d6, d7, d8, d9, ea, bQ, eb, ec, aY, aZ, ed, bR, ee, ef, eg int32
	var eh, ei, ej, ek, el, an, em, en, eo, bS, ep, eq, bT, ao, er, Q int32
	var es, a0, et, eu, ev, ew, ex, ap, ey, ez, eA, eB, a1, a2, aq, bU int32
	var eC, eD, eE, eF, eG, eH, eI, bV, eJ, eK, a3, a4, eL, bW, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, ar, eU, eV, eW, eX, eY, bX, h, bY, eZ int32
	var R, bZ, b0, b1, b2, b3, E, b4, F, b5, b6, b7, e0, b8, e1, a5 int32
	var b9, e2, e3, e4, a6, e5, as, G, a7, a8, e6, ca, cb, e7, a9, S int32
	var T, e8, U, e9, fa, fb, fc, fd, fe, at, ff, fg, fh, B, ba, au int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, cc, fr, fs, V, ft, cd, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, av, fD, fE, fF, fG, fH, bb, fI int32
	var fJ, bc, fK, ce, cf, cg, bd, W, X, fL, aw, fM, ch, fN, fO, fP int32
	var fQ, fR, ax, fS, fT, fU, fV, be, bf, ay, ci, fW, fX, fY, fZ, f0 int32
	var f1, f2, cj, f3, f4, bg, bh, f5, ck, f6, f7, f8, f9, ga, gb, gc int32
	var gd, az, ge, gf, gg, gh, gi, cl, aA, cm, cn, co, cp, cq, aB, aC int32
	var aD, H, I, J, K, gj, cr, cs, gk, bi, aE, Y, gl, Z, gm, gn int32
	var gp, gq, gr, gs, aF, gt, gu, gv, C, bj, aG, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, ct, gF, gG, aa, gH, cu, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, aH, gR, gS, gT, gU, gV, bk, gW, gX, cv, gY, cw, cx int32
	var gZ, cy, aI, D, g0, g1, bl, cz, g2, g3, cA, ab, g4, bm, g5, g6 int32
	var g7, g8, g9, aJ, ha, hb, hc, d, cB, cC, hd, he, hf, hg, hh, hi int32
	var hj, aK, hk, cD, ac, aL, hl, cE, hm, cF, hn, ho, bn, hp, bo, hq int32
	var hr, cG, hs, cH, q, ht, hu, hv, cI, hw, hx, hy, hz, hA, cJ, cK int32
	var hB, hC, hD, bp, bq, hE, hF, hG, hH, hI, hJ, aM, hK, hL, hM, br int32
	var hN, bs, hO, aN, aO, hP, hQ, cL, cM, bt, hR, hS, hT, bu, bv, hU int32
	var hV, hW, hX, r, s, t, u, v, w, x, y, z, hY, hZ, h0, h1 int32
	var h2, h3, i, h4, h5, h6 int32
	var h7, cN, bw, h8, cO, bx, h9, cP, ia, aP int64
	_ = hV
	l = 0
	cQ = m.G1
	if cQ == 2 {
		goto n
	}
	e = l0
	aQ = l1
	L = l2
	by = l
	bz = l
	bA = l
	bB = l
	n = l
	o = l
	bC = l
o:
	c5 = m.G1
	if c5 == 2 {
		goto p
	}
	j = l
q:
	dc = m.G1
	if dc == 0 {
		goto r
	}
	N = aQ
	c = by
	ad = bz
	k = bA
	p = bB
	ae = bC
s:
	di = m.G1
	bG = 0
	if base.B2i32(di == bG)|base.B2i32(j == bG) != 0 {
		goto t
	}
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	aV = L
	ai = ad
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	aj = N
	ak = aV
	A = ai
y:
	dR = m.G1
	if dR == 0 {
		goto z
	}
	O = aj
	P = ak
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
C:
	eq = m.G1
	if eq == 0 {
		aB = O
		aC = P
		aD = A
		H = k
		I = p
		J = n
		K = o
		goto b
	}
	bT = O
	ao = P
D:
	er = m.G1
	if er != 0 {
		goto E
	}
	Q = c + 152
F:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
H:
	eY = m.G1
	if eY == 0 {
		aB = Q
		aC = ao
		aD = A
		H = k
		I = p
		J = n
		K = o
		goto b
	}
	bX = Q
	h = ao
	bY = A
I:
	eZ = m.G1
	if eZ == 0 {
		goto J
	}
	b1 = bX
	b2 = bY
	b3 = k
K:
	E = b1
	b4 = b2
	F = b3
	b5 = p
	b6 = n
	b7 = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = m.G1
	if e0 == 0 {
		goto M
	}
	as = b4
	G = b5
	a7 = b6
	a8 = b7
N:
	e6 = m.G1
	if e6 == 0 {
		goto O
	}
	a9 = as
	S = a7
	T = a8
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	U = a9
R:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
T:
	fH = m.G1
	if fH == 0 {
		bd = U
		W = S
		X = T
		goto f
	}
	bb = U
U:
	fI = m.G1
	if fI == 0 {
		goto V
	}
	cf = bb
	cg = S
W:
	bd = cf
	W = cg
	X = T
f:
	fL = m.G1
	if fL == 0 {
		goto X
	}
	aw = bd
Y:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(j == 4) != 0 {
		goto Z
	}
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	co = E
	cp = aw
	cq = F
ac:
	aB = co
	aC = h
	aD = cp
	H = cq
	I = G
	J = W
	K = X
b:
	gj = m.G1
	if gj == 0 {
		goto ad
	}
	bi = aB
	aE = aC
	Y = aD
ae:
	gl = m.G1
	if gl == 0 {
		goto af
	}
	Z = bi
ag:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(j == 5) != 0 {
		goto ah
	}
ai:
	gV = m.G1
	if gV == 0 {
		cx = Z
		goto aj
	}
	bk = Z
ak:
	gW = m.G1
	if gW == 0 {
		goto al
	}
	cw = bk
am:
	cx = cw
aj:
	gZ = m.G1
	if gZ == 0 {
		goto an
	}
	aI = cx
	D = aE
ao:
	g0 = m.G1
	if g0 == 0 {
		goto ap
	}
	ab = aI
aq:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 6) != 0 {
		goto ar
	}
	bs = D
as:
	hO = m.G1
	if hO == 0 {
		cM = ab
		bt = bs
		goto at
	}
	aN = ab
	aO = bs
c:
	hP = m.G1
	if hP == 0 {
		goto au
	}
	cL = aO
av:
	cM = aN
	bt = cL
at:
	hR = m.G1
	if hR == 0 {
		goto aw
	}
	bu = e
	bv = cM
ax:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(j == 7) != 0 {
		goto ay
	}
az:
	hX = m.G1
	if hX == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b
	return
n:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 40
	cU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = cV
	aQ = c4
	L = cW
	by = cX
	bz = cY
	bA = cZ
	bB = c0
	n = c1
	o = c2
	bC = c3
	goto o
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = z
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ae
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 40
	m.StepsLeft = b
	return
p:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	j = db
	goto q
r:
	dd = m.G0
	f = dd - 176
	m.G0 = f
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(L)+68)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = 256
	*(*uint16)(unsafe.Add(a, uint32(f)+172)) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+160)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = bD
	bE = 48
	bF = dg*bE + df + 8
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bF
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = f + bE
	N = bF
	c = f
	ad = f + 152
	k = f + 32
	p = bD
	ae = de
	goto s
t:
	bH = 0
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	aR = ad
	aS = 25366595
	ag = k
	bI = bH
aD:
	ds = m.G1
	if ds == 2 {
		goto aE
	}
	bJ = bH
aF:
	dz = m.G1
	if dz == 0 {
		goto aG
	}
	aU = bI
aH:
	dB = m.G1
	bK = 0
	if base.B2i32(dB == bK)|base.B2i32(bJ == bK) != 0 {
		goto aI
	}
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
g:
	dN = m.G1
	if dN == 1 {
		r = e
		s = N
		t = L
		u = ad
		v = k
		w = p
		x = n
		y = o
		z = 0
		goto a
	}
	goto u
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	dp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aR = do
	aS = dp
	ag = dq
	bI = dr
	goto aD
aL:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aU
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto g
aE:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bJ = dy
	goto aF
aG:
	dA = m.G0
	aT = dA - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ag
	aU = aT
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2199(m, aR, aS, ag)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aL
	}
	goto aJ
aK:
	m.G0 = aU + 16
	goto g
v:
	bL = *(*int32)(unsafe.Add(a, uint32(L)+88))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+41)))
	aV = bL
	ai = base.B2i32(dP&1 == 0)
	goto w
x:
	if ai != 0 {
		bX = N
		h = aV
		bY = ai
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(bM)+32)))
	aj = bN
	ak = bM
	A = base.B2i32(bN < 0)
	goto y
z:
	if A != 0 {
		bT = aj
		ao = ak
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+aj*12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dT
	O = c + 152
	P = c + 16
	goto A
B:
	bO = 0
	dV = m.G1
	if dV == 2 {
		goto aM
	}
	aW = O
	aX = 25330256
	am = P
	bP = bO
aN:
	d4 = m.G1
	if d4 == 2 {
		goto aO
	}
	bQ = bO
aP:
	eb = m.G1
	if eb == 0 {
		goto aQ
	}
	aZ = bP
aR:
	ed = m.G1
	bR = 0
	if base.B2i32(ed == bR)|base.B2i32(bQ == bR) != 0 {
		goto aS
	}
aT:
	ef = m.G1
	if ef == 0 {
		goto aU
	}
h:
	bS = 1
	ep = m.G1
	if ep == bS {
		r = e
		s = O
		t = P
		u = A
		v = k
		w = p
		x = n
		y = o
		z = bS
		goto a
	}
	goto C
aM:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(al)))
	d1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aW = d0
	aX = d1
	am = d2
	bP = d3
	goto aN
aV:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aW
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aZ
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	goto h
aO:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bQ = ea
	goto aP
aQ:
	ec = m.G0
	aY = ec - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = am
	aZ = aY
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2199(m, aW, aX, am)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aV
	}
	goto aT
aU:
	m.G0 = aZ + 16
	goto h
E:
	Q = bT
	goto F
G:
	a0 = 0
	et = m.G1
	if et == 2 {
		goto aW
	}
	a1 = Q
	a2 = 25330261
	aq = a0
	bU = a0
aX:
	eC = m.G1
	if eC == 2 {
		goto aY
	}
	bV = a0
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	a4 = bU
a1:
	eL = m.G1
	bW = 0
	if base.B2i32(eL == bW)|base.B2i32(bV == bW) != 0 {
		goto a2
	}
a3:
	eN = m.G1
	if eN == 0 {
		goto a4
	}
i:
	eX = m.G1
	if eX == 1 {
		r = e
		s = Q
		t = ao
		u = A
		v = k
		w = p
		x = n
		y = o
		z = 2
		goto a
	}
	goto H
aW:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(ap)))
	ez = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	a1 = ey
	a2 = ez
	aq = eA
	bU = eB
	goto aX
a5:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a4
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	goto i
aY:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bV = eI
	goto aZ
a0:
	eK = m.G0
	a3 = eK - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = aq
	a4 = a3
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2199(m, a1, a2, aq)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto a5
	}
	goto a3
a4:
	m.G0 = a4 + 16
	goto i
J:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+46)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	b0 = base.B2i32(uint32(bZ) <= uint32(R))
	if uint32(bZ) <= uint32(R) {
		aB = R
		aC = h
		aD = b0
		H = k
		I = p
		J = n
		K = o
		goto b
	}
	b1 = R
	b2 = b0
	b3 = R << 1
	goto K
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(F+e1))))
	b9 = a5 - 65534
	switch b9 {
	case 0:
		a6 = 25330718
		goto j
	case 1:
		goto a6
	default:
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+base.I32_extend16_s(a5)*12)))
	a6 = e4
j:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+46)))
	as = base.B2i32(uint32(E) <= uint32(e5))
	G = a6
	a7 = a5
	a8 = b9
	goto N
a6:
	a6 = 25284511
	goto j
O:
	if as != 0 {
		bd = as
		W = a7
		X = a8
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cb = ca + 5
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	a9 = ca
	S = cb
	T = base.B2i32(uint32(cb) < uint32(e7))
	goto P
Q:
	if T != 0 {
		bb = a9
		goto U
	}
	U = c + 152
	goto R
S:
	fa = m.G1
	if fa == 2 {
		goto a7
	}
	B = U
	ba = 25378368
	au = 5
	cN = 0
a8:
	fi = m.G1
	if fi != 0 {
		goto a9
	}
	bw = base.I64_extend_i32_s(au)
ba:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bb
	}
	cc = 0
bc:
	if base.B2i32(fj == 0)|base.B2i32(cc == 0) != 0 {
		goto bd
	}
	V = au
be:
	ft = m.G1
	cd = 0
	if base.B2i32(ft == cd)&base.B2i32(cd < V) != 0 {
		goto bf
	}
k:
	fG = m.G1
	if fG == 1 {
		r = e
		s = E
		t = h
		u = U
		v = F
		w = G
		x = S
		y = T
		z = 3
		goto a
	}
	goto T
a7:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 20
	fe = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	fg = *(*int32)(unsafe.Add(a, uint32(at)+8))
	h7 = *(*int64)(unsafe.Add(a, uint32(at)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	B = ff
	ba = fh
	au = fg
	cN = h7
	goto a8
bg:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(av))) = B
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = bw
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 20
	goto k
a9:
	bw = cN
	goto ba
bb:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cc = fq
	goto bc
bd:
	m.StepsLeft = b - 1
	fr = Fn2204(m, B, bw)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bg
	}
	V = fr
	goto be
bf:
	if V != 0 {
		goto bh
	}
bi:
	fw = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = V + fw
	goto k
bh:
	fu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, fu+fv, ba, V)
	goto bi
V:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = S
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bc = fJ + bb
	fK = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(bc)+4)) = uint8(fK)
	ce = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce
	cf = bc
	cg = ce
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	aw = c + 152
	goto Y
Z:
	ch = 0
	fN = m.G1
	if fN == 2 {
		goto bj
	}
	be = aw
	bf = 25330256
	ay = c
	ci = ch
bk:
	fW = m.G1
	if fW == 2 {
		goto bl
	}
	cj = ch
bm:
	f3 = m.G1
	if f3 == 0 {
		goto bn
	}
	bh = ci
bo:
	f5 = m.G1
	ck = 0
	if base.B2i32(f5 == ck)|base.B2i32(cj == ck) != 0 {
		goto bp
	}
bq:
	f7 = m.G1
	if f7 == 0 {
		goto br
	}
l:
	gh = m.G1
	if gh == 1 {
		r = e
		s = E
		t = h
		u = aw
		v = F
		w = G
		x = W
		y = X
		z = 4
		goto a
	}
	goto aa
bj:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 16
	fR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	fT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	be = fS
	bf = fT
	ay = fU
	ci = fV
	goto bk
bs:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(az))) = be
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bh
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 16
	goto l
bl:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cj = f2
	goto bm
bn:
	f4 = m.G0
	bg = f4 - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ay
	bh = bg
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2199(m, be, bf, ay)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bs
	}
	goto bq
br:
	m.G0 = bh + 16
	goto l
ab:
	cl = F + 2
	aA = E + 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	cn = base.B2i32(uint32(aA) < uint32(cm))
	if uint32(aA) < uint32(cm) {
		E = aA
		b4 = cn
		F = cl
		b5 = G
		b6 = W
		b7 = X
		goto L
	}
	co = aA
	cp = cn
	cq = cl
	goto ac
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cs = cr + 1
	gk = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bi = cs
	aE = cr
	Y = base.B2i32(uint32(cs) < uint32(gk))
	goto ae
af:
	if Y != 0 {
		bk = bi
		goto ak
	}
	Z = c + 152
	goto ag
ah:
	gn = m.G1
	if gn == 2 {
		goto bt
	}
	C = Z
	bj = 25366528
	aG = 1
	cO = 0
bu:
	gw = m.G1
	if gw != 0 {
		goto bv
	}
	bx = base.I64_extend_i32_s(aG)
bw:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto bx
	}
	ct = 0
by:
	if base.B2i32(gx == 0)|base.B2i32(ct == 0) != 0 {
		goto bz
	}
	aa = aG
bA:
	gH = m.G1
	cu = 0
	if base.B2i32(gH == cu)&base.B2i32(cu < aa) != 0 {
		goto bB
	}
m:
	gU = m.G1
	if gU == 1 {
		r = e
		s = Z
		t = aE
		u = Y
		v = H
		w = I
		x = J
		y = K
		z = 5
		goto a
	}
	goto ai
bt:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 20
	gs = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(aF)))
	gu = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	h8 = *(*int64)(unsafe.Add(a, uint32(aF)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	C = gt
	bj = gv
	aG = gu
	cO = h8
	goto bu
bC:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = bx
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 20
	goto m
bv:
	bx = cO
	goto bw
bx:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ct = gE
	goto by
bz:
	m.StepsLeft = b - 1
	gF = Fn2204(m, C, bx)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bC
	}
	aa = gF
	goto bA
bB:
	if aa != 0 {
		goto bD
	}
bE:
	gK = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aa + gK
	goto m
bD:
	gI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, gI+gJ, bj, aa)
	goto bE
al:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bk
	gX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cv = aE + gX
	gY = 41
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(gY)
	cw = cv
	goto am
an:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aI = base.B2i32(cy == 0)
	D = cy
	goto ao
ap:
	if aI != 0 {
		aN = aI
		aO = D
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(D+g1))) = uint8(bl)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	g2 = base.B2i32(cz == bl)
	if cz == bl {
		aN = g2
		aO = D
		goto c
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+173)))
	cA = g3 & 4
	if cA != 0 {
		aN = cA
		aO = D
		goto c
	}
	ab = c + 152
	goto aq
ar:
	bm = 0
	g5 = m.G1
	if g5 == 2 {
		goto bF
	}
	d = ab
	cB = bm
	cC = bm
	cP = 0
bG:
	hd = m.G1
	if hd == 2 {
		goto bH
	}
	aK = bm
bI:
	hk = m.G1
	if hk == 0 {
		goto bJ
	}
	ac = cB
	aL = cC
	aP = cP
bK:
	hl = m.G1
	if aL != 0 {
		goto bL
	}
	cE = 1
bM:
	if cE != 0 {
		goto bN
	}
	bo = ac
bO:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(aK == 1) != 0 {
		goto bP
	}
	cH = bo
bQ:
	q = cH
bR:
	ht = m.G1
	hu = m.G1
	if hu != 0 {
		goto bS
	}
	if q != 0 {
		goto bT
	}
	hz = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(hz)
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cJ = base.B2i32(hA == 0)
bU:
	if cJ != 0 {
		goto bV
	}
	cK = 1
bW:
	if cK != 0 {
		goto bX
	}
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hN = m.G1
	if hN == 1 {
		r = e
		s = ab
		t = D
		u = Y
		v = H
		w = I
		x = J
		y = K
		z = 6
		goto a
	}
	bs = br
	goto as
bF:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 20
	g9 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hb = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	h9 = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d = ha
	cB = hc
	cC = hb
	cP = h9
	goto bG
e:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = bq
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = aP
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	br = 0
	goto d
bH:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	aK = hj
	goto bI
bJ:
	ia = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = cD
	aL = base.B2i32(cD == 0)
	aP = ia + 1
	goto bK
bL:
	cE = hl
	goto bM
bN:
	hm = m.G1
	cF = 0
	if base.B2i32(hm == cF)|base.B2i32(aK == cF) != 0 {
		goto b0
	}
	bn = ac
b1:
	hp = m.G1
	if hp == 0 {
		q = bn
		goto bR
	}
	bo = bn
	goto bO
b0:
	m.StepsLeft = b - 1
	hn = Fn2210(m, ac, aP)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		bp = ac
		bq = 0
		goto e
	}
	bn = hn
	goto b1
bP:
	m.StepsLeft = b - 1
	hr = Fn2194(m, aP)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hs = m.G1
	if hs == cG {
		bp = bo
		bq = cG
		goto e
	}
	cH = hr
	goto bQ
bS:
	cJ = aL
	goto bU
bT:
	hv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cI = hv + 1
	if cI != 0 {
		goto b2
	}
b3:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	hy = hx | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	br = q
	goto d
b2:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, q, hw, cI)
	goto b3
bV:
	cK = ht
	goto bW
bX:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(aK == 2) != 0 {
		goto b4
	}
b5:
	goto bY
b4:
	m.StepsLeft = b - 1
	Fn2206(m, d)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		bp = q
		bq = 2
		goto e
	}
	goto b5
bZ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	br = q
	goto d
au:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cL = hQ
	goto av
aw:
	hS = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	hT = *(*int32)(unsafe.Add(a, uint32(e)+252))
	bu = hT
	bv = hS
	goto ax
ay:
	m.StepsLeft = b - 1
	hV = Fn2988(m, ae, 192, bv, bu, 0, bt, -7)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		r = bu
		s = bv
		t = bt
		u = Y
		v = H
		w = I
		x = J
		y = K
		z = 7
		goto a
	}
	goto az
aA:
	m.G0 = c + 176
	goto aB
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, co, cp, cq, cr, cs, q, ct, cu, cv, cw, cx, cy, r, aX, ar int32
	var aY, C, D, cz, cA, cB, cC, cD, cE, cF, e, cG, aZ, a0, cH, E int32
	var d, c, cI, as, cJ, cK, cL, a1, cM, a2, a3, at, au, av, cN, a4 int32
	var cO, cP, cQ, cR, cS, a5, cT, cU, aa, ab, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, a6, c3, c4, a7, c5, c6, c7, c8, c9, da, db, dc, a8, dd int32
	var de, df, aw, dg, a9, P, s, dh, ba, di, ac, F, dj, bb, dk, bc int32
	var dl, dm, dn, do, dp, bd, dq, G, dr, ds, dt, du, dv, dw, dx, be int32
	var dy, dz, dA, bf, bg, ax, dB, bh, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, bi, dL, dM, dN, bj, dO, dP, dQ, dR, t, bk, f, dS, bl, dT int32
	var dU, u, ay, Q, dV, dW, dX, bm, dY, bn, bo, az, aA, aB, dZ, d0 int32
	var d1, d2, d3, d4, bp, d5, d6, ad, ae, d7, d8, d9, ea, eb, ec, ed int32
	var ee, bq, ef, eg, br, eh, ei, ej, ek, el, em, en, eo, bs, ep, eq int32
	var er, aC, es, bt, et, eu, bu, R, g, H, v, ev, ew, af, ex, bv int32
	var ey, bw, ez, eA, eB, eC, eD, bx, eE, I, eF, eG, eH, eI, eJ, eK int32
	var eL, by, eM, eN, eO, bz, bA, aD, eP, bB, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, bC, eZ, e0, e1, e2, e3, e4, e5, S, bD, h, bE, bF int32
	var e6, bG, ag, w, x, e7, aE, e8, e9, bH, fa, bI, bJ, aF, aG, aH int32
	var fb, fc, fd, fe, ff, fg, bK, fh, fi, ah, ai, fj, fk, fl, fm, fn int32
	var fo, fp, fq, bL, fr, fs, bM, ft, fu, fv, fw, fx, fy, fz, fA, bN int32
	var fB, fC, fD, aI, fE, bO, T, y, fF, bP, fG, aj, J, fH, bQ, fI int32
	var bR, fJ, fK, fL, fM, fN, bS, fO, K, fP, fQ, fR, fS, fT, fU, fV int32
	var bT, fW, fX, fY, bU, bV, aJ, fZ, bW, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, bX, f9, ga, gb, gc, gd, ge, gf, ak, aK, z, gg, aL, gh int32
	var gi, bY, gj, bZ, b0, aM, aN, aO, gk, b1, gl, gm, gn, gp, gq, b2 int32
	var gr, gs, al, am, gt, gu, gv, gw, gx, gy, gz, gA, b3, gB, gC, b4 int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, b5, gL, gM, gN, aP, gO, b6, U int32
	var A, gP, b7, gQ, an, L, gR, b8, gS, b9, gT, gU, gV, gW, gX, ca int32
	var gY, N, gZ, g0, g1, g2, g3, g4, g5, cb, g6, g7, g8, cc, cd, aQ int32
	var g9, ce, ha, hb, hc, hd, he, hf, hg, hh, hi, cf, hj, hk, hl, hm int32
	var hn, ho, hp, ao, cg, ch, ci, cj, hq, hr, ck, hs, ap, cl, cm, ht int32
	var hu, hv, hw, hx, i, j, k, l, n, o, hy, hz, hA, hB, hC, hD int32
	var B, hE, hF, hG int32
	var hH, O, V, hI, aR, aS, W, hJ, aT, aq, X, hK, aU, aV, Y, hL int64
	var aW, cn, p int64
	Z = 0
	co = m.G1
	if co == 2 {
		goto n
	}
	r = l0
	aX = l1
	ar = l2
	aY = Z
	C = Z
	O = 0
	D = Z
o:
	cz = m.G1
	if cz == 2 {
		goto p
	}
	e = Z
q:
	cG = m.G1
	if cG == 0 {
		goto r
	}
	E = aX
	d = ar
	c = aY
s:
	cI = m.G1
	if cI == 0 {
		goto t
	}
	as = E
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	au = as
	av = d
w:
	cN = m.G1
	a4 = 0
	if base.B2i32(cN == a4)|base.B2i32(e == a4) != 0 {
		goto x
	}
	a9 = au
y:
	P = av
	s = a9
b:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	ac = r
	F = P
	V = O
A:
	dj = m.G1
	if ac != 0 {
		goto B
	}
	bb = 1
C:
	if bb != 0 {
		goto D
	}
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
	t = ac
	bk = s
	f = F
	aS = V
G:
	dS = m.G1
	if dS == 0 {
		goto H
	}
	u = bk
	ay = C
	Q = D
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	aA = f
	aB = ay
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
	bt = aB
M:
	et = m.G1
	if et == 0 {
		goto N
	}
	bu = u
O:
	R = t
	g = bu
	H = aA
	v = bt
c:
	ev = m.G1
	if ev == 0 {
		goto P
	}
	af = R
	W = aS
Q:
	ex = m.G1
	if af != 0 {
		goto R
	}
	bv = 1
S:
	if bv != 0 {
		goto T
	}
U:
	e4 = m.G1
	if e4 == 0 {
		goto V
	}
	S = af
	bD = g
	h = H
	bE = v
	aq = W
	bF = Q
W:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	ag = bD
	w = bE
	x = bF
Y:
	e7 = m.G1
	if e7 == 0 {
		goto Z
	}
	aE = ag
aa:
	e8 = m.G1
	if e8 == 0 {
		goto ab
	}
	aG = aE
	aH = h
ac:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bO = aG
ae:
	T = aH
	y = bO
d:
	fF = m.G1
	if fF == 0 {
		goto af
	}
	aj = S
	J = T
	X = aq
ag:
	fH = m.G1
	if aj != 0 {
		goto ah
	}
	bQ = 1
ai:
	if bQ != 0 {
		goto aj
	}
ak:
	ge = m.G1
	if ge == 0 {
		goto al
	}
	ak = aj
	aK = y
	z = J
	aV = X
am:
	gg = m.G1
	if gg != 0 {
		goto an
	}
	aL = base.B2i32(aK == 0)
ao:
	gh = m.G1
	if gh == 0 {
		goto ap
	}
	aN = aL
	aO = z
aq:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	b6 = aN
as:
	U = aO
	A = b6
e:
	gP = m.G1
	if gP == 0 {
		goto at
	}
	an = ak
	L = U
	Y = aV
au:
	gR = m.G1
	if an != 0 {
		goto av
	}
	b8 = 1
aw:
	if b8 != 0 {
		goto ax
	}
ay:
	ho = m.G1
	if ho == 0 {
		goto az
	}
	ao = an
	cg = A
	ch = L
	ci = w
	cn = Y
	cj = x
aA:
	hq = m.G1
	hr = m.G1
	if hr != 0 {
		goto aB
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ao)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+17)))
	ap = ck
	cl = base.B2i32(hs&144 == 0)
aC:
	if cl != 0 {
		goto aD
	}
	cm = 1
aE:
	if cm != 0 {
		goto aF
	}
aG:
	hw = m.G1
	if hw == 0 {
		goto aH
	}
aI:
	m.StepsLeft = b
	return
n:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 32
	cs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hH = *(*int64)(unsafe.Add(a, uint32(q)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = ct
	aX = cy
	ar = cu
	aY = cv
	C = cw
	O = hH
	D = cx
	goto o
a:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = o
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 32
	m.StepsLeft = b
	return
p:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	e = cF
	goto q
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a0&63)+uint32(_consts[39]))))
	E = cH - 1
	d = a0
	c = aZ
	goto s
t:
	switch E {
	case 0, 1:
		t = r
		bk = E
		f = d
		aS = O
		goto G
	case 2:
		S = r
		bD = E
		h = d
		bE = C
		aq = O
		bF = D
		goto W
	case 3:
	default:
		ao = r
		cg = E
		ch = d
		ci = C
		cn = O
		cj = D
		goto aA
	}
	as = base.B2i32(d&2 == 0)
	goto u
v:
	if as != 0 {
		goto aJ
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cK == 1 {
		cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
		P = d
		s = cL
		goto b
	}
aJ:
	if d&16 != 0 {
		goto aK
	}
	a3 = 0
	at = d & 1
	if at != 0 {
		P = at
		s = a3
		goto b
	}
	au = a3
	av = at
	goto w
aK:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = base.B2i32(d&1024 == 0)
	if d&1024 == 0 {
		P = cM
		s = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = a2
	s = a2 + a1
	goto b
x:
	cO = m.G1
	if cO == 2 {
		goto aL
	}
	aa = c
	ab = 1
aM:
	cV = m.G1
	cW = m.G1
	if cW == 2 {
		goto aN
	}
	a6 = 0
aO:
	if base.B2i32(cV == 0)|base.B2i32(a6 == 0) != 0 {
		goto aP
	}
	a7 = ab
aQ:
	c5 = m.G1
	if c5 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		i = r
		j = au
		k = av
		l = C
		p = O
		n = D
		o = 0
		goto a
	}
	a9 = aw
	goto y
aL:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aa = cT
	ab = cU
	goto aM
aS:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ab
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	aw = 0
	goto f
aN:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a6 = c2
	goto aO
aP:
	m.StepsLeft = b - 1
	c3 = Fn2203(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aS
	}
	a7 = c3
	goto aQ
aR:
	if a7 != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		aw = c6
		goto f
	}
	aw = 0
	goto f
z:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+17)))
	ac = base.B2i32(di&144 == 0)
	F = ba
	V = base.I64_extend_i32_s(s)
	goto A
B:
	bb = dj
	goto C
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 1) != 0 {
		goto aT
	}
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	goto E
aT:
	bc = 0
	dl = m.G1
	if dl == 2 {
		goto aW
	}
	G = F
	aR = V
aX:
	dr = m.G1
	if dr == 2 {
		goto aY
	}
	be = bc
aZ:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto a0
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	bf = base.B2i32(dA&144 == 0)
a1:
	if bf != 0 {
		goto a2
	}
	bg = 1
a3:
	ax = 0
	dB = m.G1
	if base.B2i32(dB == ax)|base.B2i32(be == ax) != 0 {
		goto a4
	}
	bh = ax
a5:
	if bh != 0 {
		goto a6
	}
a7:
	dD = m.G1
	if dD == 0 {
		goto a8
	}
j:
	bj = 1
	dO = m.G1
	if dO == bj {
		i = ac
		j = s
		k = F
		l = C
		p = V
		n = D
		o = bj
		goto a
	}
	goto aU
aW:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	hI = *(*int64)(unsafe.Add(a, uint32(bd)+4))
	G = dq
	aR = hI
	goto aX
a9:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = G
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = aR
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto j
aY:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	be = dx
	goto aZ
a0:
	bf = bc
	goto a1
a2:
	bg = dy
	goto a3
a4:
	bh = bg
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn2259(m, G)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a9
	}
	goto a7
a8:
	dE = 4
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dE)
	*(*int64)(unsafe.Add(a, uint32(G))) = aR
	goto j
aV:
	m.StepsLeft = b
	return
F:
	dR = 4
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(dR)
	*(*int64)(unsafe.Add(a, uint32(F))) = V
	m.StepsLeft = b
	return
H:
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	dT = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+80)))
	u = bl
	ay = base.B2i32(f&2 == 0)
	Q = dU
	goto I
J:
	if ay != 0 {
		goto ba
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if dW == 1 {
		dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
		R = t
		g = u
		H = f
		v = dX
		goto c
	}
ba:
	if f&16 != 0 {
		goto bb
	}
	bo = 0
	az = f & 1
	if az != 0 {
		R = t
		g = u
		H = az
		v = bo
		goto c
	}
	aA = az
	aB = bo
	goto K
bb:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = base.B2i32(f&1024 == 0)
	if f&1024 == 0 {
		R = dY
		g = u
		H = f
		v = bm
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	R = bn
	g = u
	H = f
	v = bm + bn
	goto c
L:
	d0 = m.G1
	if d0 == 2 {
		goto bc
	}
	ad = c
	ae = 1
bd:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto be
	}
	bq = 0
bf:
	if base.B2i32(d7 == 0)|base.B2i32(bq == 0) != 0 {
		goto bg
	}
	br = ae
bh:
	eh = m.G1
	if eh == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	es = m.G1
	if es == 1 {
		i = t
		j = u
		k = aA
		l = aB
		p = aS
		n = Q
		o = 2
		goto a
	}
	bt = aC
	goto M
bc:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ad = d5
	ae = d6
	goto bd
bj:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ae
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	aC = 0
	goto g
be:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bq = ee
	goto bf
bg:
	m.StepsLeft = b - 1
	ef = Fn2203(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bj
	}
	br = ef
	goto bh
bi:
	if br != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		aC = ei
		goto g
	}
	aC = 0
	goto g
N:
	eu = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = eu
	goto O
P:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	af = base.B2i32(ew&144 == 0)
	W = base.I64_extend_i32_s(v) << (uint(base.I64_extend_i32_u(base.B2i32(1 < uint32(Q)))) % 64)
	goto Q
R:
	bv = ex
	goto S
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto bk
	}
bl:
	e3 = m.G1
	if e3 == 0 {
		goto bm
	}
	goto U
bk:
	bw = 0
	ez = m.G1
	if ez == 2 {
		goto bn
	}
	I = g
	aT = W
bo:
	eF = m.G1
	if eF == 2 {
		goto bp
	}
	by = bw
bq:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto br
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	bz = base.B2i32(eO&144 == 0)
bs:
	if bz != 0 {
		goto bt
	}
	bA = 1
bu:
	aD = 0
	eP = m.G1
	if base.B2i32(eP == aD)|base.B2i32(by == aD) != 0 {
		goto bv
	}
	bB = aD
bw:
	if bB != 0 {
		goto bx
	}
by:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
k:
	e2 = m.G1
	if e2 == 1 {
		i = af
		j = g
		k = H
		l = v
		p = W
		n = Q
		o = 3
		goto a
	}
	goto bl
bn:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 12
	eD = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bx)))
	hJ = *(*int64)(unsafe.Add(a, uint32(bx)+4))
	I = eE
	aT = hJ
	goto bo
bA:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = I
	*(*int64)(unsafe.Add(a, uint32(bC)+4)) = aT
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	goto k
bp:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	by = eL
	goto bq
br:
	bz = bw
	goto bs
bt:
	bA = eM
	goto bu
bv:
	bB = bA
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2259(m, I)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bA
	}
	goto by
bz:
	eS = 4
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(eS)
	*(*int64)(unsafe.Add(a, uint32(I))) = aT
	goto k
bm:
	m.StepsLeft = b
	return
V:
	e5 = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(e5)
	*(*int64)(unsafe.Add(a, uint32(g))) = W
	m.StepsLeft = b
	return
X:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ag = h & 2
	w = bG
	x = base.B2i32(1 < uint32(bG))
	goto Y
Z:
	if x != 0 {
		ak = S
		aK = ag
		z = h
		aV = aq
		goto am
	}
	aE = base.B2i32(ag == 0)
	goto aa
ab:
	if aE != 0 {
		goto bB
	}
	if w == 1 {
		e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		T = h
		y = e9
		goto d
	}
bB:
	if h&16 != 0 {
		goto bC
	}
	bJ = 0
	aF = h & 1
	if aF != 0 {
		T = aF
		y = bJ
		goto d
	}
	aG = bJ
	aH = aF
	goto ac
bC:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = base.B2i32(h&1024 == 0)
	if h&1024 == 0 {
		T = fa
		y = bH
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	T = bI
	y = bI + bH
	goto d
ad:
	fc = m.G1
	if fc == 2 {
		goto bD
	}
	ah = c
	ai = 1
bE:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bF
	}
	bL = 0
bG:
	if base.B2i32(fj == 0)|base.B2i32(bL == 0) != 0 {
		goto bH
	}
	bM = ai
bI:
	ft = m.G1
	if ft == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fE = m.G1
	if fE == 1 {
		i = S
		j = aG
		k = aH
		l = w
		p = aq
		n = x
		o = 4
		goto a
	}
	bO = aI
	goto ae
bD:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 8
	fg = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(bK)))
	fi = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ah = fh
	ai = fi
	goto bE
bK:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ah
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ai
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 8
	aI = 0
	goto h
bF:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bL = fq
	goto bG
bH:
	m.StepsLeft = b - 1
	fr = Fn2203(m, ah, ai)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bK
	}
	bM = fr
	goto bI
bJ:
	if bM != 0 {
		fu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		aI = fu
		goto h
	}
	aI = 0
	goto h
af:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+17)))
	aj = base.B2i32(fG&144 == 0)
	J = bP
	X = base.I64_extend_i32_s(y)
	goto ag
ah:
	bQ = fH
	goto ai
aj:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 5) != 0 {
		goto bL
	}
bM:
	gd = m.G1
	if gd == 0 {
		goto bN
	}
	goto ak
bL:
	bR = 0
	fJ = m.G1
	if fJ == 2 {
		goto bO
	}
	K = J
	aU = X
bP:
	fP = m.G1
	if fP == 2 {
		goto bQ
	}
	bT = bR
bR:
	fW = m.G1
	fX = m.G1
	if fX != 0 {
		goto bS
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	bU = base.B2i32(fY&144 == 0)
bT:
	if bU != 0 {
		goto bU
	}
	bV = 1
bV:
	aJ = 0
	fZ = m.G1
	if base.B2i32(fZ == aJ)|base.B2i32(bT == aJ) != 0 {
		goto bW
	}
	bW = aJ
bX:
	if bW != 0 {
		goto bY
	}
bZ:
	f1 = m.G1
	if f1 == 0 {
		goto b0
	}
l:
	gc = m.G1
	if gc == 1 {
		i = aj
		j = y
		k = J
		l = w
		p = X
		n = x
		o = 5
		goto a
	}
	goto bM
bO:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 12
	fN = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(bS)))
	hK = *(*int64)(unsafe.Add(a, uint32(bS)+4))
	K = fO
	aU = hK
	goto bP
b1:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = K
	*(*int64)(unsafe.Add(a, uint32(bX)+4)) = aU
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	goto l
bQ:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bT = fV
	goto bR
bS:
	bU = bR
	goto bT
bU:
	bV = fW
	goto bV
bW:
	bW = bV
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn2259(m, K)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto b1
	}
	goto bZ
b0:
	f2 = 4
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(f2)
	*(*int64)(unsafe.Add(a, uint32(K))) = aU
	goto l
bN:
	m.StepsLeft = b
	return
al:
	gf = 4
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(gf)
	*(*int64)(unsafe.Add(a, uint32(J))) = X
	m.StepsLeft = b
	return
an:
	aL = aK
	goto ao
ap:
	if aL == 0 {
		goto b2
	}
	if z&16 != 0 {
		goto b3
	}
	b0 = 0
	aM = z & 1
	if aM != 0 {
		U = aM
		A = b0
		goto e
	}
	aN = b0
	aO = aM
	goto aq
b2:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = z
	A = gi
	goto e
b3:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gj = base.B2i32(z&1024 == 0)
	if z&1024 == 0 {
		U = gj
		A = bY
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = bZ
	A = bZ + bY
	goto e
ar:
	b1 = 2
	gl = m.G1
	if gl == b1 {
		goto b4
	}
	al = c
	am = b1
b5:
	gt = m.G1
	gu = m.G1
	if gu == 2 {
		goto b6
	}
	b3 = 0
b7:
	if base.B2i32(gt == 0)|base.B2i32(b3 == 0) != 0 {
		goto b8
	}
	b4 = am
b9:
	gD = m.G1
	if gD == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gO = m.G1
	if gO == 1 {
		i = ak
		j = aN
		k = aO
		l = w
		p = aV
		n = x
		o = 6
		goto a
	}
	b6 = aP
	goto as
b4:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(b2)))
	gs = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	al = gr
	am = gs
	goto b5
cb:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = al
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = am
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 8
	aP = 0
	goto i
b6:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	b3 = gA
	goto b7
b8:
	m.StepsLeft = b - 1
	gB = Fn2203(m, al, am)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto cb
	}
	b4 = gB
	goto b9
ca:
	if b4 != 0 {
		gE = *(*int32)(unsafe.Add(a, uint32(al)+12))
		aP = gE
		goto i
	}
	aP = 0
	goto i
at:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+17)))
	an = base.B2i32(gQ&144 == 0)
	L = b7
	Y = base.I64_extend_i32_s(A)
	goto au
av:
	b8 = gR
	goto aw
ax:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 7) != 0 {
		goto cc
	}
cd:
	hn = m.G1
	if hn == 0 {
		goto ce
	}
	goto ay
cc:
	b9 = 0
	gT = m.G1
	if gT == 2 {
		goto cf
	}
	N = L
	aW = Y
cg:
	gZ = m.G1
	if gZ == 2 {
		goto ch
	}
	cb = b9
ci:
	g6 = m.G1
	g7 = m.G1
	if g7 != 0 {
		goto cj
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	cc = base.B2i32(g8&144 == 0)
ck:
	if cc != 0 {
		goto cl
	}
	cd = 1
cm:
	aQ = 0
	g9 = m.G1
	if base.B2i32(g9 == aQ)|base.B2i32(cb == aQ) != 0 {
		goto cn
	}
	ce = aQ
co:
	if ce != 0 {
		goto cp
	}
cq:
	hb = m.G1
	if hb == 0 {
		goto cr
	}
m:
	hm = m.G1
	if hm == 1 {
		i = an
		j = A
		k = L
		l = w
		p = Y
		n = x
		o = 7
		goto a
	}
	goto cd
cf:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(ca)))
	hL = *(*int64)(unsafe.Add(a, uint32(ca)+4))
	N = gY
	aW = hL
	goto cg
cs:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	*(*int64)(unsafe.Add(a, uint32(cf)+4)) = aW
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	goto m
ch:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cb = g5
	goto ci
cj:
	cc = b9
	goto ck
cl:
	cd = g6
	goto cm
cn:
	ce = cd
	goto co
cp:
	m.StepsLeft = b - 1
	Fn2259(m, N)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto cs
	}
	goto cq
cr:
	hc = 4
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(hc)
	*(*int64)(unsafe.Add(a, uint32(N))) = aW
	goto m
ce:
	m.StepsLeft = b
	return
az:
	hp = 4
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(L))) = Y
	m.StepsLeft = b
	return
aB:
	ap = ch
	cl = ao
	goto aC
aD:
	cm = hq
	goto aE
aF:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 8) != 0 {
		goto ct
	}
cu:
	hv = m.G1
	if hv == 0 {
		goto cv
	}
	goto aG
ct:
	m.StepsLeft = b - 1
	Fn2259(m, ap)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		i = ao
		j = cg
		k = ap
		l = ci
		p = cn
		n = cj
		o = 8
		goto a
	}
	goto cu
cv:
	m.StepsLeft = b
	return
aH:
	hx = 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+16)) = uint16(hx)
	goto aI
}
func Fn3489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bQ, bR, bS, bT, bU, e, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var f, aZ, u, a0, a1, aj, O, a2, P, b4, b5, b6, b7, b8, b9, ca int32
	var k, cb, cc, ak, al, a3, i, c, Q, v, cd, R, S, ce, a4, a5 int32
	var cf, am, an, ao, ap, cg, a6, a7, ch, ci, a8, T, w, d, cj, a9 int32
	var aq, j, ck, ba, bb, U, V, cl, bc, bd, cm, be, bf, ar, as, cn int32
	var at, co, cp, bg, bh, bi, l, cq, bj, n, W, cr, cs, ct, bk, bl int32
	var bm, bn, au, av, aw, ax, o, cu, bo, x, ay, az, X, bp, Y, y int32
	var Z, bq, aA, z, br, A, bs, aB, aa, aC, bt, bu, ab, cv, bv, bw int32
	var aD, aE, aF, ac, aG, ad, aH, ae, bx, aI, af, ag, aJ, ah, B, p int32
	var q, C, cw, cx, cy, aK, cz, aL, aM, cA, aN, by, cB, aO, ai, cC int32
	var bz, cD, cE, cF, cG, cH, bA, cI, r, cJ, cK, cL, cM, cN, cO, cP int32
	var bB, cQ, cR, cS, bC, bD, aP, cT, bE, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, bF, c3, c4, c5, c6, c7, D, aQ, aR, aS, aT, aU, c8, c9 int32
	var bG, da, s, bH, bI, db, bJ, dc, dd, de, df, dg, bK, dh, t, di int32
	var dj, dk, dl, dm, dn, do, bL, dp, dq, dr, bM, bN, aV, ds, bO, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, bP, dC, dD, dE, dF, dG, dH, dI int32
	var aW, dJ, dK, dL, E, F, G, H, I, J, K, L, N, dM, dN, dO int32
	var dP, dQ, dR, g, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, aX, d2, aY int64
	h = 0
	bQ = m.G1
	if bQ == 2 {
		goto n
	}
	f = l0
	aZ = l1
	u = l2
	a0 = h
	a1 = h
	aj = h
	O = h
	a2 = h
	P = h
o:
	b4 = m.G1
	if b4 == 2 {
		goto p
	}
	k = h
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	i = aZ
	c = a0
	Q = a1
	v = a2
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	ao = Q
	ap = aj
u:
	cg = m.G1
	a6 = 0
	if base.B2i32(cg == a6)|base.B2i32(k == a6) != 0 {
		goto v
	}
	a8 = v
w:
	T = ao
	w = ap
	d = a8
c:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	aq = i
	j = u
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	U = aq
	V = T
A:
	cl = m.G1
	if cl == 0 {
		goto B
	}
	ar = U
	as = V
C:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	bg = P
E:
	bh = ar
	bi = as
	l = bg
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	bl = bh
	bm = j
	bn = O
H:
	au = bl
	av = bm
	aw = bi
	ax = w
	o = bn
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto I
	}
	ah = au
	B = av
	p = aw
	q = ax
	C = o
J:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
	aK = ah
L:
	cz = m.G1
	if cz == 0 {
		goto M
	}
	aM = aK
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	aO = f
	ai = B
P:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(k == 3) != 0 {
		goto Q
	}
R:
	c7 = m.G1
	if c7 == 0 {
		goto a
	}
	D = aO
	aQ = aM
	aR = ai
	aS = p
	aT = q
	aU = C
f:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+17)))
	s = bG
	bH = base.B2i32(da&144 == 0)
T:
	if bH != 0 {
		goto U
	}
	bI = 1
V:
	if bI != 0 {
		goto W
	}
X:
	dH = m.G1
	if dH == 0 {
		goto Y
	}
	aW = s
Z:
	dJ = m.G1
	if dJ == 0 {
		goto aa
	}
a:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
n:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 36
	bU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bV
	aZ = b3
	u = bW
	a0 = bX
	a1 = bY
	aj = bZ
	O = b0
	a2 = b1
	P = b2
	goto o
b:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = N
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = L
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 36
	m.StepsLeft = b
	return
p:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	k = ca
	goto q
r:
	cc = m.G0
	ak = cc - 16
	m.G0 = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = al
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	i = a3
	c = ak
	Q = base.B2i32(a3 == al)
	v = al
	goto s
t:
	if Q != 0 {
		T = Q
		w = aj
		d = v
		goto c
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	S = 514
	ce = base.B2i32(R&S != S)
	if R&S != S {
		am = ce
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	a5 = base.B2i32(a4 != 1)
	if a4 != 1 {
		am = a5
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = R
	w = a5
	d = cf
	goto c
g:
	an = R & 1
	if an != 0 {
		T = an
		w = am
		d = v
		goto c
	}
	ao = an
	ap = am
	goto u
v:
	a7 = 1
	m.StepsLeft = b - 1
	ch = Fn2203(m, i, a7)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == a7 {
		E = f
		F = i
		G = u
		H = ao
		I = ap
		J = O
		K = v
		L = P
		N = 0
		goto b
	}
	a8 = ch
	goto w
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = base.B2i32(a9 == 0)
	j = a9
	goto y
z:
	if aq != 0 {
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	bb = 514
	U = ba
	V = base.B2i32(ba&bb != bb)
	goto A
B:
	if V != 0 {
		be = V
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	bd = base.B2i32(bc != 1)
	if bc != 1 {
		be = bd
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = U
	bi = bd
	l = cm
	goto F
h:
	bf = U & 1
	if bf != 0 {
		goto a
	}
	ar = bf
	as = be
	goto C
D:
	at = 1
	m.StepsLeft = b - 1
	co = Fn2203(m, j, at)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == at {
		E = f
		F = ar
		G = j
		H = as
		I = w
		J = O
		K = d
		L = P
		N = at
		goto b
	}
	bg = co
	goto E
G:
	if d == 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	bj = 0
	n = bj
	W = bj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = base.B2i32(n == 186)
	if n == 186 {
		bk = cr
		goto i
	}
	cs = base.B2i32(n == 22)
	if n == 22 {
		bk = cs
		goto i
	}
	m.StepsLeft = b - 1
	dV = Fn2398(m, W+d, c+8)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ct
	W = W + base.I32_wrap_i64(dV)
	goto ad
ae:
	bl = bk
	bm = n
	bn = W
	goto H
i:
	goto ae
I:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	x = o + d
	ay = bo
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dW = Fn2398(m, ay+x, c+12)
	a = m.M
	b = m.StepsLeft
	az = ay + base.I32_wrap_i64(dW)
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X&-2 == 184 {
		ay = az
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	bp = base.B2i32(X != 22)
	if bp == 0 {
		goto ag
	}
	A = X
	bs = az
	aB = bp
ah:
	aa = bs + o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	aC = base.B2i32(A == 120)
	if aC == 0 {
		goto ai
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	ab = bu
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	dY = Fn2398(m, aa+d+ab, c+12)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 4294967293 < uint32(cv-186) {
		ab = base.I32_wrap_i64(dY) + ab
		goto aj
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	bw = ab + aa
	aD = d + bw
	aE = bv
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dZ = Fn2398(m, aE+aD, c+12)
	a = m.M
	b = m.StepsLeft
	aF = aE + base.I32_wrap_i64(dZ)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac&-2 == 184 {
		aE = aF
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	if ac != 22 {
		ag = ac
		aJ = aF
		goto j
	}
	aG = aF
	ad = 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d0 = Fn2398(m, aG+aD, c+12)
	a = m.M
	b = m.StepsLeft
	aH = aG + base.I32_wrap_i64(d0)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch ae - 22 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if ae != 186 {
		aI = ae
		af = ad
		goto d
	}
	ag = ae
	aJ = aH
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = ag
	B = aJ
	p = aD
	q = c + 4
	C = bw
	goto J
ag:
	Y = az
	y = 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dX = Fn2398(m, Y+x, c+12)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch Z - 22 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	if Z == 186 {
		D = f
		aQ = Z
		aR = Y
		aS = x
		aT = y
		aU = o
		goto f
	}
	aA = Z
	z = y
k:
	br = base.I32_wrap_i64(dX) + Y
	if 0 < z {
		Y = br
		y = z
		goto ao
	}
	A = aA
	bs = br
	aB = z
	goto ah
aq:
	bq = 22
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	aA = bq
	z = y - 1
	goto k
ap:
	aA = 22
	z = y + 1
	goto k
ai:
	bt = base.B2i32(A != 186)
	if A != 186 {
		au = bt
		av = aC
		aw = x
		ax = aB
		o = aa
		goto e
	}
	D = f
	aQ = bt
	aR = aC
	aS = x
	aT = aB
	aU = aa
	goto f
ar:
	ag = aI
	aJ = aH
	goto j
d:
	if 0 < af {
		aG = aH
		ad = af
		goto al
	}
	goto ar
an:
	bx = 22
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	aI = bx
	af = ad - 1
	goto d
am:
	aI = 22
	af = ad + 1
	goto d
K:
	m.StepsLeft = b - 1
	cx = Fn3483(m, f, ah, p, B, l, q)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		E = f
		F = ah
		G = B
		H = p
		I = q
		J = C
		K = d
		L = l
		N = 2
		goto b
	}
	aK = cx
	goto L
M:
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL != 0 {
		au = aL
		av = B
		aw = p
		ax = q
		o = C
		goto e
	}
	aM = aL
	goto N
O:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	cB = base.B2i32(by&144 == 0)
	if by&144 == 0 {
		aW = aN
		goto Z
	}
	aO = cB
	ai = aN
	goto P
Q:
	bz = 0
	cD = m.G1
	if cD == 2 {
		goto as
	}
	r = ai
	aX = 1
at:
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	bB = bz
av:
	cQ = m.G1
	cR = m.G1
	if cR != 0 {
		goto aw
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	bC = base.B2i32(cS&144 == 0)
ax:
	if bC != 0 {
		goto ay
	}
	bD = 1
az:
	aP = 0
	cT = m.G1
	if base.B2i32(cT == aP)|base.B2i32(bB == aP) != 0 {
		goto aA
	}
	bE = aP
aB:
	if bE != 0 {
		goto aC
	}
aD:
	cV = m.G1
	if cV == 0 {
		goto aE
	}
l:
	c6 = m.G1
	if c6 == 1 {
		E = aO
		F = aM
		G = ai
		H = p
		I = q
		J = C
		K = d
		L = l
		N = 3
		goto b
	}
	goto R
as:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(bA)))
	d1 = *(*int64)(unsafe.Add(a, uint32(bA)+4))
	r = cI
	aX = d1
	goto at
aF:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = r
	*(*int64)(unsafe.Add(a, uint32(bF)+4)) = aX
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	goto l
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bB = cP
	goto av
aw:
	bC = bz
	goto ax
ay:
	bD = cQ
	goto az
aA:
	bE = bD
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2259(m, r)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aF
	}
	goto aD
aE:
	cW = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(cW)
	*(*int64)(unsafe.Add(a, uint32(r))) = aX
	goto l
S:
	s = aR
	bH = D
	goto T
U:
	bI = c8
	goto V
W:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(k == 4) != 0 {
		goto aG
	}
aH:
	dG = m.G1
	if dG == 0 {
		goto a
	}
	goto X
aG:
	bJ = 0
	dc = m.G1
	if dc == 2 {
		goto aI
	}
	t = s
	aY = 0
aJ:
	di = m.G1
	if di == 2 {
		goto aK
	}
	bL = bJ
aL:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto aM
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	bM = base.B2i32(dr&144 == 0)
aN:
	if bM != 0 {
		goto aO
	}
	bN = 1
aP:
	aV = 0
	ds = m.G1
	if base.B2i32(ds == aV)|base.B2i32(bL == aV) != 0 {
		goto aQ
	}
	bO = aV
aR:
	if bO != 0 {
		goto aS
	}
aT:
	du = m.G1
	if du == 0 {
		goto aU
	}
m:
	dF = m.G1
	if dF == 1 {
		E = D
		F = aQ
		G = s
		H = aS
		I = aT
		J = aU
		K = d
		L = l
		N = 4
		goto b
	}
	goto aH
aI:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(bK)))
	d2 = *(*int64)(unsafe.Add(a, uint32(bK)+4))
	t = dh
	aY = d2
	goto aJ
aV:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = t
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = aY
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 12
	goto m
aK:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bL = do
	goto aL
aM:
	bM = bJ
	goto aN
aO:
	bN = dp
	goto aP
aQ:
	bO = bN
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2259(m, t)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aV
	}
	goto aT
aU:
	dv = 4
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(dv)
	*(*int64)(unsafe.Add(a, uint32(t))) = aY
	goto m
Y:
	dI = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(dI)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto a
aa:
	dK = 4
	*(*uint16)(unsafe.Add(a, uint32(aW)+16)) = uint16(dK)
	*(*int64)(unsafe.Add(a, uint32(aW))) = 1
	goto a
ab:
	m.G0 = c + 16
	goto ac
}
func Fn3641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bo, bp, bq, br, bs, e, bt, bu, bv, bw, bx, by, bz, bA, l int32
	var c, ah, aJ, ai, aK, aL, aM, bB, bC, bD, bE, bF, bG, bH, n, bI int32
	var aN, aO, f, aj, g, bJ, aP, ak, o, bK, s, Q, p, bL, aQ, aR int32
	var aS, aT, bM, bN, F, G, H, bO, aU, bP, aV, bQ, bR, R, bS, aW int32
	var S, bT, bU, bV, aX, bW, T, bX, aY, aZ, a0, bY, U, al, am, V int32
	var bZ, b0, b1, a1, b2, a2, an, ao, ap, aq, ar, b3, b4, t, a3, a4 int32
	var u, d, b5, a5, a6, a7, W, b6, as, X, h, b7, b8, i, I, b9 int32
	var a8, ca, cb, cc, Y, cd, a9, at, ce, cf, cg, ch, Z, ci, ba, au int32
	var av, cj, bb, bc, J, K, aa, L, ck, bd, cl, ab, cm, cn, ac, co int32
	var cp, cq, aw, cr, cs, ct, cu, cv, be, bf, bg, ax, cw, cx, ay, cy int32
	var cz, cA, az, aA, aB, cB, bh, aC, ad, bi, aD, cC, bj, bk, ae, cD int32
	var q, cE, r, aE, cF, bl, N, cG, v, w, x, y, z, A, B, C int32
	var cH, cI, cJ, cK, cL, cM, j, cN, cO, cP int32
	var cQ, D, O, bm, aF, aG, aH, cR, bn, P, af, aI, ag, cS, cT, cU int64
	var cV, cW, cX, cY, E int64
	_, _ = cs, cu
	k = 0
	bo = m.G1
	if bo == 2 {
		goto f
	}
	l = l0
	c = l1
	ah = k
	aJ = k
	ai = k
	aK = k
	aL = k
	D = 0
	aM = k
g:
	bB = m.G1
	if bB == 2 {
		goto h
	}
	n = k
i:
	bI = m.G1
	if bI == 0 {
		goto j
	}
	f = aK
	aj = aL
	g = aM
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	ak = aJ
	o = aj
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	F = ah
	G = ak
	H = ai
o:
	bO = m.G1
	if G != 0 {
		goto p
	}
	aU = 1
q:
	if aU != 0 {
		goto r
	}
	S = G
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	O = D
u:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	T = f
w:
	bX = m.G1
	if T != 0 {
		goto x
	}
	aY = 1
y:
	if aY == 0 {
		t = l
		a3 = F
		a4 = S
		u = H
		d = T
		aH = O
		goto z
	}
	aZ = S
	a0 = T
	bm = O
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	U = F
	al = aZ
	am = H
	V = a0
	aF = bm
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	a2 = l
E:
	an = a2
	ao = U
	ap = al
	aq = am
	ar = V
	aG = aF
c:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	t = an
	a3 = ao
	a4 = ap
	u = aq
	d = ar
	aH = aG
z:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	as = a3
	X = a4
	h = o
	P = aH
H:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	i = as
	I = X
J:
	b9 = m.G1
	if I != 0 {
		goto K
	}
	a8 = 1
L:
	if a8 != 0 {
		goto M
	}
	at = I
N:
	ce = m.G1
	if ce != 0 {
		goto O
	}
	af = base.I64_extend_i32_u(i)
P:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
	Z = u
R:
	ci = m.G1
	if Z != 0 {
		goto S
	}
	ba = 1
T:
	if ba == 0 {
		az = c
		aA = i
		aB = Z
		goto U
	}
	au = at
	av = Z
	aI = af
V:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	bc = c
X:
	J = bc
	K = i
	aa = au
	L = av
	ag = aI
d:
	ck = m.G1
	if ck == 0 {
		goto Y
	}
	ab = t
Z:
	cm = m.G1
	if cm == 0 {
		goto aa
	}
	ac = ab
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 4) != 0 {
		goto ac
	}
	aw = K
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	bf = ac
af:
	bg = bf
	ax = aw
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	ay = bg
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 5) != 0 {
		goto aj
	}
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	az = J
	aA = ax
	aB = L
U:
	cB = m.G1
	if cB == 0 {
		goto am
	}
an:
	N = d
b:
	cG = m.G1
	if cG == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 40
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = bt
	c = bA
	ah = bu
	aJ = bv
	ai = bw
	aK = bx
	aL = by
	D = cQ
	aM = bz
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = C
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 40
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
	n = bH
	goto i
j:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = 0
	f = aO
	aj = base.B2i32(aN == aO)
	g = aN
	goto k
l:
	if aj != 0 {
		N = f
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = base.B2i32(aP <= 0)
	o = aP
	goto m
n:
	if ak == 0 {
		goto ap
	}
	aS = ah
	aT = ai
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if bM != 0 {
		N = f
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, _consts[40]))
	F = aS
	G = bN
	H = aT
	goto o
ap:
	s = c + 40
	Q = o
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(s-4)))
	if p <= 0 {
		goto e
	}
	if p == g {
		U = s
		al = Q
		am = p
		V = f
		aF = D
		goto C
	}
	if p != g-1 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if p == bL {
		an = l
		ao = s
		ap = Q
		aq = p
		ar = f
		aG = D
		goto c
	}
e:
	aQ = s + 12
	aR = Q - 1
	if aR != 0 {
		s = aQ
		Q = aR
		goto ar
	}
	aS = aQ
	aT = p
	goto aq
p:
	aU = bO
	goto q
r:
	bP = m.G1
	aV = 0
	if base.B2i32(bP == aV)|base.B2i32(n == aV) != 0 {
		goto as
	}
	R = G
at:
	bS = m.G1
	if R != 0 {
		goto au
	}
	aW = 1
av:
	if aW == 0 {
		aZ = R
		a0 = f
		bm = D
		goto A
	}
	S = R
	goto s
as:
	m.StepsLeft = b - 1
	bQ = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		v = l
		w = c
		x = F
		y = G
		z = H
		A = f
		B = o
		E = D
		C = 0
		goto a
	}
	R = bQ
	goto at
au:
	aW = bS
	goto av
t:
	O = base.I64_extend_i32_s(o)*12 + 56
	goto u
v:
	m.StepsLeft = b - 1
	bV = Fn2194(m, O)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bW = m.G1
	if bW == aX {
		v = l
		w = c
		x = F
		y = S
		z = H
		A = f
		B = o
		E = O
		C = aX
		goto a
	}
	T = bV
	goto w
x:
	aY = bX
	goto y
B:
	if o < -4 {
		N = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 7
	m.StepsLeft = b
	return 0
D:
	b0 = base.B2i32(g != 1)
	if g != 1 {
		an = b0
		ao = U
		ap = al
		aq = am
		ar = V
		aG = aF
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	b2 = base.B2i32(a1 == 0)
	if a1 == 0 {
		N = V
		goto b
	}
	a2 = b2
	goto E
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
	m.StepsLeft = b
	return c
G:
	a5 = base.I32_wrap_i64(aH)
	if a5 != 0 {
		goto aw
	}
ax:
	cR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cR
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	a7 = 63
	if a7 <= a6 {
		goto ay
	}
	W = a6
az:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W + 1
	bn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+44))
	as = W
	X = b6
	h = d + W*12 + 32
	P = bn
	goto H
aw:
	base.MemoryFill(m, d, int32(0), a5)
	goto ax
ay:
	W = a7
	goto az
I:
	if X != 0 {
		J = c
		K = as
		aa = X
		L = u
		ag = P
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[40]))
	i = g * 56
	I = b8
	goto J
K:
	a8 = b9
	goto L
M:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto aA
	}
	Y = I
aB:
	cd = m.G1
	if Y != 0 {
		goto aC
	}
	a9 = 1
aD:
	if a9 == 0 {
		au = Y
		av = u
		aI = P
		goto V
	}
	at = Y
	goto N
aA:
	m.StepsLeft = b - 1
	cb = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = t
		w = c
		x = i
		y = I
		z = u
		A = d
		B = h
		E = P
		C = 2
		goto a
	}
	Y = cb
	goto aB
aC:
	a9 = cd
	goto aD
O:
	af = P
	goto P
Q:
	m.StepsLeft = b - 1
	cg = Fn2194(m, af)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		v = t
		w = c
		x = i
		y = at
		z = u
		A = d
		B = h
		E = af
		C = 3
		goto a
	}
	Z = cg
	goto R
S:
	ba = ci
	goto T
W:
	bb = base.B2i32(i == 0)
	if i == 0 {
		J = bb
		K = i
		aa = au
		L = av
		ag = aI
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = 7
	bc = bb
	goto X
Y:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bd
	cl = *(*int32)(unsafe.Add(a, _consts[24]))
	ab = base.B2i32(cl == bd)
	goto Z
aa:
	if ab != 0 {
		bg = ab
		ax = K
		goto ag
	}
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = cn
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		v = ac
		w = J
		x = K
		y = aa
		z = L
		A = d
		B = h
		E = ag
		C = 4
		goto a
	}
	aw = cp
	goto ad
ae:
	cs = 28479688
	ct = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ct - aw
	cu = 28479724
	cv = *(*int32)(unsafe.Add(a, _consts[27]))
	be = cv - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = be
	bf = be
	goto af
ah:
	cx = *(*int32)(unsafe.Add(a, _consts[28]))
	ay = cx
	goto ai
aj:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		v = ay
		w = J
		x = ax
		y = aa
		z = L
		A = d
		B = h
		E = ag
		C = 5
		goto a
	}
	goto ak
al:
	m.StepsLeft = b
	return 0
am:
	if aA != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aB
	bh = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if 0 < bh {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	goto an
aE:
	base.MemoryFill(m, aB, int32(0), aA)
	goto aF
aG:
	aC = bh
	ad = k
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = aC - 1
	aD = az + 32 + bi*12
	cC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if 0 < cC {
		goto aJ
	}
	bl = ad
aK:
	if 2 <= uint32(aC) {
		aC = bi
		ad = bl
		goto aI
	}
	goto aH
aJ:
	bj = 0
	bk = bj
	ae = bj
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = ae + (cD + ad*56)
	cE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	r = cE + ae
	cS = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cY
	aE = bk + 1
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE < cF {
		bk = aE
		ae = ae + 56
		goto aL
	}
	bl = aE + ad
	goto aK
ao:
	m.StepsLeft = b
	return N
}
func Fn3682(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bB, bC, bD, bE, bF, i, bG, bH, bI, bJ, bK, bL, bM, bN, c int32
	var aF, x, aj, aG, F, aH, y, bO, bP, bQ, bR, bS, bT, bU, g, bV int32
	var bW, aI, aJ, G, d, e, bX, ak, aK, H, I, bY, aL, J, al, bZ int32
	var aM, aN, z, aO, v, A, aP, b0, aQ, K, t, b1, b2, L, b3, b4 int32
	var N, b5, aR, b6, b7, am, b8, b9, ca, cb, cc, aS, aT, aU, an, cd int32
	var ce, O, cf, aV, cg, ch, ci, aW, aX, B, cj, aY, P, aZ, a0, a1 int32
	var a2, a3, Q, R, S, T, ck, cl, U, cm, cn, V, co, cp, cq, ao int32
	var cr, cs, ct, cu, cv, a4, a5, a6, ap, cw, cx, W, cy, cz, a7, a8 int32
	var a9, ba, bb, cA, bc, X, aq, Y, Z, cB, bd, aa, f, cC, be, ar int32
	var ab, cD, bf, as, bg, bh, w, at, cE, cF, bi, ac, au, cG, bj, bk int32
	var bl, u, ad, cH, cI, cJ, j, ae, cK, cL, af, cM, cN, cO, av, cP int32
	var cQ, cR, cS, cT, bm, bn, bo, ag, cU, cV, C, cW, cX, cY, bp, cZ int32
	var c0, bq, D, aw, br, ax, c1, ah, bs, bt, bu, ay, bv, bw, bx, by int32
	var c2, az, c3, ai, bz, aA, aB, aC, aD, aE, c4, bA, c5, c6, c7, c8 int32
	var c9, da, db, dc, k, l, n, o, p, q, r, dd, de, df, dg, dh int32
	var di, s, dj, dk, dl int32
	var E int64
	_, _, _, _, _, _ = b9, cb, cs, cu, cQ, cS
	h = 0
	bB = m.G1
	if bB == 2 {
		goto b
	}
	c = l0
	aF = h
	x = h
	aj = h
	aG = h
	F = h
	aH = h
	y = h
c:
	bO = m.G1
	if bO == 2 {
		goto d
	}
	g = h
e:
	bV = m.G1
	if bV == 0 {
		goto f
	}
	G = aF
	d = aG
	e = aH
g:
	bX = m.G1
	if bX == 0 {
		goto h
	}
	H = G
	I = aj
i:
	bY = m.G1
	if bY == 0 {
		goto j
	}
	J = H
	al = F
k:
	bZ = m.G1
	if bZ == 0 {
		goto l
	}
	aM = J
	aN = I
m:
	z = aM
	aO = x
	v = aN
	A = al
	aP = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	K = aO
	t = aP
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	L = K
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	N = L
t:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(g == aR) != 0 {
		goto u
	}
	am = A
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	aT = N
x:
	aU = aT
	an = am
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	O = aU
A:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	aW = an
E:
	aX = O
	B = aW
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	a0 = z
	a1 = aX
	a2 = v
H:
	a3 = a0
	Q = a1
	R = a2
	S = B
	T = t
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	U = a3
K:
	cm = m.G1
	if cm == 0 {
		goto L
	}
	V = U
M:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	ao = R
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	a5 = V
Q:
	a6 = a5
	ap = ao
R:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	W = a6
T:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
V:
	a7 = W
	a8 = Q
	a9 = ap
	ba = S
	bb = T
W:
	cA = m.G1
	if cA == 0 {
		goto X
	}
Y:
	bc = a7
	X = a8
	aq = a9
	Y = ba
	Z = bb
Z:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	aa = bc
	f = d
ab:
	cC = m.G1
	if cC == 0 {
		goto ac
	}
	ar = aa
	ab = aq
ad:
	cD = m.G1
	if cD == 0 {
		goto ae
	}
	bf = Y
af:
	as = ar
	bg = X
	bh = ab
	w = bf
	at = Z
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	ac = bg
	au = bh
ai:
	cG = m.G1
	if ac != 0 {
		goto aj
	}
	bj = 1
ak:
	if bj != 0 {
		goto al
	}
	D = as
	aw = ac
	br = au
	ax = at
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	bt = br
	bu = w
ao:
	ay = D
	bv = aw
	bw = bt
	bx = bu
	by = ax
ap:
	c2 = m.G1
	if c2 == 0 {
		goto aq
	}
	bz = bw
ar:
	aA = ay
	aB = bv
	aC = bz
	aD = bx
	aE = by
as:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
au:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 6) != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 7) != 0 {
		goto ax
	}
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 32
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bG
	aF = bN
	x = bH
	aj = bM
	aG = bI
	F = bJ
	aH = bK
	y = bL
	goto c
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
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = q
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 32
	m.StepsLeft = b
	return 0
d:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto e
f:
	bW = m.G0
	aI = bW - 48
	m.G0 = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	G = base.B2i32(aJ == 0)
	d = aJ
	e = aI
	goto g
h:
	if G != 0 {
		bc = G
		X = x
		aq = aj
		Y = F
		Z = y
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak - aK
	H = base.B2i32(aK < ak)
	I = ak
	goto i
j:
	if H != 0 {
		a7 = H
		a8 = x
		a9 = I
		ba = F
		bb = y
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = base.B2i32(aL <= 0)
	al = aL
	goto k
l:
	if J != 0 {
		a3 = J
		Q = x
		R = I
		S = al
		T = y
		goto I
	}
	aM = 0
	aN = d + 40
	goto m
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	K = base.B2i32(aQ == 0)
	t = aQ
	goto p
q:
	if K != 0 {
		aX = K
		B = A
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[24]))
	L = base.B2i32(b2 == 0)
	goto r
s:
	if L != 0 {
		aU = L
		an = A
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	N = b4
	goto t
u:
	m.StepsLeft = b - 1
	b6 = m.T0[N].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = z
		l = N
		n = v
		o = d
		p = A
		q = t
		r = 0
		goto a
	}
	am = b6
	goto v
w:
	b9 = 28479688
	ca = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ca - am
	cb = 28479724
	cc = *(*int32)(unsafe.Add(a, _consts[27]))
	aS = cc - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aS
	aT = aS
	goto x
z:
	ce = *(*int32)(unsafe.Add(a, _consts[28]))
	O = ce
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cg = m.G1
	if cg == aV {
		k = z
		l = O
		n = v
		o = d
		p = an
		q = t
		r = aV
		goto a
	}
	goto C
D:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aW = ci
	goto E
G:
	aY = v + 12
	P = z + 1
	aZ = base.B2i32(P < B)
	if P < B {
		z = P
		aO = aZ
		v = aY
		A = B
		aP = t
		goto n
	}
	a0 = P
	a1 = aZ
	a2 = aY
	goto H
J:
	cl = *(*int32)(unsafe.Add(a, _consts[24]))
	U = base.B2i32(cl == 0)
	goto K
L:
	if U != 0 {
		a6 = U
		ap = R
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	V = cn
	goto M
N:
	m.StepsLeft = b - 1
	cp = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = V
		l = Q
		n = R
		o = d
		p = S
		q = T
		r = 2
		goto a
	}
	ao = cp
	goto O
P:
	cs = 28479688
	ct = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ct - ao
	cu = 28479724
	cv = *(*int32)(unsafe.Add(a, _consts[27]))
	a4 = cv - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = a4
	a5 = a4
	goto Q
S:
	cx = *(*int32)(unsafe.Add(a, _consts[28]))
	W = cx
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		k = W
		l = Q
		n = ap
		o = d
		p = S
		q = T
		r = 3
		goto a
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto Y
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = base.B2i32(bd == 0)
	f = bd
	goto ab
ac:
	if aa != 0 {
		aA = aa
		aB = X
		aC = aq
		aD = Y
		aE = Z
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = be
	ab = base.B2i32(be <= 0)
	goto ad
ae:
	if ab != 0 {
		ay = ar
		bv = X
		bw = ab
		bx = Y
		by = Z
		goto ap
	}
	bf = 0
	goto af
ah:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(cF+w<<2)))
	ac = base.B2i32(bi == 0)
	au = bi
	goto ai
aj:
	bj = cG
	goto ak
al:
	bk = as
	bl = ac
	u = au
	ad = at
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	j = bk
	ae = bl
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	af = ae
aE:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 4) != 0 {
		goto aF
	}
	av = ad
aG:
	cP = m.G1
	if cP == 0 {
		goto aH
	}
	bn = af
aI:
	bo = bn
	ag = av
aJ:
	cU = m.G1
	if cU == 0 {
		goto aK
	}
	C = bo
aL:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 5) != 0 {
		goto aM
	}
aN:
	cY = m.G1
	if cY == 0 {
		goto aO
	}
	bp = u
aP:
	cZ = m.G1
	if cZ != 0 {
		goto aQ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = c0
aR:
	D = bq
	aw = C
	br = bp
	ax = ag
	goto am
aB:
	cI = *(*int32)(unsafe.Add(a, _consts[24]))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	j = cJ
	ae = base.B2i32(cI == 0)
	goto aC
aD:
	if ae != 0 {
		bo = ae
		ag = ad
		goto aJ
	}
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	af = cL
	goto aE
aF:
	m.StepsLeft = b - 1
	cN = m.T0[af].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = j
		l = af
		n = u
		o = f
		p = w
		q = ad
		r = 4
		goto a
	}
	av = cN
	goto aG
aH:
	cQ = 28479688
	cR = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = cR - av
	cS = 28479724
	cT = *(*int32)(unsafe.Add(a, _consts[27]))
	bm = cT - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = bm
	bn = bm
	goto aI
aK:
	cV = *(*int32)(unsafe.Add(a, _consts[28]))
	C = cV
	goto aL
aM:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = j
		l = C
		n = u
		o = f
		p = w
		q = ag
		r = 5
		goto a
	}
	goto aN
aO:
	if j != 0 {
		bk = j
		bl = C
		u = j
		ad = ag
		goto aA
	}
	bp = j
	goto aP
aQ:
	bq = j
	goto aR
an:
	ah = w + 1
	bs = base.B2i32(ah < D)
	if ah < D {
		as = D
		bg = aw
		bh = bs
		w = ah
		at = ax
		goto ag
	}
	bt = bs
	bu = ah
	goto ao
aq:
	az = ay << 2
	if az != 0 {
		goto aS
	}
aT:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	bz = az
	goto ar
aS:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	base.MemoryFill(m, c3, int32(0), az)
	goto aT
at:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bA
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bA
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+40))
	if c6 != 0 {
		goto aU
	}
aV:
	goto au
aU:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
	goto aV
av:
	m.StepsLeft = b - 1
	Fn3686(m, c, 1, 25403579, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = aA
		l = aB
		n = aC
		o = f
		p = aD
		q = aE
		r = 6
		goto a
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3643(m, c, e)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		k = aA
		l = aB
		n = aC
		o = f
		p = aD
		q = aE
		r = 7
		goto a
	}
	goto ay
az:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.G0 = e + 48
	m.StepsLeft = b
	return dc
}
func Fn3819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, c, R, k, i, aM, aN, aO, S, aP, aQ, aR, cg, ch, ci int32
	var cj, ck, cl, cm, T, cn, co, U, cp, aS, V, W, X, aT, cq, cr int32
	var cs, ct, Y, D, A, g, u, B, v, E, cu, aU, aV, cv, cw, n int32
	var cx, cy, F, cz, cA, G, aW, Z, aa, H, ab, I, cB, ac, aX, aY int32
	var ad, aZ, a0, a1, ae, af, ag, ah, ai, aj, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, ak, be, bf, bg, cC, bh, bi, cD, bj, bk int32
	var bl, al, am, e, o, h, cE, bm, J, w, cF, C, cG, cH, K, cI int32
	var bn, cJ, x, an, cK, ao, y, j, cL, cM, bo, cN, ap, cO, cP, aq int32
	var bp, ar, as, L, at, N, cQ, bq, au, br, bs, av, bt, bu, bv, aw int32
	var ax, ay, az, bw, bx, by, bz, p, q, r, l, s, cR, cS, aA, cT int32
	var bA, bB, bC, bD, bE, bF, bG, cU, cV, cW, cX, cY, cZ, f, c0, c1 int32
	var c2 int32
	var aB, c3, c4, c5, aC, bH, aD, bI, c6, aE, O, c7, bJ, bK, bL, aF int64
	var bM, c8, P, c9, da, db, aG, bN, bO, dc, bP, aH, dd, bQ, aI, z int64
	var de, df, bR, bS, bT, aJ, bU, dg, Q, dh, di, dj, aK, bV, bW, dk int64
	var bX, aL, dl, bY, bZ int64
	t = 0
	aB = 0
	b0 = m.G1
	if b0 == 2 {
		goto h
	}
	c = l0
	R = l1
	k = l2
	i = l3
	aM = l4
	aN = l5
	aC = aB
	aO = t
	S = t
	aP = t
	aQ = t
	bH = aB
	aR = t
	aD = aB
i:
	cg = m.G1
	if cg == 2 {
		goto j
	}
	T = t
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	D = R
	A = aM
	g = aN
	u = aO
	B = aP
	v = aQ
	O = bH
	E = aR
m:
	cu = m.G1
	aU = 0
	if base.B2i32(cu == aU)|base.B2i32(T == aU) != 0 {
		goto n
	}
	n = S
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	F = D
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	a7 = F
	a8 = i
	a9 = A
	bQ = aC
	ba = u
	bb = n
	aI = aD
s:
	bc = a7
	bd = a8
	ak = a9
	z = bQ
	be = ba
	bf = bb
	bg = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto u
	}
	al = bc
	am = bd
	e = be
	o = bf
	h = bg
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	ao = al
	y = am
	j = ak
x:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(T == 1) != 0 {
		goto y
	}
	ap = o
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	bw = y
	bx = j
	by = e
	bz = h
B:
	p = bw
	q = bx
	r = by
	l = ap
	s = bz
a:
	cR = m.G1
	if cR == 0 {
		goto C
	}
D:
	aA = l
b:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 68
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = b5
	R = cf
	k = b6
	i = b7
	aM = b8
	aN = b9
	aC = c3
	aO = ca
	S = cb
	aP = cc
	aQ = cd
	bH = c4
	aR = ce
	aD = c5
	goto i
c:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bG
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bE
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bF
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = bZ
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 68
	m.StepsLeft = b
	return 0
j:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	T = cm
	goto k
l:
	co = m.G0
	U = co - 16
	m.G0 = U
	cp = base.B2i32(i < 32768)
	aS = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R&aS == 0 {
		goto F
	}
	if V != 0 {
		X = V
		goto G
	}
	W = aS
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	X = W
G:
	if i < 32768 {
		goto I
	}
	aT = 32768
J:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = 0
	cr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+68))
	switch cs {
	case 0:
		goto K
	default:
		Y = 0
		aE = bI
	case 2:
		goto L
	}
d:
	D = U + 12
	A = X
	g = aT
	u = cp
	B = Y
	v = U
	O = aE
	E = cq
	goto m
F:
	W = V + 1
	goto H
I:
	aT = i
	goto J
L:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = ct
	aE = bI
	goto d
K:
	c6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	Y = X - 1
	aE = c6
	goto d
n:
	aV = 0
	m.StepsLeft = b - 1
	cv = Fn3822(m, E, aV, k, g, D)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		bA = D
		bB = i
		bC = A
		bY = aC
		bD = u
		bE = S
		bF = B
		bZ = aD
		bG = aV
		goto c
	}
	n = cv
	goto o
p:
	cy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = n | cy
	goto q
r:
	if F == 0 {
		goto M
	}
	if n != 0 {
		aA = n
		goto b
	}
	a2 = F
	a3 = i
	a4 = A
	a5 = u
	a6 = n
N:
	a7 = a2
	a8 = a3
	a9 = a4
	bQ = 0
	ba = a5
	bb = a6
	aI = base.I64_extend_i32_s(B)
	goto s
M:
	c7 = *(*int64)(unsafe.Add(a, uint32(c)))
	bJ = O + c7*9
	bK = 3
	bL = bJ + base.I64_extend_i32_s(B) + bJ<<(uint(bK)%64)
	aF = bL<<(uint(bK)%64) + bL + 48
	cA = base.B2i32(i <= 0)
	if i <= 0 {
		af = cA
		ag = i
		ah = A
		aH = aF
		ai = u
		aj = n
		goto e
	}
	G = g & 3
	aW = 0
	if 4 <= i {
		goto O
	}
	ac = aW
	bN = aF
	aX = u
	aY = n
P:
	ad = ac + k
	aZ = G
	bO = bN
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int64(*(*int8)(unsafe.Add(a, uint32(ad))))
	bP = dc + bO*9
	a0 = 1
	a1 = ad + a0
	ae = aZ - a0
	if ae != 0 {
		ad = a1
		aZ = ae
		bO = bP
		goto Q
	}
	af = ac
	ag = a1
	ah = ae
	aH = bP
	ai = aX
	aj = aY
e:
	dd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH ^ dd
	a2 = af
	a3 = ag
	a4 = ah
	a5 = ai
	a6 = aj
	goto N
O:
	Z = g & 65532
	aa = aW
	bM = aF
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = aa + k
	c8 = int64(*(*int8)(unsafe.Add(a, uint32(H))))
	P = 9
	c9 = int64(*(*int8)(unsafe.Add(a, uint32(H+3))))
	ab = H + 2
	da = int64(*(*int8)(unsafe.Add(a, uint32(ab))))
	db = int64(*(*int8)(unsafe.Add(a, uint32(H+1))))
	aG = c9 + (da+((c8+bM*P)*P+db)*P)*P
	I = aa + 4
	if Z != I {
		aa = I
		bM = aG
		goto R
	}
	cB = base.B2i32(G == 0)
	if G == 0 {
		af = I
		ag = cB
		ah = G
		aH = aG
		ai = Z
		aj = ab
		goto e
	}
	ac = I
	bN = aG
	aX = Z
	aY = ab
	goto P
u:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	de = int64(*(*int32)(unsafe.Add(a, uint32(bh)+28)))
	if !(de <= z) {
		bi = 0
		cD = *(*int32)(unsafe.Add(a, uint32(bh)+32))
		bj = base.I32_wrap_i64(z)
		bk = bj << 2
		bl = *(*int32)(unsafe.Add(a, uint32(cD+bk)))
		al = base.B2i32(bl <= bi)
		am = bk
		e = bl
		o = bi
		h = bj
		goto v
	}
	aA = 0
	goto b
w:
	if al != 0 {
		p = am
		q = ak
		r = e
		l = o
		s = h
		goto a
	}
	bm = 0
	J = bm
	w = bm
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = base.B2i32(g <= w)
	if g <= w {
		p = cF
		q = w
		r = e
		l = o
		s = h
		goto a
	}
	C = w + 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
	if uint32(cG) < 192 {
		goto T
	}
	cH = base.B2i32(g <= C)
	if g <= C {
		p = C
		q = cH
		r = e
		l = o
		s = h
		goto a
	}
	K = C
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(k+K))))
	if -65 < cI {
		goto V
	}
	bn = K + 1
	if g != bn {
		K = bn
		goto U
	}
	cJ = base.B2i32(e != J+1)
	if e != J+1 {
		p = cJ
		q = g
		r = e
		l = o
		s = h
		goto a
	}
	x = g
f:
	an = J + 1
	cK = base.B2i32(e != an)
	if e != an {
		J = an
		w = x
		goto S
	}
	if x == 0 {
		p = cK
		q = x
		r = e
		l = o
		s = h
		goto a
	}
	ao = h + 1
	y = v + 12
	j = x
	goto x
T:
	x = C
	goto f
V:
	x = K
	goto f
y:
	m.StepsLeft = b - 1
	cM = Fn3822(m, E, ao, k, j, y)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cN = m.G1
	if cN == bo {
		bA = ao
		bB = y
		bC = j
		bY = z
		bD = e
		bE = o
		bF = h
		bZ = aI
		bG = bo
		goto c
	}
	ap = cM
	goto z
A:
	cP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if cP != 0 {
		p = y
		q = j
		r = e
		l = ap
		s = h
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(c)))
	bR = O + df*9
	bS = 3
	bT = aI + bR + bR<<(uint(bS)%64)
	aJ = z + bT + bT<<(uint(bS)%64) + 49
	if j <= 0 {
		aw = y
		ax = j
		ay = e
		az = h
		aL = aJ
		goto g
	}
	aq = j & 3
	bp = 0
	if 4 <= uint32(j) {
		goto W
	}
	bq = j
	au = bp
	br = h
	bV = aJ
X:
	bs = aq
	av = k + au
	bW = bV
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int64(*(*int8)(unsafe.Add(a, uint32(av))))
	bX = dk + bW*9
	bt = 1
	bu = av + bt
	bv = bs - bt
	if bv != 0 {
		bs = bv
		av = bu
		bW = bX
		goto Y
	}
	aw = bu
	ax = bq
	ay = au
	az = br
	aL = bX
g:
	dl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dl ^ aL
	bw = aw
	bx = ax
	by = ay
	bz = az
	goto B
W:
	ar = j & 2147483644
	as = bp
	bU = aJ
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = k + as
	dg = int64(*(*int8)(unsafe.Add(a, uint32(L))))
	Q = 9
	dh = int64(*(*int8)(unsafe.Add(a, uint32(L+1))))
	at = L + 2
	di = int64(*(*int8)(unsafe.Add(a, uint32(at))))
	dj = int64(*(*int8)(unsafe.Add(a, uint32(L+3))))
	aK = (((dg+bU*Q)*Q+dh)*Q+di)*Q + dj
	N = as + 4
	if N != ar {
		as = N
		bU = aK
		goto Z
	}
	cQ = base.B2i32(aq == 0)
	if aq == 0 {
		aw = cQ
		ax = ar
		ay = N
		az = at
		aL = aK
		goto g
	}
	bq = ar
	au = N
	br = at
	bV = aK
	goto X
C:
	cS = base.B2i32(l == 0)
	if l == 0 {
		bc = cS
		bd = p
		ak = q
		z = z + 1
		be = r
		bf = l
		bg = s
		goto t
	}
	goto D
E:
	m.G0 = v + 16
	m.StepsLeft = b
	return aA
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, by, bz, bA, bB, bC, f, bD, bE, bF, bG, bH, bI, bJ, bK, b int32
	var k, aG, aH, x, Y, aI, aJ, bL, bM, bN, bO, bP, bQ, bR, g, bS int32
	var bT, aK, Z, bU, aL, h, B, d, l, bV, aa, G, H, bW, aM, ab int32
	var bX, aN, bY, bZ, e, b0, aO, b1, b2, n, aP, b3, ac, aQ, b4, b5 int32
	var b6, aR, aS, b7, b8, ad, C, o, ae, I, b9, aT, ca, af, aU, cb int32
	var cc, aV, cd, ce, ag, aW, aX, aY, J, cf, K, cg, aZ, L, ah, ai int32
	var ch, ci, cj, ck, a0, y, a1, a2, cl, D, p, cm, a3, a4, cn, aj int32
	var z, co, cp, cq, a5, cr, cs, ct, A, a6, ak, al, am, N, O, an int32
	var ao, cu, ap, P, cv, a7, aq, cw, a8, a9, cx, cy, ba, ar, E, cz int32
	var as, bb, at, bc, bd, be, bf, bg, cA, F, Q, R, S, T, U, cB int32
	var cC, cD, au, av, aw, ax, ay, V, cE, bh, cF, cG, cH, cI, cJ, bi int32
	var cK, cL, az, bj, cM, cN, cO, cP, cQ, cR, cS, bk, cT, cU, W, cV int32
	var aA, aB, cW, bl, cX, cY, cZ, c0, c1, c2, c3, c4, bm, c5, c6, c7 int32
	var c8, c9, bn, bo, bp, bq, br, aC, da, bs, db, dc, dd, de, df, bt int32
	var dg, dh, aD, bu, di, dj, dk, dl, dm, dn, do, bv, dp, dq, X, dr int32
	var aE, aF, ds, bw, dt, du, dv, dw, dx, dy, dz, dA, bx, dB, dC, dD int32
	var dE, dF, q, r, s, t, u, v, w, dG, dH, dI, dJ, dK, dL, i int32
	var dM, dN, dO int32
	j = 0
	by = m.G1
	if by == 2 {
		goto f
	}
	b = l0
	k = l1
	aG = j
	aH = j
	x = j
	Y = j
	aI = j
	aJ = j
g:
	bL = m.G1
	if bL == 2 {
		goto h
	}
	g = j
i:
	bS = m.G1
	if bS == 0 {
		goto j
	}
	h = aG
	B = aH
	d = aI
	l = aJ
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	G = B
	H = Y
m:
	bW = m.G1
	if G != 0 {
		goto n
	}
	aM = 1
o:
	ab = 0
	bX = m.G1
	if base.B2i32(bX == ab)|base.B2i32(g == ab) != 0 {
		goto p
	}
	aN = ab
q:
	if aN != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ != 0 {
		goto t
	}
	e = k + d
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	o = h
	ae = x
	I = H
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	L = o
	ah = ae
	ai = I
A:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	a0 = L
E:
	y = a0
	a1 = ah
	a2 = ai
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	D = a1
	p = a2
H:
	cm = m.G1
	if cm == 0 {
		goto I
	}
	aj = y
	z = D
J:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	a5 = aj
L:
	cr = m.G1
	if cr == 0 {
		goto M
	}
	ap = a5
	P = z
N:
	cv = m.G1
	if cv == 0 {
		goto O
	}
P:
	a7 = ap
	aq = P
Q:
	cw = m.G1
	if cw == 0 {
		ar = aq
		E = b + 12
		goto R
	}
	a8 = a7
	a9 = aq
S:
	cx = m.G1
	if cx != 0 {
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ba = cy
U:
	ar = a9
	E = ba
R:
	cz = m.G1
	if cz == 0 {
		goto V
	}
	bb = e
W:
	at = b
	bc = E
	bd = bb
	be = ar
	bf = p
	bg = d
X:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	F = at
	Q = bc
	R = bd
	S = be
	T = bf
	U = bg
b:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	cD = m.G1
	if cD == 0 {
		goto ab
	}
	au = F
	av = Q
	aw = R
	ax = S
	ay = T
	V = U
ac:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
ae:
	c9 = m.G1
	if c9 == 0 {
		goto af
	}
	bn = au
	bo = av
	bp = aw
	bq = ax
	br = ay
	aC = V
ag:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
ai:
	dF = m.G1
	if dF == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 32
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bD
	k = bK
	aG = bE
	aH = bF
	x = bG
	Y = bH
	aI = bI
	aJ = bJ
	goto g
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = w
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 32
	m.StepsLeft = c
	return 0
h:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g = bR
	goto i
j:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&8192 != 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aL = bU
al:
	h = Z
	B = base.B2i32(b == 0)
	d = aL
	l = aK
	goto k
ak:
	aL = int32(uint32(Z)>>15) & 127
	goto al
l:
	if B != 0 {
		F = b
		Q = h
		R = B
		S = x
		T = Y
		U = d
		goto b
	}
	aa = h & 2048
	if aa|b&3 != 0 {
		F = b
		Q = h
		R = B
		S = x
		T = aa
		U = d
		goto b
	}
	G = base.B2i32(h&16415 != 16389)
	H = aa
	goto m
n:
	aM = bW
	goto o
p:
	aN = aM
	goto q
r:
	m.StepsLeft = c - 1
	Fn9456(m, b)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = b
		r = h
		s = G
		t = x
		u = H
		v = d
		w = 0
		goto a
	}
	goto s
t:
	e = G
	goto u
v:
	m.StepsLeft = c - 1
	Fn3900(m, b)
	a = m.M
	c = m.StepsLeft
	aO = 1
	b1 = m.G1
	if b1 == aO {
		q = b
		r = h
		s = e
		t = x
		u = H
		v = d
		w = aO
		goto a
	}
	goto w
x:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&8192 != 0 {
		goto am
	}
	if n&16777216 != 0 {
		goto an
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ad = n
	C = b8
c:
	o = ad
	ae = C
	I = base.B2i32(e < C-C>>6)
	goto y
am:
	if n&31 == 26 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ac = b3
ap:
	aQ = 66584576
	if ac&aQ != aQ {
		goto aq
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+16))))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = b6
	aS = b5 - 12
ar:
	ad = aR
	C = int32(uint32(aS) >> 2)
	goto c
ao:
	if n&131072 != 0 {
		goto as
	}
	aP = 1610612736
at:
	ac = aP
	goto ap
as:
	aP = 1879048193
	goto at
aq:
	aR = n
	aS = int32(uint32(ac)>>17) & 508
	goto ar
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ad = n
	C = b7
	goto c
z:
	if I != 0 {
		y = o
		a1 = ae
		a2 = I
		goto F
	}
	if o&8192 != 0 {
		goto au
	}
	if o&16777216 != 0 {
		goto av
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ag = ce
d:
	aW = 2
	aX = base.I32_div_s(ag, aW)
	aY = 16
	J = 536870911 - e
	cf = base.I32_div_s(J, aW)
	if aY < aX {
		goto aw
	}
	K = aY
ax:
	cg = base.B2i32(K < J)
	if K < J {
		goto ay
	}
	aZ = cf
az:
	L = e + aZ
	ah = J
	ai = cg
	goto A
au:
	if o&31 == 26 {
		goto aA
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+8)))
	af = ca
aB:
	aU = 66584576
	if af&aU != aU {
		goto aC
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb+16))))
	aV = cc - 12
aD:
	ag = int32(uint32(aV) >> 2)
	goto d
aA:
	if o&131072 != 0 {
		goto aE
	}
	aT = 1610612736
aF:
	af = aT
	goto aB
aE:
	aT = 1879048193
	goto aF
aC:
	aV = int32(uint32(af)>>17) & 508
	goto aD
av:
	cd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ag = cd
	goto d
aw:
	K = aX
	goto ax
ay:
	aZ = K
	goto az
B:
	m.StepsLeft = c - 1
	Fn3925(m, b, L)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = b
		r = L
		s = e
		t = ah
		u = ai
		v = d
		w = 2
		goto a
	}
	goto C
D:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = ck
	goto E
G:
	D = y & 8192
	p = base.B2i32(e < 65)
	goto H
I:
	if p != 0 {
		ap = y
		P = D
		goto N
	}
	if D != 0 {
		goto aG
	}
	if y&16777216 != 0 {
		goto aH
	}
	a3 = 16
aI:
	a4 = a3 + b
	cn = *(*int32)(unsafe.Add(a, uint32(a4)))
	aj = a4
	z = cn
	goto J
aG:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	a7 = y
	aq = D
	goto Q
aH:
	a3 = 12
	goto aI
K:
	m.StepsLeft = c - 1
	cp = Fn3933(m, b)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		q = b
		r = aj
		s = e
		t = z
		u = p
		v = d
		w = 3
		goto a
	}
	a5 = cp
	goto L
M:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cs&32 != 0 {
		goto aJ
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+20)))
	A = ct
aK:
	if k <= 0 {
		goto aL
	}
	if 1073741824 <= uint32(d) {
		au = b
		av = A
		aw = e
		ax = z
		ay = p
		V = d
		goto ac
	}
	a6 = z - e
	ak = a6 >> 4
	al = 2
	am = k<<(uint(al)%32) + A + (a6-ak)<<(uint(al)%32)
	N = d << (uint(al) % 32)
	if N == 0 {
		O = am
		an = ak
		ao = N
		goto e
	}
	base.MemoryCopy(m, am, A, N)
	O = am
	an = ak
	ao = N
e:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O - k<<2
	cu = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = cu
	bc = A
	bd = O
	be = z
	bf = an
	bg = ao
	goto X
aJ:
	A = b + 12
	goto aK
aL:
	O = A
	an = p
	ao = d
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	if P == 0 {
		a8 = ap
		a9 = P
		goto S
	}
	goto P
T:
	ba = a8
	goto U
V:
	if 1073741824 <= uint32(d) {
		bn = b
		bo = E
		bp = e
		bq = ar
		br = p
		aC = d
		goto ag
	}
	as = d << 2
	if as != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	bb = as
	goto W
aM:
	base.MemoryCopy(m, E+k<<2, E, as)
	goto aN
Y:
	m.G0 = l + 16
	m.StepsLeft = c
	return at
Z:
	m.StepsLeft = c - 1
	Fn5120(m, F)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		q = F
		r = Q
		s = R
		t = S
		u = T
		v = U
		w = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bh = 0
	cF = m.G1
	if cF == 2 {
		goto aO
	}
	az = 4
	bj = bh
aP:
	cM = m.G1
	if cM == 2 {
		goto aQ
	}
	bk = bh
aR:
	cT = m.G1
	if cT == 0 {
		goto aS
	}
	aA = az
	aB = bj
aT:
	cW = m.G1
	bl = 0
	if base.B2i32(cW == bl)|base.B2i32(bk == bl) != 0 {
		goto aU
	}
aV:
	cY = m.G1
	if cY == 0 {
		goto aW
	}
aX:
	c8 = m.G1
	if c8 == 1 {
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = V
		w = 5
		goto a
	}
	goto ae
aO:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(bi)))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	az = cK
	bj = cL
	goto aP
aY:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aA
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aB
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	goto aX
aQ:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bk = cS
	goto aR
aS:
	cU = m.G0
	W = cU - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W))) = az
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	cV = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = cV
	aB = W
	goto aT
aU:
	m.StepsLeft = c - 1
	Fn4979(m, aA, 25349411, aB)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aY
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bs = 0
	db = m.G1
	if db == 2 {
		goto aZ
	}
	aD = 4
	bu = bs
a0:
	di = m.G1
	if di == 2 {
		goto a1
	}
	bv = bs
a2:
	dp = m.G1
	if dp == 0 {
		goto a3
	}
	aE = aD
	aF = bu
a4:
	ds = m.G1
	bw = 0
	if base.B2i32(ds == bw)|base.B2i32(bv == bw) != 0 {
		goto a5
	}
a6:
	du = m.G1
	if du == 0 {
		goto a7
	}
a8:
	dE = m.G1
	if dE == 1 {
		q = bn
		r = bo
		s = bp
		t = bq
		u = br
		v = aC
		w = 6
		goto a
	}
	goto ai
aZ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bt)))
	dh = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	aD = dg
	bu = dh
	goto a0
a9:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aE
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aF
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	goto a8
a1:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bv = do
	goto a2
a3:
	dq = m.G0
	X = dq - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X))) = aD
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aC
	dr = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = dr
	aF = X
	goto a4
a5:
	m.StepsLeft = c - 1
	Fn4979(m, aE, 25349411, aF)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a9
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, db, dc, dd, de, df, f, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, y, i, ap, bU, aL, bf, bg, bV, aM, aN int32
	var aO, aP, bh, aQ, aR, dv, dw, dx, dy, dz, dA, dB, t, dC, bW, dD int32
	var aq, z, dE, bX, aS, aT, aU, bY, bZ, b0, o, b1, ar, as, at, au int32
	var U, av, b2, bi, bj, aw, bk, bl, bm, dF, aV, dG, b3, j, b4, b5 int32
	var b6, ax, ay, dH, dI, dJ, p, aW, az, dK, b7, dL, dM, aX, dN, dO int32
	var bn, b8, dP, b9, bo, ca, bp, dQ, bq, br, bs, aY, cb, cc, cd, ce int32
	var cf, cg, ch, bt, aA, aB, aC, aD, aE, dR, ci, aZ, cj, bu, bv, bw int32
	var dS, c, q, ck, a0, a1, V, d, a2, bx, a3, W, X, a4, Y, dT int32
	var Z, dU, cl, dV, dW, a5, e, dX, dY, dZ, cm, d0, cn, d1, co, a6 int32
	var aF, aG, u, k, l, d2, d3, d4, a7, d5, d6, cp, cq, cr, n, r int32
	var v, w, cs, aH, ct, cu, d7, d8, d9, A, a8, s, ea, eb, ec, by int32
	var ed, ee, cv, cw, cx, cy, ef, cz, cA, cB, cC, aI, a9, bz, cD, cE int32
	var cF, cG, ba, aJ, cH, x, aa, eg, bb, B, C, D, aK, cI, cJ, cK int32
	var cL, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, eh int32
	var bA, bB, bC, bD, bE, bF, bG, bc, bH, bI, bJ, bK, bL, bM, ei, cM int32
	var ej, ek, el, em, en, cN, eo, ep, bN, cO, eq, er, es, et, eu, ev int32
	var ew, cP, ex, ey, bd, ez, bO, bP, eA, cQ, eB, eC, eD, eE, eF, eG int32
	var eH, eI, cR, eJ, eK, eL, eM, eN, cS, cT, cU, bQ, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, eO, c5, eP, eQ, eR, eS, eT, c6, eU, eV int32
	var bR, c7, eW, eX, eY, eZ, e0, e1, e2, c8, e3, e4, be, e5, bS, bT int32
	var e6, c9, e7, e8, e9, fa, fb, fc, fd, fe, da, ff, fg, fh, fi, fj int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, fk int32
	var fl, fm, fn, fo, fp, g, fq, fr, fs int32
	h = 0
	db = m.G1
	if db == 2 {
		goto d
	}
	y = l0
	i = l1
	ap = l2
	bU = h
	aL = h
	bf = h
	bg = h
	bV = h
	aM = h
	aN = h
	aO = h
	aP = h
	bh = h
	aQ = h
	aR = h
e:
	dv = m.G1
	if dv == 2 {
		goto f
	}
	t = h
g:
	dC = m.G1
	if dC == 0 {
		goto h
	}
	aq = bU
	z = bV
i:
	dE = m.G1
	if dE == 0 {
		goto j
	}
	bZ = y
	b0 = ap
	o = bf
	b1 = bg
	ar = z
	as = aM
	at = aN
	au = aP
	U = bh
k:
	av = bZ
	b2 = b0
	bi = aq
	bj = aL
	aw = b1
	bk = aO
	bl = aQ
	bm = aR
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF != 0 {
		goto m
	}
	aV = base.B2i32(uint32(aw) <= uint32(i))
n:
	dG = m.G1
	if dG == 0 {
		goto o
	}
	b3 = aV
p:
	j = b3
	b4 = bi
	b5 = bj
	b6 = bk
	ax = bl
	ay = bm
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto r
	}
	p = b4
	aW = b5
	az = b6
s:
	dK = m.G1
	b7 = 0
	if base.B2i32(dK == b7)|base.B2i32(t == b7) != 0 {
		goto t
	}
	aX = aW
u:
	dN = m.G1
	if dN == 0 {
		goto v
	}
	cc = j
	cd = p
	ce = aX
	cf = az
	cg = ax
	ch = ay
w:
	bt = cc
	aA = cd
	aB = ce
	aC = cf
	aD = cg
	aE = ch
c:
	dR = m.G1
	if dR == 0 {
		goto x
	}
	bu = av
	bv = bt
	bw = aw
y:
	dS = m.G1
	if dS == 0 {
		ab = bu
		ac = bv
		ad = aA
		ae = aB
		af = o
		ag = bw
		ah = ar
		ai = as
		aj = at
		ak = aC
		al = au
		am = U
		an = aD
		ao = aE
		goto b
	}
	c = bu
	q = bv
	ck = aA
	a0 = aB
	a1 = o
	V = bw
	d = ar
	a2 = as
	bx = at
	a3 = aC
	W = au
	X = U
	a4 = aD
	Y = aE
z:
	dT = m.G1
	if dT != 0 {
		goto A
	}
	Z = int32(uint32(q) >> 1)
B:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(t == 1) != 0 {
		goto C
	}
D:
	dW = m.G1
	if dW == 0 {
		goto E
	}
	a5 = Z
	e = bx
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(t == 2) != 0 {
		goto G
	}
H:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
	a6 = a5
	aF = a0
	aG = a1
	u = a2
	k = a3
	l = a4
J:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
	a7 = a6
L:
	d5 = m.G1
	if d5 == 0 {
		goto M
	}
	cp = q
	cq = a7
	cr = aG
	n = W
	r = Y
N:
	v = cp
	w = cq
	cs = aF
	aH = cr
	ct = V
	cu = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto P
	}
	A = cs
	a8 = ct
	s = cu
Q:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(t == 4) != 0 {
		goto R
	}
	by = a8
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	ba = v
	aJ = w
	cH = A
	x = aH
	aa = by
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	cI = ba
	cJ = aJ
	cK = cH
	cL = u
W:
	ab = c
	ac = cI
	ad = cJ
	ae = cK
	af = x
	ag = aa
	ah = d
	ai = cL
	aj = e
	ak = k
	al = n
	am = s
	an = l
	ao = r
b:
	eh = m.G1
	if eh == 0 {
		goto X
	}
	bA = ab
	bB = ac
	bC = ad
	bD = ae
	bE = af
	bF = ag
	bG = ah
	bc = ai
	bH = aj
	bI = ak
	bJ = al
	bK = am
	bL = an
	bM = ao
Y:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(t == 5) != 0 {
		goto Z
	}
aa:
	eN = m.G1
	if eN == 0 {
		goto ab
	}
	cS = bA
	cT = bB
	cU = bC
	bQ = bD
	cV = bE
	cW = bF
	cX = bG
	cY = bc
	cZ = bH
	c0 = bI
	c1 = bJ
	c2 = bK
	c3 = bL
	c4 = bM
ac:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(t == 6) != 0 {
		goto ad
	}
ae:
	fj = m.G1
	if fj == 0 {
		goto af
	}
	m.StepsLeft = b
	return
d:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 60
	df = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	di = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	do = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+56))
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = dg
	i = du
	ap = dh
	bU = di
	aL = dj
	bf = dk
	bg = dl
	bV = dm
	aM = dn
	aN = do
	aO = dp
	aP = dq
	bh = dr
	aQ = ds
	aR = dt
	goto e
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = T
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = S
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 60
	m.StepsLeft = b
	return
f:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	t = dB
	goto g
h:
	bW = 4
	dD = *(*int32)(unsafe.Add(a, uint32(y+bW)))
	aq = base.B2i32(uint32(bW) < uint32(ap))
	z = dD
	goto i
j:
	if aq != 0 {
		c = y
		q = ap
		ck = aq
		a0 = aL
		a1 = bf
		V = bg
		d = z
		a2 = aM
		bx = aN
		a3 = aO
		W = aP
		X = bh
		a4 = aQ
		Y = aR
		goto z
	}
	bX = 2
	aS = z << (uint(bX) % 32)
	aT = aS + i
	aU = ap*z<<(uint(bX)%32) + i
	bY = base.B2i32(uint32(aU) <= uint32(aT))
	if uint32(aU) <= uint32(aT) {
		ab = y
		ac = bY
		ad = aq
		ae = aL
		af = aS
		ag = aT
		ah = z
		ai = aM
		aj = aN
		ak = aO
		al = aP
		am = aU
		an = aQ
		ao = aR
		goto b
	}
	bZ = i
	b0 = bY
	o = aS
	b1 = aT
	ar = base.B2i32(1 < uint32(z))
	as = y + 12
	at = y + 8
	au = 0 - aS
	U = aU
	goto k
m:
	aV = b2
	goto n
o:
	if aV != 0 {
		bt = aV
		aA = bi
		aB = bj
		aC = bk
		aD = bl
		aE = bm
		goto c
	}
	b3 = av
	goto p
r:
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	dJ = *(*int32)(unsafe.Add(a, uint32(at)))
	p = j + o
	aW = dI
	az = dJ
	goto s
t:
	m.StepsLeft = b - 1
	dL = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, j, p, aW)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		E = av
		F = j
		G = p
		H = aW
		I = o
		J = aw
		K = ar
		L = as
		N = at
		O = az
		P = au
		Q = U
		R = ax
		S = ay
		T = 0
		goto a
	}
	aX = dL
	goto u
v:
	dO = base.B2i32(aX <= 0)
	if aX <= 0 {
		bt = j
		aA = p
		aB = dO
		aC = az
		aD = ax
		aE = ay
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar == 0 {
		goto ag
	}
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dP
	b9 = 4
	bo = j + b9
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = p + b9
	dQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dQ
	*(*int32)(unsafe.Add(a, uint32(bp))) = ca
	bq = bo
	br = ca
	bs = bp
ah:
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	aY = j + au
	cb = base.B2i32(uint32(i) < uint32(o+aY))
	if uint32(i) < uint32(o+aY) {
		j = aY
		b4 = cb
		b5 = bn
		b6 = bq
		ax = br
		ay = bs
		goto q
	}
	cc = aY
	cd = cb
	ce = bn
	cf = bq
	cg = br
	ch = bs
	goto w
ag:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	bq = b8
	br = ax
	bs = ay
	goto ah
x:
	ci = av + o
	aZ = o + aw
	cj = base.B2i32(uint32(aZ) < uint32(U))
	if uint32(aZ) < uint32(U) {
		av = ci
		b2 = cj
		bi = aA
		bj = aB
		aw = aZ
		bk = aC
		bl = aD
		bm = aE
		goto l
	}
	bu = ci
	bv = cj
	bw = aZ
	goto y
A:
	Z = ck
	goto B
C:
	m.StepsLeft = b - 1
	Fn3966(m, c, i, Z)
	a = m.M
	b = m.StepsLeft
	cl = 1
	dV = m.G1
	if dV == cl {
		E = c
		F = q
		G = Z
		H = a0
		I = a1
		J = V
		K = d
		L = a2
		N = bx
		O = a3
		P = W
		Q = X
		R = a4
		S = Y
		T = cl
		goto a
	}
	goto D
E:
	a5 = q - Z
	e = Z*d<<2 + i
	goto F
G:
	m.StepsLeft = b - 1
	Fn3966(m, c, e, a5)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		E = c
		F = q
		G = a5
		H = a0
		I = a1
		J = V
		K = d
		L = a2
		N = e
		O = a3
		P = W
		Q = X
		R = a4
		S = Y
		T = 2
		goto a
	}
	goto H
I:
	cm = c + 12
	d0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = c + 8
	d1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = d << 2
	a6 = e - co
	aF = d0
	aG = d1
	u = co
	k = cm
	l = cn
	goto J
K:
	m.StepsLeft = b - 1
	d3 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, a6, e, aF)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		E = c
		F = q
		G = a6
		H = aF
		I = aG
		J = V
		K = d
		L = u
		N = e
		O = k
		P = W
		Q = X
		R = l
		S = Y
		T = 3
		goto a
	}
	a7 = d3
	goto L
M:
	if a7 <= 0 {
		ab = c
		ac = q
		ad = a7
		ae = aF
		af = aG
		ag = V
		ah = d
		ai = u
		aj = e
		ak = k
		al = W
		am = X
		an = l
		ao = Y
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = e
	cq = i
	cr = 0
	n = d6
	r = q*d<<2 + i
	goto N
P:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	A = aH + n
	a8 = d8
	s = d9
	goto Q
R:
	m.StepsLeft = b - 1
	eb = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, w, v, a8)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		E = c
		F = v
		G = w
		H = A
		I = aH
		J = a8
		K = d
		L = u
		N = e
		O = k
		P = n
		Q = s
		R = l
		S = r
		T = 4
		goto a
	}
	by = eb
	goto S
T:
	if by <= 0 {
		goto ai
	}
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	cz = base.B2i32(uint32(d) < 2)
	if cz == 0 {
		goto aj
	}
	cC = cz
ak:
	aI = v + u
	a9 = w
	bz = cC
al:
	cD = aH + u
	cE = base.B2i32(uint32(e) <= uint32(a9))
	if cE == 0 {
		goto am
	}
	cG = cE
an:
	ba = aI
	aJ = a9
	cH = cG
	x = cD
	aa = bz
	goto U
ai:
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	cv = base.B2i32(uint32(d) < 2)
	if cv == 0 {
		goto ao
	}
	cy = cv
ap:
	aI = v
	a9 = w + u
	bz = cy
	goto al
ao:
	cw = 4
	cx = *(*int32)(unsafe.Add(a, uint32(w+cw)))
	*(*int32)(unsafe.Add(a, uint32(A+cw))) = cx
	cy = cx
	goto ap
aj:
	cA = 4
	cB = *(*int32)(unsafe.Add(a, uint32(v+cA)))
	*(*int32)(unsafe.Add(a, uint32(A+cA))) = cB
	cC = cB
	goto ak
am:
	cF = base.B2i32(uint32(aI) < uint32(r))
	if uint32(aI) < uint32(r) {
		v = aI
		w = a9
		cs = cF
		aH = cD
		ct = bz
		cu = s
		goto O
	}
	cG = cF
	goto an
V:
	bb = e - aJ
	B = bb >> 2
	if 1073741824 <= uint32(B) {
		bA = c
		bB = ba
		bC = aJ
		bD = bb
		bE = x
		bF = aa
		bG = d
		bc = B
		bH = e
		bI = k
		bJ = n
		bK = s
		bL = l
		bM = r
		goto Y
	}
	if bb != 0 {
		goto aq
	}
ar:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = x + (n - C)
	aK = D >> 2
	if 1073741824 <= uint32(aK) {
		cS = c
		cT = C
		cU = D
		bQ = aK
		cV = x
		cW = aa
		cX = d
		cY = B
		cZ = e
		c0 = k
		c1 = n
		c2 = s
		c3 = l
		c4 = r
		goto ac
	}
	if C == x+n {
		ab = c
		ac = C
		ad = D
		ae = aK
		af = x
		ag = aa
		ah = d
		ai = B
		aj = e
		ak = k
		al = n
		am = s
		an = l
		ao = r
		goto b
	}
	if D == 0 {
		ab = c
		ac = C
		ad = D
		ae = aK
		af = x
		ag = aa
		ah = d
		ai = B
		aj = e
		ak = k
		al = n
		am = s
		an = l
		ao = r
		goto b
	}
	base.MemoryCopy(m, i, C, D)
	cI = C
	cJ = D
	cK = aK
	cL = B
	goto W
aq:
	base.MemoryCopy(m, ba-B<<2, aJ, bb)
	goto ar
X:
	m.StepsLeft = b
	return
Z:
	cM = 0
	ej = m.G1
	if ej == 2 {
		goto as
	}
	bN = 4
	cO = cM
at:
	eq = m.G1
	if eq == 2 {
		goto au
	}
	cP = cM
av:
	ex = m.G1
	if ex == 0 {
		goto aw
	}
	bO = bN
	bP = cO
ax:
	eA = m.G1
	cQ = 0
	if base.B2i32(eA == cQ)|base.B2i32(cP == cQ) != 0 {
		goto ay
	}
az:
	eC = m.G1
	if eC == 0 {
		goto aA
	}
aB:
	eM = m.G1
	if eM == 1 {
		E = bA
		F = bB
		G = bC
		H = bD
		I = bE
		J = bF
		K = bG
		L = bc
		N = bH
		O = bI
		P = bJ
		Q = bK
		R = bL
		S = bM
		T = 5
		goto a
	}
	goto aa
as:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(cN)))
	ep = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	bN = eo
	cO = ep
	goto at
aC:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bO
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bP
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	goto aB
au:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	cP = ew
	goto av
aw:
	ey = m.G0
	bd = ey - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = bN
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bc
	ez = *(*int32)(unsafe.Add(a, _consts[4]))
	bO = ez
	bP = bd
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4979(m, bO, 25349411, bP)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c5 = 0
	eP = m.G1
	if eP == 2 {
		goto aD
	}
	bR = 4
	c7 = c5
aE:
	eW = m.G1
	if eW == 2 {
		goto aF
	}
	c8 = c5
aG:
	e3 = m.G1
	if e3 == 0 {
		goto aH
	}
	bS = bR
	bT = c7
aI:
	e6 = m.G1
	c9 = 0
	if base.B2i32(e6 == c9)|base.B2i32(c8 == c9) != 0 {
		goto aJ
	}
aK:
	e8 = m.G1
	if e8 == 0 {
		goto aL
	}
aM:
	fi = m.G1
	if fi == 1 {
		E = cS
		F = cT
		G = cU
		H = bQ
		I = cV
		J = cW
		K = cX
		L = cY
		N = cZ
		O = c0
		P = c1
		Q = c2
		R = c3
		S = c4
		T = 6
		goto a
	}
	goto ae
aD:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(c6)))
	eV = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	bR = eU
	c7 = eV
	goto aE
aN:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bS
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = bT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	goto aM
aF:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	c8 = e2
	goto aG
aH:
	e4 = m.G0
	be = e4 - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be))) = bR
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bQ
	e5 = *(*int32)(unsafe.Add(a, _consts[4]))
	bS = e5
	bT = be
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4979(m, bS, 25349411, bT)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bT, bU, bV, bW, bX, d, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, Z, aE, g, aF, bk, aG, aH, aI int32
	var aJ, bl, bm, aK, aL, aM, bn, aN, aO, cf, cg, ch, ci, cj, ck, cl int32
	var o, cm, cn, aP, aQ, co, bo, cp, aR, h, af, aS, cq, bp, cr, cs int32
	var c, ct, aT, cu, k, l, p, n, bq, br, aa, aU, N, O, P, Q int32
	var R, cv, bs, ag, t, cw, ah, S, cx, aV, cy, cz, aW, cA, ai, cB int32
	var ab, cC, bt, bu, cD, aX, aY, bv, cE, bw, aZ, u, i, aj, ak, ac int32
	var al, q, r, s, cF, bx, cG, by, bz, bA, cH, bB, bC, v, a0, T int32
	var U, cI, cJ, cK, am, cL, cM, cN, a1, an, bD, bE, bF, bG, bH, bI int32
	var V, W, X, Y, cO, cP, cQ, ad, cR, cS, cT, a2, ao, a3, a4, a5 int32
	var a6, a7, a8, a9, cU, cV, cW, bJ, bK, bL, bM, bN, ba, bb, bc, bd int32
	var j, cX, bO, cY, cZ, w, ae, be, c0, ap, c1, c2, bf, bP, bQ, c3 int32
	var aq, ar, as, at, bg, bh, bi, bj, au, c4, c5, c6, bR, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, c7, bS, c8, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, c9, da, db, dc, dd, de, e, df int32
	var dg, dh int32
	f = 0
	bT = m.G1
	if bT == 2 {
		goto f
	}
	Z = l0
	aE = l1
	g = l2
	aF = f
	bk = f
	aG = f
	aH = f
	aI = f
	aJ = f
	bl = f
	bm = f
	aK = f
	aL = f
	aM = f
	bn = f
	aN = f
	aO = f
g:
	cf = m.G1
	if cf == 2 {
		goto h
	}
	o = f
i:
	cm = m.G1
	if cm == 0 {
		goto j
	}
	aR = bk
	h = bl
	af = bm
	aS = bn
k:
	cq = m.G1
	bp = 0
	if base.B2i32(cq == bp)|base.B2i32(o == bp) != 0 {
		goto l
	}
	c = aJ
m:
	ct = m.G1
	if ct != 0 {
		goto n
	}
	aT = base.B2i32(Z <= 0)
o:
	cu = m.G1
	if cu == 0 {
		goto p
	}
	k = aT
	l = aL
q:
	p = Z
	n = aE
	bq = aF
	br = aR
	aa = aG
	aU = aH
	N = aI
	O = aK
	P = aM
	Q = aN
	R = aO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto s
	}
	ag = bq
	t = br
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	ah = ag
	S = aU
v:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	aW = ah
x:
	cA = m.G1
	if cA != 0 {
		goto y
	}
	ai = base.B2i32(aW == 0)
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	u = ai
	i = t
	aj = aa
	ak = S
	ac = N
	al = O
	q = P
	r = Q
	s = R
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	v = aj
	a0 = ak
	T = ac
	U = al
D:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
	am = a0
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bG = v
	bH = am
	bI = T
J:
	V = bG
	W = bH
	X = bI
	Y = U
d:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	ad = u
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	cT = m.G1
	if cT == 0 {
		av = ad
		aw = i
		ax = V
		ay = W
		az = X
		aA = Y
		aB = q
		aC = r
		aD = s
		goto b
	}
	a2 = ad
	ao = i
	a3 = V
	a4 = W
	a5 = X
	a6 = Y
	a7 = q
	a8 = r
	a9 = s
O:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 5) != 0 {
		goto P
	}
	bJ = ao
Q:
	bK = a2
	bL = a3
	bM = a4
	bN = a5
	ba = a6
	bb = a7
	bc = a8
	bd = a9
	j = bJ
R:
	cX = m.G1
	if cX == 0 {
		goto S
	}
	bg = bK
	bh = j
	bi = bL
	bj = bM
	au = bN
T:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(o == 6) != 0 {
		goto U
	}
	bR = bg
V:
	av = bR
	aw = bh
	ax = bi
	ay = bj
	az = au
	aA = ba
	aB = bb
	aC = bc
	aD = bd
b:
	c7 = m.G1
	if c7 == 0 {
		goto W
	}
e:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 68
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = bY
	aE = ce
	g = bZ
	aF = b0
	bk = b1
	aG = b2
	aH = b3
	aI = b4
	aJ = b6
	bl = b5
	bm = b7
	aK = b8
	aL = b9
	aM = ca
	bn = cb
	aN = cc
	aO = cd
	goto g
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = L
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = K
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 68
	m.StepsLeft = b
	return 0
h:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	o = cl
	goto i
j:
	cn = m.G0
	aP = cn - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ&8192 != 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bo = co
Z:
	cp = *(*int32)(unsafe.Add(a, _consts[41]))
	aR = aQ
	h = aP
	af = cp
	aS = bo
	goto k
Y:
	bo = int32(uint32(aQ)>>15) & 127
	goto Z
l:
	m.StepsLeft = b - 1
	cr = Fn3907(m, af, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		x = Z
		y = aE
		z = aF
		A = aR
		B = aG
		C = aH
		D = aI
		E = aJ
		F = af
		G = aK
		H = aL
		I = aM
		J = aN
		K = aO
		L = 0
		goto a
	}
	c = cr
	goto m
n:
	aT = af
	goto o
p:
	if aT != 0 {
		goto e
	}
	k = g + 12
	l = g + 20
	goto q
s:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = base.B2i32(bs&1 == 0)
	t = bs
	goto t
u:
	if ag == 0 {
		bK = ag
		bL = aa
		bM = aU
		bN = N
		ba = O
		bb = P
		bc = Q
		bd = R
		j = t >> 1
		goto R
	}
	ah = h + 12
	S = h + 8
	goto v
w:
	aV = 1
	m.StepsLeft = b - 1
	cy = Fn8495(m, t, ah, S, aS, aV)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aV {
		x = p
		y = n
		z = ah
		A = t
		B = aa
		C = S
		D = N
		E = c
		F = k
		G = O
		H = l
		I = P
		J = Q
		K = R
		L = aV
		goto a
	}
	aW = cy
	goto x
y:
	ai = aW
	goto z
A:
	if ai != 0 {
		a2 = ai
		ao = t
		a3 = aa
		a4 = S
		a5 = N
		a6 = O
		a7 = P
		a8 = Q
		a9 = R
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cC = base.B2i32(ab <= 0)
	if ab <= 0 {
		av = cC
		aw = t
		ax = ab
		ay = S
		az = N
		aA = O
		aB = P
		aC = Q
		aD = R
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = bt & 8192
	if bu != 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aX = cD
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = aY & 8192
	if bv != 0 {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bw = cE
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = aZ + ab
	i = aX
	aj = ab
	ak = base.B2i32(aX <= aZ)
	ac = aZ
	al = bu
	q = aY
	r = bv
	s = bw
	goto B
aa:
	aX = int32(uint32(bt)>>15) & 127
	goto ab
ac:
	bw = int32(uint32(aY)>>15) & 127
	goto ad
C:
	if ak != 0 {
		V = aj
		W = ak
		X = ac
		Y = al
		goto d
	}
	if i < u {
		goto ae
	}
	bx = aj
af:
	if al != 0 {
		goto ag
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	by = cG
ah:
	if r != 0 {
		goto ai
	}
	bA = c + 12
	cH = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = bA
	bC = cH
aj:
	v = bx
	a0 = bB
	T = bC
	U = by + ac<<2
	goto D
ae:
	bx = i - ac
	goto af
ag:
	by = k
	goto ah
ai:
	bz = int32(uint32(q) >> 15)
	bB = bz
	bC = bz & 127
	goto aj
E:
	m.StepsLeft = b - 1
	cJ = Fn3928(m, c, v)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		x = p
		y = n
		z = u
		A = i
		B = v
		C = a0
		D = T
		E = c
		F = k
		G = U
		H = l
		I = q
		J = r
		K = s
		L = 2
		goto a
	}
	am = cJ
	goto F
G:
	m.StepsLeft = b - 1
	Fn3911(m, c, T, v, U, am)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = p
		y = n
		z = u
		A = i
		B = v
		C = am
		D = T
		E = c
		F = k
		G = U
		H = l
		I = q
		J = r
		K = s
		L = 3
		goto a
	}
	goto H
I:
	a1 = v + T
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&8192 == 0 {
		bF = c + 12
		*(*int32)(unsafe.Add(a, uint32(bF))) = a1
		bG = a1
		bH = bF
		bI = an
		goto J
	}
	bD = a1 << 15
	bE = bD | an&-4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	V = bD
	W = bE
	X = an
	Y = U
	goto d
K:
	cP = base.B2i32(u <= i)
	if u <= i {
		av = cP
		aw = i
		ax = V
		ay = W
		az = X
		aA = Y
		aB = q
		aC = r
		aD = s
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = s + cQ - 1
	goto L
M:
	m.StepsLeft = b - 1
	Fn3924(m, c, ad, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		x = p
		y = n
		z = ad
		A = i
		B = V
		C = W
		D = X
		E = c
		F = k
		G = Y
		H = l
		I = q
		J = r
		K = s
		L = 4
		goto a
	}
	goto N
P:
	m.StepsLeft = b - 1
	cV = Fn7346(m, ao)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		x = p
		y = n
		z = a2
		A = ao
		B = a3
		C = a4
		D = a5
		E = c
		F = k
		G = a6
		H = l
		I = a7
		J = a8
		K = a9
		L = 5
		goto a
	}
	bJ = cV
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if bO&8192 != 0 {
		goto ak
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	w = cY
	ae = cZ
al:
	be = 2
	c0 = base.B2i32(w == 0)
	if w == 0 {
		aq = ae
		ar = j
		as = c0
		at = be
		goto c
	}
	if j < 0 {
		goto am
	}
	c2 = base.B2i32(w <= j)
	if w <= j {
		aq = ae
		ar = j
		as = c2
		at = be
		goto c
	}
	bf = j
an:
	bP = bf << 2
	bQ = bP + ae
	c3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aq = bQ
	ar = bf
	as = bP
	at = c3
c:
	bg = aq
	bh = ar
	bi = w
	bj = as
	au = at
	goto T
ak:
	w = int32(uint32(bO)>>15) & 127
	ae = k
	goto al
am:
	ap = j + w
	c1 = base.B2i32(0 <= ap)
	if 0 <= ap {
		bf = ap
		goto an
	}
	aq = ae
	ar = ap
	as = c1
	at = be
	goto c
U:
	m.StepsLeft = b - 1
	c5 = Fn3927(m, c, au)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		x = p
		y = n
		z = bg
		A = bh
		B = bi
		C = bj
		D = au
		E = c
		F = k
		G = ba
		H = l
		I = bb
		J = bc
		K = bd
		L = 6
		goto a
	}
	bR = c5
	goto V
W:
	bS = p - 1
	if bS != 0 {
		p = bS
		n = n + 4
		bq = av
		br = aw
		aa = ax
		aU = ay
		N = az
		O = aA
		P = aB
		Q = aC
		R = aD
		goto r
	}
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = h + 4
	m.G0 = h + 16
	m.StepsLeft = b
	return c
}
func Fn4310(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ck, cl, cm, cn, co, l, cp, cq, cr, cs, ct, cu, cv, c, C int32
	var a4, N, u, a5, O, cw, cx, cy, cz, cA, cB, cC, i, cD, cE, a6 int32
	var cF, aE, f, cG, a7, aF, cH, a8, aG, cI, cJ, cK, cL, cM, a9, cN int32
	var cO, ba, bb, cP, cQ, cR, cS, cT, cU, cV, bc, cW, cX, bd, cY, P int32
	var Q, cZ, c0, be, R, c1, bf, c2, c3, bg, aH, c4, c5, c6, c7, c8 int32
	var c9, da, bh, db, dc, dd, bi, de, g, df, dg, dh, di, bj, S, v int32
	var dj, T, dk, dl, D, U, E, dm, dn, bk, do, V, dp, bl, dq, bm int32
	var bn, W, w, X, Y, dr, bo, bp, bq, br, aI, aJ, aK, Z, ds, aL int32
	var dt, du, aa, dv, dw, bs, bt, F, e, bu, ab, x, dx, bv, dy, dz int32
	var ac, dA, aM, aN, bw, bx, aO, y, dB, aP, dC, dD, dE, dF, dG, by int32
	var dH, dI, bz, bA, dJ, dK, dL, dM, dN, dO, dP, bB, dQ, dR, bC, dS int32
	var ad, ae, dT, dU, bD, af, dV, bE, dW, dX, bF, aQ, dY, dZ, d0, d1 int32
	var d2, d3, d4, bG, d5, d6, d7, bH, d8, h, d9, ea, bI, eb, bJ, z int32
	var ag, ec, ah, ed, ee, ai, G, H, ef, eg, eh, aj, ei, bK, ej, bL int32
	var bM, ak, A, al, am, bN, ek, bO, an, ao, ap, aq, ar, el, aR, bP int32
	var em, bQ, d, bR, as, at, en, eo, ep, au, B, eq, aS, aT, er, es int32
	var et, aU, eu, bS, bT, aV, I, ev, ew, av, ex, aw, ey, J, ez, eA int32
	var eB, eC, eD, ax, eE, eF, eG, eH, ay, bU, bV, bW, eI, eJ, eK, eL int32
	var eM, eN, eO, bX, eP, eQ, aW, bY, bZ, b0, b1, b2, eR, az, eS, b3 int32
	var aA, b4, aB, eT, b5, eU, b6, b7, b8, b9, ca, eV, aX, aY, eW, cb int32
	var aZ, eX, eY, eZ, e0, e1, e2, e3, e4, aC, e5, e6, e7, e8, cc, e9 int32
	var fa, a0, fb, fc, cd, ce, aD, K, a1, fd, fe, ff, L, fg, fh, fi int32
	var cf, fj, fk, j, fl, cg, fm, fn, a2, fo, ch, fp, fq, a3, ci, cj int32
	var fr, n, o, p, q, r, s, fs, ft, fu, fv, fw, fx, t, fy, fz int32
	var fA int32
	k = 0
	ck = m.G1
	if ck == 2 {
		goto t
	}
	c = l0
	C = k
	a4 = k
	N = k
	u = k
	a5 = k
	O = k
u:
	cw = m.G1
	if cw == 2 {
		goto v
	}
	i = k
w:
	cD = m.G1
	if cD == 0 {
		goto x
	}
	aE = a4
	f = a5
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	aF = aE
A:
	cH = m.G1
	a8 = 0
	if base.B2i32(cH == a8)|base.B2i32(i == a8) != 0 {
		goto B
	}
	g = N
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	S = C
	v = aF
E:
	dj = m.G1
	if dj == 0 {
		goto F
	}
	D = S
	U = g
	E = u
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
	V = U
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	bm = v
	bn = V
K:
	W = D
	w = bm
	X = bn
	Y = E
c:
	dr = m.G1
	if dr != 0 {
		goto L
	}
	bo = c + 16
	if w != 0 {
		goto M
	}
	bp = bo
N:
	bq = bo
	br = bp
O:
	aI = W
	aJ = bq
	aK = Y
	Z = br
e:
	ds = m.G1
	if ds != 0 {
		goto P
	}
	aL = base.B2i32(c == 0)
Q:
	dt = m.G1
	if dt == 0 {
		goto R
	}
	bs = Z
	bt = aL
S:
	F = aI
	e = bs
	bu = bt
	ab = aK
	x = O
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto U
	}
	ac = bu
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	aO = ac
	y = ab
X:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(i == 2) != 0 {
		goto Y
	}
	h = F
Z:
	d9 = m.G1
	if d9 == 0 {
		goto aa
	}
	z = aO
	ag = x
ab:
	ec = m.G1
	if ec == 0 {
		goto ac
	}
	ai = h
	G = y
	H = ag
ad:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 3) != 0 {
		goto ae
	}
	aj = ai
af:
	ei = m.G1
	if ei == 0 {
		goto ag
	}
	bL = aj
	bM = z
ah:
	ak = bL
	A = bM
	al = G
	am = H
d:
	if A != 0 {
		goto ai
	}
	bN = e + 16
aj:
	ek = m.G1
	if ek != 0 {
		goto ak
	}
	bO = bN
al:
	an = ak
	ao = A
	ap = al
	aq = am
	ar = bO
f:
	el = m.G1
	if el == 0 {
		goto am
	}
	bP = ar
an:
	em = m.G1
	if em == 0 {
		goto a
	}
	bQ = an
	d = bP
	bR = ao
	as = ap
	at = aq
ao:
	en = m.G1
	if en == 0 {
		goto ap
	}
	au = bQ
	B = bR
aq:
	eq = m.G1
	if eq == 0 {
		goto ar
	}
	aT = au
as:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 4) != 0 {
		goto at
	}
au:
	et = m.G1
	if et == 0 {
		goto av
	}
	bS = aT
	bT = B
aw:
	aV = bS
	I = bT
g:
	ev = m.G1
	if ev == 0 {
		goto ax
	}
	av = aV
ay:
	ex = m.G1
	if ex == 0 {
		goto az
	}
	aw = av
aA:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(i == 5) != 0 {
		goto aB
	}
aC:
	cc = aw
aD:
	e9 = m.G1
	if e9 == 0 {
		goto aE
	}
	a0 = cc
aF:
	fb = m.G1
	if fb == 0 {
		goto aG
	}
	aD = a0
	K = as
	a1 = at
aH:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(i == 6) != 0 {
		goto aI
	}
	L = aD
aJ:
	fg = m.G1
	if fg == 0 {
		goto aK
	}
aL:
	cf = L
aM:
	fj = m.G1
	if fj == 0 {
		goto aN
	}
a:
	fr = m.G1
	if fr == 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return
t:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 28
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cp
	C = cu
	a4 = cv
	N = cq
	u = cr
	a5 = cs
	O = ct
	goto u
b:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = s
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 28
	m.StepsLeft = b
	return
v:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	i = cC
	goto w
x:
	cE = m.G0
	a6 = cE - 16
	m.G0 = a6
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aE = base.B2i32(cF&1 == 0)
	f = a6
	goto y
z:
	if aE == 0 {
		goto aQ
	}
aR:
	aI = C
	aJ = N
	aK = u
	Z = c + 16
	goto e
aS:
	aF = a7
	goto A
aQ:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a7 != 0 {
		goto aS
	}
	goto aR
B:
	aG = 0
	cI = m.G1
	if cI == 2 {
		goto aT
	}
	ba = aG
	bb = aG
aU:
	cP = m.G1
	if cP == 2 {
		goto aV
	}
	bc = aG
aW:
	cW = m.G1
	if cW == 0 {
		goto aX
	}
	P = ba
	Q = bb
aY:
	cZ = m.G1
	if cZ == 0 {
		goto aZ
	}
	R = P
a0:
	c1 = m.G1
	bf = 0
	if base.B2i32(c1 == bf)|base.B2i32(bc == bf) != 0 {
		goto a1
	}
	bg = R
a2:
	aH = bg
h:
	c4 = m.G1
	if c4 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		n = C
		o = aF
		p = N
		q = u
		r = O
		s = 0
		goto b
	}
	g = bi
	goto C
aT:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = cN
	bb = cO
	goto aU
a4:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = R
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = Q
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bi = 0
	goto i
aV:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bc = cV
	goto aW
aX:
	cX = m.G0
	bd = cX - 16
	m.G0 = bd
	cY = *(*int32)(unsafe.Add(a, _consts[42]))
	P = cY
	Q = bd
	goto aY
aZ:
	if P == 0 {
		goto a5
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[43]))
	if c0 == 0 {
		aH = P
		goto h
	}
	m.StepsLeft = b - 1
	be = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = be
	R = be
	goto a0
a5:
	aH = 28489568
	goto h
a1:
	m.StepsLeft = b - 1
	c2 = Fn11085(m, R)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto a4
	}
	bg = c2
	goto a2
a3:
	m.G0 = Q + 16
	bi = aH
	goto i
D:
	if g == 0 {
		goto j
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if dg != 0 {
		goto j
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if dh == 0 {
		aI = C
		aJ = g
		aK = u
		Z = c + 16
		goto e
	}
j:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bj = 0
	S = base.B2i32(di&1 == bj)
	v = bj
	goto E
F:
	if S != 0 {
		W = S
		w = v
		X = g
		Y = u
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+96)))
	dk = base.B2i32(T == 0)
	if T == 0 {
		W = T
		w = v
		X = g
		Y = dk
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	D = T
	U = dl
	E = f + 8
	goto G
H:
	m.StepsLeft = b - 1
	dn = Fn9322(m, D, U, E)
	a = m.M
	b = m.StepsLeft
	bk = 1
	do = m.G1
	if do == bk {
		n = D
		o = v
		p = U
		q = E
		r = O
		s = bk
		goto b
	}
	V = dn
	goto I
J:
	bl = base.B2i32(V == 0)
	if V == 0 {
		W = D
		w = v
		X = bl
		Y = E
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = dq
	bn = bl
	goto K
L:
	bq = X
	br = w
	goto O
M:
	bp = w
	goto N
P:
	aL = aJ
	goto Q
R:
	if aL != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if du&31 != 2 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aa == 10 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if dv != 0 {
		goto a
	}
	dw = base.B2i32(aa == 0)
	if aa == 0 {
		goto a
	}
	bs = aa
	bt = dw
	goto S
U:
	if e&3 == 0 {
		goto a6
	}
a7:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ac = base.B2i32(dz&1 == 0)
	goto V
a6:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	dy = base.B2i32(bv&31 == 2)
	if bv&31 == 2 {
		bQ = F
		d = e
		bR = dy
		as = ab
		at = x
		goto ao
	}
	goto a7
W:
	if ac == 0 {
		goto a8
	}
	bw = ac
	bx = ab
a9:
	an = F
	ao = bw
	ap = bx
	aq = x
	ar = e + 16
	goto f
ba:
	aO = aN
	y = aM
	goto X
a8:
	aM = e + 96
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		goto ba
	}
	bw = aN
	bx = aM
	goto a9
Y:
	aP = 0
	dC = m.G1
	if dC == 2 {
		goto bb
	}
	bz = aP
	bA = aP
bc:
	dJ = m.G1
	if dJ == 2 {
		goto bd
	}
	bB = aP
be:
	dQ = m.G1
	if dQ == 0 {
		goto bf
	}
	ad = bz
	ae = bA
bg:
	dT = m.G1
	if dT == 0 {
		goto bh
	}
	af = ad
bi:
	dV = m.G1
	bE = 0
	if base.B2i32(dV == bE)|base.B2i32(bB == bE) != 0 {
		goto bj
	}
	bF = af
bk:
	aQ = bF
k:
	dY = m.G1
	if dY == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d8 = m.G1
	if d8 == 1 {
		n = F
		o = e
		p = aO
		q = y
		r = x
		s = 2
		goto b
	}
	h = bH
	goto Z
bb:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(by)))
	dI = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bz = dH
	bA = dI
	goto bc
bm:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = af
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = ae
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	bH = 0
	goto l
bd:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bB = dP
	goto be
bf:
	dR = m.G0
	bC = dR - 16
	m.G0 = bC
	dS = *(*int32)(unsafe.Add(a, _consts[42]))
	ad = dS
	ae = bC
	goto bg
bh:
	if ad == 0 {
		goto bn
	}
	dU = *(*int32)(unsafe.Add(a, _consts[43]))
	if dU == 0 {
		aQ = ad
		goto k
	}
	m.StepsLeft = b - 1
	bD = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bD
	af = bD
	goto bi
bn:
	aQ = 28489568
	goto k
bj:
	m.StepsLeft = b - 1
	dW = Fn11085(m, af)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto bm
	}
	bF = dW
	goto bk
bl:
	m.G0 = ae + 16
	bH = aQ
	goto l
aa:
	if h == 0 {
		goto m
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if ea != 0 {
		goto m
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bI == 0 {
		an = h
		ao = bI
		ap = y
		aq = x
		ar = e + 16
		goto f
	}
m:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bJ = 0
	z = bJ
	ag = base.B2i32(eb&1 == bJ)
	goto ab
ac:
	if ag != 0 {
		ak = h
		A = z
		al = y
		am = ag
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	ed = base.B2i32(ah == 0)
	if ah == 0 {
		ak = h
		A = z
		al = ah
		am = ed
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = ee
	G = ah
	H = f + 12
	goto ad
ae:
	m.StepsLeft = b - 1
	eg = Fn9322(m, G, ai, H)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		n = ai
		o = e
		p = z
		q = G
		r = H
		s = 3
		goto b
	}
	aj = eg
	goto af
ag:
	bK = base.B2i32(aj == 0)
	if aj == 0 {
		ak = bK
		A = z
		al = G
		am = H
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = bK
	bM = ej
	goto ah
ai:
	bN = A
	goto aj
ak:
	bO = e
	goto al
am:
	aR = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if aR != 0 {
		F = an
		e = aR
		bu = ao
		ab = ap
		x = aq
		goto T
	}
	bP = aR
	goto an
ap:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	ep = *(*int32)(unsafe.Add(a, _consts[44]))
	au = base.B2i32(ep == d)
	B = eo
	goto aq
ar:
	if au != 0 {
		aV = au
		I = B
		goto g
	}
	aS = B & 65535
	if aS != 0 {
		aV = aS
		I = B
		goto g
	}
	aT = aS
	goto as
at:
	m.StepsLeft = b - 1
	Fn4310(m, d)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		n = aT
		o = d
		p = B
		q = as
		r = at
		s = 4
		goto b
	}
	goto au
av:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	eu = base.B2i32(aU == 0)
	if aU == 0 {
		goto a
	}
	bS = eu
	bT = aU
	goto aw
ax:
	ew = *(*int32)(unsafe.Add(a, _consts[45]))
	av = ew
	goto ay
az:
	if av != 0 {
		cc = av
		goto aD
	}
	aw = f + 4
	goto aA
aB:
	J = 0
	ez = m.G1
	if ez == 2 {
		goto bo
	}
	ay = aw
	bU = J
	bV = J
	bW = J
bp:
	eI = m.G1
	if eI == 2 {
		goto bq
	}
	bX = J
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	b3 = J
	aA = bU
	b4 = bV
	aB = bW
bt:
	eT = m.G1
	if eT == 0 {
		goto bu
	}
	aY = b4
bv:
	eW = m.G1
	cb = 0
	if base.B2i32(eW == cb)|base.B2i32(bX == cb) != 0 {
		goto bw
	}
n:
	eY = m.G1
	if eY == 0 {
		goto bx
	}
o:
	e8 = m.G1
	if e8 == 1 {
		n = aw
		o = d
		p = I
		q = as
		r = at
		s = 5
		goto b
	}
	goto aC
bo:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 16
	eD = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(ax)))
	eF = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = eE
	bU = eH
	bV = eF
	bW = eG
	goto bp
by:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aZ
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aA
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto o
bq:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bX = eO
	goto br
bs:
	eQ = m.G0
	aW = eQ - 16
	m.G0 = aW
	bY = *(*int32)(unsafe.Add(a, _consts[46]))
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
	if bZ != 0 {
		az = bZ
		goto p
	}
	m.StepsLeft = b - 1
	b0 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		az = b1
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	az = eR
p:
	eS = *(*int32)(unsafe.Add(a, uint32(bY+44)))
	b3 = base.B2i32(az != eS)
	aA = aW
	b4 = az
	aB = bY
	goto bt
bu:
	if b3 == 0 {
		goto bz
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b7 != 0 {
		aX = b7
		goto q
	}
	m.StepsLeft = b - 1
	b8 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b8
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b8+28)))
	if ca == b9 {
		aX = b9
		goto q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	aX = eV
q:
	aY = aX
	goto bv
bz:
	b5 = aB + 48
	eU = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = eU + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	*(*int32)(unsafe.Add(a, uint32(ay))) = b6
	goto n
bw:
	aZ = 0
	m.StepsLeft = b - 1
	Fn11375(m, aY, aB, aZ, aZ, ay)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto by
	}
	goto n
bx:
	m.G0 = aA + 16
	goto o
aE:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d+93))))
	a0 = base.B2i32(fa != 1)
	goto aF
aG:
	if a0 != 0 {
		cd = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
		ce = cd << 2
		aD = ce + 4
		K = ce
		a1 = cd
		goto aH
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d+52)))
	cf = fc
	goto aM
aI:
	m.StepsLeft = b - 1
	fe = Fn5715(m, aD)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		n = aD
		o = d
		p = I
		q = K
		r = a1
		s = 6
		goto b
	}
	L = fe
	goto aJ
aK:
	if a1 == 0 {
		goto r
	}
	if K == 0 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d+52)))
	base.MemoryCopy(m, L, fh, K)
r:
	*(*int32)(unsafe.Add(a, uint32(L+K))) = d
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(d+93))) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(d+52))) = L
	goto aL
aN:
	fk = *(*int32)(unsafe.Add(a, _consts[45]))
	if fk == 0 {
		goto bA
	}
bB:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(c+93))) = uint8(fq)
	*(*int32)(unsafe.Add(a, uint32(c+52))) = cf
	a3 = 65535
	ci = I&a3 + 1
	if uint32(ci) < uint32(a3) {
		goto bC
	}
	cj = a3
bD:
	*(*uint16)(unsafe.Add(a, uint32(c+88))) = uint16(cj)
	goto a
bA:
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	fl = *(*int32)(unsafe.Add(a, uint32(j+184)))
	cg = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if fl != cg {
		goto s
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j+188)))
	fn = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if fm != fn {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9990(m, j, cg)
	a = m.M
	b = m.StepsLeft
s:
	a2 = j + 48
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	ch = fo - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ch
	*(*int32)(unsafe.Add(a, uint32(f+4))) = ch
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fp == 0 {
		goto bE
	}
bF:
	goto bB
bE:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto bF
bC:
	cj = ci
	goto bD
aO:
	m.G0 = f + 16
	goto aP
}
func Fn4463(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b8, b9, ca, cb, cc, A, cd, ce, cf, cg, ch, ci, cj, ck, c int32
	var aU, T, aD, aE, aV, aj, aF, cl, cm, cn, co, cp, cq, cr, j, cs int32
	var aW, aX, aG, E, ct, aY, U, cu, cv, cw, cx, cy, ak, cz, cA, cB int32
	var cC, V, aZ, a0, a1, cD, cE, cF, cG, cH, cI, cJ, W, cK, a2, a3 int32
	var a4, F, B, aH, cL, al, cM, cN, aI, cO, a5, cP, cQ, a6, w, cR int32
	var a7, x, X, cS, cT, K, cU, cV, am, cW, cX, a8, cY, aJ, cZ, an int32
	var c0, c1, c2, a9, Y, ao, Z, c3, c4, c5, ba, c6, ap, aq, ar, as int32
	var at, c7, c8, c9, da, db, dc, au, dd, de, df, aK, dg, d, dh, bb int32
	var aa, di, dj, e, k, dk, dl, av, dm, aL, aM, dn, bc, do, dp, dq int32
	var dr, ds, dt, du, L, dv, dw, dx, dy, dz, dA, dB, bd, dC, dD, be int32
	var bf, dE, bg, dF, dG, aN, dH, dI, bh, bi, dJ, dK, dL, dM, dN, dO int32
	var bj, dP, dQ, dR, dS, dT, bk, bl, dU, bm, dV, dW, bn, h, ab, y int32
	var dX, N, ac, dY, dZ, G, d0, d1, d2, aO, d3, d4, d5, d6, d7, bo int32
	var d8, d9, ad, bp, ea, eb, ec, ed, ee, ef, eg, bq, eh, aw, br, ei int32
	var bs, ej, bt, ek, el, bu, em, en, bv, bw, eo, ep, eq, er, es, et int32
	var eu, bx, ev, ew, ex, by, ey, bz, ae, ez, ax, ay, eA, bA, eB, eC int32
	var bB, O, H, n, eD, eE, eF, g, eG, eH, f, eI, eJ, bC, eK, aP int32
	var eL, bD, eM, eN, eO, eP, eQ, eR, eS, P, eT, eU, eV, eW, eX, eY int32
	var eZ, bE, e0, e1, bF, bG, e2, bH, e3, e4, aQ, e5, e6, bI, bJ, e7 int32
	var e8, e9, fa, fb, fc, bK, fd, fe, ff, fg, fh, bL, fi, bM, fj, bN int32
	var fk, bO, bP, af, i, l, fl, az, fm, bQ, fn, ag, fo, fp, fq, aR int32
	var fr, fs, ft, fu, fv, bR, fw, fx, ah, bS, fy, fz, fA, fB, fC, fD int32
	var fE, bT, fF, aA, bU, fG, bV, fH, bW, fI, fJ, bX, fK, fL, bY, bZ int32
	var fM, fN, fO, fP, fQ, fR, fS, b0, fT, fU, fV, b1, fW, b2, I, fX int32
	var b3, aS, fY, b4, fZ, f0, b5, Q, R, C, f1, f2, f3, J, f4, f5 int32
	var f6, f7, aT, aB, f8, f9, ga, b6, S, ai, aC, gb, gc, gd, b7, ge int32
	var o, p, q, r, s, t, u, v, gf, gg, gh, gi, gj, gk, D, gl int32
	var gm, gn int32
	var gp, gq, gr, gs int64
	z = 0
	b8 = m.G1
	if b8 == 2 {
		goto q
	}
	c = l0
	aU = z
	T = z
	aD = z
	aE = z
	aV = z
	aj = z
	aF = z
r:
	cl = m.G1
	if cl == 2 {
		goto s
	}
	j = z
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	aG = aU
	E = aV
v:
	ct = m.G1
	aY = 0
	if base.B2i32(ct == aY)|base.B2i32(j == aY) != 0 {
		goto w
	}
	d = aE
x:
	dh = m.G1
	if dh == 0 {
		goto y
	}
	e = aG
	k = aF
z:
	dk = m.G1
	if dk == 0 {
		goto A
	}
	aL = T
	aM = aD
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	bm = aM
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	bn = e
F:
	h = bn
	ab = aL
	y = bm
b:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	N = ab
	ac = aj
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	G = ac
J:
	d0 = m.G1
	if d0 == 0 {
		goto K
	}
L:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	bz = h
N:
	ae = bz
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	ax = ae
	ay = N
Q:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
	bB = ay
S:
	O = ax
	H = bB
	n = G
c:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
	g = H
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	f = O
W:
	eI = m.G1
	if eI == 0 {
		goto X
	}
	aP = y
Y:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 5) != 0 {
		goto Z
	}
	bM = aP
aa:
	fj = m.G1
	if fj == 0 {
		goto ab
	}
	bO = c
	bP = f
ac:
	af = bO
	i = bP
	l = bM
d:
	fl = m.G1
	if fl != 0 {
		goto ad
	}
	az = base.B2i32(i == 0)
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	ag = az
ag:
	fo = m.G1
	if fo == 0 {
		goto ah
	}
ai:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
	b2 = ag
ak:
	I = b2
al:
	fX = m.G1
	if fX == 0 {
		goto am
	}
	aS = i
an:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
	b5 = d
ap:
	Q = I
	R = aS
	C = b5
e:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(j == 8) != 0 {
		goto aq
	}
	J = Q
ar:
	f4 = m.G1
	if f4 == 0 {
		goto as
	}
	aT = R
	aB = l
at:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(j == 9) != 0 {
		goto au
	}
	b6 = J
av:
	S = b6
	ai = aT
	aC = aB
i:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(j == 10) != 0 {
		goto aw
	}
	b7 = S
ax:
	ge = m.G1
	if ge == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 32
	cc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cd
	aU = ck
	T = ce
	aD = cf
	aE = ch
	aV = cg
	aj = ci
	aF = cj
	goto r
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = v
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = u
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 32
	m.StepsLeft = b
	return 0
s:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	j = cr
	goto t
u:
	aW = m.G0
	aX = aW - 32
	m.G0 = aX
	aG = aW
	E = aX
	goto v
w:
	U = 0
	cu = m.G1
	if cu == 2 {
		goto az
	}
	V = c
	aZ = U
	a0 = U
	a1 = U
aA:
	cD = m.G1
	if cD == 2 {
		goto aB
	}
	W = U
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	a4 = U
	F = aZ
	B = a0
	aH = a1
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	aI = aH
aG:
	cO = m.G1
	a5 = 0
	if base.B2i32(cO == a5)|base.B2i32(W == a5) != 0 {
		goto aH
	}
	a6 = aI
aI:
	w = a6
f:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
	x = V
	X = F
aK:
	cS = m.G1
	if cS == 0 {
		goto aL
	}
	K = X
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
	am = x
aO:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(W == 1) != 0 {
		goto aP
	}
	aJ = am
aQ:
	cZ = m.G1
	if cZ == 0 {
		goto aR
	}
	an = aJ
aS:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(W == 2) != 0 {
		goto aT
	}
	a9 = B
aU:
	Y = an
	ao = K
	Z = a9
j:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(W == 3) != 0 {
		goto aV
	}
	ba = Y
aW:
	c6 = m.G1
	if c6 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dg = m.G1
	if dg == 1 {
		o = c
		p = aG
		q = T
		r = aD
		s = aE
		t = aj
		u = aF
		v = 0
		goto a
	}
	d = aK
	goto x
az:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	cA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	V = cz
	aZ = cA
	a0 = cC
	a1 = cB
	goto aA
g:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = at
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ap
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ar
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	aK = 0
	goto k
aB:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	W = cJ
	goto aC
aD:
	a2 = 3
	a3 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	a4 = base.B2i32(a3 == 0)
	F = a3
	B = a2
	aH = a2
	goto aE
aF:
	if a4 != 0 {
		w = aH
		goto f
	}
	al = 3
	if F&al != 0 {
		w = al
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	switch cM&31 - 4 {
	case 0:
	default:
		w = al
		goto f
	case 11:
		goto aY
	}
	aI = al
	goto aG
aY:
	cN = *(*int32)(unsafe.Add(a, uint32(F+16)))
	w = cN
	goto f
aH:
	m.StepsLeft = b - 1
	cP = Fn8608(m, F)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ap = V
		aq = F
		ar = B
		as = aI
		at = 0
		goto g
	}
	a6 = cP
	goto aI
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	x = a7
	X = base.B2i32(a7 == 0)
	goto aK
aL:
	if X != 0 {
		Y = x
		ao = X
		Z = B
		goto j
	}
	if x&3 != 0 {
		Y = x
		ao = X
		Z = B
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	K = cT&31 - 4
	goto aM
aN:
	switch K {
	case 0:
		an = x
		goto aS
	default:
		Y = x
		ao = K
		Z = B
		goto j
	case 11:
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x+16)))
	am = cV
	goto aO
aP:
	m.StepsLeft = b - 1
	cX = Fn8593(m, w, am)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cY = m.G1
	if cY == a8 {
		ap = am
		aq = K
		ar = B
		as = w
		at = a8
		goto g
	}
	aJ = cX
	goto aQ
aR:
	aK = aJ
	goto k
aT:
	m.StepsLeft = b - 1
	c1 = Fn8608(m, an)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ap = an
		aq = K
		ar = B
		as = w
		at = 2
		goto g
	}
	a9 = c1
	goto aU
aV:
	m.StepsLeft = b - 1
	c4 = Fn8593(m, w, Z)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ap = Y
		aq = ao
		ar = Z
		as = w
		at = 3
		goto g
	}
	ba = c4
	goto aW
aX:
	aK = ba
	goto k
y:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	aa = c + 4
h:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	dj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = dj
	k = di
	goto z
l:
	switch c {
	case 0:
		aa = 28505444
		goto h
	default:
	case 2:
		goto aZ
	case 6:
		goto a0
	}
	if c&1 != 0 {
		goto a1
	}
	bb = 28506972
a2:
	aa = bb
	goto h
a0:
	aa = 28505440
	goto h
aZ:
	aa = 28505436
	goto h
a1:
	bb = 28505372
	goto a2
A:
	if e == 0 {
		goto a3
	}
	if e&3 != 0 {
		goto a4
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	av = dl&31 - 4
	switch av {
	case 0:
		goto a5
	default:
		h = e
		ab = av
		y = e
		goto b
	case 11:
		goto a6
	}
a3:
	h = e
	ab = T
	y = e
	goto b
a4:
	h = e
	ab = T
	y = e
	goto b
a5:
	aL = av
	aM = e
	goto B
a6:
	dm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = e
	ab = av
	y = dm
	goto b
C:
	bc = 0
	do = m.G1
	if do == 2 {
		goto a7
	}
	L = e
a8:
	dv = m.G1
	if dv == 2 {
		goto a9
	}
	bd = bc
ba:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto bb
	}
	gp = *(*int64)(unsafe.Add(a, uint32(L+12)))
	be = base.B2i32(9218868437227405311 < uint64(gp&9223372036854775807))
bc:
	if be != 0 {
		goto bd
	}
	bf = 1
be:
	if bf != 0 {
		goto bf
	}
	bi = L
bg:
	dJ = m.G1
	if dJ == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bl = 1
	dU = m.G1
	if dU == bl {
		o = c
		p = e
		q = aL
		r = aM
		s = d
		t = aj
		u = k
		v = bl
		goto a
	}
	bm = bk
	goto D
a7:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	L = du
	goto a8
bi:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bj
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = L
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bj
	bk = 0
	goto m
a9:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bd = dB
	goto ba
bb:
	be = bc
	goto bc
bd:
	bf = dC
	goto be
bf:
	dE = m.G1
	bg = 0
	if base.B2i32(dE == bg)|base.B2i32(bd == bg) != 0 {
		goto bj
	}
	aN = L
bk:
	dH = m.G1
	if dH != 0 {
		goto bl
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	bh = dI
bm:
	bi = bh
	goto bg
bj:
	m.StepsLeft = b - 1
	dF = Fn8577(m, L)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto bi
	}
	aN = dF
	goto bk
bl:
	bh = aN
	goto bm
bh:
	bk = bi
	goto m
E:
	dW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bn = dW
	goto F
G:
	N = d
	ac = base.B2i32(h == 0)
	goto H
I:
	if ac != 0 {
		O = h
		H = N
		n = ac
		goto c
	}
	if h&3 != 0 {
		O = h
		H = N
		n = ac
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	G = dZ&31 - 4
	goto J
K:
	switch G {
	case 0:
	default:
		O = h
		H = N
		n = G
		goto c
	case 11:
		goto bn
	}
	goto L
bn:
	d1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ae = d1
	goto O
M:
	aO = 0
	d3 = m.G1
	if d3 == 2 {
		goto bo
	}
	ad = h
	bp = aO
bp:
	ea = m.G1
	if ea == 2 {
		goto bq
	}
	bq = aO
br:
	eh = m.G1
	if eh != 0 {
		goto bs
	}
	gq = *(*int64)(unsafe.Add(a, uint32(ad+12)))
	aw = 3
	br = base.B2i32(9218868437227405311 < uint64(gq&9223372036854775807))
bt:
	ei = m.G1
	bs = 0
	if br&base.B2i32(ei == bs) == bs {
		goto bu
	}
	bw = aw
bv:
	eo = m.G1
	if eo == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ey = m.G1
	if ey == 1 {
		o = c
		p = h
		q = N
		r = y
		s = d
		t = G
		u = k
		v = 2
		goto a
	}
	bz = by
	goto N
bo:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ad = d8
	bp = d9
	goto bp
bx:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aw
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	by = 0
	goto n
bq:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bq = eg
	goto br
bs:
	aw = bp
	br = aO
	goto bt
bu:
	ej = m.G1
	bt = 0
	if base.B2i32(ej == bt)|base.B2i32(bq == bt) != 0 {
		goto by
	}
	bu = ad
bz:
	em = m.G1
	if em != 0 {
		goto bA
	}
	en = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	bv = en
bB:
	bw = bv
	goto bv
by:
	m.StepsLeft = b - 1
	ek = Fn8577(m, ad)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bx
	}
	bu = ek
	goto bz
bA:
	bv = aw
	goto bB
bw:
	by = bw
	goto n
P:
	if ae == 3 {
		O = ae
		H = d
		n = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ae
	ax = E + 16
	ay = d
	goto Q
R:
	bA = 1
	m.StepsLeft = b - 1
	eB = Fn10772(m, ay, 47, bA, ax)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bA {
		o = c
		p = ax
		q = ay
		r = y
		s = d
		t = G
		u = k
		v = 3
		goto a
	}
	bB = eB
	goto S
T:
	m.StepsLeft = b - 1
	eE = Fn4426(m, y, H)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		o = c
		p = O
		q = H
		r = y
		s = d
		t = n
		u = k
		v = 4
		goto a
	}
	g = eE
	goto U
V:
	eH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f = eH
	goto W
X:
	if f == 0 {
		goto bC
	}
	if f&3 != 0 {
		goto bD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	switch eJ&31 - 4 {
	case 0:
		goto bE
	default:
		af = c
		i = f
		l = f
		goto d
	case 11:
		goto bF
	}
bC:
	af = c
	i = f
	l = f
	goto d
bD:
	af = c
	i = f
	l = f
	goto d
bE:
	aP = f
	goto Y
bF:
	bC = f + 12
	eK = *(*int32)(unsafe.Add(a, uint32(bC)))
	af = bC
	i = f
	l = eK
	goto d
Z:
	bD = 0
	eM = m.G1
	if eM == 2 {
		goto bG
	}
	P = f
bH:
	eT = m.G1
	if eT == 2 {
		goto bI
	}
	bE = bD
bJ:
	e0 = m.G1
	e1 = m.G1
	if e1 != 0 {
		goto bK
	}
	gr = *(*int64)(unsafe.Add(a, uint32(P+12)))
	bF = base.B2i32(9218868437227405311 < uint64(gr&9223372036854775807))
bL:
	if bF != 0 {
		goto bM
	}
	bG = 1
bN:
	if bG != 0 {
		goto bO
	}
	bJ = P
bP:
	e7 = m.G1
	if e7 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fi = m.G1
	if fi == 1 {
		o = c
		p = f
		q = g
		r = aP
		s = d
		t = n
		u = k
		v = 5
		goto a
	}
	bM = bL
	goto aa
bG:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	P = eS
	goto bH
bR:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bK
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = P
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bK
	bL = 0
	goto o
bI:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bE = eZ
	goto bJ
bK:
	bF = bD
	goto bL
bM:
	bG = e0
	goto bN
bO:
	e2 = m.G1
	bH = 0
	if base.B2i32(e2 == bH)|base.B2i32(bE == bH) != 0 {
		goto bS
	}
	aQ = P
bT:
	e5 = m.G1
	if e5 != 0 {
		goto bU
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	bI = e6
bV:
	bJ = bI
	goto bP
bS:
	m.StepsLeft = b - 1
	e3 = Fn8577(m, P)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bR
	}
	aQ = e3
	goto bT
bU:
	bI = aQ
	goto bV
bQ:
	bL = bJ
	goto o
ab:
	bN = c + 16
	fk = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = bN
	bP = fk
	goto ac
ad:
	az = af
	goto ae
af:
	if az != 0 {
		Q = az
		R = i
		C = d
		goto e
	}
	bQ = i & 3
	if bQ != 0 {
		Q = bQ
		R = i
		C = d
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = fn&31 - 4
	goto ag
ah:
	switch ag {
	case 0:
	default:
		Q = ag
		R = i
		C = d
		goto e
	case 11:
		goto bW
	}
	goto ai
bW:
	fp = *(*int32)(unsafe.Add(a, uint32(i+16)))
	I = fp
	goto al
aj:
	aR = 0
	fr = m.G1
	if fr == 2 {
		goto bX
	}
	ah = i
	bS = aR
bY:
	fy = m.G1
	if fy == 2 {
		goto bZ
	}
	bT = aR
b0:
	fF = m.G1
	if fF != 0 {
		goto b1
	}
	gs = *(*int64)(unsafe.Add(a, uint32(ah+12)))
	aA = 3
	bU = base.B2i32(9218868437227405311 < uint64(gs&9223372036854775807))
b2:
	fG = m.G1
	bV = 0
	if bU&base.B2i32(fG == bV) == bV {
		goto b3
	}
	bZ = aA
b4:
	fM = m.G1
	if fM == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fW = m.G1
	if fW == 1 {
		o = ag
		p = i
		q = g
		r = l
		s = d
		t = n
		u = k
		v = 6
		goto a
	}
	b2 = b1
	goto ak
bX:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	fx = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	ah = fw
	bS = fx
	goto bY
b6:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ah
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aA
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	b1 = 0
	goto p
bZ:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bT = fE
	goto b0
b1:
	aA = bS
	bU = aR
	goto b2
b3:
	fH = m.G1
	bW = 0
	if base.B2i32(fH == bW)|base.B2i32(bT == bW) != 0 {
		goto b7
	}
	bX = ah
b8:
	fK = m.G1
	if fK != 0 {
		goto b9
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	bY = fL
ca:
	bZ = bY
	goto b4
b7:
	m.StepsLeft = b - 1
	fI = Fn8577(m, ah)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto b6
	}
	bX = fI
	goto b8
b9:
	bY = aA
	goto ca
b5:
	b1 = bZ
	goto p
am:
	b3 = base.B2i32(I == 3)
	if I == 3 {
		Q = I
		R = b3
		C = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = I
	aS = b3
	goto an
ao:
	b4 = 1
	m.StepsLeft = b - 1
	fZ = Fn10772(m, d, 47, b4, E)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == b4 {
		o = I
		p = aS
		q = g
		r = l
		s = d
		t = n
		u = k
		v = 7
		goto a
	}
	b5 = fZ
	goto ap
aq:
	m.StepsLeft = b - 1
	f2 = Fn4426(m, l, C)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		o = Q
		p = R
		q = g
		r = l
		s = C
		t = n
		u = k
		v = 8
		goto a
	}
	J = f2
	goto ar
as:
	if g == 0 {
		goto cb
	}
	if g&3 != 0 {
		goto cc
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if f5&31 != 14 {
		goto cd
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aT = f7
	aB = f6
	goto at
cb:
	S = J
	ai = g
	aC = l
	goto i
cc:
	S = J
	ai = g
	aC = l
	goto i
cd:
	S = J
	ai = g
	aC = l
	goto i
au:
	m.StepsLeft = b - 1
	f9 = Fn4418(m, aB, J)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		o = J
		p = aT
		q = g
		r = aB
		s = C
		t = n
		u = k
		v = 9
		goto a
	}
	b6 = f9
	goto av
aw:
	m.StepsLeft = b - 1
	gc = Fn4412(m, k, ai, S)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		o = S
		p = ai
		q = g
		r = aC
		s = C
		t = n
		u = k
		v = 10
		goto a
	}
	b7 = gc
	goto ax
ay:
	m.G0 = E + 32
	m.StepsLeft = b
	return b7
}
func Fn4888(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cE, cF, cG, cH, cI, l, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var k, bG, ae, af, ag, r, G, bH, s, cS, cT, cU, cV, cW, cX, cY int32
	var n, cZ, c0, bI, U, ah, c1, c2, bJ, bK, av, Q, bb, c3, ai, c4 int32
	var bL, bc, bd, be, c5, bM, c6, c7, bf, aj, c8, bN, c9, bg, aw, ak int32
	var da, R, db, bO, bP, bQ, dc, bR, ax, bh, ay, bi, dd, de, df, dg int32
	var dh, di, dj, dk, az, dl, dm, dn, do, dp, dq, dr, ds, bS, bT, dt int32
	var du, bU, dv, dw, dx, dy, dz, dA, bV, dB, dC, dD, dE, dF, bW, bX int32
	var dG, h, dH, bY, bZ, b0, b1, H, b2, al, b3, aA, V, am, dI, b4 int32
	var aB, bj, dJ, b5, dK, dL, dM, b6, b7, b8, b9, e, i, ca, f, cb int32
	var j, g, dN, cc, cd, dO, dP, ce, cf, aC, c, aD, dQ, cg, ch, ci int32
	var bk, dR, cj, dS, dT, dU, dV, dW, bl, dX, dY, d, ck, dZ, d0, d1 int32
	var d2, d3, d4, d5, W, d6, bm, d7, d8, cl, cm, bn, d9, cn, ea, eb int32
	var co, ec, ed, X, ee, ef, cp, eg, eh, ei, ej, ek, el, em, en, eo int32
	var cq, ep, eq, cr, er, an, ao, es, et, eu, ev, ew, ex, bo, ey, ez int32
	var eA, eB, eC, cs, ap, eD, ct, aE, eE, cu, aF, aG, aH, eF, cv, eG int32
	var eH, bp, eI, Y, bq, Z, aq, S, aa, ab, eJ, eK, aI, eL, br, eM int32
	var eN, eO, eP, eQ, aJ, eR, eS, eT, eU, aK, bs, bt, bu, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, cw, cx, e3, e4, cy, e5, e6, e7, e8, e9, fa int32
	var fb, aL, fc, fd, fe, cz, ff, aM, fg, ar, cA, bv, bw, fh, fi, fj int32
	var cB, fk, cC, I, J, t, K, L, N, O, fl, aN, bx, aO, as, aP int32
	var aQ, aR, fm, fn, fo, by, fp, bz, aS, aT, aU, aV, aW, aX, aY, fq int32
	var fr, aZ, fs, ft, fu, at, a0, a1, a2, a3, a4, a5, a6, fv, fw, fx int32
	var u, v, w, x, y, z, A, B, C, fy, fz, fA, fB, fC, fD, o int32
	var fE, fF, fG int32
	var fH, D, a7, E, fI, T, fJ, fK, bA, bB, fL, bC, bD, cD, fM, au float64
	var ac, bE, bF, p, ad, P, a8, a9, ba, F float64
	q = 0
	cE = m.G1
	if cE == 2 {
		goto l
	}
	k = l0
	bG = q
	ae = q
	af = q
	ag = q
	r = q
	G = q
	bH = q
	s = q
	D = float64(0)
m:
	cS = m.G1
	if cS == 2 {
		goto n
	}
	n = q
o:
	cZ = m.G1
	if cZ == 0 {
		goto p
	}
	U = bG
	ah = bH
q:
	c1 = m.G1
	if c1 == 0 {
		goto r
	}
	av = U
	Q = af
	bb = ag
s:
	c3 = m.G1
	if c3 == 0 {
		goto t
	}
	bd = ae
	be = bb
u:
	c5 = m.G1
	bM = 0
	if base.B2i32(c5 == bM)|base.B2i32(n == bM) != 0 {
		goto v
	}
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	bf = bd
	aj = be
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	aw = k
	ak = av
A:
	da = m.G1
	if da == 0 {
		goto B
	}
	ax = aw
	bh = ak
	ay = bf
	bi = G
C:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
	h = r
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	bZ = ax
	b0 = aj
	b1 = s
G:
	H = bZ
	b2 = bh
	al = ay
	b3 = Q
	aA = b0
	V = bi
	am = b1
	a7 = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto I
	}
	aB = b2
	bj = b3
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	b7 = aB
	b8 = bj
	b9 = aA
	e = V
	i = am
L:
	ca = H
	f = b7
	cb = al
	j = b8
	g = b9
	E = a7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto N
	}
	c = ca
	aD = cb
O:
	dQ = m.G1
	if dQ == 0 {
		goto P
	}
	bk = aD
Q:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(n == 2) != 0 {
		goto R
	}
	bE = E
S:
	eC = m.G1
	if eC == 0 {
		goto T
	}
	ap = bk
	p = bE
e:
	eD = m.G1
	if eD == 0 {
		goto U
	}
	aF = ap
	aG = j
	aH = g
V:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
	bp = f
X:
	eI = m.G1
	if eI == 0 {
		ca = c
		f = bp
		cb = aF
		j = aG
		g = aH
		E = p
		goto M
	}
	Y = c
	bq = bp
	Z = aF
	aq = aG
	S = aH
	aa = e
	ab = i
	ad = p
g:
	eJ = m.G1
	if eJ == 0 {
		goto Y
	}
	aI = bq
Z:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(n == 4) != 0 {
		goto aa
	}
	aM = aq
ab:
	fg = m.G1
	if fg == 0 {
		goto ac
	}
	bv = aI
	bw = aM
ad:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	cB = Y
af:
	fk = m.G1
	if fk != 0 {
		goto ag
	}
	cC = 1
ah:
	I = cB
	J = bv
	t = cC
	K = bw
	L = S
	N = aa
	O = ab
	P = ad
b:
	fl = m.G1
	if fl == 0 {
		goto ai
	}
	aN = I
	bx = J
	aO = t
	as = K
	aP = L
	aQ = N
	aR = O
	a8 = P
aj:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
	by = bx
al:
	fp = m.G1
	if fp == 0 {
		goto am
	}
	bz = aN
	aS = by
	aT = aO
	aU = as
	aV = aP
	aW = h
	aX = aQ
	aY = aR
	a9 = a8
h:
	fq = m.G1
	if fq == 0 {
		goto an
	}
	aZ = bz
ao:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(n == 7) != 0 {
		goto ap
	}
aq:
	fu = m.G1
	if fu == 0 {
		goto ar
	}
	at = aZ
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	ba = a9
f:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(n == 8) != 0 {
		goto as
	}
at:
	fx = m.G1
	if fx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+32))
	fH = *(*float64)(unsafe.Add(a, uint32(l)+36))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	k = cJ
	bG = cQ
	ae = cR
	af = cK
	ag = cL
	r = cN
	G = cM
	bH = cO
	s = cP
	D = fH
	goto m
a:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = C
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = B
	*(*float64)(unsafe.Add(a, uint32(o)+36)) = F
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 44
	m.StepsLeft = b
	return 0
n:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	n = cY
	goto o
p:
	c0 = m.G0
	bI = c0 - 16
	m.G0 = bI
	U = base.B2i32(k == 0)
	ah = bI
	goto q
r:
	if U != 0 {
		at = k
		a0 = U
		a1 = ae
		a2 = af
		a3 = ag
		a4 = r
		a5 = G
		a6 = s
		ba = D
		goto f
	}
	if k&3 != 0 {
		at = k
		a0 = U
		a1 = ae
		a2 = af
		a3 = ag
		a4 = r
		a5 = G
		a6 = s
		ba = D
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c2&31 != 12 {
		at = k
		a0 = U
		a1 = ae
		a2 = af
		a3 = ag
		a4 = r
		a5 = G
		a6 = s
		ba = D
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	bK = bJ & -2
	av = bK
	Q = bJ
	bb = bK
	goto s
t:
	ai = bb
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = base.B2i32(ai == 27747156)
	if ai == 27747156 {
		bf = c4
		aj = ai
		goto y
	}
	bL = ai + 52
	bc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bc != 0 {
		ai = bc
		goto av
	}
	bd = bL
	be = bc
	goto u
v:
	m.StepsLeft = b - 1
	Fn5019(m, av, 27747156)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		u = k
		v = av
		w = bd
		x = Q
		y = be
		z = r
		A = G
		B = s
		F = D
		C = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bN = k + 20
	if Q&1 == 0 {
		goto aw
	}
	bg = bN
ax:
	aw = bg
	ak = base.B2i32(bg == 0)
	goto A
aw:
	c9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	bg = c9
	goto ax
B:
	if ak != 0 {
		bz = aw
		aS = ak
		aT = bf
		aU = Q
		aV = aj
		aW = r
		aX = G
		aY = s
		a9 = D
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(aw)))
	db = base.B2i32(R == 10)
	if R == 10 {
		bz = db
		aS = ak
		aT = R
		aU = Q
		aV = aj
		aW = r
		aX = G
		aY = s
		a9 = D
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	bP = 0
	bQ = base.B2i32(bO&8192 == bP)
	if bQ == bP {
		goto ay
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bR = dc
az:
	ax = bR
	bh = bQ
	ay = R
	bi = R + 12
	goto C
ay:
	bR = int32(uint32(bO)>>15) & 127
	goto az
D:
	de = m.G1
	if de == 2 {
		goto aA
	}
	az = ax
aB:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aC
	}
	bS = 0
aD:
	if base.B2i32(dl == 0)|base.B2i32(bS == 0) != 0 {
		goto aE
	}
	bU = az
aF:
	dv = m.G1
	if dv == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = 1
	dG = m.G1
	if dG == bX {
		u = ax
		v = bh
		w = ay
		x = Q
		y = aj
		z = r
		A = bi
		B = s
		F = D
		C = bX
		goto a
	}
	h = bW
	goto E
aA:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	az = dk
	goto aB
aH:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bT
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + bV
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = az
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + bV
	bW = 0
	goto i
aC:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bS = ds
	goto aD
aE:
	bT = 0
	m.StepsLeft = b - 1
	dt = Fn3907(m, bT, az)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aH
	}
	bU = dt
	goto aF
aG:
	bW = bU
	goto i
F:
	bY = 0
	bZ = bY
	b0 = bY
	b1 = ay + 20
	goto G
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	aB = b4
	bj = b4 & 8192
	goto J
K:
	if bj == 0 {
		goto aI
	}
	dM = base.B2i32(uint32(H) < uint32(int32(uint32(aB)>>15)&127))
	if uint32(H) < uint32(int32(uint32(aB)>>15)&127) {
		Y = H
		bq = dM
		Z = al
		aq = V
		S = aA
		aa = V
		ab = am
		ad = a7
		goto g
	}
aJ:
	b6 = 0
	b7 = 3
	b8 = b6
	b9 = b6
	e = h + 12
	i = h + 20
	goto L
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	dK = base.B2i32(b5 <= H)
	if b5 <= H {
		goto aJ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	Y = H
	bq = dK
	Z = al
	aq = dL
	S = aA
	aa = V
	ab = am
	ad = a7
	goto g
N:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc&8192 == 0 {
		goto aK
	}
	if uint32(g) < uint32(int32(uint32(cc)>>15)&127) {
		ce = e
		goto j
	}
	I = e
	J = f
	t = f
	K = j
	L = g
	N = e
	O = i
	P = E
	goto b
j:
	cf = 2
	aC = *(*int32)(unsafe.Add(a, uint32(ce+j)))
	if aC == cf {
		I = aC
		J = f
		t = cf
		K = j
		L = g
		N = e
		O = i
		P = E
		goto b
	}
	c = aC
	aD = base.B2i32(aC == 0)
	goto O
aL:
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	ce = dP
	goto j
aK:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	dO = base.B2i32(g < cd)
	if g < cd {
		goto aL
	}
	I = dO
	J = f
	t = f
	K = j
	L = g
	N = e
	O = i
	P = E
	goto b
P:
	if aD != 0 {
		ap = aD
		p = E
		goto e
	}
	cg = c & 3
	if cg != 0 {
		ap = cg
		p = E
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = base.B2i32(ch&31 != 4)
	if ch&31 != 4 {
		ap = ci
		p = E
		goto e
	}
	bk = ci
	goto Q
R:
	cj = 0
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	d = c
	ck = cj
	T = float64(0)
aN:
	dZ = m.G1
	if dZ == 2 {
		goto aO
	}
	W = cj
aP:
	d6 = m.G1
	if d6 != 0 {
		goto aQ
	}
	bm = base.B2i32(d == 0)
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	bn = bm
aT:
	d9 = m.G1
	cn = 0
	if base.B2i32(d9 == cn)|base.B2i32(W == cn) != 0 {
		goto aU
	}
aV:
	eb = m.G1
	if eb == 0 {
		goto aW
	}
	co = bn
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
	X = co
aZ:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
a1:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(W == 1) != 0 {
		goto a2
	}
	bA = T
a3:
	eh = m.G1
	if eh == 0 {
		goto a4
	}
	bB = bA
a5:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(W == 2) != 0 {
		goto a6
	}
	bC = bB
a7:
	ek = m.G1
	if ek == 0 {
		goto a8
	}
	bD = bC
a9:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(W == 3) != 0 {
		goto ba
	}
bb:
	en = m.G1
	if en == 0 {
		goto bc
	}
	cD = bD
bd:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(W == 4) != 0 {
		goto be
	}
	cr = d
bf:
	er = m.G1
	if er == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eB = m.G1
	if eB == 1 {
		u = c
		v = f
		w = bk
		x = j
		y = g
		z = h
		A = e
		B = i
		F = E
		C = 2
		goto a
	}
	bE = ac
	goto S
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bl)))
	fI = *(*float64)(unsafe.Add(a, uint32(bl)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	d = dX
	ck = dY
	T = fI
	goto aN
d:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ao
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = an
	*(*float64)(unsafe.Add(a, uint32(bo)+8)) = au
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	ac = float64(0)
	goto c
aO:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	W = d5
	goto aP
aQ:
	bm = ck
	goto aR
aS:
	if bm == 0 {
		goto bh
	}
bi:
	cl = 0
	cm = base.B2i32(d&1 == cl)
	if cm == cl {
		goto bj
	}
	bn = cm
	goto aT
bh:
	d8 = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		co = d8
		goto aX
	}
	goto bi
bj:
	ac = base.F64_convert_i32_s(d >> 1)
	goto c
aU:
	m.StepsLeft = b - 1
	Fn5041(m, d, 25187664)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		an = bn
		au = T
		ao = 0
		goto d
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	X = ed&31 - 4
	goto aZ
a0:
	switch X {
	case 0:
		goto bk
	case 1:
		bD = T
		goto a9
	default:
		cD = T
		goto bd
	case 6:
	case 11:
		bB = T
		goto a5
	}
	goto a1
bk:
	fJ = *(*float64)(unsafe.Add(a, uint32(d+12)))
	ac = fJ
	goto c
a2:
	m.StepsLeft = b - 1
	fK = Fn4176(m, d)
	a = m.M
	b = m.StepsLeft
	cp = 1
	eg = m.G1
	if eg == cp {
		an = X
		au = T
		ao = cp
		goto d
	}
	bA = fK
	goto a3
a4:
	ac = bA
	goto c
a6:
	m.StepsLeft = b - 1
	fL = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		an = X
		au = bB
		ao = 2
		goto d
	}
	bC = fL
	goto a7
a8:
	ac = bC
	goto c
ba:
	m.StepsLeft = b - 1
	Fn5041(m, d, 25187664)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		an = X
		au = bD
		ao = 3
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	cq = 4
	m.StepsLeft = b - 1
	ep = Fn7561(m, d, cq, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		an = X
		au = cD
		ao = cq
		goto d
	}
	cr = ep
	goto bf
bg:
	fM = *(*float64)(unsafe.Add(a, uint32(cr+12)))
	ac = fM
	goto c
T:
	bF = base.F64_abs(bE)
	cs = base.F64_ne(bF, math.Float64frombits(uint64(0x7ff0000000000000)))
	if cs != 0 {
		ap = cs
		p = bF
		goto e
	}
	I = c
	J = f
	t = c
	K = j
	L = g
	N = e
	O = i
	P = bF
	goto b
U:
	ct = c & 1
	if ct == 0 {
		goto bl
	}
	cu = ct
bm:
	*(*int32)(unsafe.Add(a, uint32(ah))) = c
	aF = cu
	aG = j + 4
	aH = g + 1
	goto V
bl:
	aE = 2
	if c == 0 {
		I = c
		J = f
		t = aE
		K = j
		L = g
		N = e
		O = i
		P = p
		goto b
	}
	if c&2 != 0 {
		I = c
		J = f
		t = aE
		K = j
		L = g
		N = e
		O = i
		P = p
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if eE&31 != 10 {
		I = c
		J = f
		t = aE
		K = j
		L = g
		N = e
		O = i
		P = p
		goto b
	}
	cu = aE
	goto bm
W:
	cv = 1
	m.StepsLeft = b - 1
	eG = Fn10772(m, f, 42, cv, ah)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == cv {
		u = c
		v = f
		w = aF
		x = aG
		y = aH
		z = h
		A = e
		B = i
		F = p
		C = 3
		goto a
	}
	bp = eG
	goto X
Y:
	eK = *(*int32)(unsafe.Add(a, uint32(aq+S)))
	aI = eK
	goto Z
aa:
	br = 0
	eM = m.G1
	if eM == 2 {
		goto bn
	}
	aK = aI
	bs = 3121
	bt = br
	bu = br
bo:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto bp
	}
	cw = br
bq:
	if base.B2i32(eV == 0)|base.B2i32(cw == 0) != 0 {
		goto br
	}
	cy = aK
bs:
	e5 = m.G1
	if e5 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ff = m.G1
	if ff == 1 {
		u = Y
		v = aI
		w = Z
		x = aq
		y = S
		z = h
		A = aa
		B = ab
		F = ad
		C = 4
		goto a
	}
	aM = cz
	goto ab
bn:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eS = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = eR
	bs = eS
	bt = eT
	bu = eU
	goto bo
bu:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cx
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bu
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	cz = 0
	goto k
bp:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cw = e2
	goto bq
br:
	cx = 0
	m.StepsLeft = b - 1
	e3 = Fn10787(m, aK, bs, bt, bu, 10, cx)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bu
	}
	cy = e3
	goto bs
bt:
	cz = cy
	goto k
ac:
	if aM == 10 {
		goto bv
	}
	ar = aM
bw:
	cA = base.B2i32(ar != 1)
	if ar != 1 {
		aN = Y
		bx = cA
		aO = Z
		as = ar
		aP = S
		aQ = aa
		aR = ab
		a8 = ad
		goto aj
	}
	bv = cA
	bw = ar
	goto ad
bv:
	ar = 2
	goto bw
ae:
	m.StepsLeft = b - 1
	fi = Fn3947(m, h, 0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		u = Y
		v = bv
		w = Z
		x = bw
		y = S
		z = h
		A = aa
		B = ab
		F = ad
		C = 5
		goto a
	}
	cB = fi
	goto af
ag:
	cC = Z
	goto ah
ai:
	m.G0 = ah + 16
	m.StepsLeft = b
	return t
ak:
	m.StepsLeft = b - 1
	fn = Fn3927(m, h, as)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		u = aN
		v = bx
		w = aO
		x = as
		y = aP
		z = h
		A = aQ
		B = aR
		F = a8
		C = 6
		goto a
	}
	by = fn
	goto al
am:
	H = aN + 1
	b2 = by
	al = aO
	b3 = as
	aA = aP + 4
	V = aQ
	am = aR
	a7 = a8
	goto H
an:
	fr = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = fr
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, aZ, 25185911, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		u = aZ
		v = aS
		w = aT
		x = aU
		y = aV
		z = aW
		A = aX
		B = aY
		F = a9
		C = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn5020(m, at, 25185945)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		u = at
		v = a0
		w = a1
		x = a2
		y = a3
		z = a4
		A = a5
		B = a6
		F = ba
		C = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, dn, do, dp, dq, dr, g, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var z, c, af, N, B, bI, bJ, aP, aQ, dB, dC, dD, dE, dF, dG, dH int32
	var j, dI, dJ, bK, ag, h, dK, bL, bM, dL, dM, dN, dO, dP, bN, dQ int32
	var dR, O, ah, dS, dT, dU, dV, dW, dX, dY, aR, dZ, d0, bO, bP, d1 int32
	var bQ, d2, d3, aS, d4, ai, d5, d6, bR, d7, bS, d8, bT, bU, d9, ea int32
	var eb, ec, ed, ee, bV, ef, eg, eh, aT, ei, aU, ej, aV, ek, bW, bX int32
	var P, aj, ak, el, bY, em, en, eo, ep, eq, al, er, es, et, eu, Q int32
	var R, am, an, ev, ew, ex, ey, ez, eA, eB, aW, eC, eD, bZ, eE, eF int32
	var b0, eG, eH, aX, eI, ao, eJ, eK, b1, eL, b2, eM, b3, b4, eN, eO int32
	var eP, eQ, eR, eS, ap, eT, eU, eV, aY, b5, eW, o, eX, eY, aZ, eZ int32
	var a0, a1, E, A, e0, b6, e1, e2, e3, e4, e5, a2, e6, e7, e8, S int32
	var T, aq, e9, fa, fb, fc, fd, fe, ff, a3, fg, fh, b7, fi, fj, b8 int32
	var b9, fk, fl, a4, fm, ar, fn, fo, ca, fp, cb, fq, cc, cd, fr, fs int32
	var ft, fu, fv, fw, a5, fx, fy, fz, a6, fA, k, fB, fC, a7, fD, fE int32
	var fF, a8, fG, as, fH, fI, fJ, a9, fK, ce, ba, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, at, fT, fU, fV, fW, fX, fY, fZ, bb, f0, cf, f1, f2 int32
	var f3, cg, f4, bc, f5, ch, f6, f7, f8, f9, ga, ci, gb, gc, gd, ge int32
	var gf, bd, gg, cj, gh, C, ck, gi, gj, gk, au, gl, av, gm, cl, aw int32
	var gn, be, F, cm, cn, co, cp, bf, cq, cr, cs, bg, ct, cu, gp, U int32
	var bh, V, ax, W, X, bi, gq, ay, gr, gs, gt, gu, gv, az, gw, gx int32
	var gy, gz, aA, cv, cw, cx, gA, gB, gC, gD, gE, gF, gG, cy, gH, cz int32
	var cA, bj, e, bk, gI, bl, aB, bm, gJ, cB, gK, gL, aC, gM, gN, cC int32
	var cD, gO, gP, gQ, gR, gS, gT, gU, aD, gV, gW, gX, aE, gY, Y, gZ int32
	var g0, g1, cE, cF, G, Z, aa, H, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var aF, ha, hb, hc, hd, he, hf, hg, bn, hh, cG, hi, hj, hk, cH, hl int32
	var bo, hm, cI, hn, ho, hp, hq, hr, cJ, hs, ht, hu, hv, hw, bp, hx int32
	var cK, hy, cL, cM, l, cN, hz, bq, br, bs, bt, d, hA, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, aG, aH, hB, hC, hD, hE, hF, hG, hH int32
	var hI, bu, hJ, hK, hL, hM, hN, hO, hP, cY, hQ, hR, aI, hS, cZ, hT int32
	var hU, c0, hV, hW, hX, hY, hZ, h0, c1, h1, h2, h3, h4, h5, c2, h6 int32
	var bv, h7, c3, h8, aJ, h9, bw, ia, ib, ic, id, ie, bx, ig, ih, ii int32
	var I, c4, c5, ij, ik, il, im, in, io, ip, by, iq, c6, aK, aL, ir int32
	var c7, bz, is, c8, it, iu, c9, iv, iw, da, bA, db, dc, ix, iy, dd int32
	var iz, iA, de, bB, iB, df, dg, iC, iD, iE, iF, iG, iH, bC, iI, iJ int32
	var iK, iL, iM, f, iN, n, iO, p, q, r, s, t, u, v, iP, iQ int32
	var iR, iS, iT, iU, i, iV, iW, iX int32
	var dh, iY, iZ, J, K, bD, bE, bF, bG, ab, ac, di, dj, dk, w, aM int64
	var dl, bH, D, dm, i0, ad, ae, aN, aO, x, y int64
	_ = iy
	L = 0
	dh = 0
	dn = m.G1
	if dn == 2 {
		goto w
	}
	z = l0
	c = l1
	af = l2
	N = l3
	B = l4
	bI = L
	bJ = L
	aP = L
	J = dh
	aQ = L
	K = dh
x:
	dB = m.G1
	if dB == 2 {
		goto y
	}
	j = L
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	ag = bI
	h = bJ
B:
	dK = m.G1
	bL = 0
	if base.B2i32(dK == bL)|base.B2i32(j == bL) != 0 {
		goto C
	}
	aU = aP
D:
	ej = m.G1
	if ej != 0 {
		goto E
	}
	aV = base.B2i32(aU == 0)
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	P = ag
	aj = aV
	ak = aQ
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(j == 1) != 0 {
		goto I
	}
	o = ak
J:
	eX = m.G1
	if eX == 0 {
		goto K
	}
	a1 = B
	E = P
	A = aj
	ab = J
	ac = K
L:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	k = z
N:
	fB = m.G1
	if fB == 0 {
		goto O
	}
	a7 = a1
P:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	a8 = a7
R:
	fG = m.G1
	if fG != 0 {
		goto S
	}
	as = base.B2i32(0 <= a8)
T:
	fH = m.G1
	if fH == 0 {
		goto U
	}
	a9 = as
	dk = ab
	w = ac
V:
	fK = m.G1
	if fK|a9 == 0 {
		goto W
	}
	ba = a9
	bH = dk
X:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 4) != 0 {
		goto Y
	}
	cj = k
Z:
	gh = m.G1
	if gh == 0 {
		goto aa
	}
	C = cj
	ck = ba
	D = bH
ab:
	gi = m.G1
	if gi == 0 {
		goto ac
	}
	W = c
	X = ck
	bi = E
ad:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(j == 5) != 0 {
		goto ae
	}
	Y = bi
af:
	gZ = m.G1
	if gZ == 0 {
		goto ag
	}
	cE = W
	cF = Y
ah:
	G = C
	Z = cE
	aa = X
	H = cF
	ad = D
	ae = w
g:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(j == 6) != 0 {
		goto ai
	}
	cK = G
aj:
	hy = m.G1
	if hy == 0 {
		goto ak
	}
	cL = cK
	cM = Z
	l = aa
	cN = H
	aN = ad
	aO = ae
al:
	hz = m.G1
	if hz == 0 {
		goto am
	}
	bs = cL
	bt = cM
	d = cN
an:
	hA = m.G1
	if hA == 0 {
		goto ao
	}
	aG = bs
	aH = bt
ap:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(j == 7) != 0 {
		goto aq
	}
	bv = aG
ar:
	h7 = m.G1
	if h7 == 0 {
		goto as
	}
	aJ = d
at:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(j == 8) != 0 {
		goto au
	}
av:
	iM = m.G1
	if iM == 0 {
		goto aw
	}
	f = aJ
a:
	iN = m.G1
	if iN == 0 {
		goto ax
	}
ay:
	n = f
b:
	iO = m.G1
	if iO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 52
	dr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(g)+40))
	iZ = *(*int64)(unsafe.Add(a, uint32(g)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = ds
	c = dA
	af = dt
	N = du
	B = dv
	bI = dw
	bJ = dx
	aP = dy
	J = iY
	aQ = dz
	K = iZ
	goto x
c:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = v
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = y
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 52
	m.StepsLeft = b
	return 0
y:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	j = dH
	goto z
A:
	dJ = m.G0
	bK = dJ - 288
	m.G0 = bK
	ag = 0
	h = bK
	goto B
C:
	bM = 0
	dL = m.G1
	if dL == 2 {
		goto aA
	}
	O = z
	ah = c
aB:
	dS = m.G1
	if dS == 2 {
		goto aC
	}
	aR = bM
aD:
	dZ = m.G1
	d0 = m.G1
	if d0 != 0 {
		goto aE
	}
	bO = 1
aF:
	if bO != 0 {
		goto aG
	}
	bP = 1
aH:
	if bP != 0 {
		goto aI
	}
	ai = O
aJ:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aR == 1) != 0 {
		goto aK
	}
	bS = ai
aL:
	d8 = m.G1
	if d8 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ei = m.G1
	if ei == 1 {
		p = z
		q = c
		r = B
		s = ag
		t = aP
		x = J
		u = aQ
		y = K
		v = 0
		goto c
	}
	aU = aT
	goto D
aA:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	dR = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	O = dQ
	ah = dR
	goto aB
m:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bU
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = ah
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	aT = 0
	goto h
aC:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aR = dY
	goto aD
aE:
	bO = bM
	goto aF
aG:
	bP = dZ
	goto aH
aI:
	d1 = m.G1
	bQ = 0
	if base.B2i32(d1 == bQ)|base.B2i32(aR == bQ) != 0 {
		goto aN
	}
	aS = O
aO:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	ai = aS
	goto aJ
aN:
	m.StepsLeft = b - 1
	d2 = Fn12440(m, O, ah)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bT = O
		bU = 0
		goto m
	}
	aS = d2
	goto aO
aP:
	aT = aS
	goto h
aK:
	m.StepsLeft = b - 1
	d6 = Fn12439(m, ai, ah)
	a = m.M
	b = m.StepsLeft
	bR = 1
	d7 = m.G1
	if d7 == bR {
		bT = ai
		bU = bR
		goto m
	}
	bS = d6
	goto aL
aM:
	aT = bS
	goto h
E:
	aV = aU
	goto F
G:
	if aV != 0 {
		n = ag
		goto b
	}
	bW = -1
	bX = *(*int32)(unsafe.Add(a, _consts[47]))
	if bX&-33 != 31 {
		n = bW
		goto b
	}
	P = bW
	aj = bX
	ak = h + 144
	goto H
I:
	bY = 0
	em = m.G1
	if em == 2 {
		goto aQ
	}
	Q = z
	R = c
	am = ak
	an = 1
aR:
	ev = m.G1
	if ev == 2 {
		goto aS
	}
	aW = bY
aT:
	eC = m.G1
	eD = m.G1
	if eD != 0 {
		goto aU
	}
	bZ = base.B2i32(Q == -2)
aV:
	if eC|bZ == 0 {
		goto aW
	}
aX:
	eF = m.G1
	b0 = 0
	if base.B2i32(eF == b0)|base.B2i32(aW == b0) != 0 {
		goto aY
	}
	aX = Q
aZ:
	eI = m.G1
	if eI == 0 {
		goto a0
	}
	ao = aX
a1:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aW == 1) != 0 {
		goto a2
	}
	b2 = ao
a3:
	eM = m.G1
	if eM == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b5 = 1
	eW = m.G1
	if eW == b5 {
		p = z
		q = c
		r = B
		s = P
		t = aj
		x = J
		u = ak
		y = K
		v = b5
		goto c
	}
	o = aY
	goto J
aQ:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	es = *(*int32)(unsafe.Add(a, uint32(al)+4))
	et = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Q = er
	R = es
	am = et
	an = eu
	goto aR
n:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = b4
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b3
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	aY = 0
	goto i
aS:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aW = eB
	goto aT
aU:
	bZ = bY
	goto aV
aW:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if eE != 47 {
		ao = Q
		goto a1
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	eG = Fn12466(m, R, am, an)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		b3 = Q
		b4 = 0
		goto n
	}
	aX = eG
	goto aZ
a0:
	aY = aX
	goto i
a2:
	m.StepsLeft = b - 1
	eK = Fn12429(m, ao, R, am, an)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eL = m.G1
	if eL == b1 {
		b3 = ao
		b4 = b1
		goto n
	}
	b2 = eK
	goto a3
a4:
	aY = b2
	goto i
K:
	if o < 0 {
		n = P
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if eY&61440 != 16384 {
		goto a5
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ == 0 {
		a0 = B
		bF = J
		bG = K
		goto o
	}
	if B != 0 {
		a0 = B
		bF = J
		bG = K
		goto o
	}
	bD = *(*int64)(unsafe.Add(a, uint32(h)+144))
	bE = *(*int64)(unsafe.Add(a, uint32(aZ+16)))
	eZ = base.B2i32(bD != bE)
	if bD != bE {
		n = 0
		goto b
	}
	a0 = eZ
	bF = bD
	bG = bE
o:
	a1 = a0
	E = -1
	A = aZ
	ab = bF
	ac = bG
	goto L
a5:
	*(*int32)(unsafe.Add(a, _consts[47])) = aj
	n = P
	goto b
M:
	b6 = 0
	e1 = m.G1
	if e1 == 2 {
		goto a6
	}
	S = z
	T = c
	aq = 83894272
a7:
	e9 = m.G1
	if e9 == 2 {
		goto a8
	}
	a3 = b6
a9:
	fg = m.G1
	fh = m.G1
	if fh != 0 {
		goto ba
	}
	b7 = base.B2i32(S == -2)
bb:
	if fg|b7 == 0 {
		goto bc
	}
bd:
	fj = m.G1
	b8 = 0
	if base.B2i32(fj == b8)|base.B2i32(a3 == b8) != 0 {
		goto be
	}
	a4 = S
bf:
	fm = m.G1
	if fm == 0 {
		goto bg
	}
	ar = a4
bh:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(a3 == 1) != 0 {
		goto bi
	}
	cb = ar
bj:
	fq = m.G1
	if fq == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		p = z
		q = c
		r = a1
		s = E
		t = A
		x = ab
		u = o
		y = ac
		v = 2
		goto c
	}
	k = a6
	goto N
a6:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 12
	e5 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	S = e6
	T = e7
	aq = e8
	goto a7
p:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cd
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cc
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = aq
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	a6 = 0
	goto j
a8:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	a3 = ff
	goto a9
ba:
	b7 = b6
	goto bb
bc:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fi != 47 {
		ar = S
		goto bh
	}
	goto bd
be:
	b9 = 0
	m.StepsLeft = b - 1
	fk = Fn12449(m, T, aq, b9)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		cc = S
		cd = b9
		goto p
	}
	a4 = fk
	goto bf
bg:
	a6 = a4
	goto j
bi:
	m.StepsLeft = b - 1
	fo = Fn12423(m, ar, T, aq)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fp = m.G1
	if fp == ca {
		cc = ar
		cd = ca
		goto p
	}
	cb = fo
	goto bj
bk:
	a6 = cb
	goto j
O:
	fC = base.B2i32(k < 0)
	if k < 0 {
		n = E
		goto b
	}
	a7 = fC
	goto P
Q:
	m.StepsLeft = b - 1
	fE = Fn12365(m, k, h)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		p = k
		q = c
		r = a7
		s = E
		t = A
		x = ab
		u = o
		y = ac
		v = 3
		goto c
	}
	a8 = fE
	goto R
S:
	as = a8
	goto T
U:
	if as != 0 {
		di = *(*int64)(unsafe.Add(a, uint32(h)))
		dj = *(*int64)(unsafe.Add(a, uint32(h)+144))
		a9 = base.B2i32(di != dj)
		dk = di
		w = dj
		goto V
	}
	fI = 28744564
	fJ = *(*int32)(unsafe.Add(a, _consts[47]))
	G = k
	Z = fI
	aa = as
	H = fJ
	ad = ab
	ae = ac
	goto g
W:
	aM = *(*int64)(unsafe.Add(a, uint32(h)+152))
	dl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ce = base.B2i32(aM == dl)
	if aM == dl {
		C = k
		ck = ce
		D = aM
		goto ab
	}
	ba = ce
	bH = aM
	goto X
Y:
	fM = m.G1
	if fM == 2 {
		goto bl
	}
	at = k
bm:
	fT = m.G1
	if fT == 2 {
		goto bn
	}
	bb = 0
bo:
	f0 = m.G1
	cf = 0
	if base.B2i32(f0 == cf)|base.B2i32(bb == cf) != 0 {
		goto bp
	}
bq:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bb == 1) != 0 {
		goto br
	}
	bc = at
bs:
	f5 = m.G1
	if f5 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gg = m.G1
	if gg == 1 {
		p = k
		q = c
		r = ba
		s = E
		t = A
		x = bH
		u = o
		y = w
		v = 4
		goto c
	}
	cj = bd
	goto Z
bl:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	at = fS
	goto bm
q:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = ch
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + ci
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = at
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + ci
	bd = 0
	goto k
bn:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	bb = fZ
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn12467(m)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		ch = 0
		goto q
	}
	goto bq
br:
	m.StepsLeft = b - 1
	f3 = Fn12391(m, at)
	a = m.M
	b = m.StepsLeft
	cg = 1
	f4 = m.G1
	if f4 == cg {
		ch = cg
		goto q
	}
	bc = f3
	goto bs
bt:
	if bc != 0 {
		*(*int32)(unsafe.Add(a, _consts[47])) = bc
		bd = -1
		goto k
	}
	bd = 0
	goto k
aa:
	n = -2
	goto b
ac:
	dm = *(*int64)(unsafe.Add(a, uint32(af)))
	gj = base.B2i32(dm != w)
	if dm != w {
		goto bu
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(af+8)))
	if i0 == D {
		G = C
		Z = c
		aa = gj
		H = 10
		ad = D
		ae = w
		goto g
	}
bu:
	if c&3 == 0 {
		F = c
		goto d
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gk == 0 {
		goto bv
	}
	au = c + 1
	if au&3 == 0 {
		F = au
		goto d
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gl == 0 {
		U = au
		goto e
	}
	av = c + 2
	if av&3 == 0 {
		F = av
		goto d
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gm == 0 {
		U = av
		goto e
	}
	cl = 3
	aw = c + cl
	if aw&cl == 0 {
		F = aw
		goto d
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if gn == 0 {
		U = aw
		goto e
	}
	be = c + 4
	if be&3 != 0 {
		U = be
		goto e
	}
	F = be
d:
	cm = F - 5
	cn = F - 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 4
	cp = cm + co
	bf = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = bf
		goto bw
	}
	cs = cp
	bg = bf
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	cu = cs + ct
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if gp != 0 {
		cs = cu
		bg = bg + ct
		goto bx
	}
	U = cu
e:
	bh = U - c
by:
	m.StepsLeft = b - 1
	V = Fn12628(m, bh+41)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto bz
	}
	ax = bh + 1
	if ax == 0 {
		goto r
	}
	if ax == 0 {
		goto r
	}
	base.MemoryCopy(m, V+33, c, ax)
r:
	W = V + 8
	X = V
	bi = ax
	goto ad
bv:
	bh = 0
	goto by
bz:
	G = C
	Z = c
	aa = V
	H = 48
	ad = D
	ae = w
	goto g
ae:
	ay = 0
	gr = m.G1
	if gr == 2 {
		goto bA
	}
	aA = C
	cv = ay
	cw = ay
	cx = ay
bB:
	gA = m.G1
	if gA == 2 {
		goto bC
	}
	cy = ay
bD:
	gH = m.G1
	if gH == 0 {
		goto bE
	}
	bj = cv
	e = cw
	bk = cx
bF:
	gI = m.G1
	if gI == 0 {
		goto bG
	}
	aB = bj
	bm = bk
bH:
	gJ = m.G1
	cB = 0
	if base.B2i32(gJ == cB)|base.B2i32(cy == cB) != 0 {
		goto bI
	}
	aC = aB
bJ:
	gM = m.G1
	if gM == 0 {
		goto bK
	}
	cC = aC
bL:
	cD = cC
bM:
	gO = m.G1
	if gO == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gY = m.G1
	if gY == 1 {
		p = C
		q = W
		r = X
		s = bi
		t = A
		x = D
		u = o
		y = w
		v = 5
		goto c
	}
	Y = aE
	goto af
bA:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 16
	gv = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(az)))
	gx = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = gw
	cv = gy
	cw = gx
	cx = gz
	goto bB
bO:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bm
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 16
	aE = 0
	goto f
bC:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cy = gG
	goto bD
bE:
	m.StepsLeft = b - 1
	cz = Fn12627(m, 40)
	a = m.M
	b = m.StepsLeft
	cA = 0
	bj = cA
	e = cz
	bk = base.B2i32(cz == cA)
	goto bF
bG:
	if bk != 0 {
		cD = bj
		goto bM
	}
	m.StepsLeft = b - 1
	bl = Fn12627(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bl
	if bl != 0 {
		aB = bl
		bm = e + 28
		goto bH
	}
	m.StepsLeft = b - 1
	Fn12630(m, e)
	a = m.M
	b = m.StepsLeft
	aE = 0
	goto f
bI:
	m.StepsLeft = b - 1
	gK = Fn12402(m, aA, aB, 4096, 0, bm)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto bO
	}
	aC = gK
	goto bJ
bK:
	if aC == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = aA
		cC = e
		goto bL
	}
	gN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn12630(m, gN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12630(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = aC
	aE = 0
	goto f
bN:
	aE = cD
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	if Y != 0 {
		cL = C
		cM = W
		l = X
		cN = Y
		aN = D
		aO = w
		goto al
	}
	g0 = 28744564
	g1 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn12631(m, X)
	a = m.M
	b = m.StepsLeft
	cE = g0
	cF = g1
	goto ah
ai:
	g3 = m.G1
	if g3 == 2 {
		goto bP
	}
	aF = G
bQ:
	ha = m.G1
	if ha == 2 {
		goto bR
	}
	bn = 0
bS:
	hh = m.G1
	cG = 0
	if base.B2i32(hh == cG)|base.B2i32(bn == cG) != 0 {
		goto bT
	}
bU:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bn == 1) != 0 {
		goto bV
	}
	bo = aF
bW:
	hm = m.G1
	if hm == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hx = m.G1
	if hx == 1 {
		p = G
		q = Z
		r = aa
		s = H
		t = A
		x = ad
		u = o
		y = ae
		v = 6
		goto c
	}
	cK = bp
	goto aj
bP:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	aF = g9
	goto bQ
s:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = cI
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cJ = 4
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + cJ
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = aF
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + cJ
	bp = 0
	goto l
bR:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	bn = hg
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn12467(m)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		cI = 0
		goto s
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	hk = Fn12391(m, aF)
	a = m.M
	b = m.StepsLeft
	cH = 1
	hl = m.G1
	if hl == cH {
		cI = cH
		goto s
	}
	bo = hk
	goto bW
bX:
	if bo != 0 {
		*(*int32)(unsafe.Add(a, _consts[47])) = bo
		bp = -1
		goto l
	}
	bp = 0
	goto l
ak:
	*(*int32)(unsafe.Add(a, _consts[47])) = H
	n = -1
	goto b
am:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l+32))) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(l+24))) = aN
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aO
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = br
	bs = base.B2i32(br == bq)
	bt = br
	d = bq
	goto an
ao:
	if bs != 0 {
		f = d
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	if cO == 0 {
		f = d
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO+12)))
	if cP == 0 {
		f = d
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	if cQ == 0 {
		f = d
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if cR == 0 {
		f = d
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	if cS == 0 {
		f = d
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS+12)))
	if cT == 0 {
		f = d
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	if cU == 0 {
		f = d
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	if cV == 0 {
		f = d
		goto a
	}
	cW = cV + 8
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX == 0 {
		f = d
		goto a
	}
	aG = cX
	aH = cW
	goto ap
aq:
	hC = m.G1
	if hC == 2 {
		goto bY
	}
	bu = aG
bZ:
	hJ = m.G1
	if hJ == 2 {
		goto b0
	}
	cY = 0
b1:
	hQ = m.G1
	if hQ == 0 {
		goto b2
	}
	aI = bu
b3:
	hS = m.G1
	cZ = 0
	if base.B2i32(hS == cZ)|base.B2i32(cY == cZ) != 0 {
		goto b4
	}
	c0 = aI
b5:
	hV = m.G1
	if hV == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h6 = m.G1
	if h6 == 1 {
		p = aG
		q = aH
		r = l
		s = d
		t = A
		x = aN
		u = o
		y = aO
		v = 7
		goto c
	}
	bv = c2
	goto ar
bY:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	bu = hI
	goto bZ
b7:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	c1 = 4
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + c1
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = aI
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + c1
	c2 = 0
	goto t
b0:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	cY = hP
	goto b1
b2:
	m.StepsLeft = b - 1
	hR = Fn12350(m, bu)
	a = m.M
	b = m.StepsLeft
	aI = hR
	goto b3
b4:
	m.StepsLeft = b - 1
	hT = Fn12385(m, aI)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		goto b7
	}
	c0 = hT
	goto b5
b6:
	c2 = c0
	goto t
as:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = c3
	if c3 <= bv {
		f = d
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[47]))
	aJ = h8
	goto at
au:
	bw = 0
	ia = m.G1
	if ia == 2 {
		goto b8
	}
	I = l
	c4 = bw
	c5 = bw
b9:
	ij = m.G1
	if ij == 2 {
		goto ca
	}
	by = bw
cb:
	iq = m.G1
	if iq == 0 {
		goto cc
	}
	aK = c4
	aL = c5
cd:
	ir = m.G1
	if aL != 0 {
		goto ce
	}
	c7 = 1
cf:
	bz = 0
	is = m.G1
	if base.B2i32(is == bz)|base.B2i32(by == bz) != 0 {
		goto cg
	}
	c8 = bz
ch:
	if c8 != 0 {
		goto ci
	}
	c9 = aK
cj:
	iv = m.G1
	iw = m.G1
	if iw != 0 {
		goto ck
	}
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	bA = da
	db = base.B2i32(da == 0)
cl:
	if db != 0 {
		goto cm
	}
	dc = 1
cn:
	if dc != 0 {
		goto co
	}
cp:
	iA = m.G1
	if iA == 0 {
		goto cq
	}
u:
	iL = m.G1
	if iL == 1 {
		p = bv
		q = aH
		r = l
		s = aJ
		t = A
		x = aN
		u = o
		y = aO
		v = 8
		goto c
	}
	goto av
b8:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(bx)))
	ih = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	I = ig
	c4 = ii
	c5 = ih
	goto b9
v:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = dg
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = I
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aL
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	goto u
ca:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	by = ip
	goto cb
cc:
	c6 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aK = c6
	aL = base.B2i32(c6 == 0)
	goto cd
ce:
	c7 = ir
	goto cf
cg:
	c8 = c7
	goto ch
ci:
	m.StepsLeft = b - 1
	it = Fn12348(m, aK)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		df = aK
		dg = 0
		goto v
	}
	c9 = it
	goto cj
ck:
	bA = c9
	db = aL
	goto cl
cm:
	dc = iv
	goto cn
co:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(by == 1) != 0 {
		goto cr
	}
cs:
	goto cp
cr:
	m.StepsLeft = b - 1
	iy = Fn12348(m, bA)
	a = m.M
	b = m.StepsLeft
	dd = 1
	iz = m.G1
	if iz == dd {
		df = bA
		dg = dd
		goto v
	}
	goto cs
cq:
	de = I + 4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(de)))
	if bB == 0 {
		m.StepsLeft = b - 1
		Fn12630(m, I)
		a = m.M
		b = m.StepsLeft
		goto u
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(de))) = iB
	m.StepsLeft = b - 1
	Fn12630(m, bB)
	a = m.M
	b = m.StepsLeft
	goto ct
aw:
	*(*int32)(unsafe.Add(a, _consts[47])) = aJ
	n = -1
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	goto ay
az:
	m.G0 = h + 288
	m.StepsLeft = b
	return n
}
func Fn6277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ej, ek, el, em, en, z, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, L, aa, ab, cE, cF, v, p, q, r, s, ey, ez, eA, eB, eC int32
	var eD, eE, d, eF, cG, ax, S, eG, cH, bk, ay, w, eH, cI, cJ, cK int32
	var bl, bm, bn, bo, eI, cL, bp, eJ, eK, eL, eM, eN, T, eO, eP, eQ int32
	var eR, eS, eT, az, aA, bq, aB, br, cM, eU, ac, eV, eW, eX, eY, eZ int32
	var e0, e1, bs, e2, cN, bt, e3, e4, A, e5, e6, cO, ad, e7, bu, bv int32
	var cP, e8, bw, cQ, e9, cR, fa, fb, cS, cT, cU, cV, fc, fd, fe, ff int32
	var fg, fh, U, fi, fj, fk, cW, fl, cX, aC, cY, fm, V, fn, fo, aD int32
	var fp, fq, fr, fs, ft, fu, aE, fv, fw, fx, fy, aF, bx, by, bz, fz int32
	var fA, fB, fC, fD, fE, fF, fG, cZ, c0, fH, fI, c1, fJ, fK, fL, fM int32
	var fN, fO, fP, aG, fQ, fR, fS, c2, c3, fT, bA, fU, c, x, fV, bB int32
	var bC, J, bD, fW, c4, fX, fY, fZ, ae, c5, c6, bE, t, f0, c7, f1 int32
	var f2, f3, f4, f5, f6, f7, B, f8, f9, ga, gb, gc, gd, ge, W, gf int32
	var bF, gg, gh, gi, gj, gk, c8, c9, bG, gl, da, db, gm, gn, gp, gq int32
	var aH, gr, dc, gs, gt, bH, gu, gv, gw, gx, aI, gy, gz, gA, dd, gB int32
	var gC, bI, gD, gE, gF, af, ag, gG, gH, gI, gJ, gK, de, gL, gM, gN int32
	var gO, gP, gQ, gR, aJ, bJ, gS, df, dg, dh, E, F, u, di, G, ah int32
	var bK, gT, gU, aK, gV, aL, gW, aM, ai, gX, gY, gZ, bL, g0, bM, bN int32
	var g1, g2, aN, aO, g3, bO, g4, g5, g6, g7, g8, bP, g9, ha, hb, H int32
	var dj, bQ, hc, hd, he, hf, hg, hh, hi, bR, hj, hk, dk, dl, hl, bS int32
	var bT, hm, dm, bU, hn, ho, N, hp, bV, hq, hr, hs, ht, dn, hu, do int32
	var dp, hv, dq, dr, ds, hw, hx, hy, hz, hA, hB, bW, hC, hD, hE, bX int32
	var hF, aP, hG, aQ, hH, hI, hJ, dt, K, bY, O, hK, X, hL, hM, bZ int32
	var hN, hO, hP, hQ, hR, b0, hS, hT, hU, aj, du, dv, hV, hW, hX, hY int32
	var hZ, h0, h1, dw, h2, dx, h3, aR, aS, h4, dy, b1, h5, h6, P, h7 int32
	var b2, dz, h8, dA, dB, h9, ia, ib, ic, id, ie, b3, ig, ih, ii, dC int32
	var ij, dD, dE, aT, ik, b4, il, im, in, io, ip, aU, iq, ir, is, it int32
	var Y, Q, dF, dG, iu, iv, iw, ix, iy, iz, iA, ak, iB, iC, dH, y int32
	var aV, iD, dI, iE, dJ, iF, iG, b5, iH, C, iI, al, iJ, iK, iL, iM int32
	var dK, iN, b6, iO, am, iP, aW, aX, iQ, dL, iR, iS, iT, iU, aY, iV int32
	var dM, iW, iX, dN, b7, iY, aZ, a0, a1, a2, iZ, i0, i1, i2, i3, i4 int32
	var a3, i5, i6, i7, dO, i8, b8, i9, a4, dP, dQ, dR, dS, dT, b9, dU int32
	var dV, dW, dX, ja, dY, ca, cb, cc, cd, ce, cf, cg, ch, jb, jc, a5 int32
	var jd, je, jf, an, Z, ao, ap, aq, ar, as, at, au, jg, jh, ji, dZ int32
	var ci, cj, ck, cl, cm, cn, co, cp, jj, jk, a6, jl, jm, jn, cq, a7 int32
	var a8, a9, ba, bb, bc, bd, be, jo, cr, jp, jq, jr, js, jt, d0, ju int32
	var jv, d1, d2, jw, jx, jy, jz, jA, jB, jC, d3, jD, jE, cs, d4, ct int32
	var cu, jF, d5, jG, jH, jI, jJ, jK, jL, jM, jN, d6, jO, jP, jQ, jR int32
	var jS, jT, bf, jU, jV, jW, d7, d8, d9, cv, ea, eb, ec, ed, ee, jX int32
	var cw, jY, jZ, j0, j1, j2, cx, j3, j4, j5, R, ef, eg, j6, j7, j8 int32
	var j9, ka, kb, kc, bg, kd, ke, kf, kg, bh, av, kh, eh, ki, kj, aw int32
	var kk, bi, kl, km, kn, bj, ko, kp, ei, kq, cy, kr, ks, kt, cz, cA int32
	var cB, cC, ku, kv, kw, kx, ky, kz, cD, kA, kB, kC, kD, kE, e, f int32
	var g, h, i, j, k, l, n, o, kF, kG, kH, kI, kJ, kK, D, kL int32
	var kM, kN int32
	_ = kp
	I = 0
	ej = m.G1
	if ej == 2 {
		goto x
	}
	L = l0
	aa = l1
	ab = l2
	cE = I
	cF = I
	v = I
	p = I
	q = I
	r = I
	s = I
y:
	ey = m.G1
	if ey == 2 {
		goto z
	}
	d = I
A:
	eF = m.G1
	if eF == 0 {
		goto B
	}
	ax = cE
	S = cF
C:
	eG = m.G1
	if eG == 0 {
		goto D
	}
	ay = ab
	w = ax
E:
	eH = m.G1
	if eH == 0 {
		goto F
	}
	bn = ay
	bo = S
G:
	eI = m.G1
	cL = 0
	if base.B2i32(eI == cL)|base.B2i32(d == cL) != 0 {
		goto H
	}
	cX = bn
I:
	aC = cX
	cY = bo
J:
	fm = m.G1
	if fm != 0 {
		goto K
	}
	V = base.B2i32(aC != 2)
L:
	fn = m.G1
	if fn == 0 {
		goto M
	}
	aD = aC
N:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
	bA = L
P:
	fU = m.G1
	if fU == 0 {
		goto Q
	}
	c = bA
	x = aD
R:
	fV = m.G1
	if fV == 0 {
		goto S
	}
	J = w
	bD = V
T:
	fW = m.G1
	if J != 0 {
		goto U
	}
	c4 = 1
V:
	if c4 != 0 {
		goto W
	}
X:
	fZ = m.G1
	if fZ == 0 {
		goto Y
	}
	bE = x
	t = bD
Z:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
ab:
	gR = m.G1
	if gR == 0 {
		goto ac
	}
	aJ = bE
	bJ = v
ad:
	gS = m.G1
	if gS == 0 {
		goto ae
	}
	dg = aJ
	dh = bJ
	E = r
	F = s
af:
	u = dg
	di = J
	G = dh
	ah = p
	bK = q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = m.G1
	if gT == 0 {
		goto ah
	}
	aK = di
ai:
	gV = m.G1
	if gV == 0 {
		goto aj
	}
	aM = aK
	ai = bK
ak:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 4) != 0 {
		goto al
	}
	bL = aM
am:
	g0 = m.G1
	if g0 == 0 {
		K = bL
		bY = ah
		O = ai
		goto an
	}
	bM = bL
	bN = ai
i:
	g1 = m.G1
	if g1 == 0 {
		goto ao
	}
	aN = bM
	aO = bN
ap:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
	aP = aN
ar:
	hG = m.G1
	if hG != 0 {
		goto as
	}
	aQ = base.B2i32(u < E)
at:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	dt = aP
av:
	K = dt
	bY = aQ
	O = aO
an:
	hK = m.G1
	if hK == 0 {
		goto aw
	}
	X = bY
ax:
	hL = m.G1
	if hL|X != 0 {
		goto ay
	}
	dE = 1
	aT = K<<(uint(dE)%32) | dE
az:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	b8 = G
aB:
	i9 = m.G1
	if i9 == 0 {
		goto aC
	}
	dQ = u
	dR = aT
aD:
	dS = dQ
	dT = dR
	b9 = b8
	dU = X
	dV = O
	dW = E
	dX = F
aE:
	ja = m.G1
	if ja == 0 {
		goto aF
	}
	dY = c
	ca = dS
	cb = dT
	cc = t
	cd = b9
	ce = dU
	cf = dV
	cg = dW
	ch = dX
aG:
	jb = m.G1
	if jb == 0 {
		goto aH
	}
	a5 = dY
aI:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 9) != 0 {
		goto aJ
	}
aK:
	jf = m.G1
	if jf == 0 {
		goto aL
	}
	an = a5
	Z = ca
	ao = cb
	ap = cc
	aq = cd
	ar = ce
	as = cf
	at = cg
	au = ch
d:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 10) != 0 {
		goto aM
	}
aN:
	ji = m.G1
	if ji == 0 {
		goto aO
	}
	dZ = an
	ci = Z
	cj = ao
	ck = ap
	cl = aq
	cm = ar
	cn = as
	co = at
	cp = au
aP:
	jj = m.G1
	if jj == 0 {
		goto aQ
	}
	a6 = dZ
aR:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 11) != 0 {
		goto aS
	}
aT:
	jn = m.G1
	if jn == 0 {
		goto aU
	}
	cq = a6
	a7 = ci
	a8 = cj
	a9 = ck
	ba = cl
	bb = cm
	bc = cn
	bd = co
	be = cp
aV:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
aX:
	jS = m.G1
	if jS == 0 {
		goto aY
	}
	bf = cq
aZ:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 13) != 0 {
		goto a0
	}
a1:
	jW = m.G1
	if jW == 0 {
		goto a2
	}
	d7 = bf
	d8 = a7
	d9 = a8
	cv = a9
	ea = ba
	eb = bb
	ec = bc
	ed = bd
	ee = be
a3:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(d == 14) != 0 {
		goto a4
	}
a5:
	kE = m.G1
	if kE == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 40
	en = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	er = *(*int32)(unsafe.Add(a, uint32(z)+16))
	es = *(*int32)(unsafe.Add(a, uint32(z)+20))
	et = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(z)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(z)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(z)+4))
	L = eo
	aa = ex
	ab = ep
	cE = eq
	cF = er
	v = es
	p = et
	q = eu
	r = ev
	s = ew
	goto y
a:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = o
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 4
	kK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = n
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 40
	m.StepsLeft = b
	return 0
z:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	d = eE
	goto A
B:
	cG = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ax = cG
	S = base.B2i32(cG == 0)
	goto C
D:
	if S != 0 {
		dY = L
		ca = ab
		cb = ax
		cc = S
		cd = v
		ce = p
		cf = q
		cg = r
		ch = s
		goto aG
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ax - -64)))
	if cH != 0 {
		goto a7
	}
	bk = ab
a8:
	ay = base.B2i32(bk == 0)
	w = bk
	goto E
a7:
	bk = cH
	goto a8
F:
	if ay != 0 {
		bl = ay
		bm = S
		goto j
	}
	cI = w & 3
	if cI != 0 {
		bl = cI
		bm = S
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	cK = base.B2i32(cJ&31 == 11)
	if cJ&31 == 11 {
		aC = w
		cY = cK
		goto J
	}
	bl = w
	bm = cK
j:
	bn = bl
	bo = bm
	goto G
H:
	bp = 0
	eJ = m.G1
	if eJ == 2 {
		goto a9
	}
	az = w
	aA = 11
	bq = 25313138
	aB = 3441
	br = bp
	cM = bp
ba:
	eU = m.G1
	if eU != 0 {
		goto bb
	}
	ac = 2
bc:
	eV = m.G1
	if eV == 2 {
		goto bd
	}
	bs = bp
be:
	e2 = m.G1
	cN = 0
	if base.B2i32(e2 == cN)|base.B2i32(bs == cN) != 0 {
		goto bf
	}
	A = br
bg:
	e5 = m.G1
	if e5 == 0 {
		goto bh
	}
	bw = aA
	cQ = ac
bi:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(bs == 1) != 0 {
		goto bj
	}
bk:
	fb = m.G1
	if fb == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fl = m.G1
	if fl == 1 {
		e = L
		f = bn
		g = w
		h = bo
		i = v
		j = p
		k = q
		l = r
		n = s
		o = 0
		goto a
	}
	cX = cW
	goto I
l:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = cV
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(U))) = az
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cT
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	cW = 0
	goto k
a9:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 24
	eN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(T)))
	eP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(T)+20))
	az = eO
	aA = eP
	bq = eQ
	aB = eR
	br = eS
	cM = eT
	goto ba
bb:
	ac = cM
	goto bc
bd:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bs = e1
	goto be
bf:
	bt = 0
	m.StepsLeft = b - 1
	e3 = Fn10952(m, az, aB, bt, bt)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		cS = aA
		cT = ac
		cU = br
		cV = bt
		goto l
	}
	A = e3
	goto bg
bh:
	switch A - 2 {
	case 0, 8:
		cP = ac
		goto bm
	default:
	}
	if A == 0 {
		goto m
	}
	if A&3 != 0 {
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(A)))
	bu = ac
	bv = e6 & 31
n:
	if bv != aA {
		goto bn
	}
	cP = A
bm:
	cW = cP
	goto k
bn:
	m.StepsLeft = b - 1
	e8 = Fn9894(m, aB)
	a = m.M
	b = m.StepsLeft
	bw = e8
	cQ = bu
	goto bi
m:
	cO = 1
	ad = base.I32_rotl(A, int32(31))
	if base.B2i32(uint32(ad) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ad)%32))&cO) == 0 {
		bu = ad
		bv = A&cO | 20
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[48])))
	bu = ad
	bv = e7
	goto n
bj:
	m.StepsLeft = b - 1
	Fn5045(m, az, bq, bw, A)
	a = m.M
	b = m.StepsLeft
	cR = 1
	fa = m.G1
	if fa == cR {
		cS = bw
		cT = cQ
		cU = A
		cV = cR
		goto l
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	V = cY
	goto L
M:
	if V != 0 {
		c = L
		x = aC
		goto R
	}
	fo = *(*int32)(unsafe.Add(a, _consts[49]))
	aD = fo
	goto N
O:
	fq = m.G1
	if fq == 2 {
		goto bo
	}
	aF = w
	bx = aD
	by = L
	bz = aa
bp:
	fz = m.G1
	fA = m.G1
	if fA == 2 {
		goto bq
	}
	cZ = 0
br:
	if base.B2i32(fz == 0)|base.B2i32(cZ == 0) != 0 {
		goto bs
	}
	c1 = aF
bt:
	fJ = m.G1
	if fJ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c3 = 1
	fT = m.G1
	if fT == c3 {
		e = L
		f = aD
		g = w
		h = V
		i = v
		j = p
		k = q
		l = r
		n = s
		o = c3
		goto a
	}
	bA = c2
	goto P
bo:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 16
	fu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(aE)))
	fw = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = fv
	bx = fw
	by = fx
	bz = fy
	goto bp
bv:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bz
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	c2 = 0
	goto o
bq:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cZ = fG
	goto br
bs:
	c0 = 1
	m.StepsLeft = b - 1
	fH = Fn10805(m, aF, bx, by, bz, c0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == c0 {
		goto bv
	}
	c1 = fH
	goto bt
bu:
	c2 = c1
	goto o
Q:
	m.StepsLeft = b
	return bA
S:
	if x == 0 {
		an = c
		Z = x
		ao = w
		ap = V
		aq = v
		ar = p
		as = q
		at = r
		au = s
		goto d
	}
	if x&3 != 0 {
		an = c
		Z = x
		ao = w
		ap = V
		aq = v
		ar = p
		as = q
		at = r
		au = s
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	bC = bB & 2048
	if bC != 0 {
		an = c
		Z = x
		ao = bB
		ap = bC
		aq = v
		ar = p
		as = q
		at = r
		au = s
		goto d
	}
	J = base.B2i32(bB&16415 != 16389)
	bD = bC
	goto T
U:
	c4 = fW
	goto V
W:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 2) != 0 {
		goto bw
	}
bx:
	goto X
bw:
	m.StepsLeft = b - 1
	Fn9456(m, x)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = x
		g = J
		h = bD
		i = v
		j = p
		k = q
		l = r
		n = s
		o = 2
		goto a
	}
	goto bx
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if ae == 0 {
		dZ = c
		ci = x
		cj = J
		ck = ae
		cl = v
		cm = p
		cn = q
		co = r
		cp = s
		goto aP
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	c6 = base.B2i32(c5 < 0)
	if c5 < 0 {
		cq = c
		a7 = c6
		a8 = J
		a9 = ae
		ba = v
		bb = p
		bc = q
		bd = r
		be = s
		goto aV
	}
	bE = c6
	t = ae
	goto Z
aa:
	c7 = 0
	f1 = m.G1
	if f1 == 2 {
		goto by
	}
	B = t
bz:
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	W = c7
bB:
	gf = m.G1
	if gf != 0 {
		goto bC
	}
	bF = base.B2i32(B == 0)
bD:
	gg = m.G1
	gh = m.G1
	if gh != 0 {
		goto bE
	}
	if bF != 0 {
		goto bF
	}
	gi = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if gi < 0 {
		bH = B
		goto bG
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(B+12))))
	if gj&2 == 0 {
		dd = B
		goto bH
	}
	gk = *(*int32)(unsafe.Add(a, uint32(B+56)))
	c8 = base.B2i32(gk == 0)
bI:
	if c8 != 0 {
		goto bJ
	}
	c9 = 1
bK:
	bG = 0
	gl = m.G1
	if base.B2i32(gl == bG)|base.B2i32(W == bG) != 0 {
		goto bL
	}
	da = bG
bM:
	if da != 0 {
		goto bN
	}
bO:
	gn = m.G1
	if gn == 0 {
		goto p
	}
bF:
	gp = m.G1
	if gp == 0 {
		goto bP
	}
	aH = B
bQ:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(W == 1) != 0 {
		goto bR
	}
bS:
	gt = m.G1
	if gt == 0 {
		goto bT
	}
	bH = aH
bG:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(W == 2) != 0 {
		goto bU
	}
bV:
	gw = m.G1
	if gw == 0 {
		goto bW
	}
	aI = bH
bX:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(W == 3) != 0 {
		goto bY
	}
bZ:
	gA = m.G1
	if gA == 0 {
		goto b0
	}
	dd = aI
bH:
	gB = m.G1
	if gB == 0 {
		goto b1
	}
	bI = dd
b2:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(W == 4) != 0 {
		goto b3
	}
b4:
	gF = m.G1
	if gF == 0 {
		goto b5
	}
p:
	gQ = m.G1
	if gQ == 1 {
		e = c
		f = bE
		g = J
		h = t
		i = v
		j = p
		k = q
		l = r
		n = s
		o = 3
		goto a
	}
	goto ab
by:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	B = f7
	goto bz
b:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = ag
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	de = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + de
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = af
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + de
	goto p
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	W = ge
	goto bB
bC:
	bF = c7
	goto bD
bE:
	c8 = bF
	goto bI
bJ:
	c9 = gg
	goto bK
bL:
	da = c9
	goto bM
bN:
	db = 1
	m.StepsLeft = b - 1
	Fn6207(m, B, db)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == db {
		af = B
		ag = 0
		goto b
	}
	goto bO
bP:
	gq = *(*int32)(unsafe.Add(a, _consts[11]))
	aH = gq
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4979(m, aH, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gs = m.G1
	if gs == dc {
		af = aH
		ag = dc
		goto b
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		af = bH
		ag = 2
		goto b
	}
	goto bV
bW:
	gx = *(*int32)(unsafe.Add(a, _consts[11]))
	aI = gx
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn4979(m, aI, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		af = aI
		ag = 3
		goto b
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	gC = *(*int32)(unsafe.Add(a, _consts[11]))
	bI = gC
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4979(m, bI, 25248724, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		af = bI
		ag = 4
		goto b
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aJ = base.B2i32(c <= 0)
	bJ = 1
	goto ad
ae:
	if aJ != 0 {
		dS = aJ
		dT = J
		b9 = bJ
		dU = p
		dV = q
		dW = r
		dX = s
		goto aE
	}
	df = 1
	dg = 0
	dh = df
	E = c - df
	F = t + 12
	goto af
ah:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aK = base.B2i32(gU&24 == 0)
	goto ai
aj:
	if aK != 0 {
		bM = aK
		bN = bK
		goto i
	}
	aL = c - u
	gW = base.B2i32(1023 < aL)
	if 1023 < aL {
		bM = gW
		bN = aL
		goto i
	}
	aM = u<<2 + aa
	ai = aL
	goto ak
al:
	m.StepsLeft = b - 1
	gY = Fn6498(m, ai, aM, t)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		e = c
		f = u
		g = aM
		h = t
		i = G
		j = ah
		k = ai
		l = E
		n = F
		o = 4
		goto a
	}
	bL = gY
	goto am
ao:
	g2 = *(*int32)(unsafe.Add(a, uint32(u<<2+aa)))
	aN = g2
	aO = 1
	goto ap
aq:
	bO = 0
	g4 = m.G1
	if g4 == 2 {
		goto b6
	}
	H = aN
	dj = bO
	bQ = bO
b7:
	hc = m.G1
	if hc == 2 {
		goto b8
	}
	bR = bO
b9:
	hj = m.G1
	if hj == 0 {
		goto ca
	}
	bT = dj
cb:
	hm = m.G1
	dm = 0
	if base.B2i32(hm == dm)|base.B2i32(bR == dm) != 0 {
		goto cc
	}
	N = bT
cd:
	hp = m.G1
	if hp != 0 {
		goto ce
	}
	bV = base.B2i32(N == 0)
cf:
	hq = m.G1
	if hq == 0 {
		goto cg
	}
ch:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bR == 1) != 0 {
		goto ci
	}
	do = N
cj:
	dp = do
ck:
	hv = m.G1
	if hv == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hF = m.G1
	if hF == 1 {
		e = c
		f = u
		g = aN
		h = t
		i = G
		j = ah
		k = aO
		l = E
		n = F
		o = 5
		goto a
	}
	aP = bX
	goto ar
b6:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 12
	g8 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	ha = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	H = g9
	dj = hb
	bQ = ha
	goto b7
q:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = ds
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = H
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dr
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	bX = 0
	goto e
b8:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	bR = hi
	goto b9
ca:
	hk = base.B2i32(H == 0)
	if H == 0 {
		bS = hk
		goto f
	}
	dk = H & 3
	if dk != 0 {
		bS = dk
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	hl = base.B2i32(dl&31 != 5)
	if dl&31 != 5 {
		bS = hl
		goto f
	}
	bX = H
	goto e
f:
	bT = bS
	goto cb
cc:
	bU = 0
	m.StepsLeft = b - 1
	hn = Fn10772(m, H, 3473, bU, bU)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		dq = bT
		dr = bQ
		ds = bU
		goto q
	}
	N = hn
	goto cd
ce:
	bV = bQ
	goto cf
cg:
	if bV != 0 {
		goto r
	}
	if N&3 != 0 {
		goto r
	}
	hr = *(*int32)(unsafe.Add(a, uint32(N)))
	if hr&31 == 5 {
		dp = N
		goto ck
	}
r:
	goto ch
ci:
	m.StepsLeft = b - 1
	ht = Fn7534(m, H)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hu = m.G1
	if hu == dn {
		dq = N
		dr = bV
		ds = dn
		goto q
	}
	do = ht
	goto cj
cl:
	bX = dp
	goto e
as:
	aQ = ah
	goto at
au:
	m.StepsLeft = b - 1
	hI = Fn6499(m, aP, t, aQ)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		e = c
		f = u
		g = aP
		h = t
		i = G
		j = aQ
		k = aO
		l = E
		n = F
		o = 6
		goto a
	}
	dt = hI
	goto av
aw:
	if K < 0 {
		d7 = c
		d8 = u
		d9 = K
		cv = t
		ea = G
		eb = bY
		ec = O
		ed = E
		ee = F
		goto a3
	}
	X = base.B2i32(1073741823 < uint32(K))
	goto ax
ay:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 7) != 0 {
		goto cm
	}
	dD = K
cn:
	aT = dD
	goto az
cm:
	bZ = 0
	hN = m.G1
	if hN == 2 {
		goto co
	}
	aj = K
	du = bZ
	dv = bZ
cp:
	hV = m.G1
	if hV == 2 {
		goto cq
	}
	dw = bZ
cr:
	h2 = m.G1
	if h2 == 0 {
		goto cs
	}
	aR = du
	aS = dv
ct:
	h4 = m.G1
	dy = 0
	if base.B2i32(h4 == dy)|base.B2i32(dw == dy) != 0 {
		goto cu
	}
	P = aR
cv:
	h7 = m.G1
	if h7 == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ij = m.G1
	if ij == 1 {
		e = c
		f = u
		g = K
		h = t
		i = G
		j = X
		k = O
		l = E
		n = F
		o = 7
		goto a
	}
	dD = dC
	goto cn
co:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 12
	hR = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(b0)))
	hT = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	aj = hS
	du = hT
	dv = hU
	goto cp
cx:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aj
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = aS
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 12
	dC = 0
	goto s
cq:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	dw = h1
	goto cr
cs:
	dx = aj >> 31
	h3 = *(*int32)(unsafe.Add(a, _consts[50]))
	aR = h3
	aS = dx ^ aj - dx
	goto ct
cu:
	b1 = 1
	m.StepsLeft = b - 1
	h5 = Fn4117(m, aR, b1, b1)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == b1 {
		goto cx
	}
	P = h5
	goto cv
cw:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b2&16384 != 0 {
		goto cy
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = aS
	dA = b2
	dB = 1
cz:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = dB
	if aj < 0 {
		goto cA
	}
cB:
	dC = P
	goto s
cy:
	dz = b2&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(P))) = dz
	dA = dz
	dB = aS
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(P))) = dA & -8193
	goto cB
aA:
	b4 = 0
	il = m.G1
	if il == 2 {
		goto cC
	}
	Y = aT
	Q = G
	dF = b4
	dG = b4
cD:
	iu = m.G1
	if iu == 2 {
		goto cE
	}
	ak = b4
cF:
	iB = m.G1
	if iB == 0 {
		goto cG
	}
	y = dF
	aV = dG
cH:
	iD = m.G1
	if aV != 0 {
		goto cI
	}
	dI = 1
cJ:
	if dI != 0 {
		goto cK
	}
	C = Y
cL:
	iI = m.G1
	if iI != 0 {
		goto cM
	}
	al = base.B2i32(C == 0)
cN:
	iJ = m.G1
	if iJ == 0 {
		goto cO
	}
cP:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(ak == 1) != 0 {
		goto cQ
	}
	b6 = C
cR:
	iO = m.G1
	if iO == 0 {
		b7 = b6
		goto t
	}
	am = b6
g:
	iP = m.G1
	if iP == 0 {
		goto cS
	}
	aW = am
	aX = Q
cT:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(ak == 2) != 0 {
		goto cU
	}
cV:
	iS = m.G1
	if iS == 0 {
		goto cW
	}
	aY = aW
cX:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(ak == 3) != 0 {
		goto cY
	}
	dN = aY
cZ:
	b7 = dN
t:
	iY = m.G1
	if iY == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i8 = m.G1
	if i8 == 1 {
		e = c
		f = u
		g = aT
		h = t
		i = G
		j = X
		k = O
		l = E
		n = F
		o = 8
		goto a
	}
	b8 = dO
	goto aB
cC:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(aU)))
	ir = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	is = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	it = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	Y = iq
	Q = it
	dF = ir
	dG = is
	goto cD
c:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = a2
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a1
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 16
	dO = 0
	goto u
cE:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	ak = iA
	goto cF
cG:
	iC = m.G0
	dH = iC - 16
	m.G0 = dH
	y = dH
	aV = base.B2i32(Y&1 == 0)
	goto cH
cI:
	dI = iD
	goto cJ
cK:
	iE = m.G1
	dJ = 0
	if base.B2i32(iE == dJ)|base.B2i32(ak == dJ) != 0 {
		goto c1
	}
	b5 = Y
c2:
	iH = m.G1
	if iH == 0 {
		b7 = b5
		goto t
	}
	C = b5
	goto cL
c1:
	m.StepsLeft = b - 1
	iF = Fn7364(m, Y, Q)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		aZ = Y
		a0 = Q
		a1 = aV
		a2 = 0
		goto c
	}
	b5 = iF
	goto c2
cM:
	al = aV
	goto cN
cO:
	if al != 0 {
		am = C
		goto g
	}
	if C&2 != 0 {
		am = C
		goto g
	}
	iK = *(*int32)(unsafe.Add(a, uint32(C)))
	if iK&31 != 10 {
		am = C
		goto g
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	iM = Fn4191(m, C, Q)
	a = m.M
	b = m.StepsLeft
	dK = 1
	iN = m.G1
	if iN == dK {
		aZ = C
		a0 = Q
		a1 = al
		a2 = dK
		goto c
	}
	b6 = iM
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	aW = y + 12
	aX = y + 8
	goto cT
cU:
	dL = 1
	m.StepsLeft = b - 1
	Fn7325(m, aW, aX, dL)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == dL {
		aZ = aW
		a0 = aX
		a1 = al
		a2 = 2
		goto c
	}
	goto cV
cW:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aY = iU
	goto cX
cY:
	dM = 1
	m.StepsLeft = b - 1
	iW = Fn10772(m, aY, 43, dM, y)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == dM {
		aZ = aY
		a0 = aX
		a1 = al
		a2 = 3
		goto c
	}
	dN = iW
	goto cZ
c0:
	m.G0 = y + 16
	dO = b7
	goto u
aC:
	a4 = u + O
	dP = base.B2i32(a4 < c)
	if a4 < c {
		u = a4
		di = dP
		G = b8
		ah = X
		bK = O
		goto ag
	}
	dQ = a4
	dR = dP
	goto aD
aF:
	m.StepsLeft = b
	return b9
aH:
	jc = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = jc
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4979(m, a5, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		e = a5
		f = ca
		g = cb
		h = cc
		i = cd
		j = ce
		k = cf
		l = cg
		n = ch
		o = 9
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn5120(m, Z)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e = an
		f = Z
		g = ao
		h = ap
		i = aq
		j = ar
		k = as
		l = at
		n = au
		o = 10
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	jk = *(*int32)(unsafe.Add(a, _consts[11]))
	a6 = jk
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4979(m, a6, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		e = a6
		f = ci
		g = cj
		h = ck
		i = cl
		j = cm
		k = cn
		l = co
		n = cp
		o = 11
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cr = 0
	jp = m.G1
	if jp == 2 {
		goto c3
	}
	d1 = cr
	d2 = cr
c4:
	jw = m.G1
	if jw == 2 {
		goto c5
	}
	d3 = cr
c6:
	jD = m.G1
	if jD == 0 {
		goto c7
	}
	ct = d1
	cu = d2
c8:
	jF = m.G1
	d5 = 0
	if base.B2i32(jF == d5)|base.B2i32(d3 == d5) != 0 {
		goto c9
	}
da:
	jH = m.G1
	if jH == 0 {
		goto db
	}
v:
	jR = m.G1
	if jR == 1 {
		e = cq
		f = a7
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = 12
		goto a
	}
	goto aX
c3:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(d0)))
	jv = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = jv
	d2 = ju
	goto c4
dc:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = 0
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = cu
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = ct
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 8
	goto v
c5:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	d3 = jC
	goto c6
c7:
	jE = m.G0
	cs = jE - 16
	m.G0 = cs
	m.StepsLeft = b - 1
	d4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = d4
	ct = d4
	cu = cs
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn10083(m, ct)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto dc
	}
	goto da
db:
	m.G0 = cu + 16
	goto v
aY:
	jT = *(*int32)(unsafe.Add(a, _consts[11]))
	bf = jT
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4979(m, bf, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		e = bf
		f = a7
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	cw = 0
	jY = m.G1
	if jY == 2 {
		goto dd
	}
	R = cv
	ef = cw
	eg = cw
de:
	j6 = m.G1
	if j6 == 2 {
		goto df
	}
	bg = cw
dg:
	kd = m.G1
	if kd == 0 {
		goto dh
	}
	bh = ef
	av = eg
di:
	kh = m.G1
	eh = 0
	if base.B2i32(kh == eh)|base.B2i32(bg == eh) != 0 {
		goto dj
	}
	aw = bh
dk:
	kk = m.G1
	if kk != 0 {
		goto dl
	}
	bi = base.B2i32(av != 64)
dm:
	kl = m.G1
	if kl == 0 {
		goto dn
	}
	bj = R
do:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(bg == 1) != 0 {
		goto dp
	}
dq:
	cy = bj
w:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bg == 2) != 0 {
		goto dr
	}
ds:
	kt = m.G1
	if kt == 0 {
		goto dt
	}
du:
	kD = m.G1
	if kD == 1 {
		e = d7
		f = d8
		g = d9
		h = cv
		i = ea
		j = eb
		k = ec
		l = ed
		n = ee
		o = 14
		goto a
	}
	goto a5
dd:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 12
	j2 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	R = j3
	ef = j5
	eg = j4
	goto de
h:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = cC
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cz
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cA
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 12
	goto du
df:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	bg = kc
	goto dg
dh:
	m.StepsLeft = b - 1
	ke = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(R+24)))
	bh = kg
	av = kf
	goto di
dj:
	m.StepsLeft = b - 1
	ki = Fn5113(m, 25257897, av, bh)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		cz = R
		cA = bh
		cB = av
		cC = 0
		goto h
	}
	aw = ki
	goto dk
dl:
	bi = av
	goto dm
dn:
	if bi != 0 {
		cy = R
		goto w
	}
	km = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if km&131072 == 0 {
		cy = R
		goto w
	}
	kn = *(*int32)(unsafe.Add(a, _consts[51]))
	bj = kn
	goto do
dp:
	m.StepsLeft = b - 1
	kp = Fn10599(m, aw, bj, 27)
	a = m.M
	b = m.StepsLeft
	ei = 1
	kq = m.G1
	if kq == ei {
		cz = bj
		cA = aw
		cB = bi
		cC = ei
		goto h
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn5150(m, aw)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		cz = cy
		cA = aw
		cB = bi
		cC = 2
		goto h
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c8, c9, da, db, dc, h, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, e, ai, Q, y, d, by, bz, bA, w, f, dn, do, dp, dq, dr int32
	var ds, dt, g, du, bB, aT, bC, c, aj, aU, dv, bD, aV, dw, dx, dy int32
	var dz, dA, aW, dB, dC, dD, i, bE, bF, dE, dF, dG, dH, dI, dJ, dK int32
	var R, dL, dM, bG, ak, F, dN, dO, dP, S, dQ, bH, dR, bI, dS, dT int32
	var aX, dU, T, dV, bJ, dW, bK, dX, aY, dY, al, dZ, d0, d1, bL, d2 int32
	var d3, bM, am, bN, d4, d5, d6, bO, d7, an, ao, ap, d8, d9, ea, eb int32
	var ec, ed, aZ, ee, ef, eg, bP, eh, U, ei, bQ, bR, bS, bT, bU, a0 int32
	var a1, aq, ej, ek, ar, el, em, bV, en, z, eo, G, bW, as, a2, A int32
	var ep, eq, er, es, et, eu, ev, ew, at, ex, ey, ez, eA, eB, eC, eD int32
	var eE, bX, eF, eG, bY, eH, eI, eJ, eK, eL, eM, bZ, eN, eO, eP, eQ int32
	var eR, b0, eS, x, eT, V, a3, b1, eU, au, b2, b3, b4, b5, b6, b7 int32
	var j, B, eV, a4, b8, b9, av, H, I, eW, ca, cb, cc, aw, eX, a5 int32
	var eY, eZ, e0, e1, e2, cd, e3, e4, J, ce, e5, e6, e7, e8, e9, fa int32
	var fb, a6, fc, cf, ax, cg, fd, ay, fe, ch, ff, fg, a7, fh, W, ci int32
	var fi, fj, a8, fk, fl, cj, fm, ck, fn, cl, cm, cn, fo, fp, fq, fr int32
	var fs, ft, co, fu, fv, fw, a9, fx, az, fy, cp, cq, X, Y, Z, fz int32
	var fA, cr, cs, ba, K, L, bb, fB, fC, bc, aa, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, fD, cD, fE, cE, aA, aB, ab, bd, be, bf, bg int32
	var fF, fG, aC, aD, C, ac, N, D, fH, fI, fJ, cF, aE, O, aF, fK int32
	var cG, bh, bi, fL, fM, fN, fO, fP, fQ, fR, fS, aG, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, cH, cI, f1, f2, cJ, f3, f4, f5, f6, f7, f8, cK int32
	var f9, ga, gb, gc, gd, cL, ge, cM, bj, P, gf, gg, gh, cN, ad, ae int32
	var af, gi, gj, gk, ag, gl, cO, aH, aI, gm, gn, gp, bk, gq, aJ, aK int32
	var aL, aM, aN, ah, aO, aP, aQ, gr, cP, gs, gt, gu, gv, gw, bl, gx int32
	var gy, gz, aR, bm, bn, gA, gB, gC, gD, gE, gF, gG, bo, gH, cQ, gI int32
	var gJ, bp, gK, cR, gL, gM, cS, cT, gN, gO, gP, gQ, gR, gS, bq, gT int32
	var gU, gV, gW, gX, cU, cV, cW, cX, cY, br, cZ, c0, c1, gY, c2, c3 int32
	var gZ, g0, g1, g2, g3, bs, g4, g5, g6, aS, bt, bu, g7, g8, g9, ha int32
	var hb, hc, hd, bv, he, c4, hf, hg, bw, hh, c5, hi, hj, c6, c7, hk int32
	var hl, hm, hn, ho, hp, bx, hq, hr, hs, ht, hu, k, l, n, o, p int32
	var q, r, s, t, u, hv, hw, hx, hy, hz, hA, v, hB, hC, hD int32
	E = 0
	c8 = m.G1
	if c8 == 2 {
		goto o
	}
	e = l0
	ai = l1
	Q = l2
	y = l3
	d = l4
	by = E
	bz = E
	bA = E
	w = E
	f = E
p:
	dn = m.G1
	if dn == 2 {
		goto q
	}
	g = E
r:
	du = m.G1
	if du == 0 {
		goto s
	}
	c = by
	aj = bz
	aU = bA
t:
	dv = m.G1
	bD = 0
	if base.B2i32(dv == bD)|base.B2i32(g == bD) != 0 {
		goto u
	}
	U = aj
v:
	ei = m.G1
	if ei == 0 {
		goto w
	}
	a0 = ai
	a1 = Q
	aq = aU
x:
	ej = m.G1
	if ej == 0 {
		goto y
	}
	ar = a0
z:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	z = U
B:
	eo = m.G1
	if eo == 0 {
		goto C
	}
	as = ar
	a2 = a1
	A = aq
D:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	x = y
F:
	eT = m.G1
	if eT == 0 {
		goto G
	}
	b6 = as
	b7 = a2
	j = z
	B = w
H:
	eV = m.G1
	if eV == 0 {
		goto I
	}
	av = b6
	H = b7
	I = x
J:
	eW = m.G1
	if eW == 0 {
		goto K
	}
	aw = av
L:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	az = I
N:
	fy = m.G1
	if fy == 0 {
		goto O
	}
	X = aw
	Y = az
	Z = j
b:
	fz = m.G1
	if fz != 0 {
		goto P
	}
	fA = *(*int32)(unsafe.Add(a, uint32(B)))
	cr = 1
	cs = fA
Q:
	ba = Y
	K = Z
	L = cr
	bb = cs
R:
	fB = m.G1
	if fB == 0 {
		goto S
	}
	cu = H
	cv = L
	cw = f
T:
	cx = bb
	cy = cu
	cz = ba
	cA = K
	cB = cv
	cC = cw
U:
	fD = m.G1
	if fD == 0 {
		goto V
	}
	cE = cB
W:
	aA = cx
	aB = cy
	ab = cz
	bd = cA
	be = cE
	bf = B
	bg = cC
e:
	fF = m.G1
	if fF == 0 {
		goto X
	}
	aC = aA
	aD = aB
	C = bd
	ac = be
	N = bf
	D = bg
Y:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	fJ = m.G1
	if fJ == 0 {
		goto ab
	}
	aE = aC
	O = aD
	aF = ab
ac:
	fK = m.G1
	if fK == 0 {
		goto ad
	}
	bi = aE
ae:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
	cM = aF
ag:
	bj = bi
	P = cM
f:
	gf = m.G1
	if gf == 0 {
		goto ah
	}
	ad = bj
	ae = O
	af = ac
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	ag = N
ak:
	gl = m.G1
	if gl == 0 {
		goto al
	}
	aH = e
	aI = d
am:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(g == 7) != 0 {
		goto an
	}
	bk = ad
ao:
	gq = m.G1
	if gq == 0 {
		goto ap
	}
	aJ = aH
	aK = bk
	aL = ae
	aM = P
	aN = aI
	ah = C
	aO = af
	aP = ag
	aQ = D
g:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
ar:
	gX = m.G1
	if gX == 0 {
		goto as
	}
	cU = aJ
	cV = aK
	cW = aL
	cX = aM
	cY = aN
	br = ah
	cZ = aO
	c0 = aP
	c1 = aQ
at:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
av:
	hu = m.G1
	if hu == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
o:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 40
	dc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	de = *(*int32)(unsafe.Add(a, uint32(h)+8))
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	di = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dd
	ai = dm
	Q = de
	y = df
	d = dg
	by = dh
	bz = di
	bA = dj
	w = dk
	f = dl
	goto p
a:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = u
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 40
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
	g = dt
	goto r
s:
	bB = m.G0
	aT = bB - 48
	m.G0 = aT
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bC
	c = aT
	aj = bC
	aU = bB
	goto t
u:
	aV = 0
	dw = m.G1
	if dw == 2 {
		goto ax
	}
	i = aj
	bE = aV
	bF = aV
ay:
	dE = m.G1
	if dE == 2 {
		goto az
	}
	R = aV
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	ak = bE
	F = bF
aC:
	dN = m.G1
	if dN == 0 {
		goto aD
	}
	S = ak
aE:
	dQ = m.G1
	if S != 0 {
		goto aF
	}
	bH = 1
aG:
	if bH != 0 {
		goto aH
	}
	T = S
aI:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(R == 1) != 0 {
		goto aJ
	}
	aY = i
aK:
	dY = m.G1
	if dY == 0 {
		goto aL
	}
	al = aY
aM:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(R == 2) != 0 {
		goto aN
	}
	bL = al
aO:
	d2 = m.G1
	if d2 == 0 {
		goto aP
	}
	bM = bL
aQ:
	am = bM
	bN = T
aR:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(R == 3) != 0 {
		goto aS
	}
	bO = am
aT:
	d7 = m.G1
	if d7 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		k = e
		l = ai
		n = Q
		o = y
		p = d
		q = aj
		r = aU
		s = w
		t = f
		u = 0
		goto a
	}
	U = bP
	goto v
ax:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(aW)))
	dC = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	i = dB
	bE = dD
	bF = dC
	goto ay
c:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ap
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = an
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = F
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bP = 0
	goto h
az:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	R = dK
	goto aA
aB:
	dM = m.G0
	bG = dM - 16
	m.G0 = bG
	ak = base.B2i32(i == 0)
	F = bG
	goto aC
aD:
	if ak != 0 {
		goto i
	}
	if i&3 != 0 {
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if dO&31 == 5 {
		am = i
		bN = ak
		goto aR
	}
i:
	dP = *(*int32)(unsafe.Add(a, _consts[52]))
	S = dP
	goto aE
aF:
	bH = dQ
	goto aG
aH:
	dR = m.G1
	bI = 0
	if base.B2i32(dR == bI)|base.B2i32(R == bI) != 0 {
		goto aV
	}
	aX = S
aW:
	dU = m.G1
	if dU == 0 {
		goto aX
	}
aY:
	T = aX
	goto aI
aV:
	m.StepsLeft = b - 1
	dS = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		an = i
		ao = S
		ap = 0
		goto c
	}
	aX = dS
	goto aW
aX:
	*(*int32)(unsafe.Add(a, _consts[52])) = aX
	goto aY
aJ:
	bJ = 0
	m.StepsLeft = b - 1
	dW = Fn10953(m, i, T, bJ, bJ, i)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dX = m.G1
	if dX == bK {
		an = i
		ao = T
		ap = bK
		goto c
	}
	aY = dW
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aY
	al = F + 12
	goto aM
aN:
	m.StepsLeft = b - 1
	d0 = Fn9506(m, al)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		an = al
		ao = T
		ap = 2
		goto c
	}
	bL = d0
	goto aO
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bM = d3
	goto aQ
aS:
	m.StepsLeft = b - 1
	d5 = Fn5337(m, am)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		an = am
		ao = bN
		ap = 3
		goto c
	}
	bO = d5
	goto aT
aU:
	m.G0 = F + 16
	bP = bO
	goto h
w:
	bQ = 8
	bR = c + bQ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = U
	bS = 4
	bT = d + bS
	bU = Q + bS
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	*(*int32)(unsafe.Add(a, uint32(d))) = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d+bQ))) = 0
	a0 = base.B2i32(y != 2)
	a1 = bU
	aq = bT
	goto x
y:
	if a0 != 0 {
		ek = *(*int32)(unsafe.Add(a, _consts[53]))
		ar = ek
		goto z
	}
	aA = 134217729
	aB = 877
	ab = 2
	bd = U
	be = aq
	bf = w
	bg = f
	goto e
A:
	m.StepsLeft = b - 1
	em = Fn5914(m, y, ar)
	a = m.M
	b = m.StepsLeft
	bV = 1
	en = m.G1
	if en == bV {
		k = e
		l = ar
		n = a1
		o = y
		p = d
		q = U
		r = aq
		s = w
		t = f
		u = bV
		goto a
	}
	z = em
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	G = 2
	bW = base.B2i32(z == G)
	if z == G {
		aA = G
		aB = G
		ab = y
		bd = z
		be = bW
		bf = w
		bg = f
		goto e
	}
	as = G
	a2 = G
	A = bW
	goto D
E:
	eq = m.G1
	if eq == 2 {
		goto aZ
	}
	at = z
a0:
	ex = m.G1
	ey = m.G1
	if ey == 2 {
		goto a1
	}
	bX = 0
a2:
	if base.B2i32(ex == 0)|base.B2i32(bX == 0) != 0 {
		goto a3
	}
	bY = at
a4:
	eH = m.G1
	if eH == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eS = m.G1
	if eS == 1 {
		k = e
		l = as
		n = a2
		o = y
		p = d
		q = z
		r = A
		s = w
		t = f
		u = 2
		goto a
	}
	x = b0
	goto F
aZ:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	at = ew
	goto a0
a6:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + bZ
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = at
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bZ
	b0 = 0
	goto j
a1:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bX = eE
	goto a2
a3:
	m.StepsLeft = b - 1
	eF = Fn7561(m, at, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a6
	}
	bY = eF
	goto a4
a5:
	b0 = bY
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V&8192 == 0 {
		goto a7
	}
	au = int32(uint32(V)>>15) & 127
	b2 = base.B2i32(4 <= uint32(au))
	if 4 <= uint32(au) {
		aJ = e
		aK = b2
		aL = V
		aM = x
		aN = d
		ah = au
		aO = A
		aP = w
		aQ = f
		goto g
	}
	b3 = b2
	b4 = au
	b5 = x + 12
a8:
	b6 = b3
	b7 = V
	j = b4
	B = b5
	goto H
a7:
	a3 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if 3 < uint32(a3) {
		aJ = e
		aK = as
		aL = V
		aM = x
		aN = d
		ah = a3
		aO = A
		aP = w
		aQ = f
		goto g
	}
	b1 = x + 20
	eU = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = b1
	b4 = a3
	b5 = eU
	goto a8
I:
	if j != 0 {
		b8 = 2
		b9 = *(*int32)(unsafe.Add(a, uint32(B+j<<(uint(b8)%32)-4)))
		av = base.B2i32(b9 == 0)
		H = b9
		I = b8
		goto J
	}
	a4 = 2
	cx = a4
	cy = a4
	cz = a4
	cA = j
	cB = A
	cC = f
	goto U
K:
	if av != 0 {
		X = av
		Y = I
		Z = j
		goto b
	}
	ca = H & 3
	if ca != 0 {
		X = ca
		Y = I
		Z = j
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	cc = base.B2i32(cb&31 != 8)
	if cb&31 != 8 {
		X = cc
		Y = I
		Z = j
		goto b
	}
	aw = cc
	goto L
M:
	a5 = 0
	eY = m.G1
	if eY == 2 {
		goto a9
	}
	J = H
	ce = a5
ba:
	e5 = m.G1
	if e5 == 2 {
		goto bb
	}
	a6 = a5
bc:
	fc = m.G1
	if fc == 0 {
		goto bd
	}
	ax = ce
	cg = a5
be:
	fd = m.G1
	if fd == 0 {
		goto bf
	}
	ay = ax
bg:
	fe = m.G1
	ch = 0
	if base.B2i32(fe == ch)|base.B2i32(a6 == ch) != 0 {
		goto bh
	}
	a7 = J
bi:
	fh = m.G1
	if fh == 0 {
		goto bj
	}
	W = a7
	ci = ay
bk:
	fi = m.G1
	if fi == 0 {
		goto bl
	}
	a8 = ci
bm:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(a6 == 1) != 0 {
		goto bn
	}
	ck = W
bo:
	fn = m.G1
	if fn == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fx = m.G1
	if fx == 1 {
		k = e
		l = aw
		n = H
		o = I
		p = d
		q = j
		r = A
		s = B
		t = f
		u = 3
		goto a
	}
	az = a9
	goto N
a9:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	J = e3
	ce = e4
	goto ba
k:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = cn
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cl
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	a9 = 0
	goto d
bb:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	a6 = fb
	goto bc
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = cf
	cg = cf & 32768
	goto be
bf:
	if cg != 0 {
		W = J
		ci = ax
		goto bk
	}
	ay = int32(uint32(ax)>>16) & 15
	goto bg
bh:
	m.StepsLeft = b - 1
	ff = Fn5896(m, J, ay)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		cl = J
		cm = ay
		cn = 0
		goto k
	}
	a7 = ff
	goto bi
bj:
	a9 = a7
	goto d
bl:
	fj = *(*int32)(unsafe.Add(a, uint32(W+28)))
	a8 = fj
	goto bm
bn:
	m.StepsLeft = b - 1
	fl = Fn5896(m, W, a8)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fm = m.G1
	if fm == cj {
		cl = W
		cm = a8
		cn = cj
		goto k
	}
	ck = fl
	goto bo
bp:
	a9 = ck
	goto d
O:
	cp = j - 1
	if cp != 0 {
		X = aw
		Y = az
		Z = cp
		goto b
	}
	cq = 0
	ba = az
	K = cq
	L = cq
	bb = 2
	goto R
P:
	cr = A
	cs = X
	goto Q
S:
	if uint32(K) <= uint32(L) {
		goto bq
	}
	fC = *(*int32)(unsafe.Add(a, uint32(B+L<<2)))
	bc = fC
	aa = L + 1
br:
	ct = base.B2i32(aa != K)
	if aa != K {
		cU = e
		cV = bb
		cW = bc
		cX = ba
		cY = d
		br = K
		cZ = ct
		c0 = B
		c1 = aa
		goto at
	}
	cu = bc
	cv = ct
	cw = aa
	goto T
bq:
	bc = 2
	aa = L
	goto br
V:
	cD = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cD
	fE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fE
	goto W
X:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	aC = c + 40
	aD = c + 36
	C = fG
	ac = c + 32
	N = c + 12
	D = c + 28
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6257(m, aC, aD, ab, ac, D, N)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		k = e
		l = aC
		n = aD
		o = ab
		p = d
		q = C
		r = ac
		s = N
		t = D
		u = 4
		goto a
	}
	goto aa
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = base.B2i32(cF == 2)
	O = cF
	aF = 438
	goto ac
ad:
	if aE != 0 {
		bj = aE
		P = aF
		goto f
	}
	cG = 0
	bh = base.B2i32(O&1 == cG)
	if bh != cG {
		bi = bh
		goto ae
	}
	bj = bh
	P = O >> 1
	goto f
af:
	fM = m.G1
	if fM == 2 {
		goto bs
	}
	aG = O
bt:
	fT = m.G1
	fU = m.G1
	if fU == 2 {
		goto bu
	}
	cH = 0
bv:
	if base.B2i32(fT == 0)|base.B2i32(cH == 0) != 0 {
		goto bw
	}
	cJ = aG
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ge = m.G1
	if ge == 1 {
		k = e
		l = bi
		n = O
		o = aF
		p = d
		q = C
		r = ac
		s = N
		t = D
		u = 5
		goto a
	}
	cM = cL
	goto ag
bs:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aG = fS
	goto bt
bz:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cI
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + cK
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aG
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cK
	cL = 0
	goto l
bu:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cH = f0
	goto bv
bw:
	cI = 0
	m.StepsLeft = b - 1
	f1 = Fn7372(m, aG, cI)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bz
	}
	cJ = f1
	goto bx
by:
	cL = cJ
	goto l
ah:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cN = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cN
	ad = gh
	ae = gg
	af = cN
	goto ai
aj:
	m.StepsLeft = b - 1
	gj = Fn5538(m, af, e, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		k = e
		l = ad
		n = ae
		o = P
		p = d
		q = C
		r = af
		s = N
		t = D
		u = 6
		goto a
	}
	ag = gj
	goto ak
al:
	cO = 12
	*(*int32)(unsafe.Add(a, uint32(ag+cO))) = 0
	aH = d + 8
	aI = c + cO
	goto am
an:
	m.StepsLeft = b - 1
	gn = Fn6262(m, ag, C, ad, ae, aI, P)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		k = aH
		l = ad
		n = ae
		o = P
		p = aI
		q = C
		r = af
		s = ag
		t = D
		u = 7
		goto a
	}
	bk = gn
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk
	m.G0 = c + 48
	m.StepsLeft = b
	return
aq:
	cP = 0
	gs = m.G1
	if gs == 2 {
		goto bA
	}
	aR = ah
	bm = cP
	bn = 3
bB:
	gA = m.G1
	if gA == 2 {
		goto bC
	}
	bo = cP
bD:
	gH = m.G1
	cQ = 0
	if base.B2i32(gH == cQ)|base.B2i32(bo == cQ) != 0 {
		goto bE
	}
	bp = aR
bF:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(bo == 1) != 0 {
		goto bG
	}
bH:
	gM = m.G1
	if gM == 0 {
		goto bI
	}
bJ:
	gW = m.G1
	if gW == 1 {
		k = aJ
		l = aK
		n = aL
		o = aM
		p = aN
		q = ah
		r = aO
		s = aP
		t = aQ
		u = 8
		goto a
	}
	goto ar
bA:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(bl)))
	gy = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	aR = gx
	bm = gy
	bn = gz
	goto bB
m:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cT
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cS
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bn
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 12
	goto bJ
bC:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bo = gG
	goto bD
bE:
	m.StepsLeft = b - 1
	gI = Fn10738(m, aR, bm, bn)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		cS = aR
		cT = 0
		goto m
	}
	bp = gI
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5150(m, bp)
	a = m.M
	b = m.StepsLeft
	cR = 1
	gL = m.G1
	if gL == cR {
		cS = bp
		cT = cR
		goto m
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	c2 = 0
	c3 = 2
	gZ = m.G1
	if gZ == c3 {
		goto bK
	}
	aS = br
	bt = c2
	bu = c3
bL:
	g7 = m.G1
	if g7 == 2 {
		goto bM
	}
	bv = c2
bN:
	he = m.G1
	c4 = 0
	if base.B2i32(he == c4)|base.B2i32(bv == c4) != 0 {
		goto bO
	}
	bw = aS
bP:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(bv == 1) != 0 {
		goto bQ
	}
bR:
	hj = m.G1
	if hj == 0 {
		goto bS
	}
bT:
	ht = m.G1
	if ht == 1 {
		k = cU
		l = cV
		n = cW
		o = cX
		p = cY
		q = br
		r = cZ
		s = c0
		t = c1
		u = 9
		goto a
	}
	goto av
bK:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	aS = g4
	bt = g5
	bu = g6
	goto bL
n:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = c7
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c6
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bu
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	goto bT
bM:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	bv = hd
	goto bN
bO:
	m.StepsLeft = b - 1
	hf = Fn10738(m, aS, bt, bu)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		c6 = aS
		c7 = 0
		goto n
	}
	bw = hf
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5150(m, bw)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	hi = m.G1
	if hi == c5 {
		c6 = bw
		c7 = c5
		goto n
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bX, bY, bZ, b0, b1, d, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, G, e, o, g, I, j, aV, aw, aW, aX, aY, J int32
	var T, cf, cg, ch, ci, cj, ck, cl, k, cm, cn, aZ, a0, a1, U, c int32
	var h, C, co, a2, i, ax, cp, cq, cr, K, cs, a3, ct, a4, cu, cv int32
	var cw, cx, cy, cz, cA, V, cB, cC, cD, cE, cF, cG, cH, cI, a5, cJ int32
	var cK, a6, cL, cM, cN, cO, cP, cQ, a7, cR, cS, cT, cU, cV, a8, cW int32
	var ay, cX, a9, cY, W, ba, az, aA, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var X, c7, c8, c9, da, db, dc, dd, de, bb, df, dg, bc, dh, di, dj int32
	var dk, dl, dm, bd, dn, do, dp, dq, dr, be, bf, ds, bg, L, H, dt int32
	var du, bh, bi, dv, Y, Z, bj, aa, ab, dw, bk, bl, bm, bn, D, p int32
	var N, O, dx, bo, P, E, q, dy, dz, dA, dB, dC, l, F, dD, bp int32
	var dE, ac, aB, dF, ad, dG, dH, dI, dJ, dK, ae, dL, dM, dN, dO, af int32
	var aC, aD, bq, dP, dQ, dR, dS, dT, dU, dV, br, dW, dX, dY, aE, aF int32
	var dZ, bs, d0, d1, bt, d2, d3, d4, d5, d6, d7, d8, ag, d9, ea, eb int32
	var bu, ec, bv, bw, Q, aG, ed, bx, by, bz, bA, aH, ah, aI, R, ee int32
	var ef, eg, aJ, eh, ei, bB, bC, bD, ej, ai, aj, ak, al, ek, bE, el int32
	var em, S, en, bF, aK, bG, bH, bI, bJ, am, bK, aL, aM, an, aN, eo int32
	var ao, ep, bL, eq, bM, ap, er, aq, bN, bO, aO, aP, ar, as, aQ, es int32
	var et, eu, aR, ev, bP, at, au, bQ, bR, ew, ex, ey, bS, aS, aT, aU int32
	var ez, bT, eA, eB, bU, av, eC, bV, bW, eD, r, s, t, u, v, w int32
	var x, y, z, A, B, eE, eF, eG, eH, eI, eJ, f, eK, eL, eM int32
	var eN int64
	n = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	G = l0
	e = l1
	o = l2
	g = l3
	I = l4
	j = l5
	aV = n
	aw = n
	aW = n
	aX = n
	aY = n
	J = n
	T = n
i:
	cf = m.G1
	if cf == 2 {
		goto j
	}
	k = n
k:
	cm = m.G1
	if cm == 0 {
		goto l
	}
	U = aV
	c = aW
	h = aX
	C = aY
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	i = U
	ax = aw
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	K = ax
q:
	cs = m.G1
	if K != 0 {
		goto r
	}
	a3 = 1
s:
	if a3 != 0 {
		goto t
	}
	a9 = K
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	az = i
	aA = a9
w:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	bg = aA
y:
	L = az
	H = bg
b:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	bh = L
	bi = H
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	bk = bh
	bl = bi
	bm = C
	bn = J
C:
	D = bk
	p = bl
	N = bm
	O = bn
c:
	dx = m.G1
	if dx == 0 {
		goto D
	}
	P = N
	E = O
	q = T
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	l = o
	F = D
I:
	dD = m.G1
	if dD == 0 {
		goto J
	}
	ac = j
	aB = p
K:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bv = F
M:
	bw = ac
	Q = bv
	aG = aB
N:
	ed = m.G1
	if ed == 0 {
		goto O
	}
	bz = bw
	bA = P
P:
	aH = bz
	ah = Q
	aI = aG
	R = bA
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	aJ = aH
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	ai = aJ
	aj = ah
	ak = aI
	al = E
U:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
	S = aj
W:
	en = m.G1
	if en == 0 {
		goto X
	}
	bH = l
	bI = ai
	bJ = ak
Y:
	am = bH
	bK = bI
	aL = S
	aM = bJ
	an = R
	aN = al
Z:
	eo = m.G1
	if eo != 0 {
		goto aa
	}
	ao = base.B2i32(h != 84)
ab:
	ep = m.G1
	if ep == 0 {
		goto ac
	}
	aO = e
	aP = am
	ar = g
	as = aL
	aQ = h
ad:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 6) != 0 {
		goto ae
	}
	aR = aP
af:
	ev = m.G1
	if ev == 0 {
		av = aR
		goto ag
	}
	bP = aO
	at = aR
	au = ar
	bQ = as
	bR = aQ
ah:
	ew = m.G1
	if ew == 0 {
		goto ai
	}
	aS = bP
	aT = au
	aU = bR
aj:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(k == 7) != 0 {
		goto ak
	}
	bU = at
al:
	av = bU
ag:
	eC = m.G1
	if eC == 0 {
		goto am
	}
d:
	eD = m.G1
	if eD == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 52
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = b2
	e = ce
	o = b3
	g = b4
	I = b5
	j = b6
	aV = b7
	aw = b8
	aW = b9
	aX = ca
	aY = cb
	J = cc
	T = cd
	goto i
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = B
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = A
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 52
	m.StepsLeft = b
	return
j:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	k = cl
	goto k
l:
	cn = m.G0
	aZ = cn + -64
	m.G0 = aZ
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	a1 = a0 & 65534
	U = base.B2i32(a1 != 84)
	c = aZ
	h = a1
	C = a0
	goto m
n:
	if U != 0 {
		bh = U
		bi = aw
		goto A
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	i = a2
	ax = base.B2i32(a2&2176 == 0)
	goto o
p:
	if ax == 0 {
		goto ap
	}
	if i&512 != 0 {
		goto aq
	}
	K = base.B2i32(i&64 == 0)
	goto q
ap:
	cq = *(*int32)(unsafe.Add(a, _consts[55]))
	L = i
	H = cq
	goto b
aq:
	cr = *(*int32)(unsafe.Add(a, _consts[56]))
	L = i
	H = cr
	goto b
r:
	a3 = cs
	goto s
t:
	ct = m.G1
	a4 = 0
	if base.B2i32(ct == a4)|base.B2i32(k == a4) != 0 {
		goto ar
	}
	ay = K
as:
	cX = m.G1
	if cX == 0 {
		L = i
		H = ay
		goto b
	}
	a9 = ay
	goto u
ar:
	cu = m.G1
	if cu == 2 {
		goto at
	}
	V = 10
au:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto av
	}
	a5 = 0
aw:
	if base.B2i32(cB == 0)|base.B2i32(a5 == 0) != 0 {
		goto ax
	}
	a6 = V
ay:
	cL = m.G1
	if cL == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = m.G1
	if cW == 1 {
		r = e
		s = o
		t = g
		u = j
		v = i
		w = K
		x = h
		y = C
		z = J
		A = T
		B = 0
		goto a
	}
	ay = a8
	goto as
at:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	V = cA
	goto au
aA:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + a7
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = V
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + a7
	a8 = 0
	goto e
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto aw
ax:
	m.StepsLeft = b - 1
	cJ = Fn4528(m, V)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aA
	}
	a6 = cJ
	goto ay
az:
	a8 = a6
	goto e
v:
	W = 0
	ba = base.B2i32(i&256 == W)
	if i&256 == W {
		L = ba
		H = W
		goto b
	}
	az = ba
	aA = W
	goto w
x:
	c0 = m.G1
	if c0 == 2 {
		goto aB
	}
	X = 11
aC:
	c7 = m.G1
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	bb = 0
aE:
	if base.B2i32(c7 == 0)|base.B2i32(bb == 0) != 0 {
		goto aF
	}
	bc = X
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 1
	ds = m.G1
	if ds == bf {
		r = e
		s = o
		t = g
		u = j
		v = az
		w = aA
		x = h
		y = C
		z = J
		A = T
		B = bf
		goto a
	}
	bg = be
	goto y
aB:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	X = c6
	goto aC
aI:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bd
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = X
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bd
	be = 0
	goto f
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bb = de
	goto aE
aF:
	m.StepsLeft = b - 1
	df = Fn4528(m, X)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aI
	}
	bc = df
	goto aG
aH:
	be = bc
	goto f
z:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(du == 1)
	p = H
	N = C
	O = J
	goto c
B:
	Y = 1
	Z = 0
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = base.B2i32(bj != Y)
	if bj != Y {
		D = Y
		p = Z
		N = C
		O = aa
		goto c
	}
	ab = C - 86
	switch ab {
	case 0:
		D = Y
		p = Z
		N = ab
		O = aa
		goto c
	case 1:
		goto aJ
	default:
	}
	bk = 0
	bl = Z
	bm = ab
	bn = aa
	goto C
aJ:
	dw = *(*int32)(unsafe.Add(a, uint32(e+20)))
	D = base.B2i32(dw == 0)
	p = Z
	N = ab
	O = aa
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bo
	eN = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = eN
	P = bo
	E = c + 48
	q = base.B2i32(h == 84)
	goto E
F:
	m.StepsLeft = b - 1
	Fn6970(m, G, o, I, j, E, D, q, p)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		r = e
		s = o
		t = g
		u = j
		v = D
		w = p
		x = h
		y = P
		z = E
		A = q
		B = 2
		goto a
	}
	goto G
H:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = dC
	F = dB
	goto I
J:
	if l != 0 {
		bw = j
		Q = F
		aG = p
		goto N
	}
	bp = base.B2i32(F != 2)
	if F != 2 {
		aH = j
		ah = F
		aI = bp
		R = P
		goto Q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j+68)))
	ac = dE
	aB = bp
	goto K
L:
	ad = 0
	dG = m.G1
	if dG == 2 {
		goto aK
	}
	af = ad
	aC = ad
	aD = ac
	bq = ad
aL:
	dP = m.G1
	if dP == 2 {
		goto aM
	}
	br = ad
aN:
	dW = m.G1
	if dW == 0 {
		goto aO
	}
	aE = aD
	aF = bq
aP:
	dZ = m.G1
	bs = 0
	if base.B2i32(dZ == bs)|base.B2i32(br == bs) != 0 {
		goto aQ
	}
	bt = af
aR:
	d2 = m.G1
	if d2 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		r = e
		s = l
		t = g
		u = ac
		v = F
		w = aB
		x = h
		y = P
		z = E
		A = q
		B = 3
		goto a
	}
	bv = bu
	goto M
aK:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = dL
	aC = dM
	aD = dN
	bq = dO
	goto aL
aT:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aF
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bu = 0
	goto g
aM:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	br = dV
	goto aN
aO:
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	dY = Fn4500(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = dY
	aF = dX
	goto aP
aQ:
	m.StepsLeft = b - 1
	d0 = Fn9443(m, aF, af, aC, aE)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aT
	}
	bt = d0
	goto aR
aS:
	bu = bt
	goto g
O:
	bx = base.B2i32(l != 0)
	by = base.B2i32(Q == 2)
	if Q == 2 {
		am = l
		bK = by
		aL = Q
		aM = aG
		an = bx
		aN = E
		goto Z
	}
	bz = by
	bA = bx
	goto P
R:
	m.StepsLeft = b - 1
	ef = Fn9411(m, ah)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		r = e
		s = l
		t = g
		u = aH
		v = ah
		w = aI
		x = h
		y = R
		z = E
		A = q
		B = 4
		goto a
	}
	aJ = ef
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aJ
	ei = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bB = 7
	if R&1 != 0 {
		goto aU
	}
	bC = 13
aV:
	if h == 84 {
		goto aW
	}
	bD = bC
aX:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = ej
	aj = ei
	ak = bD
	al = c + 32
	goto U
aU:
	bC = bB
	goto aV
aW:
	bD = bB
	goto aX
V:
	bE = 1
	m.StepsLeft = b - 1
	el = Fn6675(m, G, ai, aj, ak, bE, al)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == bE {
		r = e
		s = l
		t = g
		u = ai
		v = aj
		w = ak
		x = h
		y = R
		z = al
		A = q
		B = 5
		goto a
	}
	S = el
	goto W
X:
	bF = I + 12
	aK = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(bF))) = S
	bG = aK + 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = S
	bH = l + 1
	bI = bG
	bJ = aK
	goto Y
aa:
	ao = bK
	goto ab
ac:
	if ao != 0 {
		bP = e
		at = am
		au = g
		bQ = aL
		bR = h
		goto ah
	}
	bL = 4
	eq = *(*int32)(unsafe.Add(a, uint32(g+bL)))
	bM = 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e+bM))))
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am<<(uint(aq)%32) | aq
	bN = (int32(uint32(ap)>>(uint(bL)%32)) | int32(uint32(ap)>>5)) & 16
	bO = (bN|int32(uint32(ap)>>(uint(bM)%32))&55)<<(uint(aq)%32) | aq
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	aO = bO
	aP = bN
	ar = er
	as = eq
	aQ = ap
	goto ad
ae:
	m.StepsLeft = b - 1
	et = Fn6675(m, G, ar, as, 43, 2, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		r = aO
		s = aP
		t = ar
		u = ao
		v = as
		w = aM
		x = aQ
		y = an
		z = aN
		A = q
		B = 6
		goto a
	}
	aR = et
	goto af
ai:
	if an&1 == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(au+4)))
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at<<(uint(bS)%32) | bS
	aS = c + 16
	aT = ey
	aU = ex
	goto aj
ak:
	bT = 1
	m.StepsLeft = b - 1
	eA = Fn6675(m, G, aT, aU, 41, bT, aS)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bT {
		r = aS
		s = at
		t = aT
		u = ao
		v = bQ
		w = aM
		x = aU
		y = an
		z = aN
		A = q
		B = 7
		goto a
	}
	bU = eA
	goto al
am:
	bV = I + 12
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(av+8))) = bW
	*(*int32)(unsafe.Add(a, uint32(bV))) = av
	*(*int32)(unsafe.Add(a, uint32(bW+4))) = av
	goto d
an:
	m.G0 = c - -64
	goto ao
}
func Fn6974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, i, c, x, y, G, A, T, al, am, an, ao, ap, bc int32
	var bd, be, bf, bg, bh, bi, k, bj, aq, ar, U, n, as, d, H, V int32
	var j, at, bk, W, X, bl, au, Y, B, Z, av, aw, ax, ay, az, aa int32
	var ab, ac, bm, I, bn, aA, J, ad, K, L, bo, N, ae, aB, bp, aC int32
	var aD, C, D, aE, bq, af, o, ag, p, h, br, aF, ah, bs, bt, l int32
	var bu, ai, aG, e, bv, aH, bw, bx, O, by, P, bz, aI, bA, bB, z int32
	var bC, aJ, Q, bD, aK, bE, bF, q, bG, aL, E, bH, bI, bJ, aj, ak int32
	var bK, R, bL, aM, bM, bN, F, bO, aN, aO, aP, aQ, bP, bQ, aR, bR int32
	var bS, S, bT, aS, aT, aU, bU, r, s, t, u, v, bV, bW, bX, bY int32
	var bZ, b0, g, b1, b2, b3 int32
	_ = bo
	w = 0
	aV = m.G1
	if aV == 2 {
		goto d
	}
	i = l0
	c = l1
	x = l2
	y = l3
	G = l4
	A = l5
	T = l6
	al = w
	am = w
	an = w
	ao = w
	ap = w
e:
	bc = m.G1
	if bc == 2 {
		goto f
	}
	k = w
g:
	bj = m.G1
	if bj == 0 {
		goto h
	}
	af = al
	o = am
	ag = an
	p = ao
	h = ap
i:
	br = m.G1
	aF = 0
	if base.B2i32(br == aF)|base.B2i32(k == aF) != 0 {
		goto j
	}
	l = ag
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	e = af
m:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	bx = m.G1
	if bx != 0 {
		goto p
	}
	O = base.B2i32(A == 0)
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	P = O
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	z = l
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	Q = P
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
	q = z
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	E = Q
A:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(k == 4) != 0 {
		goto B
	}
C:
	bJ = m.G1
	if bJ == 0 {
		aO = c
		aP = E
		aQ = q
		goto D
	}
	aj = E
	ak = q
E:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	R = c
G:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 5) != 0 {
		goto H
	}
	F = ak
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
K:
	aO = R
	aP = aj
	aQ = F
D:
	bP = m.G1
	if bP == 0 {
		goto L
	}
M:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 6) != 0 {
		goto N
	}
	S = e
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
d:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 48
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = a0
	c = bb
	x = a1
	y = a2
	G = a3
	A = a4
	T = a5
	al = a6
	am = a7
	an = a8
	ao = a9
	ap = ba
	goto e
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = v
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = h
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 48
	m.StepsLeft = b
	return
f:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	k = bi
	goto g
h:
	aq = m.G0
	ar = -64
	U = aq + ar
	m.G0 = U
	n = *(*int32)(unsafe.Add(a, uint32(c-ar)))
	as = 8
	d = *(*int32)(unsafe.Add(a, uint32(x+as)))
	H = *(*int32)(unsafe.Add(a, uint32(c+60)))
	V = *(*int32)(unsafe.Add(a, uint32(H+as)))
	j = *(*int32)(unsafe.Add(a, uint32(c+112)))
	at = V + j<<2
	bk = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(bk) <= uint32(d) {
		goto R
	}
	ay = j - 8
	if uint32(j) < uint32(ay) {
		goto S
	}
	az = ay
T:
	aa = j
	ab = at - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa) <= uint32(az) {
		goto c
	}
	ac = aa - 1
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d) < uint32(bm) {
		aa = ac
		ab = ab - 4
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ac
	C = ac + n
	D = d
b:
	aE = x + 4
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = aE
	o = C
	ag = D
	p = bq
	h = U
	goto i
c:
	I = aq + -8
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	aA = *(*int32)(unsafe.Add(a, uint32(H+8)))
	J = 0
	ad = bn - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(uint32(ad-J)>>1) + J
	L = *(*int32)(unsafe.Add(a, uint32(aA+K<<2)))
	if d == L {
		goto W
	}
	bo = base.B2i32(uint32(L) < uint32(d))
	if uint32(L) < uint32(d) {
		goto X
	}
	N = J
Y:
	if uint32(L) < uint32(d) {
		goto Z
	}
	ae = K - 1
aa:
	if uint32(N) <= uint32(ae) {
		J = N
		ad = ae
		goto V
	}
	aB = N - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + n
	bp = *(*int32)(unsafe.Add(a, uint32(aA+aB<<2)))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d - bp
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+56))
	aD = aC - n
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aD
	C = aC
	D = aD
	goto b
R:
	W = j + 1
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(W) < uint32(X) {
		goto ac
	}
ad:
	C = j + n
	D = d
	goto b
ae:
	au = j + 9
	if uint32(au) < uint32(X) {
		goto af
	}
	Y = X
ag:
	if uint32(Y) <= uint32(W) {
		goto c
	}
	B = j
	Z = V + j<<2 + 4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(d) < uint32(av) {
		goto ai
	}
	if d == av {
		goto aj
	}
	ax = B + 1
	if Y-1 != ax {
		B = ax
		Z = Z + 4
		goto ah
	}
	goto c
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(W<<2+V)))
	if uint32(bl) <= uint32(d) {
		goto ae
	}
	goto ad
af:
	Y = au
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = B
	C = B + n
	D = d
	goto b
aj:
	aw = B + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aw
	C = aw + n
	D = d
	goto b
S:
	az = 0
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = n + K
	goto ab
X:
	N = K + 1
	goto Y
Z:
	ae = ad
	goto aa
j:
	ah = 0
	m.StepsLeft = b - 1
	bs = Fn6672(m, i, o, p, 18, ah, ah)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = c
		s = A
		t = af
		u = ag
		v = ah
		goto a
	}
	l = bs
	goto k
l:
	ai = y + 12
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(ai))) = l
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = l
	e = ai
	goto m
n:
	m.StepsLeft = b - 1
	Fn6720(m, i, x, y, 0, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bw = m.G1
	if bw == aH {
		r = c
		s = A
		t = e
		u = l
		v = aH
		goto a
	}
	goto o
p:
	O = A
	goto q
r:
	if O != 0 {
		aj = O
		ak = l
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 5
	P = h + 32
	goto s
t:
	aI = 1
	m.StepsLeft = b - 1
	bA = Fn6675(m, i, o, p, 56, aI, P)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == aI {
		r = c
		s = P
		t = e
		u = l
		v = 2
		goto a
	}
	z = bA
	goto u
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 5
	Q = h + 16
	goto w
x:
	aK = 1
	m.StepsLeft = b - 1
	bE = Fn6675(m, i, o, p, 64, aK, Q)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aK {
		r = c
		s = Q
		t = e
		u = z
		v = 3
		goto a
	}
	q = bE
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = q
	E = T + 3
	goto A
B:
	m.StepsLeft = b - 1
	Fn6978(m, i, c, x, y, E)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		r = c
		s = E
		t = e
		u = q
		v = 4
		goto a
	}
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 5
	R = h + 48
	goto G
H:
	aM = 1
	m.StepsLeft = b - 1
	bM = Fn6675(m, i, o, p, 64, aM, R)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aM {
		r = R
		s = aj
		t = e
		u = ak
		v = 5
		goto a
	}
	F = bM
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = F
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	goto M
N:
	aR = 1
	m.StepsLeft = b - 1
	bR = Fn6675(m, i, o, p, 15, aR, h)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aR {
		r = aO
		s = aP
		t = e
		u = aQ
		v = 6
		goto a
	}
	S = bR
	goto O
P:
	aS = y + 12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(aS))) = S
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = S
	aU = G + 28
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
	m.G0 = h - -64
	goto Q
}
func Fn7012(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bO, bP, bQ, bR, bS, s, bT, bU, bV, bW, aB, aC, aD, aE, bX int32
	var bY, bZ, b0, b1, b2, b3, h, b4, b5, aF, aG, U, t, i, aH, b6 int32
	var c, j, u, V, aI, aJ, b7, aK, b8, g, aL, W, d, b9, X, ca int32
	var aM, cb, aN, Y, Z, aO, aP, aQ, aR, aS, k, cc, cd, e, ce, cf int32
	var l, cg, aa, ch, ci, aT, ab, aU, ac, v, aV, aW, aX, aY, aZ, a0 int32
	var a1, cj, ck, cl, w, n, a2, a3, cm, a4, x, a5, ad, a6, a7, cn int32
	var a8, a9, ba, ae, bb, co, cp, cq, cr, bc, bd, o, be, bf, bg, af int32
	var bh, cs, bi, bj, y, ag, ah, z, ct, bk, bl, cu, cv, cw, cx, cy int32
	var bm, cz, cA, ai, bn, cB, cC, cD, cE, cF, cG, cH, bo, cI, cJ, A int32
	var cK, aj, ak, cL, bp, cM, cN, cO, cP, cQ, cR, cS, cT, bq, cU, cV int32
	var cW, cX, cY, B, al, am, cZ, br, c0, c1, c2, c3, c4, bs, c5, c6 int32
	var an, bt, c7, c8, c9, da, db, dc, dd, bu, de, df, C, dg, ao, ap int32
	var dh, bv, di, dj, dk, dl, dm, dn, do, dp, bw, dq, dr, ds, bx, dt int32
	var du, aq, D, E, dv, by, dw, dx, dy, dz, dA, bz, dB, dC, ar, bA int32
	var dD, dE, dF, dG, dH, dI, dJ, bB, dK, dL, F, dM, as, at, dN, bC int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, bD, dW, dX, dY, dZ, d0, bE, au int32
	var bF, d1, d2, av, d3, d4, d5, d6, d7, aw, d8, d9, ea, G, ax, bG int32
	var eb, ec, ed, ee, ef, eg, eh, p, ei, ej, bH, ek, bI, ay, el, em int32
	var q, en, bJ, bK, eo, ep, bL, eq, H, r, er, es, et, bM, eu, I int32
	var ev, ew, J, ex, ey, ez, az, eA, eB, eC, K, L, N, eD, eE, eF int32
	var eG, eH, eI, aA, eJ, eK, eL, eM, eN, O, P, Q, R, eO, eP, eQ int32
	var eR, eS, eT, S, eU, eV, eW int32
	var T, bN int64
	_ = cf
	f = 0
	bO = m.G1
	if bO == 2 {
		goto g
	}
	aB = f
	aC = f
	aD = f
	aE = f
h:
	bX = m.G1
	if bX == 2 {
		goto i
	}
	h = f
j:
	b4 = m.G1
	if b4 == 0 {
		goto k
	}
	U = aB
	t = aC
	i = aE
	aH = f
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	ag = U
	ah = t
	z = aD
n:
	ct = m.G1
	bk = 0
	if base.B2i32(ct == bk)|base.B2i32(h == bk) != 0 {
		goto o
	}
p:
	cY = m.G1
	if cY == 0 {
		goto q
	}
	B = ag
	al = ah
	am = z
r:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	du = m.G1
	if du == 0 {
		goto u
	}
	aq = B
	D = al
	E = am
v:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	d0 = m.G1
	if d0 == 0 {
		goto y
	}
	bE = aq
	au = D
	bF = E
z:
	d1 = m.G1
	if d1 == 0 {
		goto A
	}
B:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	eN = m.G1
	if eN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aB = bT
	aC = bW
	aD = bU
	aE = bV
	goto h
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = R
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	m.StepsLeft = b
	return 0
i:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	h = b3
	goto j
k:
	b5 = m.G0
	aF = b5 - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = aG & 1572864
	t = 0
	i = aF
	aH = aG
	goto l
m:
	if U != 0 {
		o = t
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
		o = t
		goto f
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c+86))))
	if j&32 != 0 {
		goto F
	}
	u = 104
G:
	V = j & 128
	if V == 0 {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+80)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	g = aK
	aL = u + 44
	W = b8
I:
	T = *(*int64)(unsafe.Add(a, uint32(c+16)))
	d = base.I32_wrap_i64(T)
	if d&1 == 0 {
		goto J
	}
	X = base.I32_wrap_i64(int64(uint64(T) >> 56))
K:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(c+84))))
	if ca < 0 {
		goto L
	}
	aS = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if k == aS {
		v = aS
		goto c
	}
	if V == 0 {
		goto M
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g+24)))
	e = cd
N:
	ce = base.I32_div_s(e+8, int32(9))
	cf = base.B2i32(e < 54)
	if e < 54 {
		goto O
	}
	l = 6
P:
	if 536870912 <= uint32(l) {
		goto Q
	}
	cg = base.I32_div_s(e+457, int32(512))
	if e < 54 {
		goto R
	}
	aa = cg
S:
	bN = base.I64_extend_i32_u(aa) * 80
	if base.I32_wrap_i64(int64(uint64(bN)>>32)) != 0 {
		B = aa
		al = k
		am = l
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = 3
	ab = (ch + ci<<(uint(aT)%32) + 15) & -8
	aU = base.I32_wrap_i64(bN) + l<<(uint(aT)%32)
	ac = ab + aU
	if uint32(ac) < uint32(ab) {
		aq = ac
		D = ab
		E = aU
		goto v
	}
	v = ac
c:
	if j&64 != 0 {
		goto T
	}
	aV = 0
U:
	aW = 0
	if aW < X {
		goto V
	}
	aX = aW
W:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aZ = base.I32_wrap_i64(T & 1)
	if aZ == 0 {
		goto X
	}
	w = base.I32_wrap_i64(int64(uint64(T)>>48)) & 255
	n = int32(uint32(d)>>1) & 127
d:
	a2 = aL + (W+aV+aX)<<2 + v + (w+aY-n)<<2
	a3 = aY + 3
	if 20 <= uint32(a3) {
		goto Y
	}
	x = a2
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if a5 != 0 {
		goto aa
	}
	a6 = x
ab:
	if aZ != 0 {
		goto ac
	}
	a7 = 24
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cn&48 != 0 {
		goto ad
	}
	a8 = a7
ae:
	if d == -24 {
		goto af
	}
	a9 = a8
ag:
	ba = a9
ah:
	if V == 0 {
		goto ai
	}
	co = *(*int32)(unsafe.Add(a, uint32(g+36)))
	cp = *(*int32)(unsafe.Add(a, uint32(g+28)))
	cq = *(*int32)(unsafe.Add(a, uint32(g+32)))
	cr = *(*int32)(unsafe.Add(a, uint32(g+40)))
	bc = co<<2 + (cp+cq)<<3
	bd = cr
aj:
	o = bd<<3 + (bc + (ba + a6))
f:
	if aH&1048576 == 0 {
		y = o
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if be == 0 {
		y = o
		goto e
	}
	bf = o + 120
	bg = *(*int32)(unsafe.Add(a, uint32(be+40)))
	if bg == 0 {
		y = bf
		goto e
	}
	af = bg
	bh = bf
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af+8)))
	bi = bh + cs + 12
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if bj != 0 {
		af = bj
		bh = bi
		goto ak
	}
	y = bi
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
Q:
	ag = e
	ah = k
	z = l
	goto n
F:
	u = 112
	goto G
H:
	aI = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if aI != 0 {
		goto al
	}
	aJ = u
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	g = aI
	aL = aJ
	W = b7 & 8191
	goto I
al:
	aJ = u + 24
	goto am
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	X = b9
	goto K
L:
	aM = 0
	if j&30 != 0 {
		v = aM
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+60)))
	aN = 0
	Y = aM
	Z = aN
	aO = aN
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(Y+cb))))
	aQ = int32(int64(aP&127<<(uint(Z)%32)) | int64(aO))
	aR = Y + 1
	if aP < 0 {
		Y = aR
		Z = Z + 7
		aO = aQ
		goto an
	}
	v = aR + aQ
	goto c
M:
	cc = *(*int32)(unsafe.Add(a, uint32(c+88)))
	e = cc & 8191
	goto N
O:
	l = ce
	goto P
R:
	aa = 0
	goto S
T:
	aV = int32(uint32(W+31) >> 5)
	goto U
V:
	aX = X + 1
	goto W
ao:
	a1 = 0
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cj&48 == a1 {
		w = a0
		n = a1
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+24)))
	cl = *(*int32)(unsafe.Add(a, uint32(d+28)))
	w = ck
	n = cl
	goto d
X:
	a0 = 0
	if d != -24 {
		goto ao
	}
	w = a0
	n = 0
	goto d
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if cm != 0 {
		goto ap
	}
	a4 = 0
aq:
	x = a4 + a2
	goto Z
ap:
	a4 = int32(uint32(a3) >> 2)
	goto aq
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 89478486 <= ad {
		bE = x
		au = ad
		bF = n
		goto z
	}
	a6 = ad*24 + x + 4
	goto ab
ac:
	ba = 0
	goto ah
ad:
	a8 = 40
	goto ae
af:
	a9 = a7
	goto ag
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(c+88)))
	bb = 127
	bc = (int32(uint32(ae)>>13)&bb+int32(uint32(j)>>8)&bb)<<3 + int32(uint32(ae)>>18)&28
	bd = int32(uint32(ae) >> 23)
	goto aj
o:
	bl = 0
	cu = m.G1
	if cu == 2 {
		goto ar
	}
	ai = z
	bn = bl
as:
	cB = m.G1
	if cB == 2 {
		goto at
	}
	bo = bl
au:
	cI = m.G1
	if cI == 0 {
		goto av
	}
	aj = ai
	ak = bn
aw:
	cL = m.G1
	bp = 0
	if base.B2i32(cL == bp)|base.B2i32(bo == bp) != 0 {
		goto ax
	}
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 1 {
		O = ag
		P = ah
		Q = z
		R = 0
		goto a
	}
	goto p
ar:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(bm)))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ai = cz
	bn = cA
	goto as
aB:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ak
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto aA
at:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bo = cH
	goto au
av:
	cJ = m.G0
	A = cJ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 8
	cK = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = cK
	ak = A
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4979(m, aj, 25349411, ak)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	br = 0
	c0 = m.G1
	if c0 == 2 {
		goto aC
	}
	an = B
	bt = br
aD:
	c7 = m.G1
	if c7 == 2 {
		goto aE
	}
	bu = br
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	ao = an
	ap = bt
aH:
	dh = m.G1
	bv = 0
	if base.B2i32(dh == bv)|base.B2i32(bu == bv) != 0 {
		goto aI
	}
aJ:
	dj = m.G1
	if dj == 0 {
		goto aK
	}
aL:
	bx = 1
	dt = m.G1
	if dt == bx {
		O = B
		P = al
		Q = am
		R = bx
		goto a
	}
	goto t
aC:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	an = c5
	bt = c6
	goto aD
aM:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ap
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	goto aL
aE:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bu = dd
	goto aF
aG:
	df = m.G0
	C = df - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 80
	dg = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = dg
	ap = C
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4979(m, ao, 25349411, ap)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	by = 0
	dw = m.G1
	if dw == 2 {
		goto aN
	}
	ar = D
	bA = by
aO:
	dD = m.G1
	if dD == 2 {
		goto aP
	}
	bB = by
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	as = ar
	at = bA
aS:
	dN = m.G1
	bC = 0
	if base.B2i32(dN == bC)|base.B2i32(bB == bC) != 0 {
		goto aT
	}
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
aW:
	dZ = m.G1
	if dZ == 1 {
		O = aq
		P = D
		Q = E
		R = 2
		goto a
	}
	goto x
aN:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bz)))
	dC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ar = dB
	bA = dC
	goto aO
aX:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = as
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = at
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto aW
aP:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bB = dJ
	goto aQ
aR:
	dL = m.G0
	F = dL - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	dM = *(*int32)(unsafe.Add(a, _consts[4]))
	as = dM
	at = F
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4979(m, as, 25349367, at)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	goto B
C:
	av = 0
	d3 = m.G1
	if d3 == 2 {
		goto aY
	}
	G = 25296795
	ax = i
	bG = av
aZ:
	eb = m.G1
	if eb == 2 {
		goto a0
	}
	p = av
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
	bI = av
	ay = bG
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	q = ax
a5:
	en = m.G1
	bJ = 0
	if base.B2i32(en == bJ)|base.B2i32(p == bJ) != 0 {
		goto a6
	}
	bL = G
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	H = bL
	r = q
a9:
	er = m.G1
	if er == 0 {
		goto ba
	}
bb:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(p == 1) != 0 {
		goto bc
	}
	I = r
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
	J = H
bf:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(p == 2) != 0 {
		goto bg
	}
	az = J
bh:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(p == 3) != 0 {
		goto bi
	}
bj:
	eC = m.G1
	if eC == 0 {
		goto bk
	}
bl:
	eM = m.G1
	if eM == 1 {
		O = bE
		P = au
		Q = bF
		R = 3
		goto a
	}
	goto D
aY:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	G = d8
	ax = d9
	bG = ea
	goto aZ
b:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = N
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = K
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 12
	goto bl
a0:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	p = eh
	goto a1
a2:
	ej = m.G0
	bH = ej - 16
	m.G0 = bH
	m.StepsLeft = b - 1
	ek = Fn10104(m)
	a = m.M
	b = m.StepsLeft
	bI = ek
	ay = bH
	goto a3
a4:
	if bI != 0 {
		H = G
		r = ax
		goto a9
	}
	em = *(*int32)(unsafe.Add(a, _consts[57]))
	q = em
	goto a5
a6:
	bK = 1
	m.StepsLeft = b - 1
	eo = Fn12575(m, 25398073, 34, bK, q)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bK {
		K = G
		L = q
		N = 0
		goto b
	}
	bL = eo
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn11370(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = r
	goto bb
bc:
	m.StepsLeft = b - 1
	et = Fn9304(m, H, r)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eu = m.G1
	if eu == bM {
		K = H
		L = r
		N = bM
		goto b
	}
	I = et
	goto bd
be:
	ew = *(*int32)(unsafe.Add(a, _consts[58]))
	J = ew
	goto bf
bg:
	m.StepsLeft = b - 1
	ey = Fn4983(m, J, I)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		K = J
		L = I
		N = 2
		goto b
	}
	az = ey
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5176(m, az)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		K = az
		L = I
		N = 3
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7137(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, g, cc, cd, ce, a9, cf, ba, bb int32
	var cg, ch, ci, bc, bd, be, bf, bg, bh, eV, eW, eX, eY, eZ, e0, e1 int32
	var P, e2, e3, cj, bi, e4, e5, c, e6, af, e7, ag, e8, ck, ah, e9 int32
	var bj, B, cl, cm, cn, co, bk, cp, cq, cr, bl, cs, ct, fa, Q, s int32
	var C, cu, t, cv, ai, cw, cx, bm, bn, cy, aj, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, bo, fb, cO, fc, cP, fd int32
	var cQ, R, bp, cR, bq, ak, al, am, cS, cT, cU, cV, cW, br, bs, bt int32
	var bu, an, cX, cY, cZ, bv, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, bw, D, ao, v, bx, de, fe, S, ff, df, fg, dg int32
	var fh, dh, by, di, E, T, ap, dj, fi, dk, fj, dl, fk, dm, bz, dn int32
	var do, dp, dq, dr, aq, U, ar, w, u, as, V, fl, ds, fm, fn, bA int32
	var fo, bB, fp, F, fq, dt, du, G, dv, W, dw, H, I, X, Y, Z int32
	var dx, dy, dz, dA, x, J, fr, bC, fs, ft, dB, dC, dD, p, y, at int32
	var K, fu, dE, dF, fv, dG, dH, dI, dJ, fw, q, au, bD, fx, bE, aa int32
	var dK, fy, av, fz, bF, fA, fB, fC, fD, fE, bG, fF, fG, fH, aw, dL int32
	var dM, fI, fJ, fK, fL, fM, fN, fO, dN, fP, dO, ax, z, fQ, dP, bH int32
	var bI, bJ, fR, dQ, fS, fT, ay, fU, fV, dR, dS, dT, fW, dU, fX, dV int32
	var fY, fZ, f0, f1, f2, f3, bK, f4, f5, f6, dW, dX, f7, dY, f8, f9 int32
	var dZ, az, i, bL, L, ga, aA, gb, d0, d1, bM, N, bN, ab, d2, bO int32
	var d3, d4, aB, aC, d5, d6, gc, d7, A, aD, gd, d8, d9, ge, aE, aF int32
	var gf, gg, gh, aG, gi, bP, gj, gk, gl, gm, gn, bQ, gp, gq, gr, k int32
	var ea, eb, gs, gt, gu, gv, gw, gx, gy, bR, gz, gA, ec, ed, gB, gC int32
	var gD, bS, ac, gE, gF, gG, bT, gH, bU, gI, aH, gJ, ee, gK, gL, aI int32
	var gM, gN, ef, bV, gO, gP, eg, gQ, gR, gS, eh, ei, gT, gU, gV, gW int32
	var gX, gY, bW, gZ, g0, g1, ej, g2, bX, g3, aJ, g4, g5, ad, g6, g7 int32
	var g8, O, g9, ek, el, ha, em, en, eo, ep, eq, bY, er, ae, hb, r int32
	var aK, bZ, es, aL, et, b0, b1, aM, b2, b3, b4, aN, eu, aO, aP, hc int32
	var ev, ew, hd, aQ, b5, b6, b7, b8, aR, b9, ca, cb, aS, ex, aT, aU int32
	var ey, l, j, n, o, he, h, hf, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, hg, hh, hi, hj, hk, hl, f, hm, hn, ho int32
	_, _ = fe, gP
	d = 0
	ez = m.G1
	if ez == 2 {
		goto z
	}
	g = l0
	cc = d
	cd = d
	ce = d
	a9 = d
	cf = d
	ba = d
	bb = d
	cg = d
	ch = d
	ci = d
	bc = d
	bd = d
	be = d
	bf = d
	bg = d
	bh = d
A:
	eV = m.G1
	if eV == 2 {
		goto B
	}
	P = d
C:
	e2 = m.G1
	if e2 == 0 {
		goto D
	}
	aq = cc
	U = cd
	ar = ce
	w = cf
	u = cg
	as = ch
	V = ci
E:
	fl = m.G1
	ds = 0
	if base.B2i32(fl == ds)|base.B2i32(P == ds) != 0 {
		goto F
	}
	bA = aq
G:
	fo = m.G1
	if fo != 0 {
		goto H
	}
	bB = base.B2i32(bA == 0)
I:
	fp = m.G1
	if fp == 0 {
		goto J
	}
	du = bB
	G = ba
	dv = bb
	W = as
	dw = bc
	H = bd
	I = be
	X = bf
	Y = bg
	Z = bh
K:
	dx = du
	dy = U
	dz = ar
	dA = a9
	x = dv
	J = dw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = m.G1
	if fr == 0 {
		goto M
	}
	p = dx
	y = dy
	at = dz
	K = dA
N:
	fu = m.G1
	if fu == 0 {
		goto O
	}
	q = p
	au = y
	bD = at
P:
	fx = m.G1
	if fx == 0 {
		goto Q
	}
	av = q
R:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(P == 1) != 0 {
		goto S
	}
	dY = au
T:
	f8 = m.G1
	if f8 == 0 {
		goto U
	}
	dZ = av
V:
	az = dZ
	i = dY
	bL = bD
	L = K
j:
	ga = m.G1
	if ga == 0 {
		goto W
	}
	A = az
	aD = bL
X:
	gd = m.G1
	if gd == 0 {
		goto Y
	}
	aE = aD
	aF = L
Z:
	gf = m.G1
	if gf == 0 {
		goto aa
	}
	aG = aE
ab:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(P == 2) != 0 {
		goto ac
	}
	bX = aG
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
af:
	aJ = bX
ag:
	g4 = m.G1
	if g4 == 0 {
		goto ah
	}
	ad = aF
ai:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(P == 3) != 0 {
		goto aj
	}
	O = A
ak:
	g9 = m.G1
	if g9 == 0 {
		goto al
	}
	en = O
	eo = i
	ep = aJ
am:
	eq = en
	bY = eo
	er = ep
	ae = ad
an:
	hb = m.G1
	if hb == 0 {
		goto ao
	}
	l = eq
	j = bY
	n = er
	o = ae
b:
	he = m.G1
	if he == 0 {
		goto ap
	}
	h = j
a:
	hf = m.G1
	if hf == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 68
	eD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = eE
	cc = eU
	cd = eF
	ce = eG
	a9 = eH
	cf = eI
	ba = eK
	bb = eM
	cg = eL
	ch = eJ
	ci = eN
	bc = eO
	bd = eP
	be = eQ
	bf = eR
	bg = eS
	bh = eT
	goto A
c:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = a8
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = a7
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 68
	m.StepsLeft = b
	return 0
B:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	P = e1
	goto C
D:
	e3 = m.G0
	cj = 16
	bi = e3 - cj
	m.G0 = bi
	e4 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	e5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c = *(*int32)(unsafe.Add(a, uint32(g+cj)))
	if c&3 == 0 {
		B = c
		goto d
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e6 == 0 {
		goto ar
	}
	af = c + 1
	if af&3 == 0 {
		B = af
		goto d
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if e7 == 0 {
		Q = af
		goto e
	}
	ag = c + 2
	if ag&3 == 0 {
		B = ag
		goto d
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if e8 == 0 {
		Q = ag
		goto e
	}
	ck = 3
	ah = c + ck
	if ah&ck == 0 {
		B = ah
		goto d
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if e9 == 0 {
		Q = ah
		goto e
	}
	bj = c + 4
	if bj&3 != 0 {
		Q = bj
		goto e
	}
	B = bj
d:
	cl = B - 5
	cm = B - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 4
	co = cl + cn
	bk = cm + cn
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	cq = -2139062144
	if (16843008-cp|cp)&cq == cq {
		cl = co
		cm = bk
		goto as
	}
	cr = co
	bl = bk
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 1
	ct = cr + cs
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if fa != 0 {
		cr = ct
		bl = bl + cs
		goto at
	}
	Q = ct
e:
	s = Q - c
au:
	C = -22609762
	cu = 0
	if uint32(s) < 4 {
		goto av
	}
	t = c & 3
	switch t - 1 {
	case 0:
		goto aw
	case 1:
		cO = cu
		goto k
	case 2:
		cP = cu
		goto l
	default:
	}
	cv = 4
	ai = s - cv
	if ai&cv != 0 {
		goto ax
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = int32(uint32(cw*-862048943)>>15) | cw*1520566272 ^ C
	bm = c + 4
	bn = int32(uint32(cx*461845907)>>21) | cx*967612416
	cy = ai
ay:
	if uint32(ai) < 4 {
		E = bm
		T = bn
		ap = ai
		goto f
	}
	aj = bm
	cz = bn
	cA = cy
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	cC = -862048943
	cD = 15
	cE = 1520566272
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	cG = int32(uint32(cF*cC)>>(uint(cD)%32)) | cF*cE ^ cz
	cH = 461845907
	cI = 21
	cJ = 967612416
	cK = int32(uint32(cB*cC)>>(uint(cD)%32)) | cB*cE ^ (int32(uint32(cG*cH)>>(uint(cI)%32)) | cG*cJ)
	cL = int32(uint32(cK*cH)>>(uint(cI)%32)) | cK*cJ
	cM = 8
	cN = aj + cM
	bo = cA - cM
	if 3 < uint32(bo) {
		aj = cN
		cz = cL
		cA = bo
		goto az
	}
	E = cN
	T = cL
	ap = bo
f:
	dj = 0
	switch ap - 1 {
	case 0:
		dl = dj
		goto m
	case 1:
		dk = dj
		goto n
	case 2:
		goto aA
	default:
		dn = T
	}
aB:
	do = s ^ dn
	dp = 16
	dq = (int32(uint32(do)>>(uint(dp)%32)) ^ do) * -2048144789
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477387
	aq = e5
	U = 0
	ar = bi + 12
	w = bi
	u = e4
	as = int32(uint32(dr)>>(uint(dp)%32)) ^ dr
	V = c
	goto E
ar:
	s = 0
	goto au
o:
	dn = (dm ^ bz - base.I32_rotl(bz, int32(7))) * 461845907
	goto aB
av:
	E = c
	T = C
	ap = s
	goto f
l:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cQ = 3
	R = t << (uint(cQ) % 32)
	bp = (cP | fd) << (uint(R) % 32)
	cR = 4
	bq = cR - t
	ak = bq << (uint(cQ) % 32)
	al = c + bq
	am = s - bq
	if uint32(am) < uint32(cR) {
		D = al
		ao = C
		v = am
		bx = bp
		goto p
	}
	cS = s + t
	if cS&4 == 0 {
		goto aC
	}
	br = al
	bs = C
	bt = am
	bu = bp
aD:
	if cS&-4 == 8 {
		D = br
		ao = bs
		v = bt
		bx = bu
		goto p
	}
	an = br
	cX = bs
	cY = bt
	cZ = bu
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(an+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	c1 = int32(int64(bv<<(uint(ak)%32)) | int64(int32(uint32(c0)>>(uint(R)%32))))
	c2 = -862048943
	c3 = 15
	c4 = 1520566272
	c5 = int32(int64(int32(uint32(cZ)>>(uint(R)%32))) | int64(c0<<(uint(ak)%32)))
	c6 = int32(uint32(c5*c2)>>(uint(c3)%32)) | c5*c4 ^ cX
	c7 = 461845907
	c8 = 21
	c9 = 967612416
	da = int32(uint32(c1*c2)>>(uint(c3)%32)) | c1*c4 ^ (int32(uint32(c6*c7)>>(uint(c8)%32)) | c6*c9)
	db = int32(uint32(da*c7)>>(uint(c8)%32)) | da*c9
	dc = 8
	dd = an + dc
	bw = cY - dc
	if 3 < uint32(bw) {
		an = dd
		cX = db
		cY = bw
		cZ = bv
		goto aE
	}
	D = dd
	ao = db
	v = bw
	bx = bv
p:
	de = 0
	fe = base.B2i32(uint32(v) < uint32(t))
	if uint32(v) < uint32(t) {
		goto aF
	}
	S = t
aG:
	switch S - 1 {
	case 0:
		dg = de
		goto q
	case 1:
		df = de
		goto r
	case 2:
		goto aH
	default:
		dh = S
	}
aI:
	by = int32(int64(dh<<(uint(ak)%32)) | int64(int32(uint32(bx)>>(uint(R)%32))))
	if uint32(v) < uint32(t) {
		dm = ao
		bz = by
		goto o
	}
	di = by*1520566272 | int32(uint32(by*-862048943)>>15) ^ ao
	E = D + S
	T = int32(uint32(di*461845907)>>21) | di*967612416
	ap = v - S
	goto f
k:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cP = fc<<8 | cO
	goto l
aw:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cO = fb << 16
	goto k
ax:
	bm = c
	bn = C
	cy = s
	goto ay
aC:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	cU = int32(int64(int32(uint32(bp)>>(uint(R)%32))) | int64(cT<<(uint(ak)%32)))
	cV = int32(uint32(cU*-862048943)>>15) | cU*1520566272 ^ C
	cW = 4
	br = al + cW
	bs = int32(uint32(cV*461845907)>>21) | cV*967612416
	bt = am - cW
	bu = cT
	goto aD
aF:
	S = v
	goto aG
q:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	dh = dg | fh
	goto aI
r:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	dg = fg<<8 | df
	goto q
aH:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	df = ff << 16
	goto r
m:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dm = T
	bz = dl | fk
	goto o
n:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	dl = fj<<8 | dk
	goto m
aA:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dk = fi << 16
	goto n
F:
	m.StepsLeft = b - 1
	fm = Fn9322(m, aq, as, ar)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		aV = aq
		aW = U
		aX = ar
		aY = a9
		aZ = ba
		a0 = bb
		a1 = as
		a2 = bc
		a3 = bd
		a4 = be
		a5 = bf
		a6 = bg
		a7 = bh
		a8 = 0
		goto c
	}
	bA = fm
	goto G
H:
	bB = bA
	goto I
J:
	if bB != 0 {
		h = U
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fq = base.B2i32(F == 2)
	if F == 2 {
		h = U
		goto a
	}
	dt = 1
	du = fq
	G = F
	dv = 0
	W = F >> (uint(dt) % 32)
	dw = F + 8
	H = g + 40
	I = g + 36
	X = F & dt
	Y = g + 32
	Z = g + 28
	goto K
M:
	if X != 0 {
		goto aJ
	}
	bC = 0
	if G == bC {
		h = bC
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(fs) <= uint32(x) {
		h = bC
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	dB = ft
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	p = dB
	y = dC
	at = dD
	K = dD & 8192
	goto N
aJ:
	if x == 0 {
		dB = W
		goto aK
	}
	h = 0
	goto a
O:
	if K == 0 {
		goto aL
	}
	dG = base.B2i32(int32(uint32(at)>>15)&127 <= p)
	if int32(uint32(at)>>15)&127 <= p {
		l = p
		j = y
		n = dG
		o = K
		goto b
	}
	dH = dG
	dI = y + 12
aM:
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+p<<2)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dJ
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	q = dJ
	au = base.B2i32(fw != 1)
	bD = dH
	goto P
aL:
	dE = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dF = base.B2i32(dE <= p)
	if dE <= p {
		l = p
		j = y
		n = dF
		o = K
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(y+20)))
	dH = dF
	dI = fv
	goto aM
Q:
	if au != 0 {
		av = w + 8
		goto R
	}
	bE = -1
	if q == 0 {
		h = bE
		goto a
	}
	if q&3 != 0 {
		h = bE
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	dK = base.B2i32(aa&31 != 5)
	if aa&31 != 5 {
		h = bE
		goto a
	}
	if aa&8192 != 0 {
		fy = *(*int32)(unsafe.Add(a, uint32(q+16)))
		az = q
		i = fy
		bL = aa
		L = dK
		goto j
	}
	az = q
	i = q + 16
	bL = aa
	L = dK
	goto j
S:
	bF = 0
	fA = m.G1
	if fA == 2 {
		goto aN
	}
	aw = av
	dL = bF
	dM = bF
aO:
	fI = m.G1
	if fI == 2 {
		goto aP
	}
	dN = bF
aQ:
	fP = m.G1
	if fP == 0 {
		goto aR
	}
	ax = dL
	z = dM
aS:
	fQ = m.G1
	if fQ == 0 {
		goto aT
	}
	bJ = ax
aU:
	fR = m.G1
	dQ = 0
	if base.B2i32(fR == dQ)|base.B2i32(dN == dQ) != 0 {
		goto aV
	}
	ay = z
aW:
	fU = m.G1
	if fU == 0 {
		goto aX
	}
	dR = bJ
aY:
	dS = dR
	dT = ay
aZ:
	fW = m.G1
	if fW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dX = 1
	f7 = m.G1
	if f7 == dX {
		aV = av
		aW = au
		aX = bD
		aY = K
		aZ = G
		a0 = x
		a1 = W
		a2 = J
		a3 = H
		a4 = I
		a5 = X
		a6 = Y
		a7 = Z
		a8 = dX
		goto c
	}
	dY = dW
	goto T
aN:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bG)))
	fG = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aw = fF
	dL = fH
	dM = fG
	goto aO
a1:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bJ
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	dW = 0
	goto s
aP:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	dN = fO
	goto aQ
aR:
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = base.B2i32(dO == 0)
	z = dO
	goto aS
aT:
	if ax != 0 {
		bI = ax
		goto t
	}
	dP = z & 3
	if dP != 0 {
		bI = dP
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if bH&31 == 5 {
		dS = bH
		dT = z
		goto aZ
	}
	bI = bH
t:
	bJ = bI
	goto aU
aV:
	m.StepsLeft = b - 1
	fS = Fn7561(m, z, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto a1
	}
	ay = fS
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay
	fV = *(*int32)(unsafe.Add(a, uint32(ay)))
	dR = fV
	goto aY
a0:
	dU = dT + 16
	if dS&8192 != 0 {
		goto a2
	}
	dV = dU
a3:
	dW = dV
	goto s
a2:
	fX = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = fX
	goto a3
U:
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dZ = f9
	goto V
W:
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	gb = base.B2i32(aA < u)
	if aA < u {
		l = aA
		j = i
		n = gb
		o = L
		goto b
	}
	if u == 0 {
		goto a4
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d0 == 0 {
		goto a5
	}
	d1 = 1
	bM = i + d1
	N = V
	bN = u - d1
	ab = d0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ab != d2 {
		aB = N
		aC = ab
		goto g
	}
	if d2 == 0 {
		aB = N
		aC = ab
		goto g
	}
	if bN == 0 {
		aB = N
		aC = ab
		goto g
	}
	bO = 1
	d3 = N + bO
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if d4 != 0 {
		bM = bM + bO
		N = d3
		bN = bN - bO
		ab = d4
		goto a6
	}
	aB = d3
	aC = 0
g:
	d5 = aB
	d6 = aC
a7:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	d7 = d6 - gc
a8:
	A = aA
	aD = base.B2i32(d7 == 0)
	goto X
a4:
	d7 = 0
	goto a8
a5:
	d5 = V
	d6 = 0
	goto a7
Y:
	if aD != 0 {
		eq = A
		bY = i
		er = aD
		ae = L
		goto an
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d8 != 0 {
		l = A
		j = i
		n = d8
		o = L
		goto b
	}
	d9 = g + 12
	ge = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ge
	aF = d9
	goto Z
aa:
	if aE != 0 {
		aJ = aE
		goto ag
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if gg == 0 {
		gh = *(*int32)(unsafe.Add(a, uint32(g)))
		aG = gh
		goto ab
	}
	h = -1
	goto a
ac:
	bP = 0
	gj = m.G1
	if gj == 2 {
		goto a9
	}
	k = aG
	ea = bP
	eb = bP
ba:
	gs = m.G1
	if gs == 2 {
		goto bb
	}
	bR = bP
bc:
	gz = m.G1
	if gz == 0 {
		goto bd
	}
	bS = ea
	ac = eb
be:
	gE = m.G1
	if gE == 0 {
		goto bf
	}
	bT = bS
bg:
	gH = m.G1
	if gH == 0 {
		goto bh
	}
	aH = bT
bi:
	gJ = m.G1
	ee = 0
	if base.B2i32(gJ == ee)|base.B2i32(bR == ee) != 0 {
		goto bj
	}
bk:
	gL = m.G1
	if gL == 0 {
		goto bl
	}
	ef = aH
bm:
	bV = ef
u:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bR == 1) != 0 {
		goto bn
	}
v:
	gR = m.G1
	if gR == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g2 = m.G1
	if g2 == 1 {
		aV = A
		aW = i
		aX = aG
		aY = aF
		aZ = G
		a0 = x
		a1 = W
		a2 = J
		a3 = H
		a4 = I
		a5 = X
		a6 = Y
		a7 = Z
		a8 = 2
		goto c
	}
	bX = ej
	goto ad
a9:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gq = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	k = gp
	ea = gq
	eb = gr
	goto ba
x:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = ei
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = k
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = ac
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 12
	ej = 0
	goto w
bb:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bR = gy
	goto bc
bd:
	gA = m.G0
	ec = 16
	ed = gA - ec
	m.G0 = ed
	gB = *(*int32)(unsafe.Add(a, uint32(k+ec)))
	gC = *(*int32)(unsafe.Add(a, uint32(k+12)))
	m.StepsLeft = b - 1
	gD = Fn3905(m, gB, gC)
	a = m.M
	b = m.StepsLeft
	bS = base.B2i32(gD&-3 == 0)
	ac = ed
	goto be
bf:
	if bS == 0 {
		goto bp
	}
bq:
	gG = *(*int32)(unsafe.Add(a, _consts[45]))
	bT = base.B2i32(gG == 0)
	goto bg
bp:
	gF = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if gF == 0 {
		goto v
	}
	goto bq
bh:
	if bT != 0 {
		aH = ac + 12
		goto bi
	}
	bU = k + 56
	gI = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = gI + 1
	bV = bU
	goto u
bj:
	m.StepsLeft = b - 1
	Fn11374(m, aH)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		eh = aH
		ei = 0
		goto x
	}
	goto bk
bl:
	aI = k + 56
	gM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = gM + 1
	gN = *(*int32)(unsafe.Add(a, _consts[45]))
	if gN != 0 {
		bV = aI
		goto u
	}
	m.StepsLeft = b - 1
	Fn11378(m, ac+12)
	a = m.M
	b = m.StepsLeft
	ef = aI
	goto bm
bn:
	m.StepsLeft = b - 1
	gP = Fn5194(m, 3433, k, 3434, k)
	a = m.M
	b = m.StepsLeft
	eg = 1
	gQ = m.G1
	if gQ == eg {
		eh = bV
		ei = eg
		goto x
	}
	goto v
bo:
	gS = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.G0 = ac + 16
	ej = gS
	goto w
ae:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX
	goto af
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ad = g5
	goto ai
aj:
	m.StepsLeft = b - 1
	g7 = Fn7182(m, i, A, V, u, ad, aJ)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		aV = A
		aW = i
		aX = aJ
		aY = ad
		aZ = G
		a0 = x
		a1 = W
		a2 = J
		a3 = H
		a4 = I
		a5 = X
		a6 = Y
		a7 = Z
		a8 = 3
		goto c
	}
	O = g7
	goto ak
al:
	ek = base.B2i32(O == 0)
	if O == 0 {
		l = O
		j = i
		n = ek
		o = ad
		goto b
	}
	el = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	ha = *(*int32)(unsafe.Add(a, uint32(O+12)))
	em = i + ha
	en = em
	eo = em + el
	ep = ek
	goto am
ao:
	r = bY + u
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bZ = base.B2i32(aK == 46)
	if bZ == 0 {
		goto br
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aL != 0 {
		goto bs
	}
bt:
	b0 = 115
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aM == 0 {
		aO = b1
		aP = aM
		goto h
	}
	if b1 != aM {
		aO = b1
		aP = aM
		goto h
	}
	b2 = r + 1
	b3 = 25225925
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if aN == 0 {
		aO = b4
		aP = aN
		goto h
	}
	eu = 1
	if b4 == aN {
		b2 = b2 + eu
		b3 = b3 + eu
		goto bu
	}
	aO = b4
	aP = aN
h:
	if aP-aO == 0 {
		h = b0
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ev = base.B2i32(hc != 111)
	if ev == 0 {
		goto bv
	}
	aQ = ev
bw:
	if aL != 0 {
		b6 = b0
		b7 = aQ
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if b5 != 0 {
		l = r
		j = b5
		n = aL
		o = aQ
		goto b
	}
	b6 = b5
	b7 = aQ
y:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aR == 0 {
		aT = b8
		aU = aR
		goto i
	}
	if b8 != aR {
		aT = b8
		aU = aR
		goto i
	}
	b9 = r + 1
	ca = 25299401
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if aS == 0 {
		aT = cb
		aU = aS
		goto i
	}
	ex = 1
	if cb == aS {
		b9 = b9 + ex
		ca = ca + ex
		goto bx
	}
	aT = cb
	aU = aS
i:
	ey = aU - aT
	if ey != 0 {
		l = ey
		j = b6
		n = aL
		o = b7
		goto b
	}
	h = 114
	goto a
br:
	if aK != 0 {
		l = r
		j = aK
		n = bZ
		o = ae
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if es != 0 {
		l = es
		j = aK
		n = bZ
		o = ae
		goto b
	}
	h = 117
	goto a
bs:
	et = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if et != 0 {
		b6 = et
		b7 = ae
		goto y
	}
	goto bt
bv:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	hd = base.B2i32(ew == 0)
	if ew == 0 {
		h = b0
		goto a
	}
	aQ = hd
	goto bw
ap:
	dx = l
	dy = j
	dz = n
	dA = o
	x = x + 1
	J = J + 4
	goto L
aq:
	m.G0 = w + 16
	m.StepsLeft = b
	return h
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dQ, dR, dS, dT, dU, c, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, X, bc, aq, ar, bd, cb int32
	var be, bf, bg, bh, cc, bi, bj, bk, bl, cd, ce, bm, cf, ee, ef, eg int32
	var eh, ei, ej, ek, n, el, cg, as, ch, em, ci, cj, at, au, av, Y int32
	var bn, en, ck, eo, ep, eq, er, es, et, eu, aw, ev, ew, ex, ey, ez int32
	var eA, eB, eC, cl, cm, eD, eE, cn, eF, eG, eH, eI, eJ, eK, co, eL int32
	var eM, eN, eO, eP, cp, eQ, k, eR, bo, cq, cr, cs, o, K, Z, ct int32
	var cu, ax, f, aa, l, g, ab, eS, cv, O, bp, eT, cw, eU, eV, cx int32
	var cy, cz, bq, br, eW, P, eX, eY, eZ, e0, e1, Q, e2, e3, e4, e5 int32
	var e6, e7, i, cA, cB, ay, bs, az, e8, e9, fa, fb, fc, fd, fe, bt int32
	var ff, bu, fg, cC, cD, aA, bv, fh, bw, bx, by, cE, fi, ac, aB, aC int32
	var aD, aE, fj, cF, fk, fl, bz, fm, bA, bB, bC, bD, bE, fn, fo, cG int32
	var fp, cH, aF, fq, cI, cJ, cK, cL, cM, cN, fr, fs, ft, fu, fv, fw int32
	var R, fx, fy, fz, cO, cP, fA, cQ, fB, cR, fC, cS, fD, bF, bG, aG int32
	var aH, fE, fF, fG, cT, fH, v, p, bH, aI, fI, aJ, ad, fJ, bI, fK int32
	var bJ, bK, w, q, bL, fL, bM, fM, fN, fO, fP, fQ, bN, fR, fS, fT int32
	var r, cU, cV, fU, fV, fW, fX, fY, fZ, f0, aK, f1, f2, cW, bO, S int32
	var f3, f4, f5, ae, f6, cX, f7, cY, f8, f9, bP, ga, aL, gb, cZ, gc int32
	var c0, gd, bQ, ge, aM, gf, gg, gh, c1, gi, gj, c2, c3, gk, bR, bS int32
	var bT, gl, gm, gn, gp, gq, gr, bU, gs, gt, gu, c4, gv, s, gw, c5 int32
	var gx, gy, c6, aN, t, gz, c7, gA, c8, gB, gC, gD, gE, c9, da, af int32
	var ag, gF, db, gG, bV, gH, gI, gJ, gK, gL, dc, gM, gN, h, dd, gO int32
	var gP, gQ, gR, gS, gT, gU, bW, gV, de, df, dg, bX, gW, gX, gY, bY int32
	var gZ, dh, g0, g1, aO, g2, g3, di, g4, dj, aP, g5, dk, dl, g6, g7 int32
	var g8, g9, ha, hb, dm, hc, hd, he, dn, hf, do, aQ, hg, aR, hh, hi int32
	var hj, hk, hl, aS, hm, hn, ho, hp, j, dp, dq, ah, hq, hr, hs, ht int32
	var hu, hv, hw, T, hx, hy, dr, ds, aT, bZ, hz, dt, b0, hA, du, hB int32
	var hC, u, hD, aU, hE, aV, dv, dw, ai, b1, hF, hG, dx, hH, aj, hI int32
	var hJ, hK, aW, aX, hL, hM, hN, dy, L, U, V, W, hO, hP, hQ, aY int32
	var hR, hS, hT, dz, hU, ak, al, am, an, ao, hV, hW, hX, hY, hZ, h0 int32
	var aZ, h1, h2, h3, dA, h4, ap, h5, dB, dC, h6, h7, h8, h9, ia, b2 int32
	var ib, ic, id, a0, b3, b4, ie, ig, ih, ii, ij, ik, il, im, dD, dE int32
	var in, io, dF, ip, iq, ir, is, it, iu, iv, b5, iw, ix, iy, dG, iz int32
	var a1, iA, b6, a2, iB, dH, a3, a4, a5, a6, iC, iD, iE, b7, iF, a7 int32
	var a8, a9, N, iG, iH, iI, dI, dJ, ba, iJ, dK, dL, dM, dN, dO, bb int32
	var b8, b9, ca, iK, iL, iM, dP, iN, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, iO, iP, iQ, iR, iS, iT, d, iU, iV, iW int32
	e = 0
	dQ = m.G1
	if dQ == 2 {
		goto w
	}
	X = l0
	bc = l1
	aq = l2
	ar = l3
	bd = l4
	cb = e
	be = e
	bf = e
	bg = e
	bh = e
	cc = e
	bi = e
	bj = e
	bk = e
	bl = e
	cd = e
	ce = e
	bm = e
	cf = e
x:
	ee = m.G1
	if ee == 2 {
		goto y
	}
	n = e
z:
	el = m.G1
	if el == 0 {
		goto A
	}
	at = cb
	au = cc
	av = cd
	Y = ce
	bn = cf
B:
	en = m.G1
	ck = 0
	if base.B2i32(en == ck)|base.B2i32(n == ck) != 0 {
		goto C
	}
	k = bk
D:
	eR = m.G1
	if eR == 0 {
		goto E
	}
	cq = bg
	cr = bi
	cs = bj
	o = bm
F:
	K = X
	Z = bc
	ct = at
	cu = be
	ax = bf
	f = cq
	aa = bh
	l = cr
	g = cs
	ab = bl
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto H
	}
	O = ct
	bp = cu
I:
	eT = m.G1
	if eT == 0 {
		goto J
	}
	bq = O
	br = bp
K:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	cQ = Z
M:
	fB = m.G1
	if fB == 0 {
		goto N
	}
	bF = K
	bG = cQ
	aG = bq
	aH = br
O:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
	cT = bF
Q:
	fH = m.G1
	if fH == 0 {
		goto R
	}
	v = cT
	p = bG
	bH = aG
	aI = aH
j:
	fI = m.G1
	if fI == 0 {
		goto S
	}
	w = bH
	q = aI
	bL = ax
T:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
	s = ab
V:
	gw = m.G1
	if gw == 0 {
		goto W
	}
	aN = bL
	t = aa
X:
	gz = m.G1
	if gz == 0 {
		goto Y
	}
	af = w
	ag = aN
Z:
	gF = m.G1
	if af != 0 {
		goto aa
	}
	db = 1
ab:
	if db != 0 {
		goto ac
	}
	aQ = q
ad:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	ap = af
af:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
	a1 = aQ
ah:
	iA = m.G1
	if iA == 0 {
		goto ai
	}
	a3 = ap
	a4 = a1
	a5 = ag
	a6 = f
aj:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(n == 7) != 0 {
		goto ak
	}
	b7 = a3
al:
	iF = m.G1
	if iF == 0 {
		bb = b7
		b8 = a4
		b9 = a5
		ca = a6
		goto am
	}
	a7 = b7
	a8 = a4
	a9 = a5
	N = a6
d:
	iG = m.G1
	if iG == 0 {
		goto an
	}
	dL = a7
	dM = a8
	dN = a9
	dO = N
ao:
	bb = dL
	b8 = dM
	b9 = dN
	ca = dO
am:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(n == 8) != 0 {
		goto ap
	}
	dP = b8
aq:
	iN = m.G1
	if iN == 0 {
		goto ar
	}
	m.StepsLeft = b
	return
w:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 76
	dU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dV
	bc = ed
	aq = dW
	ar = dX
	bd = dY
	cb = dZ
	be = d0
	bf = d1
	bg = d2
	bh = d3
	cc = d4
	bi = d5
	bj = d6
	bk = d9
	bl = ea
	cd = d7
	ce = d8
	bm = eb
	cf = ec
	goto x
a:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = J
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bn
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 76
	m.StepsLeft = b
	return
y:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	n = ek
	goto z
A:
	cg = *(*int32)(unsafe.Add(a, uint32(X+24)))
	as = *(*int32)(unsafe.Add(a, uint32(X+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	if ch&8192 != 0 {
		goto as
	}
	em = *(*int32)(unsafe.Add(a, uint32(as+12)))
	ci = em
at:
	cj = 12
	at = ci
	au = as
	av = cg
	Y = as + cj
	bn = cg + cj
	goto B
as:
	ci = int32(uint32(ch)>>15) & 127
	goto at
C:
	eo = m.G1
	if eo == 2 {
		goto au
	}
	aw = at
av:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto aw
	}
	cl = 0
ax:
	if base.B2i32(ev == 0)|base.B2i32(cl == 0) != 0 {
		goto ay
	}
	cn = aw
az:
	eF = m.G1
	if eF == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		x = X
		y = bc
		z = at
		A = be
		B = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		J = 0
		goto a
	}
	k = cp
	goto D
au:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aw = eu
	goto av
aB:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = cm
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + co
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aw
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + co
	cp = 0
	goto k
aw:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cl = eC
	goto ax
ay:
	cm = 0
	m.StepsLeft = b - 1
	eD = Fn3907(m, cm, aw)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto aB
	}
	cn = eD
	goto az
aA:
	cp = cn
	goto k
E:
	bo = 0
	cq = bo
	cr = bo
	cs = bo
	o = au + 20
	goto F
H:
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	O = cv
	bp = cv & 8192
	goto I
J:
	if bp == 0 {
		goto aC
	}
	cx = base.B2i32(uint32(g) < uint32(int32(uint32(O)>>15)&127))
	if uint32(g) < uint32(int32(uint32(O)>>15)&127) {
		v = K
		p = Z
		bH = cx
		aI = Y
		goto j
	}
	cy = cx
	cz = Y
aD:
	bq = cy
	br = cz
	goto K
aC:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	eU = base.B2i32(cw <= g)
	if cw <= g {
		cy = O
		cz = eU
		goto aD
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	v = K
	p = Z
	bH = O
	aI = eV
	goto j
L:
	P = 0
	eX = m.G1
	if eX == 2 {
		goto aE
	}
	i = k
	cA = P
	cB = P
	ay = P
	bs = P
	az = P
aF:
	e8 = m.G1
	if e8 == 2 {
		goto aG
	}
	bt = P
aH:
	ff = m.G1
	if ff != 0 {
		goto aI
	}
	bu = base.B2i32(i == 0)
aJ:
	fg = m.G1
	if fg == 0 {
		goto aK
	}
	aA = bu
	bv = cB
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
	ac = aA
	aB = bv
	aC = ay
	aD = bs
	aE = az
aN:
	fj = m.G1
	cF = 0
	if base.B2i32(fj == cF)|base.B2i32(bt == cF) != 0 {
		goto aO
	}
	bz = aB
aP:
	fm = m.G1
	if fm == 0 {
		goto aQ
	}
aR:
	bA = ac
	bB = bz
	bC = aC
	bD = aD
	bE = aE
l:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(bt == 1) != 0 {
		goto aS
	}
	cH = i
aT:
	aF = cH
e:
	fq = m.G1
	if fq == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cP = 1
	fA = m.G1
	if fA == cP {
		x = K
		y = Z
		z = bq
		A = br
		B = ax
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = cP
		goto a
	}
	cQ = cO
	goto M
aE:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 24
	e1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = e2
	cA = e7
	cB = e6
	ay = e3
	bs = e4
	az = e5
	goto aF
n:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cN
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cM
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 24
	cO = 0
	goto m
aG:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bt = fe
	goto aH
aI:
	bu = cA
	goto aJ
aK:
	if bu != 0 {
		aF = i
		goto e
	}
	if i&3 != 0 {
		aF = i
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = cC & 2048
	if cD != 0 {
		aF = i
		goto e
	}
	aA = cC & 16789504
	bv = cD
	goto aL
aM:
	if aA != 0 {
		bA = aA
		bB = bv
		bC = ay
		bD = bs
		bE = az
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bx = i + 16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by <= bw {
		bA = bw
		bB = by
		bC = ay
		bD = bx
		bE = az
		goto l
	}
	cE = i + 20
	fi = *(*int32)(unsafe.Add(a, uint32(cE)))
	ac = bw
	aB = by
	aC = fi
	aD = bx
	aE = cE
	goto aN
aO:
	m.StepsLeft = b - 1
	fk = Fn5738(m, aC, ac, 4, aB)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		cI = ac
		cJ = aB
		cK = aC
		cL = aD
		cM = aE
		cN = 0
		goto n
	}
	bz = fk
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	goto aR
aS:
	m.StepsLeft = b - 1
	fo = Fn7541(m, i)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fp = m.G1
	if fp == cG {
		cI = bA
		cJ = bB
		cK = bC
		cL = bD
		cM = bE
		cN = cG
		goto n
	}
	cH = fo
	goto aT
aU:
	cO = aF
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(K+24))) = k
	cR = K + 16
	fC = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = K + 12
	fD = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	bF = cS
	bG = cR
	aG = fC
	aH = fD
	goto O
P:
	m.StepsLeft = b - 1
	fF = Fn3976(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		x = bF
		y = bG
		z = aG
		A = aH
		B = ax
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = 2
		goto a
	}
	cT = fF
	goto Q
R:
	m.StepsLeft = b
	return
S:
	aJ = 0
	ad = *(*int32)(unsafe.Add(a, uint32(aI+l)))
	fJ = base.B2i32(ad == aJ)
	if ad == aJ {
		bJ = aJ
		bK = fJ
		goto o
	}
	bI = ad & 3
	if bI != 0 {
		bJ = aJ
		bK = bI
		goto o
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ad)))
	bJ = base.B2i32(fK&31 == 5)
	bK = bI
o:
	w = bJ
	q = ad
	bL = bK
	goto T
U:
	bM = 0
	fM = m.G1
	if fM == 2 {
		goto aV
	}
	r = q
	cU = bM
	cV = bM
aW:
	fU = m.G1
	if fU == 2 {
		goto aX
	}
	aK = bM
aY:
	f1 = m.G1
	if f1 == 0 {
		goto aZ
	}
	bO = cU
	S = cV
a0:
	f3 = m.G1
	if f3 == 0 {
		goto a1
	}
	ae = bO
a2:
	f6 = m.G1
	if ae != 0 {
		goto a3
	}
	cX = 1
a4:
	if cX != 0 {
		goto a5
	}
	aL = ae
a6:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aK == 1) != 0 {
		goto a7
	}
	bQ = r
a8:
	ge = m.G1
	if ge == 0 {
		goto a9
	}
	aM = bQ
ba:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(aK == 2) != 0 {
		goto bb
	}
	c1 = aM
bc:
	gi = m.G1
	if gi == 0 {
		goto bd
	}
	c2 = c1
be:
	c3 = c2
bf:
	gk = m.G1
	if gk == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gv = m.G1
	if gv == 1 {
		x = v
		y = p
		z = w
		A = q
		B = bL
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = 3
		goto a
	}
	s = c4
	goto V
aV:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(bN)))
	fS = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	r = fR
	cU = fT
	cV = fS
	goto aW
f:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = bT
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = S
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	c4 = 0
	goto p
aX:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aK = f0
	goto aY
aZ:
	f2 = m.G0
	cW = f2 - 16
	m.G0 = cW
	bO = base.B2i32(r == 0)
	S = cW
	goto a0
a1:
	if bO != 0 {
		goto q
	}
	if r&3 != 0 {
		goto q
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if f4&31 == 5 {
		c3 = r
		goto bf
	}
q:
	f5 = *(*int32)(unsafe.Add(a, _consts[52]))
	ae = f5
	goto a2
a3:
	cX = f6
	goto a4
a5:
	f7 = m.G1
	cY = 0
	if base.B2i32(f7 == cY)|base.B2i32(aK == cY) != 0 {
		goto bh
	}
	bP = ae
bi:
	ga = m.G1
	if ga == 0 {
		goto bj
	}
bk:
	aL = bP
	goto a6
bh:
	m.StepsLeft = b - 1
	f8 = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		bR = r
		bS = ae
		bT = 0
		goto f
	}
	bP = f8
	goto bi
bj:
	*(*int32)(unsafe.Add(a, _consts[52])) = bP
	goto bk
a7:
	cZ = 0
	m.StepsLeft = b - 1
	gc = Fn10953(m, r, aL, cZ, cZ, r)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gd = m.G1
	if gd == c0 {
		bR = r
		bS = aL
		bT = c0
		goto f
	}
	bQ = gc
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bQ
	aM = S + 12
	goto ba
bb:
	m.StepsLeft = b - 1
	gg = Fn9506(m, aM)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		bR = aM
		bS = aL
		bT = 2
		goto f
	}
	c1 = gg
	goto bc
bd:
	gj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c2 = gj
	goto be
bg:
	m.G0 = S + 16
	c4 = c3
	goto p
W:
	c5 = s + 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gx&32 != 0 {
		goto bl
	}
	c6 = c5
bm:
	aN = base.B2i32(w == 0)
	t = c6
	goto X
bl:
	gy = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gy
	goto bm
Y:
	if aN != 0 {
		goto g
	}
	switch p - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		a7 = w
		a8 = q
		a9 = aN
		N = f
		goto d
	default:
	}
g:
	gC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gC != 0 {
		goto r
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if gD == 47 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
r:
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	c9 = 0
	da = (base.B2i32(gE != c9) | w) & 1
	if da == c9 {
		goto bp
	}
bq:
	af = base.B2i32(w == 0)
	ag = da
	goto Z
bn:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gB = base.B2i32(c8 == 47)
	if c8 == 47 {
		a7 = w
		a8 = q
		a9 = gB
		N = f
		goto d
	}
	goto g
bo:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gA = base.B2i32(c7 == 126)
	if c7 == 126 {
		goto g
	}
	a7 = w
	a8 = q
	a9 = gA
	N = f
	goto d
bp:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	goto bq
aa:
	db = gF
	goto ab
ac:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(n == 4) != 0 {
		goto br
	}
	do = q
bs:
	aQ = do
	goto ad
br:
	bV = 0
	gH = m.G1
	if gH == 2 {
		goto bt
	}
	h = q
	dd = bV
bu:
	gO = m.G1
	if gO == 2 {
		goto bv
	}
	bW = bV
bw:
	gV = m.G1
	if gV == 0 {
		goto bx
	}
	dg = bV
	bX = dd
by:
	gW = m.G1
	if gW == 0 {
		goto bz
	}
	bY = bX
bA:
	gZ = m.G1
	dh = 0
	if base.B2i32(gZ == dh)|base.B2i32(bW == dh) != 0 {
		goto bB
	}
	aO = h
bC:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(bW == 1) != 0 {
		goto bD
	}
	dj = aO
bE:
	aP = dj
h:
	g5 = m.G1
	if g5 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hf = m.G1
	if hf == 1 {
		x = v
		y = p
		z = af
		A = q
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 4
		goto a
	}
	do = dn
	goto bs
bt:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 8
	gL = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)))
	gN = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	h = gM
	dd = gN
	goto bu
t:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = dl
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dk
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bY
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	dn = 0
	goto s
bv:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	bW = gU
	goto bw
bx:
	de = h & 3
	if h == 0 {
		goto i
	}
	if de != 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if df&16415 != 16389 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = df & -16411
i:
	dg = base.B2i32(h == 0)
	bX = de
	goto by
bz:
	if dg != 0 {
		aP = h
		goto h
	}
	if bX != 0 {
		aP = h
		goto h
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gX&8 != 0 {
		aP = h
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bY = gY
	goto bA
bB:
	m.StepsLeft = b - 1
	g0 = Fn9415(m, h, bY)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		dk = h
		dl = 0
		goto t
	}
	aO = g0
	goto bC
bD:
	m.StepsLeft = b - 1
	g3 = Fn7541(m, aO)
	a = m.M
	b = m.StepsLeft
	di = 1
	g4 = m.G1
	if g4 == di {
		dk = aO
		dl = di
		goto t
	}
	dj = g3
	goto bE
bF:
	dn = aP
	goto s
ae:
	aR = 0
	hh = m.G1
	if hh == 2 {
		goto bG
	}
	j = s
	dp = aR
	dq = aR
	ah = aR
bH:
	hq = m.G1
	if hq == 2 {
		goto bI
	}
	T = aR
bJ:
	hx = m.G1
	if hx == 0 {
		goto bK
	}
	aT = dp
	bZ = dq
bL:
	hz = m.G1
	if aT != 0 {
		goto bM
	}
	dt = 1
bN:
	b0 = 0
	hA = m.G1
	if base.B2i32(hA == b0)|base.B2i32(T == b0) != 0 {
		goto bO
	}
	du = b0
bP:
	if du != 0 {
		goto bQ
	}
	u = bZ
bR:
	hD = m.G1
	if hD != 0 {
		goto bS
	}
	aU = base.B2i32(u&-3 == 0)
bT:
	hE = m.G1
	if hE == 0 {
		goto bU
	}
	ai = aU
	b1 = ah
bV:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(T == 1) != 0 {
		goto bW
	}
	aj = b1
bX:
	hI = m.G1
	if hI == 0 {
		goto bY
	}
	aW = ai
	aX = u
bZ:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(T == 2) != 0 {
		goto b0
	}
	dy = j
b1:
	L = dy
	U = aW
	V = aX
	W = aj
c:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(T == 3) != 0 {
		goto b2
	}
	aY = L
b3:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(T == 4) != 0 {
		goto b4
	}
	dz = aY
b5:
	hU = m.G1
	if hU == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h4 = m.G1
	if h4 == 1 {
		x = v
		y = p
		z = af
		A = aQ
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 5
		goto a
	}
	ap = dA
	goto af
bG:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 16
	hl = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aS)))
	hn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	j = hm
	dp = hp
	dq = ho
	ah = hn
	goto bH
b:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = ao
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = an
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 16
	dA = 0
	goto u
bI:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	T = hw
	goto bJ
bK:
	hy = *(*int32)(unsafe.Add(a, uint32(j)))
	dr = 127
	ds = int32(uint32(hy)>>22) & dr
	aT = base.B2i32(ds != dr)
	bZ = ds
	goto bL
bM:
	dt = hz
	goto bN
bO:
	du = dt
	goto bP
bQ:
	m.StepsLeft = b - 1
	hB = Fn4504(m, j)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		ak = j
		al = aT
		am = bZ
		an = ah
		ao = 0
		goto b
	}
	u = hB
	goto bR
bS:
	aU = aT
	goto bT
bU:
	if aU != 0 {
		L = j
		U = aU
		V = u
		W = ah
		goto c
	}
	m.StepsLeft = b - 1
	aV = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if aV == u {
		L = j
		U = aV
		V = u
		W = ah
		goto c
	}
	m.StepsLeft = b - 1
	dv = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	dw = base.B2i32(dv == 0)
	if dv == 0 {
		L = j
		U = aV
		V = u
		W = dw
		goto c
	}
	ai = aV
	b1 = dw
	goto bV
bW:
	m.StepsLeft = b - 1
	hG = Fn9433(m, j)
	a = m.M
	b = m.StepsLeft
	dx = 1
	hH = m.G1
	if hH == dx {
		ak = j
		al = ai
		am = u
		an = b1
		ao = dx
		goto b
	}
	aj = hG
	goto bX
bY:
	if aj != 0 {
		L = j
		U = ai
		V = u
		W = aj
		goto c
	}
	m.StepsLeft = b - 1
	hJ = Fn4511(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hK = Fn4511(m, ai)
	a = m.M
	b = m.StepsLeft
	aW = hK
	aX = hJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	hM = Fn9458(m, j, aX, aW)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		ak = j
		al = aW
		am = aX
		an = aj
		ao = 2
		goto b
	}
	dy = hM
	goto b1
b2:
	m.StepsLeft = b - 1
	hP = Fn5338(m, L)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		ak = L
		al = U
		am = V
		an = W
		ao = 3
		goto b
	}
	aY = hP
	goto b3
b4:
	m.StepsLeft = b - 1
	hS = Fn9465(m, aY)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		ak = aY
		al = U
		am = V
		an = W
		ao = 4
		goto b
	}
	dz = hS
	goto b5
b6:
	dA = dz
	goto u
ag:
	dB = 2
	dC = 0
	h6 = m.G1
	if h6 == dB {
		goto b7
	}
	a0 = dB
	b3 = ap
	b4 = dC
b8:
	ie = m.G1
	ig = m.G1
	if ig == 2 {
		goto b9
	}
	dD = dC
ca:
	if base.B2i32(ie == 0)|base.B2i32(dD == 0) != 0 {
		goto cb
	}
	dF = a0
cc:
	ip = m.G1
	if ip == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iz = m.G1
	if iz == 1 {
		x = v
		y = p
		z = ap
		A = aQ
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 6
		goto a
	}
	a1 = dG
	goto ah
b7:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 12
	ia = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(b2)))
	ic = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	id = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	a0 = ib
	b3 = ic
	b4 = id
	goto b8
ce:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = dE
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a0
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	dG = 0
	goto v
b9:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	dD = im
	goto ca
cb:
	dE = 0
	m.StepsLeft = b - 1
	in = Fn5365(m, a0, b3, b4, dE)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto ce
	}
	dF = in
	goto cc
cd:
	dG = dF
	goto v
ai:
	if a1 == 2 {
		goto cf
	}
	b6 = a1
cg:
	a2 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	iB = base.B2i32(f < a2)
	if f < a2 {
		goto ch
	}
	dH = f
ci:
	a3 = b6
	a4 = a2
	a5 = iB
	a6 = dH
	goto aj
cf:
	b6 = ap
	goto cg
ch:
	dH = a2
	goto ci
ak:
	m.StepsLeft = b - 1
	iD = Fn9411(m, a3)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		x = v
		y = p
		z = a3
		A = a4
		B = a5
		C = a6
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 7
		goto a
	}
	b7 = iD
	goto al
an:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if iH&32 != 0 {
		goto cj
	}
	iI = *(*int32)(unsafe.Add(a, uint32(av+20)))
	dI = iI
ck:
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+l)))
	ba = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	iJ = base.B2i32(N < ba)
	if N < ba {
		goto cl
	}
	dK = N
cm:
	dL = dJ
	dM = ba
	dN = iJ
	dO = dK
	goto ao
cj:
	dI = bn
	goto ck
cl:
	dK = ba
	goto cm
ap:
	m.StepsLeft = b - 1
	iL = Fn3927(m, k, bb)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		x = v
		y = p
		z = bb
		A = b8
		B = b9
		C = ca
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 8
		goto a
	}
	dP = iL
	goto aq
ar:
	K = v
	Z = p
	ct = bb
	cu = dP
	ax = b9
	f = ca
	aa = t
	l = l + 4
	g = g + 1
	ab = s
	goto G
}
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cj, ck, cl, cm, cn, t, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var c, l, w, o, a9, ba, r, A, s, cx, cy, cz, cA, cB, cC, cD int32
	var d, cE, bb, bc, ao, n, cF, bd, cG, cH, be, cI, bf, P, cJ, bg int32
	var cK, cL, cM, cN, cO, Q, cP, cQ, cR, cS, ap, aq, E, bh, cT, cU int32
	var cV, cW, cX, cY, cZ, bi, c0, c1, ar, as, c2, bj, c3, c4, bk, c5 int32
	var c6, c7, c8, c9, da, db, R, dc, dd, de, bl, bm, df, bn, dg, dh int32
	var S, di, bo, dj, dk, dl, dm, dn, T, do, dp, dq, dr, at, au, F int32
	var bp, ds, dt, du, dv, dw, dx, dy, bq, dz, dA, av, aw, dB, br, dC int32
	var dD, bs, dE, dF, dG, dH, dI, dJ, dK, U, dL, dM, dN, bt, dO, ax int32
	var dP, bu, dQ, dR, ay, dS, dT, dU, bv, dV, az, V, p, dW, bw, dX int32
	var dY, dZ, d0, d1, W, d2, d3, d4, d5, aA, aB, G, bx, d6, d7, d8 int32
	var d9, ea, eb, ec, by, ed, ee, aC, aD, ef, bz, eg, eh, bA, ei, ej int32
	var ek, el, em, en, eo, X, ep, eq, er, bB, es, aE, et, bC, eu, ev int32
	var ew, ex, ey, aF, ez, eA, eB, aG, H, aH, eC, eD, eE, eF, eG, eH int32
	var eI, aI, eJ, eK, Y, eL, bD, bE, eM, eN, Z, eO, eP, aJ, eQ, eR int32
	var bF, eS, bG, eT, bH, bI, bJ, eU, eV, eW, eX, eY, eZ, aK, e0, e1 int32
	var e2, bK, e3, bL, e4, e5, aa, e6, e7, e8, bM, e9, ab, q, fa, fb int32
	var fc, bN, fd, bO, I, J, fe, ff, u, aL, B, fg, fh, fi, bP, fj int32
	var ac, fk, bQ, fl, fm, fn, fo, fp, ad, fq, fr, fs, ft, aM, aN, K int32
	var bR, fu, fv, fw, fx, fy, fz, fA, bS, fB, fC, aO, aP, fD, bT, fE int32
	var fF, bU, fG, fH, fI, fJ, fK, fL, fM, ae, fN, fO, fP, bV, fQ, aQ int32
	var fR, bW, fS, fT, fU, fV, fW, aR, fX, fY, fZ, aS, L, aT, f0, f1 int32
	var f2, f3, f4, f5, f6, aU, f7, f8, af, f9, bX, bY, ga, gb, ag, gc int32
	var gd, aV, ge, gf, bZ, gg, b0, gh, b1, b2, b3, gi, gj, gk, gl, gm int32
	var gn, aW, gp, gq, gr, b4, gs, b5, gt, gu, C, ah, gv, gw, gx, gy int32
	var ai, gz, gA, gB, gC, N, gD, b6, x, y, z, gE, gF, gG, gH, b7 int32
	var gI, b8, gJ, gK, gL, gM, gN, aj, gO, gP, gQ, gR, aX, aY, ak, b9 int32
	var gS, gT, gU, gV, gW, gX, gY, ca, gZ, g0, aZ, a0, g1, cb, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, ha, al, hb, hc, hd, he, hf, cc, hg, hh int32
	var hi, hj, hk, a1, hl, hm, hn, a2, O, a3, ho, hp, hq, hr, hs, ht int32
	var hu, a4, hv, hw, am, hx, cd, ce, hy, hz, a5, hA, hB, a6, hC, hD int32
	var cf, hE, hF, cg, ch, ci, hG, hH, hI, hJ, hK, hL, a7, hM, hN, hO int32
	var hP, hQ, hR, an, hS, hT, hU, hV, a8, hW, hX, hY, hZ, e, f, g int32
	var h, i, j, k, h0, h1, h2, h3, h4, h5, v, h6, h7, h8 int32
	_, _, _, _, _ = gA, gF, g2, hD, hX
	D = 0
	cj = m.G1
	if cj == 2 {
		goto n
	}
	c = l0
	l = l1
	w = l2
	o = l3
	a9 = D
	ba = D
	r = D
	A = D
	s = D
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	d = D
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	ao = a9
	n = ba
s:
	cF = m.G1
	bd = 0
	if base.B2i32(cF == bd)|base.B2i32(d == bd) != 0 {
		goto t
	}
	be = ao
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	P = be
w:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	bn = P
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	S = bn
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	ax = S
C:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	ay = ax
E:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
	bv = ay
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	V = bv
	p = A
I:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
	aE = V
K:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
	bL = aE
M:
	e4 = m.G1
	if e4 == 0 {
		goto N
	}
	aa = bL
O:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
Q:
	e8 = m.G1
	if e8 == 0 {
		goto R
	}
	ab = aa
	q = s
S:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
	bN = ab
U:
	fd = m.G1
	if fd == 0 {
		goto V
	}
	I = bN
	J = r
W:
	fe = m.G1
	if fe == 0 {
		goto X
	}
	u = J
Y:
	aL = o
	B = I
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
	bP = aL
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	ac = bP
ad:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 10) != 0 {
		goto ae
	}
	aQ = ac
af:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 11) != 0 {
		goto ag
	}
	b5 = aQ
ah:
	gt = m.G1
	if gt == 0 {
		goto ai
	}
	C = b5
	ah = B
aj:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 12) != 0 {
		goto ak
	}
al:
	gx = m.G1
	if gx == 0 {
		goto am
	}
	ai = ah
an:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 13) != 0 {
		goto ao
	}
ap:
	gC = m.G1
	if gC == 0 {
		goto aq
	}
	b6 = ai
ar:
	x = C
	y = b6
	z = u
b:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 14) != 0 {
		goto as
	}
at:
	gH = m.G1
	if gH == 0 {
		goto au
	}
av:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 15) != 0 {
		goto aw
	}
ax:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 16) != 0 {
		goto ay
	}
az:
	hQ = m.G1
	if hQ == 0 {
		goto aA
	}
	an = x
aB:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 17) != 0 {
		goto aC
	}
aD:
	hU = m.G1
	if hU == 0 {
		goto aE
	}
	a8 = c
aF:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(d == 18) != 0 {
		goto aG
	}
aH:
	hZ = m.G1
	if hZ == 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b
	return
n:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = co
	l = cw
	w = cp
	o = cq
	a9 = cr
	ba = cs
	r = ct
	A = cu
	s = cv
	goto o
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = k
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = j
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 36
	m.StepsLeft = b
	return
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	d = cD
	goto q
r:
	bb = m.G0
	bc = bb - 80
	m.G0 = bc
	ao = bb
	n = bc
	goto s
t:
	m.StepsLeft = b - 1
	cG = Fn9550(m, c, l)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		e = c
		f = o
		g = ao
		h = r
		i = A
		j = s
		k = 0
		goto a
	}
	be = cG
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 25355594
	if w != 0 {
		goto aK
	}
	bf = 10
aL:
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bf
	P = n - -64
	goto w
aK:
	bf = 19
	goto aL
x:
	bg = 0
	cK = m.G1
	if cK == 2 {
		goto aM
	}
	ap = c
	aq = 25378534
	E = P
	bh = bg
aN:
	cT = m.G1
	if cT == 2 {
		goto aO
	}
	bi = bg
aP:
	c0 = m.G1
	if c0 == 0 {
		goto aQ
	}
	as = bh
aR:
	c2 = m.G1
	bj = 0
	if base.B2i32(c2 == bj)|base.B2i32(bi == bj) != 0 {
		goto aS
	}
	bk = E
aT:
	c5 = m.G1
	if c5 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = 1
	df = m.G1
	if df == bm {
		e = c
		f = o
		g = P
		h = r
		i = A
		j = s
		k = bm
		goto a
	}
	bn = bl
	goto y
aM:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ap = cP
	aq = cQ
	E = cR
	bh = cS
	goto aN
aV:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = as
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	bl = 0
	goto c
aO:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bi = cZ
	goto aP
aQ:
	c1 = m.G0
	ar = c1 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = E
	as = ar
	goto aR
aS:
	m.StepsLeft = b - 1
	c3 = Fn9296(m, ap, aq, E)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aV
	}
	bk = c3
	goto aT
aU:
	m.G0 = as + 16
	bl = bk
	goto c
z:
	dh = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = dh
	S = n + 48
	goto A
B:
	bo = 0
	dj = m.G1
	if dj == 2 {
		goto aW
	}
	at = c
	au = 25284387
	F = S
	bp = bo
aX:
	ds = m.G1
	if ds == 2 {
		goto aY
	}
	bq = bo
aZ:
	dz = m.G1
	if dz == 0 {
		goto a0
	}
	aw = bp
a1:
	dB = m.G1
	br = 0
	if base.B2i32(dB == br)|base.B2i32(bq == br) != 0 {
		goto a2
	}
	bs = F
a3:
	dE = m.G1
	if dE == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dO = m.G1
	if dO == 1 {
		e = c
		f = o
		g = S
		h = r
		i = A
		j = s
		k = 2
		goto a
	}
	ax = bt
	goto C
aW:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	dp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	at = do
	au = dp
	F = dq
	bp = dr
	goto aX
a5:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aw
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bt = 0
	goto d
aY:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bq = dy
	goto aZ
a0:
	dA = m.G0
	av = dA - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = F
	aw = av
	goto a1
a2:
	m.StepsLeft = b - 1
	dC = Fn9296(m, at, au, F)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a5
	}
	bs = dC
	goto a3
a4:
	m.G0 = aw + 16
	bt = bs
	goto d
D:
	bu = 1
	m.StepsLeft = b - 1
	dQ = Fn9457(m, c, 25403576, bu)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == bu {
		e = c
		f = o
		g = ax
		h = r
		i = A
		j = s
		k = 3
		goto a
	}
	ay = dQ
	goto E
F:
	m.StepsLeft = b - 1
	dT = Fn9550(m, c, l)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		e = c
		f = o
		g = ay
		h = r
		i = A
		j = s
		k = 4
		goto a
	}
	bv = dT
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 25350512
	if w != 0 {
		goto a6
	}
	az = 7
a7:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = az
	V = n + 32
	p = az
	goto I
a6:
	az = 17
	goto a7
J:
	bw = 0
	dX = m.G1
	if dX == 2 {
		goto a8
	}
	aA = c
	aB = 25398225
	G = V
	bx = bw
a9:
	d6 = m.G1
	if d6 == 2 {
		goto ba
	}
	by = bw
bb:
	ed = m.G1
	if ed == 0 {
		goto bc
	}
	aD = bx
bd:
	ef = m.G1
	bz = 0
	if base.B2i32(ef == bz)|base.B2i32(by == bz) != 0 {
		goto be
	}
	bA = G
bf:
	ei = m.G1
	if ei == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	es = m.G1
	if es == 1 {
		e = c
		f = o
		g = V
		h = r
		i = p
		j = s
		k = 5
		goto a
	}
	aE = bB
	goto K
a8:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 16
	d1 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(W)))
	d3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aA = d2
	aB = d3
	G = d4
	bx = d5
	goto a9
bh:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aA
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	bB = 0
	goto e
ba:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	by = ec
	goto bb
bc:
	ee = m.G0
	aC = ee - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = G
	aD = aC
	goto bd
be:
	m.StepsLeft = b - 1
	eg = Fn9296(m, aA, aB, G)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bh
	}
	bA = eg
	goto bf
bg:
	m.G0 = aD + 16
	bB = bA
	goto e
L:
	bC = 0
	eu = m.G1
	if eu == 2 {
		goto bi
	}
	aG = l
	H = 27757400
	aH = bC
bj:
	eC = m.G1
	if eC == 2 {
		goto bk
	}
	aI = bC
bl:
	eJ = m.G1
	if eJ == 0 {
		goto bm
	}
	Y = aG
bn:
	eL = m.G1
	bD = 0
	if base.B2i32(eL == bD)|base.B2i32(aI == bD) != 0 {
		goto bo
	}
bp:
	eN = m.G1
	if eN == 0 {
		goto bq
	}
	Z = Y
br:
	eO = m.G1
	if eO == 0 {
		goto bs
	}
	aJ = aH
bt:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aI == 1) != 0 {
		goto bu
	}
	bG = Z
bv:
	eT = m.G1
	if eT == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e3 = m.G1
	if e3 == 1 {
		e = c
		f = o
		g = aE
		h = r
		i = p
		j = s
		k = 6
		goto a
	}
	bL = bK
	goto M
bi:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 12
	ey = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aF)))
	eA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = ez
	H = eA
	aH = eB
	goto bj
g:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bJ
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bH
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bI
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bK = 0
	goto f
bk:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aI = eI
	goto bl
bm:
	if H != 0 {
		Z = aG
		goto br
	}
	eK = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = eK
	goto bn
bo:
	bE = 0
	m.StepsLeft = b - 1
	Fn4979(m, Y, 25234939, bE)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bH = Y
		bI = aH
		bJ = bE
		goto g
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	eP = Fn12614(m, H)
	a = m.M
	b = m.StepsLeft
	aJ = eP
	goto bt
bu:
	m.StepsLeft = b - 1
	eR = Fn9457(m, Z, H, aJ)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eS = m.G1
	if eS == bF {
		bH = Z
		bI = aJ
		bJ = bF
		goto g
	}
	bG = eR
	goto bv
bw:
	bK = bG
	goto f
N:
	e5 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	aa = e5
	goto O
P:
	m.StepsLeft = b - 1
	Fn7316(m, c, l, w, aa)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		e = c
		f = o
		g = aa
		h = r
		i = p
		j = s
		k = 7
		goto a
	}
	goto Q
R:
	bM = l + 12
	e9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	ab = e9 - 4
	q = bM
	goto S
T:
	m.StepsLeft = b - 1
	fb = Fn9415(m, l, ab)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		e = c
		f = o
		g = ab
		h = r
		i = p
		j = q
		k = 8
		goto a
	}
	bN = fb
	goto U
V:
	bO = *(*int32)(unsafe.Add(a, uint32(o+32)))
	I = bO
	J = base.B2i32(bO == 0)
	goto W
X:
	if J != 0 {
		x = o
		y = I
		z = J
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if ff&32512 != 11008 {
		x = o
		y = I
		z = J
		goto b
	}
	u = l + 12
	goto Y
aa:
	m.StepsLeft = b - 1
	fh = Fn9550(m, c, l)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		e = c
		f = aL
		g = B
		h = u
		i = p
		j = q
		k = 9
		goto a
	}
	bP = fh
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 25350512
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = p
	ac = n + 16
	goto ad
ae:
	bQ = 0
	fl = m.G1
	if fl == 2 {
		goto bx
	}
	aM = c
	aN = 25398225
	K = ac
	bR = bQ
by:
	fu = m.G1
	if fu == 2 {
		goto bz
	}
	bS = bQ
bA:
	fB = m.G1
	if fB == 0 {
		goto bB
	}
	aP = bR
bC:
	fD = m.G1
	bT = 0
	if base.B2i32(fD == bT)|base.B2i32(bS == bT) != 0 {
		goto bD
	}
	bU = K
bE:
	fG = m.G1
	if fG == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fQ = m.G1
	if fQ == 1 {
		e = c
		f = ac
		g = B
		h = u
		i = p
		j = q
		k = 10
		goto a
	}
	aQ = bV
	goto af
bx:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)))
	fr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aM = fq
	aN = fr
	K = fs
	bR = ft
	goto by
bG:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aP
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 16
	bV = 0
	goto h
bz:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bS = fA
	goto bA
bB:
	fC = m.G0
	aO = fC - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = K
	aP = aO
	goto bC
bD:
	m.StepsLeft = b - 1
	fE = Fn9296(m, aM, aN, K)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bG
	}
	bU = fE
	goto bE
bF:
	m.G0 = aP + 16
	bV = bU
	goto h
ag:
	bW = 0
	fS = m.G1
	if fS == 2 {
		goto bH
	}
	aS = l
	L = 27757400
	aT = bW
bI:
	f0 = m.G1
	if f0 == 2 {
		goto bJ
	}
	aU = bW
bK:
	f7 = m.G1
	if f7 == 0 {
		goto bL
	}
	af = aS
bM:
	f9 = m.G1
	bX = 0
	if base.B2i32(f9 == bX)|base.B2i32(aU == bX) != 0 {
		goto bN
	}
bO:
	gb = m.G1
	if gb == 0 {
		goto bP
	}
	ag = af
bQ:
	gc = m.G1
	if gc == 0 {
		goto bR
	}
	aV = aT
bS:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aU == 1) != 0 {
		goto bT
	}
	b0 = ag
bU:
	gh = m.G1
	if gh == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gs = m.G1
	if gs == 1 {
		e = c
		f = aQ
		g = B
		h = u
		i = p
		j = q
		k = 11
		goto a
	}
	b5 = b4
	goto ah
bH:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(aR)))
	fY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = fX
	L = fY
	aT = fZ
	goto bI
j:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = b3
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = b1
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b2
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	b4 = 0
	goto i
bJ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	aU = f6
	goto bK
bL:
	if L != 0 {
		ag = aS
		goto bQ
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[4]))
	af = f8
	goto bM
bN:
	bY = 0
	m.StepsLeft = b - 1
	Fn4979(m, af, 25234939, bY)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		b1 = af
		b2 = aT
		b3 = bY
		goto j
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	gd = Fn12614(m, L)
	a = m.M
	b = m.StepsLeft
	aV = gd
	goto bS
bT:
	m.StepsLeft = b - 1
	gf = Fn9457(m, ag, L, aV)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	gg = m.G1
	if gg == bZ {
		b1 = ag
		b2 = aV
		b3 = bZ
		goto j
	}
	b0 = gf
	goto bU
bV:
	b4 = b0
	goto i
ai:
	gu = *(*int32)(unsafe.Add(a, uint32(B+24)))
	C = B
	ah = gu
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7316(m, c, l, w, ah)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		e = c
		f = C
		g = ah
		h = u
		i = p
		j = q
		k = 12
		goto a
	}
	goto al
am:
	gy = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = gy - 4
	goto an
ao:
	m.StepsLeft = b - 1
	gA = Fn9415(m, l, ai)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		e = c
		f = C
		g = ai
		h = u
		i = p
		j = q
		k = 13
		goto a
	}
	goto ap
aq:
	N = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if N == 0 {
		x = C
		y = N
		z = u
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(N)))
	if gD&32512 == 11008 {
		aL = C
		B = N
		goto Z
	}
	b6 = N
	goto ar
as:
	m.StepsLeft = b - 1
	gF = Fn9550(m, c, l)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		e = c
		f = x
		g = y
		h = z
		i = p
		j = q
		k = 14
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25350530
	if w != 0 {
		goto bW
	}
	b7 = 7
bX:
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	goto av
bW:
	b7 = 22
	goto bX
aw:
	b8 = 0
	gJ = m.G1
	if gJ == 2 {
		goto bY
	}
	aX = c
	aY = 25398225
	ak = n
	b9 = b8
bZ:
	gS = m.G1
	if gS == 2 {
		goto b0
	}
	ca = b8
b1:
	gZ = m.G1
	if gZ == 0 {
		goto b2
	}
	a0 = b9
b3:
	g1 = m.G1
	cb = 0
	if base.B2i32(g1 == cb)|base.B2i32(ca == cb) != 0 {
		goto b4
	}
b5:
	g4 = m.G1
	if g4 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	he = m.G1
	if he == 1 {
		e = c
		f = x
		g = y
		h = z
		i = p
		j = q
		k = 15
		goto a
	}
	goto ax
bY:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)))
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aX = gO
	aY = gP
	ak = gQ
	b9 = gR
	goto bZ
b7:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aX
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	goto k
b0:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	ca = gY
	goto b1
b2:
	g0 = m.G0
	aZ = g0 - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ak
	a0 = aZ
	goto b3
b4:
	m.StepsLeft = b - 1
	g2 = Fn9296(m, aX, aY, ak)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto b7
	}
	goto b5
b6:
	m.G0 = a0 + 16
	goto k
ay:
	cc = 0
	hg = m.G1
	if hg == 2 {
		goto b8
	}
	a2 = l
	O = 25383920
	a3 = cc
b9:
	ho = m.G1
	if ho == 2 {
		goto ca
	}
	a4 = cc
cb:
	hv = m.G1
	if hv == 0 {
		goto cc
	}
	am = a2
cd:
	hx = m.G1
	cd = 0
	if base.B2i32(hx == cd)|base.B2i32(a4 == cd) != 0 {
		goto ce
	}
cf:
	hz = m.G1
	if hz == 0 {
		goto cg
	}
	a5 = am
ch:
	hA = m.G1
	if hA == 0 {
		goto ci
	}
	a6 = a3
cj:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(a4 == 1) != 0 {
		goto ck
	}
cl:
	hF = m.G1
	if hF == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hP = m.G1
	if hP == 1 {
		e = c
		f = x
		g = y
		h = z
		i = p
		j = q
		k = 16
		goto a
	}
	goto az
b8:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(a1)))
	hm = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = hl
	O = hm
	a3 = hn
	goto b9
m:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = ci
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cg
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ch
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 12
	goto l
ca:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	a4 = hu
	goto cb
cc:
	if O != 0 {
		a5 = a2
		goto ch
	}
	hw = *(*int32)(unsafe.Add(a, _consts[4]))
	am = hw
	goto cd
ce:
	ce = 0
	m.StepsLeft = b - 1
	Fn4979(m, am, 25234939, ce)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		cg = am
		ch = a3
		ci = ce
		goto m
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.StepsLeft = b - 1
	hB = Fn12614(m, O)
	a = m.M
	b = m.StepsLeft
	a6 = hB
	goto cj
ck:
	m.StepsLeft = b - 1
	hD = Fn9457(m, a5, O, a6)
	a = m.M
	b = m.StepsLeft
	cf = 1
	hE = m.G1
	if hE == cf {
		cg = a5
		ch = a6
		ci = cf
		goto m
	}
	goto cl
aA:
	hR = *(*int32)(unsafe.Add(a, uint32(x+32)))
	an = hR
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn7316(m, c, l, w, an)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		e = c
		f = an
		g = y
		h = z
		i = p
		j = q
		k = 17
		goto a
	}
	goto aD
aE:
	hV = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = hV - 4
	goto aF
aG:
	m.StepsLeft = b - 1
	hX = Fn9415(m, l, a8)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		e = a8
		f = an
		g = y
		h = z
		i = p
		j = q
		k = 18
		goto a
	}
	goto aH
aI:
	m.G0 = n + 80
	goto aJ
}
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, dE, dF, dG, dH, dI, z, dJ, dK, dL, dM, dN, dO, Y, Z, I int32
	var c, bP, bQ, dP, dQ, dR, dS, dT, dU, dV, d, dW, dX, aa, q, ab int32
	var dY, bR, dZ, d0, a3, d1, bS, ac, e, d2, J, d3, A, d4, d5, ad int32
	var f, d6, d7, bT, ae, d8, bU, bV, a4, a5, d9, af, ea, eb, ec, ed int32
	var ee, K, ef, eg, eh, ei, ej, B, ag, bW, bX, bY, ek, el, em, en int32
	var eo, ep, eq, a6, er, es, x, bZ, L, ah, ai, et, b0, eu, ev, N int32
	var ew, a7, ex, a8, aj, ey, ez, b1, ak, b2, eA, a9, eB, eC, ba, eD int32
	var b3, b4, b5, eE, b6, b7, b8, eF, eG, eH, eI, eJ, eK, O, eL, eM int32
	var eN, b9, ca, eO, al, eP, eQ, cb, am, r, eR, bb, eS, cc, bc, eT int32
	var cd, eU, an, P, eV, ce, eW, eX, eY, eZ, e0, bd, e1, e2, e3, Q int32
	var be, cf, e4, e5, e6, e7, e8, e9, fa, cg, fb, R, fc, ch, ci, fd int32
	var fe, ao, ff, cj, fg, fh, ap, fi, fj, fk, fl, fm, fn, bf, fo, fp int32
	var fq, bg, fr, aq, fs, ck, cl, g, ft, fu, cm, cn, fv, fw, ar, fx int32
	var co, fy, fz, fA, fB, fC, bh, fD, fE, fF, S, bi, cp, fG, fH, fI int32
	var fJ, fK, fL, fM, cq, fN, T, fO, cr, cs, fP, fQ, as, fR, ct, fS int32
	var fT, at, fU, fV, fW, fX, fY, fZ, bj, f0, f1, f2, bk, f3, au, f4 int32
	var f5, f6, cu, C, s, f7, U, f8, f9, ga, gb, gc, gd, av, ge, gf int32
	var gg, gh, aw, bl, bm, bn, gi, gj, gk, gl, gm, gn, gp, gq, cv, cw int32
	var gr, gs, cx, gt, gu, gv, gw, gx, gy, gz, ax, gA, gB, gC, cy, gD int32
	var V, gE, cz, cA, cB, bo, W, t, gF, gG, ay, gH, az, gI, cC, gJ int32
	var aA, aB, gK, bp, gL, gM, gN, gO, gP, D, gQ, gR, gS, gT, gU, gV int32
	var bq, aC, aD, aE, cD, cE, gW, gX, gY, gZ, g0, g1, g2, br, g3, g4 int32
	var bs, cF, g5, g6, g7, aF, aG, bt, g8, cG, cH, g9, ha, u, hb, hc int32
	var cI, aH, aI, bu, hd, cJ, cK, cL, he, cM, cN, cO, cP, hf, cQ, hg int32
	var hh, cR, cS, cT, cU, hi, hj, hk, hl, hm, hn, E, ho, hp, hq, cV int32
	var hr, h, hs, ht, cW, cX, cY, cZ, c0, hu, c1, hv, aJ, aK, hw, bv int32
	var hx, hy, hz, hA, hB, F, hC, hD, hE, hF, hG, hH, bw, aL, aM, aN int32
	var c2, c3, hI, hJ, hK, hL, hM, hN, hO, bx, hP, hQ, by, c4, hR, hS int32
	var hT, aO, aP, bz, hU, c5, c6, hV, hW, v, hX, hY, c7, aQ, aR, bA int32
	var hZ, c8, c9, da, h0, db, dc, dd, de, h1, df, h2, h3, dg, dh, di int32
	var dj, h4, h5, h6, h7, h8, h9, G, ia, ib, ic, dk, id, o, ie, ig int32
	var dl, ih, bB, dm, bC, aS, ii, ij, y, w, ik, dn, do, il, dp, bD int32
	var bE, im, in, aT, io, ip, iq, bF, aU, aV, ir, is, aW, it, iu, iv int32
	var dq, bG, dr, iw, bH, ix, iy, iz, iA, iB, aX, iC, iD, iE, iF, bI int32
	var p, ds, dt, iG, iH, iI, iJ, iK, iL, iM, bJ, iN, iO, du, aY, X int32
	var iP, iQ, dv, iR, bK, aZ, a0, iS, dw, iT, iU, bL, iV, bM, dx, iW int32
	var iX, dy, bN, dz, iY, iZ, i0, bO, i1, dA, i2, i3, dB, dC, dD, i4 int32
	var i5, i6, i7, i8, i9, a1, ja, jb, jc, jd, je, i, j, k, l, n int32
	var jf, jg, jh, ji, jj, jk, H, jl, jm, jn int32
	a2 = 0
	dE = m.G1
	if dE == 2 {
		goto y
	}
	Y = l0
	Z = l1
	I = l2
	c = l3
	bP = a2
	bQ = a2
z:
	dP = m.G1
	if dP == 2 {
		goto A
	}
	d = a2
B:
	dW = m.G1
	if dW == 0 {
		goto C
	}
	q = bP
	ab = bQ
D:
	dY = m.G1
	bR = 0
	if base.B2i32(dY == bR)|base.B2i32(d == bR) != 0 {
		goto E
	}
	a3 = Y
F:
	d1 = m.G1
	if d1 == 0 {
		goto G
	}
	ac = Z
	e = ab
H:
	d2 = m.G1
	if d2 == 0 {
		goto I
	}
	ad = a3
	f = ac
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	a5 = ad
L:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	al = a5
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	cb = f
P:
	am = al
	r = cb
e:
	eR = m.G1
	if eR != 0 {
		goto Q
	}
	bb = base.B2i32(r != 2)
R:
	eS = m.G1
	if eS == 0 {
		goto S
	}
	an = bb
	P = r
T:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 2) != 0 {
		goto U
	}
	aq = an
V:
	fs = m.G1
	if fs == 0 {
		goto W
	}
	cl = aq
	g = P
X:
	ft = m.G1
	if ft == 0 {
		goto Y
	}
	ar = cl
Z:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
	au = ar
ab:
	f4 = m.G1
	if f4 == 0 {
		goto ac
	}
	C = au
	s = g
c:
	f7 = m.G1
	if f7 != 0 {
		goto ad
	}
	U = q + 12
ae:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	V = c
ag:
	gE = m.G1
	if gE != 0 {
		goto ah
	}
	if V == 10 {
		dq = U
		bG = s
		dr = V
		goto ai
	}
	cz = V & -3
	cA = cz
	cB = base.B2i32(cz == 0)
aj:
	bo = cA
	W = V
	t = cB
m:
	gF = m.G1
	if gF == 0 {
		goto ak
	}
	ay = bo
al:
	gH = m.G1
	if gH == 0 {
		goto am
	}
	az = ay
an:
	gI = m.G1
	if gI == 0 {
		goto ao
	}
	aA = az
	aB = W
ap:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
	h = aB
ar:
	hs = m.G1
	if hs == 0 {
		goto as
	}
	cZ = aA
	c0 = h
at:
	hu = m.G1
	if hu == 0 {
		goto au
	}
	aJ = cZ
	aK = c0
av:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	o = aK
ax:
	ie = m.G1
	if ie == 0 {
		goto ay
	}
	dm = aJ
az:
	bC = dm
	aS = o
aA:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(d == 7) != 0 {
		goto aB
	}
aC:
	y = bC
	w = aS
b:
	ik = m.G1
	if ik == 0 {
		goto aD
	}
aE:
	dn = y
	do = w
aF:
	il = m.G1
	if il == 0 {
		goto aG
	}
	dp = dn
	bD = t
	bE = do
aH:
	im = m.G1
	if im == 0 {
		goto aI
	}
	aT = dp
aJ:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 8) != 0 {
		goto aK
	}
aL:
	iq = m.G1
	if iq == 0 {
		goto aM
	}
	bF = aT
	aU = bD
	aV = bE
n:
	ir = m.G1
	if ir == 0 {
		goto aN
	}
	aW = bF
aO:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 9) != 0 {
		goto aP
	}
aQ:
	iv = m.G1
	if iv == 0 {
		goto aR
	}
	dq = aW
	bG = aU
	dr = aV
ai:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 10) != 0 {
		goto aS
	}
aT:
	je = m.G1
	if je == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 24
	dI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Y = dJ
	Z = dO
	I = dK
	c = dL
	bP = dM
	bQ = dN
	goto z
a:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = n
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 24
	m.StepsLeft = b
	return 0
A:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	d = dV
	goto B
C:
	dX = m.G0
	aa = dX - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 10
	q = aa
	ab = aa + 8
	goto D
E:
	m.StepsLeft = b - 1
	dZ = Fn7473(m, Y, Z, I, c, ab)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		i = Y
		j = Z
		k = c
		l = ab
		n = 0
		goto a
	}
	a3 = dZ
	goto F
G:
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = bS
	e = base.B2i32(bS == 10)
	goto H
I:
	if e == 0 {
		goto aV
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(a3) < 2 {
		A = J
		goto o
	}
	d3 = base.B2i32(J == 2)
	if J == 2 {
		dp = d3
		bD = J
		bE = c
		goto aH
	}
	A = J
o:
	d4 = base.B2i32(A == 1)
	if A == 1 {
		bF = d4
		aU = A
		aV = c
		goto n
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	ad = d5 & 32
	f = A
	goto J
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	A = ac
	goto o
K:
	if ad != 0 {
		a4 = ad
		goto p
	}
	d7 = base.B2i32(f == 0)
	if f == 0 {
		am = d7
		r = f
		goto e
	}
	bT = f & 3
	if bT != 0 {
		am = bT
		r = f
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if ae == d8 {
		a4 = ae
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, _consts[62]))
	bV = base.B2i32(bU == ae)
	if bU == ae {
		am = bV
		r = f
		goto e
	}
	a4 = bV
p:
	a5 = a4
	goto L
M:
	af = 0
	ea = m.G1
	if ea == 2 {
		goto aW
	}
	B = f
	ag = 1
	bW = af
	bX = af
	bY = af
aX:
	ek = m.G1
	if ek == 2 {
		goto aY
	}
	a6 = af
aZ:
	er = m.G1
	if er == 0 {
		goto a0
	}
	L = bW
	ah = bX
	ai = bY
a1:
	et = m.G1
	b0 = 0
	if base.B2i32(et == b0)|base.B2i32(a6 == b0) != 0 {
		goto a2
	}
	N = ah
a3:
	ew = m.G1
	if ew != 0 {
		goto a4
	}
	a7 = base.B2i32(N == 0)
a5:
	ex = m.G1
	if ex == 0 {
		goto a6
	}
	b2 = N
a7:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(a6 == 1) != 0 {
		goto a8
	}
	ba = B
a9:
	eD = m.G1
	if eD != 0 {
		goto ba
	}
	if ba&-3 != 0 {
		goto bb
	}
	b3 = 0
bc:
	b4 = b3
bd:
	b5 = b4
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ca = 1
	eO = m.G1
	if eO == ca {
		i = a5
		j = f
		k = c
		l = e
		n = ca
		goto a
	}
	al = b9
	goto N
aW:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	eg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(K)+4))
	B = ef
	ag = ej
	bW = eg
	bX = eh
	bY = ei
	goto aX
r:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = b8
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = b7
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 20
	b9 = 0
	goto q
aY:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	a6 = eq
	goto aZ
a0:
	es = m.G0
	x = es - 32
	m.G0 = x
	bZ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 303130
	L = x
	ah = bZ
	ai = x + 8
	goto a1
a2:
	m.StepsLeft = b - 1
	eu = Fn10771(m, ah, B, 140, ai)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		b6 = ah
		b7 = ai
		b8 = 0
		goto r
	}
	N = eu
	goto a3
a4:
	a7 = ai
	goto a5
a6:
	if a7 != 0 {
		ak = N
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if a8 == 0 {
		ak = a8
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ey&15 != 1 {
		ak = aj
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if ez != 3633 {
		ak = aj
		goto d
	}
	if B == ag {
		goto bg
	}
	b1 = 0
bh:
	b5 = b1
	goto be
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	b2 = ak
	goto a7
bg:
	b1 = 6
	goto bh
a8:
	a9 = 1
	m.StepsLeft = b - 1
	eB = Fn10772(m, B, 140, a9, L)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == a9 {
		b6 = b2
		b7 = a7
		b8 = a9
		goto r
	}
	ba = eB
	goto a9
ba:
	b4 = ba
	goto bd
bb:
	b3 = 6
	goto bc
bf:
	m.G0 = L + 32
	b9 = b5
	goto q
O:
	if al != 0 {
		bF = al
		aU = f
		aV = c
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = eQ
	goto P
Q:
	bb = am
	goto R
S:
	if bb == 0 {
		goto bi
	}
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bc
	eT = base.B2i32(r&bc == 0)
	if r&bc == 0 {
		cl = eT
		g = r
		goto X
	}
	cd = r
bj:
	eU = *(*int32)(unsafe.Add(a, _consts[50]))
	an = eU
	P = cd
	goto T
bi:
	cc = 3
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	cd = cc
	goto bj
U:
	ce = 0
	eW = m.G1
	if eW == 2 {
		goto bk
	}
	Q = an
	be = 60
	cf = ce
bl:
	e4 = m.G1
	if e4 == 2 {
		goto bm
	}
	cg = ce
bn:
	fb = m.G1
	if fb == 0 {
		goto bo
	}
	R = cf
bp:
	fc = m.G1
	ch = 0
	if base.B2i32(fc == ch)|base.B2i32(cg == ch) != 0 {
		goto bq
	}
	ao = Q
br:
	ff = m.G1
	if ff == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fr = m.G1
	if fr == 1 {
		i = an
		j = P
		k = c
		l = e
		n = 2
		goto a
	}
	aq = bg
	goto V
bk:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	Q = e1
	be = e2
	cf = e3
	goto bl
bt:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ci
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Q
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = R
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	bg = 0
	goto f
bm:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cg = fa
	goto bn
bo:
	if Q != 0 {
		R = 0
		goto bp
	}
	bg = 1
	goto f
bq:
	ci = 0
	m.StepsLeft = b - 1
	fd = Fn10763(m, Q, be, ci)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bt
	}
	ao = fd
	goto br
bs:
	if ao == 0 {
		ap = R
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if cj == 0 {
		ap = R
		goto g
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if fg&15 == 7 {
		ap = R
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(uint32(fh)>>20) & 1
g:
	bg = ap
	goto f
W:
	ck = base.B2i32(aq == 0)
	if aq == 0 {
		C = ck
		s = P
		goto c
	}
	bo = ck
	W = c
	t = int32(uint32(P) >> 31)
	goto m
Y:
	fu = base.B2i32(g == 0)
	if g == 0 {
		C = fu
		s = g
		goto c
	}
	cm = g & 2
	if cm != 0 {
		C = cm
		s = g
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	fv = base.B2i32(cn&31 != 10)
	if cn&31 != 10 {
		C = fv
		s = g
		goto c
	}
	fw = *(*int32)(unsafe.Add(a, _consts[50]))
	ar = fw
	goto Z
aa:
	co = 0
	fy = m.G1
	if fy == 2 {
		goto bu
	}
	S = ar
	bi = 60
	cp = co
bv:
	fG = m.G1
	if fG == 2 {
		goto bw
	}
	cq = co
bx:
	fN = m.G1
	if fN == 0 {
		goto by
	}
	T = cp
bz:
	fO = m.G1
	cr = 0
	if base.B2i32(fO == cr)|base.B2i32(cq == cr) != 0 {
		goto bA
	}
	as = S
bB:
	fR = m.G1
	if fR == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f3 = m.G1
	if f3 == 1 {
		i = ar
		j = g
		k = c
		l = e
		n = 3
		goto a
	}
	au = bk
	goto ab
bu:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)))
	fE = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	S = fD
	bi = fE
	cp = fF
	goto bv
bD:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cs
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = S
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = T
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	bk = 0
	goto h
bw:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cq = fM
	goto bx
by:
	if S != 0 {
		T = 0
		goto bz
	}
	bk = 1
	goto h
bA:
	cs = 0
	m.StepsLeft = b - 1
	fP = Fn10763(m, S, bi, cs)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bD
	}
	as = fP
	goto bB
bC:
	if as == 0 {
		at = T
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if ct == 0 {
		at = T
		goto i
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if fS&15 == 7 {
		at = T
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	at = int32(uint32(fT)>>20) & 1
i:
	bk = at
	goto h
ac:
	f5 = base.B2i32(au == 0)
	if au == 0 {
		C = f5
		s = g
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = int32(uint32(f6^-1) >> 13)
	bo = cu
	W = c
	t = cu & 1
	goto m
ad:
	U = C
	goto ae
af:
	f9 = m.G1
	if f9 == 2 {
		goto bE
	}
	aw = s
	bl = 62
	bm = 1
	bn = U
bF:
	gi = m.G1
	gj = m.G1
	if gj == 2 {
		goto bG
	}
	cv = 0
bH:
	if base.B2i32(gi == 0)|base.B2i32(cv == 0) != 0 {
		goto bI
	}
	cx = aw
bJ:
	gt = m.G1
	if gt == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gD = m.G1
	if gD == 1 {
		i = U
		j = s
		k = c
		l = e
		n = 4
		goto a
	}
	V = cy
	goto ag
bE:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(av)))
	gf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = ge
	bl = gf
	bm = gg
	bn = gh
	goto bF
bL:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = cw
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bn
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 16
	cy = 0
	goto s
bG:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cv = gq
	goto bH
bI:
	cw = 0
	m.StepsLeft = b - 1
	gr = Fn10787(m, aw, bl, bm, bn, 10, cw)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto bL
	}
	cx = gr
	goto bJ
bK:
	cy = cx
	goto s
ah:
	cA = U
	cB = s
	goto aj
ak:
	gG = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = base.B2i32(gG != 2)
	goto al
am:
	if ay != 0 {
		dn = ay
		do = W
		goto aF
	}
	az = base.B2i32(t == 0)
	goto an
ao:
	if az != 0 {
		cZ = az
		c0 = W
		goto at
	}
	cC = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cC
	gJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = cC
	aB = gJ
	goto ap
aq:
	bp = 0
	gL = m.G1
	if gL == 2 {
		goto bM
	}
	bq = aA
	aC = aB
	aD = 4
	aE = 20
	cD = bp
	cE = bp
bN:
	gW = m.G1
	if gW == 2 {
		goto bO
	}
	br = bp
bP:
	g3 = m.G1
	if g3 == 0 {
		goto bQ
	}
	aF = bq
	aG = cD
	bt = cE
bR:
	g8 = m.G1
	cG = 0
	if base.B2i32(g8 == cG)|base.B2i32(br == cG) != 0 {
		goto bS
	}
	u = aF
bT:
	hb = m.G1
	hc = m.G1
	if hc != 0 {
		goto bU
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if u&3 != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if aH&31 != 26 {
		goto j
	}
	if aH&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH & -131078
	cK = aH
	cL = cI
bV:
	he = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	cM = cK
	cN = cL
	cO = base.B2i32(he&64 == 0)
bW:
	if cO != 0 {
		goto bX
	}
	cP = 1
bY:
	if cP != 0 {
		goto bZ
	}
b0:
	hh = m.G1
	if hh == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hr = m.G1
	if hr == 1 {
		i = aA
		j = t
		k = aB
		l = e
		n = 5
		goto a
	}
	h = cV
	goto ar
bM:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 24
	gP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	gR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bq = gQ
	aC = gV
	aD = gR
	aE = gS
	cD = gT
	cE = gU
	goto bN
u:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cU
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bt
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	cV = 0
	goto t
bO:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	br = g2
	goto bP
bQ:
	g4 = m.G0
	bs = g4 - 16
	m.G0 = bs
	cF = 12
	g5 = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+cF)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+328)))
	aF = g7
	aG = bs
	bt = bs + cF
	goto bR
bS:
	cH = 1
	m.StepsLeft = b - 1
	g9 = Fn5539(m, aF, aC, aD, cH, aE, bt)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cH {
		cR = aF
		cS = aD
		cT = aE
		cU = 0
		goto u
	}
	u = g9
	goto bT
bU:
	cM = aD
	cN = aE
	cO = aC
	goto bW
j:
	aI = int32(uint32(cI-12) >> 2)
	bu = 127
	hd = base.B2i32(uint32(aI) < uint32(bu))
	if uint32(aI) < uint32(bu) {
		goto b2
	}
	cJ = bu
b3:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = cJ<<19 | 1610612736
	cK = hd
	cL = aI
	goto bV
b2:
	cJ = aI
	goto b3
bX:
	cP = hb
	goto bY
bZ:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(br == 1) != 0 {
		goto b4
	}
b5:
	goto b0
b4:
	m.StepsLeft = b - 1
	Fn5540(m, u)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hg = m.G1
	if hg == cQ {
		cR = u
		cS = cM
		cT = cN
		cU = cQ
		goto u
	}
	goto b5
b1:
	m.G0 = aG + 16
	cV = u
	goto t
as:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = -4503599627370496
	ht = base.B2i32(h == 0)
	if h == 0 {
		y = ht
		w = h
		goto b
	}
	cW = h & 3
	if cW != 0 {
		y = cW
		w = h
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cY = base.B2i32(cX&8 == 0)
	if cX&8 == 0 {
		bC = cY
		aS = h
		goto aA
	}
	y = cY
	w = h
	goto b
au:
	c1 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c1
	hv = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = c1
	aK = hv
	goto av
aw:
	bv = 0
	hx = m.G1
	if hx == 2 {
		goto b6
	}
	bw = aJ
	aL = aK
	aM = 4
	aN = 20
	c2 = bv
	c3 = bv
b7:
	hI = m.G1
	if hI == 2 {
		goto b8
	}
	bx = bv
b9:
	hP = m.G1
	if hP == 0 {
		goto ca
	}
	aO = bw
	aP = c2
	bz = c3
cb:
	hU = m.G1
	c5 = 0
	if base.B2i32(hU == c5)|base.B2i32(bx == c5) != 0 {
		goto cc
	}
	v = aO
cd:
	hX = m.G1
	hY = m.G1
	if hY != 0 {
		goto ce
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if v&3 != 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aQ&31 != 26 {
		goto k
	}
	if aQ&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ & -131078
	c9 = aQ
	da = c7
cf:
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	db = c9
	dc = da
	dd = base.B2i32(h0&64 == 0)
cg:
	if dd != 0 {
		goto ch
	}
	de = 1
ci:
	if de != 0 {
		goto cj
	}
ck:
	h3 = m.G1
	if h3 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	id = m.G1
	if id == 1 {
		i = aJ
		j = t
		k = aK
		l = e
		n = 6
		goto a
	}
	o = dk
	goto ax
b6:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 24
	hB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(F)))
	hD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bw = hC
	aL = hH
	aM = hD
	aN = hE
	c2 = hF
	c3 = hG
	goto b7
w:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = dj
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bz
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 24
	dk = 0
	goto v
b8:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	bx = hO
	goto b9
ca:
	hQ = m.G0
	by = hQ - 16
	m.G0 = by
	c4 = 12
	hR = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR+c4)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS+328)))
	aO = hT
	aP = by
	bz = by + c4
	goto cb
cc:
	c6 = 1
	m.StepsLeft = b - 1
	hV = Fn5539(m, aO, aL, aM, c6, aN, bz)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == c6 {
		dg = aO
		dh = aM
		di = aN
		dj = 0
		goto w
	}
	v = hV
	goto cd
ce:
	db = aM
	dc = aN
	dd = aL
	goto cg
k:
	aR = int32(uint32(c7-12) >> 2)
	bA = 127
	hZ = base.B2i32(uint32(aR) < uint32(bA))
	if uint32(aR) < uint32(bA) {
		goto cm
	}
	c8 = bA
cn:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = c8<<19 | 1610612736
	c9 = hZ
	da = aR
	goto cf
cm:
	c8 = aR
	goto cn
ch:
	de = hX
	goto ci
cj:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(bx == 1) != 0 {
		goto co
	}
cp:
	goto ck
co:
	m.StepsLeft = b - 1
	Fn5540(m, v)
	a = m.M
	b = m.StepsLeft
	df = 1
	h2 = m.G1
	if h2 == df {
		dg = v
		dh = db
		di = dc
		dj = df
		goto w
	}
	goto cp
cl:
	m.G0 = aP + 16
	dk = v
	goto v
ay:
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 9218868437227405312
	ig = base.B2i32(o == 0)
	if o == 0 {
		y = ig
		w = o
		goto b
	}
	dl = o & 3
	if dl != 0 {
		y = dl
		w = o
		goto b
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bB = ih & 8
	if bB != 0 {
		y = bB
		w = o
		goto b
	}
	dm = bB
	goto az
aB:
	m.StepsLeft = b - 1
	Fn10498(m, aS)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		i = bC
		j = t
		k = aS
		l = e
		n = 7
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	goto aE
aG:
	m.G0 = q + 16
	m.StepsLeft = b
	return t
aI:
	in = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = in
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4979(m, aT, 25297834, 0)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		i = aT
		j = bD
		k = bE
		l = e
		n = 8
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	is = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = is
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4979(m, aW, 25341510, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		i = aW
		j = aU
		k = aV
		l = e
		n = 9
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bH = 0
	ix = m.G1
	if ix == 2 {
		goto cq
	}
	bI = bG
	p = 1
	ds = bH
	dt = bH
cr:
	iG = m.G1
	if iG == 2 {
		goto cs
	}
	bJ = bH
ct:
	iN = m.G1
	if iN == 0 {
		goto cu
	}
	aY = ds
	X = dt
cv:
	iP = m.G1
	if iP == 0 {
		goto cw
	}
	a0 = aY
cx:
	iS = m.G1
	dw = 0
	if base.B2i32(iS == dw)|base.B2i32(bJ == dw) != 0 {
		goto cy
	}
	bL = p
cz:
	iV = m.G1
	if iV == 0 {
		bN = bL
		dz = a0
		goto cA
	}
	bM = bL
	dx = a0
cB:
	iW = m.G1
	if iW == 0 {
		goto cC
	}
	dy = bM
cD:
	bN = dy
	dz = dx
cA:
	iY = m.G1
	if iY == 0 {
		goto cE
	}
	bO = dz
cF:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(bJ == 1) != 0 {
		goto cG
	}
cH:
	i3 = m.G1
	if i3 == 0 {
		goto cI
	}
cJ:
	jd = m.G1
	if jd == 1 {
		i = dq
		j = bG
		k = dr
		l = e
		n = 10
		goto a
	}
	goto aT
cq:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 16
	iB = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aX)))
	iD = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bI = iC
	p = iF
	ds = iD
	dt = iE
	goto cr
x:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = dD
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = X
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 16
	goto cJ
cs:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	bJ = iM
	goto ct
cu:
	iO = m.G0
	du = iO - 16
	m.G0 = du
	aY = base.B2i32(p&255 == 14)
	X = du
	goto cv
cw:
	if aY != 0 {
		aZ = aY
		goto l
	}
	iQ = base.B2i32(p == 0)
	if p == 0 {
		aZ = iQ
		goto l
	}
	dv = p & 3
	if dv != 0 {
		aZ = dv
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(p)))
	bK = iR&31 - 4
	switch bK {
	case 0, 16:
		aZ = bK
	default:
		bM = p
		dx = bK
		goto cB
	}
l:
	a0 = aZ
	goto cx
cy:
	m.StepsLeft = b - 1
	iT = Fn7535(m, p)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		dB = p
		dC = a0
		dD = 0
		goto x
	}
	bL = iT
	goto cz
cC:
	m.StepsLeft = b - 1
	iX = Fn7518(m, bM)
	a = m.M
	b = m.StepsLeft
	dy = iX
	goto cD
cE:
	iZ = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	i0 = Fn7518(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	bO = iZ
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn4979(m, bO, 25385388, X)
	a = m.M
	b = m.StepsLeft
	dA = 1
	i2 = m.G1
	if i2 == dA {
		dB = bN
		dC = bO
		dD = dA
		goto x
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cz, cA, cB, cC, cD, j, cE, cF, cG, cH, cI, cJ, cK, cL, c int32
	var e, aB, X, aC, aD, aE, aF, cM, cN, cO, cP, cQ, cR, cS, i, cT int32
	var bh, cU, cV, aG, cW, bi, bj, C, bk, aH, cX, bl, bm, bn, bo, bp int32
	var D, bq, aI, cY, br, bs, k, aJ, E, aK, f, h, cZ, aL, c0, c1 int32
	var c2, c3, c4, Y, c5, c6, c7, c8, g, w, bt, bu, c9, da, db, dc int32
	var dd, de, df, bv, dg, aM, dh, bw, aN, di, bx, by, bz, Z, aO, dj int32
	var bA, dk, dl, aP, dm, dn, do, bB, dp, bC, bD, dq, dr, ds, dt, du int32
	var dv, dw, aa, dx, dy, dz, L, bE, dA, d, dB, dC, N, bF, dD, aQ int32
	var dE, dF, dG, dH, dI, ab, dJ, dK, dL, dM, x, y, bG, bH, dN, dO int32
	var dP, dQ, dR, dS, dT, aR, dU, bI, dV, aS, bJ, dW, bK, dX, bL, bM int32
	var bN, ac, aT, aU, dY, bO, dZ, d0, ad, d1, aV, d2, d3, bP, bQ, d4 int32
	var d5, d6, d7, d8, d9, ae, ea, eb, ec, bR, ed, af, ee, ag, ef, eg int32
	var eh, ei, ej, ah, ek, el, em, en, z, ai, bS, bT, eo, ep, eq, er int32
	var es, et, eu, F, ev, ew, bU, ex, bV, aW, bW, O, ey, bX, ez, aj int32
	var eA, ak, eB, bY, eC, aX, eD, eE, bZ, eF, al, eG, eH, eI, eJ, aY int32
	var eK, eL, eM, aZ, eN, eO, eP, P, Q, eQ, eR, eS, eT, eU, eV, am int32
	var eW, eX, eY, eZ, e0, G, e1, b0, e2, e3, b1, b2, e4, e5, b3, b4 int32
	var b5, b6, b7, b8, a0, b9, A, R, S, H, e6, ca, e7, T, e8, e9 int32
	var fa, fb, fc, I, fd, fe, ff, fg, fh, fi, a1, an, a2, cb, cc, cd int32
	var fj, fk, fl, fm, fn, fo, fp, ce, fq, fr, a3, fs, ft, cf, cg, ao int32
	var a4, a5, a6, a7, fu, ch, ci, fv, fw, cj, fx, fy, fz, fA, fB, fC int32
	var fD, J, fE, fF, fG, ck, fH, ap, fI, aq, fJ, fK, fL, fM, fN, ar int32
	var fO, fP, fQ, fR, B, as, cl, cm, fS, fT, fU, fV, fW, fX, fY, K int32
	var fZ, f0, cn, f1, co, a8, cp, U, f2, cq, f3, at, f4, au, f5, cr int32
	var f6, a9, f7, f8, cs, f9, av, ga, gb, gc, gd, ba, ge, gf, gg, bb int32
	var gh, gi, gj, V, W, gk, gl, gm, gn, gp, gq, aw, gr, gs, gt, gu int32
	var gv, bc, bd, ax, gw, ct, gx, cu, cv, ay, be, gy, gz, gA, az, cw int32
	var gB, cx, bf, gC, bg, gD, gE, gF, aA, cy, gG, l, n, o, p, q int32
	var r, s, t, gH, gI, gJ, gK, gL, gM, u, gN, gO, gP int32
	v = 0
	cz = m.G1
	if cz == 2 {
		goto x
	}
	c = l0
	e = l1
	aB = v
	X = v
	aC = v
	aD = v
	aE = v
	aF = v
y:
	cM = m.G1
	if cM == 2 {
		goto z
	}
	i = v
A:
	cT = m.G1
	bh = 0
	if base.B2i32(cT == bh)|base.B2i32(i == bh) != 0 {
		goto B
	}
	aG = aB
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	k = aG
	aJ = X
	E = aC
	aK = aD
	f = aE
	h = aF
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	d = aJ
G:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto H
	}
	N = base.B2i32(d&67108864 == 0)
I:
	if N != 0 {
		goto J
	}
	bF = 1
K:
	if bF != 0 {
		goto L
	}
	G = e
M:
	e1 = m.G1
	if e1 == 0 {
		goto N
	}
	A = G
	R = k
	S = E
	H = N
O:
	e6 = m.G1
	if R != 0 {
		goto P
	}
	ca = 1
Q:
	if ca != 0 {
		goto R
	}
	cx = R
	bf = H
S:
	gC = m.G1
	if gC != 0 {
		goto T
	}
	bg = bf + 12
U:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(i == 7) != 0 {
		goto V
	}
W:
	gF = m.G1
	if gF == 0 {
		goto X
	}
m:
	m.StepsLeft = b
	return
x:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 32
	cD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cE
	e = cL
	aB = cF
	X = cG
	aC = cH
	aD = cI
	aE = cJ
	aF = cK
	goto y
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = t
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 32
	m.StepsLeft = b
	return
z:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	i = cS
	goto A
B:
	m.StepsLeft = b - 1
	cU = Fn10614(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		l = e
		n = aB
		o = X
		p = aC
		q = aD
		r = aE
		s = aF
		t = 0
		goto a
	}
	aG = cU
	goto C
D:
	if aG == 0 {
		goto m
	}
	bi = 0
	bj = base.B2i32(e == bi) | base.B2i32(e&3 != bi)
	if bj != 0 {
		aH = X
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&31 != 26 {
		aH = C
		goto e
	}
	if C&127002 == 53274 {
		aH = C
		goto e
	}
	if C&131072 != 0 {
		goto Y
	}
	bk = 1610612736
Z:
	bl = C
	bm = bk
aa:
	bn = 0
	bo = base.B2i32(c&3 != bn)
	bp = bo | base.B2i32(c == bn)
	if bp != 0 {
		aI = bl
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&31 != 26 {
		aI = D
		goto f
	}
	if D&127002 == 53274 {
		aI = D
		goto f
	}
	if D&131072 != 0 {
		goto ab
	}
	bq = 1610612736
ac:
	br = D
	bs = bq
ad:
	k = bs
	aJ = br
	E = bj
	aK = bo
	f = bp
	h = bm
	goto E
e:
	cX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bl = aH
	bm = cX
	goto aa
Y:
	bk = 1879048193
	goto Z
f:
	cY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	br = aI
	bs = cY
	goto ad
ab:
	bq = 1879048193
	goto ac
F:
	aL = 0
	c0 = m.G1
	if c0 == 2 {
		goto ae
	}
	g = k
	w = h
	bt = aL
	bu = aL
af:
	c9 = m.G1
	if c9 == 2 {
		goto ag
	}
	bv = aL
ah:
	dg = m.G1
	if dg != 0 {
		goto ai
	}
	aM = g & 67108864
aj:
	dh = m.G1
	if dh == 0 {
		goto ak
	}
	aN = aM
al:
	di = m.G1
	if di == 0 {
		goto am
	}
	Z = aN
	aO = bu
an:
	dj = m.G1
	bA = 0
	if base.B2i32(dj == bA)|base.B2i32(bv == bA) != 0 {
		goto ao
	}
	aP = Z
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
ar:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	bC = g
at:
	bD = bC
au:
	dq = m.G1
	if dq == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = 1
	dA = m.G1
	if dA == bE {
		l = e
		n = k
		o = aJ
		p = E
		q = aK
		r = f
		s = h
		t = bE
		goto a
	}
	d = L
	goto G
ae:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g = c5
	w = c6
	bt = c7
	bu = c8
	goto af
aw:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aO
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	L = 0
	goto b
ag:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bv = df
	goto ah
ai:
	aM = bt
	goto aj
ak:
	if aM != 0 {
		bD = g
		goto au
	}
	if w&67108864 == 0 {
		aN = base.B2i32(w&268435456 == 0)
		goto al
	}
	if g&268435456 != 0 {
		goto ax
	}
	bw = 67108864
ay:
	L = g&1677197312 | bw
	goto b
ax:
	bw = 335544321
	goto ay
am:
	if aN != 0 {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	by = 524287
	bz = 20
	Z = w&by*bz + bx
	aO = bx + g&by*bz
	goto an
ao:
	m.StepsLeft = b - 1
	dk = Fn9247(m, aO, Z)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aw
	}
	aP = dk
	goto ap
aq:
	if aP != 0 {
		goto az
	}
	if g&268435456 != 0 {
		goto aA
	}
	bB = 67108864
aB:
	L = (g|w)&1677197312 | bB
	goto b
az:
	dn = *(*int32)(unsafe.Add(a, _consts[65]))
	do = base.I32_div_s(aP-dn, int32(20))
	L = do | g&1677197312
	goto b
aA:
	bB = 335544321
	goto aB
as:
	bC = g&2079850496 | w&524287
	goto at
av:
	L = bD
	goto b
H:
	N = aK
	goto I
J:
	bF = dB
	goto K
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 2) != 0 {
		goto aC
	}
	af = e
aD:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 3) != 0 {
		goto aE
	}
aF:
	e0 = m.G1
	if e0 == 0 {
		goto aG
	}
	G = af
	goto M
aC:
	aQ = 0
	dE = m.G1
	if dE == 2 {
		goto aH
	}
	x = c
	y = e
	bG = aQ
	bH = aQ
aI:
	dN = m.G1
	if dN == 2 {
		goto aJ
	}
	aR = aQ
aK:
	dU = m.G1
	if dU == 0 {
		goto aL
	}
	aT = bG
	aU = bH
aM:
	dY = m.G1
	bO = 0
	if base.B2i32(dY == bO)|base.B2i32(aR == bO) != 0 {
		goto aN
	}
	ad = x
aO:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aR == 1) != 0 {
		goto aP
	}
aQ:
	d3 = m.G1
	if d3 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ed = m.G1
	if ed == 1 {
		l = e
		n = k
		o = d
		p = E
		q = N
		r = f
		s = h
		t = 2
		goto a
	}
	af = bR
	goto aD
aH:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	x = dJ
	y = dM
	bG = dK
	bH = dL
	goto aI
o:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bQ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bP
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aU
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	bR = 0
	goto n
aJ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aR = dT
	goto aK
aL:
	bI = 0
	if y != 0 {
		goto aS
	}
	bL = bI
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if bM&256 == 0 {
		ac = bI
		goto g
	}
	bN = 1
	if x == 0 {
		ac = bN
		goto g
	}
	if x&3 != 0 {
		ac = bN
		goto g
	}
	ac = base.B2i32(bM&30 != 2)
g:
	aT = bL
	aU = ac
	goto aM
aS:
	dV = *(*int32)(unsafe.Add(a, _consts[65]))
	if y&3 != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if aS&31 != 26 {
		goto h
	}
	if aS&127002 == 53274 {
		goto h
	}
	if aS&131072 != 0 {
		goto aU
	}
	bJ = 1610612736
aV:
	bK = bJ
aW:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dV+bK&524287*20+16))))
	bL = dX
	goto aT
h:
	dW = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bK = dW
	goto aW
aU:
	bJ = 1879048193
	goto aV
aN:
	m.StepsLeft = b - 1
	dZ = Fn6126(m, x, 67108864, aT, aU)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bP = x
		bQ = 0
		goto o
	}
	ad = dZ
	goto aO
aP:
	aV = 1
	m.StepsLeft = b - 1
	Fn10591(m, y, 4899, ad, aV)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == aV {
		bP = ad
		bQ = aV
		goto o
	}
	goto aQ
aR:
	bR = ad
	goto n
aE:
	ag = 0
	ef = m.G1
	if ef == 2 {
		goto aX
	}
	z = c
	ai = af
	bS = ag
	bT = ag
aY:
	eo = m.G1
	if eo == 2 {
		goto aZ
	}
	F = ag
a0:
	ev = m.G1
	if ev == 0 {
		goto a1
	}
	aW = bS
	bW = ag
	O = bT
a2:
	ey = m.G1
	if ey == 0 {
		goto a3
	}
	aj = aW
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	ak = aj
a6:
	eB = m.G1
	bY = 0
	if base.B2i32(eB == bY)|base.B2i32(F == bY) != 0 {
		goto a7
	}
a8:
	aX = ak
a9:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(F == 1) != 0 {
		goto ba
	}
	al = aX
bb:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	eI = m.G1
	if eI == 0 {
		goto be
	}
	aY = al
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(F == 3) != 0 {
		goto bg
	}
	aZ = aY
bh:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(F == 4) != 0 {
		goto bi
	}
i:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
p:
	eZ = m.G1
	if eZ == 1 {
		l = af
		n = k
		o = d
		p = E
		q = N
		r = f
		s = h
		t = 3
		goto a
	}
	goto aF
aX:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(ah)))
	el = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	en = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = ek
	ai = el
	bS = em
	bT = en
	goto aY
c:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = Q
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = O
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	goto p
aZ:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	F = eu
	goto a0
a1:
	ew = m.G0
	bU = ew - 16
	m.G0 = bU
	ex = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = ex & 31
	aW = bV
	bW = base.B2i32(12 < uint32(bV))
	O = bU
	goto a2
a3:
	if bW == 0 {
		goto bk
	}
bl:
	ez = *(*int32)(unsafe.Add(a, _consts[45]))
	aj = ez
	goto a4
bk:
	bX = int32(1) << (uint(aW) % 32) & 4622
	if bX != 0 {
		aY = bX
		goto bf
	}
	goto bl
a5:
	if aj != 0 {
		aX = aj
		goto a9
	}
	ak = O + 12
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn11374(m, ak)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		P = ak
		Q = 0
		goto c
	}
	goto a8
ba:
	m.StepsLeft = b - 1
	eE = Fn10567(m, z)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eF = m.G1
	if eF == bZ {
		P = aX
		Q = bZ
		goto c
	}
	al = eE
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10577(m, z, ai, al)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		P = al
		Q = 2
		goto c
	}
	goto bd
be:
	eJ = *(*int32)(unsafe.Add(a, _consts[45]))
	if eJ != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11378(m, O+12)
	a = m.M
	b = m.StepsLeft
	goto i
bg:
	m.StepsLeft = b - 1
	eL = Fn10567(m, z)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		P = aY
		Q = 3
		goto c
	}
	aZ = eL
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn10577(m, z, ai, aZ)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		P = aZ
		Q = 4
		goto c
	}
	goto i
bj:
	m.G0 = O + 16
	goto p
aG:
	m.StepsLeft = b
	return
N:
	if E != 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b0&31 != 26 {
		goto q
	}
	if b0&127002 != 53274 {
		goto bm
	}
q:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(G+11))))
	if e2&96 == 0 {
		b1 = G
		goto bn
	}
bm:
	e3 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	b1 = e3
bn:
	if f != 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&31 != 26 {
		goto r
	}
	if b2&127002 != 53274 {
		goto s
	}
r:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if e4&96 != 0 {
		goto s
	}
	b3 = c
bo:
	b4 = int32(uint32(k)>>19) & 127
	b5 = *(*int32)(unsafe.Add(a, _consts[65]))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+k&524287*20+17))))
	if uint32(b6) < uint32(b4) {
		goto bp
	}
	b7 = b6
bq:
	b8 = int32(uint32(d)>>19) & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+d&524287*20+17))))
	if uint32(a0) < uint32(b8) {
		goto br
	}
	b9 = a0
bs:
	A = b1 + 12
	R = base.B2i32(uint32(b9) <= uint32(b7))
	S = a0
	H = b3
	goto O
s:
	e5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b3 = e5
	goto bo
bp:
	b7 = b4
	goto bq
br:
	b9 = b8
	goto bs
P:
	ca = e6
	goto Q
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(i == 4) != 0 {
		goto bt
	}
	ap = R
bu:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(i == 5) != 0 {
		goto bv
	}
bw:
	gv = m.G1
	if gv == 0 {
		goto bx
	}
	ay = ap
	be = H
by:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(i == 6) != 0 {
		goto bz
	}
bA:
	gA = m.G1
	if gA == 0 {
		goto bB
	}
	cx = ay
	bf = be
	goto S
bt:
	T = 0
	e8 = m.G1
	if e8 == 2 {
		goto bC
	}
	a1 = c
	an = d
	a2 = T
	cb = T
	cc = T
	cd = T
bD:
	fj = m.G1
	if fj == 2 {
		goto bE
	}
	ce = T
bF:
	fq = m.G1
	if fq == 0 {
		goto bG
	}
	ao = an
	a4 = a2
	a5 = cb
	a6 = cc
	a7 = cd
bH:
	fu = m.G1
	ch = 0
	if base.B2i32(fu == ch)|base.B2i32(ce == ch) != 0 {
		goto bI
	}
	cj = ao
bJ:
	fx = m.G1
	if fx == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fH = m.G1
	if fH == 1 {
		l = A
		n = R
		o = d
		p = S
		q = H
		r = f
		s = h
		t = 4
		goto a
	}
	ap = ck
	goto bu
bC:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 24
	fc = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+20))
	a1 = fd
	an = fe
	a2 = ff
	cb = fi
	cc = fg
	cd = fh
	goto bD
bL:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = a5
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	ck = 0
	goto t
bE:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ce = fp
	goto bF
bG:
	fr = m.G0
	a3 = fr - 16
	m.G0 = a3
	fs = *(*int32)(unsafe.Add(a, _consts[65]))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+an&524287*20+17))))
	m.StepsLeft = b - 1
	cf = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cf
	if a2 != 0 {
		goto bM
	}
	cg = 53274
bN:
	ao = an & -1610612737
	a4 = cg
	a5 = cf
	a6 = a3
	a7 = ft<<2 + 12
	goto bH
bM:
	cg = 53530
	goto bN
bI:
	ci = 1
	m.StepsLeft = b - 1
	fv = Fn5538(m, a5, a1, a4, ao, ci, a7)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == ci {
		goto bL
	}
	cj = fv
	goto bJ
bK:
	m.G0 = a6 + 16
	ck = cj
	goto t
bv:
	aq = 0
	fJ = m.G1
	if fJ == 2 {
		goto bO
	}
	B = c
	as = ap
	cl = aq
	cm = aq
bP:
	fS = m.G1
	if fS == 2 {
		goto bQ
	}
	K = aq
bR:
	fZ = m.G1
	if fZ == 0 {
		goto bS
	}
	a8 = cl
	cp = aq
	U = cm
bT:
	f2 = m.G1
	if f2 == 0 {
		goto bU
	}
	at = a8
bV:
	f4 = m.G1
	if f4 == 0 {
		goto bW
	}
	au = at
bX:
	f5 = m.G1
	cr = 0
	if base.B2i32(f5 == cr)|base.B2i32(K == cr) != 0 {
		goto bY
	}
bZ:
	a9 = au
b0:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(K == 1) != 0 {
		goto b1
	}
	av = a9
b2:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(K == 2) != 0 {
		goto b3
	}
b4:
	gc = m.G1
	if gc == 0 {
		goto b5
	}
	ba = av
b6:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(K == 3) != 0 {
		goto b7
	}
	bb = ba
b8:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(K == 4) != 0 {
		goto b9
	}
j:
	gj = m.G1
	if gj == 0 {
		goto ca
	}
u:
	gu = m.G1
	if gu == 1 {
		l = A
		n = ap
		o = d
		p = S
		q = H
		r = f
		s = h
		t = 5
		goto a
	}
	goto bw
bO:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	B = fO
	as = fP
	cl = fQ
	cm = fR
	goto bP
d:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = W
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = B
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = U
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 16
	goto u
bQ:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	K = fY
	goto bR
bS:
	f0 = m.G0
	cn = f0 - 16
	m.G0 = cn
	f1 = *(*int32)(unsafe.Add(a, uint32(B)))
	co = f1 & 31
	a8 = co
	cp = base.B2i32(12 < uint32(co))
	U = cn
	goto bT
bU:
	if cp == 0 {
		goto cb
	}
cc:
	f3 = *(*int32)(unsafe.Add(a, _consts[45]))
	at = f3
	goto bV
cb:
	cq = int32(1) << (uint(a8) % 32) & 4622
	if cq != 0 {
		ba = cq
		goto b6
	}
	goto cc
bW:
	if at != 0 {
		a9 = at
		goto b0
	}
	au = U + 12
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn11374(m, au)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		V = au
		W = 0
		goto d
	}
	goto bZ
b1:
	m.StepsLeft = b - 1
	f8 = Fn10567(m, B)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f9 = m.G1
	if f9 == cs {
		V = a9
		W = cs
		goto d
	}
	av = f8
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn10577(m, B, as, av)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		V = av
		W = 2
		goto d
	}
	goto b4
b5:
	gd = *(*int32)(unsafe.Add(a, _consts[45]))
	if gd != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11378(m, U+12)
	a = m.M
	b = m.StepsLeft
	goto j
b7:
	m.StepsLeft = b - 1
	gf = Fn10567(m, B)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		V = ba
		W = 3
		goto d
	}
	bb = gf
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn10577(m, B, as, bb)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		V = bb
		W = 4
		goto d
	}
	goto j
ca:
	m.G0 = U + 16
	goto u
bx:
	if f != 0 {
		ax = H
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = base.B2i32(bc&31 != 26)
	if bc&31 != 26 {
		ax = bd
		goto v
	}
	if bc&127002 != 53274 {
		ct = bd
		goto w
	}
	ax = bd
v:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if gw&96 != 0 {
		ct = ax
		goto w
	}
	cu = ax
	cv = c
cd:
	ay = cv + 12
	be = cu
	goto by
w:
	gx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cu = ct
	cv = gx
	goto cd
bz:
	m.StepsLeft = b - 1
	Fn9248(m, c, ay, d, A, h)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		l = A
		n = ay
		o = d
		p = S
		q = be
		r = f
		s = h
		t = 6
		goto a
	}
	goto bA
bB:
	if f != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 26 {
		goto k
	}
	if az&127002 == 53274 {
		goto k
	}
	if d&268435456 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az & -131078
	m.StepsLeft = b
	return
k:
	cw = c + 8
	gB = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = d&-1744306177 | gB&66584576 | 1073741824
	m.StepsLeft = b
	return
ce:
	*(*int32)(unsafe.Add(a, uint32(c))) = az | 131072
	m.StepsLeft = b
	return
T:
	bg = cx
	goto U
V:
	m.StepsLeft = b - 1
	Fn9248(m, c, bg, d, A, h)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		l = A
		n = bg
		o = d
		p = S
		q = bf
		r = f
		s = h
		t = 7
		goto a
	}
	goto W
X:
	if f != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 26 {
		goto l
	}
	if aA&127002 == 53274 {
		goto l
	}
	if d&268435456 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA & -131078
	m.StepsLeft = b
	return
l:
	cy = c + 8
	gG = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = gG&1677197312 | d&-1744306177
	goto m
cf:
	*(*int32)(unsafe.Add(a, uint32(c))) = aA | 131072
	m.StepsLeft = b
	return
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aM, aN, aO, aP, aQ, f, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, e, j, g, n, o, p, af, ag, ah, X, ai, Y, a3 int32
	var a4, a5, a6, a7, a8, a9, t, ba, bb, bc, aj, u, v, i, r, bd int32
	var ak, be, bf, w, bg, x, bh, B, bi, al, bj, Z, bk, am, C, k int32
	var bl, an, bm, bn, aa, bo, D, E, bp, F, G, bq, ao, ab, ap, y int32
	var H, I, J, ac, br, bs, bt, d, bu, aq, ar, as, at, au, bv, av int32
	var bw, aw, ax, bx, by, z, ad, s, l, K, bz, bA, ay, az, aA, L int32
	var N, bB, bC, bD, c, bE, aB, aC, bF, aD, bG, aE, bH, bI, aF, bJ int32
	var bK, O, ae, bL, A, aG, aH, aI, aJ, bM, P, Q, R, S, T, U int32
	var V, W, bN, bO, bP, bQ, bR, bS, h, bT, bU, bV int32
	var aK, bW, bX, bY, bZ, b0, aL, b1, b2, b3, b4 int64
	q = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	e = l0
	j = l1
	g = l2
	n = l3
	o = l4
	p = l5
	af = q
	ag = q
	ah = q
	X = q
	ai = q
	Y = q
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	t = q
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	u = af
	v = ag
	i = ah
	r = ai
m:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(t == ak) != 0 {
		goto n
	}
	w = X
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	x = base.B2i32(w == 0)
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	B = w
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
u:
	Z = B
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	C = u
	k = v
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	y = j
	H = C
	I = k
	J = i
	ac = r
z:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
	d = I
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	z = y
	ad = H
	s = d
	l = J
	K = ac
f:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	L = z
	N = ad
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
	c = N
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	aG = g
	aH = l
I:
	aI = aG
	aJ = aH
J:
	bM = m.G1
	if bM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 48
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aR
	j = a2
	g = aS
	n = aT
	o = aU
	p = aV
	af = aW
	ag = aX
	ah = aY
	X = aZ
	ai = a0
	Y = a1
	goto i
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = W
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = V
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 48
	m.StepsLeft = b
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	t = a9
	goto k
l:
	bb = *(*int32)(unsafe.Add(a, uint32(e+84)))
	bc = *(*int32)(unsafe.Add(a, uint32(e+80)))
	if j == 148 {
		goto L
	}
	aj = 23
M:
	u = aj
	v = base.B2i32(j == 3665)
	i = bb
	r = bc
	goto m
L:
	aj = 22
	goto M
n:
	m.StepsLeft = b - 1
	be = Fn7873(m, e, g)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		P = j
		Q = u
		R = v
		S = i
		T = X
		U = r
		V = Y
		W = 0
		goto a
	}
	w = be
	goto o
p:
	x = Y
	goto q
r:
	if x != 0 {
		Z = w
		goto v
	}
	B = w + 4
	goto s
t:
	m.StepsLeft = b - 1
	Fn7713(m, e, B, 25232809)
	a = m.M
	b = m.StepsLeft
	al = 1
	bj = m.G1
	if bj == al {
		P = j
		Q = u
		R = v
		S = i
		T = B
		U = r
		V = x
		W = al
		goto a
	}
	goto u
w:
	if v != 0 {
		goto N
	}
	am = u
O:
	C = base.B2i32(g == 0)
	k = am
	goto x
N:
	am = 22
	goto O
y:
	if C != 0 {
		z = j
		ad = C
		s = k
		l = i
		K = r
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = base.B2i32(k != int32(uint32(an)>>8)&127)
	if k != int32(uint32(an)>>8)&127 {
		z = j
		ad = bm
		s = k
		l = i
		K = r
		goto f
	}
	if g != r {
		goto c
	}
	if i == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != int32(uint32(bn)>>8)&127 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if aa == 0 {
		goto P
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if k != int32(uint32(bo)>>8)&127 {
		F = aa
		G = i
		goto d
	}
c:
	D = g
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if E == 0 {
		goto R
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if k == int32(uint32(bp)>>8)&127 {
		D = E
		goto Q
	}
	F = E
	G = D
d:
	bq = *(*int32)(unsafe.Add(a, uint32(e+204)))
	ao = 22
	if j == 148 {
		goto S
	}
	ab = 23
T:
	if j == 3665 {
		goto U
	}
	ap = ab
V:
	y = ap
	H = F
	I = bq
	J = G
	ac = ab
	goto z
P:
	F = 0
	G = i
	goto d
R:
	F = 0
	G = D
	goto d
S:
	ab = ao
	goto T
U:
	ap = ao
	goto V
A:
	m.StepsLeft = b - 1
	bs = Fn7305(m, I, y, 48, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		P = y
		Q = H
		R = I
		S = J
		T = Z
		U = ac
		V = x
		W = 2
		goto a
	}
	d = bs
	goto B
C:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aK
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aK
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y << 8 & 32512
	aq = 12
	ar = p + 8
	bW = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bX
	as = 28
	*(*int32)(unsafe.Add(a, uint32(d+as))) = n
	*(*int32)(unsafe.Add(a, uint32(d+24))) = H
	at = e + 208
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = au
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bv & 32767
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = 15
	*(*int32)(unsafe.Add(a, uint32(d))) = av | bw<<(uint(aw)%32)
	bY = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = bZ
	ax = J + as
	*(*int32)(unsafe.Add(a, uint32(ax))) = d
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av | bx<<(uint(aw)%32)
	b0 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(g+aq))) = b0
	*(*int32)(unsafe.Add(a, uint32(e+80))) = g
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	aI = g
	aJ = by
	goto J
D:
	bA = *(*int32)(unsafe.Add(a, uint32(e+204)))
	ay = 22
	if z == 148 {
		goto W
	}
	az = 23
X:
	if z == 3665 {
		goto Y
	}
	aA = az
Z:
	L = aA
	N = bA
	goto E
W:
	az = ay
	goto X
Y:
	aA = ay
	goto Z
F:
	m.StepsLeft = b - 1
	bC = Fn7305(m, N, L, 48, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		P = L
		Q = N
		R = s
		S = l
		T = Z
		U = K
		V = x
		W = 3
		goto a
	}
	c = bC
	goto G
H:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aL
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aL
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L << 8 & 32512
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = b2
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	aB = e + 208
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = bF & 32767
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = aD | bG<<(uint(aE)%32)
	b3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(e+80))) = c
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD | bH<<(uint(aE)%32)
	if n != K {
		goto e
	}
	if l == 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if s != int32(uint32(bI)>>8)&127 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if aF == 0 {
		A = l
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if s != int32(uint32(bJ)>>8)&127 {
		A = l
		goto b
	}
e:
	if n == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if s != int32(uint32(bK)>>8)&127 {
		goto g
	}
	O = n
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if ae == 0 {
		A = O
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if s == int32(uint32(bL)>>8)&127 {
		O = ae
		goto aa
	}
	A = O
b:
	aG = c
	aH = A
	goto I
g:
	A = c
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(e+84))) = aJ
	m.StepsLeft = b
	return aI
}
func Fn7966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cl, cm, cn, co, cp, j, cq, cr, cs, ct, e, d, aP, aQ, cu int32
	var cv, cw, cx, cy, cz, cA, k, cB, cC, N, l, cD, aR, aS, O, cE int32
	var aT, aU, cF, cG, aV, cH, cI, aW, aX, aY, P, n, aZ, Q, R, S int32
	var o, a0, p, q, T, U, r, cJ, V, s, a1, cK, cL, a2, W, t int32
	var a3, X, Y, Z, u, a4, v, w, aa, a5, cM, cN, a6, cO, cP, a7 int32
	var cQ, cR, a8, a9, ba, ab, x, bb, ac, ad, ae, y, bc, z, A, B int32
	var bd, cS, cT, be, cU, cV, bf, cW, cX, bg, cY, cZ, bh, bi, bj, af int32
	var C, bk, ag, ah, ai, D, bl, E, F, bm, bn, aj, bo, ak, al, c0 int32
	var bp, c1, c2, bq, c3, c4, am, an, br, c5, c6, bs, ao, bt, bu, bv int32
	var bw, ap, bx, aq, ar, c7, by, c8, c9, bz, da, db, as, at, bA, dc int32
	var dd, bB, au, bC, bD, av, bE, de, df, bF, aw, bG, ax, ay, dg, bH int32
	var dh, di, bI, dj, dk, az, aA, bJ, dl, dm, bK, aB, bL, bM, bN, dn int32
	var do, bO, bP, aC, bQ, aD, aE, dp, bR, dq, dr, bS, ds, dt, aF, aG int32
	var bT, du, dv, bU, aH, bV, bW, bX, dw, dx, c, f, g, dy, bY, aI int32
	var dz, dA, dB, dC, dD, bZ, dE, dF, b0, b1, dG, dH, dI, dJ, dK, dL int32
	var dM, b2, dN, dO, b3, dP, G, h, dQ, dR, b4, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, b5, d1, d2, d3, b6, d4, H, d5, aJ, d6, d7, d8 int32
	var d9, ea, b7, eb, ec, b8, b9, ed, ee, ef, eg, eh, ei, ej, ca, ek int32
	var el, cb, em, I, i, en, eo, cc, ep, eq, er, es, et, eu, ev, ew int32
	var ex, cd, ey, ez, eA, ce, cf, eB, aK, eC, eD, eE, eF, eG, eH, eI int32
	var cg, eJ, eK, aL, J, eL, eM, eN, eO, eP, eQ, eR, ch, eS, eT, ci int32
	var eU, cj, eV, eW, eX, eY, eZ, e0, e1, e2, ck, e3, e4, e5, e6, e7 int32
	var aM, aN, aO, e8, e9, fa, fb, fc, fd, K, fe, ff, fg int32
	L = 0
	cl = m.G1
	if cl == 2 {
		goto j
	}
	e = l0
	d = l1
	aP = L
	aQ = L
k:
	cu = m.G1
	if cu == 2 {
		goto l
	}
	k = L
m:
	cB = m.G1
	if cB == 0 {
		goto n
	}
	f = aP
	g = aQ
o:
	dy = m.G1
	bY = 0
	if base.B2i32(dy == bY)|base.B2i32(k == bY) != 0 {
		goto p
	}
	H = e
q:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aK = d
s:
	eC = m.G1
	if eC == 0 {
		goto t
	}
u:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	e7 = m.G1
	if e7 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = cq
	d = ct
	aP = cr
	aQ = cs
	goto k
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aO
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	m.StepsLeft = b
	return 0
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	k = cA
	goto m
n:
	cC = m.G0
	N = cC - 16
	m.G0 = N
	l = 0
	if e == d {
		c = l
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = 8
	aS = 127
	O = int32(uint32(cD)>>(uint(aR)%32)) & aS
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != int32(uint32(cE)>>(uint(aR)%32))&aS {
		goto y
	}
	switch O - 59 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
	case 9:
		goto E
	case 42:
		goto F
	case 50:
		goto G
	case 51:
		goto H
	case 52:
		goto I
	}
	f = O
	g = N
	goto o
a:
	m.G0 = N + 16
	m.StepsLeft = b
	return c
y:
	c = -1
	goto a
I:
	bX = 24
	dw = *(*int32)(unsafe.Add(a, uint32(e+bX)))
	dx = *(*int32)(unsafe.Add(a, uint32(d+bX)))
	c = base.B2i32(dw != dx)
	goto a
H:
	bO = 1
	bP = 24
	aC = *(*int32)(unsafe.Add(a, uint32(e+bP)))
	bQ = 8
	aD = *(*int32)(unsafe.Add(a, uint32(aC+bQ)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+bP)))
	dp = *(*int32)(unsafe.Add(a, uint32(aE+bQ)))
	if aD != dp {
		c = bO
		goto a
	}
	bR = 4
	dq = *(*int32)(unsafe.Add(a, uint32(aC+bR)))
	dr = *(*int32)(unsafe.Add(a, uint32(aE+bR)))
	if dq != dr {
		c = bO
		goto a
	}
	bS = 12
	ds = *(*int32)(unsafe.Add(a, uint32(aC+bS)))
	dt = *(*int32)(unsafe.Add(a, uint32(aE+bS)))
	if aD != 0 {
		goto J
	}
K:
	bW = 0
L:
	c = base.B2i32(bW != 0)
	goto a
G:
	bN = 4
	dn = *(*int32)(unsafe.Add(a, uint32(e+bN)))
	do = *(*int32)(unsafe.Add(a, uint32(d+bN)))
	c = base.B2i32(dn != do)
	goto a
E:
	av = 1
	bE = 28
	de = *(*int32)(unsafe.Add(a, uint32(e+bE)))
	df = *(*int32)(unsafe.Add(a, uint32(d+bE)))
	if de != df {
		c = av
		goto a
	}
	bF = 24
	aw = *(*int32)(unsafe.Add(a, uint32(e+bF)))
	bG = 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw+bG)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+bF)))
	dg = *(*int32)(unsafe.Add(a, uint32(ay+bG)))
	if ax != dg {
		c = av
		goto a
	}
	bH = 4
	dh = *(*int32)(unsafe.Add(a, uint32(aw+bH)))
	di = *(*int32)(unsafe.Add(a, uint32(ay+bH)))
	if dh != di {
		c = av
		goto a
	}
	bI = 12
	dj = *(*int32)(unsafe.Add(a, uint32(aw+bI)))
	dk = *(*int32)(unsafe.Add(a, uint32(ay+bI)))
	if ax != 0 {
		goto M
	}
N:
	bM = 0
O:
	c = base.B2i32(bM != 0)
	goto a
F:
	bv = 1
	bw = 24
	ap = *(*int32)(unsafe.Add(a, uint32(e+bw)))
	bx = 8
	aq = *(*int32)(unsafe.Add(a, uint32(ap+bx)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+bw)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ar+bx)))
	if aq != c7 {
		c = bv
		goto a
	}
	by = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(ap+by)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ar+by)))
	if c8 != c9 {
		c = bv
		goto a
	}
	bz = 12
	da = *(*int32)(unsafe.Add(a, uint32(ap+bz)))
	db = *(*int32)(unsafe.Add(a, uint32(ar+bz)))
	if aq != 0 {
		goto P
	}
Q:
	bD = 0
R:
	c = base.B2i32(bD != 0)
	goto a
D:
	bm = 1
	bn = 24
	aj = *(*int32)(unsafe.Add(a, uint32(e+bn)))
	bo = 8
	ak = *(*int32)(unsafe.Add(a, uint32(aj+bo)))
	al = *(*int32)(unsafe.Add(a, uint32(d+bn)))
	c0 = *(*int32)(unsafe.Add(a, uint32(al+bo)))
	if ak != c0 {
		c = bm
		goto a
	}
	bp = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(aj+bp)))
	c2 = *(*int32)(unsafe.Add(a, uint32(al+bp)))
	if c1 != c2 {
		c = bm
		goto a
	}
	bq = 12
	c3 = *(*int32)(unsafe.Add(a, uint32(aj+bq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(al+bq)))
	if ak != 0 {
		goto S
	}
T:
	bu = 0
U:
	c = base.B2i32(bu != 0)
	goto a
C:
	B = 1
	bd = 28
	cS = *(*int32)(unsafe.Add(a, uint32(e+bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(d+bd)))
	if cS != cT {
		c = B
		goto a
	}
	be = 32
	cU = *(*int32)(unsafe.Add(a, uint32(e+be)))
	cV = *(*int32)(unsafe.Add(a, uint32(d+be)))
	if cU != cV {
		c = B
		goto a
	}
	bf = 36
	cW = *(*int32)(unsafe.Add(a, uint32(e+bf)))
	cX = *(*int32)(unsafe.Add(a, uint32(d+bf)))
	if cW != cX {
		c = B
		goto a
	}
	bg = 40
	cY = *(*int32)(unsafe.Add(a, uint32(e+bg)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d+bg)))
	if cY != cZ {
		c = B
		goto a
	}
	bh = 24
	bi = *(*int32)(unsafe.Add(a, uint32(e+bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+bh)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if C == 0 {
		E = af
		F = C
		goto c
	}
	if af != C {
		E = af
		F = C
		goto c
	}
	bk = 1
	ag = bi + bk
	ah = bj + bk
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if D == 0 {
		E = ai
		F = D
		goto c
	}
	bl = 1
	if ai == D {
		ag = ag + bl
		ah = ah + bl
		goto V
	}
	E = ai
	F = D
c:
	c = base.B2i32(F-E != 0)
	goto a
B:
	aa = 1
	a5 = 28
	cM = *(*int32)(unsafe.Add(a, uint32(e+a5)))
	cN = *(*int32)(unsafe.Add(a, uint32(d+a5)))
	if cM != cN {
		c = aa
		goto a
	}
	a6 = 32
	cO = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	cP = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	if cO != cP {
		c = aa
		goto a
	}
	a7 = 36
	cQ = *(*int32)(unsafe.Add(a, uint32(e+a7)))
	cR = *(*int32)(unsafe.Add(a, uint32(d+a7)))
	if cQ != cR {
		c = aa
		goto a
	}
	a8 = 24
	a9 = *(*int32)(unsafe.Add(a, uint32(e+a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+a8)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if x == 0 {
		z = ab
		A = x
		goto d
	}
	if ab != x {
		z = ab
		A = x
		goto d
	}
	bb = 1
	ac = a9 + bb
	ad = ba + bb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if y == 0 {
		z = ae
		A = y
		goto d
	}
	bc = 1
	if ae == y {
		ac = ac + bc
		ad = ad + bc
		goto W
	}
	z = ae
	A = y
d:
	c = base.B2i32(A-z != 0)
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(e+24)))
	U = T
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if r == 0 {
		goto e
	}
	if r == 69 {
		goto e
	}
	if r == 101 {
		goto e
	}
	if 9 <= uint32((r-49)&255) {
		U = U + 1
		goto X
	}
Y:
	a1 = 28
	cK = *(*int32)(unsafe.Add(a, uint32(e+a1)))
	cL = *(*int32)(unsafe.Add(a, uint32(d+a1)))
	if cK != cL {
		goto Z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if t == 0 {
		v = W
		w = t
		goto f
	}
	if W != t {
		v = W
		w = t
		goto f
	}
	a3 = 1
	X = T + a3
	Y = a2 + a3
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if u == 0 {
		v = Z
		w = u
		goto f
	}
	a4 = 1
	if Z == u {
		X = X + a4
		Y = Y + a4
		goto aa
	}
	v = Z
	w = u
f:
	c = base.B2i32(w-v != 0)
	goto a
z:
	aT = 1
	aU = 28
	cF = *(*int32)(unsafe.Add(a, uint32(e+aU)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	if cF != cG {
		c = aT
		goto a
	}
	aV = 32
	cH = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	cI = *(*int32)(unsafe.Add(a, uint32(d+aV)))
	if cH != cI {
		c = aT
		goto a
	}
	aW = 24
	aX = *(*int32)(unsafe.Add(a, uint32(e+aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+aW)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if n == 0 {
		p = P
		q = n
		goto g
	}
	if P != n {
		p = P
		q = n
		goto g
	}
	aZ = 1
	Q = aX + aZ
	R = aY + aZ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if o == 0 {
		p = S
		q = o
		goto g
	}
	a0 = 1
	if S == o {
		Q = Q + a0
		R = R + a0
		goto ab
	}
	p = S
	q = o
g:
	c = base.B2i32(q-p != 0)
	goto a
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	V = cJ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if s == 0 {
		c = l
		goto a
	}
	if s == 69 {
		c = l
		goto a
	}
	if s == 101 {
		c = l
		goto a
	}
	if 8 < uint32((s-49)&255) {
		V = V + 1
		goto ac
	}
	goto Y
Z:
	c = 1
	goto a
S:
	am = c3
	an = c4
	br = ak
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bs = c5 - c6
	if bs != 0 {
		bu = bs
		goto U
	}
	ao = 1
	bt = br - ao
	if bt != 0 {
		am = am + ao
		an = an + ao
		br = bt
		goto ad
	}
	goto T
P:
	as = da
	at = db
	bA = aq
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bB = dc - dd
	if bB != 0 {
		bD = bB
		goto R
	}
	au = 1
	bC = bA - au
	if bC != 0 {
		as = as + au
		at = at + au
		bA = bC
		goto ae
	}
	goto Q
M:
	az = dj
	aA = dk
	bJ = ax
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bK = dl - dm
	if bK != 0 {
		bM = bK
		goto O
	}
	aB = 1
	bL = bJ - aB
	if bL != 0 {
		az = az + aB
		aA = aA + aB
		bJ = bL
		goto af
	}
	goto N
J:
	aF = ds
	aG = dt
	bT = aD
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bU = du - dv
	if bU != 0 {
		bW = bU
		goto L
	}
	aH = 1
	bV = bT - aH
	if bV != 0 {
		aF = aF + aH
		aG = aG + aH
		bT = bV
		goto ag
	}
	goto K
p:
	aI = 0
	dz = m.G1
	if dz == 2 {
		goto ah
	}
	b0 = aI
	b1 = aI
ai:
	dG = m.G1
	if dG == 2 {
		goto aj
	}
	b2 = aI
ak:
	dN = m.G1
	if dN == 0 {
		goto al
	}
	G = b0
	h = b1
am:
	dQ = m.G1
	if dQ == 0 {
		goto an
	}
ao:
	dR = m.G1
	b4 = 0
	if base.B2i32(dR == b4)|base.B2i32(b2 == b4) != 0 {
		goto ap
	}
aq:
	dT = m.G1
	if dT == 0 {
		goto ar
	}
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		aM = e
		aN = d
		aO = 0
		goto b
	}
	H = b6
	goto q
ah:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dF = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = dF
	b1 = dE
	goto ai
au:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = h
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = G
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	b6 = 0
	goto h
aj:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	b2 = dM
	goto ak
al:
	dO = m.G0
	b3 = dO - 16
	m.G0 = b3
	m.StepsLeft = b - 1
	dP = Fn7303(m, f)
	a = m.M
	b = m.StepsLeft
	G = dP
	h = b3
	goto am
an:
	if G != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5009(m, 25296746, h)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto au
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = h + 16
	b6 = G
	goto h
r:
	aJ = 0
	d6 = m.G1
	if d6 == 2 {
		goto av
	}
	b8 = aJ
	b9 = aJ
aw:
	ed = m.G1
	if ed == 2 {
		goto ax
	}
	ca = aJ
ay:
	ek = m.G1
	if ek == 0 {
		goto az
	}
	I = b8
	i = b9
aA:
	en = m.G1
	if en == 0 {
		goto aB
	}
aC:
	eo = m.G1
	cc = 0
	if base.B2i32(eo == cc)|base.B2i32(ca == cc) != 0 {
		goto aD
	}
aE:
	eq = m.G1
	if eq == 0 {
		goto aF
	}
aG:
	er = m.G1
	if er == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = 1
	eB = m.G1
	if eB == cf {
		aM = H
		aN = d
		aO = cf
		goto b
	}
	aK = ce
	goto s
av:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(b7)))
	ec = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = ec
	b9 = eb
	goto aw
aI:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = i
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = I
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	ce = 0
	goto i
ax:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ca = ej
	goto ay
az:
	el = m.G0
	cb = el - 16
	m.G0 = cb
	m.StepsLeft = b - 1
	em = Fn7303(m, f)
	a = m.M
	b = m.StepsLeft
	I = em
	i = cb
	goto aA
aB:
	if I != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5009(m, 25296746, i)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aI
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.G0 = i + 16
	ce = I
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto u
v:
	eE = m.G1
	if eE == 2 {
		goto aJ
	}
	aL = 25208353
	J = g
aK:
	eL = m.G1
	if eL == 2 {
		goto aL
	}
	ch = 0
aM:
	eS = m.G1
	if eS == 0 {
		goto aN
	}
aO:
	eU = m.G1
	cj = 0
	if base.B2i32(eU == cj)|base.B2i32(ch == cj) != 0 {
		goto aP
	}
aQ:
	eW = m.G1
	if eW == 0 {
		goto aR
	}
aS:
	e6 = m.G1
	if e6 == 1 {
		aM = H
		aN = aK
		aO = 2
		goto b
	}
	goto w
aJ:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	eK = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aL = eJ
	J = eK
	goto aK
aT:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aL
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = J
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	goto aS
aL:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ch = eR
	goto aM
aN:
	eT = m.G0
	ci = eT - 16
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = J
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5007(m, aL, J)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c7, c8, c9, da, db, z, dc, dd, de, df, dg, dh, di, P, v int32
	var bE, aK, bF, bG, A, dj, dk, dl, dm, dn, do, dp, c, dq, dr, aL int32
	var bH, bI, ds, B, p, q, dt, bJ, ad, du, dv, dw, dx, dy, Q, dz int32
	var dA, dB, dC, dD, aM, aN, ae, bK, bL, dE, dF, dG, dH, dI, dJ, dK int32
	var bM, dL, dM, aO, bN, dN, dO, dP, aP, aQ, dQ, bO, dR, dS, bP, dT int32
	var dU, dV, dW, dX, dY, dZ, R, d0, d1, d2, bQ, d3, e, d4, aR, d5 int32
	var d6, af, d7, bR, bS, d8, bT, bU, aS, S, ag, ah, d9, ai, aT, aU int32
	var ea, eb, ec, bV, ed, ee, aV, bW, bX, bY, bZ, r, o, aW, E, n int32
	var ef, aj, eg, eh, ei, ej, ek, aX, el, em, en, T, aY, b0, eo, ep int32
	var eq, er, es, et, eu, b1, ev, ew, F, aZ, a0, ex, b2, ey, ez, b3 int32
	var eA, eB, eC, eD, eE, eF, eG, a1, eH, eI, eJ, b4, eK, G, eL, eM int32
	var C, b5, eN, eO, eP, w, eQ, ak, eR, eS, eT, eU, eV, al, eW, eX int32
	var eY, eZ, x, H, U, b6, e0, e1, e2, e3, e4, e5, e6, a2, e7, I int32
	var e8, e9, b7, b8, b9, am, an, fa, a3, ca, fb, cb, fc, fd, fe, cc int32
	var ff, cd, ao, ap, fg, fh, a4, fi, ce, fj, fk, cf, cg, ch, ci, fl int32
	var fm, fn, fo, fp, fq, aq, fr, fs, ft, cj, fu, d, fv, fw, fx, a5 int32
	var fy, fz, fA, fB, ar, J, fC, ck, fD, fE, as, a6, at, fF, fG, fH int32
	var fI, fJ, fK, cl, fL, fM, au, a7, fN, fO, fP, fQ, fR, fS, fT, a8 int32
	var fU, cm, fV, fW, a9, fX, cn, fY, fZ, co, cp, f0, f1, f2, f3, f4 int32
	var f5, cq, f6, f7, f8, f9, ga, ba, av, K, gb, gc, s, gd, cr, ge int32
	var gf, gg, gh, gi, cs, gj, gk, V, ct, gl, gm, gn, gp, gq, gr, gs int32
	var cu, gt, gu, bb, gv, cv, gw, gx, cw, gy, gz, gA, gB, gC, gD, gE int32
	var cx, gF, gG, gH, cy, gI, L, gJ, gK, y, gL, gM, gN, t, gO, cz int32
	var gP, gQ, gR, gS, gT, bc, gU, gV, gW, bd, aw, cA, gX, gY, gZ, g0 int32
	var g1, g2, g3, cB, g4, g5, be, g6, cC, g7, g8, g9, ha, hb, hc, hd int32
	var he, bf, hf, hg, hh, hi, hj, bg, hk, hl, hm, hn, ho, bh, hp, hq int32
	var hr, bi, u, cD, hs, ht, hu, hv, hw, hx, hy, bj, hz, hA, bk, cE int32
	var ax, hB, hC, hD, cF, hE, hF, bl, hG, ay, hH, hI, cG, hJ, cH, hK int32
	var cI, cJ, hL, hM, hN, hO, hP, hQ, bm, hR, hS, hT, cK, hU, cL, hV int32
	var hW, az, hX, cM, hY, hZ, h0, h1, h2, bn, h3, h4, h5, bo, bp, cN int32
	var h6, h7, h8, h9, ia, ib, ic, bq, id, ie, W, ig, aA, aB, ih, cO int32
	var ii, ij, cP, ik, aC, il, br, im, in, cQ, io, cR, cS, ip, iq, ir int32
	var is, it, iu, bs, iv, iw, ix, cT, iy, aD, iz, iA, iB, iC, iD, iE int32
	var iF, iG, bt, iH, iI, iJ, iK, iL, iM, iN, iO, cU, iP, iQ, iR, iS int32
	var iT, iU, iV, cV, iW, iX, iY, iZ, i0, i1, i2, bu, aE, bv, bw, bx int32
	var i3, i4, X, aF, aG, aH, aI, i5, Y, Z, aa, N, ab, ac, i6, i7 int32
	var i8, cW, by, cX, cY, cZ, c0, i9, ja, jb, bz, bA, jc, jd, je, jf int32
	var jg, jh, c1, ji, jj, aJ, bB, jk, jl, jm, jn, jo, jp, jq, bC, jr int32
	var c2, js, jt, bD, ju, c3, jv, jw, c4, c5, jx, jy, jz, jA, jB, jC int32
	var c6, jD, jE, jF, jG, jH, f, g, h, i, j, k, l, jI, jJ, jK int32
	var jL, jM, jN, D, jO, jP, jQ int32
	_ = g7
	O = 0
	c7 = m.G1
	if c7 == 2 {
		goto r
	}
	P = l0
	v = l1
	bE = l2
	aK = O
	bF = O
	bG = O
	A = O
s:
	dj = m.G1
	if dj == 2 {
		goto t
	}
	c = O
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	B = bE
	p = bF
	q = bG
w:
	dt = m.G1
	bJ = 0
	if base.B2i32(dt == bJ)|base.B2i32(c == bJ) != 0 {
		goto x
	}
	e = aK
y:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	af = P
C:
	d7 = m.G1
	if d7 == 0 {
		goto D
	}
	aS = af
	S = v
	ag = B
	ah = A
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aU = aS
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 2) != 0 {
		goto H
	}
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	bV = aU
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	r = bV
	o = S
	aW = ag
	E = q
	n = ah
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(c == 3) != 0 {
		goto N
	}
	G = e
O:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto P
	}
	C = base.B2i32(G <= 0)
Q:
	if C != 0 {
		goto R
	}
	b5 = 1
S:
	if b5 != 0 {
		goto T
	}
	bu = r
	aE = o
	bv = C
	bw = G
	bx = E
U:
	i3 = m.G1
	if i3 == 0 {
		goto V
	}
W:
	X = bu
	aF = aE
	aG = bv
	aH = bw
	aI = bx
b:
	i5 = m.G1
	if i5 == 0 {
		goto X
	}
	Y = X
	Z = aF
	aa = aG
	N = aH
	ab = aI
	ac = n
c:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(c == 14) != 0 {
		goto Y
	}
Z:
	i8 = m.G1
	if i8 == 0 {
		goto aa
	}
	cW = Y
	by = Z
	cX = aa
	cY = N
	cZ = ab
	c0 = ac
ab:
	i9 = m.G1
	if i9 == 0 {
		goto ac
	}
	bz = cW
	bA = cY
ad:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 15) != 0 {
		goto ae
	}
af:
	jH = m.G1
	if jH == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 28
	db = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(z)+12))
	df = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+24))
	di = *(*int32)(unsafe.Add(a, uint32(z)+4))
	P = dc
	v = di
	bE = dd
	aK = de
	bF = df
	bG = dg
	A = dh
	goto s
a:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = l
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = k
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 28
	m.StepsLeft = b
	return 0
t:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	c = dp
	goto u
v:
	dr = m.G0
	aL = dr - 32
	m.G0 = aL
	bH = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bH
	bI = bH + 28
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	B = bI
	p = aL
	q = ds
	goto w
x:
	ad = 0
	du = m.G1
	if du == 2 {
		goto ah
	}
	aM = ad
	aN = 96
	ae = 27855212
	bK = ad
	bL = ad
ai:
	dE = m.G1
	if dE == 2 {
		goto aj
	}
	bM = ad
ak:
	dL = m.G1
	if dL == 0 {
		goto al
	}
	aP = bK
	aQ = bL
am:
	dQ = m.G1
	bO = 0
	if base.B2i32(dQ == bO)|base.B2i32(bM == bO) != 0 {
		goto an
	}
	bP = ae
ao:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		f = P
		g = v
		h = B
		i = aK
		j = q
		k = A
		l = 0
		goto a
	}
	e = bQ
	goto y
ah:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aM = dz
	aN = dA
	ae = dB
	bK = dD
	bL = dC
	goto ai
aq:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aP
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bQ = 0
	goto e
aj:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bM = dK
	goto ak
al:
	dM = m.G0
	aO = dM - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	bN = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bN
	dN = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	aP = dP
	aQ = aO
	goto am
an:
	m.StepsLeft = b - 1
	dR = Fn5553(m, aP, aM, aN, ae)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aq
	}
	bP = dR
	goto ao
ap:
	m.G0 = aQ + 16
	bQ = bP
	goto e
z:
	aR = 1
	m.StepsLeft = b - 1
	Fn8144(m, P, v, aR, e)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aR {
		f = P
		g = v
		h = B
		i = e
		j = q
		k = A
		l = aR
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = e
	af = base.B2i32(e == 0)
	goto C
D:
	if af != 0 {
		Y = af
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bR = e & 3
	if bR != 0 {
		Y = bR
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = base.B2i32(bS&31 != 12)
	if bS&31 != 12 {
		Y = d8
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bU = bT & -2
	aS = bU
	S = e + 20
	ag = bU
	ah = bT
	goto E
F:
	ai = aS
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 27855212 {
		bV = ai
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aT != 0 {
		ai = aT
		goto ar
	}
	aU = aT
	goto G
H:
	m.StepsLeft = b - 1
	Fn5019(m, ag, 27855212)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = aU
		g = S
		h = ag
		i = e
		j = q
		k = ah
		l = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ah&1 == 0 {
		goto as
	}
	aV = S
at:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	bW = q + 144
	bX = 2
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = aV + 36
	bZ = p + 16
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	r = bX
	o = aV
	aW = bY
	E = bZ
	n = bW
	goto M
as:
	ee = *(*int32)(unsafe.Add(a, uint32(S)))
	aV = ee
	goto at
N:
	aj = 0
	eg = m.G1
	if eg == 2 {
		goto au
	}
	T = e
	aY = aj
	b0 = aj
av:
	eo = m.G1
	if eo == 2 {
		goto aw
	}
	b1 = aj
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	aZ = aY
	a0 = b0
az:
	ex = m.G1
	b2 = 0
	if base.B2i32(ex == b2)|base.B2i32(b1 == b2) != 0 {
		goto aA
	}
	b3 = T
aB:
	eA = m.G1
	if eA == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eK = m.G1
	if eK == 1 {
		f = r
		g = o
		h = aW
		i = e
		j = E
		k = n
		l = 3
		goto a
	}
	G = b4
	goto O
au:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aX)))
	em = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	T = el
	aY = em
	b0 = en
	goto av
aD:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	b4 = 0
	goto f
aw:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = eu
	goto ax
ay:
	ew = m.G0
	F = ew - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	aZ = F + 4
	a0 = F
	goto az
aA:
	m.StepsLeft = b - 1
	ey = Fn5194(m, 3869, aZ, 3870, T)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aD
	}
	b3 = ey
	goto aB
aC:
	m.G0 = a0 + 16
	b4 = b3
	goto f
P:
	C = aW
	goto Q
R:
	b5 = eL
	goto S
T:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 4) != 0 {
		goto aE
	}
	w = G
aF:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(c == 5) != 0 {
		goto aG
	}
	d = E
aH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 6) != 0 {
		goto aI
	}
	a5 = C
aJ:
	fy = m.G1
	if fy == 0 {
		goto aK
	}
	ar = a5
	J = w
aL:
	fC = m.G1
	if fC == 0 {
		goto aM
	}
	as = r
	a6 = ar
	at = J
aN:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 7) != 0 {
		goto aO
	}
aP:
	ga = m.G1
	if ga == 0 {
		goto aQ
	}
	ba = as
	av = a6
	K = at
aR:
	gb = m.G1
	if gb == 0 {
		goto aS
	}
	s = o
aT:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 8) != 0 {
		goto aU
	}
	L = ba
aV:
	gJ = m.G1
	if gJ == 0 {
		goto aW
	}
	y = av
aX:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 9) != 0 {
		goto aY
	}
	t = K
aZ:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(c == 10) != 0 {
		goto a0
	}
a1:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(c == 11) != 0 {
		goto a2
	}
	cL = L
a3:
	hV = m.G1
	if hV == 0 {
		goto a4
	}
	az = cL
a5:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(c == 12) != 0 {
		goto a6
	}
	aD = az
a7:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 13) != 0 {
		goto a8
	}
a9:
	i2 = m.G1
	if i2 == 0 {
		goto ba
	}
	bu = aD
	aE = s
	bv = y
	bw = t
	bx = d
	goto U
aE:
	m.StepsLeft = b - 1
	eO = Fn8128(m, G, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = r
		g = o
		h = C
		i = G
		j = E
		k = n
		l = 4
		goto a
	}
	w = eO
	goto aF
aG:
	ak = 0
	eR = m.G1
	if eR == 2 {
		goto bb
	}
	x = w
	H = 27855148
	U = ak
	b6 = ak
bc:
	e0 = m.G1
	if e0 == 2 {
		goto bd
	}
	a2 = ak
be:
	e7 = m.G1
	if e7 != 0 {
		goto bf
	}
	I = base.B2i32(x == 0)
bg:
	e8 = m.G1
	if e8 == 0 {
		goto bh
	}
	b9 = ak
	am = U
	an = I
bi:
	fa = m.G1
	if fa == 0 {
		goto bj
	}
bk:
	fb = m.G1
	cb = 0
	if base.B2i32(fb == cb)|base.B2i32(a2 == cb) != 0 {
		goto bl
	}
bm:
	fd = m.G1
	if fd == 0 {
		goto bn
	}
bo:
	fe = m.G1
	if fe == 0 {
		goto bp
	}
	ao = am
	ap = an
d:
	fg = m.G1
	if fg == 0 {
		goto bq
	}
	a4 = H
br:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a2 == 1) != 0 {
		goto bs
	}
bt:
	fk = m.G1
	if fk == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fu = m.G1
	if fu == 1 {
		f = r
		g = o
		h = C
		i = w
		j = E
		k = n
		l = 5
		goto a
	}
	d = cj
	goto aH
bb:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(al)))
	eX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = eW
	H = eX
	U = eZ
	b6 = eY
	goto bc
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ci
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cg
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cj = 0
	goto g
bd:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	a2 = e6
	goto be
bf:
	I = b6
	goto bg
bh:
	if I != 0 {
		ao = U
		ap = I
		goto d
	}
	if x&3 != 0 {
		ao = U
		ap = I
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e9&31 != 12 {
		ao = U
		ap = I
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	b8 = b7 & -2
	b9 = b8
	am = b7
	an = b8
	goto bi
bj:
	a3 = b9
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == a3 {
		goto bo
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if ca != 0 {
		a3 = ca
		goto bv
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5019(m, an, H)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		cf = H
		cg = am
		ch = an
		ci = 0
		goto h
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cc = x + 20
	if am&1 != 0 {
		goto bw
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ff
bx:
	cj = cd
	goto g
bw:
	cd = cc
	goto bx
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = fh
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5020(m, x, a4)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fj = m.G1
	if fj == ce {
		cf = a4
		cg = ao
		ch = ap
		ci = ce
		goto h
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	fw = Fn7541(m, w)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = r
		g = o
		h = C
		i = w
		j = d
		k = n
		l = 6
		goto a
	}
	a5 = fw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	fz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if fz != 0 {
		fA = int32(*(*uint16)(unsafe.Add(a, uint32(o+32))))
		fB = *(*int32)(unsafe.Add(a, uint32(d+8)))
		ar = base.B2i32(fB == 0)
		J = fA & 4096
		goto aL
	}
	X = 6
	aF = o
	aG = a5
	aH = w
	aI = d
	goto b
aM:
	if ar != 0 {
		ba = r
		av = ar
		K = J
		goto aR
	}
	ck = base.B2i32(J == 0)
	if J == 0 {
		X = r
		aF = o
		aG = ck
		aH = J
		aI = d
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	fE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = fE
	a6 = ck
	at = fD
	goto aN
aO:
	fG = m.G1
	if fG == 2 {
		goto by
	}
	au = as
	a7 = at
bz:
	fN = m.G1
	if fN == 2 {
		goto bA
	}
	a8 = 0
bB:
	fU = m.G1
	cm = 0
	if base.B2i32(fU == cm)|base.B2i32(a8 == cm) != 0 {
		goto bC
	}
	a9 = au
bD:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(a8 == 1) != 0 {
		goto bE
	}
bF:
	fZ = m.G1
	if fZ == 0 {
		goto bG
	}
bH:
	f9 = m.G1
	if f9 == 1 {
		f = as
		g = o
		h = a6
		i = at
		j = d
		k = n
		l = 7
		goto a
	}
	goto aP
by:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 8
	fK = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	au = fL
	a7 = fM
	goto bz
i:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cp
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a7
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto bH
bA:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	a8 = fT
	goto bB
bC:
	m.StepsLeft = b - 1
	fV = Fn5107(m, au, a7)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		co = au
		cp = 0
		goto i
	}
	a9 = fV
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5150(m, a9)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fY = m.G1
	if fY == cn {
		co = a9
		cp = cn
		goto i
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if K != 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(o)))
		s = gc
		goto aT
	}
	X = 0
	aF = o
	aG = av
	aH = K
	aI = d
	goto b
aU:
	cr = 0
	ge = m.G1
	if ge == 2 {
		goto bI
	}
	V = 25245621
	ct = cr
bJ:
	gl = m.G1
	if gl == 2 {
		goto bK
	}
	cu = cr
bL:
	gt = m.G1
	if gt == 0 {
		goto bM
	}
	bb = ct
bN:
	gv = m.G1
	cv = 0
	if base.B2i32(gv == cv)|base.B2i32(cu == cv) != 0 {
		goto bO
	}
	cw = V
bP:
	gy = m.G1
	if gy == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gI = m.G1
	if gI == 1 {
		f = ba
		g = s
		h = av
		i = K
		j = d
		k = n
		l = 8
		goto a
	}
	L = cy
	goto aV
bI:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(cs)))
	gk = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	V = gj
	ct = gk
	goto bJ
bR:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = V
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bb
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cy = 0
	goto j
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cu = gs
	goto bL
bM:
	m.StepsLeft = b - 1
	gu = Fn12614(m, V)
	a = m.M
	b = m.StepsLeft
	bb = gu
	goto bN
bO:
	m.StepsLeft = b - 1
	gw = Fn9442(m, V, bb)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bR
	}
	cw = gw
	goto bP
bQ:
	cy = cw
	goto j
aW:
	gK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = gK
	goto aX
aY:
	m.StepsLeft = b - 1
	gM = Fn8227(m, L, y)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = L
		g = s
		h = y
		i = K
		j = d
		k = n
		l = 9
		goto a
	}
	t = gM
	goto aZ
a0:
	cz = 0
	gP = m.G1
	if gP == 2 {
		goto bS
	}
	bd = t
	aw = 25383668
	cA = cz
bT:
	gX = m.G1
	if gX == 2 {
		goto bU
	}
	cB = cz
bV:
	g4 = m.G1
	if g4 == 0 {
		goto bW
	}
	be = cA
bX:
	g6 = m.G1
	cC = 0
	if base.B2i32(g6 == cC)|base.B2i32(cB == cC) != 0 {
		goto bY
	}
k:
	hi = m.G1
	if hi == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 10
		goto a
	}
	goto a1
bS:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(bc)))
	gV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bd = gU
	aw = gV
	cA = gW
	goto bT
bZ:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	goto k
bU:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cB = g3
	goto bV
bW:
	m.StepsLeft = b - 1
	g5 = Fn12614(m, aw)
	a = m.M
	b = m.StepsLeft
	be = g5
	goto bX
bY:
	m.StepsLeft = b - 1
	g7 = Fn9457(m, bd, aw, be)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bZ
	}
	goto k
a2:
	bg = 0
	hk = m.G1
	if hk == 2 {
		goto b0
	}
	bi = t
	u = s
	cD = bg
b1:
	hs = m.G1
	if hs == 2 {
		goto b2
	}
	bj = bg
b3:
	hz = m.G1
	if hz == 0 {
		goto b4
	}
	cE = bg
	ax = cD
b5:
	hB = m.G1
	if hB == 0 {
		goto b6
	}
b7:
	hD = m.G1
	cF = 0
	if base.B2i32(hD == cF)|base.B2i32(bj == cF) != 0 {
		goto b8
	}
	bl = u
b9:
	hG = m.G1
	if hG == 0 {
		goto ca
	}
cb:
	ay = bl
cc:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(bj == 1) != 0 {
		goto cd
	}
	cH = ay
ce:
	hK = m.G1
	if hK == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hU = m.G1
	if hU == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 11
		goto a
	}
	cL = cK
	goto a3
b0:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bh)))
	hq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = hp
	u = hq
	cD = hr
	goto b1
m:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cJ
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = ax
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	cK = 0
	goto l
b2:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bj = hy
	goto b3
b4:
	hA = m.G0
	bk = hA - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = u
	cE = base.B2i32(u == 0)
	ax = bk
	goto b5
b6:
	if cE != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if hC&31 == 5 {
		ay = u
		goto cc
	}
n:
	goto b7
b8:
	m.StepsLeft = b - 1
	hE = Fn7561(m, u, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cI = u
		cJ = 0
		goto m
	}
	bl = hE
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bl
	goto cb
cd:
	m.StepsLeft = b - 1
	hI = Fn9545(m, bi, ay)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hJ = m.G1
	if hJ == cG {
		cI = ay
		cJ = cG
		goto m
	}
	cH = hI
	goto ce
cf:
	m.G0 = ax + 16
	cK = cH
	goto l
a4:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	hW = *(*int32)(unsafe.Add(a, _consts[66]))
	az = hW
	goto a5
a6:
	cM = 0
	hY = m.G1
	if hY == 2 {
		goto cg
	}
	bo = az
	bp = t
	cN = cM
ch:
	h6 = m.G1
	if h6 == 2 {
		goto ci
	}
	bq = cM
cj:
	id = m.G1
	if id == 0 {
		goto ck
	}
	aA = bp
	aB = cN
cl:
	ih = m.G1
	cO = 0
	if base.B2i32(ih == cO)|base.B2i32(bq == cO) != 0 {
		goto cm
	}
	cP = aA
cn:
	ik = m.G1
	if ik != 0 {
		goto co
	}
	aC = aB + 8
cp:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(bq == 1) != 0 {
		goto cq
	}
	cQ = aC
cr:
	io = m.G1
	if io == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iy = m.G1
	if iy == 1 {
		f = az
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 12
		goto a
	}
	aD = cT
	goto a7
cg:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = h3
	bp = h5
	cN = h4
	goto ch
p:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = cS
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aB
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	cT = 0
	goto o
ci:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bq = ic
	goto cj
ck:
	ie = m.G0
	W = ie - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bp
	m.StepsLeft = b - 1
	ig = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ig
	aA = W + 8
	aB = W
	goto cl
cm:
	m.StepsLeft = b - 1
	ii = Fn9506(m, aA)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cR = aA
		cS = 0
		goto p
	}
	cP = ii
	goto cn
co:
	aC = cP
	goto cp
cq:
	br = 1
	m.StepsLeft = b - 1
	im = Fn7552(m, br, aC, bo)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == br {
		cR = aC
		cS = br
		goto p
	}
	cQ = im
	goto cr
cs:
	m.G0 = aB + 16
	cT = cQ
	goto o
a8:
	iA = m.G1
	if iA == 2 {
		goto ct
	}
	bt = aD
cu:
	iH = m.G1
	iI = m.G1
	if iI == 2 {
		goto cv
	}
	cU = 0
cw:
	if base.B2i32(iH == 0)|base.B2i32(cU == 0) != 0 {
		goto cx
	}
cy:
	iQ = m.G1
	if iQ == 0 {
		goto cz
	}
cA:
	i1 = m.G1
	if i1 == 1 {
		f = aD
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 13
		goto a
	}
	goto a9
ct:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bt = iG
	goto cu
cB:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + cV
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = bt
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + cV
	goto cA
cv:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	cU = iO
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5174(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cB
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+33))))
	if i4&16 != 0 {
		cW = bu
		by = aE
		cX = bv
		cY = bw
		cZ = bx
		c0 = n
		goto ab
	}
	goto W
X:
	m.G0 = p + 32
	m.StepsLeft = b
	return X
Y:
	m.StepsLeft = b - 1
	Fn5020(m, N, 25248230)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = Y
		g = Z
		h = aa
		i = N
		j = ab
		k = ac
		l = 14
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	jb = *(*int32)(unsafe.Add(a, _consts[47]))
	bz = jb
	bA = ja
	goto ad
ae:
	jd = m.G1
	if jd == 2 {
		goto cC
	}
	aJ = bz
	bB = bA
cD:
	jk = m.G1
	if jk == 2 {
		goto cE
	}
	bC = 0
cF:
	jr = m.G1
	c2 = 0
	if base.B2i32(jr == c2)|base.B2i32(bC == c2) != 0 {
		goto cG
	}
	bD = aJ
cH:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bC == 1) != 0 {
		goto cI
	}
cJ:
	jw = m.G1
	if jw == 0 {
		goto cK
	}
cL:
	jG = m.G1
	if jG == 1 {
		f = bz
		g = by
		h = cX
		i = bA
		j = cZ
		k = c0
		l = 15
		goto a
	}
	goto af
cC:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 8
	jh = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c1)))
	jj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aJ = ji
	bB = jj
	goto cD
q:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = c5
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c4
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bB
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 8
	goto cL
cE:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	bC = jq
	goto cF
cG:
	m.StepsLeft = b - 1
	js = Fn5107(m, aJ, bB)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		c4 = aJ
		c5 = 0
		goto q
	}
	bD = js
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn5150(m, bD)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	jv = m.G1
	if jv == c3 {
		c4 = bD
		c5 = c3
		goto q
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cG, cH, cI, cJ, cK, d, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, K, W, c, bD, X, Y, Z, aa, am, ab, ac int32
	var ad, ae, af, cZ, c0, c1, c2, c3, c4, c5, q, c6, c7, ag, c8, bE int32
	var c9, bF, bG, da, db, dc, dd, de, bH, df, dg, an, bI, dh, di, dj int32
	var dk, dl, dm, dn, bJ, do, dp, aP, dq, bK, dr, ds, bL, dt, du, dv int32
	var dw, dx, dy, dz, bM, dA, dB, dC, bN, dD, e, dE, ao, dF, f, k int32
	var l, n, o, p, r, i, bO, bP, aQ, ah, dG, bQ, Q, ap, dH, bR int32
	var R, ai, dI, dJ, S, L, dK, aq, dL, T, dM, bS, aR, bT, dN, ar int32
	var dO, dP, aS, aT, dQ, dR, as, aU, at, au, dS, dT, dU, dV, dW, dX int32
	var aV, dY, dZ, d0, av, aW, aw, d1, d2, d3, d4, d5, d6, d7, aX, d8 int32
	var bU, d9, ea, ax, eb, bV, ec, ed, bW, bX, ee, ef, eg, eh, ei, ej int32
	var aY, ek, el, em, bY, bZ, en, b0, N, G, H, I, eo, ep, eq, aZ int32
	var er, ay, a0, az, U, es, et, eu, g, ev, aA, ew, b1, aj, ak, ex int32
	var ey, al, ez, eA, b2, a1, b3, eB, aB, eC, eD, a2, a3, eE, eF, aC int32
	var a4, aD, aE, eG, eH, eI, eJ, eK, eL, a5, eM, eN, eO, aF, a6, aG int32
	var eP, eQ, eR, eS, eT, eU, eV, a7, eW, b4, eX, eY, aH, eZ, b5, e0 int32
	var e1, b6, b7, e2, e3, e4, e5, e6, e7, a8, e8, e9, fa, b8, fb, b9 int32
	var V, J, O, P, fc, fd, fe, a9, ff, ca, ba, bb, bc, fg, fh, aI int32
	var fi, fj, fk, cb, aJ, aK, aL, aM, fl, cc, bd, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, fm, cr, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, fn, fo, aN, fp, fq, fr, cs, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, fs, ft, aO, fu, fv, fw int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, fx, fy, bC int32
	var fz, fA, fB, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, fC, fD, fE, fF, fG, fH, h, fI, fJ, fK int32
	j = 0
	cG = m.G1
	if cG == 2 {
		goto j
	}
	K = l0
	W = l1
	c = l2
	bD = j
	X = j
	Y = j
	Z = j
	aa = j
	am = j
	ab = j
	ac = j
	ad = j
	ae = j
	af = j
k:
	cZ = m.G1
	if cZ == 2 {
		goto l
	}
	q = j
m:
	c6 = m.G1
	if c6 == 0 {
		goto n
	}
	ag = bD
o:
	c8 = m.G1
	if ag != 0 {
		goto p
	}
	bE = 1
q:
	if bE != 0 {
		goto r
	}
	cr = K
	be = W
	bf = ag
	bg = X
	bh = Y
	bi = Z
	bj = aa
	bk = am
	bl = ab
	bm = ac
	bn = ad
	bo = ae
	bp = af
s:
	fn = m.G1
	if fn == 0 {
		goto t
	}
	aN = cr
u:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(q == 7) != 0 {
		goto v
	}
w:
	fr = m.G1
	if fr == 0 {
		goto x
	}
	cs = aN
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = bn
	bA = bo
	bB = bp
y:
	fs = m.G1
	if fs == 0 {
		goto z
	}
	aO = cs
A:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(q == 8) != 0 {
		goto B
	}
C:
	fw = m.G1
	if fw == 0 {
		goto D
	}
	ct = aO
	cu = bq
	cv = br
	cw = bs
	cx = bt
	cy = bu
	cz = bv
	cA = bw
	cB = bx
	cC = by
	cD = bz
	cE = bA
	cF = bB
E:
	fx = m.G1
	if fx == 0 {
		goto F
	}
	bC = ct
G:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(q == 9) != 0 {
		goto H
	}
I:
	fB = m.G1
	if fB == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 56
	cK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = cL
	W = cY
	c = cM
	bD = cN
	X = cO
	Y = cP
	Z = cQ
	aa = cR
	am = cS
	ab = cT
	ac = cU
	ad = cV
	ae = cW
	af = cX
	goto k
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = F
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = E
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 56
	m.StepsLeft = b
	return 0
l:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	q = c5
	goto m
n:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = base.B2i32(c7 == 0)
	goto o
p:
	bE = c8
	goto q
r:
	c9 = m.G1
	bF = 0
	if base.B2i32(c9 == bF)|base.B2i32(q == bF) != 0 {
		goto K
	}
	e = am
L:
	dE = m.G1
	if dE != 0 {
		goto M
	}
	ao = base.B2i32(K <= 0)
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	f = aa
	k = ab
	l = ac
	n = ad
	o = ae
	p = af
P:
	r = K
	i = W
	bO = ao
	bP = X
	aQ = Y
	ah = Z
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto R
	}
	Q = bO
	ap = bP
S:
	dH = m.G1
	if dH == 0 {
		goto T
	}
	R = ap
	ai = aQ
U:
	dI = m.G1
	if dI == 0 {
		goto V
	}
	as = Q
	aU = R
	at = ai
	au = ah
W:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 1) != 0 {
		goto X
	}
	b0 = aU
Y:
	N = as
	G = b0
	H = at
	I = au
b:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(q == 2) != 0 {
		goto Z
	}
	aZ = N
aa:
	er = m.G1
	if er == 0 {
		aJ = aZ
		aK = G
		aL = H
		aM = I
		goto d
	}
	ay = aZ
	a0 = G
	az = H
	U = I
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(q == 3) != 0 {
		goto ac
	}
	g = ay
ad:
	ev = m.G1
	if ev != 0 {
		goto ae
	}
	aA = base.B2i32(g < 0)
af:
	ew = m.G1
	if ew == 0 {
		goto ag
	}
	aj = aA
	ak = az
ah:
	ex = m.G1
	if ex == 0 {
		goto ai
	}
	aC = g
	a4 = aj
	aD = ak
	aE = U
aj:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(q == 4) != 0 {
		goto ak
	}
	b9 = a4
al:
	V = aC
	J = b9
	O = aD
	P = aE
c:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(q == 5) != 0 {
		goto am
	}
	a9 = V
an:
	ff = m.G1
	if ff == 0 {
		aJ = a9
		aK = J
		aL = O
		aM = P
		goto d
	}
	ca = a9
	ba = J
	bb = O
	bc = P
ao:
	fg = m.G1
	if fg == 0 {
		goto ap
	}
	aI = ca
aq:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(q == 6) != 0 {
		goto ar
	}
	cb = aI
as:
	aJ = cb
	aK = ba
	aL = bb
	aM = bc
d:
	fl = m.G1
	if fl == 0 {
		goto at
	}
	cd = r
	ce = i
au:
	cf = cd
	cg = ce
	ch = aJ
	ci = aK
	cj = aL
	ck = aM
	cl = f
	cm = k
	cn = l
	co = n
	cp = o
	cq = p
av:
	fm = m.G1
	if fm == 0 {
		goto aw
	}
	cr = cf
	be = cg
	bf = ch
	bg = ci
	bh = cj
	bi = ck
	bj = cl
	bk = e
	bl = cm
	bm = cn
	bn = co
	bo = cp
	bp = cq
	goto s
K:
	bG = 0
	da = m.G1
	if da == 2 {
		goto ax
	}
	an = K
	bI = bG
ay:
	dh = m.G1
	if dh == 2 {
		goto az
	}
	bJ = bG
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	aP = bI
aC:
	dq = m.G1
	bK = 0
	if base.B2i32(dq == bK)|base.B2i32(bJ == bK) != 0 {
		goto aD
	}
	bL = an
aE:
	dt = m.G1
	if dt == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dD = m.G1
	if dD == 1 {
		s = K
		t = W
		u = ag
		v = X
		w = Y
		x = Z
		y = aa
		z = am
		A = ab
		B = ac
		C = ad
		D = ae
		E = af
		F = 0
		goto a
	}
	e = bN
	goto L
ax:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bH)))
	dg = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	an = df
	bI = dg
	goto ay
aG:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = an
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aP
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 8
	bN = 0
	goto e
az:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bJ = dn
	goto aA
aB:
	dp = *(*int32)(unsafe.Add(a, _consts[41]))
	aP = dp
	goto aC
aD:
	m.StepsLeft = b - 1
	dr = Fn3907(m, aP, an)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aG
	}
	bL = dr
	goto aE
aF:
	bN = bL
	goto e
M:
	ao = ag
	goto N
O:
	if ao != 0 {
		cf = K
		cg = W
		ch = ao
		ci = X
		cj = Y
		ck = Z
		cl = aa
		cm = ab
		cn = ac
		co = ad
		cp = ae
		cq = af
		goto av
	}
	f = c + 36
	k = c + 16
	l = c + 28
	n = c + 12
	o = c + 44
	p = c + 48
	goto P
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = bQ
	ap = base.B2i32(bQ&1 == 0)
	goto S
T:
	if ap != 0 {
		ay = Q
		a0 = ap
		az = aQ
		U = ah
		goto ab
	}
	bR = 2
	R = bR
	ai = base.B2i32(c == bR)
	goto U
V:
	if ai != 0 {
		N = Q
		G = R
		H = ai
		I = ah
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if dJ == 0 {
		cs = r
		bq = i
		br = Q
		bs = R
		bt = ai
		bu = ah
		bv = f
		bw = e
		bx = k
		by = l
		bz = n
		bA = o
		bB = p
		goto y
	}
	S = Q >> 1
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	dK = base.B2i32(L <= S)
	if L <= S {
		N = S
		G = R
		H = dK
		I = L
		goto b
	}
	if S < 0 {
		goto aH
	}
	T = S
aI:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dM&32 == 0 {
		goto aJ
	}
	bT = 2
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(dN+T<<(uint(bT)%32))))
	dO = base.B2i32(ar == -1)
	if ar == -1 {
		N = T
		G = bT
		H = ar
		I = dO
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = ar
	aT = dP
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	dR = *(*int32)(unsafe.Add(a, uint32(aT+T<<2)))
	as = dR - aS
	aU = aT
	at = aS
	au = dQ
	goto W
aH:
	aq = S + L
	dL = base.B2i32(aq <= 0)
	if aq <= 0 {
		N = aq
		G = R
		H = dL
		I = L
		goto b
	}
	T = aq
	goto aI
aJ:
	bS = 2
	aR = *(*int32)(unsafe.Add(a, uint32(f+T<<(uint(bS)%32))))
	if aR == -1 {
		N = T
		G = bS
		H = aR
		I = L
		goto b
	}
	aS = aR
	aT = f + L<<2
	goto aK
X:
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	av = au
	aW = at
	aw = as
aM:
	d1 = m.G1
	if d1 == 2 {
		goto aN
	}
	aX = 0
aO:
	d8 = m.G1
	bU = 0
	if base.B2i32(d8 == bU)|base.B2i32(aX == bU) != 0 {
		goto aP
	}
	ax = aw
aQ:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aX == 1) != 0 {
		goto aR
	}
aS:
	ed = m.G1
	if ed == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = 1
	en = m.G1
	if en == bZ {
		s = r
		t = i
		u = as
		v = aU
		w = at
		x = au
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = bZ
		goto a
	}
	b0 = bY
	goto Y
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	av = dY
	aW = dZ
	aw = d0
	goto aM
g:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bX
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = av
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bW
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bY = 0
	goto f
aN:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aX = d7
	goto aO
aP:
	m.StepsLeft = b - 1
	d9 = Fn9529(m, av, aW, aw)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bW = aw
		bX = 0
		goto g
	}
	ax = d9
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn9509(m, ax, av)
	a = m.M
	b = m.StepsLeft
	bV = 1
	ec = m.G1
	if ec == bV {
		bW = ax
		bX = bV
		goto g
	}
	goto aS
aT:
	bY = ax
	goto f
Z:
	m.StepsLeft = b - 1
	ep = Fn3927(m, e, G)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		s = r
		t = i
		u = N
		v = G
		w = H
		x = I
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 2
		goto a
	}
	aZ = ep
	goto aa
ac:
	m.StepsLeft = b - 1
	et = Fn8782(m, c, ay)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		s = r
		t = i
		u = ay
		v = a0
		w = az
		x = U
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 3
		goto a
	}
	g = et
	goto ad
ae:
	aA = a0
	goto af
ag:
	if aA != 0 {
		ca = g
		ba = aA
		bb = az
		bc = U
		goto ao
	}
	b1 = 2
	aj = b1
	ak = base.B2i32(c == b1)
	goto ah
ai:
	if ak != 0 {
		V = g
		J = aj
		O = ak
		P = U
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	if ey == 0 {
		ct = r
		cu = i
		cv = g
		cw = aj
		cx = ak
		cy = U
		cz = f
		cA = e
		cB = k
		cC = l
		cD = n
		cE = o
		cF = p
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	ez = base.B2i32(al <= g)
	if al <= g {
		V = g
		J = aj
		O = ez
		P = al
		goto c
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eA&32 == 0 {
		goto aU
	}
	b3 = 2
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(eB+g<<(uint(b3)%32))))
	eC = base.B2i32(aB == -1)
	if aB == -1 {
		V = g
		J = b3
		O = aB
		P = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = aB
	a3 = eD
aV:
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	eF = *(*int32)(unsafe.Add(a, uint32(a3+g<<2)))
	aC = eF - a2
	a4 = a3
	aD = a2
	aE = eE
	goto aj
aU:
	b2 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(f+g<<(uint(b2)%32))))
	if a1 == -1 {
		V = g
		J = b2
		O = a1
		P = al
		goto c
	}
	a2 = a1
	a3 = f + al<<2
	goto aV
ak:
	eH = m.G1
	if eH == 2 {
		goto aW
	}
	aF = aE
	a6 = aD
	aG = aC
aX:
	eP = m.G1
	if eP == 2 {
		goto aY
	}
	a7 = 0
aZ:
	eW = m.G1
	b4 = 0
	if base.B2i32(eW == b4)|base.B2i32(a7 == b4) != 0 {
		goto a0
	}
	aH = aG
a1:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(a7 == 1) != 0 {
		goto a2
	}
a3:
	e1 = m.G1
	if e1 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = m.G1
	if fb == 1 {
		s = r
		t = i
		u = aC
		v = a4
		w = aD
		x = aE
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 4
		goto a
	}
	b9 = b8
	goto al
aW:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(a5)))
	eN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	aF = eM
	a6 = eN
	aG = eO
	goto aX
i:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = b7
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aF
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b6
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	b8 = 0
	goto h
aY:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	a7 = eV
	goto aZ
a0:
	m.StepsLeft = b - 1
	eX = Fn9529(m, aF, a6, aG)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b6 = aG
		b7 = 0
		goto i
	}
	aH = eX
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn9509(m, aH, aF)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	e0 = m.G1
	if e0 == b5 {
		b6 = aH
		b7 = b5
		goto i
	}
	goto a3
a4:
	b8 = aH
	goto h
am:
	m.StepsLeft = b - 1
	fd = Fn3927(m, e, J)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		s = r
		t = i
		u = V
		v = J
		w = O
		x = P
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 5
		goto a
	}
	a9 = fd
	goto an
ap:
	fh = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = fh
	goto aq
ar:
	m.StepsLeft = b - 1
	fj = Fn8783(m, c, aI, e)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		s = r
		t = i
		u = aI
		v = ba
		w = bb
		x = bc
		y = f
		z = e
		A = k
		B = l
		C = n
		D = o
		E = p
		F = 6
		goto a
	}
	cb = fj
	goto as
at:
	cc = i + 4
	bd = r - 1
	if bd != 0 {
		r = bd
		i = cc
		bO = aJ
		bP = aK
		aQ = aL
		ah = aM
		goto Q
	}
	cd = bd
	ce = cc
	goto au
aw:
	m.StepsLeft = b
	return e
t:
	fo = *(*int32)(unsafe.Add(a, _consts[64]))
	aN = fo
	goto u
v:
	m.StepsLeft = b - 1
	Fn4979(m, aN, 25299745, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		s = aN
		t = be
		u = bf
		v = bg
		w = bh
		x = bi
		y = bj
		z = bk
		A = bl
		B = bm
		C = bn
		D = bo
		E = bp
		F = 7
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ft = *(*int32)(unsafe.Add(a, _consts[64]))
	aO = ft
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, aO, 25299745, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		s = aO
		t = bq
		u = br
		v = bs
		w = bt
		x = bu
		y = bv
		z = bw
		A = bx
		B = by
		C = bz
		D = bA
		E = bB
		F = 8
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fy = *(*int32)(unsafe.Add(a, _consts[64]))
	bC = fy
	goto G
H:
	m.StepsLeft = b - 1
	Fn4979(m, bC, 25299745, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		s = bC
		t = cu
		u = cv
		v = cw
		w = cx
		x = cy
		y = cz
		z = cA
		A = cB
		B = cC
		C = cD
		D = cE
		E = cF
		F = 9
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dg, dh, di, dj, dk, c, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, l, ad, n, g, i, G, bG, H, ae, I int32
	var af, J, K, L, N, dA, dB, dC, dD, dE, dF, dG, ag, dH, bH, o int32
	var dI, dJ, aD, p, aE, bI, bJ, O, dK, P, aF, bK, bL, bM, dL, aG int32
	var bN, dM, aH, ah, ai, aI, dN, bO, bP, bQ, bR, bS, bT, Q, x, R int32
	var S, T, bU, aJ, bV, aK, bW, bX, y, aL, dO, aM, dP, bY, dQ, aN int32
	var aO, aP, aQ, dR, bZ, b0, b1, U, q, b2, e, r, b3, dS, b4, dT int32
	var j, z, V, dU, b5, b6, A, b7, b8, aj, aR, dV, b9, ca, dW, dX int32
	var ak, dY, cb, aS, aT, aU, dZ, cc, al, B, C, am, d0, cd, ce, aV int32
	var aW, aX, aY, aZ, d1, cf, a0, cg, ch, a1, W, X, Y, s, t, Z int32
	var d2, d3, an, ci, d4, a2, d5, d6, ao, d7, cj, ap, d8, aq, ck, cl int32
	var cm, d9, cn, D, a3, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, ea int32
	var ar, cy, cz, as, cA, cB, cC, at, au, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, eb, cN, aa, ec, ed, cO, cP, a4, cQ, av, cR, aw, cS int32
	var E, cT, cU, cV, cW, ee, ef, cX, cY, cZ, a5, a6, c0, a7, a8, a9 int32
	var ba, bb, ax, bc, eg, bd, eh, c1, ei, ej, u, v, c2, c3, w, ab int32
	var c4, c5, be, ek, ay, el, c6, ac, F, az, em, en, c7, c8, aA, aB int32
	var bf, eo, c9, ep, eq, aC, er, da, bg, bh, bi, es, db, bj, dc, dd int32
	var bk, bl, bm, bn, bo, bp, et, de, bq, eu, br, ev, k, ew, df, h int32
	var ex, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, ey int32
	var ez, eA, eB, eC, eD, d, eE, eF, eG int32
	f = 0
	dg = m.G1
	if dg == 2 {
		goto j
	}
	l = l0
	ad = l1
	n = l2
	g = l3
	i = l4
	G = l5
	bG = f
	H = f
	ae = f
	I = f
	af = f
	J = f
	K = f
	L = f
	N = f
k:
	dA = m.G1
	if dA == 2 {
		goto l
	}
	ag = f
m:
	dH = m.G1
	if dH == 0 {
		goto n
	}
	o = bG
o:
	dI = m.G1
	if dI == 0 {
		goto p
	}
	bP = l
	bQ = ad
	bR = n
	bS = o
	bT = ae
	Q = I
	x = af
	R = J
	S = K
	T = N
q:
	bU = bP
	aJ = bQ
	bV = bR
	aK = g
	bW = bS
	bX = H
	y = bT
	aL = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto s
	}
	aN = bU
	aO = bV
	aP = bW
	aQ = bX
t:
	dR = m.G1
	if dR == 0 {
		goto u
	}
	bZ = aJ
	b0 = aO
v:
	b1 = aN
	U = bZ
	q = b0
	b2 = aK
	e = aP
	r = aQ
	b3 = aL
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if dS == 0 {
		goto x
	}
	j = b1
	z = b2
	V = b3
y:
	dU = m.G1
	if dU == 0 {
		goto z
	}
	aj = z
	aR = V
A:
	dV = m.G1
	b9 = 0
	if base.B2i32(dV == b9)|base.B2i32(ag == b9) != 0 {
		goto B
	}
	ak = e
C:
	dY = m.G1
	if ak != 0 {
		goto D
	}
	cb = 1
E:
	if cb == 0 {
		h = ak
		goto a
	}
	aS = aj
	aT = ak
	aU = aR
d:
	dZ = m.G1
	if dZ != 0 {
		goto F
	}
	cc = j + 1
G:
	al = aS
	B = cc
	C = r
	am = aU
e:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	ce = j
I:
	aV = ce
	aW = al
	aX = B
	aY = C
	aZ = am
J:
	d1 = m.G1
	if d1 == 0 {
		goto K
	}
	cg = U
	ch = q
L:
	a1 = aV
	W = cg
	X = ch
	Y = aW
	s = aX
	t = aY
	Z = aZ
f:
	d2 = m.G1
	d3 = m.G1
	if d3 != 0 {
		goto M
	}
	an = base.B2i32(uint32(t) < uint32(s))
N:
	if an != 0 {
		goto O
	}
	ci = 1
P:
	if ci != 0 {
		goto Q
	}
	ap = s
R:
	d8 = m.G1
	if d8 == 0 {
		goto S
	}
	cl = an
	cm = y
T:
	d9 = m.G1
	if d9 == 0 {
		k = ap
		goto b
	}
	cn = cl
	D = W
	a3 = X
	co = Y
	cp = ap
	cq = t
	cr = cm
	cs = Q
	ct = x
	cu = R
	cv = S
	cw = Z
	cx = T
U:
	ea = m.G1
	if ea == 0 {
		goto V
	}
	cA = cn
	cB = cp
W:
	cC = cA
	at = D
	au = a3
	cD = co
	cE = cB
	cF = cq
	cG = cr
	cH = cs
	cI = ct
	cJ = cu
	cK = cv
	cL = cw
	cM = cx
X:
	eb = m.G1
	if eb == 0 {
		goto Y
	}
	cO = cC
	cP = at
	a4 = au
	cQ = cD
	av = cE
	cR = cF
	aw = cG
	cS = cH
	E = cI
	cT = cJ
	cU = cK
	cV = cL
	cW = cM
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	cY = cO
	cZ = cS
	a5 = cU
	a6 = cW
ab:
	c0 = cY
	a7 = cP
	a8 = a4
	a9 = cQ
	ba = av
	bb = cR
	ax = cZ
	bc = cT
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if eg != 0 {
		goto ad
	}
	bd = base.B2i32(aw == 0)
ae:
	eh = m.G1
	if eh == 0 {
		goto af
	}
	u = bd
	v = a7
	c2 = a8
	c3 = a9
ag:
	w = c2
	ab = c3
	c4 = ba
	c5 = bb
	be = bc
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = m.G1
	if ek == 0 {
		goto ai
	}
	ac = c4
	F = c5
	az = be
aj:
	em = m.G1
	if em == 0 {
		goto ak
	}
	aA = ac
	aB = F
	bf = az
al:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(ag == 2) != 0 {
		goto am
	}
	aC = aA
an:
	er = m.G1
	if aC != 0 {
		goto ao
	}
	da = 1
ap:
	if da == 0 {
		h = aC
		goto a
	}
	bg = aC
	bh = aB
	bi = bf
aq:
	es = m.G1
	if es == 0 {
		goto ar
	}
	dc = w
	dd = ab
as:
	bk = v
	bl = dc
	bm = dd
	bn = bg
	bo = bh
	bp = bi
g:
	et = m.G1
	if et == 0 {
		goto at
	}
	br = bn
au:
	ev = m.G1
	if ev == 0 {
		h = br
		goto a
	}
	k = br
b:
	ew = m.G1
	if ew != 0 {
		goto av
	}
	df = 0
aw:
	h = df
a:
	ex = m.G1
	if ex == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 60
	dk = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	du = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = dl
	ad = dz
	n = dm
	g = dn
	i = do
	G = dp
	bG = dq
	H = dr
	ae = ds
	I = dw
	af = dt
	J = dv
	K = du
	L = dx
	N = dy
	goto k
c:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bF
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bE
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 60
	m.StepsLeft = b
	return 0
l:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ag = dG
	goto m
n:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	o = bH
	goto o
p:
	if l == 0 {
		goto ay
	}
	if n == 0 {
		goto az
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	bK = 0
	bL = base.B2i32(ad == bK)
	if bL == bK {
		goto aA
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	dM = base.B2i32(g == 0)
	if g == 0 {
		cO = dM
		cP = bL
		a4 = P
		cQ = g
		av = aG
		cR = H
		aw = aF
		cS = I
		E = bN
		cT = J
		cU = K
		cV = L
		cW = N
		goto Z
	}
	aH = P
	ah = aG
	ai = bN
	aI = aF
aB:
	dN = base.B2i32(ai == 0)
	if ai == 0 {
		k = ah
		goto b
	}
	bO = 0
	bP = aH
	bQ = dN
	bR = P
	bS = ah
	bT = bO
	Q = ah + 4
	x = ai
	R = aH + 8
	S = aI
	T = base.B2i32(aI <= bO)
	goto q
ay:
	if ad == 0 {
		h = o
		goto a
	}
	dJ = base.B2i32(n == 0)
	if n == 0 {
		h = o
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn12628(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		cn = dJ
		D = aD
		a3 = n
		co = g
		cp = o
		cq = H
		cr = ae
		cs = I
		ct = af
		cu = J
		cv = K
		cw = L
		cx = N
		goto U
	}
	m.StepsLeft = b
	return -5
az:
	if g == 0 {
		k = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn12628(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	if p == 0 {
		goto aC
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aE == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	bI = Fn12627(m, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto h
	}
	O = -5
aE:
	dK = base.B2i32(O == 0)
	if O == 0 {
		cC = dK
		at = p
		au = l
		cD = g
		cE = O
		cF = H
		cG = ae
		cH = I
		cI = af
		cJ = J
		cK = K
		cL = L
		cM = N
		goto X
	}
	h = O
	goto a
aC:
	m.StepsLeft = b
	return -5
h:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(p+4))) = bJ
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aE
	O = bJ
	goto aE
aD:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto h
aA:
	if g != 0 {
		k = o
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	dL = *(*int32)(unsafe.Add(a, uint32(bM)))
	aH = bM
	ah = P
	ai = aF
	aI = dL
	goto aB
s:
	aM = Q + y<<3
	dP = *(*int32)(unsafe.Add(a, uint32(aM)))
	bY = aM + 4
	dQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aN = bY
	aO = aM
	aP = dP
	aQ = dQ
	goto t
u:
	if T != 0 {
		a1 = aN
		W = aJ
		X = aO
		Y = aK
		s = aP
		t = aQ
		Z = aL
		goto f
	}
	bZ = S
	b0 = R
	goto v
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(q-4)))
	dT = *(*int32)(unsafe.Add(a, uint32(q)))
	j = dT
	z = b4
	V = base.B2i32(uint32(e) <= uint32(b4))
	goto y
z:
	if V == 0 {
		goto aF
	}
	b6 = base.B2i32(uint32(z) <= uint32(r))
	if b6 == 0 {
		goto aG
	}
	A = z - 1
	b7 = base.B2i32(uint32(j) < uint32(r))
	if b7 == 0 {
		goto aH
	}
	b8 = base.B2i32(uint32(A) < uint32(e))
	if uint32(A) < uint32(e) {
		aS = A
		aT = e
		aU = b8
		goto d
	}
	aj = A
	aR = b8
	goto A
aF:
	b5 = base.B2i32(uint32(e) <= uint32(j))
	if uint32(e) <= uint32(j) {
		aS = b5
		aT = e
		aU = V
		goto d
	}
	aV = j
	aW = b5
	aX = e
	aY = r
	aZ = V
	goto J
aG:
	al = z
	B = z
	C = r
	am = b6
	goto e
aH:
	al = A
	B = e
	C = A
	am = b7
	goto e
B:
	ca = 1
	m.StepsLeft = b - 1
	dW = Fn8961(m, i, G, e, aj, ca)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == ca {
		bs = j
		bt = U
		bu = q
		bv = aj
		bw = e
		bx = r
		by = y
		bz = Q
		bA = x
		bB = R
		bC = S
		bD = aR
		bE = T
		bF = 0
		goto c
	}
	ak = dW
	goto C
D:
	cb = dY
	goto E
F:
	cc = aT
	goto G
H:
	cd = base.B2i32(uint32(C) < uint32(B))
	if uint32(C) < uint32(B) {
		a1 = cd
		W = U
		X = q
		Y = al
		s = B
		t = C
		Z = am
		goto f
	}
	ce = cd
	goto I
K:
	cf = q + 8
	a0 = U - 1
	if a0 != 0 {
		b1 = aV
		U = a0
		q = cf
		b2 = aW
		e = aX
		r = aY
		b3 = aZ
		goto w
	}
	cg = a0
	ch = cf
	goto L
M:
	an = a1
	goto N
O:
	ci = d2
	goto P
Q:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ag == 1) != 0 {
		goto aI
	}
	ao = s
aJ:
	d7 = m.G1
	if ao != 0 {
		goto aK
	}
	cj = 1
aL:
	if cj == 0 {
		h = ao
		goto a
	}
	ap = ao
	goto R
aI:
	a2 = 1
	m.StepsLeft = b - 1
	d5 = Fn8961(m, i, G, s, t, a2)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == a2 {
		bs = an
		bt = W
		bu = X
		bv = Y
		bw = s
		bx = t
		by = y
		bz = Q
		bA = x
		bB = R
		bC = S
		bD = Z
		bE = T
		bF = a2
		goto c
	}
	ao = d5
	goto aJ
aK:
	cj = d7
	goto aL
S:
	aq = y + 1
	ck = base.B2i32(x != aq)
	if x != aq {
		bU = ck
		aJ = W
		bV = X
		aK = Y
		bW = ap
		bX = t
		y = aq
		aL = Z
		goto r
	}
	cl = ck
	cm = aq
	goto T
V:
	ar = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if ar == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	cy = Fn12627(m, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto i
	}
	as = -5
aN:
	if as != 0 {
		h = as
		goto a
	}
	cA = ar
	cB = as
	goto W
i:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(D+4))) = cz
	*(*int32)(unsafe.Add(a, uint32(D+8))) = ar
	as = cz
	goto aN
aM:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto i
Y:
	cN = 4
	aa = *(*int32)(unsafe.Add(a, uint32(au+cN)))
	*(*int32)(unsafe.Add(a, uint32(at+cN))) = aa
	if aa == 0 {
		k = aa
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	base.MemoryCopy(m, ec, ed, aa)
	k = aa
	goto b
aa:
	ef = base.B2i32(E == 0)
	if E == 0 {
		k = av
		goto b
	}
	cX = 4
	cY = ef
	cZ = 0
	a5 = av + cX
	a6 = a4 + cX
	goto ab
ad:
	bd = c0
	goto ae
af:
	if bd != 0 {
		bk = a7
		bl = a8
		bm = a9
		bn = ba
		bo = bb
		bp = bc
		goto g
	}
	c1 = a5 + ax<<3
	ei = *(*int32)(unsafe.Add(a, uint32(c1)))
	ej = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	u = ej
	v = ei
	c2 = a6
	c3 = aw
	goto ag
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	el = base.B2i32(uint32(u) < uint32(ay))
	if uint32(u) < uint32(ay) {
		bk = v
		bl = w
		bm = ab
		bn = ay
		bo = el
		bp = be
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ac = ay
	F = c6
	az = base.B2i32(uint32(c6) < uint32(v))
	goto aj
ak:
	if az != 0 {
		bg = ac
		bh = F
		bi = az
		goto aq
	}
	en = base.B2i32(uint32(u) < uint32(F))
	if uint32(u) < uint32(F) {
		goto aO
	}
	c7 = F
aP:
	if uint32(ac) < uint32(v) {
		goto aQ
	}
	c8 = ac
aR:
	aA = c8
	aB = c7
	bf = en
	goto al
aO:
	c7 = u
	goto aP
aQ:
	c8 = v
	goto aR
am:
	c9 = 1
	m.StepsLeft = b - 1
	ep = Fn8961(m, i, G, aA, aB, c9)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == c9 {
		bs = u
		bt = v
		bu = w
		bv = ab
		bw = aA
		bx = aB
		by = aw
		bz = ax
		bA = E
		bB = bf
		bC = a5
		bD = cV
		bE = a6
		bF = 2
		goto c
	}
	aC = ep
	goto an
ao:
	da = er
	goto ap
ar:
	db = w + 8
	bj = ab - 1
	if bj != 0 {
		w = db
		ab = bj
		c4 = bg
		c5 = bh
		be = bi
		goto ah
	}
	dc = db
	dd = bj
	goto as
at:
	de = 0
	bq = ax + 1
	eu = base.B2i32(E != bq)
	if E != bq {
		c0 = eu
		a7 = bk
		a8 = bl
		a9 = bm
		ba = de
		bb = bo
		ax = bq
		bc = bp
		goto ac
	}
	br = de
	goto au
av:
	df = k
	goto aw
ax:
	m.StepsLeft = b
	return h
}
func Fn9325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bH, bI, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, e, x, O, a3, as, at int32
	var au, av, aw, a4, ax, ay, az, aA, aB, aC, aD, a5, aE, b5, b6, b7 int32
	var b8, b9, ca, cb, H, cc, cd, a6, a7, ce, cf, P, y, aF, cg, a8 int32
	var ch, ci, I, cj, ck, aG, a9, z, A, B, C, D, v, n, o, s int32
	var t, p, u, q, r, cl, ba, cm, cn, co, Q, cp, cq, bb, bc, aH int32
	var R, h, i, cr, bd, cs, be, bf, g, j, aI, k, bg, l, bh, ct int32
	var cu, aJ, w, cv, S, bi, bj, cw, cx, T, U, cy, cz, cA, J, cB int32
	var bk, cC, bl, cD, bm, V, bn, bo, bp, bq, K, W, br, cE, bs, aK int32
	var bt, X, bu, Y, cF, bv, aL, aM, cG, bw, cH, bx, Z, aN, aO, aP int32
	var aQ, aR, aS, cI, by, aT, aU, L, bz, aV, aW, aX, aY, cJ, aZ, aa int32
	var cK, cL, cM, E, cN, cO, cP, bA, a0, cQ, cR, bB, cS, cT, bC, F int32
	var cU, bD, a1, bE, a2, N, bF, ab, cV, ac, cW, bG, G, cX, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, cY, cZ, c0 int32
	var c1, c2, c3, d, c4, c5, c6 int32
	f = 0
	bH = m.G1
	if bH == 2 {
		goto f
	}
	e = l0
	x = l1
	O = l2
	a3 = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	a4 = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	a5 = f
	aE = f
g:
	b5 = m.G1
	if b5 == 2 {
		goto h
	}
	H = f
i:
	cc = m.G1
	if cc == 0 {
		goto j
	}
	P = a3
	y = a4
	aF = a5
k:
	cg = m.G1
	a8 = 0
	if base.B2i32(cg == a8)|base.B2i32(H == a8) != 0 {
		goto l
	}
	I = as
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	a9 = P
	z = av
	A = ay
	B = az
	C = aA
	D = aB
o:
	v = a9
	n = I
	o = at
	s = au
	t = aw
	p = ax
	u = aC
	q = aD
	r = aE
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(H == 1) != 0 {
		goto p
	}
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	Q = v
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	aH = Q
	R = s
	h = t
	i = u
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	be = aH
	bf = n
	g = q
	j = r
w:
	aI = be
	k = bf
	bg = o
	l = R
	bh = p
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto y
	}
	aJ = bg
	w = bh
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	T = aI
	U = aJ
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(H == 2) != 0 {
		goto C
	}
	J = U
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	bo = T
	bp = J
	bq = w
F:
	K = bo
	W = bp
	br = bq
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	Y = br
I:
	cF = m.G1
	if Y&base.B2i32(cF == 0) != 0 {
		v = K
		n = k
		o = W
		s = l
		t = h
		p = Y
		u = i
		q = g
		r = j
		goto a
	}
	bv = K
	aL = W
	aM = Y
J:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	bx = bv
L:
	Z = bx
	aN = k
	aO = aL
	aP = l
	aQ = aM
	aR = g
	aS = j
d:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	by = Z
	aT = aN
	aU = aO
	L = aP
	bz = h
	aV = aQ
	aW = i
	aX = aR
	aY = aS
N:
	cJ = m.G1
	if cJ == 0 {
		goto O
	}
	aZ = by
	aa = bz
P:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(H == 3) != 0 {
		goto Q
	}
	E = aT
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
T:
	cP = m.G1
	if cP == 0 {
		goto U
	}
	bA = L
V:
	a0 = bA
W:
	cQ = m.G1
	if cQ == 0 {
		goto X
	}
	bB = a0
Y:
	cS = m.G1
	if cS != 0 {
		goto Z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bC = cT
aa:
	F = bC
ab:
	cU = m.G1
	if cU == 0 {
		goto ac
	}
	bG = x
ad:
	G = bG
b:
	cX = m.G1
	if cX == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 76
	bL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = bM
	x = b4
	O = bN
	a3 = bO
	as = bP
	at = bQ
	au = bR
	av = bU
	aw = bS
	a4 = bT
	ax = bV
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	aD = b1
	a5 = b2
	aE = b3
	goto g
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aq
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 76
	m.StepsLeft = b
	return 0
h:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	H = cb
	goto i
j:
	cd = m.G0
	a6 = cd - 16
	m.G0 = a6
	a7 = e + 8
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	P = cf
	y = a6
	aF = a7
	goto k
l:
	m.StepsLeft = b - 1
	ch = m.T0[P].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		ad = P
		ae = as
		af = at
		ag = au
		ah = av
		ai = aw
		aj = ax
		ak = ay
		al = az
		am = aA
		an = aB
		ao = aC
		ap = aD
		aq = aE
		ar = 0
		goto c
	}
	I = ch
	goto m
n:
	ck = base.B2i32(I == -1)
	if I == -1 {
		goto af
	}
	aG = I
ag:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	a9 = ck
	z = e + 20
	A = e + 3
	B = aG
	C = e + 16
	D = e + 12
	goto o
af:
	aG = 0
	goto ag
p:
	m.StepsLeft = b - 1
	Fn9326(m, e)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cm = m.G1
	if cm == ba {
		ad = v
		ae = n
		af = o
		ag = s
		ah = z
		ai = t
		aj = p
		ak = A
		al = B
		am = C
		an = D
		ao = u
		ap = q
		aq = r
		ar = ba
		goto c
	}
	goto q
r:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Q = base.B2i32(4 < uint32(co))
	goto s
t:
	if Q != 0 {
		by = Q
		aT = n
		aU = o
		L = s
		bz = t
		aV = p
		aW = u
		aX = q
		aY = r
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = base.B2i32(uint32(bb) < uint32(bc))
	R = bb
	h = cq
	i = bc
	goto u
v:
	if aH != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(z)))
		cs = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		be = h
		bf = bd + R*12
		g = bd
		j = cs
		goto w
	}
	Z = h
	aN = n
	aO = o
	aP = R
	aQ = p
	aR = q
	aS = r
	goto d
y:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = 0
	w = base.B2i32(B != cu)
	goto z
A:
	if w != 0 {
		K = aI
		W = aJ
		br = w
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if x != S {
		cw = *(*int32)(unsafe.Add(a, uint32(aF)))
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		T = cx
		U = S
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = base.B2i32(g != bi)
	if g != bi {
		v = bj
		n = k
		o = S
		s = l
		t = h
		p = w
		u = i
		q = g
		r = j
		goto a
	}
	bv = bj
	aL = S
	aM = w
	goto J
C:
	m.StepsLeft = b - 1
	cz = m.T0[T].(func(*base.Module, int32, int32) int32)(m, x, U)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ad = T
		ae = k
		af = U
		ag = l
		ah = z
		ai = h
		aj = w
		ak = A
		al = B
		am = C
		an = D
		ao = i
		ap = g
		aq = j
		ar = 2
		goto c
	}
	J = cz
	goto D
E:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cC = base.B2i32(j != bk)
	if j != bk {
		v = cC
		n = k
		o = J
		s = l
		t = h
		p = w
		u = i
		q = g
		r = j
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	cD = base.B2i32(i != bl)
	if i != bl {
		v = cD
		n = k
		o = J
		s = l
		t = h
		p = w
		u = i
		q = g
		r = j
		goto a
	}
	bm = base.B2i32(J == 0)
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	bn = base.B2i32(h != V)
	if h != V {
		v = V
		n = k
		o = bm
		s = l
		t = h
		p = bn
		u = i
		q = g
		r = j
		goto a
	}
	bo = V
	bp = bm
	bq = bn
	goto F
H:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = base.B2i32(g != bs)
	if g != bs {
		goto e
	}
	if W != 0 {
		goto e
	}
	bt = k + 12
	X = l + 1
	bu = base.B2i32(i != X)
	if i != X {
		aI = K
		k = bt
		bg = bu
		l = X
		bh = aK
		goto x
	}
	Z = K
	aN = bt
	aO = bu
	aP = X
	aQ = aK
	aR = g
	aS = j
	goto d
e:
	Y = aK
	goto I
K:
	bw = l + 2
	switch bw {
	case 0:
		v = bw
		n = k
		o = aL
		s = l
		t = h
		p = aM
		u = i
		q = g
		r = j
		goto a
	case 1:
	default:
		a0 = l
		goto W
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bx = cH
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = Z + 1
	F = -1
	goto ab
O:
	aZ = y + 12
	aa = y + 8
	goto P
Q:
	m.StepsLeft = b - 1
	cL = Fn9327(m, e, aZ, x, aa)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ad = aZ
		ae = aT
		af = aU
		ag = L
		ah = z
		ai = aa
		aj = aV
		ak = A
		al = B
		am = C
		an = D
		ao = aW
		ap = aX
		aq = aY
		ar = 3
		goto c
	}
	E = cL
	goto R
S:
	cO = base.B2i32(E == -2)
	if E == -2 {
		v = cO
		n = E
		o = aU
		s = L
		t = aa
		p = aV
		u = aW
		q = aX
		r = aY
		goto a
	}
	goto T
U:
	if E == -1 {
		bB = L
		goto Y
	}
	bA = E - 2
	goto V
X:
	cR = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(cR+a0*12+8))) = O
	G = 1
	goto b
Z:
	bC = bB
	goto aa
ac:
	bD = e + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = a1 + 1
	bE = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a2 = bE + a1*12
	*(*int32)(unsafe.Add(a, uint32(a2))) = B
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = O
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = x
	N = 0
	if F == -1 {
		G = N
		goto b
	}
	bF = 2
	ab = a1 + bF
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ac = int32(int64(bE) + int64(int32(12)<<(uint(cV)%32)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e+bF))))
	switch cW {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ac+F<<2))) = ab
	bG = N
	goto ad
aj:
	*(*int32)(unsafe.Add(a, uint32(ac+F<<2))) = ab
	G = N
	goto b
ai:
	*(*uint16)(unsafe.Add(a, uint32(ac+F<<1))) = uint16(ab)
	G = N
	goto b
ah:
	*(*uint8)(unsafe.Add(a, uint32(ac+F))) = uint8(ab)
	G = N
	goto b
ae:
	m.G0 = y + 16
	m.StepsLeft = b
	return G
}
func Fn9716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cJ, cK, cL, cM, cN, E, cO, cP, cQ, cR, cS, cT, c, k, bo int32
	var U, bp, o, cU, cV, cW, cX, cY, cZ, c0, d, c1, c2, bq, aj, p int32
	var c3, br, c4, bs, aF, c5, bt, aG, c6, c7, c8, c9, da, F, db, dc int32
	var dd, de, df, dg, ak, al, aH, am, aI, bu, dh, V, di, dj, dk, dl int32
	var dm, dn, do, aJ, dp, bv, aK, dq, dr, r, ds, dt, bw, W, du, aL int32
	var aM, bx, dv, aN, by, dw, bz, dx, dy, bA, bB, bC, bD, dz, dA, dB int32
	var dC, dD, dE, G, dF, dG, dH, bE, dI, X, dJ, dK, bF, bG, bH, an int32
	var dL, aO, dM, dN, dO, dP, dQ, H, dR, dS, dT, dU, dV, dW, ao, ap int32
	var aP, aq, aQ, bI, dX, Y, dY, dZ, d0, d1, d2, d3, d4, aR, d5, bJ int32
	var aS, d6, d7, s, d8, d9, bK, Z, ea, aT, aU, bL, eb, aV, bM, ec int32
	var bN, ed, ee, bO, bP, bQ, bR, ef, eg, eh, ei, ej, ek, I, el, em int32
	var en, bS, bT, eo, aa, ep, bU, bV, l, u, eq, er, bW, bX, bY, aW int32
	var es, aX, et, eu, ev, ew, ex, ar, ey, ez, eA, eB, as, aY, aZ, a0 int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, bZ, b0, b1, eK, eL, b2, eM, eN int32
	var eO, eP, eQ, eR, eS, at, eT, eU, eV, b3, eW, au, eX, eY, eZ, J int32
	var e0, y, e1, e2, e3, e4, b4, e5, e6, a1, e7, b5, e8, a2, e9, fa int32
	var b6, K, fb, fc, b7, fd, fe, b8, b9, a3, ff, fg, z, fh, fi, fj int32
	var ca, fk, cb, a4, fl, cc, L, av, ab, fm, fn, fo, ac, fp, fq, fr int32
	var N, v, O, fs, cd, ft, fu, ad, fv, ce, cf, P, q, cg, fw, ch int32
	var fx, a5, a6, fy, A, ae, fz, fA, fB, t, fC, fD, fE, fF, B, fG int32
	var fH, fI, C, fJ, fK, fL, aw, fM, fN, fO, a7, fP, n, ax, af, ag int32
	var D, fQ, fR, ay, fS, fT, fU, w, fV, fW, fX, az, ah, fY, ci, fZ int32
	var f0, x, f1, f2, f3, f4, f5, f6, cj, f7, f8, a8, aA, f9, ga, gb int32
	var gc, gd, ge, gf, a9, gg, ck, gh, gi, ba, gj, gk, cl, gl, cm, cn int32
	var gm, gn, gp, gq, gr, gs, co, gt, gu, gv, gw, gx, gy, gz, aB, Q int32
	var gA, cp, gB, gC, R, gD, gE, gF, gG, gH, gI, cq, gJ, gK, bb, aC int32
	var gL, gM, gN, gO, gP, gQ, gR, bc, gS, cr, gT, gU, bd, gV, gW, cs int32
	var gX, ct, cu, gY, gZ, g0, g1, g2, g3, cv, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, cw, be, cx, cy, cz, cA, hc, bf, aD, bg, bh, bi, hd, cB int32
	var he, hf, hg, hh, hi, bj, hj, hk, hl, ai, bk, cC, hm, hn, ho, hp int32
	var hq, hr, hs, bl, ht, hu, aE, cD, hv, cE, cF, hw, hx, hy, hz, bm int32
	var hA, cG, hB, hC, cH, cI, hD, hE, hF, hG, hH, hI, bn, hJ, hK, hL int32
	var hM, hN, e, f, g, h, i, j, hO, hP, hQ, hR, hS, hT, S, hU int32
	var hV, hW int32
	_, _ = gk, gW
	T = 0
	cJ = m.G1
	if cJ == 2 {
		goto y
	}
	c = l0
	k = l1
	bo = T
	U = T
	bp = T
	o = T
z:
	cU = m.G1
	if cU == 2 {
		goto A
	}
	d = T
B:
	c1 = m.G1
	if c1 == 0 {
		goto C
	}
	aj = bo
	p = bp
D:
	c3 = m.G1
	if c3 == 0 {
		goto E
	}
	aF = aj
F:
	c5 = m.G1
	bt = 0
	if base.B2i32(c5 == bt)|base.B2i32(d == bt) != 0 {
		goto G
	}
	X = aF
H:
	dJ = m.G1
	if dJ == 0 {
		goto I
	}
	an = X
f:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	aa = an
K:
	ep = m.G1
	if ep == 0 {
		goto L
	}
	bV = U
M:
	l = aa
	u = bV
g:
	eq = m.G1
	if eq == 0 {
		goto N
	}
	aW = k
O:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 2) != 0 {
		goto P
	}
	au = aW
Q:
	eX = m.G1
	if eX == 0 {
		goto R
	}
	L = au
	av = l
	ab = u
S:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	ac = av
U:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	fr = m.G1
	if fr == 0 {
		P = L
		q = ac
		cg = ab
		goto X
	}
	N = L
	v = ac
	O = ab
b:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	ad = N
Z:
	fv = m.G1
	if fv == 0 {
		goto aa
	}
	cf = O
ab:
	P = ad
	q = v
	cg = cf
X:
	fw = m.G1
	if fw == 0 {
		goto ac
	}
	A = cg
	ae = o
ad:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	t = P
af:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 7) != 0 {
		goto ag
	}
ah:
	fE = m.G1
	if fE == 0 {
		goto ai
	}
	B = ae
aj:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	C = A
al:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
an:
	fL = m.G1
	if fL == 0 {
		goto ao
	}
	aw = c
ap:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
	a7 = aw
ar:
	fP = m.G1
	if fP == 0 {
		be = a7
		cx = t
		cy = q
		cz = C
		cA = B
		goto as
	}
	n = a7
	ax = t
	af = q
	ag = C
	D = B
c:
	fQ = m.G1
	if fQ == 0 {
		goto at
	}
	ay = ax
au:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 11) != 0 {
		goto av
	}
	w = af
aw:
	fV = m.G1
	if fV == 0 {
		goto ax
	}
	az = ay
	ah = ag
ay:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 12) != 0 {
		goto az
	}
	x = az
aA:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 13) != 0 {
		goto aB
	}
aC:
	gx = m.G1
	if gx == 0 {
		goto aD
	}
	aB = ah
	Q = D
aE:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 14) != 0 {
		goto aF
	}
	R = aB
aG:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 15) != 0 {
		goto aH
	}
aI:
	g8 = m.G1
	if g8 == 0 {
		goto aJ
	}
aK:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(d == 16) != 0 {
		goto aL
	}
	cw = n
aM:
	be = cw
	cx = x
	cy = w
	cz = R
	cA = Q
as:
	hc = m.G1
	if hc == 0 {
		goto aN
	}
	bf = be
	aD = cx
	bg = cy
	bh = cz
	bi = cA
h:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(d == 17) != 0 {
		goto aO
	}
aP:
	hN = m.G1
	if hN == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cO
	k = cT
	bo = cP
	U = cQ
	bp = cR
	o = cS
	goto z
a:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = j
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = i
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 24
	m.StepsLeft = b
	return 0
A:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	d = c0
	goto B
C:
	c2 = m.G0
	bq = c2 - 32
	m.G0 = bq
	aj = base.B2i32(k == 0)
	p = bq
	goto D
E:
	if aj != 0 {
		an = aj
		goto f
	}
	br = k & 3
	if br != 0 {
		an = br
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = base.B2i32(2 <= uint32(c4&31-5))
	if bs != 0 {
		aF = bs
		goto F
	}
	l = k
	u = U
	goto g
G:
	aG = 0
	c6 = m.G1
	if c6 == 2 {
		goto aR
	}
	ak = k
	al = 5
	aH = 25250284
	am = 3377
	aI = aG
	bu = aG
aS:
	dh = m.G1
	if dh != 0 {
		goto aT
	}
	V = 2
aU:
	di = m.G1
	if di == 2 {
		goto aV
	}
	aJ = aG
aW:
	dp = m.G1
	bv = 0
	if base.B2i32(dp == bv)|base.B2i32(aJ == bv) != 0 {
		goto aX
	}
	r = aI
aY:
	ds = m.G1
	if ds == 0 {
		goto aZ
	}
	aN = al
	by = V
a0:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(aJ == 1) != 0 {
		goto a1
	}
a2:
	dy = m.G1
	if dy == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dI = m.G1
	if dI == 1 {
		e = c
		f = k
		g = aF
		h = U
		i = o
		j = 0
		goto a
	}
	X = bE
	goto H
j:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bD
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bB
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	bE = 0
	goto i
aR:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 24
	da = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	df = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ak = db
	al = dc
	aH = dd
	am = de
	aI = df
	bu = dg
	goto aS
aT:
	V = bu
	goto aU
aV:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aJ = do
	goto aW
aX:
	aK = 0
	m.StepsLeft = b - 1
	dq = Fn10952(m, ak, am, aK, aK)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bA = al
		bB = V
		bC = aI
		bD = aK
		goto j
	}
	r = dq
	goto aY
aZ:
	switch r - 2 {
	case 0, 8:
		bx = V
		goto a4
	default:
	}
	if r == 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = V
	aM = dt & 31
l:
	if aM != al {
		goto a5
	}
	bx = r
a4:
	bE = bx
	goto i
a5:
	m.StepsLeft = b - 1
	dv = Fn9894(m, am)
	a = m.M
	b = m.StepsLeft
	aN = dv
	by = aL
	goto a0
k:
	bw = 1
	W = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(W) <= 5)&(int32(base.Ui32(int32(43))>>(uint(W)%32))&bw) == 0 {
		aL = W
		aM = r&bw | 20
		goto l
	}
	du = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[48])))
	aL = W
	aM = du
	goto l
a1:
	m.StepsLeft = b - 1
	Fn5045(m, ak, aH, aN, r)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dx = m.G1
	if dx == bz {
		bA = aN
		bB = by
		bC = r
		bD = bz
		goto j
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dK = base.B2i32(X != 2)
	if X != 2 {
		l = X
		u = dK
		goto g
	}
	bF = 2
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = base.B2i32(bG&31 == 6)
	if bG&31 == 6 {
		N = k
		v = bF
		O = bH
		goto b
	}
	bf = c
	aD = k
	bg = bF
	bh = bH
	bi = o
	goto h
J:
	aO = 0
	dM = m.G1
	if dM == 2 {
		goto a6
	}
	ao = k
	ap = 5
	aP = 25250284
	aq = 3377
	aQ = aO
	bI = aO
a7:
	dX = m.G1
	if dX != 0 {
		goto a8
	}
	Y = 2
a9:
	dY = m.G1
	if dY == 2 {
		goto ba
	}
	aR = aO
bb:
	d5 = m.G1
	bJ = 0
	if base.B2i32(d5 == bJ)|base.B2i32(aR == bJ) != 0 {
		goto bc
	}
	s = aQ
bd:
	d8 = m.G1
	if d8 == 0 {
		goto be
	}
	aV = ap
	bM = Y
bf:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aR == 1) != 0 {
		goto bg
	}
bh:
	ee = m.G1
	if ee == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = 1
	eo = m.G1
	if eo == bT {
		e = c
		f = k
		g = an
		h = U
		i = o
		j = bT
		goto a
	}
	aa = bS
	goto K
n:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bR
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bP
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 24
	bS = 0
	goto m
a6:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	dS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ao = dR
	ap = dS
	aP = dT
	aq = dU
	aQ = dV
	bI = dW
	goto a7
a8:
	Y = bI
	goto a9
ba:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aR = d4
	goto bb
bc:
	aS = 0
	m.StepsLeft = b - 1
	d6 = Fn10952(m, ao, aq, aS, aS)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bO = ap
		bP = Y
		bQ = aQ
		bR = aS
		goto n
	}
	s = d6
	goto bd
be:
	switch s - 2 {
	case 0, 8:
		bL = Y
		goto bj
	default:
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = Y
	aU = d9 & 31
p:
	if aU != ap {
		goto bk
	}
	bL = s
bj:
	bS = bL
	goto m
bk:
	m.StepsLeft = b - 1
	eb = Fn9894(m, aq)
	a = m.M
	b = m.StepsLeft
	aV = eb
	bM = aT
	goto bf
o:
	bK = 1
	Z = base.I32_rotl(s, int32(31))
	if base.B2i32(uint32(Z) <= 5)&(int32(base.Ui32(int32(43))>>(uint(Z)%32))&bK) == 0 {
		aT = Z
		aU = s&bK | 20
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[48])))
	aT = Z
	aU = ea
	goto p
bg:
	m.StepsLeft = b - 1
	Fn5045(m, ao, aP, aV, s)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ed = m.G1
	if ed == bN {
		bO = aV
		bP = bM
		bQ = s
		bR = bN
		goto n
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bU = base.B2i32(aa == 2)
	if aa == 2 {
		bf = c
		aD = k
		bg = aa
		bh = bU
		bi = o
		goto h
	}
	bV = bU
	goto M
N:
	er = base.B2i32(l == 0)
	if l == 0 {
		N = er
		v = l
		O = u
		goto b
	}
	bW = l & 3
	if bW != 0 {
		N = bW
		v = l
		O = u
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = base.B2i32(bX&31 != 6)
	if bX&31 != 6 {
		N = bY
		v = l
		O = u
		goto b
	}
	aW = bY
	goto O
P:
	aX = 0
	et = m.G1
	if et == 2 {
		goto bl
	}
	as = l
	aY = c
	aZ = aX
	a0 = aX
bm:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto bn
	}
	bZ = aX
bo:
	if base.B2i32(eC == 0)|base.B2i32(bZ == 0) != 0 {
		goto bp
	}
	b2 = as
bq:
	eM = m.G1
	if eM == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eW = m.G1
	if eW == 1 {
		e = c
		f = aW
		g = l
		h = u
		i = o
		j = 2
		goto a
	}
	au = b3
	goto Q
bl:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(ar)))
	ez = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ey
	aY = ez
	aZ = eA
	a0 = eB
	goto bm
bs:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = b1
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	b3 = 0
	goto q
bn:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bZ = eJ
	goto bo
bp:
	b0 = 1
	b1 = 0
	m.StepsLeft = b - 1
	eK = Fn8680(m, as, aY, aZ, a0, b0, b1)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == b0 {
		goto bs
	}
	b2 = eK
	goto bq
br:
	b3 = b2
	goto q
R:
	eY = base.B2i32(au < 0)
	if au < 0 {
		n = c
		ax = eY
		af = l
		ag = u
		D = o
		goto c
	}
	eZ = m.G0
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(eZ-16)+12)) = J
	e0 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	y = e0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if e1 != 0 {
		goto bu
	}
bv:
	e3 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4&2147418113 == 1717960705 {
		goto bw
	}
	b4 = y + 28
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	e6 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(b4) < uint32(e5+e6<<2) {
		y = b4
		goto bt
	}
d:
	b8 = J + 68
bx:
	b9 = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if a3 == 0 {
		z = b9
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ff&126976 != 8192 {
		z = b9
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	z = fg
r:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fh&32 != 0 {
		goto by
	}
	ca = z + 36
	fk = *(*int32)(unsafe.Add(a, uint32(z+28)))
	cb = ca
	a4 = ca + fk<<2
bz:
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	av = fl - cc
	ab = a4
	goto S
s:
	b8 = K - 8
	goto bx
e:
	fb = *(*int32)(unsafe.Add(a, uint32(J - -64)))
	if fb == K {
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	b7 = 5
	if fc&b7 != b7 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K+4)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+1)))
	if fe&1 == 0 {
		goto s
	}
	goto d
bw:
	fa = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(fa+4)))
	if b6 == 0 {
		goto d
	}
	K = b6
	goto e
bA:
	a1 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if e7&2 != 0 {
		K = a1
		goto e
	}
	b5 = a1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b5-4)))
	a2 = e8 & -4
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if e9&2 == 0 {
		b5 = a2
		goto bB
	}
	K = a2
	goto e
bu:
	e2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if e2 != 0 {
		goto bA
	}
	goto bv
by:
	fi = *(*int32)(unsafe.Add(a, uint32(z+44)))
	fj = *(*int32)(unsafe.Add(a, uint32(z+48)))
	cb = fi
	a4 = fj
	goto bz
T:
	m.StepsLeft = b - 1
	fn = Fn9529(m, c, L, av)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = L
		g = av
		h = ab
		i = o
		j = 3
		goto a
	}
	ac = fn
	goto U
V:
	m.StepsLeft = b - 1
	Fn9509(m, ac, c)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		e = c
		f = L
		g = ac
		h = ab
		i = o
		j = 4
		goto a
	}
	goto W
Y:
	cd = 0
	m.StepsLeft = b - 1
	ft = Fn9575(m, c, v, cd, cd)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		e = c
		f = N
		g = v
		h = O
		i = o
		j = 5
		goto a
	}
	ad = ft
	goto Z
aa:
	ce = base.B2i32(ad < 0)
	if ad < 0 {
		n = c
		ax = ad
		af = v
		ag = ce
		D = o
		goto c
	}
	cf = ce
	goto ab
ac:
	ch = 12
	fx = *(*int32)(unsafe.Add(a, uint32(q+ch)))
	a5 = fx + P
	a6 = c + ch
	fy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fy < a5 {
		n = c
		ax = P
		af = q
		ag = a5
		D = a6
		goto c
	}
	A = a5
	ae = a6
	goto ad
ae:
	m.StepsLeft = b - 1
	fA = Fn9529(m, c, 0, P)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = c
		f = P
		g = q
		h = A
		i = ae
		j = 6
		goto a
	}
	t = fA
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9509(m, t, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		e = c
		f = t
		g = q
		h = A
		i = ae
		j = 7
		goto a
	}
	goto ah
ai:
	fF = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = fF - A
	goto aj
ak:
	m.StepsLeft = b - 1
	fH = Fn9529(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		e = c
		f = t
		g = q
		h = A
		i = B
		j = 8
		goto a
	}
	C = fH
	goto al
am:
	m.StepsLeft = b - 1
	Fn9509(m, C, c)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		e = c
		f = t
		g = q
		h = C
		i = B
		j = 9
		goto a
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	aw = p + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	fN = Fn3909(m, 3, aw)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = aw
		f = t
		g = q
		h = C
		i = B
		j = 10
		goto a
	}
	a7 = fN
	goto ar
at:
	fR = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = fR
	goto au
av:
	m.StepsLeft = b - 1
	fT = Fn9449(m, ay, n)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = n
		f = ay
		g = af
		h = ag
		i = D
		j = 11
		goto a
	}
	w = fT
	goto aw
ax:
	fW = *(*int32)(unsafe.Add(a, _consts[3]))
	fX = *(*int32)(unsafe.Add(a, _consts[55]))
	az = fW
	ah = fX
	goto ay
az:
	ci = 0
	m.StepsLeft = b - 1
	fZ = Fn9412(m, az, ci, ci, ah)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		e = n
		f = az
		g = w
		h = ah
		i = D
		j = 12
		goto a
	}
	x = fZ
	goto aA
aB:
	f2 = m.G1
	if f2 == 2 {
		goto bC
	}
	a8 = x
	aA = n
bD:
	f9 = m.G1
	if f9 == 2 {
		goto bE
	}
	a9 = 0
bF:
	gg = m.G1
	ck = 0
	if base.B2i32(gg == ck)|base.B2i32(a9 == ck) != 0 {
		goto bG
	}
	ba = aA
bH:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(a9 == 1) != 0 {
		goto bI
	}
t:
	gw = m.G1
	if gw == 1 {
		e = n
		f = x
		g = w
		h = ah
		i = D
		j = 13
		goto a
	}
	goto aC
bC:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 8
	f6 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	a8 = f7
	aA = f8
	goto bD
u:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = cn
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a8
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 8
	goto t
bE:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	a9 = gf
	goto bF
bG:
	m.StepsLeft = b - 1
	gh = Fn4504(m, aA)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		cm = aA
		cn = 0
		goto u
	}
	ba = gh
	goto bH
bI:
	m.StepsLeft = b - 1
	gk = Fn4536(m, a8, ba)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gl = m.G1
	if gl == cl {
		cm = ba
		cn = cl
		goto u
	}
	goto t
aD:
	gy = *(*int32)(unsafe.Add(a, _consts[3]))
	gz = *(*int32)(unsafe.Add(a, _consts[55]))
	aB = gy
	Q = gz
	goto aE
aF:
	cp = 0
	m.StepsLeft = b - 1
	gB = Fn9412(m, aB, cp, cp, Q)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		e = n
		f = x
		g = w
		h = aB
		i = Q
		j = 14
		goto a
	}
	R = gB
	goto aG
aH:
	gE = m.G1
	if gE == 2 {
		goto bJ
	}
	bb = R
	aC = n
bK:
	gL = m.G1
	if gL == 2 {
		goto bL
	}
	bc = 0
bM:
	gS = m.G1
	cr = 0
	if base.B2i32(gS == cr)|base.B2i32(bc == cr) != 0 {
		goto bN
	}
	bd = aC
bO:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bc == 1) != 0 {
		goto bP
	}
v:
	g7 = m.G1
	if g7 == 1 {
		e = n
		f = x
		g = w
		h = R
		i = Q
		j = 15
		goto a
	}
	goto aI
bJ:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 8
	gI = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	gK = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	bb = gJ
	aC = gK
	goto bK
w:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cu
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = bb
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = ct
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 8
	goto v
bL:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bc = gR
	goto bM
bN:
	m.StepsLeft = b - 1
	gT = Fn4504(m, aC)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		ct = aC
		cu = 0
		goto w
	}
	bd = gT
	goto bO
bP:
	m.StepsLeft = b - 1
	gW = Fn4536(m, bb, bd)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gX = m.G1
	if gX == cs {
		ct = bd
		cu = cs
		goto w
	}
	goto v
aJ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	goto aK
aL:
	m.StepsLeft = b - 1
	ha = Fn3909(m, 3, p)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		e = n
		f = x
		g = w
		h = R
		i = Q
		j = 16
		goto a
	}
	cw = ha
	goto aM
aN:
	m.G0 = p + 32
	m.StepsLeft = b
	return be
aO:
	cB = 0
	he = m.G1
	if he == 2 {
		goto bQ
	}
	ai = aD
	bk = 6
	cC = cB
bR:
	hm = m.G1
	if hm == 2 {
		goto bS
	}
	bl = cB
bT:
	ht = m.G1
	hu = m.G1
	if hu != 0 {
		goto bU
	}
	aE = base.B2i32(ai != 10)
bV:
	if aE != 0 {
		goto bW
	}
	cD = 1
bX:
	if cD != 0 {
		goto bY
	}
bZ:
	hy = m.G1
	if hy == 0 {
		goto b0
	}
	bm = aE
b1:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(bl == 1) != 0 {
		goto b2
	}
b3:
	hC = m.G1
	if hC == 0 {
		goto b4
	}
b5:
	hM = m.G1
	if hM == 1 {
		e = bf
		f = aD
		g = bg
		h = bh
		i = bi
		j = 17
		goto a
	}
	goto aP
bQ:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bj)))
	hk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ai = hj
	bk = hk
	cC = hl
	goto bR
x:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = cI
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cH
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 12
	goto b5
bS:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bl = hs
	goto bT
bU:
	aE = cC
	goto bV
bW:
	cD = ht
	goto bX
bY:
	hv = m.G1
	cE = 0
	if base.B2i32(hv == cE)|base.B2i32(bl == cE) != 0 {
		goto b6
	}
b7:
	hx = m.G1
	if hx == 0 {
		goto b8
	}
	goto bZ
b6:
	cF = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, cF)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		cH = aE
		cI = cF
		goto x
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	m.StepsLeft = b - 1
	hz = Fn5023(m, ai)
	a = m.M
	b = m.StepsLeft
	bm = hz
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5022(m, ai, bm, bk)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hB = m.G1
	if hB == cG {
		cH = bm
		cI = cG
		goto x
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bG, bH, bI, bJ, bK, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, J, x, T, E, U, K, aH, aI, aJ, V, aK, ar int32
	var aL, bY, bZ, b0, b1, b2, b3, b4, i, b5, b6, F, aM, b7, b8, W int32
	var aN, aO, aP, X, y, f, z, as, G, b9, Y, Z, ca, aQ, cb, cc int32
	var aa, cd, ce, cf, L, aR, aS, aT, aU, aV, ab, N, c, g, cg, aW int32
	var ac, ch, ci, at, ad, au, ae, cj, ck, aX, cl, av, cm, aw, cn, aY int32
	var aZ, a0, j, A, l, B, a1, co, af, cp, a2, n, a3, cq, cr, a4 int32
	var cs, ct, cu, cv, cw, a5, cx, cy, ag, a6, cz, cA, cB, cC, cD, cE int32
	var cF, a7, cG, cH, ah, cI, a8, ax, cJ, cK, H, cL, a9, cM, ba, cN int32
	var cO, cP, cQ, cR, cS, bb, cT, cU, cV, bc, cW, bd, h, cX, be, bf int32
	var ay, az, cY, bg, O, ai, cZ, bh, c0, bi, c1, c2, c3, c4, c5, c6 int32
	var c7, bj, c8, c9, da, db, dc, dd, de, bk, df, dg, aj, dh, bl, di int32
	var dj, aA, dk, dl, dm, dn, do, dp, bm, dq, dr, ds, dt, du, bn, dv int32
	var bo, ak, dw, aB, aC, dx, bp, dy, dz, dA, dB, dC, dD, dE, bq, dF int32
	var dG, dH, dI, dJ, dK, dL, br, dM, dN, al, dO, bs, dP, dQ, aD, dR int32
	var dS, dT, dU, dV, dW, bt, dX, dY, dZ, d0, d1, bu, d2, aE, d3, d4 int32
	var bv, am, an, d5, C, o, d6, d7, P, bw, d8, d9, ea, ao, eb, aF int32
	var ec, bx, ed, ee, by, D, Q, I, R, ef, ap, eg, eh, ei, aq, ej int32
	var ek, el, bz, bA, em, S, bB, aG, en, eo, bC, bD, ep, eq, bE, bF int32
	var p, q, r, s, t, u, v, w, er, es, et, eu, ev, ew, e, ex int32
	var ey, ez int32
	k = 0
	bG = m.G1
	if bG == 2 {
		goto j
	}
	J = l0
	x = l1
	T = l2
	E = l3
	U = l4
	K = l5
	aH = k
	aI = k
	aJ = k
	V = k
	aK = k
	ar = k
	aL = k
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	i = k
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	X = J
	y = aH
	f = aI
	z = aJ
	as = aK
	G = aL
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	Y = X
	Z = as
q:
	ca = m.G1
	aQ = 0
	if base.B2i32(ca == aQ)|base.B2i32(i == aQ) != 0 {
		goto r
	}
	aa = Y
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	aS = aa
	aT = y
	aU = Z
	aV = G
u:
	ab = aS
	N = aT
	c = aU
	g = aV
c:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	ad = ab
	au = N
	ae = ar
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	av = au
y:
	cm = m.G1
	if cm != 0 {
		goto z
	}
	aw = base.B2i32(av == -1)
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aZ = aw
	a0 = z
	j = ae
C:
	A = aZ
	l = av
	B = a0
	a1 = V
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co != 0 {
		goto E
	}
	af = base.B2i32(255 < uint32(l))
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	n = af
H:
	a3 = 1
	cq = m.G1
	if cq|n == 0 {
		h = l<<(uint(a3)%32) | a3
		goto I
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	bd = l
K:
	h = bd
I:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	az = A
M:
	cY = m.G1
	if cY == 0 {
		goto N
	}
	O = az
	ai = B
O:
	cZ = m.G1
	if O != 0 {
		goto P
	}
	bh = 1
Q:
	if bh != 0 {
		goto R
	}
	ak = O
S:
	dw = m.G1
	if dw == 0 {
		goto T
	}
	aB = ak
	aC = ai
U:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	aE = aB
W:
	d3 = m.G1
	if d3 == 0 {
		goto X
	}
	bv = aC
Y:
	am = aE
	an = bv
Z:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	C = am
	o = an
e:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto ab
	}
	P = base.B2i32(o == 0)
ac:
	if P != 0 {
		goto ad
	}
	bw = 1
ae:
	if bw != 0 {
		goto af
	}
	aF = P
ag:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
	by = h
ai:
	D = C
	Q = by
	I = o
	R = aF
b:
	ef = m.G1
	if ef != 0 {
		goto aj
	}
	ap = f + 12
ak:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 7) != 0 {
		goto al
	}
	aq = ap
am:
	ej = m.G1
	if ej == 0 {
		goto an
	}
ao:
	el = m.G1
	if el != 0 {
		goto ap
	}
	bz = base.B2i32(D != 0)
aq:
	bA = bz
ar:
	em = m.G1
	if em == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 52
	bK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = bL
	x = bX
	T = bM
	E = bN
	U = bO
	K = bP
	aH = bQ
	aI = bR
	aJ = bS
	V = bU
	aK = bT
	ar = bV
	aL = bW
	goto k
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = w
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = v
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 52
	m.StepsLeft = b
	return
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	i = b4
	goto m
n:
	b6 = m.G0
	F = b6 - 288
	m.G0 = F
	aM = J + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if b7&32 != 0 {
		goto au
	}
	W = aM
av:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aN
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = W
	aP = aO + W
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = aP
	X = base.B2i32(aO < 2)
	y = W
	f = F
	z = aP
	as = aN
	G = 1
	goto o
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	W = b8
	goto av
p:
	if X != 0 {
		ab = X
		N = y
		c = as
		g = G
		goto c
	}
	Y = f + 8
	Z = 0
	goto q
r:
	m.StepsLeft = b - 1
	cb = Fn4549(m, y, z, Y, K)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = Y
		q = y
		r = z
		s = V
		t = Z
		u = ar
		v = G
		w = 0
		goto a
	}
	aa = cb
	goto s
t:
	ce = base.B2i32(aa != 94)
	if aa != 94 {
		ab = ce
		N = y
		c = Z
		g = G
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = y + cf
	aR = base.B2i32(uint32(z) <= uint32(L))
	if uint32(z) <= uint32(L) {
		ab = aR
		N = L
		c = 0
		g = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	aS = aR
	aT = L
	aU = 1
	aV = 0
	goto u
v:
	if T != 0 {
		goto aw
	}
	ac = x + 256
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c|base.B2i32(ch == 0) != 0 {
		at = ac
		goto f
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ci)
	at = ac
f:
	base.MemoryFill(m, f+32, c, int32(256))
	ad = f + 12
	au = at
	ae = 0
	goto w
aw:
	aW = 256
	base.MemoryFill(m, x, int32(1), aW)
	*(*uint8)(unsafe.Add(a, uint32(x+aW))) = uint8(c)
	at = N
	goto f
x:
	m.StepsLeft = b - 1
	ck = Fn9793(m, ad, K)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cl = m.G1
	if cl == aX {
		p = ad
		q = au
		r = z
		s = V
		t = c
		u = ae
		v = g
		w = aX
		goto a
	}
	av = ck
	goto y
z:
	aw = ad
	goto A
B:
	if aw != 0 {
		bA = ae
		goto ar
	}
	aY = 0
	aZ = aY
	a0 = aY
	j = x + 256
	goto C
E:
	af = a1
	goto F
G:
	if af != 0 {
		n = base.B2i32(1073741823 < uint32(l))
		goto H
	}
	a2 = f + 32 + l
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(g)
	D = A
	Q = a2
	I = B
	R = af
	goto b
J:
	a4 = 0
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	ag = l
	a6 = a4
ay:
	cz = m.G1
	if cz == 2 {
		goto az
	}
	a7 = a4
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
	ah = a6
aC:
	cI = m.G1
	a8 = 0
	if base.B2i32(cI == a8)|base.B2i32(a7 == a8) != 0 {
		goto aD
	}
	H = ah
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cW = m.G1
	if cW == 1 {
		p = A
		q = l
		r = B
		s = n
		t = c
		u = j
		v = g
		w = 2
		goto a
	}
	bd = bc
	goto K
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	cy = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ag = cx
	a6 = cy
	goto ay
aG:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ag
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ah
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	bc = 0
	goto g
az:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a7 = cF
	goto aA
aB:
	cH = *(*int32)(unsafe.Add(a, _consts[50]))
	ah = cH
	goto aC
aD:
	ax = 1
	m.StepsLeft = b - 1
	cJ = Fn4117(m, ah, ax, ax)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == ax {
		goto aG
	}
	H = cJ
	goto aE
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9&16384 != 0 {
		goto aH
	}
	cM = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ag
	ba = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = ba
	bc = H
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(H))) = a9&-16744449 | 32768
	ba = ag
	goto aI
L:
	if A != 0 {
		C = A
		o = B
		goto e
	}
	if T != 0 {
		ay = A
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if be != 0 {
		ay = be
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bf != 0 {
		ay = bf
		goto d
	}
	D = 0
	Q = h
	I = B
	R = n
	goto b
d:
	az = ay
	goto M
N:
	if g != 0 {
		aB = az
		aC = B
		goto U
	}
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	O = bg
	ai = bg
	goto O
P:
	bh = cZ
	goto Q
R:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 3) != 0 {
		goto aJ
	}
	bo = O
aK:
	ak = bo
	goto S
aJ:
	bi = 0
	c1 = m.G1
	if c1 == 2 {
		goto aL
	}
	bj = bi
aM:
	c8 = m.G1
	if c8 == 2 {
		goto aN
	}
	bk = bi
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
	aj = bj
aQ:
	dh = m.G1
	bl = 0
	if base.B2i32(dh == bl)|base.B2i32(bk == bl) != 0 {
		goto aR
	}
	aA = aj
aS:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		p = O
		q = h
		r = ai
		s = n
		t = c
		u = j
		v = g
		w = 3
		goto a
	}
	bo = bn
	goto aK
aL:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bj = c7
	goto aM
aU:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bm
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aj
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bm
	bn = 0
	goto h
aN:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bk = de
	goto aO
aP:
	dg = *(*int32)(unsafe.Add(a, _consts[67]))
	aj = dg
	goto aQ
aR:
	m.StepsLeft = b - 1
	di = Fn5542(m, aj, 8, 40)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aU
	}
	aA = di
	goto aS
aT:
	*(*int64)(unsafe.Add(a, uint32(aA+12))) = 2
	bn = aA
	goto h
T:
	*(*int32)(unsafe.Add(a, uint32(U))) = ak
	am = ak
	an = ai
	goto Z
V:
	bp = 0
	dy = m.G1
	if dy == 2 {
		goto aV
	}
	bq = bp
aW:
	dF = m.G1
	if dF == 2 {
		goto aX
	}
	br = bp
aY:
	dM = m.G1
	if dM == 0 {
		goto aZ
	}
	al = bq
a0:
	dO = m.G1
	bs = 0
	if base.B2i32(dO == bs)|base.B2i32(br == bs) != 0 {
		goto a1
	}
	aD = al
a2:
	dR = m.G1
	if dR == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		p = aB
		q = h
		r = aC
		s = n
		t = c
		u = j
		v = g
		w = 4
		goto a
	}
	aE = bu
	goto W
aV:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bq = dE
	goto aW
a4:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bt
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = al
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bt
	bu = 0
	goto i
aX:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	br = dL
	goto aY
aZ:
	dN = *(*int32)(unsafe.Add(a, _consts[67]))
	al = dN
	goto a0
a1:
	m.StepsLeft = b - 1
	dP = Fn5542(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a4
	}
	aD = dP
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(aD+12))) = 2
	bu = aD
	goto i
X:
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	bv = d4
	goto Y
aa:
	if am != 0 {
		C = am
		o = an
		goto e
	}
	D = 0
	Q = h
	I = an
	R = n
	goto b
ab:
	P = n
	goto ac
ad:
	bw = d6
	goto ae
af:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 5) != 0 {
		goto a5
	}
	ao = P
a6:
	eb = m.G1
	if base.B2i32(eb == 0)&base.B2i32(c == base.B2i32(ao != 2)) != 0 {
		D = C
		Q = h
		I = o
		R = ao
		goto b
	}
	aF = ao
	goto ag
a5:
	m.StepsLeft = b - 1
	d9 = Fn5914(m, o, h)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		p = C
		q = h
		r = o
		s = P
		t = c
		u = j
		v = g
		w = 5
		goto a
	}
	ao = d9
	goto a6
ah:
	bx = 6
	m.StepsLeft = b - 1
	ed = Fn5930(m, C, h, bx)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = C
		q = h
		r = o
		s = aF
		t = c
		u = j
		v = g
		w = bx
		goto a
	}
	by = ed
	goto ai
aj:
	ap = Q
	goto ak
al:
	m.StepsLeft = b - 1
	eh = Fn9793(m, ap, K)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		p = D
		q = ap
		r = I
		s = R
		t = c
		u = j
		v = g
		w = 7
		goto a
	}
	aq = eh
	goto am
an:
	ek = base.B2i32(aq != -1)
	if aq != -1 {
		A = D
		l = aq
		B = I
		a1 = ek
		goto D
	}
	goto ao
ap:
	bz = j
	goto aq
as:
	S = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 0
	aG = x + S
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if en != 0 {
		goto a8
	}
	bC = bB
a9:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bC)
	bD = aG + 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ep != 0 {
		goto ba
	}
	bE = bB
bb:
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	bF = S + 2
	if bF != 256 {
		S = bF
		goto a7
	}
	if c|bA == 0 {
		goto bc
	}
bd:
	m.G0 = f + 288
	goto at
a8:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(S+(f+32)))))
	bC = base.B2i32(eo != 0)
	goto a9
ba:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(S+f+33))))
	bE = base.B2i32(eq != 0)
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto bd
}
func Fn10392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cj, ck, cl, cm, cn, q, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, s, d, at, au, a8, Q, a9, x, y, z, cy, cz, cA, cB, cC int32
	var cD, cE, e, cF, cG, ba, av, aw, F, G, bb, bc, bd, be, ax, ay int32
	var bf, bg, c, R, cH, cI, bh, cJ, cK, t, cL, cM, az, cN, cO, cP int32
	var cQ, cR, bi, cS, cT, aA, aB, cU, cV, cW, cX, cY, cZ, c0, aC, c1 int32
	var bj, c2, c3, aD, c4, c5, bk, c6, A, c7, bl, bm, c8, c9, da, db int32
	var dc, dd, bn, de, df, dg, bo, bp, dh, B, di, dj, dk, dl, dm, S int32
	var dn, T, do, H, dp, dq, dr, ds, dt, U, du, dv, dw, dx, V, bq int32
	var br, bs, dy, dz, dA, dB, dC, dD, dE, bt, dF, dG, aE, bu, bv, bw int32
	var bx, by, dH, W, dI, bz, X, bA, Y, dJ, bB, dK, bC, bD, bE, bF int32
	var bG, dL, aF, aG, dM, bH, aH, dN, dO, dP, dQ, dR, dS, dT, dU, Z int32
	var dV, dW, dX, dY, bI, dZ, bJ, w, bK, bL, f, bM, bN, d0, bO, bP int32
	var d1, d2, C, aa, I, p, d3, d4, d5, aI, d6, ab, d7, d8, J, ac int32
	var d9, ea, eb, aJ, ec, D, ed, ee, ef, ad, K, eg, eh, ei, aK, ae int32
	var ej, ek, af, el, bQ, em, en, eo, ep, eq, ag, er, es, et, eu, aL int32
	var aM, ah, bR, ev, ew, ex, ey, ez, eA, eB, bS, eC, eD, L, aN, aO int32
	var eE, bT, aP, eF, eG, bU, eH, eI, eJ, eK, eL, eM, eN, ai, eO, eP int32
	var eQ, bV, eR, bW, eS, aQ, aR, aS, eT, aT, bX, eU, bY, bZ, b0, N int32
	var aU, eV, eW, u, eX, b1, eY, eZ, aV, e0, b2, e1, aW, aX, e2, aY int32
	var b3, aZ, a0, b4, e3, b5, b6, aj, b7, ak, b8, e4, e5, O, E, e6 int32
	var e7, e8, b9, e9, ca, a1, cb, al, fa, fb, am, an, fc, fd, fe, cc int32
	var ff, cd, a2, fg, ce, ao, cf, ap, aq, P, a3, fh, fi, fj, fk, fl int32
	var a4, ar, as, fm, fn, fo, fp, cg, a5, fq, a6, fr, a7, fs, ch, ci int32
	var ft, g, h, i, j, k, l, n, o, fu, fv, fw, fx, fy, fz, r int32
	var fA, fB, fC int32
	_ = fn
	v = 0
	cj = m.G1
	if cj == 2 {
		goto k
	}
	s = l0
	d = l1
	at = l2
	au = l3
	a8 = v
	Q = v
	a9 = v
	x = v
	y = v
	z = v
l:
	cy = m.G1
	if cy == 2 {
		goto m
	}
	e = v
n:
	cF = m.G1
	if cF == 0 {
		goto o
	}
	c = a8
	R = a9
p:
	cH = m.G1
	if cH|R == 0 {
		goto q
	}
	cI = m.G1
	bh = 0
	if base.B2i32(cI == bh)|base.B2i32(e == bh) != 0 {
		goto r
	}
	t = R
s:
	cL = m.G1
	if cL == 0 {
		goto t
	}
u:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	B = Q
w:
	di = m.G1
	if di == 0 {
		goto x
	}
y:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	dl = m.G1
	if dl == 0 {
		goto B
	}
	S = s
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	T = S
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bI = T
H:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
	bJ = bI
	w = y
J:
	bK = bJ
	bL = B
	f = t
	bM = x
	bN = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	C = bK
	aa = bL
	I = bM
	p = bN
M:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	aI = aa
O:
	d6 = m.G1
	if d6 != 0 {
		goto P
	}
	ab = base.B2i32(aI == 0)
Q:
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	J = ab
	ac = I
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aJ = ac
U:
	ec = m.G1
	if ec != 0 {
		goto V
	}
	D = base.B2i32(aJ == 0)
W:
	ed = m.G1
	if ed == 0 {
		goto X
	}
	ad = C
	K = J
Y:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
	aK = ad
	ae = K
ac:
	ej = m.G1
	if ej == 0 {
		goto ad
	}
	af = aK
ae:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
	bW = af
ag:
	eS = m.G1
	if eS == 0 {
		goto ah
	}
ai:
	aQ = bW
	aR = ae
	aS = D
aj:
	eT = m.G1
	if eT == 0 {
		goto ak
	}
	bX = f
al:
	eU = m.G1
	if eU != 0 {
		goto am
	}
	bY = 0
an:
	bZ = aR
	b0 = bX
	N = aS
	aU = bY
ao:
	eV = m.G1
	if eV == 0 {
		goto ap
	}
	aZ = aU
	a0 = bZ
	b4 = b0
aq:
	e3 = m.G1
	if e3 == 0 {
		goto ar
	}
	b5 = aZ
	b6 = b4
as:
	aj = b5
	b7 = a0
	ak = b6
	b8 = w
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto au
	}
	O = b7
	E = b8
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b9 = aj
ax:
	e9 = m.G1
	if e9 == 0 {
		goto ay
	}
	cb = b9
	al = ak
az:
	fa = m.G1
	if fa == 0 {
		goto aA
	}
	am = cb
	an = O
aB:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 9) != 0 {
		goto aC
	}
	cc = am
aD:
	ff = m.G1
	if ff == 0 {
		goto aE
	}
	ce = cc
	ao = an
	cf = E
aF:
	ap = ce
	aq = d
	P = al
	a3 = cf
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 10) != 0 {
		goto aH
	}
aI:
	fj = m.G1
	if fj == 0 {
		goto aJ
	}
	a4 = ap
	ar = aq
	as = a3
aK:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
aM:
	fp = m.G1
	if fp == 0 {
		goto aN
	}
aO:
	a5 = ao
b:
	fq = m.G1
	if fq == 0 {
		goto aP
	}
aQ:
	ci = a5
aR:
	ft = m.G1
	if ft == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 40
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = co
	d = cx
	at = cp
	au = cq
	a8 = cr
	Q = cs
	a9 = ct
	x = cu
	y = cv
	z = cw
	goto l
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = o
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = n
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 40
	m.StepsLeft = b
	return 0
m:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	e = cE
	goto n
o:
	cG = m.G0
	ba = cG - 32
	m.G0 = ba
	av = s
	aw = d
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if G != 0 {
		goto aU
	}
	bb = 0
aV:
	if bb == 0 {
		goto aW
	}
	be = 1
	if uint32((F-65)&255) < 26 {
		goto aX
	}
	ax = F
aY:
	if uint32((G-65)&255) < 26 {
		goto aZ
	}
	ay = G
a0:
	if ax == ay&255 {
		av = av + be
		aw = aw + be
		goto aT
	}
	if base.I32_extend8_s(ay) < base.I32_extend8_s(ax) {
		goto a1
	}
	bf = -1
a2:
	bg = bf
a3:
	c = ba
	R = bg
	goto p
aU:
	bb = F
	goto aV
aW:
	if G&255 != 0 {
		goto a4
	}
	bc = 0
a5:
	if F != 0 {
		goto a6
	}
	bd = bc
a7:
	bg = bd
	goto a3
a4:
	bc = -1
	goto a5
a6:
	bd = 1
	goto a7
aX:
	ax = F | 32
	goto aY
aZ:
	ay = G | 32
	goto a0
a1:
	bf = 1
	goto a2
q:
	ci = -1
	goto aR
r:
	m.StepsLeft = b - 1
	cJ = Fn5715(m, 8)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = s
		h = d
		i = Q
		j = R
		k = x
		l = y
		n = z
		o = 0
		goto a
	}
	t = cJ
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	goto u
v:
	az = 0
	cN = m.G1
	if cN == 2 {
		goto a8
	}
	aA = az
	aB = az
a9:
	cU = m.G1
	if cU == 2 {
		goto ba
	}
	aC = az
bb:
	c1 = m.G1
	bj = 0
	if base.B2i32(c1 == bj)|base.B2i32(aC == bj) != 0 {
		goto bc
	}
	aD = aB
bd:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aC == 1) != 0 {
		goto be
	}
	A = aA
bf:
	c7 = m.G1
	if c7 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = 1
	dh = m.G1
	if dh == bp {
		g = s
		h = d
		i = Q
		j = t
		k = x
		l = y
		n = z
		o = bp
		goto a
	}
	B = bo
	goto w
a8:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	cT = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aA = cS
	aB = cT
	goto a9
d:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bm
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aA
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	bo = 0
	goto c
ba:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aC = c0
	goto bb
bc:
	m.StepsLeft = b - 1
	c2 = Fn5715(m, 48)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bl = aB
		bm = 0
		goto d
	}
	aD = c2
	goto bd
be:
	m.StepsLeft = b - 1
	c5 = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c6 = m.G1
	if c6 == bk {
		bl = aD
		bm = bk
		goto d
	}
	A = c5
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 27863072
	*(*int64)(unsafe.Add(a, uint32(A))) = 770
	bo = A
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	goto y
z:
	m.StepsLeft = b - 1
	Fn9331(m, B, s, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = s
		h = d
		i = B
		j = t
		k = x
		l = y
		n = z
		o = 2
		goto a
	}
	goto A
B:
	dm = *(*int32)(unsafe.Add(a, _consts[45]))
	S = dm
	goto C
D:
	if S != 0 {
		bI = S
		goto H
	}
	T = c + 8
	goto E
F:
	H = 0
	dp = m.G1
	if dp == 2 {
		goto bh
	}
	V = T
	bq = H
	br = H
	bs = H
bi:
	dy = m.G1
	if dy == 2 {
		goto bj
	}
	bt = H
bk:
	dF = m.G1
	if dF == 0 {
		goto bl
	}
	bz = H
	X = bq
	bA = br
	Y = bs
bm:
	dJ = m.G1
	if dJ == 0 {
		goto bn
	}
	aG = bA
bo:
	dM = m.G1
	bH = 0
	if base.B2i32(dM == bH)|base.B2i32(bt == bH) != 0 {
		goto bp
	}
e:
	dO = m.G1
	if dO == 0 {
		goto bq
	}
f:
	dY = m.G1
	if dY == 1 {
		g = T
		h = d
		i = B
		j = t
		k = x
		l = y
		n = z
		o = 3
		goto a
	}
	goto G
bh:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	dv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = du
	bq = dx
	br = dv
	bs = dw
	goto bi
br:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	goto f
bj:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bt = dE
	goto bk
bl:
	dG = m.G0
	aE = dG - 16
	m.G0 = aE
	bu = *(*int32)(unsafe.Add(a, _consts[46]))
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	if bv != 0 {
		W = bv
		goto g
	}
	m.StepsLeft = b - 1
	bw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	if by == bx {
		W = bx
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(by+12)))
	W = dH
g:
	dI = *(*int32)(unsafe.Add(a, uint32(bu+44)))
	bz = base.B2i32(W != dI)
	X = aE
	bA = W
	Y = bu
	goto bm
bn:
	if bz == 0 {
		goto bs
	}
	bD = *(*int32)(unsafe.Add(a, _consts[45]))
	if bD != 0 {
		aF = bD
		goto h
	}
	m.StepsLeft = b - 1
	bE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bE
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(bE+28)))
	if bG == bF {
		aF = bF
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	aF = dL
h:
	aG = aF
	goto bo
bs:
	bB = Y + 48
	dK = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dK + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	goto e
bp:
	aH = 0
	m.StepsLeft = b - 1
	Fn11375(m, aG, Y, aH, aH, V)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto br
	}
	goto e
bq:
	m.G0 = X + 16
	goto f
I:
	bJ = c + 16
	w = c + 20
	goto J
L:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bO
	if bO == 0 {
		goto bt
	}
bu:
	bP = f + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	d2 = *(*int32)(unsafe.Add(a, _consts[68]))
	C = bP
	aa = d2
	I = d1
	p = c + 12
	goto M
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	goto bu
N:
	m.StepsLeft = b - 1
	d4 = Fn9322(m, aa, I, p)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = C
		h = d
		i = aa
		j = f
		k = I
		l = w
		n = p
		o = 4
		goto a
	}
	aI = d4
	goto O
P:
	ab = aI
	goto Q
R:
	if ab != 0 {
		aQ = C
		aR = ab
		aS = I
		goto aj
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = d8
	ac = c + 12
	goto S
T:
	m.StepsLeft = b - 1
	ea = Fn9322(m, J, d, ac)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		g = C
		h = d
		i = J
		j = f
		k = ac
		l = w
		n = p
		o = 5
		goto a
	}
	aJ = ea
	goto U
V:
	D = aJ
	goto W
X:
	if D != 0 {
		aK = C
		ae = J
		goto ac
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ef
	K = ee
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9331(m, ad, d, K)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = ad
		h = d
		i = K
		j = f
		k = D
		l = w
		n = p
		o = 6
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5740(m, f, 8)
	a = m.M
	b = m.StepsLeft
	bZ = K
	b0 = f
	N = D
	aU = 1
	goto ao
ad:
	ek = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ek
	af = c + 16
	goto ae
af:
	bQ = 0
	em = m.G1
	if em == 2 {
		goto bv
	}
	aL = ae
	aM = 4836
	ah = af
	bR = bQ
bw:
	ev = m.G1
	if ev == 2 {
		goto bx
	}
	bS = bQ
by:
	eC = m.G1
	if eC == 0 {
		goto bz
	}
	aN = aM
	aO = bR
bA:
	eE = m.G1
	bT = 0
	if base.B2i32(eE == bT)|base.B2i32(bS == bT) != 0 {
		goto bB
	}
	bU = ah
bC:
	eH = m.G1
	if eH == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		g = af
		h = d
		i = ae
		j = f
		k = D
		l = w
		n = p
		o = 7
		goto a
	}
	bW = bV
	goto ag
bv:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	es = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aL = er
	aM = es
	ah = et
	bR = eu
	goto bw
bE:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aP
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aO
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	bV = 0
	goto i
bx:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bS = eB
	goto by
bz:
	eD = m.G0
	L = eD - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aM
	aN = L + 8
	aO = L
	goto bA
bB:
	aP = 0
	m.StepsLeft = b - 1
	eF = Fn9342(m, aL, 4385, aP, aN, aP)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bE
	}
	bU = eF
	goto bC
bD:
	m.G0 = aO + 16
	bV = bU
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto ai
ak:
	m.StepsLeft = b - 1
	Fn5740(m, f, 8)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aT != 0 {
		bK = aQ
		bL = aR
		f = aT
		bM = aS
		bN = p
		goto K
	}
	bX = aT
	goto al
am:
	bY = aQ
	goto an
ap:
	eW = *(*int32)(unsafe.Add(a, _consts[45]))
	if eW == 0 {
		goto bF
	}
bG:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aW != 0 {
		goto bH
	}
	b3 = aW
bI:
	aZ = base.B2i32(aU == 0)
	a0 = -1
	b4 = b3
	goto aq
bF:
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	eX = *(*int32)(unsafe.Add(a, uint32(u+184)))
	b1 = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if eX != b1 {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(u+188)))
	eZ = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if eY != eZ {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9990(m, u, b1)
	a = m.M
	b = m.StepsLeft
j:
	aV = u + 48
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b2 = e0 - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b2
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if e1 == 0 {
		goto bJ
	}
bK:
	goto bG
bJ:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, u+40)
	a = m.M
	b = m.StepsLeft
	goto bK
bH:
	aX = aW
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e2
	m.StepsLeft = b - 1
	Fn5740(m, aX, 8)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aY != 0 {
		aX = aY
		goto bL
	}
	b3 = aY
	goto bI
ar:
	if aZ != 0 {
		a5 = a0
		goto b
	}
	b5 = d
	b6 = -2
	goto as
au:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = e5
	E = c + 12
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = Fn9322(m, O, aj, E)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = aj
		h = d
		i = O
		j = ak
		k = N
		l = E
		n = p
		o = 8
		goto a
	}
	b9 = e7
	goto ax
ay:
	ca = ak + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != 0 {
		aj = a1
		b7 = O
		ak = ca
		b8 = E
		goto at
	}
	cb = a1
	al = ca
	goto az
aA:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = fb
	an = c + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	fd = Fn9322(m, am, d, an)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = am
		h = d
		i = an
		j = al
		k = N
		l = E
		n = p
		o = 9
		goto a
	}
	cc = fd
	goto aD
aE:
	cd = al + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fg = base.B2i32(a2 == 0)
	if a2 == 0 {
		a5 = cd
		goto b
	}
	ce = a2
	ao = cd
	cf = fg
	goto aF
aH:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, ap, aq, P, au)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		g = ap
		h = aq
		i = ao
		j = P
		k = N
		l = a3
		n = p
		o = 10
		goto a
	}
	goto aI
aJ:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = fl
	ar = fk
	as = c + 12
	goto aK
aL:
	m.StepsLeft = b - 1
	fn = Fn9322(m, a4, ar, as)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = a4
		h = ar
		i = ao
		j = P
		k = N
		l = as
		n = p
		o = 11
		goto a
	}
	goto aM
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cg != 0 {
		ap = cg
		aq = ar
		P = P - 1
		a3 = as
		goto aG
	}
	goto aO
aP:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if 5 <= uint32(a7) {
		goto bM
	}
	ch = 0
bN:
	m.StepsLeft = b - 1
	Fn5740(m, fr, int32(int64(ch)+int64(int32(12)<<(uint(a7)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, a6, 24)
	a = m.M
	b = m.StepsLeft
	goto aQ
bM:
	fs = *(*int32)(unsafe.Add(a, uint32(a7<<3)+uint32(_consts[69])))
	ch = fs << 2
	goto bN
aS:
	m.G0 = c + 32
	m.StepsLeft = b
	return ci
}
func Fn11307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, b1, b2, b3, b4, b5, f, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, D, c, X, g, l, aV, aW, Y, aX, O, H, ch, ci, cj int32
	var ck, cl, cm, cn, i, co, cp, aY, cq, ay, cr, aZ, cs, Z, j, k int32
	var ct, az, a0, aA, cu, a1, aB, cv, cw, cx, cy, cz, a2, cA, cB, a3 int32
	var a4, cC, cD, cE, cF, cG, cH, cI, a5, cJ, cK, a6, cL, aa, ab, cM int32
	var cN, a7, ac, cO, a8, cP, cQ, a9, aC, cR, cS, cT, cU, cV, cW, cX int32
	var ba, cY, cZ, c0, bb, c1, n, c2, c3, bc, c4, bd, K, ad, c5, aD int32
	var c6, ae, P, Q, c7, c8, be, c9, af, da, db, bf, L, ag, ah, ai int32
	var bg, dc, bh, aE, o, p, q, aj, dd, bi, R, S, de, bj, df, dg int32
	var dh, d, di, dj, aF, bk, bl, dk, bm, dl, ak, T, aG, dm, dn, al int32
	var do, dp, dq, bn, bo, dr, ds, aH, dt, aI, am, an, du, dv, bp, dw int32
	var bq, dx, r, ao, s, dy, br, bs, bt, aJ, dz, bu, dA, dB, dC, dD int32
	var dE, bv, dF, dG, ap, bw, dH, dI, dJ, dK, dL, dM, dN, aK, dO, dP int32
	var U, dQ, bx, dR, by, dS, dT, aL, dU, aM, dV, dW, bz, dX, bA, dY int32
	var bB, bC, dZ, d0, d1, d2, d3, d4, bD, d5, d6, d7, bE, d8, bF, aq int32
	var e, d9, ea, bG, bH, bI, aN, eb, ec, ed, ar, ee, bJ, bK, N, E int32
	var F, ef, bL, bM, as, at, eg, eh, ei, aO, ej, t, V, I, W, J int32
	var ek, el, em, en, eo, au, av, aw, ep, eq, er, bN, aP, bO, bP, bQ int32
	var bR, es, bS, bT, aQ, bU, aR, et, aS, eu, ev, ew, ex, ey, bV, ez int32
	var eA, bW, bX, eB, eC, eD, eE, eF, eG, eH, bY, eI, eJ, ax, eK, eL int32
	var aT, aU, eM, bZ, eN, eO, eP, eQ, eR, eS, eT, eU, b0, eV, eW, eX int32
	var eY, eZ, u, v, w, x, y, z, A, B, C, e0, e1, e2, e3, e4 int32
	var e5, h, e6, e7, e8 int32
	G = 0
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	D = l0
	c = l1
	X = l2
	g = l3
	l = l4
	aV = G
	aW = G
	Y = G
	aX = G
	O = G
	H = G
m:
	ch = m.G1
	if ch == 2 {
		goto n
	}
	i = G
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	Z = aV
	j = aW
	k = aX
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aA = Z
s:
	cu = m.G1
	a1 = 0
	if base.B2i32(cu == a1)|base.B2i32(i == a1) != 0 {
		goto t
	}
	n = Y
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	K = aA
	ad = O
w:
	c5 = m.G1
	if c5 == 0 {
		goto x
	}
	ae = n
	P = ad
	Q = H
y:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	af = ae
A:
	da = m.G1
	if da == 0 {
		goto B
	}
	bf = K
C:
	L = bf
	ag = af
	ah = P
	ai = Q
d:
	if L != 0 {
		goto D
	}
	bg = g + 16
E:
	dc = m.G1
	if dc != 0 {
		goto F
	}
	bh = bg
G:
	aE = L
	o = ag
	p = ah
	q = ai
	aj = bh
f:
	dd = m.G1
	if dd == 0 {
		goto H
	}
	R = aj
	S = aE
I:
	de = m.G1
	if S != 0 {
		goto J
	}
	bj = 1
K:
	if bj == 0 {
		t = c
		V = R
		I = l
		W = S
		J = j
		goto c
	}
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	d = R
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	ak = l
	T = S
	aG = j
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	al = ak
Q:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	bn = al
S:
	bo = bn
T:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	am = bo
	an = aG
V:
	du = m.G1
	if du == 0 {
		goto W
	}
	r = am
	ao = T
	s = an
X:
	dy = m.G1
	if dy == 0 {
		goto Y
	}
	aJ = ao
Z:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	bF = s
ab:
	aq = aJ
	e = bF
e:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	aN = aq
ad:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	ar = aN
af:
	ee = m.G1
	if ee == 0 {
		goto ag
	}
	bK = ar
ah:
	N = r
	E = bK
	F = e
b:
	ef = m.G1
	if ef == 0 {
		goto ai
	}
	as = d
	at = N
aj:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 6) != 0 {
		goto ak
	}
	aO = c
al:
	ej = m.G1
	if ej == 0 {
		aP = aO
		bO = as
		bP = at
		bQ = E
		bR = F
		goto am
	}
	t = aO
	V = as
	I = at
	W = E
	J = F
c:
	ek = m.G1
	if ek == 0 {
		goto an
	}
	au = t
	av = V
	aw = W
ao:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
	bN = au
aq:
	aP = bN
	bO = av
	bP = I
	bQ = aw
	bR = J
am:
	es = m.G1
	if es == 0 {
		goto ar
	}
	bS = aP
	bT = bO
	aQ = bP
	bU = bQ
	aR = bR
as:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(i == 8) != 0 {
		goto at
	}
au:
	eZ = m.G1
	if eZ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 44
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = b6
	c = cg
	X = b7
	g = b8
	l = b9
	aV = ca
	aW = cb
	Y = cc
	aX = cd
	O = ce
	H = cf
	goto m
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = C
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = B
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 44
	m.StepsLeft = b
	return 0
n:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	i = cn
	goto o
p:
	cp = m.G0
	aY = cp - 32
	m.G0 = aY
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ay&1 != 0 {
		goto aw
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	aZ = cr
ax:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	Z = base.B2i32(cs&1 == 0)
	j = aZ
	k = aY
	goto q
aw:
	aZ = int32(uint32(ay) >> 17)
	goto ax
r:
	if Z == 0 {
		goto ay
	}
	a0 = Z
az:
	aE = a0
	o = Y
	p = O
	q = H
	aj = g + 16
	goto f
aA:
	aA = az
	goto s
ay:
	az = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if az != 0 {
		goto aA
	}
	a0 = az
	goto az
t:
	aB = 0
	cv = m.G1
	if cv == 2 {
		goto aB
	}
	a3 = aB
	a4 = aB
aC:
	cC = m.G1
	if cC == 2 {
		goto aD
	}
	a5 = aB
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	aa = a3
	ab = a4
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	ac = aa
aI:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(a5 == a8) != 0 {
		goto aJ
	}
	a9 = ac
aK:
	aC = a9
g:
	cR = m.G1
	if cR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c1 = m.G1
	if c1 == 1 {
		u = c
		v = g
		w = l
		x = aA
		y = j
		z = Y
		A = O
		B = H
		C = 0
		goto a
	}
	n = bb
	goto u
aB:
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
	goto aC
aM:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ac
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ab
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	bb = 0
	goto h
aD:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto aE
aF:
	cK = m.G0
	a6 = cK - 16
	m.G0 = a6
	cL = *(*int32)(unsafe.Add(a, _consts[42]))
	aa = cL
	ab = a6
	goto aG
aH:
	if aa == 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, _consts[43]))
	if cN == 0 {
		aC = aa
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a7
	ac = a7
	goto aI
aN:
	aC = 28489568
	goto g
aJ:
	m.StepsLeft = b - 1
	cP = Fn11085(m, ac)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aM
	}
	a9 = cP
	goto aK
aL:
	m.G0 = ab + 16
	bb = aC
	goto h
v:
	if n == 0 {
		goto i
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if c3 != 0 {
		goto i
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if bc == 0 {
		aE = bc
		o = n
		p = O
		q = H
		aj = g + 16
		goto f
	}
i:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bd = 0
	K = bd
	ad = base.B2i32(c4&1 == bd)
	goto w
x:
	if ad != 0 {
		L = K
		ag = n
		ah = ad
		ai = H
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if aD == 0 {
		L = K
		ag = n
		ah = aD
		ai = H
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = c6
	P = aD
	Q = k + 8
	goto y
z:
	m.StepsLeft = b - 1
	c8 = Fn9322(m, P, ae, Q)
	a = m.M
	b = m.StepsLeft
	be = 1
	c9 = m.G1
	if c9 == be {
		u = c
		v = g
		w = l
		x = K
		y = j
		z = ae
		A = P
		B = Q
		C = be
		goto a
	}
	af = c8
	goto A
B:
	if af == 0 {
		L = K
		ag = af
		ah = P
		ai = Q
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = db
	goto C
D:
	bg = L
	goto E
F:
	bh = g
	goto G
H:
	bi = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	R = bi
	S = base.B2i32(bi == 0)
	goto I
J:
	bj = de
	goto K
L:
	m.StepsLeft = b - 1
	dg = Fn10763(m, R, j, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		u = c
		v = R
		w = l
		x = S
		y = j
		z = o
		A = p
		B = q
		C = 2
		goto a
	}
	d = dg
	goto M
N:
	dj = base.B2i32(d == 0)
	if d == 0 {
		t = c
		V = d
		I = l
		W = dj
		J = j
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aF == 0 {
		t = c
		V = d
		I = l
		W = aF
		J = j
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bl = base.B2i32(bk&15 == 7)
	if bk&15 == 7 {
		t = c
		V = d
		I = l
		W = bl
		J = j
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D+20)))
	bm = dk ^ -1
	dl = *(*int32)(unsafe.Add(a, uint32(D+16)))
	ak = base.B2i32(bm&dl == 0)
	T = bl
	aG = bm
	goto O
P:
	if ak != 0 {
		bo = ak
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D+28)))
	al = dn
	goto Q
R:
	m.StepsLeft = b - 1
	dp = Fn9968(m, al, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		u = c
		v = d
		w = al
		x = T
		y = aG
		z = o
		A = p
		B = q
		C = 3
		goto a
	}
	bn = dp
	goto S
U:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if aH&1 != 0 {
		goto aO
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	aI = dt
aP:
	am = base.B2i32(aI&256 == 0)
	an = aI
	goto V
aO:
	aI = int32(uint32(aH) >> 4)
	goto aP
W:
	if am != 0 {
		N = am
		E = T
		F = an
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	dw = base.B2i32(bp&15 == 11)
	if bp&15 == 11 {
		N = dw
		E = T
		F = an
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = dx
	ao = base.B2i32(bq == 0)
	s = bq
	goto X
Y:
	if ao != 0 {
		aq = ao
		e = s
		goto e
	}
	br = s & 3
	if br != 0 {
		aq = br
		e = s
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = base.B2i32(bs&8223 != 8195)
	if bs&8223 != 8195 {
		aq = bt
		e = s
		goto e
	}
	aJ = bt
	goto Z
aa:
	bu = 0
	dA = m.G1
	if dA == 2 {
		goto aQ
	}
	ap = s
	bw = bu
aR:
	dH = m.G1
	if dH == 2 {
		goto aS
	}
	aK = bu
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	U = bw
aV:
	dQ = m.G1
	if U != 0 {
		goto aW
	}
	bx = 1
aX:
	if bx != 0 {
		goto aY
	}
	aM = U
aZ:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aK == 1) != 0 {
		goto a0
	}
	bA = ap
a1:
	dY = m.G1
	if dY == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d8 = m.G1
	if d8 == 1 {
		u = c
		v = d
		w = r
		x = aJ
		y = s
		z = o
		A = p
		B = q
		C = 4
		goto a
	}
	bF = bE
	goto ab
aQ:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bv)))
	dG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ap = dF
	bw = dG
	goto aR
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bC
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	bE = 0
	goto j
aS:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aK = dN
	goto aT
aU:
	dP = *(*int32)(unsafe.Add(a, _consts[70]))
	U = dP
	goto aV
aW:
	bx = dQ
	goto aX
aY:
	dR = m.G1
	by = 0
	if base.B2i32(dR == by)|base.B2i32(aK == by) != 0 {
		goto a3
	}
	aL = U
a4:
	dU = m.G1
	if dU == 0 {
		goto a5
	}
a6:
	aM = aL
	goto aZ
a3:
	m.StepsLeft = b - 1
	dS = Fn9884(m, 25302218, 17)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bB = U
		bC = 0
		goto k
	}
	aL = dS
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[70])) = aL
	goto a6
a0:
	m.StepsLeft = b - 1
	dW = Fn10584(m, ap, aM)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dX = m.G1
	if dX == bz {
		bB = aM
		bC = bz
		goto k
	}
	bA = dW
	goto a1
a2:
	bE = bA
	goto j
ac:
	ea = base.B2i32(e == 0)
	if e == 0 {
		N = r
		E = ea
		F = e
		goto b
	}
	bG = e & 3
	if bG != 0 {
		N = r
		E = bG
		F = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = base.B2i32(bH&31 != 2)
	if bH&31 != 2 {
		N = r
		E = bI
		F = e
		goto b
	}
	aN = bI
	goto ad
ae:
	m.StepsLeft = b - 1
	ec = Fn7537(m, r, e)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		u = c
		v = d
		w = r
		x = aN
		y = e
		z = o
		A = p
		B = q
		C = 5
		goto a
	}
	ar = ec
	goto af
ag:
	bJ = base.B2i32(ar == 0)
	if ar == 0 {
		bS = c
		bT = d
		aQ = r
		bU = bJ
		aR = e
		goto as
	}
	bK = bJ
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 4926
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 42962300954
	bL = c + 4
	bM = k + 8
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	as = bL
	at = bM
	goto aj
ak:
	m.StepsLeft = b - 1
	eh = Fn10877(m, D, c, X)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		u = c
		v = as
		w = at
		x = E
		y = F
		z = o
		A = p
		B = q
		C = 6
		goto a
	}
	aO = eh
	goto al
an:
	el = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(D+80))) = el
	em = *(*int32)(unsafe.Add(a, uint32(t+12)))
	en = *(*int32)(unsafe.Add(a, uint32(t+16)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(t+20))))
	au = eo
	av = em
	aw = en
	goto ao
ap:
	m.StepsLeft = b - 1
	eq = Fn10875(m, D, av, J, aw, X, I, au)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		u = au
		v = av
		w = I
		x = aw
		y = J
		z = o
		A = p
		B = q
		C = 7
		goto a
	}
	bN = eq
	goto aq
ar:
	m.G0 = k + 32
	m.StepsLeft = b
	return aP
at:
	aS = 0
	eu = m.G1
	if eu == 2 {
		goto a7
	}
	bW = aS
	bX = aS
a8:
	eB = m.G1
	if eB == 2 {
		goto a9
	}
	bY = aS
ba:
	eI = m.G1
	if eI == 0 {
		goto bb
	}
	aT = bW
	aU = bX
bc:
	eM = m.G1
	bZ = 0
	if base.B2i32(eM == bZ)|base.B2i32(bY == bZ) != 0 {
		goto bd
	}
be:
	eO = m.G1
	if eO == 0 {
		goto bf
	}
bg:
	eY = m.G1
	if eY == 1 {
		u = bS
		v = bT
		w = aQ
		x = bU
		y = aR
		z = o
		A = p
		B = q
		C = 8
		goto a
	}
	goto au
a7:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 8
	ey = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(bV)))
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = eA
	bX = ez
	goto a8
bh:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aU
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aT
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	goto bg
a9:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bY = eH
	goto ba
bb:
	eJ = m.G0
	ax = eJ - 16
	m.G0 = ax
	eK = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	eL = Fn7518(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ax))) = eL
	aT = eK
	aU = ax
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4979(m, aT, 25366423, aU)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 20
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn11503(m, g, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 69
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dq, dr, ds, dt, du, h, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, e, f, Q, g, c, bW, aJ, bX, bY, af, X, K, dH int32
	var dI, dJ, dK, dL, dM, dN, l, dO, dP, bZ, aK, d, dQ, ag, L, dR int32
	var aL, b0, dS, n, N, dT, Y, b1, O, ah, b2, b3, b4, b5, ai, aM int32
	var aj, b6, b7, b8, aN, aO, b9, ak, Z, aa, ca, aP, dU, cb, ab, R int32
	var o, j, p, k, q, dV, cc, dW, dX, aQ, dY, dZ, al, S, d0, ac int32
	var d1, d2, d3, d4, d5, t, d6, d7, d8, d9, ea, eb, ec, ed, ad, am int32
	var an, aR, cd, ce, cf, cg, ee, ef, eg, eh, ei, ej, ek, ch, el, aS int32
	var ci, em, en, eo, ep, eq, ao, ap, aT, aU, aV, aW, er, cj, es, et int32
	var aX, eu, aY, aZ, ev, ck, ew, ex, ey, ez, eA, eB, u, eC, eD, eE int32
	var cl, eF, eG, cm, aq, eH, a0, eI, eJ, eK, ar, a1, as, cn, eL, a2 int32
	var v, a3, co, cp, at, ae, au, cq, cr, eM, cs, ct, a4, cu, a5, cv int32
	var cw, cx, cy, eN, av, aw, a6, cz, a7, cA, cB, a8, a9, ba, bb, bc int32
	var ax, bd, be, bf, eO, bg, bh, bi, bj, bk, bl, bm, bn, bo, eP, cC int32
	var eQ, eR, eS, eT, eU, eV, eW, cD, eX, eY, eZ, e0, e1, e2, e3, cE int32
	var e4, e5, T, bp, e6, cF, e7, e8, e9, fa, fb, fc, fd, fe, cG, ff int32
	var fg, fh, fi, fj, fk, fl, ay, az, aA, aB, aC, aD, aE, aF, aG, fm int32
	var cH, fn, fo, fp, fq, fr, fs, ft, cI, fu, fv, fw, fx, fy, fz, fA int32
	var cJ, fB, fC, bq, fD, cK, cL, fE, fF, fG, fH, fI, fJ, fK, fL, cM int32
	var fM, fN, fO, fP, fQ, fR, fS, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var fT, cN, fU, fV, fW, fX, fY, fZ, f0, cO, f1, f2, f3, f4, f5, f6 int32
	var f7, cP, f8, f9, U, bA, ga, cQ, gb, gc, gd, ge, gf, gg, gh, gi int32
	var cR, gj, gk, gl, gm, gn, gp, gq, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, gr, cS, gs, gt, gu, gv, gw, gx, gy, cT, gz, gA, gB, gC, gD int32
	var gE, gF, cU, gG, gH, V, bK, gI, cV, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, cW, gR, gS, gT, gU, gV, gW, gX, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, gY, c9, gZ, g0, g1, g2, g3, g4, g5, da, g6 int32
	var g7, g8, g9, ha, hb, hc, db, hd, he, W, bL, hf, dc, hg, hh, hi int32
	var hj, hk, hl, hm, hn, dd, ho, hp, hq, hr, hs, ht, hu, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, hv, hw, hx, hy, hz, hA int32
	var i, hB, hC, hD int32
	var hE, bM, de, P, bN, df, dg, dh, di, hF, dj, dk, bO, dl, r, hG int64
	var hH, bP, dm, hI, hJ, hK, bQ, dn, hL, hM, hN, bR, do, hO, hP, aH int64
	var bS, bT, aI, bU, bV, dp, J int64
	_, _, _, _, _ = e7, fE, gb, gJ, hg
	s = 0
	dq = m.G1
	if dq == 2 {
		goto g
	}
	e = l0
	f = l1
	Q = l2
	g = l3
	c = l4
	bW = s
	aJ = s
	bX = s
	bY = s
	bM = 0
	af = s
	X = s
	K = s
h:
	dH = m.G1
	if dH == 2 {
		goto i
	}
	l = s
j:
	dO = m.G1
	if dO == 0 {
		goto k
	}
	aK = bW
	d = bY
l:
	dQ = m.G1
	if dQ == 0 {
		goto m
	}
	ab = Q
	R = aK
	o = aJ
	j = bX
	r = bM
	p = af
	k = X
	q = K
n:
	dV = m.G1
	cc = 0
	if base.B2i32(dV == cc)|base.B2i32(l == cc) != 0 {
		goto o
	}
p:
	dX = m.G1
	if dX == 0 {
		goto q
	}
	al = ab
	S = R
r:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	eG = m.G1
	if eG == 0 {
		goto u
	}
	a0 = al
v:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	eK = m.G1
	if eK == 0 {
		goto y
	}
z:
	a8 = f
	a9 = a0
	ba = g
	bb = S
	bc = o
	ax = j
	bS = r
	bd = p
	be = k
	bf = q
c:
	eO = m.G1
	if eO == 0 {
		goto A
	}
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = bc
	bl = ax
	bT = bS
	bm = bd
	bn = be
	bo = bf
B:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	fl = m.G1
	if fl == 0 {
		goto E
	}
	ay = bg
	az = bh
	aA = bi
	aB = bj
	aC = bk
	aD = bl
	aI = bT
	aE = bm
	aF = bn
	aG = bo
d:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	fS = m.G1
	if fS == 0 {
		goto H
	}
	br = ay
	bs = az
	bt = aA
	bu = aB
	bv = aC
	bw = aD
	bU = aI
	bx = aE
	by = aF
	bz = aG
I:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(l == 5) != 0 {
		goto J
	}
K:
	gq = m.G1
	if gq == 0 {
		goto L
	}
	bB = br
	bC = bs
	bD = bt
	bE = bu
	bF = bv
	bG = bw
	bV = bU
	bH = bx
	bI = by
	bJ = bz
M:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(l == 6) != 0 {
		goto N
	}
O:
	gX = m.G1
	if gX == 0 {
		goto P
	}
	cX = e
	cY = bB
	cZ = bC
	c0 = bD
	c1 = c
	c2 = bE
	c3 = bF
	c4 = bG
	c5 = d
	dp = bV
	c6 = bH
	c7 = bI
	c8 = bJ
Q:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(l == 7) != 0 {
		goto R
	}
S:
	hu = m.G1
	if hu == 0 {
		goto T
	}
	m.StepsLeft = b
	return
g:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 56
	du = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+32))
	hE = *(*int64)(unsafe.Add(a, uint32(h)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dv
	f = dG
	Q = dw
	g = dx
	c = dy
	bW = dz
	aJ = dA
	bX = dB
	bY = dC
	bM = hE
	af = dD
	X = dE
	K = dF
	goto h
a:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = I
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = H
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 56
	m.StepsLeft = b
	return
i:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	l = dN
	goto j
k:
	dP = m.G0
	bZ = dP - 16
	m.G0 = bZ
	aK = base.B2i32(Q == 0)
	d = bZ
	goto l
m:
	if aK == 0 {
		goto U
	}
	b0 = aJ
	dg = bM
V:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = 0
	b1 = b0
	O = dS
	dh = dg
W:
	ah = Y << 2
	*(*int32)(unsafe.Add(a, uint32(c))) = O + ah
	if ah != 0 {
		goto X
	}
Y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if Y == b2 {
		a8 = f
		a9 = ah
		ba = g
		bb = Y
		bc = b1
		ax = O
		bS = dh
		bd = af
		be = X
		bf = K
		goto c
	}
	b3 = 4
	b4 = O - b3
	b5 = *(*int32)(unsafe.Add(a, uint32(e+b3)))
	ai = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = ai << 2
	aj = b4 + aM
	b6 = ai
	di = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	dj = hF | di<<32
	dk = 1000000000
	bO = base.I64_div_u_s(dj, dk)
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(bO)
	dl = dj - bO*dk
	b7 = b6 - 1
	if b7 != 0 {
		aj = aj - 4
		b6 = b7
		di = dl
		goto aa
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aM+O-4)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
	*(*uint32)(unsafe.Add(a, uint32(b5+aN<<2))) = uint32(dl)
	aO = ai - base.B2i32(b8 == 0)
	if aO != 0 {
		ai = aO
		goto Z
	}
	a8 = aM
	a9 = b8
	ba = b4
	bb = aO
	bc = aN
	ax = O
	bS = bO
	bd = b5
	be = X
	bf = K
	goto c
ab:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b9
	ak = 63 - base.I32_wrap_i64(base.I64_clz(bN))
	Z = int32(1) << (uint(ak) % 32)
	aa = b9 - int32(int64(Z)+int64(L))
	if 4009158167 <= uint32(aa) {
		ay = f
		az = aa
		aA = g
		aB = N
		aC = L
		aD = n
		aI = P
		aE = Z
		aF = ak
		aG = K
		goto d
	}
	ca = 2
	aP = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aa)*1097)>>10)) + ca
	dU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((dU-n)>>(uint(ca)%32)) < uint32(aP) {
		br = f
		bs = aa
		bt = g
		bu = N
		bv = aP
		bw = n
		bU = P
		bx = Z
		by = ak
		bz = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	cb = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = n + aP<<(uint(cb)%32)
	ab = aa
	R = N
	o = Z<<(uint(cb)%32) + f
	j = n
	r = P
	p = Z
	k = ak
	q = d + 8
	goto n
ac:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 0 - L
	if 8 < uint32(N) {
		goto ab
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((dT-n)>>2) < uint32(N) {
		bg = f
		bh = ag
		bi = g
		bj = N
		bk = L
		bl = n
		bT = P
		bm = af
		bn = X
		bo = K
		goto B
	}
	Y = N
	b1 = L
	O = n
	dh = P
	goto W
U:
	de = base.I64_extend_i32_u(Q)
	ag = Q<<2 + f - 4
	L = 0 - Q
	P = de * 1097
	bN = de - 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dR != 0 {
		goto ac
	}
	df = P - 1097
	aL = L + 1
	if aL != 0 {
		ag = ag - 4
		L = aL
		P = df
		bN = bN - 1
		goto ad
	}
	b0 = aL
	dg = df
	goto V
X:
	base.MemoryCopy(m, O, f, ah)
	goto Y
o:
	m.StepsLeft = b - 1
	Fn11851(m, q, o, ab, g, c)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		w = e
		x = f
		y = ab
		z = g
		A = c
		B = R
		C = o
		D = j
		E = d
		J = r
		F = p
		G = k
		H = q
		I = 0
		goto a
	}
	goto p
q:
	if 4009158167 <= uint32(R) {
		ay = f
		az = ab
		aA = g
		aB = R
		aC = o
		aD = j
		aI = r
		aE = p
		aF = k
		aG = q
		goto d
	}
	aQ = g + k<<3
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(r)>>10))+2) < uint32(dY+dZ) {
		bB = f
		bC = aQ
		bD = g
		bE = R
		bF = o
		bG = j
		bV = r
		bH = p
		bI = k
		bJ = q
		goto M
	}
	al = aQ
	S = d + 8
	goto r
s:
	ac = 0
	d1 = m.G1
	if d1 == 2 {
		goto ae
	}
	ad = e
	am = S
	an = al
	aR = c
	cd = ac
	ce = ac
	cf = ac
	cg = ac
af:
	ee = m.G1
	if ee == 2 {
		goto ag
	}
	ch = ac
ah:
	el = m.G1
	if el == 0 {
		goto ai
	}
	ao = am
	ap = an
	aT = cd
	aU = ce
	aV = cf
	aW = cg
aj:
	er = m.G1
	cj = 0
	if base.B2i32(er == cj)|base.B2i32(ch == cj) != 0 {
		goto ak
	}
al:
	et = m.G1
	if et == 0 {
		goto am
	}
b:
	cl = 1
	eF = m.G1
	if eF == cl {
		w = e
		x = f
		y = al
		z = g
		A = c
		B = S
		C = o
		D = j
		E = d
		J = r
		F = p
		G = k
		H = q
		I = cl
		goto a
	}
	goto t
ae:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 32
	d5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ad = d6
	am = d7
	an = d8
	aR = d9
	cd = ed
	ce = ea
	cf = eb
	cg = ec
	goto af
an:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aT
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 32
	goto b
ag:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	ch = ek
	goto ah
ai:
	aS = 4
	ci = ad + aS
	em = *(*int32)(unsafe.Add(a, uint32(ci)))
	en = *(*int32)(unsafe.Add(a, uint32(am+aS)))
	eo = *(*int32)(unsafe.Add(a, uint32(an+aS)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = eq
	ap = ep
	aT = eo
	aU = ci
	aV = em
	aW = en
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn11842(m, aV, aW, ao, aT, ap, aR)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto an
	}
	goto al
am:
	aX = ao + ap
	if aX != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto b
ao:
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	aY = aX
	aZ = eu + aX<<2 - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ev != 0 {
		goto ar
	}
	ck = aY - 1
	if ck != 0 {
		aY = ck
		aZ = aZ - 4
		goto aq
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	cm = 2
	aq = base.I32_wrap_i64(int64(uint64(int64(1097)<<(uint(base.I64_extend_i32_u(k))%64))>>10)) + cm
	eH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((eH-j)>>(uint(cm)%32)) < uint32(aq) {
		cX = e
		cY = f
		cZ = aq
		c0 = g
		c1 = c
		c2 = S
		c3 = o
		c4 = j
		c5 = d
		dp = r
		c6 = p
		c7 = k
		c8 = q
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = j + aq<<2
	a0 = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn11851(m, d, f, p, g, c)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		w = e
		x = f
		y = a0
		z = g
		A = c
		B = S
		C = o
		D = j
		E = d
		J = r
		F = p
		G = k
		H = q
		I = 2
		goto a
	}
	goto x
y:
	ar = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(as) < uint32(a1) {
		goto as
	}
	v = a1
	a3 = as
at:
	if v == 0 {
		goto e
	}
	co = 4
	cp = *(*int32)(unsafe.Add(a, uint32(d+co)))
	at = *(*int32)(unsafe.Add(a, uint32(e+co)))
	if v != 1 {
		goto au
	}
	cv = ar
	cw = ar
av:
	cx = cw << 2
	cy = at + cx
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(cx+cp))))
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(cy))))
	bR = hM + (hN + base.I64_extend_i32_u(cv))
	eN = base.B2i32(999999999 < uint64(bR))
	if 999999999 < uint64(bR) {
		goto aw
	}
	do = 0
ax:
	hO = do + bR
	*(*uint32)(unsafe.Add(a, uint32(cy))) = uint32(hO)
	av = eN
ay:
	if uint32(a3) <= uint32(v) {
		a7 = av
		goto f
	}
	if av == 0 {
		a7 = av
		goto f
	}
	aw = at + v<<2
	a6 = v + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	aH = hP + 1
	if aH != 1000000000 {
		goto aA
	}
	cz = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz
	if aH != 1000000000 {
		goto aC
	}
	if uint32(a6) < uint32(a3) {
		aw = aw + 4
		a6 = a6 + 1
		goto az
	}
aC:
	a7 = base.B2i32(aH == 1000000000)
f:
	if a7 == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + cB
	*(*int32)(unsafe.Add(a, uint32(at+cA<<2))) = cB
e:
	goto z
as:
	cn = (a1 - as) << 2
	if cn != 0 {
		goto aD
	}
aE:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	v = a2
	a3 = a2
	goto at
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	base.MemoryFill(m, eL+as<<2, int32(0), cn)
	goto aE
au:
	ae = at
	au = cp
	cq = ar
	cr = ar
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	hH = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	bP = hG + (hH + base.I64_extend_i32_u(cq))
	eM = base.B2i32(999999999 < uint64(bP))
	if 999999999 < uint64(bP) {
		goto aG
	}
	dm = 0
aH:
	hI = dm + bP
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(hI)
	cs = 4
	ct = ae + cs
	hJ = int64(*(*uint32)(unsafe.Add(a, uint32(au+cs))))
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	bQ = hJ + (hK + base.I64_extend_i32_u(eM))
	a4 = base.B2i32(999999999 < uint64(bQ))
	if 999999999 < uint64(bQ) {
		goto aI
	}
	dn = 0
aJ:
	hL = dn + bQ
	*(*uint32)(unsafe.Add(a, uint32(ct))) = uint32(hL)
	cu = 8
	a5 = cr + 2
	if v&-2 != a5 {
		ae = ae + cu
		au = au + cu
		cq = a4
		cr = a5
		goto aF
	}
	if v&1 == 0 {
		av = a4
		goto ay
	}
	cv = a4
	cw = a5
	goto av
aG:
	dm = 3294967296
	goto aH
aI:
	dn = 3294967296
	goto aJ
aw:
	do = 3294967296
	goto ax
aA:
	cz = base.I32_wrap_i64(aH)
	goto aB
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	m.G0 = d + 16
	m.StepsLeft = b
	return
C:
	cC = 0
	eQ = m.G1
	if eQ == 2 {
		goto aK
	}
	cD = cC
aL:
	eX = m.G1
	if eX == 2 {
		goto aM
	}
	cE = cC
aN:
	e4 = m.G1
	if e4 == 0 {
		goto aO
	}
	bp = cD
aP:
	e6 = m.G1
	cF = 0
	if base.B2i32(e6 == cF)|base.B2i32(cE == cF) != 0 {
		goto aQ
	}
aR:
	e9 = m.G1
	if e9 == 0 {
		goto aS
	}
aT:
	fk = m.G1
	if fk == 1 {
		w = e
		x = bg
		y = bh
		z = bi
		A = c
		B = bj
		C = bk
		D = bl
		E = d
		J = bT
		F = bm
		G = bn
		H = bo
		I = 3
		goto a
	}
	goto D
aK:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	cD = eW
	goto aL
aU:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cG = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + cG
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bp
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + cG
	goto aT
aM:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cE = e3
	goto aN
aO:
	e5 = m.G0
	T = e5 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 25272718
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 25247780
	*(*int32)(unsafe.Add(a, uint32(T))) = 25177579
	bp = T
	goto aP
aQ:
	m.StepsLeft = b - 1
	e7 = Fn12569(m, 28474384, 25401602, bp)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto aU
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cH = 0
	fn = m.G1
	if fn == 2 {
		goto aV
	}
	cI = cH
aW:
	fu = m.G1
	if fu == 2 {
		goto aX
	}
	cJ = cH
aY:
	fB = m.G1
	if fB == 0 {
		goto aZ
	}
	bq = cI
a0:
	fD = m.G1
	cK = 0
	if base.B2i32(fD == cK)|base.B2i32(cJ == cK) != 0 {
		goto a1
	}
a2:
	fG = m.G1
	if fG == 0 {
		goto a3
	}
a4:
	fR = m.G1
	if fR == 1 {
		w = e
		x = ay
		y = az
		z = aA
		A = c
		B = aB
		C = aC
		D = aD
		E = d
		J = aI
		F = aE
		G = aF
		H = aG
		I = 4
		goto a
	}
	goto G
aV:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cI = ft
	goto aW
a5:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cM
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bq
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + cM
	goto a4
aX:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cJ = fA
	goto aY
aZ:
	fC = *(*int32)(unsafe.Add(a, _consts[57]))
	bq = fC
	goto a0
a1:
	cL = 1
	m.StepsLeft = b - 1
	fE = Fn12575(m, 25392768, 33, cL, bq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cL {
		goto a5
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cN = 0
	fU = m.G1
	if fU == 2 {
		goto a6
	}
	cO = cN
a7:
	f1 = m.G1
	if f1 == 2 {
		goto a8
	}
	cP = cN
a9:
	f8 = m.G1
	if f8 == 0 {
		goto ba
	}
	bA = cO
bb:
	ga = m.G1
	cQ = 0
	if base.B2i32(ga == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bc
	}
bd:
	gd = m.G1
	if gd == 0 {
		goto be
	}
bf:
	gp = m.G1
	if gp == 1 {
		w = e
		x = br
		y = bs
		z = bt
		A = c
		B = bu
		C = bv
		D = bw
		E = d
		J = bU
		F = bx
		G = by
		H = bz
		I = 5
		goto a
	}
	goto K
a6:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cO = f0
	goto a7
bg:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cR = 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + cR
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = bA
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + cR
	goto bf
a8:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cP = f7
	goto a9
ba:
	f9 = m.G0
	U = f9 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 25272718
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 25247780
	*(*int32)(unsafe.Add(a, uint32(U))) = 25177579
	bA = U
	goto bb
bc:
	m.StepsLeft = b - 1
	gb = Fn12569(m, 28474384, 25401602, bA)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bg
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn12422(m)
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
	cS = 0
	gs = m.G1
	if gs == 2 {
		goto bh
	}
	cT = cS
bi:
	gz = m.G1
	if gz == 2 {
		goto bj
	}
	cU = cS
bk:
	gG = m.G1
	if gG == 0 {
		goto bl
	}
	bK = cT
bm:
	gI = m.G1
	cV = 0
	if base.B2i32(gI == cV)|base.B2i32(cU == cV) != 0 {
		goto bn
	}
bo:
	gL = m.G1
	if gL == 0 {
		goto bp
	}
bq:
	gW = m.G1
	if gW == 1 {
		w = e
		x = bB
		y = bC
		z = bD
		A = c
		B = bE
		C = bF
		D = bG
		E = d
		J = bV
		F = bH
		G = bI
		H = bJ
		I = 6
		goto a
	}
	goto O
bh:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cT = gy
	goto bi
br:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cW = 4
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + cW
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = bK
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cW
	goto bq
bj:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cU = gF
	goto bk
bl:
	gH = m.G0
	V = gH - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 542
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 25176403
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 25298407
	*(*int32)(unsafe.Add(a, uint32(V))) = 25355524
	bK = V
	goto bm
bn:
	m.StepsLeft = b - 1
	gJ = Fn12569(m, 28474384, 25401602, bK)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto br
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c9 = 0
	gZ = m.G1
	if gZ == 2 {
		goto bs
	}
	da = c9
bt:
	g6 = m.G1
	if g6 == 2 {
		goto bu
	}
	db = c9
bv:
	hd = m.G1
	if hd == 0 {
		goto bw
	}
	bL = da
bx:
	hf = m.G1
	dc = 0
	if base.B2i32(hf == dc)|base.B2i32(db == dc) != 0 {
		goto by
	}
bz:
	hi = m.G1
	if hi == 0 {
		goto bA
	}
bB:
	ht = m.G1
	if ht == 1 {
		w = cX
		x = cY
		y = cZ
		z = c0
		A = c1
		B = c2
		C = c3
		D = c4
		E = c5
		J = dp
		F = c6
		G = c7
		H = c8
		I = 7
		goto a
	}
	goto S
bs:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	da = g5
	goto bt
bC:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + dd
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = bL
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + dd
	goto bB
bu:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	db = hc
	goto bv
bw:
	he = m.G0
	W = he - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 25272718
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 25247780
	*(*int32)(unsafe.Add(a, uint32(W))) = 25177579
	bL = W
	goto bx
by:
	m.StepsLeft = b - 1
	hg = Fn12569(m, 28474384, 25401602, bL)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto bC
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, bB, bC, bD, bE, bF, g, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, d, k, b, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bS int32
	var bT, bU, bV, bW, bX, bY, s, bZ, b0, c, aV, b1, aW, b2, l, N int32
	var O, P, Q, R, S, aj, ak, b3, aX, B, b4, b5, f, b6, aY, b7 int32
	var aZ, b8, a0, al, t, n, u, o, b9, a1, ca, cb, cc, cd, p, ce int32
	var am, a2, a3, cf, a4, a5, cg, a6, a7, ch, C, T, an, v, ci, a8 int32
	var cj, U, V, ck, a9, cl, cm, ba, cn, bb, co, cp, W, X, Y, Z int32
	var cq, ao, cr, cs, ct, cu, cv, w, cw, cx, cy, cz, cA, cB, aa, ap int32
	var aq, ar, as, bc, cC, cD, cE, cF, cG, cH, cI, bd, cJ, be, q, bf int32
	var cK, cL, at, bg, bh, ab, cM, bi, cN, cO, bj, r, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, x, cX, cY, cZ, bk, c0, bl, bm, au, av, aw, c1 int32
	var bn, c2, c3, bo, c4, ax, y, z, ay, c5, c6, c7, ac, ad, ae, af int32
	var c8, c9, da, db, dc, dd, ag, de, df, dg, dh, ah, az, aA, aB, di int32
	var dj, dk, dl, dm, dn, do, dp, bp, bq, dq, dr, br, ds, dt, du, dv int32
	var dw, dx, dy, ai, dz, dA, dB, bs, dC, aC, dD, aD, bt, bu, bv, dE int32
	var aE, aF, aG, aH, aI, aJ, aK, dF, bw, dG, dH, dI, dJ, dK, dL, dM int32
	var bx, dN, dO, dP, dQ, dR, dS, dT, by, dU, dV, A, aL, dW, bz, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, bA, d5, d6, d7, d8, d9, ea, eb, D int32
	var E, F, G, H, I, J, K, L, ec, ed, ee, ef, eg, eh, h, ei int32
	var ej, ek int32
	var i, el, em, en, eo, ep, eq int64
	_ = dX
	j = 0
	bB = m.G1
	if bB == 2 {
		goto g
	}
	d = l0
	k = l1
	b = l2
	aM = j
	aN = j
	aO = j
	aP = j
	aQ = j
	aR = j
	aS = j
	aT = j
	aU = j
h:
	bS = m.G1
	if bS == 2 {
		goto i
	}
	s = j
j:
	bZ = m.G1
	if bZ == 0 {
		goto k
	}
	l = aM
	N = aN
	O = aO
	P = aP
	Q = aQ
	R = aR
	S = aS
	aj = aT
	ak = aU
l:
	b3 = m.G1
	aX = 0
	if base.B2i32(b3 == aX)|base.B2i32(s == aX) != 0 {
		goto m
	}
	f = P
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	al = N
	t = O
	n = Q
	u = R
	o = S
p:
	b9 = m.G1
	if b9 == 0 {
		goto q
	}
	C = al
	T = t
	an = n
	v = u
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	U = T
	V = an
t:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	W = C
	X = U
	Y = V
	Z = o
x:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
	bl = W
z:
	bm = X
	au = Y
	av = Z
	aw = bl
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	ax = k
	y = b
	z = aw
	ay = bm
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	ac = ax
	ad = ay
	ae = au
	af = v
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
	aC = ac
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
I:
	aD = aC
	bt = ad
	bu = ae
	bv = af
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	aE = aD
	aF = y
	aG = z
	aH = bt
	aI = bu
	aJ = bv
	aK = av
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 48
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bG
	k = bR
	b = bH
	aM = bI
	aN = bJ
	aO = bK
	aP = bL
	aQ = bM
	aR = bN
	aS = bO
	aT = bP
	aU = bQ
	goto h
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = L
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ak
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 48
	m.StepsLeft = e
	return 0
i:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	s = bY
	goto j
k:
	b0 = m.G0
	c = b0 - 112
	m.G0 = c
	aV = d + 28
	b1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	l = c
	N = b2
	O = c + 56
	P = aW
	Q = c + 48
	R = c + 40
	S = c + 32
	aj = c + 24
	ak = c + 16
	goto l
m:
	B = 0
	m.StepsLeft = e - 1
	b4 = Fn11635(m, N, P, 32, O, B, Q, B, R, S, B, aj, ak, B)
	a = m.M
	e = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		D = k
		E = b
		F = N
		G = O
		H = P
		I = Q
		J = R
		K = S
		L = B
		goto a
	}
	f = b4
	goto n
o:
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aZ = aY - b7
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aZ
	b8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	al = base.B2i32(a0 == 0)
	t = aZ
	n = a0
	u = b8
	o = aY
	goto p
q:
	if al == 0 {
		goto O
	}
	if u != 0 {
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cd == 0 {
		goto Q
	}
	p = b + 16
b:
	if p == 0 {
		aE = k
		aF = b
		aG = p
		aH = t
		aI = n
		aJ = u
		aK = o
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a2 = p
	a3 = ce
R:
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = a3 + (cf - t)
	a4 = 8
	a5 = k + a4
	cg = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cg - o
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(t) | base.I64_extend_i32_u(a6)<<32
	el = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = el
	a7 = b + a4
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	C = a7
	T = ch
	an = a6
	v = a5
	goto r
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am == 0 {
		aE = k
		aF = b
		aG = b
		aH = t
		aI = n
		aJ = am
		aK = o
		goto c
	}
	a2 = b
	a3 = am
	goto R
O:
	if u != 0 {
		goto S
	}
T:
	p = n + 8
	goto b
S:
	a1 = b + 28
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	cb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if uint32(cb+cc) < uint32(ca+u) {
		p = a1
		goto b
	}
	goto T
P:
	p = b + 28
	goto b
s:
	a8 = 0
	if T == a8 {
		bm = T
		au = an
		av = o
		aw = a8
		goto A
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	U = d + 156
	V = cj
	goto t
u:
	m.StepsLeft = e - 1
	Fn11612(m, U, V, C)
	a = m.M
	e = m.StepsLeft
	a9 = 1
	cl = m.G1
	if cl == a9 {
		D = k
		E = b
		F = C
		G = U
		H = f
		I = V
		J = v
		K = o
		L = a9
		goto a
	}
	goto v
w:
	ba = d + 28
	cn = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cn + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	em = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l))) = en
	W = l + 8
	X = bb
	Y = co
	Z = cp
	goto x
y:
	ao = 0
	cr = m.G1
	if cr == 2 {
		goto U
	}
	aa = Z
	ap = X
	aq = Y
	ar = W
	as = l
	bc = ao
V:
	cC = m.G1
	if cC == 2 {
		goto W
	}
	bd = ao
X:
	cJ = m.G1
	if cJ == 0 {
		goto Y
	}
	q = bc
	bf = ao
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
ab:
	cM = m.G1
	bi = 0
	if base.B2i32(cM == bi)|base.B2i32(bd == bi) != 0 {
		goto ac
	}
	bj = q
ad:
	r = bj
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		D = k
		E = b
		F = W
		G = X
		H = f
		I = Y
		J = v
		K = Z
		L = 2
		goto a
	}
	bl = bk
	goto z
U:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aa = cw
	ap = cB
	aq = cx
	ar = cy
	as = cz
	bc = cA
	goto V
ag:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	bk = 0
	goto d
W:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bd = cI
	goto X
Y:
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = be
	bf = base.B2i32(be == 0)
	goto Z
aa:
	if bf != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q+4)))
	at = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bg = cL - at
	bh = q + at
	ab = (-12 - bh) & 3
	if uint32(bg) < uint32(ab) {
		goto e
	}
	if !(uint32(bg-ab) < 24) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = ab + at + 24
		r = ab + (bh + 12)
		goto ae
	}
e:
	goto ab
ac:
	m.StepsLeft = e - 1
	cN = Fn11503(m, aa, 24, 4)
	a = m.M
	e = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto ag
	}
	bj = cN
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ap
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aq)
	cQ = 5
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cQ)
	eo = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ep
	bk = r
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = aw
	bn = b + 28
	eq = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(f+52))) = eq
	c2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(k+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	ax = base.B2i32(bo != c4)
	y = bo
	z = c3
	ay = bn
	goto C
D:
	if ax != 0 {
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if z == c6 {
		c7 = *(*int32)(unsafe.Add(a, uint32(d+40)))
		aD = c7
		bt = ay
		bu = au
		bv = v
		goto J
	}
ah:
	ac = d + 4
	ad = d + 40
	ae = d + 364
	af = z - y
	goto E
F:
	c9 = m.G1
	if c9 == 2 {
		goto ai
	}
	ah = ac
	az = ae
	aA = y
	aB = af
aj:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto ak
	}
	bp = 0
al:
	if base.B2i32(di == 0)|base.B2i32(bp == 0) != 0 {
		goto am
	}
	br = ah
an:
	ds = m.G1
	if ds == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dC = m.G1
	if dC == 1 {
		D = ac
		E = y
		F = z
		G = ad
		H = f
		I = ae
		J = af
		K = av
		L = 3
		goto a
	}
	aC = bs
	goto G
ai:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(ag)))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = de
	az = df
	aA = dg
	aB = dh
	goto aj
ap:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bq
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aB
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bs = 0
	goto f
ak:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bp = dp
	goto al
am:
	bq = 0
	m.StepsLeft = e - 1
	dq = Fn11557(m, ah, az, aA, aB, bq)
	a = m.M
	e = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto ap
	}
	br = dq
	goto an
ao:
	bs = br
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC
	*(*int32)(unsafe.Add(a, uint32(d+36))) = z
	*(*int32)(unsafe.Add(a, uint32(d+32))) = y
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aD
	m.G0 = l + 112
	m.StepsLeft = e
	return f
L:
	bw = 0
	dG = m.G1
	if dG == 2 {
		goto aq
	}
	bx = bw
ar:
	dN = m.G1
	if dN == 2 {
		goto as
	}
	by = bw
at:
	dU = m.G1
	if dU == 0 {
		goto au
	}
	aL = bx
av:
	dW = m.G1
	bz = 0
	if base.B2i32(dW == bz)|base.B2i32(by == bz) != 0 {
		goto aw
	}
ax:
	dZ = m.G1
	if dZ == 0 {
		goto ay
	}
az:
	ea = m.G1
	if ea == 1 {
		D = aE
		E = aF
		F = aG
		G = aH
		H = f
		I = aI
		J = aJ
		K = aK
		L = 4
		goto a
	}
	goto M
aq:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bx = dM
	goto ar
aA:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bA
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aL
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bA
	goto az
as:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	by = dT
	goto at
au:
	dV = m.G0
	A = dV - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 3149
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 25258768
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 25298506
	*(*int32)(unsafe.Add(a, uint32(A))) = 25372769
	aL = A
	goto av
aw:
	m.StepsLeft = e - 1
	dX = Fn12569(m, 28474384, 25401602, aL)
	a = m.M
	e = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aA
	}
	goto ax
ay:
	m.StepsLeft = e - 1
	Fn12422(m)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12128(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, en, eo, ep, eq, er, h, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, d, aB, cy, O, cz, P, Q, R, S, T, eC, eD, eE, eF, eG int32
	var eH, eI, G, eJ, cA, eK, U, x, eL, H, aC, eM, I, eN, cB, p int32
	var cC, f, cD, cE, i, k, l, n, aD, J, cF, cG, eO, eP, eQ, K int32
	var V, e, o, eR, eS, L, eT, cH, eU, eV, aE, eW, q, aF, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, cI, e5, cJ, cK, e6, e7, cL, e8, e9, cM int32
	var fa, fb, cN, cO, fc, fd, fe, aG, ff, cP, fg, fh, fi, fj, fk, fl int32
	var fm, N, cQ, fn, cR, t, cS, fo, fp, cT, cU, r, W, cV, aH, fq int32
	var fr, cW, c, aI, aJ, aK, aL, X, cX, aM, cY, cZ, aN, c0, aO, aP int32
	var aQ, Y, c1, aR, c2, c3, aS, c4, fs, aT, aU, aV, aW, Z, c5, aX int32
	var c6, c7, aY, c8, aZ, a0, a1, aa, c9, a2, da, db, a3, dc, a4, a5 int32
	var a6, ab, dd, a7, de, df, a8, dg, a9, ba, bb, ac, dh, bc, di, dj int32
	var bd, dk, be, bf, bg, ad, dl, bh, dm, dn, bi, do, bj, bk, bl, ae int32
	var dp, bm, dq, dr, bn, ds, bo, bp, bq, af, dt, br, du, dv, bs, dw int32
	var bt, bu, bv, ag, dx, bw, dy, dz, bx, dA, by, bz, bA, ah, dB, bB int32
	var dC, dD, bC, dE, bD, bE, bF, ai, dF, bG, dG, dH, bH, dI, dJ, bI int32
	var bJ, bK, aj, dK, bL, dL, dM, bM, dN, bN, bO, bP, ak, dO, bQ, dP int32
	var dQ, bR, dR, bS, bT, bU, al, dS, bV, dT, dU, bW, dV, bX, bY, bZ int32
	var am, dW, b0, dX, dY, b1, dZ, b2, b3, b4, an, d0, b5, d1, d2, b6 int32
	var d3, b7, b8, b9, ca, ao, d4, cb, d5, d6, cc, d7, cd, ce, cf, ap int32
	var d8, cg, d9, ea, ch, eb, ci, cj, ck, aq, ec, cl, ed, ee, cm, ef int32
	var u, eg, ft, cn, eh, fu, s, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var fv, ei, fw, fx, fy, fz, fA, fB, fC, ej, fD, fE, fF, fG, fH, fI int32
	var fJ, ek, fK, fL, y, cx, fM, el, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var em, fV, fW, fX, fY, fZ, f0, f1, z, v, A, w, B, C, D, E int32
	var F, f2, f3, f4, ar, as, at, au, av, aw, ax, ay, az, aA, f5, f6 int32
	var f7, f8, f9, ga, j, gb, gc, gd int32
	_ = fN
	g = 0
	en = m.G1
	if en == 2 {
		goto k
	}
	d = l0
	aB = g
	cy = g
	O = g
	cz = g
	P = g
	Q = g
	R = g
	S = g
	T = g
l:
	eC = m.G1
	if eC == 2 {
		goto m
	}
	G = g
n:
	eJ = m.G1
	if eJ == 0 {
		goto o
	}
	U = cy
	x = cz
p:
	eL = m.G1
	if eL == 0 {
		goto q
	}
	cC = aB
	f = U
	cD = O
	cE = x
	i = P
	k = R
	l = S
	n = T
r:
	aD = cC
	J = cD
	cF = cE
	cG = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = m.G1
	if eO == 0 {
		goto t
	}
	K = aD
	V = J
	e = cF
	o = cG
u:
	eR = m.G1
	if eR == 0 {
		goto v
	}
	L = V
w:
	eT = m.G1
	cH = 0
	if base.B2i32(eT == cH)|base.B2i32(G == cH) != 0 {
		goto x
	}
	aE = K
y:
	eW = m.G1
	if eW == 0 {
		t = aE
		cS = L
		goto z
	}
	q = aE
	aF = L
A:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(G == 1) != 0 {
		goto B
	}
	cR = q
C:
	t = cR
	cS = aF
z:
	fo = m.G1
	if fo == 0 {
		goto D
	}
	aH = cS
E:
	fq = m.G1
	if fq == 0 {
		goto F
	}
	co = t
	cp = f
	cq = aH
	cr = e
	cs = i
	ct = o
	cu = k
	cv = l
	cw = n
G:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(G == 2) != 0 {
		goto H
	}
I:
	f1 = m.G1
	if f1 == 0 {
		goto J
	}
	z = co
	v = cp
	A = cq
	w = cr
	B = cs
	C = ct
	D = cu
	E = cv
	F = cw
e:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(G == 3) != 0 {
		goto K
	}
b:
	f4 = m.G1
	if f4 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 40
	er = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+36))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = es
	aB = eB
	cy = et
	O = eA
	cz = eu
	P = ev
	Q = ew
	R = ex
	S = ey
	T = ez
	goto l
g:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aA
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = az
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 40
	m.StepsLeft = b
	return 0
m:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	G = eI
	goto n
o:
	cA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	U = base.B2i32(eK|32 != 112)
	x = cA
	goto p
q:
	if U != 0 {
		co = aB
		cp = U
		cq = O
		cr = x
		cs = P
		ct = Q
		cu = R
		cv = S
		cw = T
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = x + 1
	if uint32(aC) < uint32(H) {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aC
	m.StepsLeft = b
	return 0
O:
	I = x + 2
	*(*int32)(unsafe.Add(a, uint32(d+12))) = I
	if uint32(H) <= uint32(I) {
		p = I
		goto i
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if eN != 94 {
		p = I
		goto i
	}
	cB = x + 3
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cB
	p = cB
i:
	if uint32(H) <= uint32(p) {
		z = H
		v = p
		A = O
		w = p
		B = P
		C = Q
		D = R
		E = S
		F = T
		goto e
	}
	cC = H
	f = p
	cD = p
	cE = p
	i = d + 12
	k = d + 61
	l = d + 40
	n = d + 16
	goto r
M:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eM == 123 {
		goto O
	}
	goto N
t:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = aD - J
	V = base.B2i32(eQ != 1)
	e = J
	o = eP
	goto u
v:
	if V != 0 {
		q = K
		aF = V
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l)))
	L = eS
	goto w
x:
	m.StepsLeft = b - 1
	eU = Fn11585(m, L, e, K)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ar = K
		as = f
		at = L
		au = e
		av = i
		aw = o
		ax = k
		ay = l
		az = n
		aA = 0
		goto g
	}
	aE = eU
	goto y
B:
	eY = m.G1
	if eY == 2 {
		goto P
	}
	cI = 0
Q:
	e5 = m.G1
	cJ = 0
	if base.B2i32(e5 == cJ)&base.B2i32(cJ <= q) != 0 {
		goto R
	}
	ff = m.G1
	cP = 0
	if base.B2i32(ff == cP)|base.B2i32(cI == cP) != 0 {
		goto S
	}
T:
	fh = m.G1
	if fh == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = 1
	fn = m.G1
	if fn == cQ {
		ar = q
		as = f
		at = aF
		au = e
		av = i
		aw = o
		ax = k
		ay = l
		az = n
		aA = cQ
		goto g
	}
	cR = N
	goto C
V:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	N = 0
	goto f
P:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cI = e4
	goto Q
R:
	cK = 0
	if q == cK {
		aG = cK
		goto j
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[71]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[72]))))
	if cL == 0 {
		goto W
	}
	if q == 1 {
		goto h
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[71]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e9+cL<<4)+uint32(_consts[72]))))
	if cM == 0 {
		goto X
	}
	if q == 2 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[71]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(fb+cM<<4)+uint32(_consts[72]))))
	if cN == 0 {
		goto Y
	}
	if q == 3 {
		goto h
	}
	cO = 4
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[71]))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+cN<<(uint(cO)%32))+uint32(_consts[72]))))
	if fe == 0 {
		aG = cO
		goto j
	}
h:
	aG = 0
j:
	N = aG
	goto f
W:
	N = 1
	goto f
X:
	N = 2
	goto f
Y:
	N = 3
	goto f
S:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto V
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = 1
	if uint32(t) <= uint32(cT) {
		goto Z
	}
	cU = t
aa:
	r = fp + cU
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	switch o - 123 {
	case 0, 1:
		z = t
		v = f
		A = r
		w = e
		B = i
		C = o
		D = k
		E = l
		F = n
		goto e
	case 2:
		goto ab
	default:
	}
	if uint32(o-40) < 2 {
		z = t
		v = f
		A = r
		w = e
		B = i
		C = o
		D = k
		E = l
		F = n
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	cV = base.B2i32(uint32(W) <= uint32(r))
	if uint32(W) <= uint32(r) {
		z = W
		v = f
		A = r
		w = e
		B = i
		C = cV
		D = k
		E = l
		F = n
		goto e
	}
	aD = W
	J = r
	cF = e
	cG = cV
	goto s
Z:
	cU = cT
	goto aa
ab:
	aH = r
	goto E
F:
	if f == e {
		z = t
		v = f
		A = aH
		w = e
		B = i
		C = o
		D = k
		E = l
		F = n
		goto e
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cW = base.B2i32(fr == 94)
	c = f + cW
	aI = e - f
	switch aI - cW - 3 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
	case 5:
		goto ag
	}
a:
	u = 1
d:
	eg = d + 44
	ft = *(*int32)(unsafe.Add(a, uint32(eg)))
	if ft == 0 {
		goto ah
	}
ai:
	cn = 1
	if u == 0 {
		s = cn
		goto c
	}
	eh = d + 52
	fu = *(*int32)(unsafe.Add(a, uint32(eh)))
	if fu != 0 {
		s = cn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+56))) = aI
	*(*int32)(unsafe.Add(a, uint32(eh))) = f
	s = cn
c:
	m.StepsLeft = b
	return s
ag:
	b7 = 0
	b8 = c
	b9 = 25299814
	ca = 7
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((ao-65)&255) < 26 {
		goto ak
	}
	d4 = ao
al:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if uint32((cb-65)&255) < 26 {
		goto am
	}
	d5 = cb
an:
	d6 = d4 - d5
	if d6 != 0 {
		d7 = d6
		goto ao
	}
	if ao == 0 {
		goto ap
	}
	cc = 1
	if ca != 0 {
		b8 = b8 + cc
		b9 = b9 + cc
		ca = ca - cc
		goto aj
	}
ap:
	d7 = 0
ao:
	if d7 == 0 {
		u = b7
		goto d
	}
	cd = c
	ce = 25299805
	cf = 7
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if uint32((ap-65)&255) < 26 {
		goto ar
	}
	d8 = ap
as:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32((cg-65)&255) < 26 {
		goto at
	}
	d9 = cg
au:
	ea = d8 - d9
	if ea != 0 {
		eb = ea
		goto av
	}
	if ap == 0 {
		goto aw
	}
	ch = 1
	if cf != 0 {
		cd = cd + ch
		ce = ce + ch
		cf = cf - ch
		goto aq
	}
aw:
	eb = 0
av:
	if eb == 0 {
		u = b7
		goto d
	}
	ci = c
	cj = 25297920
	ck = 7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if uint32((aq-65)&255) < 26 {
		goto ay
	}
	ec = aq
az:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if uint32((cl-65)&255) < 26 {
		goto aA
	}
	ed = cl
aB:
	ee = ec - ed
	if ee != 0 {
		ef = ee
		goto aC
	}
	if aq == 0 {
		goto aD
	}
	cm = 1
	if ck != 0 {
		ci = ci + cm
		cj = cj + cm
		ck = ck - cm
		goto ax
	}
aD:
	ef = 0
aC:
	if ef == 0 {
		u = b7
		goto d
	}
	goto a
af:
	b2 = c
	b3 = 25183395
	b4 = 5
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if uint32((an-65)&255) < 26 {
		goto aF
	}
	d0 = an
aG:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32((b5-65)&255) < 26 {
		goto aH
	}
	d1 = b5
aI:
	d2 = d0 - d1
	if d2 != 0 {
		d3 = d2
		goto aJ
	}
	if an == 0 {
		goto aK
	}
	b6 = 1
	if b4 != 0 {
		b2 = b2 + b6
		b3 = b3 + b6
		b4 = b4 - b6
		goto aE
	}
aK:
	d3 = 0
aJ:
	if d3 == 0 {
		goto b
	}
	goto a
ae:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch fs | 32 - 97 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	default:
		goto a
	case 6:
		goto aP
	case 11:
		goto aQ
	case 15:
		goto aR
	case 18:
		goto aS
	case 20:
		goto aT
	}
ad:
	aO = c
	aP = 25281153
	aQ = 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32((Y-65)&255) < 26 {
		goto aV
	}
	c1 = Y
aW:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if uint32((aR-65)&255) < 26 {
		goto aX
	}
	c2 = aR
aY:
	c3 = c1 - c2
	if c3 != 0 {
		c4 = c3
		goto aZ
	}
	if Y == 0 {
		goto a0
	}
	aS = 1
	if aQ != 0 {
		aO = aO + aS
		aP = aP + aS
		aQ = aQ - aS
		goto aU
	}
a0:
	c4 = 0
aZ:
	if c4 == 0 {
		goto b
	}
	goto a
ac:
	aJ = c
	aK = 25236597
	aL = 2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uint32((X-65)&255) < 26 {
		goto a2
	}
	cX = X
a3:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if uint32((aM-65)&255) < 26 {
		goto a4
	}
	cY = aM
a5:
	cZ = cX - cY
	if cZ != 0 {
		c0 = cZ
		goto a6
	}
	if X == 0 {
		goto a7
	}
	aN = 1
	if aL != 0 {
		aJ = aJ + aN
		aK = aK + aN
		aL = aL - aN
		goto a1
	}
a7:
	c0 = 0
a6:
	if c0 != 0 {
		goto a
	}
	u = 0
	goto d
a2:
	cX = X | 32
	goto a3
a4:
	cY = aM | 32
	goto a5
aV:
	c1 = Y | 32
	goto aW
aX:
	c2 = aR | 32
	goto aY
aT:
	bX = c
	bY = 25217225
	bZ = 4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if uint32((am-65)&255) < 26 {
		goto a9
	}
	dW = am
ba:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if uint32((b0-65)&255) < 26 {
		goto bb
	}
	dX = b0
bc:
	dY = dW - dX
	if dY != 0 {
		dZ = dY
		goto bd
	}
	if am == 0 {
		goto be
	}
	b1 = 1
	if bZ != 0 {
		bX = bX + b1
		bY = bY + b1
		bZ = bZ - b1
		goto a8
	}
be:
	dZ = 0
bd:
	if dZ == 0 {
		goto b
	}
	goto a
aS:
	bS = c
	bT = 25280602
	bU = 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if uint32((al-65)&255) < 26 {
		goto bg
	}
	dS = al
bh:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if uint32((bV-65)&255) < 26 {
		goto bi
	}
	dT = bV
bj:
	dU = dS - dT
	if dU != 0 {
		dV = dU
		goto bk
	}
	if al == 0 {
		goto bl
	}
	bW = 1
	if bU != 0 {
		bS = bS + bW
		bT = bT + bW
		bU = bU - bW
		goto bf
	}
bl:
	dV = 0
bk:
	if dV == 0 {
		goto b
	}
	goto a
aR:
	dJ = 1
	bI = c
	bJ = 25177647
	bK = 4
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if uint32((aj-65)&255) < 26 {
		goto bn
	}
	dK = aj
bo:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if uint32((bL-65)&255) < 26 {
		goto bp
	}
	dL = bL
bq:
	dM = dK - dL
	if dM != 0 {
		dN = dM
		goto br
	}
	if aj == 0 {
		goto bs
	}
	bM = 1
	if bK != 0 {
		bI = bI + bM
		bJ = bJ + bM
		bK = bK - bM
		goto bm
	}
bs:
	dN = 0
br:
	if dN == 0 {
		s = dJ
		goto c
	}
	bN = c
	bO = 25185965
	bP = 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if uint32((ak-65)&255) < 26 {
		goto bu
	}
	dO = ak
bv:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if uint32((bQ-65)&255) < 26 {
		goto bw
	}
	dP = bQ
bx:
	dQ = dO - dP
	if dQ != 0 {
		dR = dQ
		goto by
	}
	if ak == 0 {
		goto bz
	}
	bR = 1
	if bP != 0 {
		bN = bN + bR
		bO = bO + bR
		bP = bP - bR
		goto bt
	}
bz:
	dR = 0
by:
	if dR != 0 {
		goto a
	}
	s = dJ
	goto c
aQ:
	by = c
	bz = 25214698
	bA = 4
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((ah-65)&255) < 26 {
		goto bB
	}
	dB = ah
bC:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if uint32((bB-65)&255) < 26 {
		goto bD
	}
	dC = bB
bE:
	dD = dB - dC
	if dD != 0 {
		dE = dD
		goto bF
	}
	if ah == 0 {
		goto bG
	}
	bC = 1
	if bA != 0 {
		by = by + bC
		bz = bz + bC
		bA = bA - bC
		goto bA
	}
bG:
	dE = 0
bF:
	if dE == 0 {
		goto b
	}
	bD = c
	bE = 25234030
	bF = 4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if uint32((ai-65)&255) < 26 {
		goto bI
	}
	dF = ai
bJ:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if uint32((bG-65)&255) < 26 {
		goto bK
	}
	dG = bG
bL:
	dH = dF - dG
	if dH != 0 {
		dI = dH
		goto bM
	}
	if ai == 0 {
		goto bN
	}
	bH = 1
	if bF != 0 {
		bD = bD + bH
		bE = bE + bH
		bF = bF - bH
		goto bH
	}
bN:
	dI = 0
bM:
	if dI != 0 {
		goto a
	}
	u = 0
	goto d
aP:
	bo = c
	bp = 25247224
	bq = 4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if uint32((af-65)&255) < 26 {
		goto bP
	}
	dt = af
bQ:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if uint32((br-65)&255) < 26 {
		goto bR
	}
	du = br
bS:
	dv = dt - du
	if dv != 0 {
		dw = dv
		goto bT
	}
	if af == 0 {
		goto bU
	}
	bs = 1
	if bq != 0 {
		bo = bo + bs
		bp = bp + bs
		bq = bq - bs
		goto bO
	}
bU:
	dw = 0
bT:
	if dw == 0 {
		goto b
	}
	bt = c
	bu = 25242402
	bv = 4
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if uint32((ag-65)&255) < 26 {
		goto bW
	}
	dx = ag
bX:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32((bw-65)&255) < 26 {
		goto bY
	}
	dy = bw
bZ:
	dz = dx - dy
	if dz != 0 {
		dA = dz
		goto b0
	}
	if ag == 0 {
		goto b1
	}
	bx = 1
	if bv != 0 {
		bt = bt + bx
		bu = bu + bx
		bv = bv - bx
		goto bV
	}
b1:
	dA = 0
b0:
	if dA != 0 {
		goto a
	}
	u = 0
	goto d
aO:
	bj = c
	bk = 25183396
	bl = 4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if uint32((ae-65)&255) < 26 {
		goto b3
	}
	dp = ae
b4:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if uint32((bm-65)&255) < 26 {
		goto b5
	}
	dq = bm
b6:
	dr = dp - dq
	if dr != 0 {
		ds = dr
		goto b7
	}
	if ae == 0 {
		goto b8
	}
	bn = 1
	if bl != 0 {
		bj = bj + bn
		bk = bk + bn
		bl = bl - bn
		goto b2
	}
b8:
	ds = 0
b7:
	if ds == 0 {
		goto b
	}
	goto a
aN:
	be = c
	bf = 25238203
	bg = 4
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if uint32((ad-65)&255) < 26 {
		goto ca
	}
	dl = ad
cb:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if uint32((bh-65)&255) < 26 {
		goto cc
	}
	dm = bh
cd:
	dn = dl - dm
	if dn != 0 {
		do = dn
		goto ce
	}
	if ad == 0 {
		goto cf
	}
	bi = 1
	if bg != 0 {
		be = be + bi
		bf = bf + bi
		bg = bg - bi
		goto b9
	}
cf:
	do = 0
ce:
	if do == 0 {
		goto b
	}
	goto a
aM:
	a9 = c
	ba = 25242301
	bb = 4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ac-65)&255) < 26 {
		goto ch
	}
	dh = ac
ci:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((bc-65)&255) < 26 {
		goto cj
	}
	di = bc
ck:
	dj = dh - di
	if dj != 0 {
		dk = dj
		goto cl
	}
	if ac == 0 {
		goto cm
	}
	bd = 1
	if bb != 0 {
		a9 = a9 + bd
		ba = ba + bd
		bb = bb - bd
		goto cg
	}
cm:
	dk = 0
cl:
	if dk == 0 {
		goto b
	}
	goto a
aL:
	aT = 1
	aU = c
	aV = 25236710
	aW = 4
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if uint32((Z-65)&255) < 26 {
		goto co
	}
	c5 = Z
cp:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((aX-65)&255) < 26 {
		goto cq
	}
	c6 = aX
cr:
	c7 = c5 - c6
	if c7 != 0 {
		c8 = c7
		goto cs
	}
	if Z == 0 {
		goto ct
	}
	aY = 1
	if aW != 0 {
		aU = aU + aY
		aV = aV + aY
		aW = aW - aY
		goto cn
	}
ct:
	c8 = 0
cs:
	if c8 == 0 {
		s = aT
		goto c
	}
	aZ = c
	a0 = 25300363
	a1 = 4
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32((aa-65)&255) < 26 {
		goto cv
	}
	c9 = aa
cw:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((a2-65)&255) < 26 {
		goto cx
	}
	da = a2
cy:
	db = c9 - da
	if db != 0 {
		dc = db
		goto cz
	}
	if aa == 0 {
		goto cA
	}
	a3 = 1
	if a1 != 0 {
		aZ = aZ + a3
		a0 = a0 + a3
		a1 = a1 - a3
		goto cu
	}
cA:
	dc = 0
cz:
	if dc == 0 {
		s = aT
		goto c
	}
	a4 = c
	a5 = 25316971
	a6 = 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if uint32((ab-65)&255) < 26 {
		goto cC
	}
	dd = ab
cD:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((a7-65)&255) < 26 {
		goto cE
	}
	de = a7
cF:
	df = dd - de
	if df != 0 {
		dg = df
		goto cG
	}
	if ab == 0 {
		goto cH
	}
	a8 = 1
	if a6 != 0 {
		a4 = a4 + a8
		a5 = a5 + a8
		a6 = a6 - a8
		goto cB
	}
cH:
	dg = 0
cG:
	if dg != 0 {
		goto a
	}
	s = aT
	goto c
co:
	c5 = Z | 32
	goto cp
cq:
	c6 = aX | 32
	goto cr
cv:
	c9 = aa | 32
	goto cw
cx:
	da = a2 | 32
	goto cy
cC:
	dd = ab | 32
	goto cD
cE:
	de = a7 | 32
	goto cF
ch:
	dh = ac | 32
	goto ci
cj:
	di = bc | 32
	goto ck
ca:
	dl = ad | 32
	goto cb
cc:
	dm = bh | 32
	goto cd
b3:
	dp = ae | 32
	goto b4
b5:
	dq = bm | 32
	goto b6
bP:
	dt = af | 32
	goto bQ
bR:
	du = br | 32
	goto bS
bW:
	dx = ag | 32
	goto bX
bY:
	dy = bw | 32
	goto bZ
bB:
	dB = ah | 32
	goto bC
bD:
	dC = bB | 32
	goto bE
bI:
	dF = ai | 32
	goto bJ
bK:
	dG = bG | 32
	goto bL
bn:
	dK = aj | 32
	goto bo
bp:
	dL = bL | 32
	goto bq
bu:
	dO = ak | 32
	goto bv
bw:
	dP = bQ | 32
	goto bx
bg:
	dS = al | 32
	goto bh
bi:
	dT = bV | 32
	goto bj
a9:
	dW = am | 32
	goto ba
bb:
	dX = b0 | 32
	goto bc
aF:
	d0 = an | 32
	goto aG
aH:
	d1 = b5 | 32
	goto aI
ak:
	d4 = ao | 32
	goto al
am:
	d5 = cb | 32
	goto an
ar:
	d8 = ap | 32
	goto as
at:
	d9 = cg | 32
	goto au
ay:
	ec = aq | 32
	goto az
aA:
	ed = cl | 32
	goto aB
ah:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = aI
	*(*int32)(unsafe.Add(a, uint32(eg))) = f
	goto ai
H:
	ei = 0
	fw = m.G1
	if fw == 2 {
		goto cI
	}
	ej = ei
cJ:
	fD = m.G1
	if fD == 2 {
		goto cK
	}
	ek = ei
cL:
	fK = m.G1
	if fK == 0 {
		goto cM
	}
	cx = ej
cN:
	fM = m.G1
	el = 0
	if base.B2i32(fM == el)|base.B2i32(ek == el) != 0 {
		goto cO
	}
cP:
	fP = m.G1
	if fP == 0 {
		goto cQ
	}
cR:
	f0 = m.G1
	if f0 == 1 {
		ar = co
		as = cp
		at = cq
		au = cr
		av = cs
		aw = ct
		ax = cu
		ay = cv
		az = cw
		aA = 2
		goto g
	}
	goto I
cI:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	ej = fC
	goto cJ
cS:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	em = 4
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + em
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cx
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + em
	goto cR
cK:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ek = fJ
	goto cL
cM:
	fL = m.G0
	y = fL - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1040
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 25265101
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 25298457
	*(*int32)(unsafe.Add(a, uint32(y))) = 25368854
	cx = y
	goto cN
cO:
	m.StepsLeft = b - 1
	fN = Fn12569(m, 28474384, 25401602, cx)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto cS
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn12116(m, d, v, w, 27887200)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		ar = z
		as = v
		at = A
		au = w
		av = B
		aw = C
		ax = D
		ay = E
		az = F
		aA = 3
		goto g
	}
	goto b
L:
	m.StepsLeft = b
	return 1
}
