package p99

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p89"
	"math"
	"unsafe"
)

func Fn129(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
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
	dB = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	aP = dA
	aQ = dB
	goto at
au:
	m.StepsLeft = b - 1
	dD = Fn9523(m, aP, Y, aO, aQ)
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
	eb = Fn10917(m, ae, aS, aT, aU, bA)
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
	et = Fn142(m, j, ai)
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
	bH = 28479988
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	t = ex
	goto b
aG:
	bH = 28479992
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
	bM = Fn11143(m)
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
	eU = Fn5647(m, an, ao, 4, 20)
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
	Fn10610(m, l)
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
	bW = Fn11143(m)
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
	fA = Fn5647(m, au, av, 4, 20)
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
	Fn10610(m, n)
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
	fV = Fn142(m, j, ax)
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
	cc = Fn11143(m)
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
	gj = Fn5647(m, aD, aE, 4, 20)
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
	Fn10610(m, o)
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
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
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
	c8 = Fn8104(m, V, as, at, au, a9)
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
	Fn5118(m, 25248279, 428, 25265523, 25328574)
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
	Fn5085(m, q, F)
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
	ef = Fn8104(m, aa, ax, ay, az, bn)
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
	Fn5118(m, 25248279, 428, 25265523, 25328574)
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
	Fn5085(m, r, J)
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
	ae = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = ae
	by = ae + 104
	m.StepsLeft = b - 1
	Fn10200(m, by)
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
	Fn226(m, c, 2)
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
	Fn226(m, c, bN)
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
	Fn5990(m, ah, 198, ai)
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
	f0 = Fn9577(m, z)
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
	Fn226(m, o, s)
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
	Fn244(m, c, am, x)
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
	Fn226(m, c, ce)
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
	gI = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = gI
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5082(m, aq, 25329359, e)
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
	gN = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = gN
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5082(m, aY, 25223250, 0)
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
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c8, c9, da, db, dc, h, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, y, as, z, at, bx, au, by, av, a1, aw, bz, a2, dp int32
	var dq, dr, ds, dt, du, dv, g, dw, bA, bB, bC, ax, X, Y, dx, bD int32
	var dy, dz, ay, dA, dB, bE, bF, dC, dD, bG, az, d, c, e, dE, a3 int32
	var bH, bI, bJ, f, bK, A, B, bL, bM, dF, bN, bO, L, E, F, dG int32
	var Z, bP, aa, dH, a4, bQ, bR, dI, dJ, dK, dL, a5, bS, bT, a6, N int32
	var ab, dM, bU, dN, ac, dO, dP, dQ, dR, dS, ad, dT, dU, dV, dW, dX int32
	var aA, bV, bW, bX, bY, dY, dZ, d0, d1, d2, d3, d4, aB, d5, d6, bZ int32
	var b0, b1, a7, d7, d8, ae, af, ag, aC, d9, b2, aD, ea, b3, eb, ec int32
	var ah, ed, b4, O, b5, ee, b6, aE, ef, eg, b7, eh, P, ei, a8, ej int32
	var aF, ek, el, a9, em, en, b8, eo, ba, bb, bc, bd, ep, eq, er, es int32
	var et, eu, ai, ev, ew, ex, b9, ca, ey, cb, Q, ez, aG, aj, eA, eB int32
	var eC, cc, eD, aH, eE, cd, eF, eG, ce, eH, cf, cg, ch, R, ak, S int32
	var T, U, V, eI, aI, ci, cj, ck, cl, G, w, D, H, I, eJ, eK int32
	var aJ, J, eL, eM, eN, be, eO, cm, eP, eQ, eR, eS, eT, cn, eU, eV int32
	var aK, co, eW, bf, eX, eY, eZ, e0, e1, e2, e3, e4, cp, e5, e6, bg int32
	var e7, cq, e8, e9, bh, fa, fb, fc, fd, fe, ff, cr, fg, fh, fi, cs int32
	var fj, aL, fk, fl, fm, fn, fo, fp, ct, fq, fr, al, am, fs, ft, fu int32
	var fv, fw, fx, fy, bi, fz, cu, fA, cv, cw, fB, fC, bj, fD, aM, fE int32
	var fF, bk, fG, fH, cx, fI, cy, fJ, cz, cA, cB, fK, fL, fM, fN, fO int32
	var fP, cC, fQ, fR, fS, bl, fT, bm, cD, fU, aN, aO, aP, aQ, aR, aS int32
	var aT, fV, cE, fW, fX, fY, fZ, f0, cF, f1, f2, an, cG, f3, f4, f5 int32
	var f6, f7, f8, f9, cH, ga, gb, bn, gc, cI, gd, ge, cJ, gf, gg, gh int32
	var gi, gj, gk, gl, cK, gm, gn, gp, cL, gq, cM, gr, cN, cO, cP, aU int32
	var ao, bo, i, ap, aq, K, gs, gt, gu, W, gv, gw, cQ, cR, gx, gy int32
	var gz, gA, gB, ar, gC, cS, gD, aV, gE, gF, gG, gH, gI, aW, gJ, gK int32
	var gL, gM, C, cT, cU, bp, gN, gO, gP, gQ, gR, gS, gT, bq, gU, gV int32
	var cV, cW, aX, br, gW, cX, bs, gX, cY, gY, gZ, bt, g0, cZ, g1, g2 int32
	var g3, g4, c0, aY, bu, bv, g5, g6, c1, g7, bw, g8, g9, c2, c3, c4 int32
	var c5, ha, hb, hc, hd, he, hf, aZ, hg, hh, hi, c6, hj, c7, a0, hk int32
	var hl, hm, hn, ho, hp, hq, j, k, l, n, o, p, q, r, s, t int32
	var u, hr, hs, ht, hu, hv, hw, v, hx, hy, hz int32
	_, _ = gy, hm
	x = 0
	c8 = m.G1
	if c8 == 2 {
		goto n
	}
	y = l0
	as = l1
	z = l2
	at = x
	bx = x
	au = x
	by = x
	av = x
	a1 = x
	aw = x
	bz = x
	a2 = x
o:
	dp = m.G1
	if dp == 2 {
		goto p
	}
	g = x
q:
	dw = m.G1
	if dw == 0 {
		goto r
	}
	ax = bx
	X = by
	Y = bz
s:
	dx = m.G1
	bD = 0
	if base.B2i32(dx == bD)|base.B2i32(g == bD) != 0 {
		goto t
	}
	ay = as
u:
	dA = m.G1
	if dA == 0 {
		goto v
	}
	az = ay
	d = X
	c = a1
	e = a2
w:
	dE = m.G1
	if dE == 0 {
		goto x
	}
	bH = az
	bI = ax
	bJ = au
y:
	f = bH
	bK = at
	A = bI
	B = bJ
	bL = av
	bM = aw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto A
	}
	L = bK
	E = bL
	F = bM
B:
	dG = m.G1
	if dG == 0 {
		goto C
	}
	a6 = L
	N = E
	ab = F
D:
	dM = m.G1
	if A != 0 {
		goto E
	}
	bU = 1
F:
	if bU != 0 {
		goto G
	}
	Q = A
H:
	ez = m.G1
	if ez == 0 {
		goto I
	}
	aG = a6
	aj = B
J:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	cc = aG
L:
	eD = m.G1
	if eD != 0 {
		goto M
	}
	aH = Y + 15
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	ce = aH
P:
	eH = m.G1
	if eH == 0 {
		goto Q
	}
	cg = f
	ch = aj
R:
	R = cg
	ak = ce
	S = Q
	T = ch
	U = N
	V = ab
b:
	eI = m.G1
	if eI == 0 {
		goto S
	}
	cj = R
	ck = ak
T:
	cl = cj
	G = ck
	w = S
	D = T
	H = U
	I = V
U:
	eJ = m.G1
	if eJ == 0 {
		goto V
	}
	aJ = cl
	J = z
W:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	be = aJ
Y:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	aL = be
aa:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	bm = aL
ac:
	cD = 0
	fU = m.G1
	if fU == cD {
		aU = bm
		ao = J
		bo = G
		i = w
		ap = H
		aq = I
		K = cD
		goto ad
	}
	aN = bm
	aO = J
	aP = G
	aQ = w
	aR = D
	aS = H
	aT = I
f:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	cM = aQ
af:
	gr = m.G1
	if gr != 0 {
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	cO = cN
	cP = cN & 3145728
ah:
	aU = cO
	ao = aO
	bo = aP
	i = cM
	ap = aS
	aq = aT
	K = cP
ad:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 8) != 0 {
		goto ai
	}
	W = bo
aj:
	gv = m.G1
	gw = m.G1
	if gw != 0 {
		goto ak
	}
	cQ = base.B2i32(W == e)
al:
	if cQ != 0 {
		goto am
	}
	cR = 1
an:
	if cR == 0 {
		goto c
	}
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	gA = m.G1
	if gA == 0 {
		goto aq
	}
	ar = aU
ar:
	gC = m.G1
	if ar != 0 {
		goto as
	}
	cS = 1
at:
	if cS != 0 {
		goto au
	}
	a0 = ar
av:
	hk = m.G1
	if hk == 0 {
		goto aw
	}
ax:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 11) != 0 {
		goto ay
	}
az:
	ho = m.G1
	if ho == 0 {
		goto aA
	}
c:
	hq = m.G1
	if hq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 48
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
	dm = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(h)+44))
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = dd
	as = do
	z = de
	at = df
	bx = dg
	au = dh
	by = di
	av = dj
	a1 = dk
	aw = dl
	bz = dm
	a2 = dn
	goto o
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = u
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = t
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 48
	m.StepsLeft = b
	return 0
p:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	g = dv
	goto q
r:
	bA = m.G0
	bB = 16
	bC = bA - bB
	m.G0 = bC
	ax = bA
	X = y + bB
	Y = bC
	goto s
t:
	m.StepsLeft = b - 1
	dy = Fn4611(m, as)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = as
		k = z
		l = at
		n = ax
		o = au
		p = X
		q = av
		r = a1
		s = aw
		t = a2
		u = 0
		goto a
	}
	ay = dy
	goto u
v:
	if ay == 0 {
		goto aC
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ay+68)))
	bE = dB & 16777215
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dC&32 != 0 {
		goto aE
	}
	bG = X
aF:
	az = base.B2i32(bF <= 0)
	d = bG
	c = bF
	e = bE
	goto w
aC:
	bE = 0
	goto aD
aE:
	dD = *(*int32)(unsafe.Add(a, uint32(X)))
	bG = dD
	goto aF
x:
	if az != 0 {
		aN = az
		aO = z
		aP = at
		aQ = ax
		aR = au
		aS = av
		aT = aw
		goto f
	}
	a3 = 0
	bH = a3
	bI = a3
	bJ = a3
	goto y
A:
	bN = f + d
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	L = bN
	E = bO
	F = base.B2i32(bO != 37)
	goto B
C:
	if F == 0 {
		goto aG
	}
	dK = base.B2i32(z == 0)
	if z == 0 {
		R = f
		ak = dK
		S = A
		T = B
		U = E
		V = F
		goto b
	}
	dL = base.B2i32(E != 43)
	if E != 43 {
		R = f
		ak = dL
		S = A
		T = B
		U = E
		V = F
		goto b
	}
	a5 = 32
	bS = F
	bT = 0
aH:
	*(*uint8)(unsafe.Add(a, uint32(Y)+15)) = uint8(a5)
	a6 = a5
	N = bT
	ab = bS
	goto D
aG:
	if c < f+3 {
		cl = f
		G = L
		w = A
		D = B
		H = E
		I = F
		goto U
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if 4294967285 < uint32(base.I32_extend8_s(Z)-58) {
		goto aI
	}
	bP = Z&255 - 65
	switch bP {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		R = f
		ak = L
		S = A
		T = B
		U = Z
		V = bP
		goto b
	}
aI:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	dH = base.B2i32(4294967285 < uint32(base.I32_extend8_s(aa)-58))
	if 4294967285 < uint32(base.I32_extend8_s(aa)-58) {
		bQ = dH
		goto aJ
	}
	a4 = aa&255 - 65
	switch a4 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bQ = a4
	default:
		R = f
		ak = aa
		S = A
		T = B
		U = Z
		V = a4
		goto b
	}
aJ:
	bR = 255
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa&bR)+uint32(_consts[7]))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z&bR)+uint32(_consts[7]))))
	a5 = dI | dJ<<4
	bS = bQ
	bT = 2
	goto aH
E:
	bU = dM
	goto F
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 1) != 0 {
		goto aK
	}
	cb = A
aL:
	Q = cb
	goto H
aK:
	ac = 0
	dO = m.G1
	if dO == 2 {
		goto aM
	}
	aA = c
	bV = ac
	bW = ac
	bX = ac
	bY = ac
aN:
	dY = m.G1
	if dY == 2 {
		goto aO
	}
	aB = ac
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
	ae = bV
	af = bW
	ag = bX
	aC = bY
aR:
	d9 = m.G1
	if d9 == 0 {
		goto aS
	}
	aD = aA
aT:
	ea = m.G1
	b3 = 0
	if base.B2i32(ea == b3)|base.B2i32(aB == b3) != 0 {
		goto aU
	}
	ah = ae
aV:
	ed = m.G1
	if ed == 0 {
		goto aW
	}
	O = aD
	b5 = ah
aX:
	ee = m.G1
	if ee == 0 {
		goto aY
	}
	aE = b5
aZ:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aB == 1) != 0 {
		goto a0
	}
	P = aE
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
	a8 = af
a3:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aB == 2) != 0 {
		goto a4
	}
	a9 = O
a5:
	em = m.G1
	if em == 0 {
		goto a6
	}
a7:
	b8 = P
a8:
	eo = m.G1
	if eo == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = 1
	ey = m.G1
	if ey == ca {
		j = f
		k = z
		l = a6
		n = A
		o = B
		p = d
		q = N
		r = c
		s = ab
		t = e
		u = ca
		goto a
	}
	cb = b9
	goto aL
aM:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 20
	dS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	dU = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aA = dT
	bV = dX
	bW = dU
	bX = dV
	bY = dW
	goto aN
d:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bd
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ba
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = aC
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	b9 = 0
	goto g
aO:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aB = d4
	goto aP
aQ:
	d6 = m.G0
	bZ = d6 - 16
	m.G0 = bZ
	b0 = aA + 17
	b1 = 24
	if uint32(b1) < uint32(b0) {
		goto ba
	}
	a7 = b1
bb:
	m.StepsLeft = b - 1
	d7 = Fn5801(m, a7)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = base.B2i32(d7 == 0)
	af = a7
	ag = bZ
	aC = d8
	goto aR
ba:
	a7 = b0
	goto bb
aS:
	if ae != 0 {
		O = aA
		b5 = ae
		goto aX
	}
	m.StepsLeft = b - 1
	b2 = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b2
	aD = b2
	goto aT
aU:
	m.StepsLeft = b - 1
	eb = Fn5647(m, aD, aC, 5, af)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		ba = aD
		bb = ae
		bc = af
		bd = 0
		goto d
	}
	ah = eb
	goto aV
aW:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+16))) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = b4
	b8 = ah
	goto a8
aY:
	m.StepsLeft = b - 1
	b6 = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b6
	aE = b6
	goto aZ
a0:
	m.StepsLeft = b - 1
	eg = Fn5647(m, aE, aC, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eh = m.G1
	if eh == b7 {
		ba = O
		bb = aE
		bc = af
		bd = b7
		goto d
	}
	P = eg
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(P+20))) = O
	*(*int64)(unsafe.Add(a, uint32(P+12))) = 0
	a8 = P + 16
	goto a3
a4:
	aF = 1
	m.StepsLeft = b - 1
	ek = Fn5849(m, aF, O, aF, aF)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == aF {
		ba = O
		bb = P
		bc = a8
		bd = 2
		goto d
	}
	a9 = ek
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(en)
	goto a7
a9:
	m.G0 = ag + 16
	b9 = b8
	goto g
I:
	aG = B + d
	aj = f - B
	goto J
K:
	m.StepsLeft = b - 1
	eB = Fn9568(m, Q, aG, aj)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		j = f
		k = z
		l = aG
		n = Q
		o = aj
		p = d
		q = N
		r = c
		s = ab
		t = e
		u = 2
		goto a
	}
	cc = eB
	goto L
M:
	aH = cc
	goto N
O:
	cd = 1
	m.StepsLeft = b - 1
	eF = Fn9568(m, Q, aH, cd)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == cd {
		j = f
		k = z
		l = aH
		n = Q
		o = aj
		p = d
		q = N
		r = c
		s = ab
		t = e
		u = 3
		goto a
	}
	ce = eF
	goto P
Q:
	cf = f + N
	cg = cf
	ch = cf + 1
	goto R
S:
	aI = R + 1
	ci = base.B2i32(aI < c)
	if aI < c {
		f = aI
		bK = ci
		A = S
		B = T
		bL = U
		bM = V
		goto z
	}
	cj = aI
	ck = ci
	goto T
V:
	eK = base.B2i32(w == 0)
	if w == 0 {
		aN = eK
		aO = z
		aP = G
		aQ = w
		aR = D
		aS = H
		aT = I
		goto f
	}
	aJ = D + d
	J = c - D
	goto W
X:
	m.StepsLeft = b - 1
	eM = Fn9568(m, w, aJ, J)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = aJ
		k = J
		l = G
		n = w
		o = D
		p = d
		q = H
		r = c
		s = I
		t = e
		u = 4
		goto a
	}
	be = eM
	goto Y
Z:
	cm = 0
	eP = m.G1
	if eP == 2 {
		goto bc
	}
	aK = y
	co = cm
bd:
	eW = m.G1
	if eW != 0 {
		goto be
	}
	bf = 0
bf:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto bg
	}
	cp = cm
bh:
	if base.B2i32(eX == 0)|base.B2i32(cp == 0) != 0 {
		goto bi
	}
	bg = aK
bj:
	e7 = m.G1
	if e7 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fj = m.G1
	if fj == 1 {
		j = be
		k = J
		l = G
		n = w
		o = D
		p = d
		q = H
		r = c
		s = I
		t = e
		u = 5
		goto a
	}
	aL = cs
	goto aa
bl:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aK
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = bf
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	cs = 0
	goto h
bc:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cn)))
	eV = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aK = eU
	co = eV
	goto bd
be:
	bf = co
	goto bf
bg:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cp = e4
	goto bh
bi:
	m.StepsLeft = b - 1
	e5 = Fn4607(m, aK)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bl
	}
	bg = e5
	goto bj
bk:
	if bg < 0 {
		bh = bf
		goto i
	}
	cq = bg & 16777215
	e8 = *(*int32)(unsafe.Add(a, _consts[8]))
	if e8 <= cq {
		bh = 0
		goto i
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cq<<4)+uint32(_consts[9])))
	bh = e9
i:
	cs = bh
	goto h
ab:
	fl = m.G1
	if fl == 2 {
		goto bm
	}
	al = w
	am = aL
bn:
	fs = m.G1
	if fs == 2 {
		goto bo
	}
	bi = 0
bp:
	fz = m.G1
	if am != 0 {
		goto bq
	}
	cu = 1
br:
	if cu != 0 {
		goto bs
	}
	aM = al
bt:
	fE = m.G1
	if fE == 0 {
		goto bu
	}
	bk = am
bv:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(bi == 1) != 0 {
		goto bw
	}
	cy = aM
bx:
	fJ = m.G1
	if fJ == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fT = m.G1
	if fT == 1 {
		j = aL
		k = J
		l = G
		n = w
		o = D
		p = d
		q = H
		r = c
		s = I
		t = e
		u = 6
		goto a
	}
	bm = bl
	goto ac
bm:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(ct)))
	fr = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	al = fq
	am = fr
	goto bn
j:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = cB
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cz
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cA
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 8
	bl = 0
	goto e
bo:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bi = fy
	goto bp
bq:
	cu = fz
	goto br
bs:
	fA = m.G1
	cv = 0
	if base.B2i32(fA == cv)|base.B2i32(bi == cv) != 0 {
		goto bz
	}
	bj = al
bA:
	fD = m.G1
	if fD == 0 {
		goto bB
	}
	aM = bj
	goto bt
bz:
	cw = 0
	m.StepsLeft = b - 1
	fB = Fn4639(m, al, cw)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		cz = al
		cA = am
		cB = cw
		goto j
	}
	bj = fB
	goto bA
bB:
	bl = bj
	goto e
bu:
	fF = *(*int32)(unsafe.Add(a, uint32(am+68)))
	bk = fF & 16777215
	goto bv
bw:
	m.StepsLeft = b - 1
	fH = Fn4639(m, aM, bk)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fI = m.G1
	if fI == cx {
		cz = aM
		cA = bk
		cB = cx
		goto j
	}
	cy = fH
	goto bx
by:
	bl = cy
	goto e
ae:
	cE = 0
	fW = m.G1
	if fW == 2 {
		goto bC
	}
	an = y
	cG = cE
bD:
	f3 = m.G1
	if f3 == 2 {
		goto bE
	}
	cH = cE
bF:
	ga = m.G1
	if ga == 0 {
		goto bG
	}
	bn = cG
bH:
	gc = m.G1
	cI = 0
	if base.B2i32(gc == cI)|base.B2i32(cH == cI) != 0 {
		goto bI
	}
	cJ = an
bJ:
	gf = m.G1
	if gf == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gq = m.G1
	if gq == 1 {
		j = aN
		k = aO
		l = aP
		n = aQ
		o = aR
		p = d
		q = aS
		r = c
		s = aT
		t = e
		u = 7
		goto a
	}
	cM = cL
	goto af
bC:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	an = f1
	cG = f2
	goto bD
bL:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = an
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = bn
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	cL = 0
	goto k
bE:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	cH = f9
	goto bF
bG:
	m.StepsLeft = b - 1
	gb = Fn7625(m, an)
	a = m.M
	b = m.StepsLeft
	bn = gb
	goto bH
bI:
	m.StepsLeft = b - 1
	gd = Fn9560(m, bn, an)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto bL
	}
	cJ = gd
	goto bJ
bK:
	cL = cJ
	goto k
ag:
	cO = aN
	cP = aR
	goto ah
ai:
	m.StepsLeft = b - 1
	gt = Fn4607(m, y)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		j = aU
		k = ao
		l = bo
		n = i
		o = K
		p = d
		q = ap
		r = c
		s = aq
		t = e
		u = 8
		goto a
	}
	W = gt
	goto aj
ak:
	cQ = y
	goto al
am:
	cR = gv
	goto an
ao:
	m.StepsLeft = b - 1
	gy = Fn4639(m, i, e)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		j = aU
		k = ao
		l = W
		n = i
		o = K
		p = d
		q = ap
		r = c
		s = aq
		t = e
		u = 9
		goto a
	}
	goto ap
aq:
	gB = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = gB & 3145728
	goto ar
as:
	cS = gC
	goto at
au:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 10) != 0 {
		goto bM
	}
	c7 = ar
bN:
	a0 = c7
	goto av
bM:
	aV = 0
	gE = m.G1
	if gE == 2 {
		goto bO
	}
	C = i
	cT = aV
	cU = aV
	bp = aV
bP:
	gN = m.G1
	if gN == 2 {
		goto bQ
	}
	bq = aV
bR:
	gU = m.G1
	if gU == 0 {
		goto bS
	}
	aX = cT
	br = cU
bT:
	gW = m.G1
	if aX != 0 {
		goto bU
	}
	cX = 1
bV:
	bs = 0
	gX = m.G1
	if base.B2i32(gX == bs)|base.B2i32(bq == bs) != 0 {
		goto bW
	}
	cY = bs
bX:
	if cY != 0 {
		goto bY
	}
	bt = br
bZ:
	g0 = m.G1
	if g0 == 0 {
		goto b0
	}
	aY = aX
	bu = bt
	bv = bp
b1:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bq == 1) != 0 {
		goto b2
	}
	bw = aY
b3:
	g8 = m.G1
	if g8 == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hj = m.G1
	if hj == 1 {
		j = ar
		k = ao
		l = W
		n = i
		o = K
		p = d
		q = ap
		r = c
		s = aq
		t = e
		u = 10
		goto a
	}
	c7 = c6
	goto bN
bO:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 16
	gI = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	gK = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	C = gJ
	cT = gM
	cU = gK
	bp = gL
	goto bP
m:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = c5
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = C
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = c4
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 16
	c6 = 0
	goto l
bQ:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bq = gT
	goto bR
bS:
	gV = *(*int32)(unsafe.Add(a, uint32(C)))
	cV = 127
	cW = int32(uint32(gV)>>22) & cV
	aX = base.B2i32(cW != cV)
	br = cW
	goto bT
bU:
	cX = gW
	goto bV
bW:
	cY = cX
	goto bX
bY:
	m.StepsLeft = b - 1
	gY = Fn4607(m, C)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		c2 = aX
		c3 = br
		c4 = bp
		c5 = 0
		goto m
	}
	bt = gY
	goto bZ
b0:
	cZ = C + 16
	m.StepsLeft = b - 1
	g1 = Fn4614(m, bt)
	a = m.M
	b = m.StepsLeft
	g2 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if g3&32 != 0 {
		goto b5
	}
	c0 = cZ
b6:
	aY = c0
	bu = g1
	bv = g2
	goto b1
b5:
	g4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = g4
	goto b6
b2:
	m.StepsLeft = b - 1
	g6 = Fn9542(m, aY, bv, bu)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	g7 = m.G1
	if g7 == c1 {
		c2 = aY
		c3 = bu
		c4 = bv
		c5 = c1
		goto m
	}
	bw = g6
	goto b3
b4:
	g9 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g9&-3145729 | bw
	c6 = bw
	goto l
aw:
	if (a0^int32(uint32(a0)>>1))&1048576 != 0 {
		goto c
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	hm = Fn4639(m, i, W)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		j = a0
		k = ao
		l = W
		n = i
		o = K
		p = d
		q = ap
		r = c
		s = aq
		t = e
		u = 11
		goto a
	}
	goto az
aA:
	if K == 0 {
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K | hp&-3145729
	goto c
aB:
	m.G0 = Y + 16
	m.StepsLeft = b
	return i
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b1 = Fn7453(m, G)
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
	b6 = Fn7453(m, C)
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
	cb = Fn7453(m, w)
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
	Fn5144(m, f, 25187828)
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
	dR = Fn4279(m, f)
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
	dS = Fn7691(m, f)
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
	Fn5144(m, f, 25187828)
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
	cL = Fn7668(m, f, a4, 25187828, 3505)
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
	c2 = Fn10884(m, d, 60, a6, aj)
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
	aG = 28480424
bc:
	dU = *(*float64)(unsafe.Add(a, uint32(aG)))
	ak = aG
	S = z
	P = dU
	goto e
bb:
	aG = 28480416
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
	dW = *(*float64)(unsafe.Add(a, _consts[10]))
	ba = J
	bb = a9
	bB = dW
	goto L
bd:
	dV = *(*float64)(unsafe.Add(a, _consts[11]))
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
	c8 = Fn543(m, h, x, y, E, q, bf, c+40, c+60, c+32)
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
	Fn494(m, am, an, ao)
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
	dg = *(*int32)(unsafe.Add(a, _consts[12]))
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
	di = Fn10884(m, e, ap, bo, c)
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
	Fn490(m, d, ac, T, U)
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
	Fn490(m, d, ad, ax, ay)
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
	bv = Fn543(m, dv, au, av, aw, ad, c+44, c+40, c+36, c+32)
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
	Fn503(m, K, az, aJ)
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
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = Fn12740(m, aB)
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
	ca = Fn1453(m, c)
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
	dj = *(*int64)(unsafe.Add(a, _consts[13]))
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
	ci = Fn12720(m, aM, ch)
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
	dl = *(*int64)(unsafe.Add(a, _consts[14]))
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
	cp = Fn12720(m, aU, co)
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
	V = Fn265(m, aM)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	W = Fn265(m, cj)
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
	Fn264(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn264(m, W)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	cl = Fn268(m, c+220, X, c+224)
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
	aa = Fn265(m, aU)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	ab = Fn265(m, cq)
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
	Fn264(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn264(m, ab)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn268(m, c+220, ac, c+224)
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
	Fn12743(m, o)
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
	cD = Fn12720(m, a4, cC)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25255766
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25179976
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	v = e
	w = a2
	goto b
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25255672
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	j = e
	h = f
	goto a
aI:
	m.StepsLeft = b - 1
	t = Fn12740(m, 8)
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
	ag = Fn265(m, a4)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	ah = Fn265(m, cF)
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
	Fn264(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn264(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aA
aK:
	m.StepsLeft = b - 1
	cH = Fn268(m, c+220, ai, c+224)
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
	cN = Fn12740(m, am)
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
	cM = Fn12746(m, ak, am)
	a = m.M
	b = m.StepsLeft
	u = cM
	goto aP
F:
	m.StepsLeft = b - 1
	cX = Fn1453(m, c)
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
	Fn12743(m, L)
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
	Fn12743(m, h)
	a = m.M
	b = m.StepsLeft
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn12743(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn12743(m, bt)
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
	Fn12743(m, O)
	a = m.M
	b = m.StepsLeft
	goto a0
aa:
	m.G0 = d + 128
	m.StepsLeft = b
	return bA
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, e, k, f, o, p, l, H, I, U, V, aD, aE, aF, aG, aH int32
	var aI, aJ, w, aK, aL, aM, h, r, aN, W, aO, aP, X, Y, Z, x int32
	var i, aQ, aa, aR, aS, J, aT, y, z, aU, A, B, aV, ab, ac, ad int32
	var t, C, u, D, aW, aX, ae, aY, d, aZ, af, a0, ag, a1, ah, a2 int32
	var a3, K, E, n, q, F, a4, a5, L, a6, a7, a8, c, a9, ai, ba int32
	var aj, bb, ak, bc, bd, al, be, bf, G, N, bg, v, O, P, Q, R int32
	var S, T, bh, bi, bj, bk, bl, bm, j, bn, bo, bp int32
	var am, bq, br, bs, bt, bu, an, bv, bw, bx, by int64
	s = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	e = l0
	k = l1
	f = l2
	o = l3
	p = l4
	l = l5
	H = s
	I = s
	U = s
	V = s
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	w = s
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	h = U
	r = V
m:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(w == W) != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	x = H
	i = I
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	t = k
	C = x
	u = h
	D = r
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	d = i
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	K = t
	E = C
	n = d
	q = u
	F = D
f:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	L = K
x:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	c = E
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 40
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+24))
	az = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = at
	k = aC
	f = au
	o = av
	p = aw
	l = ax
	H = ay
	I = az
	U = aA
	V = aB
	goto i
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = T
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 40
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = aJ
	goto k
l:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+84))
	h = aM
	r = aL
	goto m
n:
	m.StepsLeft = b - 1
	Fn1191(m, e, f)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		O = k
		P = H
		Q = I
		R = h
		S = r
		T = 0
		goto b
	}
	goto o
p:
	X = 22
	if k == 148 {
		goto B
	}
	Y = 23
C:
	if k == 3665 {
		goto D
	}
	Z = Y
E:
	x = base.B2i32(f == 0)
	i = Z
	goto q
B:
	Y = X
	goto C
D:
	Z = X
	goto E
r:
	if x != 0 {
		K = k
		E = x
		n = i
		q = h
		F = r
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = base.B2i32(i != int32(uint32(aa)>>8)&127)
	if i != int32(uint32(aa)>>8)&127 {
		K = k
		E = aR
		n = i
		q = h
		F = r
		goto f
	}
	if f != r {
		goto c
	}
	if h == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != int32(uint32(aS)>>8)&127 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if J == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if int32(uint32(aT)>>8)&127 != i {
		A = J
		B = h
		goto d
	}
c:
	y = f
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if z == 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if int32(uint32(aU)>>8)&127 == i {
		y = z
		goto G
	}
	A = z
	B = y
d:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+204))
	ab = 22
	if k == 148 {
		goto I
	}
	ac = 23
J:
	if k == 3665 {
		goto K
	}
	ad = ac
L:
	t = ad
	C = A
	u = B
	D = aV
	goto s
F:
	A = 0
	B = h
	goto d
H:
	A = 0
	B = y
	goto d
I:
	ac = ab
	goto J
K:
	ad = ab
	goto L
t:
	m.StepsLeft = b - 1
	aX = Fn7412(m, D, t, 48, 4)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aY = m.G1
	if aY == ae {
		O = t
		P = C
		Q = i
		R = u
		S = D
		T = ae
		goto b
	}
	d = aX
	goto u
v:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = am
	*(*int64)(unsafe.Add(a, uint32(d+12))) = am
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t << 8 & 32512
	bq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	af = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = af + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a0 & 32767
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = 15
	*(*int32)(unsafe.Add(a, uint32(d))) = ag | a1<<(uint(ah)%32)
	bs = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag | a2<<(uint(ah)%32)
	bu = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = a3
	m.StepsLeft = b
	return f
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	L = a5
	goto x
y:
	m.StepsLeft = b - 1
	a7 = Fn7412(m, L, n, 48, 4)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		O = L
		P = E
		Q = n
		R = q
		S = F
		T = 2
		goto b
	}
	c = a7
	goto z
A:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = an
	*(*int64)(unsafe.Add(a, uint32(c+12))) = an
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n << 8 & 32512
	bv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = ai + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ba & 32767
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = aj | bb<<(uint(ak)%32)
	bx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj | bc<<(uint(ak)%32)
	if o != F {
		goto e
	}
	if q == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if n != int32(uint32(bd)>>8)&127 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if al == 0 {
		v = q
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	if n != int32(uint32(be)>>8)&127 {
		v = q
		goto a
	}
e:
	if o == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if n != int32(uint32(bf)>>8)&127 {
		goto g
	}
	G = o
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if N == 0 {
		v = G
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if n == int32(uint32(bg)>>8)&127 {
		G = N
		goto M
	}
	v = G
a:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = v
	m.StepsLeft = b
	return c
g:
	v = c
	goto a
}
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cl, cm, cn, co, cp, t, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, y, f, i, bh, bi, Y, bj, aJ, Z, aa, cA, cB, cC, cD, cE int32
	var cF, cG, g, cH, cI, bk, bl, H, aK, u, cJ, bm, cK, bn, bo, bp int32
	var cL, ab, ac, cM, bq, cN, cO, ad, cP, br, bs, aL, cQ, bt, bu, bv int32
	var bw, bx, D, A, aM, d, v, e, cR, by, cS, I, B, E, cT, bz int32
	var bA, cU, bB, bC, aN, ae, af, bD, h, cV, J, bE, aO, aP, aQ, cW int32
	var bF, cX, cY, bG, bH, cZ, bI, c0, ag, aR, bJ, bK, c, K, ah, L int32
	var w, c1, bL, c2, c3, C, c4, c5, ai, c6, aj, ak, c7, c8, c9, bM int32
	var bN, al, da, db, am, dc, an, dd, de, df, dg, dh, di, bO, dj, dk int32
	var ao, aS, dl, dm, dn, do, dp, dq, dr, ds, bP, bQ, dt, du, bR, dv int32
	var dw, dx, dy, dz, dA, dB, bS, dC, dD, dE, bT, dF, N, dG, dH, dI int32
	var dJ, dK, dL, ap, aq, ar, dM, dN, dO, aT, dP, dQ, as, at, au, av int32
	var dR, dS, aw, dT, aU, dU, dV, dW, dX, dY, ax, dZ, d0, d1, d2, aV int32
	var ay, bU, bV, d3, d4, d5, d6, d7, d8, d9, bW, ea, eb, aW, bX, aX int32
	var aY, ec, bY, bZ, ed, ee, b0, ef, eg, eh, ei, ej, ek, el, az, em int32
	var en, eo, b1, ep, aZ, eq, aA, er, b2, a0, es, a1, b3, et, eu, ev int32
	var ew, ex, F, ey, ez, eA, eB, eC, eD, a2, a3, a4, a5, O, b4, eE int32
	var eF, eG, eH, eI, eJ, eK, b5, eL, eM, a6, a7, eN, b6, eO, eP, b7 int32
	var eQ, eR, eS, eT, eU, eV, eW, G, eX, eY, eZ, b8, e0, b9, ca, e1 int32
	var P, aB, aC, aD, aE, aF, aG, aH, e2, e3, e4, e5, e6, e7, a8, e8 int32
	var e9, fa, aI, a9, ba, fb, fc, fd, fe, ff, fg, fh, bb, fi, cb, fj int32
	var fk, bc, fl, cc, fm, fn, cd, ce, fo, fp, fq, fr, fs, ft, bd, fu int32
	var fv, fw, fx, fy, Q, R, S, T, U, V, W, X, fz, fA, fB, be int32
	var cf, bf, cg, ch, ci, cj, ck, fC, fD, bg, fE, fF, fG, j, k, l int32
	var n, o, p, q, r, s, fH, fI, fJ, fK, fL, fM, x, fN, fO, fP int32
	z = 0
	cl = m.G1
	if cl == 2 {
		goto i
	}
	y = l0
	f = l1
	i = l2
	bh = z
	bi = z
	Y = z
	bj = z
	aJ = z
	Z = z
	aa = z
j:
	cA = m.G1
	if cA == 2 {
		goto k
	}
	g = z
l:
	cH = m.G1
	if cH == 0 {
		goto m
	}
	H = bh
	aK = bi
	u = bj
n:
	cJ = m.G1
	if cJ == 0 {
		goto o
	}
	ab = aK
	ac = aJ
p:
	cM = m.G1
	bq = 0
	if base.B2i32(cM == bq)|base.B2i32(g == bq) != 0 {
		goto q
	}
	ad = Y
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	bt = y
	bu = H
	bv = ab
	bw = ac
	bx = Z
t:
	D = bt
	A = bu
	aM = bv
	d = ad
	v = bw
	e = bx
c:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	aN = D
	ae = f
	af = A
	bD = aM
	h = aa
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	aP = aN
	aQ = bD
x:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	bG = aP
	bH = aQ
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	c = bG
	K = ae
	ah = af
	L = bH
	w = v
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	C = ah
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	ai = K
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	aj = ai
	ak = L
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	bM = aj
L:
	bN = bM
	al = ak
M:
	da = m.G1
	if da == 0 {
		goto N
	}
	am = bN
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	an = am
Q:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	N = d
S:
	dG = m.G1
	if dG == 0 {
		goto T
	}
	ap = an
	aq = C
	ar = al
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	aT = ap
W:
	dP = m.G1
	if dP == 0 {
		goto X
	}
Y:
	as = aT
	at = aq
	au = ar
	av = N
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	aw = c
ab:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	aZ = aw
ad:
	eq = m.G1
	if eq != 0 {
		goto ae
	}
	aA = base.B2i32(aZ == 0)
af:
	er = m.G1
	if er == 0 {
		goto ag
	}
	a0 = aA
ah:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
	b9 = a0
aj:
	ca = b9
ak:
	e1 = m.G1
	if e1 == 0 {
		goto al
	}
	P = ca
	aB = as
	aC = at
	aD = au
	aE = av
	aF = w
	aG = e
	aH = h
d:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
an:
	fy = m.G1
	if fy == 0 {
		goto ao
	}
	Q = P
	R = aB
	S = aC
	T = aD
	U = aE
	V = aF
	W = aG
	X = aH
b:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 9) != 0 {
		goto ap
	}
aq:
	fB = m.G1
	if fB == 0 {
		goto ar
	}
	be = Q
	cf = R
	bf = S
	cg = T
	ch = U
	ci = V
	cj = W
	ck = X
as:
	fC = m.G1
	if fC == 0 {
		goto at
	}
	bg = be
au:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
aw:
	fG = m.G1
	if fG == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 40
	cp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	y = cq
	f = cz
	i = cr
	bh = cs
	bi = ct
	Y = cu
	bj = cv
	aJ = cw
	Z = cx
	aa = cy
	goto j
a:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = s
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 40
	m.StepsLeft = b
	return 0
k:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	g = cG
	goto l
m:
	cI = m.G0
	bk = cI - 16
	m.G0 = bk
	bl = 1
	H = bl
	aK = base.B2i32(bl < y)
	u = bk
	goto n
o:
	if aK != 0 {
		bp = 2
		cL = *(*int32)(unsafe.Add(a, uint32(y<<(uint(bp)%32)+f-4)))
		ab = cL
		ac = bp
		goto p
	}
	bm = base.B2i32(y != 1)
	if y != 1 {
		P = y
		aB = f
		aC = H
		aD = bm
		aE = Y
		aF = aJ
		aG = Z
		aH = aa
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = 1
	bo = 2
	D = bn
	A = bn
	aM = bm
	d = bo
	v = bo
	e = cK
	goto c
q:
	m.StepsLeft = b - 1
	cN = Fn7670(m, ab, 8, 25247684, 25247199)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = y
		k = f
		l = H
		n = ab
		o = Y
		p = ac
		q = Z
		r = aa
		s = 0
		goto a
	}
	ad = cN
	goto r
s:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = y - base.B2i32(ad != 2)
	aL = base.B2i32(bs != 1)
	if aL != 0 {
		cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
		bt = bs
		bu = 2
		bv = aL
		bw = cQ
		bx = br
		goto t
	}
	D = 1
	A = H
	aM = aL
	d = ad
	v = ac
	e = br
	goto c
u:
	if uint32(D) <= uint32(A) {
		goto ay
	}
	by = A << 2
	cS = *(*int32)(unsafe.Add(a, uint32(by+f)))
	I = by
	B = A + 1
	E = cS
az:
	if D != B {
		P = D
		aB = f
		aC = I
		aD = B
		aE = d
		aF = v
		aG = e
		aH = E
		goto d
	}
	cT = base.B2i32(i == 0)
	if i == 0 {
		Q = cT
		R = f
		S = I
		T = B
		U = d
		V = v
		W = e
		X = E
		goto b
	}
	bz = i & 3
	if bz != 0 {
		Q = bz
		R = f
		S = I
		T = B
		U = d
		V = v
		W = e
		X = E
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	cU = base.B2i32(bA&31 != 12)
	if bA&31 != 12 {
		Q = cU
		R = f
		S = I
		T = B
		U = d
		V = v
		W = e
		X = E
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bC = bB & -2
	aN = bC
	ae = bC
	af = bB
	bD = B
	h = E
	goto v
ay:
	I = A
	B = A
	E = 2
	goto az
w:
	J = aN
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = base.B2i32(J == 27709888)
	if J == 27709888 {
		bG = J
		bH = bE
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if aO != 0 {
		J = aO
		goto aA
	}
	aP = aO
	aQ = bE
	goto x
y:
	m.StepsLeft = b - 1
	Fn5122(m, ae, 27709888)
	a = m.M
	b = m.StepsLeft
	bF = 1
	cX = m.G1
	if cX == bF {
		j = aP
		k = ae
		l = af
		n = aQ
		o = d
		p = v
		q = e
		r = h
		s = bF
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bI = i + 20
	if af&1 == 0 {
		goto aB
	}
	ag = bI
aC:
	if v == 2 {
		goto aD
	}
	aR = v >> 1
aE:
	*(*int32)(unsafe.Add(a, uint32(ag)+84)) = aR
	bJ = h >> 1
	if h != 2 {
		goto aF
	}
	bK = 0
aG:
	c = ag
	K = bK
	ah = aR
	L = bJ
	w = ag + 20
	goto D
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	ag = c0
	goto aC
aD:
	aR = -1
	goto aE
aF:
	bK = bJ
	goto aG
E:
	bL = 8
	m.StepsLeft = b - 1
	c2 = Fn1782(m, w, ah, bL, -15, bL, K, 25340607, 56)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = K
		l = ah
		n = L
		o = d
		p = w
		q = e
		r = h
		s = 2
		goto a
	}
	C = c2
	goto F
G:
	if C != 0 {
		be = c
		cf = K
		bf = C
		cg = L
		ch = d
		ci = w
		cj = e
		ck = h
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 | 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	ai = base.B2i32(d == 2)
	goto H
I:
	if ai != 0 {
		bN = ai
		al = L
		goto M
	}
	aj = c + 136
	ak = c + 132
	goto J
K:
	m.StepsLeft = b - 1
	c8 = Fn6362(m, d, ak, aj, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = c
		k = aj
		l = C
		n = ak
		o = d
		p = w
		q = e
		r = h
		s = 3
		goto a
	}
	bM = c8
	goto L
N:
	db = *(*int32)(unsafe.Add(a, uint32(c)+136))
	am = base.B2i32(db == 0)
	goto O
P:
	if am != 0 {
		as = am
		at = C
		au = al
		av = d
		goto Z
	}
	an = u + 12
	goto Q
R:
	de = m.G1
	if de == 2 {
		goto aH
	}
	ao = d
	aS = an
aI:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aJ
	}
	bP = 0
aK:
	if base.B2i32(dl == 0)|base.B2i32(bP == 0) != 0 {
		goto aL
	}
	bR = ao
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		j = c
		k = an
		l = C
		n = al
		o = d
		p = w
		q = e
		r = h
		s = 4
		goto a
	}
	N = bT
	goto S
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bO)))
	dk = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ao = dj
	aS = dk
	goto aI
aO:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bQ
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ao
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aS
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	bT = 0
	goto e
aJ:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bP = ds
	goto aK
aL:
	bQ = 0
	m.StepsLeft = b - 1
	dt = Fn10528(m, ao, aS, bQ)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aO
	}
	bR = dt
	goto aM
aN:
	bT = bR
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = N
	dH = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ap = dL
	aq = dI
	ar = dK
	goto U
V:
	m.StepsLeft = b - 1
	dN = Fn10530(m, aq, ar, N, ap)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		j = c
		k = ap
		l = aq
		n = ar
		o = N
		p = w
		q = e
		r = h
		s = 5
		goto a
	}
	aT = dN
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aT
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dQ
	goto Y
aa:
	dS = *(*int32)(unsafe.Add(a, _consts[15]))
	aw = dS
	goto ab
ac:
	aU = 0
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aV = e
	ay = aw
	bU = aU
	bV = aU
aQ:
	d3 = m.G1
	if d3 == 2 {
		goto aR
	}
	bW = aU
aS:
	ea = m.G1
	if ea == 0 {
		goto aT
	}
	aX = bU
	aY = bV
aU:
	ec = m.G1
	bY = 0
	if base.B2i32(ec == bY)|base.B2i32(bW == bY) != 0 {
		goto aV
	}
	b0 = ay
aW:
	ef = m.G1
	if ef == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ep = m.G1
	if ep == 1 {
		j = aw
		k = as
		l = at
		n = au
		o = av
		p = w
		q = e
		r = h
		s = 6
		goto a
	}
	aZ = b1
	goto ad
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aV = dZ
	ay = d0
	bU = d2
	bV = d1
	goto aQ
aY:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bZ
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aV
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aX
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	b1 = 0
	goto f
aR:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bW = d9
	goto aS
aT:
	eb = m.G0
	aW = eb - 16
	m.G0 = aW
	bX = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bX
	aX = bX
	aY = aW
	goto aU
aV:
	bZ = 0
	m.StepsLeft = b - 1
	ed = Fn10897(m, aX, aV, ay, bZ)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aY
	}
	b0 = ed
	goto aW
aX:
	m.G0 = aY + 16
	b1 = b0
	goto f
ae:
	aA = aZ
	goto af
ag:
	if aA != 0 {
		ca = aA
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	a0 = b2
	goto ah
ai:
	a1 = 0
	b3 = 2
	et = m.G1
	if et == b3 {
		goto aZ
	}
	a2 = 1224
	a3 = i
	a4 = a1
	a5 = b3
	O = u
	b4 = a1
a0:
	eE = m.G1
	if eE == 2 {
		goto a1
	}
	b5 = a1
a2:
	eL = m.G1
	if eL == 0 {
		goto a3
	}
	a7 = b4
a4:
	eN = m.G1
	b6 = 0
	if base.B2i32(eN == b6)|base.B2i32(b5 == b6) != 0 {
		goto a5
	}
	b7 = O
a6:
	eQ = m.G1
	if eQ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e0 = m.G1
	if e0 == 1 {
		j = a0
		k = as
		l = at
		n = au
		o = av
		p = w
		q = e
		r = h
		s = 7
		goto a
	}
	b9 = b8
	goto aj
aZ:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 24
	ex = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a2 = ey
	a3 = ez
	a4 = eA
	a5 = eB
	O = eC
	b4 = eD
	goto a0
a8:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = a7
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	b8 = 0
	goto g
a1:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	b5 = eK
	goto a2
a3:
	eM = m.G0
	a6 = eM - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = O
	a7 = a6
	goto a4
a5:
	m.StepsLeft = b - 1
	eO = Fn5296(m, a2, a3, a4, a5, O)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto a8
	}
	b7 = eO
	goto a6
a7:
	m.G0 = a7 + 16
	b8 = b7
	goto g
al:
	m.G0 = u + 16
	m.StepsLeft = b
	return i
am:
	e3 = m.G1
	if e3 == 2 {
		goto a9
	}
	aI = P
	a9 = 1
	ba = 3
ba:
	fb = m.G1
	if fb == 2 {
		goto bb
	}
	bb = 0
bc:
	fi = m.G1
	cb = 0
	if base.B2i32(fi == cb)|base.B2i32(bb == cb) != 0 {
		goto bd
	}
	bc = aI
be:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(bb == 1) != 0 {
		goto bf
	}
bg:
	fn = m.G1
	if fn == 0 {
		goto bh
	}
bi:
	fx = m.G1
	if fx == 1 {
		j = P
		k = aB
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		s = 8
		goto a
	}
	goto an
a9:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	aI = e8
	a9 = e9
	ba = fa
	goto ba
h:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = ce
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ba
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 12
	goto bi
bb:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bb = fh
	goto bc
bd:
	m.StepsLeft = b - 1
	fj = Fn10850(m, aI, a9, ba)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		cd = aI
		ce = 0
		goto h
	}
	bc = fj
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5256(m, bc)
	a = m.M
	b = m.StepsLeft
	cc = 1
	fm = m.G1
	if fm == cc {
		cd = bc
		ce = cc
		goto h
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	Fn5123(m, i, 25269427)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		j = Q
		k = R
		l = S
		n = T
		o = U
		p = V
		q = W
		r = X
		s = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	fD = *(*int32)(unsafe.Add(a, uint32(be)+44))
	bg = fD
	goto au
av:
	m.StepsLeft = b - 1
	Fn1915(m, bf, bg)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		j = bg
		k = cf
		l = bf
		n = cg
		o = ch
		p = ci
		q = cj
		r = ck
		s = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dh, di, dj, dk, dl, v, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var T, U, s, bO, bP, bQ, bR, A, B, dv, dw, dx, dy, dz, dA, dB int32
	var f, dC, bS, bT, C, V, W, au, dD, dE, bU, dF, bV, bW, bX, dG int32
	var t, av, d, e, dH, bY, dI, dJ, dK, dL, dM, bZ, dN, dO, aw, aZ int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, b0, dX, dY, b1, dZ, d0, d1, d2 int32
	var d3, d4, d5, b2, d6, d7, d8, b3, d9, a0, ea, X, eb, b4, b5, F int32
	var a1, g, h, ec, ax, a2, a3, ed, b6, ee, ef, a4, eg, b7, a5, b8 int32
	var b9, ay, c, Y, eh, ca, ei, cb, ej, ek, el, em, en, eo, ep, y int32
	var eq, er, es, et, eu, ev, ew, cc, ex, cd, ey, ez, eA, ce, eB, eC int32
	var cf, cg, eD, eE, eF, eG, eH, eI, ch, eJ, eK, eL, eM, eN, ci, eO int32
	var Z, eP, cj, ck, aa, cl, eQ, eR, w, cm, eS, eT, eU, a6, eV, G int32
	var eW, H, eX, cn, eY, I, eZ, e0, e1, e2, e3, ab, e4, e5, e6, e7 int32
	var e8, az, co, cp, cq, cr, e9, fa, fb, fc, fd, fe, ff, aA, fg, fh int32
	var cs, ct, cu, a7, fi, fj, ac, ad, ae, aB, fk, cv, aC, fl, cw, fm int32
	var fn, af, fo, cx, J, cy, fp, cz, aD, fq, fr, cA, fs, K, ft, a8 int32
	var fu, aE, fv, fw, a9, fx, fy, cB, fz, ba, bb, bc, bd, fA, fB, fC int32
	var fD, fE, fF, ag, fG, fH, fI, cC, fJ, be, fK, ah, fL, fM, fN, bf int32
	var fO, u, D, fP, fQ, fR, fS, aF, fT, bg, fU, fV, cD, cE, cF, cG int32
	var aG, fW, fX, cH, L, fY, cI, cJ, cK, cL, bh, aH, fZ, f0, f1, bi int32
	var f2, aI, cM, cN, cO, E, N, f3, f4, cP, cQ, f5, O, f6, f7, f8 int32
	var f9, ga, ai, gb, gc, gd, ge, gf, aJ, cR, cS, cT, cU, gg, gh, gi int32
	var gj, gk, gl, gm, aK, gn, gp, cV, cW, cX, bj, gq, gr, aj, ak, al int32
	var aL, gs, cY, aM, gt, cZ, gu, gv, am, gw, c0, P, c1, gx, c2, aN int32
	var gy, gz, c3, gA, Q, gB, bk, gC, aO, gD, gE, bl, gF, gG, c4, gH int32
	var bm, bn, bo, bp, gI, gJ, gK, gL, gM, gN, an, gO, gP, gQ, c5, gR int32
	var bq, gS, aP, gT, gU, gV, aQ, gW, gX, gY, c6, aR, ao, aS, aT, gZ int32
	var br, bs, bt, bu, bv, bw, bx, by, g0, g1, aU, g2, g3, g4, aV, R int32
	var S, ap, aq, ar, as, at, g5, g6, aW, g7, g8, g9, c7, bz, bA, bB int32
	var bC, bD, bE, bF, ha, hb, aX, hc, hd, he, c8, bG, bH, bI, bJ, bK int32
	var bL, bM, hf, hg, aY, hh, hi, hj, c9, da, db, dc, dd, de, df, dg int32
	var hk, hl, bN, hm, hn, ho, i, j, k, l, n, o, p, q, r, hp int32
	var hq, hr, hs, ht, hu, x, hv, hw, hx int32
	_ = gU
	z = 0
	dh = m.G1
	if dh == 2 {
		goto m
	}
	T = l0
	U = l1
	s = l2
	bO = z
	bP = z
	bQ = z
	bR = z
	A = z
	B = z
n:
	dv = m.G1
	if dv == 2 {
		goto o
	}
	f = z
p:
	dC = m.G1
	if dC == 0 {
		goto q
	}
	C = bO
	V = bP
	W = bQ
	au = bR
r:
	dD = m.G1
	if dD == 0 {
		goto s
	}
	t = T
	av = U
	d = V
	e = au
t:
	dH = m.G1
	bY = 0
	if base.B2i32(dH == bY)|base.B2i32(f == bY) != 0 {
		goto u
	}
	a0 = av
v:
	ea = m.G1
	if ea == 0 {
		goto w
	}
	F = a0
	a1 = C
	g = A
	h = B
x:
	ec = m.G1
	if ec == 0 {
		goto y
	}
	a3 = a1
z:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
B:
	ef = m.G1
	if ef == 0 {
		goto C
	}
	a4 = a3
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	ay = F
	c = s
	Y = a4
F:
	eh = m.G1
	if Y != 0 {
		goto G
	}
	ca = 1
H:
	if ca != 0 {
		goto I
	}
	aa = ay
	cl = Y
J:
	eQ = m.G1
	eR = m.G1
	if eR != 0 {
		goto K
	}
	w = base.B2i32(e == 0)
L:
	if w != 0 {
		goto M
	}
	cm = 1
N:
	if cm != 0 {
		goto O
	}
	G = aa
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	H = t
R:
	eX = m.G1
	if H != 0 {
		goto S
	}
	cn = 1
T:
	if cn != 0 {
		goto U
	}
	ah = G
V:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	bf = H
X:
	fO = m.G1
	if fO == 0 {
		aR = bf
		ao = ah
		aS = w
		aT = d
		goto b
	}
	u = bf
	D = ah
Y:
	fP = m.G1
	if fP == 0 {
		goto Z
	}
	aF = w
aa:
	fT = m.G1
	if fT == 0 {
		goto ab
	}
	cK = aF
	cL = d
ac:
	bh = cK
	aH = cL
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	bi = bh
af:
	f2 = m.G1
	if f2 == 0 {
		goto ag
	}
	cN = bi
	cO = aH
ah:
	E = cN
	N = cO
f:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto ai
	}
	cP = base.B2i32(D != 2)
aj:
	if cP != 0 {
		goto ak
	}
	cQ = 1
al:
	if cQ != 0 {
		goto am
	}
	aP = D
an:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	aQ = aP
aq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
	c6 = u
as:
	aR = c6
	ao = aQ
	aS = E
	aT = N
b:
	gZ = m.G1
	if gZ == 0 {
		goto at
	}
	br = aR
	bs = ao
	bt = c
	bu = aS
	bv = aT
	bw = e
	bx = g
	by = h
au:
	g0 = m.G1
	if g0 == 0 {
		goto av
	}
	aU = br
aw:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	g4 = m.G1
	if g4 == 0 {
		goto az
	}
	aV = aU
	R = bs
	S = bt
	ap = bu
	aq = bv
	ar = bw
	as = bx
	at = by
c:
	g5 = m.G1
	if g5 == 0 {
		goto aA
	}
	aW = aV
aB:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	g9 = m.G1
	if g9 == 0 {
		goto aE
	}
	c7 = aW
	bz = R
	bA = S
	bB = ap
	bC = aq
	bD = ar
	bE = as
	bF = at
aF:
	ha = m.G1
	if ha == 0 {
		goto aG
	}
	aX = c7
aH:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	he = m.G1
	if he == 0 {
		goto aK
	}
	c8 = aX
	bG = bz
	bH = bA
	bI = bB
	bJ = bC
	bK = bD
	bL = bE
	bM = bF
aL:
	hf = m.G1
	if hf == 0 {
		goto aM
	}
	aY = c8
aN:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 13) != 0 {
		goto aO
	}
aP:
	hj = m.G1
	if hj == 0 {
		goto aQ
	}
	c9 = aY
	da = bG
	db = bH
	dc = bI
	dd = bJ
	de = bK
	df = bL
	dg = bM
aR:
	hk = m.G1
	if hk == 0 {
		goto aS
	}
	bN = c9
aT:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	ho = m.G1
	if ho == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 36
	dl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	do = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+32))
	du = *(*int32)(unsafe.Add(a, uint32(v)+4))
	T = dm
	U = du
	s = dn
	bO = do
	bP = dp
	bQ = dq
	bR = dr
	A = ds
	B = dt
	goto n
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = r
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 36
	m.StepsLeft = b
	return 0
o:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	f = dB
	goto p
q:
	bS = m.G0
	bT = bS - 16
	m.G0 = bT
	C = bS
	V = 2
	W = bT
	au = 1
	goto r
s:
	switch T {
	case 0:
		bV = T
		bW = V
		bX = au
	case 1:
		bU = V
		goto g
	case 2:
		goto aX
	default:
		br = T
		bs = U
		bt = s
		bu = C
		bv = V
		bw = au
		bx = A
		by = B
		goto au
	}
aY:
	dG = *(*int32)(unsafe.Add(a, _consts[18]))
	t = bV
	av = dG
	d = bW
	e = bX
	goto t
g:
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	bV = dF >> 1
	bW = bU
	bX = 0
	goto aY
aX:
	dE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bU = dE
	goto g
u:
	dI = m.G1
	if dI == 2 {
		goto aZ
	}
	aw = s
	aZ = av
a0:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto a1
	}
	b0 = 0
a2:
	if base.B2i32(dP == 0)|base.B2i32(b0 == 0) != 0 {
		goto a3
	}
	b1 = aw
a4:
	dZ = m.G1
	if dZ == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d9 = m.G1
	if d9 == 1 {
		i = t
		j = av
		k = s
		l = C
		n = d
		o = e
		p = A
		q = B
		r = 0
		goto a
	}
	a0 = b3
	goto v
aZ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aw = dN
	aZ = dO
	goto a0
a6:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aw
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aZ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	b3 = 0
	goto h
a1:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	b0 = dW
	goto a2
a3:
	m.StepsLeft = b - 1
	dX = Fn10692(m, aw, aZ, 2)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto a6
	}
	b1 = dX
	goto a4
a5:
	b3 = b1
	goto h
w:
	if a0&-3 != 0 {
		goto a7
	}
	X = 27710084
a8:
	if s == 0 {
		aV = t
		R = X
		S = s
		ap = C
		aq = d
		ar = e
		as = A
		at = B
		goto c
	}
	if s&3 != 0 {
		aV = t
		R = X
		S = s
		ap = C
		aq = d
		ar = e
		as = A
		at = B
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if eb&31 != 12 {
		aV = t
		R = X
		S = s
		ap = C
		aq = d
		ar = e
		as = A
		at = B
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b5 = b4 & -2
	F = X
	a1 = b5
	g = b4
	h = b5
	goto x
a7:
	X = 27710020
	goto a8
y:
	ax = a1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ax {
		a4 = ax
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	if a2 != 0 {
		ax = a2
		goto a9
	}
	a3 = a2
	goto z
A:
	m.StepsLeft = b - 1
	Fn5122(m, h, F)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ee = m.G1
	if ee == b6 {
		i = t
		j = F
		k = s
		l = a3
		n = d
		o = e
		p = g
		q = h
		r = b6
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b7 = s + 20
	if g&1 == 0 {
		goto ba
	}
	b8 = b7
bb:
	b9 = 2
	ay = b9
	c = b8
	Y = base.B2i32(d == b9)
	goto F
ba:
	a5 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if a5 == 0 {
		c7 = t
		bz = F
		bA = a5
		bB = a4
		bC = d
		bD = e
		bE = g
		bF = h
		goto aF
	}
	b8 = a5
	goto bb
G:
	ca = eh
	goto H
I:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 2) != 0 {
		goto bc
	}
	Z = ay
bd:
	eP = m.G1
	if eP == 0 {
		goto be
	}
	ck = Y
bf:
	aa = Z
	cl = ck
	goto J
bc:
	cb = 0
	ej = m.G1
	if ej == 2 {
		goto bg
	}
	y = d
bh:
	eq = m.G1
	if eq == 2 {
		goto bi
	}
	cc = cb
bj:
	ex = m.G1
	if ex != 0 {
		goto bk
	}
	cd = base.B2i32(y == 0)
bl:
	ey = m.G1
	if ey == 0 {
		goto bm
	}
bn:
	eA = m.G1
	ce = 0
	if base.B2i32(eA == ce)|base.B2i32(cc == ce) != 0 {
		goto bo
	}
	cf = y
bp:
	cg = cf
bq:
	eD = m.G1
	if eD == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eO = m.G1
	if eO == 1 {
		i = t
		j = ay
		k = c
		l = Y
		n = d
		o = e
		p = g
		q = h
		r = 2
		goto a
	}
	Z = ci
	goto bd
bg:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	y = ep
	goto bh
bs:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + ch
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = y
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + ch
	ci = 0
	goto i
bi:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	cc = ew
	goto bj
bk:
	cd = cb
	goto bl
bm:
	if cd != 0 {
		goto j
	}
	if y&3 != 0 {
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(y)))
	if ez&31 == 5 {
		cg = y
		goto bq
	}
j:
	goto bn
bo:
	m.StepsLeft = b - 1
	eB = Fn7671(m, y, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bs
	}
	cf = eB
	goto bp
br:
	ci = cg
	goto i
be:
	cj = base.B2i32(Z == 2)
	if Z == 2 {
		c8 = t
		bG = Z
		bH = c
		bI = cj
		bJ = d
		bK = e
		bL = g
		bM = h
		goto aL
	}
	ck = cj
	goto bf
K:
	w = cl
	goto L
M:
	cm = eQ
	goto N
O:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 3) != 0 {
		goto bt
	}
	a6 = aa
bu:
	eV = m.G1
	if eV == 0 {
		aR = t
		ao = a6
		aS = w
		aT = d
		goto b
	}
	G = a6
	goto P
bt:
	m.StepsLeft = b - 1
	eT = Fn2022(m, c, aa)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = t
		j = aa
		k = c
		l = w
		n = d
		o = e
		p = g
		q = h
		r = 3
		goto a
	}
	a6 = eT
	goto bu
Q:
	if t != 0 {
		u = t
		D = G
		goto Y
	}
	H = base.B2i32(G != 2)
	goto R
S:
	cn = eX
	goto T
U:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 4) != 0 {
		goto bv
	}
	be = G
bw:
	fK = m.G1
	if fK == 0 {
		aR = H
		ao = be
		aS = w
		aT = d
		goto b
	}
	ah = be
	goto V
bv:
	I = 0
	eZ = m.G1
	if eZ == 2 {
		goto bx
	}
	az = I
	co = I
	cp = I
	cq = I
	cr = I
by:
	e9 = m.G1
	if e9 == 2 {
		goto bz
	}
	aA = I
bA:
	fg = m.G1
	if fg == 0 {
		goto bB
	}
	ac = co
	ad = cp
	ae = cq
	aB = cr
bC:
	fk = m.G1
	if fk == 0 {
		goto bD
	}
	aC = az
bE:
	fl = m.G1
	cw = 0
	if base.B2i32(fl == cw)|base.B2i32(aA == cw) != 0 {
		goto bF
	}
	af = ac
bG:
	fo = m.G1
	if fo == 0 {
		goto bH
	}
	J = aC
	cy = af
bI:
	fp = m.G1
	if fp == 0 {
		goto bJ
	}
	aD = cy
bK:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aA == 1) != 0 {
		goto bL
	}
	K = aD
bM:
	ft = m.G1
	if ft == 0 {
		goto bN
	}
	a8 = ad
bO:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aA == 2) != 0 {
		goto bP
	}
	a9 = J
bQ:
	fx = m.G1
	if fx == 0 {
		goto bR
	}
bS:
	cB = K
bT:
	fz = m.G1
	if fz == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fJ = m.G1
	if fJ == 1 {
		i = H
		j = G
		k = c
		l = w
		n = d
		o = e
		p = g
		q = h
		r = 4
		goto a
	}
	be = cC
	goto bw
bx:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 20
	e3 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	az = e4
	co = e8
	cp = e5
	cq = e6
	cr = e7
	goto by
d:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bd
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aB
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	cC = 0
	goto k
bz:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aA = ff
	goto bA
bB:
	fh = m.G0
	cs = fh - 16
	m.G0 = cs
	ct = az + 17
	cu = 24
	if uint32(cu) < uint32(ct) {
		goto bV
	}
	a7 = cu
bW:
	m.StepsLeft = b - 1
	fi = Fn5801(m, a7)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = base.B2i32(fi == 0)
	ad = a7
	ae = cs
	aB = fj
	goto bC
bV:
	a7 = ct
	goto bW
bD:
	if ac != 0 {
		J = az
		cy = ac
		goto bI
	}
	m.StepsLeft = b - 1
	cv = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cv
	aC = cv
	goto bE
bF:
	m.StepsLeft = b - 1
	fm = Fn5647(m, aC, aB, 5, ad)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		ba = aC
		bb = ac
		bc = ad
		bd = 0
		goto d
	}
	af = fm
	goto bG
bH:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(af+16))) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(af+12))) = cx
	cB = af
	goto bT
bJ:
	m.StepsLeft = b - 1
	cz = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cz
	aD = cz
	goto bK
bL:
	m.StepsLeft = b - 1
	fr = Fn5647(m, aD, aB, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fs = m.G1
	if fs == cA {
		ba = J
		bb = aD
		bc = ad
		bd = cA
		goto d
	}
	K = fr
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(K+20))) = J
	*(*int64)(unsafe.Add(a, uint32(K+12))) = 0
	a8 = K + 16
	goto bO
bP:
	aE = 1
	m.StepsLeft = b - 1
	fv = Fn5849(m, aE, J, aE, aE)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == aE {
		ba = J
		bb = K
		bc = a8
		bd = 2
		goto d
	}
	a9 = fv
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(fy)
	goto bS
bU:
	m.G0 = ae + 16
	cC = cB
	goto k
W:
	m.StepsLeft = b - 1
	fM = Fn9526(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = H
		j = ah
		k = c
		l = w
		n = d
		o = e
		p = g
		q = h
		r = 5
		goto a
	}
	bf = fM
	goto X
Z:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(uint32(u) <= uint32(fR-fS))
	goto aa
ab:
	if aF != 0 {
		E = aF
		N = d
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = fU - fV
	cE = c + 8
	if cE != bg {
		goto bX
	}
	L = cD
bY:
	fY = base.B2i32(uint32(u) <= uint32(L))
	if uint32(u) <= uint32(L) {
		E = fY
		N = L
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cJ = base.B2i32(cI == 2)
	if cI == 2 {
		c9 = u
		da = D
		db = c
		dc = cJ
		dd = L
		de = e
		df = g
		dg = h
		goto aR
	}
	cK = cJ
	cL = L
	goto ac
bX:
	cF = bg
	cG = cD
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aG)))
	cH = fW - fX + cG
	if cE != aG {
		cF = aG
		cG = cH
		goto bZ
	}
	L = cH
	goto bY
ae:
	m.StepsLeft = b - 1
	f0 = Fn1991(m, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		i = u
		j = D
		k = c
		l = bh
		n = aH
		o = e
		p = g
		q = h
		r = 6
		goto a
	}
	bi = f0
	goto af
ag:
	aI = bi + aH
	cM = base.B2i32(uint32(aI) < uint32(u))
	if uint32(aI) < uint32(u) {
		bh = cM
		aH = aI
		goto ad
	}
	cN = cM
	cO = aI
	goto ah
ai:
	cP = E
	goto aj
ak:
	cQ = f3
	goto al
am:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 7) != 0 {
		goto b0
	}
	bq = D
b1:
	gS = m.G1
	if gS == 0 {
		aQ = bq
		goto aq
	}
	aP = bq
	goto an
b0:
	O = 0
	f6 = m.G1
	if f6 == 2 {
		goto b2
	}
	aJ = O
	cR = O
	cS = O
	cT = O
	cU = O
b3:
	gg = m.G1
	if gg == 2 {
		goto b4
	}
	aK = O
b5:
	gn = m.G1
	if gn == 0 {
		goto b6
	}
	aj = cR
	ak = cS
	al = cT
	aL = cU
b7:
	gs = m.G1
	if gs == 0 {
		goto b8
	}
	aM = aJ
b9:
	gt = m.G1
	cZ = 0
	if base.B2i32(gt == cZ)|base.B2i32(aK == cZ) != 0 {
		goto ca
	}
	am = aj
cb:
	gw = m.G1
	if gw == 0 {
		goto cc
	}
	P = aM
	c1 = am
cd:
	gx = m.G1
	if gx == 0 {
		goto ce
	}
	aN = c1
cf:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(aK == 1) != 0 {
		goto cg
	}
	Q = aN
ch:
	gB = m.G1
	if gB == 0 {
		goto ci
	}
	bk = ak
cj:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(aK == 2) != 0 {
		goto ck
	}
	bl = P
cl:
	gF = m.G1
	if gF == 0 {
		goto cm
	}
cn:
	c4 = Q
co:
	gH = m.G1
	if gH == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gR = m.G1
	if gR == 1 {
		i = u
		j = D
		k = c
		l = E
		n = N
		o = e
		p = g
		q = h
		r = 7
		goto a
	}
	bq = c5
	goto b1
b2:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 20
	ga = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(ai)))
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aJ = gb
	cR = gf
	cS = gc
	cT = gd
	cU = ge
	goto b3
e:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = bp
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bm
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aL
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	c5 = 0
	goto l
b4:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	aK = gm
	goto b5
b6:
	gp = m.G0
	cV = gp - 16
	m.G0 = cV
	cW = aJ + 17
	cX = 24
	if uint32(cX) < uint32(cW) {
		goto cq
	}
	bj = cX
cr:
	m.StepsLeft = b - 1
	gq = Fn5801(m, bj)
	a = m.M
	b = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = base.B2i32(gq == 0)
	ak = bj
	al = cV
	aL = gr
	goto b7
cq:
	bj = cW
	goto cr
b8:
	if aj != 0 {
		P = aJ
		c1 = aj
		goto cd
	}
	m.StepsLeft = b - 1
	cY = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cY
	aM = cY
	goto b9
ca:
	m.StepsLeft = b - 1
	gu = Fn5647(m, aM, aL, 5, ak)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		bm = aM
		bn = aj
		bo = ak
		bp = 0
		goto e
	}
	am = gu
	goto cb
cc:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(am+16))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(am+12))) = c0
	c4 = am
	goto co
ce:
	m.StepsLeft = b - 1
	c2 = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c2
	aN = c2
	goto cf
cg:
	m.StepsLeft = b - 1
	gz = Fn5647(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gA = m.G1
	if gA == c3 {
		bm = P
		bn = aN
		bo = ak
		bp = c3
		goto e
	}
	Q = gz
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = P
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	bk = Q + 16
	goto cj
ck:
	aO = 1
	m.StepsLeft = b - 1
	gD = Fn5849(m, aO, P, aO, aO)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == aO {
		bm = P
		bn = Q
		bo = bk
		bp = 2
		goto e
	}
	bl = gD
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(gG)
	goto cn
cp:
	m.G0 = al + 16
	c5 = c4
	goto l
ao:
	m.StepsLeft = b - 1
	gU = Fn9526(m, aP, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		i = u
		j = aP
		k = c
		l = E
		n = N
		o = e
		p = g
		q = h
		r = 8
		goto a
	}
	goto ap
ar:
	m.StepsLeft = b - 1
	gX = Fn1987(m, c, aQ, u)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		i = u
		j = aQ
		k = c
		l = E
		n = N
		o = e
		p = g
		q = h
		r = 9
		goto a
	}
	c6 = gX
	goto as
at:
	m.G0 = W + 16
	m.StepsLeft = b
	return ao
av:
	*(*int32)(unsafe.Add(a, uint32(W))) = br
	g1 = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = g1
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5082(m, aU, 25362614, W)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		i = aU
		j = bs
		k = bt
		l = bu
		n = bv
		o = bw
		p = bx
		q = by
		r = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = g6
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5123(m, S, aW)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		i = aW
		j = R
		k = S
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	hb = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = hb
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5082(m, aX, 25186808, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		i = aX
		j = bz
		k = bA
		l = bB
		n = bC
		o = bD
		p = bE
		q = bF
		r = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	hg = *(*int32)(unsafe.Add(a, _consts[20]))
	aY = hg
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5082(m, aY, 25293224, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		i = aY
		j = bG
		k = bH
		l = bI
		n = bJ
		o = bK
		p = bL
		q = bM
		r = 13
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	hl = *(*int32)(unsafe.Add(a, _consts[21]))
	bN = hl
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5082(m, bN, 25292911, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = bN
		j = da
		k = db
		l = dc
		n = dd
		o = de
		p = df
		q = dg
		r = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2270(m *base.Module, l0 int32, l1 int32) {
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
	Fn2273(m, b, q)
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
	Fn2274(m, b, e)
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
	a2 = 28484728
	a3 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = a3 - L
	a4 = 28484764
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
	Fn2274(m, b, f)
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
	br = 28484728
	bs = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bs - O
	bt = 28484764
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
	Fn2275(m, b, D)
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
	Fn2276(m, b, E)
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
	Fn2274(m, b, d)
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
	b0 = 28484728
	b1 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = b1 - P
	b2 = 28484764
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
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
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
	bP = Fn2307(m, 25312766, u)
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
	bT = Fn2333(m, c, f, -1, 128, aX, U, aX)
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
	b3 = 28484728
	b4 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = b4 - as
	b5 = 28484764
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
	cg = Fn2334(m, C)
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
	cl = Fn2340(m, C)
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
	if cv != 27714104 {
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
	cG = 28484728
	cH = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cH - aE
	cI = 28484764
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
func Fn2380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dY = Fn2390(m, c, ag, ah, ci)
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
	Fn2339(m, n)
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
	Fn2391(m, al)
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
	ec = Fn2392(m, c)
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
	eg = Fn2393(m, c, l)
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
	ek = Fn2394(m, c, 0)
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
	eA = Fn2395(m, c, aq)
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
	Fn2391(m, as)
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
	eL = Fn2396(m, c, au)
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
	eQ = Fn2381(m, c, l)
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
func Fn2677(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bm, bn, bo, bp, bq, e, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var c, N, aH, aI, aJ, O, C, G, D, bA, bB, bC, bD, bE, bF, bG int32
	var l, bH, bI, ao, bJ, bK, P, Q, d, bL, aK, bM, bN, F, bO, bP int32
	var bQ, R, bR, bS, aL, bT, S, bU, ap, aM, bV, bW, bX, aq, bY, bZ int32
	var T, f, p, b0, b1, b2, U, b3, b4, b5, b6, V, q, b7, b8, b9 int32
	var W, ca, aN, H, cb, cc, cd, g, ce, aO, aP, cf, cg, X, E, ch int32
	var ci, cj, I, ck, aQ, Y, aR, Z, aS, aT, ar, aU, aa, aV, aW, aX int32
	var aY, as, at, ab, au, av, aZ, a0, a1, a2, a3, aw, a4, a5, a6, a7 int32
	var a8, a9, ax, ba, J, ac, ad, j, cl, bb, k, bc, cm, cn, co, cp int32
	var cq, bd, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, be, cD int32
	var cE, h, bf, ae, af, ag, bg, cF, ah, ay, az, aA, ai, cG, cH, aj int32
	var cI, cJ, cK, aB, cL, cM, cN, cO, cP, bh, bi, bj, cQ, cR, aC, cS int32
	var cT, aD, aE, cU, n, cV, r, s, t, u, v, w, x, y, cW, cX int32
	var cY, cZ, c0, c1, i, c2, c3, c4 int32
	var c5, c6, K, aF, bk, ak, aG, bl, al, z, c7, am, an, c8, c9, L int64
	var da, A, B int64
	_, _ = cM, cO
	o = 0
	bm = m.G1
	if bm == 2 {
		goto f
	}
	c = l0
	K = l1
	N = l2
	aH = o
	aI = o
	aJ = o
	O = o
	C = o
	G = o
	aF = 0
	D = o
g:
	bA = m.G1
	if bA == 2 {
		goto h
	}
	l = o
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	P = aH
	Q = aI
	d = aJ
k:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)|base.B2i32(l == aK) != 0 {
		goto l
	}
	F = P
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	R = Q
	ak = aF
o:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	S = F
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	al = K
	T = S
	f = R
	p = O
	z = ak
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
	U = T
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	am = al
	V = U
	q = G
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	W = V
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	an = am
	H = W
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	g = C
C:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	L = an
	X = H
	E = D
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 5) != 0 {
		goto F
	}
	I = X
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	ah = c
	ay = f
	az = p
	aA = q
	ai = E
I:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	aj = ah
K:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 6) != 0 {
		goto L
	}
	aB = aj
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	bi = aB
O:
	bj = bi
P:
	cQ = m.G1
	if cQ == 0 {
		goto Q
	}
	aC = bj
R:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 7) != 0 {
		goto S
	}
T:
	aD = I
	aE = ai
e:
	cU = m.G1
	if cU == 0 {
		goto U
	}
V:
	n = aD
b:
	cV = m.G1
	if cV == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 52
	bq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	by = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c5 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c6 = *(*int64)(unsafe.Add(a, uint32(e)+4))
	c = br
	K = c6
	N = bs
	aH = bt
	aI = bu
	aJ = bv
	O = bw
	C = by
	G = bx
	aF = c5
	D = bz
	goto g
c:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = y
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = x
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 52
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
	l = bG
	goto i
j:
	bI = m.G0
	ao = bI - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	P = bK
	Q = ao + 8
	d = ao
	goto k
l:
	m.StepsLeft = b - 1
	bM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		r = c
		A = K
		s = P
		t = Q
		u = O
		v = C
		w = G
		B = aF
		x = D
		y = 0
		goto c
	}
	F = bM
	goto m
n:
	if F != 0 {
		n = F
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bk < 16 {
		n = F
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	R = bQ
	ak = bk - 16
	goto o
p:
	m.StepsLeft = b - 1
	bS = m.T0[R].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, d, 4, ak)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bT = m.G1
	if bT == aL {
		r = c
		A = K
		s = F
		t = R
		u = O
		v = C
		w = G
		B = ak
		x = D
		y = aL
		goto c
	}
	S = bS
	goto q
r:
	if S != 0 {
		n = S
		goto b
	}
	ap = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aq = aM | (bV<<24 | bW<<16 | bX<<8)
	aG = base.I64_extend_i32_u(aq)
	if uint64(K) <= uint64(aG) {
		n = ap
		goto b
	}
	if aq == 0 {
		n = ap
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bl-16 < aG {
		n = ap
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	al = bl - 12
	T = bZ
	f = aq
	p = aM
	z = aG
	goto s
t:
	m.StepsLeft = b - 1
	b1 = m.T0[T].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, d, 4, al)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		r = c
		A = al
		s = T
		t = f
		u = p
		v = C
		w = G
		B = z
		x = D
		y = 2
		goto c
	}
	U = b1
	goto u
v:
	if U != 0 {
		n = U
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	am = c7 - 8
	V = b6
	q = b4
	goto w
x:
	m.StepsLeft = b - 1
	b8 = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, d, 8, am)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		r = c
		A = am
		s = V
		t = f
		u = p
		v = C
		w = q
		B = z
		x = D
		y = 3
		goto c
	}
	W = b8
	goto y
z:
	if W != 0 {
		n = W
		goto b
	}
	aN = f + 6
	an = base.I64_extend_i32_u(aN)
	H = aN
	goto A
B:
	m.StepsLeft = b - 1
	cc = Fn2286(m, an)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		r = c
		A = an
		s = H
		t = f
		u = p
		v = C
		w = q
		B = z
		x = D
		y = 4
		goto c
	}
	g = cc
	goto C
D:
	if g == 0 {
		goto X
	}
	if H != 0 {
		goto Y
	}
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	L = c9 - z - 16
	X = cg
	E = g + 4
	goto E
X:
	aO = 0
	c8 = *(*int64)(unsafe.Add(a, uint32(d)))
	if c8 == -2926318169871755815 {
		goto aa
	}
	aP = aO
ab:
	aD = aP
	aE = aO
	goto e
aa:
	aP = 7
	goto ab
Y:
	base.MemoryFill(m, g, int32(0), H)
	goto Z
F:
	m.StepsLeft = b - 1
	ci = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, c, E, f, L)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = c
		A = L
		s = X
		t = f
		u = p
		v = g
		w = q
		B = z
		x = E
		y = 5
		goto c
	}
	I = ci
	goto G
H:
	if I != 0 {
		ae = f
		af = p
		ag = q
		goto d
	}
	aQ = 16711935
	Y = base.I32_rotr(q, int32(24))&aQ | base.I32_rotr(q&aQ, int32(8))
	aR = 3
	Z = p & aR
	aS = 0
	if uint32(f-1) < uint32(aR) {
		goto ac
	}
	aT = Y
	ar = aS
	aU = Y
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = ar + g
	aV = 4
	aW = int32(*(*int8)(unsafe.Add(a, uint32(aa+aV))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(aa+5))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(aa+6))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(aa+7))))
	at = aT - (aW + aX + aY + as)
	ab = 255
	au = aU - (aW&ab + aX&ab + aY&ab + as&ab)
	av = ar + aV
	if f-Z != av {
		aT = at
		ar = av
		aU = au
		goto ad
	}
	if Z == 0 {
		ba = at
		J = au
		ac = as
		ad = Z
		goto ae
	}
	aZ = at
	a0 = av
	a1 = au
af:
	a2 = aZ
	a3 = a1
	aw = a0 + g + 4
	a4 = Z
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	a6 = a2 - a5
	a7 = a3 - a5&255
	a8 = 1
	a9 = aw + a8
	ax = a4 - a8
	if ax != 0 {
		a2 = a6
		a3 = a7
		aw = a9
		a4 = ax
		goto ag
	}
	ba = a6
	J = a7
	ac = a9
	ad = ax
ae:
	j = 0
	m.StepsLeft = b - 1
	cl = Fn12727(m, E)
	a = m.M
	b = m.StepsLeft
	bb = cl & 1073741823
	if uint32(bb) < 12 {
		h = j
		goto a
	}
	k = E + bb
	bc = k - 12
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bc+2))))
	if cm^27949|(cn^106) != 0 {
		h = j
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k-3))))
	if co != 57 {
		h = j
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k-9))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[31]))))
	if cq&8 == 0 {
		h = j
		goto a
	}
	bd = 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k-bd))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[31]))))
	if cs&bd == 0 {
		h = j
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k-7))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[31]))))
	if cu&8 == 0 {
		h = j
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k-6))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[31]))))
	if cw&8 == 0 {
		h = j
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(k-5))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[31]))))
	if cy&8 == 0 {
		h = j
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(k-4))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[31]))))
	if cA&8 == 0 {
		h = j
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k-2))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[31]))))
	if cC&8 == 0 {
		h = j
		goto a
	}
	be = 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(k-be))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[31]))))
	h = int32(uint32(cE)>>3) & be
a:
	if h == 0 {
		ae = J
		af = ac
		ag = ad
		goto d
	}
	bf = 0
	if base.B2i32(ba != bf)&base.B2i32(J != bf) != 0 {
		ae = J
		af = ac
		ag = ad
		goto d
	}
	da = *(*int64)(unsafe.Add(a, uint32(d)))
	if da != -2926318169871755815 {
		ae = J
		af = ac
		ag = ad
		goto d
	}
	aD = 0
	aE = E
	goto e
d:
	bg = 0
	cF = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = base.B2i32(cF == bg)
	ay = ae
	az = af
	aA = ag
	ai = bg
	goto I
ac:
	aZ = Y
	a0 = aS
	a1 = Y
	goto af
J:
	if ah != 0 {
		bj = ah
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, _consts[23]))
	aj = cH
	goto K
L:
	m.StepsLeft = b - 1
	cJ = m.T0[aj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		r = aj
		A = L
		s = I
		t = ay
		u = az
		v = g
		w = aA
		B = z
		x = ai
		y = 6
		goto c
	}
	aB = cJ
	goto M
N:
	cM = 28484728
	cN = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cN - aB
	cO = 28484764
	cP = *(*int32)(unsafe.Add(a, _consts[25]))
	bh = cP - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bh
	bi = bh
	goto O
Q:
	cR = *(*int32)(unsafe.Add(a, _consts[26]))
	aC = cR
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		r = aC
		A = L
		s = I
		t = ay
		u = az
		v = g
		w = aA
		B = z
		x = ai
		y = 7
		goto c
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bf = Fn2966(m, b, t)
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[32]))))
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
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[32]))))
	if bn == 0 {
		d = h
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[32]))))
	if bp == 0 {
		goto ah
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[32]))))
	if br == 0 {
		goto ai
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[32]))))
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
	bF = Fn2966(m, b, z)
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
	bS = Fn2966(m, b, B)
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
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(aB)%32)))+uint32(_consts[33]))))
		*(*uint8)(unsafe.Add(a, uint32(cb+cc+aB))) = uint8(cd)
		ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aC = ce + cf + 5
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[33]))))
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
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
func Fn3406(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, b, d, ah int32
	var T, D, p, aZ, E, a0, a1, a2, a3, a4, a5, a6, g, a7, ai, a8 int32
	var a9, aj, F, U, ba, ak, al, e, o, bb, am, V, bc, an, bd, be int32
	var bf, W, bg, bh, ao, bi, ap, bj, v, bk, aq, bl, bm, bn, bo, bp int32
	var G, bq, br, H, bs, bt, bu, X, bv, bw, ar, bx, by, as, at, au int32
	var av, Y, bz, bA, I, bB, bC, w, x, bD, Z, aw, ax, ay, aa, bE int32
	var az, ab, J, bF, aA, y, aB, aC, q, bG, bH, bI, r, f, ac, bJ int32
	var bK, aD, bL, aE, bM, z, bN, aF, bO, bP, bQ, bR, bS, K, bT, bU int32
	var L, bV, bW, bX, ad, bY, bZ, b0, b1, b2, aG, aH, aI, ae, b3, b4 int32
	var N, b5, b6, A, B, b7, C, O, P, Q, b8, b9, ca, cb, cc, cd int32
	var ce, cf, aJ, aK, cg, ch, ci, cj, ck, R, cl, cm, S, cn, co, cp int32
	var af, cq, cr, cs, ct, cu, aL, aM, aN, cv, cw, ag, cx, cy, h, i int32
	var j, k, l, n, cz, cA, cB, cC, cD, cE, t, cF, cG, cH int32
	_, _, _, _, _, _ = bw, bx, bZ, b1, cr, ct
	u = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	b = l0
	d = l1
	ah = u
	T = u
	D = u
	p = u
g:
	aZ = m.G1
	if aZ != 0 {
		goto h
	}
	E = d + 80
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	g = u
k:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(g == ai) != 0 {
		goto l
	}
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	F = E
	U = T
o:
	ba = m.G1
	if F != 0 {
		goto p
	}
	ak = 1
q:
	if ak != 0 {
		goto r
	}
	ax = F
	ay = U
	aa = D
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	ab = ax
	J = ay
u:
	bF = m.G1
	if J != 0 {
		goto v
	}
	aA = 1
w:
	if aA != 0 {
		goto x
	}
	C = ab
	O = J
	P = aa
	Q = p
y:
	b8 = m.G1
	b9 = m.G1
	if b9 != 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ca) <= uint32(d) {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(cb) <= uint32(d) {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(d) < uint32(cd) {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	m.StepsLeft = c
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = aT
	d = aY
	ah = aU
	T = aV
	D = aW
	p = aX
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = n
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = c
	return
h:
	E = ah
	goto i
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto k
l:
	m.StepsLeft = c - 1
	Fn3447(m, E)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		h = b
		i = E
		j = T
		k = D
		l = p
		n = 0
		goto a
	}
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	F = base.B2i32(aj == 0)
	U = aj
	goto o
p:
	ak = ba
	goto q
r:
	al = F
	e = U
	o = D
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bb = m.G1
	if bb == 0 {
		goto C
	}
	V = al
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	be = m.G1
	if be == 0 {
		goto G
	}
	W = V
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	v = W
J:
	bk = m.G1
	if v != 0 {
		goto K
	}
	aq = 1
L:
	if aq != 0 {
		goto M
	}
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	G = v
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	H = G
R:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	X = H
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	at = X
	au = o
V:
	av = at
	Y = au
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	I = av
Y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	w = I
	x = Y
b:
	bD = m.G1
	if bD == 0 {
		goto ab
	}
	aw = e
ac:
	ax = w
	ay = aw
	aa = x
	goto s
C:
	am = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am
	V = am
	goto D
E:
	m.StepsLeft = c - 1
	Fn3394(m, b, e)
	a = m.M
	c = m.StepsLeft
	an = 1
	bd = m.G1
	if bd == an {
		h = b
		i = V
		j = e
		k = o
		l = p
		n = an
		goto a
	}
	goto F
G:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+380))
	W = base.B2i32(uint32(bf) <= uint32(e))
	goto H
I:
	if W != 0 {
		goto ad
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bh) <= uint32(e) {
		goto ae
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(bi)) {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		w = ap
		x = o
		goto b
	}
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	v = base.B2i32(bj == 0)
	goto J
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	w = ao
	x = o
	goto b
K:
	aq = bk
	goto L
M:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
ag:
	bn = m.G1
	if bn == 0 {
		w = v
		x = o
		goto b
	}
	goto N
af:
	m.StepsLeft = c - 1
	Fn2274(m, b, e)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		h = b
		i = v
		j = e
		k = o
		l = p
		n = 2
		goto a
	}
	goto ag
O:
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	G = base.B2i32(bp == 0)
	goto P
Q:
	if G != 0 {
		av = G
		Y = o
		goto W
	}
	br = *(*int32)(unsafe.Add(a, _consts[23]))
	H = br
	goto R
S:
	m.StepsLeft = c - 1
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		h = b
		i = H
		j = e
		k = o
		l = p
		n = 3
		goto a
	}
	X = bt
	goto T
U:
	bw = 28484728
	ar = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ar - X
	bx = 28484764
	by = *(*int32)(unsafe.Add(a, _consts[25]))
	as = by - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = as
	at = as
	au = ar
	goto V
X:
	bA = *(*int32)(unsafe.Add(a, _consts[26]))
	I = bA
	goto Y
Z:
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = b
		i = I
		j = e
		k = Y
		l = p
		n = 4
		goto a
	}
	goto aa
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if Z != 0 {
		al = w
		e = Z
		o = x
		goto B
	}
	aw = Z
	goto ac
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ab = az
	J = base.B2i32(az == 0)
	goto u
v:
	aA = bF
	goto w
x:
	y = ab
	aB = J
	aC = aa
	q = p
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = m.G1
	if bG == 0 {
		goto ai
	}
	r = y
	f = aB
	ac = aC
aj:
	bJ = m.G1
	if bJ == 0 {
		goto ak
	}
	z = ac
al:
	bN = m.G1
	if z != 0 {
		goto am
	}
	aF = 1
an:
	if aF != 0 {
		goto ao
	}
ap:
	bR = m.G1
	if bR == 0 {
		goto aq
	}
	K = z
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
	L = K
at:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 6) != 0 {
		goto au
	}
	ad = q
av:
	bY = m.G1
	if bY == 0 {
		goto aw
	}
	aH = L
ax:
	aI = aH
	ae = ad
ay:
	b3 = m.G1
	if b3 == 0 {
		goto az
	}
	N = aI
aA:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 7) != 0 {
		goto aB
	}
aC:
	A = N
	B = ae
c:
	b7 = m.G1
	if b7 == 0 {
		goto aD
	}
aE:
	C = r
	O = f
	P = A
	Q = B
	goto y
ai:
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+380))
	r = bH
	f = y
	ac = base.B2i32(uint32(bI) <= uint32(y))
	goto aj
ak:
	if ac != 0 {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bK) <= uint32(f) {
		goto aG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bL)) {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		A = aE
		B = q
		goto c
	}
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = base.B2i32(bM == 0)
	goto al
aG:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	A = aD
	B = q
	goto c
am:
	aF = bN
	goto an
ao:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 5) != 0 {
		goto aH
	}
aI:
	bQ = m.G1
	if bQ == 0 {
		A = z
		B = q
		goto c
	}
	goto ap
aH:
	m.StepsLeft = c - 1
	Fn2274(m, b, f)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = b
		i = r
		j = f
		k = z
		l = q
		n = 5
		goto a
	}
	goto aI
aq:
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	K = base.B2i32(bS == 0)
	goto ar
as:
	if K != 0 {
		aI = K
		ae = q
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	L = bU
	goto at
au:
	m.StepsLeft = c - 1
	bW = m.T0[L].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		h = b
		i = r
		j = f
		k = L
		l = q
		n = 6
		goto a
	}
	ad = bW
	goto av
aw:
	bZ = 28484728
	b0 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = b0 - ad
	b1 = 28484764
	b2 = *(*int32)(unsafe.Add(a, _consts[25]))
	aG = b2 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aG
	aH = aG
	goto ax
az:
	b4 = *(*int32)(unsafe.Add(a, _consts[26]))
	N = b4
	goto aA
aB:
	m.StepsLeft = c - 1
	m.T0[N].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		h = b
		i = r
		j = f
		k = N
		l = ae
		n = 7
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = r
	if r != 0 {
		y = r
		aB = f
		aC = A
		q = B
		goto ah
	}
	goto aE
z:
	aJ = C
aJ:
	if aJ != 0 {
		goto aK
	}
	aK = 1
aL:
	if aK != 0 {
		goto aM
	}
aN:
	cj = m.G1
	if cj == 0 {
		goto aO
	}
	R = b
aP:
	cl = m.G1
	if cl == 0 {
		goto aQ
	}
	S = R
aR:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 9) != 0 {
		goto aS
	}
	af = S
aT:
	cq = m.G1
	if cq == 0 {
		goto aU
	}
	aM = af
aV:
	aN = aM
aW:
	cv = m.G1
	if cv == 0 {
		goto aX
	}
	ag = aN
aY:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 10) != 0 {
		goto aZ
	}
e:
	m.StepsLeft = c
	return
d:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+552))
	aJ = base.B2i32(cf == 0)
	goto aJ
A:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
aK:
	aK = b8
	goto aL
aM:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 8) != 0 {
		goto a0
	}
a1:
	ci = m.G1
	if ci == 0 {
		goto a2
	}
	goto aN
a0:
	m.StepsLeft = c - 1
	Fn2274(m, b, d)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = b
		i = C
		j = O
		k = P
		l = Q
		n = 8
		goto a
	}
	goto a1
a2:
	m.StepsLeft = c
	return
aO:
	ck = *(*int32)(unsafe.Add(a, _consts[22]))
	R = base.B2i32(ck == 0)
	goto aP
aQ:
	if R != 0 {
		aN = R
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, _consts[23]))
	S = cm
	goto aR
aS:
	m.StepsLeft = c - 1
	co = m.T0[S].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = S
		i = C
		j = O
		k = P
		l = Q
		n = 9
		goto a
	}
	af = co
	goto aT
aU:
	cr = 28484728
	cs = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cs - af
	ct = 28484764
	cu = *(*int32)(unsafe.Add(a, _consts[25]))
	aL = cu - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aL
	aM = aL
	goto aV
aX:
	cw = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = cw
	goto aY
aZ:
	m.StepsLeft = c - 1
	m.T0[ag].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = ag
		i = C
		j = O
		k = P
		l = Q
		n = 10
		goto a
	}
	goto e
	goto e
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aS = 25367615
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
	Fn2291(m, aR, aS, ag)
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
	aX = 25331218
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
	Fn2291(m, aW, aX, am)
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
	a2 = 25331223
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
	Fn2291(m, a1, a2, aq)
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
		a6 = 25331680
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
	a6 = 25285129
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
	ba = 25379388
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
	fr = Fn2296(m, B, bw)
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
	bf = 25331218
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
	Fn2291(m, be, bf, ay)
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
	bj = 25367548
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
	gF = Fn2296(m, C, bx)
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
	hn = Fn2302(m, ac, aP)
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
	hr = Fn2286(m, aP)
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
	Fn2298(m, d)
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
	hV = Fn3080(m, ae, 192, bv, bu, 0, bt, -7)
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
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a0&63)+uint32(_consts[37]))))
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
	c3 = Fn2295(m, aa, ab)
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
	Fn2351(m, G)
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
	ef = Fn2295(m, ad, ae)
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
	Fn2351(m, I)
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
	fr = Fn2295(m, ah, ai)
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
	Fn2351(m, K)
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
	gB = Fn2295(m, al, am)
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
	Fn2351(m, N)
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
	Fn2351(m, ap)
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
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ch = Fn2295(m, i, a7)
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
	co = Fn2295(m, j, at)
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
	dV = Fn2490(m, W+d, c+8)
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
	dW = Fn2490(m, ay+x, c+12)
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
	dY = Fn2490(m, aa+d+ab, c+12)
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
	dZ = Fn2490(m, aE+aD, c+12)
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
	d0 = Fn2490(m, aG+aD, c+12)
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
	dX = Fn2490(m, Y+x, c+12)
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
	cx = Fn3575(m, f, ah, p, B, l, q)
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
	Fn2351(m, r)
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
	Fn2351(m, t)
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
func Fn3774(m *base.Module, l0 int32) int32 {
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
	b9 = 28484728
	ca = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ca - am
	cb = 28484764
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
	cs = 28484728
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ct - ao
	cu = 28484764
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
	cQ = 28484728
	cR = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cR - av
	cS = 28484764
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
	Fn3778(m, c, 1, 25404644, 0)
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
	Fn3735(m, c, e)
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
func Fn3853(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, bD, bE, bF, bG, bH, f, bI, bJ, bK, bL, bM, bN, bO, bP, A int32
	var b, a1, a2, a3, J, K, e, bQ, bR, bS, bT, bU, bV, bW, i, bX int32
	var a4, a5, a6, a7, bY, bZ, ab, ac, ad, b0, a8, b1, ae, L, b2, a9 int32
	var ba, d, aM, af, j, k, b3, b4, bb, b5, b6, B, N, b7, bc, b8 int32
	var bd, b9, ca, ag, cb, be, aN, cc, cd, bf, ce, C, cf, cg, ch, bg int32
	var aO, ah, ci, cj, ck, bh, bi, bj, aP, aQ, aR, cl, O, cm, bk, bl int32
	var bm, cn, g, ai, aS, l, n, o, co, cp, bn, cq, cr, D, P, cs int32
	var bo, ct, cu, cv, aj, cw, bp, aT, cx, cy, cz, E, cA, cB, cC, bq int32
	var aU, ak, cD, br, bs, al, am, an, ao, ap, aq, cE, ar, as, at, au int32
	var av, aw, cF, Q, R, S, T, U, V, cG, cH, bt, bu, ax, ay, W int32
	var F, G, H, cI, cJ, cK, az, aA, cL, cM, cN, aV, bv, aB, aW, aC int32
	var cO, cP, bw, cQ, cR, X, Y, cS, bx, cT, cU, cV, aX, cW, by, aY int32
	var cX, cY, cZ, aD, c0, c1, bz, bA, bB, c2, c3, c4, c5, c6, c7, bC int32
	var c8, s, t, u, v, w, x, y, c9, da, db, dc, dd, de, h, df int32
	var dg, dh int32
	var di, I, aE, p, aZ, aF, aG, q, a0, aH, aI, Z, aJ, dj, dk, aK int64
	var aL, aa, z int64
	r = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	A = l0
	b = l1
	a1 = r
	a2 = r
	a3 = r
	I = 0
	J = r
	K = r
	e = r
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	i = r
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	ab = a1
	ac = a2
	ad = a3
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	d = ab
	aM = ac
	af = ad
	j = J
	k = K
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	B = aM
	N = af
	p = I
q:
	b7 = m.G1
	if N != 0 {
		goto r
	}
	bc = 1
s:
	if bc != 0 {
		goto t
	}
	aN = N
u:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	C = aN
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	bg = B
y:
	aO = bg
	ah = C
	aZ = p
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	bi = d
	bj = aO
	aP = ah
	aF = aZ
	aQ = j
	aR = k
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	g = bi
	ai = bj
	aS = aP
	l = aQ
	n = aR
	o = e
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	D = ai
	P = aS
	q = aF
F:
	cs = m.G1
	if P != 0 {
		goto G
	}
	bo = 1
H:
	if bo != 0 {
		goto I
	}
	aT = P
J:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	E = D
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	bq = aT
N:
	aU = E
	ak = bq
	a0 = q
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	al = g
	am = aU
	an = ak
	aH = a0
	ao = l
	ap = n
	aq = o
d:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	ar = al
	as = am
	at = an
	aI = aH
	au = ao
	av = ap
	aw = aq
e:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	Q = ar
	R = as
	S = at
	Z = aI
	T = au
	U = av
	V = aw
b:
	cG = m.G1
	if cG == 0 {
		goto S
	}
	bu = Q
T:
	ax = bu
	ay = R
	W = S
	aJ = Z
	F = T
	G = U
	H = V
c:
	cI = m.G1
	if cI == 0 {
		goto U
	}
	az = ax
	aA = ay
	aK = aJ
V:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto W
	}
X:
	cN = m.G1
	if cN == 0 {
		goto Y
	}
	aB = az
	aW = aA
	aC = W
Z:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	X = aB
	Y = aW
	aa = aK
ab:
	cS = m.G1
	if Y != 0 {
		goto ac
	}
	bx = 1
ad:
	if bx != 0 {
		goto ae
	}
	aY = Y
af:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	aD = X
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	bz = aY
aj:
	bA = aD
	bB = bz
ak:
	c2 = m.G1
	if c2 == 0 {
		goto al
	}
f:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
g:
	c5 = m.G1
	if c5 == 0 {
		goto an
	}
ao:
	m.StepsLeft = c
	return
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 40
	bH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	di = *(*int64)(unsafe.Add(a, uint32(f)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = bI
	b = bP
	a1 = bJ
	a2 = bK
	a3 = bL
	I = di
	J = bM
	K = bN
	e = bO
	goto i
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = x
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 40
	m.StepsLeft = c
	return
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	i = bW
	goto k
l:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	a5 = 8
	a6 = a4 << (uint(a5) % 32)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = a6 | int32(uint32(a4)>>(uint(a5)%32))
	*(*uint16)(unsafe.Add(a, uint32(a7)+2)) = uint16(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	ab = base.B2i32(bZ == 0)
	ac = a7
	ad = a6
	goto m
n:
	if ab != 0 {
		bi = ab
		bj = ac
		aP = ad
		aF = I
		aQ = J
		aR = K
		goto B
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	b1 = base.B2i32(a8 == 0)
	if a8 == 0 {
		Q = b1
		R = ac
		S = ad
		Z = I
		T = J
		U = K
		V = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	b2 = base.B2i32(L <= 0)
	if L <= 0 {
		Q = ae
		R = L
		S = b2
		Z = I
		T = J
		U = K
		V = e
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	ba = L + 9
	d = ae
	aM = L
	af = a9
	j = base.B2i32(uint32(a9) < uint32(ba))
	k = ba
	goto o
p:
	if j == 0 {
		goto ap
	}
	if af != 0 {
		goto aq
	}
	bb = 64
ar:
	aE = base.I64_extend_i32_s(bb)
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aE) < uint64(base.I64_extend_i32_u(k)) {
		aE = aE << 1
		goto as
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[38]))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = b6
	N = b5
	p = aE
	goto q
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = aM
	ah = b4
	aZ = I
	goto z
aq:
	bb = af
	goto ar
r:
	bc = b7
	goto s
t:
	b8 = m.G1
	bd = 0
	if base.B2i32(b8 == bd)|base.B2i32(i == bd) != 0 {
		goto at
	}
	ag = N
au:
	cb = m.G1
	if ag != 0 {
		goto av
	}
	be = 1
aw:
	if be == 0 {
		al = d
		am = B
		an = ag
		aH = p
		ao = j
		ap = k
		aq = e
		goto d
	}
	aN = ag
	goto u
at:
	m.StepsLeft = c - 1
	b9 = Fn2280(m)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		s = d
		t = B
		u = N
		z = p
		v = j
		w = k
		x = e
		y = 0
		goto a
	}
	ag = b9
	goto au
av:
	be = cb
	goto aw
v:
	m.StepsLeft = c - 1
	cd = Fn2289(m, B, p)
	a = m.M
	c = m.StepsLeft
	bf = 1
	ce = m.G1
	if ce == bf {
		s = d
		t = B
		u = aN
		z = p
		v = j
		w = k
		x = e
		y = bf
		goto a
	}
	C = cd
	goto w
x:
	cg = base.B2i32(C == 0)
	if C == 0 {
		al = d
		am = cg
		an = C
		aH = p
		ao = j
		ap = k
		aq = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(p)
	ch = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = ch
	goto y
A:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+ah))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = ck + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh
	Q = d
	R = bh
	S = ah
	Z = aZ
	T = j
	U = k
	V = e
	goto b
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = base.B2i32(O == 0)
	if O == 0 {
		ax = O
		ay = cm
		W = aP
		aJ = aF
		F = aQ
		G = aR
		H = e
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = bl + O
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = O
	ai = bk
	aS = bl
	l = cn
	n = bm
	o = base.B2i32(uint32(bk) < uint32(bm))
	goto D
E:
	if o == 0 {
		goto ax
	}
	if ai != 0 {
		goto ay
	}
	bn = 64
az:
	aG = base.I64_extend_i32_s(bn)
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aG) < uint64(base.I64_extend_i32_u(n)) {
		aG = aG << 1
		goto aA
	}
	cq = *(*int32)(unsafe.Add(a, _consts[38]))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = cr
	P = cq
	q = aG
	goto F
ax:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = cp
	ak = aS
	a0 = aF
	goto O
ay:
	bn = ai
	goto az
G:
	bo = cs
	goto H
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	aj = P
aC:
	cw = m.G1
	if aj != 0 {
		goto aD
	}
	bp = 1
aE:
	if bp == 0 {
		ar = g
		as = D
		at = aj
		aI = q
		au = l
		av = n
		aw = o
		goto e
	}
	aT = aj
	goto J
aB:
	m.StepsLeft = c - 1
	cu = Fn2280(m)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		s = g
		t = D
		u = P
		z = q
		v = l
		w = n
		x = o
		y = 2
		goto a
	}
	aj = cu
	goto aC
aD:
	bp = cw
	goto aE
K:
	m.StepsLeft = c - 1
	cy = Fn2289(m, D, q)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		s = g
		t = D
		u = aT
		z = q
		v = l
		w = n
		x = o
		y = 3
		goto a
	}
	E = cy
	goto L
M:
	cB = base.B2i32(E == 0)
	if E == 0 {
		ar = g
		as = E
		at = cB
		aI = q
		au = l
		av = n
		aw = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(q)
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = cC
	goto N
P:
	if g != 0 {
		goto aF
	}
aG:
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = br + g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	ax = bs
	ay = br
	W = ak
	aJ = a0
	F = l
	G = n
	H = o
	goto c
aF:
	base.MemoryCopy(m, aU+ak, l, g)
	goto aG
Q:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 7
	Q = al
	R = am
	S = an
	Z = aH
	T = ao
	U = ap
	V = aq
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 7
	ax = ar
	ay = as
	W = at
	aJ = aI
	F = au
	G = av
	H = aw
	goto c
S:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bt = cH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = bt
	goto T
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dj = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = cK
	aA = cJ
	aK = dj + dk<<37
	goto V
W:
	m.StepsLeft = c - 1
	Fn3778(m, A, aK, az, aA)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		s = az
		t = aA
		u = W
		z = aK
		v = F
		w = G
		x = H
		y = 4
		goto a
	}
	goto X
Y:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bv
	aW = aV
	aC = base.B2i32(uint32(bv) < 4)
	goto Z
aa:
	if aC == 0 {
		goto aH
	}
	if aB != 0 {
		goto aI
	}
	bw = 64
aJ:
	aL = base.I64_extend_i32_u(bw)
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aL) < 4 {
		aL = aL << 1
		goto aK
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[38]))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = cR
	Y = cQ
	aa = aL
	goto ab
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = cP
	bB = aW
	goto ak
aI:
	bw = aB
	goto aJ
ac:
	bx = cS
	goto ad
ae:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 5) != 0 {
		goto aL
	}
	aX = Y
aM:
	cW = m.G1
	if aX != 0 {
		goto aN
	}
	by = 1
aO:
	if by == 0 {
		goto f
	}
	aY = aX
	goto af
aL:
	m.StepsLeft = c - 1
	cU = Fn2280(m)
	a = m.M
	c = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		s = X
		t = Y
		u = aC
		z = aa
		v = F
		w = G
		x = H
		y = 5
		goto a
	}
	aX = cU
	goto aM
aN:
	by = cW
	goto aO
ag:
	m.StepsLeft = c - 1
	cY = Fn2289(m, X, aa)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		s = X
		t = aY
		u = aC
		z = aa
		v = F
		w = G
		x = H
		y = 6
		goto a
	}
	aD = cY
	goto ah
ai:
	if aD == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aa)
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = c1
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(bA+bB))) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3 + 4
	goto g
am:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 7
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	c6 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+57)) = uint16(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7 + bC
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8 + bC
	goto ao
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	cv = Fn3914(m, E, aV, k, g, D)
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
	cM = Fn3914(m, E, ao, k, j, y)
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
func Fn4038(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9567(m, b)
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
	Fn4003(m, b)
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
	Fn4028(m, b, L)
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
	cp = Fn4036(m, b)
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
	Fn5226(m, F)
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
	cV = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = cV
	aB = W
	goto aT
aU:
	m.StepsLeft = c - 1
	Fn5082(m, aA, 25350416, aB)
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
	dr = *(*int32)(unsafe.Add(a, _consts[19]))
	aE = dr
	aF = X
	goto a4
a5:
	m.StepsLeft = c - 1
	Fn5082(m, aE, 25350416, aF)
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
func Fn4069(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4069(m, c, i, Z)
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
	Fn4069(m, c, e, a5)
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
	ez = *(*int32)(unsafe.Add(a, _consts[19]))
	bO = ez
	bP = bd
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5082(m, bO, 25350416, bP)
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
	e5 = *(*int32)(unsafe.Add(a, _consts[19]))
	bS = e5
	bT = be
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5082(m, bS, 25350416, bT)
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
func Fn4135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cp = *(*int32)(unsafe.Add(a, _consts[39]))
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
	cr = Fn4010(m, af, Z)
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
	cy = Fn8606(m, t, ah, S, aS, aV)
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
	cJ = Fn4031(m, c, v)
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
	Fn4014(m, c, T, v, U, am)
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
	Fn4027(m, c, ad, 2)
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
	cV = Fn7453(m, ao)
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
	c5 = Fn4030(m, c, au)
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
func Fn4284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cs, ct, cu, cv, cw, i, cx, cy, cz, cA, cB, cC, cD, cE, ac int32
	var ad, bi, aC, aD, aE, aF, bj, cF, cG, cH, cI, cJ, cK, cL, u, cM int32
	var cN, bk, ae, C, cO, bl, g, c, bm, bn, bo, o, af, cP, ag, ah int32
	var bp, bq, ai, aj, ak, h, cQ, cR, br, aG, aH, cS, aI, al, aJ, bs int32
	var cT, bt, bu, bv, cU, aK, cV, aL, am, cW, cX, bw, bx, by, aM, aN int32
	var bz, cY, cZ, bA, aO, bB, bC, bD, aP, an, aQ, aR, aS, c0, bE, bF int32
	var c1, c2, c3, c4, c5, bG, c6, c7, aT, bH, c8, c9, da, db, dc, dd int32
	var de, bI, df, dg, ao, dh, aU, aV, di, bJ, dj, dk, dl, dm, dn, do int32
	var dp, dq, bK, dr, ds, dt, du, dv, D, aW, ap, E, F, G, dw, dx int32
	var dy, bL, dz, aq, dA, dB, dC, H, dD, bM, bN, j, aX, bO, bP, bQ int32
	var bR, bS, dE, aY, dF, dG, aZ, ar, a0, a1, dH, bT, as, bU, bV, q int32
	var bW, e, f, v, at, w, I, J, dI, dJ, au, dK, a2, bX, dL, x int32
	var k, r, dM, dN, bY, a3, bZ, dO, K, a4, dP, dQ, dR, a5, dS, b0 int32
	var dT, dU, a6, b1, dV, dW, a7, a8, a9, b2, dX, dY, b3, ba, b4, b5 int32
	var b6, bb, b7, dZ, d0, L, y, N, d1, av, d2, d3, d4, d5, d6, O int32
	var d7, d8, d9, ea, eb, z, aw, b8, b9, ca, ec, ed, ee, ef, eg, eh int32
	var ei, bc, ej, ek, s, cb, P, ax, ay, el, cc, em, en, Q, eo, bd int32
	var ep, be, az, eq, er, cd, aA, ce, es, bf, et, eu, bg, ev, cf, cg int32
	var ch, ew, ci, cj, ck, ex, ey, ez, eA, eB, eC, R, eD, eE, eF, cl int32
	var eG, cm, d, eH, S, T, U, V, W, X, Y, Z, eI, eJ, eK, eL int32
	var eM, eN, l, eO, eP, eQ int32
	var eR, bh, A, n, cn, aB, co, eS, B, cp, aa, ab float64
	var t, cq, cr int64
	p = 0
	cs = m.G1
	if cs == 2 {
		goto k
	}
	ac = l0
	ad = l1
	bi = p
	aC = p
	aD = p
	aE = p
	bh = float64(0)
	aF = p
	bj = p
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	u = p
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	ae = bi
	C = bj
p:
	cO = m.G1
	if cO == 0 {
		goto q
	}
	bl = aE
r:
	g = ac
	c = ad
	bm = ae
	bn = aC
	bo = aD
	o = bl
	A = bh
	af = aF
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto t
	}
	ai = bm
	aj = bn
	ak = bo
	h = af
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	aP = g
	an = ai
	aQ = aj
	aR = ak
	aS = o
w:
	c0 = m.G1
	bE = 0
	if base.B2i32(c0 == bE)|base.B2i32(u == bE) != 0 {
		goto x
	}
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	D = aP
	aW = c
	ap = an
	E = aQ
	F = aR
	G = aS
	co = A
A:
	dw = m.G1
	if dw == 0 {
		goto B
	}
	B = co
C:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(u == 1) != 0 {
		goto D
	}
	aq = aW
E:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	H = aq
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	bN = ap
I:
	j = D
	aX = H
	bO = bN
	bP = E
	bQ = F
	bR = G
	cp = B
	bS = h
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	e = j
	f = aX
	v = bO
	at = bP
	w = bQ
	I = bR
	aa = cp
	J = bS
f:
	dI = m.G1
	if dI == 0 {
		goto L
	}
	au = at
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	x = v
	k = au
	r = w
O:
	dM = m.G1
	if dM == 0 {
		goto P
	}
	K = x
	a4 = r
Q:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(u == 3) != 0 {
		goto R
	}
	a5 = a4
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	bb = K
	b7 = a5
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
W:
	L = bb
	y = k
	N = b7
d:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
	cm = y
Y:
	d = cm
a:
	eH = m.G1
	if eH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 40
	cw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eR = *(*float64)(unsafe.Add(a, uint32(i)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = cx
	ad = cE
	bi = cy
	aC = cz
	aD = cA
	aE = cB
	bh = eR
	aF = cC
	bj = cD
	goto l
c:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Z
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = C
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 40
	m.StepsLeft = b
	return 0
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	u = cL
	goto n
o:
	cN = m.G0
	bk = cN - 16
	m.G0 = bk
	ae = ad & 1
	C = bk
	goto p
q:
	if ae != 0 {
		j = ac
		aX = ad
		bO = ae
		bP = aC
		bQ = aD
		bR = aE
		cp = bh
		bS = aF
		goto J
	}
	bl = ac & 1
	goto r
t:
	ag = c & 2
	ah = base.B2i32(c == 0)
	if c == 0 {
		e = g
		f = c
		v = ag
		at = ah
		w = ah
		I = o
		aa = A
		J = af
		goto f
	}
	if ag != 0 {
		e = g
		f = c
		v = ag
		at = ah
		w = ah
		I = o
		aa = A
		J = af
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = bp & 31
	ai = ag
	aj = bq
	ak = base.B2i32(bq == 4)
	h = bp
	goto u
v:
	if ak == 0 {
		goto aa
	}
	aI = 0
	n = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		d = aI
		goto a
	}
	al = C + 8
	t = base.I64_reinterpret_f64(n)
	aJ = base.I32_wrap_i64(int64(uint64(t)>>52)) & 2047
	bs = aJ - 1023
	if 1075 <= uint32(aJ) {
		goto ab
	}
	if uint32(aJ) <= 1022 {
		goto ac
	}
	cq = base.I64_extend_i32_u(bs)
	if t<<(uint(cq)%64)&4503599627370495 == 0 {
		goto ad
	}
	cr = int64(-4503599627370496) >> (uint(cq) % 64) & t
	*(*int64)(unsafe.Add(a, uint32(al))) = cr
	cn = base.F64_sub(n, base.F64_reinterpret_i64(cr))
ae:
	aB = cn
g:
	if base.F64_ne(aB, float64(0)) != 0 {
		d = aI
		goto a
	}
	cT = base.B2i32(o == 0)
	if o == 0 {
		D = g
		aW = cT
		ap = ai
		E = aI
		F = ak
		G = o
		co = n
		goto A
	}
	if base.F64_eq(base.F64_convert_i32_s(g>>1), n) != 0 {
		goto af
	}
	bt = 0
ag:
	d = bt
	goto a
h:
	bv = h & 16384
	if bv == 0 {
		goto ah
	}
	aK = int32(uint32(h)>>15) & 511
ai:
	if bu != aK {
		d = br
		goto a
	}
	if aH != 0 {
		goto aj
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aL = cV
ak:
	if bv != 0 {
		goto al
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cW = base.B2i32(1073741824 <= uint32(am))
	if 1073741824 <= uint32(am) {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bw = am
	bx = cX
an:
	by = bw << 2
	if by != 0 {
		goto ao
	}
ap:
	bC = 0
aq:
	if bC != 0 {
		goto ar
	}
	bD = 6
as:
	d = bD
	goto a
at:
	bu = int32(uint32(aG)>>15) & 511
	goto h
aa:
	cR = base.B2i32(aj != 10)
	if aj != 10 {
		e = g
		f = c
		v = ai
		at = cR
		w = 0
		I = o
		aa = A
		J = h
		goto f
	}
	br = 0
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if (h^aG)&8192 != 0 {
		d = br
		goto a
	}
	aH = aG & 16384
	if aH != 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bu = cS
	goto h
ab:
	*(*float64)(unsafe.Add(a, uint32(al))) = n
	if base.B2i32(bs == 1024)&base.B2i32(t&4503599627370495 != 0) != 0 {
		cn = n
		goto ae
	}
	aB = base.F64_reinterpret_i64(t & int64(-9223372036854775807-1))
	goto g
ac:
	*(*int64)(unsafe.Add(a, uint32(al))) = t & int64(-9223372036854775807-1)
	aB = n
	goto g
ad:
	*(*float64)(unsafe.Add(a, uint32(al))) = n
	aB = base.F64_reinterpret_i64(t & int64(-9223372036854775807-1))
	goto g
af:
	bt = 6
	goto ag
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cU
	goto ai
am:
	aP = cW
	an = am
	aQ = aL
	aR = aK
	aS = aH
	goto w
aj:
	aL = g + 12
	goto ak
al:
	bw = int32(uint32(h)>>15) & 511
	bx = c + 12
	goto an
ao:
	aM = aL
	aN = bx
	bz = by
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bA = cY - cZ
	if bA != 0 {
		bC = bA
		goto aq
	}
	aO = 1
	bB = bz - aO
	if bB != 0 {
		aM = aM + aO
		aN = aN + aO
		bz = bB
		goto au
	}
	goto ap
ar:
	bD = 0
	goto as
x:
	bF = 0
	c1 = m.G1
	if c1 == 2 {
		goto av
	}
	aT = 4
	bH = bF
aw:
	c8 = m.G1
	if c8 == 2 {
		goto ax
	}
	bI = bF
ay:
	df = m.G1
	if df == 0 {
		goto az
	}
	aU = aT
	aV = bH
aA:
	di = m.G1
	bJ = 0
	if base.B2i32(di == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aB
	}
aC:
	dk = m.G1
	if dk == 0 {
		goto aD
	}
aE:
	du = m.G1
	if du == 1 {
		S = aP
		T = c
		U = an
		V = aQ
		W = aR
		X = aS
		ab = A
		Y = h
		Z = 0
		goto c
	}
	goto y
av:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aT = c6
	bH = c7
	goto aw
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aU
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aV
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto aE
ax:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bI = de
	goto ay
az:
	dg = m.G0
	ao = dg - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	dh = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = dh
	aV = ao
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5082(m, aU, 25350416, aV)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eS = *(*float64)(unsafe.Add(a, uint32(C)+8))
	B = eS
	goto C
D:
	m.StepsLeft = b - 1
	dy = Fn4278(m, B)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dz = m.G1
	if dz == bL {
		S = D
		T = aW
		U = ap
		V = E
		W = F
		X = G
		ab = B
		Y = h
		Z = bL
		goto c
	}
	aq = dy
	goto E
F:
	m.StepsLeft = b - 1
	dB = Fn4239(m, aq)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		S = D
		T = aq
		U = ap
		V = E
		W = F
		X = G
		ab = B
		Y = h
		Z = 2
		goto c
	}
	H = dB
	goto G
H:
	bM = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		g = D
		c = H
		bm = bM
		bn = E
		bo = F
		o = G
		A = B
		af = h
		goto s
	}
	bN = bM
	goto I
K:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if aY&16384 != 0 {
		goto aG
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aZ = dF
	ar = dG
aH:
	if ar == 0 {
		goto aI
	}
	a0 = aZ + ar<<2 - 4
	a1 = ar
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dH != 0 {
		goto aK
	}
	bT = a1 - 1
	if bT != 0 {
		a0 = a0 - 4
		a1 = bT
		goto aJ
	}
	q = 1
b:
	if q == aX {
		goto aL
	}
	bW = 0
aM:
	d = bW
	goto a
aG:
	aZ = j + 12
	ar = int32(uint32(aY)>>15) & 511
	goto aH
aI:
	q = 1
	goto b
aK:
	if a1 != 1 {
		q = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aY&8192 != 0 {
		goto aN
	}
	if 1073741824 < uint32(as) {
		q = j
		goto b
	}
	bV = 1
	q = bV - as<<(uint(bV)%32)
	goto b
aN:
	if 1073741823 < uint32(as) {
		q = j
		goto b
	}
	bU = 1
	q = as<<(uint(bU)%32) | bU
	goto b
aL:
	bW = 6
	goto aM
L:
	if e == f {
		d = 6
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	au = dJ & 32
	goto M
N:
	if au != 0 {
		L = v
		y = au
		N = w
		goto d
	}
	a2 = 0
	if w == base.B2i32(v == a2) {
		d = a2
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dL = *(*int32)(unsafe.Add(a, _consts[3]))
	x = bX
	k = a2
	r = base.B2i32(bX != dL)
	goto O
P:
	if r != 0 {
		bb = x
		b7 = r
		goto U
	}
	if e == 0 {
		L = x
		y = k
		N = r
		goto d
	}
	if e&3 != 0 {
		L = x
		y = k
		N = r
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if dN&31 != 5 {
		L = x
		y = k
		N = r
		goto d
	}
	bY = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(f+bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e+bY)))
	dO = base.B2i32(a3 != bZ)
	if a3 != bZ {
		d = k
		goto a
	}
	K = a3
	a4 = dO
	goto Q
R:
	m.StepsLeft = b - 1
	dQ = Fn9666(m, f, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		S = e
		T = f
		U = K
		V = k
		W = a4
		X = I
		ab = aa
		Y = J
		Z = 3
		goto c
	}
	a5 = dQ
	goto S
T:
	if a5 == 0 {
		d = k
		goto a
	}
	b0 = f + 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dT&32 != 0 {
		goto aO
	}
	a6 = b0
aP:
	b1 = e + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dV&32 != 0 {
		goto aQ
	}
	a7 = b1
aR:
	if a7 == a6 {
		d = 6
		goto a
	}
	if K != 0 {
		goto aS
	}
aT:
	b5 = 0
aU:
	if b5 != 0 {
		goto aV
	}
	b6 = 6
aW:
	d = b6
	goto a
aO:
	dU = *(*int32)(unsafe.Add(a, uint32(b0)))
	a6 = dU
	goto aP
aQ:
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	a7 = dW
	goto aR
aS:
	a8 = a6
	a9 = a7
	b2 = K
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	b3 = dX - dY
	if b3 != 0 {
		b5 = b3
		goto aU
	}
	ba = 1
	b4 = b2 - ba
	if b4 != 0 {
		a8 = a8 + ba
		a9 = a9 + ba
		b2 = b4
		goto aX
	}
	goto aT
aV:
	b6 = 0
	goto aW
V:
	d0 = *(*int32)(unsafe.Add(a, _consts[41]))
	if d0 == bb {
		d = k
		goto a
	}
	goto W
X:
	av = 0
	d2 = m.G1
	if d2 == 2 {
		goto aY
	}
	z = f
	aw = e
	b8 = av
	b9 = av
	ca = av
aZ:
	ec = m.G1
	if ec == 2 {
		goto a0
	}
	bc = av
a1:
	ej = m.G1
	if ej == 0 {
		goto a2
	}
	P = b8
	ax = b9
	ay = ca
a3:
	el = m.G1
	cc = 0
	if base.B2i32(el == cc)|base.B2i32(bc == cc) != 0 {
		goto a4
	}
	Q = ax
a5:
	eo = m.G1
	if eo != 0 {
		goto a6
	}
	bd = base.B2i32(Q == 0)
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	ce = Q
a9:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(bc == 1) != 0 {
		goto ba
	}
	bg = z
bb:
	ev = m.G1
	if ev != 0 {
		goto bc
	}
	if bg&-3 != 0 {
		goto bd
	}
	cf = 0
be:
	cg = cf
bf:
	ch = cg
bg:
	ew = m.G1
	if ew == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eG = m.G1
	if eG == 1 {
		S = e
		T = f
		U = L
		V = y
		W = N
		X = I
		ab = aa
		Y = J
		Z = 4
		goto c
	}
	cm = cl
	goto Y
aY:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(O)))
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z = d7
	aw = eb
	b8 = d8
	b9 = d9
	ca = ea
	goto aZ
j:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ck
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = z
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cj
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
	cl = 0
	goto i
a0:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bc = ei
	goto a1
a2:
	ek = m.G0
	s = ek - 32
	m.G0 = s
	cb = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cb
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 303130
	P = s
	ax = cb
	ay = s + 8
	goto a3
a4:
	m.StepsLeft = b - 1
	em = Fn10883(m, ax, z, 140, ay)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		ci = ax
		cj = ay
		ck = 0
		goto j
	}
	Q = em
	goto a5
a6:
	bd = ay
	goto a7
a8:
	if bd != 0 {
		aA = Q
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if be == 0 {
		aA = be
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(be+8)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eq&15 != 1 {
		aA = az
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if er != 3713 {
		aA = az
		goto e
	}
	if z == aw {
		goto bi
	}
	cd = 0
bj:
	ch = cd
	goto bg
e:
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	ce = aA
	goto a9
bi:
	cd = 6
	goto bj
ba:
	bf = 1
	m.StepsLeft = b - 1
	et = Fn10884(m, z, 140, bf, P)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bf {
		ci = ce
		cj = bd
		ck = bf
		goto j
	}
	bg = et
	goto bb
bc:
	cg = bg
	goto bf
bd:
	cf = 6
	goto be
bh:
	m.G0 = P + 32
	cl = ch
	goto i
Z:
	m.G0 = C + 16
	m.StepsLeft = b
	return d
}
func Fn4366(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cs, ct, cu, cv, cw, u, cx, cy, cz, cA, cB, cC, cD, cE, c int32
	var bf, q, r, y, bg, bh, s, cF, cG, cH, cI, cJ, cK, cL, f, cM int32
	var bi, bj, cN, au, F, z, cO, bk, cP, bl, cQ, cR, av, cS, e, cT int32
	var cU, G, cV, bm, cW, cX, cY, cZ, c0, c1, bn, c2, c3, P, aw, c4 int32
	var c5, c6, c7, c8, c9, da, db, bo, dc, dd, bp, de, df, dg, dh, di int32
	var dj, dk, bq, dl, dm, dn, br, bs, do, Q, dp, dq, dr, A, ds, bt int32
	var dt, du, d, dv, dw, bu, bv, ax, B, C, dx, H, bw, ay, az, aA int32
	var dy, dz, dA, bx, by, dB, bz, dC, aB, dD, aC, p, dE, dF, dG, bA int32
	var R, dH, I, dI, dJ, dK, dL, dM, S, dN, dO, dP, dQ, T, bB, bC int32
	var bD, dR, dS, dT, dU, dV, dW, dX, bE, dY, dZ, aD, bF, bG, bH, bI int32
	var bJ, d0, U, d1, bK, V, bL, W, d2, bM, d3, bN, bO, bP, bQ, bR int32
	var d4, aE, aF, d5, bS, aG, d6, d7, d8, d9, ea, eb, ec, ed, X, ee int32
	var ef, eg, eh, ei, ej, ek, aH, bT, bU, v, el, bV, em, en, aI, eo int32
	var bW, ep, bX, bY, Y, aJ, eq, bZ, er, Z, aK, es, et, eu, ev, ew int32
	var ex, aa, ey, ez, eA, eB, ab, J, aL, aM, eC, eD, eE, eF, eG, eH int32
	var eI, ac, eJ, b0, b1, eK, eL, ad, eM, eN, b2, eO, aN, eP, b3, eQ int32
	var aO, aP, aQ, eR, eS, eT, eU, eV, eW, ae, eX, eY, eZ, e0, e1, e2 int32
	var D, aR, K, b4, e3, b5, e4, af, ag, E, e5, e6, e7, aS, e8, e9 int32
	var aT, fa, b6, aU, L, fb, fc, fd, fe, ff, fg, aV, fh, fi, fj, ah int32
	var aW, ai, fk, fl, fm, fn, fo, fp, fq, aX, fr, b7, fs, ft, fu, b8 int32
	var fv, fw, b9, fx, fy, fz, fA, fB, fC, aY, fD, fE, fF, ca, fG, cb int32
	var fH, fI, aj, fJ, cc, cd, aZ, fK, ce, fL, fM, fN, fO, fP, a0, fQ int32
	var fR, fS, ak, a1, cf, fT, fU, fV, fW, fX, fY, fZ, cg, f0, f1, a2 int32
	var f2, ch, ci, f3, f4, cj, f5, f6, f7, f8, f9, ga, gb, a3, gc, gd int32
	var ge, ck, gf, al, gg, cl, gh, gi, cm, gj, a4, gk, a5, a6, a7, a8 int32
	var a9, gl, gm, am, gn, gp, gq, w, cn, ba, bb, bc, bd, gr, gs, co int32
	var N, an, gt, cp, be, gu, cq, cr, ao, gv, gw, gx, ap, aq, ar, as int32
	var O, at, gy, gz, gA, g, h, i, j, k, l, n, o, gB, gC, gD int32
	var gE, gF, gG, x, gH, gI, gJ int32
	_, _, _ = dF, ej, fu
	t = 0
	cs = m.G1
	if cs == 2 {
		goto r
	}
	c = l0
	bf = t
	q = t
	r = t
	y = t
	bg = t
	bh = t
	s = t
s:
	cF = m.G1
	if cF == 2 {
		goto t
	}
	f = t
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	au = bf
	F = bg
	z = bh
w:
	cO = m.G1
	if F != 0 {
		goto x
	}
	bk = 1
y:
	if bk != 0 {
		goto z
	}
	e = F
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
	G = au
C:
	cV = m.G1
	if G != 0 {
		goto D
	}
	bm = 1
E:
	if bm != 0 {
		goto F
	}
	a5 = G
	a6 = q
	a7 = r
	a8 = y
	a9 = s
G:
	gl = m.G1
	if gl == 0 {
		goto H
	}
	am = c
I:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 10) != 0 {
		goto J
	}
K:
	gq = m.G1
	if gq == 0 {
		goto L
	}
	w = am
	cn = a5
	ba = a6
	bb = a7
	bc = a8
	bd = a9
M:
	gr = m.G1
	if gr == 0 {
		goto N
	}
	ao = cn
O:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(f == 11) != 0 {
		goto P
	}
Q:
	gx = m.G1
	if gx == 0 {
		goto R
	}
	ap = w
	aq = ao
	ar = ba
	as = bb
	O = bc
	at = bd
c:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 12) != 0 {
		goto S
	}
T:
	gA = m.G1
	if gA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 32
	cw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cx
	bf = cE
	q = cy
	r = cz
	y = cA
	bg = cC
	bh = cB
	s = cD
	goto s
a:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = o
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = n
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 32
	m.StepsLeft = b
	return 0
t:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	f = cL
	goto u
v:
	bi = m.G0
	bj = bi - 16
	m.G0 = bj
	cN = *(*int32)(unsafe.Add(a, _consts[42]))
	au = bi
	F = cN
	z = bj
	goto w
x:
	bk = cO
	goto y
z:
	cP = m.G1
	bl = 0
	if base.B2i32(cP == bl)|base.B2i32(f == bl) != 0 {
		goto V
	}
	av = F
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
Y:
	e = av
	goto A
V:
	m.StepsLeft = b - 1
	cQ = Fn9996(m, 25302921, 13)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = c
		h = au
		i = q
		j = r
		k = y
		l = F
		n = s
		o = 0
		goto a
	}
	av = cQ
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[42])) = av
	goto Y
B:
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	G = base.B2i32(cU == 0)
	goto C
D:
	bm = cV
	goto E
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
	Q = G
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	A = Q
ac:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto ad
	}
	d = y
ae:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	ax = A
	B = q
	C = s
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	az = ax
	aA = r
ai:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 3) != 0 {
		goto aj
	}
ak:
	dA = m.G1
	if dA == 0 {
		goto al
	}
	bx = az
	by = aA
am:
	dB = m.G1
	if dB == 0 {
		goto an
	}
	aC = bx
	p = by
ao:
	dE = m.G1
	if dE == 0 {
		goto ap
	}
	R = aC
aq:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 4) != 0 {
		goto ar
	}
as:
	ei = m.G1
	if ei == 0 {
		goto at
	}
	bX = R
	bY = B
au:
	Y = bX
	aJ = bY
e:
	eq = m.G1
	if eq == 0 {
		goto av
	}
	Z = Y
	aK = aJ
aw:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 5) != 0 {
		goto ax
	}
ay:
	e1 = m.G1
	if e1 == 0 {
		goto az
	}
	af = Z
	ag = aK
	E = C
aA:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	aS = ag
aC:
	e8 = m.G1
	if e8 == 0 {
		goto aD
	}
	aU = af
	L = aS
aE:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 7) != 0 {
		goto aF
	}
	cb = aU
aG:
	fH = m.G1
	if fH == 0 {
		goto aH
	}
	aj = cb
aI:
	fJ = m.G1
	if fJ == 0 {
		goto aJ
	}
	aZ = aj
aK:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 8) != 0 {
		goto aL
	}
	al = aZ
aM:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 9) != 0 {
		goto aN
	}
	cm = al
aO:
	gj = m.G1
	if gj != 0 {
	}
	a4 = cm
f:
	gk = m.G1
	if gk == 0 {
		goto aP
	}
	a5 = a4
	a6 = L
	a7 = p
	a8 = d
	a9 = E
	goto G
Z:
	cX = m.G1
	if cX == 2 {
		goto aQ
	}
	P = c
	aw = e
aR:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aS
	}
	bo = 0
aT:
	if base.B2i32(c4 == 0)|base.B2i32(bo == 0) != 0 {
		goto aU
	}
	bp = P
aV:
	de = m.G1
	if de == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = 1
	do = m.G1
	if do == bs {
		g = c
		h = G
		i = q
		j = r
		k = y
		l = e
		n = s
		o = bs
		goto a
	}
	Q = br
	goto aa
aQ:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	P = c2
	aw = c3
	goto aR
aX:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = P
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aw
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	br = 0
	goto g
aS:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bo = db
	goto aT
aU:
	m.StepsLeft = b - 1
	dc = Fn10692(m, P, aw, 2)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aX
	}
	bp = dc
	goto aV
aW:
	br = bp
	goto g
ab:
	dq = base.B2i32(Q != 2)
	if Q != 2 {
		w = c
		cn = dq
		ba = q
		bb = r
		bc = y
		bd = s
		goto M
	}
	dr = *(*int32)(unsafe.Add(a, _consts[44]))
	A = dr
	goto ac
ad:
	bt = 0
	m.StepsLeft = b - 1
	dt = Fn7657(m, bt, bt, A)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = A
		i = q
		j = r
		k = y
		l = e
		n = s
		o = 2
		goto a
	}
	d = dt
	goto ae
af:
	if d == 0 {
		ap = c
		aq = A
		ar = q
		as = r
		O = d
		at = s
		goto c
	}
	if d&3 != 0 {
		ap = c
		aq = A
		ar = q
		as = r
		O = d
		at = s
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if dw&31 != 12 {
		ap = c
		aq = A
		ar = q
		as = r
		O = d
		at = s
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bv = bu & -2
	ax = bv
	B = bu
	C = bv
	goto ag
ah:
	H = ax
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = base.B2i32(H == 27750892)
	if H == 27750892 {
		bx = H
		by = bw
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ay != 0 {
		H = ay
		goto aY
	}
	az = ay
	aA = bw
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5122(m, C, 27750892)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = c
		h = az
		i = B
		j = aA
		k = d
		l = e
		n = C
		o = 3
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bz = d + 20
	if B&1 == 0 {
		goto aZ
	}
	aB = bz
a0:
	*(*int32)(unsafe.Add(a, uint32(aB))) = c
	dD = *(*int32)(unsafe.Add(a, _consts[45]))
	aC = base.B2i32(dD == 0)
	p = aB
	goto ao
aZ:
	dC = *(*int32)(unsafe.Add(a, uint32(bz)))
	aB = dC
	goto a0
ap:
	if aC != 0 {
		R = z + 12
		goto aq
	}
	dF = 28498928
	dG = *(*int32)(unsafe.Add(a, _consts[46]))
	bA = dG + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = bA
	Y = bA
	aJ = B
	goto e
ar:
	I = 0
	dI = m.G1
	if dI == 2 {
		goto a1
	}
	T = R
	bB = I
	bC = I
	bD = I
a2:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	bE = I
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	bK = I
	V = bB
	bL = bC
	W = bD
a6:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	aF = bL
a8:
	d5 = m.G1
	bS = 0
	if base.B2i32(d5 == bS)|base.B2i32(bE == bS) != 0 {
		goto a9
	}
h:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
i:
	eh = m.G1
	if eh == 1 {
		g = c
		h = R
		i = B
		j = p
		k = d
		l = e
		n = C
		o = 4
		goto a
	}
	goto as
a1:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dN
	bB = dQ
	bC = dO
	bD = dP
	goto a2
bb:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aG
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	goto i
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bE = dX
	goto a4
a5:
	dZ = m.G0
	aD = dZ - 16
	m.G0 = aD
	bF = *(*int32)(unsafe.Add(a, _consts[47]))
	bG = *(*int32)(unsafe.Add(a, _consts[45]))
	if bG != 0 {
		U = bG
		goto j
	}
	m.StepsLeft = b - 1
	bH = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	if bJ == bI {
		U = bI
		goto j
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	U = d0
j:
	d1 = *(*int32)(unsafe.Add(a, uint32(bF+44)))
	bK = base.B2i32(U != d1)
	V = aD
	bL = U
	W = bF
	goto a6
a7:
	if bK == 0 {
		goto bc
	}
	bO = *(*int32)(unsafe.Add(a, _consts[45]))
	if bO != 0 {
		aE = bO
		goto k
	}
	m.StepsLeft = b - 1
	bP = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bP
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	if bR == bQ {
		aE = bQ
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	aE = d4
k:
	aF = aE
	goto a8
bc:
	bM = W + 48
	d3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	goto h
a9:
	aG = 0
	m.StepsLeft = b - 1
	Fn11487(m, aF, W, aG, aG, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bb
	}
	goto h
ba:
	m.G0 = V + 16
	goto i
at:
	ej = 28498928
	ek = *(*int32)(unsafe.Add(a, _consts[46]))
	aH = ek + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = aH
	bT = *(*int32)(unsafe.Add(a, _consts[45]))
	if bT != 0 {
		Y = aH
		aJ = bT
		goto e
	}
	bU = z + 12
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	el = *(*int32)(unsafe.Add(a, uint32(v+184)))
	bV = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if el != bV {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(v+188)))
	en = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if em != en {
		goto l
	}
	m.StepsLeft = b - 1
	Fn10102(m, v, bV)
	a = m.M
	b = m.StepsLeft
l:
	aI = v + 48
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	bW = eo - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW
	ep = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ep == 0 {
		goto bd
	}
be:
	bX = aH
	bY = bU
	goto au
bd:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	m.StepsLeft = b - 1
	Fn10084(m, v+40)
	a = m.M
	b = m.StepsLeft
	goto be
av:
	bZ = p + 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Y
	er = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Z = er
	aK = bZ
	goto aw
ax:
	et = m.G1
	if et == 2 {
		goto bf
	}
	ab = Z
	J = 25246656
	aL = 2095
	aM = 1
bg:
	eC = m.G1
	if eC == 2 {
		goto bh
	}
	ac = 0
bi:
	eJ = m.G1
	b0 = 0
	if base.B2i32(eJ == b0)|base.B2i32(ac == b0) != 0 {
		goto bj
	}
	ad = ab
bk:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ac == 1) != 0 {
		goto bl
	}
	aN = J
bm:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ac == 2) != 0 {
		goto bn
	}
m:
	e0 = m.G1
	if e0 == 1 {
		g = c
		h = Z
		i = aK
		j = p
		k = d
		l = e
		n = C
		o = 5
		goto a
	}
	goto ay
bf:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ey
	J = ez
	aL = eA
	aM = eB
	goto bg
d:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aQ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aM
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	goto m
bh:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	ac = eI
	goto bi
bj:
	b1 = 0
	m.StepsLeft = b - 1
	eK = Fn4448(m, ab, b1, 10)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		aO = ab
		aP = J
		aQ = b1
		goto d
	}
	ad = eK
	goto bk
bl:
	m.StepsLeft = b - 1
	eN = Fn9997(m, J)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eO = m.G1
	if eO == b2 {
		aO = ad
		aP = J
		aQ = b2
		goto d
	}
	aN = eN
	goto bm
bn:
	b3 = 1
	m.StepsLeft = b - 1
	Fn10964(m, ad, aN, aL, aM, b3)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == b3 {
		aO = ad
		aP = aN
		aQ = 2
		goto d
	}
	goto m
az:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = e2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = D | 16384
	if D != aR {
		goto bp
	}
	b5 = aR
bq:
	e4 = *(*int32)(unsafe.Add(a, _consts[48]))
	af = c + 36
	ag = e4
	E = b5
	goto aA
bp:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == K {
		goto br
	}
	b4 = K
bs:
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	e3 = base.B2i32(D != K)
	if D != K {
		D = K
		goto bo
	}
	b5 = e3
	goto bq
br:
	b4 = aR
	goto bs
aB:
	m.StepsLeft = b - 1
	e6 = Fn4362(m, ag, p)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = c
		h = af
		i = ag
		j = p
		k = d
		l = e
		n = E
		o = 6
		goto a
	}
	aS = e6
	goto aC
aD:
	e9 = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e9
	aT = c + 94
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	b6 = fa | 2
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(b6)
	aU = aT
	L = b6
	goto aE
aF:
	fc = m.G1
	if fc == 2 {
		goto bt
	}
	ah = c
	aW = e
	ai = d
bu:
	fk = m.G1
	if fk == 2 {
		goto bv
	}
	aX = 0
bw:
	fr = m.G1
	b7 = 0
	if base.B2i32(fr == b7)|base.B2i32(aX == b7) != 0 {
		goto bx
	}
by:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aX == 1) != 0 {
		goto bz
	}
bA:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fG = m.G1
	if fG == 1 {
		g = c
		h = aU
		i = L
		j = p
		k = d
		l = e
		n = E
		o = 7
		goto a
	}
	cb = ca
	goto aG
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ah = fh
	aW = fi
	ai = fj
	goto bu
o:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = b9
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ah
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ai
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	ca = 0
	goto n
bv:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aX = fq
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn10708(m, ah)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		b9 = 0
		goto o
	}
	goto by
bz:
	m.StepsLeft = b - 1
	fu = Fn10712(m, ah, aW, ai)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fv = m.G1
	if fv == b8 {
		b9 = b8
		goto o
	}
	goto bA
bB:
	ca = ai
	goto n
aH:
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	aj = base.B2i32(fI != 1)
	goto aI
aJ:
	if aj != 0 {
		a4 = aj
		goto f
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cd = base.B2i32(cc&1 == 0)
	if cc&1 == 0 {
		a4 = cd
		goto f
	}
	aZ = cd
	goto aK
aL:
	ce = 0
	fL = m.G1
	if fL == 2 {
		goto bC
	}
	ak = 25168291
	a1 = 25
	cf = ce
bD:
	fT = m.G1
	if fT == 2 {
		goto bE
	}
	cg = ce
bF:
	f0 = m.G1
	if f0 == 0 {
		goto bG
	}
	a2 = cf
bH:
	f2 = m.G1
	ch = 0
	if base.B2i32(f2 == ch)|base.B2i32(cg == ch) != 0 {
		goto bI
	}
	cj = ak
bJ:
	f5 = m.G1
	if f5 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gf = m.G1
	if gf == 1 {
		g = c
		h = aZ
		i = L
		j = p
		k = d
		l = e
		n = E
		o = 8
		goto a
	}
	al = ck
	goto aM
bC:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 12
	fP = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	fR = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ak = fQ
	a1 = fR
	cf = fS
	goto bD
bL:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = ci
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 12
	ck = 0
	goto p
bE:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cg = fZ
	goto bF
bG:
	f1 = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = f1
	goto bH
bI:
	ci = 0
	m.StepsLeft = b - 1
	f3 = Fn9554(m, a2, ak, a1, ci)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bL
	}
	cj = f3
	goto bJ
bK:
	ck = cj
	goto p
aN:
	cl = 2
	m.StepsLeft = b - 1
	gh = Fn11195(m, cl, 2111, 28494699, cl, al, p)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		g = c
		h = al
		i = L
		j = p
		k = d
		l = e
		n = E
		o = 9
		goto a
	}
	cm = gh
	goto aO
aP:
	m.G0 = z + 16
	m.StepsLeft = b
	return c
H:
	gm = *(*int32)(unsafe.Add(a, _consts[51]))
	am = gm
	goto I
J:
	m.StepsLeft = b - 1
	Fn5082(m, am, 25344047, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = am
		h = a5
		i = a6
		j = a7
		k = a8
		l = e
		n = a9
		o = 10
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gs = *(*int32)(unsafe.Add(a, _consts[20]))
	if w == 0 {
		goto q
	}
	if w&3 != 0 {
		goto q
	}
	N = w + 4
b:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an == 0 {
		goto bM
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if gt&8220 != 0 {
		goto bN
	}
	cq = an
bO:
	cr = cq
bP:
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	ao = gs
	goto O
q:
	switch w {
	case 0:
		N = 28510580
		goto b
	default:
	case 2:
		goto bQ
	case 6:
		goto bR
	}
	if w&1 != 0 {
		goto bS
	}
	co = 28512092
bT:
	N = co
	goto b
bR:
	N = 28510576
	goto b
bQ:
	N = 28510572
	goto b
bS:
	co = 28510508
	goto bT
bM:
	cr = 0
	goto bP
bN:
	cp = an
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if gu&8220 != 0 {
		cp = be
		goto bU
	}
	cq = be
	goto bO
P:
	m.StepsLeft = b - 1
	Fn5082(m, ao, 25386918, z)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = w
		h = ao
		i = ba
		j = bb
		k = bc
		l = e
		n = bd
		o = 11
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5123(m, O, 25167046)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = ap
		h = aq
		i = ar
		j = as
		k = O
		l = e
		n = at
		o = 12
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4413(m *base.Module, l0 int32) {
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
	cY = *(*int32)(unsafe.Add(a, _consts[52]))
	P = cY
	Q = bd
	goto aY
aZ:
	if P == 0 {
		goto a5
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c0 == 0 {
		aH = P
		goto h
	}
	m.StepsLeft = b - 1
	be = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = be
	R = be
	goto a0
a5:
	aH = 28494704
	goto h
a1:
	m.StepsLeft = b - 1
	c2 = Fn11197(m, R)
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
	dn = Fn9433(m, D, U, E)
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
	dS = *(*int32)(unsafe.Add(a, _consts[52]))
	ad = dS
	ae = bC
	goto bg
bh:
	if ad == 0 {
		goto bn
	}
	dU = *(*int32)(unsafe.Add(a, _consts[53]))
	if dU == 0 {
		aQ = ad
		goto k
	}
	m.StepsLeft = b - 1
	bD = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bD
	af = bD
	goto bi
bn:
	aQ = 28494704
	goto k
bj:
	m.StepsLeft = b - 1
	dW = Fn11197(m, af)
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
	eg = Fn9433(m, G, ai, H)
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
	ep = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn4413(m, d)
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
	bY = *(*int32)(unsafe.Add(a, _consts[47]))
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
	if bZ != 0 {
		az = bZ
		goto p
	}
	m.StepsLeft = b - 1
	b0 = Fn11143(m)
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
	b8 = Fn11143(m)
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
	Fn11487(m, aY, aB, aZ, aZ, ay)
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
	fe = Fn5821(m, aD)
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
	j = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn10102(m, j, cg)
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
	Fn10084(m, j+40)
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
func Fn4991(m *base.Module, l0 int32) int32 {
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
	c4 = base.B2i32(ai == 27752132)
	if ai == 27752132 {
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
	Fn5122(m, av, 27752132)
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
	dt = Fn4010(m, bT, az)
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
	Fn5144(m, d, 25187828)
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
	fK = Fn4279(m, d)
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
	fL = Fn7691(m, d)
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
	Fn5144(m, d, 25187828)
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
	ep = Fn7668(m, d, cq, 25187828, 3505)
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
	eG = Fn10884(m, f, 42, cv, ah)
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
	e3 = Fn10899(m, aK, bs, bt, bu, 10, cx)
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
	fi = Fn4050(m, h, 0)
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
	fn = Fn4030(m, h, as)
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
	fr = *(*int32)(unsafe.Add(a, _consts[19]))
	aZ = fr
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5082(m, aZ, 25186075, 0)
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
	Fn5123(m, at, 25186109)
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
func Fn5238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ee, ef, eg, eh, ei, d, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, aj, ak, W, b2, aX, aY, b3, aZ, a0, a1 int32
	var a2, b4, a3, a4, a5, ey, ez, eA, eB, eC, eD, eE, r, eF, eG, b5 int32
	var a6, s, eH, b6, X, b7, b8, b9, ca, cb, eI, al, am, eJ, an, eK int32
	var cc, Y, eL, eM, eN, eO, eP, ao, eQ, eR, eS, eT, ap, cd, ce, cf int32
	var eU, eV, eW, eX, eY, eZ, e0, cg, e1, e2, a7, ch, ci, cj, ck, cl int32
	var e3, aq, e4, cm, ar, cn, as, e5, co, e6, cp, cq, cr, cs, ct, e7 int32
	var a8, a9, e8, cu, ba, e9, fa, fb, fc, fd, fe, ff, fg, at, fh, fi int32
	var fj, fk, cv, fl, bb, fm, cw, n, t, cx, cy, au, cz, cA, cB, bc int32
	var z, cC, Z, cD, fn, A, cE, cF, cG, cH, cI, cJ, cK, k, av, bd int32
	var g, h, c, i, l, fo, cL, cM, cN, fp, be, bf, aw, cO, cP, cQ int32
	var cR, cS, bg, cT, cU, bh, cV, cW, bi, cX, cY, fq, bj, fr, cZ, c0 int32
	var ax, bk, aa, fs, c1, c2, bl, B, ft, ay, fu, fv, fw, fx, fy, az int32
	var fz, fA, fB, fC, aA, c3, bm, bn, fD, fE, fF, fG, fH, fI, fJ, ab int32
	var fK, fL, ac, fM, c4, fN, fO, C, fP, fQ, c5, fR, o, fS, fT, c6 int32
	var fU, fV, fW, fX, fY, fZ, f0, ad, f1, f2, aB, aC, aD, f3, f4, f5 int32
	var f6, f7, f8, aE, f9, ga, gb, c7, c8, gc, D, gd, c9, ge, gf, gg int32
	var gh, da, u, aF, ae, gi, db, dc, aG, gj, gk, gl, gm, gn, bo, gp int32
	var gq, gr, bp, dd, bq, gs, gt, gu, gv, gw, gx, gy, br, gz, gA, de int32
	var p, df, gB, dg, bs, bt, gC, bu, gD, dh, gE, gF, bv, gG, di, gH int32
	var dj, gI, gJ, dk, dl, gK, gL, gM, gN, gO, gP, bw, gQ, gR, gS, dm int32
	var gT, v, gU, gV, dn, bx, do, gW, dp, dq, dr, aH, j, ds, dt, E int32
	var F, gX, du, by, bz, bA, dv, dw, dx, dy, dz, aI, w, aJ, gY, dA int32
	var aK, G, gZ, bB, g0, g1, g2, g3, g4, bC, g5, g6, g7, x, bD, bE int32
	var g8, g9, ha, hb, hc, hd, he, bF, hf, dB, hg, hh, y, hi, bG, hj int32
	var bH, dC, dD, dE, dF, dG, dH, dI, dJ, aL, dK, hk, bI, hl, hm, dL int32
	var hn, ho, dM, dN, dO, dP, hp, hq, hr, hs, ht, hu, bJ, hv, hw, hx int32
	var dQ, hy, af, hz, bK, dR, aM, bL, bM, hA, hB, hC, hD, hE, hF, bN int32
	var hG, hH, hI, bO, ag, bP, hJ, hK, hL, hM, hN, hO, hP, dS, hQ, dT int32
	var bQ, hR, dU, hS, hT, hU, hV, hW, hX, hY, hZ, bR, h0, h1, h2, dV int32
	var h3, dW, h4, dX, dY, bS, bT, aN, bU, bV, h5, h6, h7, h8, h9, ia int32
	var bW, ib, ic, id, bX, ah, bY, ie, ig, ih, ii, ij, ik, il, dZ, im int32
	var d0, bZ, in, d1, io, ip, iq, ir, is, it, iu, iv, b0, iw, ix, iy int32
	var d2, iz, d3, aO, aP, ai, aQ, aR, aS, aT, aU, aV, iA, d4, iB, d5 int32
	var aW, iC, iD, q, iE, d6, iF, iG, b1, iH, d7, iI, d8, d9, ea, iJ int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, iK, iL int32
	var iM, iN, iO, iP, e, iQ, iR, iS int32
	var eb, ec, ed int64
	f = 0
	ee = m.G1
	if ee == 2 {
		goto t
	}
	aj = l0
	ak = l1
	W = l2
	b2 = f
	aX = f
	aY = f
	b3 = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	b4 = f
	a3 = f
	a4 = f
	a5 = f
u:
	ey = m.G1
	if ey == 2 {
		goto v
	}
	r = f
w:
	eF = m.G1
	if eF == 0 {
		goto x
	}
	a6 = b2
	s = b4
y:
	eH = m.G1
	if eH == 0 {
		goto z
	}
	al = a6
	am = b3
A:
	eJ = m.G1
	if eJ == 0 {
		goto B
	}
	an = al
C:
	eK = m.G1
	cc = 0
	if base.B2i32(eK == cc)|base.B2i32(r == cc) != 0 {
		goto D
	}
E:
	cv = an
F:
	fl = m.G1
	if fl != 0 {
		goto G
	}
	bb = base.B2i32(W == 0)
H:
	fm = m.G1
	if fm == 0 {
		goto I
	}
	cw = aY
J:
	n = ak
	t = W
	cx = bb
	cy = aX
	au = cw
	cz = am
	cA = aZ
	cB = a0
	bc = a1
	z = a2
	cC = a3
	Z = a4
	cD = a5
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto L
	}
	k = cx
	av = cy
	bd = au
	g = cz
	h = cA
	c = cB
	i = cC
	l = cD
M:
	fo = m.G1
	if fo == 0 {
		goto N
	}
	ax = av
	bk = bd
	aa = bc
O:
	fs = m.G1
	if fs == 0 {
		goto P
	}
	bl = bk
	B = Z
Q:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(r == 1) != 0 {
		goto R
	}
	D = bl
S:
	gd = m.G1
	if gd == 0 {
		goto T
	}
	u = ax
	aF = aa
	ae = z
U:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
	v = ae
W:
	gU = m.G1
	if gU == 0 {
		goto X
	}
	dp = D
	dq = h
	dr = aF
Y:
	aH = u
	j = dp
	ds = dq
	dt = dr
	E = v
	F = B
Z:
	gX = m.G1
	if gX == 0 {
		goto aa
	}
	aI = aH
	w = ds
	aJ = dt
ab:
	gY = m.G1
	if gY == 0 {
		goto ac
	}
	aK = k
	G = aI
ad:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(r == 3) != 0 {
		goto ae
	}
	af = c
af:
	hz = m.G1
	if hz == 0 {
		goto ag
	}
	aM = aK
	bL = aJ
	bM = i
ah:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(r == 4) != 0 {
		goto ai
	}
	dW = aM
aj:
	h4 = m.G1
	if h4 == 0 {
		goto ak
	}
	dY = dW
al:
	bS = dY
	bT = G
	aN = af
	bU = bL
	bV = bM
am:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(r == 5) != 0 {
		goto an
	}
	d3 = bS
ao:
	aO = d3
	aP = bT
	ai = j
	aQ = w
	aR = aN
	aS = bU
	aT = E
	aU = bV
	aV = F
c:
	iA = m.G1
	if iA == 0 {
		goto ap
	}
aq:
	iB = m.G1
	if iB != 0 {
		goto ar
	}
	d5 = ai << 2
as:
	aW = d5
at:
	iC = m.G1
	if iC != 0 {
		goto au
	}
	iD = *(*int32)(unsafe.Add(a, _consts[45]))
	if iD == 0 {
		goto av
	}
aw:
	if aj != 0 {
		goto ax
	}
	d8 = aW
ay:
	d9 = d8
az:
	ea = d9
aA:
	iJ = m.G1
	if iJ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 60
	ei = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	en = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	er = *(*int32)(unsafe.Add(a, uint32(d)+36))
	es = *(*int32)(unsafe.Add(a, uint32(d)+40))
	et = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = ej
	ak = ex
	W = ek
	b2 = el
	aX = em
	aY = en
	b3 = eo
	aZ = ep
	a0 = eq
	a1 = er
	a2 = et
	b4 = es
	a3 = eu
	a4 = ev
	a5 = ew
	goto u
a:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = V
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = U
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 60
	m.StepsLeft = b
	return 0
v:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	r = eE
	goto w
x:
	eG = m.G0
	b5 = eG - 16
	m.G0 = b5
	a6 = base.B2i32(W != 1)
	s = b5
	goto y
z:
	if a6 != 0 {
		eI = *(*int32)(unsafe.Add(a, _consts[45]))
		al = eI
		am = 0
		goto A
	}
	b6 = 4
	X = *(*int32)(unsafe.Add(a, uint32(ak)))
	if X&1 != 0 {
		goto aC
	}
	b7 = 0
aD:
	if uint32(X) < 175 {
		goto aE
	}
	b8 = b7
aF:
	if 174 < uint32(X) {
		goto aG
	}
	b9 = X
aH:
	ca = 3
	if aj != 0 {
		goto aI
	}
	cb = 1
aJ:
	ea = b8 | b9<<(uint(ca)%32) | cb
	goto aA
aC:
	b7 = b6
	goto aD
aE:
	b8 = b6
	goto aF
aG:
	b9 = int32(uint32(X) >> 4)
	goto aH
aI:
	cb = ca
	goto aJ
B:
	if al != 0 {
		cv = al
		goto F
	}
	an = s + 8
	goto C
D:
	Y = 0
	eL = m.G1
	if eL == 2 {
		goto aK
	}
	ap = an
	cd = Y
	ce = Y
	cf = Y
aL:
	eU = m.G1
	if eU == 2 {
		goto aM
	}
	cg = Y
aN:
	e1 = m.G1
	if e1 == 0 {
		goto aO
	}
	cm = Y
	ar = cd
	cn = ce
	as = cf
aP:
	e5 = m.G1
	if e5 == 0 {
		goto aQ
	}
	a9 = cn
aR:
	e8 = m.G1
	cu = 0
	if base.B2i32(e8 == cu)|base.B2i32(cg == cu) != 0 {
		goto aS
	}
d:
	fa = m.G1
	if fa == 0 {
		goto aT
	}
e:
	fk = m.G1
	if fk == 1 {
		H = ak
		I = W
		J = an
		K = aX
		L = aY
		N = am
		O = aZ
		P = a0
		Q = a1
		R = a2
		S = a3
		T = a4
		U = a5
		V = 0
		goto a
	}
	goto E
aK:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	eR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = eQ
	cd = eT
	ce = eR
	cf = eS
	goto aL
aU:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = ba
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	goto e
aM:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cg = e0
	goto aN
aO:
	e2 = m.G0
	a7 = e2 - 16
	m.G0 = a7
	ch = *(*int32)(unsafe.Add(a, _consts[47]))
	ci = *(*int32)(unsafe.Add(a, _consts[45]))
	if ci != 0 {
		aq = ci
		goto f
	}
	m.StepsLeft = b - 1
	cj = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cj
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	if cl == ck {
		aq = ck
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	aq = e3
f:
	e4 = *(*int32)(unsafe.Add(a, uint32(ch+44)))
	cm = base.B2i32(aq != e4)
	ar = a7
	cn = aq
	as = ch
	goto aP
aQ:
	if cm == 0 {
		goto aV
	}
	cq = *(*int32)(unsafe.Add(a, _consts[45]))
	if cq != 0 {
		a8 = cq
		goto g
	}
	m.StepsLeft = b - 1
	cr = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cr
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	if ct == cs {
		a8 = cs
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	a8 = e7
g:
	a9 = a8
	goto aR
aV:
	co = as + 48
	e6 = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	*(*int32)(unsafe.Add(a, uint32(ap))) = cp
	goto d
aS:
	ba = 0
	m.StepsLeft = b - 1
	Fn11487(m, a9, as, ba, ba, ap)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto aU
	}
	goto d
aT:
	m.G0 = ar + 16
	goto e
G:
	bb = cv
	goto H
I:
	if bb != 0 {
		aW = am
		goto at
	}
	cw = 0
	goto J
L:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 174 < uint32(A) {
		goto aW
	}
	cE = A
aX:
	cF = 1
	cG = *(*int32)(unsafe.Add(a, _consts[55]))
	cH = 8
	cI = cG + cH
	cJ = au * 12
	cK = *(*int32)(unsafe.Add(a, uint32(cI+cJ+cH)))
	k = au
	av = cI
	bd = base.B2i32(cK == 0)
	g = A
	h = cG
	c = cK
	i = cE<<(uint(cF)%32) | (A|base.B2i32(uint32(A) < 175))&cF
	l = cJ
	goto M
aW:
	cE = int32(uint32(A) >> 4)
	goto aX
N:
	if bd != 0 {
		goto h
	}
	if c&1 != 0 {
		goto aY
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf <= be {
		bj = be
		goto i
	}
	if 174 < uint32(g) {
		goto aZ
	}
	aw = g
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cP = 2
	cQ = cO + bf<<(uint(cP)%32)
	cR = 1
	cS = bf - cR
	bg = aw & cS
	cT = *(*int32)(unsafe.Add(a, uint32(cQ+bg<<(uint(cP)%32))))
	if aw != int32(uint32(cT)>>(uint(cR)%32)) {
		goto a1
	}
	cY = bg
a2:
	fq = *(*int32)(unsafe.Add(a, uint32(cO+cY<<2)))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = fq
	bj = 1
i:
	if bj != 0 {
		fr = *(*int32)(unsafe.Add(a, uint32(s)+12))
		aO = k
		aP = av
		ai = fr
		aQ = h
		aR = c
		aS = bc
		aT = z
		aU = i
		aV = Z
		goto c
	}
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = cZ
	bk = c0
	aa = base.B2i32(uint32(cZ) <= uint32(c0))
	goto O
aY:
	cL = int32(uint32(c) >> 1)
	cM = cL * 12
	cN = *(*int32)(unsafe.Add(a, uint32(cM+av+4)))
	fp = base.B2i32(i != cN)
	if i != cN {
		goto h
	}
	aO = k
	aP = fp
	ai = cL
	aQ = h
	aR = c
	aS = cM
	aT = z
	aU = i
	aV = Z
	goto c
aZ:
	aw = int32(uint32(g) >> 4)
	goto a0
a1:
	cU = bg
	bh = 1
	cV = cT
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV&1 == 0 {
		bj = be
		goto i
	}
	cW = 1
	bi = (cU + bh) & cS
	cX = *(*int32)(unsafe.Add(a, uint32(cQ+bi<<2)))
	if aw != int32(uint32(cX)>>(uint(cW)%32)) {
		cU = bi
		bh = bh + cW
		cV = cX
		goto a3
	}
	cY = bi
	goto a2
P:
	if aa != 0 {
		c1 = 1
		c2 = ax << (uint(c1) % 32)
		bl = c2
		B = c2 | c1
		goto Q
	}
	aH = h
	j = bk
	ds = h
	dt = aa
	E = z
	F = Z
	goto Z
R:
	ay = 0
	fu = m.G1
	if fu == 2 {
		goto a4
	}
	aA = B
	c3 = ay
	bm = ay
	bn = ay
a5:
	fD = m.G1
	if fD == 2 {
		goto a6
	}
	ab = ay
a7:
	fK = m.G1
	if fK == 0 {
		goto a8
	}
	ac = c3
a9:
	fM = m.G1
	c4 = 0
	if base.B2i32(fM == c4)|base.B2i32(ab == c4) != 0 {
		goto ba
	}
	C = bm
bb:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(ab == 1) != 0 {
		goto bc
	}
	o = ac
bd:
	fS = m.G1
	fT = m.G1
	if fT != 0 {
		goto be
	}
	c6 = base.B2i32(o != -1)
bf:
	if base.B2i32(fS == 0)&c6 == 0 {
		goto bg
	}
bh:
	fX = m.G1
	if fX == 0 {
		goto bi
	}
bj:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(ab == 3) != 0 {
		goto bk
	}
	ad = o
bl:
	f1 = m.G1
	if f1 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c8 = 1
	gc = m.G1
	if gc == c8 {
		H = n
		I = t
		J = k
		K = ax
		L = bl
		N = g
		O = h
		P = c
		Q = aa
		R = z
		S = i
		T = B
		U = l
		V = c8
		goto a
	}
	D = c7
	goto S
a4:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	fA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = fz
	c3 = fC
	bm = fA
	bn = fB
	goto a5
b:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = aD
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bn
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 16
	c7 = 0
	goto j
a6:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ab = fJ
	goto a7
a8:
	fL = *(*int32)(unsafe.Add(a, _consts[51]))
	ac = fL
	goto a9
ba:
	m.StepsLeft = b - 1
	fN = Fn5634(m, 12, aA, 8, ac)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aB = ac
		aC = bm
		aD = 0
		goto b
	}
	C = fN
	goto bb
bc:
	m.StepsLeft = b - 1
	fQ = Fn12429(m, 0, C, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fR = m.G1
	if fR == c5 {
		aB = ac
		aC = C
		aD = c5
		goto b
	}
	o = fQ
	goto bd
be:
	c6 = bn
	goto bf
bg:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(ab == 2) != 0 {
		goto bn
	}
bo:
	fW = m.G1
	if fW == 0 {
		goto bp
	}
	goto bh
bn:
	m.StepsLeft = b - 1
	Fn5633(m)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		aB = o
		aC = C
		aD = 2
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn5899(m, o, C, 25275189)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o+4))) = aA
	goto bj
bk:
	m.StepsLeft = b - 1
	fZ = Fn5655(m, 0, o, 27752760)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		aB = o
		aC = C
		aD = 3
		goto b
	}
	ad = fZ
	goto bl
bm:
	f2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2 | 256
	m.StepsLeft = b - 1
	Fn5758(m, ad)
	a = m.M
	b = m.StepsLeft
	c7 = ad
	goto j
T:
	c9 = D + 20
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	gf = *(*int32)(unsafe.Add(a, _consts[51]))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if gg&1 != 0 {
		goto bq
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = gh
br:
	u = da
	aF = gf
	ae = ge
	goto U
bq:
	da = c9
	goto br
V:
	db = 12
	dc = 8
	aG = 0
	gj = m.G1
	if gj == 2 {
		goto bs
	}
	bp = aF
	dd = aG
	bq = aG
bt:
	gs = m.G1
	if gs == 2 {
		goto bu
	}
	br = aG
bv:
	gz = m.G1
	if gz == 0 {
		goto bw
	}
	p = dd
	df = aG
	ec = 0
bx:
	gB = m.G1
	if gB == 0 {
		goto by
	}
	bu = bq
bz:
	gD = m.G1
	dh = 0
	if base.B2i32(gD == dh)|base.B2i32(br == dh) != 0 {
		goto bA
	}
bB:
	gF = m.G1
	if gF == 0 {
		goto bC
	}
	bv = bu
bD:
	gG = m.G1
	if gG == 0 {
		goto bE
	}
	di = bv
bF:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(br == 1) != 0 {
		goto bG
	}
bH:
	gJ = m.G1
	if gJ == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gT = m.G1
	if gT == 1 {
		H = n
		I = t
		J = k
		K = u
		L = D
		N = g
		O = h
		P = c
		Q = aF
		R = ae
		S = i
		T = B
		U = l
		V = 2
		goto a
	}
	v = dm
	goto W
bs:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bo)))
	gq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bp = gp
	dd = gq
	bq = gr
	goto bt
l:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = dl
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bp
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = dk
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	dm = 0
	goto k
bu:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	br = gy
	goto bv
bw:
	gA = m.G0
	de = gA - 16
	m.G0 = de
	eb = base.I64_extend_i32_u(db) * base.I64_extend_i32_u(ae)
	p = de
	df = base.I32_wrap_i64(int64(uint64(eb) >> 32))
	ec = eb
	goto bx
by:
	if df == 0 {
		goto bJ
	}
	bt = bq
bK:
	m.StepsLeft = b - 1
	gC = Fn5631(m)
	a = m.M
	b = m.StepsLeft
	if gC != 0 {
		di = bt
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	bu = bt
	goto bz
bJ:
	dg = base.I32_wrap_i64(ec)
	bs = dg + dc
	if uint32(dg) <= uint32(bs) {
		bv = bs
		goto bD
	}
	bt = bs
	goto bK
bA:
	m.StepsLeft = b - 1
	Fn5632(m, bp, 25172830, p)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		dk = bu
		dl = 0
		goto l
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.G0 = p + 16
	dm = bv
	goto k
bG:
	m.StepsLeft = b - 1
	Fn5633(m)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gI = m.G1
	if gI == dj {
		dk = di
		dl = dj
		goto l
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gV = base.B2i32(v == 0)
	if v == 0 {
		bx = gV
		goto m
	}
	dn = base.B2i32(v == 0)
	if v == 0 {
		bx = dn
		goto m
	}
	base.MemoryCopy(m, u, h, v)
	bx = dn
m:
	do = u + 4
	*(*int32)(unsafe.Add(a, uint32(do))) = B
	*(*int32)(unsafe.Add(a, _consts[56])) = D
	*(*int32)(unsafe.Add(a, _consts[55])) = u
	gW = *(*int32)(unsafe.Add(a, uint32(u)))
	dp = gW
	dq = do
	dr = bx
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(aH))) = j + 1
	du = 8
	by = aH + du
	bz = by + j*12
	*(*int32)(unsafe.Add(a, uint32(bz))) = k
	bA = bz + du
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = dv
	dw = bz + 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = i
	if c != dv {
		aI = base.B2i32(c&1 == 0)
		w = by
		aJ = bA
		goto ab
	}
	dx = by + l + 8
	dy = 1
	dz = j<<(uint(dy)%32) | dy
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz
	aO = dz
	aP = dw
	ai = j
	aQ = dx
	aR = c
	aS = bA
	aT = E
	aU = i
	aV = F
	goto c
ac:
	if aI != 0 {
		bS = k
		bT = aI
		aN = c
		bU = aJ
		bV = i
		goto am
	}
	if k != 0 {
		goto bL
	}
	dA = 128
bM:
	aK = dA
	G = int32(uint32(c) >> 1)
	goto ad
bL:
	dA = 2
	goto bM
ae:
	bB = 0
	g0 = m.G1
	if g0 == 2 {
		goto bN
	}
	x = aK
	bD = bB
	bE = bB
bO:
	g8 = m.G1
	if g8 == 2 {
		goto bP
	}
	bF = bB
bQ:
	hf = m.G1
	dB = 0
	if base.B2i32(hf == dB)|base.B2i32(bF == dB) != 0 {
		goto bR
	}
	y = bE
bS:
	hi = m.G1
	if hi == 0 {
		goto bT
	}
	bG = bD
bU:
	hj = m.G1
	if hj == 0 {
		goto bV
	}
	aL = x
	dK = bG
bW:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(bF == 1) != 0 {
		goto bX
	}
	dL = aL
bY:
	hn = m.G1
	if hn == 0 {
		goto bZ
	}
n:
	ho = m.G1
	if ho == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hy = m.G1
	if hy == 1 {
		H = n
		I = t
		J = aK
		K = G
		L = j
		N = g
		O = w
		P = c
		Q = aJ
		R = E
		S = i
		T = F
		U = l
		V = 3
		goto a
	}
	af = dQ
	goto af
bN:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 12
	g4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	x = g5
	bD = g7
	bE = g6
	goto bO
p:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = dP
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dM
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dO
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 12
	dQ = 0
	goto o
bP:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	bF = he
	goto bQ
bR:
	m.StepsLeft = b - 1
	hg = Fn5821(m, 16)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		dM = x
		dN = bD
		dO = bE
		dP = 0
		goto p
	}
	y = hg
	goto bS
bT:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ed
	*(*int64)(unsafe.Add(a, uint32(y))) = ed
	bG = base.B2i32(x <= 0)
	goto bU
bV:
	if bG != 0 {
		goto n
	}
	bH = 2
	dC = 3
	dD = int32(uint32(x) >> (uint(dC) % 32))
	dE = dD | int32(uint32(int32(uint32(x)>>(uint(bH)%32))|x|dD)>>(uint(bH)%32))
	dF = 4
	dG = dE | int32(uint32(dE)>>(uint(dF)%32))
	dH = dG | int32(uint32(dG)>>8)
	dI = int32(uint32(dH) >> 16)
	dJ = (dH|dI)<<(uint(bH)%32) + dF
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	aL = dJ << (uint(dC) % 32)
	dK = dI
	goto bW
bX:
	bI = 1
	m.StepsLeft = b - 1
	hl = Fn5660(m, bI, aL)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == bI {
		dM = aL
		dN = dK
		dO = y
		dP = bI
		goto p
	}
	dL = hl
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dL
	goto n
b0:
	dQ = y
	goto o
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(w+G*12+4)))
	dR = bK & 1
	aM = dR | bK<<3 | 10
	bL = dR
	bM = bK
	goto ah
ai:
	hB = m.G1
	if hB == 2 {
		goto b1
	}
	bO = af
	ag = aM
	bP = G
b2:
	hJ = m.G1
	if hJ == 2 {
		goto b3
	}
	dS = 0
b4:
	hQ = m.G1
	if hQ == 0 {
		goto b5
	}
	bQ = ag
b6:
	hR = m.G1
	dU = 0
	if base.B2i32(hR == dU)|base.B2i32(dS == dU) != 0 {
		goto b7
	}
b8:
	hT = m.G1
	if hT == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h3 = m.G1
	if h3 == 1 {
		H = n
		I = t
		J = aM
		K = G
		L = j
		N = g
		O = w
		P = af
		Q = bL
		R = E
		S = bM
		T = F
		U = l
		V = 4
		goto a
	}
	dW = dV
	goto aj
b1:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bN)))
	hH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bO = hG
	ag = hH
	bP = hI
	goto b2
ca:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bP
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dV = 0
	goto q
b3:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dS = hP
	goto b4
b5:
	if 174 < uint32(ag) {
		goto cb
	}
	dT = ag
cc:
	bQ = dT
	goto b6
cb:
	dT = int32(uint32(ag) >> 4)
	goto cc
b7:
	m.StepsLeft = b - 1
	Fn10040(m, bO, bQ, bP)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto ca
	}
	goto b8
b9:
	dV = 1
	goto q
ak:
	dX = w + l + 8
	*(*int32)(unsafe.Add(a, uint32(dX))) = af
	dY = dX
	goto al
an:
	h6 = m.G1
	if h6 == 2 {
		goto cd
	}
	bX = aN
	ah = g
	bY = j
ce:
	ie = m.G1
	if ie == 2 {
		goto cf
	}
	dZ = 0
cg:
	im = m.G1
	if im == 0 {
		goto ch
	}
	bZ = ah
ci:
	in = m.G1
	d1 = 0
	if base.B2i32(in == d1)|base.B2i32(dZ == d1) != 0 {
		goto cj
	}
ck:
	ip = m.G1
	if ip == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iz = m.G1
	if iz == 1 {
		H = n
		I = t
		J = bS
		K = bT
		L = j
		N = g
		O = w
		P = aN
		Q = bU
		R = E
		S = bV
		T = F
		U = l
		V = 5
		goto a
	}
	d3 = d2
	goto ao
cd:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 12
	ia = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(bW)))
	ic = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	id = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	bX = ib
	ah = ic
	bY = id
	goto ce
cm:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bX
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bY
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	d2 = 0
	goto r
cf:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dZ = il
	goto cg
ch:
	if 174 < uint32(ah) {
		goto cn
	}
	d0 = ah
co:
	bZ = d0
	goto ci
cn:
	d0 = int32(uint32(ah) >> 4)
	goto co
cj:
	m.StepsLeft = b - 1
	Fn10040(m, bX, bZ, bY)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto cm
	}
	goto ck
cl:
	d2 = 1
	goto r
ap:
	d4 = t - 1
	if d4 != 0 {
		n = n + 4
		t = d4
		cx = aO
		cy = aP
		au = ai
		cz = g
		cA = aQ
		cB = aR
		bc = aS
		z = aT
		cC = aU
		Z = aV
		cD = l
		goto K
	}
	goto aq
ar:
	d5 = g
	goto as
au:
	d9 = aW
	goto az
av:
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	iE = *(*int32)(unsafe.Add(a, uint32(q+184)))
	d6 = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if iE != d6 {
		goto s
	}
	iF = *(*int32)(unsafe.Add(a, uint32(q+188)))
	iG = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if iF != iG {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10102(m, q, d6)
	a = m.M
	b = m.StepsLeft
s:
	b1 = q + 48
	iH = *(*int32)(unsafe.Add(a, uint32(b1)))
	d7 = iH - 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = d7
	*(*int32)(unsafe.Add(a, uint32(s+8))) = d7
	iI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if iI == 0 {
		goto cp
	}
cq:
	goto aw
cp:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	m.StepsLeft = b - 1
	Fn10084(m, q+40)
	a = m.M
	b = m.StepsLeft
	goto cq
ax:
	d8 = aW | 2
	goto ay
aB:
	m.G0 = s + 16
	m.StepsLeft = b
	return ea
}
func Fn5603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, L, q, d, aj, ak, bO, aR, bP, bQ, D, dB, dC, dD, dE, dF int32
	var dG, dH, e, dI, dJ, aS, dK, E, al, o, dL, bR, bS, bT, am, dM int32
	var dN, dO, dP, dQ, aT, dR, dS, dT, aU, bU, aV, dU, dV, dW, dX, dY int32
	var dZ, d0, aW, d1, d2, bV, v, bW, d3, bX, aX, aY, d4, aZ, d5, bY int32
	var d6, d7, a0, d8, bZ, d9, b0, ea, eb, b1, b2, ec, ed, ee, ef, eg int32
	var eh, a1, ei, ej, ek, b3, el, F, em, an, en, b4, b5, ao, eo, N int32
	var ep, eq, er, es, et, w, eu, ev, ew, ex, ey, ez, eA, a2, O, a3 int32
	var b6, b7, ap, aq, eB, eC, eD, eE, eF, eG, eH, ar, eI, eJ, b8, as int32
	var at, eK, eL, au, eM, b9, ca, eN, eO, P, eP, cb, av, eQ, cc, eR int32
	var cd, eS, x, eT, ce, eU, cf, a4, a5, eV, eW, eX, a6, eY, a7, a8 int32
	var a9, ba, bb, eZ, e0, e1, e2, e3, e4, y, e5, e6, e7, cg, ch, e8 int32
	var ci, cj, c, aw, e9, bc, ck, Q, ax, fa, cl, fb, fc, fd, bd, fe int32
	var cm, ff, cn, r, co, be, z, fg, cp, bf, s, fh, cq, fi, fj, R int32
	var fk, cr, fl, fm, fn, bg, fo, ay, fp, bh, fq, fr, fs, ft, fu, S int32
	var fv, fw, fx, fy, fz, az, bi, bj, bk, bl, fA, fB, fC, fD, fE, fF int32
	var fG, fH, cs, ct, fI, fJ, cu, fK, fL, fM, fN, fO, fP, fQ, T, fR int32
	var fS, fT, cv, fU, bm, fV, aA, fW, bn, fX, fY, fZ, f0, f1, cw, f2 int32
	var f3, aB, cx, f4, f5, f6, f7, f8, f9, ga, cy, gb, cz, A, cA, gc int32
	var gd, ge, cB, gf, gg, bo, gh, cC, gi, gj, gk, gl, gm, gn, gp, cD int32
	var gq, gr, gs, cE, gt, cF, gu, gv, cG, bp, aC, gw, aD, gx, gy, gz int32
	var gA, gB, aE, gC, gD, gE, gF, f, cH, cI, U, gG, gH, gI, gJ, gK int32
	var gL, gM, G, gN, gO, cJ, cK, aF, bq, gP, cL, br, gQ, cM, gR, gS int32
	var t, gT, aG, gU, aH, cN, cO, V, bs, gV, gW, cP, gX, W, gY, gZ int32
	var g0, aI, aJ, g1, g2, g3, cQ, B, H, I, J, g4, g5, g6, aK, g7 int32
	var g8, g9, cR, ha, X, Y, Z, aa, ab, hb, hc, hd, he, hf, hg, aL int32
	var hh, hi, hj, cS, hk, ac, hl, hm, cT, bt, hn, ho, hp, ad, hq, cU int32
	var aM, cV, hr, hs, cW, ae, cX, bu, cY, bv, ht, bw, hu, hv, hw, bx int32
	var hx, cZ, aN, c0, K, c1, hy, hz, hA, af, ag, hB, hC, hD, hE, hF int32
	var hG, c2, hH, hI, by, bz, hJ, hK, hL, hM, hN, hO, hP, hQ, c3, hR int32
	var hS, hT, hU, hV, hW, hX, c4, hY, hZ, h0, h1, h2, c5, bA, c6, c7 int32
	var c8, bB, c9, bC, aO, h3, bD, h4, h5, h6, h7, h8, bE, h9, bF, da int32
	var ia, db, ib, aP, ah, ai, ic, dc, id, ie, ig, ih, ii, ij, ik, il int32
	var bG, im, in, io, aQ, bH, bI, ip, iq, ir, is, it, iu, iv, bJ, iw int32
	var dd, ix, iy, bK, iz, de, iA, iB, df, dg, iC, iD, iE, iF, iG, iH int32
	var bL, iI, iJ, iK, iL, iM, iN, iO, bM, iP, bN, dh, iQ, di, iR, dj int32
	var g, h, i, j, k, l, n, iS, iT, iU, iV, iW, iX, u, iY, iZ int32
	var i0 int32
	var dk, dl int64
	C = 0
	dm = m.G1
	if dm == 2 {
		goto r
	}
	L = l0
	q = l1
	d = l2
	aj = l3
	ak = l4
	bO = C
	aR = C
	bP = C
	bQ = C
	D = C
s:
	dB = m.G1
	if dB == 2 {
		goto t
	}
	e = C
u:
	dI = m.G1
	if dI == 0 {
		goto v
	}
	E = bO
	al = bP
	o = bQ
w:
	dL = m.G1
	bR = 0
	if base.B2i32(dL == bR)|base.B2i32(e == bR) != 0 {
		goto x
	}
	F = aR
y:
	em = m.G1
	if em != 0 {
		goto z
	}
	an = base.B2i32(1023 < F)
A:
	en = m.G1
	if en == 0 {
		goto B
	}
	ao = E
C:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ci = F
E:
	cj = ao
	c = ci
	aw = an
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	Q = L
	ax = cj
H:
	fa = m.G1
	if Q != 0 {
		goto I
	}
	cl = 1
J:
	if cl != 0 {
		goto K
	}
	cm = D
L:
	ff = m.G1
	if ff == 0 {
		goto M
	}
	cn = ax
	r = cm
N:
	co = Q
	be = cn
	z = aw
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto P
	}
	bf = co
	s = be
Q:
	fh = m.G1
	if fh == 0 {
		goto R
	}
	R = bf
S:
	fk = m.G1
	if R != 0 {
		goto T
	}
	cr = 1
U:
	if cr != 0 {
		goto V
	}
	ay = R
W:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	bm = ay
Y:
	fV = m.G1
	if fV == 0 {
		goto Z
	}
	aA = bm
aa:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	cF = aA
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	cG = s
ae:
	bp = cF
	aC = cG
af:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	ac = aC
ah:
	hl = m.G1
	if hl == 0 {
		goto ai
	}
	bt = bp
aj:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	ad = ac
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	bu = bt
	cY = ad
	bv = z
an:
	ht = m.G1
	if ht != 0 {
		goto ao
	}
	bw = c + 28
ap:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	bx = r
ar:
	hx = m.G1
	if hx != 0 {
		goto as
	}
	cZ = q
at:
	aN = cZ
	c0 = d
	K = bw
	c1 = bv
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy == 0 {
		goto av
	}
	af = c0
	ag = c1
aw:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	h2 = m.G1
	if h2 == 0 {
		goto az
	}
	c6 = aN
	c7 = K
aA:
	c8 = c6
	bB = af
	c9 = c7
	bC = ag
	aO = bx
aB:
	h3 = m.G1
	if h3 != 0 {
		goto aC
	}
	bD = base.B2i32(0 <= aO)
aD:
	h4 = m.G1
	if h4 == 0 {
		goto aE
	}
	aP = bD
	ah = c9
	ai = c
aF:
	ic = m.G1
	if aP != 0 {
		goto aG
	}
	dc = 1
aH:
	if dc != 0 {
		goto aI
	}
aJ:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
aL:
	iM = m.G1
	if iM == 0 {
		goto aM
	}
aN:
	iN = m.G1
	if iN == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 40
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	du = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+36))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = dr
	q = dA
	d = ds
	aj = dt
	ak = du
	bO = dv
	aR = dw
	bP = dx
	bQ = dy
	D = dz
	goto s
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = n
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = l
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 40
	m.StepsLeft = b
	return 0
t:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	e = dH
	goto u
v:
	dJ = m.G0
	aS = dJ - 16
	m.G0 = aS
	dK = *(*int32)(unsafe.Add(a, _consts[19]))
	E = aS
	al = dK
	o = aS
	goto w
x:
	bS = 12
	bT = 20
	am = 0
	dM = m.G1
	if dM == 2 {
		goto aP
	}
	aU = al
	bU = am
	aV = am
aQ:
	dU = m.G1
	if dU == 2 {
		goto aR
	}
	aW = am
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
	v = bU
	bW = am
	dl = 0
aU:
	d3 = m.G1
	if d3 == 0 {
		goto aV
	}
	aZ = aV
aW:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aW == bY) != 0 {
		goto aX
	}
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	a0 = aZ
a0:
	d8 = m.G1
	if d8 == 0 {
		goto a1
	}
	bZ = a0
a2:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aW == 1) != 0 {
		goto a3
	}
a4:
	eb = m.G1
	if eb == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	el = m.G1
	if el == 1 {
		g = L
		h = d
		i = E
		j = aR
		k = al
		l = D
		n = 0
		goto a
	}
	F = b3
	goto y
aP:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aT)))
	dS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = dR
	bU = dS
	aV = dT
	goto aQ
f:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = b2
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aU
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = b1
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	b3 = 0
	goto e
aR:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aW = d0
	goto aS
aT:
	d2 = m.G0
	bV = d2 - 16
	m.G0 = bV
	dk = base.I64_extend_i32_u(q) * base.I64_extend_i32_u(bS)
	v = bV
	bW = base.I32_wrap_i64(int64(uint64(dk) >> 32))
	dl = dk
	goto aU
aV:
	if bW == 0 {
		goto a6
	}
	aY = aV
a7:
	m.StepsLeft = b - 1
	d4 = Fn5631(m)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		bZ = aY
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	aZ = aY
	goto aW
a6:
	bX = base.I32_wrap_i64(dl)
	aX = bX + bT
	if uint32(bX) <= uint32(aX) {
		a0 = aX
		goto a0
	}
	aY = aX
	goto a7
aX:
	m.StepsLeft = b - 1
	Fn5632(m, aU, 25172830, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b1 = aZ
		b2 = 0
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = v + 16
	b3 = a0
	goto e
a3:
	m.StepsLeft = b - 1
	Fn5633(m)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	ea = m.G1
	if ea == b0 {
		b1 = bZ
		b2 = b0
		goto f
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	an = al
	goto A
B:
	if an != 0 {
		ao = o + 8
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	b4 = (F + 15) & -16
	b5 = E - b4
	m.G0 = b5
	cj = E
	c = b5
	aw = b4
	goto F
D:
	N = 0
	ep = m.G1
	if ep == 2 {
		goto a8
	}
	a2 = ao
	O = F
	a3 = 1
	b6 = N
	b7 = N
	ap = N
	aq = N
a9:
	eB = m.G1
	if eB == 2 {
		goto ba
	}
	ar = N
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	as = b6
	at = b7
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	au = a2
bf:
	eM = m.G1
	b9 = 0
	if base.B2i32(eM == b9)|base.B2i32(ar == b9) != 0 {
		goto bg
	}
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
	P = au
bj:
	eP = m.G1
	if eP == 0 {
		goto bk
	}
	av = as
bl:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ar == 1) != 0 {
		goto bm
	}
	x = av
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	a4 = ap
	a5 = aq
bp:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ar == 2) != 0 {
		goto bq
	}
	a6 = P
br:
	eY = m.G1
	if eY == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = 1
	e8 = m.G1
	if e8 == ch {
		g = L
		h = d
		i = ao
		j = F
		k = an
		l = D
		n = ch
		goto a
	}
	ci = cg
	goto E
a8:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 28
	et = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	ev = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = eu
	O = eA
	a3 = ev
	b6 = ew
	b7 = ex
	ap = ey
	aq = ez
	goto a9
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bb
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ba
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 28
	cg = 0
	goto g
ba:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	ar = eH
	goto bb
bc:
	eJ = m.G0
	b8 = eJ - 16
	m.G0 = b8
	as = base.B2i32(0 <= O)
	at = b8
	goto bd
be:
	if as != 0 {
		P = a2
		goto bj
	}
	eL = *(*int32)(unsafe.Add(a, _consts[19]))
	au = eL
	goto bf
bg:
	ca = 0
	m.StepsLeft = b - 1
	Fn5082(m, au, 25357243, ca)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		a7 = au
		a8 = as
		a9 = ap
		ba = aq
		bb = ca
		goto d
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	cb = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cb
	av = cb
	goto bl
bm:
	cc = 0
	m.StepsLeft = b - 1
	eR = Fn5644(m, av, cc, 32794, 1610612736, cc, 16)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eS = m.G1
	if eS == cd {
		a7 = P
		a8 = av
		a9 = ap
		ba = aq
		bb = cd
		goto d
	}
	x = eR
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5654(m, x)
	a = m.M
	b = m.StepsLeft
	ce = x + 12
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(eU)
	cf = x + 4
	*(*int64)(unsafe.Add(a, uint32(cf))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	a4 = ce
	a5 = cf
	goto bp
bq:
	m.StepsLeft = b - 1
	eW = Fn5821(m, O)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		a7 = P
		a8 = x
		a9 = a4
		ba = a5
		bb = 2
		goto d
	}
	a6 = eW
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = O
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a3)
	m.G0 = at + 16
	cg = a6
	goto g
G:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bc
	ck = c + 12
	*(*int32)(unsafe.Add(a, uint32(ck))) = L
	Q = base.B2i32(bc < q)
	ax = ck
	goto H
I:
	cl = fa
	goto J
K:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 2) != 0 {
		goto bt
	}
	bd = D
bu:
	fe = m.G1
	if fe == 0 {
		c8 = Q
		bB = d
		c9 = ax
		bC = aw
		aO = bd
		goto aB
	}
	cm = bd
	goto L
bt:
	m.StepsLeft = b - 1
	fc = Fn10201(m, 2825, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		g = Q
		h = d
		i = ax
		j = c
		k = aw
		l = D
		n = 2
		goto a
	}
	bd = fc
	goto bu
M:
	cn = 0
	r = c + 20
	goto N
P:
	cp = *(*int32)(unsafe.Add(a, uint32(d+be<<2)))
	bf = base.B2i32(cp == 0)
	s = cp
	goto Q
R:
	if bf != 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	fi = base.B2i32(cq&31 == 5)
	if cq&31 == 5 {
		bp = fi
		aC = s
		goto af
	}
h:
	fj = *(*int32)(unsafe.Add(a, _consts[57]))
	R = fj
	goto S
T:
	cr = fk
	goto U
V:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 3) != 0 {
		goto bv
	}
	bg = R
bw:
	fo = m.G1
	if fo == 0 {
		goto bx
	}
by:
	ay = bg
	goto W
bv:
	m.StepsLeft = b - 1
	fm = Fn9996(m, 25246623, 7)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = R
		h = d
		i = s
		j = c
		k = z
		l = r
		n = 3
		goto a
	}
	bg = fm
	goto bw
bx:
	*(*int32)(unsafe.Add(a, _consts[57])) = bg
	goto by
X:
	bh = 0
	fq = m.G1
	if fq == 2 {
		goto bz
	}
	az = s
	bi = ay
	bj = bh
	bk = bh
	bl = s
bA:
	fA = m.G1
	fB = m.G1
	if fB == 2 {
		goto bB
	}
	cs = bh
bC:
	if base.B2i32(fA == 0)|base.B2i32(cs == 0) != 0 {
		goto bD
	}
	cu = az
bE:
	fK = m.G1
	if fK == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fU = m.G1
	if fU == 1 {
		g = ay
		h = d
		i = s
		j = c
		k = z
		l = r
		n = 4
		goto a
	}
	bm = cv
	goto Y
bz:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	fw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(S)+16))
	az = fv
	bi = fw
	bj = fx
	bk = fy
	bl = fz
	goto bA
bG:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ct
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bl
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 20
	cv = 0
	goto i
bB:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cs = fH
	goto bC
bD:
	ct = 0
	m.StepsLeft = b - 1
	fI = Fn10899(m, az, bi, bj, bk, bl, ct)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bG
	}
	cu = fI
	goto bE
bF:
	cv = cu
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bm
	aA = o + 12
	goto aa
ab:
	bn = 0
	fX = m.G1
	if fX == 2 {
		goto bH
	}
	aB = aA
	cx = bn
bI:
	f4 = m.G1
	if f4 == 2 {
		goto bJ
	}
	cy = bn
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
	A = cx
	cA = bn
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
bO:
	ge = m.G1
	cB = 0
	if base.B2i32(ge == cB)|base.B2i32(cy == cB) != 0 {
		goto bP
	}
	bo = A
bQ:
	gh = m.G1
	if gh == 0 {
		goto bR
	}
bS:
	cC = bo
bT:
	gi = m.G1
	if gi == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G1
	if gt == 1 {
		g = aA
		h = d
		i = s
		j = c
		k = z
		l = r
		n = 5
		goto a
	}
	cF = cE
	goto ac
bH:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aB = f2
	cx = f3
	goto bI
bV:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aB
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = A
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cE = 0
	goto j
bJ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cy = ga
	goto bK
bL:
	cz = *(*int32)(unsafe.Add(a, uint32(aB)))
	A = cz
	cA = base.B2i32(cz == 0)
	goto bM
bN:
	if cA != 0 {
		goto k
	}
	if A&3 != 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if gd&31 == 5 {
		cC = A
		goto bT
	}
k:
	goto bO
bP:
	m.StepsLeft = b - 1
	gf = Fn7668(m, A, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bV
	}
	bo = gf
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	goto bS
bU:
	cE = cC
	goto j
ad:
	gv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cG = gv
	goto ae
ag:
	aD = 0
	gx = m.G1
	if gx == 2 {
		goto bW
	}
	f = aC
	cH = aD
	cI = aD
	U = aD
bX:
	gG = m.G1
	if gG == 2 {
		goto bY
	}
	G = aD
bZ:
	gN = m.G1
	if gN == 0 {
		goto b0
	}
	aF = cH
	bq = cI
b1:
	gP = m.G1
	if aF != 0 {
		goto b2
	}
	cL = 1
b3:
	br = 0
	gQ = m.G1
	if base.B2i32(gQ == br)|base.B2i32(G == br) != 0 {
		goto b4
	}
	cM = br
b5:
	if cM != 0 {
		goto b6
	}
	t = bq
b7:
	gT = m.G1
	if gT != 0 {
		goto b8
	}
	aG = base.B2i32(t&-3 == 0)
b9:
	gU = m.G1
	if gU == 0 {
		goto ca
	}
	V = aG
	bs = U
cb:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(G == 1) != 0 {
		goto cc
	}
	W = bs
cd:
	gY = m.G1
	if gY == 0 {
		goto ce
	}
	aI = V
	aJ = t
cf:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(G == 2) != 0 {
		goto cg
	}
	cQ = f
ch:
	B = cQ
	H = aI
	I = aJ
	J = W
c:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(G == 3) != 0 {
		goto ci
	}
	aK = B
cj:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(G == 4) != 0 {
		goto ck
	}
	cR = aK
cl:
	ha = m.G1
	if ha == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hk = m.G1
	if hk == 1 {
		g = bp
		h = d
		i = aC
		j = c
		k = z
		l = r
		n = 6
		goto a
	}
	ac = cS
	goto ah
bW:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 16
	gB = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	gD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f = gC
	cH = gF
	cI = gE
	U = gD
	goto bX
b:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = ab
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aa
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cS = 0
	goto l
bY:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	G = gM
	goto bZ
b0:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = 127
	cK = int32(uint32(gO)>>22) & cJ
	aF = base.B2i32(cK != cJ)
	bq = cK
	goto b1
b2:
	cL = gP
	goto b3
b4:
	cM = cL
	goto b5
b6:
	m.StepsLeft = b - 1
	gR = Fn4607(m, f)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		X = f
		Y = aF
		Z = bq
		aa = U
		ab = 0
		goto b
	}
	t = gR
	goto b7
b8:
	aG = aF
	goto b9
ca:
	if aG != 0 {
		B = f
		H = aG
		I = t
		J = U
		goto c
	}
	m.StepsLeft = b - 1
	aH = Fn4663(m)
	a = m.M
	b = m.StepsLeft
	if aH == t {
		B = f
		H = aH
		I = t
		J = U
		goto c
	}
	m.StepsLeft = b - 1
	cN = Fn4669(m)
	a = m.M
	b = m.StepsLeft
	cO = base.B2i32(cN == 0)
	if cN == 0 {
		B = f
		H = aH
		I = t
		J = cO
		goto c
	}
	V = aH
	bs = cO
	goto cb
cc:
	m.StepsLeft = b - 1
	gW = Fn9544(m, f)
	a = m.M
	b = m.StepsLeft
	cP = 1
	gX = m.G1
	if gX == cP {
		X = f
		Y = V
		Z = t
		aa = bs
		ab = cP
		goto b
	}
	W = gW
	goto cd
ce:
	if W != 0 {
		B = f
		H = V
		I = t
		J = W
		goto c
	}
	m.StepsLeft = b - 1
	gZ = Fn4614(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g0 = Fn4614(m, V)
	a = m.M
	b = m.StepsLeft
	aI = g0
	aJ = gZ
	goto cf
cg:
	m.StepsLeft = b - 1
	g2 = Fn9569(m, f, aJ, aI)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		X = f
		Y = aI
		Z = aJ
		aa = W
		ab = 2
		goto b
	}
	cQ = g2
	goto ch
ci:
	m.StepsLeft = b - 1
	g5 = Fn5444(m, B)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		X = B
		Y = H
		Z = I
		aa = J
		ab = 3
		goto b
	}
	aK = g5
	goto cj
ck:
	m.StepsLeft = b - 1
	g8 = Fn9577(m, aK)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		X = aK
		Y = H
		Z = I
		aa = J
		ab = 4
		goto b
	}
	cR = g8
	goto cl
cm:
	cS = cR
	goto l
ai:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = r + hm*12 + 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = ac
	bt = cT
	goto aj
ak:
	m.StepsLeft = b - 1
	ho = Fn9581(m, ac)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		g = bt
		h = d
		i = ac
		j = c
		k = z
		l = r
		n = 7
		goto a
	}
	ad = ho
	goto al
am:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = r + cU*12
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = ad
	cV = ad + 16
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hr&32 != 0 {
		goto cn
	}
	cW = cV
co:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cW
	ae = cU + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	cX = base.B2i32(ae < q)
	if ae < q {
		co = cX
		be = ae
		z = aM
		goto O
	}
	bu = cX
	cY = ae
	bv = aM
	goto an
cn:
	hs = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = hs
	goto co
ao:
	bw = cY
	goto ap
aq:
	m.StepsLeft = b - 1
	hv = Fn10201(m, 2825, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = bu
		h = d
		i = bw
		j = c
		k = bv
		l = r
		n = 8
		goto a
	}
	bx = hv
	goto ar
as:
	cZ = bu
	goto at
av:
	hz = *(*int32)(unsafe.Add(a, uint32(K-4)))
	hA = *(*int32)(unsafe.Add(a, uint32(K)))
	af = hA
	ag = hz
	goto aw
ax:
	hC = m.G1
	if hC == 2 {
		goto cp
	}
	by = ag
	bz = af
cq:
	hJ = m.G1
	hK = m.G1
	if hK == 2 {
		goto cr
	}
	c3 = 0
cs:
	if base.B2i32(hJ == 0)|base.B2i32(c3 == 0) != 0 {
		goto ct
	}
m:
	h1 = m.G1
	if h1 == 1 {
		g = aN
		h = af
		i = K
		j = c
		k = ag
		l = bx
		n = 9
		goto a
	}
	goto ay
cp:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 8
	hG = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(c2)))
	hI = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	by = hH
	bz = hI
	goto cq
cu:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = by
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bz
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	goto m
cr:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	c3 = hQ
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn9583(m, by, bz)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cu
	}
	goto m
az:
	c5 = K + 12
	bA = aN - 1
	if bA != 0 {
		aN = bA
		c0 = af
		K = c5
		c1 = ag
		goto au
	}
	c6 = bA
	c7 = c5
	goto aA
aC:
	bD = c8
	goto aD
aE:
	if bD != 0 {
		goto aN
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	h7 = *(*int32)(unsafe.Add(a, uint32(c+h6*12+24)))
	h8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h8 != 0 {
		goto cv
	}
cw:
	aP = base.B2i32(ak == 0)
	ah = h5
	ai = h7
	goto aF
cv:
	bE = o + 8
	h9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h9 == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = da
	if bF == da {
		goto n
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	db = bF + 4
	ib = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(db))) = 0
	m.StepsLeft = b - 1
	Fn5846(m, ib, ia)
	a = m.M
	b = m.StepsLeft
n:
	goto cw
aG:
	dc = ic
	goto aH
aI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 10) != 0 {
		goto cx
	}
cy:
	goto aJ
cx:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = aP
		h = bB
		i = ah
		j = ai
		k = bC
		l = aO
		n = 10
		goto a
	}
	goto cy
aK:
	ih = m.G1
	if ih == 2 {
		goto cz
	}
	aQ = 25198404
	bH = ah
	bI = ai
cA:
	ip = m.G1
	if ip == 2 {
		goto cB
	}
	bJ = 0
cC:
	iw = m.G1
	dd = 0
	if base.B2i32(iw == dd)|base.B2i32(bJ == dd) != 0 {
		goto cD
	}
	bK = aQ
cE:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(bJ == 1) != 0 {
		goto cF
	}
cG:
	iB = m.G1
	if iB == 0 {
		goto cH
	}
cI:
	iL = m.G1
	if iL == 1 {
		g = aP
		h = bB
		i = ah
		j = ai
		k = bC
		l = aO
		n = 11
		goto a
	}
	goto aL
cz:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bG)))
	in = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aQ = im
	bH = in
	bI = io
	goto cA
o:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = dg
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = df
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	goto cI
cB:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	bJ = iv
	goto cC
cD:
	m.StepsLeft = b - 1
	ix = Fn5218(m, aQ, bH, bI)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		df = aQ
		dg = 0
		goto o
	}
	bK = ix
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn5256(m, bK)
	a = m.M
	b = m.StepsLeft
	de = 1
	iA = m.G1
	if iA == de {
		df = bK
		dg = de
		goto o
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iO != 0 {
		goto cJ
	}
p:
	m.G0 = o + 16
	dj = 1
	m.StepsLeft = b
	return q<<(uint(dj)%32) | dj
cJ:
	bM = o + 8
	iP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if iP == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = dh
	if bN == dh {
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	di = bN + 4
	iR = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(di))) = 0
	m.StepsLeft = b - 1
	Fn5846(m, iR, iQ)
	a = m.M
	b = m.StepsLeft
q:
	goto p
	goto p
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bq = 25314004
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
	e3 = Fn11064(m, az, aB, bt, bt)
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
	e8 = Fn10006(m, aB)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[58])))
	bu = ad
	bv = e7
	goto n
bj:
	m.StepsLeft = b - 1
	Fn5148(m, az, bq, bw, A)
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
	fo = *(*int32)(unsafe.Add(a, _consts[59]))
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
	fH = Fn10917(m, aF, bx, by, bz, c0)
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
	Fn9567(m, x)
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
	Fn6313(m, B, db)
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
	gq = *(*int32)(unsafe.Add(a, _consts[17]))
	aH = gq
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5082(m, aH, 25238433, 0)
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
	Fn10196(m)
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
	gx = *(*int32)(unsafe.Add(a, _consts[17]))
	aI = gx
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn5082(m, aI, 27754624, 0)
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
	gC = *(*int32)(unsafe.Add(a, _consts[17]))
	bI = gC
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5082(m, bI, 25249197, 0)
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
	gY = Fn6605(m, ai, aM, t)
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
	hn = Fn10884(m, H, 3473, bU, bU)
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
	ht = Fn7641(m, H)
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
	hI = Fn6606(m, aP, t, aQ)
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
	h3 = *(*int32)(unsafe.Add(a, _consts[60]))
	aR = h3
	aS = dx ^ aj - dx
	goto ct
cu:
	b1 = 1
	m.StepsLeft = b - 1
	h5 = Fn4220(m, aR, b1, b1)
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
	iF = Fn7471(m, Y, Q)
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
	iM = Fn4294(m, C, Q)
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
	Fn7432(m, aW, aX, dL)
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
	iW = Fn10884(m, aY, 43, dM, y)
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
	jc = *(*int32)(unsafe.Add(a, _consts[17]))
	a5 = jc
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5082(m, a5, 25238433, 0)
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
	Fn5226(m, Z)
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
	jk = *(*int32)(unsafe.Add(a, _consts[17]))
	a6 = jk
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5082(m, a6, 25238433, 0)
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
	d4 = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = d4
	ct = d4
	cu = cs
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn10195(m, ct)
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
	jT = *(*int32)(unsafe.Add(a, _consts[17]))
	bf = jT
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5082(m, bf, 27754624, 0)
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
	ke = Fn5348(m)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(R+24)))
	bh = kg
	av = kf
	goto di
dj:
	m.StepsLeft = b - 1
	ki = Fn5218(m, 25258375, av, bh)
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
	kn = *(*int32)(unsafe.Add(a, _consts[61]))
	bj = kn
	goto do
dp:
	m.StepsLeft = b - 1
	kp = Fn10711(m, aw, bj, 27)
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
	Fn5256(m, aw)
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
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, dd, de, df, dg, dh, z, di, dj, dk, dl, dm, dn, v, A, c int32
	var bN, bO, bP, do, dp, dq, dr, ds, dt, du, f, dv, dw, bQ, Y, Z int32
	var r, dx, dy, aG, aH, bR, bS, H, aa, d, aI, dz, dA, bT, dB, dC int32
	var dD, dE, dF, dG, dH, ab, dI, dJ, dK, dL, dM, dN, dO, dP, bU, bV int32
	var dQ, dR, bW, dS, dT, dU, dV, dW, dX, bX, dY, dZ, d0, d1, d2, bY int32
	var d3, bZ, q, d4, aJ, d5, aK, aL, aM, aN, d6, b0, d7, d8, d9, ea int32
	var eb, ec, ed, u, ee, ef, eg, eh, ei, ej, ek, b1, el, b2, em, en int32
	var eo, b3, ep, eq, b4, b5, er, es, et, eu, ev, ew, b6, ex, ey, ez int32
	var eA, eB, b7, b8, eC, g, eD, eE, I, b9, eF, eG, eH, aO, eI, aP int32
	var eJ, eK, eL, ca, B, J, eM, cb, eN, eO, eP, cc, eQ, cd, eR, eS int32
	var aQ, ce, cf, cg, ac, aR, eT, ad, eU, eV, eW, eX, eY, ae, eZ, e0 int32
	var e1, e2, w, ch, ci, cj, e3, e4, e5, e6, e7, e8, e9, af, fa, aS int32
	var ag, K, aT, fb, ck, cl, aU, ah, fc, cm, aV, fd, cn, fe, ff, aW int32
	var fg, fh, co, fi, cp, cq, cr, ai, fj, fk, L, fl, fm, cs, fn, aX int32
	var fo, aY, fp, fq, aZ, a0, a1, a2, fr, fs, ft, fu, fv, fw, aj, fx int32
	var fy, fz, fA, fB, ct, fC, fD, a3, cu, fE, cv, cw, e, x, h, fF int32
	var a4, N, fG, cx, fH, fI, fJ, C, ak, a5, y, al, fK, cy, fL, O int32
	var fM, fN, fO, a6, fP, cz, a7, fQ, am, fR, a8, fS, fT, fU, fV, fW int32
	var an, fX, fY, fZ, f0, i, a9, ba, cA, f1, f2, f3, f4, f5, f6, f7 int32
	var P, f8, Q, f9, ga, ao, ap, cB, cC, gb, cD, gc, gd, ge, cE, D int32
	var gf, gg, gh, cF, gi, bb, gj, E, R, gk, gl, gm, cG, cH, gn, gp int32
	var bc, gq, gr, gs, aq, ar, as, gt, gu, gv, gw, gx, gy, at, gz, gA int32
	var gB, cI, gC, cJ, bd, au, gD, cK, gE, gF, gG, gH, gI, be, gJ, gK int32
	var gL, s, t, bf, gM, gN, gO, gP, gQ, gR, gS, av, gT, cL, gU, gV int32
	var cM, bg, cN, gW, cO, gX, bh, cP, cQ, gY, aw, cR, cS, bi, bj, gZ int32
	var cT, g0, g1, bk, g2, cU, cV, ax, g3, g4, g5, g6, ay, az, g7, cW int32
	var g8, g9, cX, cY, cZ, ha, hb, bl, hc, hd, he, bm, bn, bo, bp, hf int32
	var hg, hh, hi, hj, hk, bq, hl, hm, hn, br, ho, bs, hp, S, aA, aB int32
	var aC, aD, hq, c0, hr, hs, ht, hu, hv, bt, hw, hx, hy, aE, bu, bv int32
	var hz, hA, hB, hC, hD, hE, hF, bw, hG, c1, hH, hI, bx, hJ, c2, hK int32
	var hL, c3, c4, hM, hN, hO, hP, hQ, hR, by, hS, hT, hU, hV, hW, T int32
	var U, F, V, W, hX, hY, hZ, c5, bz, bA, bB, bC, h0, h1, aF, h2 int32
	var h3, h4, bD, bE, bF, bG, bH, h5, bI, h6, h7, h8, h9, ia, c6, ib int32
	var ic, c7, c8, id, ie, ig, ih, ii, ij, ik, c9, il, im, bJ, da, bK int32
	var bL, in, db, io, ip, iq, ir, is, it, iu, iv, dc, iw, ix, iy, iz int32
	var iA, iB, bM, iC, iD, iE, j, k, l, n, o, p, iF, iG, iH, iI int32
	var iJ, iK, G, iL, iM, iN int32
	X = 0
	dd = m.G1
	if dd == 2 {
		goto s
	}
	v = l0
	A = l1
	c = l2
	bN = X
	bO = X
	bP = X
t:
	do = m.G1
	if do == 2 {
		goto u
	}
	f = X
v:
	dv = m.G1
	if dv == 0 {
		goto w
	}
	Y = bN
	Z = bO
	r = bP
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	H = v
	aa = A
	d = Y
	aI = Z
z:
	dz = m.G1
	if dz|aa == 0 {
		q = H >> 1
		goto A
	}
	dA = m.G1
	bT = 0
	if base.B2i32(dA == bT)|base.B2i32(f == bT) != 0 {
		goto B
	}
	bZ = aa
C:
	q = bZ
A:
	d4 = m.G1
	if d4 != 0 {
		goto D
	}
	aJ = d & -3
E:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
	aM = aJ
	aN = aI
G:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	g = aM
I:
	eD = m.G1
	eE = m.G1
	if eE != 0 {
		goto J
	}
	I = base.B2i32(g != 2)
K:
	if I != 0 {
		goto L
	}
	b9 = 1
M:
	if b9 != 0 {
		goto N
	}
	aP = I
O:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
Q:
	eL = m.G1
	if eL == 0 {
		goto R
	}
	B = d
	J = aP
S:
	eM = m.G1
	if J != 0 {
		goto T
	}
	cb = 1
U:
	if cb != 0 {
		goto V
	}
	ac = B
	aR = J
W:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	fB = m.G1
	if fB == 0 {
		goto Z
	}
	cv = ac
	cw = aR
aa:
	e = g
	x = cv
	h = cw
b:
	fF = m.G1
	if fF == 0 {
		goto ab
	}
	N = x
ac:
	fG = m.G1
	if N != 0 {
		goto ad
	}
	cx = 1
ae:
	if cx != 0 {
		goto af
	}
ag:
	fJ = m.G1
	if fJ == 0 {
		goto ah
	}
	a5 = q
	y = c
	al = N
ai:
	fK = m.G1
	if fK == 0 {
		goto aj
	}
	O = a5
ak:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	a6 = al
am:
	fP = m.G1
	if fP == 0 {
		bd = O
		au = a6
		goto an
	}
	cz = O
	a7 = a6
ao:
	fQ = m.G1
	if fQ != 0 {
		goto ap
	}
	am = r + 20
aq:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	cJ = a7
as:
	bd = am
	au = cJ
an:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	bs = e
au:
	hp = m.G1
	if hp == 0 {
		goto av
	}
	S = bs
	aA = bd
	aB = y
	aC = au
	aD = h
k:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	hW = m.G1
	if hW == 0 {
		goto ay
	}
	T = S
	U = aA
	F = aB
	V = aC
	W = aD
d:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 11) != 0 {
		goto az
	}
aA:
	hZ = m.G1
	if hZ == 0 {
		goto aB
	}
	c5 = T
	bz = U
	bA = F
	bB = V
	bC = W
aC:
	h0 = m.G1
	if h0 == 0 {
		goto aD
	}
	aF = c5
aE:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 12) != 0 {
		goto aF
	}
aG:
	h4 = m.G1
	if h4 == 0 {
		goto aH
	}
	bD = aF
	bE = bz
	bF = bA
	bG = bB
	bH = bC
aI:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 13) != 0 {
		goto aJ
	}
aK:
	iA = m.G1
	if iA == 0 {
		goto aL
	}
	bM = bD
aM:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(f == 14) != 0 {
		goto aN
	}
aO:
	iE = m.G1
	if iE == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 24
	dh = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = di
	A = dn
	c = dj
	bN = dk
	bO = dl
	bP = dm
	goto t
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = p
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 24
	m.StepsLeft = b
	return 0
u:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto v
w:
	dw = m.G0
	bQ = dw - 32
	m.G0 = bQ
	Y = base.B2i32(v <= 0)
	Z = 1
	r = bQ
	goto x
y:
	if Y != 0 {
		S = v
		aA = A
		aB = c
		aC = Y
		aD = Z
		goto k
	}
	if v != 1 {
		goto aQ
	}
	aG = 2
	aH = Z
aR:
	bR = base.B2i32(aH == 0)
	if aH == 0 {
		S = v
		aA = A
		aB = c
		aC = aG
		aD = bR
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	H = bS
	aa = base.B2i32(bS&1 == 0)
	d = aG
	aI = bR
	goto z
aQ:
	dy = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aG = dy
	aH = base.B2i32(v == 2)
	goto aR
B:
	dB = m.G1
	if dB == 2 {
		goto aS
	}
	ab = H
aT:
	dI = m.G1
	dJ = m.G1
	if dJ == 2 {
		goto aU
	}
	bU = 0
aV:
	if base.B2i32(dI == 0)|base.B2i32(bU == 0) != 0 {
		goto aW
	}
	bW = ab
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d3 = m.G1
	if d3 == 1 {
		j = H
		k = aa
		l = c
		n = d
		o = aI
		p = 0
		goto a
	}
	bZ = bY
	goto C
aS:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ab = dH
	goto aT
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bV
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + bX
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ab
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bX
	bY = 0
	goto l
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bU = dP
	goto aV
aW:
	bV = 0
	m.StepsLeft = b - 1
	dQ = Fn7479(m, ab, bV)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aZ
	}
	bW = dQ
	goto aX
aY:
	bY = bW
	goto l
D:
	aJ = H
	goto E
F:
	if aJ == 0 {
		goto a0
	}
	aK = 1
	if d&aK != 0 {
		goto a1
	}
	aL = 6
	if d == aL {
		e = aL
		x = d
		h = aK
		goto b
	}
	aM = aL
	aN = aK
	goto G
a0:
	e = d
	x = d
	h = 0
	goto b
a1:
	e = d
	x = d
	h = d >> 1
	goto b
H:
	b0 = 0
	d7 = m.G1
	if d7 == 2 {
		goto a2
	}
	u = d
a3:
	ee = m.G1
	if ee == 2 {
		goto a4
	}
	b1 = b0
a5:
	el = m.G1
	if el != 0 {
		goto a6
	}
	b2 = base.B2i32(u == 0)
a7:
	em = m.G1
	if em == 0 {
		goto a8
	}
a9:
	eo = m.G1
	b3 = 0
	if base.B2i32(eo == b3)|base.B2i32(b1 == b3) != 0 {
		goto ba
	}
	b4 = u
bb:
	b5 = b4
bc:
	er = m.G1
	if er == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b8 = 1
	eC = m.G1
	if eC == b8 {
		j = aM
		k = q
		l = c
		n = d
		o = aN
		p = b8
		goto a
	}
	g = b7
	goto I
a2:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	u = ed
	goto a3
be:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + b6
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = u
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + b6
	b7 = 0
	goto m
a4:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b1 = ek
	goto a5
a6:
	b2 = b0
	goto a7
a8:
	if b2 != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if en&31 == 5 {
		b5 = u
		goto bc
	}
n:
	goto a9
ba:
	m.StepsLeft = b - 1
	ep = Fn7671(m, u, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto be
	}
	b4 = ep
	goto bb
bd:
	b7 = b5
	goto m
J:
	I = aN
	goto K
L:
	b9 = eD
	goto M
N:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 2) != 0 {
		goto bf
	}
	aO = I
bg:
	eI = m.G1
	if eI == 0 {
		goto bh
	}
	aP = aO
	goto O
bf:
	m.StepsLeft = b - 1
	eG = Fn7453(m, d)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		j = g
		k = q
		l = c
		n = d
		o = I
		p = 2
		goto a
	}
	aO = eG
	goto bg
bh:
	e = d
	x = d
	h = aO
	goto b
P:
	m.StepsLeft = b - 1
	Fn9567(m, g)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = g
		k = q
		l = c
		n = d
		o = aP
		p = 3
		goto a
	}
	goto Q
R:
	ca = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = ca
	J = base.B2i32(256 < ca)
	goto S
T:
	cb = eM
	goto U
V:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 4) != 0 {
		goto bi
	}
	cc = J
bj:
	eQ = m.G1
	if eQ != 0 {
		goto bk
	}
	cd = g + 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eR&32 != 0 {
		goto bl
	}
	aQ = cd
bm:
	ce = 256 - B
	if ce != 0 {
		goto bn
	}
bo:
	cf = aQ
	cg = 257
bp:
	ac = cg
	aR = cf
	goto W
bi:
	m.StepsLeft = b - 1
	eO = Fn9526(m, g, 257)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		j = g
		k = q
		l = c
		n = B
		o = J
		p = 4
		goto a
	}
	cc = eO
	goto bj
bk:
	cf = cc
	cg = B
	goto bp
bl:
	eS = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = eS
	goto bm
bn:
	base.MemoryFill(m, B+aQ, int32(0), ce)
	goto bo
X:
	ad = 0
	eU = m.G1
	if eU == 2 {
		goto bq
	}
	w = g
	ch = ad
	ci = ad
	cj = ad
br:
	e3 = m.G1
	if e3 == 2 {
		goto bs
	}
	af = ad
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	ag = ch
	K = ci
	aT = cj
bv:
	fb = m.G1
	if fb == 0 {
		goto bw
	}
	aU = ag
	ah = aT
bx:
	fc = m.G1
	if ah != 0 {
		goto by
	}
	cm = 1
bz:
	aV = 0
	fd = m.G1
	if base.B2i32(fd == aV)|base.B2i32(af == aV) != 0 {
		goto bA
	}
	cn = aV
bB:
	if cn != 0 {
		goto bC
	}
	aW = aU
bD:
	fg = m.G1
	if fg == 0 {
		goto bE
	}
	cp = aW
	cq = ah
bF:
	cr = cp
	ai = cq
bG:
	fj = m.G1
	if fj == 0 {
		goto bH
	}
	L = cr
bI:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(af == 1) != 0 {
		goto bJ
	}
	aX = K
bK:
	fo = m.G1
	if fo != 0 {
		goto bL
	}
	aY = aX - L
bM:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(af == 2) != 0 {
		goto bN
	}
e:
	fA = m.G1
	if fA == 1 {
		j = g
		k = q
		l = c
		n = ac
		o = aR
		p = 5
		goto a
	}
	goto Y
bq:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w = eZ
	ch = e2
	ci = e0
	cj = e1
	goto br
f:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = a2
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a1
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	goto e
bs:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	af = e9
	goto bt
bu:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS&8192 != 0 {
		goto e
	}
	ag = aS
	K = base.B2i32(uint32(aS&532676608) < 12582912)
	aT = 1
	goto bv
bw:
	if K != 0 {
		cr = ag
		ai = aT
		goto bG
	}
	ck = 127
	cl = int32(uint32(ag)>>22) & ck
	aU = cl
	ah = base.B2i32(cl != ck)
	goto bx
by:
	cm = fc
	goto bz
bA:
	cn = cm
	goto bB
bC:
	m.StepsLeft = b - 1
	fe = Fn4607(m, w)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		aZ = aU
		a0 = K
		a1 = ah
		a2 = 0
		goto f
	}
	aW = fe
	goto bD
bE:
	m.StepsLeft = b - 1
	fh = Fn4614(m, aW)
	a = m.M
	b = m.StepsLeft
	co = fh + 12
	fi = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = co
	cq = fi
	goto bF
bH:
	fk = *(*int32)(unsafe.Add(a, uint32(w+12)))
	L = fk
	goto bI
bJ:
	m.StepsLeft = b - 1
	fm = Fn9518(m, w)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fn = m.G1
	if fn == cs {
		aZ = L
		a0 = K
		a1 = ai
		a2 = cs
		goto f
	}
	aX = fm
	goto bK
bL:
	aY = aX
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn9513(m, w, L, aY, ai)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		aZ = L
		a0 = aY
		a1 = ai
		a2 = 2
		goto f
	}
	goto e
Z:
	ct = g + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fC&32 != 0 {
		goto bO
	}
	a3 = ct
bP:
	cu = ac + a3 - 1
	fE = 17
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(fE)
	cv = cu
	cw = a3
	goto aa
bO:
	fD = *(*int32)(unsafe.Add(a, uint32(ct)))
	a3 = fD
	goto bP
ab:
	if c == 0 {
		T = e
		U = q
		F = c
		V = x
		W = h
		goto d
	}
	if c&3 != 0 {
		T = e
		U = q
		F = c
		V = x
		W = h
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&2048 != 0 {
		T = e
		U = q
		F = c
		V = a4
		W = h
		goto d
	}
	N = base.B2i32(a4&16415 != 16389)
	goto ac
ad:
	cx = fG
	goto ae
af:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 6) != 0 {
		goto bQ
	}
bR:
	goto ag
bQ:
	m.StepsLeft = b - 1
	Fn9567(m, c)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		j = e
		k = q
		l = c
		n = N
		o = h
		p = 6
		goto a
	}
	goto bR
ah:
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if C == 0 {
		c5 = e
		bz = q
		bA = C
		bB = N
		bC = h
		goto aC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ak < 0 {
		bD = e
		bE = q
		bF = C
		bG = ak
		bH = h
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 3314
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = r + 8
	a5 = base.B2i32(e == 0)
	y = C
	al = ak
	goto ai
aj:
	if a5 != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	fL = base.B2i32(cy&31 == 5)
	if cy&31 == 5 {
		cz = fL
		a7 = al
		goto ao
	}
o:
	O = r + 8
	goto ak
al:
	m.StepsLeft = b - 1
	fN = Fn10211(m, y, 3314, O, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		j = e
		k = O
		l = y
		n = al
		o = h
		p = 7
		goto a
	}
	a6 = fN
	goto am
ap:
	am = cz
	goto aq
ar:
	a8 = 0
	fS = m.G1
	if fS == 2 {
		goto bS
	}
	i = e
	a9 = 3315
	ba = am
	cA = a8
bT:
	f1 = m.G1
	if f1 == 2 {
		goto bU
	}
	P = a8
bV:
	f8 = m.G1
	if f8 != 0 {
		goto bW
	}
	Q = base.B2i32(i == 0)
bX:
	f9 = m.G1
	ga = m.G1
	if ga != 0 {
		goto bY
	}
	if Q != 0 {
		E = i
		R = Q
		goto g
	}
	if i&3 != 0 {
		E = i
		R = Q
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao&2048 != 0 {
		E = i
		R = ao
		goto g
	}
	ap = ao
	cB = base.B2i32(ao&16415 != 16389)
bZ:
	if cB != 0 {
		goto b0
	}
	cC = 1
b1:
	if cC != 0 {
		goto b2
	}
	D = ap
b3:
	gf = m.G1
	if gf == 0 {
		goto b4
	}
b5:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(P == 1) != 0 {
		goto b6
	}
	bb = i
b7:
	gj = m.G1
	if gj == 0 {
		goto b8
	}
	E = bb
	R = D
g:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(P == 2) != 0 {
		goto b9
	}
ca:
	gm = m.G1
	if gm == 0 {
		goto cb
	}
	cG = E
	cH = R
cc:
	gn = m.G1
	if gn == 0 {
		goto cd
	}
	bc = cG
ce:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(P == 3) != 0 {
		goto cf
	}
cg:
	gs = m.G1
	if gs == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gC = m.G1
	if gC == 1 {
		j = e
		k = am
		l = y
		n = a7
		o = h
		p = 8
		goto a
	}
	cJ = cI
	goto as
bS:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 16
	fW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(an)))
	fY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i = fX
	a9 = fY
	ba = fZ
	cA = f0
	goto bT
c:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = as
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	cI = 0
	goto p
bU:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	P = f7
	goto bV
bW:
	Q = cA
	goto bX
bY:
	ap = Q
	cB = a8
	goto bZ
b0:
	cC = f9
	goto b1
b2:
	gb = m.G1
	cD = 0
	if base.B2i32(gb == cD)|base.B2i32(P == cD) != 0 {
		goto ci
	}
cj:
	gd = m.G1
	if gd != 0 {
		goto ck
	}
	ge = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = ge
cl:
	D = cE
	goto b3
ci:
	m.StepsLeft = b - 1
	Fn9567(m, i)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		aq = i
		ar = ap
		as = 0
		goto c
	}
	goto cj
ck:
	cE = ap
	goto cl
b4:
	if D&524288 != 0 {
		cG = i
		cH = D
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D | 524288
	goto b5
b6:
	m.StepsLeft = b - 1
	gh = Fn5300(m, a9, ba, 3309, i)
	a = m.M
	b = m.StepsLeft
	cF = 1
	gi = m.G1
	if gi == cF {
		aq = i
		ar = D
		as = cF
		goto c
	}
	bb = gh
	goto b7
b8:
	cI = bb
	goto p
b9:
	m.StepsLeft = b - 1
	Fn5226(m, E)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		aq = E
		ar = R
		as = 2
		goto c
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	gp = *(*int32)(unsafe.Add(a, _consts[51]))
	bc = gp
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5082(m, bc, 25250661, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		aq = bc
		ar = cH
		as = 3
		goto c
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cK = 0
	gE = m.G1
	if gE == 2 {
		goto cm
	}
	s = au
	t = e
	bf = y
cn:
	gM = m.G1
	if gM == 2 {
		goto co
	}
	av = cK
cp:
	gT = m.G1
	if gT != 0 {
		goto cq
	}
	cL = base.B2i32(s < 0)
cr:
	gU = m.G1
	if gU == 0 {
		goto cs
	}
	bi = t
	bj = bf
ct:
	gZ = m.G1
	cT = 0
	if base.B2i32(gZ == cT)|base.B2i32(av == cT) != 0 {
		goto cu
	}
	bk = s
cv:
	g2 = m.G1
	if g2 == 0 {
		goto cw
	}
	cU = bk
	cV = bi
	ax = bj
cx:
	g3 = m.G1
	if g3 == 0 {
		goto cy
	}
	ay = cU
	az = cV
cz:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(av == 1) != 0 {
		goto cA
	}
cB:
	g9 = m.G1
	if g9 == 0 {
		goto cC
	}
	cX = ay
	cY = az
	cZ = ax
cD:
	ha = m.G1
	if ha == 0 {
		goto cE
	}
	bl = cX
cF:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(av == 2) != 0 {
		goto cG
	}
cH:
	he = m.G1
	if he == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ho = m.G1
	if ho == 1 {
		j = e
		k = bd
		l = y
		n = au
		o = h
		p = 9
		goto a
	}
	bs = br
	goto au
cm:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(be)))
	gK = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(be)+8))
	s = gJ
	t = gK
	bf = gL
	goto cn
i:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bp
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bo
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	br = 0
	goto h
co:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	av = gS
	goto cp
cq:
	cL = cK
	goto cr
cs:
	if cL != 0 {
		cU = s
		cV = t
		ax = bf
		goto cx
	}
	gV = base.B2i32(t == 0)
	if t == 0 {
		aw = gV
		goto j
	}
	cM = t & 3
	if cM != 0 {
		aw = cM
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if bg&31 != 5 {
		aw = bg
		goto j
	}
	cN = t + 16
	if bg&8192 != 0 {
		goto cJ
	}
	cO = cN
cK:
	gX = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bh = cO + gX - 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cQ = base.B2i32(cP != 17)
	if cP != 17 {
		cX = s
		cY = bh
		cZ = cQ
		goto cD
	}
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(gY)
	aw = cQ
j:
	cR = base.B2i32(1073741823 < uint32(s))
	if cR == 0 {
		goto cL
	}
	bi = cR
	bj = aw
	goto ct
cJ:
	gW = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = gW
	goto cK
cL:
	cS = 1
	br = s<<(uint(cS)%32) | cS
	goto h
cu:
	m.StepsLeft = b - 1
	g0 = Fn4241(m, s)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bm = s
		bn = bi
		bo = bj
		bp = 0
		goto i
	}
	bk = g0
	goto cv
cw:
	br = bk
	goto h
cy:
	m.StepsLeft = b - 1
	g4 = Fn5348(m)
	a = m.M
	b = m.StepsLeft
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	ay = g5
	az = g6
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5217(m, 25248415, ay, az)
	a = m.M
	b = m.StepsLeft
	cW = 1
	g8 = m.G1
	if g8 == cW {
		bm = ay
		bn = az
		bo = ax
		bp = cW
		goto i
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	hb = *(*int32)(unsafe.Add(a, _consts[19]))
	bl = hb
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5082(m, bl, 25250373, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		bm = bl
		bn = cY
		bo = cZ
		bp = 2
		goto i
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = r + 32
	m.StepsLeft = b
	return bs
aw:
	c0 = 2
	hr = m.G1
	if hr == c0 {
		goto cM
	}
	aE = S
	bu = 1
	bv = c0
cN:
	hz = m.G1
	if hz == 2 {
		goto cO
	}
	bw = 0
cP:
	hG = m.G1
	c1 = 0
	if base.B2i32(hG == c1)|base.B2i32(bw == c1) != 0 {
		goto cQ
	}
	bx = aE
cR:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bw == 1) != 0 {
		goto cS
	}
cT:
	hL = m.G1
	if hL == 0 {
		goto cU
	}
cV:
	hV = m.G1
	if hV == 1 {
		j = S
		k = aA
		l = aB
		n = aC
		o = aD
		p = 10
		goto a
	}
	goto ax
cM:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 12
	hv = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(bt)))
	hx = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	aE = hw
	bu = hx
	bv = hy
	goto cN
q:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = c4
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(by))) = c3
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bv
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	goto cV
cO:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	bw = hF
	goto cP
cQ:
	m.StepsLeft = b - 1
	hH = Fn10850(m, aE, bu, bv)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		c3 = aE
		c4 = 0
		goto q
	}
	bx = hH
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5256(m, bx)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hK = m.G1
	if hK == c2 {
		c3 = bx
		c4 = c2
		goto q
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn5226(m, F)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		j = T
		k = U
		l = F
		n = V
		o = W
		p = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	h1 = *(*int32)(unsafe.Add(a, _consts[17]))
	aF = h1
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5082(m, aF, 25238433, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		j = aF
		k = bz
		l = bA
		n = bB
		o = bC
		p = 12
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bI = 0
	h6 = m.G1
	if h6 == 2 {
		goto cW
	}
	c7 = bI
	c8 = bI
cX:
	id = m.G1
	if id == 2 {
		goto cY
	}
	c9 = bI
cZ:
	il = m.G1
	if il == 0 {
		goto c0
	}
	bK = c7
	bL = c8
c1:
	in = m.G1
	db = 0
	if base.B2i32(in == db)|base.B2i32(c9 == db) != 0 {
		goto c2
	}
c3:
	ip = m.G1
	if ip == 0 {
		goto c4
	}
r:
	iz = m.G1
	if iz == 1 {
		j = bD
		k = bE
		l = bF
		n = bG
		o = bH
		p = 13
		goto a
	}
	goto aK
cW:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 8
	ia = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(c6)))
	ic = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = ic
	c8 = ib
	goto cX
c5:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bL
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bK
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	goto r
cY:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	c9 = ik
	goto cZ
c0:
	im = m.G0
	bJ = im - 16
	m.G0 = bJ
	m.StepsLeft = b - 1
	da = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = da
	bK = da
	bL = bJ
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn10195(m, bK)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = bL + 16
	goto r
aL:
	iB = *(*int32)(unsafe.Add(a, _consts[17]))
	bM = iB
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5082(m, bM, 27754624, 0)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		j = bM
		k = bE
		l = bF
		n = bG
		o = bH
		p = 14
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	dP = *(*int32)(unsafe.Add(a, _consts[57]))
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
	dS = Fn9996(m, 25246623, 7)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = aX
	goto aY
aJ:
	bJ = 0
	m.StepsLeft = b - 1
	dW = Fn11065(m, i, T, bJ, bJ, i)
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
	d0 = Fn9618(m, al)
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
	d5 = Fn5443(m, am)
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
		ek = *(*int32)(unsafe.Add(a, _consts[62]))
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
	em = Fn6020(m, y, ar)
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
	eF = Fn7668(m, at, 7, 25170098, 3361)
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
	ff = Fn6002(m, J, ay)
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
	fl = Fn6002(m, W, a8)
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
	Fn6364(m, aC, aD, ab, ac, D, N)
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
	f1 = Fn7479(m, aG, cI)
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
	cN = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cN
	ad = gh
	ae = gg
	af = cN
	goto ai
aj:
	m.StepsLeft = b - 1
	gj = Fn5644(m, af, e, 11, 1610612736, 0, 16)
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
	gn = Fn6369(m, ag, C, ad, ae, aI, P)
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
	gI = Fn10850(m, aR, bm, bn)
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
	Fn5256(m, bp)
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
	hf = Fn10850(m, aS, bt, bu)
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
	Fn5256(m, bw)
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
func Fn7063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, L, i, N, O, al, am, an, ao, ap, aq, ar int32
	var as, at, au, bI, bJ, bK, bL, bM, bN, bO, r, bP, bQ, n, av, bR int32
	var aw, bS, ax, P, ay, c, j, k, bT, az, aA, Q, v, R, w, l int32
	var s, bU, bV, S, bW, t, aB, bX, bY, aC, x, y, T, bZ, aD, b0 int32
	var b1, d, b2, b3, aE, aF, aG, U, aH, b4, aI, aJ, b5, b6, aK, z int32
	var V, W, X, b7, b8, aL, b9, e, ca, cb, aM, aN, Y, cc, aO, aP int32
	var aQ, aR, aS, aT, o, A, cd, aU, u, B, ce, cf, cg, aV, C, ch int32
	var ci, cj, p, ck, Z, aW, aX, aY, aa, aZ, a0, a1, a2, ab, q, cl int32
	var a3, a4, cm, a5, cn, co, a6, a7, a8, a9, cp, ac, ad, D, cq, ba int32
	var cr, cs, bb, ae, ct, af, bc, cu, bd, be, bf, bg, bh, cv, ag, ah int32
	var ai, aj, ak, cw, bi, bj, cx, cy, bk, bl, bm, cz, cA, cB, E, F int32
	var G, H, I, J, K, cC, cD, cE, cF, cG, cH, g, cI, cJ, cK int32
	var bn, bo int64
	h = 0
	bp = m.G1
	if bp == 2 {
		goto e
	}
	L = l0
	i = l1
	N = l2
	O = l3
	al = h
	am = h
	an = h
	ao = h
	ap = h
	aq = h
	ar = h
	as = h
	at = h
	au = h
f:
	bI = m.G1
	if bI == 2 {
		goto g
	}
	r = h
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	P = al
	ay = am
	c = an
	j = as
	k = at
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	az = ar
l:
	aA = P
	Q = ay
	v = ao
	R = ap
	w = aq
	l = az
	s = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto n
	}
	S = aA
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	x = S
	y = Q
	T = R
q:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(r == aD) != 0 {
		goto r
	}
	d = w
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	z = x
	V = y
	W = v
	X = T
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	e = W
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	aP = z
	aQ = V
	aR = X
y:
	aS = aP
	aT = aQ
	o = aR
	A = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto A
	}
	u = aS
	B = aT
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	C = B
D:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	p = A
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	a0 = u
	a1 = C
H:
	a2 = a0
	ab = a1
	q = p
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
	a5 = a2
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	ac = a5
	ad = ab
	D = o
M:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(r == 3) != 0 {
		goto N
	}
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	bd = ad
	be = e
	bf = D
	bg = d
	bh = q
Q:
	cv = m.G1
	if cv|N == 0 {
		goto c
	}
	ag = bd
	ah = be
	ai = bf
	aj = bg
	ak = bh
d:
	cw = m.G1
	if cw == 0 {
		goto R
	}
c:
	cx = m.G1
	if cx == 0 {
		goto S
	}
b:
	cB = m.G1
	if cB == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
e:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 56
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = bu
	i = bH
	N = bv
	O = bw
	al = bx
	am = by
	an = bz
	ao = bB
	ap = bA
	aq = bC
	ar = bD
	as = bE
	at = bF
	au = bG
	goto f
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = K
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = J
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 56
	m.StepsLeft = b
	return
g:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	r = bO
	goto h
i:
	bQ = m.G0
	n = bQ - 32
	m.G0 = n
	av = i + 8
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR + 36
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	ax = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ax
	P = aw
	ay = ax
	c = n
	j = av
	k = bS
	goto j
k:
	if k != 0 {
		az = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	goto b
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	S = base.B2i32(bV == 0)
	goto o
p:
	if S != 0 {
		bd = Q
		be = v
		bf = R
		bg = w
		bh = s
		goto Q
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	bX = base.B2i32(aB&16 == t)
	if aB&16 == t {
		goto V
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = bY
W:
	x = t
	y = aC + 44
	T = bX
	goto q
V:
	aC = t
	goto W
r:
	m.StepsLeft = b - 1
	b0 = Fn6783(m, y, 36)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		E = x
		F = y
		G = v
		H = T
		I = w
		J = s
		K = 0
		goto a
	}
	d = b0
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = b3 + 68
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	bn = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bn
	U = 16
	*(*int64)(unsafe.Add(a, uint32(d+U))) = bn
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aF
	aH = d + 32
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = b4 & 192
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b5 = base.B2i32(aJ&U == 0)
	if aJ&U == 0 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = b6
Y:
	z = aK + 44
	V = b5
	W = aG
	X = aI
	goto u
X:
	aK = x
	goto Y
v:
	m.StepsLeft = b - 1
	b8 = Fn6783(m, z, 36)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		E = z
		F = V
		G = W
		H = X
		I = d
		J = s
		K = aL
		goto a
	}
	e = b8
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = cb + 68
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + 1
	bo = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bo
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bo
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aN
	Y = e + 32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aO = cc & 192
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aO)
	aP = Y
	aQ = aO
	aR = k
	goto y
A:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	u = aU
	B = base.B2i32(aU == 0)
	goto B
C:
	if B != 0 {
		a2 = u
		ab = B
		q = A
		goto I
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cf&16 != 0 {
		goto Z
	}
	aV = 0
aa:
	C = aV + 44
	goto D
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = cg
	goto aa
E:
	m.StepsLeft = b - 1
	ci = Fn6783(m, C, 12)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		E = u
		F = C
		G = e
		H = o
		I = d
		J = A
		K = 2
		goto a
	}
	p = ci
	goto F
G:
	Z = u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = Z + 8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		Z = aX
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	aY = 4
	aa = Z + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(p+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	a0 = aa
	a1 = aZ
	goto H
J:
	a3 = base.B2i32(o == l)
	if a3 != 0 {
		a5 = a3
		goto K
	}
	a4 = o + 4
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	aS = a4
	aT = ab
	o = cm
	A = q
	goto z
L:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(a7+a8))) = d
	a9 = *(*int32)(unsafe.Add(a, uint32(l+a8)))
	*(*int32)(unsafe.Add(a, uint32(co+36))) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = cp
	ad = a9
	D = a6
	goto M
N:
	ba = 1
	m.StepsLeft = b - 1
	Fn6827(m, i, ac, c, ba, O)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == ba {
		E = ac
		F = ad
		G = e
		H = D
		I = d
		J = q
		K = 3
		goto a
	}
	goto O
P:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bb
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = base.B2i32(ae == 0)
	if ae == 0 {
		ag = ct
		ah = e
		ai = D
		aj = d
		ak = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = af + 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	ag = af
	ah = e
	ai = bc
	aj = d
	ak = q
	goto d
R:
	bi = l + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 0 {
		aA = bi
		Q = ag
		v = ah
		R = ai
		w = aj
		l = bj
		s = ak
		goto m
	}
	goto c
S:
	cy = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(cy+36))) = k
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bk == 0 {
		goto b
	}
	bl = L + 12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = bk
	cz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = bm
	goto b
T:
	m.G0 = c + 32
	goto U
}
func Fn7244(m *base.Module, l0 int32) int32 {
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
	fm = Fn9433(m, aq, as, ar)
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
	fS = Fn7668(m, z, 5, 25250757, 3377)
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
	gD = Fn4008(m, gB, gC)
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
	Fn11486(m, aH)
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
	Fn11490(m, ac+12)
	a = m.M
	b = m.StepsLeft
	ef = aI
	goto bm
bn:
	m.StepsLeft = b - 1
	gP = Fn5300(m, 3513, k, 3514, k)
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
	g7 = Fn7289(m, i, A, V, u, ad, aJ)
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
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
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
	b3 = 25226337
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
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	ca = 25300203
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
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ds, dt, du, dv, dw, i, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var bV, d, D, ae, af, aY, ag, o, bW, dG, dH, dI, dJ, dK, dL, dM int32
	var f, dN, dO, ah, e, dP, dQ, dR, bX, ai, aj, n, K, dS, bY, bZ int32
	var aZ, dT, dU, a0, b0, dV, a1, a2, E, ak, dW, b1, b2, dX, dY, L int32
	var dZ, b3, b4, b5, d0, d1, b6, b7, a3, al, a4, a5, a6, am, b8, an int32
	var ao, ap, b9, ca, cb, cc, c, aq, F, N, d2, G, d3, g, a7, p int32
	var d4, q, H, d5, cd, d6, h, d7, ce, O, cf, cg, ch, d8, ci, cj int32
	var a8, ar, a9, ba, bb, as, ck, at, au, cl, cm, av, d9, aw, ax, bc int32
	var bd, be, ay, ea, P, bf, Q, I, R, j, az, aA, bg, cn, co, cp int32
	var S, aB, aC, aD, aE, aF, eb, ec, cq, ed, aG, ee, ef, aH, aI, aJ int32
	var bh, aK, aL, aM, eg, bi, eh, ei, ej, bj, ek, cr, cs, ct, bk, bl int32
	var cu, cv, cw, cx, el, aN, k, cy, T, r, aO, aP, em, aQ, cz, aR int32
	var en, eo, bm, cA, bn, cB, cC, cD, cE, cF, cG, cH, cI, ep, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, eq, U, V, W, J, X, Y, Z int32
	var aa, ab, ac, er, cT, es, et, eu, ev, ew, bo, ex, ey, ez, ad, bp int32
	var cU, eA, eB, eC, eD, eE, eF, eG, bq, eH, eI, aS, cV, eJ, cW, cX int32
	var eK, eL, eM, eN, br, eO, cY, eP, eQ, cZ, c0, eR, eS, eT, eU, eV int32
	var eW, bs, eX, eY, eZ, e0, e1, bt, bu, bv, aT, bw, bx, by, bz, bA int32
	var bB, e2, c1, e3, e4, e5, e6, e7, c2, e8, e9, bC, c3, fa, fb, fc int32
	var fd, fe, ff, fg, c4, fh, fi, aU, fj, bD, bE, fk, c5, fl, fm, fn int32
	var fo, fp, fq, fr, fs, c6, ft, fu, fv, fw, fx, bF, bG, bH, bI, bJ int32
	var bK, bL, aV, bM, bN, fy, c7, fz, fA, fB, fC, fD, c8, fE, fF, bO int32
	var c9, fG, fH, fI, fJ, fK, fL, fM, da, fN, fO, aW, fP, bP, bQ, fQ int32
	var db, fR, fS, fT, fU, fV, fW, fX, fY, dc, fZ, f0, f1, f2, f3, dd int32
	var bR, de, df, dg, dh, di, dj, dk, dl, f4, dm, f5, f6, f7, f8, f9 int32
	var dn, ga, gb, bS, do, gc, gd, ge, gf, gg, gh, gi, dp, gj, gk, aX int32
	var gl, bT, bU, gm, dq, gn, gp, gq, gr, gs, gt, gu, gv, dr, gw, gx int32
	var gy, gz, gA, s, t, u, v, w, x, y, z, A, B, gB, gC, gD int32
	var gE, gF, gG, l, gH, gI, gJ int32
	C = 0
	ds = m.G1
	if ds == 2 {
		goto j
	}
	bV = l0
	d = l1
	D = l2
	ae = l3
	af = C
	aY = C
	ag = C
	o = C
	bW = C
k:
	dG = m.G1
	if dG == 2 {
		goto l
	}
	f = C
m:
	dN = m.G1
	if dN == 0 {
		goto n
	}
	ah = bV
	e = bW
o:
	dP = m.G1
	if dP == 0 {
		goto p
	}
	ai = ah
	aj = D
	n = ae
	K = aY
q:
	dS = m.G1
	if dS == 0 {
		goto r
	}
	a1 = ai
	a2 = aj
	E = af
	ak = ag
s:
	dW = m.G1
	b1 = 0
	if base.B2i32(dW == b1)|base.B2i32(f == b1) != 0 {
		goto t
	}
	L = K
u:
	dZ = m.G1
	if dZ == 0 {
		goto v
	}
	cc = a1
	c = a2
	aq = E
	F = L
	N = ak
w:
	d2 = m.G1
	if d2 != 0 {
		goto x
	}
	G = base.B2i32(n&1 == 0)
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	S = G
	aB = n
	aC = aq
	aD = F
	aE = N
	aF = o
A:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aG = c
C:
	ee = m.G1
	if ee == 0 {
		goto D
	}
	aH = S
	aI = aG
	aJ = aB
	bh = aC
	aK = aD
	aL = aE
	aM = aF
e:
	eg = m.G1
	if eg != 0 {
		goto E
	}
	bi = 0
F:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bj = aI
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	cr = aJ
	cs = aK
J:
	ct = aH
	bk = bj
	bl = cr
	cu = bi
	cv = cs
	cw = aL
	cx = aM
K:
	el = m.G1
	if el == 0 {
		goto L
	}
M:
	aN = ct
	k = bk
	cy = bl
	T = cu
	r = cv
	aO = cw
	aP = cx
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	cC = aN
	cD = k
	cE = cy
	cF = T
	cG = r
	cH = aO
	cI = aP
P:
	ep = m.G1
	if ep == 0 {
		goto Q
	}
R:
	cJ = cC
	cK = d
	cL = cD
	cM = cE
	cN = cF
	cO = cG
	cP = cH
	cQ = cI
	cR = f
	cS = e
S:
	eq = m.G1
	if eq == 0 {
		goto T
	}
	U = cJ
	V = cK
	W = cL
	J = cM
	X = cN
	Y = cO
	Z = cP
	aa = cQ
	ab = cR
	ac = cS
b:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(ab == 3) != 0 {
		goto U
	}
V:
	e1 = m.G1
	if e1 == 0 {
		goto W
	}
	bt = U
	bu = V
	bv = W
	aT = J
	bw = X
	bx = Y
	by = Z
	bz = aa
	bA = ab
	bB = ac
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(bA == 4) != 0 {
		goto Y
	}
Z:
	fx = m.G1
	if fx == 0 {
		goto aa
	}
	bF = bt
	bG = bu
	bH = bv
	bI = aT
	bJ = bw
	bK = bx
	bL = by
	aV = bz
	bM = bA
	bN = bB
ab:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(bM == 5) != 0 {
		goto ac
	}
ad:
	f3 = m.G1
	if f3 == 0 {
		goto ae
	}
	dd = bF
	bR = bG
	de = bH
	df = bI
	dg = bJ
	dh = bK
	di = bL
	dj = aV
	dk = bM
	dl = bN
af:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(dk == 6) != 0 {
		goto ag
	}
ah:
	gA = m.G1
	if gA == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 36
	dw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	dy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = dx
	d = dF
	D = dy
	ae = dz
	af = dA
	aY = dB
	ag = dC
	o = dD
	bW = dE
	goto k
a:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = B
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 36
	m.StepsLeft = b
	return 0
l:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	f = dM
	goto m
n:
	dO = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ah = base.B2i32(ae == 0)
	e = dO
	goto o
p:
	if ah != 0 {
		cC = ah
		cD = D
		cE = ae
		cF = af
		cG = aY
		cH = ag
		cI = o
		goto P
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = base.B2i32(bX&1 == 0)
	aj = bX
	n = dQ
	K = dR
	goto q
r:
	if ai != 0 {
		cc = ai
		c = aj
		aq = af
		F = K
		N = ag
		goto w
	}
	bY = aj >> 1
	bZ = 32
	aZ = *(*int32)(unsafe.Add(a, uint32(K+bZ)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if dT&bZ != 0 {
		goto aj
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	a0 = dU
ak:
	b0 = bY<<2 + a0
	dV = *(*int32)(unsafe.Add(a, uint32(b0)))
	a1 = b0
	a2 = a0
	E = dV
	ak = bY
	goto s
aj:
	a0 = aZ + 12
	goto ak
t:
	b2 = 1
	m.StepsLeft = b - 1
	dX = Fn5660(m, b2, 16)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == b2 {
		s = a1
		t = d
		u = a2
		v = n
		w = E
		x = K
		y = ak
		z = o
		A = e
		B = 0
		goto a
	}
	L = dX
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(L))) = 8589934594
	b3 = 0
	if n&1 == b3 {
		ap = b3
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if b4 < 4 {
		ap = 1
		goto f
	}
	b5 = E + 16
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if d0&32 != 0 {
		goto al
	}
	b6 = b5
am:
	b7 = b6 + b4 - 3
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if al == 0 {
		an = a3
		ao = al
		goto c
	}
	if a3 != al {
		an = a3
		ao = al
		goto c
	}
	a4 = b7 + 1
	a5 = 25300203
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if am == 0 {
		an = a6
		ao = am
		goto c
	}
	b8 = 1
	if a6 == am {
		a4 = a4 + b8
		a5 = a5 + b8
		goto an
	}
	an = a6
	ao = am
c:
	ap = base.B2i32(ao-an != 0)
f:
	b9 = 2
	ca = L + 8
	*(*int32)(unsafe.Add(a, uint32(ap<<(uint(b9)%32)+ca))) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(ca+(ap^cb)<<(uint(b9)%32)))) = e >> (uint(cb) % 32)
	m.StepsLeft = b
	return 0
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = d1
	goto am
x:
	G = cc
	goto y
z:
	if G != 0 {
		aw = G
		ax = n
		bc = aq
		bd = F
		be = N
		ay = o
		goto g
	}
	if c == 0 {
		aH = G
		aI = c
		aJ = n
		bh = aq
		aK = F
		aL = N
		aM = o
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		aw = G
		ax = n
		bc = g
		bd = F
		be = N
		ay = o
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F+32)))
	p = a7 + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	q = 0
	H = c + 8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d4&8192 != 0 {
		goto ap
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	cd = d5
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(cd+d6<<2)))
	d7 = base.B2i32(h == 0)
	if h == 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = d7
		ab = f
		ac = e
		goto b
	}
	ce = h & 3
	if ce != 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = ce
		ab = f
		ac = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O&31 != 5 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = O
		ab = f
		ac = e
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cf < 4 {
		P = p
		bf = h
		Q = g
		I = q
		R = O
		goto h
	}
	cg = h + 16
	ch = base.B2i32(O&8192 == 0)
	if O&8192 == 0 {
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = d8
as:
	cj = ci + cf - 3
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ar == 0 {
		at = a8
		au = ar
		goto d
	}
	if a8 != ar {
		at = a8
		au = ar
		goto d
	}
	a9 = cj + 1
	ba = 25300203
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if as == 0 {
		at = bb
		au = as
		goto d
	}
	ck = 1
	if bb == as {
		a9 = a9 + ck
		ba = ba + ck
		goto at
	}
	at = bb
	au = as
d:
	cl = au - at
	if cl != 0 {
		P = p
		bf = cl
		Q = g
		I = q
		R = ch
		goto h
	}
	cm = H + 4
	av = q + 1
	d9 = base.B2i32(g != av)
	if g != av {
		q = av
		H = cm
		goto ao
	}
	aw = p
	ax = d9
	bc = g
	bd = av
	be = cm
	ay = ch
g:
	if c == 0 {
		aH = aw
		aI = c
		aJ = ax
		bh = bc
		aK = bd
		aL = be
		aM = ay
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aw
	bf = ax
	Q = ea
	I = -1
	R = ay
h:
	j = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(Q) < uint32(j) {
		aN = P
		k = c
		cy = bf
		T = Q
		r = I
		aO = j
		aP = R
		goto N
	}
	if j == 0 {
		goto au
	}
	az = j << 1
	if 1073741824 <= uint32(az) {
		bt = P
		bu = d
		bv = c
		aT = az
		bw = Q
		bx = I
		by = j
		bz = R
		bA = f
		bB = e
		goto X
	}
	aA = j << 3
	bg = aA + 8
	if uint32(bg) < uint32(aA) {
		bF = P
		bG = d
		bH = c
		bI = az
		bJ = bg
		bK = I
		bL = j
		aV = aA
		bM = f
		bN = e
		goto ab
	}
	cn = az
	co = bg
	cp = aA
av:
	S = j<<2 + 8
	aB = cn
	aC = co
	aD = I
	aE = j
	aF = cp
	goto A
ap:
	cd = p
	goto aq
ar:
	ci = cg
	goto as
au:
	cn = 1
	co = 12
	cp = R
	goto av
B:
	m.StepsLeft = b - 1
	ec = Fn5841(m, c, aC, S)
	a = m.M
	b = m.StepsLeft
	cq = 1
	ed = m.G1
	if ed == cq {
		s = S
		t = d
		u = c
		v = aB
		w = aC
		x = aD
		y = aE
		z = aF
		A = e
		B = cq
		goto a
	}
	aG = ec
	goto C
D:
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	ct = S
	bk = aG
	bl = aB
	cu = ef
	cv = aD
	cw = aE
	cx = aF
	goto K
E:
	bi = bh
	goto F
G:
	m.StepsLeft = b - 1
	ei = Fn5841(m, 0, 12, 8)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		s = aH
		t = d
		u = aI
		v = aJ
		w = bi
		x = aK
		y = aL
		z = aM
		A = e
		B = 2
		goto a
	}
	bj = ei
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	cr = 1
	cs = -1
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(bk+4))) = bl
	goto M
O:
	aQ = k + 8
	cz = 1
	aR = e >> (uint(cz) % 32)
	*(*int32)(unsafe.Add(a, uint32(aQ+T<<2))) = aR
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = en + cz
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if r < 0 {
		cJ = aN
		cK = d
		cL = k
		cM = aQ
		cN = T
		cO = r
		cP = aO
		cQ = aP
		cR = f
		cS = aR
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = eo + (r ^ -1)
	if 1073741824 <= uint32(bm) {
		dd = aN
		bR = bm
		de = k
		df = aQ
		dg = T
		dh = r
		di = aO
		dj = aP
		dk = f
		dl = aR
		goto af
	}
	cA = 2
	bn = aQ + r<<(uint(cA)%32)
	cB = bm << (uint(cA) % 32)
	if cB != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(bn))) = aR
	m.StepsLeft = b
	return 0
aw:
	base.MemoryCopy(m, bn+4, bn, cB)
	goto ax
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto R
T:
	m.StepsLeft = b
	return 0
U:
	cT = 0
	es = m.G1
	if es == 2 {
		goto ay
	}
	ad = J
	bp = 5
	cU = cT
az:
	eA = m.G1
	if eA == 2 {
		goto aA
	}
	bq = cT
aB:
	eH = m.G1
	eI = m.G1
	if eI != 0 {
		goto aC
	}
	aS = base.B2i32(ad != 10)
aD:
	if aS != 0 {
		goto aE
	}
	cV = 1
aF:
	if cV != 0 {
		goto aG
	}
aH:
	eM = m.G1
	if eM == 0 {
		goto aI
	}
	br = aS
aJ:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(bq == 1) != 0 {
		goto aK
	}
aL:
	eQ = m.G1
	if eQ == 0 {
		goto aM
	}
aN:
	e0 = m.G1
	if e0 == 1 {
		s = U
		t = V
		u = W
		v = J
		w = X
		x = Y
		y = Z
		z = aa
		A = ac
		B = 3
		goto a
	}
	goto V
ay:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bo)))
	ey = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ad = ex
	bp = ey
	cU = ez
	goto az
i:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = c0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cZ
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	goto aN
aA:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bq = eG
	goto aB
aC:
	aS = cU
	goto aD
aE:
	cV = eH
	goto aF
aG:
	eJ = m.G1
	cW = 0
	if base.B2i32(eJ == cW)|base.B2i32(bq == cW) != 0 {
		goto aO
	}
aP:
	eL = m.G1
	if eL == 0 {
		goto aQ
	}
	goto aH
aO:
	cX = 0
	m.StepsLeft = b - 1
	Fn5112(m, 25280999, cX)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cZ = aS
		c0 = cX
		goto i
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	eN = Fn5126(m, ad)
	a = m.M
	b = m.StepsLeft
	br = eN
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5125(m, ad, br, bp)
	a = m.M
	b = m.StepsLeft
	cY = 1
	eP = m.G1
	if eP == cY {
		cZ = br
		c0 = cY
		goto i
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c1 = 0
	e3 = m.G1
	if e3 == 2 {
		goto aR
	}
	bC = aT
	c3 = c1
aS:
	fa = m.G1
	if fa == 2 {
		goto aT
	}
	c4 = c1
aU:
	fh = m.G1
	if fh == 0 {
		goto aV
	}
	bD = bC
	bE = c3
aW:
	fk = m.G1
	c5 = 0
	if base.B2i32(fk == c5)|base.B2i32(c4 == c5) != 0 {
		goto aX
	}
aY:
	fm = m.G1
	if fm == 0 {
		goto aZ
	}
a0:
	fw = m.G1
	if fw == 1 {
		s = bt
		t = bu
		u = bv
		v = aT
		w = bw
		x = bx
		y = by
		z = bz
		A = bB
		B = 4
		goto a
	}
	goto Z
aR:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	e9 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	bC = e8
	c3 = e9
	goto aS
a1:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bD
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bE
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	goto a0
aT:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	c4 = fg
	goto aU
aV:
	fi = m.G0
	aU = fi - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 4
	fj = *(*int32)(unsafe.Add(a, _consts[19]))
	bD = fj
	bE = aU
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5082(m, bD, 25350416, bE)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	c7 = 0
	fz = m.G1
	if fz == 2 {
		goto a2
	}
	bO = aV
	c9 = c7
a3:
	fG = m.G1
	if fG == 2 {
		goto a4
	}
	da = c7
a5:
	fN = m.G1
	if fN == 0 {
		goto a6
	}
	bP = bO
	bQ = c9
a7:
	fQ = m.G1
	db = 0
	if base.B2i32(fQ == db)|base.B2i32(da == db) != 0 {
		goto a8
	}
a9:
	fS = m.G1
	if fS == 0 {
		goto ba
	}
bb:
	f2 = m.G1
	if f2 == 1 {
		s = bF
		t = bG
		u = bH
		v = bI
		w = bJ
		x = bK
		y = bL
		z = aV
		A = bN
		B = 5
		goto a
	}
	goto ad
a2:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(c8)))
	fF = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bO = fE
	c9 = fF
	goto a3
bc:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bP
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bQ
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	goto bb
a4:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	da = fM
	goto a5
a6:
	fO = m.G0
	aW = fO - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 8
	fP = *(*int32)(unsafe.Add(a, _consts[19]))
	bP = fP
	bQ = aW
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5082(m, bP, 25350372, bQ)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dm = 0
	f5 = m.G1
	if f5 == 2 {
		goto bd
	}
	bS = 4
	do = dm
be:
	gc = m.G1
	if gc == 2 {
		goto bf
	}
	dp = dm
bg:
	gj = m.G1
	if gj == 0 {
		goto bh
	}
	bT = bS
	bU = do
bi:
	gm = m.G1
	dq = 0
	if base.B2i32(gm == dq)|base.B2i32(dp == dq) != 0 {
		goto bj
	}
bk:
	gp = m.G1
	if gp == 0 {
		goto bl
	}
bm:
	gz = m.G1
	if gz == 1 {
		s = dd
		t = bR
		u = de
		v = df
		w = dg
		x = dh
		y = di
		z = dj
		A = dl
		B = 6
		goto a
	}
	goto ah
bd:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(dn)))
	gb = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bS = ga
	do = gb
	goto be
bn:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = 0
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bT
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = bU
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 8
	goto bm
bf:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	dp = gi
	goto bg
bh:
	gk = m.G0
	aX = gk - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX))) = bS
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bR
	gl = *(*int32)(unsafe.Add(a, _consts[19]))
	bT = gl
	bU = aX
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5082(m, bT, 25350416, bU)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cG = Fn9662(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 25356614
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
	aq = 25379554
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
	c3 = Fn9407(m, ap, aq, E)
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
	au = 25285005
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
	dC = Fn9407(m, at, au, F)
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
	dQ = Fn9568(m, c, 25404641, bu)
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
	dT = Fn9662(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 25351517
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
	aB = 25399245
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
	eg = Fn9407(m, aA, aB, G)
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
	H = 27762376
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
	eK = *(*int32)(unsafe.Add(a, _consts[19]))
	Y = eK
	goto bn
bo:
	bE = 0
	m.StepsLeft = b - 1
	Fn5082(m, Y, 25235351, bE)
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
	eP = Fn12727(m, H)
	a = m.M
	b = m.StepsLeft
	aJ = eP
	goto bt
bu:
	m.StepsLeft = b - 1
	eR = Fn9568(m, Z, H, aJ)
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
	Fn7423(m, c, l, w, aa)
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
	fb = Fn9526(m, l, ab)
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
	fh = Fn9662(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 25351517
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
	aN = 25399245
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
	fE = Fn9407(m, aM, aN, K)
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
	L = 27762376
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
	f8 = *(*int32)(unsafe.Add(a, _consts[19]))
	af = f8
	goto bM
bN:
	bY = 0
	m.StepsLeft = b - 1
	Fn5082(m, af, 25235351, bY)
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
	gd = Fn12727(m, L)
	a = m.M
	b = m.StepsLeft
	aV = gd
	goto bS
bT:
	m.StepsLeft = b - 1
	gf = Fn9568(m, ag, L, aV)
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
	Fn7423(m, c, l, w, ah)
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
	gA = Fn9526(m, l, ai)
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
	gF = Fn9662(m, c, l)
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
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25351535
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
	aY = 25399245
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
	g2 = Fn9407(m, aX, aY, ak)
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
	O = 25384940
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
	hw = *(*int32)(unsafe.Add(a, _consts[19]))
	am = hw
	goto cd
ce:
	ce = 0
	m.StepsLeft = b - 1
	Fn5082(m, am, 25235351, ce)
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
	hB = Fn12727(m, O)
	a = m.M
	b = m.StepsLeft
	a6 = hB
	goto cj
ck:
	m.StepsLeft = b - 1
	hD = Fn9568(m, a5, O, a6)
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
	Fn7423(m, c, l, w, an)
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
	hX = Fn9526(m, l, a8)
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
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dZ = Fn7580(m, Y, Z, I, c, ab)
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
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	bU = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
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
	eu = Fn10883(m, ah, B, 140, ai)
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
	if ez != 3713 {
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
	eB = Fn10884(m, B, 140, a9, L)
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
	eU = *(*int32)(unsafe.Add(a, _consts[60]))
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
	fd = Fn10875(m, Q, be, ci)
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
	fw = *(*int32)(unsafe.Add(a, _consts[60]))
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
	fP = Fn10875(m, S, bi, cs)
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
	gr = Fn10899(m, aw, bl, bm, bn, 10, cw)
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
	cC = *(*int32)(unsafe.Add(a, _consts[16]))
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
	he = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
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
	g9 = Fn5645(m, aF, aC, aD, cH, aE, bt)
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
	Fn5646(m, u)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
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
	hV = Fn5645(m, aO, aL, aM, c6, aN, bz)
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
	Fn5646(m, v)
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
	Fn10610(m, aS)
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
	in = *(*int32)(unsafe.Add(a, _consts[20]))
	aT = in
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5082(m, aT, 25298525, 0)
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
	is = *(*int32)(unsafe.Add(a, _consts[19]))
	aW = is
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5082(m, aW, 25342475, 0)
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
	iT = Fn7642(m, p)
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
	iX = Fn7625(m, bM)
	a = m.M
	b = m.StepsLeft
	dy = iX
	goto cD
cE:
	iZ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	i0 = Fn7625(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	bO = iZ
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5082(m, bO, 25386408, X)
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
func Fn7627(m *base.Module, l0 int32, l1 int32) {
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
	cU = Fn10726(m, e)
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
	bx = *(*int32)(unsafe.Add(a, _consts[66]))
	by = 524287
	bz = 20
	Z = w&by*bz + bx
	aO = bx + g&by*bz
	goto an
ao:
	m.StepsLeft = b - 1
	dk = Fn9358(m, aO, Z)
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
	dn = *(*int32)(unsafe.Add(a, _consts[66]))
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
	dV = *(*int32)(unsafe.Add(a, _consts[66]))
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
	dZ = Fn6232(m, x, 67108864, aT, aU)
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
	Fn10703(m, y, 4980, ad, aV)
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
	Fn11486(m, ak)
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
	eE = Fn10679(m, z)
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
	Fn10689(m, z, ai, al)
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
	Fn11490(m, O+12)
	a = m.M
	b = m.StepsLeft
	goto i
bg:
	m.StepsLeft = b - 1
	eL = Fn10679(m, z)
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
	Fn10689(m, z, ai, aZ)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[66]))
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
	fs = *(*int32)(unsafe.Add(a, _consts[66]))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+an&524287*20+17))))
	m.StepsLeft = b - 1
	cf = Fn11143(m)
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
	fv = Fn5644(m, a5, a1, a4, ao, ci, a7)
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
	Fn11486(m, au)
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
	f8 = Fn10679(m, B)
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
	Fn10689(m, B, as, av)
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
	Fn11490(m, U+12)
	a = m.M
	b = m.StepsLeft
	goto j
b7:
	m.StepsLeft = b - 1
	gf = Fn10679(m, B)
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
	Fn10689(m, B, as, bb)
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
	Fn9359(m, c, ay, d, A, h)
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
	Fn9359(m, c, bg, d, A, h)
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
func Fn8073(m *base.Module, l0 int32, l1 int32) int32 {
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
	dP = Fn7410(m, f)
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
	Fn5112(m, 25297437, h)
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
	em = Fn7410(m, f)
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
	Fn5112(m, 25297437, i)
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
	aL = 25208646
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
	Fn5110(m, aL, J)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5113(m)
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
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aD = Fn12741(m, 12)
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
	p = Fn12741(m, 12)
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
	bI = Fn12740(m, aE)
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
	dW = Fn9072(m, i, G, e, aj, ca)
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
	d5 = Fn9072(m, i, G, s, t, a2)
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
	cy = Fn12740(m, ar)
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
	ep = Fn9072(m, i, G, aA, aB, c9)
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
func Fn9113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d7, d8, d9, ea, eb, h, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ac, cf, cg, ch, aY, ci, cj, aZ, ck, a0, a1, a2 int32
	var a3, ep, eq, er, es, et, eu, ev, q, ew, ex, cl, ad, n, ey, ez int32
	var eA, P, a4, eB, eC, cm, a5, ae, a6, a7, Q, a8, eD, cn, co, af int32
	var R, a9, f, S, d, T, ag, U, V, eE, eF, ah, eG, cp, ba, eH int32
	var eI, eJ, eK, eL, bb, eM, eN, eO, ai, cq, cr, eP, eQ, eR, eS, eT int32
	var eU, eV, cs, eW, ct, aj, H, eX, cu, bc, bd, be, eY, cv, eZ, e0 int32
	var ak, e1, e2, cw, cx, cy, e3, cz, e4, cA, e5, e6, e7, e8, e9, fa int32
	var bf, fb, fc, fd, cB, fe, c, ff, cC, fg, cD, bg, al, cE, fh, bh int32
	var cF, cG, cH, cI, cJ, j, k, r, cK, o, s, cL, cM, fi, cN, am int32
	var p, l, fj, fk, fl, I, fm, cO, W, J, K, fn, cP, fo, fp, fq int32
	var fr, fs, bi, ft, fu, fv, an, bj, cQ, fw, fx, fy, fz, fA, fB, fC int32
	var cR, fD, fE, bk, fF, cS, cT, fG, fH, cU, fI, fJ, fK, fL, fM, fN int32
	var fO, bl, fP, fQ, fR, cV, cW, fS, L, fT, cX, cY, fU, cZ, G, fV int32
	var c0, fW, c1, fX, fY, fZ, f0, f1, bm, f2, f3, f4, bn, X, bo, f5 int32
	var f6, f7, f8, f9, ga, gb, bp, gc, gd, ao, ge, c2, c3, gf, gg, ap int32
	var gh, gi, bq, gj, gk, c4, gl, c5, gm, c6, c7, c8, gn, gp, gq, gr int32
	var gs, gt, br, gu, gv, gw, c9, gx, bs, gy, aq, gz, ar, gA, gB, gC int32
	var da, db, dc, gD, gE, gF, as, Y, gG, dd, gH, gI, gJ, gK, gL, bt int32
	var gM, gN, gO, at, bu, bv, gP, gQ, gR, gS, gT, gU, gV, gW, de, df int32
	var gX, gY, dg, gZ, g0, g1, g2, g3, g4, g5, bw, g6, g7, g8, dh, g9 int32
	var au, ha, hb, hc, hd, he, hf, hg, hh, bx, hi, hj, hk, hl, hm, hn int32
	var ho, hp, di, hq, hr, hs, ht, hu, hv, hw, dj, hx, hy, hz, hA, hB int32
	var hC, hD, by, bz, bA, av, bB, hE, dk, aw, Z, ax, bC, ay, hF, bD int32
	var dl, aa, bE, bF, hG, hH, az, hI, aA, hJ, hK, hL, hM, hN, aB, hO int32
	var hP, hQ, hR, aC, bG, bH, bI, hS, hT, hU, hV, hW, hX, hY, bJ, hZ int32
	var h0, aD, h1, dm, dn, h2, h3, ab, h4, h5, h6, h7, bK, bL, bM, h8 int32
	var h9, do, ia, dp, ib, dq, dr, ds, dt, du, ic, id, ie, ig, ih, ii int32
	var aE, ij, ik, il, dv, im, bN, in, bO, dw, bP, N, aF, io, ip, iq int32
	var aG, bQ, dx, ir, dy, dz, is, aH, aI, bR, it, iu, iv, iw, ix, iy int32
	var dA, iz, iA, aJ, bS, iB, iC, iD, iE, iF, iG, iH, bT, iI, dB, iJ int32
	var iK, aK, iL, iM, dC, iN, dD, iO, dE, dF, iP, iQ, iR, iS, iT, iU int32
	var dG, iV, iW, iX, dH, iY, bU, iZ, dI, dJ, dK, dL, i0, dM, aL, aM int32
	var aN, aO, O, aP, aQ, aR, aS, aT, aU, i1, dN, dO, i2, bV, bW, dP int32
	var bX, i3, bY, i4, i5, i6, i7, i8, bZ, i9, ja, jb, e, dQ, dR, jc int32
	var jd, je, jf, jg, jh, ji, aV, jj, dS, b0, t, jk, dT, dU, jl, b1 int32
	var b2, dV, dW, b3, b4, jm, dX, jn, jo, dY, dZ, jp, d0, d1, aW, jq int32
	var jr, b5, js, b6, jt, ju, d2, d3, d4, d5, jv, aX, b7, b8, jw, jx int32
	var jy, b9, ca, cb, cc, jz, jA, jB, jC, jD, jE, cd, jF, jG, jH, jI int32
	var jJ, d6, ce, jK, u, v, w, x, y, z, A, B, C, D, E, F int32
	var jL, jM, jN, jO, jP, jQ, i, jR, jS, jT int32
	g = 0
	d7 = m.G1
	if d7 == 2 {
		goto u
	}
	ac = l0
	cf = g
	cg = g
	ch = g
	aY = g
	ci = g
	cj = g
	aZ = g
	ck = g
	a0 = g
	a1 = g
	a2 = g
	a3 = g
v:
	ep = m.G1
	if ep == 2 {
		goto w
	}
	q = g
x:
	ew = m.G1
	if ew == 0 {
		goto y
	}
	ad = cf
	n = ch
z:
	ey = m.G1
	if ey == 0 {
		goto A
	}
	ae = ac
	a6 = cg
	a7 = ci
	Q = cj
	a8 = ck
B:
	eD = m.G1
	if ae != 0 {
		goto C
	}
	cn = 1
D:
	if cn == 0 {
		aL = ae
		aM = ad
		aN = a6
		aO = aY
		O = a7
		aP = aZ
		aQ = a8
		aR = a0
		aS = a1
		aT = a2
		aU = a3
		goto b
	}
	co = ae
	af = ad
	R = a6
	a9 = aY
	f = a7
	S = aZ
	d = a8
	T = a0
	ag = a1
	U = a2
	V = a3
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto F
	}
	ah = co
G:
	eG = m.G1
	cp = 0
	if base.B2i32(eG == cp)|base.B2i32(q == cp) != 0 {
		goto H
	}
	c = a9
I:
	ff = m.G1
	if ff == 0 {
		goto J
	}
	cG = ah
	cH = af
	cI = R
	cJ = S
	j = ag
	k = U
K:
	r = cG
	cK = cH
	o = cI
	s = cJ
	cL = T
	cM = V
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = m.G1
	if fi == 0 {
		goto M
	}
	am = cK
	p = cL
	l = cM
N:
	fj = m.G1
	if fj == 0 {
		goto O
	}
	W = am
	J = s
	K = p
P:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 1) != 0 {
		goto Q
	}
	L = r
R:
	fT = m.G1
	if fT == 0 {
		goto S
	}
	G = o
T:
	fV = m.G1
	if G != 0 {
		goto U
	}
	c0 = 1
V:
	if c0 != 0 {
		goto W
	}
	aq = L
X:
	gz = m.G1
	if gz != 0 {
		goto Y
	}
	ar = G - c
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(q == 3) != 0 {
		goto aa
	}
	da = aq
ab:
	db = da
	dc = ar
ac:
	gD = m.G1
	if gD == 0 {
		goto ad
	}
	as = db
	Y = dc
ae:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(q == 4) != 0 {
		goto af
	}
	au = as
ag:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(q == 5) != 0 {
		goto ah
	}
ai:
	hD = m.G1
	if hD == 0 {
		goto aj
	}
	by = au
	bz = Y
	bA = G
	av = J
	bB = K
e:
	hE = m.G1
	if hE != 0 {
		goto ak
	}
	dk = av
al:
	aw = by
	Z = dk
	ax = bA
	bC = av
	ay = bB
f:
	hF = m.G1
	if hF == 0 {
		goto am
	}
	bD = aw
	dl = Z
	aa = ax
	bE = bC
	bF = ay
an:
	hG = m.G1
	if hG == 0 {
		goto ao
	}
	az = dl
ap:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(q == 6) != 0 {
		goto aq
	}
	bN = az
ar:
	in = m.G1
	if in == 0 {
		goto as
	}
at:
	bO = bD
	dw = bN
	bP = aa
	N = bE
	aF = bF
au:
	io = m.G1
	if io == 0 {
		goto av
	}
	aH = bO
	aI = dw
	bR = bP
aw:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(q == 7) != 0 {
		goto ax
	}
	bU = aH
ay:
	iZ = m.G1
	if iZ == 0 {
		goto az
	}
	dJ = bR
	dK = f
	dL = d
aA:
	i0 = m.G1
	if i0 != 0 {
		goto aB
	}
	dM = 0
aC:
	aL = bU
	aM = aI
	aN = dJ
	aO = c
	O = dM
	aP = N
	aQ = dL
	aR = aF
	aS = j
	aT = k
	aU = l
b:
	i1 = m.G1
	if i1 == 0 {
		goto aD
	}
	bW = aL
	dP = aN
aE:
	bX = dP
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(q == 8) != 0 {
		goto aG
	}
aH:
	jJ = m.G1
	if jJ == 0 {
		goto aI
	}
aJ:
	ce = bW
g:
	jK = m.G1
	if jK == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 52
	eb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(h)+40))
	el = *(*int32)(unsafe.Add(a, uint32(h)+44))
	em = *(*int32)(unsafe.Add(a, uint32(h)+48))
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = ec
	cf = en
	cg = eo
	ch = ed
	aY = ef
	ci = ee
	cj = eg
	aZ = eh
	ck = ei
	a0 = ej
	a1 = ek
	a2 = el
	a3 = em
	goto v
a:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = F
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = E
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 52
	m.StepsLeft = b
	return 0
w:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	q = ev
	goto x
y:
	ex = m.G0
	cl = ex - 16
	m.G0 = cl
	ad = base.B2i32(ac <= 0)
	n = cl
	goto z
A:
	if ad != 0 {
		ce = ac
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, _consts[67]))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+20)))
	P = *(*int32)(unsafe.Add(a, uint32(eA+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a4&8192 != 0 {
		goto aL
	}
	eB = *(*int32)(unsafe.Add(a, uint32(P+20)))
	eC = *(*int32)(unsafe.Add(a, uint32(P+12)))
	cm = eB
	a5 = eC
aM:
	ae = base.B2i32(a5 <= 0)
	a6 = a4
	a7 = a5
	Q = P
	a8 = cm
	goto B
aL:
	cm = P + 12
	a5 = int32(uint32(a4)>>15) & 127
	goto aM
C:
	cn = eD
	goto D
F:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eF
	ah = n + 12
	goto G
H:
	ba = 0
	eH = m.G1
	if eH == 2 {
		goto aN
	}
	ai = ah
	cq = ba
	cr = ba
aO:
	eP = m.G1
	if eP == 2 {
		goto aP
	}
	cs = ba
aQ:
	eW = m.G1
	if eW == 0 {
		goto aR
	}
	aj = cq
	H = cr
aS:
	eX = m.G1
	if eX == 0 {
		goto aT
	}
	be = aj
aU:
	eY = m.G1
	cv = 0
	if base.B2i32(eY == cv)|base.B2i32(cs == cv) != 0 {
		goto aV
	}
	ak = H
aW:
	e1 = m.G1
	if e1 == 0 {
		goto aX
	}
	cw = be
aY:
	cx = cw
	cy = ak
aZ:
	e3 = m.G1
	if e3 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		u = ah
		v = af
		w = R
		x = a9
		y = f
		z = S
		A = d
		B = T
		C = ag
		D = U
		E = V
		F = 0
		goto a
	}
	c = cB
	goto I
aN:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	eN = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ai = eM
	cq = eO
	cr = eN
	goto aO
a1:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	cB = 0
	goto h
aP:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cs = eV
	goto aQ
aR:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = base.B2i32(ct == 0)
	H = ct
	goto aS
aT:
	if aj != 0 {
		bd = aj
		goto i
	}
	cu = H & 3
	if cu != 0 {
		bd = cu
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if bc&31 == 5 {
		cx = bc
		cy = H
		goto aZ
	}
	bd = bc
i:
	be = bd
	goto aU
aV:
	m.StepsLeft = b - 1
	eZ = Fn7668(m, H, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto a1
	}
	ak = eZ
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cw = e2
	goto aY
a0:
	cz = cy + 16
	if cx&8192 != 0 {
		goto a2
	}
	cA = cz
a3:
	cB = cA
	goto h
a2:
	e4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = e4
	goto a3
J:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fg = base.B2i32(cC != 45)
	if cC != 45 {
		aL = fg
		aM = af
		aN = R
		aO = c
		O = f
		aP = S
		aQ = d
		aR = T
		aS = ag
		aT = U
		aU = V
		goto b
	}
	cD = 1
	bg = f - cD
	al = c + cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fh = base.B2i32(cE != 45)
	if cE != 45 {
		cF = fh
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if bh != 0 {
		cF = bh
		goto j
	}
	aL = al
	aM = bh
	aN = R
	aO = c
	O = bg
	aP = S
	aQ = d
	aR = T
	aS = bg
	aT = U
	aU = V
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 6
	cG = al
	cH = cF
	cI = al
	cJ = 0
	j = bg
	k = d + 4
	goto K
M:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	am = 1
	p = cN
	l = cN - 45
	goto N
O:
	switch l {
	case 0:
		aw = r
		Z = am
		ax = o
		bC = s
		ay = p
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto a4
	case 16:
		bD = r
		dl = am
		aa = o
		bE = s
		bF = p
		goto an
	default:
	}
	fk = base.B2i32(p == 95)
	if p == 95 {
		by = r
		bz = fk
		bA = o
		av = s
		bB = p
		goto e
	}
	fl = base.B2i32(p == 0)
	if p == 0 {
		bO = r
		dw = fl
		bP = o
		N = s
		aF = p
		goto au
	}
a4:
	I = base.I32_extend8_s(p)
	fm = base.B2i32(4294967269 < uint32(I&-33-91))
	if 4294967269 < uint32(I&-33-91) {
		by = r
		bz = fm
		bA = o
		av = s
		bB = I
		goto e
	}
	cO = base.B2i32(4294967285 < uint32(I-58))
	if 4294967285 < uint32(I-58) {
		aw = r
		Z = s
		ax = o
		bC = cO
		ay = I
		goto f
	}
	W = s
	J = cO
	K = I
	goto P
Q:
	cP = 0
	fo = m.G1
	if fo == 2 {
		goto a5
	}
	an = 25384763
	bj = 35
	cQ = cP
a6:
	fw = m.G1
	if fw == 2 {
		goto a7
	}
	cR = cP
a8:
	fD = m.G1
	if fD == 0 {
		goto a9
	}
	bk = cQ
ba:
	fF = m.G1
	cS = 0
	if base.B2i32(fF == cS)|base.B2i32(cR == cS) != 0 {
		goto bb
	}
	cU = an
bc:
	fI = m.G1
	if fI == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cW = 1
	fS = m.G1
	if fS == cW {
		u = r
		v = W
		w = o
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = cW
		goto a
	}
	L = cV
	goto R
a5:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	fu = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	an = ft
	bj = fu
	cQ = fv
	goto a6
be:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = cT
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = an
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	cV = 0
	goto k
a7:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cR = fC
	goto a8
a9:
	fE = *(*int32)(unsafe.Add(a, _consts[3]))
	bk = fE
	goto ba
bb:
	cT = 0
	m.StepsLeft = b - 1
	fG = Fn9554(m, bk, an, bj, cT)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto be
	}
	cU = fG
	goto bc
bd:
	cV = cU
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	cX = 61
	m.StepsLeft = b - 1
	cY = Fn12719(m, o, cX)
	a = m.M
	b = m.StepsLeft
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if fU == cX {
		goto bf
	}
	cZ = 0
bg:
	G = cZ
	goto T
bf:
	cZ = cY
	goto bg
U:
	c0 = fV
	goto V
W:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(q == 2) != 0 {
		goto bh
	}
	bs = L
bi:
	gy = m.G1
	if gy == 0 {
		db = bs
		dc = W
		goto ac
	}
	aq = bs
	goto X
bh:
	c1 = 0
	fX = m.G1
	if fX == 2 {
		goto bj
	}
	bn = L
	X = c
	bo = c1
bk:
	f5 = m.G1
	if f5 == 2 {
		goto bl
	}
	bp = c1
bm:
	gc = m.G1
	if gc == 0 {
		goto bn
	}
	ao = bn
bo:
	ge = m.G1
	c2 = 0
	if base.B2i32(ge == c2)|base.B2i32(bp == c2) != 0 {
		goto bp
	}
bq:
	gg = m.G1
	if gg == 0 {
		goto br
	}
	ap = ao
bs:
	gh = m.G1
	if gh == 0 {
		goto bt
	}
	bq = bo
bu:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bp == 1) != 0 {
		goto bv
	}
	c5 = ap
bw:
	gm = m.G1
	if gm == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gx = m.G1
	if gx == 1 {
		u = L
		v = W
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 2
		goto a
	}
	bs = c9
	goto bi
bj:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = f2
	X = f3
	bo = f4
	goto bk
m:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = c8
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c6
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = c7
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 12
	c9 = 0
	goto l
bl:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bp = gb
	goto bm
bn:
	if X != 0 {
		ap = bn
		goto bs
	}
	gd = *(*int32)(unsafe.Add(a, _consts[19]))
	ao = gd
	goto bo
bp:
	c3 = 0
	m.StepsLeft = b - 1
	Fn5082(m, ao, 25235351, c3)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		c6 = ao
		c7 = bo
		c8 = c3
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.StepsLeft = b - 1
	gi = Fn12727(m, X)
	a = m.M
	b = m.StepsLeft
	bq = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn9568(m, ap, X, bq)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	gl = m.G1
	if gl == c4 {
		c6 = ap
		c7 = bq
		c8 = c4
		goto m
	}
	c5 = gk
	goto bw
bx:
	c9 = c5
	goto l
Y:
	ar = W
	goto Z
aa:
	m.StepsLeft = b - 1
	gB = Fn9568(m, aq, c, ar)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		u = aq
		v = ar
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 3
		goto a
	}
	da = gB
	goto ab
ad:
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gE
	gF = *(*int32)(unsafe.Add(a, _consts[68]))
	as = gF
	Y = n + 4
	goto ae
af:
	dd = 2
	gH = m.G1
	if gH == dd {
		goto by
	}
	at = dd
	bu = Y
	bv = as
bz:
	gP = m.G1
	gQ = m.G1
	if gQ == 2 {
		goto bA
	}
	de = 0
bB:
	if base.B2i32(gP == 0)|base.B2i32(de == 0) != 0 {
		goto bC
	}
	dg = at
bD:
	gZ = m.G1
	if gZ == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g9 = m.G1
	if g9 == 1 {
		u = as
		v = Y
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 4
		goto a
	}
	au = dh
	goto ag
by:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	gN = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	at = gM
	bu = gN
	bv = gO
	goto bz
bF:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = df
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = at
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	dh = 0
	goto n
bA:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	de = gW
	goto bB
bC:
	df = 0
	m.StepsLeft = b - 1
	gX = Fn7658(m, at, bu, bv, df)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto bF
	}
	dg = gX
	goto bD
bE:
	dh = dg
	goto n
ah:
	hb = m.G1
	if hb == 2 {
		goto bG
	}
	bx = au
bH:
	hi = m.G1
	hj = m.G1
	if hj == 2 {
		goto bI
	}
	di = 0
bJ:
	if base.B2i32(hi == 0)|base.B2i32(di == 0) != 0 {
		goto bK
	}
bL:
	hr = m.G1
	if hr == 0 {
		goto bM
	}
bN:
	hC = m.G1
	if hC == 1 {
		u = au
		v = Y
		w = G
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = 5
		goto a
	}
	goto ai
bG:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bx = hh
	goto bH
bO:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	dj = 4
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + dj
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = bx
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + dj
	goto bN
bI:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	di = hp
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5280(m, bx, 6, 10)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto bO
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dk = bz
	goto al
am:
	r = aw
	cK = Z
	o = ax + 1
	s = Z
	cL = ay
	cM = l
	goto L
ao:
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(hH)
	az = aa + 1
	goto ap
aq:
	aA = 0
	hJ = m.G1
	if hJ == 2 {
		goto bP
	}
	aC = az
	bG = aA
	bH = aA
	bI = aA
bQ:
	hS = m.G1
	if hS == 2 {
		goto bR
	}
	bJ = aA
bS:
	hZ = m.G1
	if hZ == 0 {
		goto bT
	}
	aD = aC
bU:
	h1 = m.G1
	dm = 0
	if base.B2i32(h1 == dm)|base.B2i32(bJ == dm) != 0 {
		goto bV
	}
bW:
	h3 = m.G1
	if h3 == 0 {
		goto bX
	}
	ab = aD
bY:
	h4 = m.G1
	if h4 == 0 {
		goto bZ
	}
	bK = bG
	bL = bH
	bM = bI
b0:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b1
	}
	dp = ab
b2:
	ib = m.G1
	if ib == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	im = m.G1
	if im == 1 {
		u = bD
		v = az
		w = aa
		x = c
		y = f
		z = bE
		A = d
		B = bF
		C = j
		D = k
		E = l
		F = 6
		goto a
	}
	bN = dv
	goto ar
bP:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 16
	hN = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(aB)))
	hP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = hO
	bG = hR
	bH = hP
	bI = hQ
	goto bQ
p:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = du
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dq
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dr
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 16
	dv = 0
	goto o
bR:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	bJ = hY
	goto bS
bT:
	if aC != 0 {
		ab = aC
		goto bY
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[19]))
	aD = h0
	goto bU
bV:
	dn = 0
	m.StepsLeft = b - 1
	Fn5082(m, aD, 25235351, dn)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		dq = aD
		dr = bG
		ds = bH
		dt = bI
		du = dn
		goto p
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	h5 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	h6 = Fn12727(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h7 = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	bK = h6
	bL = h7
	bM = h5
	goto b0
b1:
	m.StepsLeft = b - 1
	h9 = Fn9523(m, bM, ab, bK, bL)
	a = m.M
	b = m.StepsLeft
	do = 1
	ia = m.G1
	if ia == do {
		dq = ab
		dr = bK
		ds = bL
		dt = bM
		du = do
		goto p
	}
	dp = h9
	goto b2
b3:
	dv = dp
	goto o
as:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bN
	goto at
av:
	ip = 36
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ip)
	iq = base.B2i32(N == 0)
	if N == 0 {
		dy = iq
		dz = bP
		goto q
	}
	aG = bO
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	dx = base.B2i32(bQ == 45)
	if dx == 0 {
		goto b5
	}
	ir = 95
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(ir)
b6:
	aG = aG + 1
	goto b4
q:
	is = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = is
	aI = dy
	bR = dz
	goto aw
b5:
	if bQ != 0 {
		goto b6
	}
	dy = dx
	dz = bQ
	goto q
ax:
	iu = m.G1
	if iu == 2 {
		goto b7
	}
	aJ = c
	bS = aH
b8:
	iB = m.G1
	if iB == 2 {
		goto b9
	}
	bT = 0
ca:
	iI = m.G1
	dB = 0
	if base.B2i32(iI == dB)|base.B2i32(bT == dB) != 0 {
		goto cb
	}
	aK = aJ
cc:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(bT == 1) != 0 {
		goto cd
	}
	dD = aK
ce:
	iO = m.G1
	if iO == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iY = m.G1
	if iY == 1 {
		u = aH
		v = aI
		w = bR
		x = c
		y = f
		z = N
		A = d
		B = aF
		C = j
		D = k
		E = l
		F = 7
		goto a
	}
	bU = dH
	goto ay
b7:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 8
	iy = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(dA)))
	iA = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	aJ = iz
	bS = iA
	goto b8
s:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = dF
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dE
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bS
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 8
	dH = 0
	goto r
b9:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	bT = iH
	goto ca
cb:
	m.StepsLeft = b - 1
	iJ = Fn10649(m, aJ)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		dE = aJ
		dF = 0
		goto s
	}
	aK = iJ
	goto cc
cd:
	m.StepsLeft = b - 1
	iM = Fn10655(m, aK, bS)
	a = m.M
	b = m.StepsLeft
	dC = 1
	iN = m.G1
	if iN == dC {
		dE = aK
		dF = dC
		goto s
	}
	dD = iM
	goto ce
cf:
	dH = dD
	goto r
az:
	dI = base.B2i32(1 < f)
	if 1 < f {
		co = bU
		af = aI
		R = dI
		a9 = c
		f = j
		S = N
		d = k
		T = aF
		ag = j
		U = k
		V = l
		goto E
	}
	dJ = dI
	dK = j
	dL = k
	goto aA
aB:
	dM = dK
	goto aC
aD:
	dN = -1
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dO&8192 != 0 {
		goto cg
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bV = i2
ch:
	if O == bV {
		ce = dN
		goto g
	}
	bW = dN
	dP = O - bV
	goto aE
cg:
	bV = int32(uint32(dO)>>15) & 127
	goto ch
aG:
	bY = 0
	i4 = m.G1
	if i4 == 2 {
		goto ci
	}
	e = Q
	dQ = bY
	dR = bY
cj:
	jc = m.G1
	if jc == 2 {
		goto ck
	}
	aV = bY
cl:
	jj = m.G1
	if jj == 0 {
		goto cm
	}
	b0 = dQ
	t = dR
cn:
	jk = m.G1
	if jk == 0 {
		goto co
	}
	b3 = b0
	b4 = t
cp:
	jm = m.G1
	dX = 0
	if base.B2i32(jm == dX)|base.B2i32(aV == dX) != 0 {
		goto cq
	}
cr:
	jo = m.G1
	if jo == 0 {
		goto c
	}
	dY = b3
	dZ = b4
cs:
	jp = m.G1
	if jp != 0 {
		goto ct
	}
	d0 = e + 12
cu:
	d1 = dY
	aW = d0
cv:
	jq = m.G1
	if jq == 0 {
		goto cw
	}
	b5 = d1
cx:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(aV == 1) != 0 {
		goto cy
	}
	d2 = e
cz:
	d3 = d2
	d4 = b5
	d5 = aW
cA:
	jv = m.G1
	if jv == 0 {
		goto c
	}
	aX = d3
	b7 = d4
	b8 = d5
t:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(aV == 2) != 0 {
		goto cB
	}
cC:
	jy = m.G1
	if jy == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	jI = m.G1
	if jI == 1 {
		u = bW
		v = aM
		w = bX
		x = aO
		y = O
		z = aP
		A = aQ
		B = aR
		C = aS
		D = aT
		E = aU
		F = 8
		goto a
	}
	goto aH
ci:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 12
	i8 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ja = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	e = i9
	dQ = ja
	dR = jb
	goto cj
d:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = cc
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = b9
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cb
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 12
	goto c
ck:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	aV = ji
	goto cl
cm:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = dS & 8192
	t = dS
	goto cn
co:
	if b0 == 0 {
		goto cE
	}
	b1 = t & 4161536
	if b1 != 0 {
		dY = b1
		dZ = t
		goto cs
	}
	b2 = b1
cF:
	if e == 0 {
		aX = e
		b7 = b2
		b8 = t
		goto t
	}
	if t&2048|e&3 != 0 {
		aX = e
		b7 = b2
		b8 = t
		goto t
	}
	dV = 2
	dW = base.B2i32(t&16415 != 16389)
	if t&16415 != 16389 {
		d3 = e
		d4 = dV
		d5 = dW
		goto cA
	}
	b3 = dV
	b4 = dW
	goto cp
cE:
	dT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dU = base.B2i32(dT == 0)
	if dT == 0 {
		b2 = dU
		goto cF
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d1 = dU
	aW = jl
	goto cv
cq:
	m.StepsLeft = b - 1
	Fn9567(m, e)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		b9 = e
		ca = b3
		cb = b4
		cc = 0
		goto d
	}
	goto cr
ct:
	d0 = dZ
	goto cu
cw:
	jr = *(*int32)(unsafe.Add(a, uint32(aW)))
	b5 = jr
	goto cx
cy:
	b6 = 1
	m.StepsLeft = b - 1
	jt = Fn4035(m, e, b6)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == b6 {
		b9 = e
		ca = b5
		cb = aW
		cc = b6
		goto d
	}
	d2 = jt
	goto cz
cB:
	m.StepsLeft = b - 1
	Fn5226(m, aX)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		b9 = aX
		ca = b7
		cb = b8
		cc = 2
		goto d
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	d6 = bX + 1
	if d6 != 0 {
		bX = d6
		goto aF
	}
	goto aJ
aK:
	m.G0 = n + 16
	m.StepsLeft = b
	return ce
}
func Fn9485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bT, bU, bV, bW, bX, d, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, c, D, ah, a3, ai, a4, aj, ak int32
	var al, am, an, ao, ap, a5, aq, ar, as, cf, cg, ch, ci, cj, ck, cl int32
	var Q, cm, a6, cn, co, cp, R, S, at, cq, a7, cr, cs, E, ct, cu int32
	var a8, a9, F, C, G, H, q, z, r, A, s, t, u, v, w, x int32
	var cv, cw, cx, T, o, cy, au, ba, cz, bb, bc, bd, be, bf, bg, bh int32
	var g, h, j, p, k, i, l, bi, bj, cA, cB, av, U, cC, V, aw int32
	var bk, bl, cD, cE, W, X, cF, cG, bm, cH, I, cI, bn, cJ, bo, cK int32
	var bp, bq, br, bs, bt, J, bu, cL, bv, Y, bw, Z, bx, by, bz, bA int32
	var bB, cM, aa, ab, ac, K, cN, bC, bD, L, ax, bE, ay, cO, az, bF int32
	var bG, aA, aB, ad, aC, aD, aE, aF, aG, aH, cP, N, cQ, cR, cS, n int32
	var cT, aI, bH, cU, ae, cV, O, bI, cW, cX, cY, cZ, af, c0, y, ag int32
	var c1, bJ, bK, bL, P, B, c2, c3, aJ, bM, c4, bN, c5, c6, bO, aK int32
	var bP, aL, bQ, aM, c7, bR, bS, aN, c8, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, c9, da, db, dc, dd, de, e, df int32
	var dg, dh int32
	f = 0
	bT = m.G1
	if bT == 2 {
		goto g
	}
	c = l0
	D = l1
	ah = f
	a3 = f
	ai = f
	a4 = f
	aj = f
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	a5 = f
	aq = f
	ar = f
	as = f
h:
	cf = m.G1
	if cf == 2 {
		goto i
	}
	Q = f
j:
	cm = m.G1
	if cm == 0 {
		goto k
	}
	R = a3
	S = a4
	at = a5
l:
	cq = m.G1
	a7 = 0
	if base.B2i32(cq == a7)|base.B2i32(Q == a7) != 0 {
		goto m
	}
	E = R
n:
	ct = m.G1
	if ct == 0 {
		goto o
	}
	a9 = S
	F = ak
	C = al
	G = am
	H = an
p:
	q = ah
	z = E
	r = ai
	A = a9
	s = aj
	t = ao
	u = ap
	v = aq
	w = ar
	x = as
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto q
	}
	T = z
	o = A
r:
	cy = m.G1
	if cy == 0 {
		goto s
	}
	bf = q
	bg = T
	bh = r
	g = t
	h = u
	j = v
	p = w
	k = x
t:
	i = bf
	l = bg
	bi = bh
	bj = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto v
	}
	av = bi
	U = bj
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	W = av
	X = U
y:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(Q == 1) != 0 {
		goto z
	}
	I = W
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	bs = I
	bt = X
C:
	J = bs
	bu = bt
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	by = i
	bz = l
	bA = J
	bB = bu
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	aa = by
	ab = bz
	ac = bA
	K = bB
e:
	cN = m.G1
	if K != 0 {
		goto H
	}
	bC = 1
I:
	if bC == 0 {
		q = aa
		z = ab
		r = ac
		A = o
		s = K
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bD = aa
	L = ab
	ax = ac
	bE = o
	ay = K
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	bG = bD
	aA = L
	aB = ax
	ad = bE
	aC = ay
	aD = g
	aE = h
	aF = j
	aG = p
	aH = k
L:
	cP = m.G1
	if cP != 0 {
		goto M
	}
	N = 0
N:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(Q == 2) != 0 {
		goto O
	}
	n = aB
P:
	cT = m.G1
	if cT == 0 {
		goto Q
	}
	bH = aA
R:
	cU = m.G1
	if cU == 0 {
		goto S
	}
	bK = N
	bL = bH
T:
	P = bK
	B = bL
b:
	c2 = m.G1
	if c2 == 0 {
		goto U
	}
	bS = P
V:
	aN = bS
f:
	c8 = m.G1
	if c8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = bY
	D = ce
	ah = bZ
	a3 = b0
	ai = b1
	a4 = b2
	aj = b3
	ak = b4
	al = b5
	am = b6
	an = b7
	ao = b8
	ap = b9
	a5 = ca
	aq = cb
	ar = cc
	as = cd
	goto h
c:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a2
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = a1
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 68
	m.StepsLeft = b
	return 0
i:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	Q = cl
	goto j
k:
	a6 = c + 8
	cn = *(*int32)(unsafe.Add(a, uint32(a6)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	R = cp
	S = co
	at = a6
	goto l
m:
	m.StepsLeft = b - 1
	cr = m.T0[S].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aO = ah
		aP = R
		aQ = ai
		aR = S
		aS = aj
		aT = ak
		aU = al
		aV = am
		aW = an
		aX = ao
		aY = ap
		aZ = aq
		a0 = ar
		a1 = as
		a2 = 0
		goto c
	}
	E = cr
	goto n
o:
	cu = base.B2i32(E == -1)
	if E == -1 {
		goto X
	}
	a8 = E
Y:
	a9 = cu
	F = a8
	C = c + 20
	G = c + 16
	H = c + 12
	goto p
X:
	a8 = 0
	goto Y
q:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = base.B2i32(4 < uint32(cx))
	o = cw
	goto r
s:
	if T != 0 {
		bG = q
		aA = T
		aB = r
		ad = o
		aC = s
		aD = t
		aE = u
		aF = v
		aG = w
		aH = x
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(uint32(ba) <= uint32(au)) {
		cz = *(*int32)(unsafe.Add(a, uint32(H)))
		bb = 3
		bc = c + bb
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
		be = *(*int32)(unsafe.Add(a, uint32(C)))
		bf = be + au<<(uint(bb)%32)
		bg = au
		bh = bd
		g = ba
		h = be
		j = cz
		p = bc
		k = bd
		goto t
	}
	m.StepsLeft = b
	return 0
v:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	av = 0
	U = base.B2i32(F != cB)
	goto w
x:
	if U != 0 {
		J = av
		bu = U
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aw = base.B2i32(V != o)
	if aw != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(at)))
		cE = *(*int32)(unsafe.Add(a, uint32(cD)))
		W = V
		X = cE
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	bl = base.B2i32(h != bk)
	if h != bk {
		q = i
		z = l
		r = V
		A = bl
		s = aw
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bD = i
	L = l
	ax = V
	bE = bl
	ay = aw
	goto J
z:
	m.StepsLeft = b - 1
	cG = m.T0[X].(func(*base.Module, int32, int32) int32)(m, o, W)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cH = m.G1
	if cH == bm {
		aO = i
		aP = l
		aQ = W
		aR = o
		aS = X
		aT = F
		aU = C
		aV = G
		aW = H
		aX = g
		aY = h
		aZ = j
		a0 = p
		a1 = k
		a2 = bm
		goto c
	}
	I = cG
	goto A
B:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cJ = base.B2i32(k != bn)
	if k != bn {
		q = i
		z = l
		r = I
		A = o
		s = cJ
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	cK = base.B2i32(g != bo)
	if g != bo {
		q = i
		z = l
		r = I
		A = o
		s = cK
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bp = base.B2i32(I == 0)
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	br = base.B2i32(j != bq)
	if j != bq {
		q = i
		z = l
		r = bp
		A = o
		s = br
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	}
	bs = bp
	bt = br
	goto C
E:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = base.B2i32(h != bv)
	if h != bv {
		aa = i
		ab = l
		ac = J
		K = Y
		goto e
	}
	if J != 0 {
		aa = i
		ab = l
		ac = J
		K = Y
		goto e
	}
	bw = i + 8
	Z = l + 1
	bx = base.B2i32(g != Z)
	if g != Z {
		i = bw
		l = Z
		bi = bx
		bj = Y
		goto u
	}
	by = bw
	bz = Z
	bA = bx
	bB = Y
	goto F
G:
	m.StepsLeft = b
	return 0
H:
	bC = cN
	goto I
K:
	az = 0
	bF = L + 2
	switch bF {
	case 0:
		q = az
		z = L
		r = ax
		A = bF
		s = ay
		t = g
		u = h
		v = j
		w = p
		x = k
		goto a
	case 1:
		aN = az
		goto f
	default:
		P = az
		B = L
		goto b
	}
M:
	N = bG
	goto N
O:
	m.StepsLeft = b - 1
	cR = Fn9486(m, c, F, ad)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aO = N
		aP = aA
		aQ = aB
		aR = ad
		aS = aC
		aT = F
		aU = C
		aV = G
		aW = H
		aX = aD
		aY = aE
		aZ = aF
		a0 = aG
		a1 = aH
		a2 = 2
		goto c
	}
	n = cR
	goto P
Q:
	aI = n + 2
	switch aI {
	case 0:
		q = N
		z = aI
		r = n
		A = ad
		s = aC
		t = aD
		u = aE
		v = aF
		w = aG
		x = aH
		goto a
	case 1:
		aN = N
		goto f
	default:
	}
	bH = aI
	goto R
S:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(ae) {
		goto Z
	}
	O = 0
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch bI {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n<<2+O)))
	af = cZ
d:
	if 5 <= uint32(ae) {
		goto ae
	}
	y = 0
af:
	ag = af - 2
	switch bI {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y+n<<2))) = 1
	bK = y
	bL = ag
	goto T
Z:
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	O = int32(int64(cV) + int64(int32(8)<<(uint(ae)%32)))
	goto aa
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(n<<2+O)))
	af = cY
	goto d
ac:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+O))))
	af = cX
	goto d
ab:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(O+n))))
	af = cW
	goto d
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = int32(int64(c0) + int64(int32(8)<<(uint(ae)%32)))
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(y+n<<2))) = 1
	P = y
	B = ag
	goto b
ah:
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(y+n<<(uint(bJ)%32)))) = uint16(bJ)
	P = y
	B = ag
	goto b
ag:
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(y+n))) = uint8(c1)
	P = y
	B = ag
	goto b
U:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aJ = c3 + B<<3
	bM = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(aJ+bM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c4
	*(*int32)(unsafe.Add(a, uint32(aJ))) = -1
	bN = c + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = c5 - 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c+bM)))
	if c6 == B {
		goto aj
	}
ak:
	bS = 1
	goto V
aj:
	bO = B + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(bO) < uint32(aK) {
		goto al
	}
	bP = bO
am:
	aL = aJ + 8
	bQ = B
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bQ + 1
	if uint32(aK) <= uint32(aM) {
		goto ao
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if c7 == -1 {
		aL = aL + 8
		bQ = aM
		goto an
	}
	bR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bR
	goto ak
al:
	bP = aK
	goto am
ao:
	bR = bP
	goto ap
W:
	m.StepsLeft = b
	return aN
}
func Fn9594(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var c, b, a4, a5, X, Y, Z, az, aA, cc, cd, ce, cf, cg, ch, ci int32
	var u, cj, ck, a6, a7, A, aB, cl, a8, aC, cm, a9, cn, co, B, cp int32
	var ba, bb, cq, cr, aD, cs, o, v, ct, bc, cu, cv, aE, bd, be, bf int32
	var aF, bg, cw, aG, bh, cx, cy, cz, aH, bi, bj, C, p, f, w, h int32
	var cA, aI, bk, aJ, bl, cB, D, bm, cC, cD, E, cE, aa, cF, q, cG int32
	var ab, F, cH, cI, cJ, cK, cL, ac, cM, cN, cO, cP, r, bn, bo, ad int32
	var cQ, cR, cS, cT, cU, cV, cW, ae, cX, cY, bp, cZ, aK, i, bq, c0 int32
	var br, aL, af, c1, aM, c2, bs, c3, c4, ag, c5, c6, bt, c7, aN, c8 int32
	var bu, bv, c9, da, db, aO, aP, aQ, dc, dd, de, df, dg, dh, ah, di int32
	var dj, dk, bw, dl, x, dm, ai, dn, bx, do, by, bz, bA, aj, ak, n int32
	var al, dp, bB, bC, dq, bD, aR, bE, dr, ds, bF, G, y, j, am, dt int32
	var du, dv, e, H, dw, dx, I, z, dy, dz, dA, dB, dC, dD, aS, dE int32
	var dF, J, bG, s, dG, bH, K, L, N, dH, dI, an, ao, ap, aq, dJ int32
	var bI, dK, dL, dM, bJ, aT, ar, aU, aV, aW, dN, bK, as, at, au, av int32
	var aw, dO, bL, dP, dQ, dR, dS, dT, aX, dU, dV, dW, t, ax, bM, dX int32
	var dY, dZ, d0, d1, d2, d3, aY, d4, d5, aZ, bN, d6, d7, d8, ay, O int32
	var d9, bO, ea, bP, eb, ec, a0, ed, a1, bQ, ee, a2, ef, eg, bR, eh int32
	var bS, bT, bU, ei, ej, ek, el, em, en, a3, eo, ep, eq, er, es, et int32
	var P, Q, R, S, T, U, V, W, eu, ev, ew, ex, ey, ez, k, eA int32
	var eB, eC int32
	var bV, bW, bX int64
	_ = eg
	l = 0
	bY = m.G1
	if bY == 2 {
		goto r
	}
	c = l0
	b = l1
	a4 = l
	a5 = l
	X = l
	Y = l
	Z = l
	az = l
	aA = l
s:
	cc = m.G1
	if cc == 2 {
		goto t
	}
	u = l
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	A = a4
	aB = a5
w:
	cl = m.G1
	if A != 0 {
		goto x
	}
	a8 = 1
y:
	aC = 0
	cm = m.G1
	if base.B2i32(cm == aC)|base.B2i32(u == aC) != 0 {
		goto z
	}
	a9 = aC
A:
	if a9 != 0 {
		goto B
	}
	B = aB
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	o = az
	v = aA
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(u == 1) != 0 {
		goto F
	}
G:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	C = A
	p = B
	f = X
	w = Y
	h = Z
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	aa = w
K:
	cF = m.G1
	if cF == 0 {
		goto L
	}
	q = aa
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(u == 2) != 0 {
		goto N
	}
	x = h
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	bz = p
	bA = f
Q:
	aj = bz
	ak = bA
	n = q
	al = x
c:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	G = C
	y = aj
	j = ak
	am = al
S:
	dt = m.G1
	if dt == 0 {
		goto T
	}
	e = G
	H = am
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	I = n
	z = H
W:
	dy = m.G1
	if dy == 0 {
		goto X
	}
Y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(u == 3) != 0 {
		goto Z
	}
d:
	dB = m.G1
	if dB == 0 {
		goto aa
	}
	bH = j
ab:
	K = bH
	L = I
	N = z
e:
	dH = m.G1
	if dH == 0 {
		goto ac
	}
	an = e
	ao = K
	ap = L
	aq = N
j:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	bJ = y
ae:
	aT = an
	ar = bJ
	aU = ao
	aV = ap
	aW = aq
k:
	dN = m.G1
	if dN == 0 {
		goto af
	}
ag:
	as = aT
	at = ar
	au = aU
	av = aV
	aw = aW
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(u == 4) != 0 {
		goto ah
	}
ai:
	es = m.G1
	if es == 0 {
		goto aj
	}
ak:
	m.StepsLeft = d
	return
r:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 36
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b3
	b = cb
	a4 = b4
	a5 = b5
	X = b6
	Y = b7
	Z = b8
	az = b9
	aA = ca
	goto s
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = W
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = V
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 36
	m.StepsLeft = d
	return
t:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	u = ci
	goto u
v:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = 127
	a7 = int32(uint32(ck)>>22) & a6
	A = base.B2i32(a7 != a6)
	aB = a7
	goto w
x:
	a8 = cl
	goto y
z:
	a9 = a8
	goto A
B:
	m.StepsLeft = d - 1
	cn = Fn4607(m, b)
	a = m.M
	d = m.StepsLeft
	co = m.G1
	if co == 1 {
		P = A
		Q = aB
		R = X
		S = Y
		T = Z
		U = az
		V = aA
		W = 0
		goto a
	}
	B = cn
	goto C
D:
	ba = 0
	if B < ba {
		aD = ba
		goto l
	}
	bb = B & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	if cq <= bb {
		aD = 0
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[9])))
	aD = cr
l:
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	o = aD
	v = cs
	goto E
F:
	m.StepsLeft = d - 1
	Fn9595(m, c)
	a = m.M
	d = m.StepsLeft
	bc = 1
	cu = m.G1
	if cu == bc {
		P = A
		Q = B
		R = X
		S = Y
		T = Z
		U = o
		V = v
		W = bc
		goto a
	}
	goto G
H:
	aE = 12
	bd = *(*int32)(unsafe.Add(a, uint32(b+aE)))
	*(*int32)(unsafe.Add(a, uint32(c+aE))) = bd
	be = c & 3
	bf = *(*int32)(unsafe.Add(a, uint32(o+aE)))
	if c == 0 {
		goto b
	}
	if be != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 26 {
		goto b
	}
	if aF&127002 == 53274 {
		goto b
	}
	if aF&131072 != 0 {
		goto al
	}
	bg = 1610612736
am:
	aG = bg
an:
	bh = 66584576
	if aG&bh != bh {
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx+16))))
	cz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aH = cz
	bi = cy
ap:
	bj = aH + bf
	C = be
	p = aH
	f = bj
	w = base.B2i32(bi-16 < bj)
	h = bf
	goto I
b:
	cw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aG = cw
	goto an
al:
	bg = 1879048193
	goto am
ao:
	aH = bd
	bi = int32(uint32(aG)>>17)&508 + 12
	goto ap
J:
	if w != 0 {
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		aa = cE & 32
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		aJ = aI
		goto m
	}
	if C != 0 {
		aJ = aI
		goto m
	}
	bk = aI & -1073754113
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	aJ = bk
m:
	bl = c + 16
	if aJ&8192 != 0 {
		goto aq
	}
	D = bl
ar:
	bm = b + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cC&32 != 0 {
		goto as
	}
	E = bm
at:
	if f == 0 {
		as = D
		at = E
		au = f
		av = w
		aw = h
		goto f
	}
	if f == 0 {
		as = D
		at = E
		au = f
		av = w
		aw = h
		goto f
	}
	base.MemoryCopy(m, D, E, f)
	as = D
	at = E
	au = f
	av = w
	aw = h
	goto f
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = cB
	goto ar
as:
	cD = *(*int32)(unsafe.Add(a, uint32(bm)))
	E = cD
	goto at
L:
	if aa != 0 {
		aj = p
		ak = f
		n = aa
		al = h
		goto c
	}
	q = b + 16
	goto M
N:
	ab = 1
	F = 0
	cH = m.G1
	if cH == 2 {
		goto au
	}
	r = p
	bn = F
	bo = F
	ad = F
av:
	cQ = m.G1
	if cQ == 2 {
		goto aw
	}
	ae = F
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
	aK = bn
	i = bo
	bq = F
	bW = 0
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	aM = ad
aB:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(ae == bs) != 0 {
		goto aC
	}
aD:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
	ag = aM
aF:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ae == 1) != 0 {
		goto aG
	}
	aN = r
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
	bu = aN
	bv = ag
aJ:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ae == 2) != 0 {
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
n:
	dl = m.G1
	if dl == 1 {
		P = C
		Q = p
		R = f
		S = q
		T = h
		U = o
		V = v
		W = 2
		goto a
	}
	x = bw
	goto O
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = cM
	bn = cP
	bo = cN
	ad = cO
	goto av
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aK
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bw = 0
	goto n
aw:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ae = cW
	goto ax
ay:
	cY = m.G0
	bp = cY - 32
	m.G0 = bp
	bV = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(ab)
	cZ = *(*int32)(unsafe.Add(a, _consts[19]))
	aK = cZ
	i = bp
	bq = base.I32_wrap_i64(int64(uint64(bV) >> 32))
	bW = bV
	goto az
aA:
	if bq != 0 {
		af = ad
		goto o
	}
	bX = base.I64_extend_i32_u(ab) * base.I64_extend_i32_u(h)
	if base.I32_wrap_i64(int64(uint64(bX)>>32)) != 0 {
		af = ad
		goto o
	}
	br = base.I32_wrap_i64(bW)
	aL = br + base.I32_wrap_i64(bX)
	if uint32(br) <= uint32(aL) {
		ag = aL
		goto aF
	}
	af = aL
o:
	m.StepsLeft = d - 1
	c1 = Fn5631(m)
	a = m.M
	d = m.StepsLeft
	if c1 != 0 {
		bu = r
		bv = af
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	aM = af
	goto aB
aC:
	m.StepsLeft = d - 1
	Fn5632(m, aK, 25281329, i)
	a = m.M
	d = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aO = r
		aP = aM
		aQ = 0
		goto g
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = d - 1
	c6 = Fn5821(m, ag)
	a = m.M
	d = m.StepsLeft
	bt = 1
	c7 = m.G1
	if c7 == bt {
		aO = r
		aP = ag
		aQ = bt
		goto g
	}
	aN = c6
	goto aH
aI:
	m.G0 = i + 32
	bw = aN
	goto n
aK:
	m.StepsLeft = d - 1
	Fn5633(m)
	a = m.M
	d = m.StepsLeft
	da = m.G1
	if da == 1 {
		aO = bu
		aP = bv
		aQ = 2
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if f == 0 {
		goto p
	}
	if f == 0 {
		goto p
	}
	base.MemoryCopy(m, x, q, f)
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	ai = b + 12
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	dn = base.B2i32(b == 0)
	if b == 0 {
		aj = dn
		ak = ai
		n = q
		al = x
		goto c
	}
	bx = b & 3
	if bx != 0 {
		aj = bx
		ak = ai
		n = q
		al = x
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	by = do&-405505 | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = by
	bA = ai
	goto Q
R:
	bB = 0
	bC = base.B2i32(C == bB) & base.B2i32(c != bB)
	if bC != 0 {
		goto aN
	}
aO:
	bD = 16
	aR = b + bD
	bE = c + bD
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dr&32 != 0 {
		goto aP
	}
	bF = aR
aQ:
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	G = base.B2i32(b == 0)
	y = aR
	j = bC
	am = bE
	goto S
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dq&-405505 | 8192
	goto aO
aP:
	ds = *(*int32)(unsafe.Add(a, uint32(aR)))
	bF = ds
	goto aQ
T:
	if G != 0 {
		an = G
		ao = j
		ap = n
		aq = am
		goto j
	}
	if b&3 != 0 {
		an = G
		ao = j
		ap = n
		aq = am
		goto j
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dv = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = dv
	H = du & 16
	goto U
V:
	if H == 0 {
		goto aR
	}
	if j != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	I = base.B2i32(e == 0)
	z = e & 3
	goto W
aR:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	K = j
	L = n
	N = H
	goto e
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if dx < 0 {
		K = j
		L = n
		N = H
		goto e
	}
	goto aT
X:
	if I != 0 {
		goto d
	}
	if z != 0 {
		goto d
	}
	goto Y
Z:
	m.StepsLeft = d - 1
	Fn5652(m, c, e)
	a = m.M
	d = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		P = e
		Q = y
		R = j
		S = I
		T = z
		U = o
		V = v
		W = 3
		goto a
	}
	goto d
aa:
	if j != 0 {
		goto aU
	}
aV:
	dD = m.G0
	aS = dD - 16
	m.G0 = aS
	dE = *(*int32)(unsafe.Add(a, _consts[45]))
	if dE == 0 {
		goto aW
	}
aX:
	m.G0 = aS + 16
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J&131072 != 0 {
		s = J
		goto h
	}
	if e == 0 {
		s = J
		goto h
	}
	if z != 0 {
		s = J
		goto h
	}
	bG = J | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	s = bG
h:
	dG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dG|s&262144 != 0 {
		K = s
		L = I
		N = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s | 262144
	bH = s
	goto ab
aU:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dC | 4096
	goto aV
aW:
	m.StepsLeft = d - 1
	dF = Fn11143(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dF
	goto aX
ac:
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI & -1073754113
	aT = e
	ar = y
	aU = K
	aV = L
	aW = N
	goto k
ad:
	bI = 20
	dK = *(*int32)(unsafe.Add(a, uint32(b+bI)))
	*(*int32)(unsafe.Add(a, uint32(c+bI))) = dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dL&32 == 0 {
		aT = an
		ar = y
		aU = ao
		aV = ap
		aW = aq
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	bJ = dM
	goto ae
af:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bK
	goto ag
ah:
	bL = 0
	dP = m.G1
	if dP == 2 {
		goto aY
	}
	t = c
	ax = o
	bM = bL
aZ:
	dX = m.G1
	if dX == 2 {
		goto a0
	}
	aY = bL
a1:
	d4 = m.G1
	if d4 == 0 {
		goto a2
	}
	ay = ax
	O = bM
a3:
	d9 = m.G1
	if O != 0 {
		goto a4
	}
	bO = 1
a5:
	if bO != 0 {
		goto a6
	}
	a1 = O
a7:
	bQ = 1
	ee = m.G1
	if ee != 0 {
		goto a8
	}
	a2 = ay<<(uint(bQ)%32) | bQ
a9:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aY == 1) != 0 {
		goto ba
	}
i:
	er = m.G1
	if er == 1 {
		P = as
		Q = at
		R = au
		S = av
		T = aw
		U = o
		V = v
		W = 4
		goto a
	}
	goto ai
aY:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	dV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	t = dU
	ax = dW
	bM = dV
	goto aZ
q:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bU
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = t
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = bT
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	goto i
a0:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aY = d3
	goto a1
a2:
	if ax == 0 {
		goto bb
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ax+68)))
	aZ = d5 & 16777215
	if 126 < uint32(aZ) {
		goto bc
	}
	bN = aZ
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d6&-532676609 | bN<<22
	goto i
bc:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d7 | 532676608
	d8 = *(*int32)(unsafe.Add(a, _consts[69]))
	ay = aZ
	O = d8
	goto a3
bb:
	bN = 0
	goto bd
a4:
	bO = d9
	goto a5
a6:
	ea = m.G1
	bP = 0
	if base.B2i32(ea == bP)|base.B2i32(aY == bP) != 0 {
		goto be
	}
	a0 = O
bf:
	ed = m.G1
	if ed == 0 {
		goto bg
	}
bh:
	a1 = a0
	goto a7
be:
	m.StepsLeft = d - 1
	eb = Fn9996(m, 25252228, 8)
	a = m.M
	d = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bS = ay
		bT = O
		bU = 0
		goto q
	}
	a0 = eb
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[69])) = a0
	goto bh
a8:
	a2 = ay
	goto a9
ba:
	m.StepsLeft = d - 1
	eg = Fn10711(m, t, a1, a2)
	a = m.M
	d = m.StepsLeft
	bR = 1
	eh = m.G1
	if eh == bR {
		bS = a2
		bT = a1
		bU = bR
		goto q
	}
	goto i
aj:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = et&-3145729 | v&3145728
	goto ak
}
func Fn9828(m *base.Module, l0 int32, l1 int32) int32 {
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
	aH = 25250757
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
	dq = Fn11064(m, ak, am, aK, aK)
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
	dv = Fn10006(m, am)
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
	du = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[58])))
	aL = W
	aM = du
	goto l
a1:
	m.StepsLeft = b - 1
	Fn5148(m, ak, aH, aN, r)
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
	aP = 25250757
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
	d6 = Fn11064(m, ao, aq, aS, aS)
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
	eb = Fn10006(m, aq)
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
	ea = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[58])))
	aT = Z
	aU = ea
	goto p
bg:
	m.StepsLeft = b - 1
	Fn5148(m, ao, aP, aV, s)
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
	eK = Fn8791(m, as, aY, aZ, a0, b0, b1)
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
	J = *(*int32)(unsafe.Add(a, _consts[16]))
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
	fn = Fn9641(m, c, L, av)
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
	Fn9621(m, ac, c)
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
	ft = Fn9687(m, c, v, cd, cd)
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
	fA = Fn9641(m, c, 0, P)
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
	Fn9621(m, t, c)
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
	fH = Fn9641(m, c, A, B)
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
	Fn9621(m, C, c)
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
	fN = Fn4012(m, 3, aw)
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
	fT = Fn9560(m, ay, n)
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
	fX = *(*int32)(unsafe.Add(a, _consts[70]))
	az = fW
	ah = fX
	goto ay
az:
	ci = 0
	m.StepsLeft = b - 1
	fZ = Fn9523(m, az, ci, ci, ah)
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
	gh = Fn4607(m, aA)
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
	gk = Fn4639(m, a8, ba)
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
	gz = *(*int32)(unsafe.Add(a, _consts[70]))
	aB = gy
	Q = gz
	goto aE
aF:
	cp = 0
	m.StepsLeft = b - 1
	gB = Fn9523(m, aB, cp, cp, Q)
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
	gT = Fn4607(m, aC)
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
	gW = Fn4639(m, bb, bd)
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
	ha = Fn4012(m, 3, p)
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
	Fn5112(m, 25280999, cF)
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
	hz = Fn5126(m, ai)
	a = m.M
	b = m.StepsLeft
	bm = hz
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5125(m, ai, bm, bk)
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
func Fn9829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cH, cI, cJ, cK, cL, E, cM, cN, cO, cP, cQ, cR, c, k, bo int32
	var S, bp, n, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, bq, ai, p int32
	var c1, br, c2, bs, aH, c3, bt, aI, c4, c5, c6, c7, c8, F, c9, da int32
	var db, dc, dd, de, aj, ak, aJ, al, aK, bu, df, T, dg, dh, di, dj int32
	var dk, dl, dm, aL, dn, bv, aM, do, dp, r, dq, dr, bw, U, ds, aN int32
	var aO, bx, dt, aP, by, du, bz, dv, dw, bA, bB, bC, bD, dx, dy, dz int32
	var dA, dB, dC, G, dD, dE, dF, bE, dG, V, dH, dI, bF, bG, bH, am int32
	var dJ, aQ, dK, dL, dM, dN, dO, H, dP, dQ, dR, dS, dT, dU, an, ao int32
	var aR, ap, aS, bI, dV, W, dW, dX, dY, dZ, d0, d1, d2, aT, d3, bJ int32
	var aU, d4, d5, s, d6, d7, bK, X, d8, aV, aW, bL, d9, aX, bM, ea int32
	var bN, eb, ec, bO, bP, bQ, bR, ed, ee, ef, eg, eh, ei, I, ej, ek int32
	var el, bS, bT, em, Y, en, bU, bV, l, w, eo, ep, bW, bX, eq, er int32
	var aq, es, et, eu, ev, ew, ex, ar, ey, ez, eA, eB, as, aY, aZ, a0 int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, bY, bZ, b0, eK, eL, b1, eM, eN int32
	var eO, eP, eQ, eR, eS, at, eT, eU, eV, b2, eW, au, eX, eY, eZ, J int32
	var e0, y, e1, e2, e3, e4, b3, e5, e6, a1, e7, b4, e8, a2, e9, fa int32
	var b5, K, fb, fc, b6, fd, fe, b7, b8, a3, ff, fg, z, fh, fi, fj int32
	var b9, fk, ca, a4, fl, cb, L, av, Z, fm, fn, fo, aa, fp, fq, fr int32
	var ab, x, N, fs, ft, aw, fu, fv, fw, ac, fx, cc, cd, O, q, ce int32
	var fy, cf, fz, a5, a6, fA, A, ad, fB, fC, fD, u, fE, fF, fG, fH int32
	var B, fI, fJ, fK, C, fL, fM, fN, ax, fO, fP, fQ, a7, fR, o, ay int32
	var az, P, t, fS, fT, fU, ae, aA, fV, cg, fW, fX, v, fY, fZ, f0 int32
	var f1, f2, f3, ch, f4, f5, a8, aB, f6, f7, f8, f9, ga, gb, gc, a9 int32
	var gd, ci, ge, gf, ba, gg, gh, cj, gi, ck, cl, gj, gk, gl, gm, gn int32
	var gp, cm, gq, gr, gs, gt, gu, gv, gw, aC, af, gx, cn, gy, gz, D int32
	var gA, gB, gC, gD, gE, gF, co, gG, gH, bb, aD, gI, gJ, gK, gL, gM int32
	var gN, gO, bc, gP, cp, gQ, gR, bd, gS, gT, cq, gU, cr, cs, gV, gW int32
	var gX, gY, gZ, g0, ct, g1, g2, g3, g4, g5, g6, ag, g7, g8, g9, aE int32
	var ha, hb, hc, hd, cu, be, cv, cw, cx, cy, he, bf, aF, bg, bh, bi int32
	var hf, cz, hg, hh, hi, hj, hk, bj, hl, hm, hn, ah, bk, cA, ho, hp int32
	var hq, hr, hs, ht, hu, bl, hv, hw, aG, cB, hx, cC, cD, hy, hz, hA int32
	var hB, bm, hC, cE, hD, hE, cF, cG, hF, hG, hH, hI, hJ, hK, bn, hL int32
	var hM, hN, hO, hP, e, f, g, h, i, j, hQ, hR, hS, hT, hU, hV int32
	var Q, hW, hX, hY int32
	_, _ = gh, gT
	R = 0
	cH = m.G1
	if cH == 2 {
		goto y
	}
	c = l0
	k = l1
	bo = R
	S = R
	bp = R
	n = R
z:
	cS = m.G1
	if cS == 2 {
		goto A
	}
	d = R
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	ai = bo
	p = bp
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	aH = ai
F:
	c3 = m.G1
	bt = 0
	if base.B2i32(c3 == bt)|base.B2i32(d == bt) != 0 {
		goto G
	}
	V = aH
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	am = V
f:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	Y = am
K:
	en = m.G1
	if en == 0 {
		goto L
	}
	bV = S
M:
	l = Y
	w = bV
g:
	eo = m.G1
	if eo == 0 {
		goto N
	}
	aq = k
O:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 2) != 0 {
		goto P
	}
	au = aq
Q:
	eX = m.G1
	if eX == 0 {
		goto R
	}
	L = au
	av = l
	Z = w
S:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	aa = av
U:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	fr = m.G1
	if fr == 0 {
		O = L
		q = aa
		ce = Z
		goto X
	}
	ab = L
	x = aa
	N = Z
b:
	fs = m.G1
	if fs == 0 {
		goto Y
	}
	aw = ab
Z:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	ac = aw
ab:
	fx = m.G1
	if fx == 0 {
		goto ac
	}
	cd = N
ad:
	O = ac
	q = x
	ce = cd
X:
	fy = m.G1
	if fy == 0 {
		goto ae
	}
	A = ce
	ad = n
af:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	u = O
ah:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	fG = m.G1
	if fG == 0 {
		goto ak
	}
	B = ad
al:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
	C = A
an:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
ap:
	fN = m.G1
	if fN == 0 {
		goto aq
	}
	ax = c
ar:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	a7 = ax
at:
	fR = m.G1
	if fR == 0 {
		be = a7
		cv = u
		cw = q
		cx = C
		cy = B
		goto au
	}
	o = a7
	ay = u
	az = q
	P = C
	t = B
c:
	fS = m.G1
	if fS == 0 {
		goto av
	}
	ae = ay
	aA = az
aw:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	v = aA
ay:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 12) != 0 {
		goto az
	}
aA:
	gu = m.G1
	if gu == 0 {
		goto aB
	}
	aC = ae
	af = P
aC:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 13) != 0 {
		goto aD
	}
	D = aC
aE:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 14) != 0 {
		goto aF
	}
aG:
	g5 = m.G1
	if g5 == 0 {
		goto aH
	}
	ag = af
aI:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(d == 15) != 0 {
		goto aJ
	}
	aE = o
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
aM:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(d == 16) != 0 {
		goto aN
	}
	cu = aE
aO:
	be = cu
	cv = D
	cw = v
	cx = ag
	cy = t
au:
	he = m.G1
	if he == 0 {
		goto aP
	}
	bf = be
	aF = cv
	bg = cw
	bh = cx
	bi = cy
h:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(d == 17) != 0 {
		goto aQ
	}
aR:
	hP = m.G1
	if hP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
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
	c = cM
	k = cR
	bo = cN
	S = cO
	bp = cP
	n = cQ
	goto z
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = j
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = i
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 24
	m.StepsLeft = b
	return 0
A:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto B
C:
	c0 = m.G0
	bq = c0 - 32
	m.G0 = bq
	ai = base.B2i32(k == 0)
	p = bq
	goto D
E:
	if ai != 0 {
		am = ai
		goto f
	}
	br = k & 3
	if br != 0 {
		am = br
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = base.B2i32(2 <= uint32(c2&31-5))
	if bs != 0 {
		aH = bs
		goto F
	}
	l = k
	w = S
	goto g
G:
	aI = 0
	c4 = m.G1
	if c4 == 2 {
		goto aT
	}
	aj = k
	ak = 5
	aJ = 25250757
	al = 3377
	aK = aI
	bu = aI
aU:
	df = m.G1
	if df != 0 {
		goto aV
	}
	T = 2
aW:
	dg = m.G1
	if dg == 2 {
		goto aX
	}
	aL = aI
aY:
	dn = m.G1
	bv = 0
	if base.B2i32(dn == bv)|base.B2i32(aL == bv) != 0 {
		goto aZ
	}
	r = aK
a0:
	dq = m.G1
	if dq == 0 {
		goto a1
	}
	aP = ak
	by = T
a2:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aL == 1) != 0 {
		goto a3
	}
a4:
	dw = m.G1
	if dw == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		e = c
		f = k
		g = aH
		h = S
		i = n
		j = 0
		goto a
	}
	V = bE
	goto H
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bD
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bB
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	bE = 0
	goto i
aT:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 24
	c8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	da = *(*int32)(unsafe.Add(a, uint32(F)+4))
	db = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+16))
	de = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aj = c9
	ak = da
	aJ = db
	al = dc
	aK = dd
	bu = de
	goto aU
aV:
	T = bu
	goto aW
aX:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aL = dm
	goto aY
aZ:
	aM = 0
	m.StepsLeft = b - 1
	do = Fn11064(m, aj, al, aM, aM)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		bA = ak
		bB = T
		bC = aK
		bD = aM
		goto j
	}
	r = do
	goto a0
a1:
	switch r - 2 {
	case 0, 8:
		bx = T
		goto a6
	default:
	}
	if r == 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = T
	aO = dr & 31
l:
	if aO != ak {
		goto a7
	}
	bx = r
a6:
	bE = bx
	goto i
a7:
	m.StepsLeft = b - 1
	dt = Fn10006(m, al)
	a = m.M
	b = m.StepsLeft
	aP = dt
	by = aN
	goto a2
k:
	bw = 1
	U = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(U) <= 5)&(int32(base.Ui32(int32(43))>>(uint(U)%32))&bw) == 0 {
		aN = U
		aO = r&bw | 20
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[58])))
	aN = U
	aO = ds
	goto l
a3:
	m.StepsLeft = b - 1
	Fn5148(m, aj, aJ, aP, r)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dv = m.G1
	if dv == bz {
		bA = aP
		bB = by
		bC = r
		bD = bz
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dI = base.B2i32(V != 2)
	if V != 2 {
		l = V
		w = dI
		goto g
	}
	bF = 2
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = base.B2i32(bG&31 == 6)
	if bG&31 == 6 {
		ab = k
		x = bF
		N = bH
		goto b
	}
	bf = c
	aF = k
	bg = bF
	bh = bH
	bi = n
	goto h
J:
	aQ = 0
	dK = m.G1
	if dK == 2 {
		goto a8
	}
	an = k
	ao = 5
	aR = 25250757
	ap = 3377
	aS = aQ
	bI = aQ
a9:
	dV = m.G1
	if dV != 0 {
		goto ba
	}
	W = 2
bb:
	dW = m.G1
	if dW == 2 {
		goto bc
	}
	aT = aQ
bd:
	d3 = m.G1
	bJ = 0
	if base.B2i32(d3 == bJ)|base.B2i32(aT == bJ) != 0 {
		goto be
	}
	s = aS
bf:
	d6 = m.G1
	if d6 == 0 {
		goto bg
	}
	aX = ao
	bM = W
bh:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aT == 1) != 0 {
		goto bi
	}
bj:
	ec = m.G1
	if ec == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = 1
	em = m.G1
	if em == bT {
		e = c
		f = k
		g = am
		h = S
		i = n
		j = bT
		goto a
	}
	Y = bS
	goto K
n:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bR
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bP
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	bS = 0
	goto m
a8:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(H)+20))
	an = dP
	ao = dQ
	aR = dR
	ap = dS
	aS = dT
	bI = dU
	goto a9
ba:
	W = bI
	goto bb
bc:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aT = d2
	goto bd
be:
	aU = 0
	m.StepsLeft = b - 1
	d4 = Fn11064(m, an, ap, aU, aU)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bO = ao
		bP = W
		bQ = aS
		bR = aU
		goto n
	}
	s = d4
	goto bf
bg:
	switch s - 2 {
	case 0, 8:
		bL = W
		goto bl
	default:
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	aV = W
	aW = d7 & 31
p:
	if aW != ao {
		goto bm
	}
	bL = s
bl:
	bS = bL
	goto m
bm:
	m.StepsLeft = b - 1
	d9 = Fn10006(m, ap)
	a = m.M
	b = m.StepsLeft
	aX = d9
	bM = aV
	goto bh
o:
	bK = 1
	X = base.I32_rotl(s, int32(31))
	if base.B2i32(uint32(X) <= 5)&(int32(base.Ui32(int32(43))>>(uint(X)%32))&bK) == 0 {
		aV = X
		aW = s&bK | 20
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[58])))
	aV = X
	aW = d8
	goto p
bi:
	m.StepsLeft = b - 1
	Fn5148(m, an, aR, aX, s)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eb = m.G1
	if eb == bN {
		bO = aX
		bP = bM
		bQ = s
		bR = bN
		goto n
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bU = base.B2i32(Y == 2)
	if Y == 2 {
		bf = c
		aF = k
		bg = Y
		bh = bU
		bi = n
		goto h
	}
	bV = bU
	goto M
N:
	ep = base.B2i32(l == 0)
	if l == 0 {
		ab = ep
		x = l
		N = w
		goto b
	}
	bW = l & 3
	if bW != 0 {
		ab = bW
		x = l
		N = w
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	eq = base.B2i32(bX&31 != 6)
	if bX&31 != 6 {
		ab = eq
		x = l
		N = w
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aq = er
	goto O
P:
	et = m.G1
	if et == 2 {
		goto bn
	}
	as = l
	aY = c
	aZ = aq
	a0 = 1
bo:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto bp
	}
	bY = 0
bq:
	if base.B2i32(eC == 0)|base.B2i32(bY == 0) != 0 {
		goto br
	}
	b1 = as
bs:
	eM = m.G1
	if eM == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eW = m.G1
	if eW == 1 {
		e = c
		f = aq
		g = l
		h = w
		i = n
		j = 2
		goto a
	}
	au = b2
	goto Q
bn:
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
	goto bo
bu:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = b0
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
	b2 = 0
	goto q
bp:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bY = eJ
	goto bq
br:
	bZ = 1
	b0 = 0
	m.StepsLeft = b - 1
	eK = Fn8791(m, as, aY, aZ, a0, bZ, b0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bZ {
		goto bu
	}
	b1 = eK
	goto bs
bt:
	b2 = b1
	goto q
R:
	eY = base.B2i32(au < 0)
	if au < 0 {
		o = c
		ay = eY
		az = l
		P = w
		t = n
		goto c
	}
	eZ = m.G0
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(eZ-16)+12)) = J
	e0 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	y = e0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if e1 != 0 {
		goto bw
	}
bx:
	e3 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4&2147418113 == 1717960705 {
		goto by
	}
	b3 = y + 28
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	e6 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(b3) < uint32(e5+e6<<2) {
		y = b3
		goto bv
	}
d:
	b7 = J + 68
bz:
	b8 = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if a3 == 0 {
		z = b8
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ff&126976 != 8192 {
		z = b8
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	z = fg
r:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fh&32 != 0 {
		goto bA
	}
	b9 = z + 36
	fk = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ca = b9
	a4 = b9 + fk<<2
bB:
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	L = cb
	av = fl - cb
	Z = a4
	goto S
s:
	b7 = K - 8
	goto bz
e:
	fb = *(*int32)(unsafe.Add(a, uint32(J - -64)))
	if fb == K {
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	b6 = 5
	if fc&b6 != b6 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K+4)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+1)))
	if fe&1 == 0 {
		goto s
	}
	goto d
by:
	fa = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(fa+4)))
	if b5 == 0 {
		goto d
	}
	K = b5
	goto e
bC:
	a1 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if e7&2 != 0 {
		K = a1
		goto e
	}
	b4 = a1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b4-4)))
	a2 = e8 & -4
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if e9&2 == 0 {
		b4 = a2
		goto bD
	}
	K = a2
	goto e
bw:
	e2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if e2 != 0 {
		goto bC
	}
	goto bx
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(z+44)))
	fj = *(*int32)(unsafe.Add(a, uint32(z+48)))
	ca = fi
	a4 = fj
	goto bB
T:
	m.StepsLeft = b - 1
	fn = Fn9641(m, c, L, av)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = L
		g = av
		h = Z
		i = n
		j = 3
		goto a
	}
	aa = fn
	goto U
V:
	m.StepsLeft = b - 1
	Fn9621(m, aa, c)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		e = c
		f = L
		g = aa
		h = Z
		i = n
		j = 4
		goto a
	}
	goto W
Y:
	ft = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aw = ft
	goto Z
aa:
	m.StepsLeft = b - 1
	fv = Fn9859(m, c, x, aw)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		e = c
		f = aw
		g = x
		h = N
		i = n
		j = 5
		goto a
	}
	ac = fv
	goto ab
ac:
	cc = base.B2i32(ac < 0)
	if ac < 0 {
		o = c
		ay = ac
		az = x
		P = cc
		t = n
		goto c
	}
	cd = cc
	goto ad
ae:
	cf = 12
	fz = *(*int32)(unsafe.Add(a, uint32(q+cf)))
	a5 = fz + O
	a6 = c + cf
	fA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fA < a5 {
		o = c
		ay = O
		az = q
		P = a5
		t = a6
		goto c
	}
	A = a5
	ad = a6
	goto af
ag:
	m.StepsLeft = b - 1
	fC = Fn9641(m, c, 0, O)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		e = c
		f = O
		g = q
		h = A
		i = ad
		j = 6
		goto a
	}
	u = fC
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9621(m, u, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		e = c
		f = u
		g = q
		h = A
		i = ad
		j = 7
		goto a
	}
	goto aj
ak:
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = fH - A
	goto al
am:
	m.StepsLeft = b - 1
	fJ = Fn9641(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		e = c
		f = u
		g = q
		h = A
		i = B
		j = 8
		goto a
	}
	C = fJ
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9621(m, C, c)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		e = c
		f = u
		g = q
		h = C
		i = B
		j = 9
		goto a
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = u
	ax = p + 16
	goto ar
as:
	m.StepsLeft = b - 1
	fP = Fn4012(m, 3, ax)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		e = ax
		f = u
		g = q
		h = C
		i = B
		j = 10
		goto a
	}
	a7 = fP
	goto at
av:
	fT = *(*int32)(unsafe.Add(a, _consts[3]))
	fU = *(*int32)(unsafe.Add(a, _consts[70]))
	ae = fT
	aA = fU
	goto aw
ax:
	cg = 0
	m.StepsLeft = b - 1
	fW = Fn9523(m, ae, cg, cg, aA)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = o
		f = ae
		g = aA
		h = P
		i = t
		j = 11
		goto a
	}
	v = fW
	goto ay
az:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	a8 = v
	aB = o
bF:
	f6 = m.G1
	if f6 == 2 {
		goto bG
	}
	a9 = 0
bH:
	gd = m.G1
	ci = 0
	if base.B2i32(gd == ci)|base.B2i32(a9 == ci) != 0 {
		goto bI
	}
	ba = aB
bJ:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(a9 == 1) != 0 {
		goto bK
	}
t:
	gt = m.G1
	if gt == 1 {
		e = o
		f = ae
		g = v
		h = P
		i = t
		j = 12
		goto a
	}
	goto aA
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	a8 = f4
	aB = f5
	goto bF
u:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cl
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a8
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ck
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	goto t
bG:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	a9 = gc
	goto bH
bI:
	m.StepsLeft = b - 1
	ge = Fn4607(m, aB)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		ck = aB
		cl = 0
		goto u
	}
	ba = ge
	goto bJ
bK:
	m.StepsLeft = b - 1
	gh = Fn4639(m, a8, ba)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gi = m.G1
	if gi == cj {
		ck = ba
		cl = cj
		goto u
	}
	goto t
aB:
	gv = *(*int32)(unsafe.Add(a, _consts[3]))
	gw = *(*int32)(unsafe.Add(a, _consts[70]))
	aC = gv
	af = gw
	goto aC
aD:
	cn = 0
	m.StepsLeft = b - 1
	gy = Fn9523(m, aC, cn, cn, af)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		e = o
		f = aC
		g = v
		h = af
		i = t
		j = 13
		goto a
	}
	D = gy
	goto aE
aF:
	gB = m.G1
	if gB == 2 {
		goto bL
	}
	bb = D
	aD = o
bM:
	gI = m.G1
	if gI == 2 {
		goto bN
	}
	bc = 0
bO:
	gP = m.G1
	cp = 0
	if base.B2i32(gP == cp)|base.B2i32(bc == cp) != 0 {
		goto bP
	}
	bd = aD
bQ:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bc == 1) != 0 {
		goto bR
	}
v:
	g4 = m.G1
	if g4 == 1 {
		e = o
		f = D
		g = v
		h = af
		i = t
		j = 14
		goto a
	}
	goto aG
bL:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 8
	gF = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(co)))
	gH = *(*int32)(unsafe.Add(a, uint32(co)+4))
	bb = gG
	aD = gH
	goto bM
w:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = cs
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = bb
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 8
	goto v
bN:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bc = gO
	goto bO
bP:
	m.StepsLeft = b - 1
	gQ = Fn4607(m, aD)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cr = aD
		cs = 0
		goto w
	}
	bd = gQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	gT = Fn4639(m, bb, bd)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gU = m.G1
	if gU == cq {
		cr = bd
		cs = cq
		goto w
	}
	goto v
aH:
	g6 = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = g6
	goto aI
aJ:
	m.StepsLeft = b - 1
	g8 = Fn9560(m, ag, o)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		e = o
		f = D
		g = v
		h = ag
		i = t
		j = 15
		goto a
	}
	aE = g8
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	goto aM
aN:
	m.StepsLeft = b - 1
	hc = Fn4012(m, 3, p)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		e = aE
		f = D
		g = v
		h = ag
		i = t
		j = 16
		goto a
	}
	cu = hc
	goto aO
aP:
	m.G0 = p + 32
	m.StepsLeft = b
	return be
aQ:
	cz = 0
	hg = m.G1
	if hg == 2 {
		goto bS
	}
	ah = aF
	bk = 6
	cA = cz
bT:
	ho = m.G1
	if ho == 2 {
		goto bU
	}
	bl = cz
bV:
	hv = m.G1
	hw = m.G1
	if hw != 0 {
		goto bW
	}
	aG = base.B2i32(ah != 10)
bX:
	if aG != 0 {
		goto bY
	}
	cB = 1
bZ:
	if cB != 0 {
		goto b0
	}
b1:
	hA = m.G1
	if hA == 0 {
		goto b2
	}
	bm = aG
b3:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bl == 1) != 0 {
		goto b4
	}
b5:
	hE = m.G1
	if hE == 0 {
		goto b6
	}
b7:
	hO = m.G1
	if hO == 1 {
		e = bf
		f = aF
		g = bg
		h = bh
		i = bi
		j = 17
		goto a
	}
	goto aR
bS:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(bj)))
	hm = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	ah = hl
	bk = hm
	cA = hn
	goto bT
x:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = cG
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ah
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cF
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	goto b7
bU:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	bl = hu
	goto bV
bW:
	aG = cA
	goto bX
bY:
	cB = hv
	goto bZ
b0:
	hx = m.G1
	cC = 0
	if base.B2i32(hx == cC)|base.B2i32(bl == cC) != 0 {
		goto b8
	}
b9:
	hz = m.G1
	if hz == 0 {
		goto ca
	}
	goto b1
b8:
	cD = 0
	m.StepsLeft = b - 1
	Fn5112(m, 25280999, cD)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		cF = aG
		cG = cD
		goto x
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	m.StepsLeft = b - 1
	hB = Fn5126(m, ah)
	a = m.M
	b = m.StepsLeft
	bm = hB
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5125(m, ah, bm, bk)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hD = m.G1
	if hD == cE {
		cF = bm
		cG = cE
		goto x
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dv, dw, dx, dy, dz, f, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, u, q, d, c, aQ, aR, aS, aT, aU, aV, aW int32
	var bM, bN, aX, dO, dP, dQ, dR, dS, dT, dU, e, dV, dW, bO, al, v int32
	var dX, dY, dZ, bP, aY, bQ, d0, d1, L, am, d2, aZ, d3, bR, a0, d4 int32
	var d5, d6, d7, d8, bS, d9, ea, H, bT, eb, ec, ed, ee, ef, eg, eh int32
	var a1, ei, bU, an, bV, ej, ao, ek, bW, el, em, a2, en, N, bX, eo int32
	var ep, a3, eq, er, bY, es, bZ, et, b0, b1, b2, eu, ev, ew, ex, ey int32
	var ez, b3, eA, eB, eC, a4, eD, b4, r, t, eE, eF, eG, O, eH, P int32
	var a5, b5, ap, Q, aq, eI, eJ, b6, eK, w, b7, eL, R, eM, eN, eO int32
	var eP, b8, a6, eQ, a7, S, T, x, eR, ar, eS, U, eT, eU, eV, a8 int32
	var eW, b9, ca, eX, cb, a9, ba, as, p, eY, eZ, V, at, e0, e1, e2 int32
	var y, e3, W, e4, cc, cd, e5, e6, bb, e7, bc, e8, e9, fa, fb, fc int32
	var ce, fd, fe, au, cf, ff, fg, fh, fi, fj, fk, fl, cg, fm, ch, z int32
	var ci, fn, fo, fp, cj, fq, fr, bd, fs, ck, ft, fu, fv, fw, fx, fy int32
	var fz, cl, fA, fB, fC, cm, fD, av, fE, cn, fF, fG, fH, fI, fJ, co int32
	var fK, fL, A, cp, fM, fN, fO, fP, fQ, fR, fS, cq, fT, fU, be, fV int32
	var fW, bf, fX, cr, cs, fY, fZ, ct, cu, f0, f1, f2, f3, f4, f5, f6 int32
	var cv, f7, f8, f9, cw, ga, bg, gb, s, cx, gc, gd, X, aw, ge, gf int32
	var gg, B, gh, gi, cy, cz, cA, gj, gk, bh, gl, bi, gm, gn, gp, gq int32
	var gr, cB, gs, gt, ax, cC, gu, gv, gw, gx, gy, gz, gA, cD, gB, cE int32
	var C, cF, gC, gD, gE, cG, gF, gG, bj, gH, cH, gI, gJ, gK, gL, gM int32
	var gN, gO, cI, gP, gQ, gR, cJ, gS, ay, gT, cK, gU, gV, gW, gX, gY int32
	var cL, gZ, g0, D, cM, g1, g2, g3, g4, g5, g6, g7, cN, g8, g9, bk int32
	var ha, hb, bl, hc, cO, cP, hd, he, cQ, cR, hf, hg, hh, hi, hj, hk int32
	var hl, cS, hm, hn, ho, cT, hp, bm, hq, E, cU, hr, I, hs, ht, hu int32
	var az, hv, hw, hx, hy, hz, bn, hA, hB, hC, Y, cV, cW, hD, hE, hF int32
	var hG, hH, hI, hJ, Z, hK, hL, cX, cY, F, cZ, aa, hM, hN, hO, c0 int32
	var hP, hQ, bo, hR, aA, hS, ab, hT, hU, c1, hV, aB, hW, c2, hX, aC int32
	var hY, hZ, h0, bp, h1, bq, h2, h3, h4, aD, aE, aF, h5, h6, h7, h8 int32
	var h9, ia, br, ib, ic, id, c3, ie, c4, aG, ig, ih, c5, ii, ij, aH int32
	var ik, il, im, in, io, bs, ip, iq, ir, ac, c6, c7, is, it, iu, iv int32
	var iw, ix, iy, ad, iz, iA, c8, c9, G, da, ae, iB, iC, iD, db, iE int32
	var iF, bt, iG, aI, iH, af, iI, iJ, dc, iK, aJ, iL, dd, iM, aK, iN int32
	var iO, iP, bu, iQ, bv, iR, iS, iT, aL, aM, aN, iU, iV, iW, iX, iY int32
	var iZ, bw, i0, i1, i2, de, i3, df, bx, i4, i5, J, ag, ah, ai, aj int32
	var ak, i6, dg, i7, i8, i9, ja, jb, by, jc, jd, je, aO, bz, bA, jf int32
	var jg, jh, ji, jj, jk, jl, bB, jm, dh, jn, jo, bC, jp, di, jq, jr int32
	var dj, dk, js, jt, ju, jv, jw, jx, bD, jy, jz, jA, jB, jC, bE, dl int32
	var dm, dn, do, dp, jD, bF, jE, dq, jF, jG, jH, jI, jJ, bG, jK, jL int32
	var jM, aP, bH, bI, jN, jO, jP, jQ, jR, jS, jT, bJ, jU, dr, jV, jW int32
	var bK, jX, ds, jY, jZ, dt, du, j0, j1, j2, j3, j4, j5, bL, j6, j7 int32
	var j8, j9, ka, g, h, i, j, k, l, n, kb, kc, kd, ke, kf, kg int32
	var o, kh, ki, kj int32
	K = 0
	dv = m.G1
	if dv == 2 {
		goto w
	}
	u = l0
	q = l1
	d = l2
	c = l3
	aQ = l4
	aR = l5
	aS = l6
	aT = l7
	aU = l8
	aV = l9
	aW = K
	bM = K
	bN = K
	aX = K
x:
	dO = m.G1
	if dO == 2 {
		goto y
	}
	e = K
z:
	dV = m.G1
	if dV == 0 {
		goto A
	}
	al = bM
	v = bN
B:
	dX = m.G1
	if dX == 0 {
		goto C
	}
	L = aW
	am = al
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	aZ = u
F:
	d3 = m.G1
	bR = 0
	if base.B2i32(d3 == bR)|base.B2i32(e == bR) != 0 {
		goto G
	}
	b4 = am
H:
	r = aZ
	t = b4
I:
	eE = m.G1
	if eE == 0 {
		goto J
	}
	O = L
K:
	eH = m.G1
	if eH == 0 {
		goto L
	}
	ap = q
	Q = O
	aq = t
M:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	w = r
O:
	b7 = 1
	eL = m.G1
	if eL != 0 {
		goto P
	}
	R = base.B2i32(w&b7 == 0)
Q:
	eM = m.G1
	if R|eM == 0 {
		a6 = w >> (uint(b7) % 32)
		goto R
	}
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	b8 = aq
T:
	a6 = b8
R:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	a7 = w
	S = R
	T = Q
	x = a6
f:
	eR = m.G1
	if eR != 0 {
		goto V
	}
	ar = base.B2i32(x == 2)
W:
	eS = m.G1
	if eS == 0 {
		goto X
	}
	U = ar
Y:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	a8 = x
aa:
	eW = m.G1
	if eW == 0 {
		a9 = U
		ba = S
		as = T
		p = a8
		goto g
	}
	b9 = U
	ca = a8
ab:
	eX = m.G1
	if eX == 0 {
		goto ac
	}
	cb = ca
ad:
	a9 = b9
	ba = S
	as = T
	p = cb
g:
	eY = m.G1
	if eY == 0 {
		goto ae
	}
	V = a9
	at = ba
af:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 4) != 0 {
		goto ag
	}
	y = at
ah:
	e3 = m.G1
	if e3 != 0 {
		goto ai
	}
	W = base.B2i32(y < 0)
aj:
	e4 = m.G1
	if W|e4 == 0 {
		goto ak
	}
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	av = y
am:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
	bg = av
ao:
	gb = m.G1
	if gb == 0 {
		goto ap
	}
aq:
	s = V
	cx = bg
ar:
	gc = m.G1
	if gc == 0 {
		goto as
	}
	X = cx
	aw = W
at:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	B = aw
av:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto aw
	}
	cy = base.B2i32(B < 0)
ax:
	if gh|cy == 0 {
		goto ay
	}
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 8) != 0 {
		goto az
	}
	ay = B
aA:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	bm = ay
aC:
	hq = m.G1
	if hq == 0 {
		goto aD
	}
aE:
	E = X
	cU = bm
aF:
	hr = m.G1
	if hr != 0 {
		goto aG
	}
	I = base.B2i32(s == 0)
aH:
	hs = m.G1
	if I|hs == 0 {
		goto aI
	}
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
	c4 = d
aK:
	aG = c4
aL:
	ig = m.G1
	ih = m.G1
	if ih != 0 {
		goto aM
	}
	c5 = base.B2i32(E == 0)
aN:
	if ig|c5 == 0 {
		goto aO
	}
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 11) != 0 {
		goto aP
	}
	df = c
aQ:
	bx = df
aR:
	i4 = m.G1
	if i4 == 0 {
		goto aS
	}
	J = s
	ag = E
	ah = aG
	ai = bx
	aj = I
	ak = p
d:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(e == 12) != 0 {
		goto aT
	}
aU:
	jC = m.G1
	if jC == 0 {
		goto aV
	}
	bE = J
	dl = ag
	dm = ah
	dn = ai
	do = aj
	dp = ak
aW:
	jD = m.G1
	if jD != 0 {
		goto aX
	}
	bF = bE + 1
aY:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 13) != 0 {
		goto aZ
	}
a0:
	ka = m.G1
	if ka == 0 {
		goto a1
	}
	m.StepsLeft = b
	return
w:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 56
	dz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = dA
	q = dN
	d = dB
	c = dC
	aQ = dD
	aR = dE
	aS = dF
	aT = dG
	aU = dH
	aV = dI
	aW = dJ
	bM = dK
	bN = dL
	aX = dM
	goto x
a:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = n
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = aX
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 56
	m.StepsLeft = b
	return
y:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	e = dU
	goto z
A:
	dW = m.G0
	bO = dW - 16
	m.G0 = bO
	al = base.B2i32(u <= 0)
	v = bO
	goto B
C:
	if al != 0 {
		J = u
		ag = q
		ah = d
		ai = c
		aj = aW
		ak = al
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u<<2+q-4)))
	dZ = m.G0
	bP = 16
	aY = dZ - bP
	m.G0 = aY
	m.StepsLeft = b - 1
	bQ = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bQ
	d0 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	m.StepsLeft = b - 1
	d1 = Fn10830(m, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = aY + bP
	L = d1
	am = dY
	goto D
E:
	if L == 0 {
		r = u
		t = 2
		goto I
	}
	aZ = u - 1
	goto F
G:
	a0 = 0
	d4 = m.G1
	if d4 == 2 {
		goto a2
	}
	H = am
	bT = a0
a3:
	eb = m.G1
	if eb == 2 {
		goto a4
	}
	a1 = a0
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
	an = bT
	bV = a0
a7:
	ej = m.G1
	if ej == 0 {
		goto a8
	}
	ao = an
a9:
	ek = m.G1
	bW = 0
	if base.B2i32(ek == bW)|base.B2i32(a1 == bW) != 0 {
		goto ba
	}
	a2 = H
bb:
	en = m.G1
	if en == 0 {
		goto bc
	}
	N = a2
	bX = ao
bd:
	eo = m.G1
	if eo == 0 {
		goto be
	}
	a3 = bX
bf:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(a1 == 1) != 0 {
		goto bg
	}
	bZ = N
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eD = m.G1
	if eD == 1 {
		g = aZ
		h = q
		i = d
		j = c
		k = L
		l = am
		n = 0
		goto a
	}
	b4 = a4
	goto H
a2:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	H = d9
	bT = ea
	goto a3
h:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = b2
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	a4 = 0
	goto e
a4:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	a1 = eh
	goto a5
a6:
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	an = bU
	bV = bU & 32768
	goto a7
a8:
	if bV != 0 {
		N = H
		bX = an
		goto bd
	}
	ao = int32(uint32(an)>>16) & 15
	goto a9
ba:
	m.StepsLeft = b - 1
	el = Fn6002(m, H, ao)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		b0 = H
		b1 = ao
		b2 = 0
		goto h
	}
	a2 = el
	goto bb
bc:
	a4 = a2
	goto e
be:
	ep = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a3 = ep
	goto bf
bg:
	m.StepsLeft = b - 1
	er = Fn6002(m, N, a3)
	a = m.M
	b = m.StepsLeft
	bY = 1
	es = m.G1
	if es == bY {
		b0 = N
		b1 = a3
		b2 = bY
		goto h
	}
	bZ = er
	goto bh
bi:
	a4 = bZ
	goto e
J:
	if uint32(r) < 2 {
		J = r
		ag = q
		ah = d
		ai = c
		aj = L
		ak = t
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	O = base.B2i32(r == 2)
	goto K
L:
	if O != 0 {
		a7 = r
		S = q
		T = O
		x = t
		goto f
	}
	if r != 3 {
		J = r
		ag = q
		ah = d
		ai = c
		aj = O
		ak = t
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+8)))
	a5 = base.B2i32(P == 2)
	if P == 2 {
		a7 = r
		S = P
		T = a5
		x = t
		goto f
	}
	b5 = base.B2i32(t != 2)
	if t != 2 {
		bE = r
		dl = P
		dm = d
		dn = c
		do = a5
		dp = b5
		goto aW
	}
	ap = P
	Q = a5
	aq = b5
	goto M
N:
	m.StepsLeft = b - 1
	eJ = Fn7673(m, ap)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eK = m.G1
	if eK == b6 {
		g = r
		h = ap
		i = d
		j = c
		k = Q
		l = aq
		n = b6
		goto a
	}
	w = eJ
	goto O
P:
	R = ap
	goto Q
S:
	m.StepsLeft = b - 1
	eO = Fn7453(m, w)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		g = w
		h = R
		i = d
		j = c
		k = Q
		l = aq
		n = 2
		goto a
	}
	b8 = eO
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	a9 = w
	ba = R
	as = Q
	p = a6
	goto g
V:
	ar = a7
	goto W
X:
	if ar != 0 {
		b9 = ar
		ca = x
		goto ab
	}
	U = v + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	eU = Fn10528(m, x, U, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		g = U
		h = S
		i = d
		j = c
		k = T
		l = x
		n = 3
		goto a
	}
	a8 = eU
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	cb = 0
	goto ad
ae:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	V = 0
	at = eZ
	goto af
ag:
	m.StepsLeft = b - 1
	e1 = Fn4605(m, at)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		g = V
		h = at
		i = d
		j = c
		k = as
		l = p
		n = 4
		goto a
	}
	y = e1
	goto ah
ai:
	W = as
	goto aj
ak:
	cc = 0
	if y < cc {
		bb = cc
		goto i
	}
	cd = y & 16777215
	e5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if e5 <= cd {
		bb = 0
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[9])))
	bb = e6
i:
	s = bb
	cx = y
	goto ar
al:
	bc = 0
	e8 = m.G1
	if e8 == 2 {
		goto bj
	}
	au = d
	cf = bc
bk:
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	cg = bc
bm:
	fm = m.G1
	if fm == 0 {
		goto bn
	}
	z = cf
	ci = bc
bo:
	fn = m.G1
	if fn == 0 {
		goto bp
	}
bq:
	fp = m.G1
	cj = 0
	if base.B2i32(fp == cj)|base.B2i32(cg == cj) != 0 {
		goto br
	}
	bd = z
bs:
	fs = m.G1
	if fs == 0 {
		goto bt
	}
bu:
	ck = bd
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fD = m.G1
	if fD == 1 {
		g = V
		h = y
		i = d
		j = c
		k = W
		l = p
		n = 5
		goto a
	}
	av = cm
	goto am
bj:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 8
	fc = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(ce)))
	fe = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	au = fd
	cf = fe
	goto bk
bx:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = au
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = z
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	cm = 0
	goto j
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cg = fl
	goto bm
bn:
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	z = ch
	ci = base.B2i32(ch == 0)
	goto bo
bp:
	if ci != 0 {
		goto k
	}
	if z&3 != 0 {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if fo&31 == 5 {
		ck = z
		goto bv
	}
k:
	goto bq
br:
	m.StepsLeft = b - 1
	fq = Fn7668(m, z, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bx
	}
	bd = fq
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	goto bu
bw:
	cm = ck
	goto j
an:
	cn = 0
	fF = m.G1
	if fF == 2 {
		goto by
	}
	A = av
	cp = cn
bz:
	fM = m.G1
	if fM == 2 {
		goto bA
	}
	cq = cn
bB:
	fT = m.G1
	if fT == 0 {
		goto bC
	}
	be = cp
bD:
	fV = m.G1
	if fV == 0 {
		goto bE
	}
	bf = be
bF:
	fX = m.G1
	cr = 0
	if base.B2i32(fX == cr)|base.B2i32(cq == cr) != 0 {
		goto bG
	}
	ct = A
bH:
	cu = ct
bI:
	f0 = m.G1
	if f0 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ga = m.G1
	if ga == 1 {
		g = V
		h = av
		i = d
		j = c
		k = W
		l = p
		n = 6
		goto a
	}
	bg = cw
	goto ao
by:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(co)))
	fL = *(*int32)(unsafe.Add(a, uint32(co)+4))
	A = fK
	cp = fL
	goto bz
bK:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = A
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = bf
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 8
	cw = 0
	goto l
bA:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cq = fS
	goto bB
bC:
	fU = *(*int32)(unsafe.Add(a, uint32(A)))
	be = base.B2i32(fU&18432 == 2048)
	goto bD
bE:
	if be != 0 {
		cu = A
		goto bI
	}
	m.StepsLeft = b - 1
	fW = Fn7625(m, A)
	a = m.M
	b = m.StepsLeft
	bf = fW
	goto bF
bG:
	cs = 1
	m.StepsLeft = b - 1
	fY = Fn9530(m, bf, A, cs)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cs {
		goto bK
	}
	ct = fY
	goto bH
bJ:
	cw = cu
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	goto aq
as:
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 0
	aw = gd
	goto at
au:
	m.StepsLeft = b - 1
	gf = Fn4605(m, aw)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		g = s
		h = X
		i = d
		j = c
		k = aw
		l = p
		n = 7
		goto a
	}
	B = gf
	goto av
aw:
	cy = aX
	goto ax
ay:
	cz = 0
	if B < cz {
		bh = cz
		goto m
	}
	cA = B & 16777215
	gj = *(*int32)(unsafe.Add(a, _consts[8]))
	if gj <= cA {
		bh = 0
		goto m
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cA<<4)+uint32(_consts[9])))
	bh = gk
m:
	E = bh
	cU = B
	goto aF
az:
	bi = 0
	gm = m.G1
	if gm == 2 {
		goto bL
	}
	ax = c
	cC = bi
bM:
	gu = m.G1
	if gu == 2 {
		goto bN
	}
	cD = bi
bO:
	gB = m.G1
	if gB == 0 {
		goto bP
	}
	C = cC
	cF = bi
bQ:
	gC = m.G1
	if gC == 0 {
		goto bR
	}
bS:
	gE = m.G1
	cG = 0
	if base.B2i32(gE == cG)|base.B2i32(cD == cG) != 0 {
		goto bT
	}
	bj = C
bU:
	gH = m.G1
	if gH == 0 {
		goto bV
	}
bW:
	cH = bj
bX:
	gI = m.G1
	if gI == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		g = s
		h = X
		i = d
		j = c
		k = B
		l = p
		n = 8
		goto a
	}
	ay = cJ
	goto aA
bL:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(cB)))
	gt = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ax = gs
	cC = gt
	goto bM
bZ:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ax
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = C
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cJ = 0
	goto n
bN:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cD = gA
	goto bO
bP:
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = cE
	cF = base.B2i32(cE == 0)
	goto bQ
bR:
	if cF != 0 {
		goto o
	}
	if C&3 != 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(C)))
	if gD&31 == 5 {
		cH = C
		goto bX
	}
o:
	goto bS
bT:
	m.StepsLeft = b - 1
	gF = Fn7668(m, C, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bZ
	}
	bj = gF
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj
	goto bW
bY:
	cJ = cH
	goto n
aB:
	cK = 0
	gU = m.G1
	if gU == 2 {
		goto b0
	}
	D = ay
	cM = cK
b1:
	g1 = m.G1
	if g1 == 2 {
		goto b2
	}
	cN = cK
b3:
	g8 = m.G1
	if g8 == 0 {
		goto b4
	}
	bk = cM
b5:
	ha = m.G1
	if ha == 0 {
		goto b6
	}
	bl = bk
b7:
	hc = m.G1
	cO = 0
	if base.B2i32(hc == cO)|base.B2i32(cN == cO) != 0 {
		goto b8
	}
	cQ = D
b9:
	cR = cQ
ca:
	hf = m.G1
	if hf == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hp = m.G1
	if hp == 1 {
		g = s
		h = X
		i = d
		j = c
		k = ay
		l = p
		n = 9
		goto a
	}
	bm = cT
	goto aC
b0:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 8
	gY = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	D = gZ
	cM = g0
	goto b1
cc:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = 0
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = D
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = bl
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 8
	cT = 0
	goto p
b2:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cN = g7
	goto b3
b4:
	g9 = *(*int32)(unsafe.Add(a, uint32(D)))
	bk = base.B2i32(g9&18432 == 2048)
	goto b5
b6:
	if bk != 0 {
		cR = D
		goto ca
	}
	m.StepsLeft = b - 1
	hb = Fn7625(m, D)
	a = m.M
	b = m.StepsLeft
	bl = hb
	goto b7
b8:
	cP = 1
	m.StepsLeft = b - 1
	hd = Fn9530(m, bl, D, cP)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == cP {
		goto cc
	}
	cQ = hd
	goto b9
cb:
	cT = cR
	goto p
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	goto aE
aG:
	I = cU
	goto aH
aI:
	ht = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aG = ht
	goto aL
aJ:
	az = 0
	hv = m.G1
	if hv == 2 {
		goto cd
	}
	Y = d
	cV = az
	cW = az
ce:
	hD = m.G1
	if hD == 2 {
		goto cf
	}
	Z = az
cg:
	hK = m.G1
	if hK == 0 {
		goto ch
	}
	F = cV
	cZ = az
	aa = cW
ci:
	hM = m.G1
	if hM == 0 {
		goto cj
	}
ck:
	hO = m.G1
	c0 = 0
	if base.B2i32(hO == c0)|base.B2i32(Z == c0) != 0 {
		goto cl
	}
	bo = F
cm:
	hR = m.G1
	if hR == 0 {
		goto cn
	}
co:
	aA = bo
cp:
	hS = m.G1
	if hS != 0 {
		goto cq
	}
	ab = aa + 12
cr:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(Z == 1) != 0 {
		goto cs
	}
	aB = aA
ct:
	hW = m.G1
	if hW == 0 {
		goto cu
	}
	aC = aB
cv:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(Z == 2) != 0 {
		goto cw
	}
cx:
	h0 = m.G1
	if h0 == 0 {
		goto cy
	}
	bp = aC
cz:
	h1 = m.G1
	if h1 == 0 {
		goto cA
	}
	bq = bp
cB:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(Z == 3) != 0 {
		goto cC
	}
cD:
	h4 = m.G1
	if h4 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ie = m.G1
	if ie == 1 {
		g = s
		h = E
		i = d
		j = c
		k = I
		l = p
		n = 10
		goto a
	}
	c4 = c3
	goto aK
cd:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 12
	hz = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bn)))
	hB = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	Y = hA
	cV = hB
	cW = hC
	goto ce
b:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = aF
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aD
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aa
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	c3 = 0
	goto q
cf:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	Z = hJ
	goto cg
ch:
	hL = m.G0
	cX = hL - 16
	m.G0 = cX
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	F = cY
	cZ = base.B2i32(cY == 0)
	aa = cX
	goto ci
cj:
	if cZ != 0 {
		goto r
	}
	if F&3 != 0 {
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(F)))
	if hN&31 == 5 {
		aA = F
		goto cp
	}
r:
	goto ck
cl:
	m.StepsLeft = b - 1
	hP = Fn7668(m, F, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		aD = Y
		aE = F
		aF = 0
		goto b
	}
	bo = hP
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	goto co
cq:
	ab = Y
	goto cr
cs:
	m.StepsLeft = b - 1
	hU = Fn9628(m, aA, ab)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	hV = m.G1
	if hV == c1 {
		aD = ab
		aE = aA
		aF = c1
		goto b
	}
	aB = hU
	goto ct
cu:
	if aB != 0 {
		bp = aB
		goto cz
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[19]))
	hX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if hX != 0 {
		bq = c2
		goto cB
	}
	aC = c2
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5082(m, aC, 25258124, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aD = ab
		aE = aC
		aF = 2
		goto b
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.G0 = aa + 16
	c3 = bp
	goto q
cC:
	m.StepsLeft = b - 1
	Fn5082(m, bq, 25221094, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		aD = ab
		aE = bq
		aF = 3
		goto b
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	c5 = I
	goto aN
aO:
	ii = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bx = ii
	goto aR
aP:
	aH = 0
	ik = m.G1
	if ik == 2 {
		goto cF
	}
	ac = c
	c6 = aH
	c7 = aH
cG:
	is = m.G1
	if is == 2 {
		goto cH
	}
	ad = aH
cI:
	iz = m.G1
	if iz == 0 {
		goto cJ
	}
	G = c6
	da = aH
	ae = c7
cK:
	iB = m.G1
	if iB == 0 {
		goto cL
	}
cM:
	iD = m.G1
	db = 0
	if base.B2i32(iD == db)|base.B2i32(ad == db) != 0 {
		goto cN
	}
	bt = G
cO:
	iG = m.G1
	if iG == 0 {
		goto cP
	}
cQ:
	aI = bt
cR:
	iH = m.G1
	if iH != 0 {
		goto cS
	}
	af = ae + 12
cT:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(ad == 1) != 0 {
		goto cU
	}
	aJ = aI
cV:
	iL = m.G1
	if iL == 0 {
		goto cW
	}
	aK = aJ
cX:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(ad == 2) != 0 {
		goto cY
	}
cZ:
	iP = m.G1
	if iP == 0 {
		goto c0
	}
	bu = aK
c1:
	iQ = m.G1
	if iQ == 0 {
		goto c2
	}
	bv = bu
c3:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(ad == 3) != 0 {
		goto c4
	}
c5:
	iT = m.G1
	if iT == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i3 = m.G1
	if i3 == 1 {
		g = s
		h = E
		i = aG
		j = c
		k = I
		l = p
		n = 11
		goto a
	}
	df = de
	goto aQ
cF:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 12
	io = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(bs)))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ac = ip
	c6 = iq
	c7 = ir
	goto cG
c:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aN
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aL
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = ae
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 12
	de = 0
	goto s
cH:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	ad = iy
	goto cI
cJ:
	iA = m.G0
	c8 = iA - 16
	m.G0 = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	G = c9
	da = base.B2i32(c9 == 0)
	ae = c8
	goto cK
cL:
	if da != 0 {
		goto t
	}
	if G&3 != 0 {
		goto t
	}
	iC = *(*int32)(unsafe.Add(a, uint32(G)))
	if iC&31 == 5 {
		aI = G
		goto cR
	}
t:
	goto cM
cN:
	m.StepsLeft = b - 1
	iE = Fn7668(m, G, 5, 25250757, 3377)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		aL = ac
		aM = G
		aN = 0
		goto c
	}
	bt = iE
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bt
	goto cQ
cS:
	af = ac
	goto cT
cU:
	m.StepsLeft = b - 1
	iJ = Fn9628(m, aI, af)
	a = m.M
	b = m.StepsLeft
	dc = 1
	iK = m.G1
	if iK == dc {
		aL = af
		aM = aI
		aN = dc
		goto c
	}
	aJ = iJ
	goto cV
cW:
	if aJ != 0 {
		bu = aJ
		goto c1
	}
	dd = *(*int32)(unsafe.Add(a, _consts[19]))
	iM = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if iM != 0 {
		bv = dd
		goto c3
	}
	aK = dd
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5082(m, aK, 25258124, 0)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		aL = af
		aM = aK
		aN = 2
		goto c
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.G0 = ae + 16
	de = bu
	goto s
c4:
	m.StepsLeft = b - 1
	Fn5082(m, bv, 25221094, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		aL = af
		aM = bv
		aN = 3
		goto c
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aG
	*(*int32)(unsafe.Add(a, uint32(aS))) = s
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	i5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(aV))) = i5
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx
	*(*int32)(unsafe.Add(a, uint32(aT))) = E
	m.G0 = v + 16
	m.StepsLeft = b
	return
aT:
	dg = 2
	i7 = m.G1
	if i7 == dg {
		goto c7
	}
	aO = J
	bz = dg
	bA = 3
c8:
	jf = m.G1
	if jf == 2 {
		goto c9
	}
	bB = 0
da:
	jm = m.G1
	dh = 0
	if base.B2i32(jm == dh)|base.B2i32(bB == dh) != 0 {
		goto db
	}
	bC = aO
dc:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(bB == 1) != 0 {
		goto dd
	}
de:
	jr = m.G1
	if jr == 0 {
		goto df
	}
dg:
	jB = m.G1
	if jB == 1 {
		g = J
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 12
		goto a
	}
	goto aU
c7:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 12
	jb = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(by)))
	jd = *(*int32)(unsafe.Add(a, uint32(by)+4))
	je = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aO = jc
	bz = jd
	bA = je
	goto c8
u:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = dk
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dj
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bA
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 12
	goto dg
c9:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	bB = jl
	goto da
db:
	m.StepsLeft = b - 1
	jn = Fn10850(m, aO, bz, bA)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		dj = aO
		dk = 0
		goto u
	}
	bC = jn
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn5256(m, bC)
	a = m.M
	b = m.StepsLeft
	di = 1
	jq = m.G1
	if jq == di {
		dj = bC
		dk = di
		goto u
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bF = bE
	goto aY
aZ:
	dq = 2
	jF = m.G1
	if jF == dq {
		goto dh
	}
	aP = bF
	bH = dq
	bI = 3
di:
	jN = m.G1
	if jN == 2 {
		goto dj
	}
	bJ = 0
dk:
	jU = m.G1
	dr = 0
	if base.B2i32(jU == dr)|base.B2i32(bJ == dr) != 0 {
		goto dl
	}
	bK = aP
dm:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bJ == 1) != 0 {
		goto dn
	}
do:
	jZ = m.G1
	if jZ == 0 {
		goto dp
	}
dq:
	j9 = m.G1
	if j9 == 1 {
		g = bF
		h = dl
		i = dm
		j = dn
		k = do
		l = dp
		n = 13
		goto a
	}
	goto a0
dh:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 12
	jJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(bG)))
	jL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aP = jK
	bH = jL
	bI = jM
	goto di
v:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = du
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dt
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 12
	goto dq
dj:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	bJ = jT
	goto dk
dl:
	m.StepsLeft = b - 1
	jV = Fn10850(m, aP, bH, bI)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		dt = aP
		du = 0
		goto v
	}
	bK = jV
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn5256(m, bK)
	a = m.M
	b = m.StepsLeft
	ds = 1
	jY = m.G1
	if jY == ds {
		dt = bK
		du = ds
		goto v
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bL, bM, bN, bO, bP, e, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, aW, J, W, X, Y, Z, K, aX, aA, aY, L, aa int32
	var aZ, b3, b4, b5, b6, b7, b8, b9, i, ca, cb, a0, cc, cd, aB, ce int32
	var cf, cg, a1, aC, a2, ch, ci, N, O, n, j, aD, cj, ck, c, cl int32
	var a3, cm, cn, h, co, a4, P, a5, a6, aE, aF, ab, cp, a7, aG, d int32
	var aH, ac, k, cq, cr, a8, cs, f, ct, ad, cu, ae, aI, a9, cv, ba int32
	var cw, af, aJ, cx, cy, cz, o, cA, cB, bb, cC, cD, Q, R, cE, cF int32
	var cG, ag, cH, bc, S, A, B, cI, cJ, ah, cK, aK, aL, bd, be, aM int32
	var C, cL, aN, cM, cN, cO, cP, cQ, bf, cR, cS, bg, bh, cT, cU, cV int32
	var cW, cX, cY, cZ, bi, c0, c1, bj, c2, ai, aj, c3, c4, bk, ak, c5 int32
	var bl, c6, c7, bm, aO, c8, c9, da, db, dc, dd, de, bn, df, dg, dh int32
	var bo, di, p, dj, dk, bp, dl, bq, D, al, dm, am, dn, do, an, T int32
	var U, dp, dq, dr, ao, ds, br, dt, bs, bt, ap, E, aq, ar, du, bu int32
	var bv, bw, bx, aP, as, at, au, av, dv, aQ, aR, by, bz, dw, bA, z int32
	var aw, ax, ay, F, dx, aS, V, G, H, I, dy, bB, dz, dA, dB, aT int32
	var dC, az, dD, dE, dF, bC, aU, dG, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var dH, dI, aV, dJ, dK, dL, q, r, s, t, u, v, w, x, y, dM int32
	var dN, dO, dP, dQ, dR, g, dS, dT, dU int32
	l = 0
	bL = m.G1
	if bL == 2 {
		goto k
	}
	aW = l0
	J = l1
	W = l2
	X = l3
	Y = l4
	Z = l
	K = l
	aX = l
	aA = l
	aY = l
	L = l
	aa = l
	aZ = l
l:
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	i = l
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	N = aW
	O = J
	n = aX
	j = aY
	aD = aZ
p:
	cj = m.G1
	if cj == 0 {
		goto q
	}
	c = aA
r:
	cl = m.G1
	a3 = 0
	if base.B2i32(cl == a3)|base.B2i32(i == a3) != 0 {
		goto s
	}
	h = aa
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	aE = N
	aF = O
	ab = Z
v:
	cp = m.G1
	if ab != 0 {
		goto w
	}
	a7 = 1
x:
	if a7 == 0 {
		z = aE
		aw = aF
		ax = ab
		ay = K
		F = L
		goto d
	}
	aG = aE
	d = aF
	aH = ab
	ac = K
	k = L
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	f = aH
A:
	ct = m.G1
	if ct != 0 {
		goto B
	}
	ad = base.B2i32(f == 0)
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	af = ad
	aJ = ac
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	o = af
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	Q = f
	R = aJ
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	ag = o
K:
	cH = m.G1
	if ag != 0 {
		goto L
	}
	bc = 1
M:
	if bc == 0 {
		z = ag
		aw = d
		ax = Q
		ay = R
		F = k
		goto d
	}
	S = ag
	A = Q
	B = R
b:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	ah = S
O:
	cK = m.G1
	if cK == 0 {
		goto P
	}
	aM = ah
	C = B
Q:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	p = aM
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	D = A
	al = k
U:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	an = p
	T = C
	U = al
W:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	ao = an
Y:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
	bs = ao
	bt = D
aa:
	ap = bs
	E = bt
	aq = T
	ar = U
e:
	du = m.G1
	if du != 0 {
		goto ab
	}
	bu = d + 16
	if E != 0 {
		goto ac
	}
	bv = bu
ad:
	bw = bu
	bx = bv
ae:
	aP = bw
	as = E
	at = aq
	au = ar
	av = bx
f:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	by = aP
	bz = av
ag:
	dw = m.G1
	if dw != 0 {
		goto ah
	}
	bA = 0
ai:
	z = bA
	aw = bz
	ax = as
	ay = at
	F = au
d:
	dx = m.G1
	if dx == 0 {
		goto aj
	}
	V = aw
	G = ax
	H = ay
	I = j
ak:
	dy = m.G1
	if z != 0 {
		goto al
	}
	bB = 1
am:
	if bB != 0 {
		goto an
	}
	az = V
ao:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
	bC = az
aq:
	aU = bC
ar:
	dG = m.G1
	if dG == 0 {
		goto as
	}
	bD = z
	bE = aU
	bF = G
	bG = H
	bH = c
	bI = I
	bJ = F
	bK = h
at:
	dH = m.G1
	if dH == 0 {
		goto au
	}
	aV = bD
av:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
ax:
	dL = m.G1
	if dL == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 52
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = bQ
	J = b2
	W = bR
	X = bS
	Y = bT
	Z = bU
	K = bV
	aX = bW
	aA = bX
	aY = bY
	L = bZ
	aa = b0
	aZ = b1
	goto l
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = y
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aD
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 52
	m.StepsLeft = b
	return 0
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	i = b9
	goto n
o:
	cb = m.G0
	a0 = cb - 16
	m.G0 = a0
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cc&32 != 0 {
		goto az
	}
	cd = *(*int32)(unsafe.Add(a, uint32(J+20)))
	aB = cd
aA:
	ce = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	cg = m.G0
	a1 = 16
	aC = cg - a1
	m.G0 = aC
	m.StepsLeft = b - 1
	a2 = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a2
	ch = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	ci = Fn10830(m, ch)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + a1
	N = base.B2i32(W <= 0)
	O = cf
	n = a0
	j = ce
	aD = ci
	goto p
az:
	aB = J + 12
	goto aA
q:
	if N != 0 {
		bD = N
		bE = O
		bF = Z
		bG = K
		bH = aA
		bI = j
		bJ = L
		bK = aa
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	c = ck
	goto r
s:
	m.StepsLeft = b - 1
	cm = Fn9986(m, O)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		q = N
		r = O
		s = Z
		t = K
		u = c
		v = j
		w = L
		x = aa
		y = 0
		goto a
	}
	h = cm
	goto t
u:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	P = c + 4
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	a6 = 0
	aE = a6
	aF = a5
	ab = base.B2i32(a5 == a6)
	goto v
g:
	switch c {
	case 0:
		P = 28510580
		goto c
	default:
	case 2:
		goto aB
	case 6:
		goto aC
	}
	if c&1 != 0 {
		goto aD
	}
	a4 = 28512092
aE:
	P = a4
	goto c
aC:
	P = 28510576
	goto c
aB:
	P = 28510572
	goto c
aD:
	a4 = 28510508
	goto aE
w:
	a7 = cp
	goto x
z:
	m.StepsLeft = b - 1
	cr = Fn10875(m, d, h, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cs = m.G1
	if cs == a8 {
		q = aG
		r = d
		s = aH
		t = ac
		u = c
		v = j
		w = k
		x = h
		y = a8
		goto a
	}
	f = cr
	goto A
B:
	ad = aG
	goto C
D:
	if ad != 0 {
		S = ad
		A = f
		B = ac
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aI = base.B2i32(ae == 0)
	if ae == 0 {
		S = ae
		A = f
		B = aI
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cv = base.B2i32(a9&15 == 7)
	if a9&15 == 7 {
		S = cv
		A = f
		B = aI
		goto b
	}
	ba = 4
	cw = *(*int32)(unsafe.Add(a, uint32(f+ba)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cw
	af = n + ba
	aJ = aI
	goto E
F:
	m.StepsLeft = b - 1
	cy = Fn11008(m, j, f, af)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = af
		r = d
		s = f
		t = aJ
		u = c
		v = j
		w = k
		x = h
		y = 2
		goto a
	}
	o = cy
	goto G
H:
	cB = base.B2i32(o == 0)
	if o == 0 {
		S = o
		A = f
		B = cB
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bb != 0 {
		z = o
		aw = d
		ax = f
		ay = bb
		F = k
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Q = cD
	R = cC
	goto I
J:
	m.StepsLeft = b - 1
	cF = Fn10888(m, o, Q, R)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		q = o
		r = d
		s = Q
		t = R
		u = c
		v = j
		w = k
		x = h
		y = 3
		goto a
	}
	ag = cF
	goto K
L:
	bc = cH
	goto M
N:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ah = base.B2i32(cJ&1 == 0)
	goto O
P:
	if ah == 0 {
		goto aF
	}
	bd = ah
	be = B
aG:
	aP = bd
	as = A
	at = be
	au = k
	av = d + 16
	goto f
aH:
	aM = aL
	C = aK
	goto Q
aF:
	aK = d + 96
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		goto aH
	}
	bd = aL
	be = aK
	goto aG
R:
	aN = 0
	cM = m.G1
	if cM == 2 {
		goto aI
	}
	bg = aN
	bh = aN
aJ:
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	bi = aN
aL:
	c0 = m.G1
	if c0 == 0 {
		goto aM
	}
	ai = bg
	aj = bh
aN:
	c3 = m.G1
	if c3 == 0 {
		goto aO
	}
	ak = ai
aP:
	c5 = m.G1
	bl = 0
	if base.B2i32(c5 == bl)|base.B2i32(bi == bl) != 0 {
		goto aQ
	}
	bm = ak
aR:
	aO = bm
h:
	c8 = m.G1
	if c8 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		q = aM
		r = d
		s = A
		t = C
		u = c
		v = j
		w = k
		x = h
		y = 4
		goto a
	}
	p = bo
	goto S
aI:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	cS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = cR
	bh = cS
	goto aJ
aT:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bo = 0
	goto i
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bi = cZ
	goto aL
aM:
	c1 = m.G0
	bj = c1 - 16
	m.G0 = bj
	c2 = *(*int32)(unsafe.Add(a, _consts[52]))
	ai = c2
	aj = bj
	goto aN
aO:
	if ai == 0 {
		goto aU
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c4 == 0 {
		aO = ai
		goto h
	}
	m.StepsLeft = b - 1
	bk = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bk
	ak = bk
	goto aP
aU:
	aO = 28494704
	goto h
aQ:
	m.StepsLeft = b - 1
	c6 = Fn11197(m, ak)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aT
	}
	bm = c6
	goto aR
aS:
	m.G0 = aj + 16
	bo = aO
	goto i
T:
	if p == 0 {
		goto j
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if dk != 0 {
		goto j
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if bp == 0 {
		aP = p
		as = bp
		at = C
		au = k
		av = d + 16
		goto f
	}
j:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bq = 0
	D = bq
	al = base.B2i32(dl&1 == bq)
	goto U
V:
	if al != 0 {
		ap = p
		E = D
		aq = C
		ar = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	dn = base.B2i32(am == 0)
	if am == 0 {
		ap = p
		E = D
		aq = am
		ar = dn
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	an = do
	T = am
	U = n + 8
	goto W
X:
	m.StepsLeft = b - 1
	dq = Fn9433(m, T, an, U)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = an
		r = d
		s = D
		t = T
		u = c
		v = j
		w = U
		x = h
		y = 5
		goto a
	}
	ao = dq
	goto Y
Z:
	br = base.B2i32(ao == 0)
	if ao == 0 {
		ap = br
		E = D
		aq = T
		ar = U
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bs = br
	bt = dt
	goto aa
ab:
	bw = ap
	bx = d
	goto ae
ac:
	bv = E
	goto ad
af:
	aQ = av + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 0 {
		aG = aQ
		d = aR
		aH = as
		ac = at
		k = au
		goto y
	}
	by = aQ
	bz = aR
	goto ag
ah:
	bA = by
	goto ai
aj:
	aS = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aS
	if Y != 2 {
		goto aV
	}
aW:
	V = aS
	G = W - 1
	H = base.B2i32(aD != 0)
	I = X + 4
	goto ak
aV:
	*(*int32)(unsafe.Add(a, uint32(aS+80))) = Y
	goto aW
al:
	bB = dy
	goto am
an:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 6) != 0 {
		goto aX
	}
	aT = V
aY:
	dC = m.G1
	if dC == 0 {
		aU = aT
		goto ar
	}
	az = aT
	goto ao
aX:
	m.StepsLeft = b - 1
	dA = Fn10987(m, V, c, h, G, I, 0, H)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		q = z
		r = V
		s = G
		t = H
		u = c
		v = I
		w = F
		x = h
		y = 6
		goto a
	}
	aT = dA
	goto aY
ap:
	m.StepsLeft = b - 1
	dE = Fn10908(m, az, c, h, G, I, z, H)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		q = z
		r = az
		s = G
		t = H
		u = c
		v = I
		w = F
		x = h
		y = 7
		goto a
	}
	bC = dE
	goto aq
as:
	m.G0 = n + 16
	m.StepsLeft = b
	return aU
au:
	dI = *(*int32)(unsafe.Add(a, _consts[19]))
	aV = dI
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5082(m, aV, 25235333, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		q = aV
		r = bE
		s = bF
		t = bG
		u = bH
		v = bI
		w = bJ
		x = bK
		y = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ct, cu, cv, cw, cx, e, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, p, i, q, d, be, bf, bg, bh, bi, bj, g, cJ, cK, cL int32
	var cM, cN, cO, cP, k, cQ, cR, h, cS, az, bk, bl, bm, aA, bn, cT int32
	var bo, cU, aB, c, aC, S, ae, I, l, cV, bp, cW, cX, r, cY, cZ int32
	var bq, c0, c1, c2, c3, c4, br, c5, c6, af, bs, c7, c8, aD, c9, da int32
	var db, dc, dd, de, df, dg, bt, dh, di, bu, dj, dk, dl, dm, dn, do int32
	var dp, bv, dq, dr, ds, bw, bx, dt, T, du, aE, by, ag, aF, ah, s int32
	var dv, ai, bz, dw, aG, bA, bB, J, aH, bC, dx, t, K, L, N, dy int32
	var bD, aj, aI, aJ, ak, al, dz, dA, dB, am, dC, dD, dE, aK, aL, u int32
	var v, U, V, dF, dG, n, dH, W, dI, dJ, dK, dL, dM, an, dN, dO int32
	var dP, dQ, X, bE, bF, bG, dR, dS, dT, dU, dV, dW, dX, bH, dY, dZ int32
	var bI, bJ, bK, bL, d0, bM, bN, bO, d1, d2, d3, aM, bP, aN, aO, aP int32
	var bQ, bR, aQ, d4, bS, d5, d6, d7, d8, d9, ea, eb, ec, ao, ed, ee int32
	var ef, bT, eg, Y, eh, bU, ap, ei, aR, bV, ej, bW, bX, bY, aq, aS int32
	var aT, O, o, Z, ek, P, aa, bZ, Q, el, em, en, ar, eo, ep, eq int32
	var as, er, es, at, et, eu, ev, b0, aU, ew, b1, aV, ex, ey, ez, eA int32
	var b2, b3, ab, eB, b4, b5, b6, b7, b8, b9, eC, aW, eD, ca, cb, cc int32
	var cd, ce, cf, aX, R, aY, cg, ch, ci, cj, eE, eF, aZ, eG, ck, a0 int32
	var a1, cl, eH, ac, eI, eJ, au, eK, eL, a2, a3, av, aw, w, ax, a4 int32
	var a5, a6, a7, eM, eN, a8, eO, cm, a9, ba, cn, eP, ad, eQ, eR, ay int32
	var eS, eT, bb, eU, eV, eW, eX, eY, eZ, e0, e1, bc, e2, e3, e4, e5 int32
	var e6, e7, e8, co, e9, cp, fa, bd, fb, cq, cr, fc, fd, fe, ff, fg int32
	var fh, fi, cs, fj, fk, fl, fm, fn, fo, fp, x, y, z, A, B, C int32
	var D, E, F, G, H, fq, fr, fs, ft, fu, fv, f, fw, fx, fy int32
	j = 0
	ct = m.G1
	if ct == 2 {
		goto j
	}
	p = l0
	i = l1
	q = l2
	d = l3
	be = j
	bf = j
	bg = j
	bh = j
	bi = j
	bj = j
	g = j
k:
	cJ = m.G1
	if cJ == 2 {
		goto l
	}
	k = j
m:
	cQ = m.G1
	if cQ == 0 {
		goto n
	}
	c = be
	aC = bf
	S = bg
	ae = bh
	I = bi
	l = bj
o:
	cV = m.G1
	bp = 0
	if base.B2i32(cV == bp)|base.B2i32(k == bp) != 0 {
		goto p
	}
	r = aC
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
s:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	T = ae
u:
	du = m.G1
	if du == 0 {
		goto v
	}
	aj = q
	aI = r
	aJ = S
	ak = T
	al = I
w:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	am = p
y:
	dC = m.G1
	if dC == 0 {
		goto z
	}
	aK = am
	aL = aj
	u = aI
	v = aJ
	U = ak
	V = al
A:
	dF = m.G1
	if dF == 0 {
		goto B
	}
	n = d
C:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	Y = aL
E:
	eh = m.G1
	if eh == 0 {
		goto F
	}
	aq = aK
	aS = i
	aT = Y
	O = U
	o = V
	Z = l
G:
	ek = m.G1
	if ek == 0 {
		goto H
	}
	P = aS
	aa = g
I:
	bZ = aq
	Q = aT
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto K
	}
	ar = bZ
L:
	eo = m.G1
	if eo == 0 {
		goto M
	}
	as = ar
N:
	er = m.G1
	if er == 0 {
		goto O
	}
	at = as
P:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
	b0 = at
R:
	aU = b0
S:
	ew = m.G1
	if ew == 0 {
		goto T
	}
	aV = aU
U:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	b2 = Q
Y:
	b3 = aV
	ab = b2
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	b5 = b3
ab:
	b6 = b5
	b7 = P
	b8 = ab
	b9 = aa
ac:
	eC = m.G1
	if eC == 0 {
		goto ad
	}
	cb = b6
	cc = b8
ae:
	cd = cb
	ce = b7
	cf = cc
	aX = n
	R = u
	aY = v
	cg = O
	ch = o
	ci = Z
	cj = b9
af:
	eE = m.G1
	if eE == 0 {
		goto ag
	}
	a2 = cd
	a3 = ce
	av = cf
	aw = aX
	w = R
	ax = aY
	a4 = cg
	a5 = ch
	a6 = ci
	a7 = cj
g:
	eM = m.G1
	if eM == 0 {
		goto ah
	}
	bb = a2
ai:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(k == 6) != 0 {
		goto aj
	}
ak:
	fp = m.G1
	if fp == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 44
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
	cH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = cy
	i = cI
	q = cz
	d = cA
	be = cB
	bf = cC
	bg = cD
	bh = cE
	bi = cF
	bj = cG
	g = cH
	goto k
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = H
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 44
	m.StepsLeft = b
	return 0
l:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	k = cP
	goto m
n:
	cR = m.G0
	h = cR - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = d
	cS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 10
	az = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = az
	bk = 12
	bl = *(*int32)(unsafe.Add(a, uint32(d+bk)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	bn = *(*int32)(unsafe.Add(a, uint32(aA+44)))
	cT = *(*int32)(unsafe.Add(a, uint32(bm+bk)))
	bo = base.B2i32(bn != cT)
	if bo == az {
		goto am
	}
	aB = az
an:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aB
	c = h
	aC = aB
	S = bl
	ae = bo
	I = aA
	l = bn
	goto o
am:
	cU = *(*int32)(unsafe.Add(a, uint32(aA+48)))
	aB = cU
	goto an
p:
	m.StepsLeft = b - 1
	cW = Fn5821(m, 98328)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		x = p
		y = i
		z = q
		A = d
		B = aC
		C = S
		D = ae
		E = I
		F = l
		G = g
		H = 0
		goto a
	}
	r = cW
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	goto s
t:
	bq = 0
	c0 = m.G1
	if c0 == 2 {
		goto ao
	}
	af = r
	bs = bq
ap:
	c7 = m.G0
	c8 = m.G1
	if c8 != 0 {
		goto aq
	}
	aD = c7
ar:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto as
	}
	bt = bq
at:
	if base.B2i32(c9 == 0)|base.B2i32(bt == 0) != 0 {
		goto au
	}
	bu = af
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = 1
	dt = m.G1
	if dt == bx {
		x = p
		y = i
		z = q
		A = d
		B = r
		C = S
		D = ae
		E = I
		F = l
		G = g
		H = bx
		goto a
	}
	T = bw
	goto u
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = af
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aD
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bw = 0
	goto h
ao:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	af = c5
	bs = c6
	goto ap
aq:
	aD = bs
	goto ar
as:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bt = dg
	goto at
au:
	m.StepsLeft = b - 1
	dh = Fn12408(m, af)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto ax
	}
	bu = dh
	goto av
aw:
	m.G0 = aD
	bw = bu
	goto h
v:
	if T != 0 {
		aK = p
		aL = q
		u = r
		v = S
		U = T
		V = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 8
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q != 0 {
		goto ay
	}
	ag = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(aF)))
	s = ah & 2147418113
	dv = base.B2i32(s == 858980353)
	if s == 858980353 {
		t = ag
		K = s
		L = ah
		N = dv
		goto b
	}
	ai = base.B2i32(s == 1145307137)
	if s == 1145307137 {
		t = ag
		K = s
		L = ah
		N = ai
		goto b
	}
	if ah&2 == 0 {
		goto az
	}
	bB = aF
	J = s
aA:
	aH = base.B2i32(J == 858980353)
	if J == 858980353 {
		t = ag
		K = J
		L = aH
		N = ai
		goto b
	}
	bC = base.B2i32(J == 1145307137)
	if J == 1145307137 {
		t = ag
		K = bC
		L = aH
		N = ai
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bB-4)))
	t = dx
	K = bC
	L = aH
	N = ai
b:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bD = dy + 80
	*(*int32)(unsafe.Add(a, uint32(bD))) = t
	aj = t
	aI = bD
	aJ = K
	ak = L
	al = N
	goto w
ay:
	by = aE + 20
	*(*int32)(unsafe.Add(a, uint32(by))) = q
	t = aE + 12 | 3
	K = by
	L = T
	N = I
	goto b
az:
	bz = aF
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bz-4)))
	aG = dw & -4
	bA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bA&2 == 0 {
		bz = aG
		goto aB
	}
	bB = aG
	J = bA & 2147418113
	goto aA
x:
	m.StepsLeft = b - 1
	dA = m.T0[p].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		x = p
		y = i
		z = aj
		A = d
		B = aI
		C = aJ
		D = ak
		E = al
		F = l
		G = g
		H = 2
		goto a
	}
	am = dA
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = am
	ce = i
	cf = aj
	aX = d
	R = dD
	aY = dE
	cg = ak
	ch = al
	ci = l
	cj = g
	goto af
B:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = dG
	goto C
D:
	W = 0
	dI = m.G1
	if dI == 2 {
		goto aC
	}
	X = n
	bE = W
	bF = W
	bG = W
aD:
	dR = m.G1
	if dR == 2 {
		goto aE
	}
	bH = W
aF:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto aG
	}
	bI = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(X+bI)))
	bK = 16
	bL = bJ + bK
	d0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(X+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+bK)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bN+bI)))
	if d1 == d2 {
		goto aH
	}
	aM = bM
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	aN = d0
	aO = bP
	aP = aM
	bQ = base.B2i32(aM == bP)
aJ:
	if bQ != 0 {
		goto aK
	}
	bR = 1
aL:
	aQ = 0
	d4 = m.G1
	if base.B2i32(d4 == aQ)|base.B2i32(bH == aQ) != 0 {
		goto aM
	}
	bS = aQ
aN:
	if bS != 0 {
		goto aO
	}
aP:
	d6 = m.G1
	if d6 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		x = aK
		y = i
		z = aL
		A = n
		B = u
		C = v
		D = U
		E = V
		F = l
		G = g
		H = 3
		goto a
	}
	Y = bT
	goto E
aC:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	dO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	X = dN
	bE = dQ
	bF = dO
	bG = dP
	goto aD
aR:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = X
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aN
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bT = 0
	goto i
aE:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bH = dX
	goto aF
aG:
	aN = bE
	aO = bF
	aP = bG
	bQ = W
	goto aJ
aH:
	d3 = *(*int32)(unsafe.Add(a, uint32(bO+48)))
	aM = d3
	goto aI
aK:
	bR = dY
	goto aL
aM:
	bS = bR
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn11494(m, X, aO, aP)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aR
	}
	goto aP
aQ:
	bT = aN
	goto i
F:
	bU = Y - 2
	switch bU {
	case 0, 2:
	default:
		a2 = bU
		a3 = i
		av = Y
		aw = n
		w = u
		ax = v
		a4 = U
		a5 = V
		a6 = l
		a7 = g
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(ei+76)))
	bV = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ej = base.B2i32(ap != bV)
	if ap != bV {
		a2 = ej
		a3 = ap
		av = Y
		aw = n
		w = u
		ax = v
		a4 = U
		a5 = V
		a6 = aR
		a7 = g
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = base.B2i32(bX == bY)
	aS = ap
	aT = bX
	O = bY
	o = bW
	Z = aR
	goto G
H:
	if aq != 0 {
		b6 = aq
		b7 = aS
		b8 = aT
		b9 = g
		goto ac
	}
	P = o + 8
	aa = o + 20
	goto I
K:
	em = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ar = base.B2i32(en&2147418113 == 1431633921)
	goto L
M:
	if ar != 0 {
		aV = ar
		goto U
	}
	ep = *(*int32)(unsafe.Add(a, uint32(o+16)))
	eq = *(*int32)(unsafe.Add(a, uint32(aa)))
	as = base.B2i32(ep&(eq^-1) == 0)
	goto N
O:
	if as != 0 {
		aU = as
		goto S
	}
	es = *(*int32)(unsafe.Add(a, uint32(o+28)))
	at = es
	goto P
Q:
	m.StepsLeft = b - 1
	eu = Fn10080(m, at, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		x = at
		y = P
		z = Q
		A = n
		B = u
		C = v
		D = O
		E = o
		F = Z
		G = aa
		H = 4
		goto a
	}
	b0 = eu
	goto R
T:
	b1 = Q + 28
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	b3 = aU
	ab = b1
	goto Z
V:
	m.StepsLeft = b - 1
	Fn11094(m)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		x = aV
		y = P
		z = Q
		A = n
		B = u
		C = v
		D = O
		E = o
		F = Z
		G = aa
		H = 5
		goto a
	}
	goto W
X:
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	b2 = eA
	goto Y
aa:
	b4 = base.B2i32(ab != O)
	if ab != O {
		bZ = b4
		Q = ab
		goto J
	}
	b5 = b4
	goto ab
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aW+76))) = 2
	eD = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	*(*int32)(unsafe.Add(a, uint32(eD+16))) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	cb = ca
	cc = aW
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = aY
	eF = m.G0
	aZ = eF - 16
	m.G0 = aZ
	if R == 0 {
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, _consts[47]))
	if eG != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn12743(m, R)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aZ + 16
	eL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.G0 = c + 48
	m.StepsLeft = b
	return eL
aS:
	ck = *(*int32)(unsafe.Add(a, _consts[45]))
	if ck == 0 {
		goto aT
	}
	ac = ck
aU:
	if ac == 0 {
		au = ac
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, _consts[72]))
	if eI != 0 {
		au = ac
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	m.StepsLeft = b - 1
	Fn5746(m, eJ, R)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	eK = Fn5628(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, eK, R)
	a = m.M
	b = m.StepsLeft
	goto e
aT:
	m.StepsLeft = b - 1
	a0 = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = a0
	a1 = 0
	if a0 == a1 {
		au = a1
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	if cl == 0 {
		au = a1
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	ac = eH
	goto aU
ah:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = ax
	eN = m.G0
	a8 = eN - 16
	m.G0 = a8
	if w == 0 {
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, _consts[47]))
	if eO != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn12743(m, w)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = a8 + 16
	eT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = eT
	goto ai
aV:
	cm = *(*int32)(unsafe.Add(a, _consts[45]))
	if cm == 0 {
		goto aW
	}
	ad = cm
aX:
	if ad == 0 {
		ay = ad
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[72]))
	if eQ != 0 {
		ay = ad
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	m.StepsLeft = b - 1
	Fn5746(m, eR, w)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	m.StepsLeft = b - 1
	eS = Fn5628(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, eS, w)
	a = m.M
	b = m.StepsLeft
	goto f
aW:
	m.StepsLeft = b - 1
	a9 = Fn11143(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a9
	ba = 0
	if a9 == ba {
		ay = ba
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if cn == 0 {
		ay = ba
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	ad = eP
	goto aX
aj:
	eV = m.G1
	if eV == 2 {
		goto aY
	}
	bc = bb
aZ:
	e2 = m.G1
	if e2 == 2 {
		goto a0
	}
	co = 0
a1:
	e9 = m.G1
	if e9 == 0 {
		goto a2
	}
	bd = bc
a3:
	fb = m.G1
	cq = 0
	if base.B2i32(fb == cq)|base.B2i32(co == cq) != 0 {
		goto a4
	}
a5:
	fd = m.G1
	if fd == 0 {
		goto a6
	}
a7:
	fo = m.G1
	if fo == 1 {
		x = bb
		y = a3
		z = av
		A = aw
		B = w
		C = ax
		D = a4
		E = a5
		F = a6
		G = a7
		H = 6
		goto a
	}
	goto ak
aY:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bc = e1
	goto aZ
a8:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + cs
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bd
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + cs
	goto a7
a0:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	co = e8
	goto a1
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	*(*int32)(unsafe.Add(a, uint32(cp+16))) = av
	fa = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	bd = fa
	goto a3
a4:
	cr = 1
	m.StepsLeft = b - 1
	Fn12409(m, bd, cr)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == cr {
		goto a8
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bQ, bR, bS, bT, bU, j, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var s, e, al, f, Q, am, t, aG, aH, b4, b5, b6, b7, b8, b9, ca int32
	var u, cb, cc, g, R, cd, aI, an, aJ, ce, aK, cf, aL, aM, aN, S int32
	var D, v, ao, o, cg, aO, aP, aQ, E, k, T, ch, ci, aR, d, i int32
	var cj, aS, ck, cl, cm, p, l, cn, U, co, cp, cq, V, cr, aT, cs int32
	var ct, cu, cv, cw, cx, cy, q, cz, cA, cB, cC, cD, cE, cF, aU, cG int32
	var aV, cH, cI, cJ, aW, cK, cL, aX, aY, cM, cN, cO, cP, cQ, cR, aZ int32
	var cS, cT, cU, cV, cW, a0, a1, cX, c, cY, a2, a3, cZ, W, c0, ap int32
	var c1, aq, r, a4, a5, X, a6, a7, F, a8, a9, c2, c3, ba, c4, c5 int32
	var c6, bb, c7, bc, Y, c8, ar, c9, da, as, at, bd, be, bf, bg, bh int32
	var bi, bj, bk, w, x, y, h, z, A, db, bl, au, bm, bn, bo, B int32
	var bp, bq, av, br, bs, bt, aw, bu, bv, Z, aa, ab, C, ax, ay, dc int32
	var dd, az, de, df, dg, ac, ad, bw, ae, aA, aB, af, aC, dh, ag, di int32
	var dj, dk, aD, dl, bx, by, bz, bA, aE, bB, bC, bD, dm, bE, dn, do int32
	var dp, dq, dr, ds, dt, bF, du, dv, dw, dx, dy, dz, dA, bG, dB, dC int32
	var bH, bI, aF, dD, bJ, bK, dE, dF, dG, dH, dI, dJ, dK, bL, dL, dM int32
	var dN, dO, dP, dQ, dR, ah, dS, bM, ai, dT, G, H, I, J, K, L int32
	var N, O, P, dU, dV, dW, dX, dY, dZ, n, d0, d1, d2 int32
	var bN, bO, bP, aj int64
	ak = 0
	bQ = m.G1
	if bQ == 2 {
		goto g
	}
	s = l0
	e = l1
	al = l2
	f = l3
	Q = l4
	am = l5
	t = l6
	aG = ak
	aH = ak
h:
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	u = ak
j:
	cb = m.G1
	if cb == 0 {
		goto k
	}
	S = al
	D = Q
	v = am
	ao = aG
	o = aH
l:
	cg = m.G1
	if cg == 0 {
		goto m
	}
	E = S
	k = D
	T = ao
	bP = 0
n:
	ch = m.G1
	if ch == 0 {
		goto o
	}
	d = E
	i = T
p:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(u == aS) != 0 {
		goto q
	}
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
	p = v
	l = t
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	U = s
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	V = U
x:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	c = V
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	bf = c
	bg = e
	bh = k
	bi = p
	bj = l
	bk = i
B:
	w = bf
	x = bg
	y = bh
	h = bi
	z = bj
	A = bk
a:
	db = m.G1
	if db == 0 {
		goto C
	}
	Z = w
	aa = x
	ab = y
	C = h
	ax = z
	ay = A
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	az = f
F:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(u == 2) != 0 {
		goto G
	}
H:
	dg = m.G1
	if dg == 0 {
		goto I
	}
	ac = Z
	ad = aa
	bw = d
	ae = az
	aA = ab
	aB = C
	af = ax
	aC = ay
J:
	dh = m.G1
	if dh != 0 {
		goto K
	}
	ag = o + 20
L:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(u == 3) != 0 {
		goto M
	}
	aD = aA
N:
	dl = m.G1
	if dl == 0 {
		ai = aD
		goto c
	}
	bx = ac
	by = ad
	bz = ag
	bA = ae
	aE = aD
	bB = aB
	bC = af
	bD = aC
O:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(u == 4) != 0 {
		goto P
	}
Q:
	dR = m.G1
	if dR == 0 {
		goto R
	}
	ah = aE
d:
	dS = m.G1
	if dS != 0 {
		goto S
	}
	bM = 0
T:
	ai = bM
c:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 36
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	s = bV
	e = bW
	al = bX
	f = bY
	Q = bZ
	am = b0
	t = b1
	aG = b3
	aH = b2
	goto h
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = P
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = O
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 36
	m.StepsLeft = b
	return 0
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	u = ca
	goto j
k:
	cc = m.G0
	g = cc - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = al
	R = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 10
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	cd = int32(uint32(Q)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = 303130
	aI = 4
	an = *(*int32)(unsafe.Add(a, uint32(e+aI)))
	aJ = 8
	ce = *(*int32)(unsafe.Add(a, uint32(an+aJ)))
	aK = 2
	cf = *(*int32)(unsafe.Add(a, uint32(an+aI)))
	aL = 28
	aM = ce<<(uint(aK)%32) + f + cf<<(uint(aK)%32) + aL
	aN = *(*int32)(unsafe.Add(a, uint32(s+aJ)))
	S = base.B2i32(uint32(aN-aL) <= uint32(aM))
	D = an
	v = aN
	ao = aM
	o = g
	goto l
m:
	if S != 0 {
		bx = s
		by = e
		bz = S
		bA = f
		aE = D
		bB = v
		bC = t
		bD = ao
		goto O
	}
	bN = *(*int64)(unsafe.Add(a, uint32(D+16)))
	aO = base.I32_wrap_i64(bN)
	bO = bN & 1
	if bO == 0 {
		goto V
	}
	aP = D + 17
W:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	E = aO
	k = aQ
	T = aQ & 24958
	bP = bO
	goto n
V:
	aP = aO
	goto W
o:
	if T != 0 {
		ac = s
		ad = e
		bw = E
		ae = f
		aA = k
		aB = v
		af = t
		aC = T
		goto J
	}
	if base.I32_wrap_i64(bP) == 0 {
		goto X
	}
	aR = int32(uint32(E) >> 24)
Y:
	d = aR
	i = o + 20
	goto p
X:
	ci = *(*int32)(unsafe.Add(a, uint32(E+8)))
	aR = ci
	goto Y
q:
	m.StepsLeft = b - 1
	Fn11262(m, v, i, o, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = s
		H = e
		I = d
		J = f
		K = k
		L = v
		N = t
		O = i
		P = 0
		goto b
	}
	goto r
s:
	cm = *(*int32)(unsafe.Add(a, uint32(o)+36))
	p = cm
	l = base.B2i32(t == 0)
	goto t
u:
	if l != 0 {
		Z = s
		aa = e
		ab = k
		C = p
		ax = l
		ay = i
		goto D
	}
	U = base.B2i32(k&129 != 1)
	goto v
w:
	if U != 0 {
		w = U
		x = e
		y = k
		h = p
		z = l
		A = i
		goto a
	}
	cp = base.B2i32(p != 1)
	if p != 1 {
		w = cp
		x = e
		y = k
		h = p
		z = l
		A = i
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	V = cq
	goto x
y:
	aT = 0
	cs = m.G1
	if cs == 2 {
		goto Z
	}
	q = V
aa:
	cz = m.G1
	if cz == 2 {
		goto ab
	}
	aU = aT
ac:
	cG = m.G1
	if cG != 0 {
		goto ad
	}
	aV = base.B2i32(q == 0)
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
ag:
	cJ = m.G1
	aW = 0
	if base.B2i32(cJ == aW)|base.B2i32(aU == aW) != 0 {
		goto ah
	}
	aX = q
ai:
	aY = aX
aj:
	cM = m.G1
	if cM == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 1
	cX = m.G1
	if cX == a1 {
		G = V
		H = e
		I = d
		J = f
		K = k
		L = p
		N = l
		O = i
		P = a1
		goto b
	}
	c = a0
	goto z
Z:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	q = cy
	goto aa
al:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aZ
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aZ
	a0 = 0
	goto e
ab:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aU = cF
	goto ac
ad:
	aV = aT
	goto ae
af:
	if aV != 0 {
		goto f
	}
	if q&3 != 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if cI&31 == 7 {
		aY = q
		goto aj
	}
f:
	goto ag
ah:
	m.StepsLeft = b - 1
	cK = Fn7671(m, q, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto al
	}
	aX = cK
	goto ai
ak:
	a0 = aY
	goto e
A:
	a2 = base.B2i32(c != 2)
	if a2 == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&8192 != 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = cZ
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	if ap&1 == 0 {
		goto ap
	}
	aq = int32(uint32(ap) >> 24)
aq:
	if W < aq {
		goto ar
	}
	r = aq
as:
	a4 = 0
	a5 = base.B2i32(a4 < r)
	if a5 == a4 {
		goto at
	}
	X = c + 12
	a6 = 0
	if r != 1 {
		goto au
	}
	ar = a6
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c9&32 == 0 {
		goto aw
	}
	as = X
ax:
	at = ar << 2
	bd = at + f
	be = *(*int32)(unsafe.Add(a, uint32(at+as)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = bd
	bg = be
	bh = at
	bi = r
	bj = ar
	bk = as
	goto B
am:
	w = c
	x = e
	y = a2
	h = 1
	z = l
	A = i
	goto a
an:
	W = int32(uint32(a3)>>15) & 127
	goto ao
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	aq = c1
	goto aq
ar:
	r = W
	goto as
at:
	w = c
	x = a5
	y = W
	h = 0
	z = l
	A = i
	goto a
au:
	a7 = c + 20
	F = 4
	a8 = a6
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = f + F
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c2&32 != 0 {
		goto az
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ba = c3
aA:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+F-4)))
	*(*int32)(unsafe.Add(a, uint32(a9-4))) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c5&32 != 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	bb = c6
aC:
	c7 = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7
	bc = F + 8
	Y = a8 + 2
	if r&2147483646 != Y {
		F = bc
		a8 = Y
		goto ay
	}
	c8 = base.B2i32(r&1 == 0)
	if r&1 == 0 {
		w = c
		x = c8
		y = bc
		h = r
		z = Y
		A = X
		goto a
	}
	ar = Y
	goto av
az:
	ba = X
	goto aA
aB:
	bb = X
	goto aC
aw:
	da = *(*int32)(unsafe.Add(a, uint32(c+20)))
	as = da
	goto ax
C:
	bl = 0
	if d <= h {
		ai = bl
		goto c
	}
	au = d - h
	if au <= 0 {
		ai = bl
		goto c
	}
	bm = au & 7
	bn = 0
	if uint32(h-d) <= 4294967288 {
		goto aD
	}
	br = bn
aE:
	bs = 2
	bt = bm
	aw = f + (br<<(uint(bs)%32) + h<<(uint(bs)%32))
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 2
	bu = aw + 4
	bv = bt - 1
	if bv != 0 {
		bt = bv
		aw = bu
		goto aF
	}
	ah = bu
	goto d
aD:
	bo = bn
	B = f + h<<2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 8589934594
	*(*int64)(unsafe.Add(a, uint32(B))) = aj
	*(*int64)(unsafe.Add(a, uint32(B+24))) = aj
	*(*int64)(unsafe.Add(a, uint32(B+16))) = aj
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(B+bp))) = aj
	bq = B + 32
	av = bo + bp
	if au&2147483640 != av {
		bo = av
		B = bq
		goto aG
	}
	if bm == 0 {
		ah = bq
		goto d
	}
	br = av
	goto aE
E:
	dd = base.B2i32(d == C)
	if d == C {
		ah = ab
		goto d
	}
	az = dd
	goto F
G:
	m.StepsLeft = b - 1
	Fn11299(m, Z, aa, 0, C, d, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		G = Z
		H = aa
		I = d
		J = az
		K = ab
		L = C
		N = ax
		O = ay
		P = 2
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ag = bw
	goto L
M:
	m.StepsLeft = b - 1
	dj = Fn11303(m, ac, ad, ag, o, ae, af)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		G = ac
		H = ad
		I = ag
		J = ae
		K = aA
		L = aB
		N = af
		O = aC
		P = 3
		goto b
	}
	aD = dj
	goto N
P:
	bE = 0
	dn = m.G1
	if dn == 2 {
		goto aH
	}
	bF = bE
aI:
	du = m.G1
	if du == 2 {
		goto aJ
	}
	bG = bE
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
	aF = bF
aM:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(bG == bJ) != 0 {
		goto aN
	}
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
aQ:
	dQ = m.G1
	if dQ == 1 {
		G = bx
		H = by
		I = bz
		J = bA
		K = aE
		L = bB
		N = bC
		O = bD
		P = 4
		goto b
	}
	goto Q
aH:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bF = dt
	goto aI
aR:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bL
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aF
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bL
	goto aQ
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bG = dA
	goto aK
aL:
	dC = m.G0
	bH = dC - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	aF = bI
	goto aM
aN:
	bK = 1
	m.StepsLeft = b - 1
	Fn10842(m, aF, bK)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bK {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bM = ah
	goto T
U:
	m.G0 = o + 48
	m.StepsLeft = b
	return ai
}
func Fn12240(m *base.Module, l0 int32) int32 {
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
	eU = Fn11697(m, L, e, K)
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
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[73]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[74]))))
	if cL == 0 {
		goto W
	}
	if q == 1 {
		goto h
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[73]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e9+cL<<4)+uint32(_consts[74]))))
	if cM == 0 {
		goto X
	}
	if q == 2 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[73]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(fb+cM<<4)+uint32(_consts[74]))))
	if cN == 0 {
		goto Y
	}
	if q == 3 {
		goto h
	}
	cO = 4
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[73]))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+cN<<(uint(cO)%32))+uint32(_consts[74]))))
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
	Fn12589(m, 25342657, 25299389, 365, 25246389)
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
	b9 = 25300622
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
	ce = 25300613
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
	cj = 25298611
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
	b3 = 25183542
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
	aP = 25281721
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
	aK = 25237009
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
	bY = 25217532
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
	bT = 25281157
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
	bJ = 25177707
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
	bO = 25186129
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
	bz = 25215005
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
	bE = 25234442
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
	bp = 25247697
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
	bu = 25242856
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
	bk = 25183543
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
	bf = 25238625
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
	ba = 25242755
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
	aV = 25237122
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
	a0 = 25301171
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
	a5 = 25317874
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
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 25265588
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 25299206
	*(*int32)(unsafe.Add(a, uint32(y))) = 25369874
	cx = y
	goto cN
cO:
	m.StepsLeft = b - 1
	fN = Fn12679(m, 28479360, 25402667, cx)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto cS
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn12532(m)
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
	Fn12228(m, d, v, w, 27892176)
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
