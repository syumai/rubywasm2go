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
	dB = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	aP = dA
	aQ = dB
	goto at
au:
	m.StepsLeft = b - 1
	dD = Fn9388(m, aP, Y, aO, aQ)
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
	eb = Fn10770(m, ae, aS, aT, aU, bA)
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
	bH = 20086000
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	t = ex
	goto b
aG:
	bH = 20086004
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
	bM = Fn10996(m)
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
	eU = Fn5521(m, an, ao, 4, 20)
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
	Fn10463(m, l)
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
	bW = Fn10996(m)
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
	fA = Fn5521(m, au, av, 4, 20)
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
	Fn10463(m, n)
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
	cc = Fn10996(m)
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
	gj = Fn5521(m, aD, aE, 4, 20)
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
	Fn10463(m, o)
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
	Fn9432(m, c)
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
	aY = base.B2i32(E == 17199216)
	if E == 17199216 {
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
	Fn4999(m, u, 17199216)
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
	if Z == 17199216 {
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
	Fn4999(m, g, 17199216)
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
	Fn5526(m, c, H)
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
	Fn5526(m, c, I)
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
	Fn5526(m, c, J)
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
	Fn5526(m, c, K)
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
	Fn5526(m, c, L)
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
	Fn5526(m, c, N)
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
	Fn5526(m, c, af)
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
	Fn5100(m, c)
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
	Fn5000(m, c, 16869468)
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
	Fn5000(m, y, 16869468)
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
	Fn4959(m, aS, 16869444, 0)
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
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c0, c1, c2, c3, c4, h, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var S, F, x, b3, K, b4, A, L, G, de, df, dg, dh, di, dj, dk int32
	var f, dl, dm, b5, c, H, dn, do, b6, b7, dp, dq, dr, ds, dt, aQ int32
	var du, dv, dw, aq, aR, aS, dx, dy, dz, dA, dB, dC, dD, aT, dE, b8 int32
	var dF, dG, aU, dH, b9, dI, dJ, ca, cb, dK, dL, dM, dN, dO, dP, aV int32
	var dQ, dR, dS, dT, dU, dV, dW, ar, dX, cc, dY, dZ, d0, d1, d2, aW int32
	var d3, d4, e, cd, d5, d6, d7, d8, d9, ea, eb, V, ec, aX, ed, ee int32
	var ce, cf, aY, ef, cg, eg, eh, ch, ei, ej, W, ek, el, ci, em, en int32
	var eo, ep, eq, er, es, et, eu, cj, ev, ew, ck, ex, ab, ac, ey, ez int32
	var eA, eB, eC, eD, aZ, eE, eF, eG, cl, eH, eI, cm, cn, co, cp, a0 int32
	var a1, eJ, ad, eK, eL, eM, eN, eO, ae, eP, eQ, eR, eS, eT, af, X int32
	var cq, cr, a2, eU, eV, eW, eX, eY, eZ, e0, as, e1, e2, cs, e3, e4 int32
	var a3, N, e5, at, e6, ct, e7, e8, au, e9, fa, av, fb, fc, cu, fd int32
	var a4, fe, ff, fg, a5, a6, a7, fh, cv, fi, fj, fk, a8, a9, ba, bb int32
	var bc, fl, fm, fn, fo, fp, fq, ag, fr, fs, ft, fu, fv, aw, fw, ax int32
	var fx, bd, fy, fz, fA, fB, fC, be, fD, fE, fF, ay, cw, cx, fG, fH int32
	var fI, fJ, fK, fL, fM, cy, fN, fO, az, bf, aA, fP, cz, cA, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, bg, fZ, f0, f1, f2, f3, aB, f4, bh int32
	var bi, f5, bj, f6, f7, f8, f9, ah, aC, ai, I, y, ga, gb, gc, gd int32
	var ge, i, B, gf, bk, gg, gh, gi, gj, gk, aj, gl, gm, gn, gp, gq int32
	var bl, bm, aD, cB, cC, gr, gs, gt, gu, gv, gw, gx, cD, gy, gz, bn int32
	var cE, gA, gB, gC, bo, bp, gD, cF, gE, gF, cG, gG, gH, gI, gJ, gK int32
	var gL, gM, ak, gN, gO, gP, cH, gQ, d, gR, bq, gS, gT, br, gU, gV int32
	var gW, T, O, C, P, J, gX, gY, gZ, g0, g1, cI, cJ, bs, al, am int32
	var g2, aE, bt, bu, g3, g4, g5, bv, g6, g7, aF, g8, g9, ha, bw, bx int32
	var by, bz, bA, bB, bC, bD, hb, hc, hd, he, hf, hg, hh, hi, aG, hj int32
	var hk, hl, hm, hn, ho, hp, bE, hq, cK, hr, hs, bF, ht, cL, hu, hv int32
	var cM, cN, hw, hx, hy, hz, hA, cO, hB, hC, hD, hE, hF, hG, hH, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, hI, hJ, hK, hL, hM, hN, hO, hP, aH int32
	var hQ, hR, hS, hT, hU, hV, hW, bO, hX, cP, hY, hZ, bP, h0, cQ, h1 int32
	var h2, cR, cS, h3, h4, h5, h6, h7, cT, h8, h9, ia, ib, ic, id, ie int32
	var an, aI, aJ, aK, aL, aM, aN, aO, ig, ih, ii, j, k, l, n, o int32
	var p, q, r, s, ij, ik, il, im, in, io, t, ip, iq, ir int32
	var cU, is, it, bQ, Y, bR, cV, bS, bT, iu, U, iv, iw, bU, bV, ix float64
	var bW, bX, cW, iy, ao, Z, z, ap, bY, bZ, cX, g, Q, iz, D, b0 float64
	var b1, aP, u, v float64
	var iA, aa, iB, cY, cZ, E, b2, iC, w int64
	_, _ = fi, fQ
	R = 0
	cU = float64(0)
	c0 = m.G1
	if c0 == 2 {
		goto q
	}
	S = l0
	F = l1
	x = l2
	b3 = R
	bQ = cU
	K = R
	b4 = R
	Y = cU
	A = R
	aa = 0
	L = R
	G = R
r:
	de = m.G1
	if de == 2 {
		goto s
	}
	f = R
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	c = b3
	H = b4
v:
	dn = m.G1
	if dn == 0 {
		goto w
	}
	bS = bQ
x:
	do = m.G1
	b6 = 0
	if base.B2i32(do == b6)|base.B2i32(f == b6) != 0 {
		goto y
	}
z:
	dU = m.G1
	if dU == 0 {
		goto A
	}
	bT = bS
B:
	dV = m.G1
	if dV == 0 {
		goto C
	}
	ar = S
D:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	z = bT
F:
	eI = m.G1
	if eI == 0 {
		goto G
	}
	a1 = ar
	bZ = Y
H:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	fv = m.G1
	if fv != 0 {
		goto K
	}
	cX = float64(2.299161e+06)
L:
	aw = a1
	g = cX
	Q = bZ
e:
	fw = m.G1
	if fw != 0 {
		goto M
	}
	ax = c - -64
N:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	E = aa
P:
	f3 = m.G1
	if f3 != 0 {
		goto Q
	}
	aB = base.B2i32(E == -1)
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	ah = aB
	aC = F
	ai = K
	I = H
	y = L
T:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	gc = m.G1
	if gc == 0 {
		goto W
	}
	i = aC
	D = Q
	B = G
X:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	d = ah
Z:
	gR = m.G1
	if gR == 0 {
		goto aa
	}
	O = i
	C = x
	P = ai
	J = A
ab:
	gX = m.G1
	if gX == 0 {
		goto ac
	}
ad:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
f:
	g0 = m.G1
	if g0 == 0 {
		goto af
	}
	bs = O
	al = C
	am = I
ag:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
	bu = bs
ai:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
ak:
	g5 = m.G1
	if g5 == 0 {
		goto al
	}
	bv = bu
am:
	g6 = m.G1
	if g6|al&1 == 0 {
		goto an
	}
	aF = P
ao:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
aq:
	ha = m.G1
	if ha == 0 {
		goto ar
	}
	bw = d
	bx = bv
	by = al
	bz = aF
	bA = am
	b0 = D
	bB = J
	bC = y
	bD = B
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	hH = m.G1
	if hH == 0 {
		goto av
	}
	bG = bw
	bH = bx
	bI = by
	bJ = bz
	bK = bA
	b1 = b0
	bL = bB
	bM = bC
	bN = bD
aw:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	ie = m.G1
	if ie == 0 {
		goto az
	}
	an = bG
	aI = bH
	aJ = bI
	aK = bJ
	aL = bK
	aP = b1
	aM = bL
	aN = bM
	aO = bN
g:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
aB:
	ii = m.G1
	if ii == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 60
	c4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	is = *(*float64)(unsafe.Add(a, uint32(h)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	it = *(*float64)(unsafe.Add(a, uint32(h)+32))
	da = *(*int32)(unsafe.Add(a, uint32(h)+40))
	iA = *(*int64)(unsafe.Add(a, uint32(h)+44))
	db = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = c5
	F = dd
	x = c6
	b3 = c7
	bQ = is
	K = c8
	b4 = c9
	Y = it
	A = da
	aa = iA
	L = db
	G = dc
	goto r
a:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = s
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(t)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = r
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 60
	m.StepsLeft = b
	return 0
s:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	f = dk
	goto t
u:
	dm = m.G0
	b5 = dm - 80
	m.G0 = b5
	c = b5
	H = base.B2i32(S < 0)
	goto v
w:
	if H != 0 {
		cV = bQ
		goto aD
	}
	bR = float64(2.299161e+06)
	switch S {
	case 0:
		aw = S
		g = bR
		Q = Y
		goto e
	case 1:
		bT = bR
		goto B
	default:
		cV = bR
	}
aD:
	bS = cV
	goto x
y:
	b7 = 0
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	aq = S
	aR = b7
	aS = 1
aF:
	dx = m.G1
	if dx == 2 {
		goto aG
	}
	aT = b7
aH:
	dE = m.G1
	b8 = 0
	if base.B2i32(dE == b8)|base.B2i32(aT == b8) != 0 {
		goto aI
	}
	aU = aq
aJ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aT == 1) != 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
aN:
	dT = m.G1
	if dT == 1 {
		j = S
		k = F
		l = x
		u = bS
		n = K
		o = H
		v = Y
		p = A
		w = aa
		q = L
		r = G
		s = 0
		goto a
	}
	goto z
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aq = du
	aR = dv
	aS = dw
	goto aF
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = cb
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	goto aN
aG:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aT = dD
	goto aH
aI:
	m.StepsLeft = b - 1
	dF = Fn10703(m, aq, aR, aS)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ca = aq
		cb = 0
		goto i
	}
	aU = dF
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5130(m, aU)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dI = m.G1
	if dI == b9 {
		ca = aU
		cb = b9
		goto i
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = dW
	goto D
E:
	cc = 0
	dY = m.G1
	if dY == 2 {
		goto aO
	}
	e = ar
	cd = cc
	U = float64(0)
aP:
	d5 = m.G1
	if d5 == 2 {
		goto aQ
	}
	V = cc
aR:
	ec = m.G1
	if ec != 0 {
		goto aS
	}
	aX = base.B2i32(e == 0)
aT:
	ed = m.G1
	if ed == 0 {
		goto aU
	}
	aY = aX
aV:
	ef = m.G1
	cg = 0
	if base.B2i32(ef == cg)|base.B2i32(V == cg) != 0 {
		goto aW
	}
aX:
	eh = m.G1
	if eh == 0 {
		goto aY
	}
	ch = aY
aZ:
	ei = m.G1
	if ei == 0 {
		goto a0
	}
	W = ch
a1:
	ek = m.G1
	if ek == 0 {
		goto a2
	}
a3:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(V == 1) != 0 {
		goto a4
	}
	bU = U
a5:
	en = m.G1
	if en == 0 {
		goto a6
	}
	bV = bU
a7:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(V == 2) != 0 {
		goto a8
	}
	bW = bV
a9:
	eq = m.G1
	if eq == 0 {
		goto ba
	}
	bX = bW
bb:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(V == 3) != 0 {
		goto bc
	}
bd:
	et = m.G1
	if et == 0 {
		goto be
	}
	cW = bX
bf:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(V == 4) != 0 {
		goto bg
	}
	ck = e
bh:
	ex = m.G1
	if ex == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cl = 1
	eH = m.G1
	if eH == cl {
		j = ar
		k = F
		l = x
		u = bT
		n = K
		o = H
		v = Y
		p = A
		w = aa
		q = L
		r = G
		s = cl
		goto a
	}
	z = Z
	goto F
aO:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	iu = *(*float64)(unsafe.Add(a, uint32(aW)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	e = d3
	cd = d4
	U = iu
	goto aP
c:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ab
	*(*float64)(unsafe.Add(a, uint32(aZ)+8)) = ao
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	Z = float64(0)
	goto b
aQ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	V = eb
	goto aR
aS:
	aX = cd
	goto aT
aU:
	if aX == 0 {
		goto bj
	}
bk:
	ce = 0
	cf = base.B2i32(e&1 == ce)
	if cf == ce {
		goto bl
	}
	aY = cf
	goto aV
bj:
	ee = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		ch = ee
		goto aZ
	}
	goto bk
bl:
	Z = base.F64_convert_i32_s(e >> 1)
	goto b
aW:
	m.StepsLeft = b - 1
	Fn5021(m, e, 16798889)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ab = aY
		ao = U
		ac = 0
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	W = ej&31 - 4
	goto a1
a2:
	switch W {
	case 0:
		goto bm
	case 1:
		bX = U
		goto bb
	default:
		cW = U
		goto bf
	case 6:
	case 11:
		bV = U
		goto a7
	}
	goto a3
bm:
	iv = *(*float64)(unsafe.Add(a, uint32(e+12)))
	Z = iv
	goto b
a4:
	m.StepsLeft = b - 1
	iw = Fn4156(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	em = m.G1
	if em == ci {
		ab = W
		ao = U
		ac = ci
		goto c
	}
	bU = iw
	goto a5
a6:
	Z = bU
	goto b
a8:
	m.StepsLeft = b - 1
	ix = Fn7560(m, e)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ab = W
		ao = bV
		ac = 2
		goto c
	}
	bW = ix
	goto a9
ba:
	Z = bW
	goto b
bc:
	m.StepsLeft = b - 1
	Fn5021(m, e, 16798889)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ab = W
		ao = bX
		ac = 3
		goto c
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cj = 4
	m.StepsLeft = b - 1
	ev = Fn7537(m, e, cj, 16798889, 3505)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		ab = W
		ao = cW
		ac = cj
		goto c
	}
	ck = ev
	goto bh
bi:
	iy = *(*float64)(unsafe.Add(a, uint32(ck+12)))
	Z = iy
	goto b
G:
	cm = base.F64_ne(z, z)
	if cm != 0 {
		a0 = cm
		bY = Y
		goto j
	}
	ap = base.F64_abs(z)
	cn = base.F64_eq(ap, math.Float64frombits(uint64(0x7ff0000000000000)))
	if cn != 0 {
		aw = cn
		g = z
		Q = ap
		goto e
	}
	co = base.F64_lt(z, float64(2.298874e+06))
	if co != 0 {
		a0 = co
		bY = ap
		goto j
	}
	cp = base.B2i32(base.F64_gt(z, float64(2.426355e+06)) == 0)
	if base.F64_gt(z, float64(2.426355e+06)) == 0 {
		aw = cp
		g = z
		Q = ap
		goto e
	}
	a0 = cp
	bY = ap
j:
	a1 = a0
	bZ = bY
	goto H
I:
	ad = 0
	eK = m.G1
	if eK == 2 {
		goto bn
	}
	af = 16899774
	X = ad
	cq = ad
	cr = ad
	a2 = ad
bo:
	eU = m.G1
	if eU == 2 {
		goto bp
	}
	as = ad
bq:
	e1 = m.G1
	if e1 == 0 {
		goto br
	}
	a3 = cq
	N = cr
bs:
	e5 = m.G1
	if e5 == 0 {
		goto bt
	}
	at = a3
bu:
	e6 = m.G1
	ct = 0
	if base.B2i32(e6 == ct)|base.B2i32(as == ct) != 0 {
		goto bv
	}
	au = at
bw:
	e9 = m.G1
	if e9 == 0 {
		goto bx
	}
	av = a2
by:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(as == 1) != 0 {
		goto bz
	}
	a4 = X
bA:
	fe = m.G1
	if fe == 0 {
		goto bB
	}
	a5 = af
	a6 = a4
	a7 = au
bC:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(as == 2) != 0 {
		goto bD
	}
k:
	fk = m.G1
	if fk == 0 {
		goto bE
	}
l:
	fu = m.G1
	if fu == 1 {
		j = a1
		k = F
		l = x
		u = z
		n = K
		o = H
		v = bZ
		p = A
		w = aa
		q = L
		r = G
		s = 2
		goto a
	}
	goto J
bn:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = eP
	X = eT
	cq = eQ
	cr = eR
	a2 = eS
	goto bo
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bc
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bb
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	goto l
bp:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	as = e0
	goto bq
br:
	e2 = m.G0
	cs = e2 - 16
	m.G0 = cs
	m.StepsLeft = b - 1
	e3 = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	a3 = base.B2i32(e4&-3 == 0)
	N = cs
	goto bs
bt:
	if a3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	at = N + 8
	goto bu
bv:
	m.StepsLeft = b - 1
	e7 = Fn11001(m, at)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		a8 = af
		a9 = X
		ba = at
		bb = a2
		bc = 0
		goto h
	}
	au = e7
	goto bw
bx:
	fa = *(*int32)(unsafe.Add(a, uint32(N)+8))
	av = fa
	goto by
bz:
	m.StepsLeft = b - 1
	fc = Fn4967(m, 0, au, av, af, X)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fd = m.G1
	if fd == cu {
		a8 = af
		a9 = X
		ba = au
		bb = av
		bc = cu
		goto h
	}
	a4 = fc
	goto bA
bB:
	ff = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a4
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = ff
	a6 = fg
	a7 = N + 12
	goto bC
bD:
	cv = 1
	m.StepsLeft = b - 1
	fi = Fn10856(m, a5, a6, cv, a7)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cv {
		a8 = a5
		a9 = a6
		ba = a7
		bb = av
		bc = 2
		goto h
	}
	goto k
bE:
	m.G0 = N + 16
	goto l
K:
	cX = z
	goto L
M:
	ax = aw
	goto N
O:
	bd = 0
	fy = m.G1
	if fy == 2 {
		goto bF
	}
	ay = ax
	cw = bd
	cx = bd
bG:
	fG = m.G1
	if fG == 2 {
		goto bH
	}
	cy = bd
bI:
	fN = m.G1
	if fN == 0 {
		goto bJ
	}
	bf = cw
	aA = cx
bK:
	fP = m.G1
	cz = 0
	if base.B2i32(fP == cz)|base.B2i32(cy == cz) != 0 {
		goto bL
	}
bM:
	fS = m.G1
	if fS == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		j = ax
		k = F
		l = x
		u = g
		n = K
		o = H
		v = Q
		p = A
		w = aa
		q = L
		r = G
		s = 3
		goto a
	}
	E = cZ
	goto P
bF:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	fE = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ay = fD
	cw = fF
	cx = fE
	goto bG
bO:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ay
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	cZ = 0
	goto m
bH:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cy = fM
	goto bI
bJ:
	fO = m.G0
	az = fO - 16
	m.G0 = az
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	bf = az + 8
	aA = az
	goto bK
bL:
	cA = 0
	m.StepsLeft = b - 1
	fQ = Fn12351(m, cA, 1000000000, bf)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bO
	}
	goto bM
bN:
	iB = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	cY = base.I64_div_u_s(iB, int64(1000000000))
	if ay != 0 {
		goto bP
	}
bQ:
	m.G0 = aA + 16
	cZ = cY
	goto m
bP:
	*(*int64)(unsafe.Add(a, uint32(ay))) = cY
	goto bQ
Q:
	aB = ax
	goto R
S:
	if aB != 0 {
		bw = aB
		bx = F
		by = x
		bz = K
		bA = H
		b0 = Q
		bB = A
		bC = L
		bD = G
		goto as
	}
	bh = c + 16
	b2 = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	if 18310926899920143615 <= uint64(b2-67908586878892801) {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[7])) = 61
	bj = 0
bT:
	f6 = base.B2i32(bj == 0)
	if bj == 0 {
		bG = f6
		bH = F
		bI = x
		bJ = K
		bK = H
		b1 = Q
		bL = A
		bM = L
		bN = G
		goto aw
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = f9<<1 + 3801
	aC = c + 76
	ai = c + 12
	I = f7
	y = f8
	goto T
bR:
	bi = 0
	m.StepsLeft = b - 1
	Fn12450(m, b2, bi, c+48, c+52, bi, c+56)
	a = m.M
	b = m.StepsLeft
	iC = int64(*(*int32)(unsafe.Add(a, uint32(bh)+36)))
	m.StepsLeft = b - 1
	f5 = Fn12449(m, b2+iC, bh)
	a = m.M
	b = m.StepsLeft
	if bi <= f5 {
		bj = bh
		goto bT
	}
	goto bS
U:
	m.StepsLeft = b - 1
	Fn433(m, ah, float64(-1), aC, ai)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = ah
		k = aC
		l = x
		u = g
		n = ai
		o = I
		v = Q
		p = A
		w = E
		q = y
		r = G
		s = 4
		goto a
	}
	goto V
W:
	iz = *(*float64)(unsafe.Add(a, _consts[8]))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = ge
	D = iz
	B = gd
	goto X
Y:
	bk = 0
	gg = m.G1
	if gg == 2 {
		goto bU
	}
	bl = x
	bm = 36
	aD = 17210948
	cB = bk
	cC = bk
bV:
	gr = m.G1
	if gr == 2 {
		goto bW
	}
	cD = bk
bX:
	gy = m.G1
	if gy == 0 {
		goto bY
	}
	bo = cB
	bp = cC
bZ:
	gD = m.G1
	cF = 0
	if base.B2i32(gD == cF)|base.B2i32(cD == cF) != 0 {
		goto b0
	}
	cG = aD
b1:
	gG = m.G1
	if gG == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gQ = m.G1
	if gQ == 1 {
		j = ah
		k = i
		l = x
		u = g
		n = ai
		o = I
		v = D
		p = A
		w = E
		q = y
		r = B
		s = 5
		goto a
	}
	d = cH
	goto Z
bU:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bl = gl
	bm = gm
	aD = gn
	cB = gq
	cC = gp
	goto bV
b3:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bo
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 20
	cH = 0
	goto n
bW:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cD = gx
	goto bX
bY:
	gz = m.G0
	bn = gz - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	cE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cE
	gA = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+12)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+328)))
	bo = gC
	bp = bn
	goto bZ
b0:
	m.StepsLeft = b - 1
	gE = Fn5533(m, bo, bl, bm, aD)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b3
	}
	cG = gE
	goto b1
b2:
	m.G0 = bp + 16
	cH = cG
	goto n
aa:
	bq = d + 20
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if gS&1 == 0 {
		goto b4
	}
	br = bq
b5:
	if i == 0 {
		T = i
		goto d
	}
	if i&3 != 0 {
		T = i
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(i)))
	if gU&31 != 15 {
		T = i
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if gV != 3 {
		T = i
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = gW
d:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = T
	O = T
	C = br
	P = bq
	J = base.B2i32(T == 0)
	goto ab
b4:
	gT = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = gT
	goto b5
ac:
	if J != 0 {
		goto f
	}
	if O&3 != 0 {
		goto f
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5526(m, d, O)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = d
		k = O
		l = C
		u = g
		n = P
		o = I
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 6
		goto a
	}
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(C))) = 4
	*(*float32)(unsafe.Add(a, uint32(C)+12)) = base.F32_demote_f64(D)
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = y<<22 + 4194304 | I<<17
	if d == 0 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	if d&3 != 0 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g1&31 != 12 {
		an = d
		aI = O
		aJ = C
		aK = P
		aL = I
		aP = D
		aM = J
		aN = y
		aO = B
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = cI & -2
	bs = cJ
	al = cI
	am = cJ
	goto ag
ah:
	aE = bs
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 17210948 {
		bv = aE
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if bt != 0 {
		aE = bt
		goto b6
	}
	bu = bt
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4999(m, am, 17210948)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		j = d
		k = bu
		l = al
		u = g
		n = P
		o = am
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	g7 = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = g7
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn438(m, aF, g)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		j = d
		k = bv
		l = al
		u = g
		n = aF
		o = am
		v = D
		p = J
		w = E
		q = y
		r = B
		s = 8
		goto a
	}
	goto aq
ar:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
at:
	hc = m.G1
	if hc == 2 {
		goto b7
	}
	aG = 16877973
b8:
	hj = m.G1
	if hj == 2 {
		goto b9
	}
	bE = 0
ca:
	hq = m.G1
	cK = 0
	if base.B2i32(hq == cK)|base.B2i32(bE == cK) != 0 {
		goto cb
	}
	bF = aG
cc:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(bE == 1) != 0 {
		goto cd
	}
ce:
	hv = m.G1
	if hv == 0 {
		goto cf
	}
cg:
	hG = m.G1
	if hG == 1 {
		j = bw
		k = bx
		l = by
		u = g
		n = bz
		o = bA
		v = b0
		p = bB
		w = E
		q = bC
		r = bD
		s = 9
		goto a
	}
	goto au
b7:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aG = hi
	goto b8
o:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = cN
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + cO
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cM
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + cO
	goto cg
b9:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bE = hp
	goto ca
cb:
	m.StepsLeft = b - 1
	hr = Fn5091(m, aG)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		cM = aG
		cN = 0
		goto o
	}
	bF = hr
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5130(m, bF)
	a = m.M
	b = m.StepsLeft
	cL = 1
	hu = m.G1
	if hu == cL {
		cM = bF
		cN = cL
		goto o
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	hJ = m.G1
	if hJ == 2 {
		goto ch
	}
	aH = 16877793
ci:
	hQ = m.G1
	if hQ == 2 {
		goto cj
	}
	bO = 0
ck:
	hX = m.G1
	cP = 0
	if base.B2i32(hX == cP)|base.B2i32(bO == cP) != 0 {
		goto cl
	}
	bP = aH
cm:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(bO == 1) != 0 {
		goto cn
	}
co:
	h2 = m.G1
	if h2 == 0 {
		goto cp
	}
cq:
	id = m.G1
	if id == 1 {
		j = bG
		k = bH
		l = bI
		u = g
		n = bJ
		o = bK
		v = b1
		p = bL
		w = E
		q = bM
		r = bN
		s = 10
		goto a
	}
	goto ay
ch:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	aH = hP
	goto ci
p:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = cS
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + cT
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = cR
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + cT
	goto cq
cj:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bO = hW
	goto ck
cl:
	m.StepsLeft = b - 1
	hY = Fn5091(m, aH)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		cR = aH
		cS = 0
		goto p
	}
	bP = hY
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn5130(m, bP)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	h1 = m.G1
	if h1 == cQ {
		cR = bP
		cS = cQ
		goto p
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn5000(m, an, 16872165)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		j = an
		k = aI
		l = aJ
		u = g
		n = aK
		o = aL
		v = aP
		p = aM
		w = E
		q = aN
		r = aO
		s = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b1 = Fn7322(m, G)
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
	b6 = Fn7322(m, C)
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
	cb = Fn7322(m, w)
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
	Fn5021(m, f, 16798889)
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
	dR = Fn4156(m, f)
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
	dS = Fn7560(m, f)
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
	Fn5021(m, f, 16798889)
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
	cL = Fn7537(m, f, a4, 16798889, 3505)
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
	c2 = Fn10737(m, d, 60, a6, aj)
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
	aG = 20086320
bc:
	dU = *(*float64)(unsafe.Add(a, uint32(aG)))
	ak = aG
	S = z
	P = dU
	goto e
bb:
	aG = 20086312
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
	c8 = Fn486(m, h, x, y, E, q, bf, c+40, c+60, c+32)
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
	Fn437(m, am, an, ao)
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
	di = Fn10737(m, e, ap, bo, c)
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
	Fn433(m, d, ac, T, U)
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
	Fn433(m, d, ad, ax, ay)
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
	bv = Fn486(m, dv, au, av, aw, ad, c+44, c+40, c+36, c+32)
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
	Fn446(m, K, az, aJ)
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
func Fn982(m *base.Module, l0 int32, l1 int32) {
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
	cm = Fn12537(m, B, a4, g, ad)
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
	ct = Fn9433(m, N, O, L)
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
	Fn971(m, c, R, S)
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
	cJ = Fn12537(m, F, bo, k, ao)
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
	cP = Fn9433(m, U, V, T)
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
	Fn971(m, c, as, at)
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
	Fn4959(m, au, 16829898, 0)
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
	Fn4959(m, aX, 16829898, 0)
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
func Fn1790(m *base.Module, l0 int32) int32 {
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
	if bL == 19315888 {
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
	Fn4999(m, aa, 19315888)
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
	Fn5000(m, w, 16879990)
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
	fH = *(*int32)(unsafe.Add(a, _consts[15]))
	aR = fH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4959(m, aR, 16849090, 0)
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
	fM = *(*int32)(unsafe.Add(a, _consts[16]))
	bO = fM
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4959(m, bO, 16802718, 0)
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
	Fn1824(m, c, 2)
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
	Fn1834(m, c, dh)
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
	gD = Fn4480(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = gD
	b5 = gC
	goto bd
be:
	m.StepsLeft = b - 1
	gF = Fn9419(m, b5, a7, b2, b4)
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
	g0 = Fn10362(m, ae, P, bb, Q, R, 393216)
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
	hk = Fn10374(m, bd)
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
	Fn5130(m, be)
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
	hD = Fn1836(m, c, bf, 2)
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
	iX = *(*int32)(unsafe.Add(a, uint32((iW^bp)&255<<2)+uint32(_consts[17])))
	cj = iX ^ int32(uint32(bp)>>8)
	if L == 1 {
		N = cj
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ez = 2
	iZ = *(*int32)(unsafe.Add(a, uint32((iY^cj)&255<<(uint(ez)%32))+uint32(_consts[17])))
	ck = iZ ^ int32(uint32(cj)>>8)
	if L == ez {
		N = ck
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	i1 = *(*int32)(unsafe.Add(a, uint32((i0^ck)&255<<2)+uint32(_consts[17])))
	cl = i1 ^ int32(uint32(ck)>>8)
	if L == 3 {
		N = cl
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	i3 = *(*int32)(unsafe.Add(a, uint32((i2^cl)&255<<2)+uint32(_consts[17])))
	cm = i3 ^ int32(uint32(cl)>>8)
	if L == 4 {
		N = cm
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	i5 = *(*int32)(unsafe.Add(a, uint32((i4^cm)&255<<2)+uint32(_consts[17])))
	cn = i5 ^ int32(uint32(cm)>>8)
	if L == 5 {
		N = cn
		goto b
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	i7 = *(*int32)(unsafe.Add(a, uint32((i6^cn)&255<<2)+uint32(_consts[17])))
	co = i7 ^ int32(uint32(cn)>>8)
	if L == 6 {
		N = co
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	i9 = *(*int32)(unsafe.Add(a, uint32((i8^co)&255<<2)+uint32(_consts[17])))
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
	hK = *(*int32)(unsafe.Add(a, uint32((hJ^bi)&255<<2)+uint32(_consts[17])))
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
	hM = *(*int32)(unsafe.Add(a, uint32((hL^ca)&255<<(uint(cb)%32))+uint32(_consts[17])))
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
	hO = *(*int32)(unsafe.Add(a, uint32((hN^cc)&255<<2)+uint32(_consts[17])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32((hP^cd)&255<<2)+uint32(_consts[17])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(av)%32))&g)+uint32(_consts[18])))
	aw = 14
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	ax = 6
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	ay = 255
	az = 2
	hV = *(*int32)(unsafe.Add(a, uint32(bj&ay<<(uint(az)%32))+uint32(_consts[21])))
	dS = hS ^ (hT ^ (hU ^ hV))
	hW = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bk = hW ^ dQ
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(av)%32))&g)+uint32(_consts[18])))
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	hZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bk&ay<<(uint(az)%32))+uint32(_consts[21])))
	dT = hX ^ (hY ^ (hZ ^ h0))
	h1 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bl = h1 ^ dP
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(av)%32))&g)+uint32(_consts[18])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	h4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bl&ay<<(uint(az)%32))+uint32(_consts[21])))
	dU = h2 ^ (h3 ^ (h4 ^ h5))
	h6 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bm = h6 ^ dN
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(av)%32))&g)+uint32(_consts[18])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	ia = *(*int32)(unsafe.Add(a, uint32(bm&ay<<(uint(az)%32))+uint32(_consts[21])))
	dV = h7 ^ (h8 ^ (h9 ^ ia))
	ib = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bn = ib ^ dO
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(av)%32))&g)+uint32(_consts[18])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aw)%32))&g)+uint32(_consts[19])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(ax)%32))&g)+uint32(_consts[20])))
	ig = *(*int32)(unsafe.Add(a, uint32(bn&ay<<(uint(az)%32))+uint32(_consts[21])))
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
	im = *(*int32)(unsafe.Add(a, uint32(d4&e<<(uint(f)%32))+uint32(_consts[17])))
	d5 = int32(uint32(d4)>>(uint(d)%32)) ^ im
	in = *(*int32)(unsafe.Add(a, uint32(d5&e<<(uint(f)%32))+uint32(_consts[17])))
	d6 = int32(uint32(d5)>>(uint(d)%32)) ^ in
	io = *(*int32)(unsafe.Add(a, uint32(d6&e<<(uint(f)%32))+uint32(_consts[17])))
	d7 = int32(uint32(d6)>>(uint(d)%32)) ^ io
	ip = *(*int32)(unsafe.Add(a, uint32(d7&e<<(uint(f)%32))+uint32(_consts[17])))
	d8 = ik ^ (ip ^ d1) ^ int32(uint32(d7)>>(uint(d)%32))
	iq = *(*int32)(unsafe.Add(a, uint32(d8&e<<(uint(f)%32))+uint32(_consts[17])))
	d9 = int32(uint32(d8)>>(uint(d)%32)) ^ iq
	ir = *(*int32)(unsafe.Add(a, uint32(d9&e<<(uint(f)%32))+uint32(_consts[17])))
	ea = int32(uint32(d9)>>(uint(d)%32)) ^ ir
	is = *(*int32)(unsafe.Add(a, uint32(ea&e<<(uint(f)%32))+uint32(_consts[17])))
	eb = int32(uint32(ea)>>(uint(d)%32)) ^ is
	it = *(*int32)(unsafe.Add(a, uint32(eb&e<<(uint(f)%32))+uint32(_consts[17])))
	ec = ij ^ (it ^ d0) ^ int32(uint32(eb)>>(uint(d)%32))
	iu = *(*int32)(unsafe.Add(a, uint32(ec&e<<(uint(f)%32))+uint32(_consts[17])))
	ed = int32(uint32(ec)>>(uint(d)%32)) ^ iu
	iv = *(*int32)(unsafe.Add(a, uint32(ed&e<<(uint(f)%32))+uint32(_consts[17])))
	ee = int32(uint32(ed)>>(uint(d)%32)) ^ iv
	iw = *(*int32)(unsafe.Add(a, uint32(ee&e<<(uint(f)%32))+uint32(_consts[17])))
	ef = int32(uint32(ee)>>(uint(d)%32)) ^ iw
	ix = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[17])))
	eg = ii ^ (ix ^ d2) ^ int32(uint32(ef)>>(uint(d)%32))
	iy = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[17])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ iy
	iz = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[17])))
	ei = int32(uint32(eh)>>(uint(d)%32)) ^ iz
	iA = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[17])))
	ej = int32(uint32(ei)>>(uint(d)%32)) ^ iA
	iB = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[17])))
	ek = ih ^ (iB ^ d3) ^ int32(uint32(ej)>>(uint(d)%32))
	iC = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[17])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ iC
	iD = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[17])))
	em = int32(uint32(el)>>(uint(d)%32)) ^ iD
	iE = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[17])))
	en = int32(uint32(em)>>(uint(d)%32)) ^ iE
	iF = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[17])))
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
	iH = *(*int32)(unsafe.Add(a, uint32((iG^ch)&J<<(uint(E)%32))+uint32(_consts[17])))
	z = 8
	ep = iH ^ int32(uint32(ch)>>(uint(z)%32))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^ep)&J<<(uint(E)%32))+uint32(_consts[17])))
	eq = int32(uint32(ep)>>(uint(z)%32)) ^ iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y+E))))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^eq)&J<<(uint(E)%32))+uint32(_consts[17])))
	er = int32(uint32(eq)>>(uint(z)%32)) ^ iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^er)&J<<(uint(E)%32))+uint32(_consts[17])))
	es = int32(uint32(er)>>(uint(z)%32)) ^ iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	iP = *(*int32)(unsafe.Add(a, uint32((iO^es)&J<<(uint(E)%32))+uint32(_consts[17])))
	et = int32(uint32(es)>>(uint(z)%32)) ^ iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	iR = *(*int32)(unsafe.Add(a, uint32((iQ^et)&J<<(uint(E)%32))+uint32(_consts[17])))
	eu = int32(uint32(et)>>(uint(z)%32)) ^ iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	iT = *(*int32)(unsafe.Add(a, uint32((iS^eu)&J<<(uint(E)%32))+uint32(_consts[17])))
	ev = int32(uint32(eu)>>(uint(z)%32)) ^ iT
	ew = 7
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(y+ew))))
	iV = *(*int32)(unsafe.Add(a, uint32((iU^ev)&J<<(uint(E)%32))+uint32(_consts[17])))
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
	jc = Fn9391(m, x, bq)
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
	jm = Fn4527(m, aF, br, aE)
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
	jp = Fn1835(m, A, bs, 2)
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
	jP = Fn4517(m, F, bv)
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
	eL = Fn4481(m, aJ)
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
	jV = Fn10376(m, aK, F, 131072)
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
	j0 = Fn4517(m, aL, by)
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
	j8 = Fn9424(m, bz, aJ, cC, cB, bA)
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
func Fn2161(m *base.Module, l0 int32, l1 int32) {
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
	Fn2164(m, b, q)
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
	Fn2165(m, b, e)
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
	aV = *(*int32)(unsafe.Add(a, _consts[22]))
	u = base.B2i32(aV == 0)
	goto y
z:
	if u != 0 {
		ab = u
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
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
	a2 = 20090600
	a3 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = a3 - L
	a4 = 20090636
	a5 = *(*int32)(unsafe.Add(a, _consts[25]))
	Z = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = Z
	aa = Z
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn2165(m, b, f)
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
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	A = base.B2i32(bk == 0)
	goto T
U:
	if A != 0 {
		aj = A
		goto aa
	}
	bm = *(*int32)(unsafe.Add(a, _consts[23]))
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
	br = 20090600
	bs = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bs - O
	bt = 20090636
	bu = *(*int32)(unsafe.Add(a, _consts[25]))
	ah = bu - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = ah
	ai = ah
	goto Z
ab:
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn2166(m, b, D)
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
	Fn2167(m, b, E)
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
	Fn2165(m, b, d)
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
	bT = *(*int32)(unsafe.Add(a, _consts[22]))
	F = base.B2i32(bT == 0)
	goto ax
ay:
	if F != 0 {
		ap = F
		goto aE
	}
	bV = *(*int32)(unsafe.Add(a, _consts[23]))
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
	b0 = 20090600
	b1 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = b1 - P
	b2 = 20090636
	b3 = *(*int32)(unsafe.Add(a, _consts[25]))
	an = b3 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = an
	ao = an
	goto aD
aF:
	b5 = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn2247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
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
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[27]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[27]))))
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[28]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v+J))))
	if S == aj {
		goto av
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[27]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))))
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
	bP = Fn2195(m, 16922899, u)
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
	bT = Fn2221(m, c, f, -1, 128, aX, U, aX)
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
	bW = *(*int32)(unsafe.Add(a, _consts[22]))
	V = base.B2i32(bW == 0)
	goto C
D:
	if V != 0 {
		a1 = V
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, _consts[23]))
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
	b3 = 20090600
	b4 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = b4 - as
	b5 = 20090636
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	aZ = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aZ
	a0 = aZ
	goto I
K:
	b8 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cg = Fn2222(m, C)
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
	cl = Fn2228(m, C)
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
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[27]))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[27]))))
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
	if cv != 19320104 {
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
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[28]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Z+d))))
	if ay == bb {
		goto aH
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[27]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[27]))))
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
	cz = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = base.B2i32(cz == 0)
	goto Z
aa:
	if ac != 0 {
		bi = ac
		bj = w
		goto ag
	}
	cB = *(*int32)(unsafe.Add(a, _consts[23]))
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
	cG = 20090600
	cH = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cH - aE
	cI = 20090636
	cJ = *(*int32)(unsafe.Add(a, _consts[25]))
	bg = cJ - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bg
	bh = bg
	goto af
ah:
	cL = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bl = *(*int64)(unsafe.Add(a, _consts[29]))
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
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bF = *(*int32)(unsafe.Add(a, _consts[30]))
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
	dY = Fn2278(m, c, ag, ah, ci)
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
	Fn2227(m, n)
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
	Fn2279(m, al)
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
	ec = Fn2280(m, c)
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
	eg = Fn2281(m, c, l)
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
	ek = Fn2282(m, c, 0)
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
	eA = Fn2283(m, c, aq)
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
	Fn2279(m, as)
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
	eL = Fn2284(m, c, au)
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
	eQ = Fn2269(m, c, l)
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
func Fn2662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = Fn2397(m, d, aa, bX)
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
	aW = 20090996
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
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[27]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[27]))))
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
	at = 16817617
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
	cp = Fn2252(m, as, at, t)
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
	cG = Fn2401(m, c, s, g, S, G)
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
	cQ = Fn2190(m, c, l)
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
	cY = Fn2191(m, c, h, l)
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
func Fn2731(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76294
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16838833
	Y = b + 16
	Z = 11
	goto q
r:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, Y)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76303
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16838833
	ad = b + 32
	ae = 11
	goto B
C:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, ad)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 76311
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16838833
	aj = b - -64
	ak = 11
	goto J
K:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, aj)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 76315
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16838833
	al = b + 48
	am = 11
	goto O
P:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, al)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 76327
	*(*int32)(unsafe.Add(a, uint32(b))) = 16838833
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
	Fn2159(m, 11, 16913728, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 76289
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16838833
	aJ = b + 80
	aK = 11
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn2159(m, 11, 16913728, aJ)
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
func Fn2863(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bf = Fn2854(m, b, t)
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[31]))))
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
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[31]))))
	if bn == 0 {
		d = h
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[31]))))
	if bp == 0 {
		goto ah
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[31]))))
	if br == 0 {
		goto ai
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[31]))))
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
	bF = Fn2854(m, b, z)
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
	bS = Fn2854(m, b, B)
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
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(aB)%32)))+uint32(_consts[32]))))
		*(*uint8)(unsafe.Add(a, uint32(cb+cc+aB))) = uint8(cd)
		ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aC = ce + cf + 5
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[32]))))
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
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
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = Fn2190(m, p, 56)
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
	bW = Fn3091(m, n, i, as, t)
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
	Fn2754(m, p, i)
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
	b8 = Fn2190(m, p, J)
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
	cc = int32(*(*int8)(unsafe.Add(a, uint32(av)+uint32(_consts[34]))))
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
	ci = Fn2190(m, p, T)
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
	cl = int32(*(*int8)(unsafe.Add(a, uint32(az)+uint32(_consts[34]))))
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
	cs = Fn2190(m, p, aJ)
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
	cv = int32(*(*int8)(unsafe.Add(a, uint32(aH)+uint32(_consts[34]))))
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
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aS = 16977574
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
	Fn2179(m, aR, aS, ag)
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
	aX = 16941235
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
	Fn2179(m, aW, aX, am)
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
	a2 = 16941240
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
	Fn2179(m, a1, a2, aq)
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
		a6 = 16941697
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
	a6 = 16895546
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
	ba = 16989347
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
	fr = Fn2184(m, B, bw)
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
	fK = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(bc)+4)) = uint8(fK)
	ce = *(*int32)(unsafe.Add(a, _consts[36]))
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
	bf = 16941235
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
	Fn2179(m, be, bf, ay)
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
	bj = 16977507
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
	gF = Fn2184(m, C, bx)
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
	hn = Fn2190(m, ac, aP)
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
	hr = Fn2174(m, aP)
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
	Fn2186(m, d)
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
	hV = Fn2968(m, ae, 192, bv, bu, 0, bt, -7)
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
func Fn3621(m *base.Module, l0 int32, l1 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bQ = Fn2170(m)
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
	bV = Fn2174(m, O)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	cb = Fn2170(m)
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
	cg = Fn2174(m, af)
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
	cl = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = base.B2i32(cl == bd)
	goto Z
aa:
	if ab != 0 {
		bg = ab
		ax = K
		goto ag
	}
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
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
	cs = 20090600
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ct - aw
	cu = 20090636
	cv = *(*int32)(unsafe.Add(a, _consts[25]))
	be = cv - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = be
	bf = be
	goto af
ah:
	cx = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn3662(m *base.Module, l0 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	L = base.B2i32(b2 == 0)
	goto r
s:
	if L != 0 {
		aU = L
		an = A
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[23]))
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
	b9 = 20090600
	ca = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ca - am
	cb = 20090636
	cc = *(*int32)(unsafe.Add(a, _consts[25]))
	aS = cc - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aS
	aT = aS
	goto x
z:
	ce = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cl = *(*int32)(unsafe.Add(a, _consts[22]))
	U = base.B2i32(cl == 0)
	goto K
L:
	if U != 0 {
		a6 = U
		ap = R
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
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
	cs = 20090600
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ct - ao
	cu = 20090636
	cv = *(*int32)(unsafe.Add(a, _consts[25]))
	a4 = cv - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = a4
	a5 = a4
	goto Q
S:
	cx = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cI = *(*int32)(unsafe.Add(a, _consts[22]))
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
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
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
	cQ = 20090600
	cR = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cR - av
	cS = 20090636
	cT = *(*int32)(unsafe.Add(a, _consts[25]))
	bm = cT - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bm
	bn = bm
	goto aI
aK:
	cV = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn3666(m, c, 1, 17014558, 0)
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
	Fn3623(m, c, e)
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
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	cv = Fn3802(m, E, aV, k, g, D)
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
	cM = Fn3802(m, E, ao, k, j, y)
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
func Fn3915(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9432(m, b)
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
	Fn3880(m, b)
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
	Fn3905(m, b, L)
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
	cp = Fn3913(m, b)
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
	Fn5100(m, F)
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
	Fn4959(m, aA, 16960390, aB)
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
	Fn4959(m, aE, 16960390, aF)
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
func Fn3946(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3946(m, c, i, Z)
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
	Fn3946(m, c, e, a5)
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
	Fn4959(m, bO, 16960390, bP)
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
	Fn4959(m, bS, 16960390, bT)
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
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cp = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cr = Fn3887(m, af, Z)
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
	cy = Fn8471(m, t, ah, S, aS, aV)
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
	cJ = Fn3908(m, c, v)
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
	Fn3891(m, c, T, v, U, am)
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
	Fn3904(m, c, ad, 2)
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
	cV = Fn7322(m, ao)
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
	c5 = Fn3907(m, c, au)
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
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, fc, fd, fe, ff, fg, e, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, H, v, ar int32
	var d, as, n, at, w, au, cP, cQ, bg, cR, bh, Z, bi, aa, ab, ac int32
	var ad, ae, af, fD, fE, fF, fG, fH, fI, fJ, x, fK, fL, av, cS, aw int32
	var bj, ax, ag, bk, o, fM, ay, ah, az, bl, cT, aA, aB, aC, aD, aE int32
	var fN, cU, aF, aG, fO, cV, ai, fP, fQ, fR, fS, fT, y, fU, fV, fW int32
	var fX, fY, fZ, f0, bm, aj, bn, cW, cX, aH, aI, f1, f2, f3, f4, f5 int32
	var f6, f7, aJ, f8, f9, cY, aK, aL, ga, gb, aM, gc, cZ, c0, gd, ge int32
	var ak, gf, c1, aN, gg, c2, gh, c3, gi, z, gj, c4, gk, c5, bo, bp int32
	var gl, gm, gn, bq, gp, br, bs, bt, bu, bv, gq, gr, gs, gt, gu, gv int32
	var A, gw, gx, gy, c6, gz, c7, c8, c9, gA, da, j, p, aO, aP, aQ int32
	var aR, gB, aS, gC, db, dc, r, B, C, D, dd, l, de, df, bw, dg int32
	var bx, by, gD, dh, bz, di, dj, aT, c, k, bA, gE, dk, dl, dm, dn int32
	var do, al, h, E, I, am, gF, dp, gG, gH, bB, bC, F, aU, aV, aW int32
	var dq, bD, bE, bF, dr, bG, ds, bH, bI, bJ, dt, du, dv, dw, s, bK int32
	var dx, dy, bL, bM, gI, dz, dA, bN, dB, bO, dC, bP, aX, aY, gJ, bQ int32
	var gK, dD, gL, dE, gM, dF, dG, aZ, dH, a0, a1, an, ao, ap, gN, dI int32
	var dJ, a2, i, gO, gP, gQ, bR, q, bS, t, G, a3, a4, a5, dK, bT int32
	var bU, bV, dL, bW, dM, bX, bY, bZ, dN, dO, aq, dP, dQ, u, b0, dR int32
	var dS, b1, b2, gR, dT, dU, b3, dV, b4, dW, b5, a6, a7, gS, b6, gT int32
	var dX, gU, dY, gV, dZ, d0, a8, d1, d2, b7, b8, b9, ca, gW, a9, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, gX, ei int32
	var ej, ek, gY, cb, gZ, cc, el, g0, em, g1, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, g2, en, g3, g4, g5, g6, g7, eo int32
	var g8, g9, cr, ep, ha, hb, hc, hd, he, hf, hg, eq, hh, hi, ba, hj int32
	var cs, ct, hk, er, hl, hm, hn, ho, hp, hq, hr, hs, es, ht, hu, hv int32
	var hw, hx, cu, bb, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var hy, hz, hA, hB, hC, hD, hE, et, hF, hG, cH, bc, hH, hI, hJ, hK int32
	var hL, hM, hN, eu, hO, hP, ev, hQ, ew, hR, hS, hT, hU, hV, hW, hX int32
	var hY, ex, hZ, h0, h1, h2, h3, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, h4, eM, h5, h6, h7, h8, h9, eN, ia, ib, cI int32
	var eO, ic, id, ie, ig, ih, ii, ij, eP, ik, il, bd, im, cJ, cK, in int32
	var eQ, io, ip, iq, ir, is, it, iu, iv, eR, iw, ix, iy, iz, iA, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, iB, iC int32
	var iD, iE, iF, iG, f, iH, iI, iJ int32
	var cL, eS, iK, iL, eT, iM, iN, eU, eV, cM, eW, iO, iP, eX, be, eY int64
	var iQ, eZ, e0, e1, cN, e2, iR, iS, e3, iT, iU, e4, e5, cO, e6, iV int64
	var iW, e7, bf, e8, iX, e9, fa, fb int64
	g = 0
	fc = m.G1
	if fc == 2 {
		goto p
	}
	H = l0
	v = l1
	ar = l2
	d = l3
	as = l4
	n = l5
	at = l6
	w = l7
	au = l8
	cP = g
	cQ = g
	bg = g
	cR = g
	bh = g
	Z = g
	bi = g
	aa = g
	ab = g
	ac = g
	ad = g
	ae = g
	af = g
q:
	fD = m.G1
	if fD == 2 {
		goto r
	}
	x = g
s:
	fK = m.G1
	if fK == 0 {
		goto t
	}
	ax = cP
	ag = cQ
	bk = bg
	o = cR
u:
	fM = m.G1
	if fM == 0 {
		goto v
	}
	aA = at
	aB = ax
	aC = bk
	aD = bh
	aE = bi
w:
	fN = m.G1
	if fN == 0 {
		goto x
	}
	aF = aA
	aG = w
y:
	fO = m.G1
	cV = 0
	if base.B2i32(fO == cV)|base.B2i32(x == cV) != 0 {
		goto z
	}
	c7 = aF
A:
	c8 = c7
	c9 = aG
B:
	gA = m.G1
	if gA != 0 {
		goto C
	}
	da = d
D:
	j = c8
	p = da
	aO = aB
	aP = aC
	aQ = aD
	aR = aE
g:
	gB = m.G1
	if gB != 0 {
		goto E
	}
	aS = base.B2i32(n == 0)
F:
	gC = m.G1
	if gC == 0 {
		goto G
	}
	dc = aS
	r = aa
	B = ac
	C = ad
	D = ae
H:
	dd = aO
	l = dc
	de = aP
	df = aQ
	bw = Z
	dg = aR
	bx = ab
	by = af
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto J
	}
	aT = dd
	c = de
	k = df
	bA = dg
K:
	gE = m.G1
	if gE == 0 {
		goto L
	}
	al = aT
	h = bw
	E = bA
	I = bx
	am = by
M:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(x == 1) != 0 {
		goto N
	}
O:
	gH = m.G1
	if gH == 0 {
		goto P
	}
	a0 = al
	a1 = h
	an = E
	ao = I
	ap = am
Q:
	gN = m.G1
	if gN == 0 {
		goto R
	}
	a2 = a0
	i = a1
S:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(x == 2) != 0 {
		goto T
	}
U:
	gQ = m.G1
	if gQ == 0 {
		goto V
	}
W:
	d2 = a2
	b7 = i
	b8 = an
	b9 = ao
	ca = ap
X:
	gW = m.G1
	if gW == 0 {
		goto Y
	}
	d4 = d2
	d5 = l
Z:
	d6 = d4
	d7 = d5
	d8 = c
	d9 = k
	ea = b7
	eb = b8
	ec = r
	ed = b9
	ee = B
	ef = C
	eg = D
	eh = ca
aa:
	gX = m.G1
	if gX == 0 {
		goto ab
	}
	cd = j
	ce = p
	cf = d6
	cg = d7
	ch = d8
	ci = d9
	cj = ea
	ck = eb
	cl = ec
	cm = ed
	cn = ee
	co = ef
	cp = eg
	cq = eh
ac:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
ae:
	hx = m.G1
	if hx == 0 {
		goto af
	}
	cu = cd
	bb = ce
	cv = cf
	cw = cg
	cx = ch
	cy = ci
	cz = cj
	cA = ck
	cB = cl
	cC = cm
	cD = cn
	cE = co
	cF = cp
	cG = cq
ag:
	hy = m.G1
	if hy == 0 {
		goto ah
	}
ai:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(x == 4) != 0 {
		goto aj
	}
ak:
	h3 = m.G1
	if h3 == 0 {
		goto al
	}
	ey = cu
	ez = bb
	eA = cv
	eB = cw
	eC = cx
	eD = cy
	eE = cz
	eF = cA
	eG = cB
	eH = cC
	eI = cD
	eJ = cE
	eK = cF
	eL = cG
am:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(x == 5) != 0 {
		goto an
	}
ao:
	iA = m.G1
	if iA == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
p:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 88
	fg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+80))
	fB = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = fh
	v = fC
	ar = fi
	d = fj
	as = fk
	n = fl
	at = fm
	w = fn
	au = fo
	cP = fp
	cQ = fq
	bg = fr
	cR = fs
	bh = ft
	Z = fu
	bi = fv
	aa = fw
	ab = fx
	ac = fy
	ad = fz
	ae = fA
	af = fB
	goto q
a:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = Y
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = X
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 88
	m.StepsLeft = b
	return
r:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	x = fJ
	goto s
t:
	fL = m.G0
	av = fL - 16
	m.G0 = av
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cS
	if d == cS {
		bj = bg
		goto h
	}
	aw = d << 2
	if aw == 0 {
		bj = aw
		goto h
	}
	base.MemoryFill(m, H, int32(0), aw)
	bj = aw
h:
	ax = base.B2i32(uint32(d) <= uint32(w))
	ag = av
	bk = bj
	o = av
	goto u
v:
	if ax != 0 {
		j = at
		p = w
		aO = ax
		aP = bk
		aQ = bh
		aR = bi
		goto g
	}
	ay = d<<1 + n
	ah = base.I32_rem_u_s(n, d)
	az = d - ah
	if uint32(ah) < uint32(az) {
		goto aq
	}
	bl = ah
ar:
	cT = base.B2i32(uint32(ay+bl) <= uint32(v))
	if uint32(ay+bl) <= uint32(v) {
		j = at
		p = w
		aO = cT
		aP = ah
		aQ = az
		aR = ay
		goto g
	}
	aA = base.B2i32(255 < uint32(d))
	aB = cT
	aC = ah
	aD = az
	aE = ay
	goto w
aq:
	bl = az
	goto ar
x:
	if aA == 0 {
		goto as
	}
	if 1073741824 <= uint32(d) {
		cd = aA
		ce = w
		cf = aB
		cg = ag
		ch = aC
		ci = aD
		cj = Z
		ck = aE
		cl = aa
		cm = ab
		cn = ac
		co = ad
		cp = ae
		cq = af
		goto ac
	}
	aF = d << 2
	aG = o + 12
	goto y
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cU = ag - (d<<2+15)&-16
	m.G0 = cU
	c8 = cU
	c9 = w
	goto B
z:
	ai = 0
	fP = m.G1
	if fP == 2 {
		goto at
	}
	bm = aG
	aj = aF
	bn = 1
	cW = ai
	cX = ai
	aH = ai
	aI = ai
au:
	f1 = m.G1
	if f1 == 2 {
		goto av
	}
	aJ = ai
aw:
	f8 = m.G1
	if f8 == 0 {
		goto ax
	}
	aK = cW
	aL = cX
ay:
	ga = m.G1
	if ga == 0 {
		goto az
	}
	aM = bm
aA:
	gc = m.G1
	cZ = 0
	if base.B2i32(gc == cZ)|base.B2i32(aJ == cZ) != 0 {
		goto aB
	}
aC:
	ge = m.G1
	if ge == 0 {
		goto aD
	}
	ak = aM
aE:
	gf = m.G1
	if gf == 0 {
		goto aF
	}
	aN = aK
aG:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(aJ == 1) != 0 {
		goto aH
	}
	z = aN
aI:
	gj = m.G1
	if gj == 0 {
		goto aJ
	}
	bo = aH
	bp = aI
aK:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(aJ == 2) != 0 {
		goto aL
	}
	bq = ak
aM:
	gp = m.G1
	if gp == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gz = m.G1
	if gz == 1 {
		J = aF
		K = aG
		L = aB
		N = ag
		O = aC
		P = aD
		Q = Z
		R = aE
		S = aa
		T = ab
		U = ac
		V = ad
		W = ae
		X = af
		Y = 0
		goto a
	}
	c7 = c6
	goto A
at:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 28
	fT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(y)))
	fV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	f0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = fU
	aj = f0
	bn = fV
	cW = fW
	cX = fX
	aH = fY
	aI = fZ
	goto au
d:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bv
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bu
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 28
	c6 = 0
	goto i
av:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aJ = f7
	goto aw
ax:
	f9 = m.G0
	cY = f9 - 16
	m.G0 = cY
	aK = base.B2i32(0 <= aj)
	aL = cY
	goto ay
az:
	if aK != 0 {
		ak = bm
		goto aE
	}
	gb = *(*int32)(unsafe.Add(a, _consts[4]))
	aM = gb
	goto aA
aB:
	c0 = 0
	m.StepsLeft = b - 1
	Fn4959(m, aM, 16967202, c0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		br = aM
		bs = aK
		bt = aH
		bu = aI
		bv = c0
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	c1 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c1
	aN = c1
	goto aG
aH:
	c2 = 0
	m.StepsLeft = b - 1
	gh = Fn5518(m, aN, c2, 32794, 1610612736, c2, 16)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gi = m.G1
	if gi == c3 {
		br = ak
		bs = aN
		bt = aH
		bu = aI
		bv = c3
		goto d
	}
	z = gh
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5528(m, z)
	a = m.M
	b = m.StepsLeft
	c4 = z + 12
	gk = 0
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(gk)
	c5 = z + 4
	*(*int64)(unsafe.Add(a, uint32(c5))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	bo = c4
	bp = c5
	goto aK
aL:
	m.StepsLeft = b - 1
	gm = Fn5695(m, aj)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		br = ak
		bs = z
		bt = bo
		bu = bp
		bv = 2
		goto d
	}
	bq = gm
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bn)
	m.G0 = aL + 16
	c6 = bq
	goto i
C:
	da = c9
	goto D
E:
	aS = ag
	goto F
G:
	if aS != 0 {
		d6 = aO
		d7 = aS
		d8 = aP
		d9 = aQ
		ea = Z
		eb = aR
		ec = aa
		ed = ab
		ee = ac
		ef = ad
		eg = ae
		eh = af
		goto aa
	}
	db = d << 2
	dc = 0
	r = db
	B = p - d
	C = db + j
	D = base.B2i32(uint32(d) < 1073741824)
	goto H
J:
	dh = n - l
	if uint32(d) < uint32(dh) {
		goto aO
	}
	bz = dh
aP:
	di = bz + d
	dj = di << 1
	aT = base.B2i32(uint32(v-l) < uint32(dj))
	c = di
	k = bz
	bA = dj
	goto K
aO:
	bz = d
	goto aP
L:
	if aT != 0 {
		a0 = aT
		a1 = bw
		an = bA
		ao = bx
		ap = by
		goto Q
	}
	dk = 2
	dl = k << (uint(dk) % 32)
	dm = l << (uint(dk) % 32)
	dn = dm + H
	do = r + dn
	al = as + dm
	h = dn
	E = dl + do
	I = dl
	am = do
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, E, c, ar, d, al, k, j, p)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gG = m.G1
	if gG == dp {
		J = j
		K = p
		L = al
		N = l
		O = c
		P = k
		Q = h
		R = E
		S = r
		T = I
		U = B
		V = C
		W = D
		X = am
		Y = dp
		goto a
	}
	goto O
P:
	if k == 0 {
		goto j
	}
	if I == 0 {
		goto j
	}
	base.MemoryFill(m, am, int32(0), I)
j:
	bB = 0
	if uint32(c) <= uint32(c) {
		goto aQ
	}
	bC = E
	F = h
aR:
	cL = base.I64_extend_i32_u(bB)
	if c == 0 {
		be = cL
		goto k
	}
	if c != 1 {
		goto aS
	}
	eW = cL
	dr = bB
aT:
	bG = dr << 2
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(bG+F))))
	iP = int64(*(*uint32)(unsafe.Add(a, uint32(bC+bG))))
	eX = iO + (eW + iP)
	*(*uint32)(unsafe.Add(a, uint32(h+bG))) = uint32(eX)
	be = int64(uint64(eX) >> 32)
k:
	if uint32(c) < uint32(c) {
		goto aU
	}
	e1 = be
aV:
	if uint32(c) < uint32(c) {
		goto aW
	}
b:
	d2 = al
	b7 = h
	b8 = E
	b9 = I
	ca = am
	goto X
aQ:
	bC = h
	F = E
	goto aR
aS:
	aU = bC
	aV = h
	aW = F
	eS = cL
	dq = bB
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	iL = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	eT = iK + (eS + iL)
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(eT)
	bD = 4
	iM = int64(*(*uint32)(unsafe.Add(a, uint32(aW+bD))))
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(aU+bD))))
	eU = 32
	eV = iM + (iN + int64(uint64(eT)>>(uint(eU)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+bD))) = uint32(eV)
	cM = int64(uint64(eV) >> (uint(eU) % 64))
	bE = 8
	bF = dq + 2
	if c&-2 != bF {
		aU = aU + bE
		aV = aV + bE
		aW = aW + bE
		eS = cM
		dq = bF
		goto aX
	}
	if c&1 == 0 {
		be = cM
		goto k
	}
	eW = cM
	dr = bF
	goto aT
e:
	if base.B2i32(h == F)&base.B2i32(c == c) != 0 {
		goto b
	}
	if uint32(s) < uint32(c) {
		goto aY
	}
	aZ = s
aZ:
	if uint32(c) <= uint32(aZ) {
		goto b
	}
	dH = (c - aZ) << 2
	if dH == 0 {
		goto b
	}
	base.MemoryFill(m, h+aZ<<2, int32(0), dH)
	goto b
aU:
	ds = c << 2
	bH = F + ds
	bI = h + ds
	bJ = c
	eY = be
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 0 {
		s = bJ
		goto e
	}
	iQ = int64(*(*uint32)(unsafe.Add(a, uint32(bH))))
	eZ = iQ + 1
	*(*uint32)(unsafe.Add(a, uint32(bI))) = uint32(eZ)
	dt = 4
	e0 = int64(uint64(eZ) >> 32)
	du = bJ + 1
	if c != du {
		bH = bH + dt
		bI = bI + dt
		bJ = du
		eY = e0
		goto a0
	}
	e1 = e0
	goto aV
aW:
	if e1 == 0 {
		s = c
		goto e
	}
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = dv
	dw = c + dv
	if dw != c {
		s = dw
		goto e
	}
	goto b
aY:
	bK = (c - s) & 3
	if bK != 0 {
		goto a1
	}
	bN = s
a2:
	if uint32(s-c) <= 4294967292 {
		goto a3
	}
a4:
	aZ = c
	goto aZ
a1:
	dx = s << 2
	dy = bK
	bL = F + dx
	bM = h + dx
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = gI
	dz = 4
	dA = dy - 1
	if dA != 0 {
		dy = dA
		bL = bL + dz
		bM = bM + dz
		goto a5
	}
	bN = bK + s
	goto a2
a3:
	dB = bN << 2
	bO = h
	dC = c - bN
	bP = F
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = bO + dB
	aY = dB + bP
	gJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = gJ
	bQ = 4
	gK = *(*int32)(unsafe.Add(a, uint32(aY+bQ)))
	*(*int32)(unsafe.Add(a, uint32(aX+bQ))) = gK
	dD = 8
	gL = *(*int32)(unsafe.Add(a, uint32(aY+dD)))
	*(*int32)(unsafe.Add(a, uint32(aX+dD))) = gL
	dE = 12
	gM = *(*int32)(unsafe.Add(a, uint32(aY+dE)))
	*(*int32)(unsafe.Add(a, uint32(aX+dE))) = gM
	dF = 16
	dG = dC - bQ
	if dG != 0 {
		bO = bO + dF
		dC = dG
		bP = bP + dF
		goto a6
	}
	goto a4
R:
	if uint32(p) < uint32(d) {
		cu = j
		bb = p
		cv = a0
		cw = l
		cx = c
		cy = k
		cz = a1
		cA = an
		cB = r
		cC = ao
		cD = B
		cE = C
		cF = D
		cG = ap
		goto ag
	}
	if D == 0 {
		ey = j
		ez = p
		eA = a0
		eB = l
		eC = c
		eD = k
		eE = a1
		eF = an
		eG = r
		eH = ao
		eI = B
		eJ = C
		eK = D
		eL = ap
		goto am
	}
	dI = l << 2
	dJ = dI + H
	if d == 0 {
		goto l
	}
	if r == 0 {
		goto l
	}
	base.MemoryCopy(m, j, dJ, r)
l:
	a2 = as + dI
	i = dJ
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, i, c, ar, d, a2, k, C, B)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		J = j
		K = p
		L = a2
		N = l
		O = c
		P = k
		Q = i
		R = an
		S = r
		T = ao
		U = B
		V = C
		W = D
		X = ap
		Y = 2
		goto a
	}
	goto U
V:
	bR = 0
	if uint32(c) <= uint32(d) {
		goto a7
	}
	q = c
	bS = j
	t = d
	G = i
a8:
	cN = base.I64_extend_i32_u(bR)
	if t == 0 {
		bf = cN
		goto m
	}
	if t != 1 {
		goto a9
	}
	e6 = cN
	dL = bR
ba:
	bW = dL << 2
	iV = int64(*(*uint32)(unsafe.Add(a, uint32(bW+G))))
	iW = int64(*(*uint32)(unsafe.Add(a, uint32(bS+bW))))
	e7 = iV + (e6 + iW)
	*(*uint32)(unsafe.Add(a, uint32(i+bW))) = uint32(e7)
	bf = int64(uint64(e7) >> 32)
m:
	if uint32(t) < uint32(q) {
		goto bb
	}
	aq = t
	fb = bf
bc:
	if uint32(aq) < uint32(c) {
		goto bd
	}
c:
	goto W
a7:
	q = d
	bS = i
	t = c
	G = j
	goto a8
a9:
	a3 = bS
	a4 = i
	a5 = G
	e2 = cN
	dK = bR
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	iS = int64(*(*uint32)(unsafe.Add(a, uint32(a3))))
	e3 = iR + (e2 + iS)
	*(*uint32)(unsafe.Add(a, uint32(a4))) = uint32(e3)
	bT = 4
	iT = int64(*(*uint32)(unsafe.Add(a, uint32(a5+bT))))
	iU = int64(*(*uint32)(unsafe.Add(a, uint32(a3+bT))))
	e4 = 32
	e5 = iT + (iU + int64(uint64(e3)>>(uint(e4)%64)))
	*(*uint32)(unsafe.Add(a, uint32(a4+bT))) = uint32(e5)
	cO = int64(uint64(e5) >> (uint(e4) % 64))
	bU = 8
	bV = dK + 2
	if t&-2 != bV {
		a3 = a3 + bU
		a4 = a4 + bU
		a5 = a5 + bU
		e2 = cO
		dK = bV
		goto be
	}
	if t&1 == 0 {
		bf = cO
		goto m
	}
	e6 = cO
	dL = bV
	goto ba
f:
	if base.B2i32(i == G)&base.B2i32(c == q) != 0 {
		goto c
	}
	if uint32(u) < uint32(q) {
		goto bf
	}
	a8 = u
bg:
	if uint32(c) <= uint32(a8) {
		goto c
	}
	d1 = (c - a8) << 2
	if d1 == 0 {
		goto c
	}
	base.MemoryFill(m, i+a8<<2, int32(0), d1)
	goto c
bb:
	dM = t << 2
	bX = G + dM
	bY = i + dM
	bZ = t
	e8 = bf
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e8 == 0 {
		u = bZ
		goto f
	}
	iX = int64(*(*uint32)(unsafe.Add(a, uint32(bX))))
	e9 = iX + 1
	*(*uint32)(unsafe.Add(a, uint32(bY))) = uint32(e9)
	dN = 4
	fa = int64(uint64(e9) >> 32)
	dO = bZ + 1
	if q != dO {
		bX = bX + dN
		bY = bY + dN
		bZ = dO
		e8 = fa
		goto bh
	}
	aq = q
	fb = fa
	goto bc
bd:
	if fb == 0 {
		u = aq
		goto f
	}
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(i+aq<<2))) = dP
	dQ = aq + dP
	if dQ != c {
		u = dQ
		goto f
	}
	goto c
bf:
	b0 = (q - u) & 3
	if b0 != 0 {
		goto bi
	}
	b3 = u
bj:
	if uint32(u-q) <= 4294967292 {
		goto bk
	}
bl:
	a8 = q
	goto bg
bi:
	dR = u << 2
	dS = b0
	b1 = G + dR
	b2 = i + dR
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = gR
	dT = 4
	dU = dS - 1
	if dU != 0 {
		dS = dU
		b1 = b1 + dT
		b2 = b2 + dT
		goto bm
	}
	b3 = b0 + u
	goto bj
bk:
	dV = b3 << 2
	b4 = i
	dW = q - b3
	b5 = G
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = b4 + dV
	a7 = dV + b5
	gS = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = gS
	b6 = 4
	gT = *(*int32)(unsafe.Add(a, uint32(a7+b6)))
	*(*int32)(unsafe.Add(a, uint32(a6+b6))) = gT
	dX = 8
	gU = *(*int32)(unsafe.Add(a, uint32(a7+dX)))
	*(*int32)(unsafe.Add(a, uint32(a6+dX))) = gU
	dY = 12
	gV = *(*int32)(unsafe.Add(a, uint32(a7+dY)))
	*(*int32)(unsafe.Add(a, uint32(a6+dY))) = gV
	dZ = 16
	d0 = dW - b6
	if d0 != 0 {
		b4 = b4 + dZ
		dW = d0
		b5 = b5 + dZ
		goto bn
	}
	goto bl
Y:
	a9 = l + k
	d3 = base.B2i32(uint32(a9) < uint32(n))
	if uint32(a9) < uint32(n) {
		dd = d3
		l = a9
		de = c
		df = k
		bw = b7
		dg = b8
		bx = b9
		by = ca
		goto I
	}
	d4 = d3
	d5 = a9
	goto Z
ab:
	ei = d + n
	if ei == v {
		goto n
	}
	ej = (v - ei) << 2
	if ej == 0 {
		goto n
	}
	ek = 2
	base.MemoryFill(m, d<<(uint(ek)%32)+H+n<<(uint(ek)%32), int32(0), ej)
n:
	gY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gY != 0 {
		goto bo
	}
bp:
	m.G0 = o + 16
	m.StepsLeft = b
	return
bo:
	cb = o + 12
	gZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gZ == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	el = 0
	*(*int32)(unsafe.Add(a, uint32(cb))) = el
	if cc == el {
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cc+8)))
	em = cc + 4
	g1 = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(em))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, g1, g0)
	a = m.M
	b = m.StepsLeft
o:
	goto bp
ad:
	en = 0
	g3 = m.G1
	if g3 == 2 {
		goto bq
	}
	cr = d
	ep = en
br:
	ha = m.G1
	if ha == 2 {
		goto bs
	}
	eq = en
bt:
	hh = m.G1
	if hh == 0 {
		goto bu
	}
	cs = cr
	ct = ep
bv:
	hk = m.G1
	er = 0
	if base.B2i32(hk == er)|base.B2i32(eq == er) != 0 {
		goto bw
	}
bx:
	hm = m.G1
	if hm == 0 {
		goto by
	}
bz:
	hw = m.G1
	if hw == 1 {
		J = cd
		K = ce
		L = cf
		N = cg
		O = ch
		P = ci
		Q = cj
		R = ck
		S = cl
		T = cm
		U = cn
		V = co
		W = cp
		X = cq
		Y = 3
		goto a
	}
	goto ae
bq:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 8
	g7 = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(eo)))
	g9 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	cr = g8
	ep = g9
	goto br
bA:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(es))) = cs
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = ct
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	goto bz
bs:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	eq = hg
	goto bt
bu:
	hi = m.G0
	ba = hi - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = cr
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 4
	hj = *(*int32)(unsafe.Add(a, _consts[4]))
	cs = hj
	ct = ba
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4959(m, cs, 16960390, ct)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto bA
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	goto ai
aj:
	hA = m.G1
	if hA == 2 {
		goto bB
	}
	cH = 16891777
	bc = o
bC:
	hH = m.G1
	if hH == 2 {
		goto bD
	}
	eu = 0
bE:
	hO = m.G1
	if hO == 0 {
		goto bF
	}
bG:
	hQ = m.G1
	ew = 0
	if base.B2i32(hQ == ew)|base.B2i32(eu == ew) != 0 {
		goto bH
	}
bI:
	hS = m.G1
	if hS == 0 {
		goto bJ
	}
bK:
	h2 = m.G1
	if h2 == 1 {
		J = cu
		K = bb
		L = cv
		N = cw
		O = cx
		P = cy
		Q = cz
		R = cA
		S = cB
		T = cC
		U = cD
		V = cE
		W = cF
		X = cG
		Y = 4
		goto a
	}
	goto ak
bB:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(et)))
	hG = *(*int32)(unsafe.Add(a, uint32(et)+4))
	cH = hF
	bc = hG
	goto bC
bL:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cH
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = bc
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	goto bK
bD:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	eu = hN
	goto bE
bF:
	hP = m.G0
	ev = hP - 16
	m.G0 = ev
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = bc
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4987(m, cH, bc)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto bL
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eM = 0
	h5 = m.G1
	if h5 == 2 {
		goto bM
	}
	cI = 4
	eO = eM
bN:
	ic = m.G1
	if ic == 2 {
		goto bO
	}
	eP = eM
bP:
	ik = m.G1
	if ik == 0 {
		goto bQ
	}
	cJ = cI
	cK = eO
bR:
	in = m.G1
	eQ = 0
	if base.B2i32(in == eQ)|base.B2i32(eP == eQ) != 0 {
		goto bS
	}
bT:
	ip = m.G1
	if ip == 0 {
		goto bU
	}
bV:
	iz = m.G1
	if iz == 1 {
		J = ey
		K = ez
		L = eA
		N = eB
		O = eC
		P = eD
		Q = eE
		R = eF
		S = eG
		T = eH
		U = eI
		V = eJ
		W = eK
		X = eL
		Y = 5
		goto a
	}
	goto ao
bM:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 8
	h9 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(eN)))
	ib = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	cI = ia
	eO = ib
	goto bN
bW:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = cJ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = cK
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	goto bV
bO:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	eP = ij
	goto bP
bQ:
	il = m.G0
	bd = il - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = d
	im = *(*int32)(unsafe.Add(a, _consts[4]))
	cJ = im
	cK = bd
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4959(m, cJ, 16960390, cK)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto bW
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4290(m *base.Module, l0 int32) {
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
	cY = *(*int32)(unsafe.Add(a, _consts[39]))
	P = cY
	Q = bd
	goto aY
aZ:
	if P == 0 {
		goto a5
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c0 == 0 {
		aH = P
		goto h
	}
	m.StepsLeft = b - 1
	be = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = be
	R = be
	goto a0
a5:
	aH = 20100480
	goto h
a1:
	m.StepsLeft = b - 1
	c2 = Fn11049(m, R)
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
	dn = Fn9298(m, D, U, E)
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
	dS = *(*int32)(unsafe.Add(a, _consts[39]))
	ad = dS
	ae = bC
	goto bg
bh:
	if ad == 0 {
		goto bn
	}
	dU = *(*int32)(unsafe.Add(a, _consts[40]))
	if dU == 0 {
		aQ = ad
		goto k
	}
	m.StepsLeft = b - 1
	bD = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bD
	af = bD
	goto bi
bn:
	aQ = 20100480
	goto k
bj:
	m.StepsLeft = b - 1
	dW = Fn11049(m, af)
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
	eg = Fn9298(m, G, ai, H)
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
	ep = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn4290(m, d)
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
	ew = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bY = *(*int32)(unsafe.Add(a, _consts[43]))
	bZ = *(*int32)(unsafe.Add(a, _consts[42]))
	if bZ != 0 {
		az = bZ
		goto p
	}
	m.StepsLeft = b - 1
	b0 = Fn10996(m)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if b7 != 0 {
		aX = b7
		goto q
	}
	m.StepsLeft = b - 1
	b8 = Fn10996(m)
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
	Fn11339(m, aY, aB, aZ, aZ, ay)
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
	fe = Fn5695(m, aD)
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
	fk = *(*int32)(unsafe.Add(a, _consts[42]))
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
	j = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn9966(m, j, cg)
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
	Fn9948(m, j+40)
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
func Fn4443(m *base.Module, l0 int32) int32 {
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
	cP = Fn8584(m, F)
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
	cX = Fn8569(m, w, am)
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
	c1 = Fn8584(m, an)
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
	c4 = Fn8569(m, w, Z)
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
		aa = 20116356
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
	bb = 20117852
a2:
	aa = bb
	goto h
a0:
	aa = 20116352
	goto h
aZ:
	aa = 20116348
	goto h
a1:
	bb = 20116284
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
	dF = Fn8553(m, L)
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
	ek = Fn8553(m, ad)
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
	eB = Fn10737(m, ay, 47, bA, ax)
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
	eE = Fn4406(m, y, H)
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
	e3 = Fn8553(m, P)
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
	fI = Fn8553(m, ah)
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
	fZ = Fn10737(m, d, 47, b4, E)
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
	f2 = Fn4406(m, l, C)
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
	f9 = Fn4398(m, aB, J)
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
	gc = Fn4392(m, k, ai, S)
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
func Fn4868(m *base.Module, l0 int32) int32 {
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
	c4 = base.B2i32(ai == 19358132)
	if ai == 19358132 {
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
	Fn4999(m, av, 19358132)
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
	dt = Fn3887(m, bT, az)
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
	Fn5021(m, d, 16798889)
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
	fK = Fn4156(m, d)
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
	fL = Fn7560(m, d)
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
	Fn5021(m, d, 16798889)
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
	ep = Fn7537(m, d, cq, 16798889, 3505)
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
	eG = Fn10737(m, f, 42, cv, ah)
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
	e3 = Fn10752(m, aK, bs, bt, bu, 10, cx)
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
	fi = Fn3927(m, h, 0)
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
	fn = Fn3907(m, h, as)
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
	Fn4959(m, aZ, 16797136, 0)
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
	Fn5000(m, at, 16797170)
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
func Fn5499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d2 = Fn12402(m, O, ah)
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
	d6 = Fn12401(m, ai, ah)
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
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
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
	eG = Fn12428(m, R, am, an)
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
	eK = Fn12391(m, ao, R, am, an)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = aj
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
	fk = Fn12411(m, T, aq, b9)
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
	fo = Fn12385(m, ar, T, aq)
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
	fE = Fn12327(m, k, h)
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
	fI = 20306292
	fJ = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn12429(m)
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
	f3 = Fn12353(m, at)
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
		*(*int32)(unsafe.Add(a, _consts[7])) = bc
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
	V = Fn12590(m, bh+41)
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
	cz = Fn12589(m, 40)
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
	bl = Fn12589(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bl
	if bl != 0 {
		aB = bl
		bm = e + 28
		goto bH
	}
	m.StepsLeft = b - 1
	Fn12592(m, e)
	a = m.M
	b = m.StepsLeft
	aE = 0
	goto f
bI:
	m.StepsLeft = b - 1
	gK = Fn12364(m, aA, aB, 4096, 0, bm)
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
	Fn12592(m, gN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aC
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
	g0 = 20306292
	g1 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	Fn12593(m, X)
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
	Fn12429(m)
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
	hk = Fn12353(m, aF)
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
		*(*int32)(unsafe.Add(a, _consts[7])) = bo
		bp = -1
		goto l
	}
	bp = 0
	goto l
ak:
	*(*int32)(unsafe.Add(a, _consts[7])) = H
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
	hR = Fn12312(m, bu)
	a = m.M
	b = m.StepsLeft
	aI = hR
	goto b3
b4:
	m.StepsLeft = b - 1
	hT = Fn12347(m, aI)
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
	h8 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	it = Fn12310(m, aK)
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
	iy = Fn12310(m, bA)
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
		Fn12592(m, I)
		a = m.M
		b = m.StepsLeft
		goto u
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(de))) = iB
	m.StepsLeft = b - 1
	Fn12592(m, bB)
	a = m.M
	b = m.StepsLeft
	goto ct
aw:
	*(*int32)(unsafe.Add(a, _consts[7])) = aJ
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
func Fn5600(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var y, K, L, N, O, z, P, Q, R, aE, aF, aG, aH, aI, aJ, aK int32
	var A, aL, aM, S, B, l, aN, C, T, j, U, aO, n, V, aP, g int32
	var D, W, aQ, E, o, F, G, aR, aS, X, aT, aU, aV, aW, Y, aX int32
	var Z, aY, aa, ab, ac, ad, ae, H, af, k, I, p, ag, h, ah, q int32
	var aZ, ai, i, r, a0, J, a1, s, f, a2, aj, a3, ak, a4, a5, a6 int32
	var a7, a8, t, u, a9, al, ba, bb, v, w, x, bc, am, bd, an, ao int32
	var ap, be, bf, bg, bh, bi, bj, d, bk, bl, bm int32
	e = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	y = l0
	K = l1
	L = e
	N = e
	O = e
	z = e
	P = e
	Q = e
	R = e
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	A = e
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	B = O
	l = R
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	ae = L
	H = B
	af = z
	k = P
l:
	I = y
	p = K
	ag = ae
	h = N
	ah = af
	q = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	i = ag
	r = ah
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	s = r
	f = q
q:
	a2 = m.G1
	if f != 0 {
		goto r
	}
	aj = 1
s:
	if aj != 0 {
		goto t
	}
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	t = h
	u = s
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(A == 1) != 0 {
		goto x
	}
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
A:
	v = t
	w = u
	x = f
a:
	bc = m.G1
	if bc == 0 {
		goto B
	}
b:
	bd = m.G1
	if bd == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 36
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = av
	K = aw
	L = ax
	N = aD
	O = ay
	z = az
	P = aA
	Q = aB
	R = aC
	goto f
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 36
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	A = aK
	goto h
i:
	aM = m.G0
	S = aM - 16
	m.G0 = S
	B = base.B2i32(y <= 0)
	l = S
	goto j
k:
	if B != 0 {
		goto b
	}
	C = 0
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	if T == C {
		goto E
	}
	g = T
	D = z
F:
	W = g + 156
	if g != 0 {
		goto G
	}
H:
	E = g
	o = g
	F = D
	G = W
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if aR == 1 {
		goto I
	}
J:
	if o == 0 {
		goto K
	}
	Y = o + 328
L:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aX
M:
	aa = E
	ab = F
	ac = G
	ad = Z
N:
	ae = aa
	H = ad
	af = ab
	k = ac
	goto l
O:
	aY = *(*int32)(unsafe.Add(a, uint32(g+328)))
	aa = g
	ab = D
	ac = W
	ad = aY
	goto N
E:
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	U = 156
	aO = base.B2i32(j == 0)
	if j == 0 {
		E = j
		o = C
		F = aO
		G = U
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+28)))
	V = base.B2i32(n == 0)
	if n == 0 {
		E = n
		o = C
		F = V
		G = U
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = aP
	D = V
	goto F
G:
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aQ == 0 {
		goto O
	}
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, _consts[43]))
	X = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if aT != 0 {
		Y = X
		goto L
	}
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, _consts[43]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	Z = aW
	goto M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	i = ai
	r = base.B2i32(ai == 0)
	goto o
p:
	if r != 0 {
		v = h
		w = r
		x = q
		goto a
	}
	J = i & 3
	if J != 0 {
		v = h
		w = J
		x = q
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	s = J
	f = a1
	goto q
r:
	aj = a2
	goto s
t:
	a3 = m.G1
	ak = 0
	if base.B2i32(a3 == ak)|base.B2i32(A == ak) != 0 {
		goto P
	}
Q:
	a5 = m.G1
	if a5 == 0 {
		v = h
		w = s
		x = f
		goto a
	}
	goto u
P:
	m.StepsLeft = b - 1
	Fn5586(m, H, i)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		an = h
		ao = s
		ap = 0
		goto c
	}
	goto Q
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	t = a8
	u = a7
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, i, t)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		an = t
		ao = u
		ap = al
		goto c
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto A
B:
	am = I - 1
	if am != 0 {
		I = am
		p = p + 4
		ag = i
		h = v
		ah = w
		q = x
		goto m
	}
	goto b
C:
	m.G0 = l + 16
	goto D
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bq = 16924137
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
	e3 = Fn10917(m, az, aB, bt, bt)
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
	e8 = Fn9870(m, aB)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[47])))
	bu = ad
	bv = e7
	goto n
bj:
	m.StepsLeft = b - 1
	Fn5025(m, az, bq, bw, A)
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
	fo = *(*int32)(unsafe.Add(a, _consts[48]))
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
	fH = Fn10770(m, aF, bx, by, bz, c0)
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
	Fn9432(m, x)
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
	Fn6187(m, B, db)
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
	Fn4959(m, aH, 16849150, 0)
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
	Fn10060(m)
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
	Fn4959(m, aI, 19360624, 0)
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
	Fn4959(m, bI, 16859857, 0)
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
	gY = Fn6478(m, ai, aM, t)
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
	hn = Fn10737(m, H, 3473, bU, bU)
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
	ht = Fn7510(m, H)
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
	hI = Fn6479(m, aP, t, aQ)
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
	h3 = *(*int32)(unsafe.Add(a, _consts[49]))
	aR = h3
	aS = dx ^ aj - dx
	goto ct
cu:
	b1 = 1
	m.StepsLeft = b - 1
	h5 = Fn4097(m, aR, b1, b1)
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
	iF = Fn7340(m, Y, Q)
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
	iM = Fn4171(m, C, Q)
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
	Fn7301(m, aW, aX, dL)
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
	iW = Fn10737(m, aY, 43, dM, y)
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
	Fn4959(m, a5, 16849150, 0)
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
	Fn5100(m, Z)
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
	Fn4959(m, a6, 16849150, 0)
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
	d4 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = d4
	ct = d4
	cu = cs
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn10059(m, ct)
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
	Fn4959(m, bf, 19360624, 0)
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
	ke = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(R+24)))
	bh = kg
	av = kf
	goto di
dj:
	m.StepsLeft = b - 1
	ki = Fn5093(m, 16868954, av, bh)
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
	kn = *(*int32)(unsafe.Add(a, _consts[50]))
	bj = kn
	goto do
dp:
	m.StepsLeft = b - 1
	kp = Fn10564(m, aw, bj, 27)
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
	Fn5130(m, aw)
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
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	dP = *(*int32)(unsafe.Add(a, _consts[51]))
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
	dS = Fn9860(m, 16857283, 7)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = aX
	goto aY
aJ:
	bJ = 0
	m.StepsLeft = b - 1
	dW = Fn10918(m, i, T, bJ, bJ, i)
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
	d0 = Fn9482(m, al)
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
	d5 = Fn5317(m, am)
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
		ek = *(*int32)(unsafe.Add(a, _consts[52]))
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
	em = Fn5894(m, y, ar)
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
	eF = Fn7537(m, at, 7, 16781400, 3361)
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
	ff = Fn5876(m, J, ay)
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
	fl = Fn5876(m, W, a8)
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
	Fn6237(m, aC, aD, ab, ac, D, N)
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
	f1 = Fn7348(m, aG, cI)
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
	cN = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cN
	ad = gh
	ae = gg
	af = cN
	goto ai
aj:
	m.StepsLeft = b - 1
	gj = Fn5518(m, af, e, 11, 1610612736, 0, 16)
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
	gn = Fn6242(m, ag, C, ad, ae, aI, P)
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
	gI = Fn10703(m, aR, bm, bn)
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
	Fn5130(m, bp)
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
	hf = Fn10703(m, aS, bt, bu)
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
	Fn5130(m, bw)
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
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cb, cc, cd, ce, cf, r, cg, ch, ci, cj, ck, cl, d, e, n int32
	var aA, bj, G, cm, cn, co, cp, cq, cr, cs, f, ct, cu, bk, c, cv int32
	var bl, H, cw, cx, cy, cz, cA, I, cB, cC, cD, cE, aB, bm, bn, bo int32
	var cF, cG, cH, cI, cJ, cK, cL, aC, cM, cN, aD, aE, cO, bp, aF, bq int32
	var br, bs, cP, bt, u, aG, v, J, aH, K, cQ, cR, bu, cS, cT, cU int32
	var bv, bw, aI, L, aJ, cV, N, aK, aL, cW, bx, cX, cY, by, cZ, bz int32
	var aM, c0, aN, bA, c1, bB, O, c2, bC, bD, bE, bF, c3, c4, c5, c6 int32
	var c7, c8, P, c9, da, db, w, dc, Q, dd, R, x, de, df, bG, dg int32
	var S, dh, di, T, U, dj, dk, dl, bH, dm, V, W, bI, s, o, dn int32
	var do, dp, X, dq, dr, ds, dt, du, Y, dv, dw, dx, dy, aO, bJ, bK int32
	var bL, dz, dA, dB, dC, dD, dE, dF, aP, dG, dH, aQ, aR, dI, bM, aS int32
	var bN, bO, bP, dJ, bQ, y, aT, z, Z, aU, aa, dK, dL, bR, dM, dN int32
	var dO, bS, bT, aV, ab, aW, dP, ac, aX, aY, dQ, bU, dR, dS, bV, dT int32
	var bW, aZ, dU, a0, bX, dV, bY, ad, dW, bZ, b0, b1, b2, dX, dY, dZ int32
	var d0, d1, d2, ae, d3, d4, d5, A, d6, af, d7, ag, B, d8, d9, ea int32
	var ah, eb, ec, ai, aj, ed, ee, ef, b3, eg, a1, C, ak, eh, b4, ei int32
	var b5, a2, a3, a4, ej, ek, al, el, em, en, b6, a5, a6, a7, eo, ep int32
	var am, eq, er, es, a8, an, D, E, et, eu, ao, ev, ew, ex, b7, a9 int32
	var ba, bb, ey, ez, ap, eA, eB, eC, b8, bc, bd, be, eD, eE, aq, eF int32
	var eG, eH, ar, as, bf, bg, eI, eJ, bh, bi, eK, eL, eM, g, h, i int32
	var j, k, l, eN, eO, eP, eQ, eR, eS, t, eT, eU, eV int32
	var p, q, at, au, av, aw, ax, ay, az, b9, ca int64
	F = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	d = l0
	e = l1
	n = l2
	aA = F
	bj = F
	G = F
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	f = F
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	c = bj
o:
	cv = m.G1
	bl = 0
	if base.B2i32(cv == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
	Q = aA
q:
	dd = m.G1
	if dd == 0 {
		goto r
	}
	R = Q
	x = G
s:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	S = R
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	T = S
	U = x
w:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bH = T
y:
	dm = m.G1
	if dm == 0 {
		goto z
	}
	s = bH
	o = U
A:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	af = n
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	ag = af
	B = s
G:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ah = ag
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	ai = ah
	aj = B
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	b3 = d
M:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	b5 = b3
	a2 = ai
	a3 = aj
	a4 = o
O:
	ej = m.G1
	if ej == 0 {
		goto P
	}
	al = b5
Q:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	b6 = al
	a5 = a2
	a6 = a3
	a7 = a4
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	am = b6
W:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	a8 = am
	an = a5
	D = a6
	E = a7
f:
	et = m.G1
	if et == 0 {
		goto aa
	}
	ao = a8
ab:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	ex = m.G1
	if ex == 0 {
		goto ae
	}
	b7 = ao
	a9 = an
	ba = D
	bb = E
af:
	ey = m.G1
	if ey == 0 {
		goto ag
	}
	ap = b7
ah:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	b8 = ap
	bc = a9
	bd = ba
	be = bb
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	aq = b8
an:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	eH = m.G1
	if eH == 0 {
		goto aq
	}
	ar = aq
	as = bc
	bf = bd
	bg = be
g:
	eI = m.G1
	if eI == 0 {
		goto ar
	}
	bh = ar
	bi = e
as:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eM = m.G1
	if eM == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = cg
	e = cl
	n = ch
	aA = ci
	bj = cj
	G = ck
	goto k
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = l
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	m.StepsLeft = b
	return
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	f = cs
	goto m
n:
	cu = m.G0
	bk = cu + -64
	m.G0 = bk
	c = bk
	goto o
p:
	H = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	aB = d
	bm = H
	bn = H
	bo = H
ax:
	cF = m.G1
	if cF == 2 {
		goto ay
	}
	aC = H
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	aD = bm
	aE = bo
aB:
	cO = m.G1
	if aE != 0 {
		goto aC
	}
	bp = 1
aD:
	if bp == 0 {
		O = aD
		goto d
	}
	aF = aB
	bq = aD
	br = bn
	bs = aE
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto aF
	}
	v = aF
	J = bq
	aH = br
	K = bs
aG:
	cQ = m.G1
	if cQ == 0 {
		goto aH
	}
aI:
	cR = m.G1
	bu = 0
	if base.B2i32(cR == bu)|base.B2i32(aC == bu) != 0 {
		goto aJ
	}
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
	aI = J
	L = aH
	aJ = K
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	aL = aI
aQ:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(aC == 1) != 0 {
		goto aR
	}
aS:
	cY = m.G1
	if cY == 0 {
		goto aT
	}
	by = aL
aU:
	cZ = m.G1
	if cZ == 0 {
		goto aV
	}
	bB = by
aW:
	O = bB
d:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		g = d
		h = e
		i = n
		j = aA
		k = G
		l = 0
		goto a
	}
	Q = w
	goto q
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aB = cB
	bm = cC
	bn = cE
	bo = cD
	goto ax
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bF
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bD
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	w = 0
	goto b
ay:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = cL
	goto az
aA:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cN & 128
	goto aB
aC:
	bp = cO
	goto aD
aF:
	bt = 0
	u = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if u == 2 {
		O = bt
		goto d
	}
	if u == 0 {
		goto aY
	}
	if u&3 != 0 {
		goto aZ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG&2048 != 0 {
		goto a0
	}
	v = u
	J = bt
	aH = aG
	K = aG&31 - 5
	goto aG
aY:
	w = 1
	goto b
aZ:
	w = 1
	goto b
a0:
	w = 1
	goto b
aH:
	switch K {
	case 0:
		O = J
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5000(m, v, 16829921)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		bC = J
		bD = aH
		bE = K
		bF = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bw = bv & -2
	aI = bw
	L = bv
	aJ = bw
	goto aO
aP:
	N = aI
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 19360848 {
		by = N
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if aK != 0 {
		N = aK
		goto a1
	}
	aL = aK
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4999(m, aJ, 19360848)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cX = m.G1
	if cX == bx {
		bC = aL
		bD = L
		bE = aJ
		bF = bx
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bz = v + 20
	aM = 1
	if L&aM == 0 {
		goto a2
	}
	aN = bz
a3:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	c1 = base.B2i32(bA&128 == 0)
	if bA&128 == 0 {
		aF = aN
		bq = aM
		br = L
		bs = c1
		goto aE
	}
	bB = aM
	goto aW
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	aN = c0
	goto a3
aX:
	w = O
	goto b
r:
	if Q != 0 {
		b5 = d
		a2 = n
		a3 = Q
		a4 = G
		goto O
	}
	R = c + 32
	x = c + 60
	goto s
t:
	m.StepsLeft = b - 1
	df = Fn6516(m, d, R, x)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dg = m.G1
	if dg == bG {
		g = d
		h = e
		i = n
		j = R
		k = x
		l = bG
		goto a
	}
	S = df
	goto u
v:
	di = base.B2i32(S == 0)
	if S == 0 {
		b6 = d
		a5 = n
		a6 = di
		a7 = x
		goto U
	}
	T = c + 52
	U = c + 48
	goto w
x:
	m.StepsLeft = b - 1
	dk = Fn6516(m, d, T, U)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = d
		h = e
		i = n
		j = T
		k = U
		l = 2
		goto a
	}
	bH = dk
	goto y
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = W + 16
	if uint32(bI) < uint32(W) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	if uint32(V) < uint32(bI) {
		a8 = d
		an = n
		D = W
		E = V
		goto f
	}
	s = c + 32
	o = V
	goto A
B:
	m.StepsLeft = b - 1
	Fn7352(m, s, n)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 3
		goto a
	}
	goto C
D:
	X = 0
	dq = m.G1
	if dq == 2 {
		goto a4
	}
	aO = d
	bJ = X
	bK = X
	bL = X
a5:
	dz = m.G1
	if dz == 2 {
		goto a6
	}
	aP = X
a7:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	aQ = bJ
	aR = bL
a9:
	dI = m.G1
	if aR != 0 {
		goto ba
	}
	bM = 1
bb:
	if bM == 0 {
		ad = aQ
		goto e
	}
	aS = aO
	bN = aQ
	bO = bK
	bP = aR
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto bd
	}
	z = aS
	Z = bN
	aU = bO
	aa = bP
be:
	dK = m.G1
	if dK == 0 {
		goto bf
	}
bg:
	dL = m.G1
	bR = 0
	if base.B2i32(dL == bR)|base.B2i32(aP == bR) != 0 {
		goto bh
	}
bi:
	dN = m.G1
	if dN == 0 {
		goto bj
	}
bk:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
	aV = Z
	ab = aU
	aW = aa
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
	aY = aV
bo:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aP == 1) != 0 {
		goto bp
	}
bq:
	dS = m.G1
	if dS == 0 {
		goto br
	}
	bV = aY
bs:
	dT = m.G1
	if dT == 0 {
		goto bt
	}
	bY = bV
bu:
	ad = bY
e:
	dW = m.G1
	if dW == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = e
		i = n
		j = s
		k = o
		l = 4
		goto a
	}
	af = A
	goto E
a4:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	dw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aO = dv
	bJ = dw
	bK = dy
	bL = dx
	goto a5
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	A = 0
	goto c
a6:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aP = dF
	goto a7
a8:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aO+8))))
	aQ = 1
	aR = dH & 128
	goto a9
ba:
	bM = dI
	goto bb
bd:
	bQ = 0
	y = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if y == 2 {
		ad = bQ
		goto e
	}
	if y == 0 {
		goto bw
	}
	if y&3 != 0 {
		goto bx
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if aT&2048 != 0 {
		goto by
	}
	z = y
	Z = bQ
	aU = aT
	aa = aT&31 - 5
	goto be
bw:
	A = 1
	goto c
bx:
	A = 1
	goto c
by:
	A = 1
	goto c
bf:
	switch aa {
	case 0:
		ad = Z
		goto e
	default:
	case 7:
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5000(m, z, 16829921)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bZ = Z
		b0 = aU
		b1 = aa
		b2 = 0
		goto i
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bS = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bT = bS & -2
	aV = bT
	ab = bS
	aW = bT
	goto bm
bn:
	ac = aV
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 19360848 {
		bV = ac
		goto bs
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aX != 0 {
		ac = aX
		goto bz
	}
	aY = aX
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4999(m, aW, 19360848)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dR = m.G1
	if dR == bU {
		bZ = aY
		b0 = ab
		b1 = aW
		b2 = bU
		goto i
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bW = z + 20
	aZ = 1
	if ab&aZ == 0 {
		goto bA
	}
	a0 = bW
bB:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a0+8))))
	dV = base.B2i32(bX&128 == 0)
	if bX&128 == 0 {
		aS = a0
		bN = aZ
		bO = ab
		bP = dV
		goto bc
	}
	bY = aZ
	goto bu
bA:
	dU = *(*int32)(unsafe.Add(a, uint32(bW)))
	a0 = dU
	goto bB
bv:
	A = ad
	goto c
F:
	if af != 0 {
		b7 = d
		a9 = af
		ba = s
		bb = o
		goto af
	}
	ag = c + 60
	B = c + 56
	goto G
H:
	m.StepsLeft = b - 1
	d9 = Fn6516(m, d, ag, B)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = e
		i = ag
		j = B
		k = o
		l = 5
		goto a
	}
	ah = d9
	goto I
J:
	ec = base.B2i32(ah == 0)
	if ah == 0 {
		b8 = d
		bc = ec
		bd = B
		be = o
		goto al
	}
	ai = c + 52
	aj = c + 48
	goto K
L:
	m.StepsLeft = b - 1
	ee = Fn6516(m, d, ai, aj)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = d
		h = e
		i = ai
		j = aj
		k = o
		l = 6
		goto a
	}
	b3 = ee
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = C + 16
	if uint32(ak) < uint32(C) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	if uint32(a1) < uint32(ak) {
		ar = C
		as = a1
		bf = ak
		bg = o
		goto g
	}
	p = *(*int64)(unsafe.Add(a, uint32(c)+32))
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	at = 56
	au = 8
	av = 4278190080
	aw = 24
	ax = 16711680
	ay = 40
	az = 65280
	b9 = int64(uint64(q)>>(uint(au)%64))&av | int64(uint64(q)>>(uint(aw)%64))&ax | (int64(uint64(q)>>(uint(ay)%64))&az | int64(uint64(q)>>(uint(at)%64))) | (q&ax<<(uint(aw)%64) | q&av<<(uint(au)%64) | (q<<(uint(at)%64) | q&az<<(uint(ay)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b9
	ca = int64(uint64(p)>>(uint(au)%64))&av | int64(uint64(p)>>(uint(aw)%64))&ax | (int64(uint64(p)>>(uint(ay)%64))&az | int64(uint64(p)>>(uint(at)%64))) | (p&ax<<(uint(aw)%64) | p&av<<(uint(au)%64) | (p&az<<(uint(ay)%64) | p<<(uint(at)%64)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ca
	eh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b4 = eh + C
	*(*int64)(unsafe.Add(a, uint32(b4))) = b9
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = ca
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 16
	m.G0 = c - -64
	m.StepsLeft = b
	return
P:
	ek = *(*int32)(unsafe.Add(a, _consts[53]))
	al = ek
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4959(m, al, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = al
		h = e
		i = a2
		j = a3
		k = a4
		l = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ep = *(*int32)(unsafe.Add(a, _consts[54]))
	am = ep
	goto W
X:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = am
		h = e
		i = a5
		j = a6
		k = a7
		l = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	eu = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = eu
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16968778, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = ao
		h = e
		i = an
		j = D
		k = E
		l = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ez = *(*int32)(unsafe.Add(a, _consts[53]))
	ap = ez
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16986910, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = ap
		h = e
		i = a9
		j = ba
		k = bb
		l = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eE = *(*int32)(unsafe.Add(a, _consts[54]))
	aq = eE
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4959(m, aq, 16987206, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aq
		h = e
		i = bc
		j = bd
		k = be
		l = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	eJ = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = eJ
	bi = c + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn4959(m, bh, 16968778, bi)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		g = bh
		h = bi
		i = as
		j = bf
		k = bg
		l = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cJ = Fn4508(m, V)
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
	df = Fn4508(m, X)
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
	Fn6950(m, G, o, I, j, E, D, q, p)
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
	dY = Fn4480(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = dY
	aF = dX
	goto aP
aQ:
	m.StepsLeft = b - 1
	d0 = Fn9419(m, aF, af, aC, aE)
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
	ef = Fn9387(m, ah)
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
	el = Fn6655(m, G, ai, aj, ak, bE, al)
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
	et = Fn6655(m, G, ar, as, 43, 2, c)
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
	eA = Fn6655(m, G, aT, aU, 41, bT, aS)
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
func Fn6954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bs = Fn6652(m, i, o, p, 18, ah, ah)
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
	Fn6700(m, i, x, y, 0, c)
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
	bA = Fn6655(m, i, o, p, 56, aI, P)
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
	bE = Fn6655(m, i, o, p, 64, aK, Q)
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
	Fn6958(m, i, c, x, y, E)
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
	bM = Fn6655(m, i, o, p, 64, aM, R)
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
	bR = Fn6655(m, i, o, p, 15, aR, h)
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
func Fn6992(m *base.Module, l0 int32) int32 {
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
	Fn4959(m, aj, 16960390, ak)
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
	Fn4959(m, ao, 16960390, ap)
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
	Fn4959(m, as, 16960346, at)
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
	G = 16907794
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
	ek = Fn10080(m)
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
	eo = Fn12537(m, 17009052, 34, bK, q)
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
	Fn11334(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4990(m)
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
	et = Fn9280(m, H, r)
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
	ey = Fn4963(m, J, I)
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
	Fn5156(m, az)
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
func Fn7157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	eD = Fn3887(m, cm, aw)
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
	fk = Fn5718(m, aC, ac, 4, aB)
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
	fo = Fn7517(m, i)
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
	fF = Fn3956(m, aG, aH)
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
	f5 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	f8 = Fn9860(m, 16857283, 7)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = bP
	goto bk
a7:
	cZ = 0
	m.StepsLeft = b - 1
	gc = Fn10918(m, r, aL, cZ, cZ, r)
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
	gg = Fn9482(m, aM)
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
	g0 = Fn9391(m, h, bY)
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
	g3 = Fn7517(m, aO)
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
	hB = Fn4484(m, j)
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
	aV = Fn4540(m)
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
	dv = Fn4546(m)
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
	hG = Fn9409(m, j)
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
	hJ = Fn4491(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hK = Fn4491(m, ai)
	a = m.M
	b = m.StepsLeft
	aW = hK
	aX = hJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	hM = Fn9434(m, j, aX, aW)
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
	hP = Fn5318(m, L)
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
	hS = Fn9441(m, aY)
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
	in = Fn5345(m, a0, b3, b4, dE)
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
	iD = Fn9387(m, a3)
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
	iL = Fn3907(m, k, bb)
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
func Fn7293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cG = Fn9526(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 16966573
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
	aq = 16989513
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
	c3 = Fn9272(m, ap, aq, E)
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
	au = 16895422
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
	dC = Fn9272(m, at, au, F)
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
	dQ = Fn9433(m, c, 17014555, bu)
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
	dT = Fn9526(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 16961491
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
	aB = 17009204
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
	eg = Fn9272(m, aA, aB, G)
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
	H = 19368376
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
	Fn4959(m, Y, 16846072, bE)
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
	eP = Fn12576(m, H)
	a = m.M
	b = m.StepsLeft
	aJ = eP
	goto bt
bu:
	m.StepsLeft = b - 1
	eR = Fn9433(m, Z, H, aJ)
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
	Fn7292(m, c, l, w, aa)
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
	fb = Fn9391(m, l, ab)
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
	fh = Fn9526(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 16961491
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
	aN = 17009204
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
	fE = Fn9272(m, aM, aN, K)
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
	L = 19368376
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
	Fn4959(m, af, 16846072, bY)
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
	gd = Fn12576(m, L)
	a = m.M
	b = m.StepsLeft
	aV = gd
	goto bS
bT:
	m.StepsLeft = b - 1
	gf = Fn9433(m, ag, L, aV)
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
	Fn7292(m, c, l, w, ah)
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
	gA = Fn9391(m, l, ai)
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
	gF = Fn9526(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16961509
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
	aY = 17009204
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
	g2 = Fn9272(m, aX, aY, ak)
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
	O = 16994899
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
	Fn4959(m, am, 16846072, ce)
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
	hB = Fn12576(m, O)
	a = m.M
	b = m.StepsLeft
	a6 = hB
	goto cj
ck:
	m.StepsLeft = b - 1
	hD = Fn9433(m, a5, O, a6)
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
	Fn7292(m, c, l, w, an)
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
	hX = Fn9391(m, l, a8)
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
func Fn7451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dZ = Fn7449(m, Y, Z, I, c, ab)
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
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	bU = *(*int32)(unsafe.Add(a, _consts[60]))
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
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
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
	eu = Fn10736(m, ah, B, 140, ai)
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
	if ez != 3612 {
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
	eB = Fn10737(m, B, 140, a9, L)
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
	eU = *(*int32)(unsafe.Add(a, _consts[49]))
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
	fd = Fn10728(m, Q, be, ci)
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
	fw = *(*int32)(unsafe.Add(a, _consts[49]))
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
	fP = Fn10728(m, S, bi, cs)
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
	gr = Fn10752(m, aw, bl, bm, bn, 10, cw)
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
	cC = *(*int32)(unsafe.Add(a, _consts[45]))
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
	he = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	g9 = Fn5519(m, aF, aC, aD, cH, aE, bt)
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
	Fn5520(m, u)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	hV = Fn5519(m, aO, aL, aM, c6, aN, bz)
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
	Fn5520(m, v)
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
	Fn10463(m, aS)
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
	in = *(*int32)(unsafe.Add(a, _consts[62]))
	aT = in
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4959(m, aT, 16908833, 0)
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
	Fn4959(m, aW, 16952489, 0)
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
	iT = Fn7511(m, p)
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
	iX = Fn7494(m, bM)
	a = m.M
	b = m.StepsLeft
	dy = iX
	goto cD
cE:
	iZ = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	i0 = Fn7494(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	bO = iZ
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn4959(m, bO, 16996367, X)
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
func Fn7496(m *base.Module, l0 int32, l1 int32) {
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
	cU = Fn10579(m, e)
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
	bx = *(*int32)(unsafe.Add(a, _consts[63]))
	by = 524287
	bz = 20
	Z = w&by*bz + bx
	aO = bx + g&by*bz
	goto an
ao:
	m.StepsLeft = b - 1
	dk = Fn9223(m, aO, Z)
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
	dn = *(*int32)(unsafe.Add(a, _consts[63]))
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
	dV = *(*int32)(unsafe.Add(a, _consts[63]))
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
	dZ = Fn6106(m, x, 67108864, aT, aU)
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
	Fn10556(m, y, 4874, ad, aV)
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
	ez = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn11338(m, ak)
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
	eE = Fn10532(m, z)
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
	Fn10542(m, z, ai, al)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if eJ != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11342(m, O+12)
	a = m.M
	b = m.StepsLeft
	goto i
bg:
	m.StepsLeft = b - 1
	eL = Fn10532(m, z)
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
	Fn10542(m, z, ai, aZ)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[63]))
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
	fs = *(*int32)(unsafe.Add(a, _consts[63]))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+an&524287*20+17))))
	m.StepsLeft = b - 1
	cf = Fn10996(m)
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
	fv = Fn5518(m, a5, a1, a4, ao, ci, a7)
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
	f3 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn11338(m, au)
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
	f8 = Fn10532(m, B)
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
	Fn10542(m, B, as, av)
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
	gd = *(*int32)(unsafe.Add(a, _consts[42]))
	if gd != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11342(m, U+12)
	a = m.M
	b = m.StepsLeft
	goto j
b7:
	m.StepsLeft = b - 1
	gf = Fn10532(m, B)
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
	Fn10542(m, B, as, bb)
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
	Fn9224(m, c, ay, d, A, h)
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
	Fn9224(m, c, bg, d, A, h)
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
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	be = Fn7849(m, e, g)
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
	Fn7689(m, e, B, 16843942)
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
	bs = Fn7281(m, I, y, 48, 4)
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
	bC = Fn7281(m, N, L, 48, 4)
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
func Fn8152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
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
	ae = 19466188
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
	bN = Fn10996(m)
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
	dR = Fn5533(m, aP, aM, aN, ae)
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
	Fn8120(m, P, v, aR, e)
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
	if ai == 19466188 {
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
	Fn4999(m, ag, 19466188)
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
	ey = Fn5174(m, 3848, aZ, 3849, T)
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
	eO = Fn8104(m, G, 0)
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
	H = 19466124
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
	Fn4999(m, an, H)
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
	Fn5000(m, x, a4)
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
	fw = Fn7517(m, w)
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
	fV = Fn5087(m, au, a7)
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
	Fn5130(m, a9)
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
	V = 16856754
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
	gu = Fn12576(m, V)
	a = m.M
	b = m.StepsLeft
	bb = gu
	goto bN
bO:
	m.StepsLeft = b - 1
	gw = Fn9418(m, V, bb)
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
	gM = Fn8203(m, L, y)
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
	aw = 16994647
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
	g5 = Fn12576(m, aw)
	a = m.M
	b = m.StepsLeft
	be = g5
	goto bX
bY:
	m.StepsLeft = b - 1
	g7 = Fn9433(m, bd, aw, be)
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
	hE = Fn7537(m, u, 5, 16861417, 3377)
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
	hI = Fn9521(m, bi, ay)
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
	hW = *(*int32)(unsafe.Add(a, _consts[64]))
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
	ig = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ig
	aA = W + 8
	aB = W
	goto cl
cm:
	m.StepsLeft = b - 1
	ii = Fn9482(m, aA)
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
	im = Fn7528(m, br, aC, bo)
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
	Fn5154(m, bt, 6, 10)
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
	Fn5000(m, N, 16859363)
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
	jb = *(*int32)(unsafe.Add(a, _consts[7]))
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
	js = Fn5087(m, aJ, bB)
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
	Fn5130(m, bD)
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
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dp = *(*int32)(unsafe.Add(a, _consts[38]))
	aP = dp
	goto aC
aD:
	m.StepsLeft = b - 1
	dr = Fn3887(m, aP, an)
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
	d9 = Fn9505(m, av, aW, aw)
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
	Fn9485(m, ax, av)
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
	ep = Fn3907(m, e, G)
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
	et = Fn8758(m, c, ay)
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
	eX = Fn9505(m, aF, a6, aG)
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
	Fn9485(m, aH, aF)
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
	fd = Fn3907(m, e, J)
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
	fj = Fn8759(m, c, aI, e)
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
	fo = *(*int32)(unsafe.Add(a, _consts[62]))
	aN = fo
	goto u
v:
	m.StepsLeft = b - 1
	Fn4959(m, aN, 16910744, 0)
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
	ft = *(*int32)(unsafe.Add(a, _consts[62]))
	aO = ft
	goto A
B:
	m.StepsLeft = b - 1
	Fn4959(m, aO, 16910744, 0)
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
	fy = *(*int32)(unsafe.Add(a, _consts[62]))
	bC = fy
	goto G
H:
	m.StepsLeft = b - 1
	Fn4959(m, bC, 16910744, 0)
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
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aD = Fn12590(m, 12)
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
	p = Fn12590(m, 12)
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
	bI = Fn12589(m, aE)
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
	dW = Fn8937(m, i, G, e, aj, ca)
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
	d5 = Fn8937(m, i, G, s, t, a2)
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
	cy = Fn12589(m, ar)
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
	ep = Fn8937(m, i, G, aA, aB, c9)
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
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9302(m, e)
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
	cL = Fn9303(m, e, aZ, x, aa)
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
func Fn9333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cm, cn, co, cp, cq, u, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, g, h, D, aD, aE, aF, Q, aG, R, S, cB, cC, cD, cE, cF int32
	var cG, cH, e, cI, bd, cJ, cK, cL, cM, cN, cO, cP, ag, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, be, cY, cZ, bf, c0, c1, c2, c3, c4, c5, bg int32
	var c6, c7, c8, c9, da, bh, db, c, dc, dd, de, bi, bj, E, T, ah int32
	var df, aH, aI, dg, dh, U, A, K, ai, L, N, di, bk, dj, dk, bl int32
	var dl, aJ, dm, aK, dn, do, bm, F, aj, dp, dq, dr, V, ds, W, bn int32
	var ak, al, G, dt, X, bo, bp, bq, du, br, bs, aL, dv, bt, bu, bv int32
	var bw, Y, H, Z, B, C, dw, dx, am, dy, an, dz, dA, dB, ao, ap int32
	var dC, dD, dE, v, aM, dF, bx, by, bz, x, bA, I, bB, bC, dG, O int32
	var bD, aa, aq, dH, bE, aN, dI, bF, bG, bH, ar, f, as, dJ, dK, bI int32
	var dL, aO, aP, dM, bJ, dN, dO, dP, dQ, dR, dS, dT, d, dU, dV, dW int32
	var dX, dY, dZ, d0, aQ, d1, bK, at, d2, d3, bL, bM, aR, ab, bN, d4 int32
	var bO, aS, bP, d5, bQ, d6, d7, d8, bR, d9, ea, aT, eb, J, ec, ed int32
	var bS, ee, bT, ef, bU, bV, eg, eh, ei, ej, ek, bW, el, em, en, eo int32
	var ep, aU, eq, bX, ac, i, er, es, y, et, eu, ev, bY, ew, au, ex int32
	var aV, aW, ey, ez, P, eA, av, eB, aX, aY, eC, eD, ad, eE, bZ, aw int32
	var b0, aZ, a0, a1, eF, ae, af, ax, ay, az, aA, eG, eH, b1, b2, b3 int32
	var b4, b5, b6, eI, b7, a2, a3, a4, a5, a6, a7, a8, eJ, eK, aB, eL int32
	var eM, eN, b8, b9, ca, a9, cb, cc, cd, ce, eO, cf, eP, eQ, eR, eS int32
	var eT, cg, eU, eV, ba, ch, eW, eX, eY, eZ, e0, e1, e2, ci, e3, e4 int32
	var aC, e5, bb, bc, e6, cj, e7, e8, e9, fa, fb, fc, fd, fe, ck, ff int32
	var fg, fh, fi, fj, j, k, l, n, o, p, q, r, s, t, fk, fl int32
	var fm, fn, fo, fp, w, fq, fr, fs int32
	var cl int64
	z = 0
	cm = m.G1
	if cm == 2 {
		goto p
	}
	g = l0
	h = l1
	D = l2
	aD = z
	aE = z
	aF = z
	Q = z
	aG = z
	R = z
	S = z
q:
	cB = m.G1
	if cB == 2 {
		goto r
	}
	e = z
s:
	cI = m.G1
	bd = 0
	if base.B2i32(cI == bd)|base.B2i32(e == bd) != 0 {
		goto t
	}
	c = aG
u:
	dc = m.G1
	if dc == 0 {
		goto v
	}
	E = aD
	T = aE
	ah = aF
w:
	df = m.G1
	if df == 0 {
		goto x
	}
	U = E
	A = T
	K = ah
	ai = Q
	L = R
	N = S
y:
	di = m.G1
	if U != 0 {
		goto z
	}
	bk = 1
A:
	if bk != 0 {
		goto B
	}
	aK = ai
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	F = U
	aj = aK
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	V = aj
G:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	bn = A
I:
	ak = F
	al = bn
	G = V
f:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	bu = ak
	bv = al
K:
	bw = bu
	Y = bv
	H = K
	Z = G
	B = L
	C = N
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	am = bw
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	an = am
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	ao = g
	ap = h
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	v = ao
	aM = ap
V:
	dF = m.G1
	if dF == 0 {
		goto W
	}
	by = an
	bz = Y
X:
	x = aM
	bA = by
	I = bz
	bB = H
	bC = Z
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	ar = bA
	f = bB
	as = bC
aa:
	dJ = m.G1
	if dJ == 0 {
		goto ab
	}
	aP = ar
ac:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bX = f
ae:
	ac = aP
	i = bX
b:
	er = m.G1
	if er == 0 {
		goto af
	}
	y = ac
ag:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
	bY = as
ai:
	ew = m.G1
	if ew != 0 {
		goto aj
	}
	au = base.B2i32(i == 0)
ak:
	ex = m.G1
	if ex == 0 {
		goto al
	}
	aW = au
am:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
ao:
	P = aW
j:
	eA = m.G1
	if eA != 0 {
		goto ap
	}
	av = base.B2i32(y == 0)
aq:
	eB = m.G1
	if eB == 0 {
		goto ar
	}
	aY = av
as:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
au:
	ad = aY
k:
	eE = m.G1
	if eE == 0 {
		goto av
	}
	aZ = x
	a0 = y
	a1 = I
aw:
	eF = m.G1
	if eF == 0 {
		b1 = v
		b2 = aZ
		b3 = a0
		b4 = a1
		b5 = ad
		b6 = P
		goto ax
	}
	ae = v
	af = aZ
	ax = a0
	ay = a1
	az = ad
	aA = P
l:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	b1 = ae
	b2 = af
	b3 = ax
	b4 = ay
	b5 = az
	b6 = aA
ax:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	b7 = b1
	a2 = b2
	a3 = b3
	a4 = b4
	a5 = b5
	a6 = b6
	a7 = B
	a8 = C
aB:
	eJ = m.G1
	if eJ == 0 {
		goto aC
	}
	aB = b7
aD:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(e == 9) != 0 {
		goto aE
	}
aF:
	eN = m.G1
	if eN == 0 {
		goto aG
	}
	b8 = aB
	b9 = a2
	ca = a3
	a9 = a4
	cb = a5
	cc = a6
	cd = a7
	ce = a8
aH:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 10) != 0 {
		goto aI
	}
aJ:
	fj = m.G1
	if fj == 0 {
		goto aK
	}
	m.StepsLeft = b
	return
p:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 40
	cq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = cr
	h = cA
	D = cs
	aD = ct
	aE = cu
	aF = cv
	Q = cw
	aG = cx
	R = cy
	S = cz
	goto q
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = t
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = s
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 40
	m.StepsLeft = b
	return
r:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto s
t:
	cJ = m.G1
	if cJ == 2 {
		goto aL
	}
	ag = D
aM:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	be = 0
aO:
	if base.B2i32(cQ == 0)|base.B2i32(be == 0) != 0 {
		goto aP
	}
	bf = ag
aQ:
	c0 = m.G1
	if c0 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G1
	if db == 1 {
		j = g
		k = h
		l = aD
		n = aE
		o = aF
		p = Q
		q = aG
		r = R
		s = S
		t = 0
		goto a
	}
	c = bh
	goto u
aL:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ag = cP
	goto aM
aS:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + bg
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ag
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + bg
	bh = 0
	goto m
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	be = cX
	goto aO
aP:
	m.StepsLeft = b - 1
	cY = Fn5880(m, ag)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aS
	}
	bf = cY
	goto aQ
aR:
	bh = bf
	goto m
v:
	dd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	de = base.I32_div_s(g, int32(2))
	bi = dd + de
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = bi
	T = base.B2i32(uint32(bi) <= uint32(int32(1)<<(uint(bj)%32)))
	ah = bj
	goto w
x:
	if T != 0 {
		bw = E
		Y = T
		H = ah
		Z = Q
		B = R
		C = S
		goto L
	}
	if 134217728 <= uint32(E) {
		b7 = g
		a2 = h
		a3 = E
		a4 = T
		a5 = ah
		a6 = Q
		a7 = R
		a8 = S
		goto aB
	}
	aH = 32 - base.I32_clz(E)
	aI = aH << 3
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[65]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[66]))))
	U = base.B2i32(15 < uint32(E))
	A = int32(12) << (uint(aH) % 32)
	K = aH
	ai = aI
	L = dg
	N = dh
	goto y
z:
	bk = di
	goto A
B:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 1) != 0 {
		goto aT
	}
	aJ = ai
aU:
	dm = m.G1
	if dm == 0 {
		ak = U
		al = A
		G = aJ
		goto f
	}
	aK = aJ
	goto C
aT:
	m.StepsLeft = b - 1
	dk = Fn5695(m, A)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dl = m.G1
	if dl == bl {
		j = g
		k = h
		l = U
		n = A
		o = K
		p = ai
		q = c
		r = L
		s = N
		t = bl
		goto a
	}
	aJ = dk
	goto aU
D:
	do = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	bm = do << 2
	F = bm
	aj = A + bm
	goto E
F:
	m.StepsLeft = b - 1
	dq = Fn5695(m, aj)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = g
		k = h
		l = F
		n = A
		o = K
		p = aj
		q = c
		r = L
		s = N
		t = 2
		goto a
	}
	V = dq
	goto G
H:
	W = A + V
	if W == 0 {
		ak = F
		al = W
		G = V
		goto f
	}
	if F == 0 {
		ak = F
		al = W
		G = V
		goto f
	}
	base.MemoryFill(m, W, int32(0), F)
	bn = W
	goto I
J:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bo = int32(1) << (uint(X) % 32)
	cl = base.I64_extend_i32_u(bo) * 12
	if base.I32_wrap_i64(int64(uint64(cl)>>32)) != 0 {
		b8 = g
		b9 = h
		ca = X
		a9 = bo
		cb = K
		cc = G
		cd = L
		ce = N
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = base.I32_wrap_i64(cl)
	if bq != 0 {
		goto aV
	}
aW:
	if 5 <= uint32(X) {
		goto aX
	}
	br = 0
aY:
	m.StepsLeft = b - 1
	Fn5720(m, bp, int32(int64(br)+int64(int32(12)<<(uint(X)%32))))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = G
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(L)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c+bs))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(K)
	aL = c + 3
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bt = dv + bs
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bt)
	bu = aL
	bv = bt
	goto K
aV:
	base.MemoryCopy(m, G, bp, bq)
	goto aW
aX:
	du = *(*int32)(unsafe.Add(a, uint32(X<<3)+uint32(_consts[67])))
	br = du << 2
	goto aY
M:
	dx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = dx
	goto N
O:
	if am != 0 {
		ae = g
		af = h
		ax = am
		ay = Y
		az = H
		aA = Z
		goto l
	}
	an = base.B2i32(2 < g)
	goto P
Q:
	if an != 0 {
		v = g
		aM = h
		goto V
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	dB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ao = dA
	ap = dB
	goto R
S:
	m.StepsLeft = b - 1
	Fn9334(m, c, D, ao, ap)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = ao
		k = ap
		l = an
		n = Y
		o = H
		p = Z
		q = c
		r = B
		s = C
		t = 3
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return
W:
	bx = base.B2i32(4 < uint32(H))
	if 4 < uint32(H) {
		ae = v
		af = aM
		ax = bx
		ay = Y
		az = H
		aA = Z
		goto l
	}
	by = bx
	bz = 0
	goto X
Z:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O == 0 {
		goto n
	}
	if O&3 != 0 {
		goto n
	}
	aa = O + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aq == 0 {
		goto aZ
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if dH&8220 != 0 {
		goto a0
	}
	bF = aq
a1:
	bG = bF
a2:
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = base.B2i32(bG != bH)
	f = O
	as = bH
	goto aa
n:
	switch O {
	case 0:
		aa = 20116356
		goto c
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if O&1 != 0 {
		goto a5
	}
	bD = 20117852
a6:
	aa = bD
	goto c
a4:
	aa = 20116352
	goto c
a3:
	aa = 20116348
	goto c
a5:
	bD = 20116284
	goto a6
aZ:
	bG = 0
	goto a2
a0:
	bE = aq
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if dI&8220 != 0 {
		bE = aN
		goto a7
	}
	bF = aN
	goto a1
ab:
	if ar != 0 {
		ac = ar
		i = f
		goto b
	}
	dK = base.B2i32(f == 0)
	if f == 0 {
		ac = dK
		i = f
		goto b
	}
	bI = f & 3
	if bI != 0 {
		ac = bI
		i = f
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aO = dL & 8
	if aO != 0 {
		ac = aO
		i = f
		goto b
	}
	aP = aO
	goto ac
ad:
	bJ = 0
	dN = m.G1
	if dN == 2 {
		goto a8
	}
	d = f
a9:
	dU = m.G1
	if dU == 2 {
		goto ba
	}
	aQ = bJ
bb:
	d1 = m.G1
	if d1 == 0 {
		goto bc
	}
	at = bJ
bd:
	d2 = m.G1
	if d2 == 0 {
		goto be
	}
bf:
	d8 = m.G1
	bR = 0
	if base.B2i32(d8 == bR)|base.B2i32(aQ == bR) != 0 {
		goto bg
	}
	aT = d
bh:
	eb = m.G1
	if eb == 0 {
		goto bi
	}
	J = aT
d:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aQ == 1) != 0 {
		goto bj
	}
	bT = J
bk:
	ef = m.G1
	if ef == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eq = m.G1
	if eq == 1 {
		j = v
		k = x
		l = aP
		n = I
		o = f
		p = as
		q = c
		r = B
		s = C
		t = 4
		goto a
	}
	bX = aU
	goto ae
a8:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	d = dT
	goto a9
o:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bV
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bW
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bU
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bW
	aU = 0
	goto g
ba:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aQ = d0
	goto bb
bc:
	bK = 0
	at = base.B2i32(d == bK) | base.B2i32(d&3 != bK)
	goto bd
be:
	if at == 0 {
		goto bm
	}
	bL = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(bL)%32)&43 != 0 {
		goto bn
	}
	bM = 0
bo:
	if bM != 0 {
		goto e
	}
	aR = d&1 | 20
bp:
	if uint32(aR) < 4 {
		goto h
	}
	if aR == 26 {
		goto bq
	}
	if at != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 != 26 {
		goto e
	}
	if aS&127002 == 53274 {
		goto e
	}
	if aS&131072 != 0 {
		goto br
	}
	bP = 1610612736
bs:
	bQ = bP
bt:
	if bQ&67633151 != 0 {
		J = d
		goto d
	}
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d7 = *(*int32)(unsafe.Add(a, _consts[3]))
	if d6 != d7 {
		J = d
		goto d
	}
	goto bf
bu:
	if ab&131072 != 0 {
		J = d
		goto d
	}
	goto h
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bQ = d5
	goto bt
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = d3 & 31
	goto bp
bn:
	bM = base.B2i32(uint32(bL) <= 5)
	goto bo
bq:
	if at != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab&127007 == 53274 {
		goto bu
	}
	if ab&31 != 26 {
		goto i
	}
	if ab&127002 == 53274 {
		goto i
	}
	if ab&131072 != 0 {
		goto bv
	}
	bN = 1610612736
bw:
	bO = bN
bx:
	if bO&67633151 == 0 {
		goto h
	}
	J = d
	goto d
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bO = d4
	goto bx
bv:
	bN = 1879048193
	goto bw
br:
	bP = 1879048193
	goto bs
bg:
	m.StepsLeft = b - 1
	d9 = Fn9387(m, d)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bU = d
		bV = 0
		goto o
	}
	aT = d9
	goto bh
bi:
	aU = aT
	goto g
bj:
	m.StepsLeft = b - 1
	ed = Fn9441(m, J)
	a = m.M
	b = m.StepsLeft
	bS = 1
	ee = m.G1
	if ee == bS {
		bU = J
		bV = bS
		goto o
	}
	bT = ed
	goto bk
bl:
	aU = bT
	goto g
af:
	es = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = es
	goto ag
ah:
	m.StepsLeft = b - 1
	eu = Fn9301(m, c, i, y)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		j = v
		k = x
		l = y
		n = I
		o = i
		p = as
		q = c
		r = B
		s = C
		t = 5
		goto a
	}
	bY = eu
	goto ai
aj:
	au = bY
	goto ak
al:
	if au != 0 {
		P = au
		goto j
	}
	aV = i & 3
	if aV != 0 {
		P = aV
		goto j
	}
	aW = aV
	goto am
an:
	m.StepsLeft = b - 1
	Fn5526(m, D, i)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = v
		k = x
		l = y
		n = I
		o = i
		p = aW
		q = c
		r = B
		s = C
		t = 6
		goto a
	}
	goto ao
ap:
	av = i
	goto aq
ar:
	if av != 0 {
		ad = av
		goto k
	}
	aX = y & 3
	if aX != 0 {
		ad = aX
		goto k
	}
	aY = aX
	goto as
at:
	m.StepsLeft = b - 1
	Fn5526(m, D, y)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = v
		k = x
		l = y
		n = I
		o = aY
		p = P
		q = c
		r = B
		s = C
		t = 7
		goto a
	}
	goto au
av:
	bZ = x + 8
	aw = I + 2
	b0 = base.B2i32(aw < v)
	if aw < v {
		x = bZ
		bA = b0
		I = aw
		bB = ad
		bC = P
		goto Y
	}
	aZ = bZ
	a0 = b0
	a1 = aw
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn9335(m, c, ae, af, D)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = ae
		k = af
		l = ax
		n = ay
		o = az
		p = aA
		q = c
		r = B
		s = C
		t = 8
		goto a
	}
	goto az
aA:
	m.StepsLeft = b
	return
aC:
	eK = *(*int32)(unsafe.Add(a, _consts[64]))
	aB = eK
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4959(m, aB, 16863336, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = aB
		k = a2
		l = a3
		n = a4
		o = a5
		p = a6
		q = c
		r = a7
		s = a8
		t = 9
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cf = 0
	eP = m.G1
	if eP == 2 {
		goto by
	}
	ba = 12
	ch = cf
bz:
	eW = m.G1
	if eW == 2 {
		goto bA
	}
	ci = cf
bB:
	e3 = m.G1
	if e3 == 0 {
		goto bC
	}
	bb = ba
	bc = ch
bD:
	e6 = m.G1
	cj = 0
	if base.B2i32(e6 == cj)|base.B2i32(ci == cj) != 0 {
		goto bE
	}
bF:
	e8 = m.G1
	if e8 == 0 {
		goto bG
	}
bH:
	fi = m.G1
	if fi == 1 {
		j = b8
		k = b9
		l = ca
		n = a9
		o = cb
		p = cc
		q = c
		r = cd
		s = ce
		t = 10
		goto a
	}
	goto aJ
by:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cg)))
	eV = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ba = eU
	ch = eV
	goto bz
bI:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bb
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bc
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	goto bH
bA:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ci = e2
	goto bB
bC:
	e4 = m.G0
	aC = e4 - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a9
	e5 = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = e5
	bc = aC
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4959(m, bb, 16960390, bc)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto bI
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, b0, b1, b2, b3, b4, s, b5, b6, b7, b8, b9, ca, cb, cc, l int32
	var av, h, n, aU, F, Q, aV, cd, ce, cf, cg, ch, ci, cj, q, ck int32
	var aW, aw, cl, Y, ax, r, cm, aX, R, Z, cn, aY, ay, co, aZ, a0 int32
	var aa, cp, a1, a2, cq, cr, a3, e, a4, cs, a5, C, ab, ct, a6, ac int32
	var a7, az, aA, aB, aC, cu, cv, a8, cw, ad, cx, cy, a9, o, ba, ae int32
	var cz, af, cA, bb, S, ag, cB, bc, aD, cC, bd, be, ah, cD, bf, cE int32
	var cF, bg, f, bh, cG, aE, d, cH, ai, cI, bi, bj, bk, aF, aG, cJ int32
	var aH, cK, cL, cM, cN, cO, G, cP, cQ, cR, cS, cT, cU, aj, ak, aI int32
	var al, aJ, bl, cV, T, cW, cX, cY, cZ, c0, c1, c2, aK, c3, bm, aL int32
	var c4, c5, p, c6, c7, bn, U, c8, aM, aN, bo, c9, aO, bp, da, bq int32
	var db, dc, br, bs, bt, bu, dd, de, df, dg, dh, di, H, dj, dk, dl int32
	var bv, dm, bw, c, bx, dn, do, by, bz, am, an, dp, bA, dq, dr, ds int32
	var bB, ao, dt, bC, bD, du, dv, ap, dw, V, W, dx, dy, dz, bE, bF int32
	var aq, I, dA, bG, dB, dC, dD, bH, ar, dE, bI, bJ, dF, dG, J, dH int32
	var dI, dJ, bK, bL, as, K, dK, bM, dL, dM, dN, bN, at, dO, bO, bP int32
	var dP, dQ, L, dR, dS, bQ, dT, dU, X, bR, dV, dW, D, bS, dX, dY int32
	var bT, dZ, d0, bU, N, O, d1, aP, aQ, au, d2, aR, bV, bW, bX, i int32
	var j, k, g, d3, aS, aT, d4, d5, d6, d7, d8, bY, bZ, E, d9, t int32
	var u, v, w, x, y, z, A, ea, eb, ec, ed, ee, ef, B, eg, eh int32
	var ei int32
	_ = d5
	P = 0
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	l = l0
	av = l1
	h = l2
	n = l3
	aU = P
	F = P
	Q = P
	aV = P
r:
	cd = m.G1
	if cd == 2 {
		goto s
	}
	q = P
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	Y = av
	ax = aU
	r = aV
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	aa = Y
x:
	cp = m.G1
	a1 = 0
	if base.B2i32(cp == a1)|base.B2i32(q == a1) != 0 {
		goto y
	}
	a3 = l
z:
	e = a3
	a4 = aa
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	C = a4
	ab = ax
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	aB = ab
	aC = Q
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	ad = C
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	a9 = aC
I:
	o = ad
	ba = aB
	ae = a9
J:
	cz = m.G1
	if cz != 0 {
		goto K
	}
	af = base.B2i32(ae&18432 == 2048)
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	ah = af
N:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	bg = o
P:
	f = bg
	bh = ah
Q:
	cG = m.G1
	if cG == 0 {
		goto R
	}
	aE = bh
	d = ae
S:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	ai = aE
U:
	cI = m.G1
	if cI == 0 {
		goto V
	}
	aG = ai
W:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(q == 3) != 0 {
		goto X
	}
	bw = h
Y:
	c = bw
	bx = aG
Z:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
	am = bx
	an = F
ab:
	dp = m.G1
	if an != 0 {
		goto ac
	}
	bA = 1
ad:
	if bA != 0 {
		goto ae
	}
	ao = am
af:
	dt = m.G1
	if dt == 0 {
		goto ag
	}
	V = ao
	W = an
ah:
	dx = m.G1
	if dx == 0 {
		goto ai
	}
	aq = V
	I = W
aj:
	dA = m.G1
	if I != 0 {
		goto ak
	}
	bG = 1
al:
	if bG != 0 {
		goto am
	}
	ar = aq
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	as = ar
	K = I
ap:
	dK = m.G1
	if K != 0 {
		goto aq
	}
	bM = 1
ar:
	if bM != 0 {
		goto as
	}
	at = as
at:
	dO = m.G1
	if dO == 0 {
		goto au
	}
	i = c
	j = at
	k = K
	g = d
a:
	d3 = m.G1
	if d3 == 0 {
		goto av
	}
	aS = i
	aT = n
aw:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(q == 7) != 0 {
		goto ax
	}
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	bZ = g
aA:
	E = bZ
c:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 32
	b4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = b5
	av = cc
	h = b6
	n = b7
	aU = b8
	F = b9
	Q = ca
	aV = cb
	goto r
b:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = A
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 32
	m.StepsLeft = b
	return 0
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	q = cj
	goto t
u:
	aW = m.G0
	aw = aW - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = av
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = base.B2i32(cl&18432 == 2048)
	ax = aW
	r = aw
	goto v
w:
	if Y != 0 {
		e = l
		a4 = Y
		goto A
	}
	if l == 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	R = l + 4
d:
	Z = *(*int32)(unsafe.Add(a, uint32(R)))
	if Z == 0 {
		goto aC
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if cn&8220 != 0 {
		goto aD
	}
	aZ = Z
aE:
	a0 = aZ
aF:
	aa = a0
	goto x
f:
	switch l {
	case 0:
		R = 20116356
		goto d
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if l&1 != 0 {
		goto aI
	}
	aX = 20117852
aJ:
	R = aX
	goto d
aH:
	R = 20116352
	goto d
aG:
	R = 20116348
	goto d
aI:
	aX = 20116284
	goto aJ
aC:
	a0 = 0
	goto aF
aD:
	aY = Z
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if co&8220 != 0 {
		aY = ay
		goto aK
	}
	aZ = ay
	goto aE
y:
	a2 = 1
	m.StepsLeft = b - 1
	cq = Fn9395(m, aa, l, a2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == a2 {
		t = l
		u = aa
		v = h
		w = n
		x = ax
		y = F
		z = Q
		A = 0
		goto b
	}
	a3 = cq
	goto z
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = a5
	ab = base.B2i32(a5 == 0)
	goto C
D:
	if ab != 0 {
		az = ab
		aA = Q
		goto g
	}
	a6 = C & 3
	if a6 != 0 {
		az = a6
		aA = Q
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = base.B2i32(ac&31 == 5)
	if ac&31 == 5 {
		o = C
		ba = a7
		ae = ac
		goto J
	}
	az = a7
	aA = ac
g:
	aB = az
	aC = aA
	goto E
F:
	m.StepsLeft = b - 1
	cv = Fn7537(m, C, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cw = m.G1
	if cw == a8 {
		t = e
		u = C
		v = h
		w = n
		x = aB
		y = F
		z = aC
		A = a8
		goto b
	}
	ad = cv
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	a9 = cy
	goto I
K:
	af = ba
	goto L
M:
	if af != 0 {
		f = o
		bh = af
		goto Q
	}
	if o == 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	S = o + 4
e:
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if ag == 0 {
		goto aL
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if cB&8220 != 0 {
		goto aM
	}
	bd = ag
aN:
	be = bd
aO:
	ah = be
	goto N
h:
	switch o {
	case 0:
		S = 20116356
		goto e
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if o&1 != 0 {
		goto aR
	}
	bb = 20117852
aS:
	S = bb
	goto e
aQ:
	S = 20116352
	goto e
aP:
	S = 20116348
	goto e
aR:
	bb = 20116284
	goto aS
aL:
	be = 0
	goto aO
aM:
	bc = ag
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if cC&8220 != 0 {
		bc = aD
		goto aT
	}
	bd = aD
	goto aN
O:
	bf = 1
	m.StepsLeft = b - 1
	cE = Fn9395(m, ah, o, bf)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == bf {
		t = e
		u = o
		v = h
		w = n
		x = ah
		y = F
		z = ae
		A = 2
		goto b
	}
	bg = cE
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	aE = base.B2i32(h == 2)
	d = 0
	goto S
T:
	if aE != 0 {
		E = d
		goto c
	}
	ai = base.B2i32(h == 0)
	goto U
V:
	if ai != 0 {
		aF = ai
		goto i
	}
	bi = h & 3
	if bi != 0 {
		aF = bi
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = base.B2i32(bj&31 == 5)
	if bj&31 == 5 {
		c = h
		bx = bk
		goto Z
	}
	aF = bk
i:
	aG = aF
	goto W
X:
	aH = 0
	cK = m.G1
	if cK == 2 {
		goto aU
	}
	aj = h
	ak = 5
	aI = 16861417
	al = 3377
	aJ = aH
	bl = aH
aV:
	cV = m.G1
	if cV != 0 {
		goto aW
	}
	T = 2
aX:
	cW = m.G1
	if cW == 2 {
		goto aY
	}
	aK = aH
aZ:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(aK == bm) != 0 {
		goto a0
	}
	p = aJ
a1:
	c6 = m.G1
	if c6 == 0 {
		goto a2
	}
	aO = ak
	bp = T
a3:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aK == 1) != 0 {
		goto a4
	}
a5:
	dc = m.G1
	if dc == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		t = e
		u = f
		v = h
		w = n
		x = aG
		y = F
		z = d
		A = 3
		goto b
	}
	bw = bv
	goto Y
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bu
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bs
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bv = 0
	goto j
aU:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 24
	cO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aj = cP
	ak = cQ
	aI = cR
	al = cS
	aJ = cT
	bl = cU
	goto aV
aW:
	T = bl
	goto aX
aY:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aK = c2
	goto aZ
a0:
	aL = 0
	m.StepsLeft = b - 1
	c4 = Fn10917(m, aj, al, aL, aL)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		br = ak
		bs = T
		bt = aJ
		bu = aL
		goto k
	}
	p = c4
	goto a1
a2:
	switch p - 2 {
	case 0, 8:
		bo = T
		goto a7
	default:
	}
	if p == 0 {
		goto l
	}
	if p&3 != 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = T
	aN = c7 & 31
m:
	if aN != ak {
		goto a8
	}
	bo = p
a7:
	bv = bo
	goto j
a8:
	m.StepsLeft = b - 1
	c9 = Fn9870(m, al)
	a = m.M
	b = m.StepsLeft
	aO = c9
	bp = aM
	goto a3
l:
	bn = 1
	U = base.I32_rotl(p, int32(31))
	if base.B2i32(uint32(U) <= 5)&(int32(base.Ui32(int32(43))>>(uint(U)%32))&bn) == 0 {
		aM = U
		aN = p&bn | 20
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[47])))
	aM = U
	aN = c8
	goto m
a4:
	m.StepsLeft = b - 1
	Fn5025(m, aj, aI, aO, p)
	a = m.M
	b = m.StepsLeft
	bq = 1
	db = m.G1
	if db == bq {
		br = aO
		bs = bp
		bt = p
		bu = bq
		goto k
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	if c == 2 {
		E = d
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	by = 127
	bz = int32(uint32(do)>>22) & by
	am = bz
	an = base.B2i32(bz != by)
	goto ab
ac:
	bA = dp
	goto ad
ae:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(q == 4) != 0 {
		goto a9
	}
	bB = am
ba:
	ao = bB
	goto af
a9:
	m.StepsLeft = b - 1
	dr = Fn4484(m, e)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		t = e
		u = f
		v = c
		w = n
		x = am
		y = an
		z = d
		A = 4
		goto b
	}
	bB = dr
	goto ba
ag:
	bC = 0
	if ao < bC {
		ap = bC
		goto n
	}
	bD = ao & 16777215
	du = *(*int32)(unsafe.Add(a, _consts[68]))
	if du <= bD {
		ap = 0
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[69])))
	ap = dv
n:
	dw = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	V = ap
	W = base.B2i32(dw != 1)
	goto ah
ai:
	if W != 0 {
		i = c
		j = V
		k = W
		g = d
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(V+71))))
	if dy&1 != 0 {
		i = c
		j = V
		k = W
		g = d
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = 127
	bF = int32(uint32(dz)>>22) & bE
	aq = bF
	I = base.B2i32(bF != bE)
	goto aj
ak:
	bG = dA
	goto al
am:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 5) != 0 {
		goto bb
	}
	bH = aq
bc:
	ar = bH
	goto an
bb:
	m.StepsLeft = b - 1
	dC = Fn4484(m, f)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		t = e
		u = f
		v = c
		w = n
		x = aq
		y = I
		z = d
		A = 5
		goto b
	}
	bH = dC
	goto bc
ao:
	bI = 0
	if ar < bI {
		J = bI
		goto o
	}
	bJ = ar & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[68]))
	if dF <= bJ {
		J = 0
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bJ<<4)+uint32(_consts[69])))
	J = dG
o:
	dH = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if dH != 1 {
		i = c
		j = J
		k = I
		g = d
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(J+71))))
	if dI&1 != 0 {
		i = c
		j = J
		k = I
		g = d
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 127
	bL = int32(uint32(dJ)>>22) & bK
	as = bL
	K = base.B2i32(bL != bK)
	goto ap
aq:
	bM = dK
	goto ar
as:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 6) != 0 {
		goto bd
	}
	bN = as
be:
	at = bN
	goto at
bd:
	m.StepsLeft = b - 1
	dM = Fn4484(m, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		t = e
		u = f
		v = c
		w = n
		x = as
		y = K
		z = d
		A = 6
		goto b
	}
	bN = dM
	goto be
au:
	bO = 0
	if at < bO {
		L = bO
		goto p
	}
	bP = at & 16777215
	dP = *(*int32)(unsafe.Add(a, _consts[68]))
	if dP <= bP {
		L = 0
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[69])))
	L = dQ
p:
	dR = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dR != 1 {
		i = c
		j = L
		k = K
		g = d
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(L+71))))
	if dS&1 != 0 {
		i = c
		j = L
		k = K
		g = d
		goto a
	}
	bQ = e + 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dT&32 != 0 {
		goto bf
	}
	X = bQ
bg:
	bR = f + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dV&32 != 0 {
		goto bh
	}
	D = bR
bi:
	bS = c + 16
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dX&32 != 0 {
		goto bj
	}
	bT = bS
bk:
	dZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if dZ != 1 {
		i = c
		j = X
		k = D
		g = d
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if d0 != 1 {
		i = c
		j = X
		k = D
		g = d
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bU == 0 {
		E = d
		goto c
	}
	if 1 < bU {
		E = d
		goto c
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if N < 0 {
		i = N
		j = X
		k = D
		g = d
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	d1 = base.B2i32(O < 0)
	if O < 0 {
		i = N
		j = O
		k = D
		g = d1
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if base.I32_extend8_s(aP) < 0 {
		i = N
		j = O
		k = D
		g = aP
		goto a
	}
	aQ = 255
	au = aP & aQ
	d2 = base.B2i32(uint32(au) < uint32(N&aQ))
	if d2 == 0 {
		goto bl
	}
bm:
	aR = 0
	if au == O&255 {
		goto bn
	}
	bV = aR
bo:
	if uint32(au) < uint32(N&aQ) {
		goto bp
	}
	bW = bV
bq:
	if n&-3 != 0 {
		goto br
	}
	bX = bW
bs:
	E = bX
	goto c
bf:
	dU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	X = dU
	goto bg
bh:
	dW = *(*int32)(unsafe.Add(a, uint32(bR)))
	D = dW
	goto bi
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = dY
	goto bk
bl:
	if uint32(au) < uint32(O&255) {
		E = 6
		goto c
	}
	goto bm
bn:
	bV = 6
	goto bo
bp:
	bW = aR
	goto bq
br:
	bX = aR
	goto bs
av:
	aS = base.B2i32(n&-3 != 0)
	aT = r + 8
	goto aw
ax:
	m.StepsLeft = b - 1
	d5 = Fn9540(m, e, f, aS, 4375, aT)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		t = e
		u = f
		v = aS
		w = aT
		x = j
		y = k
		z = g
		A = 7
		goto b
	}
	goto ay
az:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d8 == 2 {
		goto bt
	}
	bY = 0
bu:
	bZ = bY
	goto aA
bt:
	bY = 6
	goto bu
aB:
	m.G0 = r + 16
	m.StepsLeft = b
	return E
}
func Fn9692(m *base.Module, l0 int32, l1 int32) int32 {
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
	aH = 16861417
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
	dq = Fn10917(m, ak, am, aK, aK)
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
	dv = Fn9870(m, am)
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
	du = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[47])))
	aL = W
	aM = du
	goto l
a1:
	m.StepsLeft = b - 1
	Fn5025(m, ak, aH, aN, r)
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
	aP = 16861417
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
	d6 = Fn10917(m, ao, aq, aS, aS)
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
	eb = Fn9870(m, aq)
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
	ea = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[47])))
	aT = Z
	aU = ea
	goto p
bg:
	m.StepsLeft = b - 1
	Fn5025(m, ao, aP, aV, s)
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
	eK = Fn8656(m, as, aY, aZ, a0, b0, b1)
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
	J = *(*int32)(unsafe.Add(a, _consts[45]))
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
	fn = Fn9505(m, c, L, av)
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
	Fn9485(m, ac, c)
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
	ft = Fn9551(m, c, v, cd, cd)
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
	fA = Fn9505(m, c, 0, P)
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
	Fn9485(m, t, c)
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
	fH = Fn9505(m, c, A, B)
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
	Fn9485(m, C, c)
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
	fN = Fn3889(m, 3, aw)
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
	fT = Fn9425(m, ay, n)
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
	fZ = Fn9388(m, az, ci, ci, ah)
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
	gh = Fn4484(m, aA)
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
	gk = Fn4516(m, a8, ba)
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
	gB = Fn9388(m, aB, cp, cp, Q)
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
	gT = Fn4484(m, aC)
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
	gW = Fn4516(m, bb, bd)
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
	ha = Fn3889(m, 3, p)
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
	Fn4989(m, 16891487, cF)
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
	hz = Fn5003(m, ai)
	a = m.M
	b = m.StepsLeft
	bm = hz
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5002(m, ai, bm, bk)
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
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cb = Fn4529(m, y, z, Y, K)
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
	ck = Fn9769(m, ad, K)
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
	cH = *(*int32)(unsafe.Add(a, _consts[49]))
	ah = cH
	goto aC
aD:
	ax = 1
	m.StepsLeft = b - 1
	cJ = Fn4097(m, ah, ax, ax)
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
	dg = *(*int32)(unsafe.Add(a, _consts[70]))
	aj = dg
	goto aQ
aR:
	m.StepsLeft = b - 1
	di = Fn5522(m, aj, 8, 40)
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
	dN = *(*int32)(unsafe.Add(a, _consts[70]))
	al = dN
	goto a0
a1:
	m.StepsLeft = b - 1
	dP = Fn5522(m, al, 8, 40)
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
	d9 = Fn5894(m, o, h)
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
	ed = Fn5910(m, C, h, bx)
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
	eh = Fn9769(m, ap, K)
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
func Fn10357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cJ = Fn5695(m, 8)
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
	c2 = Fn5695(m, 48)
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
	c5 = Fn5695(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 19474048
	*(*int64)(unsafe.Add(a, uint32(A))) = 770
	bo = A
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	goto y
z:
	m.StepsLeft = b - 1
	Fn9307(m, B, s, 0)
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
	dm = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bu = *(*int32)(unsafe.Add(a, _consts[43]))
	bv = *(*int32)(unsafe.Add(a, _consts[42]))
	if bv != 0 {
		W = bv
		goto g
	}
	m.StepsLeft = b - 1
	bw = Fn10996(m)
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
	bD = *(*int32)(unsafe.Add(a, _consts[42]))
	if bD != 0 {
		aF = bD
		goto h
	}
	m.StepsLeft = b - 1
	bE = Fn10996(m)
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
	Fn11339(m, aG, Y, aH, aH, V)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[71]))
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
	d4 = Fn9298(m, aa, I, p)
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
	ea = Fn9298(m, J, d, ac)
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
	Fn9307(m, ad, d, K)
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
	Fn5720(m, f, 8)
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
	aM = 4811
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
	eF = Fn9318(m, aL, 4364, aP, aN, aP)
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
	Fn5720(m, f, 8)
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
	eW = *(*int32)(unsafe.Add(a, _consts[42]))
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
	u = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn9966(m, u, b1)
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
	Fn9948(m, u+40)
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
	Fn5720(m, aX, 8)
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
	e7 = Fn9298(m, O, aj, E)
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
	fd = Fn9298(m, am, d, an)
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
	fn = Fn9298(m, a4, ar, as)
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
	Fn5720(m, fr, int32(int64(ch)+int64(int32(12)<<(uint(a7)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, a6, 24)
	a = m.M
	b = m.StepsLeft
	goto aQ
bM:
	fs = *(*int32)(unsafe.Add(a, uint32(a7<<3)+uint32(_consts[67])))
	ch = fs << 2
	goto bN
aS:
	m.G0 = c + 32
	m.StepsLeft = b
	return ci
}
func Fn10373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d0, d1, d2, d3, d4, e, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, d, W, R, aB, a6, cb, cc, X, Y int32
	var a7, a8, Z, aa, ab, ac, ad, el, em, en, eo, ep, eq, er, g, es int32
	var et, cd, S, h, eu, ce, ev, a9, ae, T, ew, cf, ao, ex, ey, ez int32
	var eA, eB, ap, eC, eD, eE, eF, eG, aC, cg, ch, ci, cj, eH, eI, eJ int32
	var eK, eL, eM, eN, aD, eO, eP, ck, cl, cm, ba, eQ, eR, aq, ar, as int32
	var aE, eS, cn, aF, eT, co, eU, eV, at, eW, cp, af, cq, eX, cr, aG int32
	var eY, eZ, cs, e0, ag, e1, bb, e2, aH, e3, e4, bc, e5, e6, ct, e7 int32
	var bd, be, bf, bg, e8, e9, fa, fb, fc, fd, au, fe, ff, fg, cu, fh int32
	var ah, fi, fj, fk, fl, fm, fn, fo, cv, fp, fq, av, aw, fr, fs, ft int32
	var fu, fv, fw, fx, bh, fy, cw, fz, cx, cy, fA, fB, bi, fC, aI, fD int32
	var fE, bj, fF, fG, cz, fH, cA, fI, cB, cC, cD, fJ, fK, fL, fM, fN int32
	var fO, cE, fP, fQ, fR, bk, cF, fS, bl, fT, L, bm, bn, bo, fU, cG int32
	var fV, fW, fX, fY, fZ, cH, f0, f1, aJ, cI, f2, bp, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, cJ, gb, gc, bq, gd, cK, ge, gf, br, gg, gh, gi int32
	var gj, gk, gl, cL, gm, gn, gp, cM, gq, aK, gr, bs, bt, bu, bv, gs int32
	var aL, gt, gu, gv, gw, gx, aM, gy, gz, gA, gB, H, cN, cO, bw, gC int32
	var gD, gE, gF, gG, gH, gI, bx, gJ, gK, cP, cQ, aN, by, gL, cR, bz int32
	var gM, cS, gN, gO, bA, gP, cT, gQ, gR, gS, gT, cU, aO, bB, bC, gU int32
	var gV, cV, gW, bD, gX, gY, cW, cX, cY, cZ, gZ, g0, g1, g2, g3, g4 int32
	var aP, g5, g6, g7, c0, g8, c1, c, aQ, aR, i, g9, aS, ha, hb, c2 int32
	var hc, c3, c4, c5, c6, B, A, C, N, O, bE, bF, bG, G, ai, aj int32
	var hd, aT, he, hf, hg, hh, hi, bH, hj, hk, hl, D, c7, c8, hm, hn int32
	var ho, hp, hq, hr, hs, c9, ht, da, aU, bI, db, hu, dc, dd, bJ, aV int32
	var hv, de, bK, hw, df, hx, hy, bL, hz, hA, hB, hC, dg, dh, ak, bM int32
	var hD, di, hE, bN, dj, hF, hG, hH, hI, hJ, hK, hL, hM, hN, bO, hO int32
	var hP, hQ, ax, hR, bP, hS, dk, dl, U, E, aW, hT, dm, bQ, hU, hV int32
	var dn, hW, do, hX, hY, dp, ay, bR, hZ, aX, h0, h1, h2, h3, h4, bS int32
	var h5, h6, h7, F, dq, dr, h8, h9, ia, ib, ic, id, ie, ds, ig, dt int32
	var aY, bT, du, ih, dv, dw, bU, aZ, ii, dx, bV, ij, dy, ik, il, bW int32
	var im, in, io, ip, dz, dA, al, bX, iq, dB, ir, bY, dC, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, bZ, iB, iC, iD, az, iE, I, iF, dD, a0 int32
	var J, a1, P, K, iG, iH, iI, Q, iJ, dE, a2, iK, iL, a3, a4, iM int32
	var iN, iO, dF, iP, dG, iQ, dH, dI, dJ, dK, am, iR, iS, iT, V, aA int32
	var iU, iV, iW, iX, iY, an, iZ, b0, dL, dM, dN, dO, dP, i0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, i1, i2, a5, i3, i4, i5, dQ, dR, dS, dT int32
	var b9, dU, dV, dW, dX, i6, i7, i8, i9, ja, jb, jc, jd, ca, je, jf int32
	var jg, jh, ji, jj, jk, jl, dY, jm, jn, jo, jp, jq, jr, js, dZ, jt int32
	var ju, jv, jw, jx, jy, jz, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, jA, jB, jC, jD, jE, jF, f, jG, jH, jI int32
	z = 0
	d0 = m.G1
	if d0 == 2 {
		goto o
	}
	d = l0
	W = l1
	R = l2
	aB = l3
	a6 = l4
	cb = z
	cc = z
	X = z
	Y = z
	a7 = z
	a8 = z
	Z = z
	aa = z
	ab = z
	ac = z
	ad = z
p:
	el = m.G1
	if el == 2 {
		goto q
	}
	g = z
r:
	es = m.G1
	if es == 0 {
		goto s
	}
	S = cb
	h = cc
t:
	eu = m.G1
	if eu == 0 {
		goto u
	}
	a9 = aB
	ae = a7
	T = a8
v:
	ew = m.G1
	cf = 0
	if base.B2i32(ew == cf)|base.B2i32(g == cf) != 0 {
		goto w
	}
	ah = a9
x:
	fi = m.G1
	if fi|T == 0 {
		goto y
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	bl = S
A:
	fT = m.G1
	if fT == 0 {
		c = ah
		aQ = bl
		aR = ae
		i = T
		goto f
	}
	L = ah
	bm = bl
	bn = ae
	bo = T
B:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aK = bo
D:
	gr = m.G1
	if gr == 0 {
		goto E
	}
	bu = bm
	bv = bn
F:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	c1 = bv
H:
	c = L
	aQ = bu
	aR = c1
	i = aK
f:
	g9 = m.G1
	if g9 == 0 {
		goto I
	}
	c5 = aQ
	c6 = X
	B = Z
	A = ab
	C = ac
J:
	N = W
	O = R
	bE = c5
	bF = c6
	bG = Y
	G = aR
	ai = aa
	aj = ad
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	bP = bE
M:
	hS = m.G1
	if hS == 0 {
		goto N
	}
	U = bP
	E = bF
	aW = bG
O:
	hT = m.G1
	if hT == 0 {
		goto P
	}
	bQ = aW
Q:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	dn = bQ
T:
	hW = m.G1
	if hW == 0 {
		goto U
	}
	ay = U
	bR = dn
V:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	I = ai
X:
	iF = m.G1
	if iF == 0 {
		goto Y
	}
	a0 = N
	J = O
	a1 = ay
	P = bR
	K = aj
Z:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	Q = a1
ab:
	iJ = m.G1
	if iJ == 0 {
		goto ac
	}
	a2 = a0
ad:
	iK = m.G1
	if iK == 0 {
		goto ae
	}
	a3 = a2
	a4 = G
af:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
	dF = a3
ah:
	iP = m.G1
	if iP == 0 {
		goto ai
	}
	dI = dF
	dJ = a4
aj:
	dK = dI
	am = dJ
ak:
	iR = m.G1
	if iR == 0 {
		goto al
	}
	V = dK
	aA = E
am:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
	an = aA
aq:
	iZ = m.G1
	if iZ == 0 {
		goto ar
	}
	dN = J
	dO = Q
	dP = P
as:
	i0 = m.G1
	if i0 == 0 {
		goto at
	}
	b1 = V
	b2 = dN
	b3 = dO
	b4 = an
	b5 = dP
	b6 = am
	b7 = I
	b8 = K
au:
	i1 = m.G1
	if i1 == 0 {
		goto av
	}
	a5 = d
aw:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 11) != 0 {
		goto ax
	}
ay:
	i5 = m.G1
	if i5 == 0 {
		goto az
	}
	dQ = a5
	dR = b1
	dS = b2
	dT = b3
	b9 = b4
	dU = b5
	dV = b6
	dW = b7
	dX = b8
aA:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 12) != 0 {
		goto aB
	}
aC:
	jz = m.G1
	if jz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + -64
	d4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = d5
	W = ek
	R = d6
	aB = d7
	a6 = d8
	cb = d9
	cc = ea
	X = eb
	Y = ec
	a7 = ed
	a8 = ee
	Z = ef
	aa = ei
	ab = eg
	ac = eh
	ad = ej
	goto p
a:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = y
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = x
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - -64
	m.StepsLeft = b
	return 0
q:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	g = er
	goto r
s:
	et = m.G0
	cd = et - 16
	m.G0 = cd
	S = base.B2i32(aB != 2)
	h = cd
	goto t
u:
	if S != 0 {
		L = aB
		bm = S
		bn = a7
		bo = a8
		goto B
	}
	ce = d + 104
	ev = *(*int32)(unsafe.Add(a, uint32(ce)))
	a9 = ce
	ae = 1048576
	T = ev
	goto v
w:
	ao = 0
	ex = m.G1
	if ex == 2 {
		goto aE
	}
	aC = R
	cg = ao
	ch = ao
	ci = ao
	cj = ao
aF:
	eH = m.G1
	if eH == 2 {
		goto aG
	}
	aD = ao
aH:
	eO = m.G1
	if eO == 0 {
		goto aI
	}
	aq = cg
	ar = ch
	as = ci
	aE = cj
aJ:
	eS = m.G1
	if eS == 0 {
		goto aK
	}
	aF = aC
aL:
	eT = m.G1
	co = 0
	if base.B2i32(eT == co)|base.B2i32(aD == co) != 0 {
		goto aM
	}
	at = aq
aN:
	eW = m.G1
	if eW == 0 {
		goto aO
	}
	af = aF
	cq = at
aP:
	eX = m.G1
	if eX == 0 {
		goto aQ
	}
	aG = cq
aR:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aD == 1) != 0 {
		goto aS
	}
	ag = aG
aT:
	e1 = m.G1
	if e1 == 0 {
		goto aU
	}
	bb = ar
aV:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aD == 2) != 0 {
		goto aW
	}
	bc = af
aX:
	e5 = m.G1
	if e5 == 0 {
		goto aY
	}
aZ:
	ct = ag
a0:
	e7 = m.G1
	if e7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fh = m.G1
	if fh == 1 {
		j = d
		k = W
		l = R
		n = a9
		o = S
		p = X
		q = Y
		r = ae
		s = T
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 0
		goto a
	}
	ah = cu
	goto x
aE:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 20
	eB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aC = eC
	cg = eG
	ch = eD
	ci = eE
	cj = eF
	goto aF
g:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bg
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = aE
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	cu = 0
	goto i
aG:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aD = eN
	goto aH
aI:
	eP = m.G0
	ck = eP - 16
	m.G0 = ck
	cl = aC + 17
	cm = 24
	if uint32(cm) < uint32(cl) {
		goto a2
	}
	ba = cm
a3:
	m.StepsLeft = b - 1
	eQ = Fn5675(m, ba)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = base.B2i32(eQ == 0)
	ar = ba
	as = ck
	aE = eR
	goto aJ
a2:
	ba = cl
	goto a3
aK:
	if aq != 0 {
		af = aC
		cq = aq
		goto aP
	}
	m.StepsLeft = b - 1
	cn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cn
	aF = cn
	goto aL
aM:
	m.StepsLeft = b - 1
	eU = Fn5521(m, aF, aE, 5, ar)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bd = aF
		be = aq
		bf = ar
		bg = 0
		goto g
	}
	at = eU
	goto aN
aO:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(at+16))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(at+12))) = cp
	ct = at
	goto a0
aQ:
	m.StepsLeft = b - 1
	cr = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cr
	aG = cr
	goto aR
aS:
	m.StepsLeft = b - 1
	eZ = Fn5521(m, aG, aE, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cs = 1
	e0 = m.G1
	if e0 == cs {
		bd = af
		be = aG
		bf = ar
		bg = cs
		goto g
	}
	ag = eZ
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ag+20))) = af
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = 0
	bb = ag + 16
	goto aV
aW:
	aH = 1
	m.StepsLeft = b - 1
	e3 = Fn5723(m, aH, af, aH, aH)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == aH {
		bd = af
		be = ag
		bf = bb
		bg = 2
		goto g
	}
	bc = e3
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(e6)
	goto aZ
a1:
	m.G0 = as + 16
	cu = ct
	goto i
y:
	c = ah
	aQ = S
	aR = ae
	i = 0
	goto f
z:
	fk = m.G1
	if fk == 2 {
		goto a4
	}
	av = ah
	aw = T
a5:
	fr = m.G1
	if fr == 2 {
		goto a6
	}
	bh = 0
a7:
	fy = m.G1
	if aw != 0 {
		goto a8
	}
	cw = 1
a9:
	if cw != 0 {
		goto ba
	}
	aI = av
bb:
	fD = m.G1
	if fD == 0 {
		goto bc
	}
	bj = aw
bd:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(bh == 1) != 0 {
		goto be
	}
	cA = aI
bf:
	fI = m.G1
	if fI == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = 1
	fS = m.G1
	if fS == cF {
		j = d
		k = W
		l = R
		n = ah
		o = S
		p = X
		q = Y
		r = ae
		s = T
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = cF
		goto a
	}
	bl = bk
	goto A
a4:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(cv)))
	fq = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	av = fp
	aw = fq
	goto a5
j:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = cD
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	bk = 0
	goto h
a6:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bh = fx
	goto a7
a8:
	cw = fy
	goto a9
ba:
	fz = m.G1
	cx = 0
	if base.B2i32(fz == cx)|base.B2i32(bh == cx) != 0 {
		goto bh
	}
	bi = av
bi:
	fC = m.G1
	if fC == 0 {
		goto bj
	}
	aI = bi
	goto bb
bh:
	cy = 0
	m.StepsLeft = b - 1
	fA = Fn4516(m, av, cy)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cB = av
		cC = aw
		cD = cy
		goto j
	}
	bi = fA
	goto bi
bj:
	bk = bi
	goto h
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(aw+68)))
	bj = fE & 16777215
	goto bd
be:
	m.StepsLeft = b - 1
	fG = Fn4516(m, aI, bj)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fH = m.G1
	if fH == cz {
		cB = aI
		cC = bj
		cD = cz
		goto j
	}
	cA = fG
	goto bf
bg:
	bk = cA
	goto h
C:
	cG = 0
	fV = m.G1
	if fV == 2 {
		goto bk
	}
	aJ = L
	cI = cG
bl:
	f2 = m.G1
	if f2 != 0 {
		goto bm
	}
	bp = 0
bn:
	f3 = m.G1
	f4 = m.G1
	if f4 == 2 {
		goto bo
	}
	cJ = cG
bp:
	if base.B2i32(f3 == 0)|base.B2i32(cJ == 0) != 0 {
		goto bq
	}
	bq = aJ
br:
	gd = m.G1
	if gd == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gq = m.G1
	if gq == 1 {
		j = d
		k = W
		l = R
		n = L
		o = bm
		p = X
		q = Y
		r = bn
		s = bo
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 2
		goto a
	}
	aK = cM
	goto D
bt:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bp
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	cM = 0
	goto k
bk:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 8
	fZ = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	aJ = f0
	cI = f1
	goto bl
bm:
	bp = cI
	goto bn
bo:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cJ = ga
	goto bp
bq:
	m.StepsLeft = b - 1
	gb = Fn4484(m, aJ)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bt
	}
	bq = gb
	goto br
bs:
	if bq < 0 {
		br = bp
		goto l
	}
	cK = bq & 16777215
	ge = *(*int32)(unsafe.Add(a, _consts[68]))
	if ge <= cK {
		br = 0
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cK<<4)+uint32(_consts[69])))
	br = gf
l:
	cM = br
	goto k
E:
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = bs & 3145728
	if bt != 0 {
		c = L
		aQ = bs
		aR = bt
		i = aK
		goto f
	}
	bu = bs
	bv = bt
	goto F
G:
	aL = 0
	gt = m.G1
	if gt == 2 {
		goto bu
	}
	H = L
	cN = aL
	cO = aL
	bw = aL
bv:
	gC = m.G1
	if gC == 2 {
		goto bw
	}
	bx = aL
bx:
	gJ = m.G1
	if gJ == 0 {
		goto by
	}
	aN = cN
	by = cO
bz:
	gL = m.G1
	if aN != 0 {
		goto bA
	}
	cR = 1
bB:
	bz = 0
	gM = m.G1
	if base.B2i32(gM == bz)|base.B2i32(bx == bz) != 0 {
		goto bC
	}
	cS = bz
bD:
	if cS != 0 {
		goto bE
	}
	bA = by
bF:
	gP = m.G1
	if gP == 0 {
		goto bG
	}
	aO = aN
	bB = bA
	bC = bw
bH:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bx == 1) != 0 {
		goto bI
	}
	bD = aO
bJ:
	gX = m.G1
	if gX == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g8 = m.G1
	if g8 == 1 {
		j = d
		k = W
		l = R
		n = L
		o = bu
		p = X
		q = Y
		r = bv
		s = aK
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 3
		goto a
	}
	c1 = c0
	goto H
bu:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(aM)))
	gz = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	H = gy
	cN = gB
	cO = gz
	bw = gA
	goto bv
n:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = cZ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = H
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cY
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 16
	c0 = 0
	goto m
bw:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bx = gI
	goto bx
by:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	cP = 127
	cQ = int32(uint32(gK)>>22) & cP
	aN = base.B2i32(cQ != cP)
	by = cQ
	goto bz
bA:
	cR = gL
	goto bB
bC:
	cS = cR
	goto bD
bE:
	m.StepsLeft = b - 1
	gN = Fn4484(m, H)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cW = aN
		cX = by
		cY = bw
		cZ = 0
		goto n
	}
	bA = gN
	goto bF
bG:
	cT = H + 16
	m.StepsLeft = b - 1
	gQ = Fn4491(m, bA)
	a = m.M
	b = m.StepsLeft
	gR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gS&32 != 0 {
		goto bL
	}
	cU = cT
bM:
	aO = cU
	bB = gQ
	bC = gR
	goto bH
bL:
	gT = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = gT
	goto bM
bI:
	m.StepsLeft = b - 1
	gV = Fn9407(m, aO, bC, bB)
	a = m.M
	b = m.StepsLeft
	cV = 1
	gW = m.G1
	if gW == cV {
		cW = aO
		cX = bB
		cY = bC
		cZ = cV
		goto n
	}
	bD = gV
	goto bJ
bK:
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gY&-3145729 | bD
	c0 = bD
	goto m
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d+68)))
	ha = base.B2i32(aS == 0)
	if aS == 0 {
		goto bN
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aS)))
	c2 = hb + 40
	hc = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = c2
	c4 = hc
bO:
	c5 = c3
	c6 = aS
	B = c4
	A = c + 16
	C = c + 12
	goto J
bN:
	c3 = ha
	c4 = 1
	goto bO
L:
	aT = 0
	he = m.G1
	if he == 2 {
		goto bP
	}
	D = c
	c7 = aT
	c8 = aT
bQ:
	hm = m.G1
	if hm == 2 {
		goto bR
	}
	c9 = aT
bS:
	ht = m.G1
	if ht == 0 {
		goto bT
	}
	aU = c7
	bI = c8
	db = aT
bU:
	hu = m.G1
	if hu == 0 {
		goto bV
	}
	bJ = aU
	aV = bI
bW:
	hv = m.G1
	if aV != 0 {
		goto bX
	}
	de = 1
bY:
	bK = 0
	hw = m.G1
	if base.B2i32(hw == bK)|base.B2i32(c9 == bK) != 0 {
		goto bZ
	}
	df = bK
b0:
	if df != 0 {
		goto b1
	}
	bL = bJ
b2:
	hz = m.G1
	if hz == 0 {
		goto b3
	}
	dg = bL
	dh = aV
b4:
	ak = dg
	bM = dh
b5:
	hD = m.G1
	if hD == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hR = m.G1
	if hR == 1 {
		j = d
		k = N
		l = O
		n = c
		o = bE
		p = bF
		q = bG
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 4
		goto a
	}
	bP = ax
	goto M
bP:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bH)))
	hk = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	D = hj
	c7 = hk
	c8 = hl
	goto bQ
b7:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = D
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = aV
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	ax = 0
	goto b
bR:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	c9 = hs
	goto bS
bT:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = da
	bI = -17
	db = base.B2i32(uint32(da&532676608) < 12582912)
	goto bU
bV:
	if db != 0 {
		ak = aU
		bM = bI
		goto b5
	}
	dc = 127
	dd = int32(uint32(aU)>>22) & dc
	bJ = dd
	aV = base.B2i32(dd != dc)
	goto bW
bX:
	de = hv
	goto bY
bZ:
	df = de
	goto b0
b1:
	m.StepsLeft = b - 1
	hx = Fn4484(m, D)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto b7
	}
	bL = hx
	goto b2
b3:
	m.StepsLeft = b - 1
	hA = Fn4491(m, bL)
	a = m.M
	b = m.StepsLeft
	hB = *(*int32)(unsafe.Add(a, uint32(hA+12)))
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	dg = hC
	dh = -16 - hB
	goto b4
b6:
	if ak&8192 == 0 {
		goto b8
	}
	if ak&1073745920 != 0 {
		goto b9
	}
	hH = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ax = hH
	goto b
b8:
	if D == 0 {
		goto d
	}
	if D&3 != 0 {
		goto d
	}
	if ak&31 != 26 {
		goto d
	}
	if ak&118810 == 53274 {
		goto d
	}
	if ak&131072 != 0 {
		goto ca
	}
	di = 1610612736
cb:
	bN = di
cc:
	dj = 66584576
	if bN&dj != dj {
		goto cd
	}
	m.StepsLeft = b - 1
	hF = Fn5517(m, D)
	a = m.M
	b = m.StepsLeft
	ax = hF + bM
	goto b
d:
	hE = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bN = hE
	goto cc
ca:
	di = 1879048193
	goto cb
cd:
	ax = bM + (int32(uint32(bN)>>17)&508 + 12)
	goto b
b9:
	hG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ax = hG
	goto b
N:
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	dl = O + B
	U = dl
	E = dk
	aW = base.B2i32(uint32(dl) <= uint32(bP-dk))
	goto O
P:
	if aW != 0 {
		dn = aW
		goto T
	}
	dm = base.B2i32(U+E < 0)
	if U+E < 0 {
		b1 = N
		b2 = O
		b3 = U
		b4 = E
		b5 = dm
		b6 = G
		b7 = ai
		b8 = aj
		goto au
	}
	bQ = dm
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9486(m, c, U)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		j = d
		k = N
		l = O
		n = c
		o = U
		p = E
		q = bQ
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 5
		goto a
	}
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hX = base.B2i32(do&32 == 0)
	if do&32 == 0 {
		goto ce
	}
	hY = *(*int32)(unsafe.Add(a, uint32(A)))
	dp = hY
cf:
	ay = dp
	bR = hX
	goto V
ce:
	dp = A
	goto cf
W:
	aX = 0
	h0 = m.G1
	if h0 == 2 {
		goto cg
	}
	F = c
	dq = aX
	dr = aX
ch:
	h8 = m.G1
	if h8 == 2 {
		goto ci
	}
	ds = aX
cj:
	ig = m.G1
	if ig == 0 {
		goto ck
	}
	aY = dq
	bT = dr
	du = aX
cl:
	ih = m.G1
	if ih == 0 {
		goto cm
	}
	bU = aY
	aZ = bT
cn:
	ii = m.G1
	if aZ != 0 {
		goto co
	}
	dx = 1
cp:
	bV = 0
	ij = m.G1
	if base.B2i32(ij == bV)|base.B2i32(ds == bV) != 0 {
		goto cq
	}
	dy = bV
cr:
	if dy != 0 {
		goto cs
	}
	bW = bU
ct:
	im = m.G1
	if im == 0 {
		goto cu
	}
	dz = bW
	dA = aZ
cv:
	al = dz
	bX = dA
cw:
	iq = m.G1
	if iq == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iE = m.G1
	if iE == 1 {
		j = d
		k = N
		l = O
		n = c
		o = ay
		p = E
		q = bR
		r = G
		s = i
		t = B
		u = ai
		v = A
		w = C
		x = aj
		y = 6
		goto a
	}
	I = az
	goto X
cg:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	F = h5
	dq = h6
	dr = h7
	goto ch
cy:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = F
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aZ
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 12
	az = 0
	goto c
ci:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ds = ie
	goto cj
ck:
	dt = *(*int32)(unsafe.Add(a, uint32(F)))
	aY = dt
	bT = -17
	du = base.B2i32(uint32(dt&532676608) < 12582912)
	goto cl
cm:
	if du != 0 {
		al = aY
		bX = bT
		goto cw
	}
	dv = 127
	dw = int32(uint32(aY)>>22) & dv
	bU = dw
	aZ = base.B2i32(dw != dv)
	goto cn
co:
	dx = ii
	goto cp
cq:
	dy = dx
	goto cr
cs:
	m.StepsLeft = b - 1
	ik = Fn4484(m, F)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		goto cy
	}
	bW = ik
	goto ct
cu:
	m.StepsLeft = b - 1
	in = Fn4491(m, bW)
	a = m.M
	b = m.StepsLeft
	io = *(*int32)(unsafe.Add(a, uint32(in+12)))
	ip = *(*int32)(unsafe.Add(a, uint32(F)))
	dz = ip
	dA = -16 - io
	goto cv
cx:
	if al&8192 == 0 {
		goto cz
	}
	if al&1073745920 != 0 {
		goto cA
	}
	iu = *(*int32)(unsafe.Add(a, uint32(F+20)))
	az = iu
	goto c
cz:
	if F == 0 {
		goto e
	}
	if F&3 != 0 {
		goto e
	}
	if al&31 != 26 {
		goto e
	}
	if al&118810 == 53274 {
		goto e
	}
	if al&131072 != 0 {
		goto cB
	}
	dB = 1610612736
cC:
	bY = dB
cD:
	dC = 66584576
	if bY&dC != dC {
		goto cE
	}
	m.StepsLeft = b - 1
	is = Fn5517(m, F)
	a = m.M
	b = m.StepsLeft
	az = is + bX
	goto c
e:
	ir = *(*int32)(unsafe.Add(a, uint32(F+8)))
	bY = ir
	goto cD
cB:
	dB = 1879048193
	goto cC
cE:
	az = bX + (int32(uint32(bY)>>17)&508 + 12)
	goto c
cA:
	it = *(*int32)(unsafe.Add(a, uint32(F+12)))
	az = it
	goto c
Y:
	dD = ay + E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dD
	a0 = h + 8
	J = N + O
	a1 = ay + I
	P = dD
	K = h + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	iH = Fn10362(m, d, K, J, a0, a1, a6)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		j = d
		k = a0
		l = J
		n = c
		o = a1
		p = E
		q = P
		r = G
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 7
		goto a
	}
	Q = iH
	goto ab
ac:
	dE = 1
	a2 = base.B2i32(uint32(dE) < uint32(base.I32_rotl(G, int32(12))-dE))
	goto ad
ae:
	if a2 != 0 {
		dK = a2
		am = G
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	iL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = iL
	a4 = h + 4
	goto af
ag:
	m.StepsLeft = b - 1
	iN = Fn9405(m, P, a3, i, a4)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		j = d
		k = a3
		l = J
		n = c
		o = Q
		p = E
		q = P
		r = a4
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 8
		goto a
	}
	dF = iN
	goto ah
ai:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = dG | iQ&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	dI = dH
	dJ = dG
	goto aj
al:
	iS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = iT
	aA = iS + (E - P)
	goto am
an:
	m.StepsLeft = b - 1
	Fn9429(m, c, aA)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		j = d
		k = V
		l = J
		n = c
		o = Q
		p = aA
		q = P
		r = am
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 9
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	iX = Fn10374(m, d)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = d
		k = V
		l = J
		n = c
		o = Q
		p = aA
		q = P
		r = am
		s = i
		t = B
		u = I
		v = A
		w = C
		x = K
		y = 10
		goto a
	}
	an = iX
	goto aq
ar:
	b0 = base.B2i32(an != 2)
	if an != 2 {
		dQ = d
		dR = V
		dS = J
		dT = Q
		b9 = an
		dU = b0
		dV = am
		dW = I
		dX = K
		goto aA
	}
	dL = J - V
	dM = base.B2i32(Q == 2)
	if Q == 2 {
		N = V
		O = dL
		bE = dM
		bF = an
		bG = b0
		G = am
		ai = I
		aj = K
		goto K
	}
	dN = dL
	dO = dM
	dP = b0
	goto as
at:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
av:
	i2 = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = i2
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4959(m, a5, 16860556, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		j = a5
		k = b1
		l = b2
		n = c
		o = b3
		p = b4
		q = b5
		r = b6
		s = i
		t = B
		u = b7
		v = A
		w = C
		x = b8
		y = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	i7 = m.G1
	if i7 == 2 {
		goto cF
	}
	ca = b9
cG:
	je = m.G1
	jf = m.G1
	if jf == 2 {
		goto cH
	}
	dY = 0
cI:
	if base.B2i32(je == 0)|base.B2i32(dY == 0) != 0 {
		goto cJ
	}
cK:
	jn = m.G1
	if jn == 0 {
		goto cL
	}
cM:
	jy = m.G1
	if jy == 1 {
		j = dQ
		k = dR
		l = dS
		n = c
		o = dT
		p = b9
		q = dU
		r = dV
		s = i
		t = B
		u = dW
		v = A
		w = C
		x = dX
		y = 12
		goto a
	}
	goto aC
cF:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	ca = jd
	goto cG
cN:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dZ
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ca
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + dZ
	goto cM
cH:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	dY = jl
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5154(m, ca, 6, 10)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cN
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, _consts[39]))
	aa = cL
	ab = a6
	goto aG
aH:
	if aa == 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, _consts[40]))
	if cN == 0 {
		aC = aa
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a7
	ac = a7
	goto aI
aN:
	aC = 20100480
	goto g
aJ:
	m.StepsLeft = b - 1
	cP = Fn11049(m, ac)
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
	c8 = Fn9298(m, P, ae, Q)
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
	dg = Fn10728(m, R, j, 0)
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
	dp = Fn9944(m, al, 0)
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
	dP = *(*int32)(unsafe.Add(a, _consts[72]))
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
	dS = Fn9860(m, 16913217, 17)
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
	*(*int32)(unsafe.Add(a, _consts[72])) = aL
	goto a6
a0:
	m.StepsLeft = b - 1
	dW = Fn10549(m, ap, aM)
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
	ec = Fn7513(m, r, e)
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
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 4901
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
	eh = Fn10842(m, D, c, X)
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
	eq = Fn10840(m, D, av, J, aw, X, I, au)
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
	eK = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	eL = Fn7494(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ax))) = eL
	aT = eK
	aU = ax
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4959(m, aT, 16977402, aU)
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
func Fn11490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, b4, b5, b6, b7, b8, l, b9, ca, cb, cc, cd, ce, cf, cg, c int32
	var d, a7, w, Y, ay, e, x, ch, ci, cj, ck, cl, cm, cn, y, co int32
	var H, cp, Z, a8, az, q, n, cq, a9, cr, ba, aA, aa, aB, bb, bc int32
	var cs, I, ab, ac, ct, bd, cu, cv, aC, cw, be, bf, bg, bh, aD, bi int32
	var cx, bj, bk, ad, aE, ae, z, cy, J, cz, af, bl, bm, aF, r, A int32
	var s, cA, bn, cB, bo, bp, ag, aG, bq, cC, K, ah, ai, cD, cE, br int32
	var cF, aH, cG, bs, bt, bu, aj, aI, aJ, cH, aK, cI, cJ, bv, ak, aL int32
	var al, B, C, cK, L, cL, am, bw, bx, aM, t, D, u, cM, by, cN int32
	var bz, bA, an, aN, bB, cO, N, ao, ap, cP, cQ, cR, aO, cS, bC, bD int32
	var bE, aq, aP, aQ, cT, ar, bF, bG, cU, cV, cW, aR, as, aS, at, E int32
	var F, cX, au, bH, bI, bJ, aT, v, O, G, cY, bK, cZ, bL, bM, av int32
	var aU, bN, c0, P, aw, ax, c1, c2, c3, aV, c4, bO, aW, bP, bQ, c5 int32
	var Q, aX, aY, c6, c7, c8, c9, bR, aZ, a0, a1, a2, a3, a4, da, bS int32
	var bT, bU, bV, bW, bX, a5, db, f, g, h, i, j, k, dc, bY, dd int32
	var de, df, dg, dh, di, dj, bZ, dk, dl, dm, dn, do, dp, dq, b0, dr int32
	var ds, a6, dt, b1, b2, du, dv, dw, dx, dy, dz, dA, dB, b3, dC, dD int32
	var dE, dF, dG, dH, dI, R, S, T, U, V, W, X, dJ, dK, dL, dM int32
	var dN, dO, o, dP, dQ, dR int32
	_ = du
	p = 0
	b4 = m.G1
	if b4 == 2 {
		goto d
	}
	c = l0
	d = l1
	a7 = p
	w = p
	Y = p
	ay = p
	e = p
	x = p
e:
	ch = m.G1
	if ch == 2 {
		goto f
	}
	y = p
g:
	co = m.G1
	if co != 0 {
		goto h
	}
	H = base.B2i32(127 < uint32(d))
i:
	cp = m.G1
	if cp == 0 {
		goto j
	}
	az = H
	q = Y
	n = ay
k:
	cq = m.G1
	if cq == 0 {
		goto l
	}
	I = az
	ab = w
	ac = x
m:
	ct = m.G1
	bd = 0
	if base.B2i32(ct == bd)|base.B2i32(y == bd) != 0 {
		goto n
	}
	aC = q
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	bf = ac
q:
	bg = I
	bh = ab
	aD = aC
	bi = bf
r:
	cx = m.G1
	if cx == 0 {
		goto s
	}
	bk = bg
	ad = bh
	aE = aD
	ae = n
	z = bi
t:
	cy = m.G1
	if cy != 0 {
		goto u
	}
	J = base.B2i32(2047 < uint32(d))
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	aF = J
	r = ad
	A = aE
	s = ae
x:
	cA = m.G1
	if cA == 0 {
		goto y
	}
	K = aF
	ah = e
	ai = z
z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(y == 1) != 0 {
		goto A
	}
	aH = r
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	bt = ah
D:
	bu = K
	aj = aH
	aI = bt
	aJ = ai
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	bv = bu
	ak = aj
	aL = A
	al = s
	B = aI
	C = aJ
G:
	cK = m.G1
	if cK != 0 {
		goto H
	}
	L = base.B2i32(65535 < uint32(d))
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	aM = L
	t = ak
	D = aL
	u = al
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	N = aM
	ao = B
	ap = C
M:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(y == 2) != 0 {
		goto N
	}
	aO = t
O:
	cS = m.G1
	if cS == 0 {
		goto P
	}
	bD = ao
Q:
	bE = N
	aq = aO
	aP = bD
	aQ = ap
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	aR = bE
	as = aq
	aS = D
	at = u
	E = aP
	F = aQ
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	aT = aR
	v = as
	O = aS
	G = at
V:
	cY = m.G1
	if cY == 0 {
		goto W
	}
	P = aT
	aw = E
	ax = F
X:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(y == 3) != 0 {
		goto Y
	}
	aV = v
Z:
	c4 = m.G1
	if c4 == 0 {
		goto aa
	}
ab:
	bO = P
	aW = aV
	bP = aw
	bQ = ax
ac:
	c5 = m.G1
	if c5 == 0 {
		goto ad
	}
	bR = bO
ae:
	aZ = bR
	a0 = aW
	a1 = O
	a2 = G
	a3 = bP
	a4 = bQ
c:
	da = m.G1
	if da != 0 {
		goto af
	}
	bS = 1
ag:
	bT = a0
	bU = a1
	bV = a2
	bW = a3
	bX = a4
	a5 = bS
ah:
	db = m.G1
	if db == 0 {
		goto ai
	}
	f = a5
	g = bT
	h = bU
	i = bV
	j = bW
	k = bX
a:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(y == 4) != 0 {
		goto aj
	}
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 32
	b8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = b9
	d = cg
	a7 = ca
	w = cb
	Y = cc
	ay = cd
	e = ce
	x = cf
	goto e
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = X
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = W
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 32
	m.StepsLeft = b
	return 0
f:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	y = cn
	goto g
h:
	H = a7
	goto i
j:
	if H != 0 {
		bk = H
		ad = w
		aE = Y
		ae = ay
		z = x
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == -1 {
		f = H
		g = w
		h = Y
		i = Z
		j = e
		k = x
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = base.B2i32(uint32(a8) <= uint32(Z))
	q = a8
	n = Z
	goto k
l:
	if az == 0 {
		goto am
	}
	ba = 1
	if uint32(q) <= uint32(ba) {
		goto an
	}
	aA = q
ao:
	if n != 0 {
		goto ap
	}
	bb = aA
aq:
	bc = c + 8
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	I = bb
	ab = bc
	ac = cs
	goto m
am:
	a9 = c + 8
	cr = *(*int32)(unsafe.Add(a, uint32(a9)))
	bg = a9
	bh = w
	aD = cr
	bi = x
	goto r
an:
	aA = ba
	goto ao
ap:
	aa = aA
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa < 0 {
		f = aa
		g = w
		h = q
		i = n
		j = e
		k = x
		goto a
	}
	aB = aa << 1
	if uint32(aB) <= uint32(n) {
		aa = aB
		goto ar
	}
	bb = aB
	goto aq
n:
	m.StepsLeft = b - 1
	cu = Fn5715(m, ac, I, q)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		R = I
		S = ab
		T = q
		U = n
		V = e
		W = ac
		X = 0
		goto b
	}
	aC = cu
	goto o
p:
	be = c + 4
	*(*int32)(unsafe.Add(a, uint32(be))) = I
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC
	bf = be
	goto q
s:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n + bj
	*(*uint8)(unsafe.Add(a, uint32(aD+n))) = uint8(d)
	m.StepsLeft = b
	return bj
u:
	J = bk
	goto v
w:
	if J != 0 {
		bv = J
		ak = ad
		aL = aE
		al = ae
		B = e
		C = z
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967294 <= uint32(af) {
		f = J
		g = ad
		h = af
		i = ae
		j = e
		k = z
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bm = af + 2
	aF = base.B2i32(uint32(bl) < uint32(bm))
	r = bl
	A = af
	s = bm
	goto x
y:
	if aF == 0 {
		goto as
	}
	bo = 1
	if uint32(r) <= uint32(bo) {
		goto at
	}
	bp = r
au:
	ag = bp
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag < 0 {
		f = ag
		g = r
		h = A
		i = s
		j = e
		k = z
		goto a
	}
	aG = ag << 1
	if uint32(aG) < uint32(s) {
		ag = aG
		goto av
	}
	bq = c + 8
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	K = aG
	ah = cC
	ai = bq
	goto z
as:
	bn = c + 8
	cB = *(*int32)(unsafe.Add(a, uint32(bn)))
	bu = bn
	aj = cB
	aI = e
	aJ = z
	goto E
at:
	bp = bo
	goto au
A:
	m.StepsLeft = b - 1
	cE = Fn5715(m, ah, K, r)
	a = m.M
	b = m.StepsLeft
	br = 1
	cF = m.G1
	if cF == br {
		R = K
		S = r
		T = A
		U = s
		V = ah
		W = ai
		X = br
		goto b
	}
	aH = cE
	goto B
C:
	bs = c + 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = K
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH
	bt = bs
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	aK = aj + A
	cI = d&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(aK)+1)) = uint8(cI)
	cJ = int32(uint32(d)>>6) | -64
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cJ)
	aZ = aK
	a0 = aj
	a1 = A
	a2 = s
	a3 = aI
	a4 = aJ
	goto c
H:
	L = bv
	goto I
J:
	if L != 0 {
		aR = L
		as = ak
		aS = aL
		at = al
		E = B
		F = C
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967293 <= uint32(am) {
		f = L
		g = ak
		h = am
		i = al
		j = B
		k = C
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bx = am + 3
	aM = base.B2i32(uint32(bw) < uint32(bx))
	t = bw
	D = am
	u = bx
	goto K
L:
	if aM == 0 {
		goto aw
	}
	bz = 1
	if uint32(t) <= uint32(bz) {
		goto ax
	}
	bA = t
ay:
	an = bA
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an < 0 {
		f = an
		g = t
		h = D
		i = u
		j = B
		k = C
		goto a
	}
	aN = an << 1
	if uint32(aN) < uint32(u) {
		an = aN
		goto az
	}
	bB = c + 8
	cO = *(*int32)(unsafe.Add(a, uint32(bB)))
	N = aN
	ao = cO
	ap = bB
	goto M
aw:
	by = c + 8
	cN = *(*int32)(unsafe.Add(a, uint32(by)))
	bE = by
	aq = cN
	aP = B
	aQ = C
	goto R
ax:
	bA = bz
	goto ay
N:
	m.StepsLeft = b - 1
	cQ = Fn5715(m, ao, N, t)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		R = N
		S = t
		T = D
		U = u
		V = ao
		W = ap
		X = 2
		goto b
	}
	aO = cQ
	goto O
P:
	bC = c + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = N
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO
	bD = bC
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	ar = aq + D
	bF = 63
	bG = -128
	cU = d&bF | bG
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(cU)
	cV = int32(uint32(d)>>6)&bF | bG
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(cV)
	cW = int32(uint32(d)>>12) | -32
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cW)
	aZ = ar
	a0 = aq
	a1 = D
	a2 = u
	a3 = aP
	a4 = aQ
	goto c
U:
	if 1114111 < uint32(d) {
		bT = as
		bU = aS
		bV = at
		bW = E
		bX = F
		a5 = 0
		goto ah
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967292 <= uint32(au) {
		f = aR
		g = as
		h = au
		i = at
		j = E
		k = F
		goto a
	}
	bH = 4
	bI = *(*int32)(unsafe.Add(a, uint32(c+bH)))
	bJ = au + bH
	aT = base.B2i32(uint32(bI) < uint32(bJ))
	v = bI
	O = au
	G = bJ
	goto V
W:
	if aT == 0 {
		goto aA
	}
	bL = 1
	if uint32(v) <= uint32(bL) {
		goto aB
	}
	bM = v
aC:
	av = bM
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av < 0 {
		f = av
		g = v
		h = O
		i = G
		j = E
		k = F
		goto a
	}
	aU = av << 1
	if uint32(aU) < uint32(G) {
		av = aU
		goto aD
	}
	bN = c + 8
	c0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	P = aU
	aw = c0
	ax = bN
	goto X
aA:
	bK = c + 8
	cZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	bO = bK
	aW = cZ
	bP = E
	bQ = F
	goto ac
aB:
	bM = bL
	goto aC
Y:
	m.StepsLeft = b - 1
	c2 = Fn5715(m, aw, P, v)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		R = P
		S = v
		T = O
		U = G
		V = aw
		W = ax
		X = 3
		goto b
	}
	aV = c2
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = P
	*(*int32)(unsafe.Add(a, uint32(ax))) = aV
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	Q = aW + O
	aX = 63
	aY = -128
	c6 = d&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(Q)+3)) = uint8(c6)
	c7 = int32(uint32(d)>>6)&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(c7)
	c8 = int32(uint32(d)>>12)&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(Q)+1)) = uint8(c8)
	c9 = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(c9)
	bR = Q
	goto ae
af:
	bS = aZ
	goto ag
ai:
	m.StepsLeft = b
	return a5
aj:
	bY = 0
	dd = m.G1
	if dd == 2 {
		goto aE
	}
	bZ = bY
aF:
	dk = m.G1
	if dk == 2 {
		goto aG
	}
	b0 = bY
aH:
	dr = m.G1
	if dr == 0 {
		goto aI
	}
	a6 = bZ
aJ:
	dt = m.G1
	b1 = 0
	if base.B2i32(dt == b1)|base.B2i32(b0 == b1) != 0 {
		goto aK
	}
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
aN:
	dH = m.G1
	if dH == 1 {
		R = f
		S = g
		T = h
		U = i
		V = j
		W = k
		X = 4
		goto b
	}
	goto ak
aE:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bZ = dj
	goto aF
aO:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + b3
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = a6
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + b3
	goto aN
aG:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	b0 = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, _consts[57]))
	a6 = ds
	goto aJ
aK:
	b2 = 1
	m.StepsLeft = b - 1
	du = Fn12537(m, 17003747, 33, b2, a6)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == b2 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn11813(m, q, o, ab, g, c)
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
	Fn11804(m, aV, aW, ao, aT, ap, aR)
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
	Fn11813(m, d, f, p, g, c)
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
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 16883770
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 16858913
	*(*int32)(unsafe.Add(a, uint32(T))) = 16788918
	bp = T
	goto aP
aQ:
	m.StepsLeft = b - 1
	e7 = Fn12531(m, 20085344, 17012581, bp)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto aU
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn12384(m)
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
	fE = Fn12537(m, 17003747, 33, cL, bq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cL {
		goto a5
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn12384(m)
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
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16883770
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 16858913
	*(*int32)(unsafe.Add(a, uint32(U))) = 16788918
	bA = U
	goto bb
bc:
	m.StepsLeft = b - 1
	gb = Fn12531(m, 20085344, 17012581, bA)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bg
	}
	goto bd
be:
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
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16787742
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 16909406
	*(*int32)(unsafe.Add(a, uint32(V))) = 16966503
	bK = V
	goto bm
bn:
	m.StepsLeft = b - 1
	gJ = Fn12531(m, 20085344, 17012581, bK)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto br
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn12384(m)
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
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16883770
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16858913
	*(*int32)(unsafe.Add(a, uint32(W))) = 16788918
	bL = W
	goto bx
by:
	m.StepsLeft = b - 1
	hg = Fn12531(m, 20085344, 17012581, bL)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto bC
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn12384(m)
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
func Fn11970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b4 = Fn11597(m, N, P, 32, O, B, Q, B, R, S, B, aj, ak, B)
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
	Fn11574(m, U, V, C)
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
	cN = Fn11465(m, aa, 24, 4)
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
	dq = Fn11519(m, ah, az, aA, aB, bq)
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
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16869825
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16909505
	*(*int32)(unsafe.Add(a, uint32(A))) = 16983748
	aL = A
	goto av
aw:
	m.StepsLeft = e - 1
	dX = Fn12531(m, 20085344, 17012581, aL)
	a = m.M
	e = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aA
	}
	goto ax
ay:
	m.StepsLeft = e - 1
	Fn12384(m)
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
